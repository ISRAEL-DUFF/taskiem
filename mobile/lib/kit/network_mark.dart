// A phone network's or a TV provider's mark (docs/spec/mobile-app-look.md,
// "Buying airtime, data and bills"): a round mark in its brand colour with
// its short name, or its logo where the app has the file
// (assets/networks/<key>.png, declared in pubspec.yaml once there). The
// one place brand colours are drawn, as charts and status pills have
// theirs: the networks' four, from the theme's tokens (shared with the
// web); a TV provider soft with its name. Never an imitation of a real
// logo: a plain round mark with the name only.

import 'dart:async';

import 'package:flutter/services.dart' show AssetManifest, rootBundle;
import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'kit.dart' show TkPress;
import 'open.dart' show TkOpen;
import 'tap_area.dart';

/// A network or provider the app knows: its key (the asset's name) and
/// its short name.
typedef BrandMark = ({String key, String name});

/// The phone networks (drawn in their colours) and TV providers (drawn
/// soft, with their names: their colours are not in the theme).
const brandMarks = <BrandMark>[
  (key: 'mtn', name: 'MTN'),
  (key: 'airtel', name: 'Airtel'),
  (key: 'glo', name: 'Glo'),
  (key: '9mobile', name: '9mobile'),
  (key: 'dstv', name: 'DStv'),
  (key: 'gotv', name: 'GOtv'),
  (key: 'startimes', name: 'StarTimes'),
  (key: 'showmax', name: 'Showmax'),
];

/// A network's colour and the colour of words on it, from the theme's
/// tokens (`--net-*`, shared with the web: web/src/styles.css); null for a
/// provider with none.
(Color, Color)? brandColours(BuildContext context, String key) {
  final t = TkTheme.tokens(context);
  return switch (key) {
    'mtn' => (t.netMtn, t.netMtnText),
    'airtel' => (t.netAirtel, t.netAirtelText),
    'glo' => (t.netGlo, t.netGloText),
    '9mobile' => (t.net9mobile, t.net9mobileText),
    _ => null,
  };
}

/// The mark of a name ("MTN", "MTN Airtime", "etisalat", "DStv"); null for
/// one the app does not know.
BrandMark? brandMarkOf(String name) {
  final n = name.trim().toLowerCase();
  if (n.isEmpty) return null;
  final words = [n, ...n.split(RegExp(r'\s+'))];
  for (final w in words) {
    if (w == 'etisalat') return brandMarks[3];
    for (final m in brandMarks) {
      if (w == m.key || w == m.name.toLowerCase()) return m;
    }
  }
  return null;
}

/// The logos the app holds (assets/networks/…), read once from its asset
/// list: none until files are added.
Set<String>? _logos;
Future<void>? _readingLogos;

Future<void> _readLogos() => _readingLogos ??= () async {
  try {
    final m = await AssetManifest.loadFromAssetBundle(rootBundle);
    _logos = {for (final a in m.listAssets()) if (a.startsWith('assets/networks/')) a};
  } on Object {
    _logos = const {};
  }
}();

/// One network or provider, as a round mark with its name under it: tapped
/// to choose it, [on] when chosen (a ring in the accent). A name the app
/// has no colours for is drawn soft, with its initial.
class NetworkMark extends StatefulWidget {
  const NetworkMark({super.key, required this.name, this.on = false, this.onTap, this.size, this.label = true});

  /// The network or provider as the biller calls it ("MTN", "DStv").
  final String name;
  final bool on;
  final VoidCallback? onTap;
  /// 48; 56 in the open look.
  final double? size;

  /// Its name under the mark.
  final bool label;

  @override
  State<NetworkMark> createState() => _NetworkMarkState();
}

class _NetworkMarkState extends State<NetworkMark> {
  @override
  void initState() {
    super.initState();
    if (_logos == null) unawaited(_readLogos().then((_) => mounted && (_logos?.isNotEmpty ?? false) ? setState(() {}) : null));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final mark = brandMarkOf(widget.name);
    final shown = mark?.name ?? widget.name.trim();
    final open = TkOpen.on(context);
    final d = widget.size ?? (open ? 56.0 : 48.0);
    final logo = mark == null ? null : 'assets/networks/${mark.key}.png';
    final colours = mark == null ? null : brandColours(context, mark.key);
    final drawn = _Drawn(words: shown, color: colours?.$1 ?? look.soft, ink: colours?.$2 ?? t.text, size: d);
    final face = logo != null && (_logos?.contains(logo) ?? false)
        ? ClipOval(
            child: Image.asset(logo, width: d, height: d, fit: BoxFit.cover, errorBuilder: (_, _, _) => drawn),
          )
        : drawn;
    // The ring when chosen, a gap between it and the mark.
    final ringed = Container(
      padding: const EdgeInsets.all(3),
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        border: Border.all(color: (open ? look.on : look.accent).withValues(alpha: widget.on ? 1 : 0), width: 2.5),
      ),
      child: face,
    );
    final body = Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        ringed,
        if (widget.label) ...[
          SizedBox(height: open ? 6 : 4),
          SizedBox(
            // Four across a small phone too.
            width: d + (open ? (MediaQuery.sizeOf(context).width < 352 ? 14 : 18) : 22),
            // Whole: smaller where larger text would cut it.
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Text(
                shown,
                maxLines: 1,
                softWrap: false,
                style: tkText(size: 13, weight: widget.on ? 600 : 500, lineHeight: 1.25, color: widget.on ? t.text : t.muted),
              ),
            ),
          ),
        ],
      ],
    );
    if (widget.onTap == null) return Semantics(label: shown, image: true, excludeSemantics: true, child: body);
    return TapArea(
      child: Semantics(
        button: true,
        selected: widget.on,
        label: shown,
        excludeSemantics: true,
        onTap: widget.onTap,
        child: TkPress(onTap: widget.onTap, scale: 0.95, child: body),
      ),
    );
  }
}

/// The drawn mark: the colour, the short name on it (smaller where it is
/// long; its initial where even that does not fit). Its words keep their
/// size whatever the phone's text size, as a logo does.
class _Drawn extends StatelessWidget {
  const _Drawn({required this.words, required this.color, required this.ink, required this.size});
  final String words;
  final Color color;
  final Color ink;
  final double size;

  @override
  Widget build(BuildContext context) {
    final room = size * 0.8;
    TextStyle style(double s) => tkText(size: s, weight: 700, lineHeight: 1, letterSpacing: -0.2, color: ink);
    double wide(String w, double s) {
      final p = TextPainter(text: TextSpan(text: w, style: style(s)), textDirection: TextDirection.ltr, maxLines: 1)..layout();
      final x = p.width;
      p.dispose();
      return x;
    }

    var shown = words;
    var s = size * 0.3;
    while (wide(shown, s) > room && s > size * 0.21) {
      s -= 0.5;
    }
    if (wide(shown, s) > room) (shown, s) = (words.isEmpty ? '' : words.characters.first.toUpperCase(), size * 0.4);
    return SizedBox.square(
      dimension: size,
      child: DecoratedBox(
        decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        child: Center(child: MediaQuery.withNoTextScaling(child: Text(shown, maxLines: 1, softWrap: false, style: style(s)))),
      ),
    );
  }
}
