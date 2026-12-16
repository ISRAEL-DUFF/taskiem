// A film of the owner's numbers (episode 9, "Know your numbers"): Zainab opens
// Taskiem on Thursday morning and the briefing card is there (yesterday's sales
// with the week's bars, what is owed, what is low, the deliveries); then, on
// the Wallet tab, she taps Money and reads today's money in and out against a
// usual Thursday, and sets it against the week. Set-up from
// film_berrybowl_ch5_briefing_stock_test.dart (the briefing card),
// wallet_page_test.dart and money_page_test.dart (Wallet, Money); the story's
// names and amounts. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_numbers_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/know-your-numbers --out numbers.mp4 --captions --time 11:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';

// Thursday 12 November 2026, 10:30 in Lagos.
final _now = DateTime.utc(2026, 11, 12, 9, 30);

http.Response _ok(Object b) => http.Response.bytes(utf8.encode(jsonEncode(b)), 200, headers: {'content-type': 'application/json; charset=utf-8'});

Me _zainab(Fixture f) {
  final me = Map<String, dynamic>.from(f.json('/v1/me'));
  me['tenant_name'] = 'Zuri Atelier';
  me['user'] = {...(me['user'] as Map<String, dynamic>), 'name': 'Zainab Yusuf', 'email': 'zainab@zuri.test'};
  return Me.fromJson(me);
}

/// The briefing as the server sends it on Thursday morning: yesterday
/// (Wednesday) ₦412,000, up 12% on the Wednesday before; ₦156,000 owed; 2 low;
/// 3 deliveries today.
final _briefing = {
  'ready': true,
  'day': '2026-11-12',
  'key': 'briefing:2026-11-12',
  'put_off': false,
  'part': 'morning',
  'now': '08:00',
  'sales': {
    'yesterday_kobo': 41200000,
    'change_pct': 12,
    'weekday': 'Wednesday',
    'week': [
      {'day': '2026-11-05', 'label': 'Thu', 'kobo': 28800000},
      {'day': '2026-11-06', 'label': 'Fri', 'kobo': 36400000},
      {'day': '2026-11-07', 'label': 'Sat', 'kobo': 52100000},
      {'day': '2026-11-08', 'label': 'Sun', 'kobo': 19800000},
      {'day': '2026-11-09', 'label': 'Mon', 'kobo': 31300000},
      {'day': '2026-11-10', 'label': 'Tue', 'kobo': 34500000},
      {'day': '2026-11-11', 'label': 'Wed', 'kobo': 41200000},
    ],
  },
  'owed_kobo': 15600000,
  'low': 2,
  'deliveries': 3,
  'bookings': 0,
};

const _receive = {
  'available': true,
  'plan': true,
  'on': true,
  'default_owner_type': 'client_end_business',
  'two_approvers_above_kobo': 0,
  'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Zuri Atelier'},
};

Map<String, Object?> _summary(String from, String to, {required bool today, required int inK, required int outK}) => {
  'from': from,
  'to': to,
  'in_settled_kobo': inK,
  'in_pending_kobo': 0,
  'out_settled_kobo': outK,
  'out_pending_kobo': 0,
  'fees_kobo': today ? 147000 : 612000,
  'fee_rate_bp': 150,
  'channels': [
    {'channel': 'paystack/main', 'in_settled_kobo': inK - 1500000, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': today ? 147000 : 612000, 'fee_rate_bp': 150, 'movements': 5},
    {'channel': 'cash', 'in_settled_kobo': 1500000, 'in_pending_kobo': 0, 'out_settled_kobo': outK, 'out_pending_kobo': 0, 'fees_kobo': 0, 'movements': 2},
  ],
  'invoices_paid': today ? 2 : 7,
  'invoices_paid_kobo': today ? 5800000 : 21000000,
  'leaks_opened': 0,
  'leaks_opened_kobo': 0,
  'leaks_open': 0,
  'leaks_open_kobo': 0,
  'recovered_kobo': 0,
  'unit': today ? 'hour' : 'day',
  'buckets': today
      ? [
          {'from': '2026-11-12T07:00:00Z', 'in_settled_kobo': 3800000, 'out_settled_kobo': 0, 'payments': 2},
          {'from': '2026-11-12T08:00:00Z', 'in_settled_kobo': 6000000, 'out_settled_kobo': 0, 'payments': 3},
        ]
      : [
          // Mon to Wed ₦387,000 in, and today's ₦98,000: ₦485,000 in all.
          {'from': '2026-11-09T00:00:00Z', 'in_settled_kobo': 11200000, 'out_settled_kobo': 3100000, 'payments': 6},
          {'from': '2026-11-10T00:00:00Z', 'in_settled_kobo': 12500000, 'out_settled_kobo': 2400000, 'payments': 7},
          {'from': '2026-11-11T00:00:00Z', 'in_settled_kobo': 15000000, 'out_settled_kobo': 2700000, 'payments': 8},
          {'from': '2026-11-12T00:00:00Z', 'in_settled_kobo': 9800000, 'out_settled_kobo': 1200000, 'payments': 5},
        ],
  'riders': <Object>[],
};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 400));
  }

  testWidgets('film: know your numbers', (t) async {
    // Scene one: Taskiem's chat with the morning briefing.
    final f = Fixture('chat-taskiem');
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          if (req.method != 'GET') return null;
          return switch (req.url.path) {
            '/v1/taskiem-chat' => _ok({'messages': <Object>[]}),
            '/v1/chat-briefing' => _ok(_briefing),
            '/v1/chat-alerts' => _ok({'alerts': <Object>[]}),
            _ => null,
          };
        },
      ),
      now: () => DateTime.parse('2026-11-12T07:00:00Z'),
    )..load();
    chats.auth.me = _zainab(f);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);

    final film = Film.start(t, 'know-your-numbers');
    film.say('Every morning, Zainab opens Taskiem and the briefing is there.', who: 'Zainab · Zuri Atelier');
    await film.hold(3.6);
    film.say("Yesterday's sales, with the week's bars, and what is owed.");
    await film.hold(3.8);
    film.say('Tiles show what is low and the deliveries going out today.');
    await film.hold(3.6);

    // Scene two: the Wallet tab, and Money from its card.
    final g = Fixture('chats');
    final auth = g.auth(
      also: (req) async {
        if (req.method != 'GET') return null;
        final q = req.url.queryParameters;
        return switch (req.url.path) {
          '/v1/links' => _ok({'links': <Object>[], 'sent': <Object>[]}),
          '/v1/settings/receive-money' => _ok(_receive),
          '/v1/receive-money/balance' => _ok({'available_kobo': 38420000, 'ledger_kobo': 38420000, 'currency': 'NGN', 'at': '2026-11-12T08:58:00Z'}),
          '/v1/saved/provider' => _ok({'owner': true, 'wallet': {'available': true, 'plan': true}, 'providers': <Object>[]}),
          '/v1/money/summary' when q['from'] == '2026-11-12' => _ok(_summary('2026-11-12', '2026-11-12', today: true, inK: 9800000, outK: 1200000)),
          '/v1/money/summary' when q['from'] == '2026-11-09' => _ok(_summary('2026-11-09', '2026-11-12', today: false, inK: 48500000, outK: 9400000)),
          '/v1/money/summary' when q['from'] == '2026-11-05' => _ok(_summary('2026-11-05', '2026-11-05', today: true, inK: 2500000, outK: 0)),
          '/v1/money/summary' => _ok(_summary(q['from'] ?? '', q['to'] ?? '', today: false, inK: 41000000, outK: 8000000)),
          '/v1/money/entries' => _ok({
            'entries': [
              {'id': 'M1', 'movement': 'M1', 'kind': 'payment', 'direction': 'in', 'amount_kobo': 6000000, 'status': 'settled', 'channel': 'paystack/main', 'when': '2026-11-12T08:00:00Z', 'vendor': 'Nneka Eze', 'to_match': false, 'statuses': 1},
              {'id': 'M2', 'movement': 'M2', 'kind': 'expense', 'direction': 'out', 'amount_kobo': 1200000, 'status': 'settled', 'channel': 'cash', 'when': '2026-11-11T15:00:00Z', 'description': 'Thread and zips', 'to_match': false, 'statuses': 1},
            ],
            'totals': {'count': 2, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
            'channels': <Object>[],
          }),
          '/v1/money/spending' => _ok({'labels': <Object>[], 'unlabelled_kobo': 0, 'total_kobo': 0}),
          '/v1/money/unmatched' => _ok({'payments': <Object>[]}),
          '/v1/money/leaks' => _ok({'leaks': <Object>[], 'totals': {'open': 0, 'open_kobo': 0, 'recovered_kobo': 0}}),
          _ => null,
        };
      },
    );
    auth.me = _zainab(g);
    final chatsOfZuri = ChatsData(auth, now: () => g.at);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          count: () => 0,
          tabs: [
            (label: 'Chats', icon: 'b-chat', build: (_) => ChatsScreen(data: chatsOfZuri)),
            (label: 'Wallet', icon: 'b-bank', build: (_) => WalletPage(auth: auth, now: () => _now, tab: true)),
          ],
        ),
      ),
    );
    await settle(t);
    film.say('For the money itself, she taps Wallet in the bottom bar.', who: 'Zainab · Zuri Atelier');
    await film.hold(2.4);
    await film.tap(find.bySemanticsLabel('Wallet'), then: 1.2);
    await settle(t);
    await film.hold(1.4);
    final money = find.bySemanticsLabel(RegExp(r'^Money: money in and out'));
    film.say('Under the balance card, she taps the Money button.');
    await film.hold(0.8);
    await film.tap(money, then: 1.6);
    await settle(t);
    film.say("Today's money in and out, against a usual Thursday.");
    await film.hold(4.0);
    film.say('She scrolls to see the hours, the fees and the latest payments.');
    await film.drag(find.byType(Scrollable).first, const Offset(0, -330), seconds: 0.8);
    await film.hold(3.4);
    film.say('Tap This week to see the week so far.');
    await film.drag(find.byType(Scrollable).first, const Offset(0, 330), seconds: 0.6);
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('This week'), then: 1.6);
    await settle(t);
    film.say("The week's money in, money out and net, set against last week.");
    await film.hold(4.0);
    await film.finish();
  }, skip: !filming);
}
