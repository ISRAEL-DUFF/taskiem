// A voice command's recording, played back where it is shown (docs/spec/
// voice.md §14; drawings 8 to 10): a soft pill with the play button, the
// recording's bars filling as it plays, and its time. Fetched when first
// played, from the business's own storage, for whoever may hear it; the
// copy on the phone goes when the page closes (and so when the recording
// is deleted), and a player that could not open it starts afresh.

import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:just_audio/just_audio.dart';
import 'package:path_provider/path_provider.dart';

import '../app/auth.dart';
import '../chat/attachments.dart' show VoiceBars;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_queue.dart';

class VoiceRecording extends StatefulWidget {
  const VoiceRecording({super.key, required this.auth, required this.id, required this.seconds, this.folder, this.player});
  final Auth auth;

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

class _VoiceRecordingState extends State<VoiceRecording> {
  AudioPlayer? _player;
  final _subs = <StreamSubscription<Object?>>[];
  bool _playing = false, _busy = false;
  Duration _at = Duration.zero;
  Duration? _length;
  File? _file;

  @override
  void dispose() {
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
    if (p != null) unawaited(p.dispose().then((_) {}, onError: (Object _) {}));
    final f = _file;
    _file = null;
    try {
      if (f != null && f.existsSync()) f.deleteSync();
    } on FileSystemException {
      // Left for the phone to clear with its temporary files.
    }
  }

  Future<void> _toggle() async {
    if (_busy) return;
    var p = _player;
    try {
      if (p == null) {
        setState(() => _busy = true);
        final bytes = await widget.auth.transport.bytes('$voiceApi/${widget.id}/recording');
        final dir = await (widget.folder ?? getTemporaryDirectory)();
        final file = File('${dir.path}/voice-${widget.id}.m4a');
        await file.writeAsBytes(bytes, flush: true);
        if (!mounted) {
          if (file.existsSync()) file.deleteSync();
          return;
        }
        _file = file;
        p = _player = (widget.player ?? AudioPlayer.new)();
        _subs
          ..add(p.positionStream.listen((d) => mounted ? setState(() => _at = d) : null))
          ..add(p.durationStream.listen((d) => mounted ? setState(() => _length = d) : null))
          ..add(
            p.playerStateStream.listen((s) {
              if (s.processingState == ProcessingState.completed) {
                unawaited(p!.pause());
                unawaited(p.seek(Duration.zero));
              }
              if (mounted) setState(() => _playing = s.playing && s.processingState != ProcessingState.completed);
            }),
          );
        try {
          await p.setFilePath(file.path);
        } on Object {
          // Could not be opened: the next tap starts afresh.
          _reset();
          rethrow;
        }
      }
      if (p.playing) {
        await p.pause();
      } else {
        unawaited(p.play());
      }
    } on Object catch (e) {
      // No player came of it: the copy goes, and the next tap starts afresh.
      if (_player == null) _reset();
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final length = _length ?? Duration(seconds: widget.seconds);
    final progress = length.inMilliseconds == 0 ? 0.0 : (_at.inMilliseconds / length.inMilliseconds).clamp(0.0, 1.0);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Semantics(
      label: 'What was said, ${_clock(length)}',
      button: true,
      onTapHint: _playing ? 'Pause' : 'Play',
      onTap: _toggle,
      excludeSemantics: true,
      child: TapArea(
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: _toggle,
          child: Container(
            height: 48,
            padding: const EdgeInsets.fromLTRB(6, 6, 14, 6),
            decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(24)),
            child: Row(
              children: [
                Container(
                  width: 36,
                  height: 36,
                  decoration: BoxDecoration(color: dark ? t.brandDark : t.brand, shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon(_playing ? 'pause' : 'play', size: 14, fill: true, color: dark ? t.brandDarkText : t.tkOnPine),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: CustomPaint(
                    size: const Size(double.infinity, 24),
                    painter: VoiceBars(seed: widget.id.hashCode, progress: progress, color: look.accent),
                  ),
                ),
                const SizedBox(width: 12),
                Text(
                  _clock(_at > Duration.zero ? _at : length),
                  style: tkText(size: 13, lineHeight: 1, color: t.muted).copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

String _clock(Duration d) => voiceClock(d.inSeconds);
