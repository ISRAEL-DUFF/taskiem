// The microphone in the middle of the bottom bar, and the sheet that
// listens (docs/spec/voice.md §5, §8; drawings 1 to 4). A tap opens the
// sheet and records; Done, a tap of the tick, or two seconds of quiet once
// something was said ends it, and the recording goes to the queue at once:
// the microphone is free again straight away. Cancel throws it away. The
// first time, a short note says what voice does and what is kept.

import 'dart:async';
import 'dart:math';
import 'dart:typed_data';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:path_provider/path_provider.dart';
import 'package:record/record.dart';

import '../app/prefs.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/sheet.dart' show TkCta;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_queue.dart';

/// The longest a command may be (engine/voice's cap).
const voiceMaxSeconds = 60;

/// How long a quiet stretch, after speech, ends the recording.
const voiceQuiet = Duration(milliseconds: 2000);

/// The phone's microphone for voice commands: a test stands in for it.
abstract class VoiceRecorder {
  Future<bool> start();

  /// How loud it is now, 0 (quiet) to 1, a few times a second.
  Stream<double> get level;

  /// The recording, or null when thrown away or nothing was kept.
  Future<Uint8List?> stop({required bool keep});
  void dispose();
}

/// The `record` package's microphone: AAC in MP4, mono, as the chat's
/// voice notes are (engine/voice takes it; both phones play it).
class PhoneRecorder implements VoiceRecorder {
  final _rec = AudioRecorder();
  String? _path;

  @override
  Future<bool> start() async {
    if (!await _rec.hasPermission()) return false;
    final p = '${(await getTemporaryDirectory()).path}/command-${DateTime.now().microsecondsSinceEpoch}.m4a';
    _path = p;
    await _rec.start(const RecordConfig(encoder: AudioEncoder.aacLc, bitRate: 48000, numChannels: 1), path: p);
    return true;
  }

  @override
  Stream<double> get level => _rec
      .onAmplitudeChanged(const Duration(milliseconds: 120))
      // dBFS: about -45 is a quiet room, 0 the loudest.
      .map((a) => ((a.current + 45) / 45).clamp(0.0, 1.0));

  @override
  Future<Uint8List?> stop({required bool keep}) async {
    final at = await _rec.stop() ?? _path;
    _path = null;
    if (at == null) return null;
    final f = File(at);
    if (!f.existsSync()) return null;
    final bytes = keep ? await f.readAsBytes() : null;
    f.deleteSync();
    return bytes;
  }

  @override
  void dispose() => unawaited(_rec.dispose());
}

/// The round microphone in the bar's middle.
class VoiceMicButton extends StatelessWidget {
  const VoiceMicButton({super.key, required this.queue, required this.where, this.prefs, this.recorder});
  final VoiceQueue queue;

  /// The tab it is pressed on (today, wallet, orders, school, chats).
  final String Function() where;
  final Prefs? prefs;
  final VoiceRecorder Function()? recorder;

  Future<void> _open(BuildContext context) async {
    final p = prefs;
    if (p != null && !p.voiceIntroSeen) {
      final go = await showVoiceIntro(context);
      if (go != true || !context.mounted) return;
      await p.setVoiceIntroSeen();
      if (!context.mounted) return;
    }
    await showListening(context, queue: queue, where: where(), recorder: (recorder ?? PhoneRecorder.new)());
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = dark ? (t.brandDark, t.brandDarkText) : (t.brand, TkLook.of(context).ground);
    return Semantics(
      button: true,
      label: 'Talk to Taskiem',
      excludeSemantics: true,
      onTap: () => _open(context),
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: () => _open(context),
        child: SizedBox(
          height: 64,
          child: Center(
            child: Container(
              width: 56,
              height: 56,
              decoration: BoxDecoration(
                color: bg,
                shape: BoxShape.circle,
                boxShadow: [BoxShadow(color: t.text.withValues(alpha: 0.18), blurRadius: 8, offset: const Offset(0, 2))],
              ),
              child: Center(child: TkIcon('b-mic', size: 26, stroke: 2, color: ink)),
            ),
          ),
        ),
      ),
    );
  }
}

/// A panel up from the bottom over a dimmed page, the size of what it holds
/// (the drawings' listening sheet and first-time note).
Future<T?> _panel<T>(BuildContext context, WidgetBuilder builder) {
  final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
  return Navigator.of(context).push<T>(
    PageRouteBuilder<T>(
      opaque: false,
      barrierDismissible: false,
      transitionDuration: still ? Duration.zero : const Duration(milliseconds: 260),
      reverseTransitionDuration: still ? Duration.zero : const Duration(milliseconds: 180),
      pageBuilder: (context, _, _) => builder(context),
      transitionsBuilder: (context, a, _, child) {
        final c = CurvedAnimation(parent: a, curve: Curves.easeOutCubic);
        return Stack(
          children: [
            Positioned.fill(
              child: FadeTransition(
                opacity: c,
                child: ColoredBox(color: TkTheme.tokens(context).text.withValues(alpha: 0.4)),
              ),
            ),
            SlideTransition(
              position: Tween(begin: const Offset(0, 1), end: Offset.zero).animate(c),
              child: child,
            ),
          ],
        );
      },
    ),
  );
}

class _PanelBody extends StatelessWidget {
  const _PanelBody({required this.children});
  final List<Widget> children;
  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final pad = MediaQuery.paddingOf(context).bottom;
    return Align(
      alignment: Alignment.bottomCenter,
      child: Container(
        width: double.infinity,
        padding: EdgeInsets.fromLTRB(20, 12, 20, 20 + pad),
        decoration: BoxDecoration(
          color: look.card,
          borderRadius: const BorderRadius.vertical(top: Radius.circular(22)),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Center(
              child: Container(
                width: 36,
                height: 4,
                decoration: BoxDecoration(color: look.line, borderRadius: BorderRadius.circular(2)),
              ),
            ),
            const SizedBox(height: 16),
            ...children,
          ],
        ),
      ),
    );
  }
}

/// The first-time note (drawing 4): true to start talking.
Future<bool?> showVoiceIntro(BuildContext context) => _panel<bool>(context, (context) {
  final t = TkTheme.tokens(context);
  final look = TkLook.of(context);
  Widget line(String icon, String words) => Padding(
    padding: const EdgeInsets.only(top: 14),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TkIcon(icon, size: 20, color: look.icon),
        const SizedBox(width: 12),
        Expanded(
          child: Text(words, style: tkText(size: 14.5, lineHeight: 1.45, color: t.text)),
        ),
      ],
    ),
  );
  return _PanelBody(
    children: [
      Container(
        width: 52,
        height: 52,
        decoration: BoxDecoration(color: look.chipOn, shape: BoxShape.circle),
        child: Center(child: TkIcon('b-mic', size: 26, color: look.accent)),
      ),
      const SizedBox(height: 14),
      Text('I’m listening', style: tkText(size: 20, weight: 600, color: t.text)),
      const SizedBox(height: 6),
      Text(
        'Tell me your sales, stock and payments, or anything you want to remember, and keep going. I record what I can, keep your notes, and ask you when I’m not sure.',
        style: tkText(size: 15, lineHeight: 1.5, color: t.muted),
      ),
      line('b-note', 'Say “note” or just say it: what isn’t a sale or a payment, I keep as a note for you.'),
      line('b-refund', 'What I record can be undone. Paying and messages always wait for you.'),
      line('b-clock', 'Your recording is kept for your business’s keeping time so you can play it back; you can delete it.'),
      line('b-lock', 'It is sent to a speech service to be put in words, and not used to train it.'),
      const SizedBox(height: 22),
      TkCta(label: 'Start talking', onTap: () => Navigator.of(context).pop(true)),
      const SizedBox(height: 6),
      Center(
        child: TkTextButton(label: 'Not now', onTap: () => Navigator.of(context).pop(false)),
      ),
    ],
  );
});

/// Opens the listening sheet and records one command.
Future<void> showListening(BuildContext context, {required VoiceQueue queue, required String where, required VoiceRecorder recorder}) =>
    _panel<void>(context, (_) => _Listening(queue: queue, where: where, recorder: recorder));

/// Opens the listening sheet for an answer to Taskiem's [question]
/// (§25.3): the recording goes to [onKept], never to the queue, so it is
/// never taken for a new command.
Future<void> showAnswering(BuildContext context, {required String question, required VoiceRecorder recorder, required void Function(Uint8List bytes, int seconds) onKept}) =>
    _panel<void>(context, (_) => _Listening(recorder: recorder, question: question, onKept: onKept));

class _Listening extends StatefulWidget {
  const _Listening({this.queue, this.where = '', required this.recorder, this.question, this.onKept});
  final VoiceQueue? queue;
  final String where;
  final VoiceRecorder recorder;

  /// Answering a question: what it asked, and where the answer goes.
  final String? question;
  final void Function(Uint8List bytes, int seconds)? onKept;

  @override
  State<_Listening> createState() => _ListeningState();
}

class _ListeningState extends State<_Listening> {
  final _levels = <double>[];
  StreamSubscription<double>? _sub;
  Timer? _tick;
  final _clock = Stopwatch();
  bool _heard = false;
  Duration _quietSince = Duration.zero;
  bool _ending = false;
  String? _refused;

  @override
  void initState() {
    super.initState();
    unawaited(_begin());
  }

  Future<void> _begin() async {
    bool ok;
    try {
      ok = await widget.recorder.start();
    } on Object {
      ok = false;
    }
    if (!mounted) {
      if (ok) await widget.recorder.stop(keep: false);
      return;
    }
    if (!ok) {
      setState(() => _refused = 'Taskiem may not use the microphone. Allow it in the phone’s settings.');
      return;
    }
    _clock.start();
    _sub = widget.recorder.level.listen(_heardLevel);
    _tick = Timer.periodic(const Duration(milliseconds: 250), (_) {
      if (!mounted) return;
      if (_clock.elapsed.inSeconds >= voiceMaxSeconds) unawaited(_end(keep: true));
      setState(() {});
    });
  }

  void _heardLevel(double v) {
    if (!mounted) return;
    setState(() {
      _levels.add(v);
      if (_levels.length > 64) _levels.removeAt(0);
    });
    if (v > 0.35) {
      _heard = true;
      _quietSince = _clock.elapsed;
    } else if (_heard && _clock.elapsed - _quietSince >= voiceQuiet) {
      unawaited(_end(keep: true));
    }
  }

  Future<void> _end({required bool keep}) async {
    if (_ending) return;
    _ending = true;
    _tick?.cancel();
    await _sub?.cancel();
    final secs = _clock.elapsed.inSeconds;
    _clock.stop();
    Uint8List? bytes;
    try {
      bytes = await widget.recorder.stop(keep: keep);
    } on Object {
      bytes = null;
    }
    widget.recorder.dispose();
    if (mounted) Navigator.of(context).pop();
    // Nothing was said: not a command, nothing kept (§14).
    if (keep && bytes != null && bytes.isNotEmpty && (_heard || secs >= 1)) {
      final kept = widget.onKept;
      if (kept != null) {
        kept(bytes, max(secs, 1));
      } else {
        unawaited(widget.queue?.add(bytes, where: widget.where, seconds: max(secs, 1)));
      }
    }
  }

  @override
  void dispose() {
    _tick?.cancel();
    unawaited(_sub?.cancel());
    if (!_ending) {
      unawaited(widget.recorder.stop(keep: false).then((_) => widget.recorder.dispose(), onError: (_) => widget.recorder.dispose()));
    }
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = dark ? (t.brandDark, t.brandDarkText) : (t.brand, TkLook.of(context).ground);
    final s = _clock.elapsed.inSeconds;
    final q = widget.queue;
    final busy = q == null ? 0 : q.readingCount + q.waitingCount;
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) unawaited(_end(keep: false));
      },
      child: _PanelBody(
        children: [
          Row(
            children: [
              Expanded(
                child: Semantics(
                  liveRegion: true,
                  child: Text(_refused == null ? 'Listening…' : 'No microphone', style: tkText(size: 18, weight: 600, color: t.text)),
                ),
              ),
              if (busy > 0) VoiceCounter(words: '$busy being read', icon: 'b-clock'),
            ],
          ),
          const SizedBox(height: 4),
          Text(_refused ?? widget.question ?? 'Say a sale, stock, a payment or a question', style: tkText(size: 14, color: t.muted)),
          const SizedBox(height: 26),
          Row(
            children: [
              Expanded(
                child: SizedBox(height: 40, child: CustomPaint(painter: _Wave(_levels, look.accent))),
              ),
              const SizedBox(width: 14),
              Text('0:${s.toString().padLeft(2, '0')}', style: tkText(size: 15, weight: 500, color: t.muted)),
            ],
          ),
          const SizedBox(height: 26),
          Row(
            children: [
              TkTextButton(label: 'Cancel', semantics: 'Cancel, keep nothing', onTap: () => unawaited(_end(keep: false))),
              const Spacer(),
              Semantics(
                button: true,
                label: 'Done',
                excludeSemantics: true,
                onTap: _refused == null ? () => unawaited(_end(keep: true)) : null,
                child: TapArea(
                  child: GestureDetector(
                    onTap: _refused == null ? () => unawaited(_end(keep: true)) : null,
                    child: Container(
                      width: 72,
                      height: 72,
                      decoration: BoxDecoration(
                        color: bg,
                        shape: BoxShape.circle,
                        boxShadow: [BoxShadow(color: look.chipOn, spreadRadius: 10)],
                      ),
                      child: Center(child: TkIcon('b-check', size: 30, stroke: 2.4, color: ink)),
                    ),
                  ),
                ),
              ),
              const Spacer(),
              TkTextButton(label: 'Done', onTap: _refused == null ? () => unawaited(_end(keep: true)) : null),
            ],
          ),
          const SizedBox(height: 10),
          Center(
            child: Text('Stops by itself when you stop talking', style: tkText(size: 13, color: t.muted)),
          ),
        ],
      ),
    );
  }
}

/// The sound's line: one bar a reading, newest on the right.
class _Wave extends CustomPainter {
  _Wave(this.levels, this.color);
  final List<double> levels;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    const w = 3.0, gap = 2.0;
    final n = (size.width / (w + gap)).floor();
    final p = Paint()..color = color;
    for (var i = 0; i < n; i++) {
      final k = levels.length - n + i;
      final v = k < 0 ? 0.05 : max(0.08, levels[k]);
      final h = max(4.0, v * size.height);
      final x = i * (w + gap);
      canvas.drawRRect(RRect.fromLTRBR(x, (size.height - h) / 2, x + w, (size.height + h) / 2, const Radius.circular(2)), p);
    }
  }

  @override
  bool shouldRepaint(_Wave old) => true;
}

/// A small grey pill: "2 being read", "Waiting to send (3)".
class VoiceCounter extends StatelessWidget {
  const VoiceCounter({super.key, required this.words, this.icon = 'b-mic'});
  final String words;
  final String icon;
  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(999)),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          TkIcon(icon, size: 15, color: look.icon),
          const SizedBox(width: 7),
          Text(words, style: tkText(size: 13.5, weight: 500, color: look.icon)),
        ],
      ),
    );
  }
}
