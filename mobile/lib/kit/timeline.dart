// What happened, in order (docs/spec/mobile-app-look.md, "Sales between
// two parties"): a rail of round grey icons, each step's title and time
// beside its icon, its words and its document under them. A done step's
// icon is on a soft green round. With it, the parts a sale's page shows:
// the bar of its stages (Ordered, Invoiced, Paid; half filled when part
// paid), the chips of an order's progress with their times, and the
// bordered box of a document (its rows, then View …).

import 'package:flutter/widgets.dart';

import '../chat/words.dart' show naira;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart' show TkPress;
import 'look.dart' show tkTabular;
import 'tap_area.dart';

/// One step on a [TkTimeline]: its icon (a `b-…` name), whether it is done
/// (its round soft green), its title and time, and what shows under them.
typedef TkTimelineStep = ({String icon, bool done, String title, String time, List<Widget> body});

/// Steps down a rail: a 40 px round icon each, a line joining them, the
/// title (16) and its time (13, grey) beside it, then the step's body.
class TkTimeline extends StatelessWidget {
  const TkTimeline({super.key, required this.steps});
  final List<TkTimelineStep> steps;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final large = MediaQuery.textScalerOf(context).scale(10) > 15;
    Widget step(int i) {
      final s = steps[i];
      final last = i == steps.length - 1;
      final (bg, ink) = s.done ? (look.lime.withValues(alpha: 0.18), look.limeInk) : (look.soft, look.icon);
      return IntrinsicHeight(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ExcludeSemantics(
              child: SizedBox(
                width: 40,
                child: Column(
                  children: [
                    Container(
                      width: 40,
                      height: 40,
                      alignment: Alignment.center,
                      decoration: BoxDecoration(color: bg, shape: BoxShape.circle),
                      child: TkIcon(s.icon, size: 19, stroke: 1.9, color: ink),
                    ),
                    if (!last) Expanded(child: Container(width: 2, margin: const EdgeInsets.symmetric(vertical: 4), color: look.line)),
                  ],
                ),
              ),
            ),
            const SizedBox(width: 12),
            Expanded(
              child: Padding(
                padding: EdgeInsets.only(top: 2, bottom: last ? 4 : 18),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Semantics(
                      header: true,
                      label: s.time.isEmpty ? s.title : '${s.title}, ${s.time}',
                      excludeSemantics: true,
                      // With large text, the time under the title: beside
                      // it, the title would break letter by letter.
                      child: large
                          ? Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(s.title, style: tkText(size: 16, weight: 600, lineHeight: 1.3, color: t.text)),
                                if (s.time.isNotEmpty) Text(s.time, style: tkText(size: 13, lineHeight: 1.3, color: t.muted)),
                              ],
                            )
                          : Row(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Expanded(child: Text(s.title, style: tkText(size: 16, weight: 600, lineHeight: 1.3, color: t.text))),
                                if (s.time.isNotEmpty) ...[
                                  const SizedBox(width: 8),
                                  Padding(
                                    padding: const EdgeInsets.only(top: 2),
                                    child: Text(s.time, maxLines: 1, softWrap: false, style: tkText(size: 13, lineHeight: 1.3, color: t.muted)),
                                  ),
                                ],
                              ],
                            ),
                    ),
                    ...s.body,
                  ],
                ),
              ),
            ),
          ],
        ),
      );
    }

    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [for (var i = 0; i < steps.length; i++) step(i)]);
  }
}

/// A step's words under its title: 13.5, grey, whole.
class TkStepWords extends StatelessWidget {
  const TkStepWords(this.words, {super.key, this.color});
  final String words;

  /// A state with something to do (Not sent yet): its colour; else grey.
  final Color? color;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 2),
    child: Text(words, style: tkText(size: 13.5, weight: color == null ? 400 : 600, lineHeight: 1.4, color: color ?? TkTheme.tokens(context).muted)),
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
    Widget part(TkBarStage s) => ClipRRect(
      borderRadius: BorderRadius.circular(3),
      child: SizedBox(
        height: 6,
        child: Stack(
          fit: StackFit.expand,
          children: [
            ColoredBox(color: look.line),
            if (s.fill > 0)
              FractionallySizedBox(
                alignment: Alignment.centerLeft,
                widthFactor: s.fill.clamp(0.0, 1.0),
                child: ColoredBox(color: s.faint ? look.limeInk.withValues(alpha: 0.35) : look.limeInk),
              ),
          ],
        ),
      ),
    );
    final n = stages.length;
    TextStyle word(int i) => i == now ? tkText(size: size, weight: 700, color: t.text) : tkText(size: size, color: t.muted);
    final scaler = MediaQuery.textScalerOf(context);
    return Semantics(
      label: label,
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(children: [for (var i = 0; i < n; i++) ...[if (i > 0) const SizedBox(width: 4), Expanded(child: part(stages[i]))]]),
          const SizedBox(height: 5),
          LayoutBuilder(
            builder: (context, box) {
              // A word longer than its part would break inside itself.
              final slot = box.maxWidth / n;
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
                      child: Text(
                        stages[i].label,
                        textAlign: i == 0 ? TextAlign.left : (i == n - 1 ? TextAlign.right : TextAlign.center),
                        style: word(i),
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

/// An order's progress as small pills (Placed, Accepted 21:10, On the way
/// 21:20, Delivered 21:28): those it reached soft green, the rest grey.
typedef TkProgressChip = ({String words, bool on});

class TkProgressChips extends StatelessWidget {
  const TkProgressChips({super.key, required this.chips});
  final List<TkProgressChip> chips;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Wrap(
        spacing: 4,
        runSpacing: 4,
        children: [
          for (final c in chips)
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
              decoration: BoxDecoration(color: c.on ? look.lime.withValues(alpha: 0.18) : look.soft, borderRadius: BorderRadius.circular(999)),
              child: Text(c.words, style: tkText(size: 12.5, weight: 500, lineHeight: 1.35, color: c.on ? look.limeInk : t.muted)),
            ),
        ],
      ),
    );
  }
}

/// A document in a step, in a box with a hairline round it: its rows (a
/// line and its amount, always whole), then "View order" in the accent,
/// which opens it. [voided]: marked "Voided" in red, its figures struck.
class TkDocBox extends StatelessWidget {
  const TkDocBox({super.key, required this.rows, this.head, this.open, this.onOpen, this.voided = false, this.semantics});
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
    final look = TkLook.of(context);
    final large = MediaQuery.textScalerOf(context).scale(10) > 15;
    final figure = tkText(size: 13.5, weight: 600, lineHeight: 1.4, color: voided ? t.muted : t.text).copyWith(
      fontFeatures: tkTabular,
      decoration: voided ? TextDecoration.lineThrough : null,
      decorationColor: t.muted,
    );
    return Container(
      margin: const EdgeInsets.only(top: 8),
      padding: EdgeInsets.fromLTRB(12, 8, 12, open == null ? 8 : 0),
      decoration: BoxDecoration(border: Border.all(color: look.line), borderRadius: BorderRadius.circular(12)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (voided)
            Padding(
              padding: const EdgeInsets.only(bottom: 2),
              child: Text('Voided', style: tkText(size: 12.5, weight: 600, color: look.redInk)),
            ),
          for (final r in [if (head != null) (label: head!.label, value: head!.value), for (final r in rows) (label: r.label, value: naira(r.amountKobo))])
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 2),
              child: MergeSemantics(
                // With large text, the figure under its words, whole.
                child: large
                    ? Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(r.label, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
                          Text(r.value, style: figure),
                        ],
                      )
                    : Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: Text(r.label, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted))),
                          const SizedBox(width: 10),
                          Text(r.value, maxLines: 1, softWrap: false, style: figure),
                        ],
                      ),
              ),
            ),
          if (open != null) ...[
            if (rows.isNotEmpty || head != null || voided) Padding(padding: const EdgeInsets.only(top: 6), child: Container(height: 1, color: look.line)),
            TapArea(
              child: Semantics(
                button: true,
                enabled: onOpen != null,
                label: semantics ?? open,
                onTap: onOpen,
                excludeSemantics: true,
                child: TkPress(
                  onTap: onOpen,
                  child: Container(
                    constraints: const BoxConstraints(minHeight: 44),
                    alignment: Alignment.centerLeft,
                    child: Row(
                      children: [
                        Expanded(child: Text(open!, style: tkText(size: 14.5, weight: 600, color: look.accent))),
                        TkIcon('chevron', size: 18, color: look.accent),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
