// The chat tools' forms' parts (web/src/pages/ChatToolForms.tsx Stepper,
// Money, Switch, CategoryField; FormFrame.tsx; kit.css `.tk-form*`,
// `.tk-stepper`, `.tk-money`, `.tk-switch`): the scrolling body and its
// Save at the foot, − n +, a price in naira, a switch with its words, and
// a category with the ones already used as chips.

import 'dart:async';

import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError, Offline;
import 'boxes.dart' show TkBoxes, TkWaitingBox;
import 'kit.dart';
import 'open.dart';
import 'open_money.dart' show TkWordsFoot;
import 'icon.dart' show TkIcon;
import 'sheet.dart';
import 'tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';

/// toolforms.ts nairaKobo: naira as typed ("78,000"), in kobo; null when
/// it is not money.
int? nairaKobo(String text) {
  final t = text.replaceAll(RegExp(r'[₦,\s]'), '');
  if (!RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(t)) return null;
  return (double.parse(t) * 100).round();
}

/// toolforms.ts nairaText: kobo as typed naira ("78,000", "1,250.50").
String nairaText(int kobo) {
  final whole = (kobo ~/ 100).toString().replaceAllMapped(RegExp(r'\B(?=(\d{3})+(?!\d))'), (_) => ',');
  final frac = kobo % 100;
  return frac == 0 ? whole : '$whole.${frac.toString().padLeft(2, '0')}';
}

/// FormFrame.tsx Saver: saves, and answers its diary line (null: nothing
/// changed to tell).
typedef Saver = Future<String?> Function();

/// What went wrong, in words for a form: the server's, offline, the form's
/// own problem, or anything else.
String errorWords(Object e) => switch (e) {
  ApiError() => e.message,
  Offline() => 'You’re offline. Try again when you’re back online.',
  FormProblem() => e.words,
  _ => 'That did not go. Try again.',
};

/// FormFrame.tsx: the form's body, scrolling, and its foot: Save (or
/// Cancel | Save changes), or, for someone who may only look, the words
/// that say so. A failed save says why over the button.
class TkToolForm extends StatefulWidget {
  const TkToolForm({
    super.key,
    required this.children,
    required this.save,
    required this.onSaved,
    this.saveWords = 'Save',
    this.ready = true,
    this.canEdit = true,
    this.onCancel,
    this.under = false,
  });

  /// The open look: Cancel under Save, in a sheet of its own; else beside it,
  /// at the foot of a whole page.
  final bool under;
  final List<Widget> children;
  final Saver save;
  final void Function(String? line) onSaved;
  final String saveWords;
  final bool ready;
  final bool canEdit;
  final VoidCallback? onCancel;

  @override
  State<TkToolForm> createState() => _TkToolFormState();
}

class _TkToolFormState extends State<TkToolForm> {
  bool _busy = false;
  String? _error;

  Future<void> _submit() async {
    if (_busy || !widget.ready || !widget.canEdit) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final line = await widget.save();
      widget.onSaved(line);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final go = _busy || !widget.ready ? null : _submit;
    final words = _busy ? 'Saving…' : (widget.onCancel != null && !widget.under && widget.saveWords == 'Save' ? 'Save changes' : widget.saveWords);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Expanded(
          // `fieldset[disabled]`: shown, not to be changed.
          // A part that works by itself (TkFormLive) stays pressable.
          child: TkFormBody(
            children: [
              for (final c in widget.children) c is TkFormLive ? c : IgnorePointer(ignoring: !widget.canEdit, child: c),
              if (_error != null) TkErrorBox(_error!),
            ],
          ),
        ),
        TkSheetFoot(
          line: TkOpen.on(context) && widget.onCancel != null && !widget.under,
          child: !widget.canEdit
              ? Text(
                  'You can see this. Changing it needs someone who may edit it.',
                  textAlign: TextAlign.center,
                  style: tkText(size: 14, color: t.muted),
                )
              : widget.onCancel != null && TkOpen.on(context)
              ? widget.under
                    ? Column(
                        mainAxisSize: MainAxisSize.min,
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [TkCta(label: words, onTap: go), const SizedBox(height: 6), TkGhostButton(label: 'Cancel', onTap: widget.onCancel)],
                      )
                    : TkWordsFoot(label: 'Cancel', onTap: widget.onCancel, cta: TkCta(label: words, onTap: go))
              : widget.onCancel != null
              // `.tk-form-foot-two`: Cancel as wide as its words, Save the rest.
              ? Row(
                  children: [
                    TkFormButton(label: 'Cancel', onTap: widget.onCancel),
                    const SizedBox(width: 12),
                    Expanded(
                      child: TkCta(label: words, onTap: go),
                    ),
                  ],
                )
              : TkCta(label: words, onTap: go),
        ),
      ],
    );
  }
}

/// A part of a [TkToolForm] that saves by itself (how an item is sold,
/// We're out for today): pressable for whoever may use it, even where the
/// form is only to be seen.
class TkFormLive extends StatelessWidget {
  const TkFormLive({super.key, required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) => child;
}

/// A save that cannot go, said in the person's words (a check before
/// sending).
class FormProblem implements Exception {
  FormProblem(this.words);
  final String words;
}

/// `.tk-form-foot-two .tk-btn.soft`: 56 high, 22 each side, 16 px.
class TkFormButton extends StatelessWidget {
  const TkFormButton({super.key, required this.label, this.onTap});
  final String label;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return Semantics(
      button: true,
      enabled: onTap != null,
      label: label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 56),
          padding: const EdgeInsets.symmetric(horizontal: 22),
          alignment: Alignment.center,
          // As drawn: filled with the card (white; near black in the dark).
          decoration: BoxDecoration(color: dark ? const Color(0xFF1A1B1A) : const Color(0xFFFFFFFF), borderRadius: BorderRadius.circular(999)),
          child: Text(label, style: tkText(size: 15, weight: 700, color: t.text)),
        ),
      ),
    );
  }
}

/// `.tk-form-row`: words on the left (a title, a line under it), a
/// control on the right.
class TkFormRow extends StatelessWidget {
  const TkFormRow({super.key, required this.title, this.sub, required this.trailing});
  final String title;
  final String? sub;
  final Widget trailing;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    final row = Row(
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: open ? tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text) : tkText(size: 15, weight: 600, color: t.text)),
              if (sub != null) Text(sub!, style: open ? tkText(size: 14, lineHeight: 1.42, color: t.muted) : tkText(size: 13, color: t.muted)),
            ],
          ),
        ),
        SizedBox(width: open ? 16 : 12),
        trailing,
      ],
    );
    // The open look: a row of the page, as the others (a [TkSection]'s).
    return open ? Padding(padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 15), child: row) : row;
  }
}

/// ChatToolForms.tsx Switch: a form row whose control is the switch.
class TkSwitchRow extends StatelessWidget {
  const TkSwitchRow({super.key, required this.label, this.hint, required this.on, this.onChanged});
  final String label;
  final String? hint;
  final bool on;
  final ValueChanged<bool>? onChanged;

  @override
  Widget build(BuildContext context) => GestureDetector(
    // A finger on its words turns it too; a screen reader has the switch.
    behavior: HitTestBehavior.opaque,
    excludeFromSemantics: true,
    onTap: onChanged == null ? null : () => onChanged!(!on),
    child: TkFormRow(
      title: label,
      sub: hint,
      trailing: TkSwitch(label: label, on: on, onChanged: onChanged),
    ),
  );
}

/// ChatToolForms.tsx Stepper (`.tk-stepper`): − n + in a field's soft pill
/// (`tkFieldBox`), the number typed too; never under nought, nor over
/// [max] when one is given (the + then off). A box cleared is a number not
/// yet typed: nothing changes, and the number comes back when the box is
/// left empty.
class TkStepper extends StatefulWidget {
  const TkStepper({super.key, required this.label, required this.value, required this.onChanged, this.what, this.max, this.big = false, this.under, this.onCleared, this.mayBlank = false, this.blank = false});
  final String label;

  /// It may be left with no number at all (days present, not known):
  /// [blank] while it is, and [onCleared] told so.
  final bool mayBlank, blank;

  /// The open look: the one figure a sheet is about, large between its − and
  /// +, [under] it what it comes to ("2 fewer than now").
  final bool big;
  final Widget? under;

  /// What is counted, for the − and +'s words ("One more Eggs"); "One
  /// fewer" and "One more" alone when null.
  final String? what;
  final int value;
  final ValueChanged<int> onChanged;

  /// The most it goes to (what is left of a thing); none when null.
  final int? max;

  /// Told true when its box is emptied and false once a number is in it
  /// again, for a save that must not take the number it keeps as the answer
  /// (how many came).
  final ValueChanged<bool>? onCleared;

  @override
  State<TkStepper> createState() => _TkStepperState();
}

/// A stepper is one of its page's boxes (kit/boxes.dart): its box emptied
/// and still being typed in, the page's Save first puts the number it keeps
/// back in the box, so what is saved is what is shown.
class _TkStepperState extends State<TkStepper> implements TkWaitingBox {
  late final _text = TextEditingController(text: widget.blank ? '' : '${widget.value}');
  final _focus = FocusNode();
  TkBoxes? _boxes;

  @override
  void initState() {
    super.initState();
    // Left empty: the number as it is comes back.
    _focus.addListener(() {
      if (_focus.hasFocus || _text.text.isNotEmpty || widget.mayBlank) return;
      _text.text = '${widget.value}';
      _clear(false);
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final b = TkBoxes.of(context);
    if (!identical(b, _boxes)) {
      _boxes?.remove(this);
      _boxes = b..add(this);
    }
  }

  @override
  int get over => 0;

  /// Emptied while being typed in: the number it keeps is not shown.
  @override
  bool get busy => _text.text.isEmpty && !widget.mayBlank;

  /// The number it keeps, shown again before the page saves it.
  @override
  Future<void> settle() async {
    if (busy) {
      _text.text = '${widget.value}';
      _clear(false);
    }
    _focus.unfocus();
  }

  @override
  void didUpdateWidget(TkStepper oldWidget) {
    super.didUpdateWidget(oldWidget);
    final typed = int.tryParse(_text.text);
    if ((typed != null && widget.value != typed) || (_text.text.isEmpty && !_focus.hasFocus && !widget.mayBlank)) _text.text = '${widget.value}';
  }

  @override
  void dispose() {
    _boxes?.remove(this);
    _text.dispose();
    _focus.dispose();
    super.dispose();
  }

  int _within(int n) {
    final most = widget.max;
    if (most != null && n > most) return most;
    return n < 0 ? 0 : n;
  }

  late bool _cleared = widget.blank;

  void _clear(bool on) {
    if (on == _cleared) return;
    _cleared = on;
    widget.onCleared?.call(on);
  }

  /// − or +: from the number it keeps, shown again.
  void _step(int to) {
    final n = _within(to);
    if (_text.text.isEmpty) _text.text = '$n';
    _clear(false);
    widget.onChanged(n);
  }

  void _typed(String v) {
    final n = int.tryParse(v);
    // Empty: not yet typed; nothing changes.
    if (n == null) return _clear(true);
    _clear(false);
    final kept = _within(n);
    if (kept != n) {
      _text.value = TextEditingValue(text: '$kept', selection: TextSelection.collapsed(offset: '$kept'.length));
    }
    widget.onChanged(kept);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final most = widget.max;
    if (TkOpen.on(context)) return _open(context, t);
    Widget step(String sign, String label, int to, {bool on = true}) => TapArea(
      child: Semantics(
        button: true,
        enabled: on,
        label: label,
        onTap: on ? () => _step(to) : null,
        excludeSemantics: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: on ? () => _step(to) : null,
          child: SizedBox(
            width: 44,
            height: 44,
            child: Center(
              child: Text(sign, style: tkText(size: 20, color: on ? t.text : t.muted)),
            ),
          ),
        ),
      ),
    );
    return Container(
      decoration: tkFieldBox(context, radius: 999),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          step('−', widget.what == null ? 'One fewer' : 'One fewer ${widget.what}', widget.value - 1),
          SizedBox(
            width: 52,
            child: Semantics(
              label: widget.label,
              textField: true,
              child: EditableText(
                controller: _text,
                focusNode: _focus,
                textAlign: TextAlign.center,
                keyboardType: TextInputType.number,
                inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(7)],
                style: tkText(size: 16, weight: 700, color: t.text),
                cursorColor: t.text,
                backgroundCursorColor: t.muted,
                showCursor: !TkField.debugHideCaret,
                onChanged: _typed,
              ),
            ),
          ),
          step('+', widget.what == null ? 'One more' : 'One more ${widget.what}', widget.value + 1, on: most == null || widget.value < most),
        ],
      ),
    );
  }

  /// The open look: a ring for each of − and +, the number between them;
  /// [TkStepper.big], as wide as the sheet, the number its one large figure.
  Widget _open(BuildContext context, TkTokens t) {
    final most = widget.max;
    final big = widget.big;
    final what = widget.what == null ? '' : ' ${widget.what}';
    Widget ring(String icon, String label, int to, bool on) => TapArea(
      child: Semantics(
        button: true,
        enabled: on,
        label: label,
        onTap: on ? () => _step(to) : null,
        excludeSemantics: true,
        child: TkPress(
          onTap: on ? () => _step(to) : null,
          child: Container(
            width: big ? 54 : 40,
            height: big ? 54 : 40,
            decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: tkOpenEdge(context), width: 1.5)),
            alignment: Alignment.center,
            child: Opacity(opacity: on ? 1 : 0.35, child: TkIcon(icon, size: big ? 24 : 19, stroke: 1.9, color: TkLook.of(context).accent)),
          ),
        ),
      ),
    );
    final box = Semantics(
      label: widget.label,
      textField: true,
      child: EditableText(
        controller: _text,
        focusNode: _focus,
        textAlign: TextAlign.center,
        keyboardType: TextInputType.number,
        inputFormatters: [FilteringTextInputFormatter.digitsOnly, LengthLimitingTextInputFormatter(7)],
        style: big ? tkDisplay(size: 46, weight: 700, lineHeight: 1.1, color: t.text) : tkText(size: 18, weight: 700, color: t.text),
        cursorColor: t.text,
        backgroundCursorColor: t.muted,
        showCursor: !TkField.debugHideCaret,
        onChanged: _typed,
      ),
    );
    final less = ring('b-minus', 'One fewer$what', widget.value - 1, widget.value > 0);
    final more = ring('b-plus', 'One more$what', widget.value + 1, most == null || widget.value < most);
    if (!big) {
      return Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          less,
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: ConstrainedBox(constraints: const BoxConstraints(minWidth: 40), child: IntrinsicWidth(child: box)),
          ),
          more,
        ],
      );
    }
    return Padding(
      padding: const EdgeInsets.fromLTRB(6, 10, 6, 4),
      child: Column(
        children: [
          Row(
            children: [
              less,
              // Seven figures at the largest text still have their room.
              Expanded(child: MediaQuery.withClampedTextScaling(maxScaleFactor: 1.2, child: box)),
              more,
            ],
          ),
          if (widget.under != null) Padding(padding: const EdgeInsets.only(top: 2), child: widget.under),
        ],
      ),
    );
  }
}

/// ChatToolForms.tsx Money (`.tk-money`): ₦ and the amount, 20 px bold, in
/// a field's soft box (`tkFieldBox`): no outline, nothing on focus but the
/// caret.
class TkMoneyField extends StatefulWidget {
  const TkMoneyField({super.key, required this.label, required this.controller, this.hint, this.error});
  final String label;
  final TextEditingController controller;
  final String? hint;
  final String? error;

  @override
  State<TkMoneyField> createState() => _TkMoneyFieldState();
}

class _TkMoneyFieldState extends State<TkMoneyField> {
  final _focus = FocusNode();

  @override
  void dispose() {
    _focus.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // The open look: a line under it for a box, what it is empty of in it.
    final open = TkOpen.on(context);
    final style = tkText(size: 20, weight: open ? 600 : 700, color: t.text);
    return TkKitField(
      label: widget.label,
      hint: open ? null : widget.hint,
      error: widget.error,
      child: TapField(
        child: Container(
          constraints: BoxConstraints(minHeight: open ? 48 : 54),
          // The open look: its words on the line of a box beside it.
          padding: open ? const EdgeInsets.only(bottom: 7) : const EdgeInsets.symmetric(horizontal: 16),
          decoration: open ? BoxDecoration(border: Border(bottom: BorderSide(color: TkLook.of(context).line))) : tkFieldBox(context),
          child: Row(
            children: [
              ExcludeSemantics(child: Text('₦', style: open ? style.copyWith(color: TkLook.of(context).accent) : style)),
              SizedBox(width: open ? 0 : 6),
              Expanded(
                child: Semantics(
                  label: '${widget.label} in naira',
                  child: Material(
                    type: MaterialType.transparency,
                    child: TextField(
                      controller: widget.controller,
                      focusNode: _focus,
                      keyboardType: const TextInputType.numberWithOptions(decimal: true),
                      cursorColor: t.text,
                      showCursor: !TkField.debugHideCaret,
                      // Grouped as it is typed, as the open look's other money.
                      inputFormatters: open ? [NairaGroups()] : null,
                      style: style,
                      decoration: InputDecoration.collapsed(hintText: open ? widget.hint : null, hintStyle: tkText(size: 18, color: t.muted)),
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

/// kit.css `.tk-switch`: 52 by 32, the knob sliding; pine when on (lime
/// in the dark theme, and on a pine card).
class TkSwitch extends StatelessWidget {
  const TkSwitch({super.key, required this.label, required this.on, this.onChanged, this.onPine = false});
  final String label;
  final bool on;
  final ValueChanged<bool>? onChanged;

  /// On a pine ground (`.tk-p-found.on`): the lime track, the knob in pine's ink.
  final bool onPine;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    // In the app's own look, lime when on (as a phone's switch).
    // On: the accent, pine in the light and lime in the dark (as WhatsApp's
    // switch is its own green), never the pale lime on white.
    final track = !on ? t.borderStrong : (onPine ? t.brandDark : (dark ? TkLook.of(context).lime : t.brand));
    final knob = on && onPine ? t.tkOnPine : const Color(0xFFFFFFFF);
    return TapArea(
      child: Semantics(
        toggled: on,
        label: label,
        enabled: onChanged != null,
        excludeSemantics: true,
        onTap: onChanged == null ? null : () => onChanged!(!on),
        child: GestureDetector(
          onTap: onChanged == null ? null : () => onChanged!(!on),
          child: Opacity(
            opacity: onChanged == null ? 0.6 : 1,
            child: AnimatedContainer(
              duration: still ? Duration.zero : const Duration(milliseconds: 200),
              // The app's own look: a phone's switch, a little smaller.
              width: TkAppLook.on(context) ? 46 : 52,
              height: TkAppLook.on(context) ? 28 : 32,
              decoration: BoxDecoration(color: track, borderRadius: BorderRadius.circular(999)),
              child: AnimatedAlign(
                duration: still ? Duration.zero : const Duration(milliseconds: 250),
                curve: Curves.easeOutBack,
                alignment: on ? Alignment.centerRight : Alignment.centerLeft,
                child: Container(
                  width: TkAppLook.on(context) ? 22 : 26,
                  height: TkAppLook.on(context) ? 22 : 26,
                  margin: const EdgeInsets.all(3),
                  decoration: BoxDecoration(
                    color: knob,
                    shape: BoxShape.circle,
                    boxShadow: const [BoxShadow(color: Color(0x40000000), offset: Offset(0, 1), blurRadius: 3)],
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

/// Naira typed with its thousands apart: "45000" as "45,000". Words that say
/// it another way ("45k") are left as typed.
String groupNaira(String s) {
  final m = RegExp(r'^([\d,]+)(\.\d*)?$').firstMatch(s);
  if (m == null) return s;
  final d = m[1]!.replaceAll(',', '');
  return '${d.replaceAllMapped(RegExp(r'\B(?=(\d{3})+$)'), (_) => ',')}${m[2] ?? ''}';
}

/// [groupNaira] as it is typed, the caret kept after the same digits.
class NairaGroups extends TextInputFormatter {
  @override
  TextEditingValue formatEditUpdate(TextEditingValue oldValue, TextEditingValue newValue) {
    final to = groupNaira(newValue.text);
    if (to == newValue.text) return newValue;
    if (!newValue.selection.isValid) return TextEditingValue(text: to, selection: TextSelection.collapsed(offset: to.length));
    // As many characters that are not commas before the caret as there were.
    var left = newValue.text.substring(0, newValue.selection.end).replaceAll(',', '').length;
    var at = 0;
    while (left > 0 && at < to.length) {
      if (to[at] != ',') left--;
      at++;
    }
    return TextEditingValue(text: to, selection: TextSelection.collapsed(offset: at));
  }
}

/// At most [max] characters as the server counts them (runes,
/// engine/links/profile.go), not as the keyboard does: an emoji made of
/// several is several.
class RuneLimit extends TextInputFormatter {
  RuneLimit(this.max);
  final int max;

  @override
  TextEditingValue formatEditUpdate(TextEditingValue oldValue, TextEditingValue newValue) {
    final n = newValue.text.runes.length;
    if (n <= max) return newValue;
    // Already over (words typed by voice go in whole, docs/spec/voice.md
    // §31): shortening it, or changing it without lengthening, is let
    // through; nothing is cut without asking, and nothing more goes in.
    final was = oldValue.text.runes.length;
    if (was > max) return n <= was ? newValue : oldValue;
    // Cut at the last whole character within the limit.
    final cut = String.fromCharCodes(newValue.text.runes.take(max));
    return TextEditingValue(
      text: cut,
      selection: TextSelection.collapsed(offset: cut.length),
    );
  }
}

/// After the tick, the sheet closes itself: 1.3 s later, only while it is
/// still the one on top (not a sheet opened over it since), and not at all
/// once it is gone.
mixin CloseSoon<T extends StatefulWidget> on State<T> {
  Timer? _closing;

  void closeSoon([Object? result]) {
    _closing?.cancel();
    _closing = Timer(const Duration(milliseconds: 1300), () {
      if (mounted && (ModalRoute.of(context)?.isCurrent ?? true)) Navigator.of(context).pop(result);
    });
  }

  @override
  void dispose() {
    _closing?.cancel();
    super.dispose();
  }
}
