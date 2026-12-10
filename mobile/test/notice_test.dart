// The notice (showTkToast) and the tip over a button (showTkTip): a
// compact dark pill, centred just above the bottom bar, gone after 3 s (6 s
// for an error), put away by a swipe or a tap, one at a time; the
// tip in a bubble pointing at its button (docs/spec/mobile-app-look.md,
// "The notice and the tip").


import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/modal.dart';
import 'package:taskiem/kit/notice.dart' show TkTipPressState;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

void main() {
  setUpAll(loadFonts);

  late BuildContext ctx;
  Future<void> open(WidgetTester t, {TkMode mode = TkMode.light}) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    t.view.padding = const FakeViewPadding(bottom: 24);
    addTearDown(t.view.reset);
    await t.pumpWidget(
      TaskiemApp(
        mode: mode,
        home: HomeTabs(
          tabs: [
            (label: 'Chats', icon: 'b-chat', build: (c) {
              ctx = c;
              return const SizedBox.expand();
            }),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.expand()),
          ],
        ),
      ),
    );
    await t.pump();
  }

  Finder pill(String words) => find.ancestor(of: find.text(words), matching: find.byWidgetPredicate((w) => w is Container && w.decoration is BoxDecoration && (w.decoration! as BoxDecoration).borderRadius != null)).first;

  testWidgets('a dark pill, as wide as its words, centred just above the bottom bar; no ×', (t) async {
    await open(t);
    showTkToast(ctx, 'Saved');
    await t.pump();
    await t.pump(const Duration(milliseconds: 300));
    final box = t.widget<Container>(pill('Saved')).decoration! as BoxDecoration;
    expect(box.color, tkLight.toastBg);
    expect(box.border, isNull);
    final words = t.widget<Text>(find.text('Saved'));
    expect(words.style!.color, tkLight.toastText);
    expect(words.style!.fontSize, 14.5);
    expect(find.text('×'), findsNothing);
    final r = t.getRect(pill('Saved'));
    expect(r.width, lessThan(200), reason: 'only as wide as its words');
    expect(r.center.dx, closeTo(195, 1), reason: 'centred');
    expect(r.height, greaterThanOrEqualTo(48));
    final bar = t.getRect(find.bySemanticsLabel('Chats').last);
    expect(r.bottom, lessThan(bar.top), reason: 'above the bar');
    expect(bar.top - r.bottom, lessThan(32), reason: 'just above it');
    expect(find.bySemanticsLabel('Dismiss'), findsOneWidget, reason: 'a screen reader can put it away');
    expect(t.getSemantics(find.bySemanticsLabel('Dismiss')).rect.height, greaterThanOrEqualTo(48), reason: '48 to a finger');
  });

  testWidgets('in the dark the pill is a raised grey', (t) async {
    await open(t, mode: TkMode.dark);
    showTkToast(ctx, 'Saved');
    await t.pump(const Duration(milliseconds: 300));
    expect((t.widget<Container>(pill('Saved')).decoration! as BoxDecoration).color, tkDark.toastBg);
  });

  testWidgets('a plain notice goes after 3 s, an error after 6 s', (t) async {
    await open(t);
    showTkToast(ctx, 'Saved');
    await t.pump();
    await t.pump(const Duration(milliseconds: 2900));
    expect(find.text('Saved'), findsOneWidget);
    await t.pump(const Duration(milliseconds: 200));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Saved'), findsNothing);

    showTkToast(ctx, 'Could not save.', error: true);
    await t.pump();
    await t.pump(const Duration(milliseconds: 300));
    expect(find.byType(Semantics), findsWidgets);
    await t.pump(const Duration(milliseconds: 5500));
    expect(find.text('Could not save.'), findsOneWidget, reason: 'an error stays longer');
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Could not save.'), findsNothing);
  });

  testWidgets('a swipe down or sideways puts it away, and a tap on its words', (t) async {
    await open(t);
    showTkToast(ctx, 'Saved');
    await t.pump(const Duration(milliseconds: 300));
    await t.drag(find.text('Saved'), const Offset(0, 60));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Saved'), findsNothing, reason: 'swiped down');

    showTkToast(ctx, 'Sent');
    await t.pump(const Duration(milliseconds: 300));
    await t.drag(find.text('Sent'), const Offset(-120, 0));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Sent'), findsNothing, reason: 'swiped aside');

    showTkToast(ctx, 'Copied');
    await t.pump(const Duration(milliseconds: 300));
    await t.drag(find.text('Copied'), const Offset(30, 0));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Copied'), findsOneWidget, reason: 'a small move puts it back');
    await t.tap(find.text('Copied'));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Copied'), findsNothing, reason: 'tapped');

    showTkToast(ctx, 'Kept');
    await t.pump(const Duration(milliseconds: 300));
    await t.tap(find.bySemanticsLabel('Dismiss'));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('Kept'), findsNothing, reason: 'Dismiss');
  });

  testWidgets('a second notice takes the place of the first', (t) async {
    await open(t);
    showTkToast(ctx, 'First');
    await t.pump(const Duration(milliseconds: 300));
    showTkToast(ctx, 'Second');
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('First'), findsNothing);
    expect(find.text('Second'), findsOneWidget);
    await t.pump(const Duration(seconds: 4));
    expect(find.text('Second'), findsNothing);
  });

  testWidgets('an action: bold lime words at the end; it runs and closes the notice', (t) async {
    await open(t);
    var undone = 0;
    showTkToast(ctx, 'Invoice sent', action: 'Undo', onAction: () => undone++);
    await t.pump(const Duration(milliseconds: 300));
    final undo = t.widget<Text>(find.text('Undo'));
    expect(undo.style!.color, tkLight.toastAction);
    expect(undo.style!.fontWeight, FontWeight.w700);
    expect(undo.style!.decoration, isNot(TextDecoration.underline));
    final room = t.getSemantics(find.bySemanticsLabel('Undo')).rect;
    expect(room.height, greaterThanOrEqualTo(48));
    await t.tap(find.text('Undo'));
    await t.pump(const Duration(milliseconds: 300));
    expect(undone, 1);
    expect(find.text('Invoice sent'), findsNothing);
  });

  testWidgets('an error: the same pill with the red mark in front', (t) async {
    await open(t);
    showTkToast(ctx, 'Could not save.', error: true);
    await t.pump(const Duration(milliseconds: 300));
    expect((t.widget<Container>(pill('Could not save.')).decoration! as BoxDecoration).color, tkLight.toastBg);
    expect(find.descendant(of: pill('Could not save.'), matching: find.byWidgetPredicate((w) => w.runtimeType.toString() == 'TkIcon')), findsOneWidget);
    await t.pump(const Duration(seconds: 7));
  });

  testWidgets('reduce motion: it is there at once, a live region', (t) async {
    final h = t.ensureSemantics();
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    await open(t);
    showTkToast(ctx, 'Saved');
    await t.pump();
    expect(find.ancestor(of: find.text('Saved'), matching: find.byType(Opacity)).evaluate().map((e) => (e.widget as Opacity).opacity), everyElement(1.0));
    expect(t.getSemantics(find.bySemanticsLabel('Saved')).flagsCollection.isLiveRegion, isTrue);
    h.dispose();
    await t.pump(const Duration(seconds: 4));
  });

  // The tip over a button (the kit's; the microphone's tap now opens its
  // menu, voice_menu_test.dart): a bubble pointing at the button, with a
  // pressing finger, gone by itself or at a touch.
  const tipWords = 'Hold to talk, let go to send';
  final tipLink = LayerLink();
  Future<void> tipButton(WidgetTester t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: Align(
          alignment: Alignment.bottomCenter,
          child: Padding(
            padding: const EdgeInsets.only(bottom: 20),
            child: Builder(
              builder: (c) {
                ctx = c;
                return CompositedTransformTarget(link: tipLink, child: const SizedBox.square(dimension: 56));
              },
            ),
          ),
        ),
      ),
    );
    await t.pump();
  }

  test('the pressing finger is down at 40 % of its loop and up at its ends', () {
    expect(TkTipPressState.pressAt(0.4), closeTo(1, 0.001), reason: 'pressed down at 40 %');
    expect(TkTipPressState.pressAt(0), 0);
    expect(TkTipPressState.pressAt(1), closeTo(0, 0.001));
  });

  testWidgets('a tip: a bubble just above the button, pointing at it, with a pressing finger; gone by itself or at a touch', (t) async {
    final h = t.ensureSemantics();
    await tipButton(t);
    final button = t.getRect(find.byType(CompositedTransformTarget));
    showTkTip(ctx, link: tipLink, text: tipWords, press: true);
    await t.pump();
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(tipWords), findsOneWidget);
    final tip = t.getRect(find.text(tipWords));
    expect(tip.bottom, lessThan(button.top), reason: 'above the button');
    expect(button.top - tip.bottom, lessThan(40), reason: 'just above it');
    final pill = t.getRect(find.byType(TkTipPress)).expandToInclude(tip);
    expect((pill.center.dx - button.center.dx).abs(), lessThan(1), reason: 'pointing at it');
    expect(t.getRect(find.byType(TkTipPress)).right, lessThan(tip.left), reason: 'the pressing finger before the words');
    expect(t.state<TkTipPressState>(find.byType(TkTipPress)).pressing, isTrue);
    expect(t.getSemantics(find.bySemanticsLabel(tipWords)).flagsCollection.isLiveRegion, isTrue);
    await t.pump(const Duration(milliseconds: 2200));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(tipWords), findsNothing, reason: 'gone by itself');

    showTkTip(ctx, link: tipLink, text: tipWords, press: true);
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(tipWords), findsOneWidget);
    await t.tapAt(const Offset(195, 200));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(tipWords), findsNothing, reason: 'a touch elsewhere');
    h.dispose();
  });

  testWidgets('a tip with less motion: there at once, a still finger, gone at once', (t) async {
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    final h = t.ensureSemantics();
    await tipButton(t);
    showTkTip(ctx, link: tipLink, text: tipWords, press: true);
    await t.pump();
    expect(find.text(tipWords), findsOneWidget);
    expect(find.ancestor(of: find.text(tipWords), matching: find.byType(Opacity)).evaluate().map((e) => (e.widget as Opacity).opacity), everyElement(1.0), reason: 'at once');
    expect(t.state<TkTipPressState>(find.byType(TkTipPress)).pressing, isFalse, reason: 'the finger still');
    expect(t.getSemantics(find.bySemanticsLabel(tipWords)).flagsCollection.isLiveRegion, isTrue);
    await t.pump(const Duration(milliseconds: 2500));
    await t.pump();
    expect(find.text(tipWords), findsNothing, reason: 'gone at once');
    h.dispose();
  });
}
