// Settings › Voice (docs/spec/voice.md §19; drawing 11): voice on or off
// for the business, recording at once on or off, how long recordings are
// kept, the big figure that waits for a tap (learnt, or the owner's own),
// and the month's use (shown to those who manage the team, when the server
// gives it). Those who manage the business change them; anyone else sees
// them. What is read or saved shows or hides the bar's microphone at once.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show pickOneOf;
import '../chat/stock_page.dart' show feeKobo;
import '../chat/words.dart' show naira;
import '../kit/filters.dart' show TkPills;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/icon.dart';
import '../kit/look.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import 'voice_customers.dart' show CustomerVoicePage;
import 'voice_list.dart' show VoiceTab, voiceOpenList;
import 'voice_queue.dart' show voiceSettingsSaved;
import 'voice_type.dart' show VoiceTyping;

const voiceSettingsApi = '/v1/voice/settings';

class VoiceSettingsPage extends StatefulWidget {
  const VoiceSettingsPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<VoiceSettingsPage> createState() => _VoiceSettingsPageState();
}

class _VoiceSettingsPageState extends State<VoiceSettingsPage> {
  Map<String, dynamic>? _s;
  String? _error;
  bool _busy = false;

  bool get _manages => widget.auth.can('member.manage');

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final res = await widget.auth.transport.send('GET', voiceSettingsApi);
      if (res is Map) voiceSettingsSaved.add(res.cast<String, dynamic>());
      if (mounted && res is Map) setState(() => (_s = res.cast<String, dynamic>(), _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// Saves [change] (what is left out stays as it is, A4); the page shows
  /// it as saved, and the bar's microphone follows.
  Future<void> _save(Map<String, dynamic> change) async {
    final s = _s;
    if (s == null || _busy) return;
    setState(() => (_busy = true, _s = {...s, ...change}));
    try {
      final res = await widget.auth.transport.send('PUT', voiceSettingsApi, body: change);
      voiceSettingsSaved.add(res is Map ? {...s, ...change, ...res.cast<String, dynamic>()} : {...s, ...change});
    } on Object catch (e) {
      if (mounted) {
        setState(() => _s = s);
        showTkToast(context, errorWords(e), error: true);
      }
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _keep() async {
    final pick = await pickOneOf(
      context,
      title: 'Keep recordings',
      value: '${_s?['keep_days']}',
      note: 'The words stay with the record as long as the record.',
      choices: const [('30', '30 days', ''), ('90', '90 days', 'Most businesses'), ('365', 'A year', '')],
    );
    if (pick != null) await _save({'keep_days': int.parse(pick)});
  }

  Future<void> _bigFigure() async {
    final learnt = _int(_s?['big_figure_learnt_kobo']);
    final pick = await pickOneOf(
      context,
      title: 'A big figure waits',
      value: _s?['big_figure_kobo'] == null ? 'learnt' : 'own',
      note: 'An amount over it is not recorded at once: it waits for a tap.',
      choices: [('learnt', 'Learnt', 'Ten times your usual sale · now ${naira(learnt)}'), ('own', 'Your own amount', _s?['big_figure_kobo'] == null ? '' : naira(_int(_s?['big_figure_kobo'])))],
    );
    if (!mounted || pick == null) return;
    if (pick == 'learnt') return _save({'big_figure_kobo': null});
    final kobo = await showTkSheet<int>(context, (_) => _AmountSheet(kobo: _s?['big_figure_kobo'] == null ? learnt : _int(_s?['big_figure_kobo'])));
    if (kobo != null) await _save({'big_figure_kobo': kobo});
  }

  @override
  Widget build(BuildContext context) {
    final s = _s;
    final on = s?['on'] == true, atOnce = s?['at_once'] != false, evening = s?['remind_evening'] != false, back = s?['bring_back'] != false;
    final keep = _int(s?['keep_days']);
    final own = s?['big_figure_kobo'] == null ? null : _int(s?['big_figure_kobo']);
    // The month's use: only for who manages the team (A4), when given.
    final shown = s?['month'] is Map;
    final month = (s?['month'] as Map?)?.cast<String, dynamic>() ?? const {};
    final minutes = (_int(month['seconds']) / 60).ceil();
    final limit = _int(month['limit_minutes']);
    final over = limit > 0 && _int(month['seconds']) >= limit * 60;
    final edit = _manages && !_busy;
    return TkPageScreen(
      title: 'Voice',
      backLabel: 'Back to Settings',
      description: 'Talking to Taskiem: what is said is recorded, kept and read for everyone in the business. ${_manages ? '' : 'Those who manage the business change these.'}',
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkSection(empty: 'Loading…', children: []),
        if (s != null) ...[
          TkSection(
            title: 'Voice',
            inset: 56,
            children: [
              TkListRow(
                title: 'Use your voice',
                sub: 'For everyone in the business',
                icon: 'b-mic',
                chevron: false,
                trailing: TkSwitch(label: 'Use your voice', on: on, onChanged: edit ? (v) => unawaited(_save({'on': v})) : null),
              ),
              TkListRow(
                title: 'Record at once',
                sub: 'No tap needed · paying always asks',
                icon: 'b-bolt',
                chevron: false,
                trailing: TkSwitch(label: 'Record at once', on: atOnce, onChanged: edit && on ? (v) => unawaited(_save({'at_once': v})) : null),
              ),
              TkListRow(
                title: 'Remind me in the evening',
                sub: 'After closing, if I have a question',
                icon: 'b-bell',
                chevron: false,
                trailing: TkSwitch(label: 'Remind me in the evening', on: evening, onChanged: edit && on ? (v) => unawaited(_save({'remind_evening': v})) : null),
              ),
              TkListRow(
                title: 'Bring notes back on their day',
                sub: 'Shows on Today that morning',
                icon: 'b-note',
                chevron: false,
                trailing: TkSwitch(label: 'Bring notes back on their day', on: back, onChanged: edit && on ? (v) => unawaited(_save({'bring_back': v})) : null),
              ),
            ],
          ),
          // Typing by voice in long boxes (docs/spec/voice.md §31,
          // drawing 9): each person's own, kept on this phone.
          ..._typing(context, on: on && s['available'] == true, minutes: shown ? (minutes, limit) : null),
          TkSection(
            title: 'Hearing',
            inset: 56,
            children: [
              TkListRow(
                title: 'Names I listen for',
                sub: widget.auth.me?.delivers == true ? 'Businesses, references and areas' : 'Products and people’s first names',
                icon: 'b-person',
                onTap: () => unawaited(tkPush<void>(context, VoiceNamesPage(auth: widget.auth))),
              ),
              // Languages need who may change the business's secrets (A4).
              if (s['can_languages'] == true)
                TkListRow(
                  title: 'Languages',
                  sub: 'What I hear and answer in, and voice notes on WhatsApp',
                  icon: 'b-globe',
                  onTap: () => unawaited(tkPush<void>(context, VoiceLanguagesPage(auth: widget.auth))),
                ),
            ],
          ),
          TkSection(
            title: 'Recordings',
            inset: 56,
            children: [
              // What was said so far, and what each came to (the Voice list).
              if (voiceOpenList != null)
                TkListRow(title: 'Your recordings', sub: 'What you said, and what each came to', icon: 'b-mic', onTap: () => voiceOpenList!(VoiceTab.all)),
              TkListRow(title: 'Keep recordings', sub: 'The words stay with the record', icon: 'b-clock', amount: keep == 365 ? 'A year' : '$keep days', chevron: false, onTap: edit ? _keep : null),
              TkListRow(
                title: 'A big figure waits',
                sub: own == null ? 'Learnt · ten times your usual sale' : 'Your own amount',
                icon: 'b-gauge',
                amountKobo: own ?? _int(s['big_figure_learnt_kobo']),
                chevron: false,
                onTap: edit ? _bigFigure : null,
              ),
              // Customers' and parents' voice notes (V7, §35 drawing 4).
              if (s['customers'] is Map)
                TkListRow(
                  title: 'Customers’ voice notes',
                  sub: (s['customers'] as Map)['answer_at_once'] == false ? 'Kept to play back · all come to you' : 'Kept to play back · answers at once',
                  icon: 'b-chat',
                  onTap: () => unawaited(tkPush<void>(context, CustomerVoicePage(auth: widget.auth, settings: s)).then((_) => _load())),
                ),
            ],
          ),
          if (shown)
          TkSection(
            title: 'This month',
            inset: 56,
            children: [
              TkListRow(
                title: 'Minutes used',
                sub: [
                  _int(month['commands']) == 1 ? '1 voice note' : '${_int(month['commands'])} voice notes',
                  _int(month['people']) == 1 ? '1 person' : '${_int(month['people'])} people',
                ].join(' · '),
                icon: 'b-mic',
                amount: limit > 0 ? '$minutes of $limit' : '$minutes',
                chevron: false,
              ),
            ],
          ),
          if (shown && over)
            TkCallout(
              leading: TkIcon('b-alert', size: 20, color: TkLook.of(context).orangeInk),
              title: 'This month\'s voice is used up',
              sub: 'What is said is still kept, in To sort, to play and fill in by hand. More minutes come with a bigger plan.',
              subLines: 3,
              color: TkLook.of(context).orange,
            ),
        ],
      ],
    );
  }
}

int _int(Object? v) => (v as num?)?.toInt() ?? 0;

/// Settings › Voice › Typing by voice (drawing 9): on or off for this
/// person, in the app's language, what is kept, how it is counted.
/// [minutes]: the month's use and its limit, when the server gives them.
List<Widget> _typing(BuildContext context, {required bool on, (int, int)? minutes}) {
  final t = TkTheme.tokens(context);
  final used = minutes == null ? '' : (minutes.$2 > 0 ? ' · ${minutes.$1} of ${minutes.$2} used' : ' · ${minutes.$1} used');
  return [
    ValueListenableBuilder<bool>(
      valueListenable: VoiceTyping.mine,
      builder: (context, mine, _) => TkSection(
        title: 'Typing by voice',
        inset: 56,
        children: [
          TkListRow(
            title: 'In long boxes',
            sub: on ? 'Comments, notes, descriptions, reasons' : 'Off while voice is off for the business',
            subLines: 2,
            icon: 'b-mic',
            chevron: false,
            trailing: TkSwitch(label: 'Typing by voice in long boxes', on: on && mine, onChanged: on ? (v) => unawaited(VoiceTyping.setMine(v)) : null),
          ),
          const TkListRow(title: 'Language', sub: 'As the app: English · Pidgin, Yorùbá, Hausa, Igbo in beta', subLines: 2, icon: 'b-globe', chevron: false),
          const TkListRow(title: 'Kept', sub: 'Only the words you keep in the box. The recording is not kept.', subLines: 2, icon: 'b-lock', chevron: false),
          TkListRow(title: 'Counted', sub: 'In this month’s voice minutes$used', subLines: 2, icon: 'b-gauge', chevron: false),
        ],
      ),
    ),
    Padding(
      padding: const EdgeInsets.fromLTRB(16, 0, 16, 8),
      child: Text('Voice off for the business turns this off too.', textAlign: TextAlign.center, style: tkText(size: 13, color: t.muted)),
    ),
  ];
}

class _AmountSheet extends StatefulWidget {
  const _AmountSheet({required this.kobo});
  final int kobo;

  @override
  State<_AmountSheet> createState() => _AmountSheetState();
}

class _AmountSheetState extends State<_AmountSheet> {
  late final _amount = TextEditingController(text: widget.kobo > 0 ? '${widget.kobo ~/ 100}' : '');

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  int? get _kobo {
    final k = feeKobo(_amount.text);
    return k == null || k <= 0 ? null : k;
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'A big figure waits',
    crumb: 'Over it, a voice command waits for a tap',
    action: 'Save',
    onAction: _kobo == null ? null : () => Navigator.of(context).pop(_kobo),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Amount',
            child: TkTextBox(controller: _amount, money: true),
          ),
        ],
      ),
    ],
  );
}

/// Names I listen for (docs/spec/voice.md D16, §27; drawing 7): the names
/// sent with each recording so the speech service hears them right, and
/// what is never sent.
class VoiceNamesPage extends StatefulWidget {
  const VoiceNamesPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<VoiceNamesPage> createState() => _VoiceNamesPageState();
}

class _VoiceNamesPageState extends State<VoiceNamesPage> {
  Map<String, dynamic>? _n;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final res = await widget.auth.transport.send('GET', '/v1/voice/names');
      if (mounted && res is Map) setState(() => _n = res.cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Widget _names(List<String> names, int count) => TkPills(words: names, more: count - names.length);

  List<Widget> _school(Map<String, dynamic> n, List<String> words, List<String> products, List<String> people) => _schoolNames(context, n, words, products, people);

  @override
  Widget build(BuildContext context) {
    final n = _n;
    List<String> list(String k) => [
      for (final x in (n?[k] as List? ?? const []))
        if (x is String) x,
    ];
    final products = list('products');
    final people = list('people');
    return TkPageScreen(
      title: 'Names I listen for',
      backLabel: 'Back to voice',
      description: 'Sent with each recording so I hear them right. Customers\' and suppliers\' names never leave Taskiem.',
      children: [
        if (_error != null) TkSection(empty: _error!, children: const []),
        if (n == null && _error == null) const TkSection(empty: 'Loading…', children: []),
        if (n != null && n['school_words'] is List) ..._school(n, list('school_words'), products, people)
        // A rider business (V6, §33 drawing 9): the businesses it delivers
        // for, the references and areas it holds, the step words.
        else if (n != null && n['rider_words'] is List) ..._riderNames(context, list('rider_words'), products, people, n)
        else if (n != null) ...[
          TkSection(title: 'Your products · ${_int(n['products_count'])}', empty: 'No products yet', children: [if (products.isNotEmpty) _names(products, _int(n['products_count']))]),
          TkSection(title: 'Staff and riders, first names only · ${_int(n['people_count'])}', empty: 'Nobody yet', children: [if (people.isNotEmpty) _names(people, _int(n['people_count']))]),
          const TkSection(
            title: 'Never sent',
            inset: 56,
            children: [
              TkListRow(title: 'Customers’ and suppliers’ names', sub: 'Matched here, after the words come back, one letter off as when you type', subLines: 2, icon: 'b-lock', chevron: false),
            ],
          ),
          const TkSection(
            title: 'Numbers',
            inset: 56,
            children: [
              TkListRow(title: 'Said as you say them', sub: '“forty-five thousand”, “five k”, “one point two million”, “double five”', subLines: 2, icon: 'b-hash', chevron: false),
              TkListRow(title: 'Account numbers are never guessed', sub: 'Nine or eleven digits heard: I ask', icon: 'b-gauge', chevron: false),
            ],
          ),
        ],
      ],
    );
  }
}

/// Names I listen for, for a rider (V6 drawing 9): the words sent (the
/// businesses, references, areas and step words); customers' names never
/// sent, matched to the deliveries held; references said as you say them.
List<Widget> _riderNames(BuildContext context, List<String> words, List<String> products, List<String> people, Map<String, dynamic> n) {
  const shown = 12;
  return [
    TkSection(
      title: 'For a rider',
      empty: 'None yet',
      // Said in grey, not a green word that looks pressable (the review,
      // 22 December 2026).
      children: [if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 8), child: Text('Sent with each voice note', style: tkText(size: 13.5, color: TkTheme.tokens(context).muted))), if (words.isNotEmpty) TkPills(words: words.take(shown).toList(), more: words.length - shown)],
    ),
    if (products.isNotEmpty) TkSection(title: 'Your products · ${_int(n['products_count'])}', children: [TkPills(words: products, more: _int(n['products_count']) - products.length)]),
    if (people.isNotEmpty) TkSection(title: 'Staff, first names only · ${_int(n['people_count'])}', children: [TkPills(words: people, more: _int(n['people_count']) - people.length)]),
    TkSection(
      title: 'Customers’ names',
      inset: 56,
      children: [
        TkListRow(title: 'Never sent', sub: 'Matched here, after the words come back, to the deliveries you hold', subLines: 2, icon: 'b-lock', square: TkLook.of(context).blue, chevron: false),
        TkListRow(title: 'References said as you say them', sub: '“Q7R8”, “Q-seven-R-eight”, “the Yaba one”', subLines: 2, icon: 'b-hash', square: TkLook.of(context).blue, chevron: false),
      ],
    ),
  ];
}

/// Names I listen for, for a school (V4 drawing 11): the school's words
/// sent (assessments, classes, subjects, fees); students' and families'
/// names never sent, matched here; scores read as said.
List<Widget> _schoolNames(BuildContext context, Map<String, dynamic> n, List<String> words, List<String> products, List<String> people) {
  const shown = 9;
  return [
    TkSection(
      title: 'School words',
      empty: 'None yet',
      // Said in grey, not a green word that looks pressable (the review,
      // 22 December 2026).
      children: [if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 8), child: Text('Sent with each voice note', style: tkText(size: 13.5, color: TkTheme.tokens(context).muted))), if (words.isNotEmpty) TkPills(words: words.take(shown).toList(), more: words.length - shown)],
    ),
    if (products.isNotEmpty) TkSection(title: 'Your products · ${_int(n['products_count'])}', children: [TkPills(words: products, more: _int(n['products_count']) - products.length)]),
    if (people.isNotEmpty) TkSection(title: 'Staff, first names only · ${_int(n['people_count'])}', children: [TkPills(words: people, more: _int(n['people_count']) - people.length)]),
    const TkSection(
      title: 'Students’ and families’ names',
      inset: 56,
      children: [
        TkListRow(
          title: 'Never sent',
          sub: 'Matched here, after the words come back: to the class register for scores, to the school’s students for fees',
          subLines: 3,
          icon: 'b-lock',
          chevron: false,
        ),
        TkListRow(title: 'One I can’t place is asked', sub: '“Chinedu”: not in SS 1 Science · Who is it?', subLines: 2, icon: 'b-person', chevron: false),
      ],
    ),
    const TkSection(
      title: 'Scores',
      inset: 56,
      children: [
        TkListRow(title: 'Said as you say them', sub: '“eight”, “seven and a half”, “ten over ten”, “absent”', subLines: 2, icon: 'b-hash', chevron: false),
        TkListRow(title: 'Over the column’s top mark is asked', sub: '12 for a CA out of 10: 1.2, 10, or type it', subLines: 2, icon: 'b-gauge', chevron: false),
      ],
    ),
  ];
}

/// The languages Taskiem knows, in the words a person says them.
const voiceLanguageNames = {'en': 'English', 'pcm': 'Pidgin', 'yo': 'Yoruba', 'ha': 'Hausa', 'ig': 'Igbo'};

/// Settings › Voice › Hearing › Languages (docs/spec/voice.md §15, V3):
/// each language on or off with its state (ready, or beta while native
/// speakers check it), the one Taskiem answers in, and voice notes on
/// WhatsApp. The owner changes them; anyone else is told so.
class VoiceLanguagesPage extends StatefulWidget {
  const VoiceLanguagesPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<VoiceLanguagesPage> createState() => _VoiceLanguagesPageState();
}

class _VoiceLanguagesPageState extends State<VoiceLanguagesPage> {
  Map<String, dynamic>? _l;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final res = await widget.auth.transport.send('GET', '/v1/languages');
      if (mounted && res is Map) setState(() => _l = res.cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  List<String> _tags(String k) => [
    for (final x in (_l?[k] as List? ?? const []))
      if (x is String) x,
  ];

  Future<void> _save(Map<String, dynamic> change) async {
    final l = _l;
    if (l == null || _busy) return;
    final next = {'languages': _tags('languages'), 'default_language': l['default_language'], 'voice_notes': l['voice_notes'] == true, ...change};
    setState(() => _busy = true);
    try {
      final res = await widget.auth.transport.send('PUT', '/v1/languages', body: next);
      if (mounted && res is Map) setState(() => _l = res.cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _answerIn() async {
    final on = _tags('on');
    final pick = await pickOneOf(
      context,
      title: 'I answer in',
      value: '${_l?['default_language']}',
      note: 'Each person can still choose their own in their chat.',
      choices: [for (final t in on) (t, voiceLanguageNames[t] ?? t, '')],
    );
    if (pick != null) await _save({'default_language': pick});
  }

  @override
  Widget build(BuildContext context) {
    final l = _l;
    final operator = _tags('operator');
    final mine = _tags('languages');
    final reviewed = {
      for (final p in (l?['catalogues'] as List? ?? const []))
        if (p is Map && p['reviewed'] == true) p['language'],
    };
    final edit = !_busy;
    String state(String t) => t == 'en' || reviewed.contains(t) ? 'Ready' : 'Beta: more waits for you to check';
    return TkPageScreen(
      title: 'Languages',
      backLabel: 'Back to voice',
      description: 'The languages I hear and answer in. In a language still in beta, more of what you say waits for you to check.',
      children: [
        if (_error != null) TkSection(empty: _error!, children: const []),
        if (l == null && _error == null) const TkSection(empty: 'Loading…', children: []),
        if (l != null) ...[
          TkSection(
            title: 'Languages',
            inset: 56,
            children: [
              for (final e in voiceLanguageNames.entries)
                TkListRow(
                  title: e.value,
                  sub: e.key == 'en' || operator.contains(e.key) ? '${state(e.key)} · Always on' : state(e.key),
                  icon: 'b-globe',
                  chevron: false,
                  trailing: e.key == 'en' || operator.contains(e.key)
                      ? null
                      : TkSwitch(
                          label: e.value,
                          on: mine.contains(e.key),
                          onChanged: edit
                              ? (v) => unawaited(
                                  _save({
                                    'languages': v
                                        ? [...mine, e.key]
                                        : [
                                            for (final t in mine)
                                              if (t != e.key) t,
                                          ],
                                    if (!v && l['default_language'] == e.key) 'default_language': 'en',
                                  }),
                                )
                              : null,
                        ),
                ),
            ],
          ),
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'I answer in', sub: voiceLanguageNames[l['default_language']] ?? '${l['default_language']}', icon: 'b-chat', onTap: edit ? () => unawaited(_answerIn()) : null),
              TkListRow(
                title: 'Voice notes on WhatsApp',
                sub: l['voice_available'] == true ? 'Read as you say them' : 'Not offered here yet',
                icon: 'b-mic',
                chevron: false,
                trailing: TkSwitch(
                  label: 'Voice notes on WhatsApp',
                  on: l['voice_notes'] == true,
                  onChanged: edit && l['voice_available'] == true ? (v) => unawaited(_save({'voice_notes': v})) : null,
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }
}
