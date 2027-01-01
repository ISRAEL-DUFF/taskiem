// Paying for an order as soon as the seller accepts it (docs/spec/
// business-links.md, "Paying for an order now"; drawn 28 December 2026; the
// web's pages/OrderPay.tsx): the choice on the order's review, the pay
// sheet the chat opens when the order is accepted, whose ways are its
// bill's own (bill_pay_now.dart, pay_transfer.dart), so it is paid once,
// and counted, as any bill is; and how its money stands, in rows on the
// order's page.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkAppLook;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart' show TkListRow, TkPanel, TkSection;
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet;
import '../kit/open_settings.dart' show TkPickRow, showTkPick;
import '../kit/sheet.dart';
import 'bill_pay_now.dart';
import 'bills_page.dart' show openBill;
import 'groups.dart' show askSure;
import 'order_pay_words.dart';
import 'pay_transfer.dart' show BillTransferSource, showTransferSheet;
import 'wallet_page.dart' show readWallet, showAddMoney;
import 'words.dart' show naira, whenWords, wordsNow;

/// How will you pay? on an order's review: Pay now, or Pay later where the
/// seller gives it ([later]); with Pay now alone nothing is asked, only
/// told.
class PayHowPick extends StatelessWidget {
  const PayHowPick({super.key, required this.pay, required this.later, required this.onLater, required this.total, required this.seller, required this.delivery, this.confirming = false});
  final SellerCheckoutPay pay;

  /// One a seller wrote for us, paid as it is confirmed.
  final bool confirming;

  /// Pay later is chosen.
  final bool later;
  final ValueChanged<bool>? onLater;
  final int total;
  final String seller;

  /// Delivery is agreed in the chat (the seller offers no way of its own).
  final bool delivery;

  @override
  Widget build(BuildContext context) {
    final l = pay.later;
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    final words = payWords(later: later && l != null, choice: l != null, delivery: delivery);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (l != null) ...[
          TkSection(
            title: 'How will you pay?',
            inset: 12,
            children: [
              TkPickRow(title: 'Pay now', sub: confirming ? payConfirmHint : payNowHint, on: !later, ring: true, onTap: onLater == null ? null : () => onLater!(false)),
              TkPickRow(title: 'Pay later', sub: payLaterHint(l, total, seller), on: later, ring: true, onTap: onLater == null ? null : () => onLater!(true)),
            ],
          ),
          const SizedBox(height: 14),
        ],
        // The words turn over as the choice does.
        AnimatedSize(
          duration: still ? Duration.zero : const Duration(milliseconds: 220),
          curve: Curves.easeOutCubic,
          alignment: Alignment.topCenter,
          child: AnimatedSwitcher(
            duration: still ? Duration.zero : const Duration(milliseconds: 220),
            layoutBuilder: (now, before) => Stack(alignment: Alignment.topLeft, children: [...before, ?now]),
            child: SizedBox(key: ValueKey(words), width: double.infinity, child: TkQuiet(words)),
          ),
        ),
      ],
    );
  }
}

/// How an order is paid, asked in a sheet as it is sent, or, with
/// [confirming], as one a seller wrote for us is confirmed: true later,
/// false now; null, closed. [later], the one chosen now.
Future<bool?> askHowToPay(BuildContext context, {required String title, required String sub, required PurchaseOrderPayWays ways, required int total, required String seller, bool later = false, bool confirming = false}) => showTkPick<bool>(
  context,
  title: title,
  sub: sub,
  foot: payWords(later: false, choice: true, delivery: false),
  ring: true,
  value: later,
  choices: [(false, 'Pay now', confirming ? payConfirmHint : payNowHint), (true, 'Pay later', payLaterHint(waysLater(ways)!, total, seller))],
);

/// How an order a seller wrote for us is paid, on its page as it is
/// confirmed: the choice where the seller lets us pay later, else told
/// ([pays], the person may pay for it).
class ConfirmPays extends StatelessWidget {
  const ConfirmPays({super.key, required this.ways, required this.later, required this.onLater, required this.total, required this.seller, required this.pays});
  final PurchaseOrderPayWays ways;
  final bool later;
  final ValueChanged<bool>? onLater;
  final int total;
  final String seller;
  final bool pays;

  @override
  Widget build(BuildContext context) {
    final l = waysLater(ways);
    if (ways.now && l != null) return PayHowPick(pay: SellerCheckoutPay(now: true, later: l), later: later, onLater: onLater, total: total, seller: seller, delivery: false, confirming: true);
    if (!ways.now && l == null) return const SizedBox.shrink();
    return TkSection(
      title: 'Payment',
      children: [
        TkListRow(
          title: ways.now ? (pays ? 'You pay as you confirm' : 'Paid as you confirm') : 'You pay ${laterIn(l!.termsDays)}',
          sub: ways.now
              ? '${pays ? 'By wallet or transfer.' : 'Someone who can pay is asked to.'} An order not paid in a day cancels itself, and nobody owes anything.'
              : payLaterHint(l!, total, seller),
          titleLines: 3,
          subLines: 5,
          icon: 'b-wallet',
          chevron: false,
        ),
      ],
    );
  }
}

/// Whether [p], a seller's order for us, is paid as it is confirmed, with
/// [later] chosen or not, and by this person.
bool paysOnConfirm(Auth auth, Map<String, dynamic> p, {required bool later}) {
  final w = waysOf(p);
  return w != null && w.now && !(w.later != null && later) && auth.can('invoice.manage');
}

/// What confirming a seller's order sends of how it is paid; nothing where
/// it is not known.
Map<String, String> confirmPay(Map<String, dynamic> p, {required bool later}) {
  final w = waysOf(p);
  if (w == null || (!w.now && w.later == null)) return const {};
  return {'pay': !w.now || (w.later != null && later) ? 'later' : 'now'};
}

/// The words once a seller's order is confirmed: who pays for it, where it
/// is not this person.
String confirmedWords(Auth auth, Map<String, dynamic> now) =>
    orderToBePaid(now) && !auth.can('invoice.manage') ? 'Confirmed. Someone who can pay is asked to' : 'Confirmed, and ${now['supplier'] ?? 'the supplier'} is told';

/// Confirms, from its slip in the chat, an order the seller wrote for us,
/// each line kept as it was the last time (or as suggested; its page
/// changes that), then the ways to pay it. True once it is confirmed, or
/// was answered already.
Future<bool> confirmQuote(
  BuildContext context, {
  required Auth auth,
  required String id,
  DateTime Function() now = DateTime.now,
  bool sound = true,
  Future<void> Function(String bill)? onTransfer,
  void Function(String bill, PayBillNowResponse r)? onPaid,
}) async {
  try {
    final p = await readPurchase(auth, id);
    if (!context.mounted) return false;
    final ref = p['reference'] as String? ?? '', seller = p['supplier'] as String? ?? '', total = (p['total_kobo'] as num?)?.toInt() ?? 0;
    if (p['status'] != 'drafted' || p['seller_status'] != 'proposed') {
      showTkToast(context, '$ref is answered already.');
      return true;
    }
    final w = waysOf(p);
    var later = false;
    if (w != null && w.now && w.later != null) {
      final pick = await askHowToPay(context, title: 'Confirm $ref', sub: '${naira(total)} to $seller', ways: w, total: total, seller: seller, later: w.default_ == 'later', confirming: true);
      if (pick == null) return false;
      later = pick;
    } else if (!paysOnConfirm(auth, p, later: false)) {
      // Paying asks for itself; with nothing to pay here, this does.
      final how = w == null || (!w.now && w.later == null)
          ? '$seller is told.'
          : w.now
          ? 'Someone who can pay is asked to. An order not paid in a day cancels itself.'
          : 'You pay ${laterIn(w.later!.termsDays)}.';
      if (!await askSure(context, title: 'Confirm $ref?', body: '${naira(total)} to $seller. $how', ok: 'Confirm', cancel: 'Not now', icon: 'b-box')) return false;
    }
    final out = await auth.transport.send('POST', '/v1/stock/purchases/${Uri.encodeComponent(p['id'] as String? ?? id)}/confirm-proposed', body: confirmPay(p, later: later));
    final done = ((out as Map)['purchase'] as Map).cast<String, dynamic>();
    if (!context.mounted) return true;
    await payConfirmed(context, auth: auth, purchase: done, now: now, sound: sound, onTransfer: onTransfer, onPaid: onPaid);
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return false;
  }
}

/// A seller's order just confirmed: the ways to pay it where it is this
/// person's to pay, else said done. True once something was paid, or is on
/// its way.
Future<bool> payConfirmed(
  BuildContext context, {
  required Auth auth,
  required Map<String, dynamic> purchase,
  DateTime Function() now = DateTime.now,
  bool sound = true,
  Future<void> Function(String bill)? onTransfer,
  void Function(String bill, PayBillNowResponse r)? onPaid,
}) async {
  if (!orderToBePaid(purchase) || !auth.can('invoice.manage')) {
    showTkToast(context, confirmedWords(auth, purchase));
    return false;
  }
  final o = orderToPay(purchase);
  return payOrder(context, auth: auth, order: o, now: now, sound: sound, onTransfer: onTransfer, onPaid: onPaid, sub: 'You confirmed ${o.reference} with ${o.seller}');
}

/// What is being paid: our order, and its bill once it is with us.
typedef OrderToPay = ({String id, String reference, String seller, int kobo, DateTime? by, String? bill});

/// [OrderToPay] of an order to a supplier, as read.
OrderToPay orderToPay(Map<String, dynamic> p) {
  final pay = payOf(p);
  return (
    id: p['id'] as String? ?? '',
    reference: p['reference'] as String? ?? '',
    seller: p['supplier'] as String? ?? '',
    kobo: (p['total_kobo'] as num?)?.toInt() ?? 0,
    by: pay?.by,
    bill: pay?.bill,
  );
}

/// One of our orders to a supplier, read again.
Future<Map<String, dynamic>> readPurchase(Auth auth, String id) async =>
    ((await auth.transport.send('GET', '/v1/stock/purchases/${Uri.encodeComponent(id)}') as Map)['purchase'] as Map).cast<String, dynamic>();

/// The order needs no paying any more, and why, in words.
class OrderPayOver implements Exception {
  const OrderPayOver(this.words);
  final String words;
}

String _payErrorWords(Object e) => e is OrderPayOver ? e.words : errorWords(e);

/// The bill of an order, as given, else read off the order, asked again for
/// a few seconds while the seller's side is still making it ([wanted] says
/// whether anyone still waits); null when it has not come. One paid or
/// cancelled meanwhile says so ([OrderPayOver]).
Future<String?> orderBill(Auth auth, OrderToPay o, {bool Function()? wanted}) async {
  if ((o.bill ?? '').isNotEmpty) return o.bill;
  for (var i = 0; i < 6; i++) {
    if (i > 0) await Future<void>.delayed(const Duration(milliseconds: 1500));
    if (wanted != null && !wanted()) return null;
    try {
      final p = await readPurchase(auth, o.id);
      final pay = payOf(p);
      if ((pay?.bill ?? '').isNotEmpty) return pay!.bill;
      if (!orderToBePaid(p)) throw OrderPayOver(pay?.paidAt != null ? '${o.reference} is paid.' : cancelledUnpaid(o.reference));
    } on Offline {
      rethrow;
    } on OrderPayOver {
      rethrow;
    } on Object {
      // Asked again.
    }
  }
  return null;
}

/// Whether [b] can be paid [way] now: still to pay, no payment of it under
/// way, and a way the seller has.
bool _canPayBy(Bill b, String way) {
  final ways = b.waysToPay ?? const <String>[];
  return b.status != 'void' && b.status != 'paid' && b.dueKobo > 0 && b.pending == null && (way == 'wallet' ? ways.contains('wallet_now') || ways.contains('wallet_approval') : ways.contains(way));
}

/// Pays for an accepted order: the ways in a sheet, then the one chosen.
/// [start], the way pressed on the order's slip, goes straight to it where
/// the bill can be paid so now. In a chat the transfer's number comes in as
/// its own slip ([onTransfer]); anywhere else it opens in a sheet. [onPaid]
/// is told what the wallet's payment answered. True once something was done.
Future<bool> payOrder(
  BuildContext context, {
  required Auth auth,
  required OrderToPay order,
  String? start,
  DateTime Function() now = DateTime.now,
  bool sound = true,
  Future<void> Function(String bill)? onTransfer,
  void Function(String bill, PayBillNowResponse r)? onPaid,
  String? sub,
}) async {
  ({String way, Bill bill})? pick;
  var choose = start == null;
  if (start != null) {
    try {
      final id = await orderBill(auth, order, wanted: () => context.mounted);
      if (id != null) {
        final b = await auth.api.getBill(id: id);
        if (_canPayBy(b, start)) {
          pick = (way: start, bill: b);
        } else {
          // Not a way of theirs, or it needs no paying any more: the sheet
          // says so, with the ways there are.
          choose = true;
        }
      }
      if (id == null && context.mounted) showTkToast(context, billNotHere, error: true);
    } on Object catch (e) {
      if (context.mounted) showTkToast(context, _payErrorWords(e), error: true);
    }
  }
  if (choose && context.mounted) {
    pick = await showTkSheet<({String way, Bill bill})>(context, (_) => TkAppLook(child: TkOpen(child: OrderPaySheet(auth: auth, order: order, now: now, sub: sub))));
  }
  if (pick == null || !context.mounted) return false;
  final b = pick.bill;
  switch (pick.way) {
    case 'wallet':
      final r = await payBillFromWallet(context, auth: auth, bill: b.id);
      if (r == null) return false;
      onPaid?.call(b.id, r);
      return true;
    case 'transfer':
      if (onTransfer != null) {
        await onTransfer(b.id);
      } else {
        await showTransferSheet(context, source: BillTransferSource(auth, b.id, number: b.reference), title: 'Pay ${order.seller}', now: now, sound: sound);
      }
      return true;
    case 'checkout':
      await openOrSay(context, () => openInBrowser(Uri.parse(b.payLink ?? '')), '${order.seller}’s checkout could not be opened.');
      return true;
    case 'bill':
      openBill(context, auth, b.id);
  }
  return false;
}

/// The seller's side is still making the bill, or it cannot be read.
const billNotHere = 'We can’t open this payment just now. Try again in a moment.';

/// Pay ₦56,000, as soon as they accept: from the wallet or by transfer.
/// Closes with the way chosen and the bill.
class OrderPaySheet extends StatefulWidget {
  const OrderPaySheet({super.key, required this.auth, required this.order, this.now = DateTime.now, this.sub});

  /// Under the title: what became of the order; else that it is accepted.
  final String? sub;
  final Auth auth;
  final OrderToPay order;
  final DateTime Function() now;

  @override
  State<OrderPaySheet> createState() => _OrderPaySheetState();
}

class _OrderPaySheetState extends State<OrderPaySheet> {
  Bill? _bill;
  int? _balance;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_read());
  }

  Future<void> _read() async {
    try {
      final id = await orderBill(widget.auth, widget.order, wanted: () => mounted);
      if (!mounted) return;
      if (id == null) return setState(() => _error = billNotHere);
      final b = await widget.auth.api.getBill(id: id);
      int? balance;
      // With the ways, so the line under Pay from wallet does not change.
      if ((b.waysToPay ?? const []).contains('wallet_now')) {
        try {
          final v = (await widget.auth.api.getPayBalance()).availableKobo;
          balance = v is num ? v.toInt() : null;
        } on Object {
          // Shown without it.
        }
      }
      if (mounted) setState(() => (_bill = b, _balance = balance, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = _payErrorWords(e));
    }
  }

  void _pick(String way) => Navigator.of(context).pop((way: way, bill: _bill!));

  List<Widget> _ways(Bill b) {
    final o = widget.order;
    final ways = b.waysToPay ?? const <String>[];
    final now = ways.contains('wallet_now'), asks = !now && ways.contains('wallet_approval');
    final route = b.payNow;
    final fee = route?.route == 'bank' ? 'A small bank fee' : 'Free';
    final who = route?.approvers ?? const <String>[];
    final names = approversWords(who);
    final from = asks
        ? '${names[0].toUpperCase()}${names.substring(1)} ${who.length > 1 ? 'approve' : 'approves'} it'
        : _balance == null
        ? fee
        : '${naira(_balance!)} in it · ${_balance! < b.dueKobo ? 'not enough' : fee}';
    final pending = b.pending;
    if (b.status == 'void') return [TkQuiet(cancelledUnpaid(o.reference))];
    if (b.status == 'paid' || b.dueKobo <= 0) return [TkQuiet('${o.reference} is paid.')];
    if (pending != null) {
      return [
        TkQuiet(switch (pending.state) {
          'approval' => sentToApprove(pending.approvers ?? const []),
          'setup_approval' => waitingToTurnOn(pending.approvers ?? const []),
          _ => 'Paying… ${o.reference} turns Paid when it lands.',
        }),
      ];
    }
    final rows = [
      if (now || asks) TkListRow(title: asks ? 'Ask to pay from wallet' : 'Pay from wallet', sub: from, subLines: 3, icon: 'b-wallet', trailing: const TkGoes(), onTap: () => _pick('wallet')),
      if (ways.contains('transfer')) TkListRow(title: 'Pay by transfer', sub: 'An account number for this order', subLines: 3, icon: 'b-bank', trailing: const TkGoes(), onTap: () => _pick('transfer')),
      if (!ways.contains('transfer') && ways.contains('checkout')) TkListRow(title: 'Pay on their checkout', sub: 'By card, on their own page', subLines: 3, icon: 'b-card', trailing: const TkGoes(), onTap: () => _pick('checkout')),
    ];
    return [
      if (rows.isNotEmpty)
        TkPanel(inset: 56, children: rows)
      else ...[
        TkQuiet('There is no way to pay ${o.seller} on Taskiem yet. Agree in the chat how to pay: they mark it paid.'),
        const SizedBox(height: 6),
        TkPanel(inset: 56, children: [TkListRow(title: 'See the bill', sub: b.reference, icon: 'b-receipt', trailing: const TkGoes(), onTap: () => _pick('bill'))]),
      ],
      const SizedBox(height: 14),
      TkQuiet(payByLine(o.by ?? b.payBy, widget.now())),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final o = widget.order;
    final b = _bill;
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    return TkSheet(
      title: 'Pay ${naira(b != null && b.dueKobo > 0 ? b.dueKobo : o.kobo)}',
      sub: widget.sub ?? '${o.seller} accepted your order',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 20),
        children: [
          // It grows as the ways come, rather than jump.
          AnimatedSize(
            duration: still ? Duration.zero : const Duration(milliseconds: 240),
            curve: Curves.easeOutCubic,
            alignment: Alignment.topCenter,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: b != null
                  ? _ways(b)
                  : _error != null
                  ? [Semantics(liveRegion: true, child: TkQuiet(_error!))]
                  : const [TkLoading(rows: 2, label: 'Loading the ways to pay…')],
            ),
          ),
        ],
      ),
    );
  }
}

/// How an order's money stands, in rows on its page: paid and how, the
/// money going back, and, on the buyer's side, its bill, kept in Bills. On
/// the seller's, what a refund waits for: Add money, Mark it sent.
class OrderPayRows extends StatefulWidget {
  const OrderPayRows({super.key, required this.auth, required this.order, required this.seller, this.now = wordsNow, this.onDone});
  final Auth auth;

  /// A purchase, or a trade order when [seller].
  final Map<String, dynamic> order;
  final bool seller;
  final DateTime Function() now;

  /// Something changed here: read the order again.
  final VoidCallback? onDone;

  /// Whether there is anything to show.
  static bool has(Map<String, dynamic> order, {required bool seller}) {
    final p = payOf(order);
    return refundOf(order) != null || p != null && (p.paidAt != null || (!seller && (p.bill ?? '').isNotEmpty));
  }

  @override
  State<OrderPayRows> createState() => _OrderPayRowsState();
}

class _OrderPayRowsState extends State<OrderPayRows> {
  bool _busy = false;

  String _str(String k) => widget.order[k] as String? ?? '';

  Future<void> _addMoney() async {
    setState(() => _busy = true);
    await addMoneyForRefund(context, widget.auth);
    if (mounted) setState(() => _busy = false);
    widget.onDone?.call();
  }

  Future<void> _sent() async {
    setState(() => _busy = true);
    final done = await markRefundSent(context, widget.auth, order: _str('id'), reference: _str('reference'), buyer: _str('buyer_name'), orderReference: _str('order_reference'));
    if (mounted) setState(() => _busy = false);
    if (done) widget.onDone?.call();
  }

  @override
  Widget build(BuildContext context) {
    final p = payOf(widget.order);
    if (!OrderPayRows.has(widget.order, seller: widget.seller)) return const SizedBox.shrink();
    final seller = widget.seller;
    final now = widget.now();
    final r = refundOf(widget.order);
    final how = p == null ? '' : paidHowWords(p, seller: seller);
    final may = widget.auth.can('storefront.manage');
    // What did not come goes back, and the rest of the bill stays paid;
    // nothing came, and it is cancelled.
    final gone = (r != null && (r.missing != true || r.amountKobo >= ((widget.order['total_kobo'] as num?)?.toInt() ?? 0))) || p?.unpaid == true || _str('status') == 'cancelled';
    return TkPanel(
      inset: 56,
      children: [
        if (p?.paidAt != null) TkListRow(title: how.isEmpty ? 'Paid' : 'Paid $how', titleLines: 2, sub: whenWords(p!.paidAt!, now), icon: 'b-check-ring', chevron: false),
        if (r != null)
          TkListRow(title: r.status == 'sent' ? 'Refunded' : 'Refund', sub: refundLine(r, seller: seller, other: seller ? _str('buyer_name') : _str('supplier'), now: now), subLines: 4, icon: 'b-refund', chevron: false),
        if (seller && r?.status == 'short' && may)
          TkListRow(title: 'Add money', sub: 'To your wallet, by transfer from any bank', subLines: 2, icon: 'b-plus', trailing: const TkGoes(), onTap: _busy ? null : _addMoney),
        if (seller && r?.status == 'by_hand' && may)
          TkListRow(title: 'Mark it sent', sub: 'Once you have sent it back', subLines: 2, icon: 'b-check', trailing: const TkGoes(), onTap: _busy ? null : _sent),
        if (!seller && p != null && (p.bill ?? '').isNotEmpty)
          TkListRow(
            title: 'Bill ${p.billNumber ?? ''}'.trim(),
            sub: '${gone ? 'Cancelled' : p.paidAt != null ? 'Paid' : 'To pay'} · kept in Bills',
            icon: 'b-receipt',
            trailing: const TkGoes(),
            onTap: () => openBill(context, widget.auth, p.bill!),
          ),
      ],
    );
  }
}

/// Add money: the business's wallet number, to transfer to; the refund goes
/// by itself once it holds enough.
Future<void> addMoneyForRefund(BuildContext context, Auth auth) async {
  final w = await readWallet(auth);
  if (context.mounted) await showAddMoney(context, w);
}

/// A refund the seller sends itself (no wallet to wallet way): said sent,
/// once asked. True once the buyer is told.
Future<bool> markRefundSent(BuildContext context, Auth auth, {required String order, required String reference, required String buyer, String orderReference = ''}) async {
  final ask = askRefundSent(reference, buyer);
  if (!await askSure(context, title: ask.title, body: ask.body, ok: ask.ok, icon: 'b-refund') || !context.mounted) return false;
  try {
    var ref = orderReference;
    if (ref.isEmpty) {
      final o = await auth.transport.send('GET', '/v1/trade-orders/${Uri.encodeComponent(order)}') as Map;
      ref = (o['order'] as Map)['order_reference'] as String? ?? '';
    }
    await auth.transport.send('POST', '/v1/storefront/orders/${Uri.encodeComponent(ref)}/refunded', body: const {});
    if (context.mounted) showTkToast(context, '$buyer is told');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return false;
  }
}
