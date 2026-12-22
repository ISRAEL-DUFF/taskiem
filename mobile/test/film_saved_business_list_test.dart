// A Saved objects film (Episode 11, "For the business"): Bisi opens her
// bakery's Saved things (Chats › More › Settings › Saved › Saved things),
// reads which accounts the bank has named, saves a new account and sees the
// bank's name for it before she saves. Every step is the real route; the
// bank's answer is the stand-in server's (film_saved_world.dart).
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_business_list_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-business-list --out s.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_save_from_app_test.dart' show fill;
import 'film_saved_world.dart';
import 'film_saved_world_e.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, the business list', (t) async {
    bisiSetUp();
    final w = SavedWorld();
    w.business.add(packagingUnchecked());
    w.bankNames['2012000111'] = 'SWEET SUGAR SUPPLIES LTD';
    await pumpBakeryE(t, w);

    final film = Film.start(t, 'saved-business-list');
    film.say('Bisi keeps the bakery’s accounts where the whole team can use them.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.2);

    film.say('On Chats, tap the three dots, then Settings.');
    await film.tap(find.bySemanticsLabel('More about the chats'), then: 1.0);
    await film.tap(find.text('Settings'), then: 1.2);
    await film.settle();
    film.say('Under Saved, tap Saved things.');
    await film.hold(0.8);
    await scrollTo(film, t, find.text('Saved things'));
    await film.hold(0.8);
    await film.tap(find.text('Saved things'), then: 1.4);
    await film.settle();

    film.say('Everyone in the business sees them, account numbers masked.');
    await film.hold(3.6);
    film.say('Checked means the bank gave back the name on the account.');
    await film.hold(3.6);
    film.say('Not checked means the bank has not named it yet. Tap one.');
    await scrollTo(film, t, find.text('Mama Ngozi (packaging)'));
    await film.hold(2.4);
    await film.tap(find.text('Mama Ngozi (packaging)'), then: 1.2);
    film.say('The menu says why: this bank was not in the list.');
    await film.hold(4.0);
    await film.tap(find.bySemanticsLabel('Close').last, then: 1.0);
    await film.settle();

    film.say('To add one, tap Save something, then A bank account.');
    await scrollTo(film, t, find.text('Save something'));
    await film.hold(0.4);
    await film.tap(find.text('Save something'), then: 1.0);
    await film.hold(0.8);
    await film.tap(find.text('A bank account'), then: 1.2);
    await film.settle();

    film.say('Name it sugar, and give it a title.');
    await fill(film, t, 'Name to call it up by', 'sugar', perKey: 0.12);
    await fill(film, t, 'Title', 'Sweet Sugar Supplies', perKey: 0.08);
    film.say('Choose the bank, then type the ten digits.');
    await film.tap(find.text('Choose the bank'), then: 1.0);
    await film.hold(0.8);
    await film.tap(find.text('Zenith Bank'), then: 1.0);
    await film.settle();
    await fill(film, t, 'Account number', '2012000111', kind: 'number', perKey: 0.13);
    await film.hold(0.5);
    await film.settle();
    film.say('The bank’s name for it shows before anything is saved.');
    await film.hold(3.4);

    film.say('Tap Save account. It joins the list as Checked.');
    await film.tap(find.text('Save account'), then: 1.4);
    await film.settle();
    await scrollTo(film, t, find.text('Sweet Sugar Supplies'));
    await film.hold(3.0);
    await film.finish();
  });
}
