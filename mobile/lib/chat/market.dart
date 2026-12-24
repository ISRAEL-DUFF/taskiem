// The market (docs/spec/taskiem-for-everyone.md §10.1; docs/spec/
// mobile-app-look.md, "The market"; the founder's drawing of 12 December
// 2026): what is for sale first, then who sells it. Discover on You
// leads with it (discover.dart) and Find a business shows its supplies
// (explore.dart); both open the same pages here:
//
// * a category or a search (`MarketCategoryScreen`): the search box with
//   the area, Products | Services | Businesses, Sort, Filters and Open
//   now, the cards two across, 20 at a time with Show more;
// * a product (`MarketItemScreen`): its photos, price by size, the
//   business, how it is had, more of theirs, and Order from <business>,
//   which opens (or starts) the person's chat and its shop's own check
//   step (`ShopSheet`) with the item on it;
// * a service: its length, a day and a time from its free times, where it
//   happens, and Book <when>, booked in the person's chat (an
//   Idempotency-Key, `RequestKey`) and the chat opened on it.
//
// A business (Find a business) reads the same through its own routes
// (`/v1/explore/items`, `/v1/explore/home`, `/v1/explore/{b}/items/{i}`)
// and orders in its link's chat: the page's button is Connect to order
// until linked, then Order in your chat with them.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show TkMoneyField, TkSwitch, nairaKobo;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show tkFigure, tkTabular;
import '../kit/stars.dart';
import '../kit/market.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/shop_art.dart' show shopArt;
import '../kit/sheet.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'book_sheet.dart' show formatDuration;
import 'chats.dart' show ChatsData;
import 'discover.dart' show DiscoverProfileScreen, discoverBiz, discoverProblem, kmWords;
import 'door.dart' show BusinessFace, photoUrl;
import 'explore.dart' show ExploreBizScreen, ExploreOpen, cardOffer;
import 'find_look.dart';
import 'groups.dart' show pickOneOf;
import 'my_chat.dart' show MyChatData, OpenMyChat, sayFailure;
import 'my_chat_tools.dart' show ShopSheet, variantWords;
import 'people_cards.dart' show shareWithPeople;
import 'people_place.dart' show DevicePlaceFinder, PlaceFinder;
import 'words.dart' show naira;

/// The market's clock (tests set a day): "Free today 15:30".
DateTime Function() marketNow = DateTime.now;

/// Lagos keeps one hour ahead of UTC all year.
DateTime _lagos(DateTime t) => t.toUtc().add(const Duration(hours: 1));

const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _dayNames = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const _monthNames = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

String _hm(DateTime l) => '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';

/// A Lagos date as the server's `day` ("2026-12-14").
String _dayKey(DateTime l) => '${l.year}-${l.month.toString().padLeft(2, '0')}-${l.day.toString().padLeft(2, '0')}';

/// A free time on a card, in Lagos time: "today 15:30", "tomorrow 09:00",
/// "Mon 09:00" within the week, else "Mon 14 Dec, 09:00".
String marketFreeWords(DateTime at, DateTime now) {
  final l = _lagos(at), n = _lagos(now);
  final days = DateTime.utc(l.year, l.month, l.day).difference(DateTime.utc(n.year, n.month, n.day)).inDays;
  if (days <= 0) return 'today ${_hm(l)}';
  if (days == 1) return 'tomorrow ${_hm(l)}';
  if (days < 7) return '${_days[l.weekday - 1]} ${_hm(l)}';
  return '${_days[l.weekday - 1]} ${l.day} ${_months[l.month - 1]}, ${_hm(l)}';
}

/// The Book button's words for a time: "Book today, 15:30", "Book Mon 14
/// Dec, 09:00".
String bookWords(DateTime at, DateTime now) {
  final l = _lagos(at), n = _lagos(now);
  final today = l.year == n.year && l.month == n.month && l.day == n.day;
  return today ? 'Book today, ${_hm(l)}' : 'Book ${_days[l.weekday - 1]} ${l.day} ${_months[l.month - 1]}, ${_hm(l)}';
}

/// How far, short, for a card: "800 m", "1.2 km".
String kmShort(double? km) => kmWords(km).replaceFirst(' away', '');

/// Where the phone is, for a person's market (km on the cards, Nearest):
/// the phone's own question (`people_place.dart`), a test gives its own.
PlaceFinder marketPlaceFinder = const DevicePlaceFinder();

/// Where the person is, for Discover's market: asked of the phone only
/// when they open Discover with no area chosen or pick Nearest, read once
/// and kept while the app runs. Refused, off or not found: nothing is said
/// and nothing is asked again while the app runs; the market shows its
/// best matches, with no km. Never sent for a business: Find a business's
/// server reckons from the business's own place.
class MarketPlace {
  MarketPlace._();
  static DiscoverLocation? _at;
  static bool _gaveUp = false;
  static Future<DiscoverLocation?>? _asking;

  /// Where the person is, when known.
  static DiscoverLocation? get known => _at;

  /// Asks the phone, once.
  static Future<DiscoverLocation?> find() {
    if (_at != null || _gaveUp) return Future.value(_at);
    return _asking ??= _ask();
  }

  static Future<DiscoverLocation?> _ask() async {
    try {
      final h = await marketPlaceFinder.here();
      _at = DiscoverLocation(lat: h.lat, lng: h.lng);
    } on Object {
      _gaveUp = true;
    } finally {
      _asking = null;
    }
    return _at;
  }

  /// Forgets it all (a test's start).
  @visibleForTesting
  static void forget() => (_at = null, _gaveUp = false, _asking = null);
}

/// The categories' short words, for the tiles and the rows' titles ("Food
/// in Yaba").
const marketCategoryWords = {
  'food': 'Food',
  'building': 'Building',
  'fashion': 'Fashion',
  'phones': 'Phones',
  'electrical': 'Electrical',
  'beauty': 'Beauty',
  'farm': 'Farm',
  'health': 'Health',
  'home': 'Home',
  'auto': 'Cars',
  'logistics': 'Delivery',
  'wholesale': 'Wholesale',
  'services': 'Services',
};

/// The categories' full names, as the server gives them.
const marketCategoryNames = {
  'food': 'Food and drinks',
  'building': 'Building materials',
  'fashion': 'Fashion',
  'phones': 'Phones and gadgets',
  'electrical': 'Electrical and electronics',
  'beauty': 'Beauty and personal care',
  'farm': 'Farm produce',
  'health': 'Health and pharmacy',
  'home': 'Home and furniture',
  'auto': 'Cars and spare parts',
  'logistics': 'Delivery and logistics',
  'wholesale': 'Wholesale and distribution',
  'services': 'Services',
};

/// The seven tiles before More: a person's (as drawn) and a business's.
const personTiles = ['food', 'fashion', 'phones', 'beauty', 'farm', 'home', 'wholesale'];
const businessTiles = ['wholesale', 'farm', 'food', 'logistics', 'building', 'fashion', 'phones'];

/// Where the market is read: a person's Discover, or a business's Find a
/// business.
abstract class MarketReader {
  bool get forBusiness;
  Future<DiscoverHome> home(String area);
  Future<({List<DiscoverMarketEntry> items, bool more})> items(MarketAsk a, int offset);
  Future<DiscoverItemPage> page(String business, String item, String kind);
  Future<DiscoverServiceTimesResponse> times(String business, String service, String? day);
}

/// A person's market: Discover's routes.
class PersonMarket implements MarketReader {
  PersonMarket(this.auth, this.onOpenChat);
  final Auth auth;
  final OpenMyChat onOpenChat;
  TaskiemApi get api => auth.api;

  @override
  bool get forBusiness => false;

  @override
  Future<DiscoverHome> home(String area) => api.discoverHome(body: DiscoverHomeRequest(area: area.isEmpty ? null : area, near: MarketPlace.known));

  @override
  Future<({List<DiscoverMarketEntry> items, bool more})> items(MarketAsk a, int offset) async {
    final r = await api.discoverItems(
      body: DiscoverItemsRequest(
        kind: a.kind,
        near: MarketPlace.known,
        q: a.q.isEmpty ? null : a.q,
        category: a.category,
        area: a.area.isEmpty ? null : a.area,
        openNow: a.openNow ? true : null,
        deliversTo: a.deliversTo ? a.area : null,
        minKobo: a.minKobo,
        maxKobo: a.maxKobo,
        sort: a.sort.isEmpty ? null : a.sort,
        offset: offset == 0 ? null : offset,
      ),
    );
    return (items: r.items, more: r.more);
  }

  @override
  Future<DiscoverItemPage> page(String business, String item, String kind) => api.discoverItem(business: business, item: item, kind: kind);

  @override
  Future<DiscoverServiceTimesResponse> times(String business, String service, String? day) =>
      api.discoverServiceTimes(business: business, service: service, day: day);
}

/// A business's market: Find a business's routes; a service's free times
/// through Discover's (a business session reads it for its person).
class BusinessMarket implements MarketReader {
  BusinessMarket(this.chats, this.onOpenLink);
  final ChatsData chats;

  /// A linked business's chat to open, and their shop over it.
  final void Function(ExploreOpen open) onOpenLink;
  TaskiemApi get api => chats.api;

  @override
  bool get forBusiness => true;

  @override
  Future<DiscoverHome> home(String area) => api.exploreHome(body: ExploreHomeRequest(area: area.isEmpty ? null : area));

  @override
  Future<({List<DiscoverMarketEntry> items, bool more})> items(MarketAsk a, int offset) async {
    final r = await api.exploreItems(
      body: ExploreItemsRequest(
        kind: a.kind,
        q: a.q.isEmpty ? null : a.q,
        category: a.category,
        area: a.area.isEmpty ? null : a.area,
        openNow: a.openNow ? true : null,
        deliversTo: a.deliversTo ? a.area : null,
        minKobo: a.minKobo,
        maxKobo: a.maxKobo,
        sort: a.sort.isEmpty ? null : a.sort,
        offset: offset == 0 ? null : offset,
      ),
    );
    return (items: r.items, more: r.more);
  }

  @override
  Future<DiscoverItemPage> page(String business, String item, String kind) => api.exploreItem(business: business, item: item, kind: kind);

  @override
  Future<DiscoverServiceTimesResponse> times(String business, String service, String? day) =>
      api.discoverServiceTimes(business: business, service: service, day: day);
}

/// What a category or search page asks: the kind (product, service), the
/// words, the category, the area, and the sort and filters.
@immutable
class MarketAsk {
  const MarketAsk({this.kind = 'product', this.q = '', this.category, this.area = '', this.sort = '', this.openNow = false, this.deliversTo = false, this.minKobo, this.maxKobo});
  final String kind;
  final String q;
  final String? category;
  final String area;
  final String sort;
  final bool openNow;

  /// Only shops that deliver to [area].
  final bool deliversTo;
  final int? minKobo;
  final int? maxKobo;

  MarketAsk copy({String? kind, String? q, String? area, String? sort, bool? openNow, bool? deliversTo, int? Function()? minKobo, int? Function()? maxKobo}) => MarketAsk(
    kind: kind ?? this.kind,
    q: q ?? this.q,
    category: category,
    area: area ?? this.area,
    sort: sort ?? this.sort,
    openNow: openNow ?? this.openNow,
    deliversTo: deliversTo ?? this.deliversTo,
    minKobo: minKobo == null ? this.minKobo : minKobo(),
    maxKobo: maxKobo == null ? this.maxKobo : maxKobo(),
  );

  /// How many filters are on (Filters' count).
  int get filters => (openNow ? 1 : 0) + (deliversTo ? 1 : 0) + (minKobo != null || maxKobo != null ? 1 : 0);
}

/// A tile of the market as a card draws it; [onTap] opens its page.
TkMarketTile marketTile(DiscoverMarketEntry e, {VoidCallback? onTap, DateTime? now}) {
  final i = e.item, b = e.business;
  final url = photoUrl(i.photo, width: 320);
  final service = i.kind == 'service';
  return TkMarketTile(
    id: '${i.kind}:${b.id}:${i.id}',
    name: i.name,
    line: i.line ?? '',
    price: i.priceKobo == null ? null : naira(i.priceKobo!),
    image: url == null ? null : NetworkImage(url),
    fewLeft: i.fewLeft,
    minutes: service ? i.minutes : null,
    free: service && i.nextFree != null ? 'Free ${marketFreeWords(i.nextFree!, now ?? marketNow())}' : '',
    business: b.name,
    where: service && (i.comesToYou ?? false) ? 'Comes to you' : (b.km != null ? kmShort(b.km) : b.area),
    checked: b.checked,
    ratingAvg: i.ratingAvg,
    ratingCount: i.ratingCount,
    onTap: onTap,
  );
}

/// Opens an item's page from its tile.
Future<void> openMarketItem(BuildContext context, MarketReader reader, DiscoverMarketEntry e) => tkPush<void>(
  context,
  MarketItemScreen(reader: reader, business: e.business.id, item: e.item.id, kind: e.item.kind, tile: e),
);

/// "Food in Yaba", "Food across Nigeria".
String marketRowTitle(String what, DiscoverHome h) => h.scope == 'area' && (h.area ?? '').isNotEmpty ? '$what in ${h.area}' : '$what across Nigeria';

/// The category tiles: seven and More (the rest in a list).
Widget marketTiles(BuildContext context, {required List<String> first, required ValueChanged<String> onPick}) {
  // Four across; fewer at large text, so a word is never split.
  final scale = MediaQuery.textScalerOf(context).scale(10) / 10;
  return TkTiles(
    across: scale > 1.5 ? 2 : (scale > 1.15 ? 3 : 4),
    tiles: [
      for (final k in first) (icon: findCategoryIcon(k), label: marketCategoryWords[k] ?? k, badge: 0, onTap: () => onPick(k), semantics: marketCategoryNames[k] ?? k),
      (
        icon: 'b-more',
        label: 'More',
        badge: 0,
        semantics: 'More categories',
        onTap: () async {
          final rest = [for (final k in marketCategoryNames.keys) if (!first.contains(k)) k];
          final k = await pickOneOf(context, title: 'Categories', choices: [for (final k in rest) (k, marketCategoryNames[k]!, '')], icon: 'b-store', icons: {for (final k in rest) k: findCategoryIcon(k)}, open: TkOpen.on(context));
          if (k != null) onPick(k);
        },
      ),
    ],
  );
}

/// A row of the market: its head with See all, then the cards across.
List<Widget> marketRow(BuildContext context, MarketReader reader, {required String title, required List<DiscoverMarketEntry> items, VoidCallback? onSeeAll, bool service = false}) => [
  FindSectionHead(title: title, more: onSeeAll == null ? null : 'See all', moreSaid: 'See all: $title', onMore: onSeeAll),
  TkMarketRail(label: title, service: service, tiles: [for (final e in items) marketTile(e, onTap: () => openMarketItem(context, reader, e))]),
];

// --- a category or a search ---

/// A category's (or a search's) products, services and businesses.
class MarketCategoryScreen extends StatelessWidget {
  const MarketCategoryScreen({super.key, required this.reader, this.category, this.q = '', this.area = '', this.kind = 'product', this.onArea, this.title});
  final MarketReader reader;

  /// The head's title, when not the category's (Book).
  final String? title;
  final String? category;
  final String q;
  final String area;

  /// Products or services first.
  final String kind;

  /// The area chip: the screen's own picker gives the new area ('' for
  /// anywhere), or null when put away.
  final Future<String?> Function(BuildContext context, String now)? onArea;

  // The open look (docs/spec/mobile-app-look.md, "The open look") for a
  // person; Find a business keeps the calm one.
  @override
  Widget build(BuildContext context) => reader.forBusiness ? _MarketCategoryScreenOpen(this) : TkOpen(child: _MarketCategoryScreenOpen(this));
}

class _MarketCategoryScreenOpen extends StatefulWidget {
  const _MarketCategoryScreenOpen(this.page);
  final MarketCategoryScreen page;

  @override
  State<_MarketCategoryScreenOpen> createState() => _MarketCategoryScreenState();
}

class _MarketCategoryScreenState extends State<_MarketCategoryScreenOpen> {
  MarketCategoryScreen get _page => widget.page;
  late final _q = TextEditingController(text: _page.q);
  late MarketAsk _ask = MarketAsk(kind: _page.kind, q: _page.q, category: _page.category, area: _page.area);

  /// product, service or businesses.
  late String _tab = _page.kind;
  List<DiscoverMarketEntry>? _items;
  bool _more = false;
  bool _loadingMore = false;
  String? _error;
  int _asked = 0;
  Timer? _wait;

  /// The businesses tab (a person's): Discover's search.
  List<DiscoverResult>? _businesses;

  @override
  void initState() {
    super.initState();
    _q.addListener(_typed);
    unawaited(_load());
  }

  @override
  void dispose() {
    _wait?.cancel();
    _q.dispose();
    super.dispose();
  }

  void _typed() {
    if (_q.text.trim() == _ask.q) return;
    _wait?.cancel();
    _wait = Timer(const Duration(milliseconds: 400), () => _change(_ask.copy(q: _q.text.trim())));
  }

  void _change(MarketAsk a) {
    setState(() => _ask = a);
    unawaited(_load());
  }

  String get _title {
    if (_page.title != null) return _page.title!;
    final c = _page.category;
    if (c != null) return marketCategoryWords[c] ?? marketCategoryNames[c] ?? c;
    return 'Search results';
  }

  Future<void> _load() async {
    final n = ++_asked;
    setState(() => (_error = null, _loadingMore = false));
    if (_tab == 'businesses') return _loadBusinesses(n);
    try {
      final r = await _page.reader.items(_ask.copy(kind: _tab), 0);
      if (!mounted || n != _asked) return;
      setState(() => (_items = r.items, _more = r.more));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => (_error = discoverProblem(e, 'search'), _items = const []));
    }
  }

  Future<void> _loadBusinesses(int n) async {
    final r = _page.reader;
    if (r is! PersonMarket) return;
    try {
      final out = await r.api.discoverSearch(
        body: DiscoverSearchRequest(
          q: _ask.q.isEmpty ? null : _ask.q,
          area: _ask.area.isEmpty ? null : _ask.area,
          categories: _ask.category == null ? null : [_ask.category!],
        ),
      );
      if (mounted && n == _asked) setState(() => _businesses = out.results);
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => (_error = discoverProblem(e, 'search'), _businesses = const []));
    }
  }

  Future<void> _next() async {
    final have = _items;
    if (have == null || _loadingMore) return;
    final n = _asked;
    setState(() => _loadingMore = true);
    try {
      final r = await _page.reader.items(_ask.copy(kind: _tab), have.length);
      if (!mounted || n != _asked) return;
      final seen = {for (final x in have) '${x.business.id}/${x.item.id}'};
      setState(() {
        _items = [...have, ...r.items.where((x) => !seen.contains('${x.business.id}/${x.item.id}'))];
        _more = r.more;
      });
    } on Object catch (e) {
      if (mounted && n == _asked) showTkToast(context, discoverProblem(e, 'search'), error: true);
    } finally {
      if (mounted && n == _asked) setState(() => _loadingMore = false);
    }
  }

  void _pickTab(String tab) {
    if (tab == _tab) return;
    setState(() => (_tab = tab, _items = null, _businesses = null, _more = false));
    unawaited(_load());
  }

  Future<void> _sort() async {
    final v = await pickOneOf(
      context,
      title: 'Sort',
      value: _ask.sort.isEmpty ? 'nearest' : _ask.sort,
      choices: const [('nearest', 'Nearest', ''), ('price_up', 'Price low to high', ''), ('price_down', 'Price high to low', '')],
      open: !_page.reader.forBusiness,
    );
    if (v == null || !mounted) return;
    // Nearest: where the person is, asked of the phone now (once); a
    // business's own place is the server's.
    if (v == 'nearest' && _page.reader is PersonMarket) await MarketPlace.find();
    if (mounted) _change(_ask.copy(sort: v));
  }

  Future<void> _filters() async {
    final a = await showTkSheet<MarketAsk>(context, (_) => _page.reader.forBusiness ? MarketFiltersSheet(ask: _ask) : TkOpen(child: MarketFiltersSheet(ask: _ask)));
    if (a != null && mounted) _change(a);
  }

  Future<void> _pickArea() async {
    final f = _page.onArea;
    if (f == null) return;
    final area = await f(context, _ask.area);
    if (area != null && mounted) _change(_ask.copy(area: area, deliversTo: area.isEmpty ? false : _ask.deliversTo));
  }

  String get _sortWords => switch (_ask.sort) {
    'price_up' => 'Price low to high',
    'price_down' => 'Price high to low',
    _ => 'Nearest',
  };

  /// The open look: Sort and Filters in words, Open now a switch.
  Widget _sorts(BuildContext context) {
    final n = _ask.filters;
    void flip() => _change(_ask.copy(openNow: !_ask.openNow));
    return Semantics(
      container: true,
      label: 'Sort and filters',
      explicitChildNodes: true,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 0, 20, 16),
        child: Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: 10,
          runSpacing: 14,
          children: [
            Wrap(
              spacing: 16,
              runSpacing: 14,
              children: [
                TkInWords(label: _sortWords, semantics: 'Sort: $_sortWords. Change it', icon: 'b-sort', worded: true, flush: true, size: 15, onTap: _sort),
                TkInWords(label: n == 0 ? 'Filters' : 'Filters $n', semantics: n == 0 ? 'Filters' : 'Filters, $n on', icon: 'b-filter', worded: true, flush: true, size: 15, onTap: _filters),
              ],
            ),
            Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                GestureDetector(
                  excludeFromSemantics: true,
                  onTap: flip,
                  child: ExcludeSemantics(child: Text('Open now', style: tkText(size: 15, weight: 500, color: TkTheme.tokens(context).text))),
                ),
                const SizedBox(width: 10),
                TkSwitch(label: 'Open now', on: _ask.openNow, onChanged: (_) => flip()),
              ],
            ),
          ],
        ),
      ),
    );
  }

  /// Nothing found: honest words, and a way to look wider.
  Widget _empty() {
    final what = _tab == 'service' ? 'services' : 'products';
    final where = _ask.area.isEmpty ? '' : ' in ${_ask.area}';
    final words = _ask.q.isNotEmpty ? 'No $what for “${_ask.q}”$where yet.' : 'No $what$where yet.';
    return FindEmpty(
      title: 'Nothing here yet',
      words: _ask.filters > 0 ? '$words Try fewer filters.' : words,
      actions: [
        if (_ask.area.isNotEmpty) TkLink(label: 'Look anywhere in Nigeria', bold: true, onTap: () => _change(_ask.copy(area: '', deliversTo: false))),
        if (_ask.filters > 0) TkLink(label: 'Clear the filters', bold: true, onTap: () => _change(_ask.copy(openNow: false, deliversTo: false, minKobo: () => null, maxKobo: () => null))),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final items = _items;
    final person = _page.reader is PersonMarket;
    final open = TkOpen.on(context);
    final hint = _page.category == null ? 'Search products and services' : 'Search ${(marketCategoryWords[_page.category] ?? '').toLowerCase()}';
    final body = <Widget>[
      if (open)
        Padding(
          padding: const EdgeInsets.only(bottom: 16),
          child: TkChips<String>(chips: [('product', 'Products'), ('service', 'Services'), if (person) ('businesses', 'Businesses')], on: _tab, onPick: _pickTab),
        )
      else TkSegments<String>(
        label: 'Show',
        segments: [('product', 'Products'), ('service', 'Services'), if (person) ('businesses', 'Businesses')],
        on: _tab,
        onPick: _pickTab,
      ),
      if (open && _tab != 'businesses') _sorts(context) else if (_tab != 'businesses')
        TkChipRow(
          label: 'Sort and filters',
          items: [
            (icon: 'b-sort', words: _sortWords, on: false, said: 'Sort: $_sortWords. Change it', onTap: _sort),
            (icon: 'b-filter', words: _ask.filters == 0 ? 'Filters' : 'Filters ${_ask.filters}', on: _ask.filters > 0, said: _ask.filters == 0 ? 'Filters' : 'Filters, ${_ask.filters} on', onTap: _filters),
            (icon: null, words: 'Open now', on: _ask.openNow, said: 'Open now', onTap: () => _change(_ask.copy(openNow: !_ask.openNow))),
          ],
        ),
      if (_error != null) Padding(padding: const EdgeInsets.fromLTRB(16, 8, 16, 0), child: Semantics(liveRegion: true, child: TkErrorBox(_error!))),
    ];
    if (_tab == 'businesses') {
      final r = _businesses;
      final reader = _page.reader;
      if (r == null) {
        body.add(const Padding(padding: EdgeInsets.symmetric(horizontal: 16), child: TkSkeleton(rows: 4, label: 'Finding businesses…')));
      } else if (r.isEmpty) {
        body.add(FindEmpty(title: 'No businesses found', words: 'Only businesses that chose to be found are listed.'));
      } else if (reader is PersonMarket) {
        body.add(FindRows(items: [for (final x in r) discoverBiz(context, reader.auth, reader.onOpenChat, x)]));
        body.add(const FindFoot());
      }
    } else if (items == null) {
      body.add(Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: TkSkeleton(rows: 4, label: _tab == 'service' ? 'Finding services…' : 'Finding products…')));
    } else if (items.isEmpty) {
      if (_error == null) body.add(_empty());
    } else {
      body.add(
        TkProductGrid(
          label: _tab == 'service' ? 'Services' : 'Products',
          service: _tab == 'service',
          tiles: [for (final e in items) marketTile(e, onTap: () => openMarketItem(context, _page.reader, e))],
        ),
      );
      if (_more) {
        body.add(
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 10),
            child: Center(
              child: open
                  ? TkTextButton(label: _loadingMore ? 'Loading…' : 'Show more', onTap: _loadingMore ? null : _next)
                  : TkSmallButton(label: _loadingMore ? 'Loading…' : 'Show more', onPressed: _loadingMore ? null : _next),
            ),
          ),
        );
      } else {
        body.add(const FindFoot());
      }
    }
    return FindPage(
      title: _title,
      back: true,
      backLabel: 'Back',
      onRefresh: _load,
      search: FindSearch(
        controller: _q,
        label: 'Search',
        hint: hint,
        area: _page.onArea == null ? null : _ask.area,
        areaLabel: _ask.area.isEmpty ? 'Looking anywhere. Choose an area' : 'Looking in ${_ask.area}. Change where to look',
        onArea: _page.onArea == null ? null : _pickArea,
      ),
      children: body,
    );
  }
}

/// Filters: Open now, Delivers to the area, and a price range.
class MarketFiltersSheet extends StatefulWidget {
  const MarketFiltersSheet({super.key, required this.ask});
  final MarketAsk ask;

  @override
  State<MarketFiltersSheet> createState() => _MarketFiltersSheetState();
}

class _MarketFiltersSheetState extends State<MarketFiltersSheet> {
  late bool _open = widget.ask.openNow;
  late bool _delivers = widget.ask.deliversTo;
  late final _min = TextEditingController(text: widget.ask.minKobo == null ? '' : '${widget.ask.minKobo! ~/ 100}');
  late final _max = TextEditingController(text: widget.ask.maxKobo == null ? '' : '${widget.ask.maxKobo! ~/ 100}');
  String? _error;

  @override
  void dispose() {
    _min.dispose();
    _max.dispose();
    super.dispose();
  }

  void _done() {
    final min = _min.text.trim().isEmpty ? null : nairaKobo(_min.text);
    final max = _max.text.trim().isEmpty ? null : nairaKobo(_max.text);
    if ((_min.text.trim().isNotEmpty && min == null) || (_max.text.trim().isNotEmpty && max == null)) {
      return setState(() => _error = 'Write the prices in naira, like 5,000.');
    }
    if (min != null && max != null && min > max) return setState(() => _error = 'The lowest price is more than the highest.');
    Navigator.of(context).pop(widget.ask.copy(openNow: _open, deliversTo: _delivers, minKobo: () => min, maxKobo: () => max));
  }

  @override
  Widget build(BuildContext context) {
    final area = widget.ask.area;
    final open = TkOpen.on(context);
    Widget tick(bool on) => open ? TkRoundTick(on) : TkTick(on);
    final large = MediaQuery.textScalerOf(context).scale(10) > 12;
    final low = TkMoneyField(label: open ? 'Lowest price' : 'Lowest', controller: _min, hint: 'Any');
    final high = TkMoneyField(label: open ? 'Highest price' : 'Highest', controller: _max, hint: 'Any');
    return TkFormSheet(
      fit: open,
      title: 'Filters',
      action: 'Show results',
      onAction: _done,
      second: 'Clear',
      secondUnder: open,
      onSecond: () => Navigator.of(context).pop(widget.ask.copy(openNow: false, deliversTo: false, minKobo: () => null, maxKobo: () => null)),
      children: [
        TkSection(
          inset: open ? 56 : 66,
          children: [
            Semantics(
              checked: _open,
              child: TkListRow(title: 'Open now', icon: 'b-clock', chevron: false, trailing: tick(_open), onTap: () => setState(() => _open = !_open)),
            ),
            if (area.isNotEmpty)
              Semantics(
                checked: _delivers,
                child: TkListRow(title: 'Delivers to $area', icon: 'b-truck', titleLines: 2, chevron: false, trailing: tick(_delivers), onTap: () => setState(() => _delivers = !_delivers)),
              ),
          ],
        ),
        if (open)
          // Side by side; one under another at large text.
          TkFormGroup(
            children: large
                ? [low, high]
                : [
                    Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: low), const SizedBox(width: 22), Expanded(child: high)]),
                    const SizedBox(),
                  ],
          )
        else
          TkFormGroup(title: 'Price', children: [low, high]),
        if (_error != null) Semantics(liveRegion: true, child: TkErrorBox(_error!)),
      ],
    );
  }
}

// --- a product's or a service's page ---

/// A product's or a service's page.
class MarketItemScreen extends StatelessWidget {
  const MarketItemScreen({super.key, required this.reader, required this.business, required this.item, required this.kind, this.tile});
  final MarketReader reader;
  final String business;
  final String item;
  final String kind;

  /// The tile it was opened from: its name while the page is read, and
  /// how far (the page takes no place).
  final DiscoverMarketEntry? tile;

  // The open look (docs/spec/mobile-app-look.md, "The open look") for a
  // person; Find a business keeps the calm one.
  @override
  Widget build(BuildContext context) => reader.forBusiness ? _MarketItemScreenOpen(this) : TkOpen(child: _MarketItemScreenOpen(this));
}

class _MarketItemScreenOpen extends StatefulWidget {
  const _MarketItemScreenOpen(this.page);
  final MarketItemScreen page;

  @override
  State<_MarketItemScreenOpen> createState() => _MarketItemScreenState();
}

class _MarketItemScreenState extends State<_MarketItemScreenOpen> {
  MarketItemScreen get _page => widget.page;
  DiscoverItemPage? _p;
  String? _error;
  bool _busy = false;

  /// The size chosen (its id), a product's.
  String? _size;

  /// A service's free days, the day chosen and its times, the time chosen.
  List<String> _freeDays = const [];
  String? _day;
  List<DateTime>? _times;
  DateTime? _time;
  bool _timesLoading = false;
  final _bookKey = RequestKey(prefix: 'book');

  /// Our link with the business, as changed here (Connect).
  String? _connect;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  bool get _service => _page.kind == 'service';

  Future<void> _load() async {
    try {
      final p = await _page.reader.page(_page.business, _page.item, _page.kind);
      if (!mounted) return;
      setState(() {
        _p = p;
        _error = null;
        final sizes = p.item.sizes ?? const [];
        _size ??= sizes.where((s) => s.available).firstOrNull?.id;
      });
      if (_service && p.item.open) unawaited(_loadTimes(null, first: p.item.nextFree));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e is ApiError && e.status == 404 ? (e.message.isEmpty ? 'This item is not in their shop any more.' : e.message) : sayFailure(e));
    }
  }

  /// The free days and one day's times; at first, the next free time
  /// chosen.
  Future<void> _loadTimes(String? day, {DateTime? first}) async {
    setState(() => (_timesLoading = true, _times = null));
    try {
      final r = await _page.reader.times(_page.business, _page.item, day);
      if (!mounted) return;
      setState(() {
        _freeDays = r.days;
        _day = r.day ?? day ?? (r.times.isEmpty ? null : _dayKey(_lagos(r.times.first)));
        _times = r.times;
        if (first != null && r.times.any((t) => t.isAtSameMomentAs(first))) {
          _time = first;
        } else if (day != null) {
          _time = null;
        }
        _timesLoading = false;
      });
    } on Object {
      if (mounted) setState(() => (_timesLoading = false, _times = const []));
    }
  }

  DiscoverItemPageItemSizesItem? get _chosenSize => (_p?.item.sizes ?? const []).where((s) => s.id == _size).firstOrNull;

  int? get _price => _chosenSize?.priceKobo ?? _p?.item.priceKobo;

  /// The business's own chat (a person's): the page's, else one started.
  Future<PersonChat?> _personChat(PersonMarket r, DiscoverItemPage p) async {
    final id = p.business.chat;
    if (id != null && id.isNotEmpty) return r.api.getMyChat(id: id);
    return r.api.startMyChat(body: StartMyChatRequest(businessId: p.business.id, from: 'discover'));
  }

  /// Order: their chat, then its shop's own check step with this item (or
  /// size) on it; placed, the chat opens.
  Future<void> _order(PersonMarket r, DiscoverItemPage p) async {
    if (_busy) return;
    final line = (p.item.sizes ?? const []).isNotEmpty ? _size : p.item.id;
    if (line == null) return;
    setState(() => _busy = true);
    try {
      final chat = await _personChat(r, p);
      if (chat == null || !mounted) return;
      final d = MyChatData(r.auth, chat.id, follow: false)..chat = chat;
      var placed = false;
      await showTkSheet<void>(context, (_) => ShopSheet(d: d, bag: {line: 1}, onPlaced: () => placed = true));
      d.dispose();
      if (placed && mounted) await r.onOpenChat(chat.id, notice: chat.notice);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Book: their chat, the booking at the time chosen, then the chat.
  Future<void> _book(PersonMarket r, DiscoverItemPage p) async {
    final at = _time;
    if (_busy || at == null) return;
    setState(() => _busy = true);
    try {
      final chat = await _personChat(r, p);
      if (chat == null || !mounted) return;
      final body = BookInMyChatRequest(serviceId: p.item.id, start: at.toUtc());
      await r.api.bookInMyChat(id: chat.id, idempotencyKey: _bookKey.of({'chat': chat.id, ...body.toJson()}), body: body);
      _bookKey.done();
      if (mounted) await r.onOpenChat(chat.id, notice: chat.notice);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Chat (the round button): their chat, opened.
  Future<void> _chat(PersonMarket r, DiscoverItemPage p) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final chat = await _personChat(r, p);
      if (chat != null && mounted) await r.onOpenChat(chat.id, notice: chat.notice);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Connect (a business's): the same request as Find a business's.
  Future<void> _linkUp(BusinessMarket r, DiscoverItemPage p) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await r.chats.auth.transport.send('POST', '/v1/links', body: {'business': p.business.id, 'role': 'both'});
      unawaited(r.chats.load());
      if (mounted) {
        setState(() => _connect = 'requested');
        showTkToast(context, 'Asked ${p.business.name} to link');
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The link's chat (once linked), their shop over it.
  Future<void> _linkChat(BusinessMarket r, DiscoverItemPage p, {String? tool}) async {
    final d = r.chats;
    var conv = d.conversations.where((x) => x.business == p.business.id).firstOrNull;
    if (conv == null) {
      await d.load();
      conv = d.conversations.where((x) => x.business == p.business.id).firstOrNull;
    }
    if (!mounted) return;
    if (conv == null) return showTkToast(context, 'Your chat with ${p.business.name} isn’t ready yet. Try again in a moment.', error: true);
    r.onOpenLink((conv: conv, tool: tool));
  }

  /// The business's page.
  Future<void> _business(DiscoverItemPage p) async {
    final r = _page.reader;
    if (r is PersonMarket) {
      await tkPush<void>(context, DiscoverProfileScreen(auth: r.auth, business: p.business.id, name: p.business.name, onOpenChat: r.onOpenChat));
    } else if (r is BusinessMarket) {
      try {
        final prof = await r.api.exploreProfile(business: p.business.id);
        if (!mounted) return;
        final out = await tkPush<ExploreOpen>(context, ExploreBizScreen(chats: r.chats, card: prof.card));
        if (out != null) r.onOpenLink(out);
      } on Object catch (e) {
        if (mounted) showTkToast(context, sayFailure(e), error: true);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final p = _p;
    final pad = MediaQuery.paddingOf(context);
    final name = p?.item.name ?? _page.tile?.item.name ?? '';
    final children = <Widget>[
      // The head's round buttons over the photos, scrolling with them.
      Stack(
        children: [
          _Hero(name: name, photos: p?.item.photos ?? const [], tilePhoto: _page.tile?.item.photo),
          // The open look: the page laps up over its picture.
          if (TkOpen.on(context))
            Positioned(
              left: 0,
              right: 0,
              bottom: 0,
              height: _lap,
              child: DecoratedBox(
                decoration: BoxDecoration(
                  color: look.ground,
                  borderRadius: const BorderRadius.vertical(top: Radius.circular(_lap)),
                ),
              ),
            ),
          Positioned(
            left: 8,
            top: pad.top + 8,
            child: _RoundHead(icon: 'back', label: 'Back', onTap: () => Navigator.of(context).maybePop()),
          ),
          if (p != null && !_service && _page.reader is PersonMarket)
            Positioned(
              right: 8,
              top: pad.top + 8,
              child: _RoundHead(
                icon: 'b-share',
                label: 'Share ${p.item.name}',
                onTap: () => shareWithPeople(
                  context,
                  (_page.reader as PersonMarket).auth,
                  SendPeopleMessageRequestCard(type: 'product', businessId: p.business.id, itemId: p.item.id),
                  what: p.item.name,
                ),
              ),
            ),
        ],
      ),
      if (p == null && _error == null) const Padding(padding: EdgeInsets.all(16), child: TkSkeleton(rows: 3, label: 'Loading…')),
      if (_error != null) FindEmpty(title: 'Not here any more', words: _error!),
      if (p != null) ...(_service ? _serviceBody(context, p) : _productBody(context, p)),
    ];
    final foot = p == null ? null : _foot(context, p);
    return TkAppLook(
      child: ColoredBox(
        color: look.ground,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Expanded(
              child: MediaQuery.removePadding(context: context, removeTop: true, child: ListView(padding: const EdgeInsets.only(bottom: 24), children: children)),
            ),
            if (foot != null)
              Container(
                decoration: BoxDecoration(color: look.ground, border: Border(top: BorderSide(color: look.line))),
                padding: TkOpen.on(context) ? EdgeInsets.fromLTRB(20, 12, 20, 12 + pad.bottom) : EdgeInsets.fromLTRB(16, 10, 16, 10 + pad.bottom),
                child: foot,
              ),
            if (foot == null) SizedBox(height: pad.bottom),
          ],
        ),
      ),
    );
  }

  /// The name, the price, and what is left (a product's sizes too).
  List<Widget> _top(BuildContext context, DiscoverItemPage p, {String under = ''}) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final price = _price;
    final left = _chosenSize?.fewLeft ?? p.item.fewLeft;
    if (TkOpen.on(context)) {
      final quiet = tkText(size: 15, lineHeight: 1.45, color: t.muted);
      return [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Semantics(header: true, child: Text(p.item.name, style: tkOpenType(p.item.name, size: 27, color: t.text))),
              const SizedBox(height: 6),
              Wrap(
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: 14,
                runSpacing: 4,
                children: [
                  Semantics(
                    liveRegion: true,
                    child: price == null
                        ? Text('Price on request', style: tkText(size: 18, weight: 500, color: t.muted))
                        : FittedBox(fit: BoxFit.scaleDown, child: Text(naira(price), maxLines: 1, style: tkOpenAmount(size: 28, weight: 700, color: t.text))),
                  ),
                  if (_rated(p.item.ratingAvg, p.item.ratingCount))
                    TkRatingLine(avg: p.item.ratingAvg!, count: p.item.ratingCount!, words: '${tkStarsWords(p.item.ratingAvg!)} · ${p.item.ratingCount} ratings', size: 14, star: 14),
                ],
              ),
              if (under.isNotEmpty) Text(under, style: quiet),
              if (left != null) Text(left == 1 ? 'Only 1 left' : 'Only $left left', style: quiet.copyWith(fontWeight: FontWeight.w600, color: look.orangeInk)),
            ],
          ),
        ),
      ];
    }
    return [
      Padding(
        padding: const EdgeInsets.fromLTRB(16, 14, 16, 0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Semantics(header: true, child: Text(p.item.name, style: tkText(size: 20, weight: 600, lineHeight: 1.25, color: t.text))),
            if (_rated(p.item.ratingAvg, p.item.ratingCount))
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: TkRatingLine(avg: p.item.ratingAvg!, count: p.item.ratingCount!, words: '${tkStarsWords(p.item.ratingAvg!)} · ${p.item.ratingCount} ratings', size: 13.5, star: 14),
              ),
            const SizedBox(height: 6),
            Semantics(
              liveRegion: true,
              child: price == null
                  ? Text('Price on request', style: tkText(size: 16, weight: 500, color: t.muted))
                  : Text(naira(price), style: tkText(size: 26, weight: 700, color: t.text).copyWith(fontFeatures: tkTabular)),
            ),
            if (under.isNotEmpty) Text(under, style: tkText(size: 14, color: t.muted)),
            if (left != null) Text(left == 1 ? 'Only 1 left' : 'Only $left left', style: tkText(size: 14, weight: 600, color: look.orangeInk)),
          ],
        ),
      ),
    ];
  }

  /// The page's sides: 20 in the open look.
  double get _side => TkOpen.on(context) ? 20 : 16;

  /// A part's name: a heading in the open look, or ([small]) a quiet label
  /// over what is chosen under it (Size).
  Widget _label(BuildContext context, String words, {bool small = false}) {
    final t = TkTheme.tokens(context);
    if (TkOpen.on(context)) {
      return Padding(
        padding: EdgeInsets.fromLTRB(20, small ? 20 : 34, 20, small ? 9 : 12),
        child: Semantics(header: true, child: Text(words, style: small ? tkText(size: 14.5, color: t.muted) : tkOpenType(words, size: 22, lineHeight: 1.25, color: t.text))),
      );
    }
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 18, 16, 8),
      child: Semantics(header: true, child: Text(words, style: tkText(size: 13.5, weight: 500, color: t.muted))),
    );
  }

  Widget _description(BuildContext context, DiscoverItemPage p) {
    final d = (p.item.description ?? '').trim();
    if (d.isEmpty) return const SizedBox.shrink();
    return Padding(
      padding: EdgeInsets.fromLTRB(_side, TkOpen.on(context) ? 20 : 14, _side, 0),
      child: Text(d, style: tkText(size: TkOpen.on(context) ? 16 : 15, lineHeight: TkOpen.on(context) ? 1.5 : 1.45, color: TkTheme.tokens(context).text)),
    );
  }

  /// Ratings: the item's average large, its stars, how many rated it,
  /// and the newest words (a name and initial, the stars, the day); only
  /// from 3 ratings.
  List<Widget> _ratings(BuildContext context, DiscoverItemPage p) {
    final i = p.item;
    if (!_rated(i.ratingAvg, i.ratingCount)) return const [];
    final t = TkTheme.tokens(context);
    final who = _service ? 'booked' : 'ordered';
    return [
      _label(context, 'Ratings'),
      Padding(
        padding: EdgeInsets.symmetric(horizontal: _side),
        child: Semantics(
          label: '${tkStarsWords(i.ratingAvg!)} stars. ${i.ratingCount} ratings from people who $who it',
          excludeSemantics: true,
          child: Row(
            children: [
              Text(tkStarsWords(i.ratingAvg!), style: TkOpen.on(context) ? tkOpenFigure(size: 34, color: t.text) : tkFigure(context).copyWith(fontFeatures: tkTabular)),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    TkStars(value: i.ratingAvg!, size: 16),
                    const SizedBox(height: 2),
                    Text('${i.ratingCount} ratings from people who $who it', style: tkText(size: TkOpen.on(context) ? 14 : 13, color: t.muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
      for (final r in i.reviews ?? const <DiscoverItemPageItemReviewsItem>[])
        Padding(
          padding: EdgeInsets.fromLTRB(_side, TkOpen.on(context) ? 16 : 12, _side, 0),
          child: MergeSemantics(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Flexible(child: Text(r.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, weight: 600, color: t.text))),
                    const SizedBox(width: 6),
                    Semantics(label: tkStarCount(r.stars), child: TkStars(value: r.stars.toDouble(), size: 12)),
                    Text(' · ${ratingDay(r.date)}', style: tkText(size: 12.5, color: t.muted)),
                  ],
                ),
                const SizedBox(height: 2),
                Text(r.words, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
        ),
    ];
  }

  /// Sold by: the business as one row, a tap opens its page.
  Widget _soldBy(BuildContext context, DiscoverItemPage p) {
    final b = p.business;
    final km = kmShort(_page.tile?.business.km);
    final open = TkOpen.on(context);
    final stars = _rated(b.ratingAvg, b.ratingCount);
    final sub = [if (stars) tkStarsWords(b.ratingAvg!), b.openNow ? 'Open now' : 'Closed now', km.isNotEmpty ? km : b.area].where((x) => x.isNotEmpty).join(' · ');
    final said = [if (stars) '${tkStarsWords(b.ratingAvg!)} stars from ${b.ratingCount} ratings', b.openNow ? 'Open now' : 'Closed now', km.isNotEmpty ? km : b.area]
        .where((x) => x.isNotEmpty)
        .join('. ');
    return _pad(TkSection(
      title: 'Sold by',
      children: [
        TkListRow(
          title: b.name,
          titleLines: 2,
          sub: sub,
          subLead: stars ? TkIcon('b-star', size: 13, fill: true, color: TkTheme.tokens(context).star) : null,
          leading: BusinessFace(name: b.name, urls: b.photo, size: open ? 46 : 40, letterSize: 15),
          mark: open && b.checked ? 'b-shield' : null,
          trailing: open ? TkIcon('chevron', size: 18, color: TkTheme.tokens(context).muted) : null,
          semanticsLabel: '${b.name}${b.checked ? ', checked' : ''}. $said. Open their page',
          onTap: () => _business(p),
        ),
      ],
    ));
  }

  /// A section 16 from the page's edges, as a page's.
  Widget _pad(Widget w) => Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: w);

  List<Widget> _more(BuildContext context, DiscoverItemPage p) {
    if (p.more.isEmpty) return const [];
    final services = p.more.every((e) => e.item.kind == 'service');
    return marketRow(context, _page.reader, title: 'More from ${p.business.name}', items: p.more, service: services);
  }

  List<Widget> _productBody(BuildContext context, DiscoverItemPage p) {
    final sizes = p.item.sizes ?? const <DiscoverItemPageItemSizesItem>[];
    final choiceName = [for (final c in p.item.choices ?? const <VariantChoice>[]) c.name].join(' and ');
    final d = p.delivery;
    final forBusiness = _page.reader.forBusiness;
    return [
      ..._top(context, p),
      if (forBusiness && cardOffer(_connect ?? p.connect ?? 'none') != 'message')
        Padding(padding: EdgeInsets.fromLTRB(_side, 4, _side, 0), child: Text('Shop prices. Trade prices once linked', style: tkHint(TkTheme.tokens(context)))),
      if (sizes.isNotEmpty) ...[
        _label(context, choiceName.isEmpty ? 'Size' : choiceName, small: true),
        Padding(
          padding: EdgeInsets.symmetric(horizontal: _side),
          child: TkChoiceChips<String>(
            label: choiceName.isEmpty ? 'Size' : choiceName,
            chips: [for (final s in sizes) (s.id, [variantWords(s.variant), if (s.priceKobo != null) naira(s.priceKobo!)].join(' · '))],
            on: _size ?? '',
            off: {for (final s in sizes) if (!s.available) s.id: 'Sold out'},
            onPick: (id) => setState(() => _size = id),
          ),
        ),
      ],
      _description(context, p),
      ..._ratings(context, p),
      SizedBox(height: TkOpen.on(context) ? 16 : 8),
      _soldBy(context, p),
      if (TkOpen.on(context)) const SizedBox(height: 14),
      if (d != null && (d.pickup || d.zones.isNotEmpty))
        _pad(TkSection(
          title: 'Delivery',
          inset: TkOpen.on(context) ? 56 : 66,
          children: [
            for (final z in d.zones) TkListRow(title: z.name, titleLines: 2, icon: 'b-truck', chevron: false, amountKobo: z.feeKobo),
            if (d.pickup)
              TkListRow(
                title: 'Pick it up',
                sub: d.pickupAddress ?? '',
                subLines: 3,
                icon: 'b-store',
                chevron: false,
                trailing: Text('Free', style: tkText(size: 15, weight: 600, color: TkTheme.tokens(context).text)),
              ),
          ],
        )),
      ..._more(context, p),
    ];
  }

  List<Widget> _serviceBody(BuildContext context, DiscoverItemPage p) {
    final t = TkTheme.tokens(context);
    final length = formatDuration(p.item.minutes);
    final now = _lagos(marketNow());
    final today = DateTime.utc(now.year, now.month, now.day);
    // The days from today to the last with a free time (two weeks at most).
    final last = _freeDays.isEmpty ? 0 : (DateTime.tryParse('${_freeDays.last}T00:00:00Z')?.difference(today).inDays ?? 0).clamp(0, 13);
    final days = <TkDay>[
      for (var i = 0; i <= last; i++)
        (() {
          final d = today.add(Duration(days: i));
          final key = _dayKey(d);
          return (
            key: key,
            top: i == 0 ? 'Today' : _days[d.weekday - 1],
            number: '${d.day}',
            said: '${i == 0 ? 'Today, ' : ''}${_dayNames[d.weekday - 1]} ${d.day} ${_monthNames[d.month - 1]}',
            free: _freeDays.contains(key),
          );
        })(),
    ];
    final times = _times;
    final travels = p.item.travelsTo ?? const <String>[];
    return [
      ..._top(context, p, under: length.isEmpty ? '' : 'About $length'),
      _description(context, p),
      if (p.item.open) ...[
        _label(context, 'Pick a time'),
        if (days.isNotEmpty) TkDayStrip(label: 'Days', days: days, on: _day, onPick: (k) => unawaited(_loadTimes(k))),
        Padding(
          padding: EdgeInsets.symmetric(horizontal: _side),
          child: _timesLoading
              ? Semantics(liveRegion: true, child: Text('Finding free times…', style: tkHint(t)))
              : times == null || times.isEmpty
              ? Text(_freeDays.isEmpty ? 'No free times right now. Ask them in the chat.' : 'No free times on this day.', style: tkHint(t))
              : TkChoiceChips<String>(
                  label: 'Times',
                  chips: [for (final x in times) (x.toUtc().toIso8601String(), _hm(_lagos(x)))],
                  on: _time?.toUtc().toIso8601String() ?? '',
                  onPick: (v) => setState(() => _time = DateTime.parse(v)),
                ),
        ),
      ],
      ..._ratings(context, p),
      SizedBox(height: TkOpen.on(context) ? 16 : 8),
      _pad(TkSection(
        title: 'Where',
        children: [
          if (p.item.comesToYou)
            TkListRow(title: 'Comes to you', sub: travels.isEmpty ? '' : travels.join(', '), subLines: 2, icon: 'b-truck', chevron: false)
          else
            TkListRow(title: 'At ${p.business.name}', titleLines: 2, sub: p.business.area, icon: 'b-pin', chevron: false),
        ],
      )),
      if (TkOpen.on(context)) const SizedBox(height: 14),
      _soldBy(context, p),
      ..._more(context, p),
    ];
  }

  /// The page's foot: the round Chat and the one filled button.
  Widget _foot(BuildContext context, DiscoverItemPage p) {
    final t = TkTheme.tokens(context);
    final r = _page.reader;
    final closed = !p.item.open;
    Widget? round;
    Widget cta;
    String note = closed ? (p.item.closed ?? '') : '';
    if (r is PersonMarket) {
      round = _RoundFoot(label: 'Chat with ${p.business.name}', icon: 'b-chat', onTap: _busy ? null : () => _chat(r, p));
      if (_service) {
        final at = _time;
        final words = at == null ? 'Pick a time' : bookWords(at, marketNow());
        cta = Semantics(
          label: words,
          button: true,
          excludeSemantics: true,
          onTap: closed || at == null || _busy ? null : () => _book(r, p),
          child: TkCta(label: _busy ? 'Booking…' : words, waits: false, onTap: closed || at == null || _busy ? null : () => _book(r, p)),
        );
      } else {
        final words = 'Order from ${p.business.name}';
        final sold = !p.item.available || ((p.item.sizes ?? const []).isNotEmpty && _size == null);
        if (sold && !closed) note = 'Sold out';
        cta = Semantics(
          label: words,
          button: true,
          excludeSemantics: true,
          onTap: closed || sold || _busy ? null : () => _order(r, p),
          child: TkCta(label: _busy ? 'Opening…' : words, waits: false, onTap: closed || sold || _busy ? null : () => _order(r, p)),
        );
      }
    } else if (r is BusinessMarket) {
      final offer = cardOffer(_connect ?? p.connect ?? 'none');
      note = '';
      switch (offer) {
        case 'message':
          final words = _service ? 'Book in your chat with them' : 'Order in your chat with them';
          cta = TkCta(label: words, waits: false, onTap: () => _linkChat(r, p, tool: _service ? 'book' : 'shop'));
        case 'requested':
          cta = const TkCta(label: 'Requested', waits: false);
          note = 'Waiting for ${p.business.name} to accept';
        case 'asked':
          cta = const TkCta(label: 'They asked to link', waits: false);
          note = 'Answer their request in Find a business';
        default:
          if (r.chats.manage) {
            cta = Semantics(
              label: 'Connect to order from ${p.business.name}',
              button: true,
              excludeSemantics: true,
              onTap: _busy ? null : () => _linkUp(r, p),
              child: TkCta(label: _busy ? 'Asking…' : 'Connect to order', waits: false, onTap: _busy ? null : () => _linkUp(r, p)),
            );
          } else {
            cta = const TkCta(label: 'Connect to order', waits: false);
            note = 'An owner or admin can connect';
          }
      }
    } else {
      cta = const SizedBox.shrink();
    }
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (note.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(bottom: 8),
            child: Semantics(liveRegion: true, child: Text(note, textAlign: TextAlign.center, style: tkText(size: 13.5, color: t.muted))),
          ),
        Row(
          children: [
            if (round != null) ...[round, const SizedBox(width: 10)],
            Expanded(child: cta),
          ],
        ),
      ],
    );
  }
}

/// How far the page laps up over its picture (the open look).
const _lap = 30.0;

/// The photos at the top, swiped, with dots; none, the soft tile with the
/// name's first letter.
class _Hero extends StatefulWidget {
  const _Hero({required this.name, required this.photos, this.tilePhoto});
  final String name;
  final List<Map<String, dynamic>> photos;

  /// The tile's photo, while the page's are read.
  final Map<String, dynamic>? tilePhoto;

  @override
  State<_Hero> createState() => _HeroState();
}

class _HeroState extends State<_Hero> {
  int _at = 0;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final urls = [
      for (final p in widget.photos) ?photoUrl(p, width: 800),
    ];
    final fromTile = photoUrl(widget.tilePhoto, width: 800);
    if (urls.isEmpty && fromTile != null) urls.add(fromTile);
    final w = MediaQuery.sizeOf(context).width;
    final lap = TkOpen.on(context) ? _lap : 0.0;
    // A letter alone needs less room than a photo or a drawing.
    final tall = urls.isNotEmpty || shopArt(widget.name) != null;
    final h = (w * (lap > 0 && tall ? 0.93 : 0.8)).clamp(220.0, 420.0).floorToDouble();
    if (urls.length <= 1) {
      return SizedBox(
        height: h,
        child: TkItemPhoto(name: widget.name, image: urls.isEmpty ? null : NetworkImage(urls.first), radius: 0, letterSize: lap > 0 ? 120 : 64, square: false),
      );
    }
    return SizedBox(
      height: h,
      child: Stack(
        children: [
          Semantics(
            label: 'Photo ${_at + 1} of ${urls.length}',
            child: PageView(
              onPageChanged: (i) => setState(() => _at = i),
              children: [for (final u in urls) TkItemPhoto(name: widget.name, image: NetworkImage(u), radius: 0, letterSize: lap > 0 ? 120 : 64, square: false)],
            ),
          ),
          Positioned(
            left: 0,
            right: 0,
            bottom: 12 + lap,
            child: ExcludeSemantics(
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  for (var i = 0; i < urls.length; i++)
                    Container(
                      width: 7,
                      height: 7,
                      margin: const EdgeInsets.symmetric(horizontal: 3),
                      decoration: BoxDecoration(shape: BoxShape.circle, color: look.card.withValues(alpha: i == _at ? 0.95 : 0.5)),
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// A round button over the photo (back, share): the page's colour, a
/// little see-through.
class _RoundHead extends StatelessWidget {
  const _RoundHead({required this.icon, required this.label, required this.onTap});
  final String icon;
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      label: label,
      excludeSemantics: true,
      onTap: onTap,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: SizedBox(
          width: 48,
          height: 48,
          child: Center(
            child: Container(
              width: 40,
              height: 40,
              decoration: BoxDecoration(color: TkLook.of(context).card.withValues(alpha: 0.92), shape: BoxShape.circle),
              alignment: Alignment.center,
              child: TkIcon(icon, size: 21, color: t.text),
            ),
          ),
        ),
      ),
    );
  }
}

/// The foot's round button (Chat): soft, its icon in the accent.
class _RoundFoot extends StatelessWidget {
  const _RoundFoot({required this.label, required this.icon, required this.onTap});
  final String label;
  final String icon;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: label,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.95,
          child: TkOpen.on(context)
              // The open look: the icon and its word, on the page itself.
              ? SizedBox(
                  width: 58,
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      TkIcon(icon, size: 25, stroke: 1.7, duo: true, color: look.accent),
                      const SizedBox(height: 4),
                      Text('Chat', maxLines: 1, softWrap: false, overflow: TextOverflow.visible, style: tkText(size: 13, weight: 600, lineHeight: 1.2, color: look.accent)),
                    ],
                  ),
                )
              : Container(
            width: 52,
            height: 52,
            decoration: BoxDecoration(color: look.soft, shape: BoxShape.circle),
            alignment: Alignment.center,
            child: TkIcon(icon, size: 22, stroke: 1.9, color: look.accent),
          ),
        ),
      ),
    );
  }
}

/// Stars show from 3 ratings.
bool _rated(double? avg, int? count) => avg != null && (count ?? 0) >= 3;

/// A rating's day, "10 Dec" (this year) or "10 Dec 2025".
String ratingDay(String date, {DateTime? now}) {
  final d = DateTime.tryParse(date);
  if (d == null) return date;
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  final year = (now ?? marketNow()).year;
  return '${d.day} ${months[d.month - 1]}${d.year == year ? '' : ' ${d.year}'}';
}
