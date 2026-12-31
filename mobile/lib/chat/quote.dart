// The message being answered, as WhatsApp's: a soft panel, a bar down its
// left end in the colour of whose it is, their name, two lines of what they
// said, and the picture itself at its end when it is one
// (docs/spec/mobile-app-look.md, "A quoted message").

import 'package:flutter/widgets.dart';

import '../kit/icon.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart' show ChatFiles;
import '../api/api.g.dart' show LinkMessage;

/// A name's colour in a chat: the same name, the same accent's ink. The
/// green is yours alone.
Color senderInk(BuildContext context, String name) {
  final look = TkLook.of(context);
  final inks = [look.violetInk, look.orangeInk, look.blueInk, look.tealInk, look.redInk];
  return inks[name.codeUnits.fold<int>(0, (a, c) => (a * 31 + c) & 0x7fffffff) % inks.length];
}

/// Whose message is quoted: yours in the green, theirs in their own. In a
/// bubble of yours, by day, a shade darker: its green ground takes some of
/// the ink's contrast (4.5:1 on it).
Color quoteInk(BuildContext context, {required bool mine, required String name, bool onGreen = false}) {
  final ink = mine ? TkLook.of(context).limeInk : senderInk(context, name);
  return onGreen && TkTheme.of(context).mode == TkMode.light ? Color.lerp(ink, TkTheme.tokens(context).text, 0.14)! : ink;
}

/// The small icon before a photo's, a voice note's or a file's line.
String? quoteIcon(String? kind) => switch (kind) { 'photo' => 'camera', 'voice' => 'mic', 'document' || 'file' => 'b-file', _ => null };

class QuotePanel extends StatelessWidget {
  const QuotePanel({super.key, required this.who, this.said, required this.line, required this.ink, required this.ground, this.lineInk, this.icon, this.photo, this.close, this.onClose, this.margin = EdgeInsets.zero});

  /// Whose it is ("You", a name), empty for one no longer here.
  final String who;

  /// The same for a screen reader, when it needs more ("Replying to Ada").
  final String? said;
  final String line;
  final Color ink, ground;
  final Color? lineInk;
  final String? icon;

  /// The photo quoted, filling the panel's end.
  final Widget? photo;

  /// In the message box: × and what it says to a screen reader.
  final String? close;
  final VoidCallback? onClose;
  final EdgeInsets margin;

  static const _photo = 56.0;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final muted = lineInk ?? t.muted;
    final end = photo != null ? _photo : 0.0;
    return Padding(
      padding: margin,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(12),
        child: ColoredBox(
          color: ground,
          child: Stack(
            children: [
              ConstrainedBox(
                constraints: BoxConstraints(minHeight: photo != null ? _photo : 0),
                child: Padding(
                  padding: EdgeInsets.fromLTRB(13, 6, (close != null && photo == null ? 34 : 11) + end, 7),
                  child: MergeSemantics(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        if (who.isNotEmpty) Text(who, semanticsLabel: said, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13.5, weight: 650, lineHeight: 1.35, color: ink)),
                        if (line.isNotEmpty)
                          Text.rich(
                            TextSpan(children: [
                              if (icon != null) WidgetSpan(alignment: PlaceholderAlignment.middle, child: Padding(padding: const EdgeInsets.only(right: 4), child: TkIcon(icon!, size: 14, color: muted))),
                              TextSpan(text: line),
                            ]),
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
                            style: tkText(size: 13.5, lineHeight: 1.35, color: muted),
                          ),
                      ],
                    ),
                  ),
                ),
              ),
              Positioned(left: 0, top: 0, bottom: 0, width: 4, child: ColoredBox(color: ink)),
              if (photo != null) Positioned(right: 0, top: 0, bottom: 0, width: _photo, child: photo!),
              if (close != null)
                Positioned(
                  right: 0,
                  top: 0,
                  child: TapArea(
                    child: Semantics(
                      button: true,
                      label: close,
                      onTap: onClose,
                      excludeSemantics: true,
                      child: TkPress(
                        onTap: onClose,
                        // A finger's room, inside the panel; drawn in its corner.
                        child: Container(
                          width: tapMin,
                          height: tapMin,
                          alignment: Alignment.topRight,
                          child: SizedBox(
                            width: 32,
                            height: 32,
                            child: Center(
                              child: photo == null
                                  ? TkIcon('b-x', size: 16, stroke: 2, color: t.muted)
                                  : Container(
                                      width: 20,
                                      height: 20,
                                      alignment: Alignment.center,
                                      decoration: const BoxDecoration(color: TkQuoteLook.scrim, shape: BoxShape.circle),
                                      child: const TkIcon('b-x', size: 12, stroke: 2.4, color: TkQuoteLook.onScrim),
                                    ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// The quoted photo itself, once it is here.
class QuotePhoto extends StatelessWidget {
  const QuotePhoto({super.key, required this.m, required this.files});
  final LinkMessage m;
  final ChatFiles files;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: files,
    builder: (context, _) {
      final f = files.of(m);
      final t = TkTheme.tokens(context);
      final ground = ColoredBox(color: t.chatSelect, child: Center(child: TkIcon('camera', size: 18, color: t.muted)));
      if (f == null || f.size == null) return ground;
      return Image.memory(f.bytes, fit: BoxFit.cover, cacheWidth: (112 * MediaQuery.devicePixelRatioOf(context)).round(), gaplessPlayback: true, excludeFromSemantics: true);
    },
  );
}
