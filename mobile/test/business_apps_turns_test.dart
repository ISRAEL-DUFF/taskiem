// Business apps, a two-way line (docs/spec/business-apps.md §9.4, §10.3;
// lib/chat/biz_app_turns.dart, lock_pin.dart): one more thing a company asks,
// its own PIN, an answer that comes later, and an account brought.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/biz_app_turns.dart';
import 'package:taskiem/chat/biz_apps_page.dart';
import 'package:taskiem/chat/lock_pin.dart';
import 'package:taskiem/chat/pin_pad.dart';
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/kit/slip.dart' show TkSlipDone;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/sign_in.dart' show CodeBoxes;
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show Api, drain, phone, press, settle;
import 'support.dart' show loadFonts;

final _at = DateTime.parse('2026-12-29T15:00:00+01:00');
Finder _says(String s) => find.textContaining(s, findRichText: true);

// A company's public key, made for this test.
const _key = {'kty': 'EC', 'crv': 'P-256', 'x': '9shqzhdB9F86gaVZzV8f86vkm8syNS3YLmSMFTSdq1E', 'y': 'kV2tSYlz1qX8Tk-my5FrmNbQpgAu16rTfrLR4xcpIGE'};

Map<String, dynamic> _pin([Map<String, dynamic> more = const {}]) => {
  'for': 'Withdraw ₦5,000',
  'pairs': [{'label': 'From', 'value': 'Everyday, at Gorro'}],
  'digits': 4,
  'key': _key,
  'key_id': 'k1',
  'request': 'req_1_3',
  'forgot': {'command': 'forgot'},
  ...more,
};
final _asks = {
  'text': 'Which savings?',
  'name': 'from',
  'choices': [
    {'value': 'sv_1', 'label': 'Rent', 'sub': '₦40,000 · Locked until 1 June', 'note': '₦50 fee'},
    {'value': 'sv_2', 'label': 'Everyday', 'sub': '₦10,000 · Any time', 'note': 'Free'},
  ],
};
final _code = {
  'sent_to': 't•••@gmail.com',
  'digits': 6,
  'pairs': [{'label': 'Account', 'value': 'GR••• 4471'}, {'label': 'Name', 'value': 'Tunde B.'}],
};

/// The server: its conversation, and what each step answers.
class _World {
  _World() {
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {'messages': [for (final (i, c) in cards.indexed) _row(i, c)]};
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['GET /v1/me/apps'] = (_) => {'apps': [app]};
    api.routes['GET /v1/me/apps/gorro'] = (_) => {'app': app};
  }
  final api = Api();
  final cards = <Map<String, dynamic>>[];
  final app = <String, dynamic>{'handle': 'gorro', 'name': 'Gorro', 'about': 'Save', 'colour': 'purple', 'company': 'Gorro Technologies Ltd', 'checked_at': '2026-12-20T09:00:00Z', 'status': 'live', 'added': true, 'accounts': true, 'help': {'phone': '+2348031234567'}};

  static Map<String, dynamic> _row(int i, Map<String, dynamic> c) => {'id': 'r$i', 'channel': 'web', 'inbound': false, 'kind': 'app', 'text': jsonEncode(c), 'created_at': DateTime.parse('2026-12-29T13:00:00Z').add(Duration(minutes: i)).toIso8601String()};

  Map<String, dynamic> card(String view, [Map<String, dynamic> more = const {}]) => {'v': 1, 'view': view, 'handle': 'gorro', 'name': 'Gorro', 'colour': 'purple', 'command': 'withdraw', 'title': 'Withdraw', 'request': 'q1', 'state': 'needs', ...more};

  /// [path] answers [next], and the card before it is over.
  void on(String path, String was, Map<String, dynamic> Function() next) => api.routes['POST $path'] = (_) {
    if (cards.isNotEmpty) cards.last['state'] = was;
    cards.add(next());
    return {'messages': [_row(cards.length - 1, cards.last)]};
  };

  Future<void> open(WidgetTester t) async {
    phone(t, 844);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)));
    await settle(t);
  }
}

/// The app's own number pad.
Future<void> _type(WidgetTester t, String pin) async {
  for (final d in pin.split('')) {
    await t.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.text(d)));
    await t.pump(const Duration(milliseconds: 60));
  }
  await t.pump(const Duration(milliseconds: 100));
  await settle(t);
}

void main() {
  setUpAll(loadFonts);

  test('a PIN is locked for one request, as the server asks for it, and is not in what is sent', () {
    final a = lockPin('4821', key: _key, keyId: 'k1', request: 'req_1_3');
    expect(a, matches(RegExp(r'^[\w-]+\.\.[\w-]{16}\.[\w-]+\.[\w-]{22}$')));
    final head = jsonDecode(utf8.decode(base64Url.decode(base64Url.normalize(a.split('.').first)))) as Map;
    expect((head['alg'], head['enc'], head['kid'], utf8.decode(base64Url.decode(base64Url.normalize(head['apv'] as String)))), ('ECDH-ES', 'A256GCM', 'k1', 'req_1_3'));
    expect(lockPin('4821', key: _key, keyId: 'k1', request: 'req_1_3'), isNot(a));
    expect(() => lockPin('4821', key: {..._key, 'y': _key['x']}, keyId: 'k1', request: 'r'), throwsFormatException);
  });

  testWidgets('a choice, a yes, the company’s own PIN wrong once, then an answer that comes later', (t) async {
    final w = _World();
    w.cards.add(w.card('ask', {'ask': _asks}));
    w.on('/v1/me/app-requests/q1/answer', 'answered', () => w.card('confirm', {'state': 'asking', 'pairs': [{'label': 'How much', 'value': '₦5,000'}, {'label': 'Which savings?', 'value': 'Everyday'}]}));
    w.on('/v1/me/app-requests/q1/confirm', 'working', () => w.card('pin', {'pin': _pin()}));
    var tries = 0;
    w.on('/v1/me/app-requests/q1/pin', 'answered', () => tries++ == 0 ? w.card('pin', {'pin': _pin({'request': 'req_1_4', 'wrong': true, 'tries_left': 2})}) : w.card('waiting', {'state': 'waiting', 'until': '2026-12-29T14:20:00Z', 'note': 'Sending it to your bank. You can leave this chat.', 'stop': 'Stop it'}));
    w.api.routes['POST /v1/me/app-requests/q1/cancel'] = (_) {
      w.cards.last['state'] = 'cancelled';
      return http.Response('', 204);
    };
    await w.open(t);
    await looks(t, 'app-ask');
    await expectPressable(t);
    await press(t, find.text('Everyday'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/app-requests/q1/answer').single), {'value': 'sv_2'});
    await press(t, find.text('Yes').last);
    expect(find.byType(PinPadSheet), findsOneWidget);
    expect(find.text('Not your Taskiem PIN'), findsOneWidget);
    await looks(t, 'app-pin');
    await _type(t, '4821');
    expect(_says('Gorro says that is not it. 2 tries left.'), findsOneWidget);
    await _type(t, '4822');
    expect(find.byType(PinPadSheet), findsNothing);
    final sent = [for (final r in w.api.sent('POST', '/v1/me/app-requests/q1/pin')) w.api.body(r)['pin'] as String];
    expect(sent, everyElement(matches(RegExp(r'^[\w-]+\.\.'))));
    expect(sent, hasLength(2));
    expect(_says('Sending it to your bank. You can leave this chat.'), findsOneWidget);
    expect(w.api.sent('POST', '/v1/me/app-requests/q1/cancel'), isEmpty);
    // What is over is a thin line each, no card of its own.
    expect([for (final x in t.widgetList<TkSlipDone>(find.byType(TkSlipDone))) x.what], ['Which savings? Everyday', 'You entered your PIN', 'You tried your PIN again']);
    await looks(t, 'app-wait');
    await press(t, find.text('Stop it'));
    expect(_says('You stopped this'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the PIN put away is a no; one forgotten asks the company’s command', (t) async {
    final w = _World();
    w.cards.add(w.card('pin', {'pin': _pin()}));
    var left = 0;
    w.api.routes['POST /v1/me/app-requests/q1/cancel'] = (_) {
      left++;
      w.cards.first['state'] = 'cancelled';
      return http.Response('', 204);
    };
    w.on('/v1/me/apps/gorro/commands/forgot', 'cancelled', () => w.card('answer', {'answer': {'type': 'text', 'text': 'We sent you an email.'}}));
    await w.open(t);
    await press(t, find.text('Enter it'));
    await press(t, find.text('Forgot your Gorro PIN?'));
    expect(left, 1);
    expect(_says('We sent you an email.'), findsOneWidget);
    expect(_says('You left this. Nothing was done.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('something typed is asked on a sheet', (t) async {
    final w = _World();
    w.cards.add(w.card('ask', {'ask': {'text': 'How much is the least you need?', 'name': 'least', 'form': {'type': 'object', 'properties': {'least': {'type': 'integer', 'title': 'Amount'}}, 'required': ['least']}}}));
    w.on('/v1/me/app-requests/q1/answer', 'answered', () => w.card('answer', {'state': '', 'answer': {'type': 'text', 'text': 'Thank you.'}}));
    await w.open(t);
    await press(t, find.text('Answer'));
    expect(find.byType(AppAskSheet), findsOneWidget);
    await t.enterText(find.descendant(of: find.byType(AppAskSheet), matching: find.byType(EditableText)), '4000');
    await settle(t);
    await looks(t, 'app-ask-typed');
    await press(t, find.text('Go on'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/app-requests/q1/answer').single), {'value': 4000});
    expect(_says('Thank you.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a yes or no asked on a sheet is chosen first, and no is an answer', (t) async {
    final w = _World();
    w.cards.add(w.card('ask', {'ask': {'text': 'May we call you?', 'name': 'call', 'form': {'type': 'object', 'properties': {'call': {'type': 'boolean', 'title': 'Call me'}}, 'required': ['call']}}}));
    w.on('/v1/me/app-requests/q1/answer', 'answered', () => w.card('answer', {'state': '', 'answer': {'type': 'text', 'text': 'Thank you.'}}));
    await w.open(t);
    await press(t, find.text('Answer'));
    await press(t, find.text('Go on'));
    expect(w.api.sent('POST', '/v1/me/app-requests/q1/answer'), isEmpty);
    await press(t, find.descendant(of: find.byType(AppAskSheet), matching: find.text('No')));
    await press(t, find.text('Go on'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/app-requests/q1/answer').single), {'value': false});
    await drain(t);
  });

  testWidgets('an account they have is brought with the company’s code, from the chat', (t) async {
    final w = _World();
    w.cards.add(w.card('link'));
    w.on('/v1/me/apps/gorro/link', 'done', () => w.card('code', {'title': 'Your account', 'request': 'l1', 'code': _code}));
    var tries = 0;
    w.on('/v1/me/app-requests/l1/code', 'done', () => tries++ == 0 ? w.card('code', {'title': 'Your account', 'request': 'l1', 'code': {..._code, 'wrong': true, 'tries_left': 1}}) : w.card('answer', {'answer': {'type': 'text', 'text': 'Your Gorro account is here.'}}));
    await w.open(t);
    await press(t, find.text('Bring my account'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/apps/gorro/link').single), {'request': 'q1'});
    expect(find.byType(AppCodeSheet), findsOneWidget);
    final box = find.descendant(of: find.byType(CodeBoxes), matching: find.byType(EditableText));
    await t.enterText(box, '4917');
    await settle(t);
    await looks(t, 'app-code');
    await t.enterText(box, '491730');
    await settle(t);
    await press(t, find.text('Bring it here'));
    expect(_says('Gorro says that is not it. 1 try left.'), findsOneWidget);
    await t.enterText(box, '491735');
    await settle(t);
    await press(t, find.text('Bring it here'));
    expect(find.byType(AppCodeSheet), findsNothing);
    expect(_says('Your Gorro account is here.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a message the company started: its buttons, its yes, and muted', (t) async {
    final w = _World();
    w.cards
      ..add(w.card('told', {
        'title': '', 'command': '', 'state': '', 'request': 't1', 'tell': {'kind': 'due'},
        'answer': {
          'type': 'card', 'title': '₦21,000', 'sub': 'Your last loan repayment, Friday 8 January', 'state': {'text': 'Due tomorrow', 'tone': 'bad'},
          'buttons': [{'label': 'I can’t pay it all', 'token': 't1.0'}, {'label': 'Repay', 'token': 't1.1'}],
        },
      }))
      ..add(w.card('told', {
        'title': '', 'command': '', 'state': 'asking', 'request': 't2', 'until': '2027-01-02T00:00:00Z', 'tell': <String, dynamic>{'kind': 'ask', 'yes': 'Agree', 'no': 'Not now'},
        'answer': {'type': 'card', 'title': 'Send ₦80,000 to Musa Ibrahim', 'sub': 'From Bodija Traders. 1 of 3 has agreed.', 'pairs': [{'label': 'Asked by', 'value': 'Kemi A.'}]},
      }));
    w.api.routes['PATCH /v1/me/apps/gorro'] = (_) => {'app': w.app};
    w.api.routes['POST /v1/me/app-requests/t2/say'] = (_) {
      w.cards.last['state'] = 'done';
      (w.cards.last['tell'] as Map)['said'] = true;
      w.cards.add(w.card('answer', {'state': '', 'answer': {'type': 'text', 'text': 'Thank you. 2 of 3 have agreed.'}}));
      return {'messages': [_World._row(2, w.cards.last)]};
    };
    await w.open(t);
    expect(find.text('Reminder'), findsOneWidget);
    await looks(t, 'app-told');
    await expectPressable(t);
    await press(t, find.text('Agree'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/app-requests/t2/say').single), {'yes': true});
    expect(_says('2 of 3 have agreed'), findsOneWidget);
    await press(t, find.text('Mute').first);
    expect(w.api.body(w.api.sent('PATCH', '/v1/me/apps/gorro').single), {'reminders': false});
    expect(_says('Gorro is muted'), findsOneWidget);
    await drain(t);
  });

  testWidgets('and from the app’s page; one the company does not find is said', (t) async {
    final w = _World();
    w.on('/v1/me/apps/gorro/link', 'done', () => w.card('sorry', {'sorry': 'We found no account for you.'}));
    phone(t, 844);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: AppPage(auth: w.api.auth(), handle: 'gorro', name: 'Gorro', colour: 'purple', now: () => _at)));
    await settle(t);
    await press(t, find.text('Your Gorro account'));
    expect(_says('We found no account for you.'), findsOneWidget);
    w.on('/v1/me/apps/gorro/link', 'done', () => w.card('code', {'request': 'l1', 'code': _code}));
    w.on('/v1/me/app-requests/l1/code', 'done', () {
      w.app['linked_at'] = '2026-12-29T13:00:00Z';
      return w.card('answer', {'answer': {'type': 'text', 'text': 'Your Gorro account is here.'}});
    });
    await t.pump(const Duration(seconds: 6));
    await press(t, find.text('Your Gorro account'));
    await t.enterText(find.descendant(of: find.byType(CodeBoxes), matching: find.byType(EditableText)), '491735');
    await settle(t);
    await press(t, find.text('Bring it here'));
    expect(_says('Brought in'), findsOneWidget);
    await drain(t);
  });
}
