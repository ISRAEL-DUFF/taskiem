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

import 'dart:math' as math;
import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart' show TkPress;
import 'mobile.dart' show tkAmountFits, tkWordsWide;
import 'sheet.dart' show TkLines;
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

  /// The green as one colour (a small picture of the app).
  static const ground = Color(0xFF0D4431);

  /// Words that wait on the green (a label, a date).
  static const soft = Color(0xFFB5CDBF);

  /// The words that say it goes well, on the green.
  static const good = Color(0xFFD6F78C);

  /// Past its day, on the green: the overdue part of a bar, how many are late.
  static const late = Color(0xFFFFB45E);

  @override
  Widget build(BuildContext context) => _PineGround(
    foot: rounded ? 36 : 0,
    width: MediaQuery.sizeOf(context).width,
    child: TkTheme.recolour(
      context,
      // A button on it is lime, whatever the phone's theme.
      (x) => x.copyWith(text: white, muted: soft, tkSoft: const Color(0x24FFFFFF), primary: const Color(0xFFC8F169), primaryText: const Color(0xFF0A3829)),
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

/// Taskiem's mark on the page's green, the brand's own file with nothing
/// redrawn: its ground is dark where the "t" and its dot are bright, and the
/// filter lets only the bright through, so no edge of the ground shows on the
/// green's light. [faint]: large and pale behind what a page says.
class TkPineMark extends StatelessWidget {
  const TkPineMark({super.key, required this.size, this.faint = false});
  final double size;
  final bool faint;

  /// Colours as they are; seen by how much red they hold (the mark's
  /// ground has almost none, its lime and white plenty).
  static const _brightOnly = ColorFilter.matrix([
    1, 0, 0, 0, 0, //
    0, 1, 0, 0, 0, //
    0, 0, 1, 0, 0, //
    1.6, 0, 0, 0, -45, //
  ]);

  @override
  Widget build(BuildContext context) {
    final mark = ColorFiltered(colorFilter: _brightOnly, child: SvgPicture.asset('assets/brand/mark.svg', width: size, height: size));
    return ExcludeSemantics(child: faint ? Opacity(opacity: 0.1, child: mark) : mark);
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

/// The figure a page or a sheet is about, off the green (what is sent, the
/// account number to pay into): Inter, bold, tight, in its digits' own
/// widths. As [tkGreenMoney], put it in a `FittedBox`.
TextStyle tkOpenFigure({required double size, required Color color}) => tkDisplay(size: size, weight: 700, lineHeight: 1.15, color: color);

/// The line round what is not chosen (a pill, a PIN's empty dot).
Color tkOpenEdge(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? const Color(0xFF2C3A32) : const Color(0xFFD3DAD3);

/// A PIN's empty dot.
Color tkPinEdge(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? const Color(0xFF4A5A51) : const Color(0xFFB9C4BC);

/// The pale amber behind a mark that waits.
Color tkAmberGround(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? const Color(0xFF3A2811) : const Color(0xFFFBEBD6);

/// The pale green behind a mark that says all is well, or a list with
/// nothing in it.
Color tkMarkGround(BuildContext context) => TkLook.of(context).accent.withValues(alpha: TkTheme.of(context).mode == TkMode.dark ? 0.16 : 0.11);

/// The colours of a whole cut into shares (where money came from, what it
/// went on), the largest first: one family of green.
List<Color> tkOpenShares(BuildContext context) => TkTheme.of(context).mode == TkMode.dark
    ? const [Color(0xFFC8F169), Color(0xFF3F9E77), Color(0xFF5F7A6C), Color(0xFF34473D)]
    : const [Color(0xFF1C8659), Color(0xFF8CCB4A), Color(0xFFBFD6C8), Color(0xFF8E9F95)];

/// A few words that stand out in a line of quiet ones (13 days late), in
/// [color]: the font's own semibold, never one the phone thickens itself.
TextStyle tkStandOut([Color? color]) => TextStyle(fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 600)], color: color);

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
  const TkInWords({super.key, required this.label, this.semantics, this.onTap, this.size = 14, this.icon, this.worded = false, this.flush = false, this.danger = false, this.quiet = false, this.caret = false, this.iconSize, this.room = EdgeInsets.zero});

  /// The icon's own size (a call at a booking's end); 19 alone, 20 beside words.
  final double? iconSize;

  /// Space round the words that is a finger's too, taken out of the gaps
  /// beside them: a parent only as tall as the words (a [Wrap], an [Align])
  /// keeps a press beside them from reaching them.
  final EdgeInsets room;

  /// A small caret after the words: they open a choice (Every reason).
  final bool caret;

  /// In red: it ends or removes something.
  final bool danger;

  /// In grey: a way out beside what the page is for (Cancel, Sign out).
  final bool quiet;

  /// The [icon] beside the words, not in their place.
  final bool worded;

  /// At the start of its line, in line with the words above it.
  final bool flush;
  final String label;
  final String? semantics;
  final VoidCallback? onTap;
  final double size;

  /// An icon in the words' place (Copy).
  final String? icon;

  @override
  Widget build(BuildContext context) {
    final ink = onTap == null || quiet ? TkTheme.tokens(context).muted : (danger ? TkTheme.tokens(context).danger : TkLook.of(context).accent);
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
            padding: EdgeInsets.only(left: flush ? 0 : 4) + room,
            child: icon != null && !worded
                ? TkIcon(icon!, size: iconSize ?? 19, stroke: 1.9, color: ink)
                : Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (icon != null) ...[TkIcon(icon!, size: iconSize ?? 20, stroke: 1.8, color: ink), const SizedBox(width: 7)],
                      Flexible(child: Text(label, style: tkText(size: size, weight: 600, lineHeight: 1.35, color: ink))),
                      if (caret) ...[const SizedBox(width: 4), TkIcon('b-caret', size: 14, stroke: 2.2, color: ink)],
                    ],
                  ),
          ),
        ),
      ),
    );
  }
}

/// Words that act ([TkInWords]) alone on their line: the room over and under
/// them is a finger's too (a parent only as tall as the words would keep a
/// press beside them from reaching them).
class TkWordsLine extends StatelessWidget {
  const TkWordsLine(this.child, {super.key, this.top = 10, this.bottom = 10});
  final Widget child;
  final double top;
  final double bottom;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: Padding(padding: EdgeInsets.only(top: top, bottom: bottom), child: child),
  );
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
  const TkRail({super.key, required this.steps, this.ahead = false});

  /// Steps still to come (the parts of a payment plan): no ring filled, the
  /// words quiet.
  final bool ahead;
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
                    decoration: BoxDecoration(shape: BoxShape.circle, color: i == steps.length - 1 && !ahead ? look.on : null, border: Border.all(color: look.on, width: 2.4)),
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
                            Text(s.title, style: tkText(size: 16.5, weight: ahead ? 400 : 500, lineHeight: 1.3, color: ahead ? t.muted : t.text)),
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
  const TkKeyLines(this.lines, {super.key, this.large = false});

  /// On the page itself, each a row with a hairline under it.
  final bool large;
  final List<({Color color, String words, String amount})> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      children: [
        for (final (i, l) in lines.indexed) ...[
          if (large && i > 0) Padding(padding: const EdgeInsets.only(left: 30, right: 4), child: ColoredBox(color: TkLook.of(context).line, child: const SizedBox(height: 1, width: double.infinity))),
          MergeSemantics(
            child: Padding(
              padding: large ? const EdgeInsets.symmetric(horizontal: 4, vertical: 11) : const EdgeInsets.symmetric(vertical: 3),
              child: Row(
                children: [
                  TkKeyDot(l.color, room: 11),
                  SizedBox(width: large ? 15 : 9),
                  Expanded(child: Text(l.words, style: large ? tkText(size: 15.5, weight: 500, lineHeight: 1.35, color: t.text) : tkText(size: 14, lineHeight: 1.35, color: t.muted))),
                  const SizedBox(width: 10),
                  // Whole beside its words, billions at the largest text too.
                  ConstrainedBox(
                    constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.55),
                    child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerRight, child: Text(l.amount, maxLines: 1, style: tkOpenAmount(size: large ? 16 : 14, weight: large ? 600 : 650, color: t.text))),
                  ),
                ],
              ),
            ),
          ),
        ],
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
                        decoration: BoxDecoration(border: i < row.length - 1 ? Border(right: line) : null),
                        child: Padding(padding: EdgeInsets.fromLTRB(i == 0 ? 0 : (across > 2 ? 16 : 20), r == 0 ? 6 : 18, i < row.length - 1 ? (across > 2 ? 10 : 16) : 0, 18), child: c),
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

/// How it stands, or what it is about, on a pale round over a receipt's
/// figure: a green tick once done, an amber clock while it waits, red when
/// it failed.
class TkMark extends StatelessWidget {
  const TkMark(this.icon, {super.key, required this.ink, required this.ground, this.duo = false});
  final String icon;
  final Color ink, ground;

  /// A thing's own icon (a bank), its shape filled softly.
  final bool duo;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: Container(
      width: 68,
      height: 68,
      alignment: Alignment.center,
      decoration: BoxDecoration(shape: BoxShape.circle, color: ground),
      child: TkIcon(icon, size: 31, stroke: duo ? 1.8 : 2.4, duo: duo, color: ink),
    ),
  );
}

/// A receipt's top, centred: its [mark] (whose face, how it stands), a few
/// words ("You are sending"), the money large and whole, and [children]
/// under it (to whom, what it buys). The caller says it all in one label.
class TkReceiptTop extends StatelessWidget {
  const TkReceiptTop({super.key, required this.mark, required this.words, this.ink, required this.amount, this.struck = false, this.children = const []});
  final Widget mark;
  final String words;

  /// The words' colour when they say how it stands; quiet words when null.
  final Color? ink;
  final String amount;

  /// Struck through: it no longer counts (a voided receipt).
  final bool struck;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 14, 4, 4),
      child: Column(
        children: [
          mark,
          const SizedBox(height: 15),
          Text(words, textAlign: TextAlign.center, style: tkText(size: 16, weight: ink == null ? 400 : 650, lineHeight: 1.35, color: ink ?? t.muted)),
          const SizedBox(height: 4),
          FittedBox(fit: BoxFit.scaleDown, child: Text(amount, maxLines: 1, style: struck ? tkOpenFigure(size: 40, color: t.muted).copyWith(decoration: TextDecoration.lineThrough, decorationColor: t.muted) : tkOpenFigure(size: 40, color: t.text))),
          const SizedBox(height: 6),
          ...children,
        ],
      ),
    );
  }
}

/// A receipt's lines, label and value, torn off above and below.
class TkReceiptLines extends StatelessWidget {
  const TkReceiptLines(this.rows, {super.key});
  final List<(String, String)> rows;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [const TkOpenLine(dashed: true), const SizedBox(height: 7), TkLines(rows), const SizedBox(height: 7), const TkOpenLine(dashed: true)],
  );
}

/// A receipt's closing words, centred, torn off above and below: what
/// happens next.
class TkReceiptWords extends StatelessWidget {
  const TkReceiptWords(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      const TkOpenLine(dashed: true),
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 18),
        child: Text(words, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.45, color: TkTheme.tokens(context).muted)),
      ),
      const TkOpenLine(dashed: true),
    ],
  );
}

/// Whom it goes to, under a receipt's figure: the name, and where.
class TkReceiptWho extends StatelessWidget {
  const TkReceiptWho({super.key, required this.name, required this.where});
  final String name, where;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      children: [
        Text(name, textAlign: TextAlign.center, style: tkOpenType(name, size: 21, lineHeight: 1.3, color: t.text)),
        const SizedBox(height: 2),
        Text(where, textAlign: TextAlign.center, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
      ],
    );
  }
}

/// A name the bank (or the electricity company, the TV provider) gave for
/// the number, in the accent with its tick; a line under it, in line with
/// the name. The caller says whose word it is.
class TkCheckedName extends StatelessWidget {
  const TkCheckedName(this.name, {super.key, this.sub = '', this.center = false});
  final String name, sub;
  final bool center;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final open = TkOpen.on(context);
    return Column(
      crossAxisAlignment: center ? CrossAxisAlignment.center : CrossAxisAlignment.start,
      children: [
        if (name.isNotEmpty)
          Row(
            mainAxisSize: center ? MainAxisSize.min : MainAxisSize.max,
            children: [
              Container(
                width: 22,
                height: 22,
                decoration: BoxDecoration(color: look.chipOn, shape: BoxShape.circle),
                alignment: Alignment.center,
                child: TkIcon('b-check', size: 14, stroke: 3, color: look.accent),
              ),
              SizedBox(width: open ? 9 : 8),
              Flexible(child: Text(name, style: tkText(size: open ? 16 : 17, weight: open ? 650 : 700, lineHeight: 1.3, letterSpacing: open ? 0 : 0.2, color: look.accent))),
            ],
          ),
        if (sub.isNotEmpty)
          Padding(
            padding: EdgeInsets.only(left: center || name.isEmpty || !open ? 0 : 31, top: open && name.isNotEmpty ? 2 : 0),
            child: Text(sub, textAlign: center ? TextAlign.center : TextAlign.start, style: tkText(size: open ? 14 : 13.5, lineHeight: open ? 1.4 : 1.35, color: t.muted)),
          ),
      ],
    );
  }
}

/// Something to copy where it is shown (an account number to pay into, a
/// bank): its quiet [label], the words themselves, large when it is what
/// the page is about ([figure]), and Copy at the end.
class TkCopyLine extends StatelessWidget {
  const TkCopyLine({super.key, this.label = '', required this.words, required this.copy, required this.onCopy, this.figure = 0, this.spoken});
  final String label, words;

  /// What Copy says to a screen reader ("Copy the account number").
  final String copy;
  final VoidCallback onCopy;

  /// How large, for a number; 0 for words.
  final double figure;

  /// How the words are read out (a number digit by digit).
  final String? spoken;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Row(
      children: [
        Expanded(
          child: MergeSemantics(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (label.isNotEmpty) Text(label, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                if (figure > 0)
                  FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(words, maxLines: 1, semanticsLabel: spoken, style: tkOpenFigure(size: figure, color: t.text)))
                else
                  Text(words, semanticsLabel: spoken, style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
              ],
            ),
          ),
        ),
        const SizedBox(width: 12),
        TkInWords(label: 'Copy', semantics: copy, icon: 'b-copy', worded: true, size: 15, onTap: onCopy),
      ],
    );
  }
}

/// The week ahead (or any few stretches) as bars on the page's green: lime
/// where there is something, a thin line where there is not, each named.
class TkPineBars extends StatelessWidget {
  const TkPineBars({super.key, required this.values, this.labels = const [], this.height = 72, this.over = const []});
  final List<double> values;

  /// Each one's own figure, short, over it (4.83m): the last is what the
  /// page is about, lime and bold, those before it quiet.
  final List<String> over;

  /// Under each; none for a day's hours, too many to name.
  final List<String> labels;
  final double height;

  @override
  Widget build(BuildContext context) {
    final top = values.fold<double>(0, (a, b) => b > a ? b : a);
    final look = TkLook.of(context);
    return ExcludeSemantics(
      child: LayoutBuilder(builder: (context, box) {
        // The names all of one size, the longest whole in its part.
        final gap = labels.isEmpty ? 5.0 : 9.0;
        final part = (box.maxWidth - gap * (values.length - 1)) / values.length;
        final widest = labels.fold<double>(1, (a, w) => math.max(a, tkWordsWide(context, w, tkText(size: 13, weight: 650))));
        final size = 13.0 * math.min(1.0, part / widest);
        return Row(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          for (final (i, v) in values.indexed) ...[
            if (i > 0) SizedBox(width: gap),
            Expanded(
              child: Column(
                children: [
                  if (over.isNotEmpty) ...[
                    FittedBox(fit: BoxFit.scaleDown, child: Text(over[i], maxLines: 1, style: tkText(size: 13, weight: i == values.length - 1 ? 700 : 400, lineHeight: 1.35, color: i == values.length - 1 ? TkPine.white : TkPine.soft))),
                    const SizedBox(height: 5),
                  ],
                  Container(
                    height: v <= 0 || top <= 0 ? 3 : (height * v / top).clamp(6, height),
                    decoration: BoxDecoration(
                      color: v > 0 && (over.isEmpty || i == values.length - 1) ? look.accent : TkPine.white.withValues(alpha: 0.22),
                      borderRadius: const BorderRadius.vertical(top: Radius.circular(7), bottom: Radius.circular(3)),
                    ),
                  ),
                  if (labels.isNotEmpty) const SizedBox(height: 8),
                  if (labels.isNotEmpty) FittedBox(fit: BoxFit.scaleDown, child: Text(labels[i], maxLines: 1, style: tkText(size: size, weight: v > 0 && (over.isEmpty || i == values.length - 1) ? 650 : 400, lineHeight: 1.35, color: v > 0 && (over.isEmpty || i == values.length - 1) ? TkPine.white : TkPine.soft))),
                ],
              ),
            ),
          ],
        ],
      );
      }),
    );
  }
}

/// Under words said over the camera's picture, from clear to this.
const tkScrim = Color(0xCC07291E);
