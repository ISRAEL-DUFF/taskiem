// A Saved objects film (Episode 2, "Save it in words", the rest of it): in
// Bisi's Bakes' Taskiem chat Bisi saves a place in words and taps Keep it to
// myself (it goes to her own list, not the bakery's), then an account number
// with no bank (Taskiem asks which bank), then the same with the bank: the
// bank's name for it comes back and she taps Save. The server's words are its
// own (wa.saved.save_ask, wa.saved.need_bank, wa.saved.bank_name,
// wa.saved.saved); the cards are engine/saved/card.go's Plain().
// Set-up: film_saved_world.dart and film_saved_world_a.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_save_more_words_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-save-more-words --out m.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/taskiem.dart' show TaskiemScreen;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_a.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

const _place = 'save @flour-store: 22 Ojuelegba Road, Surulere, beside the church';
const _noBank = 'save kunle-pay: 0456123789';
const _withBank = 'save kunle-pay: Access 0456123789';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, save more in words', (t) async {
    bisiSetUp();
    final w = SavedWorld();
    final chat = SavedChat(w, business: true);
    chat.say(_place, (_) => [
      const Say(
        'Save this as @flour-store?\n\nFlour store\nAddress: 22 Ojuelegba Road\nArea: Surulere\nLandmark: beside the church\n\nIt goes in Bisi’s Bakes\'s saved things.',
        buttons: [('yes', 'Save'), ('mine', 'Keep it to myself'), ('cancel', 'Cancel')],
      ),
    ]);
    chat.press('mine', () => [
      Say('Saved as @flour-store. Type @flour-store any time to call it up.', then: () {
        w.mine.add(savedThing('m-store', 'mine', 'place', 'flour-store', 'Flour store', 'Surulere', {'line': '22 Ojuelegba Road', 'area': 'Surulere', 'landmark': 'beside the church'}));
      }),
    ]);
    chat.say(_noBank, (_) => [const Say('Which bank is 0456123789 with? Say it again with the bank, like: save kunle-pay: GTBank 0456123789')]);
    chat.say(_withBank, (_) => [
      const Say(
        'Save this as @kunle-pay?\n\nKunle pay\nBank: Access Bank\nAccount number: 0456123789\nThe bank\'s name for it: KUNLE ADEYEMI\n\nIt goes in Bisi’s Bakes\'s saved things.',
        buttons: [('yes', 'Save'), ('mine', 'Keep it to myself'), ('cancel', 'Cancel')],
      ),
    ]);
    chat.press('yes', () => [
      Say('Saved as @kunle-pay. Type @kunle-pay any time to call it up.', then: () {
        w.business.add(savedThing('b-kp', 'business', 'bank_account', 'kunle-pay', 'Kunle pay', 'Access Bank ••3789', {
          'bank_name': 'Access Bank',
          'bank_code': '000014',
          'code_from': 'iswallet/taskiem',
          'account_number': '••3789',
        }, accountName: 'KUNLE ADEYEMI'));
      }),
    ]);
    await pumpBisiBusinessChat(t, w, chat);

    final film = Film.start(t, 'saved-save-more-words');
    film.say('Bisi saves things for the bakery by typing them.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.0);

    film.say('In the bakery’s Chats, open Taskiem.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.hold(0.8);

    film.say('Type save, a name, then the address as you would say it.');
    final box = composerBox(t, TaskiemScreen);
    await film.tap(box.first, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box.first, _place, perKey: 0.045);
    await film.hold(0.5);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(1.0);

    film.say('Taskiem reads a place and asks where it should be kept.');
    await film.hold(4.2);

    film.say('Keep it to myself puts it in her own saved things.');
    await film.tap(find.text('Keep it to myself'), then: 0.8);
    await film.settle();
    await film.hold(3.0);

    film.say('An account number with no bank? Taskiem asks which bank.');
    await film.tap(box.first, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box.first, _noBank, perKey: 0.05);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(3.6);

    film.say('Say it again with the bank. Taskiem checks the name.');
    await film.tap(box.first, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box.first, _withBank, perKey: 0.05);
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    await film.hold(4.2);

    film.say('Tap Save. It is kept for the whole bakery.');
    await film.tap(find.text('Save').last, then: 0.8);
    await film.settle();
    await film.hold(3.2);
    await film.finish();
  });
}
