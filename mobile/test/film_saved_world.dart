// The world of the Saved objects series (video/series/saved): a stateful
// stand-in server for the saved-things routes, and Bisi Oladipo, who keeps
// some things of her own (You › Settings › Saved things) and some for her
// bakery, Bisi's Bakes (Settings › Saved things in the business).
//
// Everything a film saves, changes or removes stays in the lists, so the page
// shows it when it reads again. Built on the app's own test helpers
// (my_chats_test.dart's Api, saved_stub.dart's savedThing, passkey_test.dart's
// FakePasskeys); nothing in mobile/lib is changed.
//
// HOW TO ADD A ROUTE: put it in [SavedWorld.also] (a section per feature,
// below), return an http.Response, or null to let the shell's own routes
// answer. Keep sections in this order: lists, kinds, banks and checks,
// reveal, groups, suggestions, runs, files, import, shared cards.
//
// The hero (decided): Bisi Oladipo, 34, Lagos; the bakery is Bisi's Bakes.
// Nothing here is a real brand, bank customer or number.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/app/prefs.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/kit/mobile.dart' show TkRoute;
import 'package:taskiem/screens/home_tabs.dart';
import 'package:taskiem/screens/signed_in.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_you_ep910_world.dart' show youRoutes;
import 'my_chats_test.dart' show Api;
import 'passkey_test.dart' show FakePasskeys;
import 'saved_stub.dart' show savedThing, savedKind;
import 'support.dart';

/// Tuesday 24 November 2026, 12:45 (the phone's clock reads 13:00 in the film).
final bisiNow = DateTime.utc(2026, 11, 24, 12, 45);

const _wallet = {'channel': 'iswallet/taskiem', 'name': 'Your Taskiem wallet', 'wallet': true};

/// The banks a list offers (what GET /v1/banks and /v1/me/banks answer).
const savedBanks = [
  {'code': '000014', 'name': 'Access Bank'},
  {'code': '000013', 'name': 'Guaranty Trust Bank'},
  {'code': '000016', 'name': 'First Bank of Nigeria'},
  {'code': '000015', 'name': 'Zenith Bank'},
  {'code': '000004', 'name': 'United Bank for Africa'},
  {'code': '000011', 'name': 'Unity Bank'},
  {'code': '100004', 'name': 'OPay'},
  {'code': '090267', 'name': 'Kuda Microfinance Bank'},
  {'code': '000007', 'name': 'Fidelity Bank'},
];

/// A bank's short name as a hint shows it ("GTBank ••6789").
String shortBank(String name) => switch (name) {
  'Guaranty Trust Bank' => 'GTBank',
  'First Bank of Nigeria' => 'First Bank',
  'United Bank for Africa' => 'UBA',
  'Kuda Microfinance Bank' => 'Kuda',
  _ => name,
};

/// Whose lists: Bisi's own ('mine') or the bakery's ('business').
enum SavedOwner { mine, business }

/// The stand-in server for the saved-things routes, with Bisi's things.
class SavedWorld {
  SavedWorld({List<Map<String, dynamic>>? mine, List<Map<String, dynamic>>? business, this.passkeys = true})
    : mine = mine ?? bisiOwnThings(),
      business = business ?? bakeryThings() {
    api = Api();
    youRoutes(api, group: false, person: false);
  }

  /// Bisi's own things, then the bakery's, as the lists hold them.
  final List<Map<String, dynamic>> mine;
  final List<Map<String, dynamic>> business;

  /// The kinds each owner made (SavedKind JSON).
  final List<Map<String, dynamic>> myKinds = [];
  final List<Map<String, dynamic>> kinds = [];

  /// The shell's own routes (You's chats list, and any a film adds).
  late final Api api;

  /// A path that answers with this status (to film an error).
  final Map<String, int> fail = {};

  /// Every saved-things request, as "POST /v1/me/saved".
  final calls = <String>[];

  /// Whether this phone has a passkey (FakePasskeys is put in place by [bisiSetUp]).
  final bool passkeys;

  /// Whether a payments account is connected to the bakery (names are checked).
  bool connected = true;

  /// Account numbers in full, by thing id (reveal shows them).
  final Map<String, String> numbers = {'m-mum': '0123456789', 'b-flour': '2012345678', 'b-landlord': '2023456781'};

  int _n = 100;

  /// The bank's name for an account, as the bank gives it (name-check).
  final Map<String, String> bankNames = {'2012345678': 'ALHAJI MUSA IBRAHIM', '2023456781': 'OLAMIDE PROPERTIES LTD'};

  static http.Response json(Object? b, [int status = 200]) => http.Response(jsonEncode(b ?? {}), status, headers: {'content-type': 'application/json; charset=utf-8'});

  List<Map<String, dynamic>> listOf(bool me) => me ? mine : business;
  Map<String, dynamic>? byId(List<Map<String, dynamic>> l, String id) => l.where((x) => x['id'] == id).firstOrNull;

  /// The hint a list shows for a thing (SavedObject.hint).
  String hintFor(String kind, Map<String, dynamic> d) {
    switch (kind) {
      case 'bank_account':
        final n = '${d['account_number'] ?? ''}';
        return '${shortBank('${d['bank_name'] ?? ''}')} ••${n.length >= 4 ? n.substring(n.length - 4) : n}';
      case 'person':
        return '${d['phone'] ?? d['email'] ?? d['address'] ?? ''}';
      case 'place':
        return '${d['area'] ?? d['line'] ?? ''}';
      case 'text':
        final lines = '${d['body'] ?? ''}'.split('\n').length;
        return '$lines ${lines == 1 ? 'line' : 'lines'} of text';
      case 'provider_account':
        return '${d['provider'] ?? ''} ${d['number'] ?? ''}'.trim();
    }
    return '';
  }

  Map<String, dynamic> make(SavedOwner owner, Map<String, dynamic> body) {
    final kind = '${body['kind']}';
    final id = '${owner == SavedOwner.mine ? 'm' : 'b'}-${_n++}';
    final details = <String, dynamic>{...?(body['details'] as Map?)?.cast<String, dynamic>()};
    if (body['note'] != null && '${body['note']}'.isNotEmpty) details['note'] = body['note'];
    String? checkedName;
    if (kind == 'bank_account') {
      final n = '${body['account_number']}';
      details
        ..['bank_name'] = body['bank_name']
        ..['bank_code'] = body['bank_code']
        ..['code_from'] = body['code_from']
        ..['account_number'] = '••${n.substring(n.length - 4)}';
      numbers[id] = n;
      if (owner == SavedOwner.business && connected) checkedName = bankNames[n] ?? 'BISI OLADIPO';
    }
    return savedThing(id, owner.name, kind, '${body['name']}', '${body['title']}', hintFor(kind, {...details, 'account_number': details['account_number']}), details, accountName: checkedName);
  }

  /// The answer to [req] when it is a saved-things route (or one the saved
  /// screens use), else null.
  Future<http.Response?> also(http.Request req) async {
    final p = req.url.path;
    final m = req.method;
    Map<String, dynamic> body() => req.body.isEmpty ? <String, dynamic>{} : jsonDecode(req.body) as Map<String, dynamic>;

    // ---- banks and the bank's name
    if (p == '/v1/banks' || p == '/v1/me/banks') return json({'banks': savedBanks, 'from': 'iswallet/taskiem'});
    if (p == '/v1/name-check' && m == 'POST') {
      final b = body();
      final n = '${b['account_number']}';
      return json({'account_name': bankNames[n] ?? 'BISI OLADIPO', 'via': 'iswallet/taskiem'});
    }
    if (p == '/v1/saved/provider') return json({'connected': connected ? _wallet : null, 'owner': true});
    if (p == '/v1/saved/check' && m == 'POST') return json({'checked': 0, 'problems': <Object>[], 'unchecked': 0, 'via': null});

    // ---- kinds (a person's own, or the business's)
    final km = RegExp(r'^/v1/(me/)?saved-kinds(?:/([^/]+))?$').firstMatch(p);
    if (km != null) return _kindRoute(m, km.group(1) != null, km.group(2), body);

    // ---- saved things
    final sm = RegExp(r'^/v1/(me/)?saved(?:/(.*))?$').firstMatch(p);
    if (sm == null) return null;
    calls.add('$m $p');
    final me = sm.group(1) != null;
    final rest = sm.group(2);
    final list = listOf(me);
    final owner = me ? SavedOwner.mine : SavedOwner.business;
    if (fail[p] case final s?) return json({'error': 'Saved things cannot be read now.'}, s);

    if (rest == null) {
      if (m == 'GET') return json({'saved': list, 'limit': me ? 500 : 2000, 'can_check': false});
      if (m == 'POST') {
        final b = body();
        final name = '${b['name']}';
        final clash = list.where((x) => x['name'] == name).firstOrNull;
        if (clash != null) return json({'error': 'That name is taken.', 'code': 'name_taken'}, 409);
        final x = make(owner, b);
        list.add(x);
        return json({'saved': x}, 201);
      }
    }
    if (rest == 'step-up/options') return json({'publicKey': {'challenge': 'abc', 'rpId': 'taskiem.test'}});
    if (rest == 'suggestions') return json({'suggestions': <Object>[]});
    if (rest == 'suggestions/dismiss') return json({}, 204);

    final mm = RegExp(r'^([^/]+)(?:/(reveal|runs|parts|ungroup))?$').firstMatch(rest ?? '');
    if (mm == null) return null;
    final id = Uri.decodeComponent(mm.group(1)!);
    final x = byId(list, id);
    if (x == null) return json({'error': 'Not found'}, 404);
    switch (mm.group(2)) {
      case 'reveal' when m == 'POST':
        return json({'account_number': numbers[id] ?? ''});
      case 'runs' when m == 'GET':
        return json({'runs': <Object>[]});
      case null when m == 'PUT':
        final b = body();
        if (b['name'] != null && b['name'] != x['name'] && list.any((o) => o['name'] == b['name'])) return json({'error': 'That name is taken.', 'code': 'name_taken'}, 409);
        if (b['name'] != null) x['name'] = b['name'];
        if (b['title'] != null) x['title'] = b['title'];
        final d = (x['details'] as Map).cast<String, dynamic>();
        final det = (b['details'] as Map?)?.cast<String, dynamic>() ?? {};
        for (final e in det.entries) {
          if (e.value == null) {
            d.remove(e.key);
          } else {
            d[e.key] = e.value;
          }
        }
        if (b['note'] != null) d['note'] = b['note'];
        if (x['kind'] == 'bank_account' && b['account_number'] != null) {
          final n = '${b['account_number']}';
          d
            ..['bank_name'] = b['bank_name'] ?? d['bank_name']
            ..['bank_code'] = b['bank_code'] ?? d['bank_code']
            ..['account_number'] = '••${n.substring(n.length - 4)}';
          numbers[id] = n;
        }
        x['details'] = d;
        x['hint'] = hintFor('${x['kind']}', d);
        x['updated_at'] = '2026-11-24T12:45:00Z';
        return json({'saved': x});
      case null when m == 'DELETE':
        list.removeWhere((o) => o['id'] == id);
        return json({'name_back': <Object>[]});
    }
    return null;
  }

  http.Response? _kindRoute(String m, bool me, String? id, Map<String, dynamic> Function() body) {
    final list = me ? myKinds : kinds;
    if (id == null && m == 'GET') return json({'kinds': list, 'limit': 40, 'starters': starterKinds, 'to_change': true});
    if (id == null && m == 'POST') {
      final b = body();
      final k = savedKind('k-${_n++}', '${b['name']}', [for (final f in (b['fields'] as List)) {...(f as Map<String, dynamic>), 'key': f['key'] ?? '${f['label']}'.toLowerCase().replaceAll(' ', '_')}]);
      list.add(k);
      return json({'kind': k}, 201);
    }
    final k = list.where((o) => o['id'] == id).firstOrNull;
    if (k == null) return json({'error': 'Not found'}, 404);
    if (m == 'PUT') {
      final b = body();
      k['name'] = b['name'];
      k['fields'] = [for (final f in (b['fields'] as List)) {...(f as Map<String, dynamic>), 'key': f['key'] ?? '${f['label']}'.toLowerCase().replaceAll(' ', '_')}];
      return json({'kind': k});
    }
    if (m == 'DELETE') {
      list.remove(k);
      return json({}, 204);
    }
    return null;
  }

  /// Auth: a client that asks the world first, then the shell's routes.
  http.Client client() {
    final inner = api.client();
    return MockClient((req) async {
      final own = await also(req);
      if (own != null) return own;
      final r = http.Request(req.method, req.url)
        ..headers.addAll(req.headers)
        ..body = req.body;
      return http.Response.fromStream(await inner.send(r));
    });
  }

  /// Bisi, signed in on her phone with her personal account (You).
  Auth personalAuth() {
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
      'user': {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

/// A kind Taskiem offers to start from (the server's `starters`).
final starterKinds = [
  {
    'name': 'Car',
    'fields': [
      {'label': 'Plate number', 'type': 'text', 'required': true},
      {'label': 'Insurance ends', 'type': 'date'},
      {'label': 'Chassis number', 'type': 'text', 'sensitive': true},
    ],
  },
  {
    'name': 'Generator',
    'fields': [
      {'label': 'Make', 'type': 'text'},
      {'label': 'Last service', 'type': 'date'},
      {'label': 'Service by', 'type': 'phone'},
    ],
  },
  {
    'name': 'Pet',
    'fields': [
      {'label': 'Breed', 'type': 'text'},
      {'label': 'Vet', 'type': 'phone'},
      {'label': 'Next jab', 'type': 'date'},
    ],
  },
  {
    'name': 'Medical card',
    'fields': [
      {'label': 'Card number', 'type': 'text', 'sensitive': true},
      {'label': 'Hospital', 'type': 'text'},
      {'label': 'Blood group', 'type': 'choice', 'options': ['A+', 'A-', 'B+', 'B-', 'O+', 'O-', 'AB+', 'AB-']},
    ],
  },
];

Map<String, dynamic> _bank(String id, String owner, String name, String title, String bank, String code, String number, {String? checked}) => savedThing(
  id,
  owner,
  'bank_account',
  name,
  title,
  '${shortBank(bank)} ••${number.substring(number.length - 4)}',
  {'bank_name': bank, 'bank_code': code, 'code_from': 'iswallet/taskiem', 'account_number': '••${number.substring(number.length - 4)}'},
  accountName: checked,
);

/// A Smarto (a group): [parts] are (thing, label, main).
Map<String, dynamic> smartoOf(String id, String owner, String name, String title, List<(Map<String, dynamic>, String, bool)> parts) => {
  ...savedThing(id, owner, 'smart', name, title, parts.map((p) => p.$2).join(' · '), <String, dynamic>{}),
  'parts': [
    for (final (x, label, main) in parts) {'id': x['id'], 'name': x['name'], 'title': x['title'], 'kind': x['kind'], 'hint': x['hint'], 'label': label, 'main': main},
  ],
};

/// Bisi's own things (You › Settings › Saved things), at the start of the story.
List<Map<String, dynamic>> bisiOwnThings() {
  final mum = _bank('m-mum', 'mine', 'mum', 'Mum', 'Guaranty Trust Bank', '000013', '0123456789');
  final gtb = _bank('m-ade-gtb', 'mine', 'ade-gtb', 'Ade (GTBank)', 'Guaranty Trust Bank', '000013', '0198765432');
  final opay = _bank('m-ade-opay', 'mine', 'ade-opay', 'Ade (OPay)', 'OPay', '100004', '8031234567');
  final adePhone = savedThing('m-ade-phone', 'mine', 'person', 'ade-phone', 'Ade’s phone', '08031230055', {'phone': '08031230055'});
  return [
    mum,
    savedThing('m-warehouse', 'mine', 'place', 'warehouse', 'Flour store', 'Yaba', {
      'line': '14 Herbert Macaulay Way',
      'area': 'Yaba',
      'landmark': 'Opposite the filling station',
      'phone': '08031230002',
    }),
    savedThing('m-gate', 'mine', 'text', 'gate-code', 'Estate gate code', '1 line of text', {'body': '4471, press twice'}),
    savedThing('m-meter', 'mine', 'provider_account', 'home-meter', 'Home light', 'Ikeja Electric 0123456789012', {
      'type': 'electricity',
      'provider': 'Ikeja Electric',
      'number': '0123456789012',
    }),
    gtb,
    opay,
    adePhone,
    smartoOf('m-ade', 'mine', 'ade', 'Ade', [(gtb, 'GTB', true), (opay, 'Opay', false), (adePhone, 'Phone', true)]),
  ];
}

/// The bakery's things (Settings › Saved things in Bisi's Bakes).
List<Map<String, dynamic>> bakeryThings() => [
  _bank('b-flour', 'business', 'flour-man', 'Alhaji Musa (flour)', 'Zenith Bank', '000015', '2012345678', checked: 'ALHAJI MUSA IBRAHIM'),
  _bank('b-landlord', 'business', 'landlord', 'Landlord (shop rent)', 'Access Bank', '000014', '2023456781', checked: 'OLAMIDE PROPERTIES LTD'),
  savedThing('b-kunle', 'business', 'person', 'rider-kunle', 'Kunle (rider)', '08031230077', {'phone': '08031230077'}),
  savedThing('b-shop', 'business', 'place', 'shop', 'The bakery', 'Surulere', {'line': '5 Adeniran Ogunsanya Street', 'area': 'Surulere', 'landmark': 'Beside the pharmacy'}),
];

/// Passkeys stood in for the film (restored when the test ends).
void bisiSetUp() {
  final was = passkeys;
  addTearDown(() => passkeys = was);
  passkeys = FakePasskeys();
}

/// Waits for the stand-in server's answers (no pictures).
Future<void> bisiLoad(WidgetTester t, [int n = 8]) async {
  for (var i = 0; i < n; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 60)));
    await t.pump();
  }
}

/// Bisi's phone: the You home (Chats), the app's own shell.
Future<Auth> pumpBisiPersonal(WidgetTester t, SavedWorld w, {TkMode mode = TkMode.light}) async {
  final auth = w.personalAuth();
  await t.pumpWidget(TaskiemApp(mode: mode, home: YouHome(auth: auth, now: () => bisiNow, presence: false)));
  await bisiLoad(t);
  await t.pump(const Duration(seconds: 1));
  return auth;
}

/// Bisi's phone signed in to Bisi's Bakes: Chats, its ⋯ menu's Settings.
Future<Auth> pumpBisiBusiness(WidgetTester t, SavedWorld w, {TkMode mode = TkMode.light}) async {
  final f = Fixture('chats');
  final auth = f.auth(also: (req) async => w.also(req));
  final me = f.json('/v1/me');
  me['tenant_name'] = 'Bisi’s Bakes';
  me['user'] = {'id': 'u1', 'name': 'Bisi Oladipo', 'email': 'bisi@bisisbakes.example'};
  me['roles'] = ['owner'];
  me['permissions'] = [...((me['permissions'] as List?) ?? const []).cast<String>(), 'saved.manage', 'money.pay'];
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

/// Scrolls the page with a finger until [target] shows (a film's drag).
/// [sheet]: scroll the topmost scrollable (a sheet's form), not the page.
Future<void> scrollTo(Film film, WidgetTester t, Finder target, {bool sheet = false}) async {
  for (var i = 0; i < 6; i++) {
    if (target.hitTestable().evaluate().isNotEmpty) return;
    // The sheet's own list is the one that holds its first text box.
    final inSheet = find.ancestor(of: find.byType(EditableText).first, matching: find.byType(Scrollable)).first;
    await film.drag(sheet ? inSheet : find.byType(Scrollable).first, const Offset(0, -260), seconds: 0.6);
    await film.settle(2);
  }
}

/// The real route to Bisi's own list: Chats › ⋯ More › Settings › Saved things.
/// Ends on the page "Saved" (own). Say the captions around it.
Future<void> openOwnSaved(Film film, WidgetTester t) async {
  await film.tap(find.bySemanticsLabel('More').last, then: 1.0);
  await film.tap(find.text('Settings'), then: 1.2);
  await film.settle();
  await scrollTo(film, t, find.text('Saved things'));
  await film.hold(0.8);
  await film.tap(find.text('Saved things'), then: 1.2);
  await film.settle();
}

/// The real route to the bakery's list: Chats › ⋯ › Settings › Saved › Saved things.
Future<void> openBusinessSaved(Film film, WidgetTester t) async {
  await film.tap(find.bySemanticsLabel('More about the chats'), then: 1.0);
  await film.tap(find.text('Settings'), then: 1.2);
  await film.settle();
  await scrollTo(film, t, find.text('Saved things'));
  await film.hold(0.8);
  await film.tap(find.text('Saved things'), then: 1.2);
  await film.settle();
}
