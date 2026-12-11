// The School tab (docs/spec/mobile-app-look.md, "The school"; web
// SchoolOverview.tsx): the term's fees collected against what was
// expected, this week, what is owed and how late, how parents paid, who
// owes most, the last close; then the school's pages. In Orders' place in
// the bar for a business with Schools on.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkEmpty;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'school_words.dart';
import '../voice/voice_command.dart' show VoiceCommandPage;
import '../voice/voice_queue.dart' show VoiceCommand, voiceApi;
import '../voice/voice_school.dart';
import 'students_page.dart';
import 'school_money.dart';
import 'school_chasing.dart';
import 'school_clearance.dart';
import 'school_setup.dart';
import 'close_page.dart';
import 'results_pages.dart' show ResultsPage;
import 'results_words.dart' show ResultsCan, classState, resultsApi;

/// Pushes a school page.
Future<T?> pushSchool<T>(BuildContext context, Widget page) => Navigator.of(context).push<T>(TkRoute<T>(pageBuilder: (_, _, _) => page));

class SchoolTab extends StatefulWidget {
  const SchoolTab({super.key, required this.auth});
  final Auth auth;

  @override
  State<SchoolTab> createState() => _SchoolTabState();
}

class _SchoolTabState extends State<SchoolTab> {
  Map<String, dynamic>? _ov;
  int? _waiting;
  int? _toCheck;
  String? _error;

  /// Needs you (V4): cash this person recorded waiting for approval, and
  /// reminders said by voice not sent.
  List<Map<String, dynamic>> _yours = const [];
  List<VoiceCommand> _held = const [];

  Auth get _auth => widget.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/overview${_auth.reveal()}'));
      int? waiting;
      var yours = const <Map<String, dynamic>>[];
      try {
        final p = mapOf(await _auth.transport.send('GET', '$schoolApi/payments?status=pending'));
        waiting = maps(p?['postings']).length;
        // Cash this person recorded (by voice or typed), waiting for a second person.
        yours = maps(p?['postings']).where((x) => x['yours'] == true).toList();
      } on Object {
        waiting = null;
      }
      // Reminders said by voice, held for Send (V4 drawing 1).
      var held = const <VoiceCommand>[];
      try {
        final v = mapOf(await _auth.transport.send('GET', voiceApi, query: const {'tab': 'to_sort'}));
        held = [
          for (final c in maps(v?['commands']))
            if (str(c['state']) == 'held' && voiceIsSchoolReminder(VoiceCommand(c))) VoiceCommand(c),
        ];
      } on Object {
        held = const [];
      }
      // Results waiting for a look (to check, to publish, a correction).
      int? toCheck;
      if (_auth.seesResults) {
        try {
          final x = mapOf(await _auth.transport.send('GET', '$resultsApi/classes'));
          toCheck = maps(x?['classes']).where((c) => classState(c).todo).length;
        } on Object {
          toCheck = null;
        }
      }
      if (mounted) setState(() => (_ov = mapOf(r?['overview']), _waiting = waiting, _toCheck = toCheck, _error = null, _yours = yours, _held = held));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  void _go(Widget page) => pushSchool<void>(context, page).then((_) => _load());

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final o = _ov;
    final term = str(o?['term']);
    return TkScreen(
      title: 'School',
      back: false,
      head: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Calm, as Chats: the title at 22, the term under it in grey.
          Text('School', style: tkDisplay(size: 22, color: t.text)),
          if (term.isNotEmpty) Text(term, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
        ],
      ),
      actions: [TkHeadButton(icon: 'b-gate', label: 'The gate', onTap: () => _go(GateScreen(auth: _auth)))],
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (o == null && _error == null) const TkLoading(rows: 4, label: 'Loading the school…'),
        if (o != null) ..._overview(o, t, look),
        TkSection(
          title: 'Go to',
          inset: 56,
          children: [
            TkListRow(title: 'Students', icon: 'b-person', square: look.violet, amount: o == null ? null : '${kobo(o['enrolled'])}', onTap: () => _go(StudentsPage(auth: _auth))),
            TkListRow(title: 'Debtors and reminders', icon: 'b-bell', square: look.red, amount: o == null || kobo(o['debtors']) == 0 ? null : '${kobo(o['debtors'])}', onTap: () => _go(DebtorsPage(auth: _auth))),
            TkListRow(
              title: 'Clearance',
              icon: 'b-shield',
              square: look.lime,
              amount: () {
                final c = mapOf(o?['clearance']);
                final n = kobo(c?['students']) - kobo(c?['cleared']);
                return c == null || n <= 0 ? null : '$n not cleared';
              }(),
              onTap: () => _go(ClearancePage(auth: _auth)),
            ),
            if (_auth.seesResults)
              TkListRow(
                title: 'Results',
                icon: 'b-school',
                square: look.blue,
                sub: (_toCheck ?? 0) > 0 ? '$_toCheck to check' : '',
                subColor: (_toCheck ?? 0) > 0 ? look.orangeInk : null,
                onTap: () => _go(ResultsPage(auth: _auth)),
              ),
            TkListRow(title: 'Payments and cash', icon: 'b-cash', square: look.teal, amount: (_waiting ?? 0) > 0 ? '$_waiting waiting' : null, onTap: () => _go(PaymentsPage(auth: _auth))),
            TkListRow(title: 'Receipts', icon: 'b-receipt', square: look.orange, onTap: () => _go(ReceiptsPage(auth: _auth))),
            TkListRow(title: 'Classes, terms and fees', icon: 'b-fees', square: const Color(0xFF8E8E93), onTap: () => _go(TermsPage(auth: _auth))),
            TkListRow(title: 'School settings', icon: 'b-tools', square: look.blue, onTap: () => _go(SchoolSettingsPage(auth: _auth))),
          ],
        ),
      ],
    );
  }

  List<Widget> _overview(Map<String, dynamic> o, TkTokens t, TkLook look) {
    final expected = kobo(o['expected_kobo']);
    final collected = kobo(o['collected_kobo']);
    final aging = mapOf(o['aging']) ?? const {};
    final top = maps(o['top_debtors']);
    final how = maps(o['how_paid']).where((h) => kobo(h['kobo']) > 0).toList();
    final total = how.fold(0, (n, h) => n + kobo(h['kobo']));
    final clearance = mapOf(o['clearance']);
    final last = mapOf(o['last_close']);
    final colours = [look.lime, look.teal, look.orange, look.blue, look.violet];
    final most = buckets.map((b) => kobo(mapOf(aging[b])?['students'])).fold(0, (a, b) => a > b ? a : b);
    return [
      TkTopCard(
        semanticsLabel: 'Collected ${naira(collected)} of ${naira(expected)}',
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkEyebrow('Collected', color: look.limeInk, trailing: '${kobo(o['collected_percent'])}% of expected'),
            const SizedBox(height: 6),
            FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(collected), style: tkFigure(context))),
            Text('of ${naira(expected)} · ${kobo(o['invoiced'])} of ${kobo(o['enrolled'])} invoiced', style: tkText(size: 13, color: t.muted)),
            const SizedBox(height: 12),
            TkProgress(expected == 0 ? 0 : (collected / expected).clamp(0.0, 1.0), color: look.lime, semanticsLabel: 'Collected of expected'),
          ],
        ),
      ),
      if (_yours.isNotEmpty || _held.isNotEmpty)
        TkSection(
          title: 'Needs you',
          inset: 56,
          children: [
            if (_yours.isNotEmpty)
              TkListRow(
                title: '${_yours.length} cash ${_yours.length == 1 ? 'payment' : 'payments'} waiting',
                sub: _yours.length == 1
                    ? '${nameOr(_yours.first)}, ${naira(kobo(_yours.first['amount_kobo']))}'
                    : 'A second person approves each',
                amountSub: _yours.length == 1 ? '${str(_yours.first['approver']).isEmpty ? 'a second person' : str(_yours.first['approver'])} approves' : null,
                icon: 'b-cash',
                square: look.teal,
                onTap: () => _go(PaymentsPage(auth: _auth, status: 'pending')),
              ),
            if (_held.isNotEmpty)
              TkListRow(
                title: '${_held.length} ${_held.length == 1 ? 'reminder' : 'reminders'} not sent',
                sub: _held.length == 1
                    ? () {
                        final r = voiceReminderOf(_held.first);
                        return [if (r.to.isNotEmpty) r.to[0].toUpperCase() + r.to.substring(1), if (r.children.isNotEmpty) voiceChildrenWords(r.children.length)].join(' · ');
                      }()
                    : 'Said by voice, waiting for Send',
                icon: 'b-send',
                square: look.orange,
                onTap: () => _go(_held.length == 1 ? VoiceCommandPage(auth: _auth, command: _held.first) : VoiceRemindersPage(auth: _auth, held: _held)),
              ),
          ],
        ),
      () {
        final owed = kobo(o['outstanding_kobo']);
        final debtors = kobo(o['debtors_kobo']);
        final overdue = kobo(o['overdue_kobo']);
        final ok = last?['reconciles'] == true;
        final problems = kobo(last?['problems']);
        final tiles = <(TkStat, VoidCallback?)>[
          ((label: 'Still owed', ink: owed > 0 ? look.redInk : t.text, value: naira(owed), line: overdue > 0 ? '${naira(overdue)} overdue' : 'none overdue'), () => _go(DebtorsPage(auth: _auth))),
          // What debtors owe, when it is not the same figure.
          if (debtors != owed) ((label: 'Owed by debtors', ink: look.redInk, value: naira(debtors), line: '${kobo(o['debtors'])} students'), () => _go(DebtorsPage(auth: _auth))),
          ((label: 'Due by today', ink: t.text, value: naira(kobo(o['expected_by_now_kobo'])), line: ''), null),
          ((label: 'This week', ink: t.text, value: naira(kobo(o['this_week_kobo'])), line: 'since Monday'), null),
          if (clearance != null)
            (
              (
                label: 'Cleared',
                ink: t.text,
                value: '${kobo(clearance['cleared'])} of ${kobo(clearance['students'])}',
                line: kobo(clearance['students']) == 0 ? 'no students yet' : '${(100 * kobo(clearance['cleared']) / kobo(clearance['students'])).round()}% of students',
              ),
              () => _go(ClearancePage(auth: _auth)),
            ),
          ((label: 'Matched by itself', ink: t.text, value: '${kobo(mapOf(o['matched'])?['auto_percent'])}%', line: ''), null),
          if (last == null)
            ((label: 'The day’s close', ink: t.text, value: 'Not yet', line: 'after midnight'), () => _go(CloseDayPage(auth: _auth)))
          else
            (
              (
                label: ok ? 'Reconciled' : 'The day’s close',
                ink: ok ? t.text : look.redInk,
                value: ok ? dayWords(str(last['day'])) : '$problems ${problems == 1 ? 'problem' : 'problems'}',
                line: ok
                    ? '${lagosClock(str(last['ran_at']))} by ${str(last['ran_by']) == 'platform' ? 'Taskiem' : 'a person'}'
                    : '${dayWords(str(last['day']))} · ${lagosClock(str(last['ran_at']))}',
              ),
              () => _go(CloseDayPage(auth: _auth, day: str(last['day']))),
            ),
        ];
        return TkStatTiles([for (final x in tiles) x.$1], onTaps: [for (final x in tiles) x.$2]);
      }(),
      if (total > 0)
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            const TkSection(title: 'How parents paid'),
            const SizedBox(height: 6),
            TkSplitBar(
              parts: [
                for (var i = 0; i < how.length; i++)
                  (label: howPaidWords[str(how[i]['how'])] ?? str(how[i]['how']), share: (100 * kobo(how[i]['kobo']) / total).round(), color: colours[i % colours.length]),
              ],
            ),
          ],
        ),
      if (kobo(o['pass_through_kobo']) > 0)
        TkSection(
          title: 'Collected for others',
          children: [
            TkListRow(title: 'In all', amountKobo: kobo(o['pass_through_kobo']), summary: true),
            for (final b in maps(o['pass_through'])) TkListRow(title: str(b['body']), amountKobo: kobo(b['kobo']), summary: true),
          ],
        ),
      if (kobo(o['debtors']) > 0)
        TkSection(
          title: 'Owing, by how late',
          onSeeAll: () => _go(DebtorsPage(auth: _auth)),
          seeAllLabel: 'Debtors',
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 10, 16, 10),
              child: Column(
                children: [
                  for (final (i, b) in buckets.indexed)
                    _AgeBar(
                      label: bucketWords[b]!.replaceFirst(' days', ''),
                      students: kobo(mapOf(aging[b])?['students']),
                      most: most,
                      color: [look.teal, look.lime, look.orange, look.orange, look.red][i],
                      onTap: () => _go(DebtorsPage(auth: _auth, bucket: b)),
                    ),
                ],
              ),
            ),
          ],
        ),
      if (top.isNotEmpty)
        TkSection(
          title: 'Owing the most',
          children: [
            for (final d in top)
              TkListRow(
                title: nameOr(d),
                sub: '${str(d['class'])} · ${lateWords(kobo(d['days_past_due']), dueOn: str(d['due_on']))}',
                amountKobo: kobo(d['balance_kobo']),
                onTap: () => _go(StudentPage(auth: _auth, id: str(d['student_id']))),
              ),
          ],
        ),
    ];
  }
}

/// One age of what is owed: its words, a bar for how many, the count.
class _AgeBar extends StatelessWidget {
  const _AgeBar({required this.label, required this.students, required this.most, required this.color, this.onTap, this.on = false});
  final String label;
  final int students;
  final int most;
  final Color color;
  final VoidCallback? onTap;
  final bool on;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: onTap != null,
      selected: on,
      label: '$label: $students ${students == 1 ? 'student' : 'students'}',
      excludeSemantics: true,
      onTap: onTap,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 5),
          child: Row(
            children: [
              SizedBox(width: 88, child: Text(label, style: tkText(size: 13, weight: on ? 700 : 400, color: t.text))),
              Expanded(
                child: Container(
                  height: 8,
                  decoration: BoxDecoration(color: t.text.withValues(alpha: 0.07), borderRadius: BorderRadius.circular(99)),
                  alignment: Alignment.centerLeft,
                  child: FractionallySizedBox(
                    widthFactor: most == 0 ? 0 : (students / most).clamp(0.0, 1.0),
                    child: Container(decoration: BoxDecoration(color: color, borderRadius: BorderRadius.circular(99))),
                  ),
                ),
              ),
              SizedBox(width: 34, child: Text('$students', textAlign: TextAlign.right, style: tkText(size: 13, weight: 700, color: t.text))),
            ],
          ),
        ),
      ),
    );
  }
}

/// The ages of what is owed, each tappable (Debtors' filter).
class AgeBars extends StatelessWidget {
  const AgeBars({super.key, required this.totals, this.on, required this.onPick});
  final Map<String, dynamic> totals;
  final String? on;
  final ValueChanged<String?> onPick;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final most = buckets.map((b) => kobo(mapOf(totals[b])?['students'])).fold(0, (a, b) => a > b ? a : b);
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 10, 16, 10),
      decoration: BoxDecoration(color: look.card, borderRadius: BorderRadius.circular(20)),
      child: Column(
        children: [
          for (final (i, b) in buckets.indexed)
            _AgeBar(
              label: bucketWords[b]!.replaceFirst(' days', ''),
              students: kobo(mapOf(totals[b])?['students']),
              most: most,
              on: on == b,
              color: [look.teal, look.lime, look.orange, look.orange, look.red][i],
              onTap: () => onPick(on == b ? null : b),
            ),
        ],
      ),
    );
  }
}

/// Says something went through, at the foot.
void said(BuildContext context, String words, {bool error = false}) => showTkToast(context, words, error: error);

/// Nothing yet, with an icon (the kit's empty panel).
Widget nothing(String title, {String? line, String icon = 'info'}) => TkEmpty(icon: icon, title: title, line: line);

/// A setting's value, quiet before the chevron (as drawn).
class QuietValue extends StatelessWidget {
  const QuietValue(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) => ConstrainedBox(
    constraints: const BoxConstraints(maxWidth: 120),
    child: Text(words, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, color: TkTheme.tokens(context).muted)),
  );
}
