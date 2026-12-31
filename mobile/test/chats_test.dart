// The chats list as a person uses it: a request to link answered (Block
// asked first), the Starred chip's messages, one opened at itself in its
// conversation, and that conversation back at its newest from there.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/thread.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

const _kola = '69e1c5b4-3a47-49b6-827a-f0d24955eee6';
const _tunde = '3af349e2-b776-4306-bdb8-10df59687c55';
const _first = '01a1ca87-3b17-7eb0-85d8-4fd9c674a645';

http.Response _answer(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 6; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
}

/// Someone who may see the requests to link, not answer them.
class _Staff extends ChatsData {
  _Staff(super.auth, {super.now});

  @override
  bool get manage => false;
}

void main() {
  setUpAll(loadFonts);

  Future<List<String>> list(
    WidgetTester t, {
    void Function(LinkConversation, String)? onOpenAt,
    String fixture = 'chats-starred',
    Future<http.Response?> Function(http.Request req)? also,
    List<Object?>? bodies,
  }) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture(fixture);
    final asked = <String>[];
    final data = ChatsData(
      f.auth(also: (req) async {
        final own = await also?.call(req);
        if (own != null) return own;
        if (req.method != 'GET') {
          asked.add('${req.method} ${req.url.path}');
          bodies?.add(req.body.isEmpty ? null : jsonDecode(req.body));
          return _answer(<String, Object>{});
        }
        if (req.url.path == '/v1/link-chats/starred' || req.url.path.endsWith('/search')) asked.add('GET ${req.url.path}?${req.url.query}');
        return null;
      }),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: data, onOpenAt: onOpenAt)));
    await _settle(t);
    return asked;
  }

  testWidgets('Accept a request to link, said once done', (t) async {
    final asked = await list(t);
    // Calm: one row on the list; the asks on a page of their own.
    await t.tap(find.bySemanticsLabel(RegExp('^Asks to link: ')));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel("Accept Kola's Bakery"));
    await _settle(t);
    expect(asked, ['POST /v1/links/$_kola/accept']);
    expect(find.text("Linked with Kola's Bakery"), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Block asks first; Not now sends nothing', (t) async {
    final asked = await list(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Asks to link: ')));
    await t.pumpAndSettle();
    // Block is under ⋯.
    await t.tap(find.bySemanticsLabel("More for Kola's Bakery"));
    await t.pumpAndSettle();
    await looks(t, 'link-block');
    await t.tap(find.text("Block Kola's Bakery"));
    await t.pumpAndSettle();
    expect(find.text("Block Kola's Bakery?"), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Not now'));
    await t.pumpAndSettle();
    expect(asked, isEmpty);
    await t.tap(find.bySemanticsLabel("More for Kola's Bakery"));
    await t.pumpAndSettle();
    await t.tap(find.text("Block Kola's Bakery"));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Block').last);
    await t.pumpAndSettle();
    await _settle(t);
    expect(asked, ['POST /v1/links/$_kola/block']);
    expect(find.text('Blocked'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  // Three ask, with every pair of roles; one long name, whole.
  Map<String, dynamic> asking(Fixture f, {bool waiting = false}) {
    final links = f.json('/v1/links');
    final all = (links['links'] as List).cast<Map<String, dynamic>>();
    final k = all.firstWhere((l) => l['state'] == 'asked_us');
    Map<String, dynamic> one(String id, String name, String role, String at) => {...k, 'id': id, 'business': 'b$id', 'name': name, 'role': role, 'requested_at': at, 'slug': null};
    links['links'] = [
      for (final l in all)
        if (l['state'] != 'asked_us' && l['state'] != 'requested') l,
      if (waiting)
        {...one('w1', 'Lagos Grains Depot', 'supplier', '2026-11-10T08:00:00Z'), 'asked_by_us': true, 'state': 'requested'}
      else ...[
        {...k, 'requested_at': '2026-11-11T09:10:00Z'},
        one('q2', 'Iya Basira Foods', 'customer', '2026-11-10T15:40:00Z'),
        one('q3', 'Sunrise Packaging and Printing Ltd', 'both', '2026-11-07T11:00:00Z'),
      ],
    ];
    if (waiting) {
      links['sent'] = [
        {'id': 's1', 'kind': 'phone', 'shown': '+234 803 555 0101', 'state': 'sent', 'role': 'supplier', 'created_at': '2026-11-09T08:00:00Z', 'expires_at': '2026-12-09T08:00:00Z'},
      ];
    }
    return links;
  }

  testWidgets('Asks to link: who, what they are to you and when; one answered leaves, the others stay', (t) async {
    final links = asking(Fixture('chats-starred'));
    Completer<void>? held;
    final asked = await list(
      t,
      also: (req) async {
        if (req.method == 'POST' && held != null) await held.future;
        if (req.url.path != '/v1/links') return null;
        return http.Response.bytes(utf8.encode(jsonEncode(links)), 200, headers: {'content-type': 'application/json'});
      },
    );
    await t.tap(find.bySemanticsLabel(RegExp('^Asks to link: ')));
    await t.pumpAndSettle();
    expect(find.text('They supply you\nAsked today, 09:10'), findsOneWidget);
    expect(find.text('They buy from you\nAsked yesterday, 15:40'), findsOneWidget);
    expect(find.text('Sunrise Packaging and Printing Ltd'), findsOneWidget);
    expect(find.text('Asks to link'), findsOneWidget, reason: 'the page says it, not each row');
    await looks(t, 'asks-to-link');
    // While one is answered a second press sends nothing more.
    held = Completer<void>();
    await t.tap(find.bySemanticsLabel('Decline Iya Basira Foods'));
    await t.pump(const Duration(milliseconds: 200));
    await t.tap(find.bySemanticsLabel('Accept Sunrise Packaging and Printing Ltd'), warnIfMissed: false);
    await t.pump(const Duration(milliseconds: 200));
    (links['links'] as List).removeWhere((l) => (l as Map)['id'] == 'q2');
    held.complete();
    await _settle(t);
    await t.pumpAndSettle();
    expect(asked, ['POST /v1/links/q2/decline']);
    expect(find.text('Iya Basira Foods'), findsNothing);
    expect(find.text('Sunrise Packaging and Printing Ltd'), findsOneWidget);
    expect(find.text('Declined. They are not told.'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Asks to link, for staff: seen, and who answers said once', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chats-starred');
    final links = asking(f);
    final data = _Staff(
      f.auth(also: (req) async => req.url.path != '/v1/links' ? null : http.Response.bytes(utf8.encode(jsonEncode(links)), 200, headers: {'content-type': 'application/json'})),
      now: () => f.at,
    );
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ChatsScreen(data: data)));
    await _settle(t);
    await t.tap(find.bySemanticsLabel(RegExp('^Asks to link: ')));
    await t.pumpAndSettle();
    expect(find.text('An owner or admin answers these.'), findsOneWidget);
    expect(find.text('Accept'), findsNothing);
    expect(find.text('Decline'), findsNothing);
    expect(find.bySemanticsLabel(RegExp('^More for')), findsNothing);
    await looks(t, 'asks-to-link-staff');
  });

  testWidgets('Waiting for an answer: the businesses asked, as the chats’ rows', (t) async {
    final links = asking(Fixture('chats-starred'), waiting: true);
    await list(
      t,
      also: (req) async => req.url.path != '/v1/links' ? null : http.Response.bytes(utf8.encode(jsonEncode(links)), 200, headers: {'content-type': 'application/json'}),
    );
    await t.dragUntilVisible(find.text('Waiting for an answer'), find.byType(Scrollable).first, const Offset(0, -300));
    await t.drag(find.byType(Scrollable).first, const Offset(0, -900));
    await t.pumpAndSettle();
    expect(find.text('Lagos Grains Depot'), findsOneWidget);
    expect(find.text('Asked'), findsOneWidget);
    expect(find.text('Asked yesterday, 08:00'), findsOneWidget);
    expect(find.text('+234 803 555 0101'), findsOneWidget);
    expect(find.text('Request sent'), findsOneWidget);
    expect(find.text('Sent Mon 9 Nov, 08:00'), findsOneWidget);
    await looks(t, 'chats-waiting');
  });

  testWidgets('search: a phone number gets a request; nothing found is said in a line', (t) async {
    Map<String, Object> found = {'results': <Object>[], 'blind': {'kind': 'phone', 'shown': '+234 803 555 0101'}};
    await list(
      t,
      fixture: 'chats-search',
      also: (req) async => req.url.path != '/v1/links/search' ? null : http.Response.bytes(utf8.encode(jsonEncode(found)), 200, headers: {'content-type': 'application/json'}),
    );
    await t.enterText(find.byType(EditableText), '08035550101');
    await t.pump(const Duration(milliseconds: 200));
    await _settle(t);
    expect(find.text('Send a link request to +234 803 555 0101'), findsOneWidget);
    expect(find.text('Send request'), findsOneWidget);
    await looks(t, 'chats-search-phone');
    found = {'results': <Object>[]};
    await t.enterText(find.byType(EditableText), 'zzyx');
    await t.pump(const Duration(milliseconds: 200));
    await _settle(t);
    expect(find.text('No business found for “zzyx”. Only businesses that chose to be found are listed.'), findsOneWidget);
    await looks(t, 'chats-search-none');
  });

  testWidgets('Starred: the messages, each opened at itself', (t) async {
    (LinkConversation, String)? opened;
    final asked = await list(t, onOpenAt: (c, m) => opened = (c, m));
    await t.tap(find.bySemanticsLabel(RegExp('^Starred')));
    await _settle(t);
    expect(asked, ['GET /v1/link-chats/starred?']);
    expect(find.text('Starred messages'), findsOneWidget);
    await t.tap(find.textContaining('Good morning ma'));
    expect(opened?.$1.name, "Mama Tunde's Market");
    expect(opened?.$2, _first);
  });

  testWidgets('search: a letter narrows the list; two look further', (t) async {
    final asked = await list(t, fixture: 'chats-search');
    await t.enterText(find.byType(EditableText), 'm');
    await t.pump();
    expect(find.text("Mama Tunde's Market"), findsOneWidget);
    expect(find.text('Eko Events Co.'), findsNothing, reason: 'no word of it begins with m');
    expect(find.text('Taskiem'), findsNothing);
    expect(asked, isEmpty, reason: 'one letter asks nothing');
    await t.enterText(find.byType(EditableText), 'rice');
    await t.pump(const Duration(milliseconds: 100));
    await t.enterText(find.byType(EditableText), 'rice');
    await t.pump(const Duration(milliseconds: 200));
    await _settle(t);
    expect(asked.toSet(), {'GET /v1/links/search?q=rice', 'GET /v1/link-chats/search?q=rice', 'GET /v1/customer-chats/search?q=rice'});
    expect(find.text('Businesses on Taskiem'), findsOneWidget);
    expect(find.text('Lagos Grains Depot'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Unread')), findsNothing, reason: 'no chips while searching');
  });

  testWidgets('Request link: how we trade, then sent and said', (t) async {
    final bodies = <Object?>[];
    final asked = await list(t, fixture: 'chats-search', bodies: bodies);
    await t.enterText(find.byType(EditableText), 'rice');
    await t.pump(const Duration(milliseconds: 200));
    await _settle(t);
    await looks(t, 'chats-search-found');
    await t.tap(find.bySemanticsLabel('Request link with Lagos Grains Depot'));
    await t.pumpAndSettle();
    expect(find.text('Ask Lagos Grains Depot to link'), findsOneWidget);
    await looks(t, 'link-ask');
    await t.tap(find.bySemanticsLabel('They buy from us'));
    await t.pump();
    await t.tap(find.bySemanticsLabel('Send request'));
    await t.pumpAndSettle();
    await _settle(t);
    expect(asked.where((a) => a.startsWith('POST')), ['POST /v1/links']);
    expect(bodies.single, {'business': '01a1ca85-0000-7000-8000-00000000a11a', 'role': 'customer'});
    expect(find.text('Asked Lagos Grains Depot to link'), findsOneWidget);
    expect(find.text('Businesses on Taskiem'), findsNothing, reason: 'the box emptied');
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('a phone number: never searched, only a request sent to it', (t) async {
    final bodies = <Object?>[];
    final asked = await list(
      t,
      fixture: 'chats-search',
      bodies: bodies,
      also: (req) async => req.url.path == '/v1/links/search'
          ? _answer({'results': <Object>[], 'blind': {'kind': 'phone', 'shown': '+234 803 555 0101'}})
          : null,
    );
    await t.enterText(find.byType(EditableText), '08035550101');
    await t.pump(const Duration(milliseconds: 200));
    await _settle(t);
    expect(find.text('Send a link request to +234 803 555 0101'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Send request'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Send request').last);
    await t.pumpAndSettle();
    await _settle(t);
    expect(asked.where((a) => a.startsWith('POST')), ['POST /v1/links']);
    expect(bodies.single, {'phone': '08035550101', 'role': 'supplier'});
    expect(find.text('Request sent'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('opened at a message: in the middle, then back to the newest', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-tunde');
    final newest = f.json('/v1/link-chats/$_tunde/messages');
    final asked = <String>[];
    // Around the message: 25 newer ones after it, so the newest page is
    // beyond this one.
    final around = {
      'messages': [
        for (var n = 0; n < 10; n++)
          {'id': 'o$n', 'link': _tunde, 'mine': n.isOdd, 'kind': 'text', 'body': 'Earlier $n', 'created_at': DateTime.utc(2026, 11, 11, 11, n).toIso8601String(), 'read_at': '2026-11-11T11:50:00Z'},
        ...(newest['messages'] as List).take(1),
        for (var n = 0; n < 25; n++)
          {'id': 'n$n', 'link': _tunde, 'mine': n.isOdd, 'kind': 'text', 'body': 'Later $n', 'created_at': DateTime.utc(2026, 11, 11, 12, 14 + n).toIso8601String(), 'read_at': '2026-11-11T12:50:00Z'},
      ],
    };
    final chats = ChatsData(
      f.auth(also: (req) async {
        if (req.method == 'GET' && req.url.path == '/v1/link-chats/$_tunde/messages') {
          final q = req.url.queryParameters;
          asked.add(q.isEmpty ? 'newest' : q.entries.map((e) => '${e.key}=${e.value}').join('&'));
          return _answer(q.containsKey('around') ? around : newest);
        }
        if (req.method == 'GET') return null;
        return _answer(<String, Object>{});
      }),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _tunde);
    final data = ConversationData(chats, conv, follow: false, focus: _first);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: data)));
    await _settle(t);
    expect(asked, ['around=$_first&limit=50']);
    expect(data.detached, isTrue);
    expect(find.text('2 unread messages'), findsNothing, reason: 'no unread mark away from the newest');
    // At it, in the middle of the thread (between the head and the box),
    // not at the newest; flashed.
    final hit = t.getCenter(find.textContaining('Good morning ma', findRichText: true)).dy;
    final view = t.getRect(find.byType(ThreadView<ThreadMessage>));
    expect(hit, moreOrLessEquals(view.center.dy, epsilon: 12), reason: 'its bubble centred; its words a little above');
    final thread = t.state<ThreadViewState<ThreadMessage>>(find.byType(ThreadView<ThreadMessage>));
    expect(thread.scroll.offset, lessThan(thread.scroll.position.maxScrollExtent - 100));
    expect(t.widget<ThreadFlash>(find.byType(ThreadFlash)).id, _first);
    await t.tap(find.bySemanticsLabel('Jump to the latest messages'));
    await _settle(t);
    expect(asked.last, 'newest');
    expect(data.detached, isFalse);
    expect(find.textContaining('No problem. My boy will be there', findRichText: true), findsOneWidget);
    await t.pump(const Duration(seconds: 2));
  });
}
