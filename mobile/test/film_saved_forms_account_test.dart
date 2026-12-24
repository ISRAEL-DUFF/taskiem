// Saved objects film (Episode 7, "Use it on forms"): a bank account into a
// form. Bisi opens You › Settings › Your bank account and taps Saved beside
// the bank: her saved accounts open. The first time she puts the phone's
// passkey away: only the bank is filled. The second time she confirms it
// with the passkey and the number fills in too. Set-up: film_saved_world.dart,
// film_saved_world_b.dart (GatePasskeys).
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_forms_account_test.dart

import 'dart:async';

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_b.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, forms account', (t) async {
    final pk = gatePasskeys();
    final w = SavedWorldB();
    w.api.routes['GET /v1/me/payout-account'] = (_) => {'account': null, 'checked': false, 'words': ''};
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-forms-account');
    film.say('Bisi sets her own bank account for payouts, from her saved ones.', who: 'Bisi · her phone');
    await film.hold(2.8);
    film.say('On Chats, tap More, then Settings.');
    await film.tap(find.bySemanticsLabel('More').last, then: 1.0);
    await film.tap(find.text('Settings'), then: 1.2);
    await film.settle();
    film.say('Scroll to Your bank account and tap it.');
    await scrollTo(film, t, find.text('Your bank account'));
    await film.hold(0.6);
    await film.tap(find.text('Your bank account'), then: 1.2);
    await film.settle();

    film.say('Beside Bank, tap Saved. Pick Mum.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Fill from a saved bank account'), then: 1.2);
    await film.hold(1.2);
    pk.cancel = true;
    final gate = Completer<void>();
    pk.gate = gate;
    await film.tap(find.text('Mum'), then: 0.3);
    film.system('biometric', 2.2, title: 'Confirm with your passkey');
    film.say('The number needs your passkey. Put it away, and only the bank fills.');
    await film.play(2.2);
    gate.complete();
    pk.gate = null;
    await film.settle();
    await film.hold(3.0);

    film.say('Tap Saved again and pick Mum. This time confirm.');
    pk.cancel = false;
    await film.tap(find.bySemanticsLabel('Fill from a saved bank account'), then: 1.2);
    await film.hold(1.0);
    final gate2 = Completer<void>();
    pk.gate = gate2;
    await film.tap(find.text('Mum'), then: 0.3);
    film.system('biometric', 2.2, title: 'Confirm with your passkey');
    await film.play(2.2);
    gate2.complete();
    pk.gate = null;
    await film.settle();
    film.say('With your passkey, the account number fills in too.');
    await film.hold(3.2);
    await film.finish();
  }, skip: !filming, timeout: const Timeout(Duration(minutes: 40)));
}
