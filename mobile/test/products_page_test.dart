// Products (as drawn, 9 December 2026): the list in its categories with
// search and filters; Hide or show with a switch on each row and Undo;
// Change a price: pick one, then the sheet with the price now.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show ChatAction;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/price_lists_page.dart' show PriceListsPage;
import 'package:taskiem/chat/bills_page.dart' show BillsPage;
import 'package:taskiem/chat/ratings_page.dart';
import 'package:taskiem/chat/transactions_page.dart' show MoneyTransactionsPage;
import 'package:taskiem/chat/taskiem.dart' show appPageOf;
import 'package:taskiem/chat/products_page.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

Map<String, Object?> _it(String id, String name, int price, {String? cat, int? stock, String unit = '', bool shown = true, bool low = false, String? of, List<String>? own}) => {
  'id': id,
  'name': name,
  'price_kobo': price,
  'available': shown,
  'category': ?cat,
  'stock': stock,
  'unit': unit,
  'low': low,
  'variant_of': ?of,
  if (of == null && id == 'shirt') 'choices': [
    {'name': 'Size', 'values': ['M', 'L', 'XL']},
  ],
  'own_price': ?own,
};

final _items = [
  _it('jollof', 'Jollof Rice', 200000, cat: 'Food', unit: 'plate'),
  _it('fried', 'Fried Rice', 220000, cat: 'Food', unit: 'plate'),
  _it('yam', 'Yam and Egg sauce', 250000, cat: 'Food', unit: 'plate'),
  _it('moi', 'Moi moi', 70000, cat: 'Food', unit: 'wrap', shown: false),
  _it('peanuts', 'Peanuts', 575000, cat: 'Provisions', stock: 4, unit: 'carton', low: true),
  _it('indomie', 'Indomie', 850000, cat: 'Provisions', stock: 46, unit: 'carton'),
  _it('shirt', 'Ankara shirt', 650000, cat: 'Clothes', own: ['size=xl']),
  _it('shirt-m', 'Ankara shirt (M)', 650000, of: 'shirt', stock: 1, unit: 'piece'),
  _it('shirt-l', 'Ankara shirt (L)', 650000, of: 'shirt', stock: 2, unit: 'piece'),
  _it('shirt-xl', 'Ankara shirt (XL)', 750000, of: 'shirt', stock: 1, unit: 'piece'),
];

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump(const Duration(milliseconds: 300));
  }
}

Future<List<String>> _open(WidgetTester t, ProductsDo does, {String? name, String? price, double height = 844, String? shopNote}) async {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chats');
  final sent = <String>[];
  http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
  final chats = ChatsData(
    f.auth(also: (req) async {
      final p = req.url.path;
      if (req.method == 'GET') {
        return switch (p) {
          '/v1/stock' => ok({'keeps_stock': true, 'items': _items}),
          '/v1/storefront/catalogue' => ok({'items': <Object>[], 'synced_at': null, 'error': null}),
          '/v1/price-lists' => ok({
            'lists': [
              {
                'id': 'PL1',
                'name': 'Trade',
                'links': <String>[],
                'items': [
                  {'item_id': 'jollof', 'price_kobo': 180000, 'min_quantity': 1, 'available': true},
                ],
              },
            ],
          }),
          _ => null,
        };
      }
      sent.add('${req.method} $p ${req.body}');
      return ok({'item': _items.first, 'shop_note': ?shopNote});
    }),
    now: () => f.at,
  );
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ProductsPage(auth: chats.auth, does: does, name: name, price: price)));
  await _settle(t);
  return sent;
}

void main() {
  setUpAll(loadFonts);

  testWidgets('the products in their categories, with their prices; filters and search', (t) async {
    await _open(t, ProductsDo.list, height: 1400);
    expect(find.text('Food'), findsOneWidget);
    expect(find.text('Provisions'), findsOneWidget);
    expect(find.text('Jollof Rice'), findsOneWidget);
    expect(find.text('₦2,000'), findsOneWidget);
    // Sizes are not rows of their own: the shirt says how many, from its lowest price.
    expect(find.text('Ankara shirt (M)'), findsNothing);
    expect(find.text('from ₦6,500'), findsOneWidget);
    expect(find.text('4 cartons left'), findsOneWidget);
    expect(find.text('Low'), findsOneWidget);
    expect(find.text('Hidden'), findsOneWidget);
    await looks(t, 'products');

    await t.tap(find.text('Hidden 1'));
    await _settle(t);
    expect(find.text('Moi moi'), findsOneWidget);
    expect(find.text('Jollof Rice'), findsNothing);

    await t.tap(find.text('All'));
    await _settle(t);
    await t.enterText(find.byType(EditableText).first, 'indo');
    await _settle(t);
    expect(find.text('Indomie'), findsOneWidget);
    expect(find.text('Peanuts'), findsNothing);
  });

  testWidgets('hide or show: a switch on each row, saved at once, with Undo', (t) async {
    final sent = await _open(t, ProductsDo.hide, height: 1100);
    expect(find.text('Hide or show'), findsOneWidget);
    expect(find.text('₦700 · hidden'), findsOneWidget);
    await looks(t, 'products-hide');

    final peanuts = find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'Show Peanuts on your page');
    expect(t.widget<TkSwitch>(peanuts).on, isTrue);
    await t.tap(peanuts);
    await _settle(t);
    expect(sent.last, 'PATCH /v1/stock/items/peanuts {"available":false}');
    expect(find.text('Peanuts is hidden from your page'), findsOneWidget);
    expect(t.widget<TkSwitch>(peanuts).on, isFalse);

    await t.tap(find.text('Undo'));
    await _settle(t);
    expect(sent.last, 'PATCH /v1/stock/items/peanuts {"available":true}');
    expect(t.widget<TkSwitch>(peanuts).on, isTrue);
  });

  testWidgets('change a price: pick one, see the price now, the button says the new one', (t) async {
    final sent = await _open(t, ProductsDo.price);
    expect(find.text('Which product? 7 of them'), findsOneWidget);
    await t.tap(find.text('Jollof Rice'));
    await _settle(t);
    expect(find.text('Now'), findsOneWidget);
    expect(find.text('On Trade price list at ₦1,800: not changed'), findsOneWidget);
    expect(find.text('Change the price'), findsOneWidget);

    await t.enterText(find.byType(EditableText).last, '2500');
    await _settle(t);
    expect(find.text('₦500 more than now (25%)'), findsOneWidget);
    expect(find.text('Change to ₦2,500'), findsOneWidget);
    await looks(t, 'products-price');

    await t.tap(find.text('Change to ₦2,500'));
    await _settle(t);
    expect(sent.last, 'PATCH /v1/stock/items/jollof {"price_kobo":250000}');
    expect(find.text('Jollof Rice is now ₦2,500'), findsOneWidget);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a count: more than now is only “counted wrong”; what is spoilt is fewer', (t) async {
    final sent = await _open(t, ProductsDo.count, height: 1600);
    await t.tap(find.text('Peanuts'));
    await _settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^One fewer')));
    await t.pump();
    await t.tap(find.text('Spoilt'));
    await t.pump();
    await t.tap(find.bySemanticsLabel(RegExp('^One more')));
    await t.pump();
    await t.tap(find.bySemanticsLabel(RegExp('^One more')));
    await _settle(t);
    expect(find.text('Spoilt'), findsNothing);
    expect(sent, isEmpty);
  });

  testWidgets('a price saved the shop does not show yet: the toast says so', (t) async {
    const note = 'Saved, but your shop still shows the old price. It will update within 15 minutes.';
    final sent = await _open(t, ProductsDo.price, shopNote: note);
    await t.tap(find.text('Jollof Rice'));
    await _settle(t);
    await t.enterText(find.byType(EditableText).last, '2500');
    await _settle(t);
    await t.tap(find.text('Change to ₦2,500'));
    await _settle(t);
    expect(sent.last, 'PATCH /v1/stock/items/jollof {"price_kobo":250000}');
    expect(find.text(note), findsOneWidget);
    expect(find.text('Jollof Rice is now ₦2,500'), findsNothing);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('Taskiem’s words ("price jollof rice 2500"): the sheet opens filled', (t) async {
    await _open(t, ProductsDo.price, name: 'jollof rice', price: '2500');
    expect(find.text('Change to ₦2,500'), findsOneWidget);
    expect(find.text('Now'), findsOneWidget);
  });

  testWidgets('a name matching several: they are searched for, nothing opened', (t) async {
    await _open(t, ProductsDo.price, name: 'rice');
    expect(find.text('Now'), findsNothing);
    expect(find.text('Jollof Rice'), findsOneWidget);
    expect(find.text('Fried Rice'), findsOneWidget);
    expect(find.text('Peanuts'), findsNothing);
  });

  testWidgets('the actions about products open their pages, not a form of questions', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final chats = ChatsData(
      f.auth(also: (req) async => req.url.path == '/v1/stock' ? http.Response(jsonEncode({'keeps_stock': true, 'items': _items}), 200, headers: {'content-type': 'application/json'}) : null),
      now: () => f.at,
    );
    ChatAction act(String id) => ChatAction(id: id, title: id, line: '', icon: 'products', does: 'changes', opens: 'questions');
    final opened = <String, bool>{};
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => Column(
            children: [
              for (final id in ['products.hide', 'products.prices', 'riders.list'])
                GestureDetector(onTap: () => opened[id] = openActionInApp(context, chats.auth, act(id), values: const {'name': 'peanuts'}), child: Text('go $id')),
            ],
          ),
        ),
      ),
    );
    await t.tap(find.text('go riders.list'));
    expect(opened['riders.list'], isFalse);
    await t.tap(find.text('go products.hide'));
    await _settle(t);
    expect(opened['products.hide'], isTrue);
    expect(find.text('Hide or show'), findsOneWidget);
    // The name Taskiem took is searched for.
    expect(find.text('Peanuts'), findsOneWidget);
    expect(find.text('Indomie'), findsNothing);
    t.state<NavigatorState>(find.byType(Navigator).first).pop();
    await _settle(t);
    await t.tap(find.text('go products.prices'));
    await _settle(t);
    expect(find.byType(PriceListsPage), findsOneWidget);
  });

  testWidgets('a menu row with a page of the app opens it, not its link in words', (t) async {
    final f = Fixture('chats');
    final auth = f.auth();
    var opened = false;
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => GestureDetector(
            onTap: () => opened = openActionInApp(context, auth, ChatAction(id: 'buying.bills', title: 'Your bills', line: '', icon: 'bills', does: 'show', opens: 'page', page: '/bills')),
            child: const Text('go'),
          ),
        ),
      ),
    );
    await t.tap(find.text('go'));
    await _settle(t);
    expect(opened, isTrue);
    expect(find.byType(BillsPage), findsOneWidget);
  });

  testWidgets('Undo after leaving the page: the change is sent, nothing breaks', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.url.path == '/v1/stock') return http.Response(jsonEncode({'keeps_stock': true, 'items': _items}), 200, headers: {'content-type': 'application/json'});
        if (req.method == 'PATCH') {
          sent.add('${req.url.path} ${req.body}');
          return http.Response(jsonEncode({'item': _items.first}), 200, headers: {'content-type': 'application/json'});
        }
        return null;
      }),
      now: () => f.at,
    );
    ChatAction act(String id) => ChatAction(id: id, title: id, line: '', icon: 'products', does: 'changes', opens: 'questions');
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Builder(
          builder: (context) => GestureDetector(
            onTap: () => openActionInApp(context, chats.auth, act('products.hide'), values: const {'do': 'show', 'name': 'moi'}),
            child: const Text('go'),
          ),
        ),
      ),
    );
    await t.tap(find.text('go'));
    await _settle(t);
    // "show moi moi": the hidden ones, and it, at once.
    expect(find.text('₦700 · hidden'), findsOneWidget);
    await t.tap(find.byWidgetPredicate((w) => w is TkSwitch && w.label == 'Show Moi moi on your page'));
    await _settle(t);
    expect(sent.last, '/v1/stock/items/moi {"available":true}');
    t.state<NavigatorState>(find.byType(Navigator).first).pop();
    // The notice stays 3 s (kit/notice.dart): the page gone within them.
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(find.text('Hide or show'), findsNothing);
    await t.tap(find.text('Undo'));
    await _settle(t);
    expect(sent.last, '/v1/stock/items/moi {"available":false}');
    expect(t.takeException(), isNull);
    await t.pump(const Duration(seconds: 6));
  });

  testWidgets('a menu row’s page opens as the app’s own page, by its path', (t) async {
    final f = Fixture('chats');
    final auth = f.auth();
    expect(appPageOf(auth, '/bills'), isA<BillsPage>());
    expect(appPageOf(auth, '/ratings'), isA<RatingsPage>());
    expect(appPageOf(auth, '/money/transactions'), isA<MoneyTransactionsPage>());
    expect(appPageOf(auth, '/no-such-page'), isNull);
  });
}
