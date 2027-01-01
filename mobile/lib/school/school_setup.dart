// The school's setup (docs/schools.md §4 to §6; web Schools.tsx,
// SchoolFees.tsx, SchoolAccounts.tsx): classes and terms, a class's fees,
// invoicing the term (what it will do first, then confirmed), importing
// students from a CSV (checked first), account numbers, promotion, and
// the owner's settings. The school's wallet is set up on the web.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/money_page.dart' show pickStatement;
import '../chat/words.dart' show naira;
import '../kit/forms.dart' show errorWords, nairaKobo, nairaText;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../chat/groups.dart' show askSure, pickOneOf;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_school.dart';
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/open_stock.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField, TkCta, TkPickBox;
import '../theme/look.dart';
import '../chat/words.dart' show CardTone;
import '../kit/forms.dart' show TkSwitch;
import '../theme/theme.dart';
import 'school_tab.dart' show pushSchool, said, schoolSheet;
import 'school_words.dart';
import 'students_page.dart' show StudentsPage, StudentPage, loadClasses;

// --- Classes and terms ---

class TermsPage extends StatelessWidget {
  const TermsPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _TermsPageOpen(this));
}

class _TermsPageOpen extends StatefulWidget {
  const _TermsPageOpen(this.page);
  final TermsPage page;

  @override
  State<_TermsPageOpen> createState() => _TermsPageState();
}

class _TermsPageState extends State<_TermsPageOpen> {
  TermsPage get _page => widget.page;
  List<Map<String, dynamic>>? _sessions;
  List<Map<String, dynamic>> _classes = const [];
  String? _error;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/sessions'));
      final c = await loadClasses(_auth);
      if (mounted) setState(() => (_sessions = maps(r?['sessions']), _classes = c, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _start(Map<String, dynamic> term) async {
    final skips = skippedTerms(_sessions ?? const [], term);
    final ok = await askSure(
      context,
      title: skips.isEmpty ? 'Start ${str(term['name'])} now?' : 'Start ${str(term['name'])} and skip ${skips.length == 1 ? skips.first : '${skips.length} terms'}?',
      body: startTermWords(_sessions ?? const [], term),
      ok: skips.isEmpty ? 'Start it' : 'Skip and start',
      cancel: 'Not now',
      danger: skips.isNotEmpty,
      icon: 'b-calendar',
    );
    if (!ok) return;
    try {
      final r = mapOf(await _auth.transport.send('POST', '$schoolApi/terms/${str(term['id'])}/start', body: const {}));
      if (mounted) said(context, '${str(term['name'])} has started: ${kobo(r?['enrolled'])} enrolled');
      await _load();
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  Future<void> _add() async {
    final pick = await pickOneOf(
      context,
      open: true,
      title: 'Add',
      icons: const {'class': 'b-people', 'term': 'b-calendar', 'session': 'b-school'},
      choices: const [('class', 'A class', 'Its name and arm, as JSS 1A'), ('term', 'A term', 'Its dates, and the day fees are due'), ('session', 'A session', 'A school year, as 2026/2027')],
    );
    if (!mounted || pick == null) return;
    if (pick == 'term' && (_sessions ?? const []).isEmpty) {
      said(context, 'Add a session first, such as ${nextSessionLabel(const [])}: a term is in one.', error: true);
      return;
    }
    if (await schoolSheet(context, _AddSheet(auth: _auth, what: pick, sessions: _sessions ?? const [], nextOrder: nextClassOrder(_classes)))) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final s = _sessions;
    final manage = _auth.schoolManage;
    return TkPageScreen(
      title: 'Classes and terms',
      backLabel: 'Back to School',
      onRefresh: _load,
      action: manage ? TkHeadButton(icon: 'plus', label: 'Add a class, term or session', onTap: _add) : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(rows: 3, label: 'Loading terms…'),
        if (s != null && s.isEmpty) const TkQuiet('No school year yet. Add a session, then its terms.'),
        for (final x in s ?? const <Map<String, dynamic>>[]) ...[
          TkSection(
            title: str(x['label']),
            children: [
              TkRailRows([
                for (final term in maps(x['terms']))
                  (
                    title: str(term['name']),
                    lines: [
                      ['${dayWords(str(term['starts_on']), weekday: false)} to ${dayWords(str(term['ends_on']), weekday: false)}', if (kobo(term['enrolled']) > 0) '${kobo(term['enrolled'])} enrolled'].join(' · '),
                      [
                        'Fees due ${dayWords(str(term['fees_due_on']), weekday: false)}',
                        if (str(term['state']) == 'planned') 'planned',
                        if (str(term['state']) == 'past') 'past',
                        if (term['last_of_session'] == true) 'ends the session',
                      ].join(' · '),
                    ],
                    end: str(term['state']) == 'current'
                        ? Text('Current', style: tkText(size: 15, lineHeight: 1.4).merge(tkStandOut(look.accent)))
                        : (str(term['state']) == 'planned' && manage ? TkInWords(label: 'Start', semantics: 'Start ${str(term['name'])}', size: 15, onTap: () => _start(term)) : null),
                    onTap: () => pushSchool<void>(context, _TermPage(auth: _auth, term: term, session: x, classes: _classes.length)).then((_) => _load()),
                  ),
              ]),
            ],
          ),
          () {
            final now = maps(x['terms']).where((t) => str(t['state']) == 'current').firstOrNull;
            return TkSection(
              title: now == null ? 'At the end of ${str(x['label'])}' : str(now['name']),
              inset: 56,
              children: [
                if (now != null) ...[
                  TkListRow(
                    title: 'Fees',
                    sub: 'What each of the ${_classes.length} classes pays',
                    icon: 'b-fees',
                    trailing: const TkGoes(),
                    onTap: () => openClassFees(context, _auth, now).then((_) => _load()),
                  ),
                  TkListRow(
                    title: 'Invoices',
                    sub: 'Who is billed, and what is still due',
                    icon: 'b-receipt',
                    trailing: const TkGoes(),
                    onTap: () => pushSchool<void>(context, TermInvoicesPage(auth: _auth, term: now)),
                  ),
                ],
                if (x['promoted_at'] != null)
                  TkListRow(
                    title: 'Promoted',
                    sub: '${dayWords(str(x['promoted_at']))}; see who moved',
                    icon: 'b-arrow',
                    trailing: const TkGoes(),
                    onTap: () => pushSchool<void>(context, PromotionPage(auth: _auth, session: x)),
                  )
                else
                  TkListRow(
                    title: now == null ? 'Promotion' : 'Promotion at the end',
                    sub: 'Who moves up, who repeats',
                    icon: 'b-arrow',
                    trailing: const TkGoes(),
                    onTap: () => pushSchool<void>(context, PromotionPage(auth: _auth, session: x)).then((_) => _load()),
                  ),
              ],
            );
          }(),
        ],
        TkSection(
          title: 'Classes',
          countWords: _classes.isEmpty ? null : '${_classes.length}',
          empty: 'No classes yet.',
          inset: 12,
          children: [
            for (final c in _classes)
              TkListRow(
                leading: const SizedBox.shrink(),
                title: str(c['label']),
                sub: manage ? '${kobo(c['students'])} ${kobo(c['students']) == 1 ? 'student' : 'students'} · order ${kobo(c['order'])}' : '',
                trailing: manage
                    ? TkInWords(
                        label: 'Change',
                        semantics: 'Change ${str(c['label'])}',
                        size: 15,
                        onTap: () async {
                          if (await schoolSheet(context, _AddSheet(auth: _auth, what: 'class', sessions: const [], nextOrder: 0, klass: c))) await _load();
                        },
                      )
                    : _Quiet('${kobo(c['students'])} ${kobo(c['students']) == 1 ? 'student' : 'students'}'),
                onTap: () => pushSchool<void>(context, StudentsPage(auth: _auth, classId: str(c['id']))),
              ),
          ],
        ),
      ],
    );
  }
}

/// Quiet words at a row's end (42 students, Default).
class _Quiet extends StatelessWidget {
  const _Quiet(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => Text(words, style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted));
}

/// A term's "Ends the session" switch: saved once (a second tap while it
/// saves does nothing), then the page closes so Terms reads it again.
class _EndsSession extends StatefulWidget {
  const _EndsSession({required this.auth, required this.term});
  final Auth auth;
  final Map<String, dynamic> term;

  @override
  State<_EndsSession> createState() => _EndsSessionState();
}

class _EndsSessionState extends State<_EndsSession> {
  bool _busy = false;

  Future<void> _save(bool v) async {
    if (_busy) return;
    final term = widget.term;
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('PUT', '$schoolApi/terms/${Uri.encodeComponent(str(term['id']))}', body: {
        'name': term['name'],
        'starts_on': term['starts_on'],
        'ends_on': term['ends_on'],
        'fees_due_on': term['fees_due_on'],
        'ends_session': v,
      });
      if (!mounted) return;
      said(context, v ? '${str(term['name'])} ends the session' : '${str(term['name'])} doesn’t end the session');
      Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) {
        said(context, errorWords(e), error: true);
        setState(() => _busy = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final term = widget.term;
    final last = term['last_of_session'] == true;
    final chosen = term['ends_session'];
    return TkListRow(
      leading: const SizedBox.shrink(),
      title: 'Ends the session',
      sub: switch (chosen) {
        true => 'Session averages and positions too',
        false => 'You chose not; its last term does',
        _ => last ? 'Last term, with session averages' : '',
      },
      chevron: false,
      trailing: TkSwitch(label: 'Ends the session', on: last, onChanged: widget.auth.schoolManage && !_busy ? _save : null),
    );
  }
}

/// One term: its fees, invoicing it, its invoices and results.
class _TermPage extends StatelessWidget {
  const _TermPage({required this.auth, required this.term, required this.session, required this.classes});
  final Auth auth;
  final Map<String, dynamic> term;
  final Map<String, dynamic> session;
  final int classes;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final state = str(term['state']);
    final enrolled = kobo(term['enrolled']);
    final name = '${str(term['name'])} · ${str(session['label'])}';
    return TkPageScreen(
      title: str(term['name']),
      backLabel: 'Back to Classes and terms',
      // A past term is read-only; Terms reads it again once changed.
      action: auth.schoolManage && state != 'past'
          ? Padding(
              padding: const EdgeInsets.only(right: 8),
              child: TkInWords(
                label: 'Change',
                semantics: 'Change ${str(term['name'])}’s dates',
                size: 15.5,
                onTap: () async {
                  final done = await schoolSheet(context, _AddSheet(auth: auth, what: 'term', sessions: [session], nextOrder: 0, term: term));
                  if (done && context.mounted) Navigator.of(context).pop();
                },
              ),
            )
          : null,
      children: [
        TkPageFigure(
          label: str(session['label']),
          end: state == 'current' ? 'Current' : (state == 'planned' ? 'Planned' : 'Past'),
          endInk: state == 'current' ? look.accent : null,
          figure: '$enrolled',
          after: enrolled == 1 ? 'student' : 'students',
          line: '${dayWords(str(term['starts_on']), weekday: false)} to ${dayWords(str(term['ends_on']), weekday: false)} · fees due ${dayWords(str(term['fees_due_on']), weekday: false)}',
        ),
        TkSection(
          inset: 56,
          children: [
            TkListRow(title: 'Fees', sub: 'What each class pays', icon: 'b-fees', trailing: _Quiet('$classes ${classes == 1 ? 'class' : 'classes'}'), onTap: () => openClassFees(context, auth, term)),
            if (state == 'current' && auth.schoolManage)
              TkListRow(
                title: 'Invoice the term',
                sub: 'One invoice a student, from their class’s fees',
                icon: 'b-send',
                trailing: const TkGoes(),
                onTap: () => schoolSheet(context, InvoiceTermSheet(auth: auth, term: term, termName: name)),
              ),
            if (state != 'planned')
              TkListRow(title: 'Invoices', sub: 'Who is billed, and what is still due', icon: 'b-receipt', trailing: const TkGoes(), onTap: () => pushSchool<void>(context, TermInvoicesPage(auth: auth, term: term))),
          ],
        ),
        // Results (docs/spec/school-results.md, R8): the term that ends the
        // session gives each class its session average and positions.
        TkSection(
          title: 'At its end',
          inset: 12,
          children: [
            _EndsSession(auth: auth, term: term),
          ],
        ),
      ],
    );
  }
}

/// Adding a class, a term or a session; or changing [term] or [klass].
class _AddSheet extends StatefulWidget {
  const _AddSheet({required this.auth, required this.what, required this.sessions, required this.nextOrder, this.term, this.klass});
  final Auth auth;
  final String what;
  final List<Map<String, dynamic>> sessions;
  final int nextOrder;
  final Map<String, dynamic>? term;
  final Map<String, dynamic>? klass;

  @override
  State<_AddSheet> createState() => _AddSheetState();
}

const _termNames = ['First term', 'Second term', 'Third term'];

class _AddSheetState extends State<_AddSheet> with TkSending {
  final _a = TextEditingController();
  final _b = TextEditingController();
  late final _order = TextEditingController(text: '${widget.klass == null ? widget.nextOrder : kobo(widget.klass!['order'])}');
  late String _session = widget.sessions.isEmpty ? '' : str(widget.sessions.last['id']);
  late final _dates = <String, DateTime?>{for (final k in const ['starts_on', 'ends_on', 'fees_due_on']) k: widget.term == null ? null : DateTime.tryParse(str(widget.term![k]))};

  @override
  void initState() {
    super.initState();
    if (widget.what == 'session') _a.text = nextSessionLabel(widget.sessions);
    if (widget.klass != null) {
      _a.text = str(widget.klass!['name']);
      _b.text = str(widget.klass!['arm']);
    }
    // The next term of the year, to change if the school says it otherwise.
    if (widget.what == 'term') _a.text = widget.term == null ? _next() : str(widget.term!['name']);
    _a.addListener(() => setState(() {}));
    _b.addListener(() => setState(() {}));
  }

  String _next() {
    final n = maps(widget.sessions.where((s) => str(s['id']) == _session).firstOrNull?['terms']).length;
    return n < _termNames.length ? _termNames[n] : '';
  }

  @override
  void dispose() {
    _a.dispose();
    _b.dispose();
    _order.dispose();
    super.dispose();
  }

  bool get _ready => switch (widget.what) {
    'term' => _a.text.trim().isNotEmpty && _session.isNotEmpty && !_dates.values.contains(null),
    _ => _a.text.trim().isNotEmpty,
  };

  String get _named => '${_a.text.trim()}${widget.what == 'class' ? _b.text.trim() : ''}';

  Future<void> _save() => sending(() async {
    final dates = {'name': _a.text.trim(), for (final e in _dates.entries) if (e.value != null) e.key: dayKey(e.value!)};
    if (widget.term != null) {
      await widget.auth.transport.send('PUT', '$schoolApi/terms/${Uri.encodeComponent(str(widget.term!['id']))}', body: dates);
      return '$_named saved';
    }
    if (widget.klass != null) {
      await widget.auth.transport.send('PUT', _class, body: {'name': _a.text.trim(), 'arm': _b.text.trim(), 'order': int.tryParse(_order.text.trim()) ?? kobo(widget.klass!['order'])});
      return '$_named saved';
    }
    final (path, body) = switch (widget.what) {
      'class' => ('$schoolApi/classes', {'name': _a.text.trim(), 'arm': _b.text.trim(), 'order': int.tryParse(_order.text.trim()) ?? widget.nextOrder}),
      'session' => ('$schoolApi/sessions', {'label': _a.text.trim()}),
      _ => ('$schoolApi/sessions/$_session/terms', dates),
    };
    await widget.auth.transport.send('POST', path, body: body);
    return '$_named added';
  });

  String get _class => '$schoolApi/classes/${Uri.encodeComponent(str(widget.klass?['id']))}';

  /// A class no student was ever in, taken off the list.
  Future<void> _remove() async {
    final label = str(widget.klass!['label']);
    if (!await askSure(context, title: 'Remove $label?', icon: 'b-trash', body: 'It goes from the list of classes, with its place in the order.', ok: 'Remove', cancel: 'Keep', danger: true) || !mounted) return;
    await sending(() async {
      await widget.auth.transport.send('DELETE', _class);
      return '$label removed';
    });
  }

  /// A term that has not started, taken off with the fees set for it.
  Future<void> _removeTerm() async {
    final label = str(widget.term!['name']);
    if (!await askSure(context, title: 'Remove $label?', icon: 'b-trash', body: 'It has not started, so no student is in it. The fees set for it are lost with it.', ok: 'Remove', cancel: 'Keep', danger: true) || !mounted) return;
    await sending(() async {
      await widget.auth.transport.send('DELETE', '$schoolApi/terms/${Uri.encodeComponent(str(widget.term!['id']))}');
      return '$label removed';
    });
  }

  Widget _date(String key, String label, {String? hint}) {
    final d = _dates[key];
    return TkKitField(
      label: label,
      hint: hint,
      field: false,
      child: TkPickBox(
        label: label,
        icon: 'b-calendar',
        empty: d == null,
        shown: d == null ? 'Choose' : dayWords(dayKey(d), weekday: false),
        onTap: () async {
          final now = DateTime.now();
          final from = d ?? _dates['starts_on'] ?? now;
          final p = await showDatePicker(context: context, initialDate: from, firstDate: DateTime(from.year - 1), lastDate: DateTime(from.year + 2));
          if (p != null && mounted) setState(() => _dates[key] = p);
        },
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final change = widget.term != null || widget.klass != null;
    final empty = widget.klass != null && kobo(widget.klass!['students']) == 0;
    final planned = widget.term != null && str(widget.term!['state']) == 'planned';
    final title = change ? 'Change ${str(widget.klass?['label'] ?? widget.term?['name'])}' : {'class': 'Add a class', 'term': 'Add a term', 'session': 'Add a session'}[widget.what]!;
    final label = str(widget.sessions.where((s) => str(s['id']) == _session).firstOrNull?['label']);
    return TkFormSheet(
      fit: true,
      title: title,
      crumb: widget.term != null ? label : null,
      wrong: error,
      action: change ? (busy ? 'Saving…' : 'Save') : (busy ? 'Adding…' : (widget.what == 'term' ? 'Add the term' : 'Add $_named'.trim())),
      onAction: busy || !_ready ? null : _save,
      secondUnder: true,
      second: empty ? 'Remove the class' : (planned ? 'Remove the term' : 'Cancel'),
      secondDanger: empty || planned,
      onSecond: empty || planned ? (busy ? null : (empty ? _remove : _removeTerm)) : () => Navigator.of(context).pop(),
      children: [
        if (widget.what == 'class')
          TkFormGroup(children: [
            TkTwoFields(
              TkKitField(label: 'Name', hint: 'JSS 1, Primary 4', child: TkTextBox(controller: _a, max: 40)),
              TkKitField(label: 'Arm (optional)', hint: 'A, Science', child: TkTextBox(controller: _b, max: 10)),
              wide: 1.5,
            ),
            TkKitField(label: 'Order in the list', hint: 'Students move up in this order. Arms of one class share it.', child: TkTextBox(controller: _order, digits: 3)),
          ]),
        if (widget.what == 'session') TkFormGroup(children: [TkKitField(label: 'School year', hint: 'As 2026/2027', child: TkTextBox(controller: _a, max: 20))]),
        if (widget.what == 'term')
          TkFormGroup(children: [
            if (!change && label.isNotEmpty)
              TkKitField(
                label: 'Session',
                field: false,
                child: TkPickBox(
                  label: 'Session',
                  shown: label,
                  onTap: () async {
                    final v = await pickOneOf(context, open: true, title: 'Session', value: _session, choices: [for (final s in widget.sessions) (str(s['id']), str(s['label']), '')]);
                    if (v == null || !mounted) return;
                    final typed = _a.text.isNotEmpty && _a.text != _next();
                    setState(() => _session = v);
                    if (!typed) _a.text = _next();
                  },
                ),
              ),
            TkKitField(label: 'Term', hint: 'First term, Second term', child: TkTextBox(controller: _a, max: 40)),
            TkTwoFields(_date('starts_on', 'Starts'), _date('ends_on', 'Ends')),
            _date('fees_due_on', 'Fees due', hint: change ? 'Invoices already made keep the day they are due.' : 'Reminders and lateness count from this day.'),
          ]),
      ],
    );
  }
}

// --- A term's fees ---

/// Opens the classes' fees for a term, as drawn: a page with the classes
/// across its top.
Future<void> openClassFees(BuildContext context, Auth auth, Map<String, dynamic> term) => pushSchool<void>(context, ClassFeesPage(auth: auth, term: term));

class _ItemRow {
  _ItemRow(Map<String, dynamic>? i)
    : id = str(i?['id']),
      name = str(i?['name']),
      amount = TextEditingController(text: i == null ? '' : nairaText(kobo(i['amount_kobo']))),
      forWhom = str(i?['pass_through_for']),
      optional = str(i?['kind']) == 'optional';

  /// The item it is now: a new name keeps the students who take it.
  final String id;
  String name;
  final TextEditingController amount;
  String forWhom;
  bool optional;
  int get kobo_ => nairaKobo(amount.text) ?? 0;
}

/// A class's fees for a term (as drawn): the classes across the top, each
/// item with its amount, what every student pays, and copying.
class ClassFeesPage extends StatelessWidget {
  const ClassFeesPage({super.key, required this.auth, required this.term});
  final Auth auth;
  final Map<String, dynamic> term;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _ClassFeesPageOpen(this));
}

class _ClassFeesPageOpen extends StatefulWidget {
  const _ClassFeesPageOpen(this.page);
  final ClassFeesPage page;

  @override
  State<_ClassFeesPageOpen> createState() => _ClassFeesPageState();
}

class _ClassFeesPageState extends State<_ClassFeesPageOpen> {
  ClassFeesPage get _page => widget.page;
  Map<String, dynamic>? _r;
  Auth get _auth => _page.auth;
  String _class = '';
  List<_ItemRow> _rows = [];
  bool _changed = false;
  bool _busy = false;
  String? _error;

  String get _base => '$schoolApi/terms/${str(_page.term['id'])}/fees';
  bool get _editable => _page.auth.schoolManage && str(_page.term['state']) != 'past';
  List<Map<String, dynamic>> get _classes => maps(_r?['classes']);
  Map<String, dynamic>? get _c => _classes.where((x) => str(x['class_id']) == _class).firstOrNull;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final r in _rows) {
      r.amount.dispose();
    }
    super.dispose();
  }

  /// [keep]: what was typed (or opened to change) while it was read stays.
  Future<void> _load({bool keep = false}) async {
    try {
      final r = mapOf(await _page.auth.transport.send('GET', _base));
      if (!mounted) return;
      setState(() {
        _r = r;
        if (_class.isEmpty && _classes.isNotEmpty) _class = str(_classes.first['class_id']);
        if (!keep || !_changed && (ModalRoute.of(context)?.isCurrent ?? true)) _show();
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  void _show() {
    for (final r in _rows) {
      r.amount.dispose();
    }
    _rows = [
      for (final i in maps(_c?['items'])) _ItemRow(i)..amount.addListener(_touched),
    ];
    _changed = false;
  }

  void _touched() {
    if (mounted && !_changed) setState(() => _changed = true);
  }

  /// Asked before anything typed is lost.
  Future<bool> _leave() async =>
      !_changed || await askSure(context, title: 'Leave ${str(_c?['class'])}’s changes?', body: 'They are not saved.', ok: 'Leave them', cancel: 'Stay', icon: 'b-note');

  Future<void> _refresh() async {
    if (_busy || !await _leave() || !mounted) return;
    setState(_show);
    await _load(keep: true);
  }

  Future<void> _pick(String id) async {
    if (_busy || id == _class) return;
    if (!await _leave()) return;
    setState(() {
      _class = id;
      _show();
    });
  }

  Future<void> _put(Future<Object?> Function() f, String done) async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = mapOf(await f());
      if (!mounted) return;
      final drafts = kobo(r?['drafts_updated']);
      said(context, drafts > 0 ? '$done; $drafts drafts updated' : done);
      _changed = false;
      // The boxes stay shut until the saved fees are in them.
      await _load();
      if (mounted) setState(() => _busy = false);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  Future<void> _save() async {
    // The server takes no item of ₦0.
    final bad = _rows.where((r) => (nairaKobo(r.amount.text) ?? 0) <= 0).firstOrNull;
    if (bad != null) {
      setState(() => _error = '${bad.name} needs an amount.');
      return;
    }
    final name = str(_c?['class']);
    if (_rows.every((r) => r.optional)) {
      final none = _rows.isEmpty;
      if (!await askSure(
            context,
            title: 'Save $name with ${none ? 'no fees' : 'only optional items'}?',
            body: none ? 'Nobody in $name is invoiced for the term while it has no fees.' : 'No item is for every student. A student who takes none of them gets no invoice for the term.',
            ok: none ? 'Save with no fees' : 'Save it so',
            cancel: 'Keep editing',
            icon: 'b-fees',
          ) ||
          !mounted) {
        return;
      }
    }
    await _put(
      () => _page.auth.transport.send('PUT', '$_base/${Uri.encodeComponent(_class)}', body: {
        'items': [
          for (final r in _rows)
            {if (r.id.isNotEmpty) 'id': r.id, 'name': r.name, 'amount_kobo': r.kobo_, 'kind': r.optional ? 'optional' : 'required', if (r.forWhom.isNotEmpty) 'pass_through_for': r.forWhom},
        ],
      }),
      '${str(_c?['class'])}’s fees saved',
    );
  }

  Future<void> _edit(_ItemRow? r) async {
    final got = await showTkOpenSheet<Object>(context, (_) => _ItemSheet(item: r, of: str(_c?['class'])));
    if (!mounted || got == null) return;
    setState(() {
      _changed = true;
      if (got == 'remove' && r != null) {
        _rows.remove(r);
        // Its box may still be on the screen, with the cursor in it, until
        // the next picture.
        WidgetsBinding.instance.addPostFrameCallback((_) => r.amount.dispose());
      } else if (got is _ItemRow && r == null) {
        _rows.add(got..amount.addListener(_touched));
      }
    });
  }

  Future<void> _copyClass() async {
    final from = await pickOneOf(context, open: true, title: 'Copy from', choices: [for (final c in _others) (str(c['class_id']), str(c['class']), kobo(c['required_kobo']) > 0 ? naira(kobo(c['required_kobo'])) : 'No fees yet')]);
    if (from == null || !mounted || !await _leave()) return;
    await _put(() => _auth.transport.send('POST', '$_base/${Uri.encodeComponent(_class)}/copy', body: {'from_term': str(_page.term['id']), 'from_class': from}), 'Copied');
  }

  Iterable<Map<String, dynamic>> get _others => _classes.where((c) => str(c['class_id']) != _class);

  @override
  Widget build(BuildContext context) {
    final c = _c;
    final prev = mapOf(_r?['previous_term']);
    final name = str(c?['class']);
    return PopScope(
      canPop: !_changed,
      onPopInvokedWithResult: (did, _) async {
        if (did || !await _leave() || !context.mounted) return;
        setState(() => _changed = false);
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (context.mounted) Navigator.of(context).pop();
        });
      },
      child: TkPageScreen(
        title: 'Fees for ${str(_page.term['name'])}',
        backLabel: 'Back to Classes and terms',
        onRefresh: _refresh,
        // Each class with what its students pay.
        under: _classes.isEmpty
            ? null
            : TkChips<String>(
                label: 'Class',
                chips: [for (final x in _classes) (str(x['class_id']), str(x['class']))],
                subs: {for (final x in _classes) str(x['class_id']): kobo(x['required_kobo']) > 0 ? naira(kobo(x['required_kobo'])) : 'No fees yet'},
                on: _class,
                onPick: _pick,
              ),
        foot: _editable && c != null
            ? Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (_error != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(_error!)),
                  TkCta(label: _busy ? 'Saving…' : 'Save $name’s fees', onTap: _busy ? null : _save),
                ],
              )
            : null,
        children: [
          if (_error != null && c == null) TkNotLoaded('Couldn’t load the fees', why: _error!, onTry: _load),
          if (_r == null && _error == null) const TkLoading(rows: 3, label: 'Loading fees…'),
          if (c != null) ...[
            TkSection(
              inset: 12,
              empty: 'No fees yet for $name.',
              children: [
                for (final r in _rows)
                  TkListRow(
                    leading: const SizedBox.shrink(),
                    title: r.name,
                    titleLines: 3,
                    sub: [if (r.optional) 'Optional', if (r.forWhom.isNotEmpty) '${r.optional ? 'collected' : 'Collected'} for ${r.forWhom}'].join(' · '),
                    subLines: 2,
                    semanticsLabel: '${r.name}, ${r.optional ? 'optional' : 'every student pays it'}${r.forWhom.isEmpty ? '' : ', collected for ${r.forWhom}'}${_editable ? ': change' : ''}',
                    merge: false,
                    trailing: TkCountBox(controller: r.amount, label: '${r.name}, amount', money: true, enabled: _editable && !_busy),
                    onTap: _editable ? () => _busy ? null : _edit(r) : null,
                  ),
                if (_editable) TkListRow(title: 'Add an item', icon: 'b-plus', accent: true, onTap: () => _busy ? null : _edit(null)),
              ],
            ),
            // As it is typed: what every student pays.
            ListenableBuilder(listenable: Listenable.merge([for (final r in _rows) r.amount]), builder: (context, _) => _comes()),
            if (_editable && (prev != null || _others.isNotEmpty))
              TkSection(
                title: 'Start from other fees',
                inset: 56,
                children: [
                  if (prev != null)
                    TkListRow(
                      title: '${str(prev['name'])} ${str(prev['session'])}',
                      sub: '$name as it was',
                      icon: 'b-copy',
                      merge: false,
                      trailing: TkInWords(label: 'Copy', semantics: 'Copy $name’s fees from ${str(prev['name'])} ${str(prev['session'])}', size: 15, onTap: _busy ? null : _copyLast),
                      onTap: _busy ? null : _copyLast,
                    ),
                  if (_others.isNotEmpty)
                    TkListRow(
                      title: 'Another class',
                      sub: _others.map((c) => str(c['class'])).join(', '),
                      icon: 'b-copy',
                      merge: false,
                      trailing: TkInWords(label: 'Copy', semantics: 'Copy another class’s fees', size: 15, onTap: _busy ? null : _copyClass),
                      onTap: _busy ? null : _copyClass,
                    ),
                ],
              ),
          ],
        ],
      ),
    );
  }

  Future<void> _copyLast() async {
    if (!await _leave()) return;
    await _put(() => _auth.transport.send('POST', '$_base/${Uri.encodeComponent(_class)}/copy', body: const {}), 'Copied');
  }

  Widget _comes() {
    final required = _rows.where((r) => !r.optional).fold(0, (n, r) => n + r.kobo_);
    final pass = _rows.where((r) => !r.optional && r.forWhom.isNotEmpty).fold(0, (n, r) => n + r.kobo_);
    final optional = _rows.where((r) => r.optional).fold(0, (n, r) => n + r.kobo_);
    final whom = {for (final r in _rows) if (!r.optional && r.forWhom.isNotEmpty) r.forWhom}.join(' and ');
    return TkComesTo(
      words: 'Every student pays',
      figure: naira(required),
      lines: [if (pass > 0) '${naira(pass)} of it is for $whom', if (optional > 0) '${naira(optional)} more is optional'],
    );
  }
}

/// One fee item: its name, whether every student pays it, and who it is
/// collected for; answers the item (new), 'remove', or null.
class _ItemSheet extends StatefulWidget {
  const _ItemSheet({required this.item, required this.of});

  /// The class.
  final String of;
  final _ItemRow? item;

  @override
  State<_ItemSheet> createState() => _ItemSheetState();
}

class _ItemSheetState extends State<_ItemSheet> {
  late final _name = TextEditingController(text: widget.item?.name ?? '');
  late final _amount = TextEditingController(text: widget.item?.amount.text ?? '');
  late final _for = TextEditingController(text: widget.item?.forWhom ?? '');
  late bool _optional = widget.item?.optional ?? false;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() {}));
    _amount.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _amount.dispose();
    _for.dispose();
    super.dispose();
  }

  void _done() {
    final it = widget.item;
    if (it != null) {
      it
        ..name = _name.text.trim()
        ..amount.text = _amount.text
        ..forWhom = _for.text.trim()
        ..optional = _optional;
      Navigator.of(context).pop(it);
      return;
    }
    Navigator.of(context).pop(
      _ItemRow({'name': _name.text.trim(), 'amount_kobo': nairaKobo(_amount.text) ?? 0, 'kind': _optional ? 'optional' : 'required', 'pass_through_for': _for.text.trim()}),
    );
  }

  @override
  Widget build(BuildContext context) {
    final fresh = widget.item == null;
    return TkFormSheet(
      fit: true,
      title: fresh ? 'Add an item' : widget.item!.name,
      crumb: 'Fees for ${widget.of}',
      action: fresh ? 'Add it' : 'Done',
      onAction: _name.text.trim().isEmpty || (nairaKobo(_amount.text) ?? 0) <= 0 ? null : _done,
      secondUnder: true,
      second: fresh ? 'Cancel' : 'Remove this item',
      secondDanger: !fresh,
      onSecond: () => Navigator.of(context).pop(fresh ? null : 'remove'),
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Item', child: TkTextBox(controller: _name, max: 80)),
            TkKitField(label: 'Amount', child: TkTextBox(controller: _amount, money: true, prefix: '₦', hint: '0', figure: 31)),
            TkKitField(
              label: 'Who pays it',
              field: false,
              child: TkChoiceChips<bool>(label: 'Who pays it', chips: const [(false, 'Every student'), (true, 'Optional')], on: _optional, onPick: (v) => setState(() => _optional = v)),
            ),
            TkKitField(label: 'Collected for (optional)', hint: 'WAEC, the PTA: kept apart from the school’s own income.', child: TkTextBox(controller: _for, max: 60)),
          ],
        ),
      ],
    );
  }
}

// --- Invoicing the term ---

/// What sending [n] term invoices does, said before the press.
String sendsWords(int n) => n == 1 ? 'The student’s family gets a message with their fees page. It cannot be taken back.' : 'The families of these $n students each get a message with their fees page. It cannot be taken back.';

/// What invoicing the term did, in a sentence.
String invoicedWords(Map<String, dynamic> r) {
  final made = kobo(r['created']);
  final sent = kobo(r['sent']);
  final asked = kobo(r['requested']);
  final nobody = r['unreached'] is List ? [for (final x in r['unreached'] as List) str(x)] : const <String>[];
  return [
    if (made > 0 || (sent == 0 && asked == 0)) '$made invoiced${sent > 0 ? ', $sent sent' : ''}' else if (sent > 0) '$sent ${sent == 1 ? 'draft' : 'drafts'} sent',
    if (kobo(r['failed']) > 0) '${kobo(r['failed'])} not sent',
    if (asked > 0) '$asked sent to a second person to approve',
    if (nobody.isNotEmpty) 'nobody could be reached for ${nobody.join(', ')}',
  ].join('; ');
}

class InvoiceTermSheet extends StatefulWidget {
  const InvoiceTermSheet({super.key, required this.auth, required this.term, required this.termName});
  final Auth auth;
  final Map<String, dynamic> term;
  final String termName;

  @override
  State<InvoiceTermSheet> createState() => _InvoiceTermSheetState();
}

class _InvoiceTermSheetState extends State<InvoiceTermSheet> with TkSending {
  Map<String, dynamic>? _plan;
  bool _send = true;
  bool _checking = false;

  /// Students left out who are ticked to be invoiced all the same.
  Set<String> _anyway = const {};

  String get _path => '$schoolApi/terms/${str(widget.term['id'])}/invoice';

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check([Set<String> ticked = const {}]) async {
    if (_checking) return;
    _checking = true;
    try {
      final r = mapOf(await widget.auth.transport.send('POST', _path, body: {if (ticked.isNotEmpty) 'anyway': ticked.toList()}));
      if (mounted) setState(() => (_plan = mapOf(r?['plan']), _anyway = ticked, error = null));
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    }
    _checking = false;
  }

  Future<void> _confirm(Map<String, dynamic> how) => sending(() async {
    final r = mapOf(await widget.auth.transport.send('POST', _path, body: {'confirm': str(_plan!['hash']), if (_anyway.isNotEmpty) 'anyway': _anyway.toList(), ...how}));
    return invoicedWords(r ?? const {});
  });

  /// Left out unless ticked: a discount that waits, or an invoice voided.
  Widget _ticks(String title, List<Map<String, dynamic>> list, String Function(Map<String, dynamic>) why) => TkSection(
    title: title,
    inset: 12,
    children: [
      for (final x in list)
        TkListRow(
          leading: const SizedBox.shrink(),
          title: nameOr(x),
          titleLines: 2,
          sub: why(x),
          subLines: 4,
          semanticsLabel: '${nameOr(x)}. ${why(x)}${x['anyway'] == true ? ' Ticked.' : ''}',
          chevron: false,
          trailing: TkRoundTick(x['anyway'] == true),
          onTap: busy ? null : () => _check(x['anyway'] == true ? ({..._anyway}..remove(str(x['id']))) : {..._anyway, str(x['id'])}),
        ),
    ],
  );

  @override
  Widget build(BuildContext context) {
    final p = _plan;
    final n = kobo(p?['to_invoice']);
    final held = maps(p?['needs_approval']).length;
    final drafts = kobo(p?['drafts']);
    final waits = maps(p?['discount_waits']);
    final voided = maps(p?['voided']);
    const waiting = [
      ('no_contact', 'No guardian to send to'),
      ('needs_approval', 'Their discount needs a second person'),
      ('no_fees', 'Their class has no fees yet'),
      ('nothing_to_pay', 'Nothing to pay'),
    ];
    return TkFormSheet(
      title: 'Invoice the term',
      crumb: widget.termName,
      wrong: error,
      action: busy ? 'Invoicing…' : (p == null ? 'Invoice the term' : n == 0 ? (held > 0 ? 'Ask a second person about $held' : (drafts > 0 ? 'Send the ${drafts == 1 ? 'draft' : '$drafts drafts'}' : 'Nothing to invoice')) : (_send ? 'Invoice and send $n' : 'Invoice $n as drafts')),
      actionIcon: (n > 0 ? _send : held == 0 && drafts > 0) && !busy ? 'b-send' : null,
      onAction: busy || p == null || (n == 0 && held == 0 && drafts == 0) ? null : () => _confirm(n == 0 && held == 0 ? const {'drafts': true} : {'send': n > 0 && _send}),
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        if (p == null && error == null) const TkLoading(rows: 3, label: 'Working out what invoicing will do…'),
        if (p != null) ...[
          TkPageFigure(
            label: 'To invoice',
            end: '${kobo(p['already_invoiced'])} already invoiced',
            figure: '$n',
            after: 'of ${kobo(p['enrolled'])} students',
            line: [
              '${naira(kobo(p['total_kobo']))} in all',
              if (kobo(p['pass_through_kobo']) > 0) '${naira(kobo(p['pass_through_kobo']))} of it collected for others',
            ].join(' · '),
          ),
          if (n == 0 && held == 0 && drafts > 0) TkSheetWords(sendsWords(drafts)),
          if (n > 0)
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  TkChoiceChips<bool>(label: 'Then', chips: const [(true, 'Send now'), (false, 'Keep as drafts')], on: _send, onPick: (v) => setState(() => _send = v)),
                  const SizedBox(height: 10),
                  _Quiet(_send ? sendsWords(n) : 'Nobody is told until you send them.'),
                  if (drafts > 0) _Quiet(drafts == 1 ? 'The term’s other draft stays a draft.' : 'The term’s $drafts other drafts stay drafts.'),
                ],
              ),
            ),
          if (maps(p['classes']).isNotEmpty)
            TkSection(
              inset: 12,
              children: [
                for (final c in maps(p['classes'])) TkListRow(leading: const SizedBox.shrink(), title: str(c['class']), sub: '${kobo(c['students'])} ${kobo(c['students']) == 1 ? 'student' : 'students'}', amountKobo: kobo(c['total_kobo'])),
              ],
            ),
          if (waiting.any((w) => maps(p[w.$1]).isNotEmpty))
            TkSection(
              title: 'Not in this',
              inset: 12,
              children: [
                for (final (k, w) in waiting)
                  if (maps(p[k]).isNotEmpty)
                    TkListRow(
                      leading: const SizedBox.shrink(),
                      title: w,
                      titleLines: 2,
                      sub: [...maps(p[k]).take(3).map(nameOr), if (maps(p[k]).length > 3) 'and ${maps(p[k]).length - 3} more'].join(', '),
                      subLines: 3,
                      trailing: _Quiet('${maps(p[k]).length}'),
                      // Who they are, each opening their page.
                      onTap: () async {
                        final id = await pickOneOf(context, open: true, title: w, choices: [for (final x in maps(p[k])) (str(x['id']), nameOr(x), str(x['class']))]);
                        if (id != null && context.mounted) await pushSchool<void>(context, StudentPage(auth: widget.auth, id: id));
                      },
                    ),
              ],
            ),
          if (waits.isNotEmpty)
            _ticks('A discount waits', waits, (x) => x['anyway'] == true ? 'Invoiced now for ${naira(kobo(x['total_kobo']))}, without the discount: an invoice sent does not change.' : 'Left out until it is approved. Tick to invoice ${naira(kobo(x['total_kobo']))} now, without it: an invoice sent does not change.'),
          if (voided.isNotEmpty)
            _ticks('Their invoice was voided', voided, (x) => '${x['anyway'] == true ? '' : 'Left out: '}${str(x['void_invoice'])} was voided${kobo(x['void_paid_kobo']) > 0 ? '; ${naira(kobo(x['void_paid_kobo']))} had been paid on it and stays there' : ''}. ${x['anyway'] == true ? 'Invoiced' : 'Tick to invoice'} ${naira(kobo(x['total_kobo']))} again.'),
        ],
      ],
    );
  }
}

/// The term's invoices: who has been billed and what is still due.
class TermInvoicesPage extends StatelessWidget {
  const TermInvoicesPage({super.key, required this.auth, required this.term});
  final Auth auth;
  final Map<String, dynamic> term;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _TermInvoicesPageOpen(this));
}

class _TermInvoicesPageOpen extends StatefulWidget {
  const _TermInvoicesPageOpen(this.page);
  final TermInvoicesPage page;

  @override
  State<_TermInvoicesPageOpen> createState() => _TermInvoicesPageState();
}

class _TermInvoicesPageState extends State<_TermInvoicesPageOpen> {
  TermInvoicesPage get _page => widget.page;
  List<Map<String, dynamic>>? _rows;

  /// All of them, whatever is chosen below: the green's figures.
  List<Map<String, dynamic>>? _all;
  String _status = '';
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<List<Map<String, dynamic>>> _read(String status) async => maps(
    mapOf(await _page.auth.transport.send('GET', '$schoolApi/terms/${str(_page.term['id'])}/invoices', query: {if (status.isNotEmpty) 'status': status, if (_page.auth.mayReveal) 'reveal': 'true'}))?['invoices'],
  );

  Future<void> _load() async {
    final asked = _status;
    try {
      final rows = await _read(asked);
      if (!mounted) return;
      setState(() {
        // All of them are the green's, though a filter was chosen meanwhile.
        if (asked.isEmpty) _all = rows;
        if (asked == _status) {
          _rows = rows;
          _error = null;
        }
      });
    } on Object catch (e) {
      if (mounted && asked == _status) setState(() => _error = errorWords(e));
    }
    if (mounted && _status.isNotEmpty && _all == null) await _whole();
  }

  /// The green's figures on their own, while the list is filtered.
  Future<void> _whole() async {
    try {
      final all = await _read('');
      if (mounted) setState(() => _all = all);
    } on Object {
      // The figures stay as they were; the list says what went wrong.
    }
  }

  Future<void> _refresh() => Future.wait([_load(), if (_status.isNotEmpty && _all != null) _whole()]);

  /// The green: what the term billed, how much of it is in.
  Widget _green() {
    // A void one bills nothing: its due is nothing too, which is not paid.
    final all = _all?.where((r) => str(r['status']) != 'void').toList();
    int sum(Iterable<Map<String, dynamic>> x, String k) => x.fold(0, (n, r) => n + kobo(r[k]));
    final name = str(_page.term['name']);
    if (all == null) return TkMoneyTop(label: 'Billed for $name', kobo: null);
    final billed = sum(all, 'total_kobo');
    final paid = sum(all, 'paid_kobo');
    final due = sum(all, 'due_kobo');
    final late = sum(all.where((r) => str(r['status']) == 'overdue'), 'due_kobo');
    return TkMoneyTop(
      label: 'Billed for $name',
      end: '${all.length} ${all.length == 1 ? 'invoice' : 'invoices'}',
      kobo: billed,
      sub: str(_page.term['fees_due_on']).isEmpty ? '' : 'Fees due ${dayWords(str(_page.term['fees_due_on']), weekday: false)}',
      children: [
        TkMoneyShares([
          (color: tkLookOpenPine.teal, words: 'Paid', kobo: paid, amount: naira(paid)),
          (color: tkLookOpenPine.limeInk, words: 'Still due', kobo: due - late, amount: naira(due - late)),
          if (late > 0) (color: TkPine.late, words: 'Overdue', kobo: late, amount: naira(late)),
        ], whole: true),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final rows = _rows;
    return TkPageScreen(
      title: 'Invoices',
      backLabel: 'Back to Classes and terms',
      onRefresh: _refresh,
      hero: _all == null && _error != null ? null : _green(),
      children: [
        TkWide(
          child: TkChips<String>(
            label: 'Status',
            chips: const [('', 'All'), ('draft', 'Draft'), ('sent', 'Sent'), ('part_paid', 'Part-paid'), ('overdue', 'Overdue'), ('paid', 'Paid')],
            on: _status,
            onPick: (v) {
              setState(() => (_status = v, _rows = null));
              _load();
            },
          ),
        ),
        if (_error != null) TkErrorBox(_error!),
        if (rows == null && _error == null) const TkLoading(rows: 4, label: 'Loading invoices…'),
        if (rows != null)
          TkSection(
            empty: 'No invoices here.',
            children: [
              for (final r in rows)
                TkListRow(
                  title: nameOr(r),
                  sub: '${str(r['number'])} · ${str(r['class'])}',
                  amountKobo: kobo(r['due_kobo']) > 0 ? kobo(r['due_kobo']) : kobo(r['total_kobo']),
                  amountSub: str(r['status']) == 'paid' ? 'Paid' : null,
                  amountSubColor: TkLook.of(context).accent,
                  status: str(r['status']) == 'paid' ? null : {'draft': 'Draft', 'sent': 'Sent', 'part_paid': 'Part-paid', 'overdue': 'Overdue', 'void': 'Void'}[str(r['status'])] ?? str(r['status']),
                  statusTone: str(r['status']) == 'overdue' ? CardTone.danger : (str(r['status']) == 'part_paid' ? CardTone.warn : CardTone.plain),
                  onTap: () => pushSchool<void>(context, StudentPage(auth: _page.auth, id: str(r['student_id']))),
                ),
            ],
          ),
      ],
    );
  }
}

// --- Import students ---

class ImportStudentsPage extends StatefulWidget {
  const ImportStudentsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<ImportStudentsPage> createState() => _ImportStudentsPageState();
}

class _ImportStudentsPageState extends State<ImportStudentsPage> with TkSending {
  String? _name;
  String? _csv;
  Map<String, dynamic>? _plan;
  Map<String, dynamic>? _refused;
  bool _busy = false;
  String? _error;

  Future<void> _pick() async {
    final f = await pickStatement();
    if (f == null) return;
    setState(() => (_name = f.name, _csv = utf8.decode(f.bytes, allowMalformed: true), _plan = null, _refused = null, _error = null, error = null, _busy = true));
    try {
      final r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/students/import', body: {'csv': _csv}));
      if (mounted) setState(() => (_plan = r, _busy = false));
    } on ApiError catch (e) {
      if (mounted) setState(() => (_refused = e.body, _error = e.message, _busy = false));
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  Future<void> _save() => sending(() async {
    final r = mapOf(await widget.auth.transport.send('POST', '$schoolApi/students/import', body: {'csv': _csv, 'confirm': str(_plan!['hash'])}));
    return '${kobo(r?['added'])} added, ${kobo(r?['updated'])} updated';
  });

  @override
  Widget build(BuildContext context) {
    final p = _plan;
    final problems = maps(_refused?['problems']);
    final wrong = kobo(_refused?['total']) > problems.length ? kobo(_refused?['total']) : problems.length;
    final families = maps(p?['families']);
    final n = kobo(p?['added']) + kobo(p?['updated']);
    final held = _busy || busy;
    return TkFormSheet(
      title: 'Import students',
      wrong: error ?? _error,
      action: busy ? 'Saving…' : (p == null ? 'Save students' : 'Save $n students'),
      onAction: held || p == null || n == 0 ? null : _save,
      secondUnder: true,
      second: 'Not now',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSection(
          inset: 56,
          children: [
            TkListRow(
              title: _name ?? 'Choose the CSV file',
              titleLines: 2,
              sub: _busy ? 'Checking…' : (p != null ? '${maps(p['students']).length} lines · checked' : (_name == null ? 'From a spreadsheet' : 'Not saved')),
              icon: 'b-file',
              semanticsLabel: _name == null ? 'Choose the CSV file' : 'Choose another file; $_name chosen',
              trailing: TkInWords(label: _name == null ? 'Choose' : 'Change', size: 15, onTap: held ? null : _pick),
              onTap: held ? null : _pick,
            ),
          ],
        ),
        const TkSheetWords(
          'Name, admission number, class, guardian’s name and phone; email, relationship and date of birth if you have them. A student with two guardians is two lines. A file with any bad line adds nothing.',
        ),
        if (p != null)
          TkFigureLine([
            (words: 'To add', figure: '${kobo(p['added'])}', line: ''),
            (words: 'To update', figure: '${kobo(p['updated'])}', line: ''),
            (words: 'Families', figure: '${families.length}', line: ''),
          ]),
        if (problems.isNotEmpty)
          TkSection(
            title: 'What to fix',
            countWords: '$wrong',
            inset: 12,
            children: [
              for (final pr in problems.take(30)) TkListRow(leading: const SizedBox.shrink(), title: 'Line ${kobo(pr['row'])}', sub: str(pr['why']), subLines: 4),
              if (wrong > 30) TkListRow(leading: const SizedBox.shrink(), title: 'And ${wrong - 30} more'),
            ],
          ),
        if (families.isNotEmpty)
          TkSection(
            title: 'Families, by the guardian’s phone',
            children: [
              for (final f in families.take(20))
                TkListRow(
                  title: maps(f['guardians']).map((g) => str(g['name'])).join(', '),
                  titleLines: 2,
                  sub: (f['students'] as List? ?? const []).join(', '),
                  subLines: 3,
                  letters: maps(f['guardians']).map((g) => str(g['name'])).firstOrNull,
                  trailing: _Quiet(f['existing'] == true ? 'Already here' : 'New family'),
                ),
              if (families.length > 20) TkListRow(leading: const SizedBox.shrink(), title: 'And ${families.length - 20} more'),
            ],
          ),
      ],
    );
  }
}

// --- Account numbers ---

class AccountNumbersPage extends StatelessWidget {
  const AccountNumbersPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _AccountNumbersPageOpen(this));
}

class _AccountNumbersPageOpen extends StatefulWidget {
  const _AccountNumbersPageOpen(this.page);
  final AccountNumbersPage page;

  @override
  State<_AccountNumbersPageOpen> createState() => _AccountNumbersPageState();
}

class _AccountNumbersPageState extends State<_AccountNumbersPageOpen> {
  AccountNumbersPage get _page => widget.page;
  Map<String, dynamic>? _plan;
  Map<String, dynamic>? _job;
  Timer? _poll;
  bool _busy = false;
  bool _read = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _check();
  }

  @override
  void dispose() {
    _poll?.cancel();
    super.dispose();
  }

  Future<void> _check() async {
    try {
      // Who gets one is worked out for who may issue; anyone else sees how
      // the last issuing went.
      final r = _page.auth.schoolManage ? mapOf(await _page.auth.transport.send('POST', '$schoolApi/accounts/issue', body: const {})) : null;
      final jobs = maps(mapOf(await _page.auth.transport.send('GET', '$schoolApi/accounts/jobs'))?['jobs']);
      if (!mounted) return;
      setState(() => (_plan = mapOf(r?['plan']), _job = jobs.firstOrNull, _read = true, _error = null));
      if (str(_job?['status']) == 'running') _follow();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  void _follow() {
    _poll?.cancel();
    var asking = false;
    _poll = Timer.periodic(const Duration(seconds: 2), (_) async {
      if (asking) return;
      asking = true;
      try {
        final j = mapOf(await _page.auth.transport.send('GET', '$schoolApi/accounts/jobs/${str(_job?['id'])}'));
        final job = mapOf(j?['job']) ?? j;
        if (!mounted) return;
        setState(() => _job = job);
        if (str(job?['status']) != 'running') {
          _poll?.cancel();
          await _check();
        }
      } on Object catch (e) {
        // A weak connection is asked again; a job they may not see is not.
        if (e is ApiError && const {401, 403, 404}.contains(e.status)) _poll?.cancel();
      } finally {
        asking = false;
      }
    });
  }

  Future<void> _issue() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = mapOf(await _page.auth.transport.send('POST', '$schoolApi/accounts/issue', body: {'confirm': str(_plan!['hash'])}));
      if (!mounted) return;
      setState(() => (_job = mapOf(r?['job']) ?? r, _busy = false));
      _follow();
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _plan;
    final issuer = mapOf(p?['issuer']);
    final active = kobo(p?['active']);
    final issued = kobo(p?['already_issued']);
    final cannot = maps(p?['cannot']);
    final job = _job;
    final running = str(job?['status']) == 'running';
    return TkPageScreen(
      title: 'Account numbers',
      backLabel: 'Back to School',
      onRefresh: _check,
      foot: _page.auth.schoolManage && kobo(p?['to_issue']) > 0 && !running
          ? TkCta(label: _busy ? 'Issuing…' : 'Issue ${kobo(p?['to_issue'])} account numbers', onTap: _busy ? null : _issue)
          : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (p == null && !_read && _error == null) const TkLoading(rows: 3, label: 'Checking who gets one…'),
        if (p == null && _read) ...[
          if (job != null)
            TkSection(
              title: running ? 'Being issued now' : 'The last time numbers were issued',
              inset: 56,
              children: [
                TkListRow(title: 'Issued', icon: 'b-hash', amount: '${kobo(job['issued'])} of ${kobo(job['total'])}'),
                if (kobo(job['failed']) > 0) TkListRow(title: 'Not issued', icon: 'b-alert', amount: '${kobo(job['failed'])}'),
                if (kobo(job['pending']) > 0) TkListRow(title: 'Waiting on the bank', icon: 'b-clock', amount: '${kobo(job['pending'])}'),
              ],
            ),
          TkQuiet('${job == null ? 'No numbers have been issued to the whole school at once yet. ' : ''}Each student’s number is on their page. The bursar or an owner issues new ones.'),
        ],
        if (p != null) ...[
          TkPageFigure(
            semanticsLabel: '$issued of $active issued',
            label: 'Issued',
            end: str(issuer?['connection']).isEmpty ? '' : 'by ${str(issuer?['connection'])}',
            figure: '$issued',
            after: 'of $active',
            line: 'Each student has one of their own: what is paid into it is on their fees at once.',
            level: active == 0 ? 0 : issued / active,
            levelSaid: 'Issued of all',
          ),
          if (running && job != null)
            TkCallout(
              leading: TkIcon('b-clock', size: 26, stroke: 1.7, color: TkLook.of(context).accent),
              title: 'Issuing now: ${kobo(job['issued'])} of ${kobo(job['total'])}',
              sub: '${kobo(job['failed'])} not issued · ${kobo(job['pending'])} waiting on the bank',
              color: TkLook.of(context).accent,
            ),
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'To issue now', icon: 'b-hash', amount: '${kobo(p['to_issue'])}'),
              TkListRow(title: 'Waiting on the bank', icon: 'b-clock', amount: '${maps(p['waiting']).length}'),
              TkListRow(title: 'Cannot yet', icon: 'b-alert', amount: '${cannot.length}'),
            ],
          ),
          if (cannot.isNotEmpty)
            TkSection(
              title: 'Cannot yet',
              children: [
                for (final c in cannot.take(30))
                  TkListRow(
                    title: str(c['admission_number']),
                    sub: bankWords(str(c['reason'])),
                    subLines: 4,
                    letters: str(c['admission_number']),
                    trailing: const TkGoes(),
                    onTap: () => pushSchool<void>(context, StudentPage(auth: _page.auth, id: str(c['student_id']))).then((_) => _check()),
                  ),
                if (cannot.length > 30) TkListRow(leading: const SizedBox.shrink(), title: 'And ${cannot.length - 30} more'),
              ],
            ),
          if (str(issuer?['requirement']).isNotEmpty) TkQuiet(str(issuer?['requirement'])),
          if (str(issuer?['fee']).isNotEmpty) TkQuiet('The bank charges per payment, not per account: ${str(issuer?['fee'])}.'),
        ],
      ],
    );
  }
}

// --- Promotion ---

class PromotionPage extends StatelessWidget {
  const PromotionPage({super.key, required this.auth, required this.session});
  final Auth auth;
  final Map<String, dynamic> session;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _PromotionPageOpen(this));
}

class _PromotionPageOpen extends StatefulWidget {
  const _PromotionPageOpen(this.page);
  final PromotionPage page;

  @override
  State<_PromotionPageOpen> createState() => _PromotionPageState();
}

class _PromotionPageState extends State<_PromotionPageOpen> {
  PromotionPage get _page => widget.page;
  Map<String, dynamic>? _p;
  final _exceptions = <String, String>{};
  bool _busy = false;
  String? _error;

  String get _path => '$schoolApi/sessions/${str(_page.session['id'])}/promotion';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await _page.auth.transport.send('GET', '$_path${_page.auth.reveal()}'));
      if (mounted) setState(() => (_p = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// How many move up, repeat, leave and graduate, with what was chosen.
  Map<String, int> get _counts {
    final n = <String, int>{};
    for (final s in maps(_p?['students'])) {
      var a = _exceptions[str(s['id'])] ?? str(s['action']);
      // Moving up from the last class is graduating.
      if (a == 'promote' && str(s['next']).isEmpty) a = 'graduate';
      n[a] = (n[a] ?? 0) + 1;
    }
    return n;
  }

  Future<void> _promote() async {
    final ok = await askSure(context, title: 'Promote ${str(_page.session['label'])} now?', body: '${promotionWords(_counts)}. It happens once and cannot be undone.', ok: 'Promote', cancel: 'Not now', icon: 'b-school');
    if (!ok) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = mapOf(await _page.auth.transport.send('POST', _path, body: {'exceptions': _exceptions}));
      if (!mounted) return;
      setState(() => (_p = r, _busy = false));
      said(context, '${str(_page.session['label'])} is promoted');
      // Read again, for the names of who moved.
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _p;
    final done = p?['done'] == true;
    final label = str(_page.session['label']);
    final notYet = done ? '' : str(p?['not_yet']);
    String moved(Map<String, dynamic> s) => switch (str(s['action'])) { 'repeat' => 'Repeats', 'leave' => 'Left', 'graduate' => 'Graduated', _ => 'To ${str(s['next'])}' };
    String action(Map<String, dynamic> s) => _exceptions[str(s['id'])] ?? str(s['action']);
    String words(String a) => switch (a) { 'repeat' => 'Repeat', 'leave' => 'Leave', 'graduate' => 'Graduate', _ => 'Move up' };
    final students = maps(p?['students']);
    Future<void> change(Map<String, dynamic> s) async {
      final v = await pickOneOf(
        context,
        open: true,
        title: nameOr(s),
        value: action(s),
        subLines: 2,
        choices: [
          ('promote', 'Move up', str(s['next']).isEmpty ? '' : 'To ${str(s['next'])}'),
          ('repeat', 'Repeat', 'Stays in ${str(s['class'])}'),
          ('leave', 'Leave', 'Withdrawn from the school'),
          ('graduate', 'Graduate', ''),
        ],
      );
      if (v != null && mounted) setState(() => _exceptions[str(s['id'])] = v);
    }

    return TkPageScreen(
      title: 'Promotion',
      backLabel: 'Back to Classes and terms',
      foot: p != null && !done && notYet.isEmpty && _page.auth.schoolManage ? TkCta(label: _busy ? 'Promoting…' : 'Promote $label…', onTap: _busy ? null : _promote) : null,
      children: [
        // As drawn: what promotion does, under the title.
        TkSheetWords('At the end of ${label.isEmpty ? 'a school year' : label} every class moves up once. Choose who repeats, leaves or graduates first; it happens once and cannot be undone.'),
        if (_error != null) TkErrorBox(_error!),
        if (p == null && _error == null) const TkLoading(rows: 4, label: 'Loading classes…'),
        if (p != null) ...[
          if (done) TkSaid(['Promoted ${dayWords(str(p['promoted_at']))}']),
          if (notYet.isNotEmpty) TkQuiet('${notYet[0].toUpperCase()}${notYet.substring(1)}.'),
          if (!done && notYet.isEmpty) TkQuiet('${promotionWords(_counts)}.'),
          if (done)
            TkSection(
              title: 'Who moved',
              empty: 'The list was not kept for this one.',
              children: [
                for (final s in students)
                  TkListRow(
                    title: nameOr(s),
                    sub: studentLine(s),
                    trailing: _Quiet(moved(s)),
                    onTap: () => pushSchool<void>(context, StudentPage(auth: _page.auth, id: str(s['id']))),
                  ),
              ],
            ),
          // Each class and where it goes, an arrow between.
          TkSection(
            inset: 12,
            children: [
              for (final c in maps(p['classes']))
                () {
                  final to = str(c['next']).isEmpty ? 'Graduate' : str(c['next']);
                  final n = '${kobo(c['students'])} ${kobo(c['students']) == 1 ? 'student' : 'students'}';
                  return Semantics(label: '${str(c['class'])} to $to, $n', excludeSemantics: true, child: TkListRow(leading: const SizedBox.shrink(), title: '${str(c['class'])}  →  $to', titleLines: 2, trailing: _Quiet(n)));
                }(),
            ],
          ),
          if (!done)
            TkSection(
              title: 'Exceptions',
              countWords: () {
                final n = students.where((s) => action(s) == 'repeat' || action(s) == 'leave').length;
                return n == 0 ? null : '$n';
              }(),
              children: [
                for (final s in students)
                  TkListRow(
                    title: nameOr(s),
                    sub: studentLine(s),
                    semanticsLabel: '${nameOr(s)}: ${words(action(s))}; change',
                    trailing: TkInWords(label: words(action(s)), caret: true, size: 15, onTap: () => change(s)),
                    onTap: () => change(s),
                  ),
              ],
            ),
        ],
      ],
    );
  }
}

// --- School settings ---

class SchoolSettingsPage extends StatelessWidget {
  const SchoolSettingsPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SchoolSettingsPageOpen(this));
}

class _SchoolSettingsPageOpen extends StatefulWidget {
  const _SchoolSettingsPageOpen(this.page);
  final SchoolSettingsPage page;

  @override
  State<_SchoolSettingsPageOpen> createState() => _SchoolSettingsPageState();
}

class _SchoolSettingsPageState extends State<_SchoolSettingsPageOpen> {
  SchoolSettingsPage get _page => widget.page;
  Map<String, dynamic>? _s;
  String? _error;

  Auth get _auth => _page.auth;
  bool get _owner => (_auth.me?.roles as List?)?.contains('owner') ?? false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = mapOf(await _auth.transport.send('GET', '/v1/settings/schools'));
      if (mounted) setState(() => (_s = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _put(Map<String, Object?> change, String done) async {
    try {
      final r = mapOf(await _auth.transport.send('PUT', '/v1/settings/schools', body: {'enabled': _s?['enabled'] ?? true, ...change}));
      if (!mounted) return;
      setState(() => _s = r ?? _s);
      said(context, done);
      if (r == null) await _load();
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  /// Off, asked first with what stops (web Areas.tsx, TurnOff); the
  /// workflows that use it are named, and asked about again.
  Future<void> _off({List<String>? used}) async {
    final ok = await askSure(
      context,
      title: used == null ? 'Turn off Schools?' : 'Turn off Schools anyway?',
      icon: 'b-school',
      body: used == null
          ? 'The school’s pages go for everyone in the business. The daily close stops, no more fee reminders go to families, and the gate page stops working. Nothing is deleted. Turn it on again on the web.'
          : 'These workflows of yours use it, and will stop at that step: ${used.join(', ')}.',
      ok: used == null ? 'Turn off' : 'Turn off anyway',
      cancel: 'Keep it on',
      danger: true,
    );
    if (!ok || !mounted) return;
    try {
      await _auth.transport.send('PUT', '/v1/settings/areas', body: {'areas': {'schools': false}, 'confirm': used != null});
      if (!mounted) return;
      said(context, 'Schools is off');
      await _load();
    } on ApiError catch (e) {
      final hit = maps(e.body['affected']);
      if (!mounted) return;
      if (e.status == 409 && hit.isNotEmpty && used == null) {
        await _off(used: [for (final u in hit) '${str(u['workflow'])} (${str(u['step'])})']);
      } else {
        said(context, e.words, error: true);
      }
    } on Object catch (e) {
      if (mounted) said(context, errorWords(e), error: true);
    }
  }

  /// An amount or a number of days, changed on its sheet; [clearable]: empty
  /// is an answer too.
  Future<void> _number(String title, String crumb, String hint, String key, {bool money = true, bool clearable = false, int min = 0, int? max, String empty = ''}) async {
    final now = _s?[key];
    final v = await showTkOpenSheet<String>(
      context,
      (_) => _NumberSheet(title: title, crumb: crumb, hint: hint, value: now == null ? '' : (money ? nairaText(kobo(now) * 100) : '${kobo(now)}'), money: money, empty: empty, clearable: clearable, min: min, max: max),
    );
    if (v == null) return;
    await _put({key: v.isEmpty ? null : int.parse(v)}, 'Saved');
  }

  @override
  Widget build(BuildContext context) {
    final s = _s;
    final owner = _owner;
    final cash = s?['cash_threshold_naira'];
    final issuing = mapOf(s?['issuing']);
    final wording = mapOf(s?['reminder_wording']) ?? const {};
    final usual = mapOf(s?['reminder_defaults']) ?? const {};
    String days(Object? n) => '${kobo(n)} ${kobo(n) == 1 ? 'day' : 'days'}';
    return TkPageScreen(
      title: 'School settings',
      backLabel: 'Back to School',
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(rows: 4, label: 'Loading settings…'),
        if (s != null) ...[
          TkSection(
            children: [
              TkListRow(
                leading: const SizedBox.shrink(),
                title: 'Schools',
                sub: s['enabled'] == true ? 'Students, fees, clearance, the gate' : 'Off',
                chevron: false,
                trailing: TkSwitch(label: 'Schools', on: s['enabled'] == true, onChanged: owner ? (v) => v ? _put({'enabled': true}, 'Schools is on') : _off() : null),
              ),
            ],
          ),
          TkSection(
            title: 'A second person',
            inset: 56,
            children: [
              TkListRow(
                title: 'Cash at or above',
                icon: 'b-cash',
                amount: cash == null ? 'Never needed' : naira(kobo(cash) * 100),
                onTap: owner
                    ? () => _number('Cash at or above', 'A second person', 'Cash posted at or above this waits for a second person before it counts.', 'cash_threshold_naira', clearable: true, empty: 'Leave it empty and no cash waits.')
                    : null,
              ),
              TkListRow(
                title: 'Discounts at or above',
                icon: 'b-tag',
                amount: kobo(s['discount_threshold_naira']) == 0 ? 'Never needed' : naira(kobo(s['discount_threshold_naira']) * 100),
                onTap: owner ? () => _number('Discounts at or above', 'A second person', 'A discount at or above this waits for a second person. ₦0, and no discount waits.', 'discount_threshold_naira') : null,
              ),
            ],
          ),
          TkSection(
            title: 'Families',
            inset: 56,
            children: [
              TkListRow(
                title: 'Their page link lasts',
                icon: 'b-link',
                amount: days(s['family_link_days']),
                onTap: owner ? () => _number('Their page link lasts', 'Families', 'The link a family is sent to their own page. 1 to 30 days.', 'family_link_days', money: false, min: 1, max: 30) : null,
              ),
              TkListRow(
                title: 'Siblings share credit',
                sub: 'What one overpays pays another',
                icon: 'b-family',
                chevron: false,
                trailing: TkSwitch(
                  label: 'Siblings share credit',
                  on: issuing?['siblings_share_credit'] == true,
                  onChanged: owner && issuing != null ? (v) => _put({'issuing': {...issuing, 'siblings_share_credit': v}}, 'Saved') : null,
                ),
              ),
              TkListRow(
                title: 'Grace on a plan’s instalment',
                titleLines: 2,
                icon: 'b-clock',
                amount: days(s['plan_grace_days']),
                onTap: owner ? () => _number('Grace on a plan’s instalment', 'Families', 'How long after its day before an instalment is behind. 0 to 60 days.', 'plan_grace_days', money: false, max: 60) : null,
              ),
            ],
          ),
          TkSection(
            title: 'Reminders',
            inset: 56,
            children: [
              for (final r in rungs)
                () {
                  final own = str(wording['${r.n}']);
                  final now = own.isEmpty ? str(usual['${r.n}']) : own;
                  return TkListRow(
                    title: '${r.n} ${r.name}',
                    sub: now.isEmpty ? '' : '“$now”',
                    subFade: true,
                    icon: 'b-bell',
                    trailing: _Quiet(own.isEmpty ? 'Default' : 'Yours'),
                    onTap: owner
                        ? () async {
                            final v = await showTkOpenSheet<String>(context, (_) => _WordingSheet(rung: r.n, value: now, own: own.isNotEmpty));
                            if (v != null) await _put({'reminder_wording': {...wording, '${r.n}': v}}, 'Saved');
                          }
                        : null,
                  );
                }(),
            ],
          ),
          TkSection(
            title: 'Account numbers',
            inset: 56,
            children: [
              TkListRow(
                title: 'Issued by',
                icon: 'b-bank',
                trailing: _Quiet(str(issuing?['connection']).isEmpty ? 'Not set' : str(issuing?['connection'])),
                onTap: () => pushSchool<void>(context, AccountNumbersPage(auth: _auth)),
              ),
            ],
          ),
          TkQuiet('The school’s wallet is set up once, on the web: the director’s BVN and the business’s details.${owner ? '' : ' Only an owner changes these.'}'),
        ],
      ],
    );
  }
}

/// An amount in naira or a number of days; answers its digits, '' for none.
class _NumberSheet extends StatefulWidget {
  const _NumberSheet({required this.title, required this.crumb, required this.hint, required this.value, required this.money, required this.clearable, required this.empty, required this.min, this.max});
  final String title, crumb, hint, value, empty;
  final bool money, clearable;
  final int min;
  final int? max;

  @override
  State<_NumberSheet> createState() => _NumberSheetState();
}

class _NumberSheetState extends State<_NumberSheet> {
  late final _c = TextEditingController(text: widget.value)..addListener(() => setState(() {}));

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  /// What is typed, null while it cannot be saved.
  String? get _typed {
    final x = _c.text.trim();
    if (x.isEmpty) return widget.clearable ? '' : null;
    if (!widget.money) {
      final n = int.tryParse(x);
      return n == null || n < widget.min || n > (widget.max ?? n) ? null : '$n';
    }
    // Whole naira: the setting holds no kobo.
    final k = nairaKobo(x);
    return k == null || k % 100 != 0 ? null : '${k ~/ 100}';
  }

  @override
  Widget build(BuildContext context) {
    final v = _typed;
    return TkFormSheet(
      fit: true,
      title: widget.title,
      crumb: widget.crumb,
      action: 'Save',
      onAction: v == null ? null : () => Navigator.of(context).pop(v),
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkSheetWords(widget.hint),
        TkFormGroup(
          children: [
            widget.money
                ? TkKitField(label: 'How much?', hint: widget.empty.isEmpty ? null : widget.empty, child: TkTextBox(controller: _c, money: true, prefix: '₦', hint: '0', figure: 31))
                : TkKitField(label: 'Days', child: TkTextBox(controller: _c, digits: 2)),
          ],
        ),
      ],
    );
  }
}

/// A reminder's words; answers them, '' for the default ones.
class _WordingSheet extends StatefulWidget {
  const _WordingSheet({required this.rung, required this.value, required this.own});
  final int rung;
  final String value;

  /// The school's own words, not the default ones.
  final bool own;

  @override
  State<_WordingSheet> createState() => _WordingSheetState();
}

class _WordingSheetState extends State<_WordingSheet> {
  late final _c = TextEditingController(text: widget.value)..addListener(() => setState(() {}));

  @override
  void dispose() {
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: '${widget.rung} ${rungName(widget.rung)}',
    crumb: 'Reminder wording',
    action: 'Save',
    onAction: _c.text.trim().isEmpty ? null : () => Navigator.of(context).pop(_c.text.trim()),
    secondUnder: true,
    second: widget.own ? 'Use the default words' : 'Cancel',
    onSecond: () => Navigator.of(context).pop(widget.own ? '' : null),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'What it says',
            count: '${_c.text.length} of 600',
            hint: '{child}, {balance}, {due_date}, {account_number} and {link} are filled in for each family.',
            child: TkTextBox(controller: _c, lines: 6, max: 600),
          ),
        ],
      ),
    ],
  );
}

/// The issuer's words for people: "the rail" (the payments rail an account
/// number is issued on) said as "the bank" (the review, 22 December 2026).
String bankWords(String s) => s.replaceAll('the rail', 'the bank').replaceAll('The rail', 'The bank');
