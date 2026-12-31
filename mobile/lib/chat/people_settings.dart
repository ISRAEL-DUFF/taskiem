// You's settings for chats with people (docs/spec/people-chatting.md §5.4,
// §8.1): who can find you and message you, who sees your last seen and
// photo, whether your number shows to people you chat with, read ticks
// (`/v1/me/privacy/people`); and the people you blocked, each unblocked
// in one tap (`/v1/me/people/blocked`).

import 'dart:async' show unawaited;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/prefs.dart' show Prefs;
import '../kit/forms.dart' show TkSwitch;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPick;
import '../kit/page.dart';
import 'my_chat.dart' show sayFailure;
import 'groups.dart' show askSure;
import 'people.dart';
import 'people_standing.dart' show openTransparency;
import 'words.dart';

/// An audience in words.
String audienceWords(String a) => switch (a) {
  'everyone' => 'Everyone',
  'contacts' => 'My contacts',
  'nobody' => 'Nobody',
  _ => a,
};

/// Who can message me, in words: everyone writes as a request.
String messageWords(String a) => a == 'everyone' ? 'Everyone, as a request' : audienceWords(a);

const _audiences = ['everyone', 'contacts', 'nobody'];

/// "Who can add me to groups" (`groups_add`) in words.
String groupsAddWords(String a) => switch (a) {
  'everyone' => 'Everyone',
  'nobody' => 'Nobody',
  _ => 'My contacts',
};

/// The daily re-check's switch, in words.
const checkContactsDaily = 'Check my contacts daily';
const checkContactsDailyOn = 'Once a day when you open Taskiem, it checks which of your phone’s contacts are on Taskiem. Only the day is kept';
const checkContactsDailyOff = 'Off. It comes on when you check From your contacts in New chat';

/// Privacy with people (§5.4).
class PeoplePrivacyPage extends StatefulWidget {
  const PeoplePrivacyPage({super.key, required this.auth, this.prefs});
  final Auth auth;

  /// What this phone keeps: Check my contacts daily is on while the day of
  /// the last check is kept (§5.3).
  final Prefs? prefs;

  @override
  State<PeoplePrivacyPage> createState() => _PeoplePrivacyPageState();
}

class _PeoplePrivacyPageState extends State<PeoplePrivacyPage> {
  PeoplePrivacy? _p;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// How many choices were made: an answer asked for before one is old.
  int _made = 0;

  Future<void> _load() async {
    final made = _made;
    try {
      final p = await widget.auth.api.myPeoplePrivacy();
      if (mounted) setState(() => (_p = made == _made ? p : _p, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  /// One change: shown at once, put back if refused.
  Future<void> _put(PutMyPeoplePrivacyRequest body, PeoplePrivacy shown) async {
    final was = _p;
    _made++;
    setState(() => (_p = shown, _busy = true));
    try {
      final p = await widget.auth.api.putMyPeoplePrivacy(body: body);
      if (mounted) setState(() => _p = p);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _p = was);
      showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  PeoplePrivacy _with({String? findByNumber, bool? findFromContacts, String? message, String? lastSeen, String? photo, bool? showNumber, bool? readTicks, String? groupsAdd}) {
    final p = _p!;
    return PeoplePrivacy(
      findByNumber: findByNumber ?? p.findByNumber,
      findFromContacts: findFromContacts ?? p.findFromContacts,
      groupsAdd: groupsAdd ?? p.groupsAdd,
      message: message ?? p.message,
      lastSeen: lastSeen ?? p.lastSeen,
      photo: photo ?? p.photo,
      showNumber: showNumber ?? p.showNumber,
      readTicks: readTicks ?? p.readTicks,
    );
  }

  /// One of a few in a sheet, the one chosen ticked.
  Future<String?> _choose(String title, String value, {String Function(String)? line}) =>
      showTkPick<String>(context, title: title, value: value, choices: [for (final a in _audiences) (a, line == null ? audienceWords(a) : messageWords(a), line?.call(a) ?? '')]);

  /// What each choice of who can message you means.
  static String _messageLine(String a) => switch (a) {
    'everyone' => 'People you haven’t added wait in Requests',
    'contacts' => 'Only people you added',
    _ => 'No one can start a chat with you',
  };

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final p = _p;
    // What is chosen in green on the row's own line; a tap changes it.
    Widget choice(String icon, String title, String sub, String value, Future<void> Function() onTap) => TkListRow(
      title: title,
      titleLines: 3,
      sub: sub,
      subLines: 5,
      icon: icon,
      status: value,
      statusTone: CardTone.lime,
      stateUp: true,
      onTap: _busy ? null : () => unawaited(onTap()),
    );
    Widget turn(String icon, String title, String sub, bool on, ValueChanged<bool>? set) => TkListRow(
      title: title,
      sub: sub,
      subLines: 6,
      icon: icon,
      trailing: TkSwitch(label: title, on: on, onChanged: set),
      onTap: set == null ? null : () => set(!on),
    );
    return TkPageScreen(
      title: 'Privacy with people',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      children: [
        if (_error != null) p == null ? TkNotLoaded('Couldn’t load your choices', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (p == null && _error == null) const TkLoading(label: 'Loading…'),
        if (p != null) ...[
          TkSection(
            title: 'Who can find you',
            inset: 56,
            children: [
              choice('b-search', 'By my number', 'Who finds you when they type your number', audienceWords(p.findByNumber), () async {
                final v = await _choose('Who can find you by your number', p.findByNumber);
                if (v != null && v != p.findByNumber) await _put(PutMyPeoplePrivacyRequest(findByNumber: v), _with(findByNumber: v));
              }),
              turn(
                'b-phone',
                'From their contacts',
                'People with your number in their phone can find you, as far as By my number lets them',
                p.findFromContacts,
                _busy ? null : (v) => _put(PutMyPeoplePrivacyRequest(findFromContacts: v), _with(findFromContacts: v)),
              ),
            ],
          ),
          // The daily re-check of the phone's contacts (§5.3): on once the
          // person agreed and their contacts were checked; off, the day is
          // forgotten and nothing is checked by itself. Turned on again only
          // by checking From your contacts (the explainer first).
          if (widget.prefs case final prefs?)
            TkSection(
              title: 'Your phone’s contacts',
              inset: 56,
              children: [
                ListenableBuilder(
                  listenable: prefs,
                  builder: (context, _) {
                    final on = prefs.contactsChecked != null;
                    return turn('b-people', checkContactsDaily, on ? checkContactsDailyOn : checkContactsDailyOff, on, on ? (_) => prefs.setContactsChecked(null) : null);
                  },
                ),
              ],
            ),
          TkSection(
            title: 'Who can message you',
            inset: 56,
            children: [
              choice('b-chat', 'New chats', _messageLine(p.message), messageWords(p.message), () async {
                final v = await _choose('Who can message you', p.message, line: _messageLine);
                if (v != null && v != p.message) await _put(PutMyPeoplePrivacyRequest(message: v), _with(message: v));
              }),
            ],
          ),
          // Who can add me to groups (§9, A3): anyone else sends an invite.
          TkSection(
            title: 'Groups',
            inset: 56,
            children: [
              choice('b-group', 'Who can add me to groups', 'People you haven’t added send you an invite instead', groupsAddWords(p.groupsAdd), () async {
                final v = await showTkPick<String>(
                  context,
                  title: 'Who can add you to groups',
                  value: p.groupsAdd,
                  sub: 'Anyone else who tries sends you an invite, which waits in your Requests.',
                  choices: const [
                    ('contacts', 'My contacts', 'Only people you added'),
                    ('everyone', 'Everyone', 'Anyone who has you as a contact'),
                    ('nobody', 'Nobody', 'Everyone sends an invite'),
                  ],
                );
                if (v != null && v != p.groupsAdd) await _put(PutMyPeoplePrivacyRequest(groupsAdd: v), _with(groupsAdd: v));
              }),
            ],
          ),
          TkSection(
            title: 'What people see',
            inset: 56,
            children: [
              choice('b-clock', 'Last seen and online', 'If you hide yours, you don’t see theirs', audienceWords(p.lastSeen), () async {
                final v = await _choose('Who sees your last seen and online', p.lastSeen);
                if (v != null && v != p.lastSeen) await _put(PutMyPeoplePrivacyRequest(lastSeen: v), _with(lastSeen: v));
              }),
              choice('b-image', 'Profile photo', 'Who sees your photo', audienceWords(p.photo), () async {
                final v = await _choose('Who sees your photo', p.photo);
                if (v != null && v != p.photo) await _put(PutMyPeoplePrivacyRequest(photo: v), _with(photo: v));
              }),
              turn(
                'b-hash',
                'Show my number',
                'To people you chat with or added, and everyone in groups you are in. Off: they see only your name',
                p.showNumber,
                _busy ? null : (v) => _put(PutMyPeoplePrivacyRequest(showNumber: v), _with(showNumber: v)),
              ),
              turn(
                'b-check',
                'Read ticks',
                'Off: people don’t see when you read, and you don’t see when they do',
                p.readTicks,
                _busy ? null : (v) => _put(PutMyPeoplePrivacyRequest(readTicks: v), _with(readTicks: v)),
              ),
            ],
          ),
          // Lawful requests are counted and published (§8.5).
          TkSection(
            title: 'Requests from the authorities',
            inset: 56,
            children: [
              TkListRow(
                title: 'How many Taskiem received',
                titleLines: 2,
                sub: 'Taskiem answers only proper legal process and publishes the count every half-year',
                subLines: 5,
                icon: 'b-shield',
                trailing: const TkGoes(),
                onTap: () => openTransparency(context),
              ),
            ],
          ),
          const TkQuiet(peopleKeptWords),
        ],
      ],
    );
  }
}

/// The day someone was blocked, after "Blocked": today, yesterday, or
/// its date as written (Tue 14 Oct, not tue 14 oct).
String blockedDay(DateTime at, DateTime now) {
  final d = dayWords(at, now);
  return d == 'Today' || d == 'Yesterday' ? d.toLowerCase() : 'on $d';
}

/// People you blocked (§8.1): they cannot message you or see your last
/// seen and photo; Unblock delivers nothing they sent meanwhile.
class BlockedPeopleScreen extends StatefulWidget {
  const BlockedPeopleScreen({super.key, required this.auth, this.now = DateTime.now});
  final Auth auth;
  final DateTime Function() now;

  @override
  State<BlockedPeopleScreen> createState() => _BlockedPeopleScreenState();
}

class _BlockedPeopleScreenState extends State<BlockedPeopleScreen> {
  List<ListPeopleBlockedResponsePeopleItem>? _people;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listPeopleBlocked();
      if (mounted) setState(() => (_people = r.people, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _unblock(ListPeopleBlockedResponsePeopleItem p) async {
    final yes = await askSure(
      context,
      title: 'Unblock ${p.name}?',
      body: 'They can message you again. Nothing they sent while blocked comes.',
      ok: 'Unblock',
      face: p.name,
    );
    if (!yes) return;
    try {
      await widget.auth.api.unblockPerson(id: p.chatId);
      await _load();
      if (mounted) showTkToast(context, 'Unblocked ${p.name}');
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final list = _people;
    final now = widget.now();
    return TkPageScreen(
      title: 'Blocked people',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      children: [
        if (_error != null) list == null ? TkNotLoaded('Couldn’t load who you blocked', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (list == null && _error == null) const TkLoading(label: 'Loading…'),
        if (list != null && list.isEmpty) const TkEmpty(mark: 'b-person', ring: true, title: 'No one blocked', line: 'People you block show here.'),
        if (list != null && list.isNotEmpty)
          TkPanel(
            children: [
              for (final p in list)
                TkListRow(
                  title: p.name,
                  titleLines: 2,
                  sub: 'Blocked ${blockedDay(p.at, now)}',
                  letters: p.name,
                  merge: false,
                  alsoTaps: () => unawaited(_unblock(p)),
                  trailing: TkInWords(label: 'Unblock', semantics: 'Unblock ${p.name}', size: 15, room: const EdgeInsets.symmetric(vertical: 14), onTap: () => unawaited(_unblock(p))),
                ),
            ],
          ),
      ],
    );
  }
}
