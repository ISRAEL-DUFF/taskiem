// A Saved objects film (Episode 6, "Use it to pay and buy", the second):
// in the Taskiem chat Bisi types airtime 1k for @rider-kunle: Taskiem reads
// Kunle's phone from Saved, finds his network from the number, and prepares
// the purchase as a card; she taps Check and pay, taps Pay and types her PIN.
// Then pay light for @shop-meter: the card names the meter's company and the
// name on it; Check and pay, Pay, PIN, and the prepaid token shows in groups
// of four. Taskiem's words are the server's (wa.bill.prepared). Set-up:
// film_saved_world.dart, film_saved_world_c.dart, bills_test.dart (a purchase
// as the server answers it), film_money_airtime_and_power_test.dart (the pages).
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_airtime_and_bills_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-airtime-and-bills --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'bills_test.dart' show billPayment;
import 'film.dart';
import 'film_saved_world_c.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, airtime and bills', (t) async {
    final w = await openBisiChat(t);
    Map<String, dynamic> airtime(String status) => billPayment('a1', category: 'airtime', biller: 'MTN', billerId: 'mtn', kobo: 100000, customer: '••0077', status: status);
    Map<String, dynamic> power(String status, {String? token}) => billPayment(
      'l1',
      category: 'electricity',
      biller: 'Ikeja Electric',
      billerId: 'ikeja-electric',
      kobo: 1000000,
      field: 'meter_number',
      customer: '••1098',
      name: 'BISIS BAKES',
      meterType: 'prepaid',
      address: '5 Adeniran Ogunsanya Street, Surulere',
      status: status,
      hasToken: status == 'paid',
      token: token,
      feeQuote: 10000,
    );
    w.pay('a1', airtime('prepared'));
    w.pay('l1', power('prepared'));
    w.paidAs['a1'] = {...airtime('paid'), 'fee_kobo': 0};
    w.paidAs['l1'] = power('paid', token: '1234-5678-9012-3456-7890');
    w.script.addAll([
      Turn('airtime 1k for @rider-kunle', [payCard('Ready to buy ₦1,000 MTN airtime for @rider-kunle: MTN ••0077.\nBalance after: ₦249,000.', 'a1')]),
      Turn('buy 10k light for @shop-meter', [
        payCard('Ready to buy ₦10,000 Ikeja Electric prepaid electricity for @shop-meter: Ikeja Electric ••1098.\nName on it: BISIS BAKES\nAddress: 5 Adeniran Ogunsanya Street, Surulere\nPlus the provider’s fee of ₦100, taken from the wallet with it.\nBalance after: ₦239,900.', 'l1'),
      ]),
    ]);

    Future<void> ask(Film film, String words) async {
      final box = chatBox(t);
      await film.tap(box, then: 0.3);
      await film.keyboard(true, kind: 'text');
      await film.type(box, words, perKey: 0.07);
      await film.hold(0.5);
      await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
      await film.settle();
    }

    Future<void> pin(Film film) async {
      await film.settle();
      await film.hold(0.6);
      for (final d in '4829'.split('')) {
        await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.4);
      }
      await film.settle();
      await film.hold(0.6);
    }

    final film = Film.start(t, 'saved-airtime-and-bills');
    film.say('Bisi tops up Kunle’s airtime and buys light for the shop.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.0);

    film.say('In the Taskiem chat, type airtime, the amount and @rider-kunle.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(0.6);
    await ask(film, 'airtime 1k for @rider-kunle');
    await film.hold(1.0);

    film.say('Taskiem finds his number in Saved and prepares the airtime.');
    await film.hold(3.4);
    film.say('Tap Check and pay, then Pay ₦1,000, then your PIN.');
    await film.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await film.settle();
    await film.hold(2.0);
    await film.tap(find.text('Pay ₦1,000'), then: 0.0);
    await pin(film);

    film.say('The airtime is bought. Tap Done.');
    await film.hold(2.6);
    await film.tap(find.text('Done').last, then: 0.8);
    await film.settle();
    await film.hold(1.0);

    film.say('Light works the same: type buy 10k light for @shop-meter.');
    await ask(film, 'buy 10k light for @shop-meter');
    await film.hold(1.0);
    film.say('The card shows the meter’s company and the name on it.');
    await film.hold(3.6);
    film.say('Tap Check and pay, then Pay ₦10,000, then your PIN.');
    await film.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await film.settle();
    await film.hold(2.0);
    await film.tap(find.text('Pay ₦10,000'), then: 0.0);
    await pin(film);

    film.say('The token for the meter shows in groups of four.');
    await film.hold(4.0);
    await film.finish();
    expect(w.paidIds, containsAll(['a1', 'l1']));
    expect(w.unexpected, isEmpty);
  }, skip: !filming);
}
