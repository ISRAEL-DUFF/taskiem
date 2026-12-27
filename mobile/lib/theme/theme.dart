// The app's theme: the web chat's tokens (tokens.g.dart, generated from the
// web's CSS) and its type, so every screen is drawn as the web draws it
// (docs/spec/mobile-app.md §4.1).

import 'package:flutter/widgets.dart';

import 'look.dart' show TkLook;
import 'tokens.g.dart';

export 'tokens.g.dart';

/// Light or dark: light is the default, as on the web; dark is the person's
/// choice (or follows the phone, when they choose that).
enum TkMode { light, dark }

/// The theme a screen is drawn with.
class TkTheme extends InheritedWidget {
  const TkTheme({super.key, required this.mode, required super.child, this.own, this.look});

  final TkMode mode;

  /// Tokens of its own, for a part of a screen (the words on your own
  /// bubble); else the app's.
  final TkTokens? own;

  TkTokens get t => own ?? (mode == TkMode.dark ? tkAppDark : tkAppLight);

  /// The app look's accents of its own, for a part of a screen on a dark
  /// ground in the light; else the mode's.
  final TkLook? look;

  /// [child] with [change] made to the tokens in force (a part of a screen
  /// with a few colours of its own).
  static Widget recolour(BuildContext context, TkTokens Function(TkTokens t) change, Widget child, {TkLook? look}) {
    final theme = of(context);
    return TkTheme(mode: theme.mode, own: change(theme.t), look: look ?? theme.look, child: child);
  }

  static TkTheme of(BuildContext context) {
    final theme = context.dependOnInheritedWidgetOfExactType<TkTheme>();
    assert(theme != null, 'No TkTheme above this widget');
    return theme!;
  }

  /// The tokens of the theme in force.
  static TkTokens tokens(BuildContext context) => of(context).t;

  @override
  bool updateShouldNotify(TkTheme old) => old.mode != mode || old.own != own || old.look != look;
}

/// The app's tokens. The chat's colours are the web chat's, WhatsApp's
/// (docs/spec/mobile-app-look.md, "The chat", 20 November 2026): the warm
/// wallpaper with its doodles, their bubbles white (a lifted grey in the
/// dark), yours light green with the usual dark words, read ticks blue. The
/// chat keeps the app's own shapes; only its colours went back.
final tkAppLight = tkLight;

final tkAppDark = tkDark;

/// The families after Inter's latin file, one per alphabet: the browser picks
/// among the web's files by unicode-range; Flutter falls back letter by letter.
const tkFallback = <String>[
  'InterLatinExt',
  'InterVietnamese',
  'InterGreek',
  'InterGreekExt',
  'InterCyrillic',
  'InterCyrillicExt',
  // Arrows (→ in "₦1,200 → ₦1,400"): cut from Inter 4.1's variable font,
  // as Google's alphabet files have none.
  'InterArrows',
  // Emoji: the phone's own (this name is the tests', where Chromium's Noto
  // Color Emoji is loaded to draw what the web's pictures show).
  'NotoColorEmoji',
];

/// Text as the web sets it: Inter at a size, a weight, a line height as a
/// multiple, and the web's letter features (`font-feature-settings: "cv11",
/// "ss01"` on the body). The weight is set on the variable font's axis too,
/// so every platform draws the weight the web does.
TextStyle tkText({
  required double size,
  double weight = 400,
  double lineHeight = 1.55,
  double letterSpacing = 0,
  Color? color,
  TextDecoration? decoration,
}) {
  return TextStyle(
    fontFamily: 'Inter',
    fontFamilyFallback: tkFallback,
    fontSize: size,
    fontWeight: _weight(weight),
    fontVariations: <FontVariation>[FontVariation('wght', weight)],
    fontFeatures: const <FontFeature>[FontFeature('cv11'), FontFeature('ss01')],
    height: lineHeight,
    leadingDistribution: TextLeadingDistribution.even,
    letterSpacing: letterSpacing,
    color: color,
    decoration: decoration ?? TextDecoration.none,
    decorationColor: color,
  );
}

/// Headings and figures on the pages away from the chat. The calm look
/// (docs/spec/mobile-app-look.md, "Type") sets them in Inter, as the rest:
/// semibold, not heavy, and a little tight when large. (Direction B's Inter
/// Tight is gone.) Weights above 600 are for figures (money) alone.
TextStyle tkDisplay({required double size, double weight = 600, double lineHeight = 1.2, double? letterSpacing, Color? color}) => tkText(
  size: size,
  weight: weight,
  lineHeight: lineHeight,
  letterSpacing: letterSpacing == null ? (size >= 20 ? -size * 0.012 : 0) : letterSpacing.clamp(-size * 0.015, 0.4),
  color: color,
);

/// The letters Geologica's files lack that Nigerian names use (ṣ, ṅ, ɓ, ɗ,
/// ƙ, ƴ): words with one are set in Inter whole, never one letter of
/// another face in the middle of a name.
final _notInGeologica = RegExp('[ṢṣṄṅɓƁɗƊƘƙƳƴ]');

/// The open look's titles and figures (docs/spec/mobile-app-look.md, "The
/// open look"): Geologica, medium, tight. [words] is what it sets, so a
/// name Geologica cannot write whole is set in Inter. Only for the open
/// look's parts and screens; every other page keeps [tkDisplay].
TextStyle tkOpenType(String words, {required double size, double weight = 500, double lineHeight = 1.2, double? letterSpacing, Color? color}) {
  final spacing = letterSpacing ?? (size >= 40 ? -size * 0.045 : -size * 0.028);
  if (_notInGeologica.hasMatch(words)) return tkText(size: size * 0.96, weight: weight + 100, lineHeight: lineHeight, letterSpacing: spacing / 2, color: color);
  return TextStyle(
    fontFamily: 'Geologica',
    fontFamilyFallback: const ['GeologicaLatinExt', 'GeologicaVietnamese', 'Inter', ...tkFallback],
    fontSize: size,
    fontWeight: _weight(weight),
    fontVariations: <FontVariation>[FontVariation('wght', weight)],
    height: lineHeight,
    leadingDistribution: TextLeadingDistribution.even,
    letterSpacing: spacing,
    color: color,
    decoration: TextDecoration.none,
  );
}

FontWeight _weight(double w) {
  final i = ((w / 100).round().clamp(1, 9)) - 1;
  return FontWeight.values[i];
}

/// CSS `color-mix(in srgb, a p%, b)`, as the browser works it out (and as
/// tools/mobilegen does for the tokens): for the web's colours mixed in a
/// rule rather than kept as a token.
Color cssMix(Color a, Color b, double p) {
  final alpha = a.a * p + b.a * (1 - p);
  if (alpha == 0) return const Color(0x00000000);
  double ch(double x, double y) => (x * a.a * p + y * b.a * (1 - p)) / alpha;
  return Color.from(alpha: alpha, red: ch(a.r, b.r), green: ch(a.g, b.g), blue: ch(a.b, b.b));
}

/// A shadow as CSS draws one on a transparent thing: only outside it.
/// Flutter's BoxShadow also fills underneath, which shows through a box
/// with no colour of its own (a chip, a link-like button).
List<BoxShadow> outsideOnly(List<BoxShadow> shadows) =>
    [for (final s in shadows) BoxShadow(color: s.color, offset: s.offset, blurRadius: s.blurRadius, spreadRadius: s.spreadRadius, blurStyle: BlurStyle.outer)];
