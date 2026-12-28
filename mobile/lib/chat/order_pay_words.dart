// An order between linked businesses that is paid right after the seller
// accepts it (docs/spec/business-links.md, "Paying for an order now"): how
// its slips, its steps and its money going back read, on the buyer's side
// (doc purchase) and the seller's (doc order). The same words as the web's
// lib/orderpay.ts; the slips' own lines are the drawing's (28 December
// 2026).

import '../api/api.g.dart';
import 'words.dart';

const paySteps = ['Placed', 'Accepted', 'Paid', 'On the way', 'Delivered'];

/// The road of the money going back, in place of the order's own.
List<String> refundSteps(bool seller) => ['Cancelled', 'On its way', seller ? 'In their wallet' : 'In your wallet'];

/// How an order is paid, off its JSON (a purchase, a trade order); null on
/// one paid later.
OrderPay? payOf(Map<String, dynamic> order) => switch (order['pay']) {
  final Map m => OrderPay.fromJson(m.cast<String, dynamic>()),
  _ => null,
};

/// Until when, in words: "10:42 tomorrow", "18:00 today", "09:15 on Fri 14
/// Oct".
String byWords(DateTime by, DateTime now) {
  final d = by.toLocal(), n = now.toLocal();
  final days = DateTime.utc(d.year, d.month, d.day).difference(DateTime.utc(n.year, n.month, n.day)).inDays;
  if (days == 0) return '${clock(d)} today';
  if (days == 1) return '${clock(d)} tomorrow';
  return '${clock(d)} on ${dayWords(d, now)}';
}

/// How it was paid: "from your wallet", "by transfer"; "" when marked by
/// hand.
String paidHowWords(OrderPay p, {bool seller = false}) => switch (p.paidHow) {
  'wallet' => seller ? 'from their wallet' : 'from your wallet',
  'transfer' => 'by transfer',
  _ => '',
};

/// The line under Pay later: what is left to use and the days to pay.
String payLaterHint(SellerCheckoutPayLater l, int total, String seller) {
  final left = l.leftKobo;
  if (left != null && total > left) return 'You have ${naira(left < 0 ? 0 : left)} left. This order is over that, so it waits for $seller';
  final days = l.termsDays ?? 0;
  final said = [if (left != null) 'You have ${naira(left)} left to use', if (days > 0) '$days ${days == 1 ? 'day' : 'days'} to pay'].join(' · ');
  return said.isEmpty ? 'The bill comes with the order, to pay later' : said;
}

const payNowHint = 'Once they accept, by wallet or transfer';

/// What happens next, under the choice ([choice] false: Pay now is the only
/// way); [delivery], agreed in the chat.
String payWords({required bool later, required bool choice, required bool delivery}) => [
  if (!later && !choice) 'You pay once they accept, by wallet or transfer.',
  if (!later) 'An order not paid in a day cancels itself, and nobody owes anything.',
  if (delivery) 'Delivery as you agree in the chat.',
  if (later) 'The bill arrives here.',
].join(' ');

/// The line at the end of the pay sheet.
String payByLine(DateTime? by, DateTime now) =>
    by == null ? 'It stays in the chat till you pay.' : 'Pay by ${byWords(by, now)}, or the order cancels itself. It stays in the chat till then.';

/// An order accepted and not paid yet, with nothing ended.
bool toPay(OrderPay? p) => p != null && p.by != null && p.paidAt == null && p.unpaid != true && p.refund == null;

/// The same of the whole order, as read: one cancelled before it was paid
/// still has its time in pay.by.
bool orderToBePaid(Map<String, dynamic> p) => toPay(payOf(p)) && p['status'] != 'cancelled' && p['seller_status'] != 'cancelled';

/// An order that ended before it was paid.
String cancelledUnpaid(String ref) => '$ref was cancelled. Nobody owes anything.';

/// The seller sends the money back itself, or sent it.
bool _byHand(OrderPay p) => p.refund?.byHand == true || p.refund?.status == 'by_hand';

typedef AskWords = ({String title, String body, String ok});

/// Asking the seller to cancel an order that is paid.
AskWords askCancelPaid(String ref, String seller, int kobo) =>
    (title: 'Ask to cancel $ref?', body: 'You paid ${naira(kobo)} for it. If $seller agrees, the money comes back to your wallet.', ok: 'Ask to cancel');

/// The seller cancelling an order the buyer paid for.
AskWords cancelAndRefund(String ref, String buyer, int kobo) =>
    (title: 'Cancel and refund $ref?', body: '$buyer paid ${naira(kobo)} for it. The money goes back to them from your wallet.', ok: 'Cancel and refund');

/// The seller saying a refund it sends itself is sent.
AskWords askRefundSent(String ref, String buyer) =>
    (title: 'Is $buyer’s money sent?', body: 'They are told the money for $ref is on its way to them.', ok: 'Yes, it is sent');

bool _order(LinkDocCard c) => c.doc == 'order' || c.doc == 'purchase';

/// Whether an older card's order has moved on: it no longer says what is
/// still to do.
bool _over(LinkDocCard card, LinkDocCard? current) => current?.pay != null && (current!.event != card.event || current.pay!.paidAt != card.pay?.paidAt);

int _back(LinkDocCard c) => c.pay?.refund?.amountKobo ?? c.amountKobo ?? 0;

/// The line of an order paid now, for a chat's list and a small line: "Ada's
/// Kitchen paid for order P-7QX4KD"; null for any other card, and for the
/// events told as any order's (ready, sent out, delivered).
String? payLine(LinkDocCard card, String other) {
  final p = card.pay;
  if (p == null || !_order(card)) return null;
  final seller = card.doc == 'order';
  final ref = card.reference;
  final money = naira(_back(card));
  switch (card.event) {
    case 'ordered':
      return seller ? '$other sent order $ref' : 'You sent order $ref';
    case 'accept' || 'auto_accepted' || 'change_accepted' when p.paidAt == null:
      if (!seller) return card.event == 'change_accepted' ? 'You accepted the change to order $ref' : '$other accepted order $ref';
      return switch (card.event) {
        'auto_accepted' => 'Order $ref was accepted by itself',
        'change_accepted' => '$other accepted the change to order $ref',
        _ => 'You accepted order $ref',
      };
    case 'paid':
      return seller ? '$other paid for order $ref' : '$other is preparing order $ref';
    case 'unpaid':
      return 'Order $ref was not paid in time';
    case 'cancelled_to_pay' || 'cancelled_by_buyer' when seller:
      return '$other cancelled order $ref';
    case 'cancel_asked' when p.paidAt != null:
      return seller ? '$other asked to cancel order $ref' : 'You asked to cancel $ref';
    case 'refund_short' || 'refund_to_send':
      return 'You cancelled order $ref';
    case 'refunded':
      final hand = _byHand(p);
      if (seller) return hand ? 'You sent $money back to $other' : '$money went back to $other';
      return hand ? '$other sent $money back to you' : '$money is back in your wallet';
    case 'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed':
      if (seller) return p.refund == null ? null : 'You cancelled order $ref';
      if (p.refund == null) return p.paidAt != null ? null : '$other cancelled order $ref';
      return switch (card.event) {
        'cancel' => '$other cancelled order $ref',
        'cancel_agreed' => '$other agreed to cancel order $ref',
        _ => 'Order $ref is cancelled',
      };
  }
  return null;
}

/// What follows [payLine] on a small line of our own ("₦56,000 · prepare it
/// once they pay. They have until 10:42 tomorrow"); null as [payLine].
String? payLineSub(LinkDocCard card, String other, {LinkDocCard? current, required DateTime now}) {
  if (payLine(card, other) == null) return null;
  final p = card.pay!;
  final seller = card.doc == 'order';
  final over = _over(card, current);
  final by = p.by == null || over ? '' : byWords(p.by!, now);
  final money = naira(_back(card));
  String say(String words) => [if (card.amountKobo != null) naira(card.amountKobo!), if (words.isNotEmpty) words].join(' · ');
  switch (card.event) {
    case 'ordered':
      return say(over ? '' : (seller ? 'they pay once you accept' : 'you pay once they accept'));
    case 'accept' || 'auto_accepted' || 'change_accepted':
      if (seller) return say(by.isNotEmpty ? 'prepare it once they pay. They have until $by' : (over ? '' : 'prepare it once they pay'));
      return say(by.isEmpty ? '' : 'pay by $by, or it cancels itself');
    case 'paid':
      final how = paidHowWords(p, seller: seller);
      return say(seller ? (over ? '' : 'you can prepare it now') : (how.isEmpty ? 'paid' : 'paid $how'));
    case 'unpaid':
      return say(seller ? 'what you kept for it is back in your stock' : 'nobody owes anything');
    case 'cancel_asked':
      return seller ? say('they have paid') : 'If they agree, $money comes back to your wallet';
    case 'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed' when p.refund != null:
      return seller ? '$money goes back to $other' : (_byHand(p) ? '$other sends $money back to you' : '$money is on its way to your wallet');
    case 'refund_short' || 'refund_to_send':
      return money;
    case 'refunded':
      return ['For order ${card.reference}', if (p.refund?.sentAt != null) whenInWords(p.refund!.sentAt!, now)].join(' · ');
    default:
      return say('nobody owes anything');
  }
}

/// What a slip of an order paid now says, a line each (the drawing's
/// words); null for any other card, and for the events told as any order's.
/// [current], the order's newest card, when this one is older.
List<String>? paySlipLines(LinkDocCard card, String other, {LinkDocCard? current, required DateTime now}) {
  if (payLine(card, other) == null) return null;
  final p = card.pay!;
  final seller = card.doc == 'order';
  final over = _over(card, current);
  final by = p.by == null || over ? '' : byWords(p.by!, now);
  final money = naira(_back(card));
  final r = p.refund;
  switch (card.event) {
    case 'ordered':
      return seller ? ['They sent it', if (!over) 'They pay once you accept'] : ['You sent it', if (!over) 'You pay once they accept'];
    case 'accept' || 'auto_accepted' || 'change_accepted':
      if (!seller) return [card.event == 'change_accepted' ? 'You accepted the change' : 'They accepted it', if (by.isNotEmpty) 'Pay by $by, or it cancels itself'];
      return [
        switch (card.event) { 'auto_accepted' => 'Accepted by itself', 'change_accepted' => 'They accepted the change', _ => 'You accepted it' },
        if (!over) 'Prepare it once they pay.${by.isEmpty ? '' : ' They have until $by'}',
      ];
    case 'paid':
      final how = paidHowWords(p, seller: seller);
      if (seller) return [['They paid', how].where((w) => w.isNotEmpty).join(' '), if (!over) 'You can prepare it now'];
      return ['You paid${how.isEmpty ? '' : ' $how'}', if (!over) 'They are preparing it'];
    case 'unpaid':
      return seller ? const ['They did not pay in time', 'What you kept for it is back in your stock'] : const ['It was not paid in time', 'Nobody owes anything'];
    case 'cancelled_to_pay' || 'cancelled_by_buyer':
      return const ['They cancelled it before paying', 'Nobody owes anything'];
    case 'cancel_asked':
      return seller ? const ['They paid, and asked to cancel it'] : ['You asked to cancel it', if (!over) 'If they agree, $money comes back to your wallet'];
    case 'refund_short':
      final short = r?.shortKobo ?? 0;
      return [
        'You cancelled it',
        if (over) '$money goes back to them' else 'Your wallet has ${naira((_back(card) - short).clamp(0, 1 << 52))}. Add ${naira(short)} and the refund goes by itself',
      ];
    case 'refund_to_send':
      return ['You cancelled it', over ? '$money goes back to them' : 'Send $money back to them, then mark it sent'];
    case 'refunded':
      final when = r?.sentAt == null ? '' : whenWords(r!.sentAt!, now);
      return [
        if (seller) _byHand(p) ? 'You sent $money back to them' : '$money went back to them from your wallet' else _byHand(p) ? 'They sent $money back to you' : '$money is back in your wallet',
        if (when.isNotEmpty) when,
      ];
    case 'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed':
      if (r == null) return const ['They cancelled it', 'Nobody owes anything'];
      if (seller) return ['You cancelled it', '$money goes back to them'];
      return [
        switch (card.event) { 'cancel' => 'They cancelled it', 'cancel_agreed' => 'They agreed to cancel it', _ => 'It is cancelled' },
        _byHand(p) ? 'They send $money back to you' : '$money is on its way to your wallet',
      ];
  }
  return null;
}

typedef PayStatus = ({String word, CardTone tone, int? step, List<String> steps});

/// The stamp and the steps of an order paid now, from its newest card; null
/// for any other card, and for the events before it is accepted that any
/// order has (a change, an offer).
PayStatus? payStatus(LinkDocCard card) {
  final p = card.pay;
  if (p == null || !_order(card)) return null;
  final seller = card.doc == 'order';
  PayStatus at(String word, CardTone tone, int step) => (word: word, tone: tone, step: step, steps: paySteps);
  PayStatus over(String word, CardTone tone) => (word: word, tone: tone, step: null, steps: paySteps);
  PayStatus back(String word, CardTone tone, int step) => _byHand(p) ? over(word, tone) : (word: word, tone: tone, step: step, steps: refundSteps(seller));
  return switch (card.event) {
    'ordered' => seller ? at('New', CardTone.lime, 0) : at('Placed', CardTone.plain, 0),
    'accept' || 'auto_accepted' || 'change_accepted' => p.paidAt != null ? at('Paid', CardTone.lime, 2) : at(seller ? 'Not paid yet' : 'To pay', CardTone.warn, 1),
    'paid' => at('Paid', CardTone.lime, 2),
    'keep' => at('Kept', CardTone.lime, p.paidAt != null ? 2 : 1),
    'ready' => at('Ready', CardTone.lime, 2),
    'dispatched' => at('On the way', CardTone.lime, 3),
    'delivered' => at('Delivered', CardTone.lime, 4),
    'received' => at('Received', CardTone.lime, 4),
    'agree' => at('Count agreed', CardTone.lime, 4),
    'short' => at('Not all came', CardTone.warn, 4),
    'cancel_asked' => over(seller ? 'Wants to cancel' : 'Asked', CardTone.warn),
    'unpaid' || 'cancelled_to_pay' || 'cancelled_by_buyer' => over('Cancelled', CardTone.plain),
    'refund_short' => back('Refund waiting', CardTone.danger, 0),
    'refund_to_send' => over('Refund to send', CardTone.warn),
    'refunded' => back('Refunded', CardTone.lime, 2),
    'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed' => p.refund != null ? back('Cancelled', CardTone.plain, 1) : over('Cancelled', CardTone.plain),
    _ => null,
  };
}

/// A cancelled order's money, in a line for the order's own page.
String refundLine(OrderPayRefund r, {required bool seller, required String other, required DateTime now}) {
  final m = naira(r.amountKobo);
  final hand = r.byHand == true || r.status == 'by_hand';
  return switch (r.status) {
    'sent' => [
      seller ? (hand ? 'You sent $m back to $other' : '$m went back to $other') : (hand ? '$other sent $m back to you' : '$m is back in your wallet'),
      if (r.sentAt != null) whenInWords(r.sentAt!, now),
    ].join(' · '),
    'short' => 'Add ${naira(r.shortKobo ?? 0)} to your wallet and $m goes back to $other by itself',
    'by_hand' => seller ? 'Send $m back to $other, then mark it sent' : '$other sends $m back to you',
    _ => seller ? '$m is on its way to $other' : '$m is on its way to your wallet',
  };
}

/// A bill of an order paid as soon as it is accepted, while it waits: it can
/// be paid until pay_by, and is never a debt.
bool waitsForOrder(Map<String, dynamic> b) => (b['pay_by'] as String? ?? '').isNotEmpty && b['status'] != 'void' && ((b['due_kobo'] as num?) ?? 0) > 0;

/// What orders waiting to be paid now come to, over [bills].
int ordersDue(List<Map<String, dynamic>> bills) => bills.where(waitsForOrder).fold(0, (n, b) => n + (b['due_kobo'] as num).toInt());

/// When such a bill is to be paid, on its row: "pay by 10:42 tomorrow"; ""
/// on any other.
String payByWords(Map<String, dynamic> b, DateTime now) {
  if (!waitsForOrder(b)) return '';
  final by = DateTime.tryParse(b['pay_by'] as String);
  return by == null ? '' : 'pay by ${byWords(by, now)}';
}
