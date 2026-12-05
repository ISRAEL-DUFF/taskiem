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
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'pay_sheet.dart' show PaymentSheet, openPay;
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
      what = what ?? 'Order $reference';

  /// An invoice the business sent, in the person's chat with it.
  WalletPays.invoice({required String chat, required String invoice, String? what})
    : order = null,
      invoice = YouCreatePaymentRequestInvoice(chatId: chat, invoiceId: invoice),
      share = null,
      what = what ?? 'An invoice';

  /// A share card in a people chat ([chat]: the person's copy) or a group.
  WalletPays.share({String? chat, String? group, required String message, String? what})
    : assert((chat == null) != (group == null)),
      order = null,
      invoice = null,
      share = YouCreatePaymentRequestShare(chatId: chat, groupId: group, messageId: message),
      what = what ?? 'Your share';

  final YouCreatePaymentRequestOrder? order;
  final YouCreatePaymentRequestInvoice? invoice;
  final YouCreatePaymentRequestShare? share;

  /// "Order MK-1042", "Invoice INV-0007", "Your share for the cake".
  final String what;

  /// The request: what is paid, the amount the person saw (409
  /// `amount_changed` when it is not what is due now), from a card.
  YouCreatePaymentRequest body(int? amountKobo) => YouCreatePaymentRequest(order: order, invoice: invoice, share: share, amountKobo: amountKobo, from: 'card');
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
  _ => null,
};

/// What a refusal leaves to do: these are final for this thing as it is
/// now (Try again would be refused the same way); anything else (the
/// network, a limit, another payment on its way) may go on Try again.
const _final = {
  'already_paid', 'closed', 'not_payable', 'other_currency', 'amount_changed', 'no_account', 'no_way', 'own_share', 'not_a_share', //
  'not_accepted', 'blocked', 'not_your_share', 'not_found', 'earlier', 'area_off', 'no_wallet', 'wallet_closed', 'on_hold', 'key_reused',
};

/// Pays [what] from the person's own wallet over [context]: prepared with
/// [amountKobo] (what the person saw), then checked and paid on the
/// payment's page. [auth] is the person's (its `you` pays). The payment
/// once sent, else null; the caller reads what it pays again either way.
Future<Payment?> payFromWallet(BuildContext context, Auth auth, WalletPays what, {int? amountKobo}) =>
    openPay<Payment>(context, (_) => WalletPayPage(auth: auth.you, what: what, amountKobo: amountKobo));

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
  bool _busy = true;
  String? _title;
  String? _error;
  bool _again = false;

  @override
  void initState() {
    super.initState();
    unawaited(_prepare());
  }

  Future<void> _prepare() async {
    setState(() => (_busy = true, _error = null, _title = null));
    final b = widget.what.body(widget.amountKobo).toJson();
    try {
      final p = (await widget.auth.api.youCreatePayment(body: YouCreatePaymentRequest.fromJson(b), idempotencyKey: _key.of(b))).payment;
      _key.done();
      if (mounted) setState(() => _payment = p);
    } on ApiError catch (e) {
      final code = e.body['code'];
      if (!mounted) return;
      setState(() {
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
    if (p != null) return PaymentSheet(key: ValueKey(p.id), auth: widget.auth, payment: p, fresh: true);
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final amount = widget.amountKobo;
    return TkPageScreen(
      title: payFromWalletWords,
      backLabel: 'Back',
      foot: _error == null
          ? null
          : (_again ? TkCta(label: _busy ? 'Getting it ready…' : 'Try again', onTap: _busy ? null : _prepare) : TkCta(label: 'Back', onTap: () => Navigator.of(context).pop())),
      children: [
        Semantics(
          container: true,
          label: 'You are paying ${amount == null ? '' : '${naira(amount)} for '}${widget.what.what} from your wallet',
          excludeSemantics: true,
          child: Column(
            children: [
              Text('You are paying', style: tkText(size: 14, weight: 500, color: t.muted)),
              const SizedBox(height: 4),
              if (amount != null) FittedBox(fit: BoxFit.scaleDown, child: Text(naira(amount), maxLines: 1, style: tkFigure(context, size: 30))),
              const SizedBox(height: 4),
              Text(widget.what.what, textAlign: TextAlign.center, style: tkText(size: 16, weight: 600, lineHeight: 1.35, color: t.text)),
              Text('From your Taskiem wallet', textAlign: TextAlign.center, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
            ],
          ),
        ),
        if (_busy && _error == null) const TkLoading(rows: 2, label: 'Getting it ready…'),
        if (_error != null)
          Semantics(
            liveRegion: true,
            child: TkCallout(leading: TkSquare('b-x', color: look.red), title: _title ?? 'Not ready to pay', sub: _error, subLines: 5, color: look.red),
          ),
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
