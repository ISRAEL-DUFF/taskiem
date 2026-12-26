// A film: Berrybowl Kitchen pitch video, chapter 2, "pay by bank transfer".
// Chiamaka Eze opens her chat with Berrybowl Kitchen from You. Its order card
// offers Pay by transfer and Pay from wallet (the card's `ways_to_pay`). She
// taps Pay by transfer: the account number is asked for (POST
// /v1/me/chats/{id}/orders/{ref}/transfer) and its card comes into the thread
// with the bank, the number and the name each with Copy, exactly how much to
// send and how long the number is good for. The card follows the payment by
// itself (read every 10 s while it waits) until it shows Paid. Set-up from
// pay_in_chat_test.dart (a person's chat: two buttons, the transfer card in the
// thread) and film_you_order_pay_test.dart (You, the chat). Skipped unless
// VIDEO_DIR is set. Run with TZ=Africa/Lagos.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep56_world.dart' show chatRow, letIn;
import 'my_chats_test.dart' show Api, answer;
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: berrybowl chapter 2, pay by transfer', (t) async {
    final start = DateTime.utc(2026, 12, 15, 12, 4); // 13:04 in Lagos
    late Film film;
    var started = false;
    DateTime clock() => started ? start.add(Duration(milliseconds: (film.now * 1000).round())) : start;
    var paid = false; // the transfer is paid
    var cardPaid = false; // and the chat's order card has caught up
    final api = Api();
    final row = chatRow('c1', 'Berrybowl Kitchen', 'Order BK-2041', '2026-12-15T12:03:00Z', business: 'bb1')..['hours'] = {'open': true, 'line': 'Open now, closes at 21:00'};
    api.routes['GET /v1/me/chats'] = (r) => r.url.queryParameters['archived'] == '1' ? {'chats': <Object>[], 'unread': 0} : {'chats': [row], 'unread': 0};
    api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    api.routes['GET /v1/me/orders'] = (_) => {'orders': <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/me/chats/c1'] = (_) => row;
    api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {'orders': <Object>[]};
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {
      'messages': [
        {
          'id': 'k1',
          'mine': false,
          'kind': 'card',
          'body': 'Order BK-2041',
          'read_at': null,
          'created_at': '2026-12-15T12:03:00Z',
          'card': {
            'type': 'order',
            'reference': 'BK-2041',
            'title': 'Order BK-2041',
            'status': cardPaid ? 'paid' : 'awaiting_payment',
            'total_kobo': 1250000,
            'due_kobo': cardPaid ? 0 : 1250000,
            'paid_kobo': cardPaid ? 1250000 : 0,
            'line': '2 × Berry Layer Parfait Set (Medium)',
            if (!cardPaid) 'pay_from_wallet': true,
            if (!cardPaid) 'ways_to_pay': ['transfer', 'wallet'],
          },
        },
      ],
      'more': false,
    };
    Map<String, dynamic> transfer(String state) => {
      'order': 'BK-2041',
      'reference': 'BK-2041',
      'due_kobo': state == 'paid' ? 0 : 1250000,
      'state': state,
      if (state != 'none') ...{
        'bank_name': 'Wema Bank',
        'account_number': '7821004963',
        'account_name': 'Taskiem / Berrybowl Kitchen',
        'amount_kobo': 1250000,
        'expires_at': DateTime.utc(2026, 12, 15, 13, 4, 30).toIso8601String(),
        if (state == 'paid') 'paid_at': '2026-12-15T12:05:20Z',
      },
    };
    var asked = false;
    api.routes['GET /v1/me/chats/c1/orders/BK-2041/transfer'] = (_) => transfer(paid ? 'paid' : (asked ? 'open' : 'none'));
    api.routes['POST /v1/me/chats/c1/orders/BK-2041/transfer'] = (_) {
      asked = true;
      return transfer('open');
    };

    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    final auth = api.auth();
    auth.me = Me.fromJson({
      'tenant_id': null,
      'tenant_name': null,
      'personal': true,
      'roles': <String>[],
      'permissions': <String>[],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Chiamaka Eze', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230188'},
      'businesses': <Object>[],
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: clock, presence: false)));
    await letIn(t);

    film = Film.start(t, 'berrybowl-ch2-pay-by-transfer');
    started = true;
    film.say('Chiamaka opens her Berrybowl Kitchen chat from You to pay.', who: 'Chiamaka · Berrybowl Kitchen');
    await film.hold(2.6);
    await film.tap(find.text('Berrybowl Kitchen').first, then: 0.8);
    await film.settle();
    await film.hold(0.8);

    film.say('The order card shows ₦12,500 due, with two ways to pay.');
    await film.hold(2.6);
    film.say('She taps Pay by transfer to get an account number.');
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
    film.say('She taps Copy on the number, then sends it from her bank.');
    await film.tap(find.bySemanticsLabel(RegExp('^Copy the account number')).first, then: 0.5);
    await film.hold(1.8);

    // The money arrives: the transfer card reads again (every 10 s) and shows
    // Paid; the chat's own read (every 4 s) then brings the order card up to date.
    paid = true;
    film.say('The card follows the payment by itself, waiting for her transfer.');
    await film.play(9.0);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await film.play(1.6);
    film.say('The transfer arrives, and the card shows Paid with the time.');
    await film.play(3.0);
    cardPaid = true;
    film.say('The order card then shows Paid, and its pay buttons are gone.');
    await film.play(4.6);
    await film.finish();
    expect(api.sent('POST', '/v1/me/chats/c1/orders/BK-2041/transfer'), hasLength(1));
  }, skip: !filming);
}
