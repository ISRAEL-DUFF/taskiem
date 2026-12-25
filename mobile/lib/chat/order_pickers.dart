// Picking an order, a rider or a booking for what is done to one (as drawn
// 9 December 2026, docs/spec/mobile-app-look.md "Pickers"): the list to
// pick from, the search fixed under the head, then a sheet that shows the
// thing picked (who, what, the money) with the one button that does it.
// Opened by the menus' rows (Refund an order, Mark ready or delivered,
// Give an order to a rider, Take an order back, Cancel or Move a booking)
// in place of a form of chips.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/look.dart';
import '../kit/modal.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkLines, showTkSheet;
import '../kit/mobile.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkSheetWords, showTkOpenSheet;
import '../kit/open_stock.dart' show TkThingHead;
import '../theme/look.dart';
import '../kit/icon.dart' show TkIcon;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show dayLabel, lagosDay, lagosTime, whenLabel;
import 'bookings_page.dart' show BookingRow, addDays, canChange, cancelBooking, groupByDay, moveBooking;
import 'groups.dart' show askSure;
import 'menu_card.dart' show runActionHere;
import 'riders_page.dart' show RidersPage;
import 'storefront_orders_page.dart' show StorefrontOrderPage, deliveryStatus, isHeld, isShopOrder, offerOutcome, orderWhat, relativeAge, ridersCarry;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => [for (final x in (v as List? ?? const [])) if (x is Map) x.cast<String, dynamic>()];
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v is String ? v : '';
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};

/// What an orders picker is open for.
enum OrdersDo { refund, move, give, back }

/// The customer's name, else their phone, else "A customer".
String customerOf(Map<String, dynamic> o) {
  final c = _map(o['customer']);
  return [_str(c['name']), _str(c['phone'])].firstWhere((x) => x.trim().isNotEmpty, orElse: () => 'A customer');
}

String _first(String name) => name.contains('•') || name == 'A customer' ? 'the customer' : name.split(' ').first;

/// The money due back: a booking's deposit, else the order's total.
int refundKoboOf(Map<String, dynamic> o) => _int(o['deposit_kobo']) > 0 ? _int(o['deposit_kobo']) : _int(o['total_kobo']);

/// Paid by card (through Paystack): refunded here. Else by transfer:
/// sent back from the bank, then marked.
bool paidByCard(Map<String, dynamic> o) {
  final by = _str(o['paid_by']);
  return by.isEmpty || by == 'card';
}

Widget _face(String name, {double size = 44}) => TkFace(tkInitials(name), size: size);

Widget _figure(BuildContext context, String label, String value, List<String> lines, {String? semantics}) {
  final t = TkTheme.tokens(context);
  return Padding(
    padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
    child: Semantics(
      container: true,
      label: semantics ?? '$label $value',
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(label, style: tkText(size: 13, color: t.muted)),
          const SizedBox(height: 2),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(value, style: tkFigure(context, size: 28))),
          for (final l in lines) ...[const SizedBox(height: 3), Text(l, style: tkText(size: 13.5, color: t.muted))],
        ],
      ),
    ),
  );
}

/// What they ordered, line by line, with its money.
Widget _basket(BuildContext context, Map<String, dynamic> o) {
  final t = TkTheme.tokens(context);
  final lines = _maps(o['basket']);
  if (lines.isEmpty) return const SizedBox.shrink();
  Widget row(String a, String b) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 5),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(child: Text(a, style: tkText(size: 15, color: t.text))),
        const SizedBox(width: 12),
        Text(b, style: tkText(size: 15, color: t.text).copyWith(fontFeatures: tkTabular)),
      ],
    ),
  );
  return Container(
    padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
    decoration: BoxDecoration(border: Border(top: BorderSide(color: TkLook.of(context).line))),
    child: Column(
      children: [
        for (final l in lines)
          row('${_str(l['name'])}${_int(l['quantity']) > 1 ? ' × ${_int(l['quantity'])}' : ''}', naira(_int(l['line_kobo']) > 0 ? _int(l['line_kobo']) : _int(l['price_kobo']) * (_int(l['quantity']) == 0 ? 1 : _int(l['quantity'])))),
        if (_int(o['delivery_kobo']) > 0) row('Delivery${_str(o['zone']).isEmpty ? '' : ' to ${_str(o['zone'])}'}', naira(_int(o['delivery_kobo']))),
      ],
    ),
  );
}

/// A menu row about orders, opened on its picker; [ref] (what Taskiem took
/// from the words) goes straight to its sheet.
class OrdersPickPage extends StatefulWidget {
  const OrdersPickPage({super.key, required this.auth, required this.does, this.ref, this.to, this.backLabel = 'Back', this.now});
  final Auth auth;
  final OrdersDo does;
  final String? ref;

  /// Mark ready or delivered: which, as Taskiem took it from the words.
  final String? to;
  final String backLabel;
  final DateTime Function()? now;

  @override
  State<OrdersPickPage> createState() => _OrdersPickPageState();
}

class _OrdersPickPageState extends State<OrdersPickPage> {
  Transport get _t => widget.auth.transport;
  final _search = TextEditingController();

  /// The orders (refund: those due; move and give: the open ones).
  List<Map<String, dynamic>>? _orders;

  /// Refund: the ones refunded. Give and back: the deliveries under way.
  List<Map<String, dynamic>> _other = const [];
  String? _error;
  bool _busy = false;
  bool _asked = false;

  /// The chip on: the first list, or the second.
  bool _second = false;

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    unawaited(_load());
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<List<Map<String, dynamic>>> _get(String status) async => _maps((await _t.send('GET', '/v1/storefront/orders', query: {'status': status}) as Map)['orders']);

  Future<void> _load() async {
    try {
      switch (widget.does) {
        case OrdersDo.refund:
          final due = await _get('refund_due');
          var done = const <Map<String, dynamic>>[];
          try {
            done = await _get('refunded');
          } on Object {
            // The refunded ones are left out this time.
          }
          if (mounted) setState(() => (_orders = due, _other = done, _error = null));
        case OrdersDo.move:
          final open = await _get('open');
          if (mounted) setState(() => (_orders = [for (final o in open) if (isShopOrder(o['kind'])) o], _error = null));
        case OrdersDo.give || OrdersDo.back:
          var out = const <Map<String, dynamic>>[];
          try {
            out = [for (final d in _maps((await _t.send('GET', '/v1/deliveries', query: {'open': 'true'}) as Map)['deliveries'])) if (isHeld(d) || d['status'] == 'offered') d];
          } on Object {
            // Riders are not set up here: none under way.
          }
          final open = widget.does == OrdersDo.give ? await _get('open') : const <Map<String, dynamic>>[];
          final taken = {for (final d in out) _str(d['reference'])};
          if (mounted) {
            setState(() => (
              _orders = [
                for (final o in open)
                  if (ridersCarry(o['kind']) && o['fulfilment'] == 'delivery' && o['stage'] != 'on_the_way' && const {'paid', 'accepted'}.contains(o['status']) && !taken.contains(_str(o['reference']))) o,
              ],
              _other = out,
              _second = widget.does == OrdersDo.back,
              _error = null,
            ));
          }
      }
      _askOnce();
    } on Object catch (e) {
      if (mounted) setState(() => _error = e is ApiError && e.message.isNotEmpty ? e.message : 'You’re offline. Your orders show when you’re back online.');
    }
  }

  /// An order named in the words: its sheet, once; else the search.
  void _askOnce() {
    final ref = widget.ref?.trim().toUpperCase() ?? '';
    if (_asked || ref.isEmpty) return;
    _asked = true;
    final o = [...?_orders, ..._other].where((x) => _str(x['reference']).toUpperCase() == ref).firstOrNull;
    if (o == null) {
      _search.text = widget.ref!.trim();
      return;
    }
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) unawaited(_pick(o));
    });
  }

  bool _has(Map<String, dynamic> o) {
    final q = _search.text.trim().toLowerCase();
    if (q.isEmpty) return true;
    final c = _map(o['customer']);
    return [_str(o['reference']), _str(c['name']), _str(c['phone']), _str(o['rider']), orderWhat(o), _str(o['zone'])].any((s) => s.toLowerCase().contains(q));
  }

  Future<void> _pick(Map<String, dynamic> o) async {
    if (_busy) return;
    switch (widget.does) {
      case OrdersDo.refund:
        if (o['status'] != 'refund_due') return _openOrder(o);
        final done = await showTkSheet<String>(context, (_) => RefundSheet(auth: widget.auth, order: o, onOrder: () => _openOrder(o)));
        if (done != null && mounted) {
          showTkToast(context, done);
          unawaited(_load());
        }
      case OrdersDo.move:
        final to = await showTkSheet<String>(context, (_) => MarkOrderSheet(order: o, to: widget.to));
        if (to == null || !mounted) return;
        setState(() => _busy = true);
        if (to == 'self') {
          await _deliverSelf(_str(o['reference']));
          if (mounted) setState(() => _busy = false);
          unawaited(_load());
          return;
        }
        await runActionHere(context, widget.auth, 'orders.move', 'Mark ready or delivered', {'ref': _str(o['reference']), 'to': to});
        if (mounted) setState(() => _busy = false);
        unawaited(_load());
      case OrdersDo.give:
        if (o['rider_id'] != null) return _takeBack(o);
        final done = await showTkSheet<String>(context, (_) => GiveRiderSheet(auth: widget.auth, order: o));
        if (done != null && mounted) {
          showTkToast(context, done);
          unawaited(_load());
        }
      case OrdersDo.back:
        await _takeBack(o);
    }
  }

  /// The business takes it to the customer itself: they are told.
  Future<void> _deliverSelf(String ref) async {
    try {
      final a = await _t.send('POST', '/v1/orders/batch', body: {'action': 'deliver_self', 'references': [ref], 'key': RequestKey(prefix: 'self').of({'ref': ref})});
      final not = a is Map ? _maps(a['not_moved']).firstOrNull : null;
      if (mounted) showTkToast(context, not == null ? 'You have $ref. The customer is told it’s on the way' : _str(not['why']), error: not != null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'It was not changed. Try again.', error: true);
    }
  }

  Future<void> _openOrder(Map<String, dynamic> o) => Navigator.of(context).push(
    TkRoute<void>(pageBuilder: (_, _, _) => StorefrontOrderPage(auth: widget.auth, reference: _str(o['reference']), now: widget.now, backLabel: 'Back')),
  );

  /// Take an order back from the rider who has it (a delivery under way).
  Future<void> _takeBack(Map<String, dynamic> d) async {
    final rider = _str(d['rider']).isEmpty ? 'the rider' : _str(d['rider']);
    if (!await askSure(
      context,
      title: 'Take ${d['reference']} back from $rider?',
      body: 'They are told, and you can give it to another rider.',
      ok: 'Take it back',
      danger: true,
      face: _str(d['rider']),
      icon: 'b-bike',
    )) {
      return;
    }
    setState(() => _busy = true);
    try {
      await _t.send('POST', '/v1/storefront/orders/${Uri.encodeComponent(_str(d['reference']))}/release', body: const {});
      if (mounted) showTkToast(context, '${d['reference']} is taken back from $rider');
      unawaited(_load());
    } on Object catch (e) {
      if (mounted) showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'It was not taken back. Try again.', error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  TkListRow _orderRow(Map<String, dynamic> o, {bool faded = false}) {
    final now = (widget.now ?? DateTime.now)();
    final name = customerOf(o);
    final card = paidByCard(o);
    final sub = switch (widget.does) {
      OrdersDo.refund when o['status'] == 'refund_due' => [_str(o['reference']), o['kind'] == 'booking' ? 'booking' : null, card ? 'card' : 'transfer'],
      OrdersDo.refund => [_str(o['reference']), card ? 'to their card' : 'by bank transfer'],
      _ => [_str(o['reference']), if (_str(o['zone']).isNotEmpty) 'to ${_str(o['zone'])}', orderWhat(o)],
    }.whereType<String>().where((x) => x.isNotEmpty).join(' · ');
    final kobo = widget.does == OrdersDo.refund ? refundKoboOf(o) : _int(o['total_kobo']);
    return TkListRow(
      title: name,
      sub: sub,
      subLines: 1,
      face: Opacity(opacity: faded ? 0.55 : 1, child: _face(name)),
      chevron: false,
      amountKobo: kobo > 0 ? kobo : null,
      amountSub: relativeAge(_str(o['decided_at']).isNotEmpty ? _str(o['decided_at']) : _str(o['created_at']), now),
      onTap: () => unawaited(_pick(o)),
    );
  }

  TkListRow _deliveryRow(Map<String, dynamic> d) {
    final st = deliveryStatus(_str(d['status']));
    final rider = _str(d['rider']);
    return TkListRow(
      title: _str(d['reference']),
      sub: [rider, st.label.toLowerCase(), if (_str(d['zone']).isNotEmpty) _str(d['zone'])].where((x) => x.isNotEmpty).join(' · '),
      subLines: 1,
      face: _face(rider.isEmpty ? '?' : rider),
      chevron: false,
      amountSub: 'Take back',
      amountSubColor: TkLook.of(context).accent,
      onTap: () => unawaited(_pick(d)),
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final orders = _orders;
    final title = switch (widget.does) {
      OrdersDo.refund => 'Refund an order',
      OrdersDo.move => 'Mark ready or delivered',
      OrdersDo.give => 'Give to a rider',
      OrdersDo.back => 'Take an order back',
    };
    final first = [for (final o in orders ?? const <Map<String, dynamic>>[]) if (_has(o)) o];
    final second = [for (final o in _other) if (_has(o)) o];
    final chips = switch (widget.does) {
      OrdersDo.refund => [(false, 'Refund due ${orders?.length ?? 0}'), (true, 'Refunded')],
      OrdersDo.give => [(false, 'Ready ${orders?.length ?? 0}'), (true, 'With a rider ${_other.length}')],
      _ => const <(bool, String)>[],
    };
    final searching = _search.text.trim().isNotEmpty;
    Widget nothing(String title, String sub) => TkSection(children: [TkListRow(title: title, sub: sub, icon: searching ? 'b-search' : 'b-box', chevron: false)]);
    return TkPageScreen(
      title: title,
      backLabel: widget.backLabel,
      onRefresh: _load,
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSearchBox(controller: _search, hint: 'Search a name or reference', margin: const EdgeInsets.fromLTRB(16, 4, 16, 0)),
          if (chips.isNotEmpty && orders != null)
            TkChips<bool>(label: 'Show', chips: chips, on: _second, onPick: (v) => setState(() => _second = v), padding: const EdgeInsets.fromLTRB(16, 12, 16, 4)),
        ],
      ),
      children: [
        if (_error case final e?)
          TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Your orders did not load', sub: e, color: look.red, subLines: 3)
        else if (orders == null)
          const TkLoading(rows: 5, label: 'Loading your orders…')
        else
          ...switch (widget.does) {
            OrdersDo.refund when !_second => [
              if (first.isEmpty) nothing(searching ? 'Nothing matches' : 'No refunds due', searching ? 'No order has “${_search.text.trim()}”' : 'A paid order declined or cancelled shows here'),
              if (first.isNotEmpty) TkSection(title: 'Refund due', count: first.length, children: [for (final o in first) _orderRow(o)]),
              if (!searching && second.isNotEmpty) TkSection(title: 'Refunded lately', children: [for (final o in second.take(5)) _orderRow(o, faded: true)]),
            ],
            OrdersDo.refund => [
              if (second.isEmpty) nothing(searching ? 'Nothing matches' : 'Nothing refunded yet', searching ? 'No order has “${_search.text.trim()}”' : 'Refunds show here once made'),
              if (second.isNotEmpty) TkSection(title: 'Refunded', count: second.length, children: [for (final o in second) _orderRow(o, faded: true)]),
            ],
            OrdersDo.move => [
              if (first.isEmpty) nothing(searching ? 'Nothing matches' : 'No open orders', searching ? 'No order has “${_search.text.trim()}”' : 'Orders show here once they come in'),
              if (first.isNotEmpty) TkSection(title: 'Open orders', count: first.length, children: [for (final o in first) _orderRow(o)]),
            ],
            OrdersDo.give when !_second => [
              if (first.isEmpty) nothing(searching ? 'Nothing matches' : 'Nothing ready to go', searching ? 'No order has “${_search.text.trim()}”' : 'Paid and accepted orders show here'),
              if (first.isNotEmpty) TkSection(title: 'Ready to go', count: first.length, children: [for (final o in first) _orderRow(o)]),
            ],
            _ => [
              if (second.isEmpty) nothing(searching ? 'Nothing matches' : 'No order is with a rider', searching ? 'No delivery has “${_search.text.trim()}”' : 'Orders a rider has show here'),
              if (second.isNotEmpty) TkSection(title: 'With a rider', count: second.length, children: [for (final d in second) _deliveryRow(d)]),
            ],
          },
      ],
    );
  }
}

/// Refund an order (as drawn): who, what they ordered, what they paid and
/// how; paid by card, "Refund ₦12,500 to Chidi" through Paystack (POST
/// …/refund); by transfer, sent back from the bank, then "Mark ₦6,500
/// refunded" with how it went back as its note (POST …/refunded). Pops
/// what to say.
class RefundSheet extends StatefulWidget {
  const RefundSheet({super.key, required this.auth, required this.order, this.onOrder});
  final Auth auth;
  final Map<String, dynamic> order;

  /// See the order: its own page.
  final VoidCallback? onOrder;

  @override
  State<RefundSheet> createState() => _RefundSheetState();
}

class _RefundSheetState extends State<RefundSheet> {
  bool _busy = false;
  String _how = 'Bank transfer';

  Map<String, dynamic> get _o => widget.order;

  Future<void> _go() async {
    final card = paidByCard(_o);
    final ref = Uri.encodeComponent(_str(_o['reference']));
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '/v1/storefront/orders/$ref/${card ? 'refund' : 'refunded'}', body: card ? const {} : {'note': _how});
      if (mounted) Navigator.of(context).pop(card ? '${naira(refundKoboOf(_o))} is on its way back to ${_first(customerOf(_o))}' : '${_o['reference']} is marked refunded');
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'It was not refunded. Try again.', error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final o = _o;
    final card = paidByCard(o);
    final name = customerOf(o);
    final kobo = refundKoboOf(o);
    final decided = _str(o['decided_at']);
    final paid = [
      card ? 'By card' : 'By transfer',
      if (o['kind'] == 'booking' && _str(o['service_name']).isNotEmpty) _str(o['service_name']),
      if (decided.isNotEmpty) 'refund due since ${whenLabel(decided)}',
    ].join(' · ');
    return TkFormSheet(
      title: 'Refund an order',
      action: card ? 'Refund ${naira(kobo)} to ${_first(name)}' : 'Mark ${naira(kobo)} refunded',
      onAction: _busy ? null : () => unawaited(_go()),
      children: [
        TkListRow(title: name, sub: '${o['reference']} · ordered ${whenLabel(_str(o['created_at']))}', face: _face(name, size: 48), chevron: false),
        _figure(context, _int(o['deposit_kobo']) > 0 ? 'Paid as deposit' : 'Paid', naira(kobo), [paid]),
        _basket(context, o),
        if (card)
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 0),
            child: Text('Back to their card through Paystack · ${_first(name)} is told', style: tkText(size: 13.5, color: t.muted)),
          )
        else ...[
          TkCallout(leading: TkSquare('b-bank', color: look.blue), title: 'Send it from your bank', sub: 'Then mark it refunded here · ${_first(name)} is told', color: look.blue),
          TkKitField(
            label: 'How did you send it?',
            field: false,
            child: TkChoiceChips<String>(label: 'How did you send it?', chips: const [('Bank transfer', 'Bank transfer'), ('Cash', 'Cash'), ('Other', 'Other')], on: _how, onPick: (v) => setState(() => _how = v)),
          ),
        ],
        if (widget.onOrder != null)
          Center(
            child: TkTextButton(
              label: 'See the order',
              onTap: () {
                Navigator.of(context).pop();
                widget.onOrder!();
              },
            ),
          ),
      ],
    );
  }
}

/// Mark ready or delivered: the order, then which. Pops "ready" or
/// "delivered" (said to Taskiem as the menu's row does).
class MarkOrderSheet extends StatefulWidget {
  const MarkOrderSheet({super.key, required this.order, this.to});
  final Map<String, dynamic> order;
  final String? to;

  @override
  State<MarkOrderSheet> createState() => _MarkOrderSheetState();
}

class _MarkOrderSheetState extends State<MarkOrderSheet> {
  /// For delivery, nobody has it yet: delivered only once it is out.
  bool get _waits => widget.order['fulfilment'] == 'delivery' && isShopOrder(widget.order['kind']) && !const {'dispatched', 'on_the_way', 'arrived'}.contains(widget.order['status']) && widget.order['stage'] != 'on_the_way';
  late String _to = widget.to == 'delivered' && !_waits ? 'delivered' : 'ready';

  @override
  Widget build(BuildContext context) {
    final o = widget.order;
    final name = customerOf(o);
    return TkFormSheet(
      title: 'Mark ready or delivered',
      action: switch (_to) {
        'ready' => 'Mark it ready',
        'self' => 'I’ll deliver it myself',
        _ => 'Mark it delivered',
      },
      onAction: () => Navigator.of(context).pop(_to),
      children: [
        TkListRow(title: name, sub: '${o['reference']} · ordered ${whenLabel(_str(o['created_at']))}', face: _face(name, size: 48), chevron: false),
        _figure(context, 'Total', naira(_int(o['total_kobo'])), [orderWhat(o)].where((x) => x.isNotEmpty).toList()),
        TkKitField(
          label: 'It is',
          field: false,
          child: TkChoiceChips<String>(label: 'It is', chips: [('ready', 'Ready'), _waits ? ('self', 'Going out with me') : ('delivered', widget.order['fulfilment'] == 'pickup' ? 'Collected' : 'Delivered')], on: _to, onPick: (v) => setState(() => _to = v)),
        ),
      ],
    );
  }
}

// Give to a rider: each rider's row (decided with the founder on 10
// December 2026: areas, free or busy, deliveries today, fee and rating; no
// distance; riders off or not covering the order's area last, greyed).
// The web's lib/pageorder.ts says the same.

/// Whether a rider covers an area: all areas when they name none.
bool riderCovers(Map<String, dynamic> r, String zone) {
  final zones = [for (final z in (r['zones'] as List? ?? const [])) '$z'.toLowerCase()];
  return zone.isEmpty || zones.isEmpty || zones.contains(zone.toLowerCase());
}

/// Off now, or not covering the order's area: last, greyed.
bool riderAside(Map<String, dynamic> r, String zone) => _str(_map(r['presence'])['state']) == 'off' || !riderCovers(r, zone);

/// Free, then busy, then those off or not covering the area; otherwise as
/// the server gave them.
List<Map<String, dynamic>> ridersInOrder(List<Map<String, dynamic>> list, String zone) {
  int rank(Map<String, dynamic> r) => riderAside(r, zone) ? 2 : (_str(_map(r['presence'])['state']) == 'busy' ? 1 : 0);
  final at = [for (var i = 0; i < list.length; i++) (r: list[i], i: i)];
  at.sort((a, b) {
    final d = rank(a.r).compareTo(rank(b.r));
    return d != 0 ? d : a.i.compareTo(b.i);
  });
  return [for (final x in at) x.r];
}

/// "Free · 3 deliveries today · covers Yaba, Ikeja".
String riderRowLine(Map<String, dynamic> r) {
  final p = _map(r['presence']);
  final until = _str(p['until']);
  final zones = [for (final z in (r['zones'] as List? ?? const [])) '$z'];
  final today = _int(r['today']);
  return [
    switch (_str(p['state'])) {
      'busy' => until.isEmpty ? 'Busy' : 'Busy till ${lagosTime(until)}',
      'off' => 'Off now',
      _ => 'Free',
    },
    if (r['not_answering'] == true) 'not answering today',
    if (today > 0) today == 1 ? '1 delivery today' : '$today deliveries today',
    if (zones.isEmpty) 'any area' else 'covers ${zones.join(', ')}',
  ].join(' · ');
}

/// The row's end: the rider's fee and rating ("★ 4.8"), each when known.
({String fee, String rating}) riderEnd(Map<String, dynamic> r) {
  final fee = _int(r['fee_kobo']);
  final rating = r['rating'];
  return (fee: fee > 0 ? naira(fee) : '', rating: rating is num && _int(r['ratings']) > 0 ? 'Rated ${rating.toStringAsFixed(1)}' : '');
}

/// Give an order to a rider (as drawn): the order on top, the riders with
/// a round tick (free, busy and till when, off), the next free rider
/// first; "Give to Bayo" offers it to them (POST …/offer). Pops what to say.
class GiveRiderSheet extends StatefulWidget {
  const GiveRiderSheet({super.key, required this.auth, required this.order, this.release});
  final Auth auth;
  final Map<String, dynamic> order;

  /// The rider who said yes to it, let go before it is given to another.
  final String? release;

  @override
  State<GiveRiderSheet> createState() => _GiveRiderSheetState();
}

class _GiveRiderSheetState extends State<GiveRiderSheet> {
  List<Map<String, dynamic>>? _riders;
  String? _error;

  /// The rider chosen; '' the next free rider in turn.
  String _on = '';
  bool _busy = false;
  bool _released = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  void _load() {
    widget.auth.transport.send('GET', '/v1/riders').then(
      (r) {
        if (!mounted) return;
        final all = ridersInOrder(_maps((r as Map)['riders']).where((x) => x['active'] == true && x['retired_at'] == null).toList(), _str(widget.order['zone']));
        setState(() => _riders = all);
      },
      onError: (Object e) {
        if (mounted) setState(() => _error = e is ApiError && e.message.isNotEmpty ? e.message : 'Your riders did not load.');
      },
    );
  }

  Future<void> _give() async {
    setState(() => _busy = true);
    final path = '/v1/storefront/orders/${Uri.encodeComponent(_str(widget.order['reference']))}';
    try {
      if (widget.release != null && !_released) {
        await widget.auth.transport.send('POST', '$path/release');
        _released = true;
      }
      final out = (await widget.auth.transport.send(
                'POST',
                '$path/offer',
                body: {if (_on.isNotEmpty) 'rider_id': _on},
              )
              as Map?)
          ?.cast<String, dynamic>();
      if (mounted) Navigator.of(context).pop(offerOutcome(out ?? const {}));
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'It was not given. Try again.', error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final o = widget.order;
    final riders = _riders;
    final chosen = riders?.where((r) => _str(r['id']) == _on).firstOrNull;
    final fees = {for (final r in riders ?? const <Map<String, dynamic>>[]) _str(r['id']): r['fee_kobo']};
    Widget row(String id, String name, String sub, {bool faded = false, Widget? face, ({String fee, String rating})? end}) => Semantics(
      checked: _on == id,
      child: Opacity(
        opacity: faded ? 0.55 : 1,
        child: TkListRow(
          title: name,
          sub: sub,
          face: face ?? _face(name),
          chevron: false,
          subLines: 2,
          // The rider's fee and rating at the row's end (the kit's figure and
          // the line under it), the tick after them.
          amountKobo: end == null || end.fee.isEmpty ? null : _int(fees[id]),
          amountSub: end == null || end.rating.isEmpty ? null : end.rating,
          trailing: TkRoundTick(_on == id),
          semanticsLabel: '$name, $sub${end == null || end.fee.isEmpty ? '' : ', ${end.fee}'}${end == null || end.rating.isEmpty ? '' : ', ${end.rating.toLowerCase()} of 5'}${_on == id ? ', chosen' : ''}',
          onTap: () => setState(() => _on = id),
        ),
      ),
    );
    return TkFormSheet(
      title: 'Give to a rider',
      action: chosen == null ? 'Give to the next free rider' : 'Give to ${_str(chosen['name'])}',
      onAction: _busy || riders == null || riders.isEmpty ? null : () => unawaited(_give()),
      children: [
        Text(
          [customerOf(o), _str(o['reference']), if (_str(o['zone']).isNotEmpty) 'to ${_str(o['zone'])}', naira(_int(o['total_kobo']))].join(' · '),
          style: tkText(size: 13.5, color: TkTheme.tokens(context).muted),
        ),
        if (_error case final e?) TkCallout(leading: TkSquare('b-alert', color: TkLook.of(context).red), title: 'Your riders did not load', sub: e, color: TkLook.of(context).red),
        if (riders == null && _error == null) const TkLoading(rows: 3, label: 'Loading your riders…'),
        if (widget.release case final who?)
          Text('$who has it now. They are told it goes to someone else.', style: tkText(size: 13.5, color: TkTheme.tokens(context).muted)),
        // No dead end: one is added from here, and the list read again.
        if (riders != null && riders.isEmpty)
          TkSection(
            children: [
              TkListRow(
                title: 'Add a rider',
                sub: 'No riders yet. Add the people who deliver your orders',
                subLines: 2,
                icon: 'b-plus',
                onTap: () async {
                  await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => RidersPage(auth: widget.auth)));
                  if (mounted) _load();
                },
              ),
            ],
          ),
        if (riders != null && riders.isNotEmpty)
          TkSection(
            inset: 60,
            children: [
              row('', 'Next free rider', 'Asked one after another', face: TkSquare('b-bike', color: TkLook.of(context).blue)),
              for (final r in riders)
                row(_str(r['id']), _str(r['name']), riderRowLine(r), faded: riderAside(r, _str(o['zone'])), end: riderEnd(r)),
            ],
          ),
      ],
    );
  }
}

/// What a bookings picker is open for.
enum BookingsDo { cancel, move }

/// Cancel or Move a booking (as drawn): the bookings to come, by day,
/// then Cancel's sheet (who, when, what was paid; "Cancel and tell Halima",
/// or Move it instead) or Move's own sheet of free times.
class BookingsPickPage extends StatelessWidget {
  const BookingsPickPage({super.key, required this.auth, required this.does, this.ref, this.backLabel = 'Back', this.now});
  final Auth auth;
  final BookingsDo does;
  final String? ref;
  final String backLabel;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _BookingsPickPageOpen(this));
}

class _BookingsPickPageOpen extends StatefulWidget {
  const _BookingsPickPageOpen(this.page);
  final BookingsPickPage page;

  @override
  State<_BookingsPickPageOpen> createState() => _BookingsPickPageState();
}

class _BookingsPickPageState extends State<_BookingsPickPageOpen> {
  BookingsPickPage get _page => widget.page;
  final _search = TextEditingController();
  List<Map<String, dynamic>>? _all;
  String? _error;
  bool _asked = false;

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    unawaited(_load());
  }

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final from = lagosDay((_page.now ?? DateTime.now)().toUtc().toIso8601String());
    try {
      final r = await _page.auth.transport.send('GET', '/v1/storefront/bookings', query: {'from': from, 'to': addDays(from, 62)});
      final list = [for (final b in _maps((r as Map)['bookings'])) if (canChange(b)) b];
      if (!mounted) return;
      setState(() => (_all = list, _error = null));
      final ref = _page.ref?.trim().toUpperCase() ?? '';
      if (!_asked && ref.isNotEmpty) {
        _asked = true;
        final b = list.where((x) => _str(x['reference']).toUpperCase() == ref).firstOrNull;
        if (b == null) {
          _search.text = _page.ref!.trim();
        } else {
          WidgetsBinding.instance.addPostFrameCallback((_) {
            if (mounted) unawaited(_pick(b));
          });
        }
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = e is ApiError && e.message.isNotEmpty ? e.message : 'You’re offline. Your bookings show when you’re back online.');
    }
  }

  Future<void> _pick(Map<String, dynamic> b) async {
    String? said;
    if (_page.does == BookingsDo.move) {
      said = await moveBooking(context, _page.auth, b);
    } else {
      final r = await showTkOpenSheet<String>(context, (_) => CancelBookingSheet(auth: _page.auth, booking: b));
      if (r == 'move' && mounted) {
        said = await moveBooking(context, _page.auth, b);
      } else {
        said = r;
      }
    }
    if (said != null && mounted) {
      showTkToast(context, said);
      unawaited(_load());
    }
  }

  bool _has(Map<String, dynamic> b) {
    final q = _search.text.trim().toLowerCase();
    if (q.isEmpty) return true;
    final c = _map(b['customer']);
    return [_str(b['reference']), _str(c['name']), _str(c['phone']), _str(b['service_name'])].any((s) => s.toLowerCase().contains(q));
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final all = _all;
    final found = [for (final b in all ?? const <Map<String, dynamic>>[]) if (_has(b)) b];
    final today = lagosDay((_page.now ?? DateTime.now)().toUtc().toIso8601String());
    return TkPageScreen(
      title: _page.does == BookingsDo.cancel ? 'Cancel a booking' : 'Move a booking',
      backLabel: _page.backLabel,
      onRefresh: _load,
      under: TkSearchBox(controller: _search, hint: 'Which booking?', label: 'Search a name or reference', margin: const EdgeInsets.fromLTRB(20, 4, 20, 4)),
      children: [
        if (_error case final e?)
          TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Your bookings did not load', sub: e, color: look.red, subLines: 3)
        else if (all == null)
          const TkLoading(rows: 5, label: 'Loading your bookings…')
        else if (found.isEmpty)
          TkSection(
            children: [
              TkListRow(
                title: _search.text.trim().isEmpty ? 'No bookings to come' : 'Nothing matches',
                sub: _search.text.trim().isEmpty ? 'Bookings show here once made' : 'No booking has “${_search.text.trim()}”',
                icon: 'b-calendar',
                chevron: false,
              ),
            ],
          )
        else
          for (final g in groupByDay(found))
            TkSection(
              title: g.day == today ? 'Today, ${g.label}' : g.label,
              count: g.bookings.length,
              children: [
                Column(
                  children: [
                    for (final b in g.bookings)
                      BookingRow(
                        booking: b,
                        money: _worth(b),
                        onTap: () => unawaited(_pick(b)),
                        end: ExcludeSemantics(child: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted)),
                      ),
                  ],
                ),
              ],
            ),
      ],
    );
  }
}

/// What a booking is worth, beside its state: "paid ₦15,000", "pays ₦15,000
/// there"; the amount alone when its state says Paid.
String _worth(Map<String, dynamic> b) {
  final kobo = _int(b['total_kobo']);
  final paid = _str(b['paid_at']).isNotEmpty;
  if (kobo <= 0) return _str(b['status']) == 'paid' ? '' : (paid ? 'paid' : 'pays there');
  if (_str(b['status']) == 'paid') return naira(kobo);
  return paid ? 'paid ${naira(kobo)}' : 'pays ${naira(kobo)} there';
}

String _span(Map<String, dynamic> b) {
  final s = _str(b['starts_at']);
  if (s.isEmpty) return '';
  final e = _str(b['ends_at']);
  return e.isEmpty ? lagosTime(s) : '${lagosTime(s)} to ${lagosTime(e)}';
}

/// Cancel a booking (as drawn): who, when, what was paid; the customer is
/// texted. Paid, it is then due back (Refund an order). Pops what to say,
/// or "move" for Move it instead.
class CancelBookingSheet extends StatefulWidget {
  const CancelBookingSheet({super.key, required this.auth, required this.booking});
  final Auth auth;
  final Map<String, dynamic> booking;

  @override
  State<CancelBookingSheet> createState() => _CancelBookingSheetState();
}

/// Why a booking is cancelled: the chip, and the words the customer reads
/// after "Reason:" (POST …/cancel reason).
const cancelWhys = [('We are closed that day', 'We are closed'), ('The stylist is away', 'Stylist away'), ('You asked us to cancel', 'They asked')];

class _CancelBookingSheetState extends State<CancelBookingSheet> {
  bool _busy = false;
  String _why = '';
  final _own = TextEditingController();

  @override
  void initState() {
    super.initState();
    _own.addListener(() {
      if (!mounted) return;
      setState(() {
        if (_own.text.trim().isNotEmpty) _why = '';
      });
    });
  }

  @override
  void dispose() {
    _own.dispose();
    super.dispose();
  }

  String get _reason => _own.text.trim().isNotEmpty ? _own.text.trim() : _why;

  Future<void> _cancel() async {
    setState(() => _busy = true);
    try {
      final said = await cancelBooking(widget.auth, widget.booking, reason: _reason);
      if (mounted) Navigator.of(context).pop(said);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, e is ApiError && e.message.isNotEmpty ? e.message : 'It was not cancelled. Try again.', error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final b = widget.booking;
    final name = customerOf(b);
    final starts = _str(b['starts_at']);
    final paid = _str(b['paid_at']).isNotEmpty;
    final kobo = refundKoboOf(b);
    return TkFormSheet(
      title: 'Cancel a booking',
      fit: true,
      action: 'Cancel and tell ${_first(name)}',
      danger: true,
      onAction: _busy ? null : () => unawaited(_cancel()),
      second: 'Move it instead',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop('move'),
      children: [
        TkThingHead(
          art: _face(name, size: 56),
          title: name,
          lines: [
            [_str(b['service_name']), _str(b['reference'])].where((x) => x.isNotEmpty).join(' · '),
          ],
        ),
        TkLines([
          (starts.isEmpty ? 'When' : dayLabel(lagosDay(starts)), starts.isEmpty ? 'No time' : _span(b)),
          if (kobo > 0) (paid ? 'Paid' : 'Pays there', naira(kobo)),
          if (_str(b['created_at']).isNotEmpty) ('Booked', whenLabel(_str(b['created_at']))),
        ]),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Why',
              field: false,
              child: Padding(
                padding: const EdgeInsets.only(top: 6),
                child: TkChoiceChips<String>(
                  label: 'Why',
                  chips: cancelWhys,
                  on: _why,
                  onPick: (v) => setState(() {
                    _why = _why == v ? '' : v;
                    if (_why.isNotEmpty) _own.clear();
                  }),
                ),
              ),
            ),
            TkKitField(label: 'Or write why', child: TkTextBox(controller: _own, max: 200, hint: 'We had a power cut')),
          ],
        ),
        TkSheetWords(
          paid
              ? 'The time is freed and ${_first(name)} is texted${_reason.isEmpty ? '' : ' the reason'}. Then refund the ${naira(kobo)} from Refund an order.'
              : 'The time is freed and ${_first(name)} is texted${_reason.isEmpty ? '' : ' the reason'}.',
        ),
      ],
    );
  }
}
