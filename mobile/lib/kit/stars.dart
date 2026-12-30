// A rating's stars (docs/spec/mobile-app-look.md, "Ratings"; the founder's
// drawing of 12 December 2026): five stars drawn with the "b-star" icon
// in the theme's star colour (`t.star`, the web's `--star`), the ones not
// given soft; a row to show an average ("★★★★★ 4.7 (128)"), and a row to
// give stars, each star its own 48 px button ("4 stars").

import 'package:flutter/widgets.dart';

import '../theme/theme.dart';
import 'icon.dart';
import 'look.dart' show tkTabular;
import 'motion.dart' show TkIn;
import 'open.dart' show TkOpen, TkPine, tkOpenEdge;
import 'kit.dart' show TkPress;

/// A star on the green, in either theme (the dark theme's own).
const _onPine = Color(0xFFF5B82E);

/// "4.7": an average as the stars' line says it.
String tkStarsWords(double avg) => avg.toStringAsFixed(1);

/// "1 star", "4 stars".
String tkStarCount(int n) => n == 1 ? '1 star' : '$n stars';

/// Five stars showing [value] (rounded to whole stars), the rest soft.
/// Seen only: the words beside them say the figure.
class TkStars extends StatelessWidget {
  const TkStars({super.key, required this.value, this.size = 13, this.gap = 1, this.pine = false, this.line = false, this.lands = false});

  /// On paper: a star not given is a line round its shape.
  final bool line;

  /// Just given: they pop in one after another.
  final bool lands;

  /// On a page's green: the brighter star, the ones not given faint white.
  final bool pine;
  final double value;
  final double size;
  final double gap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final on = value.round().clamp(0, 5);
    final ink = pine ? _onPine : t.star;
    // The open look: a star not given is grey, not a pale one.
    final rest = pine ? TkPine.white.withValues(alpha: 0.22) : (TkOpen.on(context) ? tkOpenEdge(context) : t.star.withValues(alpha: 0.3));
    return ExcludeSemantics(
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (var i = 0; i < 5; i++)
            Padding(
              padding: EdgeInsets.only(right: i < 4 ? gap : 0),
              child: _in(i, on, i >= on && line ? TkIcon('b-star', size: size, stroke: 1.5, color: t.muted.withValues(alpha: 0.6)) : TkIcon('b-star', size: size, fill: true, color: i < on ? ink : rest)),
            ),
        ],
      ),
    );
  }

  Widget _in(int i, int on, Widget star) => lands && i < on
      ? TkIn(duration: const Duration(milliseconds: 320), delay: Duration(milliseconds: 60 * i), curve: Tk.springBounce, scale: 0.4, child: star)
      : star;
}

/// An average as a card or a row shows it: the stars and "4.7 (128)", or
/// [words] in place of the count ("4.7 · 128 ratings"). One label to a
/// screen reader: "4.7 stars from 128 ratings".
class TkRatingLine extends StatelessWidget {
  const TkRatingLine({super.key, required this.avg, required this.count, this.words, this.size = 12.5, this.star = 12});
  final double avg;
  final int count;

  /// The words after the stars; none, "4.7 (128)".
  final String? words;
  final double size;
  final double star;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      label: '${tkStarsWords(avg)} stars from $count ${count == 1 ? 'rating' : 'ratings'}',
      excludeSemantics: true,
      child: TkOpen.on(context)
          // The open look: one star, the figure bold.
          ? Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TkIcon('b-star', size: star + 2, fill: true, color: t.star),
                const SizedBox(width: 4),
                Flexible(
                  child: Text.rich(
                    TextSpan(
                      text: tkStarsWords(avg),
                      style: TextStyle(fontWeight: FontWeight.w600, color: t.text),
                      children: [
                        TextSpan(text: words == null ? ' ($count)' : ' · $count ${count == 1 ? 'rating' : 'ratings'}', style: TextStyle(fontWeight: FontWeight.w400, color: t.muted)),
                      ],
                    ),
                    style: tkText(size: size + 1, lineHeight: 1.45, color: t.muted).copyWith(fontFeatures: tkTabular),
                  ),
                ),
              ],
            )
          : Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          TkStars(value: avg, size: star),
          const SizedBox(width: 4),
          Flexible(
            child: Text(
              words ?? '${tkStarsWords(avg)} ($count)',
              maxLines: 1,
              softWrap: false,
              overflow: TextOverflow.fade,
              style: tkText(size: size, color: t.muted).copyWith(fontFeatures: tkTabular),
            ),
          ),
        ],
      ),
    );
  }
}

/// Stars to give: five buttons of 48 px, the ones up to [value] in the
/// star colour, the rest soft grey; each labelled "N stars" (with [what],
/// "N stars for Jollof rice"), selected when it is the one given.
class TkStarPick extends StatelessWidget {
  const TkStarPick({super.key, required this.value, required this.onPick, this.what, this.size = 28, this.center = false, this.outline = false, this.spread = false});

  /// Across the whole of its room.
  final bool spread;

  /// The open look: a star not given is a line round its shape, not grey.
  final bool outline;

  /// The stars given (0 for none yet).
  final int value;
  final ValueChanged<int>? onPick;
  final String? what;
  final double size;

  /// Centred in its room (the chat's card); else from the start.
  final bool center;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final cell = size + 20 < 48 ? 48.0 : size + 20;
    return Row(
      mainAxisSize: spread ? MainAxisSize.max : MainAxisSize.min,
      mainAxisAlignment: spread ? MainAxisAlignment.spaceBetween : (center ? MainAxisAlignment.center : MainAxisAlignment.start),
      children: [
        for (var n = 1; n <= 5; n++)
          Semantics(
            button: true,
            selected: value == n,
            label: what == null ? tkStarCount(n) : '${tkStarCount(n)} for $what',
            excludeSemantics: true,
            onTap: onPick == null ? null : () => onPick!(n),
            child: TkPress(
              onTap: onPick == null ? null : () => onPick!(n),
              scale: 0.9,
              child: SizedBox(
                width: cell,
                height: cell,
                child: Center(
                  child: outline && n > value
                      ? TkIcon('b-star', size: size, stroke: 1.6, color: spread ? t.muted.withValues(alpha: 0.7) : t.muted)
                      : TkIcon('b-star', size: size, fill: true, color: n <= value ? t.star : t.muted.withValues(alpha: 0.35)),
                ),
              ),
            ),
          ),
      ],
    );
  }
}
