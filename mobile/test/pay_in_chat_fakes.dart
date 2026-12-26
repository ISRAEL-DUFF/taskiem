// Stand-ins for "Pay in the chat, then a receipt" (pay_in_chat_test.dart):
// a linked supplier's chat (the buyer's bill, its transfer card, the
// receipt and credit cards; the seller's invoice and receipt), and a
// person's chat with a business (an invoice with its two buttons, its
// transfer card, the receipt). Each answers as the server does
// (api/openapi/openapi.yaml), every request kept.

import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';

import 'support.dart';

const linkId = '3af349e2-b776-4306-bdb8-10df59687c55';

/// The linked chat's clock: a few minutes after its fixture was recorded.
final linkAt = DateTime.parse('2026-11-11T12:40:00Z');

http.Response okJson(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json; charset=utf-8'});

Map<String, Object?> linkCard(String id, Map<String, Object?> card, String at, {bool mine = false}) => {
  'id': id,
  'link': linkId,
  'mine': mine,
  'kind': 'card',
  'card': card,
  'sender_name': 'Tunde',
  'created_at': at,
  'read_at': at,
};

/// The bill's own card, as the buyer's side has it.
Map<String, Object?> billCard({String at = '2026-11-11T12:20:00Z'}) =>
    linkCard('bill-1', {'doc': 'bill', 'event': 'bill', 'reference': 'INV-0008', 'id': 'B1', 'amount_kobo': 140000}, at);

/// The transfer card the buyer's ask brought.
Map<String, Object?> transferCard({String at = '2026-11-11T12:30:00Z'}) =>
    linkCard('tr-1', {'doc': 'bill', 'event': 'transfer', 'reference': 'INV-0008', 'id': 'B1', 'amount_kobo': 140000}, at, mine: true);

Map<String, Object?> receiptJson({String method = 'transfer', String? detail = 'Wema Bank', bool voided = false, int left = 0, int amount = 140000, String number = 'RCT-2026-0042', String? order = 'P-F8N6E3', String invoice = 'INV-0008'}) => {
  'id': 'r-$number',
  'number': number,
  'invoice_id': 'i-$invoice',
  'invoice_number': invoice,
  'order_reference': ?order,
  'amount_kobo': amount,
  'total_kobo': amount + left,
  'left_kobo': left,
  'method': method,
  'method_detail': ?detail,
  'paid_at': '2026-11-11T12:36:00Z',
  'voided': voided,
  if (voided) 'voided_at': '2026-11-11T12:39:00Z',
  if (voided) 'void_reason': 'the payment was undone',
  'link': 'https://taskiem.com/r/8KQ2-M4ZX',
};

Map<String, Object?> creditJson({String reason = 'paid_twice', int amount = 140000}) => {
  'id': 'c-1',
  'number': 'CRN-2026-0003',
  'invoice_id': 'i-INV-0008',
  'invoice_number': 'INV-0008',
  'amount_kobo': amount,
  'reason': reason,
  'method': 'transfer',
  'issued_at': '2026-11-11T12:38:00Z',
  'link': 'https://taskiem.com/r/7JX1-P2QA',
};

const creditWordsBuyer =
    'Your transfer of ₦1,400 also arrived, after invoice INV-0008 was paid. It\'s kept as your credit with Mama Tunde\'s Market and pays your next bill from them. To get it back, ask them for a refund here.\nCredit note CRN-2026-0003';

/// A receipt's card in the linked chat, as [mine] (the seller's) or theirs.
Map<String, Object?> receiptCard({bool mine = false, String method = 'transfer', String? detail = 'Wema Bank', String event = 'issued', String id = 'rc-1', String at = '2026-11-11T12:36:00Z'}) => linkCard(
  id,
  {
    'doc': 'receipt',
    'event': event,
    'reference': 'RCT-2026-0042',
    'id': 'r-RCT-2026-0042',
    'amount_kobo': 140000,
    'note': mine
        ? 'Ada\'s Kitchen paid ₦1,400 ${method == 'wallet' ? 'from their Taskiem wallet' : 'by transfer'}'
        : 'You paid ₦1,400 ${method == 'wallet' ? 'from your wallet' : 'by transfer'}',
    'receipt': receiptJson(method: method, detail: detail, voided: event == 'voided'),
  },
  at,
  mine: mine,
);

Map<String, Object?> creditCard({String at = '2026-11-11T12:38:00Z'}) => linkCard(
  'cr-1',
  {'doc': 'credit', 'event': 'issued', 'reference': 'CRN-2026-0003', 'id': 'c-1', 'amount_kobo': 140000, 'note': creditWordsBuyer, 'credit': creditJson()},
  at,
);

Map<String, Object?> openTransfer({int minutes = 29, int seconds = 12}) => {
  'state': 'open',
  'longer': true,
  'bank_name': 'Wema Bank',
  'account_number': '7821004963',
  'account_name': 'Taskiem / Mama Tunde\'s Market',
  'amount_kobo': 140000,
  'expires_at': linkAt.add(Duration(minutes: minutes, seconds: seconds)).toIso8601String(),
};

/// How Pay from wallet goes, as GET /v1/bills/{id} says it.
Map<String, Object?> walletRoute({List<String> stepUp = const ['pin', 'fingerprint', 'passkey']}) => {
  'route': 'wallet',
  'fee_kobo': 0,
  'arrives': 'now',
  'note': 'Taskiem wallet to Taskiem wallet. Free, and it arrives at once.',
  'step_up': stepUp,
};

Map<String, Object?> bankRoute() => {
  'route': 'bank',
  'why': 'supplier_no_wallet',
  'fee_kobo': 1100,
  'arrives': 'minutes',
  'note': 'Mama Tunde\'s Market has no Taskiem wallet, so this goes by bank transfer. Fee about ₦11 · arrives in a few minutes.',
  'step_up': ['pin', 'passkey'],
};

/// The bill, as GET /v1/bills/{id} (and …/transfer) answer it.
Map<String, Object?> billJson({List<String> ways = const ['transfer', 'taskiem', 'wallet_now'], Map<String, Object?>? transfer, int due = 140000, Map<String, Object?>? payNow, int paying = 0, Map<String, Object?>? pending}) => {
  'id': 'B1',
  'link': 'L1',
  'supplier': 'S1',
  'supplier_name': 'Mama Tunde\'s Market',
  'reference': 'INV-0008',
  'lines': [
    {'description': 'Phone case, black', 'quantity': 1, 'unit_kobo': 120000},
  ],
  'amount_kobo': 140000,
  'paid_kobo': 140000 - due,
  'due_kobo': due,
  'status': due == 0 ? 'paid' : 'open',
  'allow_part_payments': false,
  'disputed': false,
  'declared_paid_kobo': 0,
  'paying_kobo': paying,
  'sent_kobo': 0,
  'uncounted_kobo': 0,
  'mirrored_at': '2026-11-11T12:20:00Z',
  'created_at': '2026-11-11T12:20:00Z',
  'transfer': transfer,
  'ways_to_pay': due == 0 ? <String>[] : ways,
  'pay_now': ?(due == 0 ? null : (payNow ?? (ways.contains('wallet_now') || ways.contains('wallet_approval') ? walletRoute(stepUp: ways.contains('wallet_now') ? const ['pin', 'fingerprint', 'passkey'] : const []) : null))),
  'pending': ?pending,
};

/// A payment from Taskiem under way, as GET /v1/bills/{id} says it.
Map<String, Object?> billPending({String state = 'approval', List<String>? approvers = const ['Tunde'], String since = '2026-11-11T12:35:00Z'}) => {
  'state': state,
  'payment_id': 'p1',
  'amount_kobo': 140000,
  'approvers': ?(state == 'approval' || state == 'setup_approval' ? approvers : null),
  'since': since,
};

/// What POST /v1/bills/{id}/pay-now answers.
Map<String, Object?> payNowAnswer(String state, {String route = 'wallet', String? reason, List<String>? approvers, bool turnedOn = false}) => {
  'state': state,
  'route': route,
  'turned_on': ?(turnedOn ? true : null),
  'run_id': 'run-1',
  'reason': ?reason,
  'approvers': ?approvers,
  'payment': {
    'id': 'p1',
    'bill': 'B1',
    'connection': 'L1',
    'amount_kobo': 140000,
    'reference': 'INV-0008',
    'status': state == 'paid' ? 'succeeded' : 'pending',
    'token': 'TKB1',
    'route': route,
    'created_at': '2026-11-11T12:36:00Z',
    'created_by': 'u1',
  },
};

/// A linked chat with its fixture's messages and [extra] after them; the
/// bill read from [bill]; [also] answers first; every request in [calls].
({ChatsData chats, LinkConversation conv}) linkedChat({
  required List<Map<String, Object?>> extra,
  Map<String, Object?> Function()? bill,
  Future<http.Response?> Function(http.Request req)? also,
  List<http.Request>? calls,
  DateTime? now,
}) {
  final f = Fixture('chat-tunde');
  final chats = ChatsData(
    f.auth(
      also: (req) async {
        calls?.add(req);
        final own = await also?.call(req);
        if (own != null) return own;
        final p = req.url.path;
        if (req.method == 'GET' && p == '/v1/link-chats/$linkId/messages' && !req.url.queryParameters.containsKey('after')) {
          final page = f.json(p);
          (page['messages'] as List).addAll(extra);
          return okJson(page);
        }
        if (bill != null && req.method == 'GET' && (p == '/v1/bills/B1' || p == '/v1/bills/B1/transfer' || p == '/v1/bills/INV-0008')) return okJson(bill());
        if (req.method == 'GET' && p == '/v1/payments/balance') return okJson({'available_kobo': 18650000, 'from': 'wallet', 'quotes_fee': false, 'wallet': true});
        if (req.method == 'GET') return null;
        return okJson(<String, Object>{});
      },
    ),
    now: () => now ?? linkAt,
  )..load();
  final conv = ListLinkChatsResponse.fromJson(f.json('/v1/link-chats')).conversations.firstWhere((c) => c.link == linkId);
  return (chats: chats, conv: conv);
}

// --- a person's chat with a business ---

/// The person's chat's clock.
final personAt = DateTime.utc(2026, 11, 16, 12, 6);

/// A stand-in server for a person's chat: answers by "METHOD /path".
class PersonApi {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};

  http.Client client() => MockClient((req) async {
    calls.add(req);
    final f = routes['${req.method} ${req.url.path}'];
    if (f == null) return http.Response(jsonEncode({'error': 'not here'}), 404, headers: {'content-type': 'application/json'});
    var out = f(req);
    if (out is Future) out = await out;
    if (out is http.Response) return out;
    return okJson(out ?? <String, Object>{});
  });

  List<http.Request> sent(String method, String path) => calls.where((c) => c.method == method && c.url.path == path).toList();

  Auth auth() {
    final a = Auth(
      transport: Transport(base: 'http://localhost', token: 'tok', client: client()),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': null,
      'personal': true,
      'roles': <String>[],
      'permissions': <String>[],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Tolu Ade', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

Map<String, Object?> personChat() => {
  'id': 'c1',
  'business': 'b1',
  'name': 'Ada’s Kitchen',
  'last': 'Invoice INV-0031',
  'last_at': '2026-11-16T12:05:00Z',
  'last_mine': false,
  'unread': 0,
  'muted': false,
  'archived': false,
  'blocked': false,
  'blocked_you': false,
  'offers': 'no',
  'ask_offers': false,
  'hours': {'open': true, 'line': 'Open now · Yaba'},
  'typing': false,
};

/// The invoice's card, due (its two buttons) or paid.
Map<String, Object?> invoiceMessage({bool paid = false, List<String> ways = const ['transfer', 'wallet']}) => {
  'id': 'm-inv',
  'mine': false,
  'kind': 'card',
  'body': 'Party tray for 50 guests',
  'card': {
    'type': 'invoice',
    'invoice_id': 'I31',
    'reference': 'INV-0031',
    'title': 'Party tray for 50 guests',
    'total_kobo': 8500000,
    'status': paid ? 'paid' : 'sent',
    'paid_kobo': paid ? 8500000 : 0,
    'due_kobo': paid ? 0 : 8500000,
    'paid_at': ?(paid ? '2026-11-16T12:07:00Z' : null),
    'pay_from_wallet': ?(paid ? null : ways.contains('wallet')),
    'ways_to_pay': ?(paid ? null : ways),
    'url': 'https://pay.taskiem.test/i/31',
  },
  'read_at': null,
  'created_at': '2026-11-16T12:05:00Z',
};

Map<String, Object?> personReceiptMessage({bool voided = false, String id = 'm-rct', String? line, String at = '2026-11-16T12:07:00Z'}) => {
  'id': id,
  'mine': false,
  'kind': 'card',
  'body': 'Receipt RCT-2026-0117',
  'card': {
    'type': 'receipt',
    'reference': 'RCT-2026-0117',
    'invoice_id': 'I31',
    'title': 'Receipt RCT-2026-0117',
    'line': line ?? 'invoice INV-0031',
    'status': voided ? 'voided' : 'paid',
    'total_kobo': 8500000,
    'receipt': receiptJson(method: 'wallet', detail: null, amount: 8500000, number: 'RCT-2026-0117', order: null, invoice: 'INV-0031', voided: voided),
  },
  'read_at': null,
  'created_at': at,
};

Map<String, Object?> personCreditMessage() => {
  'id': 'm-crn',
  'mine': false,
  'kind': 'card',
  'body': 'Credit note CRN-2026-0003',
  'card': {
    'type': 'credit',
    'reference': 'CRN-2026-0003',
    'invoice_id': 'I31',
    'title': 'Credit note CRN-2026-0003',
    'line': 'Your transfer of ₦85,000 also arrived, after invoice INV-0031 was paid. It\'s kept as your credit with Ada’s Kitchen and pays your next bill from them. To get it back, ask them for a refund here.\nCredit note CRN-2026-0003',
    'status': 'credit',
    'total_kobo': 8500000,
    'credit': {...creditJson(amount: 8500000), 'invoice_number': 'INV-0031', 'invoice_id': 'I31'},
  },
  'read_at': null,
  'created_at': '2026-11-16T12:09:00Z',
};

/// The invoice's transfer, as GET or POST …/invoices/I31/transfer answer it.
Map<String, Object?> personTransfer({String state = 'open', int minutes = 58, int seconds = 40, String? closedBy}) => {
  'invoice': 'I31',
  'reference': 'INV-0031',
  'due_kobo': state == 'paid' || state == 'closed' ? 0 : 8500000,
  'state': state,
  'closed_by': ?closedBy,
  'pay_from_wallet': state == 'open',
  if (state != 'none') ...{
    'bank_name': 'Wema Bank',
    'account_number': '7821004963',
    'account_name': 'Taskiem / Ada’s Kitchen',
    'amount_kobo': 8500000,
    'expires_at': personAt.add(Duration(minutes: minutes, seconds: seconds)).toIso8601String(),
  },
};

/// A person's chat with Ada's Kitchen holding [messages].
PersonApi personChatApi(List<Map<String, Object?>> Function() messages, {Map<String, Object?> Function()? transfer}) {
  final api = PersonApi();
  api.routes['GET /v1/me/chats/c1'] = (_) => personChat();
  api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': messages(), 'more': false};
  api.routes['POST /v1/me/chats/c1/read'] = (_) => okJson(<String, Object>{}, 204);
  api.routes['GET /v1/me/chats/c1/invoices/I31/transfer'] = (_) => (transfer ?? () => personTransfer(state: 'none'))();
  api.routes['POST /v1/me/chats/c1/invoices/I31/transfer'] = (_) => personTransfer();
  return api;
}
