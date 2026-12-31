// Voice commands on the phone (docs/spec/voice.md §5, §13): each recording
// is kept on the phone the moment it ends, then sent, oldest first, so a
// trader can say one sale after another and lose none, with or without a
// network. The server keeps it and reads it in the background; what became
// of it comes back as a quiet line (§5 step 4) and in the voice list.

import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';

import '../api/transport.dart' show ApiError, Offline, Transport;
import '../app/auth.dart';
import '../app/store.dart' show LocalStore, VoiceWaiting;

/// How long after it was said a payment may open its sheet by itself.
const voiceJustSaid = Duration(seconds: 30);

/// Where the voice commands live on the server.
const voiceApi = '/v1/voice/commands';

/// A voice command as the server tells of it (VoiceCommand in
/// api/openapi/openapi.yaml), or one still on the phone.
class VoiceCommand {
  VoiceCommand(this.j);
  final Map<String, dynamic> j;

  String get id => j['id'] as String;
  DateTime get saidAt => DateTime.parse(j['said_at'] as String).toLocal();

  /// received, heard, recorded, held, ready_to_pay, answered, unsorted,
  /// waiting (a tap), nothing, undone, needs_photo (a rider's "delivered"
  /// waiting for the photo, V6); "on_phone" while not sent yet.
  String get state => j['state'] as String? ?? 'received';
  String get words => j['words'] as String? ?? '';

  /// What was read from the words (sales.sell, auto.run…); '' for none.
  String get action => j['action'] as String? ?? '';

  /// A held command's two buttons (VC5): a run of an automation waits for
  /// Run, a message for Send.
  (String, String) get heldWords => action == 'auto.run' ? ('Run', "Don't run") : ('Send', "Don't send");

  /// What became of it, in words ("Sale recorded: 2 × rice, ₦5,000").
  String get line => j['line'] as String? ?? '';
  /// Where what was said went on (Continue in chat, VC0): web (the Taskiem
  /// chat), whatsapp, telegram; '' when it did not.
  String get continued => j['continued'] as String? ?? '';

  /// Why it waits, when it does ("No amount heard").
  String get reason => j['reason'] as String? ?? '';
  String get byId => (j['by'] as Map?)?['id'] as String? ?? '';
  String get byName => (j['by'] as Map?)?['name'] as String? ?? '';
  int get seconds => (j['seconds'] as num?)?.toInt() ?? 0;
  bool get canUndo => j['can_undo'] == true;

  /// This person may answer, send, keep, change or undo it (D11): their
  /// own, or anyone's for who manages the business. Others see and play.
  bool get canSort => j['can_sort'] != false;
  bool get hasRecording => j['has_recording'] == true;

  /// Being read still: the line under the microphone counts these.
  bool get reading => state == 'received' || state == 'heard';
  bool get onPhone => state == 'on_phone';

  /// Waits for someone: the To sort tab.
  bool get toSort => const {'held', 'ready_to_pay', 'unsorted', 'waiting'}.contains(state) || j['twice'] == true && j['twice_seen'] != true;

  /// What Taskiem asks, when it waits for the person (§25.3): what the
  /// question wants (amount, customer, confirm, again, words), its
  /// sentence, and the likely answers as taps.
  String get ask => j['ask'] as String? ?? '';
  String get question => j['question'] as String? ?? '';
  List<({String label, String value})> get choices => [
    for (final c in (j['choices'] as List? ?? const []))
      if (c is Map) (label: c['label'] as String? ?? '', value: c['value'] as String? ?? ''),
  ];

  /// Answered by a tap, by voice or in words: unsorted or waiting.
  bool get answerable => state == 'unsorted' || state == 'waiting';

  /// The notes an answer came from ("what did Ada say about paying?").
  List<String> get fromNotes => [
    for (final x in (j['from_notes'] as List? ?? const []))
      if (x is String) x,
  ];

  /// The note this was made from (Make it into something).
  String? get fromNote => j['from_note'] as String?;

  /// What a note is about (a customer, a product, a supplier, staff).
  List<VoiceLink> get links => [
    for (final l in (j['links'] as List? ?? const []))
      if (l is Map) (kind: l['kind'] as String? ?? '', id: l['id'] as String? ?? '', name: l['name'] as String? ?? ''),
  ];

  /// The day a note is about ("on Friday"), when it says one.
  DateTime? get aboutOn => DateTime.tryParse(j['about_on'] as String? ?? '');

  /// Several things said in one recording (§27): this is [part] of
  /// [parts]; [partOf] the recording's own command when this is not it.
  int get part => (j['part'] as num?)?.toInt() ?? 1;
  int get parts => (j['parts'] as num?)?.toInt() ?? 1;
  String? get partOf => j['part_of'] as String?;

  /// The recording's own command: this one, or the one it is part of.
  String get recordingId => partOf ?? id;

  /// Several things said in one recording: everything it said, as heard
  /// (A5), shown under the recording on each of its parts.
  String get allWords => j['all_words'] as String? ?? '';

  /// A question's answer (§27): its figure, what is in it, its page.
  ({String figure, List<String> lines, String see, String seeQuery})? get answer {
    final a = j['answer'];
    if (a is! Map) return null;
    return (
      figure: a['figure'] as String? ?? '',
      lines: [
        for (final l in (a['lines'] as List? ?? const []))
          if (l is String) l,
      ],
      see: a['see'] as String? ?? '',
      // Which of the page's rows (V4: "class=<id>", "id=<student>",
      // "tab=to_check", "class=<id>&term=<id>").
      seeQuery: a['see_query'] as String? ?? '',
    );
  }

  /// The values read, as spans of [words]: drawn in the accent.
  List<({int start, int end})> get marks => [for (final m in (j['marks'] as List? ?? const [])) (start: ((m as Map)['start'] as num).toInt(), end: (m['end'] as num).toInt())];
}

/// What a note is about: its kind, id and name.
typedef VoiceLink = ({String kind, String id, String name});

/// A short line to show for a moment: what a command came to, and its one
/// action (Undo, Sort, See).
typedef VoiceNews = ({VoiceCommand command, String text, String action});

/// The most recordings that wait on a phone (about an hour's speech,
/// docs/spec/voice.md §13): past it the microphone asks to connect first.
const voiceMaxWaiting = 200;

/// What the microphone says when [voiceMaxWaiting] wait.
const voiceFullWords = 'Connect first: $voiceMaxWaiting recordings are waiting';

/// How long to wait before trying again after a send that failed: 2, 5, 15
/// and 30 seconds, then every minute while the app is open.
const voiceRetries = [Duration(seconds: 2), Duration(seconds: 5), Duration(seconds: 15), Duration(seconds: 30)];
const voiceRetryEvery = Duration(minutes: 1);

/// How long one sent is counted as being read: the server gives up on a
/// reading after 3 minutes and keeps it to sort.
const voiceReadingGiveUp = Duration(minutes: 10);

/// A recording the server refused for good (too long, not sound, too big,
/// A2): it can never go as it is, and is let go. Every other answer keeps
/// it to send again.
bool voiceRefusedForGood(int status) => status == 400 || status == 413 || status == 415;

/// The microphone's settings as last read or saved (Settings › Voice):
/// the queue shows the microphone from them at once (A4).
final voiceSettingsSaved = StreamController<Map<String, dynamic>>.broadcast();

/// Whether the microphone is shown for these settings: voice on, and a
/// speech service set up (A4).
bool voiceMicFor(Map<String, dynamic> s) => s['on'] == true && s['available'] == true;

/// Sends one waiting recording: its own id, when it was said, where, how
/// long, and the business it was made in (A1).
Future<Object?> voiceUpload(Transport t, VoiceWaiting v, Uint8List file) => t.upload(
  voiceApi,
  bytes: file,
  filename: 'voice.m4a',
  type: v.json['type'] as String? ?? 'audio/mp4',
  fields: {
    'id': v.id,
    'said_at': v.at.toUtc().toIso8601String(),
    'where': '${v.json['where'] ?? ''}',
    'seconds': '${v.json['seconds'] ?? 0}',
    if (v.json['tenant'] != null) 'tenant_id': '${v.json['tenant']}',
  },
  // A 401 keeps it to send again; it never signs out and wipes it (A2).
  endsSession: false,
);

/// Whether a kept recording is this business's to send: made for it (or
/// before businesses were kept with recordings), and a voice command, not
/// a part of a score reading (sent by its own outbox,
/// school/score_reading.dart). The queue and the background sender read
/// the same (VF3 vf-phone-bg-reading).
bool voiceOurs(Map<String, dynamic> json, String? tenant) => (json['tenant'] == null || json['tenant'] == tenant) && json['reading'] == null;

/// The phone's voice commands: kept, sent, and followed until read.
///
/// Sending (§13, A1, A2): on [start], when the app comes back, when the
/// network is back and after each recording, oldest first, each with its
/// business; only this business's are sent. A recording refused for good
/// (400, 413, 415) is let go; anything else (401, 403, 404, 409, 429, a
/// server's fault, no network) keeps it, and it is tried again after 2,
/// 5, 15 and 30 seconds, then every minute while the app is open.
class VoiceQueue extends ChangeNotifier {
  VoiceQueue(this.auth, {DateTime Function()? now, Random? random, this.retries = voiceRetries, this.retryEvery = voiceRetryEvery})
    : _now = now ?? DateTime.now,
      _random = random ?? Random.secure() {
    auth.transport.offline.addListener(_networkChanged);
    auth.onLeaving(stop);
  }

  final Auth auth;
  final DateTime Function() _now;
  final Random _random;
  final List<Duration> retries;
  final Duration retryEvery;

  /// The business this queue sends for: recordings made in another wait
  /// for it (A1). Read as it is now, not as it was when the queue was made:
  /// one opened before the business was known (offline, or the server
  /// slow) takes it once it is (review of VF3).
  String? get tenant => auth.me?.tenantId?.toString();

  /// Told when a recording is kept, to send it with the app closed (the
  /// phone's background work, voice_background.dart); none in tests.
  static void Function()? sendLater;

  /// Sent, and still being read by the server.
  final _reading = <String, VoiceCommand>{};

  /// How many times each one being read was missing from the answer.
  final _missing = <String, int>{};

  /// When each one being read was sent: past [voiceReadingGiveUp] it is
  /// no longer counted (the server sorts one it could not finish, and the
  /// Voice list shows it), so a count never sits there for good.
  final _readingSince = <String, DateTime>{};

  /// Why the server did not take a recording still on the phone, in its
  /// own words ("voice commands are off for this business"), by id: shown
  /// in the Voice list, so "Waiting to send" is never a mystery.
  final _whyNot = <String, String>{};

  /// Why the server did not take this recording, or null: its words for
  /// now, or kept with it when it was refused for good.
  String? whyNotSent(String id) => _whyNot[id] ?? waiting.where((v) => v.id == id).firstOrNull?.json['refused'] as String?;

  /// Whether the server refused this one for good (too long, its length
  /// not readable, not sound): kept to be seen, never sent again (VF3).
  bool refusedForGood(String id) => waiting.where((v) => v.id == id).firstOrNull?.json['refused'] != null;

  /// Lets go one the server refused for good, as the person says.
  void letGo(String id) {
    if (!refusedForGood(id)) return;
    _drop(id);
    _changed();
  }

  /// The ones still to send: not refused for good.
  List<VoiceWaiting> get _toSend => [
    for (final v in waiting)
      if (v.json['refused'] == null) v,
  ];

  /// Lines to show, newest last; the page takes them as they come.
  final news = StreamController<VoiceNews>.broadcast();

  /// How many wait to be sorted (Today's row and the list's tab).
  int toSort = 0;

  /// The microphone is shown: voice on and a speech service set up (A4).
  final mic = ValueNotifier<bool>(false);

  /// The microphone in use: recording, or its menu open. Nothing opens over
  /// it by itself.
  int micInUse = 0;

  /// The last thing said on this phone since the app came to the front:
  /// its id, when, and the tab it was said on.
  ({String id, DateTime at, String where})? _lastSaid;

  /// The tab [id] was said on, when it is the last thing said and was said
  /// within [voiceJustSaid]: what it came to may open by itself there
  /// (§38). Null otherwise.
  String? justSaidOn(String id) {
    final l = _lastSaid;
    return l != null && l.id == id && !_now().isAfter(l.at.add(voiceJustSaid)) ? l.where : null;
  }

  /// When each one still timed ended, and when Taskiem had it (VT11): how
  /// long it took is told to Taskiem once its line shows, in numbers only.
  /// Only one sent at the first try, the person still there: anything else
  /// is not how long Taskiem takes.
  final _timed = <String, ({DateTime ended, DateTime? sent})>{};

  /// This one did not go: nor, unless it is refused for good, do those
  /// behind it, which wait with it.
  void _notNow(String id, bool refused) => _timed.removeWhere((k, t) => k == id || !refused && t.sent == null);

  /// Something said shows its line. Of a recording with several things in
  /// it, the time is taken once the last of them does, as the web app
  /// takes it.
  void _told(VoiceCommand c) {
    final first = c.recordingId;
    if (_reading.values.any((v) => v.id == first || v.partOf == first)) return;
    _shown(first);
  }

  /// One never read, or gone: its recording is no longer timed.
  void _untime(VoiceCommand? c, String id) => _timed.remove(c?.recordingId ?? id);

  void _shown(String id) {
    final t = _timed.remove(id);
    final sent = t?.sent;
    if (t == null || sent == null || _stopped) return;
    final sentMs = sent.difference(t.ended).inMilliseconds, shownMs = _now().difference(t.ended).inMilliseconds;
    if (sentMs < 0 || shownMs < sentMs) return; // the phone's clock was changed
    unawaited(() async {
      try {
        await auth.transport.send('POST', '$voiceApi/$id/shown', body: {'sent_ms': sentMs, 'shown_ms': shownMs});
      } on Object {
        // Lost: nothing waits for it.
      }
    }());
  }

  bool _sending = false;
  Timer? _follow;
  Timer? _retry;
  int _tries = 0;
  bool _disposed = false;
  bool _stopped = false;
  bool _away = false;
  StreamSubscription<Map<String, dynamic>>? _settings;

  /// The waiting list as last read (read again when it changes), so a
  /// count drawn many times a second never reads the store.
  List<VoiceWaiting>? _cache;
  Object? _cacheOf;

  /// Whether this one is this business's (or from before businesses were
  /// kept with recordings).
  /// A score reading's parts are kept with the recordings (the same
  /// keeping) but sent by their own outbox (school/score_reading.dart).
  bool _ours(Map<String, dynamic> json) => voiceOurs(json, tenant);

  /// This business's recordings on the phone, not sent yet, oldest first.
  List<VoiceWaiting> get waiting {
    final local = auth.local;
    final of = local ?? auth.voiceKept;
    var list = identical(_cacheOf, of) ? _cache : null;
    if (list == null) {
      final all = local?.voiceWaiting() ?? [for (final v in auth.voiceKept) (id: v.id, at: v.at, json: v.json)];
      list = List.unmodifiable([
        for (final v in all)
          if (_ours(v.json)) v,
      ]);
      _cache = list;
      _cacheOf = of;
    }
    return list;
  }

  /// How many are on the phone, not sent yet.
  int get waitingCount => waiting.length;

  /// Whether no more may be recorded until some are sent.
  bool get full => waitingCount >= voiceMaxWaiting;

  /// Whether the phone cannot keep a recording if the app closes: its
  /// store is not open, so what waits is in memory only, and each one
  /// recorded says so (VF3 vf-phone-nostore).
  bool get notKept => auth.local == null;

  /// Whether the business this is recorded for is not known while a
  /// business's store is open (signing in or switching, its details not
  /// read, the store still the one before): nothing is recorded then, so
  /// no recording is kept in one business's store for no business and
  /// sent for that one later (VF3 vf-phone-tenant).
  /// Where the app keeps stores, none is open until the business is known:
  /// the same.
  bool get noBusiness => tenant == null && (auth.local != null || LocalStore.enabled);

  /// How many the server is still reading.
  int get readingCount => _reading.length;

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  String _newId() {
    final b = List<int>.generate(16, (_) => _random.nextInt(256));
    b[6] = (b[6] & 0x0f) | 0x40;
    b[8] = (b[8] & 0x3f) | 0x80;
    final h = b.map((x) => x.toRadixString(16).padLeft(2, '0')).join();
    return '${h.substring(0, 8)}-${h.substring(8, 12)}-${h.substring(12, 16)}-${h.substring(16, 20)}-${h.substring(20)}';
  }

  /// The app is open on this session: the microphone's settings read, and
  /// what waits sent.
  void start() {
    if (_stopped) return;
    final kept = auth.local?.read('voice_mic');
    if (kept is bool) mic.value = kept;
    _settings ??= voiceSettingsSaved.stream.listen(_settingsRead);
    unawaited(loadSettings());
    unawaited(send());
  }

  void _settingsRead(Map<String, dynamic> s) {
    if (_stopped) return;
    final on = voiceMicFor(s);
    mic.value = on;
    try {
      auth.local?.write('voice_mic', on);
    } on Object {
      // Read again next time.
    }
  }

  /// Reads whether the microphone is shown (GET /v1/voice/settings).
  Future<void> loadSettings() async {
    try {
      final res = await auth.transport.send('GET', '/v1/voice/settings');
      if (res is Map) _settingsRead(res.cast<String, dynamic>());
    } on ApiError catch (e) {
      // Not for this person (a personal session, no voice here).
      if (e.status == 403 || e.status == 404) _settingsRead(const {});
    } on Object {
      // Offline: as last known.
    }
  }

  /// The app went to the background ([away]) or came back: sending and
  /// following pause while away, and start again on coming back.
  void foreground(bool front) {
    if (_stopped) return;
    _away = !front;
    if (_away) {
      _lastSaid = null;
      _timed.clear();
      _retry?.cancel();
      _follow?.cancel();
      if (waitingCount > 0) sendLater?.call();
    } else {
      unawaited(send());
      _followUp();
    }
  }

  /// A recording just ended: kept first, then sent. [where] is the tab it
  /// was said on (today, wallet, orders, school, chats). False when the
  /// phone already holds [voiceMaxWaiting]. [since] is how long ago the
  /// person stopped speaking.
  Future<bool> add(Uint8List bytes, {required String where, required int seconds, String type = 'audio/mp4', Duration since = Duration.zero}) async {
    if (full || _stopped || noBusiness) return false;
    final v = (id: _newId(), at: _now(), json: <String, dynamic>{'where': where, 'seconds': seconds, 'type': type, 'tenant': ?tenant}, file: bytes);
    _lastSaid = (id: v.id, at: v.at, where: where);
    _timed[v.id] = (ended: v.at.subtract(since), sent: null);
    final local = auth.local;
    if (local != null) {
      local.keepVoice(v);
    } else {
      auth.voiceKept.add(v);
      if (!_disposed) {
        news.add((command: VoiceCommand({'id': v.id, 'state': 'on_phone'}), text: 'Not saved on this phone: keep Taskiem open until it is sent', action: ''));
      }
    }
    _cache = null;
    _changed();
    sendLater?.call();
    await send();
    return true;
  }

  Uint8List? _file(String id) => auth.local?.voiceFile(id) ?? auth.voiceKept.where((m) => m.id == id).firstOrNull?.file;

  /// Sends what waits, oldest first, reading the list again after each so
  /// one added meanwhile goes too. Stops at no network, a 401 or a 429;
  /// one refused for another reason is skipped and the rest go on. What
  /// is kept is tried again later.
  Future<void> send() async {
    if (_sending || _disposed || _stopped) return;
    _sending = true;
    _retry?.cancel();
    var failed = false;
    final tried = <String>{};
    try {
      while (!_stopped) {
        final v = _toSend.where((v) => !tried.contains(v.id)).firstOrNull;
        if (v == null) break;
        tried.add(v.id);
        final file = _file(v.id);
        if (file == null) {
          _drop(v.id);
          continue;
        }
        Object? res;
        try {
          res = await voiceUpload(auth.transport, v, file);
          if (_timed[v.id] case final t?) _timed[v.id] = (ended: t.ended, sent: _now());
        } on ApiError catch (e) {
          _notNow(v.id, voiceRefusedForGood(e.status));
          _whyNot[v.id] = e.message;
          if (voiceRefusedForGood(e.status)) {
            // Refused for good (too long, not sound, too big): it cannot
            // go as it is, and the ones after it go on. The server keeps
            // nothing it refuses, so the phone does (VF3): marked with the
            // server's words in Waiting to send, never sent again, until
            // the person lets it go; and said at once.
            _refuse(v.id, e.message);
            _changed();
            continue;
          }
          failed = true;
          _changed();
          // Another business's (A1), or its id another's: about this one
          // only, kept for later, and the rest go on.
          final code = e.body['code'];
          if (e.status == 409 && (code == 'other_business' || code == 'id_taken')) continue;
          // Anything else (the session, too many at once, a fault on the
          // server): the rest wait behind it, so they are read in the
          // order said (VF3 vf-phone-order); tried again later.
          break;
        } on Offline {
          _notNow(v.id, false);
          _whyNot.remove(v.id);
          failed = true;
          break; // No network: kept, tried again when it is back.
        } on Object catch (e) {
          _notNow(v.id, false);
          _whyNot[v.id] = 'The server could not be reached ($e)';
          failed = true;
          _changed();
          break;
        }
        _drop(v.id);
        _tries = 0;
        if (res is Map) {
          final c = VoiceCommand(res.cast<String, dynamic>());
          if (c.reading) {
            _reading[c.id] = c;
            _readingSince[c.id] = _now();
          } else {
            _tell(c);
            if (c.parts > 1 && c.partOf == null) await _parts(c);
            _told(c);
          }
        }
        _changed();
      }
    } finally {
      _sending = false;
    }
    if (failed && _toSend.isNotEmpty) {
      _again();
    } else if (!failed) {
      _tries = 0;
    }
    _followUp();
  }

  /// Tries again after a while: 2, 5, 15, 30 seconds, then every minute,
  /// while the app is open.
  void _again() {
    _retry?.cancel();
    if (_stopped || _away) return;
    final wait = _tries < retries.length ? retries[_tries] : retryEvery;
    _tries++;
    _retry = Timer(wait, () => unawaited(send()));
  }

  void _refuse(String id, String why) {
    _whyNot.remove(id);
    final words = why.trim().isEmpty ? 'Taskiem could not take it' : why.trim();
    final local = auth.local;
    if (local != null) {
      local.refuseVoice(id, words);
    } else {
      final i = auth.voiceKept.indexWhere((m) => m.id == id);
      if (i >= 0) {
        final m = auth.voiceKept[i];
        auth.voiceKept[i] = (id: m.id, at: m.at, json: {...m.json, 'refused': words}, file: m.file);
      }
    }
    _cache = null;
    if (!_disposed && !_stopped) {
      news.add((command: VoiceCommand({'id': id, 'state': 'on_phone', 'reason': words}), text: 'Not taken: $words', action: ''));
    }
  }

  void _drop(String id) {
    _whyNot.remove(id);
    auth.local?.dropVoice(id);
    auth.voiceKept.removeWhere((m) => m.id == id);
    _cache = null;
  }

  void _networkChanged() {
    if (!auth.transport.offline.value) unawaited(send());
  }

  /// Asks after the ones being read until none is: one missing from the
  /// answer three times is let go; nothing is asked while the app is away.
  void _followUp() {
    _follow?.cancel();
    if (_reading.isEmpty || _disposed || _stopped || _away) return;
    _follow = Timer(const Duration(milliseconds: 1500), () async {
      try {
        final now = _now();
        for (final id in [..._reading.keys]) {
          final since = _readingSince[id];
          if (since != null && now.difference(since) >= voiceReadingGiveUp) {
            _untime(_reading.remove(id), id);
            _readingSince.remove(id);
            _missing.remove(id);
          }
        }
        if (_reading.isEmpty) {
          _changed();
          return;
        }
        final asked = [..._reading.keys];
        final res = await auth.transport.send('GET', '$voiceApi?ids=${asked.join(',')}');
        if (_stopped) return;
        if (res is Map) {
          toSort = (res['to_sort'] as num?)?.toInt() ?? toSort;
          final seen = <String>{};
          for (final c in (res['commands'] as List? ?? const [])) {
            final v = VoiceCommand((c as Map).cast<String, dynamic>());
            seen.add(v.id);
            _missing.remove(v.id);
            if (v.reading) continue;
            _reading.remove(v.id);
            _readingSince.remove(v.id);
            _tell(v, counted: true);
            if (v.parts > 1 && v.partOf == null) await _parts(v);
            _told(v);
          }
          for (final id in asked) {
            if (seen.contains(id)) continue;
            final n = (_missing[id] ?? 0) + 1;
            if (n >= 3) {
              _untime(_reading.remove(id), id);
              _readingSince.remove(id);
              _missing.remove(id);
            } else {
              _missing[id] = n;
            }
          }
          _changed();
        }
      } on Object {
        // Asked again next time.
      }
      _followUp();
    });
  }

  /// The other things said in one recording (§27): each told as it is
  /// read, after the first.
  Future<void> _parts(VoiceCommand first) async {
    try {
      final res = await auth.transport.send('GET', '$voiceApi?parts_of=${first.id}');
      if (_stopped) return;
      // The server's count holds the parts: they are told as counted.
      if (res is Map) toSort = (res['to_sort'] as num?)?.toInt() ?? toSort;
      final list = [
        for (final c in (res is Map ? res['commands'] as List? ?? const [] : const []))
          if (c is Map) VoiceCommand(c.cast<String, dynamic>()),
      ]..sort((a, b) => a.part.compareTo(b.part));
      for (final v in list) {
        if (v.partOf == null) continue;
        if (v.reading) {
          _reading[v.id] = v;
        } else {
          _tell(v, counted: true);
        }
      }
    } on Object {
      // The voice list has them all.
    }
  }

  /// [counted]: the server's count of those to sort already holds it.
  void _tell(VoiceCommand c, {bool counted = false}) {
    if (_disposed || _stopped) return;
    final action = switch (c.state) {
      // A rider's step (V6, §33): no Undo, the customer is told at once;
      // Wrong one? tells the business. "delivered" waits for its photo.
      'needs_photo' => 'Take the photo',
      'recorded' when c.j['wrong'] == true => 'Wrong one?',
      'recorded' when c.canUndo => 'Undo',
      'held' || 'waiting' => 'Check',
      'unsorted' => 'Answer',
      'ready_to_pay' => 'Pay',
      'answered' || 'note' => 'See',
      _ => '',
    };
    final text = switch (c.state) {
      'unsorted' => c.words.isNotEmpty ? 'A question about “${c.words}”' : 'I didn’t catch that one',
      'note' => c.words.isNotEmpty ? 'Kept as a note: ${c.words}' : c.line,
      'needs_photo' when c.line.isEmpty => 'Delivered needs a photo',
      _ => c.line.isNotEmpty ? c.line : (c.words.isNotEmpty ? '“${c.words}”' : 'Voice note'),
    };
    if (c.toSort && !counted) toSort++;
    news.add((command: c, text: text, action: action));
  }

  /// Reads how many wait to be sorted (Today asks as it opens).
  Future<void> refresh() async {
    try {
      final res = await auth.transport.send('GET', '$voiceApi?tab=to_sort&limit=1');
      if (res is Map && !_stopped) {
        toSort = (res['to_sort'] as num?)?.toInt() ?? toSort;
        _changed();
      }
    } on Object {
      // Offline: the last count stays.
    }
    unawaited(send());
  }

  /// Stops sending and following: the session is going (another business,
  /// signed out). What waits stays on the phone for its business.
  void stop() {
    _stopped = true;
    _retry?.cancel();
    _follow?.cancel();
    unawaited(_settings?.cancel());
    _settings = null;
  }

  @override
  void dispose() {
    stop();
    _disposed = true;
    auth.offLeaving(stop);
    auth.transport.offline.removeListener(_networkChanged);
    unawaited(news.close());
    mic.dispose();
    super.dispose();
  }
}

/// A recording's length as a clock: "0:07", "1:00" (never "0:60").
String voiceClock(int seconds) => '${seconds ~/ 60}:${(seconds % 60).toString().padLeft(2, '0')}';
