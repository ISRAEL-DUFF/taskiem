// A linked business's contact info, in the app's own look
// (docs/spec/mobile-app-look.md, "Contact info"), as a group's: the picture
// and name, how we trade, Search and Pin, what the business says about
// itself, its sales, starred messages, the latest media and files (all of
// them behind See all), Mute as a switch, Archive, and what cannot be undone
// last, in red.

import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import '../api/api.g.dart';
import '../kit/forms.dart' show TkSwitch;
import '../kit/icon.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_chats.dart' show TkSoftActions;
import '../kit/open_settings.dart' show TkEndWords, TkMeet;
import '../kit/page.dart';
import '../kit/round_actions.dart' show TkRoundAction;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'chats.dart' show ChatAvatar;
import 'conversation.dart' show ConversationData, meetAct;
import 'groups.dart' show askSure;
import 'meet.dart';
import 'my_chat.dart' show showReportSheet;
import 'people.dart' show PersonFace;
import 'search.dart' show sideRoute;
import 'words.dart';

/// Opens the conversation's contact info over it.
Future<void> showContactInfo(BuildContext context, {required ConversationData data, required VoidCallback onSearch, required ValueChanged<String> onJump, VoidCallback? onSales, VoidCallback? onBlocked}) {
  return Navigator.of(context).push<void>(sideRoute((context) => ContactInfoScreen(data: data, onSearch: onSearch, onJump: onJump, onSales: onSales, onBlocked: onBlocked), context));
}

class ContactInfoScreen extends StatefulWidget {
  const ContactInfoScreen({super.key, required this.data, required this.onSearch, required this.onJump, this.onSales, this.onBlocked});
  final ConversationData data;

  /// They were blocked here (the screen has closed): the chat goes too.
  final VoidCallback? onBlocked;

  /// The sales with them (Sales to them, or Purchases from them); none for
  /// whoever cannot read invoices.
  final VoidCallback? onSales;

  /// Search this conversation (the screen has closed).
  final VoidCallback onSearch;

  /// Go to a starred message (the screen has closed).
  final ValueChanged<String> onJump;

  @override
  State<ContactInfoScreen> createState() => _ContactInfoScreenState();
}

class _ContactInfoScreenState extends State<ContactInfoScreen> {
  List<LinkMessage>? _starred;
  LinkCard? _card;
  bool _busy = false;

  ConversationData get d => widget.data;

  @override
  void initState() {
    super.initState();
    d.starred().then((s) => mounted ? setState(() => _starred = s) : null);
    d.card().then((c) => mounted ? setState(() => _card = c) : null);
  }

  Future<void> _set(Map<String, dynamic> body, String done) async {
    if (_busy) return;
    setState(() => _busy = true);
    final why = await d.setting(body);
    if (!mounted) return;
    setState(() => _busy = false);
    showTkToast(context, why ?? done, error: why != null);
  }

  Future<void> _report(BusinessLink? link) => showReportSheet(
    context,
    name: d.current.name,
    send: (reason, note) async => (await d.api.reportLinkChat(link: d.current.link, body: ReportLinkChatRequest(reason: reason, note: note, consent: true))).said,
    next: link != null && link.state == 'active' && d.chats.manage ? (label: 'End link with ${link.name}', go: () => _end(link)) : null,
  );

  Future<void> _end(BusinessLink link) async {
    final yes = await askSure(
      context,
      title: 'End the link with ${link.name}?',
      body: 'What passed between you stays on both sides.',
      ok: 'End link',
      danger: true,
      face: link.name,
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    setState(() => _busy = true);
    final why = await d.chats.answer(link, 'end');
    if (!mounted) return;
    setState(() => _busy = false);
    showTkToast(context, why ?? 'Link ended', error: why != null);
  }

  /// Connect, Withdraw, Accept, or Block, which closes this and the chat.
  Future<void> _meet(String act) async {
    setState(() => _busy = true);
    final done = await meetAct(context, d, act);
    if (!mounted) return;
    setState(() => _busy = false);
    if (done && act == 'Block') {
      _close();
      widget.onBlocked?.call();
    }
  }

  void _close() => Navigator.of(context).pop();

  /// To a message of the chat, from here or from a page opened over it.
  void _jump(String id) {
    final here = ModalRoute.of(context);
    Navigator.of(context)
      ..popUntil((r) => r == here)
      ..pop();
    widget.onJump(id);
  }

  @override
  Widget build(BuildContext context) => TkOpen(
    child: ListenableBuilder(
      listenable: Listenable.merge([d.chats, d.sales, d.purchases]),
      builder: (context, _) => Semantics(container: true, explicitChildNodes: true, label: 'About ${d.current.name}', child: _page(context)),
    ),
  );

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = d.current;
    final link = d.link;
    final now = d.chats.now();
    final manage = d.chats.auth.can('chat.trade');
    final kept = (d.messages ?? const <LinkMessage>[]).where((m) => m.attachment != null).toList().reversed.toList();
    // Trading without a connection, and since when.
    final apart = c.connected == false;
    final linked = link != null && link.state == 'active';
    Widget said(String words) => Text(words, textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: t.muted));
    return TkPageScreen(
      title: 'Contact info',
      backLabel: 'Close contact info',
      children: [
        TkMeet(
          top: 12,
          face: ChatAvatar(name: c.name, logo: c.logo ? d.chats.logo(c.business) : null, size: 104, letterSize: 34),
          name: c.name,
          line: apart ? [notConnected, d.about?.firstWords(now) ?? ''].where((x) => x.isNotEmpty).join(' · ') : (link == null ? '' : roleLine(link.role)),
          children: [
            if (linked && link.answeredAt != null) said('Linked ${whenInWords(link.answeredAt!, now)}'),
            if (c.state != 'active') said(apart ? '$notTaking.' : 'The link has ended.'),
            Padding(
              padding: const EdgeInsets.only(top: 22),
              child: TkSoftActions(
                even: true,
                items: [
                  TkRoundAction(
                    label: 'Search',
                    icon: 'b-search',
                    onTap: () {
                      _close();
                      widget.onSearch();
                    },
                  ),
                  if (manage) TkRoundAction(label: c.pinned ? 'Unpin' : 'Pin', icon: 'pin', onTap: _busy ? null : () => _set({'pinned': !c.pinned}, c.pinned ? 'Unpinned' : 'Pinned')),
                ],
              ),
            ),
          ],
        ),
        if (_card case final card? when (card.area ?? '').isNotEmpty || (card.tagline ?? '').isNotEmpty || card.items.isNotEmpty) _About(card),
        TkPanel(
          inset: 56,
          children: [
            // Once its sales have answered: a row that would only fail is not shown.
            if (widget.onSales != null && (d.sales.value != null || d.purchases.value != null))
              TkListRow(title: 'Sales', icon: 'b-bag', trailing: TkEndWords(d.salesWords), onTap: widget.onSales),
            TkListRow(
              title: 'Starred messages',
              icon: 'b-star',
              trailing: TkEndWords(_starred == null ? '' : '${_starred!.length}'),
              onTap: switch (_starred) {
                null => null,
                final list => () => tkPush<void>(context, _StarredPage(list: list, data: d, onJump: _jump)),
              },
            ),
          ],
        ),
        if (kept.isNotEmpty)
          TkSection(
            title: 'Media and files',
            count: kept.length,
            onSeeAll: () => tkPush<void>(context, _MediaPage(kept: kept, data: d, onJump: _jump)),
            seeAllLabel: 'See all media and files',
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 6, 4, 6),
                child: LayoutBuilder(
                  builder: (context, box) {
                    final side = (box.maxWidth - 3 * 8) / 4;
                    return Row(
                      children: [
                        for (final (i, m) in kept.take(4).indexed) ...[
                          if (i > 0) const SizedBox(width: 8),
                          _Tile(m: m, data: d, side: side, onTap: () => _jump(m.id)),
                        ],
                      ],
                    );
                  },
                ),
              ),
            ],
          ),
        if (manage)
          TkPanel(
            inset: 56,
            children: [
              TkListRow(
                title: 'Mute',
                sub: 'No notifications for new messages',
                subLines: 2,
                icon: 'b-bell',
                trailing: TkSwitch(label: 'Mute notifications', on: c.muted, onChanged: _busy ? null : (_) => _set({'muted': !c.muted}, c.muted ? 'Unmuted' : 'Muted')),
              ),
              TkListRow(title: c.archived ? 'Unarchive this chat' : 'Archive this chat', titleLines: 2, icon: 'archive', chevron: false, onTap: _busy ? null : () => _set({'archived': !c.archived}, c.archived ? 'Unarchived' : 'Archived')),
              // Not connected: connecting (while no ask stands: its slip in
              // the chat answers one).
              if (apart && c.state == 'active' && d.chats.manage) ...[
                if ((c.connect ?? '').isEmpty) TkListRow(title: 'Connect with ${c.name}', titleLines: 2, icon: 'b-plus', chevron: false, onTap: _busy ? null : () => _meet('Connect')),
                if (c.connect == 'requested') TkListRow(title: 'Take back your ask to connect', titleLines: 2, icon: 'b-x', chevron: false, onTap: _busy ? null : () => _meet('Withdraw')),
                if (c.connect == 'asked_us') TkListRow(title: 'Accept and connect with ${c.name}', titleLines: 2, icon: 'b-plus', chevron: false, onTap: _busy ? null : () => _meet('Accept')),
              ],
            ],
          ),
        if (manage)
          TkPanel(
            inset: 56,
            children: [
              // Blocking, in End link's place while not connected.
              if (apart && c.state == 'active' && d.chats.manage) TkListRow(title: 'Block ${c.name}', titleLines: 2, icon: 'b-x-ring', danger: true, onTap: _busy ? null : () => _meet('Block')),
              TkListRow(title: 'Report ${c.name}', titleLines: 2, icon: 'b-alert', danger: true, onTap: _busy ? null : () => _report(link)),
              if (linked && !apart && d.chats.manage) TkListRow(title: 'End link with ${link.name}', titleLines: 2, icon: 'unlink', danger: true, onTap: _busy ? null : () => _end(link)),
            ],
          ),
      ],
    );
  }
}

/// What the business says about itself, what it sells and where.
class _About extends StatelessWidget {
  const _About(this.card);
  final LinkCard card;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 15, lineHeight: 1.45, color: t.muted);
    return Semantics(
      container: true,
      label: 'About the business',
      explicitChildNodes: true,
      child: TkSection(
        title: 'About',
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 2, 4, 6),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if ((card.tagline ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 4), child: Text(card.tagline!, style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
                if (card.items.isNotEmpty) Text('Sells ${card.items.take(5).map((it) => it.name).join(', ')}', style: quiet),
                if ((card.area ?? '').isNotEmpty) Text(card.area!, style: quiet),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// The chat's starred messages, whole, each opening the thread at it.
class _StarredPage extends StatelessWidget {
  const _StarredPage({required this.list, required this.data, required this.onJump});
  final List<LinkMessage> list;
  final ConversationData data;
  final ValueChanged<String> onJump;

  @override
  Widget build(BuildContext context) => TkOpen(
    child: Builder(
      builder: (context) => TkPageScreen(
        title: 'Starred messages',
        backLabel: 'Back to contact info',
        children: [
          if (list.isEmpty) const TkEmpty(mark: 'b-star', ring: true, title: 'Nothing starred in this chat', line: 'Open a message’s menu and choose Star.'),
          if (list.isNotEmpty) TkPanel(inset: 64, children: [for (final m in list) _row(context, m)]),
        ],
      ),
    ),
  );

  Widget _row(BuildContext context, LinkMessage m) {
    final t = TkTheme.tokens(context);
    final c = data.conv;
    final who = m.kind == 'taskiem' ? 'Taskiem' : (m.mine ? 'You' : c.name);
    final name = Text(who, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text));
    final when = Text(whenWords(m.createdAt, data.chats.now()), style: tkText(size: 13, lineHeight: 1.4, color: t.muted));
    return MergeSemantics(
      child: Semantics(
        button: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: () => onJump(m.id),
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 13),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                ExcludeSemantics(
                  child: switch (who) {
                    'Taskiem' => ClipOval(child: SvgPicture.asset('assets/brand/mark.svg', width: 46, height: 46)),
                    _ when m.mine => PersonFace(name: data.chats.auth.me?.tenantName ?? who, transport: data.chats.auth.transport, size: 46),
                    _ => ChatAvatar(name: c.name, logo: c.logo ? data.chats.logo(c.business) : null, size: 46, letterSize: 17),
                  },
                ),
                const SizedBox(width: 14),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      // The time at the line's end; under a long name, or
                      // with large text, a line of its own.
                      Wrap(alignment: WrapAlignment.spaceBetween, crossAxisAlignment: WrapCrossAlignment.center, spacing: 10, children: [name, when]),
                      const SizedBox(height: 2),
                      Text(replyLine(m, c.name), style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// One item as a square, as a group's (group_media.dart): a photo cropped to
/// fill it, or its icon and what it is on grey; it opens in the chat.
class _Tile extends StatelessWidget {
  const _Tile({required this.m, required this.data, required this.side, required this.onTap});
  final LinkMessage m;
  final ConversationData data;
  final double side;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final a = m.attachment!;
    final look = TkLook.of(context);
    final photo = a.kind == 'photo';
    final what = photo ? 'Photo' : (a.kind == 'voice' ? 'Voice note' : attachmentLabel(a));
    return Semantics(
      button: true,
      image: photo,
      label: '$what from ${m.mine ? 'you' : data.conv.name}, open in the chat',
      excludeSemantics: true,
      onTap: onTap,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(10),
          child: Container(
            width: side,
            height: side,
            color: look.soft,
            child: photo
                ? ListenableBuilder(
                    listenable: data.chats.files,
                    builder: (context, _) => switch (data.chats.files.of(m)) {
                      final f? => Image.memory(f.bytes, fit: BoxFit.cover, gaplessPlayback: true),
                      _ => const SizedBox.shrink(),
                    },
                  )
                : Padding(
                    padding: const EdgeInsets.all(6),
                    // At large text a little smaller, not over the square.
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      child: SizedBox(
                        width: side - 12,
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            TkIcon(a.kind == 'voice' ? 'b-mic' : 'b-file', size: 24, stroke: 1.8, color: look.icon),
                            const SizedBox(height: 4),
                            Text(what, maxLines: 1, overflow: TextOverflow.ellipsis, textAlign: TextAlign.center, style: tkText(size: 12, weight: 550, color: TkTheme.tokens(context).text)),
                          ],
                        ),
                      ),
                    ),
                  ),
          ),
        ),
      ),
    );
  }
}

/// Every photo of the chat, three to a row, then every voice note, played
/// here, and file, the newest first; a photo or a file opens in the chat.
class _MediaPage extends StatelessWidget {
  const _MediaPage({required this.kept, required this.data, required this.onJump});
  final List<LinkMessage> kept;
  final ConversationData data;
  final ValueChanged<String> onJump;

  @override
  Widget build(BuildContext context) {
    final photos = kept.where((m) => m.attachment!.kind == 'photo').toList();
    final rest = kept.where((m) => m.attachment!.kind != 'photo').toList();
    return TkOpen(
      child: Builder(
        builder: (context) => TkPageScreen(
          title: 'Media and files',
          backLabel: 'Back to contact info',
          children: [
            if (photos.isNotEmpty)
              TkSection(
                title: 'Photos',
                children: [
                  Padding(
                    padding: const EdgeInsets.fromLTRB(4, 6, 4, 6),
                    child: LayoutBuilder(
                      builder: (context, box) => Wrap(
                        spacing: 6,
                        runSpacing: 6,
                        children: [for (final m in photos) _Tile(m: m, data: data, side: (box.maxWidth - 2 * 6) / 3, onTap: () => onJump(m.id))],
                      ),
                    ),
                  ),
                ],
              ),
            if (rest.isNotEmpty) TkSection(title: 'Voice notes and files', inset: 56, children: [for (final m in rest) m.attachment!.kind == 'voice' ? _voice(context, m) : _file(m)]),
          ],
        ),
      ),
    );
  }

  String _who(LinkMessage m) => m.mine ? 'You' : data.conv.name;

  Widget _file(LinkMessage m) => TkListRow(
    title: attachmentLabel(m.attachment!),
    titleLines: 2,
    sub: '${_who(m)} · ${fileSize(m.attachment!.size)}',
    subLines: 2,
    icon: 'b-file',
    trailing: TkEndWords(listTime(m.createdAt, data.chats.now())),
    semanticsLabel: '${attachmentLabel(m.attachment!)}, ${fileSize(m.attachment!.size)}, from ${m.mine ? 'you' : data.conv.name}, open in the chat',
    onTap: () => onJump(m.id),
  );

  Widget _voice(BuildContext context, LinkMessage m) {
    final quiet = tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 13),
      child: LayoutBuilder(
        builder: (context, box) => Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            VoicePlayer(m: m, files: data.chats.files, label: m.mine ? 'Your voice note' : 'Voice note from ${data.conv.name}', width: box.maxWidth),
            const SizedBox(height: 4),
            Wrap(alignment: WrapAlignment.spaceBetween, spacing: 10, children: [Text(_who(m), style: quiet), Text(whenWords(m.createdAt, data.chats.now()), style: quiet)]),
          ],
        ),
      ),
    );
  }
}
