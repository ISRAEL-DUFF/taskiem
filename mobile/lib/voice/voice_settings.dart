// Settings › Voice (docs/spec/voice.md §19; drawing 11): voice on or off
// for the business, recording at once on or off, how long recordings are
// kept, the big figure that waits for a tap (learnt, or the owner's own),
// and the month's use (shown to those who manage the team, when the server
// gives it). In the open look (docs/spec/mobile-app-look.md, "Settings and
// voice"): the month's minutes on the green. Those who manage the business
// change them; anyone else reads how they stand, in words. What is read or saved shows or hides the bar's microphone at once.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/stock_page.dart' show feeKobo;
import '../chat/words.dart' show naira;
import '../kit/filters.dart' show TkPills;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart' show TkProgress;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet;
import '../kit/open_pay.dart' show TkPineFigure, TkPineSays;
import '../kit/open_settings.dart' show TkEndWords, showTkPick;
import '../kit/open_voice.dart' show TkVoiceWave;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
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
    final pick = await showTkPick<String>(
      context,
      title: 'Keep recordings',
      value: '${_s?['keep_days']}',
      sub: 'The words stay with the record as long as the record.',
      choices: const [('30', '30 days', ''), ('90', '90 days', 'Most businesses'), ('365', 'A year', '')],
    );
    if (pick != null) await _save({'keep_days': int.parse(pick)});
  }

  Future<void> _bigFigure() async {
    final learnt = _int(_s?['big_figure_learnt_kobo']);
    final pick = await showTkPick<String>(
      context,
      title: 'A big figure waits',
      value: _s?['big_figure_kobo'] == null ? 'learnt' : 'own',
      sub: 'An amount over it is not recorded at once: it waits for a tap.',
      choices: [('learnt', 'Learnt', 'Ten times your usual sale · now ${naira(learnt)}'), ('own', 'Your own amount', _s?['big_figure_kobo'] == null ? '' : naira(_int(_s?['big_figure_kobo'])))],
    );
    if (!mounted || pick == null) return;
    if (pick == 'learnt') return _save({'big_figure_kobo': null});
    final kobo = await showTkOpenSheet<int>(context, (_) => _AmountSheet(kobo: _s?['big_figure_kobo'] == null ? learnt : _int(_s?['big_figure_kobo'])));
    if (kobo != null) await _save({'big_figure_kobo': kobo});
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final s = _s;
    final on = s?['on'] == true, atOnce = s?['at_once'] != false, evening = s?['remind_evening'] != false, back = s?['bring_back'] != false;
    final keep = _int(s?['keep_days']);
    final own = s?['big_figure_kobo'] == null ? null : _int(s?['big_figure_kobo']);
    // The month's use: only for who manages the team (A4), when given.
    final shown = s?['month'] is Map;
    final month = (s?['month'] as Map?)?.cast<String, dynamic>() ?? const {};
    final minutes = (_int(month['seconds']) / 60).ceil();
    final limit = _int(month['limit_minutes']);
    final edit = _manages && !_busy;
    // A switch for who may turn it; how it stands, in words, for the rest.
    TkListRow row(String title, String sub, String icon, String key, bool value, {bool always = false}) {
      final may = edit && (on || always);
      return TkListRow(
        title: title,
        titleLines: 2,
        sub: sub,
        subLines: 2,
        icon: icon,
        trailing: _manages ? TkSwitch(label: title, on: value, onChanged: may ? (v) => unawaited(_save({key: v})) : null) : TkEndWords(value ? 'On' : 'Off'),
        onTap: may ? () => unawaited(_save({key: !value})) : null,
      );
    }

    final keepWords = keep == 365 ? 'A year' : '$keep days';
    return TkPageScreen(
      title: 'Voice',
      backLabel: 'Back to Settings',
      description: 'Talking to Taskiem: what is said is recorded, kept and read for everyone in the business. ${_manages ? '' : 'Those who manage the business change these.'}',
      onRefresh: _load,
      hero: shown ? _Month(seconds: _int(month['seconds']), minutes: minutes, limit: limit, commands: _int(month['commands']), people: _int(month['people'])) : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(label: 'Loading…'),
        if (s != null) ...[
          TkSection(
            title: shown ? null : 'Voice',
            inset: 56,
            lead: _manages ? null : const Padding(padding: EdgeInsets.only(bottom: 4), child: TkQuiet('Those who manage the business change these.')),
            children: [
              row('Use your voice', 'For everyone but those who work only the order desk', 'b-mic', 'on', on, always: true),
              row('Record at once', 'No tap needed · paying always asks', 'b-bolt', 'at_once', atOnce),
              row('Remind me in the evening', 'After closing, if I have a question. On or off for everyone', 'b-bell', 'remind_evening', evening),
              row('Bring notes back on their day', 'Shows on Today that morning', 'b-note', 'bring_back', back),
            ],
          ),
          TkSection(
            title: 'Hearing',
            inset: 56,
            children: [
              TkListRow(
                title: 'Names I listen for',
                sub: widget.auth.me?.delivers == true ? 'Businesses, references and areas' : 'Products and people’s first names',
                subLines: 2,
                icon: 'b-person',
                trailing: const TkGoes(),
                onTap: () => unawaited(tkPush<void>(context, VoiceNamesPage(auth: widget.auth))),
              ),
              // Languages need who may change the business's secrets (A4).
              if (s['can_languages'] == true)
                TkListRow(
                  title: 'Languages',
                  sub: 'What I hear and answer in',
                  subLines: 2,
                  icon: 'b-globe',
                  trailing: const TkGoes(),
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
                TkListRow(title: 'Your recordings', sub: 'What you said, and what each came to', subLines: 2, icon: 'b-wave', trailing: const TkGoes(), onTap: () => voiceOpenList!(VoiceTab.all)),
              TkListRow(
                title: 'Keep recordings',
                sub: 'The words stay with the record',
                subLines: 2,
                icon: 'b-clock',
                amount: keepWords,
                trailing: _manages ? const TkGoes() : null,
                onTap: edit ? _keep : null,
              ),
              TkListRow(
                title: 'A big figure waits',
                sub: own == null ? 'Learnt · ten times your usual sale' : 'Your own amount',
                subLines: 2,
                icon: 'b-gauge',
                amountKobo: own ?? _int(s['big_figure_learnt_kobo']),
                trailing: _manages ? const TkGoes() : null,
                onTap: edit ? _bigFigure : null,
              ),
              // Customers' and parents' voice notes (V7, §35 drawing 4).
              if (s['customers'] is Map)
                TkListRow(
                  title: 'Customers’ voice notes',
                  sub: (s['customers'] as Map)['answer_at_once'] == false ? 'Kept to play back · all come to you' : 'Kept to play back · answers at once',
                  subLines: 2,
                  icon: 'b-person',
                  trailing: const TkGoes(),
                  onTap: () => unawaited(tkPush<void>(context, CustomerVoicePage(auth: widget.auth, settings: s)).then((_) => _load())),
                ),
            ],
          ),
          // Typing by voice in long boxes (docs/spec/voice.md §31,
          // drawing 9): each person's own, kept on this phone.
          _Typing(on: on && s['available'] == true, minutes: shown ? (minutes, limit) : null),
        ],
      ],
    );
  }
}

/// On the green: the month's voice minutes, of the plan's, and what used
/// them. Used up, in amber, with what happens to what is said.
class _Month extends StatelessWidget {
  const _Month({required this.seconds, required this.minutes, required this.limit, required this.commands, required this.people});
  final int seconds, minutes, limit, commands, people;

  @override
  Widget build(BuildContext context) {
    final over = limit > 0 && seconds >= limit * 60;
    final small = tkText(size: 15, lineHeight: 1.45, color: TkPine.soft);
    final use = ['$commands ${commands == 1 ? 'voice note' : 'voice notes'}', '$people ${people == 1 ? 'person' : 'people'}'].join(' · ');
    return TkPineFigure(
      label: 'Voice minutes this month',
      end: over ? 'Used up' : '',
      endInk: TkPine.late,
      figure: '$minutes',
      after: limit > 0 ? 'of $limit' : '',
      children: [
        if (limit > 0) ...[
          const SizedBox(height: 16),
          TkProgress(seconds / (limit * 60), color: over ? TkPine.late : TkTheme.tokens(context).primary, semanticsLabel: over ? 'All $limit minutes used' : '$minutes of $limit minutes used'),
        ],
        const SizedBox(height: 11),
        Text(use, style: small),
        if (over) Padding(padding: const EdgeInsets.only(top: 6), child: Text('What is said is still kept, in Questions, to play and fill in by hand. More minutes come with a bigger plan.', style: small)),
      ],
    );
  }
}

int _int(Object? v) => (v as num?)?.toInt() ?? 0;

/// Settings › Voice › Typing by voice (drawing 9): on or off for this
/// person, in the app's language, what is kept, how it is counted.
/// [minutes]: the month's use and its limit, when the server gives them.
class _Typing extends StatelessWidget {
  const _Typing({required this.on, this.minutes});
  final bool on;
  final (int, int)? minutes;

  @override
  Widget build(BuildContext context) {
    final used = minutes == null ? '' : (minutes!.$2 > 0 ? ' · ${minutes!.$1} of ${minutes!.$2} used' : ' · ${minutes!.$1} used');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ValueListenableBuilder<bool>(
          valueListenable: VoiceTyping.mine,
          builder: (context, mine, _) => TkSection(
            title: 'Typing by voice',
            inset: 56,
            children: [
              TkListRow(
                title: 'In long boxes',
                sub: on ? 'Comments, notes, descriptions, reasons. On this phone, for you.' : 'Off while voice is off for the business',
                subLines: 3,
                icon: 'b-mic',
                trailing: TkSwitch(label: 'Typing by voice in long boxes', on: on && mine, onChanged: on ? (v) => unawaited(VoiceTyping.setMine(v)) : null),
                onTap: on ? () => unawaited(VoiceTyping.setMine(!mine)) : null,
              ),
              const TkListRow(title: 'Language', sub: 'As the app: English · Pidgin, Yorùbá, Hausa, Igbo in beta', subLines: 3, icon: 'b-globe'),
              const TkListRow(title: 'Kept', sub: 'Only the words you keep in the box. The recording is not kept.', subLines: 3, icon: 'b-lock'),
              TkListRow(title: 'Counted', sub: 'In this month’s voice minutes$used', subLines: 2, icon: 'b-gauge'),
            ],
          ),
        ),
        const SizedBox(height: 6),
        const TkQuiet('Voice off for the business turns this off too.'),
      ],
    );
  }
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
    fit: true,
    action: 'Save',
    onAction: _kobo == null ? null : () => Navigator.of(context).pop(_kobo),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Amount',
            child: TkTextBox(controller: _amount, money: true, figure: 38, prefix: '₦', autofocus: true),
          ),
        ],
      ),
    ],
  );
}

/// Names I listen for (docs/spec/voice.md D16, §27; drawing 7): the names
/// sent with each recording so the speech service hears them right, and
/// that no list of customers is (a name said aloud is in the recording).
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

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final n = _n;
    List<String> list(String k) => [
      for (final x in (n?[k] as List? ?? const []))
        if (x is String) x,
    ];
    final products = list('products');
    final people = list('people');
    final school = n != null && n['school_words'] is List;
    // A rider business (V6, §33 drawing 9): the businesses it delivers for,
    // the references and areas it holds, the step words.
    final rider = !school && n != null && n['rider_words'] is List;
    return TkPageScreen(
      title: 'Names I listen for',
      backLabel: 'Back to voice',
      description: 'Sent with each recording so I hear them right; when there are many, only as many as fit. No list of your customers or suppliers is sent. A name you say aloud is in the recording, which is sent to a speech service outside Taskiem.',
      hero: n == null
          ? null
          : TkPineSays(
              title: school ? 'The words your school uses' : (rider ? 'The names on your rides' : 'Said your way, heard right'),
              children: [const SizedBox(height: 20), TkVoiceWave(ink: tkLookOpenPine.limeInk, seed: school ? 11 : (rider ? 9 : 7))],
            ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (n == null && _error == null) const TkLoading(label: 'Loading…'),
        if (school)
          ..._schoolNames(n, list('school_words'), products, people)
        else if (rider)
          ..._riderNames(list('rider_words'), products, people, n)
        else if (n != null) ...[
          _Words('Your products', products, count: _int(n['products_count']), empty: 'No products yet'),
          _Words('Staff and riders', people, count: _int(n['people_count']), lead: 'First names only.', empty: 'Nobody yet'),
          _banks,
          const TkSection(
            title: 'Customers’ and suppliers’ names',
            inset: 56,
            children: [TkListRow(title: 'No list of them is sent', titleLines: 2, sub: 'Matched here, after the words come back. A name you say aloud is in the recording, which is sent', subLines: 5, icon: 'b-lock')],
          ),
          const TkSection(
            title: 'Numbers',
            inset: 56,
            children: [
              TkListRow(title: 'Said as you say them', titleLines: 2, sub: '“forty-five thousand”, “five k”, “one point two million”, “double five”', subLines: 4, icon: 'b-hash'),
              TkListRow(title: 'Account numbers are never guessed', titleLines: 2, sub: 'Nine or eleven digits heard: I ask', subLines: 4, icon: 'b-shield'),
            ],
          ),
        ],
      ],
    );
  }
}

/// The banks people pay most, sent too for one who may pay (the server's
/// voicePrompt).
const _banks = TkSection(
  title: 'Banks',
  inset: 56,
  children: [TkListRow(title: 'Sent for those who may pay', titleLines: 2, sub: 'The banks people pay most, such as OPay, Moniepoint and GTBank', subLines: 4, icon: 'b-bank')],
);

/// Some of the words sent, how many there are by the heading, and how many
/// more after them.
class _Words extends StatelessWidget {
  const _Words(this.title, this.words, {this.count, this.lead = '', this.empty = 'None yet', this.shown});
  final String title, lead, empty;
  final List<String> words;

  /// How many there are, by the heading; null for none said there.
  final int? count;

  /// At most this many shown.
  final int? shown;

  @override
  Widget build(BuildContext context) {
    final show = words.take(shown ?? words.length).toList();
    return TkSection(
      title: title,
      countWords: (count ?? 0) > 0 ? '$count' : null,
      lead: lead.isEmpty || words.isEmpty ? null : Padding(padding: const EdgeInsets.only(bottom: 6), child: TkQuiet(lead)),
      empty: empty,
      children: [if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 4), child: TkPills(words: show, more: (count ?? words.length) - show.length, lined: true))],
    );
  }
}

/// Names I listen for, for a rider (V6 drawing 9): the words sent (the
/// businesses, references, areas and step words); customers' names never
/// sent, matched to the deliveries held; references said as you say them.
List<Widget> _riderNames(List<String> words, List<String> products, List<String> people, Map<String, dynamic> n) => [
  _Words('For a rider', words, lead: 'Sent with each voice note.', shown: 12),
  if (products.isNotEmpty) _Words('Your products', products, count: _int(n['products_count'])),
  if (people.isNotEmpty) _Words('Staff', people, count: _int(n['people_count']), lead: 'First names only.'),
  _banks,
  const TkSection(
    title: 'Customers’ names',
    inset: 56,
    children: [
      TkListRow(title: 'No list of them is sent', titleLines: 2, sub: 'Matched here, after the words come back, to the deliveries you hold. A name you say aloud is in the recording, which is sent', subLines: 6, icon: 'b-lock'),
      TkListRow(title: 'References said as you say them', titleLines: 2, sub: '“Q7R8”, “Q-seven-R-eight”, “the Yaba one”', subLines: 4, icon: 'b-hash'),
    ],
  ),
];

/// Names I listen for, for a school (V4 drawing 11): the school's words
/// sent (assessments, classes, subjects, fees); students' and families'
/// names never sent, matched here; scores read as said.
List<Widget> _schoolNames(Map<String, dynamic> n, List<String> words, List<String> products, List<String> people) => [
  _Words('School words', words, lead: 'Sent with each voice note.', shown: 9),
  if (products.isNotEmpty) _Words('Your products', products, count: _int(n['products_count'])),
  if (people.isNotEmpty) _Words('Staff', people, count: _int(n['people_count']), lead: 'First names only.'),
  _banks,
  const TkSection(
    title: 'Students’ and families’ names',
    inset: 56,
    children: [
      TkListRow(title: 'No list of them is sent', titleLines: 2, sub: 'Matched here, after the words come back: to the class register for scores, to the school’s students for fees. A name you say aloud is in the recording, which is sent', subLines: 7, icon: 'b-lock'),
      TkListRow(title: 'One I can’t place is asked', titleLines: 2, sub: '“Chinedu”: not in SS 1 Science · Who is it?', subLines: 4, icon: 'b-query'),
    ],
  ),
  const TkSection(
    title: 'Scores',
    inset: 56,
    children: [
      TkListRow(title: 'Said as you say them', titleLines: 2, sub: '“eight”, “seven and a half”, “ten over ten”, “absent”', subLines: 4, icon: 'b-hash'),
      TkListRow(title: 'Over the column’s top mark is asked', titleLines: 2, sub: '12 for a CA out of 10: 1.2, 10, or type it', subLines: 4, icon: 'b-gauge'),
    ],
  ),
];

/// The languages Taskiem knows, in the words a person says them.
const voiceLanguageNames = {'en': 'English', 'pcm': 'Pidgin', 'yo': 'Yorùbá', 'ha': 'Hausa', 'ig': 'Igbo'};

/// Settings › Voice › Hearing › Languages (docs/spec/voice.md §15, V3):
/// each language on or off with its state (ready, or beta while native
/// speakers check it), and the one Taskiem answers in. The owner changes them; anyone else is told so.
class VoiceLanguagesPage extends StatefulWidget {
  const VoiceLanguagesPage({super.key, required this.auth, this.backLabel = 'Back to voice'});
  final Auth auth;
  final String backLabel;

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
    // Voice notes follow Voice's own switch: no "on WhatsApp" setting of
    // their own (23 December 2026).
    final next = {'languages': _tags('languages'), 'default_language': l['default_language'], ...change};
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
    final pick = await showTkPick<String>(
      context,
      title: 'I answer in',
      crumb: 'Languages',
      value: '${_l?['default_language']}',
      foot: 'Each person can still choose their own in their chat.',
      choices: [for (final t in on) (t, voiceLanguageNames[t] ?? t, '')],
    );
    if (pick != null) await _save({'default_language': pick});
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final l = _l;
    final operator = _tags('operator');
    final mine = _tags('languages');
    final reviewed = {
      for (final p in (l?['catalogues'] as List? ?? const []))
        if (p is Map && p['reviewed'] == true) p['language'],
    };
    final edit = !_busy;
    void turn(String tag, bool on) => unawaited(
      _save({
        'languages': on
            ? [...mine, tag]
            : [
                for (final t in mine)
                  if (t != tag) t,
              ],
        if (!on && l?['default_language'] == tag) 'default_language': 'en',
      }),
    );
    return TkPageScreen(
      title: 'Languages',
      backLabel: widget.backLabel,
      description: 'The languages I hear and answer in. In Yorùbá, Hausa and Igbo, more of what you say waits for you to check.',
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (l == null && _error == null) const TkLoading(label: 'Loading…'),
        if (l != null) ...[
          TkSection(
            title: 'I hear',
            inset: 12,
            children: [
              for (final e in voiceLanguageNames.entries)
                () {
                  final always = e.key == 'en' || operator.contains(e.key);
                  final on = mine.contains(e.key);
                  return TkListRow(
                    title: e.value,
                    sub: e.key == 'en' || reviewed.contains(e.key) ? 'Ready' : (e.key == 'pcm' ? 'Beta: a sale is recorded at once, as in English' : 'Beta: more waits for you to check'),
                    subLines: 2,
                    leading: const SizedBox.shrink(),
                    trailing: always ? const TkEndWords('Always on') : TkSwitch(label: e.value, on: on, onChanged: edit ? (v) => turn(e.key, v) : null),
                    onTap: always || !edit ? null : () => turn(e.key, !on),
                  );
                }(),
            ],
          ),
          TkSection(
            title: 'And',
            inset: 56,
            children: [
              TkListRow(
                title: 'I answer in',
                icon: 'b-chat',
                amount: voiceLanguageNames[l['default_language']] ?? '${l['default_language']}',
                trailing: const TkGoes(),
                onTap: edit ? () => unawaited(_answerIn()) : null,
              ),
            ],
          ),
        ],
      ],
    );
  }
}
