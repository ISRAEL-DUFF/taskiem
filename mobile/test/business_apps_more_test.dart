// Business apps, what a company shows and shares (docs/spec/
// business-apps.md §7.5 and §8.2; lib/chat/biz_app_share.dart and the form in
// biz_apps.dart): choices from its own system, terms to agree to, people and
// how far something is, and its card in a chat between people.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/biz_app_share.dart' show pressAppShare;
import 'package:taskiem/chat/people_chat.dart';
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/kit/mobile.dart' show TkFormSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'business_apps_test.dart' show AppWorld, appCard;
import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, at, drain, phone, press, settle;
import 'people_share_gaps_test.dart' show friend, shareTo;
import 'people_test.dart' show peopleChat;
import 'support.dart' show loadFonts;

const _share = {
  'title': '₦10,000 a week',
  'sub': 'An Ajo with Gorro',
  'pairs': [
    {'label': 'Each turn gets', 'value': '₦80,000'},
    {'label': 'Order', 'value': 'By draw'},
    {'label': 'Starts', 'value': 'When all 8 agree'},
  ],
  'progress': {'value': '6', 'target': '8 have agreed', 'percent': 75},
  'buttons': [
    {'label': 'Read the rules', 'link': 'https://gorro.example/ajo'},
    {'label': 'Join', 'command': 'join'},
  ],
};

const _terms = {
  'type': 'terms',
  'title': 'Your offer',
  'sub': 'From Gorro Technologies Ltd',
  'terms': {
    'get': {'label': 'You receive', 'value': '₦60,000'},
    'give': {'label': 'You repay', 'value': '₦63,000'},
    'document': {'label': 'The whole agreement', 'link': 'https://gorro.example/terms'},
  },
  'pairs': [
    {'label': 'Interest', 'value': '₦3,000'},
    {'label': 'Fees', 'value': 'None'},
    {'label': 'In a year, that is', 'value': '60%'},
    {'label': 'Due', 'value': '8 January 2027'},
    {'label': 'If you pay late', 'value': '₦200 a day, ₦3,000 at most'},
  ],
};

void main() {
  setUpAll(loadFonts);

  testWidgets('a list of the company’s own: read as the form opens, again when the day changes, and its words go with the yes', (t) async {
    final w = AppWorld();
    var down = true;
    w.api.routes['POST /v1/me/apps/gorro/commands/visit/choices/time'] = (r) {
      if (down) {
        down = false;
        return answer({'error': 'Gorro is not answering now. Try again.'}, 503);
      }
      return (w.api.body(r)['input'] as Map)['day'] == 'Sunday'
          ? {'choices': <Object>[], 'empty': 'We are closed on Sundays.'}
          : {
              'choices': [
                {'value': 't9', 'label': '9 in the morning', 'sub': 'With Ada', 'note': 'Free'},
                {'value': 't2', 'label': '2 in the afternoon', 'note': '₦500'},
              ],
            };
    };
    w.api.routes['POST /v1/me/apps/gorro/commands/visit'] = (_) => w.says(appCard('confirm', {'title': 'Your offer', 'request': 'r1', 'state': 'asking', 'answer': _terms}));
    await w.open(t, [
      appCard('form', {
        'command': 'visit',
        'title': 'Book a visit',
        'form': {
          'type': 'object',
          'required': ['day', 'time'],
          'properties': {
            'day': {'type': 'string', 'title': 'Day', 'enum': ['Monday', 'Sunday']},
            'time': {'type': 'string', 'title': 'Time', 'choices': 'times', 'choices_after': ['day']},
          },
        },
      }),
    ]);
    Future<void> wait() async {
      await t.pump(const Duration(milliseconds: 450));
      await settle(t);
    }

    await press(t, find.text('Fill it in'));
    expect(find.text('Fill in “Day” first.'), findsOneWidget);
    await press(t, find.text('Monday'));
    await wait();
    expect(find.text('Gorro is not answering now. Try again.'), findsOneWidget);
    await press(t, find.text('Try again'));
    await wait();
    await press(t, find.text('Choose…'));
    expect(find.text('With Ada · Free'), findsOneWidget);
    await press(t, find.text('2 in the afternoon'));
    await wait();
    expect(find.text('2 in the afternoon'), findsOneWidget);
    await looks(t, 'app-live-choices');
    // Another day is another list: what was chosen goes.
    await press(t, find.text('Sunday'));
    await wait();
    expect(find.text('We are closed on Sundays.'), findsOneWidget);
    await press(t, find.text('Monday'));
    await wait();
    await press(t, find.text('Choose…'));
    await press(t, find.text('2 in the afternoon'));
    await wait();
    await press(t, find.text('Go on'));
    await settle(t);
    expect(w.api.body(w.api.sent('POST', '/v1/me/apps/gorro/commands/visit').single), {
      'input': {'day': 'Monday', 'time': 't2'},
      'form': true,
      'labels': {'time': '2 in the afternoon'},
    });
    expect(find.text('Agree'), findsOneWidget);
    expect(find.text('You repay'), findsOneWidget);
    await looks(t, 'app-terms');
    await drain(t);
  });

  testWidgets('yes or no is answered, never taken as no; and a day it can do without is taken back', (t) async {
    final w = AppWorld();
    w.api.routes['POST /v1/me/apps/gorro/commands/visit'] = (_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'Booked.'}}));
    await w.open(t, [
      appCard('form', {
        'command': 'visit',
        'title': 'Book a visit',
        'values': {'day': '2026-12-31'},
        'form': {
          'type': 'object',
          'required': ['home'],
          'properties': {
            'home': {'type': 'boolean', 'title': 'At your home'},
            'news': {'type': 'boolean', 'title': 'Hear of our offers'},
            'day': {'type': 'string', 'title': 'Day', 'format': 'date'},
          },
        },
      }),
    ]);
    await press(t, find.text('Fill it in'));
    await looks(t, 'app-form-yes-no');
    Finder ask(String s) => find.byWidgetPredicate((x) => x is TkFormSheet && x.action == s);
    expect(t.widget<TkFormSheet>(ask('Go on')).onAction, isNull, reason: 'the yes or no it must have is not chosen');
    await press(t, find.text('No').first);
    expect(t.widget<TkFormSheet>(ask('Go on')).onAction, isNotNull);
    await press(t, find.bySemanticsLabel('Clear Day'));
    expect(find.text('Pick a date'), findsOneWidget);
    expect(find.bySemanticsLabel('Clear Day'), findsNothing);
    await press(t, find.text('Go on'));
    await settle(t);
    expect(w.api.body(w.api.sent('POST', '/v1/me/apps/gorro/commands/visit').single), {
      'input': {'home': false},
      'form': true,
    });
    await drain(t);
  });

  testWidgets('a button of a shared card pressed twice asks once', (t) async {
    final w = AppWorld();
    final held = Completer<void>();
    w.api.routes['POST /v1/me/app-shares'] = (_) => held.future.then((_) => w.says(appCard('answer', {'answer': {'type': 'text', 'text': 'Joined.'}})));
    final auth = w.api.auth();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (context) => Center(child: GestureDetector(onTap: () => pressAppShare(context, auth, chat: 'pc1', message: 'c1', button: 1, now: () => at), child: const Text('Join'))))));
    await settle(t);
    await t.tap(find.text('Join'));
    await t.pump();
    await t.tap(find.text('Join'));
    await t.pump();
    held.complete();
    await settle(t);
    expect(w.api.sent('POST', '/v1/me/app-shares'), hasLength(1));
    expect(find.byType(YouTaskiemScreen), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await drain(t);
  });

  testWidgets('people, how far it is, and its card sent to a chat', (t) async {
    final w = AppWorld();
    friend(w.api);
    const names = ['Bola Ige', 'Ngozi Ade', 'Tunde Adeyemi', 'Kemi Obi', 'Fatima Musa', 'Sade Umar', 'Chika Eze', 'Hauwa Ali'];
    await w.open(t, [
      appCard('answer', {
        'answer': {
          'type': 'people',
          'title': '₦150,000',
          'people': [
            {'name': 'Fatima Musa', 'sub': 'Agreed, 09:40', 'state': 'done'},
            {'name': 'You', 'sub': 'Waiting', 'state': 'waiting', 'turn': true},
            {'name': 'Sam Udo', 'sub': 'Said no', 'state': 'no'},
          ],
        },
      }),
      appCard('answer', {
        'answer': {
          'type': 'people',
          'title': 'Market women',
          'sub': '₦10,000 a week · 8 people',
          'state': {'text': 'Round 3 of 8', 'tone': 'good'},
          'people': [for (final (i, n) in names.indexed) {'name': n, 'state': i % 3 == 0 ? 'waiting' : 'done', 'turn': i == 0}],
          'progress': {'value': '₦50,000', 'target': '₦80,000', 'percent': 62},
          'buttons': [
            {'label': 'Share it', 'token': 'q1.0', 'share': _share},
          ],
        },
      }),
    ]);
    expect(find.bySemanticsLabel('Bola Ige, their turn, waiting'), findsOneWidget);
    expect(find.bySemanticsLabel('Sam Udo, Said no, said no'), findsOneWidget);
    expect(find.text('₦50,000 of ₦80,000'), findsOneWidget);
    await looks(t, 'app-people');
    await press(t, find.text('Share it'));
    expect(await shareTo(t, w.api), {'type': 'app', 'app': 'q1.0'});
    expect(w.api.sent('POST', '/v1/me/app-buttons/q1.0'), isEmpty);
    await drain(t);
  });

  testWidgets('its card in a chat: Join adds the app, then asks it as the one who pressed', (t) async {
    phone(t);
    final w = AppWorld(added: false);
    final Api api = w.api;
    api.routes['GET /v1/me/people/pc1'] = (_) => peopleChat();
    api.routes['POST /v1/me/people/pc1/read'] = (_) => answer({}, 204);
    api.routes['GET /v1/me/people/pc1/messages'] = (_) => {
      'messages': [
        {
          'id': 'c1',
          'mine': false,
          'body': '₦10,000 a week',
          'status': 'read',
          'read_at': null,
          'created_at': '2026-11-17T10:20:00Z',
          'kind': 'card',
          'card': {
            'type': 'app',
            'title': '₦10,000 a week',
            'business': 'Gorro',
            'app': {'handle': 'gorro', 'name': 'Gorro', 'colour': 'green', 'share': _share},
          },
        },
      ],
      'more': false,
    };
    api.routes['POST /v1/me/app-shares'] = (_) => w.app['added'] == true ? w.says(appCard('confirm', {'title': 'Join Market women', 'request': 'r2', 'state': 'asking', 'answer': {..._terms, 'title': 'Join Market women'}})) : {'add': w.app};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PeopleChatScreen(data: PeopleChatData(api.auth(), 'pc1', follow: false, now: () => at))));
    await settle(t);
    expect(find.text('Gorro cannot read this chat'), findsOneWidget);
    expect(find.text('6 of 8 have agreed'), findsOneWidget);
    await looks(t, 'app-shared-card');
    await press(t, find.text('Join'));
    await press(t, find.text('Add Gorro').last);
    await settle(t);
    expect([for (final r in api.sent('POST', '/v1/me/app-shares')) api.body(r)], [for (var i = 0; i < 2; i++) {'chat': 'pc1', 'message': 'c1', 'button': 1}]);
    expect(find.byType(YouTaskiemScreen), findsOneWidget);
    expect(find.text('Agree'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await drain(t);
  });
}
