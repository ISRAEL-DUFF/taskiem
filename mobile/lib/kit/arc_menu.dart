// A round button's menu as a fan of round buttons in an arc above it (the
// founder's drawing, 9 December 2026: the bottom bar's microphone, "a very
// beautiful rounded menu"): the page dims and softly blurs, the button
// stays lit over it, and the items spring out of it one after another, a
// small dark pill above them. docs/spec/mobile-app-look.md, "The mic's menu".

import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../theme/theme.dart';
import 'icon.dart';

/// One round button of the arc: its words under it, its `b-…` icon, and
/// what it opens. [count] over 0 puts a red count on its corner, said as
/// [countWords] ("3 to sort").
class TkArcItem {
  const TkArcItem({required this.label, required this.icon, required this.onTap, this.count = 0, this.countWords});
  final String label;
  final String icon;
  final VoidCallback onTap;
  final int count;
  final String? countWords;
}

/// The arc as drawn: radius 128 from 168° to 12° above the button's
/// centre; 58 round items; each springs out 35 ms after the one before,
/// over 380 ms.
const tkArcRadius = 128.0;
const tkArcFrom = 168.0;
const tkArcTo = 12.0;
const tkArcDisc = 58.0;
const tkArcItemWidth = 80.0;
const tkArcStagger = Duration(milliseconds: 35);
const tkArcSpring = Duration(milliseconds: 380);

/// The spring of each item (the drawing's cubic-bezier(.2, .9, .25, 1.25)):
/// a little past its place, and back.
const tkArcCurve = Cubic(0.2, 0.9, 0.25, 1.25);

/// How long the arc takes to close.
const tkArcClose = Duration(milliseconds: 240);

/// With less motion: no spring and no stagger, a fade.
const tkArcFade = Duration(milliseconds: 150);

/// The radius that keeps the arc and its words on a screen [width] wide,
/// for a button whose centre is [centre] from the left: 128 where it fits,
/// less on a narrow phone.
double tkArcRadiusFor(double width, double centre) {
  final room = math.min(centre, width - centre) - tkArcItemWidth / 2 - 8;
  return math.max(72.0, math.min(tkArcRadius, room / math.cos(tkArcTo * math.pi / 180)));
}

/// An open arc menu: [close] puts it away.
class TkArcMenu {
  TkArcMenu._();

  final _view = GlobalKey<_TkArcViewState>();
  OverlayEntry? _entry;
  LocalHistoryEntry? _back;
  ModalRoute<Object?>? _route;
  VoidCallback? _onClosed;
  bool _closing = false;
  final _gone = Completer<void>();

  /// Whether it is open (and not closing).
  bool get isOpen => !_closing;

  /// Done once it has gone.
  Future<void> get closed => _gone.future;

  /// Puts it away: folded back into the button, or [now] at once (a hold
  /// of the button, an item chosen).
  void close({bool now = false}) {
    final state = _view.currentState;
    if (_closing) {
      if (now) _remove();
      return;
    }
    _closing = true;
    _dropBack();
    _onClosed?.call();
    if (now || state == null || !state.mounted) {
      _remove();
    } else {
      state.leave(_remove);
    }
  }

  void _dropBack() {
    final back = _back, route = _route;
    _back = null;
    if (back == null || route == null) return;
    try {
      route.removeLocalHistoryEntry(back);
    } catch (_) {
      // Its page went first.
    }
  }

  void _remove() {
    // Closed as its button goes (the tree being taken down): the overlay
    // may not change then; after the frame.
    if (SchedulerBinding.instance.schedulerPhase == SchedulerPhase.persistentCallbacks) {
      SchedulerBinding.instance.addPostFrameCallback((_) => _remove());
      return;
    }
    final e = _entry;
    _entry = null;
    if (e != null) {
      try {
        e.remove();
      } catch (_) {
        // Its overlay went first (a test's tree taken down).
      }
      e.dispose();
    }
    if (!_gone.isCompleted) _gone.complete();
  }
}

/// Opens [items] as round buttons in an arc above the button that [link]
/// follows (a `CompositedTransformTarget` round it; [context] is the
/// button's own, whose box stays pressable through the menu, so a hold of
/// it still works). The page behind dims and softly blurs; [anchor] draws
/// the button again over the dim, lit (given the menu's opening, 0 to 1,
/// to turn its glyph into an ×); [hint] is a small dark pill above the
/// arc. A tap on an item closes the menu and does it; a tap on the dim,
/// the back button, Escape or the button itself ([TkArcMenu.close]) closes
/// it. A screen reader hears [label] and starts on the first item.
TkArcMenu showTkArcMenu(
  BuildContext context, {
  required LayerLink link,
  required List<TkArcItem> items,
  String label = 'Menu',
  String? hint,
  Widget Function(BuildContext context, Animation<double> open)? anchor,
  VoidCallback? onClosed,
}) {
  final menu = TkArcMenu._().._onClosed = onClosed;
  final box = context.findRenderObject();
  Rect? hole() {
    if (box is! RenderBox || !box.attached || !box.hasSize) return null;
    return box.localToGlobal(Offset.zero) & box.size;
  }

  final at = hole();
  final width = MediaQuery.sizeOf(context).width;
  final radius = tkArcRadiusFor(width, at?.center.dx ?? width / 2);
  menu._entry = OverlayEntry(
    builder: (context) => _TkArcView(
      key: menu._view,
      link: link,
      items: items,
      label: label,
      hint: hint,
      radius: radius,
      anchor: anchor,
      hole: hole,
      onClose: menu.close,
      onChoose: (item) {
        menu.close(now: true);
        item.onTap();
      },
    ),
  );
  Overlay.of(context, rootOverlay: true).insert(menu._entry!);
  // The back button closes it, not the page under it.
  final route = ModalRoute.of(context);
  if (route != null) {
    final back = LocalHistoryEntry(
      onRemove: () {
        if (menu._back == null) return;
        menu._back = null;
        menu.close();
      },
    );
    menu
      .._route = route
      .._back = back;
    route.addLocalHistoryEntry(back);
  }
  return menu;
}

class _TkArcView extends StatefulWidget {
  const _TkArcView({
    super.key,
    required this.link,
    required this.items,
    required this.label,
    required this.hint,
    required this.radius,
    required this.anchor,
    required this.hole,
    required this.onClose,
    required this.onChoose,
  });
  final LayerLink link;
  final List<TkArcItem> items;
  final String label;
  final String? hint;
  final double radius;
  final Widget Function(BuildContext context, Animation<double> open)? anchor;
  final Rect? Function() hole;
  final VoidCallback onClose;
  final void Function(TkArcItem item) onChoose;

  @override
  State<_TkArcView> createState() => _TkArcViewState();
}

class _TkArcViewState extends State<_TkArcView> with SingleTickerProviderStateMixin {
  // Kept as timed with less motion asked for: then it is a short fade
  // (the controller would otherwise take 5 % of it).
  late final AnimationController _show = AnimationController(vsync: this, animationBehavior: AnimationBehavior.preserve);
  late final _glyph = CurvedAnimation(parent: _show, curve: const Interval(0, 0.48, curve: Curves.easeOut));
  bool _still = false;
  bool _started = false;

  /// The first item takes the focus (a keyboard, a switch); it goes back
  /// to where it was when the menu goes.
  final _first = FocusNode(debugLabel: 'The arc menu\'s first item');
  final FocusNode? _was = FocusManager.instance.primaryFocus;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _first.requestFocus();
    });
  }

  Duration get _whole => tkArcSpring + tkArcStagger * math.max(0, widget.items.length - 1);

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    if (_started) return;
    _started = true;
    _show
      ..duration = _still ? tkArcFade : _whole
      ..reverseDuration = _still ? tkArcFade : tkArcClose;
    unawaited(_show.forward());
  }

  @override
  void dispose() {
    final was = _was;
    if (_first.hasFocus && was != null && was.context != null) was.requestFocus();
    _first.dispose();
    _glyph.dispose();
    _show.dispose();
    super.dispose();
  }

  /// Folds back, then [gone].
  void leave(VoidCallback gone) {
    _show.reverse().whenCompleteOrCancel(gone);
  }

  /// [d] into the opening, as a part of its whole.
  double _at(Duration d) => _still ? 0 : d.inMicroseconds / _whole.inMicroseconds;

  Interval _span(Duration from, Duration length, [Curve curve = Curves.linear]) =>
      _still ? const Interval(0, 1) : Interval(_at(from), math.min(1, _at(from + length)), curve: curve);

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final size = MediaQuery.sizeOf(context);
    final r = widget.radius;
    final n = widget.items.length;
    // The box round the arc, its origin the button's centre.
    final half = r + tkArcItemWidth / 2 + 8;
    final above = r + 96 + 120;
    const below = 64.0;
    final scrim = CurvedAnimation(parent: _show, curve: _span(Duration.zero, const Duration(milliseconds: 250), Curves.easeOut));
    final hintIn = CurvedAnimation(parent: _show, curve: _span(const Duration(milliseconds: 150), const Duration(milliseconds: 250), Curves.easeOut));

    final children = <Widget>[];
    for (var i = 0; i < n; i++) {
      final a = (tkArcFrom - (tkArcFrom - tkArcTo) * (n == 1 ? 0.5 : i / (n - 1))) * math.pi / 180;
      final x = math.cos(a) * r, y = -math.sin(a) * r;
      final from = tkArcStagger * i;
      final move = _span(from, tkArcSpring, tkArcCurve);
      final fade = _span(from, const Duration(milliseconds: 200), Curves.easeOut);
      children.add(
        Positioned(
          left: half + x - tkArcItemWidth / 2,
          top: above + y - tkArcDisc / 2,
          width: tkArcItemWidth,
          child: AnimatedBuilder(
            animation: _show,
            builder: (context, child) {
              final p = _still ? 1.0 : move.transform(_show.value);
              final o = fade.transform(_show.value).clamp(0.0, 1.0);
              return Opacity(
                opacity: o,
                alwaysIncludeSemantics: true,
                child: Transform.translate(
                  offset: Offset(-x * (1 - p), -y * (1 - p)),
                  child: Transform.scale(scale: 0.3 + 0.7 * p, alignment: Alignment.topCenter, origin: const Offset(0, tkArcDisc / 2), child: child),
                ),
              );
            },
            child: _ArcButton(item: widget.items[i], focus: i == 0 ? _first : null, onTap: () => widget.onChoose(widget.items[i])),
          ),
        ),
      );
    }
    final hint = widget.hint;
    if (hint != null) {
      children.add(
        Positioned(
          left: 0,
          right: 0,
          bottom: below + r + 96,
          child: Center(
            child: AnimatedBuilder(
              animation: hintIn,
              builder: (context, child) => Opacity(
                opacity: hintIn.value,
                alwaysIncludeSemantics: true,
                child: Transform.translate(offset: Offset(0, _still ? 0 : 8 * (1 - hintIn.value)), child: child),
              ),
              child: ConstrainedBox(
                constraints: BoxConstraints(maxWidth: math.min(2 * half, size.width - 32)),
                child: _ArcHint(words: hint),
              ),
            ),
          ),
        ),
      );
    }

    return _Hole(
      hole: widget.hole,
      child: CallbackShortcuts(
        bindings: {const SingleActivator(LogicalKeyboardKey.escape): widget.onClose},
        child: Semantics(
          scopesRoute: true,
          namesRoute: true,
          explicitChildNodes: true,
          label: widget.label,
          onDismiss: widget.onClose,
          child: Stack(
            children: [
              // The page dims and softly blurs (as a sheet's veil); a tap
              // on it closes the menu.
              Positioned.fill(
                child: ExcludeSemantics(
                  child: GestureDetector(
                    behavior: HitTestBehavior.opaque,
                    onTap: widget.onClose,
                    child: FadeTransition(
                      opacity: scrim,
                      child: BackdropFilter(
                        filter: ui.ImageFilter.blur(sigmaX: 3, sigmaY: 3),
                        child: ColoredBox(color: t.tkVeil),
                      ),
                    ),
                  ),
                ),
              ),
              Positioned(
                left: 0,
                top: 0,
                child: CompositedTransformFollower(
                  link: widget.link,
                  showWhenUnlinked: false,
                  targetAnchor: Alignment.center,
                  offset: Offset(-half, -above),
                  child: SizedBox(
                    width: 2 * half,
                    height: above + below,
                    child: Stack(clipBehavior: Clip.none, children: children),
                  ),
                ),
              ),
              if (widget.anchor != null)
                Positioned(
                  left: 0,
                  top: 0,
                  child: CompositedTransformFollower(
                    link: widget.link,
                    showWhenUnlinked: false,
                    targetAnchor: Alignment.center,
                    followerAnchor: Alignment.center,
                    child: IgnorePointer(child: ExcludeSemantics(child: widget.anchor!(context, _glyph))),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// One round item: a white disc (a raised grey in the dark) with its icon
/// in the accent, a soft shadow, a red count on its corner, its words
/// under it on the dim.
class _ArcButton extends StatelessWidget {
  const _ArcButton({required this.item, required this.focus, required this.onTap});
  final TkArcItem item;
  final FocusNode? focus;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // The accent of the microphone: pine in the light, lime in the dark.
    final (disc, ink) = dark ? (t.toastBg, t.brandDark) : (t.panel, t.brand);
    // The words and the count keep their size with large text: grown, they
    // would run into the next item's disc (the arc is drawn tight); the
    // screen reader says them, and the pill above grows.
    final scale = MediaQuery.textScalerOf(context).clamp(maxScaleFactor: 1);
    final count = item.count;
    return Focus(
      focusNode: focus,
      onKeyEvent: (_, e) {
        if (e is KeyDownEvent && (e.logicalKey == LogicalKeyboardKey.enter || e.logicalKey == LogicalKeyboardKey.space)) {
          onTap();
          return KeyEventResult.handled;
        }
        return KeyEventResult.ignored;
      },
      child: Semantics(
        button: true,
        label: item.label,
        value: count > 0 ? (item.countWords ?? '$count') : null,
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              SizedBox.square(
                dimension: tkArcDisc,
                child: Stack(
                  clipBehavior: Clip.none,
                  children: [
                    Container(
                      decoration: BoxDecoration(
                        color: disc,
                        shape: BoxShape.circle,
                        boxShadow: const [BoxShadow(color: Color(0x73000000), offset: Offset(0, 10), blurRadius: 24, spreadRadius: -8)],
                      ),
                      child: Center(child: TkIcon(item.icon, size: 24, stroke: 1.9, color: ink)),
                    ),
                    if (count > 0)
                      Positioned(
                        top: -3,
                        right: -3,
                        child: Container(
                          constraints: const BoxConstraints(minWidth: 20, minHeight: 20),
                          padding: const EdgeInsets.symmetric(horizontal: 5),
                          decoration: BoxDecoration(color: t.danger, borderRadius: BorderRadius.circular(10)),
                          alignment: Alignment.center,
                          child: Text(
                            count > 99 ? '99+' : '$count',
                            textScaler: scale,
                            style: tkText(size: 11.5, weight: 700, lineHeight: 1.2, color: t.onPhoto),
                          ),
                        ),
                      ),
                  ],
                ),
              ),
              const SizedBox(height: 6),
              FittedBox(
                fit: BoxFit.scaleDown,
                child: Text(
                  item.label,
                  maxLines: 1,
                  textScaler: scale,
                  textAlign: TextAlign.center,
                  style: tkText(size: 12.5, weight: 600, lineHeight: 1.2, color: t.onPhoto).copyWith(
                    shadows: const [Shadow(color: Color(0x59000000), offset: Offset(0, 1), blurRadius: 2)],
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The small dark pill above the arc, in the notice's colours: a lime ring
/// with its dot (a press), and the words.
class _ArcHint extends StatelessWidget {
  const _ArcHint({required this.words});
  final String words;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return IgnorePointer(
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
        decoration: BoxDecoration(color: t.toastBg, borderRadius: BorderRadius.circular(999), boxShadow: t.toastShadow),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 16,
              height: 16,
              decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: t.toastAction, width: 2)),
              alignment: Alignment.center,
              child: Container(width: 6, height: 6, decoration: BoxDecoration(shape: BoxShape.circle, color: t.toastAction)),
            ),
            const SizedBox(width: 8),
            Flexible(
              child: Text(words, maxLines: 2, textAlign: TextAlign.center, style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: t.toastText)),
            ),
          ],
        ),
      ),
    );
  }
}

/// Lets a touch on the button under the menu ([hole], in the screen's
/// coordinates) through to it: the button closes the menu on a tap and
/// records on a hold.
class _Hole extends SingleChildRenderObjectWidget {
  const _Hole({required this.hole, required super.child});
  final Rect? Function() hole;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderHole(hole);

  @override
  void updateRenderObject(BuildContext context, _RenderHole renderObject) => renderObject.hole = hole;
}

class _RenderHole extends RenderProxyBox {
  _RenderHole(this.hole);
  Rect? Function() hole;

  @override
  bool hitTest(BoxHitTestResult result, {required Offset position}) {
    final h = hole();
    if (h != null && h.contains(localToGlobal(position))) return false;
    return super.hitTest(result, position: position);
  }
}
