// Parts the school's pages draw with in the open look (docs/spec/
// mobile-app-look.md, "The open look", "The school"): a page's figure with
// no green, figures side by side between lines, and the gate's answer, the
// whole screen in its colour.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkPress;
import 'look.dart' show TkProgress;
import 'mobile.dart' show tkInitials, tkWordsWide;
import 'open.dart';
import 'look.dart' show TkFace, TkSplitBar;
import 'open_money.dart' show TkWide, tkOnLine;
import 'tap_area.dart' show TapArea;

/// A page's figure on the page itself, where the green is not the page's
/// (how many are cleared, a class's average): what it is and what stands at
/// the line's end, the figure with its words after it ("of 418 students"),
/// a line under, a bar.
class TkPageFigure extends StatelessWidget {
  const TkPageFigure({super.key, required this.label, this.labelInk, this.end = '', this.endInk, required this.figure, this.after = '', this.line = '', this.level, this.levelInk, this.levelSaid, this.semanticsLabel, this.children = const []});
  final String label, end, figure, after, line;

  /// [label] in a colour, bold: how the thing stands ("Collecting").
  final Color? labelInk;

  /// [end] in a colour, bold (Current).
  final Color? endInk;

  /// 0 to 1: how far, as a bar.
  final double? level;
  final Color? levelInk;
  final String? levelSaid;
  final String? semanticsLabel;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final small = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: semanticsLabel,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 10,
              children: [
                if (label.isNotEmpty) Text(label, style: labelInk == null ? small : small.merge(tkStandOut(labelInk!))),
                if (end.isNotEmpty) Text(end, style: endInk == null ? small : small.merge(tkStandOut(endInk!))),
              ],
            ),
            const SizedBox(height: 2),
            // A figure on its own is one word: smaller where it does not
            // fit, never broken.
            if (after.isEmpty)
              FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(figure, maxLines: 1, style: tkOpenFigure(size: 38, color: t.text)))
            else
              Text.rich(
                TextSpan(
                  text: figure,
                  style: tkOpenFigure(size: 38, color: t.text),
                  children: [TextSpan(text: '  $after', style: tkText(size: 16, lineHeight: 1.35, color: t.muted))],
                ),
              ),
            if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text(line, style: small)),
            if (level != null) Padding(padding: const EdgeInsets.only(top: 14), child: TkProgress(level!.clamp(0.0, 1.0), color: levelInk ?? TkLook.of(context).on, semanticsLabel: levelSaid ?? label)),
            ...children,
          ],
        ),
      ),
    );
  }
}

/// A few figures side by side between two lines (To add, To update,
/// Families), each what it is over it and an optional line under. One under
/// the other where a word would break.
class TkFigureLine extends StatelessWidget {
  const TkFigureLine(this.items, {super.key});
  final List<({String words, String figure, String line})> items;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final line = BorderSide(color: TkLook.of(context).line);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    Widget one(({String words, String figure, String line}) x) => MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(x.words, style: small),
          const SizedBox(height: 2),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(x.figure, maxLines: 1, style: tkOpenFigure(size: 21, color: t.text))),
          if (x.line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text(x.line, style: small)),
        ],
      ),
    );
    return Container(
      margin: const EdgeInsets.only(top: 8),
      decoration: BoxDecoration(border: Border(top: line, bottom: line)),
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: LayoutBuilder(
        builder: (context, box) {
          final part = box.maxWidth / items.length - 16;
          final stacked = items.any((x) => tkWordsWide(context, x.words, small, word: true) > part);
          if (stacked) {
            return Padding(
              padding: const EdgeInsets.symmetric(vertical: 14),
              child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [for (final (i, x) in items.indexed) ...[if (i > 0) const SizedBox(height: 12), one(x)]]),
            );
          }
          return IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, x) in items.indexed)
                  Expanded(
                    child: Container(
                      padding: EdgeInsets.fromLTRB(i > 0 ? 14 : 0, 14, 4, 15),
                      decoration: BoxDecoration(border: i > 0 ? Border(left: line) : null),
                      child: one(x),
                    ),
                  ),
              ],
            ),
          );
        },
      ),
    );
  }
}

/// The gate's answer, the whole screen in its colour so it is seen from a
/// distance: green for come in, orange for see the bursar.
class TkVerdict extends StatelessWidget {
  const TkVerdict({super.key, required this.ok, required this.title, required this.line, required this.name, required this.where, required this.button, required this.onAgain});
  final bool ok;
  final String title, line, name, where, button;
  final VoidCallback onAgain;

  @override
  Widget build(BuildContext context) {
    final ink = ok ? const Color(0xFFFFFFFF) : const Color(0xFF2B1503);
    final deep = ok ? const Color(0xFF0E5A37) : const Color(0xFFF0A04B);
    final pad = MediaQuery.paddingOf(context);
    return DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(begin: const Alignment(0.35, -1), end: const Alignment(-0.35, 1), colors: ok ? const [Color(0xFF1D7A4E), Color(0xFF0E5A37)] : [deep, deep]),
      ),
      child: Padding(
        padding: EdgeInsets.fromLTRB(20, 10 + pad.top, 20, 20 + pad.bottom),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Align(
              alignment: Alignment.centerRight,
              child: TapArea(
                child: Semantics(
                  button: true,
                  label: 'Close',
                  excludeSemantics: true,
                  onTap: onAgain,
                  child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: onAgain, child: SizedBox(width: 48, height: 48, child: Center(child: TkIcon('b-x', size: 26, color: ink)))),
                ),
              ),
            ),
            Expanded(
              child: Center(
                child: SingleChildScrollView(
                  child: Semantics(
                    liveRegion: true,
                    label: '$title. $line $name, $where',
                    excludeSemantics: true,
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Container(
                          width: 132,
                          height: 132,
                          alignment: Alignment.center,
                          decoration: BoxDecoration(color: ink, shape: BoxShape.circle),
                          child: TkIcon(ok ? 'b-check' : 'b-person', size: 74, stroke: 1.8, color: deep),
                        ),
                        const SizedBox(height: 30),
                        FittedBox(fit: BoxFit.scaleDown, child: Text(title, maxLines: 1, style: tkOpenType(title, size: ok ? 44 : 38, lineHeight: 1.1, color: ink))),
                        const SizedBox(height: 8),
                        Text(line, textAlign: TextAlign.center, style: tkText(size: 18, lineHeight: 1.4, color: ink)),
                        Container(width: 56, height: 2, margin: const EdgeInsets.symmetric(vertical: 30), color: ink.withValues(alpha: 0.35)),
                        Text(name, textAlign: TextAlign.center, style: tkText(size: 26, weight: 650, lineHeight: 1.3, color: ink)),
                        const SizedBox(height: 4),
                        Text(where, textAlign: TextAlign.center, style: tkText(size: 17, lineHeight: 1.4, color: ink)),
                      ],
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(height: 16),
            Semantics(
              button: true,
              label: button,
              excludeSemantics: true,
              onTap: onAgain,
              child: TkPress(
                onTap: onAgain,
                child: Container(
                  constraints: const BoxConstraints(minHeight: 56),
                  padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 12),
                  alignment: Alignment.center,
                  decoration: BoxDecoration(color: ink, borderRadius: BorderRadius.circular(999)),
                  child: Text(button, textAlign: TextAlign.center, style: tkText(size: 17, weight: 600, lineHeight: 1.3, color: deep)),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// What comes in order down a line, each with its own action at its end (a
/// year's terms: Current, Start): a ring each, the name, its lines under.
class TkRailRows extends StatelessWidget {
  const TkRailRows(this.rows, {super.key});
  final List<({String title, List<String> lines, Widget? end, VoidCallback? onTap})> rows;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final first = MediaQuery.textScalerOf(context).scale(16.5) * 1.3;
    final line = ColoredBox(color: look.line, child: const SizedBox(width: 2));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (i, r) in rows.indexed)
          Stack(
            children: [
              if (i > 0) Positioned(left: 10, top: 0, height: first / 2 + 1, child: line),
              if (i < rows.length - 1) Positioned(left: 10, top: 8 + first / 2 + 7, bottom: 0, child: line),
              Positioned(
                left: 4,
                top: 8 + first / 2 - 7,
                child: Container(width: 14, height: 14, decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: look.on, width: 2.4))),
              ),
              Padding(
                padding: const EdgeInsets.fromLTRB(34, 8, 4, 14),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      child: Semantics(
                        button: r.onTap != null,
                        child: GestureDetector(
                          behavior: HitTestBehavior.opaque,
                          onTap: r.onTap,
                          child: ConstrainedBox(
                            constraints: const BoxConstraints(minHeight: 48),
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(r.title, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                                for (final x in r.lines) Text(x, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
                              ],
                            ),
                          ),
                        ),
                      ),
                    ),
                    if (r.end != null) Padding(padding: const EdgeInsets.only(left: 12), child: r.end),
                  ],
                ),
              ),
            ],
          ),
      ],
    );
  }
}

/// What a list comes to, under it: its words and the lines under them, the
/// figure at the end; under them where it does not fit.
class TkComesTo extends StatelessWidget {
  const TkComesTo({super.key, required this.words, this.lines = const [], required this.figure});
  final String words, figure;
  final List<String> lines;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 14.5, lineHeight: 1.45, color: t.muted);
    final big = tkOpenFigure(size: 30, color: t.text);
    final said = Column(crossAxisAlignment: CrossAxisAlignment.start, children: [Text(words, style: quiet), for (final x in lines) Text(x, style: quiet)]);
    return MergeSemantics(
      child: Container(
        margin: const EdgeInsets.symmetric(horizontal: 4),
        padding: const EdgeInsets.only(top: 18),
        decoration: BoxDecoration(border: Border(top: BorderSide(color: TkLook.of(context).line))),
        child: LayoutBuilder(
          builder: (context, box) {
            final amount = FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(figure, maxLines: 1, style: big));
            final wide = tkWordsWide(context, figure, big);
            if (box.maxWidth - wide < 130 || MediaQuery.textScalerOf(context).scale(14.5) > 19) return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [said, const SizedBox(height: 4), amount]);
            return Row(crossAxisAlignment: CrossAxisAlignment.end, children: [Expanded(child: said), const SizedBox(width: 12), Text(figure, maxLines: 1, style: big)]);
          },
        ),
      ),
    );
  }
}

/// The colours a school's shares are told apart by, on the page: done,
/// what is next, what waits, what went wrong.
({Color done, Color next, Color waits, Color wrong}) tkSchoolShares(BuildContext context) => TkTheme.of(context).mode == TkMode.dark
    ? (done: TkLook.of(context).on, next: const Color(0xFF7FD6BF), waits: const Color(0xFFFFB45E), wrong: const Color(0xFFFF8A80))
    : (done: TkLook.of(context).on, next: const Color(0xFF8CC63F), waits: const Color(0xFFE98A2B), wrong: const Color(0xFFD9483F));

/// Where a class's students lie, 0 to 100: the lowest, the average and the
/// top on one line, the two ends named under it.
class TkSpread extends StatelessWidget {
  const TkSpread({super.key, required this.low, required this.lowName, required this.average, required this.top, required this.topName});
  final double low, average, top;
  final String lowName, topName;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final over = tkWordsWide(context, 'average', small);
    double at(double v) => v.clamp(0.0, 100.0) / 100;
    Widget end(String words, double v, String name, CrossAxisAlignment side) => Column(
      crossAxisAlignment: side,
      children: [
        Text(words, style: small),
        Text(v.toStringAsFixed(1), style: tkOpenFigure(size: 19, color: t.text)),
        Text(name, textAlign: side == CrossAxisAlignment.end ? TextAlign.end : TextAlign.start, style: small),
      ],
    );
    return Semantics(
      label: 'Lowest ${low.toStringAsFixed(1)}, $lowName. Average ${average.toStringAsFixed(1)}. Top ${top.toStringAsFixed(1)}, $topName',
      excludeSemantics: true,
      child: Padding(
        padding: const EdgeInsets.only(top: 12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            LayoutBuilder(
              builder: (context, box) {
                final w = box.maxWidth;
                Widget dot(double v, double side, {bool full = false}) => Positioned(
                  left: (at(v) * w - side / 2).clamp(0.0, w - side),
                  top: 9 - side / 2,
                  child: Container(
                    width: side,
                    height: side,
                    decoration: BoxDecoration(shape: BoxShape.circle, color: full ? look.on : look.ground, border: Border.all(color: look.on, width: 3.5)),
                  ),
                );
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Padding(padding: EdgeInsets.only(left: (at(average) * w - over / 2).clamp(0.0, w - over < 0 ? 0.0 : w - over)), child: Text('average', style: small)),
                    const SizedBox(height: 5),
                    SizedBox(
                      height: 18,
                      child: Stack(
                        children: [
                          Positioned(left: 0, right: 0, top: 5, height: 8, child: DecoratedBox(decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(9)))),
                          Positioned(
                            left: at(low) * w,
                            width: (at(top) - at(low)).clamp(0.0, 1.0) * w,
                            top: 5,
                            height: 8,
                            child: ColoredBox(color: dark ? const Color(0xFF3F6B3C) : const Color(0xFFBFE3A0)),
                          ),
                          dot(low, 14),
                          dot(top, 14),
                          dot(average, 18, full: true),
                        ],
                      ),
                    ),
                  ],
                );
              },
            ),
            const SizedBox(height: 8),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: end('Lowest', low, lowName, CrossAxisAlignment.start)),
                const SizedBox(width: 12),
                Expanded(child: end('Top', top, topName, CrossAxisAlignment.end)),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// A subject and how it was scored: its name and a line, the figure with a
/// word under it, a bar to 100 with the pass mark on it, red below it. No
/// [level], no bar (not in yet, an exam missed).
class TkScoreRow extends StatelessWidget {
  const TkScoreRow({super.key, required this.title, this.sub = '', this.figure = '', this.end = '', this.endInk, this.level, this.mark, this.failed = false, this.onTap, this.semanticsLabel});
  final String title, sub, figure, end;

  /// [end] in a colour, bold: what the row's tap does, or how it stands.
  final Color? endInk;

  /// 0 to 100.
  final double? level, mark;
  final bool failed;
  final VoidCallback? onTap;
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final money = tkOpenAmount(size: 16.5, weight: 600, color: t.text);
    final word = tkText(size: 14, lineHeight: 1.35, color: t.muted);
    final name = tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text);
    final wide = [if (figure.isNotEmpty) tkWordsWide(context, figure, money), if (end.isNotEmpty) tkWordsWide(context, end, word)].fold(0.0, (a, b) => a > b ? a : b);
    // Large text: what stands at the end goes under the words it would split.
    final longest = [tkWordsWide(context, title, name, word: true), tkWordsWide(context, sub, word, word: true)].fold(0.0, (a, b) => a > b ? a : b);
    final under = wide + longest + 12 > MediaQuery.sizeOf(context).width - 44;
    final ends = [
      if (figure.isNotEmpty) Text(figure, maxLines: 1, style: money),
      if (end.isNotEmpty) Text(end, maxLines: 1, style: endInk == null ? word : word.merge(tkStandOut(endInk!))),
    ];
    final row = Padding(
      padding: const EdgeInsets.fromLTRB(4, 14, 4, 14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: name),
                    if (sub.isNotEmpty) Text(sub, style: word),
                    if (under) Wrap(spacing: 12, children: ends),
                  ],
                ),
              ),
              if (!under && ends.isNotEmpty) ...[const SizedBox(width: 12), Column(crossAxisAlignment: CrossAxisAlignment.end, children: ends)],
            ],
          ),
          if (level != null)
            Padding(
              padding: const EdgeInsets.only(top: 7),
              child: LayoutBuilder(
                builder: (context, box) => SizedBox(
                  height: 9,
                  child: Stack(
                    children: [
                      Positioned(left: 0, right: 0, top: 2, height: 5, child: DecoratedBox(decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(9)))),
                      Positioned(left: 0, width: (level! / 100).clamp(0.0, 1.0) * box.maxWidth, top: 2, height: 5, child: DecoratedBox(decoration: BoxDecoration(color: failed ? tkSchoolShares(context).wrong : look.on, borderRadius: BorderRadius.circular(9)))),
                      if (mark != null && mark! > 0) Positioned(left: (mark! / 100).clamp(0.0, 1.0) * box.maxWidth, top: 0, width: 1.5, height: 9, child: ColoredBox(color: t.muted)),
                    ],
                  ),
                ),
              ),
            ),
        ],
      ),
    );
    return MergeSemantics(
      child: Semantics(button: onTap != null, label: semanticsLabel, child: TkPress(onTap: onTap, scale: 0.985, child: row)),
    );
  }
}

/// A thing rated out of five: its name, five dots, the figure.
class TkFiveDots extends StatelessWidget {
  const TkFiveDots(this.name, this.value, {super.key});
  final String name;
  final int value;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Semantics(
      label: '$name, $value of 5',
      excludeSemantics: true,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 13),
        child: Row(
          children: [
            Expanded(child: Text(name, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text))),
            for (var i = 1; i <= 5; i++) Padding(padding: const EdgeInsets.only(left: 6), child: Container(width: 11, height: 11, decoration: BoxDecoration(shape: BoxShape.circle, color: i <= value ? look.on : look.line))),
            const SizedBox(width: 14),
            Text('$value', style: tkOpenAmount(size: 16.5, weight: 600, color: t.text)),
          ],
        ),
      ),
    );
  }
}

/// A figure as it is and as it would be, an arrow between, each with a line
/// under it (72, B · 2nd; 81, A · 1st).
class TkNowAfter extends StatelessWidget {
  const TkNowAfter({super.key, required this.now, this.nowLine = '', required this.after, this.afterLine = ''});
  final String now, nowLine, after, afterLine;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    Widget one(String words, String figure, String line, bool last) => Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(words, style: small),
        Text(figure, maxLines: 1, style: tkOpenFigure(size: 44, color: last ? t.text : t.muted)),
        if (line.isNotEmpty) Text(line, style: last ? small.merge(tkStandOut(TkLook.of(context).accent)) : small),
      ],
    );
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.only(top: 14, bottom: 6),
        child: FittedBox(
          fit: BoxFit.scaleDown,
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              one('Now', now, nowLine, false),
              Padding(padding: const EdgeInsets.symmetric(horizontal: 22), child: ExcludeSemantics(child: TkIcon('b-arrow', size: 26, stroke: 1.8, color: t.muted))),
              one('After', after, afterLine, true),
            ],
          ),
        ),
      ),
    );
  }
}

/// Words someone wrote, as they wrote them, and who under them.
class TkQuoted extends StatelessWidget {
  const TkQuoted(this.words, this.by, {super.key});
  final String words, by;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text('“$words”', style: tkOpenType(words, size: 18, lineHeight: 1.42, color: t.text)),
            if (by.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(by, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted))),
          ],
        ),
      ),
    );
  }
}

/// One to five, a box each, the one given filled (Neatness, 4); tapped
/// again, none is given.
class TkOneToFive extends StatelessWidget {
  const TkOneToFive({super.key, required this.name, required this.value, required this.words, required this.onPick});
  final String name;
  final int value;

  /// What each means, for a screen reader (Poor to Excellent).
  final List<String> words;
  final ValueChanged<int> onPick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return tkOnLine(
      Semantics(
        container: true,
        explicitChildNodes: true,
        label: name,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(name, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
            const SizedBox(height: 9),
            Row(
              children: [
                for (var i = 1; i <= 5; i++) ...[
                  if (i > 1) const SizedBox(width: 9),
                  Expanded(
                    child: Semantics(
                      button: true,
                      selected: value == i,
                      label: '$name $i, ${words[i - 1]}',
                      excludeSemantics: true,
                      onTap: () => onPick(value == i ? 0 : i),
                      child: TkPress(
                        onTap: () => onPick(value == i ? 0 : i),
                        child: Container(
                          height: 48,
                          alignment: Alignment.center,
                          decoration: BoxDecoration(
                            color: value == i ? look.on : null,
                            borderRadius: BorderRadius.circular(15),
                            border: value == i ? null : Border.all(color: tkOpenEdge(context), width: 1.4),
                          ),
                          child: Text('$i', maxLines: 1, style: tkText(size: 16, weight: 650, color: value == i ? look.ground : t.text)),
                        ),
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// What one thing was read as (a sheet's heading, the assessment it is): the
/// words, an arrow, what they became. [faint]: it became nothing.
class TkBecame extends StatelessWidget {
  const TkBecame(this.from, this.to, {super.key, this.faint = false});
  final String from, to;
  final bool faint;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      label: '$from read as $to',
      excludeSemantics: true,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 9),
        child: Row(
          children: [
            Expanded(child: Text(from, style: tkText(size: 16, lineHeight: 1.35, color: t.text))),
            const SizedBox(width: 12),
            TkIcon('b-arrow', size: 16, stroke: 1.8, color: t.muted),
            const SizedBox(width: 10),
            Flexible(child: Text(to, textAlign: TextAlign.end, style: tkText(size: 16, weight: faint ? 400 : 600, lineHeight: 1.35, color: faint ? t.muted : t.text))),
          ],
        ),
      ),
    );
  }
}

/// What a subject's marks are made of (CA1 10, Exam 70): a bar in parts, each
/// named with its marks under its own; a list where a name would not fit
/// under its part (large text, many of them).
class TkMarksBar extends StatelessWidget {
  const TkMarksBar(this.parts, {super.key});
  final List<(String, num)> parts;

  @override
  Widget build(BuildContext context) {
    if (parts.isEmpty) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    final to = tkSchoolShares(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // In the dark the last is the lime, so none before it is a green near it.
    final before = dark ? [to.next, const Color(0xFFFFDE82), const Color(0xFF8FC1FF), to.waits, const Color(0xFFB9A6FF)] : [to.next, const Color(0xFF5FB79B), const Color(0xFFF2C14E), to.waits, const Color(0xFF8B79D9)];
    // The last (the exam) in the page's own green.
    Color of(int i) => i == parts.length - 1 ? to.done : before[i % before.length];
    String marks(num n) => n == n.roundToDouble() ? '${n.toInt()}' : '$n';
    final name = tkText(size: 15, weight: 650, lineHeight: 1.35, color: t.text);
    return LayoutBuilder(
      builder: (context, box) {
        // Never so narrow that its name is lost: a small part is given a
        // little more than its share.
        final shares = [for (final p in parts) p.$2 < 16 ? 16.0 : p.$2.toDouble()];
        final all = shares.fold<double>(0, (a, b) => a + b);
        final room = box.maxWidth - 8 - 4.0 * (parts.length - 1);
        final fits = [for (final (i, p) in parts.indexed) tkWordsWide(context, p.$1, name) <= room * shares[i] / all].every((x) => x);
        if (!fits) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 14, 4, 4),
                child: TkSplitBar(height: 9, legend: false, parts: [for (final (i, p) in parts.indexed) (label: p.$1, share: p.$2.round(), color: of(i))]),
              ),
              TkKeyLines(large: true, [for (final (i, p) in parts.indexed) (color: of(i), words: p.$1, amount: marks(p.$2))]),
            ],
          );
        }
        return Padding(
          padding: const EdgeInsets.fromLTRB(4, 14, 4, 4),
          child: Row(
            children: [
              for (final (i, p) in parts.indexed) ...[
                if (i > 0) const SizedBox(width: 4),
                Expanded(
                  flex: (shares[i] * 100).round(),
                  child: MergeSemantics(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Container(height: 9, decoration: BoxDecoration(color: of(i), borderRadius: BorderRadius.circular(9))),
                        const SizedBox(height: 9),
                        Text(p.$1, maxLines: 1, style: name),
                        Text(marks(p.$2), style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
                      ],
                    ),
                  ),
                ),
              ],
            ],
          ),
        );
      },
    );
  }
}

/// One on a register being filled in: the face, the name, its line, the score
/// large at the end.
class TkRegisterRow {
  const TkRegisterRow({required this.name, this.line = '', this.value = '', this.doubt = false, this.here = false, this.semanticsLabel, this.onTap});
  final String name, line, value;

  /// Not sure of it: in amber.
  final bool doubt;

  /// The one just said: on a soft green across the page.
  final bool here;
  final String? semanticsLabel;
  final VoidCallback? onTap;
}

/// A register as it fills (scores read aloud): see [TkRegisterRow].
class TkRegister extends StatelessWidget {
  const TkRegister(this.rows, {super.key});
  final List<TkRegisterRow> rows;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    Widget one(TkRegisterRow r) {
      final blank = r.value.isEmpty;
      final words = !blank && !RegExp('[0-9]').hasMatch(r.value);
      final row = Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 12),
        child: Row(
          children: [
            ExcludeSemantics(child: TkFace(tkInitials(r.name), size: 46, name: r.name)),
            const SizedBox(width: 16),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(r.name, style: tkText(size: 17, weight: 500, lineHeight: 1.3, color: t.text)),
                  if (r.line.isNotEmpty) Text(r.line, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
                ],
              ),
            ),
            const SizedBox(width: 12),
            Text(blank ? '–' : r.value, style: tkOpenAmount(size: words ? 16 : 23, weight: blank ? 400 : 700, color: r.doubt ? look.orangeInk : (blank ? t.muted : t.text))),
          ],
        ),
      );
      final pressed = MergeSemantics(
        child: Semantics(button: r.onTap != null, label: r.semanticsLabel, excludeSemantics: r.semanticsLabel != null, onTap: r.semanticsLabel == null ? null : r.onTap, child: TkPress(onTap: r.onTap, scale: 0.985, child: row)),
      );
      if (!r.here) return pressed;
      return TkWide(child: ColoredBox(color: dark ? const Color(0xFF12211A) : const Color(0xFFF1F8E8), child: Padding(padding: const EdgeInsets.symmetric(horizontal: 16), child: pressed)));
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 4),
        for (final (i, r) in rows.indexed) ...[
          if (i > 0 && !r.here && !rows[i - 1].here) Container(height: 1, margin: const EdgeInsets.only(left: 66, right: 4), color: look.line),
          one(r),
        ],
      ],
    );
  }
}

/// What is being read aloud, on the green over the page's end: how long, the
/// last words heard, the sound, Pause and Done.
class TkHearing extends StatelessWidget {
  const TkHearing({super.key, required this.time, required this.words, required this.wave, required this.quiet, required this.main});
  final String time, words;
  final Widget wave, quiet, main;

  @override
  Widget build(BuildContext context) {
    final soft = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft).copyWith(fontFeatures: const [FontFeature.tabularFigures()]);
    return ClipRRect(
      borderRadius: const BorderRadius.vertical(top: Radius.circular(34)),
      child: TkPine(
        child: Padding(
          padding: EdgeInsets.fromLTRB(20, 18, 20, 18 + MediaQuery.paddingOf(context).bottom),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(time, style: soft),
                  const SizedBox(width: 16),
                  Expanded(child: Text(words, textAlign: TextAlign.end, maxLines: 2, overflow: TextOverflow.ellipsis, style: soft)),
                ],
              ),
              Padding(padding: const EdgeInsets.symmetric(vertical: 8), child: SizedBox(height: 46, child: wave)),
              const SizedBox(height: 6),
              Row(children: [Expanded(flex: 10, child: quiet), const SizedBox(width: 12), Expanded(flex: 14, child: main)]),
            ],
          ),
        ),
      ),
    );
  }
}

/// A button on [TkHearing]: filled in lime, or a line round it.
class TkHearingButton extends StatelessWidget {
  const TkHearingButton(this.label, {super.key, this.semantics, this.filled = false, this.bare = false, this.onTap});

  /// Words alone, no line round them (Cancel, beside Done).
  final bool bare;
  final String label;
  final String? semantics;
  final bool filled;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      enabled: onTap != null,
      label: semantics ?? label,
      excludeSemantics: true,
      onTap: onTap,
      child: TkPress(
        onTap: onTap,
        child: Opacity(
          opacity: onTap == null ? 0.6 : 1,
          child: Container(
            constraints: const BoxConstraints(minHeight: 56),
            alignment: Alignment.center,
            decoration: BoxDecoration(
              color: filled ? t.primary : null,
              borderRadius: BorderRadius.circular(999),
              border: filled || bare ? null : Border.all(color: TkPine.white.withValues(alpha: 0.3), width: 1.5),
            ),
            child: Text(label, maxLines: 1, style: tkText(size: 17, weight: 650, color: filled ? t.primaryText : TkPine.white)),
          ),
        ),
      ),
    );
  }
}
