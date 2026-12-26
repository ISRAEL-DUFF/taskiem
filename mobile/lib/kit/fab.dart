// A tab's round button at its bottom right, above the bottom bar (the
// Orders tab's +; the founder's New order demo, 9 December 2026): the
// accent's round, as the bottom bar's microphone is drawn, its glyph
// turning into an × while its arc menu is open (`showTkArcMenu`, fanned up
// and to the left: `tkFabArcFrom` to `tkFabArcTo`).

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'arc_menu.dart' show TkArcGlyph;
import 'icon.dart';
import 'kit.dart' show TkPress;
import 'tap_area.dart';

/// The arc of a corner button: from the left of it to straight above it.
const tkFabArcFrom = 165.0;
const tkFabArcTo = 90.0;

/// Its largest radius: room for four items' words between them, the arc
/// only 75° round (`tkArcSpots` takes what the words need).
const tkFabArcRadius = 212.0;

/// The round button: [label] to a screen reader, [expanded] while its menu
/// is open.
class TkFab extends StatelessWidget {
  const TkFab({super.key, required this.label, required this.onTap, this.icon = 'b-plus', this.expanded = false});
  final String label;
  final VoidCallback? onTap;
  final String icon;
  final bool expanded;

  @override
  Widget build(BuildContext context) => TapArea(
    child: Semantics(
      button: true,
      label: label,
      expanded: expanded,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(onTap: onTap, child: TkFabFace(icon: icon)),
    ),
  );
}

/// The button as drawn: 56 round, pine with a white glyph (lime with pine
/// in the dark), a soft shadow; given [open] (an arc menu's opening), its
/// glyph turns into an ×.
class TkFabFace extends StatelessWidget {
  const TkFabFace({super.key, this.icon = 'b-plus', this.open});
  final String icon;
  final Animation<double>? open;

  static const size = 56.0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = dark ? (t.brandDark, t.brandDarkText) : (t.brand, look.ground);
    final open = this.open;
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: bg,
        shape: BoxShape.circle,
        boxShadow: [BoxShadow(color: t.text.withValues(alpha: 0.18), blurRadius: 10, offset: const Offset(0, 3))],
      ),
      alignment: Alignment.center,
      child: open == null ? TkIcon(icon, size: 26, stroke: 2.2, color: ink) : TkArcGlyph(icon: icon, open: open, size: 26, stroke: 2.2, color: ink),
    );
  }
}
