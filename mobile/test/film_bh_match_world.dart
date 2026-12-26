// The stand-in server for the Ada's Kitchen films of Episodes 4 and 5 (Get paid,
// Deliver): the recorded answers of the Taskiem chat's tools (fixture
// "chat-tools", which is already Ada's Kitchen), with the story's invoice,
// transfer and order in place of the fixture's, and answers that change as the
// film acts. Not a test; the film_food_*_test.dart files use it.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'support.dart';

http.Response bhOk(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json'});

/// Ada's Kitchen's world: its invoices, money log and one order, changing as the film acts.
class BhWorld {
  BhWorld({bool chineduInvoice = false, bool transferIn = false, bool deliver = false}) {
    if (chineduInvoice) invoices.insert(0, danjuma());
    if (transferIn) entries.insert(0, transfer());
    if (deliver) {
      alerts = [
        {'key': 'rider:AK-2031', 'kind': 'rider', 'at': '2026-11-12T10:50:00Z', 'title': 'Order AK-2031 needs a rider', 'line': 'Chioma Nnadi · Yaba · ₦10,000', 'amount_kobo': 1000000, 'id': 'S1', 'reference': 'AK-2031'},
      ];
      orderStatus = 'accepted';
    }
  }

  final List<String> sent = [];

  /// Messages the chat gained as the film acted (the matched line).
  final List<Map<String, dynamic>> extra = [];

  /// The unmatched payment's card at the end of the chat (GET /v1/chat-alerts).
  static const unmatchedAlert = {
    'key': 'unmatched:M9', 'kind': 'unmatched', 'at': '2026-11-12T10:20:00Z', 'id': 'M9', 'reference': 'FT2611120077', 'amount_kobo': 9200000,
    'title': 'A payment of ₦92,000 is not matched yet', 'line': 'Reference FT2611120077 · 12 Nov, 11:20',
    'not_for_invoice': 'The payment of ₦92,000 (FT2611120077) is not for an invoice',
  };

  /// The cards at the end of the chat (what needs Ada).
  List<Map<String, dynamic>> alerts = const [];

  /// The Deliver story: Chioma's storefront order and its delivery.
  String orderStatus = 'accepted';
  Map<String, dynamic>? delivery;

  Map<String, dynamic> get order => {
    'id': 'S1',
    'reference': 'AK-2031',
    'kind': 'order',
    'status': orderStatus,
    'customer': {'name': 'Chioma Nnadi', 'phone': '•••0417'},
    'basket': [
      {'name': 'Jollof rice', 'quantity': 2, 'line_kobo': 700000},
      {'name': 'Zobo', 'quantity': 1, 'line_kobo': 150000},
    ],
    'total_kobo': 1000000,
    'fulfilment': 'delivery',
    'zone': 'Yaba',
    'delivery_kobo': 150000,
    'payment': 'on_delivery',
    if (orderStatus == 'completed') 'paid_at': '2026-11-12T12:10:00Z',
    'decided_at': '2026-11-12T09:40:00Z',
    'created_at': '2026-11-12T09:30:00Z',
  };

  /// The rider moves it on (on WhatsApp, not in the app); the app reads it again.
  void riderMoves(String status) {
    delivery = {
      ...?delivery,
      'status': status,
      if (status == 'accepted') 'accepted_at': '2026-11-12T11:20:00Z',
      if (status == 'picked_up') 'picked_up_at': '2026-11-12T11:40:00Z',
      if (status == 'delivered') ...{'delivered_at': '2026-11-12T12:10:00Z', 'paid_how': 'cash'},
    };
    orderStatus = switch (status) {
      'picked_up' => 'on_the_way',
      'delivered' => 'completed',
      _ => 'accepted',
    };
  }

  final List<Map<String, dynamic>> invoices = [
    _invoice('I3', 'INV-0022', 'sent', 'Bimpe Lawal', 'First term fees, Tobi Lawal (JSS 1A)', 10200000, '2026-09-21'),
    _invoice('I4', 'INV-0021', 'paid', 'Ade family', 'First term fees, Bolu Ade (JSS 1A)', 10200000, '2026-09-21'),
  ];

  final List<Map<String, dynamic>> entries = [
    {'id': 'M2', 'kind': 'cash', 'direction': 'in', 'amount_kobo': 10200000, 'status': 'settled', 'channel': 'transfer', 'reference': 'FT2611100021', 'when': '2026-11-10T10:00:00Z', 'description': 'Payment for INV-0021', 'left_kobo': 0, 'towards': 'INV-0021', 'to_match': false},
  ];

  static Map<String, dynamic> _invoice(String id, String number, String status, String name, String what, int kobo, String due) => {
    'id': id,
    'number': number,
    'status': status,
    'kind': 'invoice',
    'customer': {'name': name},
    'lines': [
      {'description': what, 'quantity': 1, 'unit_kobo': kobo},
    ],
    'total_kobo': kobo,
    'paid_kobo': status == 'paid' ? kobo : 0,
    'due_kobo': status == 'paid' ? 0 : kobo,
    'due_on': due,
    'currency': 'NGN',
  };

  static Map<String, dynamic> danjuma({String status = 'sent'}) => _invoice('I14', 'INV-0310', status, 'Segun Danjuma', 'First term fees, Dayo Danjuma (Primary 4)', 9200000, '2026-09-21');

  static Map<String, dynamic> transfer() => {
    'id': 'M9',
    'kind': 'statement',
    'direction': 'in',
    'amount_kobo': 9200000,
    'status': 'settled',
    'channel': 'gtbank/current',
    'reference': 'FT2611120077',
    'when': '2026-11-12T10:20:00Z',
    'description': 'TRF FROM DANJUMA S',
    'left_kobo': 9200000,
    'to_match': true,
  };

  /// The server's answers that move with the film.
  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method == 'GET') {
      if (p == '/v1/customers/chat-link') return bhOk({'url': 'https://chat.taskiem.ng/adas-kitchen', 'qr': '/v1/customers/chat-link/qr'});
      if (p == '/v1/chat-alerts') return bhOk({'alerts': alerts});
      if (p == '/v1/chat-alerts/match-options') {
        return bhOk({'options': [
          {'kind': 'invoice', 'number': 'INV-0310', 'customer': 'S•••', 'due_kobo': 9200000},
          {'kind': 'invoice', 'number': 'INV-0022', 'customer': 'B•••', 'due_kobo': 10200000},
        ]});
      }
      if (p == '/v1/chat-briefing') return bhOk({'ready': false, 'put_off': false});
      if (p == '/v1/taskiem-chat') {
        return bhOk({
          'messages': [
            {'id': 'd1', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': 'Posted ₦102,000 into Bolu Ade’s account: INV-0021 paid', 'created_at': '2026-11-12T09:40:00Z'},
            ...extra,
            {'id': 'd2', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': 'Cash ₦20,000 for Funke Ajayi: receipt R-00431', 'created_at': '2026-11-12T10:05:00Z'},
          ],
        });
      }
      if (p == '/v1/storefront/orders') return bhOk({'orders': [order]});
      if (p == '/v1/storefront/orders/AK-2031') return bhOk({'order': order, 'revealed': false, 'payments': []});
      if (p == '/v1/storefront/orders/AK-2031/deliveries') return bhOk({'deliveries': [?delivery], 'not_ready': ''});
      if (p == '/v1/riders') {
        return bhOk({
          'riders': [
            {'id': 'R2', 'name': 'Segun', 'active': true, 'zones': ['Ikeja'], 'presence': {'state': 'busy'}},
            {'id': 'R1', 'name': 'Emeka', 'active': true, 'zones': ['Yaba'], 'presence': {'state': 'free'}},
          ],
        });
      }
      if (p == '/v1/trade-orders') return bhOk({'orders': []});
      if (p == '/v1/stock/purchases') return bhOk({'purchases': []});
      if (p == '/v1/invoices') return bhOk({'invoices': invoices});
      if (p == '/v1/money/entries') return bhOk({'entries': entries});
      return null;
    }
    sent.add('${req.method} $p ${req.body}');
    if (p == '/v1/storefront/orders/AK-2031/offer') {
      delivery = {'id': 'D1', 'rider': 'Emeka', 'rider_phone': '', 'status': 'offered', 'fee_kobo': 150000, 'zone': 'Yaba', 'offered_at': '2026-11-12T11:15:00Z'};
      alerts = [];
      return bhOk({'status': 'offered', 'rider': 'Emeka'});
    }
    if (p == '/v1/invoices') {
      final b = jsonDecode(req.body) as Map;
      final x = danjuma(status: 'draft');
      x['customer'] = {'name': (b['customer'] as Map)['name']};
      invoices.insert(0, x);
      return bhOk(x, 201);
    }
    if (p == '/v1/invoices/I14/send') {
      invoices[0] = danjuma();
      return bhOk({'invoice': invoices[0], 'link': 'https://pay.taskiem.ng/i/ada-0014', 'queued': ['sms'], 'credit_kobo': 0});
    }
    if (p == '/v1/taskiem-chat/money-match') {
      final e = entries.firstWhere((e) => e['id'] == 'M9');
      e
        ..['left_kobo'] = 0
        ..['towards'] = 'INV-0310'
        ..['to_match'] = false;
      final i = invoices.indexWhere((x) => x['id'] == 'I14');
      invoices[i] = danjuma(status: 'paid');
      alerts = [];
      final m = {
        'id': 'mm9', 'channel': 'web', 'inbound': false, 'kind': 'matched', 'created_at': '2026-11-12T10:30:00Z',
        'text': jsonEncode({'entry_id': 'M9', 'amount_kobo': 9200000, 'kind': 'invoice', 'number': 'INV-0310', 'invoice_id': 'I14', 'payment_id': 'p9', 'words': 'Matched to INV-0310. It is now paid.', 'state': 'matched'}),
      };
      extra.add(m);
      return bhOk({'messages': [m], 'cards': <Object>[]});
    }
    if (p == '/v1/money/entries/M9/match') {
      final e = entries.firstWhere((e) => e['id'] == 'M9');
      e
        ..['left_kobo'] = 0
        ..['towards'] = 'INV-0310'
        ..['to_match'] = false;
      final i = invoices.indexWhere((x) => x['id'] == 'I14');
      invoices[i] = danjuma(status: 'paid');
      return bhOk({'ok': true});
    }
    return bhOk({'ok': true});
  }
}

/// The Taskiem chat, as Ada Obi of Ada's Kitchen has it (the fixture's own business and person), on [world].
Future<ChatsData> openBhChat(WidgetTester t, BhWorld world) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chat-tools');
  final prefs = Prefs(MemoryKeyStore());
  await t.runAsync(prefs.load);
  final auth = f.auth(also: world.answer);
  final j = f.json('/v1/me');
  j['tenant_name'] = 'Bright Hill Academy';
  j['user'] = {...(j['user'] as Map<String, dynamic>), 'name': 'Chukwudi Ibe', 'email': 'ibe@bha.ng'};
  auth.me = Me.fromJson(j);
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs)..load();
  await t.pumpWidget(
    TaskiemApp(
      mode: TkMode.light,
      home: TaskiemScreen(data: TaskiemData(chats, follow: false)),
    ),
  );
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
  }
  await t.pump(const Duration(seconds: 1));
  return chats;
}
