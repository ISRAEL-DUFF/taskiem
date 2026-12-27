// Parts the open look's own-made pages, tables and tools share (docs/spec/
// mobile-app-look.md, "The open look", "Tools"): figures side by side, a
// board's columns counted on the green, a line that says why something
// cannot be done here, Show more under a list, and a chart's bars.

import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'forms.dart' show TkSwitch;
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkPress;
import 'look.dart' show TkSplitBar;
import 'mobile.dart' show TkPanel;
import 'open.dart';
import 'tap_area.dart';

/// The colour of a board's column, by its place: on the green, or (its dot
/// in a sheet) on the page.
Color tkLaneColour(BuildContext context, int i) {
  const pine = [Color(0xFFC8F169), Color(0xFFFFB45E), Color(0xFF93A69C), Color(0xFF7FD6BF), Color(0xFFA6C6FF), Color(0xFFC9C0FF)];
  const page = [Color(0xFF1C8659), Color(0xFFF0913A), Color(0xFF9AA39D), Color(0xFF3FB59A), Color(0xFF4C8DFF), Color(0xFF8E7CF0)];
  final dark = TkLook.of(context).onPine || TkTheme.of(context).mode == TkMode.dark;
  return (dark ? pine : page)[i % 6];
}

/// A chart's bars that are not the one picked.
Color tkBarRest(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? const Color(0xFF24382E) : const Color(0xFFCFDFD2);

/// Figures side by side, two across, a thin line between: what each is, the
/// figure, a line under it. On a page's green or on the page itself. [big]:
/// they lead the page. [late]: in amber on the green, red on the page.
class TkFigures extends StatelessWidget {
  const TkFigures(this.figures, {super.key, this.big = false});
  final List<({String words, String figure, String line, bool late, String said})> figures;
  final bool big;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final line = BorderSide(color: look.line);
    final lateInk = look.onPine ? TkPine.late : look.redInk;
    final across = MediaQuery.textScalerOf(context).scale(10) > 15 ? 1 : 2;
    Widget one(({String words, String figure, String line, bool late, String said}) f) => Semantics(
      label: f.said,
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(f.words, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
          const SizedBox(height: 2),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(f.figure, maxLines: 1, style: tkOpenFigure(size: big ? 30 : 21, color: f.late ? lateInk : t.text))),
          if (f.line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text(f.line, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))),
        ],
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var i = 0; i < figures.length; i += across)
          Container(
            margin: EdgeInsets.only(top: i == 0 ? 0 : 16),
            padding: EdgeInsets.only(top: i == 0 ? 0 : 15),
            decoration: BoxDecoration(border: i == 0 ? null : Border(top: line)),
            child: IntrinsicHeight(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (k, f) in figures.skip(i).take(across).indexed)
                    Expanded(
                      flex: k == 0 ? 8 : 12,
                      child: DecoratedBox(
                        decoration: BoxDecoration(border: k > 0 ? Border(left: line) : null),
                        child: Padding(padding: EdgeInsets.only(left: k > 0 ? 18 : 0, right: k == 0 ? 14 : 0), child: one(f)),
                      ),
                    ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}

/// How many are in each of a board's columns, on the green: a bar, and under
/// it each count with its dot. The columns themselves are under it on the
/// page, so nothing here is said twice to a screen reader.
class TkLaneCounts extends StatelessWidget {
  const TkLaneCounts(this.lanes, {super.key});
  final List<(String, int)> lanes;

  @override
  Widget build(BuildContext context) {
    final across = MediaQuery.textScalerOf(context).scale(10) > 13 ? 2 : (lanes.length > 4 ? 3 : lanes.length);
    final all = lanes.fold(0, (n, l) => n + l.$2);
    return ExcludeSemantics(
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (all > 0) TkSplitBar(height: 8, legend: false, parts: [for (final (i, l) in lanes.indexed) (label: l.$1, share: l.$2, color: tkLaneColour(context, i))]),
            for (var i = 0; i < lanes.length; i += across)
              Padding(
                padding: const EdgeInsets.only(top: 16),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (var k = i; k < i + across; k++)
                      Expanded(
                        child: k >= lanes.length
                            ? const SizedBox.shrink()
                            : Padding(
                                padding: const EdgeInsets.only(right: 10),
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Row(
                                      children: [
                                        TkKeyDot(tkLaneColour(context, k), room: 10),
                                        const SizedBox(width: 9),
                                        Flexible(child: FittedBox(fit: BoxFit.scaleDown, child: Text('${lanes[k].$2}', maxLines: 1, style: tkOpenFigure(size: 23, color: TkPine.white)))),
                                      ],
                                    ),
                                    const SizedBox(height: 2),
                                    Text(lanes[k].$1, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14, lineHeight: 1.35, color: TkPine.soft)),
                                  ],
                                ),
                              ),
                      ),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// What cannot be done or seen here, and why: a lock, its name when it has
/// one, the reason. On a page's green, on the page, in a sheet.
class TkLocked extends StatelessWidget {
  const TkLocked(this.why, {super.key, this.title = '', this.top = 0, this.loud = false});
  final String title, why;

  /// It is said of the whole page (Kept by Taskiem): its name in the page's
  /// ink, the lock beside it.
  final bool loud;
  final double top;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Padding(
        padding: EdgeInsets.fromLTRB(4, top, 4, 0),
        child: Row(
          crossAxisAlignment: loud ? CrossAxisAlignment.start : CrossAxisAlignment.center,
          children: [
            ExcludeSemantics(child: SizedBox(width: loud ? 28 : 22, child: TkIcon('b-lock', size: loud ? 24 : 22, stroke: 1.8, color: t.muted))),
            SizedBox(width: loud ? 20 : 16),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  if (title.isNotEmpty) Text(title, style: tkText(size: 16, weight: 500, lineHeight: 1.35, color: loud ? t.text : t.muted)),
                  Text(why, style: tkText(size: title.isEmpty ? 15.5 : 14.5, lineHeight: 1.4, color: title.isEmpty ? t.text : t.muted)),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// Show more under a list's rows, in line with their words ([inset]: after a
/// face 62, after an icon 52, from the edge 0).
class TkShowMore extends StatelessWidget {
  const TkShowMore({super.key, this.label = 'Show more', this.semantics, this.inset = 62, this.onTap});
  final String label;
  final String? semantics;
  final double inset;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: TkInWords(label: label, semantics: semantics, size: 15.5, room: EdgeInsets.fromLTRB(inset, 14, 24, 12), onTap: onTap),
  );
}

/// What was just done, at a page's top: a tick in a soft round, what it is,
/// how it came out, and in words what to do next.
class TkDone extends StatelessWidget {
  const TkDone(this.title, {super.key, this.line = '', this.next, this.onNext});
  final String title, line;

  /// A tool's word (/new-ticket-2) keeps its / with it.
  static String _whole(String s) => s.replaceAllMapped(RegExp(r'/(?=[a-z0-9])'), (_) => '/\u2060');
  final String? next;
  final VoidCallback? onNext;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 0, 4, 4),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ExcludeSemantics(
            child: Container(
              width: 42,
              height: 42,
              alignment: Alignment.center,
              decoration: BoxDecoration(shape: BoxShape.circle, color: tkMarkGround(context)),
              child: TkIcon('b-check', size: 21, stroke: 2.2, color: TkLook.of(context).accent),
            ),
          ),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(
                  liveRegion: true,
                  container: true,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(title, style: tkText(size: 16, weight: 650, lineHeight: 1.35, color: t.text)),
                      if (line.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: Text(_whole(line), semanticsLabel: line, style: tkText(size: 15, lineHeight: 1.42, color: t.muted))),
                    ],
                  ),
                ),
                if (next case final n?) TkInWords(label: n, size: 15.5, flush: true, room: const EdgeInsets.fromLTRB(0, 12, 24, 12), onTap: onNext),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Which of many this is ("1–25 of 312"), under a list, an arrow to what is
/// before it and to what is after. One page only: the words alone.
class TkPager extends StatelessWidget {
  const TkPager(this.words, {super.key, required this.onBefore, required this.onAfter, this.only = false});
  final String words;
  final VoidCallback? onBefore, onAfter;

  /// There is no other page.
  final bool only;

  @override
  Widget build(BuildContext context) {
    final ink = TkLook.of(context).accent;
    Widget arrow(String icon, String label, VoidCallback? go) => TapArea(
      child: Semantics(
        button: true,
        label: label,
        enabled: go != null,
        onTap: go,
        excludeSemantics: true,
        child: TkPress(
          onTap: go,
          child: SizedBox(width: 48, height: 48, child: Center(child: TkIcon(icon, size: 23, stroke: 2, color: go == null ? ink.withValues(alpha: 0.35) : ink))),
        ),
      ),
    );
    return Padding(
      padding: const EdgeInsets.only(top: 14),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          if (!only) arrow('back', 'Previous page', onBefore),
          Flexible(
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 14),
              child: Semantics(liveRegion: true, child: Text(words, textAlign: TextAlign.center, style: tkText(size: 15.5, weight: 600, lineHeight: 1.35, color: TkTheme.tokens(context).text))),
            ),
          ),
          if (!only) arrow('chevron', 'Next page', onAfter),
        ],
      ),
    );
  }
}

/// Rows of a sheet under a small quiet name (The page, It brings, Move to).
class TkSheetGroup extends StatelessWidget {
  const TkSheetGroup(this.title, {super.key, required this.children, this.inset = 56});
  final String title;
  final List<Widget> children;
  final double inset;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(4, 8, 4, 2),
        child: Semantics(header: true, child: Text(title, style: tkText(size: 15, weight: 600, lineHeight: 1.35, color: TkTheme.tokens(context).muted))),
      ),
      TkPanel(inset: inset, children: children),
    ],
  );
}

/// What the phone is asked for (where it is, a photo, a code, a signature):
/// its [label], what to press in words beside its [icon], why under it, and
/// Can't at its end; once it is [answered], what came with a tick (or its
/// [picture]) and how to do it again; [trouble]: in amber, why it did not
/// go, and what puts it right under that.
class TkPhoneAsks extends StatelessWidget {
  const TkPhoneAsks({
    super.key,
    required this.label,
    required this.icon,
    required this.act,
    this.why = '',
    this.answered = '',
    this.line = '',
    this.picture,
    this.cant = false,
    this.needed = false,
    this.trouble = '',
    this.fix,
    this.onFix,
    required this.onAct,
    required this.onCant,
  });
  final String label, icon, act, why;

  /// What came, and a line under it (To within 12 m); '' until it is.
  final String answered, line;
  final Widget? picture;

  /// They said they can't.
  final bool cant;

  /// Send was pressed without it.
  final bool needed;

  /// Why the phone did not answer ([line] says more).
  final String trouble;
  final String? fix;
  final VoidCallback? onFix;
  final VoidCallback? onAct, onCant;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final said = answered.isNotEmpty || cant;
    final act = TkInWords(label: this.act, semantics: '${this.act}: $label', size: said ? 15.5 : 17, flush: large || !said, room: const EdgeInsets.symmetric(vertical: 13), onTap: onAct);
    final cannot = TkInWords(label: 'Can’t', semantics: 'I can’t answer $label', size: 15.5, quiet: true, flush: large || trouble.isNotEmpty, room: const EdgeInsets.symmetric(vertical: 13), onTap: onCant);
    Widget words(String title, String sub) => MergeSemantics(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(title, style: tkText(size: 16, weight: 500, lineHeight: 1.35, color: t.text)),
          if (sub.isNotEmpty) Text(sub, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
        ],
      ),
    );
    final Widget body;
    if (trouble.isNotEmpty) {
      body = Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(width: 28, child: Center(child: TkIcon(icon, size: 24, stroke: 1.8, color: look.orangeInk))),
          const SizedBox(width: 20),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Semantics(liveRegion: true, child: words(trouble, line)),
                Wrap(
                  spacing: 24,
                  children: [
                    if (fix case final f?) TkInWords(label: f, size: 15.5, flush: true, room: const EdgeInsets.symmetric(vertical: 13), onTap: onFix),
                    TkInWords(label: this.act, semantics: '${this.act}: $label', size: 15.5, flush: true, room: const EdgeInsets.symmetric(vertical: 13), onTap: onAct),
                    cannot,
                  ],
                ),
              ],
            ),
          ),
        ],
      );
    } else if (said) {
      final mark = Container(
        width: 44,
        height: 44,
        alignment: Alignment.center,
        decoration: BoxDecoration(shape: BoxShape.circle, color: cant ? t.muted.withValues(alpha: 0.12) : tkMarkGround(context)),
        child: TkIcon(cant ? 'b-minus' : 'b-check', size: 21, stroke: 2.2, color: cant ? t.muted : look.accent),
      );
      body = Row(
        children: [
          if (picture != null && !cant) picture! else ExcludeSemantics(child: mark),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                words(cant ? 'You said you can’t' : answered, cant ? '' : line),
                if (large) Align(alignment: Alignment.centerLeft, child: act),
              ],
            ),
          ),
          if (!large) ...[const SizedBox(width: 12), act],
        ],
      );
    } else {
      body = Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: SizedBox(width: 28, child: Center(child: ExcludeSemantics(child: TkIcon(icon, size: 24, stroke: 1.8, duo: true, color: look.accent)))),
          ),
          const SizedBox(width: 20),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Expanded(child: Align(alignment: Alignment.centerLeft, child: act)),
                    if (!large) cannot,
                  ],
                ),
                if (why.isNotEmpty) Transform.translate(offset: const Offset(0, -9), child: Text(why, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted))),
                if (large) Align(alignment: Alignment.centerLeft, child: cannot),
              ],
            ),
          ),
        ],
      );
    }
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(label, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
          if (said || trouble.isNotEmpty) const SizedBox(height: 8),
          body,
          if (said && trouble.isEmpty) const SizedBox(height: 8),
          if (needed) Text('Answer this, or say you can’t', style: tkText(size: 13.5, weight: 600, lineHeight: 1.4, color: t.danger)),
        ],
      ),
    );
  }
}

final _shots = Expando<ImageProvider>();

/// A photo just taken, small: one picture however often its page is drawn
/// again (a letter typed under it), so it is read once.
ImageProvider tkShot(List<int> bytes) => _shots[bytes] ??= ResizeImage(MemoryImage(bytes is Uint8List ? bytes : Uint8List.fromList(bytes)), width: 240);

/// A picture that was just made (a photo, a signature), small, at the start
/// of its line; a signature keeps its paper.
class TkMadePicture extends StatelessWidget {
  const TkMadePicture(this.image, {super.key, required this.says, this.paper = false});
  final ImageProvider image;
  final String says;
  final bool paper;

  @override
  Widget build(BuildContext context) => ClipRRect(
    borderRadius: BorderRadius.circular(12),
    child: ColoredBox(
      color: paper ? TkPine.white : TkTheme.tokens(context).muted.withValues(alpha: 0.14),
      child: Image(image: image, width: paper ? 64 : 56, height: paper ? 40 : 56, fit: paper ? BoxFit.contain : BoxFit.cover, semanticLabel: says, errorBuilder: (_, _, _) => SizedBox(width: paper ? 64 : 56, height: paper ? 40 : 56)),
    ),
  );
}

/// Yes or no, as a switch at the end of its question.
class TkYesNo extends StatelessWidget {
  const TkYesNo(this.label, {super.key, required this.on, required this.onChanged});
  final String label;
  final bool on;
  final ValueChanged<bool>? onChanged;

  @override
  Widget build(BuildContext context) => Row(
    children: [
      Expanded(child: Text(label, style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: TkTheme.tokens(context).text))),
      const SizedBox(width: 14),
      TkSwitch(label: label, on: on, onChanged: onChanged),
    ],
  );
}

/// A page's second way, as wide as its button and softer: on a pale green
/// ground (Sign in with a passkey, Chat on WhatsApp).
class TkSoftCta extends StatelessWidget {
  const TkSoftCta({super.key, required this.label, this.icon, this.semantics, this.onTap});
  final String label;
  final String? icon, semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final ink = onTap == null ? t.muted : t.text;
    return Semantics(
      container: true,
      button: true,
      enabled: onTap != null,
      label: semantics ?? label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 56),
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
          alignment: Alignment.center,
          decoration: BoxDecoration(color: onTap == null ? TkLook.of(context).soft : tkMarkGround(context), borderRadius: BorderRadius.circular(999)),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (icon != null) ...[TkIcon(icon!, size: 21, stroke: 1.8, color: ink), const SizedBox(width: 10)],
              Flexible(child: Text(label, textAlign: TextAlign.center, style: tkText(size: 16.5, weight: 650, lineHeight: 1.2, color: ink))),
            ],
          ),
        ),
      ),
    );
  }
}

/// A heading between two parts of a page that are not lists (Or sign in to
/// Taskiem), as a section's.
class TkGroupHead extends StatelessWidget {
  const TkGroupHead(this.title, {super.key});
  final String title;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(0, 34, 0, 14),
    child: Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 20, lineHeight: 1.25, color: TkTheme.tokens(context).text))),
  );
}
