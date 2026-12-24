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
import 'mobile.dart' show tkWordsWide;
import 'open.dart';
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
            Text.rich(
              TextSpan(
                text: figure,
                style: tkOpenFigure(size: 38, color: t.text),
                children: [if (after.isNotEmpty) TextSpan(text: '  $after', style: tkText(size: 16, lineHeight: 1.35, color: t.muted))],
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
