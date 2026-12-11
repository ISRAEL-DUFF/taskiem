// An ad: "Works alongside your chats" (video/series/ads/FILMING-NOTES.md).
// Ada's chat list: Chiamaka Eze's message, and Taskiem's own chat above it
// with something that needs her. She taps Taskiem; its low-stock card says
// rice is running low; one tap on Reorder 20 opens the order to Bayo Rice
// Mills with the rice in the bag. Nothing is paid or sent. The route is the
// app's own: the Chats tab's Taskiem row (main.dart onOpenTaskiem), the
// card's Reorder button. Set-up from film_food_reorder_test.dart (the alert,
// the supplier's list) and chats_test.dart (the list). Skipped unless
// VIDEO_DIR is set:
//
//   VIDEO_DIR=/tmp/films flutter test test/film_ad_beside_whatsapp_test.dart
//   python3 video/phone/compose.py --frames /tmp/films/ad-beside-whatsapp --out ad.mp4 --captions --time 13:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'support.dart';
import 'treat_fixture.dart';

const _list = {
  'link': 'L1',
  'business': 'Bayo Rice Mills',
  'name': 'For kitchens',
  'updated_at': '2026-11-01T00:00:00Z',
  'items': [
    {'item_id': 'rice', 'name': 'Rice, 25kg bag', 'unit': 'bag', 'category': 'Grains', 'price_kobo': 3250000, 'min_quantity': 1, 'available': true},
    {'item_id': 'beans', 'name': 'Oloyin beans, 25kg bag', 'unit': 'bag', 'category': 'Grains', 'price_kobo': 3000000, 'min_quantity': 1, 'available': true},
    {'item_id': 'gari', 'name': 'Ijebu gari, 25kg bag', 'unit': 'bag', 'category': 'Flour', 'price_kobo': 2000000, 'min_quantity': 1, 'available': true},
  ],
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: ad beside whatsapp', (t) async {
    final f = Fixture('chat-taskiem');
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          final p = req.url.path;
          final treat = treatAnswers(req);
          if (treat != null) return treat;
          if (req.method != 'GET') return ok({});
          return switch (p) {
            '/v1/customer-chats' when req.url.queryParameters['archived'] == null => ok({
              'chats': [
                {
                  'id': '01a1caf1-bffd-7bf6-b932-a1e10d4b7bab',
                  'name': 'Chiamaka Eze',
                  'phone': '+2348031230142',
                  'last': 'Good afternoon, is the jollof still available today?',
                  'last_mine': false,
                  'last_at': '2026-11-12T12:58:00Z',
                  'unread': 1,
                  'window_open': true,
                  'window_until': '2026-11-13T12:58:00Z',
                  'stopped': false,
                  'archived': false,
                },
              ],
            }),
            '/v1/customer-chats/unread' => ok({'chats': 1, 'messages': 1}),
            '/v1/link-chats' => ok({'conversations': <Object>[]}),
            '/v1/links' => ok({'links': <Object>[], 'sent': <Object>[]}),
            '/v1/taskiem-chat' => ok({'messages': <Object>[]}),
            '/v1/chat-briefing' => ok({'ready': false}),
            '/v1/chat-alerts' => ok({
              'alerts': [
                {
                  'key': 'low_stock:rice',
                  'kind': 'low_stock',
                  'at': '2026-11-12T12:30:00Z',
                  'title': 'Rice, 25kg bag, is running low',
                  'line': '4 left · you reorder at 10',
                  'id': 'si-rice',
                  'reorder': {'link': 'L1', 'price_kobo': 3250000, 'quantity': 20, 'seller_item_id': 'rice', 'supplier': 'Bayo Rice Mills'},
                },
              ],
            }),
            '/v1/supplier-prices' => ok({'suppliers': [_list]}),
            '/v1/item-links/L1' => ok({
              'item_links': [memory('Rice, 25kg bag', 'stock', sellerItem: 'rice', stockItemId: 'si-rice', stockItem: 'Rice, 25kg bag')],
            }),
            '/v1/stock/suppliers' => ok({'suppliers': <Object>[]}),
            '/v1/stock/purchases' => ok({'purchases': <Object>[]}),
            _ => null,
          };
        },
      ),
      now: () => DateTime.parse('2026-11-12T13:00:00Z'),
    )..load();
    chats.auth.me = Me.fromJson({...f.json('/v1/me'), 'tenant_name': 'Ada’s Kitchen', 'user': {...(f.json('/v1/me')['user'] as Map<String, dynamic>), 'name': 'Ada Obi', 'email': 'ada@adaskitchen.test'}});
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => ChatsScreen(
            data: chats,
            onOpenTaskiem: () => Navigator.of(context).push(
              TkRoute<void>(
                pageBuilder: (_, _, _) => TaskiemScreen(data: TaskiemData(chats, follow: false)),
              ),
            ),
          ),
        ),
      ),
    );
    await _settle(t);

    final film = Film.start(t, 'ad-beside-whatsapp');
    film.say('Your customers chat. Taskiem watches the shop beside them.', who: 'Ada · Ada’s Kitchen');
    await film.hold(4.2);
    film.say('Chiamaka asks. Taskiem has news for Ada too.');
    await film.hold(1.6);
    await film.tap(find.byKey(const ValueKey('row taskiem')), then: 0.8);
    await _settle(t);
    film.say('Rice is running low. Reorder is one tap.');
    await film.hold(4.0);
    await film.tap(find.bySemanticsLabel(RegExp('^Reorder 20')), then: 1.6);
    await _settle(t);
    film.say('The order to Bayo is ready: 20 bags of rice.');
    await film.hold(3.0);
    await film.finish();
    await t.pump(const Duration(seconds: 6));
  }, skip: !filming);
}

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}
