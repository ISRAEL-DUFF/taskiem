// The footage of the ad "One name" (video/ads/smarto): a Smarto made and paid
// from Bisi's own Taskiem chat. Three films:
//
//   ad-smarto-save   "save ade: OPay 8031234567" when @ade is already his
//                    GTBank account: Taskiem offers to group them; Save.
//   ad-smarto-pay    "send 20k to @ade for lunch": Taskiem asks which account
//                    (always, when two fit); "opay"; Check and pay, Confirm,
//                    the PIN, the receipt, the card says Paid.
//   ad-smarto-one    "send 5k to @ade opay": the label said, nothing asked
//                    (api/saved_smart_requests_test.go).
//
// Taskiem's words are the server's own (engine/lang/messages/en.json:
// wa.smart.group_ask, wa.smart.which_account, wa.pay.prepared). Skipped unless
// VIDEO_DIR is set:
//
//   VIDEO_RATIO=3 VIDEO_DIR=$S/films/ad flutter test test/film_ad_smarto_test.dart

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_d.dart';
import 'support.dart' show loadFonts;
import 'you_pay_wallet_test.dart' show confirmByPin;

const _long = Timeout(Duration(minutes: 40));

void main() {
  setUpAll(loadFonts);

  Future<Finder> openChat(WidgetTester t, Film film) async {
    await film.hold(0.6);
    await film.tap(find.byKey(const ValueKey('row taskiem')), then: 1.0);
    await film.settle();
    await film.hold(0.8);
    return find.byType(EditableText);
  }

  Future<void> send(WidgetTester t, Film film, Finder box, String words, {double perKey = 0.0667}) async {
    await film.tap(box.first, then: 0.2);
    await film.keyboard(true, kind: 'text');
    film.say('type');
    await film.type(box.first, words, perKey: perKey);
    await film.hold(0.3);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(2.4);
  }

  testWidgets('film: ad, a Smarto made', (t) async {
    bisiSetUp();
    final w = SavedWorldD();
    w.installChat();
    w.chatAnswer = (said) => said.startsWith('save ade')
        ? [
            {
              'text': 'You already have @ade. Save this too and group them under @ade?\n\nAde\nBank: OPay\nAccount number: 8031234567\n\nIt goes in your own saved things, which only you see. Each keeps its own name too.',
              'buttons': [
                {'id': 'yes', 'title': 'Save'},
                {'id': 'cancel', 'title': 'Cancel'},
              ],
            },
          ]
        : null;
    await pumpBisiPersonal(t, w);
    final film = Film.start(t, 'ad-smarto-save');
    final box = await openChat(t, film);
    await send(t, film, box, 'save ade: OPay 8031234567');
    film.say('save');
    await film.tap(find.text('Save').last, then: 1.0);
    await film.finish();
  }, skip: !filming, timeout: _long);

  Future<Film> pay(WidgetTester t, String name, {required bool asked, required int kobo, required String amount, required String what}) async {
    bisiSetUp();
    final w = SavedWorldD();
    w.installChat();
    var paid = false;
    Map<String, dynamic> payment(bool done) => {...w.adePayment('p1', gtb: false), 'amount_kobo': kobo, 'purpose': 'other', 'purpose_note': what, 'status': done ? 'paid' : 'prepared', 'fee_kobo': done ? 2500 : null};
    w.api.routes['GET /v1/me/payments/p1'] = (_) => {'payment': payment(paid)};
    w.api.routes['GET /v1/me/taskiem-chat'] = (r) => {
      'messages': r.url.queryParameters.containsKey('after')
          ? <Object>[]
          : [for (final m in w.history) m['payment'] == null ? m : {...m, 'payment_status': paid ? 'paid' : 'prepared'}],
    };
    confirmByPin(w.api, 'p1', () {
      paid = true;
      return payment(true);
    });
    final card = {
      'kind': 'pay_ready',
      'text': 'Ready to pay $amount to Ade (ADE OLUWASEUN), OPay ••4567, for ${what.isEmpty ? 'something else' : what}.\nThe fee shows after paying.',
      'payment': 'p1',
      'payment_status': 'prepared',
    };
    w.chatAnswer = (said) => said == 'opay' || (!asked && said.contains('@ade opay'))
        ? [card]
        : said.contains('@ade')
        ? [
            {'text': 'Which account for @ade?\n1. GTB: GTBank ••5432\n2. Opay: OPay ••4567\n\nReply with the number, the bank or the last digits.'},
          ]
        : null;
    await pumpBisiPersonal(t, w);
    return Film.start(t, name);
  }

  testWidgets('film: ad, paid by a Smarto', (t) async {
    final film = await pay(t, 'ad-smarto-pay', asked: true, kobo: 2000000, amount: '₦20,000', what: 'lunch');
    final box = await openChat(t, film);
    await send(t, film, box, 'send 20k to @ade for lunch');
    film.say('which');
    await send(t, film, box, 'opay', perKey: 0.1);
    film.say('card');
    await film.hold(1.0);
    film.say('check');
    await film.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await film.settle();
    film.say('confirm');
    await film.hold(2.4);
    film.say('pay');
    await film.tap(find.text('Pay ₦20,000'), then: 0.8);
    await film.settle();
    await film.hold(0.4);
    film.say('pin');
    for (final d in '4829'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.1);
    }
    film.say('sending');
    await film.play(0.4);
    await film.settle();
    film.say('receipt');
    await film.hold(3.0);
    film.say('done');
    await film.tap(find.text('Done').last, then: 0.8);
    await film.settle();
    film.say('paid');
    await film.hold(2.4);
    await film.finish();
  }, skip: !filming, timeout: _long);

  testWidgets('film: ad, in one message', (t) async {
    final film = await pay(t, 'ad-smarto-one', asked: false, kobo: 500000, amount: '₦5,000', what: 'fuel');
    final box = await openChat(t, film);
    await send(t, film, box, 'send 5k to @ade opay for fuel');
    film.say('card');
    await film.hold(1.6);
    await film.finish();
  }, skip: !filming, timeout: _long);
}
