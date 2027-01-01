// When something is due (docs/invoices.md): its day (due_on) and, when one
// was given, a time of it (due_time, Lagos time); with none, the end of
// that day. Said in words here, and picked: "When is it due?" (New
// invoice) and the time alone (Invoice settings).

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../app/this_year.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart' show TkCta, TkSheet;
import '../kit/time_wheel.dart';
import '../theme/theme.dart';

const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _mon = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

/// What follows a due date: ", 5:00 pm", or '' with no time.
String atClock(Object? at) {
  final c = clockWords(at);
  return c.isEmpty ? '' : ', $c';
}

/// Whether a due day, and its time when it has one, is past at [now]
/// (Lagos time, an hour ahead of UTC).
bool duePast(Object? on, Object? at, DateTime now) {
  final day = DateTime.tryParse('${on is String && on.length >= 10 ? on.substring(0, 10) : ''}T00:00:00Z');
  if (day == null) return false;
  final m = RegExp(r'^(\d{2}):(\d{2})$').firstMatch(at is String ? at : '');
  final end = m == null ? day.add(const Duration(days: 1)) : day.add(Duration(hours: int.parse(m[1]!), minutes: int.parse(m[2]!)));
  return !now.toUtc().add(const Duration(hours: 1)).isBefore(end);
}

/// A due day in full, with its time: "Thu 24 December 2026, 5:00 pm"; ''
/// with no day.
String dueLong(Object? on, [Object? at]) {
  final d = DateTime.tryParse(on is String && on.length >= 10 ? '${on.substring(0, 10)}T12:00:00Z' : '');
  if (d == null) return '';
  return '${_days[d.weekday - 1]} ${d.day} ${_months[d.month - 1]} ${d.year}${atClock(at)}';
}

/// A due day in a line, near days by name when it has a time: "today,
/// 5:00 pm", "tomorrow, 5:00 pm", "25 Dec, 5:00 pm"; with no time, the day
/// ("25 Dec"), its year when not this one.
String dueShort(Object? on, Object? at, DateTime now) {
  final d = DateTime.tryParse(on is String && on.length >= 10 ? '${on.substring(0, 10)}T00:00:00Z' : '');
  if (d == null) return '';
  final lagos = now.toUtc().add(const Duration(hours: 1));
  final c = atClock(at);
  if (c.isNotEmpty) {
    final days = d.difference(DateTime.utc(lagos.year, lagos.month, lagos.day)).inDays;
    if (days == 0) return 'today$c';
    if (days == 1) return 'tomorrow$c';
  }
  return '${d.day} ${_mon[d.month - 1]}${d.year == thisYear(lagos) ? '' : ' ${d.year}'}$c';
}

/// The time taken first when "A time" is chosen: the close of a day's work.
const dueTimeFirst = '17:00';

/// End of the day, or a time: the two a due date can be by.
class DueByChips extends StatelessWidget {
  const DueByChips({super.key, required this.timed, required this.onPick});
  final bool timed;
  final ValueChanged<bool> onPick;

  @override
  Widget build(BuildContext context) => TkChoiceChips<bool>(label: 'Due by', chips: const [(false, 'End of the day'), (true, 'A time')], on: timed, onPick: onPick);
}

/// A small label over chips, as a field's.
Widget dueLabel(BuildContext context, String words) => Text(words, style: tkText(size: 13, weight: 500, color: TkTheme.tokens(context).muted));

/// A row with Change at its end: the day, the time.
class DueRow extends StatelessWidget {
  const DueRow({super.key, required this.icon, required this.title, this.sub = '', required this.what, this.onChange});
  final String icon;
  final String title;
  final String sub;

  /// What Change changes, for a screen reader: "the time".
  final String what;
  final VoidCallback? onChange;

  @override
  Widget build(BuildContext context) => TkListRow(
    icon: icon,
    title: title,
    sub: sub,
    chevron: false,
    merge: false,
    trailing: onChange == null ? null : TkTextButton(label: 'Change', semantics: 'Change $what', onTap: onChange),
  );
}

/// The day and the time picked: [on] '' for no due date.
typedef DuePick = ({String on, String at});

/// The day in Lagos at [now], as a date alone.
DateTime _lagosDay(DateTime now) {
  final l = now.toUtc().add(const Duration(hours: 1));
  return DateTime(l.year, l.month, l.day);
}

/// "When is it due?": the day, and a time of it if wanted. Null when
/// closed; `on: ''` when the due date was taken off.
Future<DuePick?> pickDue(BuildContext context, {String on = '', String at = '', DateTime? now}) => showTkOpenSheet<DuePick>(
  context,
  (_) => _DueSheet(on: on, at: at, now: now ?? DateTime.now()),
);

/// A time of day alone, on its wheel; null when closed.
Future<String?> pickClock(BuildContext context, String at) => showTkOpenSheet<String>(context, (_) => _ClockSheet(at: at.isEmpty ? dueTimeFirst : at));

Widget _fitted(String title, List<Widget> children, Widget foot) => TkSheet(
  title: title,
  fit: true,
  bareFooter: true,
  footer: foot,
  body: ListView(
    shrinkWrap: true,
    padding: const EdgeInsets.fromLTRB(16, 0, 16, 14),
    children: children,
  ),
);

class _ClockSheet extends StatefulWidget {
  const _ClockSheet({required this.at});
  final String at;

  @override
  State<_ClockSheet> createState() => _ClockSheetState();
}

class _ClockSheetState extends State<_ClockSheet> {
  late String _at = widget.at;

  @override
  Widget build(BuildContext context) => _fitted(
    'Due by',
    [TkTimeWheel(value: _at, onChanged: (v) => _at = v)],
    TkCta(label: 'Set', waits: false, onTap: () => Navigator.of(context).pop(_at)),
  );
}

class _DueSheet extends StatefulWidget {
  const _DueSheet({required this.on, required this.at, required this.now});
  final String on;
  final String at;
  final DateTime now;

  @override
  State<_DueSheet> createState() => _DueSheetState();
}

class _DueSheetState extends State<_DueSheet> {
  late DateTime _day = DateTime.tryParse(widget.on) ?? _lagosDay(widget.now);
  late bool _timed = widget.at.isNotEmpty;
  late String _at = widget.at.isEmpty ? dueTimeFirst : widget.at;

  String get _on => '${_day.year}-${'${_day.month}'.padLeft(2, '0')}-${'${_day.day}'.padLeft(2, '0')}';

  Future<void> _change() async {
    final first = DateTime(widget.now.year - 5);
    final last = DateTime(widget.now.year + 10, 12, 31);
    final start = _day.isBefore(first) || _day.isAfter(last) ? widget.now : _day;
    final d = await showDatePicker(context: context, initialDate: start, firstDate: first, lastDate: last);
    if (d != null && mounted) setState(() => _day = d);
  }

  @override
  Widget build(BuildContext context) => _fitted(
    'When is it due?',
    [
      DueRow(icon: 'b-calendar', title: dueLong(_on), what: 'the date', onChange: _change),
      const SizedBox(height: 14),
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            dueLabel(context, 'Due by'),
            const SizedBox(height: 8),
            DueByChips(timed: _timed, onPick: (v) => setState(() => _timed = v)),
            if (_timed) ...[const SizedBox(height: 12), TkTimeWheel(value: _at, onChanged: (v) => _at = v)],
          ],
        ),
      ),
      if (widget.on.isNotEmpty) ...[
        const SizedBox(height: 6),
        TkTextButton(label: 'No due date', quiet: true, onTap: () => Navigator.of(context).pop((on: '', at: ''))),
      ],
    ],
    TkCta(label: 'Set', waits: false, onTap: () => Navigator.of(context).pop((on: _on, at: _timed ? _at : ''))),
  );
}
