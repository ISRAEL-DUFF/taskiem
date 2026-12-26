// Pay from a message (paying people, phase 2; docs/spec/chat-pay-people.md
// "Pay one person", "Three ways in"): a message in one of the business's
// chats that holds a 10-digit account number gets a "Pay this account"
// chip under it, for those who may pay (money.pay). The words are checked
// here first (ten digits together), then read by Taskiem (POST
// /v1/payments/read): the number, the bank, the amount and the name the
// message gives, the business's saved account with that number, and its
// last payment to it. Tapping opens the Pay sheet filled in: the bank and
// number for an owner, the saved account for staff (who pay saved accounts
// only). A chip already paid says so, and pays again. An account not
// saved yet has "Save as…" beside it, for those who may manage the
// business's saved things (pay_save.dart): once saved, the chip says
// "Pay @name" and pays by it. "Add to the list" beside it keeps the
// reading on the person's list of people to pay (pay_collect.dart).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/icon.dart' show TkIcon;
import '../kit/motion.dart' show TkIn;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/slip.dart';
import '../kit/modal.dart' show showTkToast;
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'invoice_bank.dart' show bankShort;
import 'menu_card.dart' show catalogueOf;
import 'my_chat.dart' show sayFailure;
import 'pay_collect.dart' show MessageFrom, addReadingToList;
import 'pay_save.dart' show PaySaveSheet, PaySaved, maySaveFromMessages;
import 'pay_sheet.dart' show openPay, PaySheet, noAccountInPhoto;
import 'photo_text.dart' show PhotoAI, readChatPhoto, filledFromPhoto;
import 'words.dart' show naira;

/// Ten digits together (a space or a dash between them allowed), not
/// part of a longer number: what may be an account number.
final _tenDigits = RegExp(r'(?<![\d])\d(?:[ -]?\d){9}(?![\d])');

/// Whether the words may hold an account number: the quick check before
/// Taskiem reads them.
bool mayHoldAccount(String? text) => text != null && _tenDigits.hasMatch(text);

/// Whether this person is shown the chip: a business's, with money.pay.
bool mayPayFromMessages(Auth auth) => auth.me?.personal != true && auth.can('money.pay');

/// What Taskiem read of each message, by its id, kept while the app runs:
/// a thread scrolled or drawn again does not read it again.
final _reads = Expando<Map<String, Future<ReadPaymentResponse?>>>();

Future<ReadPaymentResponse?> _read(Auth auth, String id, String text) {
  final kept = _reads[auth.thisSession] ??= {};
  return kept[id] ??= auth.api.readPayment(body: ReadPaymentRequest(text: text)).then<ReadPaymentResponse?>((r) => r.found ? r : null).catchError((Object e) {
    // Too many read just now: no chip, and not asked again for this
    // message; anything else is asked again when it is next drawn.
    if (!(e is ApiError && e.status == 429)) kept.remove(id);
    return null;
  });
}

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// "Paid ₦45,000 on 3 Nov" (Lagos's day); "Sent" while the bank has not
/// said, "Waiting for an OK" over a limit.
String paidWords(ReadPaymentResponsePaid p) {
  final at = p.at?.toUtc().add(const Duration(hours: 1));
  final day = at == null ? '' : ' on ${at.day} ${_months[at.month - 1]}';
  final amount = naira(p.amountKobo ?? 0);
  return switch (p.status) {
    'paid' => 'Paid $amount$day',
    'waiting_ok' => 'Sent $amount for an OK$day',
    _ => 'Sent $amount$day',
  };
}

/// Naira as the Pay sheet's box takes it: 45000, or 450.50.
String _nairaTyped(int kobo) => kobo % 100 == 0 ? '${kobo ~/ 100}' : (kobo / 100).toStringAsFixed(2);

/// The catalogue's Pay forms this person may use (those with a passkey):
/// by account number (owners), and by the business's saved account.
typedef PayForms = ({ChatAction? account, ChatAction? person});

Future<PayForms> payFormsOf(Auth auth) async {
  final topics = await catalogueOf(auth).catchError((Object _) => <ChatTopic>[]);
  ChatAction? find(String id) => [for (final t in topics) ...t.actions].where((a) => a.id == id && a.confirm == 'passkey').firstOrNull;
  return (account: find('pay.account'), person: find('pay.person'));
}

/// Said when staff are shown an account not saved yet.
const askToSave = 'Ask an owner to save this account: then you can pay it.';

/// The Pay sheet's form for what Taskiem read ([r]), and what it starts
/// with: the number, bank and amount by account number for an owner; the
/// business's saved account with that number, by its @name, for staff
/// (who pay saved accounts only), or when [byName] (saved just now). Null
/// when neither can pay it (staff, and the account not saved).
({ChatAction action, Map<String, String> initial})? payFromReading(PayForms forms, ReadPaymentResponse r, {bool byName = false}) {
  final amount = (r.amountKobo ?? 0) >= 100 ? _nairaTyped(r.amountKobo!) : '';
  final payee = (r.payee ?? '').trim();
  // What it is for, when the message names one of the choices ("for
  // stock" is stock bought).
  final payFor = (r.payFor ?? '').trim();
  bool isFor(ChatField f) => f.kind == 'choice' && payFor.isNotEmpty && (f.choices ?? const <String>[]).contains(payFor);
  Map<String, String> byPayee(ChatAction action) => {
    for (final f in action.fields ?? const <ChatField>[])
      if (f.kind == 'payee')
        f.key: '@$payee'
      else if (f.kind == 'money' && amount.isNotEmpty)
        f.key: amount
      else if (isFor(f))
        f.key: payFor,
  };
  if (byName && forms.person != null && payee.isNotEmpty) return (action: forms.person!, initial: byPayee(forms.person!));
  if (forms.account case final a?) {
    return (
      action: a,
      initial: {
        for (final f in a.fields ?? const <ChatField>[])
          if (f.kind == 'account')
            f.key: r.accountNumber ?? ''
          else if (f.kind == 'bank' && (r.bankName ?? '').isNotEmpty)
            f.key: r.bankName!
          else if (f.kind == 'money' && amount.isNotEmpty)
            f.key: amount
          else if (isFor(f))
            f.key: payFor,
      },
    );
  }
  if (forms.person != null && payee.isNotEmpty) return (action: forms.person!, initial: byPayee(forms.person!));
  return null;
}

/// "Pay this account" on a photo in a chat ([path], where the chat
/// fetches it): read on the phone, the words read by Taskiem (`from:
/// "photo"`), and the Pay sheet opened filled in, as the chip under a
/// message opens it. Nothing found: read by Taskiem's AI unless an owner
/// turned that off, and its words read the same way.
Future<void> payFromChatPhoto(BuildContext context, Auth auth, String path) => _fromChatPhoto(context, auth, path, (r, forms) async {
  final fill = payFromReading(forms, r);
  if (fill == null) {
    showTkToast(context, askToSave);
    return;
  }
  if (r.unsure?.contains('account_number') ?? false) showTkToast(context, filledFromPhoto(unsure: true));
  await openPay<Payment>(context, (_) => PaySheet(auth: auth, action: fill.action, initial: fill.initial, from: 'message', said: r.name ?? '', saidIn: 'photo'),
  );
});

/// "Add to the list" on a photo in a chat: read as Pay this account reads
/// it, and the account put on the person's list of people to pay, from
/// [from] (that message).
Future<void> collectFromChatPhoto(BuildContext context, Auth auth, String path, MessageFrom from) =>
    _fromChatPhoto(context, auth, path, (r, forms) => addReadingToList(context, auth, forms, r, photoFrom(from)));

/// A chat photo's message as the list keeps it, as the web keeps it too:
/// kind photo, its chat `<kind>:<id>`, so the same photo added on two
/// devices is one row.
MessageFrom photoFrom(MessageFrom m) => (kind: 'photo', chat: '${m.kind}:${m.chat}', message: m.message, from: m.from);

/// A chat's photo read on the phone (with AI where the phone found nothing
/// and the business allows it), its words read by Taskiem, and [use] given
/// the account found.
Future<void> _fromChatPhoto(BuildContext context, Auth auth, String path, Future<void> Function(ReadPaymentResponse r, PayForms forms) use) async {
  final photo = await readChatPhoto(context, auth, path);
  if (photo == null || !context.mounted) return;
  if (await _payFromPhotoWords(context, auth, photo.words, use) || !context.mounted) return;
  final words = await PhotoAI(auth).read(context, photo, said: photo.words.isEmpty ? photo.noWords : noAccountInPhoto);
  if (words == null || !context.mounted) return;
  if (!await _payFromPhotoWords(context, auth, words, use) && context.mounted) showTkToast(context, noAccountInPhoto);
}

/// A photo's words read by Taskiem and [use] given what they hold: false
/// when they hold no account (nothing said), true when done or said.
Future<bool> _payFromPhotoWords(BuildContext context, Auth auth, String words, Future<void> Function(ReadPaymentResponse r, PayForms forms) use) async {
  if (words.isEmpty) return false;
  final ReadPaymentResponse r;
  final PayForms forms;
  try {
    r = await auth.api.readPayment(
      body: ReadPaymentRequest(text: words, from: 'photo'),
    );
    forms = await payFormsOf(auth);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return true;
  }
  if (!context.mounted) return true;
  if (!r.found) return false;
  if (forms.account == null && forms.person == null) {
    showTkToast(context, 'Paying is not set up for this business yet.');
    return true;
  }
  await use(r, forms);
  return true;
}

/// The slip clipped under a message that holds an account number (whose it
/// is, its bank and last four digits, the amount, and Pay this account):
/// nothing until Taskiem has read one in it.
class PayChip extends StatefulWidget {
  const PayChip({super.key, required this.auth, required this.id, required this.text, this.mine = false, this.from});
  final Auth auth;

  /// The message as the list of people to pay keeps it: with it, "Add to
  /// the list" beside Pay.
  final MessageFrom? from;

  /// The message's id and words.
  final String id;
  final String text;

  /// Sent by us: the chip on our side, as the bubble is.
  final bool mine;

  @override
  State<PayChip> createState() => _PayChipState();
}

class _PayChipState extends State<PayChip> {
  ReadPaymentResponse? _r;
  ChatAction? _account;
  ChatAction? _person;
  bool _opening = false;
  bool _savedHere = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    final auth = widget.auth;
    if (!mayPayFromMessages(auth) || !mayHoldAccount(widget.text)) return;
    final (:account, :person) = await payFormsOf(auth);
    // No Pay in the catalogue: no payments account, or not theirs to use.
    if (account == null && person == null) return;
    final r = await _read(auth, widget.id, widget.text);
    if (!mounted || r == null) return;
    setState(() => (_r = r, _account = account, _person = person));
  }

  /// Add to the list: the reading kept on the person's list of people to
  /// pay, paid by the same account Pay would use.
  Future<void> _collect() async {
    final r = _r;
    final from = widget.from;
    if (r == null || from == null || _opening) return;
    _opening = true;
    try {
      await addReadingToList(context, widget.auth, (account: _account, person: _person), r, from, byName: _savedHere);
    } finally {
      _opening = false;
    }
  }

  Future<void> _open() async {
    final r = _r;
    if (r == null || _opening) return;
    final fill = payFromReading((account: _account, person: _person), r, byName: _savedHere);
    if (fill == null) {
      showTkToast(context, askToSave);
      return;
    }
    final (:action, :initial) = fill;
    _opening = true;
    // From a linked business's chat: its diary line goes there (H7).
    final where = widget.from?.kind == 'link' ? widget.from!.chat : null;
    final paid = await openPay<Payment>(context, (_) => PaySheet(auth: widget.auth, action: action, initial: initial, from: 'message', said: r.name ?? '', where: where));
    _opening = false;
    if (paid == null || !mounted) return;
    // Read again: the chip says it was paid.
    _reads[widget.auth.thisSession]?.remove(widget.id);
    final again = await _read(widget.auth, widget.id, widget.text);
    if (mounted && again != null) setState(() => _r = again);
  }

  /// Save as…: the account kept in the business's saved things, and the
  /// chip says its @name from then on (the reading kept with it).
  Future<void> _save() async {
    final r = _r;
    if (r == null || _opening) return;
    _opening = true;
    final saved = await showTkOpenSheet<PaySaved>(context, (_) => PaySaveSheet(auth: widget.auth, reading: r));
    _opening = false;
    if (saved == null || !mounted) return;
    final now = ReadPaymentResponse(
      found: r.found,
      accountNumber: r.accountNumber,
      amountKobo: r.amountKobo,
      bankCode: r.bankCode,
      bankName: r.bankName,
      likely: r.likely,
      name: r.name,
      paid: r.paid,
      payee: saved.name,
    );
    (_reads[widget.auth.thisSession] ??= {})[widget.id] = Future.value(now);
    setState(() => (_r = now, _savedHere = true));
    showTkToast(context, 'Saved as @${saved.name}. ${saved.words}');
  }

  @override
  Widget build(BuildContext context) {
    final r = _r;
    if (r == null) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    final paid = r.paid;
    final staffAsk = _account == null && (r.payee ?? '').trim().isEmpty;
    final payee = (r.payee ?? '').trim();
    final who = payee.isEmpty ? 'this account' : '@$payee';
    final number = r.accountNumber ?? '';
    final semantics = [
      if (paid != null) '${paidWords(paid)}.',
      paid != null ? 'Pay $who again' : 'Pay $who',
      if (number.length == 10) 'ending ${number.substring(6)}',
    ].join(' ');
    final name = (r.name ?? '').trim();
    final title = name.isNotEmpty ? name : (payee.isNotEmpty ? '@$payee' : 'An account number');
    final bank = bankShort(r.bankName ?? '', number);
    final amount = (r.amountKobo ?? 0) > 0 ? Text(naira(r.amountKobo!), style: tkText(size: 17, weight: 660, lineHeight: 1.3, letterSpacing: -0.3, color: t.text)) : null;
    final large = MediaQuery.textScalerOf(context).scale(10) > 12;
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(title, style: tkText(size: 15.5, weight: 620, lineHeight: 1.3, color: t.text)),
        if (bank.isNotEmpty) Text(bank, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
        if (large && amount != null) amount,
      ],
    );
    final pay = slipAnswer(paid != null ? 'Pay again' : 'Pay $who', () => unawaited(_open()), said: staffAsk ? '$semantics. Ask an owner to save it first' : semantics);
    final answers = [
      if (maySaveFromMessages(widget.auth, r)) slipAnswer('Save as…', () => unawaited(_save()), said: 'Save as… this account, to pay it by a name', quiet: true),
      // Add to the list, where Pay could pay it (not for staff with an
      // account not saved yet), and not once paid.
      if (widget.from != null && !staffAsk && paid == null) slipAnswer('Add to the list', () => unawaited(_collect()), said: 'Add $who to your list of people to pay', quiet: true),
      pay,
    ];
    final slip = TkSlipFrame(
      width: 330,
      mine: widget.mine,
      child: Padding(
        padding: EdgeInsets.only(left: widget.mine ? 0 : 8, bottom: 5),
        child: TkSlipClip(
          child: TkSlip(
            top: 12,
            under: paid == null
                ? TkSlipFoot(answers: answers, spacing: 8, size: answers.length > 2 ? 13.9 : 15)
                : TkSlipFoot(
                    lead: ExcludeSemantics(
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          TkIcon('b-check', size: 17, stroke: 2.4, color: TkPaperLook.of(context).good),
                          const SizedBox(width: 6),
                          Flexible(child: Text(paidWords(paid), style: tkText(size: 14.6, weight: 500, lineHeight: 1.3, color: t.text))),
                        ],
                      ),
                    ),
                    answers: answers,
                    spacing: 8,
                  ),
            child: Padding(
              padding: const EdgeInsets.only(left: 23),
              child: Row(children: [Expanded(child: words), if (!large && amount != null) ...[const SizedBox(width: 10), amount]]),
            ),
          ),
        ),
      ),
    );
    // Clipped on once it is read, a moment after the message.
    return TkIn(duration: const Duration(milliseconds: 260), dy: -4, child: slip);
  }
}
