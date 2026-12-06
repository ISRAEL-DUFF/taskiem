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
  const PinAsk({required this.line, required this.submit, this.title = 'Enter your PIN', this.note, this.fingerprint = false, this.passkey = false});
  final String title;

  /// What it confirms: "₦45,000 to CHIDI OKEKE".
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
    await showTkSheet<PinOutcome>(context, (_) => PinPadSheet(ask: ask)) ?? PinOutcome.cancelled;

class PinPadSheet extends StatelessWidget {
  const PinPadSheet({super.key, required this.ask});
  final PinAsk ask;

  @override
  Widget build(BuildContext context) {
    void close(PinOutcome o) => Navigator.of(context).pop(o);
    return TkSheet(
      title: ask.title,
      sub: ask.line,
      body: Padding(
        padding: const EdgeInsets.fromLTRB(16, 18, 16, 8),
        child: PinEntry(
          submit: (pin) async {
            final answer = await ask.submit(pin);
            if (!context.mounted) return answer;
            switch (answer) {
              case PinOk():
                close(PinOutcome.done);
              case PinStop():
                close(PinOutcome.cancelled);
              case PinWrong():
                break;
            }
            return answer;
          },
          note: ask.note,
          onFingerprint: ask.fingerprint ? () => close(PinOutcome.fingerprint) : null,
          foot: (busy) => Row(
            children: [
              if (ask.passkey) TkTextButton(label: 'Use passkey instead', onTap: busy ? null : () => close(PinOutcome.passkey)),
              const Spacer(),
              TkTextButton(label: 'Forgot PIN?', onTap: busy ? null : () => close(PinOutcome.forgot)),
            ],
          ),
        ),
      ),
    );
  }
}

/// Four dots, a line for what is wrong (or [note]), and the app's own
/// number pad: the PIN sheet's, and Set PIN's and Change PIN's (the
/// cleanup's P4), so the phone's keyboard is never shown for a PIN. The
/// fourth digit calls [submit]: [PinWrong] shakes the dots, empties them
/// and says its words; anything else leaves it to the caller.
class PinEntry extends StatefulWidget {
  const PinEntry({super.key, required this.submit, this.note, this.error, this.onFingerprint, this.foot});
  final Future<PinAnswer> Function(String pin) submit;
  final String? note;

  /// Said in red from the start: why it was emptied (a pad started again).
  final String? error;

  /// The fingerprint key, bottom left; none when null.
  final VoidCallback? onFingerprint;

  /// Under the pad (other ways, Forgot PIN?), given whether it is busy.
  final Widget Function(bool busy)? foot;

  @override
  State<PinEntry> createState() => _PinEntryState();
}

class _PinEntryState extends State<PinEntry> with SingleTickerProviderStateMixin {
  String _typed = '';
  bool _busy = false;
  late String? _error = widget.error;
  late final AnimationController _shake = AnimationController(vsync: this, duration: const Duration(milliseconds: 380));

  @override
  void dispose() {
    _shake.dispose();
    super.dispose();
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
    final answer = await widget.submit(_typed);
    if (!mounted) return;
    switch (answer) {
      case PinWrong(:final words):
        unawaited(HapticFeedback.heavyImpact());
        setState(() => (_busy = false, _typed = '', _error = words));
        unawaited(_shake.forward(from: 0));
      case PinOk() || PinStop():
        setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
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
              if (i > 0) const SizedBox(width: 22),
              AnimatedContainer(
                duration: const Duration(milliseconds: 120),
                width: 16,
                height: 16,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: i < _typed.length ? t.text : null,
                  border: i < _typed.length ? null : Border.all(color: _error != null ? t.danger : t.muted, width: 2),
                ),
              ),
            ],
          ],
        ),
      ),
    );
    Widget key(String k) {
      final digit = RegExp(r'^\d$').hasMatch(k);
      final label = switch (k) {
        'del' => 'Delete a digit',
        'finger' => 'Use fingerprint instead',
        _ => k,
      };
      final onTap = _busy ? null : (k == 'finger' ? widget.onFingerprint : () => unawaited(_key(k)));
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
                  height: 56,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(color: digit ? look.soft : null, borderRadius: BorderRadius.circular(14)),
                  child: switch (k) {
                    'del' => TkIcon('back', size: 24, stroke: 2, color: t.text),
                    'finger' => TkIcon('fingerprint', size: 26, stroke: 1.9, color: look.accent),
                    _ => Text(k, style: tkText(size: 26, weight: 500, color: t.text)),
                  },
                ),
              ),
            ),
          ),
        ),
      );
    }

    Widget row(List<String> ks) => Row(children: [for (final k in ks) k.isEmpty ? const Expanded(child: SizedBox(height: 66)) : key(k)]);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        dots,
        // Two lines' room; a longer note (why the fingerprint did not do
        // it) takes a third.
        ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 40),
          child: Center(
            child: _busy
                ? Text('Checking…', style: tkText(size: 14, color: t.muted))
                : Text(_error ?? widget.note ?? '', textAlign: TextAlign.center, maxLines: 3, style: tkText(size: 14, lineHeight: 1.3, color: _error != null ? t.danger : t.muted)),
          ),
        ),
        row(['1', '2', '3']),
        row(['4', '5', '6']),
        row(['7', '8', '9']),
        row([widget.onFingerprint != null ? 'finger' : '', '0', 'del']),
        if (widget.foot case final foot?) ...[const SizedBox(height: 8), foot(_busy)],
      ],
    );
  }
}
