// Parts the open look's settings pages share (docs/spec/mobile-app-look.md,
// "The open look", "Settings and voice"): whose page it is, a link on the
// green, one of a few in a sheet, steps in order down a line, and a state in
// words at a row's end.

import 'dart:async' show unawaited;

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'filters.dart' show TkChoiceChips;
import 'icon.dart' show TkIcon;
import 'list.dart' show TkEmpty;
import 'look.dart' show TkFace;
import 'kit.dart' show TkPress;
import 'mobile.dart' show TkListRow, TkPanel, TkRoundTick, tkInitials, tkWordsWide;
import 'open.dart';
import 'open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet, tkOnLine;
import 'open_pay.dart' show TkTaskRing;
import 'sheet.dart' show TkSheet;
import 'sure.dart' show TkEvenText;

/// Whose settings they are, at the top of the page: their face large, their
/// name as a title, and quiet lines under it (the email, the role).
class TkWhose extends StatelessWidget {
  const TkWhose({super.key, required this.name, this.lines = const []});
  final String name;
  final List<String> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return tkOnLine(
      MergeSemantics(
        child: Row(
          children: [
            ExcludeSemantics(child: TkFace(tkInitials(name), size: 74, name: name)),
            const SizedBox(width: 17),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(name, style: tkOpenType(name, size: 26, lineHeight: 1.15, color: t.text)),
                  const SizedBox(height: 4),
                  for (final l in lines) Text(l, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// A page's own words, large where it has no figure and no green (Work from
/// your WhatsApp), and what they mean under them.
class TkPageSays extends StatelessWidget {
  const TkPageSays(this.title, {super.key, this.line = '', this.size = 26, this.icon});

  /// Large over the words, tinted, in the accent (a shield).
  final String? icon;
  final String title, line;
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return tkOnLine(
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (icon != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 14),
              child: Align(alignment: Alignment.centerLeft, child: ExcludeSemantics(child: TkIcon(icon!, size: 44, stroke: 1.5, duo: true, color: TkLook.of(context).accent))),
            ),
          Semantics(header: true, child: Text(title, style: tkOpenType(title, size: size, lineHeight: 1.2, color: t.text))),
          if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: Text(line, style: tkText(size: 15, lineHeight: 1.45, color: t.muted))),
        ],
      ),
    );
  }
}

/// On a page's green, what is linked or set: its icon and how it stands
/// ([ink] when it wants a look), a quiet line at the end (since when), the
/// number or name itself, large, and what it does under it.
class TkPineLinked extends StatelessWidget {
  const TkPineLinked({super.key, required this.icon, required this.state, this.ink, this.end = '', required this.figure, this.line = '', this.size = 31, this.children = const []});
  final String icon, state, end, figure, line;
  final Color? ink;
  final double size;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            alignment: WrapAlignment.spaceBetween,
            spacing: 10,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  ExcludeSemantics(child: TkIcon(icon, size: 19, stroke: 1.7, color: TkPine.soft)),
                  const SizedBox(width: 8),
                  Flexible(child: Text(state, style: ink == null ? small : small.merge(tkStandOut(ink)))),
                ],
              ),
              if (end.isNotEmpty) Text(end, style: small),
            ],
          ),
          const SizedBox(height: 8),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(figure, maxLines: 1, style: tkOpenFigure(size: size, color: TkPine.white))),
          if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 7), child: Text(line, style: tkText(size: 15, lineHeight: 1.45, color: TkPine.soft))),
          ...children,
        ],
      ),
    );
  }
}

/// One of a few to choose in a sheet: its words from the edge, the one
/// chosen bold with a filled tick at its end.
class TkPickRow extends StatelessWidget {
  const TkPickRow({super.key, required this.title, this.sub = '', required this.on, this.ring = false, this.onTap});
  final String title, sub;
  final bool on;

  /// An empty ring at the end of those not chosen.
  final bool ring;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    inMutuallyExclusiveGroup: true,
    checked: on,
    child: TkListRow(
      title: title,
      sub: sub,
      subLines: 4,
      titleLines: 2,
      strong: on,
      leading: const SizedBox.shrink(),
      // The same room whether or not it is chosen, so no words move.
      trailing: SizedBox(width: 27, height: 27, child: on || ring ? TkTaskRing(done: on) : null),
      onTap: onTap,
    ),
  );
}

/// One of a few to choose, in a sheet over a page in the open look: the one
/// chosen ticked, or with [goes] each an arrow (nothing is chosen yet: why a
/// rating is reported). [sub] under the title, [foot] under the choices.
/// Null when put away.
Future<T?> showTkPick<T>(BuildContext context, {required String title, String? crumb, String? sub, String foot = '', required List<(T, String, String)> choices, T? value, bool goes = false, bool ring = false}) =>
    showTkOpenSheet<T>(
      context,
      (context) => TkSheet(
        title: title,
        crumb: crumb,
        sub: sub,
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
          children: [
            TkPanel(
              inset: 12,
              children: [
                for (final (v, words, what) in choices)
                  goes
                      ? TkListRow(title: words, titleLines: 2, sub: what, subLines: 4, leading: const SizedBox.shrink(), trailing: const TkGoes(), onTap: () => Navigator.of(context).pop(v))
                      : TkPickRow(title: words, sub: what, on: v == value, ring: ring, onTap: () => Navigator.of(context).pop(v)),
              ],
            ),
            if (foot.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 12), child: TkQuiet(foot)),
          ],
        ),
      ),
    );

/// A row's state in words at its end (Linked, Waiting, Not linked), in
/// [ink] when it says something is on or wants a look.
class TkEndWords extends StatelessWidget {
  const TkEndWords(this.words, {super.key, this.ink});
  final String words;
  final Color? ink;

  TextStyle _style(Color quiet) => tkText(size: 15, weight: ink == null ? 400 : 600, lineHeight: 1.35, color: ink ?? quiet);

  /// How wide it is, for its row ([TkListRow]).
  double wide(BuildContext context) => tkWordsWide(context, words, _style(const Color(0xFF000000)));

  @override
  Widget build(BuildContext context) => Text(words, style: _style(TkTheme.tokens(context).muted));
}

/// A row that opens a page, how many there are before its arrow (Your
/// phones, 3).
class TkEndGoes extends StatelessWidget {
  const TkEndGoes(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => Row(
    mainAxisSize: MainAxisSize.min,
    children: [Text(words, style: tkOpenAmount(color: TkTheme.tokens(context).text)), const SizedBox(width: 10), const TkGoes()],
  );
}

/// One look to choose (Settings, Appearance): a small phone as it will be, in
/// the app's own colours, its name and a round tick. [light] and [dark] both:
/// half and half, as the phone is set.
class TkLookChoice extends StatelessWidget {
  const TkLookChoice({super.key, required this.label, required this.light, required this.dark, required this.on, required this.onTap});
  final String label;
  final bool light;
  final bool dark;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    return Semantics(
      container: true,
      inMutuallyExclusiveGroup: true,
      checked: on,
      label: label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Column(
          children: [
            AnimatedContainer(
              duration: still ? Duration.zero : const Duration(milliseconds: 180),
              curve: Curves.easeOut,
              padding: const EdgeInsets.all(4),
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(22),
                border: Border.all(color: look.accent.withValues(alpha: on ? 1 : 0), width: 2),
              ),
              child: AspectRatio(
                aspectRatio: 0.62,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(16),
                  child: CustomPaint(painter: _SmallPhone(light: light, dark: dark, edge: look.line)),
                ),
              ),
            ),
            const SizedBox(height: 10),
            FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(label, maxLines: 1, style: tkText(size: 15, weight: on ? 600 : 500, color: TkTheme.tokens(context).text)),
            ),
            const SizedBox(height: 8),
            TkRoundTick(on),
          ],
        ),
      ),
    );
  }
}

/// The small phone of a [TkLookChoice]: the green top with its figure, rows
/// with their faces, a button at the foot.
class _SmallPhone extends CustomPainter {
  const _SmallPhone({required this.light, required this.dark, required this.edge});
  final bool light;
  final bool dark;
  final Color edge;

  @override
  void paint(Canvas canvas, Size s) {
    void draw(TkTokens t, TkLook look) {
      Paint p(Color c) => Paint()..color = c;
      RRect r(double x, double y, double w, double h, double q) =>
          RRect.fromRectAndRadius(Rect.fromLTWH(s.width * x, s.height * y, s.width * w, s.height * h), Radius.circular(q));
      canvas
        ..drawRect(Offset.zero & s, p(look.ground))
        ..drawRRect(
          RRect.fromRectAndCorners(Rect.fromLTWH(0, 0, s.width, s.height * 0.36), bottomLeft: const Radius.circular(14), bottomRight: const Radius.circular(14)),
          p(TkPine.ground),
        )
        ..drawRRect(r(0.12, 0.1, 0.34, 0.028, 2), p(TkPine.soft))
        ..drawRRect(r(0.12, 0.165, 0.56, 0.055, 3), p(TkPine.white))
        ..drawRRect(r(0.12, 0.27, 0.26, 0.026, 2), p(TkPine.good));
      for (final (i, c) in [look.lime, look.blue, look.orange].indexed) {
        final y = 0.45 + i * 0.145;
        canvas
          ..drawCircle(Offset(s.width * 0.2, s.height * (y + 0.035)), s.width * 0.08, p(Color.alphaBlend(c.withValues(alpha: 0.3), look.ground)))
          ..drawRRect(r(0.36, y + 0.005, 0.34, 0.026, 2), p(t.text))
          ..drawRRect(r(0.36, y + 0.05, 0.48, 0.022, 2), p(t.muted.withValues(alpha: 0.45)));
      }
      canvas.drawRRect(r(0.12, 0.9, 0.76, 0.05, 6), p(look.accent));
    }

    if (light) draw(tkLight, tkLookOpenLight);
    if (dark) {
      canvas.save();
      if (light) canvas.clipPath(Path()..addPolygon([Offset(s.width, 0), Offset(s.width, s.height), Offset(0, s.height)], true));
      draw(tkDark, tkLookOpenDark);
      canvas.restore();
    }
    canvas.drawRRect(
      RRect.fromRectAndRadius((Offset.zero & s).deflate(0.5), const Radius.circular(16)),
      Paint()
        ..style = PaintingStyle.stroke
        ..color = edge,
    );
  }

  @override
  bool shouldRepaint(_SmallPhone old) => old.light != light || old.dark != dark || old.edge != edge;
}

/// One step of [TkStepsDown]: what to do, a line under it, a short action at
/// its end, and what it needs under them (a field, its button).
typedef TkStepDown = ({String title, String line, Widget? end, List<Widget> body, bool done});

/// Steps in order down a line, each numbered in a ring, ticked once done.
class TkStepsDown extends StatelessWidget {
  const TkStepsDown(this.steps, {super.key});
  final List<TkStepDown> steps;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, s) in steps.indexed)
          Stack(
            children: [
              if (i < steps.length - 1) Positioned(left: 18, top: 30, bottom: 0, child: ColoredBox(color: look.line, child: const SizedBox(width: 2))),
              Padding(
                padding: EdgeInsets.fromLTRB(4, 0, 4, i < steps.length - 1 ? 26 : 4),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Semantics(
                      label: s.done ? 'Step ${i + 1}, done' : 'Step ${i + 1}',
                      excludeSemantics: true,
                      child: Container(
                        width: 30,
                        height: 30,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(shape: BoxShape.circle, color: s.done ? t.primary : null, border: s.done ? null : Border.all(color: tkPinEdge(context), width: 1.6)),
                        child: s.done
                            ? TkIcon('b-check', size: 17, stroke: 2.6, color: t.primaryText)
                            : Text('${i + 1}', textScaler: TextScaler.noScaling, style: tkText(size: 15, weight: 650, lineHeight: 1.2, color: t.text)),
                      ),
                    ),
                    const SizedBox(width: 15),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          ConstrainedBox(
                            constraints: const BoxConstraints(minHeight: 30),
                            child: Row(
                              children: [
                                Expanded(child: Text(s.title, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text))),
                                if (s.end != null) ...[const SizedBox(width: 12), s.end!],
                              ],
                            ),
                          ),
                          if (s.line.isNotEmpty) Text(s.line, style: tkText(size: 14, lineHeight: 1.42, color: t.muted)),
                          ...s.body,
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
      ],
    );
  }
}

/// What a sheet asks before it goes on, in its middle: a mark, [title] when
/// it has one of its own, and the words.
class TkAsks extends StatelessWidget {
  const TkAsks({super.key, required this.icon, this.title = '', required this.words, this.amber = false});
  final String icon, title, words;

  /// It cannot go on here.
  final bool amber;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Semantics(
      liveRegion: true,
      container: true,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(12, 14, 12, 14),
        child: Column(
          children: [
            TkMark(icon, duo: true, ink: amber ? look.orangeInk : look.accent, ground: amber ? tkAmberGround(context) : tkMarkGround(context)),
            const SizedBox(height: 16),
            if (title.isNotEmpty) ...[Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 23, lineHeight: 1.25, color: t.text)), const SizedBox(height: 8)],
            TkEvenText(words, style: tkText(size: 16, lineHeight: 1.48, color: t.muted)),
          ],
        ),
      ),
    );
  }
}

/// Something being got ready, in a page's middle: a ring turning before its
/// words (still with less motion).
class TkWorking extends StatefulWidget {
  const TkWorking(this.words, {super.key});
  final String words;

  @override
  State<TkWorking> createState() => _TkWorkingState();
}

class _TkWorkingState extends State<TkWorking> with SingleTickerProviderStateMixin {
  late final _a = AnimationController(vsync: this, duration: const Duration(milliseconds: 900));

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (MediaQuery.maybeDisableAnimationsOf(context) ?? false) {
      _a.stop();
    } else if (!_a.isAnimating) {
      _a.repeat();
    }
  }

  @override
  void dispose() {
    _a.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    label: widget.words,
    excludeSemantics: true,
    child: Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        RotationTransition(
          turns: _a,
          child: CustomPaint(size: const Size.square(20), painter: _Turning(TkLook.of(context).line, TkLook.of(context).accent)),
        ),
        const SizedBox(width: 12),
        Flexible(child: Text(widget.words, style: tkText(size: 16, lineHeight: 1.4, color: TkTheme.tokens(context).muted))),
      ],
    ),
  );
}

class _Turning extends CustomPainter {
  _Turning(this.track, this.arc);
  final Color track, arc;

  @override
  void paint(Canvas canvas, Size size) {
    final box = (Offset.zero & size).deflate(1.3);
    final p = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 2.4
      ..strokeCap = StrokeCap.round;
    canvas.drawOval(box, p..color = track);
    canvas.drawArc(box, -1.6, 1.6, false, p..color = arc);
  }

  @override
  bool shouldRepaint(_Turning old) => old.track != track || old.arc != arc;
}

/// A quieter thing to do under a page's main button, in words, in the
/// middle: another way, or a way out ([quiet], in grey).
class TkMiddleWords extends StatelessWidget {
  const TkMiddleWords(this.label, {super.key, this.onTap, this.semantics, this.quiet = false});
  final String label;
  final VoidCallback? onTap;
  final String? semantics;
  final bool quiet;

  @override
  Widget build(BuildContext context) => Center(
    child: TkInWords(label: label, semantics: semantics, size: 15.5, quiet: quiet, room: const EdgeInsets.fromLTRB(16, 9, 20, 9), onTap: onTap),
  );
}

/// How far a few steps are, over the page's words: a bar each, those reached
/// filled.
class TkStepBars extends StatelessWidget {
  const TkStepBars({super.key, required this.at, required this.of});

  /// The step now, from 1.
  final int at;
  final int of;

  @override
  Widget build(BuildContext context) => Semantics(
    label: 'Step $at of $of',
    child: Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Row(
        children: [
          for (var i = 1; i <= of; i++) ...[
            if (i > 1) const SizedBox(width: 6),
            Expanded(
              child: Container(
                height: 4,
                decoration: BoxDecoration(color: i <= at ? TkTheme.tokens(context).primary : TkLook.of(context).line, borderRadius: BorderRadius.circular(2)),
              ),
            ),
          ],
        ],
      ),
    ),
  );
}

/// A page that could not be read, in its middle: [title] ("Couldn’t load
/// your places"), why under it, and Try again.
class TkNotLoaded extends StatefulWidget {
  const TkNotLoaded(this.title, {super.key, required this.why, required this.onTry});
  final String title, why;

  /// Reads it again; the words say so until it answers.
  final Future<void> Function() onTry;

  @override
  State<TkNotLoaded> createState() => _TkNotLoadedState();
}

class _TkNotLoadedState extends State<TkNotLoaded> {
  bool _trying = false;

  Future<void> _again() async {
    setState(() => _trying = true);
    await widget.onTry();
    if (mounted) setState(() => _trying = false);
  }

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    container: true,
    explicitChildNodes: true,
    child: TkEmpty(mark: 'b-alert', ring: true, amber: true, title: widget.title, line: widget.why, action: TkMiddleWords(_trying ? 'Trying…' : 'Try again', onTap: _trying ? null : () => unawaited(_again()))),
  );
}

/// A row's turn among others that are in an order (which place gets an
/// order first), on a soft round where a face would be.
class TkTurn extends StatelessWidget {
  const TkTurn(this.n, {super.key});
  final int n;

  @override
  Widget build(BuildContext context) => Container(
    width: 46,
    height: 46,
    alignment: Alignment.center,
    decoration: BoxDecoration(color: TkLook.of(context).soft, shape: BoxShape.circle),
    child: Text('$n', textScaler: TextScaler.noScaling, style: tkOpenAmount(size: 17, weight: 700, color: TkLook.of(context).icon)),
  );
}

/// One of a few short words to choose in a sheet, as chips (an hour, how
/// long): a tap chooses and shuts it. Null when put away.
Future<T?> showTkPickChips<T extends Object>(BuildContext context, {required String title, String? sub, required List<(T, String)> chips, required T value}) => showTkOpenSheet<T>(
  context,
  (context) => TkSheet(
    title: title,
    sub: sub,
    fit: true,
    body: ListView(
      shrinkWrap: true,
      padding: EdgeInsets.fromLTRB(20, 8, 20, 30 + MediaQuery.paddingOf(context).bottom),
      children: [TkChoiceChips<T>(label: title, chips: chips, on: value, onPick: (v) => Navigator.of(context).pop(v))],
    ),
  ),
);

/// Who a page is about, in its middle: the [face] large, the name, a line
/// under it (how many are in the group, when last seen), and quiet [words]
/// (what happens next). What to do about it is at the page's foot.
class TkMeet extends StatelessWidget {
  const TkMeet({super.key, required this.face, required this.name, this.line = '', this.words = '', this.about = '', this.top = 34, this.onFace, this.faceSays = '', this.children = const []});
  final Widget face;
  final String name, line, words;

  /// Its own words about itself (a group's description).
  final String about;
  final double top;

  /// Changes the picture: a small camera on it. [faceSays] to a screen
  /// reader.
  final VoidCallback? onFace;
  final String faceSays;

  /// More under the name (what can be done).
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: EdgeInsets.fromLTRB(20, top, 20, 8),
      child: Column(
        children: [
          if (onFace == null)
            ExcludeSemantics(child: face)
          else
            Semantics(
              button: true,
              label: faceSays,
              excludeSemantics: true,
              onTap: onFace,
              child: GestureDetector(
                behavior: HitTestBehavior.opaque,
                onTap: onFace,
                child: Stack(
                  clipBehavior: Clip.none,
                  children: [
                    face,
                    Positioned(
                      right: -1,
                      bottom: -1,
                      child: Container(
                        width: 40,
                        height: 40,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(shape: BoxShape.circle, color: t.primary, border: Border.all(color: TkLook.of(context).ground, width: 3)),
                        child: TkIcon('b-camera', size: 18, stroke: 1.8, color: t.primaryText),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          const SizedBox(height: 16),
          Semantics(header: true, child: Text(name, textAlign: TextAlign.center, style: tkOpenType(name, size: 28, lineHeight: 1.2, color: t.text))),
          if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(line, textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.4, color: t.muted))),
          if (about.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 10), child: TkEvenText(about, style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
          if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 20), child: TkEvenText(words, style: tkText(size: 15, lineHeight: 1.45, color: t.muted))),
          ...children,
        ],
      ),
    );
  }
}

/// One thing to know before agreeing: its icon, a few words, and the whole
/// of it under them.
class TkPoint extends StatelessWidget {
  const TkPoint({super.key, required this.icon, required this.title, required this.words});
  final String icon, title, words;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 0, 4, 0),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ExcludeSemantics(child: SizedBox(width: 28, child: Center(child: TkIcon(icon, size: 25, stroke: 1.7, duo: true, color: TkLook.of(context).icon)))),
            const SizedBox(width: 16),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(title, style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
                  const SizedBox(height: 2),
                  Text(words, style: tkText(size: 14.5, lineHeight: 1.48, color: t.muted)),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
