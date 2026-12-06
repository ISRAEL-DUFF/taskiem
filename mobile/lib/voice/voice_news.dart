// What a voice command came to, as a quiet line over the page for a
// moment (docs/spec/voice.md §5 step 4; drawing 3): "Sale recorded: 2 ×
// rice, ₦5,000 · Undo". Never takes the page over; three at most, each
// gone after five seconds; all of them stay in the voice list.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_mic.dart' show VoiceCounter;
import 'voice_queue.dart';

class VoiceNewsLines extends StatefulWidget {
  const VoiceNewsLines({super.key, required this.queue, required this.onAction, this.stay = const Duration(seconds: 5)});
  final VoiceQueue queue;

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
      if (!mounted) return;
      setState(() {
        _shown.add(n);
        if (_shown.length > 3) _shown.removeAt(0);
      });
      _timers.add(Timer(widget.stay, () {
        if (mounted) setState(() => _shown.remove(n));
      }));
    });
    widget.queue.addListener(_changed);
  }

  void _changed() {
    if (mounted) setState(() {});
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
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
              child: Align(
                alignment: Alignment.centerLeft,
                child: Text('From one voice note', style: tkText(size: 12.5, weight: 500, color: t.muted)),
              ),
            ),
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
                      onTap: () => widget.onAction(n),
                      child: GestureDetector(
                        behavior: HitTestBehavior.opaque,
                        onTap: () {
                          setState(() => _shown.remove(n));
                          widget.onAction(n);
                        },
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
        if (reading > 0 || waiting > 0)
          Padding(
            padding: const EdgeInsets.only(top: 10, bottom: 4),
            child: VoiceCounter(
              words: waiting > 0 && widget.queue.auth.transport.offline.value
                  ? 'Waiting to send ($waiting)'
                  : '${reading + waiting} being read',
              icon: waiting > 0 && widget.queue.auth.transport.offline.value ? 'b-cloud-off' : 'b-clock',
            ),
          ),
      ],
    );
  }
}
