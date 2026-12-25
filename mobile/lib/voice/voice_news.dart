// What a voice command came to, as a quiet line over the page for a
// moment (docs/spec/voice.md §5 step 4; drawing 3): "Sale recorded: 2 ×
// rice, ₦5,000 · Undo". Never takes the page over; three at most, each
// gone after five seconds; all of them stay in the voice list.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../chat/deliveries_tab.dart' show DeliveryPage;
import '../chat/groups.dart' show askSure;
import '../kit/forms.dart' show errorWords;
import '../kit/look.dart' show TkEyebrow;
import '../kit/mobile.dart' show tkPush;
import '../kit/modal.dart' show showTkToast;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_command.dart' show VoiceCommandPage, voiceUndoBody, voiceUndoWords;
import 'voice_mic.dart' show VoiceCounter;
import 'voice_pay.dart' show openVoicePay;
import 'voice_queue.dart';
import 'voice_riders.dart' show voiceDeliveryOf, voiceSayWrong;

/// What a line's action does (§5 step 4): Undo undoes what it recorded,
/// asked first (POST …/undo); Pay opens the payment; Check, Answer and See
/// open that command's own page (an answered question's shows its answer).
Future<void> voiceNewsAction(BuildContext context, VoiceQueue queue, VoiceNews n, {void Function(String path)? onOpenPath}) async {
  final c = n.command;
  final made = c.j['made_id'];
  if (n.action == 'Pay' && made is String) return openVoicePay(context, queue.auth, c, onOpenPath: onOpenPath);
  // A rider's step (V6, §33): Wrong one? tells the business, asked first;
  // a "delivered" waiting for its photo opens the delivery to take it.
  if (n.action == 'Wrong one?') {
    await voiceSayWrong(context, queue.auth, c);
    return;
  }
  if (n.action == 'Take the photo') {
    final ref = voiceDeliveryOf(c)?.ref ?? '';
    final id = made is String ? made : ref;
    if (id.isNotEmpty) {
      await tkPush<void>(context, DeliveryPage(auth: queue.auth, id: id, askPhoto: true));
      return;
    }
  }
  if (n.action == 'Undo') {
    final kind = c.j['made_kind'] as String?;
    if (!await askSure(context, title: '${voiceUndoWords(kind)}?', body: voiceUndoBody(kind), ok: 'Undo', danger: true, icon: 'undo', cancel: 'Keep it') || !context.mounted) return;
    try {
      final res = await queue.auth.transport.send('POST', '$voiceApi/${c.id}/undo', body: const {});
      if (!context.mounted) return;
      final now = res is Map ? VoiceCommand(res.cast<String, dynamic>()) : null;
      showTkToast(context, now != null && now.line.isNotEmpty ? now.line : 'Undone');
    } on Object catch (e) {
      if (context.mounted) showTkToast(context, errorWords(e), error: true);
    }
    return;
  }
  await tkPush<void>(context, VoiceCommandPage(auth: queue.auth, command: c, onOpenPath: onOpenPath));
}

class VoiceNewsLines extends StatefulWidget {
  const VoiceNewsLines({super.key, required this.queue, required this.onAction, this.onOpen, this.taken, this.stay = const Duration(seconds: 5)});
  final VoiceQueue queue;

  /// "Waiting to send" or "being read" pressed: the Voice list (on its
  /// Waiting to send tab when some wait on the phone).
  final void Function(bool waiting)? onOpen;

  /// Shown another way as it comes (a payment just said opens its sheet,
  /// §38): true, and no line is drawn.
  final bool Function(VoiceNews news)? taken;

  /// Undo, Sort, Pay or See, pressed on a line.
  final void Function(VoiceNews news) onAction;
  final Duration stay;

  @override
  State<VoiceNewsLines> createState() => _VoiceNewsLinesState();
}

class _VoiceNewsLinesState extends State<VoiceNewsLines> {
  final _shown = <VoiceNews>[];
  final _timers = <Timer>[];
  StreamSubscription<VoiceNews>? _sub;

  @override
  void initState() {
    super.initState();
    _sub = widget.queue.news.stream.listen((n) {
      if (!mounted || (widget.taken?.call(n) ?? false)) return;
      setState(() {
        _shown.add(n);
        if (_shown.length > 3) _shown.removeAt(0);
      });
      late final Timer gone;
      gone = Timer(widget.stay, () {
        _timers.remove(gone);
        if (mounted) setState(() => _shown.remove(n));
      });
      _timers.add(gone);
    });
    widget.queue.addListener(_changed);
  }

  void _changed() {
    if (mounted) setState(() {});
  }

  /// A line's action pressed (by touch or by a screen reader): the line
  /// goes, and the action is done.
  void _act(VoiceNews n) {
    setState(() => _shown.remove(n));
    widget.onAction(n);
  }

  @override
  void dispose() {
    unawaited(_sub?.cancel());
    for (final t in _timers) {
      t.cancel();
    }
    widget.queue.removeListener(_changed);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // A dark line in the light, a light one in the dark (as WhatsApp's).
    final look = TkLook.of(context);
    final bg = t.text;
    final ink = look.ground;
    final act = dark ? t.brand : look.lime;
    final reading = widget.queue.readingCount;
    final waiting = widget.queue.waitingCount;
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        for (final n in _shown) ...[
          // The first of several things said in one voice note (§27).
          if (n.command.parts > 1 && n.command.partOf == null)
            Padding(padding: const EdgeInsets.fromLTRB(16, 8, 16, 0), child: TkEyebrow('From one voice note', color: t.muted)),
          Semantics(
            liveRegion: true,
            container: true,
            child: Container(
              margin: const EdgeInsets.fromLTRB(12, 6, 12, 0),
              padding: const EdgeInsets.fromLTRB(14, 4, 6, 4),
              constraints: const BoxConstraints(minHeight: 48),
              decoration: BoxDecoration(
                color: bg,
                borderRadius: BorderRadius.circular(12),
                boxShadow: [BoxShadow(color: t.text.withValues(alpha: 0.2), blurRadius: 10, offset: const Offset(0, 2))],
              ),
              child: Row(
                children: [
                  Expanded(child: Text(n.text, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, color: ink))),
                  if (n.action.isNotEmpty)
                    Semantics(
                      button: true,
                      label: n.action,
                      excludeSemantics: true,
                      onTap: () => _act(n),
                      child: GestureDetector(
                        behavior: HitTestBehavior.opaque,
                        onTap: () => _act(n),
                        child: ConstrainedBox(
                          constraints: const BoxConstraints(minWidth: 48, minHeight: 48),
                          child: Center(
                            child: Padding(
                              padding: const EdgeInsets.symmetric(horizontal: 8),
                              child: Text(n.action, style: tkText(size: 14.5, weight: 600, color: act)),
                            ),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
        ],
        // Still on the phone: "Waiting to send (3)", whatever the network
        // strip says (an upload failing never says the phone is offline).
        if (reading > 0 || waiting > 0)
          Padding(
            padding: const EdgeInsets.only(top: 10, bottom: 4),
            child: VoiceCounter(
              words: waiting > 0 ? 'Waiting to send ($waiting)' : '$reading being read',
              icon: waiting > 0 ? 'b-cloud-off' : 'b-clock',
              semantics: waiting > 0 ? '$waiting voice notes waiting to send. Open them' : '$reading voice notes being read. Open your voice notes',
              onTap: widget.onOpen == null
                  ? null
                  : () {
                      // Tried again at once, as well as opened.
                      if (waiting > 0) unawaited(widget.queue.send());
                      widget.onOpen!(waiting > 0);
                    },
            ),
          ),
      ],
    );
  }
}

/// One quiet line, dark over the page's foot, with its one action (V4
/// drawing 8: "CA2 in: 4 scores, read aloud · Undo"), as the voice lines.
class VoiceQuietLine extends StatelessWidget {
  const VoiceQuietLine({super.key, required this.text, this.action = '', this.onAction});
  final String text;
  final String action;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Semantics(
      liveRegion: true,
      container: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(14, 4, 6, 4),
        constraints: const BoxConstraints(minHeight: 48),
        decoration: BoxDecoration(
          color: t.text,
          borderRadius: BorderRadius.circular(12),
          boxShadow: [BoxShadow(color: t.text.withValues(alpha: 0.2), blurRadius: 10, offset: const Offset(0, 2))],
        ),
        child: Row(
          children: [
            Expanded(child: Text(text, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, color: look.ground))),
            if (action.isNotEmpty && onAction != null)
              Semantics(
                button: true,
                label: action,
                excludeSemantics: true,
                onTap: onAction,
                child: GestureDetector(
                  behavior: HitTestBehavior.opaque,
                  onTap: onAction,
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(minWidth: 48, minHeight: 48),
                    child: Center(
                      child: Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 8),
                        child: Text(action, style: tkText(size: 14.5, weight: 600, color: dark ? t.brand : look.lime)),
                      ),
                    ),
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}
