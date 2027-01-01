// Pay in the chat, then a receipt (docs/spec/invoices-and-money-log.md
// §6.7; the drawing "Pay in the chat"): a linked bill's two buttons and
// its live state, its transfer card (open, expired with Get a new number,
// closed after paying from the wallet), Pay from wallet's PIN sheet and
// pay-now's answers (paid, paying, failed, approval, a route changed), the
// passkey over the PIN's limit; a person's invoice with its two buttons, its
// transfer card in the thread, paid from the wallet then its receipt; the
// receipt's and credit note's cards and pages, its PDF; a voided receipt;
// the business's Taskiem chat's line.

import 'dart:convert';

import 'dart:ui' show Tristate;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/passkey.dart' show passkeys;
import 'package:taskiem/chat/bill_pay_now.dart';
import 'package:taskiem/chat/bills_page.dart' show BillsPage;
import 'package:taskiem/chat/cards.dart' show PayWays;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/file_card.dart' show PdfViewerScreen, pdfPages;
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/pay_from_wallet.dart' show youPaysTitle;
import 'package:taskiem/chat/sales.dart' show SaleDetailPage;
import 'package:taskiem/chat/receipts.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/look.dart' show TkCallout;
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/kit/slip.dart' show TkSlipAnswers;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'pay_in_chat_fakes.dart';
import 'sales_fixture.dart' show salePartPaid, saleRow, salesList;
import 'passkey_test.dart' show FakePasskeys;
import 'support.dart';

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

/// Drawn tall enough that the newest cards are built.
void _phone(WidgetTester t, [double height = 1600]) {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

Finder _label(String start) => find.bySemanticsLabel(RegExp('^${RegExp.escape(start)}'));

Future<void> _press(WidgetTester t, String label) async {
  final f = _label(label);
  await t.ensureVisible(f.last);
  await t.pump();
  await t.tap(f.last);
  await _settle(t);
}

Future<void> _pin(WidgetTester t, String digits) async {
  for (final d in digits.split('')) {
    await t.tap(find.bySemanticsLabel(RegExp('^$d\$')).last);
    await t.pump();
  }
  await _settle(t);
}

Future<void> _drain(WidgetTester t) async {
  await t.pumpWidget(const SizedBox());
  await t.pump(const Duration(seconds: 7));
}

Future<void> _linked(WidgetTester t, ({ChatsData chats, LinkConversation conv}) l, {TkMode mode = TkMode.light}) async {
  await t.pumpWidget(TaskiemApp(mode: mode, home: ConversationScreen(data: ConversationData(l.chats, l.conv, follow: false))));
  await _settle(t);
  await _settle(t);
}

void main() {
  setUpAll(loadFonts);

  test('words: how it was paid, what it was for, who approves, the Taskiem chat\'s line', () {
    expect(receiptMethodWords('transfer', 'Wema Bank'), 'Bank transfer, Wema Bank');
    expect(receiptMethodWords('transfer'), 'Bank transfer');
    expect(receiptMethodWords('wallet', 'x'), 'Taskiem wallet');
    expect(youPaidWords('wallet', 8500000), 'You paid ₦85,000 from your wallet');
    expect(youPaidWords('transfer', 140000), 'You paid ₦1,400 by transfer');
    final r = ReceiptCard.fromJson(receiptJson());
    expect(receiptFor(r), 'INV-0008 · order P-F8N6E3');
    expect(receiptVoidWords(ReceiptCard.fromJson(receiptJson(voided: true))), 'Receipt RCT-2026-0042 was voided: the payment was undone.');
    expect(approversWords(['Tunde']), 'Tunde');
    expect(approversWords(['Tunde', 'Ada', 'Bola']), 'Tunde, Ada and Bola');
    expect(sentToApprove(['Tunde']), 'Sent to Tunde to approve');
    expect(youPaysTitle('invoiced'), 'Pay the invoice instead');
    final l = receiptLineOf('Received ₦1,400 from Vedhub · RCT-2026-0042')!;
    expect((l.number, l.from, l.credit), ('RCT-2026-0042', 'Vedhub', false));
    expect(receiptLineOf('₦1,400 from Vedhub kept as their credit · CRN-2026-0003')!.credit, isTrue);
    expect(receiptLineOf('Hello'), isNull);
  });

  testWidgets('a linked bill: two buttons and To pay; Pay by transfer asks for its number', (t) async {
    _phone(t);
    final calls = <http.Request>[];
    await _linked(t, linkedChat(extra: [billCard()], bill: () => billJson(), calls: calls));
    expect(_label('Pay by transfer'), findsOneWidget);
    expect(_label('Pay from wallet'), findsOneWidget);
    expect(find.text('To pay'), findsOneWidget);
    expect(_label('Pay INV-0008'), findsNothing, reason: 'the old single Pay is gone where the bill says its ways');
    await looks(t, 'pay-in-chat-buyer');
    await _press(t, 'Pay by transfer');
    expect(calls.where((r) => r.method == 'POST' && r.url.path == '/v1/bills/B1/transfer'), hasLength(1));
    await _drain(t);
  });

  testWidgets('a linked bill with a number open: Pay by transfer off, Pay from wallet stays; expired, Get a new number', (t) async {
    _phone(t);
    final calls = <http.Request>[];
    var transfer = openTransfer();
    await _linked(t, linkedChat(extra: [billCard(), transferCard()], bill: () => billJson(transfer: transfer), calls: calls));
    expect(find.text('7821 004 963'), findsOneWidget);
    expect(find.text('Good for 29:12'), findsOneWidget);
    final off = t.getSemantics(_label('Pay by transfer').first).getSemanticsData();
    expect(off.flagsCollection.isEnabled, Tristate.isFalse, reason: 'its card holds the number');
    expect(_label('Pay from wallet'), findsOneWidget);
    await _drain(t);

    transfer = {...openTransfer(minutes: -2), 'state': 'expired'};
    await _linked(t, linkedChat(extra: [billCard(), transferCard()], bill: () => billJson(transfer: transfer), calls: calls));
    expect(find.text('This number has expired. Don’t send to it.'), findsOneWidget);
    calls.clear();
    await _press(t, 'Get a new number');
    expect(calls.where((r) => r.method == 'POST' && r.url.path == '/v1/bills/B1/transfer'), hasLength(1));
    await _drain(t);
  });

  testWidgets('a number closed by paying from the wallet: its card stops; the bill Paid; the receipt follows', (t) async {
    _phone(t, 2000);
    await _linked(
      t,
      linkedChat(
        extra: [billCard(), transferCard(), receiptCard(method: 'wallet', detail: null)],
        bill: () => billJson(due: 0, transfer: {...openTransfer(), 'state': 'closed', 'closed_by': 'wallet'}),
      ),
    );
    expect(find.text('Closed: paid from your wallet. Don’t send to this number.'), findsOneWidget);
    expect(find.textContaining('Good for'), findsNothing, reason: 'the countdown stopped');
    expect(find.text('Paid'), findsWidgets);
    expect(_label('Pay from wallet'), findsNothing);
    expect(find.text('You paid ₦1,400 from your wallet'), findsOneWidget, reason: 'the line over the receipt');
    expect(find.text('You paid Mama Tunde\'s Market'), findsOneWidget);
    expect(find.text('Taskiem wallet'), findsOneWidget);
    await _drain(t);
  });

  group('Pay from wallet on a bill', () {
    Future<List<http.Request>> pay(WidgetTester t, Object Function(int n) answer, {Map<String, Object?> Function()? bill, String pin = '1234', List<http.Request>? seen}) async {
      _phone(t);
      final calls = seen ?? <http.Request>[];
      var n = 0;
      await _linked(
        t,
        linkedChat(
          extra: [billCard()],
          bill: bill ?? () => billJson(),
          calls: calls,
          also: (req) async {
            if (req.method != 'POST' || req.url.path != '/v1/bills/B1/pay-now') return null;
            final a = answer(n++);
            return a is http.Response ? a : okJson(a, 202);
          },
        ),
      );
      await _press(t, 'Pay from wallet');
      expect(find.text('Pay ₦1,400 to Mama Tunde\'s Market'), findsOneWidget);
      expect(find.text(walletToWallet), findsOneWidget);
      expect(find.text('₦186,500'), findsOneWidget, reason: 'the wallet now');
      await _pin(t, pin);
      return calls.where((r) => r.method == 'POST' && r.url.path == '/v1/bills/B1/pay-now').toList();
    }

    testWidgets('paid: the PIN, the route and its key sent; the toast; the fee asked for only as the sheet opened', (t) async {
      final calls = <http.Request>[];
      final sent = await pay(t, (_) => payNowAnswer('paid'), seen: calls);
      final reads = calls.where((r) => r.method == 'GET' && r.url.path == '/v1/bills/B1').toList();
      expect(reads.where((r) => r.url.queryParameters['quote'] == 'true'), hasLength(1), reason: 'the PIN sheet opened once');
      expect(reads.where((r) => !r.url.queryParameters.containsKey('quote')), isNotEmpty, reason: 'the card\'s live reads ask no quote');
      expect(sent, hasLength(1));
      expect(jsonDecode(sent.single.body), {'pin': '1234', 'route': 'wallet'});
      expect(sent.single.headers['Idempotency-Key'], startsWith('bill-'));
      expect(find.text('Paid ₦1,400 to Mama Tunde\'s Market'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('paying: the card says Paying until the bill reads paid', (t) async {
      var paid = false;
      final calls = await pay(t, (_) => payNowAnswer('paying'), bill: () => billJson(due: paid ? 0 : 140000, paying: paid ? 0 : 140000));
      expect(calls, hasLength(1));
      expect(find.text('Paying'), findsOneWidget);
      expect(_label('Pay from wallet'), findsNothing);
      paid = true;
      await t.pump(const Duration(seconds: 3));
      await _settle(t);
      expect(find.text('Paid'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('no answer: not known yet, never "not paid"', (t) async {
      await pay(t, (_) => throw http.ClientException('connection reset'));
      expect(find.text(billNotKnown), findsOneWidget);
      await _drain(t);
    });

    testWidgets('failed: the wallet\'s words', (t) async {
      await pay(t, (_) => payNowAnswer('failed', reason: 'Your wallet can’t send this much at once; pay by transfer instead.'));
      expect(find.text('Your wallet can’t send this much at once; pay by transfer instead.'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('a wrong PIN keeps the pad; a route changed shows the sheet again with the bank\'s words', (t) async {
      final sent = await pay(
        t,
        (n) => switch (n) {
          0 => okJson({'error': 'Wrong PIN. 2 tries left.', 'code': 'pin_wrong'}, 400),
          1 => okJson({'error': 'How it goes changed.', 'code': 'route_changed', 'pay_now': bankRoute()}, 409),
          _ => payNowAnswer('paying', route: 'bank'),
        },
      );
      expect(sent, hasLength(1));
      expect(find.text('Wrong PIN. 2 tries left.'), findsOneWidget);
      await _pin(t, '1234');
      expect(find.textContaining('has no Taskiem wallet, so this goes by bank transfer'), findsOneWidget);
      expect(find.text(byBankTitle), findsOneWidget);
      expect(find.text(routeChangedTitle), findsOneWidget);
      expect(find.text(routeChangedWords), findsOneWidget);
      expect(find.byType(TkCallout), findsNWidgets(2), reason: 'the kit\'s notes, not boxes drawn by hand');
      await _pin(t, '1234');
      expect(find.textContaining('Paying Mama Tunde\'s Market'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('staff: Ask to pay from wallet sends it; the chat says who approves', (t) async {
      _phone(t);
      final calls = <http.Request>[];
      var asked = false;
      await _linked(
        t,
        linkedChat(
          extra: [billCard()],
          // Once asked, the bill says so (pending), and offers no wallet way.
          bill: () => asked ? billJson(ways: const ['transfer'], pending: billPending()) : billJson(ways: const ['transfer', 'taskiem', 'wallet_approval']),
          calls: calls,
          also: (req) async {
            if (req.method != 'POST' || req.url.path != '/v1/bills/B1/pay-now') return null;
            asked = true;
            return okJson(payNowAnswer('approval', approvers: ['Tunde']), 202);
          },
        ),
      );
      expect(_label('Pay from wallet'), findsNothing);
      await _press(t, 'Ask to pay from wallet');
      final sent = calls.where((r) => r.method == 'POST' && r.url.path == '/v1/bills/B1/pay-now').toList();
      expect(sent, hasLength(1));
      expect(jsonDecode(sent.single.body), {'route': 'wallet'}, reason: 'no PIN: it goes for approval');
      expect(find.text('Sent to Tunde to approve'), findsNWidgets(2), reason: 'the line under the bill and the toast');
      expect(_label('Ask to pay from wallet'), findsNothing, reason: 'not while it waits');
      await _drain(t);
      // Opened again: the bill still says so.
      await _linked(t, linkedChat(extra: [billCard()], bill: () => billJson(ways: const ['transfer'], pending: billPending())));
      expect(find.text('Sent to Tunde to approve'), findsOneWidget, reason: 'read from the bill, not kept in the phone');
      expect(_label('Ask to pay from wallet'), findsNothing);
      expect(_label('Pay from wallet'), findsNothing);
      await _drain(t);
    });

    testWidgets('the first payment turns paying bills on: the toast says so, its action opens Money › Bills', (t) async {
      await pay(t, (_) => payNowAnswer('paid', turnedOn: true));
      expect(find.text('Paid. $turnedOnWords'), findsOneWidget);
      expect(find.text(turnedOnAction), findsOneWidget, reason: 'the bold words at its end');
      expect(find.text('Paid ₦1,400 to Mama Tunde\'s Market'), findsNothing, reason: 'one toast');
      await t.tap(find.text(turnedOnAction));
      await _settle(t);
      expect(find.byType(BillsPage), findsOneWidget);
      await _drain(t);
    });

    testWidgets('four eyes: the first payment waits for a second person; Pay from wallet off, Pay by transfer on, the line says whom', (t) async {
      var asked = false;
      final sent = await pay(
        t,
        (_) {
          asked = true;
          return {'state': 'setup_approval', 'route': 'wallet', 'approvers': ['Tunde'], 'since': '2026-11-11T12:35:00Z'};
        },
        bill: () => asked ? billJson(ways: const ['transfer'], pending: billPending(state: 'setup_approval')) : billJson(),
      );
      expect(sent, hasLength(1));
      const waits = 'Waiting for Tunde to approve paying bills from your wallet';
      expect(waitingToTurnOn(['Tunde']), waits);
      expect(find.text(waits), findsNWidgets(2), reason: 'the line under the bill and the toast');
      await _drain(t);
      // Opened again: read from the bill; the wallet's button there, and off.
      _phone(t);
      await _linked(t, linkedChat(extra: [billCard()], bill: () => billJson(ways: const ['transfer'], pending: billPending(state: 'setup_approval'))));
      expect(find.text(waits), findsOneWidget);
      final wallet = _label('Pay from wallet');
      expect(wallet, findsOneWidget);
      expect(t.getSemantics(wallet).getSemanticsData().flagsCollection.isEnabled.toString(), 'Tristate.isFalse');
      final transfer = _label('Pay by transfer');
      expect(t.getSemantics(transfer).getSemanticsData().flagsCollection.isEnabled.toString(), 'Tristate.isTrue');
      await _drain(t);
    });

    testWidgets('opened again while a payment is on its way: Paying…, no wallet way, until the bill reads paid', (t) async {
      _phone(t);
      var paid = false;
      await _linked(
        t,
        linkedChat(
          extra: [billCard()],
          bill: () => paid ? billJson(due: 0) : billJson(ways: const ['transfer'], paying: 140000, pending: billPending(state: 'paying')),
        ),
      );
      expect(find.text('Paying…'), findsOneWidget);
      expect(find.text('Paying'), findsOneWidget, reason: 'its state');
      expect(_label('Pay from wallet'), findsNothing);
      paid = true;
      await t.pump(const Duration(seconds: 3));
      await _settle(t);
      expect(find.text('Paid'), findsOneWidget);
      expect(find.text('Paying…'), findsNothing);
      await _drain(t);
    });

    testWidgets('over the PIN\'s limit: the passkey, for the bill', (t) async {
      final phone = FakePasskeys();
      final was = passkeys;
      passkeys = phone;
      addTearDown(() => passkeys = was);
      _phone(t);
      final calls = <http.Request>[];
      await _linked(
        t,
        linkedChat(
          extra: [billCard()],
          bill: () => billJson(payNow: walletRoute(stepUp: const ['passkey'])),
          calls: calls,
          also: (req) async => switch ('${req.method} ${req.url.path}') {
            'POST /v1/me/step-up/options' => okJson({
              'publicKey': {'challenge': 'c', 'rpId': 'taskiem.example'},
            }),
            'POST /v1/bills/B1/pay-now' => okJson(payNowAnswer('paid'), 202),
            _ => null,
          },
        ),
      );
      await _press(t, 'Pay from wallet');
      expect(find.text('Enter your PIN'), findsNothing, reason: 'no pad over the PIN\'s limit');
      await _press(t, 'Pay with passkey');
      final options = calls.where((r) => r.url.path == '/v1/me/step-up/options').single;
      expect(jsonDecode(options.body), {'operation': 'money.pay', 'target': 'bill:B1'});
      final sent = calls.where((r) => r.url.path == '/v1/bills/B1/pay-now').single;
      final body = jsonDecode(sent.body) as Map<String, dynamic>;
      expect(body['passkey'], isNotNull);
      expect(body['route'], 'wallet');
      await _drain(t);
    });

    testWidgets('the sheet, pictured; a number open: the warning', (t) async {
      _phone(t, 900);
      await _linked(t, linkedChat(extra: [billCard(), transferCard()], bill: () => billJson(transfer: openTransfer())));
      await _press(t, 'Pay from wallet');
      expect(find.text(transferOpenTitle), findsOneWidget);
      expect(find.text(transferOpenWords), findsOneWidget);
      expect(find.byType(TkCallout), findsOneWidget);
      await looks(t, 'pay-pin-sheet');
      await _drain(t);
    });
  });

  testWidgets('the seller\'s side: the line over the receipt, Taskiem sent this for you, its PDF', (t) async {
    _phone(t);
    final calls = <http.Request>[];
    final l = linkedChat(
      extra: [
        linkCard('inv-1', {'doc': 'invoice', 'event': 'bill', 'reference': 'INV-0008', 'id': 'INV-0008', 'amount_kobo': 140000}, '2026-11-11T12:20:00Z', mine: true),
        receiptCard(mine: true),
      ],
      calls: calls,
      also: (req) async => req.url.path == '/v1/receipts/r-RCT-2026-0042/pdf' ? http.Response.bytes(utf8.encode('%PDF-1.4'), 200, headers: {'content-type': 'application/pdf'}) : null,
    );
    final was = pdfPages;
    pdfPages = (bytes, name, onPage) => const SizedBox();
    addTearDown(() => pdfPages = was);
    await _linked(t, l);
    expect(find.text('Ada\'s Kitchen paid ₦1,400 by transfer'), findsOneWidget);
    expect(find.textContaining('Taskiem sent this for you'), findsOneWidget);
    await looks(t, 'receipt-card');
    await _press(t, 'Download PDF of RCT-2026-0042');
    expect(calls.where((r) => r.url.path == '/v1/receipts/r-RCT-2026-0042/pdf'), hasLength(1));
    expect(find.byType(PdfViewerScreen), findsOneWidget);
    await _drain(t);
  });

  testWidgets('the buyer\'s side: Download PDF on the receipt card and page, and the credit note\'s, through the link', (t) async {
    _phone(t, 2000);
    final calls = <http.Request>[];
    const base = '/v1/link-chats/$linkId';
    final l = linkedChat(
      extra: [billCard(), receiptCard(), creditCard()],
      bill: () => billJson(due: 0),
      calls: calls,
      also: (req) async => req.url.path == '$base/receipts/r-RCT-2026-0042/pdf' || req.url.path == '$base/credit-notes/c-1/pdf'
          ? http.Response.bytes(utf8.encode('%PDF-1.4'), 200, headers: {'content-type': 'application/pdf'})
          : null,
    );
    final was = pdfPages;
    pdfPages = (bytes, name, onPage) => const SizedBox();
    addTearDown(() => pdfPages = was);
    await _linked(t, l);
    expect(find.text('You paid Mama Tunde\'s Market'), findsOneWidget);
    await _press(t, 'Download PDF of RCT-2026-0042');
    expect(calls.where((r) => r.url.path == '$base/receipts/r-RCT-2026-0042/pdf'), hasLength(1));
    expect(calls.where((r) => r.url.path.startsWith('/v1/receipts/')), isEmpty, reason: 'the seller\'s own route is not the buyer\'s');
    expect(find.byType(PdfViewerScreen), findsOneWidget);

    await t.pumpWidget(const SizedBox());
    await _linked(t, l);
    await _press(t, 'View receipt RCT-2026-0042');
    expect(find.textContaining(' · Receipt RCT-2026-0042'), findsOneWidget);
    await _press(t, 'Download');
    expect(calls.where((r) => r.url.path == '$base/receipts/r-RCT-2026-0042/pdf'), hasLength(2));
    expect(find.byType(PdfViewerScreen), findsOneWidget);

    await t.pumpWidget(const SizedBox());
    await _linked(t, l);
    await _press(t, 'View credit note CRN-2026-0003');
    await _press(t, 'Download');
    expect(calls.where((r) => r.url.path == '$base/credit-notes/c-1/pdf'), hasLength(1));
    expect(find.byType(PdfViewerScreen), findsOneWidget);
    await _drain(t);
  });

  testWidgets('a receipt voided: the line, and its card Voided', (t) async {
    _phone(t, 2000);
    await _linked(t, linkedChat(extra: [billCard(), receiptCard(), receiptCard(event: 'voided', id: 'rc-2', at: '2026-11-11T12:39:00Z')], bill: () => billJson()));
    expect(find.textContaining('was voided: the payment was undone.', findRichText: true), findsOneWidget);
    expect(find.text('Voided'), findsOneWidget);
    expect(_label('Pay from wallet'), findsOneWidget, reason: 'the bill is due again');
    // Its page says so too: its own card was written before it was voided.
    await _press(t, 'View receipt RCT-2026-0042');
    expect(find.text('Voided: the payment was undone'), findsOneWidget);
    expect(find.text('Paid in full'), findsNothing);
    await _drain(t);
  });

  testWidgets('a credit note in the linked chat: its words, the credit, its page', (t) async {
    _phone(t, 2000);
    await _linked(t, linkedChat(extra: [billCard(), receiptCard(), creditCard()], bill: () => billJson(due: 0)));
    expect(find.textContaining('also arrived, after invoice INV-0008 was paid'), findsOneWidget);
    expect(find.text('Credit with Mama Tunde\'s Market'), findsOneWidget);
    await _press(t, 'View credit note CRN-2026-0003');
    expect(find.textContaining(' · Credit note CRN-2026-0003'), findsOneWidget);
    expect(find.text('Check this credit note'), findsOneWidget);
    await looks(t, 'credit-note-page');
    await _drain(t);
  });

  group('a person\'s chat', () {
    Future<PersonApi> open(WidgetTester t, List<Map<String, Object?>> Function() messages, {Map<String, Object?> Function()? transfer}) async {
      _phone(t);
      final api = personChatApi(messages, transfer: transfer);
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => personAt))));
      await _settle(t);
      return api;
    }

    testWidgets('an invoice due: two buttons; Pay by transfer puts its card in the thread', (t) async {
      final api = await open(t, () => [invoiceMessage()]);
      expect(_label('Pay by transfer'), findsOneWidget);
      expect(_label('Pay from my wallet'), findsOneWidget);
      expect(find.text('To pay'), findsOneWidget);
      expect(api.sent('GET', '/v1/me/chats/c1/invoices/I31/transfer'), hasLength(1), reason: 'read once: no number yet, nothing drawn');
      expect(find.textContaining('PAY BY TRANSFER'), findsNothing);
      await _press(t, 'Pay by transfer');
      expect(api.sent('POST', '/v1/me/chats/c1/invoices/I31/transfer'), hasLength(1));
      expect(find.text('7821 004 963'), findsOneWidget, reason: 'in the thread, not a sheet');
      expect(find.text('Good for 58:40'), findsOneWidget);
      expect(t.getSemantics(_label('Pay by transfer').first).getSemanticsData().flagsCollection.isEnabled, Tristate.isFalse);
      await _drain(t);
    });

    testWidgets('a number past its time: Get a new number asks again; closed says not to send', (t) async {
      var state = 'expired';
      final api = await open(t, () => [invoiceMessage()], transfer: () => personTransfer(state: state, minutes: -1, closedBy: state == 'closed' ? 'wallet' : null));
      expect(find.text('This number has expired. Don’t send to it.'), findsOneWidget);
      await _press(t, 'Get a new number');
      expect(api.sent('POST', '/v1/me/chats/c1/invoices/I31/transfer'), hasLength(1));
      await _drain(t);
      state = 'closed';
      await open(t, () => [invoiceMessage()], transfer: () => personTransfer(state: state, closedBy: 'wallet'));
      expect(find.text('Closed: paid from your wallet. Don’t send to this number.'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('paid from the wallet: then the line, the receipt, its page and PDF; the credit note', (t) async {
      final api = await open(t, () => [invoiceMessage(paid: true), personReceiptMessage(), personCreditMessage()]);
      api.routes['GET /v1/me/chats/c1/receipts/r-RCT-2026-0117/pdf'] = (_) => http.Response.bytes(utf8.encode('%PDF-1.4'), 200, headers: {'content-type': 'application/pdf'});
      final was = pdfPages;
      pdfPages = (bytes, name, onPage) => const SizedBox();
      addTearDown(() => pdfPages = was);
      expect(find.text('Paid'), findsWidgets);
      expect(_label('Pay from my wallet'), findsNothing);
      expect(find.text('You paid ₦85,000 from your wallet'), findsOneWidget);
      expect(find.text('Credit with Ada’s Kitchen'), findsOneWidget);
      await _press(t, 'View receipt RCT-2026-0117');
      expect(find.textContaining(' · Receipt RCT-2026-0117'), findsOneWidget);
      expect(find.text('Paid in full'), findsOneWidget);
      await looks(t, 'receipt-page');
      await _press(t, 'Download');
      expect(api.sent('GET', '/v1/me/chats/c1/receipts/r-RCT-2026-0117/pdf'), hasLength(1));
      expect(find.byType(PdfViewerScreen), findsOneWidget);
      await _drain(t);
    });

    testWidgets('an invoiced order: Invoiced as INV-0032, no way to pay of its own; its number closed; the sale opens', (t) async {
      Map<String, Object?> order() => {
        'id': 'm-ord',
        'mine': false,
        'kind': 'card',
        'body': 'Order P-H2K9W1',
        'card': {
          'type': 'pay',
          'reference': 'P-H2K9W1',
          'title': 'Order P-H2K9W1',
          'status': 'accepted',
          'total_kobo': 2400000,
          'due_kobo': 2400000,
          'url': 'https://pay.taskiem.test/o/P-H2K9W1',
          'invoice': {'id': 'i32', 'number': 'INV-0032', 'status': 'part_paid'},
        },
        'read_at': null,
        'created_at': '2026-11-16T12:01:00Z',
      };
      _phone(t);
      final api = personChatApi(() => [order()]);
      api.routes['GET /v1/me/chats/c1/orders/P-H2K9W1/transfer'] = (_) => {
        'order': 'P-H2K9W1',
        'reference': 'P-H2K9W1',
        'due_kobo': 0,
        'state': 'closed',
        'closed_by': 'invoiced',
        'invoiced_as': {'id': 'i32', 'number': 'INV-0032', 'status': 'part_paid'},
        'bank_name': 'Wema Bank',
        'account_number': '7821004963',
        'account_name': 'Taskiem / Ada’s Kitchen',
        'amount_kobo': 2400000,
        'expires_at': personAt.add(const Duration(minutes: 20)).toIso8601String(),
      };
      api.routes['GET /v1/me/chats/c1/sales'] = (r) => salesList(
        side: 'person',
        title: 'Your orders with Ada’s Kitchen',
        party: 'Ada’s Kitchen',
        rows: [saleRow('s32', 'order', ['P-H2K9W1', 'INV-0032'], 'Party tray', '2026-11-16T12:01:00Z', 2400000, 'part_paid', paid: 1200000, receipts: 1)],
      );
      api.routes['GET /v1/me/chats/c1/sales/s32'] = (_) => salePartPaid(side: 'person', party: 'Ada’s Kitchen');
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, now: () => personAt))));
      await _settle(t);
      expect(find.text('Invoiced as INV-0032'), findsOneWidget);
      expect(find.text('Part-paid'), findsOneWidget, reason: 'the invoice\'s state');
      expect(find.bySemanticsLabel(RegExp('^Pay (by transfer|from wallet),')), findsNothing);
      expect(_label('Pay from my wallet'), findsNothing);
      expect(find.text('Pay'), findsNothing, reason: 'its pay link is not offered: it is paid through the invoice');
      expect(find.text('Closed: this order was invoiced as INV-0032. Pay the invoice instead.'), findsOneWidget);
      await _press(t, 'Invoiced as INV-0032');
      expect(api.sent('GET', '/v1/me/chats/c1/sales').where((r) => r.url.queryParameters['q'] == 'INV-0032'), hasLength(1));
      await t.pumpAndSettle();
      expect(find.byType(SaleDetailPage), findsOneWidget);
      expect(api.sent('GET', '/v1/me/chats/c1/sales/s32'), hasLength(1));
      await _drain(t);
    });

    testWidgets('a receipt voided, in other words: its line, by its state', (t) async {
      await open(t, () => [
        invoiceMessage(),
        personReceiptMessage(voided: true),
        personReceiptMessage(voided: true, id: 'm-void', line: 'Reçu RCT-2026-0117 annulé.', at: '2026-11-16T12:09:00Z'),
      ]);
      expect(find.textContaining('annulé.', findRichText: true), findsOneWidget);
      expect(find.text('Voided'), findsOneWidget, reason: 'the receipt\'s own card, once');
      await _drain(t);
    });

    testWidgets('a receipt voided: its line', (t) async {
      await open(t, () => [
        invoiceMessage(),
        personReceiptMessage(voided: true),
        personReceiptMessage(voided: true, id: 'm-void', line: 'Receipt RCT-2026-0117 was voided: the payment was undone.', at: '2026-11-16T12:09:00Z'),
      ]);
      expect(find.textContaining('was voided: the payment was undone.', findRichText: true), findsOneWidget);
      expect(find.text('Voided'), findsOneWidget);
      await _drain(t);
    });
  });

  testWidgets('the business\'s Taskiem chat: a customer\'s receipt line opens the receipt', (t) async {
    _phone(t, 1200);
    final f = Fixture('chat-taskiem');
    final calls = <http.Request>[];
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          calls.add(req);
          if (req.method == 'GET' && req.url.path == '/v1/taskiem-chat' && !req.url.queryParameters.containsKey('after')) {
            final page = f.json('/v1/taskiem-chat');
            (page['messages'] as List).add({'id': 'rl-1', 'channel': 'web', 'inbound': false, 'kind': 'customer_receipt', 'text': 'Received ₦1,400 from Vedhub · RCT-2026-0042', 'created_at': '2026-11-11T13:25:00Z'});
            return okJson(page);
          }
          if (req.url.path == '/v1/receipts/RCT-2026-0042') return okJson(receiptJson());
          return null;
        },
      ),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await _settle(t);
    final line = find.textContaining('Received ₦1,400 from Vedhub', findRichText: true);
    expect(line, findsOneWidget);
    await t.ensureVisible(line);
    await t.tap(line);
    await _settle(t);
    expect(calls.where((r) => r.url.path == '/v1/receipts/RCT-2026-0042'), hasLength(1));
    expect(find.textContaining(' · Receipt RCT-2026-0042'), findsOneWidget);
    expect(find.text('Vedhub'), findsOneWidget, reason: 'received from');
    await _drain(t);
  });

  testWidgets('large text: the bill\'s buttons and the receipt page cut nothing off, all pressable', (t) async {
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: ReceiptPage(auth: PersonApi().auth(), receipt: ReceiptCard.fromJson(receiptJson()), business: 'Mama Tunde’s Market', from: 'Ada’s Kitchen', pdfPath: '/x')));
    await expectLargeText(
      t,
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(
          title: 'Cards',
          children: [
            Padding(
              padding: const EdgeInsets.all(16),
              child: TkSlipAnswers(PayWays(onTransfer: () {}, onWallet: () {}, reference: 'INV-0008', amountKobo: 140000).answers, start: true),
            ),
            CreditCardView(credit: CreditNoteCard.fromJson(creditJson()), words: creditWordsBuyer, business: 'Mama Tunde’s Market', onView: () {}),
          ],
        ),
      ),
    );
  });
}
