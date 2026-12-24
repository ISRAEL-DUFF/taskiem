// A Saved objects film (Episode 3, "Save it from the app"): the other kinds.
// Bisi saves a person, a text, an account with a provider and a photo from
// You › Settings › Saved things › Save something: the chooser, each kind's
// own fields, the provider's type list, the photo from her gallery. Every
// step is the real route. Set-up: film_saved_world.dart, film_saved_world_b.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_six_kinds_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-six-kinds --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart' show Scrollable;
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_b.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, the other kinds', (t) async {
    bisiSetUp();
    final w = SavedWorldB();
    await pumpBisiPersonal(t, w);
    galleryHolds(await priceBoardPhoto(t), 'price-board.png');

    final film = Film.start(t, 'saved-six-kinds');
    film.say('Bisi keeps more than accounts: people, words, meters and photos.', who: 'Bisi · her phone');
    await film.hold(2.6);
    film.say('On Chats, tap More, then Settings, then Saved things.');
    await openOwnSaved(film, t);
    film.say('At the end of the list, tap Save something.');
    await scrollTo(film, t, find.text('Save something'));
    await film.hold(0.6);
    await film.tap(find.text('Save something'), then: 1.0);

    film.say('A person: name, title and the phone.');
    await film.tap(find.text('A person'), then: 1.0);
    await film.settle();
    await fill(film, t, 'Name to call it up by', 'tolu', perKey: 0.1);
    await fill(film, t, 'Title', 'Tolu Bankole', perKey: 0.06);
    await fill(film, t, 'Phone', '08031234567', kind: 'number', perKey: 0.07);
    await film.tap(find.text('Save').last, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('Words you repeat are a text. Save one.');
    await scrollTo(film, t, find.text('Save something'));
    await film.tap(find.text('Save something'), then: 1.0);
    await film.tap(find.text('A text'), then: 1.0);
    await film.settle();
    await fill(film, t, 'Name to call it up by', 'price-list', perKey: 0.07);
    await fill(film, t, 'Title', 'Price list', perKey: 0.08);
    await fill(film, t, 'The text', 'Bread 1,500. Cake 12,000.', perKey: 0.05);
    await film.tap(find.text('Save').last, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('A meter or smartcard is an account with a provider.');
    await scrollTo(film, t, find.text('Save something'));
    await film.tap(find.text('Save something'), then: 1.0);
    await film.tap(find.text('An account with a provider'), then: 1.0);
    await film.settle();
    await fill(film, t, 'Name to call it up by', 'shop-meter', perKey: 0.06);
    await fill(film, t, 'Title', 'Shop light', perKey: 0.08);
    await film.tap(find.text('Choose'), then: 1.0);
    await film.hold(0.8);
    await film.tap(find.text('Electricity'), then: 1.0);
    await fill(film, t, 'Provider', 'Ikeja Electric', perKey: 0.05);
    await fill(film, t, 'Number with them', '0456789012345', kind: 'number', perKey: 0.06);
    await film.tap(find.text('Save').last, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('A photo or document is kept too. Choose it from your gallery.');
    await scrollTo(film, t, find.text('Save something'));
    await film.tap(find.text('Save something'), then: 1.0);
    await film.tap(find.text('A photo or document'), then: 1.0);
    await film.settle();
    await film.tap(find.text('Choose a photo or PDF'), then: 1.0);
    await film.hold(0.8);
    await film.tap(find.text('A photo'), then: 1.4);
    await film.settle();
    await film.hold(1.4);
    film.say('Name it @price-board, give it a title, and tap Save.');
    await fill(film, t, 'Name to call it up by', 'price-board', perKey: 0.06);
    await fill(film, t, 'Title', 'Price board', perKey: 0.08);
    await film.tap(find.text('Save').last, then: 1.4);
    await film.settle();
    film.say('All of them sit in one list. Use the chips to filter by kind.');
    await film.drag(find.byType(Scrollable).first, const Offset(0, 1400), seconds: 0.9);
    await film.settle(2);
    await film.hold(1.6);
    await film.tap(find.text('People'), then: 1.2);
    await film.hold(2.8);
    await film.finish();
  }, skip: !filming, timeout: const Timeout(Duration(minutes: 40)));
}
