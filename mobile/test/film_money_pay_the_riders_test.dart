// A film (Money and stock, Episode 2): Ada pays her two riders in one go.
// Wallet > Send > Several people > Riders (what each is due) > what it is
// for > Check > Pay 2 people > the passkey (drawn) > sent. Set-up from
// pay_many_test.dart and film_money_b2_world.dart. Skipped unless VIDEO_DIR
// is set:
//
//   VIDEO_DIR=/tmp/films/money flutter test test/film_money_pay_the_riders_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/money/money-pay-the-riders --out money-pay-the-riders.mp4 --captions --time 14:00

import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_money_b2_world.dart';
import 'passkey_test.dart' show FakePasskeys;
import 'pay_many_test.dart' show batch;
import 'pay_test.dart' show payment;
import 'support.dart';

class _FilmPasskeys extends FakePasskeys {
  Completer<void>? gate;
  @override
  Future<Map<String, dynamic>> get(Map<String, dynamic> publicKey) async {
    await gate?.future;
    return super.get(publicKey);
  }
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: pay the riders', (t) async {
    final keys = _FilmPasskeys();
    final was = passkeys;
    passkeys = keys;
    addTearDown(() => passkeys = was);

    final emeka = payment('p1', payee: 'Emeka Nwosu', name: 'EMEKA NWOSU', bank: 'Guaranty Trust Bank', account: '••6789', kobo: 1800000);
    final kunle = payment('p2', payee: 'Kunle', name: 'KUNLE ADE', bank: 'Opay', account: '••1111', kobo: 1200000);
    var sent = false;
    final f = Fixture('chat-tunde');
    final world = adaPhone(
      f,
      also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/riders/pay') {
          return ok({
            'lines': [
              {'rider_id': 'R1', 'rider': 'Emeka Nwosu', 'deliveries': 6, 'fees_kobo': 1800000, 'owed_kobo': 0, 'net_kobo': 1800000, 'bank': 'GTBank ••6789'},
              {'rider_id': 'R2', 'rider': 'Kunle', 'deliveries': 4, 'fees_kobo': 1200000, 'owed_kobo': 0, 'net_kobo': 1200000, 'bank': 'Opay ••1111'},
            ],
            'payouts': <Object>[],
          });
        }
        if (req.method == 'POST' && p == '/v1/payment-batches') {
          return ok({'batch': batch('B1', [emeka, kunle], title: 'Riders’ pay', kind: 'riders')}, 201);
        }
        if (req.method == 'POST' && p == '/v1/me/step-up/options') {
          return ok({'publicKey': {'challenge': 'ch', 'rpId': 'taskiem.test'}});
        }
        if (req.method == 'POST' && p == '/v1/payment-batches/B1/confirm') {
          if (!(jsonDecode(req.body) as Map).containsKey('passkey')) {
            return ok({'error': 'confirm with your passkey', 'step_up': 'required', 'methods': ['passkey']}, 403);
          }
          sent = true;
          return ok({
            'batch': batch('B1', [{...emeka, 'status': 'sending'}, {...kunle, 'status': 'sending'}], title: 'Riders’ pay', kind: 'riders', status: 'sent'),
          }, 202);
        }
        if (req.method == 'GET' && p == '/v1/payment-batches/B1') {
          return ok({'batch': batch('B1', [{...emeka, 'status': 'paid'}, {...kunle, 'status': 'paid'}], title: 'Riders’ pay', kind: 'riders', status: 'sent')});
        }
        return null;
      },
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: world.home));
    await settle(t);

    final film = Film.start(t, 'money-pay-the-riders');
    film.say('Ada has two riders to pay for the week’s deliveries.', who: 'Ada · Ada’s Kitchen');
    await film.hold(3.0);
    film.say('She taps Wallet in the bottom bar of Taskiem.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Wallet').last, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('On the Wallet card, she taps the round Send button.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('Send money').first, then: 1.0);
    await film.settle();
    await film.hold(1.0);

    film.say('She picks Several people: one payment to a list of people.');
    await film.hold(1.6);
    await film.tap(find.text('Several people'), then: 1.0);
    await film.settle();
    await film.hold(1.0);

    film.say('She taps Riders, and each rider comes in with what is due.');
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('Add riders, with what each is due'), then: 1.0);
    await film.settle();
    await film.hold(3.0);

    film.say('Emeka is due ₦18,000 and Kunle ₦12,000: ₦30,000 in all.');
    await film.hold(1.6);
    await film.drag(find.text('Emeka Nwosu').first, const Offset(0, -260), seconds: 0.8);
    await film.hold(1.6);
    await film.drag(find.text('Emeka Nwosu').first, const Offset(0, 400), seconds: 0.6);
    await film.hold(0.4);
    final forAll = find.text('a delivery');
    await t.ensureVisible(forAll.first);
    await t.pump();
    film.say('What is it for, for all of them: a delivery.');
    await film.hold(1.0);
    await film.tap(forAll.first, then: 1.0);
    await film.hold(1.2);

    film.say('She taps Check, and the bank checks each account.');
    await film.hold(0.8);
    await t.ensureVisible(find.text('Check').last);
    await t.pump();
    await film.tap(find.text('Check').last, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('Check before you pay: each person, their bank and amount.');
    await film.hold(3.4);
    film.say('Paying several people at once needs her passkey.');
    await film.hold(3.0);

    film.say('She taps Pay 2 people, and the phone asks for her passkey.');
    await film.hold(1.2);
    final gate = Completer<void>();
    keys.gate = gate;
    await film.tap(find.text('Pay 2 people').last);
    film.system('biometric', 2.2, title: 'Confirm with your passkey', line: 'Pay 2 people ₦30,000');
    await film.play(2.2);
    gate.complete();
    film.say('Both riders are paid: ₦30,000 sent together in one go.');
    await film.play(1.0);
    await film.settle();
    await film.hold(3.2);
    await film.finish();
    expect(sent, isTrue);
  }, skip: !filming);
}
