// Signing in, staying signed in and signing out (docs/spec/mobile-app.md
// §3.6, §5.2). Every way in asks for a device session: the token is kept in
// the phone's secure storage, and on opening the app it is checked with
// GET /v1/me, so a person stays signed in until the session ends (30 days
// unused, 180 at most, or signed out from Your phones).

import 'dart:async';

import 'package:flutter/foundation.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import 'session.dart';
import 'store.dart';
import 'you_money.dart';

enum AuthState { checking, signedOut, signedIn, outdated }

/// Whether version [a] is older than [b] ("0.1.0" < "0.10.0"), by number.
bool olderThan(String a, String b) {
  List<int> parts(String v) => v.split('+').first.split('.').map((x) => int.tryParse(x) ?? 0).toList();
  final x = parts(a), y = parts(b);
  for (var i = 0; i < 3; i++) {
    final p = i < x.length ? x[i] : 0, q = i < y.length ? y[i] : 0;
    if (p != q) return p < q;
  }
  return false;
}

class Auth extends ChangeNotifier {
  Auth({required this.transport, required this.store, this.version = '0.1.0'}) : api = TaskiemApi(transport) {
    // A session that ends while the app is open (signed out from another
    // phone, a password changed) signs this phone out at once.
    transport.onSessionEnded = () {
      // Moving to another business ends this session on the server: the one
      // that takes its place is being opened.
      if (state == AuthState.signedIn && _opening == 0) _forget();
    };
  }

  final Transport transport;
  final SessionStore store;
  final TaskiemApi api;

  /// Called when the person is signed out, to forget what was theirs on
  /// this phone (Prefs.forgetPerson).
  Future<void> Function()? onForget;

  /// Called on Sign out before the session ends, while the server still
  /// takes it (this phone's notifications taken off: lib/app/notify.dart).
  Future<void> Function()? beforeSignOut;

  /// This app's version, checked against the lowest the server serves.
  final String version;

  AuthState state = AuthState.checking;

  /// Who is signed in, once they are.
  Me? me;

  /// The person's own money (docs/spec/personal-money.md): the same person,
  /// as the owner of their own wallet; the business's money screens given
  /// it work on the person's money, at its /v1/me/ addresses
  /// (lib/app/you_money.dart).
  late final Auth you = YouMoney(this);

  /// Whether this is the person's own money ([you]), not a business's.
  bool get isYou => false;

  /// auth.tsx can: any of the permissions, "a|b".
  bool can(String perm) => perm.split('|').any((p) => me?.permissions.contains(p) ?? false);

  /// Signed in by a session kept from before (opening the app), not just
  /// now: the app lock asks for the phone's lock only then.
  bool restored = false;

  /// Counts the sessions this app has had: a new one on signing in, on
  /// switching business and on signing out. What belongs to a session (the
  /// chats, the stream, the screens open on it) starts afresh with each.
  int session = 0;

  /// This session itself: what is kept in memory for it (an Expando's key)
  /// goes with it, so nothing of one business is met again in the next.
  Object get thisSession {
    if (_thisIs != session) {
      _thisIs = session;
      _this = Object();
    }
    return _this;
  }

  Object _this = Object();
  int _thisIs = 0;

  /// What the phone keeps of this business's chats (lib/app/store.dart):
  /// open while signed in, once who is signed in is known; null before,
  /// or where the phone cannot keep it (the screens then work without).
  LocalStore? get local => _local;
  set local(LocalStore? s) {
    _local = s;
    LocalStore.current = s;
    // The pages read are kept in it too (Today, Money, Orders: K4).
    transport.pages = s;
    if (s == null) transport.offline.value = false;
  }

  LocalStore? _local;

  /// Voice recordings kept where the phone has no store (a test, a
  /// personal session): each with the business it was made in, so a
  /// switch keeps them for it (docs/spec/voice.md §13). Forgotten on
  /// signing out, as the stores are.
  final voiceKept = <KeptVoice>[];

  /// How many voice recordings this business has not sent yet: asked
  /// before signing out, which loses them.
  int get voiceUnsent {
    final tenant = me?.tenantId?.toString();
    return (local?.voiceCount() ?? 0) + voiceKept.where((v) => v.json['tenant'] == null || v.json['tenant'] == tenant).length;
  }

  /// Every recording on the phone not sent yet, of every business: signing
  /// out wipes them all, so all are counted when it asks.
  Future<int> voiceUnsentAll() async {
    var others = 0;
    try {
      others = await LocalStore.voiceWaitingElsewhere(store.keys, except: local);
    } on Object {
      // The others could not be counted: this business's are.
    }
    return (local?.voiceCount() ?? 0) + voiceKept.length + others;
  }

  /// Told just before this session's token goes (another business, signed
  /// out): what sends for the session stops first, so nothing of one
  /// business goes with another's token.
  final _leaving = <void Function()>{};
  void onLeaving(void Function() f) => _leaving.add(f);
  void offLeaving(void Function() f) => _leaving.remove(f);
  void _leave() {
    for (final f in [..._leaving]) {
      f();
    }
  }

  /// Moves on with each session taken up or let go, from the moment it
  /// starts (`session` moves once it is in place): an answer about the one
  /// before is then no longer wanted.
  int _turn = 0;

  /// Sessions being opened now (signing in, another business).
  int _opening = 0;

  /// The store of who [m] is, to open at the next start too, and whether the
  /// session is a personal one; [open] when it is already the right one.
  /// Null on the person's own side, or where the phone cannot keep it (the
  /// screens then ask the server).
  Future<LocalStore?> _storeOf(Me m, {LocalStore? open}) async {
    final at = _turn;
    // The person's own side keeps no business's chats: what was kept of a
    // business is not opened on it (the next start asks the server). That
    // the session is a personal one is kept, so opening the app offline
    // opens You, not a business.
    if (m.personal == true) {
      try {
        await store.keys.write('scope', null);
        await store.keys.write('personal', '1');
      } on Object {
        // Read again from the server next time.
      }
      return null;
    }
    try {
      await store.keys.write('personal', null);
    } on Object {
      // As above.
    }
    final tenant = m.tenantId?.toString();
    final user = m.user?.id;
    if (tenant == null || user == null) return open;
    final scope = LocalStore.scopeOf(tenant, user);
    LocalStore? s = open;
    try {
      if (s?.scope != scope) s = await LocalStore.open(scope, store.keys);
      s!.write('me', m.toJson());
      // Never the store to open once another session is being taken up.
      if (at == _turn) await store.keys.write('scope', scope);
      return s;
    } on Object {
      // Not kept on this phone: the screens ask the server, as before.
      if (!identical(s, open)) s?.close();
      return null;
    }
  }

  /// Who the server says this session is. Another business or person than
  /// the one shown: the session starts afresh, so nothing of the one stays
  /// under the other.
  Future<void> _isMe(Me m) async {
    final at = _turn;
    final was = me;
    final other =
        (m.personal == true) != personal || (was != null && ('${was.tenantId}' != '${m.tenantId}' || (was.user != null && m.user != null && was.user!.id != m.user!.id)));
    final open = other ? null : local;
    final s = await _storeOf(m, open: open);
    if (at != _turn) {
      if (!identical(s, open)) s?.close();
      return;
    }
    if (other) _leave();
    if (!identical(s, local)) {
      local?.close();
      local = s;
    }
    me = m;
    _keptPersonal = m.personal == true;
    if (other) session++;
  }

  /// The store of the business last signed in, and who that was, as kept:
  /// for opening at once, offline too.
  Future<Me?> _keptMe() async {
    try {
      final scope = await store.keys.read('scope');
      if (scope == null) return null;
      local = await LocalStore.open(scope, store.keys);
      final j = local!.read('me');
      return j is Map ? Me.fromJson(j.cast<String, dynamic>()) : null;
    } on Object {
      local = null;
      return null;
    }
  }

  /// Opening the app: a kept token is checked; one the server no longer
  /// knows (ended, expired) is forgotten and the person signs in again.
  /// Offline, a kept token is trusted until the server can be asked.
  Future<void> start() async {
    final String? t;
    try {
      t = await store.token();
    } on Object {
      // The phone's secure storage could not be read (on Android, its keys
      // lost after a backup is restored): the token is as good as gone.
      return _forgetQuietly();
    }
    // Signed in before, and who it was kept on the phone: the app opens at
    // once on what it kept, as WhatsApp does, offline too; the server is
    // asked meanwhile, and its answer takes over (an ended session signs
    // out, an app too old asks to be updated).
    if (t != null) {
      final kept = await _keptMe();
      if (kept != null) {
        transport.token = t;
        restored = true;
        session++;
        me = kept;
        _set(AuthState.signedIn);
        unawaited(_checkKept());
        return;
      }
    }
    // An app older than the server serves asks to be updated, rather than
    // failing in ways nobody can see. Offline, or the server not saying, the
    // app goes on.
    if (await _tooOld() == true) return _set(AuthState.outdated);
    if (t == null) return _set(AuthState.signedOut);
    transport.token = t;
    restored = true;
    session++;
    try {
      _keptPersonal = await store.keys.read('personal') == '1';
    } on Object {
      _keptPersonal = false;
    }
    try {
      await _isMe(await api.me());
      _set(AuthState.signedIn);
    } on ApiError catch (e) {
      // Only 401 means the session has ended. A 403 is a session that is
      // good but held (an administrator asked to add a passkey): kept.
      if (e.status == 401) {
        await _forgetQuietly();
      } else {
        _set(AuthState.signedIn);
      }
    } on Offline {
      _set(AuthState.signedIn);
    } on Object {
      // An answer this app cannot read: signing in again is the way on,
      // never the opening screen for good.
      await _forgetQuietly();
    }
  }

  /// Whether the server no longer serves this version (GET /v1/app/config);
  /// null when it could not be asked, or its answer not read.
  Future<bool?> _tooOld() async {
    try {
      final old = olderThan(version, (await api.appConfig()).minVersion);
      _looked = now();
      return old;
    } on Object {
      return null;
    }
  }

  /// When [_tooOld] last had an answer, by the clock [now] (a test's own).
  DateTime? _looked;
  DateTime Function() now = DateTime.now;

  /// How long before the app, come back to, asks again.
  static const _lookAgain = Duration(minutes: 10);

  /// Asking now, for an app come back to twice, or a press beside it.
  Future<bool>? _asking;

  /// The app is in front again: an app left open for days would otherwise
  /// never hear that it is too old, nor of what is new about its person (new
  /// terms).
  Future<void> again() async {
    final at = _looked;
    if (state == AuthState.outdated) {
      await tryAgain();
    } else if (state != AuthState.checking && (at == null || now().difference(at) > _lookAgain)) {
      if (state == AuthState.signedIn) return _checkKept();
      final turn = _turn;
      if (await _tooOld() == true && turn == _turn && state == AuthState.signedOut) _set(AuthState.outdated);
    }
  }

  /// Update Taskiem's Try again, and every time it is come back to: the app
  /// goes on once the server serves it. False when it could not be asked.
  Future<bool> tryAgain() => _asking ??= _tryAgain().whenComplete(() => _asking = null);

  Future<bool> _tryAgain() async {
    final old = await _tooOld();
    if (old != false || state != AuthState.outdated) return old != null;
    if (transport.token == null) {
      await start();
    } else {
      // It was open when it became too old: on as it was, asking for the
      // phone's lock as a session opened again does.
      restored = true;
      _set(AuthState.signedIn);
      unawaited(_checkKept());
    }
    return true;
  }

  /// Opened from what was kept, or come back to: the server asked, its
  /// answer taking over.
  Future<void> _checkKept() async {
    final at = _turn;
    if (await _tooOld() == true && at == _turn) return _set(AuthState.outdated);
    try {
      final m = await api.me();
      if (at != _turn) return;
      await _isMe(m);
      if (at == _turn) notifyListeners();
    } on ApiError catch (e) {
      if (at == _turn && e.status == 401) await _forgetQuietly();
    } on Object {
      // Offline: what was kept stands.
    }
  }

  /// Forgets the session even if the phone's storage will not take it.
  Future<void> _forgetQuietly() async {
    try {
      await _forget();
    } on Object {
      if (state != AuthState.signedOut) _set(AuthState.signedOut);
    }
  }

  /// Email and password.
  Future<void> signIn(String email, String password) async {
    final s = await api.login(body: LoginRequest(email: email, password: password, bearer: true, device: await store.device()));
    await _signedIn(s.token, personal: s.personal == true);
  }

  /// Asks for a code on the person's WhatsApp or Telegram; answers the
  /// server's sentence, the same for any number.
  Future<String> sendCode(String phone) async {
    final r = await api.chatSigninStart(body: ChatSigninStartRequest(phone: phone));
    return r.status ?? 'If a Taskiem account can sign in with this number, a code is on its way to it on WhatsApp or Telegram.';
  }

  /// Signs in with the code.
  Future<void> signInWithCode(String phone, String code) async {
    final s = await api.chatSigninVerify(body: ChatSigninVerifyRequest(phone: phone, code: code, bearer: true, device: await store.device()));
    // Someone in no business, or on a phone not yet proved for their
    // businesses, has their own side: personal, and You opens.
    await _signedIn(s.token, personal: s.personal == true);
  }

  /// The person's own side (docs/spec/taskiem-for-everyone.md §6, §7): a
  /// session in no business. Opened offline, before the server has said
  /// who it is, what the phone kept says.
  bool get personal => me == null ? _keptPersonal : me!.personal == true;

  /// The session kept on this phone is a personal one (You).
  bool _keptPersonal = false;

  /// The phone way in (§5.1): a 6-digit code to [phone], by WhatsApp where
  /// the number is on it, else by SMS; [sms] asks for SMS. Answers how it
  /// went (`whatsapp` or `sms`; staging's test mode: `taskiem_chat`, or
  /// `test` with the code itself).
  Future<PhoneStartResponse> sendPhoneCode(String phone, {bool sms = false, String? chatCode}) =>
      api.phoneStart(body: PhoneStartRequest(phone: phone, via: sms ? 'sms' : null, chatCode: chatCode));

  /// Checks the code: a number with an account signs in to it (null comes
  /// back); a new number answers the ticket that makes its account, and one
  /// whose account was long unused the same with `ask` (§5.4: "Is this a
  /// new number for you?").
  Future<({String ticket, bool ask})?> verifyPhoneCode(String phone, String code) async {
    final r = await api.phoneVerify(body: PhoneVerifyRequest(phone: phone, code: code, bearer: true, device: await store.device()));
    if (r.status == 'new' || r.status == 'ask_new') {
      final ticket = r.ticket;
      if (ticket == null) throw ApiError(500, {'error': 'Something went wrong. Try again.'});
      return (ticket: ticket, ask: r.status == 'ask_new');
    }
    await _signedIn(r.token, personal: r.personal ?? true);
    return null;
  }

  /// The session of a long unused number said to be still theirs: it opens
  /// nothing until a second proof (POST /v1/auth/phone/mine), so the app is
  /// not signed in with it, and it is never kept on the phone.
  ({String token, bool personal})? _held;
  bool get holding => _held != null;

  /// "It's still mine": the ways to prove it as the server names them (the
  /// held session waiting for one), or none and where to write for help.
  Future<({Map<String, dynamic>? ways, String? support})> phoneStillMine(String ticket) async {
    final r = await api.phoneStillMine(body: PhoneStillMineRequest(ticket: ticket, bearer: true, device: await store.device()));
    final token = r.token;
    if (r.status != 'prove' || token == null) return (ways: null, support: r.supportEmail);
    transport.token = token;
    _held = (token: token, personal: r.personal ?? true);
    return (ways: r.ways?.toJson() ?? const <String, dynamic>{}, support: null);
  }

  /// Proved: the held session is an ordinary one, and the app opens.
  Future<void> openHeld() async {
    final h = _held;
    if (h == null) return;
    _held = null;
    await _signedIn(h.token, personal: h.personal);
  }

  /// The email's link opened in the app while the proof waits.
  Future<void> proveHeldByLink(String token) async {
    await api.secondProofEmailVerify(body: SecondProofEmailVerifyRequest(token: token));
    await openHeld();
  }

  /// Not proving it now: the held session ends.
  Future<void> letHeldGo() async {
    if (_held == null) return;
    _held = null;
    try {
      await api.logout();
    } on Object {
      // It opens nothing, and ends by itself.
    }
    if (state == AuthState.signedOut) transport.token = null;
  }

  /// Whether this phone has been proved, by an email's link opened
  /// somewhere: the server says (GET /v1/me).
  Future<bool> deviceProved() async {
    if (_held != null) return (await api.me()).secondProof?.deviceProved == true;
    await refreshMe();
    return me?.secondProof?.deviceProved == true;
  }

  /// A personal account on a new number: its name, 18 or over, the terms.
  /// [newToMe] answers "Is this a new number for you?" with yes; [terms] are
  /// those that were shown.
  Future<void> createPersonal(String ticket, String name, {bool newToMe = false, TermsAsked? terms}) async {
    final r = await api.phoneCreate(
      body: PhoneCreateRequest(ticket: ticket, name: name, adult: true, terms: true, termsVersion: terms?.termsVersion, privacyVersion: terms?.privacyVersion, newToMe: newToMe ? true : null, bearer: true, device: await store.device()),
    );
    // A new account: Set your PIN is offered before the app opens.
    offerPin = true;
    try {
      await _signedIn(r.token, personal: r.personal ?? true);
    } on Object {
      offerPin = false;
      rethrow;
    }
  }

  /// Back to the person's own side, **You** (POST /v1/me/switch).
  Future<void> switchToYou() async {
    final s = await api.switchBusiness(body: const SwitchBusinessRequest(personal: true));
    final restoredBefore = restored;
    await _signedIn(s.token, personal: true);
    restored = restoredBefore;
  }

  /// Start something (§18): a business ([kind] `business`, a [name] and
  /// what it does) or workflows (an optional name). The session moves into
  /// it (POST /v1/me/start, answered with its token).
  Future<void> startSomething({required String kind, String? name, List<String>? kinds}) async {
    final r = await api.startSomething(body: StartSomethingRequest(kind: kind, name: name == null || name.isEmpty ? null : name, kinds: kinds));
    await _signedIn(r.token);
  }

  /// Moves this phone's session to another of the person's businesses: the
  /// same session in every way but the business (POST /v1/me/switch).
  Future<void> switchTo(String tenantId) async {
    final s = await api.switchBusiness(body: SwitchBusinessRequest(tenantId: tenantId));
    final restoredBefore = restored;
    await _signedIn(s.token);
    restored = restoredBefore;
  }

  /// Just signed up in the app: the home opens Taskiem's conversation first.
  bool welcome = false;

  /// Just made an account (signing up in the app, or a new number): the
  /// PIN is offered once, before the app opens (screens/you_pin.dart).
  bool offerPin = false;

  /// Who is signed in, read again (a way in added: me.factors).
  Future<void> refreshMe() async {
    final at = _turn;
    try {
      final m = await api.me();
      // Another session meanwhile: this answer is about the one before.
      if (at != _turn) return;
      await _isMe(m);
      if (at == _turn) notifyListeners();
    } on Object {
      // As it was; read again next time the app opens.
    }
  }

  /// A session made by signing up (or another way in that answers one).
  Future<void> signedInWith(String? token, {bool personal = false}) => _signedIn(token, personal: personal);

  /// Signs this phone out: the server ends its session, the token goes.
  Future<void> signOut() async {
    try {
      await beforeSignOut?.call();
    } on Object {
      // Signing out goes on whatever happens there.
    }
    try {
      await api.logout();
    } on Exception {
      // Offline or already ended: forgotten here all the same; the server's
      // session then ends by itself, and Your phones can end it sooner.
    }
    await _forget();
  }

  /// The account was deleted (`POST /v1/me/delete`): the server ended every
  /// session and dropped its pushes, so nothing is asked of it; the phone
  /// forgets the session, the person's settings, their notifications (keys
  /// and those shown) and everything kept.
  Future<void> forgetDeleted() => _forget();

  /// [personal]: what the sign-in said the session is, for when who it is
  /// cannot be read just now (offline): You opens, not a business.
  Future<void> _signedIn(String? token, {bool personal = false}) async {
    if (token == null) throw ApiError(500, {'error': 'Signed in, but no session came back. Try again.'});
    final at = ++_turn;
    _leave();
    _opening++;
    Me? m;
    LocalStore? kept;
    try {
      // The store to open next time was the last business's: let go before
      // the new session is kept, so one never opens with the other.
      try {
        await store.keys.write('scope', null);
      } on Object {
        // Written again once who it is is known.
      }
      if (at == _turn) await store.keep(token);
      try {
        await store.keys.write('personal', personal ? '1' : null);
      } on Object {
        // Read from the server when it can be.
      }
      // Asked with the new session on its own: the screens still open are
      // the last business's, and must ask and keep nothing with it.
      // Signed in: the session is good even if who-am-I cannot be read just
      // now (offline, held, an answer not understood); it is read again.
      try {
        m = await TaskiemApi(transport.signedWith(token)).me();
        if (at == _turn) kept = await _storeOf(m);
      } on Object {
        m = null;
      }
    } finally {
      _opening--;
    }
    // Signed out, or on to another business, meanwhile.
    if (at != _turn) return kept?.close();
    // All at once: the last business's store closed and the new session's
    // in its place, before any screen is told.
    local?.close();
    local = kept;
    transport.token = token;
    me = m;
    _keptPersonal = m == null ? personal : m.personal == true;
    restored = false;
    session++;
    _set(AuthState.signedIn);
  }

  Future<void> _forget() async {
    _turn++;
    offerPin = false;
    _leave();
    voiceKept.clear();
    transport.token = null;
    me = null;
    _keptPersonal = false;
    session++;
    await store.keep(null);
    try {
      await store.keys.write('personal', null);
    } on Object {
      // The token is gone: nothing is opened with it.
    }
    try {
      await onForget?.call();
    } on Object {
      // Signing out goes on whatever happens here.
    }
    // Nothing of any business stays on the phone once signed out.
    final open = local;
    local = null;
    try {
      await store.keys.write('scope', null);
      await LocalStore.wipeAll(store.keys, open: [?open]);
    } on Object {
      // The folders could not be read: the keys are gone, so the stores
      // cannot be opened again; the phone clears them in time.
    }
    _set(AuthState.signedOut);
  }

  void _set(AuthState s) {
    state = s;
    notifyListeners();
  }
}
