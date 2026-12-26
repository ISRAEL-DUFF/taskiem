// The stand-in server for the Zuri Atelier film `match-payment`: the Taskiem
// chat's recorded answers as film_zuri_world.dart has them, with a payment card
// in the chat (an "unmatched" alert), the open invoices it may be for
// (GET /v1/chat-alerts/match-options), and the match that makes INV-0008 paid
// (POST /v1/taskiem-chat/money-match). Not a test. Same shape as
// film_ad_paid_matched_world.dart.

import 'package:http/http.dart' as http;

import 'film_zuri_world.dart';

class ZuriMatchedWorld extends ZuriWorld {
  ZuriMatchedWorld() : super(nnekaInvoice: true, transferIn: true) {
    alerts = [
      {
        'key': 'unmatched:M9',
        'kind': 'unmatched',
        'at': '2026-11-24T11:20:00Z',
        'id': 'M9',
        'reference': 'FT2611240077',
        'amount_kobo': 8500000,
        'title': 'A payment of ₦85,000 is not matched yet',
        'line': 'Reference FT2611240077 · 24 Nov, 12:20',
        'not_for_invoice': 'The payment of ₦85,000 (FT2611240077) is not for an invoice',
      },
    ];
  }

  bool paid = false;

  @override
  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    if (req.method == 'GET' && p == '/v1/chat-alerts/match-options') {
      return ok({
        'options': [
          {'kind': 'invoice', 'number': 'INV-0006', 'customer': 'F••• A•••', 'due_kobo': 6000000},
          {'kind': 'invoice', 'number': 'INV-0008', 'customer': 'N••• E••', 'due_kobo': 8500000},
        ],
      });
    }
    if (req.method == 'POST' && p == '/v1/taskiem-chat/money-match') {
      sent.add('POST $p ${req.body}');
      paid = true;
      alerts = [];
      entries.firstWhere((e) => e['id'] == 'M9')
        ..['left_kobo'] = 0
        ..['towards'] = 'INV-0008'
        ..['to_match'] = false;
      final i = invoices.indexWhere((x) => x['id'] == 'I8');
      invoices[i] = ZuriWorld.nneka(status: 'paid');
      return ok({
        'messages': [
          {
            'id': 'm-9',
            'channel': 'web',
            'inbound': false,
            'kind': 'matched',
            'text':
                '{"entry_id":"M9","amount_kobo":8500000,"kind":"invoice","number":"INV-0008","invoice_id":"I8","payment_id":"p-1","words":"Matched to INV-0008. It is now paid.","state":"matched"}',
            'created_at': '2026-11-24T11:21:00Z',
          },
        ],
        'cards': <Object>[],
      });
    }
    return super.answer(req);
  }
}
