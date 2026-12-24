// Kinds the owner makes (saved objects S1, part 5; saved-objects §4.2;
// web/src/pages/SavedKinds.tsx): the sheet that makes or changes one (its
// name and fields, or a starter to copy), the sheet that saves a thing of
// one (a field for each; sensitive ones masked and kept unless typed
// again), and a thing's hidden values once shown with a passkey.

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkSwitchRow;
import '../kit/icon.dart' show TkIcon;
import '../kit/open.dart';
import '../kit/open_money.dart' show showTkOpenSheet, TkGoes, TkQuiet;
import '../kit/mobile.dart';
import '../kit/look.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'attachments.dart' show fileSize;
import 'composer.dart' show Pickers;
import 'saved_accounts.dart' show SavedApi, cleanSavedName, savedNameProblem;
import 'saved_files.dart';
import 'saved_one.dart';
import 'saved_smart.dart' show saveOrGroup;

/// The types a field may have, as the form names them.
const savedFieldTypes = <(String, String)>[
  ('text', 'Words'),
  ('number', 'A number'),
  ('money', 'Money (₦)'),
  ('date', 'A date'),
  ('phone', 'A phone'),
  ('email', 'An email'),
  ('choice', 'A choice from a list'),
  ('place', 'A place (an address)'),
  ('bank_account', 'A bank account'),
  ('file', 'A photo or document'),
];

/// A value as a person reads it: money as naira, a date as a day; a
/// sensitive one as the server masked it.
String savedShownValue(SavedKindField f, String v) {
  if (v.startsWith('••')) return v;
  if (f.type == 'money') {
    final parts = v.split('.');
    final whole = parts.first.replaceAllMapped(RegExp(r'\B(?=(\d{3})+(?!\d))'), (_) => ',');
    return '₦$whole${parts.length > 1 ? '.${parts[1]}' : ''}';
  }
  if (f.type == 'date') {
    final d = DateTime.tryParse(v);
    if (d != null) {
      const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
      return '${d.day} ${months[d.month - 1]} ${d.year}';
    }
  }
  return v;
}

/// What is wrong with a kind in its form, or null.
String? savedKindProblem(String name, List<SavedKindField> fields) {
  if (name.trim().isEmpty) return 'Give the kind a name, such as Car or Generator.';
  if (fields.isEmpty) return 'Give the kind at least one field.';
  if (fields.length > 30) return 'A kind has up to 30 fields.';
  final seen = <String>{};
  for (final f in fields) {
    final l = f.label.trim().toLowerCase();
    if (l.isEmpty) return 'Give each field a label.';
    if (!seen.add(l)) return 'Two fields are called ${f.label.trim()}: give each its own label.';
    if (f.type == 'choice' && (f.options ?? const []).where((o) => o.trim().isNotEmpty).length < 2) return 'Give ${f.label.trim()} at least 2 choices.';
  }
  return null;
}

/// A field being written: its label and choices as typed.
class _FieldDraft {
  _FieldDraft(SavedKindField f)
    : key = f.key,
      label = TextEditingController(text: f.label),
      options = TextEditingController(text: (f.options ?? const []).join('\n')),
      type = f.type,
      required = f.required ?? false,
      sensitive = f.sensitive ?? false,
      neverShare = f.neverShare ?? false;
  final String? key;
  final TextEditingController label;
  final TextEditingController options;
  String type;
  bool required;
  bool sensitive;
  bool neverShare;

  void dispose() {
    label.dispose();
    options.dispose();
  }

  SavedKindField get field => SavedKindField(
    key: key,
    label: label.text.trim(),
    type: type,
    required: required,
    // An account is always sensitive; a file never sealed (kept apart).
    sensitive: type != 'file' && (sensitive || neverShare || type == 'bank_account'),
    neverShare: neverShare,
    options: type == 'choice' ? [for (final o in options.text.split('\n')) if (o.trim().isNotEmpty) o.trim()] : null,
  );
}

/// Make a kind, or change one. Pops the kind as saved.
class SavedKindSheet extends StatefulWidget {
  const SavedKindSheet({super.key, required this.api, this.kind, this.starters = const []});
  final SavedApi api;
  final SavedKind? kind;
  final List<SavedKindListStartersItem> starters;

  @override
  State<SavedKindSheet> createState() => _SavedKindSheetState();
}

class _SavedKindSheetState extends State<SavedKindSheet> {
  late final _name = TextEditingController(text: widget.kind?.name ?? '');
  late List<_FieldDraft> _fields = [for (final f in widget.kind?.fields ?? const [SavedKindField(label: '', type: 'text')]) _FieldDraft(f)];
  bool _busy = false;
  String? _error;

  /// The starter it was filled from.
  String _from = '';

  @override
  void initState() {
    super.initState();
    _name.addListener(() {
      if (_error != null) setState(() => _error = null);
    });
  }

  // Fields taken out of the form: their controllers let go with the sheet,
  // since the frame that drew them may still hold them.
  final _gone = <_FieldDraft>[];

  @override
  void dispose() {
    _name.dispose();
    for (final f in [..._fields, ..._gone]) {
      f.dispose();
    }
    super.dispose();
  }

  void _start(SavedKindListStartersItem st) => setState(() {
    _from = st.name;
    _name.text = st.name;
    _gone.addAll(_fields);
    _fields = [for (final f in st.fields) _FieldDraft(SavedKindField(label: f.label, type: f.type, required: f.required, sensitive: f.sensitive, neverShare: f.neverShare, options: f.options))];
  });

  /// Fields of the kind as it was that are gone from the form: their
  /// values go with them when it is saved.
  List<String> get _goneLabels {
    final k = widget.kind;
    if (k == null || k.count == 0) return const [];
    final keys = {for (final f in _fields) f.key};
    return [for (final f in k.fields) if (f.key != null && !keys.contains(f.key)) f.label];
  }

  Future<void> _pickType(_FieldDraft f) async {
    final v = await pickOneOf(context, title: 'What ${f.label.text.trim().isEmpty ? 'it' : f.label.text.trim()} is', value: f.type, choices: [for (final (k, w) in savedFieldTypes) (k, w, '')]);
    if (v != null && mounted) setState(() => f.type = v);
  }

  void _drop(_FieldDraft f) => setState(() => _gone.add(_fields.removeAt(_fields.indexOf(f))));

  /// One field on its own sheet: its label, what it is, its switches, Move
  /// it up and Remove; the kind's sheet draws again with it.
  Future<void> _editField(_FieldDraft f) async {
    await showTkOpenSheet<void>(
      context,
      (sheet) => StatefulBuilder(
        builder: (ctx, set) {
          void both(VoidCallback fn) {
            set(fn);
            setState(() {});
          }

          final i = _fields.indexOf(f);
          final called = f.label.text.trim();
          final said = called.isEmpty ? 'field ${i + 1}' : called;
          return TkFormSheet(
            title: called.isEmpty ? 'A field' : called,
            fit: true,
            crumb: _name.text.trim().isEmpty ? 'A new kind' : _name.text.trim(),
            action: 'Done',
            onAction: () => Navigator.of(sheet).pop(),
            children: [
              TkFormGroup(children: [
              TkKitField(label: 'Label', child: TkTextBox(controller: f.label, max: 60, title: 25, hint: 'Plate number')),
              TkKitField(label: 'What it is', field: false, child: TkPickBox(
                label: 'What it is',
                shown: [for (final (k, w) in savedFieldTypes) if (k == f.type) w].firstOrNull ?? 'Words',
                onTap: () async {
                  await _pickType(f);
                  if (sheet.mounted) set(() {});
                },
              )),
              if (f.type == 'choice') TkKitField(label: 'Its choices', hint: 'One on each line', child: TkTextBox(controller: f.options, lines: 3, max: 600, voice: false)),
              ]),
              TkPanel(
                inset: 12,
                children: [
                  TkSwitchRow(label: 'Required', on: f.required, onChanged: (v) => both(() => f.required = v)),
                  // A file is kept apart, never sealed; an account is always sensitive.
                  if (f.type != 'file')
                    TkSwitchRow(
                      label: 'Sensitive',
                      hint: f.type == 'bank_account' ? 'An account is always sealed' : 'Shown in full only with your passkey',
                      on: f.sensitive || f.neverShare || f.type == 'bank_account',
                      onChanged: f.neverShare || f.type == 'bank_account' ? null : (v) => both(() => f.sensitive = v),
                    ),
                  TkSwitchRow(label: 'Never share', hint: 'Kept out of anything you share', on: f.neverShare, onChanged: (v) => both(() => f.neverShare = v)),
                ],
              ),
              if (i >= 0 && _fields.length > 1)
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 4),
                  child: Wrap(
                    alignment: WrapAlignment.spaceBetween,
                    spacing: 16,
                    children: [
                      if (i > 0)
                        TkInWords(label: 'Move it up', semantics: 'Move $said up', flush: true, room: const EdgeInsets.symmetric(vertical: 8), onTap: () => both(() => _fields.insert(i - 1, _fields.removeAt(i))))
                      else
                        const SizedBox.shrink(),
                      TkInWords(
                        label: 'Remove this field',
                        semantics: 'Remove $said',
                        flush: true,
                        danger: true,
                        room: const EdgeInsets.symmetric(vertical: 8),
                        onTap: () {
                          Navigator.of(sheet).pop();
                          _drop(f);
                        },
                      ),
                    ],
                  ),
                ),
            ],
          );
        },
      ),
    );
    if (mounted) setState(() {});
  }

  Future<void> _save() async {
    final fields = [for (final f in _fields) f.field];
    final problem = savedKindProblem(_name.text, fields);
    if (problem != null) return setState(() => _error = problem);
    setState(() => (_busy = true, _error = null));
    try {
      final body = SavedKindIn(name: _name.text.trim(), fields: fields);
      final k = widget.kind == null ? await widget.api.addKind(body) : await widget.api.changeKind(widget.kind!.id, body);
      if (mounted) Navigator.of(context).pop(k);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_busy = false, _error = e.has('name_taken') ? 'You have a kind by that name: choose another.' : e.message));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TkFormSheet(
      title: widget.kind == null ? 'Make a kind' : 'Change ${widget.kind!.name}',
      fit: true,
      crumb: 'Saved',
      action: _busy ? 'Saving…' : (widget.kind == null ? 'Make it' : 'Save'),
      onAction: _busy ? null : _save,
      wrong: _error,
      children: [
        TkFormGroup(children: [
        if (widget.kind == null && widget.starters.isNotEmpty)
          TkKitField(
            label: 'Start from',
            field: false,
            child: TkChoiceChips<String>(
              label: 'Start from',
              chips: [for (final st in widget.starters) (st.name, st.name)],
              on: _from,
              onPick: (v) => _start(widget.starters.firstWhere((st) => st.name == v)),
            ),
          ),
        TkKitField(label: 'Name of the kind', hint: 'Such as Car, Generator or Tenant', child: TkTextBox(controller: _name, max: 40, title: 25, hint: 'Car')),
        ]),
        // As drawn (21 December 2026): the fields as short rows, each
        // changed on its own sheet; never every switch of every field at once.
        TkSection(
          title: 'Fields',
          count: _fields.length,
          inset: 56,
          children: [
            for (var i = 0; i < _fields.length; i++)
              () {
                final f = _fields[i];
                final name = f.label.text.trim().isEmpty ? 'Field ${i + 1}' : f.label.text.trim();
                final line = savedFieldLine(f.field);
                return TkListRow(
                  key: ObjectKey(f),
                  title: name,
                  titleLines: 2,
                  sub: line,
                  icon: savedFieldIcon(f.field),
                  trailing: const TkGoes(),
                  semanticsLabel: 'Change $name, $line',
                  onTap: () => unawaited(_editField(f)),
                );
              }(),
            if (_fields.length < 30)
              TkListRow(
                title: 'Add a field',
                icon: 'b-plus',
                accent: true,
                onTap: () {
                  final f = _FieldDraft(const SavedKindField(label: '', type: 'text'));
                  setState(() => _fields.add(f));
                  unawaited(_editField(f));
                },
              ),
          ],
        ),
        if (_goneLabels.isNotEmpty)
          TkCallout(
            leading: TkSquare('b-warn', color: look.orange),
            title: 'Saving deletes what your saved things hold in ${_goneLabels.join(', ')}',
            color: look.orange,
          ),
        if (widget.kind != null && widget.kind!.count > 0) const TkQuiet('Showing what a field kept sealed asks for your passkey.'),
      ],
    );
  }
}

/// Save a thing of a made-up kind, or change one. Pops true when saved.
class SavedCustomSheet extends StatefulWidget {
  const SavedCustomSheet({super.key, required this.api, required this.kind, this.thing, this.startName, this.pickers = const Pickers()});
  final SavedApi api;

  /// Where a file field's photo or document comes from.
  final Pickers pickers;
  final SavedKind kind;
  final SavedObject? thing;

  /// A name to begin with (Save "@car"… in the picker).
  final String? startName;

  @override
  State<SavedCustomSheet> createState() => _SavedCustomSheetState();
}

class _SavedCustomSheetState extends State<SavedCustomSheet> {
  late final SavedObject? _x = widget.thing;
  late final Map<String, String> _had = {for (final e in (_x?.values ?? const {}).entries) e.key: '${e.value}'};
  late final _name = SavedNameBox(_x?.name ?? widget.startName ?? '');
  late final _title = TextEditingController(text: _x?.title ?? '');
  late final _note = TextEditingController(text: _x?.details.note ?? '');
  // Sensitive values start empty: typed again only to change them.
  late final Map<String, TextEditingController> _v = {
    for (final f in widget.kind.fields) f.key ?? '': TextEditingController(text: (f.sensitive ?? false) ? '' : (_had[f.key ?? ''] ?? '')),
  };
  // A bank account field's bank, chosen by name; a file field's file.
  final _bank = <String, String>{};
  late final Map<String, SavedFileMeta> _files = {
    for (final e in (widget.thing?.files ?? const <String, dynamic>{}).entries) e.key: savedFileMetaOf((e.value as Map).cast<String, dynamic>()),
  };
  bool _busy = false;
  // A file field's photo or document being checked: Save waits.
  int _uploading = 0;
  String? _error;

  @override
  void initState() {
    super.initState();
    for (final c in [_name, _title, ..._v.values]) {
      c.addListener(() {
        if (_error != null) setState(() => _error = null);
      });
    }
  }

  Future<void> _pickBank(SavedKindField f) async {
    try {
      final b = await widget.api.banks();
      if (!mounted) return;
      final v = await pickOneOf(context, title: '${f.label}: the bank', value: _bank[f.key ?? ''], searchHint: 'Find the bank', choices: [for (final x in b.banks) (x.name, x.name, '')]);
      if (v != null && mounted) setState(() => _bank[f.key ?? ''] = v);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _pickFile(SavedKindField f) async {
    setState(() => _uploading++);
    try {
      final m = await pickSavedFile(context, widget.api.auth, widget.api.mine, widget.pickers);
      if (m != null && mounted) setState(() => (_files[f.key ?? ''] = m, _v[f.key ?? '']!.text = m.id));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted) setState(() => _uploading--);
    }
  }

  /// A field's value as it is sent: a bank account's bank and number.
  String _valueOf(SavedKindField f) {
    final key = f.key ?? '';
    final v = _v[key]!.text.trim();
    if (f.type != 'bank_account') return v;
    final digits = v.replaceAll(RegExp(r'\D'), '');
    final bank = _bank[key] ?? '';
    return bank.isEmpty || digits.isEmpty ? '' : '$bank · $digits';
  }

  @override
  void dispose() {
    for (final c in [_name, _title, _note, ..._v.values]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _pick(SavedKindField f) async {
    final c = _v[f.key ?? '']!;
    final v = await pickOneOf(context, title: f.label, value: c.text, choices: [for (final o in f.options ?? const <String>[]) (o, o, '')]);
    if (v != null && mounted) setState(() => c.text = v);
  }

  Future<void> _save() async {
    final x = _x;
    String? problem = savedNameProblem(_name.text) ?? (_title.text.trim().isEmpty ? 'Give it a title, like My car.' : null);
    for (final f in widget.kind.fields) {
      final key = f.key ?? '';
      if (problem == null && (f.required ?? false) && _valueOf(f).isEmpty && !(x != null && (_had[key] ?? '').isNotEmpty)) {
        problem = '${f.label} is needed.';
      }
    }
    // An account half filled (a bank and no number, or a number and no
    // bank) is said, not left out.
    for (final f in widget.kind.fields) {
      final key = f.key ?? '';
      if (problem != null || f.type != 'bank_account') continue;
      final digits = _v[key]!.text.replaceAll(RegExp(r'\D'), '');
      final bank = _bank[key] ?? '';
      if ((bank.isEmpty) != (digits.isEmpty) || (digits.isNotEmpty && digits.length != 10)) {
        problem = '${f.label}: choose the bank and type its 10-digit account number.';
      }
    }
    if (problem != null) return setState(() => _error = problem);
    final values = <String, dynamic>{};
    for (final f in widget.kind.fields) {
      final key = f.key ?? '';
      final v = _valueOf(f);
      if (v.isNotEmpty) {
        values[key] = v;
      } else if (x != null && !(f.sensitive ?? false) && (_had[key] ?? '').isNotEmpty) {
        values[key] = null;
      }
    }
    setState(() => (_busy = true, _error = null));
    try {
      final body = SavedObjectIn(
        name: cleanSavedName(_name.text),
        title: _title.text.trim(),
        kind: x == null ? 'custom' : null,
        kindId: x == null ? widget.kind.id : null,
        values: values,
        note: _note.text.trim(),
      );
      if (x == null) {
        await saveOrGroup(context, widget.api, body);
      } else {
        // Changing an account in it asks for a passkey (saved.change).
        await widget.api.withPasskey((p) => widget.api.change(x.id, p == null ? body : SavedObjectIn(name: body.name, title: body.title, values: body.values, note: body.note, passkey: p)));
      }
      if (mounted) Navigator.of(context).pop(true);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_busy = false, _error = e.has('name_taken') ? 'That name is taken: choose another.' : e.message));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = sayFailure(e)));
    }
  }

  /// One of the kind's own fields. What is left out may be: "(optional)";
  /// one kept sealed has its lock, and what it is kept as under it.
  Widget _field(SavedKindField f) {
    final key = f.key ?? '';
    final sealed = f.sensitive ?? false;
    final kept = sealed && (_had[key] ?? '').isNotEmpty;
    final needed = f.required ?? false;
    final label = needed ? f.label : '${f.label} (optional)';
    final hint = kept ? 'Kept as ${savedMasked(_had[key]!)}' : null;
    final blank = kept ? 'Type it only to change it' : (sealed ? 'Kept sealed' : (needed ? 'Needed' : null));
    final lock = sealed ? Semantics(label: 'Kept sealed', child: TkIcon('b-lock', size: 19, stroke: 1.8, color: TkTheme.tokens(context).muted)) : null;
    Widget under(Widget box) => TkKitField(label: label, hint: hint ?? (sealed ? 'Kept sealed' : null), field: false, picks: true, child: box);
    final c = _v[key]!;
    return switch (f.type) {
      'file' => () {
        final m = _files[key];
        return under(TkPickBox(label: label, shown: m == null ? 'Choose a photo or PDF' : '${m.name} · ${fileSize(m.size)}', empty: m == null, onTap: () => _pickFile(f)));
      }(),
      'bank_account' => Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkKitField(
            label: '${f.label}: the bank${needed ? '' : ' (optional)'}',
            field: false,
            child: TkPickBox(label: '${f.label}: the bank', shown: _bank[key] ?? 'Choose the bank', empty: _bank[key] == null, onTap: () => _pickBank(f)),
          ),
          const SizedBox(height: 12),
          TkKitField(label: '${f.label}: the account number', hint: hint, child: TkTextBox(controller: c, max: 14, digits: 10, hint: kept ? blank : '10 digits', end: lock)),
        ],
      ),
      'choice' => under(TkPickBox(label: label, shown: c.text.isEmpty ? (kept ? 'Choose only to change it' : 'Choose') : c.text, empty: c.text.isEmpty, onTap: () => _pick(f))),
      // A date is picked from a calendar, kept as 2027-03-03.
      'date' => under(SavedDateBox(label: label, what: f.label, value: c.text, hint: kept ? 'Pick one only to change it' : 'Pick a date', onPick: () => unawaited(_pickDate(c)), onClear: needed ? null : () => setState(c.clear))),
      _ => TkKitField(
        label: label,
        hint: hint,
        child: TkTextBox(controller: c, max: 200, money: f.type == 'money', phone: f.type == 'phone', email: f.type == 'email', plain: f.type == 'email', hint: blank ?? (f.type == 'email' ? 'name@example.com' : null), end: lock),
      ),
    };
  }

  @override
  Widget build(BuildContext context) {
    final x = _x;
    return TkFormSheet(
      title: x == null ? 'Save a ${widget.kind.name.toLowerCase()}' : 'Change @${x.name}',
      fit: true,
      crumb: 'Saved',
      action: _busy ? 'Saving…' : (_uploading > 0 ? 'Checking…' : 'Save'),
      onAction: _busy || _uploading > 0 ? null : _save,
      wrong: _error,
      children: [
        TkFormGroup(
          children: [
            savedNameField(_name, hint: 'Such as @car or @generator'),
            savedTitleField(_title),
            for (final f in widget.kind.fields) _field(f),
            savedNoteField(_note),
          ],
        ),
      ],
    );
  }

  Future<void> _pickDate(TextEditingController c) async {
    final now = DateTime.now();
    final first = DateTime(now.year - 100);
    final last = DateTime(now.year + 50);
    // A date kept from before the calendar (typed, any year) is brought
    // into its range: the calendar refuses one outside it.
    final had = DateTime.tryParse(c.text);
    final start = had == null || had.isBefore(first) || had.isAfter(last) ? now : had;
    final d = await showDatePicker(context: context, initialDate: start, firstDate: first, lastDate: last);
    if (d == null || !mounted) return;
    setState(() => c.text = '${d.year}-${'${d.month}'.padLeft(2, '0')}-${'${d.day}'.padLeft(2, '0')}');
  }
}

/// A date kept as 2027-03-03, said as "3 Mar 2027".
String savedDateWords(String iso) {
  final d = DateTime.tryParse(iso);
  if (d == null) return iso;
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return '${d.day} ${months[d.month - 1]} ${d.year}';
}
