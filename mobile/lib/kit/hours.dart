// A business's opening hours as one row (docs/spec/mobile-app-look.md,
// "A business's page"; the founder's drawing of 11 December 2026): a grey
// clock lined up with the rows under it, open or closed now and when that
// changes ("Open now · Closes 18:00", "Open now" in the accent), a grey
// line summing the week ("Mon to Fri, 10:00–18:00") and a chevron that
// turns. A tap opens the week under it, indented to the row's words: a
// line a day, the day grey, its hours at the end in figures that line up;
// today "Today", bold on a soft band; a closed day's "Closed" fainter; the
// business's note at the end. Shut when the page opens.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import '../theme/theme.dart';
import 'icon.dart';
import 'kit.dart';
import 'look.dart' show tkFaceGrey, tkTabular;
import 'open.dart' show TkOpen;
import 'tap_area.dart';

/// The days of a business's week, Monday first, as its hours give them.
const tkWeekDays = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _fullDays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

/// The clock the hours row reads today from (tests set a day of their own).
DateTime Function() tkHoursNow = DateTime.now;

/// One day of a business's week: its short name, its hours in words
/// ("10:00–18:00", "08:00–12:00, 14:00–18:00") or "Closed".
typedef TkHoursDay = ({String day, String words, bool closed});

/// A business's hours (`{days: [[{open, close}], …], note}`), a day a line,
/// Monday first; none when they do not give seven days.
List<TkHoursDay> tkHoursWeek(Map<String, dynamic>? hours) {
  final days = hours?['days'];
  if (days is! List || days.length != 7) return const [];
  return [
    for (var i = 0; i < 7; i++)
      () {
        final spans = days[i] is List ? (days[i] as List).whereType<Map<String, dynamic>>().toList() : const <Map<String, dynamic>>[];
        final words = spans.map((s) => '${s['open']}–${s['close']}').join(', ');
        return (day: tkWeekDays[i], words: words.isEmpty ? 'Closed' : words, closed: words.isEmpty);
      }(),
  ];
}

/// Today's place in the week (Monday 0), in Lagos, where the hours are
/// kept (the server's `storefront.Lagos`: an hour ahead of UTC, all year).
int tkHoursToday(DateTime now) => now.toUtc().add(const Duration(hours: 1)).weekday - 1;

/// The week in one short line: "Mon to Fri, 10:00–18:00", "Every day,
/// 08:00–20:00", "Mon to Fri 09:00–17:00, Sat 10:00–14:00"; "" for a week
/// with no day open.
String tkHoursSummary(List<TkHoursDay> week) {
  if (week.length != 7) return '';
  // The open days in runs of the same hours, Monday first.
  final runs = <({int from, int to, String words})>[];
  for (var i = 0; i < 7; i++) {
    final d = week[i];
    if (d.closed) continue;
    final last = runs.isEmpty ? null : runs.last;
    if (last != null && last.to == i - 1 && last.words == d.words) {
      runs[runs.length - 1] = (from: last.from, to: i, words: d.words);
    } else {
      runs.add((from: i, to: i, words: d.words));
    }
  }
  if (runs.isEmpty) return '';
  String days(({int from, int to, String words}) r) => r.from == r.to ? tkWeekDays[r.from] : '${tkWeekDays[r.from]} to ${tkWeekDays[r.to]}';
  if (runs.length == 1) {
    final r = runs.single;
    return r.from == 0 && r.to == 6 ? 'Every day, ${r.words}' : '${days(r)}, ${r.words}';
  }
  // The same hours on days apart: "Mon, Wed and Fri, 10:00–18:00".
  if (runs.every((r) => r.words == runs.first.words)) {
    final names = [for (final r in runs) days(r)];
    return '${names.sublist(0, names.length - 1).join(', ')} and ${names.last}, ${runs.first.words}';
  }
  if (runs.length == 2) return runs.map((r) => '${days(r)} ${r.words}').join(', ');
  return tkHoursDiffer;
}

/// Said where the days are too many to say in a line.
const tkHoursDiffer = 'Hours differ by day';

/// The server's line under a business's name ("Open now, closes at
/// 18:00", "Closed now. Opens tomorrow at 09:00") as the row says it: the
/// mark ("Open now", "Closed") and when that changes ("Closes 18:00",
/// "Opens tomorrow 09:00", "Opens Mon 10:00"), "" when it does not say.
(String, String) tkHoursState(String line, bool open) {
  final mark = open ? 'Open now' : 'Closed';
  var rest = line.replaceFirst(RegExp(r'^(Open now|Closed now)[,.;]?\s*'), '').trim();
  if (rest == line.trim() && (line.startsWith('Open') || line.startsWith('Closed'))) rest = '';
  if (rest.isEmpty) return (mark, '');
  rest = rest.replaceFirst(RegExp(r'^(closes|opens)\b'), rest.startsWith('c') ? 'Closes' : 'Opens');
  rest = rest.replaceFirst(RegExp(r'\s+on\s+'), ' ').replaceFirst(RegExp(r'\s+at\s+'), ' ');
  for (var i = 0; i < 7; i++) {
    rest = rest.replaceFirst(_fullDays[i], tkWeekDays[i]);
  }
  return (mark, rest);
}

/// Whether a place is open now by its hours, and when that changes, in a
/// few words for a row's line ("Open until 18:00", "Opens 08:00", "Opens
/// tomorrow 08:00", "Opens Mon 10:00"); "" when its hours do not say. In
/// Lagos, by [tkHoursNow] unless [now] is given.
({String words, bool open}) tkHoursOpenWords(Map<String, dynamic>? hours, {DateTime? now}) {
  final days = hours?['days'];
  if (days is! List || days.length != 7) return (words: '', open: false);
  int? mins(Object? v) {
    final m = RegExp(r'^(\d{1,2}):(\d{2})$').firstMatch('${v ?? ''}');
    return m == null ? null : int.parse(m[1]!) * 60 + int.parse(m[2]!);
  }

  List<(int, int, String, String)> spans(int day) => [
    for (final s in (days[day] is List ? days[day] as List : const []).whereType<Map<String, dynamic>>())
      if (mins(s['open']) != null && mins(s['close']) != null)
        // A close at or before its open is past midnight.
        (mins(s['open'])!, mins(s['close'])! <= mins(s['open'])! ? mins(s['close'])! + 1440 : mins(s['close'])!, '${s['open']}', '${s['close']}'),
  ];
  final at = (now ?? tkHoursNow()).toUtc().add(const Duration(hours: 1));
  final today = at.weekday - 1;
  final m = at.hour * 60 + at.minute;
  // Still open from yesterday's span past midnight.
  for (final (o, c, _, close) in spans((today + 6) % 7)) {
    if (c > 1440 && m < c - 1440 && o <= 1440) return (words: 'Open until $close', open: true);
  }
  for (final (o, c, _, close) in spans(today)) {
    if (o <= m && m < c) return (words: 'Open until $close', open: true);
  }
  for (final (o, _, open, _) in spans(today)) {
    if (o > m) return (words: 'Opens $open', open: false);
  }
  for (var i = 1; i <= 7; i++) {
    final next = spans((today + i) % 7);
    if (next.isEmpty) continue;
    final when = i == 1 ? 'tomorrow' : tkWeekDays[(today + i) % 7];
    return (words: 'Opens $when ${next.first.$3}', open: false);
  }
  return (words: '', open: false);
}

/// The hours as one row that opens the week under it.
class TkHoursRow extends StatefulWidget {
  const TkHoursRow({super.key, required this.hours, required this.line, required this.openNow, this.now});

  /// The business's hours, as the server gives them (`days`, `note`).
  final Map<String, dynamic>? hours;

  /// The server's line ("Open now, closes at 18:00") and whether it is open.
  final String line;
  final bool openNow;

  /// Today's clock; [tkHoursNow] when not given.
  final DateTime Function()? now;

  /// Whether there is anything to show: hours with a day open, and a line.
  static bool shows(Map<String, dynamic>? hours, String line) => line.isNotEmpty && tkHoursWeek(hours).any((d) => !d.closed);

  @override
  State<TkHoursRow> createState() => _TkHoursRowState();
}

class _TkHoursRowState extends State<TkHoursRow> {
  bool _open = false;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final open = TkOpen.on(context);
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    final week = tkHoursWeek(widget.hours);
    final today = tkHoursToday((widget.now ?? tkHoursNow)());
    final (mark, rest) = tkHoursState(widget.line, widget.openNow);
    final summary = tkHoursSummary(week);
    final note = widget.hours?['note'];
    void toggle() => setState(() => _open = !_open);
    final row = TapArea(
      child: Semantics(
        button: true,
        expanded: _open,
        label: [[mark, rest].where((s) => s.isNotEmpty).join(', '), summary].where((s) => s.isNotEmpty).join('. '),
        hint: _open ? 'Hide the week' : 'Show the week',
        onTap: toggle,
        excludeSemantics: true,
        child: TkPress(
          onTap: toggle,
          scale: 0.985,
          child: Padding(
            padding: EdgeInsets.symmetric(horizontal: 4, vertical: open ? 15 : 11),
            child: Row(
              children: [
                // The clock on a grey round, as the rows under it.
                if (open) SizedBox(width: 28, height: 28, child: Center(child: TkIcon('b-clock', size: 26, stroke: 1.7, duo: true, color: look.icon))) else Container(
                  width: 40,
                  height: 40,
                  decoration: BoxDecoration(color: tkFaceGrey(context), shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon('b-clock', size: 20, stroke: 1.9, color: look.icon),
                ),
                SizedBox(width: open ? 16 : 14),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text.rich(
                        TextSpan(
                          children: [
                            TextSpan(text: mark, style: widget.openNow ? tkText(size: 16, weight: 600, lineHeight: 1.3, color: look.accent) : null),
                            if (rest.isNotEmpty) TextSpan(text: ' · $rest'),
                          ],
                        ),
                        style: tkText(size: 16, weight: 500, lineHeight: 1.3, color: t.text).copyWith(fontFeatures: tkTabular),
                      ),
                      if (summary.isNotEmpty)
                        Text(summary, style: tkText(size: open ? 14 : 13.5, lineHeight: 1.35, color: t.muted).copyWith(fontFeatures: tkTabular)),
                    ],
                  ),
                ),
                const SizedBox(width: 10),
                AnimatedRotation(
                  turns: _open ? 0.75 : 0.25,
                  duration: still ? Duration.zero : const Duration(milliseconds: 200),
                  child: TkIcon('chevron', size: 18, color: t.muted),
                ),
              ],
            ),
          ),
        ),
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        row,
        if (_open)
          Padding(
            // Under the row's words: past its 40 px round and the gap.
            padding: EdgeInsets.fromLTRB(open ? 38 : 48, 0, open ? 0 : 4, 10),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, d) in week.indexed)
                  Semantics(
                    label: '${i == today ? 'Today, ${_fullDays[i]}' : _fullDays[i]}: ${d.words}',
                    excludeSemantics: true,
                    child: Container(
                      padding: EdgeInsets.fromLTRB(10, open ? 7.5 : 5, open ? 4 : 10, open ? 7.5 : 5),
                      decoration: i == today && !open ? BoxDecoration(color: look.accent.withValues(alpha: 0.09), borderRadius: BorderRadius.circular(10)) : null,
                      child: Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(i == today ? 'Today' : d.day, style: tkText(size: 14.5, weight: i == today ? 600 : 400, lineHeight: 1.35, color: i == today ? t.text : t.muted)),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Text(
                              d.words,
                              textAlign: TextAlign.end,
                              style: tkText(
                                size: 14.5,
                                weight: i == today ? 600 : 400,
                                lineHeight: 1.35,
                                color: i == today ? t.text : (open ? t.muted : d.closed ? t.muted.withValues(alpha: 0.62) : t.text),
                              ).copyWith(fontFeatures: tkTabular),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ),
                if (note is String && note.trim().isNotEmpty)
                  Padding(padding: const EdgeInsets.fromLTRB(10, 6, 10, 0), child: Text(note.trim(), style: tkText(size: 13, lineHeight: 1.35, color: t.muted))),
              ],
            ),
          ),
      ],
    );
  }
}

/// The week in a line for a row: [tkHoursSummary], its times said "to". Too
/// many different days for a line: the first one's, and that the others
/// differ, never as if they were the same. Empty when no day is open.
String tkHoursLine(List<TkHoursDay> week) {
  final line = tkHoursSummary(week).replaceAll('–', ' to ');
  if (line != tkHoursDiffer) return line;
  final first = week.indexWhere((d) => !d.closed);
  return '${tkWeekDays[first]} ${week[first].words.replaceAll('–', ' to ')}, other days differ';
}
