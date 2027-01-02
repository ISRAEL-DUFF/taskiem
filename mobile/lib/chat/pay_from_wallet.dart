// Pay from my wallet (docs/spec/personal-money.md §10.1, phase 5): an order
// of the person's, an invoice a business sent them, or a share card a
// friend sent them, paid from the person's own Taskiem wallet. The server
// says where it may be offered (`pay_from_wallet` on the orders, the pay
// links, an invoice's transfer, the business chat's cards and the share
// cards of people chats and groups); the button sits beside the pay link,
// the transfer and Mark as paid, which stay.
//
// Pressing it prepares the payment (POST /v1/me/payments with what is
// paid and the amount the person saw, and its Idempotency-Key: Try again
// is the same request), then confirms it as every payment on You is
// confirmed: the Pay sheet's own confirm (PaymentSheet: the fingerprint,
// the PIN, the passkey; Cancel, Try again, the receipt). Wallet to wallet
// or by bank, it looks the same to the person. Refused, it is said in
// plain words (the title by its code, the line the server's own).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show errorWords;
import '../kit/open.dart';
import '../kit/open_settings.dart' show TkAsks, TkMiddleWords, TkWorking;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/theme.dart';
import 'pay_sheet.dart' show PaymentSheet, openPay;
import 'together.dart' show TogetherHome, togetherCareful, togetherKept;
import 'words.dart' show naira;
import 'you_wallet.dart' show youRefusalTitle;

/// The button's words, everywhere it is.
const payFromWalletWords = 'Pay from my wallet';

/// What a wallet pays: one of the person's orders, an invoice sent to
/// them, or a share card sent to them; and its words for the page.
class WalletPays {
  /// One of the person's own orders ([business]: its business's id).
  WalletPays.order({required String business, required String reference, String? what})
    : order = YouCreatePaymentRequestOrder(businessId: business, reference: reference),
      invoice = null,
      share = null,
      what = what ?? 'Order $reference',
      app = null,
      together = null,
      to = '';

  /// An invoice the business sent, in the person's chat with it.
  WalletPays.invoice({required String chat, required String invoice, String? what})
    : order = null,
      invoice = YouCreatePaymentRequestInvoice(chatId: chat, invoiceId: invoice),
      share = null,
      what = what ?? 'An invoice',
      app = null,
      together = null,
      to = '';

  /// A share card in a people chat ([chat]: the person's copy) or a group.
  WalletPays.share({String? chat, String? group, required String message, String? what})
    : assert((chat == null) != (group == null)),
      order = null,
      invoice = null,
      share = YouCreatePaymentRequestShare(chatId: chat, groupId: group, messageId: message),
      what = what ?? 'Your share',
      app = null,
      together = null,
      to = '';

  /// What a company's app asked for ([payment]); [to] is its registered
  /// name, as Taskiem checked it.
  WalletPays.app({required String payment, required this.what, required this.to})
    : order = null,
      invoice = null,
      share = null,
      together = null,
      app = YouCreatePaymentRequestApp(paymentId: payment);

  /// [home]'s share of a bill the group pays together (pay-together.md
  /// §5.4): what to know first, and where the money is kept.
  WalletPays.together({required Together bill, required TogetherHome home})
    : order = null,
      invoice = null,
      share = null,
      app = null,
      together = YouCreatePaymentRequestTogether(groupId: bill.groupId, id: bill.id, unitId: home.unit),
      what = '${home.mine ? 'Your share' : 'Share for ${home.name}'}: ${bill.title}',
      to = '' {
    lines.add(('Goes to', bill.payee?.name ?? ''));
    notes.addAll([for (final w in togetherCareful(bill)) (words: w, care: true), (words: togetherKept(bill), care: false)]);
  }

  final YouCreatePaymentRequestTogether? together;

  /// More to say of it as it is confirmed: a line each in its details, and
  /// notes under them ([care]: to look at first).
  final List<(String, String)> lines = [];
  final List<({String words, bool care})> notes = [];

  final YouCreatePaymentRequestApp? app;

  /// Who is paid, checked by Taskiem; empty when nothing says so.
  final String to;
  final YouCreatePaymentRequestOrder? order;
  final YouCreatePaymentRequestInvoice? invoice;
  final YouCreatePaymentRequestShare? share;

  /// "Order MK-1042", "Invoice INV-0007", "Your share for the cake".
  final String what;

  /// What is due on it now, read again (an order's or an invoice's own
  /// page); null when it cannot be read, or for a share (its card's amount
  /// does not change).
  Future<int?> dueNow(Auth auth) async {
    try {
      final o = order, i = invoice;
      if (o != null) return (await auth.api.myOrder(business: o.businessId, reference: o.reference)).dueKobo;
      if (i != null) return (await auth.api.getMyInvoiceTransfer(id: i.chatId, invoice: i.invoiceId)).dueKobo;
    } on Object {
      // Not read: Back, as before.
    }
    return null;
  }

  /// The request: what is paid, the amount the person saw (409
  /// `amount_changed` when it is not what is due now), from a card.
  YouCreatePaymentRequest body(int? amountKobo) => YouCreatePaymentRequest(order: order, invoice: invoice, share: share, app: app, together: together, amountKobo: amountKobo, from: 'card');
}

/// A refusal of paying something from the wallet, titled by its code
/// (api/you_pays.go); null for a code that is not one of these.
String? youPaysTitle(Object? code) => switch (code) {
  'already_paid' => 'Paid already',
  'being_paid' => 'Being paid now',
  'closed' => 'No longer open',
  'not_payable' => 'Not paid from a wallet',
  'other_currency' => 'Not in naira',
  'amount_changed' => 'The amount changed',
  'changed' => 'It changed: nothing was sent',
  'no_account' || 'no_way' => 'Not payable from your wallet',
  'own_share' => 'Your own share',
  'not_a_share' => 'Not a share',
  'not_accepted' => 'Accept the chat first',
  'blocked' => 'Blocked',
  'not_your_share' => 'Not your share',
  'not_found' => 'Not found',
  'earlier' => 'An earlier order',
  'area_off' => 'Not taking orders now',
  // An order invoiced: paid through its invoice (the server's words name it).
  'invoiced' => 'Pay the invoice instead',
  'app_day_limit' => 'Over what you allow in a day',
  _ => null,
};

/// What a refusal leaves to do: these are final for this thing as it is
/// now (Try again would be refused the same way); anything else (the
/// network, a limit, another payment on its way) may go on Try again.
const _final = {
  'already_paid', 'closed', 'not_payable', 'other_currency', 'amount_changed', 'no_account', 'no_way', 'own_share', 'not_a_share', //
  'not_accepted', 'blocked', 'not_your_share', 'not_found', 'earlier', 'area_off', 'no_wallet', 'wallet_closed', 'on_hold', 'payouts_held', 'key_reused', 'invoiced', 'app_day_limit',
};

/// Pays [what] from the person's own wallet over [context]: prepared with
/// [amountKobo] (what the person saw), then checked and paid on the
/// payment's page. [auth] is the person's (its `you` pays). The payment
/// once sent, else null; the caller reads what it pays again either way.
///
/// One at a time: a second press while one is open (a double tap) opens
/// nothing, so one press is one page and one key.
Future<Payment?> payFromWallet(BuildContext context, Auth auth, WalletPays what, {int? amountKobo}) async {
  if (walletPayOpen) return null;
  walletPayOpen = true;
  try {
    return await openPay<Payment>(context, (_) => WalletPayPage(auth: auth.you, what: what, amountKobo: amountKobo));
  } finally {
    walletPayOpen = false;
  }
}

/// Whether a "Pay from my wallet" page is open (or opening) now.
bool walletPayOpen = false;

/// Prepares a payment of [what], then is its payment's page (the Pay
/// sheet's own confirm); refused, says why with Try again where it may go.
class WalletPayPage extends StatefulWidget {
  const WalletPayPage({super.key, required this.auth, required this.what, this.amountKobo});

  /// The person's own money (`auth.you`).
  final Auth auth;
  final WalletPays what;
  final int? amountKobo;

  @override
  State<WalletPayPage> createState() => _WalletPayPageState();
}

class _WalletPayPageState extends State<WalletPayPage> {
  // One key for this request: Try again sends the same one.
  final _key = RequestKey();
  Payment? _payment;
  // The amount asked: the one the person saw, or the new one they chose
  // to pay after it changed.
  late int? _amount = widget.amountKobo;
  // Refused amount_changed: what is due now, offered as "Pay ₦X".
  int? _changedTo;
  bool _busy = true;
  String? _title;
  String? _error;
  bool _again = false;

  @override
  void initState() {
    super.initState();
    unawaited(_prepare());
  }

  @override
  void dispose() {
    // Closed (or taken away with the screens under it): another may open.
    walletPayOpen = false;
    super.dispose();
  }

  Future<void> _prepare() async {
    setState(() => (_busy = true, _error = null, _title = null, _changedTo = null));
    final b = widget.what.body(_amount).toJson();
    try {
      final p = (await widget.auth.api.youCreatePayment(body: YouCreatePaymentRequest.fromJson(b), idempotencyKey: _key.of(b))).payment;
      _key.done();
      if (mounted) {
        setState(() => _payment = p);
      } else if (p.status == 'prepared') {
        // The person went back while it was being got ready: let go, so
        // nothing is left waiting (the payment's page does the same).
        unawaited(widget.auth.api.cancelPayment(id: p.id).then((_) {}, onError: (Object _) {}));
      }
    } on ApiError catch (e) {
      final code = e.body['code'];
      // Changed since it was seen: what is due now, to offer paying it.
      int? now;
      if (code == 'amount_changed') {
        final said = e.body['due_kobo'];
        now = said is num ? said.toInt() : await widget.what.dueNow(widget.auth);
        if (now != null && (now <= 0 || now == _amount)) now = null;
      }
      if (!mounted) return;
      setState(() {
        _changedTo = now;
        _title = youPaysTitle(code) ?? (youRefusalTitle(e) == 'Not sent' ? 'Not ready to pay' : youRefusalTitle(e));
        _error = e.message;
        _again = e.status >= 500 || !_final.contains(code);
      });
    } on Object catch (e) {
      if (mounted) setState(() => (_title = 'Not ready to pay', _error = errorWords(e), _again = true));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _payment;
    if (p != null) return PaymentSheet(key: ValueKey(p.id), auth: widget.auth, payment: p, fresh: true, to: widget.what.to, lines: widget.what.lines, notes: widget.what.notes);
    return TkOpen(child: Builder(builder: _page));
  }

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final amount = _amount;
    final changedTo = _changedTo;
    void back() => Navigator.of(context).pop();
    return TkPageScreen(
      title: payFromWalletWords,
      backLabel: 'Back',
      foot: _error == null
          ? null
          : changedTo != null || _again
          ? Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // The new amount, paid only once the person says so: prepared
                // again at it (another request, so a new key).
                changedTo != null
                    ? TkCta(
                        label: _busy ? 'Getting it ready…' : 'Pay ${naira(changedTo)}',
                        onTap: _busy
                            ? null
                            : () {
                                setState(() => _amount = changedTo);
                                unawaited(_prepare());
                              },
                      )
                    : TkCta(label: _busy ? 'Getting it ready…' : 'Try again', onTap: _busy ? null : _prepare),
                const SizedBox(height: 4),
                TkMiddleWords('Back', onTap: back),
              ],
            )
          : TkCta(label: 'Back', onTap: back),
      children: [
        // Refused: why, in the middle; what is being paid stays under it.
        if (_error != null)
          Padding(
            padding: const EdgeInsets.only(top: 20),
            child: TkAsks(
              icon: changedTo != null ? 'b-money' : 'b-alert',
              amber: changedTo == null,
              title: _title ?? 'Not ready to pay',
              words: changedTo != null ? 'It is ${naira(changedTo)} now, not ${amount == null ? 'what you saw' : naira(amount)}. Pay ${naira(changedTo)}, or go back.' : _error!,
            ),
          ),
        Semantics(
          container: true,
          label: 'You are paying ${amount == null ? '' : '${naira(amount)} for '}${widget.what.what} from your wallet',
          excludeSemantics: true,
          child: Padding(
            padding: EdgeInsets.fromLTRB(4, _error == null ? 44 : 6, 4, 0),
            child: Column(
              children: [
                if (_error == null) ...[
                  Text('You are paying', style: tkText(size: 16.5, lineHeight: 1.35, color: t.muted)),
                  const SizedBox(height: 4),
                  if (amount != null) FittedBox(fit: BoxFit.scaleDown, child: Text(naira(amount), maxLines: 1, style: tkOpenFigure(size: 46, color: t.text))),
                  const SizedBox(height: 6),
                ],
                Text(_error != null && amount != null && changedTo == null ? '${widget.what.what} · ${naira(amount)}' : widget.what.what, textAlign: TextAlign.center, style: tkText(size: 16, weight: 550, lineHeight: 1.4, color: t.text)),
                const SizedBox(height: 2),
                Text('From your Taskiem wallet', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
        ),
        if (_busy && _error == null) const Padding(padding: EdgeInsets.only(top: 44), child: TkWorking('Getting it ready…')),
      ],
    );
  }
}

/// The share cards' "Pay from my wallet" as last read: the live
/// connection's copies do not carry it (`/v1/me/live`), so a chat keeps
/// what its last read of the messages said, by message.
class WalletKnown {
  final _by = <String, bool>{};

  /// What a read of the messages said of each share card.
  void read(Iterable<(String id, PeopleCard? card)> messages) {
    for (final (id, c) in messages) {
      if (c?.type == 'split') _by[id] = c!.payFromWallet == true;
    }
  }

  /// Whether [card] (message [id]) is offered: as last read, and not paid
  /// since.
  bool offered(String id, PeopleCard? card) => card != null && card.type == 'split' && card.paid != true && (card.payFromWallet ?? _by[id]) == true;

  /// A share card heard live that no read has said of yet: read again.
  bool unknown(String id, PeopleCard? card, bool mine) => !mine && card?.type == 'split' && card?.paid != true && !_by.containsKey(id);
}
