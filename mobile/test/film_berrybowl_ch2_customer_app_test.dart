// A film: Berrybowl Kitchen pitch video, chapter 2, "the customer in the app".
// Chiamaka Eze, a Taskiem user in Lekki, opens Discover, finds Berrybowl
// Kitchen (an invented fruit parfait and grill shop), opens its page, taps
// Their shop, picks Berry Layer Parfait Set in Medium with the stepper, bags
// it, checks out (Deliver it to me, Lekki Phase 1 with its fee, the address,
// how she pays), taps Place order, then follows it in Orders on You: the order, Pay from my wallet, the
// confirm with her PIN, the receipt, the paid order and later the rider's steps. Set-up from
// you_stage3_test.dart (Discover, a profile, Their shop opens the chat then the
// shop), shop_test.dart (sizes, the bag, check out) and film_you_follow_orders
// (Orders, an order's delivery) and you_pay_wallet_test.dart (Pay from my wallet). Skipped unless VIDEO_DIR is set. Run with
// TZ=Africa/Lagos.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/shop.dart' show ShopBag;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep56_world.dart' show chatRow, letIn, orderRow;
import 'my_chats_test.dart' show Api, answer;
import 'you_pay_wallet_test.dart' show confirmByPin, paysPayment;
import 'support.dart' show loadFonts;

Map<String, dynamic> _biz(String id, String name, String cat, String catName, String area, {bool open = true, String? line}) => {
  'business': id,
  'name': name,
  'photo': <String, dynamic>{},
  'category': cat,
  'category_name': catName,
  'area': area,
  'open_now': open,
  'line': line ?? (open ? 'Open now, closes at 21:00' : 'Closed now. Opens tomorrow at 08:00'),
  'can_chat': true,
};

Map<String, dynamic> _size(String id, String size, int naira) => {
  'id': id,
  'variant': {'Size': size},
  'price_kobo': naira * 100,
  'available': true,
};

Map<String, dynamic> _item(String id, String name, int naira, String category, {String? description, List<Map<String, dynamic>>? sizes}) => {
  'id': id,
  'name': name,
  'price_kobo': naira * 100,
  'available': true,
  'category': category,
  'description': ?description,
  'sizes': ?sizes,
};

void main() {
  setUpAll(loadFonts);
  setUp(() => ShopBag.of('c1').clear());

  testWidgets('film: berrybowl chapter 2, the customer in the app', (t) async {
    var now = DateTime.utc(2026, 12, 15, 12, 0); // 13:00 in Lagos
    var placed = false;
    var progressed = false;
    final api = Api();
    final all = [
      _biz('bb1', 'Berrybowl Kitchen', 'food', 'Food and drinks', 'Lekki'),
      _biz('b2', 'Mama Nkechi’s Kitchen', 'food', 'Food and drinks', 'Yaba'),
      _biz('b3', 'Kola’s Barbing Salon', 'beauty', 'Beauty and personal care', 'Surulere', open: false),
    ];
    api.routes['GET /v1/me/chats'] = (_) => {
      'chats': placed ? [chatRow('c1', 'Berrybowl Kitchen', 'Order BK-2041 sent', '2026-12-15T12:03:00Z', business: 'bb1')] : <Object>[],
      'unread': 0,
    };
    api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    api.routes['GET /v1/me/storefront-orders'] = (_) => {'orders': <Object>[], 'waiting': false, 'waiting_count': 0};
    api.routes['GET /v1/discover/categories'] = (_) => {
      'categories': [
        {'key': 'food', 'name': 'Food and drinks'},
        {'key': 'fashion', 'name': 'Fashion'},
        {'key': 'phones', 'name': 'Phones and gadgets'},
        {'key': 'beauty', 'name': 'Beauty and personal care'},
        {'key': 'services', 'name': 'Services'},
      ],
    };
    api.routes['POST /v1/discover/search'] = (r) {
      final q = ((api.body(r)['q'] as String?) ?? '').toLowerCase();
      return {
        'results': [
          for (final x in all)
            if (q.isEmpty || (x['name'] as String).toLowerCase().contains(q)) x,
        ],
        'more': false,
      };
    };
    api.routes['GET /v1/discover/bb1'] = (_) => {
      'business': 'bb1',
      'name': 'Berrybowl Kitchen',
      'tagline': 'Fresh fruit parfaits and charcoal grill',
      'category': 'food',
      'category_name': 'Food and drinks',
      'area': 'Lekki',
      'address': '12 Admiralty Close, Lekki Phase 1, Lagos',
      'map_link': 'https://maps.example/berrybowl',
      'photo': null,
      'photos': <Object>[],
      'hours': {
        'days': [
          for (var d = 0; d < 6; d++) [{'open': '08:00', 'close': '21:00'}],
          [{'open': '12:00', 'close': '20:00'}],
        ],
      },
      'open_now': true,
      'line': 'Open now, closes at 21:00',
      'can_chat': true,
      'has_shop': true,
      'has_book': false,
      'chat': null,
    };
    api.routes['POST /v1/me/chats'] = (_) => answer(chatRow('c1', 'Berrybowl Kitchen', '', '2026-12-15T12:00:00Z', business: 'bb1')..['hours'] = {'open': true, 'line': 'Open now, closes at 21:00'}, 201);
    api.routes['GET /v1/me/chats/c1'] = (_) => chatRow('c1', 'Berrybowl Kitchen', '', '2026-12-15T12:00:00Z', business: 'bb1')..['hours'] = {'open': true, 'line': 'Open now, closes at 21:00'};
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': <Object>[], 'more': false};
    api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'at_order',
      'pickup': true,
      'delivery': true,
      'zones': [
        {'name': 'Lekki Phase 1', 'fee_kobo': 150000},
        {'name': 'Yaba', 'fee_kobo': 0},
      ],
      'items': [
        _item('i1', 'Berry Layer Parfait Set', 3500, 'Parfaits', description: 'Fresh berries, honey granola and thick yoghurt in layers.', sizes: [
          _size('i1-s', 'Small', 3500),
          _size('i1-m', 'Medium', 5500),
          _size('i1-l', 'Large', 8000),
        ]),
        _item('i2', 'Tropical Mango Parfait Set', 3800, 'Parfaits', description: 'Ripe mango, passion fruit and granola over vanilla yoghurt.', sizes: [
          _size('i2-s', 'Small', 3800),
          _size('i2-m', 'Medium', 5900),
          _size('i2-l', 'Large', 8500),
        ]),
        _item('i3', 'Charcoal Grilled Guinea Fowl', 9500, 'From the grill'),
        _item('i4', 'Vanilla Greek Yoghurt, 250 ml', 1800, 'Drinks and sides'),
      ],
    };
    api.routes['POST /v1/me/chats/c1/orders'] = (_) {
      placed = true;
      return answer({'order': {'reference': 'BK-2041', 'kind': 'app', 'status': 'sent', 'summary': '2 × Berry Layer Parfait Set (Medium)', 'total_kobo': 1250000, 'due_kobo': 1250000, 'pay': true, 'created_at': '2026-12-15T12:03:00Z'}}, 201);
    };
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {'orders': <Object>[]};
    var paid = false;
    String state() => progressed ? 'dispatched' : (paid ? 'paid' : 'awaiting_payment');
    Map<String, dynamic> row() => orderRow(
      ref: 'BK-2041',
      business: 'bb1',
      name: 'Berrybowl Kitchen',
      state: state(),
      summary: '2 × Berry Layer Parfait Set (Medium)',
      total: 1250000,
      made: '2026-12-15T12:03:00Z',
      chatId: 'c1',
    )..addAll({'due_kobo': paid ? 0 : 1250000, 'pay': !paid, 'pay_from_wallet': !paid});
    api.routes['GET /v1/me/orders'] = (_) => {'orders': placed ? [row()] : <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/me/orders/bb1/BK-2041'] = (_) => {
      ...row(),
      'lines': [
        {'name': 'Berry Layer Parfait Set (Medium)', 'quantity': 2, 'price_kobo': 550000, 'line_kobo': 1100000},
      ],
      'fulfilment': 'delivery',
      'zone': 'Lekki Phase 1',
      'delivery_kobo': 150000,
      'paid_kobo': paid ? 1250000 : 0,
      'address': {'address': '4 Ladoke Akintola Close, Lekki Phase 1', 'landmark': null},
      if (progressed) 'delivery': {'status': 'picked_up', 'line': 'On its way to you', 'accepted_at': '2026-12-15T12:30:00Z', 'picked_up_at': '2026-12-15T12:45:00Z'},
    };
    // Paying it from her wallet: prepared (POST /v1/me/payments), then
    // confirmed with her PIN, as the real server answers.
    const pays = {'kind': 'order', 'title': 'Order BK-2041 from Berrybowl Kitchen', 'business_id': 'bb1', 'reference': 'BK-2041'};
    api.routes['POST /v1/me/payments'] = (_) => answer({'payment': paysPayment('p1', pays, kobo: 1250000, payee: 'Berrybowl Kitchen')}, 201);
    confirmByPin(api, 'p1', () {
      paid = true;
      return {...paysPayment('p1', pays, status: 'paid', kobo: 1250000, payee: 'Berrybowl Kitchen'), 'fee_kobo': 0};
    });

    final auth = api.auth();
    auth.me = Me.fromJson({
      'tenant_id': null,
      'tenant_name': null,
      'personal': true,
      'roles': <String>[],
      'permissions': <String>[],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Chiamaka Eze', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230188'},
      'businesses': <Object>[],
    });
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: auth, now: () => now, presence: false)));
    await letIn(t);

    final film = Film.start(t, 'berrybowl-ch2-customer-app');
    film.say('Chiamaka wants a parfait delivered. On You, she taps Discover.', who: 'Chiamaka · Berrybowl Kitchen');
    await film.hold(2.4);
    await film.tap(find.text('Discover').first, then: 0.5);
    await film.settle();
    await film.hold(0.8);

    film.say('She types Berrybowl in the search box to find the shop.');
    final search = find.descendant(of: find.bySemanticsLabel('Search by name or what you want'), matching: find.byType(EditableText));
    await film.tap(search, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(search, 'Berrybowl', perKey: 0.12);
    await film.settle();
    await film.hold(0.6);
    await film.keyboard(false);
    await film.hold(1.0);

    film.say('She opens Berrybowl Kitchen’s page, then taps Their shop.');
    await film.hold(1.2);
    await film.tap(find.text('Berrybowl Kitchen').first, then: 0.5);
    await film.settle();
    await film.hold(1.6);
    await film.tap(find.text('Their shop').first, then: 0.5);
    await film.settle();
    await film.hold(1.0);

    film.say('She taps Berry Layer Parfait Set and picks the Medium size.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel(RegExp('^Berry Layer Parfait Set')), then: 0.5);
    await film.settle();
    await film.hold(0.8);
    await film.tap(find.text('Medium · ₦5,500'), then: 1.0);
    film.say('Plus makes two, ₦11,000. She taps Add to bag, then Back.');
    await film.hold(0.6);
    await film.tap(find.bySemanticsLabel('One more Berry Layer Parfait Set'), then: 1.3);
    await film.tap(find.bySemanticsLabel('Add to bag'), then: 0.5);
    await film.hold(1.2);
    await film.tap(find.bySemanticsLabel('Back to the shop'), then: 0.8);
    await film.settle();

    film.say('She taps View bag, then Check out, ₦11,000.');
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel(RegExp('^View bag')), then: 0.8);
    await film.settle();
    await film.hold(1.0);
    await film.tap(find.bySemanticsLabel(RegExp('^Check out')), then: 0.8);
    await film.settle();
    await film.hold(0.6);

    film.say('She chooses Deliver it to me, then Lekki Phase 1, ₦1,500.');
    await film.hold(0.8);
    await film.tap(find.text('Deliver it to me'), then: 0.8);
    await t.ensureVisible(find.text('Lekki Phase 1 · ₦1,500'));
    await t.pump();
    await film.hold(0.8);
    await film.tap(find.text('Lekki Phase 1 · ₦1,500'), then: 1.0);
    film.say('She types her address. The form says she pays when she orders.');
    final addr = find.descendant(of: find.ancestor(of: find.text('Address'), matching: find.byType(TkKitField)), matching: find.byType(EditableText));
    await t.ensureVisible(addr);
    await t.pump();
    await film.hold(0.6);
    await film.tap(addr, then: 0.2);
    await film.keyboard(true, kind: 'text');
    await film.type(addr, '4 Ladoke Akintola Close', perKey: 0.07);
    await film.keyboard(false);
    await film.hold(0.4);
    await t.ensureVisible(find.textContaining('You pay when you order'));
    await t.pump();
    await film.hold(2.0);

    film.say('The total is ₦12,500. She taps Place order.');
    await t.ensureVisible(find.textContaining('Place order'));
    await t.pump();
    await film.hold(1.8);
    await film.tap(find.textContaining('Place order'), then: 0.3);
    for (var i = 0; i < 3; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await film.play(1.2);
    await t.pumpAndSettle();

    film.say('Back on You, she taps Orders and opens her Berrybowl order.');
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 0.6);
    await film.settle();
    await film.tap(find.bySemanticsLabel(RegExp('^Back')).first, then: 0.6);
    await film.settle();
    await film.tap(find.text('Orders').first, then: 0.8);
    await film.settle();
    await film.hold(1.6);
    await film.tap(find.text('Berrybowl Kitchen').first, then: 0.8);
    await film.settle();

    film.say('Beside Pay ₦12,500 is Pay from my wallet. She taps it.');
    await film.hold(2.6);
    await film.tap(find.text('Pay from my wallet'), then: 0.8);
    await film.settle();
    await film.hold(0.8);

    film.say('The sheet shows ₦12,500 from her wallet, arriving at once, no fee.');
    await film.hold(3.2);
    film.say('She taps Pay, then types her PIN on the app’s own keypad.');
    await film.hold(1.0);
    await film.tap(find.text('Pay ₦12,500'), then: 0.8);
    await film.settle();
    await film.hold(0.6);
    for (final d in '1234'.split('')) {
      await film.tap(find.descendant(of: find.byType(PinPadSheet), matching: find.bySemanticsLabel(d)).first, then: 0.35);
    }
    await film.settle();
    await film.hold(0.8);

    film.say('The receipt says Transfer successful. She taps Done.');
    await film.hold(2.6);
    await film.tap(find.text('Done').last, then: 0.8);
    await film.settle();
    film.say('The order now shows ₦12,500 paid, and the Pay buttons are gone.');
    await film.hold(3.2);

    // Later: the rider has it.
    progressed = true;
    now = DateTime.utc(2026, 12, 15, 12, 50);
    film.say('Later, she pulls down on the order to refresh it.');
    await film.hold(1.2);
    await film.drag(find.byType(Scrollable).first, const Offset(0, 330), seconds: 0.9);
    await film.settle();
    await film.hold(1.0);
    film.say('Under Delivery, the steps show the rider has picked it up.');
    await film.hold(3.6);
    await film.finish();
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').single), {
      'lines': [
        {'item_id': 'i1-m', 'quantity': 2},
      ],
      'fulfilment': 'delivery',
      'zone': 'Lekki Phase 1',
      'address': '4 Ladoke Akintola Close',
    });
    expect(api.body(api.sent('POST', '/v1/me/payments').single)['amount_kobo'], 1250000);
  }, skip: !filming);
}
