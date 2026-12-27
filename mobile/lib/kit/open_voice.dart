// Parts the open look's voice pages share (docs/spec/mobile-app-look.md, "The
// open look", "Settings and voice"): the sound's line, drawn when there is no
// sound to read, and words as someone was told or said them.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import 'open.dart';
import '../theme/theme.dart';

/// A voice as a line of bars, the same each time for the same [seed]: a
/// recording's (the part played in [ink], the rest in [rest]), or only to
/// say the page is about what is said. Seen only: what it is, is said beside
/// it.
class TkVoiceWave extends StatelessWidget {
  const TkVoiceWave({super.key, required this.ink, this.rest, this.played = 1, this.seed = 7, this.height = 36});
  final Color ink;
  final Color? rest;

  /// How much of it is played, 0 to 1.
  final double played;
  final int seed;
  final double height;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: SizedBox(height: height, width: double.infinity, child: CustomPaint(painter: _Bars(ink, rest ?? ink, played.clamp(0.0, 1.0), seed))),
  );
}

class _Bars extends CustomPainter {
  _Bars(this.ink, this.rest, this.played, this.seed);
  final Color ink, rest;
  final double played;
  final int seed;

  static const _wide = 3.0, _step = 5.8;

  @override
  void paint(Canvas canvas, Size size) {
    final n = math.max(1, ((size.width + _step - _wide) / _step).floor());
    final random = math.Random(seed);
    for (var i = 0; i < n; i++) {
      // Words come in groups: louder and quieter by turns.
      final swell = 0.35 + 0.65 * (0.5 + 0.5 * math.sin(i * 0.42 + seed)).abs();
      final h = math.max(5.0, size.height * swell * (0.35 + 0.65 * random.nextDouble()));
      canvas.drawRRect(
        RRect.fromRectAndRadius(Rect.fromLTWH(i * _step, (size.height - h) / 2, _wide, h), const Radius.circular(2)),
        Paint()..color = (i + 0.5) / n <= played ? ink : rest,
      );
    }
  }

  @override
  bool shouldRepaint(_Bars old) => old.played != played || old.ink != ink || old.rest != rest || old.seed != seed;
}

/// The brand's green as a rounded panel in a page or a sheet (the wave over
/// the first-time note, a long box while it listens).
class TkGreenPanel extends StatelessWidget {
  const TkGreenPanel({super.key, required this.child, this.radius = 22, this.padding = const EdgeInsets.all(18)});
  final Widget child;
  final double radius;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) => ClipRRect(
    borderRadius: BorderRadius.circular(radius),
    child: TkPine(child: Padding(padding: padding, child: child)),
  );
}

/// Words as they are sent to someone (the notice customers are given): a
/// line in the accent down their side.
class TkToldWords extends StatelessWidget {
  const TkToldWords(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.fromLTRB(14, 2, 0, 2),
    decoration: BoxDecoration(border: Border(left: BorderSide(color: TkLook.of(context).accent, width: 3))),
    child: Text(words, style: tkText(size: 15.5, lineHeight: 1.45, color: TkTheme.tokens(context).text)),
  );
}

/// The green sheet that listens, up from the bottom of the page: its title,
/// how many wait to be sent at its end, a line under, then what it holds.
/// Taller than the screen (large text), it scrolls. [foot] stays under it.
class TkGreenSheet extends StatelessWidget {
  const TkGreenSheet({super.key, required this.title, this.end, required this.line, this.children = const [], this.foot, this.footToEdge = false});
  final String title, line;
  final Widget? end;
  final List<Widget> children;
  final Widget? foot;

  /// The foot keeps its own room from the bottom of the screen.
  final bool footToEdge;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.bottomCenter,
    child: ConstrainedBox(
      constraints: BoxConstraints(maxHeight: MediaQuery.sizeOf(context).height - MediaQuery.paddingOf(context).top - 24),
      child: ClipRRect(
        borderRadius: const BorderRadius.vertical(top: Radius.circular(34)),
        child: TkPine(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.only(top: 12, bottom: 16),
                child: Center(child: Container(width: 40, height: 4, decoration: BoxDecoration(color: TkPine.white.withValues(alpha: 0.3), borderRadius: BorderRadius.circular(2)))),
              ),
              Flexible(
                child: SingleChildScrollView(
                  padding: const EdgeInsets.symmetric(horizontal: 20),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Wrap(
                        alignment: WrapAlignment.spaceBetween,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        spacing: 12,
                        runSpacing: 6,
                        children: [
                          Semantics(liveRegion: true, child: Text(title, style: tkOpenType(title, size: 25, color: TkPine.white))),
                          ?end,
                        ],
                      ),
                      const SizedBox(height: 6),
                      Text(line, style: tkText(size: 15.5, lineHeight: 1.45, color: TkPine.white.withValues(alpha: 0.86))),
                      ...children,
                    ],
                  ),
                ),
              ),
              if (foot != null) Padding(padding: EdgeInsets.fromLTRB(20, 0, 20, footToEdge ? 0 : 20 + MediaQuery.paddingOf(context).bottom), child: foot),
            ],
          ),
        ),
      ),
    ),
  );
}
