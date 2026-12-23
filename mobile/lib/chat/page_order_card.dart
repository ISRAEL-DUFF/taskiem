// The page order card of the Taskiem chat (web ChatPageOrderCard.tsx,
// lib/pageorder.ts; api/chat_page_order.go): an order from the business's
// page, followed from New to Delivered as the chat reads it (and live, on
// the chat's stream). While new, Decline and Accept decide its "Needs your
// OK" (the alert cards' approval sheet); once accepted, Assign rider gives
// it to a rider (Give to a rider); then the rider's steps and the
// customer's rating. Drawn as the alert cards are.

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show Approval, ChatAlert;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/modal.dart' show showTkToast;
import '../kit/sheet.dart' show showTkSheet;
import '../theme/theme.dart';
import 'alerts.dart' show alertCardLook, alertTile;
import 'approve.dart' show ApproveSheet;
import 'cards.dart' show CardButton, CardPill, CardProgress;
import 'groups.dart' show askSure;
import 'order_pickers.dart' show GiveRiderSheet;
import 'words.dart' show CardTone, deliverySteps, naira, orderSteps;

/// The rider holding the order: name, state, the customer's rating.
typedef PageOrderRider = ({String name, String status, int? rating});

/// A page order card as the chat reads it (kind page_order).
class PageOrderCardData {
  const PageOrderCardData({
    required this.reference,
    this.gone = false,
    this.status = '',
    this.customer = '',
    this.items = '',
    this.fulfilment = '',
    this.zone = '',
    this.totalKobo = 0,
    this.deliveryKobo = 0,
    this.payment = '',
    this.paidBy = '',
    this.paid = false,
    this.approval,
    this.assign = false,
    this.rider,
    this.raw = '',
  });

  final String reference;
  final bool gone;
  final String status;
  final String customer;
  final String items;
  final String fulfilment;
  final String zone;
  final int totalKobo;
  final int deliveryKobo;
  final String payment;
  final String paidBy;
  final bool paid;

  /// Its "Needs your OK", when the person may decide it.
  final Map<String, dynamic>? approval;

  /// It can be given to a rider now.
  final bool assign;
  final PageOrderRider? rider;

  /// The text it was read from: the same text is the same card.
  final String raw;

  bool get delivery => fulfilment == 'delivery';

  @override
  bool operator ==(Object other) => other is PageOrderCardData && other.raw == raw;

  @override
  int get hashCode => raw.hashCode;

  /// pageorder.ts parsePageOrder: null when it cannot be read.
  static PageOrderCardData? parse(String text) {
    try {
      final j = (jsonDecode(text) as Map).cast<String, dynamic>();
      final ref = j['reference'];
      if (ref is! String || ref.isEmpty) return null;
      String str(String k) => j[k] is String ? j[k] as String : '';
      int num_(Object? v) => v is num ? v.toInt() : 0;
      final r = j['rider'];
      return PageOrderCardData(
        reference: ref,
        gone: j['gone'] == true,
        status: str('status'),
        customer: str('customer'),
        items: str('items'),
        fulfilment: str('fulfilment'),
        zone: str('zone'),
        totalKobo: num_(j['total_kobo']),
        deliveryKobo: num_(j['delivery_kobo']),
        payment: str('payment'),
        paidBy: str('paid_by'),
        paid: j['paid'] == true,
        approval: j['approval'] is Map ? (j['approval'] as Map).cast<String, dynamic>() : null,
        assign: j['assign'] == true,
        rider: r is Map && r['name'] is String
            ? (name: r['name'] as String, status: r['status'] is String ? r['status'] as String : 'offered', rating: r['rating'] is num ? (r['rating'] as num).toInt() : null)
            : null,
        raw: text,
      );
    } on Object {
      return null;
    }
  }
}

/// pageorder.ts pageOrderSteps: an order's steps, a pickup's three.
List<String> pageOrderSteps(PageOrderCardData c) => c.delivery ? orderSteps : const ['Placed', 'Accepted', 'Collected'];

const _held = {'accepted', 'picked_up', 'arrived'};

/// pageorder.ts pageOrderState: the pill and the step (none once it ended
/// another way).
({String word, CardTone tone, int? step}) pageOrderState(PageOrderCardData c) {
  final pickup = !c.delivery;
  if (c.status == 'completed' || c.rider?.status == 'delivered') return (word: pickup ? 'Collected' : 'Delivered', tone: CardTone.lime, step: pickup ? 2 : 3);
  if (!pickup && (_held.contains(c.rider?.status) || const {'dispatched', 'on_the_way', 'arrived'}.contains(c.status))) {
    return (word: 'On the way', tone: CardTone.lime, step: 2);
  }
  return switch (c.status) {
    'received' => (word: c.paid ? 'Paid' : 'New', tone: CardTone.lime, step: 0),
    'price_changed' => (word: 'Price changed', tone: CardTone.warn, step: 0),
    'accepted' || 'paid' => (word: 'Accepted', tone: CardTone.lime, step: 1),
    'awaiting_payment' => (word: 'Waiting for payment', tone: CardTone.warn, step: 1),
    'declined' => (word: 'Declined', tone: CardTone.danger, step: null),
    'refund_due' => (word: 'Refund due', tone: CardTone.warn, step: null),
    'refunded' => (word: 'Refunded', tone: CardTone.plain, step: null),
    'cancelled' => (word: 'Cancelled', tone: CardTone.plain, step: null),
    'expired' => (word: 'Expired', tone: CardTone.plain, step: null),
    _ => (word: c.status.isEmpty ? 'Order' : c.status.replaceAll('_', ' '), tone: CardTone.plain, step: null),
  };
}

/// "Chiamaka · 2 Jollof rice, 1 Chicken · delivery to Yaba".
String pageOrderWhat(PageOrderCardData c) {
  final where = c.delivery ? (c.zone.isEmpty ? 'delivery' : 'delivery to ${c.zone}') : (c.fulfilment == 'pickup' ? 'pickup' : '');
  return [c.customer, c.items, where].where((s) => s.isNotEmpty).join(' · ');
}

/// "Paid by transfer · ₦1,500 delivery inside".
String pageOrderPaid(PageOrderCardData c) {
  final how = c.paid
      ? switch (c.paidBy) {
          'card' => 'Paid by card',
          'transfer' => 'Paid by transfer',
          _ => 'Paid',
        }
      : switch (c.payment) {
          'on_delivery' => 'Pays at the door',
          'after_accept' => 'Pays after you accept',
          'at_order' => 'Not paid yet',
          _ => 'No online payment',
        };
  return c.deliveryKobo > 0 ? '$how · ${naira(c.deliveryKobo)} delivery inside' : how;
}

/// The rider's state as the owner reads it.
const riderWords = {'offered': 'Offered', 'accepted': 'Accepted', 'picked_up': 'Picked up', 'arrived': 'At the door', 'delivered': 'Delivered'};

const _riderSteps = ['offered', 'accepted', 'picked_up', 'arrived', 'delivered'];

/// Where a delivery is on [deliverySteps].
int riderStep(PageOrderRider r) => _riderSteps.indexOf(r.status).clamp(0, _riderSteps.length - 1);

/// "Chiamaka rated the delivery 5 of 5".
String ratingLine(PageOrderCardData c) {
  final n = c.rider?.rating;
  if (n == null || n == 0) return '';
  final who = c.customer.isNotEmpty && !c.customer.contains('•') ? c.customer : 'The customer';
  return '$who rated the delivery $n of 5';
}

/// A page order card.
class PageOrderChatCard extends StatefulWidget {
  const PageOrderChatCard({super.key, required this.auth, required this.id, required this.card});
  final Auth auth;

  /// The chat message's id: the card is read again by it after an action.
  final String id;
  final PageOrderCardData card;

  @override
  State<PageOrderChatCard> createState() => _PageOrderChatCardState();
}

class _PageOrderChatCardState extends State<PageOrderChatCard> {
  late PageOrderCardData _now = widget.card;
  bool _busy = false;

  @override
  void didUpdateWidget(PageOrderChatCard old) {
    super.didUpdateWidget(old);
    // The chat read again (or the stream): the order as it stands.
    if (old.card != widget.card) _now = widget.card;
  }

  Future<void> _again() async {
    try {
      final r = await widget.auth.api.taskiemPageOrder(id: widget.id);
      final got = PageOrderCardData.parse(r.message.text);
      if (got != null && mounted) setState(() => _now = got);
    } on Object {
      // The chat reads it again anyway.
    }
  }

  ChatAlert get _asAlert {
    final c = _now;
    final a = c.approval;
    return ChatAlert(
      key: 'page_order:${c.reference}',
      kind: a == null ? 'rider' : 'approval',
      at: DateTime.tryParse(a?['requested_at'] as String? ?? '') ?? DateTime.now(),
      title: 'Order ${c.reference} · ${naira(c.totalKobo)}',
      line: [pageOrderWhat(c), pageOrderPaid(c)].where((s) => s.isNotEmpty).join(' · '),
      reference: c.reference,
      approval: a == null ? null : Approval.fromJson(a),
    );
  }

  Future<void> _decide(String decision) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final done = await showTkSheet<bool>(context, (_) => ApproveSheet(a: _asAlert, decision: decision, auth: widget.auth));
      if (done == true) await _again();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _assign() async {
    if (_busy) return;
    final c = _now;
    setState(() => _busy = true);
    try {
      final said = await showTkSheet<String>(
        context,
        (_) => GiveRiderSheet(
          auth: widget.auth,
          order: {
            'reference': c.reference,
            'customer': {'name': c.customer},
            'zone': c.delivery ? c.zone : '',
            'total_kobo': c.totalKobo,
          },
        ),
      );
      if (said != null && mounted) {
        showTkToast(context, said);
        await _again();
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Cancel on an order the business took and can no longer fulfil (no
  /// way for the customer to pay, out of stock): asked first; the
  /// customer is told, and a payment they made is due back.
  Future<void> _cancel() async {
    if (_busy) return;
    final c = _now;
    final sure = await askSure(
      context,
      title: 'Cancel order ${c.reference}?',
      body: 'The customer is told. If they paid, the money is due back to them, refunded from the order.',
      ok: 'Cancel order',
      danger: true,
      face: c.customer,
      icon: 'b-bag',
      sum: c.totalKobo > 0 ? ('Order total', naira(c.totalKobo)) : null,
      cancel: 'Keep it',
    );
    if (!sure || !mounted) return;
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '/v1/storefront/orders/${Uri.encodeComponent(c.reference)}/cancel', body: const {});
      if (mounted) showTkToast(context, 'Order ${c.reference} cancelled. The customer is told');
      await _again();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = _now;
    final kicker = 'Order · ${c.reference}';
    final may = widget.auth.can('storefront.manage') || widget.auth.can('order.handle');
    final st = pageOrderState(c);
    final what = pageOrderWhat(c);
    final rating = ratingLine(c);
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: c.gone ? kicker : '$kicker, ${st.word}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
          decoration: alertCardLook(t, dark),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(child: _kicker(context, kicker)),
                  if (!c.gone) CardPill(st.word, st.tone),
                ],
              ),
              if (!c.gone) ...[
                const SizedBox(height: 10),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    alertTile(context, 'new_order'),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(naira(c.totalKobo), style: tkText(size: 18, weight: 700, lineHeight: 1.25, color: t.text)),
                          if (what.isNotEmpty) ...[
                            const SizedBox(height: 2),
                            Text(what, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                          ],
                          const SizedBox(height: 2),
                          Text(pageOrderPaid(c), style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                        ],
                      ),
                    ),
                  ],
                ),
                if (st.step case final step?) ...[
                  const SizedBox(height: 12),
                  CardProgress(steps: pageOrderSteps(c), step: step),
                ],
                if (c.rider case final r?) ...[
                  const SizedBox(height: 12),
                  Container(height: 1, color: t.border),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(child: Text(r.name, style: tkText(size: 14, weight: 600, color: t.text))),
                      Text(riderWords[r.status] ?? r.status, style: tkText(size: 13.5, weight: 700, color: t.text)),
                    ],
                  ),
                  const SizedBox(height: 8),
                  CardProgress(steps: deliverySteps, step: riderStep(r)),
                  if (rating.isNotEmpty) ...[
                    const SizedBox(height: 10),
                    Row(
                      children: [
                        TkIcon('star', size: 16, color: t.muted),
                        const SizedBox(width: 6),
                        Expanded(child: Text(rating, style: tkText(size: 13, color: t.muted))),
                      ],
                    ),
                  ],
                ],
                if (may && c.approval != null && c.status == 'received') ...[
                  const SizedBox(height: 12),
                  Row(
                    children: [
                      Expanded(
                        child: CardButton(label: 'Decline', semantics: 'Decline: $kicker', busy: _busy, onTap: () => unawaited(_decide('rejected'))),
                      ),
                      const SizedBox(width: 8),
                      Expanded(
                        child: CardButton(label: 'Accept', semantics: 'Accept: $kicker', primary: true, busy: _busy, onTap: () => unawaited(_decide('approved'))),
                      ),
                    ],
                  ),
                ],
                if (may && c.assign && c.rider == null) ...[
                  const SizedBox(height: 12),
                  CardButton(label: 'Assign rider', semantics: 'Assign rider: $kicker', primary: true, busy: _busy, onTap: () => unawaited(_assign())),
                ],
                // Taken, not yet with a rider: the business can still let it
                // go (no way to pay, out of stock), never left stuck.
                if (may && c.rider == null && const {'accepted', 'awaiting_payment', 'paid', 'price_changed'}.contains(c.status)) ...[
                  const SizedBox(height: 8),
                  CardButton(label: 'Cancel order', semantics: 'Cancel order: $kicker', busy: _busy, onTap: () => unawaited(_cancel())),
                ],
              ],
            ],
          ),
        ),
      ),
    );
  }
}

Widget _kicker(BuildContext context, String words) {
  final t = TkTheme.tokens(context);
  return Text(words, semanticsLabel: words, style: tkText(size: 13, weight: 600, color: t.muted));
}
