// A person's chats with businesses, on **You** (docs/spec/taskiem-for-everyone.md
// §7, §8.3, §14, §15): the list (`GET /v1/me/chats`, unread, archived) and
// one conversation through the customer door (`/v1/me/chats/{id}…`): words,
// photos, voice notes and files, read ticks and typing; the business's
// hours under its name; the notice, said once on starting, of what the
// business sees; "Get offers from {business}?" asked once; offers marked
// Offer with **Stop offers from {business}** under them; the tools (their
// shop, Book, your orders with them, Pay); and the menu: Mute, Archive,
// offers, Block and Report.
//
// A business with its own WhatsApp number (§11): once the person's chat
// there, from the phone on their account, is joined to this one, its
// messages show here too, marked "on WhatsApp", and the head says "Your
// WhatsApp chat with them is here too". What the person writes goes in the
// app.

import 'saved_picks.dart';
import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../app/notify.dart' show PhoneNotifications;
import '../app/prefs.dart' show Prefs;
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show errorWords;
import 'attach_tray.dart' show AttachColour, AttachItem;
import '../kit/icon.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/kit.dart';
import '../kit/photo_bubble.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/load_more.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/motion.dart' show TkIn;
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/page.dart' show TkPageScreen;
import '../kit/polling.dart';
import '../kit/sheet.dart';
import '../kit/slip.dart' show TkSlipFrame;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'book_sheet.dart' show showBookSheet;
import 'doc_slip.dart' show docSlipWidth;
import 'cards.dart' show CardButton, DiaryLine, PayWays, chatCardColor, onChatCard;
import 'chats.dart' show ChatRow, ChatRowsCard, unreadGreen;
import 'claims.dart' show openPaidAnotherWay;
import 'composer.dart';
import 'edits.dart';
import 'discover.dart' show DiscoverProfileScreen;
import 'door.dart';
import '../voice/voice_customers.dart';
import 'link_preview.dart' show ComposerPreview;
import 'rating.dart' show openRateSheet;
import 'pay_from_wallet.dart' show WalletPays, payFromWallet;
import 'pay_transfer.dart' show BankDetailsCard, InvoiceTransferSource, OrderTransferSource, TransferLive, TransferNow, TransferSource, payMyInvoice;
import 'receipts.dart' show openCreditPage, openDocPdf, openReceiptPage, receiptVoidWords, youPaidWords;
import 'made_tools.dart' show MadeRun;
import 'my_chat_their_tools.dart' show TheirAnswer, TheirRuns, unblockFirst;
import 'shop.dart' show openShop;
import 'my_chat_tools.dart';
import 'people.dart' show PeopleReportFields, PersonFace;
import 'groups.dart' show askSure, groupListLine;
import 'people_cards.dart' show shareWithPeople;
import 'people_live.dart';
import 'thread.dart';
import 'unsent.dart';
import 'save_as.dart' show saveAsItems, saveNamed;
import 'saved_card.dart' show askShare, saveSavedCard, sendSaved;
import 'words.dart';
import 'saved_files.dart' show attachSavedFile;
import 'menu.dart' show HeldActs, MenuItem, MessageSelection, SelectionHead, SelectionScope;
import 'pay_collect.dart' show PayListBar;
import 'sales.dart' show SalesWith, movesSales, openSaleOf, openSales, salesNote;


/// The words for a failure, as the chats say them.
String sayFailure(Object e) => switch (e) {
  ApiError() => e.message,
  Offline() => 'You’re offline. Try again when you’re back online.',
  _ => 'Something went wrong. Try again.',
};

/// Opens a person's chat by its id over You (its notice said once, the box
/// started with [draft], and a tool opened over it: `shop` or `book`).
typedef OpenMyChat = Future<void> Function(String id, {String? notice, String draft, String? tool});

/// The person's chat with [business]: [chat] when they have one, else
/// started (`POST /v1/me/chats {business_id, from}`), then opened with
/// [open]. A refusal is said as a toast.
///
/// One at a time for each [open] (each You): pressed again while a chat is
/// being started or is open (a second tap on Chat, Chat about this), nothing
/// more happens, so no second chat is started and none opens twice.
///
/// From Discover, a first chat is asked about before anything is sent
/// ([askFirstChat]): [name] is the business's, until its profile says it.
Future<void> chatWithBusiness(
  BuildContext context,
  Auth auth,
  OpenMyChat open, {
  required String business,
  String? chat,
  required String from,
  String draft = '',
  String? tool,
  String name = '',
}) async {
  if (!_opening.add(open)) return;
  try {
    if (from == 'discover' && (chat ?? '').isEmpty) {
      try {
        final p = await auth.api.discoverProfile(business: business);
        (chat, name) = (p.chat, p.name);
      } on Object {
        // Not read: asked all the same.
      }
    }
    if (from == 'shared' && (chat ?? '').isEmpty) {
      try {
        chat = (await auth.api.listMyChats()).chats.where((c) => c.business == business).firstOrNull?.id;
      } on Object {
        // Not read: asked all the same.
      }
    }
    if (chat != null && chat.isNotEmpty) return await open(chat, draft: draft, tool: tool);
    if ((from == 'discover' || from == 'shared') && (!context.mounted || !await askFirstChat(context, name))) return;
    final c = await auth.api.startMyChat(body: StartMyChatRequest(businessId: business, from: from));
    await open(c.id, notice: c.notice, draft: draft, tool: tool);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
  } finally {
    _opening.remove(open);
  }
}

/// Before a first chat with a business found in Discover, or on a card a
/// friend shared: what it will see
/// of the person, in the words of the chat's own notice. Nothing is sent to
/// it until they agree.
Future<bool> askFirstChat(BuildContext context, String name) => askSure(
  context,
  title: name.isEmpty ? 'Start a chat?' : 'Start a chat with $name?',
  body:
      '${name.isEmpty ? 'The business' : name} will see your name and phone number, for your orders and deliveries. '
      'Messages with businesses can be read by Taskiem to help with your orders.',
  ok: 'Start the chat',
  face: name,
  icon: 'b-chat',
);

/// The [OpenMyChat]s opening a chat now (a tear-off of the same home is
/// equal to itself, so one home opens one chat at a time).
final _opening = <OpenMyChat>{};

/// How often an open conversation reads again (CustomerChat.tsx's 4 s).
const _poll = Duration(seconds: 4);

// --- the list ---

/// One of the lists of chats read a page at a time (200 a page, newest
/// first): the first page read again each time, the pages after it kept
/// as read with "Show more" (`before` the last page's `next`).
class ChatPages {
  List<ChatListItem> _first = const [];
  List<ChatListItem> _later = const [];

  /// There are more after the last page read.
  bool more = false;
  String? _next;

  /// The rows: the first page, then the later pages' rows not in it.
  List<ChatListItem> get rows {
    final seen = {for (final c in _first) c.id};
    return [..._first, for (final c in _later) if (seen.add(c.id)) c];
  }

  /// The first page read again; the later pages kept.
  void first(List<ChatListItem> chats, {required bool more, String? next}) {
    _first = chats;
    if (_later.isEmpty) {
      this.more = more;
      _next = more ? next : null;
    }
  }

  /// The page after the last read.
  void after(List<ChatListItem> chats, {required bool more, String? next}) {
    _later = [..._later, ...chats];
    this.more = more;
    _next = more ? next : null;
  }

  String? get next => _next;

  void clear() {
    _first = const [];
    _later = const [];
    more = false;
    _next = null;
  }
}

/// You's one Chats list (people-chatting §7, §17 Q6): chats with businesses
/// and with people together, latest first, each marked by its kind; how
/// many are unread, how many requests wait, and the archived ones apart
/// (`GET /v1/me/conversations`, a page at a time). A server without people
/// chats answers 404 there: its chats with businesses alone
/// (`GET /v1/me/chats`).
class MyChats extends ChangeNotifier {
  /// [live]: You's live connection; a people chat's change it tells reads
  /// the list again at once (a burst once).
  MyChats(this.auth, {this.live}) {
    _events = live?.events.listen((_) => _heard());
    _groupEvents = live?.groupEvents.listen((_) => _heard());
  }

  void _heard() {
    _soon?.cancel();
    _soon = Timer(const Duration(milliseconds: 400), () {
      if (_disposed) return;
      final when = whenSeen;
      if (when == null) {
        unawaited(load());
      } else {
        when(() => unawaited(load()));
      }
    });
  }

  StreamSubscription<GroupLiveEvent>? _groupEvents;

  /// The screen showing the list (You): a change the connection tells is
  /// read at once while it is seen, else once when it is on top again
  /// (Polling's readWhenSeen). Unset, it is read at once.
  void Function(VoidCallback read)? whenSeen;
  final Auth auth;
  final PeopleLive? live;
  StreamSubscription<PeopleLiveEvent>? _events;
  Timer? _soon;

  List<ChatListItem>? chats;
  List<ChatListItem> archived = const [];

  /// Unread in every chat of the list, not the page alone.
  int unread = 0;

  /// Message requests waiting (people-chatting §7).
  int requests = 0;

  /// Invites to groups waiting (§9, A3), beside the requests.
  int invites = 0;
  String? error;
  bool _disposed = false;

  /// The pages read of the chats, and of the archived ones.
  final _open = ChatPages();
  final _away = ChatPages();

  /// The server has no one list (an older one): no pages.
  bool _old = false;

  /// There are more chats (or archived ones) than read so far.
  bool get more => !_old && _open.more;
  bool get moreArchived => !_old && _away.more;

  static ChatListItem _business(PersonChat c) => ChatListItem(
    kind: 'business',
    id: c.id,
    name: c.name,
    businessId: c.business,
    last: c.last,
    lastMine: c.lastMine,
    lastAt: c.lastAt,
    unread: c.unread,
    muted: c.muted,
    archived: c.archived,
    blocked: c.blocked,
  );

  void _show() {
    chats = _open.rows.where((c) => !c.archived).toList();
    archived = _away.rows.where((c) => c.archived).toList();
  }

  Future<void> load() async {
    try {
      try {
        final r = await auth.api.listAllMyChats();
        _old = false;
        _open.first(r.chats, more: r.more, next: r.next);
        unread = r.unread;
        requests = r.requests;
        invites = r.invites;
        error = null;
        try {
          final a = await auth.api.listAllMyChats(archived: '1');
          _away.first(a.chats, more: a.more, next: a.next);
        } on Object {
          // Read again next time.
        }
        _show();
      } on ApiError catch (e) {
        if (e.status != 404) rethrow;
        _old = true;
        final r = await auth.api.listMyChats();
        chats = r.chats.where((c) => !c.archived).map(_business).toList();
        unread = r.unread;
        requests = 0;
        error = null;
        try {
          archived = (await auth.api.listMyChats(archived: '1')).chats.where((c) => c.archived).map(_business).toList();
        } on Object {
          // Read again next time.
        }
      }
    } on ApiError catch (e) {
      // A server without chats yet answers 404: none to show.
      if (e.status == 404) {
        chats = const [];
      } else {
        error = e.message;
      }
    } on Object catch (e) {
      error = sayFailure(e);
    }
    if (!_disposed) notifyListeners();
  }

  /// The next page of the chats ([archivedOnes]: of the archived ones).
  Future<void> loadMore({bool archivedOnes = false}) async {
    final pages = archivedOnes ? _away : _open;
    final next = pages.next;
    if (_old || !pages.more || next == null) return;
    try {
      final r = await auth.api.listAllMyChats(archived: archivedOnes ? '1' : null, before: next);
      if (_disposed) return;
      pages.after(r.chats, more: r.more, next: r.next);
      if (!archivedOnes) {
        unread = r.unread;
        requests = r.requests;
        invites = r.invites;
      }
      _show();
    } on Object {
      // Shown again as Show more.
    }
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _soon?.cancel();
    _events?.cancel();
    _groupEvents?.cancel();
    super.dispose();
  }
}

/// A business row's trust line, in the head's words (`verified`).
String listTrustWords(ChatListItemVerified? v) =>
    v == null ? '' : verifiedWords(PersonChatVerified(phone: v.phone, business: v.business, payments: v.payments, months: v.months));

/// A chat's line in the list: theirs, or yours with "You:".
String myChatPreview(ChatListItem c) {
  if (c.blocked) return 'You blocked them';
  if (c.gone == true && c.last.isEmpty) return 'This account was deleted';
  if (c.suspended == true) return 'This account can’t get messages right now';
  if (c.waiting == true && c.last.isEmpty) return 'Waiting for them to accept';
  if (c.last.isEmpty) return 'No messages yet';
  return '${c.lastMine ? 'You: ' : ''}${c.last}';
}

/// The rows of your chats (You's Chats, and Archived), two lines each as
/// the business's Chats: the name (a small shield after a checked
/// business's) and the time; the last line (or typing…) and the unread
/// count. A business's trust words and a group are said, not written.
class MyChatRows extends StatelessWidget {
  const MyChatRows({super.key, required this.chats, required this.now, required this.onOpen, this.transport, this.live});
  final List<ChatListItem> chats;
  final DateTime now;
  final ValueChanged<ChatListItem> onOpen;

  /// You's live connection: who is typing, who is online now.
  final PeopleLive? live;

  /// For a person's photo.
  final Transport? transport;

  @override
  Widget build(BuildContext context) => Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: rows(context));

  /// Each chat's row, to lay in a [ChatRowsCard] with others (a hairline
  /// between them).
  List<Widget> rows(BuildContext context) {
    final t = TkTheme.tokens(context);
    return [for (final c in chats) _row(context, c, t)];
  }

  Widget _row(BuildContext context, ChatListItem c, TkTokens t) {
    if (c.kind == 'group') return _group(context, c, t);
    final person = c.kind == 'person';
    final said = live?.presenceOf(c.id);
    final online = person && (said != null ? said.online == true : c.person?.online == true);
    final typing = person && live?.typing.contains(c.id) == true && c.blocked != true && c.gone != true;
    final trust = c.kind == 'business' ? listTrustWords(c.verified) : '';
    final line = typing
        ? Text('typing…', maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 15, weight: 600, color: unreadGreen(context)))
        : Text(myChatPreview(c), maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 15, color: t.muted));
    return Semantics(
      // Online, typing and a business's trust are said, not only drawn.
      label: person ? ['Chat with a person', if (online) 'online', if (typing) 'typing'].join(', ') : (trust.isEmpty ? 'Chat with a business' : 'Chat with a business, $trust'),
      container: true,
      child: ChatRow(
        key: ValueKey('row my ${c.id}'),
        title: c.name,
        letter: c.name,
        avatar: c.kind == 'person' && transport != null
            ? PersonFace(name: c.name, transport: transport!, photo: c.person?.photo, size: _faceSize(context), online: online)
            // A business's logo, as Orders and the chat's head show it.
            : (c.kind == 'business' && c.photo != null ? BusinessFace(name: c.name, urls: c.photo!.urls, size: _faceSize(context)) : null),
        shield: trust.isNotEmpty,
        time: chatTime(c.lastAt, now),
        preview: line,
        unread: c.unread,
        muted: c.muted,
        onTap: () => onOpen(c),
      ),
    );
  }
}

/// A face as large as the list's others: larger in the open look.
double _faceSize(BuildContext context) => TkOpen.on(context) ? 54 : 48;

extension on MyChatRows {
  /// A group's row: its photo, who wrote last and what (or who is typing),
  /// an @ when an unread message mentions you, its unread count.
  Widget _group(BuildContext context, ChatListItem c, TkTokens t) {
    final g = c.group;
    final typing = live?.groupTyping[c.id] ?? const <String>[];
    final mentioned = g?.mentioned == true && c.unread > 0;
    final words = g == null ? myChatPreview(c) : groupListLine(g);
    final green = unreadGreen(context);
    final line = typing.isNotEmpty && g?.left != true
        ? Text(typing.length == 1 ? 'typing…' : '${typing.length} typing…', maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 15, weight: 600, color: green))
        : Text.rich(
            TextSpan(
              children: [
                if (mentioned) TextSpan(text: '@ ', style: tkText(size: 15, weight: 700, color: green)),
                TextSpan(text: words),
              ],
            ),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            softWrap: false,
            style: tkText(size: 15, color: t.muted),
          );
    return Semantics(
      label: ['A group', if (mentioned) 'you were mentioned', if (typing.isNotEmpty) 'typing', if (g?.left == true) 'you are no longer in it'].join(', '),
      container: true,
      child: ChatRow(
        key: ValueKey('row my ${c.id}'),
        title: c.name,
        letter: c.name,
        avatar: transport == null ? null : PersonFace(name: c.name, transport: transport!, photo: g?.photo, size: _faceSize(context)),
        time: chatTime(c.lastAt, now),
        preview: line,
        unread: c.unread,
        muted: c.muted,
        onTap: () => onOpen(c),
      ),
    );
  }
}

/// You > Archived: the chats put away, each opened as any other.
class ArchivedChatsScreen extends StatefulWidget {
  const ArchivedChatsScreen({super.key, required this.data, required this.onOpen, this.now = DateTime.now});
  final MyChats data;
  final Future<void> Function(ChatListItem c) onOpen;
  final DateTime Function() now;

  @override
  State<ArchivedChatsScreen> createState() => _ArchivedChatsScreenState();
}

class _ArchivedChatsScreenState extends State<ArchivedChatsScreen> {
  @override
  Widget build(BuildContext context) => TkOpen(
    child: ListenableBuilder(
      listenable: Listenable.merge([widget.data, ?widget.data.live]),
      builder: (context, _) => TkPageScreen(
        title: 'Archived',
        backLabel: 'Back to Chats',
        onRefresh: widget.data.load,
        children: [
          if (widget.data.archived.isEmpty)
            const TkEmpty(mark: 'b-inbox', ring: true, title: 'No archived chats', line: 'Chats you archive show here.')
          else
            Builder(
              builder: (context) => TkPanel(
                inset: 82,
                children: [
                  for (final r in MyChatRows(chats: widget.data.archived, now: widget.now(), onOpen: widget.onOpen, transport: widget.data.auth.transport, live: widget.data.live).rows(context))
                    Padding(padding: const EdgeInsets.only(left: 4), child: r),
                ],
              ),
            ),
          if (widget.data.moreArchived) TkLoadMore(label: 'Show more chats', onMore: () => widget.data.loadMore(archivedOnes: true)),
        ],
      ),
    ),
  );
}

// --- one conversation ---

/// A message of the conversation; one of yours on its way is [local], with
/// its file, and [failed] when it could not go ([unsent] says why).
class MyLine {
  MyLine(this.m, {this.local = false, this.file, this.run, this.voice, this.unsent});
  final PersonMessage m;

  /// A voice note's words and what came of it, or the business's answer
  /// at once (voice V7, voice_customers.dart).
  final VoiceParts? voice;
  final bool local;
  final PickedFile? file;

  /// One of their tools' runs started here: its answer, in its place
  /// (my_chat_their_tools.dart).
  final MadeRun? run;
  final Unsent? unsent;
  bool get failed => unsent?.failed == true;
  String get id => m.id;
}

List<MyLine> _merge(List<MyLine> cur, List<MyLine> more) {
  final by = {for (final m in cur) m.id: m};
  for (final m in more) {
    by[m.id] = m;
  }
  return by.values.toList()
    ..sort((a, b) {
      final t = a.m.createdAt.compareTo(b.m.createdAt);
      return t != 0 ? t : a.id.compareTo(b.id);
    });
}

/// What a person's conversation with a business shows, read every few
/// seconds while it is seen (its screen polls: not while the app is put
/// away or another screen covers it).
class MyChatData extends ChangeNotifier {
  MyChatData(this.auth, this.id, {this.follow = true, this.notice, this.prefs, DateTime Function()? now}) : now = now ?? DateTime.now;
  final Auth auth;
  final String id;

  /// What this phone keeps: the way an invoice was last paid to this
  /// business comes first on Pay.
  final Prefs? prefs;

  /// The chat's screen, open: puts words in its box (the shop's Ask about
  /// this, shop.dart). None while it is not open.
  ValueChanged<String>? onAsk;

  /// Read again every few seconds while seen (the screen polls).
  final bool follow;
  final DateTime Function() now;

  /// Whether the conversation is seen now: the app in front and it on top
  /// (its screen says). Messages are marked read only then.
  bool Function() seen = appInFront;

  /// Said once, on starting: what the business sees of you, and that
  /// Taskiem may read business conversations (§14). Put away with OK.
  String? notice;

  TaskiemApi get api => auth.api;
  String get base => '/v1/me/chats/${Uri.encodeComponent(id)}';

  /// The tag of this conversation's notifications (`you:{id}`): none shows
  /// while it is on the screen.
  String get tag => 'you:$id';

  PersonChat? chat;

  /// Said once in the thread, once the person has sent a voice note here
  /// (voice V7): "Voice notes you send are kept 30 days so … can play them
  /// back."
  String? voiceNotice;
  List<MyLine>? messages;
  bool hasOlder = false;
  String? error;
  bool offline = false;

  /// The business erased the person's details: the conversation is closed
  /// (the server's words).
  String? closed;

  /// Why nothing more can be written here: said as it opens, or by a
  /// message refused.
  String? get closedWords => closed ?? chat?.closed;

  /// What a change from the menu could not do, said once by the screen.
  String? actionError;
  bool _disposed = false;
  int _localN = 0;
  bool _loadingOlder = false;

  /// Older pages were read (Load older): kept across reads of the latest
  /// page while the server has more before it; [_olderMore] is whether
  /// there are more before the oldest read.
  bool _olderLoaded = false;
  bool _olderMore = false;
  bool _pulling = false;
  bool _reading = false;
  DateTime _typedAt = DateTime(2000);

  /// What was written here and has not gone, and what changed here while a
  /// page was being read (unsent.dart).
  late final UnsentList _unsent = UnsentList.of(auth, 'business:$id')..follow(_unsentTold);
  final _since = SinceAsked<MyLine>();

  /// [m] as it is now, in the thread.
  void _put(PersonMessage m) {
    final line = MyLine(m);
    _since.put(m.id, line);
    messages = _merge(messages ?? const [], [line]);
  }

  void _unsentTold(Object? sent) {
    if (_disposed) return;
    // Away from the newest, the latest page has it when it is read.
    if (detached) return;
    if (sent is PersonMessage) _put(sent);
    messages = _withUnsent(messages ?? const []);
    _changed();
  }

  /// [list] with the messages not sent yet, as they stand now.
  List<MyLine> _withUnsent(List<MyLine> list) => detached
      ? list
      : _merge([for (final l in list) if (l.unsent == null) l], [
          for (final u in _unsent.lines)
            MyLine(
              PersonMessage(
                id: u.id,
                mine: true,
                kind: 'text',
                body: u.words,
                createdAt: u.at,
                attachment: switch (u.file) {
                  null => null,
                  final f => ChatAttachment(kind: f.photo ? 'photo' : (f.type.startsWith('audio/') ? 'voice' : 'file'), name: f.name, size: f.bytes.length, type: f.type),
                },
              ),
              local: true,
              file: u.file,
              unsent: u,
            ),
        ]);

  /// Your copy's files: photos, voice notes and PDFs, fetched as shown.
  late final ChatFiles files = ChatFiles(auth.transport, pathOf: (m) => '$base/files/${Uri.encodeComponent(m.id)}');

  String get name => chat?.name ?? 'Business';

  Future<void> open() => Future.wait([_chat(), _pull(first: true)]);

  /// Read again (the screen's poll, while the conversation is seen).
  void poll() {
    if (_disposed) return;
    _pull(first: false);
    _chat();
  }

  Future<void> refresh() => Future.wait([_chat(), _pull(first: false)]);

  Future<void> _chat() async {
    if (_reading) return;
    _reading = true;
    try {
      final j = await auth.transport.send('GET', base);
      final c = PersonChat.fromJson(j as Map<String, dynamic>);
      if (_disposed) return;
      chat = c;
      voiceNotice = j['voice_notice'] is String ? j['voice_notice'] as String : null;
      _changed();
    } on Object catch (e) {
      _fail(e);
    } finally {
      _reading = false;
    }
  }

  Future<void> _pull({required bool first}) async {
    // One read at a time: a slow answer never lands over a newer one.
    if (_pulling && !first) return;
    _pulling = true;
    final turn = _since.ask();
    try {
      final (out, parts) = await _page();
      if (_disposed || _since.late(turn)) return;
      // Opened at an older message: the newest page waits for Back to it.
      if (detached && !first) return;
      final page = [for (final m in out.messages) MyLine(m, voice: parts[m.id])];
      // A payment, receipt or order that came in: the menu's Sales note
      // read again.
      final had = messages == null || first ? null : {for (final m in messages!) m.id};
      if (had != null && page.any((x) => !had.contains(x.id) && movesSales(x.m.card?.type))) unawaited(readSales());
      // Older messages read before stay while the server has more before
      // the latest page; when it has none, the page is the whole chat.
      final from = page.isEmpty ? null : page.first.m.createdAt;
      final kept = (messages ?? const <MyLine>[]).where((m) => m.local || (out.more && from != null && m.m.createdAt.isBefore(from))).toList();
      if (!out.more) _olderLoaded = false;
      hasOlder = _olderLoaded ? _olderMore : out.more;
      messages = _withUnsent(_merge(kept, _since.over(page, turn, id: (l) => l.id, shown: messages ?? const [])));
      offline = false;
      error = null;
      _changed();
      // Marked read only while the conversation is seen.
      if (seen() && out.messages.any((m) => !m.mine && m.readAt == null)) await api.readMyChat(id: id);
    } on Object catch (e) {
      _fail(e);
    } finally {
      _pulling = false;
    }
  }

  /// A page of messages (listMyChatMessages), with what voice adds to
  /// each as the server sent it.
  Future<(ListMyChatMessagesResponse, Map<String, VoiceParts>)> _page({String? before}) async {
    final j = await auth.transport.send('GET', '$base/messages', query: {'before': ?before});
    return (ListMyChatMessagesResponse.fromJson(j as Map<String, dynamic>), VoiceParts.ofPage(j));
  }

  /// Your voice notes kept for the business (voice V7), played from here.
  late final ChatFiles voices = ChatFiles(auth.transport, pathOf: (m) => '$base/messages/${Uri.encodeComponent(m.id)}/voice');

  /// The page before the oldest shown.
  Future<void> older() async {
    final oldest = messages?.where((m) => !m.local).firstOrNull;
    if (oldest == null || _loadingOlder) return;
    _loadingOlder = true;
    try {
      final (out, parts) = await _page(before: oldest.id);
      if (_disposed) return;
      messages = _merge(messages ?? const [], [for (final m in out.messages) MyLine(m, voice: parts[m.id])]);
      _olderLoaded = true;
      _olderMore = out.more;
      hasOlder = out.more;
      _changed();
    } on Object catch (e) {
      _fail(e);
    } finally {
      _loadingOlder = false;
    }
  }

  void _fail(Object e) {
    if (_disposed) return;
    // Opened with no connection: what could not go still shows.
    if (e is Offline && messages == null && _unsent.lines.isNotEmpty) messages = _withUnsent(const []);
    if (e is Offline && messages != null) {
      offline = true;
    } else {
      error = e is Offline ? 'You’re offline. The conversation shows when you’re back online.' : sayFailure(e);
    }
    _changed();
  }

  /// You are typing: said to the business at most every 3 seconds; never
  /// while either side has blocked the other (the server refuses it).
  void typing() {
    final c = chat;
    if (c == null || c.blocked || c.blockedYou || closedWords != null) return;
    final at = now();
    if (at.difference(_typedAt).abs() < const Duration(seconds: 3)) return;
    _typedAt = at;
    unawaited(api.typingInMyChat(id: id).catchError((Object _) {}));
  }

  /// Words, or a file with its caption: shown at once with a clock, then
  /// the server's copy; one that could not go stays, to retry or delete.
  Future<void> send(String text, {PickedFile? file, Object? preview}) async {
    final words = text.trim();
    if (words.isEmpty && file == null) return;
    // Away from the newest, writing takes the thread back there first.
    if (detached) await toLatest();
    await _go(Unsent('${now().millisecondsSinceEpoch}-${++_localN}-${uuid4().substring(0, 8)}', words, now(), file: file, preview: preview));
  }

  /// One not sent, tried again: the same message to the server.
  Future<void> retry(Unsent u) async {
    if (u.failed) await _go(u);
  }

  void discard(Unsent u) => _unsent.drop(u);

  Future<void> _go(Unsent u) async {
    final file = u.file;
    error = null;
    _unsent.going(u);
    try {
      final PersonMessage sent;
      if (file != null) {
        final j = await auth.transport.upload('$base/files', bytes: file.bytes, filename: file.name, type: file.type, fields: {'client_id': u.client, if (u.words.isNotEmpty) 'text': u.words});
        sent = PersonMessage.fromJson((j as Map).cast<String, dynamic>());
        unawaited(files.keep(sent.id, Uint8List.fromList(file.bytes)));
      } else {
        sent = await api.sendMyChatMessage(id: id, body: SendMyChatMessageRequest(text: u.words, clientId: u.client, preview: u.preview));
      }
      _unsent.went(u, sent);
    } on Object catch (e) {
      final why = e is ApiError && e.status == 429 ? tooFastToRetry : sayFailure(e);
      if (!_disposed) {
        if (e is ApiError && e.status == 409 && e.message.contains('erased')) {
          closed = e.message;
        } else {
          error = why;
        }
        unawaited(_chat());
      }
      _unsent.failed(u, why);
    }
  }

  /// One of the person's own saved things shared with the business as a
  /// card (saved objects S1), with [ask]'s yes when the server wants one
  /// before what is sensitive.
  Future<void> shareSaved(String saved, Future<bool> Function(String question) ask) async {
    final client = '${now().millisecondsSinceEpoch}-${++_localN}-${uuid4().substring(0, 8)}';
    try {
      final sent = await sendSaved(
        (confirm) => api.sendMyChatMessage(
          id: id,
          body: SendMyChatMessageRequest(card: SendMyChatMessageRequestCard(type: 'saved', saved: SavedShare(id: saved, owner: 'mine', confirm: confirm)), clientId: client),
        ),
        ask,
      );
      if (sent == null || _disposed) return;
      _put(sent);
      error = null;
    } on Object catch (e) {
      if (_disposed) return;
      if (e is ApiError && e.status == 409 && e.message.contains('erased')) {
        closed = e.message;
      } else {
        error = e is ApiError && e.status == 429 ? 'You are sending too fast. Wait a moment and try again.' : sayFailure(e);
      }
      unawaited(_chat());
    }
    _changed();
  }

  /// Your settings with them: mute, archive, offers, the offers question
  /// passed over. False if refused ([actionError] says why).
  Future<bool> put({bool? muted, bool? archived, bool? offers, bool? offersAsked}) async {
    try {
      final c = await api.putMyChat(id: id, body: PutMyChatRequest(muted: muted, archived: archived, offers: offers, offersAsked: offersAsked));
      if (_disposed) return true;
      chat = c;
      actionError = offers != null && c.offersRefused == true ? '$name is not taking messages from you, so your answer about offers was not saved.' : null;
      _changed();
      return actionError == null;
    } on Object catch (e) {
      actionError = sayFailure(e);
      _changed();
      return false;
    }
  }

  /// Block them (they can no longer write to you; nothing is deleted), or
  /// unblock.
  Future<bool> block(bool on) async {
    try {
      final c = on ? await api.blockBusiness(id: id) : await api.unblockBusiness(id: id);
      if (_disposed) return true;
      chat = c;
      actionError = null;
      _changed();
      return true;
    } on Object catch (e) {
      actionError = sayFailure(e);
      _changed();
      return false;
    }
  }

  /// Edits one of ours (chat-previews-and-editing.md §3.2): the new words
  /// and "Edited" at once, put back if the business's side refuses (an
  /// order read from it, its time over); the refusal answered, null when
  /// saved.
  Future<Object?> editMessage(PersonMessage m, String text) async {
    void put(PersonMessage x) {
      _put(x);
      _changed();
    }

    put(PersonMessage.fromJson({...m.toJson(), 'body': text, 'edited_at': DateTime.now().toUtc().toIso8601String(), 'edits': (m.edits ?? 0) + 1}));
    try {
      put(await api.editMyChatMessage(id: id, message: m.id, body: MessageEdit(text: text, edits: m.edits ?? 0)));
      return null;
    } on Object catch (e) {
      put(m);
      return e;
    }
  }

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _unsent.leave(_unsentTold);
    files.dispose();
    voices.dispose();
    theirRuns.dispose();
    sales.dispose();
    super.dispose();
  }

  /// Opened at a message (a sale's See in chat): placed in the middle and
  /// flashed; [epoch] bumped so the thread places itself afresh.
  String? openedAt;
  int epoch = 0;

  /// Away from the newest page: the latest page waits for Back to it.
  bool detached = false;

  /// To a message, flashed: in the thread already, placed there; else the
  /// page around it (`?around=`).
  Future<void> jump(String message) async {
    if (messages?.any((m) => m.id == message) ?? false) {
      openedAt = message;
      epoch++;
      _changed();
      return;
    }
    try {
      final j = await auth.transport.send('GET', '$base/messages', query: {'around': message});
      if (_disposed) return;
      final out = ListMyChatMessagesResponse.fromJson(j as Map<String, dynamic>);
      final parts = VoiceParts.ofPage(j);
      messages = _merge(const [], [for (final m in out.messages) MyLine(m, voice: parts[m.id])]);
      _olderLoaded = true;
      _olderMore = out.more;
      hasOlder = out.more;
      detached = out.newer ?? false;
      openedAt = out.messages.any((m) => m.id == message) ? message : null;
      error = null;
      epoch++;
      _changed();
    } on Object {
      error = 'That message is no longer here.';
      _changed();
    }
  }

  /// Back to the newest page (the round button, away from it).
  Future<void> toLatest() async {
    detached = false;
    openedAt = null;
    _olderLoaded = false;
    messages = null;
    epoch++;
    await _pull(first: true);
  }

  /// Your orders with them, for the menu: "3 · ₦18,500".
  final sales = ValueNotifier<SaleTotals?>(null);

  Future<void> readSales() async {
    final t = await SalesWith.person(auth, id).summary();
    // Not read (offline): the note as it was.
    if (!_disposed && t != null) sales.value = t;
  }

  /// Their tools' runs started here, their answers in the conversation.
  late final theirRuns = TheirRuns(auth, id, now: now);

  /// The messages, with their tools' answers in their places.
  List<MyLine>? get lines {
    final list = messages;
    if (list == null || theirRuns.runs.isEmpty) return list;
    final runs = [
      for (final r in theirRuns.runs)
        MyLine(PersonMessage(id: 'run:${r.id}', mine: false, kind: 'tool', body: r.name, createdAt: r.at), run: r),
    ];
    return [...list, ...runs]..sort((a, b) {
      final t = a.m.createdAt.compareTo(b.m.createdAt);
      return t != 0 ? t : a.id.compareTo(b.id);
    });
  }
}

/// The conversation with a business, on You.
class MyChatScreen extends StatefulWidget {
  const MyChatScreen({super.key, required this.data, this.onBack, this.draft = '', this.pickers = const Pickers(), this.recorder, this.notify, this.tool});
  final MyChatData data;

  /// A tool opened over the conversation once it is read: `shop` (Their
  /// shop) or `book` (Book), from Discover's profile.
  final String? tool;
  final VoidCallback? onBack;

  /// The phone's photos and files, and the voice recorder (a test's own).
  final Pickers pickers;
  final Recorder? recorder;

  /// Words to start the box with ("About my order …").
  final String draft;

  /// Notifications on this phone: this conversation's show nothing while
  /// it is on the screen.
  final PhoneNotifications? notify;

  @override
  State<MyChatScreen> createState() => _MyChatScreenState();
}

class _MyChatScreenState extends State<MyChatScreen> with Polling {
  late final _text = TextEditingController(text: widget.draft);

  /// A link typed: its card above the box (chat-previews-and-editing.md §2.1).
  late final _linkPreview = ComposerPreview(api: widget.data.auth.api, transport: widget.data.auth.transport, chat: 'door:${widget.data.id}');
  // Saved things by @name (saved objects S1): a text's words into the box;
  // the rest of one's own shared with the business as cards.
  late final _saved = savedTextBox(
    text: _text,
    auth: widget.data.auth,
    onChange: () {
      if (mounted) setState(() {});
    },
    onShare: (s) => unawaited(d.shareSaved(s.id, askShare(context))),
    mineOnly: true,
    onSaveNamed: (name) => unawaited(saveNamed(context, d.auth, name)),
    // A saved file: attached as itself, to send (S1).
    onAttach: (s) => unawaited(attachSavedFile(context, d.auth, s, (f) => _composer.currentState?.choose(f))),
  );
  final _composer = GlobalKey<ComposerState>();

  MyChatData get d => widget.data;

  /// The app in front and this conversation on top: only then is it read
  /// again, and only then are messages marked read.
  bool _seen() => mounted && appInFront() && ModalRoute.of(context)?.isCurrent != false;

  @override
  void initState() {
    super.initState();
    d.seen = _seen;
    final opening = d.messages == null ? d.open() : Future<void>.value();
    if (d.follow) startPolling(_poll, d.poll);
    final tool = widget.tool;
    if (tool != null) {
      opening.then((_) {
        if (!mounted || d.chat == null) return;
        if (tool == 'shop') {
          unawaited(_shop());
        } else if (tool == 'book') {
          unawaited(_book());
        }
      });
    }
    widget.notify?.show(d.tag, this);
    // Your orders' count for the menu, once the chat has slid in.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) afterSlideIn(context, () => unawaited(d.readSales()));
    });
    _text.addListener(() {
      if (_text.text.trim().isNotEmpty) d.typing();
      _saved.typed();
    });
    // The shop's Ask about this: its question begun in the box.
    d.onAsk = (words) {
      _text.text = words;
      _text.selection = TextSelection.collapsed(offset: words.length);
    };
  }

  @override
  void dispose() {
    _payingTimer?.cancel();
    _sel.dispose();
    widget.notify?.unshow(this);
    d.onAsk = null;
    _saved.dispose();
    _text.dispose();
    _linkPreview.dispose();
    // The screen owns its conversation: closed, it stops reading.
    d.dispose();
    super.dispose();
  }

  void _close() => (widget.onBack ?? () => Navigator.of(context).maybePop())();

  Future<void> _say(Future<bool> f, String done) async {
    final ok = await f;
    if (!mounted) return;
    showTkToast(context, ok ? done : (d.actionError ?? 'Something went wrong. Try again.'), error: !ok);
  }

  Future<void> _menu(Rect at) {
    final c = d.chat!;
    return showHeadMenu(
      context,
      at: at,
      notes: {if (salesNote(d.sales.value).isNotEmpty) 'Sales': salesNote(d.sales.value)},
      items: [
        ('Sales', _openSales),
        (c.muted ? 'Unmute notifications' : 'Mute notifications', () => _say(d.put(muted: !c.muted), c.muted ? 'Notifications on for ${c.name}' : 'Muted')),
        (
          c.archived ? 'Unarchive' : 'Archive',
          () async {
            final ok = await d.put(archived: !c.archived);
            if (!mounted) return;
            showTkToast(context, ok ? (c.archived ? 'Brought back to the chats' : 'Archived') : (d.actionError ?? 'Something went wrong. Try again.'), error: !ok);
            if (ok && !c.archived) _close();
          },
        ),
        if (c.offers == 'yes') ('Stop offers from ${c.name}', _stopOffers) else ('Get offers from ${c.name}', () => _say(d.put(offers: true), 'You’ll get offers from ${c.name}')),
        if (c.blocked) ('Unblock ${c.name}', () => _say(d.block(false), 'Unblocked ${c.name}')) else ('Block ${c.name}', _block),
        ('Report ${c.name}', _report),
        // Their card into a chat with a person (people-chatting §10.1).
        ('Share ${c.name} with someone', () => shareWithPeople(context, d.auth, SendPeopleMessageRequestCard(type: 'business', businessId: c.business), what: c.name)),
      ],
    );
  }

  /// Your orders with them; See in chat comes back here, at the message.
  void _openSales() {
    unawaited(openSales(
      context,
      SalesWith.person(d.auth, d.id, business: d.chat?.business ?? ''),
      onSeeInChat: _seeInChat(),
      // Paid there: the menu's note read again.
    ).then((_) => d.readSales()));
  }

  /// See in chat from a sale's page: back here, at the message.
  ValueChanged<String> _seeInChat() {
    final here = ModalRoute.of(context);
    return (id) {
      Navigator.of(context).popUntil((r) => r == here || r.isFirst);
      unawaited(d.jump(id));
    };
  }

  /// "Invoiced as INV-0007" on an order's card: the sale holding it,
  /// with the invoice in its steps.
  void _openInvoiced(OrderInvoice inv) => unawaited(
    openSaleOf(context, SalesWith.person(d.auth, d.id, business: d.chat?.business ?? ''), inv.number, onSeeInChat: _seeInChat()).then((_) => d.readSales()),
  );

  Future<void> _stopOffers() => _say(d.put(offers: false), 'No more offers from ${d.name}. Messages about your orders still come.');

  Future<void> _report() => showReportSheet(
    context,
    name: d.name,
    send: (reason, note) async => (await d.api.reportBusiness(id: d.id, body: ReportBusinessRequest(reason: reason, note: note, consent: true))).said,
    next: d.chat?.blocked ?? false ? null : (label: 'Block ${d.name}', go: _block),
  );

  /// Their shop, and a service to book: not while you block them
  /// (unblockFirst).
  Future<void> _shop({String? item}) async {
    if (await unblockFirst(context, d, 'order') && mounted) await openShop(context, d, item: item);
  }

  Future<void> _book({String? service}) async {
    if (!await unblockFirst(context, d, 'book') || !mounted) return;
    await showBookSheet(context, auth: d.auth, link: '', business: d.name, customer: d.base, service: service, onBooked: (_) => d.refresh());
  }

  Future<void> _block() async {
    final yes = await askSure(
      context,
      title: 'Block ${d.name}?',
      body: 'They can no longer write to you. Nothing is deleted: they keep their copy of this chat, for your orders and payments.',
      ok: 'Block',
      danger: true,
      face: d.name,
    );
    if (yes) await _say(d.block(true), 'Blocked ${d.name}');
  }

  void _openUrl(String url, String failed) => openOrSay(context, () => openInBrowser(Uri.parse(url)), failed);

  /// A card's button: Pay opens its pay link (an invoice's page) in the
  /// app; Book, that service; a product, their shop; an order or a
  /// delivery, your orders with them.
  /// A message's menu (saved objects S1): Copy and Save as… on its words,
  /// Save as… on a photo or document.
  /// One of ours being edited (chat-previews-and-editing.md §3.2).
  EditDraft? _editing;

  /// What was half typed when the edit began: back in the box once it is
  /// saved or cancelled.
  String _half = '';

  void _endEdit() {
    final back = _half;
    _half = '';
    setState(() => _editing = null);
    _text.value = TextEditingValue(text: back, selection: TextSelection.collapsed(offset: back.length));
  }

  Future<void> _saveEdit(EditDraft e, String words) async {
    _endEdit();
    if (words == e.text.trim()) return;
    final m = d.messages?.where((x) => x.m.id == e.id).firstOrNull?.m;
    if (m == null) return;
    final err = await d.editMessage(m, words);
    if (err == null || !mounted) return;
    showTkToast(context, editRefusal(err), error: true);
    if (refusedForTime(err) && _text.text.isEmpty) _text.text = words;
  }

  /// The messages held (WhatsApp's selection, menu.dart).
  late final _sel = MessageSelection(actsOf: _actsOf);

  /// What may be done with a message held: Copy, Save as… and Edit.
  /// Deletes your voice note's recording, asked first (voice V7): the
  /// business's kept copy and yours; the words stay.
  Future<void> _deleteRecording(String message) async {
    if (!await askSure(context, title: 'Delete the recording?', body: '${d.name} can no longer play it. The words stay in the chat.', ok: 'Delete recording', danger: true, icon: 'b-trash', cancel: 'Keep it') || !mounted) return;
    try {
      await d.auth.transport.send('DELETE', '${d.base}/messages/${Uri.encodeComponent(message)}/voice');
      if (mounted) showTkToast(context, 'Recording deleted');
      await d.refresh();
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  HeldActs? _actsOf(String id) {
    final x = d.messages?.where((x) => x.m.id == id).firstOrNull;
    // Not sent (refused, say): its words can still be taken.
    if (x != null && x.failed && x.m.body.isNotEmpty) return HeldActs(what: x.m.body, mine: true, words: x.m.body);
    if (x == null || x.local) return null;
    final m = x.m;
    final a = m.attachment;
    final words = m.card == null && !(a != null && {'Photo', 'Voice note', 'File', a.name}.contains(m.body)) ? m.body.trim() : '';
    final file = a != null && a.kind != 'voice';
    final items = [
      ...saveAsItems(
        context,
        d.auth,
        words: words,
        filePath: file ? '/v1/me/chats/${d.id}/files/${m.id}' : '',
        fileName: a?.name ?? 'File',
        fileType: a?.type ?? '',
        from: (kind: 'person', chat: d.id, message: m.id, from: m.mine ? '' : d.name),
      ),
      // Your voice note kept for the business (voice V7): its recording
      // deleted, on both sides; the words stay.
      if (m.mine && x.voice?.voice?.playable == true) MenuItem('trash', 'Delete the recording', () => unawaited(_deleteRecording(m.id)), danger: true),
    ];
    final c = d.chat;
    final edit = c != null &&
        !c.blocked &&
        !c.blockedYou &&
        editBlock(mine: m.mine, kind: m.kind, createdAt: m.createdAt, now: DateTime.now(), card: m.card != null, fileKind: a?.kind, line: m.line) == null;
    if (items.isEmpty && !edit) return null;
    return HeldActs(
      what: (m.card?.title ?? m.body).split('\n').first,
      mine: m.mine,
      words: words,
      edit: edit
          ? () {
              if (_editing == null) _half = _text.text;
              setState(() => _editing = EditDraft(id: m.id, text: m.body, edits: m.edits ?? 0, caption: a != null));
              _text.text = m.body;
              _text.selection = TextSelection.collapsed(offset: m.body.length);
            }
          : null,
      more: [for (final i in items) if (i.label != 'Copy') i],
    );
  }

  /// What the chat's orders and invoices say now, by reference and by
  /// invoice: their own lists (`GET …/orders`, an invoice's `…/transfer`),
  /// not a card's words, frozen when it was sent. Read as "Pay from my
  /// wallet" is pressed and after paying; a card whose order or invoice
  /// says it is not payable from the wallet any more loses the button.
  final _ordersNow = <String, DoorOrder>{};
  final _invoicesNow = <String, CustomerTransfer>{};

  // One press, one payment page: pressed again while it is read, nothing.
  bool _walletBusy = false;

  // --- paying in the chat (the drawing "Pay in the chat", phone 4) ---

  /// Pay by transfer pressed: the number is asked for by its card, drawn
  /// in the thread under the invoice's or order's card (never a sheet).
  final _askNow = <String>{};
  final _askCount = <String, int>{};

  /// A number open (or once shown) for a card: its card stays in the
  /// thread (closed, paid), and Pay by transfer is off while it is open.
  final _shown = <String>{};
  final _open = <String>{};

  /// Pay by transfer pressed on an invoice paid into the business's own
  /// bank account (`ways_to_pay` has `bank`): its account shown in the
  /// thread under the card, no number asked for.
  final _bankShown = <String>{};

  /// Bumped after paying from the wallet: the transfer cards read again
  /// at once (a number closed).
  int _liveEpoch = 0;

  /// Paid from the wallet and still on its way (by bank), by pay key: the
  /// amount. Its card says "Paying ₦X…" with no Pay until it reads paid,
  /// or the wallet may pay it again (that payment failed).
  final _payingNow = <String, int>{};
  Timer? _payingTimer;

  bool _payingOf(String key, CustomerCard c) =>
      _payingNow.containsKey(key) && c.status != 'paid' && (c.dueKobo ?? c.totalKobo ?? 0) > 0 && c.payFromWallet != true;

  /// While a payment is on its way, the chat is read again every few
  /// seconds (for two minutes), so its card turns Paid when it lands.
  void _followPaying([int n = 0]) {
    _payingTimer?.cancel();
    if (_payingNow.isEmpty || n > 30) return;
    _payingTimer = Timer(const Duration(seconds: 4), () async {
      await d.refresh();
      if (!mounted) return;
      setState(() {});
      _followPaying(n + 1);
    });
  }

  /// What a card is paid as: `invoice:<id>` or `order:<ref>`.
  String? _payKey(CustomerCard c) {
    if (c.type == 'invoice' && (c.invoiceId ?? '').isNotEmpty) return 'invoice:${c.invoiceId}';
    if ((c.type == 'order' || c.type == 'pay') && (c.reference ?? '').isNotEmpty) return 'order:${c.reference}';
    return null;
  }

  TransferSource _sourceOf(String key, CustomerCard c) => key.startsWith('invoice:')
      ? InvoiceTransferSource(d.auth, chat: d.id, invoice: c.invoiceId!, number: c.reference ?? '')
      : OrderTransferSource(d.auth, chat: d.id, order: c.reference!);

  /// The card's two buttons, as its `ways_to_pay` says (the server's,
  /// read with the messages): Pay by transfer and Pay from my wallet.
  PayWays? _payButtons(CustomerCard c) {
    // Invoiced: paid through its invoice, never on its own.
    if (c.invoice != null) return null;
    final ways = c.waysToPay;
    final key = _payKey(c);
    if (ways == null || ways.isEmpty || key == null) return null;
    // Paid from the wallet, on its way: that, no Pay, until it lands.
    if (_payingOf(key, c)) return PayWays.paying(amountKobo: _payingNow[key], reference: c.reference ?? '');
    // The server says so too (`wallet_paying_kobo`), when the chat is
    // opened again while it is still on its way.
    final serverPaying = c.walletPayingKobo ?? 0;
    if (serverPaying > 0 && c.status != 'paid') return PayWays.paying(amountKobo: serverPaying, reference: c.reference ?? '');
    // Into the business's own bank account: its account shown, no number.
    final bank = _bankOf(c) != null;
    final transfer = ways.contains('transfer') || bank;
    // Pay from wallet only where the server says this person's wallet can
    // pay it now (`pay_from_wallet`: their wallet ready, no payment of it
    // on its way), whatever `ways_to_pay` says.
    final wallet = ways.contains('wallet') && c.payFromWallet == true ? _walletAction(c) ?? _walletOf(c) : null;
    if (!transfer && wallet == null) return null;
    return PayWays(
      reference: c.reference ?? '',
      amountKobo: (c.dueKobo ?? 0) > 0 ? c.dueKobo : c.totalKobo,
      transferOff: bank ? _bankShown.contains(key) : _open.contains(key) || (_askNow.contains(key) && !_shown.contains(key)),
      onTransfer: !transfer
          ? null
          : bank
          ? () => setState(() => _bankShown.add(key))
          : () => setState(() {
              _askNow.add(key);
              _askCount[key] = (_askCount[key] ?? 0) + 1;
            }),
      onWallet: wallet,
      walletWords: 'Pay from my wallet',
    );
  }

  /// The business's own bank account to pay [c] into, where the card
  /// offers it (`ways_to_pay` has `bank`); else null.
  CardBankAccount? _bankOf(CustomerCard c) {
    if (!(c.waysToPay ?? const []).contains('bank')) return null;
    final a = c.bankAccount;
    return a == null || a.accountNumber.isEmpty ? null : a;
  }

  /// The account under [c]'s card, once Pay by transfer was pressed.
  Widget _bankUnder(CustomerCard c, CardBankAccount a) {
    final due = (c.dueKobo ?? 0) > 0 ? c.dueKobo : c.totalKobo;
    // It slides out from under the invoice.
    return TkIn(
      duration: const Duration(milliseconds: 280),
      dy: -8,
      child: Padding(
        padding: const EdgeInsets.only(top: 7),
        child: TkSlipFrame(
          width: docSlipWidth,
          mine: true,
          child: BankDetailsCard(bank: a.bankName, number: a.accountNumber, name: a.accountName, reference: c.reference ?? '', amountKobo: due, business: d.name),
        ),
      ),
    );
  }

  /// Pay from wallet where `ways_to_pay` offers it, whatever older words
  /// the card kept.
  VoidCallback? _walletOf(CustomerCard c) {
    final business = d.chat?.business ?? '';
    if (c.type == 'invoice' && (c.invoiceId ?? '').isNotEmpty) return () => unawaited(_payInvoice(c.invoiceId!, c.title));
    if ((c.reference ?? '').isNotEmpty && business.isNotEmpty) return () => unawaited(_payOrder(business, c.reference!));
    return null;
  }

  /// The transfer card in the thread under [c]'s card: asked for when Pay
  /// by transfer was pressed, else read (nothing drawn with no number).
  Widget _transferUnder(String key, CustomerCard c) {
    final ask = _askNow.contains(key);
    return TransferLive(
      key: ValueKey('transfer-$key-${_askCount[key] ?? 0}-$_liveEpoch'),
      source: _sourceOf(key, c),
      ask: ask,
      hideNone: !ask,
      now: d.now,
      amountKobo: ((c.dueKobo ?? 0) > 0 ? c.dueKobo : c.totalKobo) ?? 0,
      onState: (s) => _transferState(key, s),
      wrap: (context, card) => Padding(padding: const EdgeInsets.only(top: 7), child: TkSlipFrame(width: docSlipWidth, mine: true, child: card)),
    );
  }

  void _transferState(String key, TransferNow s) {
    final open = const ['asking', 'open', 'part'].contains(s.state) && !(s.expiresAt != null && !s.expiresAt!.isAfter(d.now()));
    final shown = s.state != 'none';
    if (open == _open.contains(key) && shown == _shown.contains(key) && !(_askNow.contains(key) && s.state != 'asking')) return;
    scheduleMicrotask(() {
      if (!mounted) return;
      setState(() {
        open ? _open.add(key) : _open.remove(key);
        if (shown) _shown.add(key);
        if (s.state != 'asking') _askNow.remove(key);
      });
    });
  }

  /// Pay from my wallet on a card (personal-money.md §10.1): a pay link's
  /// order, an invoice with something due, an order waiting for its
  /// payment; only where the server offers it (`pay_from_wallet`, read
  /// with the messages) and its order or invoice, as last read, does too.
  /// The amount is what is due now, read again as it is pressed.
  VoidCallback? _walletAction(CustomerCard c) {
    final business = d.chat?.business ?? '';
    if (c.payFromWallet != true || c.invoice != null) return null;
    final ref = c.reference ?? '';
    final invoice = c.invoiceId ?? '';
    final orderNow = _ordersNow[ref], invoiceNow = _invoicesNow[invoice];
    return switch (c.type) {
      'pay' || 'order' when ref.isNotEmpty && business.isNotEmpty && (c.type == 'pay' || c.status == 'awaiting_payment') && (orderNow == null || orderNow.payFromWallet == true) =>
        () => unawaited(_payOrder(business, ref)),
      'invoice' when invoice.isNotEmpty && (invoiceNow == null ? (c.totalKobo ?? 0) > 0 && c.status != 'paid' : invoiceNow.payFromWallet == true) =>
        () => unawaited(_payInvoice(invoice, c.title)),
      _ => null,
    };
  }

  /// An order from the chat's orders as it is now: paid from the wallet at
  /// what it asks now (`due_kobo`), or said to be no longer payable.
  Future<void> _payOrder(String business, String ref) => _walletOnce(() async {
    final r = await d.auth.api.myChatOrders(id: d.id);
    _ordersNow
      ..clear()
      ..addEntries(r.orders.map((o) => MapEntry(o.reference, o)));
    final o = _ordersNow[ref];
    if (o == null || o.payFromWallet != true || o.dueKobo <= 0) return _notNow();
    await _wallet(WalletPays.order(business: business, reference: ref, what: 'Order $ref from ${d.name}'), o.dueKobo);
  });

  /// An invoice as its transfer says now: paid from the wallet at what is
  /// due (part paid, what is left), or said to be no longer payable.
  Future<void> _payInvoice(String invoice, String? title) => _walletOnce(() async {
    final t = await d.auth.api.getMyInvoiceTransfer(id: d.id, invoice: invoice);
    _invoicesNow[invoice] = t;
    if (t.payFromWallet != true || t.dueKobo <= 0) return _notNow();
    await _wallet(WalletPays.invoice(chat: d.id, invoice: invoice, what: title), t.dueKobo);
  });

  /// I paid another way: the amount (what is due), how and a note; the
  /// business gets the card to confirm.
  Future<void> _declare(CustomerCard c) async {
    final done = await openPaidAnotherWay(context, d.auth, chat: d.id, invoice: c.invoiceId!, reference: c.reference ?? '', dueKobo: c.dueKobo ?? c.totalKobo ?? 0, business: d.name);
    if (done && mounted) unawaited(d.refresh());
  }

  Future<void> _walletOnce(Future<void> Function() go) async {
    if (_walletBusy) return;
    _walletBusy = true;
    try {
      await go();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      _walletBusy = false;
      if (mounted) setState(() {});
    }
  }

  /// Confirm, or Confirm and pay, under an order the business sent to
  /// confirm (order_buttons.go): kept as your message and taken as your
  /// yes; Confirm and pay then opens its pay page. Once at a time.
  bool _confirming = false;

  Future<void> _confirmOrder(PersonMessageConfirm c, {required bool pay, PersonMessageConfirmPlacesItem? place}) async {
    if (_confirming) return;
    setState(() => _confirming = true);
    try {
      final r = await d.api.confirmMyChatOrder(
        id: d.id,
        body: ConfirmMyChatOrderRequest(
          // A shop's button (phase 7): the yes, collected there.
          button: place?.button ?? (pay ? c.payButton! : c.button),
          clientId: 'confirm:${c.draftId}:${place != null ? 'place:${place.id}' : pay ? 'pay' : 'yes'}',
        ),
      );
      if (!mounted) return;
      final url = r.url;
      switch (r.status) {
        case 'choose_place':
          // Several shops to pick up from: asked under the order, read again.
          showTkToast(context, 'Choose where you’ll pick it up');
        case 'held':
          showTkToast(context, '${d.name} changed the order. They’ll get back to you');
        case _ when url != null && url.isNotEmpty:
          _openUrl(url, 'The pay page didn’t open. Try again.');
        default:
          showTkToast(context, r.status == 'already' ? 'You confirmed it already' : place == null ? 'Order confirmed' : 'Order confirmed. Pick it up at ${place.name}');
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _confirming = false);
      unawaited(d.refresh());
    }
  }

  void _notNow() {
    if (!mounted) return;
    showTkToast(context, 'Nothing to pay from your wallet on it now: it was paid, or is paid another way.');
    unawaited(d.refresh());
  }

  /// Paid from the wallet (or not): the chat read again, its cards as
  /// they are now, with its orders and the invoice's transfer.
  Future<void> _wallet(WalletPays what, int? amountKobo) async {
    final p = await payFromWallet(context, d.auth, what, amountKobo: amountKobo);
    if (!mounted) return;
    // Sent and not known to have landed: its card waits, saying so.
    final key = what.invoice != null ? 'invoice:${what.invoice!.invoiceId}' : what.order != null ? 'order:${what.order!.reference}' : null;
    if (p != null && key != null && const {'sending', 'unknown', 'paid', 'waiting_ok', 'checking'}.contains(p.status)) {
      _payingNow[key] = p.amountKobo;
    }
    await Future.wait([
      d.refresh(),
      d.auth.api.myChatOrders(id: d.id).then((r) {
        _ordersNow
          ..clear()
          ..addEntries(r.orders.map((o) => MapEntry(o.reference, o)));
      }, onError: (Object _) {}),
      if (what.invoice case final i?)
        d.auth.api.getMyInvoiceTransfer(id: d.id, invoice: i.invoiceId).then<void>((t) => _invoicesNow[i.invoiceId] = t, onError: (Object _) {}),
    ]);
    // A number open for it is closed now: its card reads again.
    if (mounted) setState(() => _liveEpoch++);
    _followPaying();
  }

  /// Ratings sent from this chat's rate cards, by the order's reference,
  /// over what the cards said when read.
  final _rated = <String?, CustomerCardRated>{};

  /// A rate card's star or Change: the rate sheet, then "You rated it".
  Future<void> _rate(CustomerCard c, {int stars = 0}) async {
    final ref = c.reference;
    if (ref == null || ref.isEmpty) return;
    final out = await openRateSheet(context, api: d.api, chat: d.id, reference: ref, stars: stars);
    if (out == null || !mounted) return;
    final given = [for (final it in out.items) ?it.stars];
    final shown = out.businessStars ?? (given.isEmpty ? 0 : (given.reduce((a, b) => a + b) / given.length).round());
    setState(() => _rated[ref] = CustomerCardRated(stars: shown, change: out.canRate));
  }

  (String, VoidCallback)? _cardAction(CustomerCard c) => switch (c.type) {
    'pay' when (c.url ?? '').isNotEmpty && c.invoice == null => ('Pay', () => _openUrl(c.url!, 'The pay page didn’t open. Try again.')),
    // Paying it by transfer, in the chat (the payments flow, part 1,
    // settled 4): an account number for it, or the invoice's page.
    // Its two buttons are on the card: the invoice's page under them.
    'invoice' when (c.waysToPay ?? const []).isNotEmpty => (c.url ?? '').isEmpty ? null : ('View invoice', () => _openUrl(c.url!, 'The invoice didn’t open. Try again.')),
    'receipt' when c.receipt != null => (
      'View receipt',
      () => openReceiptPage(context, d.auth, c.receipt!, business: d.name, from: 'You', pdfPath: _receiptPdf(c)),
    ),
    'credit' when c.credit != null => (
      'View credit note',
      () => openCreditPage(context, d.auth, c.credit!, business: d.name, words: c.line ?? '', pdfPath: '${d.base}/credit-notes/${Uri.encodeComponent(c.credit!.id)}/pdf'),
    ),
    'invoice' when (c.invoiceId ?? '').isNotEmpty && (c.totalKobo ?? 0) > 0 && c.status != 'paid' && c.status != 'void' => (
      'Pay',
      () => payMyInvoice(
        context,
        auth: d.auth,
        chat: d.id,
        invoice: c.invoiceId!,
        business: d.name,
        seller: d.chat?.business ?? '',
        prefs: d.prefs,
        number: c.reference ?? '',
        url: c.url,
        dueKobo: c.totalKobo,
        now: d.now,
        // Shown on the transfer where it says `pay_from_wallet`.
        onWallet: (s) => unawaited(_walletOnce(() => _wallet(WalletPays.invoice(chat: d.id, invoice: c.invoiceId!, what: c.title), s.leftKobo > 0 ? s.leftKobo : c.totalKobo))),
      ),
    ),
    'invoice' when (c.url ?? '').isNotEmpty => ((c.totalKobo ?? 0) > 0 && c.status != 'paid' && c.status != 'void' ? 'Pay' : 'View invoice', () => _openUrl(c.url!, 'The invoice didn’t open. Try again.')),
    // One made already: the same service, another time.
    'booking' => ((c.reference ?? '').isEmpty ? 'Book' : 'Book again', () => unawaited(_book(service: c.serviceId))),
    'product' => ('See in their shop', () => unawaited(_shop(item: c.itemId))),
    'order' => ('View order', () => showMyOrdersSheet(context, d)),
    'delivery' => ('View delivery', () => showMyOrdersSheet(context, d)),
    'saved' when c.saved != null => ('Save this', () => saveSavedCard(context, d.auth, c.saved!)),
    _ => null,
  };

  /// A receipt's PDF, through the door (GET /v1/me/chats/{id}/receipts/{receipt}/pdf).
  String _receiptPdf(CustomerCard c) => '${d.base}/receipts/${Uri.encodeComponent(c.receipt!.id)}/pdf';

  /// Your voice note (§35 drawings 1 and 2): Play, its words, and when it
  /// went to the business, the quiet line that they answer it themselves;
  /// or the business's answer at once, as a card with Track it or Pay.
  Widget _voiced(MyLine x, VoiceParts v, {required bool first, required bool last, required Color meta}) {
    final m = x.m;
    final stamp = Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        if (m.line == 'whatsapp') LineMark(line: m.line, color: meta),
        Text(clock(m.createdAt), style: tkText(size: 11, lineHeight: 16 / 11, color: meta)),
        if (m.mine) ...[const SizedBox(width: 4), DoorTicks(sending: false, read: m.readAt != null, meta: meta)],
      ],
    );
    if (!m.mine) {
      final a = v.answer!;
      final url = a.url;
      return BubbleHold(
        label: 'Message from ${d.name}',
        onHold: (_) => _sel.hold(m.id),
        child: VoiceAnswerCard(
          answer: a,
          business: d.name,
          stamp: stamp,
          onAction: url.isNotEmpty
              ? () => _openUrl(url, a.owed ? 'The pay page didn’t open. Try again.' : 'The order didn’t open. Try again.')
              : (a.owed ? null : () => showMyOrdersSheet(context, d)),
        ),
      );
    }
    final voice = v.voice!;
    // The notice said once (GET /v1/me/chats/{id} voice_notice): over your
    // first voice note in the chat.
    final firstVoice = d.messages?.firstWhere((l) => l.m.mine && l.voice?.voice != null, orElse: () => x).id == x.id;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (firstVoice && (d.voiceNotice ?? '').isNotEmpty) ThreadNoticeLine(text: d.voiceNotice!),
        BubbleHold(
          label: 'Your message',
          onHold: (_) => _sel.hold(m.id),
          child: VoiceNoteBubble(
            voice: voice,
            mine: true,
            first: first,
            last: last,
            stamp: stamp,
            // Play only while the server says it is kept (`playable`).
            player: voice.playable
                ? customerVoicePlayer(id: m.id, mine: true, at: m.createdAt, voice: voice, label: 'Your voice note', attachment: m.attachment, files: d.files, kept: d.voices)
                : null,
          ),
        ),
        if (voice.quiet.isNotEmpty) VoiceSentToStaff(line: voice.quiet),
      ],
    );
  }

  /// One of yours that did not go, with Retry and Delete under it.
  Widget _unsentUnder(MyLine x, Widget bubble) =>
      x.failed ? NotSent(error: x.unsent!.error, onRetry: () => unawaited(d.retry(x.unsent!)), onDelete: () => d.discard(x.unsent!), child: bubble) : bubble;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: ListenableBuilder(
        listenable: Listenable.merge([d, d.theirRuns]),
        builder: (context, _) {
          final c = d.chat;
          final name = d.name;
          final canSend = c != null && !c.blocked && !c.blockedYou && d.closedWords == null;
          final proved = verifiedWords(c?.verified);
          final list = d.lines;
          final now = d.now();
          // The message after each: the last of a run has the tucked corner.
          final nextOf = <String, MyLine>{for (var i = 0; list != null && i + 1 < list.length; i++) list[i].id: list[i + 1]};
          // The last card of each invoice or order: its transfer card is
          // drawn under it.
          final lastCardOf = <String, String>{
            for (final x in list ?? const <MyLine>[])
              if (x.m.card != null && !x.m.mine && _payKey(x.m.card!) != null) _payKey(x.m.card!)!: x.id,
          };
          // Each receipt's first card (the receipt itself); a later card
          // of a receipt voided is its voiding, drawn as a line.
          final receiptCards = <String, String>{};
          for (final x in list ?? const <MyLine>[]) {
            final r = x.m.card?.type == 'receipt' ? x.m.card!.receipt : null;
            if (r != null) receiptCards.putIfAbsent(r.id, () => x.id);
          }
          return Semantics(
            label: 'Conversation with $name',
            container: true,
            child: WallpaperBox(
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
                      child: SelectionHead(selection: _sel, child: ChatHeadBar(
                        onBack: widget.onBack,
                        onMore: c == null ? null : _menu,
                        // Their shop, to browse (shop.dart).
                        actions: [
                          if (c != null) ChatHeadBar.headButton('Their shop', TkIcon('b-store', size: 22, stroke: 2, color: t.text), () => unawaited(_shop())),
                        ],
                        // As a people chat's head opens their info: the
                        // business's profile (its photos, hours, shop).
                        onAvatar: c == null
                            ? null
                            : () => tkPush<void>(
                                  context,
                                  DiscoverProfileScreen(
                                    auth: d.auth,
                                    business: c.business,
                                    name: name,
                                    // Its Chat is this chat: back to it.
                                    onOpenChat: (id, {notice, draft = '', tool}) async => Navigator.of(context).maybePop(),
                                  ),
                                ),
                        avatar: BusinessFace(name: name, urls: c?.photo?.urls, size: 40, letterSize: 15),
                        title: name,
                        typing: c?.typing == true,
                        subtitle: d.offline ? 'Waiting for network…' : (c?.hours?.line ?? 'Business'),
                      )),
                    ),
                  ),
                  if (c?.lines?.contains('whatsapp') == true) const _OnWhatsApp(),
                  if (proved.isNotEmpty) _Proved(words: proved),
                  if (d.notice != null)
                    _Note(
                      text: d.notice!,
                      action: 'OK',
                      onAction: () => setState(() => d.notice = null),
                    ),
                  Expanded(
                    child: SelectionScope(selection: _sel, child: ThreadView<MyLine>(selection: _sel, 
                      // Opened afresh (at a message, or back at the newest): placed afresh.
                      key: ValueKey(d.epoch),
                      focus: d.openedAt,
                      detached: d.detached,
                      onLatest: d.toLatest,
                      items: list,
                      of: (id: (m) => m.id, at: (m) => m.m.createdAt, mine: (m) => m.m.mine),
                      now: now,
                      hasOlder: d.hasOlder,
                      onOlder: d.older,
                      errors: [?d.error],
                      tail: c?.typing == true ? const TypingBubble() : null,
                      empty: Text('Say hello to $name. Ask about what they sell, or order and book with the button by the box.', textAlign: TextAlign.center, style: tkHint(t)),
                      render: (x, prev) {
                        final m = x.m;
                        // One of their tools' answers (my_chat_their_tools.dart).
                        if (x.run != null) {
                          return Padding(
                            key: ValueKey(x.id),
                            padding: const EdgeInsets.only(top: 6),
                            child: TheirAnswer(d: d, run: x.run!),
                          );
                        }
                        final first = prev == null || prev.m.mine != m.mine || prev.m.card != null || m.card != null;
                        final next = nextOf[x.id];
                        final last = next == null || next.m.mine != m.mine || next.m.card != null || dayLabel(next.m.createdAt, now) != dayLabel(m.createdAt, now);
                        final meta = m.mine && m.card == null ? t.chatOutMeta : t.muted;
                        // The notice said once, your voice note with its
                        // words, and the answer at once (voice V7).
                        if (m.kind == 'notice') return Padding(key: ValueKey(x.id), padding: const EdgeInsets.only(top: 4), child: ThreadNoticeLine(text: m.body));
                        final v = x.voice;
                        if (v != null && !x.local && ((m.mine && v.voice != null) || (!m.mine && v.answer != null))) {
                          return Padding(padding: EdgeInsets.only(top: first ? 6 : 0), child: _voiced(x, v, first: first, last: last, meta: meta));
                        }
                        final act = m.card == null ? null : _cardAction(m.card!);
                        final card = m.card;
                        // A receipt voided: its voiding a line (its own card
                        // turns Voided), by its state, not its words.
                        if (card != null && card.type == 'receipt' && (card.status == 'voided' || card.receipt?.voided == true) && card.receipt != null && receiptCards[card.receipt!.id] != x.id) {
                          return Padding(
                            key: ValueKey(x.id),
                            padding: const EdgeInsets.only(top: 4),
                            child: DiaryLine(words: (card.line ?? '').isNotEmpty ? card.line! : receiptVoidWords(card.receipt!), when: clock(m.createdAt), time: clock(m.createdAt)),
                          );
                        }
                        final pay = card == null || m.mine || x.local ? null : _payButtons(card);
                        final payKey = card == null || m.mine || x.local ? null : _payKey(card);
                        final ownBank = card == null || payKey == null || lastCardOf[payKey] != x.id || !_bankShown.contains(payKey) || card.status == 'paid' ? null : _bankOf(card);
                        final transfer = ownBank != null
                            ? _bankUnder(card!, ownBank)
                            : payKey != null &&
                                lastCardOf[payKey] == x.id &&
                                // An invoiced order's number, if one was given, says it is closed.
                                ((card!.waysToPay ?? const []).contains('transfer') || card.invoice != null || _shown.contains(payKey) || _askNow.contains(payKey))
                            ? _transferUnder(payKey, card)
                            : null;
                        // Over the person's receipt: how they paid.
                        final paidLine = card != null && card.type == 'receipt' && card.receipt != null && !m.mine && card.status != 'voided'
                            ? DiaryLine(words: youPaidWords(card.receipt!.method, card.receipt!.amountKobo), when: clock(m.createdAt), time: clock(m.createdAt))
                            : null;
                        final shownBubble = Padding(
                          padding: EdgeInsets.only(top: first ? 6 : 0),
                          child: _unsentUnder(x, BubbleHold(
                            label: m.mine ? 'Your message' : 'Message from ${d.name}',
                            onHold: x.local && !x.failed ? null : (_) => _sel.hold(x.m.id),
                            child: DoorBubble(
                            id: m.id,
                            mine: m.mine,
                            first: first,
                            last: last,
                            body: m.body,
                            at: m.createdAt,
                            files: d.files,
                            other: name,
                            card: m.card,
                            attachment: m.attachment,
                            local: x.file,
                            preview: m.preview,
                            previewPath: '${d.base}/previews/${Uri.encodeComponent(m.id)}',
                            offer: m.offer == true,
                            warn: !m.mine && m.warnTransfer == true,
                            cardAction: act?.$1,
                            onCard: act?.$2,
                            onWallet: m.card == null || m.mine || pay != null ? null : _walletAction(m.card!),
                            pay: pay,
                            onInvoice: card?.invoice == null || x.local ? null : () => _openInvoiced(card!.invoice!),
                            onPdf: card != null && card.type == 'receipt' && card.receipt != null ? () => openDocPdf(context, d.auth, _receiptPdf(card), card.receipt!.number, from: d.name) : null,
                            onRate: m.card?.type == 'rate' && !m.mine && !x.local ? (n) => unawaited(_rate(m.card!, stars: n)) : null,
                            onRateChange: m.card?.type == 'rate' ? () => unawaited(_rate(m.card!)) : null,
                            rated: m.card?.type == 'rate' || m.card?.type == 'order' ? _rated[m.card!.reference] : null,
                            // An order delivered or collected: Rate your order on its card (phase 6).
                            onRateOrder: m.card?.type == 'order' && m.card?.order?.canRate == true && !x.local ? () => unawaited(_rate(m.card!)) : null,
                            // While a rider has it: Call beside "On the way with Bayo" (phase 6).
                            onCallRider: m.card?.type == 'order' && !x.local ? (phone) => unawaited(openOrSay(context, () => callPhone(phone), 'That number could not be called.')) : null,
                            onDirections: m.card?.type == 'order' && !x.local ? (address) => unawaited(openOrSay(context, () => openOutside(directionsTo(address)), 'Your maps app could not be opened.')) : null,
                            // I paid another way (invoices-and-money-log.md §6.10): the claim's card, and on an invoice still due its button.
                            claim: m.card?.type == 'claim' ? (time) => ClaimDoorCard(card: m.card!, theirs: false, who: '', seller: name, time: time) : null,
                            onDeclare: card != null && !m.mine && !x.local && card.type == 'invoice' && card.canDeclare == true && (card.invoiceId ?? '').isNotEmpty
                                ? () => unawaited(_declare(card))
                                : null,
                            under: m.confirm != null && !m.mine && !x.local
                                ? OrderConfirmButtons(
                                    confirm: m.confirm!,
                                    busy: _confirming,
                                    onConfirm: (pay) => unawaited(_confirmOrder(m.confirm!, pay: pay)),
                                    onPlace: (p) => unawaited(_confirmOrder(m.confirm!, pay: false, place: p)),
                                  )
                                : m.offer == true && c?.offers == 'yes'
                                ? Padding(padding: const EdgeInsets.only(top: 2), child: TkLink(label: 'Stop offers from $name', bold: true, onTap: _stopOffers))
                                : null,
                            stamp: StampInk(meta: meta, builder: (meta) => Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                if (m.line == 'whatsapp') LineMark(line: m.line, color: meta),
                                ...editedMark(m.editedAt, meta),
                                Text(clock(m.createdAt), style: tkText(size: 11, lineHeight: 16 / 11, color: meta)),
                                if (m.mine) ...[const SizedBox(width: 4), x.failed ? const NotSentMark() : DoorTicks(sending: x.local, read: m.readAt != null, meta: meta)],
                              ],
                            )),
                          ))),
                        );
                        if (transfer == null && paidLine == null) return shownBubble;
                        return Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [?paidLine, shownBubble, ?transfer],
                        );
                      },
                    )),
                  ),
                  if (c != null && c.askOffers && c.offers == 'unasked' && canSend)
                    _OffersQuestion(name: name, onAnswer: (yes) => _say(d.put(offers: yes), yes ? 'You’ll get offers from $name' : 'No offers from $name'), onDismiss: () => d.put(offersAsked: true)),
                  if (d.closedWords != null) _Note(text: d.closedWords!, stop: true),
                  if (c != null && c.blocked)
                    _Note(text: 'You blocked $name. They can’t write to you, and you can’t write to them.', action: 'Unblock', onAction: () => _say(d.block(false), 'Unblocked $name')),
                  if (c != null && !c.blocked && c.blockedYou) _Note(text: '$name is not taking messages from you.'),
                  // The people to pay collected from messages (pay_collect.dart).
                  PayListBar(auth: d.auth),
                  if (canSend) _saved.anchor(context),
                  if (canSend)
                    Composer(
                      key: _composer,
                      text: _text,
                      ghost: _saved.ghost,
                      bottom: pad.bottom,
                      rules: doorFiles,
                      // Attach's Saved (10 December 2026): an "@" in the box,
                      // on the saved things, as typing it does.
                      attachMore: () => [
                        AttachItem(
                          label: 'Saved',
                          icon: 'b-bookmark',
                          colour: AttachColour.saved,
                          onTap: () {
                            _saved.beginSaved();
                            _composer.currentState?.focusBox();
                          },
                        ),
                      ],
                      label: 'Message $name',
                      pickers: widget.pickers,
                      recorder: widget.recorder,
                      onTools: () => showMyChatTools(context, d),
                      editing: _editing,
                      onSaveEdit: _saveEdit,
                      onCancelEdit: _endEdit,
                      linkPreview: _linkPreview,
                      onSend: (text, file) {
                        final preview = file == null ? _linkPreview.choice(text) : null;
                        _linkPreview.reset();
                        d.send(text, file: file, preview: preview);
                      },
                    )
                  else
                    SizedBox(height: pad.bottom),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}

/// Under the business's name, once their WhatsApp chat is joined to this
/// one (§11).
class _OnWhatsApp extends StatelessWidget {
  const _OnWhatsApp();

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          TkIcon('b-whatsapp', size: 14, stroke: 2, color: t.muted),
          const SizedBox(width: 6),
          Flexible(child: Text('Your WhatsApp chat with them is here too', textAlign: TextAlign.center, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted))),
        ],
      ),
    );
  }
}

/// What the business has proved, under the head, in plain words (§15).
class _Proved extends StatelessWidget {
  const _Proved({required this.words});
  final String words;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Semantics(
      container: true,
      label: words,
      excludeSemantics: true,
      child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 2),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            TkIcon('b-shield', size: 14, stroke: 2, color: look.limeInk),
            const SizedBox(width: 6),
            Flexible(child: Text(words, textAlign: TextAlign.center, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted))),
          ],
        ),
      ),
    );
  }
}

/// "Get offers from {business}?", asked once (§15): only Yes gets offers;
/// put away with ✕, it is not asked again.
class _OffersQuestion extends StatefulWidget {
  const _OffersQuestion({required this.name, required this.onAnswer, required this.onDismiss});
  final String name;
  final Future<void> Function(bool yes) onAnswer;
  final Future<void> Function() onDismiss;

  @override
  State<_OffersQuestion> createState() => _OffersQuestionState();
}

class _OffersQuestionState extends State<_OffersQuestion> {
  bool _busy = false;

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => _busy = true);
    await f();
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(12, 4, 12, 8),
        padding: const EdgeInsets.fromLTRB(16, 12, 8, 14),
        decoration: BoxDecoration(color: chatCardColor(context), borderRadius: BorderRadius.circular(20)),
        child: onChatCard(context, Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  child: Padding(
                    padding: const EdgeInsets.only(top: 6),
                    child: Text('Get offers from ${widget.name}?', style: tkDisplay(size: 16, lineHeight: 1.3, color: t.text)),
                  ),
                ),
                ChatHeadBar.iconButton('Not now', TkIcon('close', size: 16, stroke: 2.2, color: t.muted), _busy ? null : () => _run(widget.onDismiss)),
              ],
            ),
            Padding(
              padding: const EdgeInsets.only(right: 8, top: 2),
              child: Text('At most 2 a week. Messages about your orders come either way. You can change this in the menu.', style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
            ),
            const SizedBox(height: 12),
            Padding(
              padding: const EdgeInsets.only(right: 8),
              child: Row(
                children: [
                  Expanded(child: CardButton(label: 'Yes', primary: true, busy: _busy, onTap: () => _run(() => widget.onAnswer(true)))),
                  const SizedBox(width: 8),
                  Expanded(child: CardButton(label: 'No', busy: _busy, onTap: () => _run(() => widget.onAnswer(false)))),
                ],
              ),
            ),
          ],
        )),
      ),
    );
  }
}

/// A line over the box: what is so, and what to do about it, on a card.
class _Note extends StatelessWidget {
  const _Note({required this.text, this.action, this.onAction, this.stop = false});
  final String text;
  final String? action;
  final VoidCallback? onAction;

  /// The conversation is closed: said in red.
  final bool stop;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Semantics(
      liveRegion: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(12, 8, 12, 8),
        padding: const EdgeInsets.fromLTRB(14, 10, 10, 10),
        decoration: BoxDecoration(color: stop ? look.red.withValues(alpha: 0.12) : chatCardColor(context), borderRadius: BorderRadius.circular(16)),
        child: onChatCard(context, Row(
          children: [
            Expanded(child: Text(text, style: tkText(size: 13.5, lineHeight: 1.4, color: stop && !(TkTheme.of(context).mode == TkMode.dark) ? look.redInk : t.text))),
            if (action != null && onAction != null) ...[const SizedBox(width: 8), CardButton(label: action!, primary: true, onTap: onAction)],
          ],
        )),
      ),
    );
  }
}

// --- Report ---

/// Report (§15): why, a note, and consent to send the last 20 messages to
/// Taskiem's moderators.
/// [send] sends it and answers the words to show; [next] is offered once it
/// is sent (block them, end the link).
Future<void> showReportSheet(BuildContext context, {required String name, required ReportSend send, ({String label, VoidCallback go})? next}) =>
    showTkOpenSheet<void>(context, (_) => _ReportSheet(name: name, send: send, next: next));

typedef ReportSend = Future<String> Function(String reason, String? note);

class _ReportSheet extends StatefulWidget {
  const _ReportSheet({required this.name, required this.send, this.next});
  final String name;
  final ReportSend send;
  final ({String label, VoidCallback go})? next;

  @override
  State<_ReportSheet> createState() => _ReportSheetState();
}

class _ReportSheetState extends State<_ReportSheet> {
  String? _reason;
  bool _consent = false;
  bool _busy = false;
  String? _error;
  String? _done;
  final _note = TextEditingController();

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final r = _reason;
    if (r == null) return setState(() => _error = 'Choose why you are reporting them.');
    if (!_consent) return setState(() => _error = 'Agree to send the last 20 messages, so the moderators can see what happened.');
    setState(() => (_busy = true, _error = null));
    try {
      final said = await widget.send(r, _note.text.trim().isEmpty ? null : _note.text.trim());
      if (mounted) setState(() => _done = said);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = sayFailure(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final name = widget.name;
    if (_done case final said?) {
      return TkMiddleSheet(
        icon: 'b-check',
        title: 'Report sent',
        line: said,
        footer: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkCta(label: 'Done', waits: false, onTap: () => Navigator.of(context).maybePop()),
            if (widget.next case final next?) ...[
              const SizedBox(height: 6),
              TkGhostButton(
                label: next.label,
                danger: true,
                onTap: () {
                  Navigator.of(context).pop();
                  next.go();
                },
              ),
            ],
          ],
        ),
      );
    }
    // As a person's and a group's report (people.dart).
    return TkFormSheet(
      title: 'Report $name',
      crumb: 'Taskiem’s moderators read it',
      fit: true,
      action: _busy ? 'Sending…' : 'Send report',
      danger: true,
      onAction: _busy ? null : _send,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      wrong: _error,
      children: [
        PeopleReportFields(
          reason: _reason,
          onReason: (k) => setState(() => (_reason = k, _error = null)),
          note: _note,
          agree: 'Send the last 20 messages of this chat to Taskiem’s moderators',
          agreed: _consent,
          onAgree: () => setState(() => (_consent = !_consent, _error = null)),
        ),
      ],
    );
  }
}
