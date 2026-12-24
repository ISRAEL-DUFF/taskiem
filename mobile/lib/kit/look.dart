// The parts of the pages away from the chat in their "Direction B" look
// (docs/spec/mobile-app-look.md): the top card a page opens with, small
// labels in an accent's colour, highlight tiles two across with a figure
// and a small chart, a day's line against a usual day's, the stages orders
// move through, a split bar, and the trend words beside a figure. None of
// them needs a goal set: each compares the business with itself or says
// where things stand. All stand still when the phone asks for less motion.

import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'open.dart';
import 'mobile.dart' show TkListRow, TkPanel, tkAmountFits, tkWordsWide;
import 'tap_area.dart';

bool _still(BuildContext context) => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

/// What a press opens, for a screen reader and a finger: the label, the
/// tap, and the press's give.
Widget _pressable({required Widget child, VoidCallback? onTap, String? label, double scale = 0.98}) {
  if (onTap == null) return Semantics(container: true, label: label, explicitChildNodes: true, child: child);
  return TapArea(
    child: Semantics(
      button: true,
      label: label,
      onTap: onTap,
      child: TkPress(onTap: onTap, scale: scale, child: child),
    ),
  );
}

/// The card a page opens with: the panel's colour, rounder than the rest,
/// and in the dark a faint lime light at its top left.
class TkTopCard extends StatelessWidget {
  const TkTopCard({super.key, required this.child, this.onTap, this.semanticsLabel, this.padding = const EdgeInsets.fromLTRB(4, 4, 4, 4)});
  // Calm: flat on the page, so its words line up with the labels around it.
  final Widget child;
  final VoidCallback? onTap;
  final String? semanticsLabel;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return _pressable(
      onTap: onTap,
      label: semanticsLabel,
      scale: 0.985,
      child: Container(
        padding: padding,
        decoration: BoxDecoration(
          color: look.glow.a == 0 ? look.card : null,
          borderRadius: BorderRadius.circular(24),
          gradient: look.glow.a == 0
              ? null
              : RadialGradient(center: const Alignment(-0.8, -1), radius: 1.2, colors: [Color.alphaBlend(look.glow, look.card), look.card], stops: const [0, 0.6]),
        ),
        child: child,
      ),
    );
  }
}

/// The page's one green card (calm, docs/spec/mobile-app-look.md): pine in
/// both themes, white words, lime for its accents, as the Wallet's card.
/// Only for what the page is about (Today's money in).
class TkPineCard extends StatelessWidget {
  const TkPineCard({super.key, required this.child, this.onTap, this.semanticsLabel, this.padding = const EdgeInsets.fromLTRB(18, 16, 18, 16)});
  final Widget child;
  final VoidCallback? onTap;
  final String? semanticsLabel;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    const white = Color(0xFFFFFFFF);
    // The open look: no card; the page's green is under it already (TkPine).
    if (TkOpen.on(context)) return _pressable(onTap: onTap, label: semanticsLabel, scale: 1, child: child);
    return _pressable(
      onTap: onTap,
      label: semanticsLabel,
      scale: 0.985,
      child: Container(
        padding: padding,
        decoration: BoxDecoration(color: t.brand, borderRadius: BorderRadius.circular(20)),
        child: TkTheme.recolour(
          context,
          (x) => x.copyWith(text: white, muted: white.withValues(alpha: 0.74), tkSoft: white.withValues(alpha: 0.14)),
          child,
          look: tkLookOnPine,
        ),
      ),
    );
  }
}

/// A small label in capitals in an accent's colour, its icon before it and
/// a few words at its end.
class TkEyebrow extends StatelessWidget {
  const TkEyebrow(this.label, {super.key, required this.color, this.icon, this.trailing});
  final String label;
  final Color color;
  final String? icon;
  final String? trailing;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // On the pine card its own colour (lime); else grey, or red for danger.
    final ink = TkLook.of(context).onPine ? color : (_isRed(context, color) ? TkLook.of(context).redInk : t.muted);
    // The label takes what the trailing words leave; they keep their own
    // width, up to two fifths of the screen ("LEAKS   2 open", as drawn).
    // (No LayoutBuilder: tiles in a row are measured for their height.)
    return Row(
      children: [
        // Calm (docs/spec/mobile-app-look.md): a small grey label in
        // sentence case, as a section's; red only for a leak or a failure.
        if (icon != null) ...[ExcludeSemantics(child: TkIcon(icon!, size: 15, stroke: 2, color: ink)), const SizedBox(width: 6)],
        Expanded(
          child: Text(label, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 13, weight: 500, lineHeight: 1.3, color: ink)),
        ),
        if (trailing != null) ...[
          const SizedBox(width: 6),
          ConstrainedBox(
            constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.4),
            child: Text(trailing!, maxLines: 1, overflow: TextOverflow.ellipsis, textAlign: TextAlign.end, style: tkText(size: 12, weight: 500, lineHeight: 1.3, color: t.muted)),
          ),
        ],
      ],
    );
  }
}

/// A figure large, as the top card and the tiles set it.
TextStyle tkFigure(BuildContext context, {double size = 28, Color? color}) =>
    tkDisplay(size: size, weight: 700, lineHeight: 1.1, color: color ?? TkTheme.tokens(context).text).copyWith(fontFeatures: tkTabular);

/// Figures in columns of equal width (`font-variant-numeric: tabular-nums`),
/// with Inter's letter features kept.
const tkTabular = <FontFeature>[FontFeature.tabularFigures(), FontFeature('cv11'), FontFeature('ss01')];

/// A highlight: its label in an accent's colour, a figure, a line under it,
/// and a small chart if it has one; pressed, it opens its page.
class TkHighlight extends StatelessWidget {
  const TkHighlight({
    super.key,
    required this.label,
    required this.color,
    this.value,
    this.icon,
    this.trailing,
    this.line,
    this.chart,
    this.wide = false,
    this.beside = false,
    this.onTap,
    this.semanticsLabel,
  });
  final String label;

  /// On a wide tile, the chart beside the figure rather than under it.
  final bool beside;
  final Color color;
  final String? icon;
  final String? trailing;
  /// The figure; none for a tile that is all chart.
  final String? value;
  final String? line;

  /// Under the figure (a meter, a split bar), or beside it on a wide tile.
  final Widget? chart;

  /// The whole row's width.
  final bool wide;
  final VoidCallback? onTap;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final figure = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (value != null)
          FittedBox(
            fit: BoxFit.scaleDown,
            alignment: Alignment.centerLeft,
            child: Text(value!, maxLines: 1, style: tkFigure(context, size: 20)),
          ),
        if (line != null && line!.isNotEmpty)
          Text(line!, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
      ],
    );
    return _pressable(
      onTap: onTap,
      label: semanticsLabel,
      scale: 0.97,
      child: Container(
        // Calm: flat, lined up with the labels around it.
        padding: const EdgeInsets.fromLTRB(4, 8, 4, 8),
        decoration: BoxDecoration(color: TkLook.of(context).card, borderRadius: BorderRadius.circular(20)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkEyebrow(label, color: color, icon: icon, trailing: trailing),
            const SizedBox(height: 8),
            if (beside && chart != null)
              Row(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  Flexible(child: figure),
                  const SizedBox(width: 12),
                  Expanded(child: chart!),
                ],
              )
            else ...[
              if (value != null || (line != null && line!.isNotEmpty)) figure,
              if (chart != null) ...[if (value != null) const SizedBox(height: 10) else const SizedBox(height: 4), chart!],
            ],
          ],
        ),
      ),
    );
  }
}

/// Highlights (docs/spec/mobile-app-look.md, "Simple pages"): no tiles side
/// by side; each figure a row, its label the row's words, what it says
/// under them, the figure at its end, whole. One with a chart (a split, a
/// day's bars) keeps it, under its label, the width of the page.
class TkHighlights extends StatelessWidget {
  const TkHighlights({super.key, required this.tiles});
  final List<TkHighlight> tiles;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final parts = <Widget>[];
    var rows = <Widget>[];
    void flush() {
      if (rows.isEmpty) return;
      parts.add(TkPanel(inset: 56, children: rows));
      rows = [];
    }
    for (final x in tiles) {
      if (x.chart != null) {
        flush();
        parts.add(x);
        continue;
      }
      rows.add(
        TkListRow(
          title: x.label,
          sub: [if (x.line != null && x.line!.isNotEmpty) x.line!, if (x.trailing != null && x.trailing!.isNotEmpty) x.trailing!].join(' · '),
          icon: x.icon ?? 'b-bars',
          square: x.color,
          amount: x.value,
          amountColor: _isRed(context, x.color) ? look.redInk : null,
          semanticsLabel: x.semanticsLabel,
          onTap: x.onTap,
        ),
      );
    }
    flush();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var i = 0; i < parts.length; i++) ...[if (i > 0) const SizedBox(height: 10), parts[i]],
      ],
    );
  }
}

/// Up, down or about the same: the words after an arrow, in a soft pill.
class TkTrend extends StatelessWidget {
  const TkTrend(this.words, {super.key, required this.up, this.pill = true});
  final String words;

  /// True up, false down, null about the same.
  final bool? up;
  final bool pill;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final ink = switch (up) {
      true => look.tealInk,
      false => look.orangeInk,
      null => t.muted,
    };
    final style = !pill && TkOpen.on(context) ? tkText(size: 14.5, weight: 600, lineHeight: 1.35, color: ink) : tkText(size: 12.5, weight: 700, lineHeight: 1.35, color: ink);
    final text = Text.rich(
      TextSpan(
        children: [
          if (up != null)
            WidgetSpan(
              alignment: PlaceholderAlignment.middle,
              child: Padding(
                padding: const EdgeInsets.only(right: 4),
                child: RotatedBox(quarterTurns: up! ? 0 : 2, child: TkIcon('b-up', size: 13, fill: true, color: ink)),
              ),
            ),
          TextSpan(text: words),
        ],
      ),
      maxLines: 2,
      overflow: TextOverflow.ellipsis,
      style: style,
    );
    if (!pill) return text;
    return Align(
      alignment: Alignment.centerLeft,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
        decoration: BoxDecoration(color: (up == null ? t.muted : ink).withValues(alpha: 0.13), borderRadius: BorderRadius.circular(999)),
        child: text,
      ),
    );
  }
}

/// A day's money as a line growing through the hours, over a usual day's,
/// dashed. [today] is the running total at each hour's start, from
/// midnight, up to [nowHour] (the hour of now, with its minutes as a
/// fraction); [usual] the same for a whole usual day (25 points), or null
/// when there is no history yet.
class TkDayLine extends StatelessWidget {
  const TkDayLine({super.key, required this.today, required this.nowHour, this.usual, required this.semanticsLabel, this.bleed = false});

  /// Edge to edge on the page's green (the open look): taller, no line
  /// under it, its hours in from the sides.
  final bool bleed;
  final List<double> today;
  final double nowHour;
  final List<double>? usual;
  final String semanticsLabel;

  /// The hours drawn: 6 am to 10 pm, wider when money came outside them.
  (int, int) _window() {
    var from = 6, to = 22;
    bool moved(List<double> xs, int i) => i > 0 && i < xs.length && xs[i] != xs[i - 1];
    for (final xs in [today, ?usual]) {
      for (var i = 1; i < xs.length; i++) {
        if (moved(xs, i)) {
          from = math.min(from, i - 1);
          to = math.max(to, math.min(24, i));
        }
      }
    }
    return (from, to);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (from, to) = _window();
    String h(int x) => x == 0 || x == 24 ? '12 am' : (x == 12 ? 'noon' : (x < 12 ? '$x am' : '${x - 12} pm'));
    final marks = [from, from + (to - from) ~/ 3, from + 2 * (to - from) ~/ 3, to];
    return Semantics(
      label: semanticsLabel,
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(
            height: bleed ? 150 : 112,
            child: TweenAnimationBuilder<double>(
              tween: Tween(begin: _still(context) ? 1 : 0, end: 1),
              duration: _still(context) ? Duration.zero : const Duration(milliseconds: 900),
              curve: Curves.easeOutCubic,
              builder: (context, grow, _) => CustomPaint(
                painter: _DayLinePainter(
                  today: today,
                  usual: usual,
                  nowHour: nowHour,
                  from: from.toDouble(),
                  to: to.toDouble(),
                  grow: grow,
                  line: look.lime,
                  usualColour: t.muted.withValues(alpha: 0.6),
                  base: bleed ? null : t.border,
                  card: bleed ? TkPine.white : t.panel,
                  bleed: bleed,
                ),
              ),
            ),
          ),
          SizedBox(height: bleed ? 10 : 6),
          Padding(
            padding: EdgeInsets.symmetric(horizontal: bleed ? 20 : 0),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [for (final m in marks) Text(h(m), style: tkText(size: bleed ? 12.5 : 11, lineHeight: 1.2, color: t.muted))],
            ),
          ),
        ],
      ),
    );
  }
}

class _DayLinePainter extends CustomPainter {
  _DayLinePainter({
    required this.today,
    required this.usual,
    required this.nowHour,
    required this.from,
    required this.to,
    required this.grow,
    required this.line,
    required this.usualColour,
    required this.base,
    required this.card,
    this.bleed = false,
  });
  final List<double> today;
  final List<double>? usual;
  final double nowHour, from, to, grow;
  final Color line, usualColour, card;
  final Color? base;
  final bool bleed;

  @override
  void paint(Canvas canvas, Size size) {
    final top = [...today, ...?usual].fold<double>(0, math.max);
    final max = top <= 0 ? 1.0 : top * 1.12;
    final pad = bleed ? 18.0 : 6.0;
    Offset at(double hour, double v) => Offset(
      (hour - from) / (to - from) * size.width,
      size.height - pad - (v / max) * (size.height - 2 * pad),
    );
    if (base case final b?) canvas.drawLine(Offset(0, size.height - 0.5), Offset(size.width, size.height - 0.5), Paint()..color = b);

    // A usual day: dashed, the whole window.
    final u = usual;
    if (u != null && u.length > 1) {
      final p = Paint()
        ..color = usualColour
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.8;
      final path = _smooth([for (var i = from.floor(); i <= to.ceil() && i < u.length; i++) at(i.toDouble(), u[i])]);
      for (final m in path.computeMetrics()) {
        for (var d = 0.0; d < m.length; d += 8) {
          canvas.drawPath(m.extractPath(d, math.min(d + 4, m.length)), p);
        }
      }
    }

    // Today: up to now, grown in from the left.
    final points = <Offset>[];
    final end = from + (nowHour.clamp(from, to) - from) * grow;
    for (var i = from.floor(); i <= end.floor() && i < today.length; i++) {
      points.add(at(i.toDouble(), today[i]));
    }
    if (today.isNotEmpty && end > points.length - 1 + from) {
      final i = end.floor().clamp(0, today.length - 1);
      final next = (i + 1 < today.length) ? today[i + 1] : today.last;
      points.add(at(end, today[i] + (next - today[i]) * (end - i)));
    }
    if (points.length < 2) return;
    final path = _smooth(points);
    final area = Path.from(path)
      ..lineTo(points.last.dx, size.height)
      ..lineTo(points.first.dx, size.height)
      ..close();
    canvas.drawPath(
      area,
      Paint()..shader = ui.Gradient.linear(Offset.zero, Offset(0, size.height), [line.withValues(alpha: 0.32), line.withValues(alpha: 0)]),
    );
    canvas.drawPath(
      path,
      Paint()
        ..color = line
        ..style = PaintingStyle.stroke
        ..strokeWidth = bleed ? 3.5 : 2.8
        ..strokeCap = StrokeCap.round,
    );
    final last = points.last;
    final guide = Paint()
      ..color = line.withValues(alpha: 0.5)
      ..strokeWidth = 1;
    for (var y = last.dy + 6; y < size.height; y += 5) {
      canvas.drawLine(Offset(last.dx, y), Offset(last.dx, math.min(y + 2, size.height)), guide);
    }
    if (bleed) {
      canvas.drawCircle(last, 14, Paint()..color = line.withValues(alpha: 0.22));
      canvas.drawCircle(last, 7, Paint()..color = card);
    } else {
      canvas.drawCircle(last, 6.5, Paint()..color = card);
      canvas.drawCircle(last, 4.5, Paint()..color = line);
    }
  }

  /// A line through the points, eased between them (a monotone curve, so
  /// a running total never seems to go down).
  static Path _smooth(List<Offset> p) {
    final path = Path()..moveTo(p.first.dx, p.first.dy);
    for (var i = 1; i < p.length; i++) {
      final a = p[i - 1], b = p[i];
      final mx = (a.dx + b.dx) / 2;
      path.cubicTo(mx, a.dy, mx, b.dy, b.dx, b.dy);
    }
    return path;
  }

  @override
  bool shouldRepaint(_DayLinePainter old) =>
      old.grow != grow || old.today != today || old.usual != usual || old.nowHour != nowHour || old.line != line || old.card != card;
}

/// The key under a chart: a short stroke of each line's colour, dashed for
/// the usual one, and its words.
class TkChartKey extends StatelessWidget {
  const TkChartKey({super.key, required this.items});
  final List<({String words, Color color, bool dashed})> items;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return ExcludeSemantics(
      child: Wrap(
        spacing: 14,
        runSpacing: 4,
        children: [
          for (final x in items)
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                SizedBox(
                  width: 14,
                  height: 3,
                  child: x.dashed
                      ? Row(children: [for (var i = 0; i < 2; i++) ...[if (i > 0) const SizedBox(width: 3), Container(width: 5, color: x.color)]])
                      : DecoratedBox(decoration: BoxDecoration(color: x.color, borderRadius: BorderRadius.circular(2))),
                ),
                const SizedBox(width: 6),
                Flexible(child: Text(x.words, style: tkText(size: 12, lineHeight: 1.3, color: t.muted))),
              ],
            ),
        ],
      ),
    );
  }
}

/// A stage orders move through: its word, how many are in it, its colour.
typedef TkStage = ({String label, int count, Color ink, Color dot});

/// The stages side by side, an arrow between each, the count large in the
/// stage's colour and a dot for each order (up to six).
class TkFlow extends StatelessWidget {
  const TkFlow({super.key, required this.stages});
  final List<TkStage> stages;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      label: stages.map((s) => '${s.label}: ${s.count}').join(', '),
      excludeSemantics: true,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (var i = 0; i < stages.length; i++) ...[
            if (i > 0)
              Padding(
                padding: const EdgeInsets.only(top: 12),
                child: TkIcon('chevron', size: 14, color: t.muted.withValues(alpha: 0.6)),
              ),
            Expanded(
              child: Column(
                children: [
                  FittedBox(
                    fit: BoxFit.scaleDown,
                    child: Text('${stages[i].count}', maxLines: 1, style: tkFigure(context, size: 30, color: stages[i].count == 0 ? t.muted : stages[i].ink)),
                  ),
                  // One word is never broken ("Confirme-d"): it is made a little smaller.
                  if (!stages[i].label.contains(' '))
                    FittedBox(fit: BoxFit.scaleDown, child: Text(stages[i].label, maxLines: 1, style: tkText(size: 12, weight: 600, lineHeight: 1.25, color: t.muted)))
                  else
                    Text(stages[i].label, textAlign: TextAlign.center, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 12, weight: 600, lineHeight: 1.25, color: t.muted)),
                  const SizedBox(height: 6),
                  SizedBox(
                    height: 7,
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (var d = 0; d < math.min(stages[i].count, 6); d++) ...[
                          if (d > 0) const SizedBox(width: 3),
                          Container(width: 7, height: 7, decoration: BoxDecoration(color: stages[i].dot, shape: BoxShape.circle)),
                        ],
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// A whole cut into shares: one bar, a gap between each share, and the key
/// under it.
class TkSplitBar extends StatelessWidget {
  const TkSplitBar({super.key, required this.parts, this.percent = true, this.legend = true, this.height = 12});

  /// The bar's own (8 on a page's green).
  final double height;

  /// False where the rows under the bar are its key.
  final bool legend;
  final List<({String label, int share, Color color})> parts;

  /// Each share's percent after its label in the key (false: the label
  /// says it, as an amount).
  final bool percent;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final shown = parts.where((p) => p.share > 0).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ExcludeSemantics(
          child: SizedBox(
            height: height,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < shown.length; i++) ...[
                  if (i > 0) const SizedBox(width: 3),
                  Expanded(
                    flex: math.max(1, shown[i].share),
                    child: DecoratedBox(decoration: BoxDecoration(color: shown[i].color, borderRadius: BorderRadius.circular(4))),
                  ),
                ],
              ],
            ),
          ),
        ),
        if (legend) const SizedBox(height: 10),
        if (legend) Wrap(
          spacing: 12,
          runSpacing: 4,
          children: [
            for (final p in shown)
              MergeSemantics(
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(width: 8, height: 8, decoration: BoxDecoration(color: p.color, shape: BoxShape.circle)),
                    const SizedBox(width: 5),
                    Flexible(child: Text(percent ? '${p.label} ${p.share}%' : p.label, style: tkText(size: 12, weight: 500, lineHeight: 1.3, color: t.muted))),
                  ],
                ),
              ),
          ],
        ),
      ],
    );
  }
}

/// Initials on a warm gradient, as the head shows the person.
class TkFace extends StatelessWidget {
  const TkFace(this.initials, {super.key, this.size = 40, this.colors});
  final String initials;
  final double size;

  /// Kept for the callers that pass a name's gradient ([tkFaceFor]); the
  /// calm look (docs/spec/mobile-app-look.md) draws every face as
  /// WhatsApp's empty photo: its own colour ([tkFaceTint]).
  final List<Color>? colors;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(shape: BoxShape.circle, color: tkFaceTint(context, initials).$1),
      child: Text(initials, maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: size * 0.36, weight: 600, color: tkFaceTint(context, initials).$2)),
    ),
  );
}

/// The grey of a face with no photo (calm).
Color tkFaceGrey(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? const Color(0xFF2A3A33) : const Color(0xFFDFE5E7);

/// A face with no photo, as WhatsApp's: its own colour's pale ground and
/// deep ink (light), deep ground and light ink (dark), chosen by [key] (its
/// name or letters) so a person keeps their colour everywhere.
(Color, Color) tkFaceTint(BuildContext context, String key) {
  final tints = TkTheme.of(context).mode == TkMode.dark ? tkFaceTintsDark : tkFaceTintsLight;
  var h = 0;
  for (final c in key.trim().toLowerCase().codeUnits) {
    h = (h * 31 + c) & 0x7fffffff;
  }
  return tints[h % tints.length];
}

/// Small bars, one a stretch (an hour), the one picked out full and the
/// rest soft: a tile's chart.
class TkMiniBars extends StatelessWidget {
  const TkMiniBars({super.key, required this.values, required this.color, this.picked, this.height = 46, this.labels});
  final List<double> values;

  /// A word under each bar (the days of a week), the picked one bold.
  final List<String>? labels;
  final Color color;
  final int? picked;
  final double height;

  @override
  Widget build(BuildContext context) {
    final top = values.fold<double>(0, math.max);
    final t = TkTheme.tokens(context);
    final bars = ExcludeSemantics(
      child: SizedBox(
        height: height,
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            for (var i = 0; i < values.length; i++) ...[
              if (i > 0) const SizedBox(width: 4),
              Expanded(
                child: Container(
                  height: top <= 0 ? 3 : math.max(3, height * values[i] / top),
                  decoration: BoxDecoration(
                    color: i == picked ? color : color.withValues(alpha: 0.35),
                    borderRadius: const BorderRadius.vertical(top: Radius.circular(3), bottom: Radius.circular(1)),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
    final l = labels;
    if (l == null) return bars;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        bars,
        const SizedBox(height: 4),
        ExcludeSemantics(
          child: Row(
            children: [
              for (var i = 0; i < l.length; i++) ...[
                if (i > 0) const SizedBox(width: 4),
                Expanded(
                  child: Text(
                    l[i],
                    textAlign: TextAlign.center,
                    maxLines: 1,
                    overflow: TextOverflow.clip,
                    style: tkText(size: 10.5, weight: 600, color: i == picked ? t.text : t.muted),
                  ),
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }
}

/// A soft band in an accent's colour inside a top card: what to see to
/// next (payments to match, the order that has waited longest, the next
/// bill), a leading tile, two lines, and its button.
class TkCallout extends StatelessWidget {
  const TkCallout({super.key, required this.leading, required this.title, this.sub, required this.color, this.button, this.semantics, this.onPressed, this.subLines = 2, this.foot, this.under = false});

  /// The open look: [button] under the words, not beside them (a note whose
  /// words want the whole line).
  final bool under;

  /// A line under the words, inside the note, lined up with them (a
  /// payment's account taken, with Change).
  final Widget? foot;

  /// How many lines [sub] may take (a reason that must be read whole).
  final int subLines;
  final Widget leading;
  final String title;
  final String? sub;
  final Color color;
  final String? button;
  final String? semantics;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final large = _large(context);
    // The open look: on the page itself, no box; what went wrong in red.
    final open = TkOpen.on(context);
    // Calm: a note's action in green words; the page keeps its one filled button.
    final press = button != null && onPressed != null ? TkTextButton(label: button!, semantics: semantics, onTap: onPressed) : null;
    final beneath = open && under;
    final words = Row(
      crossAxisAlignment: open ? CrossAxisAlignment.start : CrossAxisAlignment.center,
      children: [
        leading,
        SizedBox(width: open ? 16 : 10),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // None: only its quiet words (how it is approved).
              if (title.isNotEmpty) Text(title, maxLines: large || open ? 4 : 2, overflow: TextOverflow.ellipsis, style: open ? tkText(size: 16, weight: 550, lineHeight: 1.35, color: _isRed(context, color) ? TkLook.of(context).redInk : t.text) : tkText(size: 14, weight: 600, lineHeight: 1.3, color: t.text)),
              if (sub != null && sub!.isNotEmpty)
                Text(sub!, maxLines: large ? subLines * 3 : subLines + (open ? 1 : 0), overflow: TextOverflow.ellipsis, style: tkText(size: open ? 14 : 12.5, lineHeight: open ? 1.42 : 1.3, color: t.muted)),
            ],
          ),
        ),
        if (press != null && !large && !beneath) ...[const SizedBox(width: 8), press],
      ],
    );
    return Container(
      padding: open ? const EdgeInsets.symmetric(horizontal: 4, vertical: 2) : const EdgeInsets.fromLTRB(10, 8, 8, 8),
      // Calm: a quiet grey note; only a red one (a leak, a failure) keeps
      // its colour.
      decoration: open ? null : BoxDecoration(
        color: _isRed(context, color) ? color.withValues(alpha: 0.1) : TkLook.of(context).soft,
        borderRadius: BorderRadius.circular(14),
      ),
      // With large text, the button under the words.
      child: press != null && (large || beneath) || foot != null
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                words,
                if (foot != null) Padding(padding: const EdgeInsets.only(left: 44), child: foot),
                if (press != null && beneath)
                  Padding(padding: const EdgeInsets.only(left: 44, top: 9), child: Align(alignment: Alignment.centerLeft, child: TkInWords(label: button!, semantics: semantics, size: 15, flush: true, onTap: onPressed)))
                else if (press != null && large) ...[const SizedBox(height: 8), press],
              ],
            )
          : words,
    );
  }
}

bool _isRed(BuildContext context, Color c) {
  final look = TkLook.of(context);
  final t = TkTheme.tokens(context);
  return c == look.red || c == look.redInk || c == t.danger;
}

/// A row's or a callout's icon. Calm (docs/spec/mobile-app-look.md): a
/// grey line icon with no square; [color] is kept only for red (a leak, a
/// failure), which stays red.
class TkSquare extends StatelessWidget {
  const TkSquare(this.icon, {super.key, required this.color, this.size = 34});
  final String icon;
  final Color color;
  final double size;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    // The open look: as a row's icon, amber too for what wants a look.
    child: TkOpen.on(context) ? SizedBox(width: 28, height: 24, child: Center(child: TkIcon(icon, size: 24, stroke: 1.8, duo: true, color: _isRed(context, color) ? TkLook.of(context).redInk : (color == TkLook.of(context).orange ? TkLook.of(context).orangeInk : TkLook.of(context).icon)))) : SizedBox(
      width: size,
      height: size,
      child: Center(
        child: TkIcon(icon, size: math.min(24, size * 0.68), stroke: 1.8, color: _isRed(context, color) ? TkLook.of(context).redInk : TkLook.of(context).icon),
      ),
    ),
  );
}

/// A bar of how much of a whole is done (an invoice paid), in an accent.
class TkProgress extends StatelessWidget {
  const TkProgress(this.value, {super.key, required this.color, required this.semanticsLabel});
  final double value;
  final Color color;
  final String semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      label: semanticsLabel,
      excludeSemantics: true,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(4),
        child: SizedBox(
          height: 8,
          child: Stack(
            children: [
              Container(color: t.tkSoft),
              TweenAnimationBuilder<double>(
                tween: Tween(begin: _still(context) ? value : 0, end: value.clamp(0.0, 1.0)),
                duration: _still(context) ? Duration.zero : const Duration(milliseconds: 700),
                curve: Curves.easeOutCubic,
                builder: (context, w, _) => FractionallySizedBox(
                  widthFactor: w,
                  heightFactor: 1,
                  child: DecoratedBox(decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(4))),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The steps something goes through, side by side on a line: each a dot
/// (filled once done), its word, and when.
class TkSteps extends StatelessWidget {
  const TkSteps({super.key, required this.steps});
  final List<({String label, String when, bool done})> steps;

  /// Whether every word fits its part of the bar whole ("Delivered" on a
  /// narrow phone with larger text does not).
  bool _wordsFit(BuildContext context) {
    final part = (MediaQuery.sizeOf(context).width - 40 - 5 * (steps.length - 1)) / steps.length;
    final p = TextPainter(textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context));
    final fits = steps.every((s) {
      p
        ..text = TextSpan(text: s.label, style: tkText(size: 13, weight: 700))
        ..layout();
      return p.minIntrinsicWidth <= part;
    });
    p.dispose();
    return fits;
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    Widget dot(bool done) => Container(
      width: 14,
      height: 14,
      decoration: BoxDecoration(shape: BoxShape.circle, color: done ? look.lime : look.card, border: done ? null : Border.all(color: t.muted, width: 2)),
    );
    final label = steps.map((s) => '${s.label}${s.done ? (s.when.isEmpty ? ', done' : ', ${s.when}') : ', not yet'}').join('; ');
    // The open look: a bar in as many parts, filled as far as it has gone,
    // each part's word under it, the one it is at bold.
    if (TkOpen.on(context) && !_large(context) && _wordsFit(context)) {
      final at = steps.lastIndexWhere((s) => s.done);
      return Semantics(
        container: true,
        label: label,
        excludeSemantics: true,
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final (i, s) in steps.indexed) ...[
              if (i > 0) const SizedBox(width: 5),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Container(height: 7, decoration: BoxDecoration(color: s.done ? look.on : look.line, borderRadius: BorderRadius.circular(4))),
                    const SizedBox(height: 9),
                    Text(s.label, maxLines: 2, style: tkText(size: 13, weight: i == at ? 700 : (s.done ? 550 : 400), lineHeight: 1.35, color: s.done ? t.text : t.muted)),
                    if (s.when.isNotEmpty) Text(s.when, maxLines: 2, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                  ],
                ),
              ),
            ],
          ],
        ),
      );
    }
    // With large text, the steps down the card: across, their words break.
    if (_large(context) || TkOpen.on(context)) {
      return Semantics(
        container: true,
        label: label,
        excludeSemantics: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final s in steps)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 3),
                child: Row(
                  children: [
                    dot(s.done),
                    const SizedBox(width: 10),
                    Expanded(child: Text(s.label, style: tkText(size: 11.5, weight: 600, lineHeight: 1.25, color: t.text))),
                    if (s.when.isNotEmpty) Text(s.when, style: tkText(size: 10.5, lineHeight: 1.25, color: t.muted)),
                  ],
                ),
              ),
          ],
        ),
      );
    }
    return Semantics(
      container: true,
      label: label,
      excludeSemantics: true,
      child: Stack(
        children: [
          Positioned(
            left: 0,
            right: 0,
            top: 6,
            child: FractionallySizedBox(widthFactor: 1 - 1 / steps.length, child: Container(height: 2, color: look.line)),
          ),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final s in steps)
                Expanded(
                  child: Column(
                    children: [
                      Container(
                        width: 14,
                        height: 14,
                        decoration: BoxDecoration(
                          shape: BoxShape.circle,
                          color: s.done ? look.lime : look.card,
                          border: s.done ? null : Border.all(color: t.muted, width: 2),
                        ),
                      ),
                      const SizedBox(height: 4),
                      Text(s.label, textAlign: TextAlign.center, maxLines: 2, style: tkText(size: 11.5, weight: 600, lineHeight: 1.2, color: t.text)),
                      if (s.when.isNotEmpty) Text(s.when, textAlign: TextAlign.center, maxLines: 2, style: tkText(size: 10.5, lineHeight: 1.2, color: t.muted)),
                    ],
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

/// A button of a person's card (Call, WhatsApp, Map): its icon over its
/// word, on the ground's colour.
typedef TkCardAction = ({String icon, String label, String? semantics, VoidCallback onTap});

/// A person or a business on one card: their letters on their face, their
/// name and a line under it, what is at its end, and the buttons to reach
/// them across its foot.
class TkPersonCard extends StatelessWidget {
  const TkPersonCard({super.key, required this.name, this.sub = '', this.actions = const [], this.trailing, this.children = const []});
  final String name;
  final String sub;
  final List<TkCardAction> actions;
  final Widget? trailing;

  /// More under the head (lines of detail, a button).
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final ink = look.on;
    return Container(
      padding: const EdgeInsets.fromLTRB(4, 8, 4, 8),
      decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(20)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              TkFace(_letters(name), size: 40, colors: tkFaceFor(name)),
              const SizedBox(width: 12),
              Expanded(
                child: MergeSemantics(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(name, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 16, weight: 600, lineHeight: 1.3, color: t.text)),
                      if (sub.isNotEmpty) Text(sub, maxLines: 3, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
                    ],
                  ),
                ),
              ),
              if (trailing != null) ...[const SizedBox(width: 8), trailing!],
            ],
          ),
          if (actions.isNotEmpty) ...[
            const SizedBox(height: 12),
            Row(
              children: [
                for (var i = 0; i < actions.length; i++) ...[
                  if (i > 0) const SizedBox(width: 8),
                  Expanded(
                    child: TapArea(
                      child: Semantics(
                        button: true,
                        label: actions[i].semantics ?? actions[i].label,
                        excludeSemantics: true,
                        onTap: actions[i].onTap,
                        child: TkPress(
                          onTap: actions[i].onTap,
                          child: Container(
                            padding: const EdgeInsets.fromLTRB(4, 10, 4, 8),
                            decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(14)),
                            child: Column(
                              children: [
                                TkIcon(actions[i].icon, size: 20, stroke: 2, color: ink),
                                const SizedBox(height: 4),
                                Text(actions[i].label, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 12, weight: 600, color: ink)),
                              ],
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ],
          ...children,
        ],
      ),
    );
  }
}

String _letters(String name) {
  final words = name.split(RegExp(r'[\s·]+')).where((w) => w.isNotEmpty && RegExp(r'[A-Za-z0-9]').hasMatch(w[0])).toList();
  if (words.isEmpty) return '?';
  if (words.length == 1) return words.first.substring(0, math.min(2, words.first.length)).toUpperCase();
  return (words[0][0] + words[1][0]).toUpperCase();
}

/// One line of what was ordered: the item (and a line under it), its amount.
typedef TkBillLine = ({String name, String sub, Widget? under, String amount});

/// What was ordered on a card: each line with its amount, a hairline, the
/// total large.
class TkBill extends StatelessWidget {
  const TkBill({super.key, required this.lines, this.totalLabel = 'Total', required this.total});
  final List<TkBillLine> lines;
  final String totalLabel;
  final String total;

  /// The open look: on the page itself, its lines and money as an order's.
  Widget _open(BuildContext context) {
    final t = TkTheme.tokens(context);
    final style = tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text);
    final money = tkOpenAmount(color: t.text);
    // Beside a long amount a name would break: every amount goes under its
    // name then, so they read alike.
    final room = MediaQuery.sizeOf(context).width - 40 - 12;
    final below = lines.any((l) => !tkAmountFits(context, l.amount, money) || tkWordsWide(context, l.name, style, word: true) + tkWordsWide(context, l.amount, money) > room);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final l in lines)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 9),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      MergeSemantics(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            // How many, quiet after the name.
                            if (RegExp(r'^(.+)( × [\d.,]+)$').firstMatch(l.name) case final m?)
                              Text.rich(TextSpan(text: m[1], children: [TextSpan(text: m[2], style: TextStyle(color: t.muted, fontWeight: FontWeight.w400))]), style: style)
                            else
                              Text(l.name, style: style),
                            if (l.sub.isNotEmpty) Text(l.sub, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                          ],
                        ),
                      ),
                      ?l.under,
                      if (below) FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(l.amount, maxLines: 1, softWrap: false, style: money)),
                    ],
                  ),
                ),
                if (!below) ...[const SizedBox(width: 12), Text(l.amount, style: money)],
              ],
            ),
          ),
        const SizedBox(height: 7),
        const TkOpenLine(),
        const SizedBox(height: 13),
        MergeSemantics(
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Row(
              children: [
                Text(totalLabel, style: tkText(size: 16, color: t.muted)),
                const SizedBox(width: 12),
                Expanded(
                  child: Align(
                    alignment: Alignment.centerRight,
                    child: FittedBox(fit: BoxFit.scaleDown, child: Text(total, maxLines: 1, style: tkOpenAmount(size: 26, weight: 700, color: t.text))),
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    if (TkOpen.on(context)) return _open(context);
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(4, 6, 4, 12),
      decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(20)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final l in lines)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 7),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        MergeSemantics(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(l.name, style: tkText(size: 15, weight: 500, lineHeight: 1.35, color: t.text)),
                              if (l.sub.isNotEmpty) Text(l.sub, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
                            ],
                          ),
                        ),
                        ?l.under,
                      ],
                    ),
                  ),
                  const SizedBox(width: 12),
                  Text(l.amount, style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: t.text).copyWith(fontFeatures: tkTabular)),
                ],
              ),
            ),
          Container(height: 1, margin: const EdgeInsets.symmetric(vertical: 6), color: look.line),
          MergeSemantics(
            child: Row(
              children: [
                Expanded(child: Text(totalLabel, style: tkText(size: 15, weight: 700, color: t.text))),
                Text(total, style: tkDisplay(size: 19, letterSpacing: -0.4, color: t.text).copyWith(fontFeatures: tkTabular)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// A small tile inside a top card: an icon, a figure, a line under it.
class TkMiniTile extends StatelessWidget {
  const TkMiniTile({super.key, required this.icon, required this.value, required this.sub});
  final String icon;
  final String value;
  final String sub;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return MergeSemantics(
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 10, 12, 10),
        decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(14)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ExcludeSemantics(child: TkIcon(icon, size: 18, stroke: 2, color: t.muted)),
            const SizedBox(height: 4),
            Text(value, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 15, weight: 650, lineHeight: 1.3, color: t.text)),
            Text(sub, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 12, lineHeight: 1.3, color: t.muted)),
          ],
        ),
      ),
    );
  }
}

/// The buttons of a top card, side by side, sharing its width.
class TkButtonRow extends StatelessWidget {
  const TkButtonRow(this.buttons, {super.key, this.gap = 8});

  /// Between them (22 between two fields of the open look, each on a line).
  final double gap;
  final List<Widget> buttons;

  @override
  Widget build(BuildContext context) => _large(context)
      // With large text, one under another: side by side, the words break.
      ? Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (var i = 0; i < buttons.length; i++) ...[if (i > 0) SizedBox(height: gap), buttons[i]],
          ],
        )
      : Row(
          children: [
            for (var i = 0; i < buttons.length; i++) ...[if (i > 0) SizedBox(width: gap), Expanded(child: buttons[i])],
          ],
        );
}

/// The phone asks for text half as large again or more.
bool _large(BuildContext context) => MediaQuery.textScalerOf(context).scale(10) > 15;

/// One face in a [TkFaceRow]: who, the colour of their dot, and a word
/// under their name (a time, "late", "off").
typedef TkFaceItem = ({String name, Color dot, String under});

/// Faces in a row (who is in, who is free): each with a dot of its state,
/// the first name and a word; past [most], a count of the rest.
class TkFaceRow extends StatelessWidget {
  const TkFaceRow({super.key, required this.faces, this.most = 5});
  final List<TkFaceItem> faces;
  final int most;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final shown = faces.length > most ? faces.sublist(0, most - 1) : faces;
    final rest = faces.length - shown.length;
    Widget cell(Widget face, String name, String under) => Expanded(
      child: Column(
        children: [
          face,
          const SizedBox(height: 4),
          Text(name, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 12, weight: 600, lineHeight: 1.25, color: t.text)),
          Text(under, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 11, lineHeight: 1.25, color: t.muted)),
        ],
      ),
    );
    return Semantics(
      container: true,
      label: [for (final f in faces) '${f.name}, ${f.under}'].join('; '),
      excludeSemantics: true,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final f in shown)
            cell(
              SizedBox(
                width: 44,
                height: 44,
                child: Stack(
                  clipBehavior: Clip.none,
                  children: [
                    TkFace(_letters(f.name), size: 44, colors: tkFaceFor(f.name)),
                    Positioned(
                      right: -1,
                      bottom: -1,
                      child: Container(
                        width: 14,
                        height: 14,
                        decoration: BoxDecoration(color: f.dot, shape: BoxShape.circle, border: Border.all(color: look.card, width: 2.5)),
                      ),
                    ),
                  ],
                ),
              ),
              f.name.split(' ').first,
              f.under,
            ),
          if (rest > 0)
            cell(
              Container(
                width: 44,
                height: 44,
                alignment: Alignment.center,
                decoration: BoxDecoration(color: look.soft, shape: BoxShape.circle),
                child: Text('+$rest', style: tkText(size: 13, weight: 700, color: t.text)),
              ),
              'more',
              '',
            ),
          for (var i = shown.length + (rest > 0 ? 1 : 0); i < most; i++) const Expanded(child: SizedBox()),
        ],
      ),
    );
  }
}

/// A week's days as marks: each its letter, and a word in an accent's
/// colour on the days that say something (late, missed).
class TkDayMarks extends StatelessWidget {
  const TkDayMarks({super.key, required this.days});
  final List<({String letter, String word, Color? color})> days;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Semantics(
      container: true,
      label: days.where((d) => d.word.isNotEmpty).map((d) => '${d.letter}: ${d.word}').join('; '),
      excludeSemantics: true,
      child: Row(
        children: [
          for (var i = 0; i < days.length; i++) ...[
            if (i > 0) const SizedBox(width: 6),
            Expanded(
              child: Container(
                padding: const EdgeInsets.fromLTRB(2, 8, 2, 6),
                decoration: BoxDecoration(
                  color: days[i].color == null ? look.soft : days[i].color!.withValues(alpha: 0.16),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Column(
                  children: [
                    Text(days[i].letter, textScaler: TextScaler.noScaling, style: tkText(size: 13, weight: 600, lineHeight: 1.2, color: t.text)),
                    Text(days[i].word, maxLines: 1, overflow: TextOverflow.clip, textScaler: TextScaler.noScaling, style: tkText(size: 10.5, weight: 600, lineHeight: 1.3, color: days[i].color == null ? t.muted : t.text)),
                  ],
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// A small tile of a figure: its label, the figure (red when [ink] is
/// red), a short line under it; [TkStatTiles] lays them out.
typedef TkStat = ({String label, Color ink, String value, String line});

/// Figures on soft tiles, two or three across (premium,
/// docs/spec/mobile-app-look.md, "Premium"): the label small and grey, the
/// figure large, its line under it. A group of a page's figures reads at a
/// glance this way, where rows of them read as a list. The figure is never
/// cut: too wide for its tile, it shrinks. At the largest text, one
/// across.
class TkStatTiles extends StatelessWidget {
  const TkStatTiles(this.stats, {super.key, this.across, this.onTaps, this.semantics, this.warn = const {}});

  /// The tiles, by their place, whose figure is amber: owed, not failed (a
  /// sales list's Still owed while anything is).
  final Set<int> warn;
  final List<TkStat> stats;

  /// What each tile opens, by its place (null for none).
  final List<VoidCallback?>? onTaps;

  /// What a screen reader hears for each tile, by its place, in place of
  /// its words.
  final List<String?>? semantics;

  /// How many across; two, or three for three figures, unless given.
  final int? across;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final n = _large(context) ? 1 : (across ?? (stats.length == 3 ? 3 : 2));
    final narrow = n >= 3;
    final open = TkOpen.on(context);
    Widget tile(TkStat s) {
      final i = stats.indexOf(s);
      final tap = onTaps != null && i < onTaps!.length ? onTaps![i] : null;
      final said = semantics != null && i < semantics!.length ? semantics![i] : null;
      final box = Semantics(
      container: true,
      button: tap != null,
      label: said ?? [s.label, s.value, if (s.line.isNotEmpty) s.line].join(', '),
      onTap: tap,
      excludeSemantics: true,
      child: Container(
        padding: open ? EdgeInsets.zero : EdgeInsets.fromLTRB(narrow ? 12 : 14, 13, narrow ? 10 : 14, 13),
        decoration: open ? null : BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(16)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(s.label, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: open ? 14 : 13, weight: open ? 400 : 500, color: t.muted)),
            SizedBox(height: open ? 2 : 6),
            FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text(
                s.value,
                maxLines: 1,
                softWrap: false,
                style: () {
                  final ink = _isRed(context, s.ink) ? look.redInk : (warn.contains(i) ? look.orangeInk : t.text);
                  return tkText(size: open ? 26 : (narrow ? 18 : 20), weight: 700, lineHeight: open ? 1.3 : 1.15, color: ink).copyWith(fontFeatures: tkTabular);
                }(),
              ),
            ),
            if (s.line.isNotEmpty) ...[
              const SizedBox(height: 3),
              Text(s.line, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: open ? 14 : 13, lineHeight: open ? 1.4 : 1.55, color: t.muted)),
            ],
          ],
        ),
      ),
    );
      return tap == null ? box : TapArea(child: TkPress(onTap: tap, scale: 0.97, child: box));
    }
    // The open look: on the page, a thin cross between them, no tiles.
    if (open) return TkFigureCross(across: _large(context) ? 1 : 2, cells: [for (final s in stats) tile(s)]);
    final rows = <List<TkStat>>[for (var i = 0; i < stats.length; i += n) stats.sublist(i, math.min(i + n, stats.length))];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var r = 0; r < rows.length; r++) ...[
          if (r > 0) const SizedBox(height: 10),
          IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < n; i++) ...[
                  if (i > 0) const SizedBox(width: 10),
                  Expanded(child: i < rows[r].length ? tile(rows[r][i]) : const SizedBox()),
                ],
              ],
            ),
          ),
        ],
      ],
    );
  }
}

/// One of a sheet's actions as a tile (as drawn): its icon over a short
/// word; [semantics] says it in full.
typedef TkAction = ({String icon, String label, String? semantics, VoidCallback? onTap});

/// A sheet's actions as tiles side by side, sharing its width (Record a
/// payment, Cancel it, Open it): the long buttons, as icons.
class TkActionTiles extends StatelessWidget {
  const TkActionTiles(this.actions, {super.key});
  final List<TkAction> actions;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final ink = TkTheme.of(context).mode == TkMode.dark ? t.text : t.brand;
    Widget tile(TkAction a) => TapArea(
      child: Semantics(
        button: true,
        enabled: a.onTap != null,
        label: a.semantics ?? a.label,
        onTap: a.onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: a.onTap,
          child: Opacity(
            opacity: a.onTap == null ? 0.5 : 1,
            child: Container(
              constraints: const BoxConstraints(minHeight: 64),
              padding: const EdgeInsets.fromLTRB(8, 10, 8, 10),
              decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(16)),
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  // As drawn: pine words and icon (lime's ink in the dark).
                  TkIcon(a.icon, size: 20, stroke: 2, color: ink),
                  const SizedBox(height: 6),
                  Text(a.label, textAlign: TextAlign.center, maxLines: 2, style: tkText(size: 12.5, weight: 600, lineHeight: 1.25, color: ink)),
                ],
              ),
            ),
          ),
        ),
      ),
    );
    if (_large(context)) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [for (var i = 0; i < actions.length; i++) ...[if (i > 0) const SizedBox(height: 8), tile(actions[i])]],
      );
    }
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [for (var i = 0; i < actions.length; i++) ...[if (i > 0) const SizedBox(width: 8), Expanded(child: tile(actions[i]))]],
      ),
    );
  }
}
