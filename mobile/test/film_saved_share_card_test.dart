// A Saved objects film (Episode 11, "For the business"): Bisi shares the
// bakery's account with a customer, and the customer saves it. Scene one:
// Bisi's chat with Tolu Bankole; she types @, picks the bakery's account, and
// says yes to sharing its details (the server's own question); it goes as a
// card. Scene two (a cut to Tolu's phone, You › Chats › Bisi's Bakes): the
// card folded, opened with Copy beside each line, Save this fills the sheet,
// Save account keeps it as hers. Stand-in server: film_saved_world.dart
// and film_saved_world_e.dart.
//
//   VIDEO_DIR=$S/films/saved flutter test test/film_saved_share_card_test.dart
//   python3 video/phone/compose.py --frames $S/films/saved/saved-share-card --out s.mp4 --captions --time 13:00

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart' show Me;
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/customer.dart' show CustomerData, CustomerScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';

import 'film.dart';
import 'film_saved_save_from_app_test.dart' show fill;
import 'film_saved_world.dart';
import 'film_saved_world_e.dart';
import 'film_you_ep34_world.dart' show adaChat, textMsg;
import 'my_chats_test.dart' show answer;
import 'support.dart' show loadFonts;

Map<String, dynamic> _card({required bool mine}) => {
  'id': 'cd1',
  'mine': mine,
  'kind': 'card',
  'body': 'Bakery account',
  'card': {
    'type': 'saved',
    'title': 'Bakery account',
    'saved': {
      'kind': 'bank_account',
      'name': 'our-account',
      'title': 'Bakery account',
      'sensitive': true,
      'details': {'bank_name': 'Zenith Bank', 'bank_code': '000015', 'code_from': 'iswallet/taskiem', 'account_number': '1012344402'},
      'lines': [
        {'label': 'Bank', 'value': 'Zenith Bank'},
        {'label': 'Account number', 'value': '1012344402'},
      ],
    },
  },
  if (mine) 'status': 'sent',
  'read_at': null,
  'created_at': '2026-11-24T12:46:00Z',
};

void main() {
  setUpAll(loadFonts);

  testWidgets('film: saved, share a card with a customer', (t) async {
    bisiSetUp();
    final w = SavedWorld();
    w.business.add(ourAccount());
    w.numbers['b-ours'] = '1012344402';
    final sent = <bool>[];
    final msgs = <Map<String, dynamic>>[
      {'id': 'x1', 'mine': false, 'kind': 'text', 'body': 'Hi Bisi, how do I pay for the cake order?', 'read_at': null, 'created_at': '2026-11-24T12:44:00Z'},
    ];
    w.api.routes['GET /v1/customer-chats/cc1'] = (_) => {
      'id': 'cc1',
      'name': 'Tolu Bankole',
      'phone': '+2348031230044',
      'line': 'app',
      'stopped': false,
      'blocked': false,
      'window_open': false,
      'archived': false,
      'last': 'Hi Bisi, how do I pay for the cake order?',
      'last_at': '2026-11-24T12:44:00Z',
      'last_mine': false,
      'unread': 0,
      'offers': 'no',
    };
    w.api.routes['GET /v1/customer-chats/cc1/messages'] = (_) => {'messages': msgs, 'more': false};
    w.api.routes['POST /v1/customer-chats/cc1/read'] = (_) => answer({}, 204);
    w.api.routes['GET /v1/customer-chats/cc1/orders'] = (_) => {'items': <Object>[], 'orders': <Object>[], 'pay_page': false, 'zones': <Object>[]};
    w.api.routes['GET /v1/customer-chats'] = (_) => {'chats': <Object>[], 'unread': 0};
    w.api.routes['POST /v1/customer-chats/cc1/messages'] = (r) {
      final card = (jsonDecode(r.body) as Map)['card'] as Map;
      final confirm = (card['saved'] as Map)['confirm'] == true;
      sent.add(confirm);
      if (!confirm) return answer({'error': 'Share Bakery account\'s account details with Tolu Bankole?', 'confirm_share': true}, 409);
      final m = _card(mine: true);
      msgs.add(m);
      return answer(m, 201);
    };

    final auth = bakeryAuth(w);
    final chats = ChatsData(auth, now: () => bisiNow);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: CustomerScreen(data: CustomerData(chats, 'cc1', follow: false))));
    await bisiLoad(t);
    await t.pumpAndSettle();

    final film = Film.start(t, 'saved-share-card');
    film.say('Tolu asks how to pay. Bisi shares the bakery’s account.', who: 'Bisi · Bisi’s Bakes');
    await film.hold(3.2);

    film.say('In the chat, she types @ and the start of its name.');
    final box = find.byType(EditableText).last;
    await film.tap(box, then: 0.4);
    await film.keyboard(true, kind: 'text');
    await film.type(box, '@our', perKey: 0.18);
    await bisiLoad(t);
    await film.hold(1.2);
    film.say('Tap the account in the list.');
    await film.hold(1.6);
    await film.tap(find.text('@our-account'), then: 1.2);
    await bisiLoad(t);
    await film.settle();
    film.say('Taskiem asks first: it holds her account number.');
    await film.hold(3.6);
    film.say('She taps Share. It goes as a card, not a link.');
    await film.tap(find.text('Share'), then: 1.4);
    await bisiLoad(t);
    await film.settle();
    await film.hold(3.0);

    // A cut to Tolu's phone: You › Chats › Bisi’s Bakes.
    final w2 = SavedWorld(mine: [], business: []);
    final tolu = w2.personalAuth();
    tolu.me = Me.fromJson({
      'tenant_id': null,
      'personal': true,
      'roles': <String>[],
      'permissions': <String>[],
      'auth_method': 'phone',
      'user': {'id': 'u2', 'name': 'Tolu Bankole', 'email': 'p@phone.taskiem.invalid', 'email_placeholder': true, 'phone': '+2348031230044'},
      'businesses': <Object>[],
    });
    final chat = {...adaChat(offers: 'no', ask: false, last: 'Bakery account'), 'name': 'Bisi’s Bakes', 'business': 'bisis-bakes'};
    final inbox = <Map<String, dynamic>>[textMsg('m1', true, 'Hi Bisi, how do I pay for the cake order?', '12:44'), _card(mine: false)];
    w2.api.routes['GET /v1/me/conversations'] = (r) => {
      'chats': r.url.queryParameters['archived'] == '1'
          ? <Object>[]
          : [
              {
                'kind': 'business', 'id': 'c1', 'name': 'Bisi’s Bakes', 'business_id': 'bisis-bakes', 'last': 'Bakery account', 'last_mine': false, 'last_at': '2026-11-24T12:46:00Z',
                'unread': 1, 'muted': false, 'archived': false, 'blocked': false,
              },
            ],
      'unread': 1,
      'requests': 0,
      'invites': 0,
      'more': false,
    };
    w2.api.routes['GET /v1/me/chats'] = (r) => r.url.queryParameters['archived'] == '1' ? {'chats': <Object>[], 'unread': 0} : {'chats': [chat], 'unread': 0};
    w2.api.routes['GET /v1/me/chats/c1'] = (_) => chat;
    w2.api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': inbox, 'more': false};
    w2.api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
    w2.api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: tolu, now: () => bisiNow, presence: false)));
    await bisiLoad(t);
    await t.pumpAndSettle();

    film.say('On Tolu’s phone, the card is in her chat with the bakery.', who: 'Tolu · her phone');
    await film.hold(1.0);
    await film.tap(find.text('Bisi’s Bakes'), then: 0.8);
    await film.settle();
    await bisiLoad(t);
    await film.hold(2.2);
    film.say('She taps the card to open its lines.');
    await film.tap(find.bySemanticsLabel(RegExp(r'^Bakery account, shared\. .*Show details$')), then: 1.2);
    await film.hold(3.0);
    film.say('Copy sits beside each line. Tap Save this to keep it.');
    await film.hold(1.0);
    await film.tap(find.text('Save this'), then: 1.4);
    await bisiLoad(t);
    await film.settle();
    film.say('The sheet is filled in. Tap Save account.');
    await film.hold(3.0);
    await film.tap(find.text('Save account'), then: 1.4);
    await bisiLoad(t);
    await film.settle();
    film.say('The note says Saved as yours. She can call it up as @our-account.');
    await film.hold(3.2);
    await film.finish();
  });
}
