// The way in's own parts, in the open look (docs/spec/mobile-app-look.md,
// "Signing in"): Taskiem's mark at the top of a page, and life on Taskiem, a
// few pieces of it laid on the first page.

import 'dart:math' as math;

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../theme/look.dart' show TkLook;
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart' show TkOnPaper;
import 'keyboard.dart';
import 'motion.dart';
import 'open.dart' show tkOpenFigure;
import 'slip.dart';

/// Taskiem at the top of a page of the way in: the mark alone, or smaller
/// with its name beside it ([named]). The brand's own files, never redrawn.
class TkWayMark extends StatelessWidget {
  const TkWayMark({super.key, this.named = false});
  final bool named;

  @override
  Widget build(BuildContext context) => Semantics(
    label: 'Taskiem',
    image: true,
    excludeSemantics: true,
    child: Center(
      child: named
          ? Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                SvgPicture.asset('assets/brand/mark.svg', width: 34, height: 34),
                const SizedBox(width: 9),
                SvgPicture.asset(TkTheme.of(context).mode == TkMode.dark ? 'assets/brand/wordmark-reversed.svg' : 'assets/brand/wordmark.svg', height: 21),
              ],
            )
          : SvgPicture.asset('assets/brand/mark.svg', width: 48, height: 48),
    ),
  );
}

/// Life on Taskiem: an order said in a chat, what was paid for it, the rider,
/// and "On its way". They come in one after another, in that order, then each
/// floats a little, in its own time. Seen only: a screen reader is not told
/// of it. Smaller on a short phone; folded away while the keyboard is up, so
/// what is typed in and its button stay in view, and still folded while what
/// was typed is sent ([busy]), not back for a moment before the next page.
class TkLifeArt extends StatefulWidget {
  const TkLifeArt({super.key, this.busy = false});
  final bool busy;

  @override
  State<TkLifeArt> createState() => _TkLifeArtState();
}

class _TkLifeArtState extends State<TkLifeArt> with SingleTickerProviderStateMixin {
  static const _tall = 236.0, _wide = 330.0;
  late final _a = AnimationController(vsync: this, duration: const Duration(seconds: 7));
  bool _folded = false;

  void _fold() {
    final up = KeyboardRoom.up(context);
    _folded = up || (_folded && widget.busy);
    if (!tkRepeatingMotion || tkStill(context) || _folded) {
      _a.stop();
    } else if (!_a.isAnimating) {
      _a.repeat();
    }
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _fold();
  }

  @override
  void didUpdateWidget(TkLifeArt old) {
    super.didUpdateWidget(old);
    _fold();
  }

  @override
  void dispose() {
    _a.dispose();
    super.dispose();
  }

  /// [child] where it lies, [turn] degrees askew, come in [after] so long and
  /// floating [by] so many points; [at] is its place in the time they share.
  Widget _piece({required double turn, required int after, required double at, double by = 4, double dx = 0, double dy = 14, required Widget child}) => TkIn(
    duration: const Duration(milliseconds: 620),
    delay: Duration(milliseconds: after),
    curve: Tk.springBounce,
    dx: dx,
    dy: dy,
    scale: 0.94,
    fadeBy: 0.5,
    child: AnimatedBuilder(
      animation: _a,
      builder: (context, child) {
        // From rest (nothing moved) and back to it, whatever its place.
        double wave(double x) => math.sin(2 * math.pi * (_a.value + x)) - math.sin(2 * math.pi * x);
        return Transform.translate(
          offset: Offset(0, by * wave(at)),
          child: Transform.rotate(angle: (turn + 0.7 * wave(at + 0.25)) * math.pi / 180, child: child),
        );
      },
      child: child,
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final still = tkStill(context);
    // What a first page needs under it, on a phone of this height
    // with this size of text.
    final room = (MediaQuery.sizeOf(context).height / math.max(1, MediaQuery.textScalerOf(context).scale(1)) - 564).clamp(136.0, _tall);
    final lift = [BoxShadow(color: dark ? const Color(0x66000000) : t.brand.withValues(alpha: 0.13), blurRadius: 26, offset: const Offset(0, 10))];

    Widget bubble(String words, {bool mine = false}) => Container(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 13),
      decoration: BoxDecoration(
        color: mine ? t.chatOut : t.chatIn,
        borderRadius: BorderRadius.only(
          topLeft: const Radius.circular(20),
          topRight: const Radius.circular(20),
          bottomLeft: Radius.circular(mine ? 20 : 5),
          bottomRight: Radius.circular(mine ? 5 : 20),
        ),
        boxShadow: lift,
      ),
      child: Text(words, style: tkText(size: 15, color: t.text)),
    );

    final art = SizedBox(
      width: _wide,
      height: _tall,
      child: Stack(
        clipBehavior: Clip.none,
        children: [
          Positioned(
            left: 45,
            top: 8,
            child: TkIn(
              duration: const Duration(milliseconds: 520),
              scale: 0.86,
              child: Container(
                width: 232,
                height: 220,
                decoration: BoxDecoration(borderRadius: const BorderRadius.all(Radius.elliptical(116, 110)), color: dark ? t.brand.withValues(alpha: 0.5) : TkLook.of(context).accent.withValues(alpha: 0.065)),
              ),
            ),
          ),
          Positioned(left: 4, top: 20, child: _piece(turn: -3, after: 120, at: 0, child: bubble('Two plates of jollof, please'))),
          Positioned(
            right: 0,
            top: 82,
            child: _piece(
              turn: 3,
              after: 420,
              at: 0.35,
              by: 5,
              child: Container(
                width: 196,
                decoration: BoxDecoration(borderRadius: BorderRadius.circular(18), boxShadow: lift),
                child: TkOnPaper(
                  child: TkSlip(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Text('Mama’s Kitchen', style: tkText(size: 13, color: t.muted)),
                        const SizedBox(height: 3),
                        Row(
                          children: [
                            Expanded(child: Text('₦9,000', style: tkOpenFigure(size: 23, color: t.text))),
                            // It lands once the slip is there.
                            const TkIn(
                              duration: Duration(milliseconds: 340),
                              delay: Duration(milliseconds: 980),
                              curve: Tk.springBounce,
                              scale: 1.7,
                              fadeBy: 0.4,
                              child: TkStamp('Paid', small: true),
                            ),
                          ],
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
          Positioned(
            left: 12,
            top: 104,
            child: _piece(
              turn: -5,
              after: 1180,
              at: 0.6,
              // It rides in.
              dx: -46,
              dy: 0,
              child: Container(
                width: 74,
                height: 74,
                alignment: Alignment.center,
                decoration: BoxDecoration(shape: BoxShape.circle, color: dark ? t.brandDark : t.brand, boxShadow: lift),
                child: TkIcon('b-bike', size: 44, stroke: 1.7, color: dark ? t.brandDarkText : t.brandDark),
              ),
            ),
          ),
          Positioned(left: 78, top: 184, child: _piece(turn: 2, after: 1480, at: 0.8, child: bubble('On its way 🛵', mine: true))),
        ],
      ),
    );
    final quick = still ? Duration.zero : const Duration(milliseconds: 280);
    return ExcludeSemantics(
      child: IgnorePointer(
        child: ClipRect(
          clipper: const _Beside(),
          child: AnimatedAlign(
            duration: quick,
            curve: Curves.easeInOutCubic,
            alignment: Alignment.topCenter,
            heightFactor: _folded ? 0 : 1,
            child: AnimatedOpacity(
              duration: quick,
              // Gone before it is folded, and back once there is room for it.
              curve: _folded ? const Interval(0, 0.35) : const Interval(0.45, 1),
              opacity: _folded ? 0 : 1,
              child: Padding(
                padding: const EdgeInsets.only(top: 14),
                child: SizedBox(
                  height: room,
                  child: FittedBox(
                    clipBehavior: Clip.none,
                    // It is a picture: large text does not make it larger.
                    child: RepaintBoundary(child: MediaQuery.withNoTextScaling(child: art)),
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Clipped as it folds, not at its sides or, while it is open, at its foot,
/// where a piece floats and its shadow goes on.
class _Beside extends CustomClipper<Rect> {
  const _Beside();

  @override
  Rect getClip(Size size) => Rect.fromLTRB(-40, -30, size.width + 40, size.height + math.min(40, size.height * 0.3));

  @override
  bool shouldReclip(_Beside old) => false;
}
