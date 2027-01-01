// The pages behind You's Settings and You's Chats in the open look (docs/
// spec/mobile-app-look.md): each as drawn, nothing it showed before left
// out, in the states that are not a tap away elsewhere.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/material.dart' show TextField;
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;

import 'package:taskiem/app/applinks.dart' show appPageOf;
import 'package:taskiem/app/config.dart' show taskiemUrl;
import 'package:taskiem/app/route.dart';
import 'package:taskiem/chat/group_new.dart' show GroupJoinScreen;
import 'package:taskiem/chat/help.dart';
import 'package:taskiem/chat/people_contacts.dart';
import 'package:taskiem/chat/people_find.dart';
import 'package:taskiem/chat/people_settings.dart';
import 'package:taskiem/chat/people_standing.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you_account.dart';
import 'package:taskiem/screens/you_links.dart' show openYouPage;
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'people_test.dart' show Api, FakeContacts, answer, at, card, drain, peopleChat, phone, press, settle, typeIn, vectorKey;
import 'support.dart' show holdWords, loadFonts;

Future<void> show(WidgetTester t, Widget page) async {
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: page));
  await settle(t);
}

Map<String, dynamic> privacy() => {
  'find_by_number': 'contacts', 'groups_add': 'contacts', 'find_from_contacts': true, 'message': 'everyone', 'last_seen': 'contacts', 'read_ticks': true, 'photo': 'contacts', 'show_number': false,
};

/// A made-up QR code, large enough to look like one.
Uint8List qrPng() => base64Decode(_qr);

void main() {
  setUpAll(loadFonts);
  holdWords();

  testWidgets('notifications: every kind with its icon and switch', (t) async {
    phone(t, 1300);
    final api = Api();
    api.routes['GET /v1/me/notifications'] = (_) => {'messages': true, 'updates': true, 'offers': false, 'people': true, 'requests': true, 'groups': true, 'money': true, 'balance': false};
    await show(t, YouNotificationsPage(auth: api.auth()));
    for (final w in ['Messages', 'Updates', 'Offers', 'Messages from people', 'Message requests', 'Groups', 'Money coming in', 'Show my balance']) {
      expect(find.text(w), findsOneWidget);
    }
    await looks(t, 'you-notifications');
    // Off until turned on; turning it on says only that.
    api.routes['PUT /v1/me/notifications'] = (r) => {'messages': true, 'updates': true, 'offers': false, 'people': true, 'requests': true, 'groups': true, 'money': true, ...api.body(r)};
    await press(t, find.text('Show my balance'));
    expect(api.body(api.sent('PUT', '/v1/me/notifications').single), {'balance': true});
    await drain(t);
  });

  testWidgets('"Not me" on a new sign-in: everywhere else is signed out, asked first; then what else to change', (t) async {
    phone(t, 900);
    final api = Api();
    api.routes['POST /v1/me/sign-out-others'] = (_) => {'signed_out': 2};
    final auth = api.auth();
    await show(t, Builder(builder: (context) => Center(child: GestureDetector(onTap: () => openYouPage(context, auth, youRouteOf('/you/settings/secure')!, open: (_, {draft = '', notice, tool}) async {}), child: const Text('go')))));
    await press(t, find.text('go'));
    expect(find.text('Change your PIN'), findsOneWidget);
    await looks(t, 'you-secure');
    await press(t, find.text('Sign out everywhere else'));
    expect(api.sent('POST', '/v1/me/sign-out-others'), isEmpty, reason: 'asked first');
    await press(t, find.text('Not now'));
    expect(api.sent('POST', '/v1/me/sign-out-others'), isEmpty);
    await press(t, find.text('Sign out everywhere else'));
    await press(t, find.text('Sign them out'));
    expect(api.sent('POST', '/v1/me/sign-out-others'), hasLength(1));
    expect(find.text('Only this phone is signed in now'), findsOneWidget);
    await drain(t);
  });

  testWidgets('notifications that cannot be read: said, with Try again', (t) async {
    phone(t, 800);
    final api = Api();
    var ok = false;
    api.routes['GET /v1/me/notifications'] = (_) => ok
        ? {'messages': true, 'updates': true, 'offers': false, 'people': true, 'requests': true, 'groups': true, 'money': true, 'balance': false}
        : answer({'error': 'Something went wrong. Try again.'}, 500);
    await show(t, YouNotificationsPage(auth: api.auth()));
    expect(find.text('Couldn’t load your notifications'), findsOneWidget);
    ok = true;
    await press(t, find.text('Try again'));
    expect(find.text('Offers'), findsOneWidget);
    await drain(t);
  });

  testWidgets('privacy with people: what is chosen on each row; its sheet ticked', (t) async {
    phone(t, 1500);
    final api = Api();
    api.routes['GET /v1/me/privacy/people'] = (_) => privacy();
    await show(t, PeoplePrivacyPage(auth: api.auth()));
    await looks(t, 'you-privacy-people');
    await press(t, find.text('New chats'));
    expect(find.text('No one can start a chat with you'), findsOneWidget, reason: 'each choice says what it means');
    await looks(t, 'you-privacy-people-sheet');
    await drain(t);
  });

  testWidgets('blocked people, and none', (t) async {
    phone(t, 800);
    final api = Api();
    var list = [
      {'person_id': 'p1', 'name': 'Chidi Eze', 'chat_id': 'pc7', 'at': '2026-11-16T10:00:00Z'},
      {'person_id': 'p2', 'name': 'Kemi Musa', 'chat_id': 'pc8', 'at': '2026-10-02T10:00:00Z'},
    ];
    api.routes['GET /v1/me/people/blocked'] = (_) => {'people': list};
    await show(t, BlockedPeopleScreen(auth: api.auth(), now: () => at));
    await looks(t, 'you-blocked');
    list = [];
    await show(t, BlockedPeopleScreen(key: const ValueKey('none'), auth: api.auth(), now: () => at));
    expect(find.text('No one blocked'), findsOneWidget);
    await looks(t, 'you-blocked-none');
    await drain(t);
  });

  testWidgets('your standing: a decision in full, its appeal, and good standing', (t) async {
    phone(t, 1000);
    final api = Api();
    var good = false;
    api.routes['GET /v1/me/standing'] = (_) => good
        ? {'state': 'good', 'words': 'Nothing stops you messaging people on Taskiem.', 'until': null, 'unseen': 0, 'appeal_words': '', 'actions': <Object>[]}
        : {
            'state': 'suspended',
            'words': 'You can’t message people until 24 Nov. You can still read your chats.',
            'until': '2026-11-24T10:00:00Z',
            'unseen': 0,
            'appeal_words': 'You can appeal each decision once. A moderator who did not make it reads your appeal.',
            'actions': [
              {
                'id': 'a2', 'action': 'suspend', 'reason': 'Many people reported scam messages from you.', 'at': '2026-11-17T09:00:00Z', 'until': '2026-11-24T10:00:00Z',
                'in_force': true, 'lifted_at': null, 'seen': true, 'words': 'You can’t message people until 24 Nov.', 'can_appeal': true, 'appeal': null,
              },
            ],
          };
    await show(t, YourStandingScreen(auth: api.auth(), now: () => at));
    await press(t, find.text('Suspension'));
    expect(find.text('In force until 24 Nov'), findsOneWidget);
    await looks(t, 'your-standing-decision');
    await press(t, find.text('Appeal').last);
    await typeIn(t, find.byKey(const ValueKey('appeal-text')), 'Those were my own family, asking about the wedding.');
    await looks(t, 'your-standing-appeal');
    await press(t, find.bySemanticsLabel('Close').last);
    good = true;
    await show(t, YourStandingScreen(key: const ValueKey('good'), auth: api.auth(), now: () => at));
    expect(find.text(standingTitle('good')), findsOneWidget);
    expect(find.text('Decisions'), findsNothing);
    await looks(t, 'your-standing-good');
    await drain(t);
  });

  testWidgets('a support answer’s link opens its question; anything odd, Help', (t) async {
    phone(t, 800);
    expect(appPageOf(Uri.parse('$taskiemUrl/you/help/1042')), '/you/help/1042');
    expect((youRouteOf('/you/help')!.page, youRouteOf('/you/help')!.id), (YouPage.help, ''));
    expect((youRouteOf('/you/help/1042')!.page, youRouteOf('/you/help/1042')!.id), (YouPage.help, '1042'));
    expect(youRouteOf('/you/help/x')!.id, '');
    final auth = Api().auth();
    await show(t, Builder(builder: (context) => Center(child: GestureDetector(onTap: () => openYouPage(context, auth, youRouteOf('/you/help/1042')!, open: (id, {notice, draft = '', tool}) async {}), child: const Text('Open')))));
    await press(t, find.text('Open'));
    expect(find.byType(HelpCaseScreen), findsOneWidget);
    await drain(t);
  });

  testWidgets('help: asking a person, what was answered, and writing again', (t) async {
    phone(t, 800);
    final api = Api();
    final asked = <Object?>[];
    var cases = <Map<String, Object?>>[];
    Map<String, Object?> one({String state = 'waiting', bool messages = true, List<Map<String, Object?>> more = const []}) => {
      'id': 1042, 'subject': 'Order T10032 was not sent', 'about': 'orders', 'state': state, 'opened_at': '2026-11-17T08:00:00Z', 'at': '2026-11-17T09:00:00Z',
      'reply_due_at': state == 'open' ? '2026-11-19T11:00:00Z' : null,
      'last': {'mine': state == 'open', 'text': state == 'open' ? 'Order T10032 was not sent' : 'The rider had the wrong address. It goes out today.'},
      if (messages) 'messages': [
        {'id': 'm1', 'at': '2026-11-17T08:00:00Z', 'mine': true, 'text': 'Order T10032 was not sent. The customer paid on Monday.'},
        if (state != 'open') {'id': 'm2', 'at': '2026-11-17T09:00:00Z', 'mine': false, 'text': 'The rider had the wrong address. It goes out today.'},
        ...more,
      ],
    };
    api.routes['GET /v1/me/support'] = (_) => {'cases': cases, 'email': 'help@taskiem.test'};
    var down = true;
    api.routes['POST /v1/me/support'] = (r) {
      asked.add(jsonDecode(r.body));
      if (down) {
        down = false;
        return answer({'error': 'try again'}, 502);
      }
      cases = [one(messages: false), {...one(state: 'open', messages: false), 'id': 1040, 'subject': 'The money for order T10011 has not come to our wallet'}];
      return answer({'id': 1042, 'reply_due_at': '2026-11-18T11:00:00Z'}, 201);
    };
    api.routes['GET /v1/me/support/1042'] = (_) => one();
    var broken = true;
    api.routes['POST /v1/me/support/1042'] = (r) {
      asked.add(jsonDecode(r.body));
      if (broken) {
        broken = false;
        return answer({'error': 'try again'}, 502);
      }
      return one(state: 'open', more: [{'id': 'm3', 'at': '2026-11-17T10:00:00Z', 'mine': true, 'text': 'Thank you'}]);
    };
    await show(t, HelpScreen(auth: api.auth(), now: () => at));
    expect(find.text('Ask a person at Taskiem'), findsOneWidget);
    await looks(t, 'help-none');
    await press(t, find.text('Ask a person'));
    await press(t, find.text('Send'));
    expect(find.text('Choose what it is about.'), findsOneWidget);
    await press(t, find.text('Choose'));
    await press(t, find.text('An order or a delivery'));
    await typeIn(t, find.byKey(const ValueKey('help-text')), 'Order T10032 was not sent');
    await looks(t, 'help-ask');
    await press(t, find.text('Send'));
    await press(t, find.text('Send')); // it did not go: the same question, with the same id
    expect(asked, List.filled(2, {'text': 'Order T10032 was not sent', 'about': 'orders', 'from': 'app', 'client_id': (asked.first as Map)['client_id']}));
    expect((asked.first as Map)['client_id'], hasLength(36));
    expect(find.text('Taskiem support'), findsOneWidget);
    expect(find.text('Question 1042'), findsOneWidget);
    expect(find.text('Answered'), findsOneWidget);
    expect(find.textContaining('Never write a password'), findsOneWidget);
    await looks(t, 'help-question');
    // Nothing written: nothing sent.
    await press(t, find.bySemanticsLabel('Send'));
    expect(asked, hasLength(2));
    await typeIn(t, find.byKey(const ValueKey('help-more')), 'Thank you');
    await press(t, find.bySemanticsLabel('Send'));
    expect(find.widgetWithText(TextField, 'Thank you'), findsOneWidget, reason: 'kept to send again');
    await looks(t, 'help-question-wrong');
    await press(t, find.bySemanticsLabel('Send'));
    expect(asked.sublist(2), List.filled(2, {'text': 'Thank you', 'client_id': (asked.last as Map)['client_id']}));
    expect((asked.last as Map)['client_id'], isNot((asked.first as Map)['client_id']));
    expect(find.text('Thank you'), findsOneWidget);
    expect(find.text('We answer by 19 Nov, 11:00'), findsOneWidget);
    // Their answer comes in by itself while it is open; a miss says nothing.
    api.routes['GET /v1/me/support/1042'] = (_) => answer({'error': 'try again'}, 502);
    await t.pump(const Duration(seconds: 16));
    await settle(t);
    expect(find.text('Thank you'), findsOneWidget);
    expect(find.textContaining('Couldn’t load'), findsNothing);
    api.routes['GET /v1/me/support/1042'] = (_) => one(state: 'closed', more: [
      {'id': 'm3', 'at': '2026-11-17T10:00:00Z', 'mine': true, 'text': 'Thank you'},
      {'id': 'm4', 'at': '2026-11-17T10:05:00Z', 'mine': false, 'text': 'You are welcome.'},
    ]);
    await t.pump(const Duration(seconds: 16));
    await settle(t);
    expect(find.text('You are welcome.'), findsOneWidget);
    expect(find.text('Closed. Write to open it again.'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Back to Help'));
    expect(find.text('Order T10032 was not sent'), findsOneWidget);
    await looks(t, 'help');
    await drain(t);
  });

  testWidgets('a question that could not be read: said, and asked for again', (t) async {
    phone(t, 844);
    final api = Api();
    api.routes['GET /v1/me/support/1042'] = (_) => answer({'error': 'try again'}, 502);
    await show(t, HelpCaseScreen(auth: api.auth(), id: 1042, now: () => at));
    expect(find.text('Couldn’t load your question'), findsOneWidget);
    expect(find.bySemanticsLabel('Send'), findsNothing);
    await looks(t, 'help-question-none');
    await drain(t);
  });

  testWidgets('your contacts: when each was last here; one contact’s sheet; Find people reads them again', (t) async {
    phone(t, 900);
    final api = Api();
    var list = [
      {...card(name: 'Ada Obi', contactName: 'Ada from church'), 'source': 'number', 'added_at': '2026-11-17T10:00:00Z'},
      {...card(id: 'p2', name: 'Bola', online: true), 'source': 'number', 'added_at': '2026-11-17T10:00:00Z'},
      {...card(id: 'p3', name: 'Dayo Ade', contactName: 'Uncle Dayo', lastSeen: null), 'source': 'link', 'added_at': '2026-11-17T10:00:00Z'},
    ];
    api.routes['GET /v1/me/contacts'] = (_) => {'contacts': list};
    var found = 0;
    await show(t, PeopleContactsScreen(auth: api.auth(), now: () => at, onChat: (_) async {}, onFind: () async => found++));
    await looks(t, 'your-contacts');
    await press(t, find.text('Ada from church'));
    expect(find.textContaining('Ada Obi · last seen'), findsOneWidget);
    expect(find.text('Your chat with them stays'), findsOneWidget);
    await looks(t, 'your-contacts-one');
    await press(t, find.text('Rename'));
    expect(find.text('Only you see it'), findsOneWidget);
    await looks(t, 'your-contacts-name');
    await press(t, find.text('Cancel'));
    list = [];
    await press(t, find.bySemanticsLabel('Find people'));
    expect(found, 1);
    expect(find.text('No contacts yet'), findsOneWidget, reason: 'read again after');
    await looks(t, 'your-contacts-none');
    await press(t, find.text('Find people'));
    expect(found, 2);
    await drain(t);
  });

  testWidgets('your link: the code on the green; and when it cannot be made', (t) async {
    phone(t, 900);
    final api = Api();
    var ok = true;
    api.routes['GET /v1/me/link'] = (_) => ok
        ? {'code': 'tolu7k2q', 'url': 'https://taskiem.app/p/tolu7k2q', 'created_at': '2026-11-17T10:00:00Z', 'words': '', 'qr': '/v1/me/link/qr'}
        : answer({'error': 'no'}, 503);
    api.routes['GET /v1/me/link/qr'] = (_) => http.Response.bytes(qrPng(), 200, headers: {'content-type': 'image/png'});
    await show(t, MyPersonLinkScreen(auth: api.auth()));
    expect(find.text('taskiem.app/p/tolu7k2q'), findsOneWidget);
    expect(find.text('People who open your link or scan your QR code can chat with you, without your number.'), findsOneWidget);
    await looks(t, 'your-link');
    ok = false;
    await show(t, MyPersonLinkScreen(key: const ValueKey('no'), auth: api.auth()));
    expect(find.text('Links can’t be made right now. Try again later.'), findsOneWidget);
    ok = true;
    await press(t, find.text('Try again'));
    expect(find.text('taskiem.app/p/tolu7k2q'), findsOneWidget);
    expect(find.text('Couldn’t load your link'), findsNothing);
    await drain(t);
  });

  testWidgets('delete your account: what happens and the ways; by password; an owner told first', (t) async {
    phone(t, 900);
    final api = Api();
    api.routes['POST /v1/me/delete/start'] = (_) => answer({'owns_business': true, 'businesses': ['Mama’s Kitchen'], 'error': 'You own a business on Taskiem.'}, 409);
    await show(t, DeleteAccountScreen(auth: api.auth()));
    await looks(t, 'you-delete-ways');
    await press(t, find.text('Use my password'));
    await looks(t, 'you-delete-password');
    await press(t, find.text('Another way'));
    await press(t, find.textContaining('Send a code to'));
    expect(find.text('Not yet'), findsOneWidget);
    expect(find.text('Confirm it is you'), findsNothing);
    await looks(t, 'you-delete-not-yet');
    await drain(t);
  });

  testWidgets('New chat: found under the number, not on Taskiem, your own; a wrong link said in its sheet', (t) async {
    phone(t, 1100);
    final api = Api();
    api.routes['POST /v1/people/lookup'] = (r) => switch (api.body(r)['phone']) {
      '+2348031234567' => {'found': true, 'person': card(inContacts: false), 'add_token': 'tok'},
      '+2348031230000' => {'found': true, 'self': true, 'person': card(name: 'Tolu Ade')},
      _ => {'found': false, 'invite': {'words': 'Chat with me on Taskiem: https://taskiem.app/p/k7m2', 'link': 'https://taskiem.app/p/k7m2'}},
    };
    api.routes['GET /v1/people/links/old4kkkk'] = (_) => answer({'error': 'gone'}, 410);
    await show(t, NewPeopleChatScreen(auth: api.auth(), now: () => at.add(const Duration(days: 14)), openChat: (id, {started}) async {}, openGroup: (id, {focus}) async {}, contacts: FakeContacts(const [])));
    for (final w in ['New group', 'From your contacts', 'Your contacts', 'Open their link', 'Scan their QR code', 'Your link and QR code']) {
      expect(find.text(w), findsOneWidget);
    }
    final number = find.byKey(const ValueKey('find-phone'));
    await typeIn(t, number, '0803 12');
    await press(t, find.text('Find'));
    await looks(t, 'new-chat');
    await typeIn(t, number, '0803 123 4567');
    await press(t, find.text('Find'));
    await looks(t, 'new-chat-found');
    await typeIn(t, number, '0803 123 0000');
    await press(t, find.text('Find'));
    expect(find.text('That’s you'), findsOneWidget);
    expect(find.text('Chat'), findsNothing);
    await looks(t, 'new-chat-you');
    await typeIn(t, number, '0809 000 0000');
    await press(t, find.text('Find'));
    await looks(t, 'new-chat-invite');
    await press(t, find.text('Open their link'));
    await typeIn(t, find.byKey(const ValueKey('find-link')), 'old4kkkk');
    await press(t, find.text('Open the link'));
    expect(find.text('This link no longer works. Ask them for their new link.'), findsOneWidget);
    await looks(t, 'new-chat-link');
    await drain(t);
  });

  testWidgets('Open their link put away while it looks: nothing opens after', (t) async {
    phone(t, 844);
    final api = Api();
    final held = Completer<Object>();
    api.routes['GET /v1/people/links/k7m2q9x4pz'] = (_) => held.future;
    await show(t, NewPeopleChatScreen(auth: api.auth(), now: () => at.add(const Duration(days: 14)), openChat: (id, {started}) async {}, contacts: FakeContacts(const [])));
    await press(t, find.text('Open their link'));
    await typeIn(t, find.byKey(const ValueKey('find-link')), 'k7m2q9x4pz');
    await press(t, find.text('Open the link'));
    expect(find.text('Opening…'), findsOneWidget);
    await press(t, find.text('Cancel'));
    held.complete({'found': true, 'person': card(inContacts: false), 'add_token': 'tok'});
    await settle(t);
    expect(find.text('Chat on Taskiem'), findsNothing);
    expect(find.text('New chat'), findsOneWidget);
    await drain(t);
  });

  testWidgets('their link, a group’s link: waiting, and full', (t) async {
    phone(t, 844);
    final api = Api();
    api.routes['GET /v1/people/links/k7m2q9x4pz'] = (_) => {'found': true, 'person': card(inContacts: false), 'add_token': 'tok'};
    api.routes['GET /v1/people/links/minee'] = (_) => {'found': true, 'self': true, 'person': card(name: 'Tolu Ade')};
    var full = false;
    api.routes['GET /v1/group-links/k7m2'] = (_) => {'code': 'k7m2', 'link': 'https://taskiem.app/g/k7m2', 'name': 'Lekki Family', 'photo': null, 'members': 14, 'full': full};
    api.routes['POST /v1/me/group-links/k7m2/join'] = (_) => {'state': 'waiting'};
    await show(t, PersonLinkScreen(auth: api.auth(), now: () => at.add(const Duration(days: 14)), code: 'k7m2q9x4pz', openChat: (id, {started}) async {}));
    await looks(t, 'their-link');
    await show(t, PersonLinkScreen(key: const ValueKey('mine'), auth: api.auth(), code: 'minee', openChat: (id, {started}) async {}));
    expect(find.text('This is your own link. Share it so people can chat with you.'), findsOneWidget);
    expect(find.text('Chat'), findsNothing);
    await show(t, GroupJoinScreen(auth: api.auth(), code: 'k7m2', openGroup: (id, {focus}) async {}));
    await looks(t, 'group-join');
    await press(t, find.text('Join the group'));
    await looks(t, 'group-join-waiting');
    full = true;
    await show(t, GroupJoinScreen(key: const ValueKey('full'), auth: api.auth(), code: 'k7m2', openGroup: (id, {focus}) async {}));
    expect(find.text('This group is full'), findsOneWidget);
    expect(find.text('Join the group'), findsNothing);
    await drain(t);
  });

  testWidgets('from your contacts: every word of the ask; who was found; not allowed', (t) async {
    phone(t, 1200);
    final api = Api();
    api.routes['GET /v1/me/contacts/key'] = (_) => {'key_id': 'k1', 'key': vectorKey, 'expires_at': '2026-11-20T00:00:00Z', 'hash': 'sha256', 'max_batch': 500, 'max_per_day': 2, 'words': ''};
    String hash(String e) => contactHash(base64.decode(vectorKey), e);
    api.routes['POST /v1/me/contacts/match'] = (_) => {
      'matches': [
        {'hash': hash('+2348031234567'), 'person': card(inContacts: false), 'add_token': 'tok'},
        {'hash': hash('+2348031234568'), 'person': card(id: 'p2', name: 'Dayo Ade'), 'add_token': 'tok2'},
      ],
    };
    final contacts = FakeContacts([(name: 'Ada', numbers: ['08031234567']), (name: 'Uncle Dayo', numbers: ['08031234568']), (name: 'Efe', numbers: ['08031234569'])]);
    await show(t, ContactsMatchScreen(auth: api.auth(), contacts: contacts, onChat: (_) async {}));
    expect(find.text(contactsAskFirst), findsOneWidget);
    for (final (_, title, words) in contactsAskPoints) {
      expect(find.text(title), findsOneWidget);
      expect(find.text(words), findsOneWidget);
    }
    await looks(t, 'from-contacts');
    await press(t, find.text('Agree and check my contacts'));
    expect(find.text('Checked 2 of your 3 numbers'), findsOneWidget);
    expect(find.text('Add'), findsOneWidget, reason: 'the other is a contact already');
    expect(find.text(contactsKeptWords), findsOneWidget);
    await looks(t, 'from-contacts-found');
    await show(t, ContactsMatchScreen(key: const ValueKey('no'), auth: api.auth(), contacts: FakeContacts(const [], allow: false), onChat: (_) async {}));
    await press(t, find.text('Agree and check my contacts'));
    await looks(t, 'from-contacts-no');
    await drain(t);
  });

  testWidgets('message requests: invites to groups, then people; and none', (t) async {
    phone(t, 844);
    final api = Api();
    var some = true;
    api.routes['GET /v1/me/people/requests'] = (_) => {
      'more': false,
      'requests': [
        if (some) peopleChat(request: true, unread: 1, last: 'Hello, I got your number from Bisi'),
        if (some) {...peopleChat(id: 'pc2', name: 'Dayo', request: true, last: 'Hi there'), 'last_at': '2026-11-16T09:10:00Z'},
      ],
    };
    api.routes['GET /v1/me/groups/invites'] = (_) => {
      'invites': [if (some) {'group_id': 'g1', 'name': 'Lekki Family', 'photo': null, 'invited_by': 'p1', 'by': 'Bola', 'at': '2026-11-16T09:00:00Z'}],
    };
    await show(t, PeopleRequestsScreen(auth: api.auth(), openChat: (_, {started}) async {}, openGroup: (id, {focus}) async {}, now: () => at));
    await looks(t, 'message-requests');
    some = false;
    await show(t, PeopleRequestsScreen(key: const ValueKey('none'), auth: api.auth(), openChat: (_, {started}) async {}, openGroup: (id, {focus}) async {}, now: () => at));
    expect(find.text('No requests'), findsOneWidget);
    await looks(t, 'message-requests-none');
    await drain(t);
  });
}

const _qr = 'iVBORw0KGgoAAAANSUhEUgAAAMgAAADIAQAAAACFI5MzAAAA6klEQVR42t2XMXIEMQzDwJv7/5eRQrKzxSV1GFdru1kMRVoKs4RgBDInL35af/nmjSyDQSJ70spDhiAAOXSW6nNvwqiTqr/+9SYxU2zN/lkCw2Wxl4eLIKJotz5+QKNaH9UDISOQ2FxvLsSUHEItz5jmg4s6eXINM91BzGZdKY/3KZ3mbfdp1icSZJnms/n9Wcs46bbZUPv+5JjnDg3F/cE7rmncyjsNd60+PsLBM87F3jwYC+XRkuYfzKfmjkFgqz4vSPLdh4qZhKidfx615wpl/3yag7Nmqu0Pxj/e1+dQlefbybacfSfPFzQ1gl0eZbfvAAAAAElFTkSuQmCC';
