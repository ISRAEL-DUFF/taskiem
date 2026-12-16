// A film: deliver an order (Gadgets, Episode 5, Deliver). Chiamaka's confirmed order
// (Nova X5, 128 GB, Blue) needs a rider. In the Taskiem chat, Ikenna taps Assign rider on its card and picks
// Emeka. Then, on the Orders tab, the order and its delivery follow through the
// steps the app shows: offered, accepted, on the way, delivered. The rider's
// side is on WhatsApp, not a phone-app screen, so only the app's own reading of
// it is filmed. Set-up as storefront_orders_page_test.dart (RiderSheet),
// orders_tab_test.dart; the world is film_tech_ep45_world.dart.
//
//   VIDEO_DIR=<out> flutter test test/film_gadgets_deliver_test.dart

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_tech_ep45_world.dart';
import 'support.dart';

/// The linked businesses' conversations and links in the story's names (the
/// recorded answers have a rice mill, a caterer and a bakery).
final _storyNames = <String, String>{
  'Bayo Rice Mills': 'Gwarzo Distributors',
  'Rivers Foods Ltd': 'Chiamaka Eze',
  'Eko Events Co.': 'Okoro & Sons Ltd',
  'CoolBox Logistics': 'Kehinde Alabi',
  "Mama Tunde's Market": 'Ikeja Accessory Hub',
  "Kola's Bakery": 'Alaba Power Traders',
  'Ifeoma Packaging': 'Computer Village Cases',
  "I'll send you a quote for 6 party trays and 10 small chops trays.": "I'll send you a quote for 10 Pulse tablets.",
  "Great, please confirm the rider's number on the day.": 'Great, please confirm the delivery time on Saturday.',
  'No problem. My boy will be there before 9.': 'No problem. The phones will be ready before 9.',
  '"sender_name":"Ada"': '"sender_name":"Ikenna"',
  '"sender_name":"Funke"': '"sender_name":"Kehinde"',
};

http.Response? _storyLinks(Fixture f, http.Request req) {
  if (req.method != 'GET' || (req.url.path != '/v1/link-chats' && req.url.path != '/v1/links')) return null;
  var raw = jsonEncode(f.json(req.url.path));
  if (req.url.path == '/v1/links') raw = raw.replaceAll('"name":"Techline Gadgets"', '"name":"Balogun Zip and Thread"');
  _storyNames.forEach((from, to) => raw = raw.replaceAll(from, to));
  return http.Response(raw, 200, headers: {'content-type': 'application/json'});
}

void main() {
  setUpAll(loadFonts);

  testWidgets('film: deliver an order', (t) async {
    final world = TechWorld(deliver: true);
    // As openZuriChat (film_tech_ep45_world.dart), with the linked businesses in the story's names.
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final fx = Fixture('chat-tools');
    final prefs = Prefs(MemoryKeyStore());
    await t.runAsync(prefs.load);
    final auth = fx.auth(also: (req) async => _storyLinks(fx, req) ?? await world.answer(req));
    final me = fx.json('/v1/me');
    me['tenant_name'] = 'Techline Gadgets';
    (me['user'] as Map)
      ..['name'] = 'Ikenna Nwachukwu'
      ..['email'] = 'ikenna@techline.example';
    auth.me = Me.fromJson(me);
    final chats = ChatsData(auth, now: () => fx.at, prefs: prefs)..load();
    // The app's home as main.dart builds it: Chats (Taskiem's own conversation
    // opens from its row) and Orders on the bottom bar.
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          count: () => chats.tabCount,
          counted: chats,
          tabs: [
            (
              label: 'Chats',
              icon: 'b-chat',
              build: (context) => ChatsScreen(
                data: chats,
                onSearchAll: () {},
                onOpenTaskiem: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TaskiemScreen(data: TaskiemData(chats, follow: false)))),
              ),
            ),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.shrink()),
            (label: 'Wallet', icon: 'b-bank', build: (_) => const SizedBox.shrink()),
            (label: 'Orders', icon: 'b-box', build: (_) => OrdersTab(auth: chats.auth, now: () => DateTime.utc(2026, 11, 12, 12))),
          ],
        ),
      ),
    );
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pump(const Duration(seconds: 1));
    final f = Film.start(t, 'gadgets-deliver');

    f.say("Chiamaka's Nova X5 order is confirmed and needs a rider.", who: 'Ikenna · Techline Gadgets');
    await f.play(3.0);

    f.say('On Chats, open Taskiem, where the order asks for a rider.');
    await f.tap(find.text('Taskiem').first, then: 1.2);
    await f.settle();
    await f.hold(1.0);

    f.say('Tap Assign rider on the order card.');
    await f.tap(find.text('Assign rider'), then: 1.2);
    await f.settle();
    await f.hold(1.0);

    f.say('Pick Emeka, who is free and covers Ikeja.');
    await f.tap(find.text('Emeka'), then: 0.8);
    await f.settle();
    await f.hold(1.8);

    f.say('Go back to Chats, then tap Orders in the bottom bar.');
    await f.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 1.0);
    await f.settle();
    await f.tap(find.bySemanticsLabel('Orders'), then: 1.0);
    await f.settle();
    f.say('The Orders tab lists the order. Tap it to open.');
    await f.hold(2.4);
    await f.tap(find.textContaining('Chiamaka Eze'), then: 1.2);
    await f.settle();
    f.say('The order shows Emeka has been offered the delivery.');
    await f.hold(2.0);

    f.say('Emeka accepts. The order shows his name and the step.');
    world.riderMoves('accepted');
    await t.pump(const Duration(seconds: 31));
    await f.settle();
    await f.hold(2.4);

    f.say('Emeka picks up the parcel. The order is on the way.');
    world.riderMoves('picked_up');
    await t.pump(const Duration(seconds: 31));
    await f.settle();
    await f.hold(3.0);

    f.say('Delivered, paid ₦187,000 in cash at the door. Done.');
    world.riderMoves('delivered');
    await t.pump(const Duration(seconds: 31));
    await f.settle();
    await f.hold(3.4);
    await f.finish();
    expect(world.sent.any((s) => s.startsWith('POST /v1/storefront/orders/TG-2031/offer')), isTrue);
  }, skip: !filming);
}
