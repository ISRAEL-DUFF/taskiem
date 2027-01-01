// Students (docs/schools.md §4; web Schools.tsx, SchoolFamily.tsx,
// SchoolAccountParts.tsx): the list by class and status; one student with
// what is left to pay, their account number, their family, their fees,
// chasing, clearance and class history; adding one.

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure, pickOneOf;
import '../chat/invoices_page.dart' show openInvoice;
import '../chat/saved_fill.dart' show SavedButton, pickSavedPhone;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show FormProblem, errorWords, nairaKobo;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkSearchBox;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/round_actions.dart' show TkRoundAction;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkPickBox;
import '../theme/look.dart';
import '../chat/words.dart' show CardTone;
import '../kit/forms.dart' show TkSwitch;
import '../theme/theme.dart';
import 'claims.dart' show ClaimCard, claimAmountWords, claimLine;
import 'family_edit.dart';
import 'school_chasing.dart' show PromiseSheet, RemindSheet, PlanSheet;
import 'school_clearance.dart' show OverrideSheet;
import 'school_money.dart' show CashSheet, ReceiptsPage;
import 'school_setup.dart' show ImportStudentsPage;
import 'school_tab.dart' show QuietValue, pushSchool, said, schoolSheet;
import 'school_words.dart';

/// The school's classes, read once a screen (for chips and pickers).
Future<List<Map<String, dynamic>>> loadClasses(Auth auth) async => maps(mapOf(await auth.transport.send('GET', '$schoolApi/classes'))?['classes']);

/// The classes a page's filter offers: read with the page and again when
/// it is pulled down, or on the press that needs them if that failed.
mixin SchoolClasses<T extends StatefulWidget> on State<T> {
  List<Map<String, dynamic>> classes = const [];

  /// They could not be read: the filter stays, and asks again when pressed.
  bool classesFailed = false;

  /// Whether they are read; [say]: what went wrong is said.
  Future<bool> readClasses(Auth auth, {bool say = false}) async {
    try {
      final c = await loadClasses(auth);
      if (mounted) setState(() => (classes = c, classesFailed = false));
      return mounted;
    } on Object catch (e) {
      if (mounted) setState(() => classesFailed = classes.isEmpty);
      if (say && mounted) said(context, 'The classes did not load. ${errorWords(e)}', error: true);
      return false;
    }
  }

  /// The filter's own word for the class [id] ('' for all of them).
  String classWords(String id) => id.isEmpty ? 'All classes' : (classes.where((c) => str(c['id']) == id).map((c) => str(c['label'])).firstOrNull ?? 'One class');
}

// --- Students ---

class StudentsPage extends StatelessWidget {
  const StudentsPage({super.key, required this.auth, this.classId = ''});
  final Auth auth;
  final String classId;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _StudentsPageOpen(this));
}

class _StudentsPageOpen extends StatefulWidget {
  const _StudentsPageOpen(this.page);
  final StudentsPage page;

  @override
  State<_StudentsPageOpen> createState() => _StudentsPageState();
}

class _StudentsPageState extends State<_StudentsPageOpen> with SchoolClasses {
  StudentsPage get _page => widget.page;
  late String _class = _page.classId;
  String _status = 'active';
  final _q = TextEditingController();
  Timer? _typing;
  List<Map<String, dynamic>>? _students;
  int _total = 0;
  String? _error;
  bool _adding = false;

  /// The last time it was read: an answer to one before is dropped.
  int _asked = 0;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _q.addListener(() {
      _typing?.cancel();
      _typing = Timer(const Duration(milliseconds: 300), _load);
    });
    unawaited(readClasses(_auth));
    _load();
  }

  @override
  void dispose() {
    _typing?.cancel();
    _q.dispose();
    super.dispose();
  }

  Future<void> _refresh() => Future.wait([_load(), readClasses(_auth)]);

  Future<void> _load() async {
    final n = ++_asked;
    final q = {
      if (_class.isNotEmpty) 'class': _class,
      if (_status.isNotEmpty) 'status': _status,
      if (_q.text.trim().isNotEmpty) 'q': _q.text.trim(),
      'limit': '1000',
      if (_auth.mayReveal) 'reveal': 'true',
    };
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/students', query: q));
      if (mounted && n == _asked) setState(() => (_students = maps(r?['students']), _total = kobo(r?['total']), _error = null));
    } on Object catch (e) {
      if (mounted && n == _asked) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _pickClass() async {
    if (classes.isEmpty && !await readClasses(_auth, say: true) || !mounted) return;
    final v = await pickOneOf(context, open: true, title: 'Class', value: _class, choices: [('', 'All classes', ''), for (final c in classes) (str(c['id']), str(c['label']), '')]);
    if (v == null || !mounted) return;
    setState(() => _class = v);
    _load();
  }

  Future<void> _add() async {
    // A student goes in a class: without the list there is none to choose.
    if (_adding) return;
    if (classes.isEmpty) {
      _adding = true;
      final got = await readClasses(_auth, say: true);
      _adding = false;
      if (!got || !mounted) return;
    }
    final added = await showTkOpenSheet<({String id, String name})>(context, (_) => AddStudentSheet(auth: _auth, classes: classes));
    if (added == null || !mounted) return;
    said(context, '${added.name} is added');
    unawaited(_load());
    if (added.id.isNotEmpty) await pushSchool<void>(context, StudentPage(auth: _auth, id: added.id));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final s = _students;
    final manage = _auth.schoolManage;
    const pick = '#class';
    return TkPageScreen(
      title: 'Students',
      backLabel: 'Back to School',
      onRefresh: _refresh,
      action: manage
          ? Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TkHeadButton(
                  icon: 'b-upload',
                  label: 'Import students',
                  onTap: () => schoolSheet(context, ImportStudentsPage(auth: _auth)).then((_) => _load()),
                ),
                TkHeadButton(icon: 'plus', label: 'Add a student', onTap: _add),
              ],
            )
          : null,
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSearchBox(controller: _q, hint: _auth.mayReveal ? 'Admission number or name' : 'Admission number', margin: const EdgeInsets.fromLTRB(20, 4, 20, 4)),
          TkChips<String>(
            label: 'Show',
            opens: const {pick},
            chips: [if (classes.isNotEmpty || classesFailed) (pick, classWords(_class)), ('active', 'Active'), ('', 'Everyone'), ('withdrawn', 'Withdrawn'), ('graduated', 'Graduated')],
            on: _status,
            onPick: (v) {
              if (v == pick) {
                _pickClass();
                return;
              }
              setState(() => _status = v);
              _load();
            },
          ),
        ],
      ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(rows: 5, label: 'Loading students…'),
        if (s != null)
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                tkOnLine(Text('$_total ${_total == 1 ? 'student' : 'students'}${_auth.mayReveal ? '' : ' · names hidden'}', style: tkText(size: 15, color: t.muted))),
                TkSection(
                  empty: _q.text.trim().isEmpty
                      ? 'No students here yet.'
                      : (_auth.mayReveal ? 'No student matches “${_q.text.trim()}”.' : 'No admission number matches “${_q.text.trim()}”. Names are hidden from you, so a name finds nobody: ask an owner for the child’s admission number.'),
                  children: [
                    for (final x in s)
                      TkListRow(
                        title: nameOr(x),
                        sub: studentLine(x),
                        // Active is what a student is: only the others say.
                        status: str(x['status']) == 'active' ? null : (str(x['status']) == 'withdrawn' ? 'Withdrawn' : 'Graduated'),
                        onTap: () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(x['id']))).then((_) => _load()),
                      ),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}

// --- Adding one ---

class AddStudentSheet extends StatefulWidget {
  const AddStudentSheet({super.key, required this.auth, required this.classes});
  final Auth auth;
  final List<Map<String, dynamic>> classes;

  @override
  State<AddStudentSheet> createState() => _AddStudentSheetState();
}

class _AddStudentSheetState extends State<AddStudentSheet> with TkSending {
  final _name = TextEditingController();
  final _adm = TextEditingController();
  final _gName = TextEditingController();
  final _gPhone = TextEditingController();
  final _gEmail = TextEditingController();
  final _gRel = TextEditingController();
  String _classId = '';
  DateTime? _born;

  @override
  void initState() {
    super.initState();
    for (final c in [_name, _adm, _gName, _gPhone]) {
      c.addListener(() => setState(() {}));
    }
    if (widget.classes.isNotEmpty) _classId = str(widget.classes.first['id']);
  }

  @override
  void dispose() {
    for (final c in [_name, _adm, _gName, _gPhone, _gEmail, _gRel]) {
      c.dispose();
    }
    super.dispose();
  }

  /// A saved person's or place's phone as the guardian's (saved objects
  /// §6.4): the phone only, one picker at a time.
  bool _picking = false;
  Future<void> _phoneFromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final v = await pickSavedPhone(context, widget.auth);
      if (v != null && mounted) _gPhone.text = v;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  /// The family of a brother or sister they join, in place of a new guardian.
  Map<String, dynamic>? _family;

  bool get _ready => _name.text.trim().isNotEmpty && _adm.text.trim().isNotEmpty && _classId.isNotEmpty;

  Future<void> _save() => sending(() async {
    final name = _name.text.trim();
    final r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/students', body: {
      'name': name,
      'admission_number': _adm.text.trim(),
      'class_id': _classId,
      if (_born != null) 'date_of_birth': dayKey(_born!),
      if (_family != null)
        'family_id': str(_family!['id'])
      else if (_gName.text.trim().isNotEmpty || _gPhone.text.trim().isNotEmpty)
        'guardians': [
          {
            'name': _gName.text.trim(),
            'phone': _gPhone.text.trim(),
            if (_gEmail.text.trim().isNotEmpty) 'email': _gEmail.text.trim(),
            if (_gRel.text.trim().isNotEmpty) 'relationship': _gRel.text.trim(),
          },
        ],
    }));
    return (id: str(r?['id']).isEmpty ? str(mapOf(r?['student'])?['id']) : str(r?['id']), name: name);
  });

  Future<void> _relationship() async {
    final v = await pickRelationship(context, _gRel.text.trim());
    if (v != null && mounted) _gRel.text = v;
  }

  @override
  Widget build(BuildContext context) {
    final className = widget.classes.where((c) => str(c['id']) == _classId).map((c) => str(c['label'])).firstOrNull;
    return TkFormSheet(
      fit: true,
      title: 'Add a student',
      wrong: error,
      action: busy ? 'Adding…' : 'Add the student',
      onAction: busy || !_ready ? null : _save,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Name', child: TkTextBox(controller: _name, max: 120)),
            TkTwoFields(
              wide: 1.2,
              TkKitField(label: 'Admission number', child: TkTextBox(controller: _adm, max: 40, voice: false)),
              TkKitField(
                label: 'Class',
                field: false,
                child: TkPickBox(
                  label: 'Class',
                  shown: className ?? 'Choose…',
                  empty: className == null,
                  onTap: () async {
                    final v = await pickOneOf(context, open: true, title: 'Class', value: _classId, choices: [for (final c in widget.classes) (str(c['id']), str(c['label']), '')]);
                    if (v != null && mounted) setState(() => _classId = v);
                  },
                ),
              ),
            ),
            TkKitField(
              label: 'Date of birth (optional)',
              field: false,
              child: TkPickBox(
                label: 'Date of birth',
                icon: 'b-calendar',
                shown: _born == null ? 'Choose a day' : '${dayWords(dayKey(_born!), weekday: false)} ${_born!.year}',
                empty: _born == null,
                onTap: () async {
                  final now = DateTime.now();
                  final d = await showDatePicker(context: context, initialDate: _born ?? DateTime(now.year - 10), firstDate: DateTime(now.year - 30), lastDate: now);
                  if (d != null && mounted) setState(() => _born = d);
                },
              ),
            ),
          ],
        ),
        if (_family != null)
          TkSection(
            title: 'Family',
            children: [
              TkListRow(
                title: maps(_family!['guardians']).map((g) => str(g['name'])).where((x) => x.isNotEmpty).join(' and '),
                titleLines: 3,
                sub: 'With ${childrenWords(_family!)}',
                subLines: 3,
                trailing: TkInWords(label: 'Take off', semantics: 'Take this family off: a new one', size: 15, onTap: busy ? null : () => setState(() => _family = null)),
              ),
            ],
          )
        else ...[
        tkOnLine(TkWordsLine(bottom: 0, TkInWords(label: 'A brother or sister is here already', size: 15.5, flush: true, onTap: busy ? null : () => schoolSheet(context, JoinFamilySheet(auth: widget.auth, onFound: (f) => setState(() => _family = f)))))),
        TkFormGroup(
          title: 'Guardian',
          children: [
            TkKitField(label: 'Name', child: TkTextBox(controller: _gName, max: 120)),
            TkKitField(
              label: 'Phone',
              hint: 'A family is the guardians with one phone.',
              child: TkTextBox(controller: _gPhone, phone: true, end: SavedButton(semantics: 'Pick a saved phone number for the guardian', picking: _picking, busy: busy, onPressed: _phoneFromSaved)),
            ),
            TkTwoFields(
              wide: 1.2,
              TkKitField(label: 'Email (optional)', child: TkTextBox(controller: _gEmail, plain: true)),
              TkKitField(
                label: 'Relationship',
                child: TkTextBox(controller: _gRel, max: 30, voice: false, end: TkInWords(label: 'Choose', semantics: 'Choose a relationship', icon: 'b-caret', onTap: _relationship)),
              ),
            ),
          ],
        ),
        ],
      ],
    );
  }
}

// --- Correcting one ---

/// A student's name, admission number or date of birth, put right. Only what
/// changed is sent; a name hidden from this person starts empty, and left
/// empty stays as it is (the web's CorrectStudent).
class CorrectStudentSheet extends StatefulWidget {
  const CorrectStudentSheet({super.key, required this.auth, required this.student});
  final Auth auth;
  final Map<String, dynamic> student;

  @override
  State<CorrectStudentSheet> createState() => _CorrectStudentSheetState();
}

class _CorrectStudentSheetState extends State<CorrectStudentSheet> with TkSending {
  bool get _shown => widget.auth.mayReveal;
  late final String _wasName = _shown ? str(widget.student['name']) : '';
  late final String _wasAdm = str(widget.student['admission_number']);
  late final String _wasBorn = _shown ? str(widget.student['date_of_birth']) : '';
  late final _name = TextEditingController(text: _wasName);
  late final _adm = TextEditingController(text: _wasAdm);
  late DateTime? _born = DateTime.tryParse(_wasBorn);

  @override
  void initState() {
    super.initState();
    for (final c in [_name, _adm]) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    _name.dispose();
    _adm.dispose();
    super.dispose();
  }

  Map<String, dynamic> get _changes => {
    if (_name.text.trim().isNotEmpty && _name.text.trim() != _wasName) 'name': _name.text.trim(),
    if (_adm.text.trim() != _wasAdm) 'admission_number': _adm.text.trim(),
    if (_born != null && dayKey(_born!) != _wasBorn) 'date_of_birth': dayKey(_born!),
  };

  bool get _ready => _changes.isNotEmpty && _adm.text.trim().isNotEmpty && (_wasName.isEmpty || _name.text.trim().isNotEmpty);

  Future<void> _save() => sending(() async {
    await widget.auth.transport.send('PATCH', '$schoolApi/students/${Uri.encodeComponent(str(widget.student['id']))}', body: _changes);
    return 'Details corrected';
  });

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Correct the details',
    crumb: nameOr(widget.student),
    wrong: error,
    action: busy ? 'Saving…' : 'Save',
    onAction: busy || !_ready ? null : _save,
    secondUnder: true,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(label: 'Name', hint: _shown ? null : 'Hidden from you. Leave it empty to keep it.', child: TkTextBox(controller: _name, max: 120)),
          TkKitField(label: 'Admission number', child: TkTextBox(controller: _adm, max: 40, voice: false)),
          TkKitField(
            label: 'Date of birth',
            hint: 'A report card a family was already sent, and the name a bank shows on an account number, keep the old name.',
            field: false,
            child: TkPickBox(
              label: 'Date of birth',
              icon: 'b-calendar',
              shown: _born == null ? (_shown ? 'Choose a day' : 'Kept as it is') : '${dayWords(dayKey(_born!), weekday: false)} ${_born!.year}',
              empty: _born == null,
              onTap: () async {
                final now = DateTime.now();
                final d = await showDatePicker(context: context, initialDate: _born ?? DateTime(now.year - 10), firstDate: DateTime(now.year - 30), lastDate: now);
                if (d != null && mounted) setState(() => _born = d);
              },
            ),
          ),
        ],
      ),
    ],
  );
}

// --- One student ---

class StudentPage extends StatelessWidget {
  const StudentPage({super.key, required this.auth, required this.id, this.now});

  /// The clock a promise's days are counted from (a test's own).
  final DateTime Function()? now;
  final Auth auth;
  final String id;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _StudentPageOpen(this));
}

class _StudentPageOpen extends StatefulWidget {
  const _StudentPageOpen(this.page);
  final StudentPage page;

  @override
  State<_StudentPageOpen> createState() => _StudentPageState();
}

class _StudentPageState extends State<_StudentPageOpen> {
  StudentPage get _page => widget.page;
  Map<String, dynamic>? _s;
  Map<String, dynamic>? _chasing;
  Map<String, dynamic>? _fees;
  String? _noTerm;
  List<Map<String, dynamic>> _accounts = const [];

  /// The connection the school issues account numbers on now, as
  /// connector/name; '' when none is chosen.
  String _issuing = '';
  Map<String, dynamic>? _clearance;
  List<Map<String, dynamic>> _overrides = const [];
  List<Map<String, dynamic>> _discounts = const [];
  List<Map<String, dynamic>> _plans = const [];
  List<Map<String, dynamic>> _claims = const [];
  String? _error;
  bool _busy = false;

  /// The parts that could not be read, by the end of their path: said, and
  /// never shown as nothing there.
  Set<String> _missing = const {};
  String _why = '';

  Auth get _auth => _page.auth;
  String get _path => '$schoolApi/students/${Uri.encodeComponent(_page.id)}';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final missing = <String>{};
    var why = '';
    String? noTerm;
    Future<Map<String, dynamic>?> get(String part, String p) async {
      try {
        return mapOf(await _auth.transport.send('GET', p));
      } on Object catch (e) {
        // No current term: said on the green, nothing wrong.
        if (part == 'fees' && e is ApiError && e.status == 409) {
          noTerm = e.message;
          return null;
        }
        missing.add(part);
        why = errorWords(e);
        return null;
      }
    }


    try {
      final s = mapOf(await _auth.transport.send('GET', '$_path${_auth.reveal()}'));
      final id = str(mapOf(s?['student'])?['id']);
      final base = '$schoolApi/students/${Uri.encodeComponent(id.isEmpty ? _page.id : id)}';
      final got = await Future.wait([
        get('chasing', '$base/chasing'),
        get('fees', '$base/fees'),
        get('accounts', '$base/accounts${_auth.reveal()}'),
        get('clearance', '$base/clearance'),
        get('discounts', '$base/discounts'),
        get('plans', '$schoolApi/plans?status=any&student=$id'),
        get('claims', '$schoolApi/claims?status=any&student=$id'),
      ]);
      if (!mounted) return;
      setState(() {
        _s = mapOf(s?['student']);
        _chasing = got[0];
        _fees = got[1];
        _accounts = maps(got[2]?['accounts']);
        _issuing = str(got[2]?['issuing_connection']);
        _clearance = mapOf(got[3]?['clearance']);
        _overrides = maps(got[3]?['overrides']);
        _discounts = maps(got[4]?['discounts']).where((d) => d['ended_at'] == null).toList();
        _plans = maps(got[5]?['plans']);
        _claims = maps(got[6]?['claims']);
        _noTerm = noTerm;
        _missing = missing;
        _why = why;
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// A clearance given by hand taken back, asked first.
  Future<void> _withdraw(Map<String, dynamic> o) async {
    final name = nameOr(_s!);
    if (!await askSure(context, title: 'Withdraw the clearance?', body: '$name goes back to where the fees say.', ok: 'Withdraw it', cancel: 'Keep it', danger: true, icon: 'b-shield') || !mounted) return;
    await _run(() => _auth.transport.send('POST', '$schoolApi/clearance-overrides/${str(o['id'])}/withdraw', body: const {}), 'Clearance withdrawn');
  }

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => _busy = true);
    try {
      await f();
      if (mounted) said(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _more() async {
    final s = _s!;
    final pick = await pickOneOf(
      context,
      open: true,
      title: nameOr(s),
      note: studentLine(s),
      subLines: 2,
      icons: const {'details': 'b-note', 'class': 'b-swap', 'status': 'b-person', 'family': 'b-family'},
      choices: [
        const ('details', 'Correct the details', 'The name, admission number or date of birth'),
        const ('class', 'Move to another class', 'From today; an invoice already sent stays as it is'),
        const ('status', 'Change the status', 'Active, withdrawn or graduated'),
        if (s['family'] != null) const ('family', 'Change family', 'To a brother’s or sister’s'),
      ],
    );
    if (!mounted || pick == null) return;
    if (pick == 'details') {
      await _sheet(CorrectStudentSheet(auth: _auth, student: s));
      return;
    }
    if (pick == 'family') {
      await _sheet(JoinFamilySheet(auth: _auth, student: s));
      return;
    }
    if (pick == 'class') {
      final List<Map<String, dynamic>> classes;
      try {
        classes = await loadClasses(_auth);
      } on Object catch (e) {
        if (mounted) said(context, errorWords(e), error: true);
        return;
      }
      if (!mounted) return;
      final c = await pickOneOf(context, open: true, title: 'Move to', note: nameOr(s), value: str(s['class_id']), choices: [for (final c in classes) (str(c['id']), str(c['label']), '')]);
      if (c == null || c == str(s['class_id']) || !mounted) return;
      final to = classes.where((x) => str(x['id']) == c).map((x) => str(x['label'])).firstOrNull ?? 'the class';
      final sure = await askSure(
        context,
        title: 'Move ${nameOr(s)} to $to?',
        body: 'While a term runs, they are in $to for it at once. An invoice already made for the term stays as it is.',
        ok: 'Move',
        icon: 'b-swap',
      );
      if (sure) await _run(() => _auth.transport.send('PATCH', _path, body: {'class_id': c}), 'Moved');
    } else {
      final st = await pickOneOf(
        context,
        open: true,
        title: 'Change the status',
        note: nameOr(s),
        value: str(s['status']),
        choices: const [('active', 'Active', 'In class'), ('withdrawn', 'Withdrawn', 'Left the school'), ('graduated', 'Graduated', 'Finished here')],
      );
      if (st == null || st == str(s['status']) || !mounted) return;
      final sure = await askSure(
        context,
        title: 'Mark ${nameOr(s)} as $st?',
        body: st == 'active' ? 'They are in their class again. While a term runs, they are enrolled in it.' : 'They are not enrolled in the terms after this. What they owe stays owed, and nothing is deleted.',
        ok: 'Mark as $st',
        icon: 'b-person',
      );
      if (sure) await _run(() => _auth.transport.send('PATCH', _path, body: {'status': st}), 'Status changed');
    }
  }

  @override
  Widget build(BuildContext context) {
    final s = _s;
    final manage = _auth.schoolManage;
    final status = str(s?['status']);
    return TkPageScreen(
      title: s == null ? 'Student' : nameOr(s),
      sub: s == null ? null : [studentLine(s), if (status.isNotEmpty) status[0].toUpperCase() + status.substring(1)].join(' · '),
      backLabel: 'Back to Students',
      onRefresh: _load,
      action: s != null && manage ? TkHeadButton(icon: 'b-more', label: 'More for ${nameOr(s)}', onTap: _more) : null,
      hero: s == null ? (_error != null ? null : const TkMoneyTop(label: 'Still to pay', kobo: null)) : _green(s, manage),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(rows: 4, label: 'Loading the student…'),
        if (s != null && _missing.isNotEmpty)
          TkCallout(
            leading: TkIcon('b-alert', size: 26, stroke: 1.7, color: TkLook.of(context).redInk),
            title: _missing.contains('chasing') ? 'What is left to pay did not load' : 'Some of this did not load',
            sub: _why,
            subLines: 3,
            color: TkLook.of(context).red,
            under: true,
            button: 'Try again',
            onPressed: () => unawaited(_load()),
          ),
        if (s != null) ..._body(s),
      ],
    );
  }

  /// The green: what is left to pay this term, its invoice, whether they are
  /// cleared, and what can be done about it.
  Widget _green(Map<String, dynamic> s, bool manage) {
    final c = _chasing;
    final known = !_missing.contains('chasing');
    final inv = mapOf(_fees?['invoice']);
    final balance = kobo(c?['balance_kobo']);
    final days = kobo(c?['days_past_due']);
    final total = kobo(inv?['total_kobo']);
    final paid = kobo(inv?['paid_kobo']);
    final status = str(_clearance?['status']);
    final cleared = status.isEmpty ? '' : clearanceWord(status, str(_clearance?['reason']));
    final number = str(inv?['number']);
    final sub = [
      if (inv != null) 'of ${naira(total)} for ${str(inv['term'])}' else ?_noTerm,
      if (cleared.isNotEmpty) inv == null && _noTerm == null ? cleared : cleared.toLowerCase(),
    ].join(' · ');
    return TkMoneyTop(
      semanticsLabel: known ? 'Still to pay ${naira(balance)}' : 'Still to pay: not known, it did not load',
      label: balance > 0 || !known ? 'Still to pay' : 'Nothing to pay',
      labelInk: balance > 0 ? TkPine.late : (known ? TkPine.good : null),
      end: days > 0 ? lateWords(days) : '',
      kobo: known ? balance : null,
      sub: sub,
      children: [
        if (total > 0) ...[
          const SizedBox(height: 18),
          Builder(builder: (context) => TkProgress((paid / total).clamp(0.0, 1.0), color: TkLook.of(context).on, semanticsLabel: 'Paid of the term')),
        ],
        if (inv != null)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Builder(
              builder: (context) => Wrap(
                alignment: WrapAlignment.spaceBetween,
                spacing: 12,
                runSpacing: 6,
                children: [
                  Text('${naira(paid)} paid', style: tkText(size: 15, lineHeight: 1.35, color: TkPine.soft)),
                  if (number.isNotEmpty) TkInWords(label: number, semantics: 'Open invoice $number', size: 15, onTap: () => openInvoice(context, _auth, str(inv['invoice_id']))),
                ],
              ),
            ),
          ),
        TkPineActions(
          main: manage,
          items: [
            if (manage) TkRoundAction(icon: 'b-cash', label: 'Record cash', semantics: 'Record a payment for ${nameOr(s)}', onTap: () => _sheet(CashSheet(auth: _auth, student: s, balance: balance))),
            if (manage && balance > 0) TkRoundAction(icon: 'b-bell', label: 'Remind', semantics: 'Send a reminder', onTap: () => _sheet(RemindSheet(auth: _auth, students: [s], balances: [balance], rung: rungFor(days)))),
            if (manage && balance > 0) TkRoundAction(icon: 'b-hand', label: 'A promise', semantics: 'Record a promise to pay', onTap: () => _sheet(PromiseSheet(auth: _auth, student: s, balance: balance, now: widget.page.now))),
            TkRoundAction(icon: 'b-receipt', label: 'Receipts', semantics: 'Receipts for ${nameOr(s)}', onTap: () => pushSchool<void>(context, ReceiptsPage(auth: _auth, student: str(s['id'])))),
          ],
        ),
      ],
    );
  }

  List<Widget> _body(Map<String, dynamic> s) {
    final manage = _auth.schoolManage;
    final inv = mapOf(_fees?['invoice']);
    final c = _chasing;
    final status = str(_clearance?['status']);
    final family = mapOf(s['family']);
    final id = str(s['id']);
    // The one on the connection the school issues on now; one from before
    // stays shown, with the new one to issue.
    final now = _issuing.isEmpty ? null : _accounts.where((a) => str(a['connection']) == _issuing).firstOrNull;
    final before = _accounts.where((a) => str(a['status']) == 'issued' && str(a['connection']) != _issuing).firstOrNull;
    final account = str(now?['status']) == 'issued' ? now : (before ?? now ?? (_issuing.isEmpty ? _accounts.firstOrNull : null));
    final another = before != null && _issuing.isNotEmpty && str(now?['status']) != 'issued';
    final promises = maps(c?['promises']);
    final reminders = maps(c?['reminders']);
    final plan = mapOf(c?['plan']);
    final claims = _claims.where((c) => str(c['status']) == 'open').toList();
    final answered = _claims.where((c) => str(c['status']) != 'open').toList();
    final asked = _plans.where((p) => str(p['status']) == 'requested').toList();
    final lines = maps(_fees?['lines']);
    final optional = maps(_fees?['items']).where((i) => str(i['kind']) == 'optional').toList();
    return [
      if (account != null || (manage && !_missing.contains('accounts'))) _account(account, manage),
      if (another) _account(now, manage, another: true),
      if (family != null) _familySection(family, id, manage) else if (manage) _noFamily(s),
      if (lines.isNotEmpty || optional.isNotEmpty || _discounts.isNotEmpty || (manage && !_missing.contains('discounts')))
        TkSection(
          title: inv == null ? 'This term’s fees' : '${str(inv['term']).split(' · ').first} fees',
          inset: 56,
          lead: lines.isEmpty
              ? null
              : Padding(
                  padding: const EdgeInsets.only(bottom: 4),
                  child: TkFactLines(
                    [
                      for (final l in lines)
                        (
                          words: str(l['description']),
                          note: [
                            if (str(l['kind']) == 'optional') 'optional',
                            if (str(l['pass_through_for']).isNotEmpty) 'for ${str(l['pass_through_for'])}',
                            if (l['amendment'] == true) 'amended',
                          ].join(' · '),
                          end: naira((kobo(l['quantity']) == 0 ? 1 : kobo(l['quantity'])) * kobo(l['unit_kobo'])).replaceFirst('-', '−'),
                        ),
                    ],
                    total: naira(kobo(_fees?['total_kobo'])),
                  ),
                ),
          children: [
            if (optional.isNotEmpty)
              TkListRow(
                title: 'Optional items',
                icon: 'b-tag',
                trailing: QuietValue('${(_fees?['chosen'] as List? ?? const []).length} of ${optional.length}'),
                onTap: manage ? () => _sheet(_OptionsSheet(auth: _auth, id: id, fees: _fees!)) : null,
              ),
            if (!_missing.contains('discounts')) TkListRow(
              title: 'Discounts',
              icon: 'b-hand',
              trailing: QuietValue(_discounts.isEmpty ? 'None' : _discounts.map(_discountWords).join(', ')),
              // One ended in the sheet is gone from here however it is closed.
              onTap: () => _sheet(_DiscountsSheet(auth: _auth, id: id, discounts: _discounts, manage: manage), always: true),
            ),
          ],
        ),
      if (promises.isNotEmpty || reminders.isNotEmpty || plan != null || asked.isNotEmpty)
        TkSection(
          title: 'Chasing',
          inset: 56,
          children: [
            for (final p in asked)
              TkListRow(
                title: 'A payment plan asked for',
                sub: '${maps(p['instalments']).length} instalments · ${dayWords(str(p['created_at']))}',
                icon: 'b-plan',
                titleLines: 2,
                status: _auth.schoolApprove ? null : 'Asked',
                statusTone: CardTone.warn,
                trailing: _auth.schoolApprove ? TkInWords(label: 'Look', semantics: 'Look at the payment plan asked for', size: 15, onTap: () => _sheet(PlanSheet(auth: _auth, plan: p))) : null,
                alsoTaps: _auth.schoolApprove ? () => _sheet(PlanSheet(auth: _auth, plan: p)) : null,
              ),
            if (plan != null) _planRow(plan),
            for (final p in promises.take(3)) _promiseRow(p, manage),
            for (final r in reminders.take(3))
              TkListRow(
                title: 'Reminder ${kobo(r['rung'])}, ${rungName(kobo(r['rung'])).toLowerCase()}',
                sub: [dayWords(str(r['sent_on'])), r['nobody'] == true ? 'nobody reached' : (mapOf(r['channels'])?.keys.map((k) => const {'whatsapp': 'WhatsApp', 'sms': 'SMS', 'email': 'email'}[k] ?? k).join(', ') ?? '')].where((x) => x.isNotEmpty).join(' · '),
                icon: 'b-bell',
                amountKobo: kobo(r['balance_kobo']),
              ),
          ],
        ),
      if (_clearance != null)
        TkSection(
          title: 'Clearance',
          inset: 56,
          children: [
            () {
              final clear = status != 'cleared' && _auth.schoolApprove ? () => _sheet(OverrideSheet(auth: _auth, student: s)) : null;
              final held = _overrides.where((o) => o['in_force'] == true).toList();
              return TkListRow(
                title: clearanceWord(status, str(_clearance!['reason'])),
                sub: [
                  clearanceReasons[str(_clearance!['reason'])] ?? str(_clearance!['reason']),
                  for (final o in held) 'override until ${dayWords(str(o['ends_on']))}${str(o['created_by_name']).isEmpty ? '' : ' by ${str(o['created_by_name'])}'}${str(o['reason']).isEmpty ? '' : ': ${str(o['reason'])}'}',
                ].join(' · '),
                subLines: 4,
                icon: 'b-shield',
                trailing: clear == null ? null : TkInWords(label: 'Clear', semantics: 'Clear by override', size: 15, onTap: clear),
                alsoTaps: clear,
                // Each clearance given by hand, taken back here.
                foot: held.isEmpty || !_auth.schoolApprove
                    ? null
                    : Padding(
                        // In line with the row's words.
                        padding: const EdgeInsets.only(left: 6),
                        child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          for (final o in held)
                            () {
                              final words = held.length == 1 ? 'Withdraw the clearance' : 'Withdraw the one until ${dayWords(str(o['ends_on']), weekday: false)}';
                              return TkInWords(
                                label: words,
                                semantics: held.length == 1 ? 'Withdraw the clearance of ${nameOr(s)}' : words,
                                size: 15,
                                danger: true,
                                flush: true,
                                room: const EdgeInsets.symmetric(vertical: 13),
                                onTap: _busy ? null : () => unawaited(_withdraw(o)),
                              );
                            }(),
                        ],
                      ),
                      ),
              );
            }(),
          ],
        ),
      if (claims.isNotEmpty)
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSection(title: 'The family says it paid', count: claims.length, children: const []),
            for (final cl in claims)
              ClaimCard(
                key: ValueKey('claim card ${cl['id']}'),
                auth: _auth,
                claim: cl,
                student: false,
                onDone: (line) {
                  said(context, line);
                  _load();
                },
              ),
          ],
        ),
      if (answered.isNotEmpty)
        TkSection(
          title: 'What they said they paid, answered',
          children: [
            for (final cl in answered.take(10))
              TkListRow(
                key: ValueKey('claim answered ${cl['id']}'),
                title: claimAmountWords(cl),
                sub: [
                  claimLine(cl, student: false),
                  if (str(cl['status']) == 'dismissed' && str(cl['resolution_reason']).isNotEmpty) '${str(cl['family_note']).isEmpty ? 'why' : 'the family was told'}: ${str(cl['resolution_reason'])}',
                ].join(' · '),
                subLines: 4,
                icon: 'b-query',
                chevron: false,
                status: str(cl['status']) == 'dismissed' ? 'Dismissed' : 'Found',
                statusTone: str(cl['status']) == 'dismissed' ? CardTone.plain : CardTone.lime,
              ),
          ],
        ),
      if (maps(s['enrollments']).isNotEmpty)
        TkSection(
          title: 'Class history',
          children: [
            TkFactLines([
              for (final e in maps(s['enrollments'])) (words: '${str(e['term'])} ${str(e['session'])}', note: str(e['term_state']) == 'current' ? 'current' : '', end: str(e['class'])),
            ]),
          ],
        ),
    ];
  }

  /// The plan they are on: the next part, how many are paid, how far.
  Widget _planRow(Map<String, dynamic> plan) {
    final look = TkLook.of(context);
    final parts = maps(plan['instalments']);
    final total = parts.fold(0, (n, i) => n + kobo(i['amount_kobo']));
    final paid = kobo(plan['paid_since_kobo']);
    var sum = 0;
    final done = parts.where((i) => (sum += kobo(i['amount_kobo'])) <= paid).length;
    final state = str(plan['state']);
    return TkListRow(
      title: 'On a payment plan',
      sub: [
        if (str(plan['next_due_on']).isNotEmpty) '${naira(kobo(plan['next_amount_kobo']))} due ${dayWords(str(plan['next_due_on']))}',
        '$done of ${parts.length} paid',
      ].join(' · '),
      icon: 'b-plan',
      status: state == 'arrears' ? 'Behind' : (state == 'settled' ? 'Paid up' : 'In good standing'),
      statusTone: state == 'arrears' ? CardTone.warn : CardTone.lime,
      level: total == 0 ? null : (paid / total).clamp(0.0, 1.0),
      levelColor: look.on,
    );
  }

  Widget _promiseRow(Map<String, dynamic> p, bool manage) {
    final st = str(p['status']);
    final open = st == 'open' && manage;
    return TkListRow(
      title: 'Promised by ${dayWords(str(p['promised_on']))}',
      titleLines: 2,
      sub: ['${naira(kobo(p['balance_kobo']))} due when made', if (str(p['note']).isNotEmpty) '“${str(p['note'])}”'].join(' · '),
      subLines: 3,
      icon: 'b-hand',
      // With Withdraw at the row's end, how it stands starts the line under it.
      subStart: open ? 'Open ·' : null,
      status: st.isEmpty || open ? null : (st == 'part_paid' ? 'Part paid' : st[0].toUpperCase() + st.substring(1)),
      statusTone: st == 'missed' ? CardTone.danger : (st == 'open' || st == 'part_paid' ? CardTone.warn : (st == 'kept' ? CardTone.lime : CardTone.plain)),
      trailing: open
          ? TkInWords(
              label: 'Withdraw',
              semantics: 'Withdraw the promise',
              size: 15,
              danger: true,
              onTap: _busy ? null : () => _run(() => _auth.transport.send('POST', '$schoolApi/promises/${str(p['id'])}/withdraw', body: const {}), 'Promise withdrawn'),
            )
          : null,
    );
  }

  String _discountWords(Map<String, dynamic> d) {
    final kind = {'sibling': 'Sibling', 'staff_child': 'Staff child', 'scholarship': 'Scholarship', 'hardship': 'Hardship', 'other': 'Other'}[str(d['kind'])] ?? str(d['kind']);
    return d['percent'] != null ? '$kind ${kobo(d['percent'])}%' : '$kind ${naira(kobo(d['amount_kobo']))}';
  }

  Future<void> _sheet(Widget sheet, {bool always = false}) async {
    if ((await schoolSheet(context, sheet) || always) && mounted) await _load();
  }

  /// Their own account number: to copy, or sent to the family; one not
  /// issued yet, with what will issue it.
  Widget _account(Map<String, dynamic>? a, bool manage, {bool another = false}) {
    final t = TkTheme.tokens(context);
    final small = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final status = str(a?['status']);
    final issued = status == 'issued';
    final number = str(a?['account_number']);
    final id = str(_s?['id']);
    final grouped = number.length == 10 ? '${number.substring(0, 4)} ${number.substring(4, 7)} ${number.substring(7)}' : number;
    if (issued) {
      return tkOnLine(
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkCopyLine(
              label: 'Their account number',
              words: grouped,
              figure: 25,
              spoken: 'Account number $number',
              copy: 'Copy the account number',
              onCopy: () async {
                await Clipboard.setData(ClipboardData(text: number));
                if (mounted) said(context, 'Account number copied');
              },
            ),
            const SizedBox(height: 2),
            Text([str(a?['bank_name']), str(a?['account_name'])].where((x) => x.isNotEmpty).join(' · '), style: small),
            if (manage)
              TkWordsLine(
                top: 14,
                bottom: 0,
                TkInWords(
                  label: 'Send to the family',
                  semantics: 'Send the account number to the family',
                  size: 15.5,
                  flush: true,
                  onTap: _busy
                      ? null
                      : () => _run(() async {
                          final r = mapOf(await _auth.transport.send('POST', '$schoolApi/students/$id/account/send', body: const {}));
                          final not = notReached(r);
                          if (not != null) throw FormProblem(not);
                        }, 'Sent to the family'),
                ),
              ),
          ],
        ),
      );
    }
    final unknown = status == 'unknown';
    final button = manage && status != 'issuing'
        ? TkSmallButton(
            label: a == null ? 'Issue' : (unknown ? 'I checked: issue it again' : 'Try again'),
            semantics: a == null ? 'Issue the account number' : null,
            primary: true,
            onPressed: _busy ? null : () => _issue(id, unknown),
          )
        : null;
    final words = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(another ? 'Their new account number' : 'Their account number', style: small),
        Text(
          a == null ? 'Not issued yet' : (status == 'failed' ? 'Not issued: ${str(a['error'])}' : (unknown ? 'Check with the bank' : 'Being issued…')),
          style: tkText(size: 18, weight: 600, lineHeight: 1.35, color: t.text),
        ),
        Text(another ? 'The school issues on another connection now; the number above still works' : 'Payments into it count by themselves', style: small),
      ],
    );
    // A long button, or large text: under the words.
    final under = button != null && (unknown || MediaQuery.textScalerOf(context).scale(10) > 12);
    return tkOnLine(
      under
          ? Column(crossAxisAlignment: CrossAxisAlignment.start, children: [words, const SizedBox(height: 12), button])
          : Row(children: [Expanded(child: words), if (button != null) ...[const SizedBox(width: 12), button]]),
    );
  }

  /// Their number asked for: with a parent's BVN or NIN first where the
  /// school's payments account needs one (Flutterwave), as on the web.
  Future<void> _issue(String id, bool retry) async {
    setState(() => _busy = true);
    final Map<String, dynamic>? settings;
    try {
      settings = mapOf(await _auth.transport.send('GET', '/v1/settings/schools'));
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
      return;
    }
    if (!mounted) return;
    setState(() => _busy = false);
    if (maps(settings?['issuers']).any((i) => str(i['connection']) == _issuing && i['needs_bvn'] == true)) {
      return _sheet(ParentIDSheet(auth: _auth, student: _s!, retry: retry));
    }
    await _run(() => _auth.transport.send('POST', '$schoolApi/students/$id/account', body: {if (retry) 'retry': true}), 'Account number issued');
  }

  /// The family's page link sent; nobody reached: why, and the link to copy.
  Future<void> _sendLink(Map<String, dynamic> family) async {
    setState(() => _busy = true);
    try {
      final r = mapOf(await _auth.transport.send('POST', '$schoolApi/families/${str(family['id'])}/link', body: const {}));
      if (!mounted) return;
      if (r?['nobody'] == true) {
        await nobodyReached(context, str(r?['link']), why: r?['limited'] == true ? 'Their phone had as many messages this hour as one may get. Send it again after the hour.' : null);
      } else {
        said(context, 'The family page link is sent');
      }
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// No family yet: a guardian makes one, or they join a brother's or sister's.
  Widget _noFamily(Map<String, dynamic> s) {
    void add() => _sheet(GuardianSheet(auth: _auth, student: s));
    void join() => _sheet(JoinFamilySheet(auth: _auth, student: s));
    return TkSection(
      title: 'Family',
      inset: 56,
      children: [
        TkListRow(title: 'Add a guardian', sub: 'Nobody gets messages about this child yet', subLines: 2, icon: 'plus', onTap: add),
        TkListRow(title: 'Join a brother’s or sister’s family', titleLines: 2, icon: 'b-family', onTap: join),
      ],
    );
  }

  Widget _familySection(Map<String, dynamic> family, String self, bool manage) {
    final send = !manage || _busy ? null : () => _sendLink(family);
    final guardians = maps(family['guardians']);
    return TkSection(
      title: 'Family',
      children: [
        for (final g in guardians)
          () {
            final change = manage ? () => _sheet(GuardianSheet(auth: _auth, family: family, was: g)) : null;
            return TkListRow(
              title: str(g['name']),
              sub: [str(g['relationship']), str(g['phone'])].where((x) => x.isNotEmpty).join(' · '),
              trailing: change == null ? null : TkInWords(label: 'Change', semantics: 'Change ${str(g['name'])}', size: 15, onTap: change),
              alsoTaps: change,
            );
          }(),
        for (final o in maps(family['students']).where((x) => str(x['id']) != self))
          TkListRow(title: nameOr(o), sub: studentLine(o), trailing: const TkGoes(), onTap: () => pushSchool<void>(context, StudentPage(auth: _auth, id: str(o['id'])))),
        if (manage && guardians.length < 6)
          TkListRow(
            title: 'Add a guardian',
            sub: guardians.isEmpty ? 'Nobody gets this family’s messages yet' : '',
            subLines: 2,
            icon: 'plus',
            onTap: () => _sheet(GuardianSheet(auth: _auth, family: family)),
          ),
        if (manage)
          TkListRow(
            title: 'Send the family page link',
            sub: 'Their page: balances, account numbers, receipts; no login',
            subLines: 3,
            icon: 'b-family',
            trailing: TkInWords(label: 'Send', semantics: 'Send the family page link', size: 15, onTap: send),
            alsoTaps: send,
          ),
        if (manage)
          () {
            final stop = _busy ? null : () => stopFamilyLinks(context, _auth, family);
            return TkListRow(
              title: 'Stop the links sent',
              sub: 'If one went to a wrong number',
              icon: 'b-link',
              trailing: TkInWords(label: 'Stop', semantics: 'Stop the links sent', size: 15, danger: true, onTap: stop),
              alsoTaps: stop,
            );
          }(),
      ],
    );
  }
}

// --- A student's optional items and discounts ---

/// A parent's BVN or NIN, for a payments account that asks for one before it
/// opens a child's account number: sent once, never kept.
class ParentIDSheet extends StatefulWidget {
  const ParentIDSheet({super.key, required this.auth, required this.student, this.retry = false});
  final Auth auth;
  final Map<String, dynamic> student;
  final bool retry;

  @override
  State<ParentIDSheet> createState() => _ParentIDSheetState();
}

class _ParentIDSheetState extends State<ParentIDSheet> with TkSending {
  final _bvn = TextEditingController();
  final _nin = TextEditingController();

  @override
  void dispose() {
    _bvn.dispose();
    _nin.dispose();
    super.dispose();
  }

  Future<void> _go() async {
    final bvn = _bvn.text.trim(), nin = _nin.text.trim();
    if (bvn.isEmpty && nin.isEmpty) return setState(() => error = 'Give a parent’s BVN or NIN.');
    if ([bvn, nin].any((v) => v.isNotEmpty && v.length != 11)) return setState(() => error = 'A BVN or NIN has 11 digits.');
    await sending(() async {
      await widget.auth.transport.send(
        'POST',
        '$schoolApi/students/${str(widget.student['id'])}/account',
        body: {if (bvn.isNotEmpty) 'bvn': bvn, if (nin.isNotEmpty) 'nin': nin, if (widget.retry) 'retry': true},
      );
      return 'Account number issued';
    });
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'A parent’s BVN or NIN',
    crumb: nameOr(widget.student),
    wrong: error,
    action: busy ? 'Issuing…' : 'Issue the account number',
    onAction: busy ? null : _go,
    secondUnder: true,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(label: 'BVN', hint: '11 digits. One of the two is enough. Sent once to the bank; Taskiem does not keep it.', child: TkTextBox(controller: _bvn, digits: 11)),
          TkKitField(label: 'NIN', hint: 'Or their NIN, 11 digits.', child: TkTextBox(controller: _nin, digits: 11)),
        ],
      ),
    ],
  );
}

class _OptionsSheet extends StatefulWidget {
  const _OptionsSheet({required this.auth, required this.id, required this.fees});
  final Auth auth;
  final String id;
  final Map<String, dynamic> fees;

  @override
  State<_OptionsSheet> createState() => _OptionsSheetState();
}

class _OptionsSheetState extends State<_OptionsSheet> with TkSending {
  late final _on = {for (final c in (widget.fees['chosen'] as List? ?? const [])) c is Map ? str(c['id']) : str(c)};

  Future<void> _save() => sending(() async {
    await widget.auth.transport.send('PUT', '$schoolApi/students/${widget.id}/options', body: {'term': str(widget.fees['term_id']), 'items': _on.toList()});
    return true;
  });

  @override
  Widget build(BuildContext context) {
    final items = maps(widget.fees['items']).where((i) => str(i['kind']) == 'optional').toList();
    return TkFormSheet(
      fit: true,
      title: 'Optional items',
      crumb: 'This term',
      wrong: error,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy ? null : _save,
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSection(
          inset: 0,
          children: [
            for (final i in items)
              TkListRow(
                title: str(i['name']),
                sub: naira(kobo(i['amount_kobo'])),
                leading: const SizedBox(width: 0),
                trailing: TkSwitch(label: str(i['name']), on: _on.contains(str(i['id'])), onChanged: (v) => setState(() => v ? _on.add(str(i['id'])) : _on.remove(str(i['id'])))),
              ),
          ],
        ),
      ],
    );
  }
}

String _kindName(Map<String, dynamic> d) {
  final k = str(d['kind']).replaceAll('_', ' ');
  return k.isEmpty ? 'Discount' : k[0].toUpperCase() + k.substring(1);
}

class _DiscountsSheet extends StatefulWidget {
  const _DiscountsSheet({required this.auth, required this.id, required this.discounts, required this.manage});
  final Auth auth;
  final String id;
  final List<Map<String, dynamic>> discounts;
  final bool manage;

  @override
  State<_DiscountsSheet> createState() => _DiscountsSheetState();
}

class _DiscountsSheetState extends State<_DiscountsSheet> with TkSending {
  String _kind = 'sibling';
  bool _percent = true;
  final _value = TextEditingController();
  final _reason = TextEditingController();
  bool _changed = false;

  @override
  void initState() {
    super.initState();
    _value.addListener(() => setState(() {}));
    _reason.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _value.dispose();
    _reason.dispose();
    super.dispose();
  }

  bool get _ready {
    if (_reason.text.trim().isEmpty) return false;
    if (_percent) {
      final n = int.tryParse(_value.text.trim());
      return n != null && n > 0 && n <= 100;
    }
    return (nairaKobo(_value.text) ?? 0) > 0;
  }

  Future<void> _give() => sending(() async {
    final r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/students/${widget.id}/discounts', body: {
      'kind': _kind,
      if (_percent) 'percent': int.parse(_value.text.trim()) else 'amount_kobo': nairaKobo(_value.text),
      'reason': _reason.text.trim(),
    }));
    return str(r?['code']) == 'needs_approval' ? 'Not given yet: a second person approves it first. Until then, invoicing the term leaves them out.' : 'Discount given';
  });

  Future<void> _end(Map<String, dynamic> d) async {
    if (busy) return;
    final yes = await askSure(context, title: 'End this discount?', icon: 'b-receipt', body: 'Invoices already sent keep it. This term’s draft and later invoices are made without it. To give it back, add it again.', ok: 'End it', cancel: 'Keep it', danger: true);
    if (!yes || !mounted) return;
    setState(() => (busy = true, error = null));
    final route = ModalRoute.of(context);
    try {
      // Put away while it goes: said on the page under it.
      await keeping(widget.auth.transport.send('DELETE', '$schoolApi/students/${widget.id}/discounts/${str(d['id'])}').then<Object>((_) => mounted && (route?.isActive ?? true) ? true : 'Discount ended'));
      if (!mounted || !(route?.isActive ?? true)) return;
      setState(() => (widget.discounts.remove(d), _changed = true, busy = false));
      said(context, 'Discount ended');
    } on Object catch (e) {
      if (mounted) setState(() => (error = errorWords(e), busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    // While it sends, what came of it is told once known (showTkOpenSheet).
    void close() => Navigator.of(context).pop(busy ? null : _changed);
    return TkFormSheet(
      fit: true,
      title: 'Discounts',
      crumb: 'This student',
      wrong: error,
      action: widget.manage ? (busy ? 'Giving…' : 'Give the discount') : 'Close',
      onAction: !widget.manage ? close : (busy || !_ready ? null : _give),
      secondUnder: true,
      second: widget.manage ? 'Close' : null,
      onSecond: close,
      children: [
        TkSection(
          inset: 0,
          empty: 'No discount now.',
          children: [
            for (final d in widget.discounts)
              TkListRow(
                title: d['percent'] != null ? '${kobo(d['percent'])}% off' : '${naira(kobo(d['amount_kobo']))} off',
                sub: '${_kindName(d)} · ${str(d['reason'])}',
                subLines: 3,
                leading: const SizedBox(width: 0),
                trailing: widget.manage ? TkInWords(label: 'End', semantics: 'End this discount', size: 15, danger: true, onTap: busy ? null : () => _end(d)) : null,
              ),
          ],
        ),
        if (widget.manage)
          TkFormGroup(
            title: 'Give a discount',
            children: [
              TkChoiceChips<String>(
                label: 'Kind',
                chips: const [('sibling', 'Sibling'), ('staff_child', 'Staff child'), ('scholarship', 'Scholarship'), ('hardship', 'Hardship'), ('other', 'Other')],
                on: _kind,
                onPick: (v) => setState(() => _kind = v),
              ),
              TkChoiceChips<bool>(label: 'As', chips: const [(true, 'A percent'), (false, 'An amount')], on: _percent, onPick: (v) => setState(() => _percent = v)),
              TkKitField(
                label: _percent ? 'Percent off' : 'Amount off',
                child: _percent
                    ? TkTextBox(key: const ValueKey('percent'), controller: _value, digits: 3, figure: 31, end: Text('%', style: tkText(size: 22, color: TkTheme.tokens(context).muted)))
                    : TkTextBox(key: const ValueKey('amount'), controller: _value, money: true, prefix: '₦', hint: '0', figure: 31),
              ),
              TkKitField(label: 'Reason', hint: 'The family reads it on the invoice. At or above the owner’s amount, a second person approves it first.', child: TkTextBox(controller: _reason, max: 200)),
            ],
          ),
      ],
    );
  }
}
