// Purchases and suppliers (web TradeOrders.tsx PurchasePage,
// ConfirmProposed, BuyerActions; StockPurchases.tsx PurchasesCard;
// StorefrontSuppliers.tsx; lib/purchases.ts, lib/tradeorders.ts): an
// order to a supplier on its own screen (the buyer's side: confirm their
// draft, accept their change, cancel, all came, not all came); the Stock
// screen's orders to suppliers (order what is low, send, confirmed,
// goods in, a payment); the suppliers (added, renamed, linked, retired,
// their prices, what each is owed), who may send a large order, and where
// linked suppliers deliver.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/pages.dart';
import '../app/openers.dart';
import '../kit/forms.dart' show TkStepper, errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkOpen, TkOpenLine, TkPine, TkWordsLine, tkOpenFigure, tkStandOut;
import '../kit/open_money.dart';
import '../kit/open_pages.dart' show TkShowMore;
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkCta, TkGhostButton, TkKitField, TkSheet;
import '../kit/shop_art.dart' show TkGoodsArt;
import 'groups.dart' show askSure, pickOneOf;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'bills_page.dart' show openBills;
import 'book_sheet.dart' show lagosDay, whenLabel;
import 'doc_thread.dart' show DocThread;
import 'product_form.dart' show SaveKey, formKey;
import 'saved_fill.dart' show SavedButton, pickSavedPhone, pickSavedPlace;
import 'saved_accounts.dart' show SavedApi;
import 'save_after.dart' show placeBody, placeTitleFor, saveOrAskName, savePlace, savedNameFor, savedNow;
import 'order_pay.dart' show ConfirmPays, OrderPayRows, askHowToPay, confirmPay, orderToPay, payConfirmed, payOrder, paysOnConfirm;
import 'order_pay_words.dart' show askCancelPaid, byWords, draftPays, payOf, refundLine, refundOf, orderToBePaid, waitsForOrder, waysOf;
import 'purchase_view.dart' show answersDelivery, buyerSteps;
import 'statement_page.dart' show openStatement;
import 'stock_page.dart' show feeTyped, feeKobo;
import 'trade_orders_page.dart' show linesWords;
import 'supplier_items.dart' show SupplierItemsPage;
import 'treat_line.dart';
import 'words.dart' show CardTone, naira;
import '../kit/look.dart';
import '../kit/mobile.dart' show TkChips, TkFormGroup, TkFormSheet, TkHeadButton, TkListRow, TkPanel, TkRoundTick, TkRoute, TkSection, TkSkeleton, TkTwoLines, tkInitials;
import '../theme/look.dart';
import 'invoices_page.dart' show shortDay;
import 'orders_tab.dart' show purchaseWaiting;
import 'things_page.dart' show ThingsPage;
import 'tools.dart' show tileLetters;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

String _purchasePath(String id, [String rest = '']) => '/v1/stock/purchases/${Uri.encodeComponent(id)}$rest';

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens an order to a supplier.
Future<void> openPurchase(BuildContext context, Auth auth, String id, {String backLabel = 'Back', String? pay}) => _push(context, PurchasePage(auth: auth, id: id, backLabel: backLabel, pay: pay));

/// Opens Suppliers.
void openSuppliers(BuildContext context, Auth auth) => _push(context, SuppliersPage(auth: auth));

/// purchases.ts STATUS.
({String label, CardTone tone}) purchaseStatus(String s) => switch (s) {
  'drafted' => (label: 'Draft', tone: CardTone.plain),
  'sent' => (label: 'Sent', tone: CardTone.plain),
  'confirmed' => (label: 'Confirmed', tone: CardTone.plain),
  'part_received' => (label: 'Part received', tone: CardTone.warn),
  'received' => (label: 'Received', tone: CardTone.lime),
  'cancelled' => (label: 'Cancelled', tone: CardTone.plain),
  _ => (label: s, tone: CardTone.plain),
};

/// purchases.ts unpriced: the lines ordered with no cost price, whose price
/// can be said: at ₦0, nothing would be owed for what comes.
List<Map<String, dynamic>> unpriced(Map<String, dynamic> p) =>
    _str(p['link_id']).isNotEmpty || p['status'] == 'cancelled' ? const [] : _maps(p['lines']).where((l) => l['cost_kobo'] == 0).toList();

/// purchases.ts purchaseWrong: a supplier not on Taskiem was told nothing,
/// or something ordered has no price; '' when nothing is wrong.
String purchaseWrong(Map<String, dynamic> p) {
  if (_str(p['link_id']).isNotEmpty) return '';
  final none = [for (final l in unpriced(p)) _str(l['item'])];
  return [
    if (p['not_told'] == true) '${p['supplier']} was not told: your text messages for this month are used up. Call them with this order.',
    if (none.isNotEmpty)
      'No price yet for ${none.length > 2 ? '${none.length} items' : none.join(' and ')}, so nothing is owed for ${none.length > 1 ? 'them' : 'it'}. Set the price on the order.',
  ].join(' ');
}

/// tradeorders.ts sellerLine: the seller's side, in words.
String sellerLine(Map<String, dynamic> p) {
  if (_str(p['link_id']).isEmpty) return purchaseWrong(p);
  final s = _str(p['supplier']);
  final cancel = _str(p['cancel_asked_at']).isNotEmpty;
  final now = DateTime.now();
  final pay = payOf(p);
  if (refundOf(p) case final r?) return '${refundLine(r, seller: false, other: s, now: now)}.';
  if (pay?.unpaid == true) return 'It was not paid in time, so it cancelled itself. Nobody owes anything.';
  // Cancelled while it waited to be paid: either side may have done it.
  if (_str(p['seller_status']) == 'cancelled' && pay != null && pay.paidAt == null) return 'It was cancelled before it was paid. Nobody owes anything.';
  if (orderToBePaid(p)) return '$s accepted it. Pay by ${byWords(pay!.by!, now)}, or it cancels itself.';
  return switch (_str(p['seller_status'])) {
    // Written, and not sent: how it is paid once it is.
    '' when _str(p['status']) == 'drafted' => draftPays(waysOf(p)),
    '' => 'On its way to $s on Taskiem.',
    'proposed' => '$s drafted this order for you. Confirm it, saying how each line is treated, or cancel it.',
    'received' => cancel ? '' : '$s has it, and has not answered yet.',
    'changed' => '$s asks to change it.',
    'accepted' || 'awaiting_payment' => cancel ? 'You asked $s to cancel it.' : pay?.paidAt != null ? 'You paid, and $s is preparing it.' : '$s accepted it.',
    'ready' => '$s has it ready.',
    'dispatched' => '$s sent it on its way.',
    'delivered' => '$s delivered it.',
    'declined' => '$s declined it.',
    _ => '$s cancelled it.',
  };
}

/// Where an order is delivered can be its own place (saved objects S2)
/// while a linked supplier has not received it yet: what they hold is
/// their own copy.
bool ownPlaceOpen(Map<String, dynamic> p) =>
    _str(p['link_id']).isNotEmpty && _str(p['seller_status']).isEmpty && const {'drafted', 'sent'}.contains(_str(p['status']));

/// purchases.ts linkedOrder: a linked supplier handles it.
bool linkedOrder(Map<String, dynamic> p) => _str(p['link_id']).isNotEmpty && _str(p['seller_status']).isNotEmpty;

/// purchases.ts purchaseActions.
({bool send, bool confirm, bool receive, bool answerDelivery, bool pay, bool cancel}) purchaseActions(Map<String, dynamic> p) {
  final s = _str(p['status']);
  final linked = _str(p['link_id']).isNotEmpty;
  return (
    send: s == 'drafted' && p['seller_status'] != 'proposed',
    confirm: s == 'sent' && !linked,
    receive: (s == 'sent' || s == 'confirmed' || s == 'part_received') && !linkedOrder(p),
    answerDelivery: answersDelivery(p) && s != 'received',
    // A linked supplier's order is paid on its bill, or when it was sent.
    pay: s != 'drafted' && s != 'cancelled' && p['pay'] == null && p['on_bill'] != true,
    cancel: (s == 'drafted' || s == 'sent' || s == 'confirmed') && !(linked && (_str(p['cancel_asked_at']).isNotEmpty || p['seller_status'] == 'delivered')),
  );
}

/// purchases.ts cancelAsk: whether cancelling an order tells its supplier. One
/// not on Taskiem is sent nothing, so the person tells them.
String cancelTells(Map<String, dynamic> p) => _str(p['link_id']).isNotEmpty
    ? '${p['supplier']} is told.'
    : p['status'] == 'drafted'
    ? 'It was not sent to ${p['supplier']}.'
    : '${p['supplier']} is sent nothing about it, so tell them yourself.';

/// When an order last moved: received, confirmed, sent, else drafted.
String _movedAt(Map<String, dynamic> p) => [p['received_at'], p['confirmed_at'], p['sent_at'], p['created_at']].whereType<String>().where((x) => x.isNotEmpty).firstOrNull ?? '';

/// How an order stands, on its own page: when it last moved, to the
/// minute, whether the supplier confirmed it, what is still to come, and
/// that it is paid (what is owed is on the green).
String purchaseStands(Map<String, dynamic> p) {
  final lines = _maps(p['lines']);
  final when = _movedAt(p);
  final s = _str(p['status']);
  final moved = _str(p['received_at']).isNotEmpty ? 'Received' : (_str(p['confirmed_at']).isNotEmpty ? 'Confirmed' : (_str(p['sent_at']).isNotEmpty ? 'Sent' : 'Drafted'));
  return [
    if (when.isNotEmpty) '$moved ${whenLabel(when)}',
    if (s == 'confirmed' || _str(p['confirmed_how']).isNotEmpty) p['confirmed_how'] == 'supplier' ? 'the supplier confirmed' : 'marked confirmed',
    if (s == 'part_received')
      () {
        final left = lines.where((l) => _int(l['received']) < _int(l['quantity'])).length;
        return left == 1 ? '1 item still to come' : '$left items to come';
      }(),
    if (_int(p['owed_kobo']) <= 0 && _int(p['paid_kobo']) > 0) 'paid',
  ].join(' · ');
}

int? _whole(String v) => RegExp(r'^\d+$').hasMatch(v.trim()) ? int.parse(v.trim()) : null;

/// purchases.ts receiveProblem.
String? receiveProblem(List<String> counts) {
  if (counts.any((v) => v.trim().isNotEmpty && _whole(v) == null)) return 'How many came is a whole number, like 20.';
  if (!counts.any((v) => (_whole(v) ?? 0) > 0)) return 'Say how many came of at least one item.';
  return null;
}

/// purchases.ts payProblem.
String? payProblem(String amount) {
  final k = feeKobo(amount);
  if (amount.trim().isEmpty || k == null || k <= 0) return 'Enter the amount paid, like 425000.';
  return null;
}

/// What is said when a supplier was added: whether the link went to them
/// (web lib/purchases.ts supplierAdded).
String supplierAdded(String name, Object? supplier) {
  if (supplier is! Map || supplier['invited_at'] != null) return '$name added; the link is on its way by SMS';
  if (supplier['reached'] != 'sms') return '$name added. They get your messages already, so your orders go there too.';
  return '$name added, but the link was not sent: your text messages for this month are used up. Tap Send the link again once you have more.';
}

/// purchases.ts supplierProblem.
String? supplierProblem(String name, String phone, bool adding) {
  if (name.trim().isEmpty) return 'Give the supplier a name.';
  if (name.trim().length > 80) return 'A name is up to 80 characters.';
  if (adding && !RegExp(r'^\+?[\d\s-]{10,16}$').hasMatch(phone.trim())) return 'Enter a mobile number, like 0803 123 4567.';
  return null;
}

/// purchases.ts reachedLine.
String reachedLine(Map<String, dynamic> s) => switch (s['reached']) {
  'whatsapp' => 'Gets orders on WhatsApp',
  'telegram' => 'Gets orders on Telegram',
  'link' => 'Linked on Taskiem: orders go straight to their business',
  _ => 'Orders by text till they link',
};

/// purchases.ts supplierSub.
String supplierSub(Map<String, dynamic> s, int owed) => [
  _str(s['phone']),
  reachedLine(s),
  if (_int(s['open']) > 0) _int(s['open']) == 1 ? '1 open order' : '${_int(s['open'])} open orders',
  if (owed > 0) 'you owe ${naira(owed)}',
].where((x) => x.isNotEmpty).join(' · ');

/// A line's picture: its drawing, or its letters on a pale square.
Widget _art(String name) => TkGoodsArt(name, letters: tileLetters(name), side: 46);

/// The delivery's line among the goods: the bike an order's delivery has.
class _DeliveryArt extends StatelessWidget {
  const _DeliveryArt();

  @override
  Widget build(BuildContext context) => SizedBox(width: 46, height: 46, child: Center(child: TkIcon('b-bike', size: 26, color: TkLook.of(context).icon)));
}

/// What is counted, for a figure over it ("bags came", "bag came").
String _unitWords(int n, Object? unit) => n == 1 ? singularUnit(_str(unit).trim()) : _str(unit).trim();

/// So many of a line ("2 bags", "1 bag").
String _many(int n, Object? unit) => '$n ${_unitWords(n, unit)}'.trim();

// --- one order ---

/// An order to a supplier: its total, what the supplier says, its lines,
/// their change, and the buyer's steps.
class PurchasePage extends StatelessWidget {
  const PurchasePage({super.key, required this.auth, required this.id, this.follow = true, this.backLabel = 'Back', this.pay});

  /// The way to pay to open with, once the order is read (the link WhatsApp
  /// and Telegram give for Pay from wallet: "wallet").
  final String? pay;
  final Auth auth;
  final String id;
  final bool follow;

  /// "Back to Supplies": the head's link says where it goes back to.
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _PurchasePageOpen(this));
}

class _PurchasePageOpen extends StatefulWidget {
  const _PurchasePageOpen(this.page);
  final PurchasePage page;

  @override
  State<_PurchasePageOpen> createState() => _PurchasePageState();
}

class _PurchasePageState extends State<_PurchasePageOpen> with Polling {
  PurchasePage get _page => widget.page;
  Map<String, dynamic>? _p;
  String? _error;
  bool _busy = false;
  // How each line of their draft is treated, as changed here.
  final Map<int, Treat> _chosen = {};
  late final TreatChoices _choices = TreatChoices(_page.auth);

  /// Where this order is delivered ({address, phone, own}), read while it
  /// can still change; a saved place being picked for it.
  Map<String, dynamic>? _deliverTo;
  bool _picking = false;

  Auth get _auth => _page.auth;

  /// Pay later chosen for an order they wrote for us; until then, as it is
  /// paid when nobody says.
  bool? _later;
  bool _payLater(Map<String, dynamic> p) => _later ?? waysOf(p)?.default_ == 'later';

  /// Opened to pay it: the ways come up once, where it is still to be paid.
  Future<void> _first() async {
    await _load();
    final p = _p;
    if (_page.pay == null || p == null || !mounted || !orderToBePaid(p) || !_auth.can('invoice.manage')) return;
    if (await payOrder(context, auth: _auth, order: orderToPay(p), start: _page.pay) && mounted) await _load();
  }

  @override
  void initState() {
    super.initState();
    _choices.addListener(_changed);
    unawaited(_first());
    unawaited(_choices.load());
    if (_page.follow) startPolling(const Duration(seconds: 30), _load);
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _choices.removeListener(_changed);
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = (await _auth.transport.send('GET', _purchasePath(_page.id)) as Map).cast<String, dynamic>();
      final p = (r['purchase'] as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_p = p, _error = null));
      if (_auth.can('storefront.manage') && ownPlaceOpen(p)) {
        try {
          final d = (await _auth.transport.send('GET', _purchasePath(_str(p['id']), '/deliver-to')) as Map).cast<String, dynamic>();
          if (mounted) setState(() => _deliverTo = d);
        } on Object {
          // Not said: the order shows without where it goes.
        }
      } else if (_deliverTo != null && mounted) {
        setState(() => _deliverTo = null);
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _go(String what, String done, [Object? body]) async {
    setState(() => _busy = true);
    try {
      await _auth.transport.send('POST', _purchasePath(_str(_p!['id']), '/$what'), body: body ?? const {});
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Confirms their draft with each line as asked (§6).
  Future<void> _confirm(List<Map<String, dynamic>> lines, {Set<int> many = const {}}) async {
    setState(() => _busy = true);
    try {
      final body = await confirmLines(_choices, lines, _chosen);
      for (final i in many) {
        body[i] = {...body[i] ?? Treat.ofLine(lines[i], _choices).fields(), 'track_many': true};
      }
      final how = confirmPay(_p!, later: _payLater(_p!));
      final out = await _auth.transport.send('POST', _purchasePath(_str(_p!['id']), '/confirm-proposed'), body: {'lines': body, ...how});
      _chosen.clear();
      final now = (out is Map ? out['purchase'] as Map? : null)?.cast<String, dynamic>() ?? _p!;
      if (mounted) setState(() => _p = now);
      if (mounted) await payConfirmed(context, auth: _auth, purchase: now);
      await _load();
    } on ApiError catch (e) {
      final code = treatCode(e);
      final at = _int(e.body['line']);
      if (code == 'track_ask' && at < lines.length && mounted) {
        setState(() => _busy = false);
        final yes = await askTrackMany(context, e);
        if (yes == null || !mounted) return;
        if (!yes) setState(() => _chosen[at] = (_chosen[at] ?? Treat.ofLine(lines[at], _choices)).copyWith(how: 'record'));
        return _confirm(lines, many: {...many, if (yes) at});
      }
      if (code == 'track_too_many' && at < lines.length) {
        setState(() => _chosen[at] = (_chosen[at] ?? Treat.ofLine(lines[at], _choices)).copyWith(how: 'record'));
        if (mounted) showTkToast(context, treatRefusal(e), error: true);
      } else if (mounted) {
        showTkToast(context, e.message, error: true);
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final p = _p;
    final steps = p == null ? null : buyerSteps(p);
    final lines = p == null ? const <Map<String, dynamic>>[] : _maps(p['lines']);
    final confirms = steps != null && steps.confirmProposed && _auth.can('storefront.manage');
    return TkPageScreen(
      title: p == null || _str(p['reference']).isEmpty ? 'Order' : _str(p['reference']),
      backLabel: _page.backLabel,
      onRefresh: _load,
      hero: p == null ? (_error == null ? const TkMoneyTop(label: 'Order', kobo: null) : null) : _top(p, steps!),
      // The page's one filled button: their draft confirmed, each line as
      // said below (as drawn).
      foot: !confirms || !_choices.ready
          ? null
          : TkCta(
              label: _busy ? 'Confirming…' : paysOnConfirm(_auth, p!, later: _payLater(p)) ? 'Confirm and pay ${naira(_int(p['total_kobo']))}' : 'Confirm the order',
              onTap: _busy || [for (var i = 0; i < lines.length; i++) _treat(lines, i)].any((x) => !x.ready) ? null : () => _confirm(lines),
            ),
      children: [
        if (_error != null) TkWrong(_error!),
        if (p == null && _error == null) const TkLoading(rows: 3, label: 'Loading the order…'),
        if (p != null) ..._parts(p, steps!),
      ],
    );
  }

  /// The delivery's fee, part of the order's total; none for an order picked
  /// up.
  static TkBillLine? _delivery(Map<String, dynamic> p) {
    final fee = _int(p['delivery_kobo']);
    if (fee <= 0) return null;
    final zone = _str(p['zone']);
    return (name: 'Delivery${zone.isEmpty ? '' : ' to $zone'}', sub: '', under: null, amount: naira(fee));
  }

  Treat _treat(List<Map<String, dynamic>> lines, int i) => _chosen[i] ?? Treat.ofLine(lines[i], _choices);

  List<Widget> _parts(Map<String, dynamic> p, ({bool confirmProposed, bool acceptChange, bool cancel}) steps) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final supplier = _str(p['supplier']);
    final ref = _str(p['reference']);
    final lines = _maps(p['lines']);
    final change = _maps(p['change']);
    final none = lines.where((l) => l['cost_kobo'] == 0 && unpriced(p).isNotEmpty).toList();
    final seller = sellerLine(p);
    final manage = _auth.can('storefront.manage');
    final receive = _auth.can('table.edit');
    final delivered = _str(p['delivered_at']).isNotEmpty;
    final asking = const {'accepted', 'ready', 'dispatched'}.contains(p['seller_status']);
    final kept = lines.where((l) => l['treatment'] == 'track').fold(0, (n, l) => n + _int(l['received']));
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final chat = Openers.conversation != null && _str(p['link_id']).isNotEmpty;
    final paid = payOf(p)?.paidAt != null;
    return [
      // The supplier, with what they last said, and their conversation.
      TkListRow(
        title: supplier,
        titleLines: 3,
        sub: seller.isNotEmpty
            ? '$seller${_str(p['seller_note']).isNotEmpty ? ' “${p['seller_note']}”' : ''}'
            : (_str(p['link_id']).isNotEmpty ? 'On Taskiem' : 'Gets your orders on WhatsApp or by text'),
        subLines: 12,
        leading: ExcludeSemantics(child: TkFace(tkInitials(supplier), size: 52, name: supplier)),
        chevron: false,
        merge: !chat,
        trailing: chat
            ? TkHeadButton(
                icon: 'b-chat',
                label: 'Message $supplier',
                color: look.accent,
                onTap: () {
                  if (!Openers.conversation!(context, _str(p['link_id']))) showTkToast(context, 'Their conversation could not be found.', error: true);
                },
              )
            : null,
      ),
      if (_str(p['cancel_asked_at']).isNotEmpty) TkQuiet('You asked $supplier to cancel it; they cancel it or keep it.'),
      if (purchaseStands(p).isNotEmpty) TkQuiet(purchaseStands(p)),
      // What they can supply comes first: it is what is asked.
      if (change.isNotEmpty && p['seller_status'] == 'changed')
        TkSection(
          title: 'They can supply it like this',
          children: [
            TkBill(
              art: (i) => i < change.length ? _art(_str(change[i]['item'])) : const _DeliveryArt(),
              totalLabel: 'New total',
              total: naira(change.fold(0, (n, l) => n + _int(l['quantity']) * _int(l['cost_kobo'])) + _int(p['delivery_kobo'])),
              lines: [
                for (final (i, l) in change.indexed)
                  () {
                    final was = lines.where((o) => _str(o['item_id']).isNotEmpty && o['item_id'] == l['item_id']).firstOrNull ?? (i < lines.length && lines.length == change.length ? lines[i] : null);
                    final n = _int(l['quantity']);
                    final fewer = was != null && _int(was['quantity']) != n;
                    final dearer = was != null && _int(was['cost_kobo']) != _int(l['cost_kobo']);
                    const struck = TextStyle(decoration: TextDecoration.lineThrough);
                    return (
                      name: '${_str(l['item'])}${n == 0 ? '' : ' × $n'}',
                      sub: '',
                      under: Text.rich(
                        TextSpan(
                          children: [
                            if (fewer) TextSpan(text: _many(_int(was['quantity']), was['unit']), style: struck),
                            TextSpan(text: n == 0 ? '${fewer ? ' ' : ''}None' : (fewer ? '' : _many(n, l['unit']))),
                            const TextSpan(text: ' · '),
                            if (dearer && !fewer) ...[TextSpan(text: naira(_int(was['cost_kobo'])), style: struck), const TextSpan(text: ' ')],
                            TextSpan(text: '${naira(_int(l['cost_kobo']))} each'),
                          ],
                        ),
                        semanticsLabel: '${fewer ? 'not ${_many(_int(was['quantity']), was['unit'])}, ' : ''}${n == 0 ? 'none' : _many(n, l['unit'])}, ${naira(_int(l['cost_kobo']))} each',
                        style: quiet,
                      ),
                      amount: naira(n * _int(l['cost_kobo'])),
                    );
                  }(),
                ?_delivery(p),
              ],
            ),
          ],
        ),
      // Each line, and under it what came of it once something came, where
      // it goes and its label.
      TkSection(
        title: 'What you ordered',
        children: [
          TkBill(
            art: (i) => i < lines.length ? _art(_str(lines[i]['item'])) : const _DeliveryArt(),
            lines: [
              for (final l in lines)
                (
                  name: '${_str(l['item'])} × ${_int(l['quantity'])}',
                  sub: '',
                  under: () {
                    final came = [
                      if (_int(l['received']) > 0) 'received ${_int(l['received'])} of ${_int(l['quantity'])}',
                      if (delivered && _int(l['delivered']) != _int(l['quantity'])) 'they delivered ${_int(l['delivered'])}',
                    ].join(' · ');
                    final goes = _choices.ready ? LineMark.words(_str(l['treatment']), lineLabel(l, _choices)) : '';
                    if (manage && none.contains(l)) {
                      return TkInWords(label: 'Set the price', semantics: 'Set the price of ${l['item']}', size: 15, flush: true, onTap: _busy ? null : () => unawaited(_setPrice(p, l)));
                    }
                    if (came.isEmpty && goes.isEmpty) return null;
                    final all = _int(l['received']) == _int(l['quantity']) && (!delivered || _int(l['delivered']) == _int(l['quantity']));
                    return Text.rich(
                      TextSpan(
                        children: [
                          TextSpan(text: came, style: tkStandOut(all ? look.accent : look.orangeInk)),
                          TextSpan(text: '${came.isNotEmpty && goes.isNotEmpty ? ' · ' : ''}$goes'),
                        ],
                      ),
                      style: quiet,
                    );
                  }(),
                  amount: none.contains(l) ? 'No price' : naira(_int(l['quantity']) * _int(l['cost_kobo'])),
                ),
              ?_delivery(p),
            ],
            total: naira(_int(p['total_kobo'])),
          ),
        ],
      ),
      if (OrderPayRows.has(p, seller: false)) TkSection(title: 'Payment', children: [OrderPayRows(auth: _auth, order: p, seller: false, onDone: _load)]),
      if (_deliverTo != null && manage && ownPlaceOpen(p)) _whereTo(p),
      // The lines kept track of, once something came: their rows on
      // Things we have (what a business buys §9).
      if (_auth.can('table.read') && kept > 0)
        TkSection(
          title: 'On Things we have',
          inset: 56,
          children: [
            TkListRow(
              title: kept == 1 ? '1 thing from this order' : '$kept things from this order',
              icon: 'b-hash',
              trailing: TkIcon('chevron', size: 20, color: t.muted),
              onTap: () => _push(context, ThingsPage(auth: _auth, order: _str(p['id']), orderReference: ref.isEmpty ? null : ref, backLabel: 'Back to the order')),
            ),
          ],
        ),
      if (manage && steps.confirmProposed)
        TkSection(
          title: 'How should we treat it?',
          children: [
            if (!_choices.ready)
              const TkLoading(rows: 2, label: 'Loading your stock items and labels…')
            else
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (var i = 0; i < lines.length; i++)
                    TreatQuestion(
                      key: ValueKey('confirm:$i'),
                      asks: false,
                      last: i == lines.length - 1,
                      item: _str(lines[i]['item']),
                      supplier: supplier,
                      quantity: _int(lines[i]['quantity']),
                      unit: _str(lines[i]['unit']),
                      value: _treat(lines, i),
                      choices: _choices,
                      asked: lines[i]['unconfirmed'] == true,
                      onChanged: _busy ? null : (v) => setState(() => _chosen[i] = v),
                    ),
                ],
              ),
          ],
        ),
      if (manage && steps.confirmProposed)
        if (waysOf(p) case final w?)
          ConfirmPays(ways: w, later: _payLater(p), onLater: _busy ? null : (v) => setState(() => _later = v), total: _int(p['total_kobo']), seller: supplier, pays: _auth.can('invoice.manage')),
      if (!steps.confirmProposed && _choices.ready && const {'drafted', 'sent', 'confirmed', 'part_received'}.contains(_str(p['status'])))
        TkSection(
          title: 'How each is treated',
          children: [
            Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, l) in lines.indexed)
                  OpenLineQuestion(key: ValueKey('open:${l['id'] ?? i}'), auth: _auth, purchase: p, line: l, choices: _choices, canChange: receive, last: i == lines.length - 1, onSaved: _load),
              ],
            ),
          ],
        ),
      if (manage && steps.cancel)
        Padding(
          padding: const EdgeInsets.only(top: 14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const TkOpenLine(),
              TkListRow(
                title: 'Cancel the order',
                sub: asking ? '$supplier has it: you ask them to cancel it' : cancelTells(p).replaceAll(RegExp(r'\.$'), ''),
                subLines: 3,
                leading: const SizedBox(width: 0),
                danger: true,
                chevron: false,
                onTap: _busy
                    ? null
                    : () async {
                        final ask = paid
                            ? askCancelPaid(ref, supplier, _int(p['total_kobo']))
                            : (title: asking ? 'Ask $supplier to cancel $ref?' : 'Cancel $ref?', body: cancelTells(p), ok: asking ? 'Ask to cancel' : 'Cancel the order');
                        final yes = await askSure(
                          context,
                          title: ask.title,
                          body: ask.body,
                          ok: ask.ok,
                          cancel: 'Keep it',
                          danger: true,
                          icon: 'b-box',
                        );
                        if (yes) await _go('cancel', _str(p['link_id']).isNotEmpty ? 'Done, and the supplier is told' : '$ref cancelled');
                      },
              ),
            ],
          ),
        ),
      if (_str(p['link_id']).isNotEmpty) DocThread(key: ValueKey('thread $ref'), auth: _auth, doc: 'purchase', reference: ref, them: supplier, follow: _page.follow),
    ];
  }

  /// Where it is delivered: its own place, or where your orders go; and
  /// Deliver to a saved place, until the supplier has it.
  Widget _whereTo(Map<String, dynamic> p) {
    final d = _deliverTo!;
    final address = _str(d['address']);
    return TkSection(
      title: 'Where it is delivered',
      inset: 56,
      children: [
        TkListRow(
          title: address.isEmpty ? 'You pick it up' : address,
          titleLines: 5,
          sub: [
            d['own'] == true ? 'This order’s own place' : 'Where your orders are delivered',
            if (_str(d['phone']).isNotEmpty) 'the rider calls ${_str(d['phone'])}',
          ].join(' · '),
          subLines: 4,
          icon: 'b-pin',
          chevron: false,
        ),
        TkListRow(
          title: 'Deliver to a saved place',
          sub: _picking ? 'Loading…' : 'Until ${_str(p['supplier'])} has it',
          icon: 'b-truck',
          trailing: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted),
          onTap: _busy || _picking ? null : () => _deliverToSaved(p),
        ),
      ],
    );
  }

  /// A saved place as where this order goes (PUT …/deliver-to): its phone
  /// for the rider, else the number there now. Refused once the supplier
  /// has it (409): their words in a toast.
  Future<void> _deliverToSaved(Map<String, dynamic> p) async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final x = await pickSavedPlace(context, _auth);
      if (x == null || !mounted) return;
      final body = {'address': x.address, 'phone': x.phone.isNotEmpty ? x.phone : _str(_deliverTo?['phone'])};
      setState(() => _busy = true);
      try {
        final r = (await _auth.transport.send('PUT', _purchasePath(_str(p['id']), '/deliver-to'), body: body) as Map).cast<String, dynamic>();
        if (!mounted) return;
        setState(() => _deliverTo = r);
        showTkToast(context, 'It is delivered there');
      } on Object catch (e) {
        if (mounted) showTkToast(context, errorWords(e), error: true);
      } finally {
        if (mounted) setState(() => _busy = false);
      }
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// On the green: what the order is now (and so what to do), its total, how
  /// far it has gone, and its answer: All came or Not all came, or Accept
  /// their change.
  Widget _top(Map<String, dynamic> p, ({bool confirmProposed, bool acceptChange, bool cancel}) steps) {
    final manage = _auth.can('storefront.manage');
    final answer = _auth.can('table.edit') && answersDelivery(p);
    final supplier = _str(p['supplier']);
    final status = _str(p['status']);
    final linked = _str(p['link_id']).isNotEmpty;
    final unpaid = orderToBePaid(p);
    final words = answer && status != 'received'
        ? 'Say what came'
        : manage && steps.acceptChange
        ? 'They ask to change it'
        : manage && steps.confirmProposed
        ? 'Confirm their draft'
        : unpaid
        ? 'To pay'
        : purchaseStatus(status).label;
    String when(String k) => _str(p[k]).isEmpty ? '' : shortDay(_str(p[k]));
    final latest = ['received_at', 'delivered_at', 'confirmed_at', 'sent_at'].firstWhere((k) => _str(p[k]).isNotEmpty, orElse: () => '');
    return TkMoneyTop(
      label: words,
      labelInk: status == 'cancelled' ? null : tkLookOpenPine.limeInk,
      // Drafted, nothing dated yet: the state itself, where the words say
      // what to do.
      end: latest.isEmpty ? (words == purchaseStatus(status).label ? '' : purchaseStatus(status).label.toLowerCase()) : '${latest.replaceAll('_at', '')} ${when(latest)}',
      kobo: _int(p['total_kobo']),
      sub: 'To $supplier · received ${naira(_int(p['received_kobo']))} · owed ${naira(_int(p['owed_kobo']))}',
      semanticsLabel: 'The order',
      children: [
        if (status != 'cancelled') ...[
          const SizedBox(height: 20),
          TkSteps(
            steps: [
              (label: 'Sent', when: when('sent_at'), done: _str(p['sent_at']).isNotEmpty || status != 'drafted'),
              (label: 'Confirmed', when: when('confirmed_at'), done: _str(p['confirmed_at']).isNotEmpty || const {'confirmed', 'part_received', 'received'}.contains(status)),
              if (linked) (label: 'Delivered', when: when('delivered_at'), done: _str(p['delivered_at']).isNotEmpty),
              (label: 'Received', when: when('received_at'), done: status == 'received'),
            ],
          ),
        ],
        if (answer) ...[
          const SizedBox(height: 22),
          // Received already (the day passed, or All came): only a dispute is
          // still to say.
          if (status != 'received') ...[
            TkCta(label: 'All came', waits: false, onTap: _busy ? null : () => _go('all-came', 'Received, and your stock is up')),
            const SizedBox(height: 6),
          ],
          Center(child: TkTextButton(label: 'Not all came', onTap: _busy ? null : () => _short(p))),
          const SizedBox(height: 4),
          Text(status == 'received' ? 'You can still say that not all of it came. $supplier then agrees your count, or talks to you.' : 'Within a day of the delivery; after that, $supplier’s count is taken.', textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: TkPine.soft)),
        ] else if (manage && steps.acceptChange) ...[
          const SizedBox(height: 22),
          TkCta(label: 'Accept the change', waits: false, onTap: _busy ? null : () => _go('accept-change', 'Change accepted')),
        ] else if (unpaid && _auth.can('invoice.manage')) ...[
          const SizedBox(height: 22),
          TkCta(label: 'Pay ${naira(_int(p['total_kobo']))}', waits: false, onTap: _busy ? null : () => _pay(p)),
        ],
      ],
    );
  }

  /// The ways to pay for it, accepted and to be paid now.
  Future<void> _pay(Map<String, dynamic> p) async {
    if (await payOrder(context, auth: _auth, order: orderToPay(p)) && mounted) await _load();
  }

  /// What one of a line costs, where it was ordered with no cost price.
  Future<void> _setPrice(Map<String, dynamic> p, Map<String, dynamic> l) async {
    final done = await showTkOpenSheet<bool>(context, (_) => _LinePriceSheet(auth: _auth, purchase: p, line: l));
    if (done != true || !mounted) return;
    showTkToast(context, 'Price set');
    await _load();
  }

  Future<void> _short(Map<String, dynamic> p) async {
    final done = await showNotAllCame(context, _auth, p);
    if (!done || !mounted) return;
    showTkToast(context, 'Recorded, and the supplier is told');
    await _load();
  }
}

/// Not all came of a supplier's delivery: how many of each did. True once
/// recorded.
Future<bool> showNotAllCame(BuildContext context, Auth auth, Map<String, dynamic> purchase) async =>
    await showTkOpenSheet<bool>(context, (_) => _CameSheet.short(auth: auth, purchase: purchase)) ?? false;

/// How many of each line came: goods in on an order ([_CameSheet.new]), or
/// their delivery counted again (Not all came, [_CameSheet.short]). One line
/// has its figure large; several, a row each. Pops true once recorded.
class _CameSheet extends StatefulWidget {
  const _CameSheet({required this.auth, required this.purchase}) : short = false;
  const _CameSheet.short({required this.auth, required this.purchase}) : short = true;
  final Auth auth;
  final Map<String, dynamic> purchase;
  final bool short;

  @override
  State<_CameSheet> createState() => _CameSheetState();
}

class _CameSheetState extends State<_CameSheet> with TkSending {
  late final List<Map<String, dynamic>> _lines = _maps(widget.purchase['lines']);
  late final List<int> _n = [
    for (final l in _lines) widget.short ? _int(l['delivered'] ?? l['quantity']) : (_int(l['quantity']) - _int(l['received'])).clamp(0, 1 << 31),
  ];
  final _key = SaveKey();

  /// Lines whose box was emptied: nothing came of them on goods in; a count
  /// told to the supplier waits for a number.
  final _blank = <int>{};

  void _cleared(int i, bool on) => setState(() {
    on ? _blank.add(i) : _blank.remove(i);
    if (on && !widget.short) _n[i] = 0;
  });

  Future<void> _save() => sending(() async {
    final path = _purchasePath(_str(widget.purchase['id']), widget.short ? '/not-all-came' : '/receive');
    if (widget.short) {
      await widget.auth.transport.send('POST', path, body: {'counts': _n});
    } else {
      final body = {
        'lines': [
          for (final (i, l) in _lines.indexed)
            if (_n[i] > 0) {'item_id': _str(l['item_id']), 'quantity': _n[i]},
        ],
      };
      await widget.auth.transport.send('POST', path, headers: {'Idempotency-Key': _key.of(body)}, body: body);
    }
    return true;
  });

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = widget.purchase;
    final problem = widget.short ? (_blank.isEmpty ? null : 'How many came is a whole number, like 20.') : receiveProblem([for (final n in _n) '$n']);
    String about(Map<String, dynamic> l) => widget.short
        ? 'They delivered ${_int(l['delivered'] ?? l['quantity'])}'
        : 'Ordered ${_many(_int(l['quantity']), l['unit'])}${_int(l['received']) > 0 ? ' · ${_int(l['received'])} came before' : ''}';
    // "1 bag short", or nothing when their count stands.
    String missing(int i) {
      final less = widget.short ? _int(_lines[i]['delivered'] ?? _lines[i]['quantity']) - _n[i] : 0;
      return less > 0 ? '${_many(less, _lines[i]['unit'])} short' : '';
    }

    Widget step(int i, {bool big = false}) => TkStepper(
      label: widget.short ? '${_lines[i]['item']} (delivered ${_int(_lines[i]['delivered'] ?? _lines[i]['quantity'])})' : '${_lines[i]['item']}: how many came',
      what: _str(_lines[i]['item']),
      big: big,
      value: _n[i],
      onChanged: (v) => setState(() => _n[i] = v),
      onCleared: (on) => _cleared(i, on),
      under: !big
          ? null
          : missing(i).isNotEmpty
          ? Text(missing(i), textAlign: TextAlign.center, style: tkText(size: 15, weight: 600, color: look.orangeInk))
          : Text('${_unitWords(_n[i], _lines[i]['unit'])} came'.trim(), textAlign: TextAlign.center, style: tkText(size: 15, color: t.muted)),
    );
    return TkFormSheet(
      title: widget.short ? 'Not all came' : 'Goods in on ${p['reference']}',
      crumb: widget.short ? _str(p['reference']) : null,
      fit: true,
      action: busy ? 'Recording…' : (widget.short ? 'Record what came' : 'Record'),
      onAction: busy || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords(
          widget.short
              ? 'How many came of each. Your stock goes up by your count, and ${p['supplier']} is told.'
              : 'From ${p['supplier']}. Each item comes into your stock, and its cost price becomes the order’s.',
        ),
        if (_lines.length == 1) ...[
          TkListRow(title: _str(_lines[0]['item']), titleLines: 3, sub: about(_lines[0]), subLines: 3, leading: _art(_str(_lines[0]['item'])), chevron: false),
          step(0, big: true),
        ] else
          TkPanel(
            children: [
              for (final (i, l) in _lines.indexed)
                TkListRow(
                  title: _str(l['item']),
                  titleLines: 3,
                  sub: about(l),
                  subLines: 3,
                  leading: _art(_str(l['item'])),
                  under: missing(i).isEmpty ? null : Text(missing(i), style: tkText(size: 14, weight: 600, color: look.orangeInk)),
                  chevron: false,
                  merge: false,
                  trailing: step(i),
                ),
            ],
          ),
        if (error != null || problem != null) TkWrong(error ?? problem!),
      ],
    );
  }
}

/// TradeOrders.tsx SetPrice: what one of a line costs, said after it was
/// ordered with no cost price. Pops true once set.
class _LinePriceSheet extends StatefulWidget {
  const _LinePriceSheet({required this.auth, required this.purchase, required this.line});
  final Auth auth;
  final Map<String, dynamic> purchase;
  final Map<String, dynamic> line;

  @override
  State<_LinePriceSheet> createState() => _LinePriceSheetState();
}

class _LinePriceSheetState extends State<_LinePriceSheet> with TkSending {
  late final _price = TextEditingController()..addListener(() => setState(() {}));

  @override
  void dispose() {
    _price.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final p = widget.purchase, l = widget.line;
    final kobo = feeKobo(_price.text) ?? 0;
    return TkFormSheet(
      title: 'What does ${l['item']} cost?',
      crumb: _str(p['reference']),
      fit: true,
      action: busy ? 'Saving…' : 'Set the price',
      onAction: busy || kobo <= 0
          ? null
          : () => sending(() async {
              await widget.auth.transport.send('PUT', _purchasePath(_str(p['id']), '/lines/${_int(l['position'])}/price'), body: {'cost_kobo': kobo});
              return true;
            }),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords('It was ordered with no cost price. What you owe ${p['supplier']} follows it: ${_int(l['quantity'])} ordered, ${_int(l['received'])} received.'),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Price of one',
              child: TkTextBox(controller: _price, money: true, prefix: '₦', figure: 31, hint: '0', autofocus: true),
            ),
          ],
        ),
        if (error != null) TkWrong(error!),
      ],
    );
  }
}

/// A payment to a supplier for an order, recorded. Pops true.
class _PaySheet extends StatefulWidget {
  const _PaySheet({required this.auth, required this.purchase});
  final Auth auth;
  final Map<String, dynamic> purchase;

  @override
  State<_PaySheet> createState() => _PaySheetState();
}

class _PaySheetState extends State<_PaySheet> with TkSending {
  late final _amount = TextEditingController(text: feeTyped(_int(widget.purchase['owed_kobo'])))..addListener(() => setState(() {}));
  String _how = 'transfer';
  final _key = SaveKey();

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final p = widget.purchase;
    final problem = payProblem(_amount.text);
    return TkFormSheet(
      title: 'Pay ${p['supplier']}',
      fit: true,
      action: busy ? 'Recording…' : 'Record the payment',
      onAction: busy || problem != null
          ? null
          : () => sending(() async {
              final body = {'amount_kobo': feeKobo(_amount.text), 'paid_how': _how};
              await widget.auth.transport.send('POST', _purchasePath(_str(p['id']), '/pay'), headers: {'Idempotency-Key': _key.of(body)}, body: body);
              return true;
            }),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords('For ${p['reference']}: ${naira(_int(p['owed_kobo']))} owed. It goes into your money record as an expense.'),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Amount paid',
              error: problem,
              child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '0', autofocus: true),
            ),
            TkKitField(
              field: false,
              label: 'How you paid',
              child: TkChoiceChips<String>(label: 'How you paid', chips: const [('transfer', 'Transfer'), ('cash', 'Cash')], on: _how, onPick: (v) => setState(() => _how = v)),
            ),
          ],
        ),
        if (error != null) TkWrong(error!),
      ],
    );
  }
}

// --- the Stock screen's orders to suppliers ---

/// The orders to suppliers on Stock: one row that opens Supplies, and says
/// how many are open and wait for the business.
class PurchasesCard extends StatefulWidget {
  const PurchasesCard({super.key, required this.auth, required this.items, required this.onChanged, this.round = 0});
  final Auth auth;

  /// The business's own items (a product's sizes are told together).
  final List<Map<String, dynamic>> items;
  final VoidCallback onChanged;

  /// Changed when the screen is read again: the card is too.
  final int round;

  @override
  State<PurchasesCard> createState() => _PurchasesCardState();
}

bool _isOpen(Map<String, dynamic> p) => const {'drafted', 'sent', 'confirmed', 'part_received'}.contains(p['status']);

class _PurchasesCardState extends State<PurchasesCard> {
  List<Map<String, dynamic>>? _list;

  /// Over every open order, not the newest page's alone.
  Map<String, dynamic>? _totals;
  String? _error;
  bool _off = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(PurchasesCard old) {
    super.didUpdateWidget(old);
    if (old.round != widget.round) _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/stock/purchases', query: {'open': 'true'}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_list = _maps(r['purchases']), _totals = (r['totals'] as Map?)?.cast<String, dynamic>(), _error = null));
    } on Object catch (e) {
      // No suppliers on this Taskiem (no text messages): no card.
      if (mounted) setState(() => (_off = e is ApiError && e.status == 503, _error = errorWords(e)));
    }
  }

  Future<void> _go() async {
    await _push(context, SuppliesPage(auth: widget.auth, items: widget.items, backLabel: 'Back to Stock'));
    await _load();
    widget.onChanged();
  }

  @override
  Widget build(BuildContext context) {
    if (_off) return const SizedBox.shrink();
    final opened = (_list ?? const <Map<String, dynamic>>[]).where(_isOpen).toList();
    final waiting = opened.where(purchaseWaiting).length;
    final kobo = _totals == null ? opened.fold(0, (n, p) => n + _int(p['total_kobo'])) : _int(_totals!['on_order_kobo']);
    final count = _totals == null ? opened.length : _int(_totals!['open']);
    return TkSection(
      title: 'Orders to suppliers',
      inset: 56,
      trailing: TkInWords(label: 'Supplies', size: 15, semantics: 'Open Supplies', onTap: _go),
      children: [
        TkListRow(
          title: _list == null ? (_error ?? 'Loading…') : (count == 0 ? 'None open' : '$count open'),
          titleLines: 2,
          sub: _list == null
              ? ''
              : [
                  if (count > 0) '${naira(kobo)} on order',
                  if (waiting == 0) 'nothing needs you' else waiting == 1 ? '1 needs you' : '$waiting need you',
                ].join(' · ').replaceFirstMapped(RegExp('^n'), (m) => 'N'),
          icon: 'b-truck',
          waiting: waiting > 0,
          trailing: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted),
          onTap: _go,
        ),
      ],
    );
  }
}

// --- supplies ---

/// Supplies: the orders to suppliers on a screen of their own (docs/spec/
/// mobile-app-look.md), opened from Stock's row and from Orders' "To
/// suppliers": what is on order and where it stands, Order what is low, and
/// each order with what can be done to it. It reads the business's items
/// itself when not handed them, to say what is low.
class SuppliesPage extends StatelessWidget {
  const SuppliesPage({super.key, required this.auth, this.items, this.backLabel = 'Back'});
  final Auth auth;
  final List<Map<String, dynamic>>? items;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SuppliesPageOpen(this));
}

class _SuppliesPageOpen extends StatefulWidget {
  const _SuppliesPageOpen(this.page);
  final SuppliesPage page;

  @override
  State<_SuppliesPageOpen> createState() => _SuppliesPageState();
}

class _SuppliesPageState extends State<_SuppliesPageOpen> {
  SuppliesPage get _page => widget.page;
  Auth get _auth => _page.auth;
  String _show = 'open';
  late List<Map<String, dynamic>> _items = _page.items ?? const [];
  List<Map<String, dynamic>>? _list;
  String? _error;
  bool _off = false;
  bool _busy = false;

  /// Over every order; and Show more: how many are wanted, whether there
  /// are more.
  Map<String, dynamic>? _totals;
  int _want = 1;
  bool _more = false;
  bool _paging = false;
  List<String> _skipped = const [];
  String _lowKey = formKey();

  @override
  void initState() {
    super.initState();
    _load();
    if (_page.items == null) _loadItems();
  }

  Future<void> _loadItems() async {
    try {
      final v = (await _auth.transport.send('GET', '/v1/stock') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _items = _maps(v['items']));
    } on Object {
      // Order what is low still works; it just cannot say how many.
    }
  }

  Future<void> _load() async {
    try {
      final r = await readPages(_auth.transport, '/v1/stock/purchases', 'purchases', want: _want);
      if (mounted) setState(() => (_list = r.rows, _more = r.next != null, _totals = (r.first['totals'] as Map?)?.cast<String, dynamic>(), _error = null, _off = false));
    } on Object catch (e) {
      // No suppliers on this Taskiem: no text messages.
      if (mounted) setState(() => (_off = e is ApiError && e.status == 503, _error = errorWords(e)));
    }
  }

  Future<void> _reload() => Future.wait([_load(), _loadItems()]);

  Future<void> _showMore() async {
    if (_paging) return;
    setState(() => (_paging = true, _want = (_list?.length ?? 0) + 1));
    await _load();
    if (mounted) setState(() => _paging = false);
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => _busy = true);
    try {
      await f();
      if (mounted) showTkToast(context, done);
      await _reload();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// An order opened on its screen; the list read again on return.
  Future<void> _open(String id) async {
    await openPurchase(context, _auth, id, backLabel: 'Back to Supplies');
    await _reload();
  }

  Future<void> _step(Map<String, dynamic> p, String what, String done, [Map<String, String> body = const {}]) async {
    var told = true;
    await _run(() async {
      final r = await _auth.transport.send('POST', _purchasePath(_str(p['id']), '/$what'), body: body);
      told = !(what == 'send' && r is Map && r['purchase'] is Map && (r['purchase'] as Map)['not_told'] == true);
    }, done);
    // Not said as sent when the supplier was told nothing.
    if (!told && mounted) showTkToast(context, purchaseWrong({'supplier': p['supplier'], 'not_told': true}), error: true);
  }

  /// Approve and send: where the supplier lets us pay later, how first.
  Future<void> _send(Map<String, dynamic> p) async {
    final ref = _str(p['reference']), supplier = _str(p['supplier']), total = _int(p['total_kobo']);
    final w = waysOf(p);
    var how = const <String, String>{};
    if (w != null && w.now && w.later != null) {
      final later = await askHowToPay(context, title: 'Send $ref', sub: '${naira(total)} to $supplier', ways: w, total: total, seller: supplier);
      if (later == null || !mounted) return;
      how = {'pay': later ? 'later' : 'now'};
    }
    await _step(p, 'send', '$ref sent to $supplier', how);
  }

  /// Where an order stands, as the figures on the green count it.
  static String? stage(Map<String, dynamic> p) {
    final s = _str(p['status']);
    final seller = _str(p['seller_status']);
    if (s == 'part_received' || (s != 'received' && s != 'cancelled' && (seller == 'dispatched' || seller == 'delivered'))) return 'coming';
    if (s == 'drafted') return 'draft';
    if (s == 'sent') return 'sent';
    if (s == 'confirmed') return 'confirmed';
    return null;
  }

  Future<void> _orderLow() => _run(() async {
    final out = (await _auth.transport.send('POST', '/v1/stock/purchases/low', body: const {}, headers: {'Idempotency-Key': _lowKey}) as Map).cast<String, dynamic>();
    if (mounted) setState(() => (_lowKey = formKey(), _skipped = ((out['no_supplier'] as List?) ?? const []).whereType<String>().toList()));
  }, 'Drafted what is low');

  Widget _hero() {
    final list = _list;
    final opened = (list ?? const <Map<String, dynamic>>[]).where(_isOpen).toList();
    // Over every order, as the server says; the page holds the newest.
    final all = _totals;
    final count = all == null ? opened.length : _int(all['open']);
    final onOrder = all == null ? opened.fold(0, (n, p) => n + _int(p['total_kobo'])) : _int(all['on_order_kobo']);
    final owed = all == null
        ? (list ?? const <Map<String, dynamic>>[]).where((p) => p['status'] != 'cancelled').fold(0, (n, p) => n + _int(p['owed_kobo']))
        : _int(all['owed_kobo']);
    int at(String s) => all == null ? opened.where((p) => stage(p) == s).length : _int(all[s]);
    return TkMoneyTop(
      label: 'On order',
      end: list == null ? '' : (count == 1 ? '1 order' : '$count orders'),
      kobo: list == null ? null : onOrder,
      lateFirst: true,
      subLate: owed > 0 ? '${naira(owed)} still owed' : '',
      sub: list == null ? '' : (owed > 0 ? 'on what came' : 'Nothing owed on what came'),
      subDot: false,
      semanticsLabel: list == null ? 'On order' : 'On order: ${naira(onOrder)}',
      children: [
        if (list != null) ...[
          const SizedBox(height: 22),
          TkPineCounts([('Draft', at('draft')), ('Sent', at('sent')), ('Confirmed', at('confirmed')), ('Coming in', at('coming'))]),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final list = _list ?? const <Map<String, dynamic>>[];
    final opened = list.where(_isOpen).toList();
    final waiting = opened.where(purchaseWaiting).toList();
    final parents = {
      for (final i in _items)
        if (_str(i['variant_of']).isNotEmpty) _str(i['id']): _str(i['variant_of']),
    };
    final low = _items.where((i) => i['low'] == true).length;
    final shown = _show == 'open' ? opened : list.where((p) => p['status'] == _show).toList();
    return TkPageScreen(
      title: 'Supplies',
      backLabel: _page.backLabel,
      description: 'Your orders to suppliers. Each low item becomes an order to its supplier, for enough to reach its order-up-to level. Approve and send it, and the supplier confirms on WhatsApp.',
      onRefresh: _reload,
      action: TkHeadButton(icon: 'b-people', label: 'Suppliers', onTap: () => openSuppliers(context, _auth)),
      hero: _off || (_list == null && _error != null) ? null : _hero(),
      children: [
        if (_off)
          const TkEmpty(icon: 'members', title: 'Suppliers need text messages', line: 'Text messages are not set up on this Taskiem yet.')
        else ...[
          TkWide(child: TkChips<String>(label: 'Show', chips: const [('open', 'Open'), ('received', 'Received'), ('cancelled', 'Cancelled')], on: _show, onPick: (v) => setState(() => _show = v))),
          if (_error != null) TkWrong(_error!),
          if (_list == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading your orders to suppliers…'),
          if (_show == 'open' && _list != null && _auth.can('table.edit'))
            TkPanel(
              inset: 56,
              children: [
                TkListRow(
                  title: low > 0 ? (low == 1 ? '1 item is low' : '$low items are low') : 'Low items',
                  sub: 'Each becomes an order to its supplier, enough to reach its order-up-to level',
                  subLines: 14,
                  icon: 'b-cart',
                  chevron: false,
                  merge: false,
                  trailing: TkSmallButton(label: 'Order', semantics: 'Order what is low', primary: true, onPressed: _busy ? null : _orderLow),
                ),
                if (_skipped.isNotEmpty)
                  Semantics(
                    liveRegion: true,
                    child: TkListRow(
                      title: '${_skipped.join(', ')} ${_skipped.length == 1 ? 'has' : 'have'} no supplier on your list',
                      titleLines: 8,
                      sub: 'Open the item and choose who you buy it from. Add the supplier first if they are new.',
                      subLines: 3,
                      leading: SizedBox(width: 28, child: Center(child: TkIcon('b-alert', size: 26, stroke: 1.7, color: look.orangeInk))),
                      chevron: false,
                    ),
                  ),
              ],
            ),
          if (_list != null && shown.isEmpty && !_more) TkQuiet(_show == 'open' ? 'No open orders. Order what is low, and the drafts show here.' : 'None yet.'),
          if (_show == 'open') ...[
            if (waiting.isNotEmpty) TkSection(title: 'Needs you', count: waiting.length, children: [for (final p in waiting) _row(p, parents)]),
            if (opened.length > waiting.length) TkSection(title: 'On the way', children: [for (final p in opened.where((p) => !purchaseWaiting(p))) _row(p, parents)]),
          ] else if (shown.isNotEmpty)
            TkSection(children: [for (final p in shown) _row(p, parents)]),
          if (_list != null && _more) TkShowMore(label: _paging ? 'Loading…' : 'Show more', semantics: 'Show more orders', onTap: _paging ? null : _showMore),
        ],
      ],
    );
  }

  Widget _row(Map<String, dynamic> p, Map<String, String> parents) {
    final t = TkTheme.tokens(context);
    final can = purchaseActions(p);
    // Offered to who may do it: sending, paying and cancelling are an
    // owner's or an admin's; goods in, whoever keeps the stock.
    final manage = _auth.can('storefront.manage');
    final edits = _auth.can('table.edit');
    final ref = _str(p['reference']);
    final supplier = _str(p['supplier']);
    final status = _str(p['status']);
    final seller = sellerLine(p);
    final linked = _str(p['link_id']).isNotEmpty;
    final note = [if (_str(p['counter']).isNotEmpty) '$supplier asked: “${p['counter']}”', if (seller.isNotEmpty) seller].join(' ');
    Widget words(String label, String semantics, VoidCallback? onTap, {bool danger = false}) => TkInWords(label: label, semantics: semantics, size: 15, flush: true, danger: danger, onTap: onTap);
    final actions = <Widget>[
      // What comes next is the one button; the rest in words.
      if (manage && can.send) TkSmallButton(label: 'Approve and send', semantics: 'Approve and send $ref', primary: true, onPressed: _busy ? null : () => _send(p)),
      if (edits && can.receive) TkSmallButton(label: 'Goods came in', semantics: 'Goods came in on $ref', primary: true, onPressed: () => _receive(p)),
      if (edits && can.answerDelivery) TkSmallButton(label: 'Goods came in', semantics: 'Goods came in on $ref', primary: true, onPressed: () => _open(_str(p['id']))),
      if (linked) words('Open', 'Open $ref', () => _open(_str(p['id']))),
      if (manage && can.confirm) words('Mark confirmed', 'Mark confirmed $ref', _busy ? null : () => _step(p, 'confirm', '$ref marked confirmed')),
      if (manage && can.pay && _int(p['owed_kobo']) > 0) words('Record a payment', 'Record a payment for $ref', () => _pay(p)),
      if (manage && can.cancel)
        words(
          'Cancel',
          'Cancel $ref',
          _busy
              ? null
              : () async {
                  final paid = payOf(p)?.paidAt != null;
                  final ask = paid ? askCancelPaid(ref, supplier, _int(p['total_kobo'])) : (title: 'Cancel $ref to $supplier?', body: cancelTells(p), ok: 'Cancel the order');
                  final yes = await askSure(context, title: ask.title, body: ask.body, ok: ask.ok, cancel: 'Keep it', danger: true, icon: 'b-box');
                  if (yes) await _step(p, 'cancel', paid ? 'Asked $supplier to cancel $ref' : '$ref cancelled');
                },
          danger: true,
        ),
    ];
    return TkListRow(
      title: supplier,
      letters: supplier,
      under: note.isEmpty ? null : Text(note, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
      amountKobo: _int(p['total_kobo']),
      // Its number, the time and how it stands in full are on its page.
      two: TkTwoLines(
        state: purchaseStatus(status).label,
        tone: switch (status) { 'cancelled' => CardTone.plain, 'part_received' => CardTone.warn, _ => CardTone.lime },
        line: linesWords(_maps(p['lines']), parents),
        end: _int(p['owed_kobo']) > 0 ? '${naira(_int(p['owed_kobo']))} owed' : (_movedAt(p).isEmpty ? '' : shortDay(lagosDay(_movedAt(p)))),
      ),
      waiting: purchaseWaiting(p),
      onTap: () => _open(_str(p['id'])),
      foot: actions.isEmpty
          ? null
          : Padding(
              padding: const EdgeInsets.fromLTRB(6, 12, 0, 14),
              child: Wrap(spacing: 22, runSpacing: 14, crossAxisAlignment: WrapCrossAlignment.center, children: actions),
            ),
    );
  }

  Future<void> _receive(Map<String, dynamic> p) async {
    final done = await showTkOpenSheet<bool>(context, (_) => _CameSheet(auth: _auth, purchase: p));
    if (done != true || !mounted) return;
    showTkToast(context, 'Recorded');
    await _reload();
  }

  Future<void> _pay(Map<String, dynamic> p) async {
    final done = await showTkOpenSheet<bool>(context, (_) => _PaySheet(auth: _auth, purchase: p));
    if (done != true || !mounted) return;
    showTkToast(context, 'Payment recorded');
    await _reload();
  }
}

// --- suppliers ---

/// The business's suppliers: who it buys from, where their orders reach
/// them, what is owed to them; who may send a large order; where linked
/// suppliers deliver.
class SuppliersPage extends StatelessWidget {
  const SuppliersPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SuppliersPageOpen(this));
}

class _SuppliersPageOpen extends StatefulWidget {
  const _SuppliersPageOpen(this.page);
  final SuppliersPage page;

  @override
  State<_SuppliersPageOpen> createState() => _SuppliersPageState();
}

class _SuppliersPageState extends State<_SuppliersPageOpen> {
  SuppliersPage get _page => widget.page;
  Map<String, dynamic>? _view;
  String? _error;
  bool _off = false;
  bool _retired = false;
  List<Map<String, dynamic>> _bills = const [];

  /// Whether the bills were read: null while they are, false when not.
  bool? _billsKnown;
  Map<String, dynamic>? _deliver;
  bool _busy = false;

  /// The current suppliers as last read, for what is owed on the green.
  List<Map<String, dynamic>>? _current;

  /// Above it, a second person sends an order; null: whoever drafted it.
  int? _limit;

  /// A typed address just saved as where they deliver (saved objects S3):
  /// "Save this place for next time?" as @name, once, for whoever may
  /// manage saved things.
  ({String address, String phone, String title, String name})? _offer;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final t = _auth.transport;
    await Future.wait([
      () async {
        final retired = _retired;
        try {
          final v = (await t.send('GET', '/v1/stock/suppliers', query: retired ? {'retired': 'true'} : null) as Map).cast<String, dynamic>();
          if (mounted && retired == _retired) {
            setState(() {
              _view = v;
              _error = null;
              _off = false;
              _limit = ((v['settings'] as Map?)?['purchase_limit_kobo'] as num?)?.toInt();
              if (!retired) _current = _maps(v['suppliers']);
            });
          }
        } on Object catch (e) {
          if (mounted) setState(() => (_error = errorWords(e), _off = e is ApiError && e.status == 503));
        }
      }(),
      () async {
        try {
          final r = (await t.send('GET', '/v1/bills') as Map).cast<String, dynamic>();
          if (mounted) setState(() => (_bills = _maps(r['bills']), _billsKnown = true));
        } on Object {
          // What linked suppliers are owed, unknown (or not this person's to
          // see): said so, never "nothing owed".
          if (mounted) setState(() => _billsKnown ??= false);
        }
      }(),
      if (_deliver == null)
        () async {
          try {
            final r = (await t.send('GET', '/v1/stock/deliver-to') as Map).cast<String, dynamic>();
            if (mounted) setState(() => _deliver = r);
          } on Object {
            // No card, then.
          }
        }(),
    ]);
  }

  /// The offer for an address saved: one typed (not a saved place's), new
  /// (not the one there before), for whoever may manage saved things.
  ({String address, String phone, String title, String name})? _offerFor(String address, String phone, String was, String? picked) {
    if (address.isEmpty || address == was || address == picked?.trim() || !_auth.can('saved.manage')) return null;
    final title = placeTitleFor(address);
    final name = savedNameFor(title);
    if (name.isEmpty) return null;
    return (address: address, phone: phone, title: title, name: name);
  }

  Future<void> _savePlace(({String address, String phone, String title, String name}) o) async {
    setState(() => _busy = true);
    try {
      final x = await saveOrAskName(
        context,
        name: o.name,
        save: (n) => savePlace(_auth, name: n ?? o.name, title: o.title, address: o.address, phone: o.phone),
        group: (api: SavedApi(_auth, false), body: (n) => placeBody(name: n, title: o.title, address: o.address, phone: o.phone)),
      );
      if (x != null && mounted) {
        savedNow();
        setState(() => _offer = null);
        showTkToast(context, 'Saved as @${x.name}');
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// What is owed to a linked supplier is its open bills alone.
  int _owed(Map<String, dynamic> s) {
    final link = _str(s['link_id']);
    if (link.isEmpty) return _int(s['owed_kobo']);
    return _bills.where((b) => b['link'] == link && b['status'] != 'void' && _int(b['due_kobo']) > 0 && !waitsForOrder(b)).fold(0, (n, b) => n + _int(b['due_kobo']));
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => _busy = true);
    try {
      await f();
      if (mounted) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// Suppliers owed now, as last read of the current ones: the green stays
  /// as it is while the retired are looked at.
  Widget _hero(({int bills, int orders, int owing})? owed) => TkMoneyTop(
    label: 'You owe them',
    end: owed == null || owed.owing == 0 ? '' : (owed.owing == 1 ? '1 supplier' : '${owed.owing} suppliers'),
    kobo: owed == null ? null : owed.bills + owed.orders,
    sub: owed == null
        ? ''
        : _billsKnown != true
        ? 'Bills on Taskiem could not be read, so they are not counted here'
        : owed.bills + owed.orders == 0
        ? 'Nothing owed to your suppliers'
        : '',
    semanticsLabel: owed == null ? 'You owe them' : 'You owe your suppliers ${naira(owed.bills + owed.orders)}',
    children: [
      if (owed != null)
        TkMoneyShares([
          (color: TkPine.late, words: 'Bills on Taskiem', kobo: owed.bills, amount: naira(owed.bills)),
          (color: tkLookOpenPine.teal, words: 'Unpaid orders', kobo: owed.orders, amount: naira(owed.orders)),
        ]),
    ],
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final v = _view;
    final list = v == null ? const <Map<String, dynamic>>[] : _maps(v['suppliers']);
    final limit = _limit;
    // Linked suppliers' open bills, by supplier.
    final owedLinked = <String, ({String name, int due, int bills})>{};
    for (final b in _bills.where((b) => b['status'] != 'void' && _int(b['due_kobo']) > 0 && !waitsForOrder(b))) {
      final k = _str(b['supplier']).isNotEmpty ? _str(b['supplier']) : _str(b['supplier_name']);
      final was = owedLinked[k];
      owedLinked[k] = (name: _str(b['supplier_name']), due: (was?.due ?? 0) + _int(b['due_kobo']), bills: (was?.bills ?? 0) + 1);
    }
    final current = _current;
    final owed = current == null || _billsKnown == null
        ? null
        : (
            bills: owedLinked.values.fold(0, (n, o) => n + o.due),
            orders: current.where((s) => _str(s['link_id']).isEmpty).fold(0, (n, s) => n + _int(s['owed_kobo'])),
            owing: current.where((s) => _owed(s) > 0).length,
          );
    final address = _str(_deliver?['address']);
    final phone = _str(_deliver?['phone']);
    // The words that act: at the row's end, under its words with large text.
    final under = MediaQuery.textScalerOf(context).scale(10) > 13;
    Widget change(String words, String semantics, VoidCallback onTap) => TkInWords(label: words, size: 15, flush: under, semantics: semantics, onTap: _busy ? null : onTap);
    Widget? foot(Widget act) => under ? Align(alignment: Alignment.centerLeft, child: Padding(padding: const EdgeInsets.fromLTRB(6, 10, 0, 12), child: act)) : null;
    final limitAct = change(limit == null ? 'Set' : 'Change', 'Change who sends large orders', _changeLimit);
    final deliverAct = change(address.isEmpty ? 'Set' : 'Change', 'Change where linked suppliers deliver', _changeDeliver);
    return TkPageScreen(
      title: 'Suppliers',
      description: 'Who you buy your stock from. Your orders reach them on WhatsApp, and they confirm with one tap.',
      backLabel: 'Back to Stock',
      onRefresh: _load,
      action: v == null ? null : TkHeadButton(icon: 'b-plus', label: 'Add a supplier', onTap: () => _edit(null)),
      hero: _off || (current == null && _error != null) ? null : _hero(owed),
      children: [
        if (_off)
          const TkEmpty(icon: 'members', title: 'Suppliers need text messages', line: 'Text messages are not set up on this Taskiem yet.')
        else ...[
          TkWide(
            child: TkChips<bool>(
              label: 'Show',
              chips: const [(false, 'Current'), (true, 'Retired')],
              on: _retired,
              onPick: (r) {
                if (r == _retired) return;
                setState(() => (_retired = r, _view = null));
                _load();
              },
            ),
          ),
          if (_error != null) TkWrong(_error!),
        ],
        if (v == null && _error == null) const TkLoading(rows: 3, label: 'Loading your suppliers…'),
        if (v != null) TkSection(empty: _retired ? 'No retired suppliers.' : 'No suppliers yet. Add who you buy from, and the items they supply.', children: [for (final s in list) _supplier(s)]),
        if (owedLinked.isNotEmpty)
          TkSection(
            title: 'Linked suppliers on Taskiem',
            inset: 56,
            trailing: TkInWords(label: 'All bills', size: 15, onTap: () => openBills(context, _auth)),
            lead: const Padding(padding: EdgeInsets.only(bottom: 4), child: TkQuiet('What you owe them is their open bills, as their own records say.')),
            children: [
              for (final o in owedLinked.values)
                TkListRow(
                  title: o.name,
                  titleLines: 3,
                  sub: '${o.bills} ${o.bills == 1 ? 'bill' : 'bills'} to pay · ${naira(o.due)}',
                  icon: 'b-receipt',
                  trailing: TkIcon('chevron', size: 20, color: t.muted),
                  onTap: () => openBills(context, _auth),
                ),
            ],
          ),
        if ((v != null && !_retired) || _deliver != null)
          TkSection(
            title: 'Settings',
            inset: 56,
            children: [
              if (v != null && !_retired)
                TkListRow(
                  title: limit == null ? 'Whoever drafts an order sends it' : 'A second person sends orders above ${naira(limit)}',
                  titleLines: 12,
                  sub: limit == null
                      ? 'Set an amount, and an order above it is sent by another owner or admin, not the person who drafted it.'
                      : 'Another owner or admin, not the person who drafted it. Leave it empty and whoever drafts an order sends it.',
                  subLines: 24,
                  icon: 'b-shield',
                  chevron: false,
                  merge: false,
                  trailing: under ? null : limitAct,
                  foot: foot(limitAct),
                ),
              if (_deliver != null)
                TkListRow(
                  title: 'Where linked suppliers deliver',
                  titleLines: 3,
                  sub: address.isEmpty ? 'No address: you pick orders up' : [address, if (phone.isNotEmpty) 'the rider calls $phone'].join(' · '),
                  subLines: 24,
                  icon: 'b-truck',
                  chevron: false,
                  merge: false,
                  trailing: under ? null : deliverAct,
                  foot: foot(deliverAct),
                ),
              if (_offer case final o?)
                TkListRow(
                  title: 'Save this place for next time?',
                  titleLines: 3,
                  sub: 'As @${o.name}, among your saved places',
                  subLines: 3,
                  icon: 'b-pin',
                  chevron: false,
                  merge: false,
                  trailing: TkSmallButton(label: 'Save', semantics: 'Save this place as @${o.name}', primary: true, onPressed: _busy ? null : () => _savePlace(o)),
                ),
            ],
          ),
      ],
    );
  }

  Future<void> _changeLimit() async {
    final done = await showTkOpenSheet<bool>(context, (_) => _LimitSheet(auth: _auth, now: _limit));
    if (done != true || !mounted) return;
    showTkToast(context, 'Saved');
    await _load();
  }

  Future<void> _changeDeliver() async {
    final was = _str(_deliver?['address']);
    final got = await showTkOpenSheet<({String address, String phone, String? picked})>(
      context,
      (_) => _DeliverSheet(auth: _auth, address: was, phone: _str(_deliver?['phone'])),
    );
    if (got == null || !mounted) return;
    setState(() {
      _deliver = {'address': got.address, 'phone': got.phone};
      // Only its number changed: the place offered stays, with the new number.
      final o = _offer;
      _offer = _offerFor(got.address, got.phone, was, got.picked) ?? (o != null && o.address == got.address ? (address: o.address, phone: got.phone, title: o.title, name: o.name) : null);
    });
    showTkToast(context, 'Saved');
  }

  /// A supplier: their letters, how orders reach them and what is open,
  /// what you owe them, On Taskiem when linked; pressed, what can be done.
  Widget _supplier(Map<String, dynamic> s) {
    final look = TkLook.of(context);
    final name = _str(s['name']);
    final owed = _owed(s);
    final linked = _str(s['link_id']).isNotEmpty;
    return TkListRow(
      title: name,
      titleLines: 2,
      letters: name,
      sub: [_str(s['phone']), if (!linked) reachedLine(s), _openOrders(s)].where((x) => x.isNotEmpty).join(' · '),
      subLines: 3,
      amountKobo: owed > 0 ? owed : null,
      status: linked ? 'On Taskiem' : null,
      statusAccent: (fill: look.lime, ink: look.accent),
      semanticsLabel: owed > 0 ? '$name, you owe ${naira(owed)}' : name,
      onTap: _retired ? null : () => _menu(s),
    );
  }

  /// A supplier's sheet: who they are, what you owe them, and what can be
  /// done.
  Future<void> _menu(Map<String, dynamic> s) async {
    final name = _str(s['name']);
    final link = _str(s['link_id']);
    final pick = await showTkOpenSheet<String>(context, (_) => _SupplierSheet(supplier: s, owed: _owed(s), known: _str(s['link_id']).isEmpty || _billsKnown == true, reading: _billsKnown == null));
    if (!mounted || pick == null) return;
    switch (pick) {
      case 'change':
        await _edit(s);
      case 'items':
        await _push(context, SupplierItemsPage(auth: _auth, supplierId: _str(s['id']), name: name, link: link));
      case 'prices':
        final open = Openers.orderFrom;
        if (open == null) return showComingSoon(context);
        open(context, link, name);
      case 'statement':
        openStatement(context, _auth, link);
      case 'link':
        await _link(s);
      case 'invite':
        await _run(() => _auth.transport.send('POST', '/v1/stock/suppliers/${Uri.encodeComponent(_str(s['id']))}/invite', body: const {}), 'Link sent to $name');
      case 'retire':
        final yes = await askSure(context, title: 'Retire $name?', body: 'Their orders stay, and you can add them again. Items you buy from them need another supplier.', ok: 'Retire', cancel: 'Keep them', danger: true, face: name);
        if (!yes) return;
        await _run(() => _auth.transport.send('POST', '/v1/stock/suppliers/${Uri.encodeComponent(_str(s['id']))}/retire', body: const {}), '$name retired');
    }
  }

  Future<void> _edit(Map<String, dynamic>? s) async {
    var items = const <Map<String, dynamic>>[];
    if (s == null) {
      try {
        final v = (await _auth.transport.send('GET', '/v1/stock') as Map).cast<String, dynamic>();
        if (v['keeps_stock'] == true) items = _maps(v['items']);
      } on Object {
        // No items to choose: the supplier is added without them.
      }
    }
    if (!mounted) return;
    final said = await showTkOpenSheet<String>(context, (_) => _SupplierForm(auth: _auth, supplier: s, items: items));
    if (said == null || !mounted) return;
    showTkToast(context, said);
    if (_retired) setState(() => _retired = false);
    await _load();
  }

  Future<void> _link(Map<String, dynamic> s) async {
    List<Map<String, dynamic>> linked;
    try {
      final r = (await _auth.transport.send('GET', '/v1/links') as Map).cast<String, dynamic>();
      linked = _maps(r['links']).where((l) => l['state'] == 'active' && (l['role'] == 'supplier' || l['role'] == 'both')).toList();
    } on ApiError catch (e) {
      // Links not available on this Taskiem: none. Any other failure is said.
      if (e.status != 503) {
        if (mounted) showTkToast(context, e.message, error: true);
        return;
      }
      linked = const [];
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      return;
    }
    if (!mounted) return;
    final name = _str(s['name']);
    final was = _str(s['link_id']);
    if (linked.isEmpty) {
      final can = Openers.findBusiness != null;
      final find = await showTkOpenSheet<bool>(
        context,
        (ctx) => TkFormSheet(
          title: '$name on Taskiem',
          fit: true,
          action: can ? 'Find them' : 'OK',
          onAction: () => Navigator.of(ctx).pop(can),
          second: can ? 'Not now' : null,
          secondUnder: true,
          onSecond: () => Navigator.of(ctx).pop(),
          children: [TkSheetWords('You are not linked with a business that supplies you yet. Find them, then say here which business $name is.')],
        ),
      );
      if (find == true && mounted) Openers.findBusiness!(context);
      return;
    }
    final pick = await pickOneOf(
      context,
      title: 'Which business is $name?',
      value: was,
      open: true,
      choices: [('', 'Not on Taskiem', 'Orders go by message'), for (final l in linked) (_str(l['id']), _str(l['name']), '')],
    );
    if (pick == null || pick == was) return;
    await _run(() => _auth.transport.send('PUT', '/v1/stock/suppliers/${Uri.encodeComponent(_str(s['id']))}/link', body: {'link_id': pick.isEmpty ? null : pick}), 'Saved');
  }
}

String _openOrders(Map<String, dynamic> s) => switch (_int(s['open'])) {
  0 => '',
  1 => '1 open order',
  final n => '$n open orders',
};

/// One supplier: who they are and how orders reach them, what you owe them,
/// and what can be done. Pops with what was picked.
class _SupplierSheet extends StatelessWidget {
  const _SupplierSheet({required this.supplier, required this.owed, required this.known, required this.reading});

  /// What is owed could be read (a linked supplier's bills).
  final bool known;

  /// Still being read, not failed.
  final bool reading;
  final Map<String, dynamic> supplier;
  final int owed;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final s = supplier;
    final name = _str(s['name']);
    final linked = _str(s['link_id']).isNotEmpty;
    final phone = _str(s['phone']);
    final open = _openOrders(s);
    final quiet = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    void pick(String v) => Navigator.of(context).pop(v);
    Widget row(String id, String title, String icon, [String sub = '']) => TkListRow(
      title: title,
      sub: sub,
      subLines: 4,
      icon: icon,
      trailing: TkIcon('chevron', size: 20, color: t.muted),
      onTap: () => pick(id),
    );
    return TkSheet(
      title: name,
      head: false,
      fit: true,
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const SizedBox(width: 44),
                Expanded(
                  child: ExcludeSemantics(
                    child: Center(child: Padding(padding: const EdgeInsets.only(top: 6), child: TkFace(tkInitials(name), size: 64, name: name))),
                  ),
                ),
                TkHeadButton(icon: 'close', label: 'Close', onTap: () => Navigator.of(context).pop()),
              ],
            ),
            const SizedBox(height: 12),
            Semantics(header: true, child: Text(name, textAlign: TextAlign.center, style: tkOpenType(name, size: 24, lineHeight: 1.2, color: t.text))),
            const SizedBox(height: 4),
            Text.rich(
              TextSpan(
                children: [
                  linked ? TextSpan(text: 'On Taskiem', style: tkStandOut(look.accent)) : TextSpan(text: reachedLine(s)),
                  if (phone.isNotEmpty) TextSpan(text: ' · $phone'),
                ],
              ),
              textAlign: TextAlign.center,
              style: quiet,
            ),
            const SizedBox(height: 16),
            MergeSemantics(
              child: Column(
                children: [
                  Text(owed > 0 ? 'You owe' : (known ? 'You owe them nothing' : (reading ? 'What you owe them is still loading' : 'What you owe them could not be read')), textAlign: TextAlign.center, style: quiet),
                  if (owed > 0) FittedBox(fit: BoxFit.scaleDown, child: Text(naira(owed), maxLines: 1, style: tkOpenFigure(size: 38, color: t.text))),
                ],
              ),
            ),
            if (open.isNotEmpty) Text(open, textAlign: TextAlign.center, style: quiet),
            const SizedBox(height: 12),
            TkPanel(
              inset: 56,
              children: [
                row('items', 'What you buy from them', 'b-box', 'How each of their items is treated'),
                if (linked) row('prices', 'Prices', 'b-tag'),
                if (linked && s['unconnected'] != true) row('statement', 'Statement', 'b-receipt'),
                row('link', 'On Taskiem', 'b-store', linked ? 'Which business they are' : 'Say which business they are'),
                if (s['reached'] == 'sms') row('invite', 'Send the link again', 'b-send', 'By SMS; one tap, and orders reach them on WhatsApp'),
              ],
            ),
          ],
        ),
      ),
      footer: Row(
        children: [
          Expanded(child: TkGhostButton(label: 'Change', onTap: () => pick('change'))),
          Expanded(child: TkGhostButton(label: 'Retire', danger: true, onTap: () => pick('retire'))),
        ],
      ),
    );
  }
}

/// The amount an order needs a second person above. Pops true once saved.
class _LimitSheet extends StatefulWidget {
  const _LimitSheet({required this.auth, required this.now});
  final Auth auth;
  final int? now;

  @override
  State<_LimitSheet> createState() => _LimitSheetState();
}

class _LimitSheetState extends State<_LimitSheet> with TkSending {
  late final String _was = widget.now == null ? '' : feeTyped(widget.now!);
  late final _box = TextEditingController(text: _was)..addListener(() => setState(() {}));

  @override
  void dispose() {
    _box.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final typed = _box.text.trim();
    final kobo = typed.isEmpty ? null : feeKobo(typed);
    final bad = typed.isNotEmpty && kobo == null;
    return TkFormSheet(
      title: 'Approving orders',
      fit: true,
      action: busy ? 'Saving…' : 'Save the limit',
      onAction: busy || bad || typed == _was
          ? null
          : () => sending(() async {
              await widget.auth.transport.send('PUT', '/v1/stock/settings', body: {'purchase_limit_kobo': kobo});
              return true;
            }),
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        const TkSheetWords('An order above this amount is sent by another owner or admin, not the person who drafted it. Leave it empty and whoever drafts an order sends it.'),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'A second person sends orders above',
              error: bad ? 'Enter an amount, like 500000.' : null,
              child: TkTextBox(controller: _box, money: true, prefix: '₦', figure: 31, hint: '500000', autofocus: true),
            ),
          ],
        ),
        if (error != null) TkWrong(error!),
      ],
    );
  }
}

/// Where linked suppliers deliver: typed, or a saved place. Pops with it
/// once saved, and the address a saved place filled ([picked]: no offer to
/// save it again).
class _DeliverSheet extends StatefulWidget {
  const _DeliverSheet({required this.auth, required this.address, required this.phone});
  final Auth auth;
  final String address, phone;

  @override
  State<_DeliverSheet> createState() => _DeliverSheetState();
}

class _DeliverSheetState extends State<_DeliverSheet> with TkSending {
  late final _address = TextEditingController(text: widget.address)..addListener(() => setState(() {}));
  late final _phone = TextEditingController(text: widget.phone)..addListener(() => setState(() {}));

  /// The Saved list is read and picked from: one picker at a time.
  bool _picking = false;
  String? _picked;

  @override
  void dispose() {
    _address.dispose();
    _phone.dispose();
    super.dispose();
  }

  /// A saved place (saved objects S2): its line, area and landmark (to
  /// the 300 characters an address has), and its phone for the rider when
  /// it has one; else the number there stays, the business's own.
  Future<void> _fromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final x = await pickSavedPlace(context, widget.auth);
      if (x == null || !mounted) return;
      setState(() {
        if (x.address.isNotEmpty) _address.text = x.address;
        if (x.phone.isNotEmpty) _phone.text = x.phone;
        _picked = _address.text;
      });
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Where linked suppliers deliver',
    fit: true,
    action: busy ? 'Saving…' : 'Save where they deliver',
    onAction: busy || _picking || (_address.text == widget.address && _phone.text == widget.phone)
        ? null
        : () => sending(() async {
            final body = {'address': _address.text.trim(), 'phone': _phone.text.trim()};
            await widget.auth.transport.send('PUT', '/v1/stock/deliver-to', body: body);
            return (address: body['address']!, phone: body['phone']!, picked: _picked);
          }),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      const TkSheetWords('Orders to suppliers on Taskiem carry it, and their rider brings them here. Leave it empty and you pick orders up.'),
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Address',
            under: TkWordsLine(
                top: 12,
                TkInWords(label: _picking ? 'Loading…' : 'Pick from your saved places', semantics: 'Pick from your saved places', size: 15, flush: true, onTap: _picking || busy ? null : _fromSaved),
            ),
            child: TkTextBox(controller: _address, max: 300, lines: 1, hint: '12 Admiralty Way'),
          ),
          TkKitField(
            label: 'Number the rider calls at the door',
            child: TkTextBox(controller: _phone, phone: true, hint: '0803 123 4567'),
          ),
        ],
      ),
      if (error != null) TkWrong(error!),
    ],
  );
}

/// A supplier added, with the items they supply, or one's name changed.
/// Pops with what to say.
class _SupplierForm extends StatefulWidget {
  const _SupplierForm({required this.auth, this.supplier, this.items = const []});
  final Auth auth;

  /// Null: a new one.
  final Map<String, dynamic>? supplier;
  final List<Map<String, dynamic>> items;

  @override
  State<_SupplierForm> createState() => _SupplierFormState();
}

class _SupplierFormState extends State<_SupplierForm> with TkSending {
  late final _name = TextEditingController(text: _str(widget.supplier?['name']))..addListener(() => setState(() {}));
  late final _phone = TextEditingController()..addListener(() => setState(() {}));
  final _picked = <String>{};
  bool _picking = false;

  @override
  void dispose() {
    _name.dispose();
    _phone.dispose();
    super.dispose();
  }

  Future<void> _savedPhone() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final v = await pickSavedPhone(context, widget.auth);
      if (v != null && mounted) _phone.text = v;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  Future<void> _save() => sending(() async {
    final name = _name.text.trim();
    final s = widget.supplier;
    if (s != null) {
      await widget.auth.transport.send('PATCH', '/v1/stock/suppliers/${Uri.encodeComponent(_str(s['id']))}', body: {'name': name});
      return 'Saved';
    }
    final v = await widget.auth.transport.send('POST', '/v1/stock/suppliers', body: {'name': name, 'phone': _phone.text.trim(), 'items': _picked.toList()});
    return supplierAdded(name, v is Map ? v['supplier'] : null);
  });

  @override
  Widget build(BuildContext context) {
    final s = widget.supplier;
    final adding = s == null;
    final problem = supplierProblem(_name.text, _phone.text, adding);
    // What is wrong is said once something was typed.
    final said = adding && _name.text.isEmpty && _phone.text.isEmpty ? null : problem;
    return TkFormSheet(
      title: adding ? 'Add a supplier' : 'Change ${s['name']}',
      fit: true,
      action: busy ? (adding ? 'Adding…' : 'Saving…') : (adding ? 'Add the supplier' : 'Save'),
      onAction: busy || _picking || problem != null ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Name',
              hint: adding ? null : 'The items naming ${s['name']} take the new name too.',
              child: TkTextBox(controller: _name, max: 80, hint: 'Dangote Depot', autofocus: true),
            ),
            if (adding)
              TkKitField(
                label: 'Mobile number',
                hint: 'They get a link by SMS. One tap, and your orders reach them on WhatsApp.',
                child: TkTextBox(
                  controller: _phone,
                  phone: true,
                  hint: '0803 123 4567',
                  end: SavedButton(semantics: 'Pick a saved phone number', picking: _picking, busy: busy, onPressed: _savedPhone),
                ),
              ),
          ],
        ),
        if (adding && widget.items.isNotEmpty)
          TkSection(
            title: 'What they supply',
            children: [
              for (final it in widget.items)
                () {
                  final id = _str(it['id']);
                  final on = _picked.contains(id);
                  final now = _str(it['supplier']);
                  return Semantics(
                    checked: on,
                    child: TkListRow(
                      title: _str(it['name']),
                      titleLines: 3,
                      sub: [_str(it['unit']), if (now.isNotEmpty) 'now $now'].where((x) => x.isNotEmpty).join(' · '),
                      leading: _art(_str(it['name'])),
                      chevron: false,
                      trailing: TkRoundTick(on),
                      onTap: () => setState(() => on ? _picked.remove(id) : _picked.add(id)),
                    ),
                  );
                }(),
            ],
          ),
        if (error != null || said != null) TkWrong(error ?? said!),
      ],
    );
  }
}
