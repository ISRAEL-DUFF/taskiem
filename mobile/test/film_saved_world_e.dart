// Worker E's additions to the Saved series world (film_saved_world.dart is
// shared and left as it is): the bakery's phone with the right to read runs,
// the routes of Import from a file and "Runs that read it", and a business
// account that is not checked yet. Not a test.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/theme/theme.dart';

import 'film_saved_world.dart';
import 'saved_stub.dart' show savedThing;
import 'support.dart';

/// A route of this file's: null lets the world (then the shell) answer.
typedef EAnswer = Future<http.Response?> Function(http.Request req);

/// The bakery's phone (as [pumpBisiBusiness]), with the right to read runs,
/// and [mine] asked before the world.
Future<Auth> pumpBakeryE(WidgetTester t, SavedWorld w, {EAnswer? mine, List<String> permissions = const ['run.read'], TkMode mode = TkMode.light}) async {
  final f = Fixture('chats');
  final auth = f.auth(also: (req) async => (mine == null ? null : await mine(req)) ?? await w.also(req) ?? _settingsRoutes(req));
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Bisi’s Bakes';
  me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
  me['roles'] = ['owner'];
  me['permissions'] = [...((me['permissions'] as List?) ?? const []).cast<String>(), 'saved.manage', 'money.pay', ...permissions];
  auth.me = Me.fromJson(me);
  final prefs = Prefs(MemoryKeyStore());
  await prefs.load();
  final chats = ChatsData(auth, now: () => f.at, prefs: prefs);
  final home = HomeTabs(
    count: () => chats.tabCount,
    counted: chats,
    tabs: [
      (
        label: 'Chats',
        icon: 'b-chat',
        build: (context) => ChatsScreen(
          data: chats,
          onSearchAll: () {},
          onMenu: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SignedInScreen(auth: auth, prefs: prefs))),
        ),
      ),
      (label: 'Today', icon: 'b-home', build: (_) => const SizedBox.shrink()),
      (label: 'Wallet', icon: 'b-bank', build: (_) => const SizedBox.shrink()),
      (label: 'Orders', icon: 'b-box', build: (_) => const SizedBox.shrink()),
    ],
  );
  await t.pumpWidget(TaskiemApp(mode: mode, home: home));
  chats.load();
  await bisiLoad(t);
  await t.pump(const Duration(seconds: 1));
  return auth;
}

/// An account the bank's name has not been checked for yet (its rail does
/// not list the bank by that name), kept by the bakery.
Map<String, dynamic> packagingAccount() => savedThing(
  'b-packaging',
  'business',
  'bank_account',
  'packaging',
  'Mama Ngozi (packaging)',
  'Kuda ••3189',
  {'bank_name': 'Kuda Microfinance Bank', 'bank_code': '090267', 'code_from': 'iswallet/taskiem', 'account_number': '••3189'},
);

/// The same thing with the reason it is not checked (what the server keeps).
Map<String, dynamic> packagingUnchecked() {
  final x = packagingAccount();
  (x['check'] as Map<String, dynamic>)['problem'] = 'Your Taskiem wallet does not list Kuda by that name: choose the bank again from its list to check the name.';
  return x;
}

/// The Settings page's own reads that the recorded answers lack (what the
/// app lock film's stand-in answers too): without them its red note shows.
http.Response? _settingsRoutes(http.Request req) {
  final key = '${req.method} ${req.url.path}';
  if (key == 'GET /v1/me/whatsapp' || key == 'GET /v1/me/telegram' || key == 'GET /v1/me/slack') {
    return _json({'enabled': false, 'linked': false, 'pending': false, 'flows': false, 'pin': {'set': false}});
  }
  if (key == 'GET /v1/settings/chat-tools') return _json({'chat_tools': true});
  if (key == 'GET /v1/me/devices') return _json({'devices': <Object>[]});
  if (key == 'GET /v1/me/businesses') return _json({'businesses': <Object>[]});
  return null;
}

http.Response _json(Object b, [int status = 200]) => http.Response(jsonEncode(b), status, headers: {'content-type': 'application/json; charset=utf-8'});

/// The server's plan and result for a file of saved things (POST
/// /v1/saved/import): the first call answers with the plan and its hash, the
/// second (with `confirm`) saves what is new into [w]'s business list.
/// [rows]: line, name, title, kind, hint, and `skip` for one already saved.
EAnswer importRoute(SavedWorld w, String csv, List<Map<String, dynamic>> rows, {Map<String, dynamic> Function(String name)? thing}) {
  return (req) async {
    if (req.url.path != '/v1/saved/import' || req.method != 'POST') return null;
    final b = jsonDecode(req.body) as Map<String, dynamic>;
    if (b['confirm'] == null) return _json({'saved': false, 'hash': 'h1', 'total': rows.length, 'rows': rows});
    final added = <String>[];
    final skipped = <String>[];
    for (final r in rows) {
      final name = '${r['name']}';
      if (r['skip'] == true) {
        skipped.add(name);
        continue;
      }
      final x = thing!(name);
      w.business.add(x);
      added.add(name);
    }
    return _json({'saved': true, 'hash': 'h1', 'total': rows.length, 'added': added, 'skipped': skipped, 'failed': <Object>[], 'unchecked': <Object>[], 'left': <Object>[]});
  };
}

/// What GET /v1/saved/{id}/runs answers: the workflows' runs that read it.
EAnswer runsRoute(String id, List<Map<String, dynamic>> runs) => (req) async {
  if (req.method == 'GET' && req.url.path == '/v1/saved/$id/runs') return _json({'runs': runs});
  return null;
};

/// One run that read a saved thing.
Map<String, dynamic> runOf(String runId, String workflow, List<String> steps, int version, String status, String readAt) => {
  'name': 'rider-kunle',
  'read_at': readAt,
  'run_id': runId,
  'status': status,
  'steps': steps,
  'version': version,
  'workflow': workflow,
  'workflow_id': 'wf-$runId',
};

/// The bakery's own receiving account (what a customer is sent to pay by transfer).
Map<String, dynamic> ourAccount() => savedThing(
  'b-ours',
  'business',
  'bank_account',
  'our-account',
  'Bakery account',
  'Zenith Bank ••4402',
  {'bank_name': 'Zenith Bank', 'bank_code': '000015', 'code_from': 'iswallet/taskiem', 'account_number': '••4402'},
  accountName: 'BISIS BAKES',
);

/// Bisi signed in to the bakery on a client that asks [w] first (for a
/// screen pumped on its own, such as a customer's chat).
Auth bakeryAuth(SavedWorld w, {List<String> permissions = const ['saved.manage', 'storefront.manage', 'order.handle']}) {
  final f = Fixture('chats');
  final a = Auth(
    transport: Transport(base: 'http://localhost', token: 'tok', client: w.client()),
    store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
  );
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Bisi’s Bakes';
  me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
  me['roles'] = ['owner'];
  me['permissions'] = [...((me['permissions'] as List?) ?? const []).cast<String>(), ...permissions];
  a.me = Me.fromJson(me);
  a.state = AuthState.signedIn;
  return a;
}
