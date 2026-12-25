// The market's parts (docs/spec/mobile-app-look.md, "The market"; the
// founder's drawing of 12 December 2026): a product or a service as a
// card (its square photo, or a soft tile with its first letter; Few left
// and a service's length on the photo; the name, a line, the price, who
// sells it and how far), the cards in a row that scrolls sideways or two
// across in a grid, the segmented switch over a page's lists (Products,
// Services, Businesses), and a service's day strip. The screens give the
// words (the price as naira, the free time in Lagos time); the parts only
// draw them.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'look.dart' show tkTabular;
import 'mobile.dart' show tkWordsWide;
import 'open.dart' show TkOpen, tkOpenAmount, tkOpenEdge;
import 'shop_art.dart' show ShopArtTile, shopArt, shopTint;
import 'stars.dart';
import 'tap_area.dart';

/// A service's length on its photo: "45 min", "4 h", "1 h 30 min", "1 day".
String tkLengthWords(int? minutes) {
  if (minutes == null || minutes <= 0) return '';
  if (minutes >= 1440) {
    final d = minutes ~/ 1440;
    return d == 1 ? '1 day' : '$d days';
  }
  if (minutes < 60) return '$minutes min';
  final h = minutes ~/ 60, m = minutes % 60;
  return m == 0 ? '$h h' : '$h h $m min';
}

/// One product or service as a card shows it. The screen gives the words:
/// [price] already in naira (null: "Price on request"), [free] the next
/// free time ("Free today 15:30"), [where] how far ("1.2 km") or "Comes to
/// you".
class TkMarketTile {
  const TkMarketTile({
    required this.id,
    required this.name,
    this.line = '',
    this.price,
    this.image,
    this.fewLeft = false,
    this.minutes,
    this.free = '',
    required this.business,
    this.where = '',
    this.checked = false,
    this.ratingAvg,
    this.ratingCount,
    this.onTap,
  });
  final String id;
  final String name;

  /// The first line of its description (a product's).
  final String line;
  final String? price;
  final ImageProvider? image;
  final bool fewLeft;

  /// A service's length (its pill on the photo).
  final int? minutes;
  final String free;
  final String business;
  final String where;

  /// The business proved who it is: a shield after its name.
  final bool checked;

  /// Stars, only once 3 or more people rated it.
  final double? ratingAvg;
  final int? ratingCount;
  final VoidCallback? onTap;

  bool get stars => ratingAvg != null && (ratingCount ?? 0) >= 3;

  /// The card's one label: its name, price, business, how far, and Few
  /// left or the free time.
  String get said => [
    name,
    price ?? 'Price on request',
    if (minutes != null && minutes! > 0) tkLengthWords(minutes).replaceAll(' h', ' hours').replaceFirst('1 hours', '1 hour'),
    if (stars) '${ratingAvg!.toStringAsFixed(1)} stars from $ratingCount ratings',
    [business, if (checked) 'checked'].join(', '),
    where,
    if (fewLeft) 'Few left',
    free,
  ].where((s) => s.isNotEmpty).join('. ');
}

/// An item's photo: square, rounded; none (or not loaded), a plain soft
/// tile with the name's first letter, never empty. Pills over its bottom:
/// [left] at the start (Few left), [right] at the end (a service's length).
class TkItemPhoto extends StatelessWidget {
  const TkItemPhoto({super.key, required this.name, this.image, this.radius = 14, this.left, this.right, this.letterSize, this.square = true});

  /// Square (a card's); false fills the room it is given (a page's top).
  final bool square;
  final String name;
  final ImageProvider? image;
  final double radius;
  final String? left;
  final String? right;
  final double? letterSize;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final letter = name.trim().isEmpty ? '?' : name.trim().characters.first.toUpperCase();
    final open = TkOpen.on(context);
    // The open look: food it knows is drawn; anything else its letter on a
    // tint of its own, as the shop draws them.
    final art = open ? shopArt(name) : null;
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final none = LayoutBuilder(
      builder: (context, box) => open
          ? ColoredBox(
              color: art == null ? shopTint(context, name) : (dark ? art.dark : art.light),
              child: Center(
                child: art != null
                    ? ShopArtTile(art, side: box.biggest.shortestSide)
                    : Text(letter, textScaler: TextScaler.noScaling, style: tkText(size: letterSize ?? box.biggest.shortestSide * 0.4, weight: 600, color: t.text.withValues(alpha: 0.5))),
              ),
            )
          : ColoredBox(
        color: look.soft,
        child: Center(
          child: Text(
            letter,
            textScaler: TextScaler.noScaling,
            style: tkText(size: letterSize ?? (box.maxWidth.isFinite ? box.maxWidth * 0.3 : 40), weight: 600, color: t.muted),
          ),
        ),
      ),
    );
    final img = image;
    Widget pill(String words, {required bool few}) => Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(color: look.card.withValues(alpha: 0.94), borderRadius: BorderRadius.circular(999)),
      child: Text(
        words,
        maxLines: 1,
        softWrap: false,
        style: tkText(size: 11.5, weight: 600, color: few ? look.orangeInk : t.text),
      ),
    );
    return ExcludeSemantics(
      child: _Shape(
        square: square,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(radius),
          child: Stack(
            fit: StackFit.expand,
            children: [
              if (img == null)
                none
              else
                Image(
                  image: img,
                  fit: BoxFit.cover,
                  gaplessPlayback: true,
                  excludeFromSemantics: true,
                  errorBuilder: (_, _, _) => none,
                  frameBuilder: (_, child, frame, sync) => sync || frame != null ? child : none,
                ),
              if (left != null) Positioned(left: 8, bottom: 8, child: pill(left!, few: true)),
              if (right != null) Positioned(right: 8, bottom: 8, child: pill(right!, few: false)),
            ],
          ),
        ),
      ),
    );
  }
}

class _Shape extends StatelessWidget {
  const _Shape({required this.square, required this.child});
  final bool square;
  final Widget child;

  @override
  Widget build(BuildContext context) => square ? AspectRatio(aspectRatio: 1, child: child) : SizedBox.expand(child: child);
}

/// A product's card: photo, name, its line, the price, who sells it.
class TkProductCard extends StatelessWidget {
  const TkProductCard({super.key, required this.tile, this.width});
  final TkMarketTile tile;

  /// Its width in a row; none, as wide as it is given (the grid).
  final double? width;

  @override
  Widget build(BuildContext context) => _MarketCard(tile: tile, width: width, service: false);
}

/// A service's card: photo with its length, name, when it is next free
/// (green), the price, who does it.
class TkServiceCard extends StatelessWidget {
  const TkServiceCard({super.key, required this.tile, this.width});
  final TkMarketTile tile;
  final double? width;

  @override
  Widget build(BuildContext context) => _MarketCard(tile: tile, width: width, service: true);
}

class _MarketCard extends StatelessWidget {
  const _MarketCard({required this.tile, required this.width, required this.service});
  final TkMarketTile tile;
  final double? width;
  final bool service;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final x = tile;
    final length = service ? tkLengthWords(x.minutes) : '';
    // The open look (docs/spec/mobile-app-look.md, "The open look"): the
    // picture large and round-cornered with nothing over it; Few left and a
    // service's length among the words.
    final open = TkOpen.on(context);
    final under = service ? x.free : x.line;
    final small = open ? 13.5 : 12.5;
    final body = LayoutBuilder(
      builder: (context, box) {
        final cardWidth = box.maxWidth.isFinite ? box.maxWidth : 150.0;
        // How far, on a line of its own at large text and where it needs more
        // than half the card ("Comes to you"): whole, never cut.
        final farUnder = open && x.where.isNotEmpty && (MediaQuery.textScalerOf(context).scale(10) > 12 || tkWordsWide(context, ' · ${x.where}', tkText(size: small)) > cardWidth * 0.55);
        return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        TkItemPhoto(name: x.name, image: x.image, radius: open ? 22 : 14, left: x.fewLeft && !open ? 'Few left' : null, right: length.isEmpty || open ? null : length),
        SizedBox(height: open ? 11 : 8),
        Text(x.name, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: open ? 16 : 14.5, weight: open ? 550 : 500, lineHeight: 1.25, color: t.text)),
        if (under.isNotEmpty)
          Text(
            under,
            maxLines: 1,
            softWrap: false,
            overflow: open ? TextOverflow.ellipsis : TextOverflow.fade,
            style: service ? tkText(size: small, weight: 600, lineHeight: open ? 1.45 : 1.55, color: look.accent) : tkText(size: small, lineHeight: open ? 1.45 : 1.55, color: t.muted),
          ),
        if (open && x.fewLeft) Text('Few left', style: tkText(size: small, weight: 600, lineHeight: 1.45, color: look.orangeInk)),
        const SizedBox(height: 3),
        // The price whole: it wraps before it is ever cut.
        if (open)
          Wrap(
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (x.price != null) Text(x.price!, style: tkOpenAmount(size: 17, weight: 700, color: t.text)) else Text('Price on request', style: tkText(size: 14.5, weight: 500, color: t.muted)),
              if (length.isNotEmpty) Text(' · $length', style: tkText(size: small, lineHeight: 1.45, color: t.muted)),
            ],
          )
        else if (x.price != null)
          Text(x.price!, style: tkText(size: 15.5, weight: 700, color: t.text).copyWith(fontFeatures: tkTabular))
        else
          Text('Price on request', style: tkText(size: 13.5, weight: 500, color: t.muted)),
        if (x.stars) ...[
          const SizedBox(height: 2),
          TkRatingLine(avg: x.ratingAvg!, count: x.ratingCount!),
        ],
        const SizedBox(height: 2),
        Row(
          children: [
            Flexible(child: Text(x.business, maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: small, color: t.muted))),
            if (x.checked) Padding(padding: const EdgeInsets.only(left: 3), child: TkIcon('b-shield', size: 12, stroke: 2, color: look.accent)),
            if (x.where.isNotEmpty && !farUnder)
              // How far keeps its room; a long business name gives way first.
              ConstrainedBox(
                constraints: BoxConstraints(maxWidth: cardWidth * 0.55),
                child: Text(' · ${x.where}', maxLines: 1, softWrap: false, overflow: TextOverflow.ellipsis, style: tkText(size: small, color: t.muted)),
              ),
          ],
        ),
        if (farUnder) Text(x.where, style: tkText(size: small, color: t.muted)),
      ],
    );
      },
    );
    final card = Semantics(
      button: x.onTap != null,
      label: x.said,
      excludeSemantics: true,
      onTap: x.onTap,
      child: TkPress(onTap: x.onTap, scale: 0.98, child: ColoredBox(color: look.ground.withValues(alpha: 0), child: body)),
    );
    final w = width;
    if (w == null) return card;
    // Wider as the words grow, so a name still has room.
    return SizedBox(width: w * (MediaQuery.textScalerOf(context).scale(10) / 10).clamp(1.0, 1.35), child: card);
  }
}

/// Cards in a row that scrolls sideways, about 150 wide, the tops lined up.
class TkMarketRail extends StatelessWidget {
  const TkMarketRail({super.key, required this.label, required this.tiles, this.service = false});
  final String label;
  final List<TkMarketTile> tiles;
  final bool service;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: label,
    explicitChildNodes: true,
    child: SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      padding: TkOpen.on(context) ? const EdgeInsets.fromLTRB(20, 2, 20, 10) : const EdgeInsets.fromLTRB(16, 4, 16, 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final (i, x) in tiles.indexed) ...[
            if (i > 0) SizedBox(width: TkOpen.on(context) ? 14 : 12),
            service ? TkServiceCard(key: ValueKey('tile ${x.id}'), tile: x, width: TkOpen.on(context) ? 156 : 150) : TkProductCard(key: ValueKey('tile ${x.id}'), tile: x, width: TkOpen.on(context) ? 156 : 150),
          ],
        ],
      ),
    ),
  );
}

/// Cards two across, 16 from the page's edges and 12 apart; each row's
/// tops lined up.
class TkProductGrid extends StatelessWidget {
  const TkProductGrid({super.key, required this.label, required this.tiles, this.service = false});
  final String label;
  final List<TkMarketTile> tiles;
  final bool service;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: label,
    explicitChildNodes: true,
    child: Padding(
      padding: TkOpen.on(context) ? const EdgeInsets.fromLTRB(20, 4, 20, 8) : const EdgeInsets.fromLTRB(16, 4, 16, 8),
      child: LayoutBuilder(
        builder: (context, box) {
          final open = TkOpen.on(context);
          final gap = open ? 14.0 : 12.0;
          final w = (box.maxWidth - gap) / 2;
          Widget card(TkMarketTile x) => SizedBox(
            width: w,
            child: service ? TkServiceCard(key: ValueKey('tile ${x.id}'), tile: x) : TkProductCard(key: ValueKey('tile ${x.id}'), tile: x),
          );
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (var i = 0; i < tiles.length; i += 2) ...[
                if (i > 0) SizedBox(height: open ? 28 : 18),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [card(tiles[i]), SizedBox(width: gap), if (i + 1 < tiles.length) card(tiles[i + 1]) else SizedBox(width: w)],
                ),
              ],
            ],
          );
        },
      ),
    ),
  );
}

/// The segmented switch over a page's lists (Products, Services,
/// Businesses): a soft track, the one chosen a raised pill on it.
class TkSegments<T> extends StatelessWidget {
  const TkSegments({super.key, required this.label, required this.segments, required this.on, required this.onPick, this.padding = const EdgeInsets.fromLTRB(16, 2, 16, 8), this.icons = const {}});
  final String label;
  final List<(T, String)> segments;

  /// An icon before a segment's words, by its value (Pickup's bag,
  /// Delivery's bike): grey, in the accent on the one chosen.
  final Map<T, String> icons;
  final T on;
  final ValueChanged<T> onPick;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final open = TkOpen.on(context);
    Color ink(T v) => v == on ? (open ? t.primaryText : t.text) : t.muted;
    return Padding(
      padding: padding,
      child: Semantics(
        container: true,
        label: label,
        explicitChildNodes: true,
        child: Container(
          padding: const EdgeInsets.all(3),
          decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(999)),
          child: Row(
            children: [
              for (final (v, words) in segments)
                Expanded(
                  child: TapArea(
                    child: Semantics(
                      button: true,
                      selected: v == on,
                      label: words,
                      excludeSemantics: true,
                      onTap: () => onPick(v),
                      child: GestureDetector(
                        behavior: HitTestBehavior.opaque,
                        onTap: () => onPick(v),
                        child: Container(
                          constraints: BoxConstraints(minHeight: open ? 44 : 36),
                          alignment: Alignment.center,
                          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 6),
                          decoration: BoxDecoration(
                            color: v == on ? (open ? t.primary : look.card) : look.soft.withValues(alpha: 0),
                            borderRadius: BorderRadius.circular(999),
                            border: v == on && !open ? Border.all(color: look.line) : null,
                          ),
                          // Large text: smaller to fit, never cut.
                          child: FittedBox(
                            fit: BoxFit.scaleDown,
                            child: Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                if (icons[v] != null) ...[
                                  TkIcon(icons[v]!, size: 18, color: open ? ink(v) : v == on ? look.accent : t.muted),
                                  const SizedBox(width: 7),
                                ],
                                Text(
                                  words,
                                  maxLines: 1,
                                  softWrap: false,
                                  style: tkText(size: open ? 15.5 : 14, weight: v == on ? 600 : 500, color: ink(v)),
                                ),
                              ],
                            ),
                          ),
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

/// One day of a [TkDayStrip]: its key (a date), its two lines ("Mon",
/// "14"), what a screen reader hears ("Monday 14 December"), and whether
/// it has a free time.
typedef TkDay = ({String key, String top, String number, String said, bool free});

/// A service's days across, scrolling sideways: a day with a free time
/// can be chosen (the one chosen pine), the others quiet and off.
class TkDayStrip extends StatelessWidget {
  const TkDayStrip({super.key, required this.days, required this.on, required this.onPick, this.label = 'Days', this.plain = false});

  /// The open look, on a sheet: no line round each day, only the one chosen
  /// filled (moving a booking).
  final bool plain;
  final List<TkDay> days;
  final String? on;
  final ValueChanged<String> onPick;
  final String label;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final open = TkOpen.on(context);
    final months = plain && days.isNotEmpty && days.first.key.substring(0, 7) != days.last.key.substring(0, 7);
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: open ? const EdgeInsets.fromLTRB(20, 2, 20, 12) : const EdgeInsets.fromLTRB(16, 2, 16, 10),
        child: Row(
          children: [
            for (final (i, d) in days.indexed) ...[
              if (i > 0) SizedBox(width: open ? 10 : 8),
              Semantics(
                button: true,
                selected: d.key == on,
                enabled: d.free,
                label: d.said,
                hint: d.free ? null : 'No free time',
                excludeSemantics: true,
                onTap: d.free ? () => onPick(d.key) : null,
                child: TkPress(
                  onTap: d.free ? () => onPick(d.key) : null,
                  scale: 0.95,
                  child: Container(
                    constraints: BoxConstraints(minWidth: open ? 60 : 56, minHeight: open ? 68 : 60),
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                    // The open look: a line round each, the one chosen filled.
                    decoration: open
                        ? BoxDecoration(
                            color: d.key == on ? t.primary : null,
                            border: plain ? null : Border.all(color: d.key == on ? t.primary : tkOpenEdge(context).withValues(alpha: d.free ? 1 : 0.5), width: 1.4, strokeAlign: BorderSide.strokeAlignInside),
                            borderRadius: BorderRadius.circular(17),
                          )
                        : BoxDecoration(color: d.key == on ? t.primary : look.soft, borderRadius: BorderRadius.circular(14)),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(
                          // Days over more than one month say which.
                          months ? '${d.top} ${d.said.split(' ').last}' : d.top,
                          style: tkText(size: plain ? 13.5 : 13, weight: plain ? 400 : 500, color: d.key == on ? t.primaryText : (d.free ? (plain ? t.muted : t.text) : t.muted.withValues(alpha: 0.6))),
                        ),
                        Text(
                          d.number,
                          style: tkText(size: plain ? 21 : 17, weight: plain ? 700 : 600, color: d.key == on ? t.primaryText : (d.free ? t.text : t.muted.withValues(alpha: 0.6))),
                        ),
                      ],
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

/// One chip of a [TkChipRow]: its icon (none: words alone), its words,
/// whether it is on, what a screen reader hears, and its tap.
typedef TkChipItem = ({String? icon, String words, bool on, String? said, VoidCallback? onTap});

/// Chips across that each do their own thing (Sort, Filters, Open now),
/// scrolling sideways, as the find pages' category chips: soft, the ones
/// on tinted green.
class TkChipRow extends StatelessWidget {
  const TkChipRow({super.key, required this.label, required this.items, this.padding = const EdgeInsets.fromLTRB(16, 2, 16, 8)});
  final String label;
  final List<TkChipItem> items;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: padding,
        child: Row(
          children: [
            for (final (i, c) in items.indexed) ...[
              if (i > 0) const SizedBox(width: 8),
              TapArea(
                child: Semantics(
                  button: true,
                  selected: c.on,
                  label: c.said ?? c.words,
                  excludeSemantics: true,
                  onTap: c.onTap,
                  child: TkPress(
                    onTap: c.onTap,
                    scale: 0.95,
                    child: Container(
                      constraints: const BoxConstraints(minHeight: 34),
                      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
                      decoration: BoxDecoration(color: c.on ? look.chipOn : look.soft, borderRadius: BorderRadius.circular(999)),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          if (c.icon != null) ...[TkIcon(c.icon!, size: 16, stroke: 1.9, color: c.on ? look.chipOnInk : look.icon), const SizedBox(width: 6)],
                          Text(c.words, style: tkText(size: 14, weight: c.on ? 600 : 500, color: c.on ? look.chipOnInk : look.icon)),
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

/// One chip that opens a choice of a few (Place: Lekki shop ▾), on its
/// own line over a page's other chips: soft, the words and a caret after
/// them, pressed in 48 px (TapArea); the screen opens `pickOneOf` from [onTap].
class TkPickChip extends StatelessWidget {
  const TkPickChip({super.key, required this.words, required this.onTap, this.said, this.padding = const EdgeInsets.fromLTRB(16, 0, 16, 4)});

  /// What it shows ("Place: Lekki shop").
  final String words;

  /// What a screen reader hears ("Place: Lekki shop. Change the place").
  final String? said;
  final VoidCallback? onTap;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Padding(
      padding: padding,
      child: Align(
        alignment: Alignment.centerLeft,
        child: TapArea(
          child: Semantics(
            button: true,
            label: said ?? words,
            excludeSemantics: true,
            onTap: onTap,
            child: TkPress(
              onTap: onTap,
              scale: 0.95,
              child: Container(
                constraints: const BoxConstraints(minHeight: 34),
                padding: const EdgeInsets.fromLTRB(14, 4, 10, 4),
                decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(999)),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Flexible(child: Text(words, maxLines: 2, style: tkText(size: 14, weight: 600, color: look.icon))),
                    const SizedBox(width: 4),
                    TkIcon('b-caret', size: 16, stroke: 2.2, color: look.icon),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
