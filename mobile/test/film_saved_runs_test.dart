// A Saved objects film (Episode 11, "For the business"): Bisi opens the
// bakery's @rider-kunle, Change, and reads "Runs that read it": the workflows
// that used the saved account, which steps read it, and how each run went.
// Real route: Chats › More › Settings › Saved › Saved things › the row ›
// Change (the Runs section sits under the thing's fields, for those who may
// read runs). Stand-in server: film_saved_world.dart and film_saved_world_e.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_runs_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-runs --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_e.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, the runs that read it', (t) async {
    bisiSetUp();
    final w = SavedWorld();
    await pumpBakeryE(
      t,
      w,
      mine: runsRoute('b-kunle', [
        runOf('r3', 'Orders to the rider', ['send'], 3, 'running', '2026-11-24T08:00:00Z'),
        runOf('r2', 'Orders to the rider', ['note', 'send'], 3, 'failed', '2026-11-20T08:00:00Z'),
        runOf('r1', 'Saturday deliveries', ['send'], 2, 'completed', '2026-11-13T08:00:00Z'),
      ]),
    );

    final film = Film.start(t, 'saved-runs');
    film.say('Bisi checks which workflows use her rider’s number.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.0);

    film.say('On Chats, tap the three dots, then Settings.');
    await film.tap(find.bySemanticsLabel('More about the chats'), then: 1.0);
    await film.tap(find.text('Settings'), then: 1.2);
    await film.settle();
    film.say('Under Saved, tap Saved things.');
    await scrollTo(film, t, find.text('Saved things'));
    await film.hold(0.6);
    await film.tap(find.text('Saved things'), then: 1.4);
    await film.settle();

    film.say('Tap the rider’s saved number, then Change.');
    await film.hold(0.8);
    await film.tap(find.text('Kunle (rider)'), then: 1.4);
    await film.hold(1.0);
    await film.tap(find.text('Change'), then: 1.4);
    await film.settle();
    await bisiLoad(t);

    film.say('Scroll down to Runs that read it.');
    await film.hold(0.6);
    await scrollTo(film, t, find.text('Runs that read it'), sheet: true);
    await scrollTo(film, t, find.text('Orders to the rider').last, sheet: true);
    await film.hold(1.0);
    film.say('Each run shows its workflow, the steps that read it, its version.');
    await film.hold(4.0);
    film.say('Going or Failed tells how each run stands.');
    await film.hold(3.6);
    await film.finish();
  });
}
