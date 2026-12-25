// Page starters (pages §10, 3; build-plan-gaps G5): Tickets desk, Expenses
// this month, Leave, Stock count, Deliveries today, Waiting list and Service
// log, each a page with the table and the tools it brings, added from the
// phone. GET /v1/page-starters lists them with what each makes, in words;
// POST /v1/page-starters/{id}/install makes the tables, the tools and the
// page together and publishes them where the person may, saying what was
// given another name and why anything is still a draft (the web's
// Start from a starter, the same words). Changing a page stays on the web.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/list.dart' show TkEmpty;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pages.dart';
import '../kit/open_settings.dart' show TkNotLoaded;
import 'pages_page.dart' show openPage, pageIcon;

/// Opens Page starters.
Future<void> openPageStarters(BuildContext context, Auth auth, {String backLabel = 'Back'}) =>
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => PageStartersPage(auth: auth, backLabel: backLabel)));

const _partWords = {
  'heading': 'a heading',
  'figure': 'figures',
  'list': 'a list',
  'table': 'a table',
  'buttons': 'buttons',
  'status': 'where a run is',
  'board': 'a board',
  'chart': 'a chart',
};

/// A page's parts in a line: "figures, buttons and a board" (the web's words).
String partsWords(List<String> parts) {
  final seen = <String>[];
  for (final p in parts) {
    final w = _partWords[p] ?? p;
    if (!seen.contains(w)) seen.add(w);
  }
  if (seen.length <= 1) return seen.join();
  return '${seen.sublist(0, seen.length - 1).join(', ')} and ${seen.last}';
}

/// What a starter brings, for people (21 December 2026): "/new-ticket
/// (New ticket): adds a row to Tickets, asking for …" as "New ticket" over
/// "/new-ticket · Adds a row to Tickets, asking for …"; "The table Tickets:
/// Title, …" as "A Tickets table" over its columns.
({String title, String sub}) starterMakeWords(String m) {
  final tool = RegExp(r'^/\S+ \(([^)]+)\): (.*)$').firstMatch(m);
  // The word it is called with stays, first on its line (the review, 22
  // December 2026: people need it to use the tool).
  if (tool != null) return (title: tool[1]!, sub: '${m.split(' ').first} · ${tool[2]![0].toUpperCase()}${tool[2]!.substring(1)}');
  final table = RegExp(r'^The table ([^:]+): (.*)$').firstMatch(m);
  if (table != null) return (title: 'A ${table[1]} table', sub: table[2]!);
  return (title: m, sub: '');
}

/// What was made, and why it is not in use yet; a name that was taken
/// says what it is called instead, short.
List<String> madeWords(PageBundleMade m) => [
  if (m.published) 'It is ready, with its tools.' else (m.waiting ?? 'It does nothing until it is published.'),
  for (final t in m.tables)
    if (t.changed) 'The ${t.asked} table is called ${t.name}: ${t.asked} was taken.',
  for (final t in m.tools)
    if (t.changed) 'Called with /${t.command}: /${t.asked} was taken.',
];

class PageStartersPage extends StatefulWidget {
  const PageStartersPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;
  final String backLabel;

  @override
  State<PageStartersPage> createState() => _PageStartersPageState();
}

class _PageStartersPageState extends State<PageStartersPage> {
  List<PageStarter>? _list;
  Object? _error;
  PageBundleMade? _made;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listPageStarters();
      if (mounted) setState(() => (_list = r.starters, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _open(PageStarter s) async {
    final got = await showTkOpenSheet<PageBundleMade>(context, (_) => _AddSheet(auth: widget.auth, starter: s));
    if (got != null && mounted) setState(() => _made = got);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final list = _list;
    final made = _made;
    return TkPageScreen(
      title: 'Page starters',
      titleSize: 30,
      backLabel: widget.backLabel,
      description: 'Pages ready to add, each with the table and the tools it needs. Change one after on the web.',
      onRefresh: _load,
      children: [
        if (made != null)
          TkDone(
            made.published ? '${made.title} is added' : '${made.title} is saved as a draft',
            line: madeWords(made).join(' '),
            next: made.published ? 'Open the page' : null,
            onNext: () => unawaited(openPage(context, widget.auth, made.page, backLabel: 'Back to Page starters')),
          ),
        if (_error != null)
          if (list == null) TkNotLoaded('The starters did not load', why: errorWords(_error!), onTry: _load) else TkErrorBox(errorWords(_error!)),
        if (list == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the starters…'),
        if (list != null && list.isEmpty) const TkEmpty(mark: 'b-table', ring: true, title: 'No starters', line: 'Make a page on the web from one of your tables.'),
        if (list != null && list.isNotEmpty)
          TkSection(
            title: 'Pages to add',
            inset: 56,
            children: [
              for (final s in list)
                TkListRow(
                  // What it is (the server's words, too long for a line)
                  // opens on a tap, at the top of its sheet.
                  title: s.title,
                  titleLines: 2,
                  icon: pageIcon(s.icon),
                  semanticsLabel: '${s.title}: ${s.about} Add it',
                  trailing: const TkGoes(),
                  onTap: () => unawaited(_open(s)),
                ),
            ],
          ),
      ],
    );
  }
}

/// A starter's sheet: what the page has and what it brings, then Add it.
class _AddSheet extends StatefulWidget {
  const _AddSheet({required this.auth, required this.starter});
  final Auth auth;
  final PageStarter starter;

  @override
  State<_AddSheet> createState() => _AddSheetState();
}

class _AddSheetState extends State<_AddSheet> with TkSending {
  Future<void> _add() => sending(() => widget.auth.api.installPageStarter(id: widget.starter.id, body: const PageBundleRequest(publish: true)));

  @override
  Widget build(BuildContext context) {
    final s = widget.starter;
    return TkFormSheet(
      title: s.title,
      crumb: 'Page starters',
      fit: true,
      action: busy ? 'Adding…' : 'Add it',
      onAction: busy ? null : () => unawaited(_add()),
      footUnder: 'Ready to use at once',
      children: [
        if (s.about.isNotEmpty) TkSheetWords(s.about, loud: true),
        TkSheetGroup(
          'The page',
          children: [TkListRow(title: s.page, titleLines: 2, sub: 'It has ${partsWords(s.parts)}', subLines: 3, icon: pageIcon(s.icon))],
        ),
        if (s.makes.isNotEmpty)
          TkSheetGroup(
            'It brings',
            children: [
              for (final m in s.makes)
                () {
                  final w = starterMakeWords(m);
                  return TkListRow(title: w.title, titleLines: 2, sub: w.sub, subLines: 4, icon: m.startsWith('/') ? 'b-tools' : 'b-list');
                }(),
            ],
          ),
        if (error case final e?) TkErrorBox('Not added. $e'),
      ],
    );
  }
}
