// A Saved objects film (Episode 4, "Save without typing"): Taskiem offers to
// save, and one tap does it. Scene one, Bisi's Taskiem chat: under the line for
// her payment to a new account, "Add this account to @ade?" with Add it and No;
// she taps Add it and it says where it went (lib/chat/pay_diary.dart,
// saved_suggest.dart AddToSavedNote). Scene two, Bisi's Bakes: a new customer's
// first order says "Save Ngozi for next time"; she taps it and it says Saved as
// @ngozi (lib/chat/storefront_orders_page.dart _saveCustomer). Real routes:
// You › Chats › Taskiem; Orders › the order.
// Set-up: film_saved_world.dart, film_saved_world_a.dart, pay_test.dart's
// payment, storefront_orders_page_test.dart's order and routes.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_save_offers_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-save-offers --out o.mp4 --captions --time 13:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart' show MemoryKeyStore;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/storefront_orders_page.dart' show StorefrontOrdersPage;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_saved_world.dart';
import 'film_saved_world_a.dart';
import 'pay_test.dart' show payment;
import 'saved_stub.dart' show savedThing;
import 'support.dart' show Fixture, loadFonts;

Map<String, dynamic> _thing(String id, String name, String title, String kind, String hint) => {'id': id, 'name': name, 'title': title, 'kind': kind, 'hint': hint};

Map<String, dynamic> _order() => {
  'id': 'S1',
  'reference': 'OR-5K2Q',
  'kind': 'order',
  'status': 'accepted',
  'customer': {'name': 'Ngozi Eze', 'phone': '•••4567'},
  'basket': [
    {'name': 'Chocolate cake', 'quantity': 1, 'line_kobo': 1800000},
    {'name': 'Meat pie', 'quantity': 6, 'line_kobo': 900000},
  ],
  'total_kobo': 2800000,
  'fulfilment': 'delivery',
  'zone': 'Surulere',
  'delivery_kobo': 100000,
  'payment': 'at_order',
  'paid_at': '2026-11-24T10:00:00Z',
  'created_at': '2026-11-24T12:35:00Z',
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, offers to save', (t) async {
    bisiSetUp();
    final w = SavedWorldA();
    final chat = SavedChat(w);
    var added = false;
    final paid = {
      ...payment('p7', status: 'paid', payee: 'Account ••5485', name: 'ADE BALOGUN', first: true),
      'saved_id': null,
      'bank_name': 'Access Bank',
      'route': 'bank',
      'tell_payee': false,
      'send_receipt': false,
      'may_tell': false,
    };
    chat.earlier(const Say('Paid ADE BALOGUN ₦20,000 (other) · Access Bank ••5485', kind: 'diary', extra: {'payment': 'p7'}));
    chat.install();
    w.api.routes['GET /v1/me/payments/p7'] = (_) => {'payment': paid};
    w.api.routes['GET /v1/me/payments/p7/add-to-saved'] = (_) => added
        ? <String, Object>{}
        : {
            'offer': {
              'payment': 'p7',
              'into': _thing('m-ade', 'ade', 'Ade', 'smart', 'GTB · Opay · Phone'),
              'smart': true,
              'label': 'Access',
              'new_name': 'ade-access',
              'words': 'Add this account to @ade?',
              'sub': 'As @ade-access, beside Ade’s other things.',
            },
          };
    w.api.routes['POST /v1/me/payments/p7/add-to-saved'] = (_) {
      added = true;
      return SavedWorld.json({
        'saved': savedThing('m-ade', 'mine', 'smart', 'ade', 'Ade', 'GTB · Opay · Phone · Access', <String, dynamic>{}),
        'added': savedThing('m-ade-access', 'mine', 'bank_account', 'ade-access', 'ADE BALOGUN', 'Access Bank ••5485', {'bank_name': 'Access Bank', 'account_number': '••5485'}),
      }, 201);
    };
    await pumpBisiPersonal(t, w);

    final film = Film.start(t, 'saved-save-offers');
    film.say('Bisi paid a new account for Ade. Taskiem offers to keep it.', who: 'Bisi · her phone');
    await film.hold(3.0);

    film.say('In her Taskiem chat, the payment line has a question under it.');
    await film.tap(find.text('Taskiem').first, then: 1.2);
    await film.settle();
    await film.settle();
    await film.hold(3.0);

    film.say('Tap Add it to put the account with Ade’s others.');
    await film.tap(find.text('Add it'), then: 0.8);
    await film.settle();
    await film.hold(1.0);

    film.say('Taskiem says where it went: @ade-access, for next time.');
    await film.hold(3.4);

    // ---- The bakery: a new customer's first order.
    await t.pumpWidget(const SizedBox());
    final f = Fixture('chats');
    http.Response ok(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    var savedAs = '';
    final auth = f.auth(
      also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET') {
          return switch (p) {
            '/v1/storefront/orders' => ok({'orders': [_order()]}),
            '/v1/storefront/orders/OR-5K2Q' => ok({'order': _order(), 'revealed': false, 'payments': <Object>[], 'customer_orders': 1, 'customer_saved': savedAs}),
            '/v1/storefront/orders/OR-5K2Q/deliveries' => ok({'deliveries': <Object>[], 'not_ready': ''}),
            '/v1/storefront/fronts' => ok({'fronts': <Object>[]}),
            '/v1/storefront' => ok({'published_version': 1, 'preview_url': 'https://bisisbakes.taskiem.com'}),
            '/v1/trade-orders' => ok({'orders': <Object>[]}),
            '/v1/riders' => ok({'riders': <Object>[]}),
            '/v1/deliveries' => ok({'deliveries': <Object>[]}),
            '/v1/dispatch/workflow' => ok({'on': false, 'workflow_id': null}),
            '/v1/dispatch/settings' => ok({'mode': 'rotation', 'offer_minutes': 5, 'pickup_minutes': 30, 'arrive_minutes': 60, 'proof': false, 'owe_limit_kobo': 2000000, 'rating_mark': 3}),
            _ => null,
          };
        }
        if (req.method == 'POST' && p == '/v1/storefront/orders/OR-5K2Q/save-customer') {
          savedAs = 'ngozi-eze';
          return http.Response(jsonEncode({'saved': savedThing('B9', 'business', 'person', 'ngozi-eze', 'Ngozi Eze', '••4567', {'phone': '+2348031234567'})}), 201, headers: {'content-type': 'application/json'});
        }
        return w.also(req);
      },
    );
    final me = f.json('/v1/me');
    me['tenant_name'] = 'Bisi’s Bakes';
    me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
    me['roles'] = ['owner'];
    me['permissions'] = ['storefront.manage', 'order.handle', 'saved.manage', 'pii.reveal', 'money.pay'];
    auth.me = Me.fromJson(me);
    final prefs = Prefs(MemoryKeyStore());
    await prefs.load();
    final chats = ChatsData(auth, now: () => bisiNow, prefs: prefs)..load();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          count: () => chats.tabCount,
          counted: chats,
          tabs: [
            (label: 'Chats', icon: 'b-chat', build: (_) => ChatsScreen(data: chats, onSearchAll: () {})),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.shrink()),
            (label: 'Wallet', icon: 'b-bank', build: (_) => const SizedBox.shrink()),
            (label: 'Orders', icon: 'b-box', build: (_) => StorefrontOrdersPage(auth: auth, now: () => bisiNow)),
          ],
        ),
      ),
    );
    await bisiLoad(t);
    await t.pump(const Duration(seconds: 1));

    film.say('At the bakery, a new customer ordered. Open Orders.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.0);
    await film.tap(find.text('Orders').last, then: 1.2);
    await film.settle();
    film.say('Open the new order.');
    await film.hold(1.4);
    await film.tap(find.text('Ngozi Eze'), then: 1.2);
    await film.settle();
    await film.settle();
    await film.hold(1.6);

    film.say('Under the customer, Taskiem offers to save them for next time.');
    await film.hold(3.0);
    film.say('Tap it. Their name, phone and address are kept as @ngozi-eze.');
    await film.tap(find.text('Save Ngozi Eze for next time'), then: 0.8);
    await film.settle();
    await film.settle();
    await film.hold(3.2);
    await film.finish();
  }, skip: !filming);
}
