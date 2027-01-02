// Business apps, easier to make (docs/spec/business-apps.md §6.9): a
// photo on a card and its longer answer opened, an app that closes, the
// person's apps in the Tools tray, and the line in a business's chat.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:image/image.dart' as img;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart' show MemoryKeyStore;
import 'package:taskiem/chat/biz_app_full.dart';
import 'package:taskiem/chat/biz_app_share.dart';
import 'package:taskiem/chat/biz_apps.dart';
import 'package:taskiem/chat/biz_apps_page.dart';
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/tools_tray.dart' show TrayTile;
import 'package:taskiem/chat/you_taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectLargeText, expectPressable;
import 'looks.dart';
import 'my_chats_test.dart' show Api, chat, drain, phone, press, settle;
import 'support.dart' show loadFonts;

final _at = DateTime.parse('2026-12-29T15:00:00+01:00');
Finder _says(String s) => find.textContaining(s, findRichText: true);

Uint8List _hills() {
  final p = img.Image(width: 640, height: 320);
  img.fill(p, color: img.ColorRgb8(240, 168, 104));
  img.fillCircle(p, x: 480, y: 90, radius: 40, color: img.ColorRgb8(251, 230, 200));
  img.fillPolygon(p, vertices: [img.Point(0, 260), img.Point(160, 150), img.Point(260, 210), img.Point(400, 120), img.Point(640, 240), img.Point(640, 320), img.Point(0, 320)], color: img.ColorRgb8(122, 59, 42));
  return img.encodePng(p);
}

Map<String, dynamic> _app(String handle, String name, String colour, String about) => {'handle': handle, 'name': name, 'about': about, 'colour': colour, 'company': '$name Ltd', 'checked_at': '2026-12-20T09:00:00Z', 'status': 'live', 'added': true, 'help': <String, dynamic>{}, 'commands': [for (final (n, x, b) in {'gorro': [('balance', 'Balance', 'What you have saved'), ('save', 'Save money', 'Add to your savings')], 'fitzone': [('book', 'Book a class', 'Spin, yoga and more')], 'swiftgo': [('ride', 'Ask for a ride', 'From where you are')]}[handle] ?? const <(String, String, String)>[]) {'name': n, 'title': x, 'about': b}]};
Map<String, dynamic> _button(String label) => {'label': label, 'token': 'tok-1'};

final _spin = {
  'view': 'answer', 'handle': 'fitzone', 'name': 'FitZone', 'colour': 'orange', 'command': 'classes', 'title': 'Classes', 'request': 'r1', 'reads': true, 'at': '2026-12-29T13:55:00Z',
  'answer': {'type': 'card', 'title': 'Sunset spin', 'sub': 'Tomorrow, 6:30 pm · Ring Road', 'photo': {'words': 'A spin class at sunset', 'token': 'r1.0'}, 'open': true, 'pairs': [{'label': 'Coach', 'value': 'Amaka'}, {'label': 'Places left', 'value': '4 of 20'}], 'buttons': [_button('Book it')]},
};
final _closing = {'view': 'closing', 'handle': 'swiftgo', 'name': 'SwiftGo', 'colour': 'teal', 'at': '2026-12-29T13:56:00Z', 'closes_on': '2027-01-31', 'help': {'phone': '+2348031234567'}};
final _track = {'view': 'answer', 'handle': 'swiftgo', 'name': 'SwiftGo', 'colour': 'teal', 'at': '2026-12-29T13:57:00Z', 'closes_on': '2027-01-31', 'answer': {'type': 'card', 'title': 'Bodija to Ring Road', 'sub': 'On the way · about 20 minutes', 'photo': {'words': 'A map', 'token': 'gone.0'}}};
final _full = {
  'view': 'full', 'handle': 'fitzone', 'name': 'FitZone', 'colour': 'orange', 'at': '2026-12-29T13:58:00Z',
  'full': {
    'title': 'Your month', 'sub': 'December', 'buttons': [_button('Book it')],
    'sections': [
      {'type': 'home', 'tiles': [{'label': 'Classes', 'value': '9'}, {'label': 'Left', 'value': '3', 'sub': 'to 1 January'}]},
      {'type': 'progress', 'title': 'Your goal', 'progress': {'value': '9', 'target': '12', 'percent': 75}},
      {'type': 'list', 'title': 'This week', 'rows': [{'title': 'Spin', 'sub': 'Monday', 'value': '45 min'}, {'title': 'Yoga', 'sub': 'Wednesday', 'value': '1 hour'}]},
      {'type': 'steps', 'title': 'Your plan', 'steps': [{'title': 'Joined', 'sub': '8 October', 'state': 'done'}, {'title': 'Halfway', 'state': 'now'}]},
    ],
  },
};

Map<String, dynamic> _row(int i, Map<String, dynamic> c) => {'id': 'r$i', 'channel': 'web', 'inbound': false, 'kind': 'app', 'text': jsonEncode({'v': 1, ...c}), 'created_at': DateTime.parse('2026-12-29T13:55:00Z').add(Duration(minutes: i)).toIso8601String()};

Api _server(List<Map<String, dynamic>> cards) {
  final api = Api();
  api.routes['GET /v1/me/taskiem-chat'] = (_) => {'messages': [for (final (i, c) in cards.indexed) _row(i, c)]};
  api.routes['GET /v1/me/chat/actions'] = (_) => {'topics': <Object>[]};
  api.routes['GET /v1/me/apps'] = (_) => {'apps': [_app('gorro', 'Gorro', 'purple', 'Save and borrow'), _app('fitzone', 'FitZone', 'orange', 'Classes near you'), _app('swiftgo', 'SwiftGo', 'teal', 'Rides')]};
  api.routes['GET /v1/me/app-photos/r1.0'] = (_) => http.Response.bytes(_hills(), 200, headers: {'content-type': 'image/png'});
  return api;
}

Future<void> _open(WidgetTester t, Api api) async {
  phone(t, 844);
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)));
  await settle(t);
  // The photo, read for real.
  await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 200)));
  await settle(t);
}

void main() {
  setUpAll(loadFonts);

  testWidgets('a photo on a card, its longer answer opened, and a button of it answered in the chat', (t) async {
    final api = _server([_spin]);
    api.routes['POST /v1/me/app-requests/r1/open'] = (_) => {'card': _full};
    api.routes['POST /v1/me/app-buttons/tok-1'] = (_) => {'messages': [_row(5, {'view': 'answer', 'handle': 'fitzone', 'name': 'FitZone', 'colour': 'orange', 'at': '2026-12-29T13:59:00Z', 'answer': {'type': 'text', 'text': 'You are in. See you tomorrow.'}})]};
    await _open(t, api);
    expect(find.bySemanticsLabel('A spin class at sunset'), findsOneWidget);
    expect(find.byType(Image), findsWidgets);
    await expectPressable(t);
    await looks(t, 'app-photo');
    await press(t, find.text('Open'));
    expect(find.byType(AppFullPage), findsOneWidget);
    expect(_says('9 of 12'), findsOneWidget);
    await looks(t, 'app-full');
    await expectPressable(t);
    await press(t, find.descendant(of: find.byType(AppFullPage), matching: find.text('Book it')));
    expect(find.byType(AppFullPage), findsNothing);
    expect(_says('You are in. See you tomorrow.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a longer answer left while a button of it is asked: once, and its answer is in the chat', (t) async {
    final full = {..._full, 'full': {'title': '', 'buttons': [_button('Book it')], 'sections': [{'type': 'home', 'title': 'December so far', 'tiles': [{'label': 'Classes', 'value': '9'}]}, {'type': 'list', 'title': 'This week', 'rows': [{'title': 'Spin', 'button': _button('Move it')}]}]}};
    final api = _server([_spin]);
    final answered = Completer<void>();
    api.routes['POST /v1/me/app-requests/r1/open'] = (_) => {'card': full};
    api.routes['POST /v1/me/app-buttons/tok-1'] = (_) async {
      await answered.future;
      return {'messages': [_row(5, {'view': 'answer', 'handle': 'fitzone', 'name': 'FitZone', 'colour': 'orange', 'at': '2026-12-29T13:59:00Z', 'answer': {'type': 'text', 'text': 'You are in. See you tomorrow.'}})]};
    };
    await _open(t, api);
    await press(t, find.text('Open'));
    expect(_says('December so far'), findsOneWidget);
    await t.tap(find.descendant(of: find.byType(AppFullPage), matching: find.text('Book it')));
    await t.pump();
    // Another part of the page, while the first is on its way.
    await t.tap(find.descendant(of: find.byType(AppFullPage), matching: find.text('Move it')));
    await t.pump();
    t.state<NavigatorState>(find.byType(Navigator).last).pop();
    await settle(t);
    expect(find.byType(AppFullPage), findsNothing);
    answered.complete();
    await settle(t);
    expect(api.sent('POST', '/v1/me/app-buttons/tok-1'), hasLength(1));
    expect(find.byType(YouTaskiemScreen), findsOneWidget);
    expect(_says('You are in. See you tomorrow.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a payment whose money came too late says it went back', (t) async {
    await _open(t, _server([{'view': 'pay', 'state': 'expired', 'handle': 'gorro', 'name': 'Gorro', 'colour': 'purple', 'at': '2026-12-29T13:55:00Z', 'request': 'r9', 'note': 'It came too late, so ₦2,500 went back to your wallet.', 'pay': {'id': 'p1', 'amount_kobo': 250000, 'for': 'Braids', 'to': 'Gorro Ltd'}}]));
    expect(_says('It came too late, so ₦2,500 went back to your wallet.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a longer answer that is not there any more is said, and nothing opens', (t) async {
    final api = _server([_spin]);
    api.routes['POST /v1/me/app-requests/r1/open'] = (_) => {'card': {'view': 'trouble', 'trouble': 'down', 'handle': 'fitzone', 'name': 'FitZone', 'colour': 'orange'}};
    await _open(t, api);
    await press(t, find.text('Open'));
    expect(find.byType(AppFullPage), findsNothing);
    expect(_says('FitZone is not answering now.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('an app that closes says its day, and may be removed there', (t) async {
    final api = _server([_closing, _track]);
    api.routes['DELETE /v1/me/apps/swiftgo'] = (_) => http.Response('', 204);
    await _open(t, api);
    expect(_says('SwiftGo closes its app on 31 January'), findsOneWidget);
    expect(_says('Closes on 31 January'), findsOneWidget);
    expect(find.text('Talk to SwiftGo'), findsOneWidget);
    await looks(t, 'app-closing');
    await press(t, find.text('Remove it'));
    await press(t, find.text('Keep it'));
    expect(find.text('Remove it'), findsOneWidget);
    await press(t, find.text('Remove it'));
    await press(t, find.text('Remove'));
    expect(api.sent('DELETE', '/v1/me/apps/swiftgo'), hasLength(1));
    await drain(t);
  });

  testWidgets('their apps in the Tools tray: one pressed is asked, and All apps', (t) async {
    final api = _server([]);
    api.routes['POST /v1/me/taskiem-chat'] = (_) => {'messages': <Object>[]};
    await _open(t, api);
    await press(t, find.bySemanticsLabel(RegExp('[Tt]ools')).last);
    await settle(t);
    expect(find.byType(TrayTile), findsNWidgets(4));
    await looks(t, 'app-tiles');
    // Under a few apps, what can be asked of them: one of each, then more.
    expect([for (final w in ['Balance', 'Book a class', 'Ask for a ride', 'Save money']) find.text(w).evaluate().length], [1, 1, 1, 1]);
    await press(t, find.text('Book a class'));
    expect(api.body(api.sent('POST', '/v1/me/taskiem-chat').single)['text'], '/fitzone book');
    await press(t, find.bySemanticsLabel(RegExp('[Tt]ools')).last);
    await settle(t);
    await press(t, find.descendant(of: find.byType(TrayTile), matching: find.text('Gorro')));
    expect(api.body(api.sent('POST', '/v1/me/taskiem-chat').last)['text'], '/gorro');
    await press(t, find.bySemanticsLabel(RegExp('[Tt]ools')).last);
    await settle(t);
    await press(t, find.descendant(of: find.byType(TrayTile), matching: find.text('All apps')));
    expect(find.byType(AppsPage), findsOneWidget);
    await drain(t);
  });

  testWidgets('a business’s app in its chat: not now is kept, and Add adds it', (t) async {
    final api = _server([]);
    final offered = {...chat(ask: false), 'name': 'Gorro', 'app': {'handle': 'gorro', 'name': 'Gorro', 'about': 'Balances and savings, any time'}};
    api.routes['GET /v1/me/chats/c1'] = (_) => offered;
    api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': [{'id': 'm1', 'mine': false, 'kind': 'text', 'body': 'Good morning Tolu. Add our app and ask it any time.', 'created_at': '2026-11-16T10:00:00Z'}], 'more': false};
    api.routes['POST /v1/me/chats/c1/read'] = (_) => http.Response('', 204);
    api.routes['GET /v1/me/chats/c1/orders'] = (_) => {'orders': <Object>[]};
    api.routes['GET /v1/me/apps/find'] = (_) => {'app': {..._app('gorro', 'Gorro', 'purple', 'Save and borrow'), 'added': false, 'asks': ['name']}};
    api.routes['POST /v1/me/apps'] = (_) => {'messages': <Object>[]};
    final prefs = Prefs(MemoryKeyStore());
    Future<void> show() async {
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: MyChatScreen(data: MyChatData(api.auth(), 'c1', follow: false, prefs: prefs, now: () => DateTime.utc(2026, 11, 16, 10, 30)))));
      await settle(t);
    }

    phone(t, 844);
    await show();
    expect(find.byType(AppOffer), findsOneWidget);
    await looks(t, 'app-offer');
    await expectPressable(t);
    await press(t, find.bySemanticsLabel('Add Gorro'));
    expect(find.byType(AddAppSheet), findsOneWidget);
    await press(t, find.text('Add Gorro').last);
    expect(api.sent('POST', '/v1/me/apps'), hasLength(1));
    expect(find.byType(YouTaskiemScreen), findsOneWidget);
    await show();
    await press(t, find.bySemanticsLabel('Not now'));
    expect(find.byType(AppOffer), findsNothing);
    await show();
    expect(find.byType(AppOffer), findsNothing);
    expect(prefs.appsNotNow, ['gorro']);
    await drain(t);
  });

  testWidgets('with large text nothing is cut on the page a longer answer opens', (t) async {
    final api = _server([_spin]);
    api.routes['POST /v1/me/app-requests/r1/open'] = (_) => {'card': _full};
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)), drive: (t) async {
      await settle(t);
      await press(t, find.text('Open'));
    });
  });

  testWidgets('with large text what can be asked of the apps stands one under the other', (t) async {
    await expectLargeText(t, TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: _server([]).auth(), follow: false, now: () => _at)), drive: (t) async {
      await settle(t);
      await press(t, find.bySemanticsLabel(RegExp('[Tt]ools')).last);
      await settle(t);
      expect(t.getTopLeft(find.text('Book a class')).dx, t.getTopLeft(find.text('Balance')).dx);
    });
  });

  testWidgets('an app that is paused is not offered in what can be asked', (t) async {
    final api = _server([]);
    final apps = (api.routes['GET /v1/me/apps']!(http.Request('GET', Uri.parse('/v1/me/apps'))) as Map).cast<String, dynamic>();
    final [first, ...rest] = (apps['apps'] as List).cast<Map<String, dynamic>>();
    api.routes['GET /v1/me/apps'] = (_) => {...apps, 'apps': [{...first, 'status': 'paused'}, ...rest]};
    phone(t, 844);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)));
    await settle(t);
    await press(t, find.bySemanticsLabel(RegExp('[Tt]ools')).last);
    await settle(t);
    expect(find.text('Gorro'), findsWidgets);
    expect(find.text('Balance'), findsNothing);
    expect(find.text('Book a class'), findsOneWidget);
    await drain(t);
  });

  testWidgets('with large text nothing is cut', (t) async {
    final api = _server([_spin, _closing, _track]);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: YouTaskiemScreen(auth: api.auth(), follow: false, now: () => _at)), drive: settle);
  });
}
