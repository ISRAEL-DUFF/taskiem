// What is known of someone, as coloured tiles two across (a Smarto's card
// and the New Smarto sheet, docs/spec/saved-smart-objects.md §16): an
// account sand, a phone green, an email blue, an address amber, each with
// its icon, what it is and how many; one not known yet a dashed "Add". And
// the filled buttons under them, each with its word below.

import 'dart:ui' show PathMetric;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart' show TkPress;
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
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final add = title == null;
    final (ground, ink) = add ? (null, t.muted) : (dark ? tkTilesDark : tkTilesLight)[tone]!;
    return Semantics(
      button: onTap != null,
      label: said ?? (add ? 'Add ${what.toLowerCase()}' : '$what: $title${count > 1 ? ', $count of them' : ''}'),
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: CustomPaint(
          foregroundPainter: add ? _Dashes(t.muted.withValues(alpha: 0.55)) : null,
          child: Container(
            constraints: const BoxConstraints(minHeight: 98),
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

/// Up to four filled buttons in one row, each an icon with its word under
/// it: what can be done with what the card shows.
class TkDoRow extends StatelessWidget {
  const TkDoRow(this.items, {super.key});
  final List<({String label, String icon, String said, VoidCallback onTap})> items;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        for (var i = 0; i < items.length; i++) ...[
          if (i > 0) const SizedBox(width: 8),
          Expanded(
            child: TapArea(
              child: Semantics(
                button: true,
                label: items[i].said,
                onTap: items[i].onTap,
                excludeSemantics: true,
                child: TkPress(
                  onTap: items[i].onTap,
                  child: Column(
                    children: [
                      Container(
                        height: 42,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(color: dark ? t.brandDark : t.brand, borderRadius: BorderRadius.circular(14)),
                        child: TkIcon(items[i].icon, size: 21, stroke: 2, color: dark ? t.brandDarkText : t.brandDark),
                      ),
                      const SizedBox(height: 5),
                      Text(items[i].label, textAlign: TextAlign.center, style: tkText(size: 12.5, weight: 600, lineHeight: 1.25, color: t.text)),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ],
      ],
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
