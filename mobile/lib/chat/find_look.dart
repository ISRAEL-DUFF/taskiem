// Discover (You) and Find a business (a business's Chats) drawn alike
// (docs/spec/mobile-app-look.md, "Discover and Find a business"; the
// founder's drawing of 11 December 2026): the head one row, one search box
// fixed under it with the area as a small chip inside; then, scrolling, the
// category chips with icons, Near you as sideways cards, the rest as plain
// rows, each business once, and "Businesses choose to be found here." at
// the end. Each screen keeps its own data and action (Chat; Connect); these
// are the parts they share.

import 'dart:async' show unawaited;

import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, RefreshIndicator, TextField;
import 'package:flutter/services.dart' show SystemUiOverlayStyle, TextInputAction;
import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show tkFaceTint;
import '../kit/list.dart' show TkSearchBox;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/sheet.dart' show TkSheet, showTkSheet;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'groups.dart' show choiceMatches;
import 'thread.dart' show ChatHeadBar, showHeadMenu;

/// A category's icon (the filters sheet's, `categoryLook` in explore.dart);
/// a generic one for a category the app has no icon for.
String findCategoryIcon(String? key) => switch (key) {
  'food' => 'b-cart',
  'building' => 'b-gate',
  'fashion' => 'b-bag',
  'phones' => 'b-device',
  'electrical' => 'b-bolt',
  'beauty' => 'b-heart',
  'farm' => 'b-leaf',
  'health' => 'b-plus',
  'home' => 'b-home',
  'auto' => 'b-key',
  'logistics' => 'b-truck',
  'wholesale' => 'b-box',
  'services' => 'b-tools',
  _ => 'b-store',
};

/// Each business once on the screen: the sections in the order shown, a
/// business kept in the first it is in (Explore sends some in several:
/// Across Nigeria and New on Taskiem).
List<List<T>> findOnce<T>(List<List<T>> sections, String Function(T) id) {
  final seen = <String>{};
  return [
    for (final s in sections) [for (final x in s) if (seen.add(id(x))) x],
  ];
}

/// One business as the two screens show it.
class FindBiz {
  const FindBiz({
    required this.id,
    required this.name,
    this.what = '',
    this.area = '',
    this.category,
    this.logo,
    this.cover,
    this.open,
    this.hours = '',
    this.distance = '',
    this.delivers = false,
    this.trusted = false,
    this.more = '',
    this.action,
    this.onTap,
  });
  final String id;
  final String name;

  /// What they sell (their line, else their category's name).
  final String what;
  final String area;

  /// Its category's key, for the icon.
  final String? category;

  /// Its logo or photo; none, its initials (a card) or its category's icon
  /// (a row) on its own colour.
  final ImageProvider? logo;

  /// A card's cover: its photo; none, a soft ground of its own colour with
  /// its category's icon.
  final ImageProvider? cover;

  /// Open now (true), closed (false), or no hours (null: nothing said).
  final bool? open;

  /// When it opens or closes, in words ("Closes at 18:00", "Opens tomorrow
  /// at 09:00"), after Open now or in its place.
  final String hours;

  /// How far ("1.2 km away"), when known.
  final String distance;
  final bool delivers;

  /// A small green shield after the name (Trusted on Taskiem).
  final bool trusted;

  /// A last word for the row ("Linked with 20+ businesses").
  final String more;

  /// What the screen does with it (Chat; Connect, Requested, Message).
  final Widget? action;
  final VoidCallback? onTap;

  /// A card's pill: "Open now", or when it opens.
  String? get pill => open == null ? null : (open! ? 'Open now' : (hours.isEmpty ? 'Closed now' : hours));

  /// What a screen reader hears for it.
  String get said => [
    name,
    if (trusted) 'trusted on Taskiem',
    [what, area].where((s) => s.isNotEmpty).join(', '),
    if (open != null) open! ? ['Open now', hours].where((s) => s.isNotEmpty).join(', ') : (hours.isEmpty ? 'Closed now' : hours),
    distance,
    if (delivers) 'Delivers',
    more,
  ].where((s) => s.isNotEmpty).join('. ');
}

/// The page: the head one row (a tab's title at 22, or the back arrow and
/// the title at 20 for a page pushed over another), the search fixed under
/// it, the rest scrolling under them; pulled down, read again.
class FindPage extends StatelessWidget {
  const FindPage({
    super.key,
    required this.title,
    required this.search,
    required this.children,
    this.back = false,
    this.backLabel = 'Back',
    this.onBack,
    this.onRefresh,
    this.menu = const [],
  });
  final String title;

  /// The page's quiet actions, under ⋯ at the head's end (Find a business's
  /// Your business in Explore), as `TkPageScreen(menu:)`.
  final List<(String, VoidCallback)> menu;
  final bool back;
  final String backLabel;
  final VoidCallback? onBack;
  final Widget search;
  final List<Widget> children;
  final Future<void> Function()? onRefresh;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final open = TkOpen.on(context);
    Widget list = ListView(
      physics: const AlwaysScrollableScrollPhysics(),
      padding: EdgeInsets.only(bottom: 24 + pad.bottom),
      children: children,
    );
    if (onRefresh != null) list = RefreshIndicator(onRefresh: onRefresh!, color: t.brand, child: list);
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: TkAppLook(
        child: ColoredBox(
          color: TkLook.of(context).ground,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: open ? EdgeInsets.fromLTRB(back ? 6 : 20, 14 + pad.top, 14, back ? 6 : 8) : EdgeInsets.fromLTRB(back ? 6 : 16, 8 + pad.top, 16, back ? 6 : 8),
                child: Row(
                  children: [
                    if (back) ...[
                      ChatHeadBar.iconButton(backLabel, TkIcon('back', size: 22, color: t.text), onBack ?? () => Navigator.of(context).maybePop()),
                      const SizedBox(width: 4),
                    ],
                    Expanded(
                      // At least a button's height; taller at large text.
                      child: ConstrainedBox(
                        constraints: BoxConstraints(minHeight: 44, maxHeight: open ? double.infinity : 44),
                        child: Align(
                          alignment: Alignment.centerLeft,
                          heightFactor: open ? 1 : null,
                          child: Semantics(
                            header: true,
                            child: Text(title, maxLines: 1, overflow: TextOverflow.ellipsis, style: open ? tkOpenType(title, size: back ? 24 : 34, color: t.text) : tkDisplay(size: back ? 20 : 22, color: t.text)),
                          ),
                        ),
                      ),
                    ),
                    if (menu.isNotEmpty)
                      Builder(
                        builder: (context) => TkHeadButton(
                          icon: 'b-more',
                          label: 'More',
                          onTap: () {
                            final box = context.findRenderObject()! as RenderBox;
                            unawaited(showHeadMenu(context, at: box.localToGlobal(Offset.zero) & box.size, items: menu));
                          },
                        ),
                      ),
                  ],
                ),
              ),
              search,
              Expanded(child: list),
            ],
          ),
        ),
      ),
    );
  }
}

/// The one search box, the area a small chip inside it at its end.
class FindSearch extends StatelessWidget {
  const FindSearch({super.key, required this.controller, required this.label, this.hint = 'Search businesses', this.area, this.areaLabel, this.onArea});
  final TextEditingController controller;

  /// What a screen reader calls the box.
  final String label;
  final String hint;

  /// The area shown in the chip ('' for none chosen: "Area"); null, no chip.
  final String? area;

  /// What the chip is said as.
  final String? areaLabel;
  final VoidCallback? onArea;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final a = area;
    final open = TkOpen.on(context);
    return Padding(
      padding: open ? const EdgeInsets.fromLTRB(20, 0, 20, 10) : const EdgeInsets.fromLTRB(16, 0, 16, 10),
      child: Container(
        constraints: BoxConstraints(minHeight: open ? 48 : 44),
        decoration: tkFieldBox(context, radius: 999),
        padding: EdgeInsets.only(left: 16, right: a == null ? 16 : 6),
        child: Row(
          children: [
            TkIcon('search', size: 19, color: t.muted),
            const SizedBox(width: 10),
            Expanded(
              child: TapField(
                child: Semantics(
                  label: label,
                  textField: true,
                  child: Material(
                    type: MaterialType.transparency,
                    child: TextField(
                      controller: controller,
                      textInputAction: TextInputAction.search,
                      cursorColor: t.text,
                      showCursor: !TkField.debugHideCaret,
                      style: tkText(size: 16, color: t.text),
                      decoration: InputDecoration.collapsed(hintText: hint, hintStyle: tkFieldHint(context, tkText(size: 16))),
                    ),
                  ),
                ),
              ),
            ),
            if (a != null) ...[
              const SizedBox(width: 8),
              TapArea(
                child: Semantics(
                  button: onArea != null,
                  label: areaLabel ?? (a.isEmpty ? 'Area: anywhere. Choose an area' : 'Area: $a. Change it'),
                  excludeSemantics: true,
                  onTap: onArea,
                  child: TkPress(
                    onTap: onArea,
                    scale: 0.95,
                    child: Container(
                      constraints: BoxConstraints(minHeight: 32, maxWidth: open ? 136 : 150),
                      padding: open ? const EdgeInsets.fromLTRB(13, 5, 8, 5) : const EdgeInsets.fromLTRB(9, 4, 8, 4),
                      // The open look: past a thin line, in the box itself.
                      decoration: open
                          ? BoxDecoration(border: Border(left: BorderSide(color: tkOpenEdge(context))))
                          : BoxDecoration(color: look.ground, borderRadius: BorderRadius.circular(999)),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          TkIcon('b-pin', size: open ? 16 : 13, stroke: open ? 1.9 : 2.2, color: open ? t.text : t.muted),
                          const SizedBox(width: 4),
                          Flexible(
                            child: Text(a.isEmpty ? 'Area' : a, maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: open ? 14.5 : 13, weight: 600, color: t.text)),
                          ),
                          SizedBox(width: open ? 5 : 2),
                          TkIcon('b-caret', size: open ? 15 : 13, stroke: open ? 1.9 : 2.2, color: open ? t.text : t.muted),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The category chips, across and scrolling sideways, each with its icon:
/// Clear (when anything is asked), Filters (the sheet, several at once),
/// All, then each category; a tap puts a category on or off.
class FindChips extends StatelessWidget {
  const FindChips({super.key, required this.categories, required this.on, required this.onPick, this.onFilters, this.onClear});

  /// The categories, as their keys and names, in the list's order.
  final List<(String, String)> categories;
  final Set<String> on;

  /// A category tapped (null: All).
  final ValueChanged<String?> onPick;
  final VoidCallback? onFilters;
  final VoidCallback? onClear;

  @override
  Widget build(BuildContext context) {
    final n = on.length;
    if (TkOpen.on(context)) {
      // The open look: the categories in words over a line, one under each
      // chosen; Clear and Filters under it.
      final t = TkTheme.tokens(context);
      Widget tab(String words, bool lit, VoidCallback tap) => TapArea(
        child: Semantics(
          button: true,
          selected: lit,
          label: words,
          excludeSemantics: true,
          onTap: tap,
          child: TkPress(
            onTap: tap,
            scale: 0.96,
            child: TkTabMark(on: lit, child: Text(words, style: tkText(size: 15.5, weight: lit ? 600 : 500, lineHeight: 1.35, color: lit ? t.text : t.muted))),
          ),
        ),
      );
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (categories.isNotEmpty)
            TkTabRow(
              label: 'Categories',
              children: [
                tab('All', n == 0, () => onPick(null)),
                for (final (k, name) in categories) tab(name, on.contains(k), () => onPick(k)),
              ],
            ),
          if (onClear != null || onFilters != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 14, 20, 6),
              child: Row(
                children: [
                  if (onClear != null) TkInWords(label: 'Clear', semantics: 'Clear the search and filters', size: 15, flush: true, onTap: onClear),
                  const Spacer(),
                  if (onFilters != null)
                    TkInWords(label: n == 0 ? 'Filters' : 'Filters $n', semantics: n == 0 ? 'Filters: all categories' : 'Filters, $n on', icon: 'b-filter', worded: true, size: 15, onTap: onFilters),
                ],
              ),
            ),
        ],
      );
    }
    final chips = <Widget>[
      if (onClear != null) _Chip(icon: 'b-x', words: 'Clear', said: 'Clear the search and filters', onTap: onClear),
      if (onFilters != null) _Chip(icon: 'b-filter', words: n == 0 ? 'Filters' : 'Filters $n', said: n == 0 ? 'Filters: all categories' : 'Filters, $n on', onTap: onFilters),
      if (categories.isNotEmpty) _Chip(icon: 'b-store', words: 'All', on: n == 0, onTap: () => onPick(null)),
      for (final (k, name) in categories) _Chip(icon: findCategoryIcon(k), words: name, on: on.contains(k), onTap: () => onPick(k)),
    ];
    if (chips.isEmpty) return const SizedBox.shrink();
    return Semantics(
      container: true,
      label: 'Categories',
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 6),
        child: Row(children: [for (final (i, c) in chips.indexed) ...[if (i > 0) const SizedBox(width: 8), c]]),
      ),
    );
  }
}

class _Chip extends StatelessWidget {
  const _Chip({required this.icon, required this.words, required this.onTap, this.on = false, this.said});
  final String icon;
  final String words;
  final String? said;
  final bool on;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final ink = on ? look.chipOnInk : look.icon;
    return TapArea(
      child: Semantics(
        button: true,
        selected: on,
        label: said ?? words,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.95,
          child: Container(
            constraints: const BoxConstraints(minHeight: 34),
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
            decoration: BoxDecoration(color: on ? look.chipOn : look.soft, borderRadius: BorderRadius.circular(999)),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TkIcon(icon, size: 16, stroke: 1.9, color: ink),
                const SizedBox(width: 6),
                Text(words, style: tkText(size: 14, weight: on ? 600 : 500, color: ink)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A section's name (17), with what it is about after a dot, and its
/// See all or Show more in green words.
class FindSectionHead extends StatelessWidget {
  const FindSectionHead({super.key, required this.title, this.sub, this.more, this.moreSaid, this.onMore});
  final String title;
  final String? sub;
  final String? more;
  final String? moreSaid;
  final VoidCallback? onMore;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    return Padding(
      padding: open ? const EdgeInsets.fromLTRB(20, 32, 20, 12) : const EdgeInsets.fromLTRB(16, 14, 16, 6),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.center,
        children: [
          Expanded(
            child: Semantics(
              header: true,
              child: Text.rich(
                TextSpan(children: [TextSpan(text: title), if (sub != null && sub!.isNotEmpty) TextSpan(text: ' · $sub', style: tkText(size: 14, weight: 500, color: t.muted))]),
                style: open ? tkOpenType(title, size: 22, lineHeight: 1.25, color: t.text) : tkText(size: 17, weight: 600, color: t.text),
              ),
            ),
          ),
          if (more != null) ...[
            const SizedBox(width: 8),
            TapArea(
              child: Semantics(
                button: true,
                label: moreSaid ?? more,
                excludeSemantics: true,
                onTap: onMore,
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: onMore,
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 6),
                    child: Text(more!, style: tkText(size: open ? 15 : 14, weight: 600, color: onMore == null ? t.muted : TkLook.of(context).accent)),
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// A shield after a trusted business's name.
class _Shield extends StatelessWidget {
  const _Shield();

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: 5),
    child: ExcludeSemantics(child: TkIcon('b-shield', size: 14, stroke: 2, color: TkLook.of(context).accent)),
  );
}

/// The name, then the shield right after it, however short the name.
Widget _nameLine(BuildContext context, FindBiz b, {double size = 16, double weight = 600}) {
  final t = TkTheme.tokens(context);
  return Row(
    children: [
      Flexible(child: Text(b.name, maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: size, weight: weight, color: t.text))),
      if (b.trusted) const _Shield(),
    ],
  );
}

/// Open now in green, when it opens in amber.
Color _openInk(BuildContext context, bool open) => open ? TkLook.of(context).accent : TkTheme.tokens(context).tintWarnText;

/// Near you: the cards across, about 230 wide, scrolling sideways.
class FindCarousel extends StatelessWidget {
  const FindCarousel({super.key, required this.label, required this.items});
  final String label;
  final List<FindBiz> items;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: label,
    explicitChildNodes: true,
    child: SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      padding: TkOpen.on(context) ? const EdgeInsets.fromLTRB(20, 2, 20, 8) : const EdgeInsets.fromLTRB(16, 4, 16, 8),
      // The cards one height, the tallest's.
      child: IntrinsicHeight(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [for (final (i, b) in items.indexed) ...[if (i > 0) SizedBox(width: TkOpen.on(context) ? 14 : 12), FindCard(b: b)]],
        ),
      ),
    ),
  );
}

/// One card: a cover (its photo, else a soft ground of its own colour with
/// its category's icon), its logo round over the cover's bottom left, Open
/// now on the cover; the name with the shield, what it sells, how far and
/// Delivers; its action at the end.
class FindCard extends StatelessWidget {
  const FindCard({super.key, required this.b, this.width = 230});
  final FindBiz b;
  final double width;

  /// The open look: the cover alone round-cornered, the logo over its edge,
  /// the words on the page itself.
  Widget _open(BuildContext context, double wide) {
    final t = TkTheme.tokens(context);
    final (tint, ink) = tkFaceTint(context, b.name);
    const cover = 118.0, logo = 52.0;
    final line = [b.what, b.distance, if (b.delivers) 'Delivers'].where((x) => x.isNotEmpty).join(' · ');
    return SizedBox(
      width: wide,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Semantics(
            button: b.onTap != null,
            label: b.said,
            excludeSemantics: true,
            onTap: b.onTap,
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: b.onTap,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SizedBox(
                    height: cover + 17,
                    child: Stack(
                      children: [
                        Positioned(
                          left: 0,
                          right: 0,
                          top: 0,
                          height: cover,
                          child: ClipRRect(
                            borderRadius: BorderRadius.circular(22),
                            child: b.cover != null ? Image(image: b.cover!, fit: BoxFit.cover, gaplessPlayback: true, excludeFromSemantics: true, errorBuilder: (_, _, _) => _SoftCover(b: b)) : _SoftCover(b: b),
                          ),
                        ),
                        Positioned(
                          left: 14,
                          bottom: 0,
                          child: Container(
                            width: logo,
                            height: logo,
                            padding: const EdgeInsets.all(3),
                            decoration: BoxDecoration(color: TkLook.of(context).ground, shape: BoxShape.circle),
                            child: ClipOval(child: _Logo(b: b, size: logo - 6, round: true, tint: tint, ink: ink)),
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 7),
                  _nameLine(context, b, size: 16.5, weight: 550),
                  // How far, never cut: the line wraps.
                  if (line.isNotEmpty) Text(line, style: tkText(size: 14, lineHeight: 1.45, color: t.muted)),
                ],
              ),
            ),
          ),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                // Said with the card above; a tap opens it too.
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  excludeFromSemantics: true,
                  onTap: b.onTap,
                  child: ExcludeSemantics(child: b.pill == null ? const SizedBox(height: 20) : _stateLine(context, b, b.pill!)),
                ),
              ),
              if (b.action != null) ...[const SizedBox(width: 10), b.action!],
            ],
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (tint, ink) = tkFaceTint(context, b.name);
    final pill = b.pill;
    final wide = width * (MediaQuery.textScalerOf(context).scale(10) / 10).clamp(1.0, 1.35);
    final meta = [
      if (b.distance.isNotEmpty) ('b-pin', b.distance),
      if (b.delivers) ('b-bike', 'Delivers'),
    ];
    if (TkOpen.on(context)) return _open(context, wide);
    final body = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SizedBox(
          height: 110 + 22,
          child: Stack(
            clipBehavior: Clip.none,
            children: [
              Positioned(
                left: 0,
                right: 0,
                top: 0,
                height: 110,
                child: b.cover != null
                    ? Image(image: b.cover!, fit: BoxFit.cover, gaplessPlayback: true, excludeFromSemantics: true, errorBuilder: (_, _, _) => _SoftCover(b: b))
                    : _SoftCover(b: b),
              ),
              if (pill != null)
                Positioned(
                  right: 10,
                  top: 10,
                  child: Container(
                    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                    constraints: BoxConstraints(maxWidth: wide - 80),
                    decoration: BoxDecoration(color: look.card.withValues(alpha: 0.94), borderRadius: BorderRadius.circular(999)),
                    child: Text(pill, maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 11.5, weight: 600, color: _openInk(context, b.open!))),
                  ),
                ),
              Positioned(
                left: 12,
                top: 110 - 22,
                child: Container(
                  width: 44,
                  height: 44,
                  padding: const EdgeInsets.all(2.5),
                  decoration: BoxDecoration(color: look.card, shape: BoxShape.circle),
                  child: ClipOval(child: _Logo(b: b, size: 39, round: true, tint: tint, ink: ink)),
                ),
              ),
            ],
          ),
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(12, 6, 12, 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _nameLine(context, b, size: 15.5),
              if (b.what.isNotEmpty) Text(b.what, maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 13, color: t.muted)),
            ],
          ),
        ),
      ],
    );
    return SizedBox(
      // Wider as the words grow, so a name still fits.
      width: wide,
      child: Container(
        clipBehavior: Clip.antiAlias,
        // Calm: a hairline ring, no shadow.
        decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(18), border: Border.all(color: look.line)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Semantics(
              button: b.onTap != null,
              label: b.said,
              excludeSemantics: true,
              onTap: b.onTap,
              child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: b.onTap, child: body),
            ),
            const Spacer(),
            // How far and Delivers, the action at their end.
            Padding(
              // Room round the action for a finger (TapArea's 48), inside the card's edge.
              padding: EdgeInsets.fromLTRB(12, 0, b.action == null ? 12 : 8, b.action == null ? 12 : 8),
              child: Row(
                children: [
                  Expanded(
                    // Said with the card above; a tap opens it too.
                    child: GestureDetector(
                      behavior: HitTestBehavior.opaque,
                      excludeFromSemantics: true,
                      onTap: b.onTap,
                      child: ExcludeSemantics(
                        child: Text.rich(
                          TextSpan(
                            children: [
                              for (final (i, (icon, words)) in meta.indexed) ...[
                                if (i > 0) const TextSpan(text: '   '),
                                WidgetSpan(alignment: PlaceholderAlignment.middle, child: Padding(padding: const EdgeInsets.only(right: 3), child: TkIcon(icon, size: 12, stroke: 2, color: t.muted))),
                                TextSpan(text: words),
                              ],
                            ],
                          ),
                          style: tkText(size: 12.5, color: t.muted),
                        ),
                      ),
                    ),
                  ),
                  ?b.action,
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// The state's words in the open look: Open now in green, else grey.
Widget _stateLine(BuildContext context, FindBiz b, String words) =>
    Text(words, style: tkText(size: 14, weight: 600, lineHeight: 1.45, color: b.open == true ? TkLook.of(context).accent : TkTheme.tokens(context).muted));

/// A cover with no photo: a soft ground of the business's own colour and
/// its category's icon.
class _SoftCover extends StatelessWidget {
  const _SoftCover({required this.b});
  final FindBiz b;

  @override
  Widget build(BuildContext context) {
    final (tint, ink) = tkFaceTint(context, b.name);
    final ground = TkLook.of(context).card;
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(begin: Alignment.topLeft, end: Alignment.bottomRight, colors: [tint, Color.lerp(tint, ground, 0.55)!]),
      ),
      child: Center(child: Opacity(opacity: 0.6, child: TkIcon(findCategoryIcon(b.category), size: 44, stroke: 1.5, color: ink))),
    );
  }
}

/// A logo: the photo, else (round) its initials or (square) its category's
/// icon on its own colour.
class _Logo extends StatelessWidget {
  const _Logo({required this.b, required this.size, required this.round, required this.tint, required this.ink});
  final FindBiz b;
  final double size;
  final bool round;
  final Color tint, ink;

  @override
  Widget build(BuildContext context) {
    final none = Container(
      width: size,
      height: size,
      color: tint,
      alignment: Alignment.center,
      child: round
          ? Text(tkInitials(b.name), maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: size * 0.34, weight: 600, color: ink))
          : TkIcon(findCategoryIcon(b.category), size: size * 0.46, stroke: 1.8, color: ink),
    );
    final logo = b.logo;
    if (logo == null) return none;
    return Image(
      image: logo,
      width: size,
      height: size,
      fit: BoxFit.cover,
      gaplessPlayback: true,
      excludeFromSemantics: true,
      errorBuilder: (_, _, _) => none,
      frameBuilder: (_, child, frame, sync) => sync || frame != null ? child : none,
    );
  }
}

/// One row: a rounded-square logo, the name with the shield, what it sells
/// and where, then Open now (green) or when it opens (amber) and
/// Delivers; its action at the end.
class FindRow extends StatelessWidget {
  const FindRow({super.key, required this.b});
  final FindBiz b;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (tint, ink) = tkFaceTint(context, b.name);
    final line = [b.what, b.area].where((s) => s.isNotEmpty).join(' · ');
    final page = TkOpen.on(context);
    // In the open look "1.2 km away" is never broken over two lines.
    final rest = [if (b.distance.isNotEmpty) (page ? b.distance.replaceAll(' ', '\u00a0') : b.distance), if (b.delivers) 'Delivers', if (b.more.isNotEmpty) b.more];
    final open = b.open == null ? '' : (b.open! ? ['Open now', b.hours].where((s) => s.isNotEmpty).join(' · ') : (b.hours.isEmpty ? 'Closed now' : b.hours));
    // At large text the action goes under the words, so the name keeps
    // its room.
    final large = MediaQuery.textScalerOf(context).scale(10) > 14;
    final under = b.action != null && large;
    // The open look: the words in line with the chats' and the orders'.
    final side = page ? 20.0 : 16.0;
    final past = page ? 90.0 : 80.0;
    final body = Padding(
      padding: EdgeInsets.fromLTRB(side, page ? 15 : 10, 0, page ? 15 : 10),
      child: Row(
        children: [
          if (page) ClipOval(child: _Logo(b: b, size: 54, round: true, tint: tint, ink: ink)) else ClipRRect(borderRadius: BorderRadius.circular(14), child: _Logo(b: b, size: 52, round: false, tint: tint, ink: ink)),
          SizedBox(width: page ? 16 : 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (page) _nameLine(context, b, size: 16.5, weight: 550) else _nameLine(context, b),
                if (line.isNotEmpty) Text(line, maxLines: page && large ? 4 : 1, overflow: TextOverflow.ellipsis, softWrap: page && large, style: tkText(size: page ? 14 : 13.5, lineHeight: page ? 1.45 : 1.55, color: t.muted)),
                if (open.isNotEmpty || rest.isNotEmpty)
                  Text.rich(
                    TextSpan(
                      children: [
                        if (open.isNotEmpty) TextSpan(text: open, style: page ? tkText(size: 14, weight: 600, lineHeight: 1.45, color: b.open! ? look.accent : t.muted) : tkText(size: 12.5, weight: 600, color: _openInk(context, b.open!))),
                        if (rest.isNotEmpty) TextSpan(text: '${open.isNotEmpty ? ' · ' : ''}${rest.join(' · ')}'),
                      ],
                    ),
                    maxLines: page && large ? 6 : 2,
                    overflow: TextOverflow.ellipsis,
                    style: tkText(size: page ? 14 : 12.5, lineHeight: page ? 1.45 : 1.55, color: t.muted),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
    final main = Semantics(
      button: b.onTap != null,
      label: b.said,
      excludeSemantics: true,
      onTap: b.onTap,
      child: TkPress(onTap: b.onTap, scale: 0.99, child: ColoredBox(color: look.ground.withValues(alpha: 0), child: body)),
    );
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: under
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(padding: EdgeInsets.only(right: side), child: main),
                Padding(padding: EdgeInsets.fromLTRB(past, 0, side, page ? 16 : 10), child: Align(alignment: Alignment.centerLeft, child: b.action)),
              ],
            )
          : Row(
              children: [
                Expanded(child: main),
                if (b.action != null) ...[const SizedBox(width: 10), b.action!],
                SizedBox(width: side),
              ],
            ),
    );
  }
}

/// Nothing to show: the grey glass, the words, and what can be done.
class FindEmpty extends StatelessWidget {
  const FindEmpty({super.key, required this.words, this.title, this.actions = const []});
  final String? title;
  final String words;
  final List<Widget> actions;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    return Semantics(
      container: true,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(28, 36, 28, 24),
        child: Column(
          children: [
            if (!open) ...[TkIcon('b-search', size: 30, stroke: 1.6, color: TkLook.of(context).icon), const SizedBox(height: 12)],
            if (title != null) ...[
              Text(title!, textAlign: TextAlign.center, style: open ? tkOpenType(title!, size: 24, color: t.text) : tkText(size: 16, weight: 600, color: t.text)),
              SizedBox(height: open ? 7 : 4),
            ],
            Text(words, textAlign: TextAlign.center, style: tkText(size: open ? 16 : 14, lineHeight: 1.45, color: t.muted)),
            for (final a in actions) ...[const SizedBox(height: 12), a],
          ],
        ),
      ),
    );
  }
}

/// The page's last line.
class FindFoot extends StatelessWidget {
  const FindFoot({super.key});

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(16, 18, 16, 8),
    child: Text('Businesses choose to be found here.', textAlign: TextAlign.center, style: tkHint(TkTheme.tokens(context))),
  );
}

/// Rows one under another, a hairline under the words.
class FindRows extends StatelessWidget {
  const FindRows({super.key, required this.items});
  final List<FindBiz> items;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, b) in items.indexed) ...[
          if (i > 0) Container(height: 1, margin: TkOpen.on(context) ? const EdgeInsets.only(left: 90, right: 20) : const EdgeInsets.only(left: 80, right: 16), color: look.line),
          FindRow(key: ValueKey('find ${b.id}'), b: b),
        ],
      ],
    );
  }
}

/// Where a find page looks (Find a business's area chip): near our own
/// business (its area), anywhere, or an area by name.
@immutable
class FindWhere {
  const FindWhere.near() : area = null, anywhere = false;
  const FindWhere.anywhere() : area = null, anywhere = true;
  const FindWhere.inArea(String this.area) : anywhere = false;

  /// The area by name; null for near or anywhere.
  final String? area;
  final bool anywhere;

  bool get near => area == null && !anywhere;

  /// Whether this is [name], in any case.
  bool isArea(String name) => area != null && area!.toLowerCase() == name.toLowerCase();

  @override
  bool operator ==(Object other) => other is FindWhere && other.anywhere == anywhere && other.area?.toLowerCase() == area?.toLowerCase();

  @override
  int get hashCode => Object.hash(anywhere, area?.toLowerCase());
}

/// "Find businesses in": where to look, the one on now ticked; null when
/// put away. A search box narrows the areas (and offers what is typed as
/// an area of its own); then Near my business ([own], left out when we
/// have none), Anywhere in Nigeria, the [recent] areas chosen, and the
/// busy areas ([busy]: each with how many businesses, read as the sheet
/// opens; left out when it cannot be read).
Future<FindWhere?> pickFindArea(
  BuildContext context, {
  required FindWhere now,
  required String own,
  List<String> recent = const [],
  required Future<List<(String, int)>> busy,
}) => showTkSheet<FindWhere>(context, (context) => TkAppLook(child: FindAreaSheet(now: now, own: own, recent: recent, busy: busy)));

/// pickFindArea's sheet.
class FindAreaSheet extends StatefulWidget {
  const FindAreaSheet({super.key, required this.now, required this.own, required this.recent, required this.busy});
  final FindWhere now;
  final String own;
  final List<String> recent;
  final Future<List<(String, int)>> busy;

  @override
  State<FindAreaSheet> createState() => _FindAreaSheetState();
}

class _FindAreaSheetState extends State<FindAreaSheet> {
  final _q = TextEditingController();
  List<(String, int)>? _busy;

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
    widget.busy.then((b) {
      if (mounted) setState(() => _busy = b);
    }, onError: (Object _) {
      // Not read: the sheet has no busy areas this time.
      if (mounted) setState(() => _busy = const []);
    });
  }

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  Widget _row(String title, String sub, String icon, FindWhere where, {String? said}) {
    final on = widget.now == where;
    return Semantics(
      selected: on,
      child: TkListRow(
        title: title,
        sub: sub,
        icon: icon,
        semanticsLabel: said,
        // Large text wraps the words, never cuts them.
        titleLines: 2,
        subLines: 2,
        chevron: false,
        trailing: TkTick(on),
        onTap: () => Navigator.of(context).pop(where),
      ),
    );
  }

  String _count(int n) => n == 1 ? '1 business' : '$n businesses';

  @override
  Widget build(BuildContext context) {
    final typed = _q.text.trim();
    final recent = [for (final a in widget.recent) if (choiceMatches(a, typed)) a];
    final busy = [
      for (final (a, n) in _busy ?? const <(String, int)>[])
        if (choiceMatches(a, typed) && !widget.recent.any((r) => r.toLowerCase() == a.toLowerCase())) (a, n),
    ];
    // What is typed, as an area of its own, when no area listed is it.
    final own = widget.own.trim();
    final listed = [...widget.recent, for (final (a, _) in _busy ?? const <(String, int)>[]) a];
    final typedRow = typed.isNotEmpty && !listed.any((a) => a.toLowerCase() == typed.toLowerCase());
    return TkSheet(
      title: 'Find businesses in',
      body: ListView(
        padding: const EdgeInsets.fromLTRB(14, 0, 14, 16),
        children: [
          TkSearchBox(controller: _q, hint: 'Search an area or town', margin: const EdgeInsets.only(bottom: 4)),
          if (typed.isEmpty)
            TkSection(
              children: [
                if (own.isNotEmpty) _row('Near my business', own, 'b-pin', const FindWhere.near(), said: 'Near my business, $own'),
                _row('Anywhere in Nigeria', 'For suppliers who deliver far', 'b-globe', const FindWhere.anywhere()),
              ],
            ),
          if (typedRow) TkSection(children: [_row(typed, '', 'b-search', FindWhere.inArea(typed), said: 'Look in $typed')]),
          if (recent.isNotEmpty) TkSection(title: 'Recent', children: [for (final a in recent) _row(a, '', 'b-clock', FindWhere.inArea(a))]),
          if (busy.isNotEmpty)
            TkSection(title: 'Busy areas', children: [for (final (a, n) in busy) _row(a, _count(n), 'b-pin', FindWhere.inArea(a), said: '$a, ${_count(n)}')]),
          if (_busy == null && typed.isEmpty) const Padding(padding: EdgeInsets.only(top: 12), child: TkSkeleton(rows: 3, label: 'Finding busy areas…')),
        ],
      ),
    );
  }
}
