// The stand-in server for the ad `ad-stop-chasing` (Ada's Kitchen): Ada sends an invoice by SMS to
// Okoro & Sons Ltd; later their transfer comes in and the Taskiem chat's money card asks "Is this
// for INV-0014?". Builds on film_ada_ep45_world.dart (the fixture "chat-tools", already Ada's Kitchen).
// Not a test.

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

import 'film_ada_ep45_world.dart';
import 'support.dart';

const adCustomer = 'Okoro & Sons Ltd';
const adKobo = 8500000; // ₦85,000

Map<String, dynamic> _inv(String status) => {
  'id': 'I14',
  'number': 'INV-0014',
  'status': status,
  'kind': 'invoice',
  'customer': {'name': adCustomer},
  'lines': [
    {'description': 'Office catering, 40 packs', 'quantity': 1, 'unit_kobo': adKobo},
  ],
  'total_kobo': adKobo,
  'paid_kobo': status == 'paid' ? adKobo : 0,
  'due_kobo': status == 'paid' ? 0 : adKobo,
  'due_on': '2026-12-24',
  'currency': 'NGN',
};

Map<String, dynamic> _msg(String id, String kind, Object text, String at) => {
  'id': id,
  'channel': 'web',
  'inbound': false,
  'kind': kind,
  'text': text is String ? text : jsonEncode(text),
  'created_at': at,
};

class StopChasingWorld {
  final base = AdaWorld();
  final List<String> sent = [];
  String state = 'none'; // none, draft, sent, paid
  bool transferIn = false;
  String cardState = 'ask';

  Map<String, dynamic> get _ask => {
    'entry_id': 'M9',
    'amount_kobo': adKobo,
    'from': 'O•••',
    'into': 'GTBank (current)',
    'at': '2026-12-11T09:20:00Z',
    'state': cardState,
    'suggestion': {'id': 's-14', 'kind': 'invoice', 'number': 'INV-0014', 'customer': 'O•••', 'due_kobo': adKobo},
    if (cardState == 'matched') ...{'number': 'INV-0014', 'done': 'Matched to INV-0014. It is now paid.'},
  };

  List<Map<String, dynamic>> get _invoices => [if (state != 'none') _inv(state == 'draft' ? 'draft' : state == 'sent' ? 'sent' : 'paid'), ...base.invoices];

  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method == 'GET') {
      if (p == '/v1/invoices') return ok({'invoices': _invoices});
      if (p == '/v1/taskiem-chat') {
        return ok({
          'messages': [
            _msg('d1', 'diary', 'Sold 2 Jollof rice, 1 Zobo: ₦8,500 (transfer)', '2026-12-11T08:40:00Z'),
            if (transferIn) _msg('c-1', 'money_in', _ask, '2026-12-11T09:21:00Z'),
            if (cardState == 'matched') _msg('m-9', 'matched', _matched, '2026-12-11T09:22:00Z'),
          ],
        });
      }
    } else {
      sent.add('${req.method} $p ${req.body}');
      if (p == '/v1/invoices') {
        state = 'draft';
        return ok(_inv('draft'), 201);
      }
      if (p == '/v1/invoices/I14/send') {
        state = 'sent';
        return ok({'invoice': _inv('sent'), 'link': 'https://pay.taskiem.ng/i/ada-0014', 'queued': ['sms'], 'credit_kobo': 0});
      }
      if (p == '/v1/taskiem-chat/money-match') {
        cardState = 'matched';
        state = 'paid';
        return ok({
          'messages': [_msg('m-9', 'matched', _matched, '2026-12-11T09:22:00Z')],
          'cards': [_msg('c-1', 'money_in', _ask, '2026-12-11T09:21:00Z')],
        });
      }
    }
    return base.answer(req);
  }

  Map<String, dynamic> get _matched => {
    'entry_id': 'M9',
    'amount_kobo': adKobo,
    'kind': 'invoice',
    'number': 'INV-0014',
    'invoice_id': 'I14',
    'payment_id': 'p-1',
    'words': 'Matched to INV-0014. It is now paid.',
    'state': 'matched',
  };
}

/// The Taskiem chat as Ada Obi has it, on [world]; called again to open the app afresh (a cut to later).
Future<void> openStopChasingChat(WidgetTester t, StopChasingWorld world) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture('chat-tools');
  final prefs = Prefs(MemoryKeyStore());
  await t.runAsync(prefs.load);
  final auth = f.auth(also: world.answer);
  auth.me = Me.fromJson(f.json('/v1/me'));
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs)..load();
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TaskiemScreen(data: TaskiemData(chats, follow: false))));
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
  }
  await t.pump(const Duration(seconds: 1));
}
