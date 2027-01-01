// The footage of "Smarto" in the app's open look, with "/smarto" in it
// (video/ads/smarto-card), of about four and a half minutes and its two
// halves. Bisi's Taskiem chat in Bisi Cleaning Services, at the app's own
// speed:
//
//   card-make      "/smarto", New Smarto, and what she knows of Ade, a tile
//                  each; Save Smarto, and his card
//   card-money, -airtime     Pay and Airtime under the card: the sentence is
//                  started, she types the amount
//   card-rice, -invoice      said, without the card
//   card-add       "/smarto add ade", an account; then a phone, an email and
//                  an address in one line each; and his card, two of each
//   card-ask-*     the same requests: "Which account for @ade?" …
//   card-say-*     which one said in the request: no question
//
// What Taskiem answers is what the server answered to these very messages in
// this order on 29 December 2026 (film_assets/smarto-answers.json), ids,
// times and the checked name apart. Skipped unless VIDEO_DIR is set:
//
//   VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_ad_smarto_card_test.dart

import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/smarto_sheets.dart';

import 'bills_test.dart' show billPayment;
import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_c.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

const _long = Timeout(Duration(minutes: 40));
const _us = 'Bisi Cleaning Services';
final _answers = (jsonDecode(File('test/film_assets/smarto-answers.json').readAsStringSync()) as Map).cast<String, dynamic>();

typedef _Part = ({String id, String name, String kind, String group, String label, String hint, bool main});
_Part _part(String id, String group, String label, String hint, {bool main = true}) =>
    (id: id, name: 'ade-${label.toLowerCase().replaceAll(' ', '-')}', kind: switch (group) { 'account' => 'bank_account', 'address' => 'place', _ => 'person' }, group: group, label: label, hint: hint, main: main);

final _first = [
  _part('b-gtb', 'account', 'GTB', 'GTBank ••5432'),
  _part('b-mtn', 'phone', 'MTN', '••4567'),
  _part('b-email', 'email', 'Email', 'a•••@oluwaseun.example', main: false),
  _part('b-ikeja', 'address', 'Ikeja', '12 Allen Avenue, Ikeja'),
];
final _second = [
  _part('b-opay', 'account', 'Opay', 'OPay ••4410', main: false),
  _part('b-glo', 'phone', 'Glo', '••8890', main: false),
  _part('b-email2', 'email', 'Email 2', 'b•••@adelodge.example', main: false),
  _part('b-oshodi', 'address', 'Oshodi', '3 Market Road, Oshodi', main: false),
];

/// Her saved things, and what Ade's Smarto holds now: the chat's cards are
/// filled in as they are read, as the server does.
class _World extends SavedWorld {
  _World(this.parts);
  List<_Part> parts;
  late BisiChat chat;

  Map<String, dynamic> _json(_Part p) => {'id': p.id, 'name': p.name, 'kind': p.kind, 'group': p.group, 'label': p.label, 'hint': p.hint, 'main': p.main};
  Map<String, dynamic> _thing(_Part p) => savedThing(p.id, 'business', p.kind, p.name, 'Ade', p.hint, {});
  Map<String, dynamic> _smart() => {
    ...savedThing('b-ade', 'business', 'smart', 'ade', 'Ade', [for (final p in parts) p.label].join(' · '), {}),
    'parts': [for (final p in parts) {..._json(p), 'title': 'Ade'}],
  };

  /// The cards' words, as they are now.
  void fill(List<Map<String, dynamic>> rows) {
    for (final m in rows) {
      if (m['kind'] != 'smarto') continue;
      final c = jsonDecode(m['text'] as String) as Map<String, dynamic>;
      m['text'] = jsonEncode({
        ...c,
        if (c['view'] == 'one') ...{'id': 'b-ade', 'parts': [for (final p in parts) _json(p)]},
      });
    }
  }

  void only() {
    mine.clear();
    business
      ..clear()
      ..addAll(parts.isEmpty ? [] : [_smart(), for (final p in parts) _thing(p)]);
  }

  @override
  Future<http.Response?> also(http.Request req) async {
    if (req.url.path == '/v1/saved/group' && req.method == 'POST') {
      final s = (jsonDecode(req.body) as Map)['saved'] as Map;
      final d = (s['details'] as Map?) ?? const {};
      final n = '${s['account_number'] ?? d['phone'] ?? d['email'] ?? d['line']}';
      final p = [..._first, ..._second][['0123455432', '08031234567', 'ade@oluwaseun.example', '12 Allen Avenue', '8129904410'].indexOf(n)];
      parts = [...parts, p];
      only();
      fill(chat.thread);
      return SavedWorld.json({'saved': _smart(), 'added': _thing(p)}, 201);
    }
    return super.also(req);
  }
}

void main() {
  setUpAll(loadFonts);

  List<Map<String, dynamic>> rows(Object? l) => [for (final m in l! as List) {...(m as Map).cast<String, dynamic>(), 'channel': 'web', 'inbound': false}];

  const symbols = "0123456789@#₦_&-+()/*\"':;!?,.";

  /// Typed where the caret is, [after] standing behind it; the keyboard
  /// turns to its numbers and signs and back, as on a phone.
  Future<void> keys(WidgetTester t, Film film, Finder box, String words, {String before = '', String after = '', double perKey = 0.09}) async {
    for (final (i, c) in words.split('').indexed) {
      final at = '$before${words.substring(0, i + 1)}';
      await film.keyboard(true, kind: symbols.contains(c) && c != '.' && c != ',' ? 'symbols' : (c == '.' || c == ',') ? film.keyboardKind : 'text');
      await film.key(c, TextEditingValue(text: '$at$after', selection: TextSelection.collapsed(offset: at.length)), box);
      await film.play(perKey);
    }
  }

  EditableText chatText(WidgetTester t) => t.widget(chatBox(t)) as EditableText;

  /// The words typed, "@ade|" picked from the picker where the bar stands.
  Future<void> say(WidgetTester t, Film film, String words, {double perKey = 0.075, double wait = 1.4}) async {
    final box = chatBox(t);
    film.say('open');
    await film.tap(box, then: 0.2);
    film.say('type');
    final parts = words.split('|');
    for (final (i, p) in parts.indexed) {
      final had = chatText(t).controller.text;
      final add = i > 0 && had.endsWith(' ') ? p.replaceFirst(RegExp('^ '), '') : p;
      if (add.isNotEmpty) await keys(t, film, box, add, before: had, perKey: perKey);
      if (i == parts.length - 1) break;
      await film.hold(0.5);
      film.say('pick');
      await film.tap(find.bySemanticsLabel(RegExp('^ade, Ade')).first, then: 0.3);
    }
    await film.hold(0.7);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    film.say('answer');
    await film.hold(wait);
  }

  Future<void> press(Film film, String cue, String button, {double wait = 1.4}) async {
    film.say(cue);
    await film.tap(find.text(button).last, then: 0.8);
    await film.settle();
    film.say('$cue-done');
    await film.hold(wait);
  }

  Future<void> payUp(WidgetTester t, Film film, String amount) async {
    film.say('check');
    await film.tap(find.bySemanticsLabel(RegExp('^Check and pay')).last, then: 1.0);
    await film.settle();
    film.say('page');
    await film.hold(1.6);
    film.say('pay');
    await film.tap(find.text('Pay $amount'), then: 0.8);
    await film.settle();
    await film.hold(0.4);
    film.say('pin');
    for (final d in '4829'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.18);
    }
    film.say('sending');
    await film.play(0.4);
    await film.settle();
    film.say('receipt');
    await film.hold(2.4);
  }

  /// [at] is the time of day the phone shows (screens.py draws its clock).
  /// [card]: "/smarto ade" was just said, and his card stands.
  void one(String name, List<_Part> parts, String at, Future<void> Function(WidgetTester t, BisiChat w, Film film) body, {bool card = false}) {
    testWidgets('film: $name', (t) async {
      final was = chatNow, sold = chatProducts;
      addTearDown(() {
        chatNow = was;
        chatProducts = sold;
      });
      chatProducts = [('Home cleaning', 'visit', 2500000), ('Deep cleaning', 'visit', 5000000), ('Sofa cleaning', 'sofa', 1500000), ('Laundry', 'bag', 600000)];
      final [h, m] = at.split(':').map(int.parse).toList();
      chatNow = DateTime.utc(2027, 1, 9, h - 1, m); // a Saturday, Lagos time
      final world = _World(parts);
      final w = await openBisiChat(t, world: world, business: _us);
      world
        ..chat = w
        ..only();
      final of = parts.length > 4 ? 'two' : 'one';
      if (card) {
        final said = chatNow.subtract(const Duration(minutes: 1)).toIso8601String();
        w.thread.addAll([
          {'id': 'c0', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': '/smarto ade', 'created_at': said},
          for (final m in rows(_answers[of]['/smarto ade']['answers'])) {...m, 'id': 'c1', 'created_at': said},
        ]);
        world.fill(w.thread);
      }
      final film = Film.start(t, 'card-$name');
      await film.hold(0.6);
      await film.tap(find.text('Taskiem').first, then: 1.0);
      await film.settle();
      film.say('chat');
      await film.hold(0.8);
      await body(t, w, film);
      await film.finish();
      expect(w.unexpected, isEmpty);
      expect(w.script, isEmpty);
    }, skip: !filming, timeout: _long);
  }

  /// What is said, and the server's answer to it; [then] once it is taken.
  Turn turn(BisiChat w, String of, String words, {String? payment, void Function()? then}) {
    final a = rows(_answers[of][words]['answers']);
    final world = w.s as _World;
    for (final m in a) {
      if (payment != null && m['kind'] == 'pay_ready') m['payment'] = payment;
    }
    return Turn(words, a, then: () {
      world.fill(a);
      then?.call();
    });
  }

  /// The button pressed under the answer to [of] [words].
  Turn pressed(BisiChat w, String of, String words, String title, {void Function()? then}) {
    final x = _answers[of][words] as Map;
    final sent = x['sent']; // an order's slip is answered on itself: nothing is said
    return Turn(sent == null ? title : '', rows(x['press']), then: () {
      if (sent != null) {
        final i = w.thread.lastIndexWhere((m) => m['purchase'] != null);
        w.thread[i] = {...w.thread[i], ...(sent as Map).cast<String, dynamic>()};
      }
      then?.call();
    });
  }

  // ---- made
  one('make', const [], '12:12', (t, w, film) async {
    final box = chatBox(t);
    film.say('open');
    await film.tap(box, then: 0.3);
    film.say('type');
    await keys(t, film, box, '/smarto', perKey: 0.16);
    await film.hold(1.2);
    film.words('new', 'New Smarto');
    await film.hold(0.4);
    film.say('new');
    await film.tap(find.text('New Smarto').last, then: 0.8);
    await film.settle();
    film.say('sheet');
    await film.hold(0.8);
    Finder field(Type sheet, [int n = 0]) => find.descendant(of: find.byType(sheet), matching: find.byType(EditableText)).at(n);
    Future<void> fill(Finder f, String words, {double perKey = 0.12}) async {
      await film.tap(f, then: 0.2);
      await keys(t, film, f, words, perKey: perKey);
      await film.hold(0.9); // the keyboard drops
    }

    film.say('name');
    await fill(field(NewSmartoSheet), 'Ade');
    Future<void> tile(String group) async {
      film.say(group);
      await film.tap(find.byKey(ValueKey('smarto-$group')), then: 0.8);
      await film.settle();
      await film.hold(0.4);
    }

    Future<void> done(String group) async {
      film.say('$group-done');
      await film.tap(find.text('Done'), then: 0.8);
      await film.settle();
      film.say('$group-in');
      await film.hold(1.2);
    }

    await tile('account');
    await film.tap(find.text('Choose the bank'), then: 0.8);
    await film.settle();
    await film.hold(0.6);
    film.say('bank');
    await film.tap(find.text('Guaranty Trust Bank').last, then: 0.8);
    await film.settle();
    await film.hold(0.3);
    await fill(field(SmartoDetailSheet), '0123455432', perKey: 0.09);
    await done('account');
    await tile('phone');
    await fill(field(SmartoDetailSheet), '08031234567', perKey: 0.09);
    await done('phone');
    await tile('email');
    await fill(field(SmartoDetailSheet), 'ade@oluwaseun.example', perKey: 0.07);
    await done('email');
    await tile('address');
    await fill(field(SmartoDetailSheet), '12 Allen Avenue', perKey: 0.08);
    await fill(field(SmartoDetailSheet, 1), 'Ikeja', perKey: 0.1);
    await done('address');
    w.script.add(turn(w, 'one', '/smarto ade'));
    film.say('save');
    await film.tap(find.text('Save Smarto'), then: 0.6);
    await film.settle(16);
    film.say('card');
    expect(find.text('GTB ••5432'), findsOneWidget);
    expect(find.text('Add'), findsNothing);
    await film.hold(2.0);
    film.words('buttons', 'Pay');
    film.words('buttons2', 'Invoice');
    await film.hold(1.0);
  });

  // ---- used
  void money(BisiChat w, {required bool opay}) {
    final p = {
      ...bisiPayment('p1', payee: 'Ade', name: 'ADE OLUWASEUN', bank: opay ? 'OPay Digital Services Limited' : 'Guaranty Trust Bank', account: opay ? '••4410' : '••5432', kobo: 2000000, purpose: 'other', savedId: opay ? 'b-opay' : 'b-gtb'),
      if (opay) 'purpose_note': 'groceries',
      'smart': {'id': 'b-ade', 'name': 'ade', 'label': opay ? 'Opay' : 'GTB'},
    };
    w.pay('p1', p);
    w.paidAs['p1'] = {...p, 'status': 'paid', 'fee_kobo': 2500};
  }

  void airtime(BisiChat w, String net, String last) {
    Map<String, dynamic> a(String status) => billPayment('a1', category: 'airtime', biller: net, billerId: net.toLowerCase(), kobo: 50000, customer: '••$last', status: status);
    w.pay('a1', a('prepared'));
    w.paidAs['a1'] = {...a('paid'), 'fee_kobo': 0};
  }

  /// A button of the card: its sentence starts, and only [words] are typed.
  Future<void> start(WidgetTester t, Film film, String button, String words) async {
    film.say('press');
    await film.tap(find.text(button).last, then: 0.5);
    final v = chatText(t).controller.value;
    final at = v.selection.baseOffset;
    film.say('started');
    await film.hold(1.0);
    film.say('type');
    await keys(t, film, chatBox(t), words, before: v.text.substring(0, at), after: v.text.substring(at), perKey: 0.15);
    await film.hold(0.9);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    film.say('answer');
    await film.hold(1.6);
  }

  one('money', _first, '13:40', card: true, (t, w, film) async {
    money(w, opay: false);
    w.script.add(turn(w, 'one', 'Send ₦20,000 to @ade', payment: 'p1'));
    await start(t, film, 'Pay', '20,000');
    film.words('got', '••5432');
    await payUp(t, film, '₦20,000');
  });

  one('airtime', _first, '14:25', card: true, (t, w, film) async {
    airtime(w, 'MTN', '4567');
    w.script.add(turn(w, 'one', 'Send ₦500 airtime to @ade', payment: 'a1'));
    await start(t, film, 'Airtime', '500');
    film.words('got', 'MTN ••4567');
    await payUp(t, film, '₦500');
  });

  one('rice', _first, '15:10', (t, w, film) async {
    const words = 'deliver 2 bags of rice to @ade';
    w.script.addAll([turn(w, 'one', words), pressed(w, 'one', words, 'Send order')]);
    await say(t, film, '$words|', perKey: 0.085);
    film.words('got', '12 Allen Avenue, Ikeja');
    await press(film, 'yes', 'Send order');
    film.words('sent', 'Sent P-');
    await film.hold(1.2);
  });

  one('invoice', _first, '16:45', (t, w, film) async {
    const words = 'Invoice @ade 50k for cleaning services rendered';
    w.script.addAll([turn(w, 'one', words), pressed(w, 'one', words, 'Yes, run it')]);
    await say(t, film, 'Invoice @ade| 50k for cleaning services rendered');
    film.words('got', 'a•••@oluwaseun.example');
    await press(film, 'yes', 'Yes, run it');
    film.words('sent', 'Sent INV-');
    await film.hold(1.2);
  });

  // ---- a second of each
  one('add', _first, '9:15', (t, w, film) async {
    final world = w.s as _World;
    w.script.add(turn(w, 'two', '/smarto add ade'));
    await say(t, film, '/smarto add ade', perKey: 0.12, wait: 1.0);
    film.say('account');
    await film.tap(find.bySemanticsLabel('Add account').last, then: 0.8);
    await film.settle();
    await film.hold(0.4);
    await film.tap(find.text('Choose the bank'), then: 0.8);
    await film.settle();
    await film.hold(0.6);
    await film.tap(find.text('OPay').last, then: 0.8);
    await film.settle();
    await film.hold(0.3);
    final f = find.descendant(of: find.byType(SmartoDetailSheet), matching: find.byType(EditableText)).first;
    await film.tap(f, then: 0.2);
    await keys(t, film, f, '8129904410');
    await film.hold(0.9);
    film.say('account-add');
    await film.tap(find.text('Add to @ade'), then: 0.8);
    await film.settle();
    film.say('account-in');
    await film.hold(3.6);
    for (final (i, x) in ['09051238890', 'bookings@adelodge.example', '3 Market Road, Oshodi'].indexed) {
      final words = '/smarto add ade $x';
      w.script.addAll([
        turn(w, 'two', words),
        pressed(w, 'two', words, 'Save', then: () {
          world.parts = [...world.parts, _second[i + 1]];
          world.only();
          world.fill(w.thread);
        }),
      ]);
      film.say('item$i');
      await say(t, film, words, perKey: 0.06, wait: 1.2);
      film.say('save');
      await film.tap(find.text('Save').last, then: 0.8);
      await film.settle();
      film.say('saved');
      film.words('saved', '@ade-${['glo', 'email-2', 'oshodi'][i]}');
      await film.hold(1.6);
    }
    w.script.add(turn(w, 'two', '/smarto ade'));
    await say(t, film, '/smarto ade', perKey: 0.12, wait: 3.0);
  });

  // ---- asked, then said
  final both = [..._first, ..._second];
  one('ask-money', both, '10:05', (t, w, film) async {
    money(w, opay: true);
    w.script.addAll([turn(w, 'two', 'send 20k to @ade for groceries'), turn(w, 'two', 'opay', payment: 'p1')]);
    await say(t, film, 'send 20k to @ade| for groceries');
    film.words('which', 'Which account for @ade?');
    await say(t, film, 'opay', perKey: 0.16);
    film.words('got', '••4410');
  });

  one('ask-airtime', both, '10:40', (t, w, film) async {
    airtime(w, 'Glo', '8890');
    w.script.addAll([turn(w, 'two', 'recharge @ade N500 airtime'), turn(w, 'two', 'glo', payment: 'a1')]);
    await say(t, film, 'recharge @ade| N500 airtime');
    film.words('which', 'Which phone for @ade?');
    await say(t, film, 'glo', perKey: 0.16);
    film.words('got', 'Glo ••8890');
  });

  one('ask-rice', both, '11:20', (t, w, film) async {
    w.script.addAll([turn(w, 'two', 'deliver 2 bags of rice to @ade'), turn(w, 'two', 'oshodi')]);
    await say(t, film, 'deliver 2 bags of rice to @ade|');
    film.words('which', 'Which address for @ade?');
    await say(t, film, 'oshodi', perKey: 0.14);
    film.words('got', '3 Market Road, Oshodi');
  });

  one('ask-invoice', both, '12:10', (t, w, film) async {
    w.script.addAll([turn(w, 'two', 'send a 50k invoice to @ade for cleaning services rendered'), turn(w, 'two', 'bookings')]);
    await say(t, film, 'send a 50k invoice to @ade| for cleaning services rendered', perKey: 0.06);
    film.words('which', 'Which email for @ade?');
    await say(t, film, 'bookings', perKey: 0.12);
    film.words('got', 'b•••@adelodge.example');
  });

  one('say-money', both, '14:05', (t, w, film) async {
    money(w, opay: true);
    w.script.add(turn(w, 'two', 'send 20k to @ade opay for groceries', payment: 'p1'));
    await say(t, film, 'send 20k to @ade| opay for groceries', perKey: 0.09);
    film.words('got', '••4410');
    film.words('typed', 'opay');
    await film.hold(1.0);
  });

  one('say-airtime', both, '14:30', (t, w, film) async {
    airtime(w, 'Glo', '8890');
    w.script.add(turn(w, 'two', 'recharge @ade glo N500 airtime', payment: 'a1'));
    await say(t, film, 'recharge @ade| glo N500 airtime');
    film.words('got', 'Glo ••8890');
    film.words('typed', 'glo');
    await film.hold(1.0);
  });

  one('say-rice', both, '15:15', (t, w, film) async {
    w.script.add(turn(w, 'two', 'deliver 2 bags of rice to @ade oshodi'));
    await say(t, film, 'deliver 2 bags of rice to @ade| oshodi');
    film.words('got', '3 Market Road, Oshodi');
    film.words('typed', 'oshodi');
    await film.hold(1.0);
  });

  one('say-invoice', both, '16:20', (t, w, film) async {
    const words = 'send a 50k invoice to @ade bookings for cleaning services rendered';
    w.script.addAll([turn(w, 'two', words), pressed(w, 'two', words, 'Yes, run it')]);
    await say(t, film, 'send a 50k invoice to @ade| bookings for cleaning services rendered', perKey: 0.06);
    film.words('got', 'b•••@adelodge.example');
    film.words('typed', 'bookings');
    await film.hold(1.0);
    await press(film, 'yes', 'Yes, run it');
    film.words('sent', 'Sent INV-');
    await film.hold(1.2);
  });
}
