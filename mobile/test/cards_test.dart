// A card's own steps, as a person uses them: an order that came in,
// Declined only once asked (Cancel sends nothing), Accepted at once; each
// said in a toast afterwards, as the web's are.

import 'dart:convert';

import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'support.dart';

const _link = '3af349e2-b776-4306-bdb8-10df59687c55';

void main() {
  setUpAll(loadFonts);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 6; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
  }

  Future<List<String>> open(WidgetTester t, {Size size = const Size(390, 844), Map<String, Object?>? order, Map<String, Object>? said}) async {
    t.view.physicalSize = size;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final f = Fixture('chat-tunde');
    final posts = <String>[];
    http.Response answer(Object body) => http.Response(jsonEncode(body), 200, headers: {'content-type': 'application/json'});
    final chats = ChatsData(
      f.auth(also: (req) async {
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/link-chats/$_link/messages' && !req.url.queryParameters.containsKey('after')) {
          // The newest page, with an order from them after it.
          final page = f.json(p);
          (page['messages'] as List).add({
            'id': 'ord-7',
            'link': _link,
            'mine': false,
            'kind': 'card',
            'card': {'doc': 'order', 'event': 'ordered', 'reference': 'ORD-7', 'id': 'o7', 'amount_kobo': 5600000},
            'sender_name': 'Tunde',
            'created_at': '2026-11-11T12:25:00Z',
            'read_at': '2026-11-11T12:26:00Z',
          });
          return answer(page);
        }
        if (req.method == 'GET' && p == '/v1/trade-orders/o7' && order != null) return answer({'order': order});
        if (req.method == 'GET') return null;
        if (p.endsWith('/read')) return answer({'read': 0});
        posts.add(p);
        return answer(said ?? <String, Object>{});
      }),
      now: () => f.at,
    )..load();
    final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == _link);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: ConversationData(chats, conv, follow: false))));
    await settle(t);
    return posts;
  }

  // Phone feedback: on a phone with large text the three buttons squeezed
  // into one row, "Accept" broken over two lines or cut to "Acc…".
  for (final scale in [1.0, 1.3, 2.0]) {
    testWidgets('a new order on a small phone, text ×$scale: Decline and Accept on one line, View order with them or under them, no word cut', (t) async {
      t.platformDispatcher.textScaleFactorTestValue = scale;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      await open(t, size: const Size(360, 640));
      final accept = find.bySemanticsLabel('Accept ORD-7');
      final decline = find.bySemanticsLabel('Decline ORD-7');
      final view = find.bySemanticsLabel('View order ORD-7');
      await seeInThread(t, view);
      await t.ensureVisible(view);
      await t.pumpAndSettle();
      final a = t.getRect(accept), d = t.getRect(decline), v = t.getRect(view);
      // Words at the slip's foot, the one meant at the end; View order on
      // their line where all three fit, else a row under them.
      expect(a.top, moreOrLessEquals(d.top, epsilon: 1), reason: 'one row');
      expect(a.left, greaterThanOrEqualTo(d.right));
      if (scale == 1) {
        expect(v.right, lessThanOrEqualTo(d.left), reason: 'on their line');
      } else {
        expect(v.center.dy, greaterThan(a.center.dy), reason: 'View order under them');
      }
      for (final r in [a, d, v]) {
        expect(r.height, greaterThanOrEqualTo(44), reason: 'room for a finger');
      }
      // Each word whole, on one line.
      for (final w in ['Accept', 'Decline', 'View order']) {
        final text = t.renderObject<RenderParagraph>(find.text(w));
        expect(text.didExceedMaxLines, isFalse, reason: '$w cut');
        expect(text.size.height, lessThan(14 * scale * 1.2 * 1.5), reason: '$w on one line');
      }
    });
  }

  const order = {
    'id': 'o7',
    'reference': 'ORD-7',
    'buyer_name': 'Tunde Stores',
    'fulfilment': 'delivery',
    'zone': 'Yaba',
    'total_kobo': 5750000,
    'status': 'received',
    'lines': [
      {'item': 'Rice 50kg', 'unit': 'bag', 'quantity': 1, 'price_kobo': 5600000},
      {'item': 'Beans', 'quantity': 3, 'price_kobo': 50000},
    ],
  };

  Future<void> accept(WidgetTester t) async {
    await t.tap(find.bySemanticsLabel('Accept ORD-7'));
    await settle(t);
    await t.pumpAndSettle();
  }

  testWidgets('Accept reads the order and asks first; then it is sent and said', (t) async {
    final posts = await open(t, order: order);
    await accept(t);
    expect(find.text('Accept this order?'), findsOneWidget);
    expect(find.textContaining('Tunde Stores · Delivery to Yaba', findRichText: true), findsOneWidget);
    expect(find.text('Rice 50kg'), findsOneWidget);
    expect(find.text('1 bag'), findsOneWidget);
    expect(find.text('× 3'), findsOneWidget);
    expect(find.text('₦57,500'), findsOneWidget, reason: 'the order as it is now, not as the card was');
    await looks(t, 'accept-in-chat');
    await t.tap(find.text('Not now'));
    await t.pumpAndSettle();
    expect(posts, isEmpty);
    await accept(t);
    await t.tap(find.text('Accept order'));
    await t.pumpAndSettle();
    await settle(t);
    expect(posts, ['/v1/trade-orders/o7/accept']);
    expect(find.text('ORD-7 accepted'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Accept with the order not read asks with what the card knows; waiting for the owner is not "accepted"', (t) async {
    final posts = await open(t, said: {'waiting': 'owner'});
    await accept(t);
    expect(find.text('Accept this order?'), findsOneWidget);
    expect(find.textContaining('· ORD-7', findRichText: true), findsWidgets);
    expect(find.text('₦56,000'), findsWidgets);
    await t.tap(find.text('Accept order'));
    await t.pumpAndSettle();
    await settle(t);
    expect(posts, ['/v1/trade-orders/o7/accept']);
    expect(find.text('ORD-7 accepted'), findsNothing);
    expect(find.text('Under your lowest price: it waits for the owner’s OK'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
  });

  testWidgets('Decline asks first; then it is sent and said', (t) async {
    final posts = await open(t);
    await t.tap(find.bySemanticsLabel('Decline ORD-7'));
    await t.pumpAndSettle();
    expect(find.text('Decline ORD-7?'), findsOneWidget);
    await t.tap(find.bySemanticsLabel('Not now'));
    await t.pumpAndSettle();
    expect(posts, isEmpty);
    await t.tap(find.bySemanticsLabel('Decline ORD-7'));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel('Decline').last);
    await t.pumpAndSettle();
    await settle(t);
    expect(posts, ['/v1/trade-orders/o7/decline']);
    expect(find.text('ORD-7 declined'), findsOneWidget);
    await t.pump(const Duration(seconds: 5));
    await t.pump(const Duration(milliseconds: 300));
    expect(find.text('ORD-7 declined'), findsNothing);
  });
}
