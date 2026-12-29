// Sizes and colours (M6 part P; web SizesForms.tsx, lib/variants.ts): the
// grid's cells, a proposal for items made one product, and what the
// editor, the grid's stock in and Make one product send.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/sizes_forms.dart';
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  test('cells, keys, values and groups', () {
    final cs = <Choice>[
      (name: 'Size', values: ['S', 'M']),
      (name: 'Colour', values: ['Black', 'Red']),
    ];
    final cells = allCells(cs);
    expect(cells.length, 4);
    expect(cells.first, {'Size': 'S', 'Colour': 'Black'});
    expect(keyOf({'Size': ' S', 'Colour': 'Black'}), 'colour=black|size=s');
    expect(variantLabel({'Colour': 'Red', 'Size': 'M'}, cs), 'M, Red');
    expect(parseValues('40, 41,41\n 42 '), ['40', '41', '42']);
    expect(gridGroups(cells, cs).map((g) => g.label), ['S', 'M']);
  });

  test('items made one product: what Taskiem proposes', () {
    final p = proposeGroup([(id: 'a', name: 'Kaftan – S Black'), (id: 'b', name: 'Kaftan – M Red')]);
    expect(p.name, 'Kaftan');
    expect(p.choices, ['Size', 'Colour']);
    expect(p.values['a'], {'Size': 'S', 'Colour': 'Black'});
  });

  Future<List<String>> open(WidgetTester t, Widget Function(ChatsData chats, List<String?> said) form, {List<Object> stock = const []}) async {
    t.view.physicalSize = const Size(390, 3000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method == 'GET') {
          return req.url.path == '/v1/stock'
              ? http.Response(jsonEncode({'keeps_stock': true, 'items': stock}), 200, headers: {'content-type': 'application/json'})
              : null;
        }
        sent.add('${req.method} ${req.url.path} ${req.body}');
        return http.Response('{}', 200, headers: {'content-type': 'application/json'});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkOpen(child: TkSheet(title: 'Sizes', body: form(chats, [])))));
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
    return sent;
  }

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
  }

  testWidgets('set up: a ready-made choice, the same number for all, one box emptied', (t) async {
    final sent = await open(
      t,
      (chats, said) => SizesEditor(
        auth: chats.auth,
        item: const {'id': 'kaftan', 'name': 'Kaftan', 'price_kobo': 2500000, 'stock': 0, 'available': true},
        onSaved: said.add,
        onCancel: () {},
      ),
    );
    // The choice opened from its row; a ready-made one picked.
    await t.tap(find.bySemanticsLabel(RegExp('^Change Size')));
    await t.pumpAndSettle();
    await t.ensureVisible(find.bySemanticsLabel('Small, medium, large'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Small, medium, large'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Done'));
    await t.pumpAndSettle();
    expect(find.text('Medium'), findsWidgets);
    await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^Same number for all')), matching: find.byType(EditableText)), '3');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Fill'));
    await t.pump();
    await t.enterText(find.descendant(of: find.bySemanticsLabel('Large: how many'), matching: find.byType(EditableText)), '');
    await t.pump();
    expect(find.text('2 on sale'), findsOneWidget);
    await looks(t, 'sizes-set-up');
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    expect(sent.single, startsWith('PUT /v1/stock/items/kaftan/variants '));
    final body = jsonDecode(sent.single.substring(sent.single.indexOf('{'))) as Map<String, dynamic>;
    expect(body['choices'], [
      {
        'name': 'Size',
        'values': ['Small', 'Medium', 'Large'],
      },
    ]);
    expect((body['cells'] as List).map((c) => '${(c as Map)['variant']['Size']}=${c['count']}'), ['Small=3', 'Medium=3']);
  });

  testWidgets('sizes changed: only a count typed is sent, so a sale made meanwhile stays', (t) async {
    const kaftan = {
      'id': 'kaftan',
      'name': 'Kaftan',
      'price_kobo': 2500000,
      'available': true,
      'choices': [
        {
          'name': 'Size',
          'values': ['Small', 'Large'],
        },
      ],
    };
    Map<String, Object> size(String v, int stock) => {
      'id': 'k-$v',
      'name': 'Kaftan ($v)',
      'variant_of': 'kaftan',
      'variant': {'Size': v},
      'available': true,
      'stock': stock,
      'price_kobo': 2500000,
    };
    final sent = await open(
      t,
      (chats, said) => SizesEditor(auth: chats.auth, item: kaftan, onSaved: said.add, onCancel: () {}),
      stock: [kaftan, size('Small', 4), size('Large', 6)],
    );
    await t.enterText(find.descendant(of: find.bySemanticsLabel('Large: how many'), matching: find.byType(EditableText)), '9');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    final body = jsonDecode(sent.single.substring(sent.single.indexOf('{'))) as Map<String, dynamic>;
    expect((body['cells'] as List).map((c) => '${(c as Map)['variant']['Size']}=${c['count']}'), ['Small=null', 'Large=9']);
  });

  testWidgets('one left empty when its sizes were set up stays unsold; a new value is offered; its count alone changes nothing else', (t) async {
    const kaftan = {
      'id': 'kaftan',
      'name': 'Kaftan',
      'price_kobo': 2500000,
      'available': true,
      'choices': [
        {'name': 'Size', 'values': ['Small', 'Large']},
        {'name': 'Colour', 'values': ['Black', 'Red']},
      ],
    };
    Map<String, Object> size(String v, String c) => {
      'id': 'k-$v-$c', 'name': 'Kaftan ($v, $c)', 'variant_of': 'kaftan', 'variant': {'Size': v, 'Colour': c}, 'available': true, 'stock': 4, 'price_kobo': 2500000,
    };
    final sent = await open(
      t,
      (chats, said) => SizesEditor(auth: chats.auth, item: kaftan, onSaved: said.add, onCancel: () {}),
      stock: [kaftan, size('Small', 'Black'), size('Small', 'Red'), size('Large', 'Black')],
    );
    expect(find.text('3 on sale'), findsOneWidget, reason: 'Large, Red was never sold');
    await t.tap(find.bySemanticsLabel('Save'));
    await settle(t);
    final body = jsonDecode(sent.single.substring(sent.single.indexOf('{'))) as Map<String, dynamic>;
    expect((body['cells'] as List).length, 3);
  });

  testWidgets('stock in by the grid: the low ones marked, only boxes filled sent', (t) async {
    final sent = await open(
      t,
      (chats, said) => GridStockIn(
        auth: chats.auth,
        item: const {
          'id': 'kaftan',
          'name': 'Kaftan',
          'choices': [
            {
              'name': 'Size',
              'values': ['S', 'M'],
            },
          ],
        },
        onSaved: said.add,
      ),
      stock: [
        {'id': 'kS', 'name': 'Kaftan – S', 'variant_of': 'kaftan', 'variant': {'Size': 'S'}, 'available': true, 'stock': 1, 'low': true},
        {'id': 'kM', 'name': 'Kaftan – M', 'variant_of': 'kaftan', 'variant': {'Size': 'M'}, 'available': true, 'stock': 6},
      ],
    );
    expect(find.text('S · 1 now, low'), findsOneWidget);
    await t.enterText(find.descendant(of: find.bySemanticsLabel('S: how many came in (low)'), matching: find.byType(EditableText)), '5');
    await t.pump();
    await looks(t, 'sizes-stock-in');
    await t.tap(find.bySemanticsLabel('Record 5 in'));
    await settle(t);
    expect(sent.single, 'POST /v1/stock/movements/grid {"reason":"received","lines":[{"item_id":"kS","change":5}]}');
  });

  testWidgets('make one product: the proposal sent as it is, each item its size', (t) async {
    final sent = await open(
      t,
      (chats, said) => GroupForm(
        auth: chats.auth,
        items: const [
          {'id': 'a', 'name': 'Kaftan S'},
          {'id': 'b', 'name': 'Kaftan M'},
        ],
        onSaved: said.add,
        onCancel: () {},
      ),
    );
    await t.tap(find.bySemanticsLabel('Make one product'));
    await settle(t);
    expect(
      sent.single,
      'POST /v1/stock/group {"name":"Kaftan","choices":["Size"],"items":[{"item_id":"a","variant":{"Size":"S"}},{"item_id":"b","variant":{"Size":"M"}}]}',
    );
  });
}
