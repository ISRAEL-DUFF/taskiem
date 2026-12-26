// The story's world for the Money and stock films of Episode 5 (Count your stock),
// video/series/money: Ada's Kitchen, the recorded "chat-tools" answers with Ada Obi
// signed in, a stand-in server for the Stock page (what the kitchen counts, its
// sales, counts and orders to suppliers) that keeps what is sent. Not a test.

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film_ada_ep23_world.dart';
import 'support.dart';

http.Response b5Ok(Object body, [int status = 200]) =>
    http.Response.bytes(utf8.encode(jsonEncode(body)), status, headers: {'content-type': 'application/json; charset=utf-8'});

/// One stock item as GET /v1/stock/stock-items has it.
Map<String, Object?> b5Item(
  String id,
  String name,
  int count,
  String unit, {
  bool low = false,
  int? lowLevel,
  int? suggest,
  int? cost,
  String supplier = '',
  List<Map<String, Object?>> sold = const [],
}) => {
  'id': id,
  'name': name,
  'unit': unit,
  'category': '',
  'count': count,
  'cost_kobo': cost,
  'low_level': lowLevel,
  'target_level': null,
  'supplier_id': null,
  'supplier': supplier,
  'group_of': '',
  'group_name': '',
  'code': '',
  'low': low,
  'suggest': suggest,
  'value_kobo': cost == null ? 0 : cost * count,
  'retired': false,
  'sold_as': sold,
};

Map<String, Object?> b5Sold(String id, String name, {int? price}) => {'product_id': id, 'name': name, 'uses': 1, 'price_kobo': price, 'variant': null, 'available': true};

/// A order to a supplier as GET /v1/stock/purchases has it.
Map<String, dynamic> b5Purchase({
  required String id,
  required String ref,
  required String supplier,
  String status = 'drafted',
  String? linkId,
  String? seller,
  required List<Map<String, dynamic>> lines,
  int paid = 0,
  int owed = 0,
  int received = 0,
}) => {
  'id': id,
  'reference': ref,
  'supplier': supplier,
  'status': status,
  'seller_status': ?seller,
  'link_id': linkId,
  'total_kobo': lines.fold<int>(0, (n, l) => n + (l['quantity'] as int) * (l['cost_kobo'] as int)),
  'received_kobo': received,
  'owed_kobo': owed,
  'paid_kobo': paid,
  'created_at': '2026-11-12T10:50:00Z',
  'sent_at': status == 'drafted' ? null : '2026-11-12T10:55:00Z',
  'delivered_at': seller == 'delivered' ? '2026-11-12T11:00:00Z' : null,
  'lines': lines,
};

Map<String, dynamic> b5Line(String id, String item, int quantity, String unit, int cost, {int received = 0, int? delivered}) => {
  'item_id': id,
  'item': item,
  'quantity': quantity,
  'unit': unit,
  'cost_kobo': cost,
  'received': received,
  'delivered': delivered ?? quantity,
};

/// What the Stock page asks besides its items and orders: today's sales (none yet),
/// the month's losses, the counts so far, the limits, the changes.
http.Response? b5StockSide(http.Request req, {List<Map<String, dynamic>> counts = const [], Map<String, dynamic>? shrink}) {
  if (req.method != 'GET') return null;
  switch (req.url.path) {
    case '/v1/stock/sales':
      return b5Ok({'day': '2026-11-12', 'total_kobo': 0, 'by_how': <String, Object>{}, 'count': 0, 'waiting': 0, 'top': <Object>[], 'unsold': <Object>[], 'sales': <Object>[]});
    case '/v1/stock/shrinkage':
      return b5Ok(shrink ?? {'from': '2026-11-01', 'to': '2026-11-12', 'received': 0, 'sold': 0, 'lost': 0, 'lost_kobo': 0, 'items': <Object>[]});
    case '/v1/stock/counts':
      return b5Ok({'counts': counts});
    case '/v1/stock/settings':
      return b5Ok({'settings': {'purchase_limit_kobo': null, 'count_limit_kobo': null}});
    case '/v1/stock/movements':
      return b5Ok({'movements': <Object>[]});
    case '/v1/stock/suppliers':
      return b5Ok({'suppliers': <Object>[], 'settings': {'purchase_limit_kobo': null}});
  }
  return null;
}

/// Ada's Taskiem chat, on [own] (answers first; null falls through to the recorded ones).
Future<ChatsData> b5Chat(WidgetTester t, Future<http.Response?> Function(http.Request req, Fixture f) own) async {
  final f = Fixture('chat-tools');
  final chats = ChatsData(
    f.auth(also: (req) async {
      final mine = await own(req, f);
      if (mine != null) return mine;
      return adaBase(req, f);
    }),
    now: () => f.at,
  );
  adaMe(chats.auth, f);
  chats.load();
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
  }
  await t.pumpAndSettle();
  return chats;
}
