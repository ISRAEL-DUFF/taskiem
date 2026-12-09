// The notice (showTkToast) and the tip over a button (showTkTip): a
// compact dark pill, centred just above the bottom bar, gone after 3 s (6 s
// for an error), put away by a swipe or a tap, one at a time; the
// microphone's tip in a bubble pointing at it (docs/spec/mobile-app-look.md,
// "The notice and the tip").

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/kit/modal.dart';
import 'package:taskiem/kit/notice.dart' show TkTipPressState;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_mic.dart';
import 'package:taskiem/voice/voice_queue.dart';

import 'support.dart';

/// A microphone that may not be used: a hold asks nothing of the phone.
class _NoMic implements VoiceRecorder {
  @override
  Future<bool> start() async => false;
  @override
  Stream<void> get interrupted => const Stream.empty();
  @override
  Stream<double> get level => const Stream.empty();
  @override
  Future<Uint8List?> stop({required bool keep}) async => null;
  @override
  void dispose() {}
}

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

  testWidgets('the microphone: a tap shows the bubble over it, then it goes; a hold does not', (t) async {
    final h = t.ensureSemantics();
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final q = VoiceQueue(Fixture('chats').auth());
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          middle: VoiceMicButton(queue: q, where: () => 'today', recorder: _NoMic.new),
          tabs: [
            (label: 'Chats', icon: 'b-chat', build: (_) => const SizedBox.expand()),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.expand()),
          ],
        ),
      ),
    );
    await t.pump();
    await t.tap(find.bySemanticsLabel('Talk to Taskiem'));
    await t.pump();
    // Once the microphone's shake is over (half a second).
    await t.pump(const Duration(milliseconds: 600));
    expect(find.text(voiceHoldTip), findsOneWidget);
    final tip = t.getRect(find.text(voiceHoldTip));
    final mic = t.getRect(find.byType(VoiceMicFace));
    expect(tip.bottom, lessThan(mic.top), reason: 'above the microphone');
    expect(mic.top - tip.bottom, lessThan(40), reason: 'just above it');
    final pill = t.getRect(find.byType(TkTipPress)).expandToInclude(tip);
    expect((pill.center.dx - mic.center.dx).abs(), lessThan(1), reason: 'pointing at it');
    expect(t.getRect(find.byType(TkTipPress)).right, lessThan(tip.left), reason: 'the pressing finger before the words');
    expect(t.getSemantics(find.bySemanticsLabel(voiceHoldTip)).flagsCollection.isLiveRegion, isTrue);
    await t.pump(const Duration(milliseconds: 2200));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(voiceHoldTip), findsNothing, reason: 'gone by itself');

    // Shown again by a tap; a touch anywhere puts it away.
    await t.tap(find.bySemanticsLabel('Talk to Taskiem'));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(voiceHoldTip), findsOneWidget);
    await t.tapAt(const Offset(195, 200));
    await t.pump(const Duration(milliseconds: 300));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(voiceHoldTip), findsNothing, reason: 'a touch elsewhere');

    // Held: no tip.
    final g = await t.startGesture(t.getCenter(find.bySemanticsLabel('Talk to Taskiem')));
    await t.pump(const Duration(milliseconds: 700));
    expect(find.text(voiceHoldTip), findsNothing, reason: 'a hold shows no tip');
    await g.up();
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pump(const Duration(seconds: 3));
    expect(find.text(voiceHoldTip), findsNothing);
    h.dispose();
    await t.pumpWidget(const SizedBox());
    q.dispose();
  });

  // A tap of the microphone shows how, as WhatsApp's voice-note button: it
  // shakes, a ring pulses out of it twice, and the tip rises with a
  // pressing finger; nothing at the bottom of the screen.
  Future<VoiceQueue> mic(WidgetTester t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final q = VoiceQueue(Fixture('chats').auth());
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          middle: VoiceMicButton(queue: q, where: () => 'today', recorder: _NoMic.new),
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

  /// The microphone's shake: the transform right round its face.
  Matrix4 shake(WidgetTester t) => t.widget<Transform>(find.ancestor(of: find.byType(VoiceMicFace), matching: find.byType(Transform)).first).transform;
  double ringAt(WidgetTester t) => t.widget<VoiceMicRing>(find.byType(VoiceMicRing)).at;
  Future<void> done(WidgetTester t, VoiceQueue q) async {
    await t.pump(const Duration(seconds: 4));
    await t.pumpWidget(const SizedBox());
    q.dispose();
  }

  test('the shake is at rest at both ends and swings at its peaks', () {
    expect(voiceShakeAt(0), (dx: 0.0, turn: 0.0, scale: 1.0));
    expect(voiceShakeAt(1), (dx: 0.0, turn: 0.0, scale: 1.0));
    final first = voiceShakeAt(0.15);
    expect(first.dx, closeTo(-6, 0.01));
    expect(first.turn, closeTo(-8 * 3.14159265 / 180, 0.001));
    expect(first.scale, closeTo(1.04, 0.001));
    expect(voiceShakeAt(0.30).dx, closeTo(6, 0.01));
    expect(voiceShakeAt(0.75).dx, closeTo(-2, 0.01));
    expect(VoiceMicRing.ringAt(0), isNull);
    expect(VoiceMicRing.ringAt(1), isNull);
    expect(VoiceMicRing.ringAt(0.001)!.opacity, closeTo(0.7, 0.01));
    expect(VoiceMicRing.ringAt(0.4999)!.scale, closeTo(1.9, 0.01), reason: 'the first ring out');
    expect(VoiceMicRing.ringAt(0.5001)!.scale, closeTo(1, 0.01), reason: 'the second starts again');
    expect(TkTipPressState.pressAt(0.4), closeTo(1, 0.001), reason: 'pressed down at 40 %');
    expect(TkTipPressState.pressAt(0), 0);
    expect(TkTipPressState.pressAt(1), closeTo(0, 0.001));
  });

  testWidgets('the microphone: a tap shakes it, pulses a ring and shows the tip with a pressing finger; then all at rest', (t) async {
    final q = await mic(t);
    expect(shake(t), Matrix4.identity());
    expect(find.byType(VoiceMicRing), findsOneWidget);
    expect(ringAt(t), 0, reason: 'no ring at rest');
    await t.tap(find.bySemanticsLabel('Talk to Taskiem'));
    await t.pump();
    await t.pump(const Duration(milliseconds: 75));
    expect(shake(t), isNot(Matrix4.identity()), reason: 'shaking');
    expect(shake(t).getTranslation().x, lessThan(-1), reason: 'the first swing, left');
    expect(ringAt(t), inExclusiveRange(0, 1), reason: 'the ring pulsing out');
    expect(find.text(voiceHoldTip), findsOneWidget);
    expect(find.byType(TkTipPress), findsOneWidget, reason: 'the pressing finger');
    expect(t.state<TkTipPressState>(find.byType(TkTipPress)).pressing, isTrue);
    // Nothing at the bottom of the screen: only the tip.
    expect(find.byType(TkTipBubble), findsOneWidget);
    expect(t.getRect(find.text(voiceHoldTip)).bottom, lessThan(t.getRect(find.byType(VoiceMicFace)).top));
    await t.pump(const Duration(milliseconds: 600));
    expect(shake(t), Matrix4.identity(), reason: 'the shake over in half a second');
    expect(ringAt(t), inExclusiveRange(0, 1), reason: 'the second ring');
    await t.pump(const Duration(milliseconds: 1600));
    expect(ringAt(t), 1, reason: 'the rings over');
    expect(VoiceMicRing.ringAt(ringAt(t)), isNull, reason: 'none drawn');
    await t.pump(const Duration(milliseconds: 600));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text(voiceHoldTip), findsNothing, reason: 'the tip gone');
    expect(find.byType(TkTipPress), findsNothing);
    expect(shake(t), Matrix4.identity(), reason: 'no offset or turn left');
    expect(t.hasRunningAnimations, isFalse, reason: 'all at rest');
    await done(t, q);
  });

  testWidgets('the microphone: a hold neither shakes nor shows the tip', (t) async {
    final q = await mic(t);
    final g = await t.startGesture(t.getCenter(find.bySemanticsLabel('Talk to Taskiem')));
    for (var i = 0; i < 7; i++) {
      await t.pump(const Duration(milliseconds: 100));
      expect(shake(t), Matrix4.identity(), reason: 'no shake while held');
      expect(ringAt(t), 0, reason: 'no ring while held');
    }
    expect(find.text(voiceHoldTip), findsNothing);
    expect(find.byType(TkTipPress), findsNothing);
    await g.up();
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 50)));
    await t.pump(const Duration(milliseconds: 300));
    expect(shake(t), Matrix4.identity(), reason: 'let go: no shake');
    expect(find.text(voiceHoldTip), findsNothing, reason: 'let go: no tip');
    await done(t, q);
  });

  testWidgets('the microphone with less motion: no shake, no ring, a still finger; the tip still shows', (t) async {
    t.platformDispatcher.accessibilityFeaturesTestValue = const FakeAccessibilityFeatures(disableAnimations: true);
    addTearDown(t.platformDispatcher.clearAccessibilityFeaturesTestValue);
    final h = t.ensureSemantics();
    final q = await mic(t);
    await t.tap(find.bySemanticsLabel('Talk to Taskiem'));
    await t.pump();
    for (var i = 0; i < 4; i++) {
      expect(shake(t), Matrix4.identity(), reason: 'no shake');
      expect(ringAt(t), 0, reason: 'no ring');
      await t.pump(const Duration(milliseconds: 100));
    }
    expect(find.text(voiceHoldTip), findsOneWidget, reason: 'the tip still shows');
    expect(find.ancestor(of: find.text(voiceHoldTip), matching: find.byType(Opacity)).evaluate().map((e) => (e.widget as Opacity).opacity), everyElement(1.0), reason: 'at once');
    expect(t.state<TkTipPressState>(find.byType(TkTipPress)).pressing, isFalse, reason: 'the finger still');
    expect(t.getSemantics(find.bySemanticsLabel(voiceHoldTip)).flagsCollection.isLiveRegion, isTrue);
    await t.pump(const Duration(milliseconds: 2500));
    await t.pump();
    expect(find.text(voiceHoldTip), findsNothing, reason: 'gone at once');
    h.dispose();
    await done(t, q);
  });
}
