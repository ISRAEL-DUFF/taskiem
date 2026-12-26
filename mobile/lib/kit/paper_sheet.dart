// A slip of paper that comes up over the chat (docs/spec/mobile-app-look.md,
// "Paper slips"): a tool's form, and what it asks before it runs. Its head
// and its strips stay; what is between them scrolls. It rises as a sheet
// does (showTkSheet) and is put away as one: ×, a press beside it, the
// phone's back, or pulled down by its head.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../theme/theme.dart';
import 'icon.dart' show TkIcon;
import 'kit.dart' show TkOnPaper, TkPress;
import 'motion.dart';
import 'sheet.dart' show tkSheetFrame;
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
      key: ValueKey(widget.face),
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
      builder: (context, screen) => Stack(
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
                  constraints: BoxConstraints(maxHeight: math.max(160, screen.maxHeight - pad.top - 24)),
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
                    child: slip,
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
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
