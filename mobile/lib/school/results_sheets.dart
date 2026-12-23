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
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../theme/look.dart';
import '../theme/theme.dart';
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
  return pickOneOf(context, title: 'Which sheet', icon: 'b-note', value: value, choices: choices);
}

/// Download a template for the class: Excel, with its students in already.
Future<void> downloadTemplate(BuildContext context, Auth auth, Map<String, dynamic> c, {String? only}) async {
  final sheet = only ?? await pickWhichSheet(context, c);
  if (sheet == null || !context.mounted) return;
  final how = await pickAction(
    context,
    title: 'Download template',
    note: 'It has the class’s students in it already: type the scores only.',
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

// --- The plan ---

class SheetPlanPage extends StatefulWidget {
  const SheetPlanPage({super.key, required this.auth, required this.c, required this.subject, required this.file});
  final Auth auth;
  final Map<String, dynamic> c;

  /// '' for the class sheet.
  final String subject;
  final PickedSheet file;

  @override
  State<SheetPlanPage> createState() => _SheetPlanPageState();
}

class _SheetPlanPageState extends State<SheetPlanPage> {
  late PickedSheet _file = widget.file;
  Map<String, dynamic>? _plan;
  List<Map<String, dynamic>>? _problems;
  int _total = 0;
  String? _error;
  bool _busy = false;

  Auth get _auth => widget.auth;
  String get _path => '${classPath(str(mapOf(widget.c['term'])?['id']), str(widget.c['class_id']))}/sheets';
  String get _subjectName => maps(widget.c['subjects']).where((s) => str(s['subject_id']) == widget.subject).map((s) => str(s['name'])).firstOrNull ?? '';

  @override
  void initState() {
    super.initState();
    _send();
  }

  Map<String, String> _body([String? confirm]) => {'file_name': _file.name, 'file': base64Encode(_file.bytes), if (widget.subject.isNotEmpty) 'subject_id': widget.subject, 'confirm': ?confirm};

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
    final what = widget.subject.isEmpty ? 'Class sheet' : '$_subjectName sheet';
    return TkPageScreen(
      title: what,
      backLabel: 'Back to ${str(widget.c['class'])}',
      description: 'Taskiem reads every cell before anything is saved. Rows are matched by admission number, never by name; a blank cell is absent (ABS), never zero; a total or grade column is ignored, as Taskiem works them out.',
      foot: problems != null || _error != null
          ? TkCta(label: 'Choose another file', icon: 'b-upload', onTap: _again)
          : p != null
          ? TkCta(label: _busy ? 'Saving…' : (widget.subject.isEmpty ? 'Save these scores' : 'Save $_subjectName'), onTap: _busy ? null : _save)
          : null,
      children: [
        if (_busy && p == null) const TkLoading(rows: 4, label: 'Reading the sheet…'),
        if (_error != null) ...[ResultsTop(label: _file.name, figure: 'Not read', note: _error!)],
        if (problems != null) ..._problemsView(problems),
        if (p != null) ..._planView(p),
      ],
    );
  }

  List<Widget> _problemsView(List<Map<String, dynamic>> problems) {
    final t = TkTheme.tokens(context);
    final adds = {
      for (final x in problems)
        if (str(x['add_subject']).isNotEmpty) str(x['add_subject']),
    };
    return [
      ResultsTop(label: _file.name, figure: '${count(_total, 'thing')} to fix', note: 'Nothing was saved: fix them and upload it again'),
      TkSection(
        title: 'To fix',
        children: [
          for (final x in problems) TkListRow(title: problemWhere(x).isEmpty ? 'The sheet' : problemWhere(x), sub: str(x['why']), subColor: t.danger, icon: 'b-alert', subLines: 3),
          if (_total > problems.length) TkListRow(title: 'And ${_total - problems.length} more', sub: 'The same kind of thing: fix those above and look again', icon: 'b-alert'),
        ],
      ),
      if (adds.isNotEmpty && _auth.resultsManage)
        ResultsActions([
          (
            // add_subject is the subject's id (the sheet's column names it above).
            'Add ${adds.length == 1 ? 'the subject' : 'the subjects'} to ${str(widget.c['class'])}',
            'Add the subject to the class',
            () => pushSchool<void>(context, ClassSubjectsPage(auth: _auth, classId: str(widget.c['class_id']), label: str(widget.c['class']))),
          ),
        ]),
    ];
  }

  List<Widget> _planView(Map<String, dynamic> p) {
    final changes = maps(p['changes']);
    final absent = maps(p['absent']);
    final read = maps(p['read']);
    final ignored = strs(p['ignored']);
    final extras = strs(p['extras']);
    return [
      ResultsTop(label: _file.name, figure: count(kobo(p['students']), 'student'), note: 'Nothing to fix · ${namesLine(strs(p['subjects']), show: 3)}'),
      TkSection(
        title: 'What saving changes',
        children: [
          for (final ch in changes) TkListRow(title: str(ch['subject']), sub: changeLine(ch).split(': ').last, icon: ch['new'] == true ? 'b-plus' : 'b-note'),
          for (final a in absent) TkListRow(title: 'Missed the exam', sub: '${str(a['subject'])}: marked ABS, not zero', icon: 'b-clock', amount: '${kobo(a['students'])}'),
          if (extras.isNotEmpty) TkListRow(title: 'Also brings in', sub: namesLine(extras), icon: 'b-plus'),
        ],
      ),
      if (read.isNotEmpty || ignored.isNotEmpty)
        TkSection(
          title: 'How the headings were read',
          children: [
            for (final r in read) TkListRow(title: str(r['heading']), sub: str(r['as']), icon: 'b-check'),
            for (final i in ignored) TkListRow(title: i, sub: 'Ignored: Taskiem works it out', icon: 'b-x-ring'),
          ],
        ),
    ];
  }
}

// --- A sheet that came from outside (shared from WhatsApp, held in a chat) ---

class SharedSheetPage extends StatefulWidget {
  const SharedSheetPage({super.key, required this.auth, required this.file, this.from = 'WhatsApp'});
  final Auth auth;
  final PickedSheet file;

  /// Where it came from, for its line ("From WhatsApp", "From a chat").
  final String from;

  @override
  State<SharedSheetPage> createState() => _SharedSheetPageState();
}

class _SharedSheetPageState extends State<SharedSheetPage> {
  Map<String, dynamic>? _list;
  Map<String, dynamic>? _class;
  String _term = '';
  String? _classId;
  String? _sheet;
  String? _error;

  Auth get _auth => widget.auth;
  String get _slug => widget.file.name.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '');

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
      // The class its name says, longest name first ("jss-1a-…" is JSS 1A, not JSS 1).
      final classes = maps(r?['classes'])..sort((a, b) => str(b['class']).length.compareTo(str(a['class']).length));
      final guess = classes.where((c) => _slug.contains(str(c['class']).toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), ''))).firstOrNull;
      if (guess != null) await _pickClass(str(guess['class_id']));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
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
                final saved = await pushSchool<bool>(context, SheetPlanPage(auth: _auth, c: c, subject: _sheet!, file: widget.file));
                if (saved == true && context.mounted) Navigator.of(context).pop(true);
              }
            : null,
      ),
      children: [
        TkListRow(title: widget.file.name, sub: 'From ${widget.from} · ${(widget.file.bytes.length / 1024).ceil()} KB', icon: 'b-note'),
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
                  shown: className ?? 'Choose',
                  onTap: () async {
                    final id = await pickOneOf(
                      context,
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
            sub: 'A change now is a correction, asked for on the class’s page.',
            color: look.orange,
          ),
        if (c != null && !locked && _sheet == null && pickable(c) == 0)
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: 'You aren’t named to upload a sheet for ${str(c['class'])}',
            sub: 'A subject’s teacher uploads its sheet; a class sheet, whoever sets results up.',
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
