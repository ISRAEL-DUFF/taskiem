// The microphone's menu (docs/spec/mobile-app-look.md, "The mic's menu";
// the founder's drawing, 9 December 2026): a tap on the bottom bar's
// microphone opens five round buttons in an arc over a dimmed page (Talk,
// To sort, Notes, Recordings, Settings), each opening its place; the ×,
// the dim and the back button close it; a hold records, menu or not.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';
import 'dart:ui' show SemanticsAction, Tristate;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/kit/arc_menu.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_list.dart';
import 'package:taskiem/voice/voice_mic.dart';
import 'package:taskiem/voice/voice_queue.dart';
import 'package:taskiem/voice/voice_settings.dart';

import 'guidelines.dart';
import 'lock_test.dart' show FakeUnlocker;
import 'looks.dart';
import 'support.dart';

/// A microphone that records: what was said comes back when let go.
class _Mic implements VoiceRecorder {
  /// Recordings kept (let go, not slid away), on every microphone.
  static var kept = 0;
  @override
  Future<bool> start() async => true;
  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => const Stream.empty();
  @override
  Future<Uint8List?> stop({required bool keep}) async {
    if (keep) kept++;
    return keep ? Uint8List(64) : null;
  }
  @override
  void dispose() {}
}

const _items = ['Talk', 'To sort', 'Notes', 'Recordings', 'Settings'];

void main() {
  setUpAll(loadFonts);

  Future<VoiceQueue> bar(WidgetTester t, {TkMode mode = TkMode.light, Size size = const Size(390, 844), int toSort = 0}) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    // What is recorded is on its way for good: sending is not what is
    // tested, and the fixture's own empty answer to it is no command.
    final auth = Fixture('chats').auth(also: (r) async => r.method == 'POST' && r.url.path == voiceApi ? await Completer<http.Response>().future : null);
    final q = VoiceQueue(auth)..toSort = toSort;
    await t.pumpWidget(
      TaskiemApp(
        mode: mode,
        home: HomeTabs(
          middle: VoiceMicButton(queue: q, where: () => 'today', recorder: _Mic.new),
          tabs: [
            (label: 'Chats', icon: 'b-chat', build: (_) => const SizedBox.expand()),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.expand()),
          ],
        ),
      ),
    );
    await t.pump();
    return q;
  }

  Future<void> done(WidgetTester t, VoiceQueue q) async {
    await t.pump(const Duration(seconds: 4));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  }

  Future<void> openMenu(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Voice'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 700));
  }

  bool expanded(WidgetTester t) => t.getSemantics(find.bySemanticsLabel('Voice')).flagsCollection.isExpanded == Tristate.isTrue;
  VoiceMicFace face(WidgetTester t) => t.widgetList<VoiceMicFace>(find.byType(VoiceMicFace)).last;

  testWidgets('the microphone: pine with a lime microphone in the light, lime in the dark; held, lime in both', (t) async {
    for (final mode in TkMode.values) {
      final q = await bar(t, mode: mode, size: const Size(390, 200));
      final k = TkTheme.tokens(t.element(find.byType(VoiceMicFace)));
      Color disc() => t.widgetList<Container>(find.descendant(of: find.byType(VoiceMicFace).last, matching: find.byType(Container))).map((c) => c.decoration).whereType<BoxDecoration>().firstWhere((d) => d.boxShadow != null).color!;
      expect(disc(), mode == TkMode.light ? k.brand : k.brandDark, reason: '$mode');
      if (mode == TkMode.light) await looks(t, 'bottom-bar');
      await done(t, q);
      await t.pumpWidget(TaskiemApp(mode: mode, home: const Center(child: VoiceMicFace(grow: 1))));
      expect(disc(), k.brandDark, reason: 'on the green sheet, $mode');
      await t.pumpWidget(const SizedBox());
    }
  });

  testWidgets('a tap opens the menu: five labelled round buttons in an arc above the microphone, the pill over them, the microphone an ×', (t) async {
    final q = await bar(t);
    final mic = t.getSemantics(find.bySemanticsLabel('Voice'));
    expect(mic.hint, 'Tap for the menu, hold to talk');
    expect(expanded(t), isFalse);
    expect(find.text('Talk'), findsNothing);
    await openMenu(t);
    expect(expanded(t), isTrue);
    final centre = t.getCenter(find.byType(VoiceMicFace).first);
    final rects = [for (final w in _items) t.getRect(find.bySemanticsLabel(w))];
    for (final (i, r) in rects.indexed) {
      expect(find.text(_items[i]), findsOneWidget);
      expect(t.getSemantics(find.bySemanticsLabel(_items[i])).flagsCollection.isButton, isTrue, reason: _items[i]);
      expect(r.width, greaterThanOrEqualTo(48));
      expect(r.height, greaterThanOrEqualTo(48));
      // The disc's centre on the arc, 128 from the microphone's.
      final disc = Offset(r.center.dx, r.top + tkArcDisc / 2);
      expect((disc - centre).distance, closeTo(tkArcRadius, 1.5), reason: _items[i]);
      expect(disc.dy, lessThan(centre.dy), reason: 'above the microphone');
    }
    // From the left round to the right: Talk first, Settings last; the
    // middle one straight above.
    for (var i = 1; i < rects.length; i++) {
      expect(rects[i].center.dx, greaterThan(rects[i - 1].center.dx));
    }
    expect(rects[2].center.dx, closeTo(centre.dx, 0.5));
    expect(t.getRect(find.text(voiceMenuHint)).bottom, lessThan(rects[2].top), reason: 'the pill above the arc');
    expect(face(t).open, 1, reason: 'the microphone shows an ×, lit over the dim');
    // Announced as a menu; the first item has the focus.
    final scope = t.getSemantics(find.bySemanticsLabel('Voice menu'));
    expect(scope.flagsCollection.scopesRoute, isTrue);
    expect(scope.flagsCollection.namesRoute, isTrue);
    expect(Focus.of(t.element(find.bySemanticsLabel('Talk'))).hasPrimaryFocus, isTrue);
    await expectPressable(t);
    await done(t, q);
  });

  testWidgets('mid-spring: each item a little after the one before, from the microphone out', (t) async {
    final q = await bar(t);
    await t.tap(find.bySemanticsLabel('Voice'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 120));
    final centre = t.getCenter(find.byType(VoiceMicFace).first);
    double out(String w) {
      final r = t.getRect(find.bySemanticsLabel(w));
      return (Offset(r.center.dx, r.top + tkArcDisc / 2) - centre).distance;
    }

    expect(out('Talk'), greaterThan(out('Settings')), reason: 'staggered: the first is further out');
    expect(out('Settings'), lessThan(tkArcRadius));
    await t.pumpAndSettle();
    expect(out('Settings'), closeTo(tkArcRadius, 1.5));
    await done(t, q);
  });

  testWidgets('the ×, a tap on the dim and the back button close it', (t) async {
    final q = await bar(t);
    // The ×: the microphone itself, through the dim.
    await openMenu(t);
    await t.tap(find.bySemanticsLabel('Voice'));
    await t.pumpAndSettle();
    expect(find.text('Talk'), findsNothing, reason: 'closed by the ×');
    expect(expanded(t), isFalse);
    expect(face(t).open, 0, reason: 'a microphone again');
    // The dim.
    await openMenu(t);
    await t.tapAt(const Offset(30, 120));
    await t.pumpAndSettle();
    expect(find.text('Talk'), findsNothing, reason: 'closed by the dim');
    // The back button: the menu, not the page under it.
    await openMenu(t);
    await t.binding.handlePopRoute();
    await t.pumpAndSettle();
    expect(find.text('Talk'), findsNothing, reason: 'closed by back');
    expect(find.byType(HomeTabs), findsOneWidget, reason: 'the page stays');
    expect(expanded(t), isFalse);
    // A screen reader's tap opens it too, and closes it.
    final node = t.getSemantics(find.bySemanticsLabel('Voice'));
    node.owner!.performAction(node.id, SemanticsAction.tap);
    await t.pumpAndSettle();
    expect(find.text('Talk'), findsOneWidget);
    node.owner!.performAction(node.id, SemanticsAction.tap);
    await t.pumpAndSettle();
    expect(find.text('Talk'), findsNothing);
    await done(t, q);
  });

  testWidgets('each item closes the menu and opens its place', (t) async {
    final q = await bar(t);
    NavigatorState nav() => t.state<NavigatorState>(find.byType(Navigator).first);

    // Talk: the sheet that listens until Done.
    await openMenu(t);
    await t.tap(find.text('Talk'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 400));
    expect(find.text('Talk'), findsNothing, reason: 'the menu closed');
    expect(find.text('Listening…'), findsOneWidget);
    expect(find.text('Stops by itself when you stop talking'), findsOneWidget);
    await t.tap(find.text('Cancel'));
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Listening…'), findsNothing);

    // To sort, Notes and Recordings: the Voice list on its tab.
    for (final (words, tab) in [('To sort', VoiceTab.toSort), ('Notes', VoiceTab.notes), ('Recordings', VoiceTab.all)]) {
      await openMenu(t);
      await t.tap(find.text(words));
      await t.pumpAndSettle();
      expect(find.bySemanticsLabel('Voice menu'), findsNothing, reason: 'the menu closed');
      expect(t.widget<VoiceListPage>(find.byType(VoiceListPage)).tab, tab, reason: words);
      nav().pop();
      await t.pumpAndSettle();
    }

    // Settings: Voice's settings.
    await openMenu(t);
    await t.tap(find.text('Settings'));
    await t.pumpAndSettle();
    expect(find.byType(VoiceSettingsPage), findsOneWidget);
    nav().pop();
    await t.pumpAndSettle();
    await done(t, q);
  });

  testWidgets('the list opens as Today’s Voice row opens it (voiceOpenList), when the app has set it', (t) async {
    final opened = <VoiceTab>[];
    voiceOpenList = opened.add;
    addTearDown(() => voiceOpenList = null);
    final q = await bar(t);
    for (final w in ['To sort', 'Notes', 'Recordings']) {
      await openMenu(t);
      await t.tap(find.text(w));
      await t.pumpAndSettle();
    }
    expect(opened, [VoiceTab.toSort, VoiceTab.notes, VoiceTab.all]);
    expect(find.byType(VoiceListPage), findsNothing);
    await done(t, q);
  });

  testWidgets('a hold with the menu open records at once: the menu goes', (t) async {
    final q = await bar(t);
    _Mic.kept = 0;
    await openMenu(t);
    final g = await t.startGesture(t.getCenter(find.byType(VoiceMicFace).first));
    await t.pump(const Duration(milliseconds: 700));
    await t.pump(const Duration(milliseconds: 400));
    expect(find.text('Talk'), findsNothing, reason: 'the menu closed');
    expect(find.text('Listening…'), findsOneWidget);
    expect(find.text('Let go to send'), findsOneWidget);
    expect((t.getCenter(find.text('Let go to send')).dy - t.getCenter(find.byType(VoiceMicFace).last).dy).abs(), lessThan(12), reason: 'in line with the microphone');
    await looks(t, 'voice-held-in-bar');
    await t.pump(const Duration(milliseconds: 1200));
    await g.up();
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pumpAndSettle();
    expect(find.text('Listening…'), findsNothing, reason: 'let go: sent');
    expect(_Mic.kept, 1, reason: 'what was said kept');
    expect(find.text('Talk'), findsNothing, reason: 'no menu after the hold');
    await done(t, q);
  });

  testWidgets('To sort: a red count of how many wait, said with the item; none with none', (t) async {
    var q = await bar(t, toSort: 3);
    await openMenu(t);
    final badge = find.descendant(of: find.bySemanticsLabel('To sort'), matching: find.text('3'));
    expect(badge, findsOneWidget);
    final pill = t.widget<Container>(find.ancestor(of: badge, matching: find.byType(Container)).first);
    expect((pill.decoration! as BoxDecoration).color, tkLight.danger);
    expect(t.getSemantics(find.bySemanticsLabel('To sort')).value, '3 to sort');
    await done(t, q);

    q = await bar(t);
    await openMenu(t);
    expect(find.descendant(of: find.bySemanticsLabel('To sort'), matching: find.byType(Text)), findsOneWidget, reason: 'only its words');
    expect(t.getSemantics(find.bySemanticsLabel('To sort')).value, isEmpty);
    await done(t, q);
  });

  testWidgets('less motion: no spring and no stagger; the items fade in where they sit', (t) async {
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    final q = await bar(t);
    await t.tap(find.bySemanticsLabel('Voice'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 60));
    final at = {for (final w in _items) w: t.getRect(find.bySemanticsLabel(w))};
    double shown(String w) => t.widget<Opacity>(find.ancestor(of: find.bySemanticsLabel(w), matching: find.byType(Opacity)).first).opacity;
    final first = shown('Talk');
    expect(first, inExclusiveRange(0, 1), reason: 'fading in');
    for (final w in _items) {
      expect(shown(w), closeTo(first, 0.001), reason: 'all at once: $w');
    }
    await t.pumpAndSettle();
    for (final w in _items) {
      expect(t.getRect(find.bySemanticsLabel(w)), at[w], reason: 'already in its place: $w');
      expect(shown(w), 1);
    }
    await done(t, q);
  });

  testWidgets('in the app: To sort counts what Today read, and opens the list as Today’s Voice row does', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    http.Response j(Object b) => http.Response(jsonEncode(b), 200, headers: {'content-type': 'application/json'});
    final auth = Fixture('chats').auth(also: (req) async {
      if (req.url.path == '/v1/voice/settings') return j({'on': true, 'available': true});
      if (req.url.path == voiceApi) return j({'commands': <Object>[], 'to_sort': 3});
      return null;
    });
    final prefs = await t.runAsync(() async {
      final p = Prefs(MemoryKeyStore());
      await p.load();
      return p;
    });
    await t.pumpWidget(TaskiemApp(auth: auth, unlocker: FakeUnlocker(), prefs: prefs));
    Future<void> go([int n = 10]) async {
      for (var i = 0; i < n; i++) {
        await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 20)));
        await t.pump(const Duration(milliseconds: 50));
      }
    }

    await go();
    await t.tap(find.text('Today').last);
    await go();
    await openMenu(t);
    expect(find.descendant(of: find.bySemanticsLabel('To sort'), matching: find.text('3')), findsOneWidget, reason: 'the count Today read');
    expect(t.getSemantics(find.bySemanticsLabel('To sort')).value, '3 to sort');
    await t.tap(find.text('To sort'));
    await go();
    final list = t.widget<VoiceListPage>(find.byType(VoiceListPage));
    expect(list.tab, VoiceTab.toSort);
    expect(list.onOpenPath, isNotNull, reason: 'the app’s own way (voiceOpenList), not a page of its own');
    await t.pumpWidget(const SizedBox());
    await go();
  });

  testWidgets('pictures: the menu open, light and dark, 360 and 390 wide', (t) async {
    for (final mode in TkMode.values) {
      for (final width in [360.0, 390.0]) {
        final q = await bar(t, mode: mode, size: Size(width, 800), toSort: 3);
        await openMenu(t);
        await snap(t, 'mic-arc-${mode.name}-${width.toInt()}');
        await done(t, q);
      }
    }
  });

  for (final width in [340.0, 360.0]) {
    testWidgets('on a phone $width wide with the text twice its size: the arc on the screen, nothing cut off', (t) async {
      t.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      final q = await bar(t, size: Size(width, 640), toSort: 12);
      await openMenu(t);
      for (final w in [..._items, voiceMenuHint]) {
        final r = t.getRect(find.text(w));
        expect(r.left, greaterThanOrEqualTo(0), reason: w);
        expect(r.right, lessThanOrEqualTo(width), reason: w);
        expect(r.top, greaterThanOrEqualTo(0), reason: w);
      }
      for (final w in _items) {
        final r = t.getRect(find.bySemanticsLabel(w));
        expect(r.left, greaterThanOrEqualTo(0), reason: w);
        expect(r.right, lessThanOrEqualTo(width), reason: w);
      }
      expect(t.takeException(), isNull);
      await expectPressable(t);
      await done(t, q);
    });
  }
}
