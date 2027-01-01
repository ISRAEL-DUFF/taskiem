// A film: a customer pays an order from his wallet, in the chat (Episode 4 of
// "Taskiem for you", second half; the first, you-order-pay, orders and pays by
// bank transfer). Tobi opens his chat with Ada's Kitchen from You; her order
// card offers Pay by transfer and Pay from my wallet. He taps Pay from my wallet:
// the Confirm page shows what is paid and from where; he taps Pay and types
// his PIN on the app's own keypad; the receipt says Transfer successful; the
// order card then shows Paid. Set-up from film_berrybowl_ch2_customer_app_test
// (the wallet payment, its PIN confirm) and film_berrybowl_ch2_pay_by_transfer_test
// (the order card in the chat). Skipped unless VIDEO_DIR is set. Run with
// TZ=Africa/Lagos.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep34_world.dart' show adaChat, textMsg, filmNow;
import 'film_you_ep56_world.dart' show letIn;
import 'my_chats_test.dart' show Api, answer;
import 'you_pay_wallet_test.dart' show confirmByPin, paysPayment;
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: pay an order from the wallet in the chat', (t) async {
    var paid = false;
    final api = Api();
    final row = adaChat(offers: 'no', ask: false, last: 'Order AK-1052');
    api.routes['GET /v1/me/chats'] = (r) => r.url.queryParameters['archived'] == '1' ? {'chats': <Object>[], 'unread': 0} : {'chats': [row], 'unread': 0};
    api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    api.routes['GET /v1/me/orders'] = (_) => {'orders': <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/me/chats/c1'] = (_) => row;
    api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {
      'orders': [
        {'reference': 'AK-1052', 'kind': 'app', 'status': paid ? 'paid' : 'awaiting_payment', 'summary': '2 × Jollof rice, 1 × Zobo', 'total_kobo': 1000000, 'due_kobo': paid ? 0 : 1000000, 'pay': !paid, 'pay_from_wallet': !paid, 'created_at': '2026-11-24T12:00:00Z'},
      ],
    };
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        textMsg('m1', true, 'Good afternoon, do you have jollof rice today?', '11:59'),
        textMsg('m2', false, 'Good afternoon Tobi! Yes, jollof rice is ₦3,500 a pack.', '12:00'),
        {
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
            'status': paid ? 'paid' : 'awaiting_payment',
            'total_kobo': 1000000,
            'due_kobo': paid ? 0 : 1000000,
            'paid_kobo': paid ? 1000000 : 0,
            'line': '2 × Jollof rice, 1 × Zobo',
            if (!paid) 'pay_from_wallet': true,
            if (!paid) 'ways_to_pay': ['transfer', 'wallet'],
          },
        },
      ],
      'more': false,
    };
    api.routes['GET /v1/me/chats/c1/orders/AK-1052/transfer'] = (_) => {'order': 'AK-1052', 'reference': 'AK-1052', 'due_kobo': paid ? 0 : 1000000, 'state': 'none'};
    const pays = {'kind': 'order', 'title': 'Order AK-1052 from Ada’s Kitchen', 'business_id': 'b1', 'reference': 'AK-1052'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p1', pays, kobo: 1000000, payee: 'Ada’s Kitchen')}, 201);
    confirmByPin(api, 'p1', () {
      paid = true;
      return {...paysPayment('p1', pays, status: 'paid', kobo: 1000000, payee: 'Ada’s Kitchen'), 'fee_kobo': 0};
    });

    final auth = api.auth();
    auth.me = Me.fromJson({
      'tenant_id': null,
      'tenant_name': null,
      'personal': true,
      'roles': <String>[],
      'permissions': <String>[],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Tobi Adewale', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: () => filmNow, presence: false)));
    await letIn(t);

    final film = Film.start(t, 'you-order-pay-wallet');
    film.say('Tobi opens his Ada’s Kitchen chat from You to pay his order.', who: 'Tobi · Ada’s Kitchen');
    await film.hold(2.6);
    await film.tap(find.text('Ada’s Kitchen').first, then: 0.8);
    await film.settle();
    await film.hold(0.8);

    film.say('The order card shows ₦10,000 due, with two ways to pay.');
    await film.hold(2.8);
    film.say('He taps Pay from my wallet on the order card.');
    await film.hold(1.2);
    final w = find.bySemanticsLabel(RegExp('^Pay from (my )?wallet'));
    await t.ensureVisible(w.last);
    await t.pump();
    await film.tap(w.last, then: 0.8);
    await film.settle();
    await film.hold(0.8);

    film.say('The Confirm page shows ₦10,000 from his wallet, arriving at once.');
    await film.hold(3.4);
    film.say('He taps Pay, then types his PIN on the app’s own keypad.');
    await film.hold(1.0);
    await film.tap(find.text('Pay ₦10,000'), then: 0.8);
    await film.settle();
    await film.hold(0.6);
    for (final d in '1234'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await film.settle();
    await film.hold(0.8);

    film.say('The receipt says Transfer successful. He taps Done.');
    await film.hold(2.8);
    await film.tap(find.text('Done').last, then: 0.8);
    await film.settle();
    await film.play(4.5);
    film.say('The order card shows Paid, and its pay buttons are gone.');
    await film.play(3.6);
    await film.finish();
    expect(api.body(api.sent('POST', '/v1/me/payments').single)['amount_kobo'], 1000000);
  }, skip: !filming);
}
