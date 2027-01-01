// Availability (M7 part A; web ChatAvailability.tsx): the state now and who
// sees it; Free, Busy till a time, Off sent as the web sends them.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/availability_sheet.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'package:taskiem/kit/kit.dart' show TkAppLook, TkSmallButton;
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'looks.dart';
import 'support.dart';

void main() {
  setUpAll(loadFonts);
  holdWords();

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
  }

  testWidgets('free, then busy till 3pm, then off; the deliveries held said', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    final sent = <String>[];
    var changed = 0;
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.url.path != '/v1/availability') return null;
        if (req.method == 'GET') return ok({'state': 'free', 'businesses': 2, 'open': 1});
        sent.add(req.body);
        final b = jsonDecode(req.body) as Map;
        return ok({'state': b['state'] == 'on' ? 'free' : b['state'], 'businesses': 2, 'open': 1});
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkAppLook(child: TkOpen(child: AvailabilitySheet(auth: chats.auth, onChanged: () => changed++)))));
    await settle(t);
    expect(find.text('Free'), findsWidgets);
    expect(find.text('The 2 businesses you deliver for see this when they offer a delivery.'), findsOneWidget);
    expect(find.text('You hold 1 delivery now'), findsOneWidget);
    // As drawn: Busy till as chips; a time of one's own behind Another time.
    await t.tap(find.bySemanticsLabel('Busy the rest of today'));
    await settle(t);
    expect(sent.last, '{"state":"busy"}');
    await t.pump(const Duration(seconds: 2));
    await t.tap(find.bySemanticsLabel('Another time'));
    await t.pump();
    await t.enterText(find.byType(EditableText), '3pm');
    await t.tap(find.bySemanticsLabel('Busy'));
    await settle(t);
    expect(sent.last, '{"state":"busy","until":"3pm"}');
    expect(find.text('Busy, 1 delivery'), findsWidgets);
    await t.pump(const Duration(seconds: 2));
    await t.tap(find.bySemanticsLabel('Off'));
    await settle(t);
    expect(sent.last, '{"state":"off"}');
    expect(find.text('Off today'), findsWidgets);
    expect(changed, 3);
    await t.pump(const Duration(seconds: 2));
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: TkAppLook(child: TkOpen(child: AvailabilitySheet(auth: chats.auth)))), drive: settle);
  });

  testWidgets('as drawn: busy till a time, over the page it was asked on', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    http.Response ok(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async => req.url.path == '/v1/availability' ? ok({'state': 'busy', 'until': '2026-11-16T16:00:00Z', 'businesses': 2, 'open': 2}) : null),
      now: () => f.at,
    );
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkOpen(
          child: TkPageScreen(
            title: 'Deliveries',
            children: [Builder(builder: (context) => TkSmallButton(label: 'Your availability', onPressed: () => showAvailabilitySheet(context, auth: chats.auth)))],
          ),
        ),
      ),
    );
    availabilityClock = () => DateTime.utc(2026, 11, 16, 9);
    addTearDown(() => availabilityClock = DateTime.now);
    await t.tap(find.text('Your availability'));
    await settle(t);
    await t.pumpAndSettle();
    await looks(t, 'availability');
    await t.tap(find.bySemanticsLabel('Another time'));
    await t.pumpAndSettle();
    await looks(t, 'availability-another-time');
  });

  testWidgets('refused: a time already past, none who use you; the box still while it sends', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats');
    var n = 0;
    final hold = Completer<http.Response?>();
    http.Response ok(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.url.path != '/v1/availability') return null;
        if (req.method == 'GET') return ok({'state': 'free', 'businesses': 1});
        n++;
        if (n == 1) return ok({'error': 'That time has passed: say a time later today.'}, 400);
        if (n == 2) return ok({'error': 'No business has added you as its rider yet.'}, 409);
        return hold.future;
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkAppLook(child: TkOpen(child: AvailabilitySheet(auth: chats.auth)))));
    await settle(t);
    await t.tap(find.bySemanticsLabel('Another time'));
    await t.pump();
    await t.enterText(find.byType(EditableText), '6am');
    await t.tap(find.bySemanticsLabel('Busy'));
    await settle(t);
    expect(find.text('That time has passed: say a time later today.'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Off'));
    await settle(t);
    expect(find.text('No business has added you as its rider yet.'), findsOneWidget);
    // Sending: the box takes no typing.
    await t.tap(find.bySemanticsLabel('Free'));
    await t.pump();
    await t.enterText(find.byType(EditableText), '9pm');
    await t.pump();
    expect(find.text('9pm'), findsNothing);
    hold.complete(ok({'state': 'free', 'businesses': 1}));
    await settle(t);
    await t.pump(const Duration(seconds: 2));
  });
}
