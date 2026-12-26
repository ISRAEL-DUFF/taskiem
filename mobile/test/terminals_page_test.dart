// Sales on terminals that pay straight into the business's account
// (docs/spec/reconciliation-plan.md, R2; the web's terminals.test.ts and
// money-payouts.spec.ts): the days, one day, one sale, and "I didn't get
// this" with the message to send.

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/payouts_page.dart';
import 'package:taskiem/chat/terminals_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

final _now = DateTime.utc(2026, 12, 24, 12);

Map<String, dynamic> _day(String day, {int missing = 0, int pending = 0}) => {
  'day': day,
  'channel': 'opay_business/main',
  'name': 'OPay',
  'sales': 14,
  'sales_kobo': 18650000,
  'withdrawals': 0,
  'withdrawn_kobo': 0,
  'fee_kobo': 93250,
  'taken_kobo': 0,
  'reached_kobo': 18556750,
  'untold': 0,
  'pending': pending,
  'missing': missing,
};

final _monie = {
  ..._day('2026-12-23'),
  'channel': 'moniepoint_pos/shop',
  'name': 'Moniepoint',
  'sales': 9,
  'sales_kobo': 7420000,
  'withdrawals': 3,
  'withdrawn_kobo': 4500000,
  'fee_kobo': 0,
  'reached_kobo': 11920000,
  'untold': 12,
};

final _sale = {
  'entry_id': 'E1',
  'channel': 'opay_business/main',
  'name': 'OPay',
  'kind': 'pos_sale',
  'status': 'settled',
  'reference': '2334345345345245',
  'terminal': '2033ABCD',
  'terminal_name': 'Counter 1',
  'method': 'card',
  'amount_kobo': 1000000,
  'fee_kobo': 5000,
  'reached_kobo': 995000,
  'occurred_at': '2026-12-23T13:10:00Z',
};

final Map<String, dynamic> _pending = {..._sale, 'entry_id': 'E2', 'status': 'pending', 'reference': '2334345345345300', 'method': 'transfer', 'terminal_name': null, 'fee_kobo': null, 'reached_kobo': null, 'amount_kobo': 450000};

void main() {
  setUpAll(loadFonts);

  test('how a day and a sale are said', () {
    final d = _day('2026-12-23');
    expect(terminalDayState(d).label, 'Paid in');
    expect(terminalDayHead(d), 'OPay says it paid these into your OPay account.');
    expect(terminalDayState(_monie).label, 'Before charges');
    expect(terminalDayHead(_monie), startsWith('Moniepoint pays each sale straight into your Moniepoint account. It does not tell Taskiem its charges'));
    expect(terminalDayHead({...d, 'untold': 2}), contains('did not say its charge on 2 of them'));
    expect(terminalDayState({...d, 'missing': 1}), (label: '1 you didn’t get', tone: PayoutTone.danger));
    expect(terminalDayHead({...d, 'sales': 0, 'pending': 2}), isNot(contains('paid')));
    expect(terminalDayLine(_monie), '23 Dec 2026 · 9 sales · 3 cash withdrawals');
    expect(terminalDayLine({...d, 'sales': 0, 'pending': 2}), '23 Dec 2026 · 2 not finished');
    expect(terminalTitle([d]), 'Into your OPay account');
    expect(terminalTitle([d, _monie, d]), 'Into your Moniepoint and OPay accounts');
    expect(terminalPendingLine({...d, 'pending': 1}), '1 is not finished yet, and is not counted here.');

    expect(saleTitle(_sale), 'Card');
    expect(saleTitle({..._sale, 'kind': 'pos_withdrawal'}), 'Cash withdrawal');
    expect(saleTitle({..._sale, 'method': 'other'}), 'Sale');
    expect(saleLine(_sale), '14:10 · Counter 1 · 2334345345345245', reason: 'the time in Lagos');
    expect(saleHead(_sale), 'OPay says ₦9,950 of this reached your OPay account on 23 Dec 2026.');
    expect(saleHead({..._sale, 'reached_kobo': null}), isNot(contains('reached')));
    expect(saleState({..._sale, 'reached_kobo': null}).label, 'Approved');
    expect([saleCanBeMissing(_sale), saleToAsk(_sale)], [true, false]);
    expect([saleCanBeMissing(_pending), saleToAsk(_pending)], [false, true]);
    expect([saleCanBeMissing({..._sale, 'missing_at': 'x'}), saleToAsk({..._sale, 'missing_at': 'x'})], [false, true]);
  });

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  late List<String> sent;
  Auth answer() {
    sent = [];
    var missing = false;
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json; charset=utf-8'});
    Map<String, dynamic> sale() => {
      ..._sale,
      if (missing) 'missing_at': '2026-12-24T11:00:00Z',
      'ask': 'Hello OPay. A sale of ₦10,000 on terminal 2033ABCD at 14:10 on 23 December 2026, reference 2334345345345245, is approved on your record. It has not reached our account with you. Please check it and tell us when it will be paid in.',
    };
    return Fixture('chats').auth(
      also: (req) async {
        final p = req.url.path;
        if (p == payoutsPath) return ok({'settlements': <Object>[], 'more': false, 'held': <Object>[], 'sources': <Object>[]});
        if (p == '$terminalSalesPath/E1/missing') {
          sent.add(req.body);
          missing = (jsonDecode(req.body) as Map)['missing'] == true;
          return ok(sale());
        }
        if (p == '$terminalSalesPath/E1') return ok(sale());
        if (p == '$terminalDaysPath/2026-12-23') {
          if (req.url.queryParameters['channel'] == 'moniepoint_pos/shop') {
            return ok({
              'day': _monie,
              'sales': [
                {..._sale, 'kind': 'pos_withdrawal', 'name': 'Moniepoint', 'fee_kobo': null, 'reached_kobo': null},
              ],
            });
          }
          return ok({
            'day': _day('2026-12-23', missing: missing ? 1 : 0, pending: 1),
            'sales': [_pending, sale()],
          });
        }
        if (p != terminalDaysPath) return null;
        if (req.url.queryParameters['before'] == '2026-12-22') {
          return ok({
            'days': [
              {..._day('2026-12-14'), 'reached_kobo': 720000},
            ],
            'next': '',
            'sources': <Object>[],
          });
        }
        return ok({
          'days': [_day('2026-12-23', missing: missing ? 1 : 0, pending: 1), _monie, _day('2026-12-22')],
          'next': '2026-12-22',
          'sources': [
            {'channel': 'opay_business/main', 'name': 'OPay', 'last_ok_at': '2026-12-24T11:00:00Z', 'failing': false},
          ],
        });
      },
    );
  }

  Future<void> open(WidgetTester t, Widget Function(Auth a) home) async {
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home(answer())));
    await settle(t);
  }

  testWidgets('the days on the terminals, older ones, and a day whose charges are not told', (t) async {
    await open(t, (a) => PayoutsPage(auth: a, now: () => _now));
    expect(find.text('Into your Moniepoint and OPay accounts'), findsOneWidget);
    expect(find.text('Before charges'), findsOneWidget);
    expect(find.text('No payouts to show'), findsNothing);
    await looks(t, 'terminals');
    await expectPressable(t);
    await t.tap(find.text('Show older days'));
    await settle(t);
    expect(find.text('₦7,200'), findsOneWidget);
    expect(find.text('Show older days'), findsNothing);

    await t.tap(find.text('Moniepoint'));
    await settle(t);
    expect(find.textContaining('does not tell Taskiem its charges'), findsOneWidget);
    expect(find.text('Cash you gave out (3)'), findsOneWidget);
    expect(find.text('Moniepoint’s charges'), findsNothing);
    await looks(t, 'terminal-day-moniepoint');
  });

  testWidgets('Money shows the last day, with no payout to show', (t) async {
    var opened = 0;
    await open(t, (_) => PaidOutSection(payouts: null, day: _monie, onOpen: (_) {}, onAll: () => opened++));
    expect(find.text('Moniepoint terminals'), findsOneWidget);
    expect(find.text('₦119,200'), findsOneWidget);
    await t.tap(find.text('Moniepoint terminals'));
    expect(opened, 1);
  });

  testWidgets('a sale said not to have arrived, the message copied, and taken back', (t) async {
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (c) async {
      if (c.method == 'Clipboard.setData') copied = (c.arguments as Map)['text'] as String;
      return null;
    });
    addTearDown(() => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, null));
    await open(t, (a) => TerminalDayPage(auth: a, day: '2026-12-23', channel: 'opay_business/main', now: () => _now));
    expect(find.text('− ₦932.50'), findsOneWidget);
    expect(find.text('1 is not finished yet, and is not counted here.'), findsOneWidget);
    await looks(t, 'terminal-day');
    await expectPressable(t);

    await t.tap(find.text('Card'));
    await settle(t);
    expect(find.text('OPay says ₦9,950 of this reached your OPay account on 23 Dec 2026.'), findsOneWidget);
    expect(find.text('Copy message'), findsNothing);
    await looks(t, 'terminal-sale');
    await expectPressable(t);
    await t.tap(find.text('I didn’t get this'));
    await t.pumpAndSettle();
    expect(find.textContaining('Look for ₦9,950 in your OPay app around 14:10 on 23 Dec 2026 first.'), findsOneWidget);
    await t.tap(find.text('It did not arrive'));
    await settle(t);
    expect(sent, ['{"missing":true}']);
    expect(find.text('You didn’t get it'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pumpAndSettle();
    await looks(t, 'terminal-sale-missing');
    await t.tap(find.text('Copy message'));
    await t.pump();
    expect(copied, contains('reference 2334345345345245'));
    await t.pump(const Duration(seconds: 5));
    await t.tap(find.text('It has arrived'));
    await settle(t);
    expect(sent.last, '{"missing":false}');
    expect(find.text('Copy message'), findsNothing);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('large text', (t) async {
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: PayoutsPage(auth: answer(), now: () => _now)), drive: settle);
    await expectLargeText(
      t,
      TaskiemApp(key: UniqueKey(), mode: TkMode.light, home: TerminalDayPage(auth: answer(), day: '2026-12-23', channel: 'opay_business/main', now: () => _now)),
      drive: settle,
    );
    await expectLargeText(t, TaskiemApp(key: UniqueKey(), mode: TkMode.light, home: TerminalSalePage(auth: answer(), entry: 'E1', now: () => _now)), drive: settle);
  });
}
