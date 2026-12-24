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
import 'icon.dart';
import 'kit.dart' show TkPress;
import 'mobile.dart' show tkAmountFits;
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
        _OpenPage(child: child),
        look: look,
      ),
    );
  }
}

/// The page itself, for its green: where the light is measured from
/// ([_RenderPine]), so a page sliding in is lit as one that has come.
class _OpenPage extends SingleChildRenderObjectWidget {
  const _OpenPage({required super.child});
  @override
  RenderObject createRenderObject(BuildContext context) => _RenderOpenPage();
}

class _RenderOpenPage extends RenderProxyBox {}

class _OpenOn extends InheritedWidget {
  const _OpenOn({required super.child});
  @override
  bool updateShouldNotify(_OpenOn old) => false;
}

/// The page's green, edge to edge: what is on it in white, lime for what
/// acts. The head and what scrolls under it are each on one, and the light
/// at its top right runs through both as if it were one sheet: it is
/// painted from the page's corner, not the part's.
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
    // Where this part is on its page: the light is the page's. Never where
    // it is on the screen: a page first painted while it slides in is not
    // painted again when it stops, and its head would keep a light from
    // halfway across. As the page scrolls, the scroll view paints what it
    // holds afresh.
    RenderObject? page = parent;
    while (page != null && page is! _RenderOpenPage) {
      page = page.parent;
    }
    final at = localToGlobal(Offset.zero, ancestor: page);
    final screen = Rect.fromLTWH(offset.dx - at.dx, offset.dy - at.dy, _width, _width * 1.35);
    final r = offset & size;
    context.canvas.drawRRect(
      RRect.fromRectAndCorners(r, bottomLeft: Radius.circular(_foot), bottomRight: Radius.circular(_foot)),
      Paint()..shader = _light.createShader(screen),
    );
    super.paint(context, offset);
  }
}

/// What a page is about, in money, on the green (Today's money in, the
/// Wallet's balance): Inter, bold, the ₦ and the kobo as the rest (the
/// founder's choice, 23 December 2026). Whole, always: put it in a
/// `FittedBox`, so it shrinks before it is ever cut.
final TextStyle tkGreenMoney = tkDisplay(size: 31, weight: 700, lineHeight: 1.15, color: TkPine.white).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);

/// An amount in a list or on an item (a row's money, an order's total, a
/// price): Inter as [tkGreenMoney], its digits of one width so a column of
/// them lines up. The titles are Geologica's; money never is.
TextStyle tkOpenAmount({required Color color, double size = 16, double weight = 600}) =>
    tkText(size: size, weight: weight, lineHeight: 1.35, color: color).copyWith(fontFeatures: const [FontFeature.tabularFigures(), FontFeature('cv11'), FontFeature('ss01')]);

/// The colours of a whole cut into shares (where money came from, what it
/// went on), the largest first: one family of green.
List<Color> tkOpenShares(BuildContext context) => TkTheme.of(context).mode == TkMode.dark
    ? const [Color(0xFFC8F169), Color(0xFF3F9E77), Color(0xFF5F7A6C), Color(0xFF34473D)]
    : const [Color(0xFF1C8659), Color(0xFF8CCB4A), Color(0xFFBFD6C8), Color(0xFF8E9F95)];

/// The ground's own line across the page, from words to words.
class TkOpenLine extends StatelessWidget {
  const TkOpenLine({super.key, this.dashed = false});

  /// As a receipt is torn.
  final bool dashed;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(horizontal: 4),
    child: dashed ? CustomPaint(painter: _Dashes(TkLook.of(context).line), child: const SizedBox(height: 2)) : ColoredBox(color: TkLook.of(context).line, child: const SizedBox(height: 1)),
  );
}

/// A short action in a line's own words (Show, beside what is hidden): the
/// accent, a finger's room round it, no taller than the line.
class TkInWords extends StatelessWidget {
  const TkInWords({super.key, required this.label, this.semantics, this.onTap, this.size = 14, this.icon});
  final String label;
  final String? semantics;
  final VoidCallback? onTap;
  final double size;

  /// An icon in the words' place (Copy).
  final String? icon;

  @override
  Widget build(BuildContext context) {
    final ink = onTap == null ? TkTheme.tokens(context).muted : TkLook.of(context).accent;
    return TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: semantics ?? label,
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.only(left: 4),
            child: icon != null ? TkIcon(icon!, size: 19, stroke: 1.9, color: ink) : Text(label, style: tkText(size: size, weight: 600, lineHeight: 1.35, color: ink)),
          ),
        ),
      ),
    );
  }
}

class _Dashes extends CustomPainter {
  _Dashes(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()
      ..color = color
      ..strokeWidth = 2;
    // As many dashes as fit, the last ending where the line does.
    final n = (size.width / 10).ceil();
    if (n < 2) return;
    final step = (size.width - 6) / (n - 1);
    for (var i = 0; i < n; i++) {
      canvas.drawLine(Offset(i * step, 1), Offset(i * step + 6, 1), p);
    }
  }

  @override
  bool shouldRepaint(_Dashes old) => old.color != color;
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

/// What happened, in order, down a line: a ring each, the last filled, its
/// words, when and how under them, and its money at the end.
class TkRail extends StatelessWidget {
  const TkRail({super.key, required this.steps});
  final List<({String title, String line, String amount})> steps;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // The ring is centred on the title's first line.
    final first = MediaQuery.textScalerOf(context).scale(16.5) * 1.3;
    final money = tkOpenAmount(color: t.text);
    // Beside a long figure there is no room for the words: it goes under.
    final below = steps.any((s) => !tkAmountFits(context, s.amount, money));
    Widget figure(String x) => FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(x, maxLines: 1, softWrap: false, style: money));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, s) in steps.indexed)
          MergeSemantics(
            child: Stack(
              children: [
                if (i > 0) Positioned(left: 17, top: 0, height: 7 + first / 2 - 7, child: ColoredBox(color: look.line, child: const SizedBox(width: 2))),
                if (i < steps.length - 1) Positioned(left: 17, top: 7 + first / 2 + 7, bottom: 0, child: ColoredBox(color: look.line, child: const SizedBox(width: 2))),
                Positioned(
                  left: 11,
                  top: 7 + first / 2 - 7,
                  child: Container(
                    width: 14,
                    height: 14,
                    decoration: BoxDecoration(shape: BoxShape.circle, color: i == steps.length - 1 ? look.on : null, border: Border.all(color: look.on, width: 2.4)),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(48, 7, 4, 11),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(s.title, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                            if (s.line.isNotEmpty) Text(s.line, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
                            if (below && s.amount.isNotEmpty) figure(s.amount),
                          ],
                        ),
                      ),
                      if (!below && s.amount.isNotEmpty) ...[const SizedBox(width: 10), Text(s.amount, style: money)],
                    ],
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// The dot that ties a row to its part of a [TkSplitBar], in an icon's
/// place at the row's start.
class TkKeyDot extends StatelessWidget {
  const TkKeyDot(this.color, {super.key, this.room = 28});
  final Color color;
  final double room;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: SizedBox(width: room, height: 11, child: Center(child: Container(width: 11, height: 11, decoration: BoxDecoration(color: color, shape: BoxShape.circle)))),
  );
}

/// A [TkSplitBar]'s key, a line each: its dot, its words, its money at the
/// end, whole.
class TkKeyLines extends StatelessWidget {
  const TkKeyLines(this.lines, {super.key});
  final List<({Color color, String words, String amount})> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      children: [
        for (final l in lines)
          MergeSemantics(
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 3),
              child: Row(
                children: [
                  TkKeyDot(l.color, room: 11),
                  const SizedBox(width: 9),
                  Expanded(child: Text(l.words, style: tkText(size: 14, lineHeight: 1.35, color: t.muted))),
                  const SizedBox(width: 10),
                  Text(l.amount, style: tkOpenAmount(size: 14, weight: 650, color: t.text)),
                ],
              ),
            ),
          ),
      ],
    );
  }
}

/// Tabs in a row over a hairline, scrolling sideways past the screen's
/// edge: the open look's filters, in words (`TkChips`) or in figures
/// ([TkFigureTabs]).
class TkTabRow extends StatelessWidget {
  const TkTabRow({super.key, required this.label, required this.children, this.gap = 26, this.side = 20, this.line = true});

  /// False where the row it is in draws the line (a Filter at its end).
  final bool line;
  final String label;
  final List<Widget> children;
  final double gap, side;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: label,
    explicitChildNodes: true,
    child: DecoratedBox(
      decoration: BoxDecoration(border: line ? Border(bottom: BorderSide(color: TkLook.of(context).line)) : null),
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
