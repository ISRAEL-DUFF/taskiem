// A Saved objects film (Episode 10, "Your own kinds"): Bisi has made a Car
// kind (Plate number, Insurance ends, Chassis number kept sealed). She saves
// her car as @car, taps it and Show hidden, and her passkey shows the chassis
// number in full. Then, in her Taskiem chat, "remind me when @car insurance is
// due" is answered with the server's own words (en.json wa.remind.set), and
// "my reminders" lists it (wa.remind.list).
// Real route: Chats > More > Settings > Saved things > Save something > A car;
// the row > Show hidden (the passkey); back to Chats > the Taskiem chat.
// Set-up: film_saved_world.dart + film_saved_world_d.dart; the sheets from
// saved_accounts_test.dart "custom kind". Skipped unless VIDEO_DIR is set:
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_car_and_reminder_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-car-and-reminder --out c.mp4 --captions --time 13:00

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_save_from_app_test.dart' show fill;
import 'film_saved_world.dart';
import 'film_saved_world_d.dart';
import 'saved_stub.dart' show savedKind;
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, a car and a reminder', (t) async {
    bisiSetUp();
    final keys = filmPasskeys();
    final w = SavedWorldD();
    // The Car kind, made earlier (the previous film).
    w.myKinds.add(
      savedKind('k-car', 'Car', [
        {'key': 'plate_number', 'label': 'Plate number', 'type': 'text', 'required': true},
        {'key': 'insurance_ends', 'label': 'Insurance ends', 'type': 'date'},
        {'key': 'chassis_number', 'label': 'Chassis number', 'type': 'text', 'sensitive': true},
      ])..['count'] = 0,
    );
    w.installChat();
    w.chatAnswer = (said) {
      if (said.startsWith('remind me when @car')) {
        return [
          {'text': 'I’ll remind you on 3 Mar 2027 that @car’s Insurance ends is due, and each year after. Say *my reminders* to see them.'},
        ];
      }
      if (said == 'my reminders') {
        return [
          {'text': 'Your reminders:\n• @car: Insurance ends, 3 Mar 2027, each year\nTo stop one: stop reminding me about @car'},
        ];
      }
      return null;
    };
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-car-and-reminder');
    film.say('Bisi keeps her car’s papers, and its insurance date, in Taskiem.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('Open Saved things, from More, then Settings.');
    await openOwnSaved(film, t);
    film.say('Tap Save something, then A car.');
    await scrollTo(film, t, find.text('Save something'));
    await film.tap(find.text('Save something'), then: 1.0);
    await film.tap(find.text('A car'), then: 1.2);
    await film.settle();

    film.say('Name it car, call it My car, and fill in its fields.');
    await fill(film, t, 'Name to call it up by', 'car', perKey: 0.12);
    await fill(film, t, 'Title', 'My car', perKey: 0.1);
    await fill(film, t, 'Plate number', 'LND482KJ', perKey: 0.08);
    await fill(film, t, 'Insurance ends', '2027-03-03', perKey: 0.1);
    await fill(film, t, 'Chassis number', 'AX5521K078', perKey: 0.08);
    await film.hold(0.4);
    film.say('Tap Save. The chassis number is kept sealed.');
    await film.tap(find.text('Save').last, then: 1.6);
    await film.settle();

    film.say('To read the sealed number, tap the car, then Show hidden.');
    await scrollTo(film, t, find.text('My car'));
    await film.tap(find.text('My car'), then: 1.4);
    await film.hold(1.6);
    keys.gate = Completer<void>();
    await film.tap(find.text('Show hidden'), then: 0.3);
    film.system('biometric', 2.2, title: 'Confirm with your passkey', line: 'Show My car’s hidden details');
    await film.play(2.2);
    keys.gate!.complete();
    keys.gate = null;
    await film.settle();
    film.say('Only her passkey opens it: the chassis number, in full.');
    await film.hold(3.0);
    await film.tap(find.text('Done'), then: 1.0);

    film.say('Back to Chats. Open the Taskiem chat.');
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).last, then: 0.8);
    await film.settle();
    await film.tap(find.byKey(const ValueKey('row taskiem')), then: 1.4);
    await film.settle();
    film.say('Ask for a reminder: remind me when @car insurance is due.');
    final box = find.byType(EditableText);
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(box, 'remind me when @car insurance is due', perKey: 0.07);
    await film.hold(0.4);
    await film.tap(find.bySemanticsLabel('Send'), then: 1.4);
    await film.settle();
    await film.hold(3.2);

    film.say('Say my reminders any time to see them.');
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(box, 'my reminders', perKey: 0.1);
    await film.hold(0.4);
    await film.tap(find.bySemanticsLabel('Send'), then: 1.4);
    await film.settle();
    await film.hold(3.4);
    await film.finish();
  }, skip: !filming);
}
