// "Give this to…" on a card (web/src/pages/Tasks.tsx GiveThis, GiveTask,
// WhoSelect; lib/tasks.ts): for those who give tasks, a task about the
// thing on the card — what is to be done, already said; who it is for; when;
// whether a photo is wanted when it is done.

import 'package:flutter/material.dart' show showDatePicker, showTimePicker, TimeOfDay;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkSwitchRow;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open_money.dart' show showTkOpenSheet, tkOnLine;
import '../kit/open_money.dart' show TkSending;
import '../kit/open_pay.dart' show TkFaceUnder;
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/sheet.dart' show TkKitField, TkPickBox;
import '../kit/tap_area.dart';
import '../theme/look.dart' show TkLook;
import 'approve.dart' show TkTextBox;
import '../theme/theme.dart';
import 'words.dart' show dayKey;

/// tasks.ts TaskLink: what a task is about.
typedef TaskLink = ({String kind, String id, String? name});

/// tasks.ts linkedWhat: what a card's "Give this to…" starts the task with.
String linkedWhat(TaskLink link) => switch (link.kind) {
  'order' => 'Pack order ${link.name ?? link.id}',
  'invoice' => 'Follow up invoice ${link.name ?? link.id}',
  'bill' => 'Check bill ${link.name ?? link.id}',
  'purchase' => 'Receive order ${link.name ?? link.id}',
  'stock' => 'Restock ${link.name ?? 'this item'}',
  _ => '',
};

/// team.ts roleWords: shift_manager is "Shift manager".
String roleWords(String role) {
  const named = {
    'owner': 'Owner',
    'admin': 'Admin',
    'cashier': 'Cashier',
    'shift_manager': 'Shift manager',
    'viewer': 'Viewer',
    'operator': 'Operator',
    'approver': 'Approver',
    'builder': 'Builder',
    'auditor': 'Auditor',
  };
  if (named[role] case final w?) return w;
  if (role.isEmpty) return role;
  return role[0].toUpperCase() + role.substring(1).replaceAll('_', ' ');
}

/// team.ts WEEKDAYS.
const weekdays = [
  ('mon', 'Monday'),
  ('tue', 'Tuesday'),
  ('wed', 'Wednesday'),
  ('thu', 'Thursday'),
  ('fri', 'Friday'),
  ('sat', 'Saturday'),
  ('sun', 'Sunday'),
];

/// tasks.ts TaskForm.
class TaskForm {
  String what = '';
  String who = '';
  String when = 'none';
  String date;
  String time = '';
  String day = 'mon';
  bool photo = false;
  TaskForm(this.date);
}

/// tasks.ts taskProblem.
String? taskProblem(TaskForm f, [DateTime? now]) {
  final what = f.what.trim();
  if (what.isEmpty) return 'Say what is to be done.';
  if (what.length > 200) return 'Keep what is to be done to 200 letters.';
  if (f.who.isEmpty) return 'Choose who it is for.';
  if (f.when != 'none' && !RegExp(r'^([01]\d|2[0-3]):[0-5]\d$').hasMatch(f.time)) return 'Choose the time it is due.';
  if (f.when == 'by' && !RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(f.date)) return 'Choose the day it is due.';
  if (f.when == 'by' && lagosTime(f.date, f.time).isBefore((now ?? DateTime.now()).subtract(const Duration(minutes: 1)))) return 'That time has passed. Choose a later one.';
  return null;
}

/// tasks.ts lagosTime: a day and an HH:MM in Lagos (UTC+1, no summer time).
DateTime lagosTime(String date, String time) => DateTime.parse('${date}T$time:00+01:00').toUtc();

/// tasks.ts taskRequest.
StaffTaskIn taskRequest(TaskForm f, TaskLink? link) {
  final i = f.who.indexOf(':');
  final kind = f.who.substring(0, i), id = f.who.substring(i + 1);
  return StaffTaskIn(
    what: f.what.trim(),
    photo: f.photo,
    toUser: kind == 'user' ? id : null,
    toRole: kind == 'user' ? null : id,
    dueAt: f.when == 'by' ? lagosTime(f.date, f.time) : null,
    repeat: switch (f.when) {
      'day' => StaffTaskInRepeat(every: 'day', at: f.time),
      'week' => StaffTaskInRepeat(every: 'week', day: f.day, at: f.time),
      _ => null,
    },
    link: link == null ? null : StaffTaskInLink(kind: link.kind, id: link.id, name: link.name),
  );
}

/// Tasks.tsx WhoSelect's choices: each person, then anyone in a role (not
/// the owner's).
List<(String, String)> whoChoices(List<ListStaffTasksResponsePeopleItem> people) {
  final roles = {for (final p in people) ...p.roles}.where((r) => r != 'owner').toList()..sort();
  return [
    for (final p in people) ('user:${p.id}', p.name),
    for (final r in roles) ('role:$r', 'Any ${roleWords(r).toLowerCase()}'),
  ];
}

/// GiveThis's press: the people, then the form as a sheet; a word when it
/// is given.
Future<void> giveThis(BuildContext context, Auth auth, TaskLink link) async {
  final List<ListStaffTasksResponsePeopleItem> people;
  try {
    people = (await auth.api.listStaffTasks()).people;
  } on ApiError catch (e) {
    if (context.mounted) showTkToast(context, e.message, error: true);
    return;
  } on Offline {
    if (context.mounted) showTkToast(context, 'You’re offline. Try again when you’re back online.', error: true);
    return;
  }
  if (!context.mounted) return;
  final given = await showTkOpenSheet<bool>(context, (_) => GiveTask(auth: auth, people: people, link: link));
  if (given == true && context.mounted) showTkToast(context, 'Task given. They hear in their chat.');
}

/// Tasks.tsx GiveTask, as drawn, a sheet in the open look: what is to be
/// done, large; who it is for as faces, then anyone in a role; when; the day
/// and time to pick; a photo as a switch. It pops true once the task is
/// given. Opened with [showTkOpenSheet].
class GiveTask extends StatefulWidget {
  const GiveTask({super.key, required this.auth, required this.people, this.link, this.now, this.title = 'Give this to someone'});
  final Auth auth;
  final List<ListStaffTasksResponsePeopleItem> people;
  final TaskLink? link;
  final DateTime Function()? now;
  final String title;

  @override
  State<GiveTask> createState() => _GiveTaskState();
}

class _GiveTaskState extends State<GiveTask> with TkSending {
  late final TaskForm _f = TaskForm(dayKey((widget.now ?? DateTime.now)()))..what = widget.link == null ? '' : linkedWhat(widget.link!);
  late final _what = TextEditingController(text: _f.what);
  bool _tried = false;

  @override
  void initState() {
    super.initState();
    _what.addListener(() => setState(() => _f.what = _what.text));
  }

  @override
  void dispose() {
    _what.dispose();
    super.dispose();
  }

  Future<void> _give() async {
    setState(() => _tried = true);
    if (taskProblem(_f, widget.now?.call()) != null) return;
    await sending(() async {
      await widget.auth.api.giveStaffTask(body: taskRequest(_f, widget.link));
      return true;
    });
  }

  Future<void> _pickDay() async {
    final now = (widget.now ?? DateTime.now)();
    final had = DateTime.tryParse(_f.date) ?? now;
    final d = await showDatePicker(context: context, initialDate: had, firstDate: DateTime(now.year - 1), lastDate: DateTime(now.year + 5));
    if (d != null && mounted) setState(() => _f.date = dayKey(d));
  }

  Future<void> _pickTime() async {
    final t = await pickClock(context, _f.time);
    if (t != null && mounted) setState(() => _f.time = t);
  }

  /// "Fri 13 Nov" for a picked day; Today for today.
  String _dayWords(String key) {
    if (key == dayKey((widget.now ?? DateTime.now)())) return 'Today';
    final d = DateTime.tryParse(key);
    if (d == null) return key;
    const days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    return '${days[d.weekday - 1]} ${d.day} ${months[d.month - 1]}';
  }

  @override
  Widget build(BuildContext context) {
    final problem = taskProblem(_f, widget.now?.call());
    final f = _f;
    final choices = whoChoices(widget.people);
    final people = [for (final c in choices) if (c.$1.startsWith('user:')) c];
    final roles = [for (final c in choices) if (c.$1.startsWith('role:')) c];
    void who(String v) => setState(() => f.who = v);
    return TkFormSheet(
      title: widget.title,
      fit: true,
      wrong: _tried && problem != null ? problem : error,
      action: busy ? 'Giving…' : 'Give the task',
      actionIcon: busy ? null : 'b-send',
      onAction: busy ? null : _give,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        // The task itself, large: what the sheet is about.
        tkOnLine(
          MergeSemantics(
            child: Semantics(
              label: 'What is to be done',
              child: TkTextBox(controller: _what, max: 200, title: 23, hint: 'What is to be done'),
            ),
          ),
        ),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Who it is for',
              field: false,
              hint: roles.isEmpty ? null : 'For anyone in a role, the first to take it has it.',
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (people.isNotEmpty)
                    // Past the sheet's margins as they scroll.
                    SingleChildScrollView(
                      scrollDirection: Axis.horizontal,
                      clipBehavior: Clip.none,
                      // The first face, not its room, under the label.
                      child: Transform.translate(offset: const Offset(-8, 0), transformHitTests: true, child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          for (final (i, (v, name)) in people.indexed)
                            Padding(
                              padding: EdgeInsets.only(left: i > 0 ? 6 : 0),
                              child: SizedBox(width: MediaQuery.textScalerOf(context).scale(68), child: TkFaceUnder(name: name, said: name, on: f.who == v, onTap: () => who(v))),
                            ),
                        ],
                      )),
                    ),
                  if (roles.isNotEmpty) ...[
                    if (people.isNotEmpty) const SizedBox(height: 14),
                    TkChoiceChips<String>(label: 'Or anyone in a role', chips: roles, on: f.who, onPick: who),
                  ],
                ],
              ),
            ),
            TkKitField(
              label: 'When',
              field: false,
              child: TkChoiceChips<String>(
                label: 'When',
                chips: const [('none', 'Any time'), ('by', 'By a time'), ('day', 'Daily'), ('week', 'Weekly')],
                on: f.when,
                onPick: (v) => setState(() => f.when = v),
              ),
            ),
            if (f.when == 'week')
              TkKitField(
                label: 'On',
                field: false,
                child: TkChoiceChips<String>(
                  label: 'On',
                  chips: [for (final (v, day) in weekdays) (v, day.substring(0, 3))],
                  said: {for (final (v, day) in weekdays) v: day},
                  on: f.day,
                  onPick: (v) => setState(() => f.day = v),
                ),
              ),
            if (f.when == 'by')
              TkTwoFields(
                TkKitField(label: 'Day', field: false, child: TkPickBox(label: 'Day', shown: _dayWords(f.date), icon: 'b-calendar', onTap: _pickDay)),
                TkKitField(label: 'Time', field: false, child: _time('By')),
              )
            else if (f.when != 'none')
              TkKitField(label: 'Time', field: false, child: _time('Due at')),
            TkSwitchRow(label: 'A photo when it is done', on: f.photo, onChanged: (v) => setState(() => f.photo = v)),
          ],
        ),
      ],
    );
  }

  Widget _time(String said) => TkPickBox(label: said, shown: _f.time.isEmpty ? 'Choose…' : _f.time, empty: _f.time.isEmpty, icon: 'b-clock', onTap: _pickTime);
}

/// A time of the day chosen on the phone's clock, as "16:00"; null when it
/// is put away.
Future<String?> pickClock(BuildContext context, String was) async {
  final m = RegExp(r'^(\d\d):(\d\d)$').firstMatch(was);
  final had = m == null ? const TimeOfDay(hour: 9, minute: 0) : TimeOfDay(hour: int.parse(m[1]!), minute: int.parse(m[2]!));
  final t = await showTimePicker(context: context, initialTime: had);
  return t == null ? null : '${'${t.hour}'.padLeft(2, '0')}:${'${t.minute}'.padLeft(2, '0')}';
}

/// A choice as a small pill, pine when on (a role, a weekday).
class TkPillChoice extends StatelessWidget {
  const TkPillChoice({super.key, required this.label, required this.on, required this.onTap, this.semantics, this.large = false});
  final String label;

  /// As drawn: small inside a card (a role), large on the sheet (Busy till).
  final bool large;
  final bool on;
  final VoidCallback onTap;
  final String? semantics;

  @override
  Widget build(BuildContext context) {
    // Calm: as TkChips, the chosen pill tinted green, the others grey.
    final look = TkLook.of(context);
    final (bg, ink) = on ? (look.chipOn, look.chipOnInk) : (look.soft, look.icon);
    return TapArea(
      child: Semantics(
        button: true,
        selected: on,
        label: semantics ?? label,
        onTap: onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: onTap,
          child: AnimatedContainer(
            duration: const Duration(milliseconds: 160),
            constraints: BoxConstraints(minHeight: large ? 38 : 28),
            padding: EdgeInsets.symmetric(horizontal: large ? 14 : 10, vertical: large ? 9 : 5),
            decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
            child: Text(label, style: tkText(size: large ? 14.5 : 12.5, weight: 600, color: ink)),
          ),
        ),
      ),
    );
  }
}
