// A Saved objects film (Episode 1, "The problem and the idea"): in her own
// Taskiem chat on You, Bisi types "@" and the things she saved appear by name;
// she narrows to @mum, sends it, and Taskiem tells her what @mum is (the
// server's own words: wa.saved.head, wa.saved.bank, wa.saved.not_checked). The
// "@" picker is the composer's own (SavedPicks, TagBox).
// Set-up: film_saved_world.dart and film_saved_world_a.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_the_idea_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-the-idea --out i.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/taskiem.dart' show TaskiemScreen;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_a.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, the idea', (t) async {
    bisiSetUp();
    final w = SavedWorld();
    final chat = SavedChat(w);
    chat.say('@mum', (_) => [const Say('@mum: Mum\nGuaranty Trust Bank, account number ••6789\nIts name is not checked with the bank yet.')]);
    chat.install();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-the-idea');
    film.say('Bisi keeps her mum’s account and her store by name.', who: 'Bisi · her phone');
    await film.hold(3.2);

    film.say('Open Taskiem, your own conversation with the app.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(0.8);

    film.say('Type @ and everything she saved is there, by name.');
    final box = composerBox(t, TaskiemScreen);
    await film.tap(box.first, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box.first, '@', perKey: 0.2);
    await film.hold(3.2);

    film.say('Type a few letters and the list narrows to @mum.');
    await film.type(box.first, '@mum', perKey: 0.25);
    await film.hold(2.4);

    film.say('Send it, and Taskiem says what @mum is.');
    await film.keyboard(false);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(4.0);

    film.say('Save it once, then say the name. Nothing typed twice.');
    await film.hold(3.2);
    await film.finish();
  });
}
