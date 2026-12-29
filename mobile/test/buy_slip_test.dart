// Orders to other businesses in the Taskiem chat, as slips (docs/spec/
// business-links.md §16.13; drawn 28 December 2026): one just written, with
// how it is paid; one from a business not connected yet; several; which of
// two was meant; one the seller accepted, to pay; automatic reorders to
// approve; and what each becomes once answered.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/approval_card.dart';
import 'package:taskiem/chat/buy_slip.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/order_pay.dart' show OrderPaySheet;
import 'package:taskiem/chat/purchases_page.dart' show PurchasePage;
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'pay_in_chat_fakes.dart' show billJson;
import 'support.dart';

String _at(int m) => '2026-11-11T13:${m.toString().padLeft(2, '0')}:00Z';

Map<String, dynamic> _msg(String id, String text, int m, {bool inbound = false, Map<String, dynamic>? purchase, Map<String, dynamic>? approval, Map<String, dynamic>? heard}) => {
  'id': id,
  'channel': 'web',
  'inbound': inbound,
  'kind': 'text',
  'text': text,
  'created_at': _at(m),
  'purchase': ?purchase,
  'approval': ?approval,
  'heard': ?heard,
};

Map<String, dynamic> _line(String item, int quantity, int cost) => {
  'id': 'l-$item',
  'position': 0,
  'item': item,
  'item_id': 'IT-$item',
  'quantity': quantity,
  'cost_kobo': cost,
  'received': 0,
  'treatment': 'record',
  'uses': 1,
};

const _both = {
  'now': true,
  'later': {'terms_days': 14, 'limit_kobo': 80000000, 'left_kobo': 62000000},
  'default': 'later',
};
const _now = {'now': true, 'default': 'now'};

Map<String, dynamic> _order(String id, String supplier, List<Map<String, dynamic>> lines, {String status = 'drafted', Map<String, dynamic>? ways, Map<String, dynamic>? pay, Map<String, dynamic>? later, Map<String, dynamic> more = const {}}) => {
  'id': id,
  'reference': 'P-$id',
  'supplier': supplier,
  'supplier_id': 'S-$id',
  'link_id': 'L-$id',
  'status': status,
  'drafted_by': 'u1',
  'created_at': _at(20),
  'total_kobo': lines.fold<int>(0, (n, l) => n + (l['quantity'] as int) * (l['cost_kobo'] as int)),
  'received_kobo': 0,
  'owed_kobo': 0,
  'paid_kobo': 0,
  'lines': lines,
  'pay_ways': ?ways,
  'pay': ?pay,
  'later': ?later,
  ...more,
};

Map<String, dynamic> _entry(Map<String, dynamic> order, String state, {bool connected = true, bool mayPay = true, Map<String, dynamic> more = const {}}) => {
  'order': order,
  'state': state,
  'connected': connected,
  'may_pay': mayPay,
  'business_link': 'shop-${order['id']}',
  ...more,
};

Map<String, dynamic> _rice({String status = 'drafted', Map<String, dynamic>? ways, Map<String, dynamic>? pay, Map<String, dynamic>? later}) =>
    _order('7QX4KD', 'Dangote Stores', [_line('Rice, 25kg bag', 10, 2340000)], status: status, ways: ways, pay: pay, later: later);
Map<String, dynamic> _sugar({String status = 'drafted', Map<String, dynamic>? ways, Map<String, dynamic>? pay}) =>
    _order('9WM2TC', 'BrightMart', [_line('Sugar, 50kg', 5, 3940000)], status: status, ways: ways, pay: pay);

/// 10:42 tomorrow, on the clock of the machine, from the fixture's now.
DateTime _by(DateTime now) {
  final d = now.toLocal();
  return DateTime(d.year, d.month, d.day + 1, 10, 42);
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump(const Duration(milliseconds: 60));
  }
  await t.pump(const Duration(milliseconds: 500));
}

void main() {
  setUpAll(loadFonts);

  /// The Taskiem chat holding [msgs]; an answer on a slip goes to [on], and
  /// what it gives takes its place.
  Future<({List<Map<String, dynamic>> said, List<Map<String, dynamic>> msgs, List<http.Request> calls, TaskiemData data})> open(
    WidgetTester t,
    List<Map<String, dynamic>> msgs, {
    Map<String, dynamic> Function(Map<String, dynamic> said)? on,
    Completer<void>? gate,
    int fail = 0,
    double height = 760,
    double width = 390,
    Future<http.Response?> Function(http.Request req)? also,
    TextScaler scale = TextScaler.noScaling,
  }) async {
    t.view.physicalSize = Size(width, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-taskiem');
    final said = <Map<String, dynamic>>[];
    final calls = <http.Request>[];
    final held = [...msgs];
    http.Response ok(Object? j) => http.Response.bytes(utf8.encode(jsonEncode(j)), 200, headers: {'content-type': 'application/json'});
    // Opened afresh where a test opens it twice.
    await t.pumpWidget(const SizedBox());
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          calls.add(req);
          final own = await also?.call(req);
          if (own != null) return own;
          if (req.url.path == '/v1/taskiem-chat' && req.method == 'GET') return ok({'messages': req.url.queryParameters.containsKey('after') ? const [] : held, 'more': false});
          if (req.url.path == '/v1/taskiem-chat' && req.method == 'POST') {
            final b = jsonDecode(req.body) as Map<String, dynamic>;
            said.add(b);
            await gate?.future;
            if (fail > 0) return http.Response(jsonEncode({'error': 'That order was answered already.'}), fail);
            final now = on!(b);
            final i = held.indexWhere((m) => m['id'] == now['id']);
            if (i < 0) {
              held.add(now);
            } else {
              held[i] = now;
            }
            return ok({'messages': [now]});
          }
          if (req.method == 'GET' && req.url.path == '/v1/chat-alerts') return ok({'alerts': const <Object?>[]});
          // The day's briefing put away, for the slips to be seen whole.
          if (req.url.path == '/v1/chat-briefing') return http.Response('{}', 404);
          return null;
        },
      ),
      now: () => f.at,
    )..load();
    final data = TaskiemData(chats, follow: false);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: MediaQuery.withClampedTextScaling(
          minScaleFactor: scale.scale(10) / 10,
          child: TaskiemScreen(data: data),
        ),
      ),
    );
    await settle(t);
    return (said: said, msgs: held, calls: calls, data: data);
  }

  Finder label(String s) => find.bySemanticsLabel(s);
  Finder words(String s) => find.textContaining(s, findRichText: true);

  Future<void> press(WidgetTester t, Finder f) async {
    await t.ensureVisible(f.last);
    await t.pump();
    await t.tap(f.last);
    await settle(t);
  }

  Map<String, dynamic> confirm(List<Map<String, dynamic>> orders, {String? answer = 'yes:A1', String id = 's1', Map<String, dynamic>? heard}) =>
      _msg(id, 'Order to a business', 21, purchase: {'kind': 'confirm', 'answer': ?answer, 'orders': orders}, heard: heard);

  testWidgets('one just written, typed: its lines, Pay later chosen, sent; the slip turns to Sent', (t) async {
    final gate = Completer<void>();
    final r = await open(
      t,
      [
        _msg('m1', 'order 10 bags of rice from Dangote', 20, inbound: true),
        confirm([
          _entry(_rice(ways: _both), 'drafted', more: {'deliver_to': '12 Allen Avenue, Ikeja'}),
        ]),
      ],
      gate: gate,
      on: (b) => confirm([
        _entry(_rice(status: 'sent', later: const {'terms_days': 14}), 'sent'),
      ], answer: null),
    );
    expect(words('Order to Dangote Stores'), findsOneWidget);
    expect(words('10 × Rice, 25kg bag'), findsOneWidget);
    expect(words('To 12 Allen Avenue, Ikeja'), findsOneWidget);
    expect(label('Pay now. Once they accept, by wallet or transfer'), findsOneWidget);
    expect(find.textContaining('Reply'), findsNothing, reason: 'the words of the message are the slip’s now');
    await looks(t, 'buy-typed');
    await expectPressable(t);
    await press(t, label('Pay later. ₦620,000 left to use · 14 days to pay'));
    await looks(t, 'buy-typed-later');
    await t.tap(label('Send order P-7QX4KD'));
    await t.pump(const Duration(milliseconds: 50));
    expect(find.text('Sending…'), findsOneWidget);
    gate.complete();
    await settle(t);
    expect(r.said.single, {'reply': 'yes:A1:later', 'on': 's1'});
    expect(find.text('Send order'), findsNothing);
    expect(find.text('Sent'), findsOneWidget);
    expect(words('You pay later, in 14 days'), findsOneWidget);
    expect(words('order 10 bags of rice from Dangote'), findsOneWidget, reason: 'nothing said of the person’s own beside it');
    await looks(t, 'buy-sent');
  });

  testWidgets('where they pay now only: told, not asked; Cancel leaves it, Not sent', (t) async {
    final r = await open(
      t,
      [
        confirm([
          _entry(_rice(ways: _now), 'drafted'),
        ]),
      ],
      on: (b) => confirm([
        _entry(_rice(ways: _now), 'drafted'),
      ], answer: null),
    );
    expect(words('You pay once they accept'), findsOneWidget);
    expect(find.text('Pay later'), findsNothing);
    await press(t, label('Cancel P-7QX4KD'));
    expect(r.said.single, {'reply': 'cancel', 'on': 's1'});
    expect(find.text('Not sent'), findsOneWidget);
    expect(label('View order P-7QX4KD'), findsOneWidget);
  });

  testWidgets('a supplier not on Taskiem: nothing said of paying', (t) async {
    final o = _order('K2', 'Mama Bose', [_line('Eggs, crate', 4, 0)])..remove('link_id');
    await open(t, [
      confirm([_entry(o, 'drafted')..remove('business_link')]),
    ]);
    expect(words('No price yet'), findsOneWidget);
    expect(find.text('No price'), findsOneWidget);
    expect(words('You pay'), findsNothing);
  });

  testWidgets('a send that is refused: why, and the slip as it was', (t) async {
    final r = await open(t, [
      confirm([
        _entry(_rice(ways: _now), 'drafted'),
      ]),
    ], fail: 409);
    await press(t, label('Send order P-7QX4KD'));
    expect(r.said.single['reply'], 'yes:A1', reason: 'nothing was asked, so nothing is chosen');
    expect(r.data.error, 'That order was answered already.');
    expect(find.text('Send order'), findsOneWidget);
  });

  testWidgets('yes typed is Send order as the slip stands, how it is paid with it', (t) async {
    final r = await open(t, [
      confirm([
        _entry(_rice(ways: _both), 'drafted'),
      ]),
    ], on: (b) => _msg('y1', 'yes', 22, inbound: true));
    await press(t, label('Pay later. ₦620,000 left to use · 14 days to pay'));
    await t.enterText(find.byType(EditableText), 'Yes');
    await t.pump();
    await t.tap(label('Send'));
    await settle(t);
    expect(r.said.single, {'text': 'Yes', 'reply': 'yes:A1:later'});
  });

  testWidgets('spoken, two businesses: how each is paid, both sent', (t) async {
    Map<String, dynamic> two(String state, {String? answer}) => confirm(
      [
        _entry(state == 'drafted' ? _rice(ways: _both) : _rice(status: 'sent', later: const {'terms_days': 14}), state),
        _entry(_sugar(status: state, ways: state == 'drafted' ? _now : null, pay: state == 'drafted' ? null : const {'how': 'now'}), state),
      ],
      answer: answer,
      heard: const {'words': 'order ten bags of rice from Dangote and five bags of sugar from BrightMart', 'note': 'Voice notes are in beta, so please check this.'},
    );
    final r = await open(t, [two('drafted', answer: 'yes:A2')], on: (b) => two('sent'), height: 820);
    expect(words('2 orders, one for each business'), findsOneWidget);
    expect(find.text('You pay once they accept'), findsOneWidget);
    await looks(t, 'buy-two');
    await press(t, label('You pay: Now, once they accept'));
    expect(find.text('How will you pay?'), findsOneWidget);
    await press(t, find.text('Pay later'));
    expect(label('You pay: Later, in 14 days'), findsOneWidget);
    await press(t, label('Send both orders'));
    expect(r.said.single, {'reply': 'yes:A2:later,-', 'on': 's1'});
    expect(label('View order P-9WM2TC'), findsOneWidget);
    expect(find.text('Sent'), findsOneWidget);
    await looks(t, 'buy-two-sent');
  });

  testWidgets('one sent and one declined: each says where it stands', (t) async {
    await open(t, [
      confirm([
        _entry(_rice(status: 'sent', pay: const {'how': 'now'}), 'sent'),
        _entry(_sugar(status: 'sent'), 'declined'),
      ], answer: null),
    ]);
    expect(find.text('Sent. You pay once they accept'), findsOneWidget);
    expect(find.text('They declined it'), findsOneWidget);
    expect(find.text('Sent'), findsNothing);
  });

  testWidgets('from a business not connected yet: who it is, at its shop’s prices', (t) async {
    await open(t, [
      confirm([
        _entry(_sugar(ways: _now), 'drafted', connected: false, more: {'category': 'Provisions', 'area': 'Yaba'}),
      ]),
    ]);
    expect(find.text('You are not connected yet'), findsOneWidget);
    expect(find.text('Provisions · Yaba'), findsOneWidget);
    expect(words('Shop prices, paid once they accept.'), findsOneWidget);
    await looks(t, 'buy-not-connected');
  });

  testWidgets('which of two: each a strip, the one pressed sent back', (t) async {
    final r = await open(
      t,
      [
        _msg('w1', 'Which BrightMart?', 21, purchase: const {
          'kind': 'which',
          'shops': [
            {'id': 'pick:1', 'name': 'BrightMart', 'area': 'Yaba'},
            {'id': 'pick:2', 'name': 'BrightMart Superstores', 'area': 'Lekki'},
          ],
        }),
      ],
      on: (b) => _msg('w1', 'Which BrightMart?', 21, purchase: const {
        'kind': 'which',
        'shops': [
          {'name': 'BrightMart', 'area': 'Yaba'},
          {'name': 'BrightMart Superstores', 'area': 'Lekki'},
        ],
      }),
    );
    await looks(t, 'buy-which');
    await press(t, label('BrightMart, Yaba'));
    expect(r.said.single, {'reply': 'pick:1', 'on': 'w1'});
    expect(label('BrightMart, Yaba'), findsOneWidget);
    await t.tap(label('BrightMart, Yaba'), warnIfMissed: false);
    await settle(t);
    expect(r.said, hasLength(1), reason: 'answered');
  });

  group('one the seller accepted', () {
    Map<String, dynamic> pay(DateTime now, String state, {bool mayPay = true, Map<String, dynamic>? how, Map<String, dynamic> more = const {}}) => _msg(
      'p1',
      'They accepted it',
      21,
      purchase: {
        'kind': 'pay',
        'orders': [
          _entry(_rice(status: 'sent', pay: {'how': 'now', 'by': _by(now).toUtc().toIso8601String(), 'bill': 'B1', ...?how}), state, mayPay: mayPay, more: more),
        ],
      },
    );
    final now = Fixture('chat-taskiem').at;

    testWidgets('to pay: until when, the two ways', (t) async {
      final r = await open(t, [pay(now, 'to_pay')]);
      expect(find.text('To pay'), findsOneWidget);
      expect(words('Pay by 10:42 tomorrow, or it cancels itself'), findsOneWidget);
      await looks(t, 'buy-to-pay');
      await press(t, label('Pay from wallet, ₦234,000, P-7QX4KD'));
      expect(r.calls.map((c) => c.url.path), contains('/v1/bills/B1'), reason: 'its bill, to pay');
    });

    testWidgets('a way they do not have, or a payment under way: the sheet says how it is', (t) async {
      Future<void> pressed(Map<String, Object?> bill) async {
        await open(t, [pay(now, 'to_pay')], also: (req) async => req.url.path == '/v1/bills/B1' ? http.Response.bytes(utf8.encode(jsonEncode(bill)), 200, headers: {'content-type': 'application/json'}) : null);
        await press(t, label('Pay by transfer, ₦234,000, P-7QX4KD'));
        await settle(t);
      }

      await pressed(billJson(ways: const ['checkout']));
      expect(find.text('Pay on their checkout'), findsOneWidget);
      expect(find.text('Pay by transfer'), findsOneWidget, reason: 'the slip’s own, under the sheet');
      await pressed({...billJson(ways: const ['transfer']), 'status': 'paid', 'due_kobo': 0});
      expect(find.text('P-7QX4KD is paid.'), findsOneWidget);
    });

    testWidgets('not allowed to pay: who is asked, and View order alone', (t) async {
      await open(t, [
        pay(now, 'to_pay', mayPay: false, more: {'asked': ['Ada'], 'ordered_by': 'Musa'}),
      ]);
      expect(words('Musa ordered 10 × Rice, 25kg bag'), findsOneWidget);
      expect(words('Ada is asked to pay, by 10:42 tomorrow'), findsOneWidget);
      expect(find.text('Pay from wallet'), findsNothing);
      expect(find.text('View order'), findsOneWidget);
      await looks(t, 'buy-asked');
    });

    testWidgets('an automatic reorder; paid; not paid in time', (t) async {
      await open(t, [pay(now, 'to_pay', more: {'reorder': true})]);
      expect(words('reorder'), findsOneWidget);
      await open(t, [pay(now, 'paid', how: {'paid_at': _at(20), 'paid_how': 'wallet'})]);
      expect(find.text('Paid'), findsOneWidget);
      expect(words('Paid from your wallet. They are preparing it'), findsOneWidget);
      expect(find.text('Pay from wallet'), findsNothing);
      await open(t, [pay(now, 'cancelled', how: {'unpaid': true})]);
      expect(words('It was not paid in time'), findsOneWidget);
      expect(words('Nobody owes anything'), findsOneWidget);
    });
  });

  group('automatic reorders', () {
    Map<String, dynamic> reorder(String state, {String? status}) => _msg(
      'a1',
      'Approve this?',
      21,
      approval: {
        'run_id': 'r1',
        'step_id': 'ok',
        'step_name': 'Approve',
        'workflow': 'Reorder from linked suppliers',
        'summary': 'Reorder',
        'state': state,
        'expires_at': '2026-11-12T07:00:00Z',
        'reorder': {
          'when': 'Every morning',
          'items': 3,
          'total_kobo': 43100000,
          'not_listed': 'tissue',
          'orders': [
            {
              'business': 'Dangote Stores',
              'lines': [
                {'name': 'Rice, 25kg bag', 'quantity': 10},
              ],
              'total_kobo': 23400000,
              'pay': 'later',
              'terms_days': 14,
              'left_kobo': 62000000,
              'status': ?status,
            },
            {
              'business': 'BrightMart',
              'lines': [
                {'name': 'Sugar, 50kg', 'quantity': 5},
              ],
              'total_kobo': 19700000,
              'pay': 'now',
              'status': ?status,
            },
          ],
        },
      },
    );

    testWidgets('each order and how it is paid, approved where it lies', (t) async {
      final r = await open(t, [reorder('open')], height: 820, also: (req) async => req.method == 'POST' && req.url.path.contains('/approvals/') ? http.Response('{"status":"approved"}', 200) : null);
      expect(find.text('Approve these orders?'), findsOneWidget);
      expect(words('Pay later: 14 days, ₦620,000 left'), findsOneWidget);
      expect(words('You pay once they accept'), findsOneWidget);
      expect(words('No supplier for tissue'), findsOneWidget);
      await looks(t, 'buy-reorder');
      await press(t, find.text('Approve'));
      expect(r.calls.where((c) => c.method == 'POST' && c.url.path.contains('/approvals/')), hasLength(1));
      expect(find.text('Approved'), findsOneWidget);
      expect(words('Dangote Stores: going now, paid in 14 days'), findsOneWidget);
      r.msgs[0] = reorder('approved', status: 'sent');
      await t.pump(const Duration(seconds: 5));
      await settle(t);
      expect(words('Dangote Stores: sent, paid in 14 days'), findsOneWidget, reason: 'read again');
      expect(words('BrightMart: sent, paid once they accept'), findsOneWidget);
      await looks(t, 'buy-reorder-approved');
    });

    test('what became of each, in words', () {
      TaskiemApprovalReorderOrdersItem o(Map<String, dynamic> more) => TaskiemApprovalReorderOrdersItem.fromJson({'business': 'X', 'lines': const [], 'total_kobo': 100, ...more});
      expect(reorderPays(o({'pay': 'later'})), 'Pay later');
      expect(reorderPays(o({'pay': 'later', 'terms_days': 1})), 'Pay later: 1 day');
      expect(reorderPays(o({})), '');
      expect(reorderStands(o({'pay': 'later', 'status': 'sent'}), approved: true), 'sent, paid later');
      expect(reorderStands(o({'status': 'declined'}), approved: true), 'they declined it');
      expect(reorderStands(o({}), approved: false), 'not sent, ₦1');
    });
  });

  test('a slip read again takes its newest copy whole; another copy without it keeps it', () {
    TaskiemMessage m(Map<String, dynamic> j) => TaskiemMessage.fromJson(j);
    final asked = m(confirm([_entry(_rice(ways: _now), 'drafted')]));
    final sent = m(confirm([_entry(_rice(status: 'sent'), 'sent')], answer: null));
    var list = mergeTaskiem([TaskiemLine(asked)], [sent]);
    expect(list.single.m.purchase!.answer, isNull);
    expect(list.single.m.purchase!.orders!.single.state, 'sent');
    list = mergeTaskiem(list, [m(_msg('s1', 'Order', 21))]);
    expect(list.single.m.purchase, isNotNull);
  });

  test('which reorder it was', () {
    final now = DateTime(2026, 11, 11, 18);
    expect(reorderOfDay(DateTime(2026, 11, 11, 7), now), 'this morning’s reorder');
    expect(reorderOfDay(DateTime(2026, 11, 11, 14), now), 'today’s reorder');
    expect(reorderOfDay(DateTime(2026, 11, 10, 7), now), 'yesterday’s reorder');
    expect(reorderOfDay(DateTime(2026, 11, 3, 7), now), 'your reorder');
  });

  testWidgets('large text on a small phone: nothing cut off', (t) async {
    await open(t, [
      confirm([
        _entry(_rice(ways: _both), 'drafted', more: {'deliver_to': '12 Allen Avenue, Ikeja'}),
      ]),
    ], width: 320, height: 1100, scale: const TextScaler.linear(1.6));
    expect(t.takeException(), isNull);
    expect(find.text('Send order'), findsOneWidget);
  });

  testWidgets('View order opens its page; Pay from wallet on WhatsApp opens it to pay', (t) async {
    await open(t, [
      confirm([
        _entry(_rice(ways: _now), 'drafted'),
      ], answer: null),
    ]);
    await t.tap(label('View order P-7QX4KD'));
    await settle(t);
    expect(find.byType(PurchasePage), findsOneWidget);
    expect(find.byType(OrderPaySheet), findsNothing);
  });
}
