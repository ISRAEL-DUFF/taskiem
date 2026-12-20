// Reading the scores aloud (docs/spec/voice.md §29, drawings 5 to 8; V4 A):
// a teacher reads one assessment down the register, a name then a score.
// The phone records in PARTS of at most a minute, cut at a pause after 8
// seconds or at 55 seconds, recording on without a gap; each part is kept
// on the phone, sent in order (POST …/readings/{id}/parts with its seq) and
// tried again later when it fails, as voice commands are; the register
// fills from each part's answer. Done opens the check: what is in doubt
// (settled by a tap or typed), the register, Submit (waits until nothing
// is in doubt), Read on, Play it and Discard.

import 'dart:async';
import 'dart:io';
import 'dart:math';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:just_audio/just_audio.dart';
import 'package:path_provider/path_provider.dart';

import '../api/transport.dart' show ApiError, Offline;
import '../app/auth.dart';
import '../app/store.dart' show VoiceWaiting;
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkCallout, tkTabular;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import '../voice/voice_mic.dart' show PhoneRecorder, VoiceCounter, VoiceRecorder, VoiceWave;
import '../voice/voice_queue.dart' show voiceClock, voiceRefusedForGood, voiceRetries, voiceRetryEvery;
import 'results_words.dart';
import 'school_words.dart';

/// Where readings live on the server.
const readingsApi = '$resultsApi/readings';

/// Opens (or finds) this person's draft for a class's subject and assessment.
String readingsOpenPath(String term, String cls) => '${classPath(term, cls)}/readings';

/// A part is cut at a pause once it is this long…
const readingPartAfter = Duration(seconds: 8);

/// …or here, whatever is being said (the voice upload's cap is 60 s).
const readingPartMost = Duration(seconds: 55);

/// How long a quiet stretch is a pause between a name and the next.
const readingPause = Duration(milliseconds: 700);

/// How often the reading screen looks at the clock and the sound.
const readingTick = Duration(milliseconds: 250);

/// Whether the part recording now is cut: at 55 s, or at a pause once
/// something was said and it is at least 8 s long.
bool readingCutNow({required Duration part, required Duration quiet, required bool heard}) =>
    part >= readingPartMost || (heard && part >= readingPartAfter && quiet >= readingPause);

/// A reading as the server tells of it (`Reading`, V4 A).
class Reading {
  Reading(this.j);
  final Map<String, dynamic> j;

  String get id => str(j['id']);
  String get termId => str(j['term_id']);
  String get term => str(j['term']);
  String get classId => str(j['class_id']);
  String get className => str(j['class']);
  String get subjectId => str(j['subject_id']);
  String get subject => str(j['subject']);
  String get assessment => str(j['assessment']);
  num get max => (j['max'] as num?) ?? 100;
  String get state => j['state'] as String? ?? 'draft';
  bool get draft => state == 'draft';
  String get savedAt => str(j['saved_at']);
  String get submittedAt => str(j['submitted_at']);
  String get byName => str(mapOf(j['by'])?['name']);
  int get seconds => kobo(j['seconds']);
  List<Map<String, dynamic>> get parts => maps(j['parts']);
  List<Map<String, dynamic>> get rows => maps(j['rows']);
  List<Map<String, dynamic>> get doubts => maps(j['doubts']);
  String get nextStudentId => str(j['next_student_id']);
  bool get canSubmit => j['can_submit'] == true;
  int get scores => kobo(j['scores']);

  /// The last part the server has (0 for none).
  int get lastSeq => parts.fold(0, (n, p) => n > kobo(p['seq']) ? n : kobo(p['seq']));

  /// The student read last: the one with a score just before the next to
  /// say, else the last with a score.
  String get lastHeardId {
    final r = rows;
    final next = r.indexWhere((x) => str(x['student_id']) == nextStudentId);
    final upTo = next < 0 ? r.length : next;
    for (var i = upTo - 1; i >= 0; i--) {
      if (_hasScore(r[i])) return str(r[i]['student_id']);
    }
    return '';
  }
}

bool _hasScore(Map<String, dynamic> row) => row['value'] != null || row['absent'] == true;

/// A row's score in words: "8", "ABS", "12?" with a doubt, "–" for none.
String readingValue(Map<String, dynamic> row) {
  if (row['absent'] == true) return 'ABS';
  if (row['value'] == null) return '–';
  return '${num2(row['value'])}${row['doubt'] == true ? '?' : ''}';
}

/// "today 10:44" when [iso] is today in Lagos, else "1 Dec".
String readingWhen(String iso, DateTime now) {
  final d = DateTime.tryParse(iso);
  if (d == null) return '';
  final l = d.toUtc().add(const Duration(hours: 1));
  final n = now.toUtc().add(const Duration(hours: 1));
  if (l.year == n.year && l.month == n.month && l.day == n.day) return 'today ${lagosClock(iso)}';
  return dayShort(iso);
}

/// "Submit waits until both are settled…": what holds Submit back.
String readingWaitsWords(int doubts) {
  final which = switch (doubts) {
    1 => 'it is settled',
    2 => 'both are settled',
    _ => 'all $doubts are settled',
  };
  return 'Submit waits until $which. Only Submit puts them in, as an uploaded sheet; until then it is your draft.';
}

// --- The parts, kept on the phone until sent ---

/// What became of a part refused for good, or of parts the reading no
/// longer takes.
typedef ReadingDropped = ({String reading, int seq, String why});

/// The parts of score readings waiting to be sent: kept with the voice
/// recordings on the phone (the same keeping; the voice queue leaves them
/// alone), sent in the order read, each reading's parts by their seq.
///
/// A part refused for good (400, 413, 415) is let go and said; a reading
/// no longer a draft (409, but voice_off) or gone (404) lets its parts go; anything else (no network,
/// 401, 429, a server's fault) keeps it, and the reading's later parts
/// wait behind it, tried again after 2, 5, 15 and 30 seconds, then every
/// minute while the app is open.
class ReadingOutbox extends ChangeNotifier {
  ReadingOutbox(this.auth, {this.retries = voiceRetries, this.retryEvery = voiceRetryEvery, Random? random})
    : _random = random ?? Random.secure(),
      tenant = auth.me?.tenantId?.toString() {
    auth.transport.offline.addListener(_networkChanged);
    auth.onLeaving(stop);
  }

  static final _all = Expando<ReadingOutbox>();

  /// The session's outbox: one for as long as the session lasts, so parts
  /// keep going when the screen that read them is closed.
  static ReadingOutbox of(Auth auth) => _all[auth] ??= ReadingOutbox(auth);

  final Auth auth;
  final List<Duration> retries;
  final Duration retryEvery;
  final Random _random;
  final String? tenant;

  /// Each part's answer, as it comes: the reading as it now is.
  final heard = StreamController<Reading>.broadcast();

  /// Parts let go, and why.
  final dropped = StreamController<ReadingDropped>.broadcast();

  bool _sending = false;
  bool _again = false;
  bool _stopped = false;
  Timer? _retry;
  int _tries = 0;

  /// The parts on the phone for this business, a reading's in seq order,
  /// the readings in the order their first part was kept.
  List<VoiceWaiting> get waiting {
    final local = auth.local;
    final all = local?.voiceWaiting() ?? [for (final v in auth.voiceKept) (id: v.id, at: v.at, json: v.json)];
    final mine = [
      for (final v in all)
        if (v.json['reading'] != null && (v.json['tenant'] == null || v.json['tenant'] == tenant)) v,
    ];
    final first = <String, int>{};
    for (final (i, v) in mine.indexed) {
      first.putIfAbsent('${v.json['reading']}', () => i);
    }
    mine.sort((a, b) {
      final ra = first['${a.json['reading']}']!, rb = first['${b.json['reading']}']!;
      if (ra != rb) return ra - rb;
      return kobo(a.json['seq']) - kobo(b.json['seq']);
    });
    return mine;
  }

  /// This reading's parts still on the phone.
  List<VoiceWaiting> waitingFor(String reading) => [
    for (final v in waiting)
      if (v.json['reading'] == reading) v,
  ];

  /// The highest seq kept on the phone for [reading] (0 for none).
  int lastKept(String reading) => waitingFor(reading).fold(0, (n, v) => max(n, kobo(v.json['seq'])));

  String _newId() {
    final b = List<int>.generate(16, (_) => _random.nextInt(256));
    b[6] = (b[6] & 0x0f) | 0x40;
    b[8] = (b[8] & 0x3f) | 0x80;
    final h = b.map((x) => x.toRadixString(16).padLeft(2, '0')).join();
    return '${h.substring(0, 8)}-${h.substring(8, 12)}-${h.substring(12, 16)}-${h.substring(16, 20)}-${h.substring(20)}';
  }

  /// A part just cut: kept first, then sent.
  Future<void> add(String reading, int seq, Uint8List bytes, {required int seconds, DateTime? at}) async {
    if (_stopped) return;
    final v = (
      id: _newId(),
      at: at ?? DateTime.now(),
      json: <String, dynamic>{'reading': reading, 'seq': seq, 'seconds': seconds, 'type': 'audio/mp4', 'where': 'school', 'tenant': ?tenant},
      file: bytes,
    );
    final local = auth.local;
    if (local != null) {
      local.keepVoice(v);
    } else {
      auth.voiceKept.add(v);
    }
    notifyListeners();
    await send();
  }

  Uint8List? _file(String id) => auth.local?.voiceFile(id) ?? auth.voiceKept.where((m) => m.id == id).firstOrNull?.file;

  void _drop(String id) {
    auth.local?.dropVoice(id);
    auth.voiceKept.removeWhere((m) => m.id == id);
  }

  /// Sends what waits, in order. One added while sending goes too.
  Future<void> send() async {
    if (_stopped) return;
    if (_sending) {
      _again = true;
      return;
    }
    _sending = true;
    _retry?.cancel();
    var failed = false;
    try {
      do {
        _again = false;
        final held = <String>{};
        var stopAll = false;
        for (final v in waiting) {
          if (_stopped || stopAll) break;
          final reading = '${v.json['reading']}';
          if (held.contains(reading)) continue;
          final seq = kobo(v.json['seq']);
          final file = _file(v.id);
          if (file == null) {
            _drop(v.id);
            continue;
          }
          try {
            final res = await auth.transport.upload(
              '$readingsApi/${Uri.encodeComponent(reading)}/parts',
              bytes: file,
              filename: 'part-$seq.m4a',
              type: v.json['type'] as String? ?? 'audio/mp4',
              fields: {'seq': '$seq', 'said_at': v.at.toUtc().toIso8601String()},
              endsSession: false,
            );
            _drop(v.id);
            _tries = 0;
            if (res is Map) heard.add(Reading(res.cast<String, dynamic>()));
          } on ApiError catch (e) {
            if (voiceRefusedForGood(e.status)) {
              _drop(v.id);
              dropped.add((reading: reading, seq: seq, why: e.message));
            } else if ((e.status == 409 && e.body['code'] != 'voice_off') || e.status == 404) {
              // Submitted, undone or discarded meanwhile: its parts go.
              for (final w in waitingFor(reading)) {
                _drop(w.id);
              }
              dropped.add((reading: reading, seq: seq, why: e.message));
              held.add(reading);
            } else {
              failed = true;
              // The session, or the allowance: the rest would fare the same.
              if (e.status == 401 || e.status == 429) stopAll = true;
              // The reading's later parts wait behind this one.
              held.add(reading);
            }
          } on Offline {
            failed = true;
            stopAll = true;
          } on Object {
            failed = true;
            held.add(reading);
          }
          notifyListeners();
        }
      } while (_again && !failed && !_stopped);
    } finally {
      _sending = false;
    }
    if (failed && waiting.isNotEmpty) {
      _later();
    } else if (!failed) {
      _tries = 0;
    }
  }

  void _later() {
    _retry?.cancel();
    if (_stopped) return;
    final wait = _tries < retries.length ? retries[_tries] : retryEvery;
    _tries++;
    _retry = Timer(wait, () => unawaited(send()));
  }

  void _networkChanged() {
    if (!auth.transport.offline.value) unawaited(send());
  }

  /// The session is going: nothing more is sent; what waits stays.
  void stop() {
    _stopped = true;
    _retry?.cancel();
    auth.transport.offline.removeListener(_networkChanged);
  }
}

// --- Playing it back ---

/// Plays a recording's sound to its end (just_audio on the phone; a test
/// stands in).
abstract class ReadingSound {
  /// Plays [bytes]; done when it ends or is stopped.
  Future<void> play(List<int> bytes);
  Future<void> stop();
}

class PhoneReadingSound implements ReadingSound {
  AudioPlayer? _p;

  @override
  Future<void> play(List<int> bytes) async {
    final dir = await getTemporaryDirectory();
    final f = File('${dir.path}/reading-${DateTime.now().microsecondsSinceEpoch}.m4a');
    await f.writeAsBytes(bytes, flush: true);
    final p = _p = AudioPlayer();
    try {
      await p.setFilePath(f.path);
      unawaited(p.play());
      await p.playerStateStream.firstWhere((s) => s.processingState == ProcessingState.completed || p != _p);
    } finally {
      await p.dispose();
      if (f.existsSync()) f.deleteSync();
    }
  }

  @override
  Future<void> stop() async {
    final p = _p;
    _p = null;
    await p?.stop();
  }
}

/// The sound a reading plays with (a test's stand-in).
ReadingSound Function() readingSound = PhoneReadingSound.new;

/// Plays a reading's parts one after the other (Play it; an upload's Play).
class ReadingPlayback extends ChangeNotifier {
  ReadingPlayback(this.auth);
  final Auth auth;
  ReadingSound? _sound;

  /// The reading playing now, or ''.
  String playing = '';

  Future<void> toggle(BuildContext context, String reading, List<int> seqs) async {
    if (playing.isNotEmpty) {
      final was = playing;
      await stop();
      if (was == reading) return;
    }
    final sound = _sound = readingSound();
    playing = reading;
    notifyListeners();
    try {
      for (final seq in seqs) {
        if (_sound != sound) break;
        final bytes = await auth.transport.bytes('$readingsApi/${Uri.encodeComponent(reading)}/parts/$seq/audio');
        if (_sound != sound) break;
        await sound.play(bytes);
      }
    } on Object catch (e) {
      if (context.mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (_sound == sound) {
        _sound = null;
        playing = '';
        notifyListeners();
      }
    }
  }

  Future<void> stop() async {
    final s = _sound;
    _sound = null;
    playing = '';
    notifyListeners();
    await s?.stop();
  }

  @override
  void dispose() {
    unawaited(_sound?.stop());
    _sound = null;
    super.dispose();
  }
}

/// Plays an upload's reading: its parts read first (they are the reading's).
Future<void> playReading(BuildContext context, ReadingPlayback p, String reading) async {
  if (p.playing == reading) return p.stop();
  try {
    final res = await p.auth.transport.send('GET', '$readingsApi/${Uri.encodeComponent(reading)}');
    if (res is! Map || !context.mounted) return;
    final r = Reading(res.cast<String, dynamic>());
    await p.toggle(context, reading, [for (final x in r.parts) kobo(x['seq'])]..sort());
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
  }
}

// --- Reading down the register (drawing 6) ---

class ReadingScreen extends StatefulWidget {
  const ReadingScreen({super.key, required this.auth, required this.reading, this.recorder});
  final Auth auth;
  final Reading reading;

  /// The microphone, one for each part (a stand-in in tests).
  final VoiceRecorder Function()? recorder;

  @override
  State<ReadingScreen> createState() => _ReadingScreenState();
}

class _ReadingScreenState extends State<ReadingScreen> with WidgetsBindingObserver {
  late Reading _r = widget.reading;
  late final ReadingOutbox _out = ReadingOutbox.of(widget.auth);
  late int _seq = max(_r.lastSeq, _out.lastKept(_r.id)) + 1;
  StreamSubscription<Reading>? _heardSub;
  StreamSubscription<ReadingDropped>? _droppedSub;

  VoiceRecorder? _rec;
  StreamSubscription<double>? _level;
  StreamSubscription<void>? _cutSub;
  Timer? _tick;
  final _levels = <double>[];
  int _partTicks = 0, _quietTicks = 0, _doneTicks = 0;
  bool _heard = false;
  bool _paused = false;
  bool _closing = false;
  String? _refused;

  /// Cuts run one at a time, in order.
  Future<void> _cutting = Future.value();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _heardSub = _out.heard.stream.where((r) => r.id == _r.id).listen((r) {
      if (mounted) setState(() => _r = r);
    });
    _droppedSub = _out.dropped.stream.where((d) => d.reading == _r.id).listen((d) {
      if (mounted) showTkToast(context, 'Part ${d.seq} wasn’t taken: ${d.why}', error: true);
    });
    _out.addListener(_changed);
    _tick = Timer.periodic(readingTick, (_) => _ticked());
    unawaited(_startPart());
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  Duration get _part => readingTick * _partTicks;

  void _ticked() {
    if (!mounted || _rec == null || _closing) return;
    _partTicks++;
    _quietTicks++;
    _doneTicks++;
    if (readingCutNow(part: _part, quiet: readingTick * _quietTicks, heard: _heard)) _cut(more: true);
    setState(() {});
  }

  void _heardLevel(double v) {
    if (!mounted) return;
    _levels.add(v);
    if (_levels.length > 64) _levels.removeAt(0);
    if (v > 0.35) {
      _heard = true;
      _quietTicks = 0;
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.paused || state == AppLifecycleState.hidden) _pause();
  }

  Future<void> _startPart() async {
    final rec = (widget.recorder ?? PhoneRecorder.new)();
    bool ok;
    var busy = false;
    try {
      ok = await rec.start();
    } on Object {
      ok = false;
      busy = true;
    }
    if (!mounted || _closing || _paused) {
      if (ok) await rec.stop(keep: false);
      rec.dispose();
      return;
    }
    if (!ok) {
      rec.dispose();
      setState(() {
        _paused = true;
        _refused = busy ? 'The microphone is busy: another app or a call has it.' : 'Taskiem may not use the microphone. Allow it in the phone’s settings.';
      });
      return;
    }
    setState(() {
      _rec = rec;
      _refused = null;
      _partTicks = 0;
      _quietTicks = 0;
      _heard = false;
    });
    _level = rec.level.listen(_heardLevel);
    _cutSub = rec.interrupted.listen((_) => _pause());
  }

  /// Ends the part recording now and sends it; [more]: the next one starts
  /// at once, so nothing said between is lost.
  Future<void> _cut({required bool more}) {
    final rec = _rec;
    if (rec == null) return _cutting;
    _rec = null;
    final secs = max(1, (_part.inMilliseconds / 1000).ceil());
    final heard = _heard;
    final seq = _seq++;
    final level = _level, cutSub = _cutSub;
    _level = null;
    _cutSub = null;
    final at = DateTime.now().subtract(_part);
    // The next part starts first: the teacher reads on without a gap.
    if (more) unawaited(_startPart());
    _cutting = _cutting.then((_) async {
      await level?.cancel();
      await cutSub?.cancel();
      Uint8List? bytes;
      try {
        bytes = await rec.stop(keep: true);
      } on Object {
        bytes = null;
      }
      rec.dispose();
      if (bytes != null && bytes.isNotEmpty && (heard || secs >= 2)) {
        await _out.add(_r.id, seq, bytes, seconds: secs, at: at);
      } else {
        // Nothing kept: its seq is given to the next.
        if (_seq == seq + 1) _seq = seq;
      }
    });
    return _cutting;
  }

  void _pause() {
    if (_paused || _rec == null) return;
    setState(() => _paused = true);
    unawaited(_cut(more: false));
  }

  void _goOn() {
    setState(() => (_paused = false, _refused = null));
    unawaited(_startPart());
  }

  /// Done: the last part sent, then the check.
  Future<void> _done() async {
    if (_closing) return;
    setState(() => _closing = true);
    await _cut(more: false);
    await _out.send();
    if (!mounted) return;
    var r = _r;
    try {
      final res = await widget.auth.transport.send('GET', '$readingsApi/${Uri.encodeComponent(r.id)}');
      if (res is Map) r = Reading(res.cast<String, dynamic>());
    } on Object {
      // As last heard: the check reads it again.
    }
    if (mounted) Navigator.of(context).pop(r);
  }

  /// Back: what was said is kept and sent; the draft stays.
  Future<void> _leave() async {
    if (_closing) return;
    _closing = true;
    await _cut(more: false);
    if (mounted) Navigator.of(context).pop();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _tick?.cancel();
    unawaited(_heardSub?.cancel());
    unawaited(_droppedSub?.cancel());
    _out.removeListener(_changed);
    if (_rec != null) unawaited(_cut(more: false));
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = _r;
    final rows = r.rows;
    final last = r.lastHeardId;
    final lastRow = rows.where((x) => str(x['student_id']) == last).firstOrNull;
    final waiting = _out.waitingFor(r.id).length;
    final status = _refused != null ? 'no microphone' : (_paused ? 'paused' : 'listening');
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) unawaited(_leave());
      },
      child: TkPageScreen(
        title: '${r.assessment} · ${r.subject}',
        backLabel: 'Back to the subject',
        onBack: () => unawaited(_leave()),
        description: 'Read down the register: a name, then a score, and “absent” for one who missed it. Each part is saved as a draft as you speak; nothing goes in until you Submit.',
        foot: _panel(t, look, lastRow),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 0),
            child: Semantics(
              liveRegion: true,
              child: Text('${r.className} · out of ${num2(r.max)} · $status', style: tkText(size: 14, color: t.muted)),
            ),
          ),
          if (_refused != null)
            TkCallout(leading: TkIcon('b-alert', size: 20, color: look.orangeInk), title: 'No microphone', sub: _refused!, subLines: 3, color: look.orange),
          TkSection(
            title: 'The register',
            trailing: Text('${r.scores} of ${rows.length}', style: tkText(size: 13.5, weight: 600, color: look.accent)),
            children: [
              for (final row in rows)
                _ReadingRow(
                  row: row,
                  last: str(row['student_id']) == last,
                  next: str(row['student_id']) == r.nextStudentId,
                ),
            ],
          ),
          Column(
            children: [
              Text('Saved as you speak: nothing is lost if you stop.', textAlign: TextAlign.center, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
              if (waiting > 0) ...[const SizedBox(height: 10), VoiceCounter(words: 'Waiting to send ($waiting)', icon: 'b-cloud-off')],
            ],
          ),
        ],
      ),
    );
  }

  /// The sheet at the foot: the sound, the time, the last words, Pause and Done.
  Widget _panel(TkTokens t, TkLook look, Map<String, dynamic>? last) {
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = dark ? (t.brandDark, t.brandDarkText) : (t.brand, look.ground);
    // What the draft had when this screen opened, and the time since.
    final secs = widget.reading.seconds + (readingTick * _doneTicks).inSeconds;
    final heard = str(last?['heard']);
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 14, 12, 8),
      decoration: BoxDecoration(
        color: look.card,
        borderRadius: BorderRadius.circular(22),
        boxShadow: [BoxShadow(color: t.text.withValues(alpha: 0.12), blurRadius: 16, offset: const Offset(0, -2))],
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: SizedBox(height: 30, child: CustomPaint(painter: VoiceWave(_paused ? const [] : _levels, look.accent))),
              ),
              const SizedBox(width: 14),
              Text(voiceClock(secs), style: tkText(size: 14, weight: 500, color: t.muted).copyWith(fontFeatures: tkTabular)),
            ],
          ),
          if (last != null) ...[
            const SizedBox(height: 8),
            Text.rich(
              TextSpan(
                children: [
                  TextSpan(text: '“…${str(last['name'])} '),
                  TextSpan(text: heard.isEmpty ? readingValue(last) : heard, style: tkText(size: 15, weight: 600, color: look.accent)),
                  const TextSpan(text: '…”'),
                ],
              ),
              maxLines: 2,
              overflow: TextOverflow.ellipsis,
              style: tkText(size: 15, lineHeight: 1.35, color: t.text),
            ),
          ],
          const SizedBox(height: 6),
          Row(
            children: [
              TkTextButton(
                label: _paused ? 'Go on' : 'Pause',
                semantics: _paused ? 'Go on reading' : 'Pause',
                onTap: _closing ? null : (_paused ? _goOn : _pause),
              ),
              const Spacer(),
              Semantics(
                button: true,
                label: 'Done',
                excludeSemantics: true,
                onTap: _closing ? null : () => unawaited(_done()),
                child: TkPress(
                  onTap: _closing ? null : () => unawaited(_done()),
                  child: Container(
                    height: 48,
                    padding: const EdgeInsets.symmetric(horizontal: 22),
                    decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(24)),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TkIcon('b-check', size: 18, stroke: 2.2, color: ink),
                        const SizedBox(width: 8),
                        Text('Done', style: tkText(size: 15.5, weight: 600, color: ink)),
                      ],
                    ),
                  ),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

/// One student on the register as it fills: the score and what was heard;
/// the one read last in the accent's soft green, the next one marked.
class _ReadingRow extends StatelessWidget {
  const _ReadingRow({required this.row, this.last = false, this.next = false});
  final Map<String, dynamic> row;
  final bool last;
  final bool next;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final heard = str(row['heard']);
    final scored = _hasScore(row);
    final r = TkListRow(
      title: str(row['name']),
      letters: str(row['name']),
      sub: heard.isNotEmpty ? 'heard “$heard”' : (next ? 'next' : ''),
      subColor: heard.isEmpty && next ? look.accent : null,
      amount: scored ? readingValue(row) : null,
      amountColor: row['doubt'] == true ? look.orangeInk : null,
      chevron: false,
    );
    return last ? ColoredBox(color: look.chipOn, child: r) : r;
  }
}

// --- Look at these, then Submit (drawing 7) ---

class ReadingCheckPage extends StatefulWidget {
  const ReadingCheckPage({super.key, required this.auth, required this.reading, this.recorder});
  final Auth auth;
  final Reading reading;
  final VoiceRecorder Function()? recorder;

  @override
  State<ReadingCheckPage> createState() => _ReadingCheckPageState();
}

class _ReadingCheckPageState extends State<ReadingCheckPage> {
  late Reading _r = widget.reading;
  late final ReadingOutbox _out = ReadingOutbox.of(widget.auth);
  late final ReadingPlayback _play = ReadingPlayback(widget.auth);
  StreamSubscription<Reading>? _heardSub;
  bool _busy = false;

  String get _path => '$readingsApi/${Uri.encodeComponent(_r.id)}';

  @override
  void initState() {
    super.initState();
    _heardSub = _out.heard.stream.where((r) => r.id == _r.id).listen((r) {
      if (mounted) setState(() => _r = r);
    });
    _out.addListener(_changed);
    _play.addListener(_changed);
    unawaited(_reload());
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    unawaited(_heardSub?.cancel());
    _out.removeListener(_changed);
    _play.removeListener(_changed);
    _play.dispose();
    super.dispose();
  }

  Future<void> _reload() async {
    try {
      final res = await widget.auth.transport.send('GET', _path);
      if (res is Map && mounted) setState(() => _r = Reading(res.cast<String, dynamic>()));
    } on Object {
      // As it was.
    }
  }

  /// One change to the draft; the reading as it now is comes back.
  Future<bool> _send(String method, String path, Map<String, dynamic> body) async {
    if (_busy) return false;
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send(method, path, body: body);
      if (res is Map && mounted) setState(() => _r = Reading(res.cast<String, dynamic>()));
      return true;
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      return false;
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _settle(Map<String, dynamic> d, String value) => _send('POST', '$_path/doubts/${Uri.encodeComponent(str(d['id']))}', {'value': value});

  Future<void> _typeDoubt(Map<String, dynamic> d) async {
    final row = _r.rows.where((x) => str(x['student_id']) == str(d['student_id'])).firstOrNull;
    final v = await showTkSheet<String>(context, (_) => TkAppLook(child: ReadingScoreSheet(name: str(row?['name']).isEmpty ? str(d['title']) : str(row!['name']), assessment: _r.assessment, max: _r.max, absent: false)));
    if (v == null || v == 'absent' || !mounted) return;
    await _settle(d, v);
  }

  Future<void> _row(Map<String, dynamic> row) async {
    final v = await showTkSheet<String>(
      context,
      (_) => TkAppLook(
        child: ReadingScoreSheet(name: str(row['name']), assessment: _r.assessment, max: _r.max, was: row['value'] == null ? '' : num2(row['value'])),
      ),
    );
    if (v == null || !mounted) return;
    await _send('PUT', '$_path/rows/${Uri.encodeComponent(str(row['student_id']))}', v == 'absent' ? {'absent': true} : (v.isEmpty ? {'clear': true} : {'value': num.parse(v)}));
  }

  Future<void> _submit() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send('POST', '$_path/submit', body: const {});
      if (!mounted) return;
      final r = res is Map ? Reading(res.cast<String, dynamic>()) : _r;
      Navigator.of(context).pop(r);
    } on Object catch (e) {
      if (mounted) {
        showTkToast(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
      await _reload();
    }
  }

  Future<void> _readOn() async {
    final r = await tkPush<Reading>(context, ReadingScreen(auth: widget.auth, reading: _r, recorder: widget.recorder));
    if (!mounted) return;
    if (r != null) setState(() => _r = r);
    await _reload();
  }

  Future<void> _discard() async {
    final yes = await askSure(context, title: 'Discard the draft?', body: 'What was read for ${_r.assessment} goes, with its recording. Nothing was put in.', ok: 'Discard', danger: true);
    if (!yes || !mounted) return;
    try {
      await widget.auth.transport.send('DELETE', _path);
      if (!mounted) return;
      showTkToast(context, 'Draft discarded');
      Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = _r;
    final doubts = r.doubts;
    // A name in doubt shows on the student it would go to, with a "?".
    final guess = <String, Map<String, dynamic>>{};
    // Only when one student is likely (a name fitting several asks which).
    for (final d in doubts) {
      final who = d['kind'] == 'name' ? [for (final c in maps(d['choices'])) if (str(c['value']) != 'none') str(c['value'])] : const <String>[];
      if (who.length == 1 && (d['value'] != null || d['absent'] == true)) guess[who.single] = d;
    }
    final waiting = _out.waitingFor(r.id).length;
    final seqs = [for (final p in r.parts) kobo(p['seq'])]..sort();
    final saved = lagosClock(r.savedAt);
    return TkPageScreen(
      title: '${r.assessment} · ${r.subject}',
      backLabel: 'Back to the subject',
      description: 'What was read, kept as your draft. Settle what is in doubt, change a score by tapping it, then Submit: only Submit puts the scores in, as an uploaded sheet does.',
      menu: [if (r.draft) ('Discard the draft', () => unawaited(_discard()))],
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Text(
            [r.className, 'out of ${num2(r.max)}', if (r.draft) saved.isEmpty ? 'draft' : 'draft, saved $saved' else r.state].join(' · '),
            style: tkText(size: 14, color: t.muted),
          ),
        ),
        if (doubts.isNotEmpty)
          TkSection(
            title: 'Look at these',
            inset: 56,
            trailing: Text('${doubts.length}', style: tkText(size: 13.5, weight: 600, color: look.accent)),
            children: [for (final d in doubts) _doubt(d)],
          ),
        TkSection(
          title: 'The register',
          trailing: Text('${r.scores}', style: tkText(size: 13.5, weight: 600, color: look.accent)),
          children: [
            for (final row in r.rows)
              () {
                final g = guess[str(row['student_id'])];
                final doubt = row['doubt'] == true || g != null;
                final heard = g != null ? _heardOf(g) : str(row['heard']);
                return TkListRow(
                  title: str(row['name']),
                  letters: str(row['name']),
                  sub: doubt && heard.isNotEmpty ? 'heard “$heard”' : '',
                  amount: g != null ? '${g['absent'] == true ? 'ABS' : num2(g['value'])}?' : readingValue(row),
                  amountColor: doubt ? look.orangeInk : null,
                  semanticsLabel: '${str(row['name'])}, ${g != null ? '${g['absent'] == true ? 'absent' : num2(g['value'])} in doubt' : readingValue(row)}. Change it',
                  chevron: false,
                  onTap: _busy || !r.draft ? null : () => unawaited(_row(row)),
                );
              }(),
          ],
        ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (waiting > 0) ...[Center(child: VoiceCounter(words: 'Waiting to send ($waiting)', icon: 'b-cloud-off')), const SizedBox(height: 12)],
            TkCta(label: _busy ? 'Submitting…' : 'Submit ${count(r.scores, 'score')}', onTap: r.canSubmit && doubts.isEmpty && !_busy && waiting == 0 ? () => unawaited(_submit()) : null),
            const SizedBox(height: 6),
            Wrap(
              alignment: WrapAlignment.start,
              spacing: 24,
              children: [
                if (r.draft) TkTextButton(label: 'Read on', semantics: 'Read on, into this draft', onTap: _busy ? null : () => unawaited(_readOn())),
                if (seqs.isNotEmpty)
                  TkTextButton(
                    label: _play.playing == r.id ? 'Stop' : 'Play it',
                    semantics: _play.playing == r.id ? 'Stop playing' : 'Play it, every part in order',
                    onTap: () => unawaited(_play.toggle(context, r.id, seqs)),
                  ),
              ],
            ),
            if (doubts.isNotEmpty)
              Padding(
                padding: const EdgeInsets.fromLTRB(12, 10, 12, 0),
                child: Text(readingWaitsWords(doubts.length), textAlign: TextAlign.center, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
              ),
          ],
        ),
      ],
    );
  }

  String _heardOf(Map<String, dynamic> d) {
    final m = RegExp('“([^”]*)”').firstMatch(str(d['title']));
    return m?.group(1) ?? '';
  }

  /// One thing in doubt: what it is, why, and its taps.
  Widget _doubt(Map<String, dynamic> d) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final over = d['kind'] == 'over_max';
    final choices = maps(d['choices']);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 12, 4, 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(width: 28, child: TkIcon(over ? 'b-warn' : 'b-query', size: 22, stroke: 1.8, color: look.icon)),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(str(d['title']), style: tkText(size: 16.5, lineHeight: 1.3, color: t.text)),
                Text.rich(
                  TextSpan(
                    children: [
                      TextSpan(text: '${str(d['sub'])} · '),
                      TextSpan(text: over ? 'Change it' : 'Who is it?', style: tkText(size: 14, weight: 600, color: look.orangeInk)),
                    ],
                  ),
                  style: tkText(size: 14, lineHeight: 1.35, color: t.muted),
                ),
                const SizedBox(height: 10),
                TkAnswers(
                  label: over ? 'The score' : 'Who it is',
                  enabled: !_busy,
                  answers: [
                    for (final c in choices) (str(c['label']), () => unawaited(_settle(d, str(c['value'])))),
                    if (over) ('Type it', () => unawaited(_typeDoubt(d))),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// A score typed for one student (a row tapped, or Type it): the number,
/// or "absent"; '' clears it. Popped with what was chosen.
class ReadingScoreSheet extends StatefulWidget {
  const ReadingScoreSheet({super.key, required this.name, required this.assessment, required this.max, this.was = '', this.absent = true});
  final String name;
  final String assessment;
  final num max;
  final String was;

  /// Mark absent is offered.
  final bool absent;

  @override
  State<ReadingScoreSheet> createState() => _ReadingScoreSheetState();
}

class _ReadingScoreSheetState extends State<ReadingScoreSheet> {
  late final _c = TextEditingController(text: widget.was)..addListener(() => setState(() {}));

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final typed = scoreOf(_c.text, widget.max);
    final ok = typed.ok && (typed.v != null || (widget.absent && widget.was.isNotEmpty));
    return TkFormSheet(
      title: widget.name,
      crumb: '${widget.assessment} · out of ${num2(widget.max)}',
      action: 'Save',
      onAction: ok ? () => Navigator.of(context).pop(typed.v == null ? '' : num2(typed.v)) : null,
      second: widget.absent ? 'Mark absent' : 'Cancel',
      onSecond: () => Navigator.of(context).pop(widget.absent ? 'absent' : null),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Score (out of ${num2(widget.max)})',
              error: typed.ok ? null : 'A number from 0 to ${num2(widget.max)}',
              child: TkTextBox(controller: _c, size: 15, height: 46, hint: 'Out of ${num2(widget.max)}'),
            ),
          ],
        ),
      ],
    );
  }
}
