// Sales between two parties (docs/spec/invoices-and-money-log.md §6.8), as
// the phone uses them: "Sales" with its count in each kind of chat's menu
// (and the linked chat's Contact info); the list's filters, search and
// paging, by month; a sale's steps and documents; Download all, See in chat
// (the chat opened around the message, flashed), Pay, Remind them and
// Invoice this order, each only on the side that has it.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' hide SalePage;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/customer.dart';
import 'package:taskiem/chat/sales.dart';
import 'package:taskiem/chat/thread.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'my_chats_test.dart' show conversation, messages, openChat;
import 'sales_fixture.dart';
import 'support.dart';

const _chidi = '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab';
const _link = '828e255f-dc0f-4dd3-bb19-0ba2764778d3';

http.Response _ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  // The figure on the green has counted up.
  await t.pump(const Duration(seconds: 1));
}

void _phone(WidgetTester t, [double height = 844]) {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// The stand-in server's sales answers, by sale; [asks] has every request.
Future<http.Response?> Function(http.Request) _sales(List<http.Request> asks, {Map<String, Object?> Function(String sale)? sale, Map<String, Object?>? list}) => (req) async {
  final p = req.url.path;
  if (p.contains('/sales') || p.contains('/receipts') || p.contains('/credit-notes') || p.contains('/invoice') || p.contains('/transfer') || p.contains('/storefront/orders/')) asks.add(req);
  if (p.endsWith('/sales')) return _ok(list ?? salesList(more: true, next: 'next-1'));
  final m = RegExp(r'/sales/([^/]+)$').firstMatch(p);
  if (m != null) {
    final id = m.group(1)!;
    final s = sale?.call(id) ??
        switch (id) {
          's1' => saleToRemind(),
          's2' => salePaidWithCredit(),
          's3' => salePartPaid(),
          's6' => saleCancelled(),
          's9' => saleNotSent(),
          _ => saleToInvoice(),
        };
    return _ok(s);
  }
  return null;
};

void main() {
  setUpAll(loadFonts);

  group('the menus', () {
    testWidgets('a customer\'s chat: Sales with its count, opening the list', (t) async {
      _phone(t);
      final f = Fixture('customer-chidi');
      final asks = <http.Request>[];
      final data = CustomerData(ChatsData(f.auth(also: _sales(asks)), now: () => f.at), _chidi, follow: false);
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: data)));
      await _settle(t);
      expect(asks.single.url.queryParameters['summary'], 'true');
      expect(asks.single.url.path, '/v1/customer-chats/$_chidi/sales');
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('Sales'), findsOneWidget);
      expect(find.text('14 · ₦486,500'), findsOneWidget);
      await looks(t, 'sales-menu');
      await t.tap(find.text('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('Sales to Vedhub'), findsOneWidget);
      expect(asks.last.url.queryParameters.containsKey('summary'), isFalse);
    });

    testWidgets('a customer\'s chat: no Sales for staff who cannot read invoices', (t) async {
      _phone(t);
      final f = Fixture('customer-chidi');
      final asks = <http.Request>[];
      final auth = f.auth(also: _sales(asks));
      auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': ['order.handle', 'chat.trade']});
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(ChatsData(auth, now: () => f.at), _chidi, follow: false))));
      await _settle(t);
      expect(asks, isEmpty);
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('Sales'), findsNothing);
    });

    testWidgets('the person\'s chat with a business: Sales with its count', (t) async {
      _phone(t, 1400);
      final api = conversation();
      api.routes['GET /v1/me/chats/c1/sales'] = (_) => salesList(side: 'person', title: 'Your orders with Mama’s Kitchen', party: 'Mama’s Kitchen', chat: {'kind': 'person', 'id': 'c1'});
      await openChat(t, api);
      expect(api.sent('GET', '/v1/me/chats/c1/sales').single.url.queryParameters['summary'], 'true');
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('Sales'), findsOneWidget);
      expect(find.text('14 · ₦486,500'), findsOneWidget);
      await t.tap(find.text('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('Your orders with Mama’s Kitchen'), findsOneWidget);
      expect(find.text('Ordered'), findsOneWidget, reason: 'the person ordered, the business sold');
      expect(find.text('Bought'), findsNothing);
    });

    testWidgets('the menu\'s note read again as a receipt comes in, and after the Sales pages', (t) async {
      _phone(t, 1400);
      final api = conversation();
      var sold = 14;
      api.routes['GET /v1/me/chats/c1/sales'] = (_) => {
        ...salesList(side: 'person', title: 'Your orders with Mama’s Kitchen', party: 'Mama’s Kitchen', chat: {'kind': 'person', 'id': 'c1'}),
        'totals': {...salesTotals, 'sales': sold},
      };
      final d = await openChat(t, api);
      int summaries() => api.sent('GET', '/v1/me/chats/c1/sales').where((r) => r.url.queryParameters['summary'] == 'true').length;
      expect(summaries(), 1);
      // A plain message: nothing read again.
      api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
        'messages': [
          ...messages,
          {'id': 'n1', 'mine': false, 'kind': 'text', 'body': 'Thanks!', 'read_at': null, 'created_at': '2026-11-16T10:40:00Z'},
        ],
        'more': false,
      };
      await t.runAsync(d.refresh);
      await _settle(t);
      expect(summaries(), 1);
      // A receipt: read again.
      sold = 15;
      api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
        'messages': [
          ...messages,
          {'id': 'n1', 'mine': false, 'kind': 'text', 'body': 'Thanks!', 'read_at': null, 'created_at': '2026-11-16T10:40:00Z'},
          {
            'id': 'n2',
            'mine': false,
            'kind': 'card',
            'body': 'Receipt RCT-2026-0117',
            'card': {'type': 'receipt', 'reference': 'RCT-2026-0117', 'title': 'Receipt RCT-2026-0117', 'status': 'paid', 'total_kobo': 140000},
            'read_at': null,
            'created_at': '2026-11-16T10:41:00Z',
          },
        ],
        'more': false,
      };
      await t.runAsync(d.refresh);
      await _settle(t);
      expect(summaries(), 2);
      expect(d.sales.value?.sales, 15);
      // Back from the Sales pages: read again.
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      await t.tap(find.text('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      await t.tap(find.bySemanticsLabel('Back to the chat'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(summaries(), 3);
    });

    testWidgets('the list: a refresh that fails keeps the list and says so', (t) async {
      _phone(t);
      var down = false;
      final f = Fixture('chats');
      final serve = _sales(<http.Request>[]);
      final rel = SalesWith.customer(f.auth(also: (r) async => down && r.url.path.endsWith('/sales') ? _ok({'error': 'The sales could not be read'}, 500) : serve(r)), 'c1');
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesListPage(rel: rel)));
      await _settle(t);
      expect(find.text('20 × Phone case, black'), findsOneWidget);
      down = true;
      await t.tap(find.bySemanticsLabel('To pay'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('20 × Phone case, black'), findsOneWidget, reason: 'the list as it was');
      expect(find.text('The sales could not be read'), findsOneWidget);
      await t.pump(const Duration(seconds: 7));
    });

    testWidgets('a linked business\'s chat: Sales in the menu and in Contact info', (t) async {
      _phone(t);
      final f = Fixture('chat-info');
      final asks = <http.Request>[];
      final chats = ChatsData(f.auth(also: _sales(asks, list: salesList(side: 'buyer', title: 'Purchases from Mama Tunde’s Market', party: 'Mama Tunde’s Market'))), now: () => f.at)..load();
      final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
      await _settle(t);
      expect(asks.where((r) => r.url.path == '/v1/link-chats/$_link/sales' && r.url.queryParameters['summary'] == 'true'), hasLength(1));
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('14 · ₦486,500'), findsOneWidget);
      await t.tap(find.text('Contact info'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.bySemanticsLabel('Sales'), findsOneWidget);
      await t.tap(find.bySemanticsLabel('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('Purchases from Mama Tunde’s Market'), findsOneWidget);
      expect(find.textContaining('You still owe · '), findsOneWidget, reason: 'the buyer\'s words');
    });
  });

  group('the list', () {
    Future<List<http.Request>> open(WidgetTester t, {Map<String, Object?>? list}) async {
      _phone(t, 2000);
      final asks = <http.Request>[];
      final f = Fixture('chats');
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesListPage(rel: SalesWith.customer(f.auth(also: _sales(asks, list: list)), 'c1'))));
      await _settle(t);
      return asks;
    }

    testWidgets('four figures, rows by month, newest first; the states in words', (t) async {
      final asks = await open(t);
      expect(asks.single.url.queryParameters, isEmpty, reason: 'All: no filter, no words');
      expect(find.text('14 sales since March 2026'), findsOneWidget);
      expect(find.text('₦486,500'), findsOneWidget);
      expect(find.text('₦55,250'), findsOneWidget);
      expect(find.text('Their credit with you'), findsOneWidget);
      final months = ['December 2026', 'November 2026', 'October 2026'];
      for (final m in months) {
        expect(find.text(m), findsOneWidget);
      }
      expect(t.getTopLeft(find.text(months[0])).dy, lessThan(t.getTopLeft(find.text(months[1])).dy));
      expect(t.getTopLeft(find.text(months[1])).dy, lessThan(t.getTopLeft(find.text(months[2])).dy));
      expect(find.text('P-H2K9W1 · INV-0011 · 12 Dec'), findsOneWidget);
      expect(find.text('₦31,250 left'), findsOneWidget);
      expect(find.text('Cancelled'), findsWidgets);
      await looks(t, 'sales-list');
    });

    testWidgets('a filter, words typed and Show more: each asks the server', (t) async {
      final asks = await open(t);
      await t.tap(find.bySemanticsLabel('To pay'));
      await _settle(t);
      expect(asks.last.url.queryParameters, {'filter': 'to_pay'});
      await t.enterText(find.byType(EditableText), 'phone case');
      await t.pump(const Duration(milliseconds: 400));
      await _settle(t);
      expect(asks.last.url.queryParameters, {'filter': 'to_pay', 'q': 'phone case'});
      await t.ensureVisible(find.text('Show more'));
      await t.tap(find.text('Show more'));
      await _settle(t);
      expect(asks.last.url.queryParameters, {'filter': 'to_pay', 'q': 'phone case', 'cursor': 'next-1'});
    });

    testWidgets('nothing found: said for the words typed', (t) async {
      await open(t, list: salesList(rows: []));
      expect(find.text('No sales yet'), findsOneWidget);
      await t.enterText(find.byType(EditableText), 'zz');
      await t.pump(const Duration(milliseconds: 400));
      await _settle(t);
      expect(find.text('No sale matches “zz”'), findsOneWidget);
    });
  });

  group('a sale', () {
    Future<(List<http.Request>, List<String>)> open(WidgetTester t, String sale, {SalesWith Function(Fixture f, Future<http.Response?> Function(http.Request) also)? rel, Future<http.Response?> Function(http.Request)? more}) async {
      _phone(t, 2400);
      final asks = <http.Request>[];
      final chat = <String>[];
      final f = Fixture('chats');
      final serve = _sales(asks);
      Future<http.Response?> also(http.Request r) async {
        final own = await more?.call(r);
        if (own == null) return serve(r);
        asks.add(r);
        return own;
      }

      final with_ = rel?.call(f, also) ?? SalesWith.customer(f.auth(also: also), 'c1');
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SaleDetailPage(rel: with_, sale: sale, onSeeInChat: chat.add)));
      await _settle(t);
      return (asks, chat);
    }

    testWidgets('paid, with a credit note: its steps, each document, Download all', (t) async {
      final (asks, chat) = await open(t, 's2');
      expect(find.text('Order P-F8N6E3'), findsWidgets);
      expect(find.text('Sale to Vedhub · 10 Dec'), findsOneWidget);
      expect(find.text('Paid in full'), findsOneWidget);
      expect(find.textContaining('Placed · Accepted 21:10 · '), findsOneWidget, reason: 'Lagos time');
      expect(find.textContaining('Delivered 21:28'), findsOneWidget);
      // Titled from the seller's view; each step keeps its document's number.
      for (final w in ['Vedhub ordered', 'You invoiced Vedhub', 'Vedhub paid ₦1,400', 'You credited Vedhub ₦1,400', 'Bank transfer, Wema Bank', 'RCT-2026-0042', 'CRN-2026-0003']) {
        expect(find.text(w), findsOneWidget, reason: w);
      }
      expect(find.text('Credit note'), findsOneWidget, reason: 'the credit note\'s facts name it');
      expect(find.text('Remind them'), findsNothing);
      await looks(t, 'sale-page');
      await t.tap(find.bySemanticsLabel('Download all'));
      await _settle(t);
      expect(asks.last.url.path, '/v1/customer-chats/c1/sales/s2/pdf');
      await t.pump(const Duration(seconds: 7));
      await t.tap(find.bySemanticsLabel('See in chat'));
      expect(chat, ['m-receipt'], reason: 'the newest step that came in a message');
    });

    testWidgets('the seller\'s documents open their own pages', (t) async {
      final (asks, _) = await open(t, 's2');
      await t.tap(find.bySemanticsLabel('View receipt RCT-2026-0042'));
      await _settle(t);
      expect(asks.last.url.path, '/v1/receipts/r42');
      await t.pump(const Duration(seconds: 7));
      await t.tap(find.bySemanticsLabel('View invoice INV-0008'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asks.any((r) => r.url.path.contains('/invoices/i8') || r.url.path.contains('/v1/invoices/i8')), isTrue);
    });

    testWidgets('the person\'s invoice opens as its PDF; their receipt from their chat', (t) async {
      final (asks, _) = await open(
        t,
        's3',
        rel: (f, also) => SalesWith.person(f.auth(also: also), 'k1', business: 'b1'),
        more: (r) async => r.url.path.endsWith('/sales/s3') ? _ok(salePartPaid(side: 'person', party: 'Kola Supplies')) : null,
      );
      await t.tap(find.bySemanticsLabel('View invoice INV-0007'));
      await _settle(t);
      expect(asks.last.url.path, '/v1/link-chats/k1/sales/s3/invoices/i7/pdf');
      await t.pump(const Duration(seconds: 7));
      await t.tap(find.bySemanticsLabel('View receipt RCT-2026-0031'));
      await _settle(t);
      expect(asks.last.url.path, '/v1/me/chats/k1/receipts/r31');
    });

    testWidgets('part paid, the person: Pay by transfer, for what is left; no seller\'s actions', (t) async {
      final (asks, _) = await open(
        t,
        's3',
        rel: (f, also) => SalesWith.person(f.auth(also: also), 'k1', business: 'b1'),
        more: (r) async => r.url.path.endsWith('/sales/s3') ? _ok(salePartPaid(side: 'person', party: 'Kola Supplies')) : null,
      );
      expect(find.text('Your order with Kola Supplies · 3 Dec'), findsOneWidget);
      expect(find.text('Remind them'), findsNothing);
      expect(find.text('Invoice this order'), findsNothing);
      await t.tap(find.bySemanticsLabel('Pay ₦31,250'));
      await t.pumpAndSettle();
      expect(find.text('Pay by transfer'), findsOneWidget);
      expect(find.text('Pay from my wallet'), findsOneWidget);
      await t.tap(find.text('Pay by transfer'));
      await t.pump();
      await _settle(t);
      expect(asks.where((r) => r.url.path == '/v1/me/chats/k1/invoices/i7/transfer'), isNotEmpty);
    });

    testWidgets('part paid, the buyer business: Pay goes as on the bill\'s card; Download all in ⋯', (t) async {
      final (asks, _) = await open(t, 's3', rel: (f, also) => SalesWith.link(f.auth(also: also), 'k1'));
      expect(find.text('Purchase from Kola Supplies · 3 Dec'), findsOneWidget);
      // Titled from the buyer's view; the facts say whose papers they are.
      for (final w in ['Kola Supplies billed you', 'You paid ₦20,000', 'You paid ₦11,250', 'Their invoice', 'You still owe']) {
        expect(find.text(w), findsWidgets, reason: w);
      }
      expect(find.text('Their receipt'), findsNWidgets(2));
      await looks(t, 'purchase-page');
      expect(find.text('No order'), findsOneWidget);
      expect(find.text('Part paid'), findsOneWidget);
      expect(find.bySemanticsLabel('Download all'), findsNothing);
      await t.tap(find.bySemanticsLabel('More'));
      await t.pumpAndSettle();
      expect(find.text('Download all'), findsOneWidget);
      await t.tapAt(const Offset(10, 800));
      await t.pumpAndSettle();
      await t.tap(find.bySemanticsLabel('Pay ₦31,250'));
      await _settle(t);
      expect(asks.where((r) => r.url.path == '/v1/bills/b7/transfer'), isNotEmpty);
      await t.pump(const Duration(seconds: 7));
    });

    testWidgets('owed, the seller: Remind them asks first, then sends the invoice again with its key', (t) async {
      final (asks, _) = await open(t, 's1');
      expect(find.text('Pay ₦24,000'), findsNothing);
      await t.tap(find.bySemanticsLabel('Remind them'));
      await t.pumpAndSettle();
      expect(find.text('Send INV-0011 to Vedhub again?'), findsOneWidget);
      await t.tap(find.text('Not now'));
      await t.pumpAndSettle();
      expect(asks.where((r) => r.method == 'POST'), isEmpty, reason: 'nothing sent without the yes');
      await t.tap(find.bySemanticsLabel('Remind them'));
      await t.pumpAndSettle();
      await t.tap(find.text('Send again'));
      await t.pumpAndSettle();
      await _settle(t);
      final sent = asks.where((r) => r.method == 'POST').toList();
      expect(sent.map((r) => r.url.path), ['/v1/invoices/i11/send']);
      expect(sent.single.headers['Idempotency-Key'], startsWith('send-'));
      expect(find.text('Sent again to Vedhub'), findsOneWidget);
      await t.pump(const Duration(seconds: 4));
    });

    testWidgets('a remind with no answer, tried again: the same key, so it is sent once', (t) async {
      var n = 0;
      final (asks, _) = await open(
        t,
        's1',
        more: (r) async => r.method == 'POST' && r.url.path == '/v1/invoices/i11/send' ? (n++ == 0 ? _ok({'error': 'Something went wrong'}, 502) : _ok({'ok': true})) : null,
      );
      for (var i = 0; i < 2; i++) {
        await t.tap(find.bySemanticsLabel('Remind them'));
        await t.pumpAndSettle();
        await t.tap(find.text('Send again'));
        await t.pumpAndSettle();
        await _settle(t);
        await t.pump(const Duration(seconds: 7));
      }
      final sent = asks.where((r) => r.method == 'POST').toList();
      expect(sent, hasLength(2));
      expect(sent[0].headers['Idempotency-Key'], sent[1].headers['Idempotency-Key']);
    });

    testWidgets('an invoice made and not sent: Not sent yet; Send invoice, asked first, with its key; read again', (t) async {
      final (asks, _) = await open(t, 's9');
      expect(find.text('Not sent yet'), findsOneWidget);
      expect(find.text('Not invoiced'), findsOneWidget, reason: 'a draft does not invoice the order');
      expect(find.text('Invoice this order'), findsNothing);
      await t.tap(find.bySemanticsLabel('Send invoice'));
      await t.pumpAndSettle();
      expect(find.text('Send INV-0012 to Vedhub?'), findsOneWidget);
      final reads = asks.where((r) => r.url.path.endsWith('/sales/s9')).length;
      await t.tap(find.text('Send invoice').last);
      await t.pumpAndSettle();
      await _settle(t);
      final sent = asks.where((r) => r.method == 'POST').toList();
      expect(sent.map((r) => r.url.path), ['/v1/invoices/i12/send']);
      expect(sent.single.headers['Idempotency-Key'], startsWith('send-'));
      expect(find.text('INV-0012 sent to Vedhub'), findsOneWidget);
      expect(asks.where((r) => r.url.path.endsWith('/sales/s9')).length, greaterThan(reads), reason: 'the page read again');
      await t.pump(const Duration(seconds: 4));
    });

    testWidgets('Invoice this order, the send failed: its words; the page read again offers Send', (t) async {
      var made = false;
      final (asks, _) = await open(
        t,
        's8',
        more: (r) async {
          if (r.method == 'POST' && r.url.path.endsWith('/invoice')) {
            made = true;
            return _ok({
              'invoice': {
                'id': 'i12',
                'number': 'INV-0012',
                'status': 'draft',
                'total_kobo': 4800000,
                'paid_kobo': 0,
                'due_kobo': 4800000,
                'allow_part_payments': false,
                'connection': 'paystack/main',
                'created_at': '2026-12-13T09:00:00Z',
                'created_by': 'u1',
                'currency': 'NGN',
                'customer': {'name': 'Vedhub'},
                'fee_paid_by': 'business',
                'lines': <Object>[],
              },
              'order_reference': 'P-M4X7T2',
              'sent': false,
              'problem': 'Vedhub has no phone number we can reach',
            }, 201);
          }
          if (made && r.url.path.endsWith('/sales/s8')) return _ok(saleNotSent());
          return null;
        },
      );
      await t.tap(find.bySemanticsLabel('Invoice this order'));
      await t.pumpAndSettle();
      await t.tap(find.text('Send the invoice'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asks.where((r) => r.method == 'POST'), hasLength(1));
      expect(find.text('Invoice INV-0012 made but not sent: Vedhub has no phone number we can reach. Send it from the sale.'), findsOneWidget);
      expect(find.bySemanticsLabel('Send invoice'), findsOneWidget);
      expect(find.text('Not sent yet'), findsOneWidget);
      await t.pump(const Duration(seconds: 7));
    });

    testWidgets('a refresh that fails: the page kept, the failure said', (t) async {
      var down = false;
      await open(t, 's2', more: (r) async => down && r.url.path.endsWith('/sales/s2') ? _ok({'error': 'The sales could not be read'}, 500) : null);
      expect(find.text('Paid in full'), findsOneWidget);
      down = true;
      // Pulled down: read again.
      await t.fling(find.text('What happened'), const Offset(0, 400), 1000);
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('Paid in full'), findsOneWidget, reason: 'the page as it was');
      expect(find.text('The sales could not be read'), findsOneWidget, reason: 'said in a toast');
      await t.pump(const Duration(seconds: 7));
    });

    testWidgets('an order with no invoice: Invoice this order, asked first; refused in the server\'s words', (t) async {
      final (asks, _) = await open(
        t,
        's8',
        more: (r) async => r.method == 'POST' && r.url.path.endsWith('/invoice') ? _ok({'error': 'P-M4X7T2\'s customer has no phone number or email to send an invoice to'}, 409) : null,
      );
      expect(find.text('Not invoiced'), findsOneWidget);
      await t.tap(find.bySemanticsLabel('Invoice this order'));
      await t.pumpAndSettle();
      expect(find.text('Invoice order P-M4X7T2?'), findsOneWidget);
      await t.tap(find.text('Send the invoice'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(asks.where((r) => r.method == 'POST' && r.url.path == '/v1/storefront/orders/P-M4X7T2/invoice'), hasLength(1));
      expect(find.text('P-M4X7T2\'s customer has no phone number or email to send an invoice to'), findsOneWidget);
      await t.pump(const Duration(seconds: 7));
    });

    testWidgets('cancelled: struck, no actions, Download all', (t) async {
      await open(t, 's6');
      expect(find.text('Cancelled'), findsWidgets);
      expect(find.text('The order was cancelled'), findsOneWidget);
      expect(find.bySemanticsLabel('Download all'), findsOneWidget);
      expect(find.text('Remind them'), findsNothing);
    });

    testWidgets('no step came in a message: See in chat is off', (t) async {
      final (_, chat) = await open(t, 's8');
      expect(find.bySemanticsLabel('See in chat: not in the chat'), findsOneWidget);
      await t.tap(find.bySemanticsLabel('See in chat: not in the chat'));
      expect(chat, isEmpty);
    });
  });

  group('See in chat', () {
    testWidgets('the customer\'s chat opens around the message, flashed', (t) async {
      _phone(t);
      final f = Fixture('customer-chidi');
      final page = f.json('/v1/customer-chats/$_chidi/messages');
      final first = (page['messages'] as List).first as Map<String, dynamic>;
      final asks = <http.Request>[];
      final serve = _sales(asks);
      final data = CustomerData(
        ChatsData(
          f.auth(also: (r) async {
            if (r.url.queryParameters.containsKey('around')) {
              asks.add(r);
              return _ok({
                'messages': [
                  {...first, 'id': 'm-receipt', 'body': 'Your receipt'},
                ],
                'more': true,
                'newer': true,
              });
            }
            return serve(r);
          }),
          now: () => f.at,
        ),
        _chidi,
        follow: false,
      );
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: data)));
      await _settle(t);
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      await t.tap(find.text('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      await t.tap(find.text('1 × Phone case, black · delivery'));
      await t.pumpAndSettle();
      await _settle(t);
      await t.tap(find.bySemanticsLabel('See in chat'));
      await t.pump(const Duration(milliseconds: 600));
      await _settle(t);
      await t.pump(const Duration(milliseconds: 600));
      expect(asks.where((r) => r.url.queryParameters['around'] == 'm-receipt'), hasLength(1));
      expect(find.text('Sales to Vedhub'), findsNothing, reason: 'back in the chat');
      expect(data.detached, isTrue);
      expect(t.widget<ThreadFlash>(find.byType(ThreadFlash)).id, 'm-receipt');
      await t.pump(const Duration(seconds: 2));
    });

    testWidgets('the person\'s chat opens around the message', (t) async {
      _phone(t, 1400);
      final api = conversation();
      api.routes['GET /v1/me/chats/c1/sales'] = (_) => salesList(side: 'person', title: 'Your orders with Mama’s Kitchen', party: 'Mama’s Kitchen', chat: {'kind': 'person', 'id': 'c1'});
      api.routes['GET /v1/me/chats/c1/sales/s2'] = (_) => {...salePaidWithCredit(), 'side': 'person', 'chat': {'kind': 'person', 'id': 'c1'}};
      final d = await openChat(t, api);
      final first = d.messages!.first.m.toJson();
      api.routes['GET /v1/me/chats/c1/messages'] = (r) => r.url.queryParameters.containsKey('around')
          ? {
              'messages': [
                {...first, 'id': 'm-receipt'},
              ],
              'more': false,
              'newer': false,
            }
          : {'messages': [first], 'more': false};
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      await t.tap(find.text('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      await t.tap(find.text('1 × Phone case, black · delivery'));
      await t.pumpAndSettle();
      await _settle(t);
      await t.tap(find.bySemanticsLabel('See in chat'));
      await t.pump(const Duration(milliseconds: 600));
      await _settle(t);
      expect(api.calls.where((r) => r.url.queryParameters['around'] == 'm-receipt'), hasLength(1));
      expect(d.error, isNull);
      expect(d.openedAt, 'm-receipt');
      expect(t.widget<ThreadFlash>(find.byType(ThreadFlash)).id, 'm-receipt');
      await t.pump(const Duration(seconds: 2));
    });
  });

  group('what can be pressed', () {
    Future<http.Response?> Function(http.Request) serve() => _sales(<http.Request>[]);

    testWidgets('the list and a sale: labelled, and big enough to press', (t) async {
      _phone(t);
      final f = Fixture('chats');
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesListPage(rel: SalesWith.customer(f.auth(also: serve()), 'c1'))));
      await _settle(t);
      await expectPressable(t);
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SaleDetailPage(rel: SalesWith.link(f.auth(also: serve()), 'k1'), sale: 's3', onSeeInChat: (_) {})));
      await _settle(t);
      await expectPressable(t);
    });

    testWidgets('a sale with large text: nothing cut off, still pressable', (t) async {
      final f = Fixture('chats');
      await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: SaleDetailPage(rel: SalesWith.customer(f.auth(also: serve()), 'c1'), sale: 's2', onSeeInChat: (_) {})), drive: _settle);
    });

    testWidgets('the list with large text', (t) async {
      final f = Fixture('chats');
      await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: SalesListPage(rel: SalesWith.customer(f.auth(also: serve()), 'c1'))), drive: _settle);
    });
  });
}
