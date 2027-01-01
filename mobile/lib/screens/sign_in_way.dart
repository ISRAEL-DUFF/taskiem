// A way to sign in on a new phone (docs/spec/taskiem-for-everyone.md §5.4;
// founder, 25 November 2026). A code to a phone proves only that someone
// holds the number today, so a person in a business proves a new phone with
// a passkey, a link to their email or their password: never the PIN, which
// pays and approves only. Someone with none of them is let in anyway (so
// nobody is locked out of their own business) and is asked to add one: as a
// step before a business opens, for an account new to the apps (the
// server's user.sign_in_way_step), else a reminder on Today and Settings
// (user.needs_sign_in_way) until they do. The web's SignInWay.tsx.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../chat/approve.dart' show TkTextBox;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, tkOnLine;
import '../kit/open_settings.dart' show TkMiddleWords, TkPageSays;
import '../theme/look.dart';
import 'second_proof.dart' show noWayHere;
import '../voice/voice_sign_out.dart' show signOutAsking;

/// The reminder's title and why, in plain words.
const signInWayTitle = 'Add a way to sign in on a new phone';

/// The page's own title: one line in the head (the review, 22 December
/// 2026); the notice elsewhere keeps [signInWayTitle].
const signInWayPageTitle = 'Sign in on a new phone';
const signInWayWhy = 'A code to your number isn’t enough on its own if someone gets your SIM.';

/// Whether the person is in a business with no way to prove a new phone.
bool needsSignInWay(Auth auth) => auth.me?.user?.needsSignInWay == true;

/// The reminder on Today and Settings, until a way is added: its button
/// opens [SignInWayScreen] over [context], or [onAdd] when given (on You,
/// which opens the business first).
class SignInWayCallout extends StatelessWidget {
  const SignInWayCallout({super.key, required this.auth, this.backLabel = 'Back', this.onAdd});
  final Auth auth;
  final String backLabel;
  final VoidCallback? onAdd;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TkCallout(
      leading: TkSquare('b-shield', color: look.orange),
      title: '$signInWayTitle.',
      sub: signInWayWhy,
      subLines: 3,
      color: look.orange,
      under: true,
      button: 'Add a way',
      semantics: 'Add a way to sign in',
      onPressed: onAdd ??
          () => unawaited(Navigator.of(context).push(TkRoute<void>(
                pageBuilder: (_, _, _) => SignInWayScreen(auth: auth, backLabel: backLabel),
              ))),
    );
  }
}

enum _Way { email, password }

/// Adding a way: an email (confirmed by its link), a password, or a passkey
/// where this phone can make one. As a [step] it has no Back and opens the
/// business once a way is added (the server says so); otherwise it closes.
class SignInWayScreen extends StatefulWidget {
  const SignInWayScreen({super.key, required this.auth, this.step = false, this.email = false, this.backLabel = 'Back'});
  final Auth auth;
  final bool step;

  /// Only confirming the account's email, or putting a wrong one right.
  final bool email;
  final String backLabel;

  @override
  State<SignInWayScreen> createState() => _SignInWayScreenState();
}

class _SignInWayScreenState extends State<SignInWayScreen> with WidgetsBindingObserver {
  final _email = TextEditingController();
  final _password = TextEditingController();
  final _again = TextEditingController();
  _Way? _way;
  String? _sentTo;
  bool _passkey = false;
  bool _busy = false;
  bool _done = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    if (widget.email) {
      _way = _Way.email;
      final user = widget.auth.me?.user;
      if (user?.emailPlaceholder != true) _email.text = user?.email ?? '';
    }
    unawaited(_canPasskey());
  }

  Future<void> _canPasskey() async {
    try {
      final can = await passkeys.available();
      if (mounted) setState(() => _passkey = can);
    } on Object {
      // Not offered.
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _email.dispose();
    _password.dispose();
    _again.dispose();
    super.dispose();
  }

  /// Back in the app after opening the email's link: read again, quietly.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed && _sentTo != null && !_busy) unawaited(_check(quiet: true));
  }

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await f();
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet.
    } on ApiError catch (e) {
      // Signed in a while ago, with nothing else to prove it is them.
      final again = e.body['reauth'];
      _error = again is List && again.contains('sign_in')
          ? 'It has been more than 10 minutes since you signed in. Sign out${widget.step ? ' below' : ''}, sign in again, then add it.'
          : e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    } on Object {
      _error = 'Something went wrong. Try again.';
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Whether a way is there now (the server says): done if so.
  Future<void> _check({bool quiet = false}) async {
    await widget.auth.refreshMe();
    if (!mounted) return;
    if (widget.email ? widget.auth.me?.user?.emailVerified != true : needsSignInWay(widget.auth) || widget.auth.me?.user?.signInWayStep == true) {
      if (!quiet && _sentTo != null) setState(() => _error = 'The link has not been opened yet. Open it from the email, then try again.');
      return;
    }
    if (_done) return;
    _done = true;
    showTkToast(context, widget.email ? 'Your email is confirmed' : 'Done. You can sign in on a new phone with it.');
    // As a step, the app opens by itself once the server says so.
    if (!widget.step) unawaited(Navigator.of(context).maybePop());
  }

  /// The step without a way added: back to the person's own side.
  void _toYou() => _run(widget.auth.switchToYou);

  void _sendLink() {
    final email = _email.text.trim();
    if (!email.contains('@')) return setState(() => _error = 'That doesn’t look like an email address.');
    _run(() async {
      await widget.auth.api.addEmail(body: AddEmailRequest(email: email));
      if (mounted) setState(() => _sentTo = email);
    });
  }

  static const _short = 'At least 12 characters.';

  void _setPassword() {
    final p = _password.text;
    if (p.length < 12) return setState(() => _error = _short);
    if (p != _again.text) return setState(() => _error = 'The two passwords are not the same.');
    _run(() async {
      await widget.auth.transport.send('POST', '/v1/me/password', body: {'new_password': p});
      _password.clear();
      _again.clear();
      await _check();
    });
  }

  void _addPasskey() => _run(() async {
        await addPasskey(widget.auth, const {});
        await _check();
      });

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final sent = _sentTo;
    final business = widget.auth.me?.tenantName;
    void back() => setState(() => (_way = widget.email ? _Way.email : null, _sentTo = null, _error = null));
    final other = widget.email ? (sent == null ? null : TkMiddleWords('Use another email', onTap: _busy ? null : back)) : TkMiddleWords('Use another way', onTap: _busy ? null : back);
    final List<Widget> body = switch ((_way, sent)) {
      (_Way.email, final String to) => [
          Semantics(liveRegion: true, child: TkPageSays('We sent a link to $to', icon: 'b-mail', line: 'Open it to confirm your email, then come back here.')),
          if (_error != null) TkErrorBox(_error!),
          tkOnLine(TkCta(label: _busy ? 'Checking…' : 'I’ve opened the link', onTap: _busy ? null : () => _run(_check))),
          ?other,
        ],
      (_Way.email, _) => [
          TkPageSays(widget.email ? 'Confirm your email' : 'Add an email', line: widget.email ? 'Check that it is right. If it is wrong, type the right one.' : 'If you ever lose your number, an email alone does not let you back in. A password or a passkey does, so add one of those too.'),
          TkFormGroup(children: [
            TkKitField(
              label: 'Your email',
              hint: 'We send a link to it. Open the link to confirm it.',
              error: _error,
              child: TkTextBox(key: const ValueKey('way-email'), controller: _email, email: true, autofocus: true),
            ),
            TkCta(label: _busy ? 'Sending…' : 'Send the link', onTap: _busy ? null : _sendLink),
          ]),
          ?other,
        ],
      (_Way.password, _) => [
          const TkPageSays('Set a password'),
          TkFormGroup(children: [
            TkKitField(label: 'New password', hint: '12 characters or more.', error: _error == _short ? _error : null, child: TkTextBox(key: const ValueKey('way-password'), controller: _password, secret: true, autofocus: true)),
            TkKitField(label: 'New password again', error: _error == _short ? null : _error, child: TkTextBox(key: const ValueKey('way-again'), controller: _again, secret: true)),
            TkCta(label: _busy ? 'Saving…' : 'Set password', onTap: _busy ? null : _setPassword),
          ]),
          ?other,
        ],
      (null, _) => [
          TkPageSays(
            'One more way in, that is only yours',
            icon: 'b-shield',
            line: widget.step && business != null && business.isNotEmpty ? 'Before $business opens: ${signInWayWhy[0].toLowerCase()}${signInWayWhy.substring(1)}' : signInWayWhy,
          ),
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'Add an email', sub: 'We send a link to confirm it', icon: 'b-mail', trailing: const TkGoes(), onTap: _busy ? null : () => setState(() => (_way = _Way.email, _error = null))),
              TkListRow(title: 'Set a password', sub: '12 characters or more', icon: 'b-lock', trailing: const TkGoes(), onTap: _busy ? null : () => setState(() => (_way = _Way.password, _error = null))),
              if (_passkey)
                TkListRow(title: 'Add a passkey', sub: 'Fingerprint, face or screen lock', icon: 'b-key', trailing: const TkGoes(), onTap: _busy ? null : _addPasskey),
            ],
          ),
          if (_error != null) TkErrorBox(_error!),
        ],
    };
    return TkPageScreen(
      title: widget.email ? 'Your email' : signInWayPageTitle,
      titleSize: 24,
      back: !widget.step,
      backLabel: widget.backLabel,
      description: widget.email ? null : 'Taskiem asks for it when you sign in on a new phone, with the code to your number. $noWayHere',
      children: [
        ...body,
        if (widget.step) TkMiddleWords('Back to your own chats', onTap: _busy ? null : _toYou),
        if (widget.step) TkMiddleWords('Sign out', quiet: true, onTap: _busy ? null : () => unawaited(signOutAsking(context, widget.auth))),
      ],
    );
  }
}
