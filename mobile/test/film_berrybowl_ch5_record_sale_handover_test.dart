// A film for Berrybowl Kitchen, chapter 5, part (b): Tunde (cashier) records a
// counter sale from the Taskiem chat's Sell sheet; then Sam (shift manager)
// hands the shift over from the Handover tool. Set-up from sell_sheet_test.dart
// and film_food_sell_at_counter_test.dart (the Sell sheet, the stock, the
// sale's POST), and film_food_tasks_and_handover_test.dart (the handover's
// answers); each person sees only their role's tools (roleToolKeys). Skipped
// unless VIDEO_DIR is set:
//
//   VIDEO_DIR=<out> flutter test test/film_berrybowl_ch5_record_sale_handover_test.dart
//   python3 video/phone/compose.py --frames <out>/berrybowl-ch5-record-sale-handover --out o.mp4 --captions --time 14:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/sell_sheet.dart' show HandoverSheet;
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_berrybowl_ch5_world.dart';
import 'support.dart';

Map<String, dynamic> _size(String id, String size, int price, int stock) => {
  'id': 'berry-$id',
  'name': 'Berry Layer Parfait Set',
  'available': true,
  'stock': stock,
  'unit': 'set',
  'price_kobo': price,
  'variant_of': 'berry',
  'variant': {'Size': size},
};

Map<String, dynamic> _mango(String id, String size, int price, int stock) => {
  'id': 'mango-$id',
  'name': 'Tropical Mango Parfait Set',
  'available': true,
  'stock': stock,
  'unit': 'set',
  'price_kobo': price,
  'variant_of': 'mango',
  'variant': {'Size': size},
};

const _sizes = [
  {'name': 'Size', 'values': ['Small', 'Medium', 'Large']},
];

final _items = <Map<String, dynamic>>[
  {'id': 'berry', 'name': 'Berry Layer Parfait Set', 'available': true, 'stock': 80, 'unit': 'set', 'price_kobo': 350000, 'choices': _sizes},
  {'id': 'mango', 'name': 'Tropical Mango Parfait Set', 'available': true, 'stock': 80, 'unit': 'set', 'price_kobo': 380000, 'choices': _sizes},
  {'id': 'fowl', 'name': 'Charcoal Grilled Guinea Fowl', 'available': true, 'stock': 25, 'unit': 'piece', 'price_kobo': 950000},
  {'id': 'yog', 'name': 'Vanilla Greek Yoghurt', 'available': true, 'stock': 40, 'unit': 'cup', 'price_kobo': 180000},
  _size('s', 'Small', 350000, 30),
  _size('m', 'Medium', 550000, 30),
  _size('l', 'Large', 800000, 20),
  _mango('s', 'Small', 380000, 30),
  _mango('m', 'Medium', 590000, 30),
  _mango('l', 'Large', 850000, 20),
];

// A counter sale: one Medium Berry Layer Parfait Set and one Guinea Fowl.
const _saleCard = {
  'sale_id': 'sale1',
  'reference': 'SALE-0412',
  'amount_kobo': 1500000,
  'paid_how': 'transfer',
  'lines': [
    {'name': 'Charcoal Grilled Guinea Fowl', 'quantity': 1, 'unit': 'piece', 'price_kobo': 950000, 'line_kobo': 950000},
    {'name': 'Berry Layer Parfait Set, Medium', 'quantity': 1, 'unit': 'set', 'price_kobo': 550000, 'line_kobo': 550000},
  ],
  'left': <Object>[],
};

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: berrybowl ch5 record a sale and hand over', (t) async {
    final f = Fixture('chat-tools');
    final sent = <String>[];
    var recorded = false;

    Future<void> open(String person, String role) async {
      await t.pumpWidget(const SizedBox());
      final chats = ChatsData(
        f.auth(
          also: (req) async {
            final base = bbBase(req, f, person: person, role: role);
            if (base != null) return base;
            final p = req.url.path;
            if (req.method == 'GET') {
              return switch (p) {
                // The server writes the sale's card into Tunde's Taskiem chat.
                '/v1/taskiem-chat' => bbOk({
                  'messages': [
                    if (recorded && person == 'Tunde') {'id': 'm-sale', 'channel': 'web', 'inbound': false, 'kind': 'sale', 'text': jsonEncode(_saleCard), 'created_at': '2026-11-12T13:55:00Z'},
                  ],
                }),
                '/v1/chat-briefing' => bbOk({'ready': false, 'day': '2026-11-12', 'key': 'briefing:2026-11-12', 'put_off': true}),
                '/v1/stock' => bbOk({'keeps_stock': true, 'catalogue': 'products', 'low': 0, 'published': false, 'stuck': <Object>[], 'items': _items}),
                '/v1/chat-handover' => bbOk({
                  'day': '2026-11-12',
                  'sales': {
                    'total_kobo': 18650000,
                    'count': 14,
                    'by_how': {'cash': 12100000, 'transfer': 6550000},
                    'waiting': 0,
                  },
                  'low': ['Vanilla Greek Yoghurt'],
                }),
                _ => null,
              };
            }
            sent.add('${req.method} $p ${req.body}');
            if (p == '/v1/stock/sales') recorded = true;
            return bbOk({});
          },
        ),
        now: () => DateTime.parse('2026-11-12T13:00:00Z'),
      );
      bbSignedIn(chats.auth, f, person: person, role: role);
      chats.load();
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
      await _settle(t);
    }

    await open('Tunde', 'cashier');
    final film = Film.start(t, 'berrybowl-ch5-record-sale-handover');
    Finder tile(String n) => find.bySemanticsLabel(RegExp('^$n, '));
    Finder more(String n) => find.bySemanticsLabel(RegExp('^One more $n'));

    film.say('A customer pays at the counter. Tunde opens the tools.', who: 'Tunde · Berrybowl Kitchen');
    await film.play(2.6);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.4);
    await film.settle();
    await film.hold(1.0);
    film.say('Tunde is the cashier, so Sell is there. He taps it.');
    await film.hold(1.2);
    await film.tap(tile('Sell'), then: 1.2);
    await film.settle();
    await film.hold(1.2);

    film.say('For the parfait he taps Choose, then Medium for ₦5,500.');
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel(RegExp('^Choose a size or colour of Berry Layer')), then: 1.2);
    await film.tap(find.text('Medium'), then: 1.2);
    await film.tap(more('Berry Layer Parfait Set, Medium'), then: 1.4);
    await film.settle();
    film.say('He adds one Charcoal Grilled Guinea Fowl at ₦9,500.');
    await film.hold(0.8);
    await film.tap(more('Charcoal Grilled Guinea Fowl'), then: 1.6);
    await film.settle();
    await film.hold(1.0);

    film.say('Two things, ₦15,000 in the bar. Tap Next.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel('Next'), then: 1.2);
    await film.settle();
    await film.hold(0.8);
    film.say('Tunde picks Transfer, as the customer paid, then Record the sale.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Transfer'), then: 1.4);
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('Record the sale'), then: 0.8);
    await film.settle();
    await film.hold(0.2);
    // What the app does now: the sheet steps back to the item list.
    final close = find.bySemanticsLabel('Close');
    film.say('The sheet is back at the list. Tunde taps Close.');
    await film.hold(2.2);
    if (close.evaluate().isNotEmpty) await film.tap(close, then: 1.0);
    await film.settle();
    await film.hold(0.6);
    film.say('The sale lands in the chat as a card, with Send receipt.');
    await film.hold(3.6);
    expect(sent.first, startsWith('POST /v1/stock/sales {"lines":[{"item_id":"fowl","quantity":1},{"item_id":"berry-m","quantity":1}],"paid_how":"transfer","in_chat":true}'));

    // Cut to Sam's phone, the shift manager.
    await open('Sam', 'shift_manager');
    film.say('At closing, Sam the shift manager opens the tools.', who: 'Sam · Berrybowl Kitchen');
    await film.hold(2.4);
    await film.tap(find.bySemanticsLabel('Open tools'), then: 1.4);
    await film.settle();
    await film.hold(0.8);
    film.say('Handover is a shift manager tool. Sam taps it.');
    await film.hold(1.0);
    await film.tap(tile('Handover'), then: 1.4);
    await film.settle();
    await film.hold(1.0);
    film.say('Taskiem adds up the shift: ₦186,500 in 14 sales.');
    await film.hold(3.0);
    final cash = find.descendant(of: find.byType(HandoverSheet), matching: find.byType(EditableText)).first;
    film.say('Sam counts the drawer and types the cash he finds.');
    await film.tap(cash, then: 0.2);
    await film.keyboard(true, kind: 'number');
    await film.type(cash, '120500', perKey: 0.18);
    await film.hold(0.8);
    film.say('It reads ₦500 short of the cash sold. Tap Hand over.');
    await film.hold(2.8);
    await film.keyboard(false);
    await film.tap(find.bySemanticsLabel('Hand over'), then: 0.6);
    film.say('The sheet says Handed over, then closes back to the chat.');
    await film.hold(2.6);
    await film.settle();
    await film.hold(1.2);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
    expect(sent.last, 'POST /v1/chat-handover {"cash_counted_kobo":12050000,"note":""}');
  }, skip: !filming);
}
