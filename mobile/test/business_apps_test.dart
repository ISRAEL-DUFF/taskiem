// Business apps on You (docs/spec/business-apps.md; lib/chat/biz_apps.dart,
// biz_app_card.dart, biz_apps_page.dart): "/gorro" found and added, what it
// answers, a yes once, a form, trouble, and Your apps.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/biz_app_card.dart';
import 'package:taskiem/chat/biz_apps.dart';
import 'package:taskiem/chat/biz_apps_page.dart';
import 'package:taskiem/chat/made_tools.dart' show FormValues, schemaFields;
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/kit/slip.dart' show TkSlipActs;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectLargeText, expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show Api, drain, phone, press, settle, typeIn;
import 'support.dart' show loadFonts;

final _at = DateTime.parse('2026-12-29T15:00:00+01:00');

Map<String, dynamic> _gorro({bool added = false, String status = 'live', bool reminders = true, String note = ''}) => {
  'handle': 'gorro',
  'name': 'Gorro',
  'about': 'Save, borrow and ajo',
  'colour': 'green',
  'company': 'Gorro Technologies Ltd',
  'checked_at': '2026-12-20T09:00:00Z',
  'status': status,
  'note': note,
  'commands': [
    {'name': 'balance', 'title': 'Balance', 'about': 'What you have saved'},
    {'name': 'save', 'title': 'Save money', 'about': 'Add to your savings'},
    {'name': 'loans', 'title': 'Loans', 'about': 'Borrow, repay, dates'},
  ],
  'asks': ['name', 'phone'],
  'sees': added ? ['name', 'phone'] : <String>[],
  'added': added,
  'reminders': reminders,
  if (added) 'added_at': '2026-12-28T10:00:00Z',
  'help': {'phone': '+2348031234567', 'email': 'help@gorro.example', 'hours': 'Mon to Fri, 9 to 5'},
};

final _home = {
  'type': 'home',
  'title': 'Hello Tunde',
  'tiles': [
    {'label': 'Saved', 'value': '₦120,000'},
    {'label': 'Ajo turn', 'value': '14 March'},
    {'label': 'You can borrow', 'value': '₦300,000'},
    {'label': 'Loan left', 'value': '₦0'},
  ],
  'buttons': [
    {'label': 'Save', 'token': 'q1.0'},
    {'label': 'Withdraw', 'token': 'q1.1'},
    {'label': 'Ajo', 'token': 'q1.2'},
    {'label': 'Loans', 'token': 'q1.3'},
  ],
};

Map<String, dynamic> appCard(String view, [Map<String, dynamic> more = const {}]) => {'v': 1, 'view': view, 'handle': 'gorro', 'name': 'Gorro', 'colour': 'green', 'at': '2026-12-29T13:22:00Z', ...more};

/// The server, with its conversation.
class AppWorld {
  AppWorld({bool added = true}) : app = _gorro(added: added) {
    api.routes['GET /v1/me/taskiem-chat'] = (_) => {'messages': [for (final r in rows) _row(r)]};
    api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
    api.routes['GET /v1/me/apps'] = (_) => {'apps': [if (app['added'] == true) app]};
    api.routes['GET /v1/me/apps/find'] = (r) => r.url.queryParameters['handle'] == 'gorro' ? {'app': app} : http.Response('{"error":"No app answers to that."}', 404);
    api.routes['GET /v1/me/apps/gorro'] = (_) => {'app': app};
    api.routes['PATCH /v1/me/apps/gorro'] = (r) => {'app': app = {..._gorro(added: true), ...api.body(r)}};
    api.routes['DELETE /v1/me/apps/gorro'] = (_) {
      app = _gorro();
      return http.Response('', 204);
    };
    api.routes['POST /v1/me/apps'] = (_) {
      app = _gorro(added: true);
      return says(appCard('answer', {'answer': _home}));
    };
    api.routes['POST /v1/me/apps/gorro/report'] = (_) => http.Response(jsonEncode({'reported': true, 'words': 'Thank you. Taskiem’s people will look at Gorro.'}), 202, headers: {'content-type': 'application/json; charset=utf-8'});
    api.routes['GET /v1/me/apps/gorro/sent'] = (_) => {
      'customer': {'id': 'cus_8f2', 'name': 'Tunde Bello', 'phone': '+2348031234567', 'wallet_account': {'number': '9012345678', 'bank': 'Moniepoint', 'name': 'TUNDE BELLO'}},
      'sent': [
        {'id': 'req_2', 'command': 'save', 'title': 'Save money', 'state': 'done', 'at': '2026-12-29T12:10:00Z', 'values': [{'label': 'How much', 'value': '₦20,000'}]},
        {'id': 'req_1', 'command': 'balance', 'title': 'Balance', 'state': 'trouble', 'at': '2026-12-28T12:10:00Z', 'values': <Object>[]},
      ],
    };
    api.routes['POST /v1/me/taskiem-chat'] = (r) {
      final words = api.body(r)['text'] as String;
      final from = rows.length;
      rows.add({'inbound': true, 'kind': 'text', 'text': words});
      final a = answers[words];
      if (a != null) rows.add({'kind': 'app', 'card': a});
      return {'messages': [for (final x in rows.skip(from)) _row(x)]};
    };
  }

  final api = Api();
  Map<String, dynamic> app;
  final rows = <Map<String, dynamic>>[];
  final answers = <String, Map<String, dynamic>>{'/gorro': appCard('answer', {'answer': _home})};

  Map<String, dynamic> _row(Map<String, dynamic> r) {
    final n = rows.indexOf(r);
    return {
      'id': 'r$n',
      'channel': 'web',
      'inbound': r['inbound'] ?? false,
      'kind': r['kind'],
      'text': r['card'] == null ? r['text'] : jsonEncode(r['card']),
      'created_at': DateTime.parse('2026-12-29T13:00:00Z').add(Duration(minutes: n)).toIso8601String(),
    };
  }

  /// Said by the server, in the conversation from now.
  Map<String, dynamic> says(Map<String, dynamic> card) {
    rows.add({'kind': 'app', 'card': card});
    return {'messages': [_row(rows.last)]};
  }

  Future<void> open(WidgetTester t, [List<Map<String, dynamic>> cards = const []]) async {
    phone(t, 844);
    for (final c in cards) {
      rows.add({'kind': 'app', 'card': c});
    }
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)));
    await settle(t);
  }
}

final _box = find.byWidgetPredicate((w) => w is Semantics && w.properties.label == 'Message to Taskiem');

Future<void> _type(WidgetTester t, String words) async {
  await typeIn(t, _box.first, words);
  await settle(t);
  await t.pump(const Duration(milliseconds: 300));
  await settle(t);
}

String _words(WidgetTester t) => t.widget<EditableText>(find.descendant(of: _box.first, matching: find.byType(EditableText)).first).controller.text;
Finder _says(String s) => find.textContaining(s, findRichText: true);

void main() {
  setUpAll(loadFonts);

  testWidgets('"/gor" of an app not added finds nothing; "/gorro" offers it, its sheet says what it sees, and its home card comes', (t) async {
    final w = AppWorld(added: false);
    await w.open(t);
    await _type(t, '/gorr');
    expect(_says('Save, borrow and ajo'), findsNothing);
    await _type(t, '/gorro');
    expect(find.text('Save, borrow and ajo · Not added yet'), findsOneWidget);
    await looks(t, 'app-found');
    await press(t, find.text('Save, borrow and ajo · Not added yet'));
    expect(find.text('What Gorro will see'), findsOneWidget);
    expect(find.text('Your name and phone number'), findsOneWidget);
    expect(find.text('Gorro Technologies Ltd'), findsOneWidget);
    await looks(t, 'app-add');
    await press(t, find.bySemanticsLabel('Messages from Gorro').last);
    await press(t, find.text('Add Gorro').last);
    expect(w.api.body(w.api.sent('POST', '/v1/me/apps').single), {'handle': 'gorro', 'sees': ['name', 'phone'], 'reminders': false});
    expect(find.text('₦120,000'), findsOneWidget);
    expect(find.byType(AddAppSheet), findsNothing);
    await drain(t);
  });

  testWidgets('an added app: what it does after its name, said as words', (t) async {
    final w = AppWorld();
    w.answers['/gorro save'] = appCard('form', {
      'command': 'save',
      'title': 'Save money',
      'form': {
        'type': 'object',
        'properties': {
          'amount': {'type': 'number', 'title': 'How much', 'x-form': {'unit': 'naira'}},
          'plan': {'type': 'string', 'title': 'Which plan', 'enum': ['Rent', 'School fees']},
        },
        'required': ['amount', 'plan'],
      },
      'values': {'amount': 20000},
    });
    await w.open(t);
    await _type(t, '/gor');
    expect(find.text('Save, borrow and ajo'), findsOneWidget);
    await press(t, find.text('Save, borrow and ajo'));
    expect(_words(t), '/gorro ');
    for (final x in ['Your Gorro', 'Balance', 'Save money', 'Loans']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    await looks(t, 'app-commands');
    await _type(t, '/gorro sa');
    expect(find.text('Loans'), findsNothing);
    await press(t, find.text('Save money'));
    expect(w.api.sent('POST', '/v1/me/taskiem-chat').map(w.api.body).single, {'text': '/gorro save'});
    expect(_words(t), '');
    w.api.routes['POST /v1/me/apps/gorro/commands/save'] = (r) => w.says(appCard('confirm', {'command': 'save', 'title': 'Save money', 'request': 'q9', 'state': 'asking', 'pairs': [{'label': 'How much', 'value': '₦20,000'}, {'label': 'Which plan', 'value': 'Rent'}]}));
    await press(t, find.text('Fill it in'));
    expect(find.byType(AppFormSheet), findsOneWidget);
    await looks(t, 'app-form');
    await drain(t);
  });

  testWidgets('the home card, a card and a list: buttons go by their token', (t) async {
    final w = AppWorld();
    w.api.routes['POST /v1/me/app-buttons/q1.0'] = (_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'Your ₦20,000 is saved.'}}));
    await w.open(t, [
      appCard('answer', {'answer': _home}),
      appCard('answer', {
        'command': 'loan', 'title': 'Loan',
        'answer': {
          'type': 'card', 'title': '₦105,000', 'sub': 'left to pay on your loan', 'state': {'text': 'On time', 'tone': 'good'},
          'pairs': [{'label': 'Next payment', 'value': '₦35,000 on 28 February'}, {'label': 'Paid so far', 'value': '₦0'}],
          'buttons': [{'label': 'All dates', 'token': 'q2.0'}, {'label': 'Pay now', 'token': 'q2.1'}],
        },
      }),
    ]);
    await looks(t, 'app-home');
    await expectPressable(t);
    await press(t, find.text('Save'));
    expect(w.api.sent('POST', '/v1/me/app-buttons/q1.0'), hasLength(1));
    expect(_says('Your ₦20,000 is saved.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a list and steps, and the rest of a long list', (t) async {
    final w = AppWorld();
    await w.open(t, [
      appCard('answer', {
        'answer': {'type': 'steps', 'title': 'Waybill 4471', 'sub': 'Lagos to Ibadan', 'steps': [{'title': 'Picked up', 'sub': 'Yaba, Monday 10:12', 'state': 'done'}, {'title': 'On the road', 'sub': 'Left Lagos this morning', 'state': 'now'}, {'title': 'With you', 'sub': 'Tuesday', 'state': 'next'}], 'buttons': [{'label': 'Call the rider', 'call': '+2348030000000'}]},
      }),
      appCard('answer', {
        'answer': {'type': 'list', 'title': 'Your savings', 'rows': [for (var i = 1; i < 9; i++) {'title': 'Plan $i', 'sub': 'Since May', 'value': '₦${i}0,000', if (i == 2) 'state': {'text': 'Late', 'tone': 'bad'}}]},
      }),
    ]);
    expect(find.text('Plan 7'), findsNothing);
    await looks(t, 'app-list');
    await press(t, find.text('See all 8'));
    expect(find.text('Plan 8'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a yes goes once, and the card then says it; a no asks nothing', (t) async {
    final w = AppWorld();
    final asks = appCard('confirm', {'command': 'save', 'title': 'Save money', 'request': 'q9', 'state': 'asking', 'pairs': [{'label': 'How much', 'value': '₦20,000'}, {'label': 'Which plan', 'value': 'Rent'}]});
    w.api.routes['POST /v1/me/app-requests/q9/confirm'] = (_) {
      asks['state'] = 'done';
      return w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'Saved. Rent now has ₦60,000.'}}));
    };
    await w.open(t, [asks]);
    await looks(t, 'app-confirm');
    await press(t, find.text('Yes'));
    expect(w.api.sent('POST', '/v1/me/app-requests/q9/confirm'), hasLength(1));
    expect(_says('Saved. Rent now has ₦60,000.'), findsOneWidget);
    await t.tap(find.text('Yes'), warnIfMissed: false);
    await settle(t);
    expect(w.api.sent('POST', '/v1/me/app-requests/q9/confirm'), hasLength(1), reason: 'pressed once only');
    await drain(t);
  });

  testWidgets('trouble shows the last card with its time, one in doubt asks again, and one stopped says why', (t) async {
    final w = AppWorld();
    w.api.routes['POST /v1/me/apps/gorro/commands/balance'] = (_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'You have ₦120,000.'}}));
    await w.open(t, [
      appCard('trouble', {'command': 'balance', 'title': 'Balance', 'trouble': 'down', 'last': _home, 'last_at': '2026-12-29T13:20:00Z', 'help': {'phone': '+2348031234567'}}),
      appCard('unknown', {'command': 'save', 'title': 'Save money', 'request': 'q8', 'state': 'unknown'}),
    ]);
    expect(_says('Gorro is not answering now. What you see below is from'), findsOneWidget);
    await looks(t, 'app-trouble');
    await press(t, find.text('Try again'));
    expect(_says('You have ₦120,000.'), findsOneWidget);
    w.api.routes['POST /v1/me/app-requests/q8/confirm'] = (_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'It was saved.'}}));
    await press(t, find.text('Ask again'));
    expect(_says('It was saved.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('slow to confirm is on its home card, and one stopped for it says what was paid', (t) async {
    final w = AppWorld();
    await w.open(t, [
      appCard('answer', {'command': 'balance', 'title': 'Balance', 'answer': _home, 'slow': true}),
      appCard('trouble', {'trouble': 'unheard', 'help': {'phone': '+2348031234567'}, 'pairs': [{'label': 'Phone', 'value': '+2348031234567'}, {'label': 'Paid, not confirmed', 'value': '₦5,000'}]}),
    ]);
    expect(_says('Slow to confirm payments right now'), findsOneWidget);
    expect(_says('Gorro has not confirmed payments for a week, so we stopped its app.'), findsOneWidget);
    expect(_says('Paid, not confirmed'), findsOneWidget);
    expect(find.text('My receipts'), findsOneWidget);
    await looks(t, 'app-slow');
    await drain(t);
  });

  testWidgets('a link to an app: added from its sheet, or its commands ready in the box', (t) async {
    phone(t, 844);
    final w = AppWorld(added: false);
    Widget at(String app) => TaskiemApp(key: UniqueKey(), mode: TkMode.light, home: YouTaskiemScreen(auth: w.api.auth(), follow: false, now: () => _at, app: app));
    await t.pumpWidget(at('gorro'));
    await settle(t);
    await press(t, find.text('Add Gorro').last);
    expect(find.text('₦120,000'), findsOneWidget);
    await drain(t);
    await t.pumpWidget(at('gorro'));
    await settle(t);
    expect(_words(t), '/gorro ');
    expect(find.text('Loans'), findsWidgets);
    await drain(t);
    await t.pumpWidget(at('nothing'));
    await settle(t);
    expect(find.text('No app answers to /nothing now.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('several commands to choose from, help, and one to remove', (t) async {
    final w = AppWorld();
    Map<String, dynamic> option(String handle, String name, String colour, String command, String title) => {'handle': handle, 'name': name, 'colour': colour, 'command': command, 'title': title, 'about': 'What you have saved', 'values': {'plan': 'Rent'}};
    w.api.routes['POST /v1/me/apps/gorro/commands/balance'] = (_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'Rent has ₦40,000.'}}));
    await w.open(t, [
      appCard('pick', {'options': [option('gorro', 'Gorro', 'green', 'balance', 'Balance'), option('kudi', 'Kudi', 'purple', 'balance', 'Balance')]}),
      appCard('remove', {}),
    ]);
    await looks(t, 'app-pick');
    await press(t, find.text('Remove'));
    expect(w.api.sent('DELETE', '/v1/me/apps/gorro'), hasLength(1));
    await press(t, find.text('Balance').first);
    expect(w.api.body(w.api.sent('POST', '/v1/me/apps/gorro/commands/balance').single), {'input': {'plan': 'Rent'}});
    await drain(t);
  });

  testWidgets('Your apps: what waits for them, in place of what the app does', (t) async {
    phone(t, 844);
    final w = AppWorld();
    w.api.routes['GET /v1/me/apps'] = (_) => {'apps': [{...w.app, 'waits': 2}, {...w.app, 'handle': 'kudi', 'name': 'Kudi', 'waits': 1}, {...w.app, 'handle': 'ada', 'name': 'Ada'}]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: AppsPage(auth: w.api.auth(), now: () => _at)));
    await settle(t);
    expect(find.text('2 wait for you'), findsOneWidget);
    expect(find.text('Waits for you'), findsOneWidget);
    expect(_says('/ada'), findsOneWidget);
    expect(_says('/gorro'), findsNothing);
    await drain(t);
  });

  testWidgets('Your apps: one opened, its reminders off, what went to it, reported and removed', (t) async {
    phone(t, 844);
    final w = AppWorld();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: AppsPage(auth: w.api.auth(), now: () => _at)));
    await settle(t);
    await looks(t, 'apps-yours');
    await press(t, find.text('Gorro'));
    expect(find.byType(AppPage), findsOneWidget);
    await looks(t, 'app-page');
    await press(t, find.bySemanticsLabel('Messages from Gorro'));
    expect(w.api.body(w.api.sent('PATCH', '/v1/me/apps/gorro').single), {'reminders': false});
    await press(t, find.bySemanticsLabel('Gorro sees: Your phone number'));
    expect(w.api.body(w.api.sent('PATCH', '/v1/me/apps/gorro').last), {'sees': ['name']});
    await press(t, find.text('What went to Gorro'));
    expect(_says('How much: ₦20,000'), findsOneWidget);
    expect(find.text('9012345678, Moniepoint, TUNDE BELLO'), findsOneWidget);
    await looks(t, 'app-sent');
    t.state<NavigatorState>(find.byType(Navigator).first).pop();
    await settle(t);
    await press(t, find.text('Report Gorro'));
    await press(t, find.text('Send report'));
    expect(w.api.sent('POST', '/v1/me/apps/gorro/report'), isEmpty, reason: 'no reason chosen');
    await press(t, find.text('They are trying to cheat people'));
    await press(t, find.text('Send report'));
    expect(w.api.body(w.api.sent('POST', '/v1/me/apps/gorro/report').single)['reason'], 'scam');
    expect(_says('Taskiem’s people will look at Gorro.'), findsOneWidget);
    await press(t, find.text('Done'));
    await press(t, find.text('Remove Gorro'));
    await press(t, find.text('Remove Gorro').last);
    expect(w.api.sent('DELETE', '/v1/me/apps/gorro'), hasLength(1));
    expect(find.byType(AppPage), findsNothing);
    expect(find.text('No apps yet'), findsOneWidget);
    await drain(t);
  });

  testWidgets('cards that are old: asked again after an hour, no buttons after a week, and one never known says to call', (t) async {
    final w = AppWorld();
    w.api.routes['POST /v1/me/apps/gorro/commands/balance'] = (_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'You have ₦130,000.'}, 'at': _at.toIso8601String()}));
    Map<String, dynamic> balance(String at, String value, String button) => appCard('answer', {
      'at': at,
      'command': 'balance',
      'title': 'Balance',
      'reads': true,
      'answer': {
        'type': 'card',
        'title': value,
        'buttons': [{'label': button, 'token': 'q1.0'}, {'label': 'Read more', 'link': 'https://www.gorro.example/help'}],
      },
    });
    await w.open(t, [
      balance('2026-12-20T09:00:00Z', 'Eight days ago', 'Save old'),
      balance('2026-12-29T12:00:00Z', 'Two hours ago', 'Save now'),
      appCard('unknown', {'command': 'save', 'title': 'Save money', 'request': 'q8', 'state': 'lost', 'help': {'phone': '+2348031234567'}}),
    ]);
    expect(find.text('Save old'), findsNothing);
    expect(find.text('Save now'), findsOneWidget);
    expect(find.text('Read more · gorro.example'), findsWidgets);
    expect(find.text('Ask again'), findsNothing);
    expect(_says('it is too long ago to ask here'), findsOneWidget);
    expect(find.text('Call Gorro'), findsOneWidget);
    await looks(t, 'app-old');
    await press(t, find.text('Refresh').last);
    expect(_says('You have ₦130,000.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('one kept says so, and a form says what did not fit', (t) async {
    final w = AppWorld();
    w.api.routes['POST /v1/me/apps/gorro/commands/save'] = (_) => http.Response(jsonEncode({'error': 'How much: it must be 1 or more.'}), 422, headers: {'content-type': 'application/json; charset=utf-8'});
    await w.open(t, [
      appCard('remove', {}),
      appCard('form', {
        'command': 'save',
        'title': 'Save money',
        'note': 'How much: it must be ₦100 or more.',
        'values': {'amount': 5},
        'form': {
          'type': 'object',
          'required': ['amount'],
          'properties': {
            'amount': {'type': 'number', 'title': 'How much', 'minimum': 100, 'x-form': {'unit': 'naira'}},
            'day': {'type': 'string', 'title': 'From which day', 'format': 'date'},
          },
        },
      }),
    ]);
    await press(t, find.text('Keep it'));
    expect(w.api.sent('DELETE', '/v1/me/apps/gorro'), isEmpty);
    expect(find.bySemanticsLabel('You chose Keep it'), findsOneWidget);
    expect(_says('How much: it must be ₦100 or more.'), findsOneWidget);
    await press(t, find.text('Fill it in'));
    expect(find.text('₦100 or more'), findsOneWidget);
    expect(find.text('Pick a date'), findsOneWidget);
    // Said once in the form, under its box: the other is the card's.
    expect(_says('How much: it must be ₦100 or more.'), findsOneWidget);
    await looks(t, 'app-form-limits');
    await t.enterText(find.byType(EditableText).last, '250.50');
    await settle(t);
    expect(find.text('₦100 or more'), findsNothing);
    t.state<NavigatorState>(find.byType(Navigator).first).pop();
    await drain(t);
  });

  testWidgets('a home card’s button that calls is drawn as a phone, beside the others', (t) async {
    final w = AppWorld();
    await w.open(t, [
      appCard('answer', {'answer': {'type': 'home', 'title': 'Hello', 'buttons': [{'label': 'Save', 'token': 'q1.0'}, {'label': 'Withdraw', 'token': 'q1.1'}, {'label': 'Talk to us', 'call': '+2348031234567'}]}}),
    ]);
    final acts = t.widget<TkSlipActs>(find.byType(TkSlipActs)).acts;
    expect([for (final a in acts) a.icon], ['b-money-in', 'b-money-out', 'b-phone']);
    expect(t.getCenter(find.text('Save')).dy, t.getCenter(find.text('Talk to us')).dy);
    await drain(t);
  });

  testWidgets('with large text a home card’s actions stand two and two, none cut', (t) async {
    final w = AppWorld();
    w.rows.add({'kind': 'app', 'card': appCard('answer', {'answer': _home})});
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: w.api.auth(), follow: false, now: () => _at)), drive: (t) async {
      await settle(t);
      await t.ensureVisible(find.text('Loans'));
      await settle(t);
      expect(t.getCenter(find.text('Save')).dx, t.getCenter(find.text('Ajo')).dx);
      expect(t.getCenter(find.text('Save')).dy, lessThan(t.getCenter(find.text('Ajo')).dy));
    });
  });

  test('whole naira where the company takes no kobo', () {
    final v = FormValues(schemaFields({'type': 'object', 'properties': {'amount': {'type': 'integer', 'title': 'How much', 'minimum': 1000, 'x-form': {'unit': 'naira'}}}}), const {});
    final f = v.fields.single;
    String? says(String typed) {
      v.boxes['amount']!.text = typed;
      return v.problem(f);
    }
    expect([says('5,000'), says('5,000.50'), says('500')], [null, 'Whole naira, without kobo', '₦1,000 or more']);
    v.dispose();
  });

  test('what a command is drawn with', () {
    expect([for (final w in ['Balance', 'Withdraw', 'Save money', 'Loans', 'Ajo', 'Ask for a ride', 'Where is my parcel', 'Something else']) appIcon(w)], ['b-wallet', 'b-money-out', 'b-money-in', 'b-cash', 'b-group', 'b-bike', 'b-pin', 'b-chat']);
    // By whole words: feedback is no fee, plantain no plan.
    expect([for (final w in ['Send feedback', 'Order plantain', 'Savoury snacks', 'Fees']) appIcon(w)], ['b-chat', 'b-chat', 'b-chat', 'b-fees']);
  });

  test('a card that cannot be read is not drawn', () {
    expect(AppCardData.parse('{'), isNull);
    expect(AppCardData.parse('{"view":"answer"}'), isNull);
    expect(appSeesWords(const []), 'None of your details');
    expect(appSeesWords(const ['phone', 'name', 'email']), 'Your name, phone number and email');
  });
}
