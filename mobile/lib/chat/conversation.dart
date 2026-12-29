// A conversation with a linked business: the web's ConversationPane
// (web/src/pages/Conversation.tsx, ChatHead.tsx, ChatStream.tsx,
// BubbleShell.tsx, ChatComposer.tsx), drawn the same at a phone's width:
// the head, the thread on the chat's wallpaper with its days, where the
// unread begin and the bubbles, and the box to write in.

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/sound.dart';
import '../api/transport.dart';
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show errorWords;
import '../kit/motion.dart';
import 'attach_tray.dart' show AttachColour, AttachItem;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/photo_bubble.dart';
import '../kit/modal.dart';
import '../kit/slip.dart' show TkSlipClip, TkSlipFrame;
import 'groups.dart' show askSure;
import '../kit/mobile.dart' show TkListRow, TkPanel, TkSection, afterSlideIn, tkInitials;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/open_settings.dart' show TkEndWords;
import 'chat_pick.dart' show ChatPickView, openChatPick;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'link_preview.dart' show ComposerPreview, LinkPreviewCard, LinkTapsOwner, linkSpans;
import 'claims.dart' show claimAnswers, claimLines, claimPill, openConfirmClaim, openDeclineClaim;
import 'cards.dart';
import 'menu_card.dart' show MenuCard, MenuMessage, formOf, runActionHere;
import 'chat_link_page.dart' show showCustomersSheet;
import 'chats.dart';
import 'availability_sheet.dart' show showAvailabilitySheet;
import 'book_sheet.dart' show bookLine, linkServices, showBookSheet;
import 'money_sheets.dart' show InvoiceAdd;
import 'business_shop.dart';
import 'order_decide.dart' show askTradeOrderCard;
import 'order_pay.dart';
import 'order_pay_words.dart';
import 'order_sheet.dart';
import 'shop.dart' show openShopOf;
import 'bills_page.dart' show openBill;
import 'diary_fold.dart';
import 'diary_mark.dart' show DiaryMark;
import 'pay_diary.dart' show PayDiaryLine;
import 'pay_chip.dart' show PayChip, mayHoldAccount, mayPayFromMessages;
import 'bill_pay_now.dart' show BillsLive, payBillFromWallet;
import 'pay_transfer.dart' show BillTransferSource, TransferLive, payBill;
import 'receipts.dart' show CreditCardView, ReceiptCardView, openCreditPage, openDocPdf, openReceiptPage, receiptVoidWords;
import 'invoices_page.dart' show openInvoice;
import 'purchases_page.dart' show openPurchase;
import 'statement_page.dart' show openStatement;
import 'tool_forms.dart' show toolDetail;
import '../app/store.dart' show KeptOut;
import '../kit/sheet.dart' show TkCta, TkSheet;
import 'doc_slip.dart';
import 'composer.dart';
import 'edits.dart';
import 'sell_sheet.dart' show showHandoverSheet, showSellSheet;
import 'tool_sheet.dart';
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'trade_orders_page.dart' show openTradeOrder;
import 'tools.dart';
import 'tools_panel.dart';
import 'thread.dart';
import 'unsent.dart' show NotSent, NotSentMark;
import 'live.dart';
import 'meet.dart';
import 'menu.dart';
import 'quote.dart';
import 'ref_card.dart';
import 'contact.dart';
import 'live_card.dart';
import 'explore.dart' show showExploreCard;
import 'saved_card.dart' show SavedCardView, askShare, saveSavedCard;
import 'saved_picks.dart';
import 'tag_box.dart';
import 'tags.dart';
import 'search.dart';
import 'words.dart';
import 'save_as.dart' show photoAccountItems, saveFromWords, saveNamed;
import 'saved_files.dart' show attachSavedFile;
import 'pay_collect.dart' show PayListBar;
import 'sales.dart' show SalesWith, movesSales, openSales, salesNote;
import 'tool_in_box.dart' show ToolFindsUnder, ToolOpens;
import 'tools_tray.dart' show ToolsFind, ToolsTray, ToolsTrayState, TrayTools;
import '../school/results_sheets.dart' show uploadChatSheet;
import '../school/results_words.dart' show ResultsCan, isSheetName;

/// Conversation.tsx PAGE: a page of messages.
const _page = 50;

/// Conversation.tsx EVERY_MS: how often what is newer is asked for.
const _every = Duration(seconds: 3);

/// A message of ours on its way (lib/outbox.ts): shown at once with a clock,
/// then the server's copy takes its place; if it cannot be sent it shows as
/// not sent, with Retry and Delete. Its client id makes a retry the same
/// message to the server, never a second one.
class Outgoing {
  Outgoing(this.clientId, this.body, this.at, {this.file, this.reply, this.tags = const [], this.preview, this.editOf, this.edits = 0});
  final String clientId;

  /// Its words: changed while it waits (Edit on a message not yet sent).
  String body;
  final DateTime at;

  /// An edit of one of our messages, not a new one (chat-previews-and-
  /// editing.md §3.3): its id, and the count of edits it had when edited.
  final String? editOf;
  final int edits;

  /// The link's card shown in the box ({id}) or closed (false), as it is
  /// sent; null: the server makes it.
  final Object? preview;

  /// The things and businesses it tags (a message of words only).
  final List<SendLinkMessageRequestMentionsItem> tags;

  /// The message it answers (quoted).
  final LinkMessage? reply;

  /// A photo, PDF or voice note going with it (the body its caption).
  final PickedFile? file;
  bool failed = false;
  String? error;

  /// On its way to the server now.
  bool sending = false;

  /// As the phone keeps it until it is sent (lib/app/store.dart).
  KeptOut kept(String conv) => (
    id: clientId,
    conv: conv,
    at: at,
    json: {
      'text': body,
      if (reply != null) 'reply': reply!.toJson(),
      if (tags.isNotEmpty) 'tags': [for (final t in tags) t.toJson()],
      if (file != null) 'file': {'name': file!.name, 'type': file!.type},
      'preview': ?preview,
      if (editOf != null) 'edit': {'message': editOf, 'edits': edits},
    },
    file: file?.bytes,
  );

  /// One kept from before (the app closed before it went).
  static Outgoing fromKept(KeptOut k) {
    final j = k.json;
    final f = j['file'] is Map ? (j['file'] as Map).cast<String, dynamic>() : null;
    final edit = j['edit'] is Map ? (j['edit'] as Map).cast<String, dynamic>() : null;
    return Outgoing(
      k.id,
      j['text'] as String? ?? '',
      k.at,
      editOf: edit?['message'] as String?,
      edits: (edit?['edits'] as num?)?.toInt() ?? 0,
      reply: j['reply'] is Map ? LinkMessage.fromJson((j['reply'] as Map).cast<String, dynamic>()) : null,
      tags: [for (final t in (j['tags'] as List? ?? const [])) SendLinkMessageRequestMentionsItem.fromJson((t as Map).cast<String, dynamic>())],
      preview: j['preview'],
      file: f == null || k.file == null
          ? null
          : PickedFile(bytes: k.file!, name: f['name'] as String? ?? 'file', type: f['type'] as String? ?? 'application/octet-stream'),
    );
  }
}

/// linkchat.ts Quote: a message as the one answering it quotes it.
LinkMessageReply quoteOf(LinkMessage m) => LinkMessageReply.fromJson({
  'pair_id': m.id,
  'mine': m.mine,
  'kind': m.kind,
  'body': ?m.body,
  if (m.card != null) 'card': m.card!.toJson(),
  if (m.attachment != null) 'attachment': m.attachment!.toJson(),
});

/// A message of the thread: the server's, or one of ours not yet sent.
class ThreadMessage {
  ThreadMessage(this.m, {this.out});
  final LinkMessage m;
  final Outgoing? out;
  String get id => m.id;
}

/// What is done about not being connected with a chat's business (its
/// slips, contact info): Connect, Withdraw, Accept, Not now, Block; the
/// chats read again after. True once done.
Future<bool> meetAct(BuildContext context, ConversationData d, String act) async {
  final t = d.chats.auth.transport;
  final link = d.conv.link, name = d.conv.name;
  final Future<bool> doing = switch (act) {
    'Connect' => askToConnect(context, t, business: d.conv.business, name: name, buying: d.supplier).then((x) => x != null),
    'Block' => blockBusiness(context, t, link: link, name: name),
    _ => answerConnect(context, t, link: link, name: name, answer: switch (act) { 'Withdraw' => 'cancel', 'Accept' => 'accept', _ => 'decline' }),
  };
  final done = await doing;
  if (done) {
    await d.chats.load();
    // The line both sides have once connected.
    if (act == 'Accept') unawaited(d.pull().catchError((Object _) {}));
  }
  return done;
}

/// What a conversation shows, loaded and followed as the web's pane does.
class ConversationData extends ChangeNotifier {
  ConversationData(this.chats, this.conv, {this.follow = true, this.focus});

  /// Opened at this message (a search's hit, a starred message).
  final String? focus;

  /// Away from the newest page: what is newer is not followed until the
  /// reader goes back to it ([toLatest]).
  bool detached = false;

  /// Where the thread is placed: changed each time it is opened afresh.
  int epoch = 0;

  /// The message the thread was last opened at.
  String? openedAt;

  final ChatsData chats;
  final LinkConversation conv;

  /// Asks for what is newer every few seconds (off in tests).
  final bool follow;

  TaskiemApi get api => chats.api;

  /// Undefined while loading; oldest first.
  List<LinkMessage>? messages;
  final List<Outgoing> outbox = [];
  ({String id, int count})? unread;
  bool typing = false;
  bool hasOlder = false;
  String? error;
  Timer? _timer;
  Timer? _ticks;
  Timer? _readSoon;
  StreamSubscription<LiveEvent>? _liveSub;
  bool _disposed = false;

  ChatLive? get _live => chats.live;
  bool get _connected => _live?.connected == true;

  /// Typing: from the stream while connected, else as the messages said.
  bool get typingNow => _connected ? _live!.typing.contains(conv.link) : typing;

  /// We trade, not connected (the shop's prices, paid once accepted): no
  /// special prices, offers, paying later or statement between us.
  bool get unconnected => current.connected == false;

  /// What they are known by, read while not connected (meet.dart); kept
  /// with the chats, so the slip is there when the chat is opened again.
  LinkFacts? get about => chats.linkFacts[conv.link];
  bool _reading = false;
  bool _was = false;
  String _stands = '';

  /// Not connected: what they are known by is read; connected since: our
  /// own prices with them, in place of the shop's.
  void _meeting() {
    if (_disposed) return;
    final now = unconnected;
    if (_was && !now) unawaited(_tagSources());
    _was = now;
    // How we stand is part of the thread (its slips) and of its tools.
    final stands = '$now ${current.connect ?? ''} ${current.state} ${link?.requestedAt}';
    if (stands != _stands) {
      _stands = stands;
      _changed();
    }
    if (!now || about != null || _reading) return;
    _reading = true;
    LinkFacts.read(chats.auth.transport, conv.link).then((f) {
      chats.linkFacts[conv.link] = f;
      if (!_disposed) _changed();
    }, onError: (Object _) {
      // Read again with the next change.
    }).whenComplete(() => _reading = false);
  }

  /// The slips of a chat not connected, among its messages: at the start,
  /// who they are (a seller's) or that we are not connected (a buyer's);
  /// where it was made, an ask to connect, theirs or ours.
  List<ThreadMessage> _met(List<ThreadMessage> all) {
    final f = about;
    if (all.isEmpty || f == null || !unconnected || current.state != 'active' || detached) return all;
    final ask = current.connect ?? '';
    ThreadMessage slip(Meet what, DateTime at, {bool mine = false}) =>
        ThreadMessage(LinkMessage(id: 'meet-${what.name}', link: conv.link, mine: mine, kind: 'meet', body: what.name, createdAt: at));
    final out = [...all];
    if (ask.isNotEmpty) {
      final at = link?.requestedAt ?? all.last.m.createdAt;
      final after = out.indexWhere((x) => x.m.createdAt.isAfter(at));
      // Made before the messages read so far: with them, higher up.
      if (after != 0 || !hasOlder) out.insert(after < 0 ? out.length : after, slip(ask == 'requested' ? Meet.asked : Meet.asks, at, mine: ask == 'requested'));
    }
    if (!hasOlder && (!f.bought || ask.isEmpty)) out.insert(0, slip(f.bought ? Meet.buying : Meet.first, all.first.m.createdAt));
    return out;
  }

  /// The link's role, as the head says it (links.ts headLine).
  String? get headLine {
    if (unconnected) return notConnected;
    for (final l in chats.links) {
      if (l.id == conv.link) {
        return switch (l.role) {
          'supplier' => 'Your supplier · linked',
          'customer' => 'Buys from you · linked',
          _ => 'Supplies you and buys from you · linked',
        };
      }
    }
    return null;
  }

  /// They supply us (or we each supply the other): their Tools open on
  /// Buying; for one who only buys from us, on Selling.
  bool get supplier {
    // An ask to connect says how its asker sees it, not who buys.
    if (unconnected) return about?.bought ?? priceWhose == 'theirs';
    final role = chats.links.where((l) => l.id == conv.link).firstOrNull?.role;
    return role == null ? priceWhose == 'theirs' : role != 'customer';
  }

  List<ThreadMessage> get thread => _met(_said);

  List<ThreadMessage> get _said {
    // An edit on its way shows at once on its message, marked Edited.
    final editing = {for (final o in outbox) if (o.editOf != null && !o.failed) o.editOf!: o};
    return [
    for (final m in messages ?? const <LinkMessage>[])
      ThreadMessage(switch (editing[m.id]) {
        null => m,
        final o => LinkMessage.fromJson({...m.toJson(), 'body': o.body, 'edited_at': o.at.toUtc().toIso8601String(), 'edits': (m.edits ?? 0) + 1}),
      }),
    // Not after a window away from the newest page. A refused edit shows
    // as a note of its own, with Send as a new message.
    if (!detached)
      for (final o in outbox)
        if (o.editOf == null || o.failed)
        ThreadMessage(
          LinkMessage(
            id: 'local-${o.clientId}',
            link: conv.link,
            mine: true,
            kind: 'text',
            body: o.body.isEmpty ? null : o.body,
            attachment: o.file?.attachment,
            reply: o.reply == null ? null : quoteOf(o.reply!),
            createdAt: o.at,
          ),
          out: o,
        ),
  ];
  }

  /// The conversation's price list and whose it is ("ours" or "theirs");
  /// our own services and stock (chat tools, each only to those who may
  /// see it): what "@" and "#" offer, and what a tagged thing's card reads.
  List<PriceItem> priceList = const [];
  String priceWhose = '';
  List<StorefrontItem> services = const [];
  List<StockItem> stock = const [];

  /// What "/invoice" and "/order" offer: what is between us and them only.
  List<ChatRef> refs = const [];

  Future<void> _tagSources() async {
    if (!chats.loaded) await chats.load();
    final can = chats.auth.can;
    await Future.wait([
      () async {
        try {
          refs = (await api.linkChatRefs(link: conv.link)).refs;
        } on Object {
          // None offered.
        }
      }(),
      () async {
        try {
          final r = await api.linkChatItems(link: conv.link);
          priceList = r.items;
          priceWhose = r.whose ?? '';
        } on Object {
          // None offered.
        }
      }(),
      if (chats.chatTools && can('storefront.manage'))
        () async {
          try {
            services = (await api.getStorefrontServices()).items.where((x) => x.available).toList();
          } on Object {
            // None offered.
          }
        }(),
      if (chats.chatTools && can('table.read'))
        () async {
          try {
            stock = (await api.getStock()).items;
          } on Object {
            // No stock on the cards.
          }
        }(),
    ]);
    _changed();
  }

  DateTime? _typedAt;

  /// Conversation.tsx onType: we are typing, told to the other side (their
  /// "typing…") at most every 3 seconds. "/" (the tools) and "@Taskiem"
  /// (asking Taskiem) reach neither them, so they are not told.
  void typed(String words) {
    if (words.trim().isEmpty || _disposed) return;
    if (chats.chatTools && (words.startsWith('/') || RegExp(r'(^|[\s,(])@taskiem\b', caseSensitive: false).hasMatch(words))) return;
    final now = chats.now();
    final was = _typedAt;
    if (was != null && now.difference(was) <= const Duration(seconds: 3)) return;
    _typedAt = now;
    api.linkTyping(link: conv.link).catchError((Object _) {});
  }

  /// Offline: what shows is what the phone kept.
  bool offline = false;

  /// The messages and the unsent ones the phone kept: shown at once.
  void _restore() {
    final local = chats.local;
    if (local == null) return;
    try {
      final kept = [for (final j in local.messages(conv.link)) LinkMessage.fromJson(j)];
      if (kept.isNotEmpty && messages == null) {
        messages = kept;
        hasOlder = true;
        final unseen = kept.where((m) => !m.mine && m.readAt == null).toList();
        unread = unseen.isEmpty ? null : (id: unseen.first.id, count: unseen.length);
        epoch++;
      }
      for (final k in local.outbox(conv.link)) {
        if (outbox.any((o) => o.clientId == k.id)) continue;
        outbox.add(Outgoing.fromKept(k));
      }
    } on Object {
      // Kept by an older app, or damaged: the server's answer will do.
    }
    _changed();
  }

  /// What shows now, kept for next time (the newest, to the limit).
  void _keep() {
    final local = chats.local;
    final list = messages;
    if (local == null || list == null || detached) return;
    try {
      local.keepMessages(conv.link, [for (final m in list.length > 200 ? list.sublist(list.length - 200) : list) m.toJson()]);
    } on Object {
      // Not kept this time.
    }
  }

  /// What the box's tags offer (the screen asks once it has slid in).
  void openExtras() => unawaited(_tagSources());

  /// Opens at [focus], or at the newest page; then follows it.
  Future<void> open() async {
    if (focus == null) _restore();
    chats.openOutboxes.add(conv.link);
    chats.addListener(_meeting);
    _meeting();
    if (focus != null) {
      try {
        await openAt(focus!);
      } on Object {
        await openNewest();
      }
    } else {
      await openNewest();
    }
    // Closed before the first page came: nothing to follow.
    if (!follow || _disposed) return;
    _liveSub ??= _live?.events.listen(_onLive);
    _live?.addListener(_reschedule);
    _reschedule();
  }

  /// Conversation.tsx openAt: the page around a message, it in the middle;
  /// newer ones beyond the page leave the view away from the newest.
  Future<void> openAt(String id) async {
    final out = await api.linkMessages(link: conv.link, around: id, limit: '$_page');
    if (_disposed) return;
    final at = out.messages.indexWhere((m) => m.id == id);
    const half = _page ~/ 2;
    detached = at >= 0 && out.messages.length - at - 1 >= _page - half;
    hasOlder = at >= half;
    unread = null;
    error = null;
    messages = out.messages;
    if (!detached) _seen();
    _moments();
    openedAt = at >= 0 ? id : null;
    epoch++;
    _changed();
  }

  /// The conversation as the list has it now (pinned, muted, archived
  /// change as they are set).
  LinkConversation get current => chats.conversations.where((c) => c.link == conv.link).firstOrNull ?? conv;

  /// The link with this business (its role, when it was answered).
  BusinessLink? get link => chats.links.where((l) => l.id == conv.link).firstOrNull;

  /// Conversation.tsx settings: pinned, muted or archived set
  /// (PUT /v1/link-chats/{link}); the list read again. Null when done.
  Future<String?> setting(Map<String, dynamic> body) async {
    try {
      await chats.auth.transport.send('PUT', '/v1/link-chats/${Uri.encodeComponent(conv.link)}', body: body);
    } on Object catch (e) {
      return _say(e);
    }
    await chats.load();
    _changed();
    return null;
  }

  /// The business's card (area, what it sells) as its public page shows
  /// it: found by the same search, so only a business that may be found
  /// has one.
  Future<LinkCard?> card() async {
    try {
      final r = await api.searchLinks(q: conv.name);
      return r.results.where((c) => c.business == conv.business).firstOrNull;
    } on Object {
      return null;
    }
  }

  /// The messages starred in this conversation.
  Future<List<LinkMessage>> starred() async {
    try {
      return (await api.starredLinkMessages()).messages.where((m) => m.link == conv.link).toList();
    } on Object {
      return const [];
    }
  }

  /// The messages that say [q] (ChatSearch.tsx).
  Future<List<LinkMessage>> search(String q) async => (await api.linkMessages(link: conv.link, q: q)).messages;

  /// Conversation.tsx jumpToDay: the first message on [day] ("2026-11-04",
  /// a local day) or after it.
  Future<String?> firstOn(String day) async {
    final start = DateTime.parse('${day}T00:00:00');
    final before = start.subtract(const Duration(milliseconds: 1)).toUtc().toIso8601String();
    final out = await api.linkMessages(link: conv.link, after: before, limit: '1');
    return out.messages.firstOrNull?.id;
  }

  /// Conversation.tsx jump: to a message, flashed; in the thread already,
  /// placed there, else the page around it.
  Future<void> jump(String id) async {
    if (messages?.any((m) => m.id == id) ?? false) {
      openedAt = id;
      epoch++;
      _changed();
      return;
    }
    try {
      await openAt(id);
    } on Object {
      error = 'That message is no longer here.';
      _changed();
    }
  }

  /// Back to the newest page (the round button, away from it).
  Future<void> toLatest() => openNewest();

  /// The sales with this business (this side's: Sales to them, or
  /// Purchases from them; a link both ways, the sales to them), for the
  /// menu and Contact info.
  final sales = ValueNotifier<SaleTotals?>(null);

  /// A link both ways: the purchases from them (null otherwise).
  final purchases = ValueNotifier<SaleTotals?>(null);

  /// Whoever reads invoices sees them (GET /v1/link-chats/{link}/sales).
  bool get salesAllowed => chats.auth.can('invoice.read');

  /// They supply us and buy from us: the sales page has both sides.
  bool get twoWay => link?.role == 'both';

  /// The sales page's relation with them.
  SalesWith get salesWith => SalesWith.link(chats.auth, conv.link, twoWay: twoWay);

  /// The note after Sales: "14 · ₦486,500"; both ways, "2 sales ·
  /// 3 purchases" (only the sides with any).
  String get salesWords => salesNote(sales.value, bought: purchases.value, twoWay: twoWay);

  Future<void> readSales() async {
    if (!salesAllowed) return;
    if (twoWay) {
      final rel = salesWith;
      final both = await Future.wait([rel.onSide('seller').summary(), rel.onSide('buyer').summary()]);
      if (_disposed) return;
      // Not read (offline): the note as it was.
      if (both[0] != null) sales.value = both[0];
      if (both[1] != null) purchases.value = both[1];
      return;
    }
    final t = await SalesWith.link(chats.auth, conv.link).summary();
    // Not read (offline): the note as it was.
    if (!_disposed && t != null) sales.value = t;
  }

  /// Opens at the newest page, the first unread marked (lib/thread.ts firstUnread).
  Future<void> openNewest() async {
    try {
      final out = await api.linkMessages(link: conv.link);
      if (_disposed) return;
      detached = false;
      openedAt = null;
      error = null;
      epoch++;
      typing = out.typing ?? false;
      hasOlder = out.messages.length >= _page;
      final unseen = out.messages.where((m) => !m.mine && m.readAt == null).toList();
      unread = unseen.isEmpty ? null : (id: unseen.first.id, count: unseen.length);
      messages = out.messages.where((m) => !_gone.contains(m.id)).toList();
      offline = false;
      _seen();
      _moments();
      _keep();
      _changed();
      // Written while offline, kept: sent now.
      for (final o in [...outbox]) {
        if (!o.sending) unawaited(_send(o));
      }
      await _markRead(out.messages);
    } on ApiError catch (e) {
      error = e.message;
      _changed();
    } on Offline {
      if (messages != null) {
        // What the phone kept shows; said quietly.
        offline = true;
      } else {
        error = 'You’re offline. The conversation shows when you’re back online.';
      }
      _changed();
    }
  }

  bool _wasConnected = false;

  /// Conversation.tsx: what is newer every 3 seconds, the newest page again
  /// every 9 (our ticks, their reactions); while the stream is connected
  /// only every 15 and 30, to reconcile.
  void _reschedule() {
    if (_timer != null && _wasConnected == _connected) {
      _changed();
      return;
    }
    _wasConnected = _connected;
    _timer?.cancel();
    _ticks?.cancel();
    _timer = Timer.periodic(_connected ? _every * 5 : _every, (_) => pull().catchError((Object _) {}));
    _ticks = Timer.periodic(_connected ? _every * 10 : _every * 3, (_) => refresh().catchError((Object _) {}));
    _changed();
  }

  void _onLive(LiveEvent e) {
    if (e is LiveMessage && e.message.link == conv.link) {
      final m = e.message;
      // Not into a window away from the newest page: it would leave a gap.
      if (!detached) _merge([m]);
      // Ours, sent from here, told by the stream before the send's answer
      // came: the outbox's copy gives way to it.
      if (m.mine) {
        final i = outbox.indexWhere((o) => o.editOf == null && !o.failed && o.file == null && m.attachment == null && o.body == (m.body ?? '').trim());
        if (i >= 0) outbox.removeAt(i);
      }
      _changed();
      if (!m.mine && m.readAt == null) {
        // Read once for a burst of them.
        _readSoon?.cancel();
        _readSoon = Timer(const Duration(milliseconds: 400), () => _markRead([m]));
      }
    } else if (e is LiveGone && e.link == conv.link) {
      _gone.add(e.id);
      messages = messages?.where((x) => x.id != e.id).toList();
      chats.local?.dropMessage(conv.link, e.id);
      _changed();
    }
  }

  /// The newest page again: read marks and reactions change in place.
  Future<void> refresh() async {
    if (detached) return;
    final out = await api.linkMessages(link: conv.link);
    if (_disposed) return;
    _merge(out.messages);
    _changed();
  }

  /// What is newer than the newest we have; read while seen.
  Future<void> pull() async {
    if (detached) return;
    // The first read did not come: asked again, so the unread mark, what is
    // older and the words waiting to go come with it.
    if (messages == null) return openNewest();
    final last = messages?.isNotEmpty == true ? messages!.last.createdAt : null;
    final List<LinkMessage> got;
    final bool? typingNow;
    try {
      final out = await api.linkMessages(link: conv.link, after: last?.toUtc().toIso8601String());
      got = out.messages;
      typingNow = out.typing;
    } on Offline {
      if (!offline && !_disposed) {
        offline = true;
        _changed();
      }
      return;
    }
    if (_disposed) return;
    if (offline) {
      // Back: what was written meanwhile goes, and the newest page is read.
      offline = false;
      for (final o in [...outbox]) {
        if (!o.sending) unawaited(_send(o));
      }
      _changed();
    }
    final out = (messages: got, typing: typingNow);
    final was = typing;
    typing = out.typing ?? false;
    if (out.messages.isEmpty) {
      _seen();
      if (was != typing) _changed();
      return;
    }
    _merge(out.messages);
    // Opened offline: caught up, what comes from here is news.
    if (out.messages.length < _page) _seen();
    _changed();
    // A payment, receipt or order that came in: the menu's Sales note
    // read again.
    if (out.messages.any((m) => movesSales(m.card?.doc))) unawaited(readSales());
    await _markRead(out.messages);
    if (out.messages.length >= _page) await pull();
  }

  bool _loadingOlder = false;

  /// The page before the oldest shown (Conversation.tsx loadOlder).
  Future<void> older() async {
    final first = messages?.firstOrNull;
    if (first == null || _loadingOlder) return;
    _loadingOlder = true;
    try {
      final out = await api.linkMessages(link: conv.link, before: first.createdAt.toUtc().toIso8601String(), limit: '$_page');
      if (_disposed) return;
      if (out.messages.length < _page) hasOlder = false;
      _merge(out.messages);
      _changed();
    } on Object catch (e) {
      error = _say(e);
      _changed();
    } finally {
      _loadingOlder = false;
    }
  }

  /// A message the server wrote here for us (a note Taskiem left): shown
  /// at once.
  void arrived(LinkMessage m) {
    _merge([m]);
    _changed();
  }

  /// Deleted for us while the chat is open: a page asked for before that
  /// does not bring them back.
  final _gone = <String>{};

  void _merge(List<LinkMessage> add) {
    final byId = {for (final m in messages ?? const <LinkMessage>[]) m.id: m};
    for (final m in add) {
      if (_gone.contains(m.id)) continue;
      byId[m.id] = m;
    }
    messages = byId.values.toList()..sort((a, b) => a.createdAt.compareTo(b.createdAt));
    _moments();
    _keepSoon();
  }

  bool _keepQueued = false;

  /// Kept once for a burst of changes (at the end of this turn of work).
  void _keepSoon() {
    if (_keepQueued || chats.local == null) return;
    _keepQueued = true;
    scheduleMicrotask(() {
      _keepQueued = false;
      if (!_disposed) _keep();
    });
  }

  /// Our order accepted while the chat is open, to be paid now: the screen
  /// brings up the ways to pay, once.
  LinkDocCard? toPayNow;

  /// The message the burst is round (a good moment, for 900 ms).
  String? cheer;
  Timer? _cheerOff;
  DateTime? _openedNewest;

  /// The newest there was once the server's own were read (what the phone
  /// kept may be days old: what came since is no news).
  void _seen() => _openedNewest ??= messages?.lastOrNull?.createdAt ?? DateTime.utc(2000);
  final _told = <String>{};

  /// Conversation.tsx: news that arrives while the conversation is open,
  /// with chat tools: a sound (unless switched off) for an order or a
  /// payment, and a burst for a good moment. What was there already, or
  /// loads from further back, just shows.
  void _moments() {
    final all = messages;
    if (all == null || all.isEmpty) return;
    final opened = _openedNewest;
    if (opened == null || !chats.chatTools) return;
    bool fresh(LinkMessage m) => m.createdAt.isAfter(opened);
    final now = chats.now().toLocal();
    bool today(DateTime d) {
      final l = d.toLocal();
      return l.year == now.year && l.month == now.month && l.day == now.day;
    }

    bool order(LinkMessage m) => m.card?.event == 'ordered' || m.card?.event == 'auto_accepted';
    var firstOrder = !all.any((m) => !m.mine && order(m) && today(m.createdAt) && !fresh(m));
    var sounded = false;
    for (final m in all) {
      final card = m.card;
      if (card == null || !fresh(m) || !_told.add(m.id)) continue;
      // Our order just accepted, to be paid now, and nothing newer of it.
      if (card.doc == 'purchase' &&
          const {'accept', 'auto_accepted', 'change_accepted'}.contains(card.event) &&
          toPay(card.pay) &&
          card.pay!.by!.isAfter(chats.now()) &&
          !all.any((x) => x.card?.doc == 'purchase' && x.card!.reference == card.reference && x.createdAt.isAfter(m.createdAt))) {
        toPayNow = card;
      }
      if (isNews(card.event, m.mine, doc: card.doc) && chats.soundOn && !sounded) {
        sounded = true;
        unawaited(chime());
      }
      if (isGoodMoment(card.event, m.mine, firstOrder, doc: card.doc)) {
        cheer = m.id;
        _cheerOff?.cancel();
        _cheerOff = Timer(const Duration(milliseconds: 900), () {
          cheer = null;
          _changed();
        });
      }
      if (order(m)) firstOrder = false;
    }
  }

  Future<void> _markRead(List<LinkMessage> list) async {
    if (!list.any((m) => !m.mine && m.readAt == null)) return;
    try {
      await api.readLinkChat(link: conv.link);
      unawaited(chats.load());
    } catch (_) {
      // Read next time.
    }
  }

  /// Sent at once: it shows with a clock, then the server's copy takes its place.
  /// Sent at once with a clock; a file with its caption.
  Future<void> send(String text, {PickedFile? file, LinkMessage? reply, List<SendLinkMessageRequestMentionsItem> tags = const [], Object? preview}) async {
    final body = text.trim();
    if (body.isEmpty && file == null) return;
    final o = Outgoing(uuid4(), body, chats.now(), file: file, reply: reply, tags: file == null ? tags : const [], preview: file == null ? preview : null);
    // Sent from away from the newest page: back to it, where it shows.
    if (detached) unawaited(openNewest());
    outbox.add(o);
    // Kept until it has gone: closed, offline, it is sent later.
    chats.local?.keepOut(o.kept(conv.link));
    _changed();
    await _send(o);
  }

  /// Edits one of our messages (chat-previews-and-editing.md §3.3): shown
  /// at once, kept in the outbox like a message, so one made offline goes
  /// when the connection is back, after what was waiting before it.
  Future<void> edit(LinkMessage m, String text) async {
    final o = Outgoing(uuid4(), text.trim(), chats.now(), editOf: m.id, edits: m.edits ?? 0);
    outbox.add(o);
    chats.local?.keepOut(o.kept(conv.link));
    _changed();
    await _send(o);
  }

  /// Edits a message still waiting to send: the waiting copy changes, so
  /// one message goes, with the final words.
  void editWaiting(Outgoing o, String text) {
    if (o.sending) return;
    o.body = text.trim();
    chats.local?.keepOut(o.kept(conv.link));
    _changed();
  }

  /// A refused edit's words, sent as a new message.
  Future<void> sendAsNew(Outgoing o) async {
    discard(o);
    await send(o.body);
  }

  Future<void> retry(Outgoing o) async {
    o.failed = false;
    o.error = null;
    _changed();
    await _send(o);
  }

  void discard(Outgoing o) {
    outbox.remove(o);
    chats.local?.dropOut(o.clientId);
    _changed();
  }

  Future<void> _send(Outgoing o) async {
    if (o.sending || chats.disposed) return;
    o.sending = true;
    try {
      final f = o.file;
      final LinkMessage sent;
      if (o.editOf != null) {
        // PATCH /v1/link-chats/{link}/messages/{id}: the new words, and the
        // count of edits seen (409 when edited since elsewhere).
        sent = (await api.editLinkMessage(link: conv.link, id: o.editOf!, body: LinkMessageEdit(text: o.body, edits: o.edits))).message;
      } else if (f != null) {
        // POST /v1/link-chats/{link}/files: the file, its caption, the client id.
        final j = await chats.auth.transport.upload(
          '/v1/link-chats/${Uri.encodeComponent(conv.link)}/files',
          bytes: f.bytes,
          filename: f.name,
          type: f.type,
          fields: {'client_id': o.clientId, if (o.body.isNotEmpty) 'text': o.body, if (o.reply != null) 'reply_to': o.reply!.id},
        );
        sent = LinkMessage.fromJson((j as Map<String, dynamic>)['message'] as Map<String, dynamic>);
      } else {
        sent = (await api.sendLinkMessage(
          link: conv.link,
          body: SendLinkMessageRequest(text: o.body, clientId: o.clientId, replyTo: o.reply?.id, mentions: o.tags.isEmpty ? null : o.tags, preview: o.preview),
        )).message;
      }
      outbox.remove(o);
      chats.local?.dropOut(o.clientId);
      _merge([sent]);
      // Our own copy of what we sent: shown without fetching it back.
      if (f != null) chats.files.keep(sent.id, f.bytes, link: conv.link);
      unawaited(chats.load());
    } on ApiError catch (e) {
      o.failed = true;
      // lib/outbox.ts sendError; a refused edit says why, and its message
      // shows the server's words again.
      o.error = o.editOf != null
          ? editRefusal(e)
          : e.status == 429
          ? 'You are sending too fast. Wait a moment and tap Retry.'
          : (e.message.isEmpty ? 'It could not be sent.' : e.message);
      if (o.editOf != null && e.has('stale')) unawaited(openNewest());
    } on Offline {
      // Kept with its clock: it goes by itself when the connection is back.
      o.error = null;
      offline = true;
    } on Object {
      // Anything else (an answer that could not be read, say): the message
      // must not stay "sending" for ever. Retry sends the same client id,
      // so a message the server did keep is not sent twice.
      o.failed = true;
      o.error = 'It could not be sent.';
    } finally {
      o.sending = false;
    }
    _changed();
  }

  /// What went wrong with a reaction, a star or a deletion, said once.
  String? actionError;

  void _swap(LinkMessage m) {
    messages = messages?.map((x) => x.id == m.id ? m : x).toList();
    _keepSoon();
    _changed();
  }

  LinkMessage? _now(String id) => messages?.where((x) => x.id == id).firstOrNull;

  String _say(Object e) => e is ApiError ? e.message : 'You’re offline. Try again when you’re back online.';

  /// Our reaction given, or taken back when it is the same one; shown at
  /// once, and put back if the server says no.
  Future<void> react(LinkMessage m, String emoji) async {
    final was = _now(m.id) ?? m;
    final taking = was.reactions?.any((r) => r.mine == true && r.emoji == emoji) ?? false;
    _swap(changedMessage(was, reactions: toggleReaction(was.reactions, emoji, !taking)));
    try {
      final out = taking
          ? (await api.unreactLinkMessage(link: conv.link, id: m.id)).reactions
          : (await api.reactLinkMessage(
              link: conv.link,
              id: m.id,
              body: ReactLinkMessageRequest(emoji: emoji),
            )).reactions;
      _swap(changedMessage(_now(m.id) ?? was, reactions: out));
    } on Object catch (e) {
      _swap(changedMessage(_now(m.id) ?? was, reactions: was.reactions ?? const []));
      actionError = _say(e);
      _changed();
    }
  }

  /// Starred, or the star taken off: for this person alone.
  Future<void> star(LinkMessage m) async {
    final on = !(m.starred ?? false);
    _swap(changedMessage(_now(m.id) ?? m, starred: on));
    try {
      if (on) {
        await api.starLinkMessage(link: conv.link, id: m.id);
      } else {
        await api.unstarLinkMessage(link: conv.link, id: m.id);
      }
    } on Object catch (e) {
      _swap(changedMessage(_now(m.id) ?? m, starred: !on));
      actionError = _say(e);
      _changed();
    }
  }

  /// Deleted for us: our copy goes; they keep theirs. True once done.
  Future<bool> hide(LinkMessage m) async {
    try {
      await api.hideLinkMessage(link: conv.link, id: m.id);
      _gone.add(m.id);
      messages = messages?.where((x) => x.id != m.id).toList();
      chats.local?.dropMessage(conv.link, m.id);
      _changed();
      unawaited(chats.load());
      return true;
    } on Object catch (e) {
      actionError = _say(e);
      _changed();
      return false;
    }
  }

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    if (_keepQueued) _keep();
    _disposed = true;
    chats.removeListener(_meeting);
    chats.openOutboxes.remove(conv.link);
    _timer?.cancel();
    _ticks?.cancel();
    _cheerOff?.cancel();
    _readSoon?.cancel();
    _liveSub?.cancel();
    _live?.removeListener(_reschedule);
    sales.dispose();
    purchases.dispose();
    super.dispose();
  }
}

/// The conversation's screen.
class ConversationScreen extends StatefulWidget {
  const ConversationScreen({super.key, required this.data, this.onBack, this.onOpenDoc, this.pickers = const Pickers(), this.recorder, this.onOpenLink});

  final ConversationData data;
  final VoidCallback? onBack;

  /// A business tagged in a message: its conversation opened, by link.
  final ValueChanged<String>? onOpenLink;

  /// A card's document opened (View order, View invoice, Pay).
  final void Function(LinkDocCard card)? onOpenDoc;

  /// Where photos and PDFs come from, and the microphone (stand-ins in tests).
  final Pickers pickers;
  final Recorder? recorder;

  @override
  State<ConversationScreen> createState() => _ConversationScreenState();
}

class _ConversationScreenState extends State<ConversationScreen> {
  final _text = TextEditingController();

  /// A link typed: its card above the box (chat-previews-and-editing.md §2.1).
  late final _linkPreview = ComposerPreview(api: widget.data.chats.auth.api, transport: widget.data.chats.auth.transport, chat: 'link:${widget.data.conv.link}');

  /// The box to write in (a test hands it a file, as a picker would).
  final composerKey = GlobalKey<ComposerState>();
  late final CardActs _acts = CardActs(
    auth: widget.data.chats.auth,
    now: widget.data.chats.now,
    onDone: () => widget.data.pull(),
    // A document opens on its screen, or in its tool's sheet.
    onOpen: widget.onOpenDoc ?? _openDoc,
    // Pay on a bill's card: the ways to pay it, over the chat (a host
    // that opens documents itself opens it there).
    onPay: widget.onOpenDoc == null ? (card) => _pay(card.id ?? card.reference) : null,
    // The bill's two buttons (the drawing "Pay in the chat"): by transfer,
    // its card into the chat; from the wallet, the PIN sheet.
    bills: _bills,
    onTransfer: widget.onOpenDoc == null ? (card) => unawaited(_askTransfer(card.id ?? card.reference)) : null,
    onWallet: widget.onOpenDoc == null ? (card) => unawaited(_payWallet(card.id ?? card.reference)) : null,
    // An order to be paid now, and its money going back (order_pay.dart).
    onPayOrder: (card, way) => unawaited(_payOrder(card, way)),
    onConfirm: _confirmQuote,
    onAgain: () => _supplies ? (card) => unawaited(_orderAgain(card)) : null,
    onAddMoney: () => addMoneyForRefund(context, widget.data.chats.auth),
    onRefundSent: (card) async {
      final done = await markRefundSent(context, widget.data.chats.auth, order: card.id ?? card.reference, reference: card.reference, buyer: widget.data.conv.name);
      if (done) await widget.data.pull().catchError((Object _) {});
    },
    ask: (title, ok, {body, keep}) => askSure(context, title: title, body: body, ok: ok, cancel: keep ?? 'Not now', danger: true, icon: 'b-alert'),
    askAccept: (card, {note, onRead}) => askTradeOrderCard(
      context,
      widget.data.chats.auth,
      id: card.id ?? card.reference,
      who: widget.data.conv.name,
      reference: card.reference,
      kobo: card.amountKobo,
      agreed: card.deal != null,
      delivery: isDelivery(card),
      note: note,
      onRead: onRead,
    ),
    said: (words) {
      if (mounted) showTkToast(context, words);
    },
  );

  @override
  void initState() {
    super.initState();
    // The words left unsent here, back in the box.
    _text.text = widget.data.chats.draft(widget.data.conv.link);
    _words = _text.text;
    _text.addListener(_typed);
    widget.data.addListener(_accepted);
    if (widget.data.messages == null) widget.data.open();
    // The rest once it has slid in: the slide has the phone to itself.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) afterSlideIn(context, _extras);
    });
  }

  /// What the screen reads besides the messages: the tags' sources, and
  /// their services, for Book (ChatTools.tsx useLinkServices).
  void _extras() {
    if (!mounted) return;
    widget.data.openExtras();
    unawaited(widget.data.readSales());
    if (widget.data.chats.chatTools) {
      linkServices(widget.data.chats.auth.transport, widget.data.conv.link).then((s) {
        if (mounted) setState(() => _services = s);
      }, onError: (Object _) {});
    }
  }

  /// Their services, once read: Book shows only when they offer some.
  Map<String, dynamic>? _services;

  /// The bills this chat shows, read live (bill_pay_now.dart).
  late final BillsLive _bills = BillsLive(widget.data.chats.auth)..addListener(_billsChanged);

  void _billsChanged() {
    if (mounted) setState(() {});
  }

  /// Bumped after paying from the wallet: the transfer cards read again
  /// at once (a number closed).
  int _transferEpoch = 0;

  @override
  void dispose() {
    widget.data.removeListener(_accepted);
    _bills.dispose();
    _tags.dispose();
    _tools.dispose();
    _text.dispose();
    _linkPreview.dispose();
    _sel.dispose();
    super.dispose();
  }

  // The tools (ChatTools.tsx), about this business only: the tray under the
  // box, or "/" and a word (tools_tray.dart).
  late final _tools = ToolsController(chats: widget.data.chats, scope: widget.data.conv.link)..box = _text;

  final _tray = GlobalKey<ToolsTrayState>();

  TrayTools _trayTools() {
    final d = widget.data;
    final tiles = _tiles();
    return TrayTools(
      tools: _tools,
      onOpen: _openTool,
      lead: tiles.lead,
      extras: tiles.extras,
      trade: (supplier: d.supplier, onStatement: _tools.owes && !d.unconnected ? _statement : null),
      onHold: _holdTool,
    );
  }

  void _statement() {
    _tools.close();
    unawaited(openStatement(context, widget.data.chats.auth, widget.data.conv.link));
  }

  /// A topic's choices in the tray (menus-everywhere.md §4). One pressed is
  /// done through the Taskiem chat and its answer shown in a sheet; what
  /// Taskiem said stays here as a note only we see.
  Widget _topicRows(BuildContext context, ChatTopic topic, VoidCallback done) => MenuCard(
    auth: widget.data.chats.auth,
    menu: MenuMessage(topic: topic.id),
    open: true,
    tray: true,
    onDone: done,
    onAct: (a) => unawaited(_runAction(a.id, a.title, null)),
    onTool: (key, add) {
      final tool = _tools.toolsHere('').where((t) => t.key == key).firstOrNull;
      if (tool == null) return false;
      _openTool(tool);
      return true;
    },
    onPage: (_) => false,
    onForm: (reply, text) {
      final (id, values) = formOf(reply);
      unawaited(_runAction(id, text, values));
    },
  );

  Future<void> _runAction(String id, String title, Map<String, String>? values) async {
    _tools.close();
    final d = widget.data;
    await runActionHere(
      context,
      d.chats.auth,
      id,
      title,
      values,
      link: d.conv.link,
      onNote: d.arrived,
      onOpenChat: widget.onOpenLink == null ? null : () => widget.onOpenLink!('taskiem'),
    );
  }

  /// A tool into the message box, highlighted (tool_in_box.dart); false when
  /// the box is not free for it.
  bool _holdTool(HeldTool x) {
    if (!(composerKey.currentState?.free ?? false)) return false;
    _tools.hold(x);
    return true;
  }

  late final _opens = ToolOpens(
    row: (tool, row) => _openTool(tool, openId: row.id),
    all: (tool) {
      _tools.letGo();
      _openTool(tool);
    },
    add: (tool) {
      void go(VoidCallback f) {
        _tools.letGo();
        f();
      }

      if (tool.key == 'purchases' && _supplies) return (label: 'New order', onTap: () => go(_order));
      if (tool.add == null || !mayEdit(tool.key, _tools.can)) return null;
      return (label: tool.add!, onTap: () => go(() => _openTool(tool, add: true)));
    },
  );

  /// A tool opened; "/" and its word, put away.
  void _openTool(Tool tool, {String? openId, bool add = false}) {
    _tools.close();
    // Sell, the handover and availability have sheets of their own: not a
    // list.
    // Done: the diary line it leaves here, read at once.
    void landed() {
      _tools.letGo();
      unawaited(widget.data.pull().catchError((Object _) {}));
    }

    if (tool.key == 'availability') {
      // The tile reads it again; the diary line the server writes lands.
      unawaited(
        showAvailabilitySheet(
          context,
          auth: widget.data.chats.auth,
          onChanged: () {
            // Changed: read now, not only once five seconds old.
            _tools.refresh(tool);
            landed();
          },
        ),
      );
      return;
    }
    // Customers: your chat link and an offer, in a sheet of their own.
    if (tool.key == 'customers') {
      unawaited(showCustomersSheet(context, widget.data.chats.auth));
      return;
    }
    if (tool.key == 'sell') {
      unawaited(showSellSheet(context, auth: widget.data.chats.auth, onSold: landed, first: openId));
      return;
    }
    if (tool.key == 'handover') {
      unawaited(showHandoverSheet(context, auth: widget.data.chats.auth, onSent: landed));
      return;
    }
    final d = widget.data;
    final supplies = _supplies;
    showToolSheet(
      context,
      tools: _tools,
      tool: tool,
      openId: openId,
      add: add,
      // Saved: the server tells it as a diary line in Taskiem's
      // conversation; said where it went, with the way there.
      onSaved: (_) {
        _tools.letGo();
        unawaited(d.pull().catchError((Object _) {}));
        if (!mounted) return;
        showTkToast(context, 'Saved. The change is in your Taskiem chat.', action: 'Open', onAction: () => widget.onOpenLink?.call('taskiem'));
      },
      detail: toolDetail(
        d.chats.auth,
        link: d.conv.link,
        pickers: widget.pickers,
        // Reorder: the sheet closes; their shop opens with its lines.
        onReorder: supplies
            ? (p) {
                Navigator.of(context).pop();
                _order(OrderStart(last: p));
              }
            : null,
      ),
      footer: tool.key == 'purchases' && supplies
          ? Builder(
              builder: (sheet) => TkCta(
                label: 'New order',
                onTap: () {
                  Navigator.of(sheet).pop();
                  _order();
                },
              ),
            )
          : null,
    );
  }

  /// Pay on a bill (the payments flow, part 1): its ways in a small sheet,
  /// by transfer first; the way last used with this seller remembered.
  Future<void> _pay(String bill) {
    final chats = widget.data.chats;
    return payBill(
      context,
      auth: chats.auth,
      bill: bill,
      prefs: chats.prefs,
      now: chats.now,
      sound: chats.soundOn,
      onSent: () => unawaited(widget.data.pull().catchError((Object _) {})),
      onHowToPay: (context, id) => openBill(context, chats.auth, id),
    );
  }

  /// Pay by transfer on a bill's card: its account number asked for; its
  /// card comes into the chat as the number does.
  Future<void> _askTransfer(String bill) async {
    final chats = widget.data.chats;
    try {
      await chats.auth.api.askBillTransfer(id: bill, body: const AskBillTransferRequest());
      if (mounted) showTkToast(context, 'Getting an account number…');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    await _bills.reload(bill);
    unawaited(widget.data.pull().catchError((Object _) {}));
  }

  /// Pay from wallet (or Ask to pay from wallet) on a bill's card: the PIN
  /// sheet, then the card as the server answered (paid, paying, sent for
  /// approval).
  Future<void> _payWallet(String bill) async {
    final chats = widget.data.chats;
    final r = await payBillFromWallet(context, auth: chats.auth, bill: bill);
    if (r == null || !mounted) return;
    _bills.took(bill, r);
    setState(() => _transferEpoch++);
    unawaited(widget.data.pull().catchError((Object _) {}));
  }

  /// Pay for our order, just accepted (order_pay.dart): by the way pressed
  /// on its slip, or, [way] null, the ways in a sheet. A transfer's number
  /// comes into the chat as its own slip.
  Future<void> _payOrder(LinkDocCard card, [String? way]) async {
    // One at a time: a second tap opens no second sheet.
    if (_payingOrder) return;
    _payingOrder = true;
    try {
      await _payOrderBy(card, way);
    } finally {
      _payingOrder = false;
    }
  }

  bool _payingOrder = false;

  Future<void> _payOrderBy(LinkDocCard card, String? way) async {
    final chats = widget.data.chats;
    await payOrder(
      context,
      auth: chats.auth,
      start: way,
      now: chats.now,
      sound: chats.soundOn,
      order: (id: card.id ?? card.reference, reference: card.reference, seller: widget.data.conv.name, kobo: card.amountKobo ?? 0, by: card.pay?.by, bill: card.pay?.bill),
      onTransfer: _askTransfer,
      onPaid: (bill, r) {
        if (!mounted) return;
        _bills.took(bill, r);
        setState(() => _transferEpoch++);
        unawaited(widget.data.pull().catchError((Object _) {}));
      },
    );
  }

  /// An order they wrote for us, confirmed from its slip, then its ways to
  /// pay.
  Future<void> _confirmQuote(LinkDocCard card) async {
    final chats = widget.data.chats;
    final done = await confirmQuote(
      context,
      auth: chats.auth,
      id: card.id ?? card.reference,
      now: chats.now,
      sound: chats.soundOn,
      onTransfer: _askTransfer,
      onPaid: (bill, r) {
        if (!mounted) return;
        _bills.took(bill, r);
        setState(() => _transferEpoch++);
      },
    );
    if (done) await widget.data.pull().catchError((Object _) {});
  }

  /// What an order asked for, in a new one.
  Future<void> _orderAgain(LinkDocCard card) async {
    try {
      final p = await readPurchase(widget.data.chats.auth, card.id ?? card.reference);
      if (mounted) await _order(OrderStart(last: p));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// Our order accepted while this chat is open: the ways to pay come up,
  /// unless we are writing, or something else is open (its slip stays).
  void _accepted() {
    final card = widget.data.toPayNow;
    if (card == null) return;
    widget.data.toPayNow = null;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || widget.onOpenDoc != null) return;
      if (_text.text.trim().isNotEmpty || !(composerKey.currentState?.free ?? true) || _tools.opened || _sel.on || !(ModalRoute.of(context)?.isCurrent ?? true)) return;
      if (widget.data.chats.auth.can('invoice.manage')) unawaited(_payOrder(card));
    });
  }

  /// A receipt's or a credit note's card (invoices-and-money-log.md §6.7):
  /// drawn whole, any of them, not only the newest; [voided] when its
  /// newest card says so ([now] as that card tells it, why too).
  Widget? _docCard(LinkDocCard card, bool mine, Widget time, {bool voided = false, ReceiptCard? now}) {
    final chats = widget.data.chats;
    final name = widget.data.conv.name;
    final r = card.receipt;
    // Ours (the seller's copy) is read by its id; theirs, a bill's from
    // this supplier, through the link: the same PDF.
    final link = '/v1/link-chats/${Uri.encodeComponent(widget.data.conv.link)}';
    if (card.doc == 'receipt' && r != null) {
      final pdf = mine ? '/v1/receipts/${Uri.encodeComponent(r.id)}/pdf' : '$link/receipts/${Uri.encodeComponent(r.id)}/pdf';
      final business = mine ? (chats.auth.me?.tenantName ?? '') : name;
      final from = mine ? name : (chats.auth.me?.tenantName ?? 'You');
      return ReceiptCardView(
        time: time,
        receipt: r,
        voided: voided ? true : null,
        who: mine ? '$name paid you · Taskiem sent this for you' : 'You paid $name',
        onView: () => openReceiptPage(context, chats.auth, voided && !r.voided ? ReceiptCard.fromJson({...(now ?? r).toJson(), 'voided': true}) : r, business: business, from: from, pdfPath: pdf),
        onPdf: () => openDocPdf(context, chats.auth, pdf, r.number, from: business),
      );
    }
    final c = card.credit;
    if (card.doc == 'credit' && c != null) {
      final pdf = mine ? '/v1/credit-notes/${Uri.encodeComponent(c.id)}/pdf' : '$link/credit-notes/${Uri.encodeComponent(c.id)}/pdf';
      return CreditCardView(
        time: time,
        credit: c,
        words: card.note ?? '',
        business: mine ? '' : name,
        onView: () => openCreditPage(context, chats.auth, c, business: mine ? (chats.auth.me?.tenantName ?? '') : name, words: card.note ?? '', pdfPath: pdf),
      );
    }
    return null;
  }

  /// The newest transfer card of a bill, kept up to date: the account
  /// number, the countdown, then Paid (only for those who may pay bills).
  Widget? _transfer(LinkDocCard card, Widget time) {
    final chats = widget.data.chats;
    if (card.doc != 'bill' || card.event != 'transfer' || !chats.auth.can('invoice.manage')) return null;
    final id = card.id ?? card.reference;
    return TransferLive(
      key: ValueKey('transfer $id $_transferEpoch'),
      source: BillTransferSource(chats.auth, id, number: card.reference),
      now: chats.now,
      time: time,
      amountKobo: card.amountKobo ?? 0,
      sound: chats.soundOn,
      onNext: (next) => unawaited(_pay(next)),
      others: [('Other ways to pay', () => unawaited(_pay(id)))],
    );
  }

  /// Conversation.tsx openDoc: a card's document in its tool's sheet.
  void _openDoc(LinkDocCard card) {
    // linkchat.ts cardHref: an order or a delivery has its own screen.
    if (card.doc == 'order' || card.doc == 'delivery') {
      openTradeOrder(context, widget.data.chats.auth, card.id ?? card.reference);
      return;
    }
    if (card.doc == 'dispatch') {
      openStorefrontOrder(context, widget.data.chats.auth, card.reference);
      return;
    }
    // linkchat.ts cardHref: an invoice on its screen; a purchase or a bill
    // in its tool's sheet (Conversation.tsx openDoc), else on its screen.
    final auth = widget.data.chats.auth;
    final key = card.id ?? card.reference;
    if (card.doc == 'invoice') {
      openInvoice(context, auth, key);
      return;
    }
    final tool = tools.where((x) => x.key == (card.doc == 'purchase' ? 'purchases' : 'bills')).firstOrNull;
    if (tool != null && card.id != null) {
      _openTool(tool, openId: card.id);
    } else if (card.doc == 'purchase') {
      openPurchase(context, auth, key);
    } else {
      openBill(context, auth, key);
    }
  }

  /// Conversation.tsx Invoice them: a new invoice to this business; it
  /// reaches them on Taskiem as a bill, and the diary line lands here.
  Future<void> _invoiceThem() async {
    final d = widget.data;
    _tools.close();
    await showTkOpenSheet<void>(
      context,
      (sheet) => TkSheet(
        title: 'Invoice ${d.conv.name}',
        fit: true,
        body: InvoiceAdd(
          auth: d.chats.auth,
          to: (name: d.conv.name, key: 'link:${d.conv.business}'),
          onCancel: () => Navigator.of(sheet).pop(),
          onSaved: (line) {
            unawaited(d.pull().catchError((Object _) {}));
            if (line != null) showTkToast(sheet, line);
            Navigator.of(sheet).pop();
          },
        ),
      ),
    );
  }

  /// ChatComposer.tsx's OrderSheet: their shop, to order from when we may
  /// (drafting needs table.edit; sending and the supplier,
  /// storefront.manage), else to look around.
  Future<void> _order([OrderStart? start]) async {
    final d = widget.data;
    _tools.close();
    await showOrderSheet(
      context,
      chats: d.chats,
      link: d.conv.link,
      business: d.conv.name,
      start: start,
      // Only from a business that sells to us, with leave to order;
      // else their shop to look around.
      browse: !_supplies,
      // Sent: its card in the conversation now, and among Your orders.
      onSent: (_) {
        unawaited(d.pull().catchError((Object _) {}));
        for (final t in tools.where((t) => t.key == 'purchases')) {
          _tools.refresh(t);
        }
      },
    );
  }

  /// Their shop (business_shop.dart): their prices as a shop window, its
  /// bag checked out in the order sheet's review, the plain list a press
  /// away; at [item] when a card named one. Ask about this begins its
  /// question in our box.
  Future<void> _shop({String? item}) async {
    final d = widget.data;
    final c = d.conv;
    _tools.close();
    await openShopOf(
      context,
      BusinessShop(
        chats: d.chats,
        link: c.link,
        business: c.business,
        name: c.name,
        face: () => ChatAvatar(name: c.name, logo: c.logo ? d.chats.logo(c.business) : null, size: 40, letterSize: 15),
        supplies: _supplies,
        onAsk: (words) {
          _text.text = words;
          _text.selection = TextSelection.collapsed(offset: words.length);
        },
        onSent: (_) {
          unawaited(d.pull().catchError((Object _) {}));
          for (final t in tools.where((t) => t.key == 'purchases')) {
            _tools.refresh(t);
          }
        },
      ),
      item: item,
    );
  }

  /// Their shop applies: they sell to us, a price list or their storefront.
  bool get _sells => widget.data.priceWhose == 'theirs' && widget.data.priceList.isNotEmpty;

  /// ChatComposer.tsx's BookSheet: their services, a time, a booking;
  /// its card here after.
  Future<void> _book() async {
    final d = widget.data;
    _tools.close();
    await showBookSheet(context, auth: d.chats.auth, link: d.conv.link, business: d.conv.name, onBooked: (_) => unawaited(d.pull().catchError((Object _) {})));
  }

  /// Conversation.tsx supplies: we buy from them (their prices are
  /// theirs), and may draft (table.edit), send and keep the supplier
  /// (storefront.manage).
  bool get _supplies {
    final d = widget.data;
    final can = d.chats.auth.can;
    return d.priceWhose == 'theirs' && can('table.edit') && can('storefront.manage');
  }

  /// Attach's own here, after Photo, Camera and Document (the founder's
  /// demo, 10 December 2026), each what the panel's tile or the head's
  /// button opens, on the same checks: Order (their shop, where they sell
  /// to us, as the head's Their shop), Invoice them (invoice.manage), Make
  /// an offer (we buy from them, with leave to order) and Saved (an "@" in
  /// the box, on the saved things).
  List<AttachItem> _attachMore() {
    final can = widget.data.chats.auth.can;
    return [
      if (_sells) AttachItem(label: 'Order', icon: 'b-store', colour: AttachColour.order, onTap: () => unawaited(_shop())),
      if (can('invoice.manage')) AttachItem(label: 'Invoice them', icon: 'b-receipt', colour: AttachColour.invoice, onTap: () => unawaited(_invoiceThem())),
      if (_supplies && !widget.data.unconnected) AttachItem(label: 'Make an offer', icon: 'b-tag', colour: AttachColour.offer, onTap: () => unawaited(_order(const OrderStart(offer: true)))),
      AttachItem(label: 'Saved', icon: 'b-bookmark', colour: AttachColour.saved, onTap: _saved),
    ];
  }

  /// Saved: "@" in the box, its picker on the saved things, the caret
  /// after it to type the name.
  void _saved() {
    _tags.beginSaved();
    composerKey.currentState?.focusBox();
  }

  /// Conversation.tsx businessTiles and the panel's own (Their shop): what
  /// is between us and them. Their shop and the tiles of M7 and M8 say they
  /// are coming until their sheets are here.
  ({List<ExtraTile> lead, List<ExtraTile> extras}) _tiles() {
    final d = widget.data;
    final can = d.chats.auth.can;
    // We buy from them: the Order sheet (drafting needs table.edit; sending
    // and the supplier, storefront.manage).
    final supplies = d.priceWhose == 'theirs' && can('table.edit') && can('storefront.manage');

    return (
      lead: [
        (key: 'order', title: 'Their shop', icon: 'plus', line: 'From ${d.conv.name}', onPick: () => _shop()),
        // Book, after it: their services, shown only when they offer any.
        if (((_services?['services'] as List?) ?? const []).isNotEmpty)
          (key: 'book', title: 'Book', icon: 'calendar', line: bookLine(_services!), onPick: () => _book()),
      ],
      extras: [
        if (supplies && !d.unconnected) (key: 'offer', title: 'Make an offer', icon: 'tag', line: 'Your price for an order', onPick: () => _order(const OrderStart(offer: true))),
        if (can('invoice.manage'))
          (key: 'invoice-them', title: 'Invoice them', icon: 'invoices', line: 'A new invoice to ${d.conv.name}', onPick: () => _invoiceThem()),
        if (can('invoice.read') && !d.unconnected)
          (
            key: 'statement',
            title: 'Statement',
            icon: 'money',
            line: 'What is owed each way',
            onPick: _statement,
          ),
      ],
    );
  }

  /// The saved things came, or one was picked: the tools' "/" list goes or
  /// comes with the tags'.
  void _tagsChanged() {
    if (!mounted) return;
    _tools.typed(_tags.tagging ? '' : _text.text);
    setState(() {});
  }

  // Tags (Mentions.tsx useMentions), shared with Taskiem's conversation.
  late final TagBox _tags = TagBox(
    text: _text,
    sources: _tagSources,
    // Invoices, orders and customers searched on the server, every record
    // (menus-everywhere.md §7).
    searchRefs: (words, kinds, cursor) async {
      final r = await widget.data.api.linkChatRefs(link: widget.data.conv.link, q: words, kind: kinds, cursor: cursor, limit: '20');
      final now = widget.data.chats.now();
      return (list: [for (final x in r.refs) refTag(x, now, date: shortDate, status: refStatusWords)], cursor: r.cursor ?? '');
    },
    grouped: () => widget.data.chats.chatTools,
    taskiem: true,
    onChange: _tagsChanged,
    toolCalled: (q) => _trayTools().calls(q),
    explore: (q) async => (await widget.data.chats.api.explore(q: q)).results,
    onExplore: (c) => showExploreCard(context, widget.data.chats, c, onOpen: (o) => widget.onOpenLink?.call(o.link)),
    // Saved things (saved objects S1): a text's words into the box; the
    // rest named as tags, each shared as a card with the message.
    saved: SavedPicks(
      auth: widget.data.chats.auth,
      textsOnly: false,
      onChange: _tagsChanged,
    ),
    savedAsTags: true,
    priceList: () => (title: 'Price list', whose: widget.data.priceWhose == 'theirs' ? widget.data.conv.name : 'Yours'),
    onSaveNamed: (name) => unawaited(saveNamed(context, widget.data.chats.auth, name, business: true)),
    onAttachSaved: (s) => unawaited(attachSavedFile(context, widget.data.chats.auth, s, (f) => composerKey.currentState?.choose(f))),
  );

  /// The tags a message sends, with a yes to each saved thing's sensitive
  /// details (the server's question, asked here since the message goes
  /// later); null on a no.
  Future<List<SendLinkMessageRequestMentionsItem>?> _withYes(List<SendLinkMessageRequestMentionsItem> tags) async {
    final out = <SendLinkMessageRequestMentionsItem>[];
    for (final x in tags) {
      final sh = x.saved;
      if (x.kind != 'saved' || sh == null) {
        out.add(x);
        continue;
      }
      // Asked as the server says (share_sensitive); one the list does not
      // know (unread, or unreadable) asked about too; confirm only on a yes.
      final pick = _tags.saved?.list.where((s) => s.id == sh.id).firstOrNull;
      if (pick != null && !pick.savedSensitive) {
        out.add(x);
        continue;
      }
      final known = pick ?? _tags.taken.where((s) => s.id == sh.id).firstOrNull ?? TagSuggestion(kind: 'saved', id: sh.id, name: 'this saved thing');
      if (!await askShare(context)(shareQuestion(known, widget.data.conv.name))) return null;
      out.add(SendLinkMessageRequestMentionsItem(kind: 'saved', saved: SavedShare(id: sh.id, owner: sh.owner, confirm: true)));
    }
    return out;
  }

  String _words = '';

  void _typed() {
    // The words changed (not the cursor): the other side is told.
    if (_text.text != _words) {
      _words = _text.text;
      widget.data.typed(_words);
      // Kept unsent; "/pro" opening the tools is not a message to keep, nor
      // are the words of a sent one being edited.
      final d = widget.data;
      if (_editing == null) d.chats.setDraft(d.conv.link, d.chats.chatTools && RegExp(r'^/\S*$').hasMatch(_words) ? '' : _words);
    }
    _tags.typed();
    // "/" and a word as the whole message: the panel, filtered by it ("/invoice/"
    // picks a thing to tag instead).
    _tools.typed(_tags.tagging ? '' : _text.text);
  }

  /// What "@" and "#" offer here: the price list's items on sale, our own
  /// services, and the other linked businesses (with the tools, not this
  /// one: it gets the message already).
  TagSources _tagSources() {
    final d = widget.data;
    final tools = d.chats.chatTools;
    final roles = {for (final l in d.chats.links) l.id: l.role};
    // What "#" (and "@"'s products) tag: theirs, with chat tools
    // (business-chat-tools.md §4); without, the list between us.
    final items = [
      if (!tools || d.priceWhose == 'theirs')
        for (final it in d.priceList)
          if (it.available) TagSuggestion(kind: 'item', id: it.itemId, name: it.name, sub: priceWords(it), category: it.category, words: it.description),
    ];
    final now = d.chats.now();
    return (
      refs: {
        ...refSources([for (final r in d.refs) refTag(r, now, date: shortDate, status: refStatusWords)]),
        'product': items,
      },
      items: items,
      // Our own services are not offered in a business's conversation with
      // chat tools: what we offer them goes by Share my prices and Make an
      // offer (§4).
      services: [
        if (!tools)
          for (final x in d.services)
            TagSuggestion(
              kind: 'service',
              id: x.id,
              name: x.name,
              sub: [
                x.priceKobo != null ? naira(x.priceKobo!) : 'Price on the day',
                if (x.durationMinutes != null && x.durationMinutes! > 0) '${x.durationMinutes} min',
              ].join(' · '),
            ),
      ],
      businesses: [
        for (final o in d.chats.conversations)
          if (o.state == 'active' && !(tools && (o.link == d.conv.link || !d.chats.auth.can('chat.trade'))))
            TagSuggestion(kind: 'business', id: o.link, name: o.name, sub: tools ? linkedLine(roles[o.link]) : null),
      ],
    );
  }

  void _search() {
    final d = widget.data;
    showChatSearch(context, name: d.conv.name, search: d.search, onJump: d.jump, firstOn: d.firstOn, now: d.chats.now);
  }

  void _contact() => showContactInfo(context, data: widget.data, onSearch: _search, onJump: widget.data.jump, onSales: widget.data.salesAllowed ? _openSales : null, onBlocked: widget.onBack);

  /// The sales with them; See in chat comes back here, at the message.
  void _openSales() {
    final here = ModalRoute.of(context);
    unawaited(openSales(
      context,
      widget.data.salesWith,
      onSeeInChat: (id) {
        Navigator.of(context).popUntil((r) => r == here || r.isFirst);
        unawaited(widget.data.jump(id));
      },
      // Paid or invoiced there: the menu's note read again.
    ).then((_) => widget.data.readSales()));
  }

  /// The head's ⋯ menu: Contact info; Pin, Mute and Archive for those who
  /// may trade in the chat.
  void _more(Rect at) {
    final d = widget.data;
    final c = d.current;
    Future<void> set(Map<String, dynamic> body, String done) async {
      final why = await d.setting(body);
      if (mounted) showTkToast(context, why ?? done, error: why != null);
    }

    showHeadMenu(
      context,
      at: at,
      notes: {if (d.salesWords.isNotEmpty) 'Sales': d.salesWords},
      items: [
        ('Contact info', _contact),
        if (d.salesAllowed) ('Sales', _openSales),
        if (d.chats.auth.can('chat.trade')) ...[
          (c.pinned ? 'Unpin' : 'Pin', () => set({'pinned': !c.pinned}, c.pinned ? 'Unpinned' : 'Pinned')),
          (c.muted ? 'Unmute' : 'Mute', () => set({'muted': !c.muted}, c.muted ? 'Unmuted' : 'Muted')),
          (c.archived ? 'Unarchive' : 'Archive', () => set({'archived': !c.archived}, c.archived ? 'Unarchived' : 'Archived')),
        ],
      ],
    );
  }

  /// How far each long message is unfolded, by its id.
  final _taps = <String, int>{};

  LinkMessage? _reply;

  /// One of ours being edited (chat-previews-and-editing.md §3.2).
  EditDraft? _editing;

  void _startEdit(EditDraft e) {
    setState(() {
      _editing = e;
      _reply = null;
    });
    _text.text = e.text;
    _text.selection = TextSelection.collapsed(offset: e.text.length);
  }

  /// Whether the menu offers Edit: our own words, within their 30 minutes.
  bool _canEdit(ThreadMessage x) {
    final m = x.m;
    final o = x.out;
    if (o != null) return _write && o.editOf == null && !o.failed && !o.sending;
    return _write &&
        editBlock(
              mine: m.mine,
              kind: m.kind,
              createdAt: m.createdAt,
              now: _d.chats.now(),
              sender: m.sender,
              me: _d.chats.auth.me?.user?.id,
              forwarded: m.forwarded == true,
              money: m.payment != null || m.batch != null,
              tags: [for (final t in m.mentions ?? const <LinkMention>[]) t.kind],
              fileKind: m.attachment?.kind,
            ) ==
            null;
  }

  ConversationData get _d => widget.data;
  bool get _trades => _d.chats.auth.can('chat.trade');

  /// Conversation.tsx write: may send (chat.trade, the link not ended).
  bool get _write => _trades && _d.current.state == 'active';

  /// The other conversations a message may go to.
  List<LinkConversation> get _others => _d.chats.conversations.where((c) => c.state == 'active' && c.link != _d.conv.link).toList();

  /// The messages held (WhatsApp's selection, menu.dart).
  late final _sel = MessageSelection(
    actsOf: _actsOf,
    onDelete: (ids) => _hide([for (final id in ids) ?_d.messages?.where((m) => m.id == id).firstOrNull]),
    onForward: (ids) => _forward([for (final id in ids) ?_d.messages?.where((m) => m.id == id).firstOrNull]),
  );

  /// Conversation.tsx Bubble's menu: what can be done with a message.
  HeldActs? _actsOf(String id) {
    final x = _d.messages == null ? null : _d.thread.where((x) => x.id == id).firstOrNull;
    if (x == null || x.m.kind == 'meet') return null;
    final m = x.m;
    final card = m.kind == 'card' ? m.card : null;
    final body = m.body ?? '';
    final other = _d.conv.name;
    final what = card != null ? cardLine(card, m.mine, other) : previewLine(m, other);
    // A message waiting to send: its words, and changing them before it goes.
    if (x.out != null) {
      if (body.isEmpty && !_canEdit(x)) return null;
      return HeldActs(
        what: what,
        mine: m.mine,
        words: body,
        edit: _canEdit(x) ? () => _startEdit(EditDraft(id: m.id, text: body, edits: 0, caption: m.attachment != null)) : null,
      );
    }
    final photo = card == null && !m.id.startsWith('local-') && m.attachment?.kind == 'photo' && (m.attachment?.type ?? '').startsWith('image/');
    return HeldActs(
      what: what,
      mine: m.mine,
      mineEmoji: m.reactions?.where((r) => r.mine == true).firstOrNull?.emoji,
      onReact: _write ? (e) => _d.react(m, e) : null,
      info: () => _info(m),
      reply: _write ? () => setState(() => _reply = m) : null,
      words: card == null ? body : '',
      edit: _canEdit(x) ? () => _startEdit(EditDraft(id: m.id, text: body, edits: m.edits ?? 0, caption: m.attachment != null)) : null,
      forward: card == null && _write && _others.isNotEmpty,
      star: () => _d.star(m),
      starred: m.starred == true,
      delete: card == null && _trades,
      more: [
        // Save as… (saved objects S1, part 4): the business's for whoever may manage them.
        if (card == null && body.isNotEmpty) MenuItem('note', 'Save as…', () => saveFromWords(context, _d.chats.auth, body, business: true)),
        // A results sheet (school-results R9): checked and saved for a class.
        if (card == null && !m.id.startsWith('local-') && isSheetName(m.attachment?.name ?? '') && _d.chats.auth.mayUploadSheets)
          MenuItem('schools', 'Upload as a results sheet', () => uploadChatSheet(context, _d.chats.auth, ChatFiles.path(m), m.attachment!.name!)),
        // A photo (reading account details from photos): read on the phone.
        if (photo)
          ...photoAccountItems(
            context,
            _d.chats.auth,
            ChatFiles.path(m),
            business: true,
            from: (kind: 'link', chat: _d.conv.link, message: m.id, from: m.mine ? '' : (m.senderName ?? other)),
          ),
      ],
    );
  }

  Future<void> _hide(List<LinkMessage> all) async {
    if (all.isEmpty) return;
    final one = all.length == 1;
    final yes = await askSure(
      context,
      title: one ? 'Delete this message?' : 'Delete ${all.length} messages?',
      body: one ? 'It goes from your business\'s side. They keep theirs.' : 'They go from your business\'s side. They keep theirs.',
      ok: 'Delete for me',
      danger: true,
      icon: 'b-trash',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    var done = true;
    for (final m in all) {
      done = await _d.hide(m) && done;
    }
    if (done && mounted) showTkToast(context, 'Deleted for you');
  }

  /// Conversation.tsx InfoSheet: when it was sent and read, who reacted.
  Future<void> _info(LinkMessage m) => showTkOpenSheet<void>(context, (_) => _MessageInfo(m: m, other: _d.conv.name, now: _d.chats.now()));

  /// Conversation.tsx ForwardSheet: to up to five linked businesses, chosen
  /// on the page people and groups are ([ChatPickView]).
  Future<void> _forward(List<LinkMessage> all) async {
    if (all.isEmpty) return;
    final to = await openChatPick<List<String>>(context, _ForwardTo(data: _d, all: all, to: _others));
    if (to == null || !mounted) return;
    showTkToast(context, 'Forwarded to ${to.length == 1 ? to.single : '${to.length} chats'}');
    unawaited(_d.chats.load());
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final d = widget.data;
    final c = d.conv;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: Semantics(
        label: 'Conversation with ${c.name}',
        container: true,
        child: WallpaperBox(
          // `.chat-mode .chat-pane { background: var(--chat-pattern), var(--chat-wallpaper) }`
          ground: t.chatWallpaper,
          doodle: t.chatDoodle,
          child: Column(
            children: [
              ColoredBox(
                // The head on a bar of its own, as WhatsApp's (under the phone's
                // status bar too), apart from the wallpaper.
                color: t.panel,
                child: Padding(
                  padding: EdgeInsets.only(top: pad.top),
                  child: ListenableBuilder(
                    listenable: Listenable.merge([d, d.chats]),
                    builder: (context, _) => SelectionHead(
                      selection: _sel,
                      child: ChatHeadBar(
                      onBack: widget.onBack,
                      avatar: ChatAvatar(name: c.name, logo: c.logo ? d.chats.logo(c.business) : null, size: 40, letterSize: 15),
                      title: c.name,
                      subtitle: d.offline ? 'Waiting for network…' : d.headLine,
                      typing: d.typingNow,
                      actions: [if (_sells) ChatHeadBar.headButton('Their shop', TkIcon('b-store', size: 22, stroke: 2, color: t.text), _shop), ChatHeadBar.headButton('Search this conversation', TkIcon('b-search', size: 22, stroke: 2.2, color: t.text), _search)],
                      onAvatar: _contact,
                      onMore: _more,
                    ),
                    ),
                  ),
                ),
              ),
              Expanded(
                // The tray up: a press on the chat puts it away; what is in
                // the chat still answers its own press.
                child: ToolFindsUnder(tools: _tools, opens: _opens, child: ListenableBuilder(
                  listenable: _tools,
                  child: SelectionScope(selection: _sel, child: ListenableBuilder(listenable: d, builder: (context, _) => _thread(context, d))),
                  builder: (context, child) => GestureDetector(
                    behavior: HitTestBehavior.translucent,
                    excludeFromSemantics: true,
                    onTap: _tools.opened ? _tools.close : (_tools.held != null && _tools.find.text.isEmpty ? _tools.letGo : null),
                    child: child,
                  ),
                )),
              ),
              // The people to pay collected from messages (pay_collect.dart).
              PayListBar(auth: d.chats.auth, follow: d.follow),
              // What "@", "#" and "/invoice" offer floats over the thread from
              // the box.
              ListenableBuilder(listenable: Listenable.merge([d, _tools]), builder: (context, _) => _tags.anchor(context, shown: _tools.held == null)),
              // "/" and a word: the tools it finds, over the box.
              ListenableBuilder(listenable: d, builder: (context, _) => ToolsFind(of: _trayTools())),
              Focus(
                // The caret in the box: the keyboard, in the tray's place.
                canRequestFocus: false,
                skipTraversal: true,
                includeSemantics: false,
                onFocusChange: (on) {
                  if (on) _tray.currentState?.typing();
                },
                child: ListenableBuilder(
                  listenable: _tools,
                  builder: (context, _) => Composer(
                    tools: d.chats.chatTools ? _tools : null,
                    key: composerKey,
                    attachMore: _attachMore,
                    text: _text,
                    ghost: _tags.ghost,
                    replying: _reply == null ? null : (who: _reply!.kind == 'taskiem' ? 'Taskiem' : (_reply!.mine ? 'You' : c.name), words: replyLine(_reply!, c.name), ink: quoteInk(context, mine: _reply!.mine || _reply!.kind == 'taskiem', name: c.name), icon: quoteIcon(_reply!.attachment?.kind), photo: _reply!.attachment?.kind == 'photo' ? QuotePhoto(m: _reply!, files: d.chats.files) : null),
                    onCancelReply: () => setState(() => _reply = null),
                    editing: _editing,
                    onCancelEdit: () {
                      setState(() => _editing = null);
                      _text.clear();
                    },
                    onSaveEdit: (e, words) {
                      setState(() => _editing = null);
                      if (words == e.text.trim()) return;
                      if (e.id.startsWith('local-')) {
                        final o = d.outbox.where((o) => 'local-${o.clientId}' == e.id).firstOrNull;
                        if (o != null) d.editWaiting(o, words);
                        return;
                      }
                      final m = d.messages?.where((m) => m.id == e.id).firstOrNull;
                      if (m != null) unawaited(d.edit(m, words));
                    },
                    linkPreview: _linkPreview,
                    onSend: (words, file) async {
                      final r = _reply;
                      final tags = await _withYes(_tags.take(words));
                      if (tags == null) {
                        // Not shared: the words, the file and the picks come
                        // back (the reply stays).
                        if (_text.text.isEmpty) {
                          _text.text = words;
                          _tags.giveBack();
                        }
                        composerKey.currentState?.putBack(file);
                        return;
                      }
                      if (!mounted) return;
                      setState(() => _reply = null);
                      final preview = file == null ? _linkPreview.choice(words) : null;
                      _linkPreview.reset();
                      d.send(words, file: file, reply: r, tags: tags, preview: preview);
                    },
                    // The room under it is the tray's.
                    bottom: 0,
                    pickers: widget.pickers,
                    recorder: widget.recorder,
                  ),
                ),
              ),
              ListenableBuilder(listenable: d, builder: (context, _) => ToolsTray(key: _tray, of: _trayTools(), auth: d.chats.auth, topic: _topicRows)),
            ],
          ),
        ),
      ),
    );
  }

  /// The messages were drawn before what they are known by was read: the
  /// slip at the start then unfolds, once.
  bool _lateMeet = false;

  /// A slip about not being connected (meet.dart), answered in place.
  Widget _meet(ConversationData d, Meet what) {
    final c = d.conv;
    final late = _lateMeet && (what == Meet.first || what == Meet.buying);
    if (late) WidgetsBinding.instance.addPostFrameCallback((_) => _lateMeet = false);
    return MeetSlip(
      unfold: late,
      what: what,
      name: c.name,
      facts: d.about,
      face: ChatAvatar(name: c.name, logo: c.logo ? d.chats.logo(c.business) : null, size: 42, letterSize: 15),
      asked: (d.current.connect ?? '').isNotEmpty,
      onAct: !d.chats.manage
          ? null
          : (act) async {
              if (await meetAct(context, d, act) && act == 'Block' && mounted) widget.onBack?.call();
            },
    );
  }

  /// The thread: bubbles, cards, and our own changes as diary lines.
  Widget _thread(BuildContext context, ConversationData d) {
    final t = TkTheme.tokens(context);
    final now = d.chats.now();
    final chatTools = d.chats.chatTools;
    final items = d.messages == null ? null : d.thread;
    if (items != null && d.unconnected && d.about == null) _lateMeet = true;
    // Our own changes made close together on one day are one line.
    bool diary(LinkMessage m) => m.kind == 'diary' || (chatTools && m.card != null && isDiary(m.card!, m.mine));
    // One order's lines one line; other changes close together one line
    // (diary_fold.dart).
    final folds = foldDiary<ThreadMessage>(
      items ?? const <ThreadMessage>[],
      id: (x) => x.id,
      at: (x) => x.m.createdAt,
      diary: (x) => diary(x.m),
      order: (x) => x.m.card?.doc == 'order' ? 'order:${x.m.card!.reference}' : null,
      now: now,
    );
    final byId = {for (final x in items ?? const <ThreadMessage>[]) x.id: x.m};
    // A card's actions are on its document's newest card only, and every
    // card of a document shows where it is now.
    final newest = <String>{};
    final current = <String, LinkDocCard>{};
    // A transfer card's number paid into: the paid (or part paid) card
    // nearest after it says so.
    final paidLater = <String, LinkDocCard>{};
    final paidAfter = <String, LinkDocCard>{};
    // A delivery whose newest step is ours, a line and no card: its last
    // card drawn keeps the next step (Picked up, once accepted).
    final carried = <String>{};
    final behind = <String>{};
    for (final x in (items ?? const <ThreadMessage>[]).reversed) {
      final card = x.m.card;
      if (x.m.kind != 'card' || card == null) continue;
      final key = '${card.doc}:${card.reference}';
      if (carried.contains(key) && !diary(x.m)) {
        newest.add(x.id);
        carried.remove(key);
      }
      if (card.event == 'transfer_paid' || card.event == 'transfer_part') paidLater[key] = card;
      if (card.event == 'transfer' && paidLater[key] != null) paidAfter[x.id] = paidLater[key]!;
      // Money back for what did not come is news of its own: the delivery
      // before it still asks whether all of it came.
      if (behind.contains(key) && !isMissingNews(card)) {
        behind.remove(key);
        if (card.event == 'delivered') newest.add(x.id);
      }
      if (current.containsKey(key)) continue;
      current[key] = card;
      newest.add(x.id);
      if (isMissingNews(card)) behind.add(key);
      if (isDelivery(card) && diary(x.m)) carried.add(key);
    }
    // A bill's own card keeps its two buttons while a transfer card is
    // newer (Pay from wallet stays while a number is open); the bills paid
    // in full, by the receipts in the chat (a receipt voided since, not).
    final billHeads = <String>{};
    final seenBill = <String>{};
    final paidRefs = <String>{};
    for (final x in (items ?? const <ThreadMessage>[]).reversed) {
      final card = x.m.card;
      if (x.m.kind != 'card' || card == null) continue;
      if (card.doc == 'bill' && card.event == 'bill' && seenBill.add(card.reference)) billHeads.add(x.id);
      final r = card.receipt;
      if (card.doc == 'receipt' && card.event == 'issued' && r != null && !r.voided && r.leftKobo == 0 && current['receipt:${card.reference}']?.event != 'voided') {
        if ((r.invoiceNumber ?? '').isNotEmpty) paidRefs.add(r.invoiceNumber!);
        if ((r.orderReference ?? '').isNotEmpty) paidRefs.add(r.orderReference!);
      }
    }
    _acts.paid = paidRefs;
    // The message after each: the last of a run has the tucked corner.
    final nextOf = <String, ThreadMessage>{};
    final list = items ?? const <ThreadMessage>[];
    for (var i = 0; i + 1 < list.length; i++) {
      nextOf[list[i].id] = list[i + 1];
    }
    return ThreadView<ThreadMessage>(
      // Opened afresh (at a message, or back at the newest): placed afresh.
      key: ValueKey(d.epoch),
      items: items,
      selection: _sel,
      of: (id: (m) => m.id, at: (m) => m.m.createdAt, mine: (m) => m.m.mine),
      // Conversation.tsx: a diary line lands, a card arrives (`tk-arrive`).
      arrival: (m) => folds.has(m.id)
          ? TkArrival.diary
          : m.m.kind == 'card' || m.m.kind == 'meet'
          ? TkArrival.card
          : TkArrival.bubble,
      now: now,
      unread: folds.unread(d.unread),
      hasOlder: d.hasOlder,
      onOlder: d.older,
      focus: d.openedAt == null ? null : folds.drawnAt(d.openedAt!),
      detached: d.detached,
      onLatest: d.toLatest,
      empty: Text('No messages yet. Say hello to ${d.conv.name}.', style: tkHint(t)),
      errors: [?d.error, ?_acts.error, ?d.actionError],
      // Theirs typing: three dots in a bubble at the end.
      tail: d.typingNow ? const TypingBubble() : null,
      render: (m, prev) {
        if (folds.hidden.contains(m.id)) return null;
        if (m.m.kind == 'meet') return _meet(d, Meet.values.byName(m.m.body!));
        final next = nextOf[m.id];
        final lead = folds.at[m.id];
        if (lead != null) {
          return DiaryFold(
            key: ValueKey('diary-${m.id}'),
            order: folds.orders.contains(m.id),
            entries: [
              for (final id in lead)
                if (byId[id] case final e?) _diaryEntry(e, d.conv.name, d.chats.auth, _acts.onOpen, current: e.card == null ? null : current['${e.card!.doc}:${e.card!.reference}'], now: now),
            ],
          );
        }
        if (m.m.kind == 'taskiem') {
          return TaskiemNote(
            asked: m.m.asked ?? '',
            answer: m.m.body ?? '',
            at: m.m.createdAt,
            onOpen: widget.onOpenLink == null ? null : () => widget.onOpenLink!('taskiem'),
          );
        }
        final first = prev == null || _startsRun(prev.m, m.m);
        final card = m.m.kind == 'card' ? m.m.card : null;
        // A receipt voided: the chat says so in a line (its card turns
        // Voided).
        if (card != null && card.doc == 'receipt' && card.event == 'voided') {
          return DiaryLine(
            key: ValueKey('void-${m.id}'),
            words: card.receipt == null ? 'Receipt ${card.reference} was voided' : receiptVoidWords(card.receipt!),
            when: clock(m.m.createdAt),
            time: clock(m.m.createdAt),
          );
        }
        final doc = card == null ? null : (Widget time) => _docCard(card, m.m.mine, time, voided: current['${card.doc}:${card.reference}']?.event == 'voided', now: current['${card.doc}:${card.reference}']?.receipt);
        final billId = card == null ? '' : card.id ?? card.reference;
        // A bill's own card reads its bill (its buttons, its state), even
        // while a transfer card is newer.
        final billNow = card == null || card.doc != 'bill'
            ? null
            : billHeads.contains(m.id) && d.chats.auth.can('invoice.manage')
            ? _bills.of(billId)
            : _bills.known(billId);
        final head = billHeads.contains(m.id) && billNow != null;
        // Our order to be paid now is paid through its bill: a payment under
        // way shows on its slip too.
        final payId = card != null && card.doc == 'purchase' && newest.contains(m.id) && toPay(card.pay) && d.chats.auth.can('invoice.manage') ? card.pay!.bill ?? '' : '';
        // The bill's state read live over what its cards say.
        final CardStatus? pill = card?.claim != null
            ? claimPill(card!.claim!.status)
            : payId.isNotEmpty && _bills.known(payId)?.status == 'paid'
            ? (word: 'Paid', tone: CardTone.lime, step: 2)
            : payId.isNotEmpty && _bills.paying(payId)
            ? (word: 'Paying', tone: CardTone.plain, step: 1)
            : card == null || card.doc != 'bill' || card.event == 'transfer'
            ? null
            : paidRefs.contains(card.reference) || billNow?.status == 'paid'
            ? (word: 'Paid', tone: CardTone.lime, step: null)
            : _bills.paying(billId)
            ? (word: 'Paying', tone: CardTone.plain, step: null)
            : head && billNow.dueKobo > 0
            ? (billNow.paidKobo > 0 ? (word: 'Part paid', tone: CardTone.warn, step: null) : (word: 'To pay', tone: CardTone.lime, step: null))
            : null;
        // Account details in the words: Pay this account under it (phase 2).
        final pay = card == null && m.out == null && mayHoldAccount(m.m.body) && mayPayFromMessages(d.chats.auth);
        final bubble = Padding(
          padding: EdgeInsets.only(top: first ? 6 : 0),
          child: _Bubble(
            m: m,
            other: d.conv.name,
            first: first,
            last: next == null || diary(next.m) || _startsRun(m.m, next.m) || dayLabel(m.m.createdAt, now) != dayLabel(next.m.createdAt, now),
            now: now,
            latest: newest.contains(m.id) || head,
            current: card == null ? null : paidAfter[m.id] ?? current['${card.doc}:${card.reference}'],
            paid: paidAfter[m.id],
            pill: pill,
            own: card == null ? null : (time) => doc!(time) ?? (newest.contains(m.id) ? _transfer(card, time) : null),
            acts: _acts,
            changed: () {
              if (mounted) setState(() {});
            },
            files: d.chats.files,
            onRetry: m.out == null ? null : () => m.out!.editOf != null ? d.sendAsNew(m.out!) : d.retry(m.out!),
            onDiscard: m.out == null ? null : () => d.discard(m.out!),
            onHold: (_) => _sel.hold(m.id),
            onReply: _write ? () => setState(() => _reply = m.m) : null,
            onReact: _write ? (e) => d.react(m.m, e) : null,
            taps: _taps[m.id] ?? 0,
            live: d.chats.chatTools ? (items: d.priceList, whose: d.priceWhose, stock: d.stock) : null,
            onOrder: (id) => _shop(item: id),
            onOpenLink: widget.onOpenLink,
            cheer: d.cheer == m.id,
            refs: (auth: d.chats.auth, link: d.conv.link),
            onMore: () => setState(() => _taps[m.id] = (_taps[m.id] ?? 0) + 1),
          ),
        );
        // Over a receipt, the line the server gave this side ("You paid
        // ₦1,400 by transfer"); under a bill staff sent for approval, to
        // whom.
        final note = card?.doc == 'receipt' && (card!.note ?? '').isNotEmpty ? card.note! : null;
        // Read from the bill (`pending`), so it is there when the chat is
        // opened again.
        final sent = head ? _bills.pendingLine(billId) : (payId.isNotEmpty ? _bills.pendingLine(payId) : null);
        if (note != null || sent != null) {
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (note != null) DiaryLine(words: note, when: clock(m.m.createdAt), time: clock(m.m.createdAt)),
              bubble,
              if (sent != null) DiaryLine(words: sent.words, when: sent.since == null ? 'Now' : clock(sent.since!), time: sent.since == null ? null : clock(sent.since!), mark: DiaryMark.waits),
            ],
          );
        }
        if (!pay) return bubble;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            bubble,
            PayChip(
              key: ValueKey('pay-${m.id}'),
              auth: d.chats.auth,
              id: m.id,
              text: m.m.body!,
              mine: m.m.mine,
              from: (kind: 'link', chat: d.conv.link, message: m.id, from: m.m.mine ? '' : (m.m.senderName ?? d.conv.name)),
            ),
          ],
        );
      },
    );
  }
}

/// How much taller a line of a bubble's text is in the app than in Chrome,
/// half of it for each of two lines.
const _lineDrift = 0.31;

Widget _maybeIntrinsic(bool on, Widget child) => on ? IntrinsicWidth(child: child) : child;


/// lib/thread.ts startsRun: the first of a run has the bubble's tail.
bool _startsRun(LinkMessage prev, LinkMessage m) {
  if (prev.kind == 'card' || m.kind == 'card' || prev.kind == 'meet' || m.kind == 'meet') return true;
  return prev.mine != m.mine || prev.senderName != m.senderName;
}

/// A diary line of a business chat as its fold draws it: a payment made
/// from the chat says how it stands (H7); a card's line opens its document.
DiaryEntry _diaryEntry(LinkMessage m, String other, Auth auth, void Function(LinkDocCard card)? onOpen, {LinkDocCard? current, DateTime? now}) {
  final c = m.card;
  final words = c != null ? cardLine(c, true, other) : (m.body ?? '');
  return DiaryEntry(
    words: words,
    at: m.createdAt,
    line: ({Widget? more}) => c == null && (m.payment != null || m.batch != null)
        ? PayDiaryLine(auth: auth, words: m.body ?? '', when: 'You, ${clock(m.createdAt)}', time: clock(m.createdAt), payment: m.payment, batch: m.batch, fold: more)
        : DiaryLine(
            words: words,
            sub: c != null ? cardSub(c, other: other, current: current, now: now) : null,
            when: 'You, ${clock(m.createdAt)}',
            time: clock(m.createdAt),
            more: more,
            onTap: c == null || onOpen == null ? null : () => onOpen(c),
          ),
  );
}

/// Conversation.tsx Bubble: a message, its time in the corner of its last
/// line, and our ticks.
class _Bubble extends StatelessWidget {
  const _Bubble({
    required this.m,
    required this.other,
    required this.first,
    this.last = true,
    required this.now,
    required this.acts,
    required this.changed,
    required this.files,
    this.latest = false,
    this.current,
    this.paid,
    this.pill,
    this.own,
    this.onRetry,
    this.onDiscard,
    this.onHold,
    this.onReply,
    this.onReact,
    this.taps = 0,
    this.onMore,
    this.live,
    this.onOpenLink,
    this.cheer = false,
    this.refs,
    this.onOrder,
  });

  /// Where the cards of what it names are read.
  final ({Auth auth, String link})? refs;

  /// A good moment, just arrived: the burst round it.
  final bool cheer;

  /// With chat tools: what a tagged thing's card reads (the price list,
  /// whose it is, our stock).
  final ({List<PriceItem> items, String whose, List<StockItem> stock})? live;

  /// Order on a live card: their shop, opened on its item.
  final ValueChanged<String>? onOrder;

  /// A tagged business opens its conversation.
  final ValueChanged<String>? onOpenLink;
  final ThreadMessage m;

  /// How often its "Read more" was tapped (a long message folded).
  final int taps;
  final VoidCallback? onMore;

  /// Held: its menu opens by the bubble (on the screen).
  final ValueChanged<Rect>? onHold;

  /// Swiped right: it is replied to.
  final VoidCallback? onReply;

  /// A reaction chip pressed: the same reaction, or ours taken back.
  final ValueChanged<String>? onReact;
  final String other;
  final bool first;

  /// The last of its run: its corner on the sender's side tucked in.
  final bool last;
  final DateTime now;
  final CardActs acts;
  final VoidCallback changed;
  final ChatFiles files;

  /// The newest card of its document: its actions show.
  final bool latest;

  /// The document's newest card: where it is now.
  final LinkDocCard? current;

  /// A transfer card's number paid into: the paid or part paid card after it.
  final LinkDocCard? paid;

  /// The state read live (a bill paid, paying), over what the cards say.
  final CardStatus? pill;

  /// A card that draws its own slip, given the time to show on it: a
  /// receipt, a credit note, a bill's newest transfer card, kept up to date.
  final Widget? Function(Widget time)? own;
  final VoidCallback? onRetry;
  final VoidCallback? onDiscard;

  /// A payment they say they made outside Taskiem (invoices-and-money-
  /// log.md §6.10): on our invoice's card (theirs), Confirm and I didn't
  /// get it, whichever card of it this is; on our bill's, nothing.
  CardAnswers _claimActions(BuildContext context, LinkDocCard card, bool mine) {
    final c = card.claim!;
    if (mine || !acts.auth.can('invoice.manage')) return noAnswers;
    final invoice = card.id ?? card.reference;
    Future<void> after(bool done) async {
      if (!done) return;
      try {
        await acts.onDone();
      } on Object {
        // Asked again on the next turn.
      }
    }
    return claimAnswers(
      status: c.status,
      amountKobo: c.amountKobo,
      reference: card.reference,
      onConfirm: () async => after(await openConfirmClaim(context, acts.auth, invoice: invoice, claim: c.id, from: other, now: acts.now)),
      onDecline: () async => after(await openDeclineClaim(context, acts.auth, invoice: invoice, claim: c.id, from: other, amountKobo: c.amountKobo, reference: card.reference)),
    );
  }

  static Widget _clipped(bool first, Widget slip) => first ? TkSlipClip(child: slip) : slip;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final msg = m.m;
    final mine = msg.mine;
    final out = m.out;
    final failed = out?.failed ?? false;
    // On a card's paper the time is grey on both sides.
    final meta = mine && msg.card == null ? t.chatOutMeta : t.muted;
    final body = msg.body ?? '';
    final card = msg.kind == 'card' ? msg.card : null;
    // A saved thing's card under the words: the time goes under it.
    final savedCards = (msg.mentions ?? const <LinkMention>[]).any((x) => x.kind == 'saved' && x.saved != null);
    // An edited message's longer stamp goes under its words.
    final inline = card == null && body.isNotEmpty && !failed && !savedCards && msg.editedAt == null;
    final reacted = (msg.reactions?.isNotEmpty ?? false) && out == null;
    // A voice note alone: its time ends its row (as drawn).
    final voiceOnly = msg.attachment?.kind == 'voice' && body.isEmpty && msg.preview == null;
    // A photo fills its bubble (kit/photo_bubble.dart).
    final photo = msg.attachment != null && AttachmentView.photo(msg.attachment!.kind, out?.file);
    final stamp = StampInk(meta: meta, builder: (meta) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (msg.starred == true) ...[
          Semantics(
            label: 'Starred',
            child: TkIcon('star', size: 12, color: meta, fill: true),
          ),
          const SizedBox(width: 4),
        ],
        ...editedMark(msg.editedAt, meta),
        Text(
          clock(msg.createdAt),
          style: tkText(size: 11, lineHeight: 16 / 11, color: meta),
        ),
        if (out != null && !failed) ...[
          const SizedBox(width: 4),
          Semantics(
            label: 'Sending',
            child: TkIcon('clock', size: 16, stroke: 2, color: meta),
          ),
        ],
        if (failed) ...[
          const SizedBox(width: 4),
          const NotSentMark(),
        ],
        if (mine && msg.kind != 'card' && out == null) ...[
          const SizedBox(width: 4),
          Semantics(
            label: msg.readAt != null ? 'Read' : 'Delivered',
            child: Builder(builder: (context) => TkIcon('tick-double', size: 16, stroke: 2, color: msg.readAt != null ? TkPhotoInk.read(context) : meta)),
          ),
        ],
      ],
    ));
    // `.bubble .text` (16 px, 1.4) in a block of the body's type: CSS's
    // line is as tall as both, 22.7 px; Flutter draws whole pixels a line.
    // ReadMore.tsx: a long message folded, "… Read more" unfolding it.
    final fold = reveal(body, taps);
    Widget text = LinkTapsOwner(
      builder: (context, link) => TapsOwner(
      builder: (context, tap) => Text.rich(
        TextSpan(
          children: [
            // Mentions.tsx MentionText: a business (its conversation), an
            // item with its price; `.bubble .mention`: 600, the tint's ink.
            // Web addresses open in the browser tab; a tag keeps its chip.
            for (final p in tagParts(fold.shown, msg.mentions))
              if (p.tag == null)
                ...linkSpans(context, p.text, link)
              else
                // A tag as a chip (docs/spec/mobile-app-look.md): a product
                // with its small square and price, a business with its face;
                // a business's opens its conversation.
                WidgetSpan(
                  alignment: PlaceholderAlignment.middle,
                  child: TagChip(
                    tag: p.tag!,
                    words: p.text,
                    onTap: p.tag!.kind == 'business' && p.tag!.link != null && onOpenLink != null ? () => onOpenLink!(p.tag!.link!) : null,
                  ),
                ),
            if (fold.folded) ...[
              const TextSpan(text: '… '),
              TextSpan(
                text: 'Read more',
                style: TextStyle(color: t.accent, fontWeight: FontWeight.w600, fontVariations: const [FontVariation('wght', 600)]),
              ),
            ],
            // `.stamp-gap`: room kept at the end of the text for the time.
            if (inline)
              WidgetSpan(
                // 1 px tall: at the line's bottom it leaves the line as it is
                // (on the baseline, Flutter cannot size it in a bubble sized
                // to its content).
                alignment: PlaceholderAlignment.bottom,
                child: SizedBox(width: mine ? 62 : 42, height: 1),
              ),
          ],
        ),
        style: tkText(size: 15, lineHeight: 1.38, color: t.text),
      ),
    ),
    );
    if (fold.folded) {
      text = Semantics(
        button: true,
        label: 'Read more',
        child: GestureDetector(onTap: onMore, child: text),
      );
    }
    // Rounder, 20 px; a run shares one tucked corner, at its end on the
    // sender's side (docs/spec/mobile-app-look.md, "The chat").
    final radius = BorderRadius.only(
      topLeft: const Radius.circular(20),
      topRight: const Radius.circular(20),
      bottomLeft: Radius.circular(last && !mine ? 6 : 20),
      bottomRight: Radius.circular(last && mine ? 6 : 20),
    );
    final bubble = LayoutBuilder(
      builder: (context, box) {
        // `max-width: min(84%, 560px)`; a card is a slip of paper, as wide
        // as slips are.
        final max = card != null ? box.maxWidth : photo ? photoBubble(box.maxWidth) : (box.maxWidth * 0.86).clamp(0.0, 560.0);
        // What is over and under its file.
        final over = <Widget>[
          if (msg.forwarded == true)
            Text(
              'Forwarded',
              style: tkText(size: 12, color: t.muted).copyWith(fontStyle: FontStyle.italic),
            ),
          if (msg.reply != null) _Quote(reply: msg.reply!, mine: mine, other: other, link: msg.link, files: files),
          // The first link's card, at the top as on WhatsApp.
          if (msg.preview != null && out == null)
            LinkPreviewCard(
              preview: msg.preview!,
              transport: files.transport,
              path: '/v1/link-chats/${Uri.encodeComponent(msg.link)}/previews/${Uri.encodeComponent(msg.id)}',
            ),
        ];
        final under = <Widget>[
          if (body.isNotEmpty) text,
          // Conversation.tsx: the invoices, bills and orders it
          // names, each as its card, read now.
          if (refs != null)
            for (final x in docMentions(msg.mentions))
              RefCard(
                key: ValueKey('${x.kind}:${x.name}'),
                auth: refs!.auth,
                now: now,
                load: () => refs!.auth.api.linkChatCard(link: refs!.link, kind: x.kind, name: x.name),
              ),
          if (!inline && !voiceOnly && !(photo && body.isEmpty))
            Padding(
              // `.stamp { margin-top: 1px }`, which collapses
              // into an attachment's larger bottom margin.
              padding: EdgeInsets.only(top: msg.attachment != null && body.isEmpty ? 0 : 1),
              child: Align(alignment: Alignment.centerRight, child: stamp),
            ),
        ];
        return Align(
          alignment: mine ? Alignment.centerRight : Alignment.centerLeft,
          child: ConstrainedBox(
            constraints: BoxConstraints(maxWidth: max),
            // CSS sizes a bubble to what it holds (shrink to fit): as wide as
            // its widest line or photo, up to the most it may be.
            child: _maybeIntrinsic(
              card == null,
              _Overhung(
                // `.reactions`: the chips over the bubble's foot, 12 px below it.
                below: reacted ? _Reactions(list: msg.reactions!, onReact: onReact) : null,
                mine: mine,
                id: msg.id,
                radius: radius,
                child: Semantics(
                  label: mine ? null : (first && msg.senderName != null ? '${msg.senderName}: ' : null),
                  child: Container(
                    // A card is its own message, a paper slip, not a
                    // bubble's box (docs/spec/mobile-app-look.md).
                    decoration: card != null
                        ? null
                        : BoxDecoration(
                            color: mine ? t.chatOut : t.chatIn,
                            borderRadius: radius,
                            boxShadow: [BoxShadow(color: t.chatShadow, offset: const Offset(0, 1), blurRadius: 1)],
                          ),
                    child: Stack(
                      clipBehavior: Clip.none,
                      children: [
                        if (card != null)
                          TkSlipFrame(
                            width: card.claim != null ? claimSlipWidth : docSlipWidth,
                            mine: mine,
                            child:
                                own?.call(stamp) ??
                                DocSlip(
                                  card: card,
                                  current: current,
                                  pill: pill,
                                  mine: mine,
                                  now: now,
                                  acts: acts,
                                  time: stamp,
                                  lines: card.claim != null
                                      ? claimLines(theirs: !mine, who: other, seller: other, how: card.claim!.how, status: card.claim!.status)
                                      : paySlipLines(card, other, current: current, now: now) ?? [slipLine(card, mine, other, paid: paid, now: now)],
                                  view: viewAnswer(card, acts),
                                  answers: card.claim != null
                                      ? _claimActions(context, card, mine)
                                      : latest && (!mine || isDelivery(card) || const {'refund_short', 'refund_to_send'}.contains(card.event) || (card.doc == 'purchase' && const {'change_accepted', 'confirmed'}.contains(card.event)))
                                      ? cardAnswers(isDelivery(card) ? current ?? card : card, acts, changed, other: other)
                                      : noAnswers,
                                  // A deal to answer (theirs, the newest of its order).
                                  dealing: latest && !mine,
                                ),
                          )
                        else
                          Padding(
                            // `padding: 8px 12px 6px`, with two corrections: on the
                            // right 11.5, as Chrome fits a line its measure says
                            // is a hundredth of a pixel wider; above and below
                            // 0.31 less, as Flutter's lines are a whole 23 px and
                            // Chrome's 22.69 (exact for two lines; a thread
                            // otherwise drifts a pixel every three lines).
                            // `.bubble.has-reactions { padding-bottom: 13px }` more.
                            padding: photo
                                ? EdgeInsets.fromLTRB(photoEdge, photoEdge, photoEdge, under.isEmpty ? photoEdge : 7 - _lineDrift)
                                : EdgeInsets.fromLTRB(12, 8 - _lineDrift, 11.5, 7 - _lineDrift),
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.stretch,
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                if (photo) ...[
                                  if (over.isNotEmpty) Padding(padding: photoWords.copyWith(top: 5, bottom: 4), child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, mainAxisSize: MainAxisSize.min, children: over)),
                                  AttachmentView(
                                    m: msg,
                                    files: files,
                                    other: other,
                                    room: max - 2 * photoEdge,
                                    corners: photoCorners(radius, words: under.isNotEmpty),
                                    local: out?.file,
                                    stamp: body.isEmpty ? stamp : null,
                                  ),
                                  if (under.isNotEmpty) Padding(padding: photoWords.copyWith(top: 6), child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, mainAxisSize: MainAxisSize.min, children: under)),
                                ] else ...[
                                  ...over,
                                  if (msg.attachment != null) AttachmentView(m: msg, files: files, other: other, room: max - 24, local: out?.file, stamp: voiceOnly ? stamp : null),
                                  ...under,
                                ],
                              ],
                            ),
                          ),
                        // `.stamp.inline { position: absolute; right: 9px; bottom: 5px }`
                        // (14 px with reactions under it).
                        if (inline) Positioned(right: 12, bottom: 6, child: stamp),
                        // `.tk-cheer`: a good moment's ring, 6 px out.
                        if (cheer) const Positioned(left: -6, top: -6, right: -6, bottom: -6, child: IgnorePointer(child: CheerRing())),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        );
      },
    );
    final held = BubbleHold(
      label: mine ? 'Your message' : 'Message from $other',
      // A message waiting to send opens its menu too, to edit it there.
      onHold: out == null || (!failed && out.editOf == null) ? onHold : null,
      onReply: out == null ? onReply : null,
      child: bubble,
    );
    // A product or service tagged: its slip clipped under the message
    // (docs/spec/mobile-app-look.md, "Paper slips").
    final tagged = live != null ? liveTag(msg.mentions) : null;
    // Saved things it shares (saved objects S1), a slip each, the first
    // clipped to it; Save this into the business's Saved.
    final shared = [for (final x in msg.mentions ?? const <LinkMention>[]) if (x.kind == 'saved' && x.saved != null) x];
    final placed = tagged == null && shared.isEmpty
        ? held
        : Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              held,
              if (tagged != null) LiveCard(m: tagged, mine: mine, items: live!.items, whose: live!.whose, stock: live!.stock, onOrder: onOrder),
              for (final (i, x) in shared.indexed)
                TkSlipFrame(
                  key: ValueKey('saved:${x.name}'),
                  width: 308,
                  mine: mine,
                  child: Padding(
                    padding: EdgeInsets.only(left: mine ? 0 : 8, bottom: i == shared.length - 1 ? 5 : 0),
                    child: _clipped(i == 0, SavedCardView(card: x.saved!, mine: mine, clipped: true, onSave: refs == null ? null : () => saveSavedCard(context, refs!.auth, x.saved!, mine: false))),
                  ),
                ),
            ],
          );
    if (!failed) return placed;
    if (out?.editOf != null) {
      // A refused edit: why, and its words as a new message, or away.
      return Column(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          placed,
          Padding(
            padding: const EdgeInsets.only(top: 4, left: 40),
            child: Semantics(
              liveRegion: true,
              child: Text(out?.error ?? '', textAlign: TextAlign.right, style: tkText(size: 12, lineHeight: 1.4, color: t.danger)),
            ),
          ),
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Wrap(
              spacing: 8,
              runSpacing: 6,
              alignment: WrapAlignment.end,
              children: [
                TkSmallButton(label: 'Delete', danger: true, onPressed: onDiscard),
                TkSmallButton(label: 'Send as a new message', primary: true, onPressed: onRetry),
              ],
            ),
          ),
        ],
      );
    }
    return NotSent(error: out?.error ?? '', onRetry: onRetry, onDelete: onDiscard, child: placed);
  }
}

/// The message answered: who wrote it, two lines of it, its photo.
class _Quote extends StatelessWidget {
  const _Quote({required this.reply, required this.mine, required this.other, required this.link, required this.files});
  final LinkMessageReply reply;
  final String link;
  final ChatFiles files;
  final bool mine;
  final String other;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = reply.attachment;
    final whole = LinkMessage(
      id: reply.pairId,
      link: link,
      mine: reply.mine,
      kind: reply.kind,
      body: reply.body,
      card: reply.card,
      attachment: a == null ? null : LinkMessageAttachment(kind: a.kind, type: a.type, size: a.size, name: a.name, w: a.w, h: a.h),
      createdAt: DateTime(2000),
    );
    final taskiem = reply.kind == 'taskiem';
    return QuotePanel(
      margin: const EdgeInsets.only(bottom: 5),
      who: taskiem ? 'Taskiem' : (reply.mine ? 'You' : other),
      // Whose it is is said over it: never "You" twice.
      line: replyLine(whole, other),
      icon: quoteIcon(a?.kind),
      photo: a?.kind == 'photo' ? QuotePhoto(m: whole, files: files) : null,
      ink: quoteInk(context, mine: reply.mine || taskiem, name: other, onGreen: mine),
      ground: mine ? TkQuoteLook.of(context).mine : TkQuoteLook.of(context).theirs,
      lineInk: mine ? t.chatOutMeta : t.muted,
    );
  }
}

/// A bubble with its reaction chips hanging 12 px under it, and
/// `.bubble.has-reactions { margin-bottom: 11px }` kept under it: the chips
/// inside what is laid out (all but a pixel), so a tap on them is theirs.
class _Overhung extends StatelessWidget {
  const _Overhung({required this.child, required this.below, required this.mine, required this.id, required this.radius});
  final Widget? below;
  final bool mine;

  /// The message, and its bubble's corners: the ring round it while it is
  /// the one flashed (opened at it).
  final String id;
  final BorderRadius radius;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final child = flashRing(context, id, radius, this.child);
    if (below == null) return child;
    return Stack(
      clipBehavior: Clip.none,
      children: [
        // The chips hang from the bubble's foot, 6 px over it, as drawn.
        Padding(padding: const EdgeInsets.only(bottom: 18), child: child),
        Positioned(bottom: 0, left: 10, child: below!),
      ],
    );
  }
}

/// `.reaction-chip`s: each emoji, how many when more than one, ours tinted.
class _Reactions extends StatelessWidget {
  const _Reactions({required this.list, this.onReact});
  final List<LinkReaction> list;
  final ValueChanged<String>? onReact;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      label: 'Reactions',
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (final r in list) ...[
            if (r != list.first) const SizedBox(width: 3),
            PopIn(
              key: ValueKey('react ${r.emoji}'),
              child: Semantics(
                container: true,
                button: onReact != null,
                label: '${reactionWords(r)}. ${r.mine == true ? 'Tap to take yours back.' : 'Tap to react the same.'}',
                excludeSemantics: true,
                child: GestureDetector(
                  onTap: onReact == null ? null : () => onReact!(r.emoji),
                  child: Container(
                    constraints: const BoxConstraints(minWidth: 24, minHeight: 24),
                    padding: const EdgeInsets.symmetric(horizontal: 8),
                    decoration: BoxDecoration(
                      color: r.mine == true
                          ? Color.alphaBlend(TkLook.of(context).lime.withValues(alpha: 0.22), TkLook.of(context).card)
                          : TkLook.of(context).card,
                      borderRadius: BorderRadius.circular(999),
                      boxShadow: const [BoxShadow(color: Color(0x26000000), offset: Offset(0, 1), blurRadius: 3)],
                    ),
                    alignment: Alignment.center,
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Text(r.emoji, style: tkText(size: 13, lineHeight: 1)),
                        // "👍 1", as drawn (docs/spec/mobile-app-look.md, "The chat").
                        const SizedBox(width: 4),
                        Text('${r.count}', style: tkText(size: 12, weight: 600, lineHeight: 1, color: r.mine == true ? t.tintText : t.text)),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// A tag in a message's text, as a chip: a product or service with its
/// letters on a small square of its accent and its price, a business with
/// its face; pressed (a business), its conversation.
class TagChip extends StatelessWidget {
  const TagChip({super.key, required this.tag, required this.words, this.onTap});
  final LinkMention tag;

  /// The words as written ("Rice, 50kg bag").
  final String words;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final business = tag.kind == 'business';
    final name = words.replaceFirst(RegExp(r'^[#@]'), '');
    final accents = [
      (look.violet, look.violetInk),
      (look.orange, look.orangeInk),
      (look.blue, look.blueInk),
      (look.teal, look.tealInk),
      (look.lime, look.limeInk),
    ];
    final (fill, ink) = accents[name.codeUnits.fold<int>(0, (a, c) => (a * 31 + c) & 0x7fffffff) % accents.length];
    final price = tag.kind == 'item' && tag.priceKobo != null ? naira(tag.priceKobo!) : null;
    final chip = Container(
      margin: const EdgeInsets.symmetric(vertical: 1),
      padding: const EdgeInsets.fromLTRB(2, 2, 9, 2),
      decoration: BoxDecoration(color: t.text.withValues(alpha: 0.07), borderRadius: BorderRadius.circular(999)),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 240),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 20,
              height: 20,
              alignment: Alignment.center,
              decoration: business
                  ? BoxDecoration(
                      shape: BoxShape.circle,
                      gradient: LinearGradient(begin: Alignment.topLeft, end: Alignment.bottomRight, colors: tkFaceFor(name)),
                    )
                  : BoxDecoration(color: fill.withValues(alpha: 0.22), borderRadius: BorderRadius.circular(7)),
              child: Text(
                tkInitials(name),
                textScaler: TextScaler.noScaling,
                style: tkText(size: 8.5, weight: 800, lineHeight: 1, color: business ? const Color(0xFFFFFFFF) : ink),
              ),
            ),
            const SizedBox(width: 5),
            Flexible(
              child: Text(
                name,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: tkText(size: 14.5, weight: 600, lineHeight: 1.3, color: t.text),
              ),
            ),
            if (price != null) ...[
              const SizedBox(width: 5),
              // The name gives way first; the price keeps up to half the chip.
              Flexible(
                child: Text(price, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 12, weight: 500, lineHeight: 1.3, color: t.muted)),
              ),
            ],
          ],
        ),
      ),
    );
    final said = '${business ? '@' : '#'}$name${price != null ? ', $price${(tag.unit ?? '').isNotEmpty ? ' a ${tag.unit}' : ''}' : ''}';
    if (onTap == null) return Semantics(label: said, excludeSemantics: true, child: chip);
    return Semantics(
      link: true,
      label: said,
      onTap: onTap,
      excludeSemantics: true,
      child: GestureDetector(onTap: onTap, child: chip),
    );
  }
}

/// A message's info, as a group's (showReadBy): the message as it stands in
/// the chat, when it was sent and read, and who gave which reaction.
class _MessageInfo extends StatelessWidget {
  const _MessageInfo({required this.m, required this.other, required this.now});
  final LinkMessage m;
  final String other;
  final DateTime now;

  /// "Tunde", "You and Sade", "Ada and 2 more"; how many alone when nobody
  /// is named.
  static String _who(LinkReaction r) {
    final by = r.by ?? const <String>[];
    if (by.isEmpty) return r.count == 1 ? '1 person' : '${r.count} people';
    final more = r.count - by.length;
    final said = more > 0 ? [...by, '$more more'] : by;
    return said.length == 1 ? said.single : '${said.take(said.length - 1).join(', ')} and ${said.last}';
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final reactions = m.reactions ?? const <LinkReaction>[];
    return TkSheet(
      title: 'Message info',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          // The message as it stands in the chat.
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 6, 4, 8),
            child: ClipRRect(
              borderRadius: BorderRadius.circular(18),
              child: WallpaperBox(
                ground: t.chatWallpaper,
                doodle: t.chatDoodle,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(12, 14, 12, 14),
                  child: BubbleFrame(
                    mine: m.mine,
                    first: true,
                    last: true,
                    inline: false,
                    stamp: Text(clock(m.createdAt), style: tkText(size: 12, lineHeight: 1.3, color: t.muted)),
                    children: [Text(m.kind == 'taskiem' ? previewLine(m, other) : replyLine(m, other), maxLines: 3, overflow: TextOverflow.ellipsis, style: tkText(size: 16, lineHeight: 1.35, color: t.text))],
                  ),
                ),
              ),
            ),
          ),
          TkPanel(
            inset: 56,
            children: [
              TkListRow(title: m.mine ? 'Sent' : 'Received', icon: 'b-check', trailing: TkEndWords(whenWords(m.createdAt, now)), chevron: false),
              TkListRow(title: m.mine ? 'Read by $other' : 'Read by you', titleLines: 2, icon: 'b-eye', trailing: TkEndWords(m.readAt == null ? 'Not yet' : whenWords(m.readAt!, now)), chevron: false),
            ],
          ),
          if (reactions.isNotEmpty)
            TkSection(
              title: 'Reactions',
              count: reactions.fold<int>(0, (n, r) => n + r.count),
              inset: 56,
              children: [
                for (final r in reactions)
                  TkListRow(
                    title: _who(r),
                    titleLines: 3,
                    leading: SizedBox(width: 28, child: Center(child: Text(r.emoji, style: tkText(size: 23, lineHeight: 1.2)))),
                    semanticsLabel: '${r.emoji} ${_who(r)}',
                    chevron: false,
                  ),
              ],
            ),
        ],
      ),
    );
  }
}

/// Forward to: the businesses linked with us, up to five. Closes with the
/// names it went to.
class _ForwardTo extends StatefulWidget {
  const _ForwardTo({required this.data, required this.all, required this.to});
  final ConversationData data;
  final List<LinkMessage> all;
  final List<LinkConversation> to;

  @override
  State<_ForwardTo> createState() => _ForwardToState();
}

class _ForwardToState extends State<_ForwardTo> {
  static const _most = 5;
  final _picked = <String>[];
  bool _busy = false;
  String? _wrong;

  ChatsData get _chats => widget.data.chats;

  void _toggle(String link) {
    if (_busy) return;
    if (!_picked.contains(link) && _picked.length >= _most) return showTkToast(context, 'At most $_most chats at once.', error: true);
    setState(() {
      _wrong = null;
      if (!_picked.remove(link)) _picked.add(link);
    });
  }

  Future<void> _send() async {
    setState(() => (_busy = true, _wrong = null));
    try {
      for (final m in widget.all) {
        await _chats.auth.transport.send('POST', '/v1/link-chats/${widget.data.conv.link}/forward', body: {'message': m.id, 'to': _picked});
      }
      if (mounted) Navigator.of(context).pop([for (final k in _picked) widget.to.where((c) => c.link == k).first.name]);
    } on Object catch (e) {
      if (mounted) setState(() => (_wrong = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    // A logo read since.
    listenable: _chats,
    builder: (context, _) {
      final logos = {for (final c in widget.to) c.link: c.logo ? _chats.logo(c.business) : null};
      String how(LinkConversation c) => switch (_chats.links.where((l) => l.id == c.link).firstOrNull) { final l? => roleLine(l.role), null => '' };
      return ChatPickView(
        transport: _chats.auth.transport,
        title: 'Forward to',
        what: widget.all.length == 1 ? replyLine(widget.all.single, widget.data.conv.name) : '${widget.all.length} messages',
        max: _most,
        hint: 'Search a business',
        empty: 'No other linked businesses',
        emptyLine: 'Link with another business to forward to it.',
        rows: [for (final c in widget.to) (key: c.link, name: c.name, sub: [how(c), if (c.archived) 'Archived'].where((s) => s.isNotEmpty).join(' · '), photo: null, group: false)],
        face: (c) => ChatAvatar(name: c.name, logo: logos[c.key], size: 46, letterSize: 16),
        picked: _picked,
        onToggle: _toggle,
        onSend: _send,
        wrong: _wrong,
        busy: _busy,
      );
    },
  );
}
