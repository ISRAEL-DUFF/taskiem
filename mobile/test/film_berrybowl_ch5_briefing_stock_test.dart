// A film for Berrybowl Kitchen, chapter 5, part (c): at 8am Bisi opens the
// Taskiem chat. The morning briefing card is there; under it, a low-stock card
// says Vanilla Greek Yoghurt is running low; Reorder opens the order to the
// supplier with the yoghurt already in it; Review order, Place order. Set-up
// from film_food_know_your_numbers_test.dart (the briefing card),
// film_food_reorder_test.dart and film_ad_beside_whatsapp_test.dart (the
// low-stock card, the supplier's list and the order). Skipped unless VIDEO_DIR
// is set:
//
//   VIDEO_DIR=<out> flutter test test/film_berrybowl_ch5_briefing_stock_test.dart
//   python3 video/phone/compose.py --frames <out>/berrybowl-ch5-briefing-stock --out o.mp4 --captions --time 08:00

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_berrybowl_ch5_world.dart';
import 'support.dart';
import 'treat_fixture.dart';

const _list = {
  'link': 'L1',
  'business': 'Ikeja Dairy Supplies',
  'name': 'For kitchens',
  'updated_at': '2026-11-01T00:00:00Z',
  'items': [
    {'item_id': 'yog', 'name': 'Vanilla Greek Yoghurt', 'unit': 'cup', 'category': 'Dairy', 'price_kobo': 90000, 'min_quantity': 1, 'available': true},
    {'item_id': 'milk', 'name': 'Fresh milk, 1 litre', 'unit': 'carton', 'category': 'Dairy', 'price_kobo': 120000, 'min_quantity': 1, 'available': true},
    {'item_id': 'cream', 'name': 'Whipping cream, 1 litre', 'unit': 'carton', 'category': 'Dairy', 'price_kobo': 280000, 'min_quantity': 1, 'available': true},
  ],
};

/// The briefing as the server sends it at 8am: yesterday (Wednesday) ₦312,500,
/// up 8% on the Wednesday before; owed ₦46,000; 1 low; 5 deliveries today.
final _briefing = {
  'ready': true,
  'day': '2026-11-12',
  'key': 'briefing:2026-11-12',
  'put_off': false,
  'part': 'morning',
  'now': '08:00',
  'sales': {
    'yesterday_kobo': 31250000,
    'change_pct': 8,
    'weekday': 'Wednesday',
    'week': [
      {'day': '2026-11-05', 'label': 'Thu', 'kobo': 24800000},
      {'day': '2026-11-06', 'label': 'Fri', 'kobo': 33600000},
      {'day': '2026-11-07', 'label': 'Sat', 'kobo': 41200000},
      {'day': '2026-11-08', 'label': 'Sun', 'kobo': 36900000},
      {'day': '2026-11-09', 'label': 'Mon', 'kobo': 27300000},
      {'day': '2026-11-10', 'label': 'Tue', 'kobo': 29100000},
      {'day': '2026-11-11', 'label': 'Wed', 'kobo': 31250000},
    ],
  },
  'owed_kobo': 4600000,
  'low': 1,
  'deliveries': 5,
  'bookings': 0,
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

  testWidgets('film: berrybowl ch5 briefing and low stock', (t) async {
    final f = Fixture('chat-taskiem');
    var sent = false;
    final posted = <String>[];
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          final p = req.url.path;
          final treat = treatAnswers(req);
          if (treat != null) return treat;
          final base = p == '/v1/me' ? bbBase(req, f) : null;
          if (base != null) return base;
          if (req.method == 'GET') {
            return switch (p) {
              '/v1/taskiem-chat' => bbOk({'messages': <Object>[]}),
              '/v1/chat-briefing' => bbOk(_briefing),
              '/v1/chat-alerts' => bbOk({
                'alerts': [
                  if (!sent)
                    {
                      'key': 'low_stock:yog',
                      'kind': 'low_stock',
                      'at': '2026-11-12T07:30:00Z',
                      'title': 'Vanilla Greek Yoghurt is running low',
                      'line': '5 left · you reorder at 10',
                      'id': 'si-yog',
                      'reorder': {'link': 'L1', 'price_kobo': 90000, 'quantity': 24, 'seller_item_id': 'yog', 'supplier': 'Ikeja Dairy Supplies'},
                    },
                ],
              }),
              '/v1/supplier-prices' => bbOk({'suppliers': [_list]}),
              '/v1/item-links/L1' => bbOk({
                'item_links': [memory('Vanilla Greek Yoghurt', 'stock', sellerItem: 'yog', stockItemId: 'si-yog', stockItem: 'Vanilla Greek Yoghurt')],
              }),
              '/v1/stock/suppliers' => bbOk({'suppliers': <Object>[]}),
              '/v1/stock/purchases' => bbOk({'purchases': <Object>[]}),
              _ => null,
            };
          }
          posted.add('${req.method} $p ${req.body}');
          if (p == '/v1/stock/suppliers') return bbOk({'supplier': {'id': 'S1'}});
          if (p == '/v1/supplier-prices/L1/order') return bbOk({'purchase': {'id': 'P1', 'reference': 'PO-1'}});
          if (p == '/v1/stock/purchases/P1/send') {
            sent = true;
            return bbOk({});
          }
          return null;
        },
      ),
      now: () => DateTime.parse('2026-11-12T07:00:00Z'),
    )..load();
    bbSignedIn(chats.auth, f);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await _settle(t);

    final film = Film.start(t, 'berrybowl-ch5-briefing-stock');
    film.say('At 8am, Bisi opens Taskiem and the morning briefing is there.', who: 'Bisi · Berrybowl Kitchen');
    await film.hold(3.6);
    film.say("Yesterday's sales with the week's bars, and what is owed.");
    await film.hold(3.4);
    film.say('Tiles show what is low and the deliveries going out today.');
    await film.hold(3.2);

    final reorder = find.bySemanticsLabel(RegExp('^Reorder 24'));
    await t.ensureVisible(reorder);
    await t.pump();
    film.say('Below it, a card says Vanilla Greek Yoghurt is running low.');
    await film.hold(3.8);
    film.say('Ikeja Dairy Supplies is the supplier. Tap Reorder 24.');
    await film.hold(0.6);
    await film.tap(reorder, then: 1.6);
    await _settle(t);
    film.say('The supplier’s price list opens, with 24 cups in the order.');
    await film.hold(4.0);
    film.say('Bisi could add more from the list. Tap Review order.');
    await film.hold(0.8);
    await film.tap(find.bySemanticsLabel('Review order'), then: 1.4);
    await _settle(t);
    film.say('Twenty-four cups at ₦900 comes to ₦21,600. Tap Place order.');
    await film.hold(3.6);
    await film.tap(find.bySemanticsLabel('Place order'), then: 1.0);
    film.say('The order is sent, and the low-stock card clears from the chat.');
    await film.hold(3.0);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
    expect(posted.any((s) => s.startsWith('POST /v1/stock/purchases/P1/send')), isTrue);
  }, skip: !filming);
}
