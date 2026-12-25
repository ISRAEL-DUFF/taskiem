// The PIN sheet (the founder, 2 December 2026: "the PIN is entered only at
// the confirmation screen when the user taps Pay, then the PIN sheet slides
// in"): as a bank app asks, never before. It rises over the confirmation
// with what it pays and to whom, four dots and the app's own number pad
// (the phone's keyboard is never shown: no suggestions, no clipboard). The
// fourth digit sends it; a wrong PIN shakes the dots, empties them and
// says how many tries are left. The fingerprint key on the pad and "Use
// passkey instead" close it for the other way; "Forgot PIN?" opens the
// PIN's own page. What it confirms is the caller's ([PinAsk.submit]).

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/services.dart' show HapticFeedback;
import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/mobile.dart' show TkRoute;
import '../kit/open.dart';
import '../kit/sheet.dart';
import '../kit/tap_area.dart';
import '../app/auth.dart';
import '../screens/you_pin.dart' show PinScreen, pinDigits;
import '../theme/look.dart';
import '../theme/theme.dart';

/// What the PIN sheet's submit answers: paid (the sheet closes), wrong
/// (it stays, emptied, with the words), or stop (it closes: the caller
/// says why, another way).
sealed class PinAnswer {
  const PinAnswer();
}

class PinOk extends PinAnswer {
  const PinOk();
}

class PinWrong extends PinAnswer {
  const PinWrong(this.words);
  final String words;
}

class PinStop extends PinAnswer {
  const PinStop();
}

/// How the PIN sheet closed.
enum PinOutcome { done, cancelled, fingerprint, passkey, forgot }

/// What the PIN sheet asks for.
class PinAsk {
  const PinAsk({required this.line, required this.submit, this.title, this.note, this.fingerprint = false, this.passkey = false, this.head, this.tight = false, this.passkeyWords = 'Use passkey'});
  /// What the sheet is titled, over [line]; [line] itself when null.
  final String? title;

  /// Over the dots: what else the sheet says before the PIN (a bill paid
  /// from the wallet: how it goes, the balance, a warning). The sheet's
  /// body scrolls then.
  final Widget? head;

  /// A long head (an account number in full): lower keys on a short phone.
  final bool tight;

  /// The passkey's words on the sheet.
  final String passkeyWords;

  /// What it confirms: "Pay ₦45,000 to Chidi Okeke".
  final String line;

  /// Under the pad: the PIN's limit now.
  final String? note;

  /// The other ways offered on the sheet.
  final bool fingerprint;
  final bool passkey;
  final Future<PinAnswer> Function(String pin) submit;
}

/// "Forgot PIN?": the PIN's own page (a new one is set behind a code to
/// the phone, a passkey or an authenticator).
void openPinSettings(BuildContext context, Auth auth) => unawaited(Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => PinScreen(auth: auth, backLabel: 'Back'))));

/// Slides the PIN sheet in over [context]; how it closed.
Future<PinOutcome> askPin(BuildContext context, PinAsk ask) async =>
    await showTkSheet<PinOutcome>(context, (_) => TkAppLook(child: TkOpen(child: PinPadSheet(ask: ask)))) ?? PinOutcome.cancelled;

class PinPadSheet extends StatefulWidget {
  const PinPadSheet({super.key, required this.ask});
  final PinAsk ask;

  @override
  State<PinPadSheet> createState() => _PinPadSheetState();
}

class _PinPadSheetState extends State<PinPadSheet> with SingleTickerProviderStateMixin {
  String _typed = '';
  bool _busy = false;
  String? _error;
  late final AnimationController _shake = AnimationController(vsync: this, duration: const Duration(milliseconds: 380));

  @override
  void dispose() {
    _shake.dispose();
    super.dispose();
  }

  void _close(PinOutcome o) {
    if (mounted) Navigator.of(context).pop(o);
  }

  Future<void> _key(String k) async {
    if (_busy) return;
    unawaited(HapticFeedback.selectionClick());
    setState(() {
      _error = null;
      if (k == 'del') {
        if (_typed.isNotEmpty) _typed = _typed.substring(0, _typed.length - 1);
      } else if (_typed.length < pinDigits) {
        _typed += k;
      }
    });
    if (_typed.length < pinDigits) return;
    setState(() => _busy = true);
    final answer = await widget.ask.submit(_typed);
    if (!mounted) return;
    switch (answer) {
      case PinOk():
        _close(PinOutcome.done);
      case PinStop():
        _close(PinOutcome.cancelled);
      case PinWrong(:final words):
        unawaited(HapticFeedback.heavyImpact());
        setState(() => (_busy = false, _typed = '', _error = words));
        unawaited(_shake.forward(from: 0));
    }
  }

  String get _note => widget.ask.note ?? '';

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final a = widget.ask;
    // A long head on a short phone: lower keys, so the ways under them show.
    final keyHeight = a.tight && MediaQuery.sizeOf(context).height < 900 ? 50.0 : 60.0;
    final dots = AnimatedBuilder(
      animation: _shake,
      builder: (context, child) => Transform.translate(offset: Offset(math.sin(_shake.value * math.pi * 6) * 10 * (1 - _shake.value), 0), child: child),
      child: Semantics(
        liveRegion: true,
        label: '${_typed.length} of $pinDigits digits typed',
        excludeSemantics: true,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            for (var i = 0; i < pinDigits; i++) ...[
              if (i > 0) const SizedBox(width: 18),
              AnimatedContainer(
                duration: const Duration(milliseconds: 120),
                width: 15,
                height: 15,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: i < _typed.length ? look.on : null,
                  border: i < _typed.length ? null : Border.all(color: _error != null ? look.redInk : tkPinEdge(context), width: 2),
                ),
              ),
            ],
          ],
        ),
      ),
    );
    Widget key(String k) {
      final label = switch (k) {
        'del' => 'Delete a digit',
        'finger' => 'Use fingerprint instead',
        _ => k,
      };
      final onTap = _busy ? null : (k == 'finger' ? () => _close(PinOutcome.fingerprint) : () => unawaited(_key(k)));
      return Expanded(
        child: Padding(
          padding: const EdgeInsets.all(5),
          child: TapArea(
            child: Semantics(
              button: true,
              label: label,
              excludeSemantics: true,
              onTap: onTap,
              child: TkPress(
                onTap: onTap,
                scale: 0.94,
                child: Container(
                  height: keyHeight,
                  alignment: Alignment.center,
                  // Hit anywhere in it: no box is drawn.
                  color: const Color(0x00000000),
                  child: switch (k) {
                    'del' => TkIcon('back', size: 26, stroke: 1.9, color: t.text),
                    'finger' => TkIcon('fingerprint', size: 28, stroke: 1.9, color: look.accent),
                    _ => Text(k, style: tkText(size: 29, weight: 500, lineHeight: 1.2, color: t.text)),
                  },
                ),
              ),
            ),
          ),
        ),
      );
    }

    Widget row(List<String> ks) => Row(children: [for (final k in ks) k.isEmpty ? Expanded(child: SizedBox(height: keyHeight + 10)) : key(k)]);
    return TkSheet(
      title: a.title ?? a.line,
      sub: a.title == null ? null : a.line,
      body: _scroll(
        a.head != null,
        Padding(
        padding: EdgeInsets.fromLTRB(16, a.head == null ? 26 : 12, 16, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: a.head != null ? MainAxisSize.min : MainAxisSize.max,
          children: [
            if (a.head != null) ...[a.head!, const SizedBox(height: 22)],
            dots,
            const SizedBox(height: 14),
            // Room for the words and a line under them (the PIN's limit,
            // what was wrong), so the pad does not move as they come.
            ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 48),
              child: Column(
                children: [
                  Text(_busy ? 'Checking…' : 'Enter your PIN', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                  if (!_busy && (_error ?? _note).isNotEmpty)
                    Text(_error ?? _note, textAlign: TextAlign.center, maxLines: 3, style: tkText(size: 14, lineHeight: 1.35, color: _error != null ? look.redInk : t.muted)),
                ],
              ),
            ),
            row(['1', '2', '3']),
            row(['4', '5', '6']),
            row(['7', '8', '9']),
            row([a.fingerprint ? 'finger' : '', '0', 'del']),
            const SizedBox(height: 8),
            // With large text the two go one under the other, never off
            // the sheet.
            if (a.passkey)
              Wrap(
                alignment: WrapAlignment.spaceBetween,
                children: [
                  TkTextButton(label: a.passkeyWords, onTap: _busy ? null : () => _close(PinOutcome.passkey)),
                  TkTextButton(label: 'Forgot PIN?', onTap: _busy ? null : () => _close(PinOutcome.forgot)),
                ],
              )
            else
              Row(
                children: [
                  const Spacer(),
                  TkTextButton(label: 'Forgot PIN?', onTap: _busy ? null : () => _close(PinOutcome.forgot)),
                ],
              ),
          ],
        ),
      ),
      ),
    );
  }

  /// With a head, the sheet's words and pad scroll (large text, a
  /// warning); without, as it always was.
  Widget _scroll(bool on, Widget child) => on ? SingleChildScrollView(child: child) : child;
}
