// A film: a customer orders and pays in the chat (Episode 4 of "Taskiem for
// you"). Tobi opens his chat with Ada's Kitchen from You, opens the + (Chat
// tools), Their shop, adds 2 jollof rice and a zobo, reviews, picks delivery
// and the area, types the address, places the order. Ada's order card and pay
// card come into the chat; he taps Pay. Set-up from my_chats_test.dart (their
// shop, order placed, Pay). Skipped unless VIDEO_DIR is set.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep34_world.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: order and pay in the chat', (t) async {
    final start = DateTime.utc(2026, 11, 24, 12, 0); // 13:00 in Lagos
    late Film film;
    var started = false;
    DateTime clock() => started ? start.add(Duration(milliseconds: (film.now * 1000).round())) : start;
    var paid = false;
    var asked = false;
    final api = YouApi();
    var chat = adaChat(offers: 'no', ask: false, last: 'Zobo is ₦1,500. Tell me what you would like.');
    var messages = <Map<String, dynamic>>[
      textMsg('m1', true, 'Good afternoon, do you have jollof rice today?', '11:59'),
      textMsg('m2', false, 'Good afternoon Tobi! Yes, jollof rice is ₦3,500 a pack.', '12:00'),
      textMsg('m3', false, 'Zobo is ₦1,500. Tell me what you would like.', '12:00'),
    ];
    var orders = <Map<String, dynamic>>[];
    api.routes['GET /v1/me/chats'] = (r) => r.url.queryParameters['archived'] == '1' ? {'chats': <Object>[], 'unread': 0} : {'chats': [chat], 'unread': 0};
    api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    api.routes['GET /v1/me/chats/c1'] = (_) => chat;
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': messages, 'more': false};
    api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'after_accept',
      'pickup': true,
      'delivery': true,
      'zones': [
        {'name': 'Yaba', 'fee_kobo': 150000},
        {'name': 'Surulere', 'fee_kobo': 250000},
      ],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 350000, 'available': true},
        {'id': 'i2', 'name': 'Zobo', 'price_kobo': 150000, 'available': true},
        {'id': 'i3', 'name': 'Small chops', 'price_kobo': 200000, 'available': true},
      ],
    };
    api.routes['POST /v1/me/chats/c1/orders'] = (_) {
      orders = [
        {'reference': 'AK-1052', 'kind': 'app', 'status': 'sent', 'summary': '2 × Jollof rice, 1 × Zobo', 'total_kobo': 1000000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-24T12:00:00Z'},
      ];
      return answer({'order': orders.first}, 201);
    };
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {'orders': orders};
    Map<String, dynamic> transfer(String state) => {
      'order': 'AK-1052',
      'reference': 'AK-1052',
      'due_kobo': state == 'paid' ? 0 : 1000000,
      'state': state,
      if (state != 'none') ...{
        'bank_name': 'Wema Bank',
        'account_number': '7821004963',
        'account_name': 'Taskiem / Ada’s Kitchen',
        'amount_kobo': 1000000,
        'expires_at': DateTime.utc(2026, 11, 24, 13, 0, 30).toIso8601String(),
        if (state == 'paid') 'paid_at': '2026-11-24T12:01:20Z',
      },
    };
    api.routes['GET /v1/me/chats/c1/orders/AK-1052/transfer'] = (_) => transfer(paid ? 'paid' : (asked ? 'open' : 'none'));
    api.routes['POST /v1/me/chats/c1/orders/AK-1052/transfer'] = (_) {
      asked = true;
      return transfer('open');
    };

    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: api.auth(), now: clock, presence: false)));
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();

    film = Film.start(t, 'you-order-pay');
    started = true;
    film.say('On the Chats tab, Tobi opens his chat with Ada’s Kitchen.', who: 'Tobi · Ada’s Kitchen');
    await film.hold(3.0);
    await film.tap(find.text('Ada’s Kitchen'), then: 0.8);
    await film.settle();
    await film.hold(1.5);
    film.say('He taps the button by the box to open the chat tools.');
    await film.hold(2.0);
    await film.tap(find.bySemanticsLabel('Chat tools'), then: 0.8);
    await film.settle();
    await film.hold(1.5);
    film.say('In the chat tools he taps Their shop, to see her prices.');
    await film.hold(1.0);
    await film.tap(find.text('Their shop'), then: 0.8);
    await film.settle();
    await film.hold(1.5);
    film.say('He taps the plus on Jollof rice, again for two, then Zobo.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('Add Jollof rice to the bag'), then: 0.6);
    await film.tap(find.bySemanticsLabel('One more Jollof rice'), then: 0.6);
    await film.tap(find.bySemanticsLabel('Add Zobo to the bag'), then: 1.0);
    film.say('The bar shows 3 items, ₦8,500. He taps View bag.');
    await film.hold(2.5);
    await film.tap(find.bySemanticsLabel(RegExp('^View bag')), then: 0.8);
    await film.settle();
    await film.hold(1.2);
    film.say('In the bag he taps Check out for ₦8,500.');
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel(RegExp('^Check out')), then: 0.8);
    await film.settle();
    await film.hold(1.0);
    film.say('He chooses Deliver it to me so Ada sends it.');
    await film.hold(1.0);
    await film.tap(find.text('Deliver it to me'), then: 0.8);
    await film.hold(1.0);
    film.say('He picks his area, Yaba, with its delivery fee.');
    await t.ensureVisible(find.text('Yaba · ₦1,500'));
    await t.pump();
    await film.hold(1.0);
    await film.tap(find.text('Yaba · ₦1,500'), then: 1.2);
    film.say('He taps the Address box and types where to deliver.');
    final addr = find.descendant(of: find.ancestor(of: find.text('Address'), matching: find.byType(TkKitField)), matching: find.byType(EditableText));
    await t.ensureVisible(addr);
    await t.pump();
    await film.hold(0.8);
    await film.tap(addr, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(addr, '12 Herbert Macaulay Way', perKey: 0.08);
    await film.hold(0.6);
    await film.keyboard(false);
    await film.hold(0.8);
    film.say('The total is ₦10,000. He taps Place order.');
    await film.hold(2.5);
    await film.tap(find.text('Place order · ₦10,000'), then: 0.3);
    for (var i = 0; i < 3; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    film.say('The order goes to Ada’s Kitchen. Now he waits for her.');
    await film.play(3.0);
    await t.pumpAndSettle();

    // Ada accepts: her order card arrives in the chat, with its two ways to pay.
    orders = [
      {'reference': 'AK-1052', 'kind': 'app', 'status': 'awaiting_payment', 'summary': '2 × Jollof rice, 1 × Zobo', 'total_kobo': 1000000, 'due_kobo': 1000000, 'pay': true, 'pay_from_wallet': true, 'created_at': '2026-11-24T12:00:00Z'},
    ];
    orderCard(String status) => {
      'id': 'k1',
      'mine': false,
      'kind': 'card',
      'body': 'Order AK-1052',
      'read_at': null,
      'created_at': '2026-11-24T12:01:00Z',
      'card': {
        'type': 'order',
        'reference': 'AK-1052',
        'title': 'Order AK-1052',
        'status': status,
        'total_kobo': 1000000,
        'due_kobo': status == 'paid' ? 0 : 1000000,
        'paid_kobo': status == 'paid' ? 1000000 : 0,
        'line': '2 × Jollof rice, 1 × Zobo',
        if (status != 'paid') 'pay_from_wallet': true,
        if (status != 'paid') 'ways_to_pay': ['transfer', 'wallet'],
      },
    };
    messages = [...messages, orderCard('awaiting_payment')];
    await t.runAsync(() => (t.state(find.byType(MyChatScreen)) as dynamic).widget.data.refresh() as Future<void>);
    await film.play(0.5);
    film.say('Ada accepts. Her order card arrives with two ways to pay.');
    await film.play(4.0);
    film.say('He taps Pay by transfer to get an account number.');
    await film.hold(1.2);
    final by = find.bySemanticsLabel(RegExp('^Pay by transfer'));
    await t.ensureVisible(by.last);
    await t.pump();
    await film.tap(by.last, then: 0.5);
    await film.settle();
    await t.ensureVisible(find.text('Send exactly').last);
    await t.pump();
    await film.hold(1.0);
    film.say('The card shows the bank, number and name, each with Copy.');
    await film.hold(3.0);
    film.say('It gives the exact amount to send and how long it lasts.');
    await film.hold(2.8);
    film.say('He taps Copy on the number, then sends it from his bank.');
    await film.tap(find.bySemanticsLabel(RegExp('^Copy the account number')).first, then: 0.5);
    await film.hold(1.8);

    // The money arrives: the transfer card reads again (every 10 s) and shows
    // Paid; the chat's own read (every 4 s) then brings the order card up to date.
    paid = true;
    film.say('The card follows the payment by itself, waiting for his transfer.');
    await film.play(9.0);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await film.play(1.6);
    film.say('The transfer arrives, and the card shows Paid with the time.');
    await film.play(3.0);
    messages = [...messages.take(messages.length - 1), orderCard('paid')];
    orders = [
      {'reference': 'AK-1052', 'kind': 'app', 'status': 'paid', 'summary': '2 × Jollof rice, 1 × Zobo', 'total_kobo': 1000000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-24T12:00:00Z'},
    ];
    film.say('The order card then shows Paid, and its pay buttons are gone.');
    await film.play(4.6);
    await film.finish();
    expect(api.sent('POST', '/v1/me/chats/c1/orders/AK-1052/transfer'), hasLength(1));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').single)['zone'], 'Yaba');
  }, skip: !filming);
}
