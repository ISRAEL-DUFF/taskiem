// Your apps (docs/spec/business-apps.md §8.4, §12): the business apps a
// person added, and one of them: who runs it, what it sees, its messages,
// what went to it, and the ways out.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show callPhone, mailTo;
import '../kit/forms.dart' show TkSwitch;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay;
import '../kit/notice.dart' show showTkToast;
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkQuiet, showTkOpenSheet;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../theme/theme.dart';
import 'biz_app_turns.dart';
import 'biz_app_pay.dart' show AppDaySheet;
import 'biz_app_repeat.dart' show AgreementsPage;
import 'biz_apps.dart';
import 'groups.dart' show askSure;
import 'my_chat.dart' show sayFailure;
import 'words.dart' show calendarDayLabel, naira, whenWords;

/// Your apps: each with what it is and the word it answers to.
class AppsPage extends StatefulWidget {
  const AppsPage({super.key, required this.auth, this.now = DateTime.now});
  final Auth auth;
  final DateTime Function() now;

  @override
  State<AppsPage> createState() => _AppsPageState();
}

class _AppsPageState extends State<AppsPage> {
  List<PersonApp>? _apps;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final got = await AppsApi(widget.auth).list();
      if (mounted) setState(() => (_apps = got, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final apps = _apps;
    return TkPageScreen(
      title: 'Your apps',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      children: [
        if (_error != null) apps == null ? TkNotLoaded('Couldn’t load your apps', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (apps == null && _error == null) const TkLoading(label: 'Loading…'),
        if (apps != null && apps.isEmpty)
          const TkEmpty(mark: 'b-store', ring: true, title: 'No apps yet', line: 'When a company gives you its word for Taskiem, type it after / in your Taskiem chat, like /gorro.'),
        if (apps != null && apps.isNotEmpty) ...[
          TkSection(
            inset: 66,
            children: [
              for (final a in apps)
                TkListRow(
                  title: a.name,
                  sub: [appStands(a), appWaits(a), '${a.about} · /${a.handle}'].firstWhere((s) => s.isNotEmpty),
                  subLines: 2,
                  leading: AppMark(name: a.name, colour: a.colour, size: 40),
                  chevron: false,
                  onTap: () async {
                    await tkPush<void>(context, AppPage(auth: widget.auth, handle: a.handle, name: a.name, colour: a.colour, now: widget.now));
                    unawaited(_load());
                  },
                ),
            ],
          ),
          const TkQuiet('Use one in your Taskiem chat: type / and its name.'),
        ],
      ],
    );
  }
}

/// What an app may see of a person: its words here, and its picture.
const _seen = {
  'name': ('Your name', 'b-person'),
  'phone': ('Your phone number', 'b-phone'),
  'email': ('Your email', 'b-mail'),
  'wallet_account': ('Your wallet’s account number', 'b-bank'),
};

/// One app a person has.
class AppPage extends StatefulWidget {
  const AppPage({super.key, required this.auth, required this.handle, required this.name, required this.colour, this.now = DateTime.now, this.onSaid});
  final Auth auth;
  final String handle, name, colour;
  final DateTime Function() now;

  /// Opened from the chat: what it answers when it is added goes there.
  final void Function(List<TaskiemMessage> messages)? onSaid;

  @override
  State<AppPage> createState() => _AppPageState();
}

class _AppPageState extends State<AppPage> {
  late final _api = AppsApi(widget.auth);
  PersonApp? _app;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final got = await _api.get(widget.handle);
      if (mounted) setState(() => (_app = got, _error = null));
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.status == 404 || e.status == 409 ? 'You have not added ${widget.name}, or it was removed.' : e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _reminders(bool on) => _set(() => _api.setReminders(widget.handle, on));

  Future<void> _offers(bool on) => _set(() => _api.setOffers(widget.handle, on));

  /// One detail given or taken back: only what it asks for now is sent.
  Future<void> _sees(PersonApp a, String what, bool on) => _set(() => _api.setSees(widget.handle, [for (final k in a.asks) if (k == what ? on : a.sees.contains(k)) k]));

  Future<void> _day(PersonApp a) async {
    final got = await showTkOpenSheet<PersonApp>(context, (_) => AppDaySheet(auth: widget.auth, app: a));
    if (got != null && mounted) setState(() => _app = got);
  }

  Future<void> _set(Future<PersonApp> Function() change) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final got = await change();
      if (mounted) setState(() => _app = got);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The account they have there: the company sends its code, and what it
  /// answers is said here, or in the chat this was opened from.
  Future<void> _bring(PersonApp a) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final got = await _api.bring(a.handle);
      widget.onSaid?.call(got);
      if (!mounted) return;
      final card = appCardOf(got);
      if (card?.view != 'code' || card!.code == null) return showTkToast(context, card?.sorry.isNotEmpty ?? false ? card!.sorry : '${a.name} is not answering now.', error: true);
      await askAppCode(
        context,
        widget.auth,
        card,
        onSaid: (m) {
          widget.onSaid?.call(m);
          final now = appCardOf(m);
          final words = now == null ? '' : now.sorry.isNotEmpty ? now.sorry : now.answer?.text ?? '';
          if (mounted && words.isNotEmpty) showTkToast(context, words, error: now!.sorry.isNotEmpty);
        },
      );
      unawaited(_load());
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _remove(PersonApp a) async {
    final yes = await askSure(
      context,
      title: 'Remove ${a.name}?',
      body: 'What you have with ${a.name} stays with ${a.name}. Add it again to see it here.',
      ok: 'Remove ${a.name}',
      danger: true,
      face: a.name,
    );
    if (!yes || !mounted || _busy) return;
    setState(() => _busy = true);
    try {
      await _api.remove(a.handle);
      AppPicks.changes++;
      if (!mounted) return;
      Navigator.of(context).pop();
      showTkToast(context, 'Removed ${a.name}');
    } on Object catch (e) {
      if (mounted) setState(() => _busy = false);
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final a = _app, n = widget.name;
    final t = TkTheme.tokens(context);
    return TkPageScreen(
      title: n,
      onRefresh: _load,
      children: [
        if (_error != null) a == null ? TkNotLoaded('Couldn’t open $n', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (a == null && _error == null) const TkLoading(label: 'Loading…'),
        if (a != null) ...[
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 4),
            child: Row(
              children: [
                AppMark(name: a.name, colour: a.colour, size: 54),
                const SizedBox(width: 13),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      AppName(a.company, checked: a.checked, style: tkText(size: 16.5, weight: 600, lineHeight: 1.3, color: t.text)),
                      Text(
                        appStands(a).isNotEmpty ? appStands(a) : (a.addedAt == null ? a.about : 'Added ${calendarDayLabel(a.addedAt!.toLocal()).split(' ').skip(1).join(' ')}'),
                        style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          if (a.note.isNotEmpty) TkQuiet(a.note),
          if (a.closesOn case final day? when appStands(a).isEmpty) TkQuiet('Closes on ${appDay(day)}. You can use it until then.'),
          TkSection(
            children: [
              if (a.asks.isEmpty) const TkListRow(title: 'What it sees', sub: 'None of your details', icon: 'b-person', chevron: false),
              for (final k in a.asks)
                if (_seen[k] case final x?)
                  TkListRow(
                    title: x.$1,
                    titleLines: 2,
                    sub: a.sees.contains(k) ? '${a.name} sees it' : '${a.name} does not see it. Some of what it does may need it.',
                    subLines: 3,
                    icon: x.$2,
                    chevron: false,
                    merge: false,
                    trailing: TkSwitch(label: '${a.name} sees: ${x.$1}', on: a.sees.contains(k), onChanged: _busy ? null : (on) => _sees(a, k, on)),
                  ),
              TkListRow(
                title: 'Messages',
                sub: a.reminders ? 'Reminders and news of what you have there' : 'Muted: ${a.name} cannot write to you',
                subLines: 2,
                icon: 'b-bell',
                chevron: false,
                merge: false,
                trailing: TkSwitch(label: 'Messages from ${a.name}', on: a.reminders, onChanged: _busy ? null : _reminders),
              ),
              if (a.reminders)
                TkListRow(
                  title: 'Offers',
                  sub: 'At most one a week',
                  icon: 'b-tag',
                  chevron: false,
                  merge: false,
                  trailing: TkSwitch(label: 'Offers from ${a.name}', on: a.offers, onChanged: _busy ? null : _offers),
                ),
              if (a.pays)
                TkListRow(
                  title: 'Most you can pay it in a day',
                  titleLines: 2,
                  sub: '${naira(a.dayLimitKobo)}, from your wallet',
                  icon: 'b-wallet',
                  onTap: _busy ? null : () => unawaited(_day(a)),
                ),
              if (a.pays)
                TkListRow(
                  title: 'Repeated payments',
                  sub: 'What you agreed to pay again and again',
                  subLines: 2,
                  icon: 'b-calendar',
                  onTap: () => tkPush<void>(context, AgreementsPage(auth: widget.auth, now: widget.now)),
                ),
              TkListRow(
                title: 'What went to ${a.name}',
                titleLines: 2,
                sub: 'The last things asked, and when',
                icon: 'b-file',
                chevron: false,
                onTap: () => tkPush<void>(context, AppSentPage(auth: widget.auth, handle: a.handle, name: a.name, now: widget.now)),
              ),
              if (a.accounts)
                TkListRow(
                  title: 'Your ${a.name} account',
                  titleLines: 2,
                  sub: a.linkedAt == null ? 'If you had one before Taskiem, bring it here' : 'Brought in ${calendarDayLabel(a.linkedAt!.toLocal()).split(' ').skip(1).join(' ')}. Bring another',
                  subLines: 2,
                  icon: 'b-person',
                  chevron: false,
                  onTap: _busy ? null : () => unawaited(_bring(a)),
                ),
              if (a.help.phone.isNotEmpty || a.help.email.isNotEmpty)
                TkListRow(
                  title: 'Talk to ${a.name}',
                  titleLines: 2,
                  sub: [if (a.help.phone.isNotEmpty) a.help.phone else a.help.email, if (a.help.hours.isNotEmpty) a.help.hours].join(' · '),
                  subLines: 2,
                  icon: 'b-phone',
                  chevron: false,
                  onTap: () => unawaited(
                    a.help.phone.isNotEmpty
                        ? openOrSay(context, () => callPhone(a.help.phone), 'The phone could not be opened. Their number is ${a.help.phone}.')
                        : openOrSay(context, () => mailTo(a.help.email), 'Your email could not be opened. Their address is ${a.help.email}.'),
                  ),
                ),
              TkListRow(title: 'Report ${a.name}', titleLines: 2, sub: 'Something is wrong', icon: 'b-alert', chevron: false, onTap: () => unawaited(reportApp(context, widget.auth, a.handle, a.name))),
            ],
          ),
          TkSection(
            children: [
              TkListRow(
                title: 'Remove ${a.name}',
                titleLines: 2,
                sub: 'What you have there stays with ${a.name}. Add it again to see it.',
                subLines: 3,
                icon: 'b-trash',
                danger: true,
                chevron: false,
                onTap: _busy ? null : () => unawaited(_remove(a)),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

/// What went to an app for this person: who it was told they are, then
/// each thing asked. What was typed is kept seven days.
class AppSentPage extends StatefulWidget {
  const AppSentPage({super.key, required this.auth, required this.handle, required this.name, required this.now});
  final Auth auth;
  final String handle, name;
  final DateTime Function() now;

  @override
  State<AppSentPage> createState() => _AppSentPageState();
}

class _AppSentPageState extends State<AppSentPage> {
  ({List<AppSent> sent, List<(String, String)> person})? _got;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final got = await AppsApi(widget.auth).sent(widget.handle);
      if (mounted) setState(() => (_got = got, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  static final _marks = {for (final (label, icon) in _seen.values) label: icon};

  static String _state(AppSent x) => switch (x.state) {
    'trouble' when x.trouble == 'refused' || x.trouble == 'nonsense' => 'It answered something we could not show',
    'trouble' when x.trouble == 'unfinished' => 'It did not finish',
    'expired' => 'It waited too long',
    'done' => 'Answered',
    'sorry' => 'It said it could not',
    'trouble' => 'It did not answer',
    'unknown' => 'Not known yet',
    'working' => 'Being done',
    'asking' => 'Waiting for your yes',
    'needs' => 'Waiting for you',
    'paying' => 'It asked to be paid',
    'waiting' => 'It answers later',
    'overdue' => 'It has not answered yet',
    'cancelled' => 'You stopped it',
    _ => 'Not done',
  };

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final g = _got, now = widget.now();
    return TkPageScreen(
      title: 'What went to ${widget.name}',
      backLabel: 'Back to ${widget.name}',
      onRefresh: _load,
      children: [
        if (_error != null) g == null ? TkNotLoaded('Couldn’t load this', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (g == null && _error == null) const TkLoading(label: 'Loading…'),
        if (g != null) ...[
          TkSection(title: 'Who you are to it', children: [for (final (label, value) in g.person) TkListRow(title: value, titleLines: 2, sub: label, icon: _marks[label] ?? 'b-lock', chevron: false)]),
          TkSection(
            title: 'What went, and when',
            children: [
              if (g.sent.isEmpty) const TkListRow(title: 'Nothing yet', sub: 'What you ask it shows here.', icon: 'b-clock', chevron: false),
              for (final x in g.sent)
                TkListRow(
                  title: x.title,
                  titleLines: 2,
                  sub: [
                    [if (x.at != null) whenWords(x.at!, now), _state(x)].join(' · '),
                    for (final (label, value) in x.values) '$label: $value',
                  ].join('\n'),
                  subLines: 14,
                  icon: switch (x.state) { 'done' => 'b-check', 'sorry' || 'trouble' => 'b-alert', _ => 'b-clock' },
                  chevron: false,
                ),
            ],
          ),
          const TkQuiet('What you typed is kept here for 7 days.'),
        ],
      ],
    );
  }
}
