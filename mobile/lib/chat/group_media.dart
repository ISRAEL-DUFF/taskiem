// A chat's media and files: a group's (docs/spec/people-chatting-5b.md A,
// "Group info screen: … media"; GET /v1/me/groups/{id}/media) and, since
// P5, a person's (GET /v1/me/people/{id}/messages?media=1), in the app's own
// look (docs/spec/mobile-app-look.md): on the group's info, a section with
// the latest four as tiles and "See all"; behind it, every photo three to a
// row and every video, voice note and file a row, the newest first, older
// ones a page at a time. Only what you see of the group (your own time in
// it, none deleted for you or for everyone). Each opens at its place in
// the chat.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart' show ChatFiles, fileSize;
import 'door.dart' show doorFileMessage;
import 'group_chat.dart';
import 'people_chat.dart' show PeopleChatData;
import 'words.dart';

/// One photo, video, voice note or file, whichever chat it is in.
typedef MediaItem = ({String id, bool mine, String sender, ChatAttachment attachment, DateTime createdAt});

/// A page of a chat's media: null when it could not be read.
typedef MediaPage = ({List<MediaItem> items, bool more});

/// Where a chat's media comes from: its pages, its files, its clock.
class MediaSource {
  const MediaSource({required this.page, required this.files, required this.now});
  final Future<MediaPage?> Function({String? before}) page;
  final ChatFiles files;
  final DateTime Function() now;

  /// A group's media.
  factory MediaSource.group(GroupChatData d) => MediaSource(
    files: d.files,
    now: d.now,
    page: ({String? before}) async {
      final p = await d.media(before: before);
      return p == null ? null : (items: [for (final m in p.messages) (id: m.id, mine: m.mine, sender: m.sender, attachment: m.attachment!, createdAt: m.createdAt)], more: p.more);
    },
  );

  /// A person's media (the person info's, P5), the newest first.
  factory MediaSource.person(PeopleChatData d) => MediaSource(
    files: d.files,
    now: d.now,
    page: ({String? before}) async {
      try {
        final p = await d.api.peopleMessages(id: d.id, before: before, media: '1');
        return (
          items: [for (final m in p.messages.reversed) if (m.attachment != null) (id: m.id, mine: m.mine, sender: d.name, attachment: m.attachment!, createdAt: m.createdAt)],
          more: p.more,
        );
      } on Object {
        return null;
      }
    },
  );
}

/// What the item is, in words: a photo, a video, a voice note, or the
/// file's name.
String mediaWords(ChatAttachment a) {
  if (a.kind == 'photo') return 'Photo';
  if (a.kind == 'voice') return 'Voice note';
  if (a.type.startsWith('video/')) return 'Video';
  final n = a.name ?? '';
  return n.isEmpty ? 'File' : n;
}

String _icon(ChatAttachment a) => a.kind == 'voice' ? 'mic' : 'file';

/// The section on a chat's info: the latest four, and "See all".
class MediaSection extends StatefulWidget {
  const MediaSection({super.key, required this.source, required this.onJump});
  final MediaSource source;
  final ValueChanged<String> onJump;

  @override
  State<MediaSection> createState() => _MediaSectionState();
}

class _MediaSectionState extends State<MediaSection> {
  MediaPage? _page;

  @override
  void initState() {
    super.initState();
    unawaited(widget.source.page().then((p) => mounted ? setState(() => _page = p) : null));
  }

  @override
  Widget build(BuildContext context) {
    final p = _page;
    if (p == null || p.items.isEmpty) return const SizedBox.shrink();
    final latest = p.items.take(4).toList();
    return TkSection(
      title: 'Media and docs',
      onSeeAll: () => tkPush<void>(context, MediaScreen(source: widget.source, first: p, onJump: widget.onJump)),
      seeAllLabel: 'See all media and files',
      children: [
        Padding(
          padding: const EdgeInsets.all(12),
          child: LayoutBuilder(
            builder: (context, box) {
              final side = (box.maxWidth - 3 * 8) / 4;
              return Row(
                children: [
                  for (var i = 0; i < latest.length; i++) ...[
                    if (i > 0) const SizedBox(width: 8),
                    MediaTile(m: latest[i], files: widget.source.files, side: side, onTap: () => widget.onJump(latest[i].id)),
                  ],
                ],
              );
            },
          ),
        ),
      ],
    );
  }
}

/// One item as a square: a photo cropped to fill it, or its icon and what
/// it is on the card's grey.
class MediaTile extends StatelessWidget {
  const MediaTile({super.key, required this.m, required this.files, required this.side, required this.onTap});
  final MediaItem m;
  final ChatFiles files;
  final double side;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = m.attachment;
    final who = m.mine ? 'you' : m.sender;
    final Widget inner;
    if (a.kind == 'photo') {
      inner = ListenableBuilder(
        listenable: files,
        builder: (context, _) {
          final f = files.of(doorFileMessage(id: m.id, mine: m.mine, a: a, at: m.createdAt));
          return f == null ? ColoredBox(color: t.panel2) : Image.memory(f.bytes, fit: BoxFit.cover, gaplessPlayback: true);
        },
      );
    } else {
      inner = ColoredBox(
        color: t.panel2,
        child: Padding(
          padding: const EdgeInsets.all(6),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              TkIcon(_icon(a), size: 22, color: t.text),
              const SizedBox(height: 4),
              Text(mediaWords(a), maxLines: 1, overflow: TextOverflow.ellipsis, textAlign: TextAlign.center, style: tkText(size: 12, weight: 600, color: t.muted)),
            ],
          ),
        ),
      );
    }
    return Semantics(
      button: true,
      label: '${mediaWords(a)} from $who, open in the chat',
      excludeSemantics: true,
      child: GestureDetector(
        onTap: onTap,
        behavior: HitTestBehavior.opaque,
        child: SizedBox(width: side, height: side, child: ClipRRect(borderRadius: BorderRadius.circular(10), child: inner)),
      ),
    );
  }
}

/// Every photo, video, voice note and file of the chat, the newest first.
class MediaScreen extends StatefulWidget {
  const MediaScreen({super.key, required this.source, required this.onJump, this.first});
  final MediaSource source;
  final ValueChanged<String> onJump;

  /// The first page, when already read.
  final MediaPage? first;

  @override
  State<MediaScreen> createState() => _MediaScreenState();
}

class _MediaScreenState extends State<MediaScreen> {
  List<MediaItem>? _items;
  bool _more = false;
  bool _loading = false;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    final f = widget.first;
    if (f != null) {
      _items = [...f.items];
      _more = f.more;
    } else {
      unawaited(_reload());
    }
  }

  Future<void> _reload() async {
    final p = await widget.source.page();
    if (!mounted) return;
    setState(() {
      _failed = p == null;
      if (p != null) {
        _items = [...p.items];
        _more = p.more;
      }
    });
  }

  Future<void> _older() async {
    final items = _items;
    if (_loading || items == null || items.isEmpty) return;
    setState(() => _loading = true);
    final p = await widget.source.page(before: items.last.id);
    if (!mounted) return;
    setState(() {
      _loading = false;
      _failed = p == null;
      if (p != null) {
        _items = [...items, ...p.items];
        _more = p.more;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final items = _items;
    final photos = [...?items?.where((m) => m.attachment.kind == 'photo')];
    final rest = [...?items?.where((m) => m.attachment.kind != 'photo')];
    final now = widget.source.now();
    return TkScreen(
      title: 'Media and docs',
      onRefresh: _reload,
      children: [
        if (items == null && !_failed) const TkSkeleton(rows: 3, label: 'Loading the media…'),
        if (items == null && _failed) const TkSection(empty: 'The media can’t be read now. Pull to try again.'),
        if (items != null && items.isEmpty) const TkSection(empty: 'No photos, voice notes or files yet.'),
        if (photos.isNotEmpty)
          TkSection(
            title: 'Photos',
            children: [
              Padding(
                padding: const EdgeInsets.all(12),
                child: LayoutBuilder(
                  builder: (context, box) {
                    final side = (box.maxWidth - 2 * 8) / 3;
                    return Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: [for (final m in photos) MediaTile(m: m, files: widget.source.files, side: side, onTap: () => widget.onJump(m.id))],
                    );
                  },
                ),
              ),
            ],
          ),
        if (rest.isNotEmpty)
          TkSection(
            title: 'Videos, audio, docs',
            inset: 56,
            children: [
              for (final m in rest)
                TkListRow(
                  title: mediaWords(m.attachment),
                  sub: [m.mine ? 'You' : m.sender, fileSize(m.attachment.size), listTime(m.createdAt, now)].join(' · '),
                  icon: _icon(m.attachment),
                  square: m.attachment.kind == 'voice' ? look.teal : look.blue,
                  semanticsLabel: '${mediaWords(m.attachment)} from ${m.mine ? 'you' : m.sender}, open in the chat',
                  onTap: () => widget.onJump(m.id),
                ),
            ],
          ),
        if (_more) Center(child: TkTextButton(label: _loading ? 'Loading…' : 'Show older', onTap: _loading ? null : _older)),
      ],
    );
  }
}
