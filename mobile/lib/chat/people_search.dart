// Search across a person's own people chats, and their starred messages
// (docs/spec/people-chatting.md §6.2, §7; the server's As built, "stage 5a
// gaps, chat features": `GET /v1/me/people/search`, `GET
// /v1/me/people/starred`). Each found message opens its chat at it, older
// pages read until it is there, placed in the middle and flashed.
//
// The search runs on Taskiem's server over the person's own copies (people
// chats are kept by Taskiem, readable by its servers; not end-to-end
// encrypted). Nothing of a search is kept on the phone.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/load_more.dart';
import '../kit/mobile.dart';
import '../kit/open.dart' show TkOpen, tkStandOut;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWrong;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../theme/theme.dart';
import 'chats.dart' show ChatRow;
import 'my_chat.dart' show sayFailure;
import 'groups.dart' show groupLine;
import 'people.dart';
import 'words.dart';

/// Opens a people chat at one of its messages.
typedef OpenPeopleChatAt = Future<void> Function(String chatId, String messageId);

/// A found message: in a chat with a person ([person]) or in a group
/// ([group]).
class AnyFound {
  AnyFound.person(PeopleFound this.person) : group = null;
  AnyFound.group(GroupFound this.group) : person = null;
  final PeopleFound? person;
  final GroupFound? group;

  /// The chat's or the group's id.
  String get chatId => person?.chatId ?? group!.groupId;
  String get messageId => person?.message.id ?? group!.message.id;

  /// When it was starred, else sent: the merged lists' order.
  DateTime get at => person?.starredAt ?? group?.starredAt ?? person?.message.createdAt ?? group!.message.createdAt;
}

/// One source's page of found messages.
typedef SourcePage<T> = ({List<T> found, bool more, String? next});

/// People chats' pages and groups' pages read together and merged by
/// time (the newest first); a server without groups (404) gives none of
/// groups.
///
/// Only rows no older than the oldest row read so far of any source that
/// still has more are given: an older row of one source could otherwise
/// be shown above rows of another source not yet read (Show more would
/// put rows out of time order). The rest are held back until that source
/// has paged past them.
class FoundMerge {
  FoundMerge({required this.people, required this.groups});

  final Future<SourcePage<PeopleFound>> Function(String? before) people;
  final Future<SourcePage<GroupFound>> Function(String? before) groups;

  int _round = 0;
  List<AnyFound> _held = [];
  String? _pNext, _gNext;
  bool _pMore = false, _gMore = false;
  DateTime? _pOldest, _gOldest;

  Future<SourcePage<GroupFound>> _groupsOrNone(String? before) async {
    try {
      return await groups(before);
    } on ApiError catch (e) {
      if (e.status == 404) return (found: const <GroupFound>[], more: false, next: null);
      rethrow;
    }
  }

  /// The first page ([before] null), else the page after the last.
  Future<FoundPage> read(String? before) async {
    final round = before == null ? ++_round : _round;
    final first = before == null;
    final readPeople = first || (_pMore && _pNext != null);
    final readGroups = first || (_gMore && _gNext != null);
    final pr = readPeople ? await people(first ? null : _pNext) : null;
    final gr = readGroups ? await _groupsOrNone(first ? null : _gNext) : null;
    if (round != _round) return (found: const <AnyFound>[], more: false, next: null);
    if (first) {
      _held = [];
      _pOldest = _gOldest = null;
      _pMore = _gMore = false;
      _pNext = _gNext = null;
    }
    final pool = [..._held];
    if (pr != null) {
      final rows = pr.found.map(AnyFound.person).toList();
      pool.addAll(rows);
      for (final r in rows) {
        if (_pOldest == null || r.at.isBefore(_pOldest!)) _pOldest = r.at;
      }
      _pMore = pr.more && pr.next != null;
      _pNext = _pMore ? pr.next : null;
    }
    if (gr != null) {
      final rows = gr.found.map(AnyFound.group).toList();
      pool.addAll(rows);
      for (final r in rows) {
        if (_gOldest == null || r.at.isBefore(_gOldest!)) _gOldest = r.at;
      }
      _gMore = gr.more && gr.next != null;
      _gNext = _gMore ? gr.next : null;
    }
    // The frontier: the newest of the oldest rows of the sources with more.
    DateTime? frontier;
    for (final (more, oldest) in [(_pMore, _pOldest), (_gMore, _gOldest)]) {
      if (more && oldest != null && (frontier == null || oldest.isAfter(frontier))) frontier = oldest;
    }
    final shown = <AnyFound>[];
    final held = <AnyFound>[];
    for (final f in pool) {
      (frontier == null || !f.at.isBefore(frontier) ? shown : held).add(f);
    }
    _held = held;
    shown.sort((a, b) => b.at.compareTo(a.at));
    final more = _pMore || _gMore || _held.isNotEmpty;
    return (found: shown, more: more, next: more ? 'more' : null);
  }
}

/// Whether [q] can be searched: a word of two letters or more (the server
/// answers 400 otherwise).
bool searchable(String q) => q.trim().length <= 200 && RegExp(r'[\p{L}\p{N}]{2,}', unicode: true).hasMatch(q);

/// The words for a search that could not run: the server's own (too
/// fast, nothing to search for), or the network's.
String searchFailure(Object e) {
  if (e is ApiError && e.status == 429 && !e.body.containsKey('error')) return 'You are searching very fast. Wait a moment and try again.';
  return sayFailure(e);
}

/// One page of found messages (search or starred).
typedef FoundPage = ({List<AnyFound> found, bool more, String? next});

/// A list of found messages read a page at a time.
class FoundList extends ChangeNotifier {
  FoundList(this.read);

  /// Reads the page after [before] (null: the first).
  final Future<FoundPage> Function(String? before) read;

  List<AnyFound>? found;
  bool more = false;
  String? _next;
  String? error;
  bool busy = false;
  int _round = 0;
  bool _disposed = false;

  /// The first page, again.
  Future<void> load() async {
    final round = ++_round;
    busy = true;
    error = null;
    _changed();
    try {
      final p = await read(null);
      if (round != _round || _disposed) return;
      found = p.found;
      more = p.more;
      _next = p.next;
    } on Object catch (e) {
      if (round != _round || _disposed) return;
      error = searchFailure(e);
    }
    busy = false;
    _changed();
  }

  /// The page after the last read.
  Future<void> loadMore() async {
    final next = _next;
    if (!more || next == null || busy) return;
    final round = _round;
    busy = true;
    try {
      final p = await read(next);
      if (round != _round || _disposed) return;
      // Kept in time order (the newest first) as a whole.
      found = [...?found, ...p.found.where((f) => !(found ?? const []).any((g) => g.messageId == f.messageId))]..sort((a, b) => b.at.compareTo(a.at));
      more = p.more;
      _next = p.next;
    } on Object catch (e) {
      if (round == _round && !_disposed) error = searchFailure(e);
    }
    busy = false;
    _changed();
  }

  /// Nothing shown (the box emptied).
  void clear() {
    _round++;
    found = null;
    more = false;
    _next = null;
    error = null;
    busy = false;
    _changed();
  }

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

/// A found message's row: the chat's name, the words around what was
/// found (or the message's line) with the words of [query] picked out, and
/// when. In one chat, who wrote it in the chat's place.
class FoundRow extends StatelessWidget {
  const FoundRow({super.key, required this.f, required this.now, required this.transport, required this.onTap, this.showChat = true, this.query = ''});
  final AnyFound f;
  final DateTime now;
  final Transport transport;
  final VoidCallback onTap;
  final bool showChat;

  /// What was searched; none on the starred list.
  final String query;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final g = f.group;
    final p = f.person;
    final chat = g?.group.name ?? p!.chat.name;
    final photo = g != null ? g.group.photo : p!.chat.person?.photo;
    final mine = g?.message.mine ?? p!.message.mine;
    final id = g?.message.id ?? p!.message.id;
    final when = g?.message.createdAt ?? p!.message.createdAt;
    final who = mine ? 'You' : (g?.message.sender ?? chat);
    final snippet = (g?.snippet ?? p?.snippet) ?? '';
    final words = snippet.isNotEmpty ? snippet : (g != null ? groupLine(g.message) : peopleLine(p!.message));
    final where = !showChat ? '' : (g != null ? ' in the group $chat' : ' in your chat with $chat');
    return Semantics(
      label: 'Message from ${mine ? 'you' : who}$where: $words',
      button: true,
      excludeSemantics: true,
      child: ChatRow(
        key: ValueKey('found $id'),
        title: showChat ? chat : who,
        letter: chat,
        avatar: showChat || g == null
            ? PersonFace(name: showChat ? chat : who, transport: transport, photo: showChat || !mine ? photo : null, size: 54)
            // Who wrote it, in the one group searched.
            : PersonFace(name: who, transport: transport, size: 54),
        marks: showChat && g != null ? const [(label: 'Group', off: false)] : const [],
        time: chatTime(when, now),
        preview: Text.rich(
          TextSpan(
            text: showChat ? '$who: ' : '',
            children: [for (final x in highlight(words, query)) TextSpan(text: x.text, style: x.hit ? tkStandOut(t.text) : null)],
          ),
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          style: tkText(size: 15, lineHeight: 1.4, color: t.muted),
        ),
        onTap: onTap,
      ),
    );
  }
}

/// Search your people chats and groups ([chat]: only that chat; [group]:
/// only that group). With [onPick], a found message is given back (the
/// chat it is in jumps to it); else it is opened with [openAt] (a group's
/// with [openGroupAt]).
class PeopleSearchScreen extends StatefulWidget {
  const PeopleSearchScreen({super.key, required this.auth, this.openAt, this.openGroupAt, this.onPick, this.chat, this.group, this.chatName, this.now = DateTime.now, this.wait = const Duration(milliseconds: 400), this.query = ''});
  final Auth auth;

  /// Words already typed (You's Chats' search, which found no chat): searched
  /// as the page opens.
  final String query;
  final OpenPeopleChatAt? openAt;
  final OpenPeopleChatAt? openGroupAt;
  final ValueChanged<String>? onPick;
  final String? chat;
  final String? group;
  final String? chatName;
  final DateTime Function() now;

  /// How long typing rests before it is searched.
  final Duration wait;

  @override
  State<PeopleSearchScreen> createState() => _PeopleSearchScreenState();
}

class _PeopleSearchScreenState extends State<PeopleSearchScreen> {
  final _q = TextEditingController();
  // The words last searched, not the box's: Show more pages what is shown
  // even while new words are being typed (not yet searched).
  late final FoundList _list = FoundList((before) async {
    if (widget.group != null) {
      final r = await widget.auth.api.searchGroups(q: _searched, group: widget.group, before: before);
      return (found: r.results.map(AnyFound.group).toList(), more: r.more, next: r.next);
    }
    if (widget.chat != null) {
      final r = await widget.auth.api.searchPeople(q: _searched, chat: widget.chat, before: before);
      return (found: r.results.map(AnyFound.person).toList(), more: r.more, next: r.next);
    }
    return _merge.read(before);
  });
  late final _merge = FoundMerge(
    people: (b) async {
      final r = await widget.auth.api.searchPeople(q: _searched, before: b);
      return (found: r.results, more: r.more, next: r.next);
    },
    groups: (b) async {
      final r = await widget.auth.api.searchGroups(q: _searched, before: b);
      return (found: r.results, more: r.more, next: r.next);
    },
  );
  Timer? _soon;
  String _searched = '';

  @override
  void initState() {
    super.initState();
    _q.text = widget.query;
    _q.addListener(_typed);
    _typed();
  }

  @override
  void dispose() {
    _soon?.cancel();
    _q.dispose();
    _list.dispose();
    super.dispose();
  }

  void _typed() {
    final q = _q.text.trim();
    // Before the words are looked at: typed back to what was searched, the
    // search for what came between is not wanted.
    _soon?.cancel();
    if (q == _searched) return;
    if (!searchable(q)) {
      _searched = '';
      _list.clear();
      return;
    }
    _soon = Timer(widget.wait, () {
      if (!mounted) return;
      _searched = q;
      _list.load();
    });
  }

  Future<void> _open(AnyFound f) async {
    final pick = widget.onPick;
    if (pick != null) {
      Navigator.of(context).pop();
      return pick(f.messageId);
    }
    await (f.group != null ? widget.openGroupAt : widget.openAt)?.call(f.chatId, f.messageId);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final one = widget.chat != null || widget.group != null;
    return ListenableBuilder(
      listenable: _list,
      builder: (context, _) {
        final found = _list.found;
        final q = _q.text.trim();
        return TkPageScreen(
          title: widget.group != null ? 'Search this group' : (one ? 'Search this chat' : 'Search chats with people'),
          under: TkSearchBox(
            key: const ValueKey('people-search'),
            controller: _q,
            hint: 'Words, a file’s name, a place…',
            label: widget.group != null ? 'Search the group ${widget.chatName ?? ''}' : (one ? 'Search your chat with ${widget.chatName ?? 'them'}' : 'Search your chats with people and groups'),
            margin: const EdgeInsets.fromLTRB(20, 4, 20, 8),
          ),
          children: [
            if (!one && q.isEmpty)
              TkSection(
                inset: 56,
                children: [
                  TkListRow(
                    title: 'Starred messages',
                    sub: 'Messages you starred, in every chat with people and group',
                    subLines: 2,
                    icon: 'b-star',
                    trailing: const TkGoes(),
                    onTap: () => tkPush<void>(context, PeopleStarredScreen(auth: widget.auth, openAt: widget.openAt ?? (_, _) async {}, openGroupAt: widget.openGroupAt, now: widget.now)),
                  ),
                ],
              ),
            if (q.isNotEmpty && !searchable(q)) const TkQuiet('Type a word of two letters or more.'),
            if (_list.error != null) TkWrong(_list.error!),
            if (found == null && _list.busy) const TkLoading(label: 'Searching…'),
            if (found != null && found.isEmpty) const TkEmpty(mark: 'b-search', ring: true, title: 'Nothing found', line: 'No message has those words. Try the start of a word.'),
            if (found != null && found.isNotEmpty) _FoundRows([for (final f in found) FoundRow(f: f, now: widget.now(), transport: widget.auth.transport, showChat: !one, query: _searched, onTap: () => _open(f))]),
            if (found != null && _list.more) TkLoadMore(label: 'Show more', onMore: _list.loadMore),
            const TkQuiet('Search runs on Taskiem’s servers, over your own copy of your chats. Nothing you search for is kept.'),
          ],
        );
      },
    );
  }
}

/// Found rows on the page, the line between them under their words.
class _FoundRows extends StatelessWidget {
  const _FoundRows(this.rows);
  final List<Widget> rows;

  @override
  Widget build(BuildContext context) => TkPanel(inset: 74, children: [for (final r in rows) Padding(padding: const EdgeInsets.only(left: 4), child: r)]);
}

/// Your starred messages across your people chats, the most recently
/// starred first; each opens its chat at it.
class PeopleStarredScreen extends StatefulWidget {
  const PeopleStarredScreen({super.key, required this.auth, required this.openAt, this.openGroupAt, this.now = DateTime.now});
  final Auth auth;
  final OpenPeopleChatAt openAt;

  /// Opens a group at a starred message of it.
  final OpenPeopleChatAt? openGroupAt;
  final DateTime Function() now;

  @override
  State<PeopleStarredScreen> createState() => _PeopleStarredScreenState();
}

class _PeopleStarredScreenState extends State<PeopleStarredScreen> {
  late final FoundList _list = FoundList(
    FoundMerge(
      people: (b) async {
        final r = await widget.auth.api.starredPeople(before: b);
        return (found: r.starred, more: r.more, next: r.next);
      },
      groups: (b) async {
        final r = await widget.auth.api.starredGroups(before: b);
        return (found: r.starred, more: r.more, next: r.next);
      },
    ).read,
  );

  @override
  void initState() {
    super.initState();
    _list.load();
  }

  @override
  void dispose() {
    _list.dispose();
    super.dispose();
  }

  Future<void> _open(AnyFound f) async {
    if (f.group != null) {
      await widget.openGroupAt?.call(f.chatId, f.messageId);
    } else {
      await widget.openAt(f.chatId, f.messageId);
    }
    // Unstarred in the chat: gone from here too.
    if (mounted) await _list.load();
  }

  @override
  Widget build(BuildContext context) => TkOpen(
    child: ListenableBuilder(
      listenable: _list,
      builder: (context, _) {
        final found = _list.found;
        return TkPageScreen(
          title: 'Starred messages',
          onRefresh: _list.load,
          children: [
            if (_list.error != null) found == null ? TkNotLoaded('Couldn’t load your starred messages', why: _list.error!, onTry: _list.load) : TkWrong(_list.error!),
            if (found == null && _list.error == null) const TkLoading(label: 'Loading…'),
            if (found != null && found.isEmpty) const TkEmpty(mark: 'b-star', ring: true, title: 'No starred messages', line: 'Hold a message in a chat or a group and choose Star to keep it here.'),
            if (found != null && found.isNotEmpty) _FoundRows([for (final f in found) FoundRow(f: f, now: widget.now(), transport: widget.auth.transport, onTap: () => _open(f))]),
            if (found != null && _list.more) TkLoadMore(label: 'Show more', onMore: _list.loadMore),
          ],
        );
      },
    ),
  );
}
