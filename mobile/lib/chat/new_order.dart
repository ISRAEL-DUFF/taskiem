// New order, from the Orders tab's round + (the founder's demo, 9 December
// 2026; docs/spec/mobile-app-look.md, "New order"): an order for a
// customer the business already chats with, put together on a page and
// sent to their chat to confirm (their yes confirms it), or confirmed at
// once when they have already agreed. It is the chat's own order (an order
// draft in their thread, api/order_drafts.go): started when the page
// opens, changed as the person adds and steps lines, dropped when they
// leave it with nothing on it (back, Change, a failure, the page closed).
// Someone paying in front of you is Record a sale.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show TkStepper, errorWords;
import '../kit/open.dart' show TkInWords, TkOpen, TkWordsLine, tkOpenFigure;
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet;
import '../kit/open_pay.dart' show TkWhoHead;
import '../kit/open_saved.dart' show showTkGoRows;
import '../kit/open_settings.dart' show TkMiddleWords, TkNotLoaded, TkPickRow;
import '../kit/notice.dart' show showTkToast;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkSearchBox;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'chats.dart' show ChatAvatar;
import 'customer_orders.dart' show priceKobo, priceProblem;
import 'option_groups.dart' show pickChoices, pickedOf;
import 'shop.dart' show bagItemOf, bagLineKey, bagPicksOf;
import 'saved_fill.dart' show SavedButton, pickSavedPlace;
import 'stock_page.dart' as stock show feeInput, feeKobo;
import 'storefront_orders_page.dart' show relativeAge;
import 'words.dart' show naira;

/// How a New order ended: sent to the customer to confirm, confirmed, or
/// their chat to open (an order there already being worked on, or one
/// someone else finished).
enum NewOrderDone { sent, confirmed, open }

/// What New order comes to: how it ended, the customer's chat and name,
/// a send that failed after confirming (their words, maybe none), and for
/// one confirmed how they pay and, paid in cash, the order to undo it on.
typedef NewOrderResult = ({NewOrderDone done, String chatId, String name, String? notTold, String? pay, String? cashUndo});

/// Opens New order over [context]: who it is for, then the order. Ends
/// with what was done, or null when put away.
Future<NewOrderResult?> openNewOrder(BuildContext context, Auth auth, {DateTime Function()? now}) =>
    tkPush<NewOrderResult>(context, NewOrderWhoPage(auth: auth, now: now));

/// A customer New order offers: one the business has a chat with that can
/// still be written to (not stopped, blocked or erased).
bool orderable(CustomerChat c) => !c.stopped && c.blocked != true && c.phone.isNotEmpty && !c.archived;

/// A customer's short line: when the chat last had a message, theirs or
/// the business's (all the list says of them).
String customerLine(CustomerChat c, DateTime now) => 'Chatted ${relativeAge(c.lastAt.toUtc().toIso8601String(), now)}';

/// The customers whose names have every word typed, in the order given.
List<CustomerChat> customersMatching(List<CustomerChat> all, String typed) {
  final want = typed.toLowerCase().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).toList();
  if (want.isEmpty) return all;
  return [
    for (final c in all)
      if (want.every((w) => c.name.toLowerCase().split(RegExp(r'[^a-z0-9]+')).any((x) => x.startsWith(w)) || c.name.toLowerCase().contains(w))) c,
  ];
}

/// The words for an order that could not be started: the customer's
/// details erased, or the server's own words.
({String title, String line}) startRefused(String name, String said) => said.contains('erased')
    ? (title: '$name’s details were erased', line: 'An order cannot be sent to them now.')
    : (title: 'The order could not be started', line: said);

/// The toast after They've already agreed: confirmed (paid in cash, or
/// paying by transfer), or confirmed but not sent to them, with why when
/// the server said.
String confirmedWords(String name, String? notTold, {String? pay}) => switch (notTold) {
  null => switch (pay) {
    'cash' => 'Order confirmed, paid in cash',
    'bank_transfer' => 'Order confirmed. Their transfer is matched when it comes',
    _ => 'Order confirmed',
  },
  '' => 'Order confirmed, but not sent to $name',
  final why => 'Order confirmed, but not sent to $name: $why',
};

// --- step 1: who it is for ---

/// "Who is it for?": the business's customer chats, the most recent first,
/// each with their face, searched by name (on the server too, past the
/// latest); Someone paying in front of you is Record a sale.
class NewOrderWhoPage extends StatefulWidget {
  const NewOrderWhoPage({super.key, required this.auth, this.now});
  final Auth auth;
  final DateTime Function()? now;

  @override
  State<NewOrderWhoPage> createState() => _NewOrderWhoPageState();
}

class _NewOrderWhoPageState extends State<NewOrderWhoPage> {
  final _q = TextEditingController();
  List<CustomerChat>? _all;
  String? _error;

  /// What the server found for [_foundFor], past the latest chats.
  List<CustomerChat>? _found;
  String _foundFor = '';
  Timer? _search;

  /// The searches asked, in turn: an answer to one a newer one replaced
  /// is let go.
  int _asks = 0;

  DateTime get _now => (widget.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _q.addListener(_typed);
    unawaited(_load());
  }

  @override
  void dispose() {
    _search?.cancel();
    _q.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listCustomerChats();
      final list = r.chats.where(orderable).toList()..sort((a, b) => b.lastAt.compareTo(a.lastAt));
      if (mounted) setState(() => (_all = list, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// Typed: those loaded are filtered at once, and the server asked after
  /// a moment for the rest.
  void _typed() {
    setState(() {});
    _search?.cancel();
    // Whatever is on its way is now for words no longer typed.
    final n = ++_asks;
    final q = _q.text.trim();
    if (q.length < 2) return;
    _search = Timer(const Duration(milliseconds: 300), () => unawaited(_ask(q, n)));
  }

  Future<void> _ask(String q, int n) async {
    try {
      final r = await widget.auth.api.listCustomerChats(q: q);
      if (mounted && n == _asks && _q.text.trim() == q) setState(() => (_found = r.chats.where(orderable).toList(), _foundFor = q));
    } on Object catch (_) {
      // Those loaded are shown, filtered (a search too soon after the
      // last is refused, and the next pause asks again).
    }
  }

  Future<void> _pick(CustomerChat c) async {
    final r = await tkPush<NewOrderResult>(context, NewOrderPage(auth: widget.auth, chat: c, now: widget.now));
    if (r != null && mounted) Navigator.of(context).pop(r);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final all = _all;
    final typed = _q.text.trim();
    final local = all == null ? const <CustomerChat>[] : customersMatching(all, typed);
    // The server's answer for what is typed, with any loaded ones it
    // missed; else those loaded, filtered.
    final found = _found;
    final shown = typed.length >= 2 && found != null && _foundFor == typed
        ? [...found, for (final c in local) if (!found.any((f) => f.id == c.id)) c]
        : local;
    return TkPageScreen(
      title: 'Who is it for?',
      backLabel: 'Back to Orders',
      onRefresh: _load,
      under: TkSearchBox(controller: _q, hint: 'Search customers', label: 'Search customers', margin: const EdgeInsets.fromLTRB(20, 4, 20, 8)),
      children: [
        if (_error != null)
          TkNotLoaded('Your customers could not be read', why: _error!, onTry: _load)
        else if (all == null)
          const TkSkeleton(rows: 4, label: 'Loading your customers…')
        else if (all.isEmpty && typed.isEmpty)
          const TkEmpty(mark: 'b-chat', ring: true, title: 'No customers to order for yet', line: 'Customers who write to you show here.')
        else if (shown.isEmpty)
          // The server reads only the latest chats (its search depth): said.
          const TkEmpty(mark: 'b-search', ring: true, title: 'No customer found', line: 'Only your recent chats were searched.')
        else
          TkSection(
            title: typed.isEmpty ? 'Recent' : null,
            children: [
              for (final c in shown)
                TkListRow(
                  title: c.name,
                  sub: customerLine(c, _now),
                  face: ChatAvatar(name: c.name, size: 46),
                  titleLines: 5,
                  subLines: 3,
                  trailing: const TkGoes(),
                  semanticsLabel: 'New order for ${c.name}',
                  onTap: () => unawaited(_pick(c)),
                ),
            ],
          ),
        // As drawn: one quiet line under the list.
        shown.isEmpty && (all != null || _error != null)
            ? const Center(child: TkQuiet('Someone paying in front of you is Record a sale.'))
            : const TkQuiet('Someone paying in front of you is Record a sale.'),
      ],
    );
  }
}

// --- step 2: the order ---

/// A product as the order page lists it: one sold as it is, or one sold
/// in sizes (each its own item, picked from a sheet).
typedef OrderProduct = ({String id, String name, int? priceKobo, List<ListOrderDraftsResponseItemsItem> sizes, List<ItemOption> options});

/// The catalogue's items as products: a product's sizes under it, in the
/// order the catalogue has them.
List<OrderProduct> orderProducts(List<ListOrderDraftsResponseItemsItem> items) {
  final out = <OrderProduct>[];
  final at = <String, int>{};
  for (final it in items) {
    final p = it.product;
    if (p == null || p.isEmpty) {
      out.add((id: it.id, name: it.name, priceKobo: it.priceKobo, sizes: const [], options: it.options ?? const []));
      continue;
    }
    final i = at[p];
    if (i == null) {
      at[p] = out.length;
      out.add((id: p, name: it.productName ?? it.name, priceKobo: it.priceKobo, sizes: [it], options: it.options ?? const []));
    } else {
      out[i].sizes.add(it);
    }
  }
  return out;
}

/// Every size of it is counted, and none is left.
bool soldOutSizes(OrderProduct p) => p.sizes.isNotEmpty && p.sizes.every((z) => z.left == 0);

/// The words for what a sized product costs: its one price, or "From …".
String sizesPrice(OrderProduct p) {
  if (soldOutSizes(p)) return 'None left';
  final prices = {for (final z in p.sizes) ?z.priceKobo};
  if (prices.isEmpty) return '${p.sizes.length} sizes';
  final least = prices.reduce((a, b) => a < b ? a : b);
  return prices.length == 1 ? naira(least) : 'From ${naira(least)}';
}

/// An item's line under its name: its price (or "No price yet") and, where
/// stock is counted, what is left ("12 left", "None left").
String itemLine(int? priceKobo, int? left) => [
  priceKobo == null ? 'No price yet' : naira(priceKobo),
  if (left != null) left > 0 ? '$left left' : 'None left',
].join(' · ');

/// "3 items + delivery": the foot's words.
String itemsWords(int lines, {required bool delivery}) => '${lines == 1 ? '1 item' : '$lines items'}${delivery ? ' + delivery' : ''}';

/// Words collapsed to single spaces, as the server keeps them.
String _norm(String s) => s.split(RegExp(r'\s+')).where((w) => w.isNotEmpty).join(' ');

/// How a customer who has agreed pays, as the order's confirm takes it
/// (the founder's demo): a pay link (only where the business has a page
/// to pay on), paid in cash now (recorded in Money, with Undo), a transfer
/// into the business's account (matched when it comes in To match), at
/// the door (only for a delivery), or arranged by the business.
List<(String, String, String)> agreedPayChoices({required bool payPage, required bool delivery}) => [
  if (payPage) ('transfer', 'Send them a pay link', 'They pay on its page'),
  ('cash', 'Paid in cash', 'Counted in Money now'),
  ('bank_transfer', 'Paying by transfer', 'Matched when it comes in'),
  if (delivery) ('on_delivery', 'They pay on delivery', 'At the door'),
  ('later', 'I’ll arrange it with them', 'As you agree'),
];

/// A line as the page shows it: one on the order (by its line id), or one
/// just added and not yet answered ("new:" and its item).
typedef _Shown = ({String key, String name, int qty, int? price, bool own, String? itemId});

/// The order page: the customer, the catalogue with Add and − n +, lines of
/// their own, how it gets to them, a note; the foot's total, Send to them
/// to confirm, and They've already agreed.
class NewOrderPage extends StatefulWidget {
  const NewOrderPage({super.key, required this.auth, required this.chat, this.now});
  final Auth auth;
  final CustomerChat chat;
  final DateTime Function()? now;

  @override
  State<NewOrderPage> createState() => _NewOrderPageState();
}

class _NewOrderPageState extends State<NewOrderPage> {
  OrderDraft? _d;
  ListOrderDraftsResponse? _list;
  String? _error;

  /// Another order of theirs is being worked on (the thread takes one at
  /// a time): its chat is the place to finish it.
  bool _taken = false;

  /// Refused for another reason (their details erased): the server's
  /// words.
  String? _refused;

  /// Someone else dropped or confirmed it while the page was open: its
  /// status.
  String? _gone;

  /// How many of each line the person wants, by the line's id (or
  /// "new:" and the item for one just added): shown at once, the order on the
  /// server brought to it one change at a time. Two lines of one item
  /// are two lines.
  final _qty = <String, int>{};

  /// Delivery first, as the founder's demo opens (their last delivery
  /// address filled in when there is one; the fee empty, free, until
  /// typed: the business has no one fee to start from).
  String _getBy = 'delivery';

  /// The shop a pickup is collected from, of the business's two or more
  /// pickup places (phase 7); none chosen, the customer chooses as they
  /// say yes, and They've already agreed asks for it first.
  String? _pickupPlace;

  /// The business's pickup places to choose from (two or more; else none).
  List<ListOrderDraftsResponsePickupPlacesItem> get _pickupPlaces => (_list?.pickupPlaces?.length ?? 0) > 1 ? _list!.pickupPlaces! : const [];
  final _q = TextEditingController();
  final _address = TextEditingController();
  final _fee = TextEditingController();

  /// The fee the server gave for the address's area, as put in the box.
  String _areaFee = '';
  final _note = TextEditingController();
  bool _picking = false;
  bool _busy = false;

  /// Sent, confirmed, or finished by someone else: nothing more is
  /// changed or dropped.
  bool _done = false;

  /// The page was left (back, Change, closed): seen to once.
  bool _left = false;

  /// The changes, one after another.
  Future<void> _chain = Future.value();
  Timer? _typed;

  TaskiemApi get _api => widget.auth.api;
  String get _name => widget.chat.name;

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
    for (final c in [_address, _fee, _note]) {
      c.addListener(_typing);
    }
    unawaited(_start());
  }

  @override
  void dispose() {
    _typed?.cancel();
    // Closed with nothing on it (the app put away, a route replaced): it
    // goes, as backing out does.
    _finish(say: false);
    _q.dispose();
    _address.dispose();
    _fee.dispose();
    _note.dispose();
    super.dispose();
  }

  void _typing() {
    if (!mounted) return;
    setState(() {});
    _typed?.cancel();
    _typed = Timer(const Duration(milliseconds: 700), _sync);
  }

  Future<void> _start() async {
    setState(() => (_error = null, _refused = null, _taken = false, _gone = null));
    _done = _left = false;
    final OrderDraft d;
    try {
      d = await _api.startOrderDraft(id: widget.chat.id);
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        if (e.status == 409 && e.message.contains('being worked on')) {
          _taken = true;
        } else if (e.status == 409) {
          _refused = e.message;
        } else {
          _error = e.message;
        }
      });
      return;
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
      return;
    }
    // Kept from the start's own answer: whatever happens next, it is
    // dropped when the page goes with nothing on it.
    _d = d;
    if (!mounted) {
      _finish(say: false);
      return;
    }
    final ListOrderDraftsResponse l;
    try {
      l = await _api.listOrderDrafts(id: widget.chat.id);
    } on Object catch (e) {
      // Nothing to show it with: it goes now, and Try again starts afresh.
      _finish(say: false);
      if (mounted) setState(() => (_d = null, _left = false, _error = errorWords(e)));
      return;
    }
    if (!mounted) return;
    // Where their last order went, if one did: the address a delivery
    // starts with.
    final last = l.orders.reversed.where((o) => o.id != d.id && (o.address ?? '').isNotEmpty).firstOrNull;
    setState(() {
      _list = l;
      _took(d);
      if (last != null) _address.text = last.address!;
    });
    _sync();
  }

  // --- bringing the order on the server to what is shown ---

  void _sync() => _chain = _chain.then((_) => _converge());

  /// Every change still to make, one at a time, each on the version the
  /// last one answered.
  Future<void> _converge() async {
    for (var n = 0; n < 100; n++) {
      final d = _d;
      if (d == null || _gone != null || _done) return;
      final change = _next(d);
      if (change == null) return;
      try {
        final got = await _api.changeOrderDraft(id: d.id, body: change);
        // Taken in even once the page is gone: the next change, or the
        // drop when it is left empty, goes on this version.
        if (mounted) {
          setState(() => _took(got));
        } else {
          _took(got);
        }
      } on Object catch (e) {
        await _failed(e);
        return;
      }
    }
  }

  ChangeOrderDraftRequest? _next(OrderDraft d) {
    for (var i = 0; i < d.lines.length; i++) {
      final id = d.lines[i].id;
      final want = id == null ? null : _qty[id];
      if (want == null || want == (d.lines[i].quantity ?? 0)) continue;
      if (want <= 0) return ChangeOrderDraftRequest(version: d.version, op: 'remove', line: i);
      return ChangeOrderDraftRequest(version: d.version, op: 'quantity', line: i, quantity: want);
    }
    for (final e in _qty.entries) {
      if (e.key.startsWith('new:') && e.value > 0) {
        // An item with its choices picked: `new:id|[[1],[0]]` (shop.dart, bagLineKey).
        final k = e.key.substring(4);
        return ChangeOrderDraftRequest(version: d.version, op: 'add', itemId: bagItemOf(k), quantity: e.value, options: bagPicksOf(k));
      }
    }
    final delivery = _getBy == 'delivery';
    // An empty box is no answer: the fee its area gives stays ("0" is free).
    final fee = delivery && _fee.text.trim().isNotEmpty ? stock.feeKobo(_fee.text) : null;
    final address = _norm(_address.text);
    final note = _norm(_note.text);
    final getBy = d.fulfilment != _getBy;
    final where = delivery && address != (d.address ?? '');
    final paid = fee != null && (fee != d.deliveryKobo || d.feeAsk == true);
    final said = note != (d.note ?? '');
    final shop = !delivery && _pickupPlaces.isNotEmpty && _pickupPlace != null && _pickupPlace != d.pickupPlaceId;
    if (!getBy && !where && !paid && !said && !shop) return null;
    return ChangeOrderDraftRequest(
      version: d.version,
      op: 'details',
      fulfilment: getBy ? _getBy : null,
      address: where ? address : null,
      deliveryKobo: paid || (getBy && delivery && fee != null) ? fee : null,
      note: said ? note : null,
      pickupPlaceId: shop ? _pickupPlace : null,
    );
  }

  /// The order as the server answered, by its lines' ids: a line just
  /// added takes what was asked of it, any other new one (put on
  /// elsewhere) its own count; lines gone are forgotten.
  void _took(OrderDraft d) {
    // The fee its address's area gives, put in the box, unless one was
    // typed: seen before the order goes, and in the total.
    if (d.deliveryKobo != (_d?.deliveryKobo ?? 0) && (_fee.text.trim().isEmpty || _fee.text == _areaFee)) {
      final fee = d.deliveryKobo > 0 ? stock.feeInput(d.deliveryKobo) : '';
      _areaFee = fee;
      if (_fee.text != fee && mounted) _fee.text = fee;
    }
    _d = d;
    _pickupPlace ??= d.pickupPlaceId;
    final ids = <String>{};
    for (final l in d.lines) {
      final id = l.id;
      if (id == null) continue;
      ids.add(id);
      if (_qty.containsKey(id)) continue;
      final asked = 'new:${bagLineKey(l.itemId ?? '', l.picks ?? const [])}';
      if (l.itemId != null && l.own != true && _qty.containsKey(asked)) {
        _qty[id] = _qty.remove(asked)!;
      } else {
        _qty[id] = l.quantity ?? 0;
      }
    }
    _qty.removeWhere((k, v) => k.startsWith('new:') ? v <= 0 : !ids.contains(k));
  }

  /// A change refused: said, and what is shown goes back to the order as
  /// it is saved; dropped or confirmed by someone else, the page says so.
  Future<void> _failed(Object e) async {
    final changed = e is ApiError && e.status == 409;
    if (mounted) {
      showTkToast(context, changed ? 'Someone else changed this order. Here it is as it is now.' : errorWords(e), error: true);
    }
    try {
      final l = await _api.listOrderDrafts(id: widget.chat.id);
      final d = l.orders.where((o) => o.id == _d?.id).firstOrNull;
      if (!mounted) return;
      setState(() {
        _list = l;
        if (d == null || (d.status != 'open' && d.status != 'asked')) {
          _gone = d?.status ?? 'dropped';
          _done = true;
          return;
        }
        _qty.clear();
        _took(d);
        if (d.fulfilment != null) _getBy = d.fulfilment!;
      });
    } on Object catch (_) {
      // Read again on the next change.
    }
  }

  void _set(String key, int n) {
    setState(() => _qty[key] = n < 0 ? 0 : n);
    _sync();
  }

  /// Everything shown is saved first.
  Future<bool> _settled() async {
    _typed?.cancel();
    _sync();
    await _chain;
    final d = _d;
    return d != null && _gone == null && _next(d) == null;
  }

  // --- what the page does ---

  /// Which size: each with its price, and how many are left where stock is
  /// counted. Its id, or null when put away.
  Future<String?> _pickSize(OrderProduct p) => showTkOpenSheet<String>(
    context,
    (context) => TkSheet(
      title: p.name,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkPanel(
            inset: 8,
            children: [
              for (final z in p.sizes)
                if (z.left != 0)
                  TkListRow(
                    title: z.name,
                    titleLines: 3,
                    sub: [if (z.priceKobo == null) 'No price yet', if (z.left != null) '${z.left} left'].join(' · '),
                    amount: z.priceKobo == null ? null : naira(z.priceKobo!),
                    leading: const SizedBox.shrink(),
                    onTap: () => Navigator.of(context).pop(z.id),
                  ),
            ],
          ),
        ],
      ),
    ),
  );

  Future<void> _sizes(OrderProduct p, OrderDraft d) async {
    final pick = await _pickSize(p);
    if (pick == null || !mounted) return;
    // The order as it is now: one saved while the sheet was up has its line.
    final key = _keyOf(_d ?? d, pick);
    final most = p.sizes.where((z) => z.id == pick).firstOrNull?.left;
    final n = (_qty[key] ?? 0) + 1;
    _set(key, most != null && n > most ? most : n);
  }

  /// Add on a product with choices (a dish's size, extras): its size when
  /// it has sizes, then its choices; the same item with the same choices is
  /// one more of that line.
  Future<void> _choices(OrderProduct p, OrderDraft d) async {
    var id = p.id;
    var price = p.priceKobo;
    var name = p.name;
    if (p.sizes.isNotEmpty) {
      final pick = await _pickSize(p);
      if (pick == null || !mounted) return;
      final z = p.sizes.firstWhere((x) => x.id == pick);
      (id, price, name) = (z.id, z.priceKobo, z.name);
    }
    final picks = await pickChoices(context, name: name, options: p.options, priceKobo: price);
    if (picks == null || !mounted) return;
    final want = bagLineKey(id, picks);
    final on = _d?.lines.where((l) => l.id != null && l.own != true && bagLineKey(l.itemId ?? '', l.picks ?? const []) == want).firstOrNull;
    final key = on?.id ?? 'new:$want';
    final most = _list?.items.where((x) => x.id == id).firstOrNull?.left;
    final n = (_qty[key] ?? 0) + 1;
    _set(key, most != null && n > most ? most : n);
  }

  /// The key of an item's row: its line on the order (not a one-off), or
  /// the one being added.
  String _keyOf(OrderDraft d, String itemId) => d.lines.where((l) => l.itemId == itemId && l.own != true && l.id != null).firstOrNull?.id ?? 'new:$itemId';

  Future<void> _addOwn() async {
    final got = await showTkOpenSheet<({String name, int price})>(context, (_) => const _OwnLineSheet());
    if (got == null || !mounted) return;
    _chain = _chain.then((_) async {
      final d = _d;
      if (d == null || _gone != null) return;
      try {
        final r = await _api.changeOrderDraft(id: d.id, body: ChangeOrderDraftRequest(version: d.version, op: 'own', name: got.name, priceKobo: got.price, quantity: 1));
        if (mounted) setState(() => _took(r));
      } on Object catch (e) {
        await _failed(e);
      }
    });
    await _chain;
  }

  /// A line with no price: its price, set on this order.
  Future<void> _price(String lineId, String name) async {
    final got = await showTkOpenSheet<int>(context, (_) => _PriceSheet(name: name));
    if (got == null || !mounted) return;
    _chain = _chain.then((_) async {
      final d = _d;
      if (d == null || _gone != null) return;
      final at = d.lines.indexWhere((l) => l.id == lineId);
      if (at < 0) return;
      try {
        final r = await _api.changeOrderDraft(id: d.id, body: ChangeOrderDraftRequest(version: d.version, op: 'price', line: at, priceKobo: got));
        if (mounted) setState(() => _took(r));
      } on Object catch (e) {
        await _failed(e);
      }
    });
    await _chain;
  }

  Future<void> _fromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final x = await pickSavedPlace(context, widget.auth);
      if (x != null && mounted) _address.text = x.address;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  Future<void> _send() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      if (!await _settled()) return;
      final d = _d!;
      if (!d.ready) {
        if (mounted) showTkToast(context, d.waits ?? 'The order is not ready to send.', error: true);
        return;
      }
      await _api.askOrderDraft(id: d.id, body: AskOrderDraftRequest(version: d.version));
      _done = true;
      if (mounted) Navigator.of(context).pop<NewOrderResult>((done: NewOrderDone.sent, chatId: widget.chat.id, name: _name, notTold: null, pay: null, cashUndo: null));
    } on Object catch (e) {
      // Changed while it went (409): the order as it is now, to send again.
      if (e is ApiError && e.status == 409) {
        await _failed(e);
      } else if (mounted) {
        showTkToast(context, errorWords(e), error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _agreed() async {
    if (_busy) return;
    // Several shops to pick up from: which one first (the server asks).
    if (_getBy == 'pickup' && _pickupPlaces.isNotEmpty && _pickupPlace == null) {
      showTkToast(context, 'Choose where they’ll pick it up', error: true);
      return;
    }
    const icons = {'transfer': 'b-send', 'cash': 'b-cash', 'bank_transfer': 'b-bank', 'on_delivery': 'b-truck', 'later': 'b-hand'};
    final pay = await showTkGoRows(
      context,
      title: 'How are they paying?',
      crumb: 'They’ve already agreed',
      rows: [
        for (final (key, words, sub) in agreedPayChoices(payPage: _list?.payPage == true, delivery: _getBy == 'delivery')) (key: key, words: words, sub: sub, icon: icons[key]!),
      ],
    );
    if (pay == null || !mounted) return;
    setState(() => _busy = true);
    try {
      if (!await _settled()) return;
      var d = _d!;
      if (!d.ready) {
        if (mounted) showTkToast(context, d.waits ?? 'The order is not ready to confirm.', error: true);
        return;
      }
      d = await _api.changeOrderDraft(id: d.id, body: ChangeOrderDraftRequest(version: d.version, op: 'details', pay: pay));
      _d = d;
      final out = await _api.confirmOrderDraft(
        id: d.id,
        body: ConfirmOrderDraftRequest(version: d.version, pickupPlaceId: _getBy == 'pickup' && _pickupPlaces.isNotEmpty ? _pickupPlace : null),
      );
      _done = true;
      if (mounted) {
        Navigator.of(context).pop<NewOrderResult>((
          done: NewOrderDone.confirmed,
          chatId: widget.chat.id,
          name: _name,
          notTold: out.told ? null : (out.toldError ?? ''),
          pay: out.order.pay,
          cashUndo: out.order.cashPaymentId == null ? null : out.order.id,
        ));
      }
    } on Object catch (e) {
      if (e is ApiError && e.status == 409) {
        await _failed(e);
      } else if (mounted) {
        showTkToast(context, errorWords(e), error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Nothing on the order as the person has it: no line wanted, and no
  /// line on it (as the server has it) that the page does not know of.
  bool _empty(OrderDraft d) =>
      !_qty.values.any((n) => n > 0) && d.lines.every((l) => (l.quantity ?? 0) <= 0 || (l.id != null && _qty.containsKey(l.id)));

  /// The page goes (back, Change, closed): an order with nothing on it is
  /// dropped; one with lines stays in their chat, and [say] says so. Empty
  /// is looked at again once every change still going has gone (Add, −,
  /// Back at once): what the server answered by then decides it.
  void _finish({required bool say}) {
    if (_done || _left) return;
    _left = true;
    _typed?.cancel();
    final d = _d;
    if (d == null) return;
    final api = _api;
    final empty = _empty(d);
    // What is shown, saved as it goes.
    if (!empty) _sync();
    unawaited(_chain.then((_) async {
      final now = _d ?? d;
      if (_done || _gone != null || !_empty(now)) return;
      try {
        await api.dropOrderDraft(id: now.id, body: DropOrderDraftRequest(version: now.version));
      } on Object catch (_) {
        // Left as it is: empty, it does not hold up their chat or the next
        // New order for them (api/order_drafts.go), and the chat's card
        // can drop it.
      }
    }));
    if (!empty && say && mounted) showTkToast(context, 'The order is kept in $_name’s chat');
  }

  // --- the page ---

  @override
  Widget build(BuildContext context) {
    return PopScope(
      onPopInvokedWithResult: (didPop, result) {
        if (didPop && result == null) _finish(say: true);
      },
      child: TkOpen(child: Builder(builder: _page)),
    );
  }

  /// The lines the page shows, as the person has them: the order's, and
  /// those just added.
  List<_Shown> _shown(OrderDraft d, ListOrderDraftsResponse list) {
    final out = <_Shown>[];
    for (final l in d.lines) {
      final id = l.id;
      if (id == null) continue;
      final chose = (l.options ?? const []).map((o) => o.choice).join(', ');
      final name = l.name ?? l.said ?? '';
      out.add((
        key: id,
        name: chose.isEmpty ? name : '$name ($chose)',
        qty: _qty[id] ?? l.quantity ?? 0,
        price: l.noPrice == true ? null : l.priceKobo,
        own: l.own == true,
        itemId: l.itemId,
      ));
    }
    for (final e in _qty.entries) {
      if (!e.key.startsWith('new:') || e.value <= 0) continue;
      final k = e.key.substring(4);
      final it = list.items.where((x) => x.id == bagItemOf(k)).firstOrNull;
      final chose = pickedOf(it?.options, bagPicksOf(k) ?? const []);
      final words = chose?.words ?? '';
      out.add((
        key: e.key,
        name: words.isEmpty ? (it?.name ?? '') : '${it?.name ?? ''} ($words)',
        qty: e.value,
        price: it?.priceKobo == null ? null : it!.priceKobo! + (chose?.add ?? 0),
        own: false,
        itemId: it?.id,
      ));
    }
    return out;
  }

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final list = _list;
    final now = (widget.now ?? DateTime.now)();
    final who = TkWhoHead(
      face: ChatAvatar(name: _name, size: 58, letterSize: 19),
      name: _name,
      line: customerLine(widget.chat, now),
      act: 'Change',
      onAct: () => Navigator.of(context).maybePop(),
    );
    void openChat() => Navigator.of(context).pop<NewOrderResult>((done: NewOrderDone.open, chatId: widget.chat.id, name: _name, notTold: null, pay: null, cashUndo: null));
    final refused = _refused == null ? null : startRefused(_name, _refused!);
    if (_taken || _gone != null || refused != null || _error != null || list == null || _d == null) {
      return TkPageScreen(
        title: 'New order',
        backLabel: 'Back to Who is it for?',
        children: [
          who,
          if (_taken)
            TkEmpty(
              mark: 'b-cart',
              ring: true,
              title: '$_name has an order being worked on',
              line: 'Finish it or drop it in their chat first.',
              action: TkMiddleWords('Open their chat', onTap: openChat),
            )
          else if (_gone != null)
            TkEmpty(
              mark: 'b-cart',
              ring: true,
              title: _gone == 'confirmed' ? 'Someone else confirmed this order' : 'Someone else dropped this order',
              line: _gone == 'confirmed' ? 'It is in Orders now.' : 'It is no longer in $_name’s chat.',
              action: Wrap(
                alignment: WrapAlignment.center,
                children: [
                  TkInWords(label: 'Open their chat', size: 15.5, room: const EdgeInsets.fromLTRB(16, 9, 14, 9), onTap: openChat),
                  TkInWords(label: 'Close', size: 15.5, quiet: true, room: const EdgeInsets.fromLTRB(12, 9, 16, 9), onTap: () => Navigator.of(context).pop<NewOrderResult>()),
                ],
              ),
            )
          else if (refused != null)
            TkEmpty(mark: 'b-alert', ring: true, amber: true, title: refused.title, line: refused.line)
          else if (_error != null)
            TkNotLoaded('The order could not be started', why: _error!, onTry: _start)
          else
            const TkSkeleton(rows: 4, label: 'Starting the order…'),
        ],
      );
    }
    final d = _d!;
    final products = orderProducts(list.items);
    final q = _q.text.trim().toLowerCase();
    bool found(String name) => q.isEmpty || name.toLowerCase().contains(q);
    final shown = _shown(d, list);
    final delivery = _getBy == 'delivery';
    final fee = !delivery
        ? 0
        : _fee.text.trim().isEmpty
            ? d.deliveryKobo
            : stock.feeKobo(_fee.text) ?? 0;
    final on = [for (final s in shown) if (s.qty > 0) s];
    final total = on.fold<int>(0, (n, s) => n + s.qty * (s.price ?? 0)) + fee;
    final unpriced = on.any((s) => s.price == null);
    final feeBad = delivery && stock.feeKobo(_fee.text) == null;
    final ready = on.isNotEmpty && !unpriced && !feeBad && (!delivery || _norm(_address.text).isNotEmpty) && !_busy;
    final items = {for (final it in list.items) it.id: it};
    // The rows a catalogue item has: its own line (or the one being added).
    final rowKeys = <String>{for (final it in list.items) _keyOf(d, it.id)};
    // A product with choices shows each of its lines under it, by their
    // choices.
    final chosen = <String>{
      for (final p in products)
        if (p.options.isNotEmpty) ...[p.id, for (final z in p.sizes) z.id],
    };
    rowKeys.addAll([for (final s in shown) if (s.itemId != null && chosen.contains(s.itemId)) s.key]);

    Widget lineRow(String key, String name, {required String itemId}) {
      final it = items[itemId];
      final s = shown.where((x) => x.key == key).firstOrNull;
      final n = s?.qty ?? 0;
      final price = s == null ? it?.priceKobo : s.price;
      final left = it?.left;
      // On the order with no price: its price is given here.
      final givePrice = n > 0 && price == null && !key.startsWith('new:');
      final gone = n == 0 && left == 0;
      final row = TkListRow(
        title: name,
        sub: givePrice ? 'No price yet · Give a price' : itemLine(price, left),
        subColor: givePrice ? look.accent : null,
        subLines: 4,
        leading: const SizedBox.shrink(),
        titleLines: 5,
        merge: false,
        semanticsLabel: givePrice ? 'Give $name a price' : null,
        onTap: givePrice ? () => unawaited(_price(key, name)) : null,
        trailing: n == 0
            ? TkAddRound(semantics: 'Add $name', onPressed: left == 0 ? null : () => _set(key, 1))
            : TkStepper(label: 'How many $name', what: name, value: n, max: left, onChanged: (v) => _set(key, v)),
      );
      return gone ? Opacity(opacity: 0.6, child: row) : row;
    }

    final rows = <Widget>[
      for (final p in products)
        if (p.options.isNotEmpty) ...[
          if (found(p.name)) ...[
            TkListRow(
              title: p.name,
              sub: p.sizes.isEmpty ? itemLine(p.priceKobo, items[p.id]?.left) : sizesPrice(p),
              subLines: 4,
              leading: const SizedBox.shrink(),
              titleLines: 5,
              merge: false,
              trailing: TkSmallButton(label: 'Add', primary: true, semantics: 'Add ${p.name}: pick its choices', onPressed: soldOutSizes(p) ? null : () => unawaited(_choices(p, d))),
            ),
            for (final s in shown)
              if (s.qty > 0 && s.itemId != null && (s.itemId == p.id || p.sizes.any((z) => z.id == s.itemId))) lineRow(s.key, s.name, itemId: s.itemId!),
          ],
        ] else if (p.sizes.isEmpty) ...[
          if (found(p.name)) lineRow(_keyOf(d, p.id), p.name, itemId: p.id),
        ] else if (found(p.name) || p.sizes.any((z) => found(z.name))) ...[
          TkListRow(
            title: p.name,
            sub: sizesPrice(p),
            subLines: 4,
            leading: const SizedBox.shrink(),
            titleLines: 5,
            merge: false,
            trailing: TkAddRound(semantics: 'Add ${p.name}: pick the size', onPressed: soldOutSizes(p) ? null : () => unawaited(_sizes(p, d))),
          ),
          for (final z in p.sizes)
            if ((_qty[_keyOf(d, z.id)] ?? 0) > 0) lineRow(_keyOf(d, z.id), z.name, itemId: z.id),
        ],
    ];
    // Lines of the order no catalogue row shows: one-off lines, a second
    // line of an item, a line the customer's words put on it.
    final others = [for (final s in shown) if (!s.key.startsWith('new:') && !rowKeys.contains(s.key)) s];
    Widget otherRow(_Shown s) {
      final givePrice = s.qty > 0 && s.price == null;
      return TkListRow(
        title: s.own || s.itemId != null ? s.name : '“${s.name}”',
        sub: givePrice
            ? 'No price yet · Give a price'
            : s.own
            ? '${s.price == null ? 'No price yet' : naira(s.price!)} · on this order only'
            : s.itemId == null
            ? 'Not in your products: finish it in their chat'
            : itemLine(s.price, items[s.itemId]?.left),
        subColor: givePrice ? look.accent : null,
        subLines: 4,
        leading: const SizedBox.shrink(),
        titleLines: 5,
        merge: false,
        semanticsLabel: givePrice ? 'Give ${s.name} a price' : null,
        onTap: givePrice ? () => unawaited(_price(s.key, s.name)) : null,
        trailing: s.qty == 0
            ? TkAddRound(semantics: 'Add ${s.name}', onPressed: () => _set(s.key, 1))
            : TkStepper(label: 'How many ${s.name}', what: s.name, value: s.qty, max: s.itemId == null ? null : items[s.itemId]?.left, onChanged: (v) => _set(s.key, v)),
      );
    }

    final totalStyle = tkOpenFigure(size: 24, color: t.text);
    return TkPageScreen(
      title: 'New order',
      backLabel: 'Back to Who is it for?',
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // The words and the total side by side; the total under them
          // when both do not fit, shrunk rather than cut when it alone is
          // wider than the foot (billions at the largest text).
          MergeSemantics(
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.end,
              spacing: 10,
              children: [
                Text(itemsWords(on.length, delivery: delivery), style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
                FittedBox(fit: BoxFit.scaleDown, child: Text(naira(total), maxLines: 1, softWrap: false, style: totalStyle)),
              ],
            ),
          ),
          const SizedBox(height: 10),
          TkCta(label: 'Send to $_name to confirm', onTap: ready ? () => unawaited(_send()) : null),
          TkMiddleWords('They’ve already agreed', onTap: ready ? () => unawaited(_agreed()) : null),
        ],
      ),
      children: [
        who,
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSection(
              title: 'Products',
              inset: 8,
              lead: products.length > 6 ? TkSearchBox(controller: _q, hint: 'Search your products', label: 'Search your products', margin: const EdgeInsets.fromLTRB(4, 8, 4, 4)) : null,
              children: [
                if (list.items.isEmpty)
                  const TkEmpty(mark: 'b-box', ring: true, title: 'No products on sale', line: 'Add your products, or a thing of your own below.')
                else if (rows.isEmpty)
                  const TkEmpty(mark: 'b-search', ring: true, title: 'No product has that name')
                else
                  ...rows,
                for (final s in others) otherRow(s),
              ],
            ),
            TkWordsLine(
              TkInWords(label: 'Add something not in the list', icon: 'b-plus', worded: true, size: 16, room: const EdgeInsets.fromLTRB(0, 8, 16, 8), onTap: _busy ? null : () => unawaited(_addOwn())),
              top: 6,
              bottom: 0,
            ),
          ],
        ),
        TkSection(
          title: 'How it gets to them',
          inset: 8,
          lead: Padding(
            padding: const EdgeInsets.only(bottom: 4),
            child: TkChips<String>(
              label: 'How it gets to them',
              padding: EdgeInsets.zero,
              chips: const [('pickup', 'They pick it up'), ('delivery', 'Delivery')],
              icons: const {'pickup': 'b-bag', 'delivery': 'b-bike'},
              on: _getBy,
              onPick: (v) {
                setState(() => _getBy = v);
                _sync();
              },
            ),
          ),
          children: [
            // Two or more pickup places: which shop, as the app's checkout.
            if (!delivery)
              for (final p in _pickupPlaces)
                TkPickRow(
                  key: ValueKey('pickup ${p.id}'),
                  title: p.name,
                  sub: (p.address ?? '').trim(),
                  on: _pickupPlace == p.id,
                  ring: true,
                  onTap: () {
                    setState(() => _pickupPlace = p.id);
                    _sync();
                  },
                ),
          ],
        ),
        TkFormGroup(
          children: [
            if (delivery) ...[
              TkKitField(
                key: const ValueKey('address'),
                label: 'Deliver to',
                child: TkTextBox(
                  controller: _address,
                  max: 300,
                  lines: 2,
                  voice: false,
                  grip: false,
                  hint: 'Shop 14, Bodija market',
                  end: SavedButton(semantics: 'Pick from your saved places', picking: _picking, busy: _busy, onPressed: () => unawaited(_fromSaved())),
                ),
              ),
              TkKitField(
                key: const ValueKey('fee'),
                label: 'Delivery fee',
                error: feeBad
                    ? 'Enter an amount, like 1500.'
                    : d.feeAsk == true && _fee.text.trim().isEmpty
                        ? 'Not in your delivery areas. Set the fee, 0 if free.'
                        : null,
                child: TkTextBox(controller: _fee, money: true, prefix: '₦', hint: '0'),
              ),
            ],
            // The note goes to the customer with the order: said so.
            // Keyed, as the two above: they come and go with Delivery, and a
            // note being typed or spoken must stay the note's.
            TkKitField(key: const ValueKey('note'), label: 'Note to them', hint: 'Sent to them with the order', child: TkTextBox(controller: _note, lines: 2, max: 500, grip: false, hint: 'Friday morning, please')),
          ],
        ),
      ],
    );
  }
}

/// "Something not in the list": its name and price, a line on this order
/// only (never one of the business's products).
class _OwnLineSheet extends StatefulWidget {
  const _OwnLineSheet();

  @override
  State<_OwnLineSheet> createState() => _OwnLineSheetState();
}

class _OwnLineSheetState extends State<_OwnLineSheet> {
  final _what = TextEditingController();
  final _price = TextEditingController();

  @override
  void initState() {
    super.initState();
    _what.addListener(() => setState(() {}));
    _price.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _what.dispose();
    _price.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final price = priceKobo(_price.text) ?? 0;
    final problem = priceProblem(_price.text);
    final ok = _what.text.trim().isNotEmpty && price > 0 && problem.isEmpty;
    return TkFormSheet(
      title: 'Something not in the list',
      crumb: 'On this order only',
      fit: true,
      action: 'Add to the order',
      onAction: ok ? () => Navigator.of(context).pop((name: _what.text.trim(), price: price)) : null,
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'What', child: TkTextBox(controller: _what, max: 120, hint: 'Crate packaging', voice: false)),
            TkKitField(label: 'Price', error: problem.isEmpty ? null : problem, child: TkTextBox(controller: _price, money: true, prefix: '₦', hint: '1,500')),
          ],
        ),
      ],
    );
  }
}

/// A price for a line with none, on this order.
class _PriceSheet extends StatefulWidget {
  const _PriceSheet({required this.name});
  final String name;

  @override
  State<_PriceSheet> createState() => _PriceSheetState();
}

class _PriceSheetState extends State<_PriceSheet> {
  final _price = TextEditingController();

  @override
  void initState() {
    super.initState();
    _price.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _price.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final price = priceKobo(_price.text) ?? 0;
    final problem = priceProblem(_price.text);
    return TkFormSheet(
      title: 'Price of ${widget.name}',
      crumb: 'On this order only',
      fit: true,
      action: 'Set the price',
      onAction: price > 0 && problem.isEmpty ? () => Navigator.of(context).pop(price) : null,
      children: [
        TkFormGroup(
          children: [TkKitField(label: 'Price', error: problem.isEmpty ? null : problem, child: TkTextBox(controller: _price, money: true, prefix: '₦', figure: 31, hint: '1,500'))],
        ),
      ],
    );
  }
}
