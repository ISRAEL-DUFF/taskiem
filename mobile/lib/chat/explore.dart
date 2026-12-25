// Find a business (web/src/pages/Explore.tsx, lib/explore.ts): a screen of
// its own over the chats, drawn as Discover is (find_look.dart): the head
// one row, one search with our area as a chip in it, the category chips,
// Near you as cards, the rest as rows, each business once. A row or card
// opens the business's page (`ExploreBizScreen`, the page Discover opens:
// biz_page.dart); an "@" in a chat still shows its card (`showExploreCard`).
// Connect asks the business to link at once, as supplier and customer
// both; nothing is shared until it accepts. Only businesses that chose to be found are here.

import 'dart:async';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../kit/icon.dart';
import '../app/links.dart' show openInBrowser;
import '../app/lock.dart' show stepOut;
import '../app/openers.dart';
import '../app/store.dart' show LocalStore, keepMediaBytes, keptMedia;
import '../kit/filters.dart';
import '../kit/kit.dart';
import '../kit/forms.dart' show TkSwitch;
import '../kit/mobile.dart' show TkListRow, TkSection, tkPush;
import '../kit/open.dart' show TkInWords, TkOpen, TkOpenLine;
import '../kit/open_money.dart' show TkGoes;
import '../kit/open_settings.dart' show TkMiddleWords;
import '../kit/modal.dart';
import '../kit/round_actions.dart';
import '../kit/sheet.dart' show TkCta, showTkSheet;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_page.dart';
import 'book_sheet.dart' show showBookSheet;
import 'business_shop.dart' show BusinessShop;
import 'chats.dart';
import 'discover.dart' show DiscoverReportSheet, categoriesWords;
import 'find_look.dart';
import 'market.dart';
import 'shop.dart' show openShopOf;
import 'words.dart';

/// A category's icon and its square's colour in the filters sheet
/// (Discover's and Find a business's), as the app's rows are drawn.
(String, Color) categoryLook(BuildContext context, String key) {
  final look = TkLook.of(context);
  return switch (key) {
    'food' => ('b-cart', look.orange),
    'building' => ('b-gate', look.blue),
    'fashion' => ('b-bag', look.violet),
    'phones' => ('b-device', look.blue),
    'electrical' => ('b-bolt', look.orange),
    'beauty' => ('b-heart', look.red),
    'farm' => ('b-leaf', look.teal),
    'health' => ('b-shield', look.teal),
    'home' => ('b-home', look.violet),
    'auto' => ('b-key', look.blue),
    'logistics' => ('b-truck', look.orange),
    'wholesale' => ('b-box', look.teal),
    _ => ('b-tools', look.violet),
  };
}

/// explore.ts cardOffer: what a card offers, from our link with it.
String? cardOffer(String state) => switch (state) {
  'none' || 'ended' || 'not_accepted' => 'connect',
  'requested' => 'requested',
  'active' => 'message',
  'asked_us' => 'asked',
  _ => null,
};

/// Explore.tsx firstPicks: the first few businesses worth showing someone
/// with no links yet (§2.3): Featured first, then near them (or across
/// Nigeria), then those that deliver, then the newest, each once, only
/// those that can be asked.
List<ExploreCard> firstPicks(ExploreResult r, [int n = 3]) {
  final seen = <String>{};
  final out = <ExploreCard>[];
  for (final c in [...r.featuredCards, ...r.near, ...r.acrossCards, ...r.delivery, ...r.fresh]) {
    if (!seen.add(c.business) || cardOffer(c.state) != 'connect') continue;
    out.add(c);
    if (out.length == n) break;
  }
  return out;
}

/// The sections of the start page, empty when the server did not say them
/// (one not yet updated).
extension ExploreSections on ExploreResult {
  List<ExploreCard> get featuredCards => featured ?? const [];
  List<ExploreCard> get acrossCards => across ?? const [];
  bool get moreAcross => acrossMore ?? false;
  List<ExploreCard> get trustedCards => trusted ?? const [];
  List<ExploreCard> get popularCards => popular ?? const [];
  List<ExploreCard> get categoryCards => inCategory ?? const [];
  List<ExploreResultCategoriesItem> get categoryList => categories ?? const [];
  bool get moreTrusted => trustedMore ?? false;
  bool get morePopular => popularMore ?? false;
  bool get moreInCategory => categoryMore ?? false;
}

/// The categories a business picks in Your business in Explore (engine/
/// links/categories.go), by key; the server's list, with its counts, is
/// what the page shows.
const exploreCategoryNames = {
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

/// Popular's count: "Linked with 3+ businesses", "Linked with 20+
/// businesses" (the server sends it rounded down: 3, 5, then tens; never
/// under three).
String? popularLine(ExploreCard c) {
  final n = c.links ?? 0;
  if (n < 3) return null;
  return 'Linked with $n+ businesses';
}

/// Recently viewed (docs/spec/mobile-app-explore-and-offline.md §2.1): the
/// last ten businesses looked at here, newest first, kept on the phone only
/// (in the signed-in business's store; in memory when there is none).
class RecentlyViewed {
  static const _key = 'explore_recent';
  static const limit = 10;
  static List<Map<String, dynamic>> _memory = [];

  static List<ExploreCard> read() {
    final kept = LocalStore.current?.read(_key);
    final raw = kept is List ? kept : _memory;
    final out = <ExploreCard>[];
    for (final j in raw) {
      try {
        out.add(ExploreCard.fromJson((j as Map).cast<String, dynamic>()));
      } on Object {
        // One kept by an older app: left out.
      }
    }
    return out;
  }

  /// The list as the server answered it (section=known): only those that
  /// may still be shown, as they are now, in the same order.
  static List<ExploreCard> replace(List<ExploreCard> now) {
    final json = [for (final x in now.take(limit)) x.toJson()];
    final store = LocalStore.current;
    if (store != null) {
      store.write(_key, json);
    } else {
      _memory = json;
    }
    return now;
  }

  static List<ExploreCard> add(ExploreCard c) {
    final now = [c, ...read().where((x) => x.business != c.business)].take(limit).toList();
    final json = [for (final x in now) x.toJson()];
    final store = LocalStore.current;
    if (store != null) {
      store.write(_key, json);
    } else {
      _memory = json;
    }
    return now;
  }

  /// Forgotten (tests; a store is wiped with everything else on sign-out).
  static void clear() => _memory = [];
}

/// The last three areas chosen in Find a business's Where to look, newest
/// first, kept on the phone as Recently viewed is.
class RecentAreas {
  static const _key = 'explore_recent_areas';
  static const limit = 3;
  static List<String> _memory = [];

  static List<String> read() {
    final kept = LocalStore.current?.read(_key);
    final raw = kept is List ? kept : _memory;
    return [for (final a in raw) if (a is String && a.trim().isNotEmpty) a];
  }

  static List<String> add(String area) {
    final now = [area, ...read().where((a) => a.toLowerCase() != area.toLowerCase())].take(limit).toList();
    final store = LocalStore.current;
    if (store != null) {
      store.write(_key, now);
    } else {
      _memory = now;
    }
    return now;
  }

  /// Forgotten (tests).
  static void clear() => _memory = [];
}

/// explore.ts cardLine: "Cement and sand · Ikeja"; one that delivers says
/// so, with what and where.
String exploreLine(ExploreCard c) {
  final line = [?c.tagline, ?c.area].where((s) => s.isNotEmpty).join(' · ');
  if (c.delivers != true) return line;
  final how = (c.vehicle ?? '').isNotEmpty ? 'Delivers by ${c.vehicle}' : 'Delivers';
  final where = (c.deliveryAreas ?? const []).take(3).join(', ');
  final now = switch (c.available) {
    'free' => 'Free now',
    'busy' => 'Busy',
    'off' => 'Off today',
    _ => '',
  };
  final hasTag = (c.tagline ?? '').isNotEmpty;
  return [hasTag ? line : how, hasTag ? how : (where.isNotEmpty ? where : (c.area ?? '')), now].where((s) => s.isNotEmpty).join(' · ');
}

/// The pictures Explore shows, fetched once each, by path.
class _Pictures extends ChangeNotifier {
  _Pictures(this.t);
  final Transport t;
  final _got = <String, Uint8List?>{};
  final _bad = <String>{};

  Uint8List? of(String path) {
    if (_got.containsKey(path)) return _got[path];
    _got[path] = null;
    // Its version is in its path: one kept on the phone is the same.
    () async {
      try {
        final kept = await keptMedia(path);
        final b = kept ?? Uint8List.fromList(await t.bytes(path));
        if (kept == null) unawaited(keepMediaBytes(path, b));
        _got[path] = b;
      } on Object {
        _bad.add(path);
      }
      notifyListeners();
    }();
    return null;
  }

  bool bad(String path) => _bad.contains(path);
}

String _photo(ExploreCard c, int n) => '/v1/explore/${c.business}/photos/$n?size=800&v=${c.v}';
String _logo(ExploreCard c) => '/v1/explore/${c.business}/logo?size=320&v=${c.v}';

/// Opens Find a business over the chats (`.tk-x { animation: tk-x-in 0.4s }`).
Future<void> showExplore(BuildContext context, {required ChatsData chats, required ValueChanged<LinkConversation> onOpen}) {
  final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
  return Navigator.of(context).push<void>(
    PageRouteBuilder<void>(
      transitionDuration: still ? Duration.zero : const Duration(milliseconds: 400),
      reverseTransitionDuration: Duration.zero,
      pageBuilder: (context, _, _) => ExploreScreen(chats: chats, onOpen: onOpen),
      transitionsBuilder: (context, a, _, child) {
        final e = CurvedAnimation(parent: a, curve: const Cubic(0.2, 0.95, 0.25, 1.04));
        return FadeTransition(
          opacity: a,
          child: AnimatedBuilder(
            animation: e,
            builder: (context, child) => Transform.translate(
              offset: Offset(0, 24 * (1 - e.value)),
              child: Transform.scale(scale: 0.985 + 0.015 * e.value, child: child),
            ),
            child: child,
          ),
        );
      },
    ),
  );
}

class ExploreScreen extends StatelessWidget {
  const ExploreScreen({super.key, required this.chats, required this.onOpen});
  final ChatsData chats;

  /// A linked business's conversation, opened in Explore's place.
  final ValueChanged<LinkConversation> onOpen;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Explore(chats: chats, onOpen: onOpen));
}

class _Explore extends StatefulWidget {
  const _Explore({required this.chats, required this.onOpen});
  final ChatsData chats;
  final ValueChanged<LinkConversation> onOpen;

  @override
  State<_Explore> createState() => _ExploreState();
}

class _ExploreState extends State<_Explore> {
  final _q = TextEditingController();
  late final _pictures = _Pictures(widget.chats.auth.transport);
  ExploreResult? _start;
  ({String q, ExploreResult r})? _found;
  String? _error;
  Timer? _soon;
  bool _busy = false;
  String? _blindSent;

  /// The categories chosen in Filters: their businesses, page by page, in
  /// the sections' place (none: the sections).
  List<String> _cats = const [];
  ExploreResult? _inCategory;
  late List<ExploreCard> _recent = RecentlyViewed.read();

  /// Where the page looks (the area chip): near our own business, as the
  /// server's start page does, until another is chosen.
  FindWhere _where = const FindWhere.near();

  /// Our own area, as the server last said it ("Near my business").
  String _ownArea = '';

  /// What the page asks the server for where to look.
  String? get _areaAsked => _where.area;
  String? get _anywhereAsked => _where.anywhere ? 'true' : null;

  /// Asked just now: the link the server gave back (Withdraw takes it),
  /// before the chats' list has heard.
  final _asked = <String, BusinessLink?>{};

  /// States changed here (a request withdrawn, an ask answered).
  final _states = <String, String>{};

  ChatsData get d => widget.chats;
  String get _typed => _q.text.trim();

  /// The market's rows for us (Supplies, Services for your business),
  /// over the sections; none when it cannot be read.
  DiscoverHome? _market;
  late final _reader = BusinessMarket(d, _openLink);

  /// A linked business's chat, from a market page: every page over Find a
  /// business closes, then Find a business, and the chat opens with [out]'s
  /// tool over it.
  void _openLink(ExploreOpen out) {
    final route = ModalRoute.of(context);
    final nav = Navigator.of(context);
    nav.popUntil((r) => r == route);
    nav.pop();
    widget.onOpen(out.conv);
    unawaited(openLinkTool(nav.context, d, out.conv, out.tool));
  }

  void _loadMarket() {
    final where = _where;
    final area = where.anywhere ? '' : (where.area ?? '');
    d.api.exploreHome(body: ExploreHomeRequest(area: area.isEmpty ? null : area)).then((h) {
      if (mounted && where == _where) setState(() => _market = h);
    }, onError: (Object _) {
      if (mounted && where == _where) setState(() => _market = null);
    });
  }

  /// A market page over Find a business: a category's, or a row's See all.
  void _openMarket({String? category, String kind = 'product', String? title}) {
    final area = _where.anywhere ? '' : (_where.area ?? '');
    unawaited(tkPush<void>(context, MarketCategoryScreen(reader: _reader, category: category, kind: kind, title: title, area: area)));
  }

  /// The market's tiles and rows, over the sections.
  List<Widget> _marketRows(BuildContext context) {
    final h = _market;
    if (h == null || (h.rows.isEmpty && h.book.isEmpty)) return const [];
    return [
      Padding(
        padding: const EdgeInsets.fromLTRB(12, 6, 12, 0),
        child: marketTiles(context, first: businessTiles, onPick: (k) => _openMarket(category: k)),
      ),
      for (final r in h.rows) ...marketRow(context, _reader, title: r.name, items: r.items, onSeeAll: () => _openMarket(category: 'wholesale')),
      if (h.book.isNotEmpty)
        ...marketRow(
          context,
          _reader,
          title: 'Services for your business',
          items: h.book,
          service: true,
          onSeeAll: () => _openMarket(kind: 'service', title: 'Services for your business'),
        ),
    ];
  }

  /// A business looked at here (its photos swiped, or acted on): first in
  /// Recently viewed.
  void _seen(ExploreCard c) {
    if (_recent.firstOrNull?.business == c.business) return;
    _recent = RecentlyViewed.add(c);
  }

  /// A card kept in Recently viewed, with our link with it as it is now
  /// (it was kept as it was then): the page's own copy when it has one,
  /// else what the chats know.
  ExploreCard _current(ExploreCard c) {
    final s = _start;
    final shown = s == null
        ? null
        : [...s.near, ...s.acrossCards, ...s.featuredCards, ...s.trustedCards, ...s.popularCards, ...s.delivery, ...s.fresh]
              .where((x) => x.business == c.business)
              .firstOrNull;
    final state =
        shown?.state ??
        (d.conversations.any((x) => x.business == c.business)
            ? 'active'
            : d.links.any((l) => l.business == c.business && l.state == 'requested' && l.askedByUs)
            ? 'requested'
            : d.links.any((l) => l.business == c.business && l.state == 'asked_us')
            ? 'asked_us'
            : c.state == 'active' || c.state == 'requested' || c.state == 'asked_us'
            ? 'none'
            : c.state);
    if (state == c.state) return c;
    return ExploreCard.fromJson({...c.toJson(), 'state': state});
  }

  /// The categories chosen: their businesses in the sections' place;
  /// none, the sections again.
  Future<void> _choose(Set<String> keys) async {
    // In the list's order, whatever order they were ticked in.
    final list = _start?.categoryList ?? const <ExploreResultCategoriesItem>[];
    final k = [for (final c in list) if (keys.contains(c.key)) c.key, for (final x in keys) if (!list.any((c) => c.key == x)) x];
    setState(() {
      _cats = k;
      _inCategory = null;
      _error = null;
    });
    if (k.isEmpty) return;
    try {
      final r = await d.api.explore(section: 'category', categories: k.join(','));
      if (mounted && identical(_cats, k)) setState(() => _inCategory = r);
    } on Object catch (e) {
      // Failed: said, and the filters let go, so Filters tries again.
      if (mounted && identical(_cats, k)) {
        setState(() {
          _error = _say(e);
          _cats = const [];
        });
      }
    }
  }

  Future<void> _openFilters() async {
    final s = _start;
    if (s == null) return;
    final picked = await pickFilters(
      context,
      choices: [for (final c in s.categoryList) (key: c.key, name: c.name, count: c.n)],
      chosen: {..._cats},
      look: categoryLook,
      open: true,
    );
    if (picked != null && mounted) unawaited(_choose(picked));
  }

  /// Clear: the words typed and the filters.
  void _clear() {
    _q.clear();
    unawaited(_choose(const {}));
  }

  /// A search's results in the categories chosen, when some are (the
  /// search itself is over every category).
  List<ExploreCard> _inChosen(List<ExploreCard> cards) =>
      _cats.isEmpty ? cards : [for (final c in cards) if ((c.categories ?? const <String>[]).any(_cats.contains)) c];

  StreamSubscription<String>? _fresh;

  /// A section grown by Show more: the start page is no longer redrawn
  /// from a fresh copy (the pages grown would go).
  bool _grown = false;

  @override
  void initState() {
    super.initState();
    _q.addListener(_typing);
    _loadStart();
    _checkRecent();
    // The start page drawn from what was kept: again when the server's
    // copy differs (only while no section has been grown by Show more).
    _fresh = Transport.pageChanged.stream.listen((key) {
      if ((key == '/v1/explore' || key.startsWith('/v1/explore?a')) && mounted && !_busy && !_grown) _loadStart();
    });
  }

  /// Recently viewed checked with the server: a business that stopped
  /// being findable (or was suspended, or reported) goes; the rest as they
  /// are now. Offline, the list stays as it was.
  Future<void> _checkRecent() async {
    final was = _recent;
    if (was.isEmpty) return;
    try {
      final r = await d.api.explore(section: 'known', ids: was.map((c) => c.business).join(','));
      final known = r.known;
      // Only what was asked about: nothing looked at meanwhile is lost.
      if (!mounted || known == null || !identical(_recent, was)) return;
      setState(() => _recent = RecentlyViewed.replace(known));
    } on Object {
      // Kept as it was.
    }
  }

  void _loadStart() {
    _loadMarket();
    final where = _where;
    d.api.explore(area: _areaAsked, anywhere: _anywhereAsked).then((r) {
      // Another place chosen meanwhile: this page is not its.
      if (mounted && where == _where) setState(() => _started(r));
    }, onError: (Object e) {
      if (mounted && _start == null) setState(() => _error = _say(e));
    });
  }

  /// The start page as the server answered it, and our own area from it.
  void _started(ExploreResult r) {
    _start = r;
    final own = r.ownArea ?? (_where.near ? r.area : null);
    if (own != null) _ownArea = own;
  }

  /// Where to look (the area chip): the sheet; a place chosen reloads
  /// every section for it.
  Future<void> _pickWhere() async {
    final picked = await pickFindArea(
      context,
      now: _where,
      own: _ownArea,
      recent: RecentAreas.read(),
      busy: d.api.exploreAreas().then((r) => [for (final a in r.areas) (a.area, a.n)]),
    );
    if (picked == null || !mounted) return;
    await _lookIn(picked);
  }

  /// Every section read again for [picked].
  Future<void> _lookIn(FindWhere picked) async {
    if (picked.area != null) RecentAreas.add(picked.area!);
    if (picked == _where) return;
    setState(() {
      _where = picked;
      _start = null;
      _found = null;
      _grown = false;
      _error = null;
    });
    _loadStart();
    // A search typed: asked again, in the place chosen.
    if (_typed.isNotEmpty) {
      _was = '';
      _typing();
    }
  }

  /// The place looked in, as the chip and the words say it.
  String get _whereName => _where.anywhere ? 'Anywhere' : (_where.area ?? _ownArea);

  @override
  void dispose() {
    _fresh?.cancel();
    _soon?.cancel();
    _q.dispose();
    _pictures.dispose();
    super.dispose();
  }

  String _say(Object e) => e is ApiError ? e.message : 'You’re offline. Try again when you’re back online.';

  /// The words last searched for: the box also tells of the cursor moving.
  String _was = '';

  void _typing() {
    if (_q.text == _was) return;
    _was = _q.text;
    setState(() {});
    _soon?.cancel();
    final q = _typed;
    if (q.isEmpty) return;
    _soon = Timer(const Duration(milliseconds: 250), () {
      final where = _where;
      d.api.explore(q: q, area: _areaAsked, anywhere: _anywhereAsked).then((r) {
        if (mounted && where == _where) {
          setState(() {
            _found = (q: q, r: r);
            _error = null;
          });
        }
      }, onError: (Object e) {
        if (mounted) setState(() => _error = _say(e));
      });
    });
  }

  Future<void> _run(Future<String> Function() f) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final said = await f();
      if (mounted) showTkToast(context, said);
    } on Object catch (e) {
      _error = _say(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  void _connect(ExploreCard c) => _run(() async {
    _seen(c);
    final out = await d.auth.transport.send('POST', '/v1/links', body: {'business': c.business, 'role': 'both'});
    final link = out is Map && out['link'] is Map ? BusinessLink.fromJson((out['link'] as Map).cast<String, dynamic>()) : null;
    _asked[c.business] = link;
    unawaited(d.load());
    return 'Asked ${c.name} to link';
  });

  void _withdraw(ExploreCard c, BusinessLink l) => _run(() async {
    _seen(c);
    await d.auth.transport.send('POST', '/v1/links/${Uri.encodeComponent(l.id)}/cancel', body: const {});
    _asked.remove(c.business);
    _states[c.business] = 'none';
    unawaited(d.load());
    return 'Request withdrawn';
  });

  void _answer(ExploreCard c, BusinessLink l, String a) => _run(() async {
    _seen(c);
    final why = await d.answer(l, a);
    if (why != null) throw ApiError(0, {'error': why});
    _states[c.business] = a == 'accept' ? 'active' : 'none';
    return a == 'accept' ? 'Linked with ${c.name}' : 'Request declined';
  });

  void _blind(String shown) => _run(() async {
    final typed = _typed;
    await d.auth.transport.send('POST', '/v1/links', body: {'phone': typed, 'role': 'both'});
    _blindSent = typed;
    unawaited(d.load());
    return 'Request sent to $shown';
  });

  Future<void> _message(ExploreCard c) async {
    _seen(c);
    // The chat list may not have heard yet that they accepted.
    var conv = d.conversations.where((x) => x.business == c.business).firstOrNull;
    if (conv == null) {
      await d.load();
      conv = d.conversations.where((x) => x.business == c.business).firstOrNull;
    }
    if (!mounted) return;
    Navigator.of(context).pop();
    if (conv != null) widget.onOpen(conv);
  }

  Future<void> _more(String section) async {
    final s = section == 'category' ? _inCategory : _start;
    if (s == null) return;
    final have = switch (section) {
      'near' => s.near.length,
      'delivery' => s.delivery.length,
      'trusted' => s.trustedCards.length,
      'across' => s.acrossCards.length,
      'popular' => s.popularCards.length,
      'category' => s.categoryCards.length,
      _ => s.fresh.length,
    };
    final k = _cats;
    setState(() => _busy = true);
    try {
      final r = await d.api.explore(
        section: section,
        offset: '$have',
        categories: section == 'category' ? k.join(',') : null,
        area: section == 'near' || section == 'delivery' ? _areaAsked : null,
        anywhere: section == 'near' || section == 'delivery' ? _anywhereAsked : null,
      );
      // Each business once: a list's order can change between pages.
      List<ExploreCard> plus(List<ExploreCard> a, List<ExploreCard> b) => [...a, ...b.where((c) => !a.any((x) => x.business == c.business))];
      if (section == 'category') {
        // Another category chosen meanwhile: this page is not its.
        if (identical(_cats, k) && identical(_inCategory, s)) {
          _inCategory = _with(s, inCategory: plus(s.categoryCards, r.categoryCards), categoryMore: r.moreInCategory);
        }
      } else if (identical(_start, s)) {
        _grown = true;
        _start = switch (section) {
          'near' => _with(s, near: plus(s.near, r.near), nearMore: r.nearMore),
          'delivery' => _with(s, delivery: plus(s.delivery, r.delivery), deliveryMore: r.deliveryMore),
          'trusted' => _with(s, trusted: plus(s.trustedCards, r.trustedCards), trustedMore: r.moreTrusted),
          'across' => _with(s, across: plus(s.acrossCards, r.acrossCards), acrossMore: r.moreAcross),
          'popular' => _with(s, popular: plus(s.popularCards, r.popularCards), popularMore: r.morePopular),
          _ => _with(s, fresh: plus(s.fresh, r.fresh), more: r.more),
        };
      }
    } on Object catch (e) {
      _error = _say(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// The start page with a section grown by Show more; the rest as it was.
  ExploreResult _with(
    ExploreResult s, {
    List<ExploreCard>? near,
    bool? nearMore,
    List<ExploreCard>? delivery,
    bool? deliveryMore,
    List<ExploreCard>? fresh,
    bool? more,
    List<ExploreCard>? trusted,
    bool? trustedMore,
    List<ExploreCard>? popular,
    bool? popularMore,
    List<ExploreCard>? inCategory,
    bool? categoryMore,
    List<ExploreCard>? across,
    bool? acrossMore,
  }) => ExploreResult(
    area: s.area,
    ownArea: s.ownArea,
    anywhere: s.anywhere,
    blind: s.blind,
    results: s.results,
    near: near ?? s.near,
    nearMore: nearMore ?? s.nearMore,
    delivery: delivery ?? s.delivery,
    deliveryMore: deliveryMore ?? s.deliveryMore,
    fresh: fresh ?? s.fresh,
    more: more ?? s.more,
    featured: s.featuredCards,
    trusted: trusted ?? s.trustedCards,
    trustedMore: trustedMore ?? s.moreTrusted,
    popular: popular ?? s.popularCards,
    popularMore: popularMore ?? s.morePopular,
    categories: s.categoryList,
    inCategory: inCategory ?? s.categoryCards,
    categoryMore: categoryMore ?? s.moreInCategory,
    across: across ?? s.acrossCards,
    acrossMore: acrossMore ?? s.moreAcross,
  );

  /// The names of the categories, the server's where it said them.
  String _categoryName(String key) =>
      _start?.categoryList.where((c) => c.key == key).firstOrNull?.name ?? exploreCategoryNames[key] ?? key;

  /// What a business offers here, from our link with it as it is now (a
  /// request sent from its card, an ask arrived, a chat begun).
  String? _offer(ExploreCard c) {
    if (_asked.containsKey(c.business)) return 'requested';
    final state = _states[c.business] ?? c.state;
    if (_states[c.business] == null) {
      if (d.links.any((l) => l.business == c.business && l.state == 'asked_us')) return 'asked';
      if (d.links.any((l) => l.business == c.business && l.state == 'requested' && l.askedByUs)) return 'requested';
    }
    return cardOffer(state);
  }

  /// Its action at a row's or card's end.
  Widget? _act(ExploreCard c) {
    final pending = _asked[c.business] ?? d.links.where((l) => l.business == c.business && l.state == 'requested' && l.askedByUs).firstOrNull;
    final incoming = d.links.where((l) => l.business == c.business && l.state == 'asked_us').firstOrNull;
    return exploreAction(
      context,
      c,
      offer: _offer(c),
      manage: d.manage,
      busy: _busy,
      canWithdraw: _asked.containsKey(c.business) || pending != null,
      onConnect: () => _connect(c),
      onWithdraw: pending == null ? null : () => _withdraw(c, pending),
      onMessage: () => _message(c),
      onAnswer: incoming == null ? null : (a) => _answer(c, incoming, a),
    );
  }

  /// A business's page (biz_page.dart), over the list; a chat it opens
  /// (Message, their shop, Book once linked) in Find a business's place.
  Future<void> _look(ExploreCard c, {bool trusted = false}) async {
    _seen(c);
    final nav = Navigator.of(context);
    final out = await tkPush<ExploreOpen>(
      context,
      ExploreBizScreen(
        chats: d,
        trusted: trusted,
        card: ExploreCard.fromJson({...c.toJson(), 'state': switch (_offer(c)) { 'requested' => 'requested', 'asked' => 'asked_us', 'message' => 'active', _ => c.state }}),
      ),
    );
    if (!mounted) return;
    setState(() {});
    if (out == null) return;
    nav.pop();
    widget.onOpen(out.conv);
    await openLinkTool(nav.context, d, out.conv, out.tool);
  }

  /// A business as the find pages draw it.
  FindBiz _biz(ExploreCard c, Set<String> trusted) {
    final logo = c.logo ? _pictures.of(_logo(c)) : null;
    final cover = c.photos > 0 ? _pictures.of(_photo(c, 0)) : null;
    final cats = c.categories ?? const <String>[];
    return FindBiz(
      id: c.business,
      name: c.name,
      what: (c.tagline ?? '').isNotEmpty ? c.tagline! : (cats.isEmpty ? '' : _categoryName(cats.first)),
      area: c.area ?? '',
      category: cats.firstOrNull,
      logo: logo == null ? null : MemoryImage(logo),
      cover: cover == null ? null : MemoryImage(cover),
      delivers: c.delivers == true,
      trusted: trusted.contains(c.business),
      more: popularLine(c) ?? '',
      action: _act(c),
      onTap: () => _look(c, trusted: trusted.contains(c.business)),
    );
  }

  /// The page, drawn again whenever the chats change (a request to link
  /// arriving or answered changes what each card offers) or a picture
  /// comes.
  @override
  Widget build(BuildContext context) => ListenableBuilder(listenable: Listenable.merge([d, _pictures]), builder: (context, _) => _page(context));

  /// Read again (pulled down): the start page as it is now.
  Future<void> _reload() async {
    _loadMarket();
    try {
      final where = _where;
      final r = await d.api.explore(area: _areaAsked, anywhere: _anywhereAsked);
      if (mounted && where == _where) {
        setState(() {
          _started(r);
          _grown = false;
          _error = null;
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = _say(e));
    }
  }

  /// Lets other businesses find us, then asks what we sell.
  Future<void> _beFound() async {
    await _run(() async {
      await d.auth.transport.send('PUT', '/v1/link-settings', body: {'findable': true});
      await d.load();
      return 'Other businesses can find you';
    });
    if (mounted && d.linkSettings?.findableNow == true) await askCategories(context, d.auth.transport);
  }

  /// Nothing where we looked: look anywhere.
  Widget _anywhereWords() => TkInWords(label: 'Look anywhere in Nigeria', size: 16, onTap: () => unawaited(_lookIn(const FindWhere.anywhere())));

  /// Whether a business is where the page looks ("Yaba", "Yaba, Lagos").
  bool _here(ExploreCard c) {
    List<String> parts(String a) => [for (final p in a.toLowerCase().split(',')) if (p.trim().isNotEmpty) p.trim()];
    final a = parts(c.area ?? ''), b = parts(_whereName);
    if (_where.anywhere || a.isEmpty || b.isEmpty || a.first != b.first) return false;
    return a.length < 2 || b.length < 2 || a[1] == b[1];
  }

  /// The start page (§2.1): the first section the data has as covers (Near
  /// you; Across Nigeria in its place; else the first), Featured too, the rest as rows
  /// under their names, each business once.
  List<Widget> _sections(BuildContext context, ExploreResult s) {
    final none = s.near.isEmpty && s.acrossCards.isEmpty && s.fresh.isEmpty && s.delivery.isEmpty && s.featuredCards.isEmpty && s.trustedCards.isEmpty && s.popularCards.isEmpty;
    final trusted = {for (final c in s.trustedCards) c.business};
    final out = <Widget>[];
    if (none) {
      final ls = d.linkSettings;
      final profile = Openers.businessProfile;
      out.add(const FindEmpty(mark: 'b-store', title: 'No other business can be found yet', words: 'They show here as they choose to be found. You can be the first.'));
      out.add(
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16),
          child: TkSection(
            inset: 56,
            children: [
              if (d.manage && ls != null && !ls.findableNow)
                TkListRow(
                  title: 'Let other businesses find me',
                  titleLines: 2,
                  sub: 'Your name, what you sell and your area',
                  subLines: 3,
                  icon: 'b-eye',
                  trailing: TkSwitch(label: 'Let other businesses find me', on: false, onChanged: _busy ? null : (_) => unawaited(_beFound())),
                ),
              if (profile != null)
                TkListRow(title: 'Your business in Explore', titleLines: 2, sub: 'What they see of you', subLines: 2, icon: 'b-store', trailing: const TkGoes(), onTap: () => profile(context)),
            ],
          ),
        ),
      );
    }
    final asked = _where.area;
    if (asked != null && s.near.isEmpty && !none) {
      out.add(
        FindEmpty(
          mark: 'b-pin',
          title: 'No business in $asked can be found yet',
          words: 'Look further, or try another place.',
          actions: [_anywhereWords()],
        ),
      );
    }
    final near = s.near.isNotEmpty && asked != null
        ? ('In $asked', null, s.near, s.nearMore, 'near', 'businesses in $asked')
        : s.near.isNotEmpty && _where.anywhere
        ? ('Across Nigeria', null, s.near, s.nearMore, 'near', 'businesses across Nigeria')
        : s.near.isNotEmpty
        ? ('Near you', s.area, s.near, s.nearMore, 'near', 'businesses near you')
        // No one in our area (or none set): businesses from anywhere, in its place.
        : s.acrossCards.isNotEmpty
        ? ('Across Nigeria', null, s.acrossCards, s.moreAcross, 'across', 'businesses across Nigeria')
        : null;
    final sections = <(String title, String? sub, List<ExploreCard> cards, bool more, String section, String moreWords)>[
      ?near,
      if (s.featuredCards.isNotEmpty) ('Featured', null, s.featuredCards, false, 'featured', ''),
      if (s.trustedCards.isNotEmpty) ('Trusted on Taskiem', null, s.trustedCards, s.moreTrusted, 'trusted', 'trusted businesses'),
      if (s.popularCards.isNotEmpty) ('Popular', null, s.popularCards, s.morePopular, 'popular', 'popular businesses'),
      if (s.delivery.isNotEmpty) ('Delivery', null, s.delivery, s.deliveryMore, 'delivery', 'delivery businesses'),
      if (s.fresh.isNotEmpty) ('New on Taskiem', null, s.fresh, s.more, 'new', 'new businesses'),
      if (_recent.isNotEmpty) ('Recently viewed', null, _recent.map(_current).toList(), false, 'recent', ''),
    ];
    final once = findOnce([for (final x in sections) x.$3], (c) => c.business);
    for (final (i, (title, sub, _, more, section, moreWords)) in sections.indexed) {
      final cards = once[i];
      // Shown above already: a section left with no one is left out.
      if (cards.isEmpty) continue;
      final head = FindSectionHead(
        title: title,
        sub: sub,
        more: more ? (i == 0 ? 'See all' : 'Show more') : null,
        moreSaid: 'Show more $moreWords',
        onMore: _busy ? null : () => _more(section),
      );
      out.add(head);
      out.add(i == 0 || section == 'featured' ? FindCarousel(label: '$title businesses', items: [for (final c in cards) _biz(c, trusted)]) : FindRows(items: [for (final c in cards) _biz(c, trusted)]));
    }
    return out;
  }

  /// The most a search gives back (the server's).
  static const _mostFound = 20;

  /// Over what a search found: how many, Clear (when filters are on too)
  /// and Filters.
  Widget _foundBar(BuildContext context, int n) {
    final on = _cats.length;
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 0),
      child: Row(
        children: [
          Expanded(child: n == 0 ? const SizedBox.shrink() : Semantics(liveRegion: true, child: Text(n >= _mostFound ? '$n or more found' : '$n found', style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted)))),
          if (on > 0) ...[TkInWords(label: 'Clear', semantics: 'Clear the search and filters', size: 15, onTap: _clear), const SizedBox(width: 14)],
          if (_start?.categoryList.isNotEmpty ?? false)
            TkInWords(label: on == 0 ? 'Filters' : 'Filters $on', semantics: on == 0 ? 'Filters: all categories' : 'Filters, $on on', icon: 'b-filter', worded: true, size: 15, onTap: _openFilters),
        ],
      ),
    );
  }

  Widget _page(BuildContext context) {
    final typed = _typed;
    final results = _found != null && _found!.q == typed ? _found!.r : null;
    final s = _start;
    final trusted = {for (final c in s?.trustedCards ?? const <ExploreCard>[]) c.business};
    final start = typed.isEmpty && _cats.isEmpty && s != null;
    final body = <Widget>[
      if (start) ..._marketRows(context),
      // A search: how many it found and Filters over them, below.
      if (s != null && typed.isEmpty)
        FindChips(
          categories: [for (final c in s.categoryList) (c.key, c.name)],
          on: {..._cats},
          onPick: (k) => unawaited(_choose(k == null ? const {} : (_cats.contains(k) ? ({..._cats}..remove(k)) : {..._cats, k}))),
          onFilters: s.categoryList.isEmpty ? null : _openFilters,
          onClear: _cats.isEmpty ? null : _clear,
        ),
      if (_error != null) Padding(padding: const EdgeInsets.fromLTRB(16, 8, 16, 0), child: TkErrorBox(_error!)),
    ];
    if (typed.isNotEmpty) {
      if (results == null) {
        body.add(Semantics(label: 'Searching businesses…', child: const SizedBox(height: 120)));
      } else if (results.blind != null) {
        final b = results.blind!;
        final sent = _blindSent == typed;
        body.add(
          FindEmpty(
            mark: sent ? 'b-check' : (b.kind == 'phone' ? 'b-phone' : 'b-link'),
            title: sent ? 'Request sent' : 'Ask ${b.shown} to link?',
            words: blindRowLine(b.kind),
          ),
        );
        if (!d.manage) {
          body.add(Center(child: Text('An owner or admin can connect.', textAlign: TextAlign.center, style: tkHint(TkTheme.tokens(context)))));
        } else if (!sent) {
          body.add(Padding(padding: const EdgeInsets.symmetric(horizontal: 20), child: TkCta(label: _busy ? 'Sending…' : 'Send request', onTap: _busy ? null : () => _blind(b.shown))));
        }
      } else {
        final found = _inChosen(results.results);
        if (found.isNotEmpty || _cats.isNotEmpty) body.add(_foundBar(context, found.length));
        if (found.isEmpty) {
          body.add(
            FindEmpty(
              mark: 'b-search',
              title: 'No business found for “$typed”',
              words: _cats.isNotEmpty
                  ? 'Not in ${categoriesWords([for (final k in _cats) _categoryName(k)])}. Try other words or fewer filters.'
                  : _where.anywhere || _whereName.isEmpty
                  ? 'Try another word.'
                  : 'Try another word, or look further than $_whereName.',
              actions: [if (!_where.anywhere) _anywhereWords()],
            ),
          );
        } else {
          body.add(Semantics(container: true, label: 'Businesses found', explicitChildNodes: true, child: FindRows(items: [for (final c in found) _biz(c, trusted)])));
        }
      }
    } else if (s == null) {
      body.add(Semantics(label: 'Loading businesses…', child: const SizedBox(height: 120)));
    } else if (_cats.isNotEmpty) {
      final r = _inCategory;
      final name = categoriesWords([for (final k in _cats) _categoryName(k)]);
      if (r == null) {
        body.add(Semantics(label: 'Loading $name…', child: const SizedBox(height: 120)));
      } else if (r.categoryCards.isEmpty) {
        body.add(FindEmpty(mark: 'b-store', title: 'No business in $name can be found yet', words: 'Businesses choose their categories in Your business in Explore. Try fewer filters.'));
      } else {
        // Those where we look as covers, the rest of the country as rows.
        final here = [for (final c in r.categoryCards) if (_here(c)) c];
        final rest = [for (final c in r.categoryCards) if (!_here(c)) c];
        Widget head(String title, {int? count, bool last = false}) => FindSectionHead(
          title: title,
          count: count,
          more: last && r.moreInCategory ? 'Show more' : null,
          moreSaid: 'Show more businesses in $name',
          onMore: _busy ? null : () => _more('category'),
        );
        if (here.isNotEmpty) {
          body.add(head('In $_whereName', count: r.moreInCategory ? null : here.length, last: rest.isEmpty));
          body.add(Semantics(container: true, label: '$name in $_whereName', explicitChildNodes: true, child: FindCarousel(label: '$name businesses', items: [for (final c in here) _biz(c, trusted)])));
        }
        if (rest.isNotEmpty) {
          body.add(head('Across Nigeria', last: true));
          body.add(Semantics(container: true, label: name, explicitChildNodes: true, child: FindRows(items: [for (final c in rest) _biz(c, trusted)])));
        }
      }
    } else {
      body.addAll(_sections(context, s));
    }
    if (s != null) body.add(const FindFoot());
    final profile = Openers.businessProfile;
    final where = _whereName;
    return Semantics(
      container: true,
      scopesRoute: true,
      namesRoute: true,
      explicitChildNodes: true,
      label: 'Find a business',
      child: FindPage(
        title: 'Find a business',
        back: true,
        backLabel: 'Back to the chats',
        onBack: () => Navigator.of(context).pop(),
        onRefresh: _reload,
        // How others find us: under ⋯, never the area chip.
        menu: [if (profile != null) ('Your business in Explore', () => profile(context))],
        search: FindSearch(
          controller: _q,
          label: 'Search businesses',
          hint: 'A name, or what they sell',
          clears: true,
          // Where to look: near us (our own area), anywhere, or an area.
          area: s == null && _where.near ? null : where,
          areaLabel: where.isEmpty ? 'Choose where to look' : 'Looking in $where. Change where to look',
          onArea: _pickWhere,
        ),
        children: body,
      ),
    );
  }
}

/// A business's card (over the page, from Find a business or an "@"):
/// the panel, 24 px corners, a hairline round it (calm: no shadow).
class _Frame extends StatelessWidget {
  const _Frame({required this.child, this.label});
  final Widget child;
  final String? label;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: Container(
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(24), border: Border.all(color: look.line)),
        child: child,
      ),
    );
  }
}

/// `.tk-x-connect`: the pine pill (soft for Message), 30 px as drawn.
class _Pill extends StatelessWidget {
  const _Pill({required this.label, this.onTap, this.soft = false, this.semantics});
  final String label;
  final VoidCallback? onTap;
  final bool soft;
  final String? semantics;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = soft ? (t.tkSoft, dark ? t.text : t.brand) : (dark ? t.brandDark : t.brand, dark ? t.brandDarkText : t.tkOnPine);
    return TapArea(child: Semantics(
      button: true,
      label: semantics ?? label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        scale: 0.96,
        child: Container(
          height: 30,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          alignment: Alignment.center,
          decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
          child: Text(label, style: tkText(size: 13, weight: 700, lineHeight: 1.2, color: ink)),
        ),
      ),
    ));
  }
}

/// What a business found offers, from our link with it (Explore.tsx
/// Card's action): Connect, Requested with Withdraw, Message, or Accept
/// with Not now; for one who may not link, the state in words.
Widget? exploreAction(
  BuildContext context,
  ExploreCard c, {
  required String? offer,
  required bool manage,
  required bool busy,
  required bool canWithdraw,
  required VoidCallback onConnect,
  required VoidCallback onMessage,
  VoidCallback? onWithdraw,
  ValueChanged<String>? onAnswer,
}) {
  // On Find a business the words themselves; the card over a chat keeps
  // its pills.
  if (TkOpen.on(context)) return _wordsAction(context, c, offer: offer, manage: manage, busy: busy, canWithdraw: canWithdraw, onConnect: onConnect, onMessage: onMessage, onWithdraw: onWithdraw, onAnswer: onAnswer);
  final t = TkTheme.tokens(context);
  final pill = CardPillWords;
  Widget? act;
  switch (offer) {
    case 'connect':
      act = manage
          ? _Pill(label: 'Connect', semantics: 'Connect with ${c.name}', onTap: busy ? null : onConnect)
          : pill('Not linked', lime: false, t: t);
    case 'requested':
      act = Column(
        crossAxisAlignment: CrossAxisAlignment.end,
        mainAxisSize: MainAxisSize.min,
        children: [
          pill('Requested', lime: true, t: t),
          if (manage && canWithdraw) ...[
            const SizedBox(height: 2),
            TapArea(child: Semantics(
              container: true,
              button: true,
              label: 'Withdraw request to ${c.name}',
              onTap: busy || onWithdraw == null ? null : onWithdraw,
              excludeSemantics: true,
              child: GestureDetector(
                onTap: busy || onWithdraw == null ? null : onWithdraw,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(minHeight: 24),
                  child: Center(
                    child: Text(
                      'Withdraw',
                      style: tkText(size: 12, weight: 500, color: t.muted),
                    ),
                  ),
                ),
              ),
            )),
          ],
        ],
      );
    case 'message':
      act = _Pill(label: 'Message', semantics: 'Message ${c.name}', soft: true, onTap: onMessage);
    case 'asked':
      act = manage && onAnswer != null
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              mainAxisSize: MainAxisSize.min,
              children: [
                _Pill(label: 'Accept', semantics: "Accept ${c.name}'s request to link", onTap: busy ? null : () => onAnswer('accept')),
                const SizedBox(height: 2),
                TapArea(child: Semantics(
                  container: true,
                  button: true,
                  label: 'Not now: say no to ${c.name}',
                  onTap: busy ? null : () => onAnswer('decline'),
                  excludeSemantics: true,
                  child: GestureDetector(
                    onTap: busy ? null : () => onAnswer('decline'),
                    child: ConstrainedBox(
                      constraints: const BoxConstraints(minHeight: 24),
                      child: Center(
                        child: Text(
                          'Not now',
                          style: tkText(size: 12, weight: 500, color: t.muted),
                        ),
                      ),
                    ),
                  ),
                )),
              ],
            )
          : pill('Asked you', lime: true, t: t);
  }
  return act;
}

Widget? _wordsAction(
  BuildContext context,
  ExploreCard c, {
  required String? offer,
  required bool manage,
  required bool busy,
  required bool canWithdraw,
  required VoidCallback onConnect,
  required VoidCallback onMessage,
  VoidCallback? onWithdraw,
  ValueChanged<String>? onAnswer,
}) {
  Widget words(String label, String said, VoidCallback? tap, {bool quiet = false}) => TkInWords(label: label, semantics: said, size: 15.5, quiet: quiet, flush: true, room: const EdgeInsets.symmetric(vertical: 14), onTap: busy && label != 'Message' ? null : tap);
  Widget state(String s) => Text(s, style: tkText(size: 14.5, lineHeight: 1.4, color: TkTheme.tokens(context).muted));
  Widget two(Widget a, Widget b) => Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.end, children: [a, b]);
  return switch (offer) {
    'connect' => manage ? words('Connect', 'Connect with ${c.name}', onConnect) : state('Not linked'),
    'requested' => manage && canWithdraw ? two(state('Requested'), words('Withdraw', 'Withdraw request to ${c.name}', onWithdraw)) : state('Requested'),
    'message' => words('Message', 'Message ${c.name}', onMessage),
    'asked' => manage && onAnswer != null
        ? two(
            words('Accept', "Accept ${c.name}'s request to link", () => onAnswer('accept')),
            words('Not now', 'Not now: say no to ${c.name}', () => onAnswer('decline'), quiet: true),
          )
        : state('Asked you'),
    _ => null,
  };
}

/// Explore.tsx Card.
class _Card extends StatelessWidget {
  const _Card({
    required this.card,
    required this.offer,
    required this.manage,
    required this.busy,
    required this.pictures,
    required this.canWithdraw,
    required this.onConnect,
    required this.onMessage,
    this.categories = const [],
    this.onWithdraw,
    this.onAnswer,
  });
  final ExploreCard card;
  final String? offer;
  final bool manage;
  final bool busy;
  final _Pictures pictures;

  /// Its categories' names, under its line.
  final List<String> categories;


  final bool canWithdraw;
  final VoidCallback onConnect;
  final VoidCallback onMessage;
  final VoidCallback? onWithdraw;
  final ValueChanged<String>? onAnswer;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final line = exploreLine(c);
    final popular = popularLine(c);
    final act = exploreAction(context, c, offer: offer, manage: manage, busy: busy, canWithdraw: canWithdraw, onConnect: onConnect, onWithdraw: onWithdraw, onMessage: onMessage, onAnswer: onAnswer);
    return _Frame(
      label: c.name,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // `.explore-head { padding: 4px 4px 12px; gap: 12px }`; the
          // Featured card's, under its cover, as drawn.
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 4, 4, 12),
            child: Row(
              children: [
                // As drawn: how many it is linked with, a badge on its logo.
                Semantics(
                  label: popular,
                  child: SizedBox(
                    width: 52,
                    height: 52,
                    child: Stack(
                      clipBehavior: Clip.none,
                      children: [
                        ListenableBuilder(
                          listenable: pictures,
                          builder: (context, _) => ChatAvatar(name: c.name, logo: c.logo ? pictures.of(_logo(c)) : null, size: 48, letterSize: 16),
                        ),
                        if ((c.links ?? 0) >= 3)
                          Positioned(
                            right: -2,
                            bottom: 0,
                            child: ExcludeSemantics(
                              child: Container(
                                padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
                                decoration: BoxDecoration(
                                  color: t.brand,
                                  borderRadius: BorderRadius.circular(999),
                                  border: Border.all(color: TkLook.of(context).card, width: 2),
                                ),
                                child: Text('${c.links}+', style: tkText(size: 10, weight: 700, color: TkLook.of(context).lime)),
                              ),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(c.name, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 15.5, weight: 700, lineHeight: 1.25, color: t.text)),
                      if (line.isNotEmpty)
                        Text(line, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, lineHeight: 1.3, color: t.muted)),
                      if (categories.isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.only(top: 4),
                          child: Wrap(
                            spacing: 4,
                            runSpacing: 4,
                            children: [
                              for (final k in categories)
                                Container(
                                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                                  decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
                                  child: Text(k, style: tkText(size: 11, weight: 600, color: t.muted)),
                                ),
                            ],
                          ),
                        ),
                    ],
                  ),
                ),
                if (act != null) ...[const SizedBox(width: 12), act],
              ],
            ),
          ),
          if (c.photos > 0) _Carousel(card: c, pictures: pictures),
          if ((c.about ?? '').isNotEmpty)
            Padding(
              // `.explore-about { margin: 6px 4px 4px; line-height: 1.5 }`, four lines at most.
              padding: const EdgeInsets.fromLTRB(4, 6, 4, 4),
              child: Text(
                c.about!,
                maxLines: 4,
                overflow: TextOverflow.ellipsis,
                style: tkText(size: 14, lineHeight: 1.5, color: cssMix(t.text, t.muted, 0.82)),
              ),
            ),
          if (!manage && (offer == 'connect' || offer == 'asked'))
            Padding(padding: const EdgeInsets.fromLTRB(4, 8, 4, 2), child: Text('An owner or admin can connect.', style: tkHint(t))),
          if (offer == 'asked' && manage)
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 8, 4, 2),
              child: Text('${c.name} asked to link with you. Accept to message, share price lists and order.', style: tkHint(t)),
            ),
        ],
      ),
    );
  }
}

/// kit.css `.tk-pill` (lime for Requested and Asked you).
// ignore: non_constant_identifier_names
Widget CardPillWords(String word, {required bool lime, required TkTokens t}) => Container(
  padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
  decoration: BoxDecoration(color: lime ? t.brandDark : t.tkSoft, borderRadius: BorderRadius.circular(999)),
  child: Text(word, maxLines: 1, style: tkText(size: 12, weight: 700, color: lime ? t.brandDarkText : t.text)),
);

/// Explore.tsx Carousel: the photos in a row that swipes, 210 px tall,
/// each with its words on it, and dots under them.
class _Carousel extends StatefulWidget {
  const _Carousel({required this.card, required this.pictures});
  final ExploreCard card;
  final _Pictures pictures;

  @override
  State<_Carousel> createState() => _CarouselState();
}

class _CarouselState extends State<_Carousel> {
  final _pages = PageController();
  int _at = 0;

  @override
  void dispose() {
    _pages.dispose();
    super.dispose();
  }

  void _go(int n) {
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    if (still) {
      _pages.jumpToPage(n);
    } else {
      _pages.animateToPage(n, duration: const Duration(milliseconds: 300), curve: Curves.easeInOut);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = widget.card;
    final count = c.photos;
    return Semantics(
      container: true,
      label: 'Photos of ${c.name}',
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ClipRRect(
            borderRadius: BorderRadius.circular(18),
            child: SizedBox(
              height: 210,
              child: PageView.builder(
                controller: _pages,
                itemCount: count,
                onPageChanged: (n) {
                  setState(() => _at = n);
                },
                itemBuilder: (context, n) {
                  final path = _photo(c, n);
                  final caption = n < c.captions.length ? c.captions[n] : '';
                  return Semantics(
                    image: true,
                    label: caption.isNotEmpty ? caption : 'Photo ${n + 1} of ${c.name}',
                    child: ListenableBuilder(
                      listenable: widget.pictures,
                      builder: (context, _) {
                        final bytes = widget.pictures.of(path);
                        return Stack(
                          fit: StackFit.expand,
                          children: [
                            ColoredBox(
                              color: t.tkTile,
                              child: widget.pictures.bad(path) ? Center(child: Opacity(opacity: 0.55, child: TkIcon('image', size: 56, color: t.muted))) : null,
                            ),
                            if (bytes != null) Image.memory(bytes, fit: BoxFit.cover, gaplessPlayback: true),
                            if (caption.isNotEmpty)
                              Positioned(
                                left: 12,
                                bottom: 12,
                                child: ConstrainedBox(
                                  constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.6),
                                  child: ClipRRect(
                                    borderRadius: BorderRadius.circular(10),
                                    child: BackdropFilter(
                                      filter: ui.ImageFilter.blur(sigmaX: 3, sigmaY: 3),
                                      child: Container(
                                        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                                        color: t.tkPhotoChip,
                                        child: Text(
                                          caption,
                                          maxLines: 1,
                                          overflow: TextOverflow.ellipsis,
                                          softWrap: false,
                                          style: tkText(size: 13, weight: 600, color: t.tkPhotoInk),
                                        ),
                                      ),
                                    ),
                                  ),
                                ),
                              ),
                          ],
                        );
                      },
                    ),
                  );
                },
              ),
            ),
          ),
          if (count > 1)
            Padding(
              // `.carousel-dots { padding-top: 6px; gap: 2px }`, each 24 px.
              padding: const EdgeInsets.only(top: 6),
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  for (var n = 0; n < count; n++) ...[
                    if (n > 0) const SizedBox(width: 2),
                    TapArea(child: Semantics(
                      button: true,
                      selected: n == _at,
                      label: 'Show photo ${n + 1} of $count',
                      onTap: () => _go(n),
                      excludeSemantics: true,
                      child: GestureDetector(
                        onTap: () => _go(n),
                        child: SizedBox(
                          width: 24,
                          height: 24,
                          child: Center(
                            child: AnimatedContainer(
                              duration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 300),
                              width: n == _at ? 22 : 7,
                              height: 7,
                              decoration: BoxDecoration(
                                color: n == _at ? (dark ? t.brandDark : t.brand) : t.borderStrong,
                                borderRadius: BorderRadius.circular(4),
                              ),
                            ),
                          ),
                        ),
                      ),
                    )),
                  ],
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// What Find a business does once a business's page closes on a linked
/// chat: open it, and then their shop or Book over it ([tool]).
typedef ExploreOpen = ({LinkConversation conv, String? tool});

/// Their shop (ready to order, as Attach's Order) or Book over a linked
/// business's chat just opened ([tool]; none, the chat alone).
Future<void> openLinkTool(BuildContext context, ChatsData d, LinkConversation conv, String? tool) async {
  if (!context.mounted) return;
  switch (tool) {
    case 'shop':
      await openShopOf(
        context,
        BusinessShop(
          chats: d,
          link: conv.link,
          business: conv.business,
          name: conv.name,
          face: () => ChatAvatar(name: conv.name, logo: conv.logo ? d.logo(conv.business) : null, size: 40, letterSize: 15),
          supplies: d.auth.can('table.edit') && d.auth.can('storefront.manage'),
        ),
      );
    case 'book':
      await showBookSheet(context, auth: d.auth, link: conv.link, business: conv.name);
  }
}

/// A business's page from Find a business (docs/spec/mobile-app-look.md,
/// "A business's page"): the business page Discover opens (biz_page.dart),
/// filled from its Explore card and `GET /v1/explore/{business}` (what its
/// Discover listing shows the public). Its button follows our link with
/// it, as the cards' do: Connect, then Requested with Withdraw, Message,
/// or Accept with Not now. Their shop before linking opens their page on
/// the web; once linked, the chat with them and their shop over it; Book
/// (once linked) the chat and Book over it. The page closes with the chat
/// to open ([ExploreOpen]); Find a business opens it in its place.
class ExploreBizScreen extends StatefulWidget {
  const ExploreBizScreen({super.key, required this.chats, required this.card, this.trusted = false});
  final ChatsData chats;
  final ExploreCard card;
  final bool trusted;

  @override
  State<ExploreBizScreen> createState() => _ExploreBizScreenState();
}

class _ExploreBizScreenState extends State<ExploreBizScreen> {
  late final _pictures = _Pictures(widget.chats.auth.transport);
  late ExploreCard _card = widget.card;
  late String _state = widget.card.state;
  ExploreProfile? _p;
  BusinessLink? _asked;
  bool _acted = false;
  bool _busy = false;
  String? _error;

  ChatsData get d => widget.chats;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _pictures.dispose();
    super.dispose();
  }

  /// The page's details; without them (offline, an older server), the
  /// card's alone.
  Future<void> _load() async {
    try {
      final p = await d.api.exploreProfile(business: widget.card.business);
      if (!mounted) return;
      setState(() {
        _p = p;
        // Its links count is Popular's alone: kept from the card tapped.
        _card = ExploreCard.fromJson({...p.card.toJson(), if (widget.card.links != null) 'links': widget.card.links});
        if (!_acted) _state = p.card.state;
      });
    } on Object {
      // The card's details, as they were.
    }
  }

  Future<void> _run(Future<String> Function() f) async {
    setState(() {
      _busy = true;
      _error = null;
      _acted = true;
    });
    try {
      final said = await f();
      if (mounted) showTkToast(context, said);
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    }
    if (mounted) setState(() => _busy = false);
  }

  void _connect() => _run(() async {
    final c = _card;
    final out = await d.auth.transport.send('POST', '/v1/links', body: {'business': c.business, 'role': 'both'});
    _asked = out is Map && out['link'] is Map ? BusinessLink.fromJson((out['link'] as Map).cast<String, dynamic>()) : null;
    _state = 'requested';
    unawaited(d.load());
    return 'Asked ${c.name} to link';
  });

  void _withdraw(BusinessLink l) => _run(() async {
    await d.auth.transport.send('POST', '/v1/links/${Uri.encodeComponent(l.id)}/cancel', body: const {});
    _asked = null;
    _state = 'none';
    unawaited(d.load());
    return 'Request withdrawn';
  });

  void _answer(BusinessLink l, String a) => _run(() async {
    final why = await d.answer(l, a);
    if (why != null) throw ApiError(0, {'error': why});
    _state = a == 'accept' ? 'active' : 'none';
    return a == 'accept' ? 'Linked with ${_card.name}' : 'Request declined';
  });

  /// The chat with them, opened in Find a business's place, then [tool]
  /// over it (their shop, Book).
  Future<void> _open({String? tool}) async {
    final b = _card.business;
    var conv = d.conversations.where((x) => x.business == b).firstOrNull;
    if (conv == null) {
      await d.load();
      conv = d.conversations.where((x) => x.business == b).firstOrNull;
    }
    if (!mounted) return;
    if (conv == null) {
      showTkToast(context, 'Your chat with ${_card.name} isn’t ready yet. Try again in a moment.', error: true);
      return;
    }
    Navigator.of(context).pop<ExploreOpen>((conv: conv, tool: tool));
  }

  /// Their page on the web, in the browser.
  void _visit(String url) {
    final u = Uri.tryParse(url);
    if (u == null) return;
    unawaited(openOrSay(context, () => openInBrowser(u), 'Their page didn’t open. Try again.'));
  }

  BizPage _page() {
    final c = _card;
    final p = _p;
    final logo = c.logo ? _pictures.of(_logo(c)) : null;
    final cats = [for (final k in c.categories ?? const <String>[]) exploreCategoryNames[k] ?? k];
    final how = (c.vehicle ?? '').isNotEmpty ? 'By ${c.vehicle}' : '';
    final where = (c.deliveryAreas ?? const <String>[]).join(', ');
    return BizPage(
      name: c.name,
      face: ChatAvatar(name: c.name, logo: logo, size: 76, letterSize: 26),
      trusted: widget.trusted,
      what: [cats.firstOrNull ?? '', c.area ?? ''].where((x) => x.isNotEmpty).join(' · '),
      tagline: c.tagline ?? '',
      line: p?.line ?? '',
      openNow: p?.openNow ?? false,
      hours: p?.hours,
      photos: [
        for (var n = 0; n < c.photos; n++)
          BizPhoto(
            image: switch (_pictures.of(_photo(c, n))) { final b? => MemoryImage(b), _ => null },
            label: n < c.captions.length && c.captions[n].isNotEmpty ? c.captions[n] : 'Photo ${n + 1} of ${c.name}',
          ),
      ],
      sells: cats,
      delivers: c.delivers == true ? [how, where].where((x) => x.isNotEmpty).join(' · ').ifEmpty('Yes, for other businesses') : '',
      linked: popularLine(c) ?? '',
      address: p?.address ?? '',
      mapLink: p?.mapLink ?? '',
      visit: p?.shop ?? '',
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: ListenableBuilder(listenable: Listenable.merge([d, _pictures]), builder: (context, _) => _build(context)));

  Widget _build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 15.5, lineHeight: 1.45, color: t.muted);
    final c = _card;
    final p = _p;
    final pending = _asked ?? d.links.where((l) => l.business == c.business && l.state == 'requested' && l.askedByUs).firstOrNull;
    final incoming = d.links.where((l) => l.business == c.business && l.state == 'asked_us').firstOrNull;
    final offer = cardOffer(_state);
    final manage = d.manage;
    final linked = offer == 'message';
    final shop = p?.shop ?? '';
    Widget? button;
    Widget? under;
    Widget? over;
    switch (offer) {
      case 'connect':
        if (manage) {
          button = Semantics(
            label: 'Connect with ${c.name}',
            button: true,
            onTap: _busy ? null : _connect,
            excludeSemantics: true,
            child: TkCta(label: _busy ? 'Asking…' : 'Connect', icon: 'b-plus', waits: false, onTap: _busy ? null : _connect),
          );
        } else {
          under = Text('Not linked. An owner or admin can connect.', style: quiet);
        }
      case 'requested':
        over = _Asked(name: c.name, onWithdraw: manage && pending != null && !_busy ? () => _withdraw(pending) : null, mayWithdraw: manage && pending != null);
      case 'message':
        button = Semantics(
          label: 'Message ${c.name}',
          button: true,
          onTap: _busy ? null : () => unawaited(_open()),
          excludeSemantics: true,
          child: TkCta(label: 'Message', icon: 'b-chat', waits: false, onTap: _busy ? null : () => unawaited(_open())),
        );
      case 'asked':
        over = Padding(
          padding: const EdgeInsets.only(top: 16),
          child: Text('They asked to link with you', style: tkText(size: 16.5, weight: 550, lineHeight: 1.35, color: t.text)),
        );
        if (manage && incoming != null) {
          button = Semantics(
            label: "Accept ${c.name}'s request to link",
            button: true,
            onTap: _busy ? null : () => _answer(incoming, 'accept'),
            excludeSemantics: true,
            child: TkCta(label: 'Accept', waits: false, onTap: _busy ? null : () => _answer(incoming, 'accept')),
          );
          under = TkMiddleWords('Not now', semantics: 'Not now: say no to ${c.name}', onTap: _busy ? null : () => _answer(incoming, 'decline'));
        } else if (!manage) {
          under = Text('An owner or admin can answer.', style: quiet);
        }
    }
    final hasShop = p?.hasShop ?? false;
    return BizPageView(
      title: c.name,
      backLabel: 'Back to Find a business',
      onRefresh: _load,
      status: [if (_error != null) TkErrorBox(_error!)],
      page: _page(),
      button: button,
      under: under,
      over: over,
      actions: [
        // Before linking, their page on the web to look around; once
        // linked, their shop in our chat with them, ready to order.
        if (hasShop && linked)
          TkRoundAction(label: 'Their shop', icon: 'b-bag', semantics: 'Their shop: order from ${c.name}', onTap: () => unawaited(_open(tool: 'shop')))
        else if (hasShop && shop.isNotEmpty)
          TkRoundAction(label: 'Their shop', icon: 'b-bag', semantics: 'Their shop: look at ${c.name}’s page', onTap: () => _visit(shop)),
        if ((p?.hasBook ?? false) && linked) TkRoundAction(label: 'Book', icon: 'b-calendar', semantics: 'Book with ${c.name}', onTap: () => unawaited(_open(tool: 'book'))),
        if (shop.isNotEmpty)
          TkRoundAction(
            label: 'Share',
            icon: 'b-share',
            semantics: 'Share ${c.name}’s page',
            onTap: () => unawaited(stepOut(() => SharePlus.instance.share(ShareParams(text: '${c.name}: $shop')))),
          ),
      ],
      onMap: (p?.mapLink ?? '').isEmpty ? null : () => openOrSay(context, () => openInBrowser(Uri.parse(p!.mapLink!)), 'The map didn’t open. Try again.'),
      // Their page, when Their shop above does not open it.
      onVisit: shop.isNotEmpty && !(hasShop && !linked) ? () => _visit(shop) : null,
      onReport: p?.listed == true ? () => showTkSheet<void>(context, (_) => TkOpen(child: DiscoverReportSheet(auth: d.auth, business: c.business, name: c.name))) : null,
    );
  }
}

/// Asked already, in Connect's place: how it stands, and Withdraw for who
/// may take it back.
class _Asked extends StatelessWidget {
  const _Asked({required this.name, required this.mayWithdraw, this.onWithdraw});
  final String name;
  final bool mayWithdraw;

  /// Null while busy.
  final VoidCallback? onWithdraw;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // Large text: under the words, so none is broken.
    final under = MediaQuery.textScalerOf(context).scale(10) > 13;
    Widget withdraw(EdgeInsets room) => TkInWords(label: 'Withdraw', semantics: 'Withdraw request to $name', size: 15.5, danger: true, room: room, onTap: onWithdraw);
    return Padding(
      padding: const EdgeInsets.only(top: 18),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const TkOpenLine(),
          const SizedBox(height: 16),
          Row(
            children: [
              ExcludeSemantics(child: TkIcon('b-clock', size: 26, stroke: 1.8, color: TkLook.of(context).orangeInk)),
              const SizedBox(width: 14),
              Expanded(
                child: MergeSemantics(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('You asked to link', style: tkText(size: 16.5, weight: 550, lineHeight: 1.35, color: t.text)),
                      Text('They have not answered yet', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                    ],
                  ),
                ),
              ),
              if (mayWithdraw && !under) ...[const SizedBox(width: 12), withdraw(EdgeInsets.zero)],
            ],
          ),
          if (mayWithdraw && under) Padding(padding: const EdgeInsets.only(left: 40), child: Align(alignment: Alignment.centerLeft, child: withdraw(const EdgeInsets.fromLTRB(0, 9, 14, 9)))),
        ],
      ),
    );
  }
}

extension on String {
  String ifEmpty(String other) => isEmpty ? other : this;
}

/// Mentions.tsx: a business not linked, picked from "@", shown by its
/// Explore card (with Connect, Withdraw, or Accept); its conversation by
/// [onOpen] once linked.
Future<void> showExploreCard(BuildContext context, ChatsData chats, ExploreCard card, {ValueChanged<LinkConversation>? onOpen}) =>
    showTkModal<void>(context, title: card.name, builder: (_) => _OneCard(chats: chats, card: card, onOpen: onOpen));

class _OneCard extends StatefulWidget {
  const _OneCard({required this.chats, required this.card, this.onOpen});
  final ChatsData chats;
  final ExploreCard card;
  final ValueChanged<LinkConversation>? onOpen;

  @override
  State<_OneCard> createState() => _OneCardState();
}

class _OneCardState extends State<_OneCard> {
  late final _pictures = _Pictures(widget.chats.auth.transport);
  late String _state = widget.card.state;
  BusinessLink? _asked;
  bool _busy = false;
  String? _error;

  ChatsData get d => widget.chats;
  ExploreCard get c => widget.card;

  @override
  void dispose() {
    _pictures.dispose();
    super.dispose();
  }

  Future<void> _run(Future<String> Function() f) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final said = await f();
      if (mounted) showTkToast(context, said);
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: d,
      builder: (context, _) {
        final pending = _asked ?? d.links.where((l) => l.business == c.business && l.state == 'requested' && l.askedByUs).firstOrNull;
        final incoming = d.links.where((l) => l.business == c.business && l.state == 'asked_us').firstOrNull;
        return Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            _Card(
              card: c,
              categories: [for (final k in c.categories ?? const <String>[]) exploreCategoryNames[k] ?? k],
              offer: cardOffer(_state),
              manage: d.manage,
              busy: _busy,
              pictures: _pictures,
              canWithdraw: pending != null,
              onConnect: () => _run(() async {
                final out = await d.auth.transport.send('POST', '/v1/links', body: {'business': c.business, 'role': 'both'});
                _asked = out is Map && out['link'] is Map ? BusinessLink.fromJson((out['link'] as Map).cast<String, dynamic>()) : null;
                _state = 'requested';
                unawaited(d.load());
                return 'Asked ${c.name} to link';
              }),
              onWithdraw: pending == null
                  ? null
                  : () => _run(() async {
                      await d.auth.transport.send('POST', '/v1/links/${Uri.encodeComponent(pending.id)}/cancel', body: const {});
                      _asked = null;
                      _state = 'none';
                      unawaited(d.load());
                      return 'Request withdrawn';
                    }),
              onMessage: () async {
                var conv = d.conversations.where((x) => x.business == c.business).firstOrNull;
                if (conv == null) {
                  await d.load();
                  conv = d.conversations.where((x) => x.business == c.business).firstOrNull;
                }
                if (!context.mounted) return;
                Navigator.of(context).pop();
                if (conv != null) widget.onOpen?.call(conv);
              },
              onAnswer: incoming == null
                  ? null
                  : (a) => _run(() async {
                      final why = await d.answer(incoming, a);
                      if (why != null) throw ApiError(0, {'error': why});
                      _state = a == 'accept' ? 'active' : 'none';
                      return a == 'accept' ? 'Linked with ${c.name}' : 'Request declined';
                    }),
            ),
            if (_error != null) TkErrorBox(_error!),
          ],
        );
      },
    );
  }
}

/// The categories it is found by in Explore: pick one or two. A business
/// already findable with none is asked to.
class CategoryPicker extends StatelessWidget {
  const CategoryPicker({super.key, required this.chosen, required this.asked, this.onChanged});
  final List<String> chosen;
  final bool asked;
  final ValueChanged<List<String>>? onChanged;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('What you sell', style: tkText(size: 13, weight: 600, color: t.text)),
        Text(
          asked ? 'Pick one or two, so businesses looking for them find you.' : 'One or two. Businesses find you by them in Explore.',
          style: tkText(size: 12.5, color: asked ? t.text : t.muted),
        ),
        const SizedBox(height: 8),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final MapEntry(:key, :value) in exploreCategoryNames.entries)
              Builder(
                builder: (context) {
                  final on = chosen.contains(key);
                  final full = !on && chosen.length >= 2;
                  final tap = onChanged == null || full ? null : () => onChanged!(on ? chosen.where((k) => k != key).toList() : [...chosen, key]);
                  return Semantics(
                    button: true,
                    selected: on,
                    enabled: tap != null,
                    label: value,
                    excludeSemantics: true,
                    onTap: tap,
                    child: TkPress(
                      onTap: tap,
                      child: Opacity(
                        opacity: full ? 0.45 : 1,
                        child: Container(
                          constraints: const BoxConstraints(minHeight: 40),
                          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
                          decoration: BoxDecoration(
                            color: on ? (dark ? t.brandDark : t.brand) : t.panel,
                            borderRadius: BorderRadius.circular(999),
                            border: Border.all(color: on ? const Color(0x00000000) : t.border),
                          ),
                          child: Text(value, style: tkText(size: 13.5, weight: 600, color: on ? (dark ? t.brandDarkText : t.brandDark) : t.text)),
                        ),
                      ),
                    ),
                  );
                },
              ),
          ],
        ),
      ],
    );
  }
}


/// A business just made findable with no category: asked what it sells, so
/// the chips find it (E-S6). Nothing is asked when it has some, or the
/// profile cannot be read.
Future<void> askCategories(BuildContext context, Transport t) async {
  Map<String, dynamic> p;
  try {
    p = (await t.send('GET', '/v1/business-profile') as Map).cast<String, dynamic>();
  } on Object {
    return;
  }
  if (((p['categories'] as List?) ?? const []).isNotEmpty || !context.mounted) return;
  await showTkModal<void>(context, title: 'What do you sell?', builder: (context) => _AskCategories(transport: t, profile: p));
}

class _AskCategories extends StatefulWidget {
  const _AskCategories({required this.transport, required this.profile});
  final Transport transport;
  final Map<String, dynamic> profile;

  @override
  State<_AskCategories> createState() => _AskCategoriesState();
}

class _AskCategoriesState extends State<_AskCategories> {
  List<String> _cats = const [];
  bool _busy = false;
  String? _error;

  Future<void> _save() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      // The words as they are now (read again: another phone may have
      // changed them while this was open), with the categories.
      final p = (await widget.transport.send('GET', '/v1/business-profile') as Map).cast<String, dynamic>();
      await widget.transport.send('PUT', '/v1/business-profile', body: {
        'name': p['name'] ?? '',
        'tagline': p['tagline'] ?? '',
        'area': p['area'] ?? '',
        'about': p['about'] ?? '',
        'delivers': p['delivers'] == true,
        'vehicle': p['vehicle'] ?? '',
        'delivery_areas': p['delivery_areas'] ?? const <String>[],
        'categories': _cats,
      });
      if (!mounted) return;
      Navigator.of(context).pop();
      showTkToast(context, 'Saved');
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.message);
    } on Offline {
      if (mounted) setState(() => _error = 'You’re offline. Try again when you’re back online.');
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    mainAxisSize: MainAxisSize.min,
    children: [
      CategoryPicker(chosen: _cats, asked: true, onChanged: _busy ? null : (v) => setState(() => _cats = v)),
      if (_error != null) Padding(padding: const EdgeInsets.only(top: 12), child: TkErrorBox(_error!)),
      const SizedBox(height: 16),
      Row(
        mainAxisAlignment: MainAxisAlignment.end,
        children: [
          TkPlainButton(label: 'Not now', onTap: _busy ? null : () => Navigator.of(context).pop()),
          const SizedBox(width: 8),
          TkPlainButton(label: 'Save', primary: true, onTap: _busy || _cats.isEmpty ? null : _save),
        ],
      ),
    ],
  );
}
