// The web's parts, drawn the same (web/src/styles.css: button, input,
// label.field, .hint, a). Never Material's: no ripple, no Material shadows.

import 'package:flutter/material.dart' show TextField, InputDecoration, Material, MaterialType;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'icon.dart';
import 'open.dart' show TkOpen, tkOpenEdge;
import 'motion.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'boxes.dart';
import 'tap_area.dart';

/// A press, as the web's `button:active { transform: scale(0.98) }` with its
/// 80 ms transition: the thing gives a little while held.
/// Inside a page away from the chat: the kit draws itself in the app's
/// own look (mobile.dart). Without it, the web's, as the chat keeps.
class TkAppLook extends InheritedWidget {
  const TkAppLook({super.key, required super.child});

  static bool on(BuildContext context) => context.dependOnInheritedWidgetOfExactType<TkAppLook>() != null;

  @override
  bool updateShouldNotify(TkAppLook old) => false;
}

/// Under it is a slip of paper: its fields' words and lines are nearer each
/// other, and an amount's ₦ is in the figure's own colour (a tool's form).
class TkOnPaper extends InheritedWidget {
  const TkOnPaper({super.key, required super.child});

  static bool of(BuildContext context) => context.dependOnInheritedWidgetOfExactType<TkOnPaper>() != null;

  @override
  bool updateShouldNotify(TkOnPaper old) => false;
}

class TkPress extends StatefulWidget {
  const TkPress({super.key, required this.child, this.onTap, this.scale = Tk.pressScale, this.said = true});

  final Widget child;
  final VoidCallback? onTap;
  final double scale;

  /// Heard by a screen reader; false where a part inside it says the same.
  final bool said;

  @override
  State<TkPress> createState() => _TkPressState();
}

class _TkPressState extends State<TkPress> {
  bool _down = false;

  void _set(bool v) {
    if (widget.onTap == null || _down == v) return;
    setState(() => _down = v);
  }

  @override
  Widget build(BuildContext context) {
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      excludeFromSemantics: !widget.said,
      onTapDown: (_) => _set(true),
      onTapUp: (_) => _set(false),
      onTapCancel: () => _set(false),
      onTap: widget.onTap,
      child: AnimatedScale(
        // motion.css: `transform: scale(var(--press-scale))` over
        // var(--t-press), var(--ease-out).
        scale: _down && !still ? widget.scale : 1,
        duration: still ? Duration.zero : Tk.tPress,
        curve: Tk.easeOut,
        child: widget.child,
      ),
    );
  }
}

/// The web's `button`: pine (lime on dark) when [primary], else the panel
/// with a strong border. [minHeight] is 34 on the web, 44 on its sign-in card.
class TkButton extends StatelessWidget {
  const TkButton({
    super.key,
    required this.label,
    this.onPressed,
    this.primary = false,
    this.minHeight = 34,
    this.enabled = true,
  });

  final String label;
  final VoidCallback? onPressed;
  final bool primary;
  final double minHeight;

  /// `button:disabled`: faded to 45%, and nothing happens on a press.
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    // A primary button is a page's Save: it waits while a box on the page
    // is over its limit, and finishes a box's listening first (boxes.dart).
    if (!primary || !enabled || onPressed == null) return _draw(context, onPressed, enabled);
    final boxes = TkBoxes.of(context);
    return ListenableBuilder(
      listenable: boxes,
      builder: (context, _) {
        final go = boxes.honour(onPressed);
        return _draw(context, go, go != null);
      },
    );
  }

  Widget _draw(BuildContext context, VoidCallback? onPressed, bool enabled) {
    final t = TkTheme.tokens(context);
    final fg = primary ? t.primaryText : t.text;
    final box = Container(
      constraints: BoxConstraints(minHeight: minHeight),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: primary ? t.primary : t.panel,
        border: Border.all(color: primary ? t.primary : t.borderStrong),
        borderRadius: BorderRadius.circular(Tk.radiusSm),
        // `box-shadow: 0 1px 2px rgba(14, 15, 12, 0.12)` on primary; the
        // theme's --shadow on the rest (none in dark).
        boxShadow: primary
            ? const [BoxShadow(offset: Offset(0, 1), blurRadius: 0.87, color: Color(0x1F0E0F0C))]
            : t.shadow,
      ),
      child: Text(
        label,
        textAlign: TextAlign.center,
        style: tkText(size: 13.5, weight: 500, lineHeight: 1.2, color: fg),
      ),
    );
    return TapArea(
      child: Semantics(
        button: true,
        enabled: enabled,
        child: Opacity(
          opacity: enabled ? 1 : 0.45,
          child: TkPress(onTap: enabled ? (onPressed ?? () {}) : null, child: box),
        ),
      ),
    );
  }
}

/// Every box typed in, drawn as the Chats search box (founder, 7 December
/// 2026; docs/spec/mobile-app-look.md, "Fields"): the look's soft fill, no
/// outline, no ring, and nothing that changes on focus but the caret. Each
/// field keeps its own height and corners; an error is red words under it,
/// never a red outline. A box chosen, not typed (a bank, a date), is drawn
/// the same.
BoxDecoration tkFieldBox(BuildContext context, {double radius = 14}) =>
    BoxDecoration(color: TkLook.of(context).soft, borderRadius: BorderRadius.circular(radius));

/// The open look's field: what is typed or chosen on a line of the page,
/// the line in the page's own mark while it is typed in ([on]), red when
/// it is wrong.
BoxDecoration tkFieldLine(BuildContext context, {bool on = false, Color? ink}) {
  final look = TkLook.of(context);
  final paper = TkOnPaper.of(context);
  return BoxDecoration(border: Border(bottom: BorderSide(color: ink ?? (on ? look.on : (paper ? TkTheme.tokens(context).muted.withValues(alpha: 0.42) : look.line)), width: on || ink != null ? 2 : (paper ? 1 : 1.5))));
}

/// A field's hint: its own words' size and line, in the Chats search box's
/// muted grey at the regular weight, so it never reads as something typed.
TextStyle tkFieldHint(BuildContext context, TextStyle style) => style.copyWith(
  color: TkTheme.tokens(context).muted,
  fontWeight: FontWeight.w400,
  fontVariations: const <FontVariation>[FontVariation('wght', 400)],
);

/// The web's `label.field`: its words above a field, the box drawn as every
/// field is (`tkFieldBox`).
class TkField extends StatefulWidget {
  /// Tests that compare screens hide the blinking caret, as the browser's
  /// screenshots do.
  static bool debugHideCaret = false;

  const TkField({
    super.key,
    required this.label,
    this.controller,
    this.autofocus = false,
    this.obscure = false,
    this.keyboard,
    this.autofill,
    this.minHeight = 36,
    this.onSubmitted,
    this.onChanged,
    this.digits,
    this.hint,
  });

  final String label;
  final TextEditingController? controller;
  final bool autofocus;
  final bool obscure;
  final TextInputType? keyboard;
  final Iterable<String>? autofill;
  final double minHeight;
  final ValueChanged<String>? onSubmitted;
  final ValueChanged<String>? onChanged;

  /// Only digits, at most this many (a code).
  final int? digits;

  /// The web's `placeholder`: shown muted while the box is empty.
  final String? hint;

  @override
  State<TkField> createState() => _TkFieldState();
}

class _TkFieldState extends State<TkField> {
  final _focus = FocusNode();

  /// A password shown in clear (the eye pressed). Never kept: hidden again
  /// each time the screen opens.
  bool _shown = false;

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // In the app's own look: the words small and muted over the box, its
    // corners rounder. In the open look what is typed is on a line of the
    // page, as TkTextBox's.
    final own = TkAppLook.on(context);
    final open = TkOpen.on(context);
    final typed = open ? tkText(size: 19, weight: 550, lineHeight: 1.4, color: t.text) : tkText(size: own ? 15 : 14, color: t.text);
    final field = Material(
      type: MaterialType.transparency,
      child: TextField(
        controller: widget.controller,
        focusNode: _focus,
        autofocus: widget.autofocus,
        obscureText: widget.obscure && !_shown,
        keyboardType: widget.keyboard,
        autofillHints: widget.autofill,
        onSubmitted: widget.onSubmitted,
        onChanged: widget.onChanged,
        cursorColor: open ? TkLook.of(context).on : t.text,
        showCursor: !TkField.debugHideCaret,
        style: typed,
        decoration: InputDecoration.collapsed(hintText: widget.hint, hintStyle: tkFieldHint(context, open ? tkText(size: 17, lineHeight: 1.4) : tkText(size: own ? 15 : 14))),
        inputFormatters: widget.digits == null
            ? const <TextInputFormatter>[]
            : [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(widget.digits)],
      ),
    );
    final row = Row(children: [
      Expanded(child: field),
      if (widget.obscure) TkSecretEye(shown: _shown, onTap: () => setState(() => _shown = !_shown)),
    ]);
    if (open) {
      return TapField(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.label, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
            ListenableBuilder(
              listenable: _focus,
              builder: (context, child) => Container(
                constraints: const BoxConstraints(minHeight: 48),
                padding: EdgeInsets.fromLTRB(0, 6, 0, _focus.hasFocus ? 10.5 : 11),
                alignment: Alignment.centerLeft,
                decoration: tkFieldLine(context, on: _focus.hasFocus),
                child: child,
              ),
              child: row,
            ),
          ],
        ),
      );
    }
    // The words and the field are one to a screen reader and a finger.
    return TapField(child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 6),
          child: Text(widget.label, style: own ? tkText(size: 12.5, weight: 600, color: t.muted) : tkText(size: 13, weight: 500, color: t.text)),
        ),
        Container(
          constraints: BoxConstraints(minHeight: widget.minHeight),
          padding: EdgeInsets.only(left: 12, right: widget.obscure ? 4 : 12),
          alignment: Alignment.centerLeft,
          decoration: tkFieldBox(context, radius: own ? 12 : Tk.radiusSm),
          child: row,
        ),
      ],
    ));
  }
}

/// The eye at the end of a password box (`TkField(obscure:)`, a secret
/// `TkTextBox`): grey, pressed to show what was typed in clear (then the eye
/// with a line through it), pressed again to hide it. The words, the caret
/// and the autofill stay as they are.
class TkSecretEye extends StatelessWidget {
  const TkSecretEye({super.key, required this.shown, required this.onTap, this.what = 'password'});

  final bool shown;
  final VoidCallback onTap;

  /// What is hidden, for a screen reader: "Show password", "Show key".
  final String what;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        toggled: shown,
        label: shown ? 'Hide $what' : 'Show $what',
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          key: const ValueKey('secret-eye'),
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.all(8),
            child: TkIcon(shown ? 'b-eye-off' : 'b-eye', size: 20, color: t.muted),
          ),
        ),
      ),
    );
  }
}

/// The web's `.hint`: muted, 13 px.
TextStyle tkHint(TkTokens t) => tkText(size: 13, color: t.muted);

/// A link in words (`a`, underlined on the sign-in card), with the web's
/// 4 px above and below so it is easy to press.
class TkLink extends StatelessWidget {
  const TkLink({super.key, required this.label, this.onTap, this.bold = false});

  final String label;
  final VoidCallback? onTap;

  /// As drawn in the app's own sheets: bold pine words, no line under them.
  final bool bold;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        link: true,
        enabled: onTap != null,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.symmetric(vertical: 4),
            child: Text(
              label,
              style: bold
                  ? tkText(size: 14, weight: 700, color: TkTheme.of(context).mode == TkMode.dark ? t.brandDark : t.brand)
                  : tkText(size: 13, color: t.accent, decoration: TextDecoration.underline),
            ),
          ),
        ),
      ),
    );
  }
}

/// A row's or a section's action in words (calm, docs/spec/mobile-app-look.md,
/// "Simple pages"): green, no box, 48 px to press. A page has one filled
/// button (`TkCta`); its other actions are these (Say, Order them, Count
/// the shelf).
class TkTextButton extends StatelessWidget {
  const TkTextButton({super.key, required this.label, this.semantics, this.onTap, this.danger = false, this.quiet = false, this.lines = 1, this.align = TextAlign.center, this.icon});

  /// A small line icon before the words (Filter).
  final String? icon;

  /// Grey words: an answer that is not the way forward (a form's Can't).
  final bool quiet;

  /// Red words, for what removes or ends something (Remove, Unlink).
  final bool danger;

  /// How many lines the words may wrap to at large text (one: a button
  /// beside others; more for one alone on its line, never cut).
  final int lines;

  /// How wrapped words line up: centred, or at the start for a button at
  /// the start of its line.
  final TextAlign align;
  final String label;
  final String? semantics;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final ink = danger ? t.danger : (quiet ? t.text : TkLook.of(context).accent);
    return TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: semantics ?? label,
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 48, minWidth: 48),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 6),
              child: Center(
                widthFactor: 1,
                child: () {
                  final words = Text(label, maxLines: lines, textAlign: align, style: tkText(size: 15, weight: 600, color: onTap == null ? t.muted : ink));
                  if (icon == null) return words;
                  return Row(mainAxisSize: MainAxisSize.min, children: [TkIcon(icon!, size: 18, stroke: 2, color: onTap == null ? t.muted : ink), const SizedBox(width: 6), Flexible(child: words)]);
                }(),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Up and down at a row's end, to put a list in order (Places' Reorder):
/// two grey line arrows of 48 px each, the one that cannot move off

/// Add one of a thing to a list (New order's products): a round with a
/// green + and a green ring, 48 px to press, said "Add Eggs". Off, faint.
class TkAddRound extends StatelessWidget {
  const TkAddRound({super.key, required this.semantics, this.onPressed});
  final String semantics;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final open = TkOpen.on(context);
    final ink = onPressed == null ? look.line : look.accent;
    return TapArea(child: Semantics(
      button: true,
      container: true,
      enabled: onPressed != null,
      label: semantics,
      excludeSemantics: true,
      onTap: onPressed,
      child: TkPress(
        onTap: onPressed,
        scale: 0.92,
        child: SizedBox(
          width: open ? 44 : 48,
          height: 48,
          child: Align(
            alignment: open ? Alignment.centerRight : Alignment.center,
            child: Container(
              // As wide as a stepper's + in the open look, under it.
              width: open ? 40 : 34,
              height: open ? 40 : 34,
              decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: ink, width: 1.5)),
              child: Center(child: TkIcon('b-plus', size: open ? 20 : 18, color: ink)),
            ),
          ),
        ),
      ),
    ));
  }
}

/// Up and down at a row's end, to put a list in order: the first cannot go
/// up nor the last down (faint), each said with [what] ("Move Lekki shop up").
/// In the open look each has a round of its own.
class TkUpDown extends StatelessWidget {
  const TkUpDown({super.key, required this.what, this.onUp, this.onDown});

  /// What moves, as said: "Lekki shop".
  final String what;
  final VoidCallback? onUp;
  final VoidCallback? onDown;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    Widget arrow(bool up, VoidCallback? onTap) => TapArea(
      child: Semantics(
        button: true,
        enabled: onTap != null,
        label: 'Move $what ${up ? 'up' : 'down'}',
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: SizedBox(
            width: 48,
            height: 48,
            child: Center(
              child: TkOpen.on(context)
                  ? Opacity(
                      opacity: onTap == null ? 0.35 : 1,
                      child: Container(
                        width: 44,
                        height: 44,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: tkOpenEdge(context), width: 1.5)),
                        child: RotatedBox(quarterTurns: up ? 3 : 1, child: TkIcon('chevron', size: 21, color: look.icon)),
                      ),
                    )
                  : RotatedBox(quarterTurns: up ? 0 : 2, child: TkIcon('b-up', size: 20, color: onTap == null ? look.line : t.muted)),
            ),
          ),
        ),
      ),
    );
    return Row(mainAxisSize: MainAxisSize.min, children: [arrow(true, onUp), arrow(false, onDown)]);
  }
}

/// The web's `ErrorBox` (`.error`): the server's words in the danger colour
/// on its faint tint, a thin border, 12 px above and below.
class TkErrorBox extends StatelessWidget {
  const TkErrorBox(this.message, {super.key});

  final String message;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // The open look: on the page itself, no box.
    if (TkOpen.on(context)) {
      final ink = TkLook.of(context).redInk;
      return TkIn.notice(
        child: Semantics(
          liveRegion: true,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 8),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ExcludeSemantics(child: SizedBox(width: 28, child: Center(child: TkIcon('b-alert', size: 24, stroke: 1.8, color: ink)))),
                const SizedBox(width: 16),
                Expanded(child: Text(message, style: tkText(size: 15.5, weight: 500, lineHeight: 1.42, color: ink))),
              ],
            ),
          ),
        ),
      );
    }
    // styles.css `.error { animation: rise-in 0.24s }`.
    return TkIn.notice(
      child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 12),
      child: Semantics(
        liveRegion: true,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
          decoration: BoxDecoration(
            color: cssMix(t.danger, t.panel, 0.06),
            border: Border.all(color: cssMix(t.danger, const Color(0x00000000), 0.25)),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Text(message, style: tkText(size: 14, color: cssMix(t.danger, t.text, 0.82))),
        ),
      ),
      ),
    );
  }
}

/// The web's `button.link`: a button that reads as a link (13.5 px,
/// weight 500, the accent colour, underlined), 40 px tall to press, with the
/// button's faint shadow and nothing else.
class TkLinkButton extends StatelessWidget {
  const TkLinkButton({super.key, required this.label, this.onPressed});

  final String label;
  final VoidCallback? onPressed;

  @override
  Widget build(BuildContext context) {
    if (!TkAppLook.on(context)) return _web(context);
    final t = TkTheme.tokens(context);
    return TapArea(child: Semantics(
      button: true,
      child: TkPress(
        onTap: onPressed ?? () {},
        child: Container(
          constraints: const BoxConstraints(minHeight: 40),
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Align(
            widthFactor: 1,
            heightFactor: 1,
            child: Text(label, style: tkText(size: 14, weight: 600, lineHeight: 1.2, color: TkTheme.of(context).mode == TkMode.dark ? t.brandDark : t.brand)),
          ),
        ),
      ),
    ));
  }

  /// The web's look, kept in the chat (its sheets match the web's).
  Widget _web(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(child: Semantics(
      button: true,
      child: TkPress(
        onTap: onPressed ?? () {},
        child: Container(
          constraints: const BoxConstraints(minHeight: 40),
          alignment: Alignment.center,
          decoration: BoxDecoration(borderRadius: BorderRadius.circular(Tk.radiusSm), boxShadow: outsideOnly(t.shadow)),
          child: Text(label, style: tkText(size: 13.5, weight: 500, lineHeight: 1.2, color: t.accent, decoration: TextDecoration.underline)),
        ),
      ),
    ));
  }
}

/// A choice among several, as the web shows one: Chrome's own radio, tinted
/// with `accent-color: var(--primary)` (styles.css). Chrome adjusts the
/// accent for its controls (a darker pine's dot in light, a lighter lime in
/// dark), so these colours are measured from its drawing, 16 px across with
/// a 1 px ring and an 8 px dot; the parity test keeps them true.
class TkRadio extends StatelessWidget {
  const TkRadio({super.key, required this.checked});
  final bool checked;

  @override
  Widget build(BuildContext context) {
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return SizedBox(width: 16, height: 16, child: CustomPaint(painter: _RadioPainter(checked: checked, dark: dark)));
  }
}

class _RadioPainter extends CustomPainter {
  _RadioPainter({required this.checked, required this.dark});
  final bool checked;
  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    final c = size.center(Offset.zero);
    final fill = dark ? const Color(0xFF3B3B3B) : const Color(0xFFFFFFFF);
    final ring = checked
        ? (dark ? const Color(0xFFD8F29A) : const Color(0xFF0B1512))
        : (dark ? const Color(0xFF858585) : const Color(0xFF767676));
    canvas.drawCircle(c, 7.5, Paint()..color = fill);
    canvas.drawCircle(c, 7.5, Paint()
      ..color = ring
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1);
    if (checked) canvas.drawCircle(c, 4, Paint()..color = dark ? const Color(0xFFDBF69C) : const Color(0xFF030D0A));
  }

  @override
  bool shouldRepaint(_RadioPainter old) => old.checked != checked || old.dark != dark;
}

/// A yes-or-no, as Chrome draws a checkbox with the web's accent: 16 px, a
/// 1 px border and 2 px corners, filled with the accent and ticked when on.
class TkCheckbox extends StatelessWidget {
  const TkCheckbox({super.key, required this.checked, this.deep = false});
  final bool checked;

  /// Filled in the app's main colour, at a row's end in the open look.
  final bool deep;

  @override
  Widget build(BuildContext context) {
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // In the app's own look, as drawn: a rounded square, lime with a white
    // tick when on, a ring when off.
    if (TkAppLook.on(context)) {
      final t = TkTheme.tokens(context);
      return Container(
        width: 26,
        height: 26,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: checked ? (deep ? t.primary : const Color(0xFF7ED321)) : const Color(0x00000000),
          borderRadius: BorderRadius.circular(7),
          border: checked ? null : Border.all(color: t.muted, width: 1.8),
        ),
        child: checked ? TkIcon('b-check', size: 16, stroke: 2.6, color: deep ? t.primaryText : const Color(0xFFFFFFFF)) : null,
      );
    }
    return SizedBox(width: 16, height: 16, child: CustomPaint(painter: _CheckPainter(checked: checked, dark: dark)));
  }
}

class _CheckPainter extends CustomPainter {
  _CheckPainter({required this.checked, required this.dark});
  final bool checked;
  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    final r = RRect.fromRectAndRadius(const Rect.fromLTWH(0.5, 0.5, 15, 15), const Radius.circular(2));
    final accent = dark ? const Color(0xFFDBF69C) : const Color(0xFF030D0A);
    if (checked) {
      canvas.drawRRect(r, Paint()..color = accent);
      final tick = Path()
        ..moveTo(3.5, 8)
        ..lineTo(6.5, 11)
        ..lineTo(12.5, 5);
      canvas.drawPath(tick, Paint()
        ..color = dark ? const Color(0xFF151614) : const Color(0xFFFFFFFF)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round);
      return;
    }
    canvas.drawRRect(r, Paint()..color = dark ? const Color(0xFF3B3B3B) : const Color(0xFFFFFFFF));
    canvas.drawRRect(r, Paint()
      ..color = dark ? const Color(0xFF858585) : const Color(0xFF767676)
      ..style = PaintingStyle.stroke
      ..strokeWidth = 1);
  }

  @override
  bool shouldRepaint(_CheckPainter old) => old.checked != checked || old.dark != dark;
}

/// The web's `label.row` with a radio or checkbox in it: the box (with
/// Chrome's margins: 3 px above and right, 5 px left), 8 px, the words;
/// 16 px below. The whole row is pressed.
class TkChoiceRow extends StatelessWidget {
  const TkChoiceRow({super.key, required this.control, required this.label, required this.onTap, this.radio = true, this.checked});
  final Widget control;
  final Widget label;

  /// Null: shown, not to be changed (`disabled`), and said so.
  final VoidCallback? onTap;
  final bool radio;

  /// Whether it is the one chosen, said to a screen reader; by default
  /// what [control] (a [TkRadio] or [TkCheckbox]) shows.
  final bool? checked;

  @override
  Widget build(BuildContext context) {
    final c = control;
    final on = checked ?? (c is TkRadio ? c.checked : (c is TkCheckbox ? c.checked : null));
    // The open look: from the page's edge, its words beside the box's top.
    final open = TkOpen.on(context);
    return Padding(
      padding: EdgeInsets.only(bottom: open ? 14 : 16),
      child: TapArea(
        child: Semantics(
          inMutuallyExclusiveGroup: radio,
          checked: on,
          enabled: onTap != null,
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: onTap,
            child: Row(
              crossAxisAlignment: open ? CrossAxisAlignment.start : CrossAxisAlignment.center,
              children: [
                Padding(padding: open ? EdgeInsets.zero : const EdgeInsets.fromLTRB(5, 3, 3, 0), child: control),
                SizedBox(width: open ? 14 : 8),
                Expanded(child: open ? Padding(padding: const EdgeInsets.only(top: 2), child: label) : label),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// The web's `.badge`: a pill 22 px tall, its tone's dot, the words in the
/// tone mixed with the text, on the tone's faint tint.
class TkBadge extends StatelessWidget {
  const TkBadge(this.label, {super.key, required this.tone});
  final String label;
  final Color tone;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Container(
      height: 22,
      padding: const EdgeInsets.symmetric(horizontal: 9),
      decoration: BoxDecoration(color: cssMix(tone, t.panel, 0.11), borderRadius: BorderRadius.circular(999)),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(width: 6, height: 6, decoration: BoxDecoration(color: tone, shape: BoxShape.circle)),
          const SizedBox(width: 6),
          Text(label, style: tkText(size: 12, weight: 500, color: cssMix(tone, t.text, 0.82))),
        ],
      ),
    );
  }
}

/// The web's `button.small` in a list's row: a pill 36 px tall, 11.9 px words;
/// pine (lime on dark) when [primary], the danger colour's words when [danger].
class TkSmallButton extends StatelessWidget {
  const TkSmallButton({super.key, required this.label, this.onPressed, this.primary = false, this.danger = false, this.semantics, this.icon, this.badge = 0, this.raised = false, this.roomy = false});
  final String label;

  /// The open look: a row's own main action (Match, Confirm received), a
  /// little larger, as drawn.
  final bool roomy;

  /// A count after the words (how many filters are on), when more than 0
  /// (the app's own look only).
  final int badge;

  /// On the page's ground rather than in a card (Filters by the search):
  /// filled as a card, so it shows on the ground.
  final bool raised;

  /// An icon before the words (the app's own look only).
  final String? icon;

  /// What a screen reader hears, when more than the words (the web's
  /// `sr-only` name after them).
  final String? semantics;
  final VoidCallback? onPressed;
  final bool primary;
  final bool danger;

  @override
  Widget build(BuildContext context) {
    // A primary one is a Save: it waits on the page's boxes (boxes.dart).
    if (!primary || onPressed == null) return _drawn(context, onPressed);
    final boxes = TkBoxes.of(context);
    return ListenableBuilder(listenable: boxes, builder: (context, _) => _drawn(context, boxes.honour(onPressed)));
  }

  Widget _drawn(BuildContext context, VoidCallback? onPressed) {
    if (!TkAppLook.on(context)) return _web(context, onPressed);
    final t = TkTheme.tokens(context);
    return TapArea(child: Semantics(
      button: true,
      label: semantics,
      enabled: onPressed != null,
      onTap: onPressed,
      excludeSemantics: semantics != null,
      child: TkPress(
        onTap: onPressed ?? () {},
        child: Container(
          // 40 tall, and room above and below words on two lines (as drawn).
          constraints: BoxConstraints(minHeight: roomy ? 42 : 40),
          padding: EdgeInsets.symmetric(horizontal: roomy ? 20 : 14, vertical: 8),
          decoration: BoxDecoration(
            color: primary ? t.primary : (danger ? t.tkDangerBg : (raised ? t.panel : t.tkSoft)),
            borderRadius: BorderRadius.circular(999),
          ),
          // As wide as its words, not the row it is in.
          child: Align(
            widthFactor: 1,
            heightFactor: 1,
            child: () {
              final ink = primary ? t.primaryText : (danger ? t.tkDangerInk : t.text);
              final words = Text(label, textAlign: TextAlign.center, style: tkText(size: roomy ? 15 : 13.5, weight: roomy ? 650 : 600, lineHeight: 1.2, color: ink));
              if (icon == null && badge <= 0) return words;
              return Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  if (icon != null) ...[ExcludeSemantics(child: TkIcon(icon!, size: 16, stroke: 2.2, color: ink)), const SizedBox(width: 6)],
                  Flexible(child: words),
                  if (badge > 0) ...[
                    const SizedBox(width: 6),
                    // The count on the button's own pine (lime on dark).
                    Container(
                      constraints: const BoxConstraints(minWidth: 20, minHeight: 20),
                      padding: const EdgeInsets.symmetric(horizontal: 6),
                      decoration: BoxDecoration(color: primary ? t.primaryText : t.primary, borderRadius: BorderRadius.circular(999)),
                      alignment: Alignment.center,
                      child: Text('$badge', style: tkText(size: 12, weight: 800, lineHeight: 1.2, color: primary ? t.primary : t.primaryText)),
                    ),
                  ],
                ],
              );
            }(),
          ),
        ),
      ),
    ));
  }

  /// The web's look, kept in the chat (its sheets match the web's).
  Widget _web(BuildContext context, VoidCallback? onPressed) {
    final t = TkTheme.tokens(context);
    return TapArea(child: Semantics(
      button: true,
      label: semantics,
      enabled: onPressed != null,
      onTap: onPressed,
      excludeSemantics: semantics != null,
      child: TkPress(
        onTap: onPressed ?? () {},
        child: Container(
          constraints: const BoxConstraints(minHeight: 36),
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: primary ? t.primary : t.panel,
            border: Border.all(color: primary ? t.primary : t.borderStrong),
            borderRadius: BorderRadius.circular(999),
            boxShadow: primary ? const [BoxShadow(offset: Offset(0, 1), blurRadius: 0.87, color: Color(0x1F0E0F0C))] : t.shadow,
          ),
          child: Text(label, style: tkText(size: 11.9, weight: 500, lineHeight: 1.2, color: primary ? t.primaryText : (danger ? t.danger : t.text))),
        ),
      ),
    ));
  }
}
