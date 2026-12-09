// New order, from the Orders tab's round + (the founder's demo, 9 December
// 2026; docs/spec/mobile-app-look.md, "New order"): an order for a
// customer the business already chats with, put together on a page and
// sent to their chat to confirm, or confirmed at once when they have
// already agreed. It is the chat's own order (an order draft in their
// thread, api/order_drafts.go): started when the page opens, changed as
// the person adds and steps lines, dropped when they back out with
// nothing on it. Someone paying in front of you is Record a sale.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show TkStepper, errorWords;
import '../kit/icon.dart';
import '../kit/look.dart' show TkCallout, tkTabular;
import '../kit/notice.dart' show showTkToast;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkSearchBox;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, showTkSheet;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'customer_orders.dart' show priceKobo, priceProblem;
import 'groups.dart' show pickOneOf;
import 'saved_fill.dart' show SavedButton, pickSavedPlace;
import 'stock_page.dart' as stock show feeKobo;
import 'storefront_orders_page.dart' show relativeAge;
import 'words.dart' show naira;

/// How a New order ended: sent to the customer to confirm, confirmed, or
/// their chat to open (an order there already being worked on).
enum NewOrderDone { sent, confirmed, open }

/// What New order comes to: how it ended, the customer's chat and name,
/// and a send that failed after confirming (their words).
typedef NewOrderResult = ({NewOrderDone done, String chatId, String name, String? notTold});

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

// --- step 1: who it is for ---

/// "Who is it for?": the business's customer chats, the most recent first,
/// searched by name; Someone paying in front of you is Record a sale.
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

  DateTime get _now => (widget.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
    unawaited(_load());
  }

  @override
  void dispose() {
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

  Future<void> _pick(CustomerChat c) async {
    final r = await tkPush<NewOrderResult>(context, NewOrderPage(auth: widget.auth, chat: c, now: widget.now));
    if (r != null && mounted) Navigator.of(context).pop(r);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final all = _all;
    final shown = all == null ? const <CustomerChat>[] : customersMatching(all, _q.text);
    return TkPageScreen(
      title: 'Who is it for?',
      backLabel: 'Back to Orders',
      onRefresh: _load,
      under: TkSearchBox(controller: _q, hint: 'Search customers', label: 'Search customers', margin: const EdgeInsets.fromLTRB(16, 0, 16, 8)),
      children: [
        if (_error != null)
          TkCallout(leading: TkIcon('b-warn', size: 20, color: t.danger), title: 'Your customers could not be read', sub: _error, color: t.danger)
        else if (all == null)
          const TkSkeleton(rows: 4, label: 'Loading your customers…')
        else if (all.isEmpty)
          const TkEmpty(icon: 'b-chat', title: 'No customers to order for yet', line: 'Customers who write to you show here.')
        else if (shown.isEmpty)
          const TkEmpty(icon: 'b-search', title: 'No customer has that name', line: 'Try fewer letters, or another part of their name.')
        else
          TkSection(
            title: _q.text.trim().isEmpty ? 'Recent' : null,
            children: [
              for (final c in shown)
                TkListRow(
                  title: c.name,
                  sub: customerLine(c, _now),
                  chevron: false,
                  semanticsLabel: 'New order for ${c.name}',
                  onTap: () => unawaited(_pick(c)),
                ),
            ],
          ),
        // As drawn: one quiet line under the list.
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Text('Someone paying in front of you is Record a sale.', style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
        ),
      ],
    );
  }
}

// --- step 2: the order ---

/// A product as the order page lists it: one sold as it is, or one sold
/// in sizes (each its own item, picked from a sheet).
typedef OrderProduct = ({String id, String name, int? priceKobo, List<ListOrderDraftsResponseItemsItem> sizes});

/// The catalogue's items as products: a product's sizes under it, in the
/// order the catalogue has them.
List<OrderProduct> orderProducts(List<ListOrderDraftsResponseItemsItem> items) {
  final out = <OrderProduct>[];
  final at = <String, int>{};
  for (final it in items) {
    final p = it.product;
    if (p == null || p.isEmpty) {
      out.add((id: it.id, name: it.name, priceKobo: it.priceKobo, sizes: const []));
      continue;
    }
    final i = at[p];
    if (i == null) {
      at[p] = out.length;
      out.add((id: p, name: it.productName ?? it.name, priceKobo: it.priceKobo, sizes: [it]));
    } else {
      out[i].sizes.add(it);
    }
  }
  return out;
}

/// The words for what a sized product costs: its one price, or "From …".
String sizesPrice(OrderProduct p) {
  final prices = {for (final z in p.sizes) ?z.priceKobo};
  if (prices.isEmpty) return '${p.sizes.length} sizes';
  final least = prices.reduce((a, b) => a < b ? a : b);
  return prices.length == 1 ? naira(least) : 'From ${naira(least)}';
}

/// "3 items + delivery": the foot's words.
String itemsWords(int lines, {required bool delivery}) => '${lines == 1 ? '1 item' : '$lines items'}${delivery ? ' + delivery' : ''}';

/// Words collapsed to single spaces, as the server keeps them.
String _norm(String s) => s.split(RegExp(r'\s+')).where((w) => w.isNotEmpty).join(' ');

/// How a customer who has agreed pays, as the order's confirm takes it:
/// the pay page (only where the business has one), at the door (only for
/// a delivery), or arranged by the business.
List<(String, String, String)> agreedPayChoices({required bool payPage, required bool delivery}) => [
  if (payPage) ('transfer', 'Send them a pay link', 'By transfer, on its page'),
  if (delivery) ('on_delivery', 'They pay on delivery', 'At the door'),
  ('later', 'I’ll arrange it with them', 'Cash, or as you agree'),
];

/// The order page: the customer, the catalogue with Add and − n +, a line
/// of their own, how it gets to them, a note; the foot's total, Send to
/// them to confirm, and They've already agreed.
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

  /// How many of each item the person wants: shown at once, the order on
  /// the server brought to it one change at a time.
  final _want = <String, int>{};

  /// Lines of their own (a thing not in the catalogue), by item.
  final _own = <String>{};
  final _names = <String, String>{};
  String _getBy = 'pickup';
  final _q = TextEditingController();
  final _address = TextEditingController();
  final _fee = TextEditingController();
  final _note = TextEditingController();
  bool _picking = false;
  bool _busy = false;

  /// Sent or confirmed: nothing is dropped as the page goes.
  bool _done = false;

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
    try {
      final d = await _api.startOrderDraft(id: widget.chat.id);
      final l = await _api.listOrderDrafts(id: widget.chat.id);
      if (!mounted) {
        // Gone while it started: nothing on it, so it goes too.
        unawaited(_api.dropOrderDraft(id: d.id, body: DropOrderDraftRequest(version: d.version)).then((_) {}, onError: (Object _) {}));
        return;
      }
      // Where their last order went, if one did: the address a delivery
      // starts with.
      final last = l.orders.reversed.where((o) => o.id != d.id && (o.address ?? '').isNotEmpty).firstOrNull;
      setState(() {
        _d = d;
        _list = l;
        for (final it in l.items) {
          _names[it.id] = it.name;
        }
        if (last != null) _address.text = last.address!;
      });
      _sync();
    } on ApiError catch (e) {
      if (mounted) setState(() => e.status == 409 ? _taken = true : _error = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  // --- bringing the order on the server to what is shown ---

  void _sync() => _chain = _chain.then((_) => _converge());

  /// Every change still to make, one at a time, each on the version the
  /// last one answered.
  Future<void> _converge() async {
    for (var n = 0; n < 100; n++) {
      final d = _d;
      if (d == null) return;
      final change = _next(d);
      if (change == null) return;
      try {
        _took(await _api.changeOrderDraft(id: d.id, body: change));
      } on Object catch (e) {
        await _failed(e);
        return;
      }
    }
  }

  ChangeOrderDraftRequest? _next(OrderDraft d) {
    for (final e in _want.entries) {
      final i = d.lines.indexWhere((l) => l.itemId == e.key);
      final have = i < 0 ? 0 : (d.lines[i].quantity ?? 0);
      if (e.value == have) continue;
      if (i < 0) return ChangeOrderDraftRequest(version: d.version, op: 'add', itemId: e.key, quantity: e.value);
      if (e.value <= 0) return ChangeOrderDraftRequest(version: d.version, op: 'remove', line: i);
      return ChangeOrderDraftRequest(version: d.version, op: 'quantity', line: i, quantity: e.value);
    }
    final delivery = _getBy == 'delivery';
    final fee = delivery ? stock.feeKobo(_fee.text) : null;
    final address = _norm(_address.text);
    final note = _norm(_note.text);
    final getBy = d.fulfilment != _getBy;
    final where = delivery && address != (d.address ?? '');
    final paid = fee != null && fee != d.deliveryKobo;
    final said = note != (d.note ?? '');
    if (!getBy && !where && !paid && !said) return null;
    return ChangeOrderDraftRequest(
      version: d.version,
      op: 'details',
      fulfilment: getBy ? _getBy : null,
      address: where ? address : null,
      deliveryKobo: paid || (getBy && delivery && fee != null) ? fee : null,
      note: said ? note : null,
    );
  }

  /// The order as the server answered: lines put on it elsewhere (a line
  /// of their own) are shown too.
  void _took(OrderDraft d) {
    _d = d;
    for (final l in d.lines) {
      final id = l.itemId;
      if (id == null) continue;
      _want.putIfAbsent(id, () => l.quantity ?? 0);
      _names.putIfAbsent(id, () => l.name ?? '');
    }
    if (mounted) setState(() {});
  }

  /// A change refused: said, and what is shown goes back to the order as
  /// it is saved.
  Future<void> _failed(Object e) async {
    if (mounted) showTkToast(context, errorWords(e), error: true);
    try {
      final l = await _api.listOrderDrafts(id: widget.chat.id);
      final d = l.orders.where((o) => o.id == _d?.id).firstOrNull;
      if (d == null) return;
      _d = d;
      _want
        ..clear()
        ..addAll({for (final x in d.lines) if (x.itemId != null) x.itemId!: x.quantity ?? 0});
      if (mounted) setState(() {});
    } on Object catch (_) {
      // Read again on the next change.
    }
  }

  void _set(String id, int n) {
    setState(() => _want[id] = n < 0 ? 0 : n);
    _sync();
  }

  /// Everything shown is saved first.
  Future<bool> _settled() async {
    _typed?.cancel();
    _sync();
    await _chain;
    final d = _d;
    return d != null && _next(d) == null;
  }

  // --- what the page does ---

  Future<void> _sizes(OrderProduct p) async {
    final pick = await pickOneOf(
      context,
      title: p.name,
      choices: [for (final z in p.sizes) (z.id, z.name, z.priceKobo == null ? 'No price yet' : naira(z.priceKobo!))],
    );
    if (pick != null && mounted) _set(pick, (_want[pick] ?? 0) + 1);
  }

  Future<void> _addOwn() async {
    final got = await showTkSheet<({String name, int price})>(context, (_) => const _OwnLineSheet());
    if (got == null || !mounted) return;
    _chain = _chain.then((_) async {
      final d = _d;
      if (d == null) return;
      try {
        final r = await _api.changeOrderDraft(
          id: d.id,
          body: ChangeOrderDraftRequest(version: d.version, op: 'new_product', line: -1, name: got.name, priceKobo: got.price),
        );
        final id = r.lines.lastOrNull?.itemId;
        if (id != null) _own.add(id);
        _took(r);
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
      if (mounted) Navigator.of(context).pop<NewOrderResult>((done: NewOrderDone.sent, chatId: widget.chat.id, name: _name, notTold: null));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _agreed() async {
    if (_busy) return;
    final pay = await pickOneOf(
      context,
      title: 'How are they paying?',
      choices: agreedPayChoices(payPage: _list?.payPage == true, delivery: _getBy == 'delivery'),
      icons: const {'transfer': 'b-send', 'on_delivery': 'b-truck', 'later': 'b-cash'},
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
      final out = await _api.confirmOrderDraft(id: d.id, body: ConfirmOrderDraftRequest(version: d.version));
      _done = true;
      if (mounted) {
        Navigator.of(context).pop<NewOrderResult>((done: NewOrderDone.confirmed, chatId: widget.chat.id, name: _name, notTold: out.told ? null : (out.toldError ?? '')));
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Backed out: an order with nothing on it goes; one with lines stays in
  /// their chat, to finish there.
  void _left() {
    if (_done) return;
    _typed?.cancel();
    final empty = !_want.values.any((n) => n > 0);
    final api = _api;
    if (empty) {
      unawaited(_chain.then((_) async {
        final d = _d;
        if (d == null) return;
        try {
          await api.dropOrderDraft(id: d.id, body: DropOrderDraftRequest(version: d.version));
        } on Object catch (_) {
          // Left as it is: the chat's card can drop it.
        }
      }));
      return;
    }
    _sync();
    showTkToast(context, 'The order is kept in $_name’s chat');
  }

  // --- the page ---

  @override
  Widget build(BuildContext context) {
    return PopScope(
      onPopInvokedWithResult: (didPop, result) {
        if (didPop && result == null) _left();
      },
      child: _page(context),
    );
  }

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final list = _list;
    final now = (widget.now ?? DateTime.now)();
    final who = TkSection(
      title: 'Customer',
      children: [
        TkListRow(
          title: _name,
          sub: customerLine(widget.chat, now),
          chevron: false,
          trailing: TkTextButton(label: 'Change', semantics: 'Change the customer', onTap: () => Navigator.of(context).maybePop()),
        ),
      ],
    );
    if (_taken || _error != null || list == null || _d == null) {
      return TkPageScreen(
        title: 'New order',
        backLabel: 'Back to Who is it for?',
        children: [
          who,
          if (_taken)
            TkEmpty(
              icon: 'b-cart',
              title: '$_name has an order being worked on',
              line: 'Finish it or drop it in their chat first.',
              action: TkTextButton(
                label: 'Open their chat',
                onTap: () => Navigator.of(context).pop<NewOrderResult>((done: NewOrderDone.open, chatId: widget.chat.id, name: _name, notTold: null)),
              ),
            )
          else if (_error != null)
            TkCallout(leading: TkIcon('b-warn', size: 20, color: t.danger), title: 'The order could not be started', sub: _error, color: t.danger)
          else
            const TkSkeleton(rows: 4, label: 'Starting the order…'),
        ],
      );
    }
    final d = _d!;
    final products = orderProducts(list.items);
    final q = _q.text.trim().toLowerCase();
    bool found(String name) => q.isEmpty || name.toLowerCase().contains(q);
    // What each line costs: as the order has it (a price of their own
    // kept), else the catalogue's.
    final prices = <String, int>{
      for (final it in list.items)
        if (it.priceKobo != null) it.id: it.priceKobo!,
      for (final l in d.lines)
        if (l.itemId != null && l.priceKobo != null) l.itemId!: l.priceKobo!,
    };
    final delivery = _getBy == 'delivery';
    final fee = delivery ? (stock.feeKobo(_fee.text) ?? 0) : 0;
    final on = [for (final e in _want.entries) if (e.value > 0) e];
    final total = on.fold<int>(0, (n, e) => n + e.value * (prices[e.key] ?? 0)) + fee;
    final catalogue = <String>{for (final it in list.items) it.id};
    final ownLines = [for (final e in on) if (!catalogue.contains(e.key)) e.key];
    final feeBad = delivery && stock.feeKobo(_fee.text) == null;
    final ready = on.isNotEmpty && !feeBad && (!delivery || _norm(_address.text).isNotEmpty) && !_busy;

    Widget lineRow(String id, String name, {String? sub, String icon = 'b-box'}) {
      final n = _want[id] ?? 0;
      return TkListRow(
        title: name,
        sub: sub ?? (prices[id] == null ? 'No price yet' : naira(prices[id]!)),
        icon: icon,
        titleLines: 2,
        chevron: false,
        merge: false,
        trailing: n == 0
            ? TkSmallButton(label: 'Add', semantics: 'Add $name', onPressed: () => _set(id, 1))
            : TkStepper(label: 'How many $name', what: name, value: n, onChanged: (v) => _set(id, v)),
      );
    }

    final rows = <Widget>[
      for (final p in products)
        if (p.sizes.isEmpty) ...[
          if (found(p.name)) lineRow(p.id, p.name),
        ] else if (found(p.name) || p.sizes.any((z) => found(z.name))) ...[
          TkListRow(
            title: p.name,
            sub: sizesPrice(p),
            icon: 'b-box',
            titleLines: 2,
            chevron: false,
            merge: false,
            trailing: TkSmallButton(label: 'Add', semantics: 'Add ${p.name}: pick the size', onPressed: () => unawaited(_sizes(p))),
          ),
          for (final z in p.sizes)
            if ((_want[z.id] ?? 0) > 0) lineRow(z.id, z.name, icon: 'b-box'),
        ],
    ];
    return TkPageScreen(
      title: 'New order',
      backLabel: 'Back to Who is it for?',
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MergeSemantics(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.baseline,
              textBaseline: TextBaseline.alphabetic,
              children: [
                Expanded(child: Text(itemsWords(on.length, delivery: delivery), style: tkText(size: 14, color: t.muted))),
                const SizedBox(width: 10),
                Text(naira(total), style: tkText(size: 20, weight: 700, color: t.text).copyWith(fontFeatures: tkTabular)),
              ],
            ),
          ),
          const SizedBox(height: 10),
          TkCta(label: 'Send to $_name to confirm', onTap: ready ? () => unawaited(_send()) : null),
          const SizedBox(height: 2),
          Center(child: TkTextButton(label: 'They’ve already agreed', onTap: ready ? () => unawaited(_agreed()) : null)),
        ],
      ),
      children: [
        who,
        TkSection(
          title: 'Products',
          children: [
            if (products.length > 6) TkSearchBox(controller: _q, hint: 'Search your products', label: 'Search your products', margin: const EdgeInsets.fromLTRB(0, 4, 0, 4)),
            if (list.items.isEmpty)
              const TkEmpty(icon: 'b-box', title: 'No products on sale', line: 'Add your products, or a thing of your own below.')
            else if (rows.isEmpty)
              const TkEmpty(icon: 'b-search', title: 'No product has that name')
            else
              ...rows,
            for (final id in ownLines) lineRow(id, _names[id] ?? '', sub: prices[id] == null ? 'Your own' : '${naira(prices[id]!)} · your own', icon: 'b-note'),
          ],
        ),
        if (widget.auth.can('storefront.manage|table.edit'))
          Align(
            alignment: Alignment.centerLeft,
            child: TkTextButton(label: '+ Add something not in the list', semantics: 'Add something not in the list', onTap: _busy ? null : () => unawaited(_addOwn())),
          ),
        TkSection(
          title: 'How it gets to them',
          children: [
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 6),
              child: TkChoiceChips<String>(
                label: 'How it gets to them',
                chips: const [('pickup', 'They pick it up'), ('delivery', 'Delivery')],
                on: _getBy,
                onPick: (v) {
                  setState(() => _getBy = v);
                  _sync();
                },
              ),
            ),
            if (delivery) ...[
              TkKitField(
                label: 'Deliver to',
                child: Row(
                  children: [
                    Expanded(child: TkTextBox(controller: _address, max: 300, hint: 'Shop 14, Bodija market')),
                    const SizedBox(width: 8),
                    SavedButton(semantics: 'Pick from your saved places', picking: _picking, onPressed: () => unawaited(_fromSaved())),
                  ],
                ),
              ),
              const SizedBox(height: 10),
              TkKitField(
                label: 'Delivery fee',
                error: feeBad ? 'Enter an amount, like 1500.' : null,
                child: TkTextBox(controller: _fee, money: true, prefix: '₦', hint: '0'),
              ),
            ],
          ],
        ),
        TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, lines: 2, max: 500, hint: 'Friday morning, please')),
      ],
    );
  }
}

/// "Something not in the list": its name and price; it joins the
/// business's products as it goes on the order (as the chat's card adds a
/// line's thing as a product).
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
      action: 'Add to the order',
      foot: 'It joins your products too.',
      onAction: ok ? () => Navigator.of(context).pop((name: _what.text.trim(), price: price)) : null,
      children: [
        TkKitField(label: 'What', child: TkTextBox(controller: _what, hint: 'Crate packaging', voice: false)),
        TkKitField(label: 'Price', error: problem.isEmpty ? null : problem, child: TkTextBox(controller: _price, money: true, prefix: '₦', hint: '1,500')),
      ],
    );
  }
}
