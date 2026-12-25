// A forgotten password, in the app (as drawn): the email asked for, a link
// sent to it (POST /v1/auth/password/forgot), and the link, opened on this
// phone (https://<server>/reset-password#token=…), opens Choose a new
// password here (POST /v1/auth/password/reset); then signing in with it.
// The server answers the same whoever the email belongs to, and the new
// password signs every session out; it does not sign in.

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/kit.dart';
import '../kit/open_money.dart' show TkSaid;
import '../theme/theme.dart';
import 'sign_in.dart';

/// The least a password may be (the server's minPasswordLen).
const minPasswordLength = 12;

/// What is wrong with a new password typed twice, or null when it will do.
String? newPasswordProblem(String a, String b) {
  if (a.length < minPasswordLength) return 'At least $minPasswordLength characters.';
  if (a != b) return 'The two are not the same.';
  return null;
}

String _said(Object e) => switch (e) {
  ApiError(:final message) => message,
  Offline() => 'You’re offline. Check your connection and try again.',
  _ => 'Something went wrong. Try again.',
};

/// Reset your password, then Check your email.
class ForgotPasswordScreen extends StatefulWidget {
  const ForgotPasswordScreen({super.key, this.auth, required this.onBack, this.email = ''});
  final Auth? auth;
  final VoidCallback onBack;

  /// What was typed on the sign-in card, to start from.
  final String email;

  @override
  State<ForgotPasswordScreen> createState() => _ForgotPasswordScreenState();
}

class _ForgotPasswordScreenState extends State<ForgotPasswordScreen> {
  late final _email = TextEditingController(text: widget.email);
  String? _sentTo;
  String? _error;
  bool _busy = false;
  bool _again = false;

  @override
  void dispose() {
    _email.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final a = widget.auth;
    final email = _email.text.trim();
    if (a == null || _busy) return;
    if (!email.contains('@')) {
      setState(() => _error = 'Enter the email you sign in with.');
      return;
    }
    FocusManager.instance.primaryFocus?.unfocus();
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await a.transport.send('POST', '/v1/auth/password/forgot', body: {'email': email});
      if (mounted) setState(() => _sentTo = email);
    } on Object catch (e) {
      if (mounted) setState(() => _error = _said(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _openMail() async {
    if (!await openMailApp() && mounted) {
      setState(() => _error = 'Open your email app and find the email from Taskiem.');
    }
  }

  @override
  Widget build(BuildContext context) {
    final to = _sentTo;
    if (to != null) {
      return WayIn(
        small: true,
        mark: 'b-mail',
        title: 'Check your email',
        line: 'If $to belongs to an account that signs in with a password, a link to reset it is on its way. It works once, for 30 minutes.',
        live: true,
        children: [
          Builder(
            builder: (context) => Text('Open it on this phone: it opens Taskiem here.', textAlign: TextAlign.center, style: tkText(size: 15.5, lineHeight: 1.45, color: TkTheme.tokens(context).muted)),
          ),
          if (_again) const Padding(padding: EdgeInsets.only(top: 22), child: TkSaid(['Sent again. The newest link is the one that works.'])),
          WayInError(_error),
          AuthButton(label: 'Open your email app', onTap: _openMail),
          const SizedBox(height: 6),
          AuthLink(
            label: 'Send it again',
            onTap: _busy
                ? null
                : () async {
                    await _send();
                    if (mounted && _error == null) setState(() => _again = true);
                  },
          ),
          AuthLink(label: 'Back to sign in', onTap: widget.onBack),
        ],
      );
    }
    return WayIn(
      small: true,
      title: 'Reset your password',
      line: 'Enter the email you sign in with. If it signs in with a password, we email a link to choose a new one.',
      children: [
        TkField(
          label: 'Email',
          hint: 'you@business.com',
          controller: _email,
          autofocus: widget.email.isEmpty,
          keyboard: TextInputType.emailAddress,
          autofill: const [AutofillHints.email],
          onSubmitted: (_) => _send(),
        ),
        WayInError(_error),
        AuthButton(label: _busy ? 'Sending…' : 'Email me a link', enabled: !_busy, onTap: _send),
        const SizedBox(height: 6),
        AuthLink(label: 'Back to sign in', onTap: widget.onBack),
      ],
    );
  }
}

/// Choose a new password (from the email's link), then Password saved:
/// signing in with it.
class ResetPasswordScreen extends StatefulWidget {
  const ResetPasswordScreen({super.key, this.auth, required this.token, required this.onDone});
  final Auth? auth;

  /// The link's token (after #token=).
  final String token;

  /// Back to signing in (or, signed in, away): the link is spent or not wanted.
  final VoidCallback onDone;

  @override
  State<ResetPasswordScreen> createState() => _ResetPasswordScreenState();
}

class _ResetPasswordScreenState extends State<ResetPasswordScreen> {
  final _a = TextEditingController();
  final _b = TextEditingController();
  final _email = TextEditingController();
  bool _saved = false;
  bool _busy = false;
  bool _tried = false;
  String? _error;

  @override
  void dispose() {
    _a.dispose();
    _b.dispose();
    _email.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final a = widget.auth;
    if (a == null || _busy) return;
    setState(() => _tried = true);
    if (newPasswordProblem(_a.text, _b.text) != null) return;
    FocusManager.instance.primaryFocus?.unfocus();
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await a.transport.send('POST', '/v1/auth/password/reset', body: {'token': widget.token, 'password': _a.text});
      if (mounted) setState(() => _saved = true);
    } on Object catch (e) {
      if (mounted) setState(() => _error = _said(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _signIn() async {
    final a = widget.auth;
    if (a == null || _busy) return;
    FocusManager.instance.primaryFocus?.unfocus();
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await a.signIn(_email.text.trim(), _a.text);
    } on Object catch (e) {
      if (mounted) setState(() => _error = _said(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_saved) {
      return WayIn(
        small: true,
        mark: 'b-check',
        title: 'Password saved',
        line: 'Sign in with your email and this password.',
        live: true,
        children: [
          TkField(
            label: 'Email',
            hint: 'you@business.com',
            controller: _email,
            autofocus: true,
            keyboard: TextInputType.emailAddress,
            autofill: const [AutofillHints.username, AutofillHints.email],
          ),
          const SizedBox(height: 17),
          // The new one, already in: the person only adds their email.
          TkField(label: 'Password', controller: _a, obscure: true, autofill: const [AutofillHints.password], onSubmitted: (_) => _signIn()),
          WayInError(_error),
          AuthButton(label: _busy ? 'Signing in…' : 'Sign in', enabled: !_busy, onTap: _signIn),
          const SizedBox(height: 6),
          AuthLink(label: 'Back to sign in', onTap: widget.onDone),
        ],
      );
    }
    final problem = _tried ? newPasswordProblem(_a.text, _b.text) : null;
    return WayIn(
      small: true,
      title: 'Choose a new password',
      line: 'Every session of yours is signed out.',
      children: [
        TkField(
          label: 'New password',
          controller: _a,
          autofocus: true,
          obscure: true,
          autofill: const [AutofillHints.newPassword],
          onChanged: (_) => setState(() {}),
        ),
        const SizedBox(height: 17),
        TkField(
          label: 'New password again',
          hint: 'The same again',
          controller: _b,
          obscure: true,
          autofill: const [AutofillHints.newPassword],
          onChanged: (_) => setState(() {}),
          onSubmitted: (_) => _save(),
        ),
        if (problem == null)
          const WayInHint('At least $minPasswordLength characters. A short sentence is easy to remember.')
        else
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Builder(builder: (context) => Text(problem, style: tkText(size: 14, weight: 600, lineHeight: 1.42, color: TkTheme.tokens(context).danger))),
          ),
        WayInError(_error),
        AuthButton(label: _busy ? 'Saving…' : 'Save the new password', enabled: !_busy, onTap: _save),
        const SizedBox(height: 6),
        AuthLink(label: 'Back to sign in', onTap: widget.onDone),
      ],
    );
  }
}
