// What "@" and "#" offer over the message box (web/src/pages/Mentions.tsx
// Picker and PlainList; chat.css .tk-picker, .tk-pick, .pick-icon;
// styles.css .mention-list): with chat tools "@" opens the picker of the
// designs (things and businesses in groups, Taskiem last, the first ready
// to take), floating over the thread; "#" (and "@" without the tools) the
// plain list above the box.

import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'tags.dart';
import 'words.dart';

/// The picker of chat tools.
class TagPicker extends StatelessWidget {
  const TagPicker({
    super.key,
    required this.query,
    required this.groups,
    required this.first,
    required this.onPick,
    this.onParts,
    this.opened,
    this.search,
    this.onSearch,
    this.chips = const [],
    this.chip = 'all',
    this.onChip,
    this.more,
    this.offline = false,
  });
  final String query;
  final List<TagGroup> groups;

  /// The search box (menus-everywhere.md §7): what is typed after the
  /// mark, typed here or in the message box.
  final TextEditingController? search;
  final ValueChanged<String>? onSearch;

  /// The kinds it may show, the one on, and a chip pressed.
  final List<String> chips;
  final String chip;
  final ValueChanged<String>? onChip;

  /// "Show more", when the chip has more than it shows.
  final VoidCallback? more;

  /// The server could not be asked: what the phone keeps was searched.
  final bool offline;

  /// What Enter would take (drawn on the soft green).
  final TagSuggestion? first;
  final ValueChanged<TagSuggestion> onPick;

  /// "›" on a Smarto: its parts opened under it (or put away); [opened]
  /// the one open.
  final ValueChanged<TagSuggestion>? onParts;
  final String? opened;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    const what = 'Tag a thing or a business';
    final height = MediaQuery.sizeOf(context).height;
    return Semantics(
      container: true,
      label: 'Tag something',
      explicitChildNodes: true,
      child: Container(
        // `.tk-picker { padding: 10px 8px 8px; border-radius: 22px; max-height: min(60vh, 460px) }`
        constraints: BoxConstraints(maxHeight: (height * 0.6).clamp(0.0, 460.0)),
        decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(22), boxShadow: t.tkLift),
        clipBehavior: Clip.antiAlias,
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(8, 10, 8, 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // The search box, then the kinds (menus-everywhere.md §7).
              if (search != null)
                TkSearchBox(
                  controller: search!,
                  onChanged: onSearch,
                  label: 'Search what to tag',
                  hint: switch (chip) {
                    'all' => 'Search things and businesses',
                    'invoice' => 'Search invoices and bills',
                    'order' => 'Search orders',
                    'business' => 'Search businesses',
                    _ => 'Search ${(tagChipLabels[chip] ?? '').toLowerCase()}',
                  },
                  margin: const EdgeInsets.fromLTRB(2, 0, 2, 4),
                  fill: t.panel2,
                )
              else if (groups.every((g) => g.label.isEmpty))
                Padding(
                  padding: const EdgeInsets.fromLTRB(10, 2, 10, 8),
                  child: Text(query.isEmpty ? what : 'Matches for $query', style: tkText(size: 13, color: t.muted)),
                ),
              if (chips.length > 1)
                TkChips<String>(
                  label: 'Kinds',
                  chips: [for (final k in chips) (k, tagChipLabels[k] ?? k)],
                  on: chip,
                  onPick: (k) => onChip?.call(k),
                  padding: const EdgeInsets.fromLTRB(2, 4, 2, 4),
                ),
              if (offline)
                Padding(
                  padding: const EdgeInsets.fromLTRB(10, 6, 10, 2),
                  child: Text('Searching what is on this phone', style: tkText(size: 12.5, color: t.muted)),
                ),
              if (groups.every((g) => g.items.isEmpty))
                Padding(
                  padding: const EdgeInsets.fromLTRB(10, 14, 10, 10),
                  child: Text(query.isEmpty ? 'Nothing here yet' : 'Nothing found for "$query"', style: tkText(size: 13.5, color: t.muted)),
                ),
              for (final g in groups)
                Semantics(
                  container: true,
                  label: g.label.isEmpty ? 'Taskiem' : g.label,
                  explicitChildNodes: true,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (g.label.isNotEmpty)
                        Padding(
                          // `.tk-picker-label { padding: 10px 10px 6px }`
                          padding: const EdgeInsets.fromLTRB(10, 10, 10, 6),
                          child: Text(g.label, style: tkText(size: 13, weight: 500, color: t.muted)),
                        ),
                      for (final s in g.items)
                        _Pick(
                          s: s,
                          first: identical(s, first),
                          onTap: () => onPick(s),
                          open: s.id == opened,
                          onParts: s.parts != null && onParts != null ? () => onParts!(s) : null,
                        ),
                    ],
                  ),
                ),
              if (more != null)
                Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: Center(child: TkSmallButton(label: 'Show more', onPressed: more)),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// `.tk-pick`: its picture, its name and line; 58 px.
class _Pick extends StatelessWidget {
  const _Pick({required this.s, required this.first, required this.onTap, this.onParts, this.open = false});
  final TagSuggestion s;
  final bool first;
  final VoidCallback onTap;

  /// A Smarto's "›": its parts under it; [open] while they are.
  final VoidCallback? onParts;
  final bool open;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final look = TkLook.of(context);
    // `.pick-icon`: 42 px, 12 px corners (round for a business, Taskiem).
    // `.pick-icon.soft`: the lime tint, pine (lime in dark).
    final softInk = dark ? t.brandDark : t.brand;
    final Widget icon = switch (s.kind) {
      // Not linked (found in Explore): soft, not lime.
      'business' when s.explore != null => _icon(t.tkLimeSoft, round: true, child: Text(initialsOf(s.name), style: tkText(size: 14, weight: 700, lineHeight: 1, color: softInk))),
      'business' => _icon(t.brandDark, round: true, child: Text(initialsOf(s.name), style: tkText(size: 14, weight: 700, lineHeight: 1, color: t.brandDarkText))),
      'customer' => _icon(t.tkLimeSoft, round: true, child: Text(initialsOf(s.name), style: tkText(size: 14, weight: 700, lineHeight: 1, color: softInk))),
      // A record: a grey round, as the app's rows (the review, 22 December 2026).
      'invoice' => _icon(look.soft, round: true, child: TkIcon('invoices', size: 20, color: look.icon)),
      'order' => _icon(look.soft, round: true, child: TkIcon('orders', size: 20, color: look.icon)),
      'bill' => _icon(look.soft, round: true, child: TkIcon('money', size: 20, color: look.icon)),
      'purchase' => _icon(look.soft, round: true, child: TkIcon('orders', size: 20, color: look.icon)),
      'taskiem' => _icon(t.brand, round: true, child: TkIcon('sparkle', size: 20, color: t.brandDark)),
      'service' => _icon(t.tkBlueBg, child: TkIcon('clock', size: 20, color: t.tkBlueInk)),
      // "/smarto" (saved-smart-objects.md §16).
      'smarto-list' => _icon(look.soft, child: TkIcon('b-list', size: 20, color: look.icon)),
      'smarto-new' => _icon(look.soft, child: TkIcon('b-plus', size: 20, color: look.icon)),
      'smarto' => TkFace(initialsOf(s.name), size: 42),
      'save-new' => _icon(t.tkLimeSoft, child: TkIcon('plus', size: 20, color: softInk)),
      // A Smarto's part, under it: its own kind's mark.
      'saved' when s.partOf != null => _icon(t.tkLimeSoft, child: TkIcon(s.savedKind == 'bank_account' ? 'b-bank' : (s.savedKind == 'person' ? 'b-person' : 'box'), size: 20, color: softInk)),
      'saved' when s.parts != null => _icon(t.tkLimeSoft, child: TkIcon('b-group', size: 20, color: softInk)),
      _ => _icon(t.tkLimeSoft, child: TkIcon('box', size: 20, color: dark ? t.brandDark : t.brand)),
    };
    final row = Semantics(
      button: true,
      label: [s.kind == 'save-new' ? 'Save "@${s.name}"…' : s.tagName, ?s.sub, ?s.amount, ?s.state, ?s.badge].join(', ') + (s.explore != null ? ': see their card' : ''),
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 58),
          // A part sits under its Smarto, indented.
          margin: EdgeInsets.only(left: s.partOf != null ? 24 : 0),
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
          decoration: BoxDecoration(color: first ? t.tkSoft : null, borderRadius: BorderRadius.circular(14)),
          child: Row(
            children: [
              icon,
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(s.kind == 'save-new' ? 'Save "@${s.name}"…' : s.tagName, style: tkText(size: 15, weight: 600, lineHeight: 1.2, color: t.text)),
                    if (s.sub != null) Text(s.sub!, style: tkText(size: 13, lineHeight: 1.2, color: t.muted)),
                  ],
                ),
              ),
              if (s.amount != null || s.state != null) ...[
                const SizedBox(width: 8),
                Column(
                  crossAxisAlignment: CrossAxisAlignment.end,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (s.amount != null) Text(s.amount!, style: tkText(size: 15, weight: 500, lineHeight: 1.2, color: t.text)),
                    if (s.state != null) Text(s.state!, style: tkText(size: 13, lineHeight: 1.2, color: t.muted)),
                  ],
                ),
              ],
              // `.pick-badge`
              if (s.badge != null) ...[
                const SizedBox(width: 8),
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
                  decoration: BoxDecoration(color: t.tkWarnBg, borderRadius: BorderRadius.circular(999)),
                  child: Text(s.badge!, style: tkText(size: 12, weight: 700, lineHeight: 1.2, color: t.tkWarnInk)),
                ),
              ],
            ],
          ),
        ),
      ),
    );
    final parts = onParts;
    if (parts == null) return row;
    // A Smarto: "›" opens its parts under it (saved-smart-objects §6.2).
    return Row(
      children: [
        Expanded(child: row),
        PartsButton(name: s.name, open: open, onTap: parts),
      ],
    );
  }

  Widget _icon(Color bg, {required Widget child, bool round = false}) => Container(
    width: 42,
    height: 42,
    decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(round ? 21 : 12)),
    alignment: Alignment.center,
    child: child,
  );
}

/// `.mention-list`: the plain list, each a name with its mark and a line.
class TagList extends StatelessWidget {
  const TagList({super.key, required this.mark, required this.items, required this.onPick, this.label, this.onParts, this.opened});
  final String mark;

  /// "›" on a Smarto: its parts opened under it; [opened] the one open.
  final ValueChanged<TagSuggestion>? onParts;
  final String? opened;

  /// What a screen reader hears the list as, when not what the mark says.
  final String? label;
  final List<TagSuggestion> items;
  final ValueChanged<TagSuggestion> onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      label: label ?? (mark == '@' ? 'Businesses to mention' : (mark == '/' ? 'Things to tag' : 'Items to mention')),
      explicitChildNodes: true,
      child: Container(
        // `margin: 0 10px; padding: 4px; border: 1px solid; border-radius: 16px; max-height: 240px`
        margin: const EdgeInsets.symmetric(horizontal: 10),
        constraints: const BoxConstraints(maxHeight: 240),
        decoration: BoxDecoration(color: t.panel, border: Border.all(color: t.border), borderRadius: BorderRadius.circular(16)),
        clipBehavior: Clip.antiAlias,
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final s in items)
                _withParts(
                  this,
                  s,
                  Semantics(
                  button: true,
                  label: '${s.kind == 'save-new' ? 'Save "@${s.name}"…' : '${mark == '/' ? (s.kind == 'saved' ? '@' : '#') : mark}${s.tagName}'}${s.sub != null ? ', ${s.sub}' : ''}${s.amount != null ? ', ${s.amount}' : ''}${s.state != null ? ', ${s.state}' : ''}',
                  onTap: () => onPick(s),
                  excludeSemantics: true,
                  child: GestureDetector(
                    behavior: HitTestBehavior.opaque,
                    onTap: () => onPick(s),
                    child: Padding(
                      // `.mention-list button { padding: 6px 8px; gap: 2px }`; a
                      // Smarto's part indented under it.
                      padding: EdgeInsets.fromLTRB(s.partOf != null ? 24 : 8, 6, 8, 6),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(s.kind == 'save-new' ? 'Save "@${s.name}"…' : '${mark == '/' ? (s.kind == 'saved' ? '@' : '#') : mark}${s.tagName}', style: tkText(size: 13.5, weight: 600, lineHeight: 1.2, color: t.text)),
                          if (s.sub != null) ...[
                            const SizedBox(height: 2),
                            Text([s.sub!, ?s.amount, ?s.state].where((x) => x.isNotEmpty).join(' · '), style: tkText(size: 13, lineHeight: 1.2, color: t.muted)),
                          ],
                        ],
                      ),
                    ),
                  ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// A Smarto's row in the plain list, with its "›".
Widget _withParts(TagList list, TagSuggestion s, Widget row) {
  final parts = list.onParts;
  if (s.parts == null || parts == null) return row;
  return Row(
    children: [
      Expanded(child: row),
      PartsButton(name: s.name, open: s.id == list.opened, onTap: () => parts(s)),
    ],
  );
}

/// "›" on a Smarto in the picker: its parts opened under it, or put away
/// (pointing down while they are open). 48 px to press.
class PartsButton extends StatelessWidget {
  const PartsButton({super.key, required this.name, required this.open, required this.onTap});
  final String name;
  final bool open;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      expanded: open,
      label: open ? 'Hide the parts of @$name' : 'The parts of @$name',
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: SizedBox(
          width: 48,
          height: 48,
          child: Center(child: RotatedBox(quarterTurns: open ? 1 : 0, child: TkIcon('chevron', size: 18, color: t.muted))),
        ),
      ),
    );
  }
}
