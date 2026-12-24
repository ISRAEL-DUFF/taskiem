// A row of round buttons under a page's main button, as WhatsApp's
// business profile (docs/spec/mobile-app-look.md, "A business's page"):
// each a soft grey round with its icon in the accent and its word under
// it, 48 px to press, the row spread evenly (a third of the width each,
// fewer centred).

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'open.dart' show TkOpen;
import 'tap_area.dart';

/// One round button: its word, its icon, what it does.
class TkRoundAction {
  const TkRoundAction({required this.label, required this.icon, this.onTap, this.semantics});
  final String label;
  final String icon;
  final VoidCallback? onTap;

  /// What a screen reader hears, when more than [label] ("Share Ada's
  /// Kitchen with someone").
  final String? semantics;
}

/// Round buttons in one row.
class TkRoundActions extends StatelessWidget {
  const TkRoundActions({super.key, required this.items});
  final List<TkRoundAction> items;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    if (items.isEmpty) return const SizedBox.shrink();
    return LayoutBuilder(
      builder: (context, box) {
        final each = box.maxWidth / (items.length < 3 ? 3 : items.length);
        return Row(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final a in items)
              SizedBox(
                width: each,
                child: TapArea(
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
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: 4),
                          child: Column(
                            children: [
                              // The open look: the icon on the page itself.
                              if (TkOpen.on(context))
                                SizedBox(height: 34, child: Center(child: TkIcon(a.icon, size: 27, stroke: 1.7, duo: true, color: look.accent)))
                              else
                              Container(
                                width: 48,
                                height: 48,
                                decoration: BoxDecoration(color: look.soft, shape: BoxShape.circle),
                                alignment: Alignment.center,
                                child: TkIcon(a.icon, size: 22, stroke: 1.8, color: look.accent),
                              ),
                              const SizedBox(height: 6),
                              Text(a.label, textAlign: TextAlign.center, style: tkText(size: TkOpen.on(context) ? 14 : 12.5, weight: 600, lineHeight: 1.25, color: look.accent)),
                            ],
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
          ],
        );
      },
    );
  }
}
