// A Saved objects film (Episode 11, "For the business"): Bisi saves her
// suppliers from a spreadsheet saved as CSV. Real route: Chats › More ›
// Settings › Saved › Saved things › Import from a file › Choose a CSV file
// (the phone's own file chooser, which the film does not draw) › the plan of
// what would be saved, what is saved already skipped › Save 3 things › the
// result › Done. Stand-in server: film_saved_world.dart / film_saved_world_e.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_import_csv_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-import-csv --out s.mp4 --captions --time 13:00

import 'dart:convert' show utf8;
import 'dart:typed_data' show Uint8List;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/saved_import.dart' show pickSavedFile;

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_e.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

const _csv = 'title,name,bank,account_number,phone,street,area\n'
    'Sweet Sugar Supplies,sugar,Zenith Bank,2012000111,,,\n'
    'Alhaji Musa (flour),flour-man,Zenith Bank,2012345678,,,\n'
    'Mama Ngozi (packaging),ngozi,,,08031230099,,\n'
    'Cold room,cold-room,,,,21 Bode Thomas Street,Surulere\n';

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, import from a file', (t) async {
    bisiSetUp();
    final was = pickSavedFile;
    pickSavedFile = () async => (name: 'suppliers.csv', bytes: Uint8List.fromList(utf8.encode(_csv)));
    addTearDown(() => pickSavedFile = was);
    final w = SavedWorld();
    final rows = [
      {'line': 2, 'name': 'sugar', 'title': 'Sweet Sugar Supplies', 'kind': 'bank_account', 'hint': 'Zenith Bank ••0111'},
      {'line': 3, 'name': 'flour-man', 'title': 'Alhaji Musa (flour)', 'kind': 'bank_account', 'hint': 'Zenith Bank ••5678', 'skip': true},
      {'line': 4, 'name': 'ngozi', 'title': 'Mama Ngozi (packaging)', 'kind': 'person', 'hint': '0803•••0099'},
      {'line': 5, 'name': 'cold-room', 'title': 'Cold room', 'kind': 'place', 'hint': 'Surulere'},
    ];
    Map<String, dynamic> thing(String name) => switch (name) {
      'sugar' => savedThing('b-sugar', 'business', 'bank_account', 'sugar', 'Sweet Sugar Supplies', 'Zenith Bank ••0111', {'bank_name': 'Zenith Bank', 'bank_code': '000015', 'code_from': 'iswallet/taskiem', 'account_number': '••0111'}, accountName: 'SWEET SUGAR SUPPLIES LTD'),
      'ngozi' => savedThing('b-ngozi', 'business', 'person', 'ngozi', 'Mama Ngozi (packaging)', '0803•••0099', {'phone': '0803•••0099'}),
      _ => savedThing('b-cold', 'business', 'place', 'cold-room', 'Cold room', 'Surulere', {'line': '21 Bode Thomas Street', 'area': 'Surulere'}),
    };
    await pumpBakeryE(t, w, mine: importRoute(w, _csv, rows, thing: thing));

    final film = Film.start(t, 'saved-import-csv');
    film.say('Bisi has her suppliers in a spreadsheet. She saves them in one go.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.4);

    film.say('Open Settings, then Saved things.');
    await film.tap(find.bySemanticsLabel('More about the chats'), then: 1.0);
    await film.tap(find.text('Settings'), then: 1.2);
    await film.settle();
    await scrollTo(film, t, find.text('Saved things'));
    await film.hold(0.6);
    await film.tap(find.text('Saved things'), then: 1.4);
    await film.settle();

    film.say('Scroll to Import from a file and tap it.');
    await scrollTo(film, t, find.text('Import from a file'));
    await film.hold(0.8);
    await film.tap(find.text('Import from a file'), then: 1.4);
    await film.settle();
    film.say('It reads a CSV: the first line names the columns.');
    await film.hold(3.2);

    film.say('Tap Choose a CSV file, then pick it from the phone’s files.');
    await film.tap(find.text('Choose a CSV file'), then: 1.2);
    await bisiLoad(t);
    await film.settle();
    await film.hold(1.0);
    film.say('First it shows what will be saved. Nothing is saved yet.');
    await film.hold(3.6);
    film.say('One was saved already, so it is skipped.');
    await film.hold(3.2);

    film.say('Tap Save 3 things.');
    await film.tap(find.text('Save 3 things'), then: 1.4);
    await bisiLoad(t);
    await film.settle();
    film.say('Three things are saved. Send the file again and nothing doubles.');
    await film.hold(3.6);

    film.say('Tap Done. They are on the list.');
    await film.tap(find.text('Done'), then: 1.4);
    await bisiLoad(t);
    await film.settle();
    await scrollTo(film, t, find.text('Sweet Sugar Supplies'));
    await film.hold(3.0);
    await film.finish();
  });
}
