// The open look (docs/spec/mobile-app-look.md, "The open look"; the founder,
// 23 December 2026): no cards. A page is its own surface: large type, space
// and thin lines set its parts apart, and where a page is about money its
// green runs edge to edge from the top of the phone, part of the page.
//
// It is on for the screens under a [TkOpen]; the kit's parts (rows,
// sections, tabs, heads, the balance) ask [TkOpen.on] and draw themselves
// so. Every other page keeps the calm look until it is moved over: put a
// TkOpen above it, look at it, done. A sheet or a page pushed from an open
// screen is not under it.

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'kit.dart' show TkPress;
import 'tap_area.dart';

/// The open look, for [child] and all under it.
class TkOpen extends StatelessWidget {
  const TkOpen({super.key, required this.child});
  final Widget child;

  /// Whether the open look is in force here.
  static bool on(BuildContext context) => context.dependOnInheritedWidgetOfExactType<_OpenOn>() != null;

  @override
  Widget build(BuildContext context) {
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final look = dark ? tkLookOpenDark : tkLookOpenLight;
    return _OpenOn(
      child: TkTheme.recolour(
        context,
        (t) => t.copyWith(text: dark ? const Color(0xFFEEF5EF) : const Color(0xFF0D1E17), muted: dark ? const Color(0xFF96A69D) : const Color(0xFF5C6B63), panel: look.ground),
        child,
        look: look,
      ),
    );
  }
}

class _OpenOn extends InheritedWidget {
  const _OpenOn({required super.child});
  @override
  bool updateShouldNotify(_OpenOn old) => false;
}

/// The page's green, edge to edge: what is on it in white, lime for what
/// acts. The head and what scrolls under it are each on one, and the light
/// at its top right runs through both as if it were one sheet: it is
/// painted from the screen's corner, not the part's.
class TkPine extends StatelessWidget {
  const TkPine({super.key, required this.child, this.rounded = false});
  final Widget child;

  /// Its foot rounded, where the page begins under it.
  final bool rounded;

  static const white = Color(0xFFFFFFFF);

  /// Words that wait on the green (a label, a date).
  static const soft = Color(0xFFB5CDBF);

  /// The words that say it goes well, on the green.
  static const good = Color(0xFFD6F78C);

  @override
  Widget build(BuildContext context) => _PineGround(
    foot: rounded ? 36 : 0,
    width: MediaQuery.sizeOf(context).width,
    child: TkTheme.recolour(
      context,
      (x) => x.copyWith(text: white, muted: soft, tkSoft: const Color(0x24FFFFFF)),
      child,
      look: tkLookOpenPine,
    ),
  );
}

class _PineGround extends SingleChildRenderObjectWidget {
  const _PineGround({required this.foot, required this.width, required super.child});
  final double foot, width;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderPine(foot, width);

  @override
  void updateRenderObject(BuildContext context, _RenderPine o) => o
    ..foot = foot
    ..width = width;
}

class _RenderPine extends RenderProxyBox {
  _RenderPine(this._foot, this._width);
  double _foot, _width;
  set foot(double x) {
    if (x == _foot) return;
    _foot = x;
    markNeedsPaint();
  }

  set width(double x) {
    if (x == _width) return;
    _width = x;
    markNeedsPaint();
  }

  static const _light = RadialGradient(
    center: Alignment(0.9, -1.1),
    radius: 1.35,
    colors: [Color(0xFF1B6A4C), Color(0xFF0D4431), Color(0xFF07291E)],
    stops: [0, 0.45, 1],
  );

  @override
  void paint(PaintingContext context, Offset offset) {
    // Where this part is on the screen: the light is the screen's. Its
    // paint is asked for again as the page scrolls (the scroll view paints
    // what it holds afresh).
    final at = localToGlobal(Offset.zero);
    final screen = Rect.fromLTWH(offset.dx - at.dx, offset.dy - at.dy, _width, _width * 1.35);
    final r = offset & size;
    context.canvas.drawRRect(
      RRect.fromRectAndCorners(r, bottomLeft: Radius.circular(_foot), bottomRight: Radius.circular(_foot)),
      Paint()..shader = _light.createShader(screen),
    );
    super.paint(context, offset);
  }
}

/// What a page is about, in money, on the green: the ₦ small and lime at
/// its shoulder, the kobo quiet. Whole, always: too wide, it shrinks.
class TkHeroMoney extends StatelessWidget {
  const TkHeroMoney(this.words, {super.key, this.size = 60});
  final String words;
  final double size;

  @override
  Widget build(BuildContext context) => FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text.rich(span(words, size), maxLines: 1, softWrap: false));

  /// The figure's parts, for one that counts up.
  static TextSpan span(String words, double size) {
    final style = tkOpenType(words, size: size, lineHeight: 1.1, color: TkPine.white);
    final m = RegExp(r'^([−-]?)₦([\d,]+)(\.\d\d)?$').firstMatch(words);
    if (m == null) return TextSpan(text: words, style: style);
    return TextSpan(
      style: style,
      children: [
        if (m[1]!.isNotEmpty) TextSpan(text: m[1]),
        WidgetSpan(
          alignment: PlaceholderAlignment.top,
          child: Padding(
            padding: EdgeInsets.only(top: size * 0.2, right: size * 0.02),
            child: Text('₦', style: tkOpenType('₦', size: size * 0.58, lineHeight: 1, letterSpacing: 0, color: tkLookOpenPine.accent)),
          ),
        ),
        TextSpan(text: m[2]),
        if (m[3] != null) TextSpan(text: m[3], style: TextStyle(color: TkPine.white.withValues(alpha: 0.62))),
      ],
    );
  }
}

/// A page's scrolling part in the open look: its green ([hero], when it
/// has one) and then what it holds on the page.
Widget tkOpenList(BuildContext context, {Widget? hero, required List<Widget> children, required double bottom, bool pulls = false}) {
  final ground = TkLook.of(context).ground;
  final list = SingleChildScrollView(
    physics: pulls ? const AlwaysScrollableScrollPhysics() : const BouncingScrollPhysics(),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (hero != null) ColoredBox(color: ground, child: TkPine(rounded: true, child: hero)),
        ColoredBox(
          color: ground,
          child: Padding(
            padding: EdgeInsets.fromLTRB(16, hero == null ? 4 : 20, 16, bottom),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
          ),
        ),
      ],
    ),
  );
  if (hero == null) return list;
  // Pulled down past its top (an iPhone's bounce), more of the green shows.
  return Stack(
    children: [
      const Positioned(top: 0, left: 0, right: 0, height: 160, child: TkPine(child: SizedBox.expand())),
      Positioned.fill(child: list),
    ],
  );
}

/// The mark under the tab that is open, in words or in figures.
class TkTabMark extends StatelessWidget {
  const TkTabMark({super.key, required this.on, required this.child, this.pad = const EdgeInsets.fromLTRB(0, 12, 0, 13)});
  final bool on;
  final Widget child;
  final EdgeInsets pad;

  @override
  Widget build(BuildContext context) => Stack(
    children: [
      Padding(padding: pad, child: child),
      Positioned(
        left: 0,
        right: 0,
        bottom: 0,
        child: AnimatedOpacity(
          opacity: on ? 1 : 0,
          duration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 200),
          child: Container(height: 3, decoration: BoxDecoration(color: TkLook.of(context).on, borderRadius: const BorderRadius.vertical(top: Radius.circular(3)))),
        ),
      ),
    ],
  );
}

/// Tabs in a row over a hairline, scrolling sideways past the screen's
/// edge: the open look's filters, in words (`TkChips`) or in figures
/// ([TkFigureTabs]).
class TkTabRow extends StatelessWidget {
  const TkTabRow({super.key, required this.label, required this.children, this.gap = 26, this.side = 20});
  final String label;
  final List<Widget> children;
  final double gap, side;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: label,
    explicitChildNodes: true,
    child: DecoratedBox(
      decoration: BoxDecoration(border: Border(bottom: BorderSide(color: TkLook.of(context).line))),
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        physics: const BouncingScrollPhysics(),
        padding: EdgeInsets.symmetric(horizontal: side),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [for (final (i, c) in children.indexed) ...[if (i > 0) SizedBox(width: gap), c]],
        ),
      ),
    ),
  );
}

/// Stages side by side, each its count large over its name, a line under
/// the open one (the Orders tab's).
class TkFigureTabs<T> extends StatelessWidget {
  const TkFigureTabs({super.key, required this.tabs, required this.on, required this.onPick, this.label = 'Stages'});
  final List<(T, int, String)> tabs;
  final T on;
  final ValueChanged<T> onPick;
  final String label;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkTabRow(
      label: label,
      gap: 28,
      children: [
        for (final (v, n, name) in tabs)
          TapArea(
            child: Semantics(
              button: true,
              selected: v == on,
              label: '$name $n',
              excludeSemantics: true,
              onTap: () => onPick(v),
              child: TkPress(
                onTap: () => onPick(v),
                scale: 0.96,
                child: TkTabMark(
                  on: v == on,
                  pad: const EdgeInsets.only(bottom: 14),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('$n', style: tkOpenType('$n', size: 38, lineHeight: 1.05, letterSpacing: -1.2, color: v == on ? t.text : t.muted)),
                      const SizedBox(height: 4),
                      Text(name, style: tkText(size: 14, weight: v == on ? 600 : 500, lineHeight: 1.3, color: v == on ? t.text : t.muted)),
                    ],
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

/// A page's figures on the page itself, two across with a thin cross
/// between them (Today's), in place of tiles.
class TkFigureCross extends StatelessWidget {
  const TkFigureCross({super.key, required this.cells, this.across = 2});

  /// One at the largest text.
  final int across;
  final List<Widget> cells;

  @override
  Widget build(BuildContext context) {
    final line = BorderSide(color: TkLook.of(context).line);
    final rows = [for (var i = 0; i < cells.length; i += across) cells.sublist(i, i + across > cells.length ? cells.length : i + across)];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (r, row) in rows.indexed)
          Container(
            margin: const EdgeInsets.symmetric(horizontal: 4),
            decoration: BoxDecoration(border: r == rows.length - 1 ? null : Border(bottom: line)),
            child: IntrinsicHeight(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (i, c) in row.indexed)
                    Expanded(
                      child: DecoratedBox(
                        decoration: BoxDecoration(border: i == 0 && row.length == 2 ? Border(right: line) : null),
                        child: Padding(padding: EdgeInsets.fromLTRB(i == 0 ? 0 : 20, r == 0 ? 6 : 18, i == 0 ? 16 : 0, 18), child: c),
                      ),
                    ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}
