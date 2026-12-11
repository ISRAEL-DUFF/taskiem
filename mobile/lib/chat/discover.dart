// Discover on You (docs/spec/taskiem-for-everyone.md §10; "As built: stage
// 3, Discover"): businesses a person can find, apart from Explore (which is
// businesses finding businesses), drawn as Find a business is
// (find_look.dart). One search by name or what they want, the area a chip
// in it (its box in a sheet), the category chips (`GET
// /v1/discover/categories`: Filters for several at once, `kit/filters.dart`,
// and Clear); then the results (`POST /v1/discover/search` with
// `categories`, 20 a page by `offset`, Show more through the same
// filters): the first as cards (Near you when the server says how far),
// the rest as rows, each with
// its photo, name, category, area, open now and **Chat**. A business's
// profile (`GET /v1/discover/{business}`): its photos, hours, address and
// map link, what it says of itself, **Their shop**, **Book** and **Chat**
// (the person's chat, or one started with `from: "discover"`, then the
// tool), and **Report this business**. Searching too fast (429) is said in
// the server's words. Near me is not here yet: the app has no way to ask
// for the phone's place.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/filters.dart';
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/sheet.dart';
import '../screens/chat_link.dart' show hoursLines;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'door.dart' show BusinessFace, photoUrl;
import 'explore.dart' show categoryLook;
import 'find_look.dart';
import 'my_chat.dart';
import 'people_cards.dart' show shareWithPeople;

/// The reasons a business is reported for in Discover, in the web's words
/// (web/src/lib/discover.ts DISCOVER_REPORT_REASONS).
const discoverReportReasons = [
  ('scam', 'They are trying to cheat people'),
  ('impersonation', 'They are pretending to be someone else'),
  ('prohibited', 'They sell something not allowed'),
  ('offensive', 'Rude or offensive'),
  ('other', 'Something else'),
];

/// The furthest a search pages (the server's `offset` is 0 to 200).
const discoverMaxOffset = 200;

/// "Open now" or "Closed now" (web/src/lib/discover.ts openNow).
String openNowWords(bool open) => open ? 'Open now' : 'Closed now';

/// How far away: "800 m away", "2.4 km away", "15 km away" (the web's
/// kmWords).
String kmWords(double? km) {
  if (km == null || !km.isFinite || km < 0) return '';
  if (km < 1) {
    final m = ((km * 1000) / 100).round() * 100;
    return '${m < 100 ? 100 : m} m away';
  }
  if (km < 10) return '${km.toStringAsFixed(1)} km away';
  return '${km.round()} km away';
}

/// A result's line under its name: "Food and drinks · Yaba · 2.4 km away".
String resultLine(DiscoverResult r) => [r.categoryName, r.area, kmWords(r.km)].where((x) => x.isNotEmpty).join(' · ');

/// A result's hours line under its name, without the open or closed words
/// its status already says at the row's end ("Open now, closes at 18:00"
/// under, "Open now" at the end: "Closes at 18:00"), so the line fits.
String hoursAfterMark(String line, bool open) {
  final mark = openNowWords(open);
  if (!line.startsWith(mark)) return line;
  final rest = line.substring(mark.length).replaceFirst(RegExp(r'^[,.;]?\s*'), '');
  return rest.isEmpty ? line : '${rest[0].toUpperCase()}${rest.substring(1)}';
}

/// Several categories' names in words: "Food and drinks", "Food and
/// drinks or Fashion", "Food and drinks, Fashion or Beauty", and past three
/// "Food and drinks, Fashion or 2 more" (the web's categoriesWords).
String categoriesWords(List<String> names) {
  if (names.isEmpty) return '';
  if (names.length == 1) return names.first;
  if (names.length <= 3) return '${names.sublist(0, names.length - 1).join(', ')} or ${names.last}';
  return '${names.take(2).join(', ')} or ${names.length - 2} more';
}

/// The empty list's title: nothing in Discover at all, or nothing for this
/// search (the web's nothingTitle).
String nothingTitle({String q = '', String area = '', List<String> categoryNames = const []}) =>
    q.trim().isEmpty && area.trim().isEmpty && categoryNames.isEmpty ? 'No businesses in Discover yet' : 'No businesses found';

/// What the person searched, for the empty list (the web's nothingFound);
/// with nothing asked, that no business is listed yet, and why.
String nothingFound({String q = '', String area = '', List<String> categoryNames = const []}) {
  final what = [
    if (q.trim().isNotEmpty) ' for “${q.trim()}”',
    if (categoryNames.isNotEmpty) ' in ${categoriesWords(categoryNames)}',
    if (area.trim().isNotEmpty) ' in ${area.trim()}',
  ].join();
  return what.isNotEmpty
      ? 'No business found$what. Try other words, fewer filters or another area. Only businesses that chose to be found are listed.'
      : 'No business is listed in Discover yet. Businesses show here once they choose to be found, in Explore or in Discover.';
}

/// A refused search, profile or report in a person's words (the web's
/// discoverProblem); else the server's.
String discoverProblem(Object e, String what) {
  if (e is ApiError) {
    if (e.status == 429) {
      return what == 'report' ? 'You have sent a lot of reports. Please wait a while before you send another.' : 'You are searching too fast. Wait a moment and try again.';
    }
    if (e.status == 404 && what != 'search') return 'This business is not in Discover any more.';
    if (e.status == 403) return 'Discover is for people signed in to their own account.';
  }
  return sayFailure(e);
}

/// The Discover tab on You.
class DiscoverTab extends StatefulWidget {
  const DiscoverTab({super.key, required this.auth, required this.onOpenChat, this.back = false});
  final Auth auth;
  final OpenMyChat onOpenChat;

  /// Pushed over a business's home (a link to /you/discover), not a tab.
  final bool back;

  @override
  State<DiscoverTab> createState() => _DiscoverTabState();
}

class _DiscoverTabState extends State<DiscoverTab> {
  final _q = TextEditingController();
  final _area = TextEditingController();
  List<DiscoverCategoriesResponseCategoriesItem> _categories = const [];

  /// The categories chosen in Filters (none is every one).
  Set<String> _cats = const {};
  List<DiscoverResult>? _results;
  bool _more = false;
  bool _loadingMore = false;

  /// How many results the server gave, the next page's offset.
  int _got = 0;
  String? _error;
  Timer? _wait;

  /// Each search's number: an answer to an older one is let go.
  int _asked = 0;
  String _was = '';

  /// The search the results are of: Show more pages through it, whatever
  /// has been typed since.
  DiscoverSearchRequest? _shown;

  @override
  void initState() {
    super.initState();
    _q.addListener(_typed);
    _area.addListener(_typed);
    unawaited(_loadCategories());
    unawaited(_search());
  }

  @override
  void dispose() {
    _wait?.cancel();
    _q.dispose();
    _area.dispose();
    super.dispose();
  }

  Future<void> _loadCategories() async {
    try {
      final r = await widget.auth.api.discoverCategories();
      if (mounted) setState(() => _categories = r.categories);
    } on Object {
      // No chips; the search still finds by words and area.
    }
  }

  String get _shape => '${_q.text.trim()}|${_area.text.trim()}|${_chosen.join(',')}';

  /// The categories chosen, in the list's order.
  List<String> get _chosen => [
    for (final c in _categories)
      if (_cats.contains(c.key)) c.key,
    // Chosen before the list came (none yet), kept.
    for (final k in _cats)
      if (!_categories.any((c) => c.key == k)) k,
  ];

  String _nameOf(String key) => _categories.where((c) => c.key == key).firstOrNull?.name ?? key;

  void _typed() {
    if (_shape == _was) return;
    _wait?.cancel();
    _wait = Timer(const Duration(milliseconds: 400), _search);
  }

  /// The search as typed now: only what was given.
  DiscoverSearchRequest _request() {
    final q = _q.text.trim(), area = _area.text.trim();
    final cats = _chosen;
    return DiscoverSearchRequest(q: q.isEmpty ? null : q, area: area.isEmpty ? null : area, categories: cats.isEmpty ? null : cats);
  }

  Future<void> _search() async {
    _wait?.cancel();
    _was = _shape;
    final n = ++_asked;
    final ask = _request();
    // A page of the search before is let go with it.
    setState(() => (_error = null, _loadingMore = false));
    try {
      final r = await widget.auth.api.discoverSearch(body: ask);
      if (!mounted || n != _asked) return;
      setState(() => (_results = r.results, _more = r.more, _got = r.results.length, _shown = ask));
    } on Object catch (e) {
      if (!mounted || n != _asked) return;
      // Nothing of the search before stays to page through.
      setState(() => (_error = discoverProblem(e, 'search'), _results = null, _more = false, _shown = null));
    }
  }

  Future<void> _next() async {
    final have = _results, ask = _shown;
    if (have == null || ask == null || _loadingMore || _got > discoverMaxOffset) return;
    final n = _asked;
    setState(() => _loadingMore = true);
    try {
      final r = await widget.auth.api.discoverSearch(
        body: DiscoverSearchRequest(q: ask.q, area: ask.area, categories: ask.categories, offset: _got),
      );
      if (!mounted || n != _asked) return;
      final seen = {for (final x in have) x.business};
      setState(() {
        _results = [...have, ...r.results.where((x) => !seen.contains(x.business))];
        _got = _got + r.results.length;
        _more = r.more && _got <= discoverMaxOffset;
      });
    } on Object catch (e) {
      if (mounted && n == _asked) showTkToast(context, discoverProblem(e, 'search'), error: true);
    } finally {
      // Always, so Show more can be pressed again; a newer search has
      // already let it go.
      if (mounted && n == _asked) setState(() => _loadingMore = false);
    }
  }

  /// The empty list's title and words: what the shown search asked for.
  (String, String) _nothing() {
    final ask = _shown;
    final names = [for (final k in ask?.categories ?? const <String>[]) _nameOf(k)];
    final q = ask?.q ?? '', area = ask?.area ?? '';
    return (nothingTitle(q: q, area: area, categoryNames: names), nothingFound(q: q, area: area, categoryNames: names));
  }

  /// The categories chosen now: searched at once.
  void _choose(Set<String> cats) {
    setState(() => _cats = cats);
    unawaited(_search());
  }

  Future<void> _openFilters() async {
    final picked = await pickFilters(
      context,
      choices: [for (final c in _categories) (key: c.key, name: c.name, count: null)],
      chosen: _cats,
      look: categoryLook,
    );
    if (picked != null && mounted) _choose(picked);
  }

  /// Clear: the words, the area and the filters, all at once.
  void _clear() {
    _wait?.cancel();
    _q.removeListener(_typed);
    _area.removeListener(_typed);
    _q.clear();
    _area.clear();
    _q.addListener(_typed);
    _area.addListener(_typed);
    _choose(const {});
  }

  Future<void> _chat(DiscoverResult r) =>
      chatWithBusiness(context, widget.auth, widget.onOpenChat, business: r.business, from: 'discover');

  void _profile(DiscoverResult r) =>
      tkPush<void>(context, DiscoverProfileScreen(auth: widget.auth, business: r.business, name: r.name, onOpenChat: widget.onOpenChat));

  /// The area: its box in a sheet, searched as it is typed.
  Future<void> _pickArea() => showTkSheet<void>(
    context,
    (sheet) => TkAppLook(
      child: TkFormSheet(
        title: 'Area',
        action: 'Show businesses',
        onAction: () => Navigator.of(sheet).maybePop(),
        second: _area.text.trim().isEmpty ? null : 'Anywhere',
        onSecond: () {
          _area.clear();
          Navigator.of(sheet).maybePop();
        },
        children: [TkSearchBox(controller: _area, hint: 'Area (Yaba, Lekki…)', margin: EdgeInsets.zero)],
      ),
    ),
  );

  /// A category chip: on or off (All: none).
  void _pick(String? key) {
    if (key == null) return _choose(const {});
    _choose(_cats.contains(key) ? ({..._cats}..remove(key)) : {..._cats, key});
  }

  /// A result as the find pages draw it, with Chat at its end.
  FindBiz _biz(DiscoverResult r) {
    final url = photoUrl(r.photo, width: 160);
    final hours = r.line.isEmpty ? '' : hoursAfterMark(r.line, r.openNow);
    return FindBiz(
      id: r.business,
      name: r.name,
      what: r.categoryName,
      area: r.area,
      category: r.category,
      logo: url == null ? null : NetworkImage(url),
      // No hours: nothing said of open or closed.
      open: r.line.isEmpty ? null : r.openNow,
      hours: hours == r.line ? '' : hours,
      distance: kmWords(r.km),
      // Chat in green words: the page's rows have no filled buttons.
      action: r.canChat ? TkTextButton(label: 'Chat', semantics: 'Chat with ${r.name}', onTap: () => _chat(r)) : null,
      onTap: () => _profile(r),
    );
  }

  @override
  Widget build(BuildContext context) {
    final results = _results;
    final area = _area.text.trim();
    final asked = _cats.isNotEmpty || _q.text.trim().isNotEmpty || area.isNotEmpty;
    // The first few as cards (those with a distance, near the area, when
    // the server says how far), the rest as rows; each business once.
    final all = [for (final r in results ?? const <DiscoverResult>[]) _biz(r)];
    final near = all.where((b) => b.distance.isNotEmpty).toList();
    final cards = (near.isNotEmpty ? near : all).take(6).toList();
    final rows = findOnce([cards, all], (b) => b.id)[1];
    return FindPage(
      title: 'Discover',
      back: widget.back,
      backLabel: 'Back',
      onRefresh: _search,
      search: FindSearch(
        controller: _q,
        label: 'Search by name or what you want',
        area: area,
        onArea: _pickArea,
      ),
      children: [
        FindChips(
          categories: [for (final c in _categories) (c.key, c.name)],
          on: _cats,
          onPick: _pick,
          onFilters: _categories.isEmpty ? null : _openFilters,
          onClear: asked ? _clear : null,
        ),
        if (_error != null) Padding(padding: const EdgeInsets.fromLTRB(16, 8, 16, 0), child: Semantics(liveRegion: true, child: TkErrorBox(_error!))),
        if (results == null && _error == null) const Padding(padding: EdgeInsets.symmetric(horizontal: 16), child: TkSkeleton(rows: 4, label: 'Finding businesses…')),
        if (results != null && results.isEmpty && _error == null) FindEmpty(title: _nothing().$1, words: _nothing().$2),
        if (cards.isNotEmpty) ...[
          FindSectionHead(title: near.isNotEmpty ? 'Near you' : (area.isNotEmpty ? 'In $area' : 'On Taskiem')),
          FindCarousel(label: 'Businesses to look at first', items: cards),
        ],
        if (rows.isNotEmpty) ...[
          const FindSectionHead(title: 'More businesses'),
          FindRows(items: rows),
        ],
        // The next page on a tap (its races handled in _next), drawn as the
        // app's own (TkLoadMore's small button).
        if (results != null && _more)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 8),
            child: Center(child: TkTextButton(label: _loadingMore ? 'Loading…' : 'Show more businesses', onTap: _loadingMore ? null : _next)),
          ),
        if (results != null) const FindFoot(),
      ],
    );
  }
}

/// A business's profile in Discover.
class DiscoverProfileScreen extends StatefulWidget {
  const DiscoverProfileScreen({super.key, required this.auth, required this.business, this.name, required this.onOpenChat});
  final Auth auth;
  final String business;

  /// Its name, for the head while the profile is read.
  final String? name;
  final OpenMyChat onOpenChat;

  @override
  State<DiscoverProfileScreen> createState() => _DiscoverProfileScreenState();
}

class _DiscoverProfileScreenState extends State<DiscoverProfileScreen> {
  DiscoverProfile? _p;
  String? _error;
  bool _gone = false;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final p = await widget.auth.api.discoverProfile(business: widget.business);
      if (mounted) setState(() => (_p = p, _error = null, _gone = false));
    } on Object catch (e) {
      // Gone from Discover: said on its own card, nothing of it kept.
      final gone = e is ApiError && e.status == 404;
      if (mounted) setState(() => (_error = discoverProblem(e, 'profile'), _gone = gone, _p = gone ? null : _p));
    }
  }

  /// Chat, or the chat then a tool (`shop`, `book`).
  Future<void> _chat({String? tool}) async {
    final p = _p;
    if (p == null || _busy) return;
    setState(() => _busy = true);
    await chatWithBusiness(context, widget.auth, widget.onOpenChat, business: p.business, chat: p.chat, from: 'discover', tool: tool);
    if (!mounted) return;
    setState(() => _busy = false);
    // The chat it has now, for the next press.
    unawaited(_load());
  }

  /// Their shop's page on the web, in the browser tab.
  void _visit(String url) {
    final u = Uri.tryParse(url);
    if (u == null) return;
    unawaited(openOrSay(context, () => openInBrowser(u), 'Their page didn’t open. Try again.'));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = _p;
    final hours = hoursLines(p?.hours);
    final note = p?.hours['note'];
    final canChat = p != null && (p.canChat || (p.chat ?? '').isNotEmpty);
    final photos = p?.photos.where((x) => photoUrl(x.urls, width: 480) != null).toList() ?? const <DiscoverPhoto>[];
    return TkScreen(
      title: p?.name ?? widget.name ?? 'Discover',
      backLabel: 'Back to Discover',
      onRefresh: _load,
      children: [
        if (_gone)
          TkPanel(
            children: [
              TkEmpty(
                icon: 'search',
                title: 'Not in Discover',
                line: _error,
                action: TkSmallButton(label: 'Back to Discover', onPressed: () => Navigator.of(context).maybePop()),
              ),
            ],
          )
        else if (_error != null)
          TkErrorBox(_error!),
        if (p == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the business…'),
        if (p != null) ...[
          TkTopCard(
            padding: const EdgeInsets.fromLTRB(18, 22, 18, 18),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Center(child: BusinessFace(name: p.name, urls: p.photo?.urls, size: 72, letterSize: 26)),
                const SizedBox(height: 12),
                Semantics(header: true, child: Text(p.name, textAlign: TextAlign.center, style: tkDisplay(size: 22, lineHeight: 1.2, letterSpacing: -0.6, color: t.text))),
                if ((p.tagline ?? '').isNotEmpty)
                  Padding(padding: const EdgeInsets.only(top: 4), child: Text(p.tagline!, textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))),
                // No category or area: no line.
                if (p.categoryName.isNotEmpty || (p.area ?? '').isNotEmpty)
                  Padding(
                    padding: const EdgeInsets.only(top: 4),
                    child: Text([p.categoryName, p.area ?? ''].where((x) => x.isNotEmpty).join(' · '), textAlign: TextAlign.center, style: tkText(size: 13, color: t.muted)),
                  ),
                // Open or closed, and when, only for a business with hours.
                if (p.line.isNotEmpty) ...[
                  const SizedBox(height: 10),
                  // A state in words, not a pill.
                  Text(openNowWords(p.openNow), textAlign: TextAlign.center, style: tkText(size: 13.5, weight: 500, color: t.muted)),
                  Padding(padding: const EdgeInsets.only(top: 6), child: Text(p.line, textAlign: TextAlign.center, style: tkText(size: 13, color: t.muted))),
                ],
                const SizedBox(height: 16),
                // The page's one filled button, Chat; Their shop, Book and
                // sharing a link as green words under it.
                if (canChat) ...[
                  Semantics(
                    label: 'Chat with ${p.name}',
                    button: true,
                    excludeSemantics: true,
                    child: TkCta(label: _busy ? 'Opening…' : 'Chat', icon: 'b-chat', onTap: _busy ? null : () => _chat()),
                  ),
                  // Shared into a chat with a person (people-chatting §10.1):
                  // their card, opened live; Chat starts their own chat.
                  Wrap(
                    alignment: WrapAlignment.center,
                    spacing: 8,
                    children: [
                      if (p.hasShop) TkTextButton(label: 'Their shop', onTap: _busy ? null : () => _chat(tool: 'shop')),
                      if (p.hasBook) TkTextButton(label: 'Book', onTap: _busy ? null : () => _chat(tool: 'book')),
                      TkTextButton(
                        label: 'Share with someone',
                        semantics: 'Share ${p.name} with someone',
                        onTap: () => shareWithPeople(context, widget.auth, SendPeopleMessageRequestCard(type: 'business', businessId: widget.business), what: p.name),
                      ),
                    ],
                  ),
                ] else ...[
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      '${p.name} is not taking chats in Taskiem right now.${(p.shop ?? '').isNotEmpty ? ' You can still visit their page.' : ''}',
                      textAlign: TextAlign.center,
                      style: tkText(size: 14, color: t.muted),
                    ),
                  ),
                  if ((p.shop ?? '').isNotEmpty) ...[
                    const SizedBox(height: 10),
                    Center(child: TkTextButton(label: 'Visit their page', onTap: () => _visit(p.shop!))),
                  ],
                ],
              ],
            ),
          ),
          if (photos.isNotEmpty) _Photos(photos: photos, name: p.name),
          if (hours.isNotEmpty && p.line.isNotEmpty)
            TkSection(
              title: 'Opening hours',

              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final (day, line) in hours)
                        Padding(
                          padding: const EdgeInsets.symmetric(vertical: 2),
                          child: Row(
                            children: [
                              SizedBox(width: 56, child: Text(day, style: tkText(size: 14, color: t.muted))),
                              Expanded(child: Text(line, style: tkText(size: 14, color: t.text).copyWith(fontFeatures: tkTabular))),
                            ],
                          ),
                        ),
                      if (note is String && note.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(note, style: tkText(size: 13, color: t.muted))),
                    ],
                  ),
                ),
              ],
            ),
          if ((p.address ?? '').isNotEmpty || (p.mapLink ?? '').isNotEmpty || (canChat && (p.shop ?? '').isNotEmpty))
            TkSection(
              title: 'Where they are',
              inset: 56,
              children: [
                if ((p.address ?? '').isNotEmpty) TkListRow(title: p.address!, icon: 'b-pin', square: look.orange, semanticsLabel: 'Address: ${p.address}'),
                if ((p.mapLink ?? '').isNotEmpty)
                  TkListRow(
                    title: 'Open in your map',
                    icon: 'b-route',
                    square: look.blue,
                    onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(p.mapLink!)), 'The map didn’t open. Try again.'),
                  ),
                // Their page, when the chat's buttons above don't say it.
                if (canChat && (p.shop ?? '').isNotEmpty) TkListRow(title: 'Visit their page', icon: 'b-store', square: look.teal, onTap: () => _visit(p.shop!)),
              ],
            ),
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: 'Report ${p.name}',
                icon: 'b-alert',
                square: look.red,
                onTap: () => showTkSheet<void>(context, (_) => DiscoverReportSheet(auth: widget.auth, business: p.business, name: p.name)),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

/// A business's photos, across, each with its caption read out.
class _Photos extends StatelessWidget {
  const _Photos({required this.photos, required this.name});
  final List<DiscoverPhoto> photos;
  final String name;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return SizedBox(
      height: 168,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        itemCount: photos.length,
        separatorBuilder: (_, _) => const SizedBox(width: 10),
        itemBuilder: (context, i) {
          final p = photos[i];
          return Semantics(
            image: true,
            label: (p.caption ?? '').isNotEmpty ? p.caption : 'Photo ${i + 1} of $name',
            child: ClipRRect(
              borderRadius: BorderRadius.circular(16),
              child: Image.network(
                photoUrl(p.urls, width: 480)!,
                width: 220,
                height: 168,
                fit: BoxFit.cover,
                excludeFromSemantics: true,
                errorBuilder: (_, _, _) => Container(width: 220, height: 168, color: t.tkSoft),
              ),
            ),
          );
        },
      ),
    );
  }
}

/// Report this business (§10, §15): why, and a note.
class DiscoverReportSheet extends StatefulWidget {
  const DiscoverReportSheet({super.key, required this.auth, required this.business, required this.name});
  final Auth auth;
  final String business;
  final String name;

  @override
  State<DiscoverReportSheet> createState() => _DiscoverReportSheetState();
}

class _DiscoverReportSheetState extends State<DiscoverReportSheet> {
  String? _reason;
  bool _busy = false;
  String? _error;
  String? _done;
  final _note = TextEditingController();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final r = _reason;
    if (r == null) return setState(() => _error = 'Choose why you are reporting them.');
    setState(() => (_busy = true, _error = null));
    try {
      final note = _note.text.trim();
      final out = await widget.auth.api.discoverReport(business: widget.business, body: DiscoverReportRequest(reason: r, note: note.isEmpty ? null : note));
      if (mounted) setState(() => _done = out.words);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = discoverProblem(e, 'report'), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    if (_done != null) {
      return TkAppLook(
        child: TkSheet(
          title: 'Report sent',
          body: TkFormBody(children: [Semantics(liveRegion: true, child: Text(_done!, style: tkText(size: 15, color: t.text)))]),
          footer: TkCta(label: 'Done', onTap: () => Navigator.of(context).maybePop()),
        ),
      );
    }
    return TkAppLook(
      child: TkSheet(
        title: 'Report ${widget.name}',
        crumb: 'Taskiem’s moderators look at every report',
        footer: TkCta(label: _busy ? 'Sending…' : 'Send report', danger: true, onTap: _busy ? null : _send),
        body: TkFormBody(
          children: [
            TkFormGroup(
              title: 'Why',
              children: [
                for (final (k, words) in discoverReportReasons)
                  TkChoiceRow(control: TkRadio(checked: _reason == k), label: Text(words, style: tkText(size: 15, color: t.text)), onTap: () => setState(() => _reason = k)),
              ],
            ),
            TkFormGroup(children: [TkKitField(label: 'What happened', hint: 'Optional', child: TkTextBox(controller: _note, lines: 3, max: 500))]),
            if (_error != null) TkErrorBox(_error!),
          ],
        ),
      ),
    );
  }
}
