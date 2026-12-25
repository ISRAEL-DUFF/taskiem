// The stand-in server for the Money and stock series, Bundle 3 (Episode 3, Money
// in, money out; Ada's Kitchen): the Taskiem chat's recorded answers as
// film_ada_ep45_world.dart has them, with
//  - two money-in cards in the Taskiem chat (₦37,500 for INV-0014 asks; ₦12,000
//    fits no invoice), the match and Later answers, and Chidi's chat with the
//    receipt card Taskiem sent for Ada (money-match-in-chat);
//  - the Wallet (balance, the saved withdrawal account) and the withdraw
//    (money-take-money-out);
//  - Chidi's paid party tray order, now Refund due, the bank list, the name
//    check, the prepared payment and its PIN confirm (money-pay-it-back).
// Also builds the app's home as main.dart does (Chats, Today, Wallet, Orders).
// Not a test.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/orders_tab.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';

import 'film_ada_ep45_world.dart';
import 'pay_in_chat_fakes.dart' show linkCard, receiptJson;
import 'support.dart';

/// Chidi's chat: the fixture's "Eko Events Co." in the story's name.
const chidiLink = '4c55f224-761c-4c46-b3cb-fa8a615189eb';

const _receive = {
  'available': true,
  'plan': true,
  'on': true,
  'default_owner_type': 'client_end_business',
  'two_approvers_above_kobo': 0,
  'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
  'withdraw_to': {'bank_code': '058', 'bank_name': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Obi'},
  'sweep': {'mode': 'weekly', 'day': 'friday', 'time': '18:00', 'above_kobo': 0, 'keep_kobo': 0, 'fee_allowance_kobo': 0, 'minimum_kobo': 0},
};

Map<String, dynamic> _msg(String id, String kind, Object text, String at) => {
  'id': id,
  'channel': 'web',
  'inbound': false,
  'kind': kind,
  'text': text is String ? text : jsonEncode(text),
  'created_at': at,
};

class MoneyB3World extends AdaWorld {
  MoneyB3World() : super(chineduInvoice: true) {
    invoices[0]['customer'] = {'name': 'Chidi Okonkwo'};
  }

  /// The two cards in the Taskiem chat, as the server last said them.
  Map<String, dynamic> card1 = {
    'entry_id': 'M9',
    'amount_kobo': 3750000,
    'from': 'C•••',
    'into': 'Taskiem wallet',
    'at': '2026-11-12T10:42:00Z',
    'state': 'ask',
    'suggestion': {'id': 's-1', 'kind': 'invoice', 'number': 'INV-0014', 'customer': 'C•••', 'due_kobo': 3750000},
  };
  Map<String, dynamic> card2 = {
    'entry_id': 'M10',
    'amount_kobo': 1200000,
    'from': 'C•••',
    'into': 'Taskiem wallet',
    'at': '2026-11-12T10:51:00Z',
    'state': 'none',
  };
  Map<String, dynamic>? matched;

  /// The wallet and the withdraw.
  bool withdrawn = false;

  /// The refund: Chidi's cancelled party tray, paid by transfer, now Refund due.
  String refundStatus = 'refund_due';
  bool refundPaid = false;

  Map<String, dynamic> get refundOrder => {
    'id': 'S7',
    'reference': 'AK-2044',
    'kind': 'order',
    'status': refundStatus,
    'customer': {'name': 'Chidi Okonkwo', 'phone': '•••0188'},
    'basket': [
      {'name': 'Party tray, 10 plates', 'quantity': 1, 'line_kobo': 3750000},
    ],
    'total_kobo': 3750000,
    'fulfilment': 'pickup',
    'payment': 'at_order',
    'paid_by': 'transfer',
    'paid_at': '2026-11-12T08:05:00Z',
    'decided_at': '2026-11-12T10:30:00Z',
    'created_at': '2026-11-12T08:00:00Z',
  };

  Map<String, dynamic> payment({String status = 'prepared'}) => {
    'id': 'p1',
    'saved_id': 's1',
    'personal': false,
    'payee': 'Account ••6789',
    'bank_name': 'Guaranty Trust Bank',
    'account': '••6789',
    'account_name': 'CHIDI OKONKWO',
    'amount_kobo': 3750000,
    'purpose': 'refund',
    'purpose_note': '',
    'note': '',
    'first_payment': true,
    'changed_account': false,
    'needs_ok': '',
    'status': status,
    'reason': null,
    'fee_kobo': status == 'sending' ? 2500 : null,
    'run_id': null,
    'started_from': 'tools',
    'prepared_by': 'u1',
    'confirmed_by': null,
    'created_at': '2026-11-12T11:00:00Z',
    'confirmed_at': null,
    'finished_at': null,
    'again': false,
  };

  Map<String, dynamic> get _receiptCard {
    final r = receiptJson(amount: 3750000, number: 'RCT-2026-0014', order: null, invoice: 'INV-0014', method: 'transfer', detail: 'Taskiem wallet');
    return linkCard(
      'rc-1',
      {
        'doc': 'receipt',
        'event': 'issued',
        'reference': 'RCT-2026-0014',
        'id': 'r-RCT-2026-0014',
        'amount_kobo': 3750000,
        'note': 'Chidi Okonkwo paid ₦37,500 by transfer',
        'receipt': {...r, 'paid_at': '2026-11-12T10:44:00Z'},
      },
      '2026-11-12T10:44:00Z',
      mine: true,
    );
  }

  http.Response? _chidiChat(http.Request req, Fixture f) {
    final p = req.url.path;
    if (req.method == 'GET' && p == '/v1/link-chats') {
      final raw = jsonEncode(f.json(p)).replaceAll('Eko Events Co.', 'Chidi Okonkwo');
      return http.Response(raw, 200, headers: {'content-type': 'application/json'});
    }
    if (req.method == 'GET' && p == '/v1/link-chats/$chidiLink/messages' && !req.url.queryParameters.containsKey('after')) {
      return ok({
        'messages': [
          {...linkCard('t1', {}, '2026-11-12T08:02:00Z') , 'kind': 'text', 'card': null, 'body': 'Good morning. I am sending the ₦37,500 for the lunch now.', 'sender_name': 'Chidi', 'mine': false},
          ?(matched != null ? _receiptCard : null),
        ],
      });
    }
    if (req.method == 'GET' && p.startsWith('/v1/link-chats/$chidiLink/')) return ok({'items': <Object>[], 'refs': <Object>[]});
    return null;
  }

  @override
  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    // The Taskiem chat: the diary, then the two cards (and the match).
    if (req.method == 'GET' && p == '/v1/taskiem-chat') {
      return ok({
        'messages': [
          {'id': 'd1', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': 'Sold 2 Jollof rice, 1 Zobo: ₦8,500 (transfer)', 'created_at': '2026-11-12T09:40:00Z'},
          {'id': 'd2', 'channel': 'web', 'inbound': false, 'kind': 'diary', 'text': 'Sold 1 Meat pie, 2 Coke (50cl): ₦2,200 (cash)', 'created_at': '2026-11-12T10:05:00Z'},
          _msg('c-1', 'money_in', card1, '2026-11-12T10:42:00Z'),
          ?matched,
          _msg('c-2', 'money_in', card2, '2026-11-12T10:51:00Z'),
        ],
      });
    }
    if (req.method == 'GET' && p == '/v1/chat-alerts/match-options') {
      return ok({
        'options': [
          {'kind': 'invoice', 'number': 'INV-0013', 'customer': 'R••• F••• L••', 'due_kobo': 17450000},
        ],
      });
    }
    if (req.method == 'POST' && p == '/v1/taskiem-chat/money-match') {
      sent.add('POST $p ${req.body}');
      final m = _msg('m-9', 'matched', {
        'entry_id': 'M9',
        'amount_kobo': 3750000,
        'kind': 'invoice',
        'number': 'INV-0014',
        'invoice_id': 'I14',
        'payment_id': 'p-1',
        'words': 'Matched to INV-0014. It is now paid.',
        'state': 'matched',
      }, '2026-11-12T11:11:00Z');
      matched = m;
      card1 = {...card1, 'state': 'matched', 'number': 'INV-0014', 'done': 'Matched to INV-0014.'};
      final i = invoices.indexWhere((x) => x['id'] == 'I14');
      invoices[i] = {...AdaWorld.chinedu(status: 'paid'), 'customer': {'name': 'Chidi Okonkwo'}};
      return ok({
        'messages': [m],
        'cards': [_msg('c-1', 'money_in', card1, '2026-11-12T10:42:00Z')],
      });
    }
    if (req.method == 'POST' && p == '/v1/taskiem-chat/money-in/c-2/answer') {
      sent.add('POST $p ${req.body}');
      card2 = {...card2, 'state': 'later', 'done': 'Left for later. It waits in To match.'};
      return ok({
        'cards': [_msg('c-2', 'money_in', card2, '2026-11-12T10:51:00Z')],
      });
    }
    // The Wallet.
    if (req.method == 'GET') {
      switch (p) {
        case '/v1/settings/receive-money':
          return ok(_receive);
        case '/v1/receive-money/balance':
          return ok({'available_kobo': 38250000, 'ledger_kobo': 38250000, 'currency': 'NGN', 'at': '2026-11-12T11:05:00Z'});
        case '/v1/saved/provider':
          return ok({
            'owner': true,
            'wallet': {'available': true, 'plan': true},
            'providers': [
              {'id': 'paystack', 'name': 'Paystack'},
            ],
          });
        case '/v1/money/entries':
          if (req.url.queryParameters['movements'] == 'true') {
            return ok({
              'entries': [
                {'id': 'E1', 'movement': 'E1', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 3750000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'T998877', 'when': '2026-11-12T10:44:00Z', 'vendor': 'Chidi Okonkwo', 'to_match': false, 'statuses': 1},
                {'id': 'E2', 'movement': 'E2', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 4800000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'T998811', 'when': '2026-11-10T10:00:00Z', 'vendor': 'Ibinabo George', 'to_match': false, 'statuses': 1},
              ],
              'totals': {'count': 2, 'in_settled_kobo': 8550000, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
              'channels': ['iswallet/taskiem'],
            });
          }
        case '/v1/payments/balance':
          return ok({'available_kobo': 38250000, 'from': 'wallet', 'quotes_fee': false, 'wallet': true});
        case '/v1/payments/banks':
          return ok({
            'banks': [
              {'code': '058', 'name': 'Guaranty Trust Bank', 'likely': req.url.queryParameters['account'] == '0123456789'},
              {'code': '044', 'name': 'Access Bank', 'likely': req.url.queryParameters['account'] == '0123456789'},
              {'code': '011', 'name': 'First Bank of Nigeria'},
              {'code': '057', 'name': 'Zenith Bank'},
            ],
            'from': 'iswallet/taskiem',
          });
        case '/v1/storefront/orders':
          return ok({'orders': [refundOrder]});
        case '/v1/storefront/orders/AK-2044':
          return ok({'order': refundOrder, 'revealed': false, 'payments': <Object>[]});
        case '/v1/storefront/orders/AK-2044/deliveries':
          return ok({'deliveries': <Object>[], 'not_ready': ''});
      }
    }
    if (req.method == 'POST') {
      switch (p) {
        case '/v1/receive-money/withdraw':
          sent.add('POST $p ${req.body}');
          final b = jsonDecode(req.body) as Map;
          if (b['pin'] != '4829') return ok({'error': 'That PIN is not right. 4 tries left.', 'code': 'pin_wrong'}, 403);
          withdrawn = true;
          return ok({'run_id': 'r1', 'workflow_id': 'w1', 'request_id': 'k', 'created': true}, 201);
        case '/v1/payments/name-check':
          return ok({
            'account': '••6789',
            'banks': [
              {'bank_name': 'Guaranty Trust Bank', 'bank_code': '058', 'account_name': 'CHIDI OKONKWO'},
              {'bank_name': 'Access Bank', 'bank_code': '044', 'problem': 'No account ••6789 at Access Bank.'},
            ],
          });
        case '/v1/payments':
          sent.add('POST $p ${req.body}');
          return ok({'payment': payment()}, 201);
        case '/v1/payments/p1/confirm':
          sent.add('POST $p ${req.body}');
          final b = jsonDecode(req.body) as Map;
          if (b['pin'] == '4829') {
            refundPaid = true;
            return ok({'payment': payment(status: 'sending')}, 202);
          }
          return ok({'error': 'confirm with your PIN', 'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000}, 403);
        case '/v1/storefront/orders/AK-2044/refunded':
          sent.add('POST $p ${req.body}');
          refundStatus = 'refunded';
          return ok({'ok': true});
      }
    }
    return super.answer(req);
  }

  /// Ada's session: the fixture's own business and person, who may also pay.
  Future<ChatsData> open(WidgetTester t, {int tab = 0}) async {
    await t.pumpWidget(const SizedBox());
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final fx = Fixture('chat-tools');
    final prefs = Prefs(MemoryKeyStore());
    await t.runAsync(prefs.load);
    final auth = fx.auth(also: (req) async => _chidiChat(req, fx) ?? await answer(req));
    final me = fx.json('/v1/me');
    me['permissions'] = [...(me['permissions'] as List), 'money.pay'];
    auth.me = Me.fromJson(me);
    final chats = ChatsData(auth, now: () => fx.at, prefs: prefs)..load();
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: HomeTabs(
          count: () => chats.tabCount,
          counted: chats,
          tabs: [
            (
              label: 'Chats',
              icon: 'b-chat',
              build: (context) => ChatsScreen(
                data: chats,
                onSearchAll: () {},
                onOpen: (c) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ConversationScreen(data: ConversationData(chats, c, follow: false)))),
                onOpenTaskiem: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TaskiemScreen(data: TaskiemData(chats, follow: false)))),
              ),
            ),
            (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.shrink()),
            (label: 'Wallet', icon: 'b-bank', build: (_) => WalletPage(auth: chats.auth, now: () => fx.at, tab: true)),
            (label: 'Orders', icon: 'b-box', build: (_) => OrdersTab(auth: chats.auth, now: () => fx.at)),
          ],
        ),
      ),
    );
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
      await t.pump();
    }
    await t.pump(const Duration(seconds: 1));
    return chats;
  }
}
