// You's pages opened from a link (docs/spec/taskiem-for-everyone.md §7;
// the server's appPaths: /you, /you/chats/*, /you/orders[/*],
// /you/discover[/*]): on You, its tab and the screen over it; in a
// business's session (a business session is its person too), the screen
// pushed over the business's home.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/route.dart';
import '../chat/biz_app_repeat.dart' show AgreementPage, AgreementsPage;
import '../chat/biz_apps_page.dart' show AppPage, AppsPage;
import '../chat/discover.dart' show DiscoverProfileScreen, DiscoverTab;
import '../chat/group_chat.dart' show GroupChatData, GroupChatScreen;
import '../chat/groups.dart' show OpenGroup;
import '../chat/help.dart' show HelpCaseScreen, HelpScreen;
import '../chat/my_chat.dart';
import '../chat/people_chat.dart' show PeopleChatData, PeopleChatScreen;
import '../chat/people_find.dart' show OpenPeopleChat, PeopleRequestsScreen;
import '../chat/payments_page.dart' show openPayment;
import '../chat/people_standing.dart' show YourStandingScreen;
import '../chat/your_orders.dart' show YourOrderPage, YourOrdersTab, aboutOrderDraft;
import '../kit/mobile.dart' show tkPush;
import '../chat/you_taskiem.dart' show YouTaskiemScreen;
import '../chat/you_wallet.dart' show YouWalletPage;
import 'secure_account.dart' show SecureAccountScreen;

/// You's tabs, in their order.
const youTabChats = 0, youTabWallet = 1, youTabOrders = 2, youTabDiscover = 3;

/// Opens [r]: [showTab] brings one of You's tabs to the front (null in a
/// business's session: Orders and Discover are pushed instead); [open]
/// opens a chat with a business by its id, [openPerson] one with a person
/// (pushed here when not given).
Future<void> openYouPage(
  BuildContext context,
  Auth auth,
  YouRoute r, {
  required OpenMyChat open,
  OpenPeopleChat? openPerson,
  OpenGroup? openGroup,
  void Function(int tab)? showTab,
  DateTime Function() now = DateTime.now,
}) async {
  final person = openPerson ?? (id, {started}) => tkPush<void>(context, PeopleChatScreen(data: PeopleChatData(auth, id, now: now, started: started), openBusiness: open));
  final group = openGroup ?? (id, {focus}) => tkPush<void>(context, GroupChatScreen(data: GroupChatData(auth, id, now: now, focus: focus), openBusiness: open, openPerson: person));
  switch (r.page) {
    case YouPage.group:
      showTab?.call(youTabChats);
      await group(r.id);
    case YouPage.groupInvites:
      // Requests holds the invites to groups.
      showTab?.call(youTabChats);
      await tkPush<void>(context, PeopleRequestsScreen(auth: auth, openChat: person, openGroup: group, now: now));
    case YouPage.person:
      showTab?.call(youTabChats);
      await person(r.id);
    case YouPage.requests:
      showTab?.call(youTabChats);
      await tkPush<void>(context, PeopleRequestsScreen(auth: auth, openChat: person, openGroup: group, now: now));
    case YouPage.request:
      // Requests, and the request over it: answered, Requests is there.
      showTab?.call(youTabChats);
      unawaited(tkPush<void>(context, PeopleRequestsScreen(auth: auth, openChat: person, openGroup: group, now: now)));
      await person(r.id);
    case YouPage.standing:
      showTab?.call(youTabChats);
      await tkPush<void>(context, YourStandingScreen(auth: auth, now: now));
    case YouPage.help:
      showTab?.call(youTabChats);
      final question = int.tryParse(r.id);
      await tkPush<void>(context, question == null ? HelpScreen(auth: auth, now: now) : HelpCaseScreen(auth: auth, id: question, now: now));
    case YouPage.taskiem:
      showTab?.call(youTabChats);
      await tkPush<void>(context, YouTaskiemScreen(auth: auth, now: now));
    case YouPage.apps:
      showTab?.call(youTabChats);
      await tkPush<void>(context, AppsPage(auth: auth.you, now: now, backLabel: 'Back'));
    case YouPage.app:
      showTab?.call(youTabChats);
      await tkPush<void>(context, AppPage(auth: auth.you, handle: r.id, name: '', colour: '', now: now));
    case YouPage.repeats:
      showTab?.call(youTabChats);
      await tkPush<void>(context, AgreementsPage(auth: auth.you, now: now));
    case YouPage.repeat:
      showTab?.call(youTabChats);
      await tkPush<void>(context, AgreementPage(auth: auth.you, id: r.id, name: '', now: now));
    case YouPage.chats:
      showTab?.call(youTabChats);
    case YouPage.chat:
      showTab?.call(youTabChats);
      await open(r.id);
    case YouPage.newChat:
      showTab?.call(youTabChats);
      final order = r.ref.isNotEmpty;
      await chatWithBusiness(context, auth, open, business: r.id, from: order ? 'order' : 'discover', draft: order ? aboutOrderDraft(r.ref) : '', tool: r.tool);
    case YouPage.wallet:
      if (showTab != null) return showTab(youTabWallet);
      await tkPush<void>(context, YouWalletPage(auth: auth, now: now, tab: false));
    case YouPage.payment:
      if (showTab != null) {
        showTab(youTabWallet);
      } else {
        unawaited(tkPush<void>(context, YouWalletPage(auth: auth, now: now, tab: false)));
      }
      await openPayment(context, auth.you, r.id);
    case YouPage.secure:
      showTab?.call(youTabChats);
      await tkPush<void>(context, SecureAccountScreen(auth: auth));
    case YouPage.orders:
      if (showTab != null) return showTab(youTabOrders);
      await tkPush<void>(context, YourOrdersTab(auth: auth, onOpenChat: open, now: now, back: true));
    case YouPage.order:
      showTab?.call(youTabOrders);
      await tkPush<void>(context, YourOrderPage.of(auth: auth, business: r.id, reference: r.ref, onOpenChat: open, now: now));
    case YouPage.discover:
      if (showTab != null) return showTab(youTabDiscover);
      await tkPush<void>(context, DiscoverTab(auth: auth, onOpenChat: open, back: true));
    case YouPage.business:
      showTab?.call(youTabDiscover);
      await tkPush<void>(context, DiscoverProfileScreen(auth: auth, business: r.id, onOpenChat: open));
  }
}
