// A Saved objects film (Episode 10, "Your own kinds"): when no kind fits,
// Bisi makes her own. On her Saved page she taps Make a kind, starts from Car
// (Taskiem's starter: Plate number required, Insurance ends a date, Chassis
// number sensitive), switches Never share on for the chassis number, adds a
// field of her own, and taps Make it. Save something then offers A car.
// Real route: Chats > More > Settings > Saved things > Make a kind > Start
// from Car > Make it. Set-up: film_saved_world.dart + film_saved_world_d.dart;
// the sheet from saved_accounts_test.dart "custom kind with a starter".
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_make_a_kind_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-make-a-kind --out k.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/kit/sheet.dart' show TkKitField;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_d.dart';
import 'support.dart' show loadFonts;

/// The box of the last field named [label] in the sheet (a new field's).
Finder lastBoxOf(String label) => find.descendant(of: find.ancestor(of: find.text(label).last, matching: find.byType(TkKitField)).first, matching: find.byType(EditableText));

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, make a kind', (t) async {
    bisiSetUp();
    final w = SavedWorldD();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-make-a-kind');
    film.say('Bisi wants to save her car, but no kind fits it.', who: 'Bisi · her phone');
    await film.hold(2.8);

    film.say('Open Saved things, from More, then Settings.');
    await openOwnSaved(film, t);
    film.say('Under Your own kinds, tap Make a kind.');
    await scrollTo(film, t, find.text('Make a kind'));
    await film.hold(0.8);
    await film.tap(find.text('Make a kind'), then: 1.4);
    await film.settle();

    film.say('Taskiem offers starters. Tap Car to start from it.');
    await film.hold(2.4);
    await film.tap(find.text('Car'), then: 1.4);
    await film.settle();
    film.say('The kind is named Car, with its fields already there.');
    await film.hold(3.0);

    film.say('Plate number is Required: a car cannot be saved without it.');
    await scrollTo(film, t, find.text('Field 1'), sheet: true);
    await film.hold(3.2);

    film.say('Chassis number is Sensitive: sealed, shown only with your passkey.');
    await scrollTo(film, t, find.text('Field 3'), sheet: true);
    await film.drag(find.text('Field 3'), const Offset(0, -240), seconds: 0.8);
    await film.hold(3.0);
    film.say('Switch on Never share to keep it off anything you share.');
    await film.tap(find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'Never share').last, then: 1.2);
    await film.hold(1.8);

    film.say('Tap Add a field to add one of your own.');
    await scrollTo(film, t, find.text('Add a field'), sheet: true);
    await film.tap(find.text('Add a field'), then: 1.0);
    await film.settle();
    film.say('Label it Insurer. Words is already chosen.');
    await scrollTo(film, t, lastBoxOf('Label'), sheet: true);
    final ctrl = t.widget<EditableText>(lastBoxOf('Label')).controller;
    final box = find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await scrollTo(film, t, box, sheet: true);
    await film.type(box, 'Insurer', perKey: 0.12);
    await film.hold(0.8);

    film.say('Tap Make it.');
    await film.tap(find.text('Make it'), then: 1.6);
    await film.settle();
    await film.hold(1.4);
    film.say('Car is made. Save something now offers A car.');
    await scrollTo(film, t, find.text('Save something'));
    await film.tap(find.text('Save something'), then: 1.2);
    await film.hold(3.0);
    await film.finish();
  }, skip: !filming);
}
