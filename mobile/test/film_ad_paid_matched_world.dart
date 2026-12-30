// The stand-in server for the ad `ad-paid-matched` (Ada's Kitchen): the Taskiem
// chat's recorded answers as film_ada_ep45_world.dart has them, with a payment
// card in the chat (an "unmatched" alert), the two open invoices it may be for
// (GET /v1/chat-alerts/match-options), and the match that makes INV-0014 paid
// (POST /v1/taskiem-chat/money-match). Not a test.

import 'package:http/http.dart' as http;

import 'film_ada_ep45_world.dart';

class PaidMatchedWorld extends AdaWorld {
  PaidMatchedWorld() : super(chineduInvoice: true, transferIn: true) {
    invoices[0]['customer'] = {'name': 'Okoro & Sons Ltd'};
    entries[0]['description'] = 'TRF FROM OKORO AND SONS';
    alerts = [
      {
        'key': 'unmatched:M9',
        'kind': 'unmatched',
        'at': '2026-11-12T10:20:00Z',
        'id': 'M9',
        'reference': 'FT2611120077',
        'amount_kobo': 3750000,
        'title': 'A payment of ₦37,500 is not matched yet',
        'line': 'Reference FT2611120077 · 12 Nov, 11:20',
        'not_for_invoice': 'The payment of ₦37,500 (FT2611120077) is not for an invoice',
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
          {'kind': 'invoice', 'number': 'INV-0013', 'customer': 'R••• F••• L••', 'due_kobo': 17450000},
          {'kind': 'invoice', 'number': 'INV-0014', 'customer': 'O••• & S••• L••', 'due_kobo': 3750000},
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
      invoices[i] = {...AdaWorld.chinedu(status: 'paid'), 'customer': {'name': 'Okoro & Sons Ltd'}};
      return ok({
        'messages': [
          {
            'id': 'm-9',
            'channel': 'web',
            'inbound': false,
            'kind': 'matched',
            'text':
                '{"entry_id":"M9","amount_kobo":3750000,"kind":"invoice","number":"INV-0014","invoice_id":"I14","payment_id":"p-1","words":"Matched to INV-0014. It is now paid.","state":"matched"}',
            'created_at': '2026-11-12T11:21:00Z',
          },
        ],
        'cards': <Object>[],
      });
    }
    return super.answer(req);
  }
}
