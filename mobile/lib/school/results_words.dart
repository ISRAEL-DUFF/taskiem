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
  /// Setting results up and uploading any class's sheets: the server
  /// takes `school.results.manage` alone (a Bursar's `school.manage` is not it).
  bool get resultsManage => can('school.results.manage');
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
const stateWords = {'not_started': 'Not started', 'collecting': 'Collecting', 'ready': 'Ready to check', 'approved': 'Approved', 'published': 'Published'};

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

/// What a class still collecting waits for: "Mathematics and Civic
/// waiting".
String classWaits(Map<String, dynamic> c) {
  final w = strs(c['waiting']);
  return w.isEmpty ? '' : '${namesLine(w)} waiting';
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

/// "2nd", or "2nd =" when tied (short, for the end of a row).
String placeWords(Map<String, dynamic> x) {
  final p = kobo(x['position']);
  if (p == 0) return '';
  return '${ordinal(p)}${x['tied'] == true ? ' =' : ''}';
}

/// How many of a student's subjects wait for the exam's scores: "1 subject
/// waiting for the exam", or ''.
String examWaitingWords(Map<String, dynamic> st) {
  final n = maps(st['subjects']).where((x) => x['exam_waiting'] == true).length;
  return n == 0 ? '' : '${count(n, 'subject')} waiting for the exam';
}

/// A subject's scores, short: "CA1 8 · CA2 9 · Exam 51", ABS for a blank
/// exam, "Exam not in yet" while its scores are to come.
String scoresLine(Map<String, dynamic> x, List<Map<String, dynamic>> assessments) {
  final scores = (x['scores'] as List? ?? const []);
  final last = assessments.length - 1;
  return [for (var i = 0; i < assessments.length; i++) '${str(assessments[i]['name'])} ${i < scores.length && scores[i] != null ? num2(scores[i]) : (i != last ? '–' : (x['exam_waiting'] == true ? 'not in yet' : 'ABS'))}'].join(' · ');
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
  final note = str(u['note']);
  if (kind == 'edit' && str(u['student']).isEmpty && note.isNotEmpty) return '$subject · ${note[0].toLowerCase()}${note.substring(1)}';
  if (kind == 'edit') return '${str(u['student']).isEmpty ? 'A student' : str(u['student'])} · $subject changed';
  if (kind == 'correction') return str(u['student']).isEmpty ? 'Correction · ${subject.isEmpty ? 'class sheet' : subject}' : 'Correction · ${str(u['student'])} · $subject';
  return subject.isNotEmpty ? subject : 'Class sheet · ${namesLine(strs(u['subjects']))}';
}

/// What an upload changed: "first upload", "12 scores changed · 1 new subject".
String uploadChanges(List<Map<String, dynamic>> changes) {
  if (changes.isNotEmpty && changes.every((c) => c['new'] == true)) return 'first upload';
  final n = changes.fold<int>(0, (t, c) => t + kobo(c['changed']));
  final fresh = changes.where((c) => c['new'] == true).length;
  final parts = [if (n > 0) '${count(n, 'score')} changed', if (fresh > 0) count(fresh, 'new subject')];
  return parts.isEmpty ? 'no changes' : parts.join(' · ');
}

/// What a blank exam does to a student (a sheet's plan).
String absentWords(String subject, String counts) => counts == 'zero' ? '$subject: absent, and it counts as 0' : '$subject: absent, and left out of their average';

/// What a class sheet does to one kind of record: "3 added, 1 replaced".
String recordMoves(Map<String, dynamic> r) => [if (kobo(r['added']) > 0) '${kobo(r['added'])} added', if (kobo(r['replaced']) > 0) '${kobo(r['replaced'])} replaced'].join(', ');

/// What a correction changes for one student and subject: "Mathematics:
/// Exam 58 → 64 · grade B → A" (the total is the row's figure, [totalMove]).
String changeWords(Map<String, dynamic> c) {
  final parts = <String>[];
  for (final s in maps(c['scores'])) {
    String v(Object? x) => x == null ? 'blank' : num2(x);
    parts.add('${str(s['assessment'])} ${v(s['was'])} → ${v(s['now'])}');
  }
  final was = str(c['was_grade']);
  final now = str(c['now_grade']);
  final grade = c['was_total'] != null && c['now_total'] != null ? (was != now ? 'grade $was → $now' : '') : (c['now_total'] != null && now.isNotEmpty ? 'grade $now' : '');
  return ['${str(c['subject'])}: ${parts.join(', ')}', if (grade.isNotEmpty) grade].join(' · ');
}

/// A change's move in the class: "moves from 2nd to 1st (tied)", or ''.
String moveWords(Map<String, dynamic> c) {
  final was = kobo(c['was_position']);
  final now = kobo(c['now_position']);
  if (was == 0 || now == 0 || was == now) return '';
  return 'moves from ${ordinal(was)} to ${ordinal(now)}${c['now_tied'] == true ? ' (tied)' : ''}';
}

/// A change's line under the student: what changes, and their move.
String changeAndMove(Map<String, dynamic> c) => [changeWords(c), moveWords(c)].where((x) => x.isNotEmpty).join(' · ');

/// The total before and after: "84 → 90".
String totalMove(Map<String, dynamic> c) {
  String v(Object? x) => x == null ? 'ABS' : num2(x);
  return '${v(c['was_total'])} → ${v(c['now_total'])}';
}

/// A change summary's line: "2 students · positions move for 3".
String summaryWords(Map<String, dynamic> s) {
  final parts = <String>[];
  final n = kobo(s['students']);
  if (n > 0) parts.add('Scores change for ${count(n, 'student')}');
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
  final w = <String>[if (kobo(ch?['whatsapp']) > 0) 'on WhatsApp', if (kobo(ch?['telegram']) > 0) 'on Telegram', if (kobo(ch?['sms']) > 0) 'by text'];
  if (w.length <= 1) return w.firstOrNull ?? '';
  return '${w.sublist(0, w.length - 1).join(', ')} and ${w.last}';
}

/// Why a held result went, in words.
const releasedWords = {'paid': 'paid in full', 'plan': 'on a plan in good standing', 'override': 'cleared by override', 'no_fees': 'nothing to pay', 'not_held': 'results no longer held back'};

/// Why nobody was reached, in words (the web's unreachedWhy).
String unreachedWhy(Map<String, dynamic> n) => n['no_phone'] == true ? 'no guardian’s phone on file' : 'the message could not be sent; it is tried again by itself';

/// A notice's line under the student's name (the web's noticeLine).
String noticeLine(Map<String, dynamic> n, String Function(int) naira) {
  final how = channelWords(mapOf(n['channels']));
  final w = how.isEmpty ? '' : ', $how';
  final nobody = n['nobody'] == true;
  final state = str(n['state']);
  if (n['correction_untold'] == true) return 'Sent the result, but not told it was corrected: ${unreachedWhy(n)}';
  if (nobody && state != 'held') return 'Not reached: ${unreachedWhy(n)}';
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
  if (p != null) (icon: 'b-send', title: 'Sent the result', sub: 'Their families, on WhatsApp, Telegram or by text', n: kobo(p['get'])),
  if (p != null && p['withhold'] == true) (icon: 'b-lock', title: 'Held for fees', sub: 'Told to see the bursar; sent once cleared', n: kobo(p['held'])),
  if (p != null && kobo(p['nobody']) > 0)
    (icon: 'b-alert', title: 'Can’t be reached', sub: strs(p['nobody_names']).isEmpty ? 'No guardian’s phone on file' : namesLine(strs(p['nobody_names'])), n: kobo(p['nobody'])),
];

String _families(int n) => count(n, 'family', 'families');

/// What publishing messages, before the press (the web's publishTells).
String publishTells(int n) => n == 0 ? 'No family can be messaged.' : '${_families(n)} ${n == 1 ? 'is' : 'are'} messaged at once. This can’t be undone.';

/// What approving a correction does, before the press (the web's effectWords).
String effectWords(Map<String, dynamic> e) {
  final n = kobo(e['cards']), f = kobo(e['families']), lost = kobo(e['unreached']);
  final cards = n == 0 ? 'No report card changes' : '${count(n, 'new report card')} ${n == 1 ? 'is' : 'are'} made';
  final told = f == 0 ? 'no family is messaged' : '${_families(f)} ${f == 1 ? 'is' : 'are'} messaged at once, as ${f == 1 ? 'its child’s' : 'their children’s'} own result changes';
  return '$cards, and $told.${lost > 0 ? ' ${_families(lost)} can’t be reached.' : ''}${n > 0 ? ' The head’s comment stays as it is: read it again beside the new average.' : ''} This can’t be undone.';
}

/// What it did, once approved (the web's effectDone).
String effectDone(Map<String, dynamic>? e) =>
    e == null ? 'Correction approved' : 'Correction approved: ${count(kobo(e['cards']), 'new report card')}, ${_families(kobo(e['families']))} messaged';

/// What turning the hold off sends, before the press (the web's releaseWords).
String releaseWords(Map<String, dynamic> h) {
  final r = kobo(h['results']), f = kobo(h['families']), lost = kobo(h['unreached']);
  final out = f == 0 ? 'No family can be messaged' : '${_families(f)} ${f == 1 ? 'is' : 'are'} sent ${r == 1 ? 'a held result' : '$r held results'} at once, whatever ${f == 1 ? 'it owes' : 'they owe'}';
  return '$out.${lost > 0 ? ' ${_families(lost)} can’t be reached.' : ''} This can’t be undone.';
}

/// What a session leaves out until it is approved (the web's sessionWaitingWords).
String sessionWaitingWords(List<String> terms, [String cls = '']) {
  if (terms.isEmpty) return '';
  final one = terms.length == 1;
  return '${namesLine(terms)} ${one ? 'is' : 'are'} not approved yet${cls.isEmpty ? '' : ' for all of $cls'}. ${one ? 'Its' : 'Their'} scores are left out of the session’s averages and places, and off report cards, until ${one ? 'it is' : 'they are'}.';
}

/// The roles a first set-up save added (the web's rolesAddedLine).
String rolesAddedLine(List<String> roles) {
  if (roles.isEmpty) return '';
  final names = [
    for (final r in roles) const {'exam_officer': 'Exam officer', 'head_teacher': 'Head teacher', 'teacher': 'Teacher'}[r] ?? r,
  ];
  return '${namesLine(names, show: names.length)} ${names.length == 1 ? 'is now a role' : 'are now roles'} you can give people under Members.';
}

/// Families told of a published class, as the web's "Families told":
/// those reached, of all the families told (sent, held or released).
({int told, int of}) familiesTold(Map<String, dynamic> f) {
  final all = kobo(f['sent']) + kobo(f['held']) + kobo(f['released']);
  return (told: all - kobo(f['nobody']), of: all);
}

/// The grading scale in a line: "A 70–100 · B 60–69".
String scaleLine(List<Map<String, dynamic>> scale) => [for (final b in scale) '${str(b['grade'])} ${kobo(b['from'])}–${kobo(b['to'])}'].join(' · ');

/// A report card's line (the web's cardLine): "Made 12 Dec on publishing · 2nd of 32 · 72.4 average".
String cardLine(Map<String, dynamic> k) => [
  str(k['reason']) == 'correction' ? 'Made ${dayShort(str(k['made_at']))}, after a correction was approved' : 'Made ${dayShort(str(k['made_at']))} on publishing',
  if (kobo(k['position']) > 0) '${ordinal(kobo(k['position']))} of ${kobo(k['of'])}',
  if (k['average'] is num) '${avg(k['average'])} average',
].join(' · ');

/// A student's family in one short line for their row (21 December 2026):
/// "₦45,000 left · told 2 Dec", "Sent 3 Dec by WhatsApp"; the whole story
/// is on the families page.
String studentFamilyLine(Map<String, dynamic> n, String Function(int) naira) {
  // A held one says what is owed first, reached or not.
  if (str(n['state']) == 'held') {
    final b = n['balance_kobo'];
    final owed = b is num && b > 0 ? '${naira(b.toInt())} left to pay' : (str(n['reason']) == 'no_invoice' ? 'Not invoiced yet' : 'Not cleared');
    return '$owed · ${n['nobody'] == true ? 'no guardian reached' : 'told ${dayShort(str(n['told_at']))}'}';
  }
  if (n['correction_untold'] == true) return 'Not told it was corrected: ${unreachedWhy(n)}';
  if (n['nobody'] == true) return 'Not reached: ${unreachedWhy(n)}';
  final how = channelWords(mapOf(n['channels']));
  if (str(n['state']) == 'released') return 'Sent ${dayShort(str(n['released_at']))} once cleared${how.isEmpty ? '' : ', $how'}';
  return 'Sent ${dayShort(str(n['told_at']))}${how.isEmpty ? '' : ', $how'}';
}

/// What a student's family was told (the web's studentFamilyWords): a
/// title, what happened, and what comes next for a held result.
({String title, String sub, String more}) studentFamilyWords(Map<String, dynamic> n, String first, String Function(int) naira) {
  final how = channelWords(mapOf(n['channels']));
  final corrected = str(n['corrected_at']).isEmpty || n['nobody'] == true ? '' : ' They were told on ${dayShort(str(n['corrected_at']))} that it was corrected.';
  if (str(n['state']) == 'held') {
    final b = n['balance_kobo'];
    final owed = b is num && b > 0 ? '${naira(b.toInt())} is left to pay for the term.' : (str(n['reason']) == 'no_invoice' ? 'The term isn’t invoiced yet.' : 'The term isn’t cleared.');
    return (
      title: 'Held: fees not cleared',
      sub: '$owed ${n['nobody'] == true ? 'Nobody was reached: ${unreachedWhy(n)}.' : 'The family was told on ${dayShort(str(n['told_at']))}${how.isEmpty ? '' : ', $how,'} to see the bursar.'}',
      more: 'The result goes to them by itself once $first is cleared. To let it go now, clear $first by override with a reason.',
    );
  }
  if (n['correction_untold'] == true) {
    return (title: 'Not told of the correction', sub: 'The family has the result, but not that it was corrected on ${dayShort(str(n['corrected_at']))}: ${unreachedWhy(n)}.', more: '');
  }
  if (n['nobody'] == true) return (title: 'Not reached', sub: 'The family was not reached: ${unreachedWhy(n)}.', more: '');
  if (str(n['state']) == 'released') {
    final r = str(n['released_reason']);
    return (
      title: 'Sent once cleared',
      sub: 'Held at first; sent on ${dayShort(str(n['released_at']))}${r.isEmpty ? '' : ' (${releasedWords[r] ?? r})'}${how.isEmpty ? '' : ', $how'}.$corrected',
      more: '',
    );
  }
  return (title: 'Sent to the family', sub: 'On ${dayShort(str(n['told_at']))}${how.isEmpty ? '' : ', $how'}, with a link to their family page.$corrected', more: '');
}

/// A file a sheet may be: Excel or CSV, up to 2 MB (the server's limit).
bool isSheetName(String name) {
  final n = name.toLowerCase();
  return n.endsWith('.xlsx') || n.endsWith('.csv');
}

const maxSheetBytes = 2 << 20;

/// A score as typed, as the web reads it: up to three figures and two
/// decimal places, 0 to [max]; blank or ABS is no score (null); anything
/// else is not a score (ok false).
({bool ok, num? v}) scoreOf(String s, num max) {
  final x = s.trim().replaceAll(',', '.');
  if (x.isEmpty || x.toUpperCase() == 'ABS') return (ok: true, v: null);
  if (!RegExp(r'^\d{1,3}(\.\d{1,2})?$').hasMatch(x)) return (ok: false, v: null);
  final n = num.parse(x);
  if (n > max) return (ok: false, v: null);
  return (ok: true, v: n);
}

/// What stands out as a class is checked (the web's standOuts): a subject
/// most failed, a missed exam, a student failing most subjects, then how
/// far the comments are. Short titles (a name), the detail under them, a
/// count at the end; `todo` marks what wants a look (orange), `danger` a
/// subject most of the class failed.
typedef StandOut = ({String title, String sub, String amount, bool todo, bool danger, bool head});

/// What stands out as a class is checked: problems only, one fact a line
/// (a subject most failed, an exam missed, a student failing most). The
/// comments and attendance are their own section; a subject's average is
/// on its row, a student's place on theirs.
List<StandOut> standOuts(Map<String, dynamic> r) {
  final out = <StandOut>[];
  for (final x in maps(r['subjects'])) {
    final n = kobo(x['students']);
    final failed = n - kobo(x['passed']);
    if (n > 0 && failed * 2 > n) {
      out.add((title: str(x['name']), sub: '$failed of $n failed · pass mark ${kobo(r['pass_mark'])}', amount: '', todo: true, danger: true, head: false));
    }
  }
  for (final st in maps(r['students'])) {
    final missed = strs(st['missed_exam']);
    if (missed.isNotEmpty) out.add((title: str(st['name']), sub: 'Missed the ${namesLine(missed)} exam', amount: 'ABS', todo: true, danger: false, head: false));
  }
  for (final st in maps(r['students'])) {
    final counted = kobo(st['counted']);
    final failed = counted - kobo(st['passed']);
    if (counted >= 2 && failed * 2 > counted) {
      out.add((
        title: str(st['name']),
        sub: 'Failed $failed of $counted subjects',
        amount: st['average'] is num ? avg(st['average']) : '',
        todo: true,
        danger: false,
        head: false,
      ));
    }
  }
  return out;
}

/// A correction's state in words.
const correctionWords = {'waiting': 'Waiting', 'approved': 'Approved', 'declined': 'Declined'};

/// A student's session line: "Second 64.1 · Third 67.9 · joined in Second term".
String sessionLine(Map<String, dynamic> st, List<String> terms) {
  final a = (st['averages'] as List?) ?? const [];
  final parts = [
    for (var i = 0; i < terms.length && i < a.length; i++)
      if (a[i] != null) '${termShort(terms[i])} ${avg(a[i])}',
  ];
  final first = a.indexWhere((x) => x != null);
  if (first > 0 && first < terms.length) parts.add('joined in ${terms[first]}');
  return parts.join(' · ');
}

// --- The set-up's checks (the web's setupProblem), before saving ---

const maxTemplates = 10;

int? _whole(String? v) => RegExp(r'^\s*\d{1,3}\s*$').hasMatch(v ?? '') ? int.parse(v!.trim()) : null;

/// Which assessment is the exam, and what a blank score means (the web's
/// examWords).
String examWords(List<Map<String, String>> rows, String missed) {
  final exam = (rows.lastOrNull?['name'] ?? '').trim();
  final blank = missed == 'zero' ? 'blank, it counts as 0' : 'blank, the student is absent';
  return 'The last one${exam.isEmpty ? '' : ', $exam,'} is the exam: $blank.${rows.length > 1 ? ' Any other blank score counts as 0.' : ''}';
}

/// What this term is scored with, once its first scores are in (the web's
/// thisTermWords).
String thisTermWords(Map<String, dynamic> x) {
  final term = str(x['term']);
  return maps(x['differs']).isEmpty
      ? 'Scores are in for $term, so it keeps this set-up. A change to the assessments, grades, pass mark, positions, missed exams or what is rated counts from the next term, unless you then choose it for this term too.'
      : 'Scores were in for $term before the set-up changed, so this term still uses what is above. The new set-up counts from the next term.';
}

/// The question before the new set-up is used for this term too (the web's
/// termChoiceWords).
String termChoiceWords(Map<String, dynamic> x) => [
  for (final d in maps(x['differs']))
    if (d['keeps'] != true) '${str(d['what'])}: ${str(d['term'])}, becomes ${str(d['now'])}.',
  for (final d in maps(x['differs']))
    if (d['keeps'] == true) '${str(d['what'])} stay as they are, as scores are in for them.',
  'Every class’s totals, grades and positions for the term are worked out again. No family is told.',
].join(' ');

/// The question before a new session's classes start from the last one's
/// (the web's fromLastWords).
String fromLastWords(Map<String, dynamic> x) {
  final n = kobo(x['classes']);
  return '${count(n, 'class', 'classes')} with no subjects yet for ${str(x['session'])} ${n == 1 ? 'takes' : 'take'} the subjects, teachers and class teacher ${n == 1 ? 'it' : 'they'} had in ${str(x['from'])}. Each teacher is told in the app. You can change any class after.';
}

/// The assessments: 1 to 6, named once each, whole marks adding up to 100.
String assessmentsProblem(List<Map<String, String>> rows) {
  if (rows.isEmpty) return 'Add at least one assessment, such as Exam.';
  if (rows.length > 6) return 'A school may have up to 6 assessments.';
  final seen = <String>{};
  var total = 0;
  for (final (i, a) in rows.indexed) {
    final name = (a['name'] ?? '').trim();
    if (name.isEmpty) return 'Give assessment ${i + 1} a name, such as CA1 or Exam.';
    if (name.length > 20) return '$name is too long: an assessment’s name can be up to 20 letters.';
    if (!seen.add(name.toLowerCase())) return 'Two assessments are called $name.';
    final max = _whole(a['max']);
    if (max == null || max < 1) return 'Give $name its most marks, a whole number such as 10.';
    total += max;
  }
  return total == 100 ? '' : 'The assessments add up to $total: they must add up to 100.';
}

/// The grades from the highest down, 0 to 100 with no gap or overlap; the pass mark.
String scaleProblem(List<Map<String, String>> rows, String? pass) {
  if (rows.isEmpty) return 'Add the grades, from the highest down.';
  if (rows.length > 12) return 'A scale may have up to 12 grades.';
  var top = 100;
  final grades = <String>{};
  for (final b in rows) {
    final grade = (b['grade'] ?? '').trim();
    if (grade.isEmpty) return 'Give every band a grade, such as A.';
    if (!grades.add(grade.toLowerCase())) return 'Two bands are graded $grade.';
    final from = _whole(b['from']);
    final to = _whole(b['to']);
    if (from == null || from > 100) return 'Say where grade $grade starts: a whole number from 0 to 100.';
    if (to == null || from > to || to > 100) return 'Grade $grade starts where the grade above it does.';
    if (to > top) return 'Grade $grade overlaps the grade above it.';
    if (to < top) return 'Totals ${to + 1} to $top have no grade.';
    top = from - 1;
  }
  if (top >= 0) return 'Totals 0 to $top have no grade.';
  final p = _whole(pass);
  if (p == null || p > 100) return 'The pass mark is a whole number from 0 to 100.';
  return '';
}

/// Grades typed by where each starts, as the server keeps them: from the
/// highest down, each running up to the one above it.
List<Map<String, String>> scaleWhole(List<Map<String, String>> rows) {
  final typed = [...rows];
  // Those not typed yet stay last, for the check to name.
  int at(Map<String, String> r) => _whole(r['from']) ?? -1;
  typed.sort((a, b) => at(b).compareTo(at(a)));
  var top = 100;
  return [
    for (final r in typed)
      () {
        final to = top;
        final from = _whole(r['from']);
        if (from != null) top = from - 1;
        return {...r, 'to': '$to'};
      }(),
  ];
}

/// What teachers rate: up to 12, each once.
String ratingsProblem(List<String> names) {
  final r = [
    for (final n in names)
      if (n.trim().isNotEmpty) n.trim().toLowerCase(),
  ];
  if (r.length > 12) return 'A school may rate up to 12 things.';
  if (r.toSet().length != r.length) return 'A rating is listed twice.';
  return '';
}

/// The head's comments by average: up to 10, none overlapping.
String templatesProblem(List<Map<String, String>> rows) {
  if (rows.length > maxTemplates) return 'Up to $maxTemplates comment templates.';
  final bands = <(int, int)>[];
  for (final (i, r) in rows.indexed) {
    final from = _whole(r['from']);
    final to = _whole(r['to']);
    final text = (r['text'] ?? '').trim();
    if (text.isEmpty) return 'Give template ${i + 1} its comment.';
    if (text.length > 300) return 'Template ${i + 1} is over 300 characters.';
    if (from == null || to == null || from > to || to > 100) return 'Template ${i + 1} needs averages from a lower to a higher number, 0 to 100.';
    for (final (a, b) in bands) {
      if (from <= b && to >= a) return 'Template ${i + 1} overlaps another: an average can take one comment only.';
    }
    bands.add((from, to));
  }
  return '';
}
