// What is known of someone, as coloured tiles two across (a Smarto's card
// and the New Smarto sheet, docs/spec/saved-smart-objects.md §16): an
// account sand, a phone green, an email blue, an address amber, each with
// its icon, what it is and how many; one not known yet a dashed "Add". And
// what can be done with them, a green icon over each word, nothing filled.

import 'dart:ui' show FontFeature, PathMetric;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart' show TkPress;
import 'motion.dart';
import 'tap_area.dart';

/// One tile. [title] null: not known yet, drawn dashed with "Add".
class TkFactTile extends StatelessWidget {
  const TkFactTile({super.key, required this.tone, required this.icon, required this.what, this.title, this.count = 1, this.onTap, this.said});
  final TkTileTone tone;
  final String icon;

  /// "Account", "Phone".
  final String what;
  final String? title;

  /// More than one: the number at its corner.
  final int count;
  final VoidCallback? onTap;

  /// What a screen reader hears, when more than its words.
  final String? said;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final add = title == null;
    final (ground, ink) = add ? (null, t.muted) : tkTile(t, tone);
    return Semantics(
      button: onTap != null,
      label: said ?? (add ? 'Add ${what.toLowerCase()}' : '$what: $title${count > 1 ? ', $count of them' : ''}'),
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: CustomPaint(
          foregroundPainter: add ? _Dashes(t.muted.withValues(alpha: 0.55)) : null,
          // One just added fills with its colour.
          child: AnimatedContainer(
            duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 260),
            curve: Tk.ease,
            constraints: const BoxConstraints(minHeight: 92),
            padding: const EdgeInsets.fromLTRB(12, 11, 12, 11),
            decoration: BoxDecoration(color: ground, borderRadius: BorderRadius.circular(16)),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    TkIcon(icon, size: 21, stroke: 1.9, color: ink),
                    const Spacer(),
                    if (!add && count > 1)
                      Container(
                        constraints: const BoxConstraints(minWidth: 24, minHeight: 21),
                        padding: const EdgeInsets.symmetric(horizontal: 7),
                        alignment: Alignment.center,
                        decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(999)),
                        child: Text('$count', style: tkText(size: 12, weight: 700, lineHeight: 1.2, color: t.text)),
                      )
                    else
                      const SizedBox(height: 21),
                  ],
                ),
                const SizedBox(height: 12),
                // An email is one word: cut at its end, not broken in the middle.
                Text(title ?? 'Add', maxLines: (title ?? '').contains(' ') ? 2 : 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, weight: 600, lineHeight: 1.25, color: ink)),
                const SizedBox(height: 2),
                Text(what, style: tkText(size: 12.5, lineHeight: 1.25, color: ink)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A figure on a coloured tile, what it is under it (a business app's home
/// card): the company's own words, so either may run to two lines.
class TkFigureTile extends StatelessWidget {
  const TkFigureTile({super.key, required this.tone, required this.value, required this.label, this.sub = ''});
  final TkTileTone tone;
  final String value, label, sub;

  @override
  Widget build(BuildContext context) {
    final (ground, ink) = tkTile(TkTheme.tokens(context), tone);
    return MergeSemantics(
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 13, 12, 12),
        decoration: BoxDecoration(color: ground, borderRadius: BorderRadius.circular(16)),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(value, style: tkText(size: value.length > 12 ? 15.5 : 18, weight: 650, lineHeight: 1.25, letterSpacing: -0.2, color: ink).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
            const SizedBox(height: 3),
            Text(sub.isEmpty ? label : '$label · $sub', style: tkText(size: 13, lineHeight: 1.3, color: ink)),
          ],
        ),
      ),
    );
  }
}

/// Tiles two across, those side by side as tall as each other; one under
/// another at a large text size.
class TkTileGrid extends StatelessWidget {
  const TkTileGrid(this.tiles, {super.key});
  final List<Widget> tiles;

  @override
  Widget build(BuildContext context) {
    if (MediaQuery.textScalerOf(context).scale(10) > 15) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [for (var i = 0; i < tiles.length; i++) ...[if (i > 0) const SizedBox(height: 8), tiles[i]]],
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var i = 0; i < tiles.length; i += 2) ...[
          if (i > 0) const SizedBox(height: 8),
          IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Expanded(child: tiles[i]),
                const SizedBox(width: 8),
                Expanded(child: i + 1 < tiles.length ? tiles[i + 1] : const SizedBox.shrink()),
              ],
            ),
          ),
        ],
      ],
    );
  }
}

/// Up to four things to do in one row, each a green icon over its word: what
/// can be done with what the card shows. Two and two at a large text size.
class TkDoRow extends StatelessWidget {
  const TkDoRow(this.items, {super.key});
  final List<({String label, String icon, String said, VoidCallback onTap})> items;

  @override
  Widget build(BuildContext context) {
    final across = MediaQuery.textScalerOf(context).scale(10) > 13 ? 2 : 4;
    return Column(
      children: [
        for (var i = 0; i < items.length; i += across)
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [for (var j = i; j < i + across && j < items.length; j++) Expanded(child: _one(context, items[j]))],
          ),
      ],
    );
  }

  Widget _one(BuildContext context, ({String label, String icon, String said, VoidCallback onTap}) x) {
    final ink = TkLook.of(context).accent;
    return TapArea(
      child: Semantics(
        button: true,
        label: x.said,
        onTap: x.onTap,
        excludeSemantics: true,
        child: TkPress(
          scale: 0.94,
          onTap: x.onTap,
          child: Container(
            constraints: const BoxConstraints(minHeight: 52),
            padding: const EdgeInsets.symmetric(vertical: 5),
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                TkIcon(x.icon, size: 22, stroke: 1.9, color: ink),
                const SizedBox(height: 4),
                Text(x.label, textAlign: TextAlign.center, style: tkText(size: 13.5, weight: 600, lineHeight: 1.25, color: ink)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A dashed line round a tile not filled in yet.
class _Dashes extends CustomPainter {
  const _Dashes(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.2;
    final path = Path()..addRRect(RRect.fromRectAndRadius((Offset.zero & size).deflate(0.6), const Radius.circular(16)));
    for (final PathMetric m in path.computeMetrics()) {
      for (var at = 0.0; at < m.length; at += 8) {
        canvas.drawPath(m.extractPath(at, at + 4.5), paint);
      }
    }
  }

  @override
  bool shouldRepaint(_Dashes old) => old.color != color;
}
