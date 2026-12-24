// Orders between linked businesses, the seller's side (web
// TradeOrders.tsx, lib/tradeorders.ts; business-links.md §7): every order
// linked businesses sent us, those needing us first; one order with its
// total, what it needs from us, its lines, which of our items each is, and
// the steps its status allows; how this business's orders are handled.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../kit/polling.dart';
import '../app/auth.dart';
import '../app/openers.dart';
import '../kit/forms.dart' show TkSwitchRow, errorWords, nairaKobo, nairaText;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/modal.dart';
import 'groups.dart' show askSure;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkPickBox;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show lagosTime, whenLabel;
import 'doc_thread.dart' show DocThread;
import 'invoices_page.dart' show openInvoice;
import 'statement_page.dart' show openStatement;
import 'storefront_orders_page.dart' show OrderAct, openStorefrontOrder, openStorefrontOrders, orderActions;
import 'tags.dart' show quantity;
import 'words.dart' show CardTone, naira;
import '../kit/icon.dart';
import '../kit/look.dart';
import '../kit/mobile.dart' show TkCountUp, TkHeadButton, TkListRow, TkRoute, TkSection;
import '../theme/look.dart';
import 'order_decide.dart' show askTradeOrder;
import 'order_take.dart' show OrderTakeRow, orderTakeShows;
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
    cancel: live || s == 'proposed',
    keep: live && asked,
    agree: s == 'delivered' && _str(o['short_at']).isNotEmpty && _str(o['short_agreed_at']).isEmpty,
  );
}


/// tradeorders.ts sellerAsk: what still needs the seller, in words; empty
/// when nothing does.
String sellerAsk(Map<String, dynamic> o) {
  final s = _str(o['status']);
  final buyer = _str(o['buyer_name']);
  if (s == 'received') return 'Accept it, change it, or decline it.';
  if (_str(o['cancel_asked_at']).isNotEmpty) return '$buyer asks to cancel it. Cancel it, or keep it.';
  if (s == 'delivered' && _str(o['short_at']).isNotEmpty && _str(o['short_agreed_at']).isEmpty) {
    return '$buyer says not all of it came. Agree their count, or talk to them.';
  }
  if (s == 'changed') return 'Waiting for $buyer to accept your change.';
  if (s == 'proposed') return 'You drafted it for $buyer: waiting for them to confirm it.';
  return '';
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
/// us first.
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
    final sent = await showTkModal<bool>(context, title: 'Draft an order for them', builder: (_) => _DraftForm(auth: widget.auth));
    if (sent == true && mounted) {
      showTkToast(context, 'Sent for them to confirm');
      await _load();
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final orders = _orders;
    return TkPageScreen(
      title: 'Orders from linked businesses',
      backLabel: 'Back',
      description: 'Purchase orders businesses you are linked with on Taskiem sent you. What you do here reaches their order at once.',
      onRefresh: _load,
      action: widget.auth.can('storefront.manage') ? TkHeadButton(icon: 'b-plus', label: 'Draft an order for them', primary: true, onTap: _draft) : null,
      children: [
        // The web's crumb back to Orders, where every order is.
        Align(
          alignment: Alignment.centerLeft,
          child: TkTextButton(label: 'All your orders', onTap: () => openStorefrontOrders(context, widget.auth)),
        ),
        if (_error != null) TkErrorBox(_error!),
        if (orders == null && _error == null) Text('Loading the orders…', style: tkHint(t)),
        if (orders != null && orders.isEmpty)
          TkEmpty(
            icon: 'invoices',
            title: 'No orders yet',
            line: 'When a business that buys from you orders on Taskiem, it arrives here.',
            action: Openers.linkedBusinesses == null ? null : TkTextButton(label: 'Linked businesses', onTap: () => Openers.linkedBusinesses!(context)),
          )
        else if (orders != null)
          TkSection(
            children: [
              for (final o in orders)
                TkListRow(
                  title: _str(o['buyer_name']),
                  // Premium: the reference under the amount, the items the line.
                  sub: linesWords(_maps(o['lines']), _parents),
                  amountKobo: _int(o['total_kobo']),
                  amountSub: _str(o['reference']),
                  status: tradeStatus(_str(o['status'])).label,
                  statusTone: tradeStatus(_str(o['status'])).tone,
                  waiting: tradeStatus(_str(o['status'])).tone == CardTone.warn,
                  onTap: () async {
                    await Navigator.of(context).push(
                      TkRoute<void>(pageBuilder: (_, _, _) => TradeOrderPage(auth: widget.auth, id: _str(o['id']), links: widget.links)),
                    );
                    await _load();
                  },
                ),
            ],
          ),
      ],
    );
  }
}

/// Opens one order from a linked business on its own screen.
void openTradeOrder(BuildContext context, Auth auth, String id, {TradeLinks links = const TradeLinks()}) =>
    _push(context, TradeOrderPage(auth: auth, id: id, links: links));

/// TradeOrderPage: one order from a linked business: its total first, what
/// it needs from us, its lines, and the steps its status allows.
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

class _TradeOrderPageState extends State<TradeOrderPage> {
  Map<String, dynamic>? _o;
  String? _error;
  List<Map<String, dynamic>> _own = const [];
  bool _busy = false;
  String? _stepError;

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _load();
    _ownItems(_auth).then((x) {
      if (mounted) setState(() => _own = x);
    });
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
    setState(() => (_busy = true, _stepError = null));
    try {
      await _auth.transport.send('POST', '${tradePath(widget.id)}/$step', body: const {});
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _stepError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Accept, asked first.
  Future<void> _accept(Map<String, dynamic> o) async {
    if (await askTradeOrder(context, o) && mounted) await _step('accept', '${_str(o['reference'])} accepted');
  }

  /// A step with its form, in a modal; read again once it is sent.
  Future<void> _form(String title, Widget form, String done) async {
    final sent = await showTkModal<bool>(context, title: title, builder: (_) => form);
    if (sent == true && mounted) {
      showTkToast(context, done);
      await _load();
    }
  }


  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final o = _o;
    return TkPageScreen(
      title: o == null ? 'Order' : '${_str(o['reference'])} from ${_str(o['buyer_name'])}',
      titleSize: 22,
      description: o == null
          ? null
          : 'Your items: which of your items each line is. Your price applies, accepting takes it off your stock, and Taskiem remembers it for ${_str(o['buyer_name'])}’s next orders.',
      backLabel: 'Back to Orders from linked businesses',
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (o == null && _error == null) Text('Loading the order…', style: tkHint(t)),
        if (o != null) ..._order(t, o),
      ],
    );
  }

  List<Widget> _order(TkTokens t, Map<String, dynamic> o) {
    final buyer = _str(o['buyer_name']);
    final status = _str(o['status']);
    final note = _str(o['note']);
    final change = _maps(o['change']);
    final manage = _auth.can('storefront.manage');
    final live = const {'accepted', 'ready', 'dispatched', 'delivered'}.contains(status);
    final delivery = _str(o['fulfilment']) == 'delivery';
    final invoiceId = _str(o['invoice_id']);
    final links = widget.links;
    final look = TkLook.of(context);
    final rows = <Widget>[
      if (invoiceId.isNotEmpty)
        TkListRow(
          title: 'Its invoice',
          sub: '$buyer’s bill on Taskiem',
          icon: 'b-receipt',
          square: look.teal,
          onTap: () => (links.invoice ?? (c, id) => openInvoice(c, _auth, id))(context, invoiceId),
        ),
      if (live)
        TkListRow(
          title: delivery ? 'Its delivery and riders' : 'See it on the Orders page',
          sub: delivery ? 'A rider takes it to where $buyer said' : '',
          icon: delivery ? 'b-truck' : 'b-box',
          square: look.blue,
          onTap: () => (links.storefrontOrder ?? (c, r) => openStorefrontOrder(c, _auth, r))(context, _str(o['order_reference'])),
        ),
    ];
    // I'm on it, by the order behind it (one row of the business's orders).
    final ref = _str(o['order_reference']).isNotEmpty ? _str(o['order_reference']) : _str(o['reference']);
    return [
      _top(t, o, manage),
      if (orderTakeShows(o) && ref.isNotEmpty && _auth.can('storefront.manage|order.handle')) OrderTakeRow(auth: _auth, reference: ref, order: o),
      // Handed to another place (phase 7), while it is open.
      if (orderTakeShows(o) && ref.isNotEmpty && _auth.can('storefront.manage|order.handle')) OrderPlaceRow(auth: _auth, reference: ref, placeId: _str(o['place_id']).isNotEmpty ? _str(o['place_id']) : widget.placeId),
      TkPersonCard(
        name: buyer,
        sub: note.isNotEmpty ? 'Their note: “$note”' : 'On Taskiem',
        // Their conversation, where the app has it.
        trailing: Openers.conversation == null || _str(o['link']).isEmpty
            ? null
            : TkHeadButton(
                icon: 'b-chat',
                label: 'Message $buyer',
                onCard: true,
                onTap: () {
                  if (!Openers.conversation!(context, _str(o['link']))) showTkToast(context, 'Their conversation could not be found.', error: true);
                },
              ),
      ),
      TkSection(
        title: 'What they ordered',
        children: [
          _bill(t, _maps(o['lines']), short: (o['short'] as List?)?.whereType<num>().toList(), fee: _int(o['delivery_kobo']), zone: _str(o['zone'])),
        ],
      ),
      if (manage && status == 'received' && _own.isNotEmpty) _OwnItems(auth: _auth, order: o, own: _own, onDone: _load),
      if (change.isNotEmpty) TkSection(title: 'Your change', children: [_bill(t, change)]),
      if (rows.isNotEmpty) TkSection(inset: 56, children: rows),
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
              open: () => Navigator.of(context).push(
                TkRoute<void>(pageBuilder: (_, _, _) =>
                TkPageScreen(
                  title: '$buyer’s orders',
                  backLabel: 'Back to ${_str(o['reference'])}',
                  description: 'Each order’s invoice is raised by itself and becomes their bill on Taskiem.',
                  children: [_TradeSettings(auth: _auth, order: o, onDone: _load, onStatement: links.statement)],
                )),
              ),
            ),
          TkListRow(
            title: 'Messages about it',
            sub: 'About ${_str(o['reference'])}, with $buyer',
            icon: 'b-chat',
            onTap: () => _push(
              context,
              TkPageScreen(
                title: 'Messages about ${_str(o['reference'])}',
                backLabel: 'Back to ${_str(o['reference'])}',
                children: [DocThread(key: ValueKey('thread ${o['reference']}'), auth: _auth, doc: 'order', reference: _str(o['reference']), follow: widget.follow)],
              ),
            ),
          ),
        ],
      ),
    ];
  }

  /// LinesTable, as a bill: each item, how many at what each, what was
  /// proposed, delivered and counted, and which of your items it is.
  Widget _bill(TkTokens t, List<Map<String, dynamic>> lines, {List<num>? short, int fee = 0, String zone = ''}) {
    final look = TkLook.of(context);
    // The delivery's fee on top of the lines (business-links.md, "Pickup
    // or delivery").
    final total = lines.fold<int>(0, (a, l) => a + _int(l['quantity']) * _int(l['price_kobo'])) + fee;
    return TkBill(
      lines: [
        for (var i = 0; i < lines.length; i++)
          () {
            final l = lines[i];
            final price = _int(l['price_kobo']);
            final proposed = l['proposed_kobo'] as num?;
            final mine = _own.where((x) => x['id'] == _str(l['item_id']) && _str(l['item_id']).isNotEmpty).firstOrNull;
            return (
              name: _str(l['item']),
              sub: [
                '${quantity(_int(l['quantity']), l['unit'] as String?)} at ${price > 0 ? naira(price) : 'no price yet'}',
                if (proposed != null && proposed.toInt() != price) 'they proposed ${naira(proposed.toInt())}',
                if (l['delivered'] != null) 'delivered ${_int(l['delivered'])}',
                if (short != null) 'they counted ${i < short.length ? short[i].toInt() : 0}',
              ].join(' · '),
              under: mine == null
                  ? null
                  : Padding(
                      padding: const EdgeInsets.only(top: 2),
                      child: Row(
                        children: [
                          ExcludeSemantics(child: TkIcon('b-box', size: 13, stroke: 2.2, color: look.icon)),
                          const SizedBox(width: 4),
                          Flexible(
                            child: Text(
                              'Your ${_str(mine['name'])}${mine['stock'] is num ? ', ${(mine['stock'] as num).toInt()} left' : ''}',
                              style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted),
                            ),
                          ),
                        ],
                      ),
                    ),
              amount: price > 0 ? naira(_int(l['quantity']) * price) : '—',
            );
          }(),
        if (fee > 0) (name: zone.isEmpty ? 'Delivery' : 'Delivery · $zone', sub: '', under: null, amount: naira(fee)),
      ],
      total: naira(total),
    );
  }

  /// The top card: what it needs from you, its total, how far it has gone,
  /// and the steps its status allows.
  Widget _top(TkTokens t, Map<String, dynamic> o, bool manage) {
    final look = TkLook.of(context);
    final buyer = _str(o['buyer_name']);
    final status = _str(o['status']);
    final ask = sellerAsk(o);
    final invoiceId = _str(o['invoice_id']);
    final asked = _str(o['cancel_asked_at']).isNotEmpty;
    final short = status == 'delivered' && _str(o['short_at']).isNotEmpty && _str(o['short_agreed_at']).isEmpty;
    final (words, ink) = status == 'received'
        ? ('New · answer them', look.orangeInk)
        : asked
        ? ('They ask to cancel', look.redInk)
        : short
        ? ('Not all came, they say', look.orangeInk)
        : (tradeStatus(status).label, switch (status) {
            'accepted' || 'ready' => look.tealInk,
            'dispatched' || 'arrived' || 'changed' => look.blueInk,
            'proposed' => look.violetInk,
            'delivered' => look.limeInk,
            _ => t.muted,
          });
    const order = ['received', 'accepted', 'ready', 'dispatched', 'delivered'];
    final at = order.indexOf(status == 'arrived' ? 'dispatched' : status);
    final created = _str(o['created_at']);
    final can = sellerSteps(o);
    final ref = _str(o['reference']);
    final lines = _maps(o['lines']);
    final busy = _busy;
    // The one filled: the step it waits on; every other in green words.
    final acts = !manage
        ? const <OrderAct>[]
        : <OrderAct>[
            if (can.accept) (label: 'Accept', semantics: null, primary: true, onTap: busy ? null : () => unawaited(_accept(o))),
            if (can.agree) (label: 'Agree their count', semantics: null, primary: true, onTap: busy ? null : () => _step('agree', 'Agreed, and they are told')),
            if (can.ready) (label: 'It is ready', semantics: null, primary: true, onTap: busy ? null : () => _step('ready', 'They are told it is ready')),
            if (can.dispatched) (label: 'Sent on its way', semantics: null, primary: !can.ready, onTap: busy ? null : () => _step('dispatched', 'They are told it is on its way')),
            if (can.delivered)
              (
                label: 'Delivered',
                semantics: null,
                primary: !can.ready && !can.dispatched,
                onTap: busy ? null : () => _form('Delivered $ref', _DeliveredForm(auth: _auth, order: o, lines: lines), 'Delivered, and they are told'),
              ),
            if (can.keep) (label: 'Keep the order', semantics: null, primary: false, onTap: busy ? null : () => _step('keep', 'Kept, and they are told')),
            if (can.change)
              (label: 'Change', semantics: null, primary: false, onTap: busy ? null : () => _form('Change $ref', _ChangeForm(auth: _auth, order: o), 'Your change is sent')),
            if (can.decline)
              (label: 'Decline', semantics: null, primary: false, onTap: busy ? null : () => _form('Decline $ref', _DeclineForm(auth: _auth, order: o), '$ref declined')),
            if (can.cancel)
              (
                label: 'Cancel the order',
                semantics: null,
                primary: false,
                onTap: busy
                    ? null
                    : () async {
                        if (await askSure(context, title: 'Cancel $ref for $buyer?', ok: 'Cancel the order', cancel: 'Keep it', danger: true, face: buyer, icon: 'b-bag')) {
                          await _step('cancel', '$ref cancelled');
                        }
                      },
              ),
          ];
    return TkTopCard(
      semanticsLabel: 'The order',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkEyebrow(words, color: ink, trailing: created.isEmpty ? null : whenLabel(created)),
          const SizedBox(height: 6),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: TkCountUp(_int(o['total_kobo']), style: tkFigure(context, size: 30))),
          Text(
            '${linesWords(lines)} · invoiced ${invoiceId.isNotEmpty ? 'already' : (o['invoice_at'] == 'accepted' ? 'when you accept' : 'when delivered')}',
            style: tkText(size: 13, lineHeight: 1.4, color: t.muted),
          ),
          // A new one's buttons say it; the rest say what they wait on.
          if (ask.isNotEmpty && status != 'received') ...[
            const SizedBox(height: 4),
            Semantics(liveRegion: true, child: Text(ask, style: tkText(size: 14, weight: 500, lineHeight: 1.4, color: t.text))),
          ],
          if (at >= 0) ...[
            const SizedBox(height: 14),
            TkSteps(
              steps: [
                for (final (i, s) in order.indexed)
                  (label: tradeStatus(s).label, when: i == 0 && created.isNotEmpty ? lagosTime(created) : '', done: i <= at),
              ],
            ),
          ],
          if (_stepError != null) ...[const SizedBox(height: 10), TkErrorBox(_stepError!)],
          if (acts.isNotEmpty) ...[const SizedBox(height: 12), orderActions(acts)],
          if (_str(o['over_limit_at']).isNotEmpty && status == 'received') ...[
            const SizedBox(height: 12),
            TkCallout(
              leading: TkSquare('b-query', color: look.orange),
              title: 'Past their credit limit',
              sub: 'It waits for them to pay; you can still accept it.',
              color: look.orange,
              button: 'Statement',
              semantics: 'Their statement',
              onPressed: () => (widget.links.statement ?? (c, l) => openStatement(c, _auth, l))(context, _str(o['link'])),
            ),
          ],
        ],
      ),
    );
  }
}

/// OwnItems: which of our own items each line of a new order is. Our price
/// applies, and accepting lowers our stock.
class _OwnItems extends StatefulWidget {
  const _OwnItems({required this.auth, required this.order, required this.own, required this.onDone});
  final Auth auth;
  final Map<String, dynamic> order;
  final List<Map<String, dynamic>> own;
  final Future<void> Function() onDone;

  @override
  State<_OwnItems> createState() => _OwnItemsState();
}

class _OwnItemsState extends State<_OwnItems> {
  bool _busy = false;
  String? _error;

  Future<void> _set(int i, String id) async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('PUT', '${tradePath(_str(widget.order['id']))}/lines/$i/item', body: {'item_id': id});
      if (mounted) showTkToast(context, 'Remembered for their next orders');
      await widget.onDone();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final lines = _maps(widget.order['lines']);
    return TkSection(
      title: 'Your items',
      inset: 56,
      children: [
        if (_error != null) TkErrorBox(_error!),
        for (var i = 0; i < lines.length; i++)
          () {
            final l = lines[i];
            final id = _str(l['item_id']);
            final name = widget.own.where((x) => x['id'] == id).map((x) => _str(x['name'])).firstOrNull;
            final pickIt = _busy
                ? null
                : () async {
                    final pick = await showTkModalChoices(
                      context,
                      title: 'Their ${_str(l['item'])}',
                      value: id,
                      choices: [for (final it in widget.own) (_str(it['id']), _str(it['name']))],
                    );
                    if (pick != null && pick.isNotEmpty) await _set(i, pick);
                  };
            // Which of yours it is: a row that opens the choice; Yes, that
            // is it under one Taskiem matched by its name.
            return TkListRow(
              title: 'Their ${_str(l['item'])}',
              sub: name == null ? 'Not one of yours' : 'Your $name',
              icon: 'b-box',
              amountSub: 'Choose',
              amountSubColor: TkLook.of(context).accent,
              semanticsLabel: 'Their ${_str(l['item'])}: ${name ?? 'Not one of mine'}',
              onTap: pickIt,
              foot: l['matched'] == 'name' && id.isNotEmpty
                  ? TkTextButton(label: 'Yes, that is it', semantics: 'Yes, that is it for ${_str(l['item'])}', onTap: _busy ? null : () => _set(i, id))
                  : null,
            );
          }(),
      ],
    );
  }
}

/// Sends a step with its body from a modal; pops true once it is sent.
mixin _Sends<T extends StatefulWidget> on State<T> {
  bool busy = false;
  String? error;
  Auth get auth;

  Future<void> send(String path, Object body) async {
    setState(() => (busy = true, error = null));
    try {
      await auth.transport.send('POST', path, body: body);
      if (mounted) Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (error = errorWords(e), busy = false));
    }
  }
}

/// Change: what we can supply, at our prices; 0 for what we cannot.
class _ChangeForm extends StatefulWidget {
  const _ChangeForm({required this.auth, required this.order});
  final Auth auth;
  final Map<String, dynamic> order;

  @override
  State<_ChangeForm> createState() => _ChangeFormState();
}

class _ChangeFormState extends State<_ChangeForm> with _Sends {
  @override
  Auth get auth => widget.auth;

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

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final bad = _qty.any((c) => _whole(c.text) == null)
        ? 'How many is a whole number; 0 for what you cannot supply.'
        : _price.any((c) => c.text.trim().isNotEmpty && nairaKobo(c.text) == null)
        ? 'A price in naira, like 45,000.'
        : null;
    return TkModalForm(
      saveWords: busy ? 'Sending…' : 'Send the change',
      busy: busy,
      problem: bad,
      error: error,
      save: () => send('${tradePath(_str(widget.order['id']))}/change', {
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
      }),
      children: [
        Text('What you can supply, at your prices. ${_str(widget.order['buyer_name'])} accepts it, or cancels. Put 0 for what you cannot supply.', style: tkHint(t)),
        for (var i = 0; i < _lines.length; i++)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Semantics(header: true, child: Text(_str(_lines[i]['item']), style: tkText(size: 15, weight: 600, color: t.text))),
              const SizedBox(height: 8),
              Wrap(
                spacing: 10,
                runSpacing: 10,
                children: [
                  SizedBox(
                    width: 120,
                    child: TkKitField(label: 'How many', child: TkTextBox(controller: _qty[i], digits: 6, height: 44, size: 16)),
                  ),
                  SizedBox(
                    width: 160,
                    child: TkKitField(label: 'Price each (₦)', child: TkTextBox(controller: _price[i], money: true, height: 44, size: 16)),
                  ),
                ],
              ),
            ],
          ),
        TkKitField(label: 'A word for them (optional)', child: TkTextBox(controller: _note, max: 500)),
      ],
    );
  }
}

/// Decline: why, and they are told.
class _DeclineForm extends StatefulWidget {
  const _DeclineForm({required this.auth, required this.order});
  final Auth auth;
  final Map<String, dynamic> order;

  @override
  State<_DeclineForm> createState() => _DeclineFormState();
}

class _DeclineFormState extends State<_DeclineForm> with _Sends {
  @override
  Auth get auth => widget.auth;

  final _note = TextEditingController();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkModalForm(
    saveWords: busy ? 'Declining…' : 'Decline the order',
    busy: busy,
    error: error,
    save: () => send('${tradePath(_str(widget.order['id']))}/decline', {'note': _note.text.trim()}),
    children: [
      TkKitField(label: 'Why (they are told)', child: TkTextBox(controller: _note, lines: 3, max: 500)),
    ],
  );
}

/// Delivered: what we delivered of each; the buyer says All came or Not all
/// came within a day, and after that our count is taken.
class _DeliveredForm extends StatefulWidget {
  const _DeliveredForm({required this.auth, required this.order, required this.lines});
  final Auth auth;
  final Map<String, dynamic> order;
  final List<Map<String, dynamic>> lines;

  @override
  State<_DeliveredForm> createState() => _DeliveredFormState();
}

class _DeliveredFormState extends State<_DeliveredForm> with _Sends {
  @override
  Auth get auth => widget.auth;

  late final _got = [for (final l in widget.lines) TextEditingController(text: '${_int(l['quantity'])}')..addListener(() => setState(() {}))];

  @override
  void dispose() {
    for (final c in _got) {
      c.dispose();
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkModalForm(
      saveWords: busy ? 'Recording…' : 'Record the delivery',
      busy: busy,
      error: error,
      problem: _got.any((c) => _whole(c.text) == null) ? 'How many is a whole number.' : null,
      save: () => send('${tradePath(_str(widget.order['id']))}/delivered', {
        'delivered': [for (final c in _got) _whole(c.text)],
      }),
      children: [
        Text(
          'What you delivered of each. ${_str(widget.order['buyer_name'])} says All came or Not all came within a day; after that, your count is taken.',
          style: tkHint(t),
        ),
        for (var i = 0; i < widget.lines.length; i++)
          TkKitField(
            label: '${_str(widget.lines[i]['item'])} (ordered ${quantity(_int(widget.lines[i]['quantity']), widget.lines[i]['unit'] as String?)})',
            child: TkTextBox(controller: _got[i], digits: 6),
          ),
      ],
    );
  }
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
      if (mounted && r['terms_days'] is num) setState(() => _days = (r['terms_days'] as num).toInt());
    } on Object {
      // The row says what it can without them.
    }
  }

  @override
  Widget build(BuildContext context) {
    final o = widget.order;
    return TkListRow(
      title: '${_str(o['buyer_name'])}’s orders',
      sub: [
        o['invoice_at'] == 'accepted' ? 'Invoice when you accept' : 'Invoice once delivered',
        if (_days != null) _days == 1 ? '1 day to pay' : '$_days days to pay',
      ].join(' · '),
      icon: 'b-receipt',
      onTap: () async {
        await widget.open();
        if (mounted) await _read();
      },
    );
  }
}

/// TradeSettings: how this linked business's orders are handled: when
/// their invoice is raised, whether they are accepted by themselves, days
/// to pay and a credit limit.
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
        _terms = r;
        if (fill) {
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
  Widget build(BuildContext context) {
    final o = _order;
    final days = daysValue(_days.text);
    final limit = _limit.text.trim().isEmpty ? null : (nairaKobo(_limit.text) ?? -1);
    final bad = days == -1 || (limit != null && limit <= 0);
    final at = o['invoice_at'] == 'accepted' ? 'accepted' : 'delivered';
    const ats = [('delivered', 'Once the delivery is received'), ('accepted', 'When I accept an order')];
    return TkPageCard(
      title: '${_str(o['buyer_name'])}’s orders',
      children: [
        if (_error != null) Padding(padding: const EdgeInsets.only(top: 10), child: TkErrorBox(_error!)),
        const SizedBox(height: 4),
        TkKitField(
          field: false,
          label: 'Raise the invoice',
          child: TkPickBox(
            label: 'Raise the invoice: ${ats.firstWhere((x) => x.$1 == at).$2}',
            shown: ats.firstWhere((x) => x.$1 == at).$2,
            onTap: () async {
              if (_busy) return;
              final pick = await showTkModalChoices(context, title: 'Raise the invoice', value: at, choices: ats);
              if (pick != null && pick != at) await _save({'invoice_at': pick});
            },
          ),
        ),
        const SizedBox(height: 10),
        TkSwitchRow(
          label: 'Accept their orders by themselves when every item has a price',
          on: o['auto_accept'] == true,
          onChanged: _busy ? null : (v) => _save({'auto_accept': v}),
        ),
        const SizedBox(height: 10),
        TkKitField(
          label: 'Days to pay',
          hint: days == -1 ? null : 'Each invoice to them is due this many days after it is raised. Empty: your usual.',
          error: days == -1 ? 'From 0 to 365 days.' : null,
          child: TkTextBox(controller: _days, digits: 3),
        ),
        const SizedBox(height: 10),
        TkKitField(
          label: 'Credit limit (₦)',
          hint: limit != null && limit <= 0 ? null : 'Past it, their new orders wait for payment or your own accept. Empty: no limit.',
          error: limit != null && limit <= 0 ? 'A limit in naira, like 500,000.' : null,
          child: TkTextBox(controller: _limit, money: true),
        ),
        const SizedBox(height: 12),
        Wrap(
          spacing: 12,
          children: [
            TkTextButton(
              label: 'Save terms',
              onTap: _busy || bad || _terms == null ? null : () => _save({'terms_days': days, 'credit_limit_kobo': limit}),
            ),
            TkTextButton(
              label: 'Their statement',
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
class _DraftForm extends StatefulWidget {
  const _DraftForm({required this.auth});
  final Auth auth;

  @override
  State<_DraftForm> createState() => _DraftFormState();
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

class _DraftFormState extends State<_DraftForm> with _Sends {
  @override
  Auth get auth => widget.auth;

  List<Map<String, dynamic>>? _buyers;
  List<Map<String, dynamic>> _own = const [];
  String _link = '';
  late final List<_DraftLine> _lines = [_DraftLine(_changed)];
  final _note = TextEditingController();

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
      if (mounted) setState(() => (_buyers = b, _link = b.isEmpty ? '' : _str(b.first['id'])));
    } on Object catch (e) {
      if (mounted) setState(() => (_buyers = const [], error = errorWords(e)));
    }
    final own = await _ownItems(widget.auth);
    if (mounted) setState(() => _own = own);
  }

  @override
  void dispose() {
    for (final l in _lines) {
      l.dispose();
    }
    _note.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final buyers = _buyers;
    if (buyers == null) return Text('Loading the businesses you sell to…', style: tkHint(t));
    if (buyers.isEmpty) {
      return Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (error != null) TkErrorBox(error!) else Text('You are not linked with a business that buys from you yet.', style: tkHint(t)),
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              if (error == null && Openers.findBusiness != null)
                TkButton(
                  label: 'Find them',
                  primary: true,
                  onPressed: () {
                    // Explore over the page, once the draft is closed.
                    final nav = Navigator.of(context);
                    nav.pop(false);
                    Openers.findBusiness!(nav.context);
                  },
                ),
              TkButton(label: 'Close', onPressed: () => Navigator.of(context).pop(false)),
            ],
          ),
        ],
      );
    }
    final bad = _lines.any((l) => _whole(l.quantity.text) == null)
        ? 'How many is a whole number.'
        : _lines.any((l) => l.itemId.isEmpty && l.item.text.trim().isEmpty)
        ? 'Say what each item is.'
        : _lines.any((l) => l.itemId.isEmpty && l.price.text.trim().isNotEmpty && nairaKobo(l.price.text) == null)
        ? 'A price in naira, like 45,000.'
        : null;
    final name = buyers.where((b) => b['id'] == _link).map((b) => _str(b['name'])).firstOrNull ?? '';
    return TkModalForm(
      saveWords: busy ? 'Sending…' : 'Send for them to confirm',
      busy: busy,
      problem: bad,
      error: error,
      save: () => send('/v1/trade-orders', {
        'link': _link,
        'lines': [
          for (final l in _lines)
            l.itemId.isNotEmpty
                ? {'item_id': l.itemId, 'quantity': _whole(l.quantity.text)}
                : {'item': l.item.text.trim(), 'quantity': _whole(l.quantity.text), 'price_kobo': nairaKobo(l.price.text) ?? 0},
        ],
        'note': _note.text.trim(),
      }),
      children: [
        Text('They confirm it, or cancel it, in their Taskiem; until then it goes no further.', style: tkHint(t)),
        TkKitField(
          field: false,
          label: 'Which business',
          child: Align(
            alignment: Alignment.centerLeft,
            child: TkSmallButton(
              label: name,
              semantics: 'Which business: $name',
              onPressed: () async {
                final pick = await showTkModalChoices(context, title: 'Which business', value: _link, choices: [for (final b in buyers) (_str(b['id']), _str(b['name']))]);
                if (pick != null) setState(() => _link = pick);
              },
            ),
          ),
        ),
        for (var i = 0; i < _lines.length; i++)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Semantics(header: true, child: Text('Item ${i + 1}', style: tkText(size: 15, weight: 600, color: t.text))),
              const SizedBox(height: 8),
              if (_own.isNotEmpty) ...[
                TkKitField(
                  field: false,
                  label: 'Your item',
                  child: Align(
                    alignment: Alignment.centerLeft,
                    child: TkSmallButton(
                      label: _own.where((x) => x['id'] == _lines[i].itemId).map((x) => _str(x['name'])).firstOrNull ?? 'Another, named here',
                      semantics: 'Item ${i + 1}, your item',
                      onPressed: () async {
                        final pick = await showTkModalChoices(
                          context,
                          title: 'Your item',
                          value: _lines[i].itemId,
                          choices: [('', 'Another, named here'), for (final it in _own) (_str(it['id']), _str(it['name']))],
                        );
                        if (pick != null) setState(() => _lines[i].itemId = pick);
                      },
                    ),
                  ),
                ),
                const SizedBox(height: 10),
              ],
              if (_lines[i].itemId.isEmpty) ...[
                TkKitField(label: 'What it is', child: TkTextBox(controller: _lines[i].item, max: 120)),
                const SizedBox(height: 10),
                TkKitField(label: 'Price each (₦)', child: TkTextBox(controller: _lines[i].price, money: true)),
                const SizedBox(height: 10),
              ],
              TkKitField(label: 'How many', child: TkTextBox(controller: _lines[i].quantity, digits: 6)),
            ],
          ),
        Align(
          alignment: Alignment.centerLeft,
          child: TkSmallButton(label: 'Add an item', onPressed: _lines.length >= 50 ? null : () => setState(() => _lines.add(_DraftLine(_changed)))),
        ),
        TkKitField(label: 'A word for them (optional)', child: TkTextBox(controller: _note, max: 500)),
      ],
    );
  }
}
