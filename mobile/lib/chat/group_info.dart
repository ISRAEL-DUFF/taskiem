// A group's info (docs/spec/people-chatting.md §9, §8.3; the 5b checklist
// A, B and the founder's A2, A4, A7, A8): its photo, name and description
// (edited by admins, or by everyone when A2's switch lets them); its members
// and admins, each as the person sees them; for admins, adding people (each
// answer said in the server's words alone), making and unmaking admins,
// removing people, who can post, who can edit the info, the invite link
// (on, replaced, off, its QR code, shared) with "Approve new members" (A4)
// and the people waiting; for everyone, mute, mentions while muted (A7),
// archive, leave, delete, block a member (A8), and report the group or a
// member with consent. A closed group says so, and its admins can appeal.
//
// Groups are kept by Taskiem and readable by its servers; this screen says
// so plainly, and nothing says they are end-to-end encrypted.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/forms.dart' show FormProblem, TkSwitch, errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkInWords, TkOpen, TkOpenLine;
import '../kit/open_chats.dart' show TkMiddleSheet, TkSoftActions;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSending, TkWrong, showTkOpenSheet;
import '../kit/open_saved.dart' show showTkActs;
import '../kit/open_settings.dart' show TkEndWords, TkMeet, TkNotLoaded, showTkPick;
import '../kit/page.dart';
import '../kit/round_actions.dart' show TkRoundAction;
import '../kit/sheet.dart';
import '../theme/look.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show PickedFile;
import 'composer.dart' show Pickers;
import 'group_chat.dart';
import 'group_media.dart';
import 'groups.dart';
import 'my_chat.dart' show sayFailure;
import 'people.dart';
import 'people_find.dart' show LinkOnGreen, OpenPeopleChat, chatWithPerson;
import 'people_standing.dart' show appealWords;
import 'pick_problem.dart';
import 'words.dart';

/// The group's info.
class GroupInfoScreen extends StatefulWidget {
  const GroupInfoScreen({super.key, required this.data, this.onClosed, this.openPerson, this.onJump, this.pickers = const Pickers()});
  final GroupChatData data;

  /// The group is gone for you (left as the last one, deleted): the
  /// group closes too.
  final VoidCallback? onClosed;

  /// Opens a one-to-one chat (a member's Message).
  final OpenPeopleChat? openPerson;

  /// Back to the chat, at one of its messages (an item of its media);
  /// without it, the info closes and the group goes to the message.
  final ValueChanged<String>? onJump;
  final Pickers pickers;

  @override
  State<GroupInfoScreen> createState() => _GroupInfoScreenState();
}

class _GroupInfoScreenState extends State<GroupInfoScreen> {
  GroupChatData get d => widget.data;

  @override
  void initState() {
    super.initState();
    unawaited(d.readMembers());
    unawaited(_readBlocked());
  }

  /// Whom you blocked, by the chat each block is kept with: a member's row
  /// says so and offers Unblock. Not read, it offers Block as before.
  Map<String, String> _blocked = const {};
  Future<void> _readBlocked() async {
    try {
      final r = await d.api.listPeopleBlocked();
      if (mounted) setState(() => _blocked = {for (final p in r.people) p.personId: p.chatId});
    } on Object {
      // Blocked people has them.
    }
  }

  Future<void> _unblock(GroupMember m, String chat) async {
    try {
      await d.api.unblockPerson(id: chat);
      if (mounted) showTkToast(context, 'Unblocked ${m.name}');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _readBlocked();
  }

  void _jump(String message) {
    final to = widget.onJump;
    if (to != null) return to(message);
    // Back past this info (and the media list over it) to the chat.
    final nav = Navigator.of(context);
    final info = ModalRoute.of(context);
    if (info != null) nav.popUntil((r) => r == info);
    unawaited(nav.maybePop());
    unawaited(d.jump(message));
  }

  void _say(bool ok, String done) {
    if (!mounted) return;
    showTkToast(context, ok ? done : (d.actionError ?? 'Something went wrong. Try again.'), error: !ok);
  }

  Future<void> _photo() async {
    final g = d.group!;
    final has = groupPhotoPath(g.photo) != null;
    final what = has
        ? await showTkActs(
            context,
            title: 'Group photo',
            rows: const [(key: 'new', words: 'Choose a new photo', sub: '', icon: 'b-camera', danger: false), (key: 'remove', words: 'Remove the photo', sub: '', icon: 'b-trash', danger: true)],
          )
        : 'new';
    if (what == null || !mounted) return;
    if (what == 'remove') return _say(await d.removePhoto(), 'Photo removed');
    final PickedFile? f;
    try {
      f = await widget.pickers.photo(side: 1024);
    } on Object catch (e) {
      if (mounted) sayPickProblem(context, e, camera: false);
      return;
    }
    if (f == null || !mounted) return;
    _say(await d.setPhoto(f), 'Photo changed');
  }

  Future<void> _editInfo() async {
    final g = d.group!;
    final saved = await showTkOpenSheet<bool>(context, (_) => _InfoForm(data: d, group: g));
    if (saved == true && mounted) showTkToast(context, 'Saved');
  }

  Future<void> _add() async {
    final g = d.group!;
    final here = {...?d.members?.map((m) => m.personId), ...d.invited.map((p) => p.personId)};
    final picked = await pickGroupPeople(context, d.auth, title: 'Add people', except: here, most: groupMost - g.members);
    if (picked == null || picked.isEmpty || !mounted) return;
    final added = await d.add([for (final p in picked) p.id]);
    if (!mounted) return;
    if (added == null) return _say(false, '');
    await showGroupAdded(context, d.auth, added, picked);
  }

  /// Your own row, for an admin: Stop being an admin, asked first (only
  /// another admin can give it back).
  Future<void> _me(GroupMember m) async {
    final pick = await showTkActs(
      context,
      title: 'You',
      sub: _under(m),
      lead: PersonFace(name: m.name, transport: d.auth.transport, photo: m.person?.photo, size: 56),
      rows: const [(key: 'unadmin', words: 'Stop being an admin', sub: '', icon: 'b-person', danger: true)],
    );
    if (pick == null || !mounted) return;
    final yes = await askSure(context, title: 'Stop being an admin?', body: 'You stay in the group. Only another admin can make you an admin again.', ok: 'Stop being an admin', danger: true, icon: 'b-person');
    if (yes) _say(await d.setAdmin(m.personId, false), 'You are no longer an admin');
  }

  Future<void> _member(GroupMember m) async {
    if (m.you) return;
    final g = d.group!;
    final admin = isAdminOf(g) && g.closed == null;
    final pick = await showTkActs(
      context,
      title: m.name,
      sub: _under(m),
      lead: PersonFace(name: m.name, transport: d.auth.transport, photo: m.person?.photo, size: 56),
      rows: [
        if (widget.openPerson != null && m.person?.deleted != true) (key: 'message', words: 'Message', sub: '', icon: 'b-chat', danger: false),
        if (admin)
          m.role == 'admin'
              ? (key: 'unadmin', words: 'Remove as admin', sub: '', icon: 'b-person', danger: false)
              : (key: 'admin', words: 'Make admin', sub: '', icon: 'b-shield', danger: false),
        if (admin) (key: 'remove', words: 'Remove from the group', sub: '', icon: 'b-out', danger: true),
        if (m.person?.deleted != true)
          _blocked.containsKey(m.personId)
              ? (key: 'unblock', words: 'Unblock', sub: '', icon: 'b-x-ring', danger: false)
              : (key: 'block', words: 'Block', sub: '', icon: 'b-x-ring', danger: true),
        (key: 'report', words: 'Report', sub: 'Last 20 messages go to moderators', icon: 'b-alert', danger: true),
      ],
    );
    if (pick == null || !mounted) return;
    switch (pick) {
      case 'message':
        await chatWithPerson(context, d.auth, widget.openPerson!, person: m.personId);
      case 'admin':
        _say(await d.setAdmin(m.personId, true), '${m.name} is an admin now');
      case 'unadmin':
        _say(await d.setAdmin(m.personId, false), '${m.name} is no longer an admin');
      case 'remove':
        final yes = await askSure(context, title: 'Remove ${m.name}?', body: 'They keep what they saw until now, but see nothing new and can’t write.', ok: 'Remove', danger: true, mark: PersonFace(name: m.name, transport: d.auth.transport, photo: m.person?.photo, size: 68));
        if (yes) _say(await d.remove(m.personId), '${m.name} removed');
      case 'block':
        await blockMemberFlow(context, d, m.personId, m.name);
        await _readBlocked();
      case 'unblock':
        await _unblock(m, _blocked[m.personId]!);
      case 'report':
        await reportGroupFlow(context, d, person: m.personId, name: m.name);
        await _readBlocked();
    }
  }

  /// "Admin · +234 803 123 4567"; null with neither.
  String? _under(GroupMember m) {
    final line = [if (m.role == 'admin') 'Admin', if (_blocked.containsKey(m.personId)) 'Blocked', if ((m.phone ?? '').isNotEmpty) m.phone!].join(' · ');
    return line.isEmpty ? null : line;
  }

  Future<void> _invited(GroupPending p) async {
    final yes = await askSure(context, title: 'Take back the invite to ${p.name}?', body: 'It goes from their Requests.', ok: 'Take it back', danger: true, face: p.name);
    if (yes) _say(await d.cancelInvite(p.personId), 'Invite taken back');
  }

  Future<void> _who(String title, String now, List<(String, String, String)> choices, PutGroupRequest Function(String v) body) async {
    final v = await showTkPick<String>(context, title: title, value: now, choices: choices);
    if (v == null || v == now || !mounted) return;
    _say(await d.edit(body(v)), 'Saved');
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    return ListenableBuilder(
      listenable: d,
      builder: (context, _) {
        final g = d.group;
        if (g == null) return const TkPageScreen(title: 'Group info', children: [TkLoading(label: 'Loading…')]);
        final admin = isAdminOf(g);
        final open = g.closed == null && !g.left;
        final members = [...?d.members]..sort((a, b) {
          if (a.you != b.you) return a.you ? -1 : 1;
          if (a.role != b.role) return a.role == 'admin' ? -1 : 1;
          return a.name.toLowerCase().compareTo(b.name.toLowerCase());
        });
        Widget toggle(String icon, String title, String sub, bool on, ValueChanged<bool>? onChanged) => TkListRow(
          title: title,
          sub: sub,
          subLines: 2,
          titleLines: 2,
          icon: icon,
          trailing: TkSwitch(label: title, on: on, onChanged: onChanged),
        );
        return TkPageScreen(
          title: 'Group info',
          onRefresh: d.refresh,
          children: [
            TkMeet(
              top: 12,
              face: PersonFace(name: g.name, transport: d.auth.transport, photo: g.photo, size: 104, letterSize: 34),
              onFace: open && g.canEdit ? _photo : null,
              faceSays: 'Change the group’s photo',
              name: g.name,
              line: g.left ? (g.leftHow == 'removed' ? 'You were removed' : 'You left') : 'Group · ${g.members == 1 ? '1 member' : '${g.members} members'}',
              about: g.description,
              children: [
                if (open && (admin || g.canEdit))
                  Padding(
                    padding: const EdgeInsets.only(top: 22),
                    child: TkSoftActions(
                      items: [
                        if (admin) TkRoundAction(label: 'Add people', icon: 'b-plus', onTap: _add),
                        if (admin) TkRoundAction(label: 'Invite link', icon: 'b-qr', onTap: () => tkPush<void>(context, GroupLinkScreen(data: d))),
                        if (g.canEdit) TkRoundAction(label: 'Edit', icon: 'b-note', semantics: 'Edit the group', onTap: _editInfo),
                      ],
                    ),
                  ),
              ],
            ),
            if (g.closed case final closed?)
              TkCallout(
                leading: TkSquare('b-shield', color: look.red),
                title: closed.words,
                sub: closed.appeal != null ? appealWords(closed.appeal!) : null,
                subLines: 4,
                under: true,
                color: look.red,
                button: admin && closed.canAppeal && closed.appeal == null ? 'Appeal' : null,
                onPressed: () => appealGroupFlow(context, d),
              ),
            if (admin && open && d.waiting.isNotEmpty)
              TkSection(
                title: 'Waiting to join',
                count: d.waiting.length,
                inset: 66,
                children: [
                  for (final p in d.waiting)
                    TkListRow(
                      title: p.name,
                      sub: 'Asked ${dayInWords(p.at, d.now())}',
                      face: PersonFace(name: p.name, transport: d.auth.transport, size: 46),
                      merge: false,
                      foot: Padding(
                        padding: const EdgeInsets.only(left: 6, top: 10, bottom: 8),
                        child: Wrap(
                          spacing: 6,
                          runSpacing: 6,
                          crossAxisAlignment: WrapCrossAlignment.center,
                          children: [
                            TkSmallButton(label: 'Let in', semantics: 'Let ${p.name} in', primary: true, roomy: true, onPressed: () async => _say(await d.approve(p.personId), '${p.name} joined')),
                            TkInWords(
                              label: 'Decline',
                              semantics: 'Turn ${p.name} away',
                              size: 15,
                              room: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
                              onTap: () async => _say(await d.declineJoin(p.personId), 'Turned away. They are not told why.'),
                            ),
                          ],
                        ),
                      ),
                    ),
                ],
              ),
            GroupMediaSection(data: d, onJump: _jump),
            if (!g.left)
              TkSection(
                title: 'Notifications',
                inset: 56,
                children: [
                  toggle('b-bell', 'Mute', 'No notifications for new messages', g.muted, (v) async => _say(await d.put(muted: v), v ? 'Muted' : 'Notifications on')),
                  toggle('b-hash', 'Mentions while muted', 'Tell me when I’m mentioned', g.mentions, (v) async => _say(await d.put(mentions: v), 'Saved')),
                ],
              ),
            if (admin && open)
              TkSection(
                title: 'Settings',
                inset: 56,
                children: [
                  TkListRow(
                    title: 'Who can send messages',
                    titleLines: 2,
                    icon: 'b-chat',
                    trailing: TkEndWords(g.adminsOnlyPost ? 'Only admins' : 'Everyone', ink: look.accent),
                    onTap: () => _who('Who can send messages', g.adminsOnlyPost ? 'admins' : 'everyone', const [
                      ('everyone', 'Everyone', 'Every member can write'),
                      ('admins', 'Only admins', 'The rest read'),
                    ], (v) => PutGroupRequest(adminsOnlyPost: v == 'admins')),
                  ),
                  TkListRow(
                    title: 'Who can edit the info',
                    sub: 'Name, photo and description',
                    titleLines: 2,
                    icon: 'b-note',
                    trailing: TkEndWords(g.adminsOnlyEdit ? 'Only admins' : 'Everyone', ink: look.accent),
                    onTap: () => _who('Who can edit the info', g.adminsOnlyEdit ? 'admins' : 'everyone', const [
                      ('admins', 'Only admins', 'As a new group starts'),
                      ('everyone', 'Everyone', 'Every member can change the name, photo and description'),
                    ], (v) => PutGroupRequest(adminsOnlyEdit: v == 'admins')),
                  ),
                  toggle('b-check-ring', 'Approve new members', 'Joining by link waits for an admin', g.approveJoins, (v) async => _say(await d.edit(PutGroupRequest(approveJoins: v)), 'Saved')),
                ],
              ),
            if (d.members != null)
              TkSection(
                title: g.members == 1 ? '1 member' : '${g.members} members',
                inset: 66,
                children: [
                  for (final m in members)
                    TkListRow(
                      title: m.you ? 'You' : m.name,
                      sub: m.phone ?? '',
                      face: PersonFace(name: m.name, transport: d.auth.transport, photo: m.person?.photo, size: 46),
                      trailing: m.role == 'admin' ? const TkEndWords('Admin') : _blocked.containsKey(m.personId) ? const TkEndWords('Blocked') : null,
                      semanticsLabel: ['${m.you ? 'You' : m.name}${m.role == 'admin' ? ', admin' : ''}', if ((m.phone ?? '').isNotEmpty) m.phone!].join(', '),
                      onTap: m.you ? (admin && open && m.role == 'admin' ? () => _me(m) : null) : () => _member(m),
                    ),
                ],
              ),
            if (admin && open && d.invited.isNotEmpty)
              TkSection(
                title: 'Invited',
                count: d.invited.length,
                inset: 56,
                children: [
                  for (final p in d.invited)
                    TkListRow(title: p.name, sub: 'Invited ${dayInWords(p.at, d.now())}: in their Requests', subLines: 2, icon: 'b-mail', trailing: const TkGoes(), onTap: () => _invited(p)),
                ],
              ),
            const Padding(padding: EdgeInsets.fromLTRB(4, 14, 4, 0), child: TkOpenLine()),
            TkPanel(
              inset: 56,
              children: [
                TkListRow(
                  title: g.archived ? 'Unarchive' : 'Archive',
                  icon: 'b-inbox',
                  trailing: const TkGoes(),
                  onTap: () async => _say(await d.put(archived: !g.archived), g.archived ? 'Brought back to the chats' : 'Archived'),
                ),
                TkListRow(title: 'Report this group', sub: 'Last 20 messages go to moderators', icon: 'b-alert', danger: true, onTap: () => reportGroupFlow(context, d)),
                if (!g.left) TkListRow(title: 'Leave this group', icon: 'b-out', danger: true, onTap: () => leaveGroupFlow(context, d, onClosed: widget.onClosed)),
                TkListRow(title: 'Delete this group', sub: g.left ? 'For good, on every phone you use' : 'Your copy up to now', icon: 'b-trash', danger: true, onTap: () => deleteGroupFlow(context, d, onClosed: widget.onClosed)),
              ],
            ),
            // How groups are kept: a row, the words a tap away.
            const ChatsKeptRow(title: 'How groups are kept', words: groupKeptWords),
          ],
        );
      },
    );
  }
}

/// The name and the description, edited.
class _InfoForm extends StatefulWidget {
  const _InfoForm({required this.data, required this.group});
  final GroupChatData data;
  final Group group;

  @override
  State<_InfoForm> createState() => _InfoFormState();
}

class _InfoFormState extends State<_InfoForm> with TkSending {
  late final _name = TextEditingController(text: widget.group.name);
  late final _about = TextEditingController(text: widget.group.description);

  @override
  void initState() {
    super.initState();
    _about.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _name.dispose();
    _about.dispose();
    super.dispose();
  }

  void _save() {
    final name = _name.text.trim();
    if (name.isEmpty) return setState(() => error = 'Give the group a name.');
    unawaited(
      sending(() async {
        if (!await widget.data.edit(PutGroupRequest(name: name, description: _about.text.trim()))) throw FormProblem(widget.data.actionError ?? 'Something went wrong. Try again.');
        return true;
      }),
    );
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Edit the group',
    fit: true,
    action: busy ? 'Saving…' : 'Save',
    onAction: busy ? null : _save,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    secondUnder: true,
    wrong: error,
    children: [
      TkFormGroup(
        children: [
          TkKitField(label: 'Name', child: TkTextBox(controller: _name, max: 80, title: 25, hint: 'Its name')),
          TkKitField(label: 'Description', count: '${_about.text.runes.length} of 500', hint: 'Optional: what the group is for', child: TkTextBox(controller: _about, lines: 3, max: 500)),
        ],
      ),
    ],
  );
}

// --- the invite link ---

/// The group's invite link (admins): on, replaced, off; its QR code and
/// sharing; "Approve new members" (A4).
class GroupLinkScreen extends StatefulWidget {
  const GroupLinkScreen({super.key, required this.data});
  final GroupChatData data;

  @override
  State<GroupLinkScreen> createState() => _GroupLinkScreenState();
}

class _GroupLinkScreenState extends State<GroupLinkScreen> {
  GroupLink? _link;
  String? _error;
  bool _busy = false;

  GroupChatData get d => widget.data;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final l = await d.api.groupLink(id: d.id);
      if (mounted) setState(() => (_link = l, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _run(Future<GroupLink?> Function() f, String done) async {
    setState(() => _busy = true);
    try {
      final l = await f();
      if (!mounted) return;
      setState(() => (_link = l ?? const GroupLink(on: false), _error = null));
      showTkToast(context, done);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _replace() async {
    final yes = await askSure(context, title: 'Replace the link?', body: 'The old link and QR code stop working. People already in the group stay.', ok: 'Replace link', icon: 'link');
    if (yes) await _run(() => d.api.newGroupLink(id: d.id), 'A new link is on');
  }

  Future<void> _off() async {
    final yes = await askSure(context, title: 'Turn the link off?', body: 'No one can join by it, or by its QR code. You can turn a new one on later.', ok: 'Turn link off', danger: true, icon: 'link', cancel: 'Keep it on');
    if (yes) {
      await _run(() async {
        await d.api.groupLinkOff(id: d.id);
        return null;
      }, 'The link is off');
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  /// On the green, whose link it is, the QR code to show and the link, with
  /// Share and Copy; what may be done with it under them. Off: said in the
  /// middle, turned on at the foot. Stopped by Taskiem: only that.
  Widget _page(BuildContext context) => ListenableBuilder(
    listenable: d,
    builder: (context, _) {
      final g = d.group;
      final l = _link;
      final stopped = g?.linkStopped == true;
      final on = !stopped && l != null && l.on && (l.url ?? '').isNotEmpty;
      final off = !stopped && l != null && !l.on;
      return TkPageScreen(
        title: 'Invite link',
        onRefresh: _load,
        hero: !on
            ? null
            : LinkOnGreen(
                title: 'Join ${d.name}\non Taskiem',
                url: l.url!,
                qr: l.qr ?? '',
                qrSays: 'QR code for the group’s link',
                code: l.code ?? '',
                transport: d.auth.transport,
              ),
        foot: off ? TkCta(label: _busy ? 'Turning on…' : 'Turn on the link', icon: 'b-link', onTap: _busy ? null : () => _run(() => d.api.newGroupLink(id: d.id), 'The link is on')) : null,
        children: [
          if (stopped)
            const TkEmpty(mark: 'b-shield', ring: true, red: true, title: 'Taskiem’s moderators turned this group’s link off', line: 'No new link can be made for now.')
          else ...[
            if (l == null && _error == null) const TkLoading(label: 'Loading…'),
            if (_error != null) l == null ? TkNotLoaded('Couldn’t load the link', why: _error!, onTry: _load) : TkWrong(_error!),
            if (off) const TkEmpty(mark: 'b-link', ring: true, title: 'The link is off', line: 'Turn it on to let people join with a link or a QR code, without being added.'),
            if (on) TkQuiet((l.words ?? '').isEmpty ? 'Anyone with this link or QR code can see the group’s name, photo and how many are in it, and join.' : l.words!),
            if (g != null)
              TkSection(
                inset: 56,
                children: [
                  TkListRow(
                    title: 'Approve new members',
                    sub: 'Joining by link waits for an admin',
                    subLines: 2,
                    titleLines: 2,
                    icon: 'b-check-ring',
                    trailing: TkSwitch(
                      label: 'Approve new members',
                      on: g.approveJoins,
                      onChanged: (v) async {
                        final ok = await d.edit(PutGroupRequest(approveJoins: v));
                        if (mounted && !ok) showTkToast(this.context, d.actionError ?? 'Something went wrong. Try again.', error: true);
                      },
                    ),
                  ),
                  if (on) ...[
                    TkListRow(title: 'Replace the link', sub: 'The old one stops working', icon: 'b-swap', trailing: const TkGoes(), onTap: _busy ? null : _replace),
                    TkListRow(title: 'Turn the link off', sub: 'No one can join by it, or by its QR code', subLines: 2, icon: 'b-x-ring', danger: true, onTap: _busy ? null : _off),
                  ],
                ],
              ),
          ],
        ],
      );
    },
  );
}

// --- leaving, deleting, blocking, reporting, appealing ---

/// Leave [d]'s group, asked first; a group closed by the last one out
/// closes its screens.
Future<void> leaveGroupFlow(BuildContext context, GroupChatData d, {VoidCallback? onClosed}) async {
  final yes = await askSure(
    context,
    title: 'Leave ${d.name}?',
    body: 'What came before stays yours until you delete it. You see nothing new and can’t write. The others are told you left.',
    ok: 'Leave group',
    danger: true,
    mark: PersonFace(name: d.name, transport: d.auth.transport, photo: d.group?.photo, size: 68),
  );
  if (!yes || !context.mounted) return;
  final out = await d.leave();
  if (!context.mounted) return;
  if (out == null) return showTkToast(context, d.actionError ?? 'Something went wrong. Try again.', error: true);
  showTkToast(context, out.closed ? 'You were the last one, so the group is closed.' : 'You left ${d.name}');
  if (out.closed) onClosed?.call();
}

/// Delete [d]'s group for you, asked first.
Future<void> deleteGroupFlow(BuildContext context, GroupChatData d, {VoidCallback? onClosed}) async {
  final left = d.group?.left == true;
  final yes = await askSure(
    context,
    title: 'Delete ${d.name}?',
    body: left
        ? 'It goes for good, from every phone you use.'
        : 'Your copy of its messages up to now goes, from every phone you use. You stay in the group, but it leaves your chats, and you won’t find it there until someone writes in it. To keep it, archive it instead.',
    ok: left ? 'Delete group' : 'Delete my copy',
    danger: true,
    icon: 'b-trash',
    cancel: 'Keep it',
  );
  if (!yes || !context.mounted) return;
  final ok = await d.deleteForMe();
  if (!context.mounted) return;
  showTkToast(context, ok ? 'Deleted' : (d.actionError ?? 'Something went wrong. Try again.'), error: !ok);
  if (ok) onClosed?.call();
}

/// Block a member (A8), asked first.
Future<void> blockMemberFlow(BuildContext context, GroupChatData d, String person, String name) async {
  final yes = await askSure(
    context,
    title: 'Block $name?',
    body: 'You still see their messages in groups you share. They can’t message you one to one, add you to groups, or see your last seen and photo. They are not told. You can unblock them in Blocked people.',
    ok: 'Block',
    danger: true,
    mark: PersonFace(name: name, transport: d.auth.transport, photo: d.member(person)?.person?.photo, size: 68),
  );
  if (!yes || !context.mounted) return;
  final ok = await d.block(person);
  if (context.mounted) showTkToast(context, ok ? 'Blocked $name' : (d.actionError ?? 'Something went wrong. Try again.'), error: !ok);
}

/// Report the group, or one member ([person]), with consent (§8.3); then
/// offers to leave the group, or block the member.
Future<void> reportGroupFlow(BuildContext context, GroupChatData d, {String? person, String? name}) async {
  final said = await showTkOpenSheet<String>(context, (_) => _ReportSheet(data: d, person: person, name: name ?? d.name));
  if (said == null || !context.mounted) return;
  final next = await showTkOpenSheet<String>(
    context,
    (context) => TkMiddleSheet(
      icon: 'b-check',
      title: 'Reported',
      line: said,
      footer: TkCta(label: 'Done', waits: false, onTap: () => Navigator.of(context).pop()),
      children: [
        const SizedBox(height: 14),
        TkPanel(
          inset: 56,
          children: [
            if (person != null) TkListRow(title: 'Block $name too', titleLines: 2, icon: 'b-x-ring', danger: true, onTap: () => Navigator.of(context).pop('block')),
            if (d.group?.left != true) TkListRow(title: 'Leave the group', icon: 'b-out', danger: true, onTap: () => Navigator.of(context).pop('leave')),
          ],
        ),
      ],
    ),
  );
  if (!context.mounted) return;
  if (next == 'block') await blockMemberFlow(context, d, person!, name ?? 'them');
  if (next == 'leave' && context.mounted) await leaveGroupFlow(context, d);
}

/// Why, what happened, and to agree to send the last 20 messages; sent from
/// here, so what was written is not lost when it fails. Answers the server's
/// words.
class _ReportSheet extends StatefulWidget {
  const _ReportSheet({required this.data, required this.person, required this.name});
  final GroupChatData data;
  final String? person;
  final String name;

  @override
  State<_ReportSheet> createState() => _ReportSheetState();
}

class _ReportSheetState extends State<_ReportSheet> with TkSending {
  String? _reason;
  bool _consent = false;
  final _note = TextEditingController();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  void _send() {
    final r = _reason;
    if (r == null) return setState(() => error = widget.person != null ? 'Choose why you are reporting them.' : 'Choose why you are reporting this group.');
    if (!_consent) return setState(() => error = 'Agree to send the last 20 messages, so the moderators can see what happened.');
    final d = widget.data;
    unawaited(sending(() async => await d.report(r, _note.text.trim(), person: widget.person) ?? (throw FormProblem(d.actionError ?? 'Something went wrong. Try again.'))));
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Report ${widget.name}',
    crumb: widget.person != null ? 'A member of the group' : 'The group',
    action: busy ? 'Sending…' : 'Send report',
    danger: true,
    onAction: busy ? null : _send,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    secondUnder: true,
    wrong: error,
    children: [
      PeopleReportFields(
        reason: _reason,
        onReason: (r) => setState(() => (_reason = r, error = null)),
        note: _note,
        agree: groupReportConsent,
        agreed: _consent,
        onAgree: () => setState(() => (_consent = !_consent, error = null)),
      ),
    ],
  );
}

/// An admin's appeal of a closed group.
Future<void> appealGroupFlow(BuildContext context, GroupChatData d) async {
  final said = await showTkOpenSheet<String>(context, (_) => _AppealSheet(data: d));
  if (said != null && context.mounted) showTkToast(context, said);
}

class _AppealSheet extends StatefulWidget {
  const _AppealSheet({required this.data});
  final GroupChatData data;

  @override
  State<_AppealSheet> createState() => _AppealSheetState();
}

class _AppealSheetState extends State<_AppealSheet> with TkSending {
  final _text = TextEditingController();

  @override
  void initState() {
    super.initState();
    _text.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _send() {
    final w = _text.text.trim();
    if (w.isEmpty) return setState(() => error = 'Write why you think the group should open again.');
    final d = widget.data;
    unawaited(sending(() async => await d.appeal(w) ?? (throw FormProblem(d.actionError ?? 'Something went wrong. Try again.'))));
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Appeal the closing',
    crumb: 'A moderator who didn’t close it reads this',
    fit: true,
    action: busy ? 'Sending…' : 'Send appeal',
    onAction: busy ? null : _send,
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    secondUnder: true,
    wrong: error,
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Why it should open again',
            count: '${_text.text.runes.length} of 2,000',
            child: TkTextBox(controller: _text, lines: 5, max: 2000, autofocus: true),
          ),
        ],
      ),
    ],
  );
}
