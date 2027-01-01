// Signing up: the web's page (web/src/pages/Signup.tsx), on
// the way in's own page as signing in. A business and its owner, signed
// in at once on this phone (a device session, docs/spec/mobile-app.md §3.6).

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/kit.dart';
import '../kit/mobile.dart' show TkListRow, TkPanel;
import '../kit/open_pages.dart' show TkGroupHead;
import '../kit/open_pay.dart' show TkTaskRing;
import 'sign_in.dart';
import 'terms.dart' show termsChanged;

/// What a business says it does, in its own words (as the web's SIGNUP_KINDS),
/// and its row's shorter words and icon (as drawn).
const signupKinds = <({String id, String label, String short, String icon})>[
  (id: 'shop', label: 'I sell things', short: 'I sell things', icon: 'b-bag'),
  (id: 'service', label: 'I bill customers for a service', short: 'I bill customers for a service', icon: 'b-receipt'),
  (id: 'delivery', label: 'I deliver for businesses', short: 'I deliver for businesses', icon: 'b-bike'),
  (id: 'school', label: 'I run a school', short: 'I run a school', icon: 'schools'),
  (id: 'workflows', label: 'Just workflows for now', short: 'Just workflows', icon: 'b-route'),
];

class SignUpScreen extends StatefulWidget {
  const SignUpScreen({super.key, this.auth, this.onSignIn, this.terms});

  final Auth? auth;
  final VoidCallback? onSignIn;

  /// The terms to agree to, when the deployment has them (GET /v1/signup);
  /// read here when not given.
  final TermsAsked? terms;

  @override
  State<SignUpScreen> createState() => _SignUpScreenState();
}

class _SignUpScreenState extends State<SignUpScreen> {
  final _tenant = TextEditingController();
  final _name = TextEditingController();
  final _email = TextEditingController();
  final _password = TextEditingController();
  String? _kind;
  bool _accept = false;
  TermsAsked? _terms;
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _terms = widget.terms;
    final a = widget.auth;
    if (_terms == null && a != null) {
      a.api.signupOptions().then((o) {
        if (mounted) setState(() => _terms = o.terms);
      }, onError: (_) {});
    }
  }

  @override
  void dispose() {
    for (final c in [_tenant, _name, _email, _password]) {
      c.dispose();
    }
    super.dispose();
  }

  /// The browser's own checks on the web form (required, lengths), said in
  /// words, before anything is sent.
  String? _missing() {
    if (_tenant.text.trim().length < 2) return 'Give your business or organisation a name.';
    if (_kind == null) return 'Choose what your business does.';
    if (!_email.text.contains('@')) return 'Give your email.';
    if (_password.text.length < 12) return 'Your password needs at least 12 characters.';
    if (_terms != null && !_accept) return 'Agree to the terms and privacy notice to go on.';
    return null;
  }

  Future<void> _submit() async {
    final a = widget.auth;
    if (a == null || _busy) return;
    FocusManager.instance.primaryFocus?.unfocus();
    final missing = _missing();
    if (missing != null) return setState(() => _error = missing);
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final r = await a.api.signup(
        body: SignupRequest(
          tenant: _tenant.text.trim(),
          name: _name.text.trim(),
          email: _email.text.trim(),
          password: _password.text,
          acceptTerms: _accept,
          termsVersion: _terms?.termsVersion,
          privacyVersion: _terms?.privacyVersion,
          kinds: _kind == 'workflows' ? const [] : [_kind!],
          bearer: true,
          device: await a.store.device(),
        ),
      );
      await a.signedInWith(r.token);
    } on ApiError catch (e) {
      _error = e.message;
      // Others came into force meanwhile: those are read and ticked.
      if (termsChanged(e) case final terms?) {
        _terms = terms;
        _accept = false;
      }
    } on Offline {
      _error = 'You’re offline. Check your connection and try again.';
    } catch (_) {
      _error = 'Something went wrong. Try again.';
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) => WayIn(
    small: true,
    title: 'Start with Taskiem',
    // Email signs up a business; a personal account is the phone's
    // (decision 0068), as the web's form says.
    line: 'For a business, with an email and a password. Only buying from or chatting with businesses? Use your phone number.',
    children: [
      TkField(label: 'Business or organisation name', controller: _tenant, autofocus: true, autofill: const [AutofillHints.organizationName]),
      Semantics(
        label: 'What does your business do?',
        container: true,
        explicitChildNodes: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const ExcludeSemantics(child: TkGroupHead('What does your business do?')),
            TkPanel(inset: 56, children: [for (final k in signupKinds) KindRow(kind: k, on: _kind == k.id, onTap: () => setState(() => _kind = k.id))]),
          ],
        ),
      ),
      const TkGroupHead('You'),
      TkField(label: 'Your name', controller: _name, autofill: const [AutofillHints.name]),
      const SizedBox(height: 17),
      TkField(label: 'Email', controller: _email, keyboard: TextInputType.emailAddress, autofill: const [AutofillHints.email]),
      const SizedBox(height: 17),
      TkField(label: 'Password', controller: _password, obscure: true, autofill: const [AutofillHints.newPassword]),
      const WayInHint('At least 12 characters. A short sentence is easy to remember.'),
      if (_terms != null) ...[
        const SizedBox(height: 24),
        WayInTerms(on: _accept, url: _terms?.url, onTap: () => setState(() => _accept = !_accept)),
      ],
      WayInError(_error),
      AuthButton(label: _busy ? 'Creating…' : 'Create account', enabled: !_busy, onTap: _submit),
      WayInOther(words: 'Already have an account?', label: 'Sign in', onTap: widget.onSignIn),
    ],
  );
}

/// A kind of business to choose: its icon, short words and a ring that is
/// ticked once chosen.
class KindRow extends StatelessWidget {
  const KindRow({super.key, required this.kind, required this.on, required this.onTap});
  final ({String id, String label, String short, String icon}) kind;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    selected: on,
    inMutuallyExclusiveGroup: true,
    label: kind.label,
    onTap: onTap,
    excludeSemantics: true,
    child: TkListRow(title: kind.short, icon: kind.icon, chevron: false, trailing: TkTaskRing(done: on), onTap: onTap),
  );
}
