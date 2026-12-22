// A Saved objects film (Episode 5, "Call it up"): in the Taskiem chat Bisi
// types @mum and Taskiem shows what it holds (the account masked, whether
// the bank's name is checked), @gate-code (the words in full) and
// where is @warehouse? (the address). Every step is the real route: Chats ›
// the Taskiem row › the composer, the "@" picker, Send. Taskiem's words are
// the server's own (engine/lang/messages/en.json: wa.saved.*), drawn as the
// bubbles the app draws. Set-up: film_saved_world.dart, film_saved_world_c.dart,
// adapted from film_money_pay_in_the_chat_test.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_call_it_up_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-call-it-up --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world_c.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, call it up', (t) async {
    final w = await openBisiChat(t);
    w.script.addAll([
      Turn('@mum', [says('@mum: Mum\nGuaranty Trust Bank, account number ••6789\nIts name is not checked with the bank yet.')]),
      Turn('@gate-code', [says('@gate-code: Estate gate code\n\n4471, press twice')]),
      Turn('where is @warehouse?', [says('@warehouse: Address: 14 Herbert Macaulay Way, Yaba')]),
    ]);

    Future<void> ask(String words, {double hold = 2.6}) async {
      final box = chatBox(t);
      await film.tap(box, then: 0.3);
      await film.keyboard(true, kind: 'text');
      await film.type(box, words, perKey: 0.08);
      await film.hold(0.5);
      await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
      await film.settle();
      await film.hold(hold);
    }

    film = Film.start(t, 'saved-call-it-up');
    film.say('Bisi keeps her details once, then asks for them by name.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.2);

    film.say('On Chats, open Taskiem, your own conversation with the app.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('Type @ and the name of what you saved: @mum.');
    await ask('@mum', hold: 3.0);

    film.say('Taskiem shows it, the account number masked, and the bank check.');
    await film.hold(2.6);

    film.say('A saved note comes back in full: the gate code.');
    await ask('@gate-code', hold: 3.0);

    film.say('Ask in words: where is @warehouse? Taskiem gives its address.');
    await ask('where is @warehouse?', hold: 3.4);

    film.say('Say the name, never the details. Taskiem finds them.');
    await film.hold(3.0);
    await film.finish();
    expect(w.unexpected, isEmpty);
  }, skip: !filming);
}

late Film film;
