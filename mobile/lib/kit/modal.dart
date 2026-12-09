// The web's confirmation and its toasts, as a phone shows them
// (web/src/pages/ConfirmSheet.tsx useConfirm, ui.tsx Modal, toast.tsx;
// styles.css .modal, .modal-backdrop, .toast; motion.css .modal-grab): a
// sheet from the bottom over a dimmed, blurred page asking first — a
// title, what it means, Cancel and the button that agrees (red for what
// cannot be undone) — and a short word after something is done.

import 'dart:async';
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import '../theme/theme.dart';
import 'kit.dart';
import 'notice.dart';
import 'tap_area.dart';

export 'notice.dart' show showTkToast, showTkTip, TkTipBubble, TkTipPress, TkNoticeFloor, tkNoticeStay, tkNoticeErrorStay, tkTipStay;

/// Opens the web's Modal: [builder] gives what it holds under its title;
/// it closes with what it pops.
Future<T?> showTkModal<T>(BuildContext context, {required String title, required WidgetBuilder builder}) {
  final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
  return Navigator.of(context).push<T>(
    PageRouteBuilder<T>(
      opaque: false,
      // motion.css on a phone: the veil fades in over var(--t-sheet) as the
      // dialog springs up from the bottom (tk-sheet-up, var(--spring-settle)),
      // what it holds rising after 120 ms; leaving, it drops in 200 ms as
      // the veil lifts. TkModal moves itself by the route's animation.
      transitionDuration: still ? Duration.zero : Tk.tSheet,
      reverseTransitionDuration: still ? Duration.zero : const Duration(milliseconds: 200),
      pageBuilder: (context, _, _) => TkModal(
        title: title,
        child: Builder(builder: builder),
      ),
    ),
  );
}

/// Asks first; true when the person agrees.
Future<bool> showTkConfirm(
  BuildContext context, {
  required String title,
  String? body,
  required String ok,
  String cancel = 'Cancel',
  bool danger = false,
}) async {
  final yes = await showTkModal<bool>(
    context,
    title: title,
    builder: (context) {
      final t = TkTheme.tokens(context);
      return Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (body != null) ...[Text(body, style: tkText(size: 14, color: t.text)), const SizedBox(height: 12)],
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              TkPlainButton(label: cancel, onTap: () => Navigator.of(context).pop(false)),
              TkPlainButton(label: ok, danger: danger, primary: !danger, onTap: () => Navigator.of(context).pop(true)),
            ],
          ),
        ],
      );
    },
  );
  return yes ?? false;
}

/// ui.tsx Modal, as a phone shows it.
class TkModal extends StatefulWidget {
  const TkModal({super.key, required this.title, required this.child});
  final String title;
  final Widget child;

  @override
  State<TkModal> createState() => _TkModalState();
}

class _TkModalState extends State<TkModal> {
  Animation<double>? _route;
  late CurvedAnimation _veil, _up, _rise;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final a = ModalRoute.of(context)?.animation ?? kAlwaysCompleteAnimation;
    if (identical(a, _route)) return;
    if (_route != null) _dispose();
    _route = a;
    // Leaving, everything goes along var(--ease-out); arriving, the veil
    // fades along it, the dialog springs, and its contents rise after 120 ms.
    _veil = CurvedAnimation(parent: a, curve: Tk.easeOut, reverseCurve: Tk.easeOut.flipped);
    _up = CurvedAnimation(parent: a, curve: Tk.springSettle, reverseCurve: Tk.easeOut.flipped);
    _rise = CurvedAnimation(parent: a, curve: const Interval(120 / 360, 1, curve: Tk.easeOut), reverseCurve: const Threshold(0));
  }

  void _dispose() {
    _veil.dispose();
    _up.dispose();
    _rise.dispose();
  }

  @override
  void dispose() {
    if (_route != null) _dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final title = widget.title;
    final child = widget.child;
    final t = TkTheme.tokens(context);
    final pad = MediaQuery.paddingOf(context);
    final veil = _veil, up = _up, rise = _rise;
    return Stack(
      children: [
        // `.modal-backdrop { background: rgba(14, 15, 12, 0.32); backdrop-filter: blur(2px) }`
        Positioned.fill(
          child: FadeTransition(
            opacity: veil,
            child: Backdrop(
            behavior: HitTestBehavior.deferToChild,
            onClose: () => Navigator.of(context).maybePop(),
            child: BackdropFilter(
              filter: ui.ImageFilter.blur(sigmaX: 2, sigmaY: 2),
              child: const ColoredBox(color: Color(0x520E0F0C)),
            ),
          ),
          ),
        ),
        Positioned(
          left: 0,
          right: 0,
          bottom: 0,
          // `.modal { max-height: 92dvh }` on a phone.
          child: SlideTransition(
            position: Tween(begin: const Offset(0, 1), end: Offset.zero).animate(up),
            child: ConstrainedBox(
            constraints: BoxConstraints(maxHeight: MediaQuery.sizeOf(context).height * 0.92),
            child: Semantics(
              scopesRoute: true,
              namesRoute: true,
              explicitChildNodes: true,
              label: title,
              child: Container(
                // `.modal` on a phone: the width of the screen, rounded above.
                padding: EdgeInsets.fromLTRB(16, 20, 16, 20 + pad.bottom),
                decoration: BoxDecoration(
                  color: t.panel,
                  border: Border.all(color: t.border),
                  borderRadius: const BorderRadius.vertical(top: Radius.circular(16)),
                  boxShadow: t.shadowLg,
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    // `.modal-grab { margin: -12px auto 10px; width: 64px; height: 20px }`:
                    // drawn 12 px up into the padding, 18 px taken in all.
                    SizedBox(
                      height: 18,
                      child: OverflowBox(
                        maxHeight: 20,
                        alignment: Alignment.topCenter,
                        child: Transform.translate(
                          offset: const Offset(0, -12),
                          child: GestureDetector(
                            behavior: HitTestBehavior.opaque,
                            onVerticalDragEnd: (d) {
                              if ((d.primaryVelocity ?? 0) > 200) Navigator.of(context).maybePop();
                            },
                            child: Container(
                              width: 64,
                              height: 20,
                              padding: const EdgeInsets.fromLTRB(14, 8, 14, 8),
                              child: Container(
                                decoration: BoxDecoration(color: t.borderStrong, borderRadius: BorderRadius.circular(999)),
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                    Semantics(
                      header: true,
                      child: Text(title, style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: t.text)),
                    ),
                    const SizedBox(height: 12),
                    // `.modal > * { animation: tk-rise var(--t-picker) 120ms }`
                    Flexible(
                      child: AnimatedBuilder(
                        animation: rise,
                        builder: (context, child) => Opacity(
                          alwaysIncludeSemantics: true,
                          opacity: rise.value.clamp(0.0, 1.0),
                          child: Transform.translate(offset: Offset(0, 8 * (1 - rise.value)), child: child),
                        ),
                        child: SingleChildScrollView(child: child),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
          ),
        ),
      ],
    );
  }
}

/// The web's plain `button` in a row of actions: 13.5 px, a pill with a
/// line round it, 36 px tall; `.primary` filled, `.danger` red words.
class TkPlainButton extends StatelessWidget {
  const TkPlainButton({super.key, required this.label, this.onTap, this.primary = false, this.danger = false});
  final String label;
  final VoidCallback? onTap;
  final bool primary;
  final bool danger;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: label,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: onTap,
          child: IntrinsicWidth(
            child: Container(
              constraints: const BoxConstraints(minHeight: 36),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: primary ? t.primary : t.panel,
                border: Border.all(color: primary ? t.primary : t.borderStrong),
                borderRadius: BorderRadius.circular(999),
              ),
              child: Text(label, style: tkText(size: 13.5, weight: 500, lineHeight: 1.2, color: primary ? t.primaryText : (danger ? t.danger : t.text))),
            ),
          ),
        ),
      ),
    );
  }
}

/// A step whose screen or tool the app has not got yet (it comes with the
/// tools, docs/spec/mobile-app.md M5 to M8): shown as the web shows it,
/// and said plainly when pressed, never a press that does nothing.
void showComingSoon(BuildContext context) => showTkToast(context, 'This is coming to the app soon.');

/// A choice among a few (a `<select>`'s list), in a modal: the one chosen,
/// or null when put away.
Future<String?> showTkModalChoices(BuildContext context, {required String title, required List<(String, String)> choices, String? value, String? note}) =>
    showTkModal<String>(
      context,
      title: title,
      builder: (context) {
        final t = TkTheme.tokens(context);
        return Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // What the choices mean, said before them.
            if (note != null) Padding(padding: const EdgeInsets.only(bottom: 4), child: Text(note, style: tkText(size: 14, lineHeight: 1.45, color: t.muted))),
            for (final (id, words) in choices)
              Semantics(
                button: true,
                selected: id == value,
                label: words,
                onTap: () => Navigator.of(context).pop(id),
                excludeSemantics: true,
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: () => Navigator.of(context).pop(id),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 12),
                    child: Text(
                      words,
                      style: tkText(size: 16, weight: id == value ? 700 : 500, color: t.text),
                    ),
                  ),
                ),
              ),
          ],
        );
      },
    );

/// Opens something outside the app (a call, a map, a mail); says so when
/// the phone could not.
Future<void> openOrSay(BuildContext context, Future<bool> Function() open, String fail) async {
  final ok = await open();
  if (!ok && context.mounted) showTkToast(context, fail, error: true);
}
