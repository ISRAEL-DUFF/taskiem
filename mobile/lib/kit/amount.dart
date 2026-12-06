// How much, as a bank app asks it (the cleanup's P3, docs/spec/
// build-plan-mobile-cleanup.md): the amount large and centred, its
// thousands grouped as it is typed (₦50,000), a row of quick amounts, and
// what is available under it. Withdraw and Send money use it.

import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../chat/words.dart' show naira;
import '../theme/look.dart';
import 'look.dart' show tkFigure;
import '../theme/theme.dart';
import 'kit.dart';
import 'tap_area.dart';

/// Groups the naira as they are typed ("50000" as "50,000"); kobo after a
/// point kept, two at most. Anything else typed ("45k", pasted words) is
/// left as it is: the amount's own reading says what it means.
class NairaGrouping extends TextInputFormatter {
  const NairaGrouping();

  static String group(String digits) {
    final b = StringBuffer();
    for (var i = 0; i < digits.length; i++) {
      if (i > 0 && (digits.length - i) % 3 == 0) b.write(',');
      b.write(digits[i]);
    }
    return b.toString();
  }

  /// [text] grouped, or null when it is not plain naira and kobo.
  static String? grouped(String text) {
    final plain = text.replaceAll(',', '');
    final m = RegExp(r'^(\d*)(\.\d{0,2})?$').firstMatch(plain);
    if (m == null || plain.isEmpty) return null;
    final whole = m[1]!.replaceFirst(RegExp(r'^0+(?=\d)'), '');
    return '${group(whole)}${m[2] ?? ''}';
  }

  @override
  TextEditingValue formatEditUpdate(TextEditingValue oldValue, TextEditingValue newValue) {
    final g = grouped(newValue.text);
    if (g == null || g == newValue.text) return newValue;
    // The caret keeps its place among the digits.
    final before = newValue.text.substring(0, newValue.selection.end.clamp(0, newValue.text.length)).replaceAll(',', '').length;
    var at = 0, seen = 0;
    while (at < g.length && seen < before) {
      if (g[at] != ',') seen++;
      at++;
    }
    return TextEditingValue(text: g, selection: TextSelection.collapsed(offset: at));
  }
}

/// The amount, large: ₦ and the figure centred, quick amounts under it
/// ([quick], in kobo; All when [available] is known), then "Available
/// ₦…". Its words go to [controller], read as any amount is (dealKobo).
class TkAmountField extends StatefulWidget {
  const TkAmountField({
    super.key,
    required this.controller,
    this.label = 'Amount',
    this.available,
    this.quick = const [100000, 500000, 1000000],
    this.allLabel = 'All',
    this.onChanged,
  });
  final TextEditingController controller;

  /// What a screen reader hears the field as.
  final String label;

  /// What can be sent or withdrawn, in kobo; null when not known.
  final int? available;

  /// Quick amounts, in kobo: ₦1,000 · ₦5,000 · ₦10,000; those over
  /// [available] are left out.
  final List<int> quick;
  final String allLabel;
  final ValueChanged<String>? onChanged;

  @override
  State<TkAmountField> createState() => _TkAmountFieldState();
}

class _TkAmountFieldState extends State<TkAmountField> {
  @override
  void initState() {
    super.initState();
    // An amount filled in (Pay it back, a message's 45000) shown grouped,
    // once the page is built (its listeners rebuild it).
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      final g = NairaGrouping.grouped(widget.controller.text);
      if (g != null && g != widget.controller.text) widget.controller.text = g;
    });
  }

  static String _typed(int kobo) => '${NairaGrouping.group('${kobo ~/ 100}')}${kobo % 100 == 0 ? '' : '.${(kobo % 100).toString().padLeft(2, '0')}'}';

  void _put(int kobo) {
    final words = _typed(kobo);
    widget.controller.value = TextEditingValue(text: words, selection: TextSelection.collapsed(offset: words.length));
    widget.onChanged?.call(words);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = widget.available;
    final style = tkFigure(context, size: 30);
    final quick = [for (final k in widget.quick) if (a == null || k <= a) k];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          label: widget.label,
          textField: true,
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            crossAxisAlignment: CrossAxisAlignment.baseline,
            textBaseline: TextBaseline.alphabetic,
            children: [
              ExcludeSemantics(child: Text('₦', style: style.copyWith(color: t.muted))),
              const SizedBox(width: 4),
              IntrinsicWidth(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(minWidth: 40),
                  child: Material(
                    type: MaterialType.transparency,
                    child: TextField(
                      controller: widget.controller,
                      keyboardType: const TextInputType.numberWithOptions(decimal: true),
                      inputFormatters: const [NairaGrouping()],
                      onChanged: widget.onChanged,
                      cursorColor: t.text,
                      showCursor: !TkField.debugHideCaret,
                      style: style,
                      decoration: InputDecoration.collapsed(hintText: '0', hintStyle: style.copyWith(color: t.muted.withValues(alpha: t.muted.a * 0.6))),
                    ),
                  ),
                ),
              ),
            ],
          ),
        ),
        Container(height: 1, margin: const EdgeInsets.fromLTRB(40, 8, 40, 14), color: TkLook.of(context).line),
        Wrap(
          alignment: WrapAlignment.center,
          spacing: 8,
          runSpacing: 8,
          children: [
            for (final k in quick) _Quick(words: naira(k), semantics: '${widget.label}: ${naira(k)}', onTap: () => _put(k)),
            if (a != null && a >= 100) _Quick(words: widget.allLabel, semantics: '${widget.allLabel}: ${naira(a)}', onTap: () => _put(a)),
          ],
        ),
        if (a != null) ...[
          const SizedBox(height: 12),
          Text('Available ${naira(a)}', textAlign: TextAlign.center, style: tkText(size: 14, color: t.muted)),
        ],
      ],
    );
  }
}

class _Quick extends StatelessWidget {
  const _Quick({required this.words, required this.semantics, required this.onTap});
  final String words;
  final String semantics;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: semantics,
        excludeSemantics: true,
        onTap: onTap,
        child: TkPress(
          onTap: onTap,
          scale: 0.95,
          child: Container(
            constraints: const BoxConstraints(minHeight: 36),
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
            decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
            child: Text(words, style: tkText(size: 13.5, weight: 600, lineHeight: 1.2, color: t.text)),
          ),
        ),
      ),
    );
  }
}
