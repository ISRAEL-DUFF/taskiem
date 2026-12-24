// Parts the open look's product, stock and booking pages share (docs/spec/
// mobile-app-look.md, "The open look", "Products, stock, bookings and
// suppliers"): the thing a sheet is about, a place for a photo, an amount
// done of an amount.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'open.dart';
import 'tap_area.dart' show TapArea;
import 'kit.dart' show TkPress;

/// What a sheet is about, at its top: its picture, its name, what it is, and
/// at the end the figure as it stands ("Now", ₦2,000); with large text the
/// figure goes under the words.
class TkThingHead extends StatelessWidget {
  const TkThingHead({super.key, this.art, required this.title, this.lines = const [], this.label = '', this.figure = '', this.semanticsLabel});
  final Widget? art;
  final String title;

  /// Quiet lines under the name, each whole.
  final List<String> lines;
  final String label;
  final String figure;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final under = MediaQuery.textScalerOf(context).scale(10) > 13 || figure.length > 12;
    final now = figure.isEmpty
        ? null
        : Column(
            crossAxisAlignment: under ? CrossAxisAlignment.start : CrossAxisAlignment.end,
            children: [
              if (label.isNotEmpty) Text(label, style: small),
              FittedBox(fit: BoxFit.scaleDown, child: Text(figure, maxLines: 1, style: tkOpenAmount(size: 23, weight: 700, color: t.text))),
            ],
          );
    return Semantics(
      container: true,
      label: semanticsLabel,
      excludeSemantics: semanticsLabel != null,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 2, 4, 6),
        child: Row(
          children: [
            if (art != null) ...[ExcludeSemantics(child: art!), const SizedBox(width: 16)],
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(title, style: tkText(size: 18, weight: 550, lineHeight: 1.3, color: t.text)),
                  for (final l in lines) Text(l, style: small),
                  if (under && now != null) Padding(padding: const EdgeInsets.only(top: 4), child: now),
                ],
              ),
            ),
            if (!under && now != null) ...[const SizedBox(width: 12), now],
          ],
        ),
      ),
    );
  }
}

/// Where a photo goes, before there is one: a dashed square ([child] in it);
/// pressed, it adds one.
class TkDashedSquare extends StatelessWidget {
  const TkDashedSquare({super.key, required this.side, required this.child, this.onTap, this.semantics});
  final double side;
  final Widget child;
  final VoidCallback? onTap;
  final String? semantics;

  @override
  Widget build(BuildContext context) {
    final box = CustomPaint(
      painter: _DashedEdge(tkOpenEdge(context), side * 0.26),
      child: SizedBox(width: side, height: side, child: Center(child: child)),
    );
    if (onTap == null) return ExcludeSemantics(child: box);
    return TapArea(
      child: Semantics(button: true, label: semantics, excludeSemantics: true, onTap: onTap, child: TkPress(onTap: onTap, child: box)),
    );
  }
}

class _DashedEdge extends CustomPainter {
  const _DashedEdge(this.color, this.radius);
  final Color color;
  final double radius;

  @override
  void paint(Canvas canvas, Size size) {
    final path = Path()..addRRect(RRect.fromRectAndRadius((Offset.zero & size).deflate(0.9), Radius.circular(radius)));
    final pen = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.8;
    for (final m in path.computeMetrics()) {
      for (var d = 0.0; d < m.length; d += 10) {
        canvas.drawPath(m.extractPath(d, d + 6), pen);
      }
    }
  }

  @override
  bool shouldRepaint(_DashedEdge old) => old.color != color || old.radius != radius;
}

/// How much is done of how much: the figure large, the words after it quiet
/// ("143 sold of 200"), and a bar as far as it went; no bar without [share].
class TkDoneOf extends StatelessWidget {
  const TkDoneOf({super.key, required this.figure, required this.words, this.late = '', this.share});
  final String figure;
  final String words;

  /// After [words], in amber.
  final String late;
  final double? share;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 4),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text.rich(
            TextSpan(
              text: figure,
              style: tkOpenAmount(size: 30, weight: 700, color: t.text),
              children: [
                TextSpan(text: ' $words', style: tkText(size: 17, weight: 500, letterSpacing: 0, color: t.muted)),
                if (late.isNotEmpty) TextSpan(text: ' · $late', style: tkText(size: 17, weight: 600, letterSpacing: 0, color: look.orangeInk)),
              ],
            ),
          ),
          if (share != null)
            Padding(
              padding: const EdgeInsets.only(top: 9),
              child: ExcludeSemantics(
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(9),
                  child: SizedBox(
                    height: 8,
                    child: ColoredBox(
                      color: look.line,
                      child: FractionallySizedBox(alignment: Alignment.centerLeft, widthFactor: share!.clamp(0.0, 1.0), child: ColoredBox(color: look.on)),
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
