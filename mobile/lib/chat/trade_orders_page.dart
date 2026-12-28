// Orders between linked businesses, the seller's side (web
// TradeOrders.tsx, lib/tradeorders.ts; business-links.md §7): every order
// linked businesses sent us, those needing us first; one order with its
// total, what it needs from us, its lines, which of our items each is, and
// the steps its status allows; how this business's orders are handled.

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../kit/polling.dart';
import '../app/auth.dart';
import '../app/openers.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show TkStepper, TkSwitch, errorWords, nairaKobo, nairaText;
import '../kit/list.dart' show TkEmpty, TkSearchBox;
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkMark, TkOpen, TkOpenLine, tkMarkGround, tkOpenAmount;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSending, TkSheetWords, TkWrong, showTkOpenSheet, tkOnLine;
import '../kit/open_settings.dart' show TkNotLoaded, TkPickRow, showTkPick;
import '../kit/open_stock.dart' show TkTwoFields;
import 'groups.dart' show askSure, choiceMatches;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkGhostButton, TkKitField, TkPickBox, TkSheet;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show lagosTime, whenLabel;
import 'deliveries_tab.dart' show DeliveryPage;
import 'doc_thread.dart' show DocThread;
import 'invoices_page.dart' show openInvoice;
import 'statement_page.dart' show openStatement;
import 'storefront_orders_page.dart' show openStorefrontOrder, openStorefrontOrders;
import 'tags.dart' show quantity;
import 'words.dart' show CardTone, naira;
import '../kit/icon.dart';
import '../kit/look.dart';
import '../kit/mobile.dart' show TkCountUp, TkFormGroup, TkFormSheet, TkListRow, TkPanel, TkRoute, TkSection, TkSkeleton, tkAmountFits, tkInitials, tkWordsWide;
import '../theme/look.dart';
import 'order_decide.dart' show askTradeOrder;
import 'order_take.dart' show OrderTakeRow, orderTakeShows;
import 'order_pay.dart' show OrderPayRows;
import 'order_pay_words.dart' show byWords, cancelAndRefund, payOf, refundLine, waitsOf, waitsWords;
import 'order_places.dart' show OrderPlaceRow;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

String tradePath(String id) => '/v1/trade-orders/${Uri.encodeComponent(id)}';

/// tradeorders.ts tradeStatus: an order's status in a word or two, with its
/// tone, as either side says it.
({String label, CardTone tone}) tradeStatus(String s) => switch (s) {
  'proposed' => (label: 'Waiting for them', tone: CardTone.plain),
  'received' => (label: 'New', tone: CardTone.warn),
  'changed' => (label: 'Change asked', tone: CardTone.plain),
  'accepted' => (label: 'Accepted', tone: CardTone.plain),
  'awaiting_payment' => (label: 'Waiting for payment', tone: CardTone.warn),
  'ready' => (label: 'Ready', tone: CardTone.plain),
  'dispatched' => (label: 'On its way', tone: CardTone.plain),
  'arrived' => (label: 'At the door', tone: CardTone.plain),
  'delivered' => (label: 'Delivered', tone: CardTone.lime),
  'declined' => (label: 'Declined', tone: CardTone.plain),
  _ => (label: 'Cancelled', tone: CardTone.plain),
};

typedef SellerSteps = ({bool accept, bool change, bool decline, bool ready, bool dispatched, bool delivered, bool cancel, bool keep, bool agree});

/// tradeorders.ts sellerSteps: the steps the seller may take on an order
/// in its status.
SellerSteps sellerSteps(Map<String, dynamic> o) {
  final s = _str(o['status']);
  final live = const {'accepted', 'ready', 'dispatched', 'arrived'}.contains(s);
  final asked = _str(o['cancel_asked_at']).isNotEmpty;
  return (
    accept: s == 'received',
    change: s == 'received' || s == 'changed',
    decline: s == 'received' || s == 'changed',
    ready: s == 'accepted',
    dispatched: s == 'accepted' || s == 'ready',
    delivered: live,
    // One waiting to be paid can still be called off.
    cancel: live || s == 'proposed' || s == 'awaiting_payment',
    keep: live && asked,
    agree: s == 'delivered' && _str(o['short_at']).isNotEmpty && _str(o['short_agreed_at']).isEmpty,
  );
}


/// tradeorders.ts sellerAsk: what still needs the seller, in words; empty
/// when nothing does.
String sellerAsk(Map<String, dynamic> o, [DateTime? at]) {
  final s = _str(o['status']);
  final buyer = _str(o['buyer_name']);
  final now = at ?? DateTime.now();
  final pay = payOf(o);
  // Their count first, where money for what did not come went already.
  final count = s == 'delivered' && _str(o['short_at']).isNotEmpty && _str(o['short_agreed_at']).isEmpty;
  if (pay?.refund case final r? when !count) return '${refundLine(r, seller: true, other: buyer, now: now)}.';
  if (pay?.unpaid == true) return '$buyer did not pay in time, so it cancelled itself. Nobody owes anything.';
  if (s == 'awaiting_payment') return 'Prepare it once $buyer pays.${pay?.by == null ? '' : ' They have until ${byWords(pay!.by!, now)}, or it cancels itself.'}';
  if (s == 'received') return _whyItWaits(o) ?? 'Accept it, change it, or decline it.';
  if (_asksToCancel(o)) {
    return pay?.paidAt != null ? '$buyer asks to cancel it, and has paid. Cancel it and the money goes back to them, or keep it.' : '$buyer asks to cancel it. Cancel it, or keep it.';
  }
  if (count) return '$buyer says not all of it came. Agree their count, or talk to them.';
  if (s == 'changed') return 'Waiting for $buyer to accept your change.';
  if (s == 'proposed') return 'You drafted it for $buyer: waiting for them to confirm it.';
  return '';
}

/// Why a new one still waits, where we accept orders by themselves; null
/// where we accept none so, and past their limit (its own note says it).
String? _whyItWaits(Map<String, dynamic> o) {
  final w = _str(o['status']) == 'received' && _str(o['over_limit_at']).isEmpty ? waitsOf(o) : null;
  return w == null ? null : 'It waits for you: ${waitsWords(w, named: true)}.';
}

/// purchases.ts sizeParents: each size's product.
Map<String, String> sizeParents(List<Map<String, dynamic>> items) => {
  for (final i in items)
    if (_str(i['variant_of']).isNotEmpty) _str(i['id']): _str(i['variant_of']),
};

/// purchases.ts linesWords: "46 cartons Indomie, 17 bags Rice"; a product's
/// sizes together: "36 pairs Air Max 90 in 7 sizes and colours".
String linesWords(List<Map<String, dynamic>> lines, [Map<String, String> parents = const {}]) {
  final groups = <String, ({String name, String full, String? unit, num qty, int n, bool sized})>{};
  for (final l in lines) {
    final item = _str(l['item']);
    final product = parents[_str(l['item_id'])];
    final cut = item.indexOf(' – ');
    final sized = product != null;
    final key = sized ? '\u0000$product' : '\u0001$item';
    final g = groups[key];
    groups[key] = (
      name: g?.name ?? (sized && cut > 0 ? item.substring(0, cut) : item),
      full: g?.full ?? item,
      unit: g?.unit ?? l['unit'] as String?,
      qty: (g?.qty ?? 0) + ((l['quantity'] as num?) ?? 0),
      n: (g?.n ?? 0) + 1,
      sized: sized,
    );
  }
  return [
    for (final g in groups.values) !g.sized || g.n == 1 ? '${quantity(g.qty, g.unit)} ${g.full}' : '${quantity(g.qty, g.unit)} ${g.name} in ${g.n} sizes and colours',
  ].join(', ');
}

/// statements.ts daysValue: days to pay as typed; null when empty, -1 when
/// it is not 0 to 365.
int? daysValue(String text) {
  final t = text.trim();
  if (t.isEmpty) return null;
  final n = RegExp(r'^\d+$').hasMatch(t) ? int.parse(t) : -1;
  return n > 365 ? -1 : n;
}

bool _asksToCancel(Map<String, dynamic> o) => _str(o['cancel_asked_at']).isNotEmpty && const {'accepted', 'ready', 'dispatched', 'arrived'}.contains(_str(o['status']));

/// Whether it waits on the business: new, asked to be cancelled, or not all
/// of it came by the buyer's count.
bool tradeNeedsYou(Map<String, dynamic> o) => _str(o['status']) == 'received' || _asksToCancel(o) || sellerSteps(o).agree;

/// Its status in a word; one paid right after we accept says Paid.
String _tradeWord(Map<String, dynamic> o) => _str(o['status']) == 'accepted' && payOf(o)?.paidAt != null ? 'Paid' : tradeStatus(_str(o['status'])).label;

/// Where it stands, as the list and the order's own top say it.
({String words, CardTone tone}) tradeStands(Map<String, dynamic> o) => _asksToCancel(o)
    ? (words: 'Asks to cancel', tone: CardTone.danger)
    : sellerSteps(o).agree
    ? (words: 'Not all came', tone: CardTone.warn)
    : (words: _tradeWord(o), tone: const {'received', 'awaiting_payment'}.contains(_str(o['status'])) ? CardTone.warn : CardTone.plain);

int _linesKobo(List<Map<String, dynamic>> lines) => lines.fold<int>(0, (a, l) => a + _int(l['quantity']) * _int(l['price_kobo']));

/// A change of ours they have not answered; none otherwise.
List<Map<String, dynamic>> _waitingChange(Map<String, dynamic> o) => _str(o['status']) == 'changed' ? _maps(o['change']) : const [];

/// What it comes to: with a change of ours waiting, the change's total.
int tradeKobo(Map<String, dynamic> o) {
  final change = _waitingChange(o);
  return change.isNotEmpty ? _linesKobo(change) + _int(o['delivery_kobo']) : _int(o['total_kobo']);
}

/// What that total is for: with a change of ours waiting, what the change
/// leaves on it.
List<Map<String, dynamic>> tradeLines(Map<String, dynamic> o) {
  final left = [for (final l in _waitingChange(o)) if (_int(l['quantity']) > 0) l];
  return left.isNotEmpty ? left : _maps(o['lines']);
}

int? _whole(String v) => RegExp(r'^\d+$').hasMatch(v.trim()) ? int.parse(v.trim()) : null;

/// The business's own items, when it keeps its stock on Taskiem; none
/// otherwise.
Future<List<Map<String, dynamic>>> _ownItems(Auth auth) async {
  try {
    final v = (await auth.transport.send('GET', '/v1/stock') as Map).cast<String, dynamic>();
    return v['keeps_stock'] == true ? _maps(v['items']) : const [];
  } on Object {
    return const [];
  }
}

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// What an order leads to that the app has elsewhere: the storefront's
/// order (its delivery and riders), its invoice, the buyer's statement.
/// Null: the app's own screen.
class TradeLinks {
  const TradeLinks({this.storefrontOrder, this.invoice, this.statement});
  final void Function(BuildContext context, String reference)? storefrontOrder;
  final void Function(BuildContext context, String id)? invoice;
  final void Function(BuildContext context, String link)? statement;
}

/// TradeOrdersPage: every order linked businesses sent us, those needing
/// us first. The open look (docs/spec/mobile-app-look.md, "The open look").
class TradeOrdersPage extends StatefulWidget {
  const TradeOrdersPage({super.key, required this.auth, this.links = const TradeLinks()});
  final Auth auth;
  final TradeLinks links;

  @override
  State<TradeOrdersPage> createState() => _TradeOrdersPageState();
}

class _TradeOrdersPageState extends State<TradeOrdersPage> with Polling {
  List<Map<String, dynamic>>? _orders;
  Map<String, String> _parents = const {};
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 60), _load);
    _ownItems(widget.auth).then((x) {
      if (mounted) setState(() => _parents = sizeParents(x));
    });
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/trade-orders') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_orders = _maps(r['orders']), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _draft() async {
    final sent = await showTkOpenSheet<bool>(context, (_) => _DraftSheet(auth: widget.auth));
    if (sent == true && mounted) {
      showTkToast(context, 'Sent for them to confirm');
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _row(BuildContext context, Map<String, dynamic> o) {
    final stands = tradeStands(o);
    return TkListRow(
      title: _str(o['buyer_name']),
      titleLines: 2,
      sub: linesWords(tradeLines(o), _parents),
      subLines: 2,
      under: Text(_str(o['reference']), style: tkText(size: 14, lineHeight: 1.35, color: TkTheme.tokens(context).muted)),
      underGap: 0,
      amountKobo: tradeKobo(o),
      status: stands.words,
      statusTone: stands.tone,
      waiting: tradeNeedsYou(o),
      onTap: () async {
        await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TradeOrderPage(auth: widget.auth, id: _str(o['id']), links: widget.links)));
        await _load();
      },
    );
  }

  Widget _page(BuildContext context) {
    final orders = _orders;
    final needs = [for (final o in orders ?? const <Map<String, dynamic>>[]) if (tradeNeedsYou(o)) o];
    final others = [for (final o in orders ?? const <Map<String, dynamic>>[]) if (!tradeNeedsYou(o)) o];
    return TkPageScreen(
      title: 'Orders from linked businesses',
      backLabel: 'Back',
      description: 'Purchase orders businesses you are linked with on Taskiem sent you. What you do here reaches their order at once.',
      onRefresh: _load,
      foot: widget.auth.can('storefront.manage') ? TkCta(label: 'Draft an order for them', icon: 'b-plus', onTap: _draft) : null,
      children: [
        if (orders == null && _error != null) TkNotLoaded('Couldn’t load the orders', why: _error!, onTry: _load) else if (_error != null) TkWrong(_error!),
        if (orders == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the orders…'),
        if (orders != null && orders.isEmpty)
          TkEmpty(
            mark: 'b-receipt',
            ring: true,
            title: 'No orders yet',
            line: 'When a business that buys from you orders on Taskiem, it arrives here.',
            action: Openers.linkedBusinesses == null ? null : TkInWords(label: 'Linked businesses', size: 16, room: const EdgeInsets.all(12), onTap: () => Openers.linkedBusinesses!(context)),
          ),
        if (needs.isNotEmpty) TkSection(title: 'Need you', count: needs.length, children: [for (final o in needs) _row(context, o)]),
        if (others.isNotEmpty) TkSection(title: needs.isEmpty ? 'Orders' : 'Others', count: others.length, children: [for (final o in others) _row(context, o)]),
        // Back to Orders, where every order is.
        _Under(
          children: [
            TkListRow(
              title: 'All your orders',
              sub: 'From customers and from linked businesses',
              subLines: 2,
              icon: 'b-box',
              trailing: const TkGoes(),
              onTap: () => openStorefrontOrders(context, widget.auth),
            ),
          ],
        ),
      ],
    );
  }
}

/// Rows at a page's end, under a line of their own.
class _Under extends StatelessWidget {
  const _Under({this.over = const [], required this.children});

  /// Before them, each a part of its own that may show nothing (no line of
  /// theirs then).
  final List<Widget> over;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [const SizedBox(height: 8), const TkOpenLine(), ...over, if (children.isNotEmpty) TkPanel(inset: 56, children: children)],
  );
}

/// Opens one order from a linked business on its own screen.
void openTradeOrder(BuildContext context, Auth auth, String id, {TradeLinks links = const TradeLinks()}) =>
    _push(context, TradeOrderPage(auth: auth, id: id, links: links));

/// TradeOrderPage: one order from a linked business: who and how much, where
/// it stands, what it needs from us and the steps its status allows, then
/// its lines, each with which of our items it is.
class TradeOrderPage extends StatefulWidget {
  const TradeOrderPage({super.key, required this.auth, required this.id, this.links = const TradeLinks(), this.follow = true, this.placeId = ''});
  final Auth auth;
  final String id;

  /// The place its order is at, as the Orders tab's row said ('' when
  /// opened from elsewhere).
  final String placeId;
  final TradeLinks links;

  /// The thread about it is read again while seen (off in a test).
  final bool follow;

  @override
  State<TradeOrderPage> createState() => _TradeOrderPageState();
}

/// A step in words under the main button; red when it ends the order.
typedef _Act = ({String label, bool danger, VoidCallback? onTap});

class _TradeOrderPageState extends State<TradeOrderPage> {
  Map<String, dynamic>? _o;
  String? _error;
  List<Map<String, dynamic>> _own = const [];
  bool _busy = false;
  String? _stepError;
  String? _itemError;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _refresh();
  }

  /// The order, and what of ours each line could be (its stock moves when an
  /// order is accepted).
  Future<void> _refresh() => Future.wait([_load(), _loadOwn()]);

  Future<void> _loadOwn() async {
    final x = await _ownItems(_auth);
    if (mounted) setState(() => _own = x);
  }

  Future<void> _load() async {
    try {
      final r = (await _auth.transport.send('GET', tradePath(widget.id)) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_o = (r['order'] as Map).cast<String, dynamic>(), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// A step with no form: sent, told, read again.
  Future<void> _step(String step, String done) async {
    setState(() => (_busy = true, _stepError = null, _itemError = null));
    try {
      await _auth.transport.send('POST', '${tradePath(widget.id)}/$step', body: const {});
      if (mounted) showTkToast(context, done);
      await _refresh();
    } on Object catch (e) {
      if (mounted) setState(() => _stepError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Accept, asked first.
  Future<void> _accept(Map<String, dynamic> o) async {
    if (await askTradeOrder(context, o) && mounted) await _step('accept', '${_str(o['reference'])} accepted');
  }

  Future<void> _cancel(Map<String, dynamic> o) async {
    final ref = _str(o['reference']);
    final buyer = _str(o['buyer_name']);
    final ask = payOf(o)?.paidAt != null ? cancelAndRefund(ref, buyer, _int(o['total_kobo'])) : (title: 'Cancel $ref for $buyer?', body: null, ok: 'Cancel the order');
    if (await askSure(context, title: ask.title, body: ask.body, ok: ask.ok, cancel: 'Keep it', danger: true, face: buyer, icon: 'b-bag') && mounted) {
      await _step('cancel', '$ref cancelled');
    }
  }

  /// A step with its form, in a sheet; read again once it is sent.
  Future<void> _form(Widget sheet, String done) async {
    final sent = await showTkOpenSheet<bool>(context, (_) => sheet);
    if (sent == true && mounted) {
      // What was refused before it is answered by it.
      setState(() => (_stepError = null, _itemError = null));
      showTkToast(context, done);
      await _load();
    }
  }

  /// Which of ours line [i] is, kept for their next orders.
  Future<void> _setItem(int i, String id) async {
    setState(() => (_busy = true, _stepError = null, _itemError = null));
    try {
      await _auth.transport.send('PUT', '${tradePath(_str(_o?['id']))}/lines/$i/item', body: {'item_id': id});
      if (mounted) showTkToast(context, 'Remembered for their next orders');
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _itemError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _chooseItem(int i, Map<String, dynamic> line) async {
    final pick = await _pickOwn(
      context,
      title: 'Which of yours is it?',
      crumb: 'Their ${_str(line['item'])}',
      own: _own,
      value: _str(line['item_id']),
      foot: 'Your price applies, accepting takes it off your stock, and Taskiem remembers it for ${_str(_o?['buyer_name'])}’s next orders.',
    );
    if (pick != null && pick.isNotEmpty && mounted) await _setItem(i, pick);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final o = _o;
    // One a business sends us to deliver has its rider's page, with its own
    // steps, as the web's.
    if (o != null && o['delivery'] is Map) return DeliveryPage(auth: _auth, id: _str(o['id']), order: o);
    return TkPageScreen(
      title: o == null ? 'Order' : 'Order ${_str(o['reference'])}',
      description: o == null
          ? null
          : 'Your items: which of your items each line is. Your price applies, accepting takes it off your stock, and Taskiem remembers it for ${_str(o['buyer_name'])}’s next orders.',
      backLabel: 'Back to Orders from linked businesses',
      onRefresh: _refresh,
      children: [
        if (o == null && _error != null) TkNotLoaded('Couldn’t load the order', why: _error!, onTry: _load) else if (_error != null) TkWrong(_error!),
        if (o == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the order…'),
        if (o != null) ..._order(context, o),
      ],
    );
  }

  List<Widget> _order(BuildContext context, Map<String, dynamic> o) {
    final buyer = _str(o['buyer_name']);
    final status = _str(o['status']);
    final note = _str(o['note']);
    final change = _maps(o['change']);
    final live = const {'accepted', 'awaiting_payment', 'ready', 'dispatched', 'delivered'}.contains(status);
    final delivery = _str(o['fulfilment']) == 'delivery';
    final invoiceId = _str(o['invoice_id']);
    final links = widget.links;
    // I'm on it, by the order behind it (one row of the business's orders).
    final ref = _str(o['order_reference']).isNotEmpty ? _str(o['order_reference']) : _str(o['reference']);
    final handles = orderTakeShows(o) && ref.isNotEmpty && _auth.can('storefront.manage|order.handle');
    return [
      _head(context, o),
      if (note.isNotEmpty) _Note(note),
      _stands(context, o),
      // Paid, and money going back, with what is left for us to do.
      if (OrderPayRows.has(o, seller: true)) OrderPayRows(auth: _auth, order: o, seller: true, onDone: _load),
      if (change.isNotEmpty) _Lines(title: 'Your change', order: {'lines': change}, own: const []),
      _Lines(
        title: 'What they ordered',
        order: o,
        own: _own,
        error: _itemError,
        // Which of ours each is, while it is new.
        choose: _auth.can('storefront.manage') && status == 'received' && _own.isNotEmpty,
        onYes: _busy ? null : (i, l) => unawaited(_setItem(i, _str(l['item_id']))),
        onChoose: _busy ? null : (i, l) => unawaited(_chooseItem(i, l)),
      ),
      if (handles || invoiceId.isNotEmpty || live)
        _Under(
          over: [
            if (handles) OrderTakeRow(auth: _auth, reference: ref, order: o),
            // Handed to another place (phase 7), while it is open.
            if (handles) OrderPlaceRow(auth: _auth, reference: ref, placeId: _str(o['place_id']).isNotEmpty ? _str(o['place_id']) : widget.placeId),
          ],
          children: [
            if (invoiceId.isNotEmpty)
              TkListRow(
                title: 'Its invoice',
                sub: '$buyer’s bill on Taskiem',
                icon: 'b-receipt',
                trailing: const TkGoes(),
                onTap: () => (links.invoice ?? (c, id) => openInvoice(c, _auth, id))(context, invoiceId),
              ),
            if (live)
              TkListRow(
                title: delivery ? 'Its delivery and riders' : 'See it on the Orders page',
                titleLines: 2,
                sub: delivery ? 'A rider takes it to where $buyer said' : '',
                icon: delivery ? 'b-truck' : 'b-box',
                trailing: const TkGoes(),
                onTap: () => (links.storefrontOrder ?? (c, r) => openStorefrontOrder(c, _auth, r))(context, _str(o['order_reference'])),
              ),
          ],
        ),
      // Its messages and their terms as rows, each its own page (the
      // review, 22 December 2026), never the thread and a form under it.
      TkSection(
        title: 'With $buyer',
        inset: 56,
        children: [
          if (_auth.can('link.manage'))
            _TermsRow(
              auth: _auth,
              order: o,
              open: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => _TradeSettings(auth: _auth, order: o, onDone: _load, onStatement: links.statement))),
            ),
          TkListRow(
            title: 'Messages about it',
            sub: 'About ${_str(o['reference'])}, with $buyer',
            subLines: 2,
            icon: 'b-chat',
            trailing: const TkGoes(),
            onTap: () => _push(
              context,
              TkOpen(
                child: TkPageScreen(
                  title: 'Messages about ${_str(o['reference'])}',
                  backLabel: 'Back to ${_str(o['reference'])}',
                  children: [DocThread(key: ValueKey('thread ${o['reference']}'), auth: _auth, doc: 'order', reference: _str(o['reference']), follow: widget.follow)],
                ),
              ),
            ),
          ),
        ],
      ),
    ];
  }

  /// Who it is from, with Message, and what it comes to and where it stands
  /// at the end; a long total under them, whole.
  Widget _head(BuildContext context, Map<String, dynamic> o) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final buyer = _str(o['buyer_name']);
    final status = _str(o['status']);
    final stands = tradeStands(o);
    final words = switch (status) {
      'received' => 'To answer',
      'changed' => 'Changed',
      _ => stands.words,
    };
    final ink = switch (stands.tone) {
      CardTone.warn => look.orangeInk,
      CardTone.danger => look.redInk,
      _ => switch (status) {
        'accepted' || 'ready' || 'delivered' => look.accent,
        'dispatched' || 'arrived' || 'changed' => look.blueInk,
        _ => t.muted,
      },
    };
    final kobo = tradeKobo(o);
    final sum = tkOpenAmount(size: 27, weight: 700, color: t.text);
    final state = tkText(size: 14, weight: 600, lineHeight: 1.35, color: ink);
    // The face and its gap (75) and the page's sides (40, 8) taken off.
    final beside = MediaQuery.sizeOf(context).width - 48 - 75;
    var size = 22.0;
    while (size > 12 && tkWordsWide(context, buyer, tkOpenType(buyer, size: size), word: true) > beside) {
      size -= 1;
    }
    final talks = Openers.conversation != null && _str(o['link']).isNotEmpty;
    // Its longest word, or Message with its icon, whole.
    final longest = math.max(tkWordsWide(context, buyer, tkOpenType(buyer, size: size), word: true), talks ? tkWordsWide(context, 'Message', tkText(size: 15, weight: 600)) + 44 : 0.0);
    final end = math.max(tkWordsWide(context, naira(kobo), sum), tkWordsWide(context, words, state));
    final under = MediaQuery.textScalerOf(context).scale(10) > 15 || !tkAmountFits(context, naira(kobo), sum, share: 0.42) || longest > beside - 12 - end;
    Widget money(bool atEnd) => MergeSemantics(
      child: Column(
        crossAxisAlignment: atEnd ? CrossAxisAlignment.end : CrossAxisAlignment.start,
        children: [
          FittedBox(fit: BoxFit.scaleDown, child: TkCountUp(kobo, style: sum)),
          Text(words, style: state),
        ],
      ),
    );
    final who = Row(
      children: [
        ExcludeSemantics(child: TkFace(tkInitials(buyer), size: 60, name: buyer)),
        const SizedBox(width: 15),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Semantics(header: true, child: Text(buyer, style: tkOpenType(buyer, size: size, lineHeight: 1.15, color: t.text))),
              // Their conversation, where the app has it.
              if (talks)
                TkInWords(
                  label: 'Message',
                  semantics: 'Message $buyer',
                  icon: 'b-chat',
                  worded: true,
                  flush: true,
                  size: 15,
                  iconSize: 18,
                  room: const EdgeInsets.fromLTRB(0, 6, 12, 10),
                  onTap: () {
                    if (!Openers.conversation!(context, _str(o['link']))) showTkToast(context, 'Their conversation could not be found.', error: true);
                  },
                ),
            ],
          ),
        ),
      ],
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
      child: under
          ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [who, const SizedBox(height: 12), money(false)])
          : Row(children: [Expanded(child: who), const SizedBox(width: 12), money(true)]),
    );
  }

  /// How far it has gone, what it needs from us, and the steps its status
  /// allows: the one it waits on filled, every other in words under it.
  Widget _stands(BuildContext context, Map<String, dynamic> o) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final status = _str(o['status']);
    final ask = sellerAsk(o);
    final asked = _asksToCancel(o);
    final can = sellerSteps(o);
    // Paid right after we accept: Paid is a step of its own.
    final pay = payOf(o);
    final order = ['received', 'accepted', if (pay != null) 'paid', 'ready', 'dispatched', 'delivered'];
    final at = order.indexOf(switch (status) {
      'arrived' => 'dispatched',
      'awaiting_payment' => 'accepted',
      'accepted' when pay?.paidAt != null => 'paid',
      _ => status,
    });
    final created = _str(o['created_at']);
    final lines = _maps(o['lines']);
    final title = status == 'changed' ? 'You changed it' : _tradeWord(o);
    final head = Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 22, lineHeight: 1.25, color: t.text)));
    final when = Text(created.isEmpty ? '' : whenLabel(created), style: tkText(size: 14, lineHeight: 1.35, color: t.muted));
    final busy = _busy;
    final ref = _str(o['reference']);
    (String, VoidCallback)? main;
    final acts = <_Act>[];
    final after = <_Act>[];
    if (_auth.can('storefront.manage')) {
      void add(bool may, String label, VoidCallback onTap, {bool first = false}) {
        if (!may) return;
        if (first && main == null) {
          main = (label, onTap);
        } else {
          (asked ? after : acts).add((label: label, danger: false, onTap: busy ? null : onTap));
        }
      }

      add(can.accept, 'Accept', () => unawaited(_accept(o)), first: true);
      add(can.agree, 'Agree their count', () => _step('agree', 'Agreed, and they are told'), first: true);
      add(can.keep, 'Keep the order', () => _step('keep', 'Kept, and they are told'), first: true);
      add(can.ready, 'It is ready', () => _step('ready', 'They are told it is ready'), first: true);
      add(can.dispatched, 'Sent on its way', () => _step('dispatched', 'They are told it is on its way'), first: true);
      add(can.delivered, 'Delivered', () => _form(_DeliveredSheet(auth: _auth, order: o, lines: lines), 'Delivered, and they are told'), first: true);
      add(can.change, 'Change', () => _form(_ChangeSheet(auth: _auth, order: o), 'Your change is sent'));
      add(can.decline, 'Decline', () => _form(_DeclineSheet(auth: _auth, order: o), '$ref declined'));
      if (can.cancel) acts.add((label: pay?.paidAt != null ? 'Cancel and refund' : 'Cancel the order', danger: true, onTap: busy ? null : () => unawaited(_cancel(o))));
    }
    Widget row(List<_Act> acts) => Wrap(
      alignment: WrapAlignment.center,
      children: [for (final a in acts) TkInWords(label: a.label, size: 15.5, danger: a.danger, room: const EdgeInsets.symmetric(horizontal: 12, vertical: 11), onTap: a.onTap)],
    );
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'The order',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const SizedBox(height: 8),
          tkOnLine(
            MediaQuery.textScalerOf(context).scale(10) > 13
                ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [head, when])
                : Row(
                    crossAxisAlignment: CrossAxisAlignment.baseline,
                    textBaseline: TextBaseline.alphabetic,
                    children: [Expanded(child: head), const SizedBox(width: 12), when],
                  ),
          ),
          if (at >= 0) ...[
            const SizedBox(height: 13),
            tkOnLine(
              TkSteps(
                steps: [
                  for (final (i, s) in order.indexed) (label: s == 'paid' ? 'Paid' : tradeStatus(s).label, when: i == 0 && created.isNotEmpty ? lagosTime(created) : '', done: i <= at),
                ],
              ),
            ),
          ],
          // What it waits on, where no note under it says it.
          if (ask.isNotEmpty && (status != 'received' || _whyItWaits(o) != null) && !asked && !can.agree) ...[const SizedBox(height: 6), Semantics(liveRegion: true, child: TkQuiet(ask))],
          SizedBox(height: at >= 0 ? 12 : 4),
          TkQuiet('${linesWords(tradeLines(o))} · invoiced ${_str(o['invoice_id']).isNotEmpty ? 'already' : (pay != null || o['invoice_at'] == 'accepted' ? 'when you accept' : 'when delivered')}'),
          if (asked || can.agree) ...[
            const SizedBox(height: 16),
            Semantics(
              liveRegion: true,
              child: TkCallout(
                leading: TkSquare('b-alert', color: asked ? look.red : look.orange),
                title: asked ? 'They ask to cancel' : 'Not all came, they say',
                sub: ask,
                subLines: 6,
                color: asked ? look.red : look.orange,
              ),
            ),
          ],
          if (_str(o['over_limit_at']).isNotEmpty && status == 'received') ...[
            const SizedBox(height: 16),
            TkCallout(
              leading: TkSquare('b-alert', color: look.orange),
              title: 'Past their credit limit',
              sub: 'It waits for them to pay; you can still accept it.',
              subLines: 6,
              color: look.orange,
              button: 'Their statement',
              under: true,
              onPressed: () => (widget.links.statement ?? (c, l) => openStatement(c, _auth, l))(context, _str(o['link'])),
            ),
          ],
          if (_stepError != null) ...[const SizedBox(height: 14), TkWrong(_stepError!)],
          if (main case (final label, final onTap)) ...[const SizedBox(height: 20), tkOnLine(TkCta(label: label, semantics: label, onTap: busy ? null : onTap))],
          if (acts.isNotEmpty) ...[const SizedBox(height: 8), row(acts)],
          if (after.isNotEmpty) ...[const SizedBox(height: 8), const TkOpenLine(), const SizedBox(height: 8), row(after)],
        ],
      ),
    );
  }
}

/// What they wrote with it, beside a line of the accent.
class _Note extends StatelessWidget {
  const _Note(this.note);
  final String note;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 0),
      child: Container(
        padding: const EdgeInsets.only(left: 13),
        decoration: BoxDecoration(border: Border(left: BorderSide(color: TkLook.of(context).on, width: 3))),
        child: MergeSemantics(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('“$note”', style: tkText(size: 16, lineHeight: 1.4, color: t.text)),
              Text('Their note', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ),
      ),
    );
  }
}

/// The lines, as a bill: each item, how many at what each, what they
/// proposed, what was delivered and counted, which of our items it is (and,
/// while it is new, choosing it); the delivery's fee; the total large.
class _Lines extends StatelessWidget {
  const _Lines({required this.title, required this.order, required this.own, this.choose = false, this.error, this.onYes, this.onChoose});
  final String title;
  final Map<String, dynamic> order;
  final List<Map<String, dynamic>> own;
  final bool choose;
  final String? error;
  final void Function(int i, Map<String, dynamic> line)? onYes, onChoose;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final lines = _maps(order['lines']);
    final short = (order['short'] as List?)?.whereType<num>().toList();
    final fee = _int(order['delivery_kobo']);
    final zone = _str(order['zone']);
    final name = tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text);
    final money = tkOpenAmount(color: t.text);
    String amount(Map<String, dynamic> l) => _int(l['price_kobo']) > 0 ? naira(_int(l['quantity']) * _int(l['price_kobo'])) : '—';
    // Beside a long amount a name would break: every amount goes under its
    // name then, so they read alike.
    final room = MediaQuery.sizeOf(context).width - 48 - 12;
    final below = lines.any((l) => !tkAmountFits(context, amount(l), money) || tkWordsWide(context, _str(l['item']), name, word: true) + tkWordsWide(context, amount(l), money) > room);
    Widget line(String item, String sub, String amount, {List<Widget> more = const []}) => Padding(
      padding: const EdgeInsets.fromLTRB(4, 14, 4, 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          MergeSemantics(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(item, style: name),
                      if (sub.isNotEmpty) Text(sub, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                      if (below) FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(amount, maxLines: 1, softWrap: false, style: money)),
                    ],
                  ),
                ),
                if (!below) ...[const SizedBox(width: 12), Text(amount, style: money)],
              ],
            ),
          ),
          ...more,
        ],
      ),
    );
    return TkSection(
      title: title,
      inset: 12,
      lead: error == null ? null : TkWrong(error!),
      children: [
        for (final (i, l) in lines.indexed)
          () {
            final price = _int(l['price_kobo']);
            final proposed = l['proposed_kobo'] as num?;
            final id = _str(l['item_id']);
            final mine = id.isEmpty ? null : own.where((x) => x['id'] == id).firstOrNull;
            final item = _str(l['item']);
            final counted = short == null ? null : (i < short.length ? short[i].toInt() : 0);
            final fewer = counted != null && counted < _int(l['delivered'] ?? l['quantity']);
            return line(
              item,
              [
                '${quantity(_int(l['quantity']), l['unit'] as String?)} at ${price > 0 ? naira(price) : 'no price yet'}',
                if (proposed != null && proposed.toInt() != price) 'they proposed ${naira(proposed.toInt())}',
                if (l['delivered'] != null) 'delivered ${_int(l['delivered'])}',
              ].join(' · '),
              amount(l),
              more: [
                if (counted != null) Text('They counted $counted', style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: fewer ? look.orangeInk : t.muted)),
                if (mine != null || choose)
                  Padding(
                    padding: const EdgeInsets.only(top: 4),
                    child: Row(
                      children: [
                        ExcludeSemantics(child: TkIcon('b-box', size: 17, stroke: 1.8, color: look.accent)),
                        const SizedBox(width: 7),
                        Expanded(
                          child: Text(
                            mine == null ? 'Not one of yours' : 'Your ${_str(mine['name'])}${mine['stock'] is num ? ', ${(mine['stock'] as num).toInt()} left' : ''}',
                            style: tkText(size: 14, lineHeight: 1.4, color: t.text),
                          ),
                        ),
                      ],
                    ),
                  ),
                if (choose)
                  Transform.translate(
                    offset: const Offset(0, 3),
                    child: Wrap(
                      children: [
                        // Taskiem matched it by its name: said so, or another.
                        if (l['matched'] == 'name' && mine != null)
                          TkInWords(label: 'Yes, that is it', semantics: 'Yes, that is it for $item', size: 15, flush: true, room: const EdgeInsets.fromLTRB(0, 8, 22, 8), onTap: onYes == null ? null : () => onYes!(i, l)),
                        TkInWords(
                          label: mine == null ? 'Choose yours' : 'Choose another',
                          semantics: '${mine == null ? 'Choose yours' : 'Choose another of yours'} for $item',
                          size: 15,
                          flush: true,
                          room: const EdgeInsets.fromLTRB(0, 8, 16, 8),
                          onTap: onChoose == null ? null : () => onChoose!(i, l),
                        ),
                      ],
                    ),
                  ),
              ],
            );
          }(),
        if (fee > 0) line(zone.isEmpty ? 'Delivery' : 'Delivery · $zone', '', naira(fee)),
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 13, 4, 4),
          child: MergeSemantics(
            child: Row(
              children: [
                Text('Total', style: tkText(size: 16, color: t.muted)),
                const SizedBox(width: 12),
                Expanded(
                  child: Align(
                    alignment: Alignment.centerRight,
                    child: FittedBox(fit: BoxFit.scaleDown, child: Text(naira(_linesKobo(lines) + fee), maxLines: 1, style: tkOpenAmount(size: 26, weight: 700, color: t.text))),
                  ),
                ),
              ],
            ),
          ),
        ),
      ],
    );
  }
}

/// One of our own items, found by typing: each with how many are left, the
/// one chosen ticked. [none] is a first choice that is none of them (gives
/// ''); [foot] says what choosing does. Null when put away.
Future<String?> _pickOwn(BuildContext context, {required String title, String? crumb, required List<Map<String, dynamic>> own, String value = '', String? none, String foot = ''}) =>
    showTkOpenSheet<String>(context, (_) => _OwnSheet(title: title, crumb: crumb, own: own, value: value, none: none, foot: foot));

class _OwnSheet extends StatefulWidget {
  const _OwnSheet({required this.title, this.crumb, required this.own, required this.value, this.none, required this.foot});
  final String title;
  final String? crumb, none;
  final List<Map<String, dynamic>> own;
  final String value, foot;

  @override
  State<_OwnSheet> createState() => _OwnSheetState();
}

class _OwnSheetState extends State<_OwnSheet> {
  late final _q = TextEditingController()..addListener(() => setState(() {}));

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final shown = [
      for (final x in widget.own)
        if (_str(x['id']) == widget.value || choiceMatches(_str(x['name']), _q.text)) x,
    ];
    void pick(String id) => Navigator.of(context).pop(id);
    // A long list full height, so it does not jump as it narrows.
    final fit = widget.own.length <= 6;
    return TkSheet(
      title: widget.title,
      crumb: widget.crumb,
      fit: fit,
      body: ListView(
        shrinkWrap: fit,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkSearchBox(controller: _q, hint: 'Find an item', margin: const EdgeInsets.fromLTRB(4, 2, 4, 4)),
          TkPanel(
            inset: 12,
            children: [
              if (widget.none != null) TkPickRow(title: widget.none!, on: widget.value.isEmpty, onTap: () => pick('')),
              for (final x in shown)
                TkPickRow(
                  title: _str(x['name']),
                  sub: x['stock'] is num ? '${(x['stock'] as num).toInt()} left' : '',
                  on: _str(x['id']) == widget.value,
                  onTap: () => pick(_str(x['id'])),
                ),
            ],
          ),
          if (shown.isEmpty) const Padding(padding: EdgeInsets.only(top: 16), child: TkQuiet('Nothing has that name. Try fewer letters, or another part of its name.')),
          if (widget.foot.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 14), child: TkQuiet(widget.foot)),
        ],
      ),
    );
  }
}

/// Change: what we can supply, at our prices; 0 for what we cannot.
class _ChangeSheet extends StatefulWidget {
  const _ChangeSheet({required this.auth, required this.order});
  final Auth auth;
  final Map<String, dynamic> order;

  @override
  State<_ChangeSheet> createState() => _ChangeSheetState();
}

class _ChangeSheetState extends State<_ChangeSheet> with TkSending {
  late final _lines = _maps(widget.order['lines']);
  late final _qty = [for (final l in _lines) TextEditingController(text: '${_int(l['quantity'])}')];
  late final _price = [for (final l in _lines) TextEditingController(text: nairaText(_int(l['price_kobo'])))];
  final _note = TextEditingController();

  @override
  void initState() {
    super.initState();
    for (final c in [..._qty, ..._price]) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in [..._qty, ..._price, _note]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _send() => sending(() async {
    await widget.auth.transport.send('POST', '${tradePath(_str(widget.order['id']))}/change', body: {
      'lines': [
        for (var i = 0; i < _lines.length; i++)
          {
            'item': _lines[i]['item'],
            if (_lines[i]['unit'] != null) 'unit': _lines[i]['unit'],
            'quantity': _whole(_qty[i].text),
            'price_kobo': nairaKobo(_price[i].text) ?? 0,
          },
      ],
      'note': _note.text.trim(),
    });
    return true;
  });

  @override
  Widget build(BuildContext context) {
    final bad = _qty.any((c) => _whole(c.text) == null)
        ? 'How many is a whole number; 0 for what you cannot supply.'
        : _price.any((c) => c.text.trim().isNotEmpty && nairaKobo(c.text) == null)
        ? 'A price in naira, like 45,000.'
        : null;
    return TkFormSheet(
      title: 'Change ${_str(widget.order['reference'])}',
      fit: true,
      action: busy ? 'Sending…' : 'Send the change',
      onAction: busy || bad != null ? null : _send,
      wrong: error ?? bad,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords('What you can supply, at your prices. ${_str(widget.order['buyer_name'])} accepts it, or cancels. Put 0 for what you cannot supply.'),
        for (var i = 0; i < _lines.length; i++)
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _ItemHead(_str(_lines[i]['item'])),
                const SizedBox(height: 10),
                TkTwoFields(
                  TkKitField(label: 'How many', child: TkTextBox(controller: _qty[i], digits: 6)),
                  TkKitField(label: 'Price each', child: TkTextBox(controller: _price[i], money: true, prefix: '₦')),
                ),
              ],
            ),
          ),
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
          child: TkKitField(label: 'A word for them (optional)', child: TkTextBox(controller: _note, max: 500, hint: 'Anything they should know')),
        ),
      ],
    );
  }
}

/// An item's name over its fields.
class _ItemHead extends StatelessWidget {
  const _ItemHead(this.name);
  final String name;

  @override
  Widget build(BuildContext context) => Semantics(header: true, child: Text(name, style: tkText(size: 16.5, weight: 550, lineHeight: 1.3, color: TkTheme.tokens(context).text)));
}

/// Decline: why, and they are told.
class _DeclineSheet extends StatefulWidget {
  const _DeclineSheet({required this.auth, required this.order});
  final Auth auth;
  final Map<String, dynamic> order;

  @override
  State<_DeclineSheet> createState() => _DeclineSheetState();
}

class _DeclineSheetState extends State<_DeclineSheet> with TkSending {
  late final _note = TextEditingController()..addListener(() => setState(() {}));

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Decline ${_str(widget.order['reference'])}',
    fit: true,
    danger: true,
    action: busy ? 'Declining…' : 'Decline the order',
    onAction: busy
        ? null
        : () => sending(() async {
            await widget.auth.transport.send('POST', '${tradePath(_str(widget.order['id']))}/decline', body: {'note': _note.text.trim()});
            return true;
          }),
    wrong: error,
    second: 'Keep it',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      tkOnLine(
        TkKitField(
          label: 'Why (they are told)',
          count: _note.text.isEmpty ? null : '${_note.text.length} of 500',
          child: TkTextBox(controller: _note, lines: 3, max: 500),
        ),
      ),
    ],
  );
}

/// Delivered: what we delivered of each; the buyer says All came or Not all
/// came within a day, and after that our count is taken.
class _DeliveredSheet extends StatefulWidget {
  const _DeliveredSheet({required this.auth, required this.order, required this.lines});
  final Auth auth;
  final Map<String, dynamic> order;
  final List<Map<String, dynamic>> lines;

  @override
  State<_DeliveredSheet> createState() => _DeliveredSheetState();
}

class _DeliveredSheetState extends State<_DeliveredSheet> with TkSending {
  late final _n = [for (final l in widget.lines) _int(l['quantity'])];

  /// The lines whose count was emptied: the record waits for them.
  final _blank = <int>{};

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Delivered ${_str(widget.order['reference'])}',
    fit: true,
    action: busy ? 'Recording…' : 'Record the delivery',
    onAction: busy || _blank.isNotEmpty
        ? null
        : () => sending(() async {
            await widget.auth.transport.send('POST', '${tradePath(_str(widget.order['id']))}/delivered', body: {'delivered': _n});
            return true;
          }),
    wrong: error ?? (_blank.isEmpty ? null : 'How many is a whole number.'),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkSheetWords('What you delivered of each. ${_str(widget.order['buyer_name'])} says All came or Not all came within a day; after that, your count is taken.'),
      TkPanel(
        inset: 12,
        children: [
          for (final (i, l) in widget.lines.indexed)
            TkListRow(
              title: _str(l['item']),
              titleLines: 3,
              sub: 'ordered ${quantity(_int(l['quantity']), l['unit'] as String?)}',
              subLines: 2,
              leading: const SizedBox(width: 0),
              merge: false,
              chevron: false,
              trailing: TkStepper(
                label: '${_str(l['item'])}: how many delivered',
                what: _str(l['item']),
                value: _n[i],
                onChanged: (v) => setState(() => _n[i] = v),
                onCleared: (on) => setState(() => on ? _blank.add(i) : _blank.remove(i)),
              ),
            ),
        ],
      ),
    ],
  );
}

/// Their terms as a row on the order: when the invoice is raised and the
/// days to pay ("Invoice once delivered · 30 days to pay"), opening them.
class _TermsRow extends StatefulWidget {
  const _TermsRow({required this.auth, required this.order, required this.open});
  final Auth auth;
  final Map<String, dynamic> order;

  /// Opens the terms; when they are put away, the row reads them again.
  final Future<void> Function() open;

  @override
  State<_TermsRow> createState() => _TermsRowState();
}

class _TermsRowState extends State<_TermsRow> {
  int? _days;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  Future<void> _read() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/links/${_str(widget.order['link'])}/trade') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _days = (r['terms_days'] as num?)?.toInt());
    } on Object {
      // The row says what it can without them.
    }
  }

  @override
  Widget build(BuildContext context) {
    final o = widget.order;
    return TkListRow(
      title: '${_str(o['buyer_name'])}’s orders',
      titleLines: 2,
      sub: [
        o['invoice_at'] == 'accepted' ? 'Invoice when you accept' : 'Invoice once delivered',
        if (_days != null) _days == 1 ? '1 day to pay' : '$_days days to pay',
      ].join(' · '),
      subLines: 2,
      icon: 'b-receipt',
      trailing: const TkGoes(),
      onTap: () async {
        await widget.open();
        if (mounted) await _read();
      },
    );
  }
}

/// TradeSettings: how this linked business's orders are handled: when
/// their invoice is raised and whether they are accepted by themselves,
/// saved at once; days to pay and a credit limit, saved with Save terms.
class _TradeSettings extends StatefulWidget {
  const _TradeSettings({required this.auth, required this.order, required this.onDone, required this.onStatement});
  final Auth auth;
  final Map<String, dynamic> order;
  final Future<void> Function() onDone;
  final void Function(BuildContext context, String link)? onStatement;

  @override
  State<_TradeSettings> createState() => _TradeSettingsState();
}

class _TradeSettingsState extends State<_TradeSettings> {
  Map<String, dynamic>? _terms;
  final _days = TextEditingController();
  final _limit = TextEditingController();
  bool _busy = false;
  String? _error;

  String get _link => _str(widget.order['link']);

  /// The order as this page last saved it: the page was opened with the
  /// order as it was, so a saved choice shows here at once.
  late final Map<String, dynamic> _order = {...widget.order};

  @override
  void initState() {
    super.initState();
    _days.addListener(() => setState(() {}));
    _limit.addListener(() => setState(() {}));
    _loadTerms();
  }

  @override
  void dispose() {
    _days.dispose();
    _limit.dispose();
    super.dispose();
  }

  /// Reads the terms; the boxes are filled from them only when [fill]
  /// (the first read, and after Save terms): what is typed and not saved
  /// stays through another change (the web's `days ?? terms`).
  Future<void> _loadTerms({bool fill = true}) async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/links/$_link/trade') as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        // The first time they are read, whatever asked: an empty box saved
        // takes a term away.
        final first = _terms == null;
        _terms = r;
        _error = null;
        if (fill || first) {
          _days.text = r['terms_days'] != null ? '${r['terms_days']}' : '';
          _limit.text = r['credit_limit_kobo'] != null ? nairaText(_int(r['credit_limit_kobo'])) : '';
        }
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _save(Map<String, Object?> body) async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('PUT', '/v1/links/$_link/trade', body: body);
      if (mounted) setState(() => _order.addAll({for (final k in const ['invoice_at', 'auto_accept']) if (body.containsKey(k)) k: body[k]}));
      if (mounted) showTkToast(context, 'Saved');
      await widget.onDone();
      await _loadTerms(fill: body.containsKey('terms_days'));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final o = _order;
    final buyer = _str(o['buyer_name']);
    final days = daysValue(_days.text);
    final limit = _limit.text.trim().isEmpty ? null : (nairaKobo(_limit.text) ?? -1);
    final badLimit = limit != null && limit <= 0;
    final at = o['invoice_at'] == 'accepted' ? 'accepted' : 'delivered';
    const ats = [('delivered', 'Once the delivery is received', ''), ('accepted', 'When I accept an order', '')];
    final auto = o['auto_accept'] == true;
    final terms = _terms;
    return TkPageScreen(
      title: '$buyer’s orders',
      backLabel: 'Back to ${_str(o['reference'])}',
      description: 'Each order’s invoice is raised by itself and becomes their bill on Taskiem.',
      foot: TkCta(
        label: 'Save terms',
        onTap: _busy || days == -1 || badLimit || terms == null ? null : () => _save({'terms_days': days, 'credit_limit_kobo': limit}),
      ),
      children: [
        if (_error != null && terms != null) TkWrong(_error!),
        TkSection(
          title: 'Their orders',
          lead: const TkQuiet('Saved at once'),
          inset: 56,
          children: [
            TkListRow(
              title: 'Raise the invoice',
              sub: ats.firstWhere((x) => x.$1 == at).$2,
              subLines: 2,
              icon: 'b-receipt',
              trailing: const TkGoes(),
              onTap: _busy
                  ? null
                  : () async {
                      final pick = await showTkPick<String>(context, title: 'Raise the invoice', value: at, choices: ats);
                      if (pick != null && pick != at && mounted) await _save({'invoice_at': pick});
                    },
            ),
            TkListRow(
              title: 'Accept their orders by themselves',
              titleLines: 3,
              sub: auto
                  ? 'Paid now or later, when every item has a price'
                  : o['place_accepts'] == true
                  ? 'Only what they pay for now. Orders paid later wait for you'
                  : 'Every order waits for you',
              subLines: 4,
              icon: 'b-check-ring',
              trailing: TkSwitch(label: 'Accept their orders by themselves when every item has a price', on: auto, onChanged: _busy ? null : (v) => _save({'auto_accept': v})),
              alsoTaps: _busy ? null : () => _save({'auto_accept': !auto}),
              merge: false,
            ),
          ],
        ),
        TkSection(
          title: 'Their terms',
          lead: const TkQuiet('Used once you press Save terms'),
          children: [
            // Not said before they are known: an empty box means a term too.
            if (terms == null && _error != null)
              TkNotLoaded('Couldn’t load their terms', why: _error!, onTry: _loadTerms)
            else if (terms == null)
              const TkSkeleton(rows: 2, label: 'Loading their terms…')
            else Padding(
              padding: const EdgeInsets.only(top: 10),
              child: TkFormGroup(
                children: [
                  TkKitField(
                    label: 'Days to pay',
                    hint: days == -1 ? null : 'Each invoice to them is due this many days after it is raised. Empty: your usual.',
                    error: days == -1 ? 'From 0 to 365 days.' : null,
                    child: TkTextBox(controller: _days, digits: 3, hint: 'Your usual'),
                  ),
                  TkKitField(
                    label: 'Credit limit',
                    hint: badLimit ? null : 'Past it, their new orders wait for payment or your own accept. Empty: no limit.',
                    error: badLimit ? 'A limit in naira, like 500,000.' : null,
                    child: TkTextBox(controller: _limit, money: true, prefix: '₦', hint: 'No limit'),
                  ),
                ],
              ),
            ),
          ],
        ),
        _Under(
          children: [
            TkListRow(
              title: 'Their statement',
              sub: 'What they bought, paid and owe',
              subLines: 2,
              icon: 'b-file',
              trailing: const TkGoes(),
              onTap: () => (widget.onStatement ?? (c, l) => openStatement(c, widget.auth, l))(context, _link),
            ),
          ],
        ),
      ],
    );
  }
}

/// DraftOrder: an order drafted for a business that buys from us; they
/// confirm it, or cancel it.
class _DraftSheet extends StatefulWidget {
  const _DraftSheet({required this.auth});
  final Auth auth;

  @override
  State<_DraftSheet> createState() => _DraftSheetState();
}

class _DraftLine {
  _DraftLine(VoidCallback changed) {
    for (final c in [item, quantity, price]) {
      c.addListener(changed);
    }
  }
  String itemId = '';
  final item = TextEditingController();
  final quantity = TextEditingController(text: '1');
  final price = TextEditingController();
  void dispose() {
    item.dispose();
    quantity.dispose();
    price.dispose();
  }
}

class _DraftSheetState extends State<_DraftSheet> with TkSending {
  List<Map<String, dynamic>>? _buyers;
  List<Map<String, dynamic>> _own = const [];
  String _link = '';
  String? _unread;
  late final List<_DraftLine> _lines = [_DraftLine(_changed)];

  /// Taken off the order: put away with the sheet, once nothing types in them.
  final _gone = <_DraftLine>[];
  final _note = TextEditingController();

  /// Sent again after the network failed, the same order is made once.
  final _key = RequestKey();

  void _changed() => setState(() {});

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/links') as Map).cast<String, dynamic>();
      final b = _maps(r['links']).where((l) => l['state'] == 'active' && (l['role'] == 'customer' || l['role'] == 'both')).toList();
      if (mounted) setState(() => (_buyers = b, _link = b.isEmpty ? '' : _str(b.first['id']), _unread = null));
    } on Object catch (e) {
      if (mounted) setState(() => _unread = errorWords(e));
    }
    final own = await _ownItems(widget.auth);
    if (mounted) setState(() => _own = own);
  }

  @override
  void dispose() {
    for (final l in [..._lines, ..._gone]) {
      l.dispose();
    }
    _note.dispose();
    super.dispose();
  }

  Future<void> _send() => sending(() async {
    final body = {
      'link': _link,
      'lines': [
        for (final l in _lines)
          l.itemId.isNotEmpty
              ? {'item_id': l.itemId, 'quantity': _whole(l.quantity.text)}
              : {'item': l.item.text.trim(), 'quantity': _whole(l.quantity.text), 'price_kobo': nairaKobo(l.price.text) ?? 0},
      ],
      'note': _note.text.trim(),
    };
    await widget.auth.transport.send('POST', '/v1/trade-orders', body: body, headers: {'Idempotency-Key': _key.of(body)});
    return true;
  });

  static const _title = 'Draft an order for them';

  /// Before there is anyone to draft it for: reading, not read, or no
  /// business that buys from us yet, with where to find one.
  Widget _noOne(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (_buyers == null && _unread == null) {
      return TkSheet(title: _title, fit: true, body: ListView(shrinkWrap: true, padding: const EdgeInsets.fromLTRB(16, 0, 16, 30), children: const [TkSkeleton(label: 'Loading the businesses you sell to…')]));
    }
    if (_unread != null) {
      return TkSheet(
        title: _title,
        fit: true,
        body: ListView(shrinkWrap: true, padding: const EdgeInsets.fromLTRB(16, 0, 16, 10), children: [TkNotLoaded('Couldn’t load who buys from you', why: _unread!, onTry: _load)]),
      );
    }
    const none = 'No business buys from you yet';
    void close() => Navigator.of(context).pop(false);
    return TkSheet(
      title: _title,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(20, 10, 20, 22),
        children: [
          Center(child: TkMark('b-link', duo: true, ink: look.accent, ground: tkMarkGround(context))),
          const SizedBox(height: 16),
          Text(none, textAlign: TextAlign.center, style: tkOpenType(none, size: 22, lineHeight: 1.2, color: t.text)),
          const SizedBox(height: 8),
          Text('You are not linked with a business that buys from you yet.', textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: t.muted)),
        ],
      ),
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (Openers.findBusiness != null)
            TkCta(
              label: 'Find them',
              onTap: () {
                // Explore over the page, once the draft is closed.
                final nav = Navigator.of(context);
                nav.pop(false);
                Openers.findBusiness!(nav.context);
              },
            ),
          TkGhostButton(label: 'Close', onTap: close),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final buyers = _buyers;
    if (buyers == null || buyers.isEmpty) return _noOne(context);
    // Said at once: what is typed wrong, and an item with no name once there
    // is more to the order than a fresh sheet's one.
    final wrong = _lines.any((l) => _whole(l.quantity.text) == null)
        ? 'How many is a whole number.'
        : _lines.any((l) => l.itemId.isEmpty && l.price.text.trim().isNotEmpty && nairaKobo(l.price.text) == null)
        ? 'A price in naira, like 45,000.'
        : null;
    final unnamed = _lines.any((l) => l.itemId.isEmpty && l.item.text.trim().isEmpty);
    final begun = _lines.length > 1 || _note.text.trim().isNotEmpty || _lines.any((l) => l.price.text.trim().isNotEmpty);
    final name = buyers.where((b) => b['id'] == _link).map((b) => _str(b['name'])).firstOrNull ?? '';
    const another = 'Another, named here';
    Widget line(int i, _DraftLine l) {
      final many = TkKitField(label: 'How many', child: TkTextBox(controller: l.quantity, digits: 6));
      final title = 'Item ${i + 1}';
      return Padding(
        key: ObjectKey(l),
        padding: const EdgeInsets.fromLTRB(4, 14, 4, 0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(child: Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 20, lineHeight: 1.25, color: t.text)))),
                if (_lines.length > 1)
                  TkInWords(
                    label: 'Remove',
                    semantics: 'Remove item ${i + 1}',
                    size: 15,
                    room: const EdgeInsets.fromLTRB(16, 10, 0, 10),
                    onTap: () => setState(() => _gone.add(_lines.removeAt(i))),
                  ),
              ],
            ),
            const SizedBox(height: 12),
            if (_own.isNotEmpty) ...[
              TkKitField(
                field: false,
                label: 'Your item',
                child: TkPickBox(
                  label: 'Item ${i + 1}, your item',
                  shown: _own.where((x) => x['id'] == l.itemId).map((x) => _str(x['name'])).firstOrNull ?? another,
                  onTap: () async {
                    final pick = await _pickOwn(context, title: 'Your item', own: _own, value: l.itemId, none: another);
                    if (pick != null && mounted) setState(() => l.itemId = pick);
                  },
                ),
              ),
              const SizedBox(height: 17),
            ],
            if (l.itemId.isEmpty) ...[
              TkKitField(label: 'What it is', child: TkTextBox(controller: l.item, max: 120, hint: 'Its name')),
              const SizedBox(height: 17),
              TkTwoFields(TkKitField(label: 'Price each', child: TkTextBox(controller: l.price, money: true, prefix: '₦', hint: '0')), many),
            ] else
              many,
          ],
        ),
      );
    }

    return TkFormSheet(
      title: _title,
      action: busy ? 'Sending…' : 'Send for them to confirm',
      onAction: busy || wrong != null || unnamed ? null : _send,
      wrong: error ?? wrong ?? (unnamed && begun ? 'Say what each item is.' : null),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        const TkSheetWords('They confirm it, or cancel it, in their Taskiem; until then it goes no further.'),
        tkOnLine(
          TkKitField(
            field: false,
            label: 'Which business',
            child: TkPickBox(
              label: 'Which business',
              shown: name,
              onTap: () async {
                final pick = await showTkPick<String>(context, title: 'Which business', value: _link, choices: [for (final b in buyers) (_str(b['id']), _str(b['name']), '')]);
                if (pick != null && mounted) setState(() => _link = pick);
              },
            ),
          ),
        ),
        for (final (i, l) in _lines.indexed) line(i, l),
        Align(
          alignment: Alignment.centerLeft,
          child: TkInWords(
            label: 'Add an item',
            icon: 'b-plus',
            worded: true,
            size: 15.5,
            room: const EdgeInsets.fromLTRB(4, 10, 16, 10),
            onTap: _lines.length >= 50 ? null : () => setState(() => _lines.add(_DraftLine(_changed))),
          ),
        ),
        tkOnLine(TkKitField(label: 'A word for them (optional)', child: TkTextBox(controller: _note, max: 500, hint: 'Anything they should know'))),
      ],
    );
  }
}
