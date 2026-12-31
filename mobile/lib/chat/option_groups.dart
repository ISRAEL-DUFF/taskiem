// An item's groups of choices on the phone (shopping plan P7; web
// OptionsEditor.tsx): a size the customer picks one of, or extras they may
// take several of, up to a number, or none, each choice with what it adds
// to the price. The groups as typed (OptionGroupForm), as the API takes
// them (optionsRequest), what is wrong with them (optionsProblem), and
// their editor (OptionGroupsEditor), shared by a page's item and a
// product of the shop's own.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ItemOption, ItemOptionChoicesItem;

import '../kit/forms.dart' show TkFormRow, TkMoneyField, TkStepper, nairaKobo, nairaText;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/open.dart' show TkInWords;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_stock.dart' show TkFieldNote, TkTwoFields;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/sheet.dart' show TkKitField;
import '../theme/theme.dart';
import 'words.dart' show naira;
import 'approve.dart' show TkTextBox;

/// The most groups of choices an item has, and choices in a group
/// (storefront.OptionsCell; web/src/lib/fronts.ts).
const maxOptionGroups = 5;
const maxOptionChoices = 10;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
String _str(Object? v) => v as String? ?? '';
int? _int(Object? v) => v is int ? v : (v is num ? v.round() : null);

/// How a group's choices are taken.
enum OptionPick { one, any, most }

/// The words for each way, as the web's OptionsEditor says them.
const optionPickWords = {OptionPick.one: 'One of them', OptionPick.any: 'Any number, or none', OptionPick.most: 'Up to a number, or none'};

/// One choice as typed: its name and what it adds in naira.
class OptionChoiceForm {
  OptionChoiceForm({String name = '', String price = ''}) : name = TextEditingController(text: name), price = TextEditingController(text: price);
  final TextEditingController name;
  final TextEditingController price;

  void dispose() {
    name.dispose();
    price.dispose();
  }
}

/// One group of choices as typed.
class OptionGroupForm {
  OptionGroupForm({String name = '', this.pick = OptionPick.one, this.most = 1, List<OptionChoiceForm>? choices})
    : name = TextEditingController(text: name),
      choices = choices ?? [OptionChoiceForm(), OptionChoiceForm()];
  final TextEditingController name;
  OptionPick pick;
  int most;
  final List<OptionChoiceForm> choices;

  /// The groups of an item as the API has them (web optionForms).
  static List<OptionGroupForm> of(Object? options) => [
    for (final g in _maps(options))
      () {
        final choices = _maps(g['choices']);
        final most = _int(g['most']) ?? 0;
        return OptionGroupForm(
          name: _str(g['name']),
          pick: g['any'] != true ? OptionPick.one : (most > 0 && most < choices.length ? OptionPick.most : OptionPick.any),
          most: most > 0 ? most : 1,
          choices: [
            for (final c in choices) OptionChoiceForm(name: _str(c['name']), price: (_int(c['price_kobo']) ?? 0) > 0 ? nairaText(_int(c['price_kobo'])!) : ''),
          ],
        );
      }(),
  ];

  void dispose() {
    name.dispose();
    for (final c in choices) {
      c.dispose();
    }
  }
}

/// The groups as the API takes them (web optionsRequest).
List<Map<String, dynamic>> optionsRequest(List<OptionGroupForm> groups) => [
  for (final g in groups)
    {
      'name': g.name.text.trim(),
      if (g.pick != OptionPick.one) 'any': true,
      if (g.pick == OptionPick.most) 'most': g.most,
      'choices': [
        for (final c in g.choices) {'name': c.name.text.trim(), if ((nairaKobo(c.price.text) ?? 0) > 0) 'price_kobo': nairaKobo(c.price.text)},
      ],
    },
];

/// What is wrong with the groups typed, in plain words, or null (web
/// optionsProblem).
String? optionsProblem(List<OptionGroupForm> groups) {
  for (final g in groups) {
    final name = g.name.text.trim();
    if (name.isEmpty) return 'Give each group of choices a name, such as Size or Extras.';
    if (name.runes.length > 40) return 'A group’s name is up to 40 characters.';
    if (g.choices.isEmpty) return 'Add a choice to $name.';
    final seen = <String>{};
    for (final c in g.choices) {
      final cn = c.name.text.trim();
      if (cn.isEmpty) return 'Give each choice of $name a name.';
      if (cn.runes.length > 40) return 'A choice’s name is up to 40 characters.';
      if (!seen.add(cn.toLowerCase())) return '$cn is in $name twice.';
      if (c.price.text.trim().isNotEmpty && nairaKobo(c.price.text) == null) return 'Type what $cn adds in naira, such as 500.';
    }
    if (g.pick == OptionPick.most && (g.most < 1 || g.most >= g.choices.length)) {
      return 'Say how many of $name a customer may choose: 1 to ${g.choices.length > 1 ? g.choices.length - 1 : 1}.';
    }
  }
  return null;
}

/// The groups' editor: each group's name, how customers choose (one, any
/// number or none, up to a number), its choices with what each adds, and
/// Add choices. [groups] are the page's own (it disposes them); [onChanged]
/// is told of every change, typed or tapped.
class OptionGroupsEditor extends StatefulWidget {
  const OptionGroupsEditor({super.key, required this.groups, required this.onChanged, this.busy = false, this.what = ''});

  /// The item they are of, small over a group's sheet (the open look).
  final String what;
  final List<OptionGroupForm> groups;
  final VoidCallback onChanged;
  final bool busy;

  @override
  State<OptionGroupsEditor> createState() => _OptionGroupsEditorState();
}

class _OptionGroupsEditorState extends State<OptionGroupsEditor> {
  List<OptionGroupForm> get _groups => widget.groups;

  /// The names and prices listened to: each group's and choice's as they
  /// are now, the listeners off those gone and when the editor goes.
  final _watched = <Listenable>{};

  void _sync() {
    final now = <Listenable>{
      for (final g in _groups) ...[g.name, for (final c in g.choices) ...[c.name, c.price]],
    };
    for (final n in now.difference(_watched)) {
      n.addListener(_changed);
    }
    for (final n in _watched.difference(now)) {
      n.removeListener(_changed);
    }
    _watched
      ..clear()
      ..addAll(now);
  }

  @override
  void initState() {
    super.initState();
    _sync();
  }

  @override
  void didUpdateWidget(OptionGroupsEditor old) {
    super.didUpdateWidget(old);
    _sync();
  }

  @override
  void dispose() {
    for (final n in _watched) {
      n.removeListener(_changed);
    }
    _watched.clear();
    super.dispose();
  }

  /// A group's and its choices' names name their buttons ("Remove Egg from
  /// Extras"): typed, the editor is drawn again.
  void _changed() {
    if (!mounted) return;
    setState(() {});
    widget.onChanged();
  }

  /// A group or choice taken out: no longer listened to, then let go.
  void _drop(Object form) {
    final gone = switch (form) {
      OptionGroupForm g => [g.name, for (final c in g.choices) ...[c.name, c.price]],
      OptionChoiceForm c => [c.name, c.price],
      _ => const <Listenable>[],
    };
    for (final n in gone) {
      n.removeListener(_changed);
      _watched.remove(n);
    }
    switch (form) {
      case OptionGroupForm g:
        g.dispose();
      case OptionChoiceForm c:
        c.dispose();
    }
  }

  void _change(VoidCallback f) {
    setState(f);
    _sync();
    widget.onChanged();
  }

  /// The open look: a group on a sheet of its own; a new one left with
  /// nothing in it is taken out again.
  Future<void> _sheet(OptionGroupForm g) async {
    await showTkOpenSheet<void>(context, (_) => _GroupSheet(what: widget.what, group: g, change: _change, drop: _drop, remove: () => _change(() => _groups.remove(g))));
    if (!mounted) return;
    final gone = !_groups.contains(g);
    final empty = g.name.text.trim().isEmpty && g.choices.every((c) => c.name.text.trim().isEmpty && c.price.text.trim().isEmpty);
    if (!gone && empty) _change(() => _groups.remove(g));
    // Its boxes are let go once the sheet that draws them has slid away.
    if (gone || empty) unawaited(Future<void>.delayed(const Duration(milliseconds: 600), () => _drop(g)));
  }

  Widget _open(BuildContext context) => TkSection(
    title: 'Choices',
    count: _groups.isEmpty ? null : _groups.length,
    inset: 12,
    children: [
      for (final (i, g) in _groups.indexed)
        TkFormRow(
          title: g.name.text.trim().isEmpty ? 'Group ${i + 1}' : g.name.text.trim(),
          sub: optionGroupLine(g),
          trailing: TkInWords(
            label: 'Change',
            size: 15,
            semantics: 'Change ${g.name.text.trim().isEmpty ? 'group ${i + 1}' : g.name.text.trim()}',
            onTap: widget.busy ? null : () => unawaited(_sheet(g)),
          ),
        ),
      if (_groups.length < maxOptionGroups)
        TkListRow(
          title: _groups.isEmpty ? 'Add choices' : 'Add another group',
          sub: _groups.isEmpty ? 'A size, or extras that add to the price' : '',
          icon: 'b-plus',
          accent: true,
          chevron: false,
          onTap: widget.busy
              ? null
              : () {
                  final g = OptionGroupForm();
                  _change(() => _groups.add(g));
                  unawaited(_sheet(g));
                },
        ),
    ],
  );

  @override
  Widget build(BuildContext context) {
    return _open(context);
  }
}

/// How a group's choices are taken, and each with what it adds: "Choose up
/// to 2 · Egg ₦300, Plantain ₦500".
String optionGroupLine(OptionGroupForm g) => [
  switch (g.pick) {
    OptionPick.one => 'One of them',
    OptionPick.any => 'Any number, or none',
    OptionPick.most => 'Choose up to ${g.most}',
  },
  [
    for (final c in g.choices)
      if (c.name.text.trim().isNotEmpty) [c.name.text.trim(), if ((nairaKobo(c.price.text) ?? 0) > 0) naira(nairaKobo(c.price.text)!)].join(' '),
  ].join(', '),
].where((x) => x.isNotEmpty).join(' · ');

/// One group of choices, on its sheet (the open look): what they choose, how
/// many of them, and each choice with what it adds. Typed straight into the
/// item's form; Done shuts it.
class _GroupSheet extends StatefulWidget {
  const _GroupSheet({required this.what, required this.group, required this.change, required this.drop, required this.remove});
  final String what;
  final OptionGroupForm group;
  final void Function(VoidCallback f) change;
  final void Function(Object form) drop;
  final VoidCallback remove;

  @override
  State<_GroupSheet> createState() => _GroupSheetState();
}

class _GroupSheetState extends State<_GroupSheet> {
  OptionGroupForm get _g => widget.group;

  void _set(VoidCallback f) {
    widget.change(f);
    if (mounted) setState(() {});
  }

  /// Typed names are said by the buttons beside them ("Remove Egg from
  /// Extras"): drawn again as they are typed.
  @override
  Widget build(BuildContext context) => ListenableBuilder(listenable: Listenable.merge([_g.name, for (final c in _g.choices) c.name]), builder: (context, _) => _form(context));

  Widget _form(BuildContext context) {
    final g = _g;
    final label = g.name.text.trim().isEmpty ? 'these choices' : g.name.text.trim();
    final big = MediaQuery.textScalerOf(context).scale(10) > 13;
    return TkFormSheet(
      title: 'Choices',
      crumb: widget.what.isEmpty ? null : widget.what,
      action: 'Done',
      onAction: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'What they choose',
              child: TkTextBox(controller: g.name, max: 40, voice: false, hint: 'Size, or Extras'),
            ),
            TkKitField(
              label: 'Customers choose',
              field: false,
              child: TkChoiceChips<OptionPick>(
                label: 'Customers choose from $label',
                chips: [
                  for (final p in OptionPick.values)
                    if (p != OptionPick.most || g.choices.length > 1) (p, optionPickWords[p]!),
                ],
                on: g.pick,
                onPick: (p) => _set(() {
                  g.pick = p;
                  if (g.most >= g.choices.length) g.most = g.choices.length > 1 ? g.choices.length - 1 : 1;
                }),
              ),
            ),
            // What the way chosen means.
            TkFieldNote(switch (g.pick) {
              OptionPick.one => 'One of $label, as a size',
              OptionPick.any => 'As extras: none, one or all',
              OptionPick.most => 'For example, up to 2 sauces',
            }),
          ],
        ),
        if (g.pick == OptionPick.most)
          TkFormRow(
            title: 'Up to',
            trailing: TkStepper(
              label: 'How many of $label a customer may choose',
              what: 'choice',
              value: g.most,
              max: g.choices.length > 1 ? g.choices.length - 1 : 1,
              onChanged: (n) => _set(() => g.most = n < 1 ? 1 : n),
            ),
          ),
        TkFormGroup(
          children: [
            for (final (j, c) in g.choices.indexed)
              Row(
                key: ObjectKey(c),
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  // Large text: one under the other, the price whole.
                  Expanded(
                    child: TkTwoFields(
                      TkKitField(
                        label: 'Choice ${j + 1}',
                        child: TkTextBox(controller: c.name, max: 40, voice: false, hint: j == 0 ? 'Small' : 'Large'),
                      ),
                      TkMoneyField(label: 'Adds', controller: c.price, hint: '0'),
                      wide: 5 / 3,
                      gap: big ? 12 : 18,
                      end: true,
                    ),
                  ),
                  if (g.choices.length > 1)
                    Padding(
                      padding: const EdgeInsets.only(left: 4),
                      child: TkHeadButton(
                        icon: 'b-x',
                        label: 'Remove ${c.name.text.trim().isEmpty ? 'choice ${j + 1}' : c.name.text.trim()} from $label',
                        onTap: () => _set(() => widget.drop(g.choices.removeAt(j))),
                      ),
                    )
                  else
                    const SizedBox(width: 48),
                ],
              ),
          ],
        ),
        Wrap(
          alignment: WrapAlignment.spaceBetween,
          children: [
            if (g.choices.length < maxOptionChoices)
              TkTextButton(label: 'Add a choice', semantics: 'Add a choice to $label', onTap: () => _set(() => g.choices.add(OptionChoiceForm()))),
            TkTextButton(
              label: 'Remove this group',
              semantics: 'Remove $label',
              danger: true,
              onTap: () {
                Navigator.of(context).pop();
                widget.remove();
              },
            ),
          ],
        ),
      ],
    );
  }
}

/// The groups to see, for one who may not change them: a row each, how
/// customers choose and its choices with what each adds; nothing when it
/// has none.
class OptionGroupsView extends StatelessWidget {
  const OptionGroupsView({super.key, required this.groups});
  final List<OptionGroupForm> groups;

  @override
  Widget build(BuildContext context) {
    if (groups.isEmpty) return const SizedBox.shrink();
    String how(OptionGroupForm g) => switch (g.pick) {
      OptionPick.one => 'One of them',
      OptionPick.any => 'Any number, or none',
      OptionPick.most => 'Up to ${g.most}',
    };
    return TkSection(
      title: 'Choices',
      inset: 56,
      children: [
        for (final g in groups)
          TkListRow(
            title: g.name.text.trim(),
            titleLines: 2,
            sub: [
              how(g),
              for (final c in g.choices)
                (nairaKobo(c.price.text) ?? 0) > 0 ? '${c.name.text.trim()} +${naira(nairaKobo(c.price.text)!)}' : c.name.text.trim(),
            ].join(' · '),
            subLines: 6,
            icon: 'b-list',
            chevron: false,
          ),
      ],
    );
  }
}

// --- picking them, for one of an item (a customer's, staff's) ---

/// Each group of one its first, each group of any none: as the shop takes
/// an item ordered with none picked.
List<List<int>> firstPicks(List<ItemOption>? options) => [for (final g in options ?? const <ItemOption>[]) g.any == true ? <int>[] : <int>[0]];

/// The most of a group a customer may pick.
int pickLimit(ItemOption g) => g.any != true ? 1 : (g.most != null && g.most! > 0 && g.most! < g.choices.length ? g.most! : g.choices.length);

/// What [picks] add to one and their words, or null where they are not
/// the item's (a group of one with other than one, too many extras).
({int add, String words})? pickedOf(List<ItemOption>? options, List<List<int>> picks) {
  final opts = options ?? const <ItemOption>[];
  if (picks.length > opts.length) return null;
  var add = 0;
  final words = <String>[];
  for (final (gi, g) in opts.indexed) {
    final p = gi < picks.length ? picks[gi] : (g.any == true ? const <int>[] : const [0]);
    if (g.any != true ? p.length != 1 : p.length > pickLimit(g)) return null;
    for (final i in p) {
      if (i < 0 || i >= g.choices.length) return null;
      add += g.choices[i].priceKobo ?? 0;
      words.add(g.choices[i].name);
    }
  }
  return (add: add, words: words.join(', '));
}

/// Choices picked for one of an item (staff's New order): each group its
/// chips, as the shop's item page; the button adds it at what one comes to.
/// Null when put away.
Future<List<List<int>>?> pickChoices(BuildContext context, {required String name, required List<ItemOption> options, int? priceKobo, List<List<int>>? now}) =>
    showTkOpenSheet<List<List<int>>>(context, (_) => _ChoicesSheet(name: name, options: options, priceKobo: priceKobo, now: now));

class _ChoicesSheet extends StatefulWidget {
  const _ChoicesSheet({required this.name, required this.options, this.priceKobo, this.now});
  final String name;
  final List<ItemOption> options;
  final int? priceKobo;

  /// Those picked already, by group; a group not in it is as the shop takes it.
  final List<List<int>>? now;

  @override
  State<_ChoicesSheet> createState() => _ChoicesSheetState();
}

class _ChoicesSheetState extends State<_ChoicesSheet> {
  late List<List<int>> _picks = [
    for (final (i, p) in firstPicks(widget.options).indexed) i < (widget.now?.length ?? 0) ? widget.now![i] : p,
  ];

  void _pick(int gi, int ci) => setState(() {
    final g = widget.options[gi];
    final now = _picks[gi];
    _picks = [
      for (final (k, p) in _picks.indexed)
        if (k != gi)
          p
        else if (g.any != true)
          [ci]
        else if (now.contains(ci))
          [for (final x in now) if (x != ci) x]
        else if (now.length < pickLimit(g))
          ([...now, ci]..sort())
        else
          now,
    ];
  });

  /// One choice: what it adds, and its tick (round where one is chosen,
  /// square where several may be); off once as many as may be are picked.
  Widget _row(ItemOption g, int gi, int ci, ItemOptionChoicesItem c) {
    final on = _picks[gi].contains(ci);
    final several = g.any == true;
    final full = several && !on && _picks[gi].length >= pickLimit(g);
    return Semantics(
      checked: on,
      inMutuallyExclusiveGroup: !several,
      enabled: !full,
      hint: full ? 'Up to ${pickLimit(g)}' : null,
      child: Opacity(
        opacity: full ? 0.5 : 1,
        child: TkListRow(
          title: c.name,
          titleLines: 3,
          strong: on,
          leading: const SizedBox.shrink(),
          status: (c.priceKobo ?? 0) > 0 ? '+${naira(c.priceKobo!)}' : null,
          trailing: several ? TkCheckbox(checked: on, deep: true) : TkTaskRing(done: on),
          onTap: full ? null : () => _pick(gi, ci),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final add = pickedOf(widget.options, _picks)?.add ?? 0;
    final price = widget.priceKobo;
    return TkFormSheet(
      title: widget.name,
      fit: true,
      action: widget.now != null ? 'Save' : price == null ? 'Add' : 'Add · ${naira(price + add)}',
      onAction: () => Navigator.of(context).pop(_picks),
      children: [
        for (final (gi, g) in widget.options.indexed)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
                child: Semantics(
                  header: true,
                  child: Text.rich(
                    TextSpan(
                      text: g.name,
                      style: tkText(size: 16.5, weight: 650, lineHeight: 1.35, color: t.text),
                      children: [
                        if (g.any == true)
                          TextSpan(text: pickLimit(g) < g.choices.length ? '   Choose up to ${pickLimit(g)}' : '   Choose any', style: tkText(size: 15, lineHeight: 1.35, color: t.muted)),
                      ],
                    ),
                  ),
                ),
              ),
              TkPanel(inset: 8, children: [for (final (ci, c) in g.choices.indexed) _row(g, gi, ci, c)]),
            ],
          ),
      ],
    );
  }
}
