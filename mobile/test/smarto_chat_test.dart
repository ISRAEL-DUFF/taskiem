// Smarto in the Taskiem chat (docs/spec/saved-smart-objects.md §16;
// lib/chat/smarto_card.dart, smarto_sheets.dart): "/smarto" typed and what
// it offers, the list, one with its tiles and buttons, New Smarto made of
// what is known, one added to, and changed, the card read again after.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/smarto_card.dart';
import 'package:taskiem/chat/smarto_sheets.dart';
import 'package:taskiem/chat/tags.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show press, settle, typeIn;
import 'saved_stub.dart' show savedThing;
import 'support.dart' show Fixture, loadFonts;

Map<String, dynamic> _part(String id, String name, String group, String label, String hint, {bool main = true}) => {
  'id': id,
  'name': name,
  'kind': switch (group) { 'account' => 'bank_account', 'address' => 'place', _ => 'person' },
  'group': group,
  'label': label,
  'hint': hint,
  'main': main,
};

final _ade = [
  _part('a1', 'ade-gtb', 'account', 'GTB', 'Guaranty Trust Bank ••5432'),
  _part('a2', 'ade-opay', 'account', 'Opay', 'Opay ••4410', main: false),
  _part('p1', 'ade-mtn', 'phone', 'MTN', '••4567'),
  _part('p2', 'ade-glo', 'phone', 'Glo', '••8890', main: false),
  _part('e1', 'ade-email', 'email', 'Email', 'a•••@oluwaseun.example'),
  _part('h1', 'ade-ikeja', 'address', 'Ikeja', '12 Allen Avenue, Ikeja'),
];

/// The server: its Smartos, and the chat's rows filled in as read.
class _World {
  final f = Fixture('chat-taskiem');
  final sent = <String>[];
  final saves = <(String, Map<String, dynamic>)>[];
  final rows = <Map<String, dynamic>>[];
  final smartos = <String, ({String owner, String title, List<Map<String, dynamic>> parts})>{
    'ade': (owner: 'business', title: 'Ade', parts: [..._ade]),
    'mum': (owner: 'mine', title: 'Mum', parts: [_part('m1', 'mum-access', 'account', 'Access', 'Access Bank ••7781')]),
    'nkechi-rice': (owner: 'business', title: 'Nkechi (rice)', parts: [_part('n1', 'nkechi-uba', 'account', 'UBA', 'UBA ••2210'), _part('n2', 'nkechi-mtn', 'phone', 'MTN', '••9034'), _part('n3', 'nkechi-mile-12', 'address', 'Mile 12', 'Mile 12 market')]),
  };
  final renamed = <Map<String, dynamic>>[];
  int status = 200;

  /// Saving stops working after this many.
  int most = 99;

  /// What a save waits for.
  Completer<void>? gate;

  String _hint(String n) => [for (final p in smartos[n]!.parts) p['label']].join(' · ');

  Map<String, dynamic> _filled(Map<String, dynamic> row) {
    final card = row['card'] as Map<String, dynamic>?;
    if (card == null) return row;
    final name = card['name'] as String?;
    final got = name == null ? null : smartos[name];
    final full = switch (card['view']) {
      'list' => {...card, 'to_change': true, 'count': smartos.length, 'smartos': [for (final e in smartos.entries) {'id': 'id-${e.key}', 'owner': e.value.owner, 'name': e.key, 'title': e.value.title, 'hint': _hint(e.key), 'count': e.value.parts.length}]},
      'one' when got == null => {...card, 'gone': true},
      'one' => {...card, 'id': 'id-$name', 'owner': got!.owner, 'title': got.title, 'to_change': true, 'parts': got.parts, 'can': [if (got.parts.any((p) => p['group'] == 'account')) 'pay', if (got.parts.any((p) => p['group'] == 'phone')) 'airtime', if (got.parts.any((p) => p['group'] == 'address')) 'deliver', 'invoice']},
      _ => card,
    };
    return {...row, 'text': jsonEncode(full)}..remove('card');
  }

  void _row(String text, {bool inbound = false, Map<String, dynamic>? card}) => rows.add({
    'id': 'row-${rows.length}',
    'channel': 'web',
    'inbound': inbound,
    'kind': card == null ? 'text' : 'smarto',
    'text': text,
    'created_at': DateTime.parse('2026-11-11T13:22:00Z').add(Duration(seconds: 20 * rows.length)).toIso8601String(),
    'card': ?card,
  });

  Map<String, dynamic> _card(String words) => switch (words.split(' ')) {
    ['/smarto'] => {'view': 'list'},
    ['/smarto', 'new', ...final rest] => {'view': 'new', 'open': 'new', 'title': rest.join(' ')},
    ['/smarto', final verb && ('add' || 'edit'), final name] => {'view': 'one', 'open': verb, 'name': name, 'title': smartos[name]!.title},
    ['/smarto', final name] => {'view': 'one', 'name': name, 'title': smartos[name]!.title},
    _ => {'view': 'list'},
  };

  Map<String, dynamic> _thing(String owner, Map<String, dynamic> p, String title) => savedThing(p['id'] as String, owner, p['kind'] as String, p['name'] as String, title, p['hint'] as String, {});

  Future<http.Response?> answer(http.Request req) async {
    http.Response json(Object? b, [int code = 200]) => http.Response.bytes(utf8.encode(jsonEncode(b)), code, headers: {'content-type': 'application/json'});
    final path = req.url.path;
    if (path == '/v1/taskiem-chat' && req.method == 'POST') {
      final words = (jsonDecode(req.body) as Map)['text'] as String;
      sent.add(words);
      final from = rows.length;
      _row(words, inbound: true);
      _row('', card: _card(words));
      return json({'messages': [for (final r in rows.skip(from)) _filled(r)]});
    }
    if (path == '/v1/taskiem-chat') return json({'messages': [for (final r in rows) _filled(r)], 'older': false});
    // No alerts nor briefing after the messages: the cards are in sight.
    if (path == '/v1/chat-alerts') return json({'alerts': <Object>[]});
    if (path == '/v1/chat-briefing') return json({}, 404);
    final mine = path.startsWith('/v1/me/');
    if (path.endsWith('/saved/group')) {
      final b = jsonDecode(req.body) as Map<String, dynamic>;
      saves.add((path, b));
      if (gate != null) await gate!.future;
      if (saves.length > most) return json({'error': 'That did not work.'}, 500);
      if (status != 200) return json({'error': 'You already have something called ${b['name']}.', 'name_taken': true}, status);
      final n = b['name'] as String, s = b['saved'] as Map<String, dynamic>, d = (s['details'] as Map?) ?? const {};
      final p = switch (s['kind']) {
        'bank_account' => _part('x${saves.length}', '$n-bank', 'account', '${s['bank_name']}'.split(' ').first, '${s['bank_name']} ••${'${s['account_number']}'.substring(6)}'),
        'place' => _part('x${saves.length}', '$n-home', 'address', '${d['area']}', '${d['line']}, ${d['area']}'),
        _ when d['email'] != null => _part('x${saves.length}', '$n-email', 'email', 'Email', 't•••@bello.example'),
        _ => _part('x${saves.length}', '$n-airtel', 'phone', 'Airtel', '••${'${d['phone']}'.substring('${d['phone']}'.length - 4)}'),
      };
      final had = smartos[n];
      smartos[n] = (owner: mine ? 'mine' : 'business', title: '${s['title']}', parts: [...?had?.parts, p]);
      final o = mine ? 'mine' : 'business';
      return json({'saved': {...savedThing('id-$n', o, 'smart', n, '${s['title']}', _hint(n), {}), 'parts': [for (final q in smartos[n]!.parts) {...q, 'title': s['title']}]}, 'added': _thing(o, p, '${s['title']}')}, 201);
    }
    if (path == '/v1/saved' || path == '/v1/me/saved') {
      final o = mine ? 'mine' : 'business';
      return json({
        'saved': [
          for (final e in smartos.entries)
            if (e.value.owner == o) ...[
              {...savedThing('id-${e.key}', o, 'smart', e.key, e.value.title, _hint(e.key), {}), 'parts': [for (final p in e.value.parts) {...p, 'title': e.value.title}]},
              for (final p in e.value.parts) _thing(o, p, e.value.title),
            ],
        ],
        'limit': 2000,
        'can_check': false,
      });
    }
    if (path.startsWith('/v1/saved/id-') && req.method == 'PUT' || path.startsWith('/v1/saved/id-') && req.method == 'PATCH') {
      final was = path.split('/id-').last, b = jsonDecode(req.body) as Map<String, dynamic>;
      renamed.add(b);
      final x = smartos[was]!, n = b['name'] as String;
      smartos[was] = (owner: x.owner, title: '${b['title']}', parts: x.parts);
      return json({'saved': {...savedThing('id-$was', x.owner, 'smart', n, '${b['title']}', _hint(was), {}), 'parts': [for (final p in x.parts) {...p, 'title': b['title']}]}});
    }
    if (path.endsWith('/banks')) return json({'banks': [{'code': '044', 'name': 'Access Bank'}, {'code': '058', 'name': 'Guaranty Trust Bank'}], 'from': 'test'});
    return null;
  }

  Future<ChatsData> open(WidgetTester t, {double height = 844, Set<String> also = const {'saved.manage'}}) async {
    t.view.physicalSize = Size(390, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final auth = f.auth(also: answer);
    auth.me = Me.fromJson({...auth.me!.toJson(), 'permissions': [...auth.me!.permissions, ...also]});
    final chats = ChatsData(auth, now: () => f.at)..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    return chats;
  }
}

final _box = find.byWidgetPredicate((w) => w is Semantics && w.properties.label == 'Message to Taskiem');

Future<void> _type(WidgetTester t, String words) async {
  await typeIn(t, _box.first, words);
  await settle(t);
}

Future<void> _say(WidgetTester t, String words) async {
  await _type(t, words);
  await t.tap(find.bySemanticsLabel(RegExp('^Send')).last);
  await settle(t);
}

String _words(WidgetTester t) => t.widget<EditableText>(find.descendant(of: _box.first, matching: find.byType(EditableText)).first).controller.text;

void main() {
  setUpAll(loadFonts);

  testWidgets('"/smarto" typed: what it does comes up, and the Smartos by name', (t) async {
    final w = _World();
    await w.open(t);
    await _type(t, '/smarto');
    for (final x in ['Your Smartos', 'New Smarto', 'Ade', 'Mum', 'Nkechi (rice)']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    await looks(t, 'smarto-typed');
    await _type(t, '/smarto nk');
    expect(find.text('Nkechi (rice)'), findsOneWidget);
    expect(find.text('Mum'), findsNothing);
    await _type(t, '/smarto edit ');
    expect(find.text('Change'), findsOneWidget);
    expect(find.text('Your Smartos'), findsNothing);
    // A new one's details typed on: nothing over the thread.
    await _type(t, '/smarto new tunde: 08031234567');
    expect(find.text('New Smarto'), findsNothing);
    // One picked is said, and its card comes.
    await _type(t, '/smarto a');
    await press(t, find.text('Ade'));
    expect(w.sent, ['/smarto ade']);
    expect(_words(t), '');
    expect(find.text('GTB ••5432'), findsOneWidget);
  });

  testWidgets('all of them, then one: its tiles, and Pay starts the sentence', (t) async {
    final w = _World();
    await w.open(t);
    await _say(t, '/smarto');
    expect(find.text('Your Smartos · 3'), findsOneWidget);
    expect(find.text('6 things'), findsOneWidget);
    expect(find.text('1 thing'), findsOneWidget);
    await looks(t, 'smarto-list');
    await press(t, find.text('Ade').last);
    expect(w.sent, ['/smarto', '/smarto ade']);
    for (final x in ['GTB ••5432', 'MTN ••4567', 'a•••@oluwaseun.example', '12 Allen Avenue, Ikeja', 'Pay', 'Airtime', 'Deliver', 'Invoice', 'Edit']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    expect(find.bySemanticsLabel('Account: GTB ••5432, 2 of them'), findsOneWidget);
    await looks(t, 'smarto-one');
    await expectPressable(t);
    await press(t, find.text('Pay'));
    expect(_words(t), 'Send ₦ to @ade');
    // The name in the sentence is not a search.
    expect(find.text('Search things and businesses'), findsNothing);
    await press(t, find.text('Airtime'));
    expect(_words(t), 'Send ₦ airtime to @ade');
    await press(t, find.text('Deliver'));
    expect(_words(t), 'Deliver  to @ade');
    await press(t, find.text('Invoice'));
    expect(_words(t), 'Invoice @ade ');
    expect(find.text('Search things and businesses'), findsNothing);
    expect(w.sent.length, 2, reason: 'nothing is sent by a button');
  });

  testWidgets('a message half written waits while a card’s sentence has the box, and comes back once that is sent, cleared, or the chat left', (t) async {
    final w = _World();
    final chats = await w.open(t);
    await _say(t, '/smarto ade');
    await _type(t, 'Good morning, the rice');
    await press(t, find.text('Pay'));
    expect(_words(t), 'Send ₦ to @ade');
    expect(chats.draft('taskiem'), 'Good morning, the rice');
    // Another sentence over the first: that one is not kept.
    await press(t, find.text('Airtime'));
    expect(_words(t), 'Send ₦ airtime to @ade');
    await t.tap(find.bySemanticsLabel(RegExp('^Send')).last);
    await settle(t);
    await t.pump(const Duration(milliseconds: 500));
    expect(w.sent.last, 'Send ₦ airtime to @ade');
    expect(_words(t), 'Good morning, the rice');
    await press(t, find.text('Pay').first);
    expect(_words(t), 'Send ₦ to @ade');
    await _type(t, '');
    await t.pump(const Duration(milliseconds: 500));
    expect(_words(t), 'Good morning, the rice');
    // Nothing waiting: emptied, it stays so.
    await _type(t, '');
    await t.pump(const Duration(milliseconds: 500));
    expect(_words(t), '');
    await press(t, find.text('Pay').first);
    await _type(t, '');
    await t.pump(const Duration(milliseconds: 500));
    expect(_words(t), '');
  });

  testWidgets('New Smarto: a name and what is known, each saved, then its card', (t) async {
    final w = _World();
    await w.open(t);
    await _type(t, '/smarto');
    await press(t, find.text('New Smarto'));
    expect(w.sent, isEmpty);
    await press(t, find.text('Save Smarto'));
    expect(find.textContaining('Give them a name'), findsOneWidget);
    await typeIn(t, find.byType(NewSmartoSheet), 'Tunde Bello');
    await settle(t);
    expect(find.textContaining('@tunde-bello'), findsOneWidget);
    await press(t, find.text('Save Smarto'));
    expect(find.textContaining('Fill in one thing'), findsOneWidget);
    // Put right as they type, what was wrong is no longer said.
    await typeIn(t, find.byType(NewSmartoSheet), 'Tunde Bell');
    await settle(t);
    expect(find.textContaining('Fill in one thing'), findsNothing);
    await typeIn(t, find.byType(NewSmartoSheet), 'Tunde Bello');
    await settle(t);

    await press(t, find.byKey(const ValueKey('smarto-account')));
    await press(t, find.text('Choose the bank'));
    await press(t, find.text('Access Bank'));
    await typeIn(t, find.byType(SmartoDetailSheet), '012');
    await press(t, find.text('Done'));
    expect(find.text('An account number is 10 digits.'), findsOneWidget);
    await typeIn(t, find.byType(SmartoDetailSheet), '0123457781');
    await press(t, find.text('Done'));
    expect(find.text('Access Bank ••7781'), findsOneWidget);
    await press(t, find.byKey(const ValueKey('smarto-phone')));
    await typeIn(t, find.byType(SmartoDetailSheet), '0802 111 2290');
    await press(t, find.text('Done'));
    await looks(t, 'smarto-new');

    await press(t, find.text('Save Smarto'));
    expect([for (final (p, b) in w.saves) (p, b['name'], b['new'], (b['saved'] as Map)['title'], (b['saved'] as Map)['name'])], [
      ('/v1/saved/group', 'tunde-bello', true, 'Tunde Bello', null),
      ('/v1/saved/group', 'tunde-bello', null, 'Tunde Bello', null),
    ]);
    expect(w.sent, ['/smarto tunde-bello']);
    expect(find.text('Access ••7781'), findsOneWidget);
    // What is not known yet can be added from its card.
    expect(find.text('Add'), findsNWidgets(2));
    await press(t, find.bySemanticsLabel('Add email'));
    await typeIn(t, find.byType(SmartoDetailSheet), 'tunde@bello.example');
    await press(t, find.text('Add to @tunde-bello'));
    expect(w.saves.last.$2['name'], 'tunde-bello');
    expect(find.text('t•••@bello.example'), findsOneWidget, reason: 'the card is read again');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a name taken is said; "Only me" keeps it to oneself', (t) async {
    final w = _World()..status = 409;
    await w.open(t);
    await _say(t, '/smarto new Ade');
    expect(find.text('Save Smarto'), findsOneWidget, reason: 'the answer opens the sheet');
    await press(t, find.byKey(const ValueKey('smarto-phone')));
    await typeIn(t, find.byType(SmartoDetailSheet), '08031234567');
    await press(t, find.text('Done'));
    await press(t, find.text('Only me'));
    await press(t, find.text('Save Smarto'));
    expect(find.textContaining('already have something called @ade'), findsOneWidget);
    w.status = 200;
    w.smartos.remove('ade');
    await press(t, find.text('Save Smarto'));
    expect([for (final (p, _) in w.saves) p], ['/v1/me/saved/group', '/v1/me/saved/group']);
  });

  testWidgets('"/smarto edit ade" opens its sheet; "/smarto add ade" asks what', (t) async {
    final w = _World();
    await w.open(t, height: 1200);
    await _say(t, '/smarto edit ade');
    expect(find.text('Add something new'), findsOneWidget);
    await press(t, find.text('Glo'));
    for (final x in ['Make main', 'Change the details', 'Rename label', 'Remove from @ade']) {
      expect(find.text(x), findsOneWidget, reason: x);
    }
    await looks(t, 'smarto-edit');
    await t.tapAt(const Offset(195, 20));
    await settle(t);
    await press(t, find.text('Change the name'));
    final boxes = find.descendant(of: find.byType(TkKitField), matching: find.byType(EditableText));
    await t.enterText(boxes.at(0), 'Ade Bello');
    await t.enterText(boxes.at(1), 'ade bello');
    await press(t, find.text('Save'));
    expect(w.renamed, [{'title': 'Ade Bello', 'name': 'ade-bello'}]);
    expect(find.textContaining('@ade-bello', findRichText: true), findsWidgets);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('"/smarto add ade": which thing, a tile each, then its form', (t) async {
    final w = _World();
    await w.open(t);
    await _say(t, '/smarto add ade');
    expect(find.text('Add to Ade'), findsOneWidget);
    expect(find.text('Something saved already'), findsOneWidget);
    await looks(t, 'smarto-which');
    await expectPressable(t);
    await press(t, find.bySemanticsLabel('Add account').last);
    await looks(t, 'smarto-account');
    await press(t, find.text('Add to @ade'));
    expect(find.text('Choose the bank.'), findsOneWidget);
  });

  testWidgets('"Add to @ade" put away while it saves: said, and its card read again', (t) async {
    final w = _World();
    w.smartos['tunde'] = (owner: 'business', title: 'Tunde', parts: [_part('t1', 'tunde-mtn', 'phone', 'MTN', '••1111')]);
    await w.open(t);
    await _say(t, '/smarto tunde');
    await press(t, find.bySemanticsLabel('Add email'));
    await typeIn(t, find.byType(SmartoDetailSheet), 'tunde@bello.example');
    w.gate = Completer<void>();
    await press(t, find.text('Add to @tunde'));
    expect(find.text('Saving…'), findsOneWidget);
    await t.binding.handlePopRoute();
    await settle(t);
    await t.pump(const Duration(milliseconds: 600));
    expect(find.byType(SmartoDetailSheet), findsNothing);
    w.gate!.complete();
    await settle(t);
    expect(find.text('Added to @tunde'), findsOneWidget);
    expect(find.text('t•••@bello.example'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('one removed in words: the cards already in the chat say so', (t) async {
    final w = _World();
    await w.open(t);
    await _say(t, '/smarto mum');
    expect(find.text('Access ••7781'), findsOneWidget);
    w.smartos.remove('mum');
    await _say(t, '/smarto');
    expect(find.text('Access ••7781'), findsNothing);
    expect(find.text('The Smarto @mum has been removed.'), findsOneWidget);
    // Nor is it offered any more.
    await _type(t, '/smarto m');
    expect(find.text('Mum'), findsNothing);
  });

  testWidgets('New Smarto closed after only some was saved: the one made is shown', (t) async {
    final w = _World()..most = 1;
    await w.open(t);
    await _type(t, '/smarto new');
    await _say(t, '/smarto new');
    await typeIn(t, find.byType(NewSmartoSheet), 'Tunde');
    await press(t, find.byKey(const ValueKey('smarto-phone')));
    await typeIn(t, find.byType(SmartoDetailSheet), '08021112290');
    await press(t, find.text('Done'));
    await press(t, find.byKey(const ValueKey('smarto-email')));
    await typeIn(t, find.byType(SmartoDetailSheet), 'tunde@bello.example');
    await press(t, find.text('Done'));
    await press(t, find.text('Save Smarto'));
    expect(find.textContaining('@tunde is made, but the email was not saved'), findsOneWidget);
    Navigator.of(t.element(find.byType(NewSmartoSheet))).pop();
    await settle(t);
    expect(w.sent.last, '/smarto tunde');
    expect(find.text('Airtel ••2290'), findsOneWidget);
  });

  testWidgets('adding asks which thing, and a card of one removed says so', (t) async {
    final w = _World();
    await w.open(t, height: 1200);
    await _say(t, '/smarto add mum');
    expect(find.text('Something saved already'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Add phone').last);
    await typeIn(t, find.byType(SmartoDetailSheet), '08021112290');
    await press(t, find.text('Add to @mum'));
    expect(w.saves.single.$1, '/v1/me/saved/group');
    expect(find.text('Airtel ••2290'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    w.smartos.remove('mum');
    await _say(t, '/smarto ade');
    await press(t, find.text('Edit').last);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  test('cards read, and what is said of a part', () {
    expect(SmartoCardData.parse('{}'), isNull);
    expect(SmartoCardData.parse('not json'), isNull);
    final gone = SmartoCardData.parse('{"view":"one","name":"ade","title":"Ade","gone":true}')!;
    expect((gone.gone, gone.parts.length), (true, 0));
    expect(smartoNameOf(" Tunde O'Bello & Sons "), 'tunde-obello-sons');
    expect(smartoNameOf('Adébáyọ̀ Olú'), 'adebayo-olu');
    expect(smartoNameOf('Ɗan Lami'), 'dan-lami');
    expect(saysSmarto(' /Smarto ade'), isTrue);
    expect(saysSmarto('/smartphone'), isFalse);
    // The one of that very name first.
    TagSuggestion s(String n) => TagSuggestion(kind: 'saved', id: n, name: n, words: n, savedKind: 'smart');
    expect([for (final x in smartoGroups('add ade', [s('adeyemi'), s('ade')]).single.items) x.words], ['/smarto add ade', '/smarto add adeyemi']);
    expect(smartoNameOf('Alhaji Musa Ibrahim Grains and Provisions'), 'alhaji-musa-ibrahim-grains-and-p');
    expect(tagQuery('/smarto ade', 11), isNull, reason: 'only in the Taskiem chat');
    expect(tagQuery('/smarto ade', 11, smarto: true)?.query, 'ade');
    expect(tagQuery('see /smarto', 11, smarto: true)?.kind, isNot('smarto'));
    expect(smartoGroups('new tunde', const []), isEmpty);
  });
}
