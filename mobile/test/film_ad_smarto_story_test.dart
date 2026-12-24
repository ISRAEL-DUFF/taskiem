// The footage of "Smarto", the film of about four minutes, and of its two
// halves "Meet Smarto" and "When there are two" (video/ads/smarto-story). Two
// lessons, from Bisi's Taskiem chat in Bisi Cleaning Services: with one of
// each saved under @ade every request uses it and asks nothing; with two,
// Taskiem asks which, unless the request says. Filmed at the app's own speed:
//
//   story-save     an account, a phone, an email and an address saved as @ade,
//                  one message each; then "@ade" lists them
//   story-money, -airtime, -rice, -invoice     used, one of each
//   story-second   a second of each, saved the same way; "@ade" again
//   story-ask-*    the same four requests: "Which account for @ade?" …,
//                  answered by one word
//   story-say-*    which one said in the request: no question
//
// Every "@ade" is picked from the composer's own picker once it is saved.
// Taskiem's words are what the server answered to these very messages in this
// order (api/smarto_two_test.go), order references and balances apart.
// Skipped unless VIDEO_DIR is set:
//
//   VIDEO_RATIO=3 VIDEO_DIR=$W/films flutter test test/film_ad_smarto_story_test.dart

import 'package:flutter/widgets.dart' show EditableText;
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;

import 'bills_test.dart' show billPayment;
import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_c.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart' show loadFonts;

const _long = Timeout(Duration(minutes: 40));
const _us = 'Bisi Cleaning Services';

/// Her saved things: @ade not yet there (0), with one of each (1), two (2).
class _World extends SavedWorld {
  _World(this.of);
  final int of;

  /// Only @ade and his parts: not the other series' things.
  void only() {
    mine.clear();
    business.clear();
    if (of == 0) return;
    Map<String, dynamic> person(String id, String name, String hint, Map<String, dynamic> d) => savedThing(id, 'business', 'person', name, 'Ade', hint, d);
    Map<String, dynamic> bank(String id, String name, String bank, String short, String last) =>
        savedThing(id, 'business', 'bank_account', name, 'Ade', '$short ••$last', {'bank_name': bank, 'account_number': '••$last'}, accountName: 'ADE OLUWASEUN');
    Map<String, dynamic> place(String id, String line, String area) => savedThing(id, 'business', 'place', 'ade-${area.toLowerCase()}', 'Ade', area, {'line': line, 'area': area});
    final parts = [
      (bank('b-gtb', 'ade-gtb', 'Guaranty Trust Bank', 'GTBank', '5432'), 'GTB', true),
      (person('b-mtn', 'ade-mtn', '••4567', {'phone': '••4567'}), 'MTN', true),
      (person('b-email', 'ade-email', 'a•••@oluwaseun.example', {'email': 'a•••@oluwaseun.example'}), 'Email', false),
      (place('b-ikeja', '12 Allen Avenue', 'Ikeja'), 'Ikeja', true),
      if (of > 1) ...[
        (bank('b-opay', 'ade-opay', 'OPay Digital Services Limited', 'OPay', '4410'), 'Opay', false),
        (person('b-glo', 'ade-glo', '••8890', {'phone': '••8890'}), 'Glo', false),
        (person('b-email2', 'ade-email-2', 'b•••@adelodge.example', {'email': 'b•••@adelodge.example'}), 'Email 2', false),
        (place('b-oshodi', '3 Market Road', 'Oshodi'), 'Oshodi', false),
      ],
    ];
    business.addAll([smartoOf('b-ade', 'business', 'ade', 'Ade', parts), for (final (x, _, _) in parts) x]);
  }
}

void main() {
  setUpAll(loadFonts);

  /// The words typed, "@ade|" picked from the picker where the bar stands.
  Future<void> say(WidgetTester t, Film film, String words, {double perKey = 0.0667, double wait = 1.2}) async {
    final box = chatBox(t);
    String now() => (t.widget(box) as EditableText).controller.text;
    film.say('open');
    await film.tap(box, then: 0.2);
    await film.keyboard(true, kind: 'text');
    film.say('type');
    final parts = words.split('|');
    for (final (i, p) in parts.indexed) {
      final had = now();
      final add = i > 0 && had.endsWith(' ') ? p.replaceFirst(RegExp('^ '), '') : p;
      if (add.isNotEmpty) await film.type(box, had + add, from: had.length, perKey: perKey);
      if (i == parts.length - 1) break;
      await film.hold(0.5);
      film.say('pick');
      await film.tap(find.bySemanticsLabel(RegExp('^ade, Ade')).first, then: 0.3);
    }
    await film.hold(0.6);
    film.say('send');
    await film.tap(find.bySemanticsLabel('Send'), then: 0.8);
    await film.settle();
    film.say('answer');
    await film.hold(wait);
  }

  Future<void> press(Film film, String cue, String button, {double wait = 1.2}) async {
    film.say(cue);
    await film.tap(find.text(button), then: 0.8);
    await film.settle();
    film.say('$cue-done');
    await film.hold(wait);
  }

  Future<void> payUp(WidgetTester t, Film film, String amount) async {
    film.say('check');
    await film.tap(find.bySemanticsLabel('Check and pay'), then: 1.0);
    await film.settle();
    film.say('page');
    await film.hold(1.0);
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
    await film.hold(2.0);
  }

  /// [at] is the time of day the phone shows (screens.py draws its clock).
  void one(String name, int of, String at, Future<void> Function(WidgetTester t, BisiChat w, Film film) body) {
    testWidgets('film: $name', (t) async {
      final was = chatNow, sold = chatProducts;
      addTearDown(() {
        chatNow = was;
        chatProducts = sold;
      });
      chatProducts = [('Home cleaning', 'visit', 2500000), ('Deep cleaning', 'visit', 5000000), ('Sofa cleaning', 'sofa', 1500000), ('Laundry', 'bag', 600000)];
      final [h, m] = at.split(':').map(int.parse).toList();
      chatNow = DateTime.utc(2026, 11, 28, h - 1, m); // a Saturday, Lagos time
      final world = _World(of);
      final w = await openBisiChat(t, world: world, business: _us);
      world.only();
      final film = Film.start(t, 'story-$name');
      await film.hold(0.6);
      await film.tap(find.text('Taskiem').first, then: 1.0);
      await film.settle();
      film.say('chat');
      await film.hold(0.6);
      await body(t, w, film);
      await film.finish();
      expect(w.unexpected, isEmpty);
      expect(w.script, isEmpty);
    }, skip: !filming, timeout: _long);
  }

  const save = [('yes', 'Save'), ('mine', 'Keep it to myself'), ('cancel', 'Cancel')];
  const yes = [('yes', 'Yes'), ('cancel', 'Cancel')];
  const run = [('yes', 'Yes, run it'), ('cancel', 'Cancel')];

  /// "save ade: …" and Save: a card of what it is, then where it went.
  List<Turn> saving(String what, String card, List<String> held, {bool first = false}) => [
    Turn('save ade: $what', [
      says(
        first ? 'Save this as @ade?\n\nAde\n$card\n\nIt goes in $_us’s saved things.' : 'You already have @ade. Save this too and group them under @ade?\n\nAde\n$card\n\nIt goes in $_us’s saved things. Each keeps its own name too.',
        buttons: save,
      ),
    ]),
    Turn('Save', [
      says(first ? 'Saved as @ade. Type @ade any time to call it up.' : 'Grouped under @ade: ${held.map((x) => '@ade-${x.toLowerCase().replaceAll(' ', '-')} ($x)').join(', ')}. Type @ade to see them. When there are two of a kind, Taskiem asks which.'),
    ], reply: 'yes'),
  ];

  one('save', 0, '12:12', (t, w, film) async {
    w.script.addAll([
      ...saving('GTBank 0123455432', 'Bank: Guaranty Trust Bank\nAccount number: 0123455432', [], first: true),
      ...saving('08031234567', 'Phone: +2348031234567', ['GTB', 'MTN']),
      ...saving('ade@oluwaseun.example', 'Email: ade@oluwaseun.example', ['GTB', 'MTN', 'Email']),
      ...saving('12 Allen Avenue, Ikeja', 'Address: 12 Allen Avenue\nArea: Ikeja', ['GTB', 'MTN', 'Email', 'Ikeja']),
    ]);
    for (final (i, x) in ['GTBank 0123455432', '08031234567', 'ade@oluwaseun.example', '12 Allen Avenue, Ikeja'].indexed) {
      film.say('item$i');
      await say(t, film, 'save ade: $x');
      film.say('save');
      await film.tap(find.text('Save').last, then: 0.8);
      await film.settle();
      film.say('saved');
      film.words('saved', i == 0 ? 'Saved as @ade' : '@ade-${['', 'mtn', 'email', 'ikeja'][i]}');
      await film.hold(1.2);
    }
  });

  final second = ['OPay 8129904410', '09051238890', 'bookings@adelodge.example', '3 Market Road, Oshodi'];
  const all = ['GTB', 'MTN', 'Email', 'Ikeja', 'Opay', 'Glo', 'Email 2', 'Oshodi'];
  one('second', 0, '9:15', (t, w, film) async {
    w.script.addAll([
      ...saving(second[0], 'Bank: OPay Digital Services Limited\nAccount number: 8129904410', all.sublist(0, 5)),
      ...saving(second[1], 'Phone: +2349051238890', all.sublist(0, 6)),
      ...saving(second[2], 'Email: bookings@adelodge.example', all.sublist(0, 7)),
      ...saving(second[3], 'Address: 3 Market Road\nArea: Oshodi', all),
    ]);
    for (final (i, x) in second.indexed) {
      film.say('item$i');
      await say(t, film, 'save ade: $x', perKey: 0.05);
      film.say('save');
      await film.tap(find.text('Save').last, then: 0.8);
      await film.settle();
      film.say('saved');
      film.words('saved', '@ade-${['opay', 'glo', 'email-2', 'oshodi'][i]}');
      await film.hold(1.2);
    }
  });

  void money(BisiChat w, {required bool opay}) {
    final p = {
      ...bisiPayment('p1', payee: 'Ade', name: 'ADE OLUWASEUN', bank: opay ? 'OPay Digital Services Limited' : 'Guaranty Trust Bank', account: opay ? '••4410' : '••5432', kobo: 2000000, purpose: 'other', savedId: opay ? 'b-opay' : 'b-gtb'),
      'purpose_note': 'groceries',
      'smart': {'id': 'b-ade', 'name': 'ade', 'label': opay ? 'Opay' : 'GTB'},
    };
    w.pay('p1', p);
    w.paidAs['p1'] = {...p, 'status': 'paid', 'fee_kobo': 2500};
  }

  Map<String, dynamic> moneyCard({required bool opay}) =>
      payCard('Ready to pay ₦20,000 to Ade (ADE OLUWASEUN), ${opay ? 'OPay Digital Services Limited ••4410' : 'Guaranty Trust Bank ••5432'}, for groceries.\nThe fee shows after paying.', 'p1');

  void airtime(BisiChat w, String net, String last) {
    Map<String, dynamic> a(String status) => billPayment('a1', category: 'airtime', biller: net, billerId: net.toLowerCase(), kobo: 50000, customer: '••$last', status: status);
    w.pay('a1', a('prepared'));
    w.paidAs['a1'] = {...a('paid'), 'fee_kobo': 0};
  }

  Map<String, dynamic> airCard(String net, String last) => payCard('Ready to buy ₦500 $net airtime for @ade: $net ••$last.\nBalance after: ₦479,500.', 'a1');

  Map<String, dynamic> order(String ref, String at, {bool rider = false}) => says(
    'Order $ref from *Mama Nkechi Foods*: 2 bags Rice, ₦144,000. Send it to them?\nDelivered to $at.${rider ? '\nThe rider calls MTN ••4567.' : ''}\n\nReply *yes* to go ahead, or *cancel*.',
    buttons: yes,
  );
  Map<String, dynamic> sent(String ref) => says('Sent $ref to Mama Nkechi Foods. You are told when they confirm.');
  Map<String, dynamic> invoice(String email) => says('Send Ade ($email) an invoice for ₦50,000: cleaning services rendered?', buttons: run);
  Map<String, dynamic> invoiced(String ref) => says('Sent $ref to Ade for ₦50,000. You can see it under Invoices in the web app.');

  const ikeja = '@ade-ikeja: 12 Allen Avenue, Ikeja', oshodi = '@ade-oshodi: 3 Market Road, Oshodi';
  const first = 'a•••@oluwaseun.example', bookings = 'b•••@adelodge.example';

  one('money', 1, '13:40', (t, w, film) async {
    money(w, opay: false);
    w.script.add(Turn('send 20k to @ade for groceries', [moneyCard(opay: false)]));
    await say(t, film, 'send 20k to @ade| for groceries', perKey: 0.08);
    film.words('got', '••5432');
    await payUp(t, film, '₦20,000');
  });

  one('airtime', 1, '14:25', (t, w, film) async {
    airtime(w, 'MTN', '4567');
    w.script.add(Turn('recharge @ade N500 airtime', [airCard('MTN', '4567')]));
    await say(t, film, 'recharge @ade| N500 airtime', perKey: 0.08);
    film.words('got', 'MTN ••4567');
    await payUp(t, film, '₦500');
  });

  one('rice', 1, '15:10', (t, w, film) async {
    w.script.addAll([
      Turn('deliver 2 bags of rice to @ade', [order('P-Q54WG2', ikeja)]),
      Turn('Yes', [sent('P-Q54WG2')], reply: 'yes'),
    ]);
    await say(t, film, 'deliver 2 bags of rice to @ade|', perKey: 0.08);
    film.words('got', '12 Allen Avenue, Ikeja');
    await press(film, 'yes', 'Yes');
    film.words('sent', 'Sent P-');
    await film.hold(1.0);
  });

  one('invoice', 1, '16:45', (t, w, film) async {
    w.script.addAll([
      Turn('send a 50k invoice to @ade for cleaning services rendered', [invoice(first)]),
      Turn('Yes, run it', [invoiced('INV-0001')], reply: 'yes'),
    ]);
    await say(t, film, 'send a 50k invoice to @ade| for cleaning services rendered');
    film.words('got', first);
    await press(film, 'yes', 'Yes, run it');
    film.words('sent', 'Sent INV-');
    await film.hold(1.0);
  });

  one('ask-money', 2, '10:05', (t, w, film) async {
    money(w, opay: true);
    w.script.addAll([
      Turn('send 20k to @ade for groceries', [says('Which account for @ade?\n1. GTB: GTBank ••5432\n2. Opay: OPay ••4410\n\nReply with the number, the bank or the last digits.')]),
      Turn('opay', [moneyCard(opay: true)]),
    ]);
    await say(t, film, 'send 20k to @ade| for groceries');
    film.words('which', 'Which account for @ade?');
    film.words('option', '2. Opay: OPay ••4410');
    await say(t, film, 'opay', perKey: 0.14);
    film.words('got', '••4410');
  });

  one('ask-airtime', 2, '10:40', (t, w, film) async {
    airtime(w, 'Glo', '8890');
    w.script.addAll([
      Turn('recharge @ade N500 airtime', [says('Which phone for @ade?\n1. MTN: ••4567\n2. Glo: ••8890\n\nReply with the number, the network or the last digits.')]),
      Turn('glo', [airCard('Glo', '8890')]),
    ]);
    await say(t, film, 'recharge @ade| N500 airtime');
    film.words('which', 'Which phone for @ade?');
    film.words('option', '2. Glo: ••8890');
    await say(t, film, 'glo', perKey: 0.14);
    film.words('got', 'Glo ••8890');
  });

  one('ask-rice', 2, '11:20', (t, w, film) async {
    w.script.addAll([
      Turn('deliver 2 bags of rice to @ade', [says('Which address for @ade?\n1. Ikeja\n2. Oshodi\n\nReply with the number or its name.')]),
      Turn('oshodi', [order('P-WFQE66', oshodi, rider: true)]),
    ]);
    await say(t, film, 'deliver 2 bags of rice to @ade|');
    film.words('which', 'Which address for @ade?');
    film.words('option', '2. Oshodi');
    await say(t, film, 'oshodi', perKey: 0.12);
    film.words('got', '3 Market Road, Oshodi');
  });

  one('ask-invoice', 2, '12:10', (t, w, film) async {
    w.script.addAll([
      Turn('send a 50k invoice to @ade for cleaning services rendered', [says('Which email for @ade?\n1. Email: $first\n2. Email 2: $bookings\n\nReply with the number or its name.')]),
      Turn('bookings', [invoice(bookings)]),
    ]);
    await say(t, film, 'send a 50k invoice to @ade| for cleaning services rendered', perKey: 0.05);
    film.words('which', 'Which email for @ade?');
    film.words('option', '2. Email 2: $bookings');
    await say(t, film, 'bookings', perKey: 0.1);
    film.words('got', bookings);
  });

  one('say-money', 2, '14:05', (t, w, film) async {
    money(w, opay: true);
    w.script.add(Turn('send 20k to @ade opay for groceries', [moneyCard(opay: true)]));
    await say(t, film, 'send 20k to @ade| opay for groceries', perKey: 0.08);
    film.words('got', '••4410');
    await payUp(t, film, '₦20,000');
  });

  one('say-airtime', 2, '14:30', (t, w, film) async {
    airtime(w, 'Glo', '8890');
    w.script.add(Turn('recharge @ade glo N500 airtime', [airCard('Glo', '8890')]));
    await say(t, film, 'recharge @ade| glo N500 airtime');
    film.words('got', 'Glo ••8890');
  });

  one('say-rice', 2, '15:15', (t, w, film) async {
    w.script.add(Turn('deliver 2 bags of rice to @ade oshodi', [order('P-8295K5', oshodi, rider: true)]));
    await say(t, film, 'deliver 2 bags of rice to @ade| oshodi');
    film.words('got', '3 Market Road, Oshodi');
  });

  one('say-invoice', 2, '16:20', (t, w, film) async {
    w.script.addAll([
      Turn('send a 50k invoice to @ade bookings for cleaning services rendered', [invoice(bookings)]),
      Turn('Yes, run it', [invoiced('INV-0003')], reply: 'yes'),
    ]);
    await say(t, film, 'send a 50k invoice to @ade| bookings for cleaning services rendered', perKey: 0.055);
    film.words('got', bookings);
    await press(film, 'yes', 'Yes, run it');
    film.words('sent', 'Sent INV-');
    await film.hold(1.0);
  });
}
