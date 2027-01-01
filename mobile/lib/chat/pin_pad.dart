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
import '../kit/modal.dart' show showTkToast;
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
  const PinAsk({required this.line, required this.submit, this.title, this.note, this.fingerprint = false, this.passkey = false, this.head, this.tight = false, this.passkeyWords = 'Use passkey', this.lead, this.digits = pinDigits, this.prompt = 'Enter your PIN', this.wrong, this.forgotWords = 'Forgot PIN?', this.foot});

  /// A business app's own PIN (biz_app_turns.dart): whose it is before the
  /// title, how many digits, what is said under the dots, what was wrong
  /// before it opened, and the line under the pad. No [forgotWords], no way
  /// to say so.
  final Widget? lead, foot;
  final int digits;
  final String prompt, forgotWords;
  final String? wrong;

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

/// Slides the PIN sheet in over [context]; how it closed. Put away (its ×,
/// back, the veil, a swipe) while a PIN is being checked, the money may be
/// going: the answer is waited for, and is what this answers.
Future<PinOutcome> askPin(BuildContext context, PinAsk ask) async {
  final sent = PinSent();
  final how = await showTkSheet<PinOutcome>(context, (_) => TkAppLook(child: TkOpen(child: PinPadSheet(ask: ask, sent: sent))));
  final going = sent.answer;
  if (going == null) return how ?? PinOutcome.cancelled;
  switch (await going) {
    case PinOk():
      return PinOutcome.done;
    case PinWrong(:final words):
      // The sheet that would say so is gone.
      if (context.mounted) showTkToast(context, words, error: true);
      return PinOutcome.cancelled;
    case PinStop():
      return PinOutcome.cancelled;
  }
}

/// A PIN sent and not answered on the sheet yet.
class PinSent {
  Future<PinAnswer>? answer;
}

class PinPadSheet extends StatefulWidget {
  const PinPadSheet({super.key, required this.ask, this.sent});
  final PinAsk ask;
  final PinSent? sent;

  @override
  State<PinPadSheet> createState() => _PinPadSheetState();
}

class _PinPadSheetState extends State<PinPadSheet> with SingleTickerProviderStateMixin {
  String _typed = '';
  bool _busy = false;
  late String? _error = widget.ask.wrong;
  late final AnimationController _shake = AnimationController(vsync: this, duration: const Duration(milliseconds: 380));

  @override
  void dispose() {
    _shake.dispose();
    super.dispose();
  }

  void _close(PinOutcome o) {
    if (!mounted) return;
    final route = ModalRoute.of(context);
    if (route == null || route.isCurrent) {
      Navigator.of(context).pop(o);
    } else if (route.isActive) {
      // Something opened over it meanwhile: this sheet goes, that stays.
      Navigator.of(context).removeRoute(route, o);
    }
  }

  Future<void> _key(String k) async {
    if (_busy) return;
    unawaited(HapticFeedback.selectionClick());
    setState(() {
      _error = null;
      if (k == 'del') {
        if (_typed.isNotEmpty) _typed = _typed.substring(0, _typed.length - 1);
      } else if (_typed.length < widget.ask.digits) {
        _typed += k;
      }
    });
    if (_typed.length < widget.ask.digits) return;
    setState(() => _busy = true);
    final route = ModalRoute.of(context);
    final going = widget.ask.submit(_typed);
    widget.sent?.answer = going;
    final answer = await going;
    // Put away meanwhile (still sliding down, or gone): [askPin] says it.
    if (!mounted || !(route?.isActive ?? true)) return;
    widget.sent?.answer = null;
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
    // Without a head they are as tall as the room left, 48 at least.
    final keyHeight = a.tight && MediaQuery.sizeOf(context).height < 900 ? 50.0 : 60.0;
    final fits = a.head == null;
    final dots = AnimatedBuilder(
      animation: _shake,
      builder: (context, child) => Transform.translate(offset: Offset(math.sin(_shake.value * math.pi * 6) * 10 * (1 - _shake.value), 0), child: child),
      child: Semantics(
        liveRegion: true,
        label: '${_typed.length} of ${a.digits} digits typed',
        excludeSemantics: true,
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            for (var i = 0; i < a.digits; i++) ...[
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
                  height: fits ? null : keyHeight,
                  alignment: Alignment.center,
                  // Hit anywhere in it: no box is drawn.
                  color: const Color(0x00000000),
                  child: switch (k) {
                    'del' => TkIcon('back', size: 26, stroke: 1.9, color: t.text),
                    'finger' => TkIcon('fingerprint', size: 28, stroke: 1.9, color: look.accent),
                    // Large as it is: past this it would leave its key.
                    _ => MediaQuery.withClampedTextScaling(maxScaleFactor: 1.3, child: Text(k, style: tkText(size: 29, weight: 500, lineHeight: 1.2, color: t.text))),
                  },
                ),
              ),
            ),
          ),
        ),
      );
    }

    Widget row(List<String> ks) {
      final keys = [for (final k in ks) k.isEmpty ? Expanded(child: SizedBox(height: fits ? null : keyHeight + 10)) : key(k)];
      if (!fits) return Row(children: keys);
      return Flexible(
        child: ConstrainedBox(
          constraints: BoxConstraints(minHeight: 58, maxHeight: keyHeight + 10),
          child: Row(crossAxisAlignment: CrossAxisAlignment.stretch, children: keys),
        ),
      );
    }

    return TkSheet(
      title: a.title ?? a.line,
      sub: a.title == null ? null : a.line,
      lead: a.lead,
      body: _scroll(
        !fits,
        Padding(
        padding: EdgeInsets.fromLTRB(16, a.head == null ? 26 : 12, 16, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: fits ? MainAxisSize.max : MainAxisSize.min,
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
                  Text(_busy ? 'Checking…' : a.prompt, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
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
            if (a.foot != null) Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: a.foot),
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
            else if (a.forgotWords.isNotEmpty)
              Row(
                children: [
                  const Spacer(),
                  TkTextButton(label: a.forgotWords, onTap: _busy ? null : () => _close(PinOutcome.forgot)),
                ],
              ),
          ],
        ),
      ),
      ),
    );
  }

  /// With a head, the sheet's words and pad scroll (large text, a
  /// warning); without, the keys give way first, and it scrolls where they
  /// are as low as a finger takes.
  Widget _scroll(bool head, Widget child) => head
      ? SingleChildScrollView(child: child)
      : LayoutBuilder(
          builder: (_, c) => SingleChildScrollView(
            child: ConstrainedBox(constraints: BoxConstraints(minHeight: c.maxHeight), child: IntrinsicHeight(child: child)),
          ),
        );
}
