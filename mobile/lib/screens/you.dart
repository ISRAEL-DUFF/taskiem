// You: a person's own side (docs/spec/taskiem-for-everyone.md §6, §7). A
// personal session opens here, on three tabs: **Chats** (the one list of
// chats with businesses and with people, docs/spec/people-chatting.md §7,
// with Requests and the archived ones apart; New chat finds people;
// **Start something**,
// invitations waiting, the switcher when the person is in businesses),
// **Orders** (every order and booking with any business, §13) and
// **Discover** (businesses to find, §10). Settings, in the head: name,
// phone (Change number, §5.5), saved addresses (§13), notifications and
// signing out. A business's chat link opens its card here (§8.2).

import 'dart:async';

import 'package:flutter/material.dart' show RefreshIndicator;
import 'package:flutter/services.dart' show SystemUiOverlayStyle;
import 'package:flutter/widgets.dart';

import '../voice/voice_settings.dart';
import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/applinks.dart';
import '../app/auth.dart';
import '../app/phone.dart';
import '../chat/approve.dart' show TkTextBox;
import '../app/notify.dart' show PhoneNotifications, PushNote, youChatOf;
import '../app/presence.dart';
import '../chat/people_cards.dart' show PayoutAccountPage;
import '../chat/payroll_team.dart' show openMyPay;
import '../chat/biz_app_repeat.dart' show AgreementsPage;
import '../chat/biz_apps_page.dart' show AppsPage;
import '../chat/saved_accounts.dart' show SavedAccountsPage;
import '../chat/people_chat.dart' show PeopleChatData, PeopleChatScreen;
import '../chat/people_contacts.dart' show ContactMatch, ContactsMatchScreen, DevicePhoneContacts, PeopleContactsScreen, PhoneContacts, contactsDay, recheckContacts;
import '../chat/people_find.dart';
import '../chat/people_live.dart';
import '../chat/people_search.dart';
import '../chat/people_standing.dart';
import '../chat/people_settings.dart' show BlockedPeopleScreen, PeoplePrivacyPage;
import '../chat/your_orders.dart' show YourOrderPage;
import '../app/prefs.dart' show Prefs;
import '../app/sound.dart' show chime;
import '../theme/look.dart';
import '../chat/addresses.dart' show SavedAddressesPage;
import '../chat/discover.dart' show DiscoverTab;
import '../chat/group_chat.dart' show GroupChatData, GroupChatScreen;
import '../chat/group_new.dart' show GroupJoinScreen;
import '../chat/help.dart' show HelpScreen;
import '../chat/my_chat.dart';
import '../chat/your_orders.dart' show YourOrdersTab;
import '../chat/you_taskiem.dart' show YouTaskiemScreen;
import '../chat/chats.dart' show ChatIconRow, ChatRow, ChatRowsCard, ChatsHead, ChatsSearch, chatChipsPadding;
import '../chat/words.dart' show matchWords;
import '../chat/you_wallet.dart' show YouPayLimitPage, YouWalletPage;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, tkOnLine;
import '../kit/open_settings.dart' show TkMiddleWords, TkPageSays, TkStepBars;
import '../kit/list.dart' show TkEmpty;
import '../kit/load_more.dart';
import '../kit/polling.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/look.dart';
import '../kit/page.dart';
import '../chat/groups.dart' show OpenGroup, askSure, pickAction;
import '../kit/sheet.dart' show TkKitField, TkCta;
import 'sign_in.dart' show CodeBoxes;
import '../theme/theme.dart';
import 'chat_link.dart';
import 'forgot_password.dart' show ResetPasswordScreen;
import 'announcement.dart';
import 'home_tabs.dart';
import 'second_proof.dart';
import 'secure_account.dart' show SecureAccountScreen;
import 'settings_more.dart' show YouChatsSection;
import 'sign_in_way.dart';
import 'start_something.dart';
import 'you_links.dart';
import 'you_fingerprint.dart' show FingerprintScreen;
import 'you_pin.dart' show PinScreen;
import 'data_copy.dart';
import 'you_account.dart';
import '../chat/composer.dart' show Pickers;
import '../app/route.dart' show youRouteOf;
import 'switcher.dart';
import 'terms.dart' show TermsLine;
import 'test_code.dart';
import '../voice/voice_sign_out.dart' show signOutAsking;

/// The words for an error, as the sign-in screens say them.
String _say(Object e) => switch (e) {
      ApiError() => e.message,
      Offline() => 'You’re offline. Try again when you’re back online.',
      _ => 'Something went wrong. Try again.',
    };

class YouHome extends StatefulWidget {
  const YouHome({super.key, required this.auth, this.links, this.now = DateTime.now, this.notify, this.prefs, this.contacts = const DevicePhoneContacts(), this.presence = true, this.live});
  final Auth auth;

  /// You's live connection (`GET /v1/me/live`): made here while [presence]
  /// is on, unless a test gives its own.
  final PeopleLive? live;

  /// The phone's contacts, read only once the person agrees (a test's own).
  final PhoneContacts contacts;

  /// Says the person is here while the app is open (people-chatting §13).
  final bool presence;

  /// Notifications on this phone, here You's: a business answering a chat.
  final PhoneNotifications? notify;
  final Prefs? prefs;

  /// Links that open the app: a second proof's link opened on this phone,
  /// a business's chat link.
  final LinkInbox? links;
  final DateTime Function() now;

  @override
  State<YouHome> createState() => _YouHomeState();
}

class _YouHomeState extends State<YouHome> with Polling {
  List<Invitation> _invitations = const [];

  /// The list shown: all chats, the unread ones, or the archived ones (as
  /// main's Chats: All, Unread, Archived).
  _Show _show = _Show.all;
  String? _error;
  bool _busy = false;
  /// You's live connection: open while the app is in front (Presence opens
  /// and closes it); the screens on You read what it tells.
  late final PeopleLive? _live = widget.live ?? (widget.presence ? PeopleLive(widget.auth.transport) : null);
  late final MyChats _chats = MyChats(widget.auth, live: _live);
  late final Presence _presence = Presence(widget.auth.api, live: _live);

  /// The list read again every 10 seconds, or every 30 while the live
  /// connection is open (only to reconcile).
  final _slow = SlowWhileLive();

  /// Found by the daily re-check of the phone's contacts (§5.3): not in
  /// the person's contacts yet; kept only while You is open.
  List<ContactMatch> _fromContacts = const [];

  /// The person's standing with the moderators, read quietly: its notice
  /// shows while a decision is unseen.
  PersonStanding? _standing;

  /// Told each time Orders is shown again: it reads itself again.
  final _ordersShown = ValueNotifier<int>(0);

  /// Told each time the Wallet tab is shown again, or a push opens it while
  /// it is shown: its balance and movements are read again.
  final _walletShown = ValueNotifier<int>(0);

  /// A tab opened by a push or a link; the Wallet read again when it was
  /// already the one shown (shown again, [HomeTabs.onShow] tells it).
  void _showTab(int i) {
    final tabs = _tabs.currentState;
    if (i == youTabWallet && tabs?.open == i) _walletShown.value++;
    tabs?.show(i);
  }

  /// What Taskiem tells everyone.
  late final _told = Announcements(widget.auth);

  /// The tabs, for a link that opens one.
  final _tabs = GlobalKey<HomeTabsState>();

  @override
  void initState() {
    super.initState();
    PeopleLive.hold(widget.auth, _live);
    _load();
    unawaited(_recheckContacts());
    if (widget.presence) {
      _presence.start();
    } else {
      _live?.start();
    }
    widget.links?.addListener(_linked);
    // Your standing opened from a push or Settings: the notice reads again.
    standingSeen.addListener(_standingSeen);
    WidgetsBinding.instance.addPostFrameCallback((_) => _linked());
    // New messages show in the list while it is seen: not while the app
    // is put away (the server takes a read as the person being here) or
    // a screen covers it.
    startPolling(const Duration(seconds: 10), () {
      if (_slow.due(_live)) _chats.load();
    });
    // What the connection tells is read while the list is seen; covered by
    // a chat, once when it is on top again.
    _chats.whenSeen = readWhenSeen;
    // Notifications on this phone, on the person's own side: a tapped one
    // opens its chat; one that comes with the app open is a toast; asked
    // once.
    final notify = widget.notify;
    if (notify != null) {
      notify.addListener(_notified);
      notify.onArrived = _arrived;
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        await notify.start();
        if (!mounted) return;
        _notified();
        if (await notify.shouldAsk() && mounted) await _askOnce(notify);
      });
    }
  }

  /// A tapped notification: its chat (a business's or a person's), or
  /// Requests, over the list.
  void _notified() {
    final notify = widget.notify;
    if (notify == null || !mounted) return;
    final problem = notify.takeProblem();
    if (problem != null) showTkToast(context, problem, error: true);
    final link = notify.takePending();
    final id = youChatOf(link);
    if (id != null) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      unawaited(_open(PersonChat.fromJson(_stub(id))));
      return;
    }
    final you = link == null ? null : youRouteOf(link);
    if (you == null) return;
    Navigator.of(context).popUntil((r) => r.isFirst);
    unawaited(openYouPage(context, widget.auth, you, open: _openId, openPerson: _openPerson, openGroup: _openGroup, showTab: _showTab, now: widget.now));
  }

  /// Enough of a chat to open it by its id (the rest is read as it opens).
  static Map<String, dynamic> _stub(String id) => {
    'id': id, 'business': '', 'name': 'Business', 'last': '', 'last_at': DateTime.now().toUtc().toIso8601String(), 'last_mine': false,
    'unread': 0, 'muted': false, 'archived': false, 'blocked': false, 'blocked_you': false, 'offers': 'unasked', 'ask_offers': false,
  };

  void _arrived(PushNote n) {
    if (!mounted) return;
    if (widget.prefs?.sound ?? true) unawaited(chime());
    final words = n.body.isEmpty ? n.title : '${n.title}: ${n.body}';
    showTkToast(context, words, action: 'Open', onAction: () => widget.notify?.open(n.data));
    unawaited(_chats.load());
  }

  Future<void> _askOnce(PhoneNotifications notify) async {
    final yes = await askSure(
      context,
      title: 'Get a notification when a business or a person messages you?',
      body: 'Taskiem tells you on this phone, even when the app is closed. You can change this in Settings.',
      ok: 'Yes',
      cancel: 'Not now',
      icon: 'b-bell',
    );
    if (yes) {
      await notify.turnOn();
      if (mounted && notify.error != null) showTkToast(context, notify.error!, error: true);
    } else {
      await notify.declined();
    }
  }

  @override
  void dispose() {
    final notify = widget.notify;
    notify?.removeListener(_notified);
    if (notify?.onArrived == _arrived) notify?.onArrived = null;
    if (widget.presence) _presence.stop();
    if (PeopleLive.of(widget.auth) == _live) PeopleLive.hold(widget.auth, null);
    if (widget.live == null) {
      _live?.dispose();
    } else {
      _live?.stop();
    }
    widget.links?.removeListener(_linked);
    standingSeen.removeListener(_standingSeen);
    _chats.dispose();
    _q.dispose();
    _told.dispose();
    _ordersShown.dispose();
    _walletShown.dispose();
    super.dispose();
  }

  void _standingSeen() => unawaited(_readStanding());

  /// Your standing, read quietly: nothing shown when it cannot be read.
  Future<void> _readStanding() async {
    try {
      final s = await widget.auth.api.getMyStanding();
      if (mounted) setState(() => _standing = s);
    } on Object {
      // No notice.
    }
  }

  Future<void> _openStanding() async {
    await tkPush<void>(context, YourStandingScreen(auth: widget.auth, now: widget.now));
    await _readStanding();
  }

  Future<void> _load() async {
    await Future.wait([
      _readStanding(),
      _told.load(),
      _chats.load(),
      () async {
        try {
          final r = await widget.auth.api.myInvitations();
          if (mounted) setState(() => _invitations = r.invitations);
        } on Object {
          // None shown; read again next time.
        }
      }(),
    ]);
  }

  /// A chat opened, and the list read again when it is closed.
  Future<void> _open(PersonChat c, {String? notice, String draft = ''}) => _openId(c.id, notice: notice, draft: draft);

  /// A row of the one list: a business's chat, or a person's.
  Future<void> _openItem(ChatListItem c) => switch (c.kind) {
    'person' => _openPerson(c.id),
    'group' => _openGroup(c.id),
    _ => _openId(c.id),
  };

  /// A group opened by its id ([focus]: at one of its messages); the list
  /// read again after.
  Future<void> _openGroup(String id, {String? focus}) async {
    await tkPush<void>(
      context,
      GroupChatScreen(
        data: GroupChatData(widget.auth, id, now: widget.now, focus: focus),
        notify: widget.notify,
        openBusiness: _openId,
        openPerson: _openPerson,
        openOrder: (business, reference) => tkPush<void>(context, YourOrderPage.of(auth: widget.auth, business: business, reference: reference, onOpenChat: _openId, now: widget.now)),
      ),
    );
    await _chats.load();
  }

  /// A group opened at one of its messages (a search's hit, a starred one).
  Future<void> _openGroupAt(String id, String message) => _openGroup(id, focus: message);

  /// A chat with a person opened by its id (or as just started); the list
  /// read again after.
  Future<void> _openPerson(String id, {PeopleChat? started}) async {
    await tkPush<void>(
      context,
      PeopleChatScreen(
        data: PeopleChatData(widget.auth, id, now: widget.now, started: started),
        notify: widget.notify,
        openBusiness: _openId,
        openOrder: (business, reference) => tkPush<void>(context, YourOrderPage.of(auth: widget.auth, business: business, reference: reference, onOpenChat: _openId, now: widget.now)),
      ),
    );
    await _chats.load();
  }

  /// The phone's contacts checked again, at most once a day, only if the
  /// person agreed before and the phone still allows it (§5.3).
  Future<void> _recheckContacts() async {
    final prefs = widget.prefs;
    if (prefs == null || !prefs.loaded) return;
    try {
      final found = await recheckContacts(api: widget.auth.api, contacts: widget.contacts, checked: prefs.contactsChecked, now: widget.now(), remember: prefs.setContactsChecked);
      if (found != null && mounted) setState(() => _fromContacts = found);
    } on Object {
      // Checked again another day.
    }
  }

  /// Agreed and checked from New chat: the day kept for the re-check.
  void _contactsChecked() => unawaited(widget.prefs?.setContactsChecked(contactsDay(widget.now())));

  /// Start a chat with someone found among the contacts.
  Future<void> _chatWith(String person) => chatWithPerson(context, widget.auth, _openPerson, person: person);

  /// A chat with a person opened at one of its messages (a search's hit, a
  /// starred message).
  Future<void> _openPersonAt(String id, String message) async {
    await tkPush<void>(
      context,
      PeopleChatScreen(
        data: PeopleChatData(widget.auth, id, now: widget.now, focus: message),
        notify: widget.notify,
        openBusiness: _openId,
        openOrder: (business, reference) => tkPush<void>(context, YourOrderPage.of(auth: widget.auth, business: business, reference: reference, onOpenChat: _openId, now: widget.now)),
      ),
    );
    await _chats.load();
  }

  /// New chat: finding people (people-chatting §5).
  Future<void> _newChat() async {
    await tkPush<void>(context, NewPeopleChatScreen(auth: widget.auth, openChat: _openPerson, contacts: widget.contacts, onContactsChecked: _contactsChecked, openGroup: _openGroup));
    await _chats.load();
  }

  /// A chat opened by its id (from Orders and Discover too), with a tool
  /// over it when asked; the list read again when it is closed.
  Future<void> _openId(String id, {String? notice, String draft = '', String? tool}) async {
    await tkPush<void>(context, MyChatScreen(data: MyChatData(widget.auth, id, notice: notice, prefs: widget.prefs, now: widget.now), draft: draft, notify: widget.notify, tool: tool));
    await _chats.load();
  }

  /// The email's link to confirm this phone (§5.4), or a business's chat
  /// link (§8.2), opened in the app.
  Future<void> _linked() async {
    // A password reset's link: Choose a new password over the app (saving it
    // signs every session out, this one too).
    final reset = widget.links?.takeReset();
    if (reset != null && mounted) {
      final nav = Navigator.of(context);
      unawaited(nav.push(TkRoute<void>(pageBuilder: (_, _, _) => ResetPasswordScreen(auth: widget.auth, token: reset, onDone: nav.pop))));
    }
    final page = widget.links?.waiting == true ? widget.links!.take() : null;
    if (page == null || !mounted) return;
    // A person's link (people-chatting §5.2): who it is, then the chat.
    // A group's link (people-chatting §9): the group, then Join.
    final group = groupLinkCodeOf(page);
    if (group != null) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      await tkPush<void>(context, GroupJoinScreen(auth: widget.auth, code: group, openGroup: _openGroup));
      await _chats.load();
      return;
    }
    final person = personLinkOf(page);
    if (person != null) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      await tkPush<void>(context, PersonLinkScreen(auth: widget.auth, code: person, openChat: _openPerson));
      await _chats.load();
      return;
    }
    // A business app's link (business-apps §8).
    final app = appLinkOf(page);
    if (app != null) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      await tkPush<void>(context, YouTaskiemScreen(auth: widget.auth, prefs: widget.prefs, now: widget.now, app: app));
      return;
    }
    final code = chatCodeOf(page);
    if (code != null) {
      // Seen on the way in: the chat starts at once.
      final auto = widget.links!.shownSignedOut;
      widget.links!.shownSignedOut = false;
      await tkPush<void>(
        context,
        ChatLinkScreen(
          auth: widget.auth,
          code: code,
          autoStart: auto,
          onStarted: (c) {
            Navigator.of(context).pop();
            _open(c, notice: c.notice);
          },
        ),
      );
      await _chats.load();
      return;
    }
    // You's own pages (/you, a chat, Orders, an order, Discover, a
    // business's profile): its tab, and the screen over it.
    final you = youRouteOf(page);
    if (you != null) {
      Navigator.of(context).popUntil((r) => r.isFirst);
      await openYouPage(context, widget.auth, you, open: _openId, openPerson: _openPerson, openGroup: _openGroup, showTab: _showTab, now: widget.now);
      return;
    }
    if (await openSecondProofLink(context, widget.auth, page)) return;
    // A business's page (an invoice, an order, Approvals): which one it is
    // of is not known here, so it is said, never dropped.
    if (mounted) showTkToast(context, 'That link is for a business. Switch to yours, then open it again.');
  }

  Future<void> _join(Invitation inv) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final j = await widget.auth.transport.send('POST', '/v1/me/invitations/${Uri.encodeComponent(inv.tenantId)}/accept');
      // Read as it came: the ways may name only those the person has.
      final r = (j as Map).cast<String, dynamic>();
      final token = r['token'] as String?;
      // Moved into the business: the app opens on it.
      if (token != null) return await widget.auth.signedInWith(token);
      await widget.auth.refreshMe();
      await _load();
      final need = r['sign_in'] as String?;
      if (!mounted) return;
      if (need != null && need != 'session_ended') {
        // A member now, but the business asks for a step first (its
        // sign-in rules, or a second proof on a new phone): that step,
        // then the business opens. The session stays on You till then.
        setState(() => _busy = false);
        await showBusinessStep(
          context,
          widget.auth,
          to: BusinessEntry(id: inv.tenantId, name: inv.tenant, locked: true, lock: need),
          need: need,
          ways: ProofWays.of(r['ways']),
        );
        return;
      }
      showTkToast(context, 'You joined ${inv.tenant}. Open it from Switch.');
    } on Object catch (e) {
      _error = _say(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// A new phone's businesses stay locked until it is proved (§5.4).
  Future<void> _prove() => showSecondProof(
        context,
        widget.auth,
        ways: ProofWays.ofMe(widget.auth.me),
        onProved: () async {
          await widget.auth.refreshMe();
          if (mounted) showTkToast(context, 'Done: this device is yours now. Your businesses are open to you here.');
        },
      );

  Future<void> _decline(Invitation inv) async {
    setState(() => _busy = true);
    try {
      await widget.auth.api.declineInvitation(tenant: inv.tenantId);
      await _load();
    } on Object catch (e) {
      _error = _say(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// You's tabs (§7; personal-money.md §7): Chats, Wallet, Orders and
  /// Discover; Settings is in the head.
  @override
  Widget build(BuildContext context) => HomeTabs(
    key: _tabs,
    count: () => _chats.unread,
    counted: _chats,
    offline: widget.auth.transport.offline,
    news: TermsLine(auth: widget.auth, child: AnnouncementLine(told: _told)),
    onShow: (i) {
      if (i == youTabOrders) _ordersShown.value++;
      if (i == youTabWallet) _walletShown.value++;
    },
    tabs: [
      // The open look (docs/spec/mobile-app-look.md, "The open look"), as
      // the business's Chats.
      (label: 'Chats', icon: 'b-chat', build: (_) => TkOpen(child: Builder(builder: _chatsTab))),
      // The person's own wallet (personal-money.md §7), as a business's
      // Wallet tab.
      (label: 'Wallet', icon: 'b-bank', build: (_) => YouWalletPage(auth: widget.auth, now: widget.now, shown: _walletShown)),
      (label: 'Orders', icon: 'b-box', build: (_) => YourOrdersTab(auth: widget.auth, onOpenChat: _openId, now: widget.now, shown: _ordersShown)),
      (label: 'Discover', icon: 'b-search', build: (_) => DiscoverTab(auth: widget.auth, onOpenChat: _openId)),
    ],
  );

  /// ⋯ on Chats: Settings, the switcher (with a business), Start something.
  Future<void> _more(List<BusinessEntry> businesses) async {
    final auth = widget.auth;
    final k = await pickAction(
      context,
      title: 'You',
      actions: [
        ('settings', 'Settings', 'settings', false),
        if (businesses.isNotEmpty) ('switch', 'Switch to a business', 'loop', false),
        ('start', 'Start something', 'b-plus', false),
      ],
    );
    if (!mounted || k == null) return;
    switch (k) {
      case 'settings':
        await tkPush<void>(context, YouSettingsScreen(auth: auth, notify: widget.notify, onOpenChat: _openId, onOpenPerson: _openPerson, onOpenGroup: _openGroup, contacts: widget.contacts, onContactsChecked: _contactsChecked, now: widget.now, prefs: widget.prefs));
      case 'switch':
        await showSwitcher(context, auth);
      case 'start':
        await tkPush<void>(context, StartSomethingScreen(auth: auth));
    }
  }

  /// The search over Chats (as the business's): typing narrows the list.
  final _q = TextEditingController();
  String get _query => _q.text.trim();

  /// The full search: people, groups and starred messages ([words] already
  /// typed are searched as it opens).
  Future<void> _searchAll([String words = '']) =>
      tkPush<void>(context, PeopleSearchScreen(auth: widget.auth, openAt: _openPersonAt, openGroupAt: _openGroupAt, now: widget.now, query: words));

  /// Start something: beside the businesses, or as a row among the chats.
  Widget _start(BuildContext context, Auth auth, {bool face = false}) {
    void go() => tkPush<void>(context, StartSomethingScreen(auth: auth));
    const title = 'Start something', sub = 'A business, or workflows';
    if (!face) return ChatIconRow(icon: 'b-plus', title: title, sub: sub, semantics: '$title, $sub', onTap: go);
    return TkListRow(title: title, sub: sub, face: Center(child: TkIcon('b-plus', size: 26, stroke: 1.7, color: TkLook.of(context).icon)), onTap: go);
  }

  /// You's Chats, built as the business's Chats (`ChatsScreen`): the head
  /// and the search stay under the phone's bar; the chips and the chats
  /// scroll beneath them. Pulled down, read again.
  Widget _chatsTab(BuildContext context) {
    final auth = widget.auth;
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final pad = MediaQuery.paddingOf(context);
    final businesses = businessesOnly(auth.me?.businesses);
    const side = EdgeInsets.symmetric(horizontal: 16);
    // The chats' own: the faces at 20, as the words above them.
    const list = EdgeInsets.only(left: 20, right: 16);
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: dark ? SystemUiOverlayStyle.light : SystemUiOverlayStyle.dark,
      child: TkAppLook(
        child: ColoredBox(
          color: TkLook.of(context).ground,
          child: ListenableBuilder(
            listenable: Listenable.merge([auth, _chats, _q, ?_live]),
            builder: (context, _) {
              final query = _query;
              final typed = query.isNotEmpty;
              final chats = _chats.chats;
              final archived = _chats.archived;
              final requests = _chats.requests + _chats.invites;
              final all = _show == _Show.all;
              final picked = switch (_show) {
                _Show.all => chats ?? const <ChatListItem>[],
                _Show.unread => (chats ?? const <ChatListItem>[]).where((c) => c.unread > 0).toList(),
                _Show.businesses => (chats ?? const <ChatListItem>[]).where((c) => c.kind == 'business').toList(),
                _Show.archived => archived,
              };
              // As the business's list: each word typed begins a word of a
              // chat's name or its last line.
              final shown = typed ? matchWords(picked, query, (c) => '${c.name} ${myChatPreview(c)}') : picked;
              final taskiem = (all || _show == _Show.unread) && (!typed || 'taskiem'.startsWith(query.toLowerCase()));
              final rows = MyChatRows(chats: shown, now: widget.now(), onOpen: _openItem, transport: auth.transport, live: _live).rows(context);
              final top = [
                if (!typed && all && requests > 0)
                  ChatIconRow(
                    title: _chats.requests == 0 ? 'Invites to groups' : 'Message requests',
                    sub: _chats.invites == 0
                        ? 'From people you haven’t chatted with'
                        : (_chats.requests == 0 ? 'Groups you were invited to' : 'From people you haven’t chatted with, and groups'),
                    icon: 'b-hand',
                    count: requests,
                    semantics: '${_chats.requests == 0 ? 'Invites to groups' : 'Message requests'}, $requests',
                    onTap: () async {
                      await tkPush<void>(context, PeopleRequestsScreen(auth: auth, openChat: _openPerson, openGroup: _openGroup, now: widget.now));
                      await _chats.load();
                    },
                  ),
                if (!typed && all && _fromContacts.isNotEmpty)
                  ChatIconRow(
                    title: _fromContacts.length == 1 ? '1 of your contacts is on Taskiem' : '${_fromContacts.length} of your contacts are on Taskiem',
                    sub: 'Found from your phone’s contacts today',
                    icon: 'b-people',
                    onTap: () async {
                      await tkPush<void>(context, ContactsMatchScreen(auth: auth, contacts: widget.contacts, onChat: _chatWith, found: _fromContacts));
                      if (mounted) setState(() => _fromContacts = const []);
                    },
                  ),
              ];
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  SizedBox(height: pad.top),
                  // As main's Chats: "Chats" large with whose they are under
                  // it; the full search, ⋯ for the rest, + (New chat) as the
                  // main round button.
                  ChatsHead(
                    name: (auth.me?.user?.name?.trim().isNotEmpty ?? false) ? auth.me!.user!.name!.trim() : 'You',
                    onSearch: _searchAll,
                    searchLabel: 'Search chats with people',
                    onMenu: (_) => _more(businesses),
                    menuLabel: 'More',
                    onPrimary: _newChat,
                    primaryLabel: 'New chat',
                  ),
                  ChatsSearch(controller: _q, label: 'Search chats'),
                  Expanded(
                    child: RefreshIndicator(
                      color: t.brand,
                      onRefresh: () async {
                        await auth.refreshMe();
                        await _load();
                      },
                      child: ListView(
                        physics: const AlwaysScrollableScrollPhysics(),
                        padding: EdgeInsets.only(bottom: 24 + pad.bottom),
                        children: [
                          // All, Unread, Businesses, Archived: as main's Chats.
                          if (chats != null && (chats.isNotEmpty || archived.isNotEmpty))
                            TkChips<_Show>(
                              label: 'Show',
                              padding: chatChipsPadding,
                              chips: [
                                (_Show.all, 'All'),
                                (_Show.unread, _chats.unread > 0 ? 'Unread ${_chats.unread}' : 'Unread'),
                                (_Show.businesses, 'Businesses'),
                                (_Show.archived, archived.isNotEmpty ? 'Archived ${archived.length}${_chats.moreArchived ? '+' : ''}' : 'Archived'),
                              ],
                              on: _show,
                              onPick: (v) => setState(() => _show = v),
                            ),
                          if (!typed && _invitations.isNotEmpty)
                            Padding(
                              padding: const EdgeInsets.fromLTRB(16, 0, 16, 10),
                              child: TkSection(
                                title: 'Invitations',
                                count: _invitations.length,
                                inset: 82,
                                children: [for (final inv in _invitations) _InvitationRow(inv: inv, busy: _busy, onJoin: () => _join(inv), onDecline: () => _decline(inv))],
                              ),
                            ),
                          for (final notice in [
                            if (_error != null) TkErrorBox(_error!),
                            if ((_standing?.unseen ?? 0) > 0) StandingNotice(standing: _standing!, onOpen: _openStanding),
                            // In a business with no way to sign in on a new
                            // phone: added in the business (You cannot add
                            // one), so its button switches.
                            if (needsSignInWay(auth)) SignInWayCallout(auth: auth, onAdd: () => unawaited(showSwitcher(context, auth))),
                            if (auth.me?.secondProof?.required == true)
                              Semantics(
                                liveRegion: true,
                                child: TkCallout(
                                  leading: TkSquare('b-lock', color: TkLook.of(context).orange),
                                  title: 'Your businesses are locked',
                                  sub: 'You signed in on a new device, so your businesses are locked until you prove it\'s you.',
                                  subLines: 3,
                                  color: TkLook.of(context).orange,
                                  under: true,
                                  button: 'Prove it\'s you',
                                  onPressed: _prove,
                                ),
                              ),
                            if (_chats.error != null && chats == null) TkErrorBox(_chats.error!),
                          ])
                            Padding(padding: const EdgeInsets.fromLTRB(16, 14, 16, 8), child: notice),
                          // The Taskiem chat on You (personal-money.md §7),
                          // pinned at the top as the business's list draws
                          // its own: the person's own money, saved things and
                          // reminders.
                          if (taskiem)
                            Padding(
                              padding: list,
                              child: ChatRowsCard(
                                children: [
                                  ChatRow(
                                    key: const ValueKey('row taskiem'),
                                    accent: true,
                                    pinned: true,
                                    title: 'Taskiem',
                                    preview: Text('Send money, airtime, your saved things', maxLines: 1, overflow: TextOverflow.ellipsis, softWrap: false, style: tkText(size: 15, color: t.muted)),
                                    onTap: () => tkPush<void>(context, YouTaskiemScreen(auth: auth, prefs: widget.prefs, now: widget.now)),
                                  ),
                                ],
                              ),
                            ),
                          if (!typed && chats != null && chats.isEmpty && archived.isEmpty && requests == 0 && _fromContacts.isEmpty)
                            const Padding(
                              padding: side,
                              child: TkEmpty(title: 'No chats yet', line: 'Chats with businesses and people will show here. Start one with New chat.'),
                            ),
                          if (top.isNotEmpty || rows.isNotEmpty)
                            Padding(padding: list, child: ChatRowsCard(children: [...top, ...rows])),
                          // Nothing in the list has those words: the full
                          // search looks through people, groups and messages.
                          if (typed && chats != null && shown.isEmpty) ...[
                            Padding(padding: const EdgeInsets.fromLTRB(20, 14, 16, 4), child: Text('No chat matches “$query”.', style: tkHint(t))),
                            Padding(
                              padding: list,
                              child: ChatRowsCard(
                                children: [ChatIconRow(title: 'Search for “$query”', sub: 'People, groups and messages', icon: 'b-search', onTap: () => _searchAll(query))],
                              ),
                            ),
                          ],
                          if (!typed && chats != null && !all && shown.isEmpty)
                            Padding(
                              padding: side,
                              child: switch (_show) {
                                _Show.unread => const TkEmpty(title: 'Nothing unread', line: 'Chats with new messages show here.'),
                                _Show.businesses => const TkEmpty(title: 'No chats with businesses', line: 'Chats with businesses show here.'),
                                _ => const TkEmpty(title: 'No archived chats', line: 'Chats you archive show here.'),
                              },
                            ),
                          // The next page as the list is scrolled to its end.
                          if (chats != null && _show != _Show.unread && (_show == _Show.archived ? _chats.moreArchived : _chats.more))
                            Padding(
                              padding: side,
                              child: TkLoadMore(label: 'Show more chats', onMore: () => _chats.loadMore(archivedOnes: _show == _Show.archived)),
                            ),
                          // The web's Your businesses: the switcher's rows,
                          // on You; then Start something, as a row beside
                          // them.
                          if (!typed && businesses.isNotEmpty)
                            Padding(
                              padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
                              child: TkSection(
                                title: 'Your businesses',
                                children: [
                                  for (final b in businesses)
                                    TkListRow(
                                      title: b.name,
                                      sub: businessLine(b),
                                      letters: b.name,
                                      // A picture for each: workflows and a
                                      // locked one their own icon.
                                      face: b.kind == 'workflows' || b.locked ? Center(child: TkIcon(b.locked ? 'b-lock' : 'b-bolt', size: 26, stroke: 1.7, duo: true, color: TkLook.of(context).icon)) : null,
                                      semanticsLabel: '${b.name}, ${b.kind == 'workflows' ? 'workflows' : 'business'}${b.locked ? ', ${lockWords(b.lock)}' : ''}',
                                      onTap: () => showSwitcher(context, auth, open: b),
                                    ),
                                  _start(context, auth, face: true),
                                ],
                              ),
                            ),
                          if (!typed && businesses.isEmpty)
                            Padding(
                              padding: list,
                              child: ChatRowsCard(children: [_start(context, auth)]),
                            ),
                        ],
                      ),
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
}

class _InvitationRow extends StatelessWidget {
  const _InvitationRow({required this.inv, required this.busy, required this.onJoin, required this.onDecline});
  final Invitation inv;
  final bool busy;
  final VoidCallback onJoin;
  final VoidCallback onDecline;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final roles = inv.roles.isEmpty ? '' : ' as ${inv.roles.join(', ')}';
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 12, 4, 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TkFace(tkInitials(inv.tenant), size: 54, colors: tkFaceFor(inv.tenant)),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(inv.tenant, style: tkText(size: 17, weight: 500, lineHeight: 1.3, color: t.text)),
                Text('Invited you$roles', style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                const SizedBox(height: 11),
                Wrap(
                  spacing: 18,
                  runSpacing: 8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    TkSmallButton(label: 'Join', primary: true, onPressed: busy ? null : onJoin),
                    TkInWords(label: 'Decline', size: 15, onTap: busy ? null : onDecline),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Settings on **You** (§7): who the person is (their photo, only theirs),
/// their phone with Change number, saved addresses, notifications, privacy,
/// signing out and deleting the account.
class YouSettingsScreen extends StatelessWidget {
  const YouSettingsScreen({super.key, required this.auth, this.notify, this.onOpenChat, this.onOpenPerson, this.onOpenGroup, this.contacts = const DevicePhoneContacts(), this.onContactsChecked, this.pickers = const Pickers(), this.now = DateTime.now, this.prefs});
  final Auth auth;

  /// What this phone keeps (the daily contacts re-check's day).
  final Prefs? prefs;

  /// Opens a chat with a person (Your contacts' Chat); else it is pushed.
  final OpenPeopleChat? onOpenPerson;

  /// For Find people, from Your contacts: opens a group, the phone's own
  /// contacts, and told once they were checked (as New chat's).
  final OpenGroup? onOpenGroup;
  final PhoneContacts contacts;
  final VoidCallback? onContactsChecked;

  /// Notifications on this phone, for You.
  final PhoneNotifications? notify;

  /// Opens a chat (Privacy's Ask to erase); else the chat is pushed here.
  final OpenMyChat? onOpenChat;
  final Pickers pickers;
  final DateTime Function() now;

  Future<void> _openChat(BuildContext context, String id, {String? notice, String draft = '', String? tool}) =>
      tkPush<void>(context, MyChatScreen(data: MyChatData(auth, id, notice: notice, prefs: prefs, now: now), draft: draft, notify: notify, tool: tool));

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  /// Opens a chat with a person: as You does, else over this page.
  OpenPeopleChat _person(BuildContext context) =>
      onOpenPerson ?? (id, {started}) => tkPush<void>(context, PeopleChatScreen(data: PeopleChatData(auth, id, now: now, started: started), notify: notify));

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    return ListenableBuilder(
      listenable: auth,
      builder: (context, _) {
        final user = auth.me?.user;
        final phone = user?.phone as String?;
        final email = user?.emailPlaceholder == true ? null : user?.email;
        final look = TkLook.of(context);
        return TkScreen(
          title: 'Settings',
          children: [
            // As main's Settings: you at the top (your photo, only yours),
            // then your account's rows.
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 4, 0, 4),
              child: MyPhotoCard(
                auth: auth,
                pickers: pickers,
                name: (user?.name ?? '').trim().isEmpty ? 'You' : user!.name!.trim(),
                lines: [if (phone != null) showPhone(phone), ?email],
                onQr: () => tkPush<void>(context, MyPersonLinkScreen(auth: auth)),
              ),
            ),
            if (needsSignInWay(auth)) SignInWayCallout(auth: auth, onAdd: () => unawaited(showSwitcher(context, auth))),
            TkSection(
              title: 'Your account',
              inset: 56,
              children: [
                TkListRow(
                  title: phone == null ? 'Add a phone' : 'Change number',
                  sub: phone == null ? 'To sign in with a code' : '',
                  icon: 'b-phone',
                  square: look.teal,
                  onTap: () => tkPush<void>(context, ChangeNumberScreen(auth: auth)),
                ),
                TkListRow(
                  title: 'PIN',
                  sub: 'Sends money and approves on WhatsApp',
                  icon: 'b-lock',
                  square: look.violet,
                  onTap: () => tkPush<void>(context, PinScreen(auth: auth, now: now)),
                ),
                // Paying with this phone's fingerprint (you_fingerprint.dart).
                TkListRow(
                  title: 'Fingerprint',
                  sub: 'Sends and withdraws from this phone',
                  icon: 'fingerprint',
                  square: look.lime,
                  onTap: () => tkPush<void>(context, FingerprintScreen(auth: auth, now: now)),
                ),
                // My pay (P4b-2): a staff member's own salary account in
                // Payrolla; those who see payroll find it on Payroll.
                if (auth.me != null && auth.me!.personal != true && !auth.can('payroll.read'))
                  TkListRow(
                    title: 'My pay',
                    sub: 'Your salary account in Payrolla',
                    icon: 'b-cash',
                    square: look.lime,
                    onTap: () => unawaited(openMyPay(context, auth, backLabel: 'Back to You')),
                  ),
              ],
            ),
            // Your own money (personal-money.md §7): where withdrawals go,
            // and a daily limit of your own; PIN and Fingerprint are above.
            TkSection(
              title: 'Your wallet',
              inset: 56,
              children: [
                TkListRow(
                  title: 'Your bank account',
                  sub: 'Withdrawals and friends’ paybacks',
                  icon: 'b-bank',
                  square: look.lime,
                  onTap: () => tkPush<void>(context, PayoutAccountPage(auth: auth)),
                ),
                TkListRow(
                  title: 'Daily limit',
                  sub: 'The most that can leave your wallet in a day',
                  icon: 'b-gauge',
                  square: look.blue,
                  onTap: () => tkPush<void>(context, YouPayLimitPage(auth: auth)),
                ),
              ],
            ),
            // Saved addresses (§13): kept on your side, offered when ordering.
            TkSection(
              title: 'Ordering',
              inset: 56,
              children: [
                TkListRow(
                  title: 'Saved addresses',
                  icon: 'b-pin',
                  square: TkLook.of(context).orange,
                  onTap: () => tkPush<void>(context, SavedAddressesPage(auth: auth)),
                ),
              ],
            ),
            TkSection(
              title: 'Businesses',
              inset: 56,
              children: [
                TkListRow(
                  title: 'Notifications',
                  icon: 'b-bell',
                  square: look.orange,
                  onTap: () => tkPush<void>(context, YouNotificationsPage(auth: auth, notify: notify)),
                ),
                if (auth.me?.gateOnly != true)
                  TkListRow(
                    title: 'Voice',
                    sub: 'Talking to Taskiem, and its recordings',
                    icon: 'b-mic',
                    square: look.lime,
                    onTap: () => tkPush<void>(context, VoiceSettingsPage(auth: auth)),
                  ),
                TkListRow(
                  title: 'Privacy',
                  icon: 'b-eye',
                  square: look.blue,
                  onTap: () => tkPush<void>(
                    context,
                    YouPrivacyPage(auth: auth, onOpenChat: onOpenChat ?? (id, {notice, draft = '', tool}) => _openChat(context, id, notice: notice, draft: draft, tool: tool), now: now),
                  ),
                ),
              ],
            ),
            // Chats with people (people-chatting §5.4, §8.1, §11).
            TkSection(
              title: 'People',
              inset: 56,
              children: [
                TkListRow(
                  title: 'Privacy with people',
                  icon: 'b-shield',
                  square: look.teal,
                  onTap: () => tkPush<void>(context, PeoplePrivacyPage(auth: auth, prefs: prefs)),
                ),
                TkListRow(
                  title: 'Your contacts',
                  icon: 'b-people',
                  square: look.blue,
                  onTap: () => tkPush<void>(
                    context,
                    PeopleContactsScreen(
                      auth: auth,
                      now: now,
                      onFind: () => tkPush<void>(context, NewPeopleChatScreen(auth: auth, openChat: _person(context), contacts: contacts, onContactsChecked: onContactsChecked, openGroup: onOpenGroup)),
                      onChat: (person) => chatWithPerson(context, auth, _person(context), person: person),
                    ),
                  ),
                ),
                TkListRow(
                  title: 'Your link and QR code',
                  icon: 'b-qr',
                  square: look.violet,
                  onTap: () => tkPush<void>(context, MyPersonLinkScreen(auth: auth)),
                ),
                TkListRow(
                  title: 'Blocked people',
                  icon: 'b-x-ring',
                  square: look.red,
                  onTap: () => tkPush<void>(context, BlockedPeopleScreen(auth: auth, now: now)),
                ),
                TkListRow(
                  title: 'Your standing',
                  icon: 'b-alert',
                  square: look.orange,
                  onTap: () => tkPush<void>(context, YourStandingScreen(auth: auth, now: now)),
                ),
                TkListRow(
                  title: 'Saved things',
                  sub: 'Accounts, people, places, like @mum',
                  icon: 'b-bookmark',
                  square: look.teal,
                  onTap: () => tkPush<void>(context, SavedAccountsPage(auth: auth, mine: true)),
                ),
                TkListRow(
                  title: 'Your apps',
                  sub: 'Companies you use from Taskiem',
                  icon: 'b-store',
                  square: look.violet,
                  onTap: () => tkPush<void>(context, AppsPage(auth: auth, now: now)),
                ),
                TkListRow(
                  title: 'Repeated payments',
                  sub: 'What you agreed to pay again and again',
                  icon: 'b-calendar',
                  square: look.blue,
                  onTap: () => tkPush<void>(context, AgreementsPage(auth: auth, now: now)),
                ),
              ],
            ),
            // Your apps on WhatsApp and Telegram (business-apps.md §6.7).
            YouChatsSection(auth: auth),
            // As main's Settings: signing out a red row.
            TkSection(
              inset: 56,
              children: [
                TkListRow(title: 'Help', sub: 'Ask a person at Taskiem', icon: 'b-chat', square: look.teal, onTap: () => tkPush<void>(context, HelpScreen(auth: auth, now: now))),
                TkListRow(title: 'Get a copy of your data', icon: 'b-file', square: look.blue, onTap: () => tkPush<void>(context, DataCopyScreen(auth: auth))),
                TkListRow(title: 'Secure your account', sub: 'If someone else signed in', icon: 'b-lock', square: look.orange, onTap: () => tkPush<void>(context, SecureAccountScreen(auth: auth))),
                TkListRow(title: 'Sign out', icon: 'b-out', square: look.red, danger: true, chevron: false, onTap: () => signOutAsking(context, auth)),
                TkListRow(title: 'Delete your account', icon: 'b-x-ring', square: look.red, danger: true, chevron: false, onTap: () => tkPush<void>(context, DeleteAccountScreen(auth: auth))),
              ],
            ),
          ],
        );
      },
    );
  }
}

/// Settings > Phone > Change number (§5.5), as the web's (ChangeNumber.tsx):
/// the new number and a code to it; where the server says this phone must
/// also prove it is the person's, it asks first whether they still have the
/// old number: **Yes** sends it a code too, **No** proves it another way.
class ChangeNumberScreen extends StatefulWidget {
  const ChangeNumberScreen({super.key, required this.auth});
  final Auth auth;

  @override
  State<ChangeNumberScreen> createState() => _ChangeNumberScreenState();
}

enum _Step { number, old, code }

class _ChangeNumberScreenState extends State<ChangeNumberScreen> {
  final _phone = TextEditingController();
  final _code = TextEditingController();
  final _old = TextEditingController();
  _Step _step = _Step.number;
  String _e164 = '';
  PhoneChangeStartResponse? _sent;
  bool _needsOld = false;
  bool _busy = false;
  bool _done = false;
  String? _error;
  String? _note;
  int _left = 0;
  Timer? _tick;

  @override
  void dispose() {
    _tick?.cancel();
    _phone.dispose();
    _code.dispose();
    _old.dispose();
    super.dispose();
  }

  void _wait() {
    _tick?.cancel();
    _left = resendAfter;
    _tick = Timer.periodic(const Duration(seconds: 1), (t) {
      if (!mounted) return t.cancel();
      setState(() => _left--);
      if (_left <= 0) t.cancel();
    });
  }

  Future<void> _run(Future<void> Function() f) async {
    if (_busy || _done) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await f();
    } on ApiError catch (e) {
      _error = codeProblem(e);
    } on Object catch (e) {
      _error = _say(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<PhoneChangeStartResponse> _start(String phone, {bool confirmOld = false, bool sms = false}) async {
    final r = await widget.auth.api.phoneChangeStart(body: PhoneChangeStartRequest(phone: phone, confirmOld: confirmOld ? true : null, via: sms ? 'sms' : null));
    _sent = r;
    _code.clear();
    _old.clear();
    _wait();
    return r;
  }

  void _send() {
    final phone = toE164(_phone.text);
    if (phone == null) return setState(() => _error = notAPhone);
    _note = null;
    _run(() async {
      final r = await _start(phone);
      _e164 = phone;
      _needsOld = r.needsOldCode;
      _step = r.needsOldCode ? _Step.old : _Step.code;
    });
  }

  /// Yes, the old number: a code to it too.
  void _yes() => _run(() async {
        await _start(_e164, confirmOld: true);
        _step = _Step.code;
      });

  /// No: another proof (a passkey, the email's link, the password); then
  /// only the new number's code.
  Future<void> _no() => showSecondProof(
        context,
        widget.auth,
        ways: ProofWays.ofMe(widget.auth.me),
        onProved: () async {
          await widget.auth.refreshMe();
          if (mounted) {
            setState(() {
              _needsOld = false;
              _step = _Step.code;
            });
          }
        },
      );

  void _verify() {
    if (_code.text.length != 6 || (_needsOld && _old.text.length != 6)) return;
    _run(() async {
      try {
        final r = await widget.auth.api.phoneChangeVerify(
          body: PhoneChangeVerifyRequest(code: _code.text, oldCode: _needsOld ? _old.text : null, phone: _e164),
        );
        _done = true;
        await widget.auth.refreshMe();
        if (!mounted) return;
        showTkToast(context, 'Your number is now ${showPhone(r.phone)}');
        unawaited(Navigator.of(context).maybePop());
      } on ApiError catch (e) {
        // Run out: a new code, from the number.
        if (!e.has('ticket_expired')) rethrow;
        _note = codeExpired;
        _step = _Step.number;
        _sent = null;
      }
    });
  }

  static const _keeps = 'Your account keeps everything: your chats, orders and businesses.';

  /// Where a code went, over its boxes.
  static String _sentLabel(String? via, String which, String phone) => switch (via) {
        'sms' => 'Sent by SMS to $which, $phone',
        'telegram' => 'Sent on Telegram to $which, $phone',
        'taskiem_chat' || 'test' => 'The code for $which, $phone',
        _ => 'Sent on WhatsApp to $which, $phone',
      };

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final sent = _sent;
    final old = widget.auth.me?.user?.phone as String?;
    final soft = tkText(size: 15, lineHeight: 1.45, color: t.muted);
    final two = _needsOld && old != null;
    final List<Widget> body = switch (_step) {
      _Step.number => [
          if (_note != null) Semantics(liveRegion: true, child: tkOnLine(Text(_note!, style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: t.text)))),
          TkPageSays(old == null ? 'What is your phone number?' : 'What is your new number?'),
          TkFormGroup(
            children: [
              TkKitField(
                label: old == null ? 'Phone number' : 'New phone number',
                hint: 'A Nigerian number can start with 0. For another country, start with + and its code.',
                error: _error,
                child: TkTextBox(key: const ValueKey('new-phone'), controller: _phone, phone: true),
              ),
              Text('We send it a code. $_keeps', style: soft),
              TkCta(label: _busy ? 'Sending…' : 'Go on', semantics: 'Go on: send a code to it', onTap: _busy ? null : _send),
            ],
          ),
        ],
      _Step.old => [
          TkPageSays('Do you still have ${old == null ? 'your old number' : keepPhonesWhole(showPhone(old))}?', line: 'To keep your account safe, we also check it’s you.'),
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'Yes, send it a code', sub: 'A code goes to both numbers', icon: 'b-check-ring', trailing: const TkGoes(), onTap: _busy ? null : _yes),
              TkListRow(title: 'No, prove it another way', sub: 'A passkey, an email link or your password', icon: 'b-shield', trailing: const TkGoes(), onTap: _busy ? null : _no),
            ],
          ),
          if (_error != null) TkErrorBox(_error!),
          TkMiddleWords('Back', semantics: 'Back to the number', onTap: _busy ? null : () => setState(() => (_step = _Step.number, _error = null))),
        ],
      _Step.code => [
          // Heard as it comes: where the code went (seen in the box's label).
          Semantics(
            liveRegion: true,
            container: true,
            label: sent == null || testModeVia(sent.sentVia) ? null : sentWords(sent.sentVia, _e164),
            child: TkPageSays(two ? 'Two codes to type' : 'Type the code'),
          ),
          // The codes in the person's Taskiem chat, or the test server's.
          if (testModeVia(sent?.sentVia))
            Semantics(
              liveRegion: true,
              child: tkOnLine(Text(keepPhonesWhole('${sentWords(sent?.sentVia ?? 'whatsapp', _e164)}${two && sent?.oldSentVia == 'taskiem_chat' ? ' The code for your old number is there too.' : ''}'), style: soft)),
            ),
          if (sent?.testCode case final code?)
            TestCodeCallout(code: code, which: _needsOld ? 'for your new number' : null, onFill: _busy ? null : () => setState(() => _code.text = code)),
          if (sent?.oldTestCode case final oldCode? when _needsOld)
            TestCodeCallout(code: oldCode, which: 'for your old number', onFill: _busy ? null : () => setState(() => _old.text = oldCode)),
          TkFormGroup(
            children: [
              TkKitField(
                label: keepPhonesWhole(_sentLabel(sent?.sentVia, old == null ? 'your number' : 'your new number', showPhone(_e164))),
                field: false,
                child: CodeBoxes(key: const ValueKey('new-code'), controller: _code, lined: true),
              ),
              if (_needsOld)
                TkKitField(
                  label: keepPhonesWhole(_sentLabel(sent?.oldSentVia ?? sent?.sentVia, 'your old number', old == null ? '' : showPhone(old))),
                  field: false,
                  child: CodeBoxes(key: const ValueKey('old-code'), controller: _old, lined: true),
                ),
              if (_error != null) TkErrorBox(_error!),
              TkCta(label: _busy || _done ? 'Checking…' : 'Confirm the new number', onTap: _busy || _done ? null : _verify),
            ],
          ),
          Column(
            children: [
              if (_left > 0)
                Padding(padding: const EdgeInsets.symmetric(vertical: 6), child: Text('You can ask for ${two ? 'new codes' : 'a new code'} in ${countdown(_left)}', textAlign: TextAlign.center, style: tkText(size: 15, weight: 550, lineHeight: 1.4, color: t.muted)))
              else
                TkMiddleWords(two ? 'Send new codes' : 'Send a new code', onTap: _busy ? null : () => _run(() => _start(_e164, confirmOld: _needsOld))),
              if (sent?.sentVia != 'sms' && !testModeVia(sent?.sentVia))
                TkMiddleWords('Send by SMS instead', onTap: _busy ? null : () => _run(() => _start(_e164, confirmOld: _needsOld, sms: true))),
            ],
          ),
        ],
    };
    return TkPageScreen(
      title: old == null ? 'Add your phone' : 'Change number',
      backLabel: 'Back to Settings',
      description: _keeps,
      children: [
        TkStepBars(at: _step == _Step.number ? 1 : (old == null || _step == _Step.old ? 2 : 3), of: old == null ? 2 : 3),
        ...body,
      ],
    );
  }
}

enum _Show { all, unread, businesses, archived }
