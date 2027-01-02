// What "@", "#" and "/invoice" offer, over the message box (the founder, 26
// December 2026; docs/spec/mobile-app-look.md, "The list over the message
// box"): a paper list floating over the chat, its kinds the paper's index
// tabs; things with a price as a price list (the name, dots, the price), the
// rest with their picture; the first under a highlighter, ready to take. What
// is typed after the mark in the message box is what is looked for: the list
// has no box of its own.

import 'dart:async';

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart' show SvgPicture;

import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show tkInitials;
import '../kit/motion.dart';
import '../kit/slip.dart' show TkSlipDots;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_apps.dart' show AppMark, AppName, appIcon;
import 'over_box.dart';
import 'ref_card.dart' show refNeeds;
import 'saved_one.dart' show savedIcon;
import 'tags.dart';
import 'words.dart';

/// A price list's head: what it is, and whose, at its end.
typedef TagHead = ({String title, String whose});

class TagPicker extends StatelessWidget {
  const TagPicker({
    super.key,
    required this.query,
    required this.groups,
    required this.first,
    required this.onPick,
    this.mark = '',
    this.label = 'Tag something',
    this.head,
    this.onParts,
    this.opened,
    this.chips = const [],
    this.chip = 'all',
    this.onChip,
    this.more,
    this.offline = false,
  });
  final String query;
  final List<TagGroup> groups;

  /// Written before each name ("#Rice"), where the list has one mark.
  final String mark;

  /// What a screen reader hears the list as.
  final String label;
  final TagHead? head;

  /// The kinds it may show, the one on, and a tab pressed.
  final List<String> chips;
  final String chip;
  final ValueChanged<String>? onChip;

  /// "Show more", when the tab has more than it shows.
  final VoidCallback? more;

  /// The server could not be asked: what the phone keeps was searched.
  final bool offline;

  /// What Enter would take: highlighted.
  final TagSuggestion? first;
  final ValueChanged<TagSuggestion> onPick;

  /// "›" on a Smarto: its parts opened under it (or put away); [opened]
  /// the one open.
  final ValueChanged<TagSuggestion>? onParts;
  final String? opened;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final still = tkStill(context);
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    final none = groups.every((g) => g.items.isEmpty);
    final list = SingleChildScrollView(
      key: ValueKey('$chip|${head?.title}'),
      primary: false,
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (head case final h?) ...[
            Padding(
              padding: const EdgeInsets.fromLTRB(0, 5, 0, 8),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.baseline,
                textBaseline: TextBaseline.alphabetic,
                children: [
                  Text(h.title, style: tkText(size: 16, weight: 650, lineHeight: 1.25, color: t.text)),
                  const SizedBox(width: 12),
                  Expanded(child: Text(h.whose, textAlign: TextAlign.end, maxLines: 1, overflow: TextOverflow.ellipsis, style: quiet)),
                ],
              ),
            ),
            Container(height: 1.5, margin: const EdgeInsets.only(bottom: 3), color: TkPaperLook.of(context).seam),
          ],
          if (offline) Padding(padding: const EdgeInsets.symmetric(vertical: 7), child: Text('Searching what is on this phone', style: quiet)),
          if (none)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 10),
              child: Text(query.isEmpty ? 'Nothing here yet' : 'Nothing found for "$query"', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
            ),
          for (final g in groups)
            Semantics(
              container: true,
              label: g.label.isEmpty ? (head == null ? 'Taskiem' : head!.title) : g.label,
              explicitChildNodes: true,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (g.label.isNotEmpty) Padding(padding: const EdgeInsets.fromLTRB(0, 8, 0, 4), child: Text(g.label, style: quiet)),
                  for (final (i, s) in g.items.indexed)
                    _in(
                      s,
                      i,
                      _Pick(
                        s: s,
                        mark: mark == '/' ? (s.kind == 'saved' ? '@' : '#') : mark,
                        first: identical(s, first),
                        line: i > 0 && !identical(s, first) && !identical(g.items[i - 1], first),
                        onTap: () => onPick(s),
                        open: s.id == opened,
                        onParts: s.parts != null && onParts != null ? () => onParts!(s) : null,
                      ),
                    ),
                ],
              ),
            ),
          if (more != null) Center(child: _More(onTap: more!)),
        ],
      ),
    );
    final paper = OverPaper(child: still ? list : AnimatedSize(duration: const Duration(milliseconds: 200), curve: Tk.ease, alignment: Alignment.bottomCenter, child: list));
    final whole = Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: chips.length < 2
          ? paper
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _Tabs(chips: chips, on: chip, onPick: (k) => onChip?.call(k)),
                Flexible(child: paper),
              ],
            ),
    );
    return TkIn(duration: const Duration(milliseconds: 240), curve: Tk.ease, dy: 12, scale: 0.985, alignment: Alignment.bottomCenter, child: whole);
  }

  /// Each row comes in after the one over it, once.
  Widget _in(TagSuggestion s, int i, Widget row) =>
      TkIn.rise(key: ValueKey('${s.kind}|${s.partOf ?? ''}|${s.id}'), index: i, child: row);
}

/// The kinds, as an index's tabs over the paper: the one on is the paper's.
class _Tabs extends StatefulWidget {
  const _Tabs({required this.chips, required this.on, required this.onPick});
  final List<String> chips;
  final String on;
  final ValueChanged<String> onPick;

  @override
  State<_Tabs> createState() => _TabsState();
}

class _TabsState extends State<_Tabs> {
  final _on = GlobalKey();

  @override
  void initState() {
    super.initState();
    _see();
  }

  @override
  void didUpdateWidget(_Tabs old) {
    super.didUpdateWidget(old);
    if (old.on != widget.on) _see();
  }

  /// The one on, in sight.
  void _see() => WidgetsBinding.instance.addPostFrameCallback((_) {
    final at = _on.currentContext;
    if (at == null || !at.mounted) return;
    unawaited(Scrollable.ensureVisible(at, alignment: 0.5, duration: tkStill(at) ? Duration.zero : const Duration(milliseconds: 260), curve: Tk.ease));
  });

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final high = 12 + MediaQuery.textScalerOf(context).scale(13.5) * 1.6;
    final time = tkStill(context) ? Duration.zero : const Duration(milliseconds: 180);
    return Semantics(
      container: true,
      label: 'Kinds',
      explicitChildNodes: true,
      child: SizedBox(
        // Drawn [high]; a finger has the room over them too.
        height: high < 48 ? 48 : high,
        child: Stack(
          children: [
            Positioned(left: 14, right: 14, bottom: 0, height: high, child: DecoratedBox(decoration: BoxDecoration(color: look.tabs, borderRadius: const BorderRadius.vertical(top: Radius.circular(12))))),
            Positioned.fill(
              left: 14,
              right: 14,
              child: ClipRRect(
                borderRadius: const BorderRadius.vertical(top: Radius.circular(12)),
                child: SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  primary: false,
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final k in widget.chips)
                        Semantics(
                          key: k == widget.on ? _on : null,
                          button: true,
                          selected: k == widget.on,
                          label: tagChipLabels[k] ?? k,
                          onTap: () => widget.onPick(k),
                          excludeSemantics: true,
                          child: GestureDetector(
                            behavior: HitTestBehavior.opaque,
                            onTap: () => widget.onPick(k),
                            child: Align(
                              alignment: Alignment.bottomCenter,
                              child: AnimatedContainer(
                                duration: time,
                                curve: Curves.easeOut,
                                height: high,
                                constraints: const BoxConstraints(minWidth: 48),
                                padding: const EdgeInsets.symmetric(horizontal: 12),
                                alignment: Alignment.center,
                                decoration: BoxDecoration(color: k == widget.on ? look.paper : look.paper.withValues(alpha: 0), borderRadius: const BorderRadius.vertical(top: Radius.circular(11))),
                                child: Text(tagChipLabels[k] ?? k, maxLines: 1, style: tkText(size: 13.5, weight: k == widget.on ? 640 : 540, lineHeight: 1.2, color: k == widget.on ? t.text : t.muted)),
                              ),
                            ),
                          ),
                        ),
                    ],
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

/// "Show more", as words.
class _More extends StatelessWidget {
  const _More({required this.onTap});
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    label: 'Show more',
    onTap: onTap,
    excludeSemantics: true,
    child: TkPress(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 14),
        child: Text('Show more', style: tkText(size: 14.5, weight: 620, lineHeight: 1.4, color: TkLook.of(context).accent)),
      ),
    ),
  );
}

/// One to pick: a thing with a price on a price list's line, any other with
/// its picture, its name and a line.
class _Pick extends StatelessWidget {
  const _Pick({required this.s, required this.mark, required this.first, required this.line, required this.onTap, this.onParts, this.open = false});
  final TagSuggestion s;
  final String mark;
  final bool first;

  /// A hairline between it and the one over it.
  final bool line;
  final VoidCallback onTap;

  /// A Smarto's "›": its parts under it; [open] while they are.
  final VoidCallback? onParts;
  final bool open;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // Smartos ("/smarto") by the name they are shown by, no mark before it.
    final app = s.kind == 'app' || s.kind.startsWith('app-');
    final name = s.kind == 'save-new' ? 'Save "@${s.name}"…' : (s.kind.startsWith('smarto') || app ? s.name : '$mark${s.tagName}');
    final price = pricedLine(s.sub);
    final amount = s.amount ?? price?.price;
    final end = [?(s.amount != null ? null : price?.per), ?s.state, ?s.badge].where((x) => x.isNotEmpty).join(' · ');
    final sub = price != null && s.amount == null ? price.rest : (s.sub ?? '');
    final big = tkText(size: 15, weight: 600, lineHeight: 1.3, color: t.text);
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    // What is still to do ("To pay", "Late"), in the paper's orange.
    final said = quiet.copyWith(color: s.state != null && refNeeds(s.state!) ? TkPaperLook.of(context).warn : null);
    final Widget words = amount == null
        ? Row(
            children: [
              if (_picture(context) case final p?) ...[SizedBox(width: 34, child: Center(child: p)), const SizedBox(width: 11)],
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [s.kind == 'app' ? AppName(name, style: big) : Text(name, style: big), if (sub.isNotEmpty) Text(sub, style: quiet)],
                ),
              ),
              if (end.isNotEmpty) ...[const SizedBox(width: 8), Text(end, style: said)],
            ],
          )
        : Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              TkSlipDots(TextSpan(text: name, style: big), TextSpan(text: amount, style: tkText(size: 15, weight: 640, lineHeight: 1.3, color: t.text))),
              if (sub.isNotEmpty || end.isNotEmpty)
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(child: Text(sub, style: quiet)),
                    if (end.isNotEmpty) ...[const SizedBox(width: 10), Flexible(flex: 0, child: Text(end, textAlign: TextAlign.end, style: said))],
                  ],
                ),
            ],
          );
    final body = Container(
      constraints: const BoxConstraints(minHeight: 50),
      // A part sits under its Smarto, indented.
      padding: EdgeInsets.fromLTRB(s.partOf != null ? 26 : 0, 7, 0, 7),
      alignment: Alignment.centerLeft,
      child: words,
    );
    final row = Semantics(
      button: true,
      label: [name, ?s.sub, ?s.amount, ?s.state, ?s.badge].join(', ') + (s.explore != null ? ': see their card' : ''),
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: first ? _Highlighted(child: body) : DecoratedBox(decoration: BoxDecoration(border: line ? Border(top: BorderSide(color: TkPaperLook.of(context).rule)) : null), child: body),
      ),
    );
    final parts = onParts;
    if (parts == null) return row;
    // A Smarto: "›" opens its parts under it (saved-smart-objects §6.2).
    return Row(
      children: [
        Expanded(child: row),
        PartsButton(name: s.name, open: open, onTap: parts),
      ],
    );
  }

  /// Who or what it is; none for a thing on a price list.
  Widget? _picture(BuildContext context) {
    final t = TkTheme.tokens(context);
    final l = TkTrayLook.of(context), look = TkLook.of(context);
    Widget face(Color ground, Color ink) => Container(
      width: 34,
      height: 34,
      decoration: BoxDecoration(color: ground, shape: BoxShape.circle),
      alignment: Alignment.center,
      child: Text(initialsOf(s.name), textScaler: TextScaler.noScaling, style: tkText(size: 12.5, weight: 650, lineHeight: 1, color: ink)),
    );
    Widget icon(String name, Color c) => TkIcon(name, size: 23, stroke: 1.75, tint: true, color: c);
    return switch (s.kind) {
      // Not linked (found in Explore): soft, not green.
      'business' when s.explore != null => face(look.soft, t.muted),
      'business' => face(l.held, l.heldInk),
      'customer' => face(look.soft, t.text),
      'invoice' || 'bill' => icon('b-receipt', l.money),
      'order' || 'purchase' => icon('b-bag', l.goods),
      'taskiem' => ClipOval(child: SvgPicture.asset('assets/brand/mark.svg', width: 34, height: 34)),
      'service' => icon('b-clock', l.work),
      // "/smarto" (saved-smart-objects.md §16).
      'smarto' => TkFace(tkInitials(s.name), name: s.name, size: 34),
      // "/gorro" (business-apps.md §8): the company's own mark.
      'app' || 'app-home' => AppMark(name: s.kind == 'app' ? s.name : s.id, colour: s.colour ?? '', size: 34),
      'app-command' => icon(appIcon(s.name), look.accent),
      'smarto-list' => icon('b-group', l.yours),
      'smarto-new' => TkIcon('plus', size: 21, stroke: 2, color: look.accent),
      'save-new' => TkIcon('plus', size: 21, stroke: 2, color: look.accent),
      'saved' when s.parts != null => icon('b-group', l.yours),
      'saved' => icon(savedIcon(s.savedKind ?? '', fileType: s.fileType), l.yours),
      _ => null,
    };
  }
}

/// The first, under a highlighter drawn along it as it comes.
class _Highlighted extends StatelessWidget {
  const _Highlighted({required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => TweenAnimationBuilder<double>(
    tween: Tween(begin: tkStill(context) ? 1 : 0, end: 1),
    duration: const Duration(milliseconds: 360),
    curve: const Interval(0.15, 1, curve: Tk.easeOut),
    child: child,
    builder: (context, v, child) => CustomPaint(painter: _Pen(TkTrayLook.of(context).held, v), child: child),
  );
}

class _Pen extends CustomPainter {
  const _Pen(this.color, this.v);
  final Color color;
  final double v;

  @override
  void paint(Canvas canvas, Size size) {
    if (v <= 0) return;
    // Past the words each way, leaning a little, paler in its middle.
    final all = Rect.fromLTWH(-9, 0, size.width + 18, size.height);
    final r = Rect.fromLTWH(all.left, all.top, all.width * v, all.height);
    canvas.save();
    canvas.translate(0, size.height / 2);
    canvas.skew(-0.05, 0);
    canvas.translate(0, -size.height / 2);
    canvas.drawRRect(
      RRect.fromRectAndCorners(r, topLeft: const Radius.circular(9), bottomLeft: const Radius.circular(5), topRight: const Radius.circular(5), bottomRight: const Radius.circular(9)),
      Paint()..shader = LinearGradient(colors: [color, color.withValues(alpha: 0.72), color], stops: const [0, 0.6, 1]).createShader(all),
    );
    canvas.restore();
  }

  @override
  bool shouldRepaint(_Pen old) => old.v != v || old.color != color;
}

/// "›" on a Smarto in the picker: its parts opened under it, or put away
/// (pointing down while they are open). 48 px to press.
class PartsButton extends StatelessWidget {
  const PartsButton({super.key, required this.name, required this.open, required this.onTap});
  final String name;
  final bool open;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      expanded: open,
      label: open ? 'Hide the parts of @$name' : 'The parts of @$name',
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: SizedBox(
          width: 48,
          height: 48,
          child: Center(child: RotatedBox(quarterTurns: open ? 1 : 0, child: TkIcon('chevron', size: 18, color: t.muted))),
        ),
      ),
    );
  }
}
