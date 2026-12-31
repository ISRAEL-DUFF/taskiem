// Parts the open look's money pages and their sheets share (docs/spec/
// mobile-app-look.md, "The open look", "Money owed and sales"): what is on a
// page's green, a row as wide as the phone among a page's parts, and what a
// sheet that sends something needs.

import 'dart:math' as math;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import '../app/passkey.dart' show PasskeyCancelled;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'forms.dart' show errorWords;
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkAppLook, TkPress, TkTextButton;
import 'look.dart' show TkSplitBar;
import 'mobile.dart' show TkCountUp, tkAmountFits, tkWordsWide;
import 'notice.dart' show showTkToast;
import 'open.dart';
import 'round_actions.dart' show TkRoundAction;
import 'sheet.dart' show showTkSheet;
import 'tap_area.dart' show TapArea;

/// On a page's green: what the figure is and what stands at the line's end
/// (how many, when it is due), the figure, a line under it, and whatever
/// comes after (a bar and its key, the page's button).
class TkMoneyTop extends StatelessWidget {
  const TkMoneyTop({super.key, required this.label, this.end = '', this.late = false, required this.kobo, this.sub = '', this.subLate = '', this.lateFirst = false, this.children = const [], this.semanticsLabel, this.labelInk, this.subDot = true});

  /// False: [sub] and [subLate] are one sentence, no dot between.
  final bool subDot;
  final String label;

  /// [label] in a colour of its own, bold: how a thing stands (an order to a
  /// supplier's Say what came).
  final Color? labelInk;

  /// At the line's end; [late]: in red, it has passed its day.
  final String end;
  final bool late;

  /// Null while it is read.
  final int? kobo;
  final String sub;

  /// After [sub], in amber: how many of them are late.
  final String subLate;

  /// [subLate] before [sub]: how much is overdue leads.
  final bool lateFirst;
  final List<Widget> children;

  /// What a screen reader hears the whole green as.
  final String? semanticsLabel;

  @override
  Widget build(BuildContext context) {
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    final figure = tkOpenFigure(size: 38, color: TkPine.white);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: semanticsLabel ?? label,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // With large text what is at the end goes under, whole.
            Wrap(
              alignment: WrapAlignment.spaceBetween,
              spacing: 10,
              children: [
                Text(label, style: labelInk == null ? small : small.merge(tkStandOut(labelInk!))),
                if (end.isNotEmpty) Text(end, style: late ? small.merge(tkStandOut(tkLookOpenPine.redInk)) : small),
              ],
            ),
            const SizedBox(height: 4),
            FittedBox(
              fit: BoxFit.scaleDown,
              alignment: Alignment.centerLeft,
              child: kobo == null ? Text('₦ …', style: figure) : TkCountUp(kobo!, style: figure),
            ),
            if (sub.isNotEmpty || subLate.isNotEmpty) ...[
              const SizedBox(height: 4),
              Text.rich(
                () {
                  final red = TextSpan(text: subLate, style: tkStandOut(TkPine.late));
                  final dot = sub.isEmpty || subLate.isEmpty ? '' : (subDot ? ' · ' : ' ');
                  return TextSpan(children: lateFirst ? [red, TextSpan(text: '$dot$sub')] : [TextSpan(text: '$sub$dot'), red]);
                }(),
                style: small,
              ),
            ],
            ...children,
          ],
        ),
      ),
    );
  }
}

/// How many stand at each stage, side by side on the green (Draft, Sent,
/// Confirmed, Coming in): none faint, some in lime. Two across with large
/// text.
class TkPineCounts extends StatelessWidget {
  const TkPineCounts(this.counts, {super.key});
  final List<(String, int)> counts;

  @override
  Widget build(BuildContext context) {
    final across = MediaQuery.textScalerOf(context).scale(10) > 13 ? 2 : counts.length;
    Widget one((String, int) c) => Column(
      children: [
        FittedBox(fit: BoxFit.scaleDown, child: Text('${c.$2}', maxLines: 1, style: tkOpenFigure(size: 25, color: c.$2 > 0 ? tkLookOpenPine.limeInk : TkPine.white.withValues(alpha: 0.55)))),
        const SizedBox(height: 5),
        // One word is never broken ("Confirme-d"): a little smaller instead.
        FittedBox(
          fit: BoxFit.scaleDown,
          child: Text(c.$1, maxLines: 1, style: tkText(size: 13, weight: c.$2 > 0 ? 600 : 400, lineHeight: 1.35, color: c.$2 > 0 ? TkPine.white : TkPine.soft)),
        ),
      ],
    );
    return Semantics(
      container: true,
      label: counts.map((c) => '${c.$1}: ${c.$2}').join(', '),
      excludeSemantics: true,
      child: Column(
        children: [
          for (var i = 0; i < counts.length; i += across) ...[
            if (i > 0) const SizedBox(height: 14),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [for (final c in counts.skip(i).take(across)) Expanded(child: one(c))],
            ),
          ],
        ],
      ),
    );
  }
}

/// Two figures side by side on the green, a thin line over and between them
/// (Still owed, This week): what each is, the figure, a line under it, in
/// amber when [late]. One that opens something is pressed whole.
class TkPineTwo extends StatelessWidget {
  const TkPineTwo(this.two, {super.key});
  final List<({String words, String figure, String line, bool late, VoidCallback? onTap})> two;

  @override
  Widget build(BuildContext context) {
    final line = BorderSide(color: TkLook.of(context).line);
    Widget one(({String words, String figure, String line, bool late, VoidCallback? onTap}) f) => MergeSemantics(
      child: Semantics(
        button: f.onTap != null,
        child: TkPress(
          onTap: f.onTap,
          scale: 0.98,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(f.words, style: tkText(size: 15, lineHeight: 1.4, color: TkPine.soft)),
              const SizedBox(height: 2),
              FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(f.figure, maxLines: 1, style: tkOpenFigure(size: 21, color: TkPine.white))),
              const SizedBox(height: 2),
              if (f.line.isNotEmpty) Text(f.line, style: tkText(size: 14, weight: f.late ? 600 : 400, lineHeight: 1.4, color: f.late ? TkPine.late : TkPine.soft)),
            ],
          ),
        ),
      ),
    );
    final stacked = MediaQuery.textScalerOf(context).scale(10) > 15;
    return Container(
      margin: const EdgeInsets.only(top: 22),
      padding: const EdgeInsets.only(top: 15),
      decoration: BoxDecoration(border: Border(top: line)),
      child: stacked
          ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [for (final (i, f) in two.indexed) ...[if (i > 0) const SizedBox(height: 14), one(f)]])
          : IntrinsicHeight(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final (i, f) in two.indexed)
                    Expanded(
                      child: DecoratedBox(
                        decoration: BoxDecoration(border: i > 0 ? Border(left: line) : null),
                        child: Padding(padding: EdgeInsets.only(left: i > 0 ? 18 : 0, right: i < two.length - 1 ? 14 : 0), child: one(f)),
                      ),
                    ),
                ],
              ),
            ),
    );
  }
}

/// What a page on the green does, as round buttons (one student's: Record
/// cash, Remind, A promise, Receipts): the [main] one lime, the others a line
/// round their icon.
class TkPineActions extends StatelessWidget {
  const TkPineActions({super.key, required this.items, this.main = true});
  final List<TkRoundAction> items;

  /// The first is the page's main one, filled.
  final bool main;

  @override
  Widget build(BuildContext context) {
    // Two across with large text, so no word is broken.
    final across = MediaQuery.textScalerOf(context).scale(10) > 13 && items.length > 2 ? 2 : items.length;
    Widget one(TkRoundAction a, bool lime) => TapArea(
      child: Semantics(
        button: true,
        enabled: a.onTap != null,
        label: a.semantics ?? a.label,
        excludeSemantics: true,
        onTap: a.onTap,
        child: TkPress(
          onTap: a.onTap,
          child: Opacity(
            opacity: a.onTap == null ? 0.5 : 1,
            child: Column(
              children: [
                Container(
                  width: 52,
                  height: 52,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: lime ? TkTheme.tokens(context).primary : null,
                    border: lime ? null : Border.all(color: TkPine.white.withValues(alpha: 0.28), width: 1.4),
                  ),
                  alignment: Alignment.center,
                  child: TkIcon(a.icon, size: 24, stroke: 1.8, color: lime ? TkTheme.tokens(context).primaryText : TkPine.white),
                ),
                const SizedBox(height: 8),
                FittedBox(fit: BoxFit.scaleDown, child: Text(a.label, maxLines: 1, style: tkText(size: 13, weight: 600, lineHeight: 1.35, color: TkPine.white))),
              ],
            ),
          ),
        ),
      ),
    );
    return Padding(
      padding: const EdgeInsets.only(top: 22),
      child: Column(
        children: [
          for (var i = 0; i < items.length; i += across) ...[
            if (i > 0) const SizedBox(height: 16),
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [for (final (k, a) in items.skip(i).take(across).indexed) Expanded(child: one(a, main && i + k == 0))],
            ),
          ],
        ],
      ),
    );
  }
}

/// How many stand at each age, as coloured columns side by side, cool to
/// hot (who owes, by how late): the count over each, what it is under. On a
/// page's green or on the page itself. A tap picks one; the others go faint.
class TkAgeColumns<T> extends StatelessWidget {
  const TkAgeColumns({super.key, required this.ages, this.on, required this.onPick, this.height = 74});
  final List<({T key, String words, String said, int count})> ages;
  final T? on;
  final ValueChanged<T> onPick;
  final double height;

  static const _onDark = [Color(0xFF7FD6BF), Color(0xFFC8F169), Color(0xFFFFDE82), Color(0xFFFFB45E), Color(0xFFFF8A80)];
  static const _onLight = [Color(0xFF7FCDB6), Color(0xFF8CC63F), Color(0xFFF2C14E), Color(0xFFF0913A), Color(0xFFD9483F)];

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final colours = TkLook.of(context).onPine || TkTheme.of(context).mode == TkMode.dark ? _onDark : _onLight;
    final most = ages.fold(0, (n, a) => a.count > n ? a.count : n);
    return LayoutBuilder(
      builder: (context, box) {
        const gap = 10.0;
        // The names all of one size, the longest whole over its column.
        final part = (box.maxWidth - gap * (ages.length - 1)) / ages.length;
        final widest = ages.fold<double>(1, (a, x) => math.max(a, tkWordsWide(context, x.words, tkText(size: 12.5, weight: 600))));
        final size = 12.5 * math.min(1.0, part / widest);
        return Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            for (final (i, a) in ages.indexed) ...[
              if (i > 0) const SizedBox(width: gap),
              Expanded(
                child: Semantics(
                  button: true,
                  selected: a.key == on,
                  label: a.said,
                  excludeSemantics: true,
                  onTap: () => onPick(a.key),
                  child: TkPress(
                    onTap: () => onPick(a.key),
                    scale: 0.96,
                    child: Opacity(
                      opacity: on == null || a.key == on ? 1 : 0.45,
                      child: Column(
                        children: [
                          FittedBox(fit: BoxFit.scaleDown, child: Text('${a.count}', maxLines: 1, style: tkOpenAmount(size: 17, weight: 700, color: t.text))),
                          const SizedBox(height: 6),
                          Container(
                            height: a.count <= 0 || most <= 0 ? 3 : math.max(8, height * a.count / most),
                            decoration: BoxDecoration(
                              color: a.count <= 0 ? colours[i % colours.length].withValues(alpha: 0.4) : colours[i % colours.length],
                              borderRadius: BorderRadius.vertical(top: Radius.circular(a.count <= 0 ? 2 : 9), bottom: Radius.circular(a.count <= 0 ? 2 : 3)),
                            ),
                          ),
                          const SizedBox(height: 8),
                          FittedBox(fit: BoxFit.scaleDown, child: Text(a.words, maxLines: 1, style: tkText(size: size, weight: a.key == on ? 600 : 400, lineHeight: 1.35, color: a.key == on ? t.text : t.muted))),
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ],
          ],
        );
      },
    );
  }
}

/// The next few days to choose from, side by side across the page (a promise
/// to pay): the day's name over its number, the one chosen filled.
class TkDayBoxes extends StatelessWidget {
  const TkDayBoxes({super.key, required this.days, required this.on, required this.onPick, this.label = 'Days'});
  final List<({String key, String top, String number, String said})> days;
  final String? on;
  final ValueChanged<String> onPick;
  final String label;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: Row(
        children: [
          for (final (i, d) in days.indexed) ...[
            if (i > 0) const SizedBox(width: 8),
            Expanded(
              child: Semantics(
                button: true,
                selected: d.key == on,
                label: d.said,
                excludeSemantics: true,
                onTap: () => onPick(d.key),
                child: TkPress(
                  onTap: () => onPick(d.key),
                  scale: 0.95,
                  child: Container(
                    constraints: const BoxConstraints(minHeight: 66),
                    padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 8),
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      color: d.key == on ? t.primary : null,
                      border: Border.all(color: d.key == on ? t.primary : tkOpenEdge(context), width: 1.4),
                      borderRadius: BorderRadius.circular(18),
                    ),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        FittedBox(fit: BoxFit.scaleDown, child: Text(d.top, maxLines: 1, style: tkText(size: 13, lineHeight: 1.3, color: d.key == on ? t.primaryText : t.muted))),
                        FittedBox(fit: BoxFit.scaleDown, child: Text(d.number, maxLines: 1, style: tkText(size: 19, weight: 700, lineHeight: 1.3, color: d.key == on ? t.primaryText : t.text))),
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

/// Lines of what something is made of, each with its money at the end (a
/// term's fees), quiet words after a name ([note]: optional, for WAEC), and
/// their [total] under a line. A line with no money says its words there
/// (a class).
class TkFactLines extends StatelessWidget {
  const TkFactLines(this.lines, {super.key, this.total, this.totalLabel = 'Total', this.foot = false});

  /// The total alone in a sheet's foot, whose own edge it keeps.
  final bool foot;
  final List<({String words, String note, String end})> lines;
  final String? total;
  final String totalLabel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final style = tkText(size: 16, lineHeight: 1.35, color: t.text);
    final money = tkOpenAmount(color: t.text);
    // Beside a long amount a word would break: the amount goes under.
    final room = MediaQuery.sizeOf(context).width - 40 - 14;
    final below = lines.any((l) => tkWordsWide(context, l.words, style, word: true) + tkWordsWide(context, l.end, money) > room || !tkAmountFits(context, l.end, money, share: 0.55));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final l in lines)
          MergeSemantics(
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 10),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text.rich(TextSpan(text: l.words, children: [if (l.note.isNotEmpty) TextSpan(text: ' · ${l.note}', style: tkText(size: 14, lineHeight: 1.35, color: t.muted))]), style: style),
                        if (below && l.end.isNotEmpty) FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(l.end, maxLines: 1, style: money)),
                      ],
                    ),
                  ),
                  if (!below && l.end.isNotEmpty) ...[const SizedBox(width: 14), Text(l.end, style: money)],
                ],
              ),
            ),
          ),
        if (total != null) ...[
          // The total alone (a page's foot, over its button) has no line of
          // its own.
          if (lines.isNotEmpty) ...[const SizedBox(height: 8), const TkOpenLine()],
          MergeSemantics(
            child: Padding(
              padding: lines.isEmpty ? EdgeInsets.symmetric(horizontal: foot ? 0 : 4, vertical: 2) : const EdgeInsets.fromLTRB(4, 14, 4, 4),
              child: Row(
                children: [
                  Text(totalLabel, style: tkText(size: 16, lineHeight: 1.35, color: t.muted)),
                  const SizedBox(width: 14),
                  Expanded(child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerRight, child: Text(total!, maxLines: 1, style: tkOpenFigure(size: 26, color: t.text)))),
                ],
              ),
            ),
          ),
        ],
      ],
    );
  }
}

/// The small arrow at the end of a row that opens a page of its own.
class TkGoes extends StatelessWidget {
  const TkGoes({super.key});

  @override
  Widget build(BuildContext context) => ExcludeSemantics(child: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted));
}

/// A page's foot while several are chosen: how many, what will be done, and
/// the button that does it.
class TkChosenFoot extends StatelessWidget {
  const TkChosenFoot({super.key, required this.words, this.line = '', required this.cta});
  final String words, line;
  final Widget cta;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final said = Semantics(
      liveRegion: true,
      container: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(words, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
          if (line.isNotEmpty) Text(line, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
        ],
      ),
    );
    if (MediaQuery.textScalerOf(context).scale(10) > 13) {
      return Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [said, const SizedBox(height: 10), cta]);
    }
    return Row(children: [Expanded(flex: 3, child: said), const SizedBox(width: 14), Expanded(flex: 2, child: cta)]);
  }
}

/// The figure on the green in its shares: a bar, and under it what each part
/// is with its amount. A share of nothing is left out.
class TkMoneyShares extends StatelessWidget {
  const TkMoneyShares(this.shares, {super.key, this.whole = false});
  final List<({Color color, String words, int kobo, String amount})> shares;

  /// Every share in the key, one of nothing too (Still owed, ₦0).
  final bool whole;

  @override
  Widget build(BuildContext context) {
    final all = shares.fold(0, (n, s) => n + s.kobo);
    if (all <= 0 && !whole) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.only(top: 18),
      child: Column(
        children: [
          if (all > 0) TkSplitBar(
            height: 8,
            legend: false,
            // At least a sliver: a small part is still a part.
            parts: [for (final s in shares) (label: s.words, share: s.kobo <= 0 ? 0 : (100 * s.kobo / all).ceil(), color: s.color)],
          ),
          if (all > 0) const SizedBox(height: 9),
          TkKeyLines([for (final s in shares) if (s.kobo > 0 || whole) (color: s.color, words: s.words, amount: s.amount)]),
        ],
      ),
    );
  }
}

/// The figure on the green by what it went on (a month's spending): a bar,
/// then each kind with its dot, a line under it and its amount.
class TkPineKinds extends StatelessWidget {
  const TkPineKinds(this.kinds, {super.key});
  final List<({Color color, String words, String line, int kobo, String amount})> kinds;

  @override
  Widget build(BuildContext context) {
    final all = kinds.fold(0, (n, k) => n + k.kobo);
    return Padding(
      padding: const EdgeInsets.only(top: 18),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (all > 0) TkSplitBar(height: 8, legend: false, parts: [for (final k in kinds) (label: k.words, share: k.kobo <= 0 ? 0 : (100 * k.kobo / all).ceil(), color: k.color)]),
          const SizedBox(height: 4),
          for (final k in kinds)
            MergeSemantics(
              child: Padding(
                padding: const EdgeInsets.only(top: 12),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Padding(padding: const EdgeInsets.only(top: 6), child: TkKeyDot(k.color, room: 11)),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(k.words, style: tkText(size: 16, weight: 600, lineHeight: 1.35, color: TkPine.white)),
                          Text(k.line, style: tkText(size: 14.5, lineHeight: 1.35, color: TkPine.soft)),
                        ],
                      ),
                    ),
                    const SizedBox(width: 12),
                    ConstrainedBox(
                      constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.45),
                      child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerRight, child: Text(k.amount, maxLines: 1, style: tkOpenAmount(size: 16, weight: 700, color: TkPine.white))),
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Among a page's parts, as wide as the phone (a line of filters): the
/// page's 16 px sides are given back to it.
class TkWide extends SingleChildRenderObjectWidget {
  const TkWide({super.key, this.side = 16, required super.child});
  final double side;

  @override
  RenderObject createRenderObject(BuildContext context) => _RenderWide(side);

  @override
  // ignore: library_private_types_in_public_api
  void updateRenderObject(BuildContext context, _RenderWide renderObject) => renderObject.side = side;
}

class _RenderWide extends RenderShiftedBox {
  _RenderWide(this._side) : super(null);
  double _side;
  set side(double x) {
    if (x == _side) return;
    _side = x;
    markNeedsLayout();
  }

  @override
  Size computeDryLayout(BoxConstraints c) => c.constrain(Size(c.maxWidth, child!.getDryLayout(BoxConstraints.tightFor(width: c.maxWidth + 2 * _side)).height));

  @override
  void performLayout() {
    child!.layout(BoxConstraints.tightFor(width: constraints.maxWidth + 2 * _side), parentUsesSize: true);
    size = constraints.constrain(Size(constraints.maxWidth, child!.size.height));
    (child!.parentData! as BoxParentData).offset = Offset(-_side, 0);
  }

  // Its sides, past the page's own, are pressed too.
  @override
  bool hitTest(BoxHitTestResult result, {required Offset position}) {
    if (position.dy < 0 || position.dy >= size.height || position.dx < -_side || position.dx >= size.width + _side) return false;
    if (hitTestChildren(result, position: position)) {
      result.add(BoxHitTestEntry(this, position));
      return true;
    }
    return false;
  }
}

/// A sheet in the open look: what [showTkSheet] opens is not under the page's.
/// Put away while it was sending ([TkSending]), it still answers with what
/// came of it once that is known, so the page under it says so and reads
/// again; what went wrong is a toast, the sheet being gone.
Future<T?> showTkOpenSheet<T>(BuildContext context, WidgetBuilder builder) async {
  final away = _Away(context);
  final out = await showTkSheet<T>(context, (_) => TkAppLook(child: TkOpen(child: _AwayOf(away: away, child: Builder(builder: builder)))));
  final going = away.going;
  if (out != null || going == null) return out;
  try {
    final late = await going;
    return late is T ? late : null;
  } on PasskeyCancelled {
    return null;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
}

/// What a sheet is sending, for when it is put away before it is done.
class _Away {
  _Away(this.page);

  /// The page it was opened from, to say it on.
  final BuildContext page;
  Future<Object?>? going;
}

class _AwayOf extends InheritedWidget {
  const _AwayOf({required this.away, required super.child});
  final _Away away;

  @override
  bool updateShouldNotify(_AwayOf old) => old.away != away;
}

/// A sheet's button and its error: pressed once, busy till done, then shut.
mixin TkSending<T extends StatefulWidget> on State<T> {
  bool busy = false;
  String? error;

  /// For a sheet that stays to show what was done: [f], still told to who
  /// opened it (its error too) when it is put away, before or after it is done.
  Future<R> keeping<R extends Object>(Future<R> f) async {
    final away = context.getInheritedWidgetOfExactType<_AwayOf>()?.away;
    final route = ModalRoute.of(context);
    away?.going = f;
    try {
      return await f;
    } on Object {
      if (mounted && (route?.isActive ?? true)) away?.going = null;
      rethrow;
    }
  }

  /// Does it and shuts the sheet with what [f] gave; what went wrong is said
  /// in the sheet, which stays. [done] is said once it is done, on the page
  /// under it if the sheet was put away meanwhile.
  Future<void> sending(Future<Object?> Function() f, {String? done}) async {
    // A second press before the button shows it is busy sends nothing.
    if (busy) return;
    setState(() => (busy = true, error = null));
    final away = context.getInheritedWidgetOfExactType<_AwayOf>()?.away;
    final route = ModalRoute.of(context);
    try {
      final going = f();
      away?.going = going;
      final out = await going;
      if (done != null) {
        final page = mounted ? context : away?.page;
        if (page != null && page.mounted) showTkToast(page, done);
      }
      if (!mounted) return;
      if (route == null || route.isCurrent) {
        Navigator.of(context).pop(out);
      } else if (route.isActive) {
        // Something opened over it meanwhile: this sheet goes, that stays.
        Navigator.of(context).removeRoute(route, out);
      }
      // Put away while it was sent: nothing under it is shut in its place.
    } on PasskeyCancelled {
      // The phone's own passkey sheet was closed: nothing went, nothing said.
      if (mounted && (route?.isActive ?? true)) {
        away?.going = null;
        setState(() => busy = false);
      }
    } on Object catch (e) {
      // Said in the sheet while it is there; else by who opened it.
      if (mounted && (route?.isActive ?? true)) {
        away?.going = null;
        setState(() => (error = errorWords(e), busy = false));
      }
    }
  }
}

/// What a sheet does, whole, under its title.
class TkSheetWords extends StatelessWidget {
  const TkSheetWords(this.words, {super.key, this.loud = false});
  final String words;

  /// What the sheet is for, in the page's ink (what a tool does).
  final bool loud;

  @override
  Widget build(BuildContext context) => tkOnLine(Text(words, style: tkText(size: loud ? 16.5 : 15, lineHeight: 1.42, color: loud ? TkTheme.tokens(context).text : TkTheme.tokens(context).muted)));
}

/// In line with a page's or a sheet's words, 4 px in from its parts.
Widget tkOnLine(Widget child) => Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: child);

/// Two figures that belong together, side by side with a thin line between:
/// what each is, the figure, a line under it ([late]: in red).
class TkTwoFigures extends StatelessWidget {
  const TkTwoFigures(this.two, {super.key});
  final List<({String words, String figure, String line, bool late})> two;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkFigureCross(
      across: MediaQuery.textScalerOf(context).scale(10) > 15 ? 1 : 2,
      cells: [
        for (final f in two)
          MergeSemantics(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(f.words, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                const SizedBox(height: 2),
                FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(f.figure, maxLines: 1, style: tkOpenAmount(size: 26, weight: 700, color: t.text))),
                if (f.line.isNotEmpty) Text(f.line, style: tkText(size: 14, weight: f.late ? 600 : 400, lineHeight: 1.4, color: f.late ? TkLook.of(context).redInk : t.muted)),
              ],
            ),
          ),
      ],
    );
  }
}

/// A page's foot: the quieter thing in words, the page's button filled
/// beside it, a little wider; with large text one under the other.
class TkWordsFoot extends StatelessWidget {
  const TkWordsFoot({super.key, required this.label, this.icon, this.semantics, this.onTap, required this.cta});
  final String label;
  final String? icon;
  final String? semantics;
  final VoidCallback? onTap;
  final Widget cta;

  @override
  Widget build(BuildContext context) {
    final words = TkTextButton(label: label, icon: icon, semantics: semantics, lines: 2, onTap: onTap);
    if (MediaQuery.textScalerOf(context).scale(10) > 13) {
      return Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: [cta, const SizedBox(height: 4), Center(child: words)]);
    }
    return Row(
      children: [
        Expanded(flex: 20, child: Center(child: words)),
        const SizedBox(width: 12),
        Expanded(flex: 27, child: cta),
      ],
    );
  }
}

/// A sheet's foot: its button, and another way on in words under it (Ask
/// for a quote, Change the time, Cancelled).
class TkCtaWords extends StatelessWidget {
  const TkCtaWords({super.key, required this.cta, required this.label, this.semantics, this.danger = false, this.onTap});
  final Widget cta;
  final String label;
  final String? semantics;
  final bool danger;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      cta,
      Center(child: TkInWords(label: label, semantics: semantics, size: 16, danger: danger, room: const EdgeInsets.fromLTRB(20, 14, 20, 6), onTap: onTap)),
    ],
  );
}

/// What was just done, in words with a tick: no box round it.
class TkSaid extends StatelessWidget {
  const TkSaid(this.lines, {super.key, this.icon = 'b-check-ring'});
  final List<String> lines;
  final String icon;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    container: true,
    child: tkOnLine(
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ExcludeSemantics(child: TkIcon(icon, size: 24, stroke: 1.8, duo: true, color: TkLook.of(context).accent)),
          const SizedBox(width: 14),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [for (final l in lines) Text(l, style: tkText(size: 15.5, weight: 500, lineHeight: 1.42, color: TkTheme.tokens(context).text))],
            ),
          ),
        ],
      ),
    ),
  );
}

/// A page's quiet words, in line with the rest.
class TkQuiet extends StatelessWidget {
  const TkQuiet(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => tkOnLine(Text(words, style: tkText(size: 15, lineHeight: 1.42, color: TkTheme.tokens(context).muted)));
}

/// What is wrong with what was typed, in red over the button.
class TkWrong extends StatelessWidget {
  const TkWrong(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => Semantics(
    liveRegion: true,
    child: tkOnLine(Text(words, style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: TkTheme.tokens(context).danger))),
  );
}

/// What something may be, beside a green line: "May be for INV-0001", why
/// under it, and what answers it under that.
class TkMaybe extends StatelessWidget {
  const TkMaybe({super.key, required this.lead, required this.what, required this.line, required this.semantics, this.onTap, this.actions = const []});
  final String lead;
  final String what;
  final String line;
  final String semantics;

  /// Opens what it may be for.
  final VoidCallback? onTap;
  final List<Widget> actions;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final words = Container(
      padding: const EdgeInsets.fromLTRB(14, 1, 0, 1),
      decoration: BoxDecoration(border: Border(left: BorderSide(color: TkLook.of(context).on, width: 3))),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text.rich(
            TextSpan(text: '$lead ', children: [TextSpan(text: what, style: tkStandOut())]),
            style: tkText(size: 16, lineHeight: 1.35, color: t.text),
          ),
          if (line.isNotEmpty) Text(line, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
        ],
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TapArea(
          child: Semantics(
            label: semantics,
            button: onTap != null,
            excludeSemantics: true,
            onTap: onTap,
            child: onTap == null ? words : TkPress(onTap: onTap, scale: 0.99, child: words),
          ),
        ),
        if (actions.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 14),
            child: Wrap(spacing: 14, runSpacing: 10, crossAxisAlignment: WrapCrossAlignment.center, children: actions),
          ),
      ],
    );
  }
}
