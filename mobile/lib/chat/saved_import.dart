// A business's saved things from a file (saved objects S3; the server's
// POST /v1/saved/import): a CSV (or Excel's "Unicode text", UTF-16 and
// maybe tab-separated) from the phone's files, up to 256 KB, read as text
// and sent for the plan; the plan's things shown (title, @name, kind, masked
// hint, a warning, those saved already skipped) and saved with its hash, or
// the lines to put right. As the school's students are imported
// (school/school_setup.dart ImportStudentsPage).

import 'dart:async' show unawaited;
import 'dart:convert' show utf8;
import 'dart:typed_data' show Uint8List;

import 'package:file_selector/file_selector.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show showTkOpenSheet, tkOnLine, TkQuiet;
import '../kit/open_saved.dart' show TkCameOut, TkFileLine, TkFileRow;
import '../kit/open_stock.dart' show TkDashedBox;
import '../kit/sheet.dart' show TkCta, TkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'money_page.dart' show StatementPick;
import 'my_chat.dart' show sayFailure;
import 'saved_accounts.dart' show savedKinds;
import 'saved_one.dart' show SavedRow;

/// What one of a kind is called in a plan's row: the Saved page's word for
/// one, without its "a" ("Bank account", "Account with a provider").
String savedImportKind(String kind) {
  final one = savedKinds[kind]?.one;
  if (one == null) return kind;
  final w = one.replaceFirst(RegExp('^An? '), '');
  return w.isEmpty ? kind : w[0].toUpperCase() + w.substring(1);
}

/// The columns a file may have, in the order [savedImportColumns] says them.
const savedImportColumnNames = [
  'title (or name)', 'kind', 'bank', 'account_number', 'phone', 'email', 'address', 'birthday', 'street', 'area', 'landmark', 'text', 'provider', 'type', 'number', 'name_on_it', 'note',
];

/// The same columns, by what each is for.
const savedImportColumnsOf = [
  ('Each line', 'title (or name), kind'),
  ('An account', 'bank, account_number'),
  ('A person', 'phone, email, address, birthday'),
  ('A place', 'street, area, landmark'),
  ('A text', 'text'),
  ('A bill', 'provider, type, number, name_on_it'),
  ('Any', 'note'),
];

const savedImportColumns =
    'Columns it reads: title (or name), kind; bank, account_number; phone, email, address, birthday; street, area, landmark; text; provider, type, number, name_on_it; note. Up to 200 lines.';

/// The biggest file the server takes.
const savedImportMax = 256 * 1024;

/// A file's text: UTF-16 when it starts with its mark (Excel's "Unicode
/// text": FF FE little-endian, FE FF big-endian), else UTF-8 (without a
/// UTF-8 mark).
String savedImportText(Uint8List b) {
  if (b.length >= 2 && ((b[0] == 0xFF && b[1] == 0xFE) || (b[0] == 0xFE && b[1] == 0xFF))) {
    final little = b[0] == 0xFF;
    final units = <int>[
      for (var i = 2; i + 1 < b.length; i += 2) little ? b[i] | (b[i + 1] << 8) : (b[i] << 8) | b[i + 1],
    ];
    return String.fromCharCodes(units);
  }
  final s = utf8.decode(b, allowMalformed: true);
  return s.startsWith('﻿') ? s.substring(1) : s;
}

/// The phone's files, for a file of saved things: a CSV, or text with tabs.
StatementPick pickSavedFile = () async {
  final x = await stepOut(() => openFile(
    acceptedTypeGroups: const [
      XTypeGroup(
        label: 'CSV or text',
        extensions: ['csv', 'tsv', 'txt'],
        mimeTypes: ['text/csv', 'text/comma-separated-values', 'text/tab-separated-values', 'text/plain'],
        uniformTypeIdentifiers: ['public.comma-separated-values-text', 'public.tab-separated-values-text', 'public.plain-text'],
      ),
    ],
  ));
  if (x == null) return null;
  return (name: x.name, bytes: await x.readAsBytes());
};

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v is String ? v : '';

/// The business's Settings › Saved › Import from a file, in a sheet. Pops
/// true once anything was saved.
class SavedImportSheet extends StatefulWidget {
  const SavedImportSheet({super.key, required this.auth});
  final Auth auth;

  @override
  State<SavedImportSheet> createState() => _SavedImportSheetState();
}

class _SavedImportSheetState extends State<SavedImportSheet> {
  String? _name;
  String? _csv;
  // The plan and what was saved, as the server sent them: rows may carry a
  // warning and a skip, the result what was skipped, not checked, left.
  Map<String, dynamic>? _plan;
  Map<String, dynamic>? _done;
  // The 422's words and lines: nothing was saved.
  String? _refused;
  List<({int line, String message})> _problems = const [];
  String? _error;
  bool _tooBig = false;
  bool _busy = false;

  Future<Map<String, dynamic>> _send(ImportSavedRequest body) async =>
      (await widget.auth.transport.send('POST', '/v1/saved/import', body: body.toJson()) as Map).cast<String, dynamic>();

  Future<void> _pick() async {
    final f = await pickSavedFile();
    if (f == null || !mounted) return;
    final big = f.bytes.length > savedImportMax;
    setState(() => (_name = f.name, _csv = big ? null : savedImportText(f.bytes), _plan = null, _done = null, _refused = null, _problems = const [], _error = null, _tooBig = big, _busy = !big));
    if (big) return;
    try {
      final r = await _send(ImportSavedRequest(csv: _csv!));
      SavedImport.fromJson(r);
      if (mounted) setState(() => (_plan = r, _busy = false));
    } on Object catch (e) {
      if (mounted) _failed(e);
    }
  }

  void _failed(Object e) {
    if (e is ApiError && e.body['code'] == 'import_unreadable') {
      final lines = [
        for (final p in (e.body['problems'] as List?) ?? const [])
          if (p is Map) (line: (p['line'] as num?)?.toInt() ?? 0, message: '${p['message'] ?? ''}'),
      ];
      setState(() => (_refused = e.message, _problems = lines, _plan = null, _busy = false));
      return;
    }
    if (e is ApiError && e.body['code'] == 'import_changed') {
      setState(() => (_error = e.message, _plan = null, _busy = false));
      return;
    }
    setState(() => (_error = sayFailure(e), _busy = false));
  }

  Future<void> _save() async {
    final p = _plan;
    if (p == null) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = await _send(ImportSavedRequest(csv: _csv!, confirm: SavedImport.fromJson(p).hash));
      SavedImport.fromJson(r);
      if (mounted) setState(() => (_done = r, _plan = null, _busy = false));
    } on Object catch (e) {
      if (mounted) _failed(e);
    }
  }

  /// Every column a file may have, by what each is for.
  Future<void> _columns() => showTkOpenSheet<void>(
    context,
    (sheet) => TkFormSheet(
      title: 'Columns it reads',
      fit: true,
      crumb: 'Import from a file',
      action: 'Done',
      onAction: () => Navigator.of(sheet).pop(),
      children: [
        TkPanel(
          inset: 12,
          children: [
            for (final (what, names) in savedImportColumnsOf)
              MergeSemantics(
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(4, 13, 4, 13),
                  child: Builder(
                    builder: (context) {
                      final whose = Text(what, style: tkText(size: 16, weight: 550, lineHeight: 1.4, color: TkTheme.tokens(context).text));
                      final columns = Text(names, style: tkText(size: 15.5, lineHeight: 1.45, color: TkTheme.tokens(context).muted));
                      // With large text one under the other: "account_number"
                      // is one word.
                      if (MediaQuery.textScalerOf(context).scale(10) > 14) return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [whose, columns]);
                      return Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [Expanded(flex: 10, child: whose), const SizedBox(width: 12), Expanded(flex: 19, child: columns)],
                      );
                    },
                  ),
                ),
              ),
          ],
        ),
        const TkQuiet('Up to 200 lines.'),
      ],
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    if (_done case final done?) return _result(context, done);
    final raw = _plan;
    final p = raw == null ? null : SavedImport.fromJson(raw);
    final rows = [
      for (final x in _maps(raw?['rows'])) (row: SavedImportRowsItem.fromJson(x), warning: _str(x['warning']).trim(), skip: x['skip'] == true),
    ];
    // What Save saves: the rows not saved already.
    final fresh = [for (final r in rows) if (!r.skip) r];
    final had = [for (final r in rows) if (r.skip) r];
    final n = fresh.length;
    final String action;
    final VoidCallback? onAction;
    if (_busy) {
      (action, onAction) = (p != null ? 'Saving…' : 'Checking…', null);
    } else if (p != null) {
      (action, onAction) = n == 0 ? ('Nothing new to save', null) : ('Save $n ${n == 1 ? 'thing' : 'things'}', _save);
    } else {
      (action, onAction) = (_name == null ? 'Choose a file' : 'Choose another file', _pick);
    }
    final wrong = _refused ?? _error;
    Widget row(({SavedImportRowsItem row, String warning, bool skip}) r) => SavedRow(
      key: ValueKey('import ${r.row.line}'),
      kind: r.row.kind,
      title: r.row.title,
      name: r.row.name,
      hint: r.skip ? 'skipped' : [savedImportKind(r.row.kind), if (r.row.hint.isNotEmpty) r.row.hint].join(' · '),
      warning: r.skip ? '' : r.warning,
    );
    return TkFormSheet(
      title: 'Import from a file',
      fit: true,
      crumb: 'Saved',
      action: action,
      onAction: onAction,
      second: 'Not now',
      onSecond: () => Navigator.of(context).pop(false),
      children: [
        if (_name == null) ...[
          TkDashedBox(label: 'Choose a CSV file', onTap: _busy ? null : _pick),
          const TkQuiet('A CSV whose first line names the columns, up to 256\u00A0KB.'),
        ] else
          TkFileRow(
            name: _name!,
            sub: _busy && p == null
                ? 'Checking the file…'
                : _tooBig
                ? 'Too big'
                : wrong != null
                ? 'Nothing was saved'
                : p == null
                ? 'Not read yet'
                : '${p.total} ${p.total == 1 ? 'line' : 'lines'}',
            subInk: _tooBig || (wrong != null && !_busy) ? t.danger : null,
            onAct: _busy ? null : _pick,
          ),
        if (_tooBig) TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'The file is too big: up to 256 KB.', sub: 'Nothing was sent', color: look.red),
        if (wrong != null) Semantics(liveRegion: true, container: true, child: tkOnLine(Text(wrong, style: tkText(size: 16, lineHeight: 1.45, color: t.muted)))),
        if (_refused != null && _problems.isNotEmpty)
          TkSection(
            title: 'What to fix',
            count: _problems.length,
            inset: 66,
            children: [
              for (final pr in _problems.take(50)) TkFileLine(line: pr.line, words: pr.message, ink: t.danger),
              if (_problems.length > 50) Padding(padding: const EdgeInsets.fromLTRB(4, 12, 4, 12), child: Text('And ${_problems.length - 50} more lines', style: tkText(size: 15.5, color: t.muted))),
            ],
          ),
        if (fresh.isNotEmpty) TkSection(title: 'To save', count: fresh.length, children: [for (final r in fresh) row(r)]),
        if (had.isNotEmpty) TkSection(title: 'Saved already', count: had.length, children: [for (final r in had) Opacity(opacity: 0.6, child: row(r))]),
        // The columns as a row, the whole list a tap away.
        if (p == null)
          TkListRow(
            title: 'Columns it reads',
            sub: '${savedImportColumnNames.take(3).join(', ')} and ${savedImportColumnNames.length - 3} more · up to 200 lines',
            subLines: 3,
            icon: 'b-file',
            merge: false,
            semanticsLabel: savedImportColumns,
            trailing: TkInWords(label: 'See all', semantics: 'See all the columns it reads', size: 15.5, room: const EdgeInsets.symmetric(vertical: 10), onTap: () => unawaited(_columns())),
          ),
      ],
    );
  }

  /// What saving did: what was saved, what was not and why, what is still
  /// to be checked with the bank, and what was skipped.
  Widget _result(BuildContext context, Map<String, dynamic> raw) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final done = SavedImport.fromJson(raw);
    final added = done.added ?? const <String>[];
    final failed = done.failed ?? const <SavedImportFailedItem>[];
    final skipped = [for (final s in (raw['skipped'] as List?) ?? const []) if (s is String) s];
    final unchecked = [for (final u in _maps(raw['unchecked'])) (line: _int(u['line']), name: _str(u['name']), problem: _str(u['problem']))];
    final left = [for (final l in _maps(raw['left'])) (line: _int(l['line']), name: _str(l['name']))];
    final title = added.isEmpty ? 'Nothing was saved' : '${added.length} ${added.length == 1 ? 'thing' : 'things'} saved';
    final rest = [
      if (failed.isNotEmpty) '${failed.length} ${failed.length == 1 ? 'line was' : 'lines were'} not saved',
      if (left.isNotEmpty) '${left.length} not saved yet',
      if (skipped.isNotEmpty) '${skipped.length} saved already',
    ];
    Widget names(List<String> xs, Color ink) => Padding(
      padding: const EdgeInsets.fromLTRB(4, 8, 4, 4),
      child: Wrap(spacing: 18, runSpacing: 8, children: [for (final x in xs) Text('@$x', style: tkText(size: 16, weight: 600, lineHeight: 1.35, color: ink))]),
    );
    return TkSheet(
      title: title,
      head: false,
      fit: true,
      bareFooter: true,
      footer: TkCta(label: 'Done', onTap: () => Navigator.of(context).pop(added.isNotEmpty)),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 14, 16, 12),
        children: [
          TkCameOut(title, sub: rest.isEmpty ? 'From $_name' : rest.join(' · '), well: added.isNotEmpty),
          if (failed.isNotEmpty) TkSection(title: 'Not saved', count: failed.length, children: [for (final f in failed) TkFileLine(line: f.line, words: '@${f.name} · ${f.message}', ink: t.danger)]),
          if (left.isNotEmpty)
            TkSection(title: 'Not saved yet', count: left.length, lead: const TkQuiet('Send the file again.'), children: [for (final l in left) TkFileLine(line: l.line, words: '@${l.name}')]),
          if (unchecked.isNotEmpty) ...[
            TkSection(title: 'Not checked yet', count: unchecked.length, children: [for (final u in unchecked) TkFileLine(line: u.line, words: '@${u.name}${u.problem.isEmpty ? '' : ' · ${u.problem}'}', ink: look.orangeInk)]),
            const TkQuiet('Their names are checked with the bank when an owner or admin opens the Saved page.'),
          ],
          if (added.isNotEmpty) TkSection(title: 'Saved', count: added.length, children: [names(added, look.accent)]),
          if (skipped.isNotEmpty) TkSection(title: 'Saved already, skipped', count: skipped.length, children: [names(skipped, t.muted)]),
        ],
      ),
    );
  }
}
