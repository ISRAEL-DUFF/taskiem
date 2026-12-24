// Saved objects film (Episode 8, "Keep it safe"): Bisi's saved account shows
// only its last four digits. She taps Mum, then Show the number; the phone
// asks for her passkey, and the number shows in the row. Leaving the page and
// opening it again, the number is masked again. Set-up: film_saved_world.dart,
// film_saved_world_b.dart (GatePasskeys).
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_reveal_number_test.dart

import 'dart:async';

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_b.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, reveal the number', (t) async {
    final pk = gatePasskeys();
    final w = SavedWorldB();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-reveal-number');
    film.say('Bisi’s saved accounts show only the last four digits.', who: 'Bisi · her phone');
    await film.hold(2.4);
    film.say('On Chats, tap More, then Settings, then Saved things.');
    await openOwnSaved(film, t);
    await film.hold(2.4);

    film.say('To see a whole number, tap the account, then Show the number.');
    await film.tap(find.text('Mum'), then: 1.4);
    await film.hold(1.6);
    final gate = Completer<void>();
    pk.gate = gate;
    await film.tap(find.text('Show the number'), then: 0.3);
    film.system('biometric', 2.4, title: 'Confirm with your passkey');
    film.say('The phone asks for your passkey, every time.');
    await film.play(2.4);
    gate.complete();
    pk.gate = null;
    await film.settle();
    film.say('Only then the whole number shows, in the row.');
    await film.hold(3.2);

    film.say('Leave the page and come back: it is hidden again.');
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 1.2);
    await film.hold(0.6);
    await film.tap(find.text('Saved things'), then: 1.4);
    await film.settle();
    await film.hold(3.2);
    await film.finish();
  }, skip: !filming, timeout: const Timeout(Duration(minutes: 40)));
}
