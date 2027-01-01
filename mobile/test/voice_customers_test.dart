// Customers and parents by voice on the phone (docs/spec/voice.md §35, V7
// B): the customer's own app shows the notice once, their voice note with
// Play and its words, the business's answer at once as a card (an order
// with Track it; what they owe with Pay) and the quiet line when it went to
// the business; the business's thread shows each voice note with Play, its
// words, how long it is kept or what was answered, and the cards *An order
// in their words* (Make the order, Change it) and *A promise to pay*
// (Record the promise, Reply); Settings › Voice › Customers' voice notes.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/attachments.dart' show VoicePlayer;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart';
import 'package:taskiem/chat/my_chat.dart' show MyChatData, MyChatScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_customers.dart';
import 'package:taskiem/voice/voice_settings.dart' show VoiceSettingsPage;

import 'guidelines.dart';
import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, openChat, phone, press, settle;
import 'support.dart' show chooseHeld, heldActions, loadFonts;

const _ngozi = '0b1c2d3e-0000-4000-8000-000000000001';

Map<String, dynamic> _customerChat(String name, String phone) => {
  'id': _ngozi, 'name': name, 'phone': phone, 'last': '', 'last_mine': false, 'last_at': '2026-12-07T10:20:00Z', 'unread': 0,
  'window_open': true, 'window_until': '2026-12-08T10:20:00Z', 'stopped': false, 'archived': false, 'owes_kobo': 0, 'open_invoices': 0,
};

/// A customer's voice note on WhatsApp, as GET …/messages has it (v7-shapes §1).
Map<String, dynamic> _voiceNote(String id, String words, {int seconds = 4, String answered = '', String? state, String at = '2026-12-07T10:10:00Z', Map<String, dynamic> more = const {}, bool playable = true}) => {
  'id': id, 'mine': false, 'kind': 'media', 'body': 'Voice note: $words', 'read_at': '2026-12-07T10:30:00Z', 'created_at': at,
  'voice': {
    'seconds': seconds, 'words': words, 'state': state ?? (answered.isNotEmpty ? 'answered' : 'to_business'),
    'kept_until': playable ? '2027-01-06T10:00:00Z' : null, 'playable': playable, 'answered': answered,
  },
  ...more,
};

final _order = {
  'draft_id': 'd9',
  'ready': true,
  'lines': [
    {'name': 'Jollof rice', 'qty': 2, 'price_kobo': 250000, 'product_id': 'p1'},
    {'name': 'Chapman', 'qty': 1, 'price_kobo': 150000, 'product_id': 'p2'},
  ],
  'delivery': 'Akoka',
  'total_kobo': 650000,
  // Required by the server's SuggestedOrder: the draft's version as shown.
  'version': 1,
};

final _plan = {
  'student_id': 's1',
  'student_name': 'Ada',
  'owed_kobo': 4500000,
  'parts': [
    {'amount_kobo': 2250000, 'on': '2026-12-11'},
    {'amount_kobo': 2250000, 'on': '2026-12-18'},
  ],
};

/// The business's thread with a customer, served.
Future<Api> _staff(WidgetTester t, {required Map<String, dynamic> chat, required List<Map<String, dynamic>> messages}) async {
  phone(t, 844);
  final api = Api();
  api.routes['GET /v1/customer-chats/$_ngozi'] = (_) => chat;
  api.routes['GET /v1/customer-chats/$_ngozi/messages'] = (_) => {'messages': messages, 'more': false};
  api.routes['GET /v1/customer-chats/$_ngozi/orders'] = (_) => {'orders': const [], 'zones': const [], 'pay_page': false, 'items': const []};
  api.routes['POST /v1/customer-chats/$_ngozi/read'] = (_) => answer({}, 204);
  final auth = api.auth(personal: false, permissions: const ['storefront.manage', 'order.handle', 'invoice.manage']);
  final chats = ChatsData(auth, now: () => DateTime.utc(2026, 12, 7, 11));
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(chats, _ngozi, follow: false))));
  await settle(t);
  return api;
}

void main() {
  setUpAll(loadFonts);

  test('what a message carries: the voice note, an order and a promise in their words, an answer', () {
    final p = VoiceParts.of(_voiceNote('m1', 'Send me two jollof and one chapman to Akoka', seconds: 6, more: {'suggested_order': _order}))!;
    expect(p.voice!.words, 'Send me two jollof and one chapman to Akoka');
    expect(p.voice!.seconds, 6);
    expect(p.voice!.playable, isTrue);
    expect(voiceDay(p.voice!.keptUntil!), '6 Jan');
    expect([for (final l in p.order!.lines) '${l.qty} × ${l.name}'], ['2 × Jollof rice', '1 × Chapman']);
    expect((p.order!.delivery, p.order!.totalKobo), ('Akoka', 650000));
    expect(p.json.keys, ['voice', 'suggested_order']);
    expect(p.order!.draftId, 'd9');
    expect(VoiceOrder.of({..._order, 'made': {'reference': 'R-1043', 'order_status': 'pending'}})!.made, 'R-1043');
    expect(VoicePlan.of({..._plan, 'made': {'plan_id': 'pl1'}})!.planId, 'pl1');
    expect(VoiceParts.of({'id': 't', 'body': 'Is my order ready?', 'answered': 'Your order R-1042 is ready'})!.answered, 'Your order R-1042 is ready', reason: 'a typed question answered');
    expect(answerRow('With Bola Stores'), (label: 'With', value: 'Bola Stores', figure: false));
    expect(answerRow('INV-0042 · 2 Dec ₦8,000'), (label: 'INV-0042 · 2 Dec', value: '₦8,000', figure: true));
    expect(answerRow('Ready for pickup'), (label: 'Ready for pickup', value: '', figure: false));
    expect(VoicePlan.of(_plan)!.days, [('Fri 11 Dec', 2250000), ('The week after', 2250000)]);
    expect(VoicePlan.of({..._plan, 'parts': [{'amount_kobo': 100000, 'on': '2026-12-11'}, {'amount_kobo': 100000, 'on': '2026-12-31'}]})!.days, [('Fri 11 Dec', 100000), ('Thu 31 Dec', 100000)]);
    expect(VoiceOrder.of({'lines': const []}), isNull, reason: 'nothing to order');
    expect(VoiceOrder.of({'lines': [{'name': 'Suya', 'qty': 3, 'price_kobo': 100000}]})!.totalKobo, 300000, reason: 'the total from its lines when not given');
    expect(VoiceParts.of({'id': 'x', 'body': 'Hello'}), isNull, reason: 'a plain message carries none');
    expect(VoiceAnswer.of({'type': 'pay'}), isNull, reason: 'only an answer card');
    expect(VoiceAnswer.of({'type': 'answer', 'status': 'owed'})!.owed, isTrue);
    expect(VoiceParts.ofPage({'messages': [_voiceNote('a', 'hi'), {'id': 'b', 'body': 'x'}]}).keys, ['a']);
    expect(customerVoiceNotice(30, 'Mama Put'), 'Voice notes you send are kept 30 days so Mama Put can play them back.');
    expect(VoiceNote.of({'seconds': 5, 'words': '', 'state': 'not_worded', 'playable': true})!.unworded, isTrue);
    expect(VoiceNote.of({'seconds': 5, 'words': '', 'state': 'reading'})!.reading, isTrue);
  });

  testWidgets('the business: Play, the words, kept to 6 Jan; an order in their words made with a tap; answered at once', (t) async {
    final api = await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      _voiceNote('m1', 'Send me two jollof and one chapman to Akoka', seconds: 6, more: {'suggested_order': _order}),
      _voiceNote('m2', 'Is my order ready?', seconds: 3, at: '2026-12-07T10:20:00Z', answered: 'on its way with Bayo'),
    ]);
    expect(find.text('“Send me two jollof and one chapman to Akoka”'), findsOneWidget);
    expect(find.text('Voice note · kept to 6 Jan'), findsOneWidget);
    expect(find.text('An order in their words'), findsOneWidget);
    expect(find.text('2 × Jollof rice'), findsOneWidget);
    expect(find.text('Delivery to Akoka'), findsOneWidget);
    expect(find.text('₦6,500'), findsOneWidget, reason: 'the total');
    expect(find.text('“Is my order ready?”'), findsOneWidget);
    expect(find.text('Answered at once: on its way with Bayo'), findsOneWidget);
    expect(find.byType(VoicePlayer), findsNWidgets(2));
    expect(find.text('0:06'), findsOneWidget, reason: 'how long, before it is played');
    expect(find.text('Voice note: Send me two jollof and one chapman to Akoka', findRichText: true), findsNothing, reason: 'the words once, in quotes');
    await looks(t, 'customer-voice-order');
    await expectPressable(t);

    // Nothing is ordered until Make the order is tapped.
    expect(api.calls.where((c) => c.method == 'POST' && c.url.path.contains('make_order')), isEmpty);
    api.routes['POST /v1/customer-chats/$_ngozi/messages/m1/make_order'] = (_) => {'order': {'id': 'd9', 'reference': 'OR-5K2Q', 'order_status': 'pending', 'status': 'confirmed'}, 'told': true};
    api.routes['GET /v1/customer-chats/$_ngozi/messages'] = (_) => {
      'messages': [
        _voiceNote('m1', 'Send me two jollof and one chapman to Akoka', seconds: 6, more: {'suggested_order': {..._order, 'made': {'reference': 'OR-5K2Q', 'order_status': 'pending'}}}),
      ],
      'more': false,
    };
    await press(t, find.text('Make the order'));
    expect(api.sent('POST', '/v1/customer-chats/$_ngozi/messages/m1/make_order'), hasLength(1));
    expect(find.text('Order made: OR-5K2Q'), findsWidgets);
    expect(find.text('Make the order'), findsNothing, reason: 'made once');
    expect(find.text('2 × Jollof rice'), findsOneWidget);
    expect(find.text('Order made: OR-5K2Q'), findsWidgets, reason: 'on its slip (and in the toast)');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Change it fills the order form above the box with the lines and where it goes; nothing is ordered', (t) async {
    final api = await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      _voiceNote('m1', 'Send me two jollof, one chapman and a moi moi to Akoka', more: {
        'suggested_order': {
          ..._order,
          'draft_id': '',
          'lines': [...(_order['lines']! as List), {'name': 'Moi moi', 'qty': 1, 'price_kobo': 0, 'product_id': ''}],
        },
      }),
    ]);
    var version = 1;
    api.routes['POST /v1/customer-chats/$_ngozi/orders'] = (_) => answer({'id': 'd1', 'version': version, 'status': 'open'}, 201);
    api.routes['PUT /v1/order-drafts/d1'] = (_) => {'id': 'd1', 'version': ++version, 'status': 'open'};
    await press(t, find.bySemanticsLabel('Change the order'));
    expect(api.sent('POST', '/v1/customer-chats/$_ngozi/orders'), hasLength(1));
    final puts = [for (final r in api.sent('PUT', '/v1/order-drafts/d1')) api.body(r)];
    expect(puts, [
      {'version': 1, 'op': 'add', 'item_id': 'p1', 'quantity': 2},
      {'version': 2, 'op': 'add', 'item_id': 'p2', 'quantity': 1},
      {'version': 3, 'op': 'details', 'fulfilment': 'delivery', 'address': 'Akoka', 'note': 'Also asked for: 1 × Moi moi'},
    ]);
    expect(api.calls.where((c) => c.url.path.contains('make_order') || c.url.path.endsWith('/confirm')), isEmpty);
    expect(api.sent('GET', '/v1/customer-chats/$_ngozi/orders').length, greaterThan(1), reason: 'the form read again');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Change it on an order read into a draft: the form above the box read again, nothing new started', (t) async {
    final api = await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      _voiceNote('m1', 'Send me two jollof and one chapman to Akoka', more: {'suggested_order': {..._order, 'ready': false}}),
    ]);
    expect(find.text('Make the order'), findsNothing, reason: 'a line waits on a question');
    expect(find.text('A line waits on a question: change it first'), findsOneWidget);
    final reads = api.sent('GET', '/v1/customer-chats/$_ngozi/orders').length;
    await press(t, find.bySemanticsLabel('Change the order'));
    expect(api.sent('POST', '/v1/customer-chats/$_ngozi/orders'), isEmpty);
    expect(api.sent('GET', '/v1/customer-chats/$_ngozi/orders').length, reads + 1);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('over the month’s minutes: kept, not put in words; a typed question answered; one gone has no Play; deleted when asked', (t) async {
    final api = await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      {..._voiceNote('m1', '', state: 'not_worded'), 'body': 'Voice note'},
      _voiceNote('m4', '', state: 'to_business', seconds: 3, at: '2026-12-07T10:19:00Z'),
      _voiceNote('m2', 'Abeg call me', seconds: 2, at: '2026-12-07T10:20:00Z', playable: false),
      {'id': 'm3', 'mine': false, 'kind': 'text', 'body': 'Where is my order?', 'answered': 'Your order R-1042 is on its way', 'read_at': null, 'created_at': '2026-12-07T10:25:00Z'},
    ]);
    expect(find.text('Voice note · kept to 6 Jan · not put in words: this month’s voice minutes are used up'), findsOneWidget);
    expect(find.text('Voice note · kept to 6 Jan · it could not be put in words, so play it'), findsOneWidget);
    expect(VoiceNote.of({'seconds': 75, 'words': '', 'state': 'not_worded', 'too_long': true})!.tooLong, isTrue);
    expect(find.byType(VoicePlayer), findsNWidgets(2));
    expect(find.text('Voice note · 0:02'), findsOneWidget);
    expect(find.text('Voice note · not kept'), findsOneWidget);
    expect(find.text('Answered at once: Your order R-1042 is on its way'), findsOneWidget);
    api.routes['DELETE /v1/customer-chats/$_ngozi/messages/m1/voice'] = (_) => answer({}, 204);
    await t.longPress(find.text('Voice note · kept to 6 Jan · not put in words: this month’s voice minutes are used up'));
    await t.pumpAndSettle();
    expect(heldActions(t), contains('Delete the recording'));
    await chooseHeld(t, 'Delete the recording');
    await t.pumpAndSettle();
    expect(find.text('Delete the recording?'), findsOneWidget);
    await press(t, find.text('Delete recording'));
    expect(api.sent('DELETE', '/v1/customer-chats/$_ngozi/messages/m1/voice'), hasLength(1));
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('the bursar: answered at once, a promise to pay in their words recorded with a tap; Reply to the box', (t) async {
    final api = await _staff(t, chat: _customerChat('Mrs Okafor', '+2348037770202'), messages: [
      _voiceNote('m1', 'Good morning, how much I still owe for Ada?', answered: '₦45,000, due 15 Dec'),
      _voiceNote('m2', 'I go pay half Friday, the rest next week', seconds: 6, at: '2026-12-07T10:20:00Z', more: {'suggested_plan': _plan}),
    ]);
    expect(find.text('Answered at once: ₦45,000, due 15 Dec'), findsOneWidget);
    expect(find.text('A promise to pay, in their words'), findsOneWidget);
    expect(find.text('For Ada'), findsOneWidget);
    expect(find.text('Fri 11 Dec'), findsOneWidget);
    expect(find.text('The week after'), findsOneWidget);
    expect(find.text('₦22,500'), findsNWidgets(2));
    await looks(t, 'customer-voice-promise');
    expect(api.calls.where((c) => c.url.path.contains('record_plan')), isEmpty);
    api.routes['POST /v1/customer-chats/$_ngozi/messages/m2/record_plan'] = (_) => {'plan': {'id': 'pl1'}, 'sent': const {}};
    await press(t, find.text('Record the promise'));
    expect(api.sent('POST', '/v1/customer-chats/$_ngozi/messages/m2/record_plan'), hasLength(1));
    expect(find.text('Promise recorded as a payment plan'), findsWidgets);
    await press(t, find.bySemanticsLabel('Reply to them'));
    final box = t.widget<EditableText>(find.byType(EditableText));
    expect(box.focusNode.hasFocus, isTrue);
    await t.pump(const Duration(seconds: 5));
  });

  // V7-4: Make the order sends the draft's version shown; changed since,
  // the server's words are said and the thread read again.
  testWidgets('Make the order sends the version shown; a draft changed since says so and reads the thread again', (t) async {
    final api = await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      _voiceNote('m1', 'Send me two jollof and one chapman to Akoka', seconds: 6, more: {'suggested_order': {..._order, 'version': 3}}),
    ]);
    api.routes['POST /v1/customer-chats/$_ngozi/messages/m1/make_order'] = (_) => answer({'error': 'draft_changed', 'message': 'Someone changed this order since: look at it again.'}, 409);
    final reads = api.sent('GET', '/v1/customer-chats/$_ngozi/messages').length;
    await press(t, find.text('Make the order'));
    expect(api.body(api.sent('POST', '/v1/customer-chats/$_ngozi/messages/m1/make_order').single), {'version': 3});
    expect(find.text('Someone changed this order since: look at it again.'), findsWidgets);
    expect(api.sent('GET', '/v1/customer-chats/$_ngozi/messages').length, greaterThan(reads), reason: 'read again');
    await t.pump(const Duration(seconds: 5));
  });

  // V7 gaps: kept as the server says now; the customer's own deletion said.
  testWidgets('Make the order of a pickup, at a business with two pickup places: which shop first, sent with it; put away, nothing made', (t) async {
    final api = await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      _voiceNote('m1', 'I will pick up two jollof and one chapman', seconds: 6, more: {'suggested_order': {..._order, 'delivery': '', 'version': 3}}),
    ]);
    api.routes['GET /v1/customer-chats/$_ngozi/orders'] = (_) => {
      'orders': [
        {'id': 'd9', 'status': 'open', 'fulfilment': 'pickup', 'message_id': 'm1'},
      ],
      'pickup_places': [
        {'id': 'p1', 'name': 'Lekki shop', 'address': '4 Admiralty Way'},
        {'id': 'p2', 'name': 'Ikeja branch', 'address': '12 Allen Avenue'},
      ],
      'zones': <Object>[],
      'pay_page': false,
      'items': <Object>[],
    };
    api.routes['POST /v1/customer-chats/$_ngozi/messages/m1/make_order'] = (_) => {'order': {'id': 'd9', 'reference': 'OR-5K2Q', 'status': 'confirmed'}, 'told': true};
    // Put away: nothing made.
    await press(t, find.text('Make the order'));
    expect(find.text('Pick up from'), findsOneWidget);
    await t.tapAt(const Offset(195, 40));
    await settle(t);
    expect(api.sent('POST', '/v1/customer-chats/$_ngozi/messages/m1/make_order'), isEmpty);
    // Chosen: sent with it.
    await press(t, find.text('Make the order'));
    await press(t, find.text('Ikeja branch'));
    expect(api.body(api.sent('POST', '/v1/customer-chats/$_ngozi/messages/m1/make_order').single), {'version': 3, 'pickup_place_id': 'p2'});
    expect(find.text('Order made: OR-5K2Q'), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('kept as the server sends it: gone is not kept, no Play; deleted by the customer said so', (t) async {
    await _staff(t, chat: _customerChat('Ngozi', '+2348035550101'), messages: [
      _voiceNote('m1', 'Abeg call me', seconds: 2, more: {'attachment': {'kind': 'voice', 'size': 4200, 'type': 'audio/ogg', 'name': 'voice.ogg'}}, playable: false),
      {..._voiceNote('m2', 'Is my order ready?', at: '2026-12-07T10:20:00Z', playable: false), 'voice': {'seconds': 3, 'words': 'Is my order ready?', 'state': 'to_business', 'kept_until': null, 'playable': false, 'answered': '', 'deleted_by': 'customer'}},
    ]);
    expect(find.text('Voice note · not kept'), findsOneWidget);
    expect(find.text('Voice note · recording deleted by the customer'), findsOneWidget);
    expect(find.byType(VoicePlayer), findsNothing, reason: 'not kept: no Play, even with its own file');
    await looks(t, 'customer-voice-deleted');
    await t.pump(const Duration(seconds: 5));
  });

  group('the customer’s own app', () {
    Api door(List<Map<String, dynamic>> messages, {String name = 'Mama Put', String? notice}) {
      final api = Api();
      api.routes['GET /v1/me/chats/c1'] = (_) => {...chat(name: name, offers: 'no', ask: false), 'voice_notice': ?notice};
      api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': messages, 'more': false};
      api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
      return api;
    }

    // Your voice note, as GET /v1/me/chats/{id}/messages has it (v7-shapes §2).
    Map<String, dynamic> mine(String id, String words, {int seconds = 3, String answered = '', String quiet = '', String at = '2026-11-16T09:01:00Z'}) => {
      'id': id, 'mine': true, 'kind': 'media', 'body': 'Voice note', 'read_at': '2026-11-16T09:02:00Z', 'created_at': at,
      'attachment': {'kind': 'voice', 'size': 4200, 'type': 'audio/ogg', 'name': 'voice.ogg'},
      'voice': {
        'seconds': seconds, 'words': words, 'state': answered.isNotEmpty ? 'answered' : (quiet.isNotEmpty ? 'to_business' : 'reading'),
        'kept_until': '2026-12-16T09:01:00Z', 'playable': true, 'answered': answered, 'quiet': quiet,
      },
    };

    // The business's answer at once: a card of type answer.
    Map<String, dynamic> answerCard(String id, Map<String, dynamic> card, {String at = '2026-11-16T09:01:05Z'}) => {
      'id': id, 'mine': false, 'kind': 'card', 'body': card['title'], 'read_at': null, 'created_at': at, 'sender_name': 'Mama Put',
      'card': {'type': 'answer', ...card},
    };

    testWidgets('the notice once, your voice note with its words, the order answered at once with Track it', (t) async {
      phone(t, 844);
      final api = door(notice: 'Voice notes you send are kept 30 days so Mama Put can play them back.', [
        mine('m1', 'Is my order ready?', answered: 'Your order OR-5K2Q is on its way'),
        answerCard('m2', {
          'title': 'OR-5K2Q · on its way',
          'lines': ['With Bayo, picked up 11:20', 'To Akoka, Yaba', 'Total ₦6,500 · paid ₦6,500'],
          'status': 'dispatched', 'total_kobo': 650000, 'url': 'https://taskiem.ng/o/OR-5K2Q', 'label': 'Track it',
        }),
        {'id': 'm3', 'mine': true, 'kind': 'text', 'body': 'Thank you', 'read_at': null, 'created_at': '2026-11-16T09:02:00Z'},
        mine('m4', 'And the drinks?', at: '2026-11-16T09:03:00Z'),
      ]);
      await openChat(t, api);
      expect(find.text('Voice notes you send are kept 30 days so Mama Put can play them back.'), findsOneWidget, reason: 'once, over the first voice note');
      expect(find.text('“Is my order ready?”'), findsOneWidget);
      expect(find.byType(VoicePlayer), findsNWidgets(2));
      expect(find.text('Order · OR-5K2Q'), findsOneWidget);
      expect(find.text('On its way'), findsOneWidget);
      expect(find.text('Bayo, picked up 11:20'), findsOneWidget);
      expect(find.text('Akoka, Yaba'), findsOneWidget);
      expect(find.text('₦6,500 · paid ₦6,500'), findsOneWidget);
      expect(find.text('Track it'), findsOneWidget);
      expect(find.text('Answered at once, from your order'), findsOneWidget);
      expect(find.text('Putting it in words…'), findsOneWidget, reason: 'one still being read');
      expect(find.textContaining('they answer this one themselves'), findsNothing);
      expect(find.textContaining('Answered at once:'), findsNothing, reason: 'the staff’s line is not the customer’s');
      await looks(t, 'door-voice-order');
      await expectPressable(t);
    });

    testWidgets('what you owe with Pay; a note for the business: the quiet line; your recording deleted', (t) async {
      phone(t, 844);
      final api = door(name: 'Ada Stores', [
        mine('m1', 'How much I owe una?', seconds: 2, answered: 'You owe ₦12,500'),
        answerCard('m2', {
          'title': 'You owe Ada Stores ₦12,500',
          'lines': ['INV-0042 · 2 Nov ₦8,000', 'INV-0047 · 5 Nov ₦4,500'],
          'status': 'owed', 'total_kobo': 1250000, 'url': 'https://taskiem.ng/pay/x', 'label': 'Pay ₦12,500',
        }),
        mine('m3', 'Abeg I go pay Friday', seconds: 5, quiet: 'Sent to Ada Stores: they answer this one themselves.', at: '2026-11-16T09:03:00Z'),
      ]);
      await openChat(t, api);
      expect(find.text('You owe Ada Stores'), findsOneWidget);
      expect(find.text('₦12,500'), findsOneWidget);
      expect(find.text('INV-0042 · 2 Nov'), findsOneWidget);
      expect(find.text('₦8,000'), findsOneWidget);
      expect(find.text('INV-0047 · 5 Nov'), findsOneWidget);
      expect(find.text('Pay ₦12,500'), findsOneWidget);
      expect(find.text('Answered at once, from your invoices'), findsOneWidget);
      expect(find.text('“Abeg I go pay Friday”'), findsOneWidget);
      expect(find.text('Sent to Ada Stores: they answer this one themselves.'), findsOneWidget);
      expect(find.text('Not a question about your orders or invoices'), findsOneWidget);
      await looks(t, 'door-voice-owed');
      api.routes['DELETE /v1/me/chats/c1/messages/m3/voice'] = (_) => answer({}, 204);
      await t.longPress(find.text('“Abeg I go pay Friday”'));
      await t.pumpAndSettle();
      expect(heldActions(t), contains('Delete the recording'));
      await chooseHeld(t, 'Delete the recording');
      await t.pumpAndSettle();
      expect(find.text('Delete the recording?'), findsOneWidget);
      await press(t, find.text('Delete recording'));
      expect(api.sent('DELETE', '/v1/me/chats/c1/messages/m3/voice'), hasLength(1));
      await t.pump(const Duration(seconds: 5));
    });

    testWidgets('large text cuts nothing off: the answers, the quiet line, the settings page', (t) async {
      final api = door(name: 'Ada Stores', [
        mine('m1', 'How much I owe una?', seconds: 2, answered: 'You owe ₦12,500'),
        answerCard('m2', {'title': 'You owe Ada Stores ₦1,250,000,000', 'lines': ['INV-0042 · 2 Nov ₦1,250,000,000'], 'status': 'owed', 'total_kobo': 125000000000, 'url': 'https://taskiem.ng/pay/x', 'label': 'Pay ₦1,250,000,000'}),
        answerCard('m3', {'title': 'Order OR-5K2Q · Ready', 'lines': ['With Bayo, picked up 11:20', 'To 14 Herbert Macaulay Way, Akoka, Yaba', 'Total ₦6,500 · paid ₦0'], 'status': 'ready', 'total_kobo': 650000}, at: '2026-11-16T09:01:06Z'),
        mine('m4', 'Abeg I go pay Friday', quiet: 'Sent to Ada Stores: they answer this one themselves.', at: '2026-11-16T09:03:00Z'),
      ]);
      final d = MyChatData(api.auth(), 'c1', follow: false, now: () => DateTime.utc(2026, 11, 16, 10));
      await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: MyChatScreen(data: d)), drive: settle);
      await t.pumpWidget(const SizedBox());
      final s = Api();
      await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: CustomerVoicePage(auth: s.auth(personal: false), settings: const {'on': true, 'customers': {'answer_at_once': true, 'keep_days': 365}})));
    });
  });

  test('what was answered, in short: never its private link', () {
    expect(answeredShort('Your order AD-78HN2Q is on its way. See where it is: https://shops.test/o/abc?k=secret'), 'Your order AD-78HN2Q is on its way');
    expect(answeredShort('Your order is ready: https://shops.test/o/abc'), 'Your order is ready');
    expect(answeredShort('₦45,000, due 15 Dec'), '₦45,000, due 15 Dec');
  });

  testWidgets('voice off: their own questions show as they are, and may be turned off', (t) async {
    phone(t, 844);
    final api = Api();
    var settings = <String, dynamic>{'on': false, 'available': true, 'customers': {'answer_at_once': true, 'keep_days': 30}};
    api.routes['GET /v1/voice/settings'] = (_) => settings;
    api.routes['PUT /v1/voice/settings'] = (r) => settings = {...settings, 'customers': {...settings['customers'] as Map, ...(jsonDecode(r.body) as Map)['customers'] as Map}};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerVoicePage(auth: api.auth(personal: false, permissions: const ['member.manage']))));
    await settle(t);
    expect(find.textContaining('the questions they type are still answered while this is on'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Answer their own questions at once'));
    expect(api.body(api.sent('PUT', '/v1/voice/settings').single), {'customers': {'answer_at_once': false}});
  });

  testWidgets('Settings › Voice › Customers’ voice notes: kept 30 days, the notice, their own questions answered at once', (t) async {
    phone(t, 844);
    final api = Api();
    var settings = <String, dynamic>{
      'on': true, 'available': true, 'at_once': true, 'keep_days': 30, 'big_figure_learnt_kobo': 5000000,
      'customers': {'answer_at_once': true, 'keep_days': 30},
    };
    api.routes['GET /v1/voice/settings'] = (_) => settings;
    api.routes['PUT /v1/voice/settings'] = (r) {
      final c = (jsonDecode(r.body) as Map)['customers'] as Map;
      // As the server: the voice keeping time moves with it.
      settings = {...settings, 'customers': {...settings['customers'] as Map, ...c}};
      return settings;
    };
    final auth = api.auth(personal: false, permissions: const ['member.manage']);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: VoiceSettingsPage(auth: auth)));
    await settle(t);
    await t.scrollUntilVisible(find.text('Customers’ voice notes'), 200, scrollable: find.byType(Scrollable).first);
    expect(find.text('Kept to play back · answers at once'), findsOneWidget);
    await press(t, find.text('Customers’ voice notes'));
    expect(find.byType(CustomerVoicePage), findsOneWidget);
    expect(find.text('Kept to play back'), findsOneWidget);
    expect(find.text('30 days'), findsOneWidget);
    expect(find.text('Voice notes you send are kept 30 days so we can play them back.'), findsOneWidget);
    expect(find.text('Their own questions'), findsOneWidget);
    expect(find.text('Everything else'), findsOneWidget);
    expect(find.textContaining('Comes to you, in words, with Play. On your WhatsApp number,'), findsOneWidget);
    expect(find.text('In this month’s voice minutes'), findsOneWidget);
    await looks(t, 'voice-customers-settings');
    await expectPressable(t);
    await press(t, find.bySemanticsLabel('Answer their own questions at once'));
    final puts = api.sent('PUT', '/v1/voice/settings');
    expect(puts, hasLength(1));
    expect(api.body(puts.single), {'customers': {'answer_at_once': false}});
    await press(t, find.text('Kept to play back'));
    await press(t, find.text('90 days').last);
    expect(api.body(api.sent('PUT', '/v1/voice/settings').last), {'customers': {'keep_days': 90}});
    expect(find.text('Voice notes you send are kept 90 days so we can play them back.'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Back to voice').first);
    expect(find.text('Kept to play back · all come to you'), findsOneWidget);
  });

  testWidgets('one who does not manage the business sees it, and cannot change it', (t) async {
    phone(t, 844);
    final api = Api();
    api.routes['GET /v1/voice/settings'] = (_) => {'on': true, 'keep_days': 90, 'customers': {'answer_at_once': true, 'keep_days': 90}};
    await t.pumpWidget(TaskiemApp(mode: TkMode.dark, home: CustomerVoicePage(auth: api.auth(personal: false))));
    await settle(t);
    expect(find.text('90 days'), findsOneWidget);
    expect(find.text('On'), findsOneWidget);
    await press(t, find.text('Their own questions'));
    expect(api.sent('PUT', '/v1/voice/settings'), isEmpty);
  });
}
