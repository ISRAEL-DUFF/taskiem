// The drawing an item of a shop gets while it has no photo (docs/spec/
// mobile-app-look.md, "The open look"): food Nigerians know, matched by the
// item's own name. Meat is drawn only where the name says it, and swallow
// only beside a soup sold with it: a drawing never promises what the plate
// does not hold. Anything else keeps its letter on a tint.

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../theme/look.dart';
import '../theme/theme.dart';

/// A drawing's file and the ground it sits on, light and dark.
typedef ShopArt = ({String file, Color light, Color dark});

final _meat = RegExp(r'\b(chicken|turkey)\b');
final _swallow = RegExp(r'\b(yam|eba|amala|fufu|semo|semovita|swallow|garri|wheat)\b');
final _soup = RegExp(r'\b(egusi|efo|okra|okro|ogbono|afang|edikang|edikaikong|oha|ofe|bitterleaf|vegetable soup|banga)\b');
final _bites = RegExp(r'\b(small chops|puff[- ]?puff|samosa|samosas|spring rolls?)\b');
final _dark = RegExp(r'\b(zobo|hibiscus|sobolo)\b');
final _red = RegExp(r'\b(chapman)\b');

/// Sold to cook with, or another dish of the same name: never drawn as the
/// plate (ground egusi, zobo leaves, jollof spaghetti).
final _notThePlate = RegExp(r'\b(ground|grounded|raw|dried|dry|seeds?|leaf|leaves|powder|powdered|spices?|seasoning|mix|cubes?|paste|sauce|spaghetti|pasta|macaroni|noodles|\d+ ?(?:g|kg))\b');

/// The drawing for an item called [name]; null for its letter.
ShopArt? shopArt(String name) {
  final n = name.toLowerCase();
  if (_notThePlate.hasMatch(n)) return null;
  final meat = _meat.hasMatch(n) ? '-meat' : '';
  if (_bites.hasMatch(n)) return (file: 'bites', light: const Color(0xFFFBE0D8), dark: const Color(0xFF38201B));
  if (n.contains('jollof')) return (file: 'jollof$meat', light: const Color(0xFFFFE3CF), dark: const Color(0xFF3A2113));
  if (n.contains('fried rice')) return (file: 'fried-rice$meat', light: const Color(0xFFE6EFC4), dark: const Color(0xFF263013));
  if (_soup.hasMatch(n)) return (file: _swallow.hasMatch(n) ? 'soup-swallow' : 'soup', light: const Color(0xFFD9ECDD), dark: const Color(0xFF14301F));
  if (_dark.hasMatch(n)) return (file: 'drink-dark', light: const Color(0xFFEBD9F0), dark: const Color(0xFF2D1732));
  if (_red.hasMatch(n)) return (file: 'drink-red', light: const Color(0xFFFFDAD3), dark: const Color(0xFF3B1715));
  return null;
}

/// The quiet ground of a thing with no drawing, from its own name.
Color shopTint(BuildContext context, String name) {
  final look = TkLook.of(context);
  final tints = [look.lime, look.teal, look.orange, look.blue, look.violet];
  return tints[name.codeUnits.fold(0, (a, b) => a + b) % tints.length].withValues(alpha: 0.2);
}

class ShopArtTile extends StatelessWidget {
  const ShopArtTile(this.art, {super.key, required this.side});
  final ShopArt art;
  final double side;

  @override
  Widget build(BuildContext context) => Container(
    width: side,
    height: side,
    color: TkTheme.of(context).mode == TkMode.dark ? art.dark : art.light,
    alignment: Alignment.center,
    child: SvgPicture.asset('assets/shop/${art.file}.svg', width: side * 0.9, height: side * 0.9),
  );
}

/// A thing sold, small beside its name (an order's items): its drawing, or
/// its letter on a tint of its own, as the shop draws it.
class TkItemArt extends StatelessWidget {
  const TkItemArt(this.name, {super.key, this.side = 46});
  final String name;
  final double side;

  @override
  Widget build(BuildContext context) {
    final art = shopArt(name);
    return ExcludeSemantics(
      child: ClipRRect(
        borderRadius: BorderRadius.circular(13),
        child: art != null
            ? ShopArtTile(art, side: side)
            : Container(
                width: side,
                height: side,
                color: shopTint(context, name),
                alignment: Alignment.center,
                child: Text(name.isEmpty ? '?' : name.characters.first.toUpperCase(), textScaler: TextScaler.noScaling, style: tkText(size: side * 0.4, weight: 600, color: TkTheme.tokens(context).text.withValues(alpha: 0.62))),
              ),
      ),
    );
  }
}

/// A thing of the business's own on its pages (a product, a stock item, what
/// it bought to keep): its photo, else its drawing, else its [letters] on a
/// pale ground of its own; the corners as wide as the square asks.
class TkGoodsArt extends StatelessWidget {
  const TkGoodsArt(this.name, {super.key, required this.letters, this.side = 54, this.photo, this.faded = false});
  final String name;
  final String letters;
  final double side;

  /// Its photo, given the drawing or the letters to show while it is read.
  final Widget Function(Widget none)? photo;

  /// Not on sale (hidden): quiet.
  final bool faded;

  @override
  Widget build(BuildContext context) {
    final art = shopArt(name);
    final tints = TkTheme.of(context).mode == TkMode.dark ? tkGoodsTintsDark : tkGoodsTintsLight;
    final (ground, ink) = tints[name.trim().toLowerCase().codeUnits.fold(0, (h, c) => (h * 31 + c) & 0x7fffffff) % tints.length];
    final none = art != null
        ? ShopArtTile(art, side: side)
        : Container(
            width: side,
            height: side,
            color: ground,
            alignment: Alignment.center,
            child: Text(letters, maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: side * 0.32, weight: 650, color: ink)),
          );
    return ExcludeSemantics(
      child: Opacity(
        opacity: faded ? 0.45 : 1,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(side * 0.26),
          child: SizedBox(width: side, height: side, child: photo == null ? none : photo!(none)),
        ),
      ),
    );
  }
}
