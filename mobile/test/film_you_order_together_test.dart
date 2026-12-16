// A film: order together (customers, Episode 9). Tobi opens the office group
// from You's Chats, taps the tools button, "Order together", picks Ada's
// Kitchen, opens the basket card, adds his items, Bola and Kemi's arrive on
// the live connection, he picks pick-up, closes, places with "I'll pay all",
// then on Orders taps "Pay from my wallet" and pays with his PIN. Set-up from groups_test.dart (group chat), basket_test.dart (the
// basket's sheet), you_pay_wallet_test.dart (the wallet's pay page) and
// my_chats_test.dart (Api). Skipped unless VIDEO_DIR is set.
//
//   VIDEO_DIR=/tmp/films flutter test test/film_you_order_together_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/people_live.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep910_world.dart';
import 'you_pay_wallet_test.dart' show confirmByPin, paysPayment;
import 'support.dart' show loadFonts;
import 'my_chats_test.dart' show answer;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: you order together', (t) async {
    final api = tobiApi();
    youRoutes(api);
    var started = false;
    var stage = 0; // people in the basket
    var state = 'open';
    String? fulfilment;
    var placed = false;
    // Placed with "I'll pay all": Tobi's own order, no shares to pay.
    Map<String, dynamic> b() {
      final m = lunchBasket(people: stage, state: state, fulfilment: fulfilment, placed: placed);
      if (placed) {
        m['payment'] = 'all';
        for (final p in m['people'] as List) {
          (p as Map<String, dynamic>).remove('share');
        }
      }
      return m;
    }
    groupRoutes(api, messages: () => [...officeThread(), if (started) basketMessage()]);
    api.routes['POST /v1/me/baskets'] = (_) {
      started = true;
      return {'basket': b(), 'message': basketMessage()};
    };
    api.routes['GET /v1/me/baskets/b1'] = (_) => b();
    api.routes['GET /v1/me/baskets/b1/shop'] = (_) => {
      'open': true, 'payment': 'at_order', 'pickup': true, 'delivery': false, 'zones': <Object>[],
      'items': [
        {'id': 'jollof', 'name': 'Jollof rice', 'price_kobo': 350000, 'available': true},
        {'id': 'zobo', 'name': 'Zobo', 'price_kobo': 150000, 'available': true},
      ],
    };
    api.routes['PUT /v1/me/baskets/b1/mine'] = (_) {
      stage = 1;
      return b();
    };
    api.routes['PUT /v1/me/baskets/b1'] = (_) {
      fulfilment = 'pickup';
      return b();
    };
    api.routes['POST /v1/me/baskets/b1/close'] = (_) {
      state = 'closed';
      return b();
    };
    api.routes['POST /v1/me/baskets/b1/place'] = (_) {
      state = 'placed';
      placed = true;
      return {'basket': b(), 'order': {'reference': 'AK-2041'}};
    };
    // Tobi's orders: AK-2041 once placed, the wallet offered while it is due.
    var paid = false;
    api.routes['GET /v1/me/orders'] = (_) => {
      'orders': [
        if (placed)
          {
            'business_id': 'ada', 'business': 'Ada’s Kitchen', 'reference': 'AK-2041', 'kind': 'order', 'state': paid ? 'paid' : 'awaiting_payment',
            'summary': '3 × Jollof rice, 2 × Zobo', 'total_kobo': 1350000, 'due_kobo': paid ? 0 : 1350000, 'pay': !paid, 'pay_from_wallet': !paid,
            'made_at': '2026-11-24T12:50:00Z', 'chat_id': 'c1', 'paid_kobo': paid ? 1350000 : 0,
            'lines': [
              {'name': 'Jollof rice', 'quantity': 3, 'price_kobo': 350000, 'line_kobo': 1050000},
              {'name': 'Zobo', 'quantity': 2, 'price_kobo': 150000, 'line_kobo': 300000},
            ],
          },
      ],
      'next': null,
      'waiting_count': 0,
    };
    const pays = {'kind': 'order', 'title': 'Order AK-2041 from Ada’s Kitchen', 'business_id': 'ada', 'reference': 'AK-2041'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p1', pays, kobo: 1350000, payee: 'Ada’s Kitchen')}, 201);
    confirmByPin(api, 'p1', () {
      paid = true;
      // Wallet to wallet: no fee (the stand-in's paid payment says 2,500 by bank).
      return {...paysPayment('p1', pays, kobo: 1350000, payee: 'Ada’s Kitchen', status: 'paid'), 'fee_kobo': 0};
    });
    final auth = tobiAuth(api);
    final live = PeopleLive(auth.transport);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: () => tobiNow, presence: false, live: live)));
    await _settle(t);
    hearLive(live, 'ready', {'connection': 'c1'});
    await _settle(t);

    final film = Film.start(t, 'you-order-together');
    film.say('Tobi and two colleagues want lunch. Tap Office lunch to open it.', who: 'Tobi · Office lunch');
    await film.hold(3.2);
    await film.tap(find.text('Office lunch'), then: 1.4);
    await _settle(t);
    film.say('Tap the tools button beside the message box.');
    await film.hold(2.6);
    await film.tap(find.bySemanticsLabel(RegExp('tools')), then: 1.2);
    film.say('Tap Order together in the menu that opens.');
    await film.hold(2.6);
    await film.tap(find.text('Order together'), then: 1.2);
    film.say('Pick the business to order from. Tap Ada’s Kitchen.');
    await film.hold(2.8);
    await film.tap(find.text('Ada’s Kitchen'), then: 1.0);
    await _settle(t);
    hearLive(live, 'group_message', {'group_id': 'g1', 'message': basketMessage()});
    await film.hold(0.8);
    film.say('A basket card is in the chat. Tap Open basket.');
    await film.hold(2.6);
    await film.tap(find.text('Open basket'), then: 1.2);
    await _settle(t);
    film.say('The basket is empty. Tap Add my items to choose.');
    await film.hold(2.6);
    await film.tap(find.text('Add my items'), then: 1.2);
    await _settle(t);
    film.say('Add one jollof rice and one zobo with the plus buttons.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('One more').at(0), then: 0.8);
    await film.tap(find.bySemanticsLabel('One more').at(1), then: 1.4);
    film.say('Tap Put my 2 in the basket to save your items.');
    await film.hold(2.0);
    await film.tap(find.text('Put my 2 in the basket'), then: 1.6);
    await _settle(t);
    film.say('Bola and Kemi add theirs on their phones. It shows here.');
    stage = 3;
    hearLive(live, 'basket', {'basket': b()});
    await film.hold(4.2);
    film.say('Tobi holds the basket, so he chooses Pick-up for everyone.');
    await t.ensureVisible(find.text('Pick-up'));
    await t.pump();
    await film.hold(1.8);
    await film.tap(find.text('Pick-up'), then: 1.6);
    await _settle(t);
    film.say('When everyone has added, tap Close the basket.');
    await t.ensureVisible(find.text('Close the basket'));
    await t.pump();
    await film.hold(2.4);
    await film.tap(find.text('Close the basket'), then: 1.6);
    await _settle(t);
    film.say('Now tap Place the order to choose who pays.');
    await t.ensureVisible(find.text('Place the order'));
    await t.pump();
    await film.hold(2.4);
    await film.tap(find.text('Place the order'), then: 1.4);
    await _settle(t);
    film.say('Choose who pays. Tap I’ll pay all, then Place the order.');
    await film.hold(3.2);
    await film.tap(find.text('I’ll pay all'), then: 1.0);
    await film.hold(1.6);
    await film.tap(find.text('Place the order').last, then: 1.6);
    await _settle(t);
    film.say('The order is placed in Tobi’s name. Go back to your chats.');
    await film.hold(3.6);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await _settle(t);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await _settle(t);
    film.say('Tap the Orders tab. The new order waits for payment.');
    await film.hold(1.6);
    await film.tap(find.text('Orders').last, then: 1.4);
    await _settle(t);
    await film.hold(1.6);
    film.say('Tap Pay from my wallet under the order.');
    await film.hold(2.4);
    await film.tap(find.text('Pay from my wallet'), then: 1.2);
    await _settle(t);
    film.say('Check the order and the amount, then tap Pay ₦13,500.');
    await film.hold(3.4);
    await film.tap(find.text('Pay ₦13,500'), then: 1.2);
    await _settle(t);
    film.say('Type your PIN on the pad to confirm the payment.');
    await film.hold(1.6);
    for (final d in '1234'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.5);
    }
    await _settle(t);
    film.say('Transfer successful. Tap Done to go back to Orders.');
    await film.hold(3.0);
    await film.tap(find.text('Done').last, then: 1.0);
    await _settle(t);
    film.say('The order is paid. The wallet button is gone.');
    await film.hold(3.4);
    await film.finish();
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 6));
    live.dispose();
  }, skip: !filming);
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
