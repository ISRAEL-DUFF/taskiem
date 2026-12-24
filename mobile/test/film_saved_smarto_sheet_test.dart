// A Saved objects film (Episode 9, "One name, many parts"): Bisi opens her
// @ade, which holds Ade's GTBank account, his OPay account and his phone, in
// its sheet: each part with its label, Main on the first of its kind. She
// makes Opay the main account (Make main), renames his phone's label (Rename
// label), takes the phone out (Remove from @ade), takes GTB out, and with one
// part left Taskiem offers the name back ("Only @ade-opay is left in @ade.
// Give it the name @ade back?"); Yes.
// Real route: Chats > More > Settings > Saved things > the Smarto's row >
// a part > its menu. Set-up: film_saved_world.dart + film_saved_world_d.dart;
// sheets from saved_smart_test.dart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_smarto_sheet_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-smarto-sheet --out s.mp4 --captions --time 13:00

import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_save_from_app_test.dart' show fill;
import 'film_saved_world.dart';
import 'film_saved_world_d.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, the Smarto sheet', (t) async {
    bisiSetUp();
    final w = SavedWorldD();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-smarto-sheet');
    film.say('Bisi keeps three things of Ade’s under one name.', who: 'Bisi · her phone');
    await film.hold(2.8);

    film.say('Open Saved things, from More, then Settings.');
    await openOwnSaved(film, t);
    film.say('@ade is a group: his two accounts and his phone.');
    await scrollTo(film, t, find.text('@ade · GTB · Opay · Phone'));
    await film.hold(2.6);

    film.say('Tap the group to see its parts.');
    await film.tap(find.text('@ade · GTB · Opay · Phone'), then: 1.4);
    await film.settle();
    film.say('Each part has a label. Add a part and Ungroup are here too.');
    await film.hold(3.6);

    film.say('Tap Opay, then Make main.');
    await film.tap(find.text('Opay'), then: 1.2);
    await film.hold(0.6);
    await film.tap(find.text('Make main'), then: 1.6);
    await film.settle();
    film.say('Opay now carries the Main mark.');
    await film.hold(2.4);

    film.say('Tap the phone, then Rename label.');
    await film.tap(find.text('Phone'), then: 1.2);
    await film.hold(0.6);
    await film.tap(find.text('Rename label'), then: 1.2);
    await film.settle();
    film.say('Type its new label, Mobile, and tap Save.');
    await fill(film, t, 'Label', 'Mobile', perKey: 0.12);
    await film.hold(0.4);
    await film.tap(find.text('Save').last, then: 1.6);
    await film.settle();

    film.say('To take a part out, tap it, then Remove from @ade.');
    await film.tap(find.text('Mobile'), then: 1.2);
    await film.hold(0.6);
    await film.tap(find.text('Remove from @ade'), then: 1.6);
    await film.settle();
    await film.hold(1.6);

    film.say('Take GTB out too. One part is left.');
    await film.tap(find.text('GTB'), then: 1.2);
    await film.hold(0.4);
    await film.tap(find.text('Remove from @ade'), then: 1.8);
    await film.settle();
    film.say('Taskiem offers the name back to the part left. Tap Yes.');
    await film.hold(3.4);
    await film.tap(find.text('Yes'), then: 1.6);
    await film.settle();
    film.say('@ade-opay is @ade again, one account on its own.');
    await film.hold(3.2);
    await film.finish();
  }, skip: !filming);
}
