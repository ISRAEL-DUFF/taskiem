// Voice for schools (docs/spec/voice.md §29, V4 B and C): a question's
// answer opens the school's own page (Debtors on a class, a student,
// Payments and cash, Results on To check or a class), and a reminder said
// by voice is held for Send, drawn as the reminder it will be (drawing 4):
// to the family's guardian, the children and what they owe, the message
// as it will go.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../school/results_pages.dart' show ClassResultsPage, ResultsPage;
import '../school/school_chasing.dart' show DebtorsPage;
import '../school/school_clearance.dart' show ClearancePage;
import '../school/school_money.dart' show PaymentsPage;
import '../school/school_words.dart';
import '../school/students_page.dart' show StudentPage, StudentsPage;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_command.dart' show VoiceCommandPage;
import 'voice_queue.dart';

/// The school's page a voice answer opens (`see` school_*, with its
/// `see_query`), or null when it is not one; [said], the words that asked,
/// over a class opened by them (V4 drawing 10).
Widget? voiceSchoolPage(Auth auth, String see, String query, {String said = ''}) {
  final Map<String, String> q;
  try {
    q = Uri.splitQueryString(query);
  } on Object {
    return null;
  }
  return switch (see) {
    'school_students' => StudentsPage(auth: auth, classId: q['class'] ?? ''),
    'school_clearance' => ClearancePage(auth: auth, classId: q['class'] ?? ''),
    'school_debtors' => DebtorsPage(auth: auth, klass: q['class'] ?? '', level: q['level'] ?? ''),
    'school_student' when (q['id'] ?? '').isNotEmpty => StudentPage(auth: auth, id: q['id']!),
    'school_payments' => PaymentsPage(auth: auth),
    'school_results' when (q['class'] ?? '').isNotEmpty && (q['term'] ?? '').isNotEmpty => ClassResultsPage(auth: auth, term: q['term']!, cls: q['class']!, said: said),
    'school_results' => ResultsPage(auth: auth, show: q['tab'] == 'to_check' ? 'check' : 'all'),
    _ => null,
  };
}

/// The button to a school answer's page, when the answer says none.
String voiceSchoolSeeWords(String see) => switch (see) {
  'school_debtors' => 'See them in Debtors',
  'school_students' => 'See the students',
  'school_clearance' => 'See Clearance',
  'school_student' => 'See the student',
  'school_payments' => 'See Payments and cash',
  'school_results' => 'See Results',
  _ => 'See more',
};

/// A reminder to a family, class or student said by voice, held for Send.
bool voiceIsSchoolReminder(VoiceCommand c) => c.j['reminder'] is Map || (c.j['action'] as String? ?? '').startsWith('school.remind');

/// The reminder as the server reads it back (`reminder` on the command):
/// who it goes to, the guardian and how, the children and what they owe,
/// and the message as it will go.
typedef VoiceReminder = ({String to, String guardian, String via, List<({String name, String klass})> children, int owedKobo, int families, String message});

VoiceReminder voiceReminderOf(VoiceCommand c) {
  final r = mapOf(c.j['reminder']) ?? const <String, dynamic>{};
  final g = mapOf(r['guardian']);
  return (
    to: str(r['to']),
    guardian: str(g?['name']),
    via: str(g?['via']),
    children: [for (final s in maps(r['students'])) (name: str(s['name']), klass: str(s['class']))],
    owedKobo: kobo(r['owed_kobo']),
    families: kobo(r['families']),
    message: str(r['message']).isNotEmpty ? str(r['message']) : c.line,
  );
}

/// "2 children", "Tolu JSS 2A · Dayo JSS 2B".
String voiceChildrenWords(int n) => n == 1 ? '1 child' : '$n children';

/// The held reminder's own rows (drawing 4): to whom, the children and
/// what they owe, and the message as it will go.
class VoiceReminderBody extends StatelessWidget {
  const VoiceReminderBody({super.key, required this.command});
  final VoiceCommand command;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = voiceReminderOf(command);
    final kids = r.children;
    final many = r.families > 1;
    // A whole class's or school's: the first few, and how many more.
    final named = [for (final k in kids.take(6)) [k.name.split(' ').first, k.klass].where((x) => x.isNotEmpty).join(' '), if (kids.length > 6) 'and ${kids.length - 6} more'];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (r.guardian.isNotEmpty || kids.isNotEmpty)
          TkSection(
            title: r.to.isEmpty ? 'To' : 'To ${r.to}',
            inset: 56,
            children: [
              if (many)
                TkListRow(title: '${r.families} families', sub: 'Each gets its own message', icon: 'b-person', square: look.violet, chevron: false)
              else if (r.guardian.isNotEmpty)
                TkListRow(
                  title: r.guardian,
                  sub: [if (r.via.isNotEmpty) 'by ${r.via}', 'the family’s guardian'].join(' · '),
                  icon: 'b-person',
                  square: look.violet,
                  chevron: false,
                ),
              if (kids.isNotEmpty)
                TkListRow(
                  title: kids.length == 1 ? kids.first.name : voiceChildrenWords(kids.length),
                  sub: kids.length == 1 ? kids.first.klass : named.join(' · '),
                  subLines: 3,
                  icon: 'b-school',
                  square: look.blue,
                  chevron: false,
                  amountKobo: r.owedKobo > 0 ? r.owedKobo : null,
                ),
            ],
          ),
        if (r.message.isNotEmpty) ...[
          const SizedBox(height: 18),
          Padding(
            padding: const EdgeInsets.only(left: 4, bottom: 6),
            child: Text(many && r.guardian.isNotEmpty ? 'The message to ${r.guardian}' : 'The message', style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: t.muted)),
          ),
          Container(
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(14)),
            child: Text(r.message, style: tkText(size: 15, lineHeight: 1.45, color: t.text)),
          ),
        ],
      ],
    );
  }
}

/// Reminders said by voice and held, when there are several (School's
/// Needs you): each opens to Send.
class VoiceRemindersPage extends StatelessWidget {
  const VoiceRemindersPage({super.key, required this.auth, required this.held});
  final Auth auth;
  final List<VoiceCommand> held;

  @override
  Widget build(BuildContext context) => TkPageScreen(
    title: 'Reminders not sent',
    backLabel: 'Back to School',
    children: [
      TkSection(
        inset: 56,
        children: [
          for (final c in held)
            () {
              final r = voiceReminderOf(c);
              return TkListRow(
                title: r.to.isEmpty ? 'Reminder' : 'To ${r.to}',
                sub: [if (r.children.isNotEmpty) voiceChildrenWords(r.children.length), lagosClock(c.j['said_at'] as String? ?? '')].where((x) => x.isNotEmpty).join(' · '),
                icon: 'b-send',
                square: TkLook.of(context).orange,
                onTap: () => unawaited(tkPush<void>(context, VoiceCommandPage(auth: auth, command: c))),
              );
            }(),
        ],
      ),
    ],
  );
}
