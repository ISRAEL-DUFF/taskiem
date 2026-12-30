// The world of the Money and stock series, Episode 2 (Pay many, pay bills):
// Ada Obi of Ada's Kitchen on the owner's phone. Her bottom bar (Chats,
// Today, Wallet, Orders), the Wallet with its card and balance, the pay
// forms the catalogue offers an owner, and her chat with Bayo Rice Mills.
// Shared by the three films of the bundle; a copy of nothing else, so the
// other series' world files stay as they are.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show LinkConversation, Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart' show ConversationData, ConversationScreen;
import 'package:taskiem/chat/orders_tab.dart' show OrdersTab;
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/chat/today_tab.dart';
import 'package:taskiem/chat/wallet_page.dart';
import 'package:taskiem/screens/home_tabs.dart';

import 'support.dart';

/// Wednesday 11 November 2026, 13:40 in Lagos (the fixture's day).
final worldNow = DateTime.utc(2026, 11, 11, 12, 40);

http.Response ok(Object b, [int status = 200]) => http.Response.bytes(utf8.encode(jsonEncode(b)), status, headers: {'content-type': 'application/json; charset=utf-8'});

/// Ada, the owner, who may pay people.
Me adaMe(Fixture f) {
  final me = Map<String, dynamic>.from(f.json('/v1/me'));
  me['tenant_name'] = 'Ada’s Kitchen';
  me['permissions'] = [...(me['permissions'] as List), 'money.pay', 'money.pay.batch'];
  me['user'] = {...(me['user'] as Map<String, dynamic>), 'name': 'Ada Obi', 'email': 'ada@adaskitchen.test', 'phone': '+2348031230000'};
  return Me.fromJson(me);
}

const receive = {
  'available': true,
  'plan': true,
  'on': true,
  'default_owner_type': 'client_end_business',
  'two_approvers_above_kobo': 0,
  'account': {'account_number': '9900000001', 'bank_name': 'Wema Bank', 'account_name': 'Ada’s Kitchen'},
};

Map<String, dynamic> _action(String id, String title, String line, List<Map<String, dynamic>> fields) => {
  'id': id,
  'title': title,
  'line': line,
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
  'fields': fields,
};

/// The catalogue an owner who may pay is given (what Wallet > Send reads).
final catalogue = {
  'topics': [
    {
      'id': 'money',
      'name': 'Money',
      'icon': 'money',
      'color': 'lime',
      'actions': [
        _action('pay.account', 'Pay an account number', 'To any bank account number', [
          {'key': 'account', 'label': 'Account number', 'kind': 'account'},
          {'key': 'bank', 'label': 'Bank', 'kind': 'bank'},
          {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
          {
            'key': 'for',
            'label': 'What is it for?',
            'kind': 'choice',
            'choices': ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other'],
          },
        ]),
        _action('pay.person', 'Pay someone', 'From your balance, checked with the bank', [
          {'key': 'who', 'label': 'Who are you paying?', 'hint': 'One of your saved accounts, like @chidi.', 'kind': 'payee'},
          {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
          {
            'key': 'for',
            'label': 'What is it for?',
            'kind': 'choice',
            'choices': ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other'],
          },
        ]),
      ],
    },
  ],
};

/// The Wallet's answers on Wednesday: ₦412,000 available, two payments.
http.Response? walletAnswer(http.Request req) {
  if (req.method != 'GET') return null;
  final q = req.url.queryParameters;
  Map<String, Object?> summary(String from, String to) => {
    'from': from,
    'to': to,
    'in_settled_kobo': 36000000,
    'in_pending_kobo': 0,
    'out_settled_kobo': 4500000,
    'out_pending_kobo': 0,
    'fees_kobo': 0,
    'fee_rate_bp': 150,
    'channels': <Object>[],
    'invoices_paid': 1,
    'invoices_paid_kobo': 3750000,
    'leaks_opened': 0,
    'leaks_opened_kobo': 0,
    'leaks_open': 0,
    'leaks_open_kobo': 0,
    'recovered_kobo': 0,
    'unit': 'hour',
    'buckets': <Object>[],
    'riders': <Object>[],
  };
  return switch (req.url.path) {
    '/v1/settings/receive-money' => ok(receive),
    '/v1/receive-money/balance' => ok({'available_kobo': 41200000, 'ledger_kobo': 41200000, 'currency': 'NGN', 'at': '2026-11-11T12:30:00Z'}),
    '/v1/payments/balance' => ok({'available_kobo': 41200000, 'from': 'wallet', 'quotes_fee': false, 'wallet': true}),
    '/v1/saved/provider' => ok({
      'owner': true,
      'wallet': {'available': true, 'plan': true},
      'providers': <Object>[],
    }),
    '/v1/chat/actions' => ok(catalogue),
    '/v1/money/summary' => ok(summary(q['from'] ?? '', q['to'] ?? '')),
    '/v1/money/entries' => ok({
      'entries': [
        {'id': 'M1', 'movement': 'M1', 'kind': 'payment', 'direction': 'in', 'amount_kobo': 3750000, 'status': 'settled', 'channel': 'paystack/main', 'when': '2026-11-11T09:00:00Z', 'vendor': 'Chidi Okonkwo', 'to_match': false, 'statuses': 1},
        {'id': 'M2', 'movement': 'M2', 'kind': 'payout', 'direction': 'out', 'amount_kobo': 6500000, 'status': 'settled', 'channel': 'iswallet/taskiem', 'when': '2026-11-10T14:30:00Z', 'description': 'Bayo Rice Mills', 'to_match': false, 'statuses': 1},
      ],
      'totals': {'count': 2, 'in_settled_kobo': 0, 'in_pending_kobo': 0, 'out_settled_kobo': 0, 'out_pending_kobo': 0, 'fees_kobo': 0, 'other_currencies': 0},
      'channels': <Object>[],
    }),
    '/v1/money/unmatched' => ok({'payments': <Object>[]}),
    '/v1/money/leaks' => ok({'leaks': <Object>[], 'totals': {'open': 0, 'open_kobo': 0, 'recovered_kobo': 0}}),
    _ => null,
  };
}

/// Ada's phone: Chats, Today, Wallet, Orders, as the bar has them; [also]
/// answers first, then the Wallet's answers, then the recorded fixture.
({Auth auth, ChatsData chats, Widget home}) adaPhone(Fixture f, {Future<http.Response?> Function(http.Request req)? also}) {
  final auth = f.auth(
    also: (req) async {
      final own = await also?.call(req);
      if (own != null) return own;
      return walletAnswer(req);
    },
  );
  auth.me = adaMe(f);
  final chats = ChatsData(auth, now: () => worldNow)..load();
  final home = HomeTabs(
    count: () => 0,
    tabs: [
      (label: 'Chats', icon: 'b-chat', build: (context) => ChatsScreen(
          data: chats,
          onOpen: (c) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => _Open(chats: chats, conv: c))),
        ),
      ),
      (label: 'Today', icon: 'b-home', build: (_) => TodayTab(auth: auth, now: () => worldNow)),
      (label: 'Wallet', icon: 'b-bank', build: (_) => WalletPage(auth: auth, now: () => worldNow, tab: true)),
      (label: 'Orders', icon: 'b-box', build: (_) => OrdersTab(auth: auth)),
    ],
  );
  return (auth: auth, chats: chats, home: home);
}

/// Lets the recorded server's answers in, without a picture.
Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 8; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
    await t.pump();
  }
  await t.pump(const Duration(milliseconds: 400));
}

/// A linked chat opened as the app opens it, its data put away with it.
class _Open extends StatefulWidget {
  const _Open({required this.chats, required this.conv});
  final ChatsData chats;
  final LinkConversation conv;

  @override
  State<_Open> createState() => _OpenState();
}

class _OpenState extends State<_Open> {
  late final ConversationData _data = ConversationData(widget.chats, widget.conv);

  @override
  void dispose() {
    _data.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => ConversationScreen(data: _data);
}
