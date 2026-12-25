// Discover (You) and Find a business (a business's Chats) drawn alike
// (docs/spec/mobile-app-look.md, "Discover and Find a business"; the
// founder's drawing of 11 December 2026): the head one row, one search box
// fixed under it with the area inside it past a thin line; then, scrolling,
// the categories in words, Near you as sideways covers, the rest as plain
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
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/open_pages.dart' show TkSheetGroup;
import '../kit/sheet.dart' show TkSheet;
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

/// The page: the head one row (a tab's title at 34, or the back arrow and
/// the title at 24 for a page pushed over another), the search fixed under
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
                padding: EdgeInsets.fromLTRB(back ? 6 : 20, 14 + pad.top, 14, back ? 6 : 8),
                child: Row(
                  children: [
                    if (back) ...[
                      ChatHeadBar.iconButton(backLabel, TkIcon('back', size: 22, color: t.text), onBack ?? () => Navigator.of(context).maybePop()),
                      const SizedBox(width: 4),
                    ],
                    Expanded(
                      // At least a button's height; taller at large text.
                      child: ConstrainedBox(
                        constraints: const BoxConstraints(minHeight: 44),
                        child: Align(
                          alignment: Alignment.centerLeft,
                          heightFactor: 1,
                          child: Semantics(
                            header: true,
                            child: Text(title, maxLines: MediaQuery.textScalerOf(context).scale(10) > 13 ? 2 : 1, overflow: TextOverflow.ellipsis, style: tkOpenType(title, size: back ? 24 : 34, color: t.text)),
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

/// The one search box, the area past a thin line inside it at its end.
class FindSearch extends StatelessWidget {
  const FindSearch({super.key, required this.controller, required this.label, this.hint = 'Search businesses', this.area, this.areaLabel, this.onArea, this.clears = false});
  final TextEditingController controller;

  /// A cross once anything is typed, that empties the box.
  final bool clears;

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
    final a = area;
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 0, 20, 10),
      child: Container(
        constraints: const BoxConstraints(minHeight: 48),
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
            if (clears)
              ListenableBuilder(
                listenable: controller,
                builder: (context, _) => controller.text.isEmpty
                    ? const SizedBox.shrink()
                    : TapArea(
                        child: Semantics(
                          button: true,
                          label: 'Clear the search',
                          excludeSemantics: true,
                          onTap: controller.clear,
                          child: TkPress(
                            onTap: controller.clear,
                            scale: 0.9,
                            child: SizedBox(width: 32, height: 32, child: Center(child: TkIcon('b-x', size: 18, stroke: 2, color: t.text))),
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
                      constraints: const BoxConstraints(minHeight: 32, maxWidth: 148),
                      padding: const EdgeInsets.fromLTRB(13, 5, 8, 5),
                      // Past a thin line, in the box itself.
                      decoration: BoxDecoration(border: Border(left: BorderSide(color: tkOpenEdge(context)))),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          TkIcon('b-pin', size: 16, stroke: 1.9, color: t.text),
                          const SizedBox(width: 4),
                          Flexible(
                            child: Text(a.isEmpty ? 'Area' : a, maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 14.5, weight: 600, color: t.text)),
                          ),
                          const SizedBox(width: 5),
                          TkIcon('b-caret', size: 15, stroke: 1.9, color: t.text),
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

/// The categories in words over a line, scrolling sideways, one under each
/// chosen (All: none is); then Clear (when anything is asked) and Filters
/// (the sheet, several at once).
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
}

/// A section's name, how many it holds after it, what it is about under it,
/// and its See all or Show more in green words.
class FindSectionHead extends StatelessWidget {
  const FindSectionHead({super.key, required this.title, this.sub, this.more, this.moreSaid, this.onMore, this.count});
  final String title;
  final String? sub;
  final int? count;
  final String? more;
  final String? moreSaid;
  final VoidCallback? onMore;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 32, 20, 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Semantics(
                  header: true,
                  child: Text.rich(
                    TextSpan(children: [TextSpan(text: title), if (count != null) TextSpan(text: '\u00a0 $count', style: tkText(size: 20, weight: 500, color: t.muted))]),
                    style: tkOpenType(title, size: 22, lineHeight: 1.25, color: t.text),
                  ),
                ),
                if (sub != null && sub!.isNotEmpty) Text(sub!, style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
              ],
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
                    child: Text(more!, style: tkText(size: 15, weight: 600, color: onMore == null ? t.muted : TkLook.of(context).accent)),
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
Widget _nameLine(BuildContext context, FindBiz b) {
  final t = TkTheme.tokens(context);
  // Large text wraps a name, never cuts it.
  final large = MediaQuery.textScalerOf(context).scale(10) > 14;
  return Row(
    children: [
      Flexible(child: Text(b.name, maxLines: large ? 3 : 1, overflow: TextOverflow.ellipsis, softWrap: large, style: tkText(size: 16.5, weight: 550, color: t.text))),
      if (b.trusted) const _Shield(),
    ],
  );
}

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
      padding: const EdgeInsets.fromLTRB(20, 2, 20, 8),
      // The cards one height, the tallest's.
      child: IntrinsicHeight(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [for (final (i, b) in items.indexed) ...[if (i > 0) const SizedBox(width: 14), FindCard(b: b)]],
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

  @override
  Widget build(BuildContext context) {
    // Wider as the words grow, so a name still fits.
    final wide = width * (MediaQuery.textScalerOf(context).scale(10) / 10).clamp(1.0, 1.35);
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
                            child: ClipOval(child: _Logo(b: b, size: logo - 6, tint: tint, ink: ink)),
                          ),
                        ),
                      ],
                    ),
                  ),
                  const SizedBox(height: 7),
                  _nameLine(context, b),
                  // How far, never cut: the line wraps.
                  if (line.isNotEmpty) Text(line, style: tkText(size: 14, lineHeight: 1.45, color: t.muted)),
                ],
              ),
            ),
          ),
          // No hours to say: what can be done, under the words.
          if (b.pill == null && b.action != null)
            Padding(padding: const EdgeInsets.only(top: 4), child: Align(alignment: Alignment.centerLeft, child: b.action))
          else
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
}

/// The state's words: Open now in green, else grey.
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

/// A logo: the photo, else its initials on its own colour.
class _Logo extends StatelessWidget {
  const _Logo({required this.b, required this.size, required this.tint, required this.ink});
  final FindBiz b;
  final double size;
  final Color tint, ink;

  @override
  Widget build(BuildContext context) {
    final none = Container(
      width: size,
      height: size,
      color: tint,
      alignment: Alignment.center,
      child: Text(tkInitials(b.name), maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: size * 0.34, weight: 600, color: ink)),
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

/// One row: a round logo, the name with the shield, what it sells and
/// where, then Open now (green) or when it opens (grey) and Delivers; its
/// action at the end.
class FindRow extends StatelessWidget {
  const FindRow({super.key, required this.b});
  final FindBiz b;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (tint, ink) = tkFaceTint(context, b.name);
    final line = [b.what, b.area].where((s) => s.isNotEmpty).join(' · ');
    // "1.2 km away" is never broken over two lines.
    final rest = [if (b.distance.isNotEmpty) b.distance.replaceAll(' ', '\u00a0'), if (b.delivers) 'Delivers', if (b.more.isNotEmpty) b.more];
    final open = b.open == null ? '' : (b.open! ? ['Open now', b.hours].where((s) => s.isNotEmpty).join(' · ') : (b.hours.isEmpty ? 'Closed now' : b.hours));
    // At large text the action goes under the words, so the name keeps
    // its room.
    final large = MediaQuery.textScalerOf(context).scale(10) > 14;
    final under = b.action != null && large;
    final lines = large ? 4 : (b.open == null ? 2 : 1);
    // The words in line with the chats' and the orders'.
    const side = 20.0, past = 90.0;
    final body = Padding(
      padding: const EdgeInsets.fromLTRB(side, 15, 0, 15),
      child: Row(
        children: [
          ClipOval(child: _Logo(b: b, size: 54, tint: tint, ink: ink)),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _nameLine(context, b),
                // No hours under it: what they sell and where, on two lines when they need them.
                if (line.isNotEmpty) Text(line, maxLines: lines, overflow: TextOverflow.ellipsis, softWrap: lines > 1, style: tkText(size: 14, lineHeight: 1.45, color: t.muted)),
                if (open.isNotEmpty || rest.isNotEmpty)
                  Text.rich(
                    TextSpan(
                      children: [
                        if (open.isNotEmpty) TextSpan(text: open, style: tkText(size: 14, weight: 600, lineHeight: 1.45, color: b.open! ? look.accent : t.muted)),
                        if (rest.isNotEmpty) TextSpan(text: '${open.isNotEmpty ? ' · ' : ''}${rest.join(' · ')}'),
                      ],
                    ),
                    maxLines: large ? 6 : 2,
                    overflow: TextOverflow.ellipsis,
                    style: tkText(size: 14, lineHeight: 1.45, color: t.muted),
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
                Padding(padding: const EdgeInsets.only(right: side), child: main),
                Padding(padding: const EdgeInsets.fromLTRB(past, 0, side, 16), child: Align(alignment: Alignment.centerLeft, child: b.action)),
              ],
            )
          : Row(
              children: [
                Expanded(child: main),
                if (b.action != null) ...[const SizedBox(width: 10), b.action!],
                const SizedBox(width: side),
              ],
            ),
    );
  }
}

/// Nothing to show: the words, and what can be done; with [mark], its icon
/// on a pale round over them.
class FindEmpty extends StatelessWidget {
  const FindEmpty({super.key, required this.words, this.title, this.actions = const [], this.mark});
  final String? title;
  final String words;
  final List<Widget> actions;
  final String? mark;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(28, 36, 28, 24),
        child: Column(
          children: [
            if (mark != null) ...[
              TkMark(mark!, duo: true, ink: TkLook.of(context).accent, ground: tkMarkGround(context)),
              const SizedBox(height: 18),
            ],
            if (title != null) ...[
              Text(title!, textAlign: TextAlign.center, style: tkOpenType(title!, size: 24, lineHeight: 1.35, color: t.text)),
              const SizedBox(height: 7),
            ],
            Text(words, textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: t.muted)),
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
          if (i > 0) Container(height: 1, margin: const EdgeInsets.only(left: 90, right: 20), color: look.line),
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
}) => showTkOpenSheet<FindWhere>(context, (_) => FindAreaSheet(now: now, own: own, recent: recent, busy: busy));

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
        trailing: TkRoundTick(on),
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
        padding: EdgeInsets.fromLTRB(16, 2, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkSearchBox(controller: _q, hint: 'Search an area or town', margin: const EdgeInsets.fromLTRB(4, 0, 4, 8)),
          if (typed.isEmpty)
            TkPanel(
              inset: 56,
              children: [
                if (own.isNotEmpty) _row('Near my business', own, 'b-pin', const FindWhere.near(), said: 'Near my business, $own'),
                _row('Anywhere in Nigeria', 'For suppliers who deliver far', 'b-globe', const FindWhere.anywhere()),
              ],
            ),
          if (typedRow) TkPanel(inset: 56, children: [_row(typed, '', 'b-search', FindWhere.inArea(typed), said: 'Look in $typed')]),
          if (recent.isNotEmpty) ...[
            const SizedBox(height: 14),
            TkSheetGroup('Recent', children: [for (final a in recent) _row(a, '', 'b-clock', FindWhere.inArea(a))]),
          ],
          if (busy.isNotEmpty) ...[
            const SizedBox(height: 14),
            TkSheetGroup('Busy areas', children: [for (final (a, n) in busy) _row(a, _count(n), 'b-pin', FindWhere.inArea(a), said: '$a, ${_count(n)}')]),
          ],
          if (_busy == null && typed.isEmpty) const Padding(padding: EdgeInsets.only(top: 12), child: TkSkeleton(rows: 3, label: 'Finding busy areas…')),
        ],
      ),
    );
  }
}
