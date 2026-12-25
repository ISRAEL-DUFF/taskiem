// A payment in the chat it was paid from (docs/spec/chat-pay-people.md,
// "After"; build-plan-gaps H7; web/src/pages/PayDiary.tsx): its diary
// line, "Paid Chidi Okeke ₦45,000 (delivery) · GTBank ••6789", with how the
// payment stands now ("Received by the bank", or "Failed: refunded to your
// balance" with Try again); a batch's one line with how its rows stand; a
// receipt sent into the chat, and the card a staff member sees when the
// business paid them.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/open_money.dart' show showTkOpenSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bills.dart' show BillFor, BillToken, billIcon, billWhat;
import 'cards.dart' show DiaryLine;
import 'pay_many.dart' show BatchSheet, batchStatus;
import 'pay_sheet.dart' show openPay, PaymentSheet, payDiaryState, payFeeWords;
import 'words.dart' show naira;
import 'saved_suggest.dart' show AddToSavedNote, addToOfferOf;
import 'saved_smart.dart' show PartChange, changeSmartPayment, smartPartWords;
import 'payments_page.dart' show openPayment;

/// A payment's (or a batch's) diary line, with how it stands now. Tapping
/// it opens the payment; one that did not reach them has Try again.
class PayDiaryLine extends StatefulWidget {
  const PayDiaryLine({super.key, required this.auth, required this.words, required this.when, this.time, this.payment, this.batch, this.fold});
  final Auth auth;
  final String words;
  final String when;

  /// "10:42", drawn at the end of the words.
  final String? time;

  /// A fold's link ("and 2 earlier changes"), under the words.
  final Widget? fold;
  final String? payment;
  final String? batch;

  @override
  State<PayDiaryLine> createState() => _PayDiaryLineState();
}

class _PayDiaryLineState extends State<PayDiaryLine> {
  Payment? _p;
  PaymentBatch? _b;
  Timer? _again;
  // Paid to a new account whose bank's name is a saved person's: "Add
  // this account to @adeyemi?" (Smartos phase 4), read once it is paid.
  AddToSavedOffer? _offer;
  bool _offerRead = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void dispose() {
    _again?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      if (widget.payment != null) {
        final p = (await widget.auth.api.getPayment(id: widget.payment!)).payment;
        if (!mounted) return;
        // The offer only while it is paid: one shown is let go when the
        // payment fails or is sent back, and read again if it is paid
        // again.
        setState(() => (_p = p, _offer = p.status == 'paid' ? _offer : null, _offerRead = p.status == 'paid' && _offerRead));
        if (!_offerRead && p.kind != 'bill' && p.status == 'paid') {
          _offerRead = true;
          final o = await addToOfferOf(widget.auth, p.id);
          if (mounted && o != null && _p?.status == 'paid') setState(() => _offer = o);
        }
        // Still on its way: asked again in a while.
        if (const {'sending', 'unknown', 'waiting_ok'}.contains(p.status)) _again = Timer(const Duration(seconds: 15), () => unawaited(_load()));
      } else if (widget.batch != null) {
        final b = (await widget.auth.api.getPaymentBatch(id: widget.batch!)).batch;
        if (mounted) setState(() => _b = b);
      }
    } on Object {
      // The line stands as it was written.
    }
  }

  Future<void> _open() async {
    if (widget.payment != null) {
      await openPayment(context, widget.auth, widget.payment!);
    } else if (_b != null) {
      await showTkOpenSheet<void>(context, (_) => BatchSheet(auth: widget.auth, batch: _b!));
    }
    if (mounted) unawaited(_load());
  }

  @override
  Widget build(BuildContext context) {
    final p = _p;
    final b = _b;
    final state = p == null ? null : payDiaryState(p.status, bill: p.kind == 'bill');
    final offer = _offer;
    return DiaryLine(
      words: bankNameCase(widget.words),
      sub: state != null ? '· ${state.words}' : (b != null ? '· ${batchStatus(b).words}' : null),
      when: widget.when,
      time: widget.time,
      onTap: p != null || b != null ? _open : null,
      more: _more(own: state != null && state.again
          ? Padding(
              padding: const EdgeInsets.only(top: 6),
              child: TkTextButton(
                label: 'Try again',
                onTap: () async {
                  try {
                    final again = (await widget.auth.api.payAgain(id: p!.id)).payment;
                    if (!context.mounted) return;
                    await openPay<Payment>(context, (_) => PaymentSheet(auth: widget.auth, payment: again, fresh: true));
                  } on Object {
                    if (context.mounted) unawaited(openPayment(context, widget.auth, p!.id));
                  }
                },
              ),
            )
          : offer != null && p?.status == 'paid'
          ? Padding(
              padding: const EdgeInsets.only(top: 6),
              child: AddToSavedNote(key: ValueKey('add-to ${offer.payment}'), auth: widget.auth, offer: offer, onGone: () => setState(() => _offer = null)),
            )
          : null, fold: widget.fold),
    );
  }

  /// The fold's link and the line's own (Try again, Add to saved), one
  /// under the other.
  static Widget? _more({Widget? own, Widget? fold}) => own == null
      ? fold
      : fold == null
      ? own
      : Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [fold, own]);
}

/// A receipt sent into the chat, or a payment to this person ("paid you"):
/// a small card with its words; tapping a receipt opens its payment.
/// How a prepared payment's card says it stands, once it is not to pay.
const _readyWords = {
  'sending': 'Sent: waiting for the bank',
  'paid': 'Paid',
  'failed': 'Did not go through',
  'cancelled': 'Cancelled',
  'reversed': 'Came back',
};

/// A payment Taskiem prepared from the chat's words (kind pay_ready): its
/// words and Check and pay, which opens its Confirm here, paid with the
/// PIN on its sheet; never a link to a web page. Once confirmed or
/// cancelled, how it stands. Taken from a Smarto, the account it took
/// ("@adeyemi · GTB ••6789") with Change while it is to pay
/// (docs/spec/saved-smart-objects.md §6.3): changed, the card follows the
/// new payment, in the words the server wrote again for it.
class PayReadyCard extends StatefulWidget {
  const PayReadyCard({super.key, required this.auth, required this.text, this.payment, this.status, this.kind, this.onDone});
  final Auth auth;
  final String text;
  final String? payment;

  /// What the payment is, as the chat says: transfer or bill.
  final String? kind;

  /// prepared while it is to pay; then how it stands.
  final String? status;

  /// Called once it is paid (the chat reads it again).
  final VoidCallback? onDone;

  @override
  State<PayReadyCard> createState() => _PayReadyCardState();
}

/// Payments changed from a card (Change), by the payment the card was
/// written for, with the card's words the server wrote again (null when
/// it did not): a card drawn again follows the new one until the chat
/// reads its messages again (the server moves the card too).
final _moved = ValueNotifier<Map<String, PartChange>>(const {});

class _PayReadyCardState extends State<PayReadyCard> {
  // The payment as read: its Smarto's account; once changed, the new one.
  late Payment? _p = _movedTo;
  bool _busy = false;

  PartChange? get _change => widget.payment == null ? null : _moved.value[widget.payment];
  Payment? get _movedTo => _change?.payment;
  String? get _id => _movedTo?.id ?? widget.payment;
  String? get _status => _movedTo?.status ?? _p?.status ?? widget.status;
  bool get _open => _id != null && (_status == null || _status == 'prepared');

  /// A purchase's card (airtime, data, electricity, TV) is read once paid
  /// too, for a prepaid meter's token.
  bool get _read => _open || (_id != null && (widget.kind == 'bill' || widget.text.startsWith('Ready to buy')));

  @override
  void initState() {
    super.initState();
    _moved.addListener(_follow);
    if (_read) unawaited(_load());
  }

  @override
  void dispose() {
    _moved.removeListener(_follow);
    super.dispose();
  }

  /// Changed from another drawing of this card: this one follows.
  void _follow() {
    final m = _movedTo;
    if (m != null && mounted && _p?.id != m.id) setState(() => _p = m);
  }

  @override
  void didUpdateWidget(PayReadyCard old) {
    super.didUpdateWidget(old);
    if (old.payment != widget.payment || old.status != widget.status) {
      _p = _movedTo;
      if (_read) unawaited(_load());
    }
  }

  Future<void> _load() async {
    final id = _id;
    if (id == null) return;
    try {
      final p = (await widget.auth.api.getPayment(id: id)).payment;
      if (mounted && _id == id) setState(() => _p = p);
    } on Object {
      // The card stands as it was written.
    }
  }

  void _took(PartChange c) {
    final was = widget.payment;
    // Words not written again keep those it had (a change before this one's).
    final words = c.cardText ?? _change?.cardText;
    if (was != null) _moved.value = {..._moved.value, was: (payment: c.payment, cardText: words)};
    if (mounted) setState(() => _p = c.payment);
  }

  Future<void> _changeAccount() async {
    final p = _p;
    if (p == null || _busy) return;
    setState(() => _busy = true);
    try {
      final next = await changeSmartPayment(context, widget.auth, p);
      if (next != null) _took(next);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _pay() async {
    final paid = await openPayment(context, widget.auth, _id!, onChanged: _took);
    if (paid == null) return;
    if (_movedTo != null) _took((payment: paid, cardText: null));
    if (mounted) setState(() => _p = paid);
    widget.onDone?.call();
  }

  /// The card's words: as Taskiem wrote them, or once changed as the
  /// server wrote them again for the new account (in the person's own
  /// language), without the Smarto's account (the line under them says it).
  String _words(Payment? p) {
    final text = _change?.cardText ?? widget.text;
    final s = p?.smart;
    if (s == null) return text;
    return text.replaceFirst(RegExp(' · @${RegExp.escape(s.name)} [\\p{L}\\p{N} ]*', unicode: true), '');
  }

  /// A purchase's card: what it buys, the name the biller found large
  /// with the number masked and a meter's address, the fee; once paid, a
  /// prepaid meter's token with Copy. Never a Smarto's Change.
  Widget _billCard(Payment p, bool open, String? state) {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    final token = p.status == 'paid' ? (p.bill!.token ?? '').trim() : '';
    final fee = p.feeKobo is num ? naira((p.feeKobo as num).toInt()) : null;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: TkCallout(
        leading: TkSquare(billIcon(p.bill!.category), color: look.teal),
        title: billWhat(p),
        sub: open ? 'Ready to buy' : (state ?? 'Bought'),
        color: look.teal,
        button: open ? 'Check and pay' : null,
        semantics: open ? 'Check and pay' : null,
        onPressed: open && !_busy ? () => unawaited(_pay()) : null,
        foot: Padding(
          padding: const EdgeInsets.only(top: 6, bottom: 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              BillFor(payment: p),
              const SizedBox(height: 4),
              Text(open ? payFeeWords(p) : (fee == null ? '' : 'Fee $fee'), style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
              if (token.isNotEmpty) ...[const SizedBox(height: 8), BillToken(token: token)],
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    final open = _open;
    final status = _status;
    final state = open ? null : _readyWords[status] ?? status;
    final p = _p;
    if (p != null && p.kind == 'bill' && p.bill != null) return _billCard(p, open, state);
    final smart = p?.smart;
    final text = _words(p);
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: TkCallout(
        leading: TkSquare('b-bank', color: look.teal),
        title: 'Ready to pay',
        sub: state == null ? text : '$text\n$state',
        subLines: 6,
        color: look.teal,
        button: open ? 'Check and pay' : null,
        semantics: open ? 'Check and pay' : null,
        onPressed: open && !_busy ? () => unawaited(_pay()) : null,
        foot: smart == null
            ? null
            : Row(
                children: [
                  Expanded(
                    child: Padding(
                      padding: const EdgeInsets.symmetric(vertical: 6),
                      child: Text(smartPartWords(smart, p!.account), style: tkText(size: 13.5, weight: 600, lineHeight: 1.3, color: t.text)),
                    ),
                  ),
                  if (open) TkTextButton(label: 'Change', semantics: 'Change the account for @${smart.name}', onTap: _busy ? null : () => unawaited(_changeAccount())),
                ],
              ),
      ),
    );
  }
}

/// A bank's capitals for a name ("CHIDI OKEKE") in a person's case
/// ("Chidi Okeke"): only runs of two or more words of letters, each word
/// of three letters or more changed; codes (INV-0002, ₦45,000), anything
/// touching a digit or "-", and banks' and payments' short forms (GTB,
/// TRF, NIP) kept; the small joining words ("FROM", "FOR") in lower case.
String bankNameCase(String words) => words.replaceAllMapped(
  RegExp(r"(?<![\w\-/])[A-Z][A-Z'’]+(?:\s+[A-Z][A-Z'’.]*)+(?![\w\-/])"),
  (m) {
    final ws = m[0]!.split(RegExp(r'\s+'));
    return ws.map((w) {
      if (w.length < 3 || _bankShortForms.contains(w.replaceAll('.', ''))) return w;
      final lower = w.toLowerCase();
      if (_joiningWords.contains(lower)) return lower;
      return '${w[0]}${lower.substring(1)}';
    }).join(' ');
  },
);

const _bankShortForms = {
  'GTB', 'UBA', 'FCMB', 'FBN', 'WEMA', 'TRF', 'NIP', 'POS', 'ATM', 'USSD', 'NUBAN', 'BVN', 'NIBSS', 'OPAY', 'LTD', 'PLC', 'MFB', 'INV', 'REF', 'CBN',
};
const _joiningWords = {'from', 'for', 'to', 'by', 'of', 'and', 'the', 'via', 'with'};

class PayChatCard extends StatelessWidget {
  const PayChatCard({super.key, required this.auth, required this.kind, required this.text, this.payment, this.status});
  final Auth auth;
  final String kind;
  final String text;
  final String? payment;

  /// How a "paid you" card's payment stands now: reversed when the bank
  /// sent it back (Settled 6: the card follows it).
  final String? status;

  @override
  Widget build(BuildContext context) {
    final receipt = kind == 'receipt';
    final back = !receipt && (status == 'reversed' || status == 'failed');
    final words = bankNameCase(text.trim().replaceFirst(RegExp(r'\.$'), ''));
    // As drawn (21 December 2026): the same notice as the payment lines,
    // red only on its word, never a pink or grey card of its own.
    return DiaryLine(
      icon: back ? 'b-x' : 'tick',
      words: receipt ? 'Receipt: $words' : words,
      sub: back ? '· Came back: it did not reach your account' : null,
      when: receipt ? 'Receipt' : (back ? 'Came back' : 'Paid to you'),
      onTap: receipt && payment != null ? () => unawaited(openPayment(context, auth, payment!)) : null,
      more: receipt && payment != null
          ? Align(
              alignment: Alignment.centerLeft,
              child: TkTextButton(label: 'Open', semantics: 'Open the payment', onTap: () => unawaited(openPayment(context, auth, payment!))),
            )
          : null,
    );
  }
}
