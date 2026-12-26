// A change confirmed by the person (stepup.tsx useStepUp): sent as it is;
// when the server answers 403 `step_up: required` with the ways it takes
// (`methods`), confirmed with the phone's passkey where the server takes
// one and the phone has passkeys (`operation` and `target` from the same
// answer), else with a code from the authenticator app, and sent again
// with that proof. Used by a rider's bank account (riders_page.dart) and
// the business's own bank account on its invoices (invoices_page.dart).

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/passkey.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/open_money.dart' show TkCtaWords, TkSending, TkWrong, showTkOpenSheet;
import '../kit/sheet.dart' show TkCta, TkSheet;
import '../screens/sign_in.dart' show CodeBoxes;
import '../theme/theme.dart';

/// [send] with no proof; asked to confirm, with the passkey (given [auth])
/// or a code, then sent again. Closing the passkey's sheet or the code's
/// asks nothing more and changes nothing ("Not confirmed").
Future<T> withStepUp<T>(BuildContext context, String title, Future<T> Function(Map<String, Object> proof) send, {Auth? auth}) async {
  try {
    return await send(const {});
  } on ApiError catch (e) {
    if (e.status != 403 || e.body['step_up'] != 'required') rethrow;
    final methods = ((e.body['methods'] as List?) ?? const []).whereType<String>().toList();
    final byPasskey = auth != null && methods.contains('passkey') && await passkeys.available();
    if (byPasskey) {
      final op = e.body['operation'], target = e.body['target'];
      try {
        final proof = await passkeyProof(auth, op is String ? op : '', target is String ? target : '');
        return await send({'passkey': proof});
      } on PasskeyCancelled {
        if (!methods.contains('totp')) throw ApiError(400, {'error': 'Not confirmed: nothing was changed.'});
        // A code instead, where the server takes one.
      }
    }
    if (!methods.contains('totp')) {
      throw ApiError(403, {
        'error': methods.contains('passkey')
            ? (auth == null
                  ? 'This change is confirmed with your passkey, which the app does not use yet. Make it on a device with your passkey.'
                  : 'This change is confirmed with your passkey, and this phone cannot use passkeys. Make it on a device with your passkey.')
            : '${e.message} Go to Account.',
      });
    }
    if (!context.mounted) rethrow;
    final out = await showTkOpenSheet<_Confirmed<T>>(context, (_) => _StepUp<T>(what: title, send: send));
    if (out == null) throw ApiError(400, {'error': 'Not confirmed: nothing was changed.'});
    return out();
  }
}

/// What came of it: gives it, or throws what went wrong.
typedef _Confirmed<T> = T Function();

class _StepUp<T> extends StatefulWidget {
  const _StepUp({required this.what, required this.send});

  /// What is being changed ("Your bank account"), over the title.
  final String what;
  final Future<T> Function(Map<String, Object> proof) send;

  @override
  State<_StepUp<T>> createState() => _StepUpState<T>();
}

class _StepUpState<T> extends State<_StepUp<T>> with TkSending {
  final _code = TextEditingController();
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _code.dispose();
    super.dispose();
  }

  Future<void> _confirm() async {
    if (_busy || _code.text.length != 6) return;
    setState(() => (_busy = true, _error = null));
    final route = ModalRoute.of(context);
    bool here() => mounted && (route?.isActive ?? true);
    // Put away as it goes, who asked is still told what came of it: never
    // that nothing was changed.
    Future<_Confirmed<T>> go() async {
      try {
        final v = await widget.send({'totp': _code.text});
        return () => v;
      } on Object catch (e) {
        if (here()) rethrow;
        return () => throw e;
      }
    }

    try {
      final out = await keeping(go());
      if (mounted && here()) Navigator.of(context).pop(out);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    const asked = 'Code from your authenticator app';
    return TkSheet(
      title: 'Confirm it is you',
      crumb: widget.what,
      fit: true,
      bareFooter: true,
      footer: TkCtaWords(
        cta: TkCta(label: _busy ? 'Confirming…' : 'Confirm', onTap: _busy || _code.text.length != 6 ? null : _confirm),
        label: 'Cancel',
        onTap: _busy ? null : () => Navigator.of(context).pop(),
      ),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(20, 0, 20, 22),
        children: [
          Text('The confirmation is good for this change only.', style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
          const SizedBox(height: 22),
          ExcludeSemantics(child: Text(asked, style: tkText(size: 15, weight: 550, lineHeight: 1.4, color: t.text))),
          const SizedBox(height: 6),
          CodeBoxes(controller: _code, lined: true, wrong: _error != null, hint: asked, onChanged: (_) => setState(() => _error = null), onSubmitted: (_) => _confirm()),
          if (_error case final e?) Padding(padding: const EdgeInsets.only(top: 12), child: TkWrong(e)),
        ],
      ),
    );
  }
}
