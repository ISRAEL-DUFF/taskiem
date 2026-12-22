// A Saved objects film (Episode 5, "Call it up", the second): two things
// carry the name @warehouse, Bisi's own flour store and the bakery's
// stockroom. In the Taskiem chat she types deliver P-7QX4KD to @warehouse; the
// "@" picker offers both, each marked Yours or The business's; Taskiem asks
// Which @warehouse? and she answers 2. Taskiem's words are the server's own
// (wa.saved.pick, wa.deliver.set). Set-up: film_saved_world.dart,
// film_saved_world_c.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_which_one_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-which-one --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world_c.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, which one', (t) async {
    final w = await openBisiChat(t);
    w.script.addAll([
      Turn('deliver P-7QX4KD to @warehouse', [says('Which @warehouse?\n1. Your own: Flour store\n2. Bisi\'s Bakes\'s: Bakery stockroom\nReply 1 or 2.')]),
      Turn('2', [says('P-7QX4KD will be delivered to @warehouse: 21 Obafemi Awolowo Way, Ikeja (Beside the pharmacy).')]),
    ]);

    final film = Film.start(t, 'saved-which-one');
    film.say('Bisi has two places called warehouse: hers, and the bakery’s.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.2);

    film.say('Open Taskiem and type your order, ending with @warehouse.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(0.8);
    final box = chatBox(t);
    await film.tap(box, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box, 'deliver P-7QX4KD to @warehouse', perKey: 0.09);
    await film.hold(0.4);

    film.say('The @ list names both, marked Yours and The business’s.');
    await film.hold(3.6);
    film.say('Tap Send. Taskiem asks which one you mean.');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(3.0);

    film.say('Reply with the number: 2 is the bakery’s stockroom.');
    final box2 = chatBox(t);
    await film.tap(box2, then: 0.3);
    await film.keyboard(true, kind: 'number');
    await film.type(box2, '2', perKey: 0.3);
    await film.hold(0.5);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(1.0);

    film.say('Taskiem sets the delivery to the stockroom’s street and landmark.');
    await film.hold(4.0);
    await film.finish();
    expect(w.unexpected, isEmpty);
  }, skip: !filming);
}
