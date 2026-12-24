// Parts the open look's money pages and their sheets share (docs/spec/
// mobile-app-look.md, "The open look", "Money owed and sales"): what is on a
// page's green, a row as wide as the phone among a page's parts, and what a
// sheet that sends something needs.

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'forms.dart' show errorWords;
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkAppLook, TkPress, TkTextButton;
import 'look.dart' show TkSplitBar;
import 'mobile.dart' show TkCountUp;
import 'notice.dart' show showTkToast;
import 'open.dart';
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
  final away = _Away();
  final out = await showTkSheet<T>(context, (_) => TkAppLook(child: TkOpen(child: _AwayOf(away: away, child: Builder(builder: builder)))));
  final going = away.going;
  if (out != null || going == null) return out;
  try {
    final late = await going;
    return late is T ? late : null;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return null;
  }
}

/// What a sheet is sending, for when it is put away before it is done.
class _Away {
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

  /// Does it and shuts the sheet with what [f] gave; what went wrong is said
  /// in the sheet, which stays.
  Future<void> sending(Future<Object?> Function() f) async {
    // A second press before the button shows it is busy sends nothing.
    if (busy) return;
    setState(() => (busy = true, error = null));
    final away = context.getInheritedWidgetOfExactType<_AwayOf>()?.away;
    final route = ModalRoute.of(context);
    try {
      final going = f();
      away?.going = going;
      final out = await going;
      if (!mounted) return;
      if (route == null || route.isCurrent) {
        Navigator.of(context).pop(out);
      } else if (route.isActive) {
        // Something opened over it meanwhile: this sheet goes, that stays.
        Navigator.of(context).removeRoute(route, out);
      }
      // Put away while it was sent: nothing under it is shut in its place.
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
  const TkSheetWords(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => tkOnLine(Text(words, style: tkText(size: 15, lineHeight: 1.42, color: TkTheme.tokens(context).muted)));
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
