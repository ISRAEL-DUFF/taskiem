// A second proof for a new phone (docs/spec/taskiem-for-everyone.md §5.4):
// whichever ways the account has (a passkey, a link to its email, its
// password; never the PIN, which pays and approves only). Each proves this
// phone and leaves the session
// where it is (POST /v1/auth/second-proof/*); then [SecondProof.onProved]
// says what next: a business opens, an invitation's business, or Change
// number goes on. The web's ProofStep (web/src/pages/Switch.tsx).

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/phone.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/my_chat.dart' show sayFailure;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open_money.dart' show TkGoes, TkSheetWords, TkWrong, showTkOpenSheet;
import '../kit/open_settings.dart' show TkAsks, TkMiddleWords;
import '../kit/sheet.dart';

/// The ways this person can prove a new phone is theirs: never the PIN,
/// which pays and approves only (founder, 25 November 2026).
class ProofWays {
  const ProofWays({this.passkey = false, this.email = false, this.password = false});

  /// From a 401's `ways`, or /v1/me's `second_proof.ways`.
  factory ProofWays.of(Object? j) {
    final m = j is Map ? j : const {};
    bool on(String k) => m[k] == true;
    return ProofWays(passkey: on('passkey'), email: on('email'), password: on('password'));
  }

  /// What /v1/me says, as kept.
  factory ProofWays.ofMe(Me? me) => ProofWays.of(me?.secondProof?.ways?.toJson());

  final bool passkey, email, password;

  bool get none => !passkey && !email && !password;
}

/// Which of their own passkey and password the person has, for a page that
/// asks for one (Delete your account, A copy of your data), as the web's
/// deleteProofs. Not known yet: both, and the server says.
({bool passkey, bool password}) ownProofs(Auth auth) {
  final me = auth.me;
  final f = me?.factors ?? me?.secondProof?.ways?.toJson();
  return f is Map ? (passkey: f['passkey'] == true, password: f['password'] == true) : (passkey: true, password: true);
}

/// What to do with no way left to prove a new phone: an owner cannot add
/// one for someone, so the old phone, where they are signed in, is where.
const noWayHere = 'Open Taskiem on a device where your passkey works, or where you are still signed in, such as your old phone, and add an email there.';

/// Proves this phone with its passkey: the session stays as it is (C2).
Future<void> passkeyProof(Auth auth) async {
  final options = await auth.transport.send('POST', '/v1/auth/second-proof/passkey/options', body: const {});
  final assertion = await passkeys.get(((options as Map)['publicKey'] as Map).cast<String, dynamic>());
  await auth.transport.send('POST', '/v1/auth/second-proof/passkey', body: {'credential': assertion});
}

/// The ways, and what each asks, as the body of a sheet.
class SecondProof extends StatefulWidget {
  const SecondProof({super.key, required this.auth, required this.ways, required this.onProved, this.business, this.inPage = false});
  final Auth auth;
  final ProofWays ways;

  /// The business that opens after (its name in the words), if any.
  final String? business;

  /// A step of the way in, whose page says why it is asked and has its own
  /// margins; not in a sheet.
  final bool inPage;

  /// Proved: what next. Its failure is said here.
  final Future<void> Function() onProved;

  @override
  State<SecondProof> createState() => _SecondProofState();
}

class _SecondProofState extends State<SecondProof> with WidgetsBindingObserver {
  final _password = TextEditingController();
  String? _sentTo;
  String? _error;
  bool _busy = false;
  bool _done = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _password.dispose();
    super.dispose();
  }

  /// Back in the app after opening the email's link: asked again, quietly.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed && _sentTo != null && !_busy && !_done) _opened(quiet: true);
  }

  Future<void> _run(Future<void> Function() f, {bool quiet = false}) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await f();
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet.
    } on ApiError catch (e) {
      // Too many tries in the web's words; else the server's own sentence.
      if (!quiet) _error = e.body['tries_left'] is num || e.status == 429 ? codeProblem(e) : sentence(e.message);
    } on Offline {
      if (!quiet) _error = 'You’re offline. Try again when you’re back online.';
    } on Object {
      if (!quiet) _error = 'Something went wrong. Try again.';
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _proved() async {
    if (_done) return;
    _done = true;
    try {
      await widget.onProved();
    } on Object {
      _done = false;
      rethrow;
    }
  }

  void _passkey() => _run(() async {
        await passkeyProof(widget.auth);
        await _proved();
      });

  void _emailLink() => _run(() async {
        final r = await widget.auth.api.secondProofEmailStart();
        if (mounted) setState(() => _sentTo = r.sentTo);
      });

  /// Whether the link was opened: the server says (GET /v1/me).
  void _opened({bool quiet = false}) => _run(() async {
        if (!await widget.auth.deviceProved()) {
          if (quiet) return;
          throw ApiError(400, {'error': 'The link has not been opened yet. Open it from the email, then try again.'});
        }
        await _proved();
      }, quiet: quiet);

  void _usePassword() {
    final password = _password.text;
    if (password.isEmpty) return;
    _run(() async {
      try {
        await widget.auth.transport.send('POST', '/v1/auth/second-proof/password', body: {'password': password});
      } on ApiError catch (e) {
        if (e.status == 401) throw ApiError(401, {'error': 'That password is not right.'});
        rethrow;
      }
      await _proved();
    });
  }

  @override
  Widget build(BuildContext context) {
    final ways = widget.ways;
    final sent = _sentTo;
    final what = widget.business == null ? 'First' : 'Before ${widget.business} opens';
    final wrong = _error == null ? null : TkWrong(_error!);
    if (sent != null) {
      return _body(
        [
          TkAsks(icon: 'b-mail', title: 'We sent a link to $sent', words: 'Open it on this phone within 15 minutes, then come back here and say so.'),
          ?wrong,
          TkCta(label: _busy ? 'Checking…' : 'I’ve opened the link', waits: false, onTap: _busy ? null : _opened),
          TkMiddleWords('Send it again', onTap: _busy ? null : _emailLink),
        ],
      );
    }
    return _body(
      [
        if (!widget.inPage) TkSheetWords('This is a new device for your account. $what, prove it\'s you another way. This keeps your businesses safe if your number ever goes to someone else.'),
        if (ways.passkey || ways.email)
          TkPanel(
            inset: 56,
            children: [
              if (ways.passkey) TkListRow(title: 'Use your passkey', sub: 'Your fingerprint, face or screen lock', icon: 'fingerprint', trailing: const TkGoes(), onTap: _busy ? null : _passkey),
              if (ways.email) TkListRow(title: 'Email me a link', sub: 'To the email on your account', icon: 'b-mail', trailing: const TkGoes(), onTap: _busy ? null : _emailLink),
            ],
          ),
        if (ways.password) TkFormGroup(children: [TkKitField(label: 'Your password', child: TkTextBox(key: const ValueKey('proof-password'), controller: _password, secret: true))]),
        ?wrong,
        if (ways.password && wrong == null) const SizedBox(height: 2),
        if (ways.password) TkCta(label: _busy ? 'Checking…' : 'Confirm with my password', onTap: _busy ? null : _usePassword),
        if (ways.none) const TkAsks(icon: 'b-alert', amber: true, title: 'No other way on this phone', words: noWayHere),
      ],
    );
  }

  Widget _body(List<Widget> children) =>
      widget.inPage ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, spacing: 12, children: children) : TkFormBody(children: children);
}

/// The second proof as a sheet of its own (You, Change number, an
/// invitation): closed once [onProved] has run.
Future<void> showSecondProof(BuildContext context, Auth auth, {required ProofWays ways, required Future<void> Function() onProved, String? business}) =>
    showTkOpenSheet<void>(
      context,
      (c) => TkSheet(
        title: 'Prove it\'s you',
        crumb: business,
        fit: true,
        body: SecondProof(
          auth: auth,
          ways: ways,
          business: business,
          onProved: () async {
            await onProved();
            if (c.mounted) Navigator.of(c).maybePop();
          },
        ),
      ),
    );

/// The email's link that confirms this phone (§5.4), opened in the app over
/// whatever is there: [page] as `appPageOf` gives it. False when it is not
/// that link.
Future<bool> openSecondProofLink(BuildContext context, Auth auth, String page) async {
  if (!page.startsWith('/second-proof')) return false;
  final token = Uri.parse(page).queryParameters['token'];
  if (token == null) return true;
  try {
    await auth.api.secondProofEmailVerify(body: SecondProofEmailVerifyRequest(token: token));
    await auth.refreshMe();
    if (context.mounted) showTkToast(context, 'Done: this device is yours now. Your businesses are open to you here.');
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
  }
  return true;
}
