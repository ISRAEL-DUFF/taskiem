// The Tools tray of a business's chat (lib/chat/tools_tray.dart;
// docs/spec/mobile-app-look.md, "The Tools tray"): Buying, Selling and Ask
// Taskiem; over the tools, what is owed that way and the statement; "/" and
// a word; one who may not see money.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/statement_page.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';
import 'topics_stub.dart';

const _bayo = 'ef99249d-9322-40ca-91c2-e24fdd450c15';
const _json = {'content-type': 'application/json; charset=utf-8'};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  Map<String, dynamic> side(int owed, [int overdue = 0]) => {'owed_kobo': owed, 'overdue_kobo': overdue, 'documents': <Object>[]};

  /// The chat with Bayo Rice Mills, who is `role` to us. [statement]: what
  /// it answers, read each time.
  Future<void> chat(
    WidgetTester t, {
    String role = 'supplier',
    Map<String, dynamic>? Function()? statement,
    Completer<void>? held,
    List<String>? permissions,
    double text = 1,
    Size size = const Size(390, 844),
    TkMode mode = TkMode.light,
    bool still = false,
  }) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    t.platformDispatcher.textScaleFactorTestValue = text;
    if (still) t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearAllTestValues);
    final f = Fixture('chat-bayo');
    final auth = f.auth(
      also: (req) async {
        final p = req.url.path;
        if (p == '/v1/chat/actions') return http.Response(jsonEncode(topicsAnswer), 200, headers: _json);
        if (p == '/v1/links') {
          final j = f.json(p);
          return http.Response(jsonEncode({...j, 'links': [for (final l in j['links'] as List) {...l as Map, 'role': role}]}), 200, headers: _json);
        }
        if (p.endsWith('/items') && p.startsWith('/v1/link-chats/')) {
          return http.Response(jsonEncode({...f.json(p), 'whose': role == 'customer' ? 'ours' : 'theirs'}), 200, headers: _json);
        }
        // What is between us: an order each way, a bill, an invoice past its day.
        final between = switch (p) {
          '/v1/trade-orders' => {
            'orders': [
              if (role == 'customer') {'id': 'o1', 'order_reference': 'P-7K2M', 'buyer_name': 'Bayo Rice Mills', 'status': 'received', 'total_kobo': 4100000, 'link': _bayo},
            ],
          },
          '/v1/stock/purchases' => {
            'purchases': [
              {'id': 'p1', 'reference': 'P-9XTV54', 'supplier': 'Bayo Rice Mills', 'status': 'ordered', 'seller_status': 'proposed', 'total_kobo': 82000000, 'created_at': '2026-11-10T09:00:00Z', 'link_id': _bayo},
            ],
          },
          '/v1/bills' => {
            'bills': [
              {'id': 'b1', 'reference': 'B-22', 'supplier_name': 'Bayo Rice Mills', 'status': 'open', 'amount_kobo': 45000000, 'due_kobo': 45000000, 'link': _bayo},
            ],
          },
          '/v1/invoices' => {
            'invoices': [
              if (role == 'customer') {'id': 'i1', 'number': 'INV-31', 'status': 'overdue', 'customer_name': 'Bayo Rice Mills', 'total_kobo': 6150000, 'due_kobo': 2000000},
            ],
          },
          '/v1/price-lists' => {'lists': <Object>[]},
          _ => null,
        };
        if (between != null) return http.Response(jsonEncode(between), 200, headers: _json);
        if (p.endsWith('/refs')) {
          return http.Response(
            jsonEncode({
              'refs': [
                {'kind': 'invoice', 'id': 'i1', 'name': 'INV-31', 'line': ''},
              ],
            }),
            200,
            headers: _json,
          );
        }
        if (p.endsWith('/statement')) {
          await held?.future;
          final st = statement == null ? {'we_owe': side(45000000)} : statement();
          return st == null ? http.Response('{}', 500, headers: _json) : http.Response(jsonEncode({'business': 'Bayo Rice Mills', ...st}), 200, headers: _json);
        }
        return null;
      },
    );
    if (permissions != null) auth.me = Me.fromJson({...f.json('/v1/me'), 'permissions': permissions, 'role': 'staff'});
    final chats = ChatsData(auth, now: () => f.at)..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.name == 'Bayo Rice Mills');
    await t.pumpWidget(TaskiemApp(mode: mode, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
    await settle(t);
  }

  // Their shop is a button in the chat's head too.
  Finder tile(String name) => find.bySemanticsLabel(RegExp(name == 'Their shop' ? '^Their shop, ' : '^$name(, |\$)'));
  late final Finder box = find.bySemanticsLabel('Message').last;
  Finder tab(String name) => find.bySemanticsLabel(name).last;
  Future<void> open(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
  }

  testWidgets('a supplier: on Buying, what we owe over the tools; Selling, what they owe; one height for all', (t) async {
    await chat(t);
    final was = t.getTopLeft(box).dy;
    await open(t);
    expect(find.bySemanticsLabel('Statement, You owe ₦450,000'), findsOneWidget);
    for (final k in ['Their shop', 'Your orders', 'Bills', 'Make an offer']) {
      expect(tile(k), findsOneWidget, reason: k);
    }
    for (final k in ['Orders', 'Invoices', 'Invoice them', 'Price lists']) {
      expect(tile(k), findsNothing, reason: k);
    }
    // Their shop first, all in the one row.
    expect(t.getTopLeft(tile('Their shop')).dx, lessThan(t.getTopLeft(tile('Your orders')).dx));
    expect(t.getTopLeft(tile('Their shop')).dy, t.getTopLeft(tile('Make an offer')).dy);
    final up = t.getTopLeft(box).dy;
    expect(up, closeTo(was - 325, 14), reason: 'the box moved up by the tray');
    await looks(t, 'business-tray');
    await t.tap(tab('Selling'));
    await settle(t);
    expect(find.bySemanticsLabel('Statement, They owe you nothing'), findsOneWidget);
    for (final k in ['Orders', 'Invoices', 'Invoice them', 'Price lists']) {
      expect(tile(k), findsOneWidget, reason: k);
    }
    expect(t.getTopLeft(box).dy, up);
    await looks(t, 'business-tray-selling');
    // Swiped on: the topics, no line.
    await t.fling(tile('Invoices'), const Offset(-200, 0), 900);
    await settle(t);
    expect(find.text('Who owes you'), findsOneWidget);
    expect(find.text('Statement'), findsNothing);
    expect(t.getTopLeft(box).dy, up);
    await looks(t, 'business-tray-ask');
    // The phone's back: put away, the chat still there.
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Who owes you'), findsNothing);
    expect(t.getTopLeft(box).dy, was);
  });

  testWidgets('a customer: on Selling, what they owe us', (t) async {
    await chat(t, role: 'customer', statement: () => {'they_owe': side(6150000, 2000000)});
    await open(t);
    expect(find.bySemanticsLabel('Statement, They owe you ₦61,500, ₦20,000 overdue'), findsOneWidget);
    expect(tile('Invoices'), findsOneWidget);
    await looks(t, 'business-tray-customer');
    await t.tap(tab('Buying'));
    await settle(t);
    expect(find.bySemanticsLabel('Statement, You owe nothing'), findsOneWidget);
    expect(tile('Make an offer'), findsNothing, reason: 'we do not buy from them');
    // Opened again on the side they are to us.
    await t.tap(find.bySemanticsLabel('Close tools'));
    await settle(t);
    await open(t);
    expect(tile('Invoices'), findsOneWidget);
  });

  testWidgets('the line opens the statement, the tray put away', (t) async {
    await chat(t);
    await open(t);
    await t.tap(find.text('Statement'));
    await settle(t);
    expect(find.byType(StatementPage), findsOneWidget);
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.byType(StatementPage), findsNothing);
    expect(find.bySemanticsLabel('Open tools'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('what is owed: coming in without a jump, not read, and a figure too long for its line', (t) async {
    final held = Completer<void>();
    await chat(t, statement: () => {'we_owe': side(123456789012300)}, held: held, size: const Size(320, 640));
    await open(t);
    final at = t.getTopLeft(tile('Your orders')).dy;
    expect(find.bySemanticsLabel('Statement'), findsOneWidget);
    held.complete();
    await settle(t);
    expect(t.getTopLeft(tile('Your orders')).dy, at);
    // Whole or short, on one line, clear of the way to the statement.
    final line = find.textContaining('You owe ', findRichText: true);
    expect(t.getRect(line).right, lessThan(t.getTopLeft(find.text('Statement')).dx));
    expect(t.takeException(), isNull);
    await t.pumpWidget(const SizedBox());
    await chat(t, statement: () => null);
    await open(t);
    expect(find.bySemanticsLabel('Statement, What is owed each way'), findsOneWidget);
  });

  testWidgets('one who may not see money: no line, no money tools', (t) async {
    await chat(t, role: 'customer', permissions: ['order.handle', 'table.read']);
    await open(t);
    expect(tile('Orders'), findsOneWidget);
    for (final k in ['Statement', 'Invoices', 'Invoice them', 'Bills']) {
      expect(tile(k), findsNothing, reason: k);
    }
    await t.tap(tab('Buying'));
    await settle(t);
    expect(tile('Their shop'), findsOneWidget);
    expect(tile('Your orders'), findsOneWidget);
    expect(tile('Statement'), findsNothing);
  });

  testWidgets('"/" and a word: any of them, the statement too; the tray put away', (t) async {
    await chat(t);
    await open(t);
    await t.enterText(box, '/in');
    await settle(t);
    expect(tile('Invoices'), findsOneWidget);
    expect(tile('Invoice them'), findsOneWidget);
    expect(find.text('Buying'), findsNothing);
    await looks(t, 'business-tray-find');
    await t.enterText(box, '/shop');
    await settle(t);
    expect(tile('Their shop'), findsOneWidget);
    expect(tile('Invoices'), findsNothing);
    await t.enterText(box, '/st');
    await settle(t);
    await t.tap(tile('Statement'));
    await settle(t);
    expect(find.byType(StatementPage), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('a press on the chat puts it away; the caret in the box, the keyboard', (t) async {
    await chat(t);
    await open(t);
    await t.tapAt(const Offset(8, 160));
    await settle(t);
    expect(find.text('Buying'), findsNothing);
    await open(t);
    await t.tap(box);
    await settle(t);
    expect(find.text('Buying'), findsNothing);
    expect(find.bySemanticsLabel('Open tools'), findsOneWidget);
  });

  testWidgets('a small phone at large text, dark; and with motion off', (t) async {
    await chat(t, size: const Size(340, 640), text: 1.6, mode: TkMode.dark, still: true);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await t.pump();
    await t.pump();
    expect(t.takeException(), isNull);
    final line = find.textContaining('You owe ', findRichText: true);
    expect(t.getRect(line).right, lessThan(t.getTopLeft(find.text('Statement')).dx));
    expect(t.getBottomLeft(find.text('Statement')).dy, lessThan(t.getTopLeft(find.text('Bills')).dy));
    await settle(t);
    expect(t.takeException(), isNull);
  });

  testWidgets('a tool of theirs goes in the box, highlighted: what is between us, found; the new one, the whole list, put away', (t) async {
    await chat(t);
    await open(t);
    await t.tap(tile('Your orders'));
    await settle(t);
    final chip = find.bySemanticsLabel('Your orders. Put it away');
    expect(chip, findsOneWidget);
    expect(find.text('P-9XTV54 · 10 Nov'), findsOneWidget);
    expect(find.text('Their quote: confirm it'), findsOneWidget);
    expect(find.bySemanticsLabel('New order'), findsOneWidget);
    await looks(t, 'box-business');
    await t.enterText(find.bySemanticsLabel('Find in Your orders'), 'zz');
    await settle(t);
    expect(find.text('Nothing matches “zz”.'), findsOneWidget);
    await t.tap(chip);
    await settle(t);
    expect(chip, findsNothing);
    expect(box, findsOneWidget);
    await open(t);
    await t.tap(tile('Bills'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('See all bills'));
    await settle(t);
    expect(find.bySemanticsLabel('Search bills'), findsOneWidget);
    // Back from the whole list: the tools again, as before.
    await t.tap(find.bySemanticsLabel('Back').last);
    await settle(t);
    expect(find.bySemanticsLabel('Close tools'), findsOneWidget);
  });
}
