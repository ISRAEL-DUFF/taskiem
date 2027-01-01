// Worker C's addition to the Saved series world (film_saved_world.dart):
// Bisi's Taskiem chat in Bisi's Bakes. What she types goes through the real
// composer; Taskiem's answers are scripted, in the server's own words
// (engine/lang/messages/en.json), as the bubbles and reply buttons the app
// draws: a turn is "what is said" and "what Taskiem answers". A payment
// Taskiem prepares comes as the pay card (kind pay_ready) the app draws,
// whose Check and pay opens the real Confirm page, PIN and receipt.
//
// Built on film_saved_world.dart (the saved lists), film_money_b1_world.dart
// (the Wallet, the pay routes and the shell with Taskiem's own row) and
// bills_test.dart (a purchase as the server answers it). Not a test.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/taskiem.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/theme/theme.dart';

import 'film_money_b1_world.dart' show MoneyB1World, b1Payment;
import 'film_saved_world.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart';

/// What the business sells, as the `@` picker lists it: name, unit, kobo.
List<(String, String, int)> chatProducts = [('Chocolate cake', 'cake', 2500000), ('Meat pie', 'pie', 80000), ('Sliced bread', 'loaf', 150000), ('Puff-puff (6 pieces)', 'pack', 100000)];

/// The clock of the chat: 12:50 in Lagos (the phone's own clock reads 13:00).
DateTime chatNow = DateTime.utc(2026, 11, 24, 11, 50);

String _at(int seconds) => chatNow.add(Duration(seconds: seconds)).toIso8601String().replaceFirst(RegExp(r'\.\d+'), '') + (chatNow.isUtc ? '' : 'Z');

/// One thing said and what Taskiem answers: [says] is what the film types
/// (or the button's title), [answers] Taskiem's messages.
class Turn {
  Turn(this.says, this.answers, {this.reply, this.then});
  final String says;
  final List<Map<String, dynamic>> answers;

  /// When the person presses a reply button: its id.
  final String? reply;

  /// Runs when the turn is taken (a payment that is now to pay).
  final void Function()? then;
}

/// Taskiem's answer as a text bubble, with the reply buttons under it.
Map<String, dynamic> says(String text, {List<(String, String)> buttons = const [], String kind = 'text', Map<String, dynamic>? extra}) => {
  'channel': 'web',
  'inbound': false,
  'kind': kind,
  'text': text,
  if (buttons.isNotEmpty) 'buttons': [for (final (id, title) in buttons) {'id': id, 'title': title}],
  ...?extra,
};

/// The payment's card (kind pay_ready): its words, and the payment it is about.
Map<String, dynamic> payCard(String text, String paymentId) => says(text, kind: 'pay_ready', extra: {'payment': paymentId, 'payment_status': 'prepared'});

/// Bisi's Taskiem chat, her saved things, and the payments Taskiem prepares.
class BisiChat extends MoneyB1World {
  BisiChat(this.s) : super(first: false) {
    // The things the chat films call by name that the series' lists do not hold yet.
    s.mine.add(savedThing('m-landlord', 'mine', 'bank_account', 'landlord', 'Landlord (flat)', 'GTBank ••3456', {
      'bank_name': 'Guaranty Trust Bank',
      'bank_code': '000013',
      'code_from': 'iswallet/taskiem',
      'account_number': '••3456',
    }));
    s.business.firstWhere((x) => x['id'] == 'b-shop')['details'] = {'line': '5 Adeniran Ogunsanya Street', 'area': 'Surulere', 'landmark': 'Beside the pharmacy', 'phone': '08031230055'};
    s.business.addAll([
      savedThing('b-tolu', 'business', 'person', 'tolu', 'Tolu Bankole', 'tolu@tolu.example', {'phone': '08031230099', 'email': 'tolu@tolu.example'}),
      savedThing('b-warehouse', 'business', 'place', 'warehouse', 'Bakery stockroom', 'Ikeja', {
        'line': '21 Obafemi Awolowo Way',
        'area': 'Ikeja',
        'landmark': 'Beside the pharmacy',
        'phone': '08031230123',
      }),
      savedThing('b-meter', 'business', 'provider_account', 'shop-meter', 'Bakery light', 'Ikeja Electric 0987654321098', {
        'type': 'electricity',
        'provider': 'Ikeja Electric',
        'number': '0987654321098',
        'name_on_it': 'BISIS BAKES',
      }),
    ]);
  }

  final SavedWorld s;

  /// The business's products as the Stock route answers (set when the shell opens).
  Map<String, dynamic>? stock;

  /// What the film says, in order, and what Taskiem answers.
  final List<Turn> script = [];

  /// Things said that the script did not expect (a film checks it is empty).
  final List<String> unexpected = [];

  /// The messages of the chat, oldest first.
  final List<Map<String, dynamic>> thread = [];

  /// Payments Taskiem prepared, by id, and those paid.
  final Map<String, Map<String, dynamic>> payments = {};

  /// A payment as it reads once paid, when it is more than the status (a meter's token).
  final Map<String, Map<String, dynamic>> paidAs = {};
  final Set<String> paidIds = {};
  int _m = 0;

  Map<String, dynamic> pay(String id, Map<String, dynamic> p) => payments[id] = p;

  Map<String, dynamic> _paymentNow(String id) {
    final p = payments[id]!;
    if (!paidIds.contains(id)) return p;
    return paidAs[id] ?? {...p, 'status': 'paid', 'fee_kobo': 0};
  }

  List<Map<String, dynamic>> _view() => [
    for (final m in thread)
      if (m['payment'] != null && payments[m['payment']] != null) {...m, 'payment_status': paidIds.contains(m['payment']) ? 'paid' : 'prepared'} else m,
  ];

  static http.Response _json(Object? b, [int status = 200]) => SavedWorld.json(b, status);

  @override
  Future<http.Response?> answer(http.Request req) async {
    final p = req.url.path;
    final saved = await s.also(req);
    if (saved != null) return saved;
    if (req.method == 'GET') {
      if (p.startsWith('/v1/customer-chats')) return _json({'chats': <Object>[]});
      if (p == '/v1/link-chats') return _json({'conversations': <Object>[]});
      if (p == '/v1/links') return _json({'links': <Object>[], 'sent': <Object>[]});
      if (p == '/v1/stock' && stock != null) return _json(stock);
      if (p == '/v1/chat-alerts') return _json({'alerts': <Object>[]});
      if (p == '/v1/chat-briefing') return _json({'ready': false, 'day': '2026-11-24', 'key': 'briefing:2026-11-24', 'put_off': true, 'part': 'afternoon', 'now': '12:50'});
      if (p == '/v1/taskiem-chat') {
        if (req.url.queryParameters.containsKey('after')) return _json({'messages': <Object>[]});
        return _json({'messages': _view()});
      }
      final pm = RegExp(r'^/v1/payments/([^/]+)$').firstMatch(p);
      if (pm != null && payments.containsKey(pm.group(1))) return _json({'payment': _paymentNow(pm.group(1)!)});
    } else {
      if (p == '/v1/taskiem-chat') {
        final b = jsonDecode(req.body.isEmpty ? '{}' : req.body) as Map<String, dynamic>;
        final said = '${b['text'] ?? ''}'.trim();
        if (script.isEmpty) {
          unexpected.add(said);
          return _json({'messages': <Object>[]});
        }
        final turn = script.removeAt(0);
        if (turn.says != said) unexpected.add('said "$said", the script says "${turn.says}"');
        turn.then?.call();
        final out = <Map<String, dynamic>>[
          if (said.isNotEmpty) {'id': 'q${++_m}', 'channel': 'web', 'inbound': true, 'kind': 'text', 'text': said, 'created_at': _at(_m * 20)},
          for (final a in turn.answers) {...a, 'id': 'a${++_m}', 'created_at': _at(_m * 20)},
        ];
        thread.addAll(out);
        // A slip that was answered comes back as it stands now.
        final on = thread.where((m) => m['id'] == b['on'] && !out.contains(m));
        out.insertAll(0, on.toList());
        return _json({'messages': out});
      }
      final cm = RegExp(r'^/v1/payments/([^/]+)/confirm$').firstMatch(p);
      if (cm != null && payments.containsKey(cm.group(1))) {
        final id = cm.group(1)!;
        final b = jsonDecode(req.body.isEmpty ? '{}' : req.body) as Map;
        if (b['pin'] == null) {
          return _json({'error': 'confirm with your passkey, or your PIN', 'step_up': 'required', 'methods': ['passkey', 'pin'], 'pin_limit_kobo': 10000000}, 403);
        }
        paidIds.add(id);
        return _json({'payment': _paymentNow(id)});
      }
    }
    return super.answer(req);
  }
}

/// Bisi's phone in Bisi's Bakes: Chats, with Taskiem's own row (it opens her chat).
Future<BisiChat> openBisiChat(WidgetTester t, {SavedWorld? world, TkMode mode = TkMode.light, String business = 'Bisi’s Bakes'}) async {
  await t.pumpWidget(const SizedBox());
  t.view.physicalSize = const Size(390, 844);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  bisiSetUp();
  final w = BisiChat(world ?? SavedWorld());
  final f = Fixture('chat-tools');
  final prefs = Prefs(MemoryKeyStore());
  await t.runAsync(prefs.load);
  final auth = f.auth(also: w.answer);
  final base = f.json('/v1/stock');
  w.stock = {
    ...base,
    'items': [
      for (final (i, n) in chatProducts.indexed)
        {'id': '${i + 1}', 'name': n.$1, 'available': true, 'stock': 12, 'unit': n.$2, 'price_kobo': n.$3, 'cost_kobo': n.$3 ~/ 2, 'reorder_level': 4, 'target_level': 16, 'low': false},
    ],
    'low': 0,
  };
  final me = f.json('/v1/me');
  me['tenant_name'] = business;
  me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
  me['roles'] = ['owner'];
  me['permissions'] = [...((me['permissions'] as List?) ?? const []).cast<String>(), 'saved.manage', 'money.pay'];
  auth.me = Me.fromJson(me);
  final chats = ChatsData(auth, now: () => chatNow, prefs: prefs)..load();
  await t.pumpWidget(
    TaskiemApp(
      mode: mode,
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
          (label: 'Wallet', icon: 'b-bank', build: (_) => const SizedBox.shrink()),
          (label: 'Orders', icon: 'b-box', build: (_) => const SizedBox.shrink()),
        ],
      ),
    ),
  );
  await bisiLoad(t);
  await t.pump(const Duration(seconds: 1));
  return w;
}

/// The chat's own composer box (not the box the "@" picker may open).
Finder chatBox(WidgetTester t) {
  final ctrl = (find.descendant(of: find.byType(TaskiemScreen), matching: find.byType(EditableText)).evaluate().first.widget as EditableText).controller;
  return find.byWidgetPredicate((w) => w is EditableText && w.controller == ctrl).first;
}

/// A payment of the series, as the server answers it ([b1Payment] with Bisi's things).
Map<String, dynamic> bisiPayment(String id, {required String payee, required String name, required String bank, required String account, required int kobo, required String purpose, String? savedId}) =>
    b1Payment(id, payee: payee, name: name, bank: bank, account: account, kobo: kobo, purpose: purpose, savedId: savedId, first: false);
