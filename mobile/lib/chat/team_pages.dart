// The team (web Staff.tsx, StaffPerson.tsx, Tasks.tsx; lib/team.ts,
// lib/tasks.ts): the people of the business, added by phone (they join from
// a WhatsApp message), who is in today and who is late, the invitations
// waiting, a person's job, hours, pay for the record, the account they are
// paid to outside payroll (linked by an owner with a passkey; Pay on it) and
// how they are doing; and tasks: the person's own (I'll do it, Done, with a photo when
// asked, Can't), and for those who give them, everyone's (Remind, Give to
// someone else, Call off) and those that repeat.

import 'dart:math' as math;

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart' show ImagePicker, ImageSource;

import '../app/lock.dart' show stepOut;
import '../api/api.g.dart' show ListStaffTasksResponsePeopleItem, Payment, PutStaffPayAccountRequest, SavedObject;
import '../api/transport.dart' show ApiError;
import '../app/passkey.dart' show passkeyProof;
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/forms.dart' show errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart';
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/round_actions.dart' show TkRoundAction;
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox, TkSheet;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'book_sheet.dart' show dayLabel;
import 'due_when.dart' show dueTimeFirst, pickDue;
import 'give_task.dart' show GiveTask, lagosTime, pickClock, roleWords, weekdays, whoChoices;
import 'groups.dart' show askSure, pickOneOf, pickAction;
import 'pay_sheet.dart' show openPay, PaySheet, paymentSentWords, staffPayAction;
import 'payroll_page.dart' show PayrollStaffPage, maySeePayroll;
import 'payroll_team.dart' show addStaffToPayroll;
import 'money_sheets.dart' show dateLabel;
import 'words.dart' show dayKey, naira;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../theme/look.dart';
import 'storefront_orders_page.dart' show groupedPhone, isMasked, whatsappLink;
import 'pick_problem.dart';
import 'saved_fill.dart' show SavedButton, pickSavedPhone;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';
List<String> _strs(Object? v) => (v as List? ?? const []).whereType<String>().toList();

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens Staff.
Future<void> openStaff(BuildContext context, Auth auth) => _push(context, StaffPage(auth: auth));

/// Opens Tasks.
Future<void> openTasks(BuildContext context, Auth auth) => _push(context, TasksPage(auth: auth));

DateTime _lagos(DateTime t) => t.toUtc().add(const Duration(hours: 1));
String _hm(String iso) {
  final d = DateTime.tryParse(iso);
  if (d == null) return '';
  final l = _lagos(d);
  return '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
}

String _dayOf(DateTime t) => _day(t);

String _day(DateTime t) {
  final l = _lagos(t);
  return '${l.year.toString().padLeft(4, '0')}-${l.month.toString().padLeft(2, '0')}-${l.day.toString().padLeft(2, '0')}';
}

// --- team.ts ---

/// team.ts STAFF_ROLES.
const staffRoles = [
  ('cashier', 'Cashier', 'Sells, keeps the stock and works the orders.'),
  ('shift_manager', 'Shift manager', 'A cashier’s work, plus payments and handing the shift over.'),
  ('admin', 'Admin', 'Almost everything, but not billing or owners.'),
];

/// team.ts staffProblem.
String? staffProblem(String name, String phone, String role) {
  if (name.trim().isEmpty) return 'Give their name.';
  if (name.trim().length > 80) return 'A name is at most 80 letters.';
  final digits = phone.replaceAll(RegExp(r'\D'), '');
  if (digits.length < 7 || digits.length > 15 || RegExp(r'^(?:0|234)[1-6]').hasMatch(digits)) return 'Give their mobile number, like 0803 123 4567.';
  if (role.isEmpty) return 'Choose what they do.';
  return null;
}

/// team.ts mayGiveRole: whether a person may give a role: they may do all
/// it can do. The server checks again.
bool mayGiveRole(String role, List<Map<String, dynamic>> list, bool Function(String) can) {
  if (list.isEmpty) return true; // not read yet, or not theirs to read
  final r = list.where((x) => x['name'] == role).firstOrNull;
  return r == null ? can('approval.decide') : _strs(r['permissions']).every(can);
}

/// team.ts personSub.
String personSub(Map<String, dynamic> p) =>
    [_strs(p['roles']).map(roleWords).join(', '), _str(p['phone']).isNotEmpty ? _str(p['phone']) : _str(p['email'])].where((x) => x.isNotEmpty).join(' · ');

/// team.ts inviteSub.
String inviteSub(Map<String, dynamic> x) => [
  _strs(x['roles']).map(roleWords).join(', '),
  _str(x['phone']),
  _str(x['sent_at']).isNotEmpty ? 'sent ${dateLabel(_str(x['sent_at']))}' : 'not sent yet',
].join(' · ');

/// team.ts lengthWords.
String lengthWords(Duration d) {
  final mins = (d.inSeconds / 60).round();
  final h = mins ~/ 60, m = mins % 60;
  String part(int n, String one) => '$n $one${n == 1 ? '' : 's'}';
  if (h == 0) return part(m, 'minute');
  if (m == 0) return part(h, 'hour');
  return '${part(h, 'hour')} ${part(m, 'minute')}';
}

/// team.ts shiftWords.
String shiftWords(Map<String, dynamic> s) {
  if (_str(s['out_at']).isEmpty) return 'Since ${_hm(_str(s['in_at']))}';
  final how = s['out_how'] == 'auto' ? ' · closed by Taskiem' : (s['out_how'] == 'handover' ? ' · handed over' : '');
  final len = DateTime.parse(_str(s['out_at'])).difference(DateTime.parse(_str(s['in_at'])));
  return '${_hm(_str(s['in_at']))} to ${_hm(_str(s['out_at']))} · ${lengthWords(len)}$how';
}

const _short = {'mon': 'Mon', 'tue': 'Tue', 'wed': 'Wed', 'thu': 'Thu', 'fri': 'Fri', 'sat': 'Sat', 'sun': 'Sun'};

/// team.ts rotaWords: days in a row with the same hours said once.
String rotaWords(List<Map<String, dynamic>> rota) {
  if (rota.isEmpty) return 'No usual hours set';
  final order = [for (final d in weekdays) d.$1];
  final sorted = [...rota]..sort((a, b) => order.indexOf(_str(a['day'])) - order.indexOf(_str(b['day'])));
  final runs = <({String from, String to, String start, String end})>[];
  for (final r in sorted) {
    final last = runs.isEmpty ? null : runs.last;
    if (last != null && last.start == r['start'] && last.end == r['end'] && order.indexOf(_str(r['day'])) == order.indexOf(last.to) + 1) {
      runs[runs.length - 1] = (from: last.from, to: _str(r['day']), start: last.start, end: last.end);
    } else {
      runs.add((from: _str(r['day']), to: _str(r['day']), start: _str(r['start']), end: _str(r['end'])));
    }
  }
  return runs.map((r) => '${r.from == r.to ? _short[r.from] : '${_short[r.from]} to ${_short[r.to]}'}, ${r.start} to ${r.end}').join('; ');
}

const _per = {'hour': 'an hour', 'day': 'a day', 'week': 'a week', 'month': 'a month'};

/// team.ts payWords.
String payWords(Map<String, dynamic> p) => p['pay_kobo'] is num && _str(p['pay_per']).isNotEmpty ? '${naira(_int(p['pay_kobo']))} ${_per[p['pay_per']]}' : '';

/// team.ts figureRows: a person's figures as label and words.
List<(String, String)> figureRows(Map<String, dynamic> f) {
  String count(int n, String one) => '$n $one${n == 1 ? '' : 's'}';
  final rows = <(String, String)>[];
  final shifts = _int(f['shifts']);
  rows.add(('Hours', shifts == 0 ? 'None clocked' : '${lengthWords(Duration(minutes: _int(f['minutes'])))} over ${count(shifts, 'shift')}'));
  final lateDays = _strs(f['late_days']).length, missed = _strs(f['missed_days']).length;
  final late = [if (lateDays > 0) 'late on ${count(lateDays, 'day')}', if (missed > 0) 'did not come on ${count(missed, 'day')} they were due'].join(', ');
  if (late.isNotEmpty) rows.add(('Time keeping', late[0].toUpperCase() + late.substring(1)));
  final sales = _map(f['sales']);
  if (_int(sales['count']) > 0) {
    final by = _map(sales['by_how']);
    const words = {'cash': 'Cash', 'transfer': 'Transfer', 'pos': 'POS'};
    final how = [
      for (final k in const ['cash', 'transfer', 'pos'])
        if (by[k] != null) '${words[k]} ${naira(_int(by[k]))}',
    ];
    rows.add(('Sales', '${naira(_int(sales['total_kobo']))} in ${count(_int(sales['count']), 'sale')} (${how.join(', ')})'));
  } else {
    rows.add(('Sales', 'None recorded'));
  }
  final hand = _maps(f['handovers']);
  if (hand.isNotEmpty) {
    final known = hand.where((h) => h['diff_kobo'] != null).toList();
    final diff = known.fold(0, (n, h) => n + _int(h['diff_kobo']));
    final cash = known.isEmpty ? '' : (diff < 0 ? ', ${naira(-diff)} short' : (diff > 0 ? ', ${naira(diff)} over' : ', the cash right'));
    rows.add(('Handovers', '${hand.length}$cash'));
  }
  rows.add(('Orders worked', _int(f['orders']) == 0 ? 'None' : '${_int(f['orders'])}'));
  final t = _map(f['tasks']);
  final parts = [
    if (_int(t['done']) > 0) '${_int(t['done'])} done${_int(t['done_late']) > 0 ? ' (${_int(t['done_late'])} late)' : ''}',
    if (_int(t['open']) > 0) '${_int(t['open'])} open${_int(t['late']) > 0 ? ' (${_int(t['late'])} late)' : ''}',
    if (_int(t['cant']) > 0) '${_int(t['cant'])} sent back',
  ];
  rows.add(('Tasks', parts.isEmpty ? 'None' : parts.join(', ')));
  return rows;
}

/// team.ts profileProblem, for the form's boxes.
String? profileProblem({required String title, required String note, required String pay, required Map<String, ({bool on, String start, String end})> days}) {
  if (title.trim().length > 60) return 'A job title is at most 60 letters.';
  if (note.trim().length > 500) return 'A note is at most 500 letters.';
  final p = pay.replaceAll(RegExp(r'[,\s₦]'), '');
  if (p.isNotEmpty && !RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(p)) return 'The pay is a number of naira, like 80000.';
  for (final (d, label) in weekdays) {
    final x = days[d]!;
    if (!x.on) continue;
    if (!RegExp(r'^\d{2}:\d{2}$').hasMatch(x.start) || !RegExp(r'^\d{2}:\d{2}$').hasMatch(x.end)) return 'Give $label’s hours, like 08:00 and 16:00.';
    if (x.start == x.end) return '$label starts and ends at the same time.';
  }
  return null;
}

// --- tasks.ts ---

/// tasks.ts taskWho.
String taskWho(Map<String, dynamic> t) {
  if (_str(t['to_role']).isEmpty) return _str(t['person']).isNotEmpty ? _str(t['person']) : 'Someone';
  final r = 'any ${roleWords(_str(t['to_role'])).toLowerCase()}';
  return _str(t['taken_by']).isNotEmpty && _str(t['person']).isNotEmpty ? '${t['person']} ($r)' : r;
}

const _weekdaysShort = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// tasks.ts dueWords.
String dueWords(String dueAt, DateTime now) {
  final d = DateTime.tryParse(dueAt);
  if (d == null) return '';
  final k = _day(d);
  final hm = _hm(dueAt);
  if (k == _day(now)) return 'by $hm';
  if (k == _day(now.add(const Duration(days: 1)))) return 'by tomorrow $hm';
  if (k == _day(now.subtract(const Duration(days: 1)))) return 'by yesterday $hm';
  final l = _lagos(d);
  return 'by ${_weekdaysShort[l.weekday - 1]} ${l.day} ${_months[l.month - 1]}, $hm';
}

/// tasks.ts taskSub.
String taskSub(Map<String, dynamic> t, bool mine, DateTime now) {
  final s = _str(t['state']);
  return [
    if (!mine) taskWho(t) else if (_str(t['to_role']).isNotEmpty && _str(t['taken_by']).isEmpty) 'for ${taskWho(t)}',
    if (s == 'open' && _str(t['due_at']).isNotEmpty) dueWords(_str(t['due_at']), now),
    if (s == 'done') doneWords(_str(t['done_at']), now),
    if (s == 'cant') _str(t['cant_why']).isNotEmpty ? 'can’t: “${t['cant_why']}”' : 'sent back',
    if (s == 'cancelled') 'called off',
    if (t['photo'] == true && s == 'open') 'photo when done',
    if (mine && _str(t['giver']).isNotEmpty) 'from ${t['giver']}',
  ].join(' · ');
}

/// tasks.ts repeatWords.
String repeatWords(Map<String, dynamic> r) {
  if (r['every'] == 'day') return 'Every day at ${r['at']}';
  return 'Every ${weekdays.where((w) => w.$1 == r['day']).map((w) => w.$2).firstOrNull ?? 'week'} at ${r['at']}';
}

/// When a task was done: "today 18:10", "yesterday 18:10", "Tue 10 Nov, 18:10".
String doneWords(String doneAt, DateTime now) {
  final d = DateTime.tryParse(doneAt);
  if (d == null) return 'done';
  final k = _day(d);
  final hm = _hm(doneAt);
  if (k == _day(now)) return 'today $hm';
  if (k == _day(now.subtract(const Duration(days: 1)))) return 'yesterday $hm';
  final l = _lagos(d);
  return '${_weekdaysShort[l.weekday - 1]} ${l.day} ${_months[l.month - 1]}, $hm';
}

// --- Staff ---

/// The people of the business: added by phone, who is in today, the
/// invitations waiting, removing someone who has left.
class StaffPage extends StatelessWidget {
  const StaffPage({super.key, required this.auth, this.now});
  final Auth auth;

  /// The time (a test's own).
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _StaffOpen(this));
}

class _StaffOpen extends StatefulWidget {
  const _StaffOpen(this.page);
  final StaffPage page;

  @override
  State<_StaffOpen> createState() => _StaffPageState();
}

class _StaffPageState extends State<_StaffOpen> with Polling {
  Map<String, dynamic>? _view;
  Map<String, dynamic>? _day;
  List<Map<String, dynamic>> _tasks = const [];
  List<Map<String, dynamic>> _roles = const [];
  String? _error;
  String? _actError;
  bool _busy = false;

  Auth get _auth => widget.page.auth;
  DateTime get _now => (widget.page.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
    _auth.transport.send('GET', '/v1/roles').then((r) {
      if (mounted) setState(() => _roles = _maps((r as Map)['roles']));
    }, onError: (Object _) {});
  }

  Future<void> _load() async {
    try {
      final v = (await _auth.transport.send('GET', '/v1/staff') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_view = v, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    try {
      final d = (await _auth.transport.send('GET', '/v1/staff/clock') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _day = d);
    } on Object {
      // No day shown.
    }
    try {
      final x = (await _auth.transport.send('GET', '/v1/staff/tasks') as Map).cast<String, dynamic>();
      if (mounted) setState(() => _tasks = _maps(x['tasks']));
    } on Object {
      // The Tasks tile counts none.
    }
  }

  Future<void> _run(Future<String?> Function() f) async {
    setState(() => (_busy = true, _actError = null));
    try {
      final said = await f();
      if (mounted && said != null) showTkToast(context, said);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _actError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _add() async {
    // The business's own roles after the ready ones, all of them only where
    // this person may give them; the gate only where there is a school.
    final usual = [for (final r in staffRoles) if (mayGiveRole(r.$1, _roles, _auth.can)) r];
    final own = [
      for (final n in _roles.map((r) => _str(r['name'])))
        if (n != 'owner' && !staffRoles.any((s) => s.$1 == n) && mayGiveRole(n, _roles, _auth.can) && (n != 'gate' || _auth.me?.areas?['schools'] != false)) n,
    ];
    final out = await showTkOpenSheet<({bool sent, String name})>(context, (_) => _AddStaff(auth: _auth, usual: usual, own: own));
    if (out == null || !mounted) return;
    showTkToast(
      context,
      out.sent ? 'Invitation sent to ${out.name}' : '${out.name} is added, but the WhatsApp message did not go. Try Send again in a little while.',
      error: !out.sent,
    );
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final v = _view;
    final d = _day;
    final late = d == null ? const <Map<String, dynamic>>[] : _maps(d['late']);
    final shifts = d == null ? const <Map<String, dynamic>>[] : _maps(d['shifts']);
    final invites = v == null ? const <Map<String, dynamic>>[] : _maps(v['invites']);
    final people = v == null ? const <Map<String, dynamic>>[] : _maps(v['people']);
    // Each person's day: in now, been and gone, late, or off; its colour on
    // the page, and its dot on the green.
    ({String word, String under, Color dot, Color ink, int order}) state(Map<String, dynamic> p) {
      final id = _str(p['user_id']);
      final s = shifts.where((x) => x['user_id'] == id).lastOrNull;
      final l = late.where((x) => x['user_id'] == id).firstOrNull;
      if (s != null && _str(s['out_at']).isEmpty) return (word: 'In', under: _hm(_str(s['in_at'])), dot: tkLookOpenPine.limeInk, ink: look.accent, order: 0);
      if (l != null) return (word: 'Late', under: 'late', dot: TkPine.late, ink: look.orangeInk, order: 1);
      if (s != null) return (word: 'Gone', under: 'out ${_hm(_str(s['out_at']))}', dot: tkPineTeal, ink: t.muted, order: 2);
      return (word: 'Not in', under: 'not in', dot: TkPine.soft.withValues(alpha: 0.6), ink: t.muted, order: 3);
    }

    String nameOf(Map<String, dynamic> p) => _str(p['name']).isNotEmpty ? _str(p['name']) : _str(p['email']);
    final ordered = [...people]..sort((a, b) => state(a).order - state(b).order);
    final came = people.where((p) => shifts.any((x) => x['user_id'] == p['user_id'])).length;
    final tasks = _tasks;
    final open = tasks.where((x) => x['state'] == 'open').toList();
    final lateTasks = open.where((x) => x['late'] == true).length;
    final doneToday = tasks.where((x) => x['state'] == 'done' && _str(x['done_at']).isNotEmpty && _day0(_str(x['done_at']), _str(d?['day']))).length;
    // A number shown in part ('•••0101') cannot be called.
    String? phoneOf(String id) => people.where((p) => p['user_id'] == id).map((p) => _str(p['phone'])).where((x) => x.isNotEmpty && !isMasked(x)).firstOrNull;
    final firstLate = late.firstOrNull;
    final latePhone = late.length != 1 ? null : phoneOf(_str(firstLate!['user_id']));
    final lateName = firstLate == null ? '' : _str(firstLate['name']);
    return TkPageScreen(
      title: 'Team',
      description: 'The people who work with you: who is in today, what each one does, and the invitations waiting. Someone clocks in by saying “in” to Taskiem on WhatsApp, Telegram or the Taskiem chat.',
      onRefresh: _load,
      foot: v == null ? null : TkCta(label: 'Add staff', icon: 'b-plus', waits: false, onTap: _add),
      hero: v == null || people.isEmpty
          ? null
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkPineFigure(
                  semanticsLabel: 'Today',
                  label: 'In today',
                  end: d == null ? '' : dayLabel(_str(d['day'])).split(' ').take(3).join(' '),
                  figure: '$came',
                  after: 'of ${people.length}',
                  sub: 'They said “in” to Taskiem on WhatsApp',
                  bottom: 18,
                ),
                // To the screen's edge, and past it as they scroll.
                SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  physics: const BouncingScrollPhysics(),
                  padding: const EdgeInsets.fromLTRB(9, 0, 9, 24),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final p in ordered)
                        SizedBox(
                          width: MediaQuery.textScalerOf(context).scale(74),
                          child: TkFaceUnder(name: nameOf(p), word: state(p).under, dot: state(p).dot, ink: state(p).word == 'Late' ? TkPine.late : null),
                        ),
                    ],
                  ),
                ),
              ],
            ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (_actError != null) TkErrorBox(_actError!),
        if (v == null && _error == null) const TkLoading(rows: 4, label: 'Loading your staff…'),
        if (v != null && firstLate != null)
          TkCallout(
            leading: TkSquare('b-clock', color: look.orange),
            title: late.length == 1 ? '$lateName is late' : '${late.length} are late',
            sub: late.length == 1 ? 'Due at ${firstLate['due']} · not in yet' : late.map((l) => '${l['name']} (${l['due']})').join(', '),
            subLines: 6,
            color: look.orange,
            under: true,
            button: latePhone != null ? 'Call ${lateName.split(' ').first}' : null,
            semantics: 'Call $lateName',
            onPressed: latePhone == null ? null : () => openOrSay(context, () => callPhone(latePhone), 'That number could not be called.'),
          ),
        if (v != null)
          TkPanel(
            inset: 56,
            children: [
              TkListRow(
                title: 'Tasks',
                sub: ['$doneToday done today', if (lateTasks > 0) '$lateTasks late'].join(' · '),
                icon: 'b-check-ring',
                amount: '${open.length} open',
                semanticsLabel: 'Tasks: ${open.length} open${lateTasks > 0 ? ', $lateTasks late' : ''}',
                onTap: () => _go(TasksPage(auth: _auth, now: widget.page.now, backLabel: 'Back to Team')),
              ),
            ],
          ),
        if (v != null)
          TkSection(
            title: 'Your staff',
            count: people.isEmpty ? null : people.length,
            empty: 'No one yet. Add the people who work with you.',
            children: [
              for (final p in ordered)
                () {
                  final name = nameOf(p);
                  final s = state(p);
                  final id = _str(p['user_id']);
                  final shift = shifts.where((x) => x['user_id'] == id).lastOrNull;
                  final due = late.where((x) => x['user_id'] == id).firstOrNull;
                  return TkListRow(
                    title: '$name${p['you'] == true ? ' (you)' : ''}',
                    letters: name,
                    titleLines: 2,
                    sub: [
                      _strs(p['roles']).map(roleWords).join(', '),
                      if (s.word == 'In' && shift != null) 'in since ${_hm(_str(shift['in_at']))}',
                      if (s.word == 'Gone' && shift != null) shiftWords(shift).toLowerCase(),
                      if (s.word == 'Late' && due != null) 'due ${due['due']}',
                      if (s.word == 'Not in') 'not in today',
                      if (p['telegram'] == true) 'on Telegram' else if (p['chat'] != true) 'on the web only',
                    ].where((x) => x.isNotEmpty).join(' · '),
                    subLines: 4,
                    status: s.word,
                    statusAccent: s.word == 'In' || s.word == 'Late' ? (fill: s.ink, ink: s.ink) : null,
                    onTap: () => _go(StaffPersonPage(auth: _auth, user: id, canRemove: p['you'] != true, now: widget.page.now)),
                  );
                }(),
            ],
          ),
        if (invites.isNotEmpty)
          TkSection(
            title: 'Waiting to join',
            count: invites.length,
            children: [
              for (final x in invites)
                () {
                  final who = _str(x['name']).isNotEmpty ? _str(x['name']) : _str(x['phone']);
                  final left = _left(x);
                  return TkListRow(
                    title: who,
                    letters: who,
                    titleLines: 2,
                    sub: [_inviteWho(x), if (left.isNotEmpty) left].where((s) => s.isNotEmpty).join(' · '),
                    subLines: 4,
                    merge: false,
                    onTap: _busy ? null : () => _invite(x, who),
                    semanticsLabel: '$who, waiting to join',
                    trailing: _byLink(x) ? null : TkInWords(label: 'Send again', size: 15, semantics: 'Send again to $who', onTap: _busy ? null : () => _sendAgain(x, who)),
                  );
                }(),
            ],
          ),
      ],
    );
  }

  /// "Shift manager · invited by Ada".
  String _inviteWho(Map<String, dynamic> x) =>
      [_strs(x['roles']).map(roleWords).join(', '), if (_str(x['inviter']).isNotEmpty) 'invited by ${x['inviter']}'].where((s) => s.isNotEmpty).join(' · ');

  /// "5 days left", or that it was not sent.
  String _left(Map<String, dynamic> x) {
    if (x['expired'] == true) return 'ran out, no answer';
    // Its days run even when the message never went.
    if (_str(x['sent_at']).isEmpty) return 'not sent yet';
    final left = DateTime.tryParse(_str(x['expires_at']))?.difference(_now);
    if (left != null && !left.isNegative) return left.inDays == 0 ? 'its last day' : '${left.inDays == 1 ? '1 day' : '${left.inDays} days'} left';
    return '';
  }

  /// Invited by a Telegram link the inviter passed on, or in Slack: Taskiem
  /// cannot send it again.
  bool _byLink(Map<String, dynamic> x) => x['channel'] == 'telegram' || x['channel'] == 'slack';

  /// Whether a time falls on [day] (the clock's today), else today.
  bool _day0(String iso, String day) {
    final d = DateTime.tryParse(iso);
    return d != null && _dayOf(d) == (day.isNotEmpty ? day : _dayOf(DateTime.now()));
  }

  Future<void> _sendAgain(Map<String, dynamic> x, String who) => _run(() async {
    final r = (await _auth.transport.send('POST', '/v1/staff/invites/${Uri.encodeComponent(_str(x['id']))}/send', body: const {}) as Map?) ?? const {};
    if (r['sent'] != true) throw StateError('The WhatsApp message did not go. Try again in a little while.');
    return 'Sent again to $who';
  });

  /// An invitation pressed: send it again, or cancel it after yes.
  Future<void> _invite(Map<String, dynamic> x, String who) async {
    final left = _left(x);
    final phone = _str(x['phone']);
    final pick = await showTkOpenSheet<String>(
      context,
      (context) => TkFormSheet(
        fit: true,
        lead: TkFace(tkInitials(who), size: 56, name: who),
        title: who,
        sub: _inviteWho(x),
        action: _byLink(x) ? 'Close' : 'Send the invitation again',
        actionIcon: _byLink(x) ? null : 'b-send',
        onAction: () => Navigator.of(context).pop(_byLink(x) ? null : 'send'),
        second: 'Cancel the invitation',
        secondDanger: true,
        secondUnder: true,
        onSecond: () => Navigator.of(context).pop('cancel'),
        children: [
          TkFactLines([
            (words: x['channel'] == 'slack' ? 'Joins in Slack' : _byLink(x) ? 'Joins with the Telegram link' : 'Joins on WhatsApp', note: '', end: left),
            if (phone.isNotEmpty && phone != who) (words: 'Their number', note: '', end: groupedPhone(phone)),
          ]),
        ],
      ),
    );
    if (!mounted) return;
    if (pick == 'send') return _sendAgain(x, who);
    if (pick != 'cancel') return;
    final yes = await askSure(context, title: 'Cancel the invitation to $who?', body: 'Join will no longer work.', ok: 'Cancel invitation', cancel: 'Keep it', danger: true, face: who);
    if (!yes) return;
    await _run(() async {
      await _auth.transport.send('DELETE', '/v1/staff/invites/${Uri.encodeComponent(_str(x['id']))}');
      return 'Invitation cancelled';
    });
  }

  Future<void> _go(Widget page) async {
    await _push(context, page);
    await _load();
  }
}

class _AddStaff extends StatefulWidget {
  const _AddStaff({required this.auth, required this.usual, required this.own});
  final Auth auth;
  final List<(String, String, String)> usual;
  final List<String> own;

  @override
  State<_AddStaff> createState() => _AddStaffState();
}

class _AddStaffState extends State<_AddStaff> with TkSending {
  final _name = TextEditingController();
  final _phone = TextEditingController();
  String _role = 'cashier';
  bool _tried = false;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
    _phone.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _phone.dispose();
    super.dispose();
  }

  /// A saved person's or place's phone (saved objects §6.4): the phone
  /// only, one picker at a time.
  bool _picking = false;
  Future<void> _phoneFromSaved() async {
    if (_picking) return;
    setState(() => _picking = true);
    try {
      final v = await pickSavedPhone(context, widget.auth);
      if (v != null && mounted) _phone.text = v;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  Future<void> _send() async {
    setState(() => _tried = true);
    if (staffProblem(_name.text, _phone.text, _role) != null) return;
    await sending(() async {
      final r =
          (await widget.auth.transport.send(
            'POST',
            '/v1/staff/invites',
            body: {
              'name': _name.text.trim(),
              'phone': _phone.text.trim(),
              'roles': [_role],
            },
          ) as Map?)?.cast<String, dynamic>() ??
          const {};
      return (sent: r['sent'] == true, name: _name.text.trim());
    });
  }

  @override
  Widget build(BuildContext context) {
    final problem = staffProblem(_name.text, _phone.text, _role);
    final help = staffRoles.where((r) => r.$1 == _role).map((r) => r.$3).firstOrNull;
    return TkFormSheet(
      fit: true,
      title: 'Add staff',
      wrong: _tried && problem != null ? problem : error,
      action: busy ? 'Sending…' : 'Send the invitation',
      actionIcon: busy ? null : 'b-send',
      onAction: busy ? null : _send,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Their name',
              child: TkTextBox(controller: _name, max: 80, plain: true),
            ),
            TkKitField(
              label: 'Their mobile number',
              hint: 'Taskiem sends them a WhatsApp message to join.',
              child: TkTextBox(
                controller: _phone,
                phone: true,
                hint: '0803 123 4567',
                end: SavedButton(semantics: 'Pick a saved phone number', picking: _picking, busy: busy, onPressed: _phoneFromSaved),
              ),
            ),
            TkKitField(
              field: false,
              label: 'What they do',
              hint: help,
              child: TkChoiceChips<String>(
                label: 'What they do',
                chips: [for (final r in widget.usual) (r.$1, r.$2), for (final r in widget.own) (r, roleWords(r))],
                on: _role,
                onPick: (v) => setState(() => _role = v),
              ),
            ),
          ],
        ),
      ],
    );
  }
}

/// A staff member's linked account, masked: "Moniepoint ••1234".
String payAccountWords(Map<String, dynamic> a) =>
    [_str(a['bank_name']), if (_str(a['last4']).isNotEmpty) '••${_str(a['last4'])}'].where((w) => w.isNotEmpty).join(' ');

/// The step-up operation for where a staff member is paid.
const staffOpAccount = 'staff.account';

// --- one person ---

/// One person of the business: their job, usual hours and pay for the
/// record, and how they are doing.
class StaffPersonPage extends StatelessWidget {
  const StaffPersonPage({super.key, required this.auth, required this.user, this.canRemove = false, this.backLabel = 'Back to Team', this.now});

  /// The time (a test's own).
  final DateTime Function()? now;
  final Auth auth;
  final String user;
  final String backLabel;

  /// Someone other than the person looking: Remove from the business.
  final bool canRemove;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _PersonOpen(this));
}

class _PersonOpen extends StatefulWidget {
  const _PersonOpen(this.page);
  final StaffPersonPage page;

  @override
  State<_PersonOpen> createState() => _StaffPersonPageState();
}

class _StaffPersonPageState extends State<_PersonOpen> {
  Map<String, dynamic>? _p;
  String? _error;
  String _period = 'week';
  Map<String, dynamic>? _figures;
  String? _figuresError;
  bool _busy = false;

  String get _path => '/v1/staff/${Uri.encodeComponent(widget.page.user)}';

  @override
  void initState() {
    super.initState();
    _load();
    _loadFigures();
  }

  Future<void> _load() async {
    try {
      final p = (await widget.page.auth.transport.send('GET', _path) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_p = p, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _loadFigures() async {
    final asked = _period;
    setState(() => (_figures = null, _figuresError = null));
    try {
      final f = (await widget.page.auth.transport.send('GET', '$_path/figures', query: {'period': asked}) as Map).cast<String, dynamic>();
      if (mounted && asked == _period) setState(() => _figures = f);
    } on Object catch (e) {
      if (mounted && asked == _period) setState(() => _figuresError = errorWords(e));
    }
  }

  Future<void> _change(String name, Map<String, dynamic> pr) async {
    final saved = await showTkOpenSheet<bool>(context, (_) => _EditProfile(auth: widget.page.auth, path: _path, profile: pr, name: name));
    if (saved == true && mounted) {
      showTkToast(context, 'Saved');
      // Late and missed days are counted by the hours just changed.
      await Future.wait([_load(), _loadFigures()]);
    }
  }

  bool get _owner => (widget.page.auth.me?.roles as List?)?.contains('owner') ?? false;

  /// The account linked sent (null unlinks it): asked first with no
  /// proof, so what stops it is said before the passkey is asked for;
  /// then the passkey for the staff member (staff.account on their id).
  Future<void> _putAccount(String? savedId) async {
    Future<void> send(Map<String, dynamic>? passkey) =>
        widget.page.auth.api.putStaffPayAccount(user: widget.page.user, body: PutStaffPayAccountRequest(savedId: savedId, passkey: passkey));
    try {
      await send(null);
    } on ApiError catch (e) {
      if (e.status != 403 || e.body['step_up'] == null) rethrow;
      await send(await passkeyProof(widget.page.auth, _str(e.body['operation']).ifEmpty(staffOpAccount), _str(e.body['target']).ifEmpty(widget.page.user)));
    }
  }

  /// Link an account (or change it): one of the business's saved bank
  /// accounts, picked, asked, and confirmed with a passkey.
  Future<void> _link(String name, Map<String, dynamic>? now) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final List<SavedObject> list;
      try {
        list = (await widget.page.auth.api.listSaved(kind: 'bank_account')).saved.where((x) => x.kind == 'bank_account').toList();
      } on Object catch (e) {
        if (mounted) showTkToast(context, errorWords(e), error: true);
        return;
      }
      if (!mounted) return;
      if (list.isEmpty) {
        showTkToast(context, 'The business has no saved bank accounts yet: save theirs under Saved first.', error: true);
        return;
      }
      String titleOf(SavedObject x) => x.title.isEmpty ? '@${x.name}' : x.title;
      final was = now == null ? null : _str(now['saved_id']);
      final id = await pickOneOf(
        context,
        title: 'Where we pay $name',
        open: true,
        icon: 'b-bank',
        searchHint: list.length > 8 ? 'Search saved accounts' : null,
        choices: [
          for (final x in list)
            if (x.id != was) (x.id, titleOf(x), ['@${x.name}', x.hint].where((w) => w.isNotEmpty).join(' · ')),
        ],
      );
      if (id == null || !mounted) return;
      final x = list.firstWhere((x) => x.id == id);
      final yes = await askSure(
        context,
        title: 'Pay $name here from now on?',
        body: '${[titleOf(x), x.hint].where((w) => w.isNotEmpty).join(': ')}. Pay on their page goes there. You confirm with your passkey.',
        ok: now == null ? 'Link it' : 'Change it',
        cancel: 'Not now',
        face: name,
      );
      if (!yes || !mounted) return;
      await _putAccount(id);
      if (!mounted) return;
      showTkToast(context, now == null ? 'Linked' : 'Changed');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _unlink(String name) async {
    if (_busy) return;
    final yes = await askSure(
      context,
      title: 'Unlink $name’s account?',
      body: 'Pay on their page stops until an account is linked again. The saved account stays saved.',
      ok: 'Unlink',
      cancel: 'Keep it',
      danger: true,
      face: name,
    );
    if (!yes || !mounted) return;
    setState(() => _busy = true);
    try {
      await _putAccount(null);
      if (!mounted) return;
      showTkToast(context, 'Unlinked');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Pay on a staff member: the Pay sheet, to the account linked to them,
  /// for wages unless changed.
  Future<void> _pay(String name) async {
    final paid = await openPay<Payment>(context, (_) => PaySheet(auth: widget.page.auth, action: staffPayAction(name), staffId: widget.page.user, from: 'tools'),
    );
    if (paid != null && mounted) showTkToast(context, '${paymentSentWords(paid)}: ${naira(paid.amountKobo)} to $name');
  }

  /// Where we pay them: the account linked (masked), and for owners Link,
  /// Change, Unlink (Pay is on the green); salaries are Payrolla's.
  Widget _whereWePay(Map<String, dynamic> p, String name) {
    final a = p['pay_account'] is Map ? _map(p['pay_account']) : null;
    final owner = _owner;
    return TkSection(
      title: 'Where we pay them',
      inset: 56,
      children: [
        if (a != null)
          TkListRow(
            title: _str(a['title']).isNotEmpty ? _str(a['title']) : '@${_str(a['name'])}',
            sub: [payAccountWords(a), _str(a['account_name'])].where((w) => w.isNotEmpty).join(' · '),
            titleLines: 2,
            subLines: 4,
            icon: 'b-bank',
            foot: !owner
                ? null
                : Padding(
                    // Under the row's own words.
                    padding: const EdgeInsets.only(left: 6),
                    child: Wrap(
                    spacing: 6,
                    children: [
                      TkInWords(label: 'Change', size: 15, flush: true, room: const EdgeInsets.fromLTRB(0, 8, 14, 15), semantics: 'Change where $name is paid', onTap: _busy ? null : () => _link(name, a)),
                      TkInWords(label: 'Unlink', size: 15, danger: true, room: const EdgeInsets.fromLTRB(0, 8, 14, 15), semantics: 'Unlink $name’s account', onTap: _busy ? null : () => _unlink(name)),
                    ],
                  )),
          )
        else
          TkListRow(
            title: 'No account linked',
            sub: owner ? 'Link a saved account, with your passkey' : 'An owner links a saved account',
            subLines: 3,
            icon: 'b-bank',
            alsoTaps: owner && !_busy ? () => _link(name, null) : null,
            trailing: owner ? TkInWords(label: 'Link', size: 15, semantics: 'Link an account for $name', onTap: _busy ? null : () => _link(name, null)) : null,
          ),
        if (maySeePayroll(widget.page.auth) && widget.page.auth.can('payroll.read'))
          () {
            final pr = p['payrolla'] is Map ? _map(p['payrolla']) : null;
            final who = pr == null ? '' : _str(pr['name']);
            return TkListRow(
              title: pr == null ? 'In Payrolla' : 'In Payrolla: ${who.isEmpty ? 'linked' : who}',
              titleLines: 2,
              sub: pr == null ? 'Not linked yet · salaries are paid through Payrolla' : 'Their salary is paid through Payrolla',
              subLines: 3,
              icon: 'b-calendar',
              trailing: const TkGoes(),
              semanticsLabel: pr == null ? '$name is not linked in Payrolla. Staff in Payrolla' : '$name is $who in Payrolla. Staff in Payrolla',
              onTap: () => _push(context, PayrollStaffPage(auth: widget.page.auth, backLabel: 'Back to $name')).then((_) => _load()),
            );
          }()
        else
          const TkListRow(title: 'Salaries', sub: 'Paid through Payrolla, not here', icon: 'b-calendar'),
        if (maySeePayroll(widget.page.auth) && widget.page.auth.can('payroll.prepare') && p['payrolla'] is! Map)
          TkListRow(
            title: 'Add to payroll',
            icon: 'b-plus',
            accent: true,
            semanticsLabel: 'Add $name to payroll',
            onTap: _busy ? null : () => _addToPayroll(name),
          ),
      ],
    );
  }

  Future<void> _addToPayroll(String name) async {
    setState(() => _busy = true);
    try {
      if (await addStaffToPayroll(context, widget.page.auth, widget.page.user, name)) await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _remove(Map<String, dynamic> p, String name) async {
    final yes = await askSure(
      context,
      title: 'Remove $name from the business?',
      body: 'They lose ${_strs(p['roles']).map(roleWords).join(', ')}; what they did stays. Their open tasks go back to whoever gave them, and tasks that repeat for them stop. This page closes, so note the hours and pay you still need from it first.',
      ok: 'Remove',
      cancel: 'Keep them',
      danger: true,
      face: name,
    );
    if (!yes || !mounted) return;
    try {
      await widget.page.auth.transport.send('POST', '$_path/remove', body: const {});
      if (!mounted) return;
      showTkToast(context, '$name removed');
      Navigator.of(context).maybePop();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _p;
    final name = p == null ? '' : (_str(p['name']).isNotEmpty ? _str(p['name']) : (_str(p['email']).isNotEmpty ? _str(p['email']) : 'Someone'));
    final pr = p == null ? const <String, dynamic>{} : _map(p['profile']);
    final f = _figures;
    final phone = p == null ? '' : _str(p['phone']);
    final job = _str(pr['title']).isNotEmpty ? _str(pr['title']) : (p == null ? '' : _strs(p['roles']).map(roleWords).join(', '));
    void change() => _change(name, pr);
    return TkPageScreen(
      title: p == null ? 'Staff' : name,
      lead: p == null ? null : TkFace(tkInitials(name), size: 46, name: name),
      sub: p == null ? null : [job, if (phone.isNotEmpty) groupedPhone(phone) else _str(p['email'])].where((x) => x.isNotEmpty).join(' · '),
      backLabel: widget.page.backLabel,
      onRefresh: () async {
        await _load();
        await _loadFigures();
      },
      menu: [if (p != null) ('Change their job, hours and pay', change)],
      under: p == null
          ? null
          : TkChips<String>(
              label: 'Show',
              line: false,
              chips: const [('day', 'Today'), ('week', 'This week'), ('month', 'This month')],
              on: _period,
              onPick: (v) {
                if (_period == v) return;
                setState(() => _period = v);
                _loadFigures();
              },
            ),
      hero: p == null ? null : _green(p, name, phone, f),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (p == null && _error == null) const TkLoading(rows: 4, label: 'Loading…'),
        if (_figuresError != null) TkErrorBox(_figuresError!),
        if (p != null && f == null && _figuresError == null) const TkLoading(rows: 3, label: 'Loading their figures…'),
        if (p != null && f != null) _did(f),
        if (p != null)
          TkSection(
            title: 'Their job',
            inset: 56,
            trailing: TkInWords(label: 'Change', size: 15, semantics: 'Change their job, hours and pay', onTap: change),
            children: [
              TkListRow(
                title: job.isEmpty ? 'What they do' : job,
                titleLines: 2,
                sub: [
                  if (_str(pr['started_on']).isNotEmpty) 'Since ${dateLabel(_str(pr['started_on']))}',
                  p['telegram'] == true ? 'on Telegram' : p['chat'] == true ? 'on chat' : 'on the web only',
                ].join(' · '),
                icon: 'b-people',
              ),
              TkListRow(title: 'Hours', sub: rotaWords(_maps(pr['rota'])), subLines: 8, icon: 'b-clock'),
              TkListRow(
                title: 'Pay',
                sub: payWords(pr).isEmpty ? 'Not set · for your records' : 'For your records',
                icon: 'b-cash',
                amountKobo: payWords(pr).isEmpty ? null : _int(pr['pay_kobo']),
                amountSub: payWords(pr).isEmpty ? null : _per[pr['pay_per']],
              ),
              if (_str(pr['note']).isNotEmpty) TkListRow(title: 'Note', sub: _str(pr['note']), subLines: 20, icon: 'b-note'),
            ],
          ),
        if (p != null) _whereWePay(p, name),
        if (p != null && widget.page.canRemove)
          tkOnLine(TkWordsLine(TkInWords(label: 'Remove $name from the business', size: 15.5, flush: true, danger: true, semantics: 'Remove $name', onTap: () => _remove(p, name)))),
      ],
    );
  }

  static String _count(int n, String one) => '$n $one${n == 1 ? '' : 's'}';

  /// The green: the hours worked, time keeping, this week's days, and
  /// calling, writing to or paying them.
  Widget _green(Map<String, dynamic> p, String name, String phone, Map<String, dynamic>? f) {
    final wa = whatsappLink(phone);
    final minutes = _int(f?['minutes']);
    final shifts = _int(f?['shifts']);
    final lateDays = _strs(f?['late_days']);
    final missed = _strs(f?['missed_days']);
    final keeping = [
      if (shifts > 0) lateDays.isEmpty ? 'never late' : 'late ${lateDays.length == 1 ? 'once' : '${lateDays.length} times'}',
      if (shifts > 0 || missed.isNotEmpty) missed.isEmpty ? 'no days missed' : '${_count(missed.length, 'day')} missed',
    ].join(' · ');
    final actions = [
      if (phone.isNotEmpty && !isMasked(phone)) TkRoundAction(icon: 'b-phone', label: 'Call', semantics: 'Call $name', onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.')),
      if (wa != null) TkRoundAction(icon: 'b-chat', label: 'WhatsApp', semantics: 'WhatsApp $name', onTap: () => openOrSay(context, () => openOutside(Uri.parse(wa)), 'WhatsApp could not be opened.')),
      if (p['pay_account'] is Map && widget.page.auth.can('money.pay')) TkRoundAction(icon: 'b-cash', label: 'Pay', semantics: 'Pay $name', onTap: () => _pay(name)),
    ];
    return TkPineFigure(
      label: 'Hours worked',
      end: f == null || shifts == 0 ? '' : _count(shifts, 'shift'),
      figure: f == null ? (_figuresError == null ? '…' : '–') : (shifts == 0 ? 'None' : '${minutes ~/ 60}h ${(minutes % 60).toString().padLeft(2, '0')}m'),
      sub: f == null ? '' : [if (shifts == 0) 'No shifts clocked', if (keeping.isNotEmpty) keeping].join(' · '),
      children: [
        if (f != null && _period == 'week') ...[
          const SizedBox(height: 16),
          TkWeekRounds(_week(p, _strs(f['came_days']), lateDays, missed)),
          if (lateDays.isNotEmpty || missed.isNotEmpty)
            TkPineKey(top: 14, [
              if (lateDays.isNotEmpty) (color: TkPine.late, words: 'Late', n: null),
              if (missed.isNotEmpty) (color: tkLookOpenPine.redInk, words: 'Missed', n: null),
            ]),
        ],
        if (actions.isNotEmpty) TkPineActions(items: actions),
      ],
    );
  }

  /// This week's days, Monday first: late, missed, and those they came, as
  /// the server says each (`came_days`): a day it does not name stays empty.
  List<({String letter, String date, String said, Color? fill, bool faint})> _week(Map<String, dynamic> p, List<String> came, List<String> late, List<String> missed) {
    final now = _lagos((widget.page.now ?? DateTime.now)());
    final today = DateTime.utc(now.year, now.month, now.day);
    final monday = today.subtract(Duration(days: now.weekday - 1));
    String key(DateTime d) => '${d.year.toString().padLeft(4, '0')}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';
    final due = {for (final r in _maps(_map(p['profile'])['rota'])) _str(r['day'])};
    return [
      for (var i = 0; i < 7; i++)
        () {
          final d = monday.add(Duration(days: i));
          final k = key(d);
          final (word, fill) = missed.contains(k)
              ? ('missed', tkLookOpenPine.redInk)
              : late.contains(k)
              ? ('late', TkPine.late)
              : came.contains(k)
              ? (due.contains(weekdays[i].$1) ? 'in on time' : 'in', tkLookOpenPine.limeInk)
              : ('', null);
          return (letter: _weekdaysShort[i], date: '${d.day}', said: word.isEmpty ? '' : '${weekdays[i].$2} $word', fill: fill, faint: d.isAfter(today));
        }(),
    ];
  }

  /// What they did in the period: sales, tasks, the till at handover.
  Widget _did(Map<String, dynamic> f) {
    final sales = _map(f['sales']);
    final sold = _int(sales['count']);
    final hand = _maps(f['handovers']).where((h) => h['diff_kobo'] != null).toList();
    final diff = hand.fold(0, (n, h) => n + _int(h['diff_kobo']));
    final tk = _map(f['tasks']);
    return TkSection(
      title: switch (_period) { 'day' => 'Today', 'month' => 'This month', _ => 'This week' },
      inset: 56,
      children: [
        TkListRow(
          title: 'Sales',
          sub: [if (sold > 0) _count(sold, 'sale') else 'none recorded', if (_int(f['orders']) > 0) _count(_int(f['orders']), 'order')].join(' · '),
          icon: 'b-bag',
          amount: sold == 0 ? 'None' : null,
          amountKobo: sold == 0 ? null : _int(sales['total_kobo']),
        ),
        TkListRow(
          title: 'Tasks',
          sub: [
            if (_int(tk['done_late']) > 0) '${_int(tk['done_late'])} late',
            if (_int(tk['open']) > 0) '${_int(tk['open'])} open',
            if (_int(tk['cant']) > 0) '${_int(tk['cant'])} sent back',
          ].join(' · ').ifEmpty('none open'),
          icon: 'b-check-ring',
          amount: '${_int(tk['done'])} done',
        ),
        TkListRow(
          title: 'Till',
          sub: hand.isEmpty ? 'no handover' : (diff == 0 ? _count(hand.length, 'handover') : 'at handover'),
          icon: 'b-cash',
          amount: hand.isEmpty ? '–' : (diff == 0 ? 'Right' : '${naira(diff.abs())} ${diff < 0 ? 'short' : 'over'}'),
        ),
      ],
    );
  }
}

extension on String {
  String ifEmpty(String other) => isEmpty ? other : this;
}

class _EditProfile extends StatefulWidget {
  const _EditProfile({required this.auth, required this.path, required this.profile, required this.name});
  final String name;
  final Auth auth;
  final String path;
  final Map<String, dynamic> profile;

  @override
  State<_EditProfile> createState() => _EditProfileState();
}

class _EditProfileState extends State<_EditProfile> with TkSending {
  late final _title = TextEditingController(text: _str(widget.profile['title']));
  late String _started = _str(widget.profile['started_on']);
  late final _note = TextEditingController(text: _str(widget.profile['note']));
  late final _pay = TextEditingController(text: widget.profile['pay_kobo'] is num ? naira(_int(widget.profile['pay_kobo'])).substring(1) : '');
  late String _per = _str(widget.profile['pay_per']).isNotEmpty ? _str(widget.profile['pay_per']) : 'month';
  late final Map<String, ({bool on, String start, String end})> _days = {
    for (final (d, _) in weekdays)
      d: () {
        final r = _maps(widget.profile['rota']).where((x) => x['day'] == d).firstOrNull;
        return (on: r != null, start: r == null ? '08:00' : _str(r['start']), end: r == null ? '16:00' : _str(r['end']));
      }(),
  };
  bool _tried = false;

  List<TextEditingController> get _boxes => [_title, _note, _pay];

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _pickStarted() async {
    // One already there may be taken off again, as it could be when typed.
    if (_started.isNotEmpty) {
      final what = await pickAction(context, title: 'The day they started', actions: const [('pick', 'Choose another day', 'b-calendar', false), ('none', 'Take the date off', 'b-x', true)]);
      if (what == null || !mounted) return;
      if (what == 'none') return setState(() => _started = '');
    }
    final now = DateTime.now();
    final had = DateTime.tryParse(_started) ?? now;
    final d = await showDatePicker(context: context, initialDate: had, firstDate: DateTime(math.min(1970, had.year)), lastDate: DateTime(math.max(now.year, had.year) + 1, 12, 31));
    if (d != null && mounted) setState(() => _started = dayKey(d));
  }

  Future<void> _pickTime(String day, {required bool end}) async {
    final x = _days[day]!;
    final at = await pickClock(context, end ? x.end : x.start);
    if (at != null && mounted) setState(() => _days[day] = (on: x.on, start: end ? x.start : at, end: end ? at : x.end));
  }

  String? get _problem => profileProblem(title: _title.text, note: _note.text, pay: _pay.text, days: _days);

  Future<void> _save() async {
    setState(() => _tried = true);
    if (_problem != null) return;
    final pay = _pay.text.replaceAll(RegExp(r'[,\s₦]'), '');
    final body = {
      'title': _title.text.trim(),
      if (_started.isNotEmpty) 'started_on': _started,
      'note': _note.text.trim(),
      if (pay.isNotEmpty) ...{'pay_kobo': nairaKobo(pay), 'pay_per': _per},
      'rota': [
        for (final (d, _) in weekdays)
          if (_days[d]!.on) {'day': d, 'start': _days[d]!.start, 'end': _days[d]!.end},
      ],
    };
    await sending(() async {
      await widget.auth.transport.send('PUT', '${widget.path}/profile', body: body);
      return true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final problem = _problem;
    return TkFormSheet(
      title: 'Change ${widget.name}',
      wrong: _tried && problem != null ? problem : error,
      action: busy ? 'Saving…' : 'Save',
      onAction: busy ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      // Nothing given back: a save still going is then waited for.
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkTwoFields(
              TkKitField(
                label: 'Job title',
                child: TkTextBox(controller: _title, max: 60, hint: 'Head chef'),
              ),
              TkKitField(
                label: 'Started',
                field: false,
                child: TkPickBox(label: 'The day they started', shown: _started.isEmpty ? 'Not set' : dateLabel(_started), empty: _started.isEmpty, icon: 'b-calendar', onTap: _pickStarted),
              ),
            ),
            TkKitField(
              label: 'Pay, for your records',
              child: TkTextBox(controller: _pay, money: true, prefix: '₦', figure: 31, hint: '80,000'),
            ),
            TkChoiceChips<String>(
              label: 'Paid by',
              chips: const [('hour', 'an hour'), ('day', 'a day'), ('week', 'a week'), ('month', 'a month')],
              said: const {'hour': 'Per: an hour', 'day': 'Per: a day', 'week': 'Per: a week', 'month': 'Per: a month'},
              on: _per,
              onPick: (v) => setState(() => _per = v),
            ),
            Text('Leave it empty for none. Only people who manage staff see it.', style: tkText(size: 14, lineHeight: 1.42, color: TkTheme.tokens(context).muted)),
          ],
        ),
        TkSection(
          title: 'Usual hours',
          inset: 56,
          lead: const Padding(
            padding: EdgeInsets.only(bottom: 4),
            child: TkSheetWords('Clocking in is measured against these. An end before the start runs past midnight.'),
          ),
          children: [
            for (final (d, label) in weekdays)
              () {
                final x = _days[d]!;
                return TkListRow(
                  title: label,
                  quiet: !x.on,
                  leading: SizedBox(width: 28, child: Center(child: TkRoundTick(x.on))),
                  merge: false,
                  semanticsLabel: '$label, ${x.on ? 'works' : 'off'}',
                  onTap: () => setState(() => _days[d] = (on: !x.on, start: x.start, end: x.end)),
                  status: x.on ? null : 'Off',
                  trailing: x.on ? TkTimes(what: label, from: x.start, to: x.end, onFrom: () => _pickTime(d, end: false), onTo: () => _pickTime(d, end: true)) : null,
                );
              }(),
          ],
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Note',
              child: TkTextBox(controller: _note, lines: 3, max: 500),
            ),
          ],
        ),
      ],
    );
  }
}

// --- tasks ---

/// Picks a photo for a task done with one (a test stands in for it).
typedef TaskPhotoPick = Future<({List<int> bytes, String name})?> Function({required bool camera});

TaskPhotoPick pickTaskPhoto = ({required bool camera}) async {
  final x = await stepOut(() => ImagePicker().pickImage(source: camera ? ImageSource.camera : ImageSource.gallery, imageQuality: 85, maxWidth: 2000));
  if (x == null) return null;
  return (bytes: await x.readAsBytes(), name: x.name.toLowerCase().endsWith('.png') ? x.name : '${x.name.split('.').first}.jpg');
};

/// Tasks: the person's own and, for those who give them, everyone's and
/// those that repeat.
class TasksPage extends StatelessWidget {
  const TasksPage({super.key, required this.auth, this.now, this.backLabel = 'Back'});
  final Auth auth;

  /// Where Back goes, said ("Back to Team").
  final String backLabel;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _TasksOpen(this));
}

class _TasksOpen extends StatefulWidget {
  const _TasksOpen(this.page);
  final TasksPage page;

  @override
  State<_TasksOpen> createState() => _TasksPageState();
}

class _TasksPageState extends State<_TasksOpen> with Polling {
  Map<String, dynamic>? _mine;
  Map<String, dynamic>? _all;
  bool _everyone = false;

  /// The repeating tasks shown in the list's place.
  bool _repeating = false;
  String? _error;
  String? _actError;
  bool _busy = false;
  String _said = '';

  Auth get _auth => widget.page.auth;
  DateTime get _now => (widget.page.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
  }

  Future<void> _load() async {
    // The list asked for, whichever tab is on by the time it comes.
    final all = _everyone;
    try {
      final r = await _read(all: all);
      if (mounted) setState(() => (all ? _all = r : _mine = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
      return;
    }
    // The other tab's number: before it is opened, and after what is done here.
    if (_mine?['give'] != true) return;
    try {
      final r = await _read(all: !all);
      if (mounted) setState(() => all ? _mine = r : _all = r);
    } on Object {
      // The tab says the number it had, or none.
    }
  }

  Future<Map<String, dynamic>> _read({required bool all}) async => (await _auth.transport.send('GET', '/v1/staff/tasks', query: all ? {'all': 'true'} : null) as Map).cast<String, dynamic>();

  Future<void> _run(Future<void> Function() f, String done) async {
    setState(() => (_busy = true, _actError = null, _said = ''));
    try {
      await f();
      if (mounted) setState(() => _said = done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => _actError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  String _path(Map<String, dynamic> t, [String rest = '']) => '/v1/staff/tasks/${Uri.encodeComponent(_str(t['id']))}$rest';

  List<ListStaffTasksResponsePeopleItem> get _people => [for (final p in _maps(_mine?['people'])) ListStaffTasksResponsePeopleItem.fromJson(p)];

  Future<void> _give() async {
    final given = await showTkOpenSheet<bool>(context, (_) => GiveTask(auth: _auth, people: _people, now: widget.page.now, title: 'Give a task'));
    if (given == true && mounted) {
      setState(() => _said = 'Task given. They hear in their chat.');
      await _load();
    }
  }

  Future<void> _done(Map<String, dynamic> t) async {
    if (t['photo'] != true) return _run(() => _auth.transport.send('POST', _path(t, '/done'), body: const {}), 'Done. Thank you.');
    final from = await pickAction(context, title: 'A photo of it done', actions: const [('camera', 'Take a photo', 'b-camera', false), ('gallery', 'Choose from your photos', 'b-upload', false)]);
    if (from == null || !mounted) return;
    final ({List<int> bytes, String name})? picked;
    try {
      picked = await pickTaskPhoto(camera: from == 'camera');
    } on Object catch (e) {
      // The camera refused or not there: said, and the task stays to do.
      if (mounted) sayPickProblem(context, e, camera: from == 'camera');
      return;
    }
    final photo = picked;
    if (photo == null || !mounted) return;
    await _run(
      () => _auth.transport.upload(
        _path(t, '/done'),
        bytes: photo.bytes,
        filename: photo.name,
        type: photo.name.endsWith('.png') ? 'image/png' : 'image/jpeg',
        field: 'photo',
      ),
      'Done, with the photo. Thank you.',
    );
  }

  Future<void> _cant(Map<String, dynamic> t) async {
    final why = await showTkOpenSheet<String>(context, (_) => _Why(task: t));
    if (why == null) return;
    await _run(() => _auth.transport.send('POST', _path(t, '/cant'), body: {'why': why}), 'Sent back to ${t['giver']}');
  }

  Future<void> _pass(Map<String, dynamic> t) async {
    final choices = whoChoices(_people);
    final who = await pickOneOf(
      context,
      title: 'Who it is for now',
      open: true,
      faces: true,
      icons: {for (final (v, _) in choices) if (v.startsWith('role:')) v: 'b-people'},
      searchHint: choices.length > 12 ? 'Search your staff' : null,
      choices: [for (final (v, words) in choices) (v, words, '')],
    );
    if (who == null || who.isEmpty) return;
    final i = who.indexOf(':');
    final kind = who.substring(0, i), id = who.substring(i + 1);
    // One with a time: the time it has, or a new one for them.
    String? due;
    if (_str(t['due_at']).isNotEmpty && mounted) {
      final when = await pickAction(context, title: 'When is it due?', actions: const [('keep', 'Keep the time it has', 'b-clock', false), ('new', 'Choose a new time', 'b-calendar', false)]);
      if (when == null || !mounted) return;
      if (when == 'new') {
        final d = await pickDue(context, on: dayKey(_now), at: dueTimeFirst, now: _now);
        if (d == null || d.on.isEmpty) return;
        due = lagosTime(d.on, d.at.isEmpty ? '23:59' : d.at).toIso8601String();
      }
    }
    await _run(
      () => _auth.transport.send('POST', _path(t, '/give'), body: {if (kind == 'user') 'to_user': id else 'to_role': id, 'due_at': ?due}),
      'Given. They hear in their chat.',
    );
  }

  /// A task pressed: what else can be done to it.
  Future<void> _more(Map<String, dynamic> task) async {
    final what = _str(task['what']);
    final open = task['state'] == 'open';
    final mine = !_everyone;
    final free = open && _str(task['to_role']).isNotEmpty && _str(task['taken_by']).isEmpty;
    final choices = [
      if (_str(task['photo_url']).isNotEmpty) (key: 'photo', words: 'See the photo', icon: 'b-camera', danger: false),
      // A role's task shows I'll do it; taken or done straight away from here.
      if (mine && free) (key: 'take', words: 'I’ll do it', icon: 'b-hand', danger: false),
      if (mine && open) (key: 'done', words: task['photo'] == true ? 'Done, with a photo' : 'Done', icon: task['photo'] == true ? 'b-camera' : 'b-check-ring', danger: false),
      if (!mine && open) (key: 'remind', words: 'Remind ${taskWho(task)}', icon: 'b-bell', danger: false),
      if (!mine && (open || task['state'] == 'cant')) (key: 'pass', words: 'Give to someone else', icon: 'b-people', danger: false),
      if (mine && open) (key: 'cant', words: 'Can’t do it', icon: 'b-x', danger: true),
      if (!mine && (open || task['state'] == 'cant')) (key: 'off', words: 'Call it off', icon: 'b-trash', danger: true),
    ];
    if (choices.isEmpty) return;
    final sub = taskSub(task, mine, _now);
    final pick = await showTkOpenSheet<String>(
      context,
      (context) => TkAppLook(
        child: TkSheet(
          title: what,
          crumb: sub.isEmpty ? null : sub[0].toUpperCase() + sub.substring(1),
          fit: true,
          body: ListView(
            shrinkWrap: true,
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
            children: [
              TkPanel(
                inset: 56,
                children: [
                  for (final c in choices) TkListRow(title: c.words, titleLines: 2, icon: c.icon, danger: c.danger, trailing: c.danger ? null : const TkGoes(), onTap: () => Navigator.of(context).pop(c.key)),
                ],
              ),
            ],
          ),
        ),
      ),
    );
    if (!mounted) return;
    switch (pick) {
      case 'photo':
        await openOrSay(context, () => openInBrowser(Uri.parse(_str(task['photo_url']))), 'The photo could not be opened.');
      case 'take':
        await _take(task);
      case 'done':
        await _done(task);
      case 'cant':
        await _cant(task);
      case 'remind':
        await _remind(task);
      case 'pass':
        await _pass(task);
      case 'off':
        final yes = await askSure(context, title: 'Call off “$what”?', body: '${taskWho(task)} hears it is called off.', ok: 'Call it off', cancel: 'Keep it', danger: true, icon: 'b-hand');
        if (yes) await _run(() => _auth.transport.send('DELETE', _path(task)), 'Called off');
    }
  }

  Future<void> _take(Map<String, dynamic> task) => _run(() => _auth.transport.send('POST', _path(task, '/take'), body: const {}), 'It is yours');
  Future<void> _remind(Map<String, dynamic> task) => _run(() => _auth.transport.send('POST', _path(task, '/remind'), body: const {}), 'Reminded ${taskWho(task)}');

  Widget _row(TkLook look, Map<String, dynamic> task, DateTime now) {
    final what = _str(task['what']);
    final open = task['state'] == 'open';
    final mine = !_everyone;
    final free = open && _str(task['to_role']).isNotEmpty && _str(task['taken_by']).isEmpty;
    final late = open && task['late'] == true;
    final done = task['state'] == 'done';
    final Widget? end = mine && free
        ? TkSmallButton(label: 'I’ll do it', semantics: 'I’ll do it: $what', primary: true, roomy: true, onPressed: _busy ? null : () => _take(task))
        : mine && open
        ? TkSmallButton(label: 'Done', semantics: '${task['photo'] == true ? 'Done, with a photo' : 'Done'}: $what', primary: true, roomy: true, onPressed: _busy ? null : () => _done(task))
        : !mine && open
        ? TkInWords(label: 'Remind', size: 15, semantics: 'Remind ${taskWho(task)}: $what', onTap: _busy ? null : () => _remind(task))
        : _str(task['photo_url']).isNotEmpty
        ? const TkEndMark('b-camera', said: 'With a photo')
        : null;
    var sub = taskSub(task, mine, now);
    if (done && mine && sub.isNotEmpty) sub = sub[0].toUpperCase() + sub.substring(1);
    // Your own late one: when it was due leads, in amber.
    final due = late && mine && _str(task['due_at']).isNotEmpty ? dueWords(_str(task['due_at']), now) : '';
    if (due.isNotEmpty) sub = taskSub({...task, 'due_at': null}, mine, now);
    return TkListRow(
      title: what,
      titleLines: 4,
      quiet: done,
      leading: SizedBox(width: 28, child: Center(child: TkTaskRing(done: done, late: late))),
      subStart: due.isEmpty ? null : due,
      subStartColor: look.orangeInk,
      sub: due.isEmpty || sub.isEmpty ? sub : '· $sub',
      subLines: 6,
      onTap: () => _more(task),
      // Done, I'll do it and Remind are each pressed on their own.
      merge: end == null || end is TkEndMark,
      trailing: end,
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final give = _mine?['give'] == true;
    final v = _everyone ? _all : _mine;
    final tasks = v == null ? const <Map<String, dynamic>>[] : _maps(v['tasks']);
    final repeats = _maps((_all ?? _mine)?['repeats']);
    final now = _now;
    final late = tasks.where((x) => x['state'] == 'open' && x['late'] == true).toList();
    final open = tasks.where((x) => x['state'] == 'open' && x['late'] != true).toList();
    final done = tasks.where((x) => x['state'] == 'done').toList();
    final back = tasks.where((x) => x['state'] == 'cant' || x['state'] == 'cancelled').toList();
    final counted = late.length + open.length + done.length;
    final mineCount = _maps(_mine?['tasks']).where((x) => x['state'] == 'open').length;
    final allCount = _all == null ? null : _maps(_all!['tasks']).where((x) => x['state'] == 'open').length;
    final figure = !_repeating && counted > 0;
    return TkPageScreen(
      title: 'Tasks',
      description: 'What is to be done, by whom and by when. Someone given a task hears of it in their chat.',
      backLabel: widget.page.backLabel,
      onRefresh: _load,
      foot: give ? TkCta(label: 'Give a task', icon: 'b-plus', waits: false, onTap: _give) : null,
      under: give
          ? TkChips<String>(
              label: 'Show',
              line: false,
              chips: [('mine', 'Yours $mineCount'), ('all', allCount == null ? 'Everyone’s' : 'Everyone’s $allCount'), ('repeat', 'Repeating')],
              on: _repeating ? 'repeat' : (_everyone ? 'all' : 'mine'),
              onPick: (k) {
                final all = k != 'mine';
                setState(() => (_repeating = k == 'repeat', _everyone = all));
                _load();
              },
            )
          : null,
      hero: figure
          ? TkPineFigure(
              semanticsLabel: 'Tasks: ${done.length} done, ${open.length} open, ${late.length} late',
              label: _everyone ? 'Everyone’s' : 'Yours',
              end: '$counted given',
              figure: '${done.length}',
              after: 'of $counted done',
              children: [
                const SizedBox(height: 16),
                TkSplitBar(
                  height: 8,
                  legend: false,
                  parts: [
                    (label: 'Done', share: done.length, color: tkLookOpenPine.limeInk),
                    (label: 'Open', share: open.length, color: tkPineTeal),
                    (label: 'Late', share: late.length, color: TkPine.late),
                  ],
                ),
                TkPineKey([
                  if (done.isNotEmpty) (color: tkLookOpenPine.limeInk, words: 'Done', n: done.length),
                  if (open.isNotEmpty) (color: tkPineTeal, words: 'Open', n: open.length),
                  if (late.isNotEmpty) (color: TkPine.late, words: 'Late', n: late.length),
                ]),
              ],
            )
          : give
          ? const SizedBox(height: 26)
          : null,
      children: [
        if (_said.isNotEmpty) TkSaid([_said]),
        if (_error != null) TkErrorBox(_error!),
        if (_actError != null) TkErrorBox(_actError!),
        if (v == null && _error == null) const TkLoading(rows: 3, label: 'Loading the tasks…'),
        if (_repeating) ...[
          if (v != null)
            TkSection(
              title: 'Repeating',
              count: repeats.isEmpty ? null : repeats.length,
              inset: 56,
              empty: 'Nothing repeats. Give a task and choose how often.',
              children: [
                for (final r in repeats)
                  TkListRow(
                    title: _str(r['what']),
                    titleLines: 4,
                    sub: [repeatWords(r), taskWho({...r, 'taken_by': null}), if (r['photo'] == true) 'photo when done'].join(' · '),
                    subLines: 4,
                    icon: 'b-calendar',
                    trailing: TkInWords(label: 'Stop', size: 15, danger: true, semantics: 'Stop: ${r['what']}', onTap: _busy ? null : () => _stop(r)),
                  ),
              ],
            ),
        ] else ...[
          if (v != null && tasks.isEmpty)
            TkEmpty(
              icon: 'check',
              title: _everyone ? 'No tasks this week.' : 'You have no tasks',
              line: _everyone ? null : 'When someone gives you one, it shows here and in your chat.',
            ),
          for (final (title, list) in [('Late', late), ('Open', open), ('Sent back or called off', back), ('Done', done)])
            if (list.isNotEmpty) TkSection(title: title, count: list.length, inset: 56, children: [for (final x in list) _row(look, x, now)]),
        ],
      ],
    );
  }

  Future<void> _stop(Map<String, dynamic> r) async {
    final yes = await askSure(context, title: 'Stop “${r['what']}”?', body: 'Tasks it made stay.', ok: 'Stop it', cancel: 'Keep it', danger: true, icon: 'b-clock');
    if (!yes) return;
    await _run(() => _auth.transport.send('DELETE', '/v1/staff/task-repeats/${Uri.encodeComponent(_str(r['id']))}'), 'Stopped');
  }
}

/// Can't: why, sent back to who gave it.
class _Why extends StatefulWidget {
  const _Why({required this.task});
  final Map<String, dynamic> task;

  @override
  State<_Why> createState() => _WhyState();
}

class _WhyState extends State<_Why> {
  final _why = TextEditingController();

  @override
  void dispose() {
    _why.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Can’t do it',
    crumb: _str(widget.task['what']),
    action: 'Send it back',
    onAction: () => Navigator.of(context).pop(_why.text.trim()),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkSheetWords('${widget.task['giver']} hears that you can’t, and why.'),
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Why',
            child: TkTextBox(controller: _why, lines: 2, max: 300, hint: 'No fuel'),
          ),
        ],
      ),
    ],
  );
}
