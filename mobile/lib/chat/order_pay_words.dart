// An order between linked businesses that is paid right after the seller
// accepts it (docs/spec/business-links.md, "Paying for an order now"): how
// its slips, its steps and its money going back read, on the buyer's side
// (doc purchase) and the seller's (doc order). The same words as the web's
// lib/orderpay.ts; the slips' own lines are the drawing's (28 December
// 2026).

import '../api/api.g.dart';
import 'tags.dart' show quantity;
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

/// On whose terms an order is paid later, where the seller lets the buyer;
/// null on any other.
OrderLater? laterOf(Map<String, dynamic> order) => switch (order['later']) {
  final Map m => OrderLater.fromJson(m.cast<String, dynamic>()),
  _ => null,
};

/// The money going back of an order: one paid as soon as it was accepted, or
/// for what did not come of one whose bill was paid already.
OrderPayRefund? _back0(OrderPay? p, OrderLater? l) => switch ((p?.refund, l?.refund)) {
  (final r?, _) => r,
  (_, final r?) => OrderPayRefund(amountKobo: r.amountKobo, status: r.status, byHand: r.byHand, missing: r.missing, sentAt: r.sentAt, shortKobo: r.shortKobo),
  _ => null,
};

/// [_back0] off an order's JSON (a purchase, a trade order).
OrderPayRefund? refundOf(Map<String, dynamic> order) => _back0(payOf(order), laterOf(order));

/// [_back0] of a card.
OrderPayRefund? cardRefund(LinkDocCard c) => _back0(c.pay, c.later);

/// "within 30 days", said after who pays later; "" with no days agreed.
String _within(int? days) => switch (days) { null => '', 0 => ', on the day of the invoice', 1 => ', within 1 day', _ => ', within $days days' };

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

/// The line under Pay later: what is left to use and the days to pay;
/// [short], on a slip.
String payLaterHint(SellerCheckoutPayLater l, int total, String seller, {bool short = false}) {
  final left = l.leftKobo;
  if (left != null && total > left) return 'You have ${naira(left < 0 ? 0 : left)} left. This order is over that, so it waits for $seller';
  final days = l.termsDays ?? 0;
  final said = [if (left != null) '${short ? '' : 'You have '}${naira(left)} left to use', if (days > 0) '$days ${days == 1 ? 'day' : 'days'} to pay'].join(' · ');
  return said.isEmpty ? 'The bill comes with the order, to pay later' : said;
}

/// "later, in 14 days"; with no days agreed, "later".
String laterIn(int? days) => switch (days ?? 0) { 0 => 'later', 1 => 'later, in 1 day', final n => 'later, in $n days' };

/// How an order not sent, or not confirmed, yet can be paid, off its JSON;
/// null when it says nothing.
PurchaseOrderPayWays? waysOf(Map<String, dynamic> p) => switch (p['pay_ways']) {
  final Map m => PurchaseOrderPayWays.fromJson(m.cast<String, dynamic>()),
  _ => null,
};

/// How an order written and not sent is paid once it is, in a line: "You
/// pay once they accept."; "" when it is not known.
String draftPays(PurchaseOrderPayWays? w) {
  final days = w?.later?.termsDays ?? 0;
  if (w == null || (!w.now && w.later == null)) return '';
  if (!w.now) return 'You pay ${laterIn(days)}.';
  if (w.later == null) return 'You pay once they accept.';
  return 'Pay once they accept, or ${days > 0 ? 'in ${days == 1 ? '1 day' : '$days days'}' : 'later'}.';
}

/// Its Pay later as a seller's checkout has it.
SellerCheckoutPayLater? waysLater(PurchaseOrderPayWays w) =>
    w.later == null ? null : SellerCheckoutPayLater(leftKobo: w.later!.leftKobo, limitKobo: w.later!.limitKobo, termsDays: w.later!.termsDays);

/// Pay now, as an order a seller wrote for us is confirmed.
const payConfirmHint = 'As you confirm, by wallet or transfer';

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

/// Why a new order still waits for the seller, where it accepts orders by
/// themselves: "you have only 1 bag left", and with [named], as its page
/// says it, "you have only 1 bag of Ofada rice, 25kg left".
String waitsWords(OrderWaits w, {bool named = false}) {
  final item = w.item ?? '';
  switch (w.why) {
    case 'stock':
      final left = w.left ?? 0;
      if (left <= 0) return named && item.isNotEmpty ? 'you have no $item left' : 'you have none left';
      final n = quantity(left, w.unit);
      if (!named || item.isEmpty) return 'you have only $n left';
      return 'you have only $n ${(w.unit ?? '').trim().isEmpty ? '' : 'of '}$item left';
    case 'price':
      return 'they suggested another price';
    case 'limit':
      return 'they have no limit yet';
    case 'no_price':
      return '${item.isEmpty ? 'an item' : item} has no price';
    default:
      return 'you have not let them pay later';
  }
}

/// An order's reason to wait, off its JSON; null when nothing holds it.
OrderWaits? waitsOf(Map<String, dynamic> order) => switch (order['waits']) {
  final Map m => OrderWaits.fromJson(m.cast<String, dynamic>()),
  _ => null,
};

/// Money going back for what did not come: the order itself stands.
bool _missing(LinkDocCard c) => cardRefund(c)?.missing == true;

/// News of that money alone, to the buyer: the order's own card before it
/// keeps what can be done (All came).
bool isMissingNews(LinkDocCard c) => c.doc == 'purchase' && _missing(c) && const {'refunded', 'refund_due', 'refund_by_hand'}.contains(c.event);

/// Delivered, or the count agreed, with money to go back for the rest.
bool _missingToGo(LinkDocCard c) => _order(c) && _missing(c) && cardRefund(c)!.status != 'sent' && (c.event == 'delivered' || c.event == 'agree');

/// The seller sends the money back itself, or sent it.
bool _byHand(OrderPayRefund? r) => r?.byHand == true || r?.status == 'by_hand';

/// A new order over what the buyer may owe, on its page: by how much, and
/// what accepting it means.
(String, String) overLimitWords(OrderLater? l) {
  final over = l?.overKobo ?? 0, limit = l?.limitKobo;
  if (l == null || over <= 0 || limit == null) return ('Past their credit limit', 'It waits for them to pay; you can still accept it.');
  final left = l.leftKobo ?? 0;
  return (
    '${naira(over)} over their limit',
    'So it waits for you. They have ${left > 0 ? '${naira(left)} left' : 'nothing left'} of ${naira(limit)}. Accept it and they pay${l.termsDays == null ? ' later' : _within(l.termsDays).replaceFirst(',', '')}.',
  );
}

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
bool _over(LinkDocCard card, LinkDocCard? current) =>
    current != null && (current.pay != null || current.later != null) && (current.event != card.event || current.pay?.paidAt != card.pay?.paidAt);

int _back(LinkDocCard c) => cardRefund(c)?.amountKobo ?? c.amountKobo ?? 0;

const _moneyBack = {'refunded', 'refund_due', 'refund_by_hand', 'refund_short', 'refund_to_send'};

/// What these words are of: an order paid as soon as it is accepted, or the
/// news of money going back for what did not come of one paid later.
bool _told(LinkDocCard c) => _order(c) && (c.pay != null || (_missing(c) && _moneyBack.contains(c.event)));

/// How an order a seller wrote for the buyer is paid once confirmed, on its
/// card: "You pay as you confirm, or in 14 days"; "" when it is not known.
String wrotePays(LinkDocCard c) {
  final seller = c.doc == 'order';
  final l = c.later?.notGiven == true ? null : c.later;
  final days = l?.termsDays ?? 0;
  final or = l == null ? '' : days > 0 ? ', or in ${days == 1 ? '1 day' : '$days days'}' : ', or later';
  if (c.pay != null) return seller ? 'They pay as they confirm$or' : (l == null ? 'You pay as you confirm' : 'Pay as you confirm$or');
  return l == null ? '' : '${seller ? 'They' : 'You'} pay ${laterIn(l.termsDays)}';
}

bool _wrote(LinkDocCard c) => _order(c) && c.event == 'proposed';

/// The line of an order paid now, for a chat's list and a small line: "Ada's
/// Kitchen paid for order P-7QX4KD"; null for any other card, and for the
/// events told as any order's (ready, sent out, delivered).
String? payLine(LinkDocCard card, String other) {
  if (_wrote(card)) return card.doc == 'order' ? 'You wrote order ${card.reference} for $other' : '$other wrote order ${card.reference} for you';
  if (!_told(card)) return null;
  final p = card.pay ?? _none;
  final refund = cardRefund(card);
  final seller = card.doc == 'order';
  final ref = card.reference;
  final money = naira(_back(card));
  switch (card.event) {
    case 'ordered':
      return seller ? '$other sent order $ref' : 'You sent order $ref';
    case 'confirmed':
      return seller ? '$other confirmed order $ref' : 'You confirmed order $ref';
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
    case 'refund_short' || 'refund_to_send' || 'refund_due' || 'refund_by_hand' when _missing(card):
      return 'Not all of order $ref came';
    case 'refund_short' || 'refund_to_send':
      return 'You cancelled order $ref';
    case 'refunded':
      final hand = _byHand(refund);
      if (seller) return hand ? 'You sent $money back to $other' : '$money went back to $other';
      return hand ? '$other sent $money back to you' : '$money is back in your wallet';
    case 'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed':
      if (seller) return refund == null ? null : 'You cancelled order $ref';
      if (refund == null) return p.paidAt != null ? null : '$other cancelled order $ref';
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
  if (_missingToGo(card)) {
    if (_backSent(current)) return card.amountKobo == null ? '' : naira(card.amountKobo!);
    return card.doc == 'order' ? '${naira(_back(card))} goes back to $other for what did not come' : _toBuyer(cardRefund(card), naira(_back(card)), other);
  }
  if (_paidLater(card, current) case final l?) {
    return [
      if (card.amountKobo != null) naira(card.amountKobo!),
      if ((card.wasKobo ?? 0) > (card.amountKobo ?? 0)) 'was ${naira(card.wasKobo!)}',
      l,
      if (cardNote(card).isNotEmpty) '“${cardNote(card)}”',
    ].join(' · ');
  }
  if (payLine(card, other) == null) return null;
  if (_wrote(card)) {
    final how = current != null && current.event != card.event ? '' : wrotePays(card);
    return [if (card.amountKobo != null) naira(card.amountKobo!), if (how.isNotEmpty) '${how[0].toLowerCase()}${how.substring(1)}', if (cardNote(card).isNotEmpty) '“${cardNote(card)}”'].join(' · ');
  }
  final p = card.pay ?? _none;
  final r = cardRefund(card);
  final seller = card.doc == 'order';
  final over = _over(card, current);
  final by = p.by == null || over ? '' : byWords(p.by!, now);
  final money = naira(_back(card));
  String say(String words) => [if (card.amountKobo != null) naira(card.amountKobo!), if (words.isNotEmpty) words].join(' · ');
  switch (card.event) {
    case 'ordered':
      if (over) return say('');
      if (!seller) return say('you pay once they accept');
      return say('they pay once you accept${card.waits == null ? '' : '. It waits for you: ${waitsWords(card.waits!)}'}');
    case 'accept' || 'auto_accepted' || 'change_accepted' || 'confirmed':
      if (seller) return say(by.isNotEmpty ? 'prepare it once they pay. They have until $by' : (over ? '' : 'prepare it once they pay'));
      return say(by.isEmpty ? '' : 'pay by $by, or it cancels itself');
    case 'paid':
      final how = paidHowWords(p, seller: seller);
      return say(seller ? (over ? '' : 'you can prepare it now') : (how.isEmpty ? 'paid' : 'paid $how'));
    case 'unpaid':
      return say(seller ? 'what you kept for it is back in your stock' : 'nobody owes anything');
    case 'cancel_asked':
      return seller ? say('they have paid') : 'If they agree, $money comes back to your wallet';
    case 'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed' when r != null:
      return seller ? '$money goes back to $other' : (_byHand(r) ? '$other sends $money back to you' : '$money is on its way to your wallet');
    case 'refund_short' || 'refund_to_send':
      return money;
    case 'refunded':
      return [_missing(card) ? 'For what did not come of order ${card.reference}' : 'For order ${card.reference}', if (r?.sentAt != null) whenInWords(r!.sentAt!, now)].join(' · ');
    default:
      return say('nobody owes anything');
  }
}

const _none = OrderPay(how: 'later');

/// The money for what did not come went already, as the order's newest card
/// says.
bool _backSent(LinkDocCard? current) => current != null && cardRefund(current)?.status == 'sent';

/// An order paid later on terms the seller gives, on a card that says so: the
/// words after its amount; null for any other.
String? _paidLater(LinkDocCard card, LinkDocCard? current) {
  final l = card.later;
  if (l == null || l.notGiven == true || !_order(card) || card.pay != null) return null;
  return switch (card.event) {
    'accept' || 'auto_accepted' || 'change_accepted' || 'confirmed' => '${card.doc == 'order' ? 'they pay' : 'you pay'} later${_within(l.termsDays)}',
    'ordered' => 'to pay later',
    _ => null,
  };
}

/// What a slip of an order paid later on terms the seller gives says; null
/// for any other card, and for the events told as any order's.
List<String>? _laterSlip(LinkDocCard card, LinkDocCard? current) {
  final pays = _paidLater(card, current);
  if (pays == null) return null;
  final seller = card.doc == 'order';
  if (card.event == 'ordered') {
    if (!seller) return const ['You sent it, to pay later'];
    // Moved on since: it waits for nothing here.
    final moved = current != null && current.event != card.event;
    final over = card.later!.overKobo ?? 0;
    final why = moved
        ? ''
        : over > 0
        ? 'it is ${naira(over)} over their limit'
        : card.waits == null
        ? ''
        : waitsWords(card.waits!);
    return ['They sent it, to pay later', if (why.isNotEmpty) 'It waits for you: $why'];
  }
  return [
    switch (card.event) {
      'change_accepted' => seller ? 'They accepted the change' : 'You accepted the change',
      'auto_accepted' when seller => 'Accepted by itself',
      'confirmed' => seller ? 'They confirmed it' : 'You confirmed it',
      _ => seller ? 'You accepted it' : 'They accepted it',
    },
    '${pays[0].toUpperCase()}${pays.substring(1)}',
  ];
}

/// What a slip of an order paid now says, a line each (the drawing's
/// words); null for any other card, and for the events told as any order's.
/// [current], the order's newest card, when this one is older.
List<String>? paySlipLines(LinkDocCard card, String other, {LinkDocCard? current, required DateTime now}) {
  if (_missingToGo(card)) {
    final money = naira(_back(card));
    final given = card.event == 'delivered';
    // Gone since: the slip after it says so.
    if (_backSent(current)) return [card.doc == 'order' ? (given ? 'You delivered it' : 'You agreed their count') : (given ? 'They delivered it' : 'They agreed your count')];
    if (card.doc == 'order') return [given ? 'You delivered it' : 'You agreed their count', '$money goes back to them for what did not come'];
    return [given ? 'They delivered it' : 'They agreed your count', _toBuyer(cardRefund(card), money, 'They')];
  }
  if (_laterSlip(card, current) case final l?) return l;
  if (_wrote(card)) {
    // Answered since: the slip after it says how.
    final how = current != null && current.event != card.event ? '' : wrotePays(card);
    return [card.doc == 'order' ? 'You wrote it for them' : 'They wrote it for you', if (how.isNotEmpty) how];
  }
  if (payLine(card, other) == null) return null;
  final p = card.pay ?? _none;
  final seller = card.doc == 'order';
  final over = _over(card, current);
  final by = p.by == null || over ? '' : byWords(p.by!, now);
  final money = naira(_back(card));
  final r = cardRefund(card);
  final missing = _missing(card);
  switch (card.event) {
    case 'ordered':
      final w = over ? null : card.waits;
      if (seller && w != null) return ['They sent it. They pay once you accept', 'It waits for you: ${waitsWords(w)}'];
      return seller ? ['They sent it', if (!over) 'They pay once you accept'] : ['You sent it', if (!over) 'You pay once they accept'];
    case 'accept' || 'auto_accepted' || 'change_accepted' || 'confirmed':
      if (!seller) return [switch (card.event) { 'change_accepted' => 'You accepted the change', 'confirmed' => 'You confirmed it', _ => 'They accepted it' }, if (by.isNotEmpty) 'Pay by $by, or it cancels itself'];
      return [
        switch (card.event) { 'auto_accepted' => 'Accepted by itself', 'change_accepted' => 'They accepted the change', 'confirmed' => 'They confirmed it', _ => 'You accepted it' },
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
        missing ? 'Not all of it came' : 'You cancelled it',
        if (over) '$money goes back to them' else 'Your wallet has ${naira((_back(card) - short).clamp(0, 1 << 52))}. Add ${naira(short)} and the refund goes by itself',
      ];
    case 'refund_to_send':
      return [missing ? 'Not all of it came' : 'You cancelled it', over ? '$money goes back to them' : 'Send $money back to them, then mark it sent'];
    case 'refunded':
      final when = r?.sentAt == null ? '' : whenWords(r!.sentAt!, now);
      return [
        if (seller) _byHand(r) ? 'You sent $money back to them' : '$money went back to them from your wallet' else _byHand(r) ? 'They sent $money back to you' : '$money is back in your wallet',
        if (missing) ['For what did not come', if (r?.sentAt != null) whenInWords(r!.sentAt!, now)].join(' · ') else if (when.isNotEmpty) when,
      ];
    case 'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed':
      if (r == null) return const ['They cancelled it', 'Nobody owes anything'];
      if (missing) return ['Not all of it came', seller ? '$money goes back to them' : _toBuyer(r, money, 'They', said: false)];
      if (seller) return ['You cancelled it', '$money goes back to them'];
      return [
        switch (card.event) { 'cancel' => 'They cancelled it', 'cancel_agreed' => 'They agreed to cancel it', _ => 'It is cancelled' },
        _byHand(r) ? 'They send $money back to you' : '$money is on its way to your wallet',
      ];
  }
  return null;
}

/// The money on its way to the buyer for what did not come ([said] false: a
/// line above says what for); [who] sends it.
String _toBuyer(OrderPayRefund? r, String money, String who, {bool said = true}) {
  final what = said ? ' for what did not come' : '';
  if (_byHand(r)) return '$who ${who == 'They' ? 'send' : 'sends'} $money back to you$what';
  return '$money$what is on its way to your wallet';
}

typedef PayStatus = ({String word, CardTone tone, int? step, List<String> steps});

/// The stamp and the steps of an order paid now, from its newest card; null
/// for any other card, and for the events before it is accepted that any
/// order has (a change, an offer).
PayStatus? payStatus(LinkDocCard card) {
  if (!_told(card)) return null;
  final p = card.pay;
  final r = cardRefund(card);
  final seller = card.doc == 'order';
  PayStatus at(String word, CardTone tone, int step) => (word: word, tone: tone, step: step, steps: paySteps);
  PayStatus over(String word, CardTone tone) => (word: word, tone: tone, step: null, steps: paySteps);
  // For what did not come: the order stands where it was, delivered.
  if (_missing(card)) {
    PayStatus there(String word, CardTone tone) => p != null ? at(word, tone, 4) : (word: word, tone: tone, step: 3, steps: orderSteps);
    switch (card.event) {
      case 'refund_short':
        return there('Refund waiting', CardTone.danger);
      case 'refund_to_send':
        return there('Refund to send', CardTone.warn);
      case 'refunded':
        return there('Refunded', CardTone.lime);
      case 'refund_due' || 'refund_by_hand':
        return there('Not all came', CardTone.warn);
    }
  }
  if (p == null) return null;
  PayStatus back(String word, CardTone tone, int step) => _byHand(r) ? over(word, tone) : (word: word, tone: tone, step: step, steps: refundSteps(seller));
  return switch (card.event) {
    'proposed' => seller ? at('Waiting', CardTone.plain, 0) : at('To confirm', CardTone.warn, 0),
    'ordered' => seller ? at('New', CardTone.lime, 0) : at('Placed', CardTone.plain, 0),
    'accept' || 'auto_accepted' || 'change_accepted' || 'confirmed' => p.paidAt != null ? at('Paid', CardTone.lime, 2) : at(seller ? 'Not paid yet' : 'To pay', CardTone.warn, 1),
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
    'refund_due' || 'refund_by_hand' || 'cancel' || 'cancel_agreed' => r != null ? back('Cancelled', CardTone.plain, 1) : over('Cancelled', CardTone.plain),
    _ => null,
  };
}

/// Money going back, of a cancelled order or for what did not come, in a
/// line for the order's own page.
String refundLine(OrderPayRefund r, {required bool seller, required String other, required DateTime now}) {
  final m = naira(r.amountKobo);
  final hand = r.byHand == true || r.status == 'by_hand';
  final what = r.missing == true ? ' for what did not come' : '';
  return switch (r.status) {
    'sent' => [
      seller ? (hand ? 'You sent $m back to $other$what' : '$m$what went back to $other') : (hand ? '$other sent $m back to you$what' : '$m$what is back in your wallet'),
      if (r.sentAt != null) whenInWords(r.sentAt!, now),
    ].join(' · '),
    'short' => 'Add ${naira(r.shortKobo ?? 0)} to your wallet and $m$what goes back to $other by itself',
    'by_hand' => seller ? 'Send $m back to $other$what, then mark it sent' : '$other sends $m back to you$what',
    _ => seller ? '$m$what is on its way to $other' : '$m$what is on its way to your wallet',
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
