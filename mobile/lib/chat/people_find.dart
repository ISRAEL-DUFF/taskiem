// Finding people (docs/spec/people-chatting.md §5): New chat, by a phone
// number (with Invite when they are not on Taskiem: sent from the person's
// own phone, never by Taskiem), by a person's link or its QR code (your own,
// with Share and Replace; someone's, opened from `/p/{code}` or pasted),
// and from the phone's contacts once the person agrees (people_contacts.dart).
// Also Requests (§7): strangers' first messages, opened without telling
// the sender.

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/config.dart' show taskiemUrl;
import '../app/lock.dart' show stepOut;
import '../app/phone.dart' show notAPhone, toE164;
import '../kit/api_image.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet, tkOnLine;
import '../kit/open_pay.dart' show TkPineQuietCta;
import '../kit/open_settings.dart' show TkMeet, TkMiddleWords, TkNotLoaded;
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../kit/sure.dart' show TkEvenText;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'chats.dart' show ChatRow;
import 'my_chat.dart' show sayFailure;
import 'group_new.dart' show GroupJoinScreen, GroupInvitesSection, NewGroupScreen;
import 'groups.dart';
import 'people.dart';
import 'people_contacts.dart';
import 'people_live.dart';
import 'people_scan.dart';
import 'people_standing.dart' show YourStandingScreen, pointsToStanding;
import 'words.dart';

/// Opens a chat with a person by its id (over You); [started] is the chat
/// as `POST /v1/me/people` answered it, when just started: a chat with no
/// message yet is in no list, so it opens from that.
typedef OpenPeopleChat = Future<void> Function(String chatId, {PeopleChat? started});

/// The person's chat with someone found ([person], or by their link's
/// [linkCode]): the one they have, else started (`POST /v1/me/people`),
/// then opened. A refusal is said as a toast.
Future<void> chatWithPerson(BuildContext context, Auth auth, OpenPeopleChat open, {String? person, String? linkCode}) async {
  try {
    final c = await auth.api.startPeopleChat(body: StartPeopleChatRequest(personId: person, linkCode: linkCode));
    await open(c.id, started: c);
  } on Object catch (e) {
    if (!context.mounted) return;
    // Their own account stopped by the moderators: the words point to
    // Your standing, one tap away.
    showTkToast(
      context,
      sayFailure(e),
      error: true,
      action: pointsToStanding(e) ? 'Your standing' : null,
      onAction: pointsToStanding(e) ? () => tkPush<void>(context, YourStandingScreen(auth: auth)) : null,
    );
  }
}

/// The code of a person's link: `/p/{code}` (as applinks pass it on), a
/// whole link to this server, or the code alone; null when it is none.
String? personCodeOf(String typed) {
  final s = typed.trim();
  final path = RegExp(r'^/p/([A-Za-z0-9]{4,40})/?$').firstMatch(s);
  if (path != null) return path[1];
  final uri = Uri.tryParse(s);
  if (uri != null && uri.hasScheme) {
    final home = Uri.tryParse(taskiemUrl);
    final m = RegExp(r'^/p/([A-Za-z0-9]{4,40})/?$').firstMatch(uri.path);
    if (m != null && (home == null || uri.host.toLowerCase() == home.host.toLowerCase())) return m[1];
    return null;
  }
  return RegExp(r'^[A-Za-z0-9]{4,40}$').hasMatch(s) ? s : null;
}

/// Adding someone found (by number or link) to your contacts: their name in
/// them asked first, as the web asks (empty for their own).
mixin _AddsFound<T extends StatefulWidget> on State<T> {
  bool added = false;
  bool adding = false;

  Future<void> addFound(Auth auth, PersonFound found, String from) async {
    final p = found.person!;
    final token = found.addToken;
    if (token == null || adding) return;
    final name = await askContactName(context, initial: '', theirs: p.name, open: true);
    if (name == null || !mounted) return;
    setState(() => adding = true);
    try {
      await auth.api.addContact(body: AddContactRequest(personId: p.id, addToken: token, from: from, name: name.isEmpty ? null : name));
      if (!mounted) return;
      setState(() => added = true);
      showTkToast(context, 'Added to your contacts');
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    if (mounted) setState(() => adding = false);
  }

  bool canAdd(PersonFound f) => !f.person!.inContacts && !added && f.addToken != null;

  /// The name you know them by; and that they are yours already, or when
  /// they were last here.
  static String shown(PersonCard p) => p.contactName is String && (p.contactName as String).isNotEmpty ? p.contactName as String : p.name;
  String standing(PersonCard p, DateTime now) => p.inContacts || added ? 'In your contacts' : (lastSeenWords(p, now) ?? 'On Taskiem');
}

/// A person found by their number, under it: their face and name, Chat, and
/// Add to contacts.
class FoundPerson extends StatefulWidget {
  const FoundPerson({super.key, required this.auth, required this.found, required this.from, required this.onChat, this.now = DateTime.now});
  final DateTime Function() now;
  final Auth auth;
  final PersonFound found;

  /// How they were found: number or link.
  final String from;
  final VoidCallback onChat;

  @override
  State<FoundPerson> createState() => _FoundPersonState();
}

class _FoundPersonState extends State<FoundPerson> with _AddsFound {
  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final p = widget.found.person!;
    final name = _AddsFound.shown(p);
    return tkOnLine(
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Semantics(
            liveRegion: true,
            child: Row(
              children: [
                PersonFace(name: p.name, transport: widget.auth.transport, photo: p.photo, size: 64),
                const SizedBox(width: 16),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(name, maxLines: 3, overflow: TextOverflow.ellipsis, style: tkOpenType(name, size: 23, lineHeight: 1.2, color: t.text)),
                      const SizedBox(height: 2),
                      Text(standing(p, widget.now()), style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 18),
          TkCta(label: 'Chat', icon: 'b-chat', waits: false, onTap: widget.onChat),
          if (canAdd(widget.found)) ...[const SizedBox(height: 4), TkMiddleWords('Add to contacts', onTap: adding ? null : () => addFound(widget.auth, widget.found, widget.from))],
        ],
      ),
    );
  }
}

/// New chat: by a phone number, by a link, from your contacts; and your
/// own link to share.
class NewPeopleChatScreen extends StatefulWidget {
  const NewPeopleChatScreen({super.key, required this.auth, required this.openChat, this.contacts = const DevicePhoneContacts(), this.scanner = const DeviceQrScanner(), this.onContactsChecked, this.openGroup, this.now = DateTime.now});
  final DateTime Function() now;

  /// Opens a group (one made here, or joined by its link); null: no New
  /// group.
  final OpenGroup? openGroup;
  final Auth auth;
  final OpenPeopleChat openChat;
  final PhoneContacts contacts;

  /// The camera for a person's QR code, asked for only on tap (a test's own).
  final QrScanner scanner;

  /// Told when the person agreed and their contacts were checked (the daily
  /// re-check's date).
  final VoidCallback? onContactsChecked;

  @override
  State<NewPeopleChatScreen> createState() => _NewPeopleChatScreenState();
}

class _NewPeopleChatScreenState extends State<NewPeopleChatScreen> {
  final _phone = TextEditingController();
  PersonFound? _found;
  String? _error;
  bool _busy = false;

  @override
  void dispose() {
    _phone.dispose();
    super.dispose();
  }

  Future<void> _byNumber() async {
    final e = toE164(_phone.text);
    if (e == null) return setState(() => (_error = notAPhone, _found = null));
    setState(() => (_busy = true, _error = null, _found = null));
    try {
      final f = await widget.auth.api.lookupPerson(body: LookupPersonRequest(phone: e));
      if (mounted) setState(() => _found = f);
    } on ApiError catch (x) {
      if (mounted) {
        setState(() => _error = x.has('phone_invalid') ? notAPhone : x.message);
      }
    } on Object catch (x) {
      if (mounted) setState(() => _error = sayFailure(x));
    }
    if (mounted) setState(() => _busy = false);
  }

  /// A link someone shared, typed or pasted in its sheet: who it is, then
  /// the chat; or a group's, to join.
  Future<void> _byLink() async {
    final got = await showTkOpenSheet<_LinkOpened>(context, (_) => _OpenLinkSheet(auth: widget.auth, groups: widget.openGroup != null));
    if (got == null || !mounted) return;
    if (got.found == null) {
      await tkPush<void>(context, GroupJoinScreen(auth: widget.auth, code: got.code, openGroup: widget.openGroup!));
    } else {
      await tkPush<void>(context, PersonLinkScreen(auth: widget.auth, code: got.code, found: got.found, openChat: widget.openChat));
    }
  }

  /// A person's QR code scanned in the app: who it is, then the chat.
  Future<void> _scan() async {
    final code = await widget.scanner.scan(context);
    if (code == null || !mounted) return;
    final group = groupLinkOf(code);
    if (group != null) {
      if (widget.openGroup != null) await tkPush<void>(context, GroupJoinScreen(auth: widget.auth, code: group, openGroup: widget.openGroup!));
      return;
    }
    await tkPush<void>(context, PersonLinkScreen(auth: widget.auth, code: code, openChat: widget.openChat));
  }

  Future<void> _invite(PersonFoundInvite i) => stepOut(() => SharePlus.instance.share(ShareParams(text: i.words.contains(i.link) ? i.words : '${i.words} ${i.link}')));

  Future<void> _chat(String person) => chatWithPerson(context, widget.auth, widget.openChat, person: person);

  Future<void> _mine() => tkPush<void>(context, MyPersonLinkScreen(auth: widget.auth));

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  /// Their number first, who it is right under it; then the other ways as
  /// rows.
  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final f = _found;
    return TkPageScreen(
      title: 'New chat',
      backLabel: 'Back to Chats',
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Their phone number',
              hint: 'A Nigerian number can start with 0.',
              child: TkTextBox(
                key: const ValueKey('find-phone'),
                controller: _phone,
                phone: true,
                end: TkInWords(label: _busy ? 'Looking…' : 'Find', semantics: 'Find them by their number', size: 15.5, room: const EdgeInsets.fromLTRB(14, 12, 0, 12), onTap: _busy ? null : _byNumber),
              ),
            ),
          ],
        ),
        if (_error != null) TkErrorBox(_error!),
        if (f != null && f.found && f.self == true)
          TkCallout(
            leading: TkSquare('b-person', color: look.teal),
            title: 'That’s you',
            sub: 'Share your link so people can chat with you.',
            color: look.teal,
            under: true,
            button: 'Your link and QR code',
            onPressed: _mine,
          )
        else if (f != null && f.found && f.person != null)
          FoundPerson(key: ValueKey('found ${f.person!.id}'), auth: widget.auth, now: widget.now, found: f, from: 'number', onChat: () => _chat(f.person!.id)),
        if (f != null && !f.found) ...[
          Semantics(
            liveRegion: true,
            child: TkCallout(
              leading: TkSquare('b-send', color: look.blue),
              title: 'Not on Taskiem yet',
              sub: 'Invite them with your link. It goes from your phone, as your own message: Taskiem sends nothing.',
              subLines: 4,
              color: look.blue,
            ),
          ),
          if (f.invite != null) tkOnLine(TkCta(label: 'Invite', icon: 'b-share', waits: false, onTap: () => _invite(f.invite!))),
        ],
        TkSection(
          title: 'Other ways',
          inset: 56,
          children: [
            if (widget.openGroup != null)
              TkListRow(
                title: 'New group',
                sub: 'Chat with up to $groupMost people at once',
                icon: 'b-group',
                trailing: const TkGoes(),
                onTap: () => tkPush<void>(context, NewGroupScreen(auth: widget.auth, openGroup: widget.openGroup!)),
              ),
            TkListRow(
              title: 'From your contacts',
              sub: 'Only if you agree: see how it works first',
              icon: 'b-people',
              trailing: const TkGoes(),
              onTap: () => tkPush<void>(context, ContactsMatchScreen(auth: widget.auth, contacts: widget.contacts, onChat: _chat, onChecked: widget.onContactsChecked)),
            ),
            TkListRow(
              title: 'Your contacts',
              sub: 'People you added',
              icon: 'b-person',
              trailing: const TkGoes(),
              onTap: () => tkPush<void>(context, PeopleContactsScreen(auth: widget.auth, onChat: _chat)),
            ),
            TkListRow(title: 'Open their link', sub: 'Type or paste a link someone shared', icon: 'b-link', trailing: const TkGoes(), onTap: _busy ? null : _byLink),
            TkListRow(title: 'Scan their QR code', sub: 'With your phone’s camera', icon: 'b-camera', trailing: const TkGoes(), onTap: _busy ? null : _scan),
            TkListRow(title: 'Your link and QR code', sub: 'Share it, so people can chat with you without your number', subLines: 3, icon: 'b-qr', trailing: const TkGoes(), onTap: _mine),
          ],
        ),
      ],
    );
  }
}

/// What a link opened: its code, and who it is; a group's has no [found]
/// (its own page says what it is).
typedef _LinkOpened = ({String code, PersonFound? found});

/// Open their link: a person's, or a group's, typed or pasted; what is wrong
/// with it is said here.
class _OpenLinkSheet extends StatefulWidget {
  const _OpenLinkSheet({required this.auth, required this.groups});
  final Auth auth;
  final bool groups;

  @override
  State<_OpenLinkSheet> createState() => _OpenLinkSheetState();
}

class _OpenLinkSheetState extends State<_OpenLinkSheet> {
  final _link = TextEditingController();
  bool busy = false;
  String? error;

  @override
  void dispose() {
    _link.dispose();
    super.dispose();
  }

  Future<void> _go() async {
    final group = groupCodeOf(_link.text);
    if (group != null && widget.groups) return Navigator.of(context).pop((code: group, found: null));
    final code = personCodeOf(_link.text);
    if (code == null) return setState(() => error = 'That doesn’t look like a person’s Taskiem link.');
    if (busy) return;
    setState(() => (busy = true, error = null));
    // Only looked up: put away before the answer, nothing opens.
    final route = ModalRoute.of(context);
    try {
      final found = await widget.auth.api.personByLink(code: code);
      if (mounted && (route?.isCurrent ?? true)) Navigator.of(context).pop((code: code, found: found));
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = personLinkProblem(e)));
    }
  }

  /// A link copied elsewhere, put in the box and opened.
  Future<void> _paste() async {
    final got = (await Clipboard.getData(Clipboard.kTextPlain))?.text?.trim() ?? '';
    if (!mounted) return;
    if (got.isEmpty) return setState(() => error = 'There is no link copied. Copy their link, then tap Paste.');
    _link.text = got;
    await _go();
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Open their link',
    crumb: widget.groups ? 'A person’s, or a group’s' : 'A person’s',
    fit: true,
    action: busy ? 'Opening…' : 'Open the link',
    onAction: busy ? null : _go,
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Their link',
            hint: 'Type or paste a link someone shared.',
            child: TkTextBox(
              key: const ValueKey('find-link'),
              controller: _link,
              voice: false,
              end: TkInWords(label: 'Paste', semantics: 'Paste the link you copied', size: 15.5, room: const EdgeInsets.fromLTRB(14, 12, 0, 12), onTap: busy ? null : _paste),
            ),
          ),
        ],
      ),
      if (error != null) TkErrorBox(error!),
    ],
  );
}

/// The words for a person's link that cannot be opened.
String personLinkProblem(Object e) => switch (e) {
  ApiError(status: 410) => 'This link no longer works. Ask them for their new link.',
  ApiError(status: 404) => 'This link does not open a chat with anyone.',
  _ => sayFailure(e),
};

/// A person's link opened in the app (`/p/{code}`, a QR code scanned with
/// the phone's camera): who it is, Chat (a request unless they know you)
/// and Add to contacts.
class PersonLinkScreen extends StatefulWidget {
  const PersonLinkScreen({super.key, required this.auth, required this.code, required this.openChat, this.found, this.now = DateTime.now});
  final DateTime Function() now;

  /// Who it is, when it was read already (a link typed in New chat).
  final PersonFound? found;
  final Auth auth;
  final String code;
  final OpenPeopleChat openChat;

  @override
  State<PersonLinkScreen> createState() => _PersonLinkScreenState();
}

class _PersonLinkScreenState extends State<PersonLinkScreen> with _AddsFound {
  late PersonFound? _found = widget.found;
  String? _error;

  @override
  void initState() {
    super.initState();
    if (_found == null) _load();
  }

  Future<void> _load() async {
    try {
      final f = await widget.auth.api.personByLink(code: widget.code);
      if (mounted) setState(() => (_found = f, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = personLinkProblem(e));
    }
  }

  Future<void> _chat() async {
    final nav = Navigator.of(context);
    await chatWithPerson(context, widget.auth, (id, {started}) async {
      await nav.maybePop();
      await widget.openChat(id, started: started);
    }, linkCode: widget.code);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final f = _found;
    final p = f?.self == true ? null : f?.person;
    return TkPageScreen(
      title: 'Chat on Taskiem',
      foot: p == null
          ? null
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkCta(label: 'Chat', icon: 'b-chat', onTap: _chat),
                if (canAdd(f!)) TkMiddleWords('Add to contacts', onTap: adding ? null : () => addFound(widget.auth, f, 'link')),
              ],
            ),
      children: [
        if (_error != null) TkNotLoaded('Couldn’t open this link', why: _error!, onTry: _load),
        if (f == null && _error == null) const TkLoading(label: 'Loading…'),
        if (f != null && f.self == true)
          TkEmpty(
            mark: 'b-person',
            ring: true,
            title: 'That’s you',
            line: 'This is your own link. Share it so people can chat with you.',
            action: TkMiddleWords('Your link and QR code', onTap: () => tkPush<void>(context, MyPersonLinkScreen(auth: widget.auth))),
          ),
        if (p != null)
          TkMeet(
            face: PersonFace(name: p.name, transport: widget.auth.transport, photo: p.photo, size: 104, letterSize: 34),
            name: _AddsFound.shown(p),
            line: standing(p, widget.now()),
            words: 'If you have not chatted before, your first message waits in their requests until they accept.',
          ),
      ],
    );
  }
}

/// Your own link and QR code (`/v1/me/link`): share it, copy it, or
/// replace it (the old one stops working).
class MyPersonLinkScreen extends StatefulWidget {
  const MyPersonLinkScreen({super.key, required this.auth});
  final Auth auth;

  @override
  State<MyPersonLinkScreen> createState() => _MyPersonLinkScreenState();
}

class _MyPersonLinkScreenState extends State<MyPersonLinkScreen> {
  PersonLink? _link;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final l = await widget.auth.api.myPersonLink();
      if (mounted) setState(() => (_link = l, _error = null));
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.status == 503 ? 'Links can’t be made right now. Try again later.' : e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _replace() async {
    final yes = await askSure(
      context,
      title: 'Replace your link?',
      body: 'Your old link and QR code stop working. People who already chat with you are not affected.',
      ok: 'Replace link',
      danger: true,
      icon: 'b-link',
      cancel: 'Keep it',
    );
    if (!yes) return;
    setState(() => _busy = true);
    try {
      final l = await widget.auth.api.newPersonLink();
      if (!mounted) return;
      setState(() => _link = l);
      showTkToast(context, 'Your new link is ready');
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  /// On the green, the QR code to show and the link, with Share and Copy;
  /// what it does under them, and Replace as a row.
  Widget _page(BuildContext context) {
    final l = _link;
    return TkPageScreen(
      title: 'Your link',
      hero: l == null
          ? null
          : LinkOnGreen(
              title: 'Chat with me\non Taskiem',
              url: l.url,
              qr: l.qr,
              qrSays: 'Your QR code',
              code: l.code,
              transport: widget.auth.transport,
              line: 'Scanned with a phone’s camera, it opens a chat with you.',
            ),
      children: [
        if (_error != null) TkNotLoaded('Couldn’t load your link', why: _error!, onTry: _load),
        if (l == null && _error == null) const TkLoading(label: 'Loading…'),
        if (l != null) ...[
          TkQuiet(l.words.isEmpty ? 'People who open your link or scan your QR code can chat with you, without your number.' : l.words),
          TkSection(
            inset: 56,
            children: [TkListRow(title: _busy ? 'Replacing…' : 'Replace the link', sub: 'The old one stops working', icon: 'b-swap', trailing: const TkGoes(), onTap: _busy ? null : _replace)],
          ),
        ],
      ],
    );
  }
}

/// A link on a page's green (Your link, a group's): what it is for, its QR
/// code to show, the link itself, Share and Copy.
class LinkOnGreen extends StatelessWidget {
  const LinkOnGreen({super.key, required this.title, required this.url, required this.qr, required this.qrSays, required this.code, required this.transport, this.line = ''});

  /// In two lines.
  final String title;
  final String url, qr, qrSays, code;

  /// Quiet, under the link.
  final String line;
  final Transport transport;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // One under the other when the words would not fit side by side.
    final stacked = MediaQuery.textScalerOf(context).scale(10) > 14;
    final share = TkCta(label: 'Share', icon: 'b-share', waits: false, onTap: () => stepOut(() => SharePlus.instance.share(ShareParams(text: url))));
    final copy = TkPineQuietCta(
      label: 'Copy',
      icon: 'b-copy',
      semantics: 'Copy the link',
      onTap: () async {
        await Clipboard.setData(ClipboardData(text: url));
        if (context.mounted) showTkToast(context, 'Link copied');
      },
    );
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Semantics(header: true, child: Text(title, semanticsLabel: title.replaceAll('\n', ' '), textAlign: TextAlign.center, style: tkOpenType(title, size: 26, lineHeight: 1.15, color: TkPine.white))),
          const SizedBox(height: 20),
          if (qr.isNotEmpty) Center(
            child: Semantics(
              label: qrSays,
              image: true,
              child: Container(
                padding: const EdgeInsets.all(17),
                decoration: BoxDecoration(color: t.qrGround, borderRadius: BorderRadius.circular(24)),
                child: ApiImage(key: ValueKey(code), transport: transport, path: '$qr${qr.contains('?') ? '&' : '?'}format=png', width: 196, height: 196),
              ),
            ),
          ),
          const SizedBox(height: 16),
          // Whole on its line, however long.
          FittedBox(fit: BoxFit.scaleDown, child: Text(url.replaceFirst(RegExp('^https?://'), ''), maxLines: 1, style: tkText(size: 16.5, weight: 650, lineHeight: 1.35, color: TkPine.white))),
          if (line.isNotEmpty) ...[const SizedBox(height: 5), TkEvenText(line, style: tkText(size: 14.5, lineHeight: 1.42, color: TkPine.soft))],
          const SizedBox(height: 22),
          if (stacked) ...[share, const SizedBox(height: 10), copy] else Row(children: [Expanded(child: share), const SizedBox(width: 12), Expanded(child: copy)]),
        ],
      ),
    );
  }
}

// --- Requests ---

/// Requests (§7): first messages from people you have not chatted with and
/// have not added. Opening one tells the sender nothing; in it, Accept,
/// Delete, or Block and report.
class PeopleRequestsScreen extends StatefulWidget {
  const PeopleRequestsScreen({super.key, required this.auth, required this.openChat, this.now = DateTime.now, this.live, this.openGroup});
  final Auth auth;
  final OpenPeopleChat openChat;

  /// Opens a group (an invite accepted); with it, the invites to groups
  /// show here too.
  final OpenGroup? openGroup;
  final DateTime Function() now;

  /// You's live connection (by default the one You holds): a request new,
  /// answered or deleted elsewhere reads the list again at once.
  final PeopleLive? live;

  @override
  State<PeopleRequestsScreen> createState() => _PeopleRequestsScreenState();
}

class _PeopleRequestsScreenState extends State<PeopleRequestsScreen> with Polling {
  List<PeopleChat>? _requests;
  String? _error;
  late final PeopleLive? _live = widget.live ?? PeopleLive.of(widget.auth);
  StreamSubscription<PeopleLiveEvent>? _events;
  Timer? _soon;
  final _slow = SlowWhileLive();

  @override
  void initState() {
    super.initState();
    _load();
    _events = _live?.events.listen((e) {
      final mine = _requests?.any((c) => c.id == e.chatId) == true;
      final about = switch (e) {
        PeopleLiveMessage(:final request) => request || mine,
        PeopleLiveChat() => true,
        PeopleLiveGone(:final id) => id == null || mine,
      };
      if (!about) return;
      _soon?.cancel();
      // Covered by a request opened: read once when it is on top again.
      _soon = Timer(const Duration(milliseconds: 300), () {
        if (mounted) readWhenSeen(_load);
      });
    });
    // Polled slowly as the fallback while the connection is not open.
    startPolling(const Duration(seconds: 10), () {
      if (_slow.due(_live)) _load();
    });
  }

  @override
  void dispose() {
    _events?.cancel();
    _soon?.cancel();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listPeopleRequests();
      if (mounted) setState(() => (_requests = r.requests, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _open(PeopleChat c) async {
    await widget.openChat(c.id);
    await _load();
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final list = _requests;
    final now = widget.now();
    return TkPageScreen(
      title: 'Message requests',
      onRefresh: _load,
      children: [
        if (widget.openGroup != null) GroupInvitesSection(auth: widget.auth, openGroup: widget.openGroup!, live: _live, now: widget.now),
        if (_error != null) list == null ? TkNotLoaded('Couldn’t load your requests', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (list == null && _error == null) const TkLoading(label: 'Loading…'),
        if (list != null && list.isEmpty) const TkEmpty(mark: 'b-chat', ring: true, title: 'No requests', line: 'First messages from people you don’t know wait here.'),
        if (list != null && list.isNotEmpty)
          TkSection(
            title: 'Requests',
            count: list.length,
            inset: 82,
            children: [
              for (final c in list)
                Padding(
                  padding: const EdgeInsets.only(left: 4),
                  child: ChatRow(
                  key: ValueKey('request ${c.id}'),
                  title: c.name,
                  letter: c.name,
                  avatar: PersonFace(name: c.name, transport: widget.auth.transport, photo: c.person?.photo, size: 54),
                  time: chatTime(c.lastAt, now),
                  preview: Text(c.last.isEmpty ? 'Wants to chat' : c.last, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 15, color: t.muted)),
                  unread: c.unread,
                  onTap: () => _open(c),
                  ),
                ),
            ],
          ),
        const TkQuiet('People you haven’t chatted with. They are not told you read their message unless you accept.'),
      ],
    );
  }
}
