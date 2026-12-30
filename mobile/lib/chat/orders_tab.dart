// The home's Orders tab: the queue of a busy day (docs/spec/busy-day.md,
// phase 2; docs/spec/mobile-app-look.md, "The Orders tab queue"). Under the
// title the day so far ("214 today · ₦1,284,000"); the stages as chips with
// their counts (the business's own names: To accept, Preparing, Ready…),
// landing on To accept, or on the first open stage with work when nothing
// is to accept; filters (Paid, Pay on delivery, Linked businesses,
// Customers); then one list of customers' and linked businesses' orders in
// that stage, oldest first, 50 at a time with Show more. A row is opened
// with a tap, moved on with a swipe right (Undo in the toast), offers its
// actions with a swipe left, and is selected with a hold: several then act
// at once from the dark bar at the bottom (Accept 3, Take 10, Mark Ready).
// Under the queue: orders sent to customers (Waiting for the customer),
// orders to suppliers (Buying from suppliers), and the full histories
// (Older orders). Read again every 30 seconds while the tab is open. The
// round + at the bottom right opens New order, Record a sale, Stock in and
// Booking in an arc (new_order.dart). A business with several places
// (phase 7, order_places.dart) has a place chip over the stages: All
// places, or one, read with ?place=; under All places each row names its
// place.

import 'dart:async';

import 'package:flutter/semantics.dart' show CustomSemanticsAction;
import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/openers.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/arc_menu.dart';
import '../kit/fab.dart';
import '../kit/icon.dart';
import '../kit/notice.dart' show showTkToast, tkNoticeBox, tkNoticeWords;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/market.dart' show TkPickChip;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/look.dart' show TkFace;
import '../kit/open_money.dart' show showTkOpenSheet, tkOnLine;
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkKitField;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bookings_page.dart' show BookingsPage;
import 'made_daily.dart' show PartRefundsCallout, PartRefundsPage, ToMakePage, partRefundsWords;
import 'new_order.dart';
import 'orders_settings.dart' show OrdersSettingsPage, anyAutoAccept, orderSettingsApi;
import 'order_decide.dart';
import 'order_places.dart' show moveOrderToPlace, pickOrderPlace, toAcceptWords;
import 'order_take.dart' show openOrderStages;
import 'sell_sheet.dart' show showSellSheet;
import 'stock_page.dart' show StockPage;
import 'purchases_page.dart' show SuppliesPage, openPurchase, purchaseStatus, sellerLine;
import 'storefront_orders_page.dart' show StorefrontOrderPage, StorefrontOrdersPage, relativeAge;
import '../api/api.g.dart' show AskOrderDraftRequest, OrderDraft;
import 'trade_orders_page.dart' show TradeOrderPage, TradeOrdersPage, linesWords;
import 'groups.dart' show askSure, pickAction;
import 'order_pay_words.dart' show orderToBePaid;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

/// How many orders to suppliers (and to customers waiting) the tab shows
/// before "See all".
const ordersShown = 5;

/// How many orders "Take 10" takes, and a page of the queue.
const takeAtOnce = 10;
const queuePage = 50;

/// An order to a supplier waits for us: a draft to send, their draft or
/// change to answer, a delivery to say what came of.
bool purchaseWaiting(Map<String, dynamic> p) =>
    p['status'] == 'drafted' ||
    p['seller_status'] == 'proposed' ||
    p['seller_status'] == 'changed' ||
    // Accepted, and to be paid now.
    orderToBePaid(p) ||
    (p['seller_status'] == 'delivered' && _str(p['short_at']).isEmpty && p['status'] != 'received' && p['status'] != 'cancelled');

/// Done ones (delivered, received, cancelled, declined) are not shown in
/// the tab: their screens have them.
bool _open(String status) => !const {'delivered', 'received', 'cancelled', 'declined', 'completed', 'refunded', 'collected'}.contains(status);

/// Those waiting first, then the newest; the done ones left out.
List<Map<String, dynamic>> firstWaiting(List<Map<String, dynamic>> list, bool Function(Map<String, dynamic>) waiting) {
  final open = list.where((o) => _open(_str(o['status'])) || waiting(o)).toList();
  return [...open.where(waiting), ...open.where((o) => !waiting(o))];
}

/// Where an order to a supplier stands: ours to answer, sent to them, or
/// on its way to us.
String? buyStage(Map<String, dynamic> p) {
  if (purchaseWaiting(p)) return 'answer';
  final seller = _str(p['seller_status']);
  if (p['status'] == 'part_received' || seller == 'dispatched') return 'coming';
  if (const {'sent', 'confirmed'}.contains(p['status'])) return 'sent';
  return null;
}

/// How long an order has waited: "2 hours", "3 days".
String waitedWords(String iso, DateTime now) {
  final t = DateTime.tryParse(iso);
  if (t == null) return '';
  final m = now.difference(t).inMinutes;
  if (m < 1) return 'a moment';
  if (m < 60) return '$m min';
  final h = m ~/ 60;
  if (h < 24) return h == 1 ? '1 hour' : '$h hours';
  final d = h ~/ 24;
  return d == 1 ? '1 day' : '$d days';
}

/// The queue's tabs shown: never Cancelled; Waiting for the customer only
/// when it holds orders.
List<Map<String, dynamic>> queueTabsShown(List<Map<String, dynamic>> tabs) => [
  for (final t in tabs)
    if (t['stage'] != 'cancelled' && !(t['stage'] == 'awaiting' && _int(t['orders']) == 0)) t,
];

/// Where the queue lands: To accept, or, with nothing to accept, the first
/// open stage that holds orders (no empty page while there is work
/// elsewhere).
String queueLanding(List<Map<String, dynamic>> tabs) {
  int n(String s) => _int(tabs.where((t) => t['stage'] == s).firstOrNull?['orders']);
  if (n('to_accept') > 0) return 'to_accept';
  for (final t in tabs) {
    final s = _str(t['stage']);
    if (openOrderStages.contains(s) && _int(t['orders']) > 0) return s;
  }
  return 'to_accept';
}

/// The one mark a queue row carries, and whether it is in the accent (the
/// person's own): I'm on it, someone else on it, accepted by itself, how
/// it is paid, a note.
({String words, bool mine})? queueMark(Map<String, dynamic> r) {
  final taken = r['taken'];
  if (taken is Map) {
    if (taken['mine'] == true) return (words: 'I’m on it', mine: true);
    final first = _str(taken['name']).split(' ').first;
    return (words: '${first.isEmpty ? 'Someone' : first} is on it', mine: false);
  }
  if (r['accepted_by_itself'] == true) return (words: 'Accepted by itself', mine: false);
  final paid = switch (r['payment']) {
    'paid' => 'Paid',
    'part_paid' => 'Part-paid',
    'on_delivery' => 'Pay on delivery',
    'credit' => 'Credit',
    _ => null,
  };
  if (paid != null) return (words: paid, mine: false);
  if (r['note'] == true) return (words: 'Note', mine: false);
  return null;
}

/// What a batch did, said in the toast: "Accepted 3", "Accepted 2. 1 not:
/// Cas is on it.", "Moved 3 to Ready", "None taken. 2 not: Ada is on it.".
/// Whether it can be marked delivered now: its next step is, or it is a
/// linked business's, ready or on the way.
bool canFinish(Map<String, dynamic> r) => r['next'] == 'done' || (r['linked'] == true && const {'ready', 'on_the_way'}.contains(r['stage']));

String batchWords(String action, int moved, List<Map<String, dynamic>> notMoved, {String to = ''}) {
  final (done, none) = switch (action) {
    'accept' => ('Accepted $moved', 'None accepted'),
    'decline' => ('Declined $moved', 'None declined'),
    'take' => ('You’re on $moved', 'None taken'),
    'let_go' => ('Let go of $moved', 'None let go'),
    'done' => ('Delivered $moved', 'None delivered'),
    'deliver_self' => ('You’re delivering $moved', 'None taken out'),
    'tell_ready' => (moved == 1 ? 'The customer is told it’s ready' : '$moved customers are told', 'None told'),
    _ => ('Moved $moved${to.isEmpty ? '' : ' to $to'}', 'None moved'),
  };
  final head = moved == 0 ? none : done;
  if (notMoved.isEmpty) return head;
  var why = _str(notMoved.first['why']).trim();
  if (why.isNotEmpty && !why.endsWith('.')) why = '$why.';
  return '$head. ${notMoved.length} not${why.isEmpty ? '' : ': $why'}';
}

class OrdersTab extends StatelessWidget {
  const OrdersTab({super.key, required this.auth, this.now});
  final Auth auth;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Orders(this));
}

class _Orders extends StatefulWidget {
  const _Orders(this.tab);
  final OrdersTab tab;

  @override
  State<_Orders> createState() => _OrdersTabState();
}

class _OrdersTabState extends State<_Orders> with Polling {
  OrdersTab get _tab => widget.tab;
  List<Map<String, dynamic>>? _purchases;
  bool _noSuppliers = false;
  String? _purchasesError;

  /// Orders sent to customers, waiting for their answer.
  List<OrderDraft> _asked = const [];

  /// The day so far.
  int _todayOrders = 0;
  int _todayKobo = 0;

  /// The queue: its tabs, the stage shown, its rows so far and where the
  /// next page starts.
  List<Map<String, dynamic>> _tabs = const [];
  String _stage = 'to_accept';
  List<Map<String, dynamic>> _rows = const [];
  String? _cursor;
  bool _queueRead = false;

  /// No queue on this server (404): the tab is as before without it.
  bool _noQueue = false;
  String? _queueError;

  /// Landed already (on To accept or the first stage with work); a stage
  /// picked by the person is kept.
  bool _landed = false;
  bool _more = false;
  int _pages = 1;

  /// The newest read of the queue: an older one answering late is dropped.
  int _reads = 0;

  /// The places the person works, when more than one (today's `places`),
  /// and the one shown ('': all of them).
  List<Map<String, dynamic>> _places = const [];
  String _place = '';

  /// The filters: payment (paid, on_delivery) and kind (linked, customer).
  String? _payment;
  String? _kind;

  /// Selecting several (a row held, or Select): their references.
  bool _selecting = false;
  final _selected = <String>{};

  /// A press's key, the same when the same press is sent again.
  final _key = RequestKey(prefix: 'batch');
  bool _busy = false;

  /// The round +'s arc, while open.
  final _plus = LayerLink();
  TkArcMenu? _menu;

  Auth get _auth => _tab.auth;
  DateTime get _now => (_tab.now ?? DateTime.now)();

  bool get _seesQueue => _auth.can('storefront.manage|order.handle');
  bool get _seesPurchases => _auth.can('table.read');

  /// Who may change how orders are worked (Orders settings).
  bool get _setsOrders => _auth.can('storefront.manage');

  /// Some place accepts every order by itself (read for who may see the
  /// settings): To accept's empty line says so.
  bool _autoAccept = false;

  /// Something to make today (To make today's way in: the day's
  /// `to_make`, items made daily or to order) and the money to send back
  /// for items taken off paid orders (phase 5).
  bool _toMake = false;
  String? _sendBack;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), () => _load(poll: true));
  }

  @override
  void dispose() {
    final m = _menu;
    _menu = null;
    m?.close(now: true);
    super.dispose();
  }

  /// Whether one of the business's areas is on (Settings, Business
  /// areas): on unless the server says it is off.
  bool _area(String key) => _auth.me?.areas?[key] != false;

  /// What the round + offers, as the person may use them and the business
  /// has the area on: New order (who handles orders; Orders), Record a sale
  /// and Stock in (who keeps the stock; Stock), Booking (who looks after
  /// the page's bookings; the shop).
  List<TkArcItem> _plusItems() => [
    if (_auth.can('storefront.manage|order.handle') && _area('orders')) TkArcItem(label: 'New order', icon: 'b-cart', onTap: () => unawaited(_newOrder())),
    if (_auth.can('table.edit') && _area('stock'))
      TkArcItem(label: 'Record a sale', icon: 'b-receipt', onTap: () => unawaited(showSellSheet(context, auth: _auth, onSold: () => unawaited(_load())))),
    if (_auth.can('table.edit') && _area('stock')) TkArcItem(label: 'Stock in', icon: 'b-box', onTap: () => unawaited(_go(StockPage(auth: _auth, backLabel: 'Back to Orders')))),
    if (_auth.can('storefront.manage') && _area('storefront')) TkArcItem(label: 'Booking', icon: 'b-calendar', onTap: () => unawaited(_go(BookingsPage(auth: _auth)))),
  ];

  /// The + tapped: its arc, fanned up and to the left; one item opens at
  /// once.
  void _tapPlus(BuildContext button) {
    final open = _menu;
    if (open != null) {
      open.close();
      return;
    }
    final items = _plusItems();
    if (items.length == 1) return items.single.onTap();
    late final TkArcMenu menu;
    menu = showTkArcMenu(
      button,
      link: _plus,
      label: 'New menu',
      from: tkFabArcFrom,
      to: tkFabArcTo,
      most: tkFabArcRadius,
      anchor: (context, open) => TkFabFace(open: open),
      onClosed: () {
        if (mounted && identical(_menu, menu)) setState(() => _menu = null);
      },
      items: items,
    );
    setState(() => _menu = menu);
  }

  /// New order: sent, their chat opens with it; confirmed, said here.
  Future<void> _newOrder() async {
    final r = await openNewOrder(context, _auth, now: _tab.now);
    if (!mounted) return;
    unawaited(_load());
    if (r == null) return;
    switch (r.done) {
      case NewOrderDone.sent:
        Openers.customer?.call(context, r.chatId);
        showTkToast(context, 'Sent to ${r.name} to confirm');
      case NewOrderDone.confirmed:
        final undo = r.cashUndo;
        showTkToast(
          context,
          confirmedWords(r.name, r.notTold, pay: r.pay),
          error: r.notTold != null,
          // Paid in cash by mistake: the payment and its cash taken back.
          action: undo == null ? null : 'Undo',
          onAction: undo == null ? null : () => unawaited(_undoCash(undo)),
        );
      case NewOrderDone.open:
        Openers.customer?.call(context, r.chatId);
    }
  }

  /// Undo on "Order confirmed, paid in cash": the order stays, not paid.
  Future<void> _undoCash(String draft) async {
    try {
      await _auth.api.undoOrderDraftCash(id: draft);
      if (mounted) showTkToast(context, 'Cash payment undone. The order is waiting for its money');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) unawaited(_load());
  }

  /// Everything the tab shows, read again. A poll reads the counts and the
  /// queue's first page only, and leaves a selection in progress alone.
  Future<void> _load({bool poll = false}) async {
    final t = _auth.transport;
    await Future.wait([
      if (_seesQueue)
        () async {
          try {
            final r = await _auth.api.listAskedOrderDrafts(status: 'asked');
            if (mounted) setState(() => _asked = r.orders);
          } on Object catch (_) {
            // Not on this server yet, or not now: the section waits.
          }
        }(),
      if (_seesQueue)
        () async {
          try {
            final r = _map(await t.send('GET', '/v1/orders/today', query: {'place': ?(_place.isEmpty ? null : _place)}));
            if (!mounted) return;
            final places = _maps(r['places']);
            setState(() {
              (_todayOrders = _int(r['orders']), _todayKobo = _int(r['total_kobo']), _toMake = r['to_make'] == true);
              _places = places.length > 1 ? places : const [];
            });
            // The place shown is gone (closed, or no longer theirs): all.
            if (_place.isNotEmpty && !_places.any((p) => _str(p['id']) == _place)) _pickPlace('');
          } on Object catch (_) {
            // The day's line waits.
          }
        }(),
      if (_seesQueue) _readQueue(poll: poll),
      if (_setsOrders && !poll)
        () async {
          try {
            final r = _map(await t.send('GET', orderSettingsApi));
            if (mounted) setState(() => _autoAccept = anyAutoAccept(_maps(r['places'])));
          } on Object catch (_) {
            // Not on this server yet: To accept's line as before.
          }
        }(),
      if (_setsOrders)
        () async {
          try {
            final r = _map(await t.send('GET', '/v1/storefront/part-refunds'));
            if (mounted) setState(() => _sendBack = partRefundsWords(_maps(r['part_refunds'])));
          } on Object catch (_) {
            // Not on this server: no note.
          }
        }(),
      if (_seesPurchases)
        () async {
          try {
            final r = _map(await t.send('GET', '/v1/stock/purchases'));
            if (mounted) setState(() => (_purchases = _maps(r['purchases']), _purchasesError = null, _noSuppliers = false));
          } on ApiError catch (e) {
            // No suppliers on this Taskiem (no text messages): no section.
            if (mounted) setState(() => e.status == 503 ? (_purchases = const [], _noSuppliers = true, _purchasesError = null) : _purchasesError = e.message);
          } on Object catch (e) {
            if (mounted) setState(() => _purchasesError = errorWords(e));
          }
        }(),
    ]);
  }

  Map<String, String> _query(String stage, {String? cursor}) => {
    'stage': stage,
    'place': ?(_place.isEmpty ? null : _place),
    'payment': ?_payment,
    'kind': ?_kind,
    'cursor': ?cursor,
    'limit': '$queuePage',
  };

  /// The queue's first page of the stage shown (and its tabs); landing,
  /// the first time, where the work is.
  Future<void> _readQueue({bool poll = false}) async {
    final read = ++_reads;
    try {
      final r = _map(await _auth.transport.send('GET', '/v1/orders/queue', query: _query(_stage)));
      if (!mounted || read != _reads) return;
      final tabs = _maps(r['tabs']);
      if (!_landed) {
        _landed = true;
        final land = queueLanding(tabs);
        if (land != _stage) {
          setState(() => (_tabs = tabs, _stage = land));
          await _readQueue();
          return;
        }
      }
      final fresh = _maps(r['orders']);
      setState(() {
        _tabs = tabs;
        _noQueue = false;
        _queueError = null;
        _queueRead = true;
        // Selecting: the rows stay as they are, so what is chosen stays.
        if (poll && _selecting) return;
        if (poll && _pages > 1) {
          // Later pages kept under the first page read again.
          final seen = {for (final o in fresh) _str(o['reference'])};
          _rows = [...fresh, ..._rows.skip(queuePage).where((o) => !seen.contains(_str(o['reference'])))];
          return;
        }
        _rows = fresh;
        _cursor = _str(r['next_cursor']).isEmpty ? null : _str(r['next_cursor']);
        _pages = 1;
      });
    } on ApiError catch (e) {
      if (!mounted || read != _reads) return;
      setState(() => e.status == 404 ? (_noQueue = true, _queueError = null) : (_queueError = e.message, _queueRead = true));
    } on Object catch (e) {
      if (mounted && read == _reads) setState(() => (_queueError = errorWords(e), _queueRead = true));
    }
  }

  /// Show more: the next page under the rows.
  Future<void> _showMore() async {
    final cursor = _cursor;
    if (cursor == null || _more) return;
    setState(() => _more = true);
    final read = _reads;
    try {
      final r = _map(await _auth.transport.send('GET', '/v1/orders/queue', query: _query(_stage, cursor: cursor)));
      if (mounted && read == _reads) {
        final seen = {for (final o in _rows) _str(o['reference'])};
        setState(() {
          _rows = [..._rows, ..._maps(r['orders']).where((o) => !seen.contains(_str(o['reference'])))];
          _cursor = _str(r['next_cursor']).isEmpty ? null : _str(r['next_cursor']);
          _pages++;
        });
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _more = false);
  }

  /// Another stage or filter: its first page, the selection put away.
  void _show({String? stage, String? payment, String? kind, bool filters = false}) {
    setState(() {
      if (stage != null) _stage = stage;
      if (filters) {
        _payment = payment;
        _kind = kind;
      }
      _landed = true;
      _rows = const [];
      _cursor = null;
      _queueRead = false;
      _pages = 1;
      _selecting = false;
      _selected.clear();
    });
    unawaited(_readQueue());
  }

  /// The place chip tapped: All places and each place, with how many are
  /// to accept at each (read as it opens; names alone when that fails).
  Future<void> _choosePlace() async {
    final lines = <String, String>{};
    try {
      final counts = await Future.wait([
        for (final p in _places) _auth.transport.send('GET', '/v1/orders/today', query: {'place': _str(p['id'])}),
      ]).timeout(const Duration(seconds: 3));
      var all = 0;
      for (final (i, r) in counts.indexed) {
        final n = _int(_map(r)['need_you']);
        all += n;
        lines[_str(_places[i]['id'])] = toAcceptWords(n);
      }
      lines[''] = toAcceptWords(all);
    } on Object catch (_) {
      lines.clear();
    }
    if (!mounted) return;
    final pick = await pickOrderPlace(context, places: _places, now: _place, all: true, lines: lines);
    if (pick != null && pick != _place) _pickPlace(pick);
  }

  /// Another place: its day and its queue, from its first page.
  void _pickPlace(String place) {
    setState(() => _place = place);
    _show();
    unawaited(_load());
  }

  /// A place's name by its id ('' when not known).
  String _placeName(String id) => _str(_places.where((p) => _str(p['id']) == id).firstOrNull?['name']);

  Future<void> _go(Widget page) async {
    await tkPush<void>(context, page);
    await _load();
  }

  Future<void> _then(Future<void> f) async {
    await f;
    await _load();
  }

  String _stageName(String stage) => _str(_tabs.where((t) => t['stage'] == stage).firstOrNull?['name']).isNotEmpty
      ? _str(_tabs.firstWhere((t) => t['stage'] == stage)['name'])
      : switch (stage) {
          'to_accept' => 'To accept',
          'awaiting' => 'Waiting for the customer',
          'working' => 'Preparing',
          'working2' => 'Preparing',
          'ready' => 'Ready',
          'on_the_way' => 'On the way',
          'done' => 'Done',
          _ => 'Cancelled',
        };

  bool get _working => _stage == 'working' || _stage == 'working2';

  // --- acting on orders ---

  /// One action on [refs] (POST /v1/orders/batch), said in a toast, then
  /// the tab read again. The press's key is kept until the server answers,
  /// so the same press sent again is not done twice.
  Future<void> _batch(String action, List<String> refs, {String to = '', String? note}) async {
    if (refs.isEmpty || _busy) return;
    setState(() => _busy = true);
    final body = <String, dynamic>{'action': action, 'references': refs, 'note': ?note};
    final key = _key.of(body);
    try {
      final r = _map(await _auth.transport.send('POST', '/v1/orders/batch', body: {...body, 'key': key}));
      _key.done();
      final moved = (r['moved'] as List? ?? const []).length;
      final not = _maps(r['not_moved']);
      if (mounted) showTkToast(context, batchWords(action, moved, not, to: to), error: moved == 0 && not.isNotEmpty);
      if (mounted) setState(_endSelection);
    } on ApiError catch (e) {
      _key.done();
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      // Not answered (no connection): the same press keeps its key.
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
    if (mounted) await _load();
  }

  /// Orders as the sheet that asks shows them.
  List<DecideOrder> _toAsk(List<Map<String, dynamic>> rows) => [
    for (final r in rows)
      () {
        final mark = queueMark(r);
        return (who: _who(r), items: _str(r['items']), kobo: _int(r['total_kobo']), mark: mark?.words, paid: mark?.words == 'Paid', reference: _str(r['reference']));
      }(),
  ];

  /// Decline, asked first.
  Future<void> _decline(List<Map<String, dynamic>> rows) async {
    if (rows.isEmpty) return;
    final sure = await askOrders(context, _toAsk(rows), decline: true);
    if (sure && mounted) await _batch('decline', [for (final r in rows) _str(r['reference'])]);
  }

  /// Accept, asked first however it was asked for (the row's button, a
  /// swipe, its actions, a selection): it cannot be undone.
  Future<void> _accept(List<Map<String, dynamic>> rows) async {
    if (rows.isEmpty || _busy) return;
    final one = rows.length == 1 ? rows.single : null;
    final sure = await askOrders(context, _toAsk(rows));
    if (!sure || !mounted) return;
    if (one != null && !_selecting) {
      await _single('accept', one, said: 'Accepted ${_str(one['reference'])}');
    } else {
      await _batch('accept', [for (final r in rows) _str(r['reference'])]);
    }
  }

  /// A swipe right: the order to its next stage, with Undo; one to accept
  /// is accepted, asked first.
  Future<void> _swipeRight(Map<String, dynamic> r) async {
    final stage = _str(r['stage']);
    if (stage == 'to_accept') {
      await _accept([r]);
      return;
    }
    final next = _str(r['next']);
    if (next.isEmpty) return;
    // Delivered is not undone (the server does not take an order back
    // from done): no Undo for it.
    if (next == 'deliver_self') {
      await _single(next, r, said: 'You have ${_str(r['reference'])}. The customer is told it’s on the way', undo: stage);
      return;
    }
    // To collect, and the customer not told yet: a message is not taken back.
    if (next == 'tell_ready') {
      await _single(next, r, said: 'The customer is told ${_str(r['reference'])} is ready');
      return;
    }
    await _single(next, r, said: 'Moved to ${_str(r['next_name']).isEmpty ? _stageName(next) : _str(r['next_name'])}', undo: next == 'done' ? null : stage);
  }

  /// One order's action from its swipe or its sheet, said in the toast;
  /// [undo], the stage it was in, puts it back.
  Future<void> _single(String action, Map<String, dynamic> r, {required String said, String? undo}) async {
    if (_busy) return;
    final ref = _str(r['reference']);
    setState(() => _busy = true);
    final body = <String, dynamic>{'action': action, 'references': [ref]};
    final key = _key.of(body);
    try {
      final a = _map(await _auth.transport.send('POST', '/v1/orders/batch', body: {...body, 'key': key}));
      _key.done();
      final not = _maps(a['not_moved']);
      if (!mounted) return;
      if (not.isNotEmpty) {
        showTkToast(context, _str(not.first['why']).isEmpty ? 'Not moved' : _str(not.first['why']), error: true);
      } else {
        showTkToast(
          context,
          said,
          action: undo == null ? null : 'Undo',
          onAction: undo == null ? null : () => unawaited(_moveBack(ref, undo)),
        );
      }
    } on ApiError catch (e) {
      _key.done();
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
    if (mounted) await _load();
  }

  /// Undo: the order back in the stage it was in.
  Future<void> _moveBack(String ref, String stage) async {
    try {
      await _auth.transport.send('POST', '/v1/orders/${Uri.encodeComponent(ref)}/move', body: {'stage': stage, 'back': true});
      if (mounted) showTkToast(context, 'Back in ${_stageName(stage)}');
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) await _load();
  }

  /// A swipe left: the order's own actions.
  Future<void> _actions(Map<String, dynamic> r) async {
    final ref = _str(r['reference']);
    final stage = _str(r['stage']);
    final next = _str(r['next']);
    final nextName = _str(r['next_name']).isEmpty ? _stageName(next) : _str(r['next_name']);
    final mine = _map(r['taken'])['mine'] == true;
    final open = openOrderStages.contains(stage);
    final pick = await pickAction(
      context,
      title: '${_who(r)} · $ref',
      actions: [
        ('open', 'Open', 'b-box', false),
        if (open) mine ? ('let_go', 'Let go', 'b-hand', false) : ('take', 'I’m on it', 'b-hand', false),
        if (stage == 'to_accept') ...[('accept', 'Accept', 'b-check', false), ('decline', 'Decline', 'b-x', true)],
        if (stage != 'to_accept' && open && next.isNotEmpty && next != 'done') ('move', switch (next) { 'deliver_self' => 'I’ll deliver it myself', 'tell_ready' => 'Tell them it’s ready', _ => 'Move to $nextName' }, next == 'deliver_self' ? 'b-truck' : 'b-arrow', false),
        // Delivered only once it is out, with a rider or the business.
        if (open && canFinish(r)) ('done', r['fulfilment'] == 'pickup' ? 'Collected' : 'Delivered', 'b-truck', false),
        // Handed to another of the person's places (phase 7).
        if (open && _places.length > 1) ('place', 'Move to another place', 'b-store', false),
      ],
    );
    if (!mounted || pick == null) return;
    switch (pick) {
      case 'open':
        await _openRow(r);
      case 'take':
        await _single('take', r, said: 'You’re on $ref');
      case 'let_go':
        await _single('let_go', r, said: 'Let go of $ref');
      case 'accept':
        await _accept([r]);
      case 'decline':
        await _decline([r]);
      case 'move':
        await _single(
          next,
          r,
          said: switch (next) {
            'deliver_self' => 'You have $ref. The customer is told it’s on the way',
            'tell_ready' => 'The customer is told $ref is ready',
            _ => 'Moved to $nextName',
          },
          undo: next == 'tell_ready' ? null : stage,
        );
      case 'done':
        await _single('done', r, said: 'Delivered $ref');
      case 'place':
        final to = await moveOrderToPlace(context, auth: _auth, reference: ref, places: _places, now: _str(r['place_id']));
        if (to != null && mounted) await _load();
    }
  }

  Future<void> _openRow(Map<String, dynamic> r) => r['linked'] == true
      ? _go(TradeOrderPage(auth: _auth, id: _str(r['id']), placeId: _str(r['place_id'])))
      : _go(StorefrontOrderPage(auth: _auth, reference: _str(r['reference']), now: _tab.now, backLabel: 'Back to Orders', placeId: _str(r['place_id'])));

  String _who(Map<String, dynamic> r) => _str(r['who']).isEmpty ? (r['linked'] == true ? 'A business' : 'A customer') : _str(r['who']);

  void _endSelection() {
    _selecting = false;
    _selected.clear();
  }

  void _toggle(String ref) => setState(() {
    _selecting = true;
    if (!_selected.remove(ref)) _selected.add(ref);
  });

  /// Take 10: the first orders nobody is on.
  List<String> get _free => [
    for (final r in _rows)
      if (r['taken'] == null) _str(r['reference']),
  ].take(takeAtOnce).toList();

  // --- drawing ---

  @override
  Widget build(BuildContext context) {
    final queue = _seesQueue && !_noQueue;
    final none = !_seesQueue && !_seesPurchases;
    final plus = _plusItems().isNotEmpty && !_selecting;
    final tabs = queueTabsShown(_tabs);
    final screen = TkScreen(
      title: 'Orders',
      back: false,
      onRefresh: _load,
      actions: [
        if (_setsOrders)
          TkHeadButton(icon: 'b-gear', label: 'Orders settings', onTap: () => unawaited(_go(OrdersSettingsPage(auth: _auth)))),
      ],
      under: queue ? _head(tabs) : null,
      children: [
        if (none) const TkEmpty(icon: 'orders', title: 'No orders for you here', line: 'Someone who looks after orders or stock sees them.'),
        if (_sendBack != null) PartRefundsCallout(words: _sendBack!, onTap: () => unawaited(_go(PartRefundsPage(auth: _auth)))),
        if (queue) ..._queue(),
        if (_seesQueue && _asked.isNotEmpty) _waitingSection(_now),
        if (_seesPurchases && !_noSuppliers) _purchasesSection(_purchases == null ? const [] : firstWaiting(_purchases!, purchaseWaiting)),
        if (_seesQueue) _older(),
        // Room under the last row for the round + or the selection's bar.
        if (_selecting) const SizedBox(height: 120) else if (plus) const SizedBox(height: 56),
      ],
    );
    return Stack(
      children: [
        Positioned.fill(child: screen),
        if (plus)
          Positioned(
            right: 16,
            bottom: 16,
            child: CompositedTransformTarget(
              link: _plus,
              child: Builder(
                builder: (button) => TkFab(label: 'New: order, sale, stock, booking', expanded: _menu != null, onTap: () => _tapPlus(button)),
              ),
            ),
          ),
        if (_selecting) Positioned(left: 12, right: 12, bottom: 12, child: _bar()),
      ],
    );
  }

  /// Under the title: the day so far, one quiet line, and the stages.
  Widget _head(List<Map<String, dynamic>> tabs) {
    final t = TkTheme.tokens(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_todayOrders > 0 || _toMake)
          Padding(
            padding: EdgeInsets.fromLTRB(20, 0, 16, _toMake ? 10 : 18),
            child: Row(
              children: [
                Expanded(
                  child: _todayOrders > 0
                      ? Text.rich(
                          TextSpan(
                            children: [
                              TextSpan(text: '$_todayOrders', style: tkText(size: 15.5, weight: 600, lineHeight: 1.35, color: t.text)),
                              const TextSpan(text: ' today · '),
                              TextSpan(text: naira(_todayKobo), style: tkText(size: 15.5, weight: 600, lineHeight: 1.35, color: t.text)),
                            ],
                          ),
                          style: tkText(size: 15.5, lineHeight: 1.35, color: t.muted),
                        )
                      : const SizedBox.shrink(),
                ),
                if (_toMake) TkLink(label: 'To make today', bold: true, onTap: () => unawaited(_go(ToMakePage(auth: _auth)))),
              ],
            ),
          ),
        if (_places.length > 1)
          Padding(
            padding: const EdgeInsets.only(bottom: 12),
            child: TkPickChip(
              words: _place.isEmpty ? 'Place: All places' : 'Place: ${_placeName(_place)}',
              said: 'Place: ${_place.isEmpty ? 'All places' : _placeName(_place)}. Change the place',
              onTap: () => unawaited(_choosePlace()),
            ),
          ),
        if (tabs.isNotEmpty)
          TkFigureTabs<String>(
            tabs: [for (final x in tabs) (_str(x['stage']), _int(x['orders']), _str(x['name']))],
            on: _stage,
            onPick: (x) {
              if (x != _stage) _show(stage: x);
            },
          ),
      ],
    );
  }

  /// The filters, the stage's rows and Show more.
  List<Widget> _queue() {
    final now = _now;
    final name = _stageName(_stage);
    final free = _free;
    return [
      if (!_queueRead)
        TkSkeleton(rows: 3, label: 'Loading the orders…')
      else
        TkSection(
          title: name,
          empty:
              _queueError ??
              (_payment != null || _kind != null
                  ? 'None like this here now'
                  : _stage == 'to_accept' && _autoAccept
                  ? 'Nothing to accept. Auto-accept is on.'
                  : 'Nothing here now'),
          trailing: _rows.isEmpty && _payment == null && _kind == null
              ? null
              : Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (!_selecting) _filterButton(),
                    if (_rows.isEmpty)
                      const SizedBox.shrink()
                    else if (_selecting)
                      TkTextButton(label: 'Select all', semantics: 'Select all ${_rows.length} shown', onTap: () => setState(() => _selected.addAll(_rows.map((r) => _str(r['reference'])))))
                    else ...[
                      if (_working && free.isNotEmpty)
                        TkTextButton(label: 'Take ${free.length}', semantics: 'Take the first ${free.length} nobody is on', onTap: _busy ? null : () => unawaited(_batch('take', free))),
                      TkTextButton(label: 'Select', semantics: 'Select orders', onTap: () => setState(() => _selecting = true)),
                    ],
                  ],
                ),
          children: [for (final r in _rows) _row(r, now)],
        ),
      if (_cursor != null && _queueRead)
        Center(
          child: TkSmallButton(label: _more ? 'Loading…' : 'Show more', semantics: 'Show more orders', onPressed: _more ? null : () => unawaited(_showMore())),
        ),
    ];
  }

  /// The filters behind one button (the open look): how they are paid, and
  /// who they are from; how many are on beside it.
  Widget _filterButton() {
    final n = (_payment == null ? 0 : 1) + (_kind == null ? 0 : 1);
    final on = [
      if (_payment != null) _payment == 'paid' ? 'Paid' : 'Pay on delivery',
      if (_kind != null) _kind == 'linked' ? 'Linked businesses' : 'Customers',
    ].join(', ');
    return Padding(
      padding: const EdgeInsets.only(right: 4),
      child: TkTextButton(icon: 'b-filter', label: n == 0 ? 'Filter' : 'Filter · $n', semantics: n == 0 ? 'Filter the orders' : 'Filter the orders: $on', onTap: () => unawaited(_pickFilters())),
    );
  }

  Future<void> _pickFilters() async {
    final p = await showTkOpenSheet<({String payment, String kind})>(context, (_) => _OrderFilters(payment: _payment ?? '', kind: _kind ?? ''));
    if (p == null || !mounted) return;
    _show(filters: true, payment: p.payment.isEmpty ? null : p.payment, kind: p.kind.isEmpty ? null : p.kind);
  }

  /// One order: who and the total whole; its items; its one mark, its
  /// reference and how long it has waited, with Accept beside them.
  Widget _row(Map<String, dynamic> r, DateTime now) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final ref = _str(r['reference']);
    final mark = queueMark(r);
    final on = _selected.contains(ref);
    final stage = _str(r['stage']);
    final next = _str(r['next']);
    final open = openOrderStages.contains(stage);
    final right = stage == 'to_accept'
        ? 'Accept'
        : next == 'deliver_self'
        ? 'I’ll deliver it'
        : next == 'tell_ready'
        ? 'Tell them it’s ready'
        : open && next.isNotEmpty
        ? 'Move to ${_str(r['next_name']).isEmpty ? _stageName(next) : _str(r['next_name'])}'
        : null;
    final waited = waitedWords(_str(r['created_at']), now);
    final amount = naira(_int(r['total_kobo']));
    final figure = tkOpenAmount(color: t.text);
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final beside = !large && tkAmountFits(context, amount, figure, share: 0.42);
    final sum = FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(amount, maxLines: 1, softWrap: false, style: figure));
    // Under All places each row names its place.
    final place = _places.length > 1 && _place.isEmpty ? _placeName(_str(r['place_id'])) : '';
    final facts = Text.rich(
      TextSpan(
        children: [
          if (mark != null)
            TextSpan(
              text: mark.words,
              style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: mark.mine || mark.words == 'Paid' ? look.accent : (mark.words == 'Credit' ? look.orangeInk : t.text)),
            ),
          TextSpan(text: [if (mark != null) '', ref, waited, place].where((x) => x.isNotEmpty || mark != null).join(' · ').replaceFirst(RegExp(r' · $'), '')),
        ],
      ),
      style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
    );
    // What a swipe to the right does, to be seen: Accept, on each order
    // that waits for it. The row's own actions say it to a screen reader.
    final Widget? act = !_selecting && stage == 'to_accept'
        ? ExcludeSemantics(
            child: TkPress(
              onTap: _busy ? null : () => unawaited(_swipeRight(r)),
              child: Padding(
                padding: EdgeInsets.only(left: large ? 0 : 12, top: large ? 10 : 5, bottom: 5),
                child: Container(
                  height: large ? null : 38,
                  padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 6),
                  alignment: large ? null : Alignment.center,
                  decoration: BoxDecoration(color: look.chipOn, borderRadius: BorderRadius.circular(999)),
                  child: Text('Accept', style: tkText(size: 14.5, weight: 600, lineHeight: 1.3, color: look.chipOnInk)),
                ),
              ),
            ),
          )
        : null;
    final row = Semantics(
      key: ValueKey('row $ref'),
      button: true,
      label: _selecting ? (on ? 'Selected' : 'Not selected') : null,
      child: TkPress(
        onTap: _selecting ? () => _toggle(ref) : () => unawaited(_openRow(r)),
        scale: 0.985,
        child: Padding(
          padding: EdgeInsets.fromLTRB(4, 17, 4, act == null || large ? 17 : 12),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TkFace(tkInitials(_who(r)), size: 46),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Expanded(child: Text(_who(r), maxLines: 3, style: tkText(size: 16.5, weight: 600, lineHeight: 1.35, color: t.text))),
                        if (beside) ...[const SizedBox(width: 10), sum],
                      ],
                    ),
                    if (_str(r['items']).isNotEmpty) Text(_str(r['items']), maxLines: 3, overflow: TextOverflow.ellipsis, style: tkText(size: 15, lineHeight: 1.4, color: t.text)),
                    if (!beside) Align(alignment: Alignment.centerLeft, child: sum),
                    if (act == null || large) ...[facts, if (act != null) Align(alignment: Alignment.centerLeft, child: act)] else Row(children: [Expanded(child: facts), act]),
                  ],
                ),
              ),
              if (_selecting) ...[const SizedBox(width: 12), Padding(padding: const EdgeInsets.only(top: 11), child: TkRoundTick(on))],
            ],
          ),
        ),
      ),
    );
    return _SwipeRow(
      key: ValueKey('swipe $ref'),
      right: _selecting ? null : right,
      onRight: _selecting || right == null ? null : () => unawaited(_swipeRight(r)),
      onLeft: _selecting ? null : () => unawaited(_actions(r)),
      onHold: () => _toggle(ref),
      child: row,
    );
  }

  /// The selection's bar, dark at the bottom: how many and their total,
  /// and what can be done to them in this stage.
  Widget _bar() {
    final t = TkTheme.tokens(context);
    final picked = [
      for (final r in _rows)
        if (_selected.contains(_str(r['reference']))) r,
    ];
    final refs = [for (final r in picked) _str(r['reference'])];
    final n = picked.length;
    final total = picked.fold<int>(0, (s, r) => s + _int(r['total_kobo']));
    // The next stage of those that have one; an order to take out ourselves
    // is its own button.
    final moves = [for (final r in picked) if (!const {'', 'deliver_self', 'tell_ready'}.contains(_str(r['next']))) r];
    final next = moves.isEmpty ? '' : _str(moves.first['next']);
    final nextName = moves.isEmpty ? '' : (_str(moves.first['next_name']).isEmpty ? _stageName(next) : _str(moves.first['next_name']));
    // Ready: each to what it needs. Out with the business, or delivered;
    // one a rider has moves with the rider's taps.
    List<String> to(bool Function(Map<String, dynamic>) f) => [for (final r in picked) if (f(r)) _str(r['reference'])];
    final onWay = to((r) => r['next'] == 'on_the_way');
    final self = to((r) => r['next'] == 'deliver_self');
    final done = to(canFinish);
    // To collect, and the customer not told yet.
    final tell = to((r) => r['next'] == 'tell_ready');
    ({String label, String said, bool primary, VoidCallback go}) telling(bool primary) => (
      label: tell.length == 1 ? 'Tell them it’s ready' : 'Tell ${tell.length} it’s ready',
      said: tell.length == 1 ? 'Tell the customer it’s ready' : 'Tell ${tell.length} customers it’s ready',
      primary: primary,
      go: () => unawaited(_batch('tell_ready', tell)),
    );
    final acts = <({String label, String said, bool primary, VoidCallback go})>[
      if (_stage == 'to_accept') ...[
        (label: 'Decline', said: 'Decline $n', primary: false, go: () => unawaited(_decline(picked))),
        (label: 'Accept $n', said: 'Accept $n', primary: true, go: () => unawaited(_accept(picked))),
      ],
      if (_working) ...[
        (label: 'Take $n', said: 'Take $n', primary: false, go: () => unawaited(_batch('take', refs))),
        if (self.isNotEmpty) (label: 'I’ll deliver ${self.length}', said: 'I’ll deliver ${self.length} myself', primary: next.isEmpty, go: () => unawaited(_batch('deliver_self', self))),
        if (next.isNotEmpty) (label: 'Mark $nextName', said: 'Mark ${moves.length} $nextName', primary: true, go: () => unawaited(_batch(next, to((r) => moves.contains(r)), to: nextName))),
        if (tell.isNotEmpty) telling(next.isEmpty && self.isEmpty),
      ],
      if (_stage == 'ready') ...[
        if (onWay.isNotEmpty)
          (
            label: _stageName('on_the_way'),
            said: 'Mark ${onWay.length} ${_stageName('on_the_way')}',
            primary: self.isEmpty && done.isEmpty,
            go: () => unawaited(_batch('on_the_way', onWay, to: _stageName('on_the_way'))),
          ),
        if (self.isNotEmpty)
          (label: 'I’ll deliver ${self.length}', said: 'I’ll deliver ${self.length} myself', primary: done.isEmpty, go: () => unawaited(_batch('deliver_self', self))),
        if (tell.isNotEmpty) telling(done.isEmpty),
        if (done.isNotEmpty) (label: 'Delivered', said: 'Mark ${done.length} delivered', primary: true, go: () => unawaited(_batch('done', done))),
      ],
      if (_stage == 'on_the_way' && done.isNotEmpty) (label: 'Delivered', said: 'Mark ${done.length} delivered', primary: true, go: () => unawaited(_batch('done', done))),
    ];
    Widget button(({String label, String said, bool primary, VoidCallback go}) a) {
      final off = n == 0 || _busy;
      return TapArea(
        child: Semantics(
          button: true,
          enabled: !off,
          label: a.said,
          excludeSemantics: true,
          onTap: off ? null : a.go,
          child: TkPress(
            onTap: off ? null : a.go,
            child: Container(
              constraints: const BoxConstraints(minHeight: 36),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
              decoration: a.primary ? BoxDecoration(color: t.toastAction.withValues(alpha: off ? 0.5 : 1), borderRadius: BorderRadius.circular(999)) : null,
              child: Text(a.label, style: tkText(size: 14.5, weight: 600, color: a.primary ? t.toastBg : t.toastText.withValues(alpha: off ? 0.5 : 1))),
            ),
          ),
        ),
      );
    }

    return Container(
      decoration: tkNoticeBox(context),
      padding: const EdgeInsets.fromLTRB(4, 4, 10, 8),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              TapArea(
                child: Semantics(
                  button: true,
                  label: 'Close the selection',
                  excludeSemantics: true,
                  onTap: () => setState(_endSelection),
                  child: TkPress(
                    onTap: () => setState(_endSelection),
                    child: SizedBox(width: 40, height: 40, child: Center(child: TkIcon('b-x', size: 20, stroke: 2.2, color: t.toastText))),
                  ),
                ),
              ),
              const SizedBox(width: 4),
              Expanded(
                child: Semantics(
                  liveRegion: true,
                  child: Text(n == 0 ? 'Choose orders' : '$n selected · ${naira(total)}', style: tkNoticeWords(context)),
                ),
              ),
            ],
          ),
          if (acts.isNotEmpty)
            Align(
              alignment: Alignment.centerRight,
              child: Wrap(
                alignment: WrapAlignment.end,
                spacing: 6,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [for (final a in acts) button(a)],
              ),
            ),
        ],
      ),
    );
  }

  /// The full histories, quietly: every order from customers, and from
  /// linked businesses.
  Widget _older() => TkSection(
    title: 'Older orders',
    inset: 56,
    children: [
      TkListRow(title: 'From customers', icon: 'b-store', square: TkLook.of(context).teal, onTap: () => unawaited(_go(StorefrontOrdersPage(auth: _auth, now: _tab.now)))),
      TkListRow(title: 'From linked businesses', icon: 'b-people', square: TkLook.of(context).teal, onTap: () => unawaited(_go(TradeOrdersPage(auth: _auth)))),
    ],
  );

  /// Orders sent to customers to confirm, not yet answered: who, what, the
  /// total and Waiting in grey words; a tap opens their chat, the order's
  /// card in it. One changed since it was sent says so in amber, with Send
  /// again beside it, which asks first. Their yes confirms it, and it
  /// leaves.
  Widget _waitingSection(DateTime now) {
    final look = TkLook.of(context);
    // At large text Send again beside the name and total would squeeze
    // the name: it goes on its own line under the row.
    final big = MediaQuery.textScalerOf(context).scale(10) > 13;
    Widget again(OrderDraft d) => TkTextButton(
      label: 'Send again',
      semantics: 'Send the changed order to ${d.customerName ?? 'the customer'} again',
      lines: 2,
      align: big ? TextAlign.start : TextAlign.center,
      onTap: () => unawaited(_sendAgain(d)),
    );
    Widget changed(OrderDraft d) => TkListRow(
      title: d.customerName ?? 'A customer',
      titleLines: 8,
      sub: 'Changed since you sent it',
      subColor: look.orangeInk,
      subLines: 6,
      amountKobo: big ? d.totalKobo : null,
      chevron: false,
      merge: false,
      semanticsLabel: 'Open ${d.customerName ?? 'the customer'}’s chat at the order',
      onTap: () => Openers.customer?.call(context, d.chatId),
      // The total, and Send again under it (the review, 22 December 2026).
      trailing: big
          ? null
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                Text(naira(d.totalKobo), style: tkText(size: 15, weight: 600, color: TkTheme.tokens(context).text)),
                again(d),
              ],
            ),
    );
    return TkSection(
      title: 'Waiting for the customer',
      children: [
        for (final d in _asked.take(ordersShown))
          if (d.changedSinceSent == true && big)
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [changed(d), again(d)],
            )
          else if (d.changedSinceSent == true)
            changed(d)
          else
            TkListRow(
              title: d.customerName ?? 'A customer',
              titleLines: 8,
              sub: [
                d.lines.length == 1 ? '1 item' : '${d.lines.length} items',
                if (d.askedAt != null) 'sent ${relativeAge(d.askedAt!.toUtc().toIso8601String(), now)}',
              ].join(' · '),
              subLines: 6,
              amountKobo: d.totalKobo,
              status: 'Waiting',
              onTap: () {
                Openers.customer?.call(context, d.chatId);
              },
            ),
      ],
    );
  }

  /// An order changed since it was sent, sent to the customer again as it
  /// is now, once the person says so: what goes is said first.
  Future<void> _sendAgain(OrderDraft d) async {
    final name = d.customerName ?? 'the customer';
    final n = d.lines.length;
    final sure = await askSure(
      context,
      title: 'Send the order to $name again?',
      body: 'They get it as it is now, ${n == 1 ? '1 item' : '$n items'} in all. Their yes confirms it.',
      ok: 'Send again',
      face: d.customerName,
      icon: 'b-send',
      sum: ('Total', naira(d.totalKobo)),
    );
    if (!sure || !mounted) return;
    try {
      await _auth.api.askOrderDraft(id: d.id, body: AskOrderDraftRequest(version: d.version));
      if (mounted) showTkToast(context, 'Sent again to $name');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _load();
  }

  /// An order to a supplier's stage, in its accent: to answer orange,
  /// sent teal, coming blue.
  ({Color fill, Color ink})? _accent(BuildContext context, String? stage) {
    final look = TkLook.of(context);
    return switch (stage) {
      'answer' => (fill: look.orange, ink: look.orangeInk),
      'sent' => (fill: look.teal, ink: look.tealInk),
      'coming' => (fill: look.blue, ink: look.blueInk),
      _ => null,
    };
  }

  Widget _purchasesSection(List<Map<String, dynamic>> shown) {
    const title = 'Buying from suppliers';
    if (_purchasesError != null) {
      return TkSection(title: title, children: [Padding(padding: const EdgeInsets.all(12), child: TkErrorBox(_purchasesError!))]);
    }
    if (_purchases == null) {
      return const Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSection(title: title),
          TkSkeleton(rows: 2, label: 'Loading your orders to suppliers…'),
        ],
      );
    }
    return TkSection(
      title: title,
      count: shown.where(purchaseWaiting).length,
      onSeeAll: () => _go(SuppliesPage(auth: _auth, backLabel: 'Back to Orders')),
      seeAllLabel: 'See all your orders to suppliers',
      empty: 'Nothing open',
      children: [
        for (final p in shown.take(ordersShown))
          () {
            final st = purchaseStatus(_str(p['status']));
            final seller = sellerLine(p);
            final linked = _str(p['link_id']).isNotEmpty;
            return TkListRow(
              title: _str(p['supplier']),
              // Premium: the reference under the amount, one short line.
              sub: seller.isNotEmpty ? seller : linesWords(_maps(p['lines'])),
              amountKobo: _int(p['total_kobo']),
              amountSub: _str(p['reference']).isEmpty ? null : _str(p['reference']),
              status: st.label,
              statusTone: st.tone,
              statusAccent: _accent(context, buyStage(p)),
              waiting: purchaseWaiting(p),
              // A linked supplier's order has its own screen; the rest are
              // sent, received and paid on Supplies.
              onTap: linked ? () => _then(openPurchase(context, _auth, _str(p['id']))) : () => _go(SuppliesPage(auth: _auth, backLabel: 'Back to Orders')),
            );
          }(),
      ],
    );
  }
}

/// A queue row that moves with a finger: right to move it on (its words in
/// the accent showing under it), left for its actions; held, it is
/// selected. A screen reader has the same as actions of the row.
/// Which orders the queue shows: how they are paid, and who from.
class _OrderFilters extends StatefulWidget {
  const _OrderFilters({required this.payment, required this.kind});
  final String payment, kind;

  @override
  State<_OrderFilters> createState() => _OrderFiltersState();
}

class _OrderFiltersState extends State<_OrderFilters> {
  late String _payment = widget.payment, _kind = widget.kind;

  @override
  Widget build(BuildContext context) {
    final any = _payment.isNotEmpty || _kind.isNotEmpty;
    return TkFormSheet(
      title: 'Filter orders',
      fit: true,
      second: 'Clear',
      secondUnder: true,
      onSecond: any ? () => setState(() => (_payment = '', _kind = '')) : null,
      action: 'Show orders',
      onAction: () => Navigator.of(context).pop((payment: _payment, kind: _kind)),
      children: [
        tkOnLine(TkKitField(label: 'How they pay', field: false, child: Padding(padding: const EdgeInsets.only(top: 6), child: TkChoiceChips<String>(label: 'How they pay', chips: const [('', 'Any way'), ('paid', 'Paid'), ('on_delivery', 'Pay on delivery')], on: _payment, onPick: (v) => setState(() => _payment = v))))),
        tkOnLine(TkKitField(label: 'Who from', field: false, child: Padding(padding: const EdgeInsets.only(top: 6), child: TkChoiceChips<String>(label: 'Who from', chips: const [('', 'Everyone'), ('customer', 'Customers'), ('linked', 'Linked businesses')], on: _kind, onPick: (v) => setState(() => _kind = v))))),
      ],
    );
  }
}

class _SwipeRow extends StatefulWidget {
  const _SwipeRow({super.key, required this.child, this.right, this.onRight, this.onLeft, required this.onHold});
  final Widget child;
  final String? right;
  final VoidCallback? onRight;
  final VoidCallback? onLeft;
  final VoidCallback onHold;

  @override
  State<_SwipeRow> createState() => _SwipeRowState();
}

class _SwipeRowState extends State<_SwipeRow> {
  double _dx = 0;

  /// How far a finger must take it.
  static const _far = 72.0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final width = MediaQuery.sizeOf(context).width;
    // One node to a screen reader: the row's words, its tap, the hold
    // and the swipes as its actions.
    return MergeSemantics(
      child: Semantics(
      onLongPress: widget.onHold,
      customSemanticsActions: {
        if (widget.onRight != null && widget.right != null) CustomSemanticsAction(label: widget.right!): widget.onRight!,
        if (widget.onLeft != null) const CustomSemanticsAction(label: 'More actions'): widget.onLeft!,
      },
      child: GestureDetector(
        behavior: HitTestBehavior.translucent,
        excludeFromSemantics: true,
        onLongPress: widget.onHold,
        onHorizontalDragUpdate: widget.onRight == null && widget.onLeft == null
            ? null
            : (d) => setState(() => _dx = (_dx + d.delta.dx).clamp(widget.onLeft == null ? 0.0 : -width / 3, widget.onRight == null ? 0.0 : width / 2)),
        onHorizontalDragEnd: widget.onRight == null && widget.onLeft == null
            ? null
            : (_) {
                final dx = _dx;
                setState(() => _dx = 0);
                if (dx >= _far) widget.onRight?.call();
                if (dx <= -_far) widget.onLeft?.call();
              },
        child: Stack(
          children: [
            if (_dx != 0)
              Positioned.fill(
                child: ExcludeSemantics(
                  child: Container(
                    color: look.soft,
                    padding: const EdgeInsets.symmetric(horizontal: 16),
                    alignment: _dx > 0 ? Alignment.centerLeft : Alignment.centerRight,
                    child: Text(
                      _dx > 0 ? (widget.right ?? '') : 'Actions',
                      maxLines: 1,
                      style: tkText(size: 14.5, weight: 600, color: _dx > 0 ? look.accent : t.muted),
                    ),
                  ),
                ),
              ),
            Transform.translate(
              offset: Offset(_dx, 0),
              child: ColoredBox(color: look.card, child: widget.child),
            ),
          ],
        ),
      ),
      ),
    );
  }
}
