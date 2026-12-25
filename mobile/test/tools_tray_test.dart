// The Tools tray (lib/chat/tools_tray.dart; docs/spec/mobile-app-look.md,
// "The Tools tray"): in the keyboard's place, the box never jumping as one
// gives way to the other; its tabs and pages by a press or a swipe; a
// topic's choices inside it; back, a pull down or a press on the chat.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';
import 'topics_stub.dart';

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

  Future<void> chat(WidgetTester t, {bool topics = true, double text = 1, Size size = const Size(390, 844), Map<String, Object?> who = const {}}) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    t.platformDispatcher.textScaleFactorTestValue = text;
    addTearDown(t.view.reset);
    addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
    said.clear();
    final f = Fixture('chat-tools');
    final prefs = Prefs(MemoryKeyStore());
    await t.runAsync(prefs.load);
    const json = {'content-type': 'application/json; charset=utf-8'};
    final auth = f.auth(
        also: (req) async {
          if (req.url.path == '/v1/chat/actions') return topics ? http.Response(jsonEncode(topicsAnswer), 200, headers: json) : http.Response('{}', 500, headers: json);
          if (req.url.path == '/v1/customers/chat-link') return http.Response(jsonEncode({'url': 'https://taskiem.com/c/ada'}), 200, headers: json);
          if (req.method == 'POST' && req.url.path == '/v1/taskiem-chat') {
            said.add(req.body);
            return http.Response(jsonEncode({'messages': <Object>[]}), 200, headers: json);
          }
          return null;
        },
    );
    if (who.isNotEmpty) auth.me = Me.fromJson({...f.json('/v1/me'), ...who});
    final chats = ChatsData(auth, now: () => f.at, prefs: prefs)..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
    await settle(t);
  }

  Finder tile(String name) => find.bySemanticsLabel(RegExp('^$name, '));
  late final box = find.bySemanticsLabel('Message to Taskiem');
  Future<void> open(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Open tools'));
    await settle(t);
  }

  testWidgets('under the box, the chat still over it; its pages swiped, its tabs pressed', (t) async {
    await chat(t);
    final was = t.getTopLeft(box).dy;
    await open(t);
    expect(t.getTopLeft(box).dy, closeTo(was - 300, 14), reason: 'the box moved up by the tray');
    expect(t.getTopLeft(tile('Sell')).dy, greaterThan(t.getBottomLeft(box).dy));
    expect(tile('Tasks'), findsNothing);
    await looks(t, 'tools-tray');
    await t.fling(tile('Products'), const Offset(-200, 0), 900);
    await settle(t);
    expect(tile('Tasks'), findsOneWidget);
    expect(tile('Sell'), findsNothing);
    await looks(t, 'tools-tray-more');
    // The words.
    await t.tap(find.bySemanticsLabel('Ask Taskiem').last);
    await settle(t);
    expect(find.text('Who owes you'), findsOneWidget);
    await looks(t, 'tools-tray-ask');
    await t.tap(find.bySemanticsLabel('Close tools'));
    await settle(t);
    expect(find.text('Who owes you'), findsNothing);
    expect(t.getTopLeft(box).dy, was);
    // Opened again on the tab used last.
    await open(t);
    expect(find.text('Who owes you'), findsOneWidget);
  });

  testWidgets('a topic opens its choices in the tray; back is the topics, then the chat; one pressed is said', (t) async {
    await chat(t);
    await open(t);
    await t.tap(find.bySemanticsLabel('Ask Taskiem').last);
    await settle(t);
    await t.tap(find.text('Riders'));
    await settle(t);
    expect(find.text('Add a rider'), findsOneWidget);
    expect(find.text('Who owes you'), findsNothing);
    await looks(t, 'tools-tray-riders');
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.text('Add a rider'), findsNothing);
    expect(find.text('Who owes you'), findsOneWidget);
    await t.tap(find.text('Riders'));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Riders. Back to all topics'));
    await settle(t);
    expect(find.text('Who owes you'), findsOneWidget);
    await t.binding.handlePopRoute();
    await settle(t);
    expect(find.bySemanticsLabel('Open tools'), findsOneWidget);
    await open(t);
    await t.tap(find.text('Riders'));
    await settle(t);
    await t.tap(find.text('Your riders, and who’s free'));
    await settle(t);
    expect(said.single, contains('act:riders.list'));
    expect(find.bySemanticsLabel('Open tools'), findsOneWidget, reason: 'the tray put away');
  });

  testWidgets('the topics not read: said, and asked for again', (t) async {
    await chat(t, topics: false);
    await open(t);
    await t.tap(find.bySemanticsLabel('Ask Taskiem').last);
    await settle(t);
    expect(find.text('This did not load.'), findsOneWidget);
    await t.tap(find.text('Try again'));
    await settle(t);
    expect(find.text('This did not load.'), findsOneWidget);
  });

  testWidgets('the keyboard and the tray in one place: the box never dips between them', (t) async {
    await chat(t);
    final rest = t.getTopLeft(box).dy;
    await t.showKeyboard(find.byType(EditableText).first);
    for (final h in [80.0, 200.0, 280.0, 320.0]) {
      t.view.viewInsets = FakeViewPadding(bottom: h);
      await t.pump(const Duration(milliseconds: 16));
    }
    await t.pumpAndSettle();
    final keys = t.getTopLeft(box).dy;
    expect(keys, lessThan(rest - 250));

    // The tools: the keyboard goes as a real one does, a step at a time.
    await t.tap(find.bySemanticsLabel('Open tools'));
    await t.pump();
    expect(FocusManager.instance.primaryFocus?.context?.findAncestorWidgetOfExactType<EditableText>(), isNull);
    var last = t.getTopLeft(box).dy;
    for (final h in [320.0, 300.0, 240.0, 150.0, 60.0, 0.0, 0.0, 0.0, 0.0]) {
      t.view.viewInsets = FakeViewPadding(bottom: h);
      await t.pump(const Duration(milliseconds: 40));
      final y = t.getTopLeft(box).dy;
      expect(y, greaterThanOrEqualTo(last - 0.5), reason: 'one way only, $h');
      expect(y, lessThan(rest - 200), reason: 'never down at the bottom, $h');
      last = y;
    }
    await t.pumpAndSettle();
    final tray = t.getTopLeft(box).dy;

    // The box pressed: the keyboard over the tray, then the tray gone.
    await t.tap(find.byType(EditableText).first);
    await t.pump();
    for (final h in [0.0, 60.0, 180.0, 280.0, 320.0, 320.0, 320.0, 320.0, 320.0, 320.0, 320.0, 320.0]) {
      t.view.viewInsets = FakeViewPadding(bottom: h);
      await t.pump(const Duration(milliseconds: 60));
      expect(t.getTopLeft(box).dy, inInclusiveRange(keys - 0.5, tray + 0.5), reason: '$h');
    }
    await t.pumpAndSettle();
    expect(t.getTopLeft(box).dy, keys);
    expect(tile('Sell'), findsNothing);
    t.view.viewInsets = FakeViewPadding.zero;
    await t.pumpAndSettle();
    expect(t.getTopLeft(box).dy, rest);
  });

  testWidgets('pulled down it goes, a little and it comes back; a press on the chat puts it away', (t) async {
    await chat(t);
    final rest = t.getTopLeft(box).dy;
    await open(t);
    final up = t.getTopLeft(box).dy;
    final g = await t.startGesture(t.getCenter(tile('Sell')));
    await g.moveBy(const Offset(0, 24));
    await g.moveBy(const Offset(0, 30));
    await t.pump();
    expect(t.getTopLeft(box).dy, greaterThan(up + 20), reason: 'with the finger');
    await t.pump(const Duration(milliseconds: 300));
    await g.up();
    await settle(t);
    expect(t.getTopLeft(box).dy, up);
    await t.fling(tile('Sell'), const Offset(0, 180), 1200);
    await settle(t);
    expect(t.getTopLeft(box).dy, rest);
    await open(t);
    await t.tapAt(const Offset(4, 300));
    await settle(t);
    expect(t.getTopLeft(box).dy, rest);
  });

  testWidgets('a school: its own tools first, then its invoices and money', (t) async {
    await chat(t, who: {'schools': true});
    await open(t);
    final names = ['Students', 'Record a payment', 'Debtors', 'Clearance', 'Invoices', 'Money', 'Customers', 'Bills'];
    for (final (i, n) in names.indexed) {
      expect(tile(n), findsOneWidget, reason: n);
      if (i > 0) expect(t.getTopLeft(tile(n)).dx > t.getTopLeft(tile(names[i - 1])).dx, i != 4, reason: n);
    }
    // A name of two lines is clear of the count under it.
    final name = t.getRect(find.text('Record a payment'));
    expect(name.height, greaterThan(25));
    expect(t.getTopLeft(find.text('1').at(1)).dy, greaterThan(name.bottom));
    await looks(t, 'tools-tray-school');
  });

  testWidgets('a staff member: Clock in, Clock out and Handover first', (t) async {
    final all = Fixture('chat-tools').json('/v1/me')['permissions'] as List;
    await chat(t, who: {'roles': ['shift_manager'], 'permissions': [for (final x in all) if (x != 'member.manage' && x != 'workflow.edit') x]});
    await open(t);
    expect(t.getTopLeft(tile('Clock in')).dx, lessThan(t.getTopLeft(tile('Clock out')).dx));
    expect(t.getTopLeft(tile('Clock out')).dx, lessThan(t.getTopLeft(tile('Handover')).dx));
    expect(t.getTopLeft(tile('Handover')).dx, lessThan(t.getTopLeft(tile('Sell')).dx));
    expect(t.getTopLeft(tile('Clock in')).dy, t.getTopLeft(tile('Sell')).dy);
    await looks(t, 'tools-tray-staff');
  });

  testWidgets('motion turned down on the phone: there at once, gone at once', (t) async {
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    await chat(t);
    final rest = t.getTopLeft(box).dy;
    await t.tap(find.bySemanticsLabel('Open tools'));
    await t.pump();
    expect(tile('Sell'), findsOneWidget);
    final up = t.getTopLeft(box).dy;
    expect(up, lessThan(rest - 200));
    await t.pump(const Duration(milliseconds: 200));
    expect(t.getTopLeft(box).dy, up);
    await t.tap(find.bySemanticsLabel('Close tools'));
    await t.pump();
    expect(t.getTopLeft(box).dy, rest);
  });

  testWidgets('"/" and a letter: one row over the box, the keyboard staying', (t) async {
    await chat(t);
    await t.enterText(box, '/s');
    await settle(t);
    expect(tile('Sell'), findsOneWidget);
    expect(t.getBottomLeft(tile('Sell')).dy, lessThanOrEqualTo(t.getTopLeft(box).dy));
    await looks(t, 'tools-find');
    await t.enterText(box, '/st');
    await settle(t);
    expect(tile('Sell'), findsNothing);
    await t.tap(tile('Stock'));
    await settle(t);
    expect(find.text('/st'), findsNothing);
    expect(find.bySemanticsLabel('Stock. Put it away'), findsOneWidget, reason: 'in the message box');
    expect(find.bySemanticsLabel('See all stock'), findsOneWidget);
  });

  testWidgets('a small phone at large text: every tool still reached', (t) async {
    await chat(t, text: 1.6, size: const Size(340, 640));
    await open(t);
    expect(t.takeException(), isNull);
    await t.ensureVisible(tile('Customers'));
    await t.pumpAndSettle();
    expect(tile('Customers').hitTestable(), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Ask Taskiem').last);
    await settle(t);
    await t.tap(find.text('Riders'));
    await settle(t);
    await t.ensureVisible(find.text('Offer every order to riders'));
    expect(t.takeException(), isNull);
  });
}
