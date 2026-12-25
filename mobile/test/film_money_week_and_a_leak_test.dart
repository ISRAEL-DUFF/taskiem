// Money and stock, Episode 4: "Where the money went" (money-week-and-a-leak). In Ada's Taskiem chat, Monday's weekly
// money card (money in, money out, leaks found) and, above it, the leak card
// Taskiem found (₦1,500 more in fees than agreed). Ada taps Recovered, the
// sheet already holds ₦1,500, she taps Close the leak; the card says how and
// by whom, and Undo is there for 24 hours.
// Set-up copied from leak_card_test.dart and money_week_card_test.dart (the
// cards' own words and answers), placed in the Taskiem chat as film_food_
// know_your_numbers_test.dart places its briefing: the chat's messages of
// kind 'leak' and 'money_week'. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_money_week_and_a_leak_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/money-week-and-a-leak --out ad.mp4 --captions --time <the time the card prints>

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/auth.dart' show Auth;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/money_week_card.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';

http.Response _ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});

const _detail = 'a fee of ₦4,500 on ₦300,000 through paystack/main, where the agreed rate makes ₦3,000';

const _leak = {
  'leak_id': 'l1',
  'kind': 'fee',
  'title': '₦1,500 more in fees than agreed',
  'amount_kobo': 150000,
  'detail': _detail,
  'status': 'open',
};

const _week = {
  'from': '2026-11-30',
  'to': '2026-12-06',
  'in_kobo': 248600000,
  'out_kobo': 128400000,
  'invoices_paid': 14,
  'invoices_paid_kobo': 112000000,
  'fees_kobo': 1840000,
  'not_explained': 2,
  'not_explained_kobo': 4500000,
  'leaks': 1,
  'leaks_kobo': 150000,
};

Future<void> _load(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money week and a leak', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final now = DateTime.now().toUtc();
    final closes = <String>[];
    late final Auth auth;
    auth = f.auth(
      also: (req) async {
        if (req.method == 'POST' && req.url.path == '/v1/money/leaks/l1/close') {
          final b = jsonDecode(req.body) as Map<String, dynamic>;
          closes.add(req.body);
          return _ok({
            'id': 'l1',
            'kind': 'fee',
            'amount_kobo': 150000,
            'detail': _detail,
            'opened_at': '2026-12-04T08:00:00Z',
            'status': b['status'],
            'recovered_kobo': b['recovered_kobo'],
            'note': b['note'],
            'closed_at': now.toIso8601String(),
            'closed_by': auth.me?.user?.id,
          });
        }
        if (req.method == 'POST' && req.url.path == '/v1/money/leaks/l1/reopen') {
          return _ok({'id': 'l1', 'kind': 'fee', 'amount_kobo': 150000, 'detail': _detail, 'opened_at': '2026-12-04T08:00:00Z', 'status': 'open'});
        }
        if (req.method == 'POST' && req.url.path == '/v1/money/accountant/send') {
          return _ok({
            'name': 'Bola Adeyemi',
            'email': 'bola@example.com',
            'files': ['statement', 'log', 'invoices'],
            'messages': <Object>[],
          });
        }
        if (req.method != 'GET') return null;
        return switch (req.url.path) {
          '/v1/taskiem-chat' when req.url.queryParameters.containsKey('after') => _ok({'messages': <Object>[]}),
          '/v1/taskiem-chat' => _ok({
            'messages': [
              {'id': 'm-leak', 'channel': 'web', 'inbound': false, 'kind': 'leak', 'text': jsonEncode(_leak), 'created_at': '2026-12-04T08:00:00Z'},
              {'id': 'm-week', 'channel': 'web', 'inbound': false, 'kind': 'money_week', 'text': jsonEncode(_week), 'created_at': '2026-12-07T07:00:00Z'},
            ],
          }),
          '/v1/chat-briefing' => _ok({'ready': false, 'day': '2026-12-07', 'key': 'briefing:2026-12-07', 'put_off': true, 'part': 'morning', 'now': '08:00'}),
          '/v1/money/accountant' => _ok({'name': 'Bola Adeyemi', 'email': 'bola@example.com', 'files': ['statement', 'log', 'invoices'], 'saved': true}),
          '/v1/chat-alerts' => _ok({'alerts': <Object>[]}),
          _ => null,
        };
      },
    );
    // The leak is Ada's to close: the card checks the closer against her id.
    final me = auth.me!;
    expect(me.user?.name, 'Ada Obi');
    final chats = ChatsData(auth, now: () => now)..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await _load(t);
    expect(find.byType(MoneyWeekChatCard), findsOneWidget);

    final film = Film.start(t, 'money-week-and-a-leak');
    film.say("Monday, Taskiem shows where last week's money went.", who: "Ada · Ada's Kitchen");
    await film.hold(3.6);

    film.say('Money in, money out, and the leaks found, in one card.');
    await film.hold(3.2);

    film.say('Get the statement gives the week as a PDF.');
    await film.hold(0.2);
    await film.hold(2.6);

    film.say('Send to my accountant opens the files to email.');
    await film.tap(find.text('Send to my accountant'), then: 0.5);
    await _load(t);
    expect(find.text('Send to your accountant'), findsOneWidget);
    await film.hold(3.0);

    film.say('Tap Email the files; the week goes to Bola.');
    await film.tap(find.text('Email the files'), then: 0.4);
    await _load(t);
    await film.hold(2.6);

    film.say('Above it, Taskiem found a leak in your fees.');
    await film.drag(find.byType(MoneyWeekChatCard), const Offset(0, 520), seconds: 0.8);
    await film.hold(2.6);

    final recovered = find.bySemanticsLabel(RegExp('^Recovered: '));
    expect(recovered, findsOneWidget);
    film.say('Ada taps Recovered, because the money came back.');
    await film.tap(recovered, then: 0.4);
    await _load(t);
    await film.hold(1.8);

    film.say('The sheet holds the amount. Tap Close the leak.');
    await film.hold(0.4);
    await film.tap(find.text('Close the leak'), then: 0.4);
    await _load(t);
    await film.hold(1.0);
    expect(closes, hasLength(1));

    film.say('Closed, with who and when. Undo stays 24 hours.');
    await film.hold(3.0);
    expect(find.text('Undo'), findsOneWidget);
    await film.finish();
  }, skip: !filming);
}
