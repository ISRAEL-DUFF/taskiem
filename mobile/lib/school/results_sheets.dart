// Sheets on the phone (docs/spec/school-results.md 5, step R9): a
// template downloaded to fill in; a filled sheet taken from the phone's
// Files (Google Drive and iCloud are inside it), shared from WhatsApp to
// Taskiem (Android), or held in a chat (a sheet sent to the school's
// WhatsApp number, on either phone); then the plan: every problem by row
// and column with nothing saved, or what saving changes, and Save.

import 'dart:convert' show base64Encode;
import 'dart:typed_data' show Uint8List;

import 'package:file_selector/file_selector.dart';
import 'package:flutter/foundation.dart' show defaultTargetPlatform, TargetPlatform;
import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../chat/groups.dart' show askSure, pickAction, pickOneOf;
import '../kit/forms.dart' show errorWords;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_school.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../theme/look.dart';
import 'results_parts.dart';
import 'results_setup.dart' show ClassSubjectsPage;
import 'results_words.dart';
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';

typedef PickedSheet = ({String name, Uint8List bytes});

/// The phone's files, for a filled-in sheet: Excel or CSV. Tests swap it.
Future<PickedSheet?> Function() pickResultsSheet = () async {
  final x = await stepOut(
    () => openFile(
      acceptedTypeGroups: const [
        XTypeGroup(
          label: 'Excel or CSV',
          extensions: ['xlsx', 'csv'],
          mimeTypes: [xlsxType, 'text/csv', 'text/comma-separated-values', 'application/vnd.ms-excel'],
          uniformTypeIdentifiers: ['org.openxmlformats.spreadsheetml.sheet', 'public.comma-separated-values-text'],
        ),
      ],
    ),
  );
  if (x == null) return null;
  return (name: x.name, bytes: await x.readAsBytes());
};

/// Which sheet: the class sheet (every subject) or one subject's, of those
/// this person may upload. '' for the class sheet; null when put away.
Future<String?> pickWhichSheet(BuildContext context, Map<String, dynamic> c, {String? value}) async {
  final choices = [
    if (c['may_upload_class'] == true) ('', 'The class sheet', 'Every subject in one sheet'),
    for (final s in maps(c['subjects']))
      if (s['may_upload'] == true) (str(s['subject_id']), str(s['name']), s['in'] == true ? 'In · a new sheet replaces it' : 'Waiting'),
  ];
  if (choices.isEmpty) return null;
  if (choices.length == 1) return choices.single.$1;
  return pickOneOf(context, open: true, title: 'Which sheet', value: value, choices: choices);
}

/// Download a template for the class: Excel, with its students in already.
Future<void> downloadTemplate(BuildContext context, Auth auth, Map<String, dynamic> c, {String? only}) async {
  final sheet = only ?? await pickWhichSheet(context, c);
  if (sheet == null || !context.mounted) return;
  final how = await pickAction(
    context,
    title: 'Download template',
    note: 'It has the class’s students in it already: type the scores. A blank exam is absent; any other score left blank counts as 0.',
    actions: const [('xlsx', 'Excel (.xlsx)', 'b-download', false), ('csv', 'CSV', 'b-download', false)],
  );
  if (how == null || !context.mounted) return;
  final subject = maps(c['subjects']).where((s) => str(s['subject_id']) == sheet).firstOrNull;
  final term = mapOf(c['term']);
  final name = slugName('${str(c['class'])} ${subject == null ? '' : str(subject['name'])} ${termLabel(term)}', how);
  final q = Uri(queryParameters: {'format': how, if (sheet.isNotEmpty) 'subject': sheet}).query;
  await handOffFrom(context, auth, '${classPath(str(term?['id']), str(c['class_id']))}/template?$q', name, how == 'csv' ? 'text/csv' : xlsxType);
}

/// Upload a sheet for the class: which sheet, where from, then its plan.
Future<void> uploadSheet(BuildContext context, Auth auth, Map<String, dynamic> c, {String? subject, VoidCallback? onSaved}) async {
  final sheet = subject ?? await pickWhichSheet(context, c);
  if (sheet == null || !context.mounted) return;
  final picked = await takeSheet(context);
  if (picked == null || !context.mounted) return;
  final saved = await pushSchool<bool>(context, SheetPlanPage(auth: auth, c: c, subject: sheet, file: picked));
  if (saved == true) onSaved?.call();
}

/// Where a sheet comes from: the phone's Files (with Drive and iCloud in
/// it), or WhatsApp (shared to Taskiem, or saved to Files first).
Future<PickedSheet?> takeSheet(BuildContext context) async {
  final from = await pickAction(
    context,
    title: 'Take it from',
    actions: const [('files', 'Files', 'b-upload', false), ('whatsapp', 'WhatsApp', 'b-whatsapp', false)],
    note: 'Files has the sheets on this phone, in Google Drive and in iCloud.',
  );
  if (from == null || !context.mounted) return null;
  if (from == 'whatsapp') {
    final android = defaultTargetPlatform == TargetPlatform.android;
    final go = await askSure(
      context,
      title: 'A sheet from WhatsApp',
      body: android ? 'In WhatsApp, hold the sheet, tap Share and choose Taskiem: it opens here, ready to check. Or choose it in Files: WhatsApp keeps the sheets it gets under WhatsApp Documents.' : 'In WhatsApp, open the sheet, tap Share and Save to Files, then choose it in Files. A sheet sent to the school’s WhatsApp number is in its chat here: hold it and tap Upload as a results sheet.',
      ok: 'Choose from Files',
      icon: 'b-whatsapp',
    );
    if (!go || !context.mounted) return null;
  }
  try {
    final x = await pickResultsSheet();
    if (x == null || !context.mounted) return null;
    return checkedSheet(context, x);
  } on Object catch (e) {
    if (context.mounted) said(context, errorWords(e), error: true);
    return null;
  }
}

/// A sheet the server could take: Excel or CSV, up to 2 MB; else said.
PickedSheet? checkedSheet(BuildContext context, PickedSheet x) {
  if (!isSheetName(x.name)) {
    said(context, 'Choose an Excel (.xlsx) or CSV file', error: true);
    return null;
  }
  if (x.bytes.length > maxSheetBytes) {
    said(context, 'That file is over 2 MB: a class’s sheet is much smaller', error: true);
    return null;
  }
  return x;
}

/// What a sheet must have put right, a row each: where, and why.
List<Widget> problemRows(List<Map<String, dynamic>> problems, int total) => [
  for (final p in problems) TkListRow(title: problemWhere(p).isEmpty ? 'The sheet' : problemWhere(p), titleLines: 2, sub: str(p['why']), icon: 'b-alert', subLines: 5),
  if (total > problems.length) TkListRow(title: 'And ${total - problems.length} more', sub: 'The same kind of thing: fix those above first', icon: 'b-alert', subLines: 3),
];

// --- The plan ---

class SheetPlanPage extends StatelessWidget {
  const SheetPlanPage({super.key, required this.auth, required this.c, required this.subject, required this.file});
  final Auth auth;
  final Map<String, dynamic> c;

  /// '' for the class sheet.
  final String subject;
  final PickedSheet file;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SheetPlanPageOpen(this));
}

class _SheetPlanPageOpen extends StatefulWidget {
  const _SheetPlanPageOpen(this.page);
  final SheetPlanPage page;

  @override
  State<_SheetPlanPageOpen> createState() => _SheetPlanPageState();
}

class _SheetPlanPageState extends State<_SheetPlanPageOpen> {
  SheetPlanPage get _page => widget.page;
  late PickedSheet _file = _page.file;
  Map<String, dynamic>? _plan;
  List<Map<String, dynamic>>? _problems;
  int _total = 0;
  String? _error;
  bool _busy = false;

  Auth get _auth => _page.auth;
  String get _path => '${classPath(str(mapOf(_page.c['term'])?['id']), str(_page.c['class_id']))}/sheets';
  String get _subjectName => maps(_page.c['subjects']).where((s) => str(s['subject_id']) == _page.subject).map((s) => str(s['name'])).firstOrNull ?? '';

  @override
  void initState() {
    super.initState();
    _send();
  }

  Map<String, String> _body([String? confirm]) => {'file_name': _file.name, 'file': base64Encode(_file.bytes), if (_page.subject.isNotEmpty) 'subject_id': _page.subject, 'confirm': ?confirm};

  Future<void> _send() async {
    setState(() => (_plan = null, _problems = null, _error = null, _busy = true));
    try {
      final p = mapOf(await _auth.transport.send('POST', _path, body: _body()));
      if (mounted) setState(() => (_plan = p, _busy = false));
    } on ApiError catch (e) {
      final list = e.body['problems'];
      if (!mounted) return;
      if (e.body['code'] == 'sheet_unreadable' && list is List && list.isNotEmpty) {
        setState(() => (_problems = maps(list), _total = kobo(e.body['total']) == 0 ? list.length : kobo(e.body['total']), _busy = false));
      } else {
        setState(() => (_error = e.message, _busy = false));
      }
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  Future<void> _again() async {
    final x = await takeSheet(context);
    if (x == null || !mounted) return;
    _file = x;
    await _send();
  }

  Future<void> _save() async {
    final p = _plan;
    if (p == null) return;
    setState(() => _busy = true);
    try {
      await _auth.transport.send('POST', _path, body: _body(str(p['hash'])));
      if (!mounted) return;
      said(context, 'Scores saved');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _plan;
    final problems = _problems;
    final changed = maps(p?['changes']).fold<int>(0, (n, c) => n + kobo(c['changed']));
    return TkPageScreen(
      title: _file.name,
      backLabel: 'Back to ${str(_page.c['class'])}',
      description: 'Taskiem reads every cell before anything is saved. Rows are matched by admission number, never by name; a blank exam is absent, but an exam column blank for everyone is an exam not in yet, and any other blank score counts as 0; a blank day, comment or rating leaves what is saved; a total or grade column is ignored, as Taskiem works them out.',
      foot: problems != null || _error != null
          ? TkCta(label: problems != null ? 'Choose the fixed file' : 'Choose another file', onTap: _again)
          : p != null
          ? TkWordsFoot(
              label: 'Another file',
              onTap: _busy ? null : _again,
              cta: TkCta(label: _busy ? 'Saving…' : (changed > 0 ? 'Save ${count(changed, 'score')}' : 'Save'), onTap: _busy ? null : _save),
            )
          : null,
      children: [
        if (_busy && p == null) const TkLoading(rows: 4, label: 'Reading the sheet…'),
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: TkLook.of(context).red), title: 'The sheet was not read', sub: _error!, subLines: 6, color: TkLook.of(context).red),
        if (problems != null) ..._problemsView(problems),
        if (p != null) ..._planView(p),
      ],
    );
  }

  List<Widget> _problemsView(List<Map<String, dynamic>> problems) {
    final adds = {
      for (final x in problems)
        if (str(x['add_subject']).isNotEmpty) str(x['add_subject']),
    };
    return [
      TkPageFigure(
        label: 'Nothing saved yet',
        labelInk: TkLook.of(context).redInk,
        end: _where,
        figure: '$_total',
        after: _total == 1 ? 'thing to fix' : 'things to fix',
        line: 'Fix ${_total == 1 ? 'it' : 'them'} in the sheet, then choose it again',
      ),
      TkSection(inset: 56, children: problemRows(problems, _total)),
      if (adds.isNotEmpty && _auth.resultsManage)
        tkOnLine(ResultsActions([
          (
            // add_subject is the subject's id (the sheet's column names it above).
            'Add ${adds.length == 1 ? 'the subject' : 'the subjects'} to ${str(_page.c['class'])}',
            'Add the subject to the class',
            () => pushSchool<void>(context, ClassSubjectsPage(auth: _auth, classId: str(_page.c['class_id']), label: str(_page.c['class']))),
          ),
        ])),
    ];
  }

  /// "SS 1 Science · Mathematics", or its class sheet.
  String get _where => '${str(_page.c['class'])} · ${_page.subject.isEmpty ? 'class sheet' : _subjectName}';

  List<Widget> _planView(Map<String, dynamic> p) {
    final changes = maps(p['changes']);
    final absent = maps(p['absent']);
    final read = maps(p['read']);
    final ignored = strs(p['ignored']);
    final extras = strs(p['extras']);
    final blank = maps(p['blank']);
    final records = maps(p['records']);
    final n = kobo(p['students']);
    return [
      TkPageFigure(
        label: _where,
        figure: '$n',
        after: n == 1 ? 'student’s scores read' : 'students’ scores read',
        line: 'Nothing to fix · ${namesLine(strs(p['subjects']), show: 3)}',
      ),
      TkSection(
        title: 'What saving changes',
        inset: 56,
        children: [
          for (final ch in changes)
            () {
              final k = kobo(ch['changed']);
              final isNew = ch['new'] == true;
              return TkListRow(
                title: str(ch['subject']),
                sub: isNew ? 'New: no scores in before' : (k == 0 ? 'The same as before' : 'Scores that change'),
                icon: isNew ? 'b-plus' : (k == 0 ? 'b-check' : 'b-swap'),
                amount: k > 0 ? '$k' : null,
              );
            }(),
          for (final a in absent) TkListRow(title: 'Missed the exam', sub: absentWords(str(a['subject']), str(p['missed_exam_counts'])), subLines: 3, icon: 'b-clock', amount: '${kobo(a['students'])}'),
          for (final s in strs(p['exam_blank'])) TkListRow(title: 'No exam scores yet', sub: '$s: the exam column is blank, so the exam is not changed. For a student who missed it, type ABS', subLines: 4, icon: 'b-clock'),
          for (final a in blank) TkListRow(title: 'A score left blank', sub: '${str(a['subject'])}, before the exam: it counts as 0', subLines: 3, icon: 'b-alert', amount: '${kobo(a['students'])}'),
          for (final r in records) TkListRow(title: '${str(r['what'])[0].toUpperCase()}${str(r['what']).substring(1)}', titleLines: 2, sub: '${recordMoves(r)} · a blank cell leaves what is saved', subLines: 3, icon: kobo(r['replaced']) > 0 ? 'b-swap' : 'b-plus'),
          if (extras.isNotEmpty && records.isEmpty) const TkListRow(title: 'Days, comments and ratings', titleLines: 2, sub: 'The same as before', icon: 'b-check'),
        ],
      ),
      if (read.isNotEmpty || ignored.isNotEmpty)
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const TkSection(title: 'How the headings were read', children: []),
            const SizedBox(height: 4),
            for (final r in read) TkBecame('“${str(r['heading'])}”', str(r['as'])),
            for (final i in ignored) TkBecame('“$i”', 'ignored', faint: true),
            if (ignored.isNotEmpty) const Padding(padding: EdgeInsets.only(top: 8), child: TkQuiet('Taskiem works out totals, grades and positions itself.')),
          ],
        ),
    ];
  }
}

// --- A sheet that came from outside (shared from WhatsApp, held in a chat) ---

class SharedSheetPage extends StatelessWidget {
  const SharedSheetPage({super.key, required this.auth, required this.file, this.from = 'WhatsApp'});
  final Auth auth;
  final PickedSheet file;

  /// Where it came from, for its line ("From WhatsApp", "From a chat").
  final String from;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SharedSheetPageOpen(this));
}

class _SharedSheetPageOpen extends StatefulWidget {
  const _SharedSheetPageOpen(this.page);
  final SharedSheetPage page;

  @override
  State<_SharedSheetPageOpen> createState() => _SharedSheetPageState();
}

class _SharedSheetPageState extends State<_SharedSheetPageOpen> {
  SharedSheetPage get _page => widget.page;
  Map<String, dynamic>? _list;
  Map<String, dynamic>? _class;
  String _term = '';
  String? _classId;
  String? _sheet;
  String? _error;

  Auth get _auth => _page.auth;
  late PickedSheet _file = _page.file;
  bool _picked = false;

  Future<void> _change() async {
    final x = await takeSheet(context);
    if (x == null || !mounted) return;
    // Another file may be another class's: what its name says is read again.
    setState(() => (_file = x, _picked = true, _classId = null, _class = null, _sheet = null));
    if (_list != null) await _guess();
  }

  String get _slug => _file.name.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '');

  @override
  void initState() {
    super.initState();
    _loadList();
  }

  Future<void> _loadList() async {
    try {
      final r = mapOf(await _auth.transport.send('GET', '$resultsApi/classes', query: {if (_term.isNotEmpty) 'term': _term}));
      if (!mounted) return;
      setState(() => (_list = r, _error = null, _term = str(mapOf(r?['term'])?['id'])));
      await _guess();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// The class its name says, longest name first ("jss-1a-…" is JSS 1A, not JSS 1).
  Future<void> _guess() async {
    final classes = maps(_list?['classes'])..sort((a, b) => str(b['class']).length.compareTo(str(a['class']).length));
    final guess = classes.where((c) => _slug.contains(str(c['class']).toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), ''))).firstOrNull;
    if (guess != null) await _pickClass(str(guess['class_id']));
  }

  Future<void> _pickClass(String id) async {
    setState(() => (_classId = id, _class = null, _sheet = null));
    // A class's id is the same in every term: the term is kept too.
    final term = _term;
    try {
      final c = mapOf(await _auth.transport.send('GET', classPath(term, id)));
      if (!mounted || _classId != id || _term != term) return;
      // The subject its name says, longest name first ("further-mathematics" is not Mathematics).
      final subjects = maps(c?['subjects']).where((s) => s['may_upload'] == true).toList()..sort((a, b) => str(b['name']).length.compareTo(str(a['name']).length));
      final guess = subjects.where((s) => _slug.contains(str(s['name']).toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), ''))).firstOrNull;
      setState(() => (_class = c, _sheet = guess != null ? str(guess['subject_id']) : (c?['may_upload_class'] == true ? '' : (subjects.length == 1 ? str(subjects.single['subject_id']) : null))));
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  String _sheetName() {
    if (_sheet == null) return 'Choose';
    if (_sheet!.isEmpty) return 'The class sheet';
    return maps(_class?['subjects']).where((s) => str(s['subject_id']) == _sheet).map((s) => str(s['name'])).firstOrNull ?? 'Choose';
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final r = _list;
    final classes = maps(r?['classes']);
    final c = _class;
    final className = classes.where((x) => str(x['class_id']) == _classId).map((x) => str(x['class'])).firstOrNull;
    final ready = c != null && _sheet != null;
    final locked = c != null && (str(c['state']) == 'approved' || str(c['state']) == 'published');
    return TkPageScreen(
      title: 'Upload a sheet',
      backLabel: 'Back',
      description: 'A sheet from outside Taskiem: say which term, class and sheet it is, and Taskiem checks every cell before anything is saved.',
      foot: TkCta(
        label: 'Check the sheet',
        onTap: ready && !locked
            ? () async {
                final saved = await pushSchool<bool>(context, SheetPlanPage(auth: _auth, c: c, subject: _sheet!, file: _file));
                if (saved == true && context.mounted) Navigator.of(context).pop(true);
              }
            : null,
      ),
      children: [
        TkListRow(
          title: _file.name,
          titleLines: 3,
          sub: '${_picked ? 'From Files' : 'From ${_page.from}'} · ${(_file.bytes.length / 1024).ceil()} KB',
          icon: 'b-file',
          trailing: TkInWords(label: 'Change', semantics: 'Choose another file', size: 15, onTap: _change),
          alsoTaps: _change,
        ),
        if (_error != null) resultsError(_error!, _loadList),
        if (r == null && _error == null) const TkLoading(rows: 3, label: 'Loading the classes…'),
        if (r != null)
          TkFormGroup(
            title: 'Where it goes',
            children: [
              TkKitField(
                label: 'Term',
                field: false,
                child: TkPickBox(
                  label: 'Term',
                  shown: termLabel(mapOf(r['term'])),
                  onTap: () async {
                    final id = await pickOneOf(
                      context,
                      open: true,
                      title: 'Term',
                      icon: 'b-term',
                      value: _term,
                      choices: [for (final x in maps(r['terms'])) (str(x['id']), termLabel(x), x['current'] == true ? 'Current' : '')],
                    );
                    if (id == null || id == _term) return;
                    setState(() => (_term = id, _list = null, _classId = null, _class = null, _sheet = null));
                    await _loadList();
                  },
                ),
              ),
              TkKitField(
                label: 'Class',
                field: false,
                child: TkPickBox(
                  label: 'Class',
                  empty: className == null,
                  shown: className ?? 'Choose',
                  onTap: () async {
                    final id = await pickOneOf(
                      context,
                      open: true,
                      title: 'Class',
                      icon: 'b-school',
                      value: _classId,
                      choices: [for (final x in classes) (str(x['class_id']), str(x['class']), stateWords[str(x['state'])] ?? '')],
                    );
                    if (id != null) await _pickClass(id);
                  },
                ),
              ),
              if (c != null)
                TkKitField(
                  label: 'Which sheet',
                  field: false,
                  child: TkPickBox(
                    label: 'Which sheet',
                    empty: _sheet == null,
                    shown: _sheetName(),
                    onTap: () async {
                      final s = await pickWhichSheet(context, c, value: _sheet);
                      if (s != null) setState(() => _sheet = s);
                    },
                  ),
                ),
            ],
          ),
        if (locked)
          TkCallout(
            leading: TkSquare('b-lock', color: look.orange),
            title: '${str(c['class'])} is ${stateWords[str(c['state'])]?.toLowerCase()}',
            sub: str(c['state']) == 'approved' ? 'Its scores are locked. To change one, send it back, or ask for a correction once it is published.' : 'Its scores are locked. A change now is a correction, asked for on the class’s page.',
            subLines: 5,
            color: look.orange,
          ),
        if (c != null && !locked && _sheet == null && pickable(c) == 0)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: 'You aren’t named to upload a sheet for ${str(c['class'])}',
            sub: 'A subject’s teacher uploads its sheet; a class sheet, whoever sets results up.',
            subLines: 4,
            color: look.orange,
          ),
      ],
    );
  }

  int pickable(Map<String, dynamic> c) => (c['may_upload_class'] == true ? 1 : 0) + maps(c['subjects']).where((s) => s['may_upload'] == true).length;
}

/// A sheet held in a chat (one sent to the school's WhatsApp number, or by
/// a colleague): fetched, then the same page as a sheet shared to Taskiem.
Future<void> uploadChatSheet(BuildContext context, Auth auth, String path, String name) async {
  try {
    final bytes = await auth.transport.bytes(path);
    if (!context.mounted) return;
    final x = checkedSheet(context, (name: name, bytes: Uint8List.fromList(bytes)));
    if (x == null) return;
    await pushSchool<bool>(context, SharedSheetPage(auth: auth, file: x, from: 'a chat'));
  } on Object catch (e) {
    if (context.mounted) said(context, errorWords(e), error: true);
  }
}
