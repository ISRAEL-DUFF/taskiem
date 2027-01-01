// Pay from wallet on a linked supplier's bill, in the chat (the drawing "Pay
// in the chat", phone 2; docs/spec/invoices-and-money-log.md §6.7, "Paying
// in the chat" and "Pay from wallet, wallet to wallet"). The bill's card
// has two buttons: Pay by transfer and Pay from wallet ("Ask to pay from
// wallet" for staff whose payment goes for approval). Pay from wallet reads
// the bill (`pay_now`: wallet to wallet at once and free, or by bank with
// its fee), then the PIN sheet says who is paid, how much, how it goes, the
// wallet now and after, and, when a transfer number is open, that paying
// closes it; the PIN pays up to ₦100,000, the fingerprint (on the pad) up
// to ₦500,000, the passkey above. POST /v1/bills/{id}/pay-now with its
// Idempotency-Key answers paid, paying (the bill says how it ends: its card
// waits), failed (why, in words), or approval (who approves). A route that
// changed since the sheet showed it (409 route_changed) shows the sheet
// again with the new words.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../app/pay_key.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/modal.dart' show showTkToast, showTkToastOn;
import '../kit/open.dart' show TkOpen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bills_page.dart' show openBills;
import 'pin_pad.dart';
import 'words.dart' show naira;

/// Who approves, in words: "Tunde", "Tunde and Ada", "Tunde, Ada and Bola".
String approversWords(List<String> names) {
  final n = names.where((x) => x.trim().isNotEmpty).toList();
  if (n.isEmpty) return 'the owner';
  if (n.length == 1) return n.first;
  return '${n.sublist(0, n.length - 1).join(', ')} and ${n.last}';
}

/// The line the chat keeps after staff asked: "Sent to Tunde to approve".
String sentToApprove(List<String> names) => 'Sent to ${approversWords(names)} to approve';

/// The line under a bill while paying bills from the wallet waits for a
/// second person to approve it (four eyes): "Waiting for Tunde to approve
/// paying bills from your wallet".
String waitingToTurnOn(List<String> names) =>
    'Waiting for ${names.where((x) => x.trim().isNotEmpty).isEmpty ? 'a second person' : approversWords(names)} to approve paying bills from your wallet';

/// Said once, after the first payment turned paying bills from the wallet
/// on; its action opens Money › Bills.
const turnedOnWords = 'Paying bills from your wallet is now on.';
const turnedOnAction = 'Change it in Money › Bills';

/// Wallet to wallet, as the sheet says it.
const walletToWallet = 'Taskiem wallet to Taskiem wallet · Free · Arrives at once';

/// Said when a transfer number is open for the bill: its title, and the
/// rest under it.
const transferOpenTitle = 'You asked for a transfer number';
const transferOpenWords = 'Haven’t sent it? Paying from your wallet closes that number. Already sent it? Wait a minute: a transfer can take that long to show here.';

/// How much more the wallet needs before a bill can be paid from it.
String walletShort(int more) => 'Not enough in your wallet. Add ${naira(more)} to it, then pay this.';

/// Said first when how it goes changed since the sheet showed it.
const routeChangedTitle = 'How this payment goes has changed';
const routeChangedWords = 'Check it, then confirm again.';

/// The bank's note's title (its words, the server's, under it).
const byBankTitle = 'By bank transfer';

/// What the PIN sheet says over the pad: how it goes (wallet to wallet,
/// or the bank's words with its fee), the wallet now and after, and the
/// warning when a transfer number is open.
class BillPayHead extends StatelessWidget {
  const BillPayHead({super.key, required this.route, required this.amountKobo, this.balanceKobo, this.transferOpen = false, this.changed = false});

  final BillPayNow route;
  final int amountKobo;

  /// The wallet's balance now, when it was read.
  final int? balanceKobo;
  final bool transferOpen;

  /// The route changed since it was last shown: said first.
  final bool changed;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final wallet = route.route == 'wallet';
    // The notes in the kit's own (TkCallout): a title, the words under it
    // whole.
    Widget note(String icon, Color color, String title, String words) => Semantics(
      container: true,
      label: '$title. $words',
      excludeSemantics: true,
      child: TkCallout(leading: TkSquare(icon, color: color), title: title, sub: words, subLines: 6, color: color),
    );
    Widget row(String label, int kobo) => Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 6),
      child: MergeSemantics(
        child: Row(
          children: [
            Expanded(child: Text(label, style: tkText(size: 15, lineHeight: 1.35, color: t.muted))),
            Text(naira(kobo), style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: t.text)),
          ],
        ),
      ),
    );
    final fee = wallet ? 0 : (route.feeKobo ?? 0);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (changed) ...[
          note('b-alert', look.orange, routeChangedTitle, routeChangedWords),
          const SizedBox(height: 8),
        ],
        if (wallet)
          Semantics(
            label: walletToWallet,
            excludeSemantics: true,
            child: Row(
              children: [
                const SizedBox(width: 4),
                TkIcon('b-check', size: 18, stroke: 2.2, color: look.accent),
                const SizedBox(width: 8),
                Expanded(child: Text(walletToWallet, style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: look.accent))),
              ],
            ),
          )
        else
          note('b-bank', look.teal, byBankTitle, route.note),
        if (balanceKobo != null) ...[
          const SizedBox(height: 10),
          row('Wallet now', balanceKobo!),
          row('After paying', balanceKobo! - amountKobo - fee),
        ],
        if (transferOpen) ...[
          const SizedBox(height: 10),
          note('b-clock', look.orange, transferOpenTitle, transferOpenWords),
        ],
      ],
    );
  }
}

/// Over the PIN's limit (or with no PIN offered): the same head, and one
/// button for the passkey, the fingerprint beside it where this phone has
/// it. Answers the way chosen, or cancelled.
class BillProofSheet extends StatelessWidget {
  const BillProofSheet({super.key, required this.title, required this.line, required this.head, required this.passkey, required this.fingerprint});
  final String title, line;
  final Widget head;
  final bool passkey, fingerprint;

  @override
  Widget build(BuildContext context) => TkSheet(
    title: title,
    sub: line,
    fit: true,
    body: SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          head,
          const SizedBox(height: 16),
          if (fingerprint) TkCta(label: 'Pay with fingerprint', icon: 'fingerprint', waits: false, onTap: () => Navigator.of(context).pop(PinOutcome.fingerprint)),
          if (fingerprint && passkey) const SizedBox(height: 4),
          if (passkey)
            fingerprint
                ? TkTextButton(label: 'Use passkey', onTap: () => Navigator.of(context).pop(PinOutcome.passkey))
                : TkCta(label: 'Pay with passkey', waits: false, onTap: () => Navigator.of(context).pop(PinOutcome.passkey)),
        ],
      ),
    ),
  );
}

/// Said when a bill's payment got no answer: it may have been paid, and
/// asked again the server answers with the one it has.
const billNotKnown = 'Not known yet: it may have been paid. See the bill before you pay again; it is never paid twice.';

/// How the sheet asks for the proof (tests answer it themselves).
typedef BillPinPad = Future<PinOutcome> Function(BuildContext context, PinAsk ask);

/// Pay from wallet on [bill] (its id or number), from its card: the sheet,
/// then POST /v1/bills/{id}/pay-now. Answers what the server said, or null
/// when nothing was sent (cancelled, refused: said in a toast). [onAnswer]
/// is told before the toast.
Future<PayBillNowResponse?> payBillFromWallet(
  BuildContext context, {
  required Auth auth,
  required String bill,
  RequestKey? key,
  BillPinPad? pad,
}) async {
  final Bill b;
  try {
    // The sheet opens: the bank's fee asked for now (?quote=true), never
    // on the card's live reads.
    b = await auth.api.getBill(id: bill, quote: 'true');
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
  if (!context.mounted) return null;
  // What came of it is said even if the chat is left while it is sent.
  final over = Overlay.of(context, rootOverlay: true);
  void settings() {
    if (context.mounted) openBills(context, auth);
  }

  String wrong(Object e) => e is Offline || (e is ApiError && e.status >= 500) ? billNotKnown : errorWords(e);
  final requestKey = key ?? RequestKey(prefix: 'bill');
  var route = b.payNow;
  if (route == null || b.dueKobo <= 0) {
    showTkToast(context, b.dueKobo <= 0 ? 'Nothing is left to pay on ${b.reference}.' : 'This bill can’t be paid from your wallet now.');
    return null;
  }
  final approval = !(b.waysToPay ?? const []).contains('wallet_now');
  int? balance;
  if (!approval) {
    try {
      final v = (await auth.api.getPayBalance()).availableKobo;
      balance = v is num ? v.toInt() : null;
    } on Object {
      // The sheet shows no balance.
    }
  }
  // Read, and less than it takes: it would only be refused after the PIN.
  final needs = b.dueKobo + (route.route == 'wallet' ? 0 : (route.feeKobo ?? 0));
  if (balance != null && balance < needs) {
    showTkToastOn(over, walletShort(needs - balance), error: true);
    return null;
  }
  final transferOpen = const ['open', 'asking'].contains(b.transfer?.state);
  final title = 'Pay ${naira(b.dueKobo)} to ${b.supplierName}';
  final line = 'For bill ${b.reference} · From your Taskiem wallet';
  String? failure;

  Future<PayBillNowResponse> send({String? pin, PayBillNowRequestFingerprint? fingerprint, Map<String, dynamic>? passkey}) => auth.api.payBillNow(
    id: b.id,
    idempotencyKey: requestKey.of({'bill': b.id, 'amount': b.dueKobo, 'route': route!.route}),
    body: PayBillNowRequest(pin: pin, fingerprint: fingerprint, passkey: passkey, route: route!.route),
  );

  // Staff who cannot pay: sent for approval at once, nothing to confirm.
  if (approval || route.stepUp.isEmpty) {
    try {
      final r = await send();
      _said(over, r, b, settings);
      return r;
    } on Object catch (e) {
      showTkToastOn(over, approval ? errorWords(e) : wrong(e), error: true);
      return null;
    }
  }

  final fpKey = await payKeyHere(auth).catchError((Object _) => null);
  var changed = false;
  for (var round = 0; round < 3; round++) {
    if (!context.mounted) return null;
    final r = route!;
    PayBillNowResponse? answer;
    var again = false;
    // The server's refusals: a wrong PIN keeps the pad; a route that
    // changed shows the sheet again; any other is said once it closes.
    Future<PinAnswer> refused(ApiError e) async {
      final code = e.body['code'];
      if (code == 'pin_wrong') return PinWrong(e.message);
      if (code == 'route_changed' && e.body['pay_now'] is Map) {
        route = BillPayNow.fromJson((e.body['pay_now'] as Map).cast<String, dynamic>());
        again = true;
        return const PinStop();
      }
      failure = e.status >= 500 ? billNotKnown : e.message;
      return const PinStop();
    }

    final head = BillPayHead(route: r, amountKobo: b.dueKobo, balanceKobo: balance, transferOpen: transferOpen, changed: changed);
    final fingerprint = r.stepUp.contains('fingerprint') && fpKey != null;
    final passkey = r.stepUp.contains('passkey');
    PinOutcome outcome;
    if (r.stepUp.contains('pin')) {
      final ask = PinAsk(
        title: title,
        line: line,
        head: head,
        fingerprint: fingerprint,
        passkey: passkey,
        submit: (digits) async {
          try {
            answer = await send(pin: digits);
            return const PinOk();
          } on ApiError catch (e) {
            return refused(e);
          } on Object {
            // No answer: it may have been paid, so never "not paid".
            failure = billNotKnown;
            return const PinStop();
          }
        },
      );
      outcome = pad != null ? await pad(context, ask) : await askPin(context, ask);
    } else {
      outcome = await showTkSheet<PinOutcome>(
            context,
            (_) => TkAppLook(child: TkOpen(child: BillProofSheet(title: title, line: line, head: head, passkey: passkey, fingerprint: fingerprint))),
          ) ??
          PinOutcome.cancelled;
    }
    final answered = outcome == PinOutcome.done || outcome == PinOutcome.cancelled;
    if (!context.mounted && !answered) return null;
    try {
      switch (outcome) {
        case PinOutcome.fingerprint:
          answer = await send(fingerprint: await billFingerprintProof(auth, b.id, b.dueKobo));
        case PinOutcome.passkey:
          answer = await send(passkey: await passkeyProof(auth, 'money.pay', 'bill:${b.id}'));
        case PinOutcome.forgot:
          if (context.mounted) openPinSettings(context, auth);
          return null;
        case PinOutcome.done:
        case PinOutcome.cancelled:
          break;
      }
    } on ApiError catch (e) {
      await refused(e);
    } on PasskeyCancelled {
      return null;
    } on FingerprintCancelled {
      return null;
    } on Object catch (e) {
      failure = wrong(e);
    }
    if (answer != null) {
      requestKey.done();
      _said(over, answer!, b, settings);
      return answer;
    }
    if (again) {
      changed = true;
      continue;
    }
    if (failure != null) showTkToastOn(over, failure!, error: true);
    return null;
  }
  return null;
}

/// The toast after the server answered. The first payment, that turned
/// paying bills from the wallet on, says so, and where to change it.
void _said(OverlayState over, PayBillNowResponse r, Bill b, VoidCallback settings) {
  void on(String words) => showTkToastOn(over, '$words $turnedOnWords', action: turnedOnAction, onAction: settings);
  final first = r.turnedOn == true;
  switch (r.state) {
    case 'paid':
      first ? on('Paid.') : showTkToastOn(over, 'Paid ${naira(r.payment?.amountKobo ?? b.dueKobo)} to ${b.supplierName}');
    case 'paying':
      first ? on('Paying ${b.supplierName}.') : showTkToastOn(over, 'Paying ${b.supplierName}. The bill turns Paid when it lands.');
    case 'failed':
      showTkToastOn(over, r.reason ?? r.payment?.reason ?? 'Not paid. Nothing left your wallet.', error: true);
    case 'approval':
      first ? on('${sentToApprove(r.approvers ?? const [])}.') : showTkToastOn(over, sentToApprove(r.approvers ?? const []));
    case 'setup_approval':
      showTkToastOn(over, waitingToTurnOn(r.approvers ?? const []));
  }
}

/// The bills a linked chat shows, read live (GET /v1/bills/{id}) for their
/// cards' buttons and state: what is due, the ways to pay, a transfer
/// number open; a payment the server said is under way followed until the
/// bill reads paid; who staff sent it to for approval.
class BillsLive extends ChangeNotifier {
  BillsLive(this.auth, {this.every = const Duration(seconds: 3)});
  final Auth auth;
  final Duration every;

  final _bills = <String, Bill>{};
  final _asked = <String>{};
  final _failed = <String>{};
  final _paying = <String>{};
  final _sentTo = <String, String>{};
  final _timers = <String, Timer>{};
  bool _gone = false;

  /// The bill as last read; asks for it the first time.
  Bill? of(String id) {
    if (_asked.add(id)) unawaited(reload(id));
    return _bills[id];
  }

  /// As last read, never asking.
  Bill? known(String id) => _bills[id];

  /// It could not be read (an older server): the card keeps its old Pay.
  bool failed(String id) => _failed.contains(id);

  /// Paid from the wallet and still on its way (paying): as the bill says
  /// (`pending` paying), or as pay-now answered until it is read.
  bool paying(String id) => (_paying.contains(id) || _bills[id]?.pending?.state == 'paying') && _bills[id]?.status != 'paid';

  /// "Sent to Tunde to approve": as the bill says (`pending` approval), so
  /// it is there when the chat is opened again; what pay-now answered only
  /// until the bill is read. "Waiting for Tunde to approve paying bills
  /// from your wallet" (`pending` setup_approval) the same way.
  String? sentTo(String id) {
    final p = _bills[id]?.pending;
    if (p != null && p.state == 'approval') return sentToApprove(p.approvers ?? const []);
    if (p != null && p.state == 'setup_approval') return waitingToTurnOn(p.approvers ?? const []);
    return _sentTo[id];
  }

  /// The line under the bill's card while a payment from Taskiem is under
  /// way: "Sent to Tunde to approve", or "Paying…"; and since when, when
  /// the bill says.
  ({String words, DateTime? since})? pendingLine(String id) {
    final sent = sentTo(id);
    final p = _bills[id]?.pending;
    if (sent != null) return (words: sent, since: p?.state == 'approval' || p?.state == 'setup_approval' ? p!.since : null);
    if (p != null && p.state == 'paying' && _bills[id]?.status != 'paid') return (words: 'Paying…', since: p.since);
    return null;
  }

  Future<void> reload(String id) async {
    try {
      final b = await auth.api.getBill(id: id);
      _bills[id] = b;
      _failed.remove(id);
      // The bill is the truth now: the optimistic words give way to it.
      _sentTo.remove(id);
      // Ended (paid, or failed: nothing under way any more).
      if (b.status == 'paid' || (b.payingKobo == 0 && (b.dueKobo == 0 || b.pending == null))) _paying.remove(id);
      // A payment under way when the chat opened: followed until it ends.
      if (b.pending?.state == 'paying' && b.status != 'paid' && _paying.add(id)) _follow(id);
    } on Object {
      if (!_bills.containsKey(id)) _failed.add(id);
    }
    if (!_gone) notifyListeners();
  }

  /// What pay-now answered: paying is followed until the bill reads paid.
  void took(String id, PayBillNowResponse r) {
    switch (r.state) {
      case 'paying':
        _paying.add(id);
        _follow(id);
      case 'approval':
        _sentTo[id] = sentToApprove(r.approvers ?? const []);
      case 'setup_approval':
        _sentTo[id] = waitingToTurnOn(r.approvers ?? const []);
      case 'paid':
        _paying.remove(id);
    }
    if (!_gone) notifyListeners();
    unawaited(reload(id));
  }

  void _follow(String id, [int n = 0]) {
    _timers[id]?.cancel();
    if (n > 40) return;
    _timers[id] = Timer(every, () async {
      await reload(id);
      if (!_gone && paying(id)) _follow(id, n + 1);
    });
  }

  @override
  void dispose() {
    _gone = true;
    for (final t in _timers.values) {
      t.cancel();
    }
    super.dispose();
  }
}
