// The app's screens in "The story of Taskiem" (video/ads/taskiem-story): one
// sale at Zuri Atelier on both phones, then a gadget shop, a wholesaler and
// a kitchen, each with its own figures, the same from screen to screen.
//
//   nneka      her own chat with the shop: the order, accepted, the bill,
//              paid, the receipt, on the way
//   receipt    the receipt, opened
//   orders     the shop's Orders tab: her order "Accepted by itself"
//   matched    the shop's money: her transfer, matched to the order
//   stock      the dress counted, 12 and 11
//   settings   "Accept every order by itself", turned on
//   phones     "I have sent the money", the payment, the receipt
//   owing      the shops that owe the wholesaler
//   kitchen    rice low, the order prepared, Approve
//   smarto     "pay ₦820,000 to @bayo"
//   boss       a payment of ₦450,000 waiting for the owner
//   night, leaks    the day's money, and what does not add up
//
// Set up as the tests of each screen do. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_story_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/approve.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/money_page.dart' show MoneyLeaksPage, MoneyPage;
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/orders_settings.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/chat/owing.dart';
import 'package:taskiem/chat/stock_page.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/transactions_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_c.dart';
import 'film_you_ep34_world.dart' show YouApi, answer;
import 'saved_stub.dart' show savedThing;
import 'support.dart';

const _long = Timeout(Duration(minutes: 20));

/// Saturday 28 November 2026; the times are said in UTC, an hour behind Lagos.
DateTime _t(int h, int m, [int s = 0]) => DateTime.utc(2026, 11, 28, h, m, s);
String _at(int h, int m) => _t(h, m).toIso8601String();
http.Response _ok(Object? b, [int status = 200]) => http.Response.bytes(utf8.encode(jsonEncode(b)), status, headers: {'content-type': 'application/json; charset=utf-8'});

Future<void> _in(WidgetTester t, [int n = 8]) async {
  for (var i = 0; i < n; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump(const Duration(milliseconds: 50));
  }
  await t.pump(const Duration(milliseconds: 600));
}

Future<void> _show(WidgetTester t, Widget home) async {
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(const SizedBox());
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: home));
  await _in(t);
}

/// One picture of the screen as it stands.
Future<void> _still(WidgetTester t, String name) async {
  final film = Film.start(t, 'story-$name');
  await film.settle();
  await film.play(0.1);
  await film.finish();
}

/// The recorded answers, with the story's business and owner in them.
({Fixture f, ChatsData chats}) _shop(String fixture, String business, String owner, Future<http.Response?> Function(http.Request req) also, {DateTime? now}) {
  final f = Fixture(fixture);
  final auth = f.auth(also: also);
  final me = f.json('/v1/me');
  me['tenant_name'] = business;
  me['user'] = {...(me['user'] as Map).cast<String, dynamic>(), 'name': owner, 'email': 'owner@shop.example'};
  me['permissions'] = {...((me['permissions'] as List?) ?? const []), 'invoice.read', 'invoice.manage', 'money.read'}.toList();
  auth.me = Me.fromJson(me);
  return (f: f, chats: ChatsData(auth, now: () => now ?? f.at));
}

// ---- one sale
const _ref = 'ZA-1042';
const _dress = 'Ankara dress, gold, size 12';

Map<String, dynamic> _steps(int now) => {
  'steps': [
    for (final (i, (stage, name)) in const [('awaiting', 'Accepted'), ('working', 'Preparing'), ('on_the_way', 'On the way'), ('done', 'Delivered')].indexed)
      {'stage': stage, 'name': name, 'done': i <= now, if (i == now) 'now': true, if (i <= now) 'at': _at(7, 12 + i)},
  ],
};

void _sale() {
  testWidgets('film: story nneka', (t) async {
    late Film film;
    var started = false;
    final from = _t(7, 12);
    DateTime clock() => started ? from.add(Duration(milliseconds: (film.now * 1000).round())) : from;
    final api = YouApi();
    var state = '';
    var asked = false;
    final chat = {
      'id': 'c1', 'business': 'b1', 'name': 'Zuri Atelier', 'last': '', 'last_at': _at(7, 10), 'last_mine': false, 'unread': 0,
      'muted': false, 'archived': false, 'blocked': false, 'blocked_you': false, 'offers': 'no', 'ask_offers': false,
      'hours': {'open': true, 'line': 'Open now, closes at 19:00'}, 'typing': false,
    };
    Map<String, dynamic> msg(String id, bool mine, String body, int m) => {'id': id, 'mine': mine, 'kind': 'text', 'body': body, 'read_at': mine ? _at(7, m) : null, 'created_at': _at(7, m)};
    Map<String, dynamic> order() => {
      'id': 'n1', 'mine': false, 'kind': 'card', 'body': 'Order $_ref', 'read_at': null, 'created_at': _t(7, 12, 20).toIso8601String(),
      'card': {
        'type': 'order', 'reference': _ref, 'title': 'Order $_ref', 'line': '1 × $_dress',
        'status': switch (state) { 'sent' => 'received', 'accepted' => 'awaiting_payment', _ => 'accepted' },
        'total_kobo': 3000000,
        'due_kobo': state == 'accepted' || state == 'sent' ? 3000000 : 0,
        'paid_kobo': state == 'accepted' || state == 'sent' ? 0 : 3000000,
        if (state == 'accepted') ...{'pay_from_wallet': true, 'ways_to_pay': ['transfer', 'wallet']},
        if (state == 'paid' || state == 'way') 'paid_at': _at(7, 13),
        'order': switch (state) {
          'sent' => {'stage': 'to_accept', 'name': 'Waiting for them to accept', ..._steps(-1)},
          'accepted' => {'stage': 'awaiting', 'name': 'Accepted', ..._steps(0)},
          'paid' => {'stage': 'working', 'name': 'Preparing', ..._steps(1)},
          _ => {'stage': 'on_the_way', 'name': 'On the way', 'line': 'On the way with Emeka', 'rider': 'Emeka', ..._steps(2)},
        },
      },
    };
    final receipt = {
      'id': 'r1', 'mine': false, 'kind': 'card', 'body': 'Receipt RCT-2026-0042', 'read_at': null, 'created_at': _at(7, 13),
      'card': {
        'type': 'receipt', 'reference': 'RCT-2026-0042', 'title': 'Receipt RCT-2026-0042', 'line': 'order $_ref', 'status': 'paid', 'total_kobo': 3000000,
        'receipt': {
          'id': 'r-RCT-2026-0042', 'number': 'RCT-2026-0042', 'order_reference': _ref, 'amount_kobo': 3000000, 'total_kobo': 3000000, 'left_kobo': 0,
          'method': 'transfer', 'method_detail': 'Wema Bank', 'paid_at': _at(7, 13), 'voided': false, 'link': 'https://taskiem.ng/r/8KQ2-M4ZX',
        },
      },
    };
    var hello = false;
    List<Map<String, dynamic>> messages() => [
      msg('m0', false, 'New Ankara dresses are in, all sizes. ₦28,000 each.', 2),
      if (hello) msg('m1', true, 'Good morning! I want the gold one, size 12. Please deliver to Surulere.', 12),
      if (state.isNotEmpty) order(),
      if (state == 'paid' || state == 'way') receipt,
    ];
    api.routes['GET /v1/me/chats/c1'] = (_) => chat;
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': messages(), 'more': false};
    api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
    Map<String, dynamic> transfer() => {
      'order': _ref, 'reference': _ref, 'due_kobo': state == 'accepted' ? 3000000 : 0, 'state': state == 'accepted' ? (asked ? 'open' : 'none') : 'paid',
      if (asked) ...{
        'bank_name': 'Wema Bank', 'account_number': '7821004963', 'account_name': 'Taskiem / Zuri Atelier', 'amount_kobo': 3000000,
        'expires_at': _t(7, 42).toIso8601String(), if (state != 'accepted') 'paid_at': _at(7, 13),
      },
    };
    api.routes['GET /v1/me/chats/c1/orders/$_ref/transfer'] = (_) => transfer();
    api.routes['POST /v1/me/chats/c1/orders/$_ref/transfer'] = (_) {
      asked = true;
      return transfer();
    };
    final d = MyChatData(api.auth(), 'c1', follow: false, now: clock);
    await _show(t, MyChatScreen(data: d));
    film = Film.start(t, 'story-nneka');
    started = true;
    Future<void> now(String what, void Function() change, double hold) async {
      change();
      await t.runAsync(d.refresh);
      film.say(what);
      await film.play(hold);
    }

    film.say('open');
    await film.play(1.0);
    await now('asks', () => hello = true, 1.4);
    await now('sent', () => state = 'sent', 1.6);
    await now('accepted', () => state = 'accepted', 2.2);
    await _in(t, 3);
    final by = find.bySemanticsLabel(RegExp('^Pay by transfer'));
    film.say('bill');
    await film.tap(by.last, then: 0.4);
    await film.settle();
    await film.play(2.4);
    await now('paid', () => state = 'paid', 0.4);
    await film.settle();
    await film.play(2.4);
    await now('way', () => state = 'way', 0.4);
    await film.settle();
    await film.play(2.0);
    film.say('receipt');
    await film.tap(find.bySemanticsLabel(RegExp('^View receipt')).last, then: 0.8);
    await film.settle();
    await film.play(1.0);
    await film.finish();
  }, skip: !filming, timeout: _long);

  for (final there in [false, true]) {
    testWidgets('film: story orders $there', (t) async {
      Map<String, dynamic> row(String ref, String who, String items, int total, int h, int m, {bool itself = true, String payment = 'paid', String fulfilment = 'delivery'}) => {
        'reference': ref, 'kind': 'order', 'linked': false, 'stage': 'working', 'stage_name': 'Preparing', 'next': 'ready', 'next_name': 'Ready', 'who': who, 'items': items,
        'total_kobo': total, 'payment': payment, 'note': false, 'fulfilment': fulfilment, 'zone': '', 'place_id': 'p1', 'created_at': _at(h, m), 'accepted_by_itself': itself,
      };
      final rows = [
        if (there) row(_ref, 'Nneka Eze', '1 × $_dress', 3000000, 7, 12, payment: 'unpaid'),
        row('ZA-1041', 'Funke Adeyemi', '2 × Lace blouse', 3600000, 7, 4),
        row('ZA-1040', 'Halima Musa', '1 × Adire kaftan', 2400000, 6, 51, fulfilment: 'pickup'),
        row('ZA-1039', 'Tolu Bankole', '4 × Aso-ebi set', 18000000, 6, 30),
      ];
      final s = _shop('chats', 'Zuri Atelier', 'Zainab Yusuf', (req) async {
        if (req.method != 'GET') return null;
        return switch (req.url.path) {
          '/v1/orders/today' => _ok({'day': '2026-11-28', 'orders': rows.length + 2, 'total_kobo': (there ? 3000000 : 0) + 31000000, 'need_you': 0, 'stages': <Object>[]}),
          '/v1/orders/queue' => _ok({
            'stage': req.url.queryParameters['stage'] ?? 'working',
            'orders': (req.url.queryParameters['stage'] ?? 'working') == 'working' ? rows : <Object>[],
            'tabs': [
              for (final (stage, name, n) in [('to_accept', 'To accept', 0), ('working', 'Preparing', rows.length), ('ready', 'Ready', 0), ('on_the_way', 'On the way', 2), ('done', 'Done', 6)])
                {'stage': stage, 'name': name, 'orders': n, 'total_kobo': 0},
            ],
          }),
          '/v1/stock/purchases' => _ok({'purchases': <Object>[]}),
          '/v1/order-drafts' || '/v1/storefront/orders' || '/v1/trade-orders' => _ok({'orders': <Object>[]}),
          _ => null,
        };
      });
      await _show(t, OrdersTab(auth: s.chats.auth, now: () => _t(7, 12, 40)));
      await _still(t, there ? 'orders-b' : 'orders-a');
    }, skip: !filming, timeout: _long);
  }

  testWidgets('film: story matched', (t) async {
    final entry = {
      'id': 'E1', 'movement': 'E1', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 3000000, 'status': 'settled', 'channel': 'iswallet/taskiem',
      'reference': 'FT2611280071', 'when': _at(7, 13), 'description': 'From Nneka Eze', 'towards': 'order $_ref', 'to_match': false, 'statuses': 1,
    };
    final s = _shop('chats', 'Zuri Atelier', 'Zainab Yusuf', (req) async => req.url.path == '/v1/money/entries/E1'
        ? _ok({
            'revealed': false, 'payer': 'Nneka Eze', 'payer_account': '••6789',
            'entry': {
              ...entry, 'recorded_at': _at(7, 13), 'source': 'event',
              'history': [{'status': 'settled', 'kind': 'account_credit', 'amount_kobo': 3000000, 'at': _at(7, 13), 'source': 'event'}],
              'counts': [{'what': 'order', 'id': 'S1', 'number': _ref, 'amount_kobo': 3000000}],
            },
          })
        : null);
    await _show(t, MoneyTransactionPage(auth: s.chats.auth, id: 'E1', now: () => _t(7, 13, 20)));
    await _still(t, 'matched');
  }, skip: !filming, timeout: _long);

  for (final left in [12, 11]) {
    testWidgets('film: story stock $left', (t) async {
      Map<String, Object?> item(String id, String name, int n, String unit, int price, {int low = 5}) => {
        'id': id, 'name': name, 'unit': unit, 'category': '', 'count': n, 'cost_kobo': price ~/ 2, 'low_level': low, 'target_level': null, 'supplier_id': null, 'supplier': '',
        'group_of': '', 'group_name': '', 'code': '', 'low': n <= low, 'suggest': null, 'value_kobo': n * price ~/ 2, 'retired': false,
        'sold_as': [{'product_id': id, 'name': name, 'uses': 1, 'price_kobo': price, 'variant': null, 'available': true}],
      };
      final items = [
        item('dress', _dress, left, 'pieces', 2800000),
        item('lace', 'Lace blouse', 18, 'pieces', 1800000),
        item('adire', 'Adire kaftan', 9, 'pieces', 2400000),
        item('asoebi', 'Aso-ebi set', 22, 'sets', 4500000),
      ];
      final s = _shop('chats', 'Zuri Atelier', 'Zainab Yusuf', (req) async {
        if (req.method != 'GET') return null;
        return switch (req.url.path) {
          '/v1/stock/stock-items' => _ok({'keeps_stock': true, 'value_kobo': items.fold<int>(0, (n, i) => n + (i['value_kobo']! as int)), 'low': 0, 'items': items}),
          '/v1/stock/sales' => _ok({'day': '2026-11-28', 'total_kobo': left == 11 ? 34000000 : 31000000, 'by_how': {'transfer': left == 11 ? 34000000 : 31000000}, 'count': left == 11 ? 9 : 8, 'waiting': 0, 'top': <Object>[], 'unsold': <Object>[], 'sales': <Object>[]}),
          '/v1/stock/shrinkage' => _ok({'from': '2026-11-01', 'to': '2026-11-28', 'received': 0, 'sold': 0, 'lost': 0, 'lost_kobo': 0, 'items': <Object>[]}),
          '/v1/stock/counts' => _ok({'counts': <Object>[]}),
          '/v1/stock/settings' => _ok({'settings': {'purchase_limit_kobo': null, 'count_limit_kobo': null}}),
          '/v1/stock/movements' => _ok({'movements': <Object>[]}),
          '/v1/stock/suppliers' => _ok({'suppliers': <Object>[], 'settings': {'purchase_limit_kobo': null}}),
          '/v1/stock/purchases' => _ok({'purchases': <Object>[]}),
          '/v1/stock' => _ok({'keeps_stock': true, 'catalogue': 'Products', 'items': [for (final i in items) {'id': i['id'], 'name': i['name'], 'available': true, 'stock': i['count'], 'unit': i['unit'], 'low': false, 'price_kobo': 2800000}]}),
          _ => null,
        };
      });
      await _show(t, StockPage(auth: s.chats.auth));
      final row = find.text(_dress);
      if (row.evaluate().isNotEmpty) {
        await Scrollable.ensureVisible(t.element(row.first), alignment: .35);
        await t.pump();
      }
      await _still(t, 'stock-$left');
    }, skip: !filming, timeout: _long);
  }

  testWidgets('film: story settings', (t) async {
    final place = {'id': 'p1', 'name': 'Main', 'pickup': true, 'zones': <String>[], 'main': true, 'auto_accept': false};
    final s = _shop('chats', 'Zuri Atelier', 'Zainab Yusuf', (req) async {
      switch ((req.method, req.url.path)) {
        case ('GET', '/v1/order-settings'):
          return _ok({
            'settings': {'working_on': true, 'working_name': 'Preparing', 'ready_on': true, 'ready_name': 'Ready', 'on_the_way_on': true, 'on_the_way_name': 'On the way', 'day_end': '22:00', 'take_idle_minutes': 30},
            'stages': [for (final (a, b) in const [('working', 'Preparing'), ('ready', 'Ready'), ('on_the_way', 'On the way')]) {'stage': a, 'name': b}],
            'places': [place], 'zones': ['Surulere', 'Yaba'],
          });
        case ('PUT', '/v1/order-places/p1'):
          place.addAll((jsonDecode(req.body) as Map).cast<String, Object>());
          return _ok({'places': [place]});
      }
      return null;
    });
    await _show(t, OrdersSettingsPage(auth: s.chats.auth));
    final film = Film.start(t, 'story-settings');
    await film.settle();
    film.say('off');
    await film.play(1.6);
    film.say('on');
    await film.tap(find.bySemanticsLabel(RegExp('^Accept every order by itself')).last, then: 0.5);
    await film.play(3.2);
    await film.finish();
    expect(place['auto_accept'], isTrue);
  }, skip: !filming, timeout: _long);
}

// ---- phones, on an invoice
void _phones() {
  testWidgets('film: story phones', (t) async {
    const link = '3af349e2-b776-4306-bdb8-10df59687c55';
    Map<String, Object?> text(String id, bool mine, String body, int m) => {'id': id, 'link': link, 'mine': mine, 'kind': 'text', 'body': body, 'sender_name': mine ? 'Ikenna' : 'Mr Okoro', 'created_at': _at(9, m), 'read_at': _at(9, m)};
    Map<String, Object?> card(String id, Map<String, Object?> c, int m) => {'id': id, 'link': link, 'mine': true, 'kind': 'card', 'card': c, 'sender_name': 'Ikenna', 'created_at': _at(9, m), 'read_at': _at(9, m)};
    var paid = false, said = false;
    List<Map<String, Object?>> thread() => [
      text('t1', false, 'Please I need 4 of the Techline X9 for the office.', 20),
      card('i1', {'doc': 'invoice', 'event': 'bill', 'reference': 'INV-0014', 'id': 'INV-0014', 'amount_kobo': 120000000}, 24),
      if (said) text('t2', false, 'I have sent the money.', 31),
      if (paid) card('p1', {'doc': 'invoice', 'event': 'transfer_paid', 'reference': 'INV-0014', 'id': 'INV-0014', 'amount_kobo': 120000000}, 34),
      if (paid)
        card('r1', {
          'doc': 'receipt', 'event': 'issued', 'reference': 'RCT-2026-0117', 'id': 'r-RCT-2026-0117', 'amount_kobo': 120000000, 'note': 'Okoro & Sons paid ₦1,200,000 by transfer',
          'receipt': {
            'id': 'r-RCT-2026-0117', 'number': 'RCT-2026-0117', 'invoice_id': 'i-INV-0014', 'invoice_number': 'INV-0014', 'amount_kobo': 120000000, 'total_kobo': 120000000, 'left_kobo': 0,
            'method': 'transfer', 'method_detail': 'Wema Bank', 'paid_at': _at(9, 34), 'voided': false, 'link': 'https://taskiem.ng/r/5TQ8-K2WN',
          },
        }, 34),
    ];
    final s = _shop('chat-tunde', 'Techline Gadgets', 'Ikenna Obi', (req) async {
      if (req.method == 'GET' && req.url.path == '/v1/link-chats/$link/messages') return _ok({'messages': thread()});
      if (req.method == 'GET' && req.url.path == '/v1/links') {
        return _ok({
          'sent': <Object>[],
          'links': [
            {'id': link, 'business': 'b-okoro', 'name': 'Okoro & Sons', 'state': 'active', 'role': 'customer', 'asked_by_us': true, 'requested_at': _at(6, 0), 'expires_at': '2026-12-28T06:00:00Z', 'answered_at': _at(6, 5)},
          ],
        });
      }
      return null;
    }, now: _t(9, 35));
    s.chats.load();
    final row = (s.f.json('/v1/link-chats')['conversations'] as List).firstWhere((c) => (c as Map)['link'] == link) as Map;
    final d = ConversationData(s.chats, LinkConversation.fromJson({...row.cast<String, dynamic>(), 'name': 'Okoro & Sons', 'logo': false}), follow: false);
    await _show(t, ConversationScreen(data: d));
    final film = Film.start(t, 'story-phones');
    await film.settle();
    film.say('invoice');
    await film.play(1.0);
    said = true;
    await t.runAsync(d.refresh);
    film.say('said');
    await film.play(2.0);
    paid = true;
    await t.runAsync(d.refresh);
    film.say('receipt');
    await film.play(2.6);
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: story phones money', (t) async {
    final s = _shop('chats', 'Techline Gadgets', 'Ikenna Obi', (req) async => req.url.path == '/v1/money/entries/E2'
        ? _ok({
            'revealed': false, 'payer': 'Okoro & Sons', 'payer_account': '••2210',
            'entry': {
              'id': 'E2', 'movement': 'E2', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 120000000, 'status': 'settled', 'channel': 'iswallet/taskiem',
              'reference': 'FT2611280934', 'when': _at(9, 34), 'description': 'From Okoro & Sons', 'towards': 'invoice INV-0014', 'to_match': false, 'statuses': 1,
              'recorded_at': _at(9, 34), 'source': 'event',
              'history': [{'status': 'settled', 'kind': 'account_credit', 'amount_kobo': 120000000, 'at': _at(9, 34), 'source': 'event'}],
              'counts': [{'what': 'invoice', 'id': 'I14', 'number': 'INV-0014', 'amount_kobo': 120000000}],
            },
          })
        : null);
    await _show(t, MoneyTransactionPage(auth: s.chats.auth, id: 'E2', now: () => _t(9, 35)));
    await _still(t, 'phones-money');
  }, skip: !filming, timeout: _long);
}

// ---- goods on credit
void _bulk() {
  testWidgets('film: story owing', (t) async {
    owingNow = () => _t(8, 0);
    Map<String, dynamic> owes(String id, String name, int kobo, {int open = 1, int late = 0, bool soon = false, required String due}) =>
        {'customer_id': 'key:$id', 'name': name, 'owed_kobo': kobo, 'open': open, 'days_late': late, 'due_soon': soon, 'credit_kobo': 0, 'oldest_due': due};
    final list = [
      owes('1', 'Sadiq Stores', 48000000, open: 2, late: 9, due: '2026-11-19'),
      owes('2', 'Iya Bose Provisions', 21500000, late: 4, due: '2026-11-24'),
      owes('3', 'Kano Road Mini Mart', 36000000, late: 1, due: '2026-11-27'),
      owes('4', 'Blessed Hands Shop', 17500000, soon: true, due: '2026-11-30'),
      owes('5', 'Okafor and Sons', 62000000, open: 3, due: '2026-12-08'),
      owes('6', 'Mama Khadija', 9500000, due: '2026-12-10'),
    ];
    final s = _shop('chats', 'Gwarzo Distributors', 'Aminu Gwarzo', (req) async => req.url.path == '/v1/debtors'
        ? _ok({'debtors': list, 'total_kobo': list.fold<int>(0, (n, d) => n + (d['owed_kobo'] as int)), 'can_merge': false, 'revealed': false, 'merges': <Object>[]})
        : null);
    await _show(t, WhoOwesPage(auth: s.chats.auth));
    await _still(t, 'owing');
  }, skip: !filming, timeout: _long);
}

// ---- the kitchen, its rice and its supplier
void _kitchen() {
  testWidgets('film: story kitchen', (t) async {
    var state = 'open';
    Map<String, dynamic> msg() => {
      'id': 'a1', 'channel': 'web', 'inbound': false, 'kind': 'text', 'text': 'Approve this?', 'created_at': _at(6, 0),
      'approval': {
        'run_id': 'r1', 'step_id': 'approve', 'step_name': 'Approve the orders', 'workflow': 'Reorder from linked suppliers', 'summary': 'Reorder', 'state': state, 'expires_at': '2026-11-29T06:00:00Z',
        'reorder': {
          'when': 'Every morning', 'items': 1, 'total_kobo': 82000000, 'not_listed': '',
          'orders': [
            {'business': 'Bayo Rice Mills', 'lines': [{'name': 'Rice, 25kg bag', 'quantity': 20}], 'total_kobo': 82000000, 'pay': 'later', 'terms_days': 14, 'left_kobo': 85000000, if (state == 'approved') 'status': 'sent'},
          ],
        },
      },
    };
    final s = _shop('chat-taskiem', 'Ada’s Kitchen', 'Ada Obi', (req) async {
      final p = req.url.path;
      if (req.method == 'POST' && p.contains('/approvals/')) {
        state = 'approved';
        return _ok({'status': 'approved'});
      }
      if (req.method != 'GET') return null;
      return switch (p) {
        '/v1/taskiem-chat' => _ok({'messages': req.url.queryParameters.containsKey('after') ? <Object>[] : [msg()], 'more': false}),
        '/v1/chat-alerts' => _ok({
          'alerts': [
            if (state == 'open')
              {'key': 'low_stock:rice', 'kind': 'low_stock', 'at': _at(5, 58), 'title': 'Rice, 25kg bag, is running low', 'line': '4 left · you reorder at 10', 'id': 'si-rice'},
          ],
        }),
        '/v1/chat-briefing' => _ok({'ready': false, 'put_off': true, 'day': '2026-11-28', 'key': 'briefing:2026-11-28'}),
        '/v1/chat-refs' => _ok({'refs': <Object>[]}),
        _ => null,
      };
    }, now: _t(6, 5));
    s.chats.load();
    await _show(t, TaskiemScreen(data: TaskiemData(s.chats, follow: false)));
    final film = Film.start(t, 'story-kitchen');
    await film.settle();
    film.say('ready');
    await film.play(2.6);
    film.say('yes');
    await film.tap(find.text('Approve').last, then: 0.8);
    await film.settle();
    film.say('sent');
    await film.play(3.0);
    await film.finish();
    expect(state, 'approved');
  }, skip: !filming, timeout: _long);

  testWidgets('film: story smarto', (t) async {
    final was = chatNow;
    addTearDown(() => chatNow = was);
    chatNow = _t(12, 10);
    final parts = [
      for (final (id, name, kind, group, label, hint) in const [
        ('b1', 'bayo-gtb', 'bank_account', 'account', 'GTB', 'GTBank ••2290'),
        ('b2', 'bayo-mtn', 'person', 'phone', 'MTN', '••7712'),
        ('b3', 'bayo-mill', 'place', 'address', 'Mill', 'Km 4, Ofada Road'),
      ])
        {'id': id, 'name': name, 'kind': kind, 'group': group, 'label': label, 'hint': hint, 'main': true},
    ];
    final world = SavedWorld();
    final w = await openBisiChat(t, world: world, business: 'Ada’s Kitchen');
    world.mine.clear();
    world.business
      ..clear()
      ..add({
        ...savedThing('b-bayo', 'business', 'smart', 'bayo', 'Bayo Rice Mills', 'GTB · MTN · Mill', {}),
        'parts': [for (final p in parts) {...p, 'title': 'Bayo Rice Mills'}],
      });
    w.pay('p1', bisiPayment('p1', payee: 'Bayo Rice Mills', name: 'BAYO RICE MILLS', bank: 'Guaranty Trust Bank', account: '••2290', kobo: 82000000, purpose: '', savedId: 'b1'));
    w.script.add(Turn('Pay ₦820,000 to @bayo', [
      {'channel': 'web', 'inbound': false, 'kind': 'pay_ready', 'payment': 'p1', 'payment_kind': 'transfer', 'payment_status': 'prepared', 'text': 'Ready to pay ₦820,000 to Bayo Rice Mills, Guaranty Trust Bank ••2290.\nThe fee shows after paying.\nBalance after: ₦1,214,000.'},
    ]));
    final film = Film.start(t, 'story-smarto');
    await film.hold(0.3);
    await film.tap(find.text('Taskiem').first, then: 1.0);
    await film.settle();
    film.say('chat');
    await film.hold(0.6);
    final box = chatBox(t);
    await film.tap(box, then: 0.2);
    film.say('type');
    const words = 'Pay ₦820,000 to @bayo';
    for (var i = 1; i <= words.length; i++) {
      final c = words[i - 1];
      await film.keyboard(true, kind: '0123456789@₦,'.contains(c) ? 'symbols' : 'text');
      await film.key(c, TextEditingValue(text: words.substring(0, i), selection: TextSelection.collapsed(offset: i)), box);
      await film.play(0.075);
    }
    await film.hold(0.8);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    film.say('answer');
    await film.hold(3.0);
    await film.finish();
    expect(w.unexpected, isEmpty);
  }, skip: !filming, timeout: _long);
}

// ---- still the boss, and the night
void _boss() {
  testWidgets('film: story boss', (t) async {
    var open = true;
    final s = _shop('chat-taskiem', 'Ada’s Kitchen', 'Ada Obi', (req) async {
      if (req.method == 'POST' && req.url.path.startsWith('/v1/approvals/')) {
        open = false;
        return _ok({});
      }
      if (req.method != 'GET') return null;
      return switch (req.url.path) {
        '/v1/chat-alerts' => _ok({
          'alerts': [
            if (open)
              {
                'key': 'approval:r1/ok', 'kind': 'approval', 'at': _at(14, 15), 'title': 'Pay Polar Freezers ₦450,000', 'line': 'Asked by Tunde · Pay a supplier', 'id': 'r1', 'who': 'Tunde (cashier)',
                'approval': {
                  'run_id': 'r1', 'step_id': 'ok', 'step_name': 'Pay Polar Freezers ₦450,000', 'workflow': 'Pay a supplier', 'environment': 'prod', 'role': 'owner', 'required': 1, 'approvals': 0,
                  'level': 1, 'levels': 1, 'step_up': null, 'policy': null, 'sole_approver': true, 'requested_at': _at(14, 15), 'timeout_at': null,
                  'subject': {'account_name': 'Polar Freezers', 'bank': 'Guaranty Trust Bank', 'account_number': '0123456789', 'amount_kobo': 45000000}, 'first_payment': false,
                },
              },
          ],
        }),
        '/v1/taskiem-chat' => _ok({'messages': <Object>[]}),
        '/v1/chat-briefing' => _ok({'ready': false, 'day': '2026-11-28', 'key': 'briefing:2026-11-28', 'put_off': true, 'part': 'afternoon', 'now': '15:16'}),
        _ => null,
      };
    }, now: _t(14, 16));
    s.chats.load();
    await _show(t, TaskiemScreen(data: TaskiemData(s.chats, follow: false)));
    final film = Film.start(t, 'story-boss');
    await film.settle();
    film.say('waits');
    await film.play(1.5);
    film.say('yes');
    await film.tap(find.bySemanticsLabel(RegExp('^Approve: Pay Polar')), then: 1.0);
    await film.settle();
    film.say('sheet');
    await film.play(1.8);
    film.say('approved');
    await film.tap(find.descendant(of: find.byType(ApproveSheet), matching: find.bySemanticsLabel(RegExp('^Approve'))).last, then: 1.0);
    await film.settle();
    await film.play(1.5);
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: story night', (t) async {
    final leaks = {
      'leaks': [
        {'id': 'K1', 'kind': 'rider_owes', 'amount_kobo': 1850000, 'detail': 'Musa collected ₦18,500 at the door and has not handed it in', 'status': 'open', 'opened_at': _at(16, 40)},
        {'id': 'K2', 'kind': 'fee', 'amount_kobo': 120000, 'detail': 'a fee of ₦1,200 above the agreed rate', 'status': 'open', 'opened_at': _at(15, 5)},
      ],
      'totals': {'open': 2, 'open_kobo': 1970000, 'recovered_kobo': 0},
    };
    final s = _shop('chats', 'Ada’s Kitchen', 'Ada Obi', (req) async {
      if (req.method != 'GET') return null;
      return switch (req.url.path) {
        '/v1/money/summary' => _ok({
          'from': '2026-11-28', 'to': '2026-11-28', 'in_settled_kobo': 41280000, 'in_pending_kobo': 0, 'out_settled_kobo': 13650000, 'out_pending_kobo': 0, 'fees_kobo': 214000, 'fee_rate_bp': 52,
          'channels': [
            {'channel': 'iswallet/taskiem', 'in_settled_kobo': 33430000, 'in_pending_kobo': 0, 'out_settled_kobo': 11200000, 'out_pending_kobo': 0, 'fees_kobo': 214000, 'movements': 58},
            {'channel': 'cash', 'in_settled_kobo': 7850000, 'in_pending_kobo': 0, 'out_settled_kobo': 2450000, 'out_pending_kobo': 0, 'fees_kobo': 0, 'movements': 21},
          ],
          'invoices_paid': 3, 'invoices_paid_kobo': 9600000, 'leaks_opened': 2, 'leaks_opened_kobo': 1970000, 'leaks_open': 2, 'leaks_open_kobo': 1970000, 'recovered_kobo': 0, 'unit': 'hour',
          'buckets': [
            for (final (h, a, b) in const [(8, 12, 0), (9, 26, 22), (10, 31, 0), (11, 48, 35), (12, 74, 0), (13, 66, 18), (14, 39, 0), (15, 28, 40), (16, 34, 0), (17, 55, 22)])
              {'from': _at(h, 0), 'in_settled_kobo': a * 100000, 'out_settled_kobo': b * 100000, 'payments': a ~/ 6},
          ],
          'riders': <Object>[],
        }),
        '/v1/money/spending' => _ok({'from': '2026-11-28', 'to': '2026-11-28', 'total_kobo': 13650000, 'labels': <Object>[], 'unlabelled_kobo': 0, 'unlabelled': 0}),
        '/v1/money/entries' => _ok({'entries': <Object>[], 'totals': {'count': 0, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0}, 'channels': <Object>[]}),
        '/v1/money/settlements' => _ok({'settlements': <Object>[], 'more': false, 'held': <Object>[], 'sources': <Object>[]}),
        '/v1/money/unmatched' => _ok({'payments': <Object>[]}),
        '/v1/money/leaks' => _ok(leaks),
        '/v1/money/statement-waiting' => _ok({'lines': <Object>[]}),
        '/v1/money/statement-format' => _ok({'columns': null}),
        '/v1/money/fee-rates' => _ok({'fee_rates': <Object>[]}),
        _ => null,
      };
    });
    await _show(t, MoneyPage(auth: s.chats.auth, now: () => _t(20, 40)));
    await _still(t, 'night');
    await _show(t, MoneyLeaksPage(auth: s.chats.auth));
    await _still(t, 'leaks');
  }, skip: !filming, timeout: _long);
}

void main() {
  setUpAll(loadFonts);
  _sale();
  _phones();
  _bulk();
  _kitchen();
  _boss();
}
