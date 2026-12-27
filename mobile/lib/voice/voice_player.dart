// A voice command's recording, played back where it is shown (docs/spec/
// voice.md §14; drawings 8 to 10): a soft pill with the play button, the
// recording's bars filling as it plays, and its time. Fetched as the page
// opens, from the business's own storage, for whoever may hear it, so a
// tap most often plays at once (9 December 2026: the founder saw people
// tap again and again while it loaded, with nothing on the screen saying
// so). Tapped before it is here, the button turns to a turning ring and
// the bars breathe at once, and it plays by itself when ready; a tap
// while it loads stops that. One that could not be fetched says so where
// the bars were (Try again). The copy on the phone goes when the page
// closes (and so when the recording is deleted), and a player that could
// not open it starts afresh.

import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:just_audio/just_audio.dart';
import 'package:path_provider/path_provider.dart';

import '../app/auth.dart';
import '../app/now_playing.dart';
import '../chat/attachments.dart' show VoiceBars;
import '../kit/icon.dart';
import '../kit/open.dart' show TkOpen, TkPine;
import '../kit/open_voice.dart' show TkVoiceWave;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_queue.dart';

class VoiceRecording extends StatefulWidget {
  const VoiceRecording({
    super.key,
    required this.auth,
    required this.id,
    required this.seconds,
    this.folder,
    this.player,
    this.path,
    this.label = 'What was said',
    this.bubble = false,
  });
  final Auth auth;

  /// Where the recording is fetched from (a voice command's, unless given:
  /// the Taskiem chat's voice note, chat/voice_note_card.dart).
  final String? path;

  /// What a screen reader hears before its length.
  final String label;

  /// Drawn in a chat bubble, as a people chat's voice note
  /// (chat/attachments.dart): no pill of its own, the bars in the words'
  /// colour.
  final bool bubble;

  /// Where the copy is kept while it plays (the phone's temporary folder;
  /// a test's own).
  final Future<Directory> Function()? folder;

  /// The player (a test's stand-in).
  final AudioPlayer Function()? player;

  /// The voice command's id.
  final String id;

  /// How long it is, as the phone said when it was sent.
  final int seconds;

  @override
  State<VoiceRecording> createState() => _VoiceRecordingState();
}

class _VoiceRecordingState extends State<VoiceRecording> with SingleTickerProviderStateMixin {
  AudioPlayer? _player;
  final _subs = <StreamSubscription<Object?>>[];
  bool _playing = false;
  Duration _at = Duration.zero;
  Duration? _length;
  File? _file;

  /// The copy being fetched (from the page's opening), and the player
  /// being opened on it: each asked once, whoever asks.
  Future<File>? _fetching;
  Future<AudioPlayer>? _opening;

  /// The player is open on the copy: a tap plays or pauses at once.
  bool _ready = false;

  /// Tapped and waiting for it to load: the ring turns.
  bool _loading = false;

  /// It could not be fetched or opened: said where the bars were.
  bool _failed = false;

  /// The newest tap: a tap while loading stops the one before.
  int _ask = 0;

  /// The ring's turn and the bars' breath while it loads.
  late final _turn = AnimationController(vsync: this, duration: const Duration(milliseconds: 900));

  @override
  void initState() {
    super.initState();
    // Fetched now, before any tap: a voice note is small (a few seconds
    // are some 30 KB), and the tap then plays at once.
    unawaited(_fetch().then((_) {}, onError: (Object _) {}));
  }

  @override
  void dispose() {
    _turn.dispose();
    _reset();
    super.dispose();
  }

  /// The player let go and the copy on the phone deleted.
  void _reset() {
    for (final s in _subs) {
      unawaited(s.cancel());
    }
    _subs.clear();
    final p = _player;
    _player = null;
    NowPlaying.gone(p);
    _ready = false;
    _fetching = null;
    _opening = null;
    if (p != null) unawaited(p.dispose().then((_) {}, onError: (Object _) {}));
    final f = _file;
    _file = null;
    try {
      if (f != null && f.existsSync()) f.deleteSync();
    } on FileSystemException {
      // Left for the phone to clear with its temporary files.
    }
  }

  /// The copy on the phone: fetched once, whoever asks first.
  Future<File> _fetch() => _fetching ??= () async {
    try {
      final bytes = await widget.auth.transport.bytes(widget.path ?? '$voiceApi/${widget.id}/recording');
      final dir = await (widget.folder ?? getTemporaryDirectory)();
      final file = File('${dir.path}/voice-${widget.id}.m4a');
      await file.writeAsBytes(bytes, flush: true);
      if (!mounted) {
        if (file.existsSync()) file.deleteSync();
        throw StateError('closed');
      }
      return _file = file;
    } on Object {
      // The next tap fetches afresh.
      _fetching = null;
      rethrow;
    }
  }();

  /// The player on the copy: opened once, whoever asks first.
  Future<AudioPlayer> _open() => _opening ??= () async {
    try {
      final file = await _fetch();
      if (!mounted) throw StateError('closed');
      final p = _player = (widget.player ?? AudioPlayer.new)();
      _subs
        ..add(p.positionStream.listen((d) => mounted ? setState(() => _at = d) : null))
        ..add(p.durationStream.listen((d) => mounted ? setState(() => _length = d) : null))
        ..add(
          p.playerStateStream.listen((s) {
            if (s.processingState == ProcessingState.completed) {
              unawaited(p.pause());
              unawaited(p.seek(Duration.zero));
            }
            if (mounted) setState(() => _playing = s.playing && s.processingState != ProcessingState.completed);
          }),
        );
      await p.setFilePath(file.path);
      _ready = true;
      return p;
    } on Object {
      // Could not be fetched or opened: the copy goes, and the next tap
      // starts afresh.
      _reset();
      rethrow;
    }
  }();

  void _spin(bool on) {
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    if (on && !still) {
      _turn.repeat();
    } else {
      _turn.stop();
    }
  }

  Future<void> _toggle() async {
    // A tap while it loads: it will not play by itself after all.
    if (_loading) {
      _ask++;
      _spin(false);
      setState(() => _loading = false);
      return;
    }
    final ready = _player;
    if (ready != null && _ready) {
      try {
        if (ready.playing) {
          await ready.pause();
        } else {
          NowPlaying.play(ready);
        }
      } on Object {
        // The player let go: the next tap opens it again.
        _reset();
      }
      return;
    }
    final ask = ++_ask;
    _spin(true);
    setState(() => (_loading = true, _failed = false));
    try {
      final p = await _open();
      if (!mounted || ask != _ask) return;
      NowPlaying.play(p);
    } on Object {
      if (mounted && ask == _ask) setState(() => _failed = true);
    } finally {
      if (mounted && ask == _ask) {
        _spin(false);
        setState(() => _loading = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final length = _length ?? Duration(seconds: widget.seconds);
    final progress = length.inMilliseconds == 0 ? 0.0 : (_at.inMilliseconds / length.inMilliseconds).clamp(0.0, 1.0);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final ink = dark ? t.brandDarkText : t.tkOnPine;
    // The open look: on the page itself, its button larger, no pill round it.
    final open = !widget.bubble && TkOpen.on(context);
    // On a page's green: larger, its button and bars lime.
    final green = open && look.onPine;
    final round = green ? 52.0 : (open ? 46.0 : 36.0);
    return Semantics(
      label: '${widget.label}, ${_clock(length)}',
      value: _loading ? 'Loading' : (_failed ? "Couldn't load the recording" : null),
      button: true,
      onTapHint: _loading ? 'Stop loading' : (_failed ? 'Try again' : (_playing ? 'Pause' : 'Play')),
      onTap: _toggle,
      excludeSemantics: true,
      child: TapArea(
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: _toggle,
          child: Container(
            height: green ? 54 : 48,
            padding: widget.bubble || open ? EdgeInsets.zero : const EdgeInsets.fromLTRB(6, 6, 14, 6),
            decoration: widget.bubble || open ? null : BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(24)),
            child: Row(
              children: [
                Container(
                  width: round,
                  height: round,
                  decoration: BoxDecoration(color: green ? t.primary : (dark ? t.brandDark : t.brand), shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: _loading
                      // Loading: a ring turning, at once on the tap.
                      ? RotationTransition(
                          turns: _turn,
                          child: CustomPaint(size: const Size(18, 18), painter: _Ring(green ? t.primaryText : ink)),
                        )
                      : TkIcon(_failed ? 'b-refund' : (_playing ? 'pause' : 'play'), size: green ? 20 : (open ? 17 : 14), fill: !_failed, color: green ? t.primaryText : ink),
                ),
                SizedBox(width: open ? 14 : 12),
                Expanded(
                  child: _failed
                      ? Text.rich(
                          TextSpan(
                            children: [
                              TextSpan(text: "Couldn't load it · ", style: tkText(size: 13.5, color: t.muted)),
                              TextSpan(text: 'Try again', style: tkText(size: 13.5, weight: 600, color: look.accent)),
                            ],
                          ),
                          maxLines: 1,
                          softWrap: false,
                          overflow: TextOverflow.fade,
                        )
                      : AnimatedBuilder(
                          animation: _turn,
                          // Loading: the bars breathe.
                          builder: (context, child) => Opacity(opacity: _loading ? 0.45 + 0.35 * (1 - (2 * _turn.value - 1).abs()) : 1, child: child),
                          child: green
                              ? TkVoiceWave(ink: t.primary, rest: progress > 0 ? TkPine.white.withValues(alpha: 0.3) : null, played: progress, seed: widget.id.hashCode & 0xffff)
                              : CustomPaint(
                            size: const Size(double.infinity, 24),
                            painter: VoiceBars(seed: widget.id.hashCode, progress: progress, color: widget.bubble ? t.text : look.accent),
                          ),
                        ),
                ),
                const SizedBox(width: 12),
                Text(
                  _clock(_at > Duration.zero ? _at : length),
                  style: tkText(size: widget.bubble ? 12 : (green ? 15 : 13), lineHeight: 1, color: widget.bubble ? t.chatOutMeta : t.muted).copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// The loading ring in the play button: three quarters of a circle.
class _Ring extends CustomPainter {
  const _Ring(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2.2
      ..strokeCap = StrokeCap.round;
    canvas.drawArc(Offset.zero & size, -1.57, 4.7, false, paint);
  }

  @override
  bool shouldRepaint(_Ring old) => old.color != color;
}

String _clock(Duration d) => voiceClock(d.inSeconds);

/// The recordings that may be left in the phone's temporary folder: one
/// recorded when the app was killed mid-recording (command-…), one
/// fetched to play (voice-…), a score reading's part played back
/// (reading-…).
final _voiceTempFile = RegExp(r'^(command-\d+|voice-[0-9a-fA-F-]+|reading-\d+)\.m4a$');

/// Deletes what [_voiceTempFile] names from [dir] (the phone's temporary
/// folder unless given): on opening the app, and when a session is
/// forgotten, so a business's spoken figures and names never stay on the
/// phone after sign-out (VF6 vf-phone-files). Answers how many went.
Future<int> voiceSweepTemp({Directory? dir}) async {
  var gone = 0;
  try {
    final d = dir ?? await getTemporaryDirectory();
    if (!d.existsSync()) return 0;
    for (final f in d.listSync().whereType<File>()) {
      if (!_voiceTempFile.hasMatch(f.uri.pathSegments.last)) continue;
      try {
        f.deleteSync();
        gone++;
      } on Object {
        // In use, or already gone: the next sweep.
      }
    }
  } on Object {
    // No temporary folder here (tests): nothing to sweep.
  }
  return gone;
}
