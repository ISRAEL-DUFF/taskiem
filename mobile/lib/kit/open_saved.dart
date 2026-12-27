// Parts the open look's Saved pages share (docs/spec/mobile-app-look.md,
// "The open look", "Saved things"): a thing's icon on a soft round in a
// face's place, two people laid over each other, a fact with a short word
// that acts at its end, what to do next as rows, and what a page means.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkAppLook;
import 'look.dart' show TkFace;
import 'mobile.dart' show TkListRow, TkPanel, tkInitials;
import 'open.dart';
import 'open_money.dart' show TkGoes, showTkOpenSheet;
import 'sheet.dart' show TkCta, TkSheet;

/// A thing's icon on a soft round, where a person's face would be: a place,
/// a text, a file among people in one list; larger at a sheet's top.
class TkSoftRound extends StatelessWidget {
  const TkSoftRound(this.icon, {super.key, this.size = 46});
  final String icon;
  final double size;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(color: TkLook.of(context).soft, shape: BoxShape.circle),
      child: TkIcon(icon, size: size > 50 ? 28 : 24, stroke: 1.7, duo: true, color: TkLook.of(context).icon),
    ),
  );
}

/// How it came out, at a sheet's top: a mark, what was done and what was
/// not under it.
class TkCameOut extends StatelessWidget {
  const TkCameOut(this.title, {super.key, required this.sub, this.well = true});
  final String title, sub;

  /// Something was done: the mark a tick in green, else a warning in amber.
  final bool well;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Column(
      children: [
        well ? TkMark('b-check', ink: look.accent, ground: tkMarkGround(context)) : TkMark('b-alert', ink: look.orangeInk, ground: tkAmberGround(context)),
        const SizedBox(height: 14),
        Semantics(header: true, liveRegion: true, child: Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 25, lineHeight: 1.2, color: t.text))),
        const SizedBox(height: 6),
        Text(sub, textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: t.muted)),
      ],
    );
  }
}

/// Two who may be one, their faces laid one over the other.
class TkTwoFaces extends StatelessWidget {
  const TkTwoFaces(this.first, this.second, {super.key});
  final String first, second;

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: SizedBox(
      width: 54,
      height: 44,
      child: Stack(
        children: [
          TkFace(tkInitials(first), size: 34, name: first),
          Positioned(
            left: 18,
            top: 8,
            child: Container(
              padding: const EdgeInsets.all(2.5),
              decoration: BoxDecoration(color: TkLook.of(context).ground, shape: BoxShape.circle),
              child: TkFace(tkInitials(second), size: 34, name: second),
            ),
          ),
        ],
      ),
    ),
  );
}

/// One fact of a thing: what it is, quiet, over the words themselves, and
/// at the end a short word that acts on it (Show, Copy, Open) or says how it
/// stands. [figure]: a number, large. [lock]: kept sealed. With large text
/// the end goes under them.
class TkShownFact extends StatelessWidget {
  const TkShownFact({super.key, required this.label, required this.words, this.spoken, this.end, this.figure = false, this.lock = false, this.ink});
  final String label, words;

  /// How [words] are read out (a number digit by digit).
  final String? spoken;
  final Widget? end;
  final bool figure, lock;

  /// The words' own colour (amber: not checked yet).
  final Color? ink;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final under = end != null && MediaQuery.textScalerOf(context).scale(10) > 13;
    final said = figure
        ? FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(words, maxLines: 1, semanticsLabel: spoken, style: tkOpenFigure(size: 25, color: ink ?? t.text)))
        : Text(words, semanticsLabel: spoken, style: tkText(size: 17, weight: ink == null ? 500 : 600, lineHeight: 1.35, color: ink ?? t.text));
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 12, 4, 12),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                MergeSemantics(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(label, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                      if (lock)
                        Row(children: [ExcludeSemantics(child: TkIcon('b-lock', size: 18, stroke: 1.8, color: t.muted)), const SizedBox(width: 9), Expanded(child: said)])
                      else
                        said,
                    ],
                  ),
                ),
                if (under) Padding(padding: const EdgeInsets.only(top: 6), child: end),
              ],
            ),
          ),
          if (end != null && !under) ...[const SizedBox(width: 12), end!],
        ],
      ),
    );
  }
}

/// A fact's end when it is a good state (✓ Checked).
class TkShownTick extends StatelessWidget {
  const TkShownTick(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) {
    final ink = TkLook.of(context).accent;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        ExcludeSemantics(child: TkIcon('b-check', size: 18, stroke: 2.2, color: ink)),
        const SizedBox(width: 6),
        Text(words, style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: ink)),
      ],
    );
  }
}

/// What to do next, as rows with an icon each and an arrow (Save
/// something: a bank account, a person…). The key of the one pressed, or
/// null when put away.
Future<String?> showTkGoRows(BuildContext context, {required String title, String? crumb, required List<({String key, String words, String sub, String icon})> rows}) => showTkOpenSheet<String>(
  context,
  (context) => TkAppLook(
    child: TkSheet(
      title: title,
      crumb: crumb,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkPanel(
            inset: 56,
            children: [
              for (final r in rows) TkListRow(title: r.words, titleLines: 2, sub: r.sub, icon: r.icon, trailing: const TkGoes(), onTap: () => Navigator.of(context).pop(r.key)),
            ],
          ),
        ],
      ),
    ),
  ),
);

/// What a page is, in its own words, a part to each paragraph: behind its
/// three dots (`TkPageScreen(menu: [('About this page', …)])`).
Future<void> showTkAboutWords(BuildContext context, {required String title, required List<String> words, String done = 'Got it'}) => showTkOpenSheet<void>(
  context,
  (context) => TkAppLook(
    child: TkSheet(
      title: title,
      fit: true,
      bareFooter: true,
      footer: TkCta(label: done, onTap: () => Navigator.of(context).pop()),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(20, 4, 20, 14),
        children: [
          for (final (i, w) in words.indexed)
            Padding(padding: EdgeInsets.only(top: i == 0 ? 0 : 16), child: Text(w, style: tkText(size: 16, lineHeight: 1.5, color: TkTheme.tokens(context).text))),
        ],
      ),
    ),
  ),
);

/// What a page means, a line with an icon for each part of it, and Done.
Future<void> showTkAbout(BuildContext context, {required String title, required List<({String icon, String words})> lines}) => showTkOpenSheet<void>(
  context,
  (context) => TkAppLook(
    child: TkSheet(
      title: title,
      fit: true,
      bareFooter: true,
      footer: TkCta(label: 'Done', onTap: () => Navigator.of(context).pop()),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 10),
        children: [
          TkPanel(
            inset: 56,
            children: [
              for (final l in lines)
                Padding(
                  padding: const EdgeInsets.fromLTRB(4, 14, 4, 14),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      ExcludeSemantics(child: SizedBox(width: 28, child: Center(child: TkIcon(l.icon, size: 26, stroke: 1.7, duo: true, color: TkLook.of(context).icon)))),
                      const SizedBox(width: 16),
                      Expanded(child: Text(l.words, style: tkText(size: 16, lineHeight: 1.45, color: TkTheme.tokens(context).text))),
                    ],
                  ),
                ),
            ],
          ),
        ],
      ),
    ),
  ),
);

/// What may be done with one thing, under its picture and names: rows with
/// an icon each, the one that takes it away red and last. The key of the one
/// pressed, or null when put away.
Future<String?> showTkActs(BuildContext context, {required String title, String at = '', String? crumb, String? sub, Widget? lead, bool goes = false, required List<({String key, String words, String sub, String icon, bool danger})> rows}) => showTkOpenSheet<String>(
  context,
  (context) => TkAppLook(
    child: TkSheet(
      title: title,
      at: at,
      crumb: crumb,
      sub: sub,
      lead: lead,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 2, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          TkPanel(
            inset: 56,
            children: [for (final r in rows) TkListRow(title: r.words, titleLines: 2, sub: r.sub, icon: r.icon, danger: r.danger, trailing: goes && !r.danger ? const TkGoes() : null, onTap: () => Navigator.of(context).pop(r.key))],
          ),
        ],
      ),
    ),
  ),
);

/// Words with each @name in them in the accent.
TextSpan tkNamesIn(BuildContext context, String words) {
  final spans = <InlineSpan>[];
  var from = 0;
  for (final m in RegExp(r'@[a-z0-9][a-z0-9-]*').allMatches(words)) {
    if (m.start > from) spans.add(TextSpan(text: words.substring(from, m.start)));
    spans.add(TextSpan(text: m.group(0), style: tkStandOut(TkLook.of(context).accent)));
    from = m.end;
  }
  if (from < words.length) spans.add(TextSpan(text: words.substring(from)));
  return TextSpan(children: spans);
}

/// What to say of one line of a file: its number at the start (red when it
/// stops the file, amber when it waits, else quiet), and the words beside it.
class TkFileLine extends StatelessWidget {
  const TkFileLine({super.key, required this.line, required this.words, this.ink});
  final int line;
  final String words;
  final Color? ink;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final wide = MediaQuery.textScalerOf(context).scale(10) > 13;
    final number = Text('Line $line', style: tkText(size: 14.5, weight: 600, lineHeight: 1.45, color: ink ?? t.muted));
    final said = Text.rich(tkNamesIn(context, words), style: tkText(size: 15.5, lineHeight: 1.4, color: t.text));
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 12, 4, 12),
        child: wide
            ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [number, said])
            : Row(crossAxisAlignment: CrossAxisAlignment.start, children: [ConstrainedBox(constraints: const BoxConstraints(minWidth: 46), child: number), const SizedBox(width: 8), Expanded(child: said)]),
      ),
    );
  }
}

/// A file chosen, in the form that sends it: its icon, its name, how it
/// stands, and a word that chooses another.
class TkFileRow extends StatelessWidget {
  const TkFileRow({super.key, required this.name, this.icon = 'b-file', required this.sub, this.subInk, this.act = 'Change', this.onAct});
  final String name, icon, sub, act;

  /// The line's own colour (red: nothing was saved).
  final Color? subInk;
  final VoidCallback? onAct;

  @override
  Widget build(BuildContext context) => TkListRow(
    title: name,
    titleLines: 2,
    subStart: subInk == null ? null : sub,
    subStartColor: subInk,
    sub: subInk == null ? sub : '',
    face: TkSoftRound(icon),
    merge: false,
    trailing: TkInWords(label: act, semantics: '$act: $name', size: 15.5, room: const EdgeInsets.symmetric(vertical: 10), onTap: onAct),
  );
}
