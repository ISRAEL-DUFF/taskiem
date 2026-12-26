// Money and stock, Episode 4: spend and check (money-spend-and-check). In
// Ada's Taskiem chat she types "spent 12,000 on diesel at Bright Fuel"; the reply
// is the expense card (Label, Paid from, When); Change opens "Change the
// expense", she picks the label and Done, then Save. Then she types "what
// did I spend this month?": the bars by label, and See it on Money opens
// Spending by label. Set-up from expense_card_test.dart and
// film_ad_where_money_went_test.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_money_spend_and_check_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/money-spend-and-check --out x.mp4 --captions --time <after the card's time>

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_money_b4_world.dart';
import 'support.dart';

const _spending = {
  'title': 'Spent this month',
  'period': 'this month',
  'from': '2026-12-01',
  'to': '2026-12-16',
  'total_kobo': 128550000,
  'bought_to_sell_kobo': 70200000,
  'bought_to_keep_kobo': 0,
  'running_costs_kobo': 58350000,
  'labels': [
    {'name': 'Rice and grains', 'kobo': 70200000, 'bought_to_sell_kobo': 70200000, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 0},
    {'name': 'Salaries', 'kobo': 32000000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 32000000},
    {'name': 'Fuel', 'kobo': 9600000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 9600000},
    {'name': 'Rent', 'kobo': 9000000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 9000000},
    {'name': 'Gas', 'kobo': 7600000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 7600000},
    {'name': 'Other', 'kobo': 150000, 'bought_to_sell_kobo': 0, 'bought_to_keep_kobo': 0, 'running_costs_kobo': 150000, 'other': true},
  ],
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money spend and check', (t) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final now = DateTime.now().toUtc();
    final said = <String>[];
    final saves = <String>[];
    final draft = {
      'amount_kobo': 1200000,
      'what': 'diesel',
      'vendor': 'Bright Fuel',
      'label': 'Diesel',
      'channel': 'cash',
      'occurred_at': now.subtract(const Duration(minutes: 10)).toIso8601String(),
      'state': 'draft',
    };
    final auth = f.auth(
      also: (req) async {
        if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat') {
          final text = (jsonDecode(req.body) as Map)['text'] as String;
          said.add(text);
          final spending = text.startsWith('what did');
          return okJson({
            'messages': [
              {'id': 'in-${said.length}', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': text, 'created_at': now.toIso8601String()},
              {
                'id': spending ? 'm-spend' : 'm-exp',
                'channel': 'web',
                'inbound': false,
                'kind': spending ? 'spending' : 'expense',
                'text': jsonEncode(spending ? _spending : draft),
                'created_at': now.toIso8601String(),
              },
            ],
          });
        }
        if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat/expenses/m-exp/save') {
          saves.add(req.body);
          final b = jsonDecode(req.body) as Map<String, dynamic>;
          return okJson({
            'entry_id': 'e1',
            'card': {...draft, 'label': 'Fuel', 'label_id': b['label_id'], 'state': 'saved', 'entry_id': 'e1'},
            'messages': <Object>[],
          });
        }
        if (req.method != 'GET') return null;
        return switch (req.url.path) {
          '/v1/taskiem-chat' when req.url.queryParameters.containsKey('after') => okJson({'messages': <Object>[]}),
          '/v1/taskiem-chat' => okJson({'messages': <Object>[]}),
          '/v1/chat-briefing' => okJson({'ready': false, 'day': '2026-12-16', 'key': 'briefing:2026-12-16', 'put_off': true, 'part': 'afternoon', 'now': '17:00'}),
          '/v1/chat-alerts' => okJson({'alerts': <Object>[]}),
          '/v1/money/labels' => okJson({
            'labels': [
              {'id': 'f', 'name': 'Fuel', 'created_by': 'u1', 'created_at': '2026-11-01T10:00:00Z', 'uses': 4},
              {'id': 'g', 'name': 'Generator', 'created_by': 'u1', 'created_at': '2026-11-01T10:00:00Z', 'uses': 2},
            ],
            'suggestions': [
              {'name': 'Fuel', 'label_id': 'f'},
            ],
          }),
          '/v1/money/fee-rates' => okJson({
            'fee_rates': [
              {'channel': 'gtbank/current', 'percent_bp': 0, 'flat_kobo': 0},
            ],
          }),
          '/v1/money/unmatched' => okJson({'payments': <Object>[]}),
          '/v1/money/spending' => okJson({
            ..._spending,
            'from': '2026-11-30T23:00:00Z',
            'to': '2026-12-31T23:00:00Z',
            'labels': [for (final l in _spending['labels']! as List) {...(l as Map<String, Object?>), 'entries': 3, if (l['other'] != true) 'label_id': 'lb-${l['name']}'}],
            'profit': {'in_kobo': 248600000, 'fees_kobo': 1840000, 'costs_kobo': 128550000, 'profit_kobo': 118210000},
          }),
          _ => null,
        };
      },
    );
    final chats = ChatsData(auth, now: () => now)..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await loadAll(t);

    final box = find.byType(EditableText);
    expect(box, findsOneWidget);
    final send = find.bySemanticsLabel('Send');

    final film = Film.start(t, 'money-spend-and-check');
    film.say('Type what you spent, in your own words.', who: "Ada · Ada's Kitchen");
    await film.hold(2.6);

    await film.tap(box, then: 0.3);
    await film.keyboard(true, kind: 'text');
    film.say('Ada types: spent 12,000 on diesel at Bright Fuel.');
    await film.hold(0.4);
    await film.type(box, 'spent 12,000 on diesel at Bright Fuel', perKey: 0.09);
    film.say('Tap send. Taskiem turns the sentence into an expense card.');
    await film.hold(1.2);
    await film.tap(send, then: 0.4);
    await loadAll(t);
    await film.keyboard(false);
    await film.hold(0.6);
    expect(said, hasLength(1));
    expect(find.text('Not saved'), findsOneWidget);

    film.say('The expense card shows the label, paid from and when.');
    await film.hold(3.4);

    film.say('Tap Change to pick the right label.');
    await film.tap(find.text('Change'), then: 0.5);
    await loadAll(t);
    expect(find.text('Change the expense'), findsOneWidget);
    await film.hold(1.6);

    film.say('Choose Fuel, then Done.');
    await film.tap(find.text('Fuel'), then: 0.8);
    await film.tap(find.text('Done'), then: 0.5);
    await loadAll(t);
    await film.hold(1.2);

    film.say('Tap Save. It is recorded once, with no retyping.');
    await film.tap(find.text('Save'), then: 0.5);
    await loadAll(t);
    expect(saves, hasLength(1));
    await film.hold(2.6);

    await film.tap(box, then: 0.3);
    await film.keyboard(true, kind: 'text');
    film.say('Then ask: what did I spend this month?');
    await film.hold(0.4);
    await film.type(box, 'what did I spend this month?', perKey: 0.09);
    await film.hold(0.6);
    await film.tap(send, then: 0.4);
    await loadAll(t);
    await film.keyboard(false);
    await film.hold(0.6);
    expect(said, hasLength(2));
    expect(find.text('See it on Money'), findsOneWidget);

    film.say('Bars by label show where the month went.');
    await film.hold(3.4);

    film.say('Tap See it on Money for the full month.');
    await t.ensureVisible(find.text('See it on Money'));
    await t.pump();
    await film.tap(find.text('See it on Money'), then: 0.6);
    await loadAll(t);
    expect(find.text('Spending by label'), findsWidgets);
    expect(find.textContaining('offline'), findsNothing);
    await film.hold(2.2);
    film.say('Profit and every label for the month, all on one page.');
    await film.hold(3.4);
    await film.finish();
  }, skip: !filming);
}
