// What both sides of a customer's chat in the app show
// (docs/spec/taskiem-for-everyone.md §8.3, §8.5, §15), in the app's own
// chat look (docs/spec/mobile-app-look.md, "The chat", "Cards in a
// conversation"): a message's bubble with its photo, voice note or file;
// an order, pay, invoice, delivery, booking or product card a slip of
// paper, free of the bubbles; an offer marked Offer; and, under a business's message
// asking for a transfer, the warning to pay only through Taskiem. The
// person's side (You, my_chat.dart) and the business's (customer.dart) draw
// messages the same way.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/api_image.dart' show NetImage;
import '../kit/icon.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/photo_bubble.dart';
import '../kit/look.dart' show tkTabular;
import '../kit/slip.dart';
import '../kit/stars.dart' show TkStars, tkStarCount;
import '../kit/hours.dart' show tkHoursOpenWords;
import '../kit/motion.dart' show TkIn;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'bookings_page.dart' show orderStatus;
import 'link_preview.dart' show LinkPreviewCard, LinkedText;
import 'rating.dart' show RateCard;
import 'receipts.dart' show CreditCardView, ReceiptCardView;
import 'claims.dart' show claimLines, claimPill;
import 'doc_slip.dart';
import 'cards.dart' show CardAnswers, CardPill, PayWays, noAnswers;
import 'chats.dart' show ChatAvatar;
import 'saved_card.dart' show SavedCardView;
import 'thread.dart';
import 'words.dart';

/// An order's state, as its customer reads it: one just placed is Sent,
/// one the business has not taken in yet waits for them.
String yourOrderStatus(String s) => switch (s) {
  'sent' => 'Sent',
  'received' => 'Waiting for them to accept',
  _ => orderStatus(s).label,
};

/// A delivery's step, in a customer's words.
String deliveryStatus(String s) => switch (s) {
  'accepted' => 'Rider coming',
  'picked_up' => 'On its way',
  'arrived' => 'At your door',
  'delivered' => 'Delivered',
  _ => s.replaceAll('_', ' '),
};

/// An invoice's state, in a customer's words.
String invoiceWords(String s) => switch (s) {
  'sent' || 'recorded' => 'To pay',
  'part_paid' => 'Part-paid',
  'overdue' => 'Overdue',
  'paid' => 'Paid',
  'void' => 'Cancelled',
  _ => s.replaceAll('_', ' '),
};

/// A card's state in words, by its kind.
String cardStatus(CustomerCard c) => switch (c.type) {
  'delivery' => deliveryStatus(c.status ?? ''),
  'invoice' => invoiceWords(c.status ?? ''),
  _ => yourOrderStatus(c.status ?? ''),
};

/// The states of an order that did not go ahead: its card to pay asks for
/// nothing (orders.go PayableStatuses).
const _payGone = {'declined', 'cancelled', 'expired', 'refund_due', 'refunded', 'no_show', 'void'};

/// A state's pill tone, for either side.
CardTone doorTone(String s) => switch (s) {
  'completed' || 'paid' || 'delivered' => CardTone.lime,
  // As the app's order states: what did not go ahead in red.
  'declined' || 'cancelled' || 'no_show' || 'refund_due' || 'overdue' => CardTone.danger,
  'expired' || 'refunded' || 'void' => CardTone.plain,
  _ => CardTone.warn,
};

/// The words the server gives a file with no caption: not said again
/// under the file.
const _fileWords = {'Photo', 'Voice note', 'File'};

/// A message's file as the chat's files are drawn: the photo, voice note
/// or file of [id], fetched from where [ChatFiles] says.
LinkMessage doorFileMessage({required String id, required bool mine, required ChatAttachment a, required DateTime at}) => LinkMessage(
  id: id,
  link: '',
  mine: mine,
  kind: 'text',
  createdAt: at,
  attachment: LinkMessageAttachment(kind: a.kind, name: a.name, size: a.size, type: a.type, pages: a.pages, protected: a.protected, preview: a.preview, w: a.w, h: a.h, doc: a.doc),
);

/// A card's kicker: what it is.
String cardKind(CustomerCard c) => switch (c.type) {
  'order' => c.title.startsWith('Booking') ? 'Booking' : 'Order',
  'pay' => 'Payment',
  'invoice' => 'Invoice',
  'delivery' => 'Delivery',
  'booking' => 'Booking',
  'product' => 'Product',
  'rate' => 'Asked to rate',
  'claim' => 'Invoice',
  _ => 'Card',
};

/// A delivery's steps, and the one it is at.
const deliverySteps = ['Rider coming', 'Picked up', 'At your door', 'Delivered'];

int deliveryStep(DeliveryProgress d) => switch (d.status) {
  'delivered' => 3,
  'arrived' => 2,
  'picked_up' => 1,
  _ => 0,
};

/// How long a place's orders usually take, in words: "40 minutes",
/// "1 hour", "1 hour 15 minutes", "2 hours".
String usualWords(int minutes) {
  final h = minutes ~/ 60, m = minutes % 60;
  final hours = h == 0 ? '' : (h == 1 ? '1 hour' : '$h hours');
  final mins = m == 0 ? '' : (m == 1 ? '1 minute' : '$m minutes');
  return [hours, mins].where((w) => w.isNotEmpty).join(' ');
}

/// An item taken off an order, as its customer reads it: "Parfait was
/// sold out, ₦3,000 refunded" (or "coming back" until it has).
String removedWords(OrderCardLiveRemovedItem r) {
  final what = r.quantity > 1 ? '${r.quantity} × ${r.name} were sold out' : '${r.name} was sold out';
  final back = r.refundKobo ?? 0;
  if (back <= 0) return what;
  return '$what, ${naira(back)} ${r.refunded == true ? 'refunded' : 'coming back'}';
}

/// An order's state pill's tone, by its stage: what did not go ahead as
/// the app's order states have it (red for cancelled or declined), done
/// green, the rest on its way.
CardTone orderTone(OrderCardLive o, String? status) => switch (o.stage) {
  'cancelled' => doorTone((status ?? '').isEmpty ? 'cancelled' : status!),
  'done' => CardTone.lime,
  _ => CardTone.warn,
};

/// What is paid on an order, for its card's line: "paid" in full, "₦4,000
/// paid" in part, else nothing.
String? orderPaidWords(CustomerCard c) {
  if ((c.order?.stage ?? '') == 'cancelled') return null;
  final paid = c.paidKobo ?? 0;
  if (c.paidAt != null || (paid > 0 && (c.dueKobo ?? 1) <= 0)) return 'paid';
  if (paid > 0) return '${naira(paid)} paid';
  return null;
}

/// How a card stands, as a stamp says it: one word or two, the rest in the
/// words under the figure ("Waiting", "Waiting for them to accept").
({String stamp, String says}) shortState(String words) => words.startsWith('Waiting ') ? (stamp: 'Waiting', says: words) : (stamp: stampWords(words), says: '');

/// A state's stamp, for either side: green while it goes well, orange while
/// it waits on somebody, red when it did not go ahead.
TkStampTone doorStamp(String s) => switch (s) {
  'accepted' || 'dispatched' || 'on_the_way' || 'arrived' || 'picked_up' => TkStampTone.good,
  _ => stampTone(doorTone(s)),
};

const _weekdays = 'Mon|Tue|Wed|Thu|Fri|Sat|Sun';
const _monthNames = 'Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec';
final _bookedLine = RegExp('^(.+), ($_weekdays) (\\d{1,2}) ($_monthNames) at (\\d{1,2}:\\d{2})\$');

/// A booking's line read into its service and its day ("Braids, Fri 20 Nov
/// at 14:00"); null when it says anything else.
({String service, String weekday, String day, String month, String time})? bookedAt(String line) {
  final m = _bookedLine.firstMatch(line.trim());
  return m == null ? null : (service: m[1]!, weekday: m[2]!, day: m[3]!, month: m[4]!, time: m[5]!);
}

/// "1 h 30 min", "45 min".
String minutesWords(int n) => n >= 60 ? '${n ~/ 60} h${n % 60 == 0 ? '' : ' ${n % 60} min'}' : '$n min';

/// A card in a customer's chat, on either side, as a slip of paper
/// (docs/spec/mobile-app-look.md, "Paper slips", "A customer's chat"): an
/// order (what, total, how far it is), a pay link, an invoice (what is due),
/// a delivery (the rider's progress), a booking, a product. Its kind, number
/// and time on top, its figure with its state stamped beside it, and under
/// the seam, in words, what the side reading it can do.
class DoorCard extends StatelessWidget {
  const DoorCard({super.key, required this.card, this.time, this.offer = false, this.words = '', this.clipped = false, this.action, this.onAction, this.onWallet, this.pay, this.onInvoice, this.onDeclare, this.onRate, this.rated, this.onCallRider, this.onDirections});
  final CustomerCard card;

  /// The time (and ticks), at the top's end.
  final Widget? time;

  /// Marked Offer, before its kind.
  final bool offer;

  /// Words sent with it.
  final String words;

  /// Under a message's paper clip: its words start clear of it.
  final bool clipped;

  /// The way to where a pickup is collected, in the phone's maps (the
  /// person's side only).
  final ValueChanged<String>? onDirections;

  /// An order's rider rung (the person's side only).
  final ValueChanged<String>? onCallRider;

  /// An order card's Rate your order (the person's side, where its order
  /// says `can_rate`): the rate sheet.
  final VoidCallback? onRate;

  /// The person's rating of the order just sent from this chat, over what
  /// the card said when read.
  final CustomerCardRated? rated;

  /// "I paid another way" on an invoice still due (the person's side,
  /// where the server says `can_declare`): beside View invoice.
  final VoidCallback? onDeclare;

  /// An order or pay card of an order invoiced (`invoice`): its invoice
  /// opened from "Invoiced as INV-0007". The card then offers no way to
  /// pay of its own.
  final VoidCallback? onInvoice;

  /// Its two ways to pay (Pay by transfer, Pay from wallet), where the
  /// server says `ways_to_pay`, or that a payment is on its way.
  final PayWays? pay;

  /// Pay from my wallet, beside its Pay (the person's side, where the
  /// server offers it).
  final VoidCallback? onWallet;

  /// The answer's words (Pay, Book, See in their shop) and what it does.
  final String? action;
  final VoidCallback? onAction;

  /// Its way to its document, quiet; anything else green.
  TkSlipAnswer? get _open => action == null || onAction == null
      ? null
      : slipAnswer(action!, onAction, said: action!.startsWith('View ') ? '$action ${card.reference ?? ''}'.trim() : null, quiet: action!.startsWith('View '));

  @override
  Widget build(BuildContext context) {
    final c = card;
    final (top, rows) = switch (c.type) {
      'order' => _order(context),
      'delivery' => _delivery(context),
      'booking' => _booking(context),
      'product' => _product(context),
      _ => _money(context),
    };
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: '${offer ? 'Offer, ' : ''}${cardKind(c)}: ${c.title}',
      child: TkSlipGrow(
        child: TkSlip(
          under: rows.isEmpty ? null : TkSlipStub(rows),
          child: Padding(
            padding: EdgeInsets.only(left: clipped ? 20 : 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [...top, if (words.isNotEmpty) _Words(words)],
            ),
          ),
        ),
      ),
    );
  }

  String get _mark => offer ? 'Offer' : '';

  /// "Order · P-NT5A5Y".
  String get _label => [cardKind(card), if ((card.reference ?? '').isNotEmpty) card.reference!].join(' · ');

  /// The title when it says more than the label ("Order P-NT5A5Y" does not).
  String get _title {
    final ref = card.reference ?? '';
    if (ref.isEmpty) return card.title;
    final rest = card.title.replaceAll(ref, '').trim().toLowerCase();
    return rest.isEmpty || rest == cardKind(card).toLowerCase() ? '' : card.title;
  }

  /// "Invoiced as INV-0007 · Paid ›".
  List<Widget> _invoiced(OrderInvoice? inv) => [
    if (inv != null)
      TkSlipMore(
        slipAnswer('Invoiced as ${inv.number}', onInvoice, said: 'Invoiced as ${inv.number}, ${invoiceWords(inv.status)}'),
        end: _State(invoiceWords(inv.status), doorTone(inv.status)),
      ),
  ];

  // --- an order ---

  (List<Widget>, List<Widget>) _order(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final c = card;
    final o = c.order;
    final ref = c.reference ?? '';
    final (:stamp, :says) = shortState(o?.name ?? ((c.status ?? '').isEmpty ? '' : cardStatus(c)));
    final tone = o == null || o.stage == 'cancelled' ? doorStamp((c.status ?? '').isEmpty ? 'cancelled' : c.status!) : (o.stage == 'to_accept' ? TkStampTone.warn : TkStampTone.good);
    final steps = o?.steps ?? const <OrderCardLiveStepsItem>[];
    final now = steps.indexWhere((x) => x.now == true);
    final paid = o == null ? null : orderPaidWords(c);
    final what = [_title, c.line ?? ''].where((w) => w.isNotEmpty).toList();
    final amount = c.totalKobo;
    // A pickup not collected yet: where it is, in place of "Ready for
    // pickup", which the stamp says.
    final from = o?.pickupFrom;
    final where = o == null || from != null || o.line == o.name ? '' : (o.line ?? '');
    final phone = (o?.riderPhone ?? '').trim();
    final call = onCallRider != null && phone.isNotEmpty && !phone.contains('•') ? onCallRider : null;
    final rider = (o?.rider ?? '').trim();
    // Taken off, and what goes back for it.
    final removed = [for (final r in o?.removed ?? const <OrderCardLiveRemovedItem>[]) removedWords(r)];
    final usual = o?.usualMinutes ?? 0;
    final inv = c.invoice;
    final pay = inv == null ? this.pay : null;
    final given = rated?.stars ?? (o?.rated == true ? (o!.stars ?? 0) : null);
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final top = <Widget>[
      TkSlipTop(label: _label, mark: _mark, time: time, figure: amount == null ? '' : naira(amount), title: amount == null ? (what.firstOrNull ?? '') : '', big: true, stamp: stamp, tone: tone),
      if (amount != null && (what.isNotEmpty || paid != null) || amount == null && (what.length > 1 || paid != null))
        Padding(
          padding: const EdgeInsets.only(top: 7),
          child: Text.rich(
            TextSpan(
              children: [
                TextSpan(text: (amount == null ? what.skip(1) : what).join(' · ')),
                if (paid != null) ...[
                  if ((amount == null ? what.skip(1) : what).isNotEmpty) TextSpan(text: ' · ', style: TextStyle(color: t.muted)),
                  TextSpan(text: paid, style: TextStyle(color: look.accent, fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 620)])),
                ],
              ],
            ),
            style: tkText(size: 14.5, lineHeight: 1.4, color: t.text),
          ),
        ),
      if (says.isNotEmpty) Text(says, style: quiet),
      if (where.isNotEmpty) Text(where, style: quiet),
      if (pay?.paying == true) Padding(padding: const EdgeInsets.only(top: 6), child: _Paying(pay!)),
      if (steps.isNotEmpty)
        Padding(
          padding: const EdgeInsets.only(top: 11),
          child: TkSlipSteps(
            steps: [for (final x in steps) x.name],
            at: now,
            ahead: now >= 0,
            label: [
              if (now >= 0) '${steps[now].name}: step ${now + 1} of ${steps.length}' else o!.name,
              [for (final x in steps) x.name].join(', '),
            ].join('. '),
          ),
        ),
      if (usual > 0) Padding(padding: const EdgeInsets.only(top: 10), child: TkSlipSays('b-clock', 'Usually ready in about ${usualWords(usual)}', size: 14)),
      if (removed.isNotEmpty)
        Padding(
          padding: const EdgeInsets.only(top: 10),
          child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [for (final w in removed) Text(w, style: quiet)]),
        ),
      if (from != null) _PickUp(from),
    ];
    final ways = pay?.answers ?? [if (inv == null && onWallet != null) slipAnswer('Pay from my wallet', onWallet, said: 'Pay $ref from my wallet')];
    // Beside View order: the way to where it is collected, the rider's
    // call, or its rating.
    final to = (from?.address ?? '').trim();
    final beside = to.isNotEmpty && onDirections != null
        ? slipAnswer('Directions', () => onDirections!(to), said: 'Directions to ${from!.name}')
        : call != null
        ? slipAnswer('Call ${rider.isEmpty ? 'the rider' : rider}', () => call(phone), said: 'Call ${rider.isEmpty ? 'the rider' : rider}, your rider, on $phone')
        : (given == null && o?.canRate == true && onRate != null ? slipAnswer('Rate your order', onRate, said: 'Rate your order $ref'.trim()) : null);
    final rows = <Widget>[
      if (ways.isNotEmpty) TkSlipAnswers(ways, start: true),
      ..._invoiced(inv),
      if (given != null) _Rated(given, lands: rated != null),
    ];
    final open = _open;
    if (beside != null) {
      rows.add(TkSlipAnswers([?open, beside], start: open == null));
    } else if (open != null) {
      rows.add(rows.isEmpty ? TkSlipAnswers([open], start: true) : TkSlipMore(open));
    }
    return (top, rows);
  }

  // --- a delivery ---

  (List<Widget>, List<Widget>) _delivery(BuildContext context) {
    final c = card;
    final d = c.delivery;
    final st = cardStatus(c);
    return (
      [
        TkSlipTop(label: c.title, mark: _mark, time: time, title: d?.line ?? c.line ?? '', big: true, stamp: st, tone: doorStamp(c.status ?? '')),
        if (d != null) Padding(padding: const EdgeInsets.only(top: 11), child: deliveryRail(d)),
      ],
      _answers([?_open]),
    );
  }

  // --- a booking ---

  (List<Widget>, List<Widget>) _booking(BuildContext context) {
    final c = card;
    final at = bookedAt(c.line ?? '');
    final made = (c.reference ?? '').isNotEmpty;
    final (:stamp, :says) = shortState((c.status ?? '').isEmpty ? '' : cardStatus(c));
    final title = at?.service ?? (made ? (c.line ?? c.title) : c.title.replaceFirst(RegExp('^Book '), ''));
    final minutes = c.minutes ?? 0;
    return (
      [
        TkSlipTop(
          label: _label,
          mark: _mark,
          time: time,
          title: title,
          big: true,
          stamp: stamp,
          tone: doorStamp(c.status ?? ''),
          under: says,
          // The day, as a calendar's page.
          lead: at == null ? null : TkCalendarPage(month: at.month, day: at.day, weekday: at.weekday),
        ),
        SizedBox(height: at == null ? 6 : 9),
        if (!made && (c.line ?? '').isNotEmpty) SlipWords([c.line!]),
        if (at != null) TkSlipLine('When', '${at.weekday} ${at.day} ${at.month} at ${at.time}'),
        if (minutes > 0) TkSlipLine('Takes', minutesWords(minutes)),
        if (c.totalKobo != null) TkSlipLine('Price', naira(c.totalKobo!)),
      ],
      _answers([?_open]),
    );
  }

  // --- a product ---

  (List<Widget>, List<Widget>) _product(BuildContext context) {
    final c = card;
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return (
      [
        TkSlipTop(
          label: 'Product',
          mark: _mark,
          time: time,
          title: c.title,
          big: true,
          under: c.line ?? '',
          lead: Container(
            width: 44,
            height: 44,
            alignment: Alignment.center,
            decoration: BoxDecoration(color: look.orange.withValues(alpha: 0.2), borderRadius: BorderRadius.circular(12)),
            child: TkIcon('b-tag', size: 22, color: look.orangeInk),
          ),
          end: c.totalKobo == null ? null : Text(naira(c.totalKobo!), style: tkText(size: 16, weight: 660, lineHeight: 1.45, color: t.text).copyWith(fontFeatures: tkTabular)),
        ),
      ],
      _answers([?_open]),
    );
  }

  // --- an invoice, a pay link, anything else ---

  (List<Widget>, List<Widget>) _money(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final inv = c.type == 'pay' ? c.invoice : null;
    final pay = inv == null ? this.pay : null;
    final gone = c.type == 'pay' && _payGone.contains(c.status);
    final settled = !gone && (c.status == 'paid' || c.paidAt != null || ((c.paidKobo ?? 0) > 0 && (c.dueKobo ?? 1) <= 0));
    // Nothing to pay on an order that is over, whatever was left.
    final over = gone || c.status == 'void' || (c.type == 'pay' && c.status == 'completed' && !settled);
    final due = inv == null && !settled && !over && (c.type == 'pay' || (c.type == 'invoice' && (c.totalKobo ?? 0) > 0));
    // What is due now, read live, on a card still due.
    final amount = due && (c.dueKobo ?? 0) > 0 ? c.dueKobo : c.totalKobo;
    final paying = pay?.paying == true;
    final (stamp, tone) = paying
        ? ('Paying', TkStampTone.quiet)
        : (c.status ?? '').isNotEmpty && !(c.type == 'pay' && (due || settled))
        ? (stampWords(cardStatus(c)), doorStamp(c.status!))
        : c.type == 'pay' && inv == null
        ? (settled ? ('Paid', TkStampTone.good) : ('To pay', TkStampTone.warn))
        : ('', TkStampTone.quiet);
    // Paid in part: how much of it, on a bar.
    final part = c.type == 'invoice' && due && (c.paidKobo ?? 0) > 0 && (c.totalKobo ?? 0) > c.paidKobo!;
    final label = c.type == 'pay' ? cardKind(c) : _label;
    final title = c.type == 'pay' ? c.title : _title;
    final top = <Widget>[
      TkSlipTop(
        label: label,
        mark: _mark,
        time: time,
        figure: amount == null ? '' : naira(amount),
        after: due && amount != null ? 'due' : '',
        title: amount == null ? title : '',
        big: true,
        stamp: stamp,
        tone: tone,
      ),
      if (amount != null && title.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 7), child: Text(title, style: tkText(size: 14.5, lineHeight: 1.4, color: t.text))),
      if ((c.line ?? '').isNotEmpty) TkSlipSmall(c.line!, size: 14),
      if (part) ...[
        const SizedBox(height: 9),
        TkSlipLeft(c.paidKobo! / c.totalKobo!, color: TkPaperLook.of(context).linked, from: 0),
        const SizedBox(height: 7),
        Text('${naira(c.paidKobo!)} of ${naira(c.totalKobo!)} paid', style: tkText(size: 13.7, lineHeight: 1.35, color: t.muted)),
      ],
      if (paying) Padding(padding: const EdgeInsets.only(top: 7), child: _Paying(pay!)),
    ];
    final open = inv != null || (c.type == 'pay' && (settled || over)) ? null : _open;
    final ways = pay?.answers ??
        [
          if (inv == null && !settled && !over && onWallet != null) slipAnswer('Pay from my wallet', onWallet, said: 'Pay ${amount == null ? '' : '${naira(amount)} '}from my wallet'),
          if (open != null && !open.quiet) open,
        ];
    final rest = [
      if (open != null && (open.quiet || pay != null)) open,
      if (onDeclare != null) slipAnswer('I paid another way', onDeclare, said: 'I paid ${c.reference ?? 'it'} another way', quiet: true),
    ];
    return (
      top,
      [
        if (ways.isNotEmpty) TkSlipAnswers(ways, start: true),
        ..._invoiced(inv),
        if (rest.isNotEmpty) TkSlipAnswers(rest, start: true),
      ],
    );
  }

  static List<Widget> _answers(List<TkSlipAnswer> a) => [if (a.isNotEmpty) TkSlipAnswers(a, start: true)];
}

/// A delivery's progress on its slip: each step, the one it is at.
Widget deliveryRail(DeliveryProgress d) {
  final at = deliveryStep(d);
  return TkSlipSteps(steps: deliverySteps, at: at, ahead: true, label: '${deliverySteps[at]}: step ${at + 1} of ${deliverySteps.length}');
}

/// Where a pickup is collected, on its order's slip under a dashed line: the
/// shop, its name, its address and whether it is open now.
class _PickUp extends StatelessWidget {
  const _PickUp(this.from);
  final PickupPlace from;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = tkHoursOpenWords(from.hours?.toJson()).words;
    final address = (from.address ?? '').trim();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 11),
        const TkSlipRule(),
        const SizedBox(height: 10),
        MergeSemantics(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSlipSays('b-store', 'Pick up from ${from.name}', bold: true),
              // Each on its own line: a slip is narrow.
              for (final w in [address, open])
                if (w.isNotEmpty) Padding(padding: const EdgeInsets.only(left: 24), child: Text(w, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))),
            ],
          ),
        ),
      ],
    );
  }
}

/// Words sent with a card, on its slip.
class _Words extends StatelessWidget {
  const _Words(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 9),
    child: LinkedText(words, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).text)),
  );
}

/// How an invoice stands, in its colour, at a row's end.
class _State extends StatelessWidget {
  const _State(this.words, this.tone);
  final String words;
  final CardTone tone;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final ink = switch (tone) {
      CardTone.lime => look.good,
      CardTone.warn => look.warn,
      CardTone.danger => look.bad,
      _ => TkTheme.tokens(context).muted,
    };
    return Text(words, style: tkText(size: 14.5, weight: 600, lineHeight: 1.25, color: ink));
  }
}

/// A payment of it from the wallet on its way: "Paying ₦12,500…", until the
/// card turns Paid.
class _Paying extends StatelessWidget {
  const _Paying(this.pay);
  final PayWays pay;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    liveRegion: true,
    label: [pay.payingWords, if (pay.reference.isNotEmpty) pay.reference].join(' '),
    excludeSemantics: true,
    child: TkSlipSays('b-clock', pay.payingWords, size: 14),
  );
}

/// "You rated it" with the stars, on an order's slip; just given, they pop
/// in.
class _Rated extends StatelessWidget {
  const _Rated(this.stars, {this.lands = false});
  final int stars;
  final bool lands;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: stars > 0 ? 'You rated it, ${tkStarCount(stars)}' : 'You rated it',
    excludeSemantics: true,
    child: ConstrainedBox(
      constraints: const BoxConstraints(minHeight: 44),
      child: Row(
        children: [
          Expanded(child: Text('You rated it', style: tkText(size: 14.5, weight: 600, lineHeight: 1.25, color: TkTheme.tokens(context).text))),
          if (stars > 0) ...[const SizedBox(width: 8), TkStars(value: stars.toDouble(), size: 20, gap: 3, line: true, lands: lands)],
        ],
      ),
    ),
  );
}

/// `.offer-mark`: Offer, over an offer's words.
class OfferMark extends StatelessWidget {
  const OfferMark({super.key});

  @override
  Widget build(BuildContext context) => const Padding(
    padding: EdgeInsets.only(bottom: 4),
    child: Align(alignment: Alignment.centerLeft, child: CardPill('Offer', CardTone.warn)),
  );
}

/// The warning under a business's message that asks for a transfer to an
/// account (§15).
const transferWarning = 'Pay only through Taskiem’s pay links. Taskiem never asks you to send money to a personal account.';

/// Under a business's message that holds an account number: pay only
/// through Taskiem.
class TransferWarning extends StatelessWidget {
  const TransferWarning({super.key});

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Semantics(
      container: true,
      label: 'Warning: $transferWarning',
      excludeSemantics: true,
      child: Container(
        margin: const EdgeInsets.only(top: 4),
        constraints: const BoxConstraints(maxWidth: 340),
        padding: const EdgeInsets.fromLTRB(10, 8, 12, 8),
        decoration: BoxDecoration(color: look.red.withValues(alpha: 0.12), borderRadius: BorderRadius.circular(14)),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(padding: const EdgeInsets.only(top: 1), child: TkIcon('warn', size: 16, stroke: 2, color: look.redInk)),
            const SizedBox(width: 8),
            Expanded(child: Text(transferWarning, style: tkText(size: 13, weight: 600, lineHeight: 1.35, color: TkTheme.of(context).mode == TkMode.dark ? t.text : look.redInk))),
          ],
        ),
      ),
    );
  }
}

/// One message of a customer's chat in the app, on either side: who wrote
/// it (staff, on the business's side), an offer's mark, its file, its card,
/// its words, and under it what the side can do about it.
class DoorBubble extends StatelessWidget {
  const DoorBubble({
    super.key,
    required this.id,
    required this.mine,
    required this.first,
    required this.body,
    required this.at,
    required this.stamp,
    required this.files,
    required this.other,
    this.last = true,
    this.sender,
    this.card,
    this.attachment,
    this.offer = false,
    this.cardAction,
    this.onCard,
    this.onWallet,
    this.pay,
    this.onInvoice,
    this.onPdf,
    this.under,
    this.local,
    this.warn = false,
    this.preview,
    this.previewPath,
    this.onRate,
    this.onRateChange,
    this.rated,
    this.onRateOrder,
    this.claim,
    this.onDeclare,
    this.onCallRider,
    this.onDirections,
  });

  /// An order card's Call beside "On the way with Bayo" (the person's side
  /// only, where the card gives `rider_phone`): rings the number.
  final ValueChanged<String>? onDirections;
  final ValueChanged<String>? onCallRider;

  /// A claim card's view (claims.dart), drawn by the side reading it.
  final Widget Function(Widget time)? claim;

  /// An invoice card's "I paid another way" (DoorCard.onDeclare).
  final VoidCallback? onDeclare;

  /// A rate card's stars (the person's side, rating.dart): a star tapped,
  /// Change, and their rating as last read or just sent.
  final ValueChanged<int>? onRate;
  final VoidCallback? onRateChange;
  final CustomerCardRated? rated;

  /// An order card's Rate your order (the person's side, DoorCard.onRate);
  /// [rated] then is its rating just sent.
  final VoidCallback? onRateOrder;

  /// The first link's card, and where its picture is (the side's previews
  /// route).
  final LinkPreview? preview;
  final String? previewPath;

  final String id;
  final bool mine;
  final bool first;

  /// The last of its run: its corner on the sender's side tucked in.
  final bool last;
  final String body;
  final DateTime at;
  final Widget stamp;
  final ChatFiles files;

  /// Who the other side is, for a photo's words ("Photo from Mama's Kitchen").
  final String other;
  final String? sender;
  final CustomerCard? card;
  final ChatAttachment? attachment;
  final bool offer;
  final String? cardAction;
  final VoidCallback? onCard;

  /// The card's Pay from my wallet (the person's side).
  final VoidCallback? onWallet;

  /// The card's two ways to pay (DoorCard.pay).
  final PayWays? pay;

  /// An invoiced order's "Invoiced as INV-0007" (DoorCard.onInvoice).
  final VoidCallback? onInvoice;

  /// A receipt's Download PDF.
  final VoidCallback? onPdf;

  /// Under the bubble: Stop offers from {business}.
  final Widget? under;

  /// Still being sent: this phone's own copy of the file.
  final PickedFile? local;

  /// Asks for a transfer to an account: the warning under it.
  final bool warn;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = attachment;
    final c = card;
    final words = a != null && _fileWords.contains(body) ? '' : (c != null && body == c.title ? '' : body);
    final name = (sender ?? '').isNotEmpty && first ? Text(sender!, style: tkText(size: 12, weight: 600, color: t.tintText)) : null;
    final ink = t.text;
    final Widget shown;
    if (c != null && a == null && (c.type == 'receipt' && c.receipt != null || c.type == 'credit' && c.credit != null || c.type == 'claim' && claim != null)) {
      // A receipt, a credit note, a payment they say they made: a slip of
      // paper, as in a business's chat.
      shown = TkSlipFrame(
        width: c.type == 'claim' ? claimSlipWidth : docSlipWidth,
        mine: mine,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            if (name != null) Padding(padding: const EdgeInsets.fromLTRB(4, 0, 4, 3), child: name),
            if (c.type == 'receipt')
              ReceiptCardView(
                time: stamp,
                words: words,
                receipt: c.receipt!,
                voided: c.status == 'voided' ? true : null,
                who: mine ? '$other paid you · Taskiem sent this for you' : 'You paid $other',
                onView: onCard,
                onPdf: onPdf,
              )
            else if (c.type == 'credit')
              CreditCardView(time: stamp, credit: c.credit!, words: c.line ?? '', business: mine ? '' : other, onView: onCard)
            else
              claim!(stamp),
          ],
        ),
      );
    } else if (c != null && a == null) {
      // A card is its own message, a slip of paper, not a bubble.
      shown = _slip(c, name: name, time: stamp, words: words);
    } else {
      shown = LayoutBuilder(
        builder: (context, box) {
          final room = (box.maxWidth * 0.78 - 24).clamp(120.0, 360.0);
          final photo = a != null && AttachmentView.photo(a.kind, local);
          return BubbleFrame(
            mine: mine,
            first: first,
            last: last,
            stamp: stamp,
            // The time under the words, never over them.
            inline: false,
            photo: photo
                ? (width, corners, stamp) => AttachmentView(m: doorFileMessage(id: id, mine: mine, a: a, at: at), files: files, other: other, room: width, corners: corners, stamp: stamp, local: local)
                : null,
            under: [
              if (words.isNotEmpty) LinkedText(words, style: tkText(size: 16, lineHeight: 23 / 16, color: ink)),
            ],
            children: [
              ?name,
              if (offer && c == null) const OfferMark(),
              // The first link's card, at the top as on WhatsApp.
              if (preview != null && local == null) LinkPreviewCard(preview: preview!, transport: files.transport, path: previewPath),
              if (a != null && !photo) AttachmentView(m: doorFileMessage(id: id, mine: mine, a: a, at: at), files: files, other: other, room: room, local: local),
            ],
          );
        },
      );
    }
    // A card sent with a file: its slip clipped under it.
    final clipped = c != null && a != null ? _slip(c, clip: true) : null;
    if (!warn && under == null && clipped == null) return shown;
    return Column(
      crossAxisAlignment: mine ? CrossAxisAlignment.end : CrossAxisAlignment.start,
      children: [
        shown,
        ?clipped,
        if (warn) const TransferWarning(),
        if (under != null) Padding(padding: const EdgeInsets.only(left: 4, right: 4), child: under),
      ],
    );
  }

  Widget _slip(CustomerCard c, {Widget? name, Widget? time, String words = '', bool clip = false}) {
    final Widget slip = c.type == 'saved' && c.saved != null
        ? SavedCardView(card: c.saved!, mine: mine, onSave: onCard, time: time, words: words, clipped: clip)
        : c.type == 'rate' && onRate != null
        ? RateCard(card: c, rated: rated ?? c.rated, onRate: onRate, onChange: onRateChange, time: time, words: words)
        : DoorCard(
            card: c,
            time: time,
            offer: offer,
            words: words,
            clipped: clip,
            action: cardAction,
            onAction: onCard,
            onWallet: onWallet,
            pay: pay,
            onInvoice: onInvoice,
            onDeclare: onDeclare,
            onRate: onRateOrder,
            rated: c.type == 'order' ? rated : null,
            onCallRider: onCallRider,
            onDirections: onDirections,
          );
    return TkSlipFrame(
      width: docSlipWidth,
      mine: mine,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          if (name != null) Padding(padding: const EdgeInsets.fromLTRB(4, 0, 4, 3), child: name),
          clip ? Padding(padding: EdgeInsets.only(left: mine ? 0 : 8, bottom: 4), child: TkSlipClip(child: slip)) : slip,
        ],
      ),
    );
  }
}

/// A read tick for the person's own message: one when sent, two lime once
/// the business read it; a clock while it goes.
class DoorTicks extends StatelessWidget {
  const DoorTicks({super.key, required this.sending, required this.read, required this.meta});
  final bool sending;
  final bool read;
  final Color meta;

  @override
  Widget build(BuildContext context) {
    if (sending) return Semantics(label: 'Sending', child: TkIcon('clock', size: 16, stroke: 2, color: meta));
    if (read) return Semantics(label: 'Read', child: TkIcon('tick-double', size: 16, stroke: 2, color: TkPhotoInk.read(context)));
    return Semantics(label: 'Sent', child: TkIcon('tick', size: 16, stroke: 2, color: meta));
  }
}

/// A file for a customer's chat in the app: a photo up to 10 MB, a voice
/// note, or a PDF up to 25 MB (§8.5; the server checks again).
const doorFiles = FileRules(
  max: 25 * 1024 * 1024,
  maxWords: '25 MB',
  types: r'^(image/(jpeg|png|webp)|application/pdf|audio/)',
  typesMessage: 'Send a photo (JPEG, PNG or WebP), a PDF or a voice note.',
  documents: true,
);

/// A business's photo's address for about [width] pixels: the smallest
/// size at least that wide (else the largest), a web address only.
String? photoUrl(Map<String, dynamic>? urls, {int width = 96}) {
  if (urls == null) return null;
  final sizes = <(int, String)>[
    for (final e in urls.entries)
      if (e.value is String && (e.value as String).startsWith(RegExp('https?://'))) (int.tryParse(e.key) ?? 0, e.value as String),
  ]..sort((a, b) => a.$1.compareTo(b.$1));
  if (sizes.isEmpty) return null;
  return sizes.firstWhere((s) => s.$1 >= width, orElse: () => sizes.last).$2;
}

/// A business's face: its photo, else its letters on its name's colour.
class BusinessFace extends StatelessWidget {
  const BusinessFace({super.key, required this.name, this.urls, this.size = 40, this.letterSize});
  final String name;
  final Map<String, dynamic>? urls;
  final double size;
  final double? letterSize;

  @override
  Widget build(BuildContext context) {
    final letters = ChatAvatar(name: name, size: size, letterSize: letterSize);
    final url = photoUrl(urls, width: (size * 2).round());
    if (url == null) return letters;
    return ClipOval(
      child: NetImage(url: url, width: size, height: size, placeholder: letters),
    );
  }
}

/// What a business has proved, in plain words for the head of its chat
/// (§15): "Phone checked · Payments through Taskiem · Trading 8 months".
String verifiedWords(PersonChatVerified? v) {
  if (v == null) return '';
  return [
    if (v.phone) 'Phone checked',
    if (v.business) 'Business checked',
    if (v.payments) 'Payments through Taskiem',
    switch (v.months) {
      <= 0 => 'New on Taskiem',
      1 => 'Trading 1 month',
      final n => 'Trading $n months',
    },
  ].join(' · ');
}

/// Where a message went (taskiem-for-everyone §11): on the business's own
/// WhatsApp number, or in the app.
String lineWords(String? line) => line == 'whatsapp' ? 'on WhatsApp' : 'in the app';

/// A bubble's mark of its line, before its time: "on WhatsApp ·" or "in the
/// app ·" (§11).
class LineMark extends StatelessWidget {
  const LineMark({super.key, required this.line, required this.color});
  final String? line;
  final Color color;

  @override
  Widget build(BuildContext context) => Semantics(
    label: line == 'whatsapp' ? 'On WhatsApp' : 'In the app',
    excludeSemantics: true,
    child: Padding(
      padding: const EdgeInsets.only(right: 4),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          if (line == 'whatsapp') ...[TkIcon('b-whatsapp', size: 12, stroke: 2, color: color), const SizedBox(width: 3)],
          Text('${lineWords(line)} ·', style: tkText(size: 11, lineHeight: 16 / 11, color: color)),
        ],
      ),
    ),
  );
}

/// Confirm and Confirm and pay on a slip clipped under a business's message
/// that is an order sent to the person to confirm, while it waits on their
/// yes (the founder's New order demo; api/order_buttons.go): the order's own
/// words are the message. Confirm and pay, where offered, is the one meant;
/// [onConfirm] is told which was pressed. A pickup from a business with
/// several shops (phase 7, `confirm.places`): a row for each shop in their
/// place, its address under its name (the message above asks "Which shop
/// will you pick up from?"), each the person's yes collected there
/// ([onPlace]).
class OrderConfirmButtons extends StatelessWidget {
  const OrderConfirmButtons({super.key, required this.confirm, required this.onConfirm, this.onPlace, this.busy = false});
  final PersonMessageConfirm confirm;
  final void Function(bool pay) onConfirm;
  final ValueChanged<PersonMessageConfirmPlacesItem>? onPlace;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final pay = (confirm.payButton ?? '').isNotEmpty;
    final places = onPlace == null ? const <PersonMessageConfirmPlacesItem>[] : confirm.places ?? const [];
    Widget slip(double width, Widget child) => TkIn(
      duration: const Duration(milliseconds: 280),
      dy: -6,
      child: TkSlipFrame(
        width: width,
        child: Padding(
          padding: const EdgeInsets.only(left: 4, bottom: 3),
          child: TkSlipClip(
            child: TkSlip(
              top: 3,
              answers: true,
              child: Padding(padding: const EdgeInsets.only(left: 21), child: child),
            ),
          ),
        ),
      ),
    );
    if (places.isEmpty) {
      return slip(
        pay ? 276 : 180,
        TkSlipAnswers([
          slipAnswer('Confirm', busy ? null : () => onConfirm(false), said: 'Confirm the order', quiet: pay),
          if (pay) slipAnswer('Confirm and pay', busy ? null : () => onConfirm(true), said: 'Confirm the order and pay'),
        ], start: true),
      );
    }
    Widget shop(PersonMessageConfirmPlacesItem p) {
      final address = (p.address ?? '').trim();
      final onTap = busy ? null : () => onPlace!(p);
      return Semantics(
        container: true,
        button: true,
        enabled: onTap != null,
        label: 'Confirm the order, picked up at ${p.name}${address.isEmpty ? '' : ', $address'}',
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          scale: 0.98,
          onTap: onTap,
          child: AnimatedOpacity(
            duration: const Duration(milliseconds: 140),
            opacity: busy ? 0.45 : 1,
            child: Container(
              constraints: const BoxConstraints(minHeight: 48),
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(p.name, style: tkText(size: 15, weight: 620, lineHeight: 1.3, color: t.text)),
                        if (address.isNotEmpty) Text(address, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                      ],
                    ),
                  ),
                  const SizedBox(width: 12),
                  Text('Choose', style: tkText(size: 15, weight: 600, lineHeight: 1.25, color: TkLook.of(context).accent)),
                ],
              ),
            ),
          ),
        ),
      );
    }

    return slip(
      302,
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (i, p) in places.indexed) ...[if (i > 0) Container(height: 1, color: TkPaperLook.of(context).rule), shop(p)],
        ],
      ),
    );
  }
}

/// The card of a person's claim in a customer chat (both sides): the
/// invoice's number with the state as a pill, the amount, its line, and,
/// on the business's side, its buttons.
class ClaimDoorCard extends StatelessWidget {
  const ClaimDoorCard({super.key, required this.card, required this.theirs, required this.who, required this.seller, this.answers = noAnswers, this.time});
  final CustomerCard card;

  /// The business's side: who said it is [who].
  final bool theirs;
  final String who;
  final String seller;
  final CardAnswers answers;
  final Widget? time;

  @override
  Widget build(BuildContext context) {
    final cl = card.claim;
    final status = cl?.status ?? card.status ?? 'open';
    final pill = claimPill(status);
    final amount = cl?.countedKobo ?? cl?.amountKobo ?? card.totalKobo ?? 0;
    final ref = cl?.invoiceNumber ?? card.reference ?? '';
    final kicker = ['Invoice', if (ref.isNotEmpty) ref].join(' · ');
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: '$kicker: ${pill.word}',
      child: TkSlipGrow(
        child: TkSlip(
          under: docFoot(context, answers, null),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              TkSlipTop(label: kicker, time: time, figure: naira(amount), stamp: pill.word, tone: stampTone(pill.tone)),
              SlipWords(claimLines(theirs: theirs, who: who, seller: seller, how: cl?.how ?? 'transfer', status: status), note: cl?.note ?? ''),
            ],
          ),
        ),
      ),
    );
  }
}
