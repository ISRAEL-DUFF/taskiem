// A Saved objects film (Episode 9, "One name, many parts"): Bisi saves her
// mum's OPay account under @mum, which her GTBank account for Mum already
// has. Taskiem offers to group them: "@mum is taken by Mum (GTBank ••6789).
// Group them under @mum?", each keeping its own name (@mum-gtb, @mum-opay).
// She taps Group them and @mum becomes one name with two accounts.
// Real route: Chats > More > Settings > Saved things > Save something > A bank
// account > the sheet > Save account > the offer (409 group_offer, then
// POST /v1/me/saved/group). Set-up: film_saved_world.dart and
// film_saved_world_d.dart; sheets from saved_smart_test.dart. Skipped unless
// VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_group_offer_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-group-offer --out g.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_save_from_app_test.dart' show fill;
import 'film_saved_world.dart';
import 'film_saved_world_d.dart';
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, group offer', (t) async {
    bisiSetUp();
    final w = SavedWorldD();
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-group-offer');
    film.say('Bisi saves her mum’s OPay account. Mum is already saved.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('Open Saved things, from More, then Settings.');
    await openOwnSaved(film, t);
    film.say('Her mum’s GTBank account is saved as @mum.');
    await film.hold(2.6);

    film.say('At the end of the list, tap Save something.');
    await scrollTo(film, t, find.text('Save something'));
    await film.hold(0.4);
    await film.tap(find.text('Save something'), then: 1.0);
    await film.tap(find.text('A bank account'), then: 1.2);
    await film.settle();

    film.say('Give it the same name, mum, and a title of its own.');
    await fill(film, t, 'Name to call it up by', 'mum', perKey: 0.14);
    await fill(film, t, 'Title', 'Mum (OPay)', perKey: 0.1);
    film.say('Choose OPay, then type the account number.');
    await film.tap(find.text('Choose the bank'), then: 1.0);
    await film.tap(find.text('OPay'), then: 1.0);
    await film.settle();
    await fill(film, t, 'Account number', '8031230001', kind: 'number', perKey: 0.12);
    await film.hold(0.4);
    film.say('Tap Save account.');
    await film.tap(find.text('Save account'), then: 1.6);
    await film.settle();

    film.say('The name is taken, so Taskiem offers to group them.');
    await film.hold(3.4);
    film.say('Each keeps its own name. Tap Group them.');
    await film.hold(2.6);
    await film.tap(find.text('Group them'), then: 0.2);
    film.say('Now @mum is one name that holds both accounts.');
    await film.play(1.4);
    await film.settle();
    await film.drag(find.byType(Scrollable).first, const Offset(0, -420), seconds: 0.7);
    await film.hold(3.6);
    await film.finish();
  }, skip: !filming);
}
