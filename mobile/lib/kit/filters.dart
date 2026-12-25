// Filters (docs/spec/mobile-app-look.md, "Filters"): in place of a long
// row of chips that scrolls sideways, a Filters button (with how many are
// on) beside the search, the ones chosen as small chips under it, each
// with ✕, and Clear; the button opens a sheet of every choice as rows with
// ticks, several at once, with Clear all and the main button. Discover and
// Find a business (Explore) both use it, as the web's Filters do
// (web/src/kit.tsx FilterBar, FilterSheet).

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'mobile.dart';
import 'open.dart';
import 'sheet.dart';
import 'tap_area.dart';

/// One choice of a filters sheet: its key, its name, and how many are in
/// it when the server says (Explore's categories).
typedef TkFilterChoice = ({String key, String name, int? count});

/// A choice's icon and its square's colour, as a row of the app's look.
typedef TkFilterLook = (String icon, Color square) Function(BuildContext context, String key);

/// "1 business", "12 businesses".
String tkBusinesses(int n) => n == 1 ? '1 business' : '$n businesses';

/// Opens the filters sheet over the page, with [chosen] ticked: it answers
/// the choices ticked when its main button is pressed (none is every
/// one), or null when it is closed another way.
Future<Set<String>?> pickFilters(
  BuildContext context, {
  required List<TkFilterChoice> choices,
  required Set<String> chosen,
  String title = 'Filters',
  String section = 'Categories',
  String action = 'Show businesses',
  TkFilterLook? look,
  bool open = false,
}) {
  final sheet = _FiltersSheet(choices: choices, chosen: chosen, title: title, section: section, action: action, look: look);
  // [open]: in the open look, over a page that is (kit/open.dart).
  return showTkSheet<Set<String>>(context, (_) => open ? TkOpen(child: sheet) : sheet);
}

class _FiltersSheet extends StatefulWidget {
  const _FiltersSheet({required this.choices, required this.chosen, required this.title, required this.section, required this.action, this.look});
  final TkFilterLook? look;
  final List<TkFilterChoice> choices;
  final Set<String> chosen;
  final String title;
  final String section;
  final String action;

  @override
  State<_FiltersSheet> createState() => _FiltersSheetState();
}

class _FiltersSheetState extends State<_FiltersSheet> {
  late final _picked = {...widget.chosen};

  void _flip(String key) => setState(() => _picked.contains(key) ? _picked.remove(key) : _picked.add(key));

  @override
  Widget build(BuildContext context) {
    final n = _picked.length;
    return TkFormSheet(
      title: widget.title,
      crumb: n == 0 ? 'All categories' : '$n chosen',
      second: 'Clear all',
      onSecond: n == 0 ? null : () => setState(_picked.clear),
      action: widget.action,
      // In the order of the list, whatever order they were ticked in.
      onAction: () => Navigator.of(context).pop({
        for (final c in widget.choices)
          if (_picked.contains(c.key)) c.key,
      }),
      children: [
        TkSection(
          title: widget.section,
          // The open look: the lines from the words.
          inset: TkOpen.on(context) ? 50 : 66,
          children: [
            for (final c in widget.choices)
              Semantics(
                checked: _picked.contains(c.key),
                child: TkListRow(
                  key: ValueKey('filter ${c.key}'),
                  icon: widget.look?.call(context, c.key).$1,
                  square: widget.look?.call(context, c.key).$2,
                  title: c.name,
                  sub: c.count == null ? '' : tkBusinesses(c.count!),
                  subLines: 1,
                  chevron: false,
                  trailing: TkTick(_picked.contains(c.key)),
                  semanticsLabel: [c.name, if (c.count != null) tkBusinesses(c.count!), if (_picked.contains(c.key)) 'chosen'].join(', '),
                  onTap: () => _flip(c.key),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

/// The Filters button (with how many are on), and under it the filters
/// chosen, each a chip with ✕ that takes it off, and Clear when [onClear]
/// is given (it puts back everything: the words and the area too where the
/// page has them). Drawn in the app's own look wherever it is.
class TkFilterBar extends StatelessWidget {
  const TkFilterBar({super.key, required this.chosen, required this.onOpen, required this.onRemove, this.onClear, this.padding = EdgeInsets.zero, this.allWords = 'all categories', this.button = true});

  /// False where the page draws its Filters chip itself, beside its other
  /// chips (Transactions): the bar is then Clear and the filters on.
  final bool button;

  /// What "Filters" is said as when none is on ("Filters: all categories").
  final String allWords;

  /// The filters on, as their keys and names, in the list's order.
  final List<(String, String)> chosen;
  final VoidCallback? onOpen;
  final ValueChanged<String> onRemove;
  final VoidCallback? onClear;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    final n = chosen.length;
    return TkAppLook(
      child: Padding(
        padding: padding,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (button || onClear != null) Row(
              children: [
                if (button) TkSmallButton(label: 'Filters', icon: 'b-filter', badge: n, raised: true, semantics: n == 0 ? 'Filters: $allWords' : 'Filters, $n on', onPressed: onOpen),
                const Spacer(),
                if (onClear != null)
                  Semantics(
                    label: 'Clear the search and filters',
                    excludeSemantics: true,
                    link: true,
                    onTap: onClear,
                    child: TkLink(label: 'Clear', bold: true, onTap: onClear),
                  ),
              ],
            ),
            if (n > 0) ...[
              const SizedBox(height: 10),
              Semantics(
                container: true,
                label: 'Filters on',
                explicitChildNodes: true,
                child: Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [for (final (key, name) in chosen) TkFilterChip(label: name, onRemove: () => onRemove(key))],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// A filter that is on: its name and ✕, which takes it off.
class TkFilterChip extends StatelessWidget {
  const TkFilterChip({super.key, required this.label, required this.onRemove});
  final String label;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return TapArea(
      child: Semantics(
        button: true,
        label: 'Remove $label',
        excludeSemantics: true,
        onTap: onRemove,
        child: TkPress(
          onTap: onRemove,
          scale: 0.95,
          child: Container(
            // Grows with large text; as wide as its words.
            constraints: const BoxConstraints(minHeight: 34),
            // The open look: words and their ✕, no pill.
            padding: TkOpen.on(context) ? const EdgeInsets.fromLTRB(0, 6, 8, 6) : const EdgeInsets.fromLTRB(12, 6, 8, 6),
            decoration: TkOpen.on(context) ? null : BoxDecoration(color: t.tkLimeSoft, borderRadius: BorderRadius.circular(999)),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                Flexible(
                  child: Text(label, style: tkText(size: 13, weight: 600, lineHeight: 1.2, color: t.text)),
                ),
                const SizedBox(width: 6),
                TkIcon('b-x', size: 14, stroke: 2.4, color: dark ? t.brandDark : t.brand),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// One of a few choices inside a filters sheet (a date range, money in or
/// out, a status), as pills that wrap onto more lines rather than scroll:
/// the one chosen pine (lime in the dark), the rest soft.
class TkChoiceChips<T> extends StatelessWidget {
  const TkChoiceChips({super.key, required this.label, required this.chips, required this.on, required this.onPick, this.off = const {}, this.ons, this.said = const {}, this.struck = true});

  /// The open look: a choice that cannot be picked has a line through it
  /// (sold out); false where it only waits (two are chosen already).
  final bool struck;

  /// What a screen reader hears a choice as, when more than its words
  /// (Monday, on Mon).
  final Map<T, String> said;

  /// What a screen reader hears the group as.
  final String label;
  final List<(T, String)> chips;
  final T on;
  final ValueChanged<T> onPick;

  /// Several chosen at once (a dish's extras), in place of [on]: a tap
  /// picks or unpicks one.
  final Set<T>? ons;

  /// Choices that cannot be picked now (a size sold out), with why: drawn
  /// quiet, said as not enabled with the reason as a hint.
  final Map<T, String> off;

  bool _is(T v) => ons?.contains(v) ?? v == on;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: Wrap(
        spacing: open ? 9 : 8,
        runSpacing: open ? 9 : 8,
        children: [
          for (final (v, words) in chips)
            TapArea(
              child: Semantics(
                button: true,
                selected: _is(v),
                enabled: !off.containsKey(v),
                label: said[v] ?? words,
                hint: off[v],
                excludeSemantics: true,
                onTap: off.containsKey(v) ? null : () => onPick(v),
                child: TkPress(
                  onTap: off.containsKey(v) ? null : () => onPick(v),
                  scale: 0.95,
                  child: Container(
                    constraints: BoxConstraints(minHeight: open ? 40 : 36),
                    padding: EdgeInsets.symmetric(horizontal: open ? 17 : 14, vertical: open ? 10.5 : 8),
                    // The open look: a line round each, the one chosen filled.
                    decoration: open
                        ? BoxDecoration(color: _is(v) ? t.primary : null, border: Border.all(color: _is(v) ? t.primary : tkOpenEdge(context), width: 1.4, strokeAlign: BorderSide.strokeAlignInside), borderRadius: BorderRadius.circular(999))
                        : BoxDecoration(color: _is(v) ? t.primary : t.tkSoft, borderRadius: BorderRadius.circular(999)),
                    child: Text(words, style: tkText(size: open ? 15 : 13.5, weight: open ? (_is(v) ? 650 : 550) : 600, lineHeight: 1.2, color: _is(v) ? t.primaryText : (off.containsKey(v) ? t.muted.withValues(alpha: 0.6) : t.text)).copyWith(decoration: open && struck && off.containsKey(v) ? TextDecoration.lineThrough : null)),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Likely answers to a question, as taps (docs/spec/voice.md §25.3):
/// grey pills that wrap, each answering at once ("₦1,500", "Yes",
/// "Someone new"). Not a choice that stays chosen: [TkChoiceChips] is that.
class TkAnswers extends StatelessWidget {
  const TkAnswers({super.key, required this.answers, this.label = 'Answers', this.enabled = true, this.strong = false});

  /// The open look: each in the accent under a darker line, where they are
  /// what the page asks (a voice note's question).
  final bool strong;

  /// Each answer's words, and what tapping it does.
  final List<(String, VoidCallback)> answers;

  /// What a screen reader hears the group as.
  final String label;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      label: label,
      explicitChildNodes: true,
      child: Wrap(
        spacing: 8,
        runSpacing: 8,
        children: [
          for (final (words, onTap) in answers)
            TapArea(
              child: Semantics(
                button: true,
                enabled: enabled,
                label: words,
                excludeSemantics: true,
                onTap: enabled ? onTap : null,
                child: TkPress(
                  onTap: enabled ? onTap : null,
                  scale: 0.95,
                  child: Container(
                    constraints: BoxConstraints(minHeight: strong ? 46 : 40),
                    padding: EdgeInsets.symmetric(horizontal: strong ? 20 : 16, vertical: strong ? 12.5 : 10),
                    // The open look: a line round each, nothing filled.
                    decoration: TkOpen.on(context)
                        ? BoxDecoration(border: Border.all(color: !strong || !enabled ? tkOpenEdge(context) : TkLook.of(context).on, width: strong ? 1.6 : 1.4), borderRadius: BorderRadius.circular(999))
                        : BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
                    child: Text(words, style: tkText(size: strong ? 16.5 : 15, weight: strong ? 650 : 500, lineHeight: 1.2, color: enabled ? (strong ? TkLook.of(context).accent : t.text) : t.muted)),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Words shown as grey pills that wrap, none to tap (the names Voice
/// listens for): [more] adds a muted "+N" for those not shown.
class TkPills extends StatelessWidget {
  const TkPills({super.key, required this.words, this.more = 0, this.label, this.lined = false});

  /// The open look's settings: a line round each, not a soft ground.
  final bool lined;

  final List<String> words;

  /// How many more there are than [words] shows.
  final int more;

  /// What a screen reader hears the group as.
  final String? label;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    Widget pill(String w, Color ink, {bool more = false}) => lined
        ? Container(
            padding: EdgeInsets.symmetric(horizontal: more ? 4 : 15, vertical: 8),
            decoration: more ? null : BoxDecoration(border: Border.all(color: tkOpenEdge(context), width: 1.3), borderRadius: BorderRadius.circular(999)),
            child: Text(w, style: tkText(size: 15, weight: 500, lineHeight: 1.3, color: ink)),
          )
        : Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(999)),
      child: Text(w, style: tkText(size: 14, lineHeight: 1.25, color: ink)),
    );
    return Semantics(
      container: true,
      label: label,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(4, 4, 4, 0),
        child: Wrap(
          spacing: lined ? 9 : 7,
          runSpacing: lined ? 9 : 7,
          children: [
            for (final w in words) pill(w, t.text),
            if (more > 0) Semantics(label: '$more more', excludeSemantics: true, child: pill('+$more', t.muted, more: true)),
          ],
        ),
      ),
    );
  }
}
