// A storefront's other pages and their items (shopping plan P7; web
// FrontItems.tsx, OptionsEditor.tsx): the pages with a list, a Food menu's
// items with whether each shows, Notes on items saved at once, and an
// item's groups of choices sent as the API takes them.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/front_items_page.dart';
import 'package:taskiem/chat/product_form.dart' show ProductPhotos;
import 'package:taskiem/kit/mobile.dart' show TkFormSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'support.dart';

const _menu = {
  'id': 'F2',
  'name': 'Mama’s kitchen',
  'kind': 'food',
  'slug': 'kitchen',
  'enabled': true,
  'position': 1,
  'settings': {'notes': false},
  'table_id': 'T2',
  'items': 3,
};

void main() {
  setUpAll(loadFonts);

  test('groups as the API takes them, and what is wrong with them', () {
    final g = OptionGroupForm.of([
      {
        'name': 'Extras',
        'any': true,
        'most': 2,
        'choices': [
          {'name': 'Egg', 'price_kobo': 30000},
          {'name': 'Plantain', 'price_kobo': 50000},
          {'name': 'Coleslaw'},
        ],
      },
    ]);
    expect(g.single.pick, OptionPick.most);
    expect(g.single.choices[1].price.text, '500');
    expect(optionsProblem(g), isNull);
    expect(optionsRequest(g), [
      {
        'name': 'Extras',
        'any': true,
        'most': 2,
        'choices': [
          {'name': 'Egg', 'price_kobo': 30000},
          {'name': 'Plantain', 'price_kobo': 50000},
          {'name': 'Coleslaw'},
        ],
      },
    ]);
    g.single.most = 3;
    expect(optionsProblem(g), 'Say how many of Extras a customer may choose: 1 to 2.');
    g.single.choices[2].name.text = 'egg';
    expect(optionsProblem(g), 'egg is in Extras twice.');
    expect(optionsProblem([OptionGroupForm()]), 'Give each group of choices a name, such as Size or Extras.');
    expect(frontNotesOn({'kind': 'food', 'settings': null}), isTrue);
    expect(frontNotesOn({'kind': 'shop', 'settings': null}), isFalse);
    expect(
      frontItemLine({
        'price_kobo': 250000,
        'options': [{}, {}],
      }),
      '₦2,500 · 2 groups of choices',
    );
  });

  /// The stand-in server's answers; what is sent goes in [sent].
  Auth serve(List<String> sent) {
    final f = Fixture('chats');
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          final p = req.url.path;
          if (req.method == 'GET') {
            return switch (p) {
              '/v1/storefront/fronts' => ok({
                'kinds': [
                  {'name': 'food', 'title': 'Food menu', 'line': ''},
                  {'name': 'shop', 'title': 'Shop', 'line': ''},
                ],
                'fronts': [
                  {'id': 'F1', 'name': 'Home', 'kind': 'shop', 'slug': '', 'enabled': true, 'position': 0, 'settings': null, 'table_id': 'T1', 'items': 12},
                  _menu,
                  {
                    'id': 'F3',
                    'name': 'Snacks',
                    'kind': 'shop',
                    'slug': 'snacks',
                    'enabled': false,
                    'position': 2,
                    'settings': null,
                    'table_id': 'T3',
                    'items': 1,
                  },
                ],
              }),
              '/v1/storefront/fronts/F2/items' => ok({
                'table_id': 'T2',
                'takes': {'price': true, 'description': true, 'category': true, 'available': true, 'photo': true, 'options': true},
                'items': [
                  {
                    'id': '1',
                    'name': 'Jollof rice',
                    'price_kobo': 250000,
                    'category': 'Rice',
                    'available': true,
                    'options': [
                      {
                        'name': 'Extras',
                        'any': true,
                        'most': 2,
                        'choices': [
                          {'name': 'Egg', 'price_kobo': 30000},
                          {'name': 'Plantain', 'price_kobo': 50000},
                          {'name': 'Coleslaw', 'price_kobo': 0},
                        ],
                      },
                    ],
                  },
                  {'id': '2', 'name': 'Fried rice', 'price_kobo': 280000, 'category': 'Rice', 'available': true},
                  {'id': '3', 'name': 'Pepper soup', 'price_kobo': 350000, 'category': 'Soups', 'available': false},
                ],
              }),
              _ => null,
            };
          }
          sent.add('${req.method} $p ${req.body}');
          return ok({'id': '1'});
        },
      ),
      now: () => f.at,
    );
    return chats.auth;
  }

  Future<List<String>> open(WidgetTester t) async {
    t.view.physicalSize = const Size(390, 1600);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final sent = <String>[];
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: FrontsPage(auth: serve(sent))));
    await settle(t);
    return sent;
  }

  testWidgets('the pages with a list; a menu’s items; notes on items', (t) async {
    final sent = await open(t);
    expect(find.text('Home'), findsNothing);
    expect(find.text('Food menu · 3 items'), findsOneWidget);
    expect(find.text('Shop · 1 item · Off'), findsOneWidget);
    await looks(t, 'fronts');
    await t.tap(find.text('Mama’s kitchen'));
    await settle(t);
    expect(find.text('₦2,500 · 1 group of choices'), findsOneWidget);
    expect(find.text('Soups'), findsOneWidget);
    await looks(t, 'front-items');
    await t.tap(find.bySemanticsLabel('Notes on items'));
    await settle(t);
    expect(sent.single, 'PATCH /v1/storefront/fronts/F2 {"settings":{"notes":true}}');
    sent.clear();
    expect(t.getSemantics(find.bySemanticsLabel('Show Pepper soup on the page')).label, 'Show Pepper soup on the page', reason: 'the switch apart from its row, for a screen reader');
    await t.tap(find.bySemanticsLabel('Show Pepper soup on the page'));
    await settle(t);
    expect(sent.single, 'PATCH /v1/storefront/fronts/F2/items/3 {"available":true}');
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('review fixes: the home page’s notes; Undo after leaving; an item’s photos', (t) async {
    final sent = await open(t);
    // The shop's own page: Notes on items, off until turned on.
    expect(find.text('Your shop’s own page'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Notes on items on your shop’s own page'));
    await settle(t);
    expect(sent.single, 'PATCH /v1/storefront/fronts/F1 {"settings":{"notes":true}}');
    sent.clear();
    // Hidden, then the page left: Undo still puts it back.
    await t.tap(find.text('Mama’s kitchen'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Show Jollof rice on the page'));
    await settle(t);
    expect(sent.single, 'PATCH /v1/storefront/fronts/F2/items/1 {"available":false}');
    sent.clear();
    await t.tap(find.bySemanticsLabel('Back to Other pages'));
    await settle(t);
    await t.tap(find.text('Undo'));
    await settle(t);
    expect(sent.single, 'PATCH /v1/storefront/fronts/F2/items/1 {"available":true}');
    expect(t.takeException(), isNull);
    // An item's photos: on its page, as a product's.
    await t.tap(find.text('Mama’s kitchen'));
    await settle(t);
    await t.tap(find.text('Jollof rice'));
    await settle(t);
    expect(find.byType(ProductPhotos), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('an item’s choices changed: up to two of the extras, a size added', (t) async {
    final sent = await open(t);
    await t.tap(find.text('Mama’s kitchen'));
    await settle(t);
    await t.tap(find.text('Jollof rice'));
    await settle(t);
    expect(find.textContaining('Choose up to 2 · '), findsOneWidget);
    await looks(t, 'front-item');
    await t.ensureVisible(find.bySemanticsLabel('Change Extras'));
    await t.tap(find.bySemanticsLabel('Change Extras'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Remove Coleslaw from Extras'));
    await t.pump();
    // Two choices left: up to two would be all, so it is said.
    await t.tap(find.text('Done'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(find.text('Say how many of Extras a customer may choose: 1 to 1.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Change Extras'));
    await settle(t);
    await t.tap(find.text('Any number, or none'));
    await settle(t);
    await t.tap(find.text('Done'));
    await settle(t);
    await t.tap(find.text('Add another group'));
    await settle(t);
    final boxes = find.descendant(of: find.byType(TkFormSheet), matching: find.byType(EditableText));
    // The new group: its name, then two choices (name, adds) each.
    await t.enterText(boxes.at(0), 'Size');
    await t.enterText(boxes.at(1), 'Regular');
    await t.enterText(boxes.at(3), 'Large');
    await t.enterText(boxes.at(4), '1,000');
    await t.pump();
    await t.tap(find.text('Done'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(
      sent.single,
      'PATCH /v1/storefront/fronts/F2/items/1 {"options":[{"name":"Extras","any":true,"choices":[{"name":"Egg","price_kobo":30000},{"name":"Plantain","price_kobo":50000}]},'
      '{"name":"Size","choices":[{"name":"Regular"},{"name":"Large","price_kobo":100000}]}]}',
    );
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('each page labelled and big enough to press', (t) async {
    await open(t);
    await expectPressable(t);
    await t.tap(find.text('Mama’s kitchen'));
    await settle(t);
    await expectPressable(t);
    await t.tap(find.text('Jollof rice'));
    await settle(t);
    await expectPressable(t);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a menu and an item with large text', (t) async {
    final auth = serve([]);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: FrontItemsPage(auth: auth, front: _menu)), drive: settle);
    await t.tap(find.text('Jollof rice'));
    await settle(t);
    await expectPressable(t);
    await t.pump(const Duration(seconds: 5));
  });
}

Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pumpAndSettle();
}
