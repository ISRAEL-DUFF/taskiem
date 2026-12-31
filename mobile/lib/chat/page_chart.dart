// A page's chart (pages G4, docs/pages.md; web/src/pages/PageG4.tsx):
// bars or a line drawn natively from what the server worked out. Every
// figure is the server's: the points, each one's place on the scale
// (share, 0 at its foot, 1 at its top), where nought is, the scale's marks,
// the table's heads and the chart's words. Nothing is added up here.
//
// As the money screen's bars (money_page.dart, MoneyBars): pressing a bar
// (or a point) says its figures on the line above the chart, read out as
// it changes; the chart itself is named by its words; See the figures
// lists every one. Its colour is the theme's chart colour (the web's
// --chart-in), checked against the card in both themes.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, tkOnLine;
import '../kit/open_pages.dart' show tkBarRest;
import '../kit/sheet.dart' show TkLines;
import '../theme/look.dart';
import '../theme/theme.dart';

/// Where the plot starts, after the scale's marks.
const _leastLeft = 48.0;

/// The room left of the bars, as wide as the widest mark ("₦12.5m"): a
/// mark cut short reads as another amount.
double _roomFor(List<PageBlockTicksItem> ticks) {
  var widest = 0.0;
  for (final k in ticks) {
    final tp = TextPainter(text: TextSpan(text: k.shown, style: tkText(size: 13)), textDirection: TextDirection.ltr, maxLines: 1)..layout();
    widest = math.max(widest, tp.width);
    tp.dispose();
  }
  return math.max(_leastLeft, widest.ceilToDouble() + 12);
}
const _plot = 190.0;

/// A chart part, on the page itself: the picked figure large over it.
class PageChart extends StatefulWidget {
  const PageChart({super.key, required this.b});
  final PageBlock b;

  @override
  State<PageChart> createState() => _PageChartState();
}

class _PageChartState extends State<PageChart> {
  late int _picked = math.max(0, (widget.b.points?.length ?? 0) - 1);
  bool _figures = false;

  @override
  void didUpdateWidget(PageChart old) {
    super.didUpdateWidget(old);
    final n = widget.b.points?.length ?? 0;
    if (_picked >= n) _picked = math.max(0, n - 1);
  }

  /// Which of them the picked one is, by its place on the server's scale.
  String _which(List<PageChartPoint> points) {
    if (points.length < 2) return '';
    final i = _picked.clamp(0, points.length - 1);
    final top = points.map((p) => p.share).reduce(math.max);
    if (points[i].share == top && points.where((p) => p.share == top).length == 1) return 'The highest';
    return i == points.length - 1 ? 'The latest' : '';
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = widget.b;
    final points = b.points ?? const <PageChartPoint>[];
    final body = <Widget>[];
    if (b.error != null || b.working != null) {
      body.add(TkQuiet(b.error ?? b.working!));
    } else if (points.isEmpty) {
      body.add(TkQuiet(b.empty ?? 'Nothing to show yet'));
    } else {
      final at = points[_picked.clamp(0, points.length - 1)];
      final left = _roomFor(b.ticks ?? const <PageBlockTicksItem>[]);
      body.addAll([
        MergeSemantics(
          child: Semantics(
            liveRegion: true,
            child: tkOnLine(
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(at.long, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                  const SizedBox(height: 2),
                  FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(at.shown, maxLines: 1, style: tkOpenFigure(size: 34, color: t.text))),
                  if (_which(points).isNotEmpty) Text(_which(points), style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                ],
              ),
            ),
          ),
        ),
        const SizedBox(height: 22),
        Semantics(
          label: '${b.title == null ? '' : '${b.title}. '}${b.summary ?? ''}',
          container: true,
          explicitChildNodes: true,
          child: SizedBox(
            height: _plot,
            child: Stack(
              children: [
                Positioned.fill(
                  child: ExcludeSemantics(
                    child: CustomPaint(
                      painter: _ChartPainter(
                        kind: b.kind ?? 'bars',
                        points: points,
                        ticks: b.ticks ?? const <PageBlockTicksItem>[],
                        left: left,
                        zero: b.zero ?? 0,
                        picked: _picked,
                        mark: t.primary,
                        rest: tkBarRest(context),
                        grid: TkLook.of(context).line,
                        card: TkLook.of(context).ground,
                        muted: t.muted,
                      ),
                    ),
                  ),
                ),
                // Each bar pressed, where each is wide enough for a finger
                // (48 px); narrower ones are in See the figures.
                Positioned.fill(
                  left: left,
                  child: LayoutBuilder(
                    builder: (context, c) => c.maxWidth / points.length < 48
                        ? const SizedBox.shrink()
                        : Row(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              for (var i = 0; i < points.length; i++)
                                Expanded(
                                  child: Semantics(
                                    button: true,
                                    selected: i == _picked,
                                    label: '${points[i].long}: ${points[i].shown}',
                                    excludeSemantics: true,
                                    onTap: () => setState(() => _picked = i),
                                    child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: () => setState(() => _picked = i)),
                                  ),
                                ),
                            ],
                          ),
                  ),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 8),
        ExcludeSemantics(
          child: Padding(
            padding: EdgeInsets.only(left: left),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (var i = 0; i < points.length; i++)
                  Expanded(
                    child: Text(
                      points[i].tick ? points[i].label : '',
                      textAlign: TextAlign.center,
                      maxLines: 2,
                      overflow: TextOverflow.clip,
                      style: tkText(size: 13, weight: i == _picked ? 700 : 400, lineHeight: 1.35, color: i == _picked ? t.text : t.muted),
                    ),
                  ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 14),
        if ((b.summary ?? '').isNotEmpty) TkQuiet(b.summary!),
        if (b.over != null) TkQuiet(b.over!),
        TkWordsLine(
          Semantics(
            expanded: _figures,
            child: TkInWords(label: _figures ? 'Hide the figures' : 'See the figures', size: 15.5, onTap: () => setState(() => _figures = !_figures)),
          ),
        ),
        if (_figures) TkLines([for (final p in points) (p.long, p.shown)]),
      ]);
    }
    return TkSection(
      title: b.title,
      lead: Padding(
        padding: const EdgeInsets.only(top: 6),
        child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: body),
      ),
    );
  }
}

/// Draws the scale's marks and lines, and the bars or the line, at the
/// places the server gave.
class _ChartPainter extends CustomPainter {
  _ChartPainter({
    required this.kind,
    required this.points,
    required this.ticks,
    required this.left,
    required this.zero,
    required this.picked,
    required this.mark,
    required this.rest,
    required this.grid,
    required this.card,
    required this.muted,
  });
  final String kind;
  final List<PageChartPoint> points;
  final List<PageBlockTicksItem> ticks;
  final double left;
  final double zero;
  final int picked;
  final Color mark, rest, grid, card, muted;

  @override
  void paint(Canvas canvas, Size size) {
    const top = 6.0;
    final h = size.height - top - 2;
    final w = size.width - left;
    double y(double share) => top + h - share * h;
    final line = Paint()
      ..color = grid
      ..strokeWidth = 1;
    for (final tk in ticks) {
      final yy = y(tk.share);
      canvas.drawLine(Offset(left, yy), Offset(size.width, yy), line);
      final tp = TextPainter(
        text: TextSpan(text: tk.shown, style: tkText(size: 13, color: muted)),
        textDirection: TextDirection.ltr,
        maxLines: 1,
      )..layout();
      tp.paint(canvas, Offset(4, yy - tp.height / 2));
    }
    canvas.drawLine(Offset(left, y(zero)), Offset(size.width, y(zero)), line);
    if (points.isEmpty) return;
    final band = w / points.length;
    // The one pressed is dark (lime at night), the others pale.
    final fill = Paint()..color = mark;
    final pale = Paint()..color = rest;
    if (kind == 'line') {
      final path = Path();
      for (var i = 0; i < points.length; i++) {
        final o = Offset(left + band * i + band / 2, y(points[i].share));
        if (i == 0) {
          path.moveTo(o.dx, o.dy);
        } else {
          path.lineTo(o.dx, o.dy);
        }
      }
      canvas.drawPath(
        path,
        Paint()
          ..color = mark
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2
          ..strokeJoin = StrokeJoin.round
          ..strokeCap = StrokeCap.round,
      );
      for (var i = 0; i < points.length; i++) {
        final o = Offset(left + band * i + band / 2, y(points[i].share));
        canvas.drawCircle(o, i == picked ? 7 : 6, Paint()..color = card);
        canvas.drawCircle(o, i == picked ? 5 : 4, fill);
      }
      return;
    }
    final barW = math.max(4.0, math.min(34.0, band * 0.52));
    for (var i = 0; i < points.length; i++) {
      final cx = left + band * i + band / 2;
      final a = y(points[i].share), b = y(zero);
      final topY = math.min(a, b), height = (a - b).abs();
      // Nothing that week: a sliver, so its place can be seen.
      if (height <= 0) {
        canvas.drawRRect(RRect.fromRectAndRadius(Rect.fromLTWH(cx - barW / 2, b - 2, barW, 2), const Radius.circular(1)), i == picked ? fill : pale);
        continue;
      }
      final r = Radius.circular(math.min(8, math.min(barW / 2, height)));
      final up = points[i].share >= zero;
      canvas.drawRRect(
        RRect.fromRectAndCorners(Rect.fromLTWH(cx - barW / 2, topY, barW, height), topLeft: up ? r : Radius.zero, topRight: up ? r : Radius.zero, bottomLeft: up ? Radius.zero : r, bottomRight: up ? Radius.zero : r),
        i == picked ? fill : pale,
      );
    }
  }

  @override
  bool shouldRepaint(_ChartPainter old) =>
      old.picked != picked || old.points != points || old.kind != kind || old.mark != mark || old.card != card || old.ticks != ticks || old.zero != zero || old.left != left;
}
