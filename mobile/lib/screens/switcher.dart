// The switcher (docs/spec/taskiem-for-everyone.md §5.4, §6): **You**, then
// each of the person's businesses (a workflows workspace with its mark),
// a locked one with what it needs. Choosing one moves this phone's session
// there (POST /v1/me/switch), asking first for what the business's rules
// want: a passkey, or a second proof on a new phone (a passkey, a link to
// the person's email, or their password; never the PIN, which pays and
// approves only). Single sign-on is the web's.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../kit/mobile.dart';
import '../kit/open_money.dart' show TkQuiet, TkWrong, showTkOpenSheet;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_settings.dart' show TkAsks, TkMiddleWords;
import '../kit/icon.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import '../voice/voice_sign_out.dart' show signOutAsking, switchAsking;
import 'second_proof.dart';
import 'start_something.dart';

/// What a lock asks, in a few words under the business's name.
String lockWords(Object? lock) => switch (lock) {
      'sso_required' => 'Opens with your organisation\'s sign-in',
      'passkey_required' => 'Opens with your passkey',
      'second_proof_required' => 'New device: prove it\'s you to open it',
      _ => '',
    };

/// The businesses a person is shown: never their own money space (a
/// tenant of kind `personal`, personal-money.md §4), which the server does
/// not list either.
List<BusinessEntry> businessesOnly(List<BusinessEntry>? all) => [for (final b in all ?? const <BusinessEntry>[]) if (b.kind != 'personal') b];

/// The line under a business in the switcher.
String businessLine(BusinessEntry b) {
  if (b.current == true) return b.kind == 'workflows' ? 'Workflows · open now' : 'Open now';
  if (b.locked) return lockWords(b.lock);
  return b.kind == 'workflows' ? 'Workflows' : 'Business';
}

/// Opens the switcher over [context]; [open] switches to that business at
/// once, asking for its step if it has one.
Future<void> showSwitcher(BuildContext context, Auth auth, {BusinessEntry? open}) => showTkOpenSheet<void>(context, (_) => SwitcherSheet(auth: auth, open: open));

/// A business's step asked for outside the switcher (an invitation
/// accepted): the step's sheet, then the business.
Future<void> showBusinessStep(BuildContext context, Auth auth, {required BusinessEntry to, required String need, ProofWays? ways}) =>
    showTkOpenSheet<void>(context, (_) => SwitcherSheet(auth: auth, to: to, need: need, ways: ways));

class SwitcherSheet extends StatefulWidget {
  const SwitcherSheet({super.key, required this.auth, this.businesses, this.to, this.need, this.ways, this.open});
  final Auth auth;

  /// The businesses to show (a test's); else read from the server.
  final List<BusinessEntry>? businesses;

  /// Opened on a business's step at once (an invitation accepted whose
  /// business asks for one first): the business, the step and its ways.
  final BusinessEntry? to;
  final String? need;
  final ProofWays? ways;

  /// A business to switch to at once (a row of **Your businesses** on You).
  final BusinessEntry? open;

  @override
  State<SwitcherSheet> createState() => _SwitcherSheetState();
}

class _SwitcherSheetState extends State<SwitcherSheet> {
  late List<BusinessEntry>? _list = (widget.businesses ?? widget.auth.me?.businesses) == null ? null : businessesOnly(widget.businesses ?? widget.auth.me?.businesses);
  bool _busy = false;
  String? _error;

  /// The business asking for a step first, and the step.
  late BusinessEntry? _to = widget.to;
  late String? _need = widget.need;
  late ProofWays? _ways = widget.ways;

  @override
  void initState() {
    super.initState();
    if (widget.businesses == null) _load();
    final open = widget.open;
    if (open != null) WidgetsBinding.instance.addPostFrameCallback((_) => mounted ? _pick(open) : null);
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listBusinesses();
      if (mounted) setState(() => _list = businessesOnly(r.businesses));
    } on Object {
      // What /v1/me said stands.
    }
  }

  /// Runs [f], its failure said; a business's rules asking for a step
  /// open that step.
  Future<void> _run(Future<void> Function() f) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await f();
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet.
    } on ApiError catch (e) {
      if (!mounted) return;
      if (e.has('second_proof_required')) {
        final w = e.body['ways'];
        _need = 'second_proof_required';
        _ways = w is Map ? ProofWays.of(w) : ProofWays.ofMe(widget.auth.me);
      } else if (e.has('passkey_required')) {
        _need = 'passkey_required';
      } else if (e.has('sso_required')) {
        _need = 'sso_required';
      } else {
        _error = e.message;
      }
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    } on Object {
      _error = 'Something went wrong. Try again.';
    }
    if (mounted) setState(() => _busy = false);
  }

  void _pick(BusinessEntry? b) {
    if (_busy) return;
    final auth = widget.auth;
    if (b == null) {
      if (auth.personal) return Navigator.of(context).pop();
      unawaited(() async {
        if (!await switchAsking(context, auth) || !mounted) return;
        _run(auth.switchToYou);
      }());
      return;
    }
    if (b.current == true) return Navigator.of(context).pop();
    unawaited(() async {
      // Recordings of this business waiting on the phone: asked first.
      if (!await switchAsking(context, auth) || !mounted) return;
      setState(() {
        _to = b;
        _need = null;
      });
      _run(() => auth.switchTo(b.id));
    }());
  }

  /// A business that opens only with a passkey: signing in with the one
  /// on this phone meets its rule; then the business opens.
  void _passkey() {
    final auth = widget.auth, to = _to!;
    _run(() async {
      await signInWithPasskey(auth);
      await auth.switchTo(to.id);
    });
  }

  /// Another of one's own: a business, or workflows.
  void _startOne() {
    final nav = Navigator.of(context);
    nav.pop();
    unawaited(nav.push<void>(TkRoute<void>(pageBuilder: (_, _, _) => StartSomethingScreen(auth: widget.auth))));
  }

  /// Out of Taskiem, to come back with the organisation's sign-in.
  void _signOut() {
    final nav = Navigator.of(context);
    final under = nav.context;
    nav.pop();
    unawaited(signOutAsking(under, widget.auth));
  }

  void _back() {
    // Opened on the step (an invitation): back closes it.
    if (widget.to != null) {
      Navigator.of(context).maybePop();
      return;
    }
    setState(() {
      _to = null;
      _need = null;
      _error = null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final need = _need;
    if (need != null && _to != null) return _step(context, _to!, need);
    final t = TkTheme.tokens(context);
    final list = _list ?? const <BusinessEntry>[];
    final you = widget.auth.personal;
    final name = (widget.auth.me?.user?.name ?? '').trim();
    return TkSheet(
      title: 'Switch to',
      fit: true,
      body: TkFormBody(
        children: [
          TkPanel(
            children: [
              TkListRow(
                title: 'You',
                letters: name.isEmpty ? 'You' : name,
                sub: you ? 'Open now' : 'Your own chats and orders',
                trailing: you ? const TkTaskRing(done: true) : null,
                onTap: () => _pick(null),
              ),
              for (final b in list)
                TkListRow(
                  title: b.name,
                  sub: businessLine(b),
                  subLines: 2,
                  letters: b.name,
                  trailing: b.current == true
                      ? const TkTaskRing(done: true)
                      : b.locked
                      ? ExcludeSemantics(child: SizedBox(width: 27, child: Center(child: TkIcon('b-lock', size: 21, stroke: 1.8, color: t.muted))))
                      : null,
                  semanticsLabel: '${b.name}, ${b.kind == 'workflows' ? 'workflows' : 'business'}${b.locked ? ', ${lockWords(b.lock)}' : ''}',
                  onTap: () => _pick(b),
                ),
              TkListRow(title: 'Start a business or workflows', titleLines: 2, face: Center(child: TkIcon('b-plus', size: 26, stroke: 1.7, color: TkLook.of(context).accent)), accent: true, onTap: _busy ? null : _startOne),
            ],
          ),
          if (_busy) const TkQuiet('Switching…'),
          if (_error != null) TkWrong(_error!),
        ],
      ),
    );
  }

  /// What the business asks before it opens.
  Widget _step(BuildContext context, BusinessEntry b, String need) {
    if (need == 'second_proof_required') {
      final auth = widget.auth;
      return TkSheet(
        title: 'Prove it\'s you',
        crumb: b.name,
        fit: true,
        onBack: _busy ? null : _back,
        body: SecondProof(
          auth: auth,
          ways: _ways ?? ProofWays.ofMe(auth.me),
          business: b.name,
          // Proved, and the session where it was: now the business opens.
          onProved: () => auth.switchTo(b.id),
        ),
      );
    }
    final sso = need == 'sso_required';
    return TkSheet(
      title: 'Open ${b.name}',
      fit: true,
      body: TkFormBody(
        children: [
          TkAsks(
            icon: sso ? 'b-lock' : 'fingerprint',
            words: sso
                ? '${b.name} asks for your organisation\'s sign-in. Sign out, then sign in to Taskiem with your organisation\'s email.'
                : '${b.name} opens with your passkey: your phone\'s fingerprint, face or PIN.',
          ),
          if (_error != null) TkWrong(_error!),
          sso ? TkCta(label: 'Sign out', waits: false, onTap: _busy ? null : _signOut) : TkCta(label: 'Use your passkey', waits: false, onTap: _busy ? null : _passkey),
          TkMiddleWords('Not now', onTap: _busy ? null : _back),
        ],
      ),
    );
  }
}
