// Counter sales made with no connection (docs/spec/counter.md §8): each is
// kept on the phone under its own key the moment it is made, then sent,
// oldest first, when the network is back. Sent twice it is one sale (the
// key is its Idempotency-Key). One the server refuses stops the sending
// there and says why; nothing behind it is lost.

import 'dart:async';

import 'package:flutter/foundation.dart';

import '../api/transport.dart' show ApiError, Offline;
import '../app/auth.dart';
import '../app/store.dart' show SaleWaiting;

/// How long to wait before trying again after a send that did not get
/// through: 5, 15 and 30 seconds, then every minute while the app is open.
const saleRetries = [Duration(seconds: 5), Duration(seconds: 15), Duration(seconds: 30)];
const saleRetryEvery = Duration(minutes: 1);

/// The most sales that wait on a phone: past it the counter asks for a
/// connection first, so a day's selling is never only on one phone.
const saleMaxWaiting = 200;

/// Whether the server refused a sale as it is (it can never go unchanged):
/// what was sent is wrong, not allowed, about something gone, or its key
/// was used. Anything else (no network, a busy server, a session to renew)
/// is tried again.
bool saleRefused(int status) => status == 400 || status == 403 || status == 404 || status == 409 || status == 422;

/// A waiting sale as the counter shows it.
extension SaleWaitingView on SaleWaiting {
  int get totalKobo => (json['total_kobo'] as num?)?.toInt() ?? 0;
  String get how => (json['body'] as Map?)?['paid_how'] as String? ?? '';

  /// What was sold, in a few words ("2 × Indomie, 1 × Milk").
  String get words => json['words'] as String? ?? '';

  /// Why the server refused it, when it did; null while it only waits.
  String? get refused => json['refused'] as String?;
}

/// The phone's counter sales not yet on the server.
class SaleQueue extends ChangeNotifier {
  SaleQueue(this.auth, {this.retries = saleRetries, this.retryEvery = saleRetryEvery}) {
    auth.transport.offline.addListener(_networkChanged);
    auth.onLeaving(stop);
  }

  static final _of = Expando<SaleQueue>('sale queue');

  /// The queue of a signed-in session: one for each, made when first asked.
  static SaleQueue of(Auth auth) => _of[auth] ??= SaleQueue(auth);

  final Auth auth;
  final List<Duration> retries;
  final Duration retryEvery;
  bool _sending = false;
  bool _stopped = false;
  int _tries = 0;
  Timer? _again;

  /// The sales waiting, oldest first.
  List<SaleWaiting> get waiting => auth.local?.salesWaiting() ?? List.unmodifiable(auth.salesKept);
  int get count => auth.local?.saleCount() ?? auth.salesKept.length;
  bool get full => count >= saleMaxWaiting;

  /// The first sale the server refused, which holds the others behind it.
  SaleWaiting? get held => waiting.where((s) => s.refused != null).firstOrNull;

  void _keep(SaleWaiting s) {
    final local = auth.local;
    if (local != null) {
      local.keepSale(s);
    } else {
      final i = auth.salesKept.indexWhere((x) => x.id == s.id);
      if (i < 0) {
        auth.salesKept.add(s);
      } else {
        auth.salesKept[i] = s;
      }
    }
  }

  void _drop(String id) {
    auth.local?.dropSale(id);
    auth.salesKept.removeWhere((x) => x.id == id);
  }

  /// Keeps a sale just made with no connection: [key] is its
  /// Idempotency-Key, [body] what is sent (offline, sold_at and every
  /// line's price in it), [totalKobo] and [words] what the list shows.
  void add({required String key, required Map<String, Object?> body, required int totalKobo, required String words, required DateTime at}) {
    _keep((id: key, at: at, json: {'body': body, 'total_kobo': totalKobo, 'words': words}));
    notifyListeners();
    _later();
  }

  /// A sale put away by the person: it was refused and cannot go, or was
  /// a mistake. It is gone from the phone and was never on the server.
  void remove(String id) {
    _drop(id);
    notifyListeners();
    unawaited(send());
  }

  /// A refused sale tried again as it is (the item is back, the person may
  /// now): its refusal is forgotten and the sending goes on.
  Future<void> retry(String id) async {
    final s = waiting.where((x) => x.id == id).firstOrNull;
    if (s == null) return;
    _keep((id: s.id, at: s.at, json: {...s.json}..remove('refused')));
    notifyListeners();
    await send();
  }

  void _networkChanged() {
    if (!auth.transport.offline.value) unawaited(send());
  }

  void _later() {
    _again?.cancel();
    if (_stopped || count == 0 || held != null) return;
    final wait = _tries < retries.length ? retries[_tries] : retryEvery;
    _again = Timer(wait, () => unawaited(send()));
  }

  /// Sends what waits, oldest first, until the list is empty, one is
  /// refused, or the network is gone again.
  Future<void> send() async {
    if (_sending || _stopped) return;
    _sending = true;
    _again?.cancel();
    try {
      while (!_stopped) {
        final all = waiting;
        if (all.isEmpty || all.first.refused != null) break;
        final s = all.first;
        try {
          await auth.transport.send('POST', '/v1/stock/sales', body: s.json['body'], headers: {'Idempotency-Key': s.id});
          _drop(s.id);
          _tries = 0;
          notifyListeners();
        } on ApiError catch (e) {
          if (!saleRefused(e.status)) {
            _tries++;
            break;
          }
          // Refused as it is: kept with why, and the rest wait behind it.
          _keep((id: s.id, at: s.at, json: {...s.json, 'refused': e.message}));
          notifyListeners();
          break;
        } on Offline {
          _tries++;
          break;
        }
      }
    } finally {
      _sending = false;
      _later();
    }
  }

  /// The session is going (another business, signed out): nothing more is
  /// sent with its token.
  void stop() {
    _stopped = true;
    _again?.cancel();
    auth.transport.offline.removeListener(_networkChanged);
    auth.offLeaving(stop);
    _of[auth] = null;
  }
}
