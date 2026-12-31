// The school's words and small helpers (docs/schools.md; the web's
// lib/schoolChasing.ts, lib/schoolClearance.ts): how late, how paid, why
// a child is or is not cleared, the reminder rungs.

import '../app/auth.dart';

List<Map<String, dynamic>> maps(Object? v) => (v as List? ?? const []).whereType<Map>().map((m) => m.cast<String, dynamic>()).toList();
Map<String, dynamic>? mapOf(Object? v) => v is Map ? v.cast<String, dynamic>() : null;
int kobo(Object? v) => (v as num?)?.toInt() ?? 0;
String str(Object? v) => v is String ? v : (v == null ? '' : '$v');

/// The school's paths on the server.
const schoolApi = '/v1/schools';

/// What may be read, done, approved; names shown (audited) when they may be.
extension SchoolCan on Auth {
  bool get schoolRead => can('school.read');
  bool get schoolManage => can('school.manage');
  bool get schoolApprove => can('school.approve');
  bool get mayReveal => can('pii.reveal');

  /// `?reveal=true` (or `&reveal=true`) when names may be shown.
  String reveal([String join = '?']) => mayReveal ? '${join}reveal=true' : '';
}

/// Aging buckets (engine/schools/chasing.go Buckets), in order.
const buckets = ['not_due', '0_7', '7_14', '14_30', 'over_30'];
const bucketWords = {'not_due': 'Not yet due', '0_7': '0 to 7 days', '7_14': '7 to 14 days', '14_30': '14 to 30 days', 'over_30': 'Over 30 days'};

/// How parents paid (close.go PaidByWords), short.
const howPaidWords = {'account': 'Into their accounts', 'card': 'Card or POS', 'cash': 'Cash', 'transfer': 'Transfer', 'other': 'Other'};

/// How a payment at the desk was made (cash.go).
const deskWays = [('cash', 'Cash'), ('transfer', 'Transfer'), ('pos', 'POS'), ('other', 'Other')];
String deskWay(String how) => {for (final (k, w) in deskWays) k: w}[how] ?? how;

/// Clearance (clearance.go): the status and why.
const clearanceWords = {'cleared': 'Cleared', 'partly_paid': 'Partly paid', 'not_paid': 'Not paid'};
const clearanceReasons = {
  'paid': 'Paid in full',
  'plan': 'Payment plan in good standing',
  'override': 'Cleared by override',
  'no_fees': 'No fees are set for the class this term',
  'balance': 'A balance is left',
  'no_invoice': 'Not invoiced yet',
};

/// How a student stands in a word. One cleared only because no fees are set
/// for their class yet says that, not Cleared.
String clearanceWord(String status, String reason) => status == 'cleared' && reason == 'no_fees' ? 'No fees yet' : (clearanceWords[status] ?? status);

/// A family's children in a sentence, by admission number.
String childrenWords(Map<String, dynamic> family) {
  final c = [for (final s in maps(family['students'])) if (str(s['status']).isEmpty || str(s['status']) == 'active') str(s['admission_number'])];
  if (c.isEmpty) return 'its children';
  return c.length == 1 ? c.first : '${c.sublist(0, c.length - 1).join(', ')} and ${c.last}';
}

/// What removing a guardian stops, said before it is done.
String removeGuardianWords(Map<String, dynamic> family) =>
    'They get nothing more from the school about ${childrenWords(family)}: no invoices, reminders, receipts or results. Links to the family’s page sent before stop working for everyone in the family.'
    '${maps(family['guardians']).length <= 1 ? ' This family then has no guardian, so nobody gets its messages until you add one.' : ' The other guardians go on getting everything: send them a new link.'}';

/// What a new phone changes, said before it is saved.
String newPhoneWords(Map<String, dynamic> family) =>
    'Messages about ${childrenWords(family)} go to the new number from now on, and nothing more to the old one. Links to the family’s page sent before stop working: send a new one after.';

/// The planned terms that starting [term] leaves behind for good, the earliest first.
List<String> skippedTerms(List<Map<String, dynamic>> sessions, Map<String, dynamic> term) {
  final out = [
    for (final s in sessions)
      for (final t in maps(s['terms']))
        if (str(t['state']) == 'planned' && str(t['id']) != str(term['id']) && str(t['starts_on']).compareTo(str(term['starts_on'])) < 0) (day: str(t['starts_on']), name: '${str(t['name'])} ${str(s['label'])}'),
  ]..sort((a, b) => a.day.compareTo(b.day));
  return [for (final t in out) t.name];
}

/// What starting a term does, said before it is done: what it skips, when
/// it begins, what ends.
String startTermWords(List<Map<String, dynamic>> sessions, Map<String, dynamic> term, {DateTime? now}) {
  final skipped = skippedTerms(sessions, term);
  final names = skipped.length > 1 ? '${skipped.sublist(0, skipped.length - 1).join(', ')} and ${skipped.last}' : (skipped.firstOrNull ?? '');
  final running = [
    for (final s in sessions)
      for (final t in maps(s['terms']))
        if (str(t['state']) == 'current') '${str(t['name'])} ${str(s['label'])}',
  ].firstOrNull;
  final many = skipped.length > 1;
  return [
    if (names.isNotEmpty) 'This skips $names, which ${many ? 'have' : 'has'} not been started. ${many ? 'They' : 'It'} can never be started after this, so no fees can be invoiced for ${many ? 'them' : 'it'}.',
    if (str(term['starts_on']).compareTo(dayKey(now ?? DateTime.now())) > 0) '${str(term['name'])} begins on ${dayWords(str(term['starts_on']))}, not today.',
    'Every active student is enrolled in their class for it.',
    if (running != null) '$running becomes past and read-only.',
    'This cannot be undone.',
  ].join(' ');
}

/// The order a new class is given: after the last one there is.
int nextClassOrder(List<Map<String, dynamic>> classes) {
  final last = classes.fold(0, (n, c) => kobo(c['order']) > n ? kobo(c['order']) : n);
  return last >= 1000 ? 1000 : last + 1;
}

/// The school year after the last one: 2027/2028 after 2026/2027, else the
/// one running now (from August to July).
String nextSessionLabel(List<Map<String, dynamic>> sessions, {DateTime? now}) {
  final n = now ?? DateTime.now();
  final years = [for (final s in sessions) int.tryParse(str(s['label']).split('/').first)].whereType<int>();
  final y = years.isEmpty ? (n.month >= 8 ? n.year : n.year - 1) : years.reduce((a, b) => a > b ? a : b) + 1;
  return '$y/${y + 1}';
}

/// What a promotion does, counted: "2 move up, 1 repeats, 2 graduate".
String promotionWords(Map<String, int> n) {
  String some(String k, String one, String many) => (n[k] ?? 0) == 0 ? '' : '${n[k]} ${n[k] == 1 ? one : many}';
  final parts = [some('promote', 'moves up', 'move up'), some('repeat', 'repeats', 'repeat'), some('leave', 'leaves', 'leave'), some('graduate', 'graduates', 'graduate')].where((x) => x.isNotEmpty);
  return parts.isEmpty ? 'Nobody moves' : parts.join(', ');
}

/// The reminder ladder (web lib/schoolChasing.ts RUNGS).
const rungs = [
  (n: 1, name: 'Gentle', says: 'A reminder of the balance and the account number.'),
  (n: 2, name: 'Firmer', says: 'The balance, and that the due date has passed.'),
  (n: 3, name: 'Final', says: 'The balance, and what happens next.'),
];
String rungName(int n) => rungs.where((r) => r.n == n).map((r) => r.name).firstOrNull ?? '$n';

/// The rung a family is due, by how late (≤7 gentle, ≤14 firmer, else final).
int rungFor(int daysPastDue) => daysPastDue <= 7 ? 1 : (daysPastDue <= 14 ? 2 : 3);

/// "41 days late", "due 21 Sep", "not yet due".
String lateWords(int days, {String dueOn = ''}) {
  if (days > 0) return days == 1 ? '1 day late' : '$days days late';
  if (dueOn.isNotEmpty) return 'due ${dayWords(dueOn)}';
  return 'not yet due';
}

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

/// "Fri 20 Nov" from 2026-11-20 (or a time); the string itself if not a day.
String dayWords(String day, {bool weekday = true}) {
  final d = DateTime.tryParse(day);
  if (d == null) return day;
  final l = day.length > 10 ? d.toUtc().add(const Duration(hours: 1)) : d;
  return '${weekday ? '${_days[l.weekday - 1]} ' : ''}${l.day} ${_months[l.month - 1]}';
}

/// "15:40" in Lagos from a time.
String lagosClock(String at) {
  final d = DateTime.tryParse(at);
  if (d == null) return '';
  final l = d.toUtc().add(const Duration(hours: 1));
  return '${'${l.hour}'.padLeft(2, '0')}:${'${l.minute}'.padLeft(2, '0')}';
}

/// "YYYY-MM-DD" for a day.
/// A day near today in words: "today", "yesterday", else as [dayWords].
String nearDayWords(String day, {DateTime? now}) {
  final today = dayKey(now ?? DateTime.now());
  if (day.startsWith(today)) return 'today';
  final n = now ?? DateTime.now();
  if (day.startsWith(dayKey(DateTime(n.year, n.month, n.day - 1)))) return 'yesterday';
  return dayWords(day);
}

String dayKey(DateTime d) => '${d.year}-${'${d.month}'.padLeft(2, '0')}-${'${d.day}'.padLeft(2, '0')}';

/// A student's line: admission number and class.
String studentLine(Map<String, dynamic> s) => [str(s['admission_number']), str(s['class'])].where((x) => x.isNotEmpty).join(' · ');

/// Whom a person is, by name where shown, else the admission number.
String nameOr(Map<String, dynamic> s) {
  final n = str(s['name']);
  return n.isEmpty || n.contains('•') ? str(s['admission_number']) : n;
}

/// Why a message reached no guardian, from the server's answer ("nobody",
/// "limited"); null when somebody was reached.
String? notReached(Map<String, dynamic>? sent) {
  if (sent?['nobody'] != true) return null;
  if (sent?['limited'] == true) return 'Nothing was sent: their phone had as many messages this hour as one may get. Send it again after the hour.';
  if (str(sent?['expires_at']).startsWith('0001')) return 'Nothing was sent: the student has no family yet. Add a guardian first.';
  return 'Nobody could be reached: no guardian has a phone on file.';
}
