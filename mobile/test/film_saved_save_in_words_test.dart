// A Saved objects film (Episode 2, "Save it in words"): in her own Taskiem
// chat on You, Bisi types "save mum: GTBank 0123456789"; Taskiem shows what it
// understood (the card the server makes, engine/saved/card.go) with Save and
// Cancel; she taps Save, and "Saved as @mum" comes back. Then, on the real route
// You › Settings › Saved things, @mum is there. The chat words are the server's
// own (engine/lang/messages/en.json: wa.saved.save_ask, wa.saved.saved).
// Set-up: film_saved_world.dart and film_saved_world_a.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_save_in_words_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-save-in-words --out w.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/taskiem.dart' show TaskiemScreen;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_a.dart';
import 'support.dart' show loadFonts;

const _words = 'save mum: GTBank 0123456789';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, save it in words', (t) async {
    bisiSetUp();
    final w = SavedWorld(mine: bisiWithout(['mum']));
    final chat = SavedChat(w);
    chat.say(_words, (_) => [
      const Say(
        'Save this as @mum?\n\nMum\nBank: Guaranty Trust Bank\nAccount number: 0123456789\n\nIt goes in your own saved things, which only you see.',
        buttons: [('yes', 'Save'), ('cancel', 'Cancel')],
      ),
    ]);
    chat.press('yes', () => [
      Say('Saved as @mum. Type @mum any time to call it up.', then: () => w.mine.insert(0, bisiOwnThings().firstWhere((x) => x['name'] == 'mum'))),
    ]);
    chat.install();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-save-in-words');
    film.say('Bisi saves her mum’s account by telling Taskiem.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('On Chats, open Taskiem, your own conversation with the app.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('Type save, a name, a colon, then the bank and number.');
    final box = composerBox(t, TaskiemScreen);
    await film.tap(box.first, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box.first, _words, perKey: 0.07);
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(1.4);

    film.say('Taskiem shows what it understood and where it will be kept.');
    await film.hold(4.0);

    film.say('Tap Save.');
    await film.tap(find.text('Save').last, then: 0.8);
    await film.settle();
    await film.hold(1.0);

    film.say('Saved as @mum. From now on, @mum is enough.');
    await film.hold(3.6);
    await film.finish();
  });
}
