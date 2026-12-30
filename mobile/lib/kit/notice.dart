// The notice after something is done (`showTkToast`) and the tip over a
// button (`showTkTip`), as WhatsApp's, iOS's and good banking apps' are
// (the founder, 9 December 2026: "the alert notification is so ugly and
// unprofessional… it doesn't fit the brand"): a compact dark pill over the
// page, only as wide as its words, centred just above the bottom bar. No
// border, no side bar, no ×: it fades after 3 s (6 s for an error), and a
// swipe down or sideways, or a tap on its words, puts it away. A new one
// takes the place of the one showing. docs/spec/mobile-app-look.md, "The
// notice and the tip".

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/theme.dart';
import 'icon.dart';
import 'tap_area.dart';

/// How long a notice stays: a plain one, and an error.
const tkNoticeStay = Duration(seconds: 3);
const tkNoticeErrorStay = Duration(seconds: 6);

/// How long the tip over a button stays.
const tkTipStay = Duration(milliseconds: 2500);

/// The notice's and the tip's coming and going: up 12 px and in, over
/// 220 ms ease-out; out the same way. The tip also grows from 0.9 out of
/// its arrow, rising 10 px.
const tkNoticeMotion = Duration(milliseconds: 220);

/// One press of the tip's pressing finger ([TkTipPress]), looped.
const tkTipPressLoop = Duration(milliseconds: 1200);

/// The notice's pill: its ground, corners and soft shadow. Its colours
/// are the web's notice's (`--toast-*` in styles.css): near-black in the
/// light, a raised dark grey in the dark.
BoxDecoration tkNoticeBox(BuildContext context) {
  final t = TkTheme.tokens(context);
  return BoxDecoration(color: t.toastBg, borderRadius: BorderRadius.circular(14), boxShadow: t.toastShadow);
}

/// The words on the pill: 14.5, white, 500.
TextStyle tkNoticeWords(BuildContext context) => tkText(size: 14.5, weight: 500, lineHeight: 1.35, color: TkTheme.tokens(context).toastText);

/// The bottom bar (`HomeTabs` wraps its bar in it): a notice floats just
/// above it while the bar's page is the one in front, and at the old
/// place (76 over the phone's own bar) elsewhere.
class TkNoticeFloor extends StatefulWidget {
  const TkNoticeFloor({super.key, required this.child});
  final Widget child;

  /// How far above the screen's bottom the bar in front starts, or null
  /// when no bar is in front.
  static double? above(double screenHeight) {
    for (final f in _TkNoticeFloorState._all.reversed) {
      if (!f.mounted || !(f._route?.isCurrent ?? true)) continue;
      final box = f.context.findRenderObject();
      if (box is! RenderBox || !box.attached || !box.hasSize) continue;
      return screenHeight - box.localToGlobal(Offset.zero).dy;
    }
    return null;
  }

  @override
  State<TkNoticeFloor> createState() => _TkNoticeFloorState();
}

class _TkNoticeFloorState extends State<TkNoticeFloor> {
  static final _all = <_TkNoticeFloorState>[];
  ModalRoute<Object?>? _route;

  @override
  void initState() {
    super.initState();
    _all.add(this);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _route = ModalRoute.of(context);
  }

  @override
  void dispose() {
    _all.remove(this);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

/// Around a sheet that asks first ([TkSureSheet]): while it is open a
/// notice shows at the top of the screen, not over the sheet's button.
class TkNoticeAside extends StatefulWidget {
  const TkNoticeAside({super.key, required this.child});
  final Widget child;

  /// How many are open.
  static final open = ValueNotifier<int>(0);

  @override
  State<TkNoticeAside> createState() => _TkNoticeAsideState();
}

class _TkNoticeAsideState extends State<TkNoticeAside> {
  bool _counted = false, _over = false;

  @override
  void initState() {
    super.initState();
    // After the frame: a notice showing is drawn again by it.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || _over) return;
      _counted = true;
      TkNoticeAside.open.value++;
      // Answered: at once, so what is said next is in its own place.
      unawaited(ModalRoute.of(context)?.popped.then((_) => _done()));
    });
  }

  void _done() {
    _over = true;
    if (!_counted) return;
    _counted = false;
    TkNoticeAside.open.value--;
  }

  @override
  void dispose() {
    _over = true;
    if (_counted) WidgetsBinding.instance.addPostFrameCallback((_) => _done());
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

/// One thing shown in the root overlay, taken away once.
class _Shown {
  _Shown(this.entry);
  final OverlayEntry entry;
  bool gone = false;

  void remove() {
    if (gone) return;
    gone = true;
    try {
      entry.remove();
    } catch (_) {
      // Its overlay went first (a test's tree taken down).
    }
  }
}

_Shown? _notice;
_Shown? _tip;

/// A short word after something is done, in the dark pill just above the
/// bottom bar, for 3 seconds (an error 6, with a red mark in front). A
/// swipe down or sideways or a tap on its words puts it away; a screen
/// reader hears it at once and has "Dismiss". [action] and [onAction]: bold
/// lime words at its end (Undo, View) that do it and put the notice away.
/// A new notice takes the place of the one showing.
void showTkToast(BuildContext context, String text, {bool error = false, String? action, VoidCallback? onAction}) =>
    showTkToastOn(Overlay.of(context, rootOverlay: true), text, error: error, action: action, onAction: onAction);

/// [showTkToast] on an overlay kept from before (`Overlay.of(context,
/// rootOverlay: true)`), for what must be said even when the page that asked
/// was left meanwhile: what came of a payment.
void showTkToastOn(OverlayState overlay, String text, {bool error = false, String? action, VoidCallback? onAction}) {
  if (!overlay.mounted) return;
  _notice?.remove();
  late final _Shown shown;
  shown = _Shown(
    OverlayEntry(
      builder: (context) => _TkNotice(
        text: text,
        error: error,
        action: action != null && onAction != null ? action : null,
        onAction: onAction,
        onGone: () {
          shown.remove();
          if (identical(_notice, shown)) _notice = null;
        },
      ),
    ),
  );
  _notice = shown;
  overlay.insert(shown.entry);
}

class _TkNotice extends StatefulWidget {
  const _TkNotice({required this.text, required this.error, required this.action, required this.onAction, required this.onGone});
  final String text;
  final bool error;
  final String? action;
  final VoidCallback? onAction;
  final VoidCallback onGone;

  @override
  State<_TkNotice> createState() => _TkNoticeState();
}

class _TkNoticeState extends State<_TkNotice> with SingleTickerProviderStateMixin {
  late final _show = AnimationController(vsync: this, duration: tkNoticeMotion);
  late final _in = CurvedAnimation(parent: _show, curve: Curves.easeOut, reverseCurve: Curves.easeIn);
  Timer? _stay;
  Offset _drag = Offset.zero;

  /// Where it goes when swiped away (a unit step), or zero.
  Offset _away = Offset.zero;
  bool _leaving = false;

  /// At the top of the screen, a sheet asking below ([TkNoticeAside]).
  bool _top = TkNoticeAside.open.value > 0;

  void _moved() {
    final top = TkNoticeAside.open.value > 0;
    if (top == _top || _leaving) return;
    setState(() => (_top = top, _drag = Offset.zero));
    if (!_still) unawaited(_show.forward(from: 0));
  }

  bool get _still => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

  @override
  void initState() {
    super.initState();
    TkNoticeAside.open.addListener(_moved);
    // Gone in the frame its fading ends.
    _show.addStatusListener((s) {
      if (s == AnimationStatus.dismissed && _leaving) widget.onGone();
    });
    _stay = Timer(widget.error ? tkNoticeErrorStay : tkNoticeStay, _leave);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_show.value == 0 && !_show.isAnimating && !_leaving) {
      if (_still) {
        _show.value = 1;
      } else {
        unawaited(_show.forward());
      }
    }
  }

  @override
  void dispose() {
    TkNoticeAside.open.removeListener(_moved);
    _stay?.cancel();
    _in.dispose();
    _show.dispose();
    super.dispose();
  }

  void _leave() {
    if (_leaving) return;
    _leaving = true;
    _stay?.cancel();
    if (!mounted) return widget.onGone();
    if (_still) return widget.onGone();
    unawaited(_show.reverse());
  }

  void _act() {
    _leave();
    widget.onAction?.call();
  }

  void _dragged(DragUpdateDetails d) {
    if (_leaving) return;
    // Down (up, at the top) and sideways follow the finger; the other way
    // only a little.
    final dy = _drag.dy + d.delta.dy;
    setState(() => _drag = Offset(_drag.dx + d.delta.dx, _top ? math.min(6.0, dy) : math.max(-6.0, dy)));
  }

  void _let(DragEndDetails d) {
    if (_leaving) return;
    final v = d.velocity.pixelsPerSecond;
    final side = _drag.dx.abs() > 56 || v.dx.abs() > 500;
    final way = _top ? -1.0 : 1.0;
    final down = _drag.dy * way > 24 || v.dy * way > 400;
    if (side || down) {
      setState(() => _away = side ? Offset(_drag.dx.sign == 0 ? v.dx.sign : _drag.dx.sign, 0) : Offset(0, way));
      _leave();
    } else {
      setState(() => _drag = Offset.zero);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final mq = MediaQuery.of(context);
    final words = tkNoticeWords(context);
    // Just above the bottom bar when its page is in front, else where the
    // notice always sat; over the keyboard when one is up.
    final bar = TkNoticeFloor.above(mq.size.height);
    final bottom = math.max(bar != null ? bar + 12 : 76 + mq.padding.bottom, mq.viewInsets.bottom + 12);
    final action = widget.action;
    final under = action != null && action.length > 14;
    // A tap on the words puts it away; a screen reader's Dismiss.
    Widget said(EdgeInsets padding, int lines) => Semantics(
      container: true,
      button: true,
      label: 'Dismiss',
      onTap: _leave,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: _leave,
        child: Padding(
          padding: padding,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (widget.error) ...[
                TkIcon('b-alert', size: 18, stroke: 2, color: t.toastDanger),
                const SizedBox(width: 10),
              ],
              Flexible(child: Text(widget.text, maxLines: lines, overflow: TextOverflow.ellipsis, style: words)),
            ],
          ),
        ),
      ),
    );
    Widget doIt(EdgeInsets padding) => TapArea(
      child: Semantics(
        link: true,
        label: action,
        onTap: _act,
        excludeSemantics: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: _act,
          child: Padding(
            padding: padding,
            child: Text(action!, maxLines: under ? 2 : 1, style: words.copyWith(fontWeight: FontWeight.w700, color: t.toastAction)),
          ),
        ),
      ),
    );
    final pill = Semantics(
      container: true,
      liveRegion: true,
      label: widget.text,
      onDismiss: _leave,
      child: GestureDetector(
        onPanUpdate: _dragged,
        onPanEnd: _let,
        child: Container(
          constraints: const BoxConstraints(minHeight: tapMin),
          decoration: tkNoticeBox(context),
          // The words and the action as tall as the pill: 48 to a finger.
          // A long action (more than a word or two: "Change it in Money ›
          // Bills") goes under the words, so neither is cut.
          child: under
              ? Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [said(const EdgeInsets.fromLTRB(18, 13, 18, 2), 4), doIt(const EdgeInsets.fromLTRB(18, 2, 18, 13))],
                )
              : IntrinsicHeight(
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Flexible(
                        child: said(
                          EdgeInsets.fromLTRB(widget.error ? 14 : 18, 13, action != null ? 8 : 18, 13),
                          MediaQuery.textScalerOf(context).scale(14) > 18 ? 4 : 2,
                        ),
                      ),
                      if (action != null) doIt(const EdgeInsets.fromLTRB(8, 13, 16, 13)),
                    ],
                  ),
                ),
        ),
      ),
    );
    return Positioned(
      left: 16,
      right: 16,
      top: _top ? mq.padding.top + 12 : null,
      bottom: _top ? null : bottom,
      child: Align(
        alignment: _top ? Alignment.topCenter : Alignment.bottomCenter,
        heightFactor: 1,
        child: AnimatedBuilder(
          animation: _in,
          builder: (context, child) {
            final v = _in.value;
            final rise = _away == Offset.zero ? Offset(0, (_top ? -12 : 12) * (1 - v)) : _away * (48 * (1 - v));
            return Opacity(
              alwaysIncludeSemantics: true,
              opacity: v.clamp(0.0, 1.0),
              child: Transform.translate(offset: _drag + rise, child: child),
            );
          },
          child: pill,
        ),
      ),
    );
  }
}

/// A small tip in the notice's dark pill, just above the button that
/// [link] follows (a `CompositedTransformTarget` round it), with a little
/// arrow down to it: for a tap on a button that is held ("Hold to talk,
/// let go to send"). It rises out of the button (from 0.9,
/// 10 px lower, at its arrow), stays about 2.5 s and fades as the notice
/// does; a touch anywhere puts it away, and a screen reader hears its words
/// at once. [press]: a small pressing finger before the words ([TkTipPress],
/// a lime ring pressed down and let up, looped), for a button to be held,
/// as WhatsApp's voice-note hint. A new tip takes the place of the one
/// showing.
void showTkTip(BuildContext context, {required LayerLink link, required String text, Duration stay = tkTipStay, bool press = false}) {
  final overlay = Overlay.of(context, rootOverlay: true);
  _tip?.remove();
  late final _Shown shown;
  shown = _Shown(
    OverlayEntry(
      builder: (context) => TkTipBubble(
        link: link,
        text: text,
        stay: stay,
        press: press,
        onGone: () {
          shown.remove();
          if (identical(_tip, shown)) _tip = null;
        },
      ),
    ),
  );
  _tip = shown;
  overlay.insert(shown.entry);
}

/// The tip's bubble in an overlay (see [showTkTip]).
class TkTipBubble extends StatefulWidget {
  const TkTipBubble({super.key, required this.link, required this.text, required this.onGone, this.stay = tkTipStay, this.press = false});
  final LayerLink link;
  final String text;
  final Duration stay;

  /// A pressing finger ([TkTipPress]) before the words.
  final bool press;
  final VoidCallback onGone;

  @override
  State<TkTipBubble> createState() => _TkTipBubbleState();
}

class _TkTipBubbleState extends State<TkTipBubble> with SingleTickerProviderStateMixin {
  late final _show = AnimationController(vsync: this, duration: tkNoticeMotion);
  late final _in = CurvedAnimation(parent: _show, curve: Curves.easeOut, reverseCurve: Curves.easeIn);
  Timer? _stay;
  bool _leaving = false;

  bool get _still => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

  @override
  void initState() {
    super.initState();
    // Gone in the frame its fading ends.
    _show.addStatusListener((s) {
      if (s == AnimationStatus.dismissed && _leaving) widget.onGone();
    });
    _stay = Timer(widget.stay, _leave);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_show.value == 0 && !_show.isAnimating && !_leaving) {
      if (_still) {
        _show.value = 1;
      } else {
        unawaited(_show.forward());
      }
    }
  }

  @override
  void dispose() {
    _stay?.cancel();
    _in.dispose();
    _show.dispose();
    super.dispose();
  }

  void _leave() {
    if (_leaving) return;
    _leaving = true;
    _stay?.cancel();
    if (!mounted || _still) return widget.onGone();
    unawaited(_show.reverse());
  }

  @override
  Widget build(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    final bubble = Semantics(
      container: true,
      liveRegion: true,
      label: widget.text,
      excludeSemantics: true,
      child: IgnorePointer(
        child: ConstrainedBox(
          constraints: BoxConstraints(maxWidth: width - 32),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 11),
                decoration: tkNoticeBox(context),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (widget.press) ...[
                      const TkTipPress(),
                      const SizedBox(width: 10),
                    ],
                    Flexible(
                      child: Text(widget.text, maxLines: 2, textAlign: TextAlign.center, overflow: TextOverflow.ellipsis, style: tkNoticeWords(context)),
                    ),
                  ],
                ),
              ),
              CustomPaint(size: const Size(14, 7), painter: _Arrow(TkTheme.tokens(context).toastBg)),
            ],
          ),
        ),
      ),
    );
    return Stack(
      children: [
        // A touch anywhere puts it away, and still does what it touches.
        Positioned.fill(
          child: Listener(behavior: HitTestBehavior.translucent, onPointerDown: (_) => _leave()),
        ),
        Positioned(
          left: 0,
          top: 0,
          child: CompositedTransformFollower(
            link: widget.link,
            showWhenUnlinked: false,
            targetAnchor: Alignment.topCenter,
            followerAnchor: Alignment.bottomCenter,
            offset: const Offset(0, -10),
            child: AnimatedBuilder(
              animation: _in,
              // Out of the button: from 0.9 at its arrow, 10 px lower.
              builder: (context, child) => Opacity(
                alwaysIncludeSemantics: true,
                opacity: _in.value.clamp(0.0, 1.0),
                child: Transform.translate(
                  offset: Offset(0, 10 * (1 - _in.value)),
                  child: Transform.scale(scale: 0.9 + 0.1 * _in.value, alignment: Alignment.bottomCenter, child: child),
                ),
              ),
              child: bubble,
            ),
          ),
        ),
      ],
    );
  }
}

/// The tip's pressing finger (`showTkTip(press: true)`): a 22 px ring
/// outlined 2 px in the notice's lime, pressed down to 0.7 with a 35 %
/// lime fill and let up again, every 1.2 s while the tip shows. Still (as
/// drawn at rest) when the phone asks for less motion.
class TkTipPress extends StatefulWidget {
  const TkTipPress({super.key});

  static const size = 22.0;

  @override
  State<TkTipPress> createState() => TkTipPressState();
}

class TkTipPressState extends State<TkTipPress> with SingleTickerProviderStateMixin {
  late final _loop = AnimationController(vsync: this, duration: tkTipPressLoop);

  /// Whether the press is looping (for tests).
  bool get pressing => _loop.isAnimating;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    if (still) {
      _loop
        ..stop()
        ..value = 0;
    } else if (!_loop.isAnimating) {
      unawaited(_loop.repeat());
    }
  }

  @override
  void dispose() {
    _loop.dispose();
    super.dispose();
  }

  /// How far down it is pressed, 0 to 1: down by 40 % of the loop, up by
  /// its end, each way eased in and out.
  static double pressAt(double v) => v < 0.4 ? Curves.easeInOut.transform(v / 0.4) : 1 - Curves.easeInOut.transform((v - 0.4) / 0.6);

  @override
  Widget build(BuildContext context) {
    final lime = TkTheme.tokens(context).toastAction;
    return ExcludeSemantics(
      child: SizedBox.square(
        dimension: TkTipPress.size,
        child: AnimatedBuilder(
          animation: _loop,
          builder: (context, _) {
            final d = pressAt(_loop.value);
            return Transform.scale(
              scale: 1 - 0.3 * d,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: lime.withValues(alpha: 0.35 * d),
                  border: Border.all(color: lime, width: 2),
                ),
              ),
            );
          },
        ),
      ),
    );
  }
}

/// The tip's little arrow, pointing down at the button.
class _Arrow extends CustomPainter {
  const _Arrow(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Path()
      ..moveTo(0, 0)
      ..lineTo(size.width, 0)
      ..lineTo(size.width / 2 + 1.5, size.height - 1.2)
      ..quadraticBezierTo(size.width / 2, size.height, size.width / 2 - 1.5, size.height - 1.2)
      ..close();
    canvas.drawPath(p, Paint()..color = color);
  }

  @override
  bool shouldRepaint(_Arrow old) => old.color != color;
}
