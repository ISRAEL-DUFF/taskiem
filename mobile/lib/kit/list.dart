// The kit's parts for a list in a sheet (web/src/kit.tsx, kit.css, chat.css):
// the pill search box, the chips, a row, the pill, the empty and loading
// states, and the "Open …" line under a list. Every tool's sheet and the
// pages from the chat (Linked businesses, the profile) are made of them.

import 'package:flutter/material.dart' show InputBorder, InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart' show TextInputAction;
import 'package:flutter/widgets.dart';

import '../chat/words.dart' show CardTone, toneOf;
import 'motion.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'open.dart' show TkInWords, TkMark, TkOpen, tkAmberGround, tkMarkGround, tkStandOut;
import 'kit.dart';
import 'tap_area.dart';

/// kit.css `.tk-search`: a pill of the soft ground, 46 px, the magnifier and
/// the words; the ring while typing in it.
class TkSearchBox extends StatefulWidget {
  const TkSearchBox({super.key, required this.controller, required this.hint, this.margin = const EdgeInsets.fromLTRB(20, 0, 20, 12), this.fill, this.onChanged, this.label});
  final TextEditingController controller;

  /// The words typed (not those set by the screen).
  final ValueChanged<String>? onChanged;

  /// What a screen reader calls the box, when not its hint.
  final String? label;

  /// Kept for old callers and draws nothing: every field is the soft fill
  /// (`tkFieldBox`), as the Chats search box.
  final Color? fill;
  final String hint;
  final EdgeInsets margin;

  @override
  State<TkSearchBox> createState() => _TkSearchBoxState();
}

class _TkSearchBoxState extends State<TkSearchBox> {
  final _focus = FocusNode();

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: widget.margin,
      child: TapField(
        child: Semantics(
          label: widget.label ?? widget.hint,
          child: Container(
            // Calm: WhatsApp's grey pill, 44 px, as every field (tkFieldBox).
            constraints: BoxConstraints(minHeight: TkOpen.on(context) ? 48 : 44),
            padding: const EdgeInsets.symmetric(horizontal: 16),
            decoration: tkFieldBox(context, radius: 999),
            child: Row(
              children: [
                TkIcon('search', size: 19, color: t.muted),
                const SizedBox(width: 10),
                Expanded(
                  child: Material(
                    type: MaterialType.transparency,
                    child: ValueListenableBuilder(
                      valueListenable: widget.controller,
                      builder: (context, typed, _) => TextField(
                      controller: widget.controller,
                      focusNode: _focus,
                      onChanged: widget.onChanged,
                      textInputAction: TextInputAction.search,
                      cursorColor: t.text,
                      showCursor: !TkField.debugHideCaret,
                      style: tkText(size: 15, color: t.text),
                      // The box is named once, by its Semantics label: the
                      // placeholder is only seen.
                      decoration: InputDecoration(
                        isCollapsed: true,
                        border: InputBorder.none,
                        // Gone once something is typed: a hint of two lines
                        // (large text) would keep the box as tall.
                        hint: typed.text.isNotEmpty ? null : ExcludeSemantics(child: Text(widget.hint, style: tkFieldHint(context, tkText(size: 15)))),
                      ),
                    ),
                    ),
                  ),
                ),
                // The open look: what was typed taken away again.
                if (TkOpen.on(context))
                  ValueListenableBuilder(
                    valueListenable: widget.controller,
                    builder: (context, v, _) => v.text.isEmpty
                        ? const SizedBox.shrink()
                        : TapArea(
                            child: Semantics(
                              button: true,
                              label: 'Clear the search',
                              excludeSemantics: true,
                              onTap: _clear,
                              child: GestureDetector(
                                behavior: HitTestBehavior.opaque,
                                onTap: _clear,
                                child: Padding(padding: const EdgeInsets.only(left: 10), child: TkIcon('b-x', size: 18, stroke: 2, color: t.muted)),
                              ),
                            ),
                          ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  void _clear() {
    widget.controller.clear();
    widget.onChanged?.call('');
  }
}

/// kit.css `.tk-chips`: All, then each chip ("Low stock · 3"); the one on
/// in pine with white words. Sliding sideways when they are more than the
/// width.
class TkChipRow extends StatelessWidget {
  const TkChipRow({
    super.key,
    required this.chips,
    required this.on,
    required this.onPick,
    this.padding = const EdgeInsets.fromLTRB(20, 0, 20, 10),
    this.all = true,
    this.label = 'Show',
  });

  /// All first (a filter); without, chips that each put a word in.
  final bool all;

  /// The group's name for a screen reader.
  final String label;

  /// The chips after All: their words and tags.
  final List<({String label, String tag})> chips;

  /// The tag on, null for All.
  final String? on;
  final ValueChanged<String?> onPick;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final items = <(String, String?)>[if (all) ('All', null), for (final c in chips) (c.label, c.tag)];
    // Calm: pills apart, the chosen one tinted green (docs/spec/mobile-app-look.md).
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: SingleChildScrollView(
        scrollDirection: Axis.horizontal,
        padding: padding,
        child: Row(
          children: [
            for (var i = 0; i < items.length; i++) ...[
              if (i > 0) const SizedBox(width: 8),
              _Chip(label: items[i].$1, on: on == items[i].$2, onTap: () => onPick(items[i].$2 == on ? null : items[i].$2)),
            ],
          ],
        ),
      ),
    );
  }
}

class _Chip extends StatelessWidget {
  const _Chip({required this.label, required this.on, required this.onTap});
  final String label;
  final bool on;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final (bg, ink) = on ? (look.chipOn, look.chipOnInk) : (look.soft, look.icon);
    return TapArea(
      child: Semantics(
        button: true,
        toggled: on,
        label: label,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: onTap,
          child: Container(
            constraints: const BoxConstraints(minHeight: 34),
            padding: const EdgeInsets.symmetric(horizontal: 14),
            alignment: Alignment.center,
            decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
            child: Text(label, maxLines: 1, style: tkText(size: 14, weight: 500, color: ink)),
          ),
        ),
      ),
    );
  }
}

/// kit.css `.tk-pill`: a state in a word, on its tone's ground.
class TkPill extends StatelessWidget {
  const TkPill(this.text, {super.key, this.tone = CardTone.plain, this.small = false});
  final String text;
  final CardTone tone;

  /// `.tk-tile-badge .tk-pill { font-size: 11px; padding: 2px 7px }`.
  final bool small;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final (bg, ink) = switch (tone) {
      CardTone.lime => (t.brandDark, t.brandDarkText),
      CardTone.warn => (t.tkWarnBg, t.tkWarnInk),
      CardTone.danger => (t.tkDangerBg, t.tkDangerInk),
      CardTone.plain => (t.tkSoft, t.text),
      CardTone.blue => (TkLook.of(context).blue.withValues(alpha: 0.16), TkLook.of(context).blueInk),
    };
    return Container(
      padding: small ? const EdgeInsets.symmetric(horizontal: 7, vertical: 2) : const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
      child: Text(text, maxLines: 1, style: tkText(size: small ? 11 : 12, weight: 700, color: ink)),
    );
  }
}

/// kit.css `[data-tone]`: a tone's ground and ink.
(Color, Color) tkTone(TkTokens t, String tone) => switch (tone) {
  'pine' => (t.tonePineBg, t.tonePineInk),
  'lime' => (t.toneLimeBg, t.toneLimeInk),
  'peach' => (t.tonePeachBg, t.tonePeachInk),
  'yellow' => (t.toneYellowBg, t.toneYellowInk),
  'green' => (t.toneGreenBg, t.toneGreenInk),
  'lavender' => (t.toneLavenderBg, t.toneLavenderInk),
  'blue' => (t.toneBlueBg, t.toneBlueInk),
  _ => (t.toneSandBg, t.toneSandInk),
};

/// kit.css `.tk-row`: a 52 px tile (letters in their name's tone, or an
/// icon on the lime tint), the name and its line, a pill at the end.
class TkRow extends StatelessWidget {
  const TkRow({super.key, required this.name, required this.sub, this.letters, this.icon, this.pill, this.onTap, this.trailing, this.tone});
  final String name;
  final String sub;

  /// The icon tile's tone: amber for what waits on someone, red for a
  /// refund due (the web's `.list-icon.warn`, `.danger`); else lime.
  final CardTone? tone;

  /// The tile's letters, in [name]'s tone; or [icon] on the lime tint.
  final String? letters;
  final String? icon;
  final Widget? pill;
  final Widget? trailing;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    if (!TkAppLook.on(context)) return _web(context);
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = switch (tone) {
      CardTone.warn => (t.tintWarn, t.tintWarnText),
      CardTone.danger => (t.tkDangerBg, t.tkDangerInk),
      _ => icon != null ? (t.tkLimeSoft, dark ? t.brandDark : t.brand) : tkTone(t, toneOf(name)),
    };
    // One node: its name, line and pill read together, as the row they are.
    return MergeSemantics(
      child: Semantics(
      button: onTap != null,
      child: TkPress(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 9, horizontal: 4),
          child: Row(
            children: [
              ExcludeSemantics(
                child: Container(
                  width: 44,
                  height: 44,
                  decoration: BoxDecoration(color: bg, shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: icon != null
                      ? TkIcon(icon!, size: 21, color: ink)
                      : Text(_short(letters ?? ''), maxLines: 1, textScaler: TextScaler.noScaling, style: tkText(size: 15, weight: 800, color: ink)),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(name, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 15.5, weight: 600, color: t.text)),
                    if (sub.isNotEmpty) Text(sub, maxLines: 3, overflow: TextOverflow.ellipsis, style: tkText(size: 13.5, color: t.muted)),
                  ],
                ),
              ),
              if (pill != null) ...[const SizedBox(width: 10), pill!],
              if (trailing != null) ...[const SizedBox(width: 10), trailing!],
              if (onTap != null && pill == null && trailing == null) ...[
                const SizedBox(width: 4),
                ExcludeSemantics(child: TkIcon('chevron', size: 18, color: t.muted)),
              ],
            ],
          ),
        ),
      ),
    ),
    );
  }

  /// The web's look, kept in the chat (its sheets match the web's).
  Widget _web(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final (bg, ink) = switch (tone) {
      CardTone.warn => (t.tintWarn, t.tintWarnText),
      CardTone.danger => (t.tkDangerBg, t.tkDangerInk),
      _ => icon != null ? (t.tkLimeSoft, dark ? t.brandDark : t.brand) : tkTone(t, toneOf(name)),
    };
    // One node: its name, line and pill read together, as the row they are.
    return MergeSemantics(
      child: Semantics(
      button: onTap != null,
      child: TkPress(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 8),
          child: Row(
            children: [
              ExcludeSemantics(
                child: Container(
                  width: 52,
                  height: 52,
                  decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(14)),
                  alignment: Alignment.center,
                  child: icon != null ? TkIcon(icon!, size: 24, color: ink) : Text(letters ?? '', style: tkText(size: 16, weight: 800, color: ink)),
                ),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(name, style: tkText(size: 16, weight: 600, color: t.text)),
                    if (sub.isNotEmpty) Text(sub, style: tkText(size: 14, color: t.muted)),
                  ],
                ),
              ),
              if (pill != null) ...[const SizedBox(width: 14), pill!],
              if (trailing != null) ...[const SizedBox(width: 14), trailing!],
            ],
          ),
        ),
      ),
    ),
    );
  }
}

/// kit.tsx KitEmpty: the icon on the lime tint, a title, a line, and a
/// button when there is one.
class TkEmpty extends StatelessWidget {
  List<InlineSpan> _words(BuildContext context) {
    final i = at.isEmpty ? -1 : line!.indexOf(at);
    if (i < 0) return [TextSpan(text: line)];
    return [TextSpan(text: line!.substring(0, i)), TextSpan(text: at, style: tkStandOut(TkLook.of(context).accent)), TextSpan(text: line!.substring(i + at.length))];
  }

  const TkEmpty({super.key, this.icon = 'info', required this.title, this.line, this.action, this.calm = false, this.mark, this.ring = false, this.at = '', this.amber = false, this.red = false});
  final String icon;

  /// The open look: words of [line] in the accent (the @name it is about).
  final String at;

  /// The open look: a large line icon over the words (a tick: all is done).
  final String? mark;

  /// The open look: [mark] on a pale green round (a list with nothing in it).
  final bool ring;

  /// With [ring]: amber, for what could not be read.
  final bool amber;

  /// With [ring]: red, for what was stopped.
  final bool red;

  /// A grey round with a grey icon, as the calm look's rows (Chats with
  /// nothing yet), not the green square.
  final bool calm;
  final String title;
  final String? line;
  final Widget? action;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // The open look: its words alone, in the middle of their room.
    if (TkOpen.on(context)) {
      return Padding(
        padding: const EdgeInsets.fromLTRB(24, 52, 24, 40),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (mark != null && ring) Padding(padding: const EdgeInsets.only(bottom: 16), child: TkMark(mark!, duo: true, ink: red ? TkLook.of(context).redInk : amber ? TkLook.of(context).orangeInk : TkLook.of(context).accent, ground: red ? TkLook.of(context).red.withValues(alpha: 0.14) : amber ? tkAmberGround(context) : tkMarkGround(context))) else if (mark != null) Padding(padding: const EdgeInsets.only(bottom: 16), child: ExcludeSemantics(child: TkIcon(mark!, size: 50, stroke: 1.6, duo: true, color: TkLook.of(context).accent))),
            Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 24, color: t.text)),
            if (line != null) ...[const SizedBox(height: 7), Text.rich(TextSpan(children: _words(context)), textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: t.muted))],
            if (action != null) ...[const SizedBox(height: 16), action!],
          ],
        ),
      );
    }
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 28, horizontal: 16),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          // styles.css `.empty-icon { animation: pop 0.4s }`.
          TkIn.pop(
            child: ExcludeSemantics(
              child: Container(
                width: 52,
                height: 52,
                margin: const EdgeInsets.only(bottom: 4),
                decoration: calm ? BoxDecoration(color: TkLook.of(context).soft, shape: BoxShape.circle) : BoxDecoration(color: t.tkLimeSoft, borderRadius: BorderRadius.circular(16)),
                alignment: Alignment.center,
                child: TkIcon(icon, size: 24, color: calm ? TkLook.of(context).icon : (dark ? t.brandDark : t.brand)),
              ),
            ),
          ),
          const SizedBox(height: 6),
          Text(title, textAlign: TextAlign.center, style: tkText(size: 16, weight: 700, color: t.text)),
          if (line != null) ...[
            const SizedBox(height: 6),
            ConstrainedBox(
              // `max-width: 32ch`
              constraints: const BoxConstraints(maxWidth: 32 * 8.0),
              child: Text(line!, textAlign: TextAlign.center, style: tkText(size: 14, color: t.muted)),
            ),
          ],
          if (action != null) ...[const SizedBox(height: 14), action!],
        ],
      ),
    );
  }
}

/// kit.tsx KitLoading: rows shimmering while a list loads.
class TkLoading extends StatefulWidget {
  const TkLoading({super.key, this.rows = 3, this.label = 'Loading…'});
  final int rows;
  final String label;

  @override
  State<TkLoading> createState() => _TkLoadingState();
}

class _TkLoadingState extends State<TkLoading> with SingleTickerProviderStateMixin {
  // `animation: shimmer 1.4s ease-in-out infinite`
  late final _a = AnimationController(vsync: this, duration: const Duration(milliseconds: 1400));

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    if (still) {
      _a.stop();
    } else if (!_a.isAnimating) {
      _a.repeat();
    }
  }

  @override
  void dispose() {
    _a.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    Widget bar(double radius, {double? width, double height = 12}) => AnimatedBuilder(
      animation: _a,
      builder: (context, _) => _Shimmer(at: Curves.easeInOut.transform(_a.value), radius: radius, width: width, height: height),
    );
    return Semantics(
      label: widget.label,
      liveRegion: true,
      child: ExcludeSemantics(
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 12, horizontal: 8),
          child: Column(
            children: [
              for (var i = 0; i < widget.rows; i++) ...[
                if (i > 0) const SizedBox(height: 14),
                Row(
                  children: [
                    bar(14, width: 52, height: 52),
                    const SizedBox(width: 14),
                    Expanded(
                      child: LayoutBuilder(
                        builder: (context, c) => Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [bar(999), const SizedBox(height: 8), bar(999, width: c.maxWidth * 0.6)],
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

/// motion.css `.tk-shimmer`: a band of the lighter ground sliding across.
class _Shimmer extends StatelessWidget {
  const _Shimmer({required this.at, required this.radius, this.width, required this.height});
  final double at;
  final double radius;
  final double? width;
  final double height;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // `linear-gradient(90deg, code-bg 25%, panel-2 50%, code-bg 75%) 200% wide`,
    // its position from 200% to -200%.
    final shift = 2 - 4 * at;
    return Container(
      width: width ?? double.infinity,
      height: height,
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(radius),
        gradient: LinearGradient(
          begin: Alignment(-1 + shift, 0),
          end: Alignment(3 + shift, 0),
          colors: [t.codeBg, t.codeBg, t.panel2, t.codeBg, t.codeBg],
          stops: const [0, 0.25 / 2, 0.5 / 2, 0.75 / 2, 1],
        ),
      ),
    );
  }
}

/// chat.css `.tk-sheet-more`: the line under a list to the rest
/// ("Open stock ›"), muted, centred.
class TkSheetMore extends StatelessWidget {
  const TkSheetMore({super.key, required this.label, required this.onTap});
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Center(
      child: Padding(
        padding: const EdgeInsets.only(top: 14, bottom: 4),
        child: TapArea(
          child: Semantics(
            button: true,
            label: label,
            onTap: onTap,
            excludeSemantics: true,
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: onTap,
              child: ConstrainedBox(
                constraints: const BoxConstraints(minHeight: 40),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(label, style: tkText(size: 14, weight: 600, color: t.muted)),
                    const SizedBox(width: 4),
                    TkIcon('chevron', size: 16, color: t.muted),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// kit.css `.tk-btn.soft`: a 44 px pill of the soft ground, pine words
/// (lime in the dark theme); `.tk-btn.primary` filled in pine.
class TkSoftButton extends StatelessWidget {
  const TkSoftButton({super.key, required this.label, this.onTap, this.primary = false, this.icon, this.semanticsLabel});
  final String label;

  /// What a screen reader says, when more than its words (`sr-only`).
  final String? semanticsLabel;
  final VoidCallback? onTap;
  final bool primary;
  final String? icon;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // The open look: an action in words; the one to do first, filled.
    if (TkOpen.on(context)) {
      return primary
          ? TkSmallButton(label: label, semantics: semanticsLabel, primary: true, roomy: true, onPressed: onTap)
          : TkInWords(label: label, semantics: semanticsLabel, size: 15, onTap: onTap);
    }
    // `.tk-btn.soft`: pine words; the text's colour in the dark theme.
    final ink = primary ? const Color(0xFFFFFFFF) : (dark ? t.text : t.brand);
    return TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: semanticsLabel ?? label,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: onTap,
          child: Container(
            constraints: const BoxConstraints(minHeight: 44),
            padding: const EdgeInsets.symmetric(horizontal: 18),
            decoration: BoxDecoration(color: primary ? t.brand : t.tkSoft, borderRadius: BorderRadius.circular(999)),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (icon != null) ...[TkIcon(icon!, size: 18, color: ink), const SizedBox(width: 8)],
                Flexible(child: Text(label, style: tkText(size: 15, weight: 700, color: ink))),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A tile's letters: as given when short, else the name's initials.
String _short(String letters) {
  if (letters.length <= 2) return letters.toUpperCase();
  final words = letters.split(RegExp(r'[\s·()/]+')).where((w) => w.isNotEmpty && RegExp(r'[A-Za-z0-9]').hasMatch(w[0])).toList();
  if (words.isEmpty) return '';
  if (words.length == 1) return words.first.substring(0, words.first.length < 2 ? words.first.length : 2).toUpperCase();
  return (words[0][0] + words[1][0]).toUpperCase();
}

/// One row of a list drawn as one card: the card's colour, its corners
/// rounded at the first and last, a hairline after the leading [inset]
/// between rows (a long list built row by row).
class TkCardSlice extends StatelessWidget {
  const TkCardSlice({super.key, required this.first, required this.last, required this.child, this.inset = 64});
  final bool first;
  final bool last;
  final double inset;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    const r = Radius.circular(20);
    return Container(
      clipBehavior: Clip.antiAlias,
      decoration: BoxDecoration(
        color: look.card,
        borderRadius: BorderRadius.only(topLeft: first ? r : Radius.zero, topRight: first ? r : Radius.zero, bottomLeft: last ? r : Radius.zero, bottomRight: last ? r : Radius.zero),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!first) Container(height: 1, margin: EdgeInsets.only(left: inset), color: look.line),
          child,
        ],
      ),
    );
  }
}
