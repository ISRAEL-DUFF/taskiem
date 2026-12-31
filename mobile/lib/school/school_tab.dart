// The School tab (docs/spec/mobile-app-look.md, "The school"; web
// SchoolOverview.tsx): the term's fees collected against what was
// expected, this week, what is owed and how late, how parents paid, who
// owes most, the last close; then the school's pages. In Orders' place in
// the bar for a business with Schools on.

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading, TkEmpty;
import '../kit/look.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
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

/// Opens one of the school's sheets, in the open look. True once it did
/// something; what it did, when it answers in words, is said at the foot.
Future<bool> schoolSheet(BuildContext context, Widget sheet) async {
  final done = await showTkOpenSheet<Object>(context, (_) => sheet);
  if (done is String && context.mounted) said(context, done);
  return done != null && done != false;
}

class SchoolTab extends StatelessWidget {
  const SchoolTab({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SchoolTabOpen(auth));
}

class _SchoolTabOpen extends StatefulWidget {
  const _SchoolTabOpen(this.auth);
  final Auth auth;

  @override
  State<_SchoolTabOpen> createState() => _SchoolTabState();
}

class _SchoolTabState extends State<_SchoolTabOpen> {
  Map<String, dynamic>? _ov;
  int? _waiting;
  int? _toCheck;
  String? _error;

  /// No term runs yet: a new school, with nothing to show but the way on.
  bool _noTerm = false;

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
      if (mounted) setState(() => (_ov = mapOf(r?['overview']), _waiting = waiting, _toCheck = toCheck, _error = null, _noTerm = false, _yours = yours, _held = held));
    } on ApiError catch (e) {
      if (mounted) setState(() => e.status == 409 && e.message.contains('no term') ? (_noTerm = true, _error = null) : _error = e.words);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  void _go(Widget page) => pushSchool<void>(context, page).then((_) => _load());

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final o = _ov;
    final term = str(o?['term']);
    return TkScreen(
      title: 'School',
      back: false,
      hero: o == null && (_error != null || _noTerm) ? null : _green(o),
      head: Builder(
        builder: (context) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('School', style: tkOpenType('School', size: 34, color: TkTheme.tokens(context).text)),
            if (term.isNotEmpty) Text(term, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
          ],
        ),
      ),
      actions: [TkHeadButton(icon: 'b-gate', label: 'The gate', onTap: () => _go(GateScreen(auth: _auth)))],
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (o == null && _noTerm) ...[
          const TkQuiet('No term is running yet. Add a session and its terms, then start the first one.'),
          tkOnLine(TkWordsLine(TkInWords(label: 'Set up the terms', semantics: 'Open Classes and terms', size: 15.5, flush: true, onTap: () => _go(TermsPage(auth: _auth))))),
        ],
        if (o == null && _error == null && !_noTerm) const TkLoading(rows: 4, label: 'Loading the school…'),
        if (o != null) ..._overview(o, look),
        TkSection(
          title: 'Go to',
          inset: 56,
          children: [
            _to('Students', 'b-person', o == null ? '' : '${kobo(o['enrolled'])}', () => StudentsPage(auth: _auth)),
            _to('Debtors and reminders', 'b-bell', o == null || kobo(o['debtors']) == 0 ? '' : '${kobo(o['debtors'])}', () => DebtorsPage(auth: _auth)),
            _to(
              'Clearance',
              'b-shield',
              () {
                final c = mapOf(o?['clearance']);
                final n = kobo(c?['students']) - kobo(c?['cleared']);
                return c == null || n <= 0 ? '' : '$n not cleared';
              }(),
              () => ClearancePage(auth: _auth),
            ),
            if (_auth.seesResults) _to('Results', 'b-bars', (_toCheck ?? 0) > 0 ? '$_toCheck to check' : '', () => ResultsPage(auth: _auth)),
            _to('Payments and cash', 'b-cash', (_waiting ?? 0) > 0 ? '$_waiting waiting' : '', () => PaymentsPage(auth: _auth)),
            _to('Receipts', 'b-receipt', '', () => ReceiptsPage(auth: _auth)),
            _to('Classes, terms and fees', 'b-term', '', () => TermsPage(auth: _auth)),
            _to('School settings', 'b-gear', '', () => SchoolSettingsPage(auth: _auth)),
          ],
        ),
      ],
    );
  }

  /// A place to go: how much waits there at its end, else the arrow.
  Widget _to(String title, String icon, String end, Widget Function() page) =>
      TkListRow(title: title, icon: icon, amount: end.isEmpty ? null : end, trailing: end.isEmpty ? const TkGoes() : null, onTap: () => _go(page()));

  /// The green: the term's fees collected, what is still owed, this week's.
  Widget _green(Map<String, dynamic>? o) {
    if (o == null) return const TkMoneyTop(label: 'Collected', kobo: null);
    final expected = kobo(o['expected_kobo']);
    final collected = kobo(o['collected_kobo']);
    final overdue = kobo(o['overdue_kobo']);
    return TkMoneyTop(
      semanticsLabel: 'Collected ${naira(collected)} of ${naira(expected)}',
      label: 'Collected',
      end: '${kobo(o['collected_percent'])}% of expected',
      kobo: collected,
      sub: 'of ${naira(expected)} · ${kobo(o['invoiced'])} of ${kobo(o['enrolled'])} invoiced',
      children: [
        const SizedBox(height: 18),
        Builder(
          builder: (context) => TkProgress(expected == 0 ? 0 : (collected / expected).clamp(0.0, 1.0), color: TkLook.of(context).on, semanticsLabel: 'Collected of expected'),
        ),
        TkPineTwo([
          (words: 'Still owed', figure: naira(kobo(o['outstanding_kobo'])), line: overdue > 0 ? '${naira(overdue)} overdue' : 'none overdue', late: overdue > 0, onTap: () => _go(DebtorsPage(auth: _auth))),
          (words: 'This week', figure: naira(kobo(o['this_week_kobo'])), line: 'since Monday', late: false, onTap: null),
        ]),
      ],
    );
  }

  List<Widget> _overview(Map<String, dynamic> o, TkLook look) {
    final t = TkTheme.tokens(context);
    final top = maps(o['top_debtors']);
    final how = maps(o['how_paid']).where((h) => kobo(h['kobo']) > 0).toList();
    final total = how.fold(0, (n, h) => n + kobo(h['kobo']));
    final clearance = mapOf(o['clearance']);
    final last = mapOf(o['last_close']);
    final owed = kobo(o['outstanding_kobo']);
    final debtors = kobo(o['debtors_kobo']);
    final ok = last?['reconciles'] == true;
    final problems = kobo(last?['problems']);
    final colours = tkOpenShares(context);
    return [
      if (_yours.isNotEmpty || _held.isNotEmpty)
        TkSection(
          title: 'Needs you',
          inset: 56,
          children: [
            if (_yours.isNotEmpty)
              TkListRow(
                title: '${_yours.length} cash ${_yours.length == 1 ? 'payment' : 'payments'} waiting',
                sub: _yours.length == 1
                    ? '${nameOr(_yours.first)}, ${naira(kobo(_yours.first['amount_kobo']))} · ${str(_yours.first['approver']).isEmpty ? 'a second person' : str(_yours.first['approver'])} approves'
                    : 'A second person approves each',
                subLines: 3,
                icon: 'b-cash',
                trailing: const TkGoes(),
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
                trailing: const TkGoes(),
                onTap: () => _go(_held.length == 1 ? VoiceCommandPage(auth: _auth, command: _held.first) : VoiceRemindersPage(auth: _auth, held: _held)),
              ),
          ],
        ),
      if (kobo(o['debtors']) > 0)
        TkSection(
          title: 'Owing, by how late',
          onSeeAll: () => _go(DebtorsPage(auth: _auth)),
          seeAllLabel: 'Debtors',
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 14, 4, 0),
              child: AgeColumns(totals: mapOf(o['aging']) ?? const {}, onPick: (b) => _go(DebtorsPage(auth: _auth, bucket: b))),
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
                // How late stands out only past two weeks.
                sub: kobo(d['days_past_due']) > 14 ? str(d['class']) : '${str(d['class'])} · ${lateWords(kobo(d['days_past_due']), dueOn: str(d['due_on']))}',
                subEnd: kobo(d['days_past_due']) > 14 ? lateWords(kobo(d['days_past_due'])) : '',
                subEndColor: lateInk(context, kobo(d['days_past_due'])),
                amountKobo: kobo(d['balance_kobo']),
                onTap: () => _go(StudentPage(auth: _auth, id: str(d['student_id']))),
              ),
          ],
        ),
      if (total > 0)
        TkSection(
          title: 'How parents paid',
          lead: Padding(
            padding: const EdgeInsets.fromLTRB(4, 12, 4, 6),
            child: TkSplitBar(
              height: 8,
              legend: false,
              parts: [for (final (i, h) in how.indexed) (label: str(h['how']), share: (100 * kobo(h['kobo']) / total).ceil(), color: colours[i % colours.length])],
            ),
          ),
          children: [
            TkKeyLines(large: true, [
              for (final (i, h) in how.indexed)
                (color: colours[i % colours.length], words: howPaidWords[str(h['how'])] ?? str(h['how']), amount: '${(100 * kobo(h['kobo']) / total).round()}%'),
            ]),
          ],
        ),
      if (kobo(o['pass_through_kobo']) > 0)
        TkSection(
          title: 'Collected for others',
          trailing: Padding(padding: const EdgeInsets.only(right: 4), child: Text('${naira(kobo(o['pass_through_kobo']))} in all', style: tkText(size: 14, lineHeight: 1.35, color: t.muted))),
          inset: 56,
          children: [for (final b in maps(o['pass_through'])) TkListRow(title: str(b['body']), icon: 'b-fees', amountKobo: kobo(b['kobo']), summary: true)],
        ),
      TkSection(
        title: 'This term',
        inset: 56,
        children: [
          // What debtors owe, when it is not the same as what is still owed.
          if (debtors != owed)
            TkListRow(title: 'Owed by debtors', sub: '${kobo(o['debtors'])} students', icon: 'b-people', amountKobo: debtors, summary: true, onTap: () => _go(DebtorsPage(auth: _auth))),
          TkListRow(title: 'Due by today', icon: 'b-calendar', amountKobo: kobo(o['expected_by_now_kobo']), summary: true),
          if (clearance != null)
            () {
              final n = kobo(clearance['students']);
              final none = kobo(clearance['no_fees']);
              final cleared = kobo(clearance['cleared']) - none;
              return TkListRow(
                title: 'Cleared',
                sub: n == 0 ? 'No students yet' : (none == n ? 'No fees are set for this term' : '${(100 * cleared / n).round()}% of students'),
                icon: 'b-shield',
                amount: n > 0 && none == n ? 'No fees yet' : '$cleared of $n',
                onTap: () => _go(ClearancePage(auth: _auth)),
              );
            }(),
          TkListRow(title: 'Matched by itself', sub: 'Payments Taskiem placed alone', icon: 'b-bolt', amount: '${kobo(mapOf(o['matched'])?['auto_percent'])}%'),
          if (last == null)
            TkListRow(title: 'The day’s close', sub: 'Not yet, after midnight', icon: 'b-check-ring', trailing: const TkGoes(), onTap: () => _go(CloseDayPage(auth: _auth)))
          else
            TkListRow(
              title: ok ? 'Reconciled' : 'The day’s close',
              sub: '${dayWords(str(last['day']))}, ${lagosClock(str(last['ran_at']))} by ${str(last['ran_by']) == 'platform' ? 'Taskiem' : 'a person'}',
              icon: ok ? 'b-check-ring' : 'b-alert',
              amount: ok ? null : '$problems ${problems == 1 ? 'problem' : 'problems'}',
              amountColor: ok ? null : look.redInk,
              trailing: ok ? const TkGoes() : null,
              onTap: () => _go(CloseDayPage(auth: _auth, day: str(last['day']))),
            ),
        ],
      ),
    ];
  }
}

/// How late, in a colour once it is: amber past two weeks, red past thirty
/// days; quiet before.
Color lateInk(BuildContext context, int days) {
  final look = TkLook.of(context);
  return days > 30 ? look.redInk : (days > 14 ? look.orangeInk : TkTheme.tokens(context).muted);
}

/// What is owed by how late, as coloured columns: the School tab's, and
/// Debtors' filter on its green.
class AgeColumns extends StatelessWidget {
  const AgeColumns({super.key, required this.totals, this.on, required this.onPick});
  final Map<String, dynamic> totals;
  final String? on;
  final ValueChanged<String> onPick;

  static const _short = {'not_due': 'Not due', '0_7': '0–7', '7_14': '7–14', '14_30': '14–30', 'over_30': 'Over 30'};

  @override
  Widget build(BuildContext context) => TkAgeColumns<String>(
    on: on,
    onPick: onPick,
    ages: [
      for (final b in buckets)
        (key: b, words: _short[b]!, said: '${bucketWords[b]!.replaceFirst(' days', '')}: ${kobo(mapOf(totals[b])?['students'])} ${kobo(mapOf(totals[b])?['students']) == 1 ? 'student' : 'students'}', count: kobo(mapOf(totals[b])?['students'])),
    ],
  );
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
    child: Text(words, maxLines: 4, textAlign: TextAlign.end, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, color: TkTheme.tokens(context).muted)),
  );
}
