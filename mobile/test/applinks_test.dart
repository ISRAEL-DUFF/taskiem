// Links that open the app (docs/spec/mobile-app-m4.md N5): which of the
// server's addresses the app opens, and a link that waits.

import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/app/applinks.dart';
import 'package:taskiem/app/route.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/forgot_password.dart' show ResetPasswordScreen;
import 'package:taskiem/theme/theme.dart';

import 'support.dart' show Fixture, loadFonts;
import 'you_stage3_test.dart' show you;
import 'my_chats_test.dart' show settle;

void main() {
  setUpAll(loadFonts);
  const server = 'https://taskiem.example';
  String? page(String u) => appPageOf(Uri.parse(u), server: server);

  test('the server’s pages the app has open in it; anything else stays in the browser', () {
    expect(page('https://taskiem.example/chat'), '/chat');
    expect(page('https://taskiem.example/chat?with=0192-abc'), '/chat?with=0192-abc');
    expect(page('https://taskiem.example/chat?with=c-12'), '/chat?with=c-12');
    expect(page('https://TASKIEM.example/approvals/'), '/approvals');
    expect(page('https://taskiem.example/invoices/0192-abc'), '/invoices/0192-abc');
    expect(page('https://taskiem.example/trade-orders/x1'), '/trade-orders/x1');
    expect(page('https://taskiem.example/storefront/orders/ORD-12'), '/storefront/orders/ORD-12');
    expect(page('https://taskiem.example/bills/b1'), '/bills/b1');
    expect(page('https://taskiem.example/purchases/p1'), '/purchases/p1');
    // A question that is not a conversation's is dropped, not passed on.
    expect(page('https://taskiem.example/chat?with=../x'), '/chat');
    for (final no in [
      'https://taskiem.example/settings',
      'https://taskiem.example/invoices',
      'https://taskiem.example/invoices/a/b',
      'https://evil.example/chat',
      'http://taskiem.example/chat',
      'https://taskiem.example.evil.example/chat',
    ]) {
      expect(page(no), isNull, reason: no);
    }
  });

  // Pages H5 (g-pages-notif): a page's link from a Tell me message's
  // button opens the page in the app with the filters it set; anything but
  // a few short words by filter id is dropped.
  test('a page’s link opens the page with its filters', () {
    expect(page('https://taskiem.example/pages/disks'), '/pages/disks');
    final withDay = page('https://taskiem.example/pages/disks?filters=%7B%22day%22%3A%22today%22%7D');
    expect(withDay, '/pages/disks?filters=%7B%22day%22%3A%22today%22%7D');
    final r = routeOf(withDay!);
    expect(r.screen, RouteScreen.pages);
    final pg = pageRouteOf(r.id, pageFiltersOf);
    expect(pg.name, 'disks');
    expect(pg.filters, {'day': 'today'});
    expect(page('https://taskiem.example/pages/disks?filters=%5B1%5D'), '/pages/disks');
    expect(page('https://taskiem.example/pages/disks?filters=%7B%22Bad%20id%22%3A%22x%22%7D'), '/pages/disks');
    expect(page('https://taskiem.example/pages/Disks'), isNull);
    expect(page('https://taskiem.example/pages/disks/edit'), isNull);
    expect(pageRouteOf('tickets', pageFiltersOf), (name: 'tickets', filters: null));
  });

  // The phone hands the app a page's link, never its editor's
  // (/pages/<name>/edit stays on the web).
  test('Android opens a page’s link in the app, not its editor', () {
    final manifest = File('android/app/src/main/AndroidManifest.xml').readAsStringSync();
    expect(manifest, contains('android:pathAdvancedPattern="/pages/[a-z][a-z0-9-]+"'));
    expect(manifest, isNot(contains('android:pathPrefix="/pages')));
    final pattern = RegExp(r'^/pages/[a-z][a-z0-9-]+$');
    expect(pattern.hasMatch('/pages/disks'), isTrue);
    expect(pattern.hasMatch('/pages/disks/edit'), isFalse);
  });

  // A page the app opens that the manifest does not name goes to the
  // phone's browser on Android, whatever the server's own list says.
  test('Android hands over every page the app opens, and none of You’s settings', () {
    final manifest = File('android/app/src/main/AndroidManifest.xml').readAsStringSync();
    List<String> named(String how) => [for (final m in RegExp('android:$how="([^"]+)"').allMatches(manifest)) m[1]!];
    final whole = named('path'), starts = named('pathPrefix'), patterns = [for (final p in named('pathAdvancedPattern')) RegExp('^$p\$')];
    bool handed(String path) => whole.contains(path) || starts.any(path.startsWith) || patterns.any((p) => p.hasMatch(path));
    final pages = [
      for (final f in appPageForms) '/${f.replaceAll('[^/]+', 'ab12')}',
      // Those the app reads for themselves.
      '/m/AbC123', '/p/AbC123', '/g/AbC123', '/a/gorro', '/pages/disks', '/second-proof', '/reset-password',
    ];
    for (final p in pages) {
      if (p == '/reset-password') {
        expect(resetTokenOf(Uri.parse('https://taskiem.example$p#token=AbC-_1234xyZ_-9876'), server: server), isNotNull);
      } else {
        expect(page('https://taskiem.example$p${p == '/second-proof' ? '#token=AbC-_1234xyZ_-9876' : ''}'), isNotNull, reason: p);
      }
      expect(handed(p), isTrue, reason: '$p is not in the manifest');
    }
    for (final p in ['/', '/you/settings', '/you/account', '/settings', '/pages/disks/edit', '/login']) {
      expect(handed(p), isFalse, reason: '$p stays on the web');
    }
  });

  test('You’s pages open the app: the chats, a chat, Orders, an order, Discover, a profile', () {
    expect(page('https://taskiem.example/you'), '/you');
    expect(page('https://taskiem.example/you/chats/c-123'), '/you/chats/c-123');
    expect(page('https://taskiem.example/you/orders'), '/you/orders');
    expect(page('https://taskiem.example/you/orders/b1/MK-1042/'), '/you/orders/b1/MK-1042');
    expect(page('https://taskiem.example/you/discover'), '/you/discover');
    expect(page('https://taskiem.example/you/discover/b1'), '/you/discover/b1');
    expect(page('https://taskiem.example/you/chats/new?business=b1&from=discover&tool=shop'), '/you/chats/new?business=b1&tool=shop');
    expect(page('https://taskiem.example/you/chats/new?business=b1&ref=MK-1042&tool=x'), '/you/chats/new?business=b1&ref=MK-1042');
    expect(page('https://taskiem.example/you/chats/new?business=../x'), '/you');
    for (final no in ['https://taskiem.example/you/settings', 'https://taskiem.example/you/orders/b1', 'https://taskiem.example/you/discover/b1/x']) {
      expect(page(no), isNull, reason: 'You’s settings and other pages stay on the web: $no');
    }

    expect(youRouteOf('/you'), (page: YouPage.chats, id: '', ref: '', tool: null));
    expect(youRouteOf('/you/chats/c1'), (page: YouPage.chat, id: 'c1', ref: '', tool: null));
    expect(youRouteOf('/you/chats/new?business=b1&tool=book'), (page: YouPage.newChat, id: 'b1', ref: '', tool: 'book'));
    expect(youRouteOf('/you/orders/b1/MK-1042'), (page: YouPage.order, id: 'b1', ref: 'MK-1042', tool: null));
    expect(youRouteOf('/you/discover/b1'), (page: YouPage.business, id: 'b1', ref: '', tool: null));
    expect(youRouteOf('/you/taskiem'), (page: YouPage.taskiem, id: '', ref: '', tool: null));
    expect(youRouteOf('/you/apps/gorro'), (page: YouPage.app, id: 'gorro', ref: '', tool: null));
    expect(youRouteOf('/you/repeated-payments/a1'), (page: YouPage.repeat, id: 'a1', ref: '', tool: null));
    expect(youRouteOf('/you/apps/gorro/sent'), isNull);
    // From notifications: a payment's receipt, and "Not me".
    expect(youRouteOf('/you/payments/p1'), (page: YouPage.payment, id: 'p1', ref: '', tool: null));
    expect(youRouteOf('/you/settings/secure'), (page: YouPage.secure, id: '', ref: '', tool: null));
    expect(routeOf('/you/settings/secure'), (tab: tabChats, screen: RouteScreen.youPage, id: '/you/settings/secure'));
    expect(routeOf('/bills/b1?pay=1'), (tab: tabMoney, screen: RouteScreen.bill, id: 'b1?pay=1'));
    expect(youRouteOf('/chat'), isNull);

    // In a business's session: over the chats.
    expect(routeOf('/you/chats/c1'), (tab: tabChats, screen: RouteScreen.you, id: 'c1'));
    expect(routeOf('/you/orders/b1/MK-1042'), (tab: tabChats, screen: RouteScreen.youPage, id: '/you/orders/b1/MK-1042'));
    expect(routeOf('/you/chats/new?business=b1'), (tab: tabChats, screen: RouteScreen.youPage, id: '/you/chats/new?business=b1'));
    expect(routeOf('/you/taskiem'), (tab: tabChats, screen: RouteScreen.youPage, id: '/you/taskiem'));
    expect(routeOf('/you'), (tab: tabChats, screen: RouteScreen.none, id: ''));
  });

  test('a password reset’s link: its token, from the fragment no server sees', () async {
    String? token(String u) => resetTokenOf(Uri.parse(u), server: server);
    expect(token('https://taskiem.example/reset-password#token=AbC-_1234.xyZ_-9876'), 'AbC-_1234.xyZ_-9876');
    expect(token('https://taskiem.example/reset-password/#token=AbC-_1234.xyZ_-9876'), 'AbC-_1234.xyZ_-9876');
    expect(token('https://taskiem.example/reset-password'), isNull);
    expect(token('https://taskiem.example/reset-password#token=a b'), isNull);
    expect(token('https://evil.example/reset-password#token=AbC-_1234.xyZ_-9876'), isNull);
    expect(token('https://taskiem.example/chat#token=AbC-_1234.xyZ_-9876'), isNull);
    expect(page('https://taskiem.example/reset-password'), isNull, reason: 'not a page opened signed in');
    final links = StreamController<Uri>();
    final inbox = LinkInbox(links: links.stream, first: () async => null);
    await pumpEventQueue();
    links.add(Uri.parse('https://staging.ispend.name.ng/reset-password#token=AbC-_1234.xyZ_-9876'));
    await pumpEventQueue();
    expect(inbox.waiting, isFalse);
    expect(inbox.takeReset(), 'AbC-_1234.xyZ_-9876');
    expect(inbox.takeReset(), isNull);
    inbox.dispose();
    await links.close();
  });

  test('a link that came signed out waits until it is taken, once', () async {
    final links = StreamController<Uri>();
    final inbox = LinkInbox(links: links.stream, first: () async => Uri.parse('https://staging.ispend.name.ng/approvals'));
    await pumpEventQueue();
    expect(inbox.waiting, isTrue);
    expect(inbox.take(), '/approvals');
    expect(inbox.take(), isNull);
    var told = 0;
    inbox.addListener(() => told++);
    links.add(Uri.parse('https://staging.ispend.name.ng/chat?with=abc'));
    links.add(Uri.parse('https://elsewhere.example/chat'));
    await pumpEventQueue();
    expect(told, 1);
    expect(inbox.take(), '/chat?with=abc');
    inbox.dispose();
    await links.close();
  });

  test('the first link, given twice, opens once', () async {
    final links = StreamController<Uri>();
    final u = Uri.parse('https://staging.ispend.name.ng/approvals');
    final inbox = LinkInbox(links: links.stream, first: () async => u);
    await pumpEventQueue();
    expect(inbox.take(), '/approvals');
    links.add(u);
    await pumpEventQueue();
    expect(inbox.take(), isNull);
    inbox.dispose();
    await links.close();
  });

  Future<void> drain(WidgetTester t) async {
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 10));
  }

  testWidgets('on You: a password reset’s link opens Choose a new password; a business’s page is said, not dropped', (t) async {
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final links = LinkInbox(links: const Stream.empty(), first: () async => null);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, auth: you().auth(), links: links));
    await settle(t);
    links.receive(Uri.parse('https://staging.ispend.name.ng/invoices/abc'));
    await settle(t);
    expect(find.text('That link is for a business. Switch to yours, then open it again.'), findsOneWidget);
    links.receive(Uri.parse('https://staging.ispend.name.ng/reset-password#token=AbC-_1234.xyZ_-9876'));
    await settle(t);
    expect(find.byType(ResetPasswordScreen), findsOneWidget);
    expect(t.widget<ResetPasswordScreen>(find.byType(ResetPasswordScreen)).token, 'AbC-_1234.xyZ_-9876');
    await drain(t);
  });

  testWidgets('the email’s link that confirms this phone, in a business: confirmed, and what is open stays open', (t) async {
    t.view.physicalSize = const Size(390, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final asked = <String>[];
    final auth = Fixture('chats').auth(
      also: (req) async {
        if (req.url.path != '/v1/auth/second-proof/email/verify') return null;
        asked.add(req.body);
        return http.Response('{"device_proved": true}', 200, headers: {'content-type': 'application/json'});
      },
    );
    final links = LinkInbox(links: const Stream.empty(), first: () async => null);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, auth: auth, links: links));
    await settle(t);
    t.state<NavigatorState>(find.byType(Navigator).first).push(TkRoute<void>(pageBuilder: (_, _, _) => const Text('What was open')));
    await settle(t);
    links.receive(Uri.parse('https://staging.ispend.name.ng/second-proof#token=AbC-_1234xyZ_-9876'));
    await settle(t);
    expect(asked, ['{"token":"AbC-_1234xyZ_-9876"}']);
    expect(find.textContaining('this device is yours now'), findsOneWidget);
    expect(find.text('What was open'), findsOneWidget);
    await drain(t);
  });
}
