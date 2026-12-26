// The order card of the Taskiem chat (web ChatPageOrderCard.tsx,
// lib/pageorder.ts; api/chat_page_order.go, api/order_finish.go): one card
// an order, changing in place as the order moves, asking only what comes
// next (the drawing "One order card"). For delivery: Give to a rider, or
// I'll deliver it myself; while a rider was asked or has it, who and how
// far, with nothing to press; Delivered only once it is out. For pickup:
// It's ready, then They've collected it. A business with no riders is
// asked to deliver it itself, with Add a rider under it. While new,
// Decline and Accept decide its "Needs your OK".

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show Approval, ChatAlert;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show callPhone;
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart' show TkPress, TkTextButton;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show TkRoute, tkInitials;
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/sheet.dart' show showTkSheet;
import '../kit/tap_area.dart' show TapArea;
import '../theme/theme.dart';
import 'alerts.dart' show alertCardLook;
import 'approve.dart' show ApproveSheet;
import 'book_sheet.dart' show lagosTime;
import 'cards.dart' show CardButton, CardLineRow, CardPill, CardProgress;
import 'groups.dart' show askSure, pickAction;
import 'order_pickers.dart' show GiveRiderSheet;
import 'pickup_address.dart' show askPickupAddress;
import 'riders_page.dart' show openRiders;
import 'storefront_orders_page.dart' show StorefrontOrderPage, isMasked;
import 'words.dart' show CardTone, naira;

/// The rider asked, or holding the order: name, state, the customer's
/// rating, their number while they have it, when an offer runs out, when
/// it was picked up and delivered, and their pay for it.
class PageOrderRider {
  const PageOrderRider({
    required this.name,
    this.status = 'offered',
    this.rating,
    this.phone = '',
    this.expiresAt,
    this.pickedUpAt = '',
    this.deliveredAt = '',
    this.feeKobo = 0,
    this.feePaid = '',
  });
  final String name;
  final String status;
  final int? rating;
  final String phone;
  final DateTime? expiresAt;
  final String pickedUpAt;
  final String deliveredAt;
  final int feeKobo;

  /// '' not yet, pending, bank or cash.
  final String feePaid;

  /// "Musa" of "Musa Bello".
  String get first => name.trim().split(RegExp(r'\s+')).first;
}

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
    this.next = '',
    this.also = const [],
    this.self = false,
    this.stage = '',
    this.rider,
    this.addressMissing = '',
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

  /// The one thing it needs now: give_rider, deliver_self, ready,
  /// collected, delivered; '' while it waits for someone else.
  final String next;

  /// What else can be done: deliver_self, give_rider, give_other,
  /// add_rider, delivered_for_rider, pay_fee.
  final List<String> also;

  /// The business is delivering it itself.
  final bool self;

  /// Where it is in the business's day.
  final String stage;
  final PageOrderRider? rider;

  /// The place a pickup is collected from, while its customer has been
  /// given no address for it (for those who can add one).
  final String addressMissing;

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
        next: str('next'),
        also: j['also'] is List ? [for (final x in j['also'] as List) if (x is String) x] : const [],
        self: j['self'] == true,
        stage: str('stage'),
        addressMissing: str('address_missing'),
        rider: r is Map && r['name'] is String
            ? PageOrderRider(
                name: r['name'] as String,
                status: r['status'] is String ? r['status'] as String : 'offered',
                rating: r['rating'] is num ? (r['rating'] as num).toInt() : null,
                phone: r['phone'] is String ? r['phone'] as String : '',
                expiresAt: DateTime.tryParse('${r['expires_at'] ?? ''}'),
                pickedUpAt: r['picked_up_at'] is String ? r['picked_up_at'] as String : '',
                deliveredAt: r['delivered_at'] is String ? r['delivered_at'] as String : '',
                feeKobo: num_(r['fee_kobo']),
                feePaid: r['fee_paid'] is String ? r['fee_paid'] as String : '',
              )
            : null,
        raw: text,
      );
    } on Object {
      return null;
    }
  }
}

/// pageorder.ts pageOrderSteps: with a rider four, the business's own
/// delivery and a pickup three.
List<String> pageOrderSteps(PageOrderCardData c) {
  final first = c.paid ? 'Paid' : (c.status == 'received' ? 'Placed' : 'Accepted');
  if (!c.delivery) return [first, 'Ready', 'Collected'];
  if (c.self) return [first, 'You have it', 'Delivered'];
  // No rider to give it to, or gone out with none.
  if (c.rider == null && (c.next == 'deliver_self' || const {'completed', 'on_the_way'}.contains(c.status))) return [first, 'On the way', 'Delivered'];
  return [first, 'With rider', 'On the way', 'Delivered'];
}

/// pageorder.ts pageOrderState: the pill and the step (none once it ended
/// another way).
({String word, CardTone tone, int? step}) pageOrderState(PageOrderCardData c) {
  final r = c.rider;
  final last = pageOrderSteps(c).length - 1;
  if (c.status == 'completed' || r?.status == 'delivered') return (word: c.delivery ? 'Delivered' : 'Collected', tone: CardTone.lime, step: last);
  if (c.delivery && r != null) {
    switch (r.status) {
      case 'offered':
        return (word: 'Asked ${r.first}', tone: CardTone.warn, step: 0);
      case 'accepted':
        return (word: '${r.first} has it', tone: CardTone.blue, step: 1);
      case 'picked_up':
        return (word: 'On the way', tone: CardTone.blue, step: 2);
      case 'arrived':
        return (word: 'At the door', tone: CardTone.blue, step: 2);
    }
  }
  if (c.self) return (word: 'You have it', tone: CardTone.blue, step: 1);
  if (c.delivery && const {'dispatched', 'on_the_way', 'arrived'}.contains(c.status)) return (word: 'On the way', tone: CardTone.blue, step: last - 1);
  switch (c.next) {
    case 'give_rider':
      return (word: 'Needs a rider', tone: CardTone.warn, step: 0);
    case 'deliver_self':
      return (word: 'To deliver', tone: CardTone.warn, step: 0);
    case 'ready':
      return (word: 'To collect', tone: CardTone.warn, step: 0);
    case 'collected':
      return c.stage == 'ready' ? (word: 'Ready', tone: CardTone.blue, step: 1) : (word: 'To collect', tone: CardTone.warn, step: 0);
  }
  return switch (c.status) {
    'received' => (word: c.paid ? 'Paid' : 'New', tone: CardTone.lime, step: 0),
    'price_changed' => (word: 'Price changed', tone: CardTone.warn, step: 0),
    'accepted' || 'paid' => (word: 'Accepted', tone: CardTone.lime, step: 0),
    'awaiting_payment' => (word: 'Waiting for payment', tone: CardTone.warn, step: 0),
    'declined' => (word: 'Declined', tone: CardTone.danger, step: null),
    'refund_due' => (word: 'Refund due', tone: CardTone.warn, step: null),
    'refunded' => (word: 'Refunded', tone: CardTone.plain, step: null),
    'cancelled' => (word: 'Cancelled', tone: CardTone.plain, step: null),
    'expired' => (word: 'Expired', tone: CardTone.plain, step: null),
    _ => (word: c.status.isEmpty ? 'Order' : c.status.replaceAll('_', ' '), tone: CardTone.plain, step: null),
  };
}

/// How it is paid: "Paid by transfer", "Pays at the door".
String pageOrderPaid(PageOrderCardData c) => c.paid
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

/// "Chiamaka · 2 Jollof rice · Paid · delivery to Yaba, ₦1,500 inside".
String pageOrderWhat(PageOrderCardData c) {
  var where = c.delivery ? (c.zone.isEmpty ? 'delivery' : 'delivery to ${c.zone}') : (c.fulfilment == 'pickup' ? 'they collect it' : '');
  if (c.deliveryKobo > 0) where = '$where, ${naira(c.deliveryKobo)} inside';
  return [c.customer, c.items, pageOrderPaid(c), where].where((s) => s.isNotEmpty).join(' · ');
}

/// How far the rider is, with its time: "Has 4 min to accept", "Picked up
/// 14:05", "Delivered 14:31".
String pageOrderRiderLine(PageOrderRider r, DateTime now) {
  switch (r.status) {
    case 'offered':
      final left = r.expiresAt?.difference(now).inSeconds ?? 0;
      return left > 0 ? 'Has ${(left / 60).ceil()} min to accept' : 'Has not answered yet';
    case 'accepted':
      return 'Coming to pick it up';
    case 'picked_up':
      return r.pickedUpAt.isEmpty ? 'Picked up' : 'Picked up ${lagosTime(r.pickedUpAt)}';
    case 'arrived':
      return 'At the door';
    case 'delivered':
      return r.deliveredAt.isEmpty ? 'Delivered' : 'Delivered ${lagosTime(r.deliveredAt)}';
  }
  return r.status;
}

/// "Tolu doesn’t know where to collect it".
String pageOrderNoAddress(PageOrderCardData c) => '${c.customer.isNotEmpty && !c.customer.contains('•') ? c.customer : 'The customer'} doesn’t know where to collect it';

/// The one thing asked, on the card's button.
String pageOrderNext(PageOrderCardData c) => switch (c.next) {
  'give_rider' => 'Give to a rider',
  'deliver_self' => 'I’ll deliver it myself',
  'ready' => 'It’s ready',
  'collected' => 'They’ve collected it',
  'delivered' => 'I’ve delivered it',
  _ => '',
};

/// The other way, in words under the button ('' none; what is only in the
/// ⋯ has none).
String pageOrderAlso(PageOrderCardData c, String what) => switch (what) {
  'deliver_self' => 'I’ll deliver it myself',
  'give_rider' => 'Give to a rider instead',
  'give_other' => 'Give to someone else',
  'add_rider' => 'Add a rider',
  'pay_fee' when c.rider != null => 'Pay ${c.rider!.first}’s fee, ${naira(c.rider!.feeKobo)}',
  _ => '',
};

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
  final _key = RequestKey(prefix: 'card');

  /// While a rider was asked: the minutes they have left, and the order
  /// read again once they run out.
  Timer? _tick;

  @override
  void initState() {
    super.initState();
    _watch();
  }

  @override
  void dispose() {
    _tick?.cancel();
    super.dispose();
  }

  void _watch() {
    _tick?.cancel();
    _tick = null;
    final till = _now.rider?.status == 'offered' ? _now.rider?.expiresAt : null;
    if (till == null || !till.isAfter(DateTime.now())) return;
    _tick = Timer.periodic(const Duration(seconds: 30), (t) {
      if (!mounted) return t.cancel();
      setState(() {});
      if (DateTime.now().isAfter(till)) {
        t.cancel();
        unawaited(_again());
      }
    });
  }

  void _set(PageOrderCardData c) {
    _now = c;
    _watch();
  }

  @override
  void didUpdateWidget(PageOrderChatCard old) {
    super.didUpdateWidget(old);
    // The chat read again (or the stream): the order as it stands.
    if (old.card != widget.card) _set(widget.card);
  }

  Future<void> _again() async {
    try {
      final r = await widget.auth.api.taskiemPageOrder(id: widget.id);
      final got = PageOrderCardData.parse(r.message.text);
      if (got != null && mounted) setState(() => _set(got));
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
      line: pageOrderWhat(c),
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

  /// One of the card's actions; what it needs next, or the other way.
  Future<void> _do(String what) async {
    final c = _now;
    final ref = c.reference;
    switch (what) {
      case 'give_rider' || 'give_other':
        await _give();
      case 'deliver_self':
        await _batch('deliver_self', 'You have $ref. The customer is told it’s on the way');
      case 'ready':
        await _batch('ready', '$ref is ready. The customer is told');
      case 'collected':
        await _batch('done', '$ref is collected');
      case 'delivered':
        await _batch('done', '$ref is delivered');
      case 'delivered_for_rider':
        final who = c.rider?.first ?? 'the rider';
        if (!await askSure(context, title: 'Mark $ref delivered for $who?', body: 'Only when it reached the customer. They are told, and the order is done.', ok: 'It’s delivered', cancel: 'Not yet')) return;
        if (mounted) await _batch('done', '$ref is delivered');
      case 'add_rider':
        openRiders(context, widget.auth);
      case 'pay_fee':
        await _payFee();
    }
  }

  Future<void> _batch(String action, String said) async {
    if (_busy) return;
    setState(() => _busy = true);
    final body = <String, dynamic>{'action': action, 'references': [_now.reference]};
    try {
      final a = await widget.auth.transport.send('POST', '/v1/orders/batch', body: {...body, 'key': _key.of(body)});
      _key.done();
      final not = a is Map && a['not_moved'] is List ? (a['not_moved'] as List).whereType<Map<Object?, Object?>>().firstOrNull : null;
      if (mounted) showTkToast(context, not == null ? said : '${not['why'] ?? 'It was not changed. Try again.'}', error: not != null);
      await _again();
    } on Object catch (e) {
      if (e is ApiError) _key.done();
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _give() async {
    if (_busy) return;
    final c = _now;
    setState(() => _busy = true);
    try {
      final said = await showTkSheet<String>(
        context,
        (_) => GiveRiderSheet(
          auth: widget.auth,
          // A rider who said yes is let go first; one only asked, the new
          // offer passes over.
          release: c.rider?.status == 'accepted' ? c.rider!.first : null,
          order: {
            'reference': c.reference,
            'customer': {'name': c.customer},
            'zone': c.delivery ? c.zone : '',
            'total_kobo': c.totalKobo,
          },
        ),
      );
      if (said != null && mounted) showTkToast(context, said);
      await _again();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Where it is collected, asked for; the customer is told.
  Future<void> _address() async {
    final said = await askPickupAddress(context, widget.auth, place: _now.addressMissing);
    if (said == null || !mounted) return;
    showTkToast(context, said);
    await _again();
  }

  /// The rider's fee: to their account, or said paid in cash.
  Future<void> _payFee() async {
    final r = _now.rider;
    if (_busy || r == null) return;
    final how = await pickAction(
      context,
      title: 'Pay ${r.first} ${naira(r.feeKobo)}',
      actions: const [('bank', 'Send it to their account', 'b-bank', false), ('cash', 'Paid in cash', 'b-cash', false)],
    );
    if (how == null || !mounted) return;
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '/v1/storefront/orders/${Uri.encodeComponent(_now.reference)}/confirm', body: how == 'cash' ? const {'how': 'cash'} : const {});
      if (mounted) showTkToast(context, how == 'cash' ? 'Marked paid in cash' : '${r.first}’s fee is on its way');
      await _again();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _open() => unawaited(
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => StorefrontOrderPage(auth: widget.auth, reference: _now.reference, backLabel: 'Back'))).then((_) => _again()),
  );

  /// Taken, not yet with a rider or out: the business can still let it go.
  bool get _mayCancel => _now.rider == null && !_now.self && const {'accepted', 'awaiting_payment', 'paid', 'price_changed'}.contains(_now.status);

  Future<void> _more(bool may) async {
    final c = _now;
    final pick = await pickAction(
      context,
      title: 'Order ${c.reference}',
      actions: [
        ('open', 'Open the order', 'b-box', false),
        if (may && c.also.contains('delivered_for_rider')) ('delivered_for_rider', 'Mark delivered for ${c.rider?.first ?? 'the rider'}', 'b-check', false),
        if (may && _mayCancel) ('cancel', 'Cancel order', 'b-x', true),
      ],
    );
    if (pick == null || !mounted) return;
    if (pick == 'open') return _open();
    await (pick == 'cancel' ? _cancel() : _do(pick));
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
    final rating = ratingLine(c);
    final deciding = may && c.approval != null && c.status == 'received';
    final next = pageOrderNext(c);
    final also = [
      if (may)
        for (final x in c.also)
          if (pageOrderAlso(c, x) case final words when words.isNotEmpty) (x, words),
    ];
    // Nothing else to do with it but let it go: on the card, not in the ⋯.
    final cancelHere = may && _mayCancel && next.isEmpty;
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: c.gone ? kicker : '$kicker, ${st.word}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.fromLTRB(14, 8, 14, 14),
          decoration: alertCardLook(t, dark),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(child: _kicker(context, kicker)),
                  if (!c.gone) ...[
                    CardPill(st.word, st.tone),
                    TapArea(
                      child: Semantics(
                        button: true,
                        enabled: !_busy,
                        label: 'More: $kicker',
                        excludeSemantics: true,
                        onTap: _busy ? null : () => unawaited(_more(may)),
                        child: TkPress(
                          onTap: _busy ? null : () => unawaited(_more(may)),
                          child: SizedBox(width: 40, height: 40, child: Center(child: TkIcon('b-more', size: 20, stroke: 2, color: t.muted))),
                        ),
                      ),
                    ),
                  ],
                ],
              ),
              if (!c.gone) ...[
                Text(naira(c.totalKobo), style: tkText(size: 22, weight: 700, lineHeight: 1.25, color: t.text)),
                const SizedBox(height: 2),
                Text(pageOrderWhat(c), style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
                if (st.step case final step?) ...[
                  const SizedBox(height: 14),
                  CardProgress(steps: pageOrderSteps(c), step: step),
                ],
                if (c.rider case final r?) ...[
                  const SizedBox(height: 12),
                  Container(height: 1, color: t.border),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      TkFace(tkInitials(r.name), size: 40),
                      const SizedBox(width: 12),
                      Expanded(
                        child: MergeSemantics(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(r.name, style: tkText(size: 15, weight: 600, color: t.text)),
                              Text(pageOrderRiderLine(r, DateTime.now()), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                            ],
                          ),
                        ),
                      ),
                      if (r.phone.isNotEmpty && !isMasked(r.phone) && r.status != 'delivered')
                        TkTextButton(label: 'Call', semantics: 'Call ${r.name}', onTap: () => openOrSay(context, () => callPhone(r.phone), 'That number could not be called.')),
                    ],
                  ),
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
                if (c.addressMissing.isNotEmpty && widget.auth.can('storefront.manage'))
                  CardLineRow(icon: 'b-store', title: pageOrderNoAddress(c), action: 'Add address', semantics: 'Add address: $kicker', onTap: _busy ? null : () => unawaited(_address())),
                if (deciding) ...[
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
                if (may && next.isNotEmpty) ...[
                  const SizedBox(height: 12),
                  CardButton(label: next, semantics: '$next: $kicker', primary: true, busy: _busy, lines: 2, onTap: () => unawaited(_do(c.next))),
                ],
                for (final (x, words) in also) ...[
                  const SizedBox(height: 4),
                  Center(
                    child: TkTextButton(label: words, semantics: '$words: $kicker', lines: 2, onTap: _busy ? null : () => unawaited(_do(x))),
                  ),
                ],
                // Waiting for a payment that may never come: never stuck.
                if (cancelHere) ...[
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
