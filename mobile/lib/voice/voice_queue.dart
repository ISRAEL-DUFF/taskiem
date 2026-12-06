// Voice commands on the phone (docs/spec/voice.md §5, §13): each recording
// is kept on the phone the moment it ends, then sent, oldest first, so a
// trader can say one sale after another and lose none, with or without a
// network. The server keeps it and reads it in the background; what became
// of it comes back as a quiet line (§5 step 4) and in the voice list.

import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/store.dart' show KeptVoice;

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
  /// waiting (a tap), nothing, undone; "on_phone" while not sent yet.
  String get state => j['state'] as String? ?? 'received';
  String get words => j['words'] as String? ?? '';

  /// What became of it, in words ("Sale recorded: 2 × rice, ₦5,000").
  String get line => j['line'] as String? ?? '';

  /// Why it waits, when it does ("No amount heard").
  String get reason => j['reason'] as String? ?? '';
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

  /// A question's answer (§27): its figure, what is in it, its page.
  ({String figure, List<String> lines, String see})? get answer {
    final a = j['answer'];
    if (a is! Map) return null;
    return (
      figure: a['figure'] as String? ?? '',
      lines: [
        for (final l in (a['lines'] as List? ?? const []))
          if (l is String) l,
      ],
      see: a['see'] as String? ?? '',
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

/// The phone's voice commands: kept, sent, and followed until read.
class VoiceQueue extends ChangeNotifier {
  VoiceQueue(this.auth, {DateTime Function()? now, Random? random}) : _now = now ?? DateTime.now, _random = random ?? Random.secure() {
    auth.transport.offline.addListener(_networkChanged);
  }

  final Auth auth;
  final DateTime Function() _now;
  final Random _random;

  /// Kept here when the phone has no store (a test, or the store closed):
  /// the same order and the same sending.
  final _memory = <KeptVoice>[];

  /// Sent, and still being read by the server.
  final _reading = <String, VoiceCommand>{};

  /// Lines to show, newest last; the page takes them as they come.
  final news = StreamController<VoiceNews>.broadcast();

  /// How many wait to be sorted (Today's row and the list's tab).
  int toSort = 0;

  bool _sending = false;
  Timer? _follow;
  bool _disposed = false;

  List<KeptVoice> get waiting => auth.local?.voiceOut() ?? List.unmodifiable(_memory);

  /// How many are on the phone, not sent yet.
  int get waitingCount => waiting.length;

  /// How many the server is still reading.
  int get readingCount => _reading.length;

  String _newId() {
    final b = List<int>.generate(16, (_) => _random.nextInt(256));
    b[6] = (b[6] & 0x0f) | 0x40;
    b[8] = (b[8] & 0x3f) | 0x80;
    final h = b.map((x) => x.toRadixString(16).padLeft(2, '0')).join();
    return '${h.substring(0, 8)}-${h.substring(8, 12)}-${h.substring(12, 16)}-${h.substring(16, 20)}-${h.substring(20)}';
  }

  /// A recording just ended: kept first, then sent. [where] is the tab it
  /// was said on (today, wallet, orders, school, chats).
  Future<void> add(Uint8List bytes, {required String where, required int seconds, String type = 'audio/mp4'}) async {
    final v = (id: _newId(), at: _now(), json: <String, dynamic>{'where': where, 'seconds': seconds, 'type': type}, file: bytes);
    final local = auth.local;
    if (local != null) {
      local.keepVoice(v);
    } else {
      _memory.add(v);
    }
    notifyListeners();
    await send();
  }

  /// Sends what waits, oldest first; stops at the first that cannot go
  /// (no network), to try again when the network is back.
  Future<void> send() async {
    if (_sending || _disposed) return;
    _sending = true;
    try {
      for (final v in waiting) {
        Object? res;
        try {
          res = await auth.transport.upload(
            voiceApi,
            bytes: v.file,
            filename: 'voice.m4a',
            type: v.json['type'] as String? ?? 'audio/mp4',
            fields: {'id': v.id, 'said_at': v.at.toUtc().toIso8601String(), 'where': '${v.json['where'] ?? ''}', 'seconds': '${v.json['seconds'] ?? 0}'},
          );
        } on ApiError catch (e) {
          // Refused for good (too long, not audio): it cannot go as it is,
          // and is dropped so the ones after it are not held back. The
          // server keeps a refused one in its list with why.
          if (e.status >= 400 && e.status < 500 && e.status != 408 && e.status != 429) {
            _drop(v.id);
            continue;
          }
          break;
        } on Object {
          break; // No network: kept, tried again when it is back.
        }
        _drop(v.id);
        if (res is Map) {
          final c = VoiceCommand(res.cast<String, dynamic>());
          if (c.reading) {
            _reading[c.id] = c;
          } else {
            _tell(c);
            if (c.parts > 1 && c.partOf == null) await _parts(c);
          }
        }
        notifyListeners();
      }
    } finally {
      _sending = false;
    }
    _followUp();
  }

  void _drop(String id) {
    auth.local?.dropVoice(id);
    _memory.removeWhere((m) => m.id == id);
  }

  void _networkChanged() {
    if (!auth.transport.offline.value) unawaited(send());
  }

  /// Asks after the ones being read until none is.
  void _followUp() {
    _follow?.cancel();
    if (_reading.isEmpty || _disposed) return;
    _follow = Timer(const Duration(milliseconds: 1500), () async {
      try {
        final res = await auth.transport.send('GET', '$voiceApi?ids=${_reading.keys.join(',')}');
        if (res is Map) {
          toSort = (res['to_sort'] as num?)?.toInt() ?? toSort;
          for (final c in (res['commands'] as List? ?? const [])) {
            final v = VoiceCommand((c as Map).cast<String, dynamic>());
            if (v.reading) continue;
            _reading.remove(v.id);
            _tell(v, counted: true);
            if (v.parts > 1 && v.partOf == null) await _parts(v);
          }
          notifyListeners();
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
    if (_disposed) return;
    final action = switch (c.state) {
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
      _ => c.line.isNotEmpty ? c.line : (c.words.isNotEmpty ? '“${c.words}”' : 'Voice note'),
    };
    if (c.toSort && !counted) toSort++;
    news.add((command: c, text: text, action: action));
  }

  /// Reads how many wait to be sorted (Today asks as it opens).
  Future<void> refresh() async {
    try {
      final res = await auth.transport.send('GET', '$voiceApi?tab=to_sort&limit=1');
      if (res is Map) {
        toSort = (res['to_sort'] as num?)?.toInt() ?? toSort;
        notifyListeners();
      }
    } on Object {
      // Offline: the last count stays.
    }
    unawaited(send());
  }

  @override
  void dispose() {
    _disposed = true;
    _follow?.cancel();
    auth.transport.offline.removeListener(_networkChanged);
    unawaited(news.close());
    super.dispose();
  }
}
