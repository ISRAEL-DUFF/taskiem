// A Saved objects film (Episode 4, "Save without typing"): a friend's message
// holds his account details. Bisi holds the message, taps Save as… under More,
// and the sheet opens filled in (the bank, the number, the name the words gave;
// POST /v1/me/saved/read); she gives it a name and taps Save account. Then, in
// the same chat, she types "@ngozi", a name nothing has, and the picker offers
// Save "@ngozi"…: she chooses what it is (A person), types the phone, saves.
// Set-up: film_saved_world.dart, film_saved_world_a.dart, and the people chat
// of film_you_ep910_world.dart / film_you_keep_safe_test.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_save_as_message_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-save-as-message --out m.mp4 --captions --time 13:00

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_a.dart';
import 'film_you_ep910_world.dart' show youRoutes;
import 'my_chats_test.dart' show answer;
import 'people_test.dart' show peopleChat;
import 'package:taskiem/chat/menu.dart' show SelectionBar;
import 'support.dart' show loadFonts;

const _words = 'Pay the contribution here: Zenith Bank 2034567891, Account name: Dapo Ige';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, save as from a message', (t) async {
    bisiSetUp();
    final w = SavedWorldA();
    youRoutes(w.api, group: false, person: true);
    Map<String, dynamic> chatJson() => peopleChat(name: 'Dapo Ige', phone: '+2348031230066');
    w.api.routes['GET /v1/me/people/pc1'] = (_) => chatJson();
    w.api.routes['GET /v1/me/people/pc1/messages'] = (_) => {
      'messages': [
        {'id': 'm1', 'mine': false, 'kind': 'text', 'body': 'The contribution is Friday.', 'read_at': null, 'created_at': '2026-11-24T11:50:00Z'},
        {'id': 'm2', 'mine': false, 'kind': 'text', 'body': _words, 'read_at': null, 'created_at': '2026-11-24T11:52:00Z'},
      ],
      'more': false,
    };
    w.api.routes['POST /v1/me/people/pc1/read'] = (_) => answer({}, 204);
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-save-as-message');
    film.say('Dapo sent his account in a message. Bisi saves it.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('Open Dapo’s chat.');
    await film.tap(find.text('Dapo Ige').first, then: 1.2);
    await film.settle();
    await film.hold(1.0);

    film.say('Hold the message that has the account details.');
    await film.press(find.text(_words), seconds: 0.9, then: 0.6);
    await film.settle();
    await film.hold(1.4);

    film.say('Tap More, then Save as…');
    final bar = find.byType(SelectionBar);
    final more = find.descendant(of: bar, matching: find.bySemanticsLabel('More options'));
    if (more.evaluate().isNotEmpty) {
      await film.tap(more.first, then: 1.0);
      await film.settle();
    }
    await film.hold(0.6);
    await film.tap(find.text('Save as…').last, then: 1.2);
    await film.settle();

    film.say('Taskiem read the bank, the number and the name. Pick a name for it.');
    await film.hold(3.4);
    await fillField(film, t, 'Name to call it up by', 'dapo', perKey: 0.12);
    await film.hold(0.4);
    film.say('Tap Save account. Now @dapo is kept.');
    await film.tap(find.text('Save account'), then: 1.4);
    await film.settle();
    await film.hold(2.4);

    film.say('Any chat can save: type @ and a name nothing has yet.');
    final ctrl = t.widget<EditableText>(find.byType(EditableText).last).controller;
    final box = find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl);
    await film.tap(box.first, then: 0.3);
    await film.keyboard(true, kind: 'text');
    await film.type(box.first, '@ngozi', perKey: 0.18);
    await film.hold(2.6);

    film.say('Tap Save “@ngozi”… and say what it is.');
    await film.tap(find.text('Save "@ngozi"…'), then: 1.0);
    await film.settle();
    await film.hold(1.2);
    await film.tap(find.text('A person'), then: 1.2);
    await film.settle();

    film.say('Give her a title and a phone number, then tap Save.');
    await fillField(film, t, 'Title', 'Ngozi Eze', perKey: 0.1);
    await fillField(film, t, 'Phone', '08031230099', kind: 'number', perKey: 0.12);
    await film.hold(0.4);
    await film.tap(find.text('Save').last, then: 1.4);
    await film.settle();
    await film.hold(2.6);
    await film.finish();
  }, skip: !filming);
}
