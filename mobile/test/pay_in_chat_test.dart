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
import 'package:taskiem/chat/cards.dart' show PayButtons;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/file_card.dart' show PdfViewerScreen, pdfPages;
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/receipts.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'pay_in_chat_fakes.dart';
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
    expect(receiptMethodWords('transfer', 'Wema Bank'), 'Transfer, Wema Bank');
    expect(receiptMethodWords('wallet', 'x'), 'Taskiem wallet');
    expect(youPaidWords('wallet', 8500000), 'You paid ₦85,000 from your wallet');
    expect(youPaidWords('transfer', 140000), 'You paid ₦1,400 by transfer');
    final r = ReceiptCard.fromJson(receiptJson());
    expect(receiptFor(r), 'INV-0008 · order P-F8N6E3');
    expect(receiptVoidWords(ReceiptCard.fromJson(receiptJson(voided: true))), 'Receipt RCT-2026-0042 was voided: the payment was undone.');
    expect(approversWords(['Tunde']), 'Tunde');
    expect(approversWords(['Tunde', 'Ada', 'Bola']), 'Tunde, Ada and Bola');
    expect(sentToApprove(['Tunde']), 'Sent to Tunde to approve');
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
    final off = t.getSemantics(_label('Pay by transfer').first);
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
    Future<List<http.Request>> pay(WidgetTester t, Object Function(int n) answer, {Map<String, Object?> Function()? bill, String pin = '1234'}) async {
      _phone(t);
      final calls = <http.Request>[];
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

    testWidgets('paid: the PIN, the route and its key sent; the toast', (t) async {
      final sent = await pay(t, (_) => payNowAnswer('paid'));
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
      expect(find.text('How this payment goes has changed. Check it, then confirm again.'), findsOneWidget);
      await _pin(t, '1234');
      expect(find.textContaining('Paying Mama Tunde\'s Market'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('staff: Ask to pay from wallet sends it; the chat says who approves', (t) async {
      _phone(t);
      final calls = <http.Request>[];
      await _linked(
        t,
        linkedChat(
          extra: [billCard()],
          bill: () => billJson(ways: const ['transfer', 'taskiem', 'wallet_approval']),
          calls: calls,
          also: (req) async => req.method == 'POST' && req.url.path == '/v1/bills/B1/pay-now' ? okJson(payNowAnswer('approval', approvers: ['Tunde']), 202) : null,
        ),
      );
      expect(_label('Pay from wallet'), findsNothing);
      await _press(t, 'Ask to pay from wallet');
      final sent = calls.where((r) => r.method == 'POST' && r.url.path == '/v1/bills/B1/pay-now').toList();
      expect(sent, hasLength(1));
      expect(jsonDecode(sent.single.body), {'route': 'wallet'}, reason: 'no PIN: it goes for approval');
      expect(find.text('Sent to Tunde to approve'), findsNWidgets(2), reason: 'the line under the bill and the toast');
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
      expect(find.text(transferOpenWarning), findsOneWidget);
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
    expect(find.text('Receipt RCT-2026-0042'), findsOneWidget);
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
    await _drain(t);
  });

  testWidgets('a credit note in the linked chat: its words, the credit, its page', (t) async {
    _phone(t, 2000);
    await _linked(t, linkedChat(extra: [billCard(), receiptCard(), creditCard()], bill: () => billJson(due: 0)));
    expect(find.textContaining('also arrived, after invoice INV-0008 was paid'), findsOneWidget);
    expect(find.text('Credit with Mama Tunde\'s Market'), findsOneWidget);
    await _press(t, 'View credit note CRN-2026-0003');
    expect(find.text('Credit note CRN-2026-0003'), findsOneWidget);
    expect(find.text('Check this credit note'), findsOneWidget);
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
      expect(_label('Pay from wallet'), findsOneWidget);
      expect(find.text('To pay'), findsOneWidget);
      expect(api.sent('GET', '/v1/me/chats/c1/invoices/I31/transfer'), hasLength(1), reason: 'read once: no number yet, nothing drawn');
      expect(find.textContaining('PAY BY TRANSFER'), findsNothing);
      await _press(t, 'Pay by transfer');
      expect(api.sent('POST', '/v1/me/chats/c1/invoices/I31/transfer'), hasLength(1));
      expect(find.text('7821 004 963'), findsOneWidget, reason: 'in the thread, not a sheet');
      expect(find.text('Good for 58:40'), findsOneWidget);
      expect(t.getSemantics(_label('Pay by transfer').first).flagsCollection.isEnabled, Tristate.isFalse);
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
      expect(_label('Pay from wallet'), findsNothing);
      expect(find.text('You paid ₦85,000 from your wallet'), findsOneWidget);
      expect(find.text('Credit with Ada’s Kitchen'), findsOneWidget);
      await _press(t, 'View receipt RCT-2026-0117');
      expect(find.text('Receipt RCT-2026-0117'), findsOneWidget);
      expect(find.text('Paid in full'), findsOneWidget);
      await looks(t, 'receipt-page');
      await _press(t, 'Download');
      expect(api.sent('GET', '/v1/me/chats/c1/receipts/r-RCT-2026-0117/pdf'), hasLength(1));
      expect(find.byType(PdfViewerScreen), findsOneWidget);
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
    expect(find.text('Receipt RCT-2026-0042'), findsOneWidget);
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
              child: PayButtons(onTransfer: () {}, onWallet: () {}, walletLabel: 'Ask to pay from wallet', reference: 'INV-0008', amountKobo: 140000),
            ),
            CreditCardView(credit: CreditNoteCard.fromJson(creditJson()), words: creditWordsBuyer, business: 'Mama Tunde’s Market', onView: () {}),
          ],
        ),
      ),
    );
  });
}
