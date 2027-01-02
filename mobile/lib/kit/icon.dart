// The web's icons (web/src/icons.tsx), drawn from the same paths
// (theme/icons.g.dart): a 24-unit grid, a 1.7 stroke, round caps and joins,
// in the colour around them; and the "b-…" icons of the pages away from
// the chat (theme/look_icons.dart).

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../theme/icons.g.dart';
import '../theme/look_icons.dart';

class TkIcon extends StatelessWidget {
  const TkIcon(this.name, {super.key, this.size = 18, this.color, this.stroke = 1.7, this.fill = false, this.duo = false, this.tint = false});

  final String name;
  final double size;
  final Color? color;

  /// The stroke on the 24-unit grid (the web sets 2 for ticks).
  final double stroke;

  /// Filled, with no stroke (`.starred svg { fill: currentColor; stroke: none }`).
  final bool fill;

  /// Its shape tinted faintly inside the line (the open look's icons), for
  /// the ones whose line closes; the others stay a line.
  final bool duo;

  /// Tinted a little more, and whatever its line (the Tools tray's icons).
  final bool tint;

  static const _closed = {
    'b-box', 'b-receipt', 'b-money', 'b-cash', 'b-bank', 'b-bolt', 'b-truck', 'b-chat', 'b-home', 'b-bell', 'b-cart', 'b-card', 'b-people', 'b-person', 'b-flow', 'b-warn', //
    'b-pin', 'b-clock', 'b-file', 'b-camera', 'b-wallet', 'b-note', 'b-calendar', 'b-mail', 'b-school', 'b-hand', 'b-bag', 'b-start', 'b-store', 'b-lock', 'b-shield', 'b-group', //
    'b-table', 'b-mic', 'b-inbox', 'b-tag', 'b-tools', 'b-hash', 'b-device', 'b-bookmark', 'b-drop', 'b-gift', 'b-bus',
  };

  @override
  Widget build(BuildContext context) {
    final d = tkIconPaths[name] ?? tkLookIcons[name];
    if (d == null) return SizedBox(width: size, height: size);
    final c = color ?? DefaultTextStyle.of(context).style.color ?? const Color(0xFF000000);
    return SvgPicture.string(
      '<svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg" ${fill ? 'fill="#000" stroke="none"' : 'fill="${tint ? '#000" fill-opacity=".17' : duo && _closed.contains(name) ? '#000" fill-opacity=".14' : 'none'}" stroke="#000" stroke-width="$stroke"'} '
      'stroke-linecap="round" stroke-linejoin="round"><path d="$d"/></svg>',
      width: size,
      height: size,
      colorFilter: ColorFilter.mode(c, BlendMode.srcIn),
    );
  }
}

// Taskiem's mark is the brand's own file (assets/brand/mark.svg, beside
// wordmark.svg and wordmark-reversed.svg), drawn with SvgPicture.asset:
// never a mark drawn here (docs/brand/README.md).
