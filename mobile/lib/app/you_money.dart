// Money on You (docs/spec/personal-money.md §4, §5, §7): a person's own
// wallet, transfers, bills, Taskiem chat and Smartos use the business's own
// screens, given the person's money in place of a business's. The server
// mounts the business's money handlers under /v1/me/ (/v1/me/payments,
// /v1/me/bills/…, /v1/me/transactions, /v1/me/taskiem-chat …), so the app
// does the same: [YouTransport] sends each business money call to its
// /v1/me/ address, and [YouMoney] is the signed-in person seen as the owner
// of their own money (`auth.you`). A screen given `auth.you` is the same
// screen, on the person's money; given the business's `auth`, it is as it
// always was.
//
// Anything else a business has is refused here, on the phone, before it is
// asked (`not_on_you`): a personal money space is never shown as a business.

import 'dart:async';
import 'dart:convert' show jsonEncode;

import 'package:flutter/foundation.dart' show ValueNotifier;
import 'package:http/http.dart' as http;

import '../api/api.g.dart' show Me;
import '../api/transport.dart';
import 'auth.dart';
import 'store.dart' show LocalStore;

/// A business money address and the /v1/me/ one that serves the person's
/// own money (api/you_pay.go, you_wallet.go, you_chat.go).
final youRoutes = <(RegExp, String)>[
  (RegExp(r'^/v1/payments(/.*)?$'), r'/v1/me/payments$1'),
  (RegExp(r'^/v1/bills/(billers|billers/[^/]+/products|validate|purchases)$'), r'/v1/me/bills/$1'),
  (RegExp(r'^/v1/money/entries$'), '/v1/me/transactions'),
  (RegExp(r'^/v1/money/entries/([^/]+)$'), r'/v1/me/transactions/$1'),
  (RegExp(r'^/v1/money/exports/log$'), '/v1/me/statement'),
  (RegExp(r'^/v1/taskiem-chat(/menus/[^/]+/close|/files|/[^/]+/recording)?$'), r'/v1/me/taskiem-chat$1'),
  // The business's live stream: on You, the Taskiem chat's own (its
  // `taskiem` events only).
  (RegExp(r'^/v1/chat/stream$'), '/v1/me/taskiem-chat/stream'),
  (RegExp(r'^/v1/chat/actions(/[^/]+/(choices|run))?$'), r'/v1/me/chat/actions$1'),
  // Smartos: the person's own saved things (Mine).
  (RegExp(r'^/v1/saved/group$'), '/v1/me/saved/group'),
  (RegExp(r'^/v1/saved/([^/]+)/(parts|ungroup|reveal)$'), r'/v1/me/saved/$1/$2'),
  (RegExp(r'^/v1/saved/step-up/options$'), '/v1/me/saved/step-up/options'),
];

/// The passkey confirmations the person's money asks for: on You they are
/// asked of the wallet's own step-up (POST /v1/me/wallet/step-up/options).
const youStepUps = {'money.pay', 'you.withdraw', 'you.bank_account', 'you.pay_limit'};

/// The /v1/me/ address of a business money call, or null when the person's
/// own money has none (a business's own thing).
String? youPath(String path, {Object? body}) {
  final q = path.indexOf('?');
  final bare = q < 0 ? path : path.substring(0, q);
  final rest = q < 0 ? '' : path.substring(q);
  if (bare == '/v1/me/step-up/options' && body is Map && youStepUps.contains(body['operation'])) return '/v1/me/wallet/step-up/options$rest';
  if (bare == '/v1/me' || bare.startsWith('/v1/me/')) return path;
  for (final (from, to) in youRoutes) {
    final m = from.firstMatch(bare);
    if (m == null) continue;
    var out = to;
    for (var i = m.groupCount; i >= 1; i--) {
      out = out.replaceAll('\$$i', m.group(i) ?? '');
    }
    return '$out$rest';
  }
  return null;
}

/// Said for a business's thing asked on You.
ApiError notOnYou() => ApiError(403, {'error': 'That is for a business. Start something to have one.', 'code': 'not_on_you'});

/// The person's transport, with every money call at its /v1/me/ address.
/// It sends through the person's own [inner] transport: the same session,
/// network and phone.
class YouTransport extends Transport {
  YouTransport(this.inner) : super(base: inner.base, client: _Never());

  final Transport inner;

  /// The person's own transport's: every request goes through it, so it is
  /// the one that knows when the phone is offline.
  @override
  ValueNotifier<bool> get offline => inner.offline;

  @override
  String? get token => inner.token;
  @override
  set token(String? t) => inner.token = t;

  @override
  Transport signedWith(String token) => inner.signedWith(token);

  String _to(String path, {Object? body}) => youPath(path, body: body) ?? (throw notOnYou());

  @override
  Future<Object?> send(String method, String path, {Object? body, Map<String, String>? query, Map<String, String>? headers}) async =>
      inner.send(method, _to(path, body: body), body: body, query: query, headers: headers);

  @override
  Future<List<int>> bytes(String path) async => inner.bytes(_to(path));

  @override
  Future<http.StreamedResponse> stream(String path, {Map<String, String>? headers}) async => inner.stream(_to(path), headers: headers);

  @override
  Future<Object?> sendFile(String path, {required List<int> bytes, required String type, String method = 'POST', Map<String, String>? query, Duration? limit}) async =>
      inner.sendFile(_to(path), bytes: bytes, type: type, method: method, query: query, limit: limit);

  @override
  Future<Object?> uploadFiles(String path, {required List<({String field, List<int> bytes, String filename, String type})> files, Map<String, String> fields = const {}, String method = 'POST', bool endsSession = true}) async =>
      inner.uploadFiles(_to(path), files: files, fields: fields, method: method, endsSession: endsSession);
}

/// Never reached: [YouTransport] sends through the person's own transport.
class _Never extends http.BaseClient {
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) => throw StateError('sent through the person’s transport');
}

/// What the person may do with their own money: they are its one owner
/// (§4), so paying, withdrawing, reading it and seeing who paid them in
/// full are theirs; a business's books are not.
const youMoneyPermissions = ['money.pay', 'run.start', 'invoice.read', 'pii.reveal'];

/// The signed-in [person] as the owner of their own money: the business's
/// money screens, given this, work on the person's own wallet. The session,
/// who is signed in and signing out stay the person's.
class YouMoney extends Auth {
  YouMoney(this.person) : super(transport: YouTransport(person.transport), store: person.store, version: person.version) {
    person.addListener(notifyListeners);
  }

  final Auth person;

  @override
  bool get isYou => true;

  @override
  Auth get you => this;

  Me? _was;
  Me? _me;

  /// The person, as the owner of their own money: its permissions, and no
  /// business area on (links, orders, tools).
  @override
  Me? get me {
    final m = person.me;
    if (m == null) return null;
    if (!identical(m, _was)) {
      _was = m;
      _me = Me.fromJson({
        ...m.toJson(),
        'roles': ['owner'],
        'permissions': youMoneyPermissions,
        'areas': {'links': false, 'orders': false, 'storefront': false, 'stock': false, 'school': false, 'payroll': false},
        'schools': false,
      });
    }
    return _me;
  }

  @override
  set me(Me? m) => person.me = m;

  @override
  AuthState get state => person.state;
  @override
  set state(AuthState s) {}

  @override
  int get session => person.session;
  @override
  set session(int s) {}

  /// Nothing of a business's chats is kept for it on the phone.
  @override
  LocalStore? get local => null;
  @override
  set local(LocalStore? s) {}

  @override
  Future<void> refreshMe() => person.refreshMe();

  @override
  Future<void> signOut() => person.signOut();
}

/// An Idempotency-Key per payment asked for on You (§5: a payment, a
/// purchase): the same request sent again (a retry after the network
/// failed) takes the same key, so it is made once; another request, or
/// one after it was made, a new key.
class RequestKey {
  RequestKey({this.prefix = 'app'});

  /// The key's first letters: `wd` for a withdrawal (its bank narration
  /// reads "Withdrawal" and the key, so it is kept short).
  final String prefix;
  String? _for;
  String _key = '';
  int _n = 0;

  /// The key for [body].
  String of(Map<String, dynamic> body) {
    final s = jsonEncode(body);
    if (s != _for) {
      _for = s;
      _key = '$prefix-${DateTime.now().microsecondsSinceEpoch.toRadixString(36)}-${++_n}';
    }
    return _key;
  }

  /// Made: the next request is a new one.
  void done() => _for = null;
}
