// Labels, in Money's settings (docs/spec/what-a-business-buys.md §5.4,
// §9): the business's own labels for what it spends on, the most used
// first, each renamed or merged into another by those who manage money.
// Past spending is never rewritten: reports group it by the label kept.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MergeSpendLabelRequest, SpendLabel, SpendLabelName;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart' show TkFormSheet, TkListRow, TkSection;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSending, showTkOpenSheet, tkOnLine;
import '../kit/open_saved.dart' show TkSoftRound, showTkAboutWords, showTkActs, showTkGoRows;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show TkKitField;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;

/// How often a label is on spending, in words.
String labelUses(int n) => n == 0 ? 'Not used yet' : (n == 1 ? 'Used once' : 'Used $n times');

class LabelsPage extends StatefulWidget {
  const LabelsPage({super.key, required this.auth, this.backLabel = 'Back to Money'});
  final Auth auth;
  final String backLabel;

  @override
  State<LabelsPage> createState() => _LabelsPageState();
}

class _LabelsPageState extends State<LabelsPage> {
  List<SpendLabel>? _labels;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listSpendLabels();
      if (mounted) setState(() => (_labels = r.labels, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(SpendLabel l) async {
    final others = (_labels ?? const <SpendLabel>[]).where((x) => x.id != l.id).toList();
    final what = await showTkActs(
      context,
      title: l.name,
      sub: labelUses(l.uses),
      lead: const TkSoftRound('b-tag', size: 56),
      goes: true,
      rows: [
        (key: 'rename', words: 'Rename', sub: 'Reports show the new name at once', icon: 'b-note', danger: false),
        if (others.isNotEmpty) (key: 'merge', words: 'Merge into another label', sub: 'Its spending shows under the other', icon: 'b-flow', danger: false),
      ],
    );
    if (!mounted || what == null) return;
    if (what == 'rename') {
      final name = await showTkOpenSheet<String>(context, (_) => _RenameSheet(auth: widget.auth, label: l));
      if (name == null || !mounted) return;
      showTkToast(context, 'Renamed to $name');
      return _load();
    }
    final into = others.length > 8
        // Many: searched.
        ? await pickOneOf(context, title: 'Merge ${l.name} into', searchHint: 'Search your labels', icon: 'b-tag', open: true, choices: [for (final o in others) (o.id, o.name, labelUses(o.uses))])
        : await showTkGoRows(context, title: 'Merge ${l.name} into', rows: [for (final o in others) (key: o.id, words: o.name, sub: labelUses(o.uses), icon: 'b-tag')]);
    if (into == null || !mounted) return;
    final kept = others.firstWhere((o) => o.id == into);
    final yes = await askSure(
      context,
      title: 'Merge ${l.name} into ${kept.name}?',
      body: 'All of ${l.name}’s spending, past and to come, shows under ${kept.name} in your reports. Nothing already recorded is changed.',
      ok: 'Merge',
      icon: 'b-tag',
    );
    if (!yes || !mounted) return;
    try {
      await widget.auth.api.mergeSpendLabel(id: l.id, body: MergeSpendLabelRequest(into: kept.id));
      if (mounted) showTkToast(context, '${l.name} merged into ${kept.name}');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final list = _labels;
    final manage = widget.auth.can('invoice.manage');
    final most = (list ?? const <SpendLabel>[]).fold(0, (m, l) => l.uses > m ? l.uses : m);
    return TkPageScreen(
      title: 'Labels',
      backLabel: widget.backLabel,
      menu: [
        (
          'About this page',
          () => unawaited(
            showTkAboutWords(
              context,
              title: 'About labels',
              words: const [
                'What you spend on, in your own words. Money reports group spending by label. A label is made by typing it on a purchase or an expense.',
                'Renaming or merging changes reports, not records: past spending moves with its label at once; nothing recorded is rewritten.',
              ],
            ),
          ),
        ),
      ],
      onRefresh: _load,
      children: [
        if (_error != null && list == null) TkNotLoaded('Couldn’t load your labels', why: _error!, onTry: () => unawaited(_load())),
        if (_error != null && list != null) TkErrorBox(_error!),
        if (list == null && _error == null) const TkLoading(rows: 3, label: 'Loading your labels…'),
        if (list != null && list.isEmpty) const TkEmpty(mark: 'b-tag', ring: true, title: 'No labels yet', line: 'Label a purchase or an expense, and it is here.'),
        if (list != null && list.isNotEmpty) ...[
          TkQuiet(manage ? 'The most used first. Tap one to rename or merge it.' : 'The most used first.'),
          TkSection(
            inset: 56,
            children: [
              for (final l in list)
                TkListRow(
                  title: l.name,
                  titleLines: 3,
                  // A label is a tag, never letters like a face.
                  icon: 'b-tag',
                  amountSub: labelUses(l.uses),
                  // How often beside the one used most.
                  level: most == 0 ? 0 : l.uses / most,
                  levelAfter: 0,
                  levelColor: TkTheme.tokens(context).primary,
                  semanticsLabel: manage ? 'Rename or merge ${l.name}' : null,
                  trailing: manage ? const TkGoes() : null,
                  onTap: manage ? () => _open(l) : null,
                ),
            ],
          ),
        ],
      ],
    );
  }
}

class _RenameSheet extends StatefulWidget {
  const _RenameSheet({required this.auth, required this.label});
  final Auth auth;
  final SpendLabel label;

  @override
  State<_RenameSheet> createState() => _RenameSheetState();
}

class _RenameSheetState extends State<_RenameSheet> with TkSending {
  late final _name = TextEditingController(text: widget.label.name);

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _save() => sending(() async => (await widget.auth.api.renameSpendLabel(id: widget.label.id, body: SpendLabelName(name: _name.text.trim()))).name);

  @override
  Widget build(BuildContext context) {
    final name = _name.text.trim();
    return TkFormSheet(
      title: 'Rename ${widget.label.name}',
      crumb: 'Labels',
      fit: true,
      wrong: error,
      action: busy ? 'Saving…' : 'Rename',
      onAction: busy || name.isEmpty || name.length > 60 || name == widget.label.name ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        tkOnLine(
          TkKitField(
            label: 'Name',
            hint: 'To join it with a label you have, merge them instead.',
            child: TkTextBox(controller: _name, max: 60, title: 25),
          ),
        ),
        const TkQuiet('Reports show its spending under the new name at once.'),
      ],
    );
  }
}
