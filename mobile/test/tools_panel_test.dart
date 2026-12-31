// The tools panel and a tool's sheet, as a person uses them (M5;
// web/src/pages/ChatTools.tsx): "/" and a word filter the panel, a tile
// opens its sheet, the chips and the search narrow its list, the tool is
// then among Recent; in a business's conversation, only what is between us.

import 'dart:convert';

import 'package:flutter/semantics.dart' show SemanticsAction;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  Future<Prefs> taskiem(WidgetTester t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-tools');
    final prefs = Prefs(MemoryKeyStore());
    await t.runAsync(prefs.load);
    final chats = ChatsData(f.auth(), now: () => f.at, prefs: prefs)..load();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TaskiemScreen(data: TaskiemData(chats, follow: false)),
      ),
    );
    await settle(t);
    return prefs;
  }

  Finder tile(String name) => find.bySemanticsLabel(RegExp('^$name, '));

  testWidgets('"/" and a word: the tools it names; Send would send it as a message when none', (t) async {
    await taskiem(t);
    await t.enterText(find.bySemanticsLabel('Message to Taskiem'), '/st');
    await settle(t);
    expect(tile('Stock'), findsOneWidget);
    expect(tile('Products'), findsNothing);
    await t.enterText(find.bySemanticsLabel('Message to Taskiem'), '/zebra');
    await settle(t);
    expect(find.textContaining('No tool called “zebra”'), findsOneWidget);
    // Not "/" and a word alone: the row goes.
    await t.enterText(find.bySemanticsLabel('Message to Taskiem'), '/st now');
    await settle(t);
    expect(tile('Stock'), findsNothing);
    expect(find.textContaining('No tool called'), findsNothing);
  });

  testWidgets('a tile opens its sheet: the chips and the search narrow it; then it is the tray’s first', (t) async {
    final prefs = await taskiem(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    // Each tile's line and badge from its list.
    expect(tile('Stock'), findsOneWidget);
    expect(find.bySemanticsLabel('Stock, In the store, 5 low'), findsOneWidget);
    await t.tap(tile('Products'));
    await settle(t);
    // The tool is in the message box: the whole sheet is See all.
    await t.tap(find.bySemanticsLabel('See all products'));
    await settle(t);
    expect(find.text('Tools'), findsNothing, reason: 'the panel put away');
    expect(find.textContaining(RegExp(r'^Products.*34$'), findRichText: true), findsOneWidget, reason: 'the count by the title');
    await looks(t, 'tool-products');
    expect(find.text('Afang soup and fufu'), findsOneWidget);
    // Low stock: its five.
    await t.tap(find.bySemanticsLabel('Low stock · 5'));
    await settle(t);
    expect(find.textContaining('left'), findsWidgets);
    // A word.
    await t.tap(find.bySemanticsLabel('All'));
    await settle(t);
    await t.enterText(find.bySemanticsLabel('Search products'), 'asun');
    await settle(t);
    expect(find.text('Asun'), findsOneWidget);
    expect(find.text('Afang soup and fufu'), findsNothing);
    await t.enterText(find.bySemanticsLabel('Search products'), 'zzzz');
    await settle(t);
    expect(find.text('Nothing matches'), findsOneWidget);
    // A row opens its form in the sheet; Back is the list again.
    await t.enterText(find.bySemanticsLabel('Search products'), '');
    await settle(t);
    await t.tap(find.text('Asun'));
    await settle(t);
    expect(find.bySemanticsLabel('Save changes'), findsOneWidget);
    expect(find.text('Show on your storefront'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Cancel'));
    await settle(t);
    expect(find.bySemanticsLabel('Search products'), findsOneWidget);
    expect(prefs.recentTools, ['products']);
    // Closed, and the tray opened again: Products first.
    await t.tap(find.bySemanticsLabel('Close'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    expect(t.getTopLeft(tile('Products')).dx, lessThan(t.getTopLeft(tile('Sell')).dx));
    expect(t.getTopLeft(tile('Products')).dy, t.getTopLeft(tile('Sell')).dy);
  });

  testWidgets('Back goes up one level at a time, the phone\'s back too: a row to the list, the list to the tools; pulled, the sheet grows, shrinks and closes', (t) async {
    await taskiem(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    await t.tap(tile('Products'));
    await settle(t);
    // The tool is in the message box: the whole sheet is See all.
    await t.tap(find.bySemanticsLabel('See all products'));
    await settle(t);
    await t.tap(find.text('Asun'));
    await settle(t);
    expect(find.bySemanticsLabel('Save changes'), findsOneWidget);
    // The phone's back: the list again, the sheet still open.
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.bySemanticsLabel('Search products'), findsOneWidget);
    // Back from the list: the tools panel again.
    await t.tap(find.bySemanticsLabel('Back'));
    await settle(t);
    expect(find.bySemanticsLabel('Search products'), findsNothing);
    expect(find.text('Tools'), findsWidgets);
    // Pulled up by its head: the whole screen; down a little: its height.
    await t.tap(tile('Products'));
    await settle(t);
    // The tool is in the message box: the whole sheet is See all.
    await t.tap(find.bySemanticsLabel('See all products'));
    await settle(t);
    final close = find.bySemanticsLabel('Close');
    final was = t.getTopLeft(close).dy;
    await t.drag(find.textContaining(RegExp(r'^Products'), findRichText: true).first, const Offset(0, -150));
    await settle(t);
    expect(t.getTopLeft(close).dy, lessThan(was - 60), reason: 'grown to the top');
    await t.drag(find.textContaining(RegExp(r'^Products'), findRichText: true).first, const Offset(0, 100));
    await settle(t);
    expect(t.getTopLeft(close).dy, closeTo(was, 2), reason: 'its own height again');
    // Thrown down: closed.
    await t.fling(find.textContaining(RegExp(r'^Products'), findRichText: true).first, const Offset(0, 300), 1500);
    await settle(t);
    expect(find.bySemanticsLabel('Search products'), findsNothing);
  });

  testWidgets("in a business's conversation: Their shop first, then only what is between us", (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-bayo');
    final chats = ChatsData(f.auth(), now: () => f.at)..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.name == 'Bayo Rice Mills');
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: ConversationScreen(data: ConversationData(chats, conv, follow: false)),
      ),
    );
    await settle(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    expect(find.bySemanticsLabel('Their shop, From Bayo Rice Mills'), findsOneWidget);
    for (final k in ['Your orders', 'Bills']) {
      expect(tile(k), findsOneWidget, reason: k);
    }
    // Ours alone stay in Taskiem's conversation.
    for (final k in ['Products', 'Stock', 'Sell', 'Tables', 'Money']) {
      expect(tile(k), findsNothing, reason: k);
    }
    expect(find.bySemanticsLabel(RegExp('^Statement')), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Selling'));
    await settle(t);
    expect(tile('Invoices'), findsOneWidget);
    expect(tile('Money'), findsNothing);
  });

  testWidgets('the tools button after "/" and a word: the tray, the word put away; Sell opens its own sheet', (t) async {
    await taskiem(t);
    await t.enterText(find.bySemanticsLabel('Message to Taskiem'), '/s');
    await settle(t);
    expect(tile('Sell'), findsOneWidget);
    // Sell has a sheet of its own, not a list of its rows.
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    expect(find.text('/s'), findsNothing, reason: 'the "/" and word put away');
    expect(find.text('Ask Taskiem'), findsWidgets);
    await t.tap(tile('Sell'));
    await settle(t);
    // The tool is in the message box: the whole sheet is See all.
    await t.tap(find.bySemanticsLabel('See all you sell'));
    await settle(t);
    expect(find.bySemanticsLabel('Search what you sell'), findsOneWidget);
    expect(find.text('Search sell'), findsNothing);
  });

  Future<void> shop(WidgetTester t, String whose) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-bayo');
    final chats = ChatsData(
      f.auth(
        also: (req) async {
          if (req.url.path.endsWith('/items') && req.url.path.startsWith('/v1/link-chats/')) {
            final j = f.json(req.url.path);
            return http.Response(jsonEncode({...j, 'whose': whose}), 200, headers: {'content-type': 'application/json'});
          }
          if (req.url.path == '/v1/supplier-prices') {
            final list = {'link': req.url.queryParameters['link'], 'business': 'Bayo Rice Mills', 'name': 'Wholesale', 'items': [{'item_id': 'rice', 'name': 'Ofada rice', 'unit': 'bag', 'price_kobo': 4500000, 'min_quantity': 1, 'available': true}]};
            return http.Response(jsonEncode({'suppliers': [list]}), 200, headers: {'content-type': 'application/json'});
          }
          return null;
        },
      ),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.name == 'Bayo Rice Mills');
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: ConversationScreen(data: ConversationData(chats, conv, follow: false)),
      ),
    );
    await settle(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    if (find.bySemanticsLabel('Buying').evaluate().isNotEmpty) await t.tap(find.bySemanticsLabel('Buying'));
    await settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Their shop, ')));
    await settle(t);
  }

  testWidgets('their shop, from a business that sells to us: the shop, to order from', (t) async {
    await shop(t, 'theirs');
    expect(find.textContaining(RegExp('^(Your|Their storefront) prices')), findsOneWidget);
    expect(find.bySemanticsLabel('Your bag, empty'), findsOneWidget);
    expect(find.bySemanticsLabel('List view: their prices as a list'), findsOneWidget);
  });

  testWidgets('their shop, from one that does not sell to us: the shop, to look around', (t) async {
    await shop(t, 'ours');
    expect(find.textContaining('You can look around.'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Your bag')), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^Add .* to the bag')), findsNothing);
  });

  testWidgets('Make one product: two chosen, then its form', (t) async {
    await taskiem(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    await t.tap(tile('Products'));
    await settle(t);
    // The tool is in the message box: the whole sheet is See all.
    await t.tap(find.bySemanticsLabel('See all products'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Make one product with sizes and colours'));
    await t.pump();
    expect(find.bySemanticsLabel('Choose at least two'), findsOneWidget);
    expect(t.getSemantics(find.bySemanticsLabel('Asun')).getSemanticsData().hasAction(SemanticsAction.tap), isTrue, reason: 'chosen with a screen reader too');
    await t.tap(find.bySemanticsLabel('Asun'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Afang soup and fufu'));
    await t.pump();
    await looks(t, 'tool-choose-sizes');
    await t.tap(find.bySemanticsLabel('Make one product of 2'));
    await settle(t);
    await looks(t, 'tool-make-one');
    expect(find.text('These 2 become one product’s sizes and colours. Each keeps its own stock, history and price.'), findsOneWidget);
  });
}
