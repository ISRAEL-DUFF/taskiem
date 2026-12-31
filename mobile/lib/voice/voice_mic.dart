// The microphone in the middle of the bottom bar, its menu, and the sheet
// that listens (docs/spec/voice.md §5, §8; drawings 1 to 4). A tap opens
// the microphone's menu (Talk, To sort, Notes, Recordings, Settings); Talk
// opens the sheet and records; Done, a tap of the tick, or two seconds of
// quiet once something was said ends it, and the recording goes to the
// queue at once: the microphone is free again straight away. Holding the
// microphone records while held (menu or not) and ends when let go. Cancel throws it away. A call,
// another app taking the sound, or the app going to the background ends
// it too, keeping what was said. The first time, a short note says what
// voice does and what is kept. With 200 recordings waiting to be sent, the
// microphone asks to connect first. It listens on a green sheet in the
// open look (docs/spec/mobile-app-look.md, "Settings and voice").

import 'dart:async';
import 'dart:math';
import 'dart:typed_data';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:path_provider/path_provider.dart';
import 'package:record/record.dart';

import '../app/now_playing.dart';
import '../app/prefs.dart';
import '../chat/pick_problem.dart' show openPhoneSettings;
import '../kit/icon.dart';
import '../kit/arc_menu.dart';
import '../kit/kit.dart' show TkAppLook;
import '../kit/mobile.dart' show TkListRow, TkPanel, tkPush;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, tkOnLine;
import '../kit/open_school.dart' show TkHearingButton;
import '../kit/open_settings.dart' show TkMiddleWords;
import '../kit/open_voice.dart';
import '../kit/sheet.dart' show TkCta;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_list.dart' show VoiceListPage, VoiceTab, voiceOpenList;
import 'voice_queue.dart';
import 'voice_settings.dart' show VoiceSettingsPage;

/// The pill over the microphone's menu.
const voiceMenuHint = 'Hold the mic to talk';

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
    await NowPlaying.pause();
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

/// The round microphone in the bar's middle (§8): it records only while
/// held, so a pocket or a passing thumb never starts one. A tap opens its
/// menu (the founder's drawing, 9 December 2026; `showTkArcMenu`): the page
/// dims, the microphone turns into an × and five round buttons spring out
/// above it, "Hold the mic to talk" over them: Talk (the sheet that records
/// until Done, for a screen reader too, as holding is hard there), To sort
/// (with its count), Notes, Recordings and Settings. A tap of the ×, the
/// dim or the back button closes it. Held, menu or not, it records at once:
/// it grows with the website's spring and a lime ring comes round it (the
/// channel switch on the website's first page); recording, the ring fills
/// with the minute and the button breathes with the voice. Let go: sent.
/// Slid left: thrown away.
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

  final _link = LayerLink();

  /// The menu, while open.
  TkArcMenu? _menu;

  /// Set while the microphone is held.
  VoiceHold? _hold;

  @override
  void dispose() {
    final menu = _menu;
    _menu = null;
    menu?.close(now: true);
    _press.dispose();
    _hold?.held.value = false;
    super.dispose();
  }

  bool get _still => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

  /// Whether it may record now: past 200 waiting, connect first (§13);
  /// the first time, the short note.
  Future<bool> _ready({required bool holding}) async {
    if (widget.queue.noBusiness) {
      // Signing in or switching: not recorded until the business is known.
      showTkToast(context, 'Still connecting to your business: try again in a moment', error: true);
      return false;
    }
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

  /// Talk: the sheet that records until Done.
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
      micUp: _micUp(),
      face: (context) => _face(context, hold),
    );
    _release(hold);
  }

  /// How far the microphone's middle is from the bottom of the screen: the
  /// words of the held sheet sit either side of it.
  double? _micUp() {
    final box = context.findRenderObject();
    if (box is! RenderBox || !box.hasSize) return null;
    return MediaQuery.sizeOf(context).height - box.localToGlobal(box.size.center(Offset.zero)).dy;
  }

  void _release(VoiceHold hold) {
    if (identical(_hold, hold)) _hold = null;
    if (mounted) unawaited(_press.reverse());
    // After the frame that takes the card away: it still listens until then.
    WidgetsBinding.instance.addPostFrameCallback((_) => hold.dispose());
    WidgetsBinding.instance.scheduleFrame();
  }

  /// A tap: the menu opens, or closes when open.
  void _toggleMenu() {
    final open = _menu;
    if (open != null) {
      open.close();
      return;
    }
    final q = widget.queue;
    final sort = q.toSort;
    late final TkArcMenu menu;
    menu = showTkArcMenu(
      context,
      link: _link,
      label: 'Voice menu',
      hint: voiceMenuHint,
      anchor: (context, open) => _face(context, _hold, open: open),
      onClosed: () {
        q.micInUse--;
        if (mounted && identical(_menu, menu)) setState(() => _menu = null);
      },
      items: [
        TkArcItem(label: 'Talk', icon: 'b-talk', onTap: () => unawaited(_openSheet())),
        TkArcItem(label: 'To sort', icon: 'b-to-sort', count: sort, countWords: '$sort to sort', onTap: () => _list(VoiceTab.toSort)),
        TkArcItem(label: 'Notes', icon: 'b-note', onTap: () => _list(VoiceTab.notes)),
        TkArcItem(label: 'Recordings', icon: 'b-wave', onTap: () => _list(VoiceTab.all)),
        TkArcItem(label: 'Settings', icon: 'b-gear', onTap: () => unawaited(tkPush<void>(context, VoiceSettingsPage(auth: q.auth)))),
      ],
    );
    q.micInUse++;
    setState(() => _menu = menu);
  }

  /// The Voice list on [tab], as Today's Voice row opens it.
  void _list(VoiceTab tab) {
    final open = voiceOpenList;
    if (open != null) return open(tab);
    unawaited(tkPush<void>(context, VoiceListPage(queue: widget.queue, tab: tab)));
  }

  void _letGo() {
    final h = _hold;
    if (h != null && h.held.value) h.held.value = false;
    if (h == null && mounted) unawaited(_press.reverse());
  }

  Widget _face(BuildContext context, VoiceHold? hold, {Animation<double>? open}) => AnimatedBuilder(
    animation: Listenable.merge([_grow, ?hold?.level, ?hold?.progress, ?hold?.recording, ?open]),
    builder: (context, _) => VoiceMicFace(
      grow: _grow.value,
      level: hold?.level.value ?? 0,
      progress: hold?.progress.value ?? 0,
      recording: hold?.recording.value ?? false,
      open: open?.value ?? 0,
      still: _still,
    ),
  );

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: 'Voice',
      hint: 'Tap for the menu, hold to talk',
      expanded: _menu != null,
      excludeSemantics: true,
      onTap: _toggleMenu,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: (_) => _still ? _press.value = 1 : unawaited(_press.forward()),
        onTapCancel: () {
          if (_hold == null) unawaited(_press.reverse());
        },
        onTap: () {
          unawaited(_press.reverse());
          _toggleMenu();
        },
        onLongPressStart: (_) {
          // Menu or not, a hold records at once.
          _menu?.close(now: true);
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
              // The menu and the held card follow the microphone's place.
              child: CompositedTransformTarget(link: _link, child: _face(context, _hold)),
            ),
          ),
        ),
      ),
    );
  }
}

/// The microphone's face: pine with a lime microphone, and lime while held
/// over the green sheet (always lime in the dark), 56 round. [grow] 0 at
/// rest to 1 held: it grows with the spring and a ring comes round inside
/// its edge, lime on pine, as the website's channel switch; [progress]
/// fills the ring clockwise from the top (the minute used); [level], while
/// [recording], is a soft halo that breathes with the voice; [open] (0 to
/// 1, its menu opening) turns the microphone into an ×, turning a quarter
/// as one fades out and the other in ([still]: only the fade).
class VoiceMicFace extends StatelessWidget {
  const VoiceMicFace({super.key, this.grow = 0, this.level = 0, this.progress = 0, this.recording = false, this.open = 0, this.still = false});
  final double grow;
  final double level;
  final double progress;
  final bool recording;
  final double open;
  final bool still;

  /// The glyph: the microphone, or on its way to the × as [open] grows.
  Widget _glyph(Color ink) {
    final mic = TkIcon('b-mic', size: 26, stroke: 2, color: ink);
    if (open <= 0) return mic;
    final x = TkIcon('b-x', size: 24, stroke: 2.4, color: ink);
    Widget turned(Widget g, double turn, double shown) => Opacity(
      opacity: shown.clamp(0.0, 1.0),
      child: still ? g : Transform.rotate(angle: turn, child: Transform.scale(scale: 1 - 0.4 * (1 - shown), child: g)),
    );
    return Stack(
      alignment: Alignment.center,
      children: [
        if (open < 1) turned(mic, open * pi / 2, 1 - open),
        turned(x, -(1 - open) * pi / 2, open),
      ],
    );
  }

  static const size = 56.0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // Pine with a lime microphone in the light (the founder, 27 December
    // 2026), as the chats' own round button; lime in the dark. Held, it
    // turns to lime as it grows: the sheet under it is green.
    final rest = TkTheme.of(context).mode == TkMode.dark ? 1.0 : grow.clamp(0.0, 1.0);
    final bg = Color.lerp(t.brand, t.brandDark, rest)!, ink = Color.lerp(t.brandDark, t.brandDarkText, rest)!, ring = Color.lerp(t.brandDark, t.brand, rest)!;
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
              decoration: BoxDecoration(shape: BoxShape.circle, color: (recording ? tkLookOpenPine.limeInk : look.chipOn).withValues(alpha: (recording ? 0.2 : 1) * grow.clamp(0.0, 1.0))),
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
                  child: Center(child: _glyph(ink)),
                ),
              ),
            ),
          ],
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
      pageBuilder: (context, _, _) => TkAppLook(child: TkOpen(child: Builder(builder: builder))),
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

/// The first-time note (drawing 4): true to start talking. [holding]: it
/// came up from a hold of the microphone, which it ended; the next hold
/// records ("Got it").
Future<bool?> showVoiceIntro(BuildContext context, {bool holding = false}) => _panel<bool>(context, (context) {
  final look = TkLook.of(context);
  const title = 'I’m listening';
  return Align(
    alignment: Alignment.bottomCenter,
    child: Container(
      constraints: BoxConstraints(maxHeight: MediaQuery.sizeOf(context).height - MediaQuery.paddingOf(context).top - 10),
      decoration: BoxDecoration(color: look.card, borderRadius: const BorderRadius.vertical(top: Radius.circular(34))),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 12),
            child: Center(child: Container(width: 40, height: 4, decoration: BoxDecoration(color: look.line, borderRadius: BorderRadius.circular(2)))),
          ),
          Flexible(
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(16, 4, 16, 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  tkOnLine(TkGreenPanel(radius: 26, padding: const EdgeInsets.symmetric(horizontal: 32, vertical: 22), child: TkVoiceWave(ink: tkLookOpenPine.limeInk, seed: 4, height: 56))),
                  const SizedBox(height: 20),
                  tkOnLine(Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 27, color: TkTheme.tokens(context).text)))),
                  const SizedBox(height: 6),
                  const TkQuiet('Tell me your sales, stock and payments, or anything you want to remember, and keep going. I record what I can, keep your notes, and ask you when I’m not sure.'),
                  const SizedBox(height: 6),
                  TkPanel(
                    inset: 56,
                    children: [
                      for (final (icon, what, how) in const [
                        ('b-mic', 'Hold while you talk', 'Let go to send. Slide left to throw it away.'),
                        ('b-note', 'Say “note”, or just say it', 'What isn’t a sale or a payment, I keep as a note for you.'),
                        ('b-refund', 'Most of it can be undone', 'Not a school payment.'),
                        ('b-check', 'Paying and messages wait', 'Until you tap. But a customer you say paid you may get their receipt at once.'),
                        ('b-clock', 'Kept to play back', 'For your business’s keeping time; you can delete it.'),
                        ('b-lock', 'Put in words outside Taskiem', 'Your recording is sent to a speech service for it.'),
                      ])
                        TkListRow(title: what, titleLines: 2, sub: how, subLines: 3, icon: icon, under: const SizedBox.shrink(), underGap: 0),
                    ],
                  ),
                ],
              ),
            ),
          ),
          Padding(
            padding: EdgeInsets.fromLTRB(20, 8, 20, 12 + MediaQuery.paddingOf(context).bottom),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkCta(label: holding ? 'Got it' : 'Start talking', onTap: () => Navigator.of(context).pop(true)),
                const SizedBox(height: 4),
                TkMiddleWords('Not now', onTap: () => Navigator.of(context).pop(false)),
              ],
            ),
          ),
        ],
      ),
    ),
  );
});

/// Opens the listening sheet and records one command. [hold]: the
/// microphone is held; let go, the recording ends and goes; slid away, it
/// is thrown away.
///
/// Held, it is laid over the app rather than pushed as a page: a page
/// pushed would take the finger away (the navigator cancels the pointers
/// on the screen as a page comes), and the hold would end at once. The
/// page dims, the microphone ([face], at [link]) stays lit over the green
/// sheet that says what it hears; nothing in it takes the finger.
Future<void> showListening(
  BuildContext context, {
  required VoiceQueue queue,
  required String where,
  required VoiceRecorder recorder,
  VoiceHold? hold,
  LayerLink? link,
  double? micUp,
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
          TkAppLook(child: TkOpen(child: _Listening(queue: queue, where: where, recorder: recorder, hold: hold, micUp: micUp, onClose: close))),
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
  const _Listening({this.queue, this.where = '', required this.recorder, this.question, this.onKept, this.hold, this.micUp, this.onClose});
  final VoiceQueue? queue;
  final String where;
  final VoiceRecorder recorder;
  final VoiceHold? hold;
  final double? micUp;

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

  /// The phone does not let Taskiem use it: its settings are offered.
  bool _blocked = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    widget.queue?.micInUse++;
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
        () => (_blocked = !busy, _refused = busy
            ? 'The microphone is busy: another app or a call has it. Try again in a moment.'
            : 'Taskiem may not use the microphone. Allow it in the phone’s settings.'),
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
      // Another page opened over it (a link, a shortcut): what was said is
      // kept, and the recording never runs on under that page (VF6).
      if (ModalRoute.of(context)?.isCurrent == false) unawaited(_end(keep: true));
      widget.hold?.progress.value = min(1.0, _clock.elapsed.inMilliseconds / (voiceMaxSeconds * 1000));
      setState(() {});
    });
  }

  void _heardLevel(double v) {
    if (!mounted) return;
    setState(() {
      _levels.add(v);
      if (_levels.length > 90) _levels.removeAt(0);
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
    final since = Stopwatch()..start();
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
      // Its own sheet only, never the page someone opened over it (VF6
      // vf-phone-talk-pop).
      final route = ModalRoute.of(context);
      if (route == null || route.isCurrent) {
        Navigator.of(context).pop();
      } else if (route.isActive) {
        Navigator.of(context).removeRoute(route);
      }
    }
    // Nothing was said: not a command, nothing kept (§14).
    if (keep && bytes != null && bytes.isNotEmpty && (_heard || secs >= 1)) {
      final kept = widget.onKept;
      if (kept != null) {
        kept(bytes, max(secs, 1));
      } else {
        unawaited(widget.queue?.add(bytes, where: widget.where, seconds: max(secs, 1), since: since.elapsed));
      }
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.queue?.micInUse--;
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

  @override
  Widget build(BuildContext context) {
    final q = widget.queue;
    // Each counted as what it is: one still on the phone is not "being read".
    final reading = q?.readingCount ?? 0;
    final waiting = q?.waitingCount ?? 0;
    final count = waiting > 0
        ? _Count('Waiting to send ($waiting)', 'b-cloud-off', waits: true)
        : (reading > 0 ? _Count('$reading being read', 'b-clock') : null);
    final held = widget.hold != null;
    final refused = _refused;
    final secs = voiceClock(min(_clock.elapsed.inSeconds, voiceMaxSeconds));
    final sheet = TkGreenSheet(
      title: refused == null ? 'Listening…' : (_blocked ? 'No microphone' : 'Not listening'),
      end: count,
      line: refused ?? widget.question ?? 'Say a sale, stock, a payment or a question',
      footToEdge: held,
      foot: held
          ? _HeldFoot(listening: refused == null, micUp: widget.micUp)
          : Padding(
              padding: const EdgeInsets.only(top: 24),
              child: refused != null
                  ? _Buttons(
                      quiet: _blocked ? TkHearingButton('Done', semantics: 'Done, nothing recorded', bare: true, onTap: () => unawaited(_end(keep: false))) : null,
                      main: _blocked
                          ? TkHearingButton('Open settings', semantics: 'Open the phone’s settings', filled: true, onTap: () => unawaited(openPhoneSettings()))
                          : TkHearingButton('Done', semantics: 'Done, nothing recorded', filled: true, onTap: () => unawaited(_end(keep: false))),
                    )
                  : Column(
                      mainAxisSize: MainAxisSize.min,
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        _Buttons(
                          quiet: TkHearingButton('Cancel', semantics: 'Cancel, keep nothing', bare: true, onTap: () => unawaited(_end(keep: false))),
                          main: TkHearingButton('Done', filled: true, onTap: () => unawaited(_end(keep: true))),
                        ),
                        const SizedBox(height: 14),
                        Text('Stops by itself when you stop talking', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: TkPine.soft)),
                      ],
                    ),
            ),
      children: [
        if (refused == null) ...[
          const SizedBox(height: 24),
          SizedBox(height: 86, child: CustomPaint(painter: VoiceWave(_levels, tkLookOpenPine.limeInk, quiet: TkPine.white.withValues(alpha: 0.28)))),
          const SizedBox(height: 18),
          FittedBox(fit: BoxFit.scaleDown, child: Text(secs, style: tkOpenFigure(size: 46, color: TkPine.white).copyWith(fontFeatures: const [FontFeature.tabularFigures()]))),
        ],
      ],
    );
    if (held) return sheet;
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) unawaited(_end(keep: false));
      },
      child: sheet,
    );
  }
}

/// The way out in words beside the filled button; with large text under it.
class _Buttons extends StatelessWidget {
  const _Buttons({required this.quiet, required this.main});
  final Widget? quiet;
  final Widget main;

  @override
  Widget build(BuildContext context) {
    final q = quiet;
    if (q == null || MediaQuery.textScalerOf(context).scale(10) > 14) {
      return Column(crossAxisAlignment: CrossAxisAlignment.stretch, mainAxisSize: MainAxisSize.min, children: [main, ?q]);
    }
    return Row(children: [Expanded(flex: 10, child: q), const SizedBox(width: 12), Expanded(flex: 17, child: main)]);
  }
}

/// How to throw it away and how to send it, either side of the microphone
/// that is held (which stays lit between them).
class _HeldFoot extends StatelessWidget {
  const _HeldFoot({required this.listening, this.micUp});
  final bool listening;

  /// The microphone's middle, from the bottom of the screen.
  final double? micUp;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.35, color: TkPine.white.withValues(alpha: 0.86));
    // Beside the microphone there is only so much room: larger text grows
    // here only as far as it fits.
    return MediaQuery.withClampedTextScaling(
      maxScaleFactor: 1.3,
      child: Padding(
      // Around the microphone's middle, whatever bar it sits in.
      padding: EdgeInsets.only(top: 34, bottom: max(0, (micUp ?? 52 + MediaQuery.paddingOf(context).bottom) - 32)),
      child: ConstrainedBox(
        constraints: const BoxConstraints(minHeight: 64),
        child: !listening
            ? null
            : Row(
                children: [
                  Expanded(
                    child: Row(
                      children: [
                        TkIcon('back', size: 19, color: TkPine.soft),
                        const SizedBox(width: 6),
                        Flexible(child: Text('Slide left to cancel', style: small)),
                      ],
                    ),
                  ),
                  const SizedBox(width: 104),
                  Expanded(child: Text('Let go to send', textAlign: TextAlign.end, style: small.copyWith(color: tkLookOpenPine.limeInk).merge(tkStandOut()))),
                ],
              ),
      ),
      ),
    );
  }
}

/// How many wait to be sent (amber) or are being read, on the green.
class _Count extends StatelessWidget {
  const _Count(this.words, this.icon, {this.waits = false});
  final String words, icon;
  final bool waits;

  @override
  Widget build(BuildContext context) {
    final ink = waits ? TkPine.late : TkPine.soft;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        TkIcon(icon, size: 18, color: ink),
        const SizedBox(width: 7),
        Flexible(child: Text(words, style: tkText(size: 15, weight: 600, color: ink))),
      ],
    );
  }
}

/// The sound's line: one bar a reading, newest on the right.
class VoiceWave extends CustomPainter {
  VoiceWave(this.levels, this.color, {this.quiet});
  final List<double> levels;
  final Color color;

  /// Where nothing is heard yet; [color] when none is given.
  final Color? quiet;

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
      canvas.drawRRect(RRect.fromLTRBR(x, (size.height - h) / 2, x + w, (size.height + h) / 2, const Radius.circular(2)), k < 0 && quiet != null ? (Paint()..color = quiet!) : p);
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
