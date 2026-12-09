// The microphone in the middle of the bottom bar, and the sheet that
// listens (docs/spec/voice.md §5, §8; drawings 1 to 4). A tap opens the
// sheet and records; Done, a tap of the tick, or two seconds of quiet once
// something was said ends it, and the recording goes to the queue at once:
// the microphone is free again straight away. Holding the microphone
// records while held and ends when let go. Cancel throws it away. A call,
// another app taking the sound, or the app going to the background ends
// it too, keeping what was said. The first time, a short note says what
// voice does and what is kept. With 200 recordings waiting to be sent, the
// microphone asks to connect first.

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
import '../kit/modal.dart' show showTkToast, showTkTip;
import '../kit/sheet.dart' show TkCta;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_queue.dart';

/// The tip a tap (not a hold) of the microphone shows over it.
const voiceHoldTip = 'Hold to talk, let go to send';

/// The longest a command may be (engine/voice's cap).
const voiceMaxSeconds = 60;

/// How long a quiet stretch, after speech, ends the recording.
const voiceQuiet = Duration(milliseconds: 2000);

/// The phone's microphone for voice commands: a test stands in for it.
abstract class VoiceRecorder {
  /// Starts recording: false when the microphone may not be used (the
  /// person said no); throws when it cannot start (busy with a call or
  /// another app).
  Future<bool> start();

  /// Told when the phone takes the microphone away (a call, another app's
  /// sound): what was said is kept.
  Stream<void> get interrupted;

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
  Stream<void> get interrupted => _rec.onStateChanged().where((s) => s != RecordState.record).map((_) {});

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

/// A hold of the microphone, told to the listening sheet: [held] turns
/// false when let go (the recording goes), [cancel] true when slid away
/// (thrown away); the sheet tells [level] (0 to 1) and [progress] (the
/// minute used, 0 to 1) back, for the button's ring and pulse.
class VoiceHold {
  final held = ValueNotifier<bool>(true);
  final cancel = ValueNotifier<bool>(false);
  final level = ValueNotifier<double>(0);
  final progress = ValueNotifier<double>(0);
  final recording = ValueNotifier<bool>(false);

  void dispose() {
    held.dispose();
    cancel.dispose();
    level.dispose();
    progress.dispose();
    recording.dispose();
  }
}

/// How far the finger slides left to throw a recording away.
const voiceSlideToCancel = 80.0;

/// The website's spring (website/site: --spring), for the button's grow.
const voiceSpring = Cubic(0.2, 1.45, 0.4, 1);

/// A tap's shake of the microphone (as WhatsApp's voice-note button):
/// half a second, each swing eased by [voiceShakeCurve].
const voiceShakeTime = Duration(milliseconds: 500);
const voiceShakeCurve = Cubic(0.36, 0.07, 0.19, 0.97);

/// A tap's ring out of the microphone: 1.1 s each, twice.
const voiceRingTime = Duration(milliseconds: 1100);
const voiceRingTimes = 2;

/// The shake's swings: (at, x px, turn in degrees, scale), from rest to
/// rest (the founder's drawing, 9 December 2026).
const _swings = <(double, double, double, double)>[
  (0, 0, 0, 1),
  (0.15, -6, -8, 1.04),
  (0.30, 6, 8, 1.04),
  (0.45, -4, -5, 1),
  (0.60, 4, 5, 1),
  (0.75, -2, 0, 1),
  (1, 0, 0, 1),
];

/// Where the shake has the microphone at [v] (0 to 1 of [voiceShakeTime]):
/// its offset, turn (radians) and scale; at rest at 0 and 1.
({double dx, double turn, double scale}) voiceShakeAt(double v) {
  if (v <= 0 || v >= 1) return (dx: 0, turn: 0, scale: 1);
  var i = 0;
  while (i < _swings.length - 2 && v > _swings[i + 1].$1) {
    i++;
  }
  final (a, b) = (_swings[i], _swings[i + 1]);
  final k = voiceShakeCurve.transform(((v - a.$1) / (b.$1 - a.$1)).clamp(0.0, 1.0));
  double mix(double x, double y) => x + (y - x) * k;
  return (dx: mix(a.$2, b.$2), turn: mix(a.$3, b.$3) * pi / 180, scale: mix(a.$4, b.$4));
}

/// The round microphone in the bar's middle (§8): it records only while
/// held, so a pocket or a passing thumb never starts one. A short tap shows
/// how, as WhatsApp's voice-note button: it shakes, a ring pulses out of it
/// twice and "Hold to talk" rises over it in a bubble with a pressing
/// finger (with less motion asked for, only the bubble). Held, it grows with the website's spring and a lime
/// ring comes round it (the channel switch on the website's first page);
/// recording, the ring fills with the minute and the button breathes with
/// the voice. Let go: sent. Slid left: thrown away. A screen reader's tap
/// opens the sheet that records until Done, as holding is hard there.
class VoiceMicButton extends StatefulWidget {
  const VoiceMicButton({super.key, required this.queue, required this.where, this.prefs, this.recorder});
  final VoiceQueue queue;

  /// The tab it is pressed on (today, wallet, orders, school, chats).
  final String Function() where;
  final Prefs? prefs;
  final VoiceRecorder Function()? recorder;

  @override
  State<VoiceMicButton> createState() => _VoiceMicButtonState();
}

class _VoiceMicButtonState extends State<VoiceMicButton> with TickerProviderStateMixin {
  late final _press = AnimationController(vsync: this, duration: const Duration(milliseconds: 420), reverseDuration: const Duration(milliseconds: 220));
  late final _grow = CurvedAnimation(parent: _press, curve: voiceSpring, reverseCurve: Curves.easeOutCubic);

  /// A tap's shake, and its ring out of the microphone (both runs).
  late final _shake = AnimationController(vsync: this, duration: voiceShakeTime);
  late final _ring = AnimationController(vsync: this, duration: voiceRingTime * voiceRingTimes);
  final _link = LayerLink();

  /// Set while the microphone is held.
  VoiceHold? _hold;

  @override
  void dispose() {
    _shake.dispose();
    _ring.dispose();
    _press.dispose();
    _hold?.held.value = false;
    super.dispose();
  }

  bool get _still => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

  /// Whether it may record now: past 200 waiting, connect first (§13);
  /// the first time, the short note.
  Future<bool> _ready({required bool holding}) async {
    if (widget.queue.full) {
      showTkToast(context, voiceFullWords, error: true);
      return false;
    }
    final p = widget.prefs;
    if (p != null && !p.voiceIntroSeen) {
      final go = await showVoiceIntro(context, holding: holding);
      if (go != true || !mounted) return false;
      await p.setVoiceIntroSeen();
      if (!mounted) return false;
      // Held through the first-time note: the next hold records.
      if (holding) return false;
    }
    return true;
  }

  /// A screen reader's tap: the sheet that records until Done.
  Future<void> _openSheet() async {
    if (!await _ready(holding: false) || !mounted) return;
    await showListening(context, queue: widget.queue, where: widget.where(), recorder: (widget.recorder ?? PhoneRecorder.new)());
  }

  Future<void> _startHold() async {
    final hold = _hold = VoiceHold();
    if (!await _ready(holding: true) || !mounted || !identical(_hold, hold) || !hold.held.value) {
      _release(hold);
      return;
    }
    await showListening(
      context,
      queue: widget.queue,
      where: widget.where(),
      recorder: (widget.recorder ?? PhoneRecorder.new)(),
      hold: hold,
      link: _link,
      face: (context) => _face(context, hold),
    );
    _release(hold);
  }

  void _release(VoiceHold hold) {
    if (identical(_hold, hold)) _hold = null;
    if (mounted) unawaited(_press.reverse());
    // After the frame that takes the card away: it still listens until then.
    WidgetsBinding.instance.addPostFrameCallback((_) => hold.dispose());
    WidgetsBinding.instance.scheduleFrame();
  }

  /// A tap: shows how to hold it (the shake, the ring and the tip).
  void _showHow() {
    if (!_still) {
      unawaited(_shake.forward(from: 0));
      unawaited(_ring.forward(from: 0));
    }
    showTkTip(context, link: _link, text: voiceHoldTip, press: true);
  }

  /// Held: no shake or ring left from a tap just before.
  void _rest() {
    _shake
      ..stop()
      ..value = 0;
    _ring
      ..stop()
      ..value = 0;
  }

  void _letGo() {
    final h = _hold;
    if (h != null && h.held.value) h.held.value = false;
    if (h == null && mounted) unawaited(_press.reverse());
  }

  Widget _face(BuildContext context, VoiceHold? hold) => AnimatedBuilder(
    animation: Listenable.merge([_grow, ?hold?.level, ?hold?.progress, ?hold?.recording]),
    builder: (context, _) => VoiceMicFace(
      grow: _grow.value,
      level: hold?.level.value ?? 0,
      progress: hold?.progress.value ?? 0,
      recording: hold?.recording.value ?? false,
    ),
  );

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: 'Talk to Taskiem',
      hint: 'Hold to talk',
      excludeSemantics: true,
      onTap: () => unawaited(_openSheet()),
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: (_) => _still ? _press.value = 1 : unawaited(_press.forward()),
        onTapCancel: () {
          if (_hold == null) unawaited(_press.reverse());
        },
        onTap: () {
          unawaited(_press.reverse());
          // It shakes, a ring pulses out and a bubble rises over it,
          // pointing at it (a touch anywhere, or holding it, puts it away).
          _showHow();
        },
        onLongPressStart: (_) {
          _rest();
          _press.value = 1;
          unawaited(_startHold());
        },
        onLongPressMoveUpdate: (d) {
          final h = _hold;
          if (h != null && d.offsetFromOrigin.dx <= -voiceSlideToCancel) h.cancel.value = true;
        },
        onLongPressEnd: (_) => _letGo(),
        onLongPressCancel: _letGo,
        child: SizedBox(
          height: 64,
          width: 80,
          child: Center(
            child: SizedBox.square(
              dimension: VoiceMicFace.size,
              child: Stack(
                clipBehavior: Clip.none,
                children: [
                  // The tip and the held card follow the microphone's place,
                  // not its shake.
                  CompositedTransformTarget(link: _link, child: const SizedBox.square(dimension: VoiceMicFace.size)),
                  Positioned.fill(
                    child: AnimatedBuilder(
                      animation: _ring,
                      builder: (context, _) => VoiceMicRing(at: _ring.value),
                    ),
                  ),
                  AnimatedBuilder(
                    animation: _shake,
                    builder: (context, child) {
                      final s = voiceShakeAt(_shake.value);
                      return Transform(
                        alignment: Alignment.center,
                        transform: Matrix4.translationValues(s.dx, 0, 0)
                          ..rotateZ(s.turn)
                          ..scaleByDouble(s.scale, s.scale, 1, 1),
                        child: child,
                      );
                    },
                    child: _face(context, _hold),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// The microphone's face: pine (lime in the dark), 56 round. [grow] 0 at
/// rest to 1 held: it grows with the spring and a ring comes round inside
/// its edge, lime on pine, as the website's channel switch; [progress]
/// fills the ring clockwise from the top (the minute used); [level], while
/// [recording], is a soft halo that breathes with the voice.
class VoiceMicFace extends StatelessWidget {
  const VoiceMicFace({super.key, this.grow = 0, this.level = 0, this.progress = 0, this.recording = false});
  final double grow;
  final double level;
  final double progress;
  final bool recording;

  static const size = 56.0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink, ring) = dark ? (t.brandDark, t.brandDarkText, t.brand) : (t.brand, look.ground, t.brandDark);
    final scale = 1 + 0.16 * grow;
    final halo = recording ? 10 + 18 * level : 10 * grow.clamp(0.0, 1.0);
    final box = size * 1.16 + 2 * 28;
    return SizedBox(
      width: size,
      height: size,
      child: OverflowBox(
        maxWidth: box,
        maxHeight: box,
        child: Stack(
          alignment: Alignment.center,
          children: [
            AnimatedContainer(
              duration: const Duration(milliseconds: 140),
              curve: Curves.easeOut,
              width: size * scale + 2 * halo,
              height: size * scale + 2 * halo,
              decoration: BoxDecoration(shape: BoxShape.circle, color: look.chipOn.withValues(alpha: grow.clamp(0.0, 1.0))),
            ),
            Transform.scale(
              scale: scale,
              child: Container(
                width: size,
                height: size,
                decoration: BoxDecoration(
                  color: bg,
                  shape: BoxShape.circle,
                  boxShadow: [BoxShadow(color: t.text.withValues(alpha: 0.18), blurRadius: 8, offset: const Offset(0, 2))],
                ),
                child: CustomPaint(
                  painter: VoiceRing(grow: grow.clamp(0.0, 1.0), progress: progress, track: ink.withValues(alpha: 0.2), fill: ring),
                  child: Center(child: TkIcon('b-mic', size: 26, stroke: 2, color: ink)),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// A tap's ring out of the microphone: 2 px in the microphone's own
/// colour, its size, growing to 1.9 times as it fades from 0.7, eased out,
/// [voiceRingTimes] times over [at] (0 to 1); nothing at rest.
class VoiceMicRing extends StatelessWidget {
  const VoiceMicRing({super.key, required this.at});
  final double at;

  /// The ring's grow and fade at [at] (null when none shows).
  static ({double scale, double opacity})? ringAt(double at) {
    if (at <= 0 || at >= 1) return null;
    final k = Curves.easeOut.transform((at * voiceRingTimes) % 1);
    return (scale: 1 + 0.9 * k, opacity: 0.7 * (1 - k));
  }

  @override
  Widget build(BuildContext context) {
    final r = ringAt(at);
    if (r == null) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return IgnorePointer(
      child: Opacity(
        opacity: r.opacity,
        child: Transform.scale(
          scale: r.scale,
          child: DecoratedBox(
            decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: dark ? t.brandDark : t.brand, width: 2)),
          ),
        ),
      ),
    );
  }
}

/// The ring inside the microphone's edge: its track fades in as it is
/// held ([grow]); [progress] of it is filled from the top, clockwise.
class VoiceRing extends CustomPainter {
  VoiceRing({required this.grow, required this.progress, required this.track, required this.fill});
  final double grow, progress;
  final Color track, fill;

  @override
  void paint(Canvas canvas, Size size) {
    if (grow <= 0) return;
    const stroke = 2.5;
    final r = Rect.fromLTWH(0, 0, size.width, size.height).deflate(3 + stroke / 2);
    final p = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = stroke
      ..strokeCap = StrokeCap.round;
    canvas.drawOval(r, p..color = track.withValues(alpha: track.a * grow));
    final sweep = 2 * pi * progress.clamp(0.0, 1.0);
    // The ring's first sight, held: a short arc as the website's, then the minute.
    final shown = max(sweep, 2 * pi * 0.04 * grow);
    canvas.drawArc(r, -pi / 2, shown, false, p..color = fill.withValues(alpha: grow));
  }

  @override
  bool shouldRepaint(VoiceRing old) => old.grow != grow || old.progress != progress || old.track != track || old.fill != fill;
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
                child: ColoredBox(color: TkTheme.tokens(context).tkVeil),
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

/// The first-time note (drawing 4): true to start talking. [holding]: it
/// came up from a hold of the microphone, which it ended; the next hold
/// records ("Got it").
Future<bool?> showVoiceIntro(BuildContext context, {bool holding = false}) => _panel<bool>(context, (context) {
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
      line('b-mic', 'Hold the microphone while you talk, and let go to send. Slide left to throw it away.'),
      line('b-note', 'Say “note” or just say it: what isn’t a sale or a payment, I keep as a note for you.'),
      line('b-refund', 'What I record can be undone. Paying and messages always wait for you.'),
      line('b-clock', 'Your recording is kept for your business’s keeping time so you can play it back; you can delete it.'),
      line('b-lock', 'It is sent to a speech service to be put in words, and not used to train it.'),
      const SizedBox(height: 22),
      TkCta(label: holding ? 'Got it' : 'Start talking', onTap: () => Navigator.of(context).pop(true)),
      const SizedBox(height: 6),
      Center(
        child: TkTextButton(label: 'Not now', onTap: () => Navigator.of(context).pop(false)),
      ),
    ],
  );
});

/// Opens the listening sheet and records one command. [hold]: the
/// microphone is held; let go, the recording ends and goes; slid away, it
/// is thrown away.
///
/// Held, it is laid over the app rather than pushed as a page: a page
/// pushed would take the finger away (the navigator cancels the pointers
/// on the screen as a page comes), and the hold would end at once. The
/// page dims, the microphone ([face], at [link]) stays lit over it, and a
/// small card above it says what it hears; nothing in it takes the finger.
Future<void> showListening(
  BuildContext context, {
  required VoiceQueue queue,
  required String where,
  required VoiceRecorder recorder,
  VoiceHold? hold,
  LayerLink? link,
  WidgetBuilder? face,
}) {
  if (hold == null || link == null) return _panel<void>(context, (_) => _Listening(queue: queue, where: where, recorder: recorder));
  final done = Completer<void>();
  late final OverlayEntry entry;
  void close() {
    if (done.isCompleted) return;
    entry.remove();
    entry.dispose();
    done.complete();
  }

  entry = OverlayEntry(
    builder: (context) => IgnorePointer(
      child: Stack(
        children: [
          Positioned.fill(child: ColoredBox(color: TkTheme.tokens(context).tkVeil)),
          _Listening(queue: queue, where: where, recorder: recorder, hold: hold, link: link, onClose: close),
          if (face != null)
            CompositedTransformFollower(
              link: link,
              targetAnchor: Alignment.center,
              followerAnchor: Alignment.center,
              child: face(context),
            ),
        ],
      ),
    ),
  );
  Overlay.of(context, rootOverlay: true).insert(entry);
  return done.future;
}

/// Opens the listening sheet for an answer to Taskiem's [question]
/// (§25.3): the recording goes to [onKept], never to the queue, so it is
/// never taken for a new command.
Future<void> showAnswering(BuildContext context, {required String question, required VoiceRecorder recorder, required void Function(Uint8List bytes, int seconds) onKept}) =>
    _panel<void>(context, (_) => _Listening(recorder: recorder, question: question, onKept: onKept));

class _Listening extends StatefulWidget {
  const _Listening({this.queue, this.where = '', required this.recorder, this.question, this.onKept, this.hold, this.link, this.onClose});
  final VoiceQueue? queue;
  final String where;
  final VoiceRecorder recorder;
  final VoiceHold? hold;
  final LayerLink? link;

  /// Closes the sheet when it is laid over the app (held), not a page.
  final VoidCallback? onClose;

  /// Answering a question: what it asked, and where the answer goes.
  final String? question;
  final void Function(Uint8List bytes, int seconds)? onKept;

  @override
  State<_Listening> createState() => _ListeningState();
}

class _ListeningState extends State<_Listening> with WidgetsBindingObserver {
  final _levels = <double>[];
  StreamSubscription<double>? _sub;
  StreamSubscription<void>? _cut;
  Timer? _tick;
  final _clock = Stopwatch();
  bool _heard = false;
  Duration _quietSince = Duration.zero;
  bool _ending = false;
  String? _refused;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    widget.hold?.held.addListener(_heldChanged);
    widget.hold?.cancel.addListener(_cancelled);
    unawaited(_begin());
  }

  /// Let go of the microphone: the recording ends, kept.
  void _heldChanged() {
    if (widget.hold?.held.value == false) unawaited(_end(keep: true));
  }

  /// Slid away from the microphone: thrown away, nothing kept.
  void _cancelled() {
    if (widget.hold?.cancel.value == true) unawaited(_end(keep: false));
  }

  /// The app went to the background (a call came, another app opened):
  /// the recording ends, keeping what was said.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.paused || state == AppLifecycleState.hidden) unawaited(_end(keep: true));
  }

  Future<void> _begin() async {
    bool ok;
    var busy = false;
    try {
      ok = await widget.recorder.start();
    } on Object {
      ok = false;
      busy = true;
    }
    if (!mounted || _ending) {
      if (ok) await widget.recorder.stop(keep: false);
      return;
    }
    if (!ok) {
      setState(
        () => _refused = busy
            ? 'The microphone is busy: another app or a call has it. Try again in a moment.'
            : 'Taskiem may not use the microphone. Allow it in the phone’s settings.',
      );
      return;
    }
    _clock.start();
    widget.hold?.recording.value = true;
    _cut = widget.recorder.interrupted.listen((_) => unawaited(_end(keep: true)));
    _sub = widget.recorder.level.listen(_heardLevel);
    _tick = Timer.periodic(const Duration(milliseconds: 250), (_) {
      if (!mounted) return;
      if (_clock.elapsed.inSeconds >= voiceMaxSeconds) unawaited(_end(keep: true));
      widget.hold?.progress.value = min(1.0, _clock.elapsed.inMilliseconds / (voiceMaxSeconds * 1000));
      setState(() {});
    });
  }

  void _heardLevel(double v) {
    if (!mounted) return;
    setState(() {
      _levels.add(v);
      if (_levels.length > 64) _levels.removeAt(0);
    });
    widget.hold?.level.value = v;
    if (v > 0.35) {
      _heard = true;
      _quietSince = _clock.elapsed;
    } else if (widget.hold == null && _heard && _clock.elapsed - _quietSince >= voiceQuiet) {
      // Held, a pause is not the end: it ends when let go.
      unawaited(_end(keep: true));
    }
  }

  Future<void> _end({required bool keep}) async {
    if (_ending) return;
    _ending = true;
    _tick?.cancel();
    _clock.stop();
    final secs = min(_clock.elapsed.inSeconds, voiceMaxSeconds);
    await _sub?.cancel();
    await _cut?.cancel();
    Uint8List? bytes;
    try {
      bytes = await widget.recorder.stop(keep: keep);
    } on Object {
      bytes = null;
    }
    widget.recorder.dispose();
    final close = widget.onClose;
    if (close != null) {
      close();
    } else if (mounted) {
      Navigator.of(context).pop();
    }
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
    WidgetsBinding.instance.removeObserver(this);
    widget.hold?.held.removeListener(_heldChanged);
    widget.hold?.cancel.removeListener(_cancelled);
    _tick?.cancel();
    _clock.stop();
    unawaited(_sub?.cancel());
    unawaited(_cut?.cancel());
    if (!_ending) {
      unawaited(widget.recorder.stop(keep: false).then((_) => widget.recorder.dispose(), onError: (_) => widget.recorder.dispose()));
    }
    super.dispose();
  }

  /// Held: a small card just above the microphone (which stays lit over
  /// the dimmed page): what it hears, the clock, and how to send or throw
  /// it away. Nothing in it is pressed: the finger stays on the microphone.
  Widget _held(BuildContext context, LayerLink link, Widget? counter) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final s = _clock.elapsed.inSeconds;
    final width = MediaQuery.sizeOf(context).width - 32;
    return CompositedTransformFollower(
      link: link,
      targetAnchor: Alignment.topCenter,
      followerAnchor: Alignment.bottomCenter,
      offset: const Offset(0, -26),
      child: SizedBox(
        width: width,
        child: Container(
          padding: const EdgeInsets.fromLTRB(18, 14, 18, 14),
          decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(18)),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Semantics(
                      liveRegion: true,
                      child: Text(_refused == null ? 'Listening…' : 'No microphone', style: tkText(size: 18, weight: 600, color: t.text)),
                    ),
                  ),
                  ?counter,
                ],
              ),
              const SizedBox(height: 4),
              Text(_refused ?? 'Say a sale, stock, a payment or a question', style: tkText(size: 14, color: t.muted)),
              if (_refused == null) ...[
                const SizedBox(height: 16),
                Row(
                  children: [
                    Expanded(
                      child: SizedBox(height: 36, child: CustomPaint(painter: VoiceWave(_levels, look.accent))),
                    ),
                    const SizedBox(width: 14),
                    Text(voiceClock(min(s, voiceMaxSeconds)), style: tkText(size: 15, weight: 500, color: t.muted)),
                  ],
                ),
                const SizedBox(height: 12),
                Row(
                  children: [
                    TkIcon('back', size: 16, color: look.icon),
                    const SizedBox(width: 6),
                    Text('Slide left to cancel', style: tkText(size: 13, color: t.muted)),
                    const Spacer(),
                    Text('Let go to send', style: tkText(size: 13, weight: 500, color: look.accent)),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = dark ? (t.brandDark, t.brandDarkText) : (t.brand, TkLook.of(context).ground);
    final s = _clock.elapsed.inSeconds;
    final q = widget.queue;
    // Each counted as what it is: one still on the phone is not "being read".
    final reading = q?.readingCount ?? 0;
    final waiting = q?.waitingCount ?? 0;
    final counter = waiting > 0
        ? VoiceCounter(words: 'Waiting to send ($waiting)', icon: 'b-cloud-off')
        : (reading > 0 ? VoiceCounter(words: '$reading being read', icon: 'b-clock') : null);
    final link = widget.link;
    if (widget.hold != null && link != null) return _held(context, link, counter);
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
              ?counter,
            ],
          ),
          const SizedBox(height: 4),
          Text(_refused ?? widget.question ?? 'Say a sale, stock, a payment or a question', style: tkText(size: 14, color: t.muted)),
          const SizedBox(height: 26),
          Row(
            children: [
              Expanded(
                child: SizedBox(height: 40, child: CustomPaint(painter: VoiceWave(_levels, look.accent))),
              ),
              const SizedBox(width: 14),
              Text(voiceClock(min(s, voiceMaxSeconds)), style: tkText(size: 15, weight: 500, color: t.muted)),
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
class VoiceWave extends CustomPainter {
  VoiceWave(this.levels, this.color);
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
  bool shouldRepaint(VoiceWave old) => true;
}

/// A small grey pill: "2 being read", "Waiting to send (3)"; [onTap]
/// opens what it counts.
class VoiceCounter extends StatelessWidget {
  const VoiceCounter({super.key, required this.words, this.icon = 'b-mic', this.onTap, this.semantics});
  final String words;
  final String icon;
  final VoidCallback? onTap;
  final String? semantics;
  @override
  Widget build(BuildContext context) {
    final pill = _pill(context);
    if (onTap == null) return pill;
    return Semantics(
      button: true,
      label: semantics ?? words,
      excludeSemantics: true,
      onTap: onTap,
      child: TapArea(
        child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: onTap, child: pill),
      ),
    );
  }

  Widget _pill(BuildContext context) {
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
