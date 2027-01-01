// A business's page (docs/spec/mobile-app-look.md, "A business's page";
// the founder's drawing of 11 December 2026), one page for both ways in:
// Discover on You (`DiscoverProfileScreen`, discover.dart) and Find a
// business in a business's Chats (`ExploreBizScreen`, explore.dart). Each
// fills a [BizPage] from its own data and gives its own filled button
// (Chat; Connect, Requested, Message, Accept), the words under it, and its
// round buttons (Their shop, Book, Share); the page draws the rest alike:
//
// - the top: the face, the name (a small green shield when trusted),
//   "category · area", what they say of themselves, and one state line
//   ("Open now · Closes 18:00");
// - the button, then one row of round buttons (`TkRoundActions`);
// - the photos straight after;
// - Find a business only: For businesses (what they sell as pills, where
//   they deliver, how many businesses they are linked with);
// - Opening hours as one row that opens the week (`TkHoursRow`);
// - Where they are (the address, Open in your map, Visit their page);
// - Report.
//
// A row whose data is missing is left out, never shown empty.

import 'package:flutter/widgets.dart';

import '../kit/filters.dart' show TkPills;
import '../kit/hours.dart';
import '../kit/icon.dart';
import '../kit/look.dart' show TkTopCard, tkFaceTint, tkTabular;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes;
import '../kit/page.dart';
import '../kit/round_actions.dart';
import '../theme/look.dart';
import '../theme/theme.dart';

/// One of a business's photos: its picture (null while it comes), and what
/// a screen reader hears.
class BizPhoto {
  const BizPhoto({this.image, required this.label});
  final ImageProvider? image;
  final String label;
}

/// A business as its page shows it, filled by each screen from its data.
class BizPage {
  const BizPage({
    required this.name,
    required this.face,
    this.trusted = false,
    this.what = '',
    this.tagline = '',
    this.line = '',
    this.openNow = false,
    this.hours,
    this.photos = const [],
    this.sells = const [],
    this.delivers = '',
    this.linked = '',
    this.address = '',
    this.mapLink = '',
    this.visit = '',
  });
  final String name;

  /// Its photo or initials, 76 across.
  final Widget face;

  /// Trusted on Taskiem: a small green shield after the name.
  final bool trusted;

  /// "Food and drinks · Yaba".
  final String what;

  /// What it says of itself ("Menus, flyers and banners").
  final String tagline;

  /// The server's hours line ("Open now, closes at 18:00"), whether it is
  /// open, and its hours; "" and null for a business that keeps none.
  final String line;
  final bool openNow;
  final Map<String, dynamic>? hours;
  final List<BizPhoto> photos;

  /// For businesses (Find a business): what it sells (pills), where it
  /// delivers ("By bike · Yaba, Surulere"), how many it is linked with.
  final List<String> sells;
  final String delivers;
  final String linked;

  /// Where it is, its map, and its page on the web to visit ("" for none).
  final String address;
  final String mapLink;
  final String visit;

  bool get forBusinesses => sells.isNotEmpty || delivers.isNotEmpty || linked.isNotEmpty;
}

/// The page, from [page]; [status] (a failure, Loading) above it, or in
/// its place while there is none.
class BizPageView extends StatelessWidget {
  const BizPageView({
    super.key,
    required this.title,
    required this.backLabel,
    this.page,
    this.status = const [],
    this.button,
    this.under,
    this.over,
    this.actions = const [],
    this.app,
    this.onMap,
    this.onVisit,
    this.onReport,
    this.onRefresh,
  });

  /// The head's title while there is no page yet.
  final String title;
  final String backLabel;
  final BizPage? page;
  final List<Widget> status;

  /// The filled button (Chat, Connect…), and what goes under it (Withdraw,
  /// Not now, why there is no Chat).
  final Widget? button;
  final Widget? under;

  /// The open look: over the button, or in its place (They asked to link
  /// with you; You asked to link, with Withdraw).
  final Widget? over;

  /// The round buttons under it (Their shop, Book, Share), those that apply.
  final List<TkRoundAction> actions;

  /// Its app for the Taskiem chat, a row under them.
  final Widget? app;
  final VoidCallback? onMap;
  final VoidCallback? onVisit;
  final VoidCallback? onReport;
  final Future<void> Function()? onRefresh;

  @override
  Widget build(BuildContext context) {
    final p = page;
    return TkPageScreen(
      // The open look: the name is the page's own, large under the head.
      title: p != null && TkOpen.on(context) ? '' : p?.name ?? title,
      backLabel: backLabel,
      onRefresh: onRefresh,
      children: [
        ...status,
        if (p != null) ..._parts(context, p),
      ],
    );
  }

  /// The open look (docs/spec/mobile-app-look.md, "The open look"): the
  /// name large beside its face, the button, then what else in one row over
  /// a line.
  Widget _top(BuildContext context, BizPage p) {
    final button = this.button, under = this.under;
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (mark, rest) = tkHoursState(p.line, p.openNow);
    final quiet = tkText(size: 15, lineHeight: 1.45, color: t.muted);
    // Beside the face (76 and its gap) and the page's sides: a name whose
    // longest word is wider still is written smaller, not broken.
    final large = MediaQuery.textScalerOf(context).scale(10) > 15;
    final room = MediaQuery.sizeOf(context).width - 40 - (large ? 0 : 92) - (p.trusted ? 24 : 0);
    var size = 30.0;
    while (size > 14 && tkWordsWide(context, p.name, tkOpenType(p.name, size: size), word: true) > room) {
      size -= 1;
    }
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Semantics(
          header: true,
          label: p.trusted ? '${p.name}, trusted on Taskiem' : null,
          child: Text.rich(
            TextSpan(
              text: p.name,
              children: [
                if (p.trusted)
                  WidgetSpan(
                    alignment: PlaceholderAlignment.middle,
                    child: Padding(padding: const EdgeInsets.only(left: 7), child: ExcludeSemantics(child: TkIcon('b-shield', size: 19, stroke: 2, color: look.accent))),
                  ),
              ],
            ),
            style: tkOpenType(p.name, size: size, lineHeight: 1.12, color: t.text),
          ),
        ),
        const SizedBox(height: 5),
        if (p.what.isNotEmpty) Text(p.what, style: quiet),
        // Open or closed now, and when that changes.
        if (p.line.isNotEmpty)
          Text.rich(
            TextSpan(
              children: [
                TextSpan(text: mark, style: p.openNow ? TextStyle(fontWeight: FontWeight.w600, color: look.accent) : null),
                if (rest.isNotEmpty) TextSpan(text: ' · $rest'),
              ],
            ),
            style: quiet.copyWith(fontFeatures: tkTabular),
          ),
      ],
    );
    final face = SizedBox(width: 76, height: 76, child: p.face);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (large) ...[Align(alignment: Alignment.centerLeft, child: face), const SizedBox(height: 14), words] else Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [Expanded(child: words), const SizedBox(width: 16), face],
              ),
              if (p.tagline.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 14), child: Text(p.tagline, style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
              ?over,
              if (button != null) ...[const SizedBox(height: 18), button],
              if (under != null) Padding(padding: const EdgeInsets.only(top: 14), child: under),
            ],
          ),
        ),
        if (actions.isNotEmpty) ...[const SizedBox(height: 14), TkRoundActions(items: actions), const SizedBox(height: 14), const TkOpenLine()],
        if (app != null) ...[app!, const TkOpenLine()],
      ],
    );
  }

  List<Widget> _parts(BuildContext context, BizPage p) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (mark, rest) = tkHoursState(p.line, p.openNow);
    final hasHours = TkHoursRow.shows(p.hours, p.line);
    final open = TkOpen.on(context);
    return [
      if (open) _top(context, p) else TkTopCard(
        padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Center(child: SizedBox(width: 76, height: 76, child: p.face)),
            const SizedBox(height: 12),
            Semantics(
              header: true,
              label: p.trusted ? '${p.name}, trusted on Taskiem' : null,
              child: Text.rich(
                TextSpan(
                  text: p.name,
                  children: [
                    if (p.trusted)
                      WidgetSpan(
                        alignment: PlaceholderAlignment.middle,
                        child: Padding(
                          padding: const EdgeInsets.only(left: 6),
                          child: ExcludeSemantics(child: TkIcon('b-shield', size: 18, stroke: 2, color: TkLook.of(context).accent)),
                        ),
                      ),
                  ],
                ),
                textAlign: TextAlign.center,
                style: tkDisplay(size: 22, lineHeight: 1.2, letterSpacing: -0.4, color: t.text),
              ),
            ),
            if (p.what.isNotEmpty)
              Padding(padding: const EdgeInsets.only(top: 3), child: Text(p.what, textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.35, color: t.muted))),
            if (p.tagline.isNotEmpty)
              Padding(padding: const EdgeInsets.only(top: 6), child: Text(p.tagline, textAlign: TextAlign.center, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted))),
            // Open or closed now, and when that changes: one line, only for
            // a business with hours.
            if (p.line.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 6),
                child: Text.rich(
                  TextSpan(
                    children: [
                      TextSpan(text: mark, style: p.openNow ? tkText(size: 13.5, weight: 600, lineHeight: 1.35, color: look.accent) : null),
                      if (rest.isNotEmpty) TextSpan(text: ' · $rest'),
                    ],
                  ),
                  textAlign: TextAlign.center,
                  style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted).copyWith(fontFeatures: tkTabular),
                ),
              ),
            if (button != null) ...[const SizedBox(height: 16), button!],
            if (under != null) Padding(padding: const EdgeInsets.only(top: 6), child: Center(child: under!)),
            if (actions.isNotEmpty) ...[const SizedBox(height: 12), TkRoundActions(items: actions)],
          ],
        ),
      ),
      if (p.photos.isNotEmpty) _Photos(photos: p.photos),
      if (p.forBusinesses)
        TkSection(
          title: 'For businesses',
          inset: open ? 56 : 66,
          children: [
            // The open look: in words, as every row; pills in the calm one.
            if (p.sells.isNotEmpty && open)
              TkListRow(title: 'What they sell', titleLines: 2, sub: p.sells.join(', '), subLines: 6, icon: 'b-tag', chevron: false)
            else if (p.sells.isNotEmpty)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  const TkListRow(title: 'What they sell', titleLines: 2, icon: 'b-tag', chevron: false),
                  Padding(
                    padding: const EdgeInsets.only(left: 54, bottom: 12),
                    child: TkPills(words: p.sells, label: 'What they sell: ${p.sells.join(', ')}'),
                  ),
                ],
              ),
            if (p.delivers.isNotEmpty) TkListRow(title: 'Delivers', titleLines: 2, sub: p.delivers, subLines: 3, icon: 'b-truck', chevron: false),
            if (p.linked.isNotEmpty) TkListRow(title: p.linked, icon: 'b-people', chevron: false, titleLines: 2),
          ],
        ),
      if (hasHours) TkSection(title: 'Opening hours', children: [TkHoursRow(hours: p.hours, line: p.line, openNow: p.openNow)]),
      if (p.address.isNotEmpty || (p.mapLink.isNotEmpty && onMap != null) || (p.visit.isNotEmpty && onVisit != null))
        TkSection(
          title: 'Where they are',
          inset: open ? 56 : 66,
          children: [
            if (p.address.isNotEmpty) TkListRow(title: p.address, titleLines: 3, icon: 'b-pin', semanticsLabel: 'Address: ${p.address}'),
            if (p.mapLink.isNotEmpty && onMap != null) TkListRow(title: 'Open in your map', titleLines: 2, icon: 'b-route', square: look.blue, chevron: open, trailing: open ? const TkGoes() : null, onTap: onMap),
            if (p.visit.isNotEmpty && onVisit != null) TkListRow(title: 'Visit their page', titleLines: 2, icon: 'b-store', square: look.teal, chevron: open, trailing: open ? const TkGoes() : null, onTap: onVisit),
          ],
        ),
      if (onReport != null) TkSection(children: [TkListRow(title: 'Report ${p.name}', titleLines: 2, icon: 'b-alert', square: look.red, danger: open, onTap: onReport)]),
    ];
  }
}

/// A business's photos, across, each with its caption read out.
class _Photos extends StatelessWidget {
  const _Photos({required this.photos});
  final List<BizPhoto> photos;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    final wide = open ? 250.0 : 200.0, tall = open ? 176.0 : 150.0;
    return SizedBox(
      height: tall,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        clipBehavior: Clip.none,
        itemCount: photos.length,
        padding: EdgeInsets.symmetric(horizontal: open ? 4 : 0),
        separatorBuilder: (_, _) => SizedBox(width: open ? 14 : 8),
        itemBuilder: (context, i) {
          final p = photos[i];
          // While it comes: the open look's a tint of its own, with a picture's
          // icon.
          final (tint, ink) = tkFaceTint(context, p.label);
          final soft = Container(
            width: wide,
            height: tall,
            color: open ? tint : t.tkSoft,
            alignment: Alignment.center,
            child: open ? TkIcon('b-image', size: 32, stroke: 1.6, color: ink.withValues(alpha: 0.5)) : null,
          );
          return Semantics(
            image: true,
            label: p.label,
            child: ClipRRect(
              borderRadius: BorderRadius.circular(open ? 22 : 14),
              child: p.image == null
                  ? soft
                  : Image(image: p.image!, width: wide, height: tall, fit: BoxFit.cover, excludeFromSemantics: true, gaplessPlayback: true, errorBuilder: (_, _, _) => soft),
            ),
          );
        },
      ),
    );
  }
}
