// Paper slips (docs/spec/mobile-app-look.md, "Paper slips"; drawn 25
// December 2026): Taskiem's money cards as the paper they stand for. A
// payment slip joined to its invoice at a dashed seam, a torn receipt with
// dotted lines, a debt book's page, a sticky note, a stamp, a red pen's
// ring. No filled button: a slip's answers are green words at its foot.

import 'dart:async' show Timer;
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
  const TkSlipFrame({super.key, this.label, this.width = 304, this.mine = false, required this.child});

  /// Under one's own message: at one's own side.
  final bool mine;
  final String? label;
  final double width;
  final Widget child;

  @override
  Widget build(BuildContext context) => Align(
    alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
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
  const TkSlip({super.key, required this.child, this.under, this.joined, this.torn = false, this.pile = false, this.holes = false, this.answers = false, this.top = 14, this.strips = const [], this.stripsLabel, this.fits = false, this.over});

  /// A photo over its words, to the edges of the paper (none when null).
  final Widget? over;

  /// In a place of a set height (a sheet): what is on it takes what is left
  /// over its strips, and scrolls there.
  final bool fits;
  final Widget child;
  final Widget? under;

  /// Under it, each a strip to tear off at a seam of its own (an answer's
  /// choices).
  final List<Widget> strips;

  /// What a screen reader calls the strips together ("Replies").
  final String? stripsLabel;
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
    final two = under != null || strips.isNotEmpty;
    final foot = joined == null ? 13.0 : 21.0;
    final words = Padding(padding: fits ? EdgeInsets.only(top: top) : EdgeInsets.fromLTRB(_side, top, _side, torn ? 11 : (answers ? 2 : (two || holes ? foot : 13))), child: child);
    final paper = CustomPaint(
      painter: _Paper(look.paper, dark: dark, torn: torn, pile: pile, below: two || holes),
      child: over == null
          ? words
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              // A torn slip's corners are nearly square (_Paper).
              children: [ClipRRect(borderRadius: BorderRadius.vertical(top: Radius.circular(torn ? 4 : _Paper._round)), child: over), words],
            ),
    );
    return Padding(
      padding: EdgeInsets.only(bottom: pile ? 8 : 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          if (fits) Flexible(child: paper) else paper,
          if (strips.isNotEmpty)
            Semantics(
              container: true,
              explicitChildNodes: true,
              label: stripsLabel,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (i, s) in strips.indexed)
                    CustomPaint(
                      painter: _Paper(look.paper, dark: dark, above: true, below: i < strips.length - 1, seam: look.seam),
                      child: s,
                    ),
                ],
              ),
            ),
          if (under != null)
            Stack(
              clipBehavior: Clip.none,
              children: [
                CustomPaint(
                  painter: _Paper(look.paper, dark: dark, above: true, seam: look.seam),
                  child: Padding(padding: EdgeInsets.fromLTRB(_side, joined != null ? 22 : (under is TkSlipAnswers || under is TkSlipYesNo || under is TkSlipFoot || under is TkSlipStub ? 4 : 13), _side, 3), child: SizedBox(width: double.infinity, child: under)),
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
      if (below) _meet(canvas, size);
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
      if (below) _meet(canvas, size);
    }
  }

  /// The two halves meet with no line of the wallpaper between them.
  void _meet(Canvas canvas, Size size) => canvas.drawRect(Rect.fromLTRB(_hole, size.height - 1, size.width - _hole, size.height + 0.5), Paint()..color = color);

  @override
  bool shouldRepaint(_Paper old) => old.color != color || old.dark != dark || old.torn != torn || old.pile != pile || old.above != above || old.below != below || old.seam != seam;
}

/// A slip's top: a quiet [label], the [figure], a quiet [line]; at its end
/// a stamp or a word. Money is never cut: it shrinks to fit.
class TkSlipHead extends StatelessWidget {
  const TkSlipHead({super.key, this.label = '', required this.figure, this.line = '', this.end, this.struck = false, this.title = false, this.beside = false, this.size, this.was = ''});
  final String label, figure, line;

  /// The figure's size: 22, or 16.5 for words, unless given.
  final double? size;

  /// The words beside the stamp, not under it (a short title).
  final bool beside;

  /// The figure before it changed, crossed out beside it.
  final String was;
  final Widget? end;

  /// Undone: the figure crossed out.
  final bool struck;

  /// Words in the figure's place (a leak's title): smaller, and wrapped.
  final bool title;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    // In large text a long word needs the slip's whole width.
    final beside = this.beside && MediaQuery.textScalerOf(context).scale(10) <= 13;
    final heading = Padding(
      padding: const EdgeInsets.only(top: 1),
      child: Text(figure, style: tkText(size: size ?? 16.5, weight: size == null ? 640 : 700, lineHeight: 1.3, letterSpacing: size == null ? 0 : -0.3, color: t.text)),
    );
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (label.isNotEmpty) Text(label, style: quiet),
        if (title && beside) heading,
        if (!title)
          FittedBox(
            fit: BoxFit.scaleDown,
            alignment: Alignment.centerLeft,
            child: Text.rich(
              TextSpan(
                text: figure,
                children: [
                  if (was.isNotEmpty) const TextSpan(text: '  ', style: TextStyle(fontSize: 13)),
                  if (was.isNotEmpty) TextSpan(text: was, semanticsLabel: ', it was $was', style: tkText(size: 15, weight: 500, lineHeight: 1.25, color: t.muted, decoration: TextDecoration.lineThrough)),
                ],
              ),
              maxLines: 1,
              softWrap: false,
              style: tkText(size: size ?? 22, weight: 700, lineHeight: 1.25, letterSpacing: -0.45, color: struck ? t.muted : t.text, decoration: struck ? TextDecoration.lineThrough : null),
            ),
          ),
      ],
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (end == null) words else Row(crossAxisAlignment: CrossAxisAlignment.start, children: [Expanded(child: words), const SizedBox(width: 10), end!]),
        // Words have the slip's whole width, under a stamp too.
        if (title && !beside) heading,
        if (line.isNotEmpty) Text(line, style: quiet),
      ],
    );
  }
}

/// A receipt's line: what, dots, how much. Words too long for one line go
/// one over the other.
class TkSlipLine extends StatelessWidget {
  const TkSlipLine(this.label, this.value, {super.key, this.count = '', this.quiet = false, this.ink, this.ringed = false, this.ringNow = true, this.dot, this.inkAll = false, this.strong = false, this.grey = false});
  final String label, value;

  /// Both grey, no smaller (a price since changed).
  final bool grey;

  /// A small round before the words: their colour in the bar over them.
  final Color? dot;

  /// The words in [ink] too, not the figure alone.
  final bool inkAll;

  /// A total: both bold.
  final bool strong;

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
    final a = tkText(size: quiet ? 13.5 : 14.8, weight: strong ? 660 : (inkAll ? 580 : 400), lineHeight: 1.32, color: inkAll && ink != null ? ink! : (quiet || grey ? t.muted : t.text));
    final b = tkText(size: quiet ? 13.5 : 14.8, weight: quiet || grey ? 500 : (strong || inkAll ? 680 : 620), lineHeight: 1.32, color: ink ?? (quiet || grey ? t.muted : t.text)).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);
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
          final round = dot == null ? null : Container(width: 9, height: 9, margin: const EdgeInsets.only(right: 9), decoration: BoxDecoration(color: dot, shape: BoxShape.circle));
          final fits = wide(words) + wide(TextSpan(text: value, style: b)) + (round == null ? 17 : 35) <= box.maxWidth;
          if (!fits) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (round == null) Text.rich(words) else Row(children: [round, Expanded(child: Text.rich(words))]),
                Align(alignment: Alignment.centerRight, child: amount),
              ],
            );
          }
          return Row(
            children: [
              ?round,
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

/// A price list's line: [words], dots to [value]; one over the other when
/// they do not fit on one.
class TkSlipDots extends StatelessWidget {
  const TkSlipDots(this.words, this.value, {super.key});
  final InlineSpan words, value;

  @override
  Widget build(BuildContext context) {
    final scaler = MediaQuery.textScalerOf(context);
    double wide(InlineSpan s) {
      final p = TextPainter(text: s, textDirection: TextDirection.ltr, textScaler: scaler)..layout();
      final w = p.width;
      p.dispose();
      return w;
    }

    return LayoutBuilder(
      builder: (context, box) {
        if (wide(words) + wide(value) + 17 > box.maxWidth) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [Text.rich(words), Text.rich(value, textAlign: TextAlign.right)],
          );
        }
        return Row(
          children: [
            Text.rich(words),
            Expanded(
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 7),
                child: CustomPaint(painter: _Dots(TkPaperLook.of(context).dots), size: Size(double.infinity, scaler.scale(17))),
              ),
            ),
            Text.rich(value),
          ],
        );
      },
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
  const TkSlipSmall(this.words, {super.key, this.ink, this.size = 13.5});
  final String words;
  final double size;
  final Color? ink;

  @override
  Widget build(BuildContext context) => Text(words, style: tkText(size: size, weight: ink == null ? 400 : 570, lineHeight: 1.4, color: ink ?? TkTheme.tokens(context).muted));
}

enum TkStampTone { good, warn, bad, quiet, blue }

/// A rubber stamp, a little askew: Paid, Saved, Overdue. [lands]: it has
/// just been stamped, and comes down on the paper. A long one is on two
/// lines ("Returned by", "the bank").
class TkStamp extends StatelessWidget {
  const TkStamp(this.words, {super.key, this.tone = TkStampTone.good, this.lands = false, this.small = false});

  /// Under a document's time: smaller, and less askew.
  final bool small;
  final String words;
  final TkStampTone tone;
  final bool lands;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final ink = switch (tone) { TkStampTone.good => look.good, TkStampTone.warn => look.warn, TkStampTone.bad => look.bad, TkStampTone.quiet => look.stamped, TkStampTone.blue => look.blue };
    final two = words.contains('\n');
    final stamp = Padding(
      padding: const EdgeInsets.only(top: 5),
      child: Transform.rotate(
        angle: (small ? -6 : -9) * math.pi / 180,
        child: Container(
          padding: EdgeInsets.symmetric(horizontal: small ? 8 : 9, vertical: 4),
          decoration: BoxDecoration(border: Border.all(color: ink, width: small ? 1.8 : 2), borderRadius: BorderRadius.circular(small ? 6 : 7)),
          child: Text(
            words,
            maxLines: two ? 2 : 1,
            textAlign: TextAlign.center,
            semanticsLabel: words.replaceAll('\n', ' '),
            textScaler: TextScaler.linear(_textScale(context, 1.2)),
            style: tkText(size: small ? 12.5 : (two ? 13 : (words.length > 7 ? 14 : 16.5)), weight: 680, lineHeight: 1.15, color: ink),
          ),
        ),
      ),
    );
    return lands ? TkIn(duration: const Duration(milliseconds: 340), curve: Tk.springBounce, scale: 1.7, fadeBy: 0.4, child: stamp) : stamp;
  }
}

/// A stamp's words, a long one on two lines, broken where they come out
/// nearest ("Returned by", "the bank").
String stampWords(String words) {
  final parts = words.split(' ');
  if (words.length <= 13 || parts.length < 2) return words;
  var at = 1, best = words.length;
  for (var i = 1; i < parts.length; i++) {
    final off = (parts.take(i).join(' ').length - parts.skip(i).join(' ').length).abs();
    if (off < best) (best, at) = (off, i);
  }
  return '${parts.take(at).join(' ')}\n${parts.skip(at).join(' ')}';
}

/// One answer at a slip's foot.
typedef TkSlipAnswer = ({String label, String? said, VoidCallback? onTap, bool quiet, String? icon});

/// An answer: green words, or grey for the one that only puts it off
/// ([quiet]). [said] is the words in full to a screen reader.
TkSlipAnswer slipAnswer(String label, VoidCallback? onTap, {String? said, bool quiet = false, String? icon}) => (label: label, said: said, onTap: onTap, quiet: quiet, icon: icon);

/// A slip's answers, in words at its two ends (one alone: in the middle
/// when [centre], else at the end). [named] is the slip they are for.
class TkSlipAnswers extends StatelessWidget {
  const TkSlipAnswers(this.answers, {super.key, this.named = '', this.centre = false, this.start = false, this.spacing = 18, this.size = 15, this.lead});

  final double size;

  /// Words before them, at the start.
  final Widget? lead;
  final List<TkSlipAnswer> answers;
  final String named;
  final bool centre;

  /// One alone at the start: what a receipt opens.
  final bool start;

  /// The least between two of them.
  final double spacing;

  @override
  Widget build(BuildContext context) => SizedBox(
    width: double.infinity,
    child: Wrap(
      alignment: centre ? WrapAlignment.center : (answers.length == 1 && lead == null ? (start ? WrapAlignment.start : WrapAlignment.end) : WrapAlignment.spaceBetween),
      crossAxisAlignment: WrapCrossAlignment.center,
      spacing: spacing,
      children: [?lead, for (final a in answers) TkSlipWord(a, named: named, size: size)],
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

/// Three or more things to do at a slip's foot, side by side: a line icon
/// over its word, each the same width; more than four go three to a row. In
/// large text fewer stand across, so that no word is cut.
class TkSlipActs extends StatelessWidget {
  const TkSlipActs(this.acts, {super.key, this.named = ''});
  final List<({TkSlipAnswer answer, String icon})> acts;
  final String named;

  TextStyle _style(Color ink) => tkText(size: 13.3, weight: 560, lineHeight: 1.25, color: ink);

  /// How many stand across [width]: the longest word of all has room.
  int _across(BuildContext context, double width) {
    var n = acts.length > 4 ? 3 : acts.length;
    final p = TextPainter(textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context)), ink = TkTheme.tokens(context).text;
    var widest = 0.0;
    for (final w in {for (final a in acts) ...a.answer.label.split(' ')}) {
      p.text = TextSpan(text: w, style: _style(ink));
      p.layout();
      widest = math.max(widest, p.width);
    }
    p.dispose();
    // Four that do not fit are two and two, not three and one.
    while (n > 1 && widest + 5 > width / n) {
      n = n == 4 ? 2 : n - 1;
    }
    return n;
  }

  Widget _act(BuildContext context, ({TkSlipAnswer answer, String icon}) x) {
    final t = TkTheme.tokens(context), a = x.answer;
    return Semantics(
      button: true,
      enabled: a.onTap != null,
      label: named.isEmpty ? (a.said ?? a.label) : '${a.said ?? a.label}: $named',
      onTap: a.onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.94,
        onTap: a.onTap,
        child: AnimatedOpacity(
          duration: const Duration(milliseconds: 140),
          opacity: a.onTap == null ? 0.45 : 1,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 2, vertical: 7),
            child: Column(
              children: [
                TkIcon(x.icon, size: 23, stroke: 1.75, tint: true, color: TkLook.of(context).accent),
                const SizedBox(height: 5),
                Text(a.label, textAlign: TextAlign.center, style: _style(t.text)),
              ],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 6, bottom: 2),
    child: LayoutBuilder(
      builder: (context, box) {
        final across = _across(context, box.maxWidth);
        return Column(
          children: [
            for (var r = 0; r < acts.length; r += across)
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [for (var i = r; i < r + across; i++) Expanded(child: i < acts.length ? _act(context, acts[i]) : const SizedBox.shrink())],
              ),
          ],
        );
      },
    ),
  );
}

class TkSlipWord extends StatelessWidget {
  const TkSlipWord(this.answer, {super.key, this.named = '', this.fill = false, this.close = false, this.size = 15});
  final double size;

  /// Under a small line: drawn no taller than its words, a finger's room
  /// round it all the same.
  final bool close;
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
              constraints: BoxConstraints(minHeight: close ? 30 : 44),
              child: Row(
                mainAxisSize: fill ? MainAxisSize.max : MainAxisSize.min,
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  if (a.icon != null) ...[TkIcon(a.icon!, size: 19, color: ink), const SizedBox(width: 8)],
                  Flexible(
                    // Room over and under a long answer on two lines.
                    child: Padding(
                      padding: const EdgeInsets.symmetric(vertical: 5),
                      child: Text(a.label, textAlign: fill ? TextAlign.center : TextAlign.start, style: tkText(size: size, weight: a.quiet ? 530 : 600, lineHeight: 1.25, letterSpacing: size < 14.5 ? -0.15 : 0, color: ink)),
                    ),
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
  const TkSlipNote({super.key, required this.child, this.answers = true, this.askew = true});
  final Widget child;

  /// Laid a little askew; straight where it is written on.
  final bool askew;

  /// It ends with an answer, whose own room is enough under it.
  final bool answers;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Transform.rotate(
      angle: askew ? -math.pi / 180 : 0,
      child: Container(
        padding: EdgeInsets.fromLTRB(13, 9, 13, answers ? 2 : 10),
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

/// A slip's label over its two ends: what it is, and when or what kind.
class TkSlipLabel extends StatelessWidget {
  const TkSlipLabel(this.label, this.end, {super.key});
  final String label, end;

  @override
  Widget build(BuildContext context) {
    final quiet = tkText(size: 13, lineHeight: 1.35, color: TkTheme.tokens(context).muted);
    return Wrap(
      alignment: WrapAlignment.spaceBetween,
      spacing: 10,
      children: [Text(label, style: quiet), Text(end, style: quiet)],
    );
  }
}

/// The rail a kitchen's tickets hang from, a torn ticket under it.
class TkSlipRail extends StatelessWidget {
  const TkSlipRail({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Stack(
      children: [
        Padding(padding: const EdgeInsets.fromLTRB(11, 7, 11, 0), child: SizedBox(width: double.infinity, child: child)),
        Positioned(
          left: 0,
          right: 0,
          top: 0,
          child: Container(
            height: 13,
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(4),
              gradient: LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: [look.rail, look.railFoot]),
              boxShadow: [BoxShadow(color: dark ? const Color(0x66000000) : const Color(0x4D141E14), offset: const Offset(0, 2), blurRadius: 4, spreadRadius: -1)],
            ),
          ),
        ),
      ],
    );
  }
}

/// How many are where, as one bar of colours: each part as wide as its
/// count, never too thin to see; a count that changes, its part follows.
class TkSlipBar extends StatelessWidget {
  const TkSlipBar(this.parts, {super.key});
  final List<({int count, Color color})> parts;

  static const _gap = 2.5;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final still = tkStill(context);
    final all = parts.fold(0, (n, p) => n + p.count);
    final shown = parts.where((p) => p.count > 0).length;
    return ExcludeSemantics(
      child: SizedBox(
        height: 9,
        child: LayoutBuilder(
          builder: (context, box) {
            if (all == 0) return DecoratedBox(decoration: BoxDecoration(color: look.track, borderRadius: BorderRadius.circular(4.5)), child: const SizedBox.expand());
            final room = box.maxWidth - _gap * (shown - 1);
            // The least a part is, 5% of the bar, taken from the others' room.
            final least = all * 0.05;
            final weights = [for (final p in parts) p.count == 0 ? 0.0 : (p.count < least ? least : p.count.toDouble())];
            final sum = weights.fold(0.0, (n, w) => n + w);
            final first = parts.indexWhere((p) => p.count > 0);
            return Row(
              children: [
                for (final (i, p) in parts.indexed)
                  AnimatedContainer(
                    duration: still ? Duration.zero : const Duration(milliseconds: 420),
                    curve: Tk.ease,
                    width: room * weights[i] / sum,
                    margin: EdgeInsets.only(left: p.count == 0 || i == first ? 0 : _gap),
                    decoration: BoxDecoration(color: p.color, borderRadius: BorderRadius.circular(4)),
                  ),
              ],
            );
          },
        ),
      ),
    );
  }
}

/// How far an order is, thin on its slip: a line with a round for each of
/// [steps], done and here in green, the words under them.
class TkSlipSteps extends StatelessWidget {
  const TkSlipSteps({super.key, required this.steps, required this.at, this.ahead = false, this.label});

  /// Its words to a screen reader; none, the step it is at.
  final String? label;
  final List<String> steps;

  /// The line goes on, half the way to the next step.
  final bool ahead;

  /// The step it is at; -1 before the first.
  final int at;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final n = steps.length;
    return Semantics(
      label: label ?? 'Step ${at + 1} of $n: ${steps[at]}',
      excludeSemantics: true,
      child: TweenAnimationBuilder<double>(
        // A step taken in front of you runs along the line to the next.
        tween: Tween(end: at.toDouble()),
        duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 520),
        curve: Curves.easeInOutCubic,
        builder: (context, now, words) => CustomPaint(painter: _Steps(n, now, look.linked, look.track, look.seam, look.paper, ahead: ahead), child: words),
        child: Padding(
          padding: const EdgeInsets.only(top: 21),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final (i, s) in steps.indexed)
                Expanded(
                  child: Text(
                    s,
                    textAlign: TextAlign.center,
                    // A quarter of the slip each, or a fifth: past this a
                    // word would break.
                    textScaler: MediaQuery.textScalerOf(context).clamp(maxScaleFactor: n > 4 ? 1.08 : 1.3),
                    style: tkText(size: n > 4 ? 10.8 : 11.5, weight: i == at ? 640 : 400, lineHeight: 1.2, color: i <= at ? t.text : t.muted),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class _Steps extends CustomPainter {
  const _Steps(this.n, this.at, this.on, this.off, this.edge, this.paper, {this.ahead = false});
  final bool ahead;
  final int n;
  final double at;
  final Color on, off, edge, paper;

  @override
  void paint(Canvas canvas, Size size) {
    const y = 9.0;
    final step = size.width / n;
    double x(double i) => step * (i + 0.5);
    final line = Paint()..strokeWidth = 2;
    canvas.drawLine(Offset(x(0), y), Offset(x(n - 1), y), line..color = off);
    if (at > 0 || (ahead && at == 0)) canvas.drawLine(Offset(x(0), y), Offset(x(ahead ? math.min(at + 0.5, n - 1) : at), y), line..color = on);
    // Before the first step: nothing lit; it comes up as the first is taken.
    final lit = (at + 1).clamp(0.0, 1.0);
    if (lit > 0) canvas.drawCircle(Offset(x(math.max(at, 0)), y), 9 * lit, Paint()..color = on.withValues(alpha: 0.18 * lit));
    for (var i = 0; i < n; i++) {
      final c = Offset(x(i.toDouble()), y);
      if (i <= at + 0.02) {
        canvas.drawCircle(c, 5, Paint()..color = on);
      } else {
        canvas.drawCircle(c, 5, Paint()..color = paper);
        canvas.drawCircle(
          c,
          4.2,
          Paint()
            ..style = PaintingStyle.stroke
            ..strokeWidth = 1.7
            ..color = Color.lerp(edge, const Color(0xFF6F7F75), 0.35)!,
        );
      }
    }
  }

  @override
  bool shouldRepaint(_Steps old) => old.at != at || old.ahead != ahead || old.n != n || old.on != on || old.off != off || old.edge != edge || old.paper != paper;
}

/// Who has approved: a box for each that is needed, ticked for each given.
class TkSlipTicks extends StatelessWidget {
  const TkSlipTicks({super.key, required this.given, required this.needed});
  final int given, needed;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    return ExcludeSemantics(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (var i = 0; i < needed; i++)
            Padding(
              padding: EdgeInsets.only(right: i == needed - 1 ? 0 : 7),
              child: i < given
                  ? Container(
                      width: 22,
                      height: 22,
                      alignment: Alignment.center,
                      decoration: BoxDecoration(color: look.linked, borderRadius: BorderRadius.circular(6)),
                      child: TkIcon('b-check', size: 15, stroke: 2.8, color: look.linkedInk),
                    )
                  : CustomPaint(painter: _Box(look.warn), size: const Size(22, 22)),
            ),
        ],
      ),
    );
  }
}

class _Box extends CustomPainter {
  const _Box(this.color);
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final box = Path()..addRRect(RRect.fromRectAndRadius((Offset.zero & size).deflate(0.9), const Radius.circular(5.5)));
    final p = Paint()
      ..color = color.withValues(alpha: 0.7)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1.5;
    for (final m in box.computeMetrics()) {
      for (var d = 0.0; d < m.length; d += 6.4) {
        canvas.drawPath(m.extractPath(d, d + 3.8), p);
      }
    }
  }

  @override
  bool shouldRepaint(_Box old) => old.color != color;
}

/// A small photo print laid on a slip, a little askew.
class TkSlipPrint extends StatelessWidget {
  const TkSlipPrint({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Transform.rotate(
      angle: -3 * math.pi / 180,
      child: Container(
        padding: const EdgeInsets.fromLTRB(5, 5, 5, 14),
        decoration: BoxDecoration(
          color: dark ? look.link : const Color(0xFFFFFFFF),
          borderRadius: BorderRadius.circular(3),
          boxShadow: [BoxShadow(color: dark ? const Color(0x66000000) : const Color(0x4D1E281E), offset: const Offset(0, 2), blurRadius: 7, spreadRadius: -2)],
        ),
        child: ClipRRect(borderRadius: BorderRadius.circular(2), child: SizedBox(width: 74, height: 74, child: child)),
      ),
    );
  }
}

/// How much of a low item is left, thin on its line of the book; it fills
/// as it is first seen.
class TkSlipLeft extends StatelessWidget {
  const TkSlipLeft(this.part, {super.key, this.index = 0, this.color, this.from = 1});
  final double part;

  /// What is paid of a whole: green, and from nothing.
  final Color? color;
  final double from;
  final int index;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    return ExcludeSemantics(
      child: Container(
        height: 5,
        alignment: Alignment.centerLeft,
        decoration: BoxDecoration(color: look.track, borderRadius: BorderRadius.circular(4)),
        child: TweenAnimationBuilder<double>(
          tween: Tween(begin: tkStill(context) ? part : from, end: part),
          duration: Duration(milliseconds: 620 + index * 90),
          curve: Curves.easeOutCubic,
          builder: (_, at, bar) => FractionallySizedBox(widthFactor: at.clamp(0.0, 1.0), heightFactor: 1, child: bar),
          child: Container(
            constraints: const BoxConstraints(minWidth: 5),
            decoration: BoxDecoration(color: color ?? look.low, borderRadius: BorderRadius.circular(4)),
          ),
        ),
      ),
    );
  }
}

/// A slip held to the message over it by a paper clip: [child] with the clip
/// over its top edge, at its start.
class TkSlipClip extends StatelessWidget {
  const TkSlipClip({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 11),
    child: Stack(
      clipBehavior: Clip.none,
      children: [
        child,
        Positioned(left: 19, top: -11, child: IgnorePointer(child: CustomPaint(painter: _Clip(TkPaperLook.of(context)), size: const Size(11, 26)))),
      ],
    ),
  );
}

class _Clip extends CustomPainter {
  const _Clip(this.look);
  final TkPaperLook look;

  @override
  void paint(Canvas canvas, Size size) {
    final w = size.width, h = size.height, r = Radius.circular(w / 2), inner = Radius.circular(w / 2 - 2.8);
    // One wire, wound in on itself.
    final wire = Path()
      ..moveTo(w, 8)
      ..lineTo(w, h - w / 2)
      ..arcToPoint(Offset(0, h - w / 2), radius: r)
      ..lineTo(0, w / 2)
      ..arcToPoint(Offset(w - 2.8, w / 2), radius: Radius.circular((w - 2.8) / 2))
      ..lineTo(w - 2.8, h - w / 2 - 1)
      ..arcToPoint(Offset(2.8, h - w / 2 - 1), radius: inner)
      ..lineTo(2.8, 9);
    canvas.drawPath(
      wire,
      Paint()
        ..color = Color.lerp(look.stamped, look.railFoot, 0.45)!
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.7
        ..strokeCap = StrokeCap.round,
    );
  }

  @override
  bool shouldRepaint(_Clip old) => old.look != look;
}

/// A choice on its own strip: its words, how much it is at the end, a tick
/// once it is the one [chosen]. Null [onTap]: no longer to choose, faded
/// unless it was the one.
class TkSlipChoice extends StatelessWidget {
  const TkSlipChoice({super.key, required this.label, this.end = '', required this.semantics, this.chosen = false, this.onTap});
  final String label, end, semantics;
  final bool chosen;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final still = tkStill(context);
    final live = onTap != null;
    final words = tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: live && !chosen ? TkLook.of(context).accent : t.text);
    return Semantics(
      container: true,
      button: live,
      label: chosen ? 'You chose $semantics' : semantics,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: AnimatedOpacity(
          duration: still ? Duration.zero : const Duration(milliseconds: 260),
          opacity: live || chosen ? 1 : 0.42,
          child: ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 48),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: _side, vertical: 9),
              child: Row(
                children: [
                  // The tick pops in, and the words make room for it.
                  AnimatedSize(
                    duration: still ? Duration.zero : const Duration(milliseconds: 220),
                    curve: Tk.ease,
                    child: AnimatedSwitcher(
                      duration: still ? Duration.zero : const Duration(milliseconds: 340),
                      switchInCurve: Tk.springBounce,
                      transitionBuilder: (child, a) => ScaleTransition(scale: a, child: child),
                      child: chosen
                          ? Padding(padding: const EdgeInsets.only(right: 10), child: TkIcon('b-check', size: 18, stroke: 2.4, color: TkPaperLook.of(context).good))
                          : const SizedBox.shrink(),
                    ),
                  ),
                  Expanded(
                    child: Wrap(
                      alignment: WrapAlignment.spaceBetween,
                      spacing: 14,
                      children: [Text(label, style: words), if (end.isNotEmpty) Text(end, style: words.copyWith(fontFeatures: const [FontFeature.tabularFigures()]))],
                    ),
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

/// The top of a book's page: what it is ([count] of them), a quiet [line],
/// and at its end a × ([onClose]) or words ([end]).
class TkBookHead extends StatelessWidget {
  const TkBookHead(this.title, {super.key, this.count = '', this.line = '', this.end = '', this.closes = 'Close', this.closeKey, this.onClose});
  final String title, count, line, end, closes;
  final Key? closeKey;
  final VoidCallback? onClose;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(0, 10, 0, 9),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text.rich(
                  TextSpan(
                    text: title,
                    children: [if (count.isNotEmpty) TextSpan(text: ' $count', style: TextStyle(fontWeight: FontWeight.w400, fontVariations: const [FontVariation('wght', 400)], fontSize: 15, color: t.muted))],
                  ),
                  style: tkText(size: 17, weight: 660, lineHeight: 1.3, color: t.text),
                ),
                if (line.isNotEmpty) Text(line, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
              ],
            ),
          ),
          if (end.isNotEmpty) Padding(padding: const EdgeInsets.only(left: 10, top: 2), child: Text(end, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted))),
          if (onClose != null) Padding(padding: const EdgeInsets.only(left: 8), child: TkSlipClose(key: closeKey, semantics: closes, onTap: onClose)),
        ],
      ),
    );
  }
}

/// A row on a book's line: an [icon] in its colour, what it is, a quiet
/// [line] under it, how it stands at the end.
class TkBookRow extends StatelessWidget {
  const TkBookRow({super.key, required this.title, this.line = '', this.icon, this.ink, this.value = '', this.end = '', this.endInk, this.semantics, this.onTap});
  final String title, line, end;

  /// How much, over how it stands.
  final String value;
  final String? icon, semantics;
  final Color? ink, endInk;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // In large text how it stands goes under the words.
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final under = large && (end.isNotEmpty || value.isNotEmpty);
    final stands = Text(end, style: tkText(size: value.isEmpty ? 14 : 13.2, weight: endInk == null ? 400 : 600, lineHeight: 1.35, color: endInk ?? t.muted));
    // A figure is never broken: it is one word, and as wide as it is.
    final much = Text(value, textAlign: large ? TextAlign.start : TextAlign.end, style: tkText(size: 15, weight: 640, lineHeight: 1.3, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()]));
    final row = Container(
      constraints: const BoxConstraints(minHeight: 48),
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        children: [
          if (icon != null) ...[SizedBox(width: 20, child: Center(child: TkIcon(icon!, size: 20, stroke: 1.75, tint: true, color: ink))), const SizedBox(width: 11)],
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                Text(title, style: tkText(size: 15, weight: 600, lineHeight: 1.3, color: t.text)),
                if (line.isNotEmpty) Text(line, style: tkText(size: 13.2, lineHeight: 1.35, color: t.muted)),
                if (under && value.isNotEmpty) much,
                if (under && end.isNotEmpty) stands,
              ],
            ),
          ),
          if (value.isNotEmpty && !under) ...[
            const SizedBox(width: 10),
            ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 160),
              child: Column(crossAxisAlignment: CrossAxisAlignment.end, mainAxisSize: MainAxisSize.min, children: [much, if (end.isNotEmpty) stands]),
            ),
          ] else if (end.isNotEmpty && !under) ...[const SizedBox(width: 10), ConstrainedBox(constraints: const BoxConstraints(maxWidth: 110), child: stands)],
        ],
      ),
    );
    if (semantics == null) return row;
    return Semantics(
      container: true,
      button: true,
      enabled: onTap != null,
      label: semantics,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(onTap: onTap, child: Opacity(opacity: onTap == null ? 0.45 : 1, child: row)),
    );
  }
}

/// Two to a line of a book's page (one, in large text): a list of short
/// words, each with its icon.
class TkBookPairs extends StatelessWidget {
  const TkBookPairs(this.items, {super.key});
  final List<({String label, String icon, Color ink, VoidCallback? onTap})> items;

  /// The lines of [items] as a page's rows.
  static List<Widget> rows(BuildContext context, List<({String label, String icon, Color ink, VoidCallback? onTap})> items) {
    final across = MediaQuery.textScalerOf(context).scale(10) > 12 ? 1 : 2;
    return [for (var i = 0; i < items.length; i += across) TkBookPairs(items.sublist(i, math.min(i + across, items.length)))];
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    Widget one(({String label, String icon, Color ink, VoidCallback? onTap}) x) => Semantics(
      container: true,
      button: true,
      label: x.label,
      onTap: x.onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: x.onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 44),
          alignment: Alignment.centerLeft,
          child: Row(
            children: [
              TkIcon(x.icon, size: 19, stroke: 1.75, tint: true, color: x.ink),
              const SizedBox(width: 9),
              Expanded(child: Text(x.label, style: tkText(size: 14.6, weight: 570, lineHeight: 1.25, color: t.text))),
            ],
          ),
        ),
      ),
    );
    return Row(
      children: [
        for (final x in items) Expanded(child: one(x)),
        if (items.length == 1 && MediaQuery.textScalerOf(context).scale(10) <= 12) const Spacer(),
      ],
    );
  }
}

/// A question on a paper form with its answer written on a dotted line.
class TkSlipField extends StatelessWidget {
  const TkSlipField({super.key, required this.label, required this.child, this.hint = '', this.lined = true, this.error = ''});
  final String label, hint;

  /// What is wrong with what was written, under its line.
  final String error;
  final Widget child;

  /// False: what answers it draws itself (choices).
  final bool lined;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final column = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        // None where the question is right over it.
        if (label.isNotEmpty) Text(label, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
        if (hint.isNotEmpty) Text(hint, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
        // The box is a finger's height, its words nearer the question.
        if (!lined)
          child
        else
          Transform.translate(
            offset: const Offset(0, -7),
            child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [child, CustomPaint(painter: _Dots(TkPaperLook.of(context).dots), size: const Size(double.infinity, 3))]),
          ),
        if (error.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 2, bottom: 6),
            child: Semantics(liveRegion: true, child: Text(error, style: tkText(size: 13, weight: 550, lineHeight: 1.35, color: t.danger))),
          ),
      ],
    );
    // One box is one thing with its question; choices are each their own.
    return Semantics(container: true, explicitChildNodes: !lined, child: lined ? MergeSemantics(child: column) : column);
  }
}

/// A few short answers on a paper form, one of them picked: small words,
/// the one picked on the tool highlight's green.
class TkSlipPicks extends StatelessWidget {
  const TkSlipPicks({super.key, required this.label, required this.choices, required this.on, required this.onPick});
  final String label, on;
  final List<String> choices;
  final ValueChanged<String> onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkTrayLook.of(context), paper = TkPaperLook.of(context);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: label,
      child: Padding(
        padding: const EdgeInsets.only(top: 9),
        child: Wrap(
          spacing: 7,
          runSpacing: 9,
          children: [
            for (final c in choices)
              TapArea(
                child: Semantics(
                  button: true,
                  selected: c == on,
                  label: c,
                  onTap: () => onPick(c),
                  excludeSemantics: true,
                  child: TkPress(
                    scale: 0.95,
                    onTap: () => onPick(c),
                    child: AnimatedContainer(
                      duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 180),
                      padding: const EdgeInsets.symmetric(horizontal: 11, vertical: 6),
                      decoration: BoxDecoration(
                        color: c == on ? look.held : look.held.withValues(alpha: 0),
                        borderRadius: BorderRadius.circular(10),
                        border: Border.all(color: c == on ? look.held : paper.seam),
                      ),
                      child: Text(c, style: tkText(size: 14, weight: 560, lineHeight: 1.25, color: c == on ? look.heldInk : t.text)),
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

/// Choices as boxes to tick (a tool's form): one of them, or [several]; a
/// tick pops in as it is made.
class TkSlipBoxes<T> extends StatelessWidget {
  const TkSlipBoxes({super.key, required this.label, required this.choices, required this.on, required this.onPick, this.several = false});

  /// What a screen reader hears the group as.
  final String label;
  final List<(T, String)> choices;
  final bool Function(T value) on;
  final ValueChanged<T> onPick;
  final bool several;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final quick = tkStill(context) ? Duration.zero : const Duration(milliseconds: 160);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: label,
      child: Wrap(
        spacing: 34,
        children: [
          for (final (v, words) in choices)
            TapArea(
              child: Semantics(
                button: several ? null : true,
                selected: several ? null : on(v),
                checked: several ? on(v) : null,
                label: words,
                onTap: () => onPick(v),
                excludeSemantics: true,
                child: TkPress(
                  scale: 0.97,
                  onTap: () => onPick(v),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        AnimatedContainer(
                          duration: quick,
                          width: 25,
                          height: 25,
                          alignment: Alignment.center,
                          decoration: BoxDecoration(
                            color: on(v) ? look.linked : look.linked.withValues(alpha: 0),
                            borderRadius: BorderRadius.circular(7),
                            border: Border.all(color: on(v) ? look.linked : t.muted.withValues(alpha: 0.75), width: 1.5),
                          ),
                          child: AnimatedScale(
                            scale: on(v) ? 1 : 0,
                            duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 260),
                            curve: on(v) ? Tk.springBounce : Tk.easeOut,
                            child: TkIcon('b-check', size: 16, stroke: 2.8, color: look.linkedInk),
                          ),
                        ),
                        const SizedBox(width: 11),
                        Flexible(child: Text(words, style: tkText(size: 16.5, weight: 550, lineHeight: 1.3, color: t.text))),
                      ],
                    ),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// What a card that has done its work leaves: a small centred line, what it
/// was ([name]) and what became of it.
class TkSlipDone extends StatelessWidget {
  const TkSlipDone(this.name, this.what, {super.key});
  final String name, what;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Center(
      child: Container(
        margin: const EdgeInsets.symmetric(vertical: 4),
        padding: const EdgeInsets.symmetric(horizontal: 13, vertical: 5),
        decoration: BoxDecoration(color: TkPaperLook.pill(context), borderRadius: BorderRadius.circular(15), boxShadow: [BoxShadow(color: t.chatShadow, offset: const Offset(0, 1), blurRadius: 1)]),
        child: Text.rich(
          TextSpan(children: [TextSpan(text: name, style: const TextStyle(fontWeight: FontWeight.w600, fontVariations: [FontVariation('wght', 600)])), TextSpan(text: ' · $what')]),
          textAlign: TextAlign.center,
          style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
        ),
      ),
    );
  }
}

/// Two answers to one question at a slip's foot, the no grey at the start,
/// the yes green at the end; once answered, the one [chosen] (true: the
/// yes) ticked, the other faint. Null [onAnswer]: no longer to answer.
class TkSlipYesNo extends StatelessWidget {
  const TkSlipYesNo({super.key, required this.yes, required this.no, this.chosen, this.onAnswer, this.named = 'Replies'});
  final String yes, no, named;
  final bool? chosen;
  final ValueChanged<bool>? onAnswer;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final go = onAnswer;
    Widget word(bool which, String label) {
      if (go != null) return TkSlipWord(slipAnswer(label, () => go(which), quiet: !which));
      if (chosen != which) return Semantics(container: true, label: label, excludeSemantics: true, child: Opacity(opacity: 0.45, child: _word(label, t.muted)));
      return Semantics(
        container: true,
        label: 'You chose $label',
        excludeSemantics: true,
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            TkIn.pop(child: TkIcon('b-check', size: 18, stroke: 2.4, color: TkPaperLook.of(context).good)),
            const SizedBox(width: 8),
            Flexible(child: _word(label, t.text)),
          ],
        ),
      );
    }

    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: named,
      child: SizedBox(
        width: double.infinity,
        child: Wrap(alignment: WrapAlignment.spaceBetween, crossAxisAlignment: WrapCrossAlignment.center, spacing: 18, children: [word(false, no), word(true, yes)]),
      ),
    );
  }

  static Widget _word(String label, Color ink) => ConstrainedBox(
    constraints: const BoxConstraints(minHeight: 44),
    child: Align(alignment: Alignment.centerLeft, widthFactor: 1, heightFactor: 1, child: Text(label, style: tkText(size: 15, weight: 600, lineHeight: 1.25, color: ink))),
  );
}

// --- a document's slip (an order, an offer, an invoice, a receipt) ---

/// The top of a document's slip: what it is and its number, the [time] at
/// the end; its [figure], quiet words [over] and [under] it, and its state
/// as a small stamp beside it. Money is never cut: it shrinks to fit.
class TkSlipTop extends StatelessWidget {
  const TkSlipTop({super.key, required this.label, this.time, this.figure = '', this.title = '', this.over = '', this.under = '', this.stamp = '', this.tone = TkStampTone.quiet, this.struck = false, this.says, this.big = false, this.after = '', this.mark = '', this.icon, this.lead, this.end});
  final String label, figure, over, under, stamp;

  /// The title is what the slip is about, as large as a figure's words
  /// ("Braids", "How was your order?").
  final bool big;

  /// Small grey words after the figure ("due").
  final String after;

  /// Before the label, in orange ("Offer").
  final String mark;

  /// A small icon before the label (a saved thing's kind).
  final String? icon;

  /// A picture at the start, beside the title (a calendar page, a face).
  final Widget? lead;

  /// At the title's end (a price, a chevron).
  final Widget? end;

  /// Words in the figure's place (no amount known).
  final String title;
  final Widget? time;
  final TkStampTone tone;

  /// Over with (expired, closed, voided): the figure crossed out.
  final bool struck;

  /// The figure with its words, to a screen reader ("Send exactly ₦1,400").
  final String? says;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 13.5, lineHeight: 1.35, color: t.muted);
    final money = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (over.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 5), child: Text(over, style: quiet)),
        if (title.isNotEmpty) Padding(padding: EdgeInsets.only(top: lead == null ? (big ? 4 : 3) : 0), child: Text(title, style: big ? tkText(size: 18.5, weight: 660, lineHeight: 1.28, letterSpacing: -0.28, color: t.text) : tkText(size: 15.5, weight: 600, lineHeight: 1.35, color: t.text))),
        if (figure.isNotEmpty)
          FittedBox(
            fit: BoxFit.scaleDown,
            alignment: Alignment.centerLeft,
            child: Text.rich(
              TextSpan(
                text: figure,
                children: [if (after.isNotEmpty) TextSpan(text: ' $after', style: tkText(size: 15, weight: 500, lineHeight: 1.25, color: t.muted))],
              ),
              maxLines: 1,
              softWrap: false,
              style: tkText(size: 23, weight: 680, lineHeight: 1.25, letterSpacing: -0.55, color: struck ? t.muted : t.text, decoration: struck ? TextDecoration.lineThrough : null).copyWith(decorationThickness: struck ? 1.2 : null),
            ),
          ),
        if (under.isNotEmpty && lead == null) Text(under, style: quiet),
      ],
    );
    final what = Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(child: says == null ? money : Semantics(label: says, excludeSemantics: true, child: money)),
        if (end != null) ...[const SizedBox(width: 10), end!],
        if (stamp.isNotEmpty) ...[
          const SizedBox(width: 10),
          // A little past the words' edge, as a hand stamps.
          Transform.translate(offset: const Offset(3, 0), child: TkSlipStamp(stamp, tone: tone)),
        ],
      ],
    );
    final said = [if (mark.isNotEmpty) mark, label].join(' · ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (icon != null) Padding(padding: const EdgeInsets.only(right: 7, top: 1), child: TkIcon(icon!, size: 16, color: t.muted)),
            Expanded(
              child: Text.rich(
                TextSpan(
                  children: [
                    if (mark.isNotEmpty) TextSpan(text: mark, style: TextStyle(color: TkLook.of(context).orangeInk, fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 650)])),
                    TextSpan(text: mark.isEmpty ? label : ' · $label'),
                  ],
                ),
                semanticsLabel: said,
                style: tkText(size: 13, lineHeight: 1.35, color: t.muted),
              ),
            ),
            if (time != null) ...[const SizedBox(width: 10), Padding(padding: const EdgeInsets.only(top: 0.5), child: time)],
          ],
        ),
        if (lead == null)
          what
        else
          Padding(
            padding: const EdgeInsets.only(top: 9),
            child: Row(
              children: [
                lead!,
                const SizedBox(width: 13),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [what, if (under.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text(under, style: quiet))],
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// A document's state as a small stamp: one that changes as you look comes
/// down on the paper.
class TkSlipStamp extends StatefulWidget {
  const TkSlipStamp(this.words, {super.key, required this.tone});
  final String words;
  final TkStampTone tone;

  @override
  State<TkSlipStamp> createState() => _TkSlipStampState();
}

class _TkSlipStampState extends State<TkSlipStamp> {
  bool _changed = false;

  @override
  void didUpdateWidget(TkSlipStamp old) {
    super.didUpdateWidget(old);
    if (old.words != widget.words) _changed = true;
  }

  @override
  Widget build(BuildContext context) => TkStamp(key: ValueKey(widget.words), widget.words, tone: widget.tone, small: true, lands: _changed);
}

/// What a document's slip is answered with: its [answers] in words, one
/// alone at the start, and [more] (View order), on a grey row of its own
/// under a hairline.
class TkSlipFoot extends StatelessWidget {
  const TkSlipFoot({super.key, this.answers = const [], this.more, this.spacing = 14, this.size = 15, this.lead});
  final List<TkSlipAnswer> answers;

  /// The answers' words: smaller where three are long.
  final double size;

  /// Said before the answers, at the start ("Paid ₦28,000 on 11 Nov").
  final Widget? lead;
  final TkSlipAnswer? more;
  final double spacing;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      if (answers.isNotEmpty) TkSlipAnswers(answers, start: true, spacing: spacing, size: size, lead: lead),
      if (more != null) ...[
        if (answers.isNotEmpty) Container(height: 1, color: TkPaperLook.of(context).rule),
        TkSlipMore(more!),
      ],
    ],
  );
}

/// A slip's way to its document: grey words, a chevron at the end.
class TkSlipMore extends StatelessWidget {
  const TkSlipMore(this.answer, {super.key, this.end});
  final TkSlipAnswer answer;

  /// Before the chevron: how it stands ("Paid").
  final Widget? end;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = answer;
    return Semantics(
      container: true,
      button: true,
      enabled: a.onTap != null,
      label: a.said ?? a.label,
      onTap: a.onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.98,
        onTap: a.onTap,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 48),
          child: Row(
            children: [
              Expanded(child: Text(a.label, style: tkText(size: a.quiet ? 14.5 : 15, weight: a.quiet ? 530 : 600, lineHeight: 1.25, color: a.quiet ? t.muted : TkLook.of(context).accent))),
              if (end != null) ...[const SizedBox(width: 10), end!],
              if (a.onTap != null) ...[const SizedBox(width: 7), TkIcon('chevron', size: 16, color: t.muted)],
            ],
          ),
        ),
      ),
    );
  }
}

/// Under a slip's seam, rows with a hairline between: its ways to pay, what
/// it was invoiced as, its stars, the way to its document.
class TkSlipStub extends StatelessWidget {
  const TkSlipStub(this.rows, {super.key});
  final List<Widget> rows;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final (i, r) in rows.indexed) ...[if (i > 0) Container(height: 1, color: TkPaperLook.of(context).rule), r],
    ],
  );
}

/// A day torn from a calendar: the month on red, the day large, the weekday
/// under it (a booking's day).
class TkCalendarPage extends StatelessWidget {
  const TkCalendarPage({super.key, required this.month, required this.day, required this.weekday});
  final String month, day, weekday;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return ExcludeSemantics(
      child: MediaQuery.withNoTextScaling(
        child: Container(
          width: 62,
          clipBehavior: Clip.antiAlias,
          decoration: BoxDecoration(
            color: dark ? look.link : const Color(0xFFFFFFFF),
            borderRadius: BorderRadius.circular(11),
            boxShadow: dark ? null : const [BoxShadow(color: Color(0x40282814), offset: Offset(0, 3), blurRadius: 6, spreadRadius: -3)],
          ),
          foregroundDecoration: BoxDecoration(borderRadius: BorderRadius.circular(11), border: Border.all(color: look.seam, width: 1.3)),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: double.infinity,
                height: 20,
                alignment: Alignment.center,
                color: look.calendar,
                child: Text(month.toUpperCase(), style: tkText(size: 11, weight: 680, lineHeight: 1.2, letterSpacing: 0.3, color: const Color(0xFFFFFFFF))),
              ),
              const SizedBox(height: 3),
              Text(day, style: tkText(size: 24, weight: 690, lineHeight: 1.1, letterSpacing: -0.5, color: t.text)),
              Text(weekday, style: tkText(size: 11.5, lineHeight: 1.2, color: t.muted)),
              const SizedBox(height: 6),
            ],
          ),
        ),
      ),
    );
  }
}

/// A small icon and what it says: how long an offer or a number is good
/// for, that a number has expired.
class TkSlipSays extends StatelessWidget {
  const TkSlipSays(this.icon, this.words, {super.key, this.ink, this.iconInk, this.bold = false, this.live = false, this.size = 14.5, this.rest = ''});
  final String icon, words;

  /// After [words] when they are [bold]: the plain rest.
  final String rest;

  /// Quiet, unless given (or [bold]: the words' own).
  final Color? ink, iconInk;
  final bool bold;

  /// Said to a screen reader as it changes.
  final bool live;
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = ink ?? (bold ? t.text : t.muted);
    final line = size * 1.38;
    return Semantics(
      liveRegion: live,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(width: 17, height: MediaQuery.textScalerOf(context).scale(line), child: Center(child: TkIcon(icon, size: 16, stroke: 1.9, color: iconInk ?? c))),
          const SizedBox(width: 7),
          Expanded(child: Text.rich(TextSpan(text: words, children: [if (rest.isNotEmpty) TextSpan(text: ' $rest', style: tkText(size: size, lineHeight: 1.38, color: c))]), style: tkText(size: size, weight: bold || ink != null ? 580 : 400, lineHeight: 1.38, color: c).copyWith(fontFeatures: const [FontFeature.tabularFigures()]))),
        ],
      ),
    );
  }
}

/// A green dot that breathes and what is waited for.
class TkSlipWaits extends StatelessWidget {
  const TkSlipWaits(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) {
    final look = TkPaperLook.of(context);
    return Semantics(
      liveRegion: true,
      child: Row(
        children: [
          SizedBox(
            width: 17,
            height: 17,
            child: Center(
              child: TkPulse(
                color: look.linked.withValues(alpha: 0.5),
                spread: 5,
                period: const Duration(milliseconds: 1800),
                child: Container(
                  width: 9,
                  height: 9,
                  decoration: BoxDecoration(color: look.linked, shape: BoxShape.circle, boxShadow: [BoxShadow(color: look.linked.withValues(alpha: 0.17), spreadRadius: 4)]),
                ),
              ),
            ),
          ),
          const SizedBox(width: 7),
          Expanded(child: Text(words, style: tkText(size: 14.5, weight: 580, lineHeight: 1.38, color: TkTheme.tokens(context).text))),
        ],
      ),
    );
  }
}

/// A part of an account written on a slip (its bank, its number), copied at
/// its end; the icon a tick for a moment once it is.
class TkSlipCopy extends StatefulWidget {
  const TkSlipCopy({super.key, required this.label, required this.words, required this.copy, required this.onCopy, this.spoken, this.big = false});
  final String label, words;

  /// The button, to a screen reader ("Copy the bank").
  final String copy;

  /// The words as a screen reader says them (a number digit by digit).
  final String? spoken;
  final bool big;

  /// None: nothing to copy (one's own number, hidden).
  final Future<void> Function()? onCopy;

  @override
  State<TkSlipCopy> createState() => _TkSlipCopyState();
}

class _TkSlipCopyState extends State<TkSlipCopy> {
  Timer? _back;

  @override
  void dispose() {
    _back?.cancel();
    super.dispose();
  }

  Future<void> _copy() async {
    await widget.onCopy!();
    if (!mounted) return;
    _back?.cancel();
    setState(() => _back = Timer(const Duration(milliseconds: 1500), () => setState(() => _back = null)));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final w = widget;
    final done = _back != null;
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 6),
      child: Row(
        children: [
          Expanded(
            child: MergeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  if (w.label.isNotEmpty) Text(w.label, style: tkText(size: 12.3, lineHeight: 1.35, color: t.muted)),
                  if (w.big)
                    FittedBox(
                      fit: BoxFit.scaleDown,
                      alignment: Alignment.centerLeft,
                      child: Text(w.words, semanticsLabel: w.spoken, maxLines: 1, style: tkText(size: 22, weight: 680, lineHeight: 1.3, letterSpacing: 0.6, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                    )
                  else
                    Text(w.words, semanticsLabel: w.spoken, style: tkText(size: 15.3, weight: 580, lineHeight: 1.3, color: t.text)),
                ],
              ),
            ),
          ),
          if (w.onCopy != null) const SizedBox(width: 10),
          if (w.onCopy != null) TapArea(
            child: Semantics(
              button: true,
              label: w.copy,
              onTap: _copy,
              excludeSemantics: true,
              child: TkPress(
                scale: 0.9,
                onTap: _copy,
                child: SizedBox(
                  width: 26,
                  height: 36,
                  child: Align(
                    alignment: Alignment.centerRight,
                    child: AnimatedSwitcher(
                      duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 260),
                      switchInCurve: Tk.springBounce,
                      transitionBuilder: (child, a) => ScaleTransition(scale: a, child: child),
                      child: TkIcon(key: ValueKey(done), done ? 'b-check' : 'copy', size: 18, stroke: done ? 2.4 : 1.8, color: done ? TkPaperLook.of(context).good : t.muted),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// One line of a slip with a choice at its end, on a dotted line: tapped,
/// it opens the choices.
class TkSlipPick extends StatelessWidget {
  const TkSlipPick({super.key, required this.label, required this.value, required this.onTap});
  final String label, value;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      button: true,
      enabled: onTap != null,
      label: '$label: $value',
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.98,
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 44),
          alignment: Alignment.center,
          child: SizedBox(
            width: double.infinity,
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 8,
              runSpacing: 2,
              children: [
                Text(label, style: tkText(size: 13.7, lineHeight: 1.35, letterSpacing: -0.1, color: t.muted)),
                IntrinsicWidth(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Text(value, style: tkText(size: 13.7, weight: 600, lineHeight: 1.35, letterSpacing: -0.1, color: t.text)),
                          const SizedBox(width: 5),
                          TkIcon('b-caret', size: 14, stroke: 2, color: t.text),
                        ],
                      ),
                      CustomPaint(painter: _Dots(TkPaperLook.of(context).dots), size: const Size(double.infinity, 5)),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
