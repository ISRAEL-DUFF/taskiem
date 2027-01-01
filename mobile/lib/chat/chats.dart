// The chats: the web's chat list (web/src/pages/Links.tsx ChatPage, its list
// pane; ChatRow.tsx), drawn the same at a phone's width: the head, the
// search, the chips, Taskiem's conversation, the businesses asking to link,
// and the conversations with linked businesses.

import 'dart:async';

import 'package:flutter_svg/flutter_svg.dart';
import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/prefs.dart';
import '../app/sound.dart';
import '../app/store.dart';
import '../kit/look.dart' show TkFace, tkFaceTint;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/modal.dart';
import '../kit/motion.dart' show tkStill;
import 'groups.dart' show askSure;
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/open_money.dart' show TkCtaWords, TkQuiet, TkSending, TkWrong, showTkOpenSheet;
import '../kit/open_saved.dart' show showTkActs;
import '../kit/open_settings.dart' show TkPickRow;
import '../kit/sheet.dart' show TkCta, TkSheet;
import '../kit/mobile.dart' show TkChips, TkCoveredBuilder, TkHeadButton, TkPanel, TkRoute, tkInitials;
import '../kit/page.dart' show TkPageScreen;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'customer.dart';
import 'explore.dart';
import 'live.dart';
import 'meet.dart' show LinkFacts, blockBusiness, notConnected, notTaking;
import 'thread.dart' show showHeadMenu;
import 'words.dart';

/// What the list shows, loaded as the web's page loads it.
class ChatsData extends ChangeNotifier {
  ChatsData(this.auth, {DateTime Function()? now, this.live, this.prefs}) : now = now ?? DateTime.now, _session = auth.session {
    // What the phone kept of the list: drawn at once, the server's answer
    // then taking its place.
    _restore();
    // taskiemSeen.ts: a first visit begins at now; afterwards, where it was
    // last seen, kept on the phone.
    taskiemSeen = this.now();
    final p = prefs;
    if (p != null) {
      final began = taskiemSeen!;
      p.ready.then((_) {
        final kept = p.taskiemSeen;
        if (kept == null) {
          p.setTaskiemSeen(began);
        } else if (taskiemSeen == began && kept.isBefore(began)) {
          // Not seen since this began: from where it was last seen.
          taskiemSeen = kept;
          notifyListeners();
        }
      });
    }
    _liveSub = live?.events.listen((e) {
      // A message, one gone, a conversation's settings: the list again,
      // once for a burst (ChatLive.tsx reloadSoon).
      if (e is LiveTaskiem) {
        // taskiemSeen.ts addTaskiemUnread: what Taskiem says after the
        // newest seen, while the person is not looking at it.
        final seen = taskiemSeen;
        if (seen != null && !viewingTaskiem) {
          final said = e.messages.where((m) => m['inbound'] != true && DateTime.parse(m['created_at'] as String).isAfter(seen)).length;
          if (said > 0) {
            taskiemUnread += said;
            notifyListeners();
          }
        }
      }
      if (e is LiveMessage || e is LiveGone || e is LiveConversation) {
        _soon?.cancel();
        _soon = Timer(const Duration(milliseconds: 400), load);
      }
    });
    live?.addListener(notifyListeners);
  }

  final Auth auth;
  final DateTime Function() now;

  /// Where Taskiem's conversation was last seen is kept here.
  final Prefs? prefs;

  /// Whether new orders and payments make a sound (moments.ts soundOn).
  bool get soundOn => prefs?.sound ?? true;
  Set<String>? _seenAlerts;

  /// The chat as it happens, when followed.
  final ChatLive? live;
  StreamSubscription<LiveEvent>? _liveSub;
  Timer? _soon;
  Timer? _every;

  /// When the person last saw Taskiem's conversation at its newest end
  /// (taskiemSeen.ts): what Taskiem said after it is unread.
  DateTime? taskiemSeen;

  /// What Taskiem said since, as the list's row counts it.
  int taskiemUnread = 0;

  /// drafts.ts: the unsent words of each conversation (by its link,
  /// "taskiem", or `customer:<id>`), kept while signed in, as the web keeps
  /// them while the tab is open; the list says "Draft: …" for them.
  final drafts = <String, String>{};

  String draft(String key) => drafts[key] ?? '';

  /// Keeps the words (empty ones are not a draft) and tells the list.
  void setDraft(String key, String text) {
    final was = drafts[key];
    if (text.trim().isEmpty) {
      if (drafts.remove(key) != null) notifyListeners();
    } else if (was != text) {
      drafts[key] = text;
      notifyListeners();
    }
  }

  /// The newest seen.
  void markTaskiemSeen(DateTime at) {
    if (taskiemSeen != null && !at.isAfter(taskiemSeen!)) return;
    taskiemSeen = at;
    prefs?.setTaskiemSeen(at);
    if (taskiemUnread != 0) {
      taskiemUnread = 0;
      notifyListeners();
    }
  }

  /// Whether a conversation's other side is typing: from the stream while
  /// it is connected, else as the list was last told.
  bool typingIn(LinkConversation c) => live?.connected == true ? live!.typing.contains(c.link) : c.typing;

  /// Asks for the list again every 30 seconds while shown (Links.tsx
  /// useLiveRefresh), besides what the stream tells.
  void follow(bool on) {
    _every?.cancel();
    _every = on
        ? Timer.periodic(const Duration(seconds: 30), (_) {
            // Who is signed in could not be read (a weak connection on moving
            // to another business): asked again, the tabs and buttons then come.
            if (auth.me == null) unawaited(auth.refreshMe());
            unawaited(load());
          })
        : null;
  }

  /// Let go (signed out, another business): a screen still closing may
  /// ask it for things for a moment; it answers nothing more.
  bool get disposed => _disposed || auth.session != _session;
  bool _disposed = false;

  /// The session these chats are of.
  final int _session;

  /// What the phone keeps of these chats; none once another session is in
  /// place (what is still being written or answered here is not its).
  LocalStore? get local => disposed ? null : auth.local;

  @override
  void notifyListeners() {
    if (!_disposed) super.notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    _liveSub?.cancel();
    _soon?.cancel();
    _every?.cancel();
    live?.removeListener(notifyListeners);
    super.dispose();
  }

  List<LinkConversation> conversations = const [];
  List<BusinessLink> links = const [];
  int waiting = 0;
  int archivedCustomers = 0;
  bool chatTools = false;
  bool loaded = false;
  String? error;
  final Map<String, Uint8List?> logos = {};

  /// Taskiem's conversation is open and in front.
  bool viewingTaskiem = false;

  /// The conversations' photos, voice notes and PDFs, fetched as shown.
  late final ChatFiles files = ChatFiles(auth.transport);

  TaskiemApi get api => auth.api;

  /// Opens the Orders tab from a chat over the home (the Taskiem chat's
  /// pinned bar and day card): set by the home.
  VoidCallback? openOrders;

  bool _area(String key) => auth.me?.areas?[key] != false;
  bool get linksOn => _area('links');

  /// Customers who wrote to the business's own WhatsApp number: for those
  /// who handle orders, with Orders on (Links.tsx customersOn).
  bool get customersOn => auth.can('storefront.manage|order.handle') && _area('orders');
  List<CustomerChat> customers = const [];
  List<CustomerChat> archivedCustomerChats = const [];

  /// Requests to link we sent to businesses not yet on Taskiem.
  List<BlindLinkRequest> sent = const [];

  /// Whether other businesses may find this one, and whether it was asked.
  LinkSettings? linkSettings;

  /// They order from us, or we from them, not connected (meet.dart): what
  /// blocking them does is said with their orders in it.
  bool tradesUnconnected(BusinessLink l) => conversations.any((c) => c.link == l.id && c.connected == false);

  /// Links.tsx: nothing linked, asked, waiting or sent, and no chat with a
  /// business we trade with, not connected.
  bool get noLinks => conversations.isEmpty && links.where((l) => const ['asked_us', 'active', 'requested', 'not_accepted'].contains(l.state)).isEmpty && sent.isEmpty;

  /// The person may answer requests to link (link.manage, as the web's `can`).
  bool get manage => auth.can('link.manage') && linksOn;

  /// The list as the phone kept it, last time it was read whole.
  void _restore() {
    final j = local?.read('chats');
    if (j is! Map) return;
    try {
      List<Map<String, dynamic>> maps(Object? v) => [for (final x in (v as List? ?? const [])) (x as Map).cast<String, dynamic>()];
      conversations = maps(j['conversations']).map(LinkConversation.fromJson).toList();
      links = maps(j['links']).map(BusinessLink.fromJson).toList();
      sent = maps(j['sent']).map(BlindLinkRequest.fromJson).toList();
      customers = maps(j['customers']).map(CustomerChat.fromJson).toList();
      archivedCustomerChats = maps(j['archived_customers']).map(CustomerChat.fromJson).toList();
      archivedCustomers = archivedCustomerChats.length;
      chatTools = j['chat_tools'] == true;
      waiting = (j['waiting'] as num?)?.toInt() ?? 0;
      final ls = j['link_settings'];
      linkSettings = ls is Map ? LinkSettings.fromJson(ls.cast<String, dynamic>()) : null;
      loaded = true;
      kept = true;
    } on Object {
      // Kept by an older app, or damaged: the server's answer will do.
    }
  }

  void _keep() {
    local?.write('chats', {
      'conversations': [for (final c in conversations) c.toJson()],
      'links': [for (final l in links) l.toJson()],
      'sent': [for (final b in sent) b.toJson()],
      'customers': [for (final c in customers) c.toJson()],
      'archived_customers': [for (final c in archivedCustomerChats) c.toJson()],
      'chat_tools': chatTools,
      'waiting': waiting,
      'link_settings': linkSettings?.toJson(),
    });
  }

  /// Conversations open now: they send what was written in them.
  final openOutboxes = <String>{};

  /// What the businesses we trade with, not connected, are known by, by
  /// link (meet.dart), as last read.
  final linkFacts = <String, LinkFacts>{};

  bool _flushing = false;

  /// What was written offline in conversations not open now (the app
  /// closed before it went): sent once there is a connection, each with
  /// its own client id, so the server takes it once however often it is
  /// tried. One the server refuses stays, to be seen in its conversation.
  Future<void> flushOutbox() async {
    final local = this.local;
    if (local == null || _flushing || !linksOn) return;
    _flushing = true;
    try {
      for (final k in local.outbox()) {
        if (openOutboxes.contains(k.conv) || disposed) continue;
        final j = k.json;
        final text = j['text'] as String? ?? '';
        final reply = j['reply'] is Map ? '${(j['reply'] as Map)['id']}' : null;
        final f = j['file'] is Map ? (j['file'] as Map).cast<String, dynamic>() : null;
        try {
          if (f != null && k.file != null) {
            await auth.transport.upload(
              '/v1/link-chats/${Uri.encodeComponent(k.conv)}/files',
              bytes: k.file!,
              filename: f['name'] as String? ?? 'file',
              type: f['type'] as String? ?? 'application/octet-stream',
              fields: {'client_id': k.id, if (text.isNotEmpty) 'text': text, 'reply_to': ?reply},
            );
          } else {
            await api.sendLinkMessage(
              link: k.conv,
              body: SendLinkMessageRequest(
                text: text,
                clientId: k.id,
                replyTo: reply,
                mentions: [for (final t in (j['tags'] as List? ?? const [])) SendLinkMessageRequestMentionsItem.fromJson((t as Map).cast<String, dynamic>())]
                    .let((l) => l.isEmpty ? null : l),
                preview: j['preview'],
              ),
            );
          }
          local.dropOut(k.id);
        } on Offline {
          return;
        } on ApiError {
          // Refused: left for its conversation to show.
        } on Object {
          // An answer that could not be read: the server took the send (it
          // answered), so it is not sent again and again (each "@Taskiem"
          // resent asked Taskiem once more: 21 November 2026).
          local.dropOut(k.id);
        }
      }
    } finally {
      _flushing = false;
    }
  }

  bool _syncing = false;

  /// K3: what changed in the conversations since the phone last asked
  /// (GET /v1/link-chats/changes): the messages written, read or reacted
  /// to go into what it keeps, those deleted for us leave it. So a
  /// conversation opened offline, or before its page comes, is as it is
  /// now, not as it was when last opened.
  Future<void> syncChanges() async {
    final local = this.local;
    if (local == null || _syncing || !linksOn) return;
    _syncing = true;
    try {
      for (var round = 0; round < 10 && !disposed; round++) {
        final since = local.read('changes_until');
        final r = await auth.transport.send('GET', '/v1/link-chats/changes', query: {if (since is String) 'since': since});
        if (r is! Map) return;
        final byConv = <String, List<Map<String, dynamic>>>{};
        for (final m in (r['messages'] as List? ?? const [])) {
          final j = (m as Map).cast<String, dynamic>();
          (byConv['${j['link']}'] ??= []).add(j);
        }
        for (final e in byConv.entries) {
          local.keepMessages(e.key, e.value);
        }
        for (final g in (r['gone'] as List? ?? const [])) {
          final j = (g as Map).cast<String, dynamic>();
          local.dropMessage('${j['link']}', '${j['id']}');
        }
        local.write('changes_until', r['until']);
        if (r['more'] != true) return;
      }
    } on Object {
      // Asked again with the next load.
    } finally {
      _syncing = false;
    }
  }

  /// Drawn from what the phone kept (not yet, or not, from the server).
  bool kept = false;

  /// The last read found no connection: what shows is what was kept.
  bool offline = false;

  int _loads = 0;

  /// The newest load each part of the list was last told by.
  final _told = <String, int>{};

  Future<void> load() async {
    if (disposed) return;
    final turn = ++_loads;
    error = null;
    offline = false;
    await Future.wait([
      _try('conversations', turn, () async {
        final r = linksOn ? (await api.listLinkChats()).conversations : const <LinkConversation>[];
        return () => conversations = r;
      }),
      _try('links', turn, () async {
        final r = linksOn ? await api.listLinks() : null;
        return () {
          links = r?.links ?? const [];
          sent = r?.sent ?? const [];
        };
      }),
      _try('alerts', turn, () async {
        final on = (await api.getChatTools()).chatTools;
        final alerts = on ? (await api.getChatAlerts()).alerts : const <ChatAlert>[];
        return () {
          chatTools = on;
          waiting = alerts.length;
          // ChatAlerts.tsx loadAlerts: a card new since the last read comes
          // with the sound the owner can turn off; the first read is quiet.
          final seen = _seenAlerts;
          if (seen != null && soundOn && alerts.any((a) => alertNews.contains(a.kind) && !seen.contains(a.key))) unawaited(chime());
          _seenAlerts = {for (final a in alerts) a.key};
        };
      }),
      _try('archived', turn, () async {
        final archived = customersOn ? (await api.listCustomerChats(archived: '1')).chats : const <CustomerChat>[];
        return () {
          archivedCustomers = archived.length;
          archivedCustomerChats = archived;
        };
      }),
      _try('customers', turn, () async {
        final r = customersOn ? (await api.listCustomerChats()).chats : const <CustomerChat>[];
        return () => customers = r;
      }),
      _try('settings', turn, () async {
        final r = manage ? await api.getLinkSettings() : null;
        return () => linkSettings = r;
      }),
    ]);
    if (disposed) return;
    loaded = true;
    // Read whole: kept for next time.
    if (error == null) {
      kept = false;
      try {
        _keep();
      } on Object {
        // Not kept this time.
      }
    }
    if (!offline) {
      unawaited(flushOutbox().then((_) {}, onError: (Object _) {}));
      unawaited(syncChanges());
    }
    notifyListeners();
  }

  /// One part of the list read, then put in place; not when a load asked
  /// after it has answered already (its answer is the older of the two).
  Future<void> _try(String part, int turn, Future<void Function()> Function() read) async {
    bool late() => (_told[part] ?? 0) > turn;
    try {
      final put = await read();
      if (late()) return;
      _told[part] = turn;
      put();
    } on ApiError catch (e) {
      if (late()) return;
      error ??= e.message;
    } on Offline {
      if (late()) return;
      offline = true;
      error ??= 'You’re offline. Your chats show when you’re back online.';
    }
  }

  /// A business's logo, fetched once with the session. A business with
  /// none (404) is not asked again; one that failed (offline, the server
  /// down) is asked again a minute later.
  Uint8List? logo(String business) {
    if (logos.containsKey(business)) return logos[business];
    final failed = _logoFailed[business];
    if (failed != null && now().difference(failed) < const Duration(minutes: 1)) return null;
    logos[business] = null;
    final path = '/v1/links/$business/logo';
    // The one kept on the phone at once (offline too); the server's then
    // takes its place, in case it changed.
    keptMedia(path).then((b) {
      if (b != null && logos[business] == null && !disposed) {
        logos[business] = b;
        notifyListeners();
      }
    });
    auth.transport
        .bytes(path)
        .then(
          (b) {
            logos[business] = Uint8List.fromList(b);
            _logoFailed.remove(business);
            unawaited(keepMediaBytes(path, b));
            notifyListeners();
          },
          onError: (Object e) {
            if (e is ApiError && e.status == 404) return;
            logos.remove(business);
            _logoFailed[business] = now();
          },
        );
    return null;
  }

  final _logoFailed = <String, DateTime>{};

  /// Links.tsx answer: a request to link accepted, declined or blocked
  /// (POST /v1/links/{id}/{answer}); the list read again. Null when done,
  /// else why not.
  Future<String?> answer(BusinessLink l, String a) async {
    try {
      await auth.transport.send('POST', '/v1/links/${Uri.encodeComponent(l.id)}/$a', body: const {});
    } on ApiError catch (e) {
      return e.message;
    } on Offline {
      return 'You’re offline. Try again when you’re back online.';
    }
    await load();
    return null;
  }

  /// Links.tsx: the requests to answer.
  List<BusinessLink> get asked => links.where((l) => l.state == 'asked_us').toList();

  /// The messages this person starred (the Starred chip), newest first;
  /// null until read.
  List<LinkMessage>? starred;

  /// Read again each time the Starred chip is chosen (a star may have
  /// changed since).
  Future<void> loadStarred() async {
    starred = null;
    notifyListeners();
    try {
      starred = (await api.starredLinkMessages()).messages;
    } on ApiError catch (e) {
      starred = const [];
      error = e.message;
    } on Offline {
      starred = const [];
      error = 'You’re offline. Your chats show when you’re back online.';
    }
    notifyListeners();
  }

  /// The name of a linked business's conversation ("They" when unknown).
  String nameOf(String link) => conversations.where((c) => c.link == link).firstOrNull?.name ?? 'They';

  /// links.ts groups: the businesses we asked, waiting (or not accepted).
  List<BusinessLink> get waitingLinks => links.where((l) => l.state == 'requested' || l.state == 'not_accepted').toList();

  /// The count on Unread: businesses and customers, as it lists them.
  int get unreadCount => conversations.where((c) => !c.archived && c.unread > 0).length + customers.where((c) => !c.archived && c.unread > 0).length;
  int get archivedCount => conversations.where((c) => c.archived).length + archivedCustomers;

  /// The count on the Chats tab (App.tsx ChatTabCount): conversations and
  /// customers with something unread, and Taskiem when it said something.
  int get tabCount => unreadCount + (taskiemUnread > 0 ? 1 : 0);
}

enum ChatFilter { all, unread, starred, archived }

class ChatsScreen extends StatelessWidget {
  const ChatsScreen({
    super.key,
    required this.data,
    this.onMenu,
    this.onFind,
    this.onSearchAll,
    this.onOpen,
    this.onOpenTaskiem,
    this.onOpenCustomer,
    this.onOpenAt,
    this.onLinks,
    this.onProfile,
    this.onSwitch,
  });

  final ChatsData data;

  /// The ⋯ menu's Switch: You and the person's other businesses.
  final VoidCallback? onSwitch;
  final VoidCallback? onMenu;
  final VoidCallback? onFind;

  /// Search everywhere (menus-everywhere.md §6): its button in the head.
  final VoidCallback? onSearchAll;

  /// The ⋯ menu's Linked businesses and Your business in Explore.
  final VoidCallback? onLinks;
  final VoidCallback? onProfile;

  /// A conversation with a linked business, opened.
  final ValueChanged<LinkConversation>? onOpen;

  /// Taskiem's conversation, opened.
  final VoidCallback? onOpenTaskiem;

  /// A customer's conversation, opened.
  final ValueChanged<CustomerChat>? onOpenCustomer;

  /// A linked business's conversation, opened at one of its messages (a
  /// starred message, a search's hit).
  final void Function(LinkConversation c, String message)? onOpenAt;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Chats(this));
}

class _Chats extends StatefulWidget {
  const _Chats(this.screen);
  final ChatsScreen screen;

  @override
  State<_Chats> createState() => _ChatsScreenState();
}

class _ChatsScreenState extends State<_Chats> {
  ChatsScreen get _w => widget.screen;
  ChatFilter _filter = ChatFilter.all;
  /// The ask to link being answered (its id), one at a time.
  final _answering = ValueNotifier<String?>(null);

  // The search (Links.tsx): from the first letter the list narrows to what
  // matches; from two, other businesses, messages and customers are
  // looked for too.
  final _q = TextEditingController();
  Timer? _searchSoon;
  SearchLinksResponse? _found;
  List<LinkMessage> _foundMessages = const [];
  SearchCustomerChatsResponse? _foundCustomers;
  Object? _searchError;
  String get _query => _q.text.trim();

  @override
  void dispose() {
    _searchSoon?.cancel();
    _q.dispose();
    _answering.dispose();
    super.dispose();
  }

  /// The words last searched for: the box also tells of the cursor moving.
  String _was = '';

  void _typed() {
    if (_q.text == _was) return;
    _was = _q.text;
    setState(() {});
    _searchSoon?.cancel();
    // What went wrong, and what was found, was for the words before.
    _searchError = null;
    _foundMessages = const [];
    final q = _query;
    if (q.length < 2) {
      _found = null;
      _foundCustomers = null;
      return;
    }
    _searchSoon = Timer(const Duration(milliseconds: 150), () => _search(q));
  }

  Future<void> _search(String q) async {
    final d = _w.data;
    _found = null;
    if (d.linksOn) {
      d.api
          .searchLinks(q: q)
          .then(
            (r) {
              if (mounted && _query == q) setState(() => (_found = r, _searchError = null));
            },
            onError: (Object e) {
              if (mounted && _query == q) setState(() => _searchError = e);
            },
          );
      d.api.searchLinkChats(q: q).then((r) {
        if (mounted && _query == q) setState(() => _foundMessages = r.messages);
      }, onError: (_) {});
    }
    if (d.customersOn) {
      d.api.searchCustomerChats(q: q).then((r) {
        if (mounted && _query == q) setState(() => _foundCustomers = r);
      }, onError: (_) {});
    }
  }

  /// RequestSheet: how we trade with them, then Send request.
  Future<void> _ask({required String title, required String hint, required Map<String, dynamic> to, required String done}) async {
    final sent = await showTkOpenSheet<bool>(context, (_) => _RequestForm(data: _w.data, title: title, hint: hint, to: to));
    if (sent != true || !mounted) return;
    showTkToast(context, done);
    _q.clear();
    await _w.data.load();
  }

  Future<void> _cancel(BusinessLink pending) async {
    final why = await _w.data.answer(pending, 'cancel');
    if (!mounted) return;
    showTkToast(context, why ?? 'Request withdrawn', error: why != null);
    if (_query.length >= 2) _search(_query);
  }

  /// The asks to link, on a page over the chats; it closes when none is left.
  void _openAsked(ChatsData d) => unawaited(Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => TkOpen(child: TkPageScreen(
      title: 'Asks to link',
      backLabel: 'Back to Chats',
      children: [
        ListenableBuilder(
          listenable: Listenable.merge([d, _answering]),
          builder: (context, _) {
            if (d.asked.isEmpty) {
              WidgetsBinding.instance.addPostFrameCallback((_) {
                if (context.mounted) Navigator.of(context).maybePop();
              });
              return const SizedBox.shrink();
            }
            return _Asked(
              links: d.asked,
              manage: d.manage,
              now: d.now(),
              onAnswer: _answer,
              answering: _answering.value,
              onBlock: (context, l) async {
                if (!d.tradesUnconnected(l)) return false;
                if (await blockBusiness(context, d.auth.transport, link: l.id, name: l.name)) await d.load();
                return true;
              },
            );
          },
        ),
      ],
    )),
  )));

  Future<void> _answer(BusinessLink l, String a, String done) async {
    if (_answering.value != null) return;
    _answering.value = l.id;
    final why = await _w.data.answer(l, a);
    if (!mounted) return;
    _answering.value = null;
    showTkToast(context, why ?? done, error: why != null);
  }

  @override
  void initState() {
    super.initState();
    _q.addListener(_typed);
    if (!_w.data.loaded) _w.data.load();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final top = MediaQuery.paddingOf(context).top;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      // The app's own look (docs/spec/mobile-app-look.md, "The chat"): the
      // page's ground, the kit's buttons.
      child: TkAppLook(
        child: ColoredBox(
        color: TkLook.of(context).ground,
        // Not rebuilt under a chat sliding in or out over it.
        child: TkCoveredBuilder(
          listenable: _w.data,
          builder: (context) {
            final d = _w.data;
            final archived = _filter == ChatFilter.archived;
            final query = _query;
            final searching = d.linksOn && query.length >= 2;
            final narrowed = d.linksOn && query.length == 1 ? matchChats(d.conversations, query) : d.conversations;
            final listed = narrowed.where((c) => c.archived == archived && (_filter != ChatFilter.unread || c.unread > 0)).toList();
            final customers = (archived ? d.archivedCustomerChats : d.customers)
                .where((c) => (_filter != ChatFilter.unread || c.unread > 0) && (query.isEmpty || c.name.toLowerCase().contains(query.toLowerCase())))
                .toList();
            // As WhatsApp's: the head and the search stay under the phone's
            // bar; the pills and the chats scroll beneath them.
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                SizedBox(height: top),
                ChatsHead(
                  name: d.auth.me?.tenantName,
                  onMenu: (at) => _menu(d, at),
                  onSearch: _w.onSearchAll,
                  // Find a business: Explore, over the chats.
                  onPrimary: d.linksOn ? (_w.onFind ?? () => showExplore(context, chats: d, onOpen: (c) => _w.onOpen?.call(c))) : null,
                ),
                if (d.linksOn || d.customers.isNotEmpty || d.archivedCustomers > 0) ChatsSearch(controller: _q),
                Expanded(
                  child: ListView(
                  padding: EdgeInsets.only(bottom: 24 + MediaQuery.paddingOf(context).bottom),
                  children: [
                    if (!searching && d.loaded && (d.conversations.isNotEmpty || d.customers.isNotEmpty || d.archivedCustomers > 0))
                      _Chips(
                        filter: _filter,
                        unread: d.unreadCount,
                        archived: d.archivedCount,
                        onPick: (f) {
                          setState(() => _filter = f);
                          if (f == ChatFilter.starred) d.loadStarred();
                        },
                      ),
                    if (d.offline)
                      const OfflineBar(words: 'You’re offline. These are your chats as they were; new ones come when you’re back.')
                    else if (d.error != null)
                      // Calm (21 December 2026): a quiet line with Try again,
                      // never the server's words in a pink box.
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 10, 16, 4),
                        child: Semantics(
                          liveRegion: true,
                          child: Row(
                            children: [
                              TkIcon('b-refund', size: 18, color: TkLook.of(context).icon),
                              const SizedBox(width: 10),
                              Expanded(child: Text('Some chats didn’t load', style: tkText(size: 14, color: TkTheme.tokens(context).muted))),
                              TkTextButton(label: 'Try again', onTap: () => unawaited(d.load())),
                            ],
                          ),
                        ),
                      ),
                    if (_searchError != null)
                      Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 20),
                        child: TkErrorBox(_searchError is ApiError ? (_searchError as ApiError).message : 'You’re offline. Try again when you’re back online.'),
                      ),
                    if (!searching && !archived && _filter != ChatFilter.starred && (query.isEmpty || 'taskiem'.startsWith(query.toLowerCase())))
                      Padding(
                        padding: const EdgeInsets.fromLTRB(20, 0, 16, 0),
                        child: ChatRowsCard(
                          children: [
                          ChatRow(
                          key: const ValueKey('row taskiem'),
                          accent: true,
                          alert: d.waiting > 0,
                          need: d.waiting,
                          title: 'Taskiem',
                          unread: d.taskiemUnread,
                          onTap: _w.onOpenTaskiem,
                          preview: d.draft('taskiem').isNotEmpty
                              ? _previewText(context, '', draft: d.draft('taskiem'))
                              : d.waiting > 0
                              ? Text(
                                  d.waiting == 1 ? '1 thing needs you' : '${d.waiting} things need you',
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: tkText(size: 15, color: t.muted),
                                )
                              : _previewText(context, 'Your own conversation with Taskiem, as on your phone'),
                        ),
                          ],
                        ),
                      ),
                    if (d.customersOn && _filter != ChatFilter.starred)
                      query.length >= 2
                          ? _CustomersFound(found: _foundCustomers, data: d, onOpen: _w.onOpenCustomer)
                          : _Customers(chats: customers, archived: archived, now: d.now(), drafts: d.drafts, onOpen: _w.onOpenCustomer),
                    if (searching)
                      Padding(
                        padding: const EdgeInsets.only(left: 20, right: 16),
                        child: _Results(
                          data: d,
                          query: query,
                          found: _found,
                          messages: _foundMessages,
                          // Under the search box (its 16 px margin collapsing
                          // into the heading's 32), or under customers found.
                          first: (_foundCustomers?.chats.isEmpty ?? true) && (_foundCustomers?.messages.isEmpty ?? true),
                          onOpen: _w.onOpen,
                          onOpenAt: _w.onOpenAt,
                          onAsk: (c) => _ask(
                            title: 'Ask ${c.name} to link',
                            hint: 'Linked, your invoices and orders reach each other by themselves. Nothing is shared until they accept.',
                            to: {'business': c.business},
                            done: 'Asked ${c.name} to link',
                          ),
                          onBlind: (b) => _ask(
                            title: 'Ask ${b.shown} to link',
                            hint: '${blindRowLine(b.kind)} You hear only if it accepts.',
                            to: b.kind == 'phone' ? {'phone': query} : {'address': b.shown},
                            done: 'Request sent',
                          ),
                          onCancel: _cancel,
                        ),
                      )
                    else if (d.linksOn && d.loaded && d.noLinks && _filter != ChatFilter.starred)
                      _GetStarted(
                        data: d,
                        onFind: _w.onFind ?? () => showExplore(context, chats: d, onOpen: (c) => _w.onOpen?.call(c)),
                      )
                    else if (d.asked.isNotEmpty)
                      // Calm: one row, as WhatsApp's Archived: who asks and
                      // how many; their answers on a page of their own.
                      Padding(
                        padding: const EdgeInsets.only(left: 20, right: 16),
                        child: ChatRowsCard(children: [_AskedRow(links: d.asked, onTap: () => _openAsked(d))]),
                      ),
                    if (!searching && _filter == ChatFilter.starred && !d.noLinks)
                      Padding(
                        padding: const EdgeInsets.only(left: 20, right: 16),
                        child: _Starred(data: d, onOpenAt: _w.onOpenAt, afterCard: d.asked.isNotEmpty),
                      ),
                    if (!searching && _filter != ChatFilter.starred && d.conversations.isNotEmpty && !d.noLinks)
                      Padding(
                        padding: const EdgeInsets.only(left: 20, right: 16),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            if (listed.isEmpty)
                              Padding(
                                padding: const EdgeInsets.only(bottom: 8),
                                child: Text(
                                  query.length == 1
                                      ? 'No chat matches “$query”.'
                                      : archived
                                      ? 'No archived chats.'
                                      : _filter == ChatFilter.unread
                                      ? 'Nothing unread.'
                                      : 'No chats.',
                                  style: tkHint(t),
                                ),
                              ),
                            if (listed.isNotEmpty)
                            ChatRowsCard(children: [
                            for (final c in listed)
                              ChatRow(
                                key: ValueKey('row link ${c.link}'),
                                title: c.name,
                                logo: c.logo ? d.logo(c.business) : null,
                                letter: c.name,
                                time: c.last == null ? null : chatTime(c.last!.createdAt, d.now()),
                                ticks: c.last != null && c.last!.mine && c.last!.kind != 'card' ? (read: c.last!.readAt != null) : null,
                                preview: _previewText(
                                  context,
                                  d.typingIn(c)
                                      ? 'typing…'
                                      : c.last != null
                                      ? listPreview(c.last!, c.name)
                                      : c.state == 'active'
                                      ? (c.connected == false ? notConnected : 'Linked')
                                      : (c.connected == false ? notTaking : 'The link has ended'),
                                  typing: d.typingIn(c),
                                  draft: d.draft(c.link),
                                ),
                                unread: c.unread,
                                pinned: c.pinned,
                                muted: c.muted,
                                onTap: _w.onOpen == null ? null : () => _w.onOpen!(c),
                              ),
                            ]),
                          ],
                        ),
                      ),
                    if (!searching && d.linksOn && !d.noLinks && (d.waitingLinks.isNotEmpty || d.sent.isNotEmpty))
                      Padding(
                        padding: const EdgeInsets.only(left: 20, right: 16),
                        child: _Waiting(links: d.waitingLinks, sent: d.sent, now: d.now()),
                      ),
                    if (!searching && d.manage && d.linkSettings != null && d.linkSettings!.askedAt == null && _filter != ChatFilter.starred)
                      _Findable(data: d),
                  ],
                  ),
                ),
              ],
            );
          },
        ),
      ),
      ),
    );
  }

  /// Links.tsx HeadMenu: the app's own settings (where the web has its
  /// pages), and with chat tools the sound for new orders and payments.
  void _menu(ChatsData d, Rect at) {
    final p = d.prefs;
    final links = d.auth.me?.areas?['links'] != false;
    showHeadMenu(
      context,
      at: at,
      items: [
        if (links && _w.onLinks != null) ('Linked businesses', _w.onLinks!),
        if (links && _w.onProfile != null) ('Your business in Explore', _w.onProfile!),
        if (_w.onSwitch != null) ('Switch to You or a business', _w.onSwitch!),
        if (_w.onMenu != null) ('Settings', _w.onMenu!),
        if (d.chatTools && p != null) ('Sound for new orders and payments: ${p.sound ? 'on' : 'off'}', () => p.setSound(!p.sound)),
      ],
    );
  }

  static Widget _previewText(BuildContext context, String s, {bool typing = false, String? draft}) {
    final t = TkTheme.tokens(context);
    // `.chat-row-sub .draft { color: var(--ok); font-weight: 600 }`
    if (draft != null && draft.isNotEmpty) {
      return Text.rich(
        TextSpan(
          children: [
            TextSpan(
              text: 'Draft:',
              style: tkText(size: 15, weight: 600, color: t.ok),
            ),
            TextSpan(text: ' ${draft.replaceAll('\n', ' ')}'),
          ],
        ),
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        softWrap: false,
        style: tkText(size: 15, color: t.muted),
      );
    }
    return Text(
      s,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      softWrap: false,
      style: tkText(size: 15, weight: typing ? 600 : 400, color: typing ? unreadGreen(context) : t.muted),
    );
  }
}

/// The list's head: "Chats" large with whose they are under it, ⋯ and
/// the main round button (+: Find a business; on You, New chat); a search
/// button before them where there is a search of everything. The
/// business's Chats and You's Chats both draw it.
class ChatsHead extends StatelessWidget {
  const ChatsHead({
    super.key,
    this.name,
    this.onMenu,
    this.menuLabel = 'More about the chats',
    this.onSearch,
    this.searchLabel = 'Search everything',
    this.onPrimary,
    this.primaryLabel = 'Find a business to link with',
    this.primaryIcon = 'b-plus',
  });
  final String? name;
  final VoidCallback? onSearch;
  final String searchLabel;

  /// ⋯, given where it is (its menu grows from there).
  final ValueChanged<Rect>? onMenu;
  final String menuLabel;
  final VoidCallback? onPrimary;
  final String primaryLabel;
  final String primaryIcon;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final open = TkOpen.on(context);
    return Padding(
      padding: open ? const EdgeInsets.fromLTRB(20, 14, 16, 14) : const EdgeInsets.fromLTRB(16, 10, 16, 10),
      child: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(
                  header: true,
                  // One word: too wide beside the buttons (large text), it shrinks.
                  child: FittedBox(
                    fit: BoxFit.scaleDown,
                    alignment: Alignment.centerLeft,
                    child: Text('Chats', maxLines: 1, softWrap: false, style: open ? tkOpenType('Chats', size: 34, lineHeight: 1.15, color: t.text) : tkDisplay(size: 22, color: t.text)),
                  ),
                ),
                if (name != null) Text(name!, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: open ? 15 : 13, lineHeight: 1.35, color: t.muted)),
              ],
            ),
          ),
          if (onSearch != null) ...[TkHeadButton(icon: 'b-search', label: searchLabel, onTap: onSearch!), const SizedBox(width: 8)],
          // Its own button, not merged with the title beside it; the menu
          // grows from where it is.
          Builder(
            builder: (context) => TkHeadButton(
              icon: 'b-more',
              label: menuLabel,
              onTap: () {
                final box = context.findRenderObject()! as RenderBox;
                onMenu?.call(box.localToGlobal(Offset.zero) & box.size);
              },
            ),
          ),
          if (onPrimary != null) ...[const SizedBox(width: 8), TkHeadButton(icon: primaryIcon, label: primaryLabel, primary: true, onTap: onPrimary!)],
        ],
      ),
    );
  }
}

/// `.filters .search`: the round search box.
class ChatsSearch extends StatelessWidget {
  const ChatsSearch({super.key, required this.controller, this.label = 'Find a business'});
  final TextEditingController controller;

  /// What a screen reader calls the box.
  final String label;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: TkOpen.on(context) ? const EdgeInsets.fromLTRB(20, 0, 20, 4) : const EdgeInsets.fromLTRB(16, 0, 16, 10),
      // The field's name, with what is typed in it or its hint.
      child: TapField(
        child: Semantics(
          label: label,
          child: Container(
            // Calm: WhatsApp's grey pill (docs/spec/mobile-app-look.md).
            height: TkOpen.on(context) ? 48 : 44,
            decoration: tkFieldBox(context, radius: 999),
            padding: const EdgeInsets.only(left: 16, right: 16),
            child: Row(
              children: [
                TkIcon('search', size: 19, color: t.muted),
                const SizedBox(width: 10),
                Expanded(
                  child: Material(
                    type: MaterialType.transparency,
                    child: TextField(
                      controller: controller,
                      textInputAction: TextInputAction.search,
                      cursorColor: t.text,
                      showCursor: !TkField.debugHideCaret,
                      style: tkText(size: 16, color: t.text),
                      decoration: InputDecoration.collapsed(
                        hintText: 'Search',
                        hintStyle: tkFieldHint(context, tkText(size: 16)),
                      ),
                    ),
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

/// All, Unread, Starred, Archived: the app's segmented switch.
class _Chips extends StatelessWidget {
  const _Chips({required this.filter, required this.unread, required this.archived, required this.onPick});
  final ChatFilter filter;
  final int unread;
  final int archived;
  final ValueChanged<ChatFilter> onPick;

  @override
  Widget build(BuildContext context) => TkChips<ChatFilter>(
      label: 'Show',
      // The chips' edge 16 from the screen's, as the search box over them.
      padding: chatChipsPadding,
      chips: [
        (ChatFilter.all, 'All'),
        (ChatFilter.unread, unread > 0 ? 'Unread $unread' : 'Unread'),
        (ChatFilter.starred, 'Starred'),
        (ChatFilter.archived, archived > 0 ? 'Archived $archived' : 'Archived'),
      ],
      on: filter,
      onPick: onPick,
    );
}

/// Where a chats list's chips sit: their edge under the search box's.
const chatChipsPadding = EdgeInsets.fromLTRB(16, 4, 16, 20);

/// Rows on one rounded card, a hairline between them after the faces.
class ChatRowsCard extends StatelessWidget {
  const ChatRowsCard({super.key, required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) => TkPanel(inset: TkOpen.on(context) ? 78 : 68, children: children);  // the hairline under the words: 48 + 12, as WhatsApp's
}

/// ChatRow.tsx: one conversation, as WhatsApp's row.
class ChatRow extends StatelessWidget {
  const ChatRow({
    super.key,
    required this.title,
    required this.preview,
    this.letter = '',
    this.logo,
    this.time,
    this.ticks,
    this.unread = 0,
    this.pinned = false,
    this.muted = false,
    this.accent = false,
    this.alert = false,
    this.need = 0,
    this.onTap,
    this.avatar,
    this.marks = const [],
    this.shield = false,
  });

  /// A small green shield right after the name: a business whose phone,
  /// registration or payments are checked (its words are said by the row's
  /// own label, so the shield is not heard).
  final bool shield;

  /// Small marks after the name: a customer's lines, WhatsApp and App
  /// (taskiem-for-everyone §11), [off] when that line takes no messages.
  final List<({String label, bool off})> marks;

  /// Its face in place of the letters or logo (a business's photo by its
  /// address, on You).
  final Widget? avatar;

  /// Its count in orange (Taskiem's: what needs you).
  final bool alert;

  /// How many things need you (Taskiem's), in orange where nothing is unread.
  final int need;
  final String title;
  final Widget preview;
  final String letter;
  final Uint8List? logo;
  final String? time;
  final ({bool read})? ticks;
  final int unread;
  final bool pinned;
  final bool muted;
  final bool accent;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // The open look: a face of 54, the words 16 after it.
    final open = TkOpen.on(context);
    final face = open ? 54.0 : 48.0;
    final dark = TkTheme.of(context).mode == TkMode.dark;
    return ChatRowMotion(
      child: GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: onTap,
      child: Padding(
        // As WhatsApp's row: 48 px faces 12 from the edge, the words 12
        // after them, 76 px tall.
        padding: const EdgeInsets.fromLTRB(0, 14, 4, 14),
        child: Row(
          children: [
            accent ? _AccentAvatar(size: face) : (avatar ?? ChatAvatar(name: letter, logo: logo, size: face)),
            SizedBox(width: open ? 16 : 12),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      // The shield right after the name, the time at the
                      // end, however short the name.
                      Expanded(
                        child: Row(
                          children: [
                            Flexible(
                              child: Text(
                                title,
                                maxLines: 1,
                                overflow: TextOverflow.ellipsis,
                                softWrap: false,
                                style: tkText(size: 17, weight: open && (unread > 0 || need > 0) ? 600 : 500, color: t.text),
                              ),
                            ),
                            if (shield) ...[const SizedBox(width: 5), ExcludeSemantics(child: TkIcon('b-shield', size: 15, stroke: 2, color: look.accent))],
                          ],
                        ),
                      ),
                      for (final m in marks) ...[
                        const SizedBox(width: 6),
                        Semantics(
                          label: m.off ? '${m.label}, stopped' : m.label,
                          excludeSemantics: true,
                          // Calm (21 December 2026): the line a small grey
                          // icon (WhatsApp's, the app's phone), red when stopped.
                          child: m.label == 'Group' ? Text('Group', style: tkText(size: 13.5, lineHeight: 1.3, color: t.muted)) : TkIcon(m.label == 'WhatsApp' ? 'b-whatsapp' : 'b-device', size: 15, stroke: 1.9, color: m.off ? TkTheme.tokens(context).danger : TkLook.of(context).icon),
                        ),
                      ],
                      if (time != null) ...[
                        const SizedBox(width: 8),
                        Text(
                          time!,
                          style: tkText(size: 12.5, weight: unread > 0 ? 600 : 400, color: unread > 0 ? unreadGreen(context) : t.muted),
                        ),
                      ],
                    ],
                  ),
                  const SizedBox(height: 2),
                  Row(
                    children: [
                      if (ticks != null) ...[
                        TkIcon('tick-double', size: 16, stroke: 2, color: ticks!.read ? (dark ? look.lime : look.limeInk) : t.muted),
                        const SizedBox(width: 4),
                      ],
                      Expanded(child: preview),
                      if (pinned) ...[const SizedBox(width: 8), TkIcon('pin', size: 14, color: t.muted)],
                      if (muted) ...[const SizedBox(width: 6), TkIcon('mute', size: 14, color: t.muted)],
                      if (unread > 0) ...[
                        const SizedBox(width: 8),
                        Semantics(label: '$unread unread ${unread == 1 ? 'message' : 'messages'}', child: UnreadCount(unread, muted: muted, alert: alert)),
                      ] else if (need > 0) ...[
                        const SizedBox(width: 8),
                        ExcludeSemantics(child: UnreadCount(need, alert: true)),
                      ],
                    ],
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
      ),
    );
  }
}

/// A chat row's motion: rows rise in one after another as the list
/// appears (and a new one as it arrives); a row whose chat moves (a new
/// message takes it to the top) glides to its new place; pressed, it
/// gives a little. Still when the phone asks for less motion.
class ChatRowMotion extends StatefulWidget {
  const ChatRowMotion({super.key, required this.child, this.gives = true});
  final Widget child;

  /// Gives under a finger: a row that opens something.
  final bool gives;

  @override
  State<ChatRowMotion> createState() => _ChatRowMotionState();
}

class _ChatRowMotionState extends State<ChatRowMotion> with TickerProviderStateMixin {
  // Rows made together (one frame's) come in one after another.
  static DateTime _lastBorn = DateTime.fromMillisecondsSinceEpoch(0);
  static int _inBatch = 0;

  late final AnimationController _enter;
  late final CurvedAnimation _enterCurve;
  final _move = ValueNotifier<double>(0);
  AnimationController? _glide;
  double? _at;
  bool _down = false;

  bool get _still => MediaQuery.maybeDisableAnimationsOf(context) ?? false;

  @override
  void initState() {
    super.initState();
    final now = DateTime.now();
    _inBatch = now.difference(_lastBorn) < const Duration(milliseconds: 60) ? _inBatch + 1 : 0;
    _lastBorn = now;
    final delay = (_inBatch < 10 ? _inBatch : 10) * 35;
    _enter = AnimationController(vsync: this, duration: Duration(milliseconds: 320 + delay));
    _enterCurve = CurvedAnimation(parent: _enter, curve: Interval(delay / (320 + delay), 1, curve: Curves.easeOutCubic));
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    if (_still) {
      _enter.value = 1;
    } else if (_enter.value == 0 && !_enter.isAnimating) {
      _enter.forward();
    }
  }

  /// Where the row is in the list (not on the screen: scrolling is not a
  /// move).
  double? _place() {
    final box = context.findRenderObject();
    if (box is! RenderBox || !box.attached || !box.hasSize) return null;
    final scroll = Scrollable.maybeOf(context);
    return box.localToGlobal(Offset.zero).dy + (scroll?.position.hasPixels == true ? scroll!.position.pixels : 0);
  }

  void _measure() {
    if (!mounted) return;
    final now = _place();
    if (now == null) return;
    final was = _at;
    _at = now;
    if (was == null || (was - now).abs() < 1 || _still) return;
    // From where it was to where it is.
    final from = was - now + _move.value;
    _glide?.dispose();
    final g = AnimationController(vsync: this, duration: const Duration(milliseconds: 320));
    final c = CurvedAnimation(parent: g, curve: Curves.easeOutCubic);
    g.addListener(() => _move.value = from * (1 - c.value));
    _glide = g;
    _move.value = from;
    g.forward();
  }

  @override
  void dispose() {
    _glide?.dispose();
    _enterCurve.dispose();
    _enter.dispose();
    _move.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    WidgetsBinding.instance.addPostFrameCallback((_) => _measure());
    return Listener(
      onPointerDown: (_) => setState(() => _down = widget.gives),
      onPointerUp: (_) => setState(() => _down = false),
      onPointerCancel: (_) => setState(() => _down = false),
      child: AnimatedScale(
        scale: _down && !_still ? 0.985 : 1,
        duration: const Duration(milliseconds: 120),
        child: AnimatedBuilder(
          animation: Listenable.merge([_enterCurve, _move]),
          builder: (context, child) => Opacity(
            alwaysIncludeSemantics: true,
            opacity: _enterCurve.value,
            child: Transform.translate(offset: Offset(0, _move.value + 16 * (1 - _enterCurve.value)), child: child),
          ),
          child: widget.child,
        ),
      ),
    );
  }
}

/// Taskiem's avatar: the spark, lime on pine.
class _AccentAvatar extends StatelessWidget {
  const _AccentAvatar({this.size = 48});
  final double size;

  @override
  Widget build(BuildContext context) {
    // Taskiem's mark, the brand's own file, round.
    return ClipOval(child: SvgPicture.asset('assets/brand/mark.svg', width: size, height: size));
  }
}

/// ChatAvatar.tsx: the logo, else the initials on the name's tone.
class ChatAvatar extends StatelessWidget {
  const ChatAvatar({super.key, required this.name, this.logo, this.size = 52, this.letterSize});
  final String name;
  final Uint8List? logo;
  final double size;

  /// The initials' size: the row's 20 px at 52, the head's 15 px.
  final double? letterSize;

  @override
  Widget build(BuildContext context) {
    final l = logo;
    if (l != null) {
      return ClipOval(
        child: Image.memory(l, width: size, height: size, fit: BoxFit.cover, gaplessPlayback: true),
      );
    }
    // As WhatsApp's empty photo: the initials on the name's own colour,
    // as every face in the app (docs/spec/mobile-app-look.md).
    final (ground, ink) = tkFaceTint(context, name);
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(shape: BoxShape.circle, color: ground),
      alignment: Alignment.center,
      child: Text(
        initialsOf(name),
        textScaler: TextScaler.noScaling,
        style: tkText(size: letterSize ?? size * 17 / 48, weight: 600, letterSpacing: 0.2, color: ink),
      ),
    );
  }
}

/// kit.css `[data-tone]`: a tone's ground and ink.
(Color, Color) toneColours(TkTokens t, String tone) => switch (tone) {
  'pine' => (t.tonePineBg, t.tonePineInk),
  'lime' => (t.toneLimeBg, t.toneLimeInk),
  'peach' => (t.tonePeachBg, t.tonePeachInk),
  'yellow' => (t.toneYellowBg, t.toneYellowInk),
  'green' => (t.toneGreenBg, t.toneGreenInk),
  'lavender' => (t.toneLavenderBg, t.toneLavenderInk),
  'blue' => (t.toneBlueBg, t.toneBlueInk),
  _ => (t.toneSandBg, t.toneSandInk),
};

/// One row of a section of links: a face or an icon, the name and, in quiet
/// words, its state, a line or two under them, and what can be done about it.
typedef LinkRowData = ({Key? key, String? name, String? icon, String title, String? state, String sub, Widget? actions});

/// Businesses not linked yet (Asks to link, Waiting for an answer, Businesses
/// on Taskiem): rows as the chats', under their small grey label.
class LinkSection extends StatelessWidget {
  const LinkSection({super.key, this.title, required this.rows, this.top = 32, this.inset = 0});
  final String? title;
  final List<LinkRowData> rows;

  /// The heading's room above.
  final double top;

  /// In from the edge, on a page of their own: under its back arrow.
  final double inset;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final wraps = MediaQuery.textScalerOf(context).scale(10) > 12;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (title != null) _Heading(title!, top: top),
        TkPanel(
          // Under the words: the face 54, 16 after it (the panel takes 8 off).
          inset: inset + 78,
          children: [
            for (final r in rows)
              ChatRowMotion(
                key: r.key,
                // Not a way in: only its words are pressed.
                gives: false,
                child: Padding(
                  padding: EdgeInsets.fromLTRB(inset, 16, 4, r.actions == null ? 16 : 10),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      if (r.icon != null)
                        SizedBox(width: 54, height: 48, child: Center(child: TkIcon(r.icon!, size: 28, stroke: 1.7, duo: true, color: TkLook.of(context).icon)))
                      else
                        TkFace(tkInitials(r.name!), size: 54, name: r.name!),
                      const SizedBox(width: 16),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Row(
                              crossAxisAlignment: CrossAxisAlignment.baseline,
                              textBaseline: TextBaseline.alphabetic,
                              children: [
                                Expanded(child: Text(r.title, maxLines: wraps ? 6 : 3, overflow: TextOverflow.ellipsis, style: tkText(size: 17, weight: 500, color: t.text))),
                                if (r.state != null && !wraps) ...[const SizedBox(width: 12), Text(r.state!, style: tkText(size: 13.5, color: t.muted))],
                              ],
                            ),
                            const SizedBox(height: 2),
                            // With large words the state goes under the name.
                            if (r.state != null && wraps) Text(r.state!, style: tkText(size: 13.5, color: t.muted)),
                            Text(r.sub, style: tkText(size: 15, color: t.muted)),
                            ?r.actions,
                          ],
                        ),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

/// What can be done about a business found, in green words under it.
class _LinkDo extends StatelessWidget {
  const _LinkDo(this.label, {this.semantics, required this.onTap, this.quiet = false});
  final String label;
  final String? semantics;
  final VoidCallback onTap;
  final bool quiet;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: TkInWords(label: label, semantics: semantics, size: 15, flush: true, quiet: quiet, room: const EdgeInsets.only(top: 12, bottom: 12, right: 16), onTap: onTap),
  );
}

/// The Asks to link page's rows: who asks, what they are to you and when,
/// and Accept, Decline or Block for those who may answer; what that means,
/// or who answers, said once under them.
class _Asked extends StatelessWidget {
  const _Asked({required this.links, required this.manage, required this.now, required this.onAnswer, required this.onBlock, this.answering});

  /// Asks and blocks one we trade with, not connected; false for any other,
  /// which is asked about here.
  final Future<bool> Function(BuildContext context, BusinessLink l) onBlock;
  final List<BusinessLink> links;
  final bool manage;
  final DateTime now;

  /// The one being answered: its answers faint until it is done.
  final String? answering;

  /// A request answered: the answer, and what is said once it is done.
  final void Function(BusinessLink l, String answer, String done) onAnswer;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      LinkSection(
        inset: 4,
        rows: [
          for (final l in links)
            (
              key: ValueKey('asks ${l.id}'),
              name: l.name,
              icon: null,
              title: l.name,
              state: null,
              sub: '${roleLine(l.role)}\nAsked ${whenInWords(l.requestedAt, now)}',
              actions: manage
                  ? AnimatedOpacity(
                      opacity: answering == l.id ? 0.4 : 1,
                      duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 180),
                      child: IgnorePointer(ignoring: answering != null, child: _answers(context, l)),
                    )
                  : null,
            ),
        ],
      ),
      const SizedBox(height: 14),
      ChatRowMotion(
        gives: false,
        child: TkQuiet(
          manage
              ? 'Accept to message, share price lists and order. Nothing is shared until you accept, and they are not told if you decline.'
              : links.length == 1
              ? 'An owner or admin answers this.'
              : 'An owner or admin answers these.',
        ),
      ),
    ],
  );

  Widget _answers(BuildContext context, BusinessLink l) {
    final wraps = MediaQuery.textScalerOf(context).scale(10) > 12;
    return Padding(
    padding: const EdgeInsets.only(top: 8),
    child: Row(
      children: [
        Expanded(
          // They wrap: both do not fit large words.
          child: Wrap(
            spacing: wraps ? 22 : 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              TkSmallButton(label: 'Accept', semantics: 'Accept ${l.name}', primary: true, roomy: true, onPressed: () => onAnswer(l, 'accept', 'Linked with ${l.name}')),
              TkInWords(
                label: 'Decline',
                semantics: 'Decline ${l.name}',
                size: 15,
                // Under Accept, in line with it, once they wrap.
                flush: wraps,
                room: EdgeInsets.fromLTRB(wraps ? 0 : 12, 13, 12, 13),
                onTap: () => onAnswer(l, 'decline', 'Declined. They are not told.'),
              ),
            ],
          ),
        ),
        // Block, rarely wanted, under ⋯.
        TapArea(
          child: Semantics(
            button: true,
            label: 'More for ${l.name}',
            excludeSemantics: true,
            onTap: () => _more(context, l),
            child: TkPress(
              onTap: () => _more(context, l),
              child: SizedBox(
                width: 44,
                height: 44,
                child: Align(alignment: Alignment.centerRight, child: TkIcon('b-more', size: 20, stroke: 2.4, color: TkLook.of(context).icon)),
              ),
            ),
          ),
        ),
      ],
    ),
  );
  }
}

extension on _Asked {
  /// ⋯ on a request: Block, after yes.
  Future<void> _more(BuildContext context, BusinessLink l) async {
    final pick = await showTkActs(
      context,
      title: l.name,
      sub: roleLine(l.role),
      lead: TkFace(tkInitials(l.name), size: 48, name: l.name),
      rows: [(key: 'block', words: 'Block ${l.name}', sub: 'Their requests will not reach you, and they are not told', icon: 'b-x-ring', danger: true)],
    );
    if (pick != 'block' || !context.mounted) return;
    if (await onBlock(context, l) || !context.mounted) return;
    final yes = await askSure(
      context,
      title: 'Block ${l.name}?',
      body: 'Their requests will not reach you, and they are not told.',
      ok: 'Block',
      danger: true,
      face: l.name,
    );
    if (yes) onAnswer(l, 'block', 'Blocked');
  }
}

/// Asks to link as one row (calm): the hand, who asks (the first, and how
/// many more), the count in green.
class _AskedRow extends StatelessWidget {
  const _AskedRow({required this.links, required this.onTap});
  final List<BusinessLink> links;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final who = links.length == 1 ? links.first.name : '${links.first.name} and ${links.length - 1} more';
    return ChatIconRow(icon: 'b-hand', title: 'Asks to link', sub: who, semantics: 'Asks to link: $who', count: links.length, onTap: onTap);
  }
}

/// A row among the chats that is a place to go, not a chat (Asks to link,
/// Message requests, Start something): its line icon where a face would be,
/// its words, how many wait.
class ChatIconRow extends StatelessWidget {
  const ChatIconRow({super.key, required this.icon, required this.title, required this.sub, required this.onTap, this.semantics, this.count = 0});
  final String icon, title, sub;
  final String? semantics;
  final int count;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final wraps = MediaQuery.textScalerOf(context).scale(10) > 12;
    return TapArea(
      child: Semantics(
        button: true,
        label: semantics ?? '$title, $sub${count > 0 ? ', $count' : ''}',
        excludeSemantics: true,
        onTap: onTap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(0, 14, 4, 14),
            child: Row(
              children: [
                SizedBox(width: 54, height: 48, child: Center(child: TkIcon(icon, size: 28, stroke: 1.7, duo: true, color: look.icon))),
                const SizedBox(width: 16),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text(title, maxLines: wraps ? 4 : 2, overflow: TextOverflow.ellipsis, style: tkText(size: 17, weight: count > 0 ? 600 : 500, color: t.text)),
                      const SizedBox(height: 2),
                      Text(sub, maxLines: wraps ? 4 : 2, overflow: TextOverflow.ellipsis, style: tkText(size: 15, color: t.muted)),
                    ],
                  ),
                ),
                if (count > 0) ...[const SizedBox(width: 8), UnreadCount(count)],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Links.tsx's Starred messages: each by its business, opened at it.
class _Starred extends StatelessWidget {
  const _Starred({required this.data, this.onOpenAt, this.afterCard = false});
  final ChatsData data;

  /// Under the Asks to link card: its 16 px margin below collapses into
  /// the heading's 32 above (CSS margins).
  final bool afterCard;
  final void Function(LinkConversation c, String message)? onOpenAt;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final list = data.starred;
    return Semantics(
      container: true,
      label: 'Starred messages',
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _Heading('Starred messages', top: afterCard ? 16 : 32),
          if (list == null)
            const SizedBox(height: 120)
          else if (list.isEmpty)
            Text('Nothing starred yet. Open a message’s menu and choose Star to keep it here.', style: tkHint(t))
          else
            for (final m in list)
              ChatRow(
                title: data.nameOf(m.link),
                letter: data.nameOf(m.link),
                time: chatTime(m.createdAt, data.now()),
                preview: Text(
                  previewLine(m, data.nameOf(m.link)),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  softWrap: false,
                  style: tkText(size: 15, color: t.muted),
                ),
                onTap: () {
                  final c = data.conversations.where((c) => c.link == m.link).firstOrNull;
                  if (c != null) onOpenAt?.call(c, m.id);
                },
              ),
        ],
      ),
    );
  }
}

/// The list's `h2`: 15 px semibold, 32 px above (less a margin it
/// collapses into), 12 below.
class _Heading extends StatelessWidget {
  const _Heading(this.text, {this.top = 32});
  final String text;
  final double top;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // A section's small grey label, as on every page (calm).
    return Padding(
      padding: EdgeInsets.only(left: 4, top: top > 12 ? 12 : top, bottom: 4),
      child: Semantics(
        header: true,
        child: Text(text, style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: t.muted)),
      ),
    );
  }
}

/// Links.tsx's search results: the linked businesses found (by name, or a
/// word of their last message), the messages found, and the businesses on
/// Taskiem to ask, or the request a phone number or a page address sends.
class _Results extends StatelessWidget {
  const _Results({
    required this.data,
    required this.query,
    required this.found,
    required this.messages,
    required this.first,
    required this.onAsk,
    required this.onBlind,
    required this.onCancel,
    this.onOpen,
    this.onOpenAt,
  });
  final ChatsData data;
  final String query;
  final SearchLinksResponse? found;
  final List<LinkMessage> messages;
  final bool first;
  final ValueChanged<LinkCard> onAsk;
  final ValueChanged<SearchLinksResponseBlind> onBlind;
  final ValueChanged<BusinessLink> onCancel;
  final ValueChanged<LinkConversation>? onOpen;
  final void Function(LinkConversation c, String message)? onOpenAt;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final d = data;
    final hits = matchChats(d.conversations, query);
    final chats = [
      for (final l in d.links)
        if (matchLinked([l], query).isNotEmpty || hits.any((c) => c.business == l.business))
          if (d.conversations.where((c) => c.business == l.business).firstOrNull case final c?) (l.role, c),
      // One we trade with, not connected, is no link of ours.
      for (final c in hits)
        if (!d.links.any((l) => l.business == c.business)) ('', c),
    ];
    final blind = found?.blind;
    final others = (found?.results ?? const <LinkCard>[])
        // One whose link ended has its chat above, and is asked again here.
        .where((c) => c.state == 'ended' || !d.conversations.any((l) => l.business == c.business))
        .toList();
    var top = first ? 16.0 : 32.0;
    double next() {
      final v = top;
      top = 32;
      return v;
    }

    // Why there is nothing to press, under a business found.
    Widget hint(String s) => Padding(padding: const EdgeInsets.only(top: 4, bottom: 6), child: Text(s, style: tkText(size: 15, color: t.muted)));
    Widget preview(String s) => Text(
      s,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      softWrap: false,
      style: tkText(size: 15, color: t.muted),
    );
    return Semantics(
      container: true,
      label: 'Search results',
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (chats.isNotEmpty) ...[
            _Heading('Chats', top: next()),
            for (final (role, c) in chats)
              ChatRow(
                title: c.name,
                letter: c.name,
                logo: c.logo ? d.logo(c.business) : null,
                preview: preview(c.connected == false ? notConnected : roleLine(role)),
                unread: c.unread,
                onTap: onOpen == null ? null : () => onOpen!(c),
              ),
          ],
          if (messages.isNotEmpty) ...[
            _Heading('Messages', top: next()),
            for (final m in messages)
              ChatRow(
                title: d.nameOf(m.link),
                letter: d.nameOf(m.link),
                time: chatTime(m.createdAt, d.now()),
                preview: preview(previewLine(m, d.nameOf(m.link))),
                onTap: () {
                  final c = d.conversations.where((c) => c.link == m.link).firstOrNull;
                  if (c != null) onOpenAt?.call(c, m.id);
                },
              ),
          ],
          if (blind != null)
            LinkSection(
              title: 'Businesses on Taskiem',
              top: next(),
              rows: [
                (
                  key: const ValueKey('blind'),
                  name: null,
                  icon: 'chat',
                  title: 'Send a link request to ${blind.shown}',
                  state: null,
                  sub: blindRowLine(blind.kind),
                  actions: d.manage ? _LinkDo('Send request', onTap: () => onBlind(blind)) : null,
                ),
              ],
            )
          else if (found == null) ...[
            _Heading('Businesses on Taskiem', top: next()),
            Semantics(label: 'Searching businesses…', child: const SizedBox(height: 96)),
          ] else if (others.isEmpty) ...[
            _Heading('Businesses on Taskiem', top: next()),
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
              child: Text('No business found for “$query”. Only businesses that chose to be found are listed.', style: tkText(size: 15, lineHeight: 1.42, color: t.muted)),
            ),
          ] else
            LinkSection(
              title: 'Businesses on Taskiem',
              top: next(),
              rows: [
                for (final c in others)
                  () {
                    final state = stateWords(c.state);
                    final action = cardAction(c);
                    final pending = requestTo(d.links, c.business);
                    final Widget? actions = action == 'request'
                        ? (d.manage
                              ? _LinkDo('Request link', semantics: 'Request link with ${c.name}', onTap: () => onAsk(c))
                              : hint('An owner or admin can link with this business.'))
                        : c.state == 'requested' && d.manage && pending != null
                        ? _LinkDo('Cancel request', semantics: 'Cancel request to ${c.name}', quiet: true, onTap: () => onCancel(pending))
                        : action == 'answer'
                        ? hint('They asked you: answer under Asks to link.')
                        : null;
                    return (
                      key: ValueKey('found ${c.business}'),
                      name: c.name,
                      icon: null,
                      title: c.name,
                      state: state?.label,
                      sub: foundSub(c),
                      actions: actions,
                    );
                  }(),
              ],
            ),
        ],
      ),
    );
  }
}

/// CustomerChat.tsx CustomerSearch: the customers found by name or number,
/// and the messages that hold the words.
class _CustomersFound extends StatelessWidget {
  const _CustomersFound({required this.found, required this.data, this.onOpen});
  final SearchCustomerChatsResponse? found;
  final ChatsData data;
  final ValueChanged<CustomerChat>? onOpen;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final f = found;
    if (f == null || (f.chats.isEmpty && f.messages.isEmpty)) return const SizedBox.shrink();
    final now = data.now();
    Widget preview(String s) => Text(
      s,
      maxLines: 1,
      overflow: TextOverflow.ellipsis,
      softWrap: false,
      style: tkText(size: 15, color: t.muted),
    );
    CustomerChat? chatOf(String id) => [...data.customers, ...data.archivedCustomerChats, ...f.chats].where((c) => c.id == id).firstOrNull;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16),
      child: Semantics(
        container: true,
        label: 'Customers found',
        explicitChildNodes: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (f.chats.isNotEmpty) ...[
              const _Heading('Customers', top: 16),
              for (final c in f.chats)
                ChatRow(
                  title: customerTitle(c),
                  letter: customerLetter(c),
                  time: chatTime(c.lastAt, now),
                  preview: preview(c.last),
                  unread: c.unread,
                  onTap: onOpen == null ? null : () => onOpen!(c),
                ),
            ],
            if (f.messages.isNotEmpty) ...[
              _Heading('In customers’ messages', top: f.chats.isEmpty ? 16 : 32),
              for (final m in f.messages)
                ChatRow(
                  title: RegExp(r'^\+\d').hasMatch(m.name) ? phoneWords(m.name) : m.name,
                  letter: m.name,
                  time: chatTime(m.createdAt, now),
                  preview: preview('${m.mine ? 'You: ' : ''}${m.body}'),
                  onTap: () {
                    final c = chatOf(m.chatId);
                    if (c != null) onOpen?.call(c);
                  },
                ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Links.tsx RequestSheet's form: what the request means, how we trade
/// with them, Send request or Not now; closes with true once sent.
class _RequestForm extends StatefulWidget {
  const _RequestForm({required this.data, required this.title, required this.hint, required this.to});
  final ChatsData data;
  final String title;
  final String hint;
  final Map<String, dynamic> to;

  @override
  State<_RequestForm> createState() => _RequestFormState();
}

class _RequestFormState extends State<_RequestForm> with TkSending {
  String _role = 'supplier';
  /// Put away while it is asked, whoever opened it still says what came of it.
  Future<void> _send() => sending(() async {
    await widget.data.auth.transport.send('POST', '/v1/links', body: {...widget.to, 'role': _role});
    return true;
  });

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkSheet(
      title: widget.title,
      fit: true,
      bareFooter: true,
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (error case final e?) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(e)),
          TkCtaWords(
            cta: TkCta(label: busy ? 'Sending…' : 'Send request', onTap: busy ? null : _send),
            label: 'Not now',
            onTap: busy ? null : () => Navigator.of(context).pop(false),
          ),
        ],
      ),
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 18),
            child: Text(widget.hint, style: tkText(size: 15, lineHeight: 1.45, color: t.muted)),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 2),
            child: Semantics(header: true, child: Text('How do you trade with them?', style: tkText(size: 16.5, weight: 600, lineHeight: 1.35, color: t.text))),
          ),
          TkPanel(
            inset: 12,
            children: [for (final (role, label) in roleChoices) TkPickRow(title: label, on: _role == role, ring: true, onTap: () => setState(() => _role = role))],
          ),
        ],
      ),
    );
  }
}

/// Links.tsx's Waiting for an answer: the businesses asked, and the
/// requests sent to those not yet on Taskiem.
class _Waiting extends StatelessWidget {
  const _Waiting({required this.links, required this.sent, required this.now});
  final List<BusinessLink> links;
  final List<BlindLinkRequest> sent;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final sentWords = stateWords('sent')!;
    return LinkSection(
      title: 'Waiting for an answer',
      rows: [
        for (final l in links)
          (
            key: ValueKey('waits ${l.id}'),
            name: l.name,
            icon: null,
            title: l.name,
            state: stateWords(l.state)!.label,
            sub: 'Asked ${whenInWords(l.requestedAt, now)}',
            actions: null,
          ),
        for (final b in sent)
          (
            key: ValueKey('sent ${b.id}'),
            name: null,
            icon: 'chat',
            title: b.shown,
            state: sentWords.label,
            sub: 'Sent ${whenInWords(b.createdAt, now)}',
            actions: null,
          ),
      ],
    );
  }
}

/// How many unread, as WhatsApp's: a green round with white figures (lime
/// with dark ones in the dark); grey when the chat is muted. The same green
/// in the open look as in the calm one (the founder, 24 December 2026).
class UnreadCount extends StatelessWidget {
  const UnreadCount(this.count, {super.key, this.muted = false, this.alert = false});
  final int count;
  final bool muted;
  final bool alert;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // Calm, as WhatsApp's: one green for what is unread and what needs
    // you ([alert] no longer orange); grey when muted.
    final (bg, ink) = muted && !alert
        ? (t.tkSoft, t.muted)
        : dark
        ? (unreadGreen(context), const Color(0xFF0D3B2E))
        : (unreadGreen(context), const Color(0xFFFFFFFF));
    return Container(
      constraints: const BoxConstraints(minWidth: 22, minHeight: 22),
      padding: const EdgeInsets.symmetric(horizontal: 7),
      decoration: BoxDecoration(color: bg, borderRadius: BorderRadius.circular(999)),
      alignment: Alignment.center,
      child: Text('$count', style: tkText(size: 12, weight: 700, lineHeight: 1.2, color: ink)),
    );
  }
}

/// The green of an unread count and its time (calm): WhatsApp's, a shade
/// darker so white words keep 4.5:1; lime in the dark. The calm look's own
/// on every page, the open look's darker green never.
Color unreadGreen(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? tkLookDark.lime : tkLookLight.accent;

/// CustomerChat.tsx CustomerRows: the Customers section, how many wait.
class _Customers extends StatelessWidget {
  const _Customers({required this.chats, required this.archived, required this.now, this.drafts = const {}, this.onOpen});
  final List<CustomerChat> chats;

  /// The unsent words, by `customer:<id>`.
  final Map<String, String> drafts;
  final bool archived;
  final DateTime now;
  final ValueChanged<CustomerChat>? onOpen;

  @override
  Widget build(BuildContext context) {
    if (chats.isEmpty) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    final waiting = chats.where((c) => c.unread > 0).length;
    final head = archived ? 'Archived customers' : 'Customers';
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 4, 16, 10),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Semantics(
            header: true,
            // Wrapping with large text: the count goes under the title.
            child: Wrap(
              spacing: 8,
              runSpacing: 4,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                // Calm: the small grey label, how many wait after it.
                Padding(
                  padding: EdgeInsets.only(left: TkOpen.on(context) ? 0 : 8),
                  child: Text(
                    waiting > 0 && !archived ? '$head · ${waiting == 1 ? '1 waiting' : '$waiting waiting'}' : head,
                    style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: t.muted),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 8),
          ChatRowsCard(children: [
          for (final c in chats)
            ChatRow(
              key: ValueKey('row customer ${c.id}'),
              title: customerTitle(c),
              letter: customerLetter(c),
              // One row for a customer on both lines (§11), with each line's mark.
              marks: [
                if (bothLines(c))
                  for (final l in [?lineOf(c, 'whatsapp'), ?lineOf(c, 'app')]) (label: l.line == 'whatsapp' ? 'WhatsApp' : 'App', off: lineShut(l) != null),
              ],
              time: chatTime(c.lastAt, now),
              preview: _ChatsScreenState._previewText(
                context,
                c.stopped ? ((c.replyLine ?? c.line) == 'app' ? 'Stopped messages' : 'Sent STOP') : '${c.lastMine ? 'You: ' : ''}${c.last}',
                draft: drafts['customer:${c.id}'],
              ),
              unread: c.unread,
              onTap: onOpen == null ? null : () => onOpen!(c),
            ),
          ]),
        ],
      ),
    );
  }
}

/// Explore.tsx GetStarted (docs/spec/mobile-app-explore-and-offline.md
/// §2.3): the chats with no linked business yet. Never a bare line: a few
/// businesses to link with, each with Connect; Find a business; and, once
/// asked whether others may find this one and it said no, the switch again.
class _GetStarted extends StatefulWidget {
  const _GetStarted({required this.data, required this.onFind});
  final ChatsData data;
  final VoidCallback onFind;

  @override
  State<_GetStarted> createState() => _GetStartedState();
}

class _GetStartedState extends State<_GetStarted> {
  List<ExploreCard>? _picks;
  final _logos = <String, Uint8List>{};
  bool _busy = false;
  String? _error;

  ChatsData get d => widget.data;

  @override
  void initState() {
    super.initState();
    d.api.explore().then((r) {
      if (!mounted) return;
      final picks = firstPicks(r);
      setState(() => _picks = picks);
      for (final c in picks.where((c) => c.logo)) {
        d.auth.transport.bytes('/v1/explore/${c.business}/logo?size=320&v=${c.v}').then((b) {
          if (mounted) setState(() => _logos[c.business] = Uint8List.fromList(b));
        }, onError: (_) {});
      }
    }, onError: (_) {
      if (mounted) setState(() => _picks = const []);
    });
  }

  Future<void> _run(Future<String> Function() f) async {
    setState(() => (_busy = true, _error = null));
    try {
      final said = await f();
      if (mounted) showTkToast(context, said);
    } on ApiError catch (e) {
      _error = e.message;
    } on Object {
      _error = 'You’re offline. Try again when you’re back online.';
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final s = d.linkSettings;
    final picks = _picks ?? const <ExploreCard>[];
    Widget pill(String label, String semantics, bool primary, VoidCallback onTap) => TapArea(
      child: Semantics(
        button: true,
        label: semantics,
        onTap: _busy ? null : onTap,
        excludeSemantics: true,
        child: TkPress(
          onTap: _busy ? null : onTap,
          child: Container(
            constraints: const BoxConstraints(minHeight: 40),
            padding: const EdgeInsets.symmetric(horizontal: 16),
            alignment: Alignment.center,
            decoration: BoxDecoration(color: primary ? (dark ? t.brandDark : t.brand) : t.tkSoft, borderRadius: BorderRadius.circular(999)),
            child: Text(
              label,
              style: tkText(size: 14, weight: 700, color: primary ? (dark ? t.brandDarkText : t.tkOnPine) : t.text),
            ),
          ),
        ),
      ),
    );
    // Nothing to suggest or ask: one quiet line with Find a business, not
    // a block under the list (calm, 21 December 2026).
    if (picks.isEmpty && _error == null && !(d.manage && s != null && !s.findableNow && s.askedAt != null)) {
      return Padding(
        padding: const EdgeInsets.fromLTRB(20, 4, 12, 16),
        child: Row(
          children: [
            TkIcon('search', size: 18, color: TkLook.of(context).icon),
            const SizedBox(width: 10),
            Expanded(child: Text('Trade with other businesses?', style: tkText(size: 14, color: t.muted))),
            TkTextButton(label: 'Find a business', onTap: widget.onFind),
          ],
        ),
      );
    }
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        // `.tk-start { padding: 24px 20px; gap: 10px }`
        padding: const EdgeInsets.fromLTRB(20, 24, 20, 24),
        decoration: BoxDecoration(color: TkLook.of(context).card, borderRadius: BorderRadius.circular(20)),
        child: Column(
          children: [
            Container(
              width: 56,
              height: 56,
              decoration: BoxDecoration(color: t.tint, borderRadius: BorderRadius.circular(16)),
              alignment: Alignment.center,
              child: TkIcon('chat', size: 26, color: t.tintText),
            ),
            const SizedBox(height: 14),
            Semantics(
              header: true,
              child: Text(
                'Link with the businesses you trade with',
                textAlign: TextAlign.center,
                style: tkDisplay(size: 17, lineHeight: 1.3, color: t.text),
              ),
            ),
            const SizedBox(height: 10),
            Text(
              'Linked, your orders, invoices and payments reach each other by themselves, and you chat here.',
              textAlign: TextAlign.center,
              style: tkText(size: 13, lineHeight: 1.55, color: t.muted),
            ),
            if (_error != null) ...[const SizedBox(height: 10), TkErrorBox(_error!)],
            if (picks.isNotEmpty) ...[
              const SizedBox(height: 12),
              Semantics(
                container: true,
                label: 'Businesses you could link with',
                explicitChildNodes: true,
                child: Column(
                  children: [
                    for (final c in picks)
                      Container(
                        padding: const EdgeInsets.symmetric(vertical: 8),
                        decoration: BoxDecoration(
                          border: identical(c, picks.first) ? null : Border(top: BorderSide(color: t.border)),
                        ),
                        child: Row(
                          children: [
                            ChatAvatar(name: c.name, logo: _logos[c.business], size: 44),
                            const SizedBox(width: 12),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(c.name, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 15, weight: 600, color: t.text)),
                                  if (exploreLine(c).isNotEmpty)
                                    Text(exploreLine(c), maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, color: t.muted)),
                                ],
                              ),
                            ),
                            if (d.manage) ...[
                              const SizedBox(width: 8),
                              pill('Connect', 'Connect with ${c.name}', true, () => _run(() async {
                                await d.auth.transport.send('POST', '/v1/links', body: {'business': c.business, 'role': 'both'});
                                unawaited(d.load());
                                return 'Request sent to ${c.name}';
                              })),
                            ],
                          ],
                        ),
                      ),
                  ],
                ),
              ),
            ],
            const SizedBox(height: 16),
            TapArea(
              child: Semantics(
                button: true,
                label: 'Find a business',
                onTap: widget.onFind,
                excludeSemantics: true,
                child: TkPress(
                  onTap: widget.onFind,
                  child: Container(
                    constraints: const BoxConstraints(minHeight: 56),
                    alignment: Alignment.center,
                    decoration: BoxDecoration(color: dark ? t.brandDark : t.brand, borderRadius: BorderRadius.circular(999)),
                    child: Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TkIcon('search', size: 20, stroke: 2.4, color: dark ? t.brandDarkText : t.brandDark),
                        const SizedBox(width: 8),
                        Text('Find a business', style: tkText(size: 16, weight: 700, color: dark ? t.brandDarkText : t.tkOnPine)),
                      ],
                    ),
                  ),
                ),
              ),
            ),
            if (d.manage && s != null && !s.findableNow && s.askedAt != null) ...[
              const SizedBox(height: 12),
              Wrap(
                alignment: WrapAlignment.center,
                crossAxisAlignment: WrapCrossAlignment.center,
                spacing: 6,
                runSpacing: 4,
                children: [
                  Text('Other businesses cannot find you yet.', style: tkText(size: 14, color: t.muted)),
                  pill('Let them find me', 'Let them find me', false, () async {
                    await _run(() async {
                      await d.auth.transport.send('PUT', '/v1/link-settings', body: {'findable': true});
                      await d.load();
                      return 'Other businesses can find you';
                    });
                    // Found now: asked what it sells, so the categories find it.
                    if (mounted && d.linkSettings?.findableNow == true) await askCategories(this.context, d.auth.transport);
                  }),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Links.tsx FindableQuestion: may other businesses find this one?
class _Findable extends StatefulWidget {
  const _Findable({required this.data});
  final ChatsData data;

  @override
  State<_Findable> createState() => _FindableState();
}

class _FindableState extends State<_Findable> {
  bool _busy = false;

  Future<void> _answer(bool? findable) async {
    setState(() => _busy = true);
    try {
      await widget.data.auth.transport.send('PUT', '/v1/link-settings', body: {'findable': findable});
      await widget.data.load();
    } on Object {
      // Asked again next time.
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final s = widget.data.linkSettings!;
    // Calm: green words, as the cards' actions (21 December 2026).
    Widget button(String label, bool primary, VoidCallback onTap) => TkTextButton(label: label, onTap: _busy ? null : onTap);
    return Semantics(
      container: true,
      child: Container(
        // `margin: 14px 16px 16px`; after the empty card's 16 px below, the
        // two collapse into 16 (CSS block margins).
        margin: EdgeInsets.fromLTRB(16, widget.data.noLinks ? 0 : 14, 16, 16),
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(color: TkLook.of(context).card, borderRadius: BorderRadius.circular(20)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Semantics(
              header: true,
              child: Text(
                'Let other businesses on Taskiem find you?',
                style: tkText(size: 15, weight: 600, lineHeight: 1.35, letterSpacing: -0.15, color: t.text),
              ),
            ),
            const SizedBox(height: 12),
            Text.rich(
              TextSpan(
                children: [
                  const TextSpan(text: 'They would find you by your name, what you sell and your area, from what your storefront already shows, or from your '),
                  TextSpan(
                    text: 'business profile',
                    style: TextStyle(color: dark ? t.brandDark : t.brand, fontWeight: FontWeight.w600),
                  ),
                  TextSpan(text: '. ${findableLine(s)}'),
                ],
              ),
              style: tkText(size: 13, color: t.muted),
            ),
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 8,
              alignment: WrapAlignment.end,
              children: [button('Not now', false, () => _answer(null)), button('Yes, let them find us', true, () => _answer(true))],
            ),
          ],
        ),
      ),
    );
  }
}

/// links.ts findableLine: what "Let other businesses find us" says.
String findableLine(LinkSettings s) {
  if (s.findable == null) {
    return s.findableNow
        ? 'On, because your storefront is published: businesses find you by your name, what you sell and your area, and customers find you in Discover.'
        : 'Off until you publish your storefront or turn it on.';
  }
  return s.findable == true
      ? 'On: businesses find you by your name, what you sell and your area, and customers find you in Discover.'
      : 'Off: only someone who has your phone number or your link, or types your page address in chat, can ask.';
}

/// Offline, with what was kept showing: said quietly, as WhatsApp's
/// "Waiting for network", not as an error.
class OfflineBar extends StatelessWidget {
  const OfflineBar({super.key, required this.words});
  final String words;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      liveRegion: true,
      container: true,
      child: Container(
        margin: const EdgeInsets.fromLTRB(16, 0, 16, 8),
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
        decoration: BoxDecoration(color: t.tkSoft, borderRadius: BorderRadius.circular(14)),
        child: Row(
          children: [
            TkIcon('info', size: 16, color: t.muted),
            const SizedBox(width: 10),
            Expanded(child: Text(words, style: tkText(size: 13.5, color: t.muted))),
          ],
        ),
      ),
    );
  }
}

extension _Let<T> on T {
  R let<R>(R Function(T) f) => f(this);
}
