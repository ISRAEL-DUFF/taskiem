// Saved objects film (Episode 8, "Keep it safe"): who sees what. Bisi's own
// saved things are hers alone (You › Settings › Saved things, its footnote
// says so). The bakery's are seen by the whole team, accounts masked: the
// owner's page has Save something; Dami, who works there, has the same list
// and no Save something, and her rows do not open to change. Set-up:
// film_saved_world.dart, film_saved_world_b.dart (pumpBakery).
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_who_sees_test.dart

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_b.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, who sees what', (t) async {
    bisiSetUp();
    final w = SavedWorldB();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-who-sees');
    film.say('Bisi keeps her own saved things on her own phone.', who: 'Bisi · her phone');
    await film.hold(2.6);
    film.say('You, Settings, Saved things: only you see these.');
    await openOwnSaved(film, t);
    await film.hold(3.0);
    await scrollTo(film, t, find.textContaining('Only you see these'));
    await film.hold(3.0);

    film.say('The bakery has its own list. Everyone in the team sees it.', who: 'Bisi · Bisi’s Bakes');
    await pumpBakery(t, w, manage: true);
    await film.hold(1.6);
    await openBusinessSaved(film, t);
    await film.hold(2.4);
    film.say('Account numbers show masked. Bisi, the owner, can add and change.');
    await scrollTo(film, t, find.text('Save something'));
    await film.hold(3.0);

    film.say('Dami works there. She sees the same list.', who: 'Dami · Bisi’s Bakes');
    await pumpBakery(t, w, manage: false);
    await film.hold(1.6);
    await openBusinessSaved(film, t);
    await film.hold(2.4);
    film.say('She has no Save something: only owners and admins change them.');
    await scrollTo(film, t, find.textContaining('owners and admins'));
    await film.hold(3.4);
    await film.finish();
  }, skip: !filming, timeout: const Timeout(Duration(minutes: 40)));
}
