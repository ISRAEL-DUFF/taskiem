// The app's screens in "Did the money enter?" (video/ads/taskiem-money): one
// Friday at Halima Stores, the same figures from screen to screen. OPay
// ₦186,500 at Counter 1, Moniepoint ₦119,200 at Counter 2, Paystack ₦85,000
// online, cash ₦42,300: ₦433,000 in all.
//
//   chat      her two terminals and Paystack connected, then the day's cash
//             typed: "Cash in 42,300 sale", Yes
//   day       the day's money: the figure, where it came from, what moved
//             and is not money in, each terminal
//   payout    yesterday's sales, paid to the bank by Paystack
//   match     a payment matched by itself, and one Taskiem asks about: Yes
//   sale      ₦10,000 the terminal approved: "I didn't get this", and the
//             message to OPay
//   leaks     a payout not on time, a fee above the agreed rate, that sale
//
// Set up as the tests of each screen do. Skipped unless VIDEO_DIR is set:
//
//   TZ=Africa/Lagos VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_money_test.dart

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/money_page.dart' show MoneyLeaksPage, MoneyPage;
import 'package:taskiem/chat/payouts_page.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/terminals_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_saved_world_c.dart' show chatBox;
import 'support.dart';

const _long = Timeout(Duration(minutes: 20));

/// Friday 27 November 2026; the times are said in UTC, an hour behind Lagos.
DateTime _t(int h, int m, [int s = 0]) => DateTime.utc(2026, 11, 27, h, m, s);
String _at(int h, int m, [int s = 0]) => _t(h, m, s).toIso8601String();
http.Response _ok(Object? b, [int status = 200]) => http.Response.bytes(utf8.encode(jsonEncode(b)), status, headers: {'content-type': 'application/json; charset=utf-8'});

Future<void> _show(WidgetTester t, Widget home) async {
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(const SizedBox());
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home));
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump(const Duration(milliseconds: 50));
  }
  await t.pump(const Duration(milliseconds: 600));
}

ChatsData _shop(String fixture, Future<http.Response?> Function(http.Request req) also, DateTime now) {
  final f = Fixture(fixture);
  final auth = f.auth(also: also);
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Halima Stores';
  me['user'] = {...(me['user'] as Map).cast<String, dynamic>(), 'name': 'Halima Sani', 'email': 'owner@shop.example'};
  me['permissions'] = {...((me['permissions'] as List?) ?? const []), 'invoice.read', 'invoice.manage', 'money.read'}.toList();
  auth.me = Me.fromJson(me);
  return ChatsData(auth, now: () => now);
}

Map<String, dynamic> _said(String id, String text, DateTime at, {bool mine = false, String kind = 'text', List<(String, String)> buttons = const []}) => {
  'id': id, 'channel': 'web', 'inbound': mine, 'kind': kind, 'text': text, 'created_at': at.toIso8601String(),
  if (buttons.isNotEmpty) 'buttons': [for (final (i, b) in buttons) {'id': i, 'title': b}],
};

http.Response? _quiet(http.Request req, List<Map<String, dynamic>> thread, String now) {
  if (req.method != 'GET') return null;
  return switch (req.url.path) {
    '/v1/chat-alerts' => _ok({'alerts': <Object>[]}),
    '/v1/taskiem-chat' => _ok({'messages': req.url.queryParameters.containsKey('after') ? <Object>[] : thread}),
    '/v1/chat-briefing' => _ok({'ready': false, 'day': '2026-11-27', 'key': 'briefing:2026-11-27', 'put_off': true, 'part': 'evening', 'now': now}),
    _ => null,
  };
}

final _late = {'id': 'K1', 'kind': 'payout_late', 'amount_kobo': 6400000, 'detail': '₦64,000 from Paystack was due in your bank on 25 Nov 2026 and it does not say it has paid it', 'status': 'open', 'opened_at': _at(5, 40)};
final _fee = {'id': 'K2', 'kind': 'fee', 'amount_kobo': 25000, 'detail': 'a fee of ₦950 on ₦40,000 through paystack/main, where the agreed rate makes ₦700', 'status': 'open', 'opened_at': _at(5, 40)};
final _gone = {'id': 'K3', 'kind': 'sale_missing', 'amount_kobo': 1000000, 'detail': 'OPay says a sale of ₦10,000 on 27 Nov 2026 was paid, and you said it did not reach your OPay account. Ask it about 233414100931', 'status': 'open', 'opened_at': _at(18, 14)};

/// The day's money, as every page reads it.
Future<http.Response?> _money(http.Request req) async {
  if (req.method != 'GET') return null;
  Map<String, Object> channel(String c, int kobo, int n, [int fees = 0]) => {
    'channel': c, 'in_settled_kobo': kobo, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': fees, 'movements': n,
  };
  return switch (req.url.path) {
    '/v1/money/summary' when req.url.queryParameters['from'] == '2026-11-27' => _ok({
      'from': '2026-11-27', 'to': '2026-11-27', 'in_settled_kobo': 43300000, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 240750, 'fee_rate_bp': 56,
      'income_kobo': 43300000,
      'in_by_kind': {'invoices_and_orders_kobo': 6000000, 'sales_kobo': 34800000, 'not_explained_kobo': 2500000},
      'not_explained': 1,
      'channels': [channel('opay_business/main', 18650000, 14, 93250), channel('moniepoint_pos/shop', 11920000, 11), channel('paystack/main', 8500000, 2, 147500), channel('cash', 4230000, 1)],
      'payouts_kobo': 9830000, 'withdrawn_kobo': 2000000,
      'terminals': [
        {'channel': 'opay_business/main', 'terminal': '2033ABCD', 'name': 'Counter 1', 'sales_kobo': 18650000, 'sales': 14, 'withdrawn_kobo': 0, 'withdrawals': 0, 'fees_kobo': 93250},
        {'channel': 'moniepoint_pos/shop', 'terminal': 'P260302358611', 'name': 'Counter 2', 'sales_kobo': 11920000, 'sales': 10, 'withdrawn_kobo': 2000000, 'withdrawals': 1, 'fees_kobo': 0},
      ],
      'invoices_paid': 1, 'invoices_paid_kobo': 6000000, 'leaks_opened': 2, 'leaks_opened_kobo': 6425000, 'leaks_open': 2, 'leaks_open_kobo': 6425000, 'recovered_kobo': 0, 'unit': 'hour',
      'buckets': [
        for (final (h, a) in const [(8, 18), (9, 24), (10, 60), (11, 38), (12, 52), (13, 47), (14, 25), (15, 41), (16, 44), (17, 61), (18, 23)])
          {'from': _at(h, 0), 'in_settled_kobo': a * 100000, 'out_settled_kobo': 0, 'payments': a ~/ 9},
      ],
      'riders': <Object>[],
    }),
    '/v1/money/spending' => _ok({'from': '2026-11-27', 'to': '2026-11-27', 'total_kobo': 0, 'labels': <Object>[], 'unlabelled_kobo': 0, 'unlabelled': 0}),
    '/v1/money/entries' => _ok({'entries': <Object>[], 'totals': {'count': 0, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0}, 'channels': <Object>[]}),
    '/v1/money/settlements' => _ok({'settlements': <Object>[], 'more': false, 'held': <Object>[], 'sources': <Object>[]}),
    '/v1/money/terminal-days' => _ok({'days': <Object>[], 'next': '', 'sources': <Object>[]}),
    '/v1/money/unmatched' => _ok({'payments': [{'entry_id': 'E25', 'amount_kobo': 2500000, 'left_kobo': 2500000, 'channel': 'paystack/main', 'occurred_at': _at(14, 42), 'suggestions': <Object>[]}]}),
    '/v1/money/leaks' => _ok({'leaks': [_gone, _late, _fee], 'totals': {'open': 3, 'open_kobo': 7425000, 'recovered_kobo': 0}}),
    '/v1/money/statement-waiting' => _ok({'lines': <Object>[]}),
    '/v1/money/statement-format' => _ok({'columns': null}),
    '/v1/money/fee-rates' => _ok({'fee_rates': <Object>[]}),
    _ => null,
  };
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: money chat', (t) async {
    final thread = <Map<String, dynamic>>[];
    var n = 0;
    final chats = _shop('chat-taskiem', (req) async {
      if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat') {
        final text = '${(jsonDecode(req.body) as Map)['text'] ?? ''}'.trim();
        n++;
        return _ok({
          'messages': [
            _said('q$n', text, _t(18, 6, n * 10), mine: true),
            if (text == 'Yes')
              _said('a$n', 'Recorded. ₦42,300 in, marked as a sale with no invoice.', _t(18, 6, n * 10 + 1))
            else
              _said('a$n', 'Record ₦42,300 cash in: sale, as a sale with no invoice?', _t(18, 6, n * 10 + 1), buttons: const [('yes', 'Yes'), ('no', 'No')]),
          ],
        });
      }
      return _quiet(req, thread, '19:05');
    }, _t(18, 6))
      ..load();
    final d = TaskiemData(chats, follow: false);
    await _show(t, TaskiemScreen(data: d));
    final film = Film.start(t, 'money-chat');
    await film.settle();
    film.say('empty');
    await film.play(0.6);
    for (final (i, name) in const ['OPay Business (terminals)', 'Moniepoint POS terminals', 'Paystack'].indexed) {
      d.merge([TaskiemMessage.fromJson(_said('c$i', '$name is connected to *Halima Stores*.', _t(18, 5, i * 5)))]);
      film.say('connected $i');
      await film.play(1.2);
    }
    final box = chatBox(t);
    await film.tap(box, then: 0.2);
    film.say('type');
    const words = 'Cash in 42,300 sale';
    for (var i = 1; i <= words.length; i++) {
      final c = words[i - 1];
      await film.keyboard(true, kind: '0123456789,'.contains(c) ? 'symbols' : 'text');
      await film.key(c, TextEditingValue(text: words.substring(0, i), selection: TextSelection.collapsed(offset: i)), box);
      await film.play(0.075);
    }
    await film.hold(0.7);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.4);
    await film.settle();
    film.say('asked');
    await film.play(1.0);
    film.say('yes');
    await film.tap(find.text('Yes').last, then: 0.4);
    await film.settle();
    film.say('recorded');
    await film.play(1.6);
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: money day', (t) async {
    final chats = _shop('chats', _money, _t(18, 8));
    await _show(t, MoneyPage(auth: chats.auth, now: () => _t(18, 8)));
    final film = Film.start(t, 'money-day');
    await film.settle();
    film.say('figure');
    await film.play(0.5);
    // A finger draws the page up: each part comes to rest where it can be read.
    Future<void> to(String words, double top, double seconds, String cue) async {
      final by = t.getTopLeft(find.text(words).first).dy - top;
      film.say('to $cue');
      await film.drag(find.byType(MoneyPage), Offset(0, -by - 18), seconds: seconds);
      film.say(cue);
      await film.play(1.0);
    }

    // Built as it is come to, so it is drawn up in steps.
    for (var i = 0; i < 12 && find.text('Where it came from').evaluate().isEmpty; i++) {
      await film.drag(find.byType(MoneyPage), const Offset(0, -150), seconds: 0.3);
    }
    await to('Where it came from', 150, 0.8, 'from');
    for (var i = 0; i < 12 && find.text('By terminal').evaluate().isEmpty; i++) {
      await film.drag(find.byType(MoneyPage), const Offset(0, -150), seconds: 0.3);
    }
    await to('Moved, not money in', 190, 0.8, 'moved');
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: money payout', (t) async {
    final paid = {
      'id': '24', 'channel': 'paystack/main', 'name': 'Paystack', 'payout_id': '3090024', 'status': 'paid', 'gross_kobo': 10000000, 'fee_kobo': 170000, 'taken_kobo': 0, 'net_kobo': 9830000,
      'currency': 'NGN', 'destination': 'bank', 'settled_at': '2026-11-27T07:10:00Z', 'late': false, 'payments': 2, 'unheard': 0,
    };
    final chats = _shop('chats', (req) async => req.url.path == '$payoutsPath/24'
        ? _ok({
            'settlement': paid, 'ask': '',
            'payments': [
              {'reference': 'INV-0112-a', 'amount_kobo': 6000000, 'fee_kobo': 100000, 'occurred_at': '2026-11-26T10:00:00Z', 'entry_id': 'E1'},
              {'reference': 'INV-0115-a', 'amount_kobo': 4000000, 'fee_kobo': 70000, 'occurred_at': '2026-11-26T14:20:00Z', 'entry_id': 'E2'},
            ],
          })
        : _money(req), _t(18, 9));
    await _show(t, PayoutPage(auth: chats.auth, id: '24', now: () => _t(18, 9)));
    final film = Film.start(t, 'money-payout');
    await film.settle();
    await film.play(0.1);
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: money match', (t) async {
    final auto = {'entry_id': 'e-60', 'amount_kobo': 6000000, 'from': 'M•••', 'into': 'Paystack (main)', 'at': _at(10, 20), 'state': 'auto', 'number': 'INV-0118', 'done': 'Matched by itself to INV-0118.'};
    final ask = {
      'entry_id': 'E25', 'amount_kobo': 2500000, 'from': 'K•••', 'into': 'Paystack (main)', 'at': _at(14, 42), 'state': 'ask',
      'suggestion': {'id': 's-1', 'kind': 'invoice', 'number': 'INV-0121', 'customer': 'K•••', 'due_kobo': 2500000},
    };
    Map<String, dynamic> card(String id, Map<String, dynamic> c, DateTime at) => _said(id, jsonEncode(c), at, kind: 'money_in');
    final chats = _shop('chat-taskiem', (req) async {
      if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat/money-match') {
        return _ok({
          'messages': [
            _said('m-9', jsonEncode({'entry_id': 'E25', 'amount_kobo': 2500000, 'kind': 'invoice', 'number': 'INV-0121', 'invoice_id': 'i-2', 'payment_id': 'p-1', 'words': 'Matched to INV-0121. It is now paid.', 'state': 'matched'}), _t(18, 11), kind: 'matched'),
          ],
          'cards': [card('c-2', {...ask, 'state': 'matched', 'number': 'INV-0121', 'done': 'Matched to INV-0121.'}, _t(14, 42))],
        });
      }
      return _quiet(req, const [], '19:11');
    }, _t(18, 11))
      ..load();
    final d = TaskiemData(chats, follow: false);
    await _show(t, TaskiemScreen(data: d));
    final film = Film.start(t, 'money-match');
    await film.settle();
    film.say('empty');
    await film.play(0.4);
    d.merge([TaskiemMessage.fromJson(card('c-1', auto, _t(10, 20)))]);
    film.say('auto');
    await film.play(1.4);
    d.merge([TaskiemMessage.fromJson(card('c-2', ask, _t(14, 42)))]);
    film.say('ask');
    await film.play(1.4);
    film.say('yes');
    await film.tap(find.text('Yes, INV-0121'), then: 0.3);
    await film.settle();
    film.say('matched');
    await film.play(1.8);
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: money sale', (t) async {
    var missing = false;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (c) async => null);
    addTearDown(() => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, null));
    Map<String, dynamic> sale() => {
      'entry_id': 'E10', 'channel': 'opay_business/main', 'name': 'OPay', 'kind': 'pos_sale', 'status': 'settled', 'reference': '233414100931', 'terminal': '2033ABCD', 'terminal_name': 'Counter 1',
      'method': 'card', 'amount_kobo': 1000000, 'fee_kobo': 5000, 'reached_kobo': 995000, 'occurred_at': _at(13, 10),
      if (missing) 'missing_at': _at(18, 14),
      'ask': 'Hello OPay. A sale of ₦10,000 on terminal 2033ABCD at 14:10 on 27 November 2026, reference 233414100931, is approved on your record. It has not reached our account with you. Please check it and tell us when it will be paid in.',
    };
    final chats = _shop('chats', (req) async {
      if (req.url.path == '$terminalSalesPath/E10/missing') missing = true;
      return req.url.path.startsWith('$terminalSalesPath/E10') ? _ok(sale()) : _money(req);
    }, _t(18, 13));
    await _show(t, TerminalSalePage(auth: chats.auth, entry: 'E10', now: () => _t(18, 13)));
    final film = Film.start(t, 'money-sale');
    await film.settle();
    film.say('approved');
    await film.play(1.2);
    film.say('tap');
    await film.tap(find.text('I didn’t get this'), then: 0.9);
    film.say('sure');
    await film.play(0.8);
    film.say('sure tap');
    await film.tap(find.text('It did not arrive'), then: 0.3);
    await film.settle();
    film.say('ask');
    await film.play(1.4);
    film.say('copy');
    await film.tap(find.text('Copy message'), then: 1.6);
    await film.finish();
    expect(missing, isTrue);
  }, skip: !filming, timeout: _long);

  testWidgets('film: money leaks', (t) async {
    final chats = _shop('chats', _money, _t(18, 15));
    await _show(t, MoneyLeaksPage(auth: chats.auth));
    final film = Film.start(t, 'money-leaks');
    await film.settle();
    await film.play(0.1);
    await film.finish();
  }, skip: !filming, timeout: _long);
}
