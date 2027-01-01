// Sales and purchases with a linked business that trades both ways (the
// founder's drawing "Sales and purchases with a linked business",
// December 2026): the chat's ⋯ › Sales says how many of each, and the page
// has a switch, Sales | Purchases, landing on the side that has something,
// the newest when both do, or the side of the card it was opened from.
// A link one way keeps today's page, with no switch.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' hide SalePage;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/sales.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'sales_fixture.dart';
import 'support.dart';

const _link = '828e255f-dc0f-4dd3-bb19-0ba2764778d3';

http.Response _ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  // The figure on the green has counted up.
  await t.pump(const Duration(seconds: 1));
}

void _phone(WidgetTester t, [double height = 844]) {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

Map<String, Object?> _totals({int sales = 0, int sold = 0, int paid = 0, int receipts = 0, int owed = 0, int owedSales = 0}) => {
  'sales': sales,
  'sold_kobo': sold,
  'paid_kobo': paid,
  'receipts': receipts,
  'owed_kobo': owed,
  'owed_sales': owedSales,
  'credit_kobo': 0,
  'credit_notes': 0,
};

/// The sales to ismarty: two, in November, both to pay.
Map<String, Object?> _sold({bool none = false, String at = '2026-11-11T09:00:00Z'}) => {
  ...salesList(title: 'Sales to ismarty', party: 'ismarty', rows: none
      ? const []
      : [
          saleRow('s1', 'order', ['P-NT5A5Y', 'INV-0004'], '1 × Habib Youghurt, 1 × Peanuts', at, 390000, 'to_pay'),
          saleRow('s2', 'order', ['P-BZVH4R', 'INV-0005'], '1 × Jollof Rice, 1 × Yam and Egg sauce', '2026-11-10T09:00:00Z', 550000, 'to_pay'),
        ], chat: {'kind': 'link', 'id': _link}),
  'since': none ? null : '2026-11-10T09:00:00Z',
  'totals': none ? _totals() : _totals(sales: 2, sold: 940000, owed: 940000, owedSales: 2),
};

/// The purchases from ismarty: three, in December and November.
Map<String, Object?> _bought({bool none = false, String at = '2026-12-13T09:00:00Z'}) => {
  ...salesList(side: 'buyer', title: 'Purchases from ismarty', party: 'ismarty', rows: none
      ? const []
      : [
          saleRow('p1', 'order', ['PO-0012', 'INV-0001'], '1 × Ear Cleaner', at, 2500000, 'part_paid', paid: 800000, receipts: 1),
          saleRow('p2', 'order', ['PO-0010', 'INV-0009'], '2 × Rice 50kg', '2026-12-02T09:00:00Z', 1800000, 'paid', paid: 1800000, receipts: 1),
          saleRow('p3', 'invoice', ['INV-0003'], 'Palm oil, 4 kegs', '2026-11-20T09:00:00Z', 1800000, 'paid', paid: 1800000, receipts: 1),
        ], chat: {'kind': 'link', 'id': _link}),
  'since': none ? null : '2026-11-20T09:00:00Z',
  'totals': none ? _totals() : _totals(sales: 3, sold: 6100000, paid: 4400000, receipts: 2, owed: 1700000, owedSales: 1),
};

/// The stand-in server: each side's list by ?side=, and the link both ways.
Future<http.Response?> Function(http.Request) _server(List<http.Request> asks, {Map<String, Object?>? sold, Map<String, Object?>? bought, String role = 'both', Fixture? f}) => (req) async {
  final p = req.url.path;
  if (p == '/v1/links' && f != null) {
    final j = f.json('/v1/links');
    final links = [for (final l in (j['links'] as List).cast<Map<String, dynamic>>()) l['id'] == _link ? {...l, 'role': role, 'name': 'ismarty'} : l];
    return _ok({...j, 'links': links});
  }
  if (p.endsWith('/sales')) {
    asks.add(req);
    return _ok(req.url.queryParameters['side'] == 'buyer' ? (bought ?? _bought()) : (sold ?? _sold()));
  }
  final m = RegExp(r'/sales/([^/]+)$').firstMatch(p);
  if (m != null) {
    asks.add(req);
    final buyer = req.url.queryParameters['side'] == 'buyer';
    return _ok({
      ...salePartPaid(),
      'side': buyer ? 'buyer' : 'seller',
      'title': buyer ? 'Purchase order PO-0012' : 'Order P-NT5A5Y',
      'title_party': 'ismarty',
    });
  }
  return null;
};

Future<List<http.Request>> _open(WidgetTester t, SalesWith Function(Fixture f, Future<http.Response?> Function(http.Request) also) rel, {Map<String, Object?>? sold, Map<String, Object?>? bought, TkMode mode = TkMode.light}) async {
  _phone(t, 1400);
  final asks = <http.Request>[];
  final f = Fixture('chats');
  await t.pumpWidget(TaskiemApp(mode: mode, home: SalesListPage(rel: rel(f, _server(asks, sold: sold, bought: bought)))));
  await _settle(t);
  return asks;
}

SalesWith _twoWay(Fixture f, Future<http.Response?> Function(http.Request) also, {String? side}) => SalesWith.link(f.auth(also: also), _link, twoWay: true, side: side);

/// The switch's side now: the segment said selected.
bool _on(WidgetTester t, String words) => t.getSemantics(find.bySemanticsLabel(words)).flagsCollection.isSelected.toString() == 'Tristate.isTrue';

void main() {
  setUpAll(loadFonts);

  group('the menu\'s note', () {
    SaleTotals totals(int n) => SaleTotals.fromJson(_totals(sales: n, sold: n * 1000));

    test('names only the sides with any', () {
      expect(salesNote(totals(2), bought: totals(3), twoWay: true), '2 sales · 3 purchases');
      expect(salesNote(totals(0), bought: totals(3), twoWay: true), '3 purchases');
      expect(salesNote(totals(1), bought: totals(0), twoWay: true), '1 sale');
      expect(salesNote(null, bought: totals(1), twoWay: true), '1 purchase');
      expect(salesNote(totals(0), bought: totals(0), twoWay: true), '');
      expect(salesNote(totals(14)), '14 · ₦140', reason: 'one way: as before');
    });

    testWidgets('a link both ways: both sides read, "2 sales · 3 purchases" in ⋯ and in Contact info', (t) async {
      _phone(t);
      final f = Fixture('chat-info');
      final asks = <http.Request>[];
      final chats = ChatsData(f.auth(also: _server(asks, f: f)), now: () => f.at)..load();
      final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 100)));
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
      await _settle(t);
      final summaries = asks.where((r) => r.url.queryParameters['summary'] == 'true').map((r) => r.url.queryParameters['side']).toSet();
      expect(summaries, {'seller', 'buyer'});
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('2 sales · 3 purchases'), findsOneWidget);
      await t.tap(find.text('Contact info'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('2 sales · 3 purchases'), findsOneWidget);
      await t.scrollUntilVisible(find.text('Sales'), 200);
      await t.tap(find.text('Sales'));
      await t.pumpAndSettle();
      await _settle(t);
      expect(find.text('With ismarty'), findsOneWidget);
      expect(_on(t, 'Purchases'), isTrue, reason: 'the purchases are the newer');
    });

    testWidgets('only purchases: "3 purchases", never "0 sales"', (t) async {
      _phone(t);
      final f = Fixture('chat-info');
      final chats = ChatsData(f.auth(also: _server(<http.Request>[], f: f, sold: _sold(none: true))), now: () => f.at)..load();
      final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 100)));
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
      await _settle(t);
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('3 purchases'), findsOneWidget);
      expect(find.textContaining('0 sales'), findsNothing);
    });

    testWidgets('a link one way: one side read, the note as before', (t) async {
      _phone(t);
      final f = Fixture('chat-info');
      final asks = <http.Request>[];
      final chats = ChatsData(f.auth(also: _server(asks, f: f, role: 'supplier', sold: {...salesList(side: 'buyer', title: 'Purchases from ismarty', party: 'ismarty')})), now: () => f.at)..load();
      final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 100)));
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
      await _settle(t);
      expect(asks.where((r) => r.url.queryParameters['summary'] == 'true').map((r) => r.url.queryParameters['side']), [null]);
      await t.tap(find.bySemanticsLabel('More about this conversation'));
      await t.pumpAndSettle();
      expect(find.text('14 · ₦486,500'), findsOneWidget);
    });
  });

  group('the side it opens on', () {
    SalesList list(Map<String, Object?> j) => SalesList.fromJson(jsonDecode(jsonEncode(j)) as Map<String, dynamic>);

    test('the only side with anything; else the newer; the sales when neither', () {
      expect(landingSide(list(_sold(none: true)), list(_bought())), 'buyer');
      expect(landingSide(list(_sold()), list(_bought(none: true))), 'seller');
      expect(landingSide(list(_sold()), list(_bought())), 'buyer', reason: 'a purchase on 13 Dec, a sale on 11 Nov');
      expect(landingSide(list(_sold(at: '2026-12-14T09:00:00Z')), list(_bought())), 'seller');
      expect(landingSide(list(_sold(none: true)), list(_bought(none: true))), 'seller');
      expect(landingSide(null, list(_bought())), 'buyer', reason: 'a side that could not be read has nothing to show');
    });

    testWidgets('only purchases: on Purchases; Sales still there, empty in words', (t) async {
      final asks = await _open(t, _twoWay, sold: _sold(none: true));
      expect(asks.map((r) => r.url.queryParameters['side']).toSet(), {'seller', 'buyer'}, reason: 'both sides read at once');
      expect(find.text('With ismarty'), findsOneWidget);
      expect(find.text('3 purchases since November 2026'), findsOneWidget);
      expect(_on(t, 'Purchases'), isTrue);
      expect(find.text('Bought · 3 purchases'), findsOneWidget);
      expect(find.textContaining('You paid · '), findsOneWidget);
      expect(find.textContaining('You still owe · '), findsOneWidget);
      expect(find.text('Your credit with them'), findsOneWidget);
      expect(find.text('PO-0012 · their INV-0001 · 13 Dec'), findsOneWidget);
      expect(find.text('their INV-0003 · 20 Nov'), findsOneWidget);
      await t.tap(find.bySemanticsLabel('Sales'));
      await _settle(t);
      expect(_on(t, 'Sales'), isTrue);
      expect(find.text('No sales to ismarty yet'), findsOneWidget);
      expect(find.textContaining('Sold · '), findsNothing);
      await t.tap(find.bySemanticsLabel('Purchases'));
      await _settle(t);
      expect(find.text('1 × Ear Cleaner'), findsOneWidget);
    });

    testWidgets('both: on the side of the newest (purchases), with the switch; drawn', (t) async {
      final asks = await _open(t, _twoWay);
      expect(find.text('2 sales · 3 purchases since November 2026'), findsOneWidget);
      expect(_on(t, 'Purchases'), isTrue);
      await looks(t, 'sales-purchases');
      final before = asks.length;
      await t.tap(find.bySemanticsLabel('Sales'));
      await _settle(t);
      expect(asks.length, before, reason: 'the other side as read on opening');
      expect(find.textContaining('Sold · '), findsOneWidget);
      expect(find.textContaining('Still owed · '), findsOneWidget);
      expect(find.text('P-NT5A5Y · INV-0004 · 11 Nov'), findsOneWidget);
      await looks(t, 'sales-two-way');
    });

    testWidgets('the other side chosen while more of this one is read: only its own rows', (t) async {
      _phone(t, 1400);
      final f = Fixture('chats');
      final hold = Completer<http.Response?>();
      final serve = _server([], bought: {..._bought(), 'more': true, 'next': 'n1'});
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SalesListPage(rel: _twoWay(f, (r) => r.url.queryParameters['cursor'] == 'n1' ? hold.future : serve(r)))));
      await _settle(t);
      await t.ensureVisible(find.text('Show more'));
      await t.tap(find.text('Show more'));
      await t.pump();
      await t.ensureVisible(find.bySemanticsLabel('Sales'));
      await t.tap(find.bySemanticsLabel('Sales'));
      await _settle(t);
      hold.complete(_ok({..._bought(), 'sales': [saleRow('p9', 'order', ['PO-0001'], 'An older purchase', '2026-11-20T09:00:00Z', 100000, 'paid', paid: 100000)]}));
      await _settle(t);
      expect(_on(t, 'Sales'), isTrue);
      expect(find.textContaining('PO-0001'), findsNothing);
      // And its own Show more works again.
      await t.tap(find.bySemanticsLabel('Purchases'));
      await _settle(t);
      expect(find.text('Show more'), findsOneWidget);
    });

    testWidgets('both, a sale the newer: on Sales', (t) async {
      await _open(t, _twoWay, sold: _sold(at: '2026-12-14T09:00:00Z'));
      expect(_on(t, 'Sales'), isTrue);
      expect(find.textContaining('Sold · '), findsOneWidget);
    });

    testWidgets('opened from a card: on that card\'s side, whatever is newer', (t) async {
      await _open(t, (f, also) => _twoWay(f, also, side: 'seller'));
      expect(_on(t, 'Sales'), isTrue);
      expect(find.textContaining('Sold · '), findsOneWidget);
    });

    testWidgets('a purchase opened by its number (a bill\'s card): found on the purchases, its page the buyer\'s', (t) async {
      _phone(t, 1400);
      final asks = <http.Request>[];
      final f = Fixture('chats');
      final rel = _twoWay(f, _server(asks, sold: _sold(none: true)));
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: Builder(builder: (context) => GestureDetector(onTap: () => openSaleOf(context, rel, 'INV-0001'), child: const Center(child: Text('Go'))))));
      await t.tap(find.text('Go'));
      await _settle(t);
      expect(asks.last.url.queryParameters['side'], 'buyer');
      expect(find.text('Purchase order PO-0012'), findsOneWidget);
      expect(find.text('Billed'), findsOneWidget);
      expect(find.text('You still owe'), findsOneWidget);
    });

    testWidgets('neither side has anything: one empty page, no switch', (t) async {
      await _open(t, _twoWay, sold: _sold(none: true), bought: _bought(none: true));
      expect(find.text('No sales or purchases with ismarty yet'), findsOneWidget);
      expect(find.bySemanticsLabel('Purchases'), findsNothing);
      expect(find.textContaining('Sold · '), findsNothing);
    });

    testWidgets('a link one way: today\'s page, no switch', (t) async {
      final asks = await _open(t, (f, also) => SalesWith.link(f.auth(also: also), _link), sold: _sold());
      expect(asks.single.url.queryParameters.containsKey('side'), isFalse);
      expect(find.text('Sales to ismarty'), findsOneWidget);
      expect(find.bySemanticsLabel('Purchases'), findsNothing);
      expect(find.text('Sold'), findsOneWidget);
    });
  });

  testWidgets('large text cuts nothing off', (t) async {
    final f = Fixture('chats');
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: SalesListPage(rel: _twoWay(f, _server(<http.Request>[])))), drive: _settle);
  });
}
