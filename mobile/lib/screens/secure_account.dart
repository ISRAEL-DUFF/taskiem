// Someone signed in and it was not the person (the notification's "Not me",
// /you/settings/secure): one press signs every other phone and browser out,
// then what else to change. Also in You's Settings.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/groups.dart' show askSure;
import '../chat/help.dart' show HelpScreen;
import '../chat/my_chat.dart' show sayFailure;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet;
import '../kit/page.dart';
import 'forgot_password.dart';
import 'you_pin.dart' show PinScreen;

class SecureAccountScreen extends StatefulWidget {
  const SecureAccountScreen({super.key, required this.auth});
  final Auth auth;

  @override
  State<SecureAccountScreen> createState() => _SecureAccountScreenState();
}

class _SecureAccountScreenState extends State<SecureAccountScreen> {
  bool _busy = false;
  String? _error;

  /// How many others were signed out, once it is done.
  int? _done;

  Future<void> _signOutOthers() async {
    final yes = await askSure(
      context,
      title: 'Sign out everywhere else?',
      body: 'Every other phone and browser signed in as you is signed out, in all your businesses. This phone stays signed in.',
      ok: 'Sign them out',
      icon: 'b-lock',
    );
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.api.signOutOthers();
      if (mounted) setState(() => _done = r.signedOut);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final email = widget.auth.me?.user?.emailPlaceholder == true ? null : widget.auth.me?.user?.email;
    final done = _done;
    return TkPageScreen(
      title: 'Secure your account',
      backLabel: 'Back',
      children: [
        if (_error != null) TkErrorBox(_error!),
        TkSection(
          title: 'First',
          inset: 56,
          children: [
            done == null
                ? TkListRow(
                    title: 'Sign out everywhere else',
                    sub: 'Every other phone and browser. This phone stays signed in',
                    subLines: 3,
                    icon: 'b-out',
                    danger: true,
                    onTap: _busy ? null : _signOutOthers,
                  )
                : TkListRow(
                    title: 'Signed out everywhere else',
                    sub: done == 0 ? 'No other phone or browser was signed in' : 'Only this phone is signed in now',
                    icon: 'b-check-ring',
                    chevron: false,
                  ),
          ],
        ),
        TkSection(
          title: 'Then',
          inset: 56,
          children: [
            TkListRow(
              title: 'Change your PIN',
              sub: 'If someone may know it',
              icon: 'b-lock',
              trailing: const TkGoes(),
              onTap: () => tkPush<void>(context, PinScreen(auth: widget.auth, backLabel: 'Back')),
            ),
            if (email != null && email.isNotEmpty)
              TkListRow(
                title: 'Set a new password',
                sub: 'We email you a link',
                icon: 'b-key',
                trailing: const TkGoes(),
                onTap: () => tkPush<void>(context, ForgotPasswordScreen(auth: widget.auth, email: email, onBack: () => Navigator.of(context).pop())),
              ),
            TkListRow(
              title: 'Ask for help',
              sub: 'A person at Taskiem answers',
              icon: 'b-chat',
              trailing: const TkGoes(),
              onTap: () => tkPush<void>(context, HelpScreen(auth: widget.auth)),
            ),
          ],
        ),
        const TkQuiet('Taskiem never asks for your PIN, your password or a sign-in code in a chat or on a call.'),
      ],
    );
  }
}
