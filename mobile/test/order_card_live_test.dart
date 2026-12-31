// What the customer sees (a busy day, phase 6; docs/spec/busy-day.md): an
// order placed in a person's chat with a business is one card that moves
// through the business's steps, never a message per step. The card's pill
// says the step by the business's name for it; a bar in parts shows the
// steps, green as far as it went, the one it is at bold; under it where it
// is ("Ready for pickup", "On the way with Bayo"), each item taken off with
// what goes back, how long the place's orders usually take, and once
// delivered Rate your order (the rate sheet) or "You rated it" with the
// stars. Declined or cancelled: the pill says it, no bar. The business's
// side shows the same card, never Rate. Pictured light and dark.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show OrderCardLiveRemovedItem;
import 'package:taskiem/app/links.dart' show callPhone;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart';
import 'package:taskiem/chat/door.dart';
import 'package:taskiem/chat/market.dart' show marketNow;
import 'package:taskiem/kit/slip.dart' show TkSlipSteps, stampWords;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, drain, phone, press, settle;
import 'ratings_test.dart' show myRating, openChat, ref;
import 'support.dart' show Fixture, loadFonts, snap;

const _stages = ['awaiting', 'working', 'ready', 'on_the_way', 'done'];

/// A delivery's steps by the business's names, at [now] (-1: none yet).
List<Map<String, dynamic>> steps(int now, {List<String> names = const ['Accepted', 'Preparing', 'Ready', 'On the way', 'Delivered'], List<String> stages = _stages}) => [
  for (var i = 0; i < names.length; i++)
    {'stage': stages[i], 'name': names[i], 'done': i <= now, if (i == now) 'now': true, if (i <= now) 'at': '2026-11-16T09:${10 + i * 5}:00Z'},
];

/// An order's card as either side reads it: 2 × Parfait, 1 × Jollof,
/// ₦9,500, paid, its order as it is now.
Map<String, dynamic> orderCard(String reference, Map<String, dynamic> order, {String status = 'accepted', bool paid = true}) => {
  'type': 'order',
  'reference': reference,
  'title': 'Order $reference',
  'line': '2 × Parfait, 1 × Jollof',
  'status': status,
  'total_kobo': 950000,
  if (paid) ...{'paid_kobo': 950000, 'due_kobo': 0, 'paid_at': '2026-11-16T09:02:00Z'},
  'order': order,
};

Map<String, dynamic> orderMessage(String id, Map<String, dynamic> card, {String time = '09:00:00', bool mine = true}) => {
  'id': id,
  'mine': mine,
  'kind': 'card',
  'body': card['title'],
  'card': card,
  'read_at': '2026-11-16T$time.500Z',
  'created_at': '2026-11-16T${time}Z',
};

/// The person's chat with Mama's Kitchen holding [cards], rated through
/// the rate sheet (ratings_test.dart's answers).
Api orderApi(List<Map<String, dynamic>> cards) {
  final api = Api();
  api.routes['GET /v1/me/chats/c1'] = (_) => chat(ask: false, unread: 0);
  api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
    'messages': [for (var i = 0; i < cards.length; i++) orderMessage('m$i', cards[i], time: '09:${(10 + i).toString().padLeft(2, '0')}:00')],
    'more': false,
  };
  api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
  api.routes['GET /v1/me/chats/c1/ratings/$ref'] = (_) => myRating();
  api.routes['POST /v1/me/chats/c1/ratings/$ref'] = (r) => answer(myRating(sent: api.body(r)), 201);
  return api;
}

/// The card's bar, as a screen reader hears it.
String? barLabel(WidgetTester t) {
  final bars = find.byType(TkSlipSteps);
  if (bars.evaluate().isEmpty) return null;
  return t.widget<TkSlipSteps>(bars.first).label;
}

void main() {
  setUpAll(loadFonts);
  setUp(() => marketNow = () => DateTime.utc(2026, 11, 16, 10, 30));

  test('the words: usual time, an item taken off', () {
    expect(usualWords(40), '40 minutes');
    expect(usualWords(60), '1 hour');
    expect(usualWords(75), '1 hour 15 minutes');
    expect(usualWords(120), '2 hours');
    expect(removedWords(const OrderCardLiveRemovedItem(name: 'Parfait', quantity: 1)), 'Parfait was sold out');
    expect(removedWords(const OrderCardLiveRemovedItem(name: 'Parfait', quantity: 1, refundKobo: 300000, refunded: true)), 'Parfait was sold out, ₦3,000 refunded');
    expect(removedWords(const OrderCardLiveRemovedItem(name: 'Parfait', quantity: 2, refundKobo: 600000)), '2 × Parfait were sold out, ₦6,000 coming back');
  });

  testWidgets('to accept: the pill says it, the steps ahead with none done, the usual time', (t) async {
    phone(t, 900);
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {'stage': 'to_accept', 'name': 'Waiting for them to accept', 'steps': steps(-1), 'usual_minutes': 40}, status: 'received', paid: false),
    ]));
    expect(find.text('Order · P-NT5A5Y'), findsOneWidget, reason: 'the reference in the kicker');
    expect(find.text('Order P-NT5A5Y'), findsNothing, reason: 'not again as a title');
    expect(find.text('₦9,500'), findsOneWidget);
    expect(find.text('2 × Parfait, 1 × Jollof'), findsOneWidget, reason: 'nothing paid yet');
    expect(find.text('Waiting'), findsOneWidget, reason: 'the stamp, short');
    expect(find.text('Waiting for them to accept'), findsOneWidget);
    expect(barLabel(t), 'Waiting for them to accept. Accepted, Preparing, Ready, On the way, Delivered');
    expect(find.text('Usually ready in about 40 minutes'), findsOneWidget);
    expect(find.text('Rate your order'), findsNothing);
    await drain(t);
  });

  testWidgets('preparing: the steps, the one it is at bold; paid on its line', (t) async {
    phone(t, 900);
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {'stage': 'working', 'name': 'Preparing', 'steps': steps(1), 'usual_minutes': 40}),
    ]));
    expect(find.text('Preparing'), findsNWidgets(2), reason: 'the pill and its step under the bar');
    expect(find.text('2 × Parfait, 1 × Jollof · paid'), findsOneWidget);
    expect(barLabel(t), 'Preparing: step 2 of 5. Accepted, Preparing, Ready, On the way, Delivered');
    final bar = t.widget<TkSlipSteps>(find.byType(TkSlipSteps));
    expect(bar.steps, hasLength(5));
    expect(bar.at, 1);
    expect(find.text('Usually ready in about 40 minutes'), findsOneWidget);
    expect(find.bySemanticsLabel('View order P-NT5A5Y'), findsOneWidget, reason: 'its foot kept');
    await looks(t, 'order-card-preparing');
    await drain(t);
  });

  testWidgets('ready for pickup, and on the way with a rider: where it is in words', (t) async {
    phone(t, 1100);
    const pickup = ['Accepted', 'Preparing', 'Ready', 'Collected'];
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {'stage': 'ready', 'name': 'Ready', 'line': 'Ready for pickup', 'steps': steps(2, names: pickup, stages: const ['awaiting', 'working', 'ready', 'done'])}),
      orderCard('P-K3M8Q1', {'stage': 'on_the_way', 'name': 'On the way', 'line': 'On the way with Bayo', 'rider': 'Bayo', 'steps': steps(3)}),
    ]));
    expect(find.text('Ready for pickup'), findsOneWidget);
    expect(find.text('On the way with Bayo'), findsOneWidget);
    expect(find.text('Collected'), findsOneWidget, reason: 'a pickup’s last step');
    final bars = t.widgetList<TkSlipSteps>(find.byType(TkSlipSteps)).toList();
    expect(bars.map((b) => b.at), unorderedEquals([2, 3]));
    expect(find.text('Usually ready in about 40 minutes'), findsNothing, reason: 'only while it is being made');
    await looks(t, 'order-card-ready-on-the-way');
    await drain(t);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('on the way: Call beside the rider rings their number (${mode.name})', (t) async {
      phone(t, 900);
      final rung = <String>[];
      final was = callPhone;
      callPhone = (p) async {
        rung.add(p);
        return true;
      };
      addTearDown(() => callPhone = was);
      await openChat(t, orderApi([
        orderCard('P-K3M8Q1', {'stage': 'on_the_way', 'name': 'On the way', 'line': 'On the way with Bayo', 'rider': 'Bayo', 'rider_phone': '+2348031234567', 'steps': steps(3)}),
      ]), mode: mode);
      expect(find.text('On the way with Bayo'), findsOneWidget, reason: 'once, with Call at its end');
      expect(find.text('Call Bayo'), findsOneWidget);
      await snap(t, 'order-card-rider-call-${mode.name}');
      await t.tap(find.bySemanticsLabel('Call Bayo, your rider, on +2348031234567'));
      await t.pump();
      expect(rung, ['+2348031234567']);
      await drain(t);
    });
  }

  testWidgets('no rider number (not with a rider yet, or an older server): no Call', (t) async {
    phone(t, 900);
    await openChat(t, orderApi([
      orderCard('P-K3M8Q1', {'stage': 'on_the_way', 'name': 'On the way', 'line': 'On the way with Bayo', 'rider': 'Bayo', 'steps': steps(3)}),
    ]));
    expect(find.text('On the way with Bayo'), findsOneWidget);
    expect(find.textContaining('Call '), findsNothing);
    await drain(t);
  });

  testWidgets('items taken off: refunded, or coming back', (t) async {
    phone(t, 900);
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {
        'stage': 'working',
        'name': 'Preparing',
        'steps': steps(1),
        'removed': [
          {'name': 'Parfait', 'quantity': 1, 'refund_kobo': 300000, 'refunded': true},
          {'name': 'Zobo', 'quantity': 2, 'refund_kobo': 100000},
          {'name': 'Plantain', 'quantity': 1},
        ],
      }),
    ]));
    expect(find.text('Parfait was sold out, ₦3,000 refunded'), findsOneWidget);
    expect(find.text('2 × Zobo were sold out, ₦1,000 coming back'), findsOneWidget);
    expect(find.text('Plantain was sold out'), findsOneWidget);
    await looks(t, 'order-card-removed');
    await drain(t);
  });

  testWidgets('delivered: Rate your order opens the rate sheet; sent, You rated it', (t) async {
    phone(t, 900);
    final api = orderApi([
      orderCard(ref, {'stage': 'done', 'name': 'Delivered', 'steps': steps(4), 'can_rate': true}, status: 'completed'),
    ]);
    await openChat(t, api);
    expect(find.text('Delivered'), findsNWidgets(2));
    expect(find.bySemanticsLabel('Rate your order $ref'), findsOneWidget);
    await looks(t, 'order-card-rate');
    await press(t, find.bySemanticsLabel('Rate your order $ref'));
    expect(find.text('Their service, packing and delivery'), findsOneWidget, reason: 'the rate sheet');
    await press(t, find.bySemanticsLabel('4 stars for Mama’s Kitchen'));
    await press(t, find.bySemanticsLabel('5 stars for Jollof rice & chicken'));
    await press(t, find.bySemanticsLabel('5 stars for Zobo, 50cl'));
    await press(t, find.text('Send'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/ratings/$ref').single)['business_stars'], 4);
    expect(find.text('Thanks. Your rating is sent'), findsOneWidget);
    expect(find.bySemanticsLabel('You rated it, 4 stars'), findsOneWidget, reason: 'the card says so at once');
    expect(find.bySemanticsLabel('Rate your order $ref'), findsNothing);
    await drain(t);
  });

  testWidgets('rated: You rated it with the stars; stars only from a business rating', (t) async {
    phone(t, 1100);
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {'stage': 'done', 'name': 'Collected', 'steps': steps(3, names: const ['Accepted', 'Preparing', 'Ready', 'Collected'], stages: const ['awaiting', 'working', 'ready', 'done']), 'rated': true, 'stars': 4}, status: 'completed'),
      orderCard('P-K3M8Q1', {'stage': 'done', 'name': 'Delivered', 'steps': steps(4), 'rated': true}, status: 'completed'),
    ]));
    expect(find.bySemanticsLabel('You rated it, 4 stars'), findsOneWidget);
    expect(find.bySemanticsLabel('You rated it'), findsOneWidget, reason: 'its items only: no stars to show');
    expect(find.text('Rate your order'), findsNothing);
    await looks(t, 'order-card-rated');
    await drain(t);
  });

  testWidgets('declined and cancelled: the pill says it, no bar', (t) async {
    phone(t, 1100);
    await openChat(t, orderApi([
      orderCard('P-NT5A5Y', {'stage': 'cancelled', 'name': 'Declined'}, status: 'declined', paid: false),
      orderCard('P-K3M8Q1', {'stage': 'cancelled', 'name': 'Cancelled and refunded'}, status: 'refunded'),
    ]));
    expect(find.text('Declined'), findsOneWidget);
    expect(find.text(stampWords('Cancelled and refunded')), findsOneWidget);
    expect(find.byType(TkSlipSteps), findsNothing);
    expect(find.text('2 × Parfait, 1 × Jollof · paid'), findsNothing, reason: 'paid is not said of an order that did not go ahead');
    await looks(t, 'order-card-cancelled');
    await drain(t);
  });

  testWidgets('the business’s side: the same card, never Rate', (t) async {
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    const chidi = '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab';
    final f = Fixture('customer-chidi');
    final recorded = f.json('/v1/customer-chats/$chidi/messages');
    final cards = [
      // As if the server gave the rider's number: the business's side never offers Call.
      orderCard('P-NT5A5Y', {'stage': 'on_the_way', 'name': 'On the way', 'line': 'On the way with Bayo', 'rider': 'Bayo', 'rider_phone': '+2348031234567', 'steps': steps(3)}),
      // As if the server said it could be rated: the business's side never offers it.
      orderCard('P-K3M8Q1', {'stage': 'done', 'name': 'Delivered', 'steps': steps(4), 'can_rate': true}, status: 'completed'),
    ];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method == 'GET' && req.url.path == '/v1/customer-chats/$chidi/messages') {
          final msgs = [
            ...(recorded['messages'] as List),
            for (var i = 0; i < cards.length; i++) {...orderMessage('o$i', cards[i], time: '14:1${5 + i}:00', mine: false), 'created_at': '2026-11-11T14:1${5 + i}:00Z', 'read_at': null},
          ];
          return http.Response(jsonEncode({'messages': msgs, 'more': false}), 200, headers: {'content-type': 'application/json'});
        }
        return null;
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(chats, chidi, follow: false))));
    await settle(t);
    expect(find.text('On the way with Bayo'), findsOneWidget);
    expect(find.text('Order · P-NT5A5Y'), findsOneWidget);
    expect(find.text('Delivered'), findsWidgets);
    expect(find.byType(TkSlipSteps), findsNWidgets(2));
    expect(find.text('Rate your order'), findsNothing);
    expect(find.byType(DoorCard), findsNWidgets(2));
    expect(find.textContaining('Call '), findsNothing, reason: 'the rider is called from the order’s page there');
    await drain(t);
  });
}
