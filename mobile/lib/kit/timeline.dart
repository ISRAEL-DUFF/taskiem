// What happened, in order (docs/spec/mobile-app-look.md, "The open look",
// "Money owed and sales"): a dot for each step down a line, filled once
// done, its title and time beside it, its words, its document's facts and
// the way to open it, no box round them. With it, the bar of a sale's
// stages (Ordered, Invoiced, Paid; half filled when part paid), which an
// order's card in a chat draws too.

import 'package:flutter/widgets.dart';

import '../chat/words.dart' show naira;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'look.dart' show tkTabular;
import 'open.dart' show TkInWords, TkOpen;

/// One step on a [TkTimeline]: whether it is done (its dot filled), its
/// title and time, and what shows under them.
typedef TkTimelineStep = ({bool done, String title, String time, List<Widget> body});

/// Steps down a line: a dot each, the title and its time at the line's end
/// (under it with large text), then the step's body.
class TkTimeline extends StatelessWidget {
  const TkTimeline({super.key, required this.steps});
  final List<TkTimelineStep> steps;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final large = MediaQuery.textScalerOf(context).scale(10) >= 14;
    // The dot is centred on the title's first line.
    final mid = MediaQuery.textScalerOf(context).scale(16.5) * 1.3 / 2;
    final title = tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text);
    final when = tkText(size: 14, lineHeight: 1.3, color: t.muted);
    Widget line() => ColoredBox(color: look.line, child: const SizedBox(width: 2));
    Widget step(int i) {
      final s = steps[i];
      final last = i == steps.length - 1;
      return Stack(
        children: [
          if (i > 0) Positioned(left: 11, top: 0, height: mid - 6, child: line()),
          if (!last) Positioned(left: 11, top: mid + 6, bottom: 0, child: line()),
          Positioned(
            left: 6,
            top: mid - 6,
            child: Container(
              width: 12,
              height: 12,
              decoration: BoxDecoration(shape: BoxShape.circle, color: s.done ? look.on : null, border: Border.all(color: look.on, width: 2.5)),
            ),
          ),
          Padding(
            padding: EdgeInsets.fromLTRB(38, 0, 4, last ? 4 : 28),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Semantics(
                  header: true,
                  label: s.time.isEmpty ? s.title : '${s.title}, ${s.time}',
                  excludeSemantics: true,
                  child: large
                      ? Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [Text(s.title, style: title), if (s.time.isNotEmpty) Text(s.time, style: when)],
                        )
                      : Row(
                          crossAxisAlignment: CrossAxisAlignment.baseline,
                          textBaseline: TextBaseline.alphabetic,
                          children: [
                            Expanded(child: Text(s.title, style: title)),
                            if (s.time.isNotEmpty) ...[const SizedBox(width: 12), Text(s.time, maxLines: 1, softWrap: false, style: when)],
                          ],
                        ),
                ),
                ...s.body,
              ],
            ),
          ),
        ],
      );
    }

    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [for (var i = 0; i < steps.length; i++) step(i)]);
  }
}

/// A step's words under its title: grey, whole.
class TkStepWords extends StatelessWidget {
  const TkStepWords(this.words, {super.key, this.color});
  final String words;

  /// A state with something to do (Not sent yet): its colour; else grey.
  final Color? color;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 1),
    child: Text(words, style: tkText(size: 14, weight: color == null ? 400 : 600, lineHeight: 1.4, color: color ?? TkTheme.tokens(context).muted)),
  );
}

/// One stage of a [TkStageBar]: its word under it, and how full it is (1,
/// a half, or none); [faint] for a stage the sale skipped (No order).
typedef TkBarStage = ({String label, double fill, bool faint});

/// A sale's stages as one bar in parts (Ordered, Invoiced, Paid), each
/// filled green as far as it went, the words under them; one label to a
/// screen reader ([label]). [now] is the stage it is at, its word bold
/// (an order's steps on its card); [size] the words' size. Where a word
/// would not fit under its part (many steps, or large text), the words go
/// in one line under the bar instead.
class TkStageBar extends StatelessWidget {
  const TkStageBar({super.key, required this.stages, required this.label, this.now, this.size = 12.5});
  final List<TkBarStage> stages;
  final String label;
  final int? now;
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // The open look (a sale's page): thicker, and each word under the start
    // of its part.
    final open = TkOpen.on(context);
    final ink = open ? look.on : look.limeInk;
    Widget part(TkBarStage s) => ClipRRect(
      borderRadius: BorderRadius.circular(open ? 4 : 3),
      child: SizedBox(
        height: open ? 8 : 6,
        child: Stack(
          fit: StackFit.expand,
          children: [
            ColoredBox(color: look.line),
            if (s.fill > 0)
              FractionallySizedBox(
                alignment: Alignment.centerLeft,
                widthFactor: s.fill.clamp(0.0, 1.0),
                child: ColoredBox(color: s.faint ? ink.withValues(alpha: 0.35) : ink),
              ),
          ],
        ),
      ),
    );
    final n = stages.length;
    TextStyle word(int i) => open ? tkText(size: 13.5, weight: 500, lineHeight: 1.35, color: i >= 0 && stages[i].fill > 0 && !stages[i].faint ? t.text : t.muted) : i == now ? tkText(size: size, weight: 700, color: t.text) : tkText(size: size, color: t.muted);
    final scaler = MediaQuery.textScalerOf(context);
    return Semantics(
      label: label,
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(children: [for (var i = 0; i < n; i++) ...[if (i > 0) SizedBox(width: open ? 5 : 4), Expanded(child: part(stages[i]))]]),
          SizedBox(height: open ? 8 : 5),
          LayoutBuilder(
            builder: (context, box) {
              // A word longer than its part would break inside itself.
              final slot = box.maxWidth / n - (open ? 7 : 0);
              bool fits(int i) => stages[i].label.split(' ').every((w) {
                final p = TextPainter(text: TextSpan(text: w, style: word(i)), textDirection: TextDirection.ltr, textScaler: scaler, maxLines: 1)..layout();
                final ok = p.width <= slot;
                p.dispose();
                return ok;
              });
              // With large text the words would break inside a word: one
              // line of them under the bar instead.
              if (scaler.scale(10) > 15 || !List.generate(n, fits).every((x) => x)) {
                return Text.rich(
                  TextSpan(children: [for (var i = 0; i < n; i++) ...[if (i > 0) TextSpan(text: ' · ', style: word(-1)), TextSpan(text: stages[i].label, style: word(i))]]),
                  style: word(-1),
                );
              }
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (var i = 0; i < n; i++)
                    Expanded(
                      child: Padding(
                        // Never touching the next one's words.
                        padding: EdgeInsets.only(right: open && i < n - 1 ? 7 : 0),
                        child: Text(
                          stages[i].label,
                          textAlign: i == 0 || open ? TextAlign.left : (i == n - 1 ? TextAlign.right : TextAlign.center),
                          style: word(i),
                        ),
                      ),
                    ),
                ],
              );
            },
          ),
        ],
      ),
    );
  }
}

/// A step's document: its number and its rows (a line and its amount, always
/// whole), then "View order" in words, which opens it. [voided]: marked
/// "Voided" in red, its figures struck.
class TkStepDoc extends StatelessWidget {
  const TkStepDoc({super.key, required this.rows, this.head, this.open, this.onOpen, this.voided = false, this.semantics});
  final List<({String label, int amountKobo})> rows;

  /// The document's own row over its figures: what it is and its number
  /// ("Their invoice  INV-0001").
  final ({String label, String value})? head;

  /// "View order", "View receipt"; none when it cannot be opened.
  final String? open;
  final VoidCallback? onOpen;
  final bool voided;

  /// What a screen reader hears for the open link ("View receipt
  /// RCT-2026-0042").
  final String? semantics;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final large = MediaQuery.textScalerOf(context).scale(10) >= 14;
    final what = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    final figure = tkText(size: 15, weight: 550, lineHeight: 1.4, color: voided ? t.muted : t.text).copyWith(
      fontFeatures: tkTabular,
      decoration: voided ? TextDecoration.lineThrough : null,
      decorationColor: t.muted,
    );
    return Padding(
      padding: const EdgeInsets.only(top: 7),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (voided) Text('Voided', style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: TkLook.of(context).redInk)),
          for (final r in [if (head != null) (label: head!.label, value: head!.value), for (final r in rows) (label: r.label, value: naira(r.amountKobo))])
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 3),
              child: MergeSemantics(
                // With large text, the figure under its words, whole.
                child: large
                    ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [Text(r.label, style: what), Text(r.value, style: figure)])
                    : Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: Text(r.label, style: what)),
                          const SizedBox(width: 12),
                          Text(r.value, maxLines: 1, softWrap: false, style: figure),
                        ],
                      ),
              ),
            ),
          if (open != null)
            Align(alignment: Alignment.centerLeft, child: TkInWords(label: open!, size: 15, flush: true, room: const EdgeInsets.fromLTRB(0, 9, 14, 10), semantics: semantics, onTap: onOpen)),
        ],
      ),
    );
  }
}
