// A Schools film (Bright Hill Academy): a parent pays the term invoice inside
// the app. Mr Segun Danjuma opens Bright Hill Academy's chat from You; the
// school's invoice card for Dayo's First term fees offers Pay by transfer and
// Pay from wallet. He taps Pay by transfer: the account number is asked for
// (POST /v1/me/chats/{id}/invoices/{invoice}/transfer) and its card comes into
// the thread with the bank, the number and the name each with Copy, exactly how
// much to send and how long it is good for. The card follows the payment by
// itself until it shows Paid, and the invoice card shows Paid. Set-up copied
// from film_berrybowl_ch2_pay_by_transfer_test.dart and pay_in_chat_fakes.dart
// (the invoice card). Skipped unless VIDEO_DIR is set. Run with TZ=Africa/Lagos.
//
//   VIDEO_DIR=/tmp/films flutter test test/film_school_parent_pays_test.dart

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

  testWidgets('film: school, the parent pays', (t) async {
    final start = DateTime.utc(2026, 11, 11, 12, 4); // 13:04 in Lagos
    late Film film;
    var started = false;
    DateTime clock() => started ? start.add(Duration(milliseconds: (film.now * 1000).round())) : start;
    var paid = false; // the transfer is paid
    var cardPaid = false; // and the chat's invoice card has caught up
    final api = Api();
    final row = chatRow('c1', 'Bright Hill Academy', 'Invoice INV-0310', '2026-11-11T12:03:00Z', business: 'bha')..['hours'] = {'open': true, 'line': 'Open now, closes at 16:00'};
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
          'id': 'm-inv',
          'mine': false,
          'kind': 'card',
          'body': 'First term fees, Dayo Danjuma (Primary 4)',
          'read_at': null,
          'created_at': '2026-11-11T12:03:00Z',
          'card': {
            'type': 'invoice',
            'invoice_id': 'I2',
            'reference': 'INV-0310',
            'title': 'First term fees, Dayo Danjuma (Primary 4)',
            'total_kobo': 9200000,
            'status': cardPaid ? 'paid' : 'sent',
            'paid_kobo': cardPaid ? 9200000 : 0,
            'due_kobo': cardPaid ? 0 : 9200000,
            if (cardPaid) 'paid_at': '2026-11-11T12:05:20Z',
            if (!cardPaid) 'pay_from_wallet': true,
            if (!cardPaid) 'ways_to_pay': ['transfer', 'wallet'],
            'url': 'https://pay.taskiem.test/i/310',
          },
        },
      ],
      'more': false,
    };
    Map<String, dynamic> transfer(String state) => {
      'invoice': 'I2',
      'reference': 'INV-0310',
      'due_kobo': state == 'paid' ? 0 : 9200000,
      'state': state,
      'pay_from_wallet': state == 'open',
      if (state != 'none') ...{
        'bank_name': 'Wema Bank',
        'account_number': '9087654321',
        'account_name': 'Taskiem / Bright Hill Academy',
        'amount_kobo': 9200000,
        'expires_at': DateTime.utc(2026, 11, 11, 13, 4, 30).toIso8601String(),
        if (state == 'paid') 'paid_at': '2026-11-11T12:05:20Z',
      },
    };
    var asked = false;
    api.routes['GET /v1/me/chats/c1/invoices/I2/transfer'] = (_) => transfer(paid ? 'paid' : (asked ? 'open' : 'none'));
    api.routes['POST /v1/me/chats/c1/invoices/I2/transfer'] = (_) {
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
      'user': {'id': 'u1', 'name': 'Segun Danjuma', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348053353350'},
      'businesses': <Object>[],
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: clock, presence: false)));
    await letIn(t);

    film = Film.start(t, 'school-parent-pays');
    started = true;
    film.say('Mr Danjuma opens the Bright Hill Academy chat from You to pay.', who: 'Mr Danjuma · Dayo’s father');
    await film.hold(2.6);
    await film.tap(find.text('Bright Hill Academy').first, then: 0.8);
    await film.settle();
    await film.hold(0.8);

    film.say('The invoice card shows ₦92,000 due for Dayo, with two ways to pay.');
    await film.hold(3.0);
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

    paid = true;
    film.say('The card follows the payment by itself, waiting for his transfer.');
    await film.play(9.0);
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await film.play(1.6);
    film.say('The transfer arrives, and the card shows Paid with the time.');
    await film.play(3.0);
    cardPaid = true;
    film.say('The invoice card then shows Paid, and its pay buttons are gone.');
    await film.play(4.6);
    await film.finish();
    expect(api.sent('POST', '/v1/me/chats/c1/invoices/I2/transfer'), hasLength(1));
  }, skip: !filming);
}
