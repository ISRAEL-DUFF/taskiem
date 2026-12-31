// Taskiem for everyone, stage 2 in the app, the person's side
// (docs/spec/taskiem-for-everyone.md §7, §8, §13, §15): You's chats with
// businesses and the archived ones; a conversation (messages, the hours
// line, typing, read marks, the first chat's notice, the offers question,
// offers with Stop offers, a pay card); its menu (Mute, Block, Report with
// consent); its tools (their shop with sizes, few left and delivery, an
// order placed once with its Idempotency-Key; Book; Pay); a chat link (the
// card, the chat started, a link that no longer works, the way in signed
// out passing chat_code). Orders on You, Discover and saved addresses are
// test/you_stage3_test.dart's.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/kit/api_image.dart' show NetImage;
import 'package:taskiem/kit/hours.dart' show tkHoursNow;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/applinks.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/config.dart' show taskiemUrl;
import 'package:taskiem/app/links.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/app/route.dart';
import 'package:taskiem/chat/attachments.dart' show PickedFile;
import 'package:taskiem/chat/book_sheet.dart' show forgetServices;
import 'package:taskiem/chat/door.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/shop.dart' show ShopBag;
import 'package:taskiem/kit/icon.dart' show TkIcon;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/chat_link.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'guidelines.dart';
import 'support.dart' show loadFonts, snap;

/// A stand-in server: answers by "METHOD /path", every request kept.
class Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  http.Client client() => MockClient((req) async {
    calls.add(req);
    final f = routes['${req.method} ${req.url.path}'];
    if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: _json);
    // A route may answer later (a Future): a test holds an answer back.
    var out = f(req);
    if (out is Future) out = await out;
    if (out is http.Response) return out;
    return http.Response(jsonEncode(out ?? {}), 200, headers: _json);
  });

  List<http.Request> sent(String method, String path) => calls.where((c) => c.method == method && c.url.path == path).toList();
  Map<String, dynamic> body(http.Request r) => jsonDecode(r.body) as Map<String, dynamic>;

  Auth auth({List<String> permissions = const [], bool personal = true}) {
    final a = Auth(
      transport: Transport(base: 'http://localhost', token: 'tok', client: client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': personal ? null : 't1',
      'tenant_name': personal ? null : 'Mama’s Kitchen',
      'personal': personal,
      'roles': <String>[],
      'permissions': permissions,
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Tolu Ade', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

const _json = {'content-type': 'application/json; charset=utf-8'};
http.Response answer(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: _json);

final at = DateTime.utc(2026, 11, 16, 10, 30);

Map<String, dynamic> chat({String offers = 'unasked', bool ask = true, bool blocked = false, bool blockedYou = false, bool typing = false, bool muted = false, bool archived = false, String id = 'c1', String name = 'Mama’s Kitchen', int unread = 2}) => {
  'id': id,
  'business': 'b1',
  'name': name,
  'last': 'Yes! Big pack today.',
  'last_at': '2026-11-16T10:00:00Z',
  'last_mine': false,
  'unread': unread,
  'muted': muted,
  'archived': archived,
  'blocked': blocked,
  'blocked_you': blockedYou,
  'offers': offers,
  'ask_offers': ask,
  'hours': {'open': true, 'line': 'Open now, closes at 18:00'},
  'typing': typing,
};

final messages = [
  {'id': 'm1', 'mine': true, 'kind': 'text', 'body': 'Hello, do you have jollof?', 'read_at': '2026-11-16T09:01:00Z', 'created_at': '2026-11-16T09:00:00Z'},
  {'id': 'm2', 'mine': false, 'kind': 'text', 'body': 'Yes! Big pack today.', 'sender_name': 'Bisi', 'read_at': null, 'created_at': '2026-11-16T09:05:00Z'},
  {'id': 'm3', 'mine': false, 'kind': 'text', 'body': 'Small chops, 20% off this weekend', 'offer': true, 'read_at': null, 'created_at': '2026-11-16T09:06:00Z'},
  {
    'id': 'm4',
    'mine': false,
    'kind': 'card',
    'body': 'Pay for MK-1042',
    'card': {'type': 'pay', 'reference': 'MK-1042', 'title': 'Pay for MK-1042', 'total_kobo': 450000, 'url': 'https://pay.example/MK-1042'},
    'read_at': null,
    'created_at': '2026-11-16T09:07:00Z',
  },
];

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 600));
}

/// The screen let go, and the toasts' timers run out.
Future<void> drain(WidgetTester t) async {
  await t.pumpWidget(const SizedBox());
  await t.pump(const Duration(seconds: 5));
}

Future<void> press(WidgetTester t, Finder f) async {
  await t.ensureVisible(f);
  await t.pump();
  await t.tap(f);
  await settle(t);
}

Future<void> typeIn(WidgetTester t, Finder field, String text) async {
  final box = find.descendant(of: field, matching: find.byType(EditableText));
  await t.enterText(box.first, text);
  await t.pump();
}

void phone(WidgetTester t, [double height = 1400]) {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

/// A conversation with Mama's Kitchen, served.
Api conversation({Map<String, dynamic>? c}) {
  final api = Api();
  api.routes['GET /v1/me/chats/c1'] = (_) => c ?? chat();
  api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': messages, 'more': false};
  api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
  return api;
}

Future<MyChatData> openChat(WidgetTester t, Api api, {String? notice, String draft = '', TkMode mode = TkMode.light}) async {
  final d = MyChatData(api.auth(), 'c1', follow: false, notice: notice, now: () => at);
  await t.pumpWidget(TaskiemApp(mode: mode, home: MyChatScreen(data: d, draft: draft)));
  await settle(t);
  return d;
}

void main() {
  setUpAll(loadFonts);

  test('a chat link opens the app: /m/{code}', () {
    expect(appPageOf(Uri.parse('$taskiemUrl/m/k7m2q9x4pz')), '/m/k7m2q9x4pz');
    expect(appPageOf(Uri.parse('$taskiemUrl/m/k7m2q9x4pz/')), '/m/k7m2q9x4pz');
    expect(appPageOf(Uri.parse('$taskiemUrl/m/../x')), isNull);
    expect(chatCodeOf('/m/k7m2q9x4pz'), 'k7m2q9x4pz');
    expect(chatCodeOf('/chat'), isNull);
  });

  testWidgets('You: chats with businesses, unread, archived apart; a row opens the conversation', (t) async {
    phone(t);
    final api = conversation();
    api.routes['GET /v1/me/chats'] = (r) => r.url.queryParameters['archived'] == '1'
        ? {'chats': [chat(id: 'c2', name: 'Bola Stores', archived: true, unread: 0)], 'unread': 0}
        : {'chats': [chat()], 'unread': 2};
    api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: api.auth(), now: () => at)));
    await settle(t);
    await looks(t, 'you-chats');
    expect(find.text('Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Yes! Big pack today.'), findsOneWidget);
    expect(find.text('2'), findsNWidgets(2), reason: 'two unread, on the row and on the Chats tab');
    expect(find.text('Archived 1'), findsOneWidget, reason: 'the Archived chip, with its count');
    expect(find.text('Bola Stores'), findsNothing, reason: 'archived chats are apart');
    expect(find.text('No chats yet'), findsNothing);

    await press(t, find.text('Mama’s Kitchen'));
    expect(find.text('Open now, closes at 18:00'), findsOneWidget);
    expect(find.text('Hello, do you have jollof?'), findsOneWidget);
    expect(api.sent('POST', '/v1/me/chats/c1/read'), hasLength(1), reason: 'their messages read as shown');
    await drain(t);
  });

  testWidgets('You’s Chats as the business’s: the head and search stay put, typing narrows, Businesses, two lines with the shield said', (t) async {
    phone(t, 800);
    final api = conversation();
    Map<String, dynamic> biz(String id, String name, String last, {Map<String, dynamic>? verified}) => {
      'kind': 'business', 'id': id, 'name': name, 'business_id': 'b$id', 'last': last, 'last_mine': false, 'last_at': '2026-11-16T08:00:00Z',
      'unread': 0, 'muted': false, 'archived': false, 'blocked': false, 'verified': ?verified,
    };
    Map<String, dynamic> person(String id, String name, String last) => {
      'kind': 'person', 'id': id, 'person_id': 'p$id', 'name': name, 'last': last, 'last_mine': false, 'last_at': '2026-11-15T08:00:00Z',
      'unread': 0, 'muted': false, 'archived': false, 'blocked': false,
    };
    api.routes['GET /v1/me/conversations'] = (r) => r.url.queryParameters['archived'] == '1'
        ? {'chats': <Object>[], 'unread': 0, 'requests': 0, 'invites': 0, 'more': false}
        : {
            'chats': [
              biz('c1', 'Mama’s Kitchen', 'Jollof is ready', verified: {'phone': true, 'business': false, 'payments': true, 'months': 8}),
              biz('c2', 'Bola Stores', 'Provisions in'),
              for (var i = 0; i < 12; i++) person('pc$i', 'Friend $i', 'See you at $i'),
            ],
            'unread': 0, 'requests': 0, 'invites': 0, 'more': false,
          };
    api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: api.auth(), now: () => at, presence: false)));
    await settle(t);

    // Two lines a row: the name and the time, then the last line; a
    // checked business's shield drawn after its name and its words said.
    expect(find.text('Business'), findsNothing, reason: 'no Business pill');
    expect(find.text('Phone checked · Payments through Taskiem · Trading 8 months'), findsNothing, reason: 'no trust line under the name');
    expect(find.bySemanticsLabel(RegExp('^Chat with a business, Phone checked · Payments through Taskiem · Trading 8 months')), findsOneWidget);
    final kitchen = find.byKey(const ValueKey('row my c1'));
    expect(find.descendant(of: kitchen, matching: find.byWidgetPredicate((w) => w is TkIcon && w.name == 'b-shield')), findsOneWidget);
    expect(find.descendant(of: find.byKey(const ValueKey('row my c2')), matching: find.byWidgetPredicate((w) => w is TkIcon && w.name == 'b-shield')), findsNothing);

    // Scrolled: the head and the search stay where they are; the chips go.
    final head = t.getTopLeft(find.text('Chats').first);
    final search = t.getTopLeft(find.bySemanticsLabel('Search chats'));
    final chip = t.getTopLeft(find.text('Businesses'));
    await t.drag(find.text('Friend 2'), const Offset(0, -300));
    await settle(t);
    expect(t.getTopLeft(find.text('Chats').first), head);
    expect(t.getTopLeft(find.bySemanticsLabel('Search chats')), search);
    expect(find.text('Businesses').hitTestable(), findsNothing, reason: 'the chips scrolled under the search (${chip.dy})');
    await t.drag(find.text('Friend 6'), const Offset(0, 600));
    await settle(t);

    // Typing narrows the list in place, by name and by the last line.
    await typeIn(t, find.bySemanticsLabel('Search chats'), 'jollof');
    await settle(t);
    expect(find.text('Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Bola Stores'), findsNothing);
    expect(find.text('Friend 1'), findsNothing);
    await typeIn(t, find.bySemanticsLabel('Search chats'), 'friend 1');
    await settle(t);
    expect(find.text('Friend 1'), findsOneWidget);
    expect(find.text('Friend 11'), findsOneWidget);
    expect(find.text('Friend 2'), findsNothing);
    expect(find.text('Start something'), findsNothing, reason: 'only chats while typing');
    // Words no chat has: the full search, with them.
    await typeIn(t, find.bySemanticsLabel('Search chats'), 'zebra');
    await settle(t);
    expect(find.text('No chat matches “zebra”.'), findsOneWidget);
    await press(t, find.text('Search for “zebra”'));
    expect(find.text('Search chats with people'), findsOneWidget, reason: 'the full search opened');
    expect(find.text('zebra'), findsOneWidget, reason: 'with the words typed');
    await press(t, find.bySemanticsLabel('Back').last);
    await typeIn(t, find.bySemanticsLabel('Search chats'), '');
    await settle(t);

    // Businesses: only chats with businesses.
    await press(t, find.text('Businesses'));
    expect(find.text('Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Bola Stores'), findsOneWidget);
    expect(find.text('Friend 0'), findsNothing);
    await press(t, find.text('All'));
    expect(find.text('Friend 0'), findsOneWidget);

    // The full search is the head's own button too.
    await press(t, find.bySemanticsLabel('Search chats with people'));
    expect(find.text('Starred messages'), findsOneWidget);
    await drain(t);
  });

  testWidgets('Archived: the chats put away, as the chats list draws them', (t) async {
    phone(t);
    final api = conversation();
    api.routes['GET /v1/me/chats'] = (r) => r.url.queryParameters['archived'] == '1'
        ? {
            'chats': [chat(id: 'c2', name: 'Bola Stores', archived: true, unread: 0), chat(id: 'c3', name: 'Zainab Cakes', archived: true, unread: 1, muted: true)],
            'unread': 0,
          }
        : {'chats': [chat()], 'unread': 2};
    final data = MyChats(api.auth());
    await t.runAsync(data.load);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ArchivedChatsScreen(data: data, onOpen: (_) async {}, now: () => at)));
    await settle(t);
    expect(find.text('Bola Stores'), findsOneWidget);
    expect(find.text('Zainab Cakes'), findsOneWidget);
    expect(find.text('Mama’s Kitchen'), findsNothing, reason: 'only the archived ones');
    await looks(t, 'archived-chats');
    data.dispose();
    await drain(t);
  });

  testWidgets('a conversation: the notice once, the offers question, an offer and Stop offers, typing', (t) async {
    phone(t);
    final api = conversation();
    api.routes['PUT /v1/me/chats/c1'] = (r) {
      final b = api.body(r);
      return chat(offers: b['offers'] == true ? 'yes' : (b['offers'] == false ? 'no' : 'unasked'), ask: false);
    };
    await openChat(t, api, notice: 'Mama’s Kitchen will see your name and phone number, for your orders and deliveries. Messages with businesses can be read by Taskiem to help with your orders.');
    expect(find.textContaining('will see your name and phone number'), findsOneWidget);
    await press(t, find.text('OK'));
    expect(find.textContaining('will see your name and phone number'), findsNothing);

    // Asked once: Yes gets offers, recorded with the business.
    expect(find.text('Get offers from Mama’s Kitchen?'), findsOneWidget);
    expect(find.text('Offer'), findsOneWidget);
    expect(find.text('Stop offers from Mama’s Kitchen'), findsNothing, reason: 'no yes yet');
    await press(t, find.text('Yes'));
    expect(api.body(api.sent('PUT', '/v1/me/chats/c1').single), {'offers': true});
    expect(find.text('Get offers from Mama’s Kitchen?'), findsNothing);
    expect(find.text('Stop offers from Mama’s Kitchen'), findsOneWidget);
    await press(t, find.text('Stop offers from Mama’s Kitchen'));
    expect(api.body(api.sent('PUT', '/v1/me/chats/c1').last), {'offers': false});
    expect(find.text('Stop offers from Mama’s Kitchen'), findsNothing);

    // Their words, cards and read ticks.
    expect(find.text('Yes! Big pack today.'), findsOneWidget);
    expect(find.text('Pay for MK-1042'), findsOneWidget);
    expect(find.text('₦4,500 due'), findsOneWidget);
    expect(find.bySemanticsLabel('Read'), findsOneWidget);

    // They are typing.
    api.routes['GET /v1/me/chats/c1'] = (_) => chat(typing: true, offers: 'no', ask: false);
    await t.runAsync(() => (t.state(find.byType(MyChatScreen)) as dynamic).widget.data.refresh() as Future<void>);
    await settle(t);
    expect(find.text('typing…'), findsOneWidget);
    await drain(t);
  });

  testWidgets('writing: shown at once, sent with its client id; typing told; a refused message stays, not sent', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['POST /v1/me/chats/c1/typing'] = (_) => answer({}, 204);
    var fail = false;
    api.routes['POST /v1/me/chats/c1/messages'] = (r) {
      if (fail) return answer({'error': 'You blocked this business. Unblock it to write to them.', 'you_blocked': true}, 409);
      final b = api.body(r);
      return answer({'id': 'm9', 'mine': true, 'kind': 'text', 'body': b['text'], 'read_at': null, 'created_at': '2026-11-16T10:29:00Z'}, 201);
    };
    await openChat(t, api);
    await looks(t, 'business-chat');
    await t.enterText(find.byType(EditableText), 'Two packs please');
    await t.pump();
    expect(api.sent('POST', '/v1/me/chats/c1/typing'), hasLength(1));
    await press(t, find.bySemanticsLabel('Send'));
    final sent = api.body(api.sent('POST', '/v1/me/chats/c1/messages').single);
    expect(sent['text'], 'Two packs please');
    expect(sent['client_id'], isNotEmpty);
    expect(find.text('Two packs please'), findsOneWidget);

    fail = true;
    await t.enterText(find.byType(EditableText), 'And a drink');
    await t.pump();
    await press(t, find.bySemanticsLabel('Send'));
    expect(find.text('You blocked this business. Unblock it to write to them.'), findsOneWidget);
    expect(find.text('And a drink'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Not sent. You blocked this business.')), findsOneWidget);
    await drain(t);
  });

  testWidgets('the menu: Mute, Block (nothing deleted) then Unblock, Report with consent', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['PUT /v1/me/chats/c1'] = (r) => chat(offers: 'no', ask: false, muted: api.body(r)['muted'] == true);
    api.routes['POST /v1/me/chats/c1/block'] = (_) => chat(offers: 'no', ask: false, blocked: true);
    api.routes['DELETE /v1/me/chats/c1/block'] = (_) => chat(offers: 'no', ask: false);
    api.routes['POST /v1/me/chats/c1/report'] = (_) => answer({'id': 'r1', 'messages_sent': true, 'said': 'Thank you. Taskiem’s moderators will look at this conversation. You can also block this business.'}, 201);
    await openChat(t, api);

    Future<void> menu(String item) async {
      await press(t, find.bySemanticsLabel('More about this conversation'));
      await press(t, find.text(item));
    }

    await menu('Mute notifications');
    expect(api.body(api.sent('PUT', '/v1/me/chats/c1').single), {'muted': true});

    await menu('Block Mama’s Kitchen');
    expect(find.textContaining('Nothing is deleted'), findsOneWidget);
    await press(t, find.text('Block').last);
    expect(api.sent('POST', '/v1/me/chats/c1/block'), hasLength(1));
    expect(find.textContaining('You blocked Mama’s Kitchen.'), findsOneWidget);
    expect(find.byType(EditableText), findsNothing, reason: 'no box while blocked');
    // Their shop asks to unblock first, and stays shut without it.
    await press(t, find.bySemanticsLabel('Their shop'));
    expect(find.text('Unblock them to order.'), findsOneWidget);
    await press(t, find.text('Not now'));
    expect(api.sent('DELETE', '/v1/me/chats/c1/block'), isEmpty);
    expect(api.sent('GET', '/v1/me/chats/c1/shop'), isEmpty);
    await press(t, find.text('Unblock'));
    expect(api.sent('DELETE', '/v1/me/chats/c1/block'), hasLength(1));
    expect(find.byType(EditableText), findsOneWidget);

    // The toast that said it was unblocked goes first.
    await t.pump(const Duration(seconds: 6));
    await menu('Report Mama’s Kitchen');
    await press(t, find.text('Send report'));
    expect(find.text('Choose why you are reporting them.'), findsOneWidget);
    await press(t, find.text('A scam or fraud'));
    await press(t, find.text('Send report'));
    expect(find.textContaining('Agree to send the last 20 messages'), findsOneWidget);
    await looks(t, 'chat-report');
    expect(api.sent('POST', '/v1/me/chats/c1/report'), isEmpty, reason: 'nothing sent without consent');
    await press(t, find.textContaining('Send the last 20 messages of this chat'));
    await press(t, find.text('Send report'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/report').single), {'reason': 'scam', 'consent': true});
    expect(find.textContaining('Taskiem’s moderators will look at this conversation'), findsOneWidget);
    await looks(t, 'chat-reported');
    // Blocking them is a tap away, asked first.
    await press(t, find.text('Block Mama’s Kitchen'));
    expect(find.text('Block Mama’s Kitchen?'), findsOneWidget);
    await press(t, find.text('Block').last);
    expect(api.sent('POST', '/v1/me/chats/c1/block'), hasLength(2));
    await drain(t);
  });

  testWidgets('their shop: sizes and colours, few left, delivery; an order placed once with its Idempotency-Key', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': true,
      'delivery': true,
      'zones': [
        {'name': 'Yaba', 'fee_kobo': 100000},
      ],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 250000, 'available': true, 'few_left': 3},
        {
          'id': 'i2',
          'name': 'Ankara shirt',
          'price_kobo': 1500000,
          'available': true,
          'sizes': [
            {'id': 'i2-m', 'variant': {'size': 'M', 'colour': 'Red'}, 'available': true},
            {'id': 'i2-l', 'variant': {'size': 'L', 'colour': 'Red'}, 'available': false},
          ],
        },
      ],
    };
    var tries = 0;
    api.routes['POST /v1/me/chats/c1/orders'] = (r) {
      tries++;
      if (tries == 1) return answer({'error': 'Too many tries. Wait a moment and try again.'}, 429);
      return answer({
        'order': {'reference': 'MK-1050', 'kind': 'app', 'status': 'sent', 'summary': '2 × Jollof rice', 'total_kobo': 600000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-16T10:30:00Z'},
      }, 201);
    };
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Chat tools'));
    expect(find.text('Order, book and pay here in the chat'), findsOneWidget);
    await press(t, find.text('Their shop'));
    // The shop's screen: the items as photos, their marks and prices.
    expect(find.bySemanticsLabel('Jollof rice, ₦2,500, Only 3 left'), findsOneWidget);
    expect(find.bySemanticsLabel('Ankara shirt, ₦15,000'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Add Jollof rice to the bag'));
    await press(t, find.bySemanticsLabel('One more Jollof rice'));
    expect(find.bySemanticsLabel('View bag: 2 items · ₦5,000'), findsOneWidget);
    // Sizes are chosen on the item's own screen: L is gone.
    await press(t, find.bySemanticsLabel('Ankara shirt, ₦15,000'));
    expect(find.text('M · Red · ₦15,000'), findsOneWidget);
    expect(find.text('L · Red · ₦15,000'), findsOneWidget);
    expect(find.bySemanticsLabel('Add to bag'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Back to the shop'));
    await press(t, find.bySemanticsLabel('View bag: 2 items · ₦5,000'));
    expect(find.text('Your bag'), findsOneWidget);
    expect(find.text('₦2,500 each'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Check out, ₦5,000'));
    expect(find.text('2 × Jollof rice'), findsOneWidget);
    expect(find.text('You pay once Mama’s Kitchen accepts your order. They’ll send the pay link here.'), findsOneWidget);
    await press(t, find.text('Delivery'));
    await press(t, find.textContaining('Place order'));
    expect(find.text('Choose where to deliver to.'), findsOneWidget);
    // The area from its picker, with its fee; the address in its sheet.
    await press(t, find.text('Choose an area'));
    expect(find.text('₦1,000'), findsOneWidget);
    await press(t, find.text('Yaba'));
    await press(t, find.text('Add your delivery address'));
    await typeIn(t, find.ancestor(of: find.text('Address'), matching: find.byType(TkKitField)), '12 Herbert Macaulay Way');
    await press(t, find.text('Use this address'));
    expect(find.text('12 Herbert Macaulay Way'), findsOneWidget);
    await looks(t, 'chat-check-order');
    // The foot: the items, the delivery to its area, the total.
    expect(find.text('Delivery to Yaba'), findsOneWidget);
    expect(find.text('₦6,000'), findsOneWidget);
    await press(t, find.text('Place order · ₦6,000'));
    expect(find.text('Too many tries. Wait a moment and try again.'), findsOneWidget);
    await press(t, find.text('Place order · ₦6,000'));
    final placed = api.sent('POST', '/v1/me/chats/c1/orders');
    expect(placed, hasLength(2));
    expect(placed[0].headers['Idempotency-Key'], placed[1].headers['Idempotency-Key'], reason: 'tried again, one key');
    expect(api.body(placed[1]), {
      'lines': [
        {'item_id': 'i1', 'quantity': 2, 'seen_price_kobo': 250000},
      ],
      'fulfilment': 'delivery',
      'zone': 'Yaba',
      'address': '12 Herbert Macaulay Way',
    });
    expect(find.text('Order MK-1050 sent to Mama’s Kitchen'), findsOneWidget);
    // Placed: the bag emptied, and back to the chat.
    await t.pump(const Duration(seconds: 3));
    await t.pumpAndSettle();
    expect(find.text('Your bag'), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^View bag')), findsNothing);
    expect(ShopBag.of('c1').count, 0);
    await drain(t);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
  testWidgets('two pickup points: Pick up from is chosen before the order goes, and sent (${mode.name})', (t) async {
    phone(t);
    tkHoursNow = () => DateTime.utc(2026, 12, 18, 10); // Friday, 11:00 in Lagos
    addTearDown(() => tkHoursNow = DateTime.now);
    final api = conversation(c: chat(offers: 'no', ask: false));
    final week = {
      'days': [
        for (var i = 0; i < 6; i++)
          [
            {'open': '08:00', 'close': '21:00'},
          ],
        <Object>[],
      ],
    };
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': true,
      'delivery': true,
      'zones': [
        {'name': 'Yaba', 'fee_kobo': 100000},
      ],
      'pickup_places': [
        {'id': 'p1', 'name': 'Ikeja kitchen', 'address': '12 Allen Avenue, Ikeja', 'hours': week},
        {'id': 'p2', 'name': 'Lekki shop', 'address': '4 Admiralty Way, Lekki Phase 1'},
      ],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 250000, 'available': true},
      ],
    };
    api.routes['POST /v1/me/chats/c1/orders'] = (r) => answer({
      'order': {'reference': 'MK-1051', 'kind': 'app', 'status': 'sent', 'summary': '1 × Jollof rice', 'total_kobo': 250000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-16T10:30:00Z'},
    }, 201);
    await openChat(t, api, mode: mode);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Their shop'));
    await press(t, find.bySemanticsLabel('Add Jollof rice to the bag'));
    await press(t, find.bySemanticsLabel('View bag: 1 item · ₦2,500'));
    await press(t, find.bySemanticsLabel('Check out, ₦2,500'));
    // Pickup is chosen first: where from, with each place's address and
    // whether it is open now.
    expect(find.text('Pick up from'), findsOneWidget);
    expect(find.text('Ikeja kitchen'), findsOneWidget);
    expect(find.text('12 Allen Avenue, Ikeja · Open until 21:00'), findsOneWidget);
    expect(find.text('4 Admiralty Way, Lekki Phase 1'), findsOneWidget);
    await snap(t, 'checkout-pickup-${mode.name}');
    await press(t, find.textContaining('Place order'));
    expect(find.text('Choose where you’ll pick it up.'), findsOneWidget);
    expect(api.sent('POST', '/v1/me/chats/c1/orders'), isEmpty, reason: 'nothing placed without a place');
    await press(t, find.text('Lekki shop'));
    await snap(t, 'checkout-pickup-chosen-${mode.name}');
    // Delivery: no pickup point asked.
    await press(t, find.text('Delivery'));
    expect(find.text('Pick up from'), findsNothing);
    await press(t, find.text('Pickup'));
    await press(t, find.textContaining('Place order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').single), {
      'lines': [
        {'item_id': 'i1', 'quantity': 1, 'seen_price_kobo': 250000},
      ],
      'fulfilment': 'pickup',
      'pickup_place_id': 'p2',
    });
    await t.pump(const Duration(seconds: 3));
    await drain(t);
  });
  }

  testWidgets('one pickup point: no Pick up from, nothing more sent', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': true,
      'delivery': false,
      'zones': <Object>[],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 250000, 'available': true},
      ],
    };
    api.routes['POST /v1/me/chats/c1/orders'] = (r) => answer({
      'order': {'reference': 'MK-1052', 'kind': 'app', 'status': 'sent', 'summary': '1 × Jollof rice', 'total_kobo': 250000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-16T10:30:00Z'},
    }, 201);
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Their shop'));
    await press(t, find.bySemanticsLabel('Add Jollof rice to the bag'));
    await press(t, find.bySemanticsLabel('View bag: 1 item · ₦2,500'));
    await press(t, find.bySemanticsLabel('Check out, ₦2,500'));
    expect(find.text('Pick up from'), findsNothing);
    await press(t, find.textContaining('Place order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').single), isNot(contains('pickup_place_id')));
    await t.pump(const Duration(seconds: 3));
    await drain(t);
  });

  testWidgets('Pay: what is due, its pay link opened in the app; a pay card opens its link', (t) async {
    phone(t);
    final opened = <Uri>[];
    final was = openInBrowser;
    openInBrowser = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openInBrowser = was);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        {'reference': 'MK-1042', 'kind': 'app', 'status': 'accepted', 'summary': '1 × Jollof rice', 'total_kobo': 450000, 'due_kobo': 450000, 'pay': true, 'created_at': '2026-11-15T10:00:00Z'},
        {'reference': 'MK-1001', 'kind': 'app', 'status': 'completed', 'summary': '3 × Puff puff', 'total_kobo': 90000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-01T10:00:00Z'},
      ],
    };
    api.routes['GET /v1/me/chats/c1/orders/MK-1042/pay'] = (_) => {'reference': 'MK-1042', 'due_kobo': 450000, 'url': 'https://app.taskiem.com/o/abc'};
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Pay').last);
    expect(find.textContaining('Pay Mama’s Kitchen', findRichText: true), findsOneWidget);
    expect(find.text('3 × Puff puff'), findsNothing, reason: 'only what is due');
    await press(t, find.bySemanticsLabel('Pay ₦4,500 for MK-1042'));
    expect(opened, [Uri.parse('https://app.taskiem.com/o/abc')]);
    await press(t, find.bySemanticsLabel('Close').last);

    await press(t, find.text('Pay').first);
    expect(opened.last, Uri.parse('https://pay.example/MK-1042'));
    await drain(t);
  });

  testWidgets('Your orders with them, and what is to pay: amounts, how far each got, Pay in words', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    Map<String, Object?> order(String ref, String what, int total, {int due = 0, bool pay = false, String status = 'new', String kind = 'app'}) =>
        {'reference': ref, 'kind': kind, 'status': status, 'summary': what, 'total_kobo': total, 'due_kobo': due, 'pay': pay, 'created_at': '2026-11-14T10:30:00Z'};
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        order('MK-1050', '2 × Jollof rice, 1 × Chapman', 600000, due: 600000, pay: true, status: 'accepted'),
        order('MK-1041', 'Party tray for 20', 4500000, due: 2000000, pay: true, status: 'accepted'),
        order('MK-1038', '1 × Meat pie', 80000, status: 'completed'),
        order('MK-1030', '3 × Fried rice', 750000, status: 'cancelled'),
      ],
    };
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Your orders with them'));
    expect(find.text('Party tray for 20'), findsOneWidget);
    expect(find.text('Pay ₦6,000'), findsOneWidget);
    expect(find.text('Pay the rest, ₦20,000'), findsOneWidget);
    await looks(t, 'chat-your-orders');
    await press(t, find.bySemanticsLabel('Close'));
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('What’s due on your orders'));
    expect(find.text('Pay Mama’s Kitchen'), findsOneWidget);
    expect(find.text('1 × Meat pie'), findsNothing);
    await drain(t);
  });

  testWidgets('Book as a customer: their services and free times, no phone asked, one Idempotency-Key', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/services'] = (_) => {
      'open': true,
      'services': [
        {'id': 's1', 'name': 'Braids', 'minutes': 90, 'price_kobo': 800000, 'pays': 'You pay ₦8,000 once Mama’s Kitchen accepts your booking.'},
      ],
    };
    api.routes['GET /v1/me/chats/c1/services/s1/times'] = (_) => {
      'day': '2026-11-17',
      'days': ['2026-11-17'],
      'service': {'id': 's1', 'name': 'Braids', 'minutes': 90},
      'times': ['2026-11-17T09:00:00Z'],
    };
    api.routes['POST /v1/me/chats/c1/bookings'] = (_) => answer({
      'booking': {'reference': 'MK-B7', 'service_id': 's1', 'service_name': 'Braids', 'starts_at': '2026-11-17T09:00:00Z', 'ends_at': '2026-11-17T10:30:00Z'},
    }, 201);
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Book'));
    await press(t, find.text('Braids'));
    await press(t, find.text('10:00'));
    await press(t, find.bySemanticsLabel(RegExp('at 10:00')));
    expect(find.text('Phone number they can reach you on'), findsNothing);
    expect(find.text('You pay ₦8,000 once Mama’s Kitchen accepts your booking.'), findsOneWidget);
    await press(t, find.text('Book').last);
    final b = api.sent('POST', '/v1/me/chats/c1/bookings').single;
    expect(api.body(b), {'service_id': 's1', 'start': '2026-11-17T09:00:00Z', 'note': ''});
    expect(b.headers['Idempotency-Key'], startsWith('book-'));
    await drain(t);
  });

  testWidgets('a chat link: the business\'s card, the chat started from it, the notice said once', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'unasked', ask: true, unread: 0));
    api.routes['GET /v1/chat-links/k7m2q9x4pz'] = (_) => {
      'name': 'Mama’s Kitchen',
      'tagline': 'Jollof, small chops and cakes',
      'area': 'Yaba, Lagos',
      'open_now': true,
      'hours': {
        'days': [
          [
            {'open': '09:00', 'close': '18:00'},
          ],
          [],
          [],
          [],
          [],
          [],
          [],
        ],
      },
      'takes_chats': true,
      'code': 'k7m2q9x4pz',
      'link': 'https://app.taskiem.com/m/k7m2q9x4pz',
      'words': 'Chat with Mama’s Kitchen on Taskiem: https://app.taskiem.com/m/k7m2q9x4pz',
    };
    api.routes['POST /v1/me/chats'] = (_) => answer({...chat(unread: 0), 'notice': 'Mama’s Kitchen will see your name and phone number, for your orders and deliveries.'}, 201);
    final auth = api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatLinkScreen(auth: auth, code: 'k7m2q9x4pz')));
    await settle(t);
    expect(find.text('Jollof, small chops and cakes'), findsOneWidget);
    expect(find.text('Open now'), findsOneWidget);
    // Days in a row with the same hours on one line.
    expect(find.text('09:00 to 18:00'), findsOneWidget);
    expect(find.text('Tue to Sun'), findsOneWidget);
    expect(find.text('Closed'), findsOneWidget);
    await press(t, find.text('Chat with Mama’s Kitchen'));
    expect(api.body(api.sent('POST', '/v1/me/chats').single), {'code': 'k7m2q9x4pz'});
    expect(find.text('Mama’s Kitchen will see your name and phone number, for your orders and deliveries.'), findsOneWidget);
    expect(find.text('Get offers from Mama’s Kitchen?'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a link that was replaced: "This link no longer works"', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/chat-links/oldcode123'] = (_) => answer({'gone': true, 'error': 'This link no longer works. Ask the business for its new link.'}, 410);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatLinkScreen(auth: api.auth(), code: 'oldcode123')));
    await settle(t);
    expect(find.text('This link no longer works'), findsOneWidget);
    expect(find.text('Ask the business for its new link.'), findsOneWidget);
    expect(find.textContaining('Chat with'), findsNothing);
    await drain(t);
  });

  testWidgets('signed out, a chat link: its card over the way in, and chat_code sent with the phone', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/chat-links/k7m2q9x4pz'] = (_) => {'name': 'Mama’s Kitchen', 'takes_chats': true, 'code': 'k7m2q9x4pz', 'link': 'https://app.taskiem.com/m/k7m2q9x4pz', 'words': ''};
    api.routes['POST /v1/auth/phone/start'] = (_) => answer({'sent_via': 'whatsapp', 'expires_in': 600}, 202);
    final auth = api.auth()..state = AuthState.signedOut;
    final links = LinkInbox(links: const Stream.empty(), first: () async => null);
    links.receive(Uri.parse('$taskiemUrl/m/k7m2q9x4pz'));
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, auth: auth, links: links));
    await settle(t);
    expect(find.text('Sign in to chat with Mama’s Kitchen'), findsOneWidget);
    await typeIn(t, find.byKey(const ValueKey('phone')), '0803 123 0000');
    await press(t, find.text('Continue'));
    expect(api.body(api.sent('POST', '/v1/auth/phone/start').single), {'phone': '+2348031230000', 'chat_code': 'k7m2q9x4pz'});
    expect(links.shownSignedOut, isTrue, reason: 'the chat starts at once once signed in');
    expect(links.waiting, isTrue, reason: 'the link waits behind signing in');
    await drain(t);
  });

  testWidgets('a conversation and its shop can be pressed: words, actions, 48 by 48; large text cuts nothing off', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'yes', ask: false));
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'at_order',
      'pickup': true,
      'delivery': false,
      'zones': <Object>[],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 250000, 'available': true, 'few_left': 3},
      ],
    };
    await openChat(t, api);
    await expectPressable(t);
    await press(t, find.bySemanticsLabel('Chat tools'));
    await press(t, find.text('Their shop'));
    await expectPressable(t);
    await drain(t);
    final d = MyChatData(api.auth(), 'c1', follow: false, now: () => at);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: MyChatScreen(data: d)), drive: settle);
    await drain(t);
  });

  test('a push for You opens the person\'s chat over the chats: /you/chats/{id}', () {
    final r = routeOf('/you/chats/c1');
    expect(r.screen, RouteScreen.you);
    expect(r.id, 'c1');
    expect(routeOf('/you/chats/../x').screen, isNot(RouteScreen.you));
  });

  testWidgets('the head: their photo, what they proved in plain words; the transfer warning; the offers question passed over', (t) async {
    phone(t);
    final api = conversation(c: {
      ...chat(),
      'photo': {'urls': {'96': 'https://cdn.example/logo-96.webp', '256': 'https://cdn.example/logo-256.webp'}},
      'verified': {'phone': true, 'business': false, 'payments': true, 'months': 8},
    });
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        ...messages,
        {'id': 'm5', 'mine': false, 'kind': 'text', 'body': 'Pay to 0123456789, GTBank, Bisi Ade', 'warn_transfer': true, 'read_at': null, 'created_at': '2026-11-16T09:08:00Z'},
      ],
      'more': false,
    };
    api.routes['PUT /v1/me/chats/c1'] = (r) => {...chat(ask: false), 'verified': {'phone': true, 'business': false, 'payments': true, 'months': 8}};
    await openChat(t, api);
    expect(find.bySemanticsLabel('Phone checked · Payments through Taskiem · Trading 8 months'), findsOneWidget);
    expect(find.textContaining('Business checked'), findsNothing, reason: 'only what is so');
    // Their photo in the head: read from the web and kept on the phone
    // (NetImage), its initials until it comes.
    expect(find.byWidgetPredicate((w) => w is NetImage && w.url == 'https://cdn.example/logo-96.webp'), findsWidgets, reason: 'their photo in the head');
    expect(photoUrl({'96': 'https://cdn.example/logo-96.webp', '256': 'https://cdn.example/logo-256.webp'}, width: 80), 'https://cdn.example/logo-96.webp');
    expect(photoUrl({'96': 'https://cdn.example/logo-96.webp', '256': 'https://cdn.example/logo-256.webp'}, width: 200), 'https://cdn.example/logo-256.webp');
    expect(photoUrl({'96': 'javascript:alert(1)'}), isNull);
    expect(verifiedWords(const PersonChatVerified(phone: false, business: true, payments: false, months: 0)), 'Business checked · New on Taskiem');

    // The warning under their message asking for a transfer.
    expect(find.bySemanticsLabel('Warning: $transferWarning'), findsOneWidget);
    expect(find.text(transferWarning), findsOneWidget);

    // Passed over: not asked again.
    expect(find.text('Get offers from Mama’s Kitchen?'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Not now'));
    expect(api.body(api.sent('PUT', '/v1/me/chats/c1').single), {'offers_asked': true});
    expect(find.text('Get offers from Mama’s Kitchen?'), findsNothing);
    await drain(t);
  });

  testWidgets('an order sent to confirm: Confirm and Confirm and pay under it only; a press confirms it and opens the pay page', (t) async {
    phone(t);
    final opened = <Uri>[];
    final was = openInBrowser;
    openInBrowser = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openInBrowser = was);
    final api = conversation(c: chat(offers: 'no', ask: false));
    var confirmed = false;
    const order = 'Here is your order:\n2 × Chapman  ₦3,000\nDelivery to Shop 14, Bodija market  ₦2,500\nTotal  ₦5,500\n\nReply YES to confirm it, or tell us what to change.';
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        ...messages,
        {
          'id': 'm5',
          'mine': false,
          'kind': 'text',
          'body': order,
          'sender_name': 'Bisi',
          if (!confirmed) 'confirm': {'draft_id': 'd1', 'button': 'oc1.yes.sig', 'pay_button': 'oc1.pay.sig'},
          'read_at': null,
          'created_at': '2026-11-16T09:08:00Z',
        },
      ],
      'more': false,
    };
    api.routes['POST /v1/me/chats/c1/orders/confirm'] = (_) {
      confirmed = true;
      return {
        'status': 'confirmed',
        'reference': 'MK-1050',
        'url': 'https://app.taskiem.com/o/pay',
        'message': {'id': 'm6', 'mine': true, 'kind': 'text', 'body': 'Confirm and pay', 'read_at': null, 'created_at': '2026-11-16T09:09:00Z'},
      };
    };
    await openChat(t, api);
    expect(find.byType(OrderConfirmButtons), findsOneWidget, reason: 'under the order only');
    expect(find.bySemanticsLabel('Confirm the order'), findsOneWidget);
    expect(find.bySemanticsLabel('Confirm the order and pay'), findsOneWidget);
    await t.ensureVisible(find.byType(OrderConfirmButtons));
    await settle(t);
    await looks(t, 'order-confirm-person');
    await press(t, find.bySemanticsLabel('Confirm the order and pay'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders/confirm').single), {'button': 'oc1.pay.sig', 'client_id': 'confirm:d1:pay'});
    expect(opened, [Uri.parse('https://app.taskiem.com/o/pay')]);
    expect(find.byType(OrderConfirmButtons), findsNothing, reason: 'confirmed: no buttons');
    await drain(t);
  });

  testWidgets('Confirm alone where there is no page to pay on; held, it says the business has it', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        ...messages,
        {'id': 'm5', 'mine': false, 'kind': 'text', 'body': 'Here is your order:\n1 × Zobo  ₦800', 'confirm': {'draft_id': 'd1', 'button': 'oc1.yes.sig'}, 'read_at': null, 'created_at': '2026-11-16T09:08:00Z'},
        // Their own message never carries it, even if asked to.
        {'id': 'm6', 'mine': true, 'kind': 'text', 'body': 'Thanks', 'confirm': {'draft_id': 'd1', 'button': 'oc1.yes.sig'}, 'read_at': null, 'created_at': '2026-11-16T09:09:00Z'},
      ],
      'more': false,
    };
    api.routes['POST /v1/me/chats/c1/orders/confirm'] = (_) => {
      'status': 'held',
      'message': {'id': 'm7', 'mine': true, 'kind': 'text', 'body': 'Confirm', 'read_at': null, 'created_at': '2026-11-16T09:10:00Z'},
    };
    await openChat(t, api);
    expect(find.byType(OrderConfirmButtons), findsOneWidget);
    expect(find.bySemanticsLabel('Confirm the order and pay'), findsNothing);
    await press(t, find.bySemanticsLabel('Confirm the order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders/confirm').single), {'button': 'oc1.yes.sig', 'client_id': 'confirm:d1:yes'});
    expect(find.text('Mama’s Kitchen changed the order. They’ll get back to you'), findsOneWidget);
    await drain(t);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('Which shop will you pick up from: a button per shop, pressed with its own button (${mode.name})', (t) async {
      phone(t);
      final api = conversation(c: chat(offers: 'no', ask: false));
      var confirmed = false;
      api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
        'messages': [
          ...messages,
          {
            'id': 'm5',
            'mine': false,
            'kind': 'text',
            'body': 'Here is your order:\n1 × Zobo  ₦800\n\nWhich shop will you pick up from?',
            if (!confirmed)
              'confirm': {
                'draft_id': 'd1',
                'button': 'oc1.yes.sig',
                'places': [
                  {'id': 'p1', 'name': 'Lekki shop', 'address': '4 Admiralty Way', 'button': 'oc1.p1.sig'},
                  {'id': 'p2', 'name': 'Ikeja branch', 'button': 'oc1.p2.sig'},
                ],
              },
            'read_at': null,
            'created_at': '2026-11-16T09:08:00Z',
          },
        ],
        'more': false,
      };
      api.routes['POST /v1/me/chats/c1/orders/confirm'] = (_) {
        confirmed = true;
        return {
          'status': 'confirmed',
          'reference': 'MK-1051',
          'message': {'id': 'm6', 'mine': true, 'kind': 'text', 'body': 'Ikeja branch', 'read_at': null, 'created_at': '2026-11-16T09:09:00Z'},
        };
      };
      await openChat(t, api, mode: mode);
      expect(find.bySemanticsLabel('Confirm the order'), findsNothing, reason: 'a shop each in its place');
      expect(find.bySemanticsLabel('Confirm the order, picked up at Lekki shop, 4 Admiralty Way'), findsOneWidget);
      await t.ensureVisible(find.byType(OrderConfirmButtons));
      await settle(t);
      await snap(t, 'confirm-places-${mode.name}');
      await press(t, find.bySemanticsLabel('Confirm the order, picked up at Ikeja branch'));
      expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders/confirm').single), {'button': 'oc1.p2.sig', 'client_id': 'confirm:d1:place:p2'});
      expect(find.text('Order confirmed. Pick it up at Ikeja branch'), findsOneWidget);
      expect(find.byType(OrderConfirmButtons), findsNothing);
      await drain(t);
    });
  }

  testWidgets('Confirm answered choose_place: asked which shop, the places shown when read again', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    var asked = false;
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        ...messages,
        {
          'id': 'm5',
          'mine': false,
          'kind': 'text',
          'body': 'Here is your order:\n1 × Zobo  ₦800',
          'confirm': {
            'draft_id': 'd1',
            'button': 'oc1.yes.sig',
            if (asked)
              'places': [
                {'id': 'p1', 'name': 'Lekki shop', 'button': 'oc1.p1.sig'},
                {'id': 'p2', 'name': 'Ikeja branch', 'button': 'oc1.p2.sig'},
              ],
          },
          'read_at': null,
          'created_at': '2026-11-16T09:08:00Z',
        },
      ],
      'more': false,
    };
    api.routes['POST /v1/me/chats/c1/orders/confirm'] = (_) {
      asked = true;
      return {'status': 'choose_place', 'message': {'id': 'm6', 'mine': true, 'kind': 'text', 'body': 'Confirm', 'read_at': null, 'created_at': '2026-11-16T09:09:00Z'}};
    };
    await openChat(t, api);
    await press(t, find.bySemanticsLabel('Confirm the order'));
    expect(find.text('Choose where you’ll pick it up'), findsOneWidget);
    expect(find.bySemanticsLabel('Confirm the order, picked up at Lekki shop'), findsOneWidget);
    await drain(t);
  });

  testWidgets('an answer about offers the business did not take is said', (t) async {
    phone(t);
    final api = conversation();
    api.routes['PUT /v1/me/chats/c1'] = (_) => {...chat(ask: false), 'offers_refused': true};
    await openChat(t, api);
    await press(t, find.text('Yes'));
    expect(find.textContaining('your answer about offers was not saved'), findsOneWidget);
    await drain(t);
  });

  testWidgets('invoice and delivery cards; Your orders follows the rider; a booking offer opens that service', (t) async {
    phone(t);
    final opened = <Uri>[];
    final was = openInBrowser;
    openInBrowser = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openInBrowser = was);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        {
          'id': 'k1', 'mine': false, 'kind': 'card', 'body': 'Invoice INV-0007', 'read_at': null, 'created_at': '2026-11-16T09:00:00Z',
          'card': {'type': 'invoice', 'invoice_id': 'inv1', 'reference': 'INV-0007', 'title': 'Invoice INV-0007', 'status': 'sent', 'total_kobo': 1250000, 'line': 'Catering for 40', 'url': 'https://app.taskiem.com/i/xyz'},
        },
        {
          'id': 'k2', 'mine': false, 'kind': 'card', 'body': 'Delivery of MK-1042', 'read_at': null, 'created_at': '2026-11-16T09:01:00Z',
          'card': {'type': 'delivery', 'reference': 'MK-1042', 'title': 'Delivery of MK-1042', 'status': 'picked_up', 'line': 'On its way to you', 'delivery': {'status': 'picked_up', 'line': 'On its way to you', 'accepted_at': '2026-11-16T08:40:00Z', 'picked_up_at': '2026-11-16T08:55:00Z'}},
        },
        {
          'id': 'k3', 'mine': false, 'kind': 'card', 'body': 'Braids', 'read_at': null, 'created_at': '2026-11-16T09:02:00Z',
          'card': {'type': 'booking', 'service_id': 's2', 'title': 'Braids', 'minutes': 90, 'total_kobo': 800000},
        },
      ],
      'more': false,
    };
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        {'reference': 'MK-1042', 'kind': 'app', 'status': 'dispatched', 'summary': '1 × Jollof rice', 'total_kobo': 450000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-15T10:00:00Z',
          'delivery': {'status': 'picked_up', 'line': 'On its way to you'}},
      ],
    };
    api.routes['GET /v1/me/chats/c1/services'] = (_) => {
      'open': true,
      'services': [
        {'id': 's1', 'name': 'Cornrows', 'minutes': 60, 'price_kobo': 500000},
        {'id': 's2', 'name': 'Braids', 'minutes': 90, 'price_kobo': 800000},
      ],
    };
    api.routes['GET /v1/me/chats/c1/services/s2/times'] = (_) => {
      'day': '2026-11-17',
      'days': ['2026-11-17'],
      'service': {'id': 's2', 'name': 'Braids', 'minutes': 90},
      'times': ['2026-11-17T09:00:00Z'],
    };
    // Their services as read in another test are not these.
    forgetServices();
    await openChat(t, api);
    expect(find.text('₦12,500 due'), findsOneWidget);
    expect(find.text('To pay'), findsOneWidget);
    expect(find.text('On its way to you'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('Picked up: step 2 of 4')), findsOneWidget);

    // Pay offers its ways (the payments flow, part 1): by transfer first,
    // the invoice's page under it.
    await press(t, find.text('Pay'));
    await t.pumpAndSettle();
    expect(find.text('Pay by transfer'), findsOneWidget);
    await press(t, find.text('Pay on the invoice’s page'));
    expect(opened, [Uri.parse('https://app.taskiem.com/i/xyz')]);

    await press(t, find.text('View delivery'));
    expect(find.textContaining('On its way to you', findRichText: true), findsWidgets);
    expect(find.text('On its way'), findsNWidgets(2), reason: 'the rider\'s step as its status, on the card and the row');
    await press(t, find.bySemanticsLabel('Close').last);

    // Book on the offer: that service's times at once, not the list.
    await press(t, find.text('Book'));
    expect(api.sent('GET', '/v1/me/chats/c1/services/s2/times'), hasLength(1));
    expect(find.text('Cornrows'), findsNothing);
    expect(find.text('10:00'), findsOneWidget);
    await drain(t);
  });

  testWidgets('erased by the business: the box goes and it is said plainly; typing is not told while blocked', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['POST /v1/me/chats/c1/typing'] = (_) => answer({}, 204);
    api.routes['POST /v1/me/chats/c1/messages'] = (_) => answer({'error': 'This business erased your details from its records, so this conversation is closed.'}, 409);
    await openChat(t, api);
    await t.enterText(find.byType(EditableText), 'Hello?');
    await t.pump();
    await press(t, find.bySemanticsLabel('Send'));
    expect(find.text('This business erased your details from its records, so this conversation is closed.'), findsOneWidget);
    expect(find.byType(EditableText), findsNothing, reason: 'nothing more can be sent');
    await drain(t);

    // Said as the chat opens, before anything is written.
    await openChat(t, conversation(c: {...chat(offers: 'no', ask: false), 'closed': 'This business erased your details from its records, so this conversation is closed.'}));
    expect(find.text('This business erased your details from its records, so this conversation is closed.'), findsOneWidget);
    expect(find.byType(EditableText), findsNothing);
    await drain(t);

    final blocked = conversation(c: chat(offers: 'no', ask: false, blockedYou: true));
    blocked.routes['POST /v1/me/chats/c1/typing'] = (_) => answer({'error': 'This business is not taking messages from you.', 'blocked': true}, 403);
    final d = await openChat(t, blocked);
    d.typing();
    await settle(t);
    expect(blocked.sent('POST', '/v1/me/chats/c1/typing'), isEmpty);
    expect(find.text('Mama’s Kitchen is not taking messages from you.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a message whose answer never came goes again with the same client id', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    var lost = true;
    api.routes['POST /v1/me/chats/c1/messages'] = (r) {
      if (lost) return answer({'error': 'Bad gateway'}, 502);
      final b = api.body(r);
      return answer({'id': 'm9', 'mine': true, 'kind': 'text', 'body': b['text'], 'read_at': null, 'created_at': '2026-11-16T10:29:00Z'}, 201);
    };
    await openChat(t, api);
    await t.enterText(find.byType(EditableText), 'Two packs please');
    await t.pump();
    await press(t, find.bySemanticsLabel('Send'));
    expect(find.text('Two packs please'), findsOneWidget, reason: 'still in the chat');
    expect(find.bySemanticsLabel(RegExp('^Not sent. ')), findsOneWidget);
    expect((t.widget(find.byType(EditableText)) as EditableText).controller.text, isEmpty);
    lost = false;
    await press(t, find.bySemanticsLabel('Retry'));
    expect(find.bySemanticsLabel(RegExp('^Not sent')), findsNothing);
    expect(find.text('Two packs please'), findsOneWidget);
    final sent = api.sent('POST', '/v1/me/chats/c1/messages');
    expect(sent, hasLength(2));
    expect(api.body(sent[0])['client_id'], api.body(sent[1])['client_id']);
    // Other words: a new id.
    await t.enterText(find.byType(EditableText), 'And a drink');
    await t.pump();
    await press(t, find.bySemanticsLabel('Send'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/messages').last)['client_id'], isNot(api.body(sent[0])['client_id']));
    await drain(t);
  });

  testWidgets('messages that could not go stay in the chat, all of them, and are there when it is opened again; Delete takes one away', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['POST /v1/me/chats/c1/messages'] = (_) => answer({'error': 'Bad gateway'}, 502);
    api.routes['POST /v1/me/chats/c1/files'] = (_) => answer({'error': 'Bad gateway'}, 502);
    final auth = api.auth();
    Future<MyChatData> open() async {
      final d = MyChatData(auth, 'c1', follow: false, now: () => at);
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MyChatScreen(key: UniqueKey(), data: d)));
      await settle(t);
      return d;
    }

    var d = await open();
    for (final words in ['Two packs please', 'And a drink']) {
      await t.enterText(find.byType(EditableText), words);
      await t.pump();
      await press(t, find.bySemanticsLabel('Send'));
    }
    await t.runAsync(() => d.send('', file: PickedFile(bytes: Uint8List.fromList(List.filled(64, 7)), name: 'list.pdf', type: 'application/pdf')));
    await settle(t);
    expect(d.messages!.where((x) => x.failed), hasLength(3));
    // Read again: they are not lost.
    await t.runAsync(d.refresh);
    await settle(t);
    expect(d.messages!.where((x) => x.failed), hasLength(3));

    d = await open();
    expect(d.messages!.where((x) => x.failed).map((x) => x.m.body), ['Two packs please', 'And a drink', '']);
    expect(find.text('And a drink'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Delete').first);
    d = await open();
    expect(d.messages!.where((x) => x.failed), hasLength(2));
    await drain(t);
  });

  testWidgets('a message sent while the chat was being read again stays, and an edit is not undone', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['POST /v1/me/chats/c1/messages'] = (r) => answer({'id': 'm9', 'mine': true, 'kind': 'text', 'body': api.body(r)['text'], 'read_at': null, 'created_at': '2026-11-16T10:29:00Z'}, 201);
    api.routes['PATCH /v1/me/chats/c1/messages/m1'] = (r) => {...messages.first, 'body': api.body(r)['text'], 'edits': 1, 'edited_at': '2026-11-16T10:29:00Z'};
    final d = await openChat(t, api);
    // The page is asked for first, and answers last, as it was then.
    late final Completer<void> slow;
    final page = api.routes['GET /v1/me/chats/c1/messages']!;
    api.routes['GET /v1/me/chats/c1/messages'] = (r) => slow.future.then((_) => page(r));
    await t.runAsync(() async {
      slow = Completer<void>();
      final read = d.refresh();
      await Future<void>.delayed(const Duration(milliseconds: 20));
      await d.send('Two packs please');
      expect(await d.editMessage(d.messages!.firstWhere((x) => x.id == 'm1').m, 'Hello, any jollof left?'), isNull);
      slow.complete();
      await read;
    });
    expect(d.messages!.map((x) => x.id), contains('m9'));
    expect(d.messages!.firstWhere((x) => x.id == 'm1').m.body, 'Hello, any jollof left?');
    await drain(t);
  });
}
