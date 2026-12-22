// A Saved objects film (Episode 4, "Save without typing"): a friend sent two
// photos of account details. Bisi holds the first, taps More, then Save the
// account: the phone reads the words in the photo (the photo is not sent), and
// the sheet opens filled in. She names it and saves. The second photo is
// handwriting the phone cannot read: Save the account offers Read it with AI,
// she taps it, and the sheet fills in the same way. Real route: chat › hold a
// photo › More › Save the account (lib/chat/people_chat.dart,
// save_as.dart photoAccountItems).
// Set-up: film_saved_world.dart, film_saved_world_a.dart (a stand-in reader
// for the phone's text reading, as photo_ai_test.dart does).
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_save_from_photo_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-save-from-photo --out p.mp4 --captions --time 13:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/attachments.dart' show AttachmentView;
import 'package:taskiem/chat/menu.dart' show SelectionBar;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_a.dart';
import 'film_you_ep910_world.dart' show youRoutes;
import 'my_chats_test.dart' show answer;
import 'people_test.dart' show peopleChat;
import 'support.dart' show loadFonts;

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, save from a photo', (t) async {
    bisiSetUp();
    final w = SavedWorldA();
    final reader = photoSetUp(w);
    final note = photoFile('saved_account_note.png');
    final hand = photoFile('saved_handwritten_note.png');
    youRoutes(w.api, group: false, person: true);
    w.api.routes['GET /v1/me/people/pc1'] = (_) => peopleChat(name: 'Dapo Ige', phone: '+2348031230066');
    w.api.routes['GET /v1/me/people/pc1/messages'] = (_) => {
      'messages': [
        {'id': 'm1', 'mine': false, 'kind': 'text', 'body': 'Two accounts for the contribution.', 'read_at': null, 'created_at': '2026-11-24T11:50:00Z'},
        {
          'id': 'p1', 'mine': false, 'kind': 'text', 'body': '', 'read_at': null, 'created_at': '2026-11-24T11:51:00Z',
          'attachment': {'kind': 'photo', 'type': 'image/png', 'size': note.length, 'name': 'mine.png'},
        },
        {
          'id': 'p2', 'mine': false, 'kind': 'text', 'body': '', 'read_at': null, 'created_at': '2026-11-24T11:52:00Z',
          'attachment': {'kind': 'photo', 'type': 'image/png', 'size': hand.length, 'name': 'ngozi.png'},
        },
      ],
      'more': false,
    };
    w.api.routes['GET /v1/me/people/pc1/files/p1'] = (_) => http.Response.bytes(note, 200, headers: {'content-type': 'image/png'});
    w.api.routes['GET /v1/me/people/pc1/files/p2'] = (_) => http.Response.bytes(hand, 200, headers: {'content-type': 'image/png'});
    w.api.routes['POST /v1/me/people/pc1/read'] = (_) => answer({}, 204);
    w.api.routes['POST /v1/photo-text'] = (_) => http.Response(jsonEncode({'text': 'Ngozi Eze\nAccess Bank\n0456123789'}), 200, headers: {'content-type': 'application/json'});
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-save-from-photo');
    film.say('Dapo sent two photos of accounts. Bisi saves them.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('Open Dapo’s chat.');
    await film.tap(find.text('Dapo Ige').first, then: 1.2);
    await film.settle();
    await film.settle();
    await film.hold(1.2);

    Future<void> saveAccountFrom(Finder photo) async {
      await film.press(photo, seconds: 0.9, then: 0.6);
      await film.settle();
      await film.hold(0.8);
      final bar = find.byType(SelectionBar);
      final more = find.descendant(of: bar, matching: find.bySemanticsLabel('More options'));
      if (more.evaluate().isNotEmpty) {
        await film.tap(more.first, then: 1.0);
        await film.settle();
      }
      await film.hold(0.6);
    }

    film.say('Hold the first photo, then tap More.');
    reader.words = 'Dapo Ige\nZenith Bank\n2034567891';
    await saveAccountFrom(find.byType(AttachmentView).first);
    film.say('Tap Save the account. The phone reads the photo itself.');
    await film.tap(find.text('Save the account').last, then: 0.6);
    await film.settle();
    await film.settle();
    await film.hold(2.4);

    film.say('The bank, number and name are filled in. Name it.');
    await fillField(film, t, 'Name to call it up by', 'dapo-zenith', perKey: 0.1);
    await film.hold(0.4);
    film.say('Tap Save account.');
    await film.tap(find.text('Save account'), then: 1.4);
    await film.settle();
    await film.hold(2.0);

    film.say('The second photo is handwriting. Hold it, then tap More.');
    reader.words = '';
    await saveAccountFrom(find.byType(AttachmentView).last);
    await film.tap(find.text('Save the account').last, then: 0.6);
    await film.settle();
    await film.settle();
    film.say('The phone found no number, so Taskiem offers to read it.');
    await film.hold(3.4);
    await film.tap(find.text('Read it with AI'), then: 0.6);
    for (var i = 0; i < 6; i++) {
      await film.settle();
    }
    expect(find.text('Save an account'), findsOneWidget);
    await film.hold(1.6);

    film.say('Name it and save. The photo was read once, not kept.');
    await fillField(film, t, 'Name to call it up by', 'ngozi', perKey: 0.12);
    await film.tap(find.text('Save account'), then: 1.4);
    await film.settle();
    await film.hold(2.4);
    await film.finish();
  });
}
