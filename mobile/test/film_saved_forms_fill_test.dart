// Saved objects film (Episode 7, "Use it on forms"): Bisi makes an invoice
// from Wallet › Money › Invoices › New invoice and taps Saved beside the
// customer: her saved people open, she picks Tolu and the name, phone and
// email fill in. Set-up: film_saved_world.dart, film_saved_world_b.dart
// (bisiPhone), film_money_b2_world.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_forms_fill_test.dart

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_ada_ep45_world.dart';
import 'film_money_b2_world.dart' show settle;
import 'film_saved_world.dart';
import 'film_saved_world_b.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, forms fill', (t) async {
    bisiSetUp();
    final w = SavedWorldB(mine: [...bisiOwnThings(), toluPerson()]);
    final f = Fixture('chat-tunde');
    final phone = bisiPhone(f, w, AdaWorld());
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: phone.home));
    await settle(t);
    final film = Film.start(t, 'saved-forms-fill');
    film.say('Bisi bills Tolu for a cake. She will not type his details.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(2.6);

    film.say('Open Wallet, then tap Money.');
    await film.tap(find.bySemanticsLabel('Wallet').last, then: 1.2);
    await film.settle();
    await film.tap(find.bySemanticsLabel(RegExp('^Money: ')).first, then: 1.2);
    await film.settle();
    film.say('Under Go to, tap Invoices.');
    await scrollTo(film, t, find.text('Invoices'));
    await film.tap(find.text('Invoices'), then: 1.2);
    await film.settle();
    film.say('Tap New invoice.');
    await film.tap(find.bySemanticsLabel('New invoice').first, then: 1.2);
    await film.settle();
    film.say('Beside Customer, tap Saved.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Pick from your saved people'), then: 1.2);
    await film.settle();
    film.say('Her saved people open. Pick Tolu Bankole.');
    await film.hold(1.6);
    await film.tap(find.text('Tolu Bankole'), then: 1.2);
    await film.settle();
    film.say('His name, phone and email are filled in for her.');
    await film.hold(3.0);
    await film.finish();
  }, skip: !filming, timeout: const Timeout(Duration(minutes: 40)));
}
