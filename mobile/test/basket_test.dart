// Ordering together in the app (docs/spec/people-chatting.md §10.3, §11 A
// and C; people-chatting-5b.md C with C1, C2, C3; "As built: stage 5b,
// ordering together"): the basket's words, what each may do, the shop's
// sizes as lines, "Order together" in the + menu, and the basket's sheet:
// adding your items, closing, placing with who pays, sending share cards.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/basket.dart';
import 'package:taskiem/chat/people_cards.dart' show PeopleShare, showPeopleShareMenu;
import 'package:taskiem/chat/words.dart' show CardTone;
import 'package:taskiem/kit/mobile.dart' show TkRoundTick, TkRoute;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, drain, phone, press, settle;
import 'support.dart' show loadFonts, snap;

Map<String, dynamic> line(String id, String item, String name, int q, int price) => {
  'id': id, 'item_id': item, 'name': name, 'quantity': q, 'price_kobo': price, 'added_price_kobo': price, 'price_changed': false,
  'line_kobo': q * price, 'available': true,
};

Map<String, dynamic> basketJson({String state = 'open', bool youHold = true, bool each = false, bool mine = true, String? payment, Map<String, dynamic>? order, bool shares = false}) {
  Map<String, dynamic>? share(int items) => shares ? {'items_kobo': items, 'delivery_kobo': 0, 'amount_kobo': items, 'paid': false, 'refund_due': false, 'card_sent': false} : null;
  return {
    'id': 'b1', 'business_id': 'biz', 'business': 'Mama’s Kitchen', 'you_id': 'ada',
    'members': [
      {'person_id': 'ada', 'name': 'You', 'you': true},
      {'person_id': 'bola', 'name': 'Bola Ade', 'you': false},
      {'person_id': 'chidi', 'name': 'Chidi Eze', 'you': false},
    ],
    'where': 'group', 'group_id': 'g1', 'state': state,
    'starter_id': 'ada', 'holder_id': youHold ? 'ada' : 'bola', 'holder': youHold ? 'You' : 'Bola Ade', 'you_hold': youHold, 'holder_gone': false,
    'shop': {'open': true, 'pickup': true, 'delivery': false, 'zones': <Object>[], 'payment': each ? 'at_order' : 'none', 'each_offered': each},
    'people': [
      if (mine) {'person_id': 'ada', 'name': 'You', 'you': true, 'items_kobo': 450000, 'lines': [line('l1', '1', 'Jollof rice', 1, 450000)], 'share': ?share(450000)},
      {'person_id': 'bola', 'name': 'Bola Ade', 'you': false, 'items_kobo': 300000, 'lines': [line('l2', '2', 'Chapman', 2, 150000)], 'share': ?share(300000)},
    ],
    'items_kobo': mine ? 750000 : 300000, 'delivery_kobo': 0, 'total_kobo': mine ? 750000 : 300000, 'problems': <Object>[],
    'payment': ?payment, 'order': ?order, if (state == 'placed') 'placed_by': 'ada', 'created_at': '2026-11-18T10:00:00Z',
  };
}

Basket basket({String state = 'open', bool youHold = true, bool each = false, String? payment, Map<String, dynamic>? order, bool shares = false}) =>
    Basket.fromJson(basketJson(state: state, youHold: youHold, each: each, payment: payment, order: order, shares: shares));

final placedOrder = {
  'reference': 'MA-1', 'status': 'awaiting_payment', 'line': 'Waiting for payment', 'total_kobo': 750000, 'paid_kobo': 0, 'left_kobo': 750000,
  'payment_state': 'unpaid', 'payable_now': true,
};

void main() {
  setUpAll(loadFonts);

  test('the words: state, holder, share, who pays', () {
    expect(basketStateWords(basket()), ('Open: add what you want', CardTone.lime));
    expect(basketStateWords(basket(state: 'closed')).$2, CardTone.warn);
    expect(basketStateWords(basket(state: 'placed', order: placedOrder)).$1, 'Waiting for payment');
    expect(basketHolderWords(basket()), contains('You hold this basket'));
    expect(basketHolderWords(basket(youHold: false)), 'Bola Ade holds this basket: they close it and place the order.');
    expect(basketHolderWords(basket(state: 'placed', order: placedOrder)), '');
    expect(basketShareWords(BasketShare.fromJson({'items_kobo': 300000, 'delivery_kobo': 33333, 'amount_kobo': 333333, 'paid': false, 'refund_due': false, 'card_sent': false})),
        '₦3,333.33: items ₦3,000 and delivery ₦333.33');
    expect(basketPayNote(false, 'Mama’s Kitchen'), contains('can’t take each person’s share in the app, so you pay for everyone'));
    expect(basketPayNote(true, 'Mama’s Kitchen'), contains('equal part of the delivery'));
    expect(basketPayNote(true, 'Mama’s Kitchen', 'at_order'), contains('24 hours to pay once you place it'));
    expect(basketPayNote(true, 'Mama’s Kitchen', 'after_accept'), contains('Once Mama’s Kitchen accepts, you all have 24 hours to pay'));
  });

  test('until when the shares are paid', () {
    final at = DateTime(2026, 11, 18, 10);
    Basket placed(Map<String, dynamic> o, [String payment = 'each']) => basket(state: 'placed', payment: payment, order: {...placedOrder, ...o}, shares: true);
    final by = DateTime(2026, 11, 19, 9, 30).toUtc().toIso8601String();
    expect(basketSharesBy(placed({'pay_by': by}), at), startsWith('Pay your shares by 09:30 tomorrow.'));
    expect(basketSharesBy(placed({'status': 'received'}), at), contains('once Mama’s Kitchen accepts, you all have 24 hours'));
    expect(basketSharesBy(placed({'status': 'paid', 'left_kobo': 0}), at), '');
    expect(basketSharesBy(placed({'pay_by': by}, 'all'), at), '');
  });

  testWidgets('delivery: the default saved address is offered, and placed with', (t) async {
    phone(t);
    final api = Api();
    final b = basketJson(state: 'closed')..['fulfilment'] = 'delivery';
    (b['shop'] as Map)['delivery'] = true;
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    api.routes['GET /v1/me/addresses'] = (_) => {
      'addresses': [
        for (final (id, label, line) in [('a1', 'Work', '4 Broad Street'), ('a2', 'Home', '7 Allen Avenue')])
          {'id': id, 'label': label, 'line': line, 'area': 'Ikeja', 'landmark': '', 'default': id == 'a2', 'created_at': '2026-11-18T10:00:00Z', 'updated_at': '2026-11-18T10:00:00Z'},
      ],
    };
    api.routes['POST /v1/me/baskets/b1/place'] = (_) => {'basket': b, 'order': {'reference': 'MA-1'}};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    await press(t, find.text('Place the order'));
    expect(find.text('7 Allen Avenue, Ikeja'), findsOneWidget);
    await press(t, find.text('Change'));
    await press(t, find.text('Work'));
    expect(find.text('4 Broad Street, Ikeja'), findsOneWidget);
    await press(t, find.text('Place the order').last);
    expect(api.body(api.sent('POST', '/v1/me/baskets/b1/place').single), {'payment': 'all', 'address_id': 'a1', 'note': '', 'total_kobo': 750000});
    await drain(t);
  });

  test('what each may do (C1, C2)', () {
    final open = BasketCan(basket());
    expect((open.addMine, open.close, open.holder, open.place), (true, true, true, false));
    final member = BasketCan(basket(youHold: false));
    expect((member.addMine, member.close, member.holder), (true, false, false));
    final closed = BasketCan(basket(state: 'closed'));
    expect((closed.place, closed.reopen, closed.addMine), (true, true, false));
    final each = BasketCan(basket(state: 'placed', payment: 'each', order: placedOrder, shares: true));
    expect((each.payMine, each.payOrder, each.shareCards), (true, false, false));
    expect(each.payFor.map((p) => p.personId), ['bola']);
    final all = BasketCan(basket(state: 'placed', payment: 'all', order: placedOrder, shares: true));
    expect((all.payOrder, all.shareCards, all.payMine), (true, true, false));
  });

  test('the placer by their own id; hand on to any member; a refund due is not paid again (review fixes 4, 5)', () {
    // Ada placed it with no items of her own: still the placer.
    final j = basketJson(state: 'placed', payment: 'each', order: placedOrder, shares: true, mine: false);
    (j['people'] as List).add({'person_id': 'ada', 'name': 'You', 'you': true, 'items_kobo': 0, 'lines': <Object>[],
      'share': {'items_kobo': 0, 'delivery_kobo': 0, 'amount_kobo': 0, 'paid': false, 'refund_due': false, 'card_sent': false}});
    final placer = BasketCan(Basket.fromJson(j));
    expect(placer.payMine, false);
    expect(placer.payFor.map((p) => p.personId), ['bola']);
    ((j['people'] as List)[0] as Map)['share'] = {'items_kobo': 300000, 'delivery_kobo': 0, 'amount_kobo': 300000, 'paid': false, 'refund_due': true, 'card_sent': false};
    expect(BasketCan(Basket.fromJson(j)).payFor, isEmpty);
    // Hand on to anyone in the group, items or not; take over a stuck basket.
    expect(BasketCan(basket()).handTo.map((m) => m.personId), ['bola', 'chidi']);
    final stuck = basketJson(state: 'placing', youHold: false)..['holder_gone'] = true;
    expect(BasketCan(Basket.fromJson(stuck)).takeOver, true);
  });

  test('a shop’s sizes are lines of their own', () {
    final picks = basketPicks([
      ShopItem.fromJson({'id': '1', 'name': 'Jollof rice', 'price_kobo': 450000, 'available': true}),
      ShopItem.fromJson({
        'id': '9', 'name': 'Shirt', 'price_kobo': 800000, 'available': true,
        'sizes': [
          {'id': '9a', 'variant': {'colour': 'Red', 'size': '42'}, 'available': true},
          {'id': '9b', 'variant': {'colour': 'Blue'}, 'price_kobo': 900000, 'available': false},
        ],
      }),
    ]);
    expect(picks.map((p) => (p.id, p.name, p.price, p.available)), [
      ('1', 'Jollof rice', 450000, true),
      ('9a', 'Shirt (Red, 42)', 800000, true),
      ('9b', 'Shirt (Blue)', 900000, false),
    ]);
  });

  testWidgets('“Order together” is in the + menu only where it may be', (t) async {
    phone(t);
    PeopleShare? got;
    var together = true;
    await t.pumpWidget(TaskiemApp(
      mode: TkMode.light,
      home: Builder(builder: (c) => GestureDetector(onTap: () async => got = await showPeopleShareMenu(c, together: together), child: const Text('Open'))),
    ));
    await press(t, find.text('Open'));
    expect(find.text('Order together'), findsOneWidget);
    await press(t, find.text('Order together'));
    expect(got, PeopleShare.together);
    together = false;
    await press(t, find.text('Open'));
    expect(find.text('Order together'), findsNothing);
    expect(find.text('Your share'), findsOneWidget);
  });

  testWidgets('the basket: add my items, close, place paying all, send share cards', (t) async {
    phone(t);
    final api = Api();
    var b = basketJson(mine: false);
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    api.routes['GET /v1/me/baskets/b1/shop'] = (_) => {
      'open': true, 'payment': 'none', 'pickup': true, 'delivery': false, 'zones': <Object>[],
      'items': [
        {'id': '1', 'name': 'Jollof rice', 'price_kobo': 450000, 'available': true},
        {'id': '2', 'name': 'Chapman', 'price_kobo': 150000, 'available': true},
      ],
    };
    api.routes['PUT /v1/me/baskets/b1/mine'] = (_) => b = basketJson();
    api.routes['POST /v1/me/baskets/b1/close'] = (_) => b = basketJson(state: 'closed');
    api.routes['POST /v1/me/baskets/b1/place'] = (_) =>
        {'basket': b = basketJson(state: 'placed', payment: 'all', order: placedOrder, shares: true), 'order': {'reference': 'MA-1'}};
    api.routes['POST /v1/me/baskets/b1/share-cards'] = (r) => api.body(r)['pay_to'] == null
        ? answer({'error': 'Add the bank account to be paid to (pay_to), or save yours first.'}, 400)
        : {'sent': ['bola'], 'failed': <Object>[], 'basket': b};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.text('Order together'), findsOneWidget);
    expect(find.text('Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Bola Ade'), findsWidgets);
    expect(find.textContaining('2 × Chapman'), findsOneWidget);

    // Add my items: one Jollof rice.
    await press(t, find.text('Add my items'));
    expect(find.text('Jollof rice'), findsOneWidget);
    await press(t, find.bySemanticsLabel('One more Jollof rice'));
    phone(t, 844);
    await looks(t, 'basket-my-items');
    phone(t);
    await settle(t);
    await press(t, find.text('Put my 1 in the basket'));
    expect(api.body(api.sent('PUT', '/v1/me/baskets/b1/mine').single), {
      'lines': [
        {'item_id': '1', 'quantity': 1},
      ],
    });
    expect(find.text('Close the basket'), findsOneWidget);

    // Closed, then placed: the business takes no payment in the app.
    await press(t, find.text('Close the basket'));
    await press(t, find.text('Place the order'));
    expect(find.textContaining('can’t take each person’s share in the app, so you pay for everyone'), findsOneWidget);
    expect(find.text('Each pays their share'), findsNothing);
    await press(t, find.text('Place the order').last);
    expect(api.body(api.sent('POST', '/v1/me/baskets/b1/place').single), containsPair('payment', 'all'));
    expect(api.body(api.sent('POST', '/v1/me/baskets/b1/place').single), containsPair('total_kobo', 750000));
    expect(find.text('Order MA-1'), findsOneWidget);
    phone(t, 1300);
    await looks(t, 'basket-placed');
    phone(t);
    await settle(t);

    // Share cards: no saved account, so it is asked for once.
    await press(t, find.text('Send each their share'));
    expect(find.text('Account number'), findsOneWidget);
    expect(find.text('Where should they pay you back?'), findsOneWidget);
    phone(t, 860);
    await looks(t, 'basket-pay-back');
    phone(t);
    await settle(t);
    await t.enterText(find.byType(EditableText).at(0), 'GTBank');
    await t.enterText(find.byType(EditableText).at(1), '0123456789');
    await t.enterText(find.byType(EditableText).at(2), 'Ada Obi');
    await press(t, find.text('Send each their share').last);
    final sent = api.sent('POST', '/v1/me/baskets/b1/share-cards');
    expect(api.body(sent.last)['pay_to'], {'bank': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Obi'});
    await drain(t);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('pickup from a shop with two pickup places: Pick up from, chosen and saved; asked for until then (${mode.name})', (t) async {
      phone(t, 1400);
      final api = Api();
      Map<String, dynamic> withShops(String? chosen) {
        final j = basketJson();
        j['fulfilment'] = 'pickup';
        (j['shop'] as Map)['pickup_places'] = [
          {'id': 'p1', 'name': 'Lekki shop', 'address': '4 Admiralty Way'},
          {'id': 'p2', 'name': 'Ikeja branch', 'address': '12 Allen Avenue'},
        ];
        if (chosen != null) j['pickup_place_id'] = chosen;
        j['problems'] = [if (chosen == null) 'Choose where you\'ll pick it up.'];
        return j;
      }

      var b = withShops(null);
      api.routes['GET /v1/me/baskets/b1'] = (_) => b;
      api.routes['PUT /v1/me/baskets/b1'] = (r) => b = withShops(api.body(r)['pickup_place_id'] as String?);
      await t.pumpWidget(TaskiemApp(mode: mode, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
      await settle(t);
      expect(find.text('Choose where you\'ll pick it up.'), findsOneWidget);
      await t.scrollUntilVisible(find.text('Pick up from'), 200, scrollable: find.byType(Scrollable).last);
      await settle(t);
      expect(find.text('Pick up from'), findsOneWidget);
      expect(find.text('4 Admiralty Way'), findsOneWidget);
      await snap(t, 'basket-pickup-${mode.name}');
      if (mode == TkMode.light) await looks(t, 'basket');
      await press(t, find.text('Ikeja branch'));
      expect(api.body(api.sent('PUT', '/v1/me/baskets/b1').single), {'fulfilment': 'pickup', 'pickup_place_id': 'p2'});
      expect(find.text('Choose where you\'ll pick it up.'), findsNothing);
      bool ticked(String id) => t.widget<TkRoundTick>(find.descendant(of: find.byKey(ValueKey('pickup $id')), matching: find.byType(TkRoundTick))).on;
      expect((ticked('p1'), ticked('p2')), (false, true));
      await drain(t);
    });
  }

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('delivery: the switch asks the area first, the area row with its fee, the address in its sheet when placing (${mode.name})', (t) async {
      phone(t, 1400);
      final api = Api();
      Map<String, dynamic> withWay(String? f, String? zone, {String state = 'closed'}) {
        final j = basketJson(state: state);
        (j['shop'] as Map)
          ..['delivery'] = true
          ..['zones'] = [
            {'name': 'Yaba', 'fee_kobo': 150000},
            {'name': 'Lekki', 'fee_kobo': 300000},
          ];
        if (f != null) j['fulfilment'] = f;
        if (zone != null) j['zone'] = zone;
        if (zone == 'Yaba') {
          j['delivery_kobo'] = 150000;
          j['total_kobo'] = 900000;
        }
        return j;
      }

      var b = withWay('pickup', null);
      api.routes['GET /v1/me/baskets/b1'] = (_) => b;
      api.routes['PUT /v1/me/baskets/b1'] = (r) => b = withWay(api.body(r)['fulfilment'] as String?, api.body(r)['zone'] as String?);
      api.routes['POST /v1/me/baskets/b1/place'] = (_) => {'basket': b, 'order': {'reference': 'MA-1'}};
      await t.pumpWidget(TaskiemApp(mode: mode, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
      await settle(t);
      await t.scrollUntilVisible(find.text('Delivery'), 200, scrollable: find.byType(Scrollable).last);
      await settle(t);
      // Delivery: nothing sent until its area is chosen.
      await press(t, find.text('Delivery'));
      expect(find.text('Where should Mama’s Kitchen deliver?'), findsOneWidget);
      expect(find.text('₦1,500'), findsOneWidget);
      await snap(t, 'basket-areas-${mode.name}');
      expect(api.sent('PUT', '/v1/me/baskets/b1'), isEmpty);
      await press(t, find.text('Yaba'));
      expect(api.body(api.sent('PUT', '/v1/me/baskets/b1').single), {'fulfilment': 'delivery', 'zone': 'Yaba'});
      expect(find.text('Delivery area · shared equally'), findsOneWidget);
      await snap(t, 'basket-delivery-${mode.name}');
      if (mode == TkMode.light) await looks(t, 'basket-closed');
      // Placing: the address typed in its sheet, sent as before.
      await t.scrollUntilVisible(find.text('Place the order'), -200, scrollable: find.byType(Scrollable).last);
      await press(t, find.text('Place the order'));
      expect(find.text('Add your delivery address'), findsOneWidget);
      expect(find.text('Delivery to Yaba'), findsOneWidget);
      await press(t, find.text('Place the order').last);
      expect(find.text('Write the address to deliver to.'), findsOneWidget);
      await press(t, find.text('Add your delivery address'));
      Finder box(String label) => find.descendant(of: find.ancestor(of: find.text(label), matching: find.byType(TkKitField)), matching: find.byType(EditableText));
      await t.enterText(box('Address'), '7 Allen Avenue, Ikeja');
      await t.enterText(box('Landmark (optional)'), 'Blue gate');
      await settle(t);
      await press(t, find.text('Use this address'));
      expect(find.text('7 Allen Avenue, Ikeja'), findsOneWidget);
      await snap(t, 'basket-place-${mode.name}');
      if (mode == TkMode.light) {
        phone(t, 960);
        await looks(t, 'basket-place');
        phone(t, 1400);
        await settle(t);
      }
      await press(t, find.text('Place the order').last);
      expect(api.body(api.sent('POST', '/v1/me/baskets/b1/place').single),
          {'payment': 'all', 'address': '7 Allen Avenue, Ikeja', 'landmark': 'Blue gate', 'note': '', 'total_kobo': 900000});
      await drain(t);
    });
  }

  testWidgets('the total and what is wrong stay by the button; prices changed: read again, and the new total sent', (t) async {
    phone(t, 700);
    final api = Api();
    var b = basketJson(state: 'closed');
    var refused = false;
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    api.routes['POST /v1/me/baskets/b1/place'] = (_) {
      if (refused) return {'basket': b = basketJson(state: 'placed', payment: 'all', order: placedOrder, shares: true), 'order': {'reference': 'MA-1'}};
      refused = true;
      b = basketJson(state: 'closed')
        ..['items_kobo'] = 800000
        ..['total_kobo'] = 800000;
      return answer({'error': 'Prices have changed since you looked. Check the total and place it again.'}, 409);
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    await press(t, find.text('Place the order'));
    await press(t, find.text('Place the order').last);
    expect(find.textContaining('Prices have changed').hitTestable(), findsOneWidget);
    expect(find.text('₦8,000').hitTestable(), findsWidgets);
    await press(t, find.text('Place the order').last);
    expect([for (final r in api.sent('POST', '/v1/me/baskets/b1/place')) api.body(r)['total_kobo']], [750000, 800000]);
    expect(find.text('Order MA-1'), findsOneWidget);
    await drain(t);
  });

  testWidgets('Back pressed as the order is placed: the basket stays open', (t) async {
    phone(t);
    final api = Api();
    var b = basketJson(state: 'closed');
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    api.routes['POST /v1/me/baskets/b1/place'] = (_) => {'basket': b = basketJson(state: 'placed', payment: 'all', order: placedOrder, shares: true), 'order': {'reference': 'MA-1'}};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(builder: (c) => GestureDetector(onTap: () => Navigator.of(c).push(TkRoute<void>(pageBuilder: (_, _, _) => BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1)))), child: const Text('Open'))),
      ),
    );
    await press(t, find.text('Open'));
    await press(t, find.text('Place the order'));
    await t.tap(find.text('Place the order').last);
    Navigator.of(t.element(find.text('Place the order').last)).pop();
    await settle(t);
    await settle(t);
    expect(api.sent('POST', '/v1/me/baskets/b1/place'), hasLength(1));
    expect(find.byType(BasketScreen), findsOneWidget);
    await drain(t);
  });

  testWidgets('one pickup place, or delivery: no Pick up from', (t) async {
    phone(t, 1400);
    final api = Api();
    api.routes['GET /v1/me/baskets/b1'] = (_) => basketJson()..['fulfilment'] = 'pickup';
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.text('Pick up from'), findsNothing);
    expect(find.text('You pick it up from Mama’s Kitchen.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('each pays: my share on the green, another’s under their name; what changed said', (t) async {
    phone(t, 1300);
    final api = Api();
    final b = basketJson(state: 'placed', payment: 'each', order: {...placedOrder, 'payment_state': 'part_paid', 'line': 'Part paid', 'paid_kobo': 450000, 'left_kobo': 300000}, shares: true);
    final people = b['people'] as List;
    ((people[1] as Map)['lines'] as List)[0] = {...(((people[1] as Map)['lines'] as List)[0] as Map).cast<String, dynamic>(), 'price_changed': true, 'added_price_kobo': 140000};
    ((people[0] as Map)['share'] as Map)['paid'] = true;
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.textContaining('(was ₦2,800)'), findsOneWidget);
    expect(find.text('Pay Bola Ade’s share'), findsOneWidget);
    expect(find.text('Pay my share'), findsNothing, reason: 'paid');
    await looks(t, 'basket-each-pays');
    await drain(t);
  });

  testWidgets('nothing in it; the holder gone: anyone may take it over', (t) async {
    phone(t, 860);
    final api = Api();
    var b = basketJson(youHold: false)
      ..['people'] = <Object>[]
      ..['items_kobo'] = 0
      ..['total_kobo'] = 0;
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.text('Nothing in it yet'), findsOneWidget);
    await looks(t, 'basket-empty');
    b = basketJson(youHold: false)..['holder_gone'] = true;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(key: const ValueKey('gone'), auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.text('Take it over'), findsOneWidget);
    expect(find.text('Change my items'), findsOneWidget);
    await looks(t, 'basket-holder-gone');
    await drain(t);
  });

  testWidgets('sold out, or gone from their shop, since you added it: it can be taken out, and the rest saved', (t) async {
    phone(t, 1300);
    final api = Api();
    final b = basketJson();
    (((b['people'] as List)[0] as Map)['lines'] as List<Map<String, dynamic>>).addAll([
      {...line('l8', '8', 'Moi moi', 1, 60000), 'available': false},
      {...line('l9', '9', 'Suya', 2, 200000), 'available': false},
    ]);
    api.routes['GET /v1/me/baskets/b1'] = (_) => b;
    api.routes['GET /v1/me/baskets/b1/shop'] = (_) => {
      'open': true, 'payment': 'none', 'pickup': true, 'delivery': false, 'zones': <Object>[],
      'items': [
        {'id': '1', 'name': 'Jollof rice', 'price_kobo': 450000, 'available': true},
        {'id': '9', 'name': 'Suya', 'price_kobo': 200000, 'available': false},
      ],
    };
    api.routes['PUT /v1/me/baskets/b1/mine'] = (_) => basketJson();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    await press(t, find.text('Change my items'));
    expect(find.text('Moi moi'), findsOneWidget);
    expect(find.text('Not in their shop now'), findsOneWidget);
    await snap(t, 'basket-take-out');
    await press(t, find.text('Take my 2 out'));
    await press(t, find.text('Take it out'));
    expect(find.text('Moi moi'), findsNothing);
    await press(t, find.text('Put my 1 in the basket'));
    expect(api.body(api.sent('PUT', '/v1/me/baskets/b1/mine').single), {
      'lines': [
        {'item_id': '1', 'quantity': 1},
      ],
    });
    await drain(t);
  });

  testWidgets('the holder takes out what somebody else put in, asked first; anyone else cannot', (t) async {
    phone(t, 1300);
    final api = Api();
    api.routes['GET /v1/me/baskets/b1'] = (_) => basketJson();
    api.routes['DELETE /v1/me/baskets/b1/lines/l2'] = (_) => basketJson(youHold: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.text('Take out Jollof rice'), findsNothing, reason: 'your own: in your items');
    await press(t, find.text('Take out Chapman'));
    expect(find.text('Take out 2 × Chapman?'), findsOneWidget);
    await press(t, find.text('Keep it'));
    expect(api.sent('DELETE', '/v1/me/baskets/b1/lines/l2'), isEmpty);
    await press(t, find.text('Take out Chapman'));
    await press(t, find.text('Take it out'));
    expect(api.sent('DELETE', '/v1/me/baskets/b1/lines/l2'), hasLength(1));
    await settle(t);
    expect(find.text('Take out Chapman'), findsNothing, reason: 'not the holder');
    await drain(t);
  });

  testWidgets('handing it on, and cancelling it, are asked first', (t) async {
    phone(t, 1300);
    final api = Api();
    api.routes['GET /v1/me/baskets/b1'] = (_) => basketJson();
    api.routes['POST /v1/me/baskets/b1/cancel'] = (_) => basketJson(state: 'cancelled');
    api.routes['PUT /v1/me/baskets/b1/holder'] = (_) => basketJson(youHold: false);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    await press(t, find.text('Cancel the basket'));
    expect(find.text('Cancel this basket?'), findsOneWidget);
    await snap(t, 'basket-cancel-sure');
    await press(t, find.text('Keep it'));
    expect(api.sent('POST', '/v1/me/baskets/b1/cancel'), isEmpty);
    await press(t, find.text('Bola Ade').last);
    expect(find.text('Hand the basket to Bola Ade?'), findsOneWidget);
    expect(api.sent('PUT', '/v1/me/baskets/b1/holder'), isEmpty);
    await press(t, find.text('Hand it on'));
    expect(api.body(api.sent('PUT', '/v1/me/baskets/b1/holder').single), {'person_id': 'bola'});
    await drain(t);
  });

  testWidgets('a basket that cannot be read says so, and is read again', (t) async {
    phone(t, 860);
    final api = Api();
    var ok = false;
    api.routes['GET /v1/me/baskets/b1'] = (_) => ok ? basketJson() : answer({'error': 'Something went wrong. Try again.'}, 500);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BasketScreen(auth: api.auth(), id: 'b1', every: const Duration(hours: 1))));
    await settle(t);
    expect(find.text('Couldn’t load this basket'), findsOneWidget);
    ok = true;
    await press(t, find.text('Try again'));
    expect(find.text('Who wants what'), findsOneWidget);
    await drain(t);
  });
}
