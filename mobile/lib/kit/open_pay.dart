// Parts the open look's payroll and team pages share (docs/spec/
// mobile-app-look.md, "The open look", "Payroll and team"): the green with
// words in the figure's place, its button, a sheet's figure, a person's row
// at the end of which something is done, and who is in today.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkPress;
import 'look.dart' show TkFace;
import 'mobile.dart' show TkHeadButton, tkInitials, tkWordsWide;
import 'open.dart';
import 'open_money.dart' show TkFactLines, tkOnLine;
import 'sheet.dart' show TkCta, TkSheet;
import 'tap_area.dart';

/// A third part of a bar on the green, beside the lime and the amber (those
/// still waiting).
const tkPineTeal = Color(0xFF7FD6BF);

/// On a page's green, how many of how many (3 of 5 in today, 1 of 3 done)
/// or another figure that is no money (15h 10m): what it is over it, a line
/// under, then whatever comes after.
class TkPineFigure extends StatelessWidget {
  const TkPineFigure({super.key, required this.label, this.end = '', required this.figure, this.after = '', this.sub = '', this.semanticsLabel, this.children = const [], this.bottom = 26, this.endInk});
  final String label, end, figure, after, sub;

  /// [end] in a colour of its own, bold: it wants a look (Used up).
  final Color? endInk;

  /// What a screen reader hears the whole as.
  final String? semanticsLabel;
  final List<Widget> children;

  /// The room under it: less where more of the green follows.
  final double bottom;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: semanticsLabel ?? label,
      child: Padding(
        padding: EdgeInsets.fromLTRB(20, 14, 20, bottom),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 10,
              children: [Text(label, style: small), if (end.isNotEmpty) Text(end, style: endInk == null ? small : small.merge(tkStandOut(endInk!)))],
            ),
            const SizedBox(height: 4),
            FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: Text.rich(
                TextSpan(
                  text: figure,
                  style: tkOpenFigure(size: 38, color: TkPine.white),
                  children: [if (after.isNotEmpty) TextSpan(text: '\u2009 $after', style: tkText(size: 22, weight: 500, lineHeight: 1.15, letterSpacing: 0, color: TkPine.soft))],
                ),
              ),
            ),
            if (sub.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: Text(sub, style: small)),
            ...children,
          ],
        ),
      ),
    );
  }
}

/// The key of a bar or of marks on the green, on one line where it fits: a
/// dot, its words and how many ([n], nothing where null).
class TkPineKey extends StatelessWidget {
  const TkPineKey(this.parts, {super.key, this.top = 11});
  final List<({Color color, String words, int? n})> parts;
  final double top;

  @override
  Widget build(BuildContext context) => Padding(
    padding: EdgeInsets.only(top: top),
    child: Wrap(
      spacing: 18,
      runSpacing: 5,
      children: [
        for (final p in parts)
          MergeSemantics(
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Container(width: 9, height: 9, decoration: BoxDecoration(color: p.color, shape: BoxShape.circle)),
                const SizedBox(width: 8),
                Flexible(
                  child: Text.rich(
                    TextSpan(text: p.words, children: [if (p.n != null) TextSpan(text: ' ${p.n}', style: tkStandOut(TkPine.white))]),
                    style: tkText(size: 14, lineHeight: 1.35, color: TkPine.soft),
                  ),
                ),
              ],
            ),
          ),
      ],
    ),
  );
}

/// A task's ring at its row's start: empty while it is to do (amber when
/// late), filled with a tick once done.
class TkTaskRing extends StatelessWidget {
  const TkTaskRing({super.key, this.done = false, this.late = false});
  final bool done, late;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return ExcludeSemantics(
      child: Container(
        width: 27,
        height: 27,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          shape: BoxShape.circle,
          color: done ? t.primary : null,
          border: done ? null : Border.all(color: late ? TkLook.of(context).orange : tkPinEdge(context), width: 2),
        ),
        child: done ? TkIcon('b-check', size: 16, stroke: 2.6, color: t.primaryText) : null,
      ),
    );
  }
}

/// From one time to another at a row's end (a day's usual hours), each
/// pressed to choose it.
class TkTimes extends StatelessWidget {
  const TkTimes({super.key, required this.what, required this.from, required this.to, required this.onFrom, required this.onTo});

  /// What they are for, to a screen reader (Monday).
  final String what;
  final String from, to;
  final VoidCallback onFrom, onTo;

  static final _style = tkOpenAmount(color: const Color(0xFF000000));

  /// How wide it is, for its row ([TkListRow]).
  double wide(BuildContext context) => tkWordsWide(context, '$from  to  $to', _style) + 8;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // As tall as a finger, "to" the second's: a press just beside a time is
    // on it, not on the row (which turns the day off).
    Widget one(String said, String time, VoidCallback onTap, {bool second = false}) => TapArea(
      child: Semantics(
        button: true,
        label: said,
        value: time,
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Padding(
            padding: EdgeInsets.fromLTRB(second ? 0 : 14, 12, 0, 12),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (second) Padding(padding: const EdgeInsets.symmetric(horizontal: 9), child: Text('to', style: tkText(size: 14, lineHeight: 1.35, color: t.muted))),
                Container(
                  padding: const EdgeInsets.only(bottom: 2),
                  decoration: BoxDecoration(border: Border(bottom: BorderSide(color: tkOpenEdge(context), width: 1.5))),
                  child: Text(time, maxLines: 1, softWrap: false, style: tkOpenAmount(color: t.text)),
                ),
              ],
            ),
          ),
        ),
      ),
    );
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        one('$what from', from, onFrom),
        one('$what to', to, onTo, second: true),
      ],
    );
  }
}

/// On a page's green, words large where a figure would be (Pay everyone
/// from here; November's payroll is not prepared yet), what they are of over
/// them, a line under, then whatever comes after (the page's button).
class TkPineSays extends StatelessWidget {
  const TkPineSays({super.key, this.label = '', this.end = '', required this.title, this.sub = '', this.children = const []});
  final String label, end, title, sub;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.42, color: TkPine.soft);
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (label.isNotEmpty || end.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(bottom: 8),
              child: Wrap(
                alignment: WrapAlignment.spaceBetween,
                spacing: 10,
                children: [if (label.isNotEmpty) Text(label, style: small), if (end.isNotEmpty) Text(end, style: small)],
              ),
            ),
          Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 29, lineHeight: 1.2, color: TkPine.white))),
          if (sub.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: Text(sub, style: small)),
          ...children,
        ],
      ),
    );
  }
}

/// The one button on a page's green, what it does whole under it ([under]),
/// and a quieter action in words ([words]).
class TkPineCta extends StatelessWidget {
  const TkPineCta({super.key, required this.label, required this.onTap, this.semantics, this.icon, this.under = '', this.words = '', this.wordsSemantics, this.onWords});
  final String label;
  final VoidCallback? onTap;
  final String? semantics;

  /// After the words (an arrow: it opens elsewhere).
  final String? icon;
  final String under;
  final String words;
  final String? wordsSemantics;
  final VoidCallback? onWords;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(top: 24),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkCta(label: label, semantics: semantics, icon: icon, iconAfter: true, waits: false, onTap: onTap),
        if (under.isNotEmpty) Padding(padding: const EdgeInsets.fromLTRB(10, 14, 10, 0), child: Text(under, textAlign: TextAlign.center, style: tkText(size: 14.5, lineHeight: 1.42, color: TkPine.soft))),
        if (words.isNotEmpty)
          Center(child: TkInWords(label: words, semantics: wordsSemantics, size: 15.5, room: const EdgeInsets.fromLTRB(16, 15, 20, 3), onTap: onWords)),
      ],
    ),
  );
}

/// A second button on a page's green beside the main one (Copy by Share):
/// as tall, a little lighter than the green.
class TkPineQuietCta extends StatelessWidget {
  const TkPineQuietCta({super.key, required this.label, this.icon = '', required this.onTap, this.semantics});
  final String label, icon;
  final String? semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    enabled: onTap != null,
    label: semantics ?? label,
    onTap: onTap,
    excludeSemantics: true,
    child: TkPress(
      onTap: onTap,
      child: Container(
        constraints: const BoxConstraints(minHeight: 56),
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 10),
        alignment: Alignment.center,
        decoration: BoxDecoration(color: TkPine.white.withValues(alpha: 0.13), borderRadius: BorderRadius.circular(999)),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (icon.isNotEmpty) ...[TkIcon(icon, size: 21, stroke: 1.9, color: TkPine.white), const SizedBox(width: 9)],
            Flexible(child: Text(label, textAlign: TextAlign.center, style: tkText(size: 16, weight: 650, lineHeight: 1.2, color: TkPine.white))),
          ],
        ),
      ),
    ),
  );
}

/// Under a bar and its key on the green: what the parts are of, under a
/// line (Before deductions, ₦1,000,000).
class TkPineWhole extends StatelessWidget {
  const TkPineWhole(this.words, this.amount, {super.key});
  final String words, amount;

  @override
  Widget build(BuildContext context) => MergeSemantics(
    child: Container(
      margin: const EdgeInsets.only(top: 9),
      padding: const EdgeInsets.only(top: 12),
      decoration: BoxDecoration(border: Border(top: BorderSide(color: TkPine.white.withValues(alpha: 0.18)))),
      child: Row(
        children: [
          Expanded(child: Text(words, style: tkText(size: 15, lineHeight: 1.35, color: TkPine.soft))),
          const SizedBox(width: 12),
          ConstrainedBox(
            constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.55),
            child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerRight, child: Text(amount, maxLines: 1, style: tkOpenAmount(size: 15, color: TkPine.white))),
          ),
        ],
      ),
    ),
  );
}

/// The figure a sheet is about, at its top, and a line under it (₦850,000
/// to 3 people on 28 Nov).
class TkSheetFigure extends StatelessWidget {
  const TkSheetFigure(this.figure, {super.key, this.after = '', this.line = ''});

  /// Quieter after the figure (a payment).
  final String after;
  final String figure, line;

  @override
  Widget build(BuildContext context) => tkOnLine(
    MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          FittedBox(fit: BoxFit.scaleDown, child: Text.rich(
              TextSpan(text: figure, children: [if (after.isNotEmpty) TextSpan(text: ' $after', style: tkText(size: 16, lineHeight: 1.3, letterSpacing: 0, color: TkTheme.tokens(context).muted))]),
              maxLines: 1,
              style: tkOpenFigure(size: 34, color: TkTheme.tokens(context).text),
            )),
          if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(line, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted))),
        ],
      ),
    ),
  );
}

/// At a row's end, an amount or a state over the one worded action on it
/// (+₦100,000, Remove). The action alone where there is nothing over it.
class TkEndActs extends StatelessWidget {
  const TkEndActs({super.key, this.over = '', this.overInk, this.money = false, required this.act});
  final String over;
  final Color? overInk;

  /// [over] is an amount.
  final bool money;
  final TkInWords act;

  /// How wide it is, for its row ([TkListRow]).
  double wide(BuildContext context) {
    final a = tkWordsWide(context, act.label, tkText(size: act.size, weight: 600)) + 4;
    final o = tkWordsWide(context, over, tkOpenAmount(color: const Color(0xFF000000)));
    return a > o ? a : o;
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        if (over.isNotEmpty) Text(over, style: money ? tkOpenAmount(color: overInk ?? t.text) : tkText(size: 14, lineHeight: 1.35, color: overInk ?? t.muted)),
        act,
      ],
    );
  }
}

/// Someone among a few, to a sheet or a page's green: their face, and under
/// it their name and a word ([word], in [ink]); [dot] says how they stand.
/// Pressed when there is something to do with them.
class TkFaceUnder extends StatelessWidget {
  const TkFaceUnder({super.key, required this.name, this.word = '', this.ink, this.dot, this.said = '', this.on = false, this.size = 52, this.onTap});
  final String name;
  final String word;
  final Color? ink;
  final Color? dot;

  /// To a screen reader; the name and the word unless given.
  final String said;

  /// The one chosen: a ring round the face, its name bold.
  final bool on;
  final double size;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final face = Stack(
      clipBehavior: Clip.none,
      children: [
        Container(
          padding: const EdgeInsets.all(3),
          decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: on ? look.accent : const Color(0x00000000), width: 2)),
          child: TkFace(tkInitials(name), size: size, name: name),
        ),
        if (dot != null)
          Positioned(
            right: 2,
            bottom: 2,
            child: Container(
              width: 15,
              height: 15,
              // The ground's ring round it, on the green its own dark.
              decoration: BoxDecoration(color: dot, shape: BoxShape.circle, border: Border.all(color: look.onPine ? const Color(0xFF0C3A2B) : look.ground, width: 2.5)),
            ),
          ),
      ],
    );
    final words = Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        face,
        const SizedBox(height: 6),
        Text(name.split(' ').first, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13.5, weight: on ? 650 : 550, lineHeight: 1.3, color: t.text)),
        if (word.isNotEmpty) Text(word, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 12.5, weight: ink == null ? 400 : 600, lineHeight: 1.3, color: ink ?? t.muted)),
      ],
    );
    return Semantics(
      button: onTap != null,
      selected: onTap == null ? null : on,
      label: said.isNotEmpty ? said : [name, if (word.isNotEmpty) word].join(', '),
      excludeSemantics: true,
      onTap: onTap,
      child: onTap == null ? words : TkPress(onTap: onTap, child: words),
    );
  }
}

/// A day of the week as it went for someone: its letter over a round of
/// what it was (came in, late, missed), its date in it; an empty ring for
/// one not worked, faint for one still to come.
class TkWeekRounds extends StatelessWidget {
  const TkWeekRounds(this.days, {super.key});
  final List<({String letter, String date, String said, Color? fill, bool faint})> days;

  @override
  Widget build(BuildContext context) => Semantics(
    container: true,
    label: days.where((d) => d.said.isNotEmpty).map((d) => d.said).join('; '),
    excludeSemantics: true,
    child: Row(
      children: [
        for (final d in days)
          Expanded(
            child: Column(
              children: [
                Text(d.letter, textScaler: TextScaler.noScaling, style: tkText(size: 13, lineHeight: 1.3, color: TkPine.soft)),
                const SizedBox(height: 7),
                Container(
                  width: 34,
                  height: 34,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: d.fill,
                    border: d.fill == null ? Border.all(color: TkPine.white.withValues(alpha: d.faint ? 0.14 : 0.3), width: 1.4) : null,
                  ),
                  child: Text(d.date, textScaler: TextScaler.noScaling, style: tkText(size: 13.5, weight: 600, lineHeight: 1.2, color: d.fill == null ? TkPine.white.withValues(alpha: d.faint ? 0.45 : 0.85) : const Color(0xFF0A2A1F))),
                ),
              ],
            ),
          ),
      ],
    ),
  );
}

/// An icon alone at a row's end (a photo was taken), with what it says.
class TkEndMark extends StatelessWidget {
  const TkEndMark(this.icon, {super.key, required this.said});
  final String icon, said;

  @override
  Widget build(BuildContext context) => Semantics(label: said, child: ExcludeSemantics(child: TkIcon(icon, size: 21, stroke: 1.7, color: TkTheme.tokens(context).muted)));
}

/// The colours of someone's pay on the green: what they get, then what
/// comes off it, one after the other.
final List<Color> tkPayShares = [tkLookOpenPine.limeInk, const Color(0xFFFFE08A), TkPine.late, tkPineTeal, tkLookOpenPine.redInk];

/// An account someone is paid into: its last digits large, whose and at
/// which bank under them, and what can be done about it at the end.
class TkPaidInto extends StatelessWidget {
  const TkPaidInto({super.key, required this.figure, required this.line, this.words = false, this.act});
  final String figure, line;

  /// [figure] is words, not digits (No account yet).
  final bool words;
  final TkInWords? act;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return tkOnLine(
      Row(
        children: [
          Expanded(
            child: MergeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(figure, style: words ? tkText(size: 17, weight: 500, lineHeight: 1.3, color: t.text) : tkOpenFigure(size: 23, color: t.text)),
                  if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(line, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted))),
                ],
              ),
            ),
          ),
          if (act != null) ...[const SizedBox(width: 12), act!],
        ],
      ),
    );
  }
}

/// Whose it is, in words large in a sheet (an account's name), with a line
/// under.
class TkSheetName extends StatelessWidget {
  const TkSheetName(this.name, {super.key, this.line = '', this.size = 22});
  final String name, line;

  /// Larger where it is what the sheet is about (Busy till 15:30).
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return tkOnLine(
      MergeSemantics(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(name, style: tkOpenType(name, size: size, lineHeight: 1.25, color: t.text)),
            if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 3), child: Text(line, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))),
          ],
        ),
      ),
    );
  }
}

/// Whom a page is for, at its top: their face, their name large, a line
/// under it, and what changes it at the end (New order's customer).
class TkWhoHead extends StatelessWidget {
  const TkWhoHead({super.key, required this.face, required this.name, this.line = '', required this.act, required this.onAct});

  /// 58 across.
  final Widget face;
  final String name, line, act;
  final VoidCallback onAct;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final words = TkInWords(label: act, size: 15.5, onTap: onAct);
    // Large text: under the name, so none of its words is broken.
    final under = MediaQuery.textScalerOf(context).scale(10) > 13;
    return TkPress(
      onTap: onAct,
      scale: 0.985,
      said: false,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 4, 4, 4),
        child: Row(
          children: [
            ExcludeSemantics(child: face),
            const SizedBox(width: 15),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(name, style: tkOpenType(name, size: 23, lineHeight: 1.2, color: t.text)),
                  if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text(line, style: tkText(size: 15, lineHeight: 1.4, color: t.muted))),
                  if (under) Padding(padding: const EdgeInsets.only(top: 8), child: Transform.translate(offset: const Offset(-4, 0), child: words)),
                ],
              ),
            ),
            if (!under) ...[const SizedBox(width: 12), words],
          ],
        ),
      ),
    );
  }
}

/// A sheet that says something was done for someone: their face, what was
/// done, and its facts as a receipt's lines.
class TkDoneSheet extends StatelessWidget {
  const TkDoneSheet({super.key, required this.name, required this.title, this.sub = '', this.rows = const [], this.action = 'Done', required this.onDone});
  final String name, title, sub;
  final List<(String, String)> rows;
  final String action;
  final VoidCallback onDone;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkSheet(
      title: title,
      head: false,
      fit: true,
      footer: TkCta(label: action, onTap: onDone),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 4, 16, 14),
        children: [
          Stack(
            children: [
              Center(child: Padding(padding: const EdgeInsets.only(top: 14), child: ExcludeSemantics(child: TkFace(tkInitials(name), size: 72, name: name)))),
              Positioned(top: 0, right: 0, child: TkHeadButton(icon: 'b-x', label: 'Close', onTap: onDone)),
            ],
          ),
          const SizedBox(height: 16),
          Semantics(header: true, child: Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 25, lineHeight: 1.2, color: t.text))),
          if (sub.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(sub, textAlign: TextAlign.center, style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted))),
          if (rows.isNotEmpty) ...[
            const SizedBox(height: 20),
            const TkOpenLine(dashed: true),
            const SizedBox(height: 8),
            TkFactLines([for (final (w, v) in rows) (words: w, note: '', end: v)]),
          ],
        ],
      ),
    );
  }
}
