// Pay from my wallet in the app (docs/spec/personal-money.md §10.1, phase
// 5): the button beside the pay link on the person's order, beside Pay on
// the pay link, invoice and order cards of a business chat and on an
// invoice's transfer, as a way to pay on the chat's orders, and on the
// share cards of people chats and groups; only where the server says
// `pay_from_wallet`. Pressing it prepares the payment (POST
// /v1/me/payments with what is paid, the amount shown and an
// Idempotency-Key that Try again sends again), then confirms it on the
// payment's page as any payment on You (the PIN), wallet to wallet or by
// bank alike; after it, what was paid is read again. Refusals in plain
// words; the pay link and the share card's own buttons stay. Pictured
// light and dark.

import 'dart:async' show Completer;
import 'dart:convert' show jsonEncode;

import 'package:flutter/widgets.dart' show Navigator;
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/transport.dart' show ApiError;
import 'package:taskiem/chat/group_chat.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/my_chat_tools.dart' show showMyOrdersSheet;
import 'package:taskiem/chat/pay_from_wallet.dart';
import 'package:taskiem/chat/people_chat.dart';
import 'package:taskiem/chat/people_live.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/sales.dart' show SaleDetailPage;
import 'package:taskiem/chat/your_orders.dart' show YourOrderPage, YourOrdersTab;
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'groups_test.dart' show gm, groupApi, hearLive;
import 'guidelines.dart';
import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, at, chat, drain, phone, press, settle;
import 'pay_test.dart' show payment;
import 'people_test.dart' show peopleChat;
import 'sales_fixture.dart' show salePartPaid, saleRow, salesList;
import 'support.dart' show loadFonts, snap, typePin;

const _wallet = 'Pay from my wallet';

http.Response _err(int status, String code, String words, [Map<String, dynamic> more = const {}]) => answer({'error': words, 'code': code, ...more}, status);

/// A payment of something from the wallet: wallet to wallet (free), or by
/// bank (its fee).
Map<String, dynamic> paysPayment(String id, Map<String, dynamic> pays, {String status = 'prepared', int kobo = 450000, bool wallet = true, String payee = 'Mama’s Kitchen'}) => {
  ...payment(id, status: status, payee: payee, name: payee, kobo: kobo, purpose: 'other', bank: wallet ? 'Taskiem' : 'Wema Bank', account: '••5566'),
  'personal': true,
  'route': wallet ? 'wallet' : 'bank',
  'fee_quote_kobo': wallet ? 0 : 2500,
  'pays': {'settled': status == 'paid', ...pays},
};

/// The person's confirm of [id]: the PIN asked, then [paid] with it.
void confirmByPin(Api api, String id, Map<String, dynamic> Function() paid) {
  api.routes['POST /v1/me/payments/$id/confirm'] = (r) => api.body(r)['pin'] == null
      ? _err(403, 'step_up', 'Confirm it with your PIN.', {'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000})
      : answer({'payment': paid()}, 200);
}

/// The PIN typed on Pay, and the page done.
Future<void> payWithPin(WidgetTester t, String pay) async {
  await press(t, find.text(pay));
  expect(find.byType(PinPadSheet), findsOneWidget);
  await typePin(t, '1234');
  await settle(t);
}

Map<String, dynamic> _order({bool pay = true, bool wallet = true}) => {
  'business_id': 'b1',
  'business': 'Mama’s Kitchen',
  'reference': 'MK-1042',
  'kind': 'order',
  'state': pay ? 'awaiting_payment' : 'paid',
  'summary': '2 × Jollof rice, 1 × Chapman',
  'total_kobo': 450000,
  'due_kobo': pay ? 450000 : 0,
  'pay': pay,
  'pay_from_wallet': pay && wallet,
  'made_at': '2026-11-15T10:00:00Z',
  'chat_id': 'c1',
  'lines': [
    {'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 150000, 'line_kobo': 300000},
    {'name': 'Chapman', 'quantity': 1, 'price_kobo': 150000, 'line_kobo': 150000},
  ],
  'paid_kobo': pay ? 0 : 450000,
};

Future<void> openOrder(WidgetTester t, Api api, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(TaskiemApp(mode: mode, home: YourOrderPage.of(auth: api.auth(), business: 'b1', reference: 'MK-1042', onOpenChat: (_, {notice, draft = '', tool}) async {}, now: () => at)));
  await settle(t);
}

/// A business chat with a pay link, an invoice due, an order waiting for
/// its payment and a paid invoice; [wallet] whether the server offers the
/// wallet on them.
List<Map<String, dynamic>> businessCards({bool wallet = true, bool invoicePaid = false}) => [
  {'id': 'm1', 'mine': true, 'kind': 'text', 'body': 'Please send the invoice', 'read_at': '2026-11-16T09:01:00Z', 'created_at': '2026-11-16T09:00:00Z'},
  {
    'id': 'm2',
    'mine': false,
    'kind': 'card',
    'body': 'Invoice INV-0007',
    'card': {'type': 'invoice', 'invoice_id': 'inv1', 'reference': 'INV-0007', 'title': 'Invoice INV-0007', 'status': invoicePaid ? 'paid' : 'sent', 'total_kobo': 1250000, 'line': 'Catering for 40', 'pay_from_wallet': ?(wallet ? true : null)},
    'read_at': null,
    'created_at': '2026-11-16T09:05:00Z',
  },
  {
    'id': 'm3',
    'mine': false,
    'kind': 'card',
    'body': 'Pay for MK-1042',
    'card': {'type': 'pay', 'reference': 'MK-1042', 'title': 'Pay for MK-1042', 'total_kobo': 450000, 'url': 'https://pay.example/MK-1042', 'pay_from_wallet': ?(wallet ? true : null)},
    'read_at': null,
    'created_at': '2026-11-16T09:07:00Z',
  },
];

Api businessChat({List<Map<String, dynamic>> Function()? messages, int Function()? orderDue, int Function()? invoiceDue}) {
  final api = Api();
  api.routes['GET /v1/me/chats/c1'] = (_) => chat(offers: 'no', ask: false);
  api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': (messages ?? businessCards)(), 'more': false};
  api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
  // The chat's orders and the invoice's transfer: what is due now, read as
  // Pay from my wallet is pressed.
  api.routes['GET /v1/me/chats/c1/orders'] = (_) => {'orders': [doorOrder(due: orderDue?.call() ?? 450000)]};
  api.routes['GET /v1/me/chats/c1/invoices/inv1/transfer'] = (_) => invoiceTransfer(due: invoiceDue?.call() ?? 1250000);
  return api;
}

/// MK-1042 on the chat's orders, [due] asked now.
Map<String, dynamic> doorOrder({int due = 450000}) => {
  'reference': 'MK-1042',
  'kind': 'order',
  'status': due > 0 ? 'awaiting_payment' : 'paid',
  'summary': 'Jollof rice',
  'total_kobo': 450000,
  'due_kobo': due,
  'pay': due > 0,
  'pay_from_wallet': due > 0,
  'created_at': '2026-11-16T09:00:00Z',
};

/// INV-0007's transfer, [due] left to pay.
Map<String, dynamic> invoiceTransfer({int due = 1250000}) => {
  'invoice': 'INV-0007',
  'reference': 'r1',
  'state': due > 0 ? 'open' : 'paid',
  'due_kobo': due,
  'pay_from_wallet': due > 0,
};

Future<MyChatData> openBusiness(WidgetTester t, Api api, {TkMode mode = TkMode.light}) async {
  final d = MyChatData(api.auth(), 'c1', follow: false, now: () => at);
  await t.pumpWidget(TaskiemApp(mode: mode, home: MyChatScreen(data: d)));
  await settle(t);
  return d;
}

/// A share card Ada sent: ₦3,000 for the cake.
Map<String, dynamic> share({String id = 's1', bool wallet = true, bool paid = false, bool mine = false}) => {
  'id': id,
  'mine': mine,
  'kind': 'card',
  'body': '',
  'card': {
    'type': 'split',
    'title': 'Your share: ₦3,000',
    'amount_kobo': 300000,
    'what': 'the cake',
    'pay_to': {'bank': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Obi'},
    'paid': paid,
    'pay_from_wallet': ?(wallet ? true : null),
  },
  'read_at': null,
  'created_at': '2026-11-17T09:00:00Z',
  if (mine) 'status': 'read',
};

Api adaShare(List<Map<String, dynamic>> Function() messages) {
  final api = Api();
  api.routes['GET /v1/me/people/pc1'] = (_) => peopleChat();
  api.routes['GET /v1/me/people/pc1/messages'] = (_) => {'messages': messages(), 'more': false};
  api.routes['POST /v1/me/people/pc1/read'] = (_) => answer({}, 204);
  return api;
}

Future<PeopleChatData> openAda(WidgetTester t, Api api, {TkMode mode = TkMode.light}) async {
  final d = PeopleChatData(api.auth(), 'pc1', follow: false, now: () => at);
  await t.pumpWidget(TaskiemApp(mode: mode, home: PeopleChatScreen(data: d)));
  await settle(t);
  return d;
}

void main() {
  setUpAll(loadFonts);
  setUp(() => TkField.debugHideCaret = true);

  test('refusals of paying from the wallet are titled in plain words by their code', () {
    expect(youPaysTitle('already_paid'), 'Paid already');
    expect(youPaysTitle('being_paid'), 'Being paid now');
    expect(youPaysTitle('closed'), 'No longer open');
    expect(youPaysTitle('not_payable'), 'Not paid from a wallet');
    expect(youPaysTitle('amount_changed'), 'The amount changed');
    expect(youPaysTitle('changed'), 'It changed: nothing was sent');
    expect(youPaysTitle('no_account'), 'Not payable from your wallet');
    expect(youPaysTitle('no_way'), 'Not payable from your wallet');
    expect(youPaysTitle('own_share'), 'Your own share');
    expect(youPaysTitle('not_a_share'), 'Not a share');
    expect(youPaysTitle('not_accepted'), 'Accept the chat first');
    expect(youPaysTitle('blocked'), 'Blocked');
    expect(youPaysTitle('not_your_share'), 'Not your share');
    expect(youPaysTitle('not_found'), 'Not found');
    expect(youPaysTitle('tier_limit'), isNull, reason: 'the wallet’s own refusals keep their titles');
    expect(WalletPays.order(business: 'b1', reference: 'MK-1').body(450000).toJson(), {
      'order': {'business_id': 'b1', 'reference': 'MK-1'},
      'amount_kobo': 450000,
      'from': 'card',
    });
    expect(WalletPays.invoice(chat: 'c1', invoice: 'i1').body(null).toJson(), {
      'invoice': {'chat_id': 'c1', 'invoice_id': 'i1'},
      'from': 'card',
    });
    expect(WalletPays.share(group: 'g1', message: 's1').body(300000).toJson()['share'], {'group_id': 'g1', 'message_id': 's1'});
  });

  testWidgets('the order: no wallet button unless the server offers it', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order(wallet: false);
    await openOrder(t, api);
    expect(find.text('Pay ₦4,500'), findsOneWidget);
    expect(find.text(_wallet), findsNothing);
    await drain(t);
  });

  testWidgets('the order: Pay from my wallet beside the pay link, prepared with its amount and key, paid with the PIN, then read again as paid', (t) async {
    phone(t);
    final api = Api();
    var paid = false;
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order(pay: !paid);
    final keys = <String?>[];
    const pays = {'kind': 'order', 'title': 'Order MK-1042 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'MK-1042'};
    api.routes['POST /v1/me/payments'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      return answer({'payment': paysPayment('p1', pays)}, 201);
    };
    confirmByPin(api, 'p1', () {
      paid = true;
      return paysPayment('p1', pays, status: 'paid');
    });
    await openOrder(t, api);
    expect(find.text('Pay ₦4,500'), findsOneWidget, reason: 'the pay link stays');
    expect(find.text(_wallet), findsOneWidget);
    await looks(t, 'you-order-wallet');
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').single), {
      'order': {'business_id': 'b1', 'reference': 'MK-1042'},
      'amount_kobo': 450000,
      'from': 'card',
    });
    expect(keys.single, isNotNull);
    // The Pay sheet's own confirm: what it pays, wallet to wallet.
    expect(find.text('Confirm'), findsOneWidget);
    expect(find.text('Order MK-1042 from Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Taskiem wallet · arrives at once, no fee'), findsOneWidget);
    await looks(t, 'you-pay-wallet-confirm');
    await payWithPin(t, 'Pay ₦4,500');
    expect(api.body(api.sent('POST', '/v1/me/payments/p1/confirm').last), containsPair('pin', '1234'));
    expect(find.text('Transfer successful'), findsOneWidget);
    await press(t, find.text('Done').last);
    // Read again: paid, and nothing more to pay.
    expect(api.sent('GET', '/v1/me/orders/b1/MK-1042'), hasLength(2));
    expect(find.text(_wallet), findsNothing);
    expect(find.text('Pay ₦4,500'), findsNothing);
    final others = [for (final c in api.calls) if (!c.url.path.startsWith('/v1/me')) c.url.path];
    expect(others, isEmpty, reason: 'only /v1/me/ is asked');
    await drain(t);
  });

  testWidgets('refused as it is prepared: in plain words; the network’s failure tried again with the same key', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order();
    final keys = <String?>[];
    var n = 0;
    api.routes['POST /v1/me/payments'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      n++;
      if (n == 1) throw http.ClientException('no network');
      if (n == 2) return _err(409, 'being_paid', 'Another payment of it is on its way. Wait for it to end.');
      return _err(409, 'amount_changed', 'It is ₦5,000 now: look again before you pay.');
    };
    await openOrder(t, api);
    await press(t, find.text(_wallet));
    expect(find.text('Not ready to pay'), findsOneWidget);
    await press(t, find.text('Try again'));
    expect(find.text('Being paid now'), findsOneWidget);
    expect(find.text('Another payment of it is on its way. Wait for it to end.'), findsOneWidget);
    await press(t, find.text('Try again'));
    expect(keys, hasLength(3));
    expect(keys.toSet(), hasLength(1), reason: 'Try again is the same request, with its key');
    expect(find.text('The amount changed'), findsOneWidget);
    expect(find.text('It is ₦5,000 now: look again before you pay.'), findsOneWidget);
    expect(find.text('Try again'), findsNothing, reason: 'the same request would be refused the same way');
    await looks(t, 'you-pay-wallet-refused');
    await press(t, find.text('Back').last);
    // Read as it was refused (what is due now: the same, so only Back),
    // and again once closed.
    expect(api.sent('GET', '/v1/me/orders/b1/MK-1042'), hasLength(3), reason: 'read again');
    expect(find.text('Pay ₦4,500'), findsOneWidget, reason: 'the pay link stays');
    await drain(t);
  });

  testWidgets('refused as it is confirmed: changed meanwhile, the payment cancelled by the server and said plainly', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order();
    const pays = {'kind': 'order', 'title': 'Order MK-1042 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'MK-1042'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p1', pays)}, 201);
    api.routes['POST /v1/me/payments/p1/confirm'] = (r) => api.body(r)['pin'] == null
        ? _err(403, 'step_up', 'Confirm it with your PIN.', {'step_up': 'required', 'methods': ['pin'], 'pin_limit_kobo': 10000000})
        : _err(409, 'changed', 'It is ₦5,000 now, not ₦4,500: nothing was sent. Start again to pay it.');
    api.routes['GET /v1/me/payments/p1'] = (_) => {'payment': paysPayment('p1', pays, status: 'cancelled')};
    await openOrder(t, api);
    await press(t, find.text(_wallet));
    await payWithPin(t, 'Pay ₦4,500');
    expect(find.text('It changed: nothing was sent'), findsOneWidget);
    expect(find.text('It is ₦5,000 now, not ₦4,500: nothing was sent. Start again to pay it.'), findsOneWidget);
    expect(api.sent('GET', '/v1/me/payments/p1'), hasLength(1), reason: 'read again: cancelled');
    expect(find.text('Pay ₦4,500'), findsNothing, reason: 'nothing left to pay on this one');
    await drain(t);
  });

  testWidgets('a business chat: beside Pay on the invoice and the pay link, only where offered; the invoice paid by bank, then read again', (t) async {
    phone(t);
    var paid = false;
    final api = businessChat(messages: () => businessCards(invoicePaid: paid), invoiceDue: () => paid ? 0 : 1250000);
    const pays = {'kind': 'invoice', 'title': 'Invoice INV-0007 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'inv1', 'chat_id': 'c1'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p2', pays, kobo: 1250000, wallet: false)}, 201);
    confirmByPin(api, 'p2', () {
      paid = true;
      return paysPayment('p2', pays, kobo: 1250000, wallet: false, status: 'paid');
    });
    await openBusiness(t, api);
    expect(find.text(_wallet), findsNWidgets(2));
    await looks(t, 'you-chat-wallet-cards');
    await press(t, find.bySemanticsLabel('Pay ₦12,500 from my wallet'));
    expect(api.body(api.sent('POST', '/v1/me/payments').single), {
      'invoice': {'chat_id': 'c1', 'invoice_id': 'inv1'},
      'amount_kobo': 1250000,
      'from': 'card',
    });
    // By bank it looks the same: the same confirm, its fee said.
    expect(find.text('Invoice INV-0007 from Mama’s Kitchen'), findsOneWidget);
    expect(find.text('₦12,500 + ₦25 fee'), findsOneWidget);
    await payWithPin(t, 'Pay ₦12,500');
    await press(t, find.text('Done').last);
    expect(api.sent('GET', '/v1/me/chats/c1/messages').length, greaterThanOrEqualTo(2), reason: 'read again');
    expect(find.text(_wallet), findsOneWidget, reason: 'the invoice is paid; the pay link still offers it');
    // The pay link's: its order, with the business and the amount shown.
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'no_account', 'They have no Taskiem wallet or account number to pay into from your wallet. Pay on their pay page instead.');
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').last), {
      'order': {'business_id': 'b1', 'reference': 'MK-1042'},
      'amount_kobo': 450000,
      'from': 'card',
    });
    expect(find.text('Not payable from your wallet'), findsOneWidget);
    await press(t, find.text('Back').last);
    expect(find.text('Pay'), findsWidgets, reason: 'the pay link stays usable');
    await drain(t);
  });

  testWidgets('a business chat whose cards are not offered: no wallet button', (t) async {
    phone(t);
    final api = businessChat(messages: () => businessCards(wallet: false));
    await openBusiness(t, api);
    expect(find.text(_wallet), findsNothing);
    await drain(t);
  });

  testWidgets('an invoice’s transfer: Pay from my wallet beside the account number, as the transfer says', (t) async {
    phone(t);
    final api = businessChat(
      messages: () => [
        {
          'id': 'm2',
          'mine': false,
          'kind': 'card',
          'body': 'Invoice INV-0007',
          'card': {'type': 'invoice', 'invoice_id': 'inv1', 'reference': 'INV-0007', 'title': 'Invoice INV-0007', 'status': 'sent', 'total_kobo': 1250000},
          'read_at': null,
          'created_at': '2026-11-16T09:05:00Z',
        },
      ],
    );
    api.routes['POST /v1/me/chats/c1/invoices/inv1/transfer'] = (_) => {
      'invoice': 'INV-0007',
      'reference': 'r1',
      'state': 'open',
      'due_kobo': 1000000,
      'amount_kobo': 1000000,
      'bank_name': 'Wema Bank',
      'account_number': '7712345678',
      'account_name': 'Mama’s Kitchen',
      'expires_at': '2026-11-16T11:00:00Z',
      'pay_from_wallet': true,
    };
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'already_paid', 'It is paid already.');
    await openBusiness(t, api);
    expect(find.text(_wallet), findsNothing, reason: 'the card itself was not offered');
    await press(t, find.text('Pay'));
    expect(find.text('7712 345 678'), findsOneWidget);
    expect(find.text(_wallet), findsOneWidget);
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').single), {
      'invoice': {'chat_id': 'c1', 'invoice_id': 'inv1'},
      'amount_kobo': 1000000,
      'from': 'card',
    }, reason: 'what is due now, as the transfer says');
    expect(find.text('Paid already'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the order invoiced: no Pay of its own, Invoiced as INV-0032 opens the sale', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => {
      ..._order(),
      'pay': false,
      'pay_from_wallet': false,
      'invoice': {'id': 'i32', 'number': 'INV-0032', 'status': 'sent'},
    };
    api.routes['GET /v1/me/chats/c1/sales'] = (_) => salesList(
      side: 'person',
      title: 'Your orders with Mama’s Kitchen',
      party: 'Mama’s Kitchen',
      rows: [saleRow('s32', 'order', ['MK-1042', 'INV-0032'], 'Jollof rice', '2026-11-15T10:00:00Z', 450000, 'to_pay')],
    );
    api.routes['GET /v1/me/chats/c1/sales/s32'] = (_) => salePartPaid(side: 'person', party: 'Mama’s Kitchen');
    await openOrder(t, api);
    expect(find.text('Pay ₦4,500'), findsNothing);
    expect(find.text(_wallet), findsNothing);
    expect(find.text('Invoiced as INV-0032'), findsOneWidget);
    expect(find.text('Chat about this'), findsOneWidget, reason: 'the one filled button, with nothing to pay here');
    await press(t, find.text('Invoiced as INV-0032'));
    await t.pumpAndSettle();
    expect(api.sent('GET', '/v1/me/chats/c1/sales').single.url.queryParameters['q'], 'INV-0032');
    expect(find.byType(SaleDetailPage), findsOneWidget);
    await drain(t);
  });

  testWidgets('paying an order invoiced meanwhile from the wallet: refused, in the server\'s words', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order();
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'invoiced', 'This order was invoiced as INV-0032: pay the invoice instead.');
    await openOrder(t, api);
    await press(t, find.text(_wallet));
    expect(find.text('Pay the invoice instead'), findsOneWidget);
    expect(find.text('This order was invoiced as INV-0032: pay the invoice instead.'), findsOneWidget);
    expect(find.text('Try again'), findsNothing);
    await drain(t);
  });

  testWidgets('an order card that cannot be paid now says how it is paid, with no way to pay', (t) async {
    phone(t);
    final api = businessChat(messages: () => [
      {
        'id': 'm1', 'mine': true, 'kind': 'card', 'body': 'Order MK-1050', 'read_at': null, 'created_at': '2026-11-16T09:07:00Z',
        'card': {'type': 'order', 'reference': 'MK-1050', 'title': 'Order MK-1050', 'status': 'received', 'total_kobo': 450000, 'due_kobo': 450000, 'paid_kobo': 0, 'pay_how': 'You pay once they accept it.'},
      },
    ]);
    await openBusiness(t, api);
    expect(find.text('You pay once they accept it.'), findsOneWidget);
    expect(find.text('Pay by transfer'), findsNothing);
    expect(find.text('Pay from my wallet'), findsNothing);
    await drain(t);
  });

  testWidgets('Your orders with them: an order that cannot be paid now says how it is paid, no Pay', (t) async {
    phone(t);
    final api = businessChat(messages: () => businessCards(wallet: false));
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        {
          'reference': 'MK-1042', 'kind': 'order', 'status': 'received', 'summary': 'Jollof rice', 'total_kobo': 450000, 'due_kobo': 450000,
          'pay': false, 'pay_how': 'You pay once they accept it.', 'created_at': '2026-11-16T09:00:00Z',
        },
      ],
    };
    final d = await openBusiness(t, api);
    showMyOrdersSheet(t.element(find.byType(MyChatScreen)), d);
    await settle(t);
    expect(find.text('You pay once they accept it.'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Pay ₦')), findsNothing);
    await drain(t);
  });

  testWidgets('Your orders with them: an invoiced order says so, no Pay; its row opens the sale', (t) async {
    phone(t);
    final api = businessChat(messages: () => businessCards(wallet: false));
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        {
          'reference': 'MK-1042', 'kind': 'order', 'status': 'accepted', 'summary': 'Jollof rice', 'total_kobo': 450000, 'due_kobo': 450000,
          'pay': false, 'pay_from_wallet': false, 'created_at': '2026-11-16T09:00:00Z',
          'invoice': {'id': 'i32', 'number': 'INV-0032', 'status': 'sent'},
        },
      ],
    };
    api.routes['GET /v1/me/chats/c1/sales'] = (_) => salesList(
      side: 'person',
      title: 'Your orders with Mama’s Kitchen',
      party: 'Mama’s Kitchen',
      rows: [saleRow('s32', 'order', ['MK-1042', 'INV-0032'], 'Jollof rice', '2026-11-15T10:00:00Z', 450000, 'to_pay')],
    );
    api.routes['GET /v1/me/chats/c1/sales/s32'] = (_) => salePartPaid(side: 'person', party: 'Mama’s Kitchen');
    final d = await openBusiness(t, api);
    showMyOrdersSheet(t.element(find.byType(MyChatScreen)), d);
    await settle(t);
    expect(find.text('Invoiced as INV-0032'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Pay ₦')), findsNothing);
    await press(t, find.text('Jollof rice'));
    await t.pumpAndSettle();
    expect(find.byType(SaleDetailPage), findsOneWidget);
    await drain(t);
  });

  testWidgets('the chat’s orders: Pay asks the wallet or the pay page where the wallet is offered', (t) async {
    phone(t);
    final api = businessChat(messages: () => businessCards(wallet: false));
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        {'reference': 'MK-1042', 'kind': 'order', 'status': 'awaiting_payment', 'summary': 'Jollof rice', 'total_kobo': 450000, 'due_kobo': 450000, 'pay': true, 'pay_from_wallet': true, 'created_at': '2026-11-16T09:00:00Z'},
      ],
    };
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'closed', 'This order was cancelled.');
    final d = await openBusiness(t, api);
    final ctx = t.element(find.byType(MyChatScreen));
    showMyOrdersSheet(ctx, d, due: true);
    await settle(t);
    await press(t, find.bySemanticsLabel('Pay ₦4,500 for MK-1042'));
    expect(find.text(_wallet), findsOneWidget);
    expect(find.text('Pay on the pay page'), findsOneWidget);
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').single)['order'], {'business_id': 'b1', 'reference': 'MK-1042'});
    expect(find.text('No longer open'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the Orders tab: Pay from my wallet under a row only where the server offers it; paid with the PIN, then the list read again', (t) async {
    phone(t);
    final api = Api();
    var paid = false;
    api.routes['GET /v1/me/orders'] = (_) => {
      'orders': [
        _order(pay: !paid),
        // Payable by its pay link only: no wallet button.
        {..._order(wallet: false), 'business_id': 'b2', 'business': 'Bola Stores', 'reference': 'BS-221', 'made_at': '2026-11-14T16:20:00Z'},
        // Paid: nothing to pay.
        {..._order(pay: false), 'reference': 'MK-0990', 'made_at': '2026-11-02T12:30:00Z'},
      ],
      'next': null,
      'waiting_count': 0,
    };
    const pays = {'kind': 'order', 'title': 'Order MK-1042 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'MK-1042'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p1', pays)}, 201);
    confirmByPin(api, 'p1', () {
      paid = true;
      return paysPayment('p1', pays, status: 'paid');
    });
    await t.pumpWidget(TaskiemApp(home: YourOrdersTab(auth: api.auth(), onOpenChat: (_, {notice, draft = '', tool}) async {}, now: () => at, back: true)));
    await settle(t);
    expect(find.text('Bola Stores'), findsOneWidget);
    expect(find.text(_wallet), findsOneWidget, reason: 'only on the order the wallet can pay');
    expect(find.bySemanticsLabel('Pay ₦4,500 for Order MK-1042 with Mama’s Kitchen from my wallet'), findsOneWidget);
    await looks(t, 'you-orders-wallet');
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').single), {
      'order': {'business_id': 'b1', 'reference': 'MK-1042'},
      'amount_kobo': 450000,
      'from': 'card',
    });
    // The payment's own page: what it pays, then the PIN.
    expect(find.text('Order MK-1042 from Mama’s Kitchen'), findsOneWidget);
    await payWithPin(t, 'Pay ₦4,500');
    expect(find.text('Transfer successful'), findsOneWidget);
    await press(t, find.text('Done').last);
    // Read again: paid, so no longer offered; the row did not open.
    expect(api.sent('GET', '/v1/me/orders'), hasLength(2));
    expect(find.text(_wallet), findsNothing);
    expect(find.text('Bola Stores'), findsOneWidget);
    expect(api.sent('GET', '/v1/me/orders/b1/MK-1042'), isEmpty);
    await drain(t);
  });

  testWidgets('the Orders tab with no order the wallet can pay: no wallet button', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders'] = (_) => {
      'orders': [_order(wallet: false), {..._order(pay: false), 'reference': 'MK-0990'}],
      'next': null,
      'waiting_count': 0,
    };
    await t.pumpWidget(TaskiemApp(home: YourOrdersTab(auth: api.auth(), onOpenChat: (_, {notice, draft = '', tool}) async {}, now: () => at, back: true)));
    await settle(t);
    expect(find.text('Mama’s Kitchen'), findsNWidgets(2));
    expect(find.text(_wallet), findsNothing);
    await drain(t);
  });

  testWidgets('the Orders tab: an invoiced order has no Pay, Invoiced as INV-0032 under it opens the sale; grey with no chat', (t) async {
    phone(t);
    final api = Api();
    const inv = {'id': 'i32', 'number': 'INV-0032', 'status': 'sent'};
    api.routes['GET /v1/me/orders'] = (_) => {
      'orders': [
        {..._order(), 'state': 'accepted', 'pay': false, 'pay_from_wallet': false, 'invoice': inv},
        // No chat with the business to open the sale in: said, not pressed.
        {
          ..._order(), 'business_id': 'b2', 'business': 'Bola Stores', 'reference': 'BS-221', 'made_at': '2026-11-14T16:20:00Z',
          'state': 'accepted', 'pay': false, 'pay_from_wallet': false, 'chat_id': null,
          'invoice': {'id': 'i40', 'number': 'INV-0040', 'status': 'paid'},
        },
      ],
      'next': null,
      'waiting_count': 0,
    };
    api.routes['GET /v1/me/chats/c1/sales'] = (_) => salesList(
      side: 'person',
      title: 'Your orders with Mama’s Kitchen',
      party: 'Mama’s Kitchen',
      rows: [saleRow('s32', 'order', ['MK-1042', 'INV-0032'], 'Jollof rice', '2026-11-15T10:00:00Z', 450000, 'to_pay')],
    );
    api.routes['GET /v1/me/chats/c1/sales/s32'] = (_) => salePartPaid(side: 'person', party: 'Mama’s Kitchen');
    await t.pumpWidget(TaskiemApp(home: YourOrdersTab(auth: api.auth(), onOpenChat: (_, {notice, draft = '', tool}) async {}, now: () => at, back: true)));
    await settle(t);
    expect(find.text(_wallet), findsNothing);
    expect(find.textContaining(' due'), findsNothing, reason: 'nothing due of its own: it is paid through its invoice');
    expect(find.text('Invoiced as INV-0032'), findsOneWidget);
    expect(find.text('Invoiced as INV-0040'), findsOneWidget);
    await looks(t, 'you-orders-invoiced');
    // With no chat, the words are there but not a button.
    await press(t, find.bySemanticsLabel('Invoiced as INV-0040, Paid'));
    expect(api.sent('GET', '/v1/me/chats/c1/sales'), isEmpty);
    expect(find.byType(SaleDetailPage), findsNothing);
    expect(api.sent('GET', '/v1/me/orders/b2/BS-221'), isEmpty);
    await press(t, find.bySemanticsLabel('Invoiced as INV-0032, To pay'));
    await t.pumpAndSettle();
    expect(api.sent('GET', '/v1/me/chats/c1/sales').single.url.queryParameters['q'], 'INV-0032');
    expect(find.byType(SaleDetailPage), findsOneWidget);
    // The row itself did not open the order.
    expect(api.sent('GET', '/v1/me/orders/b1/MK-1042'), isEmpty);
    await drain(t);
  });

  testWidgets('a share card: Pay from my wallet beside Mark as paid, only on one sent to me and not paid; paid, then the line in the chat', (t) async {
    phone(t);
    var paid = false;
    final api = adaShare(() => [
      share(paid: paid, wallet: !paid),
      share(id: 's2', mine: true),
      if (paid) {'id': 'm9', 'mine': true, 'kind': 'text', 'body': 'Paid ₦3,000 from my Taskiem wallet.', 'reply_to': 's1', 'status': 'delivered', 'read_at': null, 'created_at': '2026-11-17T09:30:00Z'},
    ]);
    const pays = {'kind': 'share', 'title': 'Your share: the cake', 'reference': 's1', 'chat_id': 'pc1'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p3', pays, kobo: 300000, payee: 'Ada Obi')}, 201);
    confirmByPin(api, 'p3', () {
      paid = true;
      return paysPayment('p3', pays, kobo: 300000, payee: 'Ada Obi', status: 'paid');
    });
    await openAda(t, api);
    expect(find.text(_wallet), findsOneWidget, reason: 'not on the share I sent');
    expect(find.text('Mark as paid'), findsNWidgets(2), reason: 'beside it, as on mine');
    expect(find.text('Copy number'), findsOneWidget);
    await looks(t, 'you-share-wallet');
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').single), {
      'share': {'chat_id': 'pc1', 'message_id': 's1'},
      'amount_kobo': 300000,
      'from': 'card',
    });
    expect(find.text('Your share: the cake'), findsOneWidget);
    await payWithPin(t, 'Pay ₦3,000');
    await press(t, find.text('Done').last);
    expect(find.text('Paid ₦3,000 from my Taskiem wallet.'), findsOneWidget);
    expect(find.text(_wallet), findsNothing);
    expect(find.text('Paid'), findsWidgets);
    await drain(t);
  });

  testWidgets('a share card refused (no way to pay them from a wallet): said, and the card’s own buttons stay', (t) async {
    phone(t);
    final api = adaShare(() => [share()]);
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'no_way', 'They have no Taskiem wallet or bank account to be paid into from yours. Pay them from your bank app with the account on the card.');
    await openAda(t, api);
    await press(t, find.text(_wallet));
    expect(find.text('Not payable from your wallet'), findsOneWidget);
    expect(find.textContaining('Pay them from your bank app'), findsOneWidget);
    await press(t, find.text('Back').last);
    expect(find.text('Mark as paid'), findsOneWidget);
    expect(find.text('Copy number'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a group’s share card: paid with the group named; its wallet button kept over a live update', (t) async {
    phone(t);
    Map<String, dynamic> card({bool wallet = true}) => {
      ...gm('s1', body: '', sender: 'Bola Ige', senderId: 'p2', kind: 'card', at: '2026-11-17T10:30:00Z'),
      'card': {
        'type': 'split',
        'title': 'Your share: ₦3,000',
        'amount_kobo': 300000,
        'what': 'the cake',
        'pay_to': {'bank': 'GTBank', 'account_number': '0123456789', 'account_name': 'Bola Ige'},
        'paid': false,
        'pay_from_wallet': ?(wallet ? true : null),
      },
    };
    final api = groupApi(messages: [card()]);
    api.routes['POST /v1/me/payments'] = (_) => _err(423, 'on_hold', 'Your wallet is on hold. Taskiem’s team will tell you why.');
    final live = PeopleLive(api.auth().transport);
    final d = GroupChatData(api.auth(), 'g1', follow: false, now: () => at, live: live);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: GroupChatScreen(data: d)));
    await settle(t);
    expect(find.text(_wallet), findsOneWidget);
    // The live copy says nothing of the wallet: what was read stays.
    hearLive(live, 'group_message', {'group_id': 'g1', 'message': {...card(wallet: false), 'reactions': [{'reaction': '👍', 'count': 1}]}});
    await settle(t);
    expect(find.text(_wallet), findsOneWidget);
    await press(t, find.text(_wallet));
    expect(api.body(api.sent('POST', '/v1/me/payments').single)['share'], {'group_id': 'g1', 'message_id': 's1'});
    expect(find.text('Your wallet is on hold'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a share card heard live, never read: the messages read again for whether the wallet pays it', (t) async {
    phone(t);
    final api = groupApi(messages: []);
    final live = PeopleLive(api.auth().transport);
    final d = GroupChatData(api.auth(), 'g1', follow: false, now: () => at, live: live);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: GroupChatScreen(data: d)));
    await settle(t);
    final card = {
      ...gm('s7', body: '', sender: 'Bola Ige', senderId: 'p2', kind: 'card', at: '2026-11-17T10:30:00Z'),
      'card': {'type': 'split', 'title': 'Your share: ₦1,000', 'amount_kobo': 100000, 'paid': false},
    };
    api.routes['GET /v1/me/groups/g1/messages'] = (_) => {
      'messages': [
        {
          ...card,
          'card': {...(card['card']! as Map<String, dynamic>), 'pay_from_wallet': true},
        },
      ],
      'more': false,
    };
    final before = api.sent('GET', '/v1/me/groups/g1/messages').length;
    hearLive(live, 'group_message', {'group_id': 'g1', 'message': card});
    await settle(t);
    expect(api.sent('GET', '/v1/me/groups/g1/messages').length, before + 1);
    expect(find.text(_wallet), findsOneWidget);
    await drain(t);
  });

  testWidgets('the wallet buttons and the refusal page: large text and what can be pressed', (t) async {
    final api = adaShare(() => [share()]);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: PeopleChatScreen(data: PeopleChatData(api.auth(), 'pc1', follow: false, now: () => at))), drive: settle);
    await drain(t);
    final b = businessChat();
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(b.auth(), 'c1', follow: false, now: () => at))), drive: settle);
    await drain(t);
    final o = Api();
    o.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order();
    o.routes['POST /v1/me/payments'] = (_) => _err(409, 'amount_changed', 'It is ₦5,000 now: look again before you pay.');
    final rows = Api();
    rows.routes['GET /v1/me/orders'] = (_) => {'orders': [_order(), {..._order(wallet: false), 'reference': 'MK-1043'}], 'next': null, 'waiting_count': 0};
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: YourOrdersTab(auth: rows.auth(), onOpenChat: (_, {notice, draft = '', tool}) async {}, now: () => at, back: true)), drive: settle);
    await drain(t);
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: WalletPayPage(auth: o.auth().you, what: WalletPays.order(business: 'b1', reference: 'MK-1042'), amountKobo: 450000)), drive: settle);
    expect(find.text('The amount changed'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a part-paid invoice: Pay from my wallet pays what is left, as its transfer says now, not the card’s total', (t) async {
    phone(t);
    final api = businessChat(invoiceDue: () => 500000);
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'being_paid', 'Another payment of it is on its way.');
    await openBusiness(t, api);
    await press(t, find.bySemanticsLabel('Pay ₦12,500 from my wallet'));
    expect(api.sent('GET', '/v1/me/chats/c1/invoices/inv1/transfer'), isNotEmpty, reason: 'read as it is pressed');
    expect(api.body(api.sent('POST', '/v1/me/payments').single), {
      'invoice': {'chat_id': 'c1', 'invoice_id': 'inv1'},
      'amount_kobo': 500000,
      'from': 'card',
    }, reason: 'what is left, never amount_changed for a part paid');
    expect(find.textContaining('₦5,000'), findsOneWidget);
    await drain(t);
  });

  testWidgets('cards paid meanwhile: pressing reads the order and the invoice, nothing is prepared, and their buttons go', (t) async {
    phone(t);
    final api = businessChat(orderDue: () => 0, invoiceDue: () => 0);
    await openBusiness(t, api);
    expect(find.text(_wallet), findsNWidgets(2), reason: 'the cards, as sent, still offer it');
    await press(t, find.bySemanticsLabel('Pay ₦4,500 from my wallet'));
    expect(find.textContaining('Nothing to pay from your wallet on it now'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Pay ₦12,500 from my wallet'));
    expect(api.sent('POST', '/v1/me/payments'), isEmpty, reason: 'nothing prepared for what is paid');
    expect(find.text(_wallet), findsNothing, reason: 'the order and invoice as they are now');
    expect(find.text('Pay'), findsWidgets, reason: 'the pay link stays');
    await drain(t);
  });

  testWidgets('the amount changed: the new amount said and offered as Pay ₦X, prepared again at it with a new key', (t) async {
    phone(t);
    final api = Api();
    var due = 450000;
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => {..._order(), 'due_kobo': due, 'total_kobo': due};
    final keys = <String?>[];
    const pays = {'kind': 'order', 'title': 'Order MK-1042 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'MK-1042'};
    api.routes['POST /v1/me/payments'] = (r) {
      keys.add(r.headers['Idempotency-Key']);
      if (api.body(r)['amount_kobo'] != 500000) {
        due = 500000;
        return _err(409, 'amount_changed', 'It is ₦5,000 now: look again before you pay.');
      }
      return answer({'payment': paysPayment('p9', pays, kobo: 500000)}, 201);
    };
    await openOrder(t, api);
    await press(t, find.text(_wallet));
    expect(find.text('The amount changed'), findsOneWidget);
    expect(find.text('It is ₦5,000 now, not ₦4,500. Pay ₦5,000, or go back.'), findsOneWidget);
    await press(t, find.text('Pay ₦5,000'));
    final sent = api.sent('POST', '/v1/me/payments');
    expect(api.body(sent.last)['amount_kobo'], 500000);
    expect(keys, hasLength(2));
    expect(keys.toSet(), hasLength(2), reason: 'another amount is another request');
    expect(find.text('Pay ₦5,000'), findsOneWidget, reason: 'the payment’s own confirm, at the new amount');
    await drain(t);
  });

  testWidgets('a double tap on Pay from my wallet opens one page, with one key', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order();
    api.routes['POST /v1/me/payments'] = (_) => _err(409, 'being_paid', 'Another payment of it is on its way.');
    await openOrder(t, api);
    await t.tap(find.text(_wallet));
    await t.tap(find.text(_wallet), warnIfMissed: false);
    await settle(t);
    expect(find.byType(WalletPayPage), findsOneWidget);
    expect(api.sent('POST', '/v1/me/payments'), hasLength(1));
    await drain(t);
  });

  testWidgets('went back while it was being got ready: the payment made meanwhile is let go', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => _order();
    const pays = {'kind': 'order', 'title': 'Order MK-1042 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'MK-1042'};
    final held = Completer<Object?>();
    api.routes['POST /v1/me/payments'] = (_) => held.future;
    api.routes['POST /v1/me/payments/p8/cancel'] = (_) => {'payment': paysPayment('p8', pays, status: 'cancelled')};
    await openOrder(t, api);
    await press(t, find.text(_wallet));
    expect(find.byType(WalletPayPage), findsOneWidget);
    expect(find.text('You are paying'), findsOneWidget);
    await Navigator.of(t.element(find.byType(WalletPayPage))).maybePop();
    await settle(t);
    expect(find.byType(WalletPayPage), findsNothing);
    held.complete(answer({'payment': paysPayment('p8', pays)}, 201));
    await settle(t);
    expect(api.sent('POST', '/v1/me/payments/p8/cancel'), hasLength(1), reason: 'nothing left waiting');
    await drain(t);
  });

  // An invoice card with its two ways (Pay by transfer, Pay from my wallet),
  // as the server reads it now: [wallet] its `pay_from_wallet`.
  List<Map<String, dynamic>> waysCard({bool wallet = true, bool paid = false}) => [
    {
      'id': 'm2',
      'mine': false,
      'kind': 'card',
      'body': 'Invoice INV-0007',
      'card': {
        'type': 'invoice', 'invoice_id': 'inv1', 'reference': 'INV-0007', 'title': 'Invoice INV-0007', 'status': paid ? 'paid' : 'sent', //
        'total_kobo': 1250000, 'due_kobo': paid ? 0 : 1250000, 'paid_kobo': paid ? 1250000 : 0, 'line': 'Catering for 40',
        'ways_to_pay': paid ? <String>[] : ['transfer', 'wallet'], 'pay_from_wallet': wallet && !paid,
      },
      'read_at': null,
      'created_at': '2026-11-16T09:05:00Z',
    },
  ];

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('an invoice paid from the wallet by bank, still sending: On its way, then its card says Paying with no Pay, then Paid (${mode.name})', (t) async {
      phone(t);
      var sent = false, landed = false;
      final api = businessChat(messages: () => waysCard(wallet: !sent, paid: landed), invoiceDue: () => landed ? 0 : 1250000);
      // No number asked for it.
      api.routes['GET /v1/me/chats/c1/invoices/inv1/transfer'] = (_) => {'invoice': 'INV-0007', 'reference': 'r1', 'state': landed ? 'paid' : 'none', 'due_kobo': landed ? 0 : 1250000, 'pay_from_wallet': !sent && !landed};
      const pays = {'kind': 'invoice', 'title': 'Invoice INV-0007 from Mama’s Kitchen', 'business_id': 'b1', 'reference': 'inv1', 'chat_id': 'c1'};
      api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p3', pays, kobo: 1250000, wallet: false)}, 201);
      confirmByPin(api, 'p3', () {
        sent = true;
        return paysPayment('p3', pays, kobo: 1250000, wallet: false, status: 'sending');
      });
      await openBusiness(t, api, mode: mode);
      expect(find.text('Pay from my wallet'), findsOneWidget);
      expect(find.text('Pay by transfer'), findsOneWidget);
      await snap(t, 'wallet-card-ways-${mode.name}');
      await press(t, find.text('Pay from my wallet'));
      await payWithPin(t, 'Pay ₦12,500');
      // At the bank: on its way, never "Successful" yet.
      expect(find.text('On its way'), findsWidgets);
      expect(find.text('Transfer successful'), findsNothing);
      expect(find.text('Successful'), findsNothing);
      await snap(t, 'wallet-on-its-way-${mode.name}');
      await press(t, find.text('Done').last);
      // The card waits: Paying, no way to pay again.
      expect(find.text('Paying ₦12,500…'), findsOneWidget);
      expect(find.text('Pay from my wallet'), findsNothing);
      expect(find.text('Pay by transfer'), findsNothing);
      await snap(t, 'wallet-card-paying-${mode.name}');
      // It lands: the card reads paid.
      landed = true;
      await t.pump(const Duration(seconds: 5));
      await settle(t);
      expect(find.text('Paying ₦12,500…'), findsNothing);
      expect(find.text('Pay from my wallet'), findsNothing);
      await drain(t);
    });
  }

  testWidgets('opened again while the wallet is still paying it: the card says Paying from the server, no way to pay again', (t) async {
    phone(t);
    final api = businessChat(
      messages: () => [
        for (final m in waysCard(wallet: false))
          if (m['card'] == null) m else {...m, 'card': {...(m['card']! as Map<String, dynamic>), 'wallet_paying_kobo': 1250000}},
      ],
    );
    api.routes['GET /v1/me/chats/c1/invoices/inv1/transfer'] = (_) => {'invoice': 'INV-0007', 'reference': 'r1', 'state': 'none', 'due_kobo': 1250000, 'pay_from_wallet': false};
    await openBusiness(t, api);
    expect(find.text('Paying ₦12,500…'), findsOneWidget);
    expect(find.text('Pay by transfer'), findsNothing);
    expect(find.text('Pay from my wallet'), findsNothing);
    await drain(t);
  });

  testWidgets('a person whose wallet is not ready: no Pay from my wallet, whatever ways_to_pay says; Pay by transfer stays', (t) async {
    phone(t);
    final api = businessChat(messages: () => waysCard(wallet: false));
    api.routes['GET /v1/me/chats/c1/invoices/inv1/transfer'] = (_) => {'invoice': 'INV-0007', 'reference': 'r1', 'state': 'none', 'due_kobo': 1250000, 'pay_from_wallet': false};
    await openBusiness(t, api);
    expect(find.text('Pay by transfer'), findsOneWidget);
    expect(find.text('Pay from my wallet'), findsNothing);
    expect(find.text(_wallet), findsNothing);
    await drain(t);
  });

  test('an ApiError of the route keeps its code for the title', () {
    final e = ApiError(409, {'error': 'x', 'code': 'own_share'});
    expect(youPaysTitle(e.body['code']), 'Your own share');
    expect(jsonEncode(share()['card']), contains('pay_from_wallet'));
  });
}
