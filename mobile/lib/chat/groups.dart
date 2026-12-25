// People groups (docs/spec/people-chatting.md §9, §13; the 5b checklist A;
// "As built: stage 5b, groups (server)" and "group safety (server)"): what
// the group screens share. A group's words in a line, the add answers said
// honestly (no more than the server says), group links' codes, and the
// app-look pickers: chats and groups to forward to, people to add, one of
// a few choices.
//
// Groups are kept by Taskiem, sealed at rest under each group's own key and
// readable by Taskiem's servers. They are not end-to-end encrypted, and
// nothing here says they are.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/config.dart' show taskiemUrl;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkFace, tkFaceGrey;
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, TkWrong, showTkOpenSheet;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/sheet.dart';
import '../kit/sure.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'chat_pick.dart';
import 'my_chat.dart' show sayFailure;
import 'people.dart';

/// Opens a group by its id ([focus]: at one of its messages).
typedef OpenGroup = Future<void> Function(String groupId, {String? focus});

/// Where groups are kept and who reads them (§9, §13), as a group's info
/// says it. Wording for legal review, as [peopleKeptWords].
const groupKeptWords =
    'Groups are kept by Taskiem, sealed on its servers, so they show on every phone you sign in on. '
    'Taskiem’s servers can open them: they are not end-to-end encrypted. '
    'No one at Taskiem reads them, except a moderator when someone reports the group or a member, or when the law requires it. '
    'Automated checks look for scams in new groups. Groups are never used for ads or to train AI.';

/// The most a group holds (§17 Q7).
const groupMost = 256;

/// The consent asked before a group or a member is reported (§8.3).
const groupReportConsent = 'The last 20 messages you can see, with their photos and files, go to Taskiem’s moderators';

/// An add's answer in words, per person (`GroupAdded.state`): only what
/// the server says, nothing of the person's settings.
String groupAddedWords(String state) => switch (state) {
  'added' => 'Added',
  'invited' => 'Invited: they’ll see it in their Requests',
  'member' => 'Already in the group',
  'full' => 'The group is full',
  'unavailable' => 'Not on Taskiem',
  _ => 'Not added',
};

/// The adds of one go, in a line: "2 added, 1 invited".
String groupAddedSummary(List<GroupAdded> added) {
  final n = <String, int>{};
  for (final a in added) {
    n[a.state] = (n[a.state] ?? 0) + 1;
  }
  final parts = [
    if ((n['added'] ?? 0) > 0) '${n['added']} added',
    if ((n['invited'] ?? 0) > 0) '${n['invited']} invited',
    if ((n['member'] ?? 0) > 0) '${n['member']} already in it',
    if ((n['full'] ?? 0) > 0) '${n['full']} not added: the group is full',
    if ((n['unavailable'] ?? 0) > 0) '${n['unavailable']} not on Taskiem',
  ];
  return parts.isEmpty ? 'No one was added' : parts.join(', ');
}

/// A group message in a line: a list's last line, a quote, what is
/// forwarded.
String groupLine(GroupMessage m) {
  if (m.deleted == true) return 'This message was deleted';
  if (m.kind == 'event') return m.body;
  final c = m.card;
  if (c != null) return c.title;
  final a = m.attachment;
  if (a != null) {
    final what = switch (a.kind) {
      'photo' => 'Photo',
      'voice' => 'Voice note',
      _ => (a.name ?? '').isEmpty ? 'File' : a.name!,
    };
    return m.body.isEmpty || m.body == what || const {'Photo', 'Voice note', 'File'}.contains(m.body) ? what : '$what: ${m.body}';
  }
  final l = m.location;
  if (l != null) return (l.label ?? '').isEmpty ? 'A place' : l.label!;
  return m.body;
}

/// A group's line in the list: who wrote last and what, or that you left.
String groupListLine(Group g) {
  if (g.last.isEmpty) {
    if (g.left) return g.leftHow == 'removed' ? 'You were removed' : 'You left';
    return 'No messages yet';
  }
  final who = g.lastMine ? 'You' : (g.lastSender ?? '');
  return who.isEmpty || who == 'Taskiem' && g.last.startsWith('Taskiem') ? g.last : '$who: ${g.last}';
}

/// The line under a group's name in its head: who is typing, else how
/// many are in it (or that you left).
String groupHeadLine(Group? g, {List<String> typing = const [], bool offline = false}) {
  if (offline) return 'Waiting for network…';
  if (g == null) return '';
  if (typing.isNotEmpty) return typing.length == 1 ? '${typing.first} is typing…' : '${typing.length} people are typing…';
  if (g.left) return g.leftHow == 'removed' ? 'You were removed from this group' : 'You left this group';
  if (g.closed != null) return 'Closed by Taskiem’s moderators';
  return g.members == 1 ? '1 member' : '${g.members} members';
}

/// The code of a group's link the app opens (`/g/{code}`), or null.
String? groupLinkOf(String page) => RegExp(r'^/g/([A-Za-z0-9]{4,40})$').firstMatch(page)?[1];

/// The code of a group's link: `/g/{code}`, or a whole link to this
/// server; null when it is none (a bare code is a person's).
String? groupCodeOf(String typed) {
  final s = typed.trim();
  final path = RegExp(r'^/g/([A-Za-z0-9]{4,40})/?$').firstMatch(s);
  if (path != null) return path[1];
  final uri = Uri.tryParse(s);
  if (uri == null || !uri.hasScheme) return null;
  final home = Uri.tryParse(taskiemUrl);
  final m = RegExp(r'^/g/([A-Za-z0-9]{4,40})/?$').firstMatch(uri.path);
  if (m != null && (home == null || uri.host.toLowerCase() == home.host.toLowerCase())) return m[1];
  return null;
}

/// A group's photo's path (`/v1/me/groups/{id}/photo?v=…`), as
/// [personPhotoPath] reads a person's.
String? groupPhotoPath(Object? photo) => personPhotoPath(photo);

// --- one of a few choices, in the app's look ---

/// One of [choices] (value, words, a line under), the one on now ticked;
/// null when put away. The sheet is as tall as its rows (up to a full
/// sheet), and full with [searchHint]. With [icon], each row has that icon in place of a
/// tick: things to take one of (a saved person), not a setting. [status]
/// a short word on a choice's right, by its value (Main). [icons] gives
/// each choice its own icon, by its value (the kinds of bill to buy).
Future<String?> pickOneOf(
  BuildContext context, {
  required String title,
  required List<(String, String, String)> choices,
  String? value,
  String? note,
  String? searchHint,
  String? icon,
  Map<String, String> status = const {},
  Map<String, String> icons = const {},
  int subLines = 1,
  bool open = false,
  bool faces = false,
}) {
  final sheet = _PickOne(title: title, choices: choices, value: value, note: note, searchHint: searchHint, icon: icon, status: status, icons: icons, subLines: subLines, faces: faces);
  // [faces]: the choices are people, each with their letters.
  // [open]: in the open look, over a page that is (kit/open.dart).
  return showTkSheet<String>(context, (_) => TkAppLook(child: open ? TkOpen(child: sheet) : sheet));
}

/// The words of a choice as searched: lowercase, split at anything but
/// letters and digits.
List<String> _searchWords(String s) => s.toLowerCase().split(RegExp('[^a-z0-9]+')).where((w) => w.isNotEmpty).toList();

/// Whether [words] (a choice's title) has every typed word at the start of
/// one of its words, or (three letters or more) within the whole run
/// together ("gtbank").
bool choiceMatches(String words, String typed) {
  final want = _searchWords(typed);
  if (want.isEmpty) return true;
  final have = _searchWords(words);
  final joined = have.join();
  // Within the name run together only for three letters or more, so
  // "fi" finds First, not Microfinance.
  return want.every((w) => have.any((x) => x.startsWith(w)) || (w.length >= 3 && joined.contains(w)));
}

/// pickOneOf's sheet: the choices as ticked rows, and with [searchHint] a
/// search box over them (for a long list, such as banks) that keeps the
/// chosen one.
class _PickOne extends StatefulWidget {
  const _PickOne({required this.title, required this.choices, this.value, this.note, this.searchHint, this.icon, this.status = const {}, this.icons = const {}, this.subLines = 1, this.faces = false});
  final String title;
  final bool faces;

  /// How many lines a choice's line may take (a line that says what the
  /// choice does, whole).
  final int subLines;
  final Map<String, String> status;
  final Map<String, String> icons;
  final List<(String, String, String)> choices;
  final String? value;
  final String? note;
  final String? searchHint;
  final String? icon;

  @override
  State<_PickOne> createState() => _PickOneState();
}

class _PickOneState extends State<_PickOne> {
  final _q = TextEditingController();

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final shown = [
      for (final c in widget.choices)
        if (c.$1 == widget.value || choiceMatches(c.$2, _q.text)) c,
    ];
    // A few choices: as tall as they are; with a search (a long list,
    // banks) full, so it does not jump as the list narrows.
    final fit = widget.searchHint == null;
    return TkSheet(
      title: widget.title,
      fit: fit,
      body: ListView(
        shrinkWrap: fit,
        padding: EdgeInsets.fromLTRB(TkOpen.on(context) ? 16 : 14, 0, TkOpen.on(context) ? 16 : 14, 16),
        children: [
          if (widget.searchHint != null) TkSearchBox(controller: _q, hint: widget.searchHint!, margin: const EdgeInsets.only(bottom: 12)),
          if (shown.isEmpty)
            const TkPanel(children: [TkEmpty(icon: 'search', title: 'Nothing has that name', line: 'Try fewer letters, or another part of its name.')])
          else
            TkPanel(
              // The open look: the line starts with the words.
              inset: !TkOpen.on(context) || widget.faces ? 66 : ((widget.icon != null || widget.icons.isNotEmpty) ? 56 : (widget.status.isNotEmpty ? 52 : 12)),
              children: [
                for (final (k, words, sub) in shown)
                  Semantics(
                    selected: k == widget.value,
                    child: TkListRow(
                      title: words,
                      sub: sub,
                      subLines: widget.subLines,
                      // The one chosen ticked at its end, as App lock's
                      // (the review, 22 December 2026), not square boxes.
                      // Each its own icon, in the open look: a way that opens a page.
                      trailing: widget.faces || ((widget.icons[k] ?? widget.icon) == null && widget.status[k] == null)
                          ? TkTick(k == widget.value)
                          : TkOpen.on(context) && widget.icons.isNotEmpty
                          ? TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted)
                          : null,
                      // A choice with its fee at the end: the tick before it.
                      // No face or letters where there is no icon, as App lock's.
                      letters: widget.faces ? words : null,
                      leading: widget.faces || (widget.icons[k] ?? widget.icon) != null ? null : (widget.status[k] != null ? SizedBox(width: 24, child: TkTick(k == widget.value)) : const SizedBox.shrink()),
                      // Among people, anyone in a role: an icon on a face's round.
                      face: widget.faces && widget.icons[k] != null
                          ? DecoratedBox(
                              decoration: BoxDecoration(color: tkFaceGrey(context), shape: BoxShape.circle),
                              child: Center(child: TkIcon(widget.icons[k]!, size: 22, color: TkLook.of(context).icon)),
                            )
                          : null,
                      icon: widget.icons[k] ?? widget.icon,
                      square: (widget.icons[k] ?? widget.icon) == null ? null : TkLook.of(context).teal,
                      status: widget.status[k],
                      chevron: false,
                      onTap: () => Navigator.of(context).pop(k),
                    ),
                  ),
              ],
            ),
          if (widget.note != null) Padding(padding: const EdgeInsets.fromLTRB(4, 12, 4, 0), child: Text(widget.note!, style: tkHint(TkTheme.tokens(context)))),
        ],
      ),
    );
  }
}

// --- chats and groups to send to ---

/// What a forward picker answers: people chats and groups.
typedef ChatsAndGroups = ({List<String> chats, List<String> groups});

/// People chats and groups to forward to: up to [max] together, from the
/// one list (archived ones too; not a blocked, deleted or suspended
/// person's chat, nor a group you left, can't post in, or one closed);
/// null when put away.
Future<ChatsAndGroups?> pickChatsAndGroups(BuildContext context, Auth auth, {required String title, required String what, int max = 5, String? exceptChat, String? exceptGroup}) =>
    openChatPick<ChatsAndGroups>(context, _Forward(auth: auth, title: title, what: what, max: max, exceptChat: exceptChat, exceptGroup: exceptGroup));

class _Forward extends StatefulWidget {
  const _Forward({required this.auth, required this.title, required this.what, required this.max, this.exceptChat, this.exceptGroup});
  final Auth auth;
  final String title;
  final String what;
  final int max;
  final String? exceptChat;
  final String? exceptGroup;

  @override
  State<_Forward> createState() => _ForwardState();
}

class _ForwardState extends State<_Forward> {
  List<ChatListItem>? _open;
  List<ChatListItem> _away = const [];
  String? _nextOpen;
  String? _nextAway;
  String? _error;
  final _picked = <String>[];

  @override
  void initState() {
    super.initState();
    _load();
  }

  bool _can(ChatListItem c) {
    if (c.kind == 'person') return !c.blocked && c.gone != true && c.suspended != true && c.id != widget.exceptChat;
    if (c.kind == 'group') {
      final g = c.group;
      return g != null && !g.left && g.canPost && g.closed == null && c.id != widget.exceptGroup;
    }
    return false;
  }

  List<ChatListItem>? get _rows {
    final open = _open;
    if (open == null) return null;
    final seen = <String>{};
    return [for (final c in [...open, ..._away]) if (_can(c) && seen.add(c.id)) c];
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listAllMyChats();
      ListAllMyChatsResponse? a;
      try {
        a = await widget.auth.api.listAllMyChats(archived: '1');
      } on Object {
        // The archived ones are left out this time.
      }
      if (!mounted) return;
      setState(() {
        _open = r.chats;
        _nextOpen = r.more ? r.next : null;
        _away = [...?a?.chats.where((c) => c.archived)];
        _nextAway = a != null && a.more ? a.next : null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _more() async {
    try {
      if (_nextOpen != null) {
        final r = await widget.auth.api.listAllMyChats(before: _nextOpen);
        if (mounted) setState(() => (_open = [...?_open, ...r.chats], _nextOpen = r.more ? r.next : null));
      } else if (_nextAway != null) {
        final r = await widget.auth.api.listAllMyChats(archived: '1', before: _nextAway);
        if (mounted) setState(() => (_away = [..._away, ...r.chats.where((c) => c.archived)], _nextAway = r.more ? r.next : null));
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  void _toggle(String key) {
    if (!_picked.contains(key) && _picked.length >= widget.max) {
      showTkToast(context, widget.max == 1 ? 'Choose one chat.' : 'At most ${widget.max} chats at once.', error: true);
      return;
    }
    setState(() {
      if (!_picked.remove(key)) _picked.add(key);
    });
  }

  void _send() {
    Navigator.of(context).pop((
      chats: [for (final k in _picked) if (k.startsWith('person ')) k.substring(7)],
      groups: [for (final k in _picked) if (k.startsWith('group ')) k.substring(6)],
    ));
  }

  @override
  Widget build(BuildContext context) {
    final rows = _rows;
    return ChatPickView(
      transport: widget.auth.transport,
      title: widget.title,
      what: widget.what,
      max: widget.max,
      error: _error,
      picked: _picked,
      onToggle: _toggle,
      onSend: _send,
      onMore: _nextOpen != null || _nextAway != null ? _more : null,
      rows: rows == null
          ? null
          : [
              for (final c in rows)
                (
                  key: '${c.kind} ${c.id}',
                  name: c.name,
                  sub: [if (c.kind == 'group') 'Group · ${c.group!.members} members', if (c.archived) 'Archived'].join(' · '),
                  photo: c.kind == 'group' ? c.group?.photo : c.person?.photo,
                  group: c.kind == 'group',
                ),
            ],
    );
  }
}

/// The words of a forward's answer: how many it went to, and the first
/// reason one was refused.
String forwardWords(ForwardMessageResponse r) {
  if (r.failed.isEmpty) return r.sent.length == 1 ? 'Forwarded' : 'Forwarded to ${r.sent.length} chats';
  final why = r.failed.first.error;
  return r.sent.isEmpty ? why : 'Forwarded to ${r.sent.length}. $why';
}

// --- people to add ---

/// Someone who can be added to a group: from your contacts or your chats
/// with people.
typedef GroupCandidate = ({String id, String name, Object? photo, bool contact});

/// People to add to a group, from your contacts and your chats with
/// people ([except]: in it already; [most]: how many may be picked);
/// null when put away.
Future<List<GroupCandidate>?> pickGroupPeople(BuildContext context, Auth auth, {required String title, String action = 'Add', Set<String> except = const {}, int most = groupMost - 1, List<GroupCandidate> picked = const []}) =>
    showTkOpenSheet<List<GroupCandidate>>(context, (_) => _People(auth: auth, title: title, action: action, except: except, most: most, picked: picked));

class _People extends StatefulWidget {
  const _People({required this.auth, required this.title, required this.action, required this.except, required this.most, required this.picked});
  final Auth auth;
  final String title;
  final String action;
  final Set<String> except;
  final int most;
  final List<GroupCandidate> picked;

  @override
  State<_People> createState() => _PeopleState();
}

class _PeopleState extends State<_People> {
  List<GroupCandidate>? _all;
  String? _error;
  late final _picked = <String, GroupCandidate>{for (final p in widget.picked) p.id: p};
  final _q = TextEditingController();

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
    _load();
  }

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    final out = <String, GroupCandidate>{};
    Object? failed;
    try {
      final r = await widget.auth.api.myContacts();
      for (final c in r.contacts) {
        if (c.deleted || c.suspended == true) continue;
        final named = c.contactName is String && (c.contactName as String).isNotEmpty ? c.contactName as String : c.name;
        out[c.id] = (id: c.id, name: named, photo: c.photo, contact: true);
      }
    } on Object catch (e) {
      failed = e;
    }
    try {
      final r = await widget.auth.api.listPeopleChats();
      for (final c in r.chats) {
        if (c.gone || c.blocked || c.request || c.suspended == true) continue;
        out.putIfAbsent(c.personId, () => (id: c.personId, name: c.name, photo: c.person?.photo, contact: c.person?.inContacts == true));
      }
    } on Object catch (e) {
      failed ??= e;
    }
    if (!mounted) return;
    // Neither could be read: said, never "No one to add yet".
    if (out.isEmpty && failed != null) return setState(() => _error = sayFailure(failed!));
    setState(() {
      _error = null;
      _all = (out.values.where((p) => !widget.except.contains(p.id)).toList()..sort((a, b) => a.name.toLowerCase().compareTo(b.name.toLowerCase())));
    });
  }

  Future<void> _again() async {
    setState(() => _error = null);
    await _load();
  }

  void _toggle(GroupCandidate p) {
    setState(() {
      if (_picked.remove(p.id) != null) return;
      if (_picked.length >= widget.most) {
        _error = widget.most <= 0 ? 'The group is full.' : 'A group holds $groupMost people at most.';
        return;
      }
      _error = null;
      _picked[p.id] = p;
    });
  }

  @override
  Widget build(BuildContext context) {
    final q = _q.text.trim().toLowerCase();
    final all = _all;
    final shown = all?.where((p) => q.isEmpty || p.name.toLowerCase().contains(q)).toList();
    final none = all != null && all.isEmpty;
    final n = _picked.length;
    return TkAppLook(
      child: TkSheet(
        title: widget.title,
        crumb: _picked.isEmpty ? 'Your contacts and chats' : '$n chosen',
        bareFooter: true,
        footer: none
            ? TkCta(label: 'Close', waits: false, onTap: () => Navigator.of(context).pop())
            : Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (_error != null && all != null) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(_error!)),
                  TkCta(label: n == 0 ? 'Choose people' : '${widget.action} $n ${n == 1 ? 'person' : 'people'}', waits: false, onTap: n == 0 ? null : () => Navigator.of(context).pop(_picked.values.toList())),
                ],
              ),
        body: ListView(
          padding: const EdgeInsets.fromLTRB(16, 4, 16, 16),
          children: [
            if (!none && (all != null || _error == null)) TkSearchBox(controller: _q, hint: 'Search your contacts', margin: const EdgeInsets.fromLTRB(4, 0, 4, 8)),
            if (_error != null && all == null) TkNotLoaded('Couldn’t load your contacts', why: _error!, onTry: _again),
            if (all == null && _error == null) const TkLoading(label: 'Loading…'),
            if (none) const TkEmpty(mark: 'b-people', ring: true, title: 'No one to add yet', line: 'Add people to your contacts, or chat with them first.'),
            if (shown != null && shown.isNotEmpty)
              TkPanel(
                inset: 66,
                children: [
                  for (final p in shown)
                    Semantics(
                      checked: _picked.containsKey(p.id),
                      child: TkListRow(
                        title: p.name,
                        sub: p.contact ? 'In your contacts' : 'You chat with them',
                        face: PersonFace(name: p.name, transport: widget.auth.transport, photo: p.photo, size: 46),
                        trailing: TkTaskRing(done: _picked.containsKey(p.id)),
                        semanticsLabel: '${p.name}${_picked.containsKey(p.id) ? ', chosen' : ''}',
                        onTap: () => _toggle(p),
                      ),
                    ),
                ],
              ),
            if (!none && shown != null && shown.isEmpty) const TkQuiet('No one by that name.'),
            if (!none && (all != null || _error == null)) const TkQuiet('People you have as contacts are added if their settings let you; anyone else gets an invite in their Requests.'),
          ],
        ),
      ),
    );
  }
}

/// How each add went, person by person, in the server's words alone: their
/// face, and at the row's end a tick (in it), an envelope (invited) or a ×.
Future<void> showGroupAdded(BuildContext context, Auth auth, List<GroupAdded> added, List<GroupCandidate> people) => showTkOpenSheet<void>(context, (context) {
  final by = {for (final p in people) p.id: p};
  final look = TkLook.of(context);
  final t = TkTheme.tokens(context);
  return TkAppLook(
    child: TkSheet(
      title: groupAddedSummary(added),
      fit: true,
      bareFooter: true,
      footer: TkCta(label: 'Done', waits: false, onTap: () => Navigator.of(context).pop()),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 2, 16, 16),
        children: [
          TkPanel(
            inset: 66,
            children: [
              for (final a in added)
                TkListRow(
                  title: by[a.personId]?.name ?? 'Someone',
                  sub: groupAddedWords(a.state),
                  subLines: 2,
                  face: PersonFace(name: by[a.personId]?.name ?? 'Someone', transport: auth.transport, photo: by[a.personId]?.photo, size: 46),
                  trailing: ExcludeSemantics(
                    child: switch (a.state) {
                      'added' || 'member' => TkIcon('b-check', size: 22, stroke: 2.2, color: look.accent),
                      'invited' => TkIcon('b-mail', size: 22, stroke: 1.8, color: look.orangeInk),
                      _ => TkIcon('b-x', size: 22, stroke: 2, color: t.muted),
                    },
                  ),
                ),
            ],
          ),
        ],
      ),
    ),
  );
});

/// A small round mark before a group's name in lists (a group, not a
/// person).
class GroupMark extends StatelessWidget {
  const GroupMark({super.key});

  @override
  Widget build(BuildContext context) => ExcludeSemantics(child: TkIcon('b-people', size: 14, stroke: 2, color: TkTheme.tokens(context).muted));
}

/// Waits a moment, then [f] (a burst of live events read once).
Timer soonOnce(Timer? was, VoidCallback f, [Duration d = const Duration(milliseconds: 300)]) {
  was?.cancel();
  return Timer(d, f);
}

// --- asking first, and a few actions, in the app's look ---

/// Asks first ([TkSureSheet]); true when the person agrees. What it is
/// about goes on top: [mark] (a person's photo), else [face]'s letters (a
/// name), else [icon]. [sum] is the money in it ("They owe", "₦42,500"),
/// on its own line, not in [body]. [ok] says what it does ("Delete
/// recording"), [cancel] what is kept ("Keep it"), never "Cancel" beside
/// "Cancel order".
Future<bool> askSure(
  BuildContext context, {
  required String title,
  String? body,
  required String ok,
  String cancel = 'Not now',
  bool danger = false,
  Widget? mark,
  String? face,
  String? icon,
  (String, String)? sum,
}) async {
  final yes = await showTkSheet<bool>(
    context,
    (_) => TkAppLook(
      child: TkOpen(
        child: Builder(
          builder: (context) => TkSureSheet(
            title: title,
            mark: mark ?? ((face ?? '').isNotEmpty ? TkFace(tkInitials(face!), size: 68) : TkSureIcon(icon ?? (danger ? 'b-alert' : 'b-query'), danger: danger)),
            about: (body ?? '').isEmpty
                ? null
                : Padding(
                    padding: const EdgeInsets.fromLTRB(6, 8, 6, 0),
                    child: TkEvenText(body!, style: tkText(size: 15.5, lineHeight: 1.45, color: TkTheme.tokens(context).muted)),
                  ),
            sum: sum,
            ok: ok,
            danger: danger,
            no: cancel,
          ),
        ),
      ),
    ),
  );
  return yes ?? false;
}

/// One of a few actions (key, words, icon, danger), as rows on a card;
/// [note] under them; null when put away.
/// In the look of the page that opens it.
Future<String?> pickAction(BuildContext context, {required String title, required List<(String, String, String, bool)> actions, String? note}) => (TkOpen.on(context) ? showTkOpenSheet<String> : showTkSheet<String>)(
  context,
  (context) {
    final look = TkLook.of(context);
    return TkAppLook(
      child: TkSheet(
        title: title,
        body: ListView(
          shrinkWrap: true,
          padding: const EdgeInsets.fromLTRB(14, 0, 14, 16),
          children: [
            if (note != null) Padding(padding: const EdgeInsets.fromLTRB(4, 0, 4, 12), child: Text(note, style: tkHint(TkTheme.tokens(context)))),
            TkSection(
              inset: 56,
              children: [
                for (final (k, words, icon, danger) in actions)
                  TkListRow(title: words, icon: icon, square: danger ? look.red : look.teal, onTap: () => Navigator.of(context).pop(k)),
              ],
            ),
          ],
        ),
      ),
    );
  },
);
