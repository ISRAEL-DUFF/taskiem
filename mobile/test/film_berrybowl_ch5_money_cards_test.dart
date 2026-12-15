// A film for Berrybowl Kitchen, chapter 5, part (d): on Monday morning, in
// Bisi's Taskiem chat, the weekly money card (money in, money out, leaks found)
// and, above it, the leak card Taskiem found (₦1,500 more in fees than agreed).
// Bisi taps Recovered; the sheet already holds ₦1,500; she taps Close the leak;
// the card says how and by whom, and Undo is there for 24 hours. Adapted from
// film_ad_where_money_went_test.dart (set-up from leak_card_test.dart and
// money_week_card_test.dart). Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=<out> flutter test test/film_berrybowl_ch5_money_cards_test.dart
//   python3 video/phone/compose.py --frames <out>/berrybowl-ch5-money-cards --out o.mp4 --captions --time 08:30

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/auth.dart' show Auth;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/money_week_card.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_berrybowl_ch5_world.dart';
import 'support.dart';

const _detail = 'a fee of ₦3,000 on ₦200,000 through iswallet/berrybowl, where the agreed rate makes ₦1,500';

const _leak = {
  'leak_id': 'l1',
  'kind': 'fee',
  'title': '₦1,500 more in fees than agreed',
  'amount_kobo': 150000,
  'detail': _detail,
  'status': 'open',
};

// Last week: Monday 2 to Sunday 8 November.
const _week = {
  'from': '2026-11-02',
  'to': '2026-11-08',
  'in_kobo': 184500000,
  'out_kobo': 96200000,
  'invoices_paid': 6,
  'invoices_paid_kobo': 42000000,
  'fees_kobo': 1240000,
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

  testWidgets('film: berrybowl ch5 money cards', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    // Monday 9 November, 08:30 in Lagos.
    final now = DateTime.utc(2026, 11, 9, 7, 30);
    final closes = <String>[];
    // The card reckons its 24 hours of Undo on the phone's own clock, so the
    // closing is stamped the last 08:30 Lagos time (07:30 UTC) that has passed:
    // it prints as 08:30, and Undo is there.
    final real = DateTime.now().toUtc();
    var closedAt = DateTime.utc(real.year, real.month, real.day, 7, 30);
    if (closedAt.isAfter(real)) closedAt = closedAt.subtract(const Duration(days: 1));
    late final Auth auth;
    auth = f.auth(
      also: (req) async {
        if (req.method == 'POST' && req.url.path == '/v1/money/leaks/l1/close') {
          final b = jsonDecode(req.body) as Map<String, dynamic>;
          closes.add(req.body);
          return bbOk({
            'id': 'l1',
            'kind': 'fee',
            'amount_kobo': 150000,
            'detail': _detail,
            'opened_at': '2026-11-07T08:00:00Z',
            'status': b['status'],
            'recovered_kobo': b['recovered_kobo'],
            'note': b['note'],
            'closed_at': closedAt.toIso8601String(),
            'closed_by': auth.me?.user?.id,
          });
        }
        if (req.method == 'POST' && req.url.path == '/v1/money/leaks/l1/reopen') {
          return bbOk({'id': 'l1', 'kind': 'fee', 'amount_kobo': 150000, 'detail': _detail, 'opened_at': '2026-11-07T08:00:00Z', 'status': 'open'});
        }
        if (req.method != 'GET') return null;
        return switch (req.url.path) {
          '/v1/me' => bbBase(req, f),
          '/v1/taskiem-chat' when req.url.queryParameters.containsKey('after') => bbOk({'messages': <Object>[]}),
          '/v1/taskiem-chat' => bbOk({
            'messages': [
              {'id': 'm-leak', 'channel': 'web', 'inbound': false, 'kind': 'leak', 'text': jsonEncode(_leak), 'created_at': '2026-11-07T08:00:00Z'},
              {'id': 'm-week', 'channel': 'web', 'inbound': false, 'kind': 'money_week', 'text': jsonEncode(_week), 'created_at': '2026-11-09T06:00:00Z'},
            ],
          }),
          '/v1/chat-briefing' => bbOk({'ready': false, 'day': '2026-11-09', 'key': 'briefing:2026-11-09', 'put_off': true, 'part': 'morning', 'now': '08:30'}),
          '/v1/chat-alerts' => bbOk({'alerts': <Object>[]}),
          _ => null,
        };
      },
    );
    bbSignedIn(auth, f);
    final chats = ChatsData(auth, now: () => now)..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await _load(t);
    expect(find.byType(MoneyWeekChatCard), findsOneWidget);

    final film = Film.start(t, 'berrybowl-ch5-money-cards');
    film.say("On Monday morning, Bisi's Taskiem chat holds last week's money card.", who: 'Bisi · Berrybowl Kitchen');
    await film.hold(3.8);
    film.say('The card shows money in, money out, and leaks found.');
    await film.hold(3.2);
    film.say('Above it, Taskiem found a leak: ₦1,500 more in fees.');
    await film.drag(find.byType(MoneyWeekChatCard), const Offset(0, 420), seconds: 0.8);
    await film.hold(2.8);

    final recovered = find.bySemanticsLabel(RegExp('^Recovered: '));
    expect(recovered, findsOneWidget);
    film.say('Bisi gets the ₦1,500 back and taps Recovered.');
    await film.hold(0.4);
    await film.tap(recovered, then: 0.4);
    await _load(t);
    await film.hold(1.8);

    film.say('The sheet already holds ₦1,500. Tap Close the leak.');
    await film.hold(0.8);
    await film.tap(find.text('Close the leak'), then: 0.4);
    await _load(t);
    await film.hold(1.0);
    expect(closes, hasLength(1));

    film.say('Closed, with who and when. Undo stays for 24 hours.');
    await film.hold(3.4);
    expect(find.text('Undo'), findsOneWidget);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
  }, skip: !filming);
}
