// A Saved objects film (Episode 3, "Save it from the app"): Bisi opens You ›
// Settings › Saved things, sees what she keeps, saves her sister's bank
// account and her home as places, then changes one and removes one. Every
// step is the real route: Chats › More › Settings › Saved things › Save
// something › the kind's sheet (the chooser, the keyboard, the bank list).
// Set-up: film_saved_world.dart (a stand-in server that keeps what is saved),
// adapted from saved_accounts_test.dart (the sheets) and film_you_keep_safe_test.dart
// (the You shell). Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_save_from_app_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-save-from-app --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/sheet.dart' show TkKitField;

import 'film.dart';
import 'film_saved_world.dart';
import 'support.dart' show loadFonts;

/// The box of the field named [label] in a sheet.
Finder boxOf(String label) => find.descendant(of: find.ancestor(of: find.text(label), matching: find.byType(TkKitField)).first, matching: find.byType(EditableText));

/// Taps a field by its label, then types [text] a key at a time. The box is
/// found once, so it keeps being the one typed into while the sheet moves.
Future<void> fill(Film film, WidgetTester t, String label, String text, {String kind = 'text', double perKey = 0.12}) async {
  await scrollTo(film, t, boxOf(label), sheet: true);
  final ctrl = t.widget<EditableText>(boxOf(label)).controller;
  final box = find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
  await film.tap(box, then: 0.2);
  await film.keyboard(true, kind: kind);
  await scrollTo(film, t, boxOf(label), sheet: true);
  await film.type(box, text, perKey: perKey);
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, save it from the app', (t) async {
    bisiSetUp();
    final w = SavedWorld();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-save-from-app');
    film.say('Bisi saves her sister’s account in the app, once.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('On Chats, tap More, then Settings.');
    await film.tap(find.bySemanticsLabel('More').last, then: 1.0);
    await film.tap(find.text('Settings'), then: 1.2);
    await film.settle();
    film.say('Scroll to Saved things and tap it.');
    await film.hold(1.0);
    await scrollTo(film, t, find.text('Saved things'));
    await film.hold(0.8);
    await film.tap(find.text('Saved things'), then: 1.4);
    await film.settle();
    film.say('These are only hers: an account, a place, a note, a meter.');
    await film.hold(3.4);

    film.say('At the end of the list, tap Save something.');
    await scrollTo(film, t, find.text('Save something'));
    await film.hold(0.6);
    await film.tap(find.text('Save something'), then: 1.0);
    film.say('Choose what it is: a bank account.');
    await film.hold(1.6);
    await film.tap(find.text('A bank account'), then: 1.2);
    await film.settle();

    film.say('Give it a short name to call it up by: sister.');
    await fill(film, t, 'Name to call it up by', 'sister', kind: 'text', perKey: 0.12);
    film.say('Add the title people read: Sister (Kemi).');
    await fill(film, t, 'Title', 'Sister (Kemi)', perKey: 0.1);
    await film.hold(0.4);

    film.say('Tap Bank and choose hers.');
    await film.tap(find.text('Choose the bank'), then: 1.0);
    await film.hold(0.8);
    await film.tap(find.text('Access Bank'), then: 1.0);
    await film.settle();

    film.say('Type the ten digits of her account number.');
    await fill(film, t, 'Account number', '0456123789', kind: 'number', perKey: 0.14);
    await film.hold(0.4);
    film.say('Tap Save account. It is kept as @sister.');
    await film.tap(find.text('Save account'), then: 1.4);
    await film.settle();
    await film.hold(2.4);

    film.say('Saved things can be places too. Tap Save something.');
    await scrollTo(film, t, find.text('Save something'));
    await film.tap(find.text('Save something'), then: 1.0);
    await film.hold(0.6);
    await film.tap(find.text('A place'), then: 1.2);
    await film.settle();
    film.say('Name it @home, title it Home, and type the street.');
    await fill(film, t, 'Name to call it up by', 'home', kind: 'text', perKey: 0.14);
    await fill(film, t, 'Title', 'Home', perKey: 0.14);
    await fill(film, t, 'Street and number', '3 Bode Thomas Street', perKey: 0.07);
    await fill(film, t, 'Area', 'Surulere', perKey: 0.12);
    await film.hold(0.4);
    film.say('Tap Save. Now @home is kept beside the account.');
    await film.tap(find.text('Save').last, then: 1.4);
    await film.settle();
    await film.hold(2.2);

    film.say('To change one, tap it, then Change.');
    await scrollTo(film, t, find.text('Sister (Kemi)'));
    await film.tap(find.text('Sister (Kemi)'), then: 1.2);
    await film.hold(1.0);
    await film.tap(find.text('Change'), then: 1.2);
    await film.settle();
    film.say('Fix the title and tap Save changes.');
    await fill(film, t, 'Title', 'Sister Kemi', kind: 'text', perKey: 0.1);
    await film.tap(find.text('Save changes'), then: 1.4);
    await film.settle();
    await film.hold(1.8);

    film.say('To remove one, tap it, then Remove, and confirm.');
    await film.tap(find.text('Sister Kemi'), then: 1.2);
    await film.hold(0.8);
    await film.tap(find.text('Remove'), then: 1.4);
    await film.hold(1.6);
    await film.tap(find.text('Remove').last, then: 1.4);
    await film.settle();
    film.say('Its name is free to use again.');
    await film.hold(3.0);
    await film.finish();
  }, skip: !filming);
}
