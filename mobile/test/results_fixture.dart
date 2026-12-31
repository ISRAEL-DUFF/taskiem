// A stand-in for the school results half of the server (school-results R9),
// answering as the drawing does: Greenfield School, First term 2026/2027,
// SS 1 Science ready to check, JSS 1A published with a correction waiting.
// The shapes are the server's (web/src/lib/schoolresults.ts mirrors them).

import 'dart:convert';

import 'package:http/http.dart' as http;

http.Response _j(Object b, [int s = 200]) => http.Response(jsonEncode(b), s, headers: {'content-type': 'application/json'});

const resultsTerm = {'id': 't1', 'name': 'First term', 'session_id': 's', 'session': '2026/2027', 'current': true};
const _assessments = [{'name': 'CA1', 'max': 10}, {'name': 'CA2', 'max': 10}, {'name': 'CA3', 'max': 10}, {'name': 'Exam', 'max': 70}];

Map<String, dynamic> _sub(String id, String name, int total, String grade, {bool missed = false, int position = 1}) => {
  'subject_id': id, 'name': name, 'scores': [8, 9, 10, if (missed) null else total - 27], 'total': total, 'grade': grade, 'word': '',
  'passed': total >= 40, 'missed_exam': missed, 'counted': !missed, 'position': position,
};

Map<String, dynamic> _pupil(String id, String name, double average, int position, int passed, [List<String> missed = const []]) => {
  'student_id': id, 'name': name, 'admission_number': 'SS1/$id', 'taken': 3, 'counted': 3 - missed.length, 'passed': passed,
  'total': average * 3, 'average': average, 'position': position, 'grades': [{'grade': 'A', 'n': passed}], 'missed_exam': missed,
  'subjects': [_sub('m', 'Mathematics', average.round(), average >= 40 ? 'B' : 'F', missed: missed.contains('Mathematics')), _sub('e', 'English Language', 70, 'A'), _sub('b', 'Basic Science', 35, 'F')],
};

final _students = [
  _pupil('x', 'Chidinma Okafor', 78.6, 1, 3),
  _pupil('a', 'Amina Yusuf', 72.4, 2, 2),
  _pupil('k', 'Kelechi Umeh', 41, 3, 2, ['Mathematics']),
  _pupil('b', 'Bola Ade', 36.8, 4, 1),
];

final _subjects = [
  {'subject_id': 'm', 'name': 'Mathematics', 'teacher': {'user_id': 'u', 'name': 'Mr Okon'}, 'in': true, 'by': 'Mr Okon', 'at': '2026-12-01T09:00:00Z', 'in_class_sheet': false, 'may_upload': true},
  {'subject_id': 'e', 'name': 'English Language', 'teacher': null, 'in': true, 'by': 'Mrs Bello', 'at': '2026-12-01T09:00:00Z', 'in_class_sheet': false, 'may_upload': true},
  {'subject_id': 'b', 'name': 'Basic Science', 'teacher': null, 'in': true, 'by': 'Mrs Bello', 'at': '2026-12-01T09:00:00Z', 'in_class_sheet': false, 'may_upload': true},
];

final _results = {
  'assessments': _assessments, 'pass_mark': 40, 'positions': true, 'average': 57.2, 'ranked': 4, 'passed_all': 1, 'missed_exam': 1, 'students': _students,
  'subjects': [
    {'subject_id': 'm', 'name': 'Mathematics', 'students': 3, 'average': 64.2, 'highest': 79, 'lowest': 37, 'passed': 2},
    {'subject_id': 'e', 'name': 'English Language', 'students': 4, 'average': 70, 'highest': 70, 'lowest': 70, 'passed': 4},
    {'subject_id': 'b', 'name': 'Basic Science', 'students': 4, 'average': 35, 'highest': 35, 'lowest': 35, 'passed': 0},
  ],
};

final _change = {
  'student_id': 'a', 'student': 'Amina Yusuf', 'subject_id': 'm', 'subject': 'Mathematics', 'scores': [{'assessment': 'Exam', 'was': 45, 'now': 54}],
  'was_total': 72, 'now_total': 81, 'was_grade': 'B', 'now_grade': 'A', 'was_position': 2, 'now_position': 1, 'now_tied': true,
};

Map<String, dynamic> _base(String id, String name) => {
  'term': resultsTerm, 'class_id': id, 'class': name, 'students': 4, 'in': 3, 'subjects': _subjects, 'may_upload_class': true, 'view': 'class', 'results': _results,
  'records': {'students': 4, 'days': 4, 'comments': 4, 'ratings': 4, 'done': 4, 'traits': 2, 'head': 1, 'head_typed': 1}, 'may_edit_records': true,
  'uploads': [
    {'id': 'u1', 'subject': 'Mathematics', 'subjects': ['Mathematics'], 'file_name': 'SS1 Maths.xlsx', 'by': 'Mr Okon', 'at': '2026-12-01T09:00:00Z', 'students': 4,
      'changes': [{'subject': 'Mathematics', 'changed': 4, 'new': true}], 'kind': 'sheet', 'note': '', 'student': ''},
  ],
  'corrections': <Object>[], 'may_correct': false, 'may_head': true,
};

/// SS 1 Science, every subject in, ready for the head to approve.
final readyClass = {
  ..._base('c1', 'SS 1 Science'), 'state': 'ready', 'approval': null, 'may_approve': true, 'approve_blocked': '', 'may_publish': false,
};

/// JSS 1A published: a correction waiting, families told and held.
final publishedClass = {
  ..._base('c2', 'JSS 1A'), 'state': 'published', 'may_approve': false, 'approve_blocked': '', 'may_publish': false, 'may_correct': true, 'may_edit_records': false,
  'cards': {'made': 4, 'remade': 1, 'made_at': '2026-12-02T09:00:00Z', 'students': {'x': '2026-12-02T09:00:00Z', 'a': '2026-12-03T11:02:00Z', 'k': '2026-12-02T09:00:00Z', 'b': '2026-12-02T09:00:00Z'}},
  'families': {'withhold': true, 'sent': 1, 'held': 2, 'released': 1, 'nobody': 1, 'rows': [
    {'student_id': 'k', 'name': 'Kelechi Umeh', 'state': 'held', 'channels': {'whatsapp': 1}, 'nobody': false, 'told_at': '2026-12-02T09:00:00Z', 'released_at': null, 'released_reason': '', 'corrected_at': null, 'balance_kobo': 4500000, 'plan_state': '', 'reason': 'balance'},
    {'student_id': 'b', 'name': 'Bola Ade', 'state': 'held', 'channels': <String, int>{}, 'nobody': true, 'told_at': '2026-12-02T09:00:00Z', 'released_at': null, 'released_reason': '', 'corrected_at': null, 'balance_kobo': 1250000, 'plan_state': 'arrears', 'reason': 'balance'},
    {'student_id': 'a', 'name': 'Amina Yusuf', 'state': 'released', 'channels': {'sms': 1}, 'nobody': false, 'told_at': '2026-12-02T09:00:00Z', 'released_at': '2026-12-03T09:00:00Z', 'released_reason': 'paid', 'corrected_at': null, 'balance_kobo': null, 'plan_state': '', 'reason': ''},
    {'student_id': 'x', 'name': 'Chidinma Okafor', 'state': 'sent', 'channels': {'whatsapp': 2}, 'nobody': false, 'told_at': '2026-12-02T09:00:00Z', 'released_at': null, 'released_reason': '', 'corrected_at': null, 'balance_kobo': null, 'plan_state': '', 'reason': ''},
  ]},
  'approval': {'state': 'published', 'approved_by': 'Mrs Adeyemi', 'approved_at': '2026-12-01T10:12:00Z', 'published_by': 'Mrs Adeyemi', 'published_at': '2026-12-02T09:00:00Z', 'sent_back_by': '', 'sent_back_at': null, 'sent_back_reason': ''},
  'corrections': [
    {'id': 'k1', 'kind': 'score', 'class_id': 'c2', 'student': 'Amina Yusuf', 'subject': 'Mathematics', 'file_name': '',
      'summary': {'changes': [_change], 'more': 0, 'students': 1, 'positions': 2, 'records': <Object>[], 'record_students': 0},
      'reason': 'Added up wrongly on the script', 'state': 'waiting', 'asked_by': 'Mr Okon', 'asked_at': '2026-12-03T09:20:00Z', 'decided_by': '', 'decided_at': null, 'decision_reason': '', 'may_decide': true},
  ],
};

/// SS 1 Science as Mr Okon sees it: his Mathematics only (`view: subjects`;
/// the server strips the rest, no averages or positions).
final subjectTeacherClass = {
  ...readyClass, 'state': 'collecting', 'view': 'subjects', 'may_approve': false, 'may_head': false, 'may_upload_class': false, 'records': null,
  'subjects': [_subjects[0], {..._subjects[1], 'may_upload': false}, {..._subjects[2], 'may_upload': false}],
  'results': {..._results, 'average': null, 'subjects': [(_results['subjects']! as List).first], 'students': [
    for (final st in _students) {'student_id': st['student_id'], 'name': st['name'], 'admission_number': st['admission_number'], 'subjects': [(st['subjects'] as List).first], 'grades': <Object>[], 'missed_exam': <String>[]},
  ]},
};

/// SS 1 Science approved, as Mr Okon sees it: no subject may be uploaded
/// once settled, but his Mathematics scores still show.
final settledTeacherClass = {
  ...subjectTeacherClass, 'state': 'approved',
  'subjects': [for (final s in subjectTeacherClass['subjects']! as List) {...s as Map<String, dynamic>, 'may_upload': false}],
};

/// JSS 1B approved: the approver may publish, preview or send back.
final approvedClass = {
  ..._base('c3', 'JSS 1B'), 'state': 'approved', 'may_approve': false, 'approve_blocked': '', 'may_publish': true,
  'approval': {'state': 'approved', 'approved_by': 'Mrs Adeyemi', 'approved_at': '2026-12-03T10:00:00Z', 'published_by': '', 'published_at': null, 'sent_back_by': '', 'sent_back_at': null, 'sent_back_reason': ''},
  'families_plan': {'withhold': true, 'get': 3, 'held': 1, 'nobody': 0, 'nobody_names': <String>[], 'families': 4},
};

/// JSS 2A still collecting: sent back once, three subjects not in.
final collectingClass = {
  ..._base('c4', 'JSS 2A'), 'state': 'collecting', 'in': 2, 'may_approve': false, 'approve_blocked': '', 'may_publish': false, 'uploads': <Object>[],
  'results': {..._results, 'average': null, 'passed_all': 0, 'missed_exam': 0, 'subjects': (_results['subjects']! as List).sublist(1), 'students': [
    for (final st in _students) {...st, 'taken': 2, 'average': null, 'position': 0, 'missed_exam': <String>[]},
  ]},
  'subjects': [
    {..._subjects[0], 'in': false, 'by': '', 'at': null, 'assessments': [for (final (i, a) in _assessments.indexed) {...a, 'in': i < 2 ? 4 : 0, 'of': 4}]},
    _subjects[1], _subjects[2],
    {'subject_id': 'f', 'name': 'French', 'teacher': null, 'in': false, 'by': '', 'at': null, 'in_class_sheet': false, 'may_upload': true},
    {'subject_id': 'c', 'name': 'Civic Education', 'teacher': {'user_id': 'u2', 'name': 'Mrs Bello'}, 'in': false, 'by': '', 'at': null, 'in_class_sheet': false, 'may_upload': true},
  ],
  'approval': {'state': 'sent_back', 'approved_by': 'Mrs Adeyemi', 'approved_at': '2026-12-01T10:12:00Z', 'published_by': '', 'published_at': null, 'sent_back_by': 'Mrs Adeyemi', 'sent_back_at': '2026-12-02T09:00:00Z', 'sent_back_reason': 'Check the Mathematics exam column.'},
};

/// JSS 1A in the third term, published: the session has its averages.
final sessionClass = {
  ...publishedClass, 'class_id': 'c6', 'term': {...resultsTerm, 'id': 't3', 'name': 'Third term'}, 'corrections': <Object>[],
  'session': {
    'terms': ['First term', 'Second term', 'Third term'], 'average': 58.9,
    'subjects': [{'subject_id': 'm', 'name': 'Mathematics', 'average': 61.2}, {'subject_id': 'e', 'name': 'English Language', 'average': 66.0}, {'subject_id': 'b', 'name': 'Basic Science', 'average': 38.5}],
    'students': [
      {'student_id': 'x', 'name': 'Chidinma Okafor', 'averages': [76.0, 78.1, 81.7], 'average': 78.6, 'position': 1, 'tied': false},
      {'student_id': 'a', 'name': 'Amina Yusuf', 'averages': [70.2, 72.0, 75.0], 'average': 72.4, 'position': 2, 'tied': false},
      {'student_id': 'k', 'name': 'Kelechi Umeh', 'averages': [44.1, 47.5, 46.4], 'average': 46.0, 'position': 3, 'tied': false},
      {'student_id': 'b', 'name': 'Bola Ade', 'averages': [null, 40.0, 41.7], 'average': 40.9, 'position': 4, 'tied': false},
    ],
  },
};

Map<String, dynamic> _row(String id, String name, String state, int inn, List<String> waiting, {int corrections = 0, Map<String, dynamic>? approval, List<String> yours = const []}) =>
    {'class_id': id, 'class': name, 'students': 30, 'subjects': 9, 'in': inn, 'waiting': waiting, 'yours': yours, 'state': state, 'approval': approval, 'corrections': corrections};

final resultsClasses = {
  'term': resultsTerm, 'terms': [resultsTerm, {'id': 't0', 'name': 'Third term', 'session_id': 's0', 'session': '2025/2026', 'current': false}],
  'approved': 1, 'may_publish': true, 'publish_families': 28,
  'classes': [
    _row('c1', 'SS 1 Science', 'ready', 9, []),
    _row('c2', 'JSS 1A', 'published', 9, [], corrections: 1, approval: publishedClass['approval'] as Map<String, dynamic>),
    _row('c3', 'JSS 1B', 'approved', 9, [], approval: {'state': 'approved', 'approved_by': 'Mrs Adeyemi', 'approved_at': '2026-12-03T10:00:00Z', 'published_by': '', 'published_at': null, 'sent_back_by': '', 'sent_back_at': null, 'sent_back_reason': ''}),
    _row('c4', 'JSS 2A', 'collecting', 6, ['Mathematics', 'French', 'Civic Education'], yours: ['Mathematics']),
    _row('c5', 'Primary 4', 'not_started', 0, ['English Language']),
  ],
};

final studentTerm = {
  'term': resultsTerm, 'class_id': 'c1', 'class': 'SS 1 Science', 'result': _students[1], 'of': 4, 'assessments': _assessments,
  'scale': [{'from': 70, 'to': 100, 'grade': 'A', 'word': 'Excellent'}, {'from': 0, 'to': 69, 'grade': 'B', 'word': 'Good'}], 'pass_mark': 40, 'positions': true, 'missed_exam_counts': 'absent',
  'record': {'days_present': 58, 'days_open': 62, 'comment': 'A careful, steady worker.', 'class_teacher': 'Mrs Bello', 'ratings': [{'name': 'Neatness', 'value': 4}, {'name': 'Punctuality', 'value': 5}], 'head_comment': 'Well done.', 'head_template': 'Well done.'},
  'state': 'ready', 'score_subjects': ['m', 'e', 'b'], 'traits': ['Neatness', 'Punctuality'], 'may_edit': true, 'done': true,
  'prev': {'id': 'x', 'name': 'Chidinma Okafor'}, 'next': {'id': 'k', 'name': 'Kelechi Umeh'}, 'session': null, 'cards': <Object>[], 'family': null,
};

/// Kelechi Umeh: published, his Mathematics exam missed, the head's
/// comment left to the template, a card replaced after a correction, and
/// his result held for fees.
final heldStudentTerm = {
  ...studentTerm, 'result': _students[2], 'state': 'published', 'score_subjects': <String>[],
  'record': {...studentTerm['record']! as Map<String, dynamic>, 'head_comment': '', 'head_template': 'Keep working hard.'},
  'cards': [
    {'id': 'k2', 'code': '7KQ4 29XM', 'reason': 'correction', 'made_at': '2026-12-03T11:02:00Z', 'replaced_at': null, 'average': 43.0, 'position': 3, 'of': 4, 'current': true},
    {'id': 'k1', 'code': '3HD8 PL2Q', 'reason': 'publish', 'made_at': '2026-12-02T09:00:00Z', 'replaced_at': '2026-12-03T11:02:00Z', 'average': 41.0, 'position': 3, 'of': 4, 'current': false},
  ],
  'family': (publishedClass['families']! as Map<String, dynamic>)['rows'][0],
  'prev': null, 'next': null,
};

/// The set-up as saved; [setupSaved] false for a school that never saved it.
bool setupSaved = true;

/// A teacher named for no class this term: the classes are refused (403).
bool refuseClasses = false;

/// What this term is scored with, and last session's subjects to start
/// from, when a test sets them (GET setup's this_term, subjects' last_session).
Map<String, dynamic>? setupInUse, lastSession;

final resultsSetup = {
  'setup': {
    'assessments': _assessments, 'scale': [{'from': 70, 'to': 100, 'grade': 'A', 'word': 'Excellent'}, {'from': 40, 'to': 69, 'grade': 'C', 'word': 'Credit'}, {'from': 0, 'to': 39, 'grade': 'F', 'word': 'Fail'}],
    'pass_mark': 40, 'ratings': ['Neatness', 'Punctuality'], 'show_positions': true, 'ties': 'skip', 'missed_exam': 'absent', 'withhold': true,
    'comment_templates': [{'from': 70, 'to': 100, 'text': 'An excellent term.'}, {'from': 0, 'to': 69, 'text': 'Keep working hard.'}], 'saved': true, 'updated_at': '2026-11-20T09:00:00Z',
  },
};

/// A sheet's plan: what saving it would change.
final sheetPlan = {
  'hash': 'h1', 'file_name': 'SS1 Maths.xlsx', 'class': 'SS 1 Science', 'term': 'First term 2026/2027', 'subject': 'Mathematics', 'students': 4, 'subjects': ['Mathematics'],
  'changes': [{'subject': 'Mathematics', 'changed': 4, 'new': true}], 'absent': [{'subject': 'Mathematics', 'students': 1}],
  'missed_exam_counts': 'absent', 'blank': [{'subject': 'Mathematics', 'students': 2}], 'records': [{'what': 'days present', 'added': 3, 'replaced': 1}],
  'read': [{'heading': 'C.A 1', 'as': 'CA1'}, {'heading': 'Exam', 'as': 'Exam'}], 'ignored': ['Remarks'], 'extras': ['days present'], 'saved': false,
};

/// A sheet that cannot be taken: every thing to fix, nothing saved.
bool sheetProblems = false;
final unreadableSheet = {
  'error': 'This sheet can’t be read yet.', 'code': 'sheet_unreadable', 'total': 2,
  'problems': [
    {'row': 'Row 12', 'column': 'Exam', 'why': 'The Exam score 82 is over the most, 70.'},
    {'row': 'Row 1', 'column': 'CRK', 'why': 'CRK is not one of SS 1 Science’s subjects.', 'add_subject': 'crk'},
  ],
};

/// What more the plan says, over [sheetPlan].
Map<String, dynamic> sheetPlanToo = {};

/// The results half of the server; null for anything else.
Future<http.Response?> resultsServer(http.Request req) async {
  final p = req.url.path;
  final m = req.method;
  const r = '/v1/schools/results';
  if (!p.startsWith(r) && p != '/v1/schools/classes') return null;
  if (m == 'POST' && p.endsWith('/sheets')) {
    final body = jsonDecode(req.body) as Map<String, dynamic>;
    if (sheetProblems) return _j(unreadableSheet, 422);
    return _j({...sheetPlan, ...sheetPlanToo, if (body['confirm'] != null) 'saved': true});
  }
  if (m == 'POST' && p == '$r/subjects') return _j({'id': 'f', 'name': 'French', 'short_name': '', 'classes': 0}, 201);
  // What approving a correction does, and did.
  if (m == 'POST' && p.startsWith('$r/corrections/')) return _j({...(publishedClass['corrections']! as List).first as Map<String, dynamic>, 'effect': {'cards': 2, 'families': 1, 'unreached': 0}});
  // A correction checked: what it would change, and the hash to ask with.
  if (m == 'POST' && p.endsWith('/corrections')) {
    return _j({'class': 'JSS 1A', 'summary': (publishedClass['corrections']! as List).first['summary'], 'hash': 'k9', 'correction': null});
  }
  if (m == 'POST' && p == '$r/setup/this-term') return _j({'this_term': {...?setupInUse, 'differs': <Object>[], 'may_use': false}});
  if (m == 'POST' && p == '$r/subjects/from-last-session') {
    final done = lastSession;
    lastSession = null;
    return _j(done ?? const <String, dynamic>{});
  }
  if (m != 'GET') return _j({});
  if (p == '/v1/schools/classes') return _j({'classes': [{'id': 'c1', 'name': 'SS 1 Science', 'label': 'SS 1 Science', 'order': 0, 'students': 4}]});
  if (p == '$r/classes') return refuseClasses ? _j({'error': 'These aren’t your classes.'}, 403) : _j(resultsClasses);
  if (p == '$r/terms/t1/classes/c1') return _j(readyClass);
  if (p == '$r/terms/t1/classes/c2') return _j(publishedClass);
  if (p == '$r/terms/t1/classes/c3') return _j(approvedClass);
  if (p == '$r/terms/t1/classes/c4') return _j(collectingClass);
  if (p == '$r/terms/t1/classes/c6') return _j(sessionClass);
  if (p == '$r/terms/t1/classes/c9') return _j(subjectTeacherClass);
  if (p == '$r/terms/t1/classes/c8') return _j(settledTeacherClass);
  if (p == '$r/terms/t1/classes/c1/students/k') return _j(heldStudentTerm);
  if (p == '$r/terms/t1/classes/c1/records') {
    return _j({'term': resultsTerm, 'class_id': 'c1', 'class': 'SS 1 Science', 'class_teacher': 'Mrs Bello', 'traits': ['Neatness'], 'days_open': 62, 'may_edit': true, 'may_head': true, 'state': 'ready',
      'filled': readyClass['records'], 'templates': <Object>[],
      'students': [
        {'student_id': 'x', 'name': 'Chidinma Okafor', 'admission_number': 'x', 'average': 78.6, 'position': 1, 'days_present': 60, 'comment': 'Good', 'ratings': {'Neatness': 5}, 'done': true, 'head_comment': '', 'head_template': 'An excellent term.'},
        {'student_id': 'a', 'name': 'Amina Yusuf', 'admission_number': 'a', 'average': 72.4, 'position': 2, 'days_present': 58, 'comment': 'Good', 'ratings': {'Neatness': 4}, 'done': true, 'head_comment': 'Well done.', 'head_template': 'An excellent term.'},
        {'student_id': 'k', 'name': 'Kelechi Umeh', 'admission_number': 'k', 'average': 49.6, 'position': 3, 'days_present': 55, 'comment': 'Tries hard', 'ratings': {'Neatness': 3}, 'done': true, 'head_comment': '', 'head_template': 'A fair term. Aim higher.'},
      ]});
  }
  if (p.startsWith('$r/terms/t1/classes/c1/students/') || p.startsWith('$r/terms/t1/classes/c2/students/')) return _j(studentTerm);
  if (p == '$r/setup') return _j({'setup': {...resultsSetup['setup']!, 'saved': setupSaved}, 'held': {'results': 3, 'families': 2, 'unreached': 1}, 'this_term': setupInUse});
  if (p == '$r/subjects') return _j({'subjects': [{'id': 'm', 'name': 'Mathematics', 'short_name': 'MTH', 'classes': 5}, {'id': 'e', 'name': 'English Language', 'short_name': 'ENG', 'classes': 5}], 'last_session': lastSession});
  if (p == '$r/cards/setup') return _j({'address': '12 Allen Avenue, Ikeja', 'head_name': 'Mrs Adeyemi', 'head_title': 'Principal', 'signature': true, 'look': {'name': 'Greenfield School', 'color': '#0b4d3a', 'logo': false}, 'next_term': '6 Jan 2027', 'updated_at': null});
  if (p == '$r/classes/c1/subjects') {
    return _j({'class_id': 'c1', 'class': 'SS 1 Science', 'session_id': 's', 'session': '2026/2027', 'class_teacher': {'user_id': 'u2', 'name': 'Mrs Bello'},
      'subjects': [{'subject_id': 'm', 'name': 'Mathematics', 'short_name': 'MTH', 'teacher': {'user_id': 'u', 'name': 'Mr Okon'}}]});
  }
  if (p == '$r/staff') return _j({'staff': [{'user_id': 'u', 'name': 'Mr Okon'}, {'user_id': 'u2', 'name': 'Mrs Bello'}]});
  return null;
}
