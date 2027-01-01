// Typing by voice in long boxes (docs/spec/voice.md §11, §31; drawings
// v5-1 and v5-2). A long box (three lines or more, or a limit of 200
// characters or more) has a microphone in its bottom-right corner while the
// business's voice is on and a speech service is set up (GET
// /v1/voice/settings, read by the voice queue) and the person has not
// turned it off for themselves (Settings › Voice, kept on the phone). A tap
// records, in the box, up to five minutes; Done sends the recording to POST
// /v1/voice/type and the words it answers go in where the cursor was,
// briefly marked, with Take it out. Nothing is kept but the words: the
// recording is thrown away once sent, and nothing is read as an action.
// Chats keep their own microphone for voice notes: their composers never
// type by voice.

import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError, Offline, Transport;
import '../app/prefs.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show TkCallout;
import '../kit/mobile.dart' show TkListRow;
import '../kit/open.dart';
import '../kit/open_voice.dart' show TkGreenPanel;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_mic.dart' show PhoneRecorder, VoiceRecorder, VoiceWave;
import 'voice_queue.dart' show voiceClock;

/// Where typing by voice sends its recordings.
const voiceTypeApi = '/v1/voice/type';

/// The longest one recording may be: five minutes (engine/voice's
/// ceiling), longer than a command's minute.
const voiceTypeMaxSeconds = 300;

/// Whether a box is long enough for the microphone (the founder's rule,
/// §31): three lines or more, or a limit of 200 characters or more.
/// Short boxes (a name, an amount, a phone number) keep only the keyboard.
bool voiceTypeFits({required int lines, int? max}) => lines >= 3 || (max ?? 0) >= 200;

/// What typing by voice needs, for the session signed in: where to send,
/// whether the business's voice allows it, and the person's own choice.
/// The shell attaches it while signed in (main.dart); tests set it.
class VoiceTyping {
  VoiceTyping._();

  /// Voice on for the business and a speech service set up (as the bar's
  /// microphone).
  static final business = ValueNotifier<bool>(false);

  /// The person's own: on until they turn it off (Settings › Voice).
  static final mine = ValueNotifier<bool>(true);

  /// Where the recording goes; null while nobody is signed in.
  static Transport? transport;

  /// The microphone: a test stands in for it.
  static VoiceRecorder Function() recorder = PhoneRecorder.new;

  static Prefs? _prefs;
  static Object? _owner;
  static ValueListenable<bool>? _from;

  /// Whether a long box shows the microphone now.
  static bool get usable => transport != null && business.value && mine.value;

  /// The one box listening or writing now (one at a time): the other
  /// boxes hide their microphones until it is done.
  static final active = ValueNotifier<VoiceTyper?>(null);

  /// Told when [usable] or [active] may have changed.
  static final Listenable changes = Listenable.merge([business, mine, active]);

  static void _copy() => business.value = _from?.value ?? false;

  /// The signed-in shell's session: [voiceOn] says whether its voice is on
  /// and available; [prefs] keeps the person's own choice.
  static void attach(Object owner, {required Transport transport, required ValueListenable<bool> voiceOn, Prefs? prefs}) {
    _from?.removeListener(_copy);
    _owner = owner;
    VoiceTyping.transport = transport;
    _from = voiceOn..addListener(_copy);
    _prefs = prefs;
    mine.value = prefs?.voiceTyping ?? true;
    _copy();
  }

  /// That session is over: no microphone in any box.
  static void detach(Object owner) {
    if (!identical(owner, _owner)) return;
    _from?.removeListener(_copy);
    _from = null;
    _owner = null;
    _prefs = null;
    transport = null;
    business.value = false;
  }

  /// The person's own choice, kept on this phone.
  static Future<void> setMine(bool on) async {
    mine.value = on;
    await _prefs?.setVoiceTyping(on);
  }

  /// For a test: as a session with voice on, or back to nobody.
  @visibleForTesting
  static void debugSet({Transport? transport, bool business = true, bool mine = true, VoiceRecorder Function()? recorder}) {
    _from?.removeListener(_copy);
    _from = null;
    _owner = null;
    _prefs = null;
    VoiceTyping.transport = transport;
    VoiceTyping.business.value = business;
    VoiceTyping.mine.value = mine;
    VoiceTyping.recorder = recorder ?? PhoneRecorder.new;
    VoiceTyping.active.value = null;
  }

  @visibleForTesting
  static void debugReset() => debugSet(business: false);
}

/// The words heard, put in [value] where [at] was (replacing what was
/// chosen), with a space either side where the words beside them need
/// one; and the range they took.
({TextEditingValue value, TextRange range}) voiceInsert(TextEditingValue value, String words, {TextSelection? at}) {
  final text = value.text;
  var sel = at ?? value.selection;
  if (!sel.isValid || sel.start > text.length || sel.end > text.length) sel = TextSelection.collapsed(offset: text.length);
  final before = text.substring(0, sel.start), after = text.substring(sel.end);
  // Spaces trimmed, never a new line or a new paragraph said at the start
  // or the end (VF5 vf-type-newline).
  final said = words.replaceAll(RegExp(r'^[ \t]+|[ \t]+$'), '');
  final lead = before.isNotEmpty && !RegExp(r'\s$').hasMatch(before) && !RegExp(r'^[.,;:!?)\n]').hasMatch(said) ? ' ' : '';
  final tail = after.isNotEmpty && !RegExp(r'^[\s.,;:!?)]').hasMatch(after) && !said.endsWith('\n') ? ' ' : '';
  final start = before.length + lead.length;
  final end = start + said.length;
  return (
    value: TextEditingValue(text: '$before$lead$said$tail$after', selection: TextSelection.collapsed(offset: end)),
    range: TextRange(start: start, end: end),
  );
}

/// The words a failure is said in, under the box.
typedef VoiceTypeProblem = ({String icon, String title, String sub});

/// Whether the recording is whole and only its sending failed (no network,
/// no answer, the server failing), so the same one can be sent again.
bool voiceTypeAgain(Object e) => e is Offline || (e is ApiError && e.status >= 500 && e.status != 503 && e.body['code'] != 'unavailable');

/// The words for what went wrong sending a recording to be typed.
VoiceTypeProblem voiceTypeProblem(Object e) {
  if (e is Offline) {
    return (icon: 'b-cloud-off', title: 'No network', sub: 'What you said is kept here. Try again when you are back online.');
  }
  if (e is ApiError) {
    final code = e.body['code'] ?? e.body['error'];
    final m = e.body['message'];
    // The server's words where it gives them (docs/spec/voice.md §31, A).
    String said(String or) => m is String && m.trim().isNotEmpty ? m : or;
    if (e.status == 409 || code == 'voice_off') return (icon: 'b-mic', title: 'Typing by voice is off', sub: said('Voice is off for the business, and this with it.'));
    if (e.status == 503 || code == 'unavailable') return (icon: 'b-mic', title: 'Typing by voice is not here yet', sub: said('No speech service is set up for the business.'));
    if (e.status == 429 || code == 'over_day' || code == 'over_month') return (icon: 'b-gauge', title: 'Voice used up', sub: said('The business’s voice minutes are used up for now.'));
    if (e.status == 422 || code == 'nothing_heard') return (icon: 'b-mic', title: 'Nothing heard', sub: 'Try again closer to the phone.');
    if (code == 'length_unknown') return (icon: 'b-mic', title: 'Not read', sub: said('How long the recording is could not be read. Try again.'));
    if (code == 'too_long') return (icon: 'b-clock', title: 'Too long', sub: said('Up to five minutes at a time.'));
    if (e.status == 413 || code == 'too_large') return (icon: 'b-clock', title: 'Too big', sub: said('The recording is too big to send. Try a shorter one.'));
    if (e.status == 415 || code == 'not_audio') return (icon: 'b-mic', title: 'Not a recording', sub: said('The phone’s recording could not be read. Try again.'));
    if (e.status == 502 || code == 'no_answer') return (icon: 'b-mic', title: 'Not written down yet', sub: 'What you said is kept here: try again.');
    if (m is String && m.trim().isNotEmpty) return (icon: 'b-alert', title: 'Not typed', sub: m);
  }
  return (icon: 'b-alert', title: 'Not typed', sub: errorWords(e));
}

enum VoiceTypePhase { idle, listening, writing }

/// One box's typing by voice: recording, sending, the words put in, and
/// Take it out. The box draws it ([VoiceTypeMic], [VoiceTypeListening],
/// [VoiceTypeLines]).
class VoiceTyper extends ChangeNotifier with WidgetsBindingObserver {
  VoiceTyper(this._controller) {
    _controller.addListener(_edited);
  }

  TextEditingController _controller;
  set controller(TextEditingController c) {
    if (identical(c, _controller)) return;
    _controller.removeListener(_edited);
    _controller = c..addListener(_edited);
    _text = c.text;
    _typed = null;
    _mark = null;
  }

  VoiceTypePhase _phase = VoiceTypePhase.idle;
  VoiceTypePhase get phase => _phase;

  /// Listening or writing: this is the one box ([VoiceTyping.active]);
  /// idle again, no box is.
  set phase(VoiceTypePhase p) {
    _phase = p;
    final a = VoiceTyping.active;
    if (p != VoiceTypePhase.idle) {
      if (!identical(a.value, this)) a.value = this;
    } else if (identical(a.value, this)) {
      a.value = null;
    }
  }

  final levels = <double>[];

  /// The sending under way (writing), for [settle].
  Future<void>? _finishing;

  /// Quarter seconds recorded: the clock (a test's time moves it too).
  int _quarters = 0;
  Timer? _tick;
  Timer? _markTimer;
  StreamSubscription<double>? _levelSub;
  StreamSubscription<void>? _cut;
  VoiceRecorder? _rec;
  TextSelection? _at;
  bool _disposed = false;
  bool _ending = false;

  /// What went wrong, said under the box until the next try or edit.
  VoiceTypeProblem? problem;

  /// Said, but its sending failed ([voiceTypeAgain]): kept in this box only,
  /// to send [again] or throw away.
  ({Uint8List bytes, int seconds})? _kept;
  bool get kept => _kept != null;

  /// The words last typed by voice, while the box still holds them as
  /// they went in: what Take it out puts back.
  ({TextEditingValue before, String after})? _typed;

  /// The words just put in, marked for a moment.
  TextRange? _mark;
  TextRange? get mark => _mark;

  bool get typed => _typed != null;
  int get seconds => min(_quarters ~/ 4, voiceTypeMaxSeconds);

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  late String _text = _controller.text;

  /// The words changed by hand: Take it out goes (they are the box's own
  /// words now), and so does what went wrong.
  void _edited() {
    if (_controller.text == _text) return;
    _text = _controller.text;
    final t = _typed;
    if (t != null && _text != t.after) {
      _typed = null;
      _mark = null;
    }
    if (_typed == null && _kept == null) problem = null;
    _changed();
  }

  /// The microphone tapped: records, in the box.
  Future<void> start() async {
    if (phase != VoiceTypePhase.idle) return;
    // One box at a time: another box listening finishes, its words in.
    final other = VoiceTyping.active.value;
    if (other != null && !identical(other, this)) unawaited(other.finish());
    problem = null;
    _kept = null;
    _at = _controller.selection;
    final rec = _rec = VoiceTyping.recorder();
    phase = VoiceTypePhase.listening;
    _ending = false;
    levels.clear();
    _changed();
    bool ok;
    var busy = false;
    try {
      ok = await rec.start();
    } on Object {
      ok = false;
      busy = true;
    }
    if (_disposed || _ending || !identical(rec, _rec)) {
      if (ok) await rec.stop(keep: false);
      return;
    }
    if (!ok) {
      rec.dispose();
      _rec = null;
      phase = VoiceTypePhase.idle;
      problem = busy
          ? (icon: 'b-mic', title: 'The microphone is busy', sub: 'Another app or a call has it. Try again in a moment.')
          : (icon: 'b-mic', title: 'No microphone', sub: 'Taskiem may not use the microphone. Allow it in the phone’s settings.');
      _changed();
      return;
    }
    WidgetsBinding.instance.addObserver(this);
    _quarters = 0;
    _cut = rec.interrupted.listen((_) => unawaited(finish()));
    _levelSub = rec.level.listen((v) {
      levels.add(v);
      if (levels.length > 64) levels.removeAt(0);
      _changed();
    });
    _tick = Timer.periodic(const Duration(milliseconds: 250), (_) {
      _quarters++;
      if (_quarters ~/ 4 >= voiceTypeMaxSeconds) unawaited(finish());
      _changed();
    });
  }

  /// The app went to the background (a call came): what was said is typed.
  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.paused || state == AppLifecycleState.hidden) unawaited(finish());
  }

  Future<Uint8List?> _stop({required bool keep}) async {
    _tick?.cancel();
    _tick = null;
    WidgetsBinding.instance.removeObserver(this);
    // Taken at once: the box going away meanwhile (dispose) finds no
    // recording to throw away, and what was said still goes.
    final rec = _rec;
    _rec = null;
    await _levelSub?.cancel();
    await _cut?.cancel();
    _levelSub = null;
    _cut = null;
    if (rec == null) return null;
    Uint8List? bytes;
    try {
      bytes = await rec.stop(keep: keep);
    } on Object {
      bytes = null;
    }
    rec.dispose();
    return bytes;
  }

  /// Before the page saves or moves on (Next): the listening finished and
  /// its words in, or the writing under way done. At once when idle.
  Future<void> settle() async {
    if (phase == VoiceTypePhase.listening && !_ending) await finish();
    await _finishing;
  }

  /// Done (or five minutes, or the phone took the microphone): the
  /// recording is sent and its words typed.
  Future<void> finish() {
    if (phase != VoiceTypePhase.listening || _ending) return _finishing ?? Future<void>.value();
    _ending = true;
    final f = _finishing = _send();
    return f.whenComplete(() {
      if (identical(_finishing, f)) _finishing = null;
    });
  }

  Future<void> _send() async {
    final secs = max(seconds, 1);
    phase = VoiceTypePhase.writing;
    _changed();
    final bytes = await _stop(keep: true);
    final transport = VoiceTyping.transport;
    if (_disposed && (bytes == null || bytes.isEmpty || transport == null)) {
      phase = VoiceTypePhase.idle;
      return;
    }
    if (bytes == null || bytes.isEmpty || transport == null) {
      phase = VoiceTypePhase.idle;
      problem = transport == null ? null : (icon: 'b-mic', title: 'Nothing heard', sub: 'Try again closer to the phone.');
      _changed();
      return;
    }
    await _write(transport, bytes, secs);
  }

  /// The recording kept, sent again: its words go in where the cursor is
  /// now. One box at a time, as [start].
  Future<void> again() async {
    final k = _kept, transport = VoiceTyping.transport;
    if (k == null || transport == null || phase != VoiceTypePhase.idle) return;
    final other = VoiceTyping.active.value;
    if (other != null && !identical(other, this)) unawaited(other.finish());
    _kept = null;
    problem = null;
    _at = _controller.selection;
    phase = VoiceTypePhase.writing;
    _changed();
    final f = _finishing = _write(transport, k.bytes, k.seconds);
    await f.whenComplete(() {
      if (identical(_finishing, f)) _finishing = null;
    });
  }

  /// The recording kept, thrown away.
  void throwAway() {
    _kept = null;
    problem = null;
    _changed();
  }

  /// Sends the recording and puts its words in.
  Future<void> _write(Transport transport, Uint8List bytes, int secs) async {
    try {
      final res = await transport.sendFile(voiceTypeApi, bytes: bytes, type: 'audio/mp4', limit: Duration(seconds: 90 + secs));
      final words = res is Map ? (res['text'] as String? ?? '') : '';
      if (_disposed) {
        // The box went away while its words were being written (Next): they
        // still go in its words, which the page keeps.
        _deliver(words);
        return;
      }
      // The words in before the box is idle again: the box sees them typed
      // as it goes back (the caret after them).
      if (words.trim().isEmpty) {
        problem = (icon: 'b-mic', title: 'Nothing heard', sub: 'Try again closer to the phone.');
      } else {
        _put(words);
      }
      phase = VoiceTypePhase.idle;
    } on Object catch (e) {
      if (_disposed) {
        phase = VoiceTypePhase.idle;
        return;
      }
      phase = VoiceTypePhase.idle;
      problem = voiceTypeProblem(e);
      if (voiceTypeAgain(e)) _kept = (bytes: bytes, seconds: secs);
      // Voice off, or no speech service: no microphone until the settings
      // say otherwise.
      if (e is ApiError && (e.status == 409 || e.status == 503)) VoiceTyping.business.value = false;
    }
    _changed();
  }

  /// The words in where the cursor was, whole, even past the box's limit
  /// (as a paste would be, never cut without asking): the box's count
  /// turns red and its Save waits.
  void _put(String words) {
    final before = _controller.value;
    final r = voiceInsert(before, words, at: _at);
    _controller.value = r.value;
    _typed = (before: before.copyWith(composing: TextRange.empty), after: r.value.text);
    _mark = r.range;
    _markTimer?.cancel();
    _markTimer = Timer(const Duration(seconds: 4), () {
      _mark = null;
      _changed();
    });
  }

  /// The words into the controller after the box went away: the page's
  /// controller keeps them, unless the page is gone too.
  void _deliver(String words) {
    phase = VoiceTypePhase.idle;
    if (words.trim().isEmpty) return;
    try {
      _controller.value = voiceInsert(_controller.value, words, at: _at).value;
    } on Object {
      // The page went away with its box: nothing left to put them in.
    }
  }

  /// Take it out: the box as it was before, while the words are unchanged.
  void takeOut() {
    final t = _typed;
    if (t == null || _controller.text != t.after) return;
    _typed = null;
    _mark = null;
    _controller.value = t.before;
    _changed();
  }

  /// Cancel while it listens: nothing sent, nothing kept.
  Future<void> cancel() async {
    if (phase != VoiceTypePhase.listening) return;
    _ending = true;
    phase = VoiceTypePhase.idle;
    _changed();
    await _stop(keep: false);
  }

  @override
  void dispose() {
    _disposed = true;
    _controller.removeListener(_edited);
    // Listening: nothing kept (below); writing: its words still go in.
    // (After the frame: the other boxes draw their microphones again.)
    if (phase == VoiceTypePhase.listening) {
      _phase = VoiceTypePhase.idle;
      scheduleMicrotask(() {
        if (identical(VoiceTyping.active.value, this)) VoiceTyping.active.value = null;
      });
    }
    _markTimer?.cancel();
    _tick?.cancel();
    final rec = _rec;
    _rec = null;
    if (rec != null) {
      // Left while listening: nothing sent, nothing kept.
      WidgetsBinding.instance.removeObserver(this);
      unawaited(_levelSub?.cancel());
      unawaited(_cut?.cancel());
      unawaited(rec.stop(keep: false).then((_) => rec.dispose(), onError: (Object _) => rec.dispose()));
    }
    super.dispose();
  }
}

/// The microphone in the box's corner: a soft grey circle; in the open look
/// the icon alone, in the accent.
class VoiceTypeMic extends StatelessWidget {
  const VoiceTypeMic({super.key, required this.onTap});
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    // The box is one node to a screen reader: the microphone is its action
    // (VoiceTypeBoxSemantics), not a second button inside it.
    return ExcludeSemantics(
      child: TapArea(
        child: GestureDetector(
          key: const ValueKey('voice-type-mic'),
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Container(
            width: 34,
            height: 34,
            decoration: TkOpen.on(context) ? null : BoxDecoration(color: look.soft, shape: BoxShape.circle),
            child: Center(child: TkIcon('b-mic', size: TkOpen.on(context) ? 23 : 18, color: TkOpen.on(context) ? look.accent : look.icon)),
          ),
        ),
      ),
    );
  }
}

/// The box while it listens (drawing 2): what it does, the sound, the time
/// out of five minutes, and Done; then "Writing it down…".
class VoiceTypeListening extends StatelessWidget {
  const VoiceTypeListening({super.key, required this.typer, required this.size});
  final VoiceTyper typer;
  final double size;

  /// Throws away what was said (the web's Cancel). The box's own action to
  /// a screen reader, as Done.
  Widget _cancel(Color ink) => ExcludeSemantics(
    child: TapArea(
      child: GestureDetector(
        key: const ValueKey('voice-type-cancel'),
        behavior: HitTestBehavior.opaque,
        onTap: () => unawaited(typer.cancel()),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: Text('Cancel', style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: ink)),
        ),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = dark ? (t.brandDark, t.brandDarkText) : (t.brand, look.ground);
    final writing = typer.phase == VoiceTypePhase.writing;
    // The open look: a green panel under the box, whose words stay in sight.
    if (TkOpen.on(context)) {
      return TkGreenPanel(
        padding: const EdgeInsets.fromLTRB(18, 14, 14, 16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Expanded(
                  child: SizedBox(height: 40, child: Padding(padding: const EdgeInsets.symmetric(vertical: 3), child: CustomPaint(painter: VoiceWave(List.of(typer.levels), tkLookOpenPine.limeInk, quiet: TkPine.white.withValues(alpha: 0.28))))),
                ),
                const SizedBox(width: 14),
                Text(voiceClock(typer.seconds), style: tkText(size: 15, color: TkPine.soft).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                const SizedBox(width: 14),
                if (!writing)
                  ExcludeSemantics(
                    child: TapArea(
                      child: GestureDetector(
                        key: const ValueKey('voice-type-done'),
                        behavior: HitTestBehavior.opaque,
                        onTap: () => unawaited(typer.finish()),
                        child: Container(
                          constraints: const BoxConstraints(minHeight: 40),
                          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 9),
                          decoration: BoxDecoration(color: tkLookOpenPine.limeInk, borderRadius: BorderRadius.circular(999)),
                          child: Text('Done', style: tkText(size: 15.5, weight: 650, lineHeight: 1.35, color: TkTheme.tokens(context).brandDarkText)),
                        ),
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 11),
            Row(
              children: [
                Expanded(
                  child: Semantics(
                    liveRegion: true,
                    child: Text(writing ? 'Writing it down…' : 'Listening… the words go in when you finish.', style: tkText(size: 15, lineHeight: 1.4, color: TkPine.white.withValues(alpha: 0.9))),
                  ),
                ),
                if (!writing) _cancel(TkPine.white),
              ],
            ),
          ],
        ),
      );
    }
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          liveRegion: true,
          child: Text(
            writing ? 'Writing it down…' : 'Listening… the words go in when you finish.',
            style: tkText(size: size, lineHeight: 1.5, color: t.muted),
          ),
        ),
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 10),
          child: Container(height: 1, color: look.line),
        ),
        Row(
          children: [
            Container(
              width: 8,
              height: 8,
              decoration: BoxDecoration(color: writing ? look.line : t.danger, shape: BoxShape.circle),
            ),
            const SizedBox(width: 10),
            Expanded(
              child: SizedBox(height: 24, child: CustomPaint(painter: VoiceWave(List.of(typer.levels), look.accent))),
            ),
            const SizedBox(width: 10),
            Text('${voiceClock(typer.seconds)} / ${voiceClock(voiceTypeMaxSeconds)}', style: tkText(size: 13.5, color: t.muted)),
            const SizedBox(width: 10),
            if (!writing) _cancel(t.muted),
            if (!writing)
              ExcludeSemantics(
                child: TapArea(
                  child: GestureDetector(
                    key: const ValueKey('voice-type-done'),
                    behavior: HitTestBehavior.opaque,
                    onTap: () => unawaited(typer.finish()),
                    child: Container(
                      height: 36,
                      padding: const EdgeInsets.symmetric(horizontal: 14),
                      decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          TkIcon('b-check', size: 16, stroke: 2.2, color: ink),
                          const SizedBox(width: 6),
                          Text('Done', style: tkText(size: 14.5, weight: 600, color: ink)),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

/// Under the box: how (focused and empty), listening's promise, Typed by
/// voice · Take it out, over the limit in red, and what went wrong.
class VoiceTypeLines extends StatelessWidget {
  const VoiceTypeLines({super.key, required this.typer, required this.how, this.over = 0});
  final VoiceTyper? typer;

  /// Says how, under an empty box with the caret in it (drawing 1).
  final bool how;

  /// How many characters over the box's limit.
  final int over;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final v = typer;
    final open = TkOpen.on(context);
    Widget quiet(String words) => Padding(
      padding: EdgeInsets.only(top: open ? 10 : 8),
      child: Text(words, textAlign: open ? TextAlign.start : TextAlign.center, style: tkText(size: open ? 14.5 : 13, lineHeight: open ? 1.4 : 1.35, color: t.muted)),
    );
    final problem = v?.problem;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (over > 0)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text('$over over: shorten it to save, as you would a typed one.', style: tkText(size: 13, lineHeight: 1.35, color: t.danger)),
          ),
        if (v != null && v.phase == VoiceTypePhase.listening) quiet('Up to five minutes. Nothing is kept but the words.')
        else if (problem != null && open)
          Semantics(
            liveRegion: true,
            child: Transform.translate(
              offset: const Offset(-4, 0),
              child: TkListRow(title: problem.title, titleLines: 3, sub: problem.sub, subLines: 5, icon: problem.icon, iconColor: look.orangeInk, under: const SizedBox.shrink(), underGap: 0),
            ),
          )
        else if (problem != null)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: TkCallout(
              leading: TkIcon(problem.icon, size: 18, color: look.icon),
              title: problem.title,
              sub: problem.sub,
              subLines: 3,
              color: look.soft,
            ),
          )
        else if (how && v != null && !v.typed)
          quiet('Tap the microphone and say it. “Full stop”, “comma” and “new line” are made the marks: pause after “new line”.'),
        // Its sending failed: the same recording sent again, or thrown away.
        if (v != null && v.kept && v.phase == VoiceTypePhase.idle)
          ExcludeSemantics(
            child: Row(
              children: [
                if (open) TkInWords(label: 'Try again', size: 15.5, room: const EdgeInsets.fromLTRB(0, 11, 16, 11), onTap: () => unawaited(v.again())) else TkTextButton(label: 'Try again', onTap: () => unawaited(v.again())),
                const Spacer(),
                if (open) TkInWords(label: 'Throw it away', size: 15.5, room: const EdgeInsets.fromLTRB(12, 11, 0, 11), onTap: v.throwAway) else TkTextButton(label: 'Throw it away', onTap: v.throwAway),
              ],
            ),
          ),
        if (v != null && v.typed && v.phase == VoiceTypePhase.idle)
          Row(
            children: [
              Expanded(child: Text('Typed by voice', style: tkText(size: open ? 14.5 : 13, color: t.muted))),
              // The box's own action to a screen reader (one node with it).
              ExcludeSemantics(
                child: open ? TkInWords(label: 'Take it out', size: 15.5, room: const EdgeInsets.fromLTRB(12, 11, 0, 11), onTap: v.takeOut) : TkTextButton(label: 'Take it out', onTap: v.takeOut),
              ),
            ],
          ),
      ],
    );
  }
}

/// Paints the words just typed by voice, softly, behind them.
class VoiceTypeMarks extends CustomPainter {
  VoiceTypeMarks(this.rects, this.color);
  final List<Rect> rects;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()..color = color;
    for (final r in rects) {
      canvas.drawRRect(RRect.fromRectAndRadius(r.inflate(1), const Radius.circular(3)), p);
    }
  }

  @override
  bool shouldRepaint(VoiceTypeMarks old) => !listEquals(old.rects, rects) || old.color != color;
}
