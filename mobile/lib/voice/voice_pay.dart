// Paying by voice (docs/spec/voice.md §38): "send 2k to @mum" said, one
// sheet to check it (the amount, the bank's name for the account, the words
// heard) with the PIN pad on it. The voice never pays: the PIN, the
// fingerprint or the passkey does. It opens by itself only when the person
// is still where they spoke, within half a minute; later, the quiet line
// and To sort lead to the same sheet. A payment said waits one hour, then
// is prepared again. Two accounts saved: asked which first.

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../chat/bills.dart' show BuyBillPage, billIcon, billName, billWhatShort, billWho;
import '../chat/chats.dart' show ChatAvatar;
import '../chat/groups.dart' show pickOneOf;
import '../chat/pay_chip.dart' show payFormsOf, payFromReading;
import '../chat/pay_confirm.dart';
import '../chat/pay_sheet.dart' show PaySheet, PaymentSheet, openPay, payPurposes, payNameWarning, paymentName, paymentSentWords, paymentWhere;
import '../chat/pin_pad.dart';
import '../chat/bill_pay_now.dart' show BillProofSheet;
import '../chat/words.dart' show clock, naira;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/open.dart';
import '../kit/look.dart' show tkFigure;
import '../kit/mobile.dart' show TkFormSheet, tkPush;
import '../kit/modal.dart' show showTkToast, showTkToastOn;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/open_settings.dart' show TkAsks;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_command.dart' show VoiceCommandPage;
import 'voice_mic.dart' show PhoneRecorder, VoiceRecorder, showAnswering;
import 'voice_pay_ask.dart';
import 'voice_queue.dart';

/// A command's payment that ran out of its hour (`payment.ran_out`).
bool voicePayRanOut(VoiceCommand c) => c.state == 'ready_to_pay' && (c.j['payment'] as Map?)?['ran_out'] == true;

/// The button's words for a payment said: Pay, or Prepare it again.
String voicePayWords(VoiceCommand c) => voicePayRanOut(c) ? 'Prepare it again' : 'Pay';

/// Which of its answers a payment's question can be tapped from: the
/// accounts or people offered, never Continue in chat.
List<({String label, String value})> voicePayChoices(VoiceCommand c) => [
  if (c.state == 'unsorted' && (c.action.startsWith('pay.') || c.action == 'bills.buy'))
    for (final x in c.choices)
      if (x.value != 'continue') x,
];

/// Whether what was said is a payment this person can go on with now: one
/// ready to pay, or one that only asks for one thing (which account, how
/// much, which bank, a number misheard).
bool voicePayOpens(Auth auth, VoiceCommand c) =>
    c.canSort && c.parts == 1 && auth.can('money.pay') && ((c.state == 'ready_to_pay' && c.j['made_id'] is String) || voicePayChoices(c).isNotEmpty || payAskOf(c) != null);

/// Whether its sheet opens by itself: the last thing said, within half a
/// minute, the person still on the tab they said it on ([where]), nothing
/// open over it, no keyboard, and not talking again.
bool voicePayNow(BuildContext context, VoiceQueue queue, VoiceCommand c, String where) =>
    voicePayOpens(queue.auth, c) &&
    queue.justSaidOn(c.id) == where &&
    queue.micInUse == 0 &&
    ModalRoute.of(context)?.isCurrent == true &&
    View.of(context).viewInsets.bottom == 0;

/// Opens the payment [command] said: which account first when it asks,
/// then the sheet that pays it.
Future<void> openVoicePay(BuildContext context, Auth auth, VoiceCommand command, {void Function(String path)? onOpenPath, VoiceRecorder Function()? recorder}) async {
  VoiceCommand? c = command;
  for (var asked = 0; c != null && c.state != 'ready_to_pay'; asked++) {
    if (asked > 0 && c.reading) {
      // Taken, and still being read: not said again.
      if (context.mounted) showTkToast(context, 'Your answer is still being read. It is in your voice notes.');
      return;
    }
    if (voicePayChoices(c).isEmpty && payAskOf(c) == null || asked > 7) {
      if (!context.mounted) return;
      if (c.answerable) {
        await tkPush<void>(context, VoiceCommandPage(auth: auth, command: c, onOpenPath: onOpenPath));
      } else if (asked > 0) {
        // The answer ended it with nothing to pay: said why.
        final why = c.j['line'];
        showTkToast(context, why is String && why.isNotEmpty ? why : 'It could not be prepared. Say it again.', error: true);
      }
      return;
    }
    if (!context.mounted) return;
    c = await _which(context, auth, c, recorder ?? PhoneRecorder.new);
  }
  final id = c?.j['made_id'];
  if (id is! String || !context.mounted) return;
  await _payIt(context, auth, id, onOpenPath);
}

const _sayIt = 'say';

/// The one thing it asks: which account, or what it still needs (§39); a
/// tap, typed or said. What it came to, or null when put away (it waits in
/// To sort).
Future<VoiceCommand?> _which(BuildContext context, Auth auth, VoiceCommand c, VoiceRecorder Function() recorder, {String? problem}) async {
  final PayAnswer? picked;
  final ask = payAskOf(c);
  if (ask != null) {
    String? wallet;
    if (ask.need == 'amount') {
      try {
        wallet = _fromBalance(await auth.api.getPayBalance());
      } on Object {
        // The sheet shows no balance.
      }
      if (!context.mounted) return null;
    }
    picked = await askPayNeed(context, auth, c, wallet: wallet, problem: problem);
  } else {
    final v = await _pickAccount(context, c);
    picked = v == null ? null : (value: v == _sayIt ? null : v, words: null, say: v == _sayIt);
  }
  if (picked == null || !context.mounted) return null;
  try {
    final Object? res;
    if (picked.say) {
      Uint8List? said;
      await showAnswering(context, question: c.question, recorder: recorder(), onKept: (b, _) => said = b);
      final b = said;
      // Nothing said: the question again.
      if (b == null) return c;
      res = await auth.transport.upload('$voiceApi/${c.id}/answer', bytes: b, filename: 'answer.m4a', type: 'audio/mp4', endsSession: false);
    } else {
      res = await auth.transport.send('POST', '$voiceApi/${c.id}/answer', body: {'value': ?picked.value, 'words': ?picked.words});
    }
    var now = VoiceCommand((res as Map).cast<String, dynamic>());
    // An answer still being read is followed for a while.
    for (var i = 0; now.reading && i < 15; i++) {
      await Future<void>.delayed(const Duration(seconds: 1));
      final list = await auth.transport.send('GET', '$voiceApi?ids=${c.id}');
      final got = (list is Map ? list['commands'] as List? : null)?.firstOrNull;
      if (got is Map) now = VoiceCommand(got.cast<String, dynamic>());
    }
    return now;
  } on ApiError catch (e) {
    if (!context.mounted) return null;
    // Not an answer ("the usual one" for a bank): asked again, with why.
    if (e.status == 400 && ask != null) return _which(context, auth, c, recorder, problem: e.message);
    showTkToast(context, e.message, error: true);
    return null;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
}

/// Which of the accounts saved: its value, [_sayIt], or null.
Future<String?> _pickAccount(BuildContext context, VoiceCommand c) {
  final kobo = (c.j['amount_kobo'] as num?)?.toInt() ?? 0;
  return pickOneOf(
    context,
    title: c.question,
    icon: 'b-bank',
    icons: const {_sayIt: 'b-mic'},
    open: true,
    choices: [
      for (final x in voicePayChoices(c))
        // "Opay: OPay ••5678": its label, then the account.
        if (x.label.indexOf(': ') case final i when i > 0) (x.value, x.label.substring(0, i), x.label.substring(i + 2)) else (x.value, x.label, ''),
      (_sayIt, 'Say which one', ''),
    ],
    note: kobo > 0 ? 'Sending ${naira(kobo)}.' : null,
  );
}

String _fromBalance(GetPayBalanceResponse b) =>
    [if (b.wallet || b.from.isEmpty) 'From your wallet' else 'From ${b.from}', if (b.availableKobo is num) naira((b.availableKobo as num).toInt())].join(' · ');

/// The payment [id], checked and paid on its sheet; prepared again first
/// when its hour is up.
Future<void> _payIt(BuildContext context, Auth auth, String id, void Function(String path)? onOpenPath) async {
  Payment p;
  try {
    p = (await auth.api.getPayment(id: id)).payment;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return;
  }
  GetPayBalanceResponse? balance;
  try {
    balance = await auth.api.getPayBalance();
  } on Object {
    // The sheet shows no balance.
  }
  while (true) {
    if (!context.mounted) return;
    if (p.status != 'prepared') {
      // Paid or cancelled meanwhile: the payment as it is.
      await openPay<Payment>(context, (_) => PaymentSheet(auth: auth, payment: p));
      return;
    }
    if (p.ranOut == true) {
      final next = await showTkOpenSheet<Payment>(context, (_) => RanOutSheet(auth: auth, payment: p));
      if (next == null) return;
      p = next;
      continue;
    }
    // The page may be left while the PIN is checked: what came of it is
    // said all the same.
    final over = Overlay.of(context, rootOverlay: true);
    final (:paid, :ranOut) = await _sheet(context, auth, p, balance, over);
    if (ranOut != null) {
      p = ranOut;
      continue;
    }
    if (paid != null) {
      final account = p.voice?.account ?? '', name = p.voice?.saveAs ?? '';
      if (context.mounted && account.isNotEmpty && name.isNotEmpty && !const {'waiting_ok', 'failed', 'rejected', 'reversed', 'cancelled'}.contains(paid.status)) {
        final sent = '${naira(paid.amountKobo)} sent to ${nameWritten(paid.payee)}';
        final kept = await showTkOpenSheet<String>(context, (_) => SaveAccountSheet(auth: auth, payment: p, account: account, name: name, sent: sent));
        if (kept != null && context.mounted) showTkToast(context, 'Saved as @$kept');
        return;
      }
      final what = p.bill == null ? '${naira(paid.amountKobo)} to ${nameWritten(paid.payee)}' : '${naira(paid.amountKobo)} ${billWhatShort(paid)}';
      showTkToastOn(over, '$what. ${paymentSentWords(paid)}', action: onOpenPath == null ? null : 'See', onAction: onOpenPath == null ? null : () => onOpenPath('/payments/${paid.id}'));
    }
    return;
  }
}

/// The sheet, again after a way that could not pay it (its words shown),
/// until it is paid or put away. [ranOut] when its hour ended meanwhile.
Future<({Payment? paid, Payment? ranOut})> _sheet(BuildContext context, Auth auth, Payment p, GetPayBalanceResponse? balance, OverlayState over) async {
  const nothing = (paid: null, ranOut: null);
  final c = PayConfirm(auth, p);
  try {
    await c.look();
    // The same payment in the last day: said on the sheet, then asked how
    // it is confirmed.
    if (c.again && c.pinOffered == null) await c.look();
    final what = p.bill == null ? 'Send to ${nameWritten(p.payee)}' : 'Buy ${billWhatShort(p)}';
    final line = _fromWords(p, balance);
    String? problem;
    while (true) {
      if (!context.mounted) return nothing;
      if (c.pinOffered == null) {
        // The server did not say how it is confirmed (no connection).
        showTkToast(context, c.error ?? 'Could not check this payment. Try again.', error: true);
        return nothing;
      }
      var change = false;
      Widget head(String? why) => VoicePayHead(
        payment: c.payment,
        again: c.again ? (c.againWords ?? 'You paid them ${naira(p.amountKobo)} in the last day') : null,
        problem: why,
        onChange: (sheet) {
          change = true;
          Navigator.of(sheet).pop(PinOutcome.cancelled);
        },
      );
      PinOutcome? how;
      // The PIN could not pay it (locked, over its limit): another way.
      var stopped = false;
      final Payment? paid;
      if (c.pinOffered == true) {
        final said = problem;
        c.pinPad = (ask) async {
          if (!context.mounted) return PinOutcome.cancelled;
          how = await askPin(
            context,
            PinAsk(
              title: what,
              line: line,
              head: head(said),
              tight: true,
              note: ask.fingerprint ? 'Or use your fingerprint' : null,
              fingerprint: ask.fingerprint,
              passkey: ask.passkey,
              passkeyWords: 'Use passkey',
              submit: (digits) async {
                final a = await ask.submit(digits);
                stopped = a is PinStop;
                return a;
              },
            ),
          );
          return how!;
        };
        c.pick(PayWay.pin);
        paid = await c.pay();
      } else {
        final passkey = c.passkeyHere && c.way != PayWay.none;
        if (!passkey && !c.fingerprintFits) {
          // Nothing on this phone pays it: its own page says how.
          await openPay<Payment>(context, (_) => PaymentSheet(auth: auth, payment: c.payment));
          return nothing;
        }
        how = await showTkSheet<PinOutcome>(
          context,
          (_) => TkAppLook(
            child: TkOpen(
              child: BillProofSheet(title: what, line: line, head: head(problem ?? (c.fingerprintFits ? null : c.passkeyWhy)), passkey: passkey, fingerprint: c.fingerprintFits),
            ),
          ),
        );
        if (how == PinOutcome.fingerprint || how == PinOutcome.passkey) {
          c.pick(how == PinOutcome.fingerprint ? PayWay.fingerprint : PayWay.passkey);
          paid = await c.pay();
        } else {
          paid = null;
        }
      }
      // Found failed (its answer had been lost): its own page says so.
      if (paid != null && const {'failed', 'rejected', 'reversed'}.contains(paid.status)) return (paid: null, ranOut: paid);
      if (paid != null) return (paid: paid, ranOut: null);
      if (!context.mounted) {
        if (c.error != null) showTkToastOn(over, '${c.errorTitle}: ${c.error}', error: true);
        return nothing;
      }
      if (change && c.unknown && !stopped) {
        // It may have gone: the form would pay it a second time.
        showTkToast(context, payNotKnown, error: true);
        return nothing;
      }
      if (change && !c.unknown) {
        await _change(context, auth, c.payment);
        return nothing;
      }
      if (how == PinOutcome.forgot) {
        openPinSettings(context, auth);
        return nothing;
      }
      if ((how == null || how == PinOutcome.cancelled) && !stopped) return nothing; // Put away: it waits in To sort.
      problem = c.error ?? (stopped ? c.why : (how == PinOutcome.fingerprint && !c.fingerprintFits ? 'Your fingerprint can’t pay this one now.' : null));
      if (c.error != null) {
        // Refused: its hour may have ended, or it was paid elsewhere.
        try {
          final now = (await auth.api.getPayment(id: p.id)).payment;
          if (now.ranOut == true || now.status != 'prepared') return (paid: null, ranOut: now);
        } on Object {
          // The sheet says what went wrong.
        }
      }
    }
  } finally {
    c.dispose();
  }
}

/// "From your wallet · ₦186,500", and the fee when there is one.
String _fromWords(Payment p, GetPayBalanceResponse? b) {
  final v = b?.availableKobo ?? p.balanceKobo;
  final fee = p.route == 'wallet' ? null : p.feeQuoteKobo;
  return [
    if (b == null || b.wallet || b.from.isEmpty) 'From your wallet' else 'From ${b.from}',
    if (v is num) naira(v.toInt()),
    if (fee is num && fee > 0) '${naira(fee.toInt())} fee',
  ].join(' · ');
}

/// Change: the usual form, filled in with what was heard; once that one is
/// sent, the one said is let go.
Future<void> _change(BuildContext context, Auth auth, Payment p) async {
  try {
    final Widget page;
    final bill = p.bill;
    if (bill != null) {
      page = BuyBillPage(auth: auth, category: bill.category, from: 'tools');
    } else {
      final forms = await payFormsOf(auth);
      var name = p.smart?.name ?? '';
      if (name.isEmpty && p.savedId is String) {
        name = (await auth.api.listSaved()).saved.where((s) => s.id == p.savedId || (s.parts ?? const []).any((x) => x.id == p.savedId)).firstOrNull?.name ?? '';
      }
      final payFor = payPurposes.where((x) => x.$2 == p.purpose && x.$2 != 'other').firstOrNull?.$1;
      var r = ReadPaymentResponse(found: true, payee: name, amountKobo: p.amountKobo, payFor: payFor);
      final said = p.voice?.account ?? '';
      if (name.isEmpty && said.isNotEmpty) {
        r = ReadPaymentResponse(found: true, accountNumber: said, bankName: p.bankName, amountKobo: p.amountKobo, payFor: payFor);
      } else if (name.isEmpty) {
        // Read again from the words heard (the payment only shows its last
        // digits).
        final read = await auth.api.readPayment(body: ReadPaymentRequest(text: p.voice?.heard ?? ''));
        r = ReadPaymentResponse(found: read.found, accountNumber: read.accountNumber, bankName: read.bankName ?? p.bankName, amountKobo: p.amountKobo, payFor: payFor);
      }
      final fill = payFromReading(forms, r, byName: name.isNotEmpty);
      if (!context.mounted) return;
      if (fill == null) {
        showTkToast(context, 'Say it again, or pay from Send on your wallet.');
        return;
      }
      page = PaySheet(auth: auth, action: fill.action, initial: fill.initial, from: 'tools');
    }
    if (!context.mounted) return;
    final sent = await openPay<Payment>(context, (_) => page);
    if (sent != null) await auth.api.cancelPayment(id: p.id);
  } on ApiError catch (e) {
    if (e.status != 409 && context.mounted) showTkToast(context, e.message, error: true);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
  }
}

/// Over the pad: the amount, who gets it as their bank has them, what to
/// look at first, and the words heard with Change.
class VoicePayHead extends StatelessWidget {
  const VoicePayHead({super.key, required this.payment, required this.onChange, this.again, this.problem});
  final Payment payment;

  /// Change pressed, with the sheet's own context to close it.
  final void Function(BuildContext sheet) onChange;

  /// The same payment made in the last day, in words.
  final String? again;

  /// Why the last way did not pay it.
  final String? problem;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = payment;
    final bill = p.bill;
    final amount = naira(p.amountKobo);
    final name = bill == null ? paymentName(p) : (billName(p).isEmpty ? billWhatShort(p) : billName(p));
    // A number said, not a saved account: in full and large, to check by
    // eye against the one they gave.
    final account = p.voice?.account ?? '';
    final where = account.isNotEmpty ? p.bankName : (bill != null ? billWho(p) : paymentWhere(p));
    final guess = bill?.networkGuess is String ? (bill!.networkGuess as String).trim() : '';
    final heard = p.voice?.heard ?? '';
    Widget warn(String words, {bool danger = false}) => Padding(
      padding: const EdgeInsets.only(top: 12),
      child: MergeSemantics(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(padding: const EdgeInsets.only(top: 1), child: TkIcon('b-alert', size: 18, stroke: 2, color: danger ? t.danger : look.orangeInk)),
            const SizedBox(width: 8),
            Expanded(child: Text(words, style: tkText(size: 14, lineHeight: 1.4, color: danger ? t.danger : look.orangeInk))),
          ],
        ),
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        Semantics(
          container: true,
          label: '$amount to $name. $where.${account.isEmpty ? '' : ' ${bill == null ? 'Account number' : 'Number'} ${groupedNumber(account)}.'}',
          excludeSemantics: true,
          child: Column(
            children: [
              FittedBox(fit: BoxFit.scaleDown, child: Text(amount, maxLines: 1, style: tkFigure(context, size: 30))),
              const SizedBox(height: 12),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  if (bill == null) ChatAvatar(name: name, size: 40) else TkIcon(billIcon(bill.category), size: 26, stroke: 1.9, color: look.icon),
                  const SizedBox(width: 10),
                  Flexible(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(name, style: tkText(size: 16, weight: 600, color: t.text)),
                        Text(where, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                      ],
                    ),
                  ),
                ],
              ),
              if (account.isNotEmpty) ...[
                const SizedBox(height: 10),
                FittedBox(fit: BoxFit.scaleDown, child: Text(groupedNumber(account), maxLines: 1, style: tkFigure(context, size: 24))),
              ],
            ],
          ),
        ),
        if (problem != null) warn(problem!, danger: true),
        if (p.voice?.check != null) warn(p.voice!.check!),
        if (payNameWarning(p) case final w?) warn(w, danger: true),
        if (p.changedAccount == true) warn('The account changed since they were last paid. Check the new number with them by phone first.', danger: true),
        if (p.firstPayment == true && bill == null) warn(account.isEmpty ? 'First payment to this account. Check the name with them.' : 'First payment to this account. Check the name and number.'),
        if (guess.isNotEmpty) warn('The number looks like a $guess number; this buys ${bill!.biller}.'),
        if (again != null) warn('$again. Pay again only if this is a second payment.'),
        const SizedBox(height: 14),
        HeardWords(heard, onChange: () => onChange(context)),
      ],
    );
  }
}

/// Its hour is up: nothing was sent, and it is prepared again in a tap (a
/// new payment, the account checked again).
class RanOutSheet extends StatefulWidget {
  const RanOutSheet({super.key, required this.auth, required this.payment});
  final Auth auth;
  final Payment payment;

  @override
  State<RanOutSheet> createState() => _RanOutSheetState();
}

class _RanOutSheetState extends State<RanOutSheet> {
  bool _busy = false;

  Future<void> _again() async {
    setState(() => _busy = true);
    try {
      final p = (await widget.auth.api.payAgain(id: widget.payment.id)).payment;
      if (mounted) Navigator.of(context).pop(p);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _busy = false);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = widget.payment;
    final what = p.bill == null ? '${naira(p.amountKobo)} to ${p.payee}' : '${naira(p.amountKobo)} ${billWhatShort(p)}';
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: 'This payment ran out',
      action: _busy ? 'Preparing…' : 'Prepare it again',
      onAction: _busy ? null : () => unawaited(_again()),
      second: 'Not now',
      onSecond: () => Navigator.of(context).pop(),
      children: [TkAsks(icon: 'b-clock', title: what, words: 'Said at ${clock(p.voice?.saidAt ?? p.createdAt)}. A payment you say waits 1 hour. Nothing was sent.')],
    );
  }
}
