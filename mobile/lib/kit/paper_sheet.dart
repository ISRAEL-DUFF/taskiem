// A slip of paper that comes up over the chat (docs/spec/mobile-app-look.md,
// "Paper slips"): a tool's form, and what it asks before it runs. Its head
// and its strips stay; what is between them scrolls (all of it, where large
// text and the keyboard leave too little between them). It rises as a sheet
// does (showTkSheet) and is put away as one: ×, a press beside it, the
// phone's back, or pulled down by its head.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkAppLook, TkOnPaper, TkPress;
import 'motion.dart';
import 'open.dart' show TkOpen;
import 'sheet.dart' show showTkSheet, tkSheetFrame;
import 'slip.dart';
import 'tap_area.dart';

class TkPaperSheet extends StatefulWidget {
  const TkPaperSheet({super.key, required this.title, this.over = '', required this.children, required this.strips, this.face = 0});
  final String title;

  /// Small, over the title ("/expense").
  final String over;
  final List<Widget> children;

  /// Torn off at a seam each, always in sight.
  final List<Widget> strips;

  /// Which of its slips this is: another comes up in its place.
  final int face;

  @override
  State<TkPaperSheet> createState() => _TkPaperSheetState();
}

class _TkPaperSheetState extends State<TkPaperSheet> with SingleTickerProviderStateMixin {
  double _drag = 0, _from = 0;
  late final AnimationController _settle = AnimationController(vsync: this, duration: Tk.tPicker)..addListener(() => setState(() => _drag = _from * (1 - Tk.springSettle.transform(_settle.value))));

  @override
  void dispose() {
    _settle.dispose();
    super.dispose();
  }

  void _close() => Navigator.of(context).maybePop();

  void _letGo(double speed) {
    if (speed > 700 || _drag > 110) return _close();
    _from = _drag;
    if (tkStill(context)) {
      setState(() => _drag = 0);
    } else {
      _settle.forward(from: 0);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final frame = tkSheetFrame(context);
    final pad = MediaQuery.paddingOf(context);
    final still = tkStill(context);
    final slip = Padding(
      padding: EdgeInsets.fromLTRB(8, 0, 8, math.max(12, pad.bottom + 4)),
      child: TkOnPaper(
        child: TkSlip(
          fits: true,
          top: 0,
          strips: widget.strips,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              GestureDetector(
                behavior: HitTestBehavior.opaque,
                excludeFromSemantics: true,
                onVerticalDragUpdate: (d) {
                  _settle.stop();
                  setState(() => _drag += d.delta.dy);
                },
                onVerticalDragEnd: (d) => _letGo(d.primaryVelocity ?? 0),
                onVerticalDragCancel: () => _letGo(0),
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(20, 14, 6, 6),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: Semantics(
                          header: true,
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              if (widget.over.isNotEmpty) Text(widget.over, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
                              Text(widget.title, style: tkOpenType(widget.title, size: 21.5, lineHeight: 1.2, color: t.text)),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(width: 8),
                      Semantics(
                        container: true,
                        button: true,
                        label: 'Close',
                        onTap: _close,
                        excludeSemantics: true,
                        child: TkPress(
                          onTap: _close,
                          child: SizedBox(width: 48, height: 48, child: Center(child: TkIcon('close', size: 22, color: t.muted))),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
              Flexible(
                child: SingleChildScrollView(
                  padding: const EdgeInsets.fromLTRB(20, 4, 20, 14),
                  child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: widget.children),
                ),
              ),
            ],
          ),
        ),
      ),
    );
    return LayoutBuilder(
      builder: (context, screen) {
        final room = math.max(160.0, screen.maxHeight - pad.top - 24);
        // The head and the strips would leave nowhere to write.
        final short = room < MediaQuery.textScalerOf(context).scale(230);
        return Stack(
          children: [
            Positioned.fill(
              child: Backdrop(
                behavior: HitTestBehavior.deferToChild,
                onClose: _close,
                child: Opacity(opacity: frame.dim, child: ColoredBox(color: t.tkVeil)),
              ),
            ),
            Positioned(
              left: 0,
              right: 0,
              bottom: 0,
              child: Transform.translate(
                // Up it only gives a little.
                offset: Offset(0, (1 - frame.rise) * screen.maxHeight * 0.75 + (_drag >= 0 ? _drag : _drag / 8)),
                child: Semantics(
                  scopesRoute: true,
                  namesRoute: true,
                  explicitChildNodes: true,
                  label: widget.title,
                  child: ConstrainedBox(
                    constraints: BoxConstraints(maxHeight: room),
                    child: AnimatedSwitcher(
                      duration: still ? Duration.zero : const Duration(milliseconds: 340),
                      reverseDuration: still ? Duration.zero : const Duration(milliseconds: 180),
                      // Both stand on the same foot.
                      layoutBuilder: (now, before) => Stack(alignment: Alignment.bottomCenter, children: [for (final b in before) IgnorePointer(child: ExcludeSemantics(child: b)), ?now]),
                      transitionBuilder: (child, a) => FadeTransition(
                        alwaysIncludeSemantics: true,
                        opacity: CurvedAnimation(parent: a, curve: const Interval(0, 0.6)),
                        child: SlideTransition(
                          position: Tween(begin: const Offset(0, 0.09), end: Offset.zero).animate(CurvedAnimation(parent: a, curve: Tk.springSettle)),
                          child: child,
                        ),
                      ),
                      // The same parts either way: the box being written in stays
                      // as it is when the keyboard comes up.
                      child: SingleChildScrollView(
                        key: ValueKey(widget.face),
                        physics: short ? null : const NeverScrollableScrollPhysics(),
                        clipBehavior: short ? Clip.hardEdge : Clip.none,
                        child: ConstrainedBox(constraints: BoxConstraints(maxHeight: short ? double.infinity : room), child: slip),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ],
        );
      },
    );
  }
}

/// A strip of it: [child] with the slip's room round it.
class TkPaperStrip extends StatelessWidget {
  const TkPaperStrip({super.key, required this.child, this.answers = false});
  final Widget child;

  /// It holds answers, whose own room is enough over and under them.
  final bool answers;

  @override
  Widget build(BuildContext context) => Padding(padding: answers ? const EdgeInsets.fromLTRB(20, 5, 20, 5) : const EdgeInsets.fromLTRB(20, 13, 20, 13), child: child);
}

/// One of a few on a paper sheet: [name], what it comes to at the end of its
/// dots ([price], none when empty), a line under it ([sub]).
typedef TkPaperChoice = ({String id, String name, String sub, String price});

/// Asks which of [choices] over the chat, on paper, as a menu's lines: the one
/// [value] ticked. Its id, or null when put away.
Future<String?> showTkPaperPick(BuildContext context, {required String title, String over = '', required List<TkPaperChoice> choices, String? value}) => showTkSheet<String>(
  context,
  (_) => TkAppLook(
    child: TkOpen(
      child: Builder(
        builder: (context) {
          final ticked = value != null && choices.any((c) => c.id == value);
          return TkPaperSheet(
            title: title,
            over: over,
            strips: const [],
            children: [
              for (final (i, c) in choices.indexed) ...[
                if (i > 0) const TkSlipRule(),
                TkPaperPickRow(c, on: ticked ? c.id == value : null, onTap: () => Navigator.of(context).pop(c.id)),
              ],
              const SizedBox(height: 4),
            ],
          );
        },
      ),
    ),
  ),
);

/// A line of [showTkPaperPick]. [on] is null when none of them is chosen yet:
/// no room is kept for a tick.
class TkPaperPickRow extends StatelessWidget {
  const TkPaperPickRow(this.choice, {super.key, this.on, required this.onTap});
  final TkPaperChoice choice;
  final bool? on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = choice;
    final name = TextSpan(text: c.name, style: tkText(size: 16.5, weight: 560, lineHeight: 1.35, color: t.text));
    return Semantics(
      container: true,
      button: true,
      selected: on,
      label: [c.name, c.price, c.sub].where((s) => s.isNotEmpty).join(', '),
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.98,
        onTap: onTap,
        child: ConstrainedBox(
          constraints: const BoxConstraints(minHeight: 48),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  mainAxisAlignment: MainAxisAlignment.center,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    if (c.price.isEmpty) Text.rich(name) else TkSlipDots(name, TextSpan(text: c.price, style: tkText(size: 16.5, weight: 650, lineHeight: 1.35, color: t.text))),
                    if (c.sub.isNotEmpty) Text(c.sub, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                  ],
                ),
              ),
              if (on case final on?)
                SizedBox(
                  width: 34,
                  child: Align(alignment: Alignment.centerRight, child: on ? TkIn.pop(child: TkIcon('b-check', size: 22, stroke: 2.4, color: TkPaperLook.of(context).good)) : null),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
