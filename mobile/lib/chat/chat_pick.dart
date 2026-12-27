// Chats to send to (Forward to, Share with), as WhatsApp's: a page with the
// search fixed under the head, the recent chats first and the rest after,
// a round tick at each row's end, and the chosen names over a round Send
// at the bottom (docs/spec/mobile-app-look.md, "Forward to").

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../kit/icon.dart';
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/load_more.dart';
import '../kit/mobile.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkWrong;
import '../kit/page.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'people.dart' show PersonFace;

/// A chat to send to: its key (what the picker gives back), its name, a
/// short line ("Group · 6 members", "Archived"), its photo.
typedef PickChat = ({String key, String name, String sub, Object? photo, bool group});

/// How many of the newest chats are "Recent chats".
const recentChats = 5;

/// Opens a picker page built by [page]; what it pops is the answer.
Future<T?> openChatPick<T>(BuildContext context, Widget page) => Navigator.of(context).push<T>(TkRoute<T>(pageBuilder: (_, _, _) => page));

/// The page: [rows] newest first (null while loading), [picked] their
/// keys in the order chosen; [onMore] reads the next page while there is
/// one.
class ChatPickView extends StatefulWidget {
  const ChatPickView({
    super.key,
    required this.transport,
    required this.title,
    required this.what,
    required this.max,
    required this.rows,
    required this.picked,
    required this.onToggle,
    required this.onSend,
    this.error,
    this.onMore,
    this.empty = 'No chats with people yet',
    this.emptyLine = 'Start one from New chat on your Chats.',
    this.hint = 'Search a name or group',
    this.face,
    this.wrong,
    this.busy = false,
  });
  final Transport transport;
  final String title;

  /// What is sent ("Hi", "2 messages", a business's name), said in the
  /// bar at the bottom.
  final String what;
  final int max;
  final List<PickChat>? rows;
  final List<String> picked;
  final void Function(String key) onToggle;
  final VoidCallback onSend;
  final String? error;
  final Future<void> Function()? onMore;
  final String empty, emptyLine;

  /// The search box's words.
  final String hint;

  /// A chat's face, when it is not a person's or a group's (a business's
  /// logo).
  final Widget Function(PickChat c)? face;

  /// Why it could not be sent, over the bar at the bottom.
  final String? wrong;

  /// It is on its way: Send waits.
  final bool busy;

  @override
  State<ChatPickView> createState() => _ChatPickViewState();
}

class _ChatPickViewState extends State<ChatPickView> {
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

  Widget _row(PickChat c) {
    final on = widget.picked.contains(c.key);
    return Semantics(
      checked: on,
      child: TkListRow(
        title: c.name,
        sub: c.sub,
        face: widget.face?.call(c) ?? PersonFace(name: c.name, transport: widget.transport, photo: c.photo, size: 46),
        chevron: false,
        trailing: TkRoundTick(on),
        semanticsLabel: '${c.name}${c.group ? ', a group' : ''}${on ? ', chosen' : ''}',
        onTap: () => widget.onToggle(c.key),
      ),
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final rows = widget.rows;
    final q = _q.text.trim().toLowerCase();
    final found = rows == null || q.isEmpty ? rows : [for (final c in rows) if (c.name.toLowerCase().contains(q)) c];
    final byKey = {for (final c in rows ?? const <PickChat>[]) c.key: c};
    final names = [for (final k in widget.picked) ?byKey[k]?.name];
    final can = widget.picked.isNotEmpty && !widget.busy;
    final recent = found == null || q.isNotEmpty ? const <PickChat>[] : found.take(recentChats).toList();
    final rest = found == null ? const <PickChat>[] : (q.isNotEmpty ? found : found.skip(recentChats).toList());
    final foot = Row(
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                names.isEmpty ? (widget.max > 1 ? 'Choose up to ${widget.max} chats' : 'Choose a chat') : names.join(', '),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: tkText(size: 16, weight: 550, color: names.isEmpty ? t.muted : t.text),
              ),
              const SizedBox(height: 2),
              Text('“${widget.what}”', maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14, color: t.muted)),
            ],
          ),
        ),
        const SizedBox(width: 12),
        Semantics(
          button: true,
          enabled: can,
          label: 'Send',
          excludeSemantics: true,
          onTap: can ? widget.onSend : null,
          child: TapArea(
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: can ? widget.onSend : null,
              child: AnimatedContainer(
                duration: const Duration(milliseconds: 150),
                width: 56,
                height: 56,
                decoration: BoxDecoration(shape: BoxShape.circle, color: can ? t.primary : look.soft),
                child: Center(child: TkIcon('b-send', size: 25, stroke: 1.8, color: can ? t.primaryText : t.muted)),
              ),
            ),
          ),
        ),
      ],
    );
    return TkPageScreen(
      title: widget.title,
      under: TkSearchBox(controller: _q, hint: widget.hint, margin: const EdgeInsets.fromLTRB(20, 4, 20, 8)),
      foot: widget.wrong == null
          ? foot
          : Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(widget.wrong!)), foot],
            ),
      children: [
        if (widget.error case final e?) TkWrong(e),
        if (rows == null && widget.error == null) const TkLoading(label: 'Loading…'),
        if (rows != null && rows.isEmpty) TkEmpty(mark: 'b-chat', ring: true, title: widget.empty, line: widget.emptyLine),
        if (found != null && rows!.isNotEmpty && found.isEmpty) TkEmpty(mark: 'b-search', ring: true, title: 'Nothing matches', line: 'No chat has “${_q.text.trim()}”.'),
        if (recent.isNotEmpty) TkSection(title: 'Recent chats', inset: 66, children: [for (final c in recent) _row(c)]),
        if (rest.isNotEmpty) TkSection(title: q.isEmpty ? 'Other chats' : null, inset: 66, children: [for (final c in rest) _row(c)]),
        if (rows != null && widget.onMore != null) TkLoadMore(label: 'Show more chats', onMore: widget.onMore!),
      ],
    );
  }
}
