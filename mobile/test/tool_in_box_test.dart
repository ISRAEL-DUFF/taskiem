// A tool in the message box (lib/chat/tool_in_box.dart; docs/spec/
// mobile-app-look.md, "A tool in the message box"): pressed in the tray it
// is in the box, highlighted, a few of its things over it; typed after, it
// finds; its cross puts it away, the message being written still there; one
// of the business's own takes the words that fill its form.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/tool_in_box.dart';
import 'package:taskiem/chat/tools.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'made_tools_stub.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart';
import 'topics_stub.dart';

const _json = {'content-type': 'application/json; charset=utf-8'};

final _invoices = [
  {'id': 'i3', 'number': 'INV-0203', 'status': 'sent', 'customer': {'name': 'Bisi Okafor'}, 'total_kobo': 3500000, 'due_kobo': 3500000, 'due_on': '2030-11-20'},
  {'id': 'i2', 'number': 'INV-0197', 'status': 'paid', 'customer': {'name': 'Grace T.'}, 'total_kobo': 700000, 'due_kobo': 0},
  {'id': 'i1', 'number': 'INV-0188', 'status': 'overdue', 'customer': {'name': 'Suleiman'}, 'total_kobo': 4220000, 'due_kobo': 4220000, 'due_on': '2020-10-01'},
];

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pumpAndSettle();
  }

  final said = <String>[];

  Future<MadeServer> chat(WidgetTester t, {double text = 1, Size size = const Size(390, 844), TkMode mode = TkMode.light, bool still = false, Object? stock, List<String> saved = const [], Future<void>? savedAfter}) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    t.platformDispatcher.textScaleFactorTestValue = text;
    if (still) t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearAllTestValues);
    said.clear();
    final f = Fixture('chat-tools');
    final made = MadeServer();
    final auth = f.auth(
      also: (req) async {
        final p = req.url.path;
        if (p == '/v1/chat/actions') return http.Response(jsonEncode(topicsAnswer), 200, headers: _json);
        if (p == '/v1/saved' || p == '/v1/me/saved') {
          await savedAfter;
          return http.Response(jsonEncode({'saved': [if (p == '/v1/saved') for (final n in saved) savedThing(n, 'business', 'bank_account', n, 'Our account', 'Zenith ••7890', {'bank_name': 'Zenith Bank'})], 'limit': 500}), 200, headers: _json);
        }
        if (p == '/v1/invoices') return http.Response(jsonEncode({'invoices': _invoices}), 200, headers: _json);
        if (p == '/v1/stock' && stock != null) return stock is int ? http.Response('{}', stock, headers: _json) : http.Response(jsonEncode(stock), 200, headers: _json);
        if (req.method == 'POST' && p == '/v1/taskiem-chat') {
          said.add(req.body);
          return http.Response(jsonEncode({'messages': <Object>[]}), 200, headers: _json);
        }
        return made.call(req);
      },
    );
    final chats = ChatsData(auth, now: () => f.at)..load();
    await t.pumpWidget(TaskiemApp(mode: mode, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
    return made;
  }

  Finder tile(String name) => find.bySemanticsLabel(RegExp('^$name(, |\$)'));
  Finder chip(String name) => find.bySemanticsLabel('$name. Put it away');
  Finder row(String name) => find.bySemanticsLabel(RegExp('^$name, '));
  late final box = find.bySemanticsLabel('Message to Taskiem');
  Future<void> press(WidgetTester t, String name) async {
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    await t.tap(tile(name));
    await settle(t);
  }

  String words(WidgetTester t) => t.widget<EditableText>(find.byType(EditableText).first).controller.text;

  testWidgets('pressed, it is in the box with a few of its things; typed, it finds; the cross puts it away, the message kept', (t) async {
    await chat(t);
    await t.enterText(box, 'Good morning');
    await settle(t);
    await press(t, 'Products');
    expect(chip('Products'), findsOneWidget);
    expect(tile('Sell'), findsNothing, reason: 'the tray put away');
    expect(find.text('Type to find'), findsOneWidget);
    expect(find.textContaining('Products  34', findRichText: true), findsOneWidget);
    expect(find.bySemanticsLabel('Attach'), findsNothing);
    expect(find.bySemanticsLabel('Take a photo'), findsNothing);
    expect(find.bySemanticsLabel('Record a voice note'), findsOneWidget);
    await looks(t, 'box-products');
    await t.enterText(find.bySemanticsLabel('Find in Products'), 'jol');
    await settle(t);
    expect(find.textContaining(RegExp(r'\d found'), findRichText: true), findsOneWidget);
    expect(find.text('Asun'), findsNothing);
    expect(find.bySemanticsLabel('Send'), findsNothing, reason: 'nothing to send');
    await looks(t, 'box-products-find');
    await t.enterText(find.bySemanticsLabel('Find in Products'), 'zzz');
    await settle(t);
    expect(find.text('Nothing matches “zzz”.'), findsOneWidget);
    await t.tap(chip('Products'));
    await settle(t);
    expect(chip('Products'), findsNothing);
    expect(find.bySemanticsLabel('See all products'), findsNothing);
    expect(words(t), 'Good morning');
    expect(find.bySemanticsLabel('Attach'), findsOneWidget);
    expect(said, isEmpty);
  });

  testWidgets('one of its things opens as its sheet does, and the tool is still there after; See all, the whole sheet; Add, its form', (t) async {
    await chat(t);
    await press(t, 'Products');
    await t.enterText(find.bySemanticsLabel('Find in Products'), 'asun');
    await settle(t);
    await t.tap(row('Asun'));
    await settle(t);
    expect(find.bySemanticsLabel('Save changes'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Close'));
    await settle(t);
    expect(chip('Products'), findsOneWidget);
    expect(words(t), 'asun');
    await t.tap(find.bySemanticsLabel('See all products'));
    await settle(t);
    expect(find.bySemanticsLabel('Search products'), findsOneWidget);
    expect(find.bySemanticsLabel('Low stock · 5'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Close'));
    await settle(t);
    expect(chip('Products'), findsNothing);
    await press(t, 'Products');
    await t.tap(find.bySemanticsLabel('Add product'));
    await settle(t);
    expect(find.bySemanticsLabel('Search products'), findsNothing);
    expect(find.text('Add product'), findsWidgets);
  });

  testWidgets('Sell: what is pressed is on the sale already, first in the list', (t) async {
    await chat(t);
    await press(t, 'Sell');
    expect(find.textContaining('to sell', findRichText: true), findsOneWidget);
    await looks(t, 'box-sell');
    await t.enterText(find.bySemanticsLabel('Find in Sell'), 'zobo');
    await settle(t);
    final name = t.getSemantics(row('Zobo.*').first).label.split(',').first;
    await t.tap(row('Zobo.*').first);
    await settle(t);
    expect(find.text('1 thing'), findsOneWidget);
    expect(find.text(name), findsWidgets);
    expect(find.bySemanticsLabel('Next'), findsOneWidget);
    await looks(t, 'box-sell-opened');
  });

  testWidgets('Invoices: who owes first, the most late before the rest', (t) async {
    await chat(t, mode: TkMode.dark);
    await press(t, 'Invoices');
    expect(find.textContaining('Invoices  2 owed', findRichText: true), findsOneWidget);
    final late = t.getTopLeft(find.text('Suleiman')).dy, due = t.getTopLeft(find.text('Bisi Okafor')).dy, paid = t.getTopLeft(find.text('Grace T.')).dy;
    expect(late, lessThan(due));
    expect(due, lessThan(paid));
    expect(find.textContaining('days late'), findsOneWidget);
    expect(find.text('Due 20 Nov'), findsOneWidget);
    expect(find.bySemanticsLabel('New invoice'), findsOneWidget);
  });

  testWidgets('one of the business’s own: said, and Send opens its form filled in; nothing is started or sent', (t) async {
    final server = await chat(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Yours'));
    await settle(t);
    await t.tap(tile('Log an expense'));
    await settle(t);
    expect(chip('Log an expense'), findsOneWidget);
    expect(t.widget<EditableText>(find.byType(EditableText).first).focusNode.hasFocus, isTrue);
    await t.enterText(find.bySemanticsLabel('What to say to Log an expense'), '4500 diesel');
    await settle(t);
    await looks(t, 'box-own-tool');
    await t.tap(find.bySemanticsLabel('Send'));
    await settle(t);
    expect(find.text('/expense'), findsOneWidget, reason: 'its sheet');
    expect(server.sent.map((s) => '${s.method} ${s.path}'), ['POST /v1/tools/expense/read']);
    expect(server.sent.single.body, {'text': '4500 diesel'});
    expect(said, isEmpty);
    t.state<NavigatorState>(find.byType(Navigator).first).pop();
    await settle(t);
    expect(words(t), '4500 diesel', reason: 'not run: the words wait');
    // The form itself, for who would rather.
    await t.tap(find.bySemanticsLabel('Open the form'));
    await settle(t);
    expect(find.text('/expense'), findsOneWidget);
    t.state<NavigatorState>(find.byType(Navigator).first).pop();
    await settle(t);
    // Put away: what was said is the message.
    await t.tap(chip('Log an expense'));
    await settle(t);
    expect(words(t), '4500 diesel');
  });

  Future<void> sayTo(WidgetTester t, String words) async {
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Yours'));
    await settle(t);
    await t.tap(tile('Log an expense'));
    await settle(t);
    await t.enterText(find.bySemanticsLabel('What to say to Log an expense'), words);
    await settle(t);
  }

  testWidgets('what was said to the business’s own tool is the message, whichever way the tool goes: its cross, the phone’s back, another tool', (t) async {
    await chat(t);
    TextSelection caret() => t.widget<EditableText>(find.byType(EditableText).first).controller.selection;
    final ways = <String, Future<void> Function()>{
      'its cross': () => t.tap(chip('Log an expense')),
      'back': () => t.binding.handlePopRoute(),
      'another tool': () async {
        await press(t, 'Products');
        await t.tap(chip('Products'));
      },
    };
    for (final MapEntry(:key, value: go) in ways.entries) {
      await sayTo(t, '4500 diesel');
      await go();
      await settle(t);
      expect(chip('Log an expense'), findsNothing, reason: key);
      expect(words(t), '4500 diesel', reason: key);
      expect(caret(), const TextSelection.collapsed(offset: 11), reason: '$key: typed on after it');
      await t.enterText(box, '');
      await settle(t);
    }
  }, variant: TargetPlatformVariant.only(TargetPlatform.android));

  testWidgets('a long sentence at large text on a small phone, the keyboard up: Send stays over the keys', (t) async {
    await chat(t, text: 2, size: const Size(340, 640), still: true);
    const long = '4500 diesel for the generator at the shop in Yaba and also the one at home, paid by Tunde in cash this morning before we opened up for the day';
    await sayTo(t, long);
    t.view.viewInsets = const FakeViewPadding(bottom: 260);
    await settle(t);
    expect(t.takeException(), isNull);
    expect(t.getRect(find.bySemanticsLabel('Send')).bottom, lessThanOrEqualTo(380));
    await t.tap(chip('Log an expense'));
    await settle(t);
    expect(words(t), long);
    expect(t.takeException(), isNull);
    expect(t.getRect(find.bySemanticsLabel('Send')).bottom, lessThanOrEqualTo(380));
  });

  testWidgets('"/" and a tool’s name is the tool’s, though something saved starts so; no tool’s, the saved thing’s', (t) async {
    final read = Completer<void>();
    await chat(t, saved: ['mumsie', 'sellotape-man'], savedAfter: read.future);
    final saved = find.textContaining('mumsie', findRichText: true), none = find.textContaining('No tool called');
    await t.enterText(box, '/mum');
    await settle(t);
    expect(none, findsOneWidget);
    // Read now: in the other's place, not over it.
    read.complete();
    await settle(t);
    expect(saved, findsOneWidget);
    expect(none, findsNothing);
    await t.enterText(box, '/sell');
    await settle(t);
    expect(tile('Sell'), findsOneWidget);
    expect(find.textContaining('sellotape', findRichText: true), findsNothing);
    // In a message going on, "/" finds no tools: the saved thing it is.
    await t.enterText(box, 'pay /sell');
    await settle(t);
    expect(find.textContaining('sellotape', findRichText: true), findsOneWidget);
  });

  testWidgets('"/" and a word: the one pressed is in the box, the keyboard still up', (t) async {
    await chat(t);
    await t.enterText(box, '/prod');
    await settle(t);
    await t.tap(tile('Products'));
    await settle(t);
    expect(chip('Products'), findsOneWidget);
    expect(words(t), '');
    expect(t.widget<EditableText>(find.byType(EditableText).first).focusNode.hasFocus, isTrue);
    // Delete with nothing typed after it: it goes.
    await t.sendKeyEvent(LogicalKeyboardKey.backspace);
    await settle(t);
    expect(chip('Products'), findsNothing);
    expect(words(t), '', reason: 'the "/" word went');
  });

  testWidgets('the tray again: the tool waits under it, another takes its place; a press on the chat and the phone’s back put it away', (t) async {
    await chat(t);
    await press(t, 'Products');
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    expect(find.bySemanticsLabel('See all products'), findsNothing);
    expect(chip('Products'), findsOneWidget);
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.bySemanticsLabel('See all products'), findsOneWidget, reason: 'back put only the tray away');
    await press(t, 'Stock');
    expect(chip('Products'), findsNothing);
    expect(chip('Stock'), findsOneWidget);
    await t.tapAt(const Offset(195, 200));
    await settle(t);
    expect(chip('Stock'), findsNothing);
    await press(t, 'Stock');
    await t.binding.handlePopRoute();
    await settle(t);
    expect(chip('Stock'), findsNothing);
    expect(find.byType(TaskiemScreen), findsOneWidget, reason: 'still in the chat');
  }, variant: TargetPlatformVariant.only(TargetPlatform.android));

  testWidgets('nothing to find: it opens at once; not loaded: said, and tried again', (t) async {
    await chat(t, stock: {'items': <Object>[]});
    await press(t, 'Products');
    expect(chip('Products'), findsNothing);
    expect(find.text('No products yet'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Close'));
    await settle(t);
    await press(t, 'Customers');
    expect(chip('Customers'), findsNothing);
  });

  testWidgets('a list that did not load', (t) async {
    await chat(t, stock: 500);
    await press(t, 'Products');
    expect(find.text('Your products could not be loaded.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Try again'));
    await settle(t);
    expect(find.text('Your products could not be loaded.'), findsOneWidget);
  });

  testWidgets('it glides from its tile into the box, once; with motion off it is there at once', (t) async {
    await chat(t);
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
    await t.tap(tile('Products'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 60));
    await t.pump(const Duration(milliseconds: 60));
    final ghost = find.descendant(of: find.byType(Overlay), matching: find.text('Products'));
    expect(ghost, findsWidgets);
    expect(t.takeException(), isNull);
    // Put away while still on its way: nothing is left behind.
    t.state<State>(find.byType(HeldBox));
    await settle(t);
    await t.tap(chip('Products'));
    await t.pump(const Duration(milliseconds: 50));
    await settle(t);
    expect(find.text('Products'), findsNothing);
  });

  testWidgets('a small phone at large text, dark, the keyboard up; and with motion off', (t) async {
    await chat(t, text: 2, size: const Size(340, 640), mode: TkMode.dark, still: true);
    await press(t, 'Products');
    expect(chip('Products'), findsOneWidget);
    expect(t.takeException(), isNull);
    await t.showKeyboard(find.byType(EditableText).first);
    t.view.viewInsets = const FakeViewPadding(bottom: 260);
    await settle(t);
    expect(t.takeException(), isNull);
    expect(chip('Products'), findsOneWidget);
    await t.tap(chip('Products'));
    await settle(t);
    expect(chip('Products'), findsNothing);
  });

  test('what each list says of its things', () {
    final now = DateTime(2026, 12, 25);
    ToolRow r(String key, Map<String, dynamic> x, String list) => tools.firstWhere((t) => t.key == key).rows({list: [x]}).single;
    expect(
      foundRow('bills', r('bills', {'id': 'b', 'reference': 'B-22', 'supplier_name': 'Bayo', 'status': 'open', 'amount_kobo': 500000, 'due_kobo': 200000, 'due_on': '2026-12-30'}, 'bills'), now),
      (name: 'Bayo', sub: 'B-22 · due 30 Dec', amount: '₦2,000', state: 'To pay', warn: true),
    );
    expect(
      foundRow('orders', r('orders', {'id': 'o', 'order_reference': 'P-7K', 'buyer_name': 'Bayo', 'status': 'received', 'total_kobo': 4100000}, 'orders'), now),
      (name: 'Bayo', sub: 'P-7K', amount: '₦41,000', state: 'New', warn: false),
    );
    expect(
      foundRow('invoices', r('invoices', {'id': 'i', 'number': 'INV-1', 'status': 'part_paid', 'customer': {'name': 'Ada'}, 'total_kobo': 500000, 'due_kobo': 100000, 'due_on': '2026-12-24'}, 'invoices'), now),
      (name: 'Ada', sub: 'INV-1 · Part-paid', amount: '₦1,000', state: '1 day late', warn: true),
    );
    expect(
      foundRow('money', r('money', {'id': 'm', 'kind': 'expense', 'description': 'Diesel', 'direction': 'out', 'amount_kobo': 450000, 'when': '2026-12-24T10:00:00Z'}, 'entries'), now),
      (name: 'Diesel', sub: 'Expense · 24 Dec', amount: '−₦4,500', state: '', warn: false),
    );
  });
}
