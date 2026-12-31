// Smartos on the Saved page (docs/spec/saved-smart-objects.md §5, §7, §12;
// lib/chat/saved_smart.dart): a Smarto's row and its sheet (Make main,
// Remove from, the name offered back when one part is left), the offer to
// group when a name is taken, and a removal giving a name back.

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/saved_accounts.dart';
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, conversation, drain, phone, press, settle, typeIn;
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

Map<String, dynamic> gtb([String name = 'adeyemi-gtb', String owner = 'business']) =>
    savedThing('a1', owner, 'bank_account', name, 'Adeyemi', 'GTBank ••6789', {'bank_name': 'Guaranty Trust Bank', 'account_number': '••6789'}, accountName: 'ADEYEMI BOLA');

Map<String, dynamic> mtn([String owner = 'business']) => savedThing('p1', owner, 'person', 'adeyemi-mtn', 'Adeyemi', '0803 ••4567', {'phone': '0803 ••4567'});

Map<String, dynamic> opay([String owner = 'business']) =>
    savedThing('a2', owner, 'bank_account', 'adeyemi-opay', 'Adeyemi', 'Opay ••5485', {'bank_name': 'Opay', 'account_number': '••5485'}, accountName: 'ADEYEMI BOLA');

Map<String, dynamic> home([String owner = 'business']) => savedThing('h1', owner, 'place', 'bola-home', 'Bola’s home', '12 Allen Avenue', {'line': '12 Allen Avenue', 'area': 'Ikeja'});

Map<String, dynamic> part(Map<String, dynamic> x, String label, {bool main = true}) => {
  'id': x['id'],
  'name': x['name'],
  'title': x['title'],
  'kind': x['kind'],
  'hint': x['hint'],
  'label': label,
  'main': main,
};

Map<String, dynamic> smarto(List<Map<String, dynamic>> parts, {String owner = 'business'}) => {
  ...savedThing('m1', owner, 'smart', 'adeyemi', 'Adeyemi', [for (final p in parts) p['label']].join(' · '), {}),
  'parts': parts,
};

Finder field(String label) => find.ancestor(of: find.text(label), matching: find.byType(TkKitField));

/// A business's Saved page with a Smarto of three parts.
Api business() {
  final api = conversation(c: chat());
  var parts = [part(gtb(), 'GTB'), part(opay(), 'Opay', main: false), part(mtn(), 'MTN')];
  final others = [gtb(), opay(), mtn(), home()];
  api.routes['GET /v1/saved'] = (_) => {'saved': [smarto(parts), ...others], 'limit': 2000, 'can_check': false};
  api.routes['GET /v1/saved/provider'] = (_) => {'owner': true, 'connected': {'channel': 'iswallet/taskiem', 'name': 'Your Taskiem wallet', 'wallet': true}};
  api.routes['GET /v1/saved-kinds'] = (_) => {'kinds': <Object>[], 'limit': 40, 'starters': <Object>[], 'to_change': true};
  api.routes['PUT /v1/saved/m1/parts'] = (r) {
    final sent = (api.body(r)['parts'] as List).cast<Map<String, dynamic>>();
    final all = {for (final x in [...parts, part(home(), 'Ikeja', main: true)]) x['id']: x};
    parts = [for (final s in sent) {...all[s['id']]!, 'label': s['label'] ?? all[s['id']]!['label'], 'main': s['main'] ?? true}];
    if (parts.length == 1) return {'saved': smarto(parts), 'name_back': {'part': parts.single['id'], 'name': 'adeyemi'}};
    return {'saved': smarto(parts)};
  };
  api.routes['POST /v1/saved/m1/ungroup'] = (_) => http.Response('', 204);
  return api;
}

void main() {
  setUpAll(loadFonts);

  testWidgets('a Smarto’s row, its sheet, Make main, and Remove from down to one: its name offered back', (t) async {
    phone(t);
    final api = business();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    // Its row: the title, @name and the labels of its parts; a chip of its own.
    expect(find.text('@adeyemi · GTB, Opay, MTN'), findsOneWidget);
    expect(find.text('Smartos'), findsOneWidget);
    await looks(t, 'saved-smarto');
    await press(t, find.text('Smartos'));
    expect(find.text('Bola’s home'), findsNothing);
    await press(t, find.text('All'));

    // Its sheet: the parts by kind, the main one marked.
    await press(t, find.text('@adeyemi · GTB, Opay, MTN'));
    // (The page behind has a chip of each kind too.)
    expect(find.text('Accounts'), findsNWidgets(2));
    expect(find.text('People'), findsNWidgets(2));
    expect(find.text('Opay'), findsOneWidget);
    expect(find.text('Main'), findsNWidgets(2));
    expect(find.text('Add a part'), findsOneWidget);
    expect(find.text('Ungroup'), findsOneWidget);
    await looks(t, 'saved-smarto-sheet');

    // Opay made the main account: GTB no longer is; MTN stays main.
    await press(t, find.text('Opay'));
    expect(find.text('Rename label'), findsOneWidget);
    await looks(t, 'saved-smarto-part');
    await press(t, find.text('Make main'));
    expect(api.body(api.sent('PUT', '/v1/saved/m1/parts').last), {
      'parts': [
        {'id': 'a1', 'label': 'GTB', 'main': false},
        {'id': 'a2', 'label': 'Opay', 'main': true},
        {'id': 'p1', 'label': 'MTN', 'main': true},
      ],
    });
    expect(find.text('Opay is the main one now'), findsOneWidget);

    // Removed from it, down to one part: the name offered back.
    await press(t, find.text('GTB'));
    expect(find.text('Make main'), findsOneWidget);
    await press(t, find.text('Remove from @adeyemi'));
    expect((api.body(api.sent('PUT', '/v1/saved/m1/parts').last)['parts'] as List).length, 2);
    await press(t, find.text('MTN'));
    await press(t, find.text('Remove from @adeyemi'));
    expect(find.text('Only @adeyemi-opay is left in @adeyemi'), findsOneWidget);
    await looks(t, 'saved-smarto-name-back');
    await press(t, find.text('Yes, give it back'));
    expect(api.body(api.sent('POST', '/v1/saved/m1/ungroup').single), {'name_to': 'a2'});
    expect(find.text('@adeyemi-opay is @adeyemi again'), findsOneWidget);
    await drain(t);
  });

  testWidgets('Add a part picks from the owner’s other saved things; Ungroup asks first', (t) async {
    phone(t);
    final api = business();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    await press(t, find.text('@adeyemi · GTB, Opay, MTN'));
    await press(t, find.text('Add a part'));
    // Only what is not in it already.
    await looks(t, 'saved-smarto-add');
    expect(find.text('Bola’s home'), findsNWidgets(2));
    expect(find.textContaining(RegExp(r'^@adeyemi-gtb · GTBank\s••6789$')), findsNWidgets(2)); // the page's row and the Smarto's, not a choice
    await press(t, find.text('Bola’s home').last);
    expect(api.body(api.sent('PUT', '/v1/saved/m1/parts').last)['parts'], [
      {'id': 'a1', 'label': 'GTB', 'main': true},
      {'id': 'a2', 'label': 'Opay', 'main': false},
      {'id': 'p1', 'label': 'MTN', 'main': true},
      {'id': 'h1'},
    ]);
    expect(find.text('Ikeja'), findsOneWidget);
    await t.pump(const Duration(seconds: 7)); // the notice over the sheet's end gone
    await settle(t);
    await press(t, find.text('Ungroup'));
    expect(find.text('Ungroup @adeyemi?'), findsOneWidget);
    await press(t, find.text('Ungroup').last);
    expect(api.body(api.sent('POST', '/v1/saved/m1/ungroup').single), <String, dynamic>{});
    await drain(t);
  });

  testWidgets('a name taken offers to group them; Group them saves it grouped, Choose another name goes back', (t) async {
    phone(t);
    final api = conversation(c: chat());
    final list = <Map<String, dynamic>>[gtb('adeyemi', 'person')];
    api.routes['GET /v1/me/saved'] = (_) => {'saved': list, 'limit': 200};
    api.routes['GET /v1/me/saved-kinds'] = (_) => {'kinds': <Object>[], 'limit': 40, 'starters': <Object>[], 'to_change': true};
    api.routes['POST /v1/me/saved'] = (r) => answer({
      'error': '@adeyemi is taken. Group them under @adeyemi?',
      'name_taken': true,
      'group_offer': {'name': 'adeyemi', 'holder': gtb('adeyemi', 'person'), 'holder_label': 'GTB', 'holder_name': 'adeyemi-gtb', 'new_label': 'MTN', 'new_name': 'adeyemi-mtn'},
    }, 409);
    api.routes['POST /v1/me/saved/group'] = (r) {
      final grouped = smarto([part(gtb('adeyemi-gtb', 'person'), 'GTB'), part(mtn('person'), 'MTN')], owner: 'person');
      list
        ..clear()
        ..addAll([grouped, gtb('adeyemi-gtb', 'person'), mtn('person')]);
      return answer({'saved': grouped, 'added': mtn('person')}, 201);
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    await press(t, find.text('Save something'));
    await press(t, find.text('A person'));
    await typeIn(t, field('Name to call it up by'), 'adeyemi');
    await typeIn(t, field('Title'), 'Adeyemi');
    await typeIn(t, field('Phone (optional)'), '08031234567');
    await press(t, find.text('Save'));
    // The offer: what has the name, and the names each keeps.
    expect(find.text('Group under @adeyemi?'), findsOneWidget);
    expect(find.text('@adeyemi is taken by Adeyemi (GTBank ••6789). Group them under @adeyemi?'), findsOneWidget);
    expect(find.textContaining(RegExp(r'^@adeyemi-gtb · GTBank\s••6789$')), findsOneWidget);
    expect(find.text('@adeyemi-mtn · MTN'), findsOneWidget);
    await looks(t, 'saved-group-offer');

    // Choose another name: back on the form, the name said taken.
    await press(t, find.text('Choose another name'));
    expect(find.text('That name is taken: choose another.'), findsOneWidget);
    expect(api.sent('POST', '/v1/me/saved/group'), isEmpty);

    // Group them: the same body sent with the name.
    await press(t, find.text('Save'));
    await press(t, find.text('Group them'));
    final sent = api.body(api.sent('POST', '/v1/me/saved/group').single);
    expect(sent['name'], 'adeyemi');
    expect(sent['saved'], api.body(api.sent('POST', '/v1/me/saved').last));
    expect(find.text('@adeyemi now holds @adeyemi-gtb and @adeyemi-mtn'), findsOneWidget);
    expect(find.text('@adeyemi · GTB, MTN'), findsOneWidget);
    await drain(t);
  });

  testWidgets('removing a part of a Smarto left with one: its name offered back', (t) async {
    phone(t);
    final api = business();
    api.routes['DELETE /v1/saved/a2'] = (_) => {
      'name_back': [
        {'smart': 'm1', 'part': 'a1', 'name': 'adeyemi'},
      ],
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    await press(t, find.textContaining(RegExp(r'^@adeyemi-opay · Opay\s••5485$')));
    await press(t, find.text('Remove'));
    await press(t, find.text('Remove').last);
    expect(find.text('Only @adeyemi-gtb is left in @adeyemi'), findsOneWidget);
    await press(t, find.text('Not now'));
    expect(api.sent('POST', '/v1/saved/m1/ungroup'), isEmpty);
    await drain(t);
  });
}
