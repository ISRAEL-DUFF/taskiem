// The stand-in server for the Techline Gadgets film `gadgets-match-payment`:
// film_tech_ep45_world.dart's answers, with a payment card in the chat (an
// "unmatched" alert), the open invoices it may be for
// (GET /v1/chat-alerts/match-options) and the match that makes INV-0014 paid
// (POST /v1/taskiem-chat/money-match). Not a test. As film_zuri_matched_world.dart.

import 'package:http/http.dart' as http;

import 'film_tech_ep45_world.dart';

class TechMatchedWorld extends TechWorld {
  TechMatchedWorld() : super(okoroInvoice: true, transferIn: true) {
    alerts = [
      {
        'key': 'unmatched:M9',
        'kind': 'unmatched',
        'at': '2026-11-12T10:20:00Z',
        'id': 'M9',
        'reference': 'FT2611120077',
        'amount_kobo': 120000000,
        'title': 'A payment of ₦1,200,000 is not matched yet',
        'line': 'Reference FT2611120077 · 12 Nov, 11:20',
        'not_for_invoice': 'The payment of ₦1,200,000 (FT2611120077) is not for an invoice',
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
          {'kind': 'invoice', 'number': 'INV-0013', 'customer': 'K••• A•••', 'due_kobo': 370000000},
          {'kind': 'invoice', 'number': 'INV-0014', 'customer': 'O••• & S••• L••', 'due_kobo': 120000000},
        ],
      });
    }
    if (req.method == 'POST' && p == '/v1/taskiem-chat/money-match') {
      sent.add('POST $p ${req.body}');
      paid = true;
      alerts = [];
      entries.firstWhere((e) => e['id'] == 'M9')
        ..['left_kobo'] = 0
        ..['towards'] = 'INV-0014'
        ..['to_match'] = false;
      final i = invoices.indexWhere((x) => x['id'] == 'I14');
      invoices[i] = TechWorld.okoro(status: 'paid');
      return ok({
        'messages': [
          {
            'id': 'm-9',
            'channel': 'web',
            'inbound': false,
            'kind': 'matched',
            'text':
                '{"entry_id":"M9","amount_kobo":120000000,"kind":"invoice","number":"INV-0014","invoice_id":"I14","payment_id":"p-1","words":"Matched to INV-0014. It is now paid.","state":"matched"}',
            'created_at': '2026-11-12T10:21:00Z',
          },
        ],
        'cards': <Object>[],
      });
    }
    return super.answer(req);
  }
}
