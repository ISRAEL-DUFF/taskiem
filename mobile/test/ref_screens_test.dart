// The cards of what is tagged, "/" tagging, businesses not linked from
// "@", and Taskiem's tags, as a person uses them (G6, G8, G14 of
// docs/spec/mobile-app-m3-fixes.md).

import 'dart:convert';
import 'dart:math' as math;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart' show Offline;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/ref_card.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/invoices_page.dart' show InvoicePage;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

const _tunde = '3af349e2-b776-4306-bdb8-10df59687c55';

http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

const _invoiceCard = {
  'kind': 'invoice',
  'id': 'inv-1',
  'name': 'INV-0001',
  'party': "Mama Tunde's Market",
  'when': '2026-11-03T10:00:00Z',
  'total_kobo': 4500000,
  'paid_kobo': 1500000,
  'due_kobo': 3000000,
  'due_on': '2026-11-20',
  'status': 'overdue',
  'lines': [
    {'name': 'Rice, 50kg bag', 'quantity': 2, 'total_kobo': 4500000},
  ],
  'action': 'remind',
};

const _chidiRef = {'kind': 'customer', 'id': 'c1', 'name': 'Bisi Okafor', 'party': '•••0555', 'when': '2026-11-03T10:00:00Z'};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  void phone(WidgetTester t) {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  /// Tunde's conversation, its messages [messages] (or the recorded ones);
  /// every request kept.
  Future<(List<(String, String, Object?, String?)>, ConversationData)> tunde(WidgetTester t, {List<Map<String, dynamic>>? messages}) async {
    phone(t);
    final f = Fixture('chat-tunde');
    final asked = <(String, String, Object?, String?)>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        asked.add((req.method, '$p${req.url.query.isEmpty ? '' : '?${req.url.query}'}', req.body.isEmpty ? null : jsonDecode(req.body), req.headers['Idempotency-Key']));
        if (req.method == 'GET' && p == '/v1/link-chats/$_tunde/messages' && messages != null && !req.url.queryParameters.containsKey('after')) return _json({'messages': messages});
        if (req.method == 'GET' && p == '/v1/link-chats/$_tunde/card') return _json(_invoiceCard);
        if (req.method == 'GET' && p == '/v1/link-chats/$_tunde/refs') {
          return _json({
            'refs': [
              {'kind': 'invoice', 'id': 'inv-1', 'name': 'INV-0001', 'party': "Mama Tunde's Market", 'when': '2026-11-03T10:00:00Z', 'total_kobo': 4500000, 'status': 'overdue'},
              {'kind': 'order', 'id': 'o-1', 'name': 'P-7QX', 'party': "Mama Tunde's Market", 'when': '2026-11-02T10:00:00Z', 'total_kobo': 900000, 'status': 'delivered'},
            ],
          });
        }
        if (req.method == 'GET' && p == '/v1/explore' && req.url.queryParameters['q'] != null) {
          return _json({
            'results': [
              {'business': 'kola-1', 'name': "Kola's Bakery", 'logo': false, 'photos': 0, 'captions': <String>[], 'state': 'none', 'v': '1', 'area': 'Yaba'},
            ],
            'near': <Object>[],
            'near_more': false,
            'fresh': <Object>[],
            'more': false,
            'delivery': <Object>[],
            'delivery_more': false,
          });
        }
        if (req.method == 'POST' && p == '/v1/link-chats/$_tunde/messages') {
          final body = jsonDecode(req.body) as Map<String, dynamic>;
          return _json({
            'message': {'id': 'sent-1', 'link': _tunde, 'mine': true, 'kind': 'text', 'body': body['text'], 'created_at': '2026-11-11T13:00:00Z'},
          }, 201);
        }
        if (req.method == 'POST') return _json(<String, Object>{});
        return null;
      }),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _tunde);
    final d = ConversationData(chats, conv, follow: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: d)));
    await settle(t);
    return (asked, d);
  }

  testWidgets('a message naming several documents stays short: a row each, opened one at a time', (t) async {
    await tunde(
      t,
      messages: [
        {
          'id': 'm1',
          'link': _tunde,
          'mine': true,
          'kind': 'text',
          'body': 'Can we settle #INV-0001, #INV-0002 and #INV-0003?',
          'created_at': '2026-11-11T12:00:00Z',
          'mentions': [
            {'kind': 'invoice', 'name': 'INV-0001', 'ref': 'inv-1', 'status': 'sent'},
            {'kind': 'invoice', 'name': 'INV-0002', 'ref': 'inv-2', 'status': 'sent'},
            {'kind': 'invoice', 'name': 'INV-0003', 'ref': 'inv-3', 'status': 'sent'},
          ],
        },
      ],
    );
    final cards = find.byType(RefCard);
    expect(cards, findsNWidgets(3));
    expect(find.text('2 × Rice, 50kg bag'), findsNothing, reason: 'all folded');
    for (final c in cards.evaluate()) {
      expect(c.size!.height, lessThan(80), reason: 'each a short row');
    }
    await t.tap(find.descendant(of: cards.first, matching: find.byType(GestureDetector)).first);
    await t.pumpAndSettle();
    expect(find.text('2 × Rice, 50kg bag'), findsOneWidget, reason: 'only the one pressed opens');
    // Your own message in the light: its buttons' words stand out on your
    // light green bubble (on the pine one, 16–20 November, they once did not).
    double lum(Color c) {
      double ch(double v) => v <= 0.03928 ? v / 12.92 : math.pow((v + 0.055) / 1.055, 2.4).toDouble();
      return 0.2126 * ch(c.r) + 0.7152 * ch(c.g) + 0.0722 * ch(c.b);
    }

    final bubble = tkAppLight.chatOut;
    for (final b in ['Open', 'Give this to…']) {
      final ink = t.widget<Text>(find.descendant(of: cards.first, matching: find.text(b))).style!.color!;
      final (x, y) = (lum(ink), lum(bubble));
      expect((math.max(x, y) + 0.05) / (math.min(x, y) + 0.05), greaterThan(4.5), reason: b);
    }
    await t.tap(find.descendant(of: cards.first, matching: find.byType(GestureDetector)).first);
    await t.pumpAndSettle();
    expect(find.text('2 × Rice, 50kg bag'), findsNothing);
  });

  testWidgets('G6: an invoice named in a message is its card, read now; its reminder sent once', (t) async {
    final (asked, _) = await tunde(
      t,
      messages: [
        {
          'id': 'm1',
          'link': _tunde,
          'mine': false,
          'kind': 'text',
          'body': 'Paying #INV-0001 this week',
          'created_at': '2026-11-11T12:00:00Z',
          'read_at': '2026-11-11T12:01:00Z',
          'mentions': [
            {'kind': 'invoice', 'name': 'INV-0001', 'ref': 'inv-1', 'status': 'sent'},
          ],
        },
      ],
    );
    expect(asked.map((a) => a.$2), contains('/v1/link-chats/$_tunde/card?kind=invoice&name=INV-0001'));
    expect(find.byType(RefCard), findsOneWidget);
    // A short row first: what it is, where it stands, how much; no lines.
    expect(find.descendant(of: find.byType(RefCard), matching: find.text('INV-0001')), findsOneWidget);
    expect(find.text('Overdue'), findsOneWidget);
    expect(find.text('₦30,000'), findsOneWidget);
    expect(find.text('2 × Rice, 50kg bag'), findsNothing, reason: 'folded until pressed');
    expect(find.bySemanticsLabel('Send a reminder Invoice INV-0001'), findsNothing);
    final row = find.descendant(of: find.byType(RefCard), matching: find.text('INV-0001'));
    await t.ensureVisible(row);
    await t.tap(row);
    await t.pumpAndSettle();
    expect(find.text('Invoice'), findsOneWidget);
    expect(find.text('Overdue'), findsOneWidget);
    expect(find.text('₦30,000'), findsOneWidget, reason: 'what is still to pay');
    expect(find.text('₦15,000 paid'), findsOneWidget);
    expect(find.text('2 × Rice, 50kg bag'), findsOneWidget);
    expect(find.bySemanticsLabel('Give this to… Invoice INV-0001'), findsOneWidget);
    // Pressed again, a row once more; and open again for what follows.
    await t.tap(find.descendant(of: find.byType(RefCard), matching: find.text('INV-0001')));
    await t.pumpAndSettle();
    expect(find.text('2 × Rice, 50kg bag'), findsNothing);
    await t.tap(find.descendant(of: find.byType(RefCard), matching: find.text('INV-0001')));
    await t.pumpAndSettle();
    final remind = find.bySemanticsLabel('Send a reminder Invoice INV-0001');
    await t.ensureVisible(remind);
    await t.pumpAndSettle();
    // Asked first: it goes only at Send reminder.
    await t.tap(remind);
    await settle(t);
    await t.pump(const Duration(seconds: 1));
    expect(find.text('Send a reminder for INV-0001?'), findsOneWidget);
    expect(asked.where((a) => a.$1 == 'POST' && a.$2 == '/v1/invoices/inv-1/send'), isEmpty);
    await t.tap(find.text('Send reminder'));
    await settle(t);
    final sent = asked.where((a) => a.$1 == 'POST' && a.$2 == '/v1/invoices/inv-1/send').toList();
    expect(sent, hasLength(1));
    expect(sent.single.$4, isNotEmpty, reason: 'one press, one reminder');
    expect(find.text('Reminder sent for INV-0001'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
    // M8: Open leads to the invoice's own screen.
    final open = find.bySemanticsLabel('Open Invoice INV-0001');
    await t.ensureVisible(open);
    await t.pumpAndSettle();
    await t.tap(open);
    await t.pumpAndSettle();
    expect(find.byType(InvoicePage), findsOneWidget);
    expect(find.text('This is coming to the app soon.'), findsNothing);
  });

  testWidgets('G6: a card that cannot be read leaves the words as they are', (t) async {
    phone(t);
    final f = Fixture('chat-tunde');
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.url.path == '/v1/link-chats/$_tunde/card') return _json({'error': 'not found'}, 404);
        if (req.url.path == '/v1/link-chats/$_tunde/messages' && !req.url.queryParameters.containsKey('after')) {
          return _json({
            'messages': [
              {'id': 'm1', 'link': _tunde, 'mine': false, 'kind': 'text', 'body': 'About #P-OLD', 'created_at': '2026-11-11T12:00:00Z', 'read_at': '2026-11-11T12:01:00Z', 'mentions': [
                {'kind': 'order', 'name': 'P-OLD'},
              ]},
            ],
          });
        }
        if (req.method == 'POST') return _json(<String, Object>{});
        return null;
      }),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _tunde);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
    await settle(t);
    expect(find.textContaining('About', findRichText: true), findsOneWidget);
    expect(find.text('ORDER'), findsNothing);
  });

  testWidgets('G6: "/invoice" tags an invoice between us, sent by its id', (t) async {
    final (asked, _) = await tunde(t);
    await t.enterText(find.byType(EditableText), 'Paid /invoice INV');
    await t.pump();
    await t.pumpAndSettle();
    expect(find.text('Invoices and bills'), findsOneWidget);
    await t.tap(find.bySemanticsLabel(RegExp(r'^INV-0001, ')));
    await t.pumpAndSettle();
    // The message box (the picker's search box was another, now gone).
    expect(t.widget<EditableText>(find.byType(EditableText)).controller.text, 'Paid #INV-0001 ');
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    final body = asked.lastWhere((a) => a.$1 == 'POST' && a.$2 == '/v1/link-chats/$_tunde/messages').$3 as Map<String, dynamic>;
    expect(body['mentions'], [
      {'kind': 'invoice', 'ref': 'inv-1'},
    ]);
  });

  testWidgets('G14: "@" finds a business not linked; picked, its card with Connect', (t) async {
    final (asked, _) = await tunde(t);
    await t.enterText(find.byType(EditableText), 'Ask @ko');
    await t.pump();
    await t.pump(const Duration(milliseconds: 300));
    await settle(t);
    expect(asked.map((a) => a.$2), contains('/v1/explore?q=ko'));
    final kola = find.bySemanticsLabel("Kola's Bakery, Not linked · Yaba: see their card");
    expect(kola, findsOneWidget);
    await t.tap(kola);
    await t.pumpAndSettle();
    expect(t.widget<EditableText>(find.byType(EditableText)).controller.text, 'Ask @ko', reason: 'the words stay as typed');
    expect(find.text('Not linked with you'), findsOneWidget);
    await t.tap(find.bySemanticsLabel("Connect with Kola's Bakery"));
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('Waiting for their answer'), findsOneWidget, reason: 'the slip says so in place');
    expect(asked.where((a) => a.$1 == 'POST' && a.$2 == '/v1/links').single.$3, {'business': 'kola-1', 'role': 'both'});
    expect(find.text("Asked Kola's Bakery to link"), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
  });

  testWidgets('G8: Taskiem\'s "@" and "#" offer its own; its answers mark what it names and card it', (t) async {
    phone(t);
    final f = Fixture('chat-taskiem');
    final asked = <String>[];
    final opened = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        asked.add('${req.method} $p${req.url.query.isEmpty ? '' : '?${req.url.query}'}');
        if (req.method == 'GET' && p == '/v1/chat-refs') {
          return _json({
            'refs': [
              {'kind': 'invoice', 'id': 'inv-1', 'name': 'INV-0001', 'party': "Ada's Kitchen", 'when': '2026-11-03T10:00:00Z', 'total_kobo': 4500000, 'status': 'overdue'},
              _chidiRef,
            ],
          });
        }
        if (req.method == 'GET' && p == '/v1/chat-card') return _json(_invoiceCard);
        if (req.method == 'POST' && p == '/v1/taskiem-chat') {
          return _json({
            'messages': [
              {'id': 'q1', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': 'who owes?', 'created_at': '2026-11-11T13:30:00Z'},
              {'id': 'a1', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': '#Bisi Okafor owes on #INV-0001.', 'created_at': '2026-11-11T13:30:01Z'},
            ],
          });
        }
        if (req.method == 'POST') return _json(<String, Object>{});
        return null;
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false), onOpenCustomer: opened.add)));
    await settle(t);
    expect(asked, containsAll(['GET /v1/chat-refs', 'GET /v1/supplier-prices']));
    // "/customer" offers the customers it may see.
    await t.enterText(find.byType(EditableText), '/customer bi');
    await t.pump();
    await t.pumpAndSettle();
    expect(find.text('Customers'), findsWidgets, reason: 'the group\'s label (and a row of the same name)');
    await t.tap(find.bySemanticsLabel(RegExp(r'^Bisi Okafor, ')));
    await t.pumpAndSettle();
    expect(t.widget<EditableText>(find.byType(EditableText)).controller.text, '#Bisi Okafor ');
    await t.enterText(find.byType(EditableText), 'who owes?');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(asked, contains('GET /v1/chat-card?kind=invoice&id=inv-1'));
    // Under the message on one slip, a row each; no card in the bubble.
    expect(find.byType(RefCard), findsNothing);
    final named = find.descendant(of: find.byType(RefSlips), matching: find.bySemanticsLabel(RegExp('^(Invoice|Customer) ')));
    expect(named, findsNWidgets(2), reason: 'the invoice and the customer, once each');
    // One pressed opens in place with what can be done; pressed again, a row.
    final invoice = find.descendant(of: find.byType(RefSlips), matching: find.bySemanticsLabel(RegExp('^Invoice INV-'))).first;
    expect(find.bySemanticsLabel(RegExp('^Open Invoice INV-')), findsNothing);
    await t.tap(invoice);
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel(RegExp('^Open Invoice INV-')), findsOneWidget);
    await Scrollable.ensureVisible(t.element(invoice), alignment: 0.4);
    await t.pumpAndSettle();
    await t.tap(invoice);
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel(RegExp('^Open Invoice INV-')), findsNothing);
    await t.tapOnText(find.textRange.ofSubstring('#Bisi Okafor'));
    await t.pump();
    expect(opened, ['c1']);
  });

  testWidgets('a tagged thing not read offline shows once it can be', (t) async {
    phone(t);
    Object? wrong = Offline();
    var reads = 0;
    final auth = Fixture('chat-tunde').auth();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: RefSlips(
          auth: auth,
          now: DateTime.utc(2026, 11, 30),
          refs: const [(kind: 'invoice', id: 'inv-1', name: 'INV-0001')],
          load: (_) async {
            reads++;
            if (wrong != null) throw wrong;
            return ChatCard.fromJson(_invoiceCard);
          },
        ),
      ),
    );
    await settle(t);
    expect(find.text('INV-0001'), findsNothing);
    wrong = null;
    await t.pump(const Duration(seconds: 16));
    await settle(t);
    expect(find.text('INV-0001'), findsOneWidget);
    expect(reads, 2);
    await t.pump(const Duration(seconds: 16));
    expect(reads, 2, reason: 'read: not asked again');
  });
}
