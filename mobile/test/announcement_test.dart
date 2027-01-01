// What Taskiem tells everyone (docs/operator-console.md#announcements): one
// line over the bottom bar, on a person's own side and in a business; a tap
// opens it, and closing it puts it away for good.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/links.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'auth_test.dart' show FakeServer;
import 'everyone_test.dart' show personalMe;
import 'looks.dart';
import 'support.dart' show loadFonts, snap;

http.Response _json(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json; charset=utf-8'});

const _id = '0190f0c2-0000-7000-8000-000000000001';
Map<String, dynamic> _told({bool seen = false, String? link}) => {
  'announcement': {'id': _id, 'title': 'New prices from 1 February', 'words': 'Plans cost a little more from 1 February. Yours stays as it is until it renews.', 'link': ?link, 'until': '2027-02-01T23:00:00Z', 'seen': seen},
};

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 500));
  }

  Future<FakeServer> open(WidgetTester t, Map<String, dynamic> told, {bool business = false, TkMode mode = TkMode.light}) async {
    t.view.physicalSize = const Size(390 * 2, 844 * 2);
    t.view.devicePixelRatio = 2;
    addTearDown(t.view.reset);
    final server = FakeServer();
    final me = business
        ? {...personalMe(), 'tenant_id': 'b1', 'tenant_name': 'Mama’s Kitchen', 'tenant_kind': 'business', 'personal': false, 'roles': ['owner']}
        : personalMe();
    server.answers['GET /v1/me'] = () => _json(me);
    server.answers['GET /v1/me/announcement'] = () => _json(told);
    server.answers['POST /v1/me/announcement/$_id'] = () => http.Response('', 204);
    final auth = Auth(
      transport: Transport(base: 'http://localhost', client: server.client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'A phone', platform: 'android')),
    );
    auth.transport.token = 'tok-p';
    auth.me = Me.fromJson(me);
    auth.state = AuthState.signedIn;
    await t.pumpWidget(business ? TaskiemApp(mode: mode, auth: auth) : TaskiemApp(mode: mode, home: YouHome(auth: auth)));
    await settle(t);
    return server;
  }

  List<Object?> posts(FakeServer s) => [for (final c in s.calls) if (c.path == '/v1/me/announcement/$_id') c.body];

  for (final mode in TkMode.values) {
    testWidgets('one line over the bar, told as seen once; closed for good (${mode.name})', (t) async {
      final server = await open(t, _told(), mode: mode);
      expect(find.text('New prices from 1 February'), findsOneWidget);
      expect(posts(server), [{'closed': false}]);
      final line = t.getRect(find.bySemanticsLabel('From Taskiem: New prices from 1 February'));
      expect(line.height, greaterThanOrEqualTo(48));
      expect(line.bottom, lessThanOrEqualTo(t.getRect(find.bySemanticsLabel('Wallet').last).top + 1));
      await snap(t, 'announcement-line-${mode.name}');
      await t.tap(find.text('New prices from 1 February'));
      await settle(t);
      expect(find.textContaining('Yours stays as it is'), findsOneWidget);
      if (mode == TkMode.light) await looks(t, 'announcement-open');
      await t.tap(find.bySemanticsLabel('Close').last);
      await settle(t);
      expect(posts(server).last, {'closed': true});
      expect(find.text('New prices from 1 February'), findsNothing);
    });
  }

  testWidgets('in a business too; its link opens the browser', (t) async {
    final was = openInBrowser;
    addTearDown(() => openInBrowser = was);
    Uri? opened;
    openInBrowser = (u) async {
      opened = u;
      return true;
    };
    final server = await open(t, _told(seen: true, link: 'https://taskiem.test/prices'), business: true);
    expect(posts(server), isEmpty, reason: 'told before');
    await t.tap(find.text('New prices from 1 February'));
    await settle(t);
    await looks(t, 'announcement-link');
    await t.tap(find.text('Read more'));
    await settle(t);
    expect(opened, Uri.parse('https://taskiem.test/prices'));
    expect(posts(server).last, {'closed': true});
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('none: nothing over the bar', (t) async {
    await open(t, {});
    expect(find.bySemanticsLabel(RegExp('^From Taskiem')), findsNothing);
  });
}
