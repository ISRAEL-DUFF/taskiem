// Your orders (M5 part O; web ChatBuyer.tsx PurchaseView): an order's
// state and steps, and what can be done now, each sending what it says.

import 'dart:convert';

import 'looks.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/purchase_view.dart';
import 'package:taskiem/kit/kit.dart' show TkAppLook;
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/kit/sheet.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';
import 'treat_fixture.dart';

Map<String, dynamic> _order(Map<String, dynamic> over) => {
  'id': 'P1',
  'reference': 'PO-0007',
  'supplier': 'Bayo Rice Mills',
  'link_id': 'L1',
  'status': 'sent',
  'seller_status': '',
  'total_kobo': 9000000,
  'created_at': '2026-11-01T10:00:00Z',
  'lines': [
    {'item': 'Ofada rice', 'item_id': 'I1', 'quantity': 2, 'cost_kobo': 4500000},
  ],
  ...over,
};

void main() {
  setUpAll(loadFonts);

  test('what the buyer may do, by where the order is', () {
    expect(buyerSteps(_order({})).cancel, isTrue);
    expect(buyerSteps(_order({'status': 'drafted', 'seller_status': 'proposed'})).confirmProposed, isTrue);
    expect(buyerSteps(_order({'seller_status': 'changed', 'change': <Object>[]})).acceptChange, isTrue);
    expect(buyerSteps(_order({'seller_status': 'delivered'})).cancel, isFalse);
    expect(answersDelivery(_order({'seller_status': 'delivered'})), isTrue);
    expect(answersDelivery(_order({'seller_status': 'delivered', 'short_at': 'x'})), isFalse);
    expect(sameName([{'id': 'a', 'name': ' Ofada Rice '}], 'ofada rice'), 'a');
  });

  Future<({List<String> sent, List<String> said, List<Map<String, dynamic>> reorders})> open(WidgetTester t, Map<String, dynamic> p) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    final said = <String>[];
    final reorders = <Map<String, dynamic>>[];
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final treat = treatAnswers(req);
        if (treat != null) return treat;
        if (req.method == 'GET') {
          return req.url.path == '/v1/stock'
              ? ok({
                  'keeps_stock': true,
                  'items': [
                    {'id': 'I1', 'name': 'Ofada rice'},
                    {'id': 'I2', 'name': 'Beans'},
                  ],
                })
              : null;
        }
        sent.add('${req.method} ${req.url.path} ${req.body}');
        return ok({});
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkAppLook(
          child: TkOpen(
            child: TkSheet(
              title: 'PO-0007',
              body: PurchaseView(auth: chats.auth, purchase: p, onSaved: (w) => said.add(w ?? ""), onReorder: reorders.add),
            ),
          ),
        ),
      ),
    );
    await t.pumpAndSettle();
    return (sent: sent, said: said, reorders: reorders);
  }

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  testWidgets('sent: its steps; cancel asks first; reorder', (t) async {
    final r = await open(t, _order({}));
    expect(find.text('Bayo Rice Mills · Sent'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Placed, done; Accepted, not yet')), findsOneWidget);
    expect(find.text('2 × Ofada rice'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Reorder'));
    expect(r.reorders.single['id'], 'P1');
    await t.tap(find.bySemanticsLabel('Cancel the order'));
    await t.pumpAndSettle();
    expect(find.text('Cancel PO-0007?'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Cancel the order').last);
    await settle(t);
    expect(r.sent.single, startsWith('POST /v1/stock/purchases/P1/cancel'));
    expect(r.said.single, 'Cancelled PO-0007');
  });

  testWidgets('delivered to an area: its fee before the total; picked up: where from', (t) async {
    await open(t, _order({'fulfilment': 'delivery', 'zone': 'Yaba', 'delivery_kobo': 250000, 'total_kobo': 9250000}));
    expect(find.text('Delivery · Yaba'), findsOneWidget);
    expect(find.text('₦2,500'), findsOneWidget);
    expect(find.text('₦92,500'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
    await open(t, _order({'fulfilment': 'pickup', 'pickup_place': 'Ojota depot, 12 Ojota Road'}));
    expect(find.text('Pick up from Ojota depot, 12 Ojota Road'), findsOneWidget);
    expect(find.textContaining('Delivery'), findsNothing);
    expect(find.text('₦90,000'), findsNWidgets(2));
  });

  testWidgets('their quote: the question on each line, then confirmed', (t) async {
    final r = await open(
      t,
      _order({
        'status': 'drafted',
        'seller_status': 'proposed',
        'lines': [
          // Never ordered before: Taskiem's guess, asked.
          {'id': 'PL0', 'position': 0, 'item': 'Ofada rice', 'item_id': 'si-rice', 'quantity': 2, 'cost_kobo': 4500000, 'received': 0, 'treatment': 'stock', 'stock_item_id': 'si-rice', 'uses': 1, 'unconfirmed': true},
        ],
      }),
    );
    expect(find.textContaining('Their quote: confirm it'), findsOneWidget);
    await looks(t, 'purchase-in-chat');
    expect(find.bySemanticsLabel('Decline'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Confirm their quote'));
    await settle(t);
    expect(find.text('How should we treat it?'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Stock item for Ofada rice')), findsOneWidget, reason: 'Add to stock, into Rice, pre-selected');
    await t.tap(find.bySemanticsLabel(RegExp('^Just record it: Ofada rice')));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Confirm the order'));
    await settle(t);
    // The server's first label suggestion was pre-selected (H2 g-label-pre).
    expect(r.sent.single, 'POST /v1/stock/purchases/P1/confirm-proposed {"lines":[{"treatment":"record","label_id":"lb-pack"}]}');
  });

  testWidgets('delivered: all came, or how many did', (t) async {
    final r = await open(t, _order({'seller_status': 'delivered', 'delivered_at': '2026-11-03T09:00:00Z'}));
    expect(find.text('Delivered 3 Nov'), findsOneWidget);
    expect(find.bySemanticsLabel('Cancel'), findsNothing);
    expect(find.bySemanticsLabel('Reorder'), findsNothing);
    await t.tap(find.bySemanticsLabel('Not all came'));
    await t.pumpAndSettle();
    await t.enterText(find.bySemanticsLabel(RegExp('^Ofada rice .delivered 2')), '1');
    await t.pump();
    await t.tap(find.bySemanticsLabel('Record what came'));
    await settle(t);
    expect(r.sent.single, 'POST /v1/stock/purchases/P1/not-all-came {"counts":[1]}');
    expect(r.said.single, 'Told Bayo Rice Mills what came of PO-0007');
  });
}
