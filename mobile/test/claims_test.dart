// Confirming a payment made outside Taskiem (the founder's drawing;
// docs/spec/invoices-and-money-log.md §6.10): the seller's "Paid, they say"
// card with Confirm and I didn't get it; the confirm sheet (From,
// Received, How, On, money already waiting offered so nothing counts
// twice); the "I didn't get it" sheet with words to change; the card
// Counted or Not received; a person's "I paid another way".

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' as door show answer, chat, conversation, openChat, phone, press, settle, drain, typeIn;
import 'support.dart';

const _link = '3af349e2-b776-4306-bdb8-10df59687c55';

Map<String, dynamic> _claimCard(String status, {int? counted}) => {
  'id': 'cl-1',
  'link': _link,
  'mine': false,
  'kind': 'card',
  'card': {
    'doc': 'invoice',
    'event': 'declared',
    'reference': 'INV-0001',
    'id': 'INV-0001',
    'amount_kobo': 800000,
    'claim': {'id': 'cl-1', 'status': status, 'amount_kobo': 800000, 'how': 'transfer', 'counted_kobo': ?counted},
  },
  'created_at': '2026-11-11T12:25:00Z',
  'read_at': '2026-11-11T12:26:00Z',
};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  /// The seller's chat with Mama Tunde's Market, its newest card the claim
  /// in [status]; what is sent kept.
  Future<List<String>> open(WidgetTester t, String status, {bool waiting = true, bool counted = false, bool waits = false, bool second = false, TkMode mode = TkMode.light}) async {
    t.view.physicalSize = const Size(360, 780);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-tunde');
    final sent = <String>[];
    http.Response answer(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/link-chats/$_link/messages' && !req.url.queryParameters.containsKey('after')) {
          final page = f.json(p);
          (page['messages'] as List).add(_claimCard(status));
          return answer(page);
        }
        if (req.method == 'GET' && p == '/v1/invoices/INV-0001/claims/cl-1') {
          return answer({
            'id': 'cl-1', 'invoice_id': 'I1', 'invoice_number': 'INV-0001', 'source': 'link', 'from': 'Mama Tunde\'s Market', 'amount_kobo': 800000,
            'how': 'transfer', 'status': status, 'created_at': '2026-11-11T12:25:00Z', 'left_kobo': 2500000,
            if (waiting) 'waiting': {'entry_id': 'e-9', 'amount_kobo': 800000, 'channel': 'gtbank/current', 'received_at': '2026-11-11T13:40:00Z', 'name_matches': true},
            if (counted)
              'counted': {'entry_id': 'e-1', 'amount_kobo': 800000, 'channel': 'cash', 'received_at': '2026-11-10T09:00:00Z', 'by_name': 'Sam', 'on_kobo': 800000, 'on_number': 'INV-0003', 'here': false},
            if (waits) 'waits_approval': true,
          });
        }
        if (req.method == 'GET') return null;
        if (p.endsWith('/read')) return answer({'read': 0});
        sent.add('${req.method} $p ${req.body}');
        if (second) return http.Response(jsonEncode({'code': 'needs_approval', 'request': <String, Object>{'id': 'r-1'}}), 202, headers: {'content-type': 'application/json'});
        return answer(<String, Object>{'claim': <String, Object>{}, 'told': true});
      }),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
    await t.pumpWidget(TaskiemApp(mode: mode, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
    await settle(t);
    return sent;
  }

  testWidgets('the seller’s card: Paid, they say, with Confirm and I didn’t get it; the confirm sheet counts the money waiting', (t) async {
    final sent = await open(t, 'open');
    final confirm = find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001');
    await seeInThread(t, confirm);
    expect(find.text('Paid, they say'), findsOneWidget);
    expect(find.text('Mama Tunde\'s Market says it paid by transfer'), findsOneWidget);
    expect(find.bySemanticsLabel('I didn’t get ₦8,000 for INV-0001'), findsOneWidget);
    await looks(t, 'claim-card');
    await t.tap(confirm);
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('Confirm payment'), findsOneWidget);
    expect(find.text('₦8,000 came into GTBank today, 13:40'), findsOneWidget);
    expect(find.textContaining('₦8,000 came into GTBank'), findsOneWidget);
    expect(find.text('Use this payment'), findsOneWidget);
    expect(find.text('₦17,000 left after this · a receipt goes to Mama Tunde\'s Market'), findsOneWidget);
    expect(find.text('Count ₦8,000 on INV-0001'), findsOneWidget);
    await looks(t, 'claim-confirm');
    await t.tap(find.text('Count ₦8,000 on INV-0001'));
    await settle(t);
    final post = sent.singleWhere((s) => s.contains('/confirm'));
    expect(post, startsWith('POST /v1/invoices/INV-0001/claims/cl-1/confirm '));
    final body = jsonDecode(post.split(' ').skip(2).join(' ')) as Map<String, dynamic>;
    expect(body['amount_kobo'], 800000);
    expect(body['how'], 'transfer');
    expect(body['entry_id'], 'e-9', reason: 'the money waiting, not a second entry');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the confirm sheet: what came in changed, recorded apart', (t) async {
    final sent = await open(t, 'open');
    final confirm = find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001');
    await seeInThread(t, confirm);
    await t.tap(confirm);
    await settle(t);
    await t.pumpAndSettle();
    await t.tap(find.text('Record it apart'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Change what was received'));
    await t.pump();
    final box = find.descendant(of: find.bySemanticsLabel(RegExp('^Received')), matching: find.byType(EditableText));
    await t.enterText(box, '9,000');
    await t.pump();
    expect(find.text('Count ₦9,000 on INV-0001'), findsOneWidget);
    await t.tap(find.text('Count ₦9,000 on INV-0001'));
    await settle(t);
    final body = jsonDecode(sent.singleWhere((s) => s.contains('/confirm')).split(' ').skip(2).join(' ')) as Map<String, dynamic>;
    expect(body['amount_kobo'], 900000);
    expect(body.containsKey('entry_id'), isFalse);
    expect(body['apart'], isTrue, reason: 'said to be another payment, so it is not asked again');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the confirm sheet: more counted than the money waiting is recorded apart, and it says so', (t) async {
    final sent = await open(t, 'open');
    final confirm = find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001');
    await seeInThread(t, confirm);
    await t.tap(confirm);
    await settle(t);
    await t.pumpAndSettle();
    expect(find.bySemanticsLabel('Use this payment, chosen'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Change what was received'));
    await t.pump();
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Received')), matching: find.byType(EditableText)), '9,000');
    await t.pump();
    expect(find.bySemanticsLabel('Record it apart, chosen'), findsOneWidget);
    expect(find.textContaining('It is less than ₦9,000, so this is recorded apart.'), findsOneWidget);
    await t.tap(find.text('Count ₦9,000 on INV-0001'));
    await settle(t);
    final body = jsonDecode(sent.singleWhere((s) => s.contains('/confirm')).split(' ').skip(2).join(' ')) as Map<String, dynamic>;
    expect(body.containsKey('entry_id'), isFalse);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the confirm sheet: a payment counted already asks which it is; the same one counts nothing more', (t) async {
    final sent = await open(t, 'open', counted: true);
    final confirm = find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001');
    await seeInThread(t, confirm);
    await t.tap(confirm);
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('₦8,000 was counted on INV-0003 already'), findsOneWidget);
    expect(find.text('Say which payment it is first'), findsOneWidget);
    await looks(t, 'claim-counted-already');
    await t.tap(find.text('Count ₦8,000 on INV-0001'));
    await settle(t);
    expect(sent.where((s) => s.contains('/confirm')), isEmpty, reason: 'nothing is chosen for them');
    await t.tap(find.text('It’s the same payment'));
    await t.pump();
    expect(find.text('Nothing more is counted, and no new receipt goes out'), findsOneWidget);
    await t.tap(find.text('Close it: counted already'));
    await settle(t);
    final body = jsonDecode(sent.singleWhere((s) => s.contains('/confirm')).split(' ').skip(2).join(' ')) as Map<String, dynamic>;
    expect(body['same_entry_id'], 'e-1');
    expect(body.containsKey('entry_id') || body.containsKey('apart'), isFalse);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the confirm sheet: another payment is counted; a school’s second person approves it first', (t) async {
    final sent = await open(t, 'open', counted: true, waiting: false, second: true);
    final confirm = find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001');
    await seeInThread(t, confirm);
    await t.tap(confirm);
    await settle(t);
    await t.pumpAndSettle();
    await t.tap(find.text('It’s another payment'));
    await t.pump();
    await t.tap(find.text('Count ₦8,000 on INV-0001'));
    await settle(t);
    final body = jsonDecode(sent.singleWhere((s) => s.contains('/confirm')).split(' ').skip(2).join(' ')) as Map<String, dynamic>;
    expect(body['apart'], isTrue);
    expect(find.text('Sent for a second person to approve. Nothing is counted until they do'), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('the confirm sheet: confirmed already and waiting for a second person, it says so', (t) async {
    await open(t, 'open', waits: true);
    final confirm = find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001');
    await seeInThread(t, confirm);
    await t.tap(confirm);
    await settle(t);
    await t.pumpAndSettle();
    expect(find.textContaining('It is waiting for a second person to approve'), findsOneWidget);
    expect(find.textContaining('Count ₦8,000'), findsNothing);
  });

  testWidgets('I didn’t get it: the words to send, changeable; nothing counted', (t) async {
    final sent = await open(t, 'open');
    final no = find.bySemanticsLabel('I didn’t get ₦8,000 for INV-0001');
    await seeInThread(t, no);
    await t.tap(no);
    await settle(t);
    await t.pumpAndSettle();
    expect(find.text('You didn’t get ₦8,000?'), findsOneWidget);
    expect(find.text('Mama Tunde\'s Market is told in this chat. Nothing is counted.'), findsOneWidget);
    expect(find.text('We haven’t received ₦8,000 for INV-0001 yet. Please send the transfer receipt.'), findsOneWidget);
    await looks(t, 'claim-decline');
    await t.tap(find.text('Send'));
    await settle(t);
    final post = sent.single;
    expect(post, startsWith('POST /v1/invoices/INV-0001/claims/cl-1/decline '));
    expect(post, contains('We haven’t received ₦8,000 for INV-0001 yet.'));
    expect(sent.where((s) => s.contains('/confirm')), isEmpty);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('counted: the card says so, no buttons; not received keeps It came after all', (t) async {
    await open(t, 'confirmed');
    await seeInThread(t, find.text('Counted'));
    expect(find.text('Mama Tunde\'s Market said it paid by transfer'), findsOneWidget);
    expect(find.text('You confirmed it'), findsOneWidget);
    expect(find.bySemanticsLabel('Confirm ₦8,000 received for INV-0001'), findsNothing);
    await looks(t, 'claim-counted');
    await t.pumpWidget(const SizedBox());
    await open(t, 'not_received');
    final again = find.bySemanticsLabel('It came after all: confirm ₦8,000 for INV-0001');
    await seeInThread(t, again);
    expect(find.text('Not received'), findsOneWidget);
    expect(find.text('Mama Tunde\'s Market said it paid by transfer'), findsOneWidget);
    expect(find.text('You said you didn’t get it'), findsOneWidget);
    await looks(t, 'claim-not-received');
  });

  testWidgets('a person: I paid another way on their invoice’s card; their claim counted', (t) async {
    door.phone(t);
    final api = door.conversation(c: door.chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        {
          'id': 'k1', 'mine': false, 'kind': 'card', 'body': 'Invoice INV-0007', 'read_at': null, 'created_at': '2026-11-16T09:00:00Z',
          'card': {'type': 'invoice', 'invoice_id': 'inv1', 'reference': 'INV-0007', 'title': 'Invoice INV-0007', 'status': 'sent', 'total_kobo': 1250000, 'due_kobo': 1250000, 'can_declare': true},
        },
        {
          'id': 'k2', 'mine': true, 'kind': 'card', 'body': '', 'read_at': null, 'created_at': '2026-11-16T09:30:00Z',
          'card': {
            'type': 'claim', 'invoice_id': 'inv1', 'reference': 'INV-0007', 'title': 'Paid, they say', 'status': 'confirmed', 'total_kobo': 500000,
            'claim': {'id': 'k2', 'status': 'confirmed', 'amount_kobo': 500000, 'how': 'cash', 'counted_kobo': 500000, 'invoice_number': 'INV-0007'},
          },
        },
      ],
      'more': false,
    };
    api.routes['POST /v1/me/chats/c1/invoices/inv1/declare'] = (_) => door.answer({'id': 'k3', 'mine': true, 'kind': 'card', 'created_at': '2026-11-16T10:00:00Z'}, 201);
    await door.openChat(t, api);
    expect(find.text('You said you paid in cash'), findsOneWidget);
    expect(find.text('Mama’s Kitchen confirmed it'), findsOneWidget);
    expect(find.text('Counted'), findsOneWidget);
    await looks(t, 'claim-person');
    await door.press(t, find.bySemanticsLabel('I paid INV-0007 another way'));
    await t.pumpAndSettle();
    expect(find.text('I paid another way'), findsWidgets);
    expect(find.text('It counts once Mama’s Kitchen confirms it'), findsOneWidget);
    await door.press(t, find.text('Cash'));
    await door.typeIn(t, find.bySemanticsLabel(RegExp('^Note')), 'Paid at the shop');
    await looks(t, 'claim-another-way');
    await door.press(t, find.text('Tell Mama’s Kitchen'));
    final post = api.sent('POST', '/v1/me/chats/c1/invoices/inv1/declare').single;
    final body = api.body(post);
    expect(body['amount_kobo'], 1250000);
    expect(body['how'], 'cash');
    expect(body['note'], 'Paid at the shop');
    expect(body['client_id'], isNotEmpty);
    await door.settle(t);
    await door.drain(t);
  });
}
