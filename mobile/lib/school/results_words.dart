// School results' words (docs/spec/school-results.md; the web's
// lib/schoolresults.ts): a class's state, a student's line, positions, a
// plan's changes, what a correction changes, families. The same words as
// the web, so a school reads one thing on either.

import '../app/auth.dart';
import 'school_words.dart';

/// The results' paths on the server.
const resultsApi = '$schoolApi/results';

/// A class's results for a term.
String classPath(String term, String cls) => '$resultsApi/terms/${Uri.encodeComponent(term)}/classes/${Uri.encodeComponent(cls)}';

/// Who may do what with results (docs/spec/school-results.md 11). The
/// server says what each page allows (`may_upload`, `may_approve`…); these
/// only decide what is shown before a page is read.
extension ResultsCan on Auth {
  bool get resultsManage => can('school.results.manage') || can('school.manage');
  bool get resultsApprove => can('school.results.approve');

  /// Results at all: staff who see the school, or a named teacher.
  bool get seesResults => me?.schools == true && (can('school.read') || resultsManage || resultsApprove || me?.teaches == true);

  /// A teacher without the school's pages: Results is their tab.
  bool get teacherOnly => me?.schools == true && !can('school.read') && (me?.teaches == true || resultsManage || resultsApprove);

  /// May upload a sheet somewhere (the server checks the class and subject).
  bool get mayUploadSheets => me?.schools == true && (resultsManage || me?.teaches == true);
}

String count(int n, String one, [String? many]) => '$n ${n == 1 ? one : (many ?? '${one}s')}';

/// 1st, 2nd, 3rd, 11th, 22nd.
String ordinal(int n) {
  final t = n % 100;
  final suf = t >= 11 && t <= 13 ? 'th' : (const ['th', 'st', 'nd', 'rd'].elementAtOrNull(n % 10) ?? 'th');
  return '$n$suf';
}

/// A score or total as it is: 78, 69.5, 63.75.
String num2(Object? v) {
  final n = (v as num?)?.toDouble();
  if (n == null) return '';
  final r = (n * 100).round() / 100;
  return r == r.roundToDouble() ? '${r.toInt()}' : '$r';
}

/// An average to one decimal place: 72.4.
String avg(Object? v) => v is num ? v.toStringAsFixed(1) : '–';

/// "Mathematics, English and 3 more".
String namesLine(List<String> names, {int show = 2}) {
  if (names.length <= show + 1) {
    if (names.length <= 1) return names.firstOrNull ?? '';
    return '${names.sublist(0, names.length - 1).join(', ')} and ${names.last}';
  }
  return '${names.sublist(0, show).join(', ')} and ${names.length - show} more';
}

List<String> strs(Object? v) => (v as List? ?? const []).map((e) => '$e').toList();

/// A term as a picker names it: "First term 2026/2027".
String termLabel(Map<String, dynamic>? t) => t == null ? '' : '${str(t['name'])} ${str(t['session'])}'.trim();

/// A term's short name: "First term" → "First".
String termShort(String t) => t.split(RegExp(r'\s+')).first;

/// A day as a list says it: "12 Dec".
String dayShort(String iso) {
  final d = DateTime.tryParse(iso);
  if (d == null) return iso;
  final l = d.toLocal();
  const m = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return '${l.day} ${m[l.month - 1]}';
}

/// A class's state in words.
const stateWords = {
  'not_started': 'Not started',
  'collecting': 'Collecting',
  'ready': 'Ready to check',
  'approved': 'Approved',
  'published': 'Published',
};

/// What a class's row says at its end, and whether it asks for something
/// (orange): the next step for whoever sees it.
({String words, bool todo}) classState(Map<String, dynamic> c) {
  final s = str(c['state']);
  final a = mapOf(c['approval']);
  switch (s) {
    case 'ready':
      return (words: 'Ready to check', todo: true);
    case 'approved':
      return (words: 'To publish', todo: true);
    case 'published':
      final k = kobo(c['corrections']);
      if (k > 0) return (words: count(k, 'correction'), todo: true);
      final at = str(a?['published_at']);
      return (words: at.isEmpty ? 'Published' : 'Published ${dayShort(at)}', todo: false);
    case 'collecting':
      return (words: '${kobo(c['in'])} of ${kobo(c['subjects'])}', todo: false);
  }
  return (words: kobo(c['subjects']) == 0 ? 'No subjects' : 'No sheet yet', todo: false);
}

/// A class row's line: "32 students · Mathematics and Civic waiting".
String classLine(Map<String, dynamic> c) {
  final parts = [count(kobo(c['students']), 'student')];
  final a = mapOf(c['approval']);
  final s = str(c['state']);
  if (s == 'approved') {
    parts.add('approved by ${str(a?['approved_by'])}');
  } else if (s == 'published') {
    parts.add('published by ${str(a?['published_by'])}');
  } else if (s == 'ready') {
    parts.add('all ${count(kobo(c['subjects']), 'subject')} in');
  } else if (kobo(c['subjects']) == 0) {
    parts.add('no subjects yet');
  } else {
    final w = strs(c['waiting']);
    if (w.isNotEmpty) parts.add('${namesLine(w)} waiting');
  }
  return parts.join(' · ');
}

/// A student's grades: "A 4 · B 2".
String gradesWords(Map<String, dynamic> st) => [for (final g in maps(st['grades'])) '${str(g['grade'])} ${kobo(g['n'])}'].join(' · ');

/// A student's row line: "76.3 · A 9 · B 2 · missed Civic".
String resultLine(Map<String, dynamic> st) {
  if (kobo(st['taken']) == 0) return 'No scores yet';
  final missed = strs(st['missed_exam']);
  final parts = [avg(st['average']), if (gradesWords(st).isNotEmpty) gradesWords(st), if (missed.isNotEmpty) 'missed ${namesLine(missed)}'];
  return parts.join(' · ');
}

/// "2nd" or "2nd (tied)".
String placeWords(Map<String, dynamic> x) {
  final p = kobo(x['position']);
  if (p == 0) return '';
  return '${ordinal(p)}${x['tied'] == true ? ' =' : ''}';
}

/// A subject's scores, short: "CA1 8 · CA2 9 · Exam 51", ABS for a blank exam.
String scoresLine(Map<String, dynamic> x, List<Map<String, dynamic>> assessments) {
  final scores = (x['scores'] as List? ?? const []);
  final last = assessments.length - 1;
  return [
    for (var i = 0; i < assessments.length; i++)
      '${str(assessments[i]['name'])} ${i < scores.length && scores[i] != null ? num2(scores[i]) : (i == last ? 'ABS' : '–')}',
  ].join(' · ');
}

/// What a sheet changed: "Mathematics: 12 scores changed", "English: new".
String changeLine(Map<String, dynamic> c) {
  if (c['new'] == true) return '${str(c['subject'])}: new';
  final n = kobo(c['changed']);
  return n == 0 ? '${str(c['subject'])}: no changes' : '${str(c['subject'])}: ${count(n, 'score')} changed';
}

/// An upload's title: "Mathematics", "Class sheet · Mathematics and English".
String uploadTitle(Map<String, dynamic> u) {
  final kind = str(u['kind']);
  final subject = str(u['subject']);
  if (kind == 'edit') return '${str(u['student']).isEmpty ? 'A student' : str(u['student'])} · $subject changed';
  if (kind == 'correction') return str(u['student']).isEmpty ? 'Correction · ${subject.isEmpty ? 'class sheet' : subject}' : 'Correction · ${str(u['student'])} · $subject';
  return subject.isNotEmpty ? subject : 'Class sheet · ${namesLine(strs(u['subjects']))}';
}

/// What an upload changed: "first upload", "12 scores changed".
String uploadChanges(List<Map<String, dynamic>> changes) {
  if (changes.isNotEmpty && changes.every((c) => c['new'] == true)) return 'first upload';
  final n = changes.fold<int>(0, (t, c) => t + kobo(c['changed']));
  return n == 0 ? 'no changes' : '${count(n, 'score')} changed';
}

/// What a correction changes for one student and subject: "Mathematics exam 58 → 64".
String changeWords(Map<String, dynamic> c) {
  final parts = <String>[];
  for (final s in maps(c['scores'])) {
    String v(Object? x) => x == null ? 'blank' : num2(x);
    parts.add('${str(s['assessment'])} ${v(s['was'])} → ${v(s['now'])}');
  }
  return '${str(c['subject'])}: ${parts.join(', ')}';
}

/// The total before and after: "84 → 90".
String totalMove(Map<String, dynamic> c) {
  String v(Object? x) => x == null ? 'ABS' : num2(x);
  return '${v(c['was_total'])} → ${v(c['now_total'])}';
}

/// A change summary's line: "2 students · positions move for 3".
String summaryWords(Map<String, dynamic> s) {
  final parts = <String>[];
  final n = kobo(s['students']);
  if (n > 0) parts.add('New cards for ${count(n, 'student')}');
  final p = kobo(s['positions']);
  if (p > 0) parts.add('positions move for $p');
  final r = kobo(s['record_students']);
  if (r > 0) parts.add('records change for $r');
  return parts.isEmpty ? 'Nothing changes' : parts.join('; ');
}

/// A correction's title: "Tunde Bakare · Mathematics", "A corrected Mathematics sheet".
String correctionTitle(Map<String, dynamic> k) {
  if (str(k['kind']) == 'sheet') return str(k['subject']).isEmpty ? 'A corrected class sheet' : 'A corrected ${str(k['subject'])} sheet';
  return '${str(k['student'])} · ${str(k['subject'])}';
}

/// A sheet problem: where, and what to fix.
String problemWhere(Map<String, dynamic> p) => [str(p['row']), str(p['column'])].where((x) => x.isNotEmpty).join(' · ');

/// The comments, attendance and ratings filled: "28 of 32 done".
String filledLine(Map<String, dynamic>? n) => n == null ? '' : '${kobo(n['done'])} of ${kobo(n['students'])} done';

/// Ratings, 1 to 5, as words.
const ratingWords = ['Poor', 'Fair', 'Good', 'Very good', 'Excellent'];

/// The ties and a missed exam, as the set-up says them.
const tiesWords = {'skip': '1st, 2nd, 2nd, 4th', 'dense': '1st, 2nd, 2nd, 3rd'};
const missedWords = {'absent': 'Left out of the average', 'zero': 'Counted as zero'};

/// How a family was told: "on WhatsApp and by text".
String channelWords(Map<String, dynamic>? ch) {
  final w = <String>[
    if (kobo(ch?['whatsapp']) > 0) 'on WhatsApp',
    if (kobo(ch?['telegram']) > 0) 'on Telegram',
    if (kobo(ch?['sms']) > 0) 'by text',
  ];
  if (w.length <= 1) return w.firstOrNull ?? '';
  return '${w.sublist(0, w.length - 1).join(', ')} and ${w.last}';
}

/// Why a held result went, in words.
const releasedWords = {
  'paid': 'paid in full',
  'plan': 'on a plan in good standing',
  'override': 'cleared by override',
  'no_fees': 'nothing to pay',
  'not_held': 'results no longer held back',
};

/// A notice's line under the student's name (the web's noticeLine).
String noticeLine(Map<String, dynamic> n, String Function(int) naira) {
  final how = channelWords(mapOf(n['channels']));
  final w = how.isEmpty ? '' : ', $how';
  final nobody = n['nobody'] == true;
  final state = str(n['state']);
  if (nobody && state != 'held') return 'No guardian could be reached: no phone on file';
  if (state == 'held') {
    final b = n['balance_kobo'];
    final owed = b is num && b > 0 ? '${naira(b.toInt())} left' : (str(n['reason']) == 'no_invoice' ? 'Not invoiced yet' : 'Not cleared');
    final plan = str(n['plan_state']) == 'arrears' ? ' on a plan that is behind' : '';
    return '$owed$plan · ${nobody ? 'no guardian could be reached' : 'told to see the bursar ${dayShort(str(n['told_at']))}$w'}';
  }
  if (state == 'released') {
    final r = str(n['released_reason']);
    return 'Sent ${dayShort(str(n['released_at']))}${r.isEmpty ? '' : ' (${releasedWords[r] ?? r})'}$w';
  }
  return 'Sent the result ${dayShort(str(n['told_at']))}$w';
}

/// The plan's lines for publishing: cards, families told, held, unreached.
List<({String icon, String title, String sub, int n})> familiesPlan(Map<String, dynamic>? p, int cards) => [
  (icon: 'b-receipt', title: 'Report cards', sub: 'One each, in the school’s name', n: cards),
  if (p != null) (icon: 'b-send', title: 'Families told', sub: 'On WhatsApp, Telegram or by text', n: kobo(p['get'])),
  if (p != null && p['withhold'] == true) (icon: 'b-lock', title: 'Held for fees', sub: 'Told to see the bursar; sent once cleared', n: kobo(p['held'])),
  if (p != null && kobo(p['nobody']) > 0) (icon: 'b-alert', title: 'Can’t be reached', sub: strs(p['nobody_names']).isEmpty ? 'No guardian’s phone on file' : namesLine(strs(p['nobody_names'])), n: kobo(p['nobody'])),
];

/// A file a sheet may be: Excel or CSV, up to 2 MB (the server's limit).
bool isSheetName(String name) {
  final n = name.toLowerCase();
  return n.endsWith('.xlsx') || n.endsWith('.csv');
}

const maxSheetBytes = 2 << 20;

/// A score as typed: a number up to [max], blank (null), or not one (undefined → false).
({bool ok, num? v}) scoreOf(String s, num max) {
  final x = s.trim();
  if (x.isEmpty || x.toUpperCase() == 'ABS') return (ok: true, v: null);
  final n = num.tryParse(x);
  if (n == null || n < 0 || n > max) return (ok: false, v: null);
  return (ok: true, v: n);
}
