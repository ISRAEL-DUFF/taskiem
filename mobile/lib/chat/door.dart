// What both sides of a customer's chat in the app show
// (docs/spec/taskiem-for-everyone.md §8.3, §8.5, §15), in the app's own
// chat look (docs/spec/mobile-app-look.md, "The chat", "Cards in a
// conversation"): a message's bubble with its photo, voice note or file;
// an order, pay, invoice, delivery, booking or product card standing free
// of the bubbles; an offer marked Offer; and, under a business's message
// asking for a transfer, the warning to pay only through Taskiem. The
// person's side (You, my_chat.dart) and the business's (customer.dart) draw
// messages the same way.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/api_image.dart' show NetImage;
import '../kit/icon.dart';
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show tkTabular;
import '../kit/stars.dart' show TkStars, tkStarCount;
import '../kit/timeline.dart' show TkStageBar;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'bookings_page.dart' show orderStatus;
import 'link_preview.dart' show LinkPreviewCard, LinkedText;
import 'rating.dart' show RateCard;
import 'receipts.dart' show CreditCardView, ReceiptCardView;
import 'claims.dart' show ClaimButtons, claimLine, claimPill;
import 'cards.dart' show CardActionRows, CardButton, CardLineRow, CardPill, CardProgress, CardViewRow, cardDecoration, onChatCard;
import 'chats.dart' show ChatAvatar;
import 'checkout_look.dart' show checkoutPlaceLine;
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

/// A card in a customer's chat: an order (what, total, its state), a pay
/// link, an invoice (what is due), a delivery (the rider's progress), a
/// booking offer, a product; and its button, where the side reading it can
/// act on it. As drawn: the kind small in capitals with its state as a
/// pill, the amount large, a line of what it is, then its button.
class DoorCard extends StatelessWidget {
  const DoorCard({super.key, required this.card, this.action, this.onAction, this.onWallet, this.pay, this.onInvoice, this.onDeclare, this.onRate, this.rated, this.onCallRider, this.onDirections});
  final CustomerCard card;

  /// The way to where a pickup is collected (the person's side,
  /// OrderLiveView.onDirections).
  final ValueChanged<String>? onDirections;

  /// An order's rider rung (the person's side, OrderLiveView.onCallRider).
  final ValueChanged<String>? onCallRider;

  /// An order card's Rate your order (the person's side, where its order
  /// says `can_rate`): the rate sheet.
  final VoidCallback? onRate;

  /// The person's rating of the order just sent from this chat, over what
  /// the card said when read.
  final CustomerCardRated? rated;

  /// "I paid another way" on an invoice still due (the person's side,
  /// where the server says `can_declare`): under its ways to pay.
  final VoidCallback? onDeclare;

  /// An order or pay card of an order invoiced (`invoice`): its invoice
  /// opened from "Invoiced as INV-0007". The card then offers no way to
  /// pay of its own.
  final VoidCallback? onInvoice;

  /// Its two ways to pay (PayButtons: Pay by transfer, Pay from wallet),
  /// where the server says `ways_to_pay`; its action is then the quiet
  /// row under them (View invoice, View order).
  final Widget? pay;

  /// Pay from my wallet, beside its Pay (the person's side, where the
  /// server offers it).
  final VoidCallback? onWallet;

  /// The button's words (Pay, Book, See in their shop) and what it does.
  final String? action;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final minutes = c.minutes == null || c.minutes == 0 ? null : (c.minutes! >= 60 ? '${c.minutes! ~/ 60} h${c.minutes! % 60 == 0 ? '' : ' ${c.minutes! % 60} min'}' : '${c.minutes} min');
    // An order as it is now (phase 6): its stage's name in the pill, its
    // reference in the kicker (not again as a title), what is paid on its
    // line, its steps and where it is under it.
    final o = c.type == 'order' ? c.order : null;
    final ref = c.reference ?? '';
    final bareTitle = o != null && ref.isNotEmpty && c.title.contains(ref) && (c.line ?? '').isNotEmpty;
    final line = [if ((c.line ?? '').isNotEmpty && c.type != 'delivery') c.line!, if (o != null) ?orderPaidWords(c), ?minutes].join(' · ');
    final kicker = [cardKind(c), if (ref.isNotEmpty && (bareTitle || !c.title.contains(ref))) ref].join(' · ');
    // Invoiced: paid through its invoice, never on its own.
    final inv = c.type == 'order' || c.type == 'pay' ? c.invoice : null;
    final pay = inv == null ? this.pay : null;
    final onWallet = inv == null ? this.onWallet : null;
    final action = inv != null && c.type == 'pay' ? null : this.action;
    final due = inv == null && (c.type == 'pay' || (c.type == 'invoice' && (c.totalKobo ?? 0) > 0 && c.status != 'paid'));
    final d = c.delivery;
    // What is due now, read live, on a card still due.
    final amount = due && (c.dueKobo ?? 0) > 0 ? c.dueKobo : c.totalKobo;
    return Semantics(
      container: true,
      label: '${cardKind(c)}: ${c.title}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  kicker,
                  semanticsLabel: kicker,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: 13, weight: 600, color: t.muted),
                ),
              ),
              if (o != null) ...[const SizedBox(width: 8), CardPill(o.name, orderTone(o, c.status))]
              else if ((c.status ?? '').isNotEmpty) ...[const SizedBox(width: 8), CardPill(cardStatus(c), doorTone(c.status!))],
            ],
          ),
          const SizedBox(height: 6),
          if (amount != null && c.type != 'product' && c.type != 'booking') ...[
            Text(due ? '${naira(amount)} due' : naira(amount), style: tkDisplay(size: 24, lineHeight: 1.15, letterSpacing: -0.8, color: t.text)),
            const SizedBox(height: 2),
            if (!bareTitle) Text(c.title, style: tkText(size: 13.5, weight: 600, lineHeight: 1.35, color: t.text)),
          ] else ...[
            Text(c.title, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: t.text)),
            if (amount != null) Text(naira(amount), style: tkText(size: 14, weight: 600, color: t.text).copyWith(fontFeatures: tkTabular)),
          ],
          if (line.isNotEmpty) Text(line, style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
          if (d != null) ...[
            const SizedBox(height: 2),
            Text(d.line, style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
            const SizedBox(height: 8),
            CardProgress(steps: deliverySteps, step: deliveryStep(d)),
          ],
          if (o != null) OrderLiveView(order: o, reference: ref, rated: rated, onRate: onRate, onCallRider: onCallRider, onDirections: onDirections),
          if (inv != null) CardInvoicedRow(invoice: inv, onTap: onInvoice),
          // An order's or a delivery's way to it is the app's card foot
          // (View order ›, under a hairline); any other a button.
          // An order still waiting for its payment: from the wallet, over
          // its foot.
          if (pay != null) ...[const SizedBox(height: 10), pay],
          if (pay != null && action != null && onAction != null)
            CardViewRow(label: action, semantics: '$action ${c.reference ?? ''}'.trim(), onTap: onAction)
          else if (onWallet != null && c.type == 'order') ...[
            const SizedBox(height: 10),
            CardButton(label: 'Pay from my wallet', semantics: 'Pay ${c.reference ?? ''} from my wallet', onTap: onWallet),
          ],
          if (pay != null)
            const SizedBox.shrink()
          else if (action != null && onAction != null && (c.type == 'order' || c.type == 'delivery'))
            CardViewRow(label: action, semantics: '$action ${c.reference ?? ''}'.trim(), onTap: onAction)
          else if (action != null && onAction != null) ...[
            const SizedBox(height: 10),
            if (onWallet != null)
              // Its Pay and, beside it, from the wallet.
              CardActionRows(
                children: [
                  CardButton(label: action, primary: true, onTap: onAction),
                  CardButton(label: 'Pay from my wallet', semantics: 'Pay ${amount == null ? '' : '${naira(amount)} '}from my wallet', onTap: onWallet),
                ],
              )
            else
              CardButton(label: action, primary: c.type == 'pay' || c.type == 'invoice' || c.type == 'booking', onTap: onAction),
          ],
          if (onDeclare != null) ...[
            const SizedBox(height: 6),
            CardButton(label: 'I paid another way', lines: 2, semantics: 'I paid ${c.reference ?? 'it'} another way', onTap: onDeclare),
          ],
        ],
      ),
    );
  }
}

/// An order card's order as it is now (docs/spec/busy-day.md, phase 6):
/// its steps as a bar in parts, green as far as it went, their names
/// under it with the one it is at bold (none once it did not go ahead);
/// then where it is in words, each item taken off with what goes back, how
/// long the place's orders usually take, and on the person's side Rate
/// your order once it is theirs to rate, or "You rated it" with the stars;
/// where a pickup is collected, with Directions (the person's side);
/// while a rider has it, Call beside "On the way with Bayo" (the person's
/// side, `rider_phone`).
class OrderLiveView extends StatelessWidget {
  const OrderLiveView({super.key, required this.order, this.reference = '', this.rated, this.onRate, this.onCallRider, this.onDirections});
  final OrderCardLive order;
  final String reference;
  final CustomerCardRated? rated;
  final VoidCallback? onRate;

  /// Opens the way to an address in the phone's maps; null on the
  /// business's side (no Directions).
  final ValueChanged<String>? onDirections;

  /// Rings the rider's number; null on the business's side (no Call).
  final ValueChanged<String>? onCallRider;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final o = order;
    final steps = o.steps ?? const <OrderCardLiveStepsItem>[];
    final now = steps.indexWhere((s) => s.now == true);
    final phone = (o.riderPhone ?? '').trim();
    final call = onCallRider != null && phone.isNotEmpty && !phone.contains('•') ? onCallRider : null;
    final from = o.pickupFrom;
    final notes = [
      // Ready for pickup: said by its state and by where it is collected.
      if ((o.line ?? '').isNotEmpty && call == null && from == null) o.line!,
      for (final r in o.removed ?? const <OrderCardLiveRemovedItem>[]) removedWords(r),
      if ((o.usualMinutes ?? 0) > 0) 'Usually ready in about ${usualWords(o.usualMinutes!)}',
    ];
    final given = rated?.stars ?? (o.rated == true ? (o.stars ?? 0) : null);
    final note = tkText(size: 13, lineHeight: 1.4, color: t.muted);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (steps.isNotEmpty) ...[
          const SizedBox(height: 10),
          TkStageBar(
            stages: [for (final s in steps) (label: s.name, fill: s.done ? 1.0 : 0.0, faint: false)],
            now: now < 0 ? null : now,
            size: 11.5,
            label: [
              if (now >= 0) '${steps[now].name}: step ${now + 1} of ${steps.length}' else o.name,
              [for (final s in steps) s.name].join(', '),
            ].join('. '),
          ),
        ],
        if (notes.isNotEmpty || call != null) const SizedBox(height: 8),
        // Where it is, with Call at its end while the rider has it.
        if (call != null)
          Row(
            children: [
              Expanded(child: Text((o.line ?? '').isEmpty ? 'With your rider' : o.line!, style: note)),
              const SizedBox(width: 8),
              TkTextButton(
                label: 'Call',
                semantics: 'Call ${(o.rider ?? '').isEmpty ? 'the rider' : o.rider!}, your rider, on $phone',
                onTap: () => call(phone),
              ),
            ],
          ),
        for (final w in notes) Text(w, style: note),
        if (from != null)
          CardLineRow(
            icon: 'b-store',
            title: 'Pick up from ${from.name}',
            sub: checkoutPlaceLine((id: from.id, name: from.name, address: from.address ?? '', hours: from.hours?.toJson())),
            action: onDirections == null ? '' : 'Directions',
            semantics: 'Directions to ${from.name}',
            onTap: onDirections == null ? null : () => onDirections!(from.address ?? ''),
          ),
        if (given != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: Semantics(
              container: true,
              label: given > 0 ? 'You rated it, ${tkStarCount(given)}' : 'You rated it',
              excludeSemantics: true,
              child: Row(
                children: [
                  Text('You rated it', style: tkText(size: 13.5, weight: 600, color: t.text)),
                  if (given > 0) ...[const SizedBox(width: 8), TkStars(value: given.toDouble(), size: 16, gap: 2)],
                ],
              ),
            ),
          )
        else if (o.canRate == true && onRate != null) ...[
          const SizedBox(height: 10),
          CardButton(label: 'Rate your order', primary: true, semantics: 'Rate your order $reference'.trim(), onTap: onRate),
        ],
      ],
    );
  }
}

/// An invoiced order's card foot: "Invoiced as INV-0007" in the accent
/// with the invoice's state, under a hairline; a tap opens the invoice.
class CardInvoicedRow extends StatelessWidget {
  const CardInvoicedRow({super.key, required this.invoice, this.onTap});
  final OrderInvoice invoice;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final state = invoiceWords(invoice.status);
    return TapArea(
      child: Semantics(
        button: onTap != null,
        label: 'Invoiced as ${invoice.number}, $state',
        onTap: onTap,
        excludeSemantics: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Container(
            margin: const EdgeInsets.only(top: 8),
            padding: const EdgeInsets.only(top: 10, bottom: 2),
            decoration: BoxDecoration(border: Border(top: BorderSide(color: look.line))),
            child: Row(
              children: [
                Expanded(child: Text('Invoiced as ${invoice.number}', style: tkText(size: 14, weight: 600, lineHeight: 1.3, color: onTap == null ? t.text : look.accent))),
                const SizedBox(width: 8),
                CardPill(state, doorTone(invoice.status)),
                if (onTap != null) ...[const SizedBox(width: 4), TkIcon('chevron', size: 16, color: t.muted)],
              ],
            ),
          ),
        ),
      ),
    );
  }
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
  final Widget? claim;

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
  final Widget? pay;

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
    if (c != null && a == null) {
      // A card is its own message, on the card's frame, not a bubble's.
      shown = LayoutBuilder(
        builder: (context, box) => Align(
          alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
          child: Container(
            width: (box.maxWidth * 0.86).clamp(0.0, 360.0),
            padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
            decoration: cardDecoration(context, mine: mine, first: first),
            child: onChatCard(context, Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                ?name,
                if (offer) const OfferMark(),
                if (c.type == 'saved' && c.saved != null)
                  SavedCardView(card: c.saved!, mine: mine, onSave: onCard)
                else if (c.type == 'rate' && onRate != null)
                  RateCard(card: c, rated: rated ?? c.rated, onRate: onRate, onChange: onRateChange)
                else if (c.type == 'receipt' && c.receipt != null)
                  ReceiptCardView(
                    receipt: c.receipt!,
                    voided: c.status == 'voided' ? true : null,
                    who: mine ? '$other paid you · Taskiem sent this for you' : 'You paid $other',
                    onView: onCard,
                    onPdf: onPdf,
                  )
                else if (c.type == 'credit' && c.credit != null)
                  CreditCardView(credit: c.credit!, words: c.line ?? '', business: mine ? '' : other, onView: onCard)
                else if (c.type == 'claim' && claim != null)
                  claim!
                else
                  DoorCard(card: c, action: cardAction, onAction: onCard, onWallet: onWallet, pay: pay, onInvoice: onInvoice, onDeclare: onDeclare, onRate: onRateOrder, rated: c.type == 'order' ? rated : null, onCallRider: onCallRider, onDirections: onDirections),
                if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: LinkedText(words, style: tkText(size: 15, lineHeight: 1.4, color: t.text))),
                Padding(padding: const EdgeInsets.only(top: 4), child: Align(alignment: Alignment.centerRight, child: stamp)),
              ],
            )),
          ),
        ),
      );
    } else {
      shown = LayoutBuilder(
        builder: (context, box) {
          final room = (box.maxWidth * 0.78 - 24).clamp(120.0, 360.0);
          return BubbleFrame(
            mine: mine,
            first: first,
            last: last,
            stamp: stamp,
            // The time under the words, never over them.
            inline: false,
            children: [
              ?name,
              if (offer) const OfferMark(),
              // The first link's card, at the top as on WhatsApp.
              if (preview != null && local == null) LinkPreviewCard(preview: preview!, transport: files.transport, path: previewPath),
              if (a != null) AttachmentView(m: doorFileMessage(id: id, mine: mine, a: a, at: at), files: files, other: other, room: room, local: local),
              if (c != null) Padding(padding: const EdgeInsets.only(top: 4), child: DoorCard(card: c, action: cardAction, onAction: onCard, onWallet: onWallet, onInvoice: onInvoice)),
              if (words.isNotEmpty) LinkedText(words, style: tkText(size: 16, lineHeight: 23 / 16, color: ink)),
            ],
          );
        },
      );
    }
    if (!warn && under == null) return shown;
    return Column(
      crossAxisAlignment: mine ? CrossAxisAlignment.end : CrossAxisAlignment.start,
      children: [
        shown,
        if (warn) const TransferWarning(),
        if (under != null) Padding(padding: const EdgeInsets.only(left: 4, right: 4), child: under),
      ],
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
    final t = TkTheme.tokens(context);
    if (sending) return Semantics(label: 'Sending', child: TkIcon('clock', size: 16, stroke: 2, color: meta));
    if (read) return Semantics(label: 'Read', child: TkIcon('tick-double', size: 16, stroke: 2, color: t.chatTickRead));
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

/// Confirm and Confirm and pay under a business's message that is an order
/// sent to the person to confirm, while it waits on their yes (the
/// founder's New order demo; api/order_buttons.go): as WhatsApp's reply
/// buttons, the order's own words above them. Confirm and pay, where
/// offered, is the main step; [onConfirm] is told which was pressed. A
/// pickup from a business with several shops (phase 7, `confirm.places`):
/// a button for each shop in their place (the message above asks "Which
/// shop will you pick up from?"), each the person's yes collected there
/// ([onPlace]).
class OrderConfirmButtons extends StatelessWidget {
  const OrderConfirmButtons({super.key, required this.confirm, required this.onConfirm, this.onPlace, this.busy = false});
  final PersonMessageConfirm confirm;
  final void Function(bool pay) onConfirm;
  final ValueChanged<PersonMessageConfirmPlacesItem>? onPlace;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final pay = (confirm.payButton ?? '').isNotEmpty;
    final places = onPlace == null ? const <PersonMessageConfirmPlacesItem>[] : confirm.places ?? const [];
    if (places.isNotEmpty) {
      return Padding(
        padding: const EdgeInsets.only(top: 6),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 320),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              CardActionRows(
                children: [
                  for (final p in places)
                    CardButton(
                      label: p.name,
                      lines: 2,
                      semantics: 'Confirm the order, picked up at ${p.name}${(p.address ?? '').trim().isEmpty ? '' : ', ${p.address!.trim()}'}',
                      busy: busy,
                      onTap: () => onPlace!(p),
                    ),
                ],
              ),
            ],
          ),
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 320),
        child: CardActionRows(
          children: [
            CardButton(label: 'Confirm', semantics: 'Confirm the order', primary: !pay, busy: busy, onTap: () => onConfirm(false)),
            if (pay) CardButton(label: 'Confirm and pay', semantics: 'Confirm the order and pay', primary: true, busy: busy, onTap: () => onConfirm(true)),
          ],
        ),
      ),
    );
  }
}

/// The card of a person's claim in a customer chat (both sides): the
/// invoice's number with the state as a pill, the amount, its line, and,
/// on the business's side, its buttons.
class ClaimDoorCard extends StatelessWidget {
  const ClaimDoorCard({super.key, required this.card, required this.theirs, required this.who, required this.seller, this.buttons = const []});
  final CustomerCard card;

  /// The business's side: who said it is [who].
  final bool theirs;
  final String who;
  final String seller;
  final List<Widget> buttons;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final cl = card.claim;
    final status = cl?.status ?? card.status ?? 'open';
    final pill = claimPill(status);
    final amount = cl?.countedKobo ?? cl?.amountKobo ?? card.totalKobo ?? 0;
    final ref = cl?.invoiceNumber ?? card.reference ?? '';
    final kicker = ['Invoice', if (ref.isNotEmpty) ref].join(' · ');
    final line = claimLine(theirs: theirs, who: who, seller: seller, how: cl?.how ?? 'transfer', status: status);
    final note = cl?.note ?? '';
    return Semantics(
      container: true,
      label: '$kicker: ${pill.word}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(kicker, semanticsLabel: kicker, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, weight: 600, color: t.muted)),
              ),
              const SizedBox(width: 8),
              CardPill(pill.word, pill.tone),
            ],
          ),
          const SizedBox(height: 6),
          Text(naira(amount), style: tkDisplay(size: 24, lineHeight: 1.15, letterSpacing: -0.8, color: t.text)),
          const SizedBox(height: 2),
          Text(line, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
          if (note.isNotEmpty) Text('“$note”', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
          if (buttons.isNotEmpty) ...[const SizedBox(height: 10), ClaimButtons(children: buttons)],
        ],
      ),
    );
  }
}
