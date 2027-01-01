// Discover on You (docs/spec/taskiem-for-everyone.md §10; "As built: stage
// 3, Discover"): businesses a person can find, apart from Explore (which is
// businesses finding businesses), drawn as Find a business is
// (find_look.dart), with companies' apps for the Taskiem chat beside them
// (discover_apps.dart). One search by name or what they want, the area a chip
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
// the server's words. The market's rows and items carry where the phone is
// (`MarketPlace`, market.dart) once the person opened Discover with no
// area chosen or picked Nearest; the businesses' search does not yet.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/filters.dart';
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/round_actions.dart';
import '../kit/sheet.dart';
import '../theme/theme.dart';
import 'biz_app_share.dart' show addOfferedApp;
import 'biz_apps.dart' show AppsApi;
import 'biz_page.dart';
import 'discover_apps.dart';
import 'door.dart' show BusinessFace, photoUrl;
import 'explore.dart' show categoryLook;
import 'find_look.dart';
import 'market.dart';
import 'my_chat.dart';
import 'people.dart' show PeopleReportFields;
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

/// A result as the find pages draw it, with Chat at its end; a tap opens
/// its profile.
FindBiz discoverBiz(BuildContext context, Auth auth, OpenMyChat onOpenChat, DiscoverResult r) {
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
    trusted: r.checked ?? false,
    // Chat in green words: the page's rows have no filled buttons.
    action: r.canChat
        ? TkInWords(label: 'Chat', semantics: 'Chat with ${r.name}', size: 15, onTap: () => chatWithBusiness(context, auth, onOpenChat, business: r.business, from: 'discover'))
        : null,
    onTap: () => tkPush<void>(context, DiscoverProfileScreen(auth: auth, business: r.business, name: r.name, onOpenChat: onOpenChat)),
  );
}

/// The Discover tab on You.
class DiscoverTab extends StatelessWidget {
  const DiscoverTab({super.key, required this.auth, required this.onOpenChat, this.back = false});
  final Auth auth;
  final OpenMyChat onOpenChat;

  /// Pushed over a business's home (a link to /you/discover), not a tab.
  final bool back;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _DiscoverTabOpen(this));
}

class _DiscoverTabOpen extends StatefulWidget {
  const _DiscoverTabOpen(this.page);
  final DiscoverTab page;

  @override
  State<_DiscoverTabOpen> createState() => _DiscoverTabState();
}

class _DiscoverTabState extends State<_DiscoverTabOpen> {
  DiscoverTab get _page => widget.page;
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

  /// The market's first screen (§10.1) for the area looked in, and the
  /// products for the words typed: the market leads when it has anything.
  DiscoverHome? _home;
  String? _homeArea;
  List<DiscoverMarketEntry>? _found;
  String _foundFor = '';

  /// Companies' apps for the words typed.
  List<DiscoverFoundApp> _apps = const [];
  late final _market = PersonMarket(_page.auth, _page.onOpenChat);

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
      final r = await _page.auth.api.discoverCategories();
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

  /// The market's first screen for [area]; nothing said when it cannot be
  /// read (the businesses still show, as before the market).
  Future<void> _loadHome(String area) async {
    _homeArea = area;
    try {
      // No area chosen: where the person is (asked of the phone once, said
      // nowhere when it cannot be read), for how far and the nearest.
      if (area.isEmpty) await MarketPlace.find();
      if (_homeArea != area) return;
      final h = await _market.home(area);
      if (mounted && _homeArea == area) setState(() => _home = h);
    } on Object {
      if (mounted && _homeArea == area) setState(() => _home = null);
    }
  }

  /// The products for the words typed (a row over the businesses found).
  Future<void> _loadFound(String q, String area) async {
    final key = '$q|$area';
    _foundFor = key;
    if (q.isEmpty) return setState(() => (_found = null, _apps = const []));
    unawaited(_loadApps(key, q));
    try {
      final r = await _market.items(MarketAsk(kind: '', q: q, area: area), 0);
      if (mounted && _foundFor == key) setState(() => _found = r.items);
    } on Object {
      if (mounted && _foundFor == key) setState(() => _found = null);
    }
  }

  Future<void> _loadApps(String key, String q) async {
    var got = const <DiscoverFoundApp>[];
    try {
      got = (await AppsApi(_page.auth).discover(q: q)).apps;
    } on Object {
      // No apps said; the rest of the search still shows.
    }
    if (mounted && _foundFor == key) setState(() => _apps = got);
  }

  /// One was added, or its page put away.
  void _appsChanged() {
    unawaited(_loadHome(_area.text.trim()));
    if (_q.text.trim().isNotEmpty) unawaited(_loadApps(_foundFor, _q.text.trim()));
  }

  void _openApps() => unawaited(tkPush<void>(context, DiscoverAppsPage(auth: _page.auth)).then((_) {
    if (mounted) _appsChanged();
  }));

  Future<void> _search() async {
    _wait?.cancel();
    _was = _shape;
    final n = ++_asked;
    final ask = _request();
    final area = _area.text.trim(), q = _q.text.trim();
    if (_homeArea != area) unawaited(_loadHome(area));
    if (_foundFor != '$q|$area') unawaited(_loadFound(q, area));
    // A page of the search before is let go with it.
    setState(() => (_error = null, _loadingMore = false));
    try {
      final r = await _page.auth.api.discoverSearch(body: ask);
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
      final r = await _page.auth.api.discoverSearch(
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
      open: true,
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

  /// The area: its box in a sheet, searched as it is typed.
  Future<void> _pickArea() => showTkSheet<void>(
    context,
    (sheet) => TkOpen(
      child: TkFormSheet(
        fit: true,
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

  FindBiz _biz(DiscoverResult r) => discoverBiz(context, _page.auth, _page.onOpenChat, r);

  /// A category's page (none: a search), in the area looked in.
  void _openCategory(String? key, {String kind = 'product', String q = '', String? title}) => unawaited(
    tkPush<void>(
      context,
      MarketCategoryScreen(reader: _market, category: key, q: q, area: _area.text.trim(), kind: kind, title: title, onArea: discoverAreaPicker),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final results = _results;
    final area = _area.text.trim();
    final words = _q.text.trim();
    final asked = _cats.isNotEmpty || words.isNotEmpty || area.isNotEmpty;
    // The first few as cards (those with a distance, near the area, when
    // the server says how far), the rest as rows; each business once.
    final all = [for (final r in results ?? const <DiscoverResult>[]) _biz(r)];
    final near = all.where((b) => b.distance.isNotEmpty).toList();
    final cards = (near.isNotEmpty ? near : all).take(6).toList();
    final rows = findOnce([cards, all], (b) => b.id)[1];
    final h = _home;
    // The market leads (§10.1) when it has anything here and nothing but
    // the area is asked: categories, rows of products, Book, open near
    // you, then every business as rows.
    final market = h != null && (h.rows.isNotEmpty || h.book.isNotEmpty || h.openNear.isNotEmpty) && _cats.isEmpty && words.isEmpty;
    final found = _found ?? const <DiscoverMarketEntry>[];
    final apps = words.isEmpty ? const <DiscoverFoundApp>[] : _apps;
    final services = [for (final e in found) if (e.item.kind == 'service') e], products = [for (final e in found) if (e.item.kind != 'service') e];
    // Companies' apps for the chat: none said until enough are there.
    final strip = (h?.apps ?? const <DiscoverFoundApp>[]).isEmpty
        ? const <Widget>[]
        : [
            FindSectionHead(title: 'Apps for your chat', more: 'See all', moreSaid: 'See all apps', onMore: _openApps),
            AppStrip(auth: _page.auth, apps: h!.apps!, onChanged: _appsChanged),
          ];
    final chips = FindChips(
      categories: [for (final c in _categories) (c.key, c.name)],
      on: _cats,
      onPick: _pick,
      onFilters: _categories.isEmpty ? null : _openFilters,
      onClear: asked ? _clear : null,
    );
    final state = <Widget>[
      if (_error != null) Padding(padding: const EdgeInsets.fromLTRB(16, 14, 16, 0), child: Semantics(liveRegion: true, child: TkErrorBox(_error!))),
      if (results == null && _error == null) const Padding(padding: EdgeInsets.symmetric(horizontal: 16), child: TkSkeleton(rows: 4, label: 'Finding businesses…')),
      if (results != null && results.isEmpty && _error == null && found.isEmpty && apps.isEmpty) FindEmpty(title: _nothing().$1, words: _nothing().$2),
    ];
    // The next page on a tap (its races handled in _next), drawn as the
    // app's own (TkLoadMore's small button).
    final more = <Widget>[
      if (results != null && _more)
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: Center(child: TkTextButton(label: _loadingMore ? 'Loading…' : 'Show more businesses', onTap: _loadingMore ? null : _next)),
        ),
      if (results != null) const FindFoot(),
    ];
    final List<Widget> children;
    if (market) {
      final cats = h.rows;
      final open = [for (final r in h.openNear) _biz(r)];
      children = [
        const SizedBox(height: 6),
        marketTiles(context, first: personTiles, onPick: (k) => _openCategory(k), onApps: strip.isEmpty ? null : _openApps),
        ...strip,
        if (cats.isNotEmpty)
          ...marketRow(
            context,
            _market,
            title: marketRowTitle(marketCategoryWords[cats.first.key] ?? cats.first.name, h),
            items: cats.first.items,
            onSeeAll: () => _openCategory(cats.first.key),
          ),
        if (open.isNotEmpty) ...[
          const FindSectionHead(title: 'Open near you'),
          FindCarousel(label: 'Businesses open near you', items: open),
        ],
        if (h.book.isNotEmpty)
          ...marketRow(context, _market, title: marketRowTitle('Book', h), items: h.book, service: true, onSeeAll: () => _openCategory(null, kind: 'service', title: 'Book')),
        for (final r in cats.skip(1))
          ...marketRow(context, _market, title: marketRowTitle(marketCategoryWords[r.key] ?? r.name, h), items: r.items, onSeeAll: () => _openCategory(r.key)),
        const FindSectionHead(title: 'All businesses'),
        chips,
        ...state,
        if (all.isNotEmpty) FindRows(items: all),
        ...more,
      ];
    } else {
      children = [
        if (!asked) ...strip,
        // What the words found, apart from businesses, over them.
        if (apps.isNotEmpty) ...[
          FindSectionHead(title: 'Apps', more: apps.length > 3 ? 'See all' : null, moreSaid: 'See all apps for “$words”', onMore: () => unawaited(tkPush<void>(context, DiscoverAppsPage(auth: _page.auth, q: words)))),
          AppRows(auth: _page.auth, apps: apps.take(3).toList(), onChanged: _appsChanged),
        ],
        for (final (title, kind, some) in [('Services', 'service', services), ('Products', 'product', products)])
          if (some.isNotEmpty) ...[
            FindSectionHead(title: title, more: 'See all', moreSaid: 'See all: $title for “$words”', onMore: () => _openCategory(null, kind: kind, q: words)),
            MarketRows(reader: _market, items: some.take(4).toList()),
          ],
        if (apps.isNotEmpty || found.isNotEmpty) const SizedBox(height: 20),
        chips,
        ...state,
        if (cards.isNotEmpty) ...[
          FindSectionHead(title: near.isNotEmpty ? 'Near you' : (area.isNotEmpty ? 'In $area' : 'On Taskiem')),
          FindCarousel(label: 'Businesses to look at first', items: cards),
        ],
        if (rows.isNotEmpty) ...[
          FindSectionHead(title: found.isNotEmpty ? 'Businesses' : 'More businesses'),
          FindRows(items: rows),
        ],
        ...more,
      ];
    }
    return FindPage(
      title: 'Discover',
      back: _page.back,
      backLabel: 'Back',
      onRefresh: () async {
        unawaited(_loadHome(area));
        await _search();
      },
      search: FindSearch(
        controller: _q,
        label: 'Search by name or what you want',
        hint: (h?.apps ?? const []).isEmpty ? 'Search food, clothes, phones' : 'Search food or apps',
        area: area,
        onArea: _pickArea,
      ),
      children: children,
    );
  }
}

/// Where a market page looks (Discover's area chip on a category page):
/// the area typed, '' for anywhere; null when put away.
Future<String?> discoverAreaPicker(BuildContext context, String now) async {
  final box = TextEditingController(text: now);
  try {
    return await showTkSheet<String>(
      context,
      (sheet) => TkOpen(
        child: TkFormSheet(
          fit: true,
          title: 'Area',
          action: 'Show results',
          onAction: () => Navigator.of(sheet).pop(box.text.trim()),
          second: now.isEmpty ? null : 'Anywhere',
          onSecond: () => Navigator.of(sheet).pop(''),
          children: [TkSearchBox(controller: box, hint: 'Area (Yaba, Lekki…)', margin: EdgeInsets.zero)],
        ),
      ),
    );
  } finally {
    box.dispose();
  }
}

/// A business's profile in Discover.
class DiscoverProfileScreen extends StatelessWidget {
  const DiscoverProfileScreen({super.key, required this.auth, required this.business, this.name, required this.onOpenChat});
  final Auth auth;
  final String business;

  /// Its name, for the head while the profile is read.
  final String? name;
  final OpenMyChat onOpenChat;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _DiscoverProfileScreenOpen(this));
}

class _DiscoverProfileScreenOpen extends StatefulWidget {
  const _DiscoverProfileScreenOpen(this.page);
  final DiscoverProfileScreen page;

  @override
  State<_DiscoverProfileScreenOpen> createState() => _DiscoverProfileScreenState();
}

class _DiscoverProfileScreenState extends State<_DiscoverProfileScreenOpen> {
  DiscoverProfileScreen get _page => widget.page;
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
      final p = await _page.auth.api.discoverProfile(business: _page.business);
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
    await chatWithBusiness(context, _page.auth, _page.onOpenChat, business: p.business, chat: p.chat, from: 'discover', tool: tool);
    if (!mounted) return;
    setState(() => _busy = false);
    // The chat it has now, for the next press.
    unawaited(_load());
  }

  Future<void> _addApp(String handle) async {
    if (await addOfferedApp(context, _page.auth, handle) && mounted) unawaited(_load());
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
    final p = _p;
    final canChat = p != null && (p.canChat || (p.chat ?? '').isNotEmpty);
    final shop = p?.shop ?? '';
    return BizPageView(
      title: _page.name ?? 'Discover',
      backLabel: 'Back to Discover',
      onRefresh: _load,
      status: [
        if (_gone)
          TkEmpty(
            title: 'Not in Discover',
            line: _error,
            action: TkSmallButton(label: 'Back to Discover', onPressed: () => Navigator.of(context).maybePop()),
          )
        else if (_error != null)
          TkErrorBox(_error!),
        if (p == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the business…'),
      ],
      page: p == null ? null : discoverPage(p),
      // The page's one filled button, Chat; Their shop, Book and sharing
      // as round buttons under it.
      button: p == null || !canChat
          ? null
          : Semantics(
              label: 'Chat with ${p.name}',
              button: true,
              onTap: _busy ? null : () => _chat(),
              excludeSemantics: true,
              child: TkCta(label: _busy ? 'Opening…' : 'Chat', icon: 'b-chat', waits: false, onTap: _busy ? null : () => _chat()),
            ),
      under: p == null || canChat
          ? null
          : Semantics(
              liveRegion: true,
              child: Text(
                '${p.name} is not taking chats in Taskiem right now.${shop.isNotEmpty ? ' You can still visit their page.' : ''}',
                style: tkText(size: 15, lineHeight: 1.45, color: t.muted),
              ),
            ),
      actions: p == null
          ? const []
          : [
              if (canChat && p.hasShop) TkRoundAction(label: 'Their shop', icon: 'b-bag', semantics: 'Their shop: ${p.name}', onTap: _busy ? null : () => _chat(tool: 'shop')),
              if (canChat && p.hasBook) TkRoundAction(label: 'Book', icon: 'b-calendar', semantics: 'Book with ${p.name}', onTap: _busy ? null : () => _chat(tool: 'book')),
              // Shared into a chat with a person (people-chatting §10.1):
              // their card, opened live; Chat starts their own chat.
              TkRoundAction(
                label: 'Share',
                icon: 'b-share',
                semantics: 'Share ${p.name} with someone',
                onTap: () => shareWithPeople(context, _page.auth, SendPeopleMessageRequestCard(type: 'business', businessId: _page.business), what: p.name),
              ),
            ],
      app: switch (p?.app) {
        final a? => TkListRow(
          title: '${a.name} in your Taskiem chat',
          titleLines: 2,
          sub: a.about,
          subLines: 2,
          icon: 'b-plug',
          chevron: false,
          onTap: () => unawaited(tkPush<void>(context, DiscoverAppPage(auth: _page.auth, handle: a.handle, name: a.name, colour: '')).then((_) => _load())),
          trailing: a.added
              ? TkInWords(label: 'Open', semantics: 'Open ${a.name}', size: 15.5, quiet: true, onTap: () => unawaited(askFoundApp(context, _page.auth, a.handle)))
              : TkInWords(label: 'Add', semantics: 'Add ${a.name}', size: 15.5, onTap: () => unawaited(_addApp(a.handle))),
        ),
        _ => null,
      },
      onMap: p == null || (p.mapLink ?? '').isEmpty ? null : () => openOrSay(context, () => openInBrowser(Uri.parse(p.mapLink!)), 'The map didn’t open. Try again.'),
      // Their page on the web, under Where they are.
      onVisit: shop.isNotEmpty ? () => _visit(shop) : null,
      onReport: p == null ? null : () => showTkOpenSheet<void>(context, (_) => DiscoverReportSheet(auth: _page.auth, business: p.business, name: p.name)),
    );
  }
}

/// A Discover profile as the business's page shows it.
BizPage discoverPage(DiscoverProfile p) => BizPage(
  name: p.name,
  face: BusinessFace(name: p.name, urls: p.photo?.urls, size: 76, letterSize: 26),
  trusted: p.checked ?? false,
  what: [p.categoryName, p.area ?? ''].where((x) => x.isNotEmpty).join(' · '),
  tagline: p.tagline ?? '',
  line: p.line,
  openNow: p.openNow,
  hours: p.hours,
  photos: [
    for (final (i, x) in p.photos.indexed)
      if (photoUrl(x.urls, width: 480) case final url?) BizPhoto(image: NetworkImage(url), label: (x.caption ?? '').isNotEmpty ? x.caption! : 'Photo ${i + 1} of ${p.name}'),
  ],
  address: p.address ?? '',
  mapLink: p.mapLink ?? '',
  visit: p.shop ?? '',
);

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
    if (_done case final said?) {
      return TkMiddleSheet(
        icon: 'b-check',
        title: 'Report sent',
        line: said,
        footer: TkCta(label: 'Done', waits: false, onTap: () => Navigator.of(context).maybePop()),
      );
    }
    return TkFormSheet(
      title: 'Report ${widget.name}',
      crumb: 'Taskiem’s moderators look at every report',
      fit: true,
      action: _busy ? 'Sending…' : 'Send report',
      danger: true,
      onAction: _busy ? null : _send,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: _error,
      children: [
        PeopleReportFields(reasons: discoverReportReasons, max: 500, reason: _reason, onReason: (k) => setState(() => (_reason = k, _error = null)), note: _note),
      ],
    );
  }
}
