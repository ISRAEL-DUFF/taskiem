// The stand-in server for the Ada's Kitchen films of Money and stock, Episode 1
// (Pay the people you owe): money-send-to-bayo, money-pay-in-the-chat,
// money-pay-from-a-message. Ada Obi, owner of Ada's Kitchen (the fixture
// "chat-tools"), who may pay (money.pay). It answers the Wallet (balance, its
// transactions), the pay catalogue, the payments and their confirm (the PIN,
// or the fingerprint where the phone has a pay key). Not a test.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/app/auth.dart' show Auth;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';

import 'film_ada_ep45_world.dart';
import 'support.dart';

/// Thursday 12 November 2026, 11:10 in Lagos (the fixture's own clock).
final b1Now = DateTime.utc(2026, 11, 12, 10, 10);

Map<String, dynamic> _field(String key, String label, String kind, {List<String>? choices, bool optional = false}) => {
  'key': key,
  'label': label,
  'kind': kind,
  'choices': ?choices,
  if (optional) 'optional': true,
};

/// The Pay catalogue: a saved person, an account number.
Map<String, dynamic> b1Actions() => {
  'topics': [
    {
      'id': 'pay',
      'name': 'Pay',
      'icon': 'money',
      'color': 'lime',
      'actions': [
        {
          'id': 'pay.person',
          'title': 'Pay someone',
          'line': 'From your balance, checked with the bank',
          'icon': 'money',
          'does': 'asks',
          'opens': 'form',
          'tool': 'pay',
          'confirm': 'passkey',
          'fields': [
            _field('who', 'Who are you paying?', 'payee'),
            _field('amount', 'How much?', 'money'),
            _field('for', 'What is it for?', 'choice', choices: ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other']),
          ],
        },
        {
          'id': 'pay.account',
          'title': 'Pay an account number',
          'line': 'Any bank: its name is checked first',
          'icon': 'money',
          'does': 'asks',
          'opens': 'form',
          'tool': 'pay',
          'confirm': 'passkey',
          'fields': [
            _field('number', 'What is the account number?', 'account'),
            _field('bank', 'Which bank is it with?', 'bank'),
            _field('amount', 'How much?', 'money'),
            _field('for', 'What is it for?', 'choice', choices: ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other']),
          ],
        },
      ],
    },
  ],
};

/// A payment with every field the API marks required.
Map<String, dynamic> b1Payment(
  String id, {
  String status = 'prepared',
  String payee = 'Bayo Rice Mills',
  String? name = 'BAYO RICE MILLS LTD',
  String bank = 'Guaranty Trust Bank',
  String account = '••6789',
  int kobo = 6500000,
  String purpose = 'stock bought',
  bool first = false,
  String? savedId = 's1',
  String startedFrom = 'chat',
}) => {
  'id': id,
  'saved_id': savedId,
  'personal': false,
  'payee': payee,
  'bank_name': bank,
  'account': account,
  'account_name': name,
  'amount_kobo': kobo,
  'purpose': purpose,
  'purpose_note': '',
  'note': '',
  'first_payment': first,
  'changed_account': false,
  'needs_ok': '',
  'status': status,
  'reason': null,
  'fee_kobo': status == 'paid' ? 0 : null,
  'run_id': null,
  'started_from': startedFrom,
  'prepared_by': 'u1',
  'confirmed_by': null,
  'created_at': '2026-11-12T10:08:00Z',
  'confirmed_at': null,
  'finished_at': null,
  'again': false,
};

/// Ada's Kitchen, Wallet and payments.
class MoneyB1World extends AdaWorld {
  MoneyB1World({this.first = true, this.fingerprint = false});

  /// "First payment to this account" is said on the Confirm page.
  final bool first;

  /// The phone has Ada's pay key: Pay is asked of the fingerprint.
  final bool fingerprint;

  /// The Taskiem chat's messages as the film places them (newest last).
  final List<Map<String, dynamic>> chat = [];

  /// What the payment being made is (set by the film's route).
  Map<String, dynamic> next = b1Payment('p1');
  String? paidId;

  bool get isPaid => paidId != null;

  /// Extra answers a film adds (a chat's messages, a card).
  Future<http.Response?> Function(http.Request req)? extra;

  static const _headers = {'content-type': 'application/json'};

  @override
  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    final mine = await extra?.call(req);
    if (mine != null) return mine;
    if (req.method == 'GET') {
      switch (p) {
        case '/v1/chat/actions':
          return ok(b1Actions());
        case '/v1/chat/actions/pay.person/choices':
          return ok({
            'fields': {
              'who': ['@bayo', '@emeka', '@chidi'],
            },
          });
        case '/v1/settings/receive-money':
          return ok({
            'available': true,
            'plan': true,
            'on': true,
            'default_owner_type': 'client_end_business',
            'two_approvers_above_kobo': 0,
            'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
            'withdraw_to': {'bank_code': '058', 'bank_name': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Obi'},
            'sweep': {'mode': 'off', 'day': 'friday', 'time': '18:00', 'above_kobo': 0, 'keep_kobo': 0, 'fee_allowance_kobo': 0, 'minimum_kobo': 0},
          });
        case '/v1/receive-money/balance':
          final left = 64250000 - (isPaid ? (next['amount_kobo'] as int) : 0);
          return ok({'available_kobo': left, 'ledger_kobo': left, 'currency': 'NGN', 'at': '2026-11-12T10:05:00Z'});
        case '/v1/money/entries':
          return ok({
            'entries': [
              if (isPaid) {'id': 'W0', 'movement': 'W0', 'kind': 'payout', 'direction': 'out', 'amount_kobo': next['amount_kobo'], 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'PAY-42', 'when': '2026-11-12T10:12:00Z', 'description': next['payee'], 'to_match': false, 'statuses': 1},
              {'id': 'W1', 'movement': 'W1', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 3750000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'T221100', 'when': '2026-11-12T08:20:00Z', 'vendor': 'Chidi Okonkwo', 'to_match': false, 'statuses': 1},
              {'id': 'W2', 'movement': 'W2', 'kind': 'account_credit', 'direction': 'in', 'amount_kobo': 12850000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'T221099', 'when': '2026-11-11T17:40:00Z', 'vendor': 'Rivers Foods Ltd', 'to_match': false, 'statuses': 1},
              {'id': 'W3', 'movement': 'W3', 'kind': 'payout', 'direction': 'out', 'amount_kobo': 3200000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'reference': 'PAY-41', 'when': '2026-11-10T09:00:00Z', 'description': 'Kunle, delivery', 'to_match': false, 'statuses': 1},
            ],
            'totals': {'count': 3, 'in_settled_kobo': 16600000, 'in_pending_kobo': 0, 'out_settled_kobo': 3200000, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
            'channels': ['iswallet/taskiem'],
          });
        case '/v1/saved/provider':
          return ok({
            'owner': true,
            'wallet': {'available': true, 'plan': true},
            'providers': [
              {'id': 'paystack', 'name': 'Paystack'},
            ],
          });
        case '/v1/taskiem-chat':
          if (chat.isNotEmpty) return ok({'messages': chat});
      }
      if (p.startsWith('/v1/payments/') && p.split('/').length == 4) {
        return ok({'payment': {...next, 'status': isPaid ? 'paid' : 'prepared'}});
      }
      return super.answer(req);
    }
    sent.add('${req.method} $p ${req.body}');
    if (p == '/v1/saved') {
      final b = jsonDecode(req.body) as Map;
      return http.Response(
        jsonEncode({
          'saved': {
            'id': 'sv1',
            'kind': 'bank_account',
            'name': b['name'],
            'title': b['title'] ?? '',
            'hint': '${b['bank_name'] ?? ''} ••${(b['account_number'] as String? ?? '000000').substring(6)}',
            'owner': 'u1',
            'to_change': false,
            'check': {'state': 'checked'},
            'details': {'account_number': b['account_number'], 'bank_name': b['bank_name']},
            'created_at': '2026-11-12T10:12:00Z',
            'updated_at': '2026-11-12T10:12:00Z',
          },
        }),
        201,
        headers: _headers,
      );
    }
    if (p == '/v1/payments') {
      return http.Response(jsonEncode({'payment': next}), 200, headers: _headers);
    }
    if (RegExp(r'^/v1/payments/[^/]+/confirm$').hasMatch(p)) {
      final b = jsonDecode(req.body.isEmpty ? '{}' : req.body) as Map;
      if (b['pin'] == null) {
        return http.Response(
          jsonEncode({
            'error': 'confirm with your passkey, or your PIN',
            'step_up': 'required',
            'methods': ['passkey', 'pin'],
            'pin_limit_kobo': 10000000,
          }),
          403,
          headers: _headers,
        );
      }
      paidId = next['id'] as String;
      return http.Response(jsonEncode({'payment': {...next, 'status': 'paid', 'fee_kobo': 0}}), 200, headers: _headers);
    }
    if (RegExp(r'^/v1/payments/[^/]+/fingerprint$').hasMatch(p)) {
      return ok({'challenge': 'Taskiem payment\n${next['id']}\n${next['amount_kobo']}\nnonce', 'expires_in': 120, 'limit_kobo': 50000000});
    }
    if (RegExp(r'^/v1/payments/[^/]+/fingerprint/confirm$').hasMatch(p)) {
      paidId = next['id'] as String;
      return http.Response(jsonEncode({'payment': {...next, 'status': 'paid', 'fee_kobo': 0}}), 200, headers: _headers);
    }
    return super.answer(req);
  }
}

/// Ada's phone: the app's home as main.dart builds it, with Chats (Taskiem's
/// own conversation opens from its row), Wallet and Orders on the bottom bar.
/// Ada Obi is the owner and may pay people (money.pay).
Future<ChatsData> openMoneyHome(WidgetTester t, MoneyB1World world, {String fixture = 'chat-tools', Future<void> Function(Auth auth)? beforeOpen}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final f = Fixture(fixture);
  final prefs = Prefs(MemoryKeyStore());
  await t.runAsync(prefs.load);
  final auth = f.auth(also: world.answer);
  final me = f.json('/v1/me');
  me['permissions'] = [...(me['permissions'] as List), 'money.pay'];
  auth.me = Me.fromJson(me);
  await t.runAsync(() async => beforeOpen?.call(auth));
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs)..load();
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
              onOpen: (c) {
                final data = ConversationData(chats, c, follow: false);
                Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ConversationScreen(data: data)));
              },
              onOpenTaskiem: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TaskiemScreen(data: TaskiemData(chats, follow: false)))),
            ),
          ),
          (label: 'Wallet', icon: 'b-bank', build: (_) => WalletPage(auth: chats.auth, tab: true, now: () => b1Now)),
          (label: 'Orders', icon: 'b-box', build: (_) => const SizedBox.shrink()),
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
