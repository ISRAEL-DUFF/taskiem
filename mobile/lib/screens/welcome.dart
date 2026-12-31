// The phone way in (docs/spec/taskiem-for-everyone.md §5.1): the app's
// first screen. A phone number, the 6-digit code sent to it, and for a new
// number a name, 18 or over and the terms. A number whose account was long
// unused is first asked "Is this a new number for you?" (§5.4). Drawn as signing in is ([WayIn]):
// the brand on the page's green above, the fields on the page. Email, passkeys and the chat code
// stay behind **Sign in with email**.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../app/phone.dart';
import '../kit/kit.dart';
import '../kit/open_pages.dart' show TkGroupHead;
import '../theme/theme.dart';
import 'chat_link.dart';
import 'second_proof.dart';
import 'sign_in.dart';
import 'terms.dart' show termsChanged;
import 'test_code.dart';

/// Where the phone way in is.
enum WelcomeStep { phone, code, ask, prove, noWay, create }

/// Why a second proof is asked of a long unused number.
const heldWhy =
    'Your account has not been used for a long time, and phone networks give unused numbers to new people. Prove it\'s you another way, and it opens.';

class WelcomeScreen extends StatefulWidget {
  const WelcomeScreen({super.key, this.auth, this.onEmail, this.onSignUp, this.step = WelcomeStep.phone, this.phone = '', this.sentVia = 'whatsapp', this.testCode, this.chatCode});

  /// A business's chat link opened while signed out (taskiem-for-everyone
  /// §8.2): its card shows over the way in, the code goes with the phone
  /// code (`chat_code`), and the chat starts once signed in.
  final String? chatCode;

  /// Signing in; none in a picture of the screen alone.
  final Auth? auth;

  /// **Sign in with email**: today's email, passkey and chat sign-in.
  final VoidCallback? onEmail;

  /// **Sign up your business with email**, under Sign in with email: the email sign-up
  /// (`SignUpScreen`), shown when the server takes email sign-ups (GET
  /// /v1/signup `enabled`), as the web's way in links it.
  final VoidCallback? onSignUp;

  /// The step shown first, and its number and how the code went (a test
  /// or a picture of one step).
  final WelcomeStep step;
  final String phone;
  final String sentVia;

  /// Staging's test mode: the code itself, shown at the code step.
  final String? testCode;

  @override
  State<WelcomeScreen> createState() => _WelcomeScreenState();
}

class _WelcomeScreenState extends State<WelcomeScreen> with AuthActing {
  @override
  String words(ApiError e) => codeProblem(e);

  late WelcomeStep _step = widget.step;
  late final _phone = TextEditingController(text: widget.phone);
  final _code = TextEditingController();
  final _name = TextEditingController();
  late String _sentVia = widget.sentVia;

  /// Staging's test mode: the code the server answered (TestCodeCallout).
  late String? _testCode = widget.testCode;
  String? _ticket;

  /// "Is this a new number for you?" was answered yes; the proofs a no asks
  /// for; where to write with none.
  bool _newToMe = false;
  ProofWays _ways = const ProofWays();
  String? _support;
  bool _adult = false;
  bool _terms = false;
  TermsAsked? _termsAsked;

  /// Whether the server takes email sign-ups (GET /v1/signup `enabled`).
  bool _signupOpen = false;
  String? _note;

  /// The number as sent (+234…), once it was.
  late String _e164 = toE164(widget.phone) ?? widget.phone;

  /// Seconds before a new code can be asked for, as the web counts them.
  int _left = 0;
  Timer? _tick;

  void _wait() {
    _tick?.cancel();
    _left = resendAfter;
    _tick = Timer.periodic(const Duration(seconds: 1), (t) {
      if (!mounted) return t.cancel();
      setState(() => _left--);
      if (_left <= 0) t.cancel();
    });
  }

  /// The business of the chat link that opened the app, or why there is none.
  CardAnswer? _link;

  @override
  void initState() {
    super.initState();
    // The terms' address, to read them before agreeing.
    widget.auth?.api.signupOptions().then((o) {
      if (mounted) {
        setState(() {
          _termsAsked = o.terms;
          _signupOpen = o.enabled;
        });
      }
    }, onError: (_) {});
    final code = widget.chatCode;
    if (code != null && widget.auth != null) {
      readChatLinkCard(widget.auth!.api, code).then((a) {
        if (mounted) setState(() => _link = a);
      }, onError: (_) {});
    }
  }

  @override
  void dispose() {
    _tick?.cancel();
    _phone.dispose();
    _code.dispose();
    _name.dispose();
    super.dispose();
  }

  void _send({bool sms = false}) {
    final a = widget.auth;
    if (a == null || busy) return;
    // Said before anything is sent (the server would answer phone_invalid).
    final number = _step == WelcomeStep.phone ? toE164(_phone.text) : _e164;
    if (number == null) {
      setState(() {
        error = notAPhone;
        _note = null;
      });
      return;
    }
    act(() async {
      final r = await a.sendPhoneCode(number, sms: sms, chatCode: _link?.card == null ? null : widget.chatCode);
      if (!mounted) return;
      setState(() {
        _e164 = number;
        _sentVia = r.sentVia;
        _testCode = r.testCode;
        _step = WelcomeStep.code;
        _code.clear();
        _note = null;
        _wait();
      });
    });
  }

  /// A code run out: back to the number, saying so (as the web does).
  bool _expired(Object e) {
    if (e is! ApiError || !(e.has('ticket_expired') || (_step == WelcomeStep.create && e.status == 401))) return false;
    _back(note: yourCodeExpired);
    return true;
  }

  void _verify() {
    final a = widget.auth;
    if (a == null || busy || _code.text.length != 6) return;
    act(() async {
      try {
        final ticket = await a.verifyPhoneCode(_e164, _code.text);
        if (ticket != null && mounted) {
          setState(() {
            _ticket = ticket.ticket;
            _newToMe = false;
            _step = ticket.ask ? WelcomeStep.ask : WelcomeStep.create;
          });
        }
      } on ApiError catch (e) {
        if (!_expired(e)) rethrow;
      }
    });
  }

  /// "No, it's still mine": a second proof before anything opens.
  void _mine() {
    final a = widget.auth;
    final ticket = _ticket;
    if (a == null || busy || ticket == null) return;
    act(() async {
      try {
        final r = await a.phoneStillMine(ticket);
        if (!mounted) return;
        setState(() {
          if (r.ways case final w?) {
            _ways = ProofWays.of(w);
            _step = WelcomeStep.prove;
          } else {
            _support = r.support;
            _step = WelcomeStep.noWay;
          }
        });
      } on ApiError catch (e) {
        if (!_expired(e)) rethrow;
      }
    });
  }

  void _ask() {
    unawaited(widget.auth?.letHeldGo());
    setState(() {
      error = null;
      _step = WelcomeStep.ask;
    });
  }

  void _create() {
    final a = widget.auth;
    final ticket = _ticket;
    if (a == null || busy || ticket == null) return;
    final name = _name.text.trim();
    if (name.isEmpty) {
      setState(() => error = 'Enter your name.');
      return;
    }
    if (!_adult) {
      setState(() => error = 'You need to be 18 or over to use Taskiem.');
      return;
    }
    if (!_terms) {
      setState(() => error = 'Agree to the terms and privacy notice to go on.');
      return;
    }
    act(() async {
      try {
        await a.createPersonal(ticket, name, newToMe: _newToMe, terms: _termsAsked);
      } on ApiError catch (e) {
        // Others came into force meanwhile: those are read and ticked.
        if (termsChanged(e) case final terms? when mounted) {
          setState(() {
            _termsAsked = terms;
            _terms = false;
          });
        }
        if (!_expired(e)) rethrow;
      }
    });
  }

  void _back({String? note}) => setState(() {
        _step = WelcomeStep.phone;
        _code.clear();
        _ticket = null;
        error = null;
        _note = note;
        _tick?.cancel();
        _left = 0;
      });

  @override
  Widget build(BuildContext context) => switch (_step) {
    WelcomeStep.phone => _phoneStep(),
    WelcomeStep.code => _codeStep(),
    WelcomeStep.ask => _askStep(),
    WelcomeStep.prove => _proveStep(),
    WelcomeStep.noWay => _noWayStep(),
    WelcomeStep.create => _createStep(),
  };

  Widget _phoneStep() {
    final card = _link?.card;
    final wa = card == null ? null : whatsappChoice(card);
    // Taking no chats in Taskiem: their WhatsApp is the way to them (§11), and
    // signing in is not for chatting with them.
    final away = card != null && !taskiemChoice(card);
    final chat = card != null && !away;
    return WayIn(
      title: chat ? 'Sign in to chat with ${card.name}' : 'Welcome to Taskiem',
      line: chat ? '' : 'Chat with the businesses you buy from, and run your own.',
      small: away,
      bare: away,
      // Come by a business's link, the page is about the business.
      art: widget.chatCode == null,
      busy: busy,
      children: [
        if (card != null) ...[
          ChatLinkCardView(card: card),
          const SizedBox(height: 18),
          if (away) ...[
            Builder(
              builder: (context) => Text('${card.name} isn’t taking chats in Taskiem right now.', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.42, color: TkTheme.tokens(context).muted)),
            ),
            const SizedBox(height: 18),
            if (wa != null) AuthButton(label: 'Chat on WhatsApp', onTap: () => chatOnWhatsApp(context, wa)),
            const TkGroupHead('Or sign in to Taskiem'),
          ],
        ],
        if (_link?.gone != null) ...[LinkGone(words: _link!.gone!), const SizedBox(height: 22)],
        if (_note != null)
          Padding(
            padding: const EdgeInsets.only(bottom: 18),
            child: Semantics(liveRegion: true, child: Builder(builder: (context) => Text(_note!, style: tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text)))),
          ),
        TkField(
          key: const ValueKey('phone'),
          label: chat ? 'Your phone number, to chat with them' : 'Your phone number',
          hint: '0803 123 4567',
          controller: _phone,
          keyboard: TextInputType.phone,
          autofill: const [AutofillHints.telephoneNumber],
          onSubmitted: (_) => _send(),
        ),
        const WayInHint('A Nigerian number can start with 0. For another country, start with + and its code.'),
        WayInError(error),
        AuthButton(label: busy ? 'Sending…' : 'Continue', soft: away && wa != null, enabled: !busy, onTap: _send),
        const SizedBox(height: 6),
        if (chat && wa != null) AuthLink(label: 'Chat on WhatsApp instead', onTap: () => chatOnWhatsApp(context, wa)),
        AuthLink(label: 'Sign in with email', onTap: widget.onEmail),
        // Sign up your business with email, on its own line under it, when
        // the server takes email sign-ups (as the web's way in).
        if (_signupOpen && widget.onSignUp != null) AuthLink(label: 'Sign up your business with email', onTap: widget.onSignUp),
      ],
    );
  }

  Widget _codeStep() => WayIn(
    small: true,
    title: 'Enter the code',
    line: sentWords(_sentVia, _e164),
    live: true,
    children: [
      if (_testCode case final code?)
        TestCodeCallout(code: code, onFill: busy ? null : () => setState(() => _code.text = code)),
      // As main's sign-in draws a code: a digit on each line.
      CodeBoxes(
        key: const ValueKey('code'),
        lined: true,
        wrong: error != null,
        controller: _code,
        onChanged: (_) => setState(() => error = null),
        onSubmitted: (_) => _verify(),
      ),
      // The web's line under the code: the new-code timer, then the links.
      if (_left > 0) WayInHint('You can ask for a new code in ${countdown(_left)}.', top: 14),
      WayInError(error),
      AuthButton(label: busy ? 'Checking…' : 'Continue', enabled: !busy && _code.text.length == 6, onTap: _verify),
      const SizedBox(height: 6),
      if (_sentVia != 'sms' && !testModeVia(_sentVia)) AuthLink(label: 'Send by SMS instead', onTap: busy ? null : () => _send(sms: true)),
      if (_left <= 0) AuthLink(label: 'Send a new code', onTap: busy ? null : () => _send(sms: _sentVia == 'sms')),
      AuthLink(label: 'Use another number', onTap: _back),
    ],
  );

  Widget _askStep() => WayIn(
    small: true,
    title: 'Is this a new number for you?',
    line: '${showPhone(_e164)} is on a Taskiem account that has not been used for a long time. Phone networks give unused numbers to new people.',
    children: [
      AuthButton(
        label: 'Yes, it\'s new to me',
        enabled: !busy,
        onTap: () => setState(() {
          error = null;
          _newToMe = true;
          _step = WelcomeStep.create;
        }),
      ),
      const WayInHint('Yes takes the number off the old account and starts a new one for you. If the old account is yours, don\'t press it: its chats and orders would not come with you.', top: 10),
      const SizedBox(height: 14),
      AuthButton(label: busy ? 'Checking…' : 'No, it\'s still mine', soft: true, enabled: !busy, onTap: _mine),
      if (error != null) WayInError(error),
      const SizedBox(height: 6),
      AuthLink(label: 'Use another number', onTap: busy ? null : _back),
    ],
  );

  Widget _proveStep() => WayIn(
    small: true,
    title: 'Prove it\'s you',
    line: heldWhy,
    children: [
      if (widget.auth case final a?) SecondProof(auth: a, ways: _ways, inPage: true, onProved: a.openHeld),
      const SizedBox(height: 6),
      AuthLink(label: 'Not now', onTap: _ask),
    ],
  );

  Widget _noWayStep() => WayIn(
    small: true,
    title: 'We can\'t open it yet',
    line: 'A code is not enough to show the account is yours, and it has no other way to prove it. Its chats and orders stay hidden until it has one.',
    children: [
      _words('Still signed in on your old phone? Your chats and orders are there. In Settings, open Help and ask a person at Taskiem to help you open the account here.'),
      if (_support case final s?) ...[
        _words('If not, write to $s and we\'ll help you.'),
        const SizedBox(height: 8),
        AuthButton(label: 'Write to us', onTap: () => openInBrowser(Uri(scheme: 'mailto', path: s))),
      ] else
        _words('If not, ask someone you know who uses Taskiem to write to us in Help, with this number.'),
      const SizedBox(height: 6),
      AuthLink(label: 'Back', onTap: _ask),
    ],
  );

  Widget _words(String words) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: Builder(builder: (context) => Text(words, textAlign: TextAlign.center, style: tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text))),
  );

  Widget _createStep() => WayIn(
    small: true,
    title: 'Make your account',
    line: _newToMe ? 'A new account of your own, on this number. Tell us your name to finish.' : 'This number is new to Taskiem. Tell us your name to finish.',
    children: [
      TkField(
        key: const ValueKey('name'),
        label: 'Your name',
        controller: _name,
        autofocus: true,
        autofill: const [AutofillHints.name],
      ),
      const SizedBox(height: 24),
      WayInTick(on: _adult, words: 'I\'m 18 or over', onTap: () => setState(() => _adult = !_adult)),
      WayInTerms(on: _terms, url: _termsAsked?.url, onTap: () => setState(() => _terms = !_terms)),
      WayInError(error),
      AuthButton(label: busy ? 'Creating…' : 'Create', enabled: !busy, onTap: _create),
      const SizedBox(height: 6),
      AuthLink(label: 'Use another number', onTap: _back),
    ],
  );
}
