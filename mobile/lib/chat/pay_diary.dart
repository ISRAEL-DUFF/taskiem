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
import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart' show TkFace;
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bills.dart' show BillToken, billIcon, billName, billWhatShort, billWho;
import 'cards.dart' show DiaryLine;
import 'diary_mark.dart' show DiaryMark;
import 'pay_many.dart' show BatchSheet, batchStatus;
import 'pay_sheet.dart' show openPay, PaymentSheet, payDiaryState, payFeeWords, payPurposes, paymentName;
import 'words.dart' show initialsOf, naira;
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

  /// Try again pressed: it prepares one payment, not one a press.
  bool _trying = false;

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
    final paper = TkPaperLook.of(context);
    // Paid green, gone wrong red, still on its way with a clock.
    final (ink, strong, mark) = switch (p?.status) {
      'paid' => (paper.good, true, DiaryMark.paid),
      'failed' || 'reversed' || 'rejected' => (paper.bad, false, DiaryMark.wrong),
      'cancelled' => (null, false, DiaryMark.stopped),
      null => (null, false, DiaryMark.paid),
      _ => (null, false, DiaryMark.waits),
    };
    return DiaryLine(
      words: bankNameCase(widget.words),
      subInk: ink,
      subStrong: strong,
      mark: mark,
      sub: state != null ? '· ${state.words}' : (b != null ? '· ${batchStatus(b).words}' : null),
      when: widget.when,
      time: widget.time,
      onTap: p != null || b != null ? _open : null,
      more: _more(own: state != null && state.again
          ? TkSlipWord(
              slipAnswer(
                'Try again',
                _trying
                    ? null
                    : () async {
                        setState(() => _trying = true);
                        try {
                          final again = (await widget.auth.api.payAgain(id: p!.id)).payment;
                          if (!context.mounted) return;
                          await openPay<Payment>(context, (_) => PaymentSheet(auth: widget.auth, payment: again, fresh: true));
                        } on Object {
                          if (context.mounted) unawaited(openPayment(context, widget.auth, p!.id));
                        } finally {
                          if (mounted) setState(() => _trying = false);
                        }
                      },
              ),
              close: true,
            )
          : offer != null && p?.status == 'paid'
          ? AddToSavedNote(key: ValueKey('add-to ${offer.payment}'), auth: widget.auth, offer: offer, inLine: true, onGone: () => setState(() => _offer = null))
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
  'unknown': 'Sent: waiting for the bank',
  'waiting_ok': 'Waiting for the owner’s OK',
  'paid': 'Paid',
  'failed': 'Did not go through',
  'rejected': 'Refused: nothing was paid',
  'cancelled': 'Cancelled',
  'reversed': 'Came back',
};

/// A payment Taskiem prepared from the chat's words (kind pay_ready), as a
/// slip (kit/slip.dart): how much, whom to, and Check and pay, which opens its Confirm here, paid with the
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

  /// Paid from this card just now: its stamp comes down.
  bool _paidNow = false;

  /// Still on its way: asked again in a while.
  Timer? _again;

  /// The reads begun: one answered after a later one, or after it was paid
  /// here, is old.
  int _reads = 0;

  PartChange? get _change => widget.payment == null ? null : _moved.value[widget.payment];
  Payment? get _movedTo => _change?.payment;
  String? get _id => _movedTo?.id ?? widget.payment;
  String? get _status => _movedTo?.status ?? _p?.status ?? widget.status;
  bool get _open => _id != null && (_status == null || _status == 'prepared');

  @override
  void initState() {
    super.initState();
    _moved.addListener(_follow);
    if (_id != null) unawaited(_load());
  }

  @override
  void dispose() {
    _again?.cancel();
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
      if (_id != null) unawaited(_load());
    }
  }

  Future<void> _load() async {
    final id = _id;
    if (id == null) return;
    final read = ++_reads;
    try {
      final p = (await widget.auth.api.getPayment(id: id)).payment;
      if (!mounted || _id != id || read != _reads) return;
      _stands(p);
    } on Object {
      // The card stands as it was written.
    }
    if (mounted && read == _reads) _askAgain();
  }

  /// The payment as it stands now, on the card and on any other drawing of
  /// one that was changed.
  void _stands(Payment p) => _movedTo != null ? _took((payment: p, cardText: null)) : setState(() => _p = p);

  void _askAgain() {
    _again?.cancel();
    if (const {'sending', 'unknown', 'waiting_ok'}.contains(_status)) _again = Timer(const Duration(seconds: 15), () => unawaited(_load()));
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
    if (paid == null) {
      // Cancelled there, or let go: read again, as it may not be to pay now.
      if (mounted) await _load();
      if (mounted && !_open) widget.onDone?.call();
      return;
    }
    _reads++;
    if (_movedTo != null) _took((payment: paid, cardText: null));
    if (mounted) {
      setState(() => (_p = paid, _paidNow = paid.status == 'paid'));
      _askAgain();
    }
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

  /// What the card says past who and how much, which the slip shows itself:
  /// the server's lines but the one that prepared it (it carries both the
  /// account and the amount), in the person's own language: a note, the fee,
  /// the balance after, a first payment, an account that changed.
  String _more(Payment p) => _words(p).split('\n').where((l) => l.trim().isNotEmpty && !(p.account.isNotEmpty && l.contains(p.account) && l.contains(naira(p.amountKobo)))).join('\n');

  /// What it is for, when it was said.
  static String _what(Payment p) {
    final note = (p.purposeNote ?? '').trim();
    if (note.isNotEmpty) return 'For $note';
    return p.purpose == 'other' || p.purpose.isEmpty ? '' : 'For ${payPurposes.where((x) => x.$2 == p.purpose).firstOrNull?.$1 ?? p.purpose}';
  }

  /// Once it is no longer to pay: Paid as a stamp, the rest in words.
  Widget? _stamp(String? status) => switch (status) {
    'paid' => TkStamp('Paid', lands: _paidNow),
    'cancelled' => const TkStamp('Cancelled', tone: TkStampTone.warn),
    'reversed' => const TkStamp('Came back', tone: TkStampTone.bad),
    'failed' => const TkStamp('Not paid', tone: TkStampTone.bad),
    'rejected' => const TkStamp('Refused', tone: TkStampTone.bad),
    _ => null,
  };

  @override
  Widget build(BuildContext context) {
    final open = _open;
    final status = _status;
    final state = open ? null : _readyWords[status] ?? status;
    final p = _p;
    final bill = p != null && p.kind == 'bill' && p.bill != null;
    final buying = bill || widget.kind == 'bill' || widget.text.startsWith('Ready to buy');
    final kobo = p == null ? RegExp(r'₦[\d,]+(?:\.\d{1,2})?').firstMatch(_words(p))?.group(0) : naira(p.amountKobo);
    final stamp = _stamp(status);
    final ready = buying ? 'Ready to buy' : 'Ready to pay';
    final title = open || state == null ? ready : (status == 'paid' && buying ? 'Bought' : 'Payment');
    final lines = [
      if (p == null) _words(p) else if (bill) ..._billFee(p, open) else ...[_what(p), _more(p)],
      // The stamp says the rest of them.
      if (state != null && status != 'paid') state,
    ].where((l) => l.isNotEmpty).join('\n');
    final under = <Widget>[
      if (p != null)
        if (bill) _BillTo(payment: p) else ...[_PayTo(payment: p), ?_account(p, open)],
      
      if (bill && status == 'paid' && (p.bill!.token ?? '').trim().isNotEmpty) ...[const TkSlipRule(), TkOpen(child: BillToken(token: p.bill!.token!.trim()))],
      if (open)
        Padding(
          padding: EdgeInsets.only(top: p == null ? 0 : 6),
          child: Column(
            children: [
              if (p != null) const TkSlipRule(),
              TkSlipAnswers([slipAnswer('Check and pay', _busy ? null : () => unawaited(_pay()), icon: 'fingerprint')], centre: true),
            ],
          ),
        )
      else
        const SizedBox(height: 12),
    ];
    return TkSlipFrame(
      label: '$title${kobo == null ? '' : ', $kobo'}${state == null ? '' : ', ${state.toLowerCase()}'}',
      child: TkSlipGrow(
        child: TkSlip(
          under: p == null && !open ? null : Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: under),
          child: TkSlipHead(label: title, figure: kobo ?? ready, line: lines, end: stamp),
        ),
      ),
    );
  }

  /// A purchase's fee; once paid, what it was.
  static List<String> _billFee(Payment p, bool open) => [if (open) payFeeWords(p) else if (p.feeKobo is num) 'Fee ${naira((p.feeKobo as num).toInt())}'];

  /// Taken from a saved person: which of their accounts, and Change beside
  /// it while it is to pay.
  Widget? _account(Payment p, bool open) {
    final smart = p.smart;
    if (smart == null) return null;
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Row(
        children: [
          Expanded(child: Text(smartPartWords(smart, p.account), style: tkText(size: 14, weight: 550, lineHeight: 1.35, color: TkTheme.tokens(context).text))),
          if (open) ...[
            const SizedBox(width: 10),
            TkSlipChip(label: 'Change', semantics: 'Change the account for @${smart.name}', onTap: _busy ? null : () => unawaited(_changeAccount())),
          ],
        ],
      ),
    );
  }
}

/// Whom a prepared payment goes to: their face, the name the bank knows
/// them by, and where.
class _PayTo extends StatelessWidget {
  const _PayTo({required this.payment});
  final Payment payment;

  @override
  Widget build(BuildContext context) {
    final p = payment;
    final name = paymentName(p);
    // The payee when the bank calls them otherwise (the saved person's
    // line says it already), then the bank and the account.
    final other = p.payee.isNotEmpty && ![name.toLowerCase(), p.smart?.name.toLowerCase()].contains(p.payee.toLowerCase()) && (p.account.isEmpty || !p.payee.contains(p.account));
    return _To(
      mark: TkFace(initialsOf(name), size: 38, name: name),
      name: name,
      where: [if (other) p.payee, [p.bankName, p.account].where((w) => w.isNotEmpty).join(' ')].where((w) => w.isNotEmpty).join('\n'),
    );
  }
}

/// What a purchase buys and whom for: the name the biller found, or for a
/// phone the airtime itself; the number masked and a meter's address.
class _BillTo extends StatelessWidget {
  const _BillTo({required this.payment});
  final Payment payment;

  @override
  Widget build(BuildContext context) {
    final p = payment;
    final look = TkLook.of(context);
    final name = billName(p);
    final what = billWhatShort(p);
    final address = (p.bill!.address ?? '').toString().trim();
    return _To(
      mark: Container(
        width: 38,
        height: 38,
        decoration: BoxDecoration(color: TkPaperLook.of(context).rule, shape: BoxShape.circle),
        alignment: Alignment.center,
        child: TkIcon(billIcon(p.bill!.category), size: 20, color: look.icon),
      ),
      name: name.isEmpty ? what : name,
      where: [if (name.isNotEmpty) what, [billWho(p), if (address.isNotEmpty) address].join(' · ')].join('\n'),
      said: name.isEmpty ? null : '${p.bill!.biller} says $name',
    );
  }
}

class _To extends StatelessWidget {
  const _To({required this.mark, required this.name, required this.where, this.said});
  final Widget mark;
  final String name, where;
  final String? said;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(padding: const EdgeInsets.only(top: 1), child: mark),
        const SizedBox(width: 11),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(name, semanticsLabel: said, style: tkText(size: 15.5, weight: 620, lineHeight: 1.35, color: t.text)),
              if (where.isNotEmpty) TkSlipSmall(where),
            ],
          ),
        ),
      ],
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

/// A receipt's words, or a "paid you" card's, as the slip's lines: who,
/// how much, what for, the day and the account. Null when they are not the
/// server's English sentence: the slip then says them whole.
({String who, String amount, String what, String on, String account})? payCardWords(String kind, String text) {
  const sum = r'(₦[\d,]+(?:\.\d{1,2})?)', day = r'(?: on (\d{1,2} \p{L}+ \d{4}))?';
  final m = RegExp(
    kind == 'receipt' ? '^Paid (.+?) $sum(?: for (.+?))?$day(?: · (.+?))?\\.?\$' : '^(.+?) paid you $sum(?: for (.+?))?$day(?:, to your account ending (\\d*))?\\.?\$',
    unicode: true,
  ).firstMatch(text.trim());
  if (m == null) return null;
  final what = m[3] ?? '';
  return (who: m[1]!, amount: m[2]!, what: what.isEmpty ? '' : what[0].toUpperCase() + what.substring(1), on: m[4] ?? '', account: m[5] ?? '');
}

/// A receipt sent into the chat, and what a staff member or a rider sees
/// when the business paid them: a till's receipt, its stamp Paid; one the
/// bank sent back, its figure struck and the stamp Came back.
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
    final w = payCardWords(kind, words);
    final look = TkTrayLook.of(context);
    return TkSlipFrame(
      label: '${receipt ? 'Receipt: ' : ''}$words${back ? '. Came back: it did not reach your account' : ''}',
      child: TkSlip(
        torn: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipHead(
              label: receipt ? 'Receipt' : 'Paid to you',
              figure: w?.amount ?? words,
              title: w == null,
              struck: back,
              end: receipt
                  ? const TkStamp('Paid')
                  : back
                  ? const TkStamp('Came back', tone: TkStampTone.bad)
                  : Container(
                      width: 36,
                      height: 36,
                      alignment: Alignment.center,
                      decoration: BoxDecoration(color: look.held, borderRadius: BorderRadius.circular(11)),
                      child: TkIcon('b-money-in', size: 20, stroke: 2, color: look.heldInk),
                    ),
            ),
            if (w != null) ...[
              const TkSlipRule(),
              TkSlipLine(receipt ? 'To' : 'From', w.who),
              if (w.what.isNotEmpty) TkSlipLine('For', w.what),
              if (w.on.isNotEmpty) TkSlipLine('On', w.on),
              if (w.account.isNotEmpty) TkSlipLine(receipt ? 'Account' : 'Your account', receipt ? w.account : '••${w.account}'),
            ],
            if (back) Padding(padding: const EdgeInsets.only(top: 4), child: TkSlipSmall('It did not reach your account', size: 14, ink: TkPaperLook.of(context).bad)),
            if (receipt && payment != null) TkSlipAnswers([slipAnswer('Open the payment', () => unawaited(openPayment(context, auth, payment!)))], start: true) else const SizedBox(height: 6),
          ],
        ),
      ),
    );
  }
}
