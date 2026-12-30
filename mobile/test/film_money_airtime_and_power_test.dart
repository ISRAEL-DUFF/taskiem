// A film (Money and stock, Episode 2): Ada buys airtime for Tunde and
// electricity for the kitchen's meter. Wallet > Bills > Airtime (a saved
// number, its network, ₦2,000, Continue, Pay, PIN) then Bills > Electricity
// (the company, the meter checked, ₦10,000, Pay, PIN) > the token in groups
// of four with Copy. Set-up from bills_test.dart and film_money_b2_world.dart.
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films/money flutter test test/film_money_airtime_and_power_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/money/money-airtime-and-power --out x.mp4 --captions --time 14:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/chat/bills.dart' show BuyBillPage;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/theme/theme.dart';

import 'bills_test.dart' show billPayment, biller, light;
import 'film.dart';
import 'film_money_b2_world.dart';
import 'saved_stub.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: airtime and power', (t) async {
    final saved = SavedStub(mine: [
      savedThing('M1', 'mine', 'person', 'tunde', 'Tunde Bakare', '••4321', {'phone': '+2348035554321'}),
    ]);
    final f = Fixture('chat-tunde');
    var airtimePaid = false;
    var lightPaid = false;
    Map<String, dynamic> airtimeP(String status) => billPayment('a1', category: 'airtime', biller: 'MTN', billerId: 'mtn', kobo: 200000, customer: '••4321', status: status);
    Map<String, dynamic> lightP(String status) => {
      ...light('l1', status: status, token: status == 'paid' ? '1234-5678-9012-3456-7890' : null),
      'amount_kobo': 1000000,
      'account_name': 'ADA’S KITCHEN',
      'bill': {...(light('l1', status: status, token: status == 'paid' ? '1234-5678-9012-3456-7890' : null)['bill'] as Map), 'customer_name': 'ADA’S KITCHEN', 'address': '14 Herbert Macaulay Way, Yaba'},
    };
    final billers = [
      biller('mtn', 'MTN', 'airtime'),
      biller('airtel', 'Airtel', 'airtime'),
      biller('glo', 'Glo', 'airtime'),
      biller('9mobile', '9mobile', 'airtime'),
    ];
    final discos = [
      biller('ikeja-electric', 'Ikeja Electric', 'electricity', field: 'meter_number', meterTypes: ['prepaid', 'postpaid'], min: 100000, max: 50000000),
      biller('eko-electric', 'Eko Electric', 'electricity', field: 'meter_number', meterTypes: ['prepaid', 'postpaid'], min: 100000, max: 50000000),
    ];
    final world = adaPhone(
      f,
      also: (req) async {
        if (saved.answer(req) case final s?) return s;
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/bills/billers') {
          return ok({'billers': req.url.queryParameters['category'] == 'electricity' ? discos : billers});
        }
        if (req.method == 'POST' && p == '/v1/bills/validate') {
          return ok({'valid': true, 'customer_name': 'ADA’S KITCHEN', 'address': '14 Herbert Macaulay Way, Yaba', 'meter_type': 'prepaid', 'min_amount_kobo': 100000});
        }
        if (req.method == 'POST' && p == '/v1/bills/purchases') {
          final b = jsonDecode(req.body) as Map;
          return ok({'payment': b['category'] == 'airtime' ? airtimeP('prepared') : lightP('prepared')}, 201);
        }
        for (final (id, mk, paid) in [('a1', airtimeP, () => airtimePaid), ('l1', lightP, () => lightPaid)]) {
          if (p == '/v1/payments/$id') return ok({'payment': mk(paid() ? 'paid' : 'prepared')});
          if (req.method == 'POST' && p == '/v1/payments/$id/confirm') {
            if ((jsonDecode(req.body) as Map)['pin'] == null) {
              return ok({'error': 'confirm with your PIN', 'code': '', 'step_up': 'required', 'methods': ['pin'], 'pin_limit_kobo': 10000000}, 403);
            }
            if (id == 'a1') {
              airtimePaid = true;
            } else {
              lightPaid = true;
            }
            return ok({'payment': mk('paid')});
          }
        }
        return null;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: world.home));
    await settle(t);

    final film = Film.start(t, 'money-airtime-and-power');
    film.say('Ada tops up Tunde’s airtime and pays the kitchen’s electricity.', who: 'Ada · Ada’s Kitchen');
    await film.hold(3.2);
    film.say('She taps Wallet, then Bills on the card.');
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('Wallet').last, then: 1.2);
    await film.settle();
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Airtime, data and bills').first, then: 1.0);
    await film.settle();
    await film.hold(1.2);

    film.say('She picks Airtime from the four kinds of bill.');
    await film.hold(1.2);
    await film.tap(find.text('Airtime'), then: 1.0);
    await film.settle();
    await film.hold(0.8);

    film.say('She taps the saved phone number and picks Tunde Bakare.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('A saved phone number'), then: 1.0);
    await film.settle();
    await film.hold(0.8);
    await film.tap(find.text('Tunde Bakare'), then: 1.0);
    await film.settle();
    await film.hold(1.0);

    film.say('The number picks MTN. She taps ₦2,000, then Continue.');
    await film.hold(2.2);
    await film.tap(find.bySemanticsLabel('₦2,000'), then: 0.8);
    await t.ensureVisible(find.text('Continue'));
    await t.pump();
    await film.hold(0.6);
    await film.tap(find.text('Continue'), then: 1.0);
    await film.settle();
    await film.hold(1.2);

    film.say('Confirm shows what she is buying. She taps Pay ₦2,000.');
    await film.hold(2.8);
    await film.tap(find.text('Pay ₦2,000'), then: 0.8);
    await film.settle();
    await film.hold(0.6);
    for (final d in '1234'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await film.settle();
    await film.hold(0.8);
    film.say('The airtime is bought, and Tunde’s phone tops up.');
    await film.hold(3.0);
    await film.tap(find.text('Done').last, then: 1.0);
    await film.settle();
    await film.hold(0.8);

    film.say('For power she taps Bills again, then Electricity.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('Airtime, data and bills').first, then: 1.0);
    await film.settle();
    await film.hold(0.8);
    await film.tap(find.text('Electricity'), then: 1.0);
    await film.settle();
    await film.hold(0.8);

    film.say('She picks Ikeja Electric, the company on the kitchen’s meter.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('Which electricity company?'), then: 1.0);
    await film.settle();
    await film.tap(find.text('Ikeja Electric'), then: 1.0);
    await film.settle();
    await film.hold(0.6);

    film.say('She types the meter number. Taskiem checks it with the company.');
    final boxes = find.descendant(of: find.byType(BuyBillPage), matching: find.byType(EditableText));
    await film.tap(boxes.at(0), then: 0.2);
    await film.keyboard(true);
    await film.type(boxes.at(0), '45012345678', perKey: 0.15);
    await film.keyboard(false);
    await film.settle();
    await film.hold(0.8);

    film.say('The name on the meter shows large: Ada’s Kitchen. It is right.');
    await film.hold(3.2);
    film.say('She taps ₦10,000, then taps Continue to go on.');
    await film.tap(find.bySemanticsLabel('₦10,000'), then: 0.8);
    await t.ensureVisible(find.text('Continue'));
    await t.pump();
    await film.hold(0.6);
    await film.tap(find.text('Continue'), then: 1.0);
    await film.settle();
    await film.hold(2.0);

    film.say('She taps Pay ₦10,000 and types her PIN.');
    await film.tap(find.text('Pay ₦10,000'), then: 0.8);
    await film.settle();
    await film.hold(0.6);
    for (final d in '1234'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await film.settle();
    await film.hold(1.0);

    film.say('The token for the meter shows in groups of four, with Copy.');
    await film.hold(4.0);
    await film.finish();
    expect(airtimePaid && lightPaid, isTrue);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 7));
  }, skip: !filming);
}
