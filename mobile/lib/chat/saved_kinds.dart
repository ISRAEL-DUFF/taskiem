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
import '../kit/forms.dart' show TkSwitchRow;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/tap_area.dart' show TapArea;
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
import 'saved_runs.dart' show SavedRunsSection;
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

  /// A field's row line: what it is, and its marks.
  String _fieldLine(_FieldDraft f) => [
    [for (final (k, w) in savedFieldTypes) if (k == f.type) w].firstOrNull ?? 'Words',
    if (f.required) 'required',
    if (f.type != 'file' && (f.sensitive || f.neverShare || f.type == 'bank_account')) 'sealed',
    if (f.neverShare) 'never shared',
  ].join(' · ');

  /// One field on its own sheet: its label, what it is, its switches, and
  /// Up; the kind's sheet draws again with it.
  Future<void> _editField(_FieldDraft f) async {
    await showTkSheet<void>(
      context,
      (sheet) => StatefulBuilder(
        builder: (ctx, set) {
          void both(VoidCallback fn) {
            set(fn);
            setState(() {});
          }

          final i = _fields.indexOf(f);
          return TkFormSheet(
            title: f.label.text.trim().isEmpty ? 'A field' : f.label.text.trim(),
            action: 'Done',
            onAction: () => Navigator.of(sheet).pop(),
            children: [
              TkKitField(label: 'Label', child: TkTextBox(controller: f.label, max: 60, hint: 'Plate number')),
              TkKitField(
                label: 'What it is',
                field: false,
                child: TkPickBox(
                  label: 'What it is',
                  shown: [for (final (k, w) in savedFieldTypes) if (k == f.type) w].firstOrNull ?? 'Words',
                  onTap: () async {
                    await _pickType(f);
                    if (sheet.mounted) set(() {});
                  },
                ),
              ),
              if (f.type == 'choice') TkKitField(label: 'Its choices', hint: 'One on each line', child: TkTextBox(controller: f.options, lines: 3, max: 600, voice: false)),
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
              if (i > 0)
                Align(
                  alignment: Alignment.centerLeft,
                  child: TkTextButton(
                    label: 'Move it up',
                    semantics: 'Move ${f.label.text.trim().isEmpty ? 'field ${i + 1}' : f.label.text.trim()} up',
                    onTap: () => both(() => _fields.insert(i - 1, _fields.removeAt(i))),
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
      crumb: 'Saved',
      action: _busy ? 'Saving…' : (widget.kind == null ? 'Make it' : 'Save'),
      onAction: _busy ? null : _save,
      children: [
        if (widget.kind == null && widget.starters.isNotEmpty)
          TkFormGroup(
            title: 'Start from',
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [for (final st in widget.starters) TkSmallButton(label: st.name, onPressed: () => _start(st))],
              ),
            ],
          ),
        TkFormGroup(
          children: [TkKitField(label: 'Name of the kind', hint: 'Such as Car, Generator or Tenant', child: TkTextBox(controller: _name, max: 40))],
        ),
        // As drawn (21 December 2026): the fields as short rows, each
        // changed on its own sheet; never every switch of every field at once.
        TkSection(
          title: 'Fields',
          children: [
            for (var i = 0; i < _fields.length; i++)
              () {
                final f = _fields[i];
                final name = f.label.text.trim().isEmpty ? 'Field ${i + 1}' : f.label.text.trim();
                return TkListRow(
                  key: ObjectKey(f),
                  title: name,
                  sub: _fieldLine(f),
                  icon: 'b-note',
                  chevron: false,
                  merge: false,
                  trailing: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      TkTextButton(label: 'Change', semantics: 'Change $name', onTap: () => unawaited(_editField(f))),
                      if (_fields.length > 1)
                        TapArea(
                          child: Semantics(
                            button: true,
                            label: 'Remove $name',
                            onTap: () => setState(() => _gone.add(_fields.removeAt(_fields.indexOf(f)))),
                            excludeSemantics: true,
                            child: TkPress(
                              onTap: () => setState(() => _gone.add(_fields.removeAt(_fields.indexOf(f)))),
                              child: SizedBox(width: 36, height: 44, child: Center(child: TkIcon('b-x', size: 18, color: look.icon))),
                            ),
                          ),
                        ),
                    ],
                  ),
                );
              }(),
            if (_fields.length < 30)
              TkListRow(
                title: 'Add a field',
                icon: 'b-plus',
                accent: true,
                chevron: false,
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
        if (widget.kind != null && widget.kind!.count > 0)
          Text('Showing what a field kept sealed asks for your passkey.', style: tkText(size: 12.5, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
        if (_error != null) TkCallout(leading: TkSquare('b-warn', color: look.red), title: _error!, color: look.red),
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
  late final _name = TextEditingController(text: _x != null ? '@${_x.name}' : ((widget.startName ?? '').isEmpty ? '' : '@${widget.startName}'));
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

  @override
  Widget build(BuildContext context) {
    final x = _x;
    return TkFormSheet(
      title: x == null ? 'Save a ${widget.kind.name.toLowerCase()}' : 'Change @${x.name}',
      crumb: 'Saved',
      action: _busy ? 'Saving…' : (_uploading > 0 ? 'Checking…' : 'Save'),
      onAction: _busy || _uploading > 0 ? null : _save,
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Name to call it up by', hint: 'Such as @car or @generator', child: TkTextBox(controller: _name, max: 33, plain: true)),
            // What a box wants in its label, so it shows when the box is
            // filled too (the review, 22 December 2026).
            TkKitField(label: 'Title (how it is shown)', child: TkTextBox(controller: _title, max: 80)),
          ],
        ),
        TkFormGroup(
          children: [
            for (final f in widget.kind.fields)
              () {
                final key = f.key ?? '';
                final kept = (f.sensitive ?? false) && (_had[key] ?? '').isNotEmpty;
                // "(optional, kept sealed)" in the label; a value kept sealed
                // already says so under it.
                final more = [if (!(f.required ?? false)) 'optional', if (!kept && (f.sensitive ?? false)) 'kept sealed'];
                final label = more.isEmpty ? f.label : '${f.label} (${more.join(', ')})';
                final hint = kept ? 'Kept as ${_had[key]}: type it only to change it' : '';
                if (f.type == 'file') {
                  final m = _files[key];
                  return TkKitField(
                    label: label,
                    hint: hint.isEmpty ? null : hint,
                    field: false,
                    child: TkPickBox(label: label, shown: m == null ? 'Choose a photo or PDF' : '${m.name} · ${fileSize(m.size)}', onTap: () => _pickFile(f)),
                  );
                }
                if (f.type == 'bank_account') {
                  return TkKitField(
                    label: label,
                    hint: hint.isEmpty ? null : hint,
                    field: false,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TkPickBox(label: '${f.label}: the bank', shown: _bank[key] ?? 'Choose the bank', onTap: () => _pickBank(f)),
                        const SizedBox(height: 8),
                        TkTextBox(controller: _v[key]!, max: 14, digits: 10),
                      ],
                    ),
                  );
                }
                if (f.type == 'choice') {
                  return TkKitField(
                    label: label,
                    hint: hint.isEmpty ? null : hint,
                    field: false,
                    child: TkPickBox(label: label, shown: _v[key]!.text.isEmpty ? 'Choose' : _v[key]!.text, onTap: () => _pick(f)),
                  );
                }
                // A date is picked from a calendar, kept as 2027-03-03.
                if (f.type == 'date') {
                  final c = _v[key]!;
                  return TkKitField(
                    label: label,
                    hint: hint.isEmpty ? null : hint,
                    field: false,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        TkPickBox(label: label, shown: c.text.isEmpty ? 'Pick a date' : savedDateWords(c.text), onTap: () => unawaited(_pickDate(c))),
                        // An optional date picked can be taken away again.
                        if (!(f.required ?? false) && c.text.isNotEmpty)
                          Align(
                            alignment: Alignment.centerLeft,
                            child: TkTextButton(label: 'Clear the date', semantics: 'Clear ${f.label}', onTap: () => setState(c.clear)),
                          ),
                      ],
                    ),
                  );
                }
                return TkKitField(
                  label: label,
                  hint: hint.isEmpty ? null : hint,
                  child: TkTextBox(controller: _v[key]!, max: 200, money: f.type == 'money', phone: f.type == 'phone', plain: f.type == 'email'),
                );
              }(),
            TkKitField(label: 'Note (optional, for your own reference)', child: TkTextBox(controller: _note, max: 200)),
          ],
        ),
        if (_x != null && !widget.api.mine) SavedRunsSection(auth: widget.api.auth, id: _x.id),
        // One red line (the review, 22 December 2026).
        if (_error != null) Semantics(liveRegion: true, child: Text(_error!, style: tkText(size: 14, lineHeight: 1.35, color: TkTheme.tokens(context).danger))),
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

/// A made-up kind's thing in lines: each filled field, the sensitive ones
/// as [shown] gave them in full (after a passkey), else masked.
List<(String, String)> savedValueLines(SavedKind kind, SavedObject x, [Map<String, String> shown = const {}]) => [
  for (final f in kind.fields)
    if ('${x.values?[f.key] ?? ''}'.isNotEmpty) (f.label, shown[f.key] ?? savedShownValue(f, '${x.values?[f.key]}')),
];

/// A thing's details, its hidden values shown with a passkey.
Future<void> showSavedValues(BuildContext context, SavedKind kind, SavedObject x, Map<String, String> shown) => showTkSheet<void>(
  context,
  (context) => TkFormSheet(
    title: x.title,
    crumb: 'Saved',
    action: 'Done',
    onAction: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(children: [TkLines(savedValueLines(kind, x, shown))]),
    ],
  ),
);
