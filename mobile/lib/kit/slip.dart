// Paper slips (docs/spec/mobile-app-look.md, "Paper slips"; drawn 25
// December 2026): Taskiem's money cards as the paper they stand for. A
// payment slip joined to its invoice at a dashed seam, a torn receipt with
// dotted lines, a debt book's page, a sticky note, a stamp, a red pen's
// ring. No filled button: a slip's answers are green words at its foot.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkPress;
import 'motion.dart';
import 'tap_area.dart';

/// The room at a slip's sides.
const _side = 17.0;

/// How much larger the person's text is, up to [most].
double _textScale(BuildContext context, double most) => (MediaQuery.textScalerOf(context).scale(100) / 100).clamp(1.0, most);

/// A slip's place in the conversation: at Taskiem's side, as wide as a
/// slip is (wider for large text), named to a screen reader.
class TkSlipFrame extends StatelessWidget {
  const TkSlipFrame({super.key, this.label, this.width = 304, required this.child});
  final String? label;
  final double width;
  final Widget child;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: Container(
      constraints: BoxConstraints(maxWidth: width * _textScale(context, 1.5)),
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: label == null ? child : Semantics(container: true, explicitChildNodes: true, label: label, child: child),
    ),
  );
}

/// What a slip shows can change where it lies (answered, saved): its height
/// follows, smoothly.
class TkSlipGrow extends StatelessWidget {
  const TkSlipGrow({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => tkStill(context)
      ? child
      : AnimatedSize(duration: const Duration(milliseconds: 260), curve: Tk.ease, alignment: Alignment.topCenter, clipBehavior: Clip.none, child: child);
}

/// A slip of paper: [child], and under a dashed seam with a hole at each
/// side, [under]. [joined] puts a round on the seam: "?" while it is asked,
/// a tick once the two belong together. [torn] is a till receipt's foot,
/// [pile] a slip on others, [holes] an edge that waits for its other half.
class TkSlip extends StatelessWidget {
  const TkSlip({super.key, required this.child, this.under, this.joined, this.torn = false, this.pile = false, this.holes = false, this.answers = false, this.top = 14});
  final Widget child;
  final Widget? under;
  final bool? joined;
  final bool torn, pile, holes;

  /// It ends with answers, whose own room is enough under them.
  final bool answers;

  /// The room over it: less where it is one line with an answer.
  final double top;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final two = under != null;
    final foot = joined == null ? 13.0 : 21.0;
    return Padding(
      padding: EdgeInsets.only(bottom: pile ? 8 : 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          CustomPaint(
            painter: _Paper(look.paper, dark: dark, torn: torn, pile: pile, below: two || holes),
            child: Padding(padding: EdgeInsets.fromLTRB(_side, top, _side, torn ? 11 : (answers ? 2 : (two || holes ? foot : 13))), child: child),
          ),
          if (two)
            Stack(
              clipBehavior: Clip.none,
              children: [
                CustomPaint(
                  painter: _Paper(look.paper, dark: dark, above: true, seam: look.seam),
                  child: Padding(padding: EdgeInsets.fromLTRB(_side, joined == null ? 13 : 22, _side, 3), child: SizedBox(width: double.infinity, child: under)),
                ),
                if (joined != null)
                  Positioned(
                    top: -16,
                    left: 0,
                    right: 0,
                    child: Center(child: _Link(joined: joined!)),
                  ),
              ],
            ),
        ],
      ),
    );
  }
}

/// The round on a seam: "?", then the tick, popping in as the two join.
class _Link extends StatelessWidget {
  const _Link({required this.joined});
  final bool joined;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final round = Container(
      key: ValueKey(joined),
      width: 32,
      height: 32,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: joined ? look.linked : look.link,
        border: joined ? null : Border.all(color: look.seam, width: 1.5),
      ),
      child: joined
          ? TkIcon('b-check', size: 18, stroke: 2.6, color: look.linkedInk)
          : Text('?', textScaler: TextScaler.noScaling, style: tkText(size: 15, weight: 680, lineHeight: 1.2, color: TkTheme.tokens(context).muted)),
    );
    return ExcludeSemantics(
      child: tkStill(context)
          ? round
          : AnimatedSwitcher(
              duration: const Duration(milliseconds: 420),
              reverseDuration: const Duration(milliseconds: 120),
              switchInCurve: Tk.springBounce,
              transitionBuilder: (child, a) => ScaleTransition(scale: a, child: child),
              child: round,
            ),
    );
  }
}

/// The paper itself, with its soft shadow (none in the dark).
class _Paper extends CustomPainter {
  const _Paper(this.color, {required this.dark, this.torn = false, this.pile = false, this.above = false, this.below = false, this.seam});
  final Color color;
  final bool dark, torn, pile;

  /// A seam over it, and under it.
  final bool above, below;
  final Color? seam;

  static const _hole = 8.0, _round = 14.0, _tooth = 7.0;

  Path _path(Size s) {
    final w = s.width, h = s.height;
    final p = Path();
    if (above) {
      p.moveTo(0, _hole);
      p.arcToPoint(const Offset(_hole, 0), radius: const Radius.circular(_hole), clockwise: false);
      p.lineTo(w - _hole, 0);
      p.arcToPoint(Offset(w, _hole), radius: const Radius.circular(_hole), clockwise: false);
    } else {
      final r = torn ? 3.0 : _round;
      p.moveTo(0, r);
      p.arcToPoint(Offset(r, 0), radius: Radius.circular(r));
      p.lineTo(w - r, 0);
      p.arcToPoint(Offset(w, r), radius: Radius.circular(r));
    }
    if (torn) {
      final n = math.max(1, (w / (_tooth * 2)).round()), step = w / n;
      p.lineTo(w, h - _tooth);
      for (var i = 0; i < n; i++) {
        p.lineTo(w - step * (i + 0.5), h);
        p.lineTo(w - step * (i + 1), h - _tooth);
      }
    } else if (below) {
      p.lineTo(w, h - _hole);
      p.arcToPoint(Offset(w - _hole, h), radius: const Radius.circular(_hole), clockwise: false);
      p.lineTo(_hole, h);
      p.arcToPoint(Offset(0, h - _hole), radius: const Radius.circular(_hole), clockwise: false);
    } else {
      p.lineTo(w, h - _round);
      p.arcToPoint(Offset(w - _round, h), radius: const Radius.circular(_round));
      p.lineTo(_round, h);
      p.arcToPoint(Offset(0, h - _round), radius: const Radius.circular(_round));
    }
    return p..close();
  }

  void _lay(Canvas canvas, Path p, Color color) {
    if (!dark) {
      for (final s in _shadows) {
        canvas.drawPath(p.shift(s.offset), s.toPaint());
      }
    }
    canvas.drawPath(p, Paint()..color = color);
  }

  static const _shadows = [
    BoxShadow(color: Color(0x12283C30), offset: Offset(0, 5), blurRadius: 10),
    BoxShadow(color: Color(0x1C283C30), offset: Offset(0, 1), blurRadius: 1.5),
  ];

  @override
  void paint(Canvas canvas, Size size) {
    if (pile) {
      // The slip under it: a little in at the sides, its foot showing.
      final under = Path()..addRRect(RRect.fromRectAndRadius(Rect.fromLTRB(9, 20, size.width - 9, size.height + 8), const Radius.circular(_round)));
      _lay(canvas, under, Color.lerp(color, const Color(0xFF3E5046), dark ? 0.55 : 0.05)!);
      canvas.drawPath(_path(size).shift(const Offset(0, 1.5)), Paint()..color = dark ? const Color(0x99000000) : const Color(0x33283C30)..maskFilter = const MaskFilter.blur(BlurStyle.normal, 1.6));
    }
    if (above) {
      // Its shadow never on the half over it.
      canvas.save();
      canvas.clipRect(Rect.fromLTRB(-30, 0, size.width + 30, size.height + 40));
      _lay(canvas, _path(size), color);
      canvas.restore();
      final line = Paint()
        ..color = seam ?? color
        ..strokeWidth = 1.5
        ..strokeCap = StrokeCap.round;
      const from = 15.0;
      final to = size.width - 15;
      for (var x = from; x < to; x += 7) {
        canvas.drawLine(Offset(x, 0), Offset(math.min(x + 3.5, to), 0), line);
      }
    } else {
      _lay(canvas, _path(size), color);
      // The two halves meet with no line of the wallpaper between them.
      if (below) canvas.drawRect(Rect.fromLTRB(_hole, size.height - 1, size.width - _hole, size.height + 0.5), Paint()..color = color);
    }
  }

  @override
  bool shouldRepaint(_Paper old) => old.color != color || old.dark != dark || old.torn != torn || old.pile != pile || old.above != above || old.below != below || old.seam != seam;
}

/// A slip's top: a quiet [label], the [figure], a quiet [line]; at its end
/// a stamp or a word. Money is never cut: it shrinks to fit.
class TkSlipHead extends StatelessWidget {
  const TkSlipHead({super.key, this.label = '', required this.figure, this.line = '', this.end, this.struck = false, this.title = false});
  final String label, figure, line;
  final Widget? end;

  /// Undone: the figure crossed out.
  final bool struck;

  /// Words in the figure's place (a leak's title): smaller, and wrapped.
  final bool title;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (label.isNotEmpty) Text(label, style: quiet),
        if (!title)
          FittedBox(
            fit: BoxFit.scaleDown,
            alignment: Alignment.centerLeft,
            child: Text(
              figure,
              maxLines: 1,
              softWrap: false,
              style: tkText(size: 22, weight: 700, lineHeight: 1.25, letterSpacing: -0.45, color: struck ? t.muted : t.text, decoration: struck ? TextDecoration.lineThrough : null),
            ),
          ),
      ],
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (end == null) words else Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: words), const SizedBox(width: 10), end!]),
        // Words have the slip's whole width, under a stamp too.
        if (title)
          Padding(
            padding: const EdgeInsets.only(top: 1),
            child: Text(figure, style: tkText(size: 16.5, weight: 640, lineHeight: 1.3, color: t.text)),
          ),
        if (line.isNotEmpty) Text(line, style: quiet),
      ],
    );
  }
}

/// A receipt's line: what, dots, how much. Words too long for one line go
/// one over the other.
class TkSlipLine extends StatelessWidget {
  const TkSlipLine(this.label, this.value, {super.key, this.count = '', this.quiet = false, this.ink, this.ringed = false, this.ringNow = true});
  final String label, value;

  /// A small grey number after the words ("Invoices paid 14").
  final String count;
  final bool quiet;
  final Color? ink;

  /// Ringed in red pen (a fee over what was agreed); [ringNow] draws the
  /// ring as it is first seen.
  final bool ringed, ringNow;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = tkText(size: quiet ? 13.5 : 14.8, lineHeight: 1.32, color: quiet ? t.muted : t.text);
    final b = tkText(size: quiet ? 13.5 : 14.8, weight: quiet ? 500 : 620, lineHeight: 1.32, color: ink ?? (quiet ? t.muted : t.text)).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);
    final words = TextSpan(style: a, text: label, children: [if (count.isNotEmpty) TextSpan(text: ' $count', style: a.copyWith(fontSize: 13, color: t.muted))]);
    final scaler = MediaQuery.textScalerOf(context);
    double wide(InlineSpan s) {
      final p = TextPainter(text: s, textDirection: TextDirection.ltr, textScaler: scaler)..layout();
      final w = p.width;
      p.dispose();
      return w;
    }

    Widget amount = Text(value, textAlign: TextAlign.right, style: b);
    if (ringed) amount = _PenRing(now: ringNow, child: amount);
    return Padding(
      padding: EdgeInsets.symmetric(vertical: ringed ? 5.5 : 4),
      child: LayoutBuilder(
        builder: (context, box) {
          final fits = wide(words) + wide(TextSpan(text: value, style: b)) + 28 <= box.maxWidth;
          if (!fits) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text.rich(words),
                Align(alignment: Alignment.centerRight, child: amount),
              ],
            );
          }
          return Row(
            children: [
              Text.rich(words),
              Expanded(
                child: Padding(
                  padding: EdgeInsets.only(left: 6, right: ringed ? 14 : 6),
                  child: CustomPaint(painter: _Dots(TkPaperLook.of(context).dots), size: Size(double.infinity, scaler.scale(18))),
                ),
              ),
              amount,
            ],
          );
        },
      ),
    );
  }
}

class _Dots extends CustomPainter {
  const _Dots(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()..color = color;
    // From the end, so the last dot of every line is under the one over it.
    for (var x = size.width - 1; x > 0; x -= 4) {
      canvas.drawCircle(Offset(x, size.height - 4.5), 0.7, p);
    }
  }

  @override
  bool shouldRepaint(_Dots old) => old.color != color;
}

/// The red pen's ring round a figure, drawn as it is first seen.
class _PenRing extends StatelessWidget {
  const _PenRing({required this.child, required this.now});
  final Widget child;
  final bool now;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: now && !tkStill(context) ? 0 : 1, end: 1),
    duration: const Duration(milliseconds: 700),
    curve: const Interval(0.3, 1, curve: Curves.easeInOut),
    builder: (_, at, child) => CustomPaint(foregroundPainter: _Ring(TkPaperLook.of(context).bad, at), child: child),
    child: child,
  );
}

class _Ring extends CustomPainter {
  const _Ring(this.color, this.at);
  final Color color;
  final double at;

  @override
  void paint(Canvas canvas, Size size) {
    if (at <= 0) return;
    // As the pen went, in a box of 90 by 40, laid round the figure.
    final pen = Path()
      ..moveTo(70, 7)
      ..cubicTo(46, 0, 12, 4, 7, 18)
      ..cubicTo(2, 32, 31, 38, 55, 35)
      ..cubicTo(79, 32, 87, 19, 79, 11)
      ..cubicTo(71, 3, 50, 3, 38, 6);
    final w = size.width + 32, h = size.height + 17;
    final path = pen.transform((Matrix4.translationValues(-16, -8, 0)..scaleByDouble(w / 90, h / 40, 1, 1)).storage);
    final line = Paint()
      ..color = color
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2
      ..strokeCap = StrokeCap.round;
    for (final m in path.computeMetrics()) {
      canvas.drawPath(m.extractPath(0, m.length * at), line);
    }
  }

  @override
  bool shouldRepaint(_Ring old) => old.at != at || old.color != color;
}

/// A rule across a receipt.
class TkSlipRule extends StatelessWidget {
  const TkSlipRule({super.key});

  @override
  Widget build(BuildContext context) => Container(height: 1.2, margin: const EdgeInsets.symmetric(vertical: 7), color: TkPaperLook.of(context).rule);
}

/// A quiet line on a slip.
class TkSlipSmall extends StatelessWidget {
  const TkSlipSmall(this.words, {super.key, this.ink});
  final String words;
  final Color? ink;

  @override
  Widget build(BuildContext context) => Text(words, style: tkText(size: 13.5, lineHeight: 1.4, color: ink ?? TkTheme.tokens(context).muted));
}

enum TkStampTone { good, warn, bad }

/// A rubber stamp, a little askew: Paid, Saved, Overdue. [lands]: it has
/// just been stamped, and comes down on the paper.
class TkStamp extends StatelessWidget {
  const TkStamp(this.words, {super.key, this.tone = TkStampTone.good, this.lands = false});
  final String words;
  final TkStampTone tone;
  final bool lands;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final ink = switch (tone) { TkStampTone.good => look.good, TkStampTone.warn => look.warn, TkStampTone.bad => look.bad };
    final stamp = Padding(
      padding: const EdgeInsets.only(top: 5),
      child: Transform.rotate(
        angle: -9 * math.pi / 180,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
          decoration: BoxDecoration(border: Border.all(color: ink, width: 2), borderRadius: BorderRadius.circular(7)),
          child: Text(words, maxLines: 1, textScaler: TextScaler.linear(_textScale(context, 1.2)), style: tkText(size: words.length > 7 ? 14 : 16.5, weight: 680, lineHeight: 1.15, color: ink)),
        ),
      ),
    );
    return lands ? TkIn(duration: const Duration(milliseconds: 340), curve: Tk.springBounce, scale: 1.7, fadeBy: 0.4, child: stamp) : stamp;
  }
}

/// One answer at a slip's foot.
typedef TkSlipAnswer = ({String label, String? said, VoidCallback? onTap, bool quiet, String? icon});

/// An answer: green words, or grey for the one that only puts it off
/// ([quiet]). [said] is the words in full to a screen reader.
TkSlipAnswer slipAnswer(String label, VoidCallback? onTap, {String? said, bool quiet = false, String? icon}) => (label: label, said: said, onTap: onTap, quiet: quiet, icon: icon);

/// A slip's answers, in words at its two ends (one alone: in the middle
/// when [centre], else at the end). [named] is the slip they are for.
class TkSlipAnswers extends StatelessWidget {
  const TkSlipAnswers(this.answers, {super.key, this.named = '', this.centre = false});
  final List<TkSlipAnswer> answers;
  final String named;
  final bool centre;

  @override
  Widget build(BuildContext context) => SizedBox(
    width: double.infinity,
    child: Wrap(
      alignment: centre ? WrapAlignment.center : (answers.length == 1 ? WrapAlignment.end : WrapAlignment.spaceBetween),
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: 18,
      children: [for (final a in answers) TkSlipWord(a, named: named)],
    ),
  );
}

/// Four answers, two and two, each pair at the slip's two ends.
class TkSlipPairs extends StatelessWidget {
  const TkSlipPairs(this.answers, {super.key, this.named = ''});
  final List<TkSlipAnswer> answers;
  final String named;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [for (var i = 0; i < answers.length; i += 2) TkSlipAnswers(answers.sublist(i, math.min(i + 2, answers.length)), named: named)],
  );
}

class TkSlipWord extends StatelessWidget {
  const TkSlipWord(this.answer, {super.key, this.named = '', this.fill = false});
  final TkSlipAnswer answer;

  /// As wide as its place, the words in the middle.
  final bool fill;
  final String named;

  @override
  Widget build(BuildContext context) {
    final a = answer;
    final ink = a.quiet ? TkTheme.tokens(context).muted : TkLook.of(context).accent;
    return TapArea(
      child: Semantics(
        container: true,
        button: true,
        enabled: a.onTap != null,
        label: named.isEmpty ? (a.said ?? a.label) : '${a.said ?? a.label}: $named',
        onTap: a.onTap,
        excludeSemantics: true,
        child: TkPress(
          scale: 0.96,
          onTap: a.onTap,
          child: AnimatedOpacity(
            duration: const Duration(milliseconds: 140),
            opacity: a.onTap == null ? 0.45 : 1,
            child: ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 44),
              child: Row(
                mainAxisSize: fill ? MainAxisSize.max : MainAxisSize.min,
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  if (a.icon != null) ...[TkIcon(a.icon!, size: 19, color: ink), const SizedBox(width: 8)],
                  Flexible(child: Text(a.label, textAlign: fill ? TextAlign.center : TextAlign.start, style: tkText(size: 15, weight: a.quiet ? 530 : 600, lineHeight: 1.25, color: ink))),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// A small button on a slip, beside what it changes (Change, by the account
/// a payment goes to): its words on the tool highlight's green.
class TkSlipChip extends StatelessWidget {
  const TkSlipChip({super.key, required this.label, this.semantics, this.icon, this.onTap});
  final String label;
  final String? semantics, icon;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkTrayLook.of(context);
    return TapArea(
      child: Semantics(
        container: true,
        button: true,
        enabled: onTap != null,
        label: semantics ?? label,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          scale: 0.95,
          onTap: onTap,
          child: Container(
            constraints: const BoxConstraints(minHeight: 34),
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
            decoration: BoxDecoration(color: look.held, borderRadius: BorderRadius.circular(11)),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (icon != null) ...[TkIcon(icon!, size: 16, stroke: 2, color: look.heldInk), const SizedBox(width: 6)],
                Text(label, style: tkText(size: 14.5, weight: 600, lineHeight: 1.25, color: look.heldInk)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A slip's grey ×, 48 px to a finger, in its top corner.
class TkSlipClose extends StatelessWidget {
  const TkSlipClose({super.key, required this.semantics, required this.onTap});
  final String semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => TapArea(
    child: Semantics(
      container: true,
      button: true,
      enabled: onTap != null,
      label: semantics,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: SizedBox(width: 24, height: 24, child: Center(child: TkIcon('b-x', size: 18, stroke: 2, color: TkTheme.tokens(context).muted))),
      ),
    ),
  );
}

/// The empty place a payment's invoice goes: a dashed edge and what is
/// asked or known of it.
class TkSlipPlace extends StatelessWidget {
  const TkSlipPlace({super.key, required this.child, this.answers = false});
  final Widget child;

  /// As [TkSlip.answers].
  final bool answers;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    return CustomPaint(
      painter: _Place(look.seam, look.empty),
      child: Padding(padding: EdgeInsets.fromLTRB(_side, 11, _side, answers ? 1 : 11), child: SizedBox(width: double.infinity, child: child)),
    );
  }
}

class _Place extends CustomPainter {
  const _Place(this.line, this.fill);
  final Color line, fill;

  @override
  void paint(Canvas canvas, Size size) {
    final box = Path()..addRRect(RRect.fromRectAndRadius((Offset.zero & size).deflate(0.8), const Radius.circular(14)));
    canvas.drawPath(box, Paint()..color = fill);
    final p = Paint()
      ..color = Color.lerp(line, const Color(0xFF6F7F75), 0.25)!
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;
    for (final m in box.computeMetrics()) {
      for (var d = 0.0; d < m.length; d += 8.5) {
        canvas.drawPath(m.extractPath(d, d + 4.8), p);
      }
    }
  }

  @override
  bool shouldRepaint(_Place old) => old.line != line || old.fill != fill;
}

/// A sticky note on the page, a little askew.
class TkSlipNote extends StatelessWidget {
  const TkSlipNote({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Transform.rotate(
      angle: -math.pi / 180,
      child: Container(
        padding: const EdgeInsets.fromLTRB(13, 9, 13, 2),
        decoration: BoxDecoration(
          color: look.note,
          borderRadius: const BorderRadius.only(topLeft: Radius.circular(3), topRight: Radius.circular(3), bottomLeft: Radius.circular(3), bottomRight: Radius.circular(14)),
          boxShadow: dark ? null : const [BoxShadow(color: Color(0x2E3C3200), offset: Offset(0, 3), blurRadius: 8, spreadRadius: -3)],
        ),
        child: child,
      ),
    );
  }
}

/// A page of the debt book: punched holes, a red margin, a line under each
/// of [rows].
class TkBookPage extends StatelessWidget {
  const TkBookPage({super.key, required this.rows});
  final List<Widget> rows;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    return CustomPaint(
      painter: _Book(look.paper, look.margin, dark: TkTheme.of(context).mode == TkMode.dark),
      child: Padding(
        padding: const EdgeInsets.only(left: 44),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            for (final (i, r) in rows.indexed)
              Container(
                decoration: i == rows.length - 1 ? null : BoxDecoration(border: Border(bottom: BorderSide(color: look.ruled))),
                padding: const EdgeInsets.only(right: 15),
                child: r,
              ),
          ],
        ),
      ),
    );
  }
}

class _Book extends CustomPainter {
  const _Book(this.paper, this.margin, {required this.dark});
  final Color paper, margin;
  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    var page = Path()
      ..addRRect(
        RRect.fromRectAndCorners(Offset.zero & size, topLeft: const Radius.circular(5), bottomLeft: const Radius.circular(5), topRight: const Radius.circular(14), bottomRight: const Radius.circular(14)),
      );
    final holes = Path();
    final n = math.max(1, ((size.height - 14) / 38).floor()), gap = size.height / n;
    for (var i = 0; i < n; i++) {
      holes.addOval(Rect.fromCircle(center: Offset(16.5, gap * (i + 0.5)), radius: 4));
    }
    page = Path.combine(PathOperation.difference, page, holes);
    if (!dark) {
      for (final s in _Paper._shadows) {
        canvas.drawPath(page.shift(s.offset), s.toPaint());
      }
    }
    canvas.drawPath(page, Paint()..color = paper);
    canvas.drawLine(
      Offset(33.5, 0),
      Offset(33.5, size.height),
      Paint()
        ..color = margin
        ..strokeWidth = 1.4,
    );
  }

  @override
  bool shouldRepaint(_Book old) => old.paper != paper || old.margin != margin || old.dark != dark;
}
