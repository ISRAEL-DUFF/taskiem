// Taskiem for everyone, stage 3 in the app (docs/spec/taskiem-for-everyone.md
// §7, §10, §13): You's tabs; Orders on You (the waiting count and "These
// are mine", rows, older pages, Pay, Chat about this, one order); Discover
// (categories, a search and its pages, 429 said plainly, Chat, a profile
// with Their shop, Book and Report); saved addresses in Settings and at
// their shop's check step; and a business's Settings > Discover.

import 'dart:ui' show Tristate;

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/links.dart';
import 'package:taskiem/chat/addresses.dart';
import 'package:taskiem/chat/discover.dart' show hoursAfterMark;
import 'package:taskiem/chat/discover_settings.dart';
import 'package:taskiem/chat/find_look.dart' show FindCard, FindRow;
import 'package:taskiem/kit/hours.dart';
import 'package:taskiem/kit/forms.dart' show TkSwitch;
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/screens/you.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/chat/shop.dart' show ShopBag;

import 'my_chats_test.dart' show Api, answer, at, chat, conversation, drain, openChat, phone, press, settle, typeIn;
import 'guidelines.dart';
import 'support.dart' show loadFonts;
import 'looks.dart';

Map<String, dynamic> order({
  String ref = 'MK-1042',
  String business = 'b1',
  String name = 'Mama’s Kitchen',
  String state = 'accepted',
  bool pay = false,
  String? chatId,
  String kind = 'order',
  String made = '2026-11-15T10:00:00Z',
}) => {
  'business_id': business,
  'business': name,
  'reference': ref,
  'kind': kind,
  'state': state,
  'summary': kind == 'booking' ? 'Braids' : '2 × Jollof rice, 1 × Chapman',
  'total_kobo': 450000,
  'due_kobo': pay ? 450000 : 0,
  'pay': pay,
  'made_at': made,
  'chat_id': chatId,
};

/// You, served: no chats, no invitations.
Api you() {
  final api = conversation(c: chat(offers: 'no', ask: false));
  api.routes['GET /v1/me/chats'] = (_) => {'chats': <Object>[], 'unread': 0};
  api.routes['GET /v1/me/invitations'] = (_) => {'invitations': <Object>[]};
  return api;
}

/// The area chip in Discover's search box: its box in a sheet, typed in,
/// then Show businesses.
Future<void> typeArea(WidgetTester t, String words) async {
  await press(t, find.bySemanticsLabel(RegExp('^Area: ')));
  await typeIn(t, find.bySemanticsLabel('Area (Yaba, Lekki…)'), words);
  await press(t, find.text('Show businesses'));
  await settle(t);
  await settle(t);
}

Future<void> openYou(WidgetTester t, Api api) async {
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouHome(auth: api.auth(), now: () => at)));
  await settle(t);
}

Map<String, dynamic> result(String id, String name, {bool open = true, bool canChat = true}) => {
  'business': id,
  'name': name,
  'photo': <String, dynamic>{},
  'category': 'food',
  'category_name': 'Food and drinks',
  'area': 'Yaba',
  'open_now': open,
  'line': open ? 'Open now, closes at 18:00' : 'Closed now. Opens tomorrow at 09:00',
  'can_chat': canChat,
};

Map<String, dynamic> address(String id, String label, {bool def = false, String? phone}) => {
  'id': id,
  'label': label,
  'line': '12 Herbert Macaulay Way',
  'area': 'Yaba',
  'landmark': 'By the filling station',
  'phone': phone,
  'default': def,
  'created_at': '2026-11-10T10:00:00Z',
  'updated_at': '2026-11-10T10:00:00Z',
};

void main() {
  setUpAll(loadFonts);

  testWidgets('You has three tabs: Chats, Orders, Discover', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {'orders': <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/discover/categories'] = (_) => {'categories': <Object>[]};
    api.routes['POST /v1/discover/search'] = (_) => {'results': <Object>[], 'more': false};
    await openYou(t, api);
    expect(find.text('Chats'), findsWidgets);
    expect(find.text('No chats yet'), findsOneWidget);
    expect(api.sent('GET', '/v1/me/orders'), isEmpty, reason: 'a tab is read when first opened');
    await press(t, find.text('Orders').first);
    expect(find.text('No orders yet'), findsOneWidget);
    await press(t, find.text('Discover').first);
    expect(find.text('No businesses in Discover yet'), findsOneWidget, reason: 'nothing asked and nothing listed: said plainly');
    await drain(t);
  });

  testWidgets('Orders: "These are mine", rows with Pay, older pages, Chat about this', (t) async {
    phone(t);
    final opened = <Uri>[];
    final was = openInBrowser;
    openInBrowser = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openInBrowser = was);
    final api = you();
    var confirmed = false;
    api.routes['GET /v1/me/orders'] = (r) => r.url.queryParameters['before'] == 'cur-2'
        ? {
            'orders': [order(ref: 'BS-1', business: 'b2', name: 'Bola Stores', state: 'completed', made: '2026-09-01T10:00:00Z')],
            'next': null,
            'waiting_count': 0,
          }
        : {
            'orders': [
              order(pay: true, chatId: 'c1'),
              if (confirmed) order(ref: 'TK-9', business: 'b3', name: 'Tunde Kicks', state: 'completed', made: '2026-10-01T10:00:00Z'),
            ],
            'next': 'cur-2',
            'waiting_count': confirmed ? 0 : 1,
          };
    api.routes['POST /v1/me/storefront-orders/confirm'] = (_) {
      confirmed = true;
      return {'confirmed': true};
    };
    api.routes['GET /v1/me/orders/b1/MK-1042/pay'] = (_) => {'reference': 'MK-1042', 'due_kobo': 450000, 'url': 'https://app.taskiem.com/o/abc'};
    api.routes['GET /v1/me/orders/b1/MK-1042'] = (_) => {
      ...order(pay: true, chatId: 'c1'),
      'lines': [
        {'name': 'Jollof rice', 'quantity': 2, 'price_kobo': 150000, 'line_kobo': 300000},
        {'name': 'Chapman', 'quantity': 1, 'price_kobo': 50000, 'line_kobo': 50000},
      ],
      'fulfilment': 'delivery',
      'zone': 'Yaba',
      'delivery_kobo': 100000,
      'paid_kobo': 0,
      'address': {'address': '12 Herbert Macaulay Way, Yaba', 'landmark': 'By the filling station'},
      'delivery': {'status': 'picked_up', 'line': 'On its way to you', 'accepted_at': '2026-11-15T10:20:00Z', 'picked_up_at': '2026-11-15T10:40:00Z'},
    };
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c1', offers: 'no', ask: false);
    await openYou(t, api);
    await press(t, find.text('Orders').first);
    expect(find.textContaining('We found an order made with your number'), findsOneWidget);
    expect(find.text('Tunde Kicks'), findsNothing, reason: 'nothing of a waiting order shows');
    expect(find.text('₦4,500 to pay'), findsOneWidget);
    await press(t, find.text('It’s mine'));
    expect(api.sent('POST', '/v1/me/storefront-orders/confirm'), hasLength(1));
    expect(find.text('Tunde Kicks'), findsOneWidget);
    expect(find.textContaining('We found an order'), findsNothing);

    await press(t, find.text('Show older orders'));
    expect(api.sent('GET', '/v1/me/orders').last.url.queryParameters['before'], 'cur-2');
    expect(find.text('Bola Stores'), findsOneWidget);
    expect(find.text('Show older orders'), findsNothing, reason: 'the last page');

    // One order: its lines, the rider's progress, the address; Pay and Chat.
    await press(t, find.text('Mama’s Kitchen'));
    expect(find.text('Jollof rice × 2'), findsOneWidget);
    expect(find.text('On its way to you'), findsOneWidget);
    expect(find.text('12 Herbert Macaulay Way, Yaba'), findsOneWidget);
    expect(find.text('By the filling station'), findsOneWidget);
    await press(t, find.text('Pay ₦4,500'));
    expect(opened, [Uri.parse('https://app.taskiem.com/o/abc')]);
    await press(t, find.text('Chat about this'));
    expect(api.sent('POST', '/v1/me/chats'), isEmpty, reason: 'the chat they have is opened');
    expect((t.widget(find.byType(EditableText)) as EditableText).controller.text, 'Hello, about my order MK-1042: ');
    await drain(t);
  });

  testWidgets('Chat about this with no chat yet starts one from the order', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {'orders': [order(ref: 'TK-9', business: 'b3', name: 'Tunde Kicks', kind: 'booking')], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/me/orders/b3/TK-9'] = (_) => {
      ...order(ref: 'TK-9', business: 'b3', name: 'Tunde Kicks', kind: 'booking'),
      'lines': <Object>[],
      'paid_kobo': 0,
      'service_name': 'Braids',
      'starts_at': '2026-11-17T09:00:00Z',
      'ends_at': '2026-11-17T10:30:00Z',
    };
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c1', offers: 'no', ask: false);
    await openYou(t, api);
    await press(t, find.text('Orders').first);
    await press(t, find.text('Tunde Kicks'));
    expect(find.text('Booking TK-9'), findsOneWidget);
    expect(find.textContaining('10:00 to 11:30'), findsOneWidget);
    await press(t, find.text('Chat about this'));
    expect(api.body(api.sent('POST', '/v1/me/chats').single), {'business_id': 'b3', 'from': 'order'});
    expect((t.widget(find.byType(EditableText)) as EditableText).controller.text, 'Hello, about my order TK-9: ');
    await drain(t);
  });

  testWidgets('Discover: a business found only through Explore shows with what it has (no photo, category, area or hours)', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {'orders': <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/discover/categories'] = (_) => {'categories': <Object>[]};
    api.routes['POST /v1/discover/search'] = (_) => {
      'results': [
        {'business': 'b5', 'name': 'Dayo Cement Depot', 'photo': <String, dynamic>{}, 'category': '', 'category_name': '', 'area': '', 'open_now': false, 'line': '', 'can_chat': true},
      ],
      'more': false,
    };
    api.routes['GET /v1/discover/b5'] = (_) => {
      'business': 'b5',
      'name': 'Dayo Cement Depot',
      'category_name': '',
      'photos': <Object>[],
      'hours': {'days': List.filled(7, null)},
      'open_now': false,
      'line': '',
      'can_chat': true,
      'has_shop': false,
      'has_book': false,
    };
    await openYou(t, api);
    await press(t, find.text('Discover').first);
    expect(find.text('Dayo Cement Depot'), findsOneWidget);
    expect(find.text('DC'), findsOneWidget, reason: 'no photo: its initials');
    expect(find.text('Closed now'), findsNothing, reason: 'no hours: no open or closed mark');
    expect(find.text('Open now'), findsNothing);
    await press(t, find.text('Dayo Cement Depot'));
    expect(find.text('Closed now'), findsNothing, reason: 'the profile: no hours, no pill');
    expect(find.text('Opening hours'), findsNothing, reason: 'no week of "Closed"');
    expect(find.bySemanticsLabel('Chat with Dayo Cement Depot'), findsWidgets);
    await drain(t);
  });

  testWidgets('Discover: categories, a search and more, too fast said plainly, Chat from a row', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {'orders': <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/discover/categories'] = (_) => {
      'categories': [
        {'key': 'food', 'name': 'Food and drinks'},
        {'key': 'beauty', 'name': 'Beauty and personal care'},
      ],
    };
    var fast = false;
    api.routes['POST /v1/discover/search'] = (r) {
      if (fast) return answer({'error': 'You are searching too fast. Wait a moment and try again.'}, 429);
      final b = api.body(r);
      if (b['offset'] == 2) return {'results': [result('b9', 'Zainab Cakes')], 'more': false};
      return {
        'results': [result('b1', 'Mama’s Kitchen'), result('b2', 'Bola Stores', open: false, canChat: false)],
        'more': true,
      };
    };
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c1', offers: 'no', ask: false);
    await openYou(t, api);
    await press(t, find.text('Discover').first);
    expect(api.body(api.sent('POST', '/v1/discover/search').first), <String, dynamic>{});
    expect(find.text('Mama’s Kitchen'), findsOneWidget);
    // Cards across: what they sell, Open now or when they open on the
    // cover; all of it said.
    expect(find.bySemanticsLabel(RegExp('^Mama’s Kitchen\\. Food and drinks, Yaba\\. Open now, Closes at 18:00')), findsOneWidget);
    expect(find.text('Open now'), findsOneWidget);
    expect(find.text('Opens tomorrow at 09:00'), findsOneWidget, reason: 'closed: when it opens, in its place');
    expect(find.bySemanticsLabel('Chat with Bola Stores'), findsNothing, reason: 'not taking chats');
    await looks(t, 'discover-tab');

    await press(t, find.text('Show more businesses'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'offset': 2}, reason: 'after the results given');
    expect(find.text('Zainab Cakes'), findsOneWidget);

    // Filters: the categories in a sheet, several at once, in the list's
    // order; the ones chosen as chips with ✕, paged through by Show more.
    expect(find.bySemanticsLabel('Beauty and personal care'), findsOneWidget, reason: 'the categories as chips with icons, across');
    await press(t, find.bySemanticsLabel('Filters: all categories'));
    expect(find.text('All categories'), findsOneWidget);
    await press(t, find.text('Beauty and personal care').last);
    await press(t, find.text('Food and drinks').last);
    expect(find.text('2 chosen'), findsOneWidget);
    await press(t, find.text('Show businesses'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'categories': ['food', 'beauty']});
    expect(find.bySemanticsLabel('Filters, 2 on'), findsOneWidget);
    await press(t, find.text('Show more businesses'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'categories': ['food', 'beauty'], 'offset': 2}, reason: 'the next page of the same filters');
    // A chip that is on, tapped: off.
    await press(t, find.bySemanticsLabel('Food and drinks'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'categories': ['beauty']});
    expect(find.bySemanticsLabel('Filters, 1 on'), findsOneWidget);

    await typeIn(t, find.bySemanticsLabel('Search by name or what you want'), 'rice');
    await settle(t);
    await settle(t);
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'q': 'rice', 'categories': ['beauty']});

    fast = true;
    await typeArea(t, 'Yaba');
    expect(find.text('You are searching too fast. Wait a moment and try again.'), findsOneWidget);
    expect(find.text('Mama’s Kitchen'), findsNothing, reason: 'a failed search leaves no results of the one before');
    expect(find.text('Show more businesses'), findsNothing);
    fast = false;
    await typeArea(t, 'Yab');

    // The first chat with them is asked about first: not agreed, nothing
    // is sent to the business.
    await press(t, find.bySemanticsLabel('Chat with Mama’s Kitchen'));
    expect(find.textContaining('will see your name and phone number'), findsOneWidget);
    await press(t, find.text('Not now'));
    expect(api.sent('POST', '/v1/me/chats'), isEmpty);
    await press(t, find.bySemanticsLabel('Chat with Mama’s Kitchen'));
    await press(t, find.text('Start the chat'));
    expect(api.body(api.sent('POST', '/v1/me/chats').single), {'business_id': 'b1', 'from': 'discover'});
    expect(find.text('Open now, closes at 18:00'), findsOneWidget, reason: 'the conversation is open');
    await drain(t);
  });

  testWidgets('Discover drawn as Find a business: one search with the area in it, category chips, Near you as cards, each business once, Chat from a card and a row', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {'orders': <Object>[], 'next': null, 'waiting_count': 0};
    api.routes['GET /v1/discover/categories'] = (_) => {
      'categories': [
        {'key': 'food', 'name': 'Food and drinks'},
        {'key': 'fashion', 'name': 'Fashion'},
      ],
    };
    api.routes['POST /v1/discover/search'] = (_) => {
      'results': [
        {...result('b1', 'Mama’s Kitchen'), 'km': 1.2},
        {...result('b2', 'Bola Stores'), 'km': 0.8},
        result('b3', 'Kemi Fabrics'),
        result('b4', 'Sweet Crumbs', open: false),
      ],
      'more': false,
    };
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c1', offers: 'no', ask: false);
    await openYou(t, api);
    await press(t, find.text('Discover').first);

    // The head one row, one search box with the area inside it.
    expect(find.bySemanticsLabel('Search by name or what you want'), findsOneWidget);
    expect(find.bySemanticsLabel('Area (Yaba, Lekki…)'), findsNothing, reason: 'no second box: the area is a chip in the search');
    expect(find.bySemanticsLabel('Area: anywhere. Choose an area'), findsOneWidget);
    // Near you as cards (those the server says how far), the rest as rows,
    // each once.
    expect(find.text('Near you'), findsOneWidget);
    expect(find.text('More businesses'), findsOneWidget);
    for (final name in ['Mama’s Kitchen', 'Bola Stores', 'Kemi Fabrics', 'Sweet Crumbs']) {
      expect(find.text(name), findsOneWidget, reason: '$name once on the screen');
    }
    expect(find.byType(FindCard), findsNWidgets(2));
    expect(find.byType(FindRow), findsNWidgets(2));
    expect(find.textContaining('1.2 km away', findRichText: true), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Sweet Crumbs\\. Food and drinks, Yaba\\. Opens tomorrow at 09:00')), findsOneWidget, reason: 'a row: when it opens, said');

    // A category chip searches its businesses; All, every one again.
    await press(t, find.bySemanticsLabel('Food and drinks'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'categories': ['food']});
    await press(t, find.bySemanticsLabel('All'));
    expect(api.body(api.sent('POST', '/v1/discover/search').last), <String, dynamic>{});

    // The area chip: its box in a sheet, searched.
    await typeArea(t, 'Yaba');
    expect(api.body(api.sent('POST', '/v1/discover/search').last), {'area': 'Yaba'});
    expect(find.bySemanticsLabel('Area: Yaba. Change it'), findsOneWidget);

    // Chat from a row starts the chat, as from a card.
    await press(t, find.bySemanticsLabel('Chat with Kemi Fabrics'));
    await press(t, find.text('Start the chat'));
    expect(api.body(api.sent('POST', '/v1/me/chats').single), {'business_id': 'b3', 'from': 'discover'});
    await drain(t);
  });

  testWidgets('a profile: photos, hours, address and map; Their shop opens the chat then the shop; Report', (t) async {
    phone(t);
    tkHoursNow = () => at;
    final opened = <Uri>[];
    final was = openInBrowser;
    openInBrowser = (u) async {
      opened.add(u);
      return true;
    };
    addTearDown(() => openInBrowser = was);
    final api = you();
    api.routes['GET /v1/discover/categories'] = (_) => {'categories': <Object>[]};
    api.routes['POST /v1/discover/search'] = (_) => {'results': [result('b1', 'Mama’s Kitchen')], 'more': false};
    api.routes['GET /v1/discover/b1'] = (_) => {
      'business': 'b1',
      'name': 'Mama’s Kitchen',
      'tagline': 'Home cooking, every day',
      'category': 'food',
      'category_name': 'Food and drinks',
      'area': 'Yaba',
      'address': '3 Montgomery Road, Yaba',
      'map_link': 'https://maps.example/mk',
      'photo': null,
      'photos': [
        {'urls': {'480': 'https://img.example/p1.jpg'}, 'caption': 'Our jollof'},
      ],
      'hours': {
        'days': [
          [{'open': '09:00', 'close': '18:00'}],
          [], [], [], [], [], [],
        ],
      },
      'open_now': true,
      'line': 'Open now, closes at 18:00',
      'can_chat': true,
      'has_shop': true,
      'has_book': true,
      'chat': null,
    };
    api.routes['POST /v1/me/chats'] = (_) => chat(id: 'c1', offers: 'no', ask: false);
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {'open': true, 'payment': 'at_order', 'pickup': true, 'delivery': false, 'zones': <Object>[], 'items': <Object>[]};
    api.routes['POST /v1/discover/b1/report'] = (_) => answer({'reported': true, 'words': 'Thank you. Taskiem\'s moderators will look at this business.'}, 202);
    await openYou(t, api);
    await press(t, find.text('Discover').first);
    await press(t, find.text('Mama’s Kitchen'));
    expect(find.text('Home cooking, every day'), findsOneWidget);
    expect(find.bySemanticsLabel('Our jollof'), findsOneWidget);
    // The hours one row, shut: the state and the week in a line.
    expect(find.text('Mon, 09:00–18:00'), findsOneWidget);
    expect(find.text('Today'), findsNothing);
    expect(find.text('3 Montgomery Road, Yaba'), findsOneWidget);
    // Their shop, Book and Share as round buttons under Chat.
    expect(find.bySemanticsLabel('Their shop: Mama’s Kitchen'), findsOneWidget);
    expect(find.bySemanticsLabel('Book with Mama’s Kitchen'), findsOneWidget);
    expect(find.bySemanticsLabel('Share Mama’s Kitchen with someone'), findsOneWidget);
    final hours = find.bySemanticsLabel(RegExp(r'^Open now, Closes 18:00\. Mon, 09:00–18:00$'));
    expect(t.getSemantics(hours).flagsCollection.isExpanded, Tristate.isFalse);
    await press(t, hours);
    expect(t.getSemantics(hours).flagsCollection.isExpanded, Tristate.isTrue);
    expect(find.text('Today'), findsOneWidget, reason: 'the 16th is a Monday');
    expect(find.text('09:00–18:00'), findsOneWidget);
    expect(find.text('Closed'), findsNWidgets(6));
    await looks(t, 'discover-profile');
    await press(t, find.text('Open in your map'));
    expect(opened, [Uri.parse('https://maps.example/mk')]);

    await press(t, find.text('Report Mama’s Kitchen'));
    await press(t, find.text('Send report'));
    expect(find.text('Choose why you are reporting them.'), findsOneWidget);
    await press(t, find.text('They are pretending to be someone else'));
    await typeIn(t, find.ancestor(of: find.text('What happened'), matching: find.byType(TkKitField)), 'Uses another shop’s name');
    await press(t, find.text('Send report'));
    expect(api.body(api.sent('POST', '/v1/discover/b1/report').single), {'reason': 'impersonation', 'note': 'Uses another shop’s name'});
    expect(find.text('Thank you. Taskiem\'s moderators will look at this business.'), findsOneWidget);
    await press(t, find.text('Done'));

    await press(t, find.text('Their shop'));
    await press(t, find.text('Start the chat'));
    expect(api.body(api.sent('POST', '/v1/me/chats').single), {'business_id': 'b1', 'from': 'discover'});
    expect(find.text('Mama’s Kitchen has nothing in their shop yet'), findsOneWidget, reason: 'the shop opened over the chat');
    await drain(t);
  });

  testWidgets('a profile with no shop, no booking, no address or map: those buttons and rows left out', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/discover/categories'] = (_) => {'categories': <Object>[]};
    api.routes['POST /v1/discover/search'] = (_) => {'results': [result('b1', 'Mama’s Kitchen', open: false)], 'more': false};
    api.routes['GET /v1/discover/b1'] = (_) => {
      'business': 'b1',
      'name': 'Mama’s Kitchen',
      'category_name': 'Food and drinks',
      'photos': <Object>[],
      'hours': {
        'days': [
          for (var i = 0; i < 6; i++)
            [
              {'open': '09:00', 'close': '18:00'},
            ],
          <Object>[],
        ],
        'note': 'Closed on public holidays',
      },
      'open_now': false,
      'line': 'Closed now. Opens tomorrow at 09:00',
      'can_chat': true,
      'has_shop': false,
      'has_book': false,
    };
    await openYou(t, api);
    await press(t, find.text('Discover').first);
    await press(t, find.text('Mama’s Kitchen'));
    expect(find.bySemanticsLabel('Chat with Mama’s Kitchen'), findsOneWidget);
    expect(find.text('Their shop'), findsNothing);
    expect(find.text('Book'), findsNothing);
    expect(find.text('Share'), findsOneWidget, reason: 'Share always applies');
    expect(find.text('Where they are'), findsNothing, reason: 'no address, map or page');
    expect(find.text('Mon to Sat, 09:00–18:00'), findsOneWidget);
    await press(t, find.bySemanticsLabel(RegExp(r'^Closed, Opens tomorrow 09:00')));
    expect(find.text('Closed on public holidays'), findsOneWidget, reason: 'the note at the week\'s end');
    expect(find.text('Closed'), findsWidgets);
    await drain(t);
  });

  testWidgets('saved addresses in Settings: the list, add (a phone that is not one), make default, delete', (t) async {
    phone(t);
    final api = you();
    final list = [address('a1', 'Home', def: true)];
    api.routes['GET /v1/me/addresses'] = (_) => {'addresses': list};
    var tries = 0;
    api.routes['POST /v1/me/addresses'] = (r) {
      if (++tries == 1) return answer({'error': 'The phone for delivery doesn\'t look like a phone number.', 'phone_invalid': true}, 400);
      list.add(address('a2', 'Work'));
      return answer(list.last, 201);
    };
    api.routes['PUT /v1/me/addresses/a2'] = (_) => list.last;
    api.routes['DELETE /v1/me/addresses/a2'] = (_) {
      list.removeLast();
      return answer({}, 204);
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: YouSettingsScreen(auth: api.auth())));
    await settle(t);
    await press(t, find.text('Saved addresses'));
    expect(find.text('Home'), findsOneWidget);
    expect(find.text('Default'), findsOneWidget);

    await press(t, find.text('Add an address'));
    await press(t, find.text('Save'));
    expect(find.text('Give the address a name (Home, Work) and its street and number.'), findsOneWidget);
    Finder field(String label) => find.ancestor(of: find.text(label), matching: find.byType(TkKitField));
    await typeIn(t, field('Name'), 'Work');
    await typeIn(t, field('Street and number'), '5 Broad Street');
    await typeIn(t, field('Phone for delivery'), '123');
    await press(t, find.text('Save'));
    expect(find.text('The phone for delivery doesn\'t look like a phone number.'), findsOneWidget);
    await looks(t, 'saved-address-add');
    await typeIn(t, field('Phone for delivery'), '08031234567');
    await press(t, find.bySemanticsLabel('Make this my default').last);
    await press(t, find.text('Save'));
    final added = api.body(api.sent('POST', '/v1/me/addresses').last);
    expect(added, {'label': 'Work', 'line': '5 Broad Street', 'area': '', 'landmark': '', 'phone': '08031234567', 'default': true});
    expect(find.text('Work'), findsOneWidget);
    await looks(t, 'saved-addresses');

    await press(t, find.text('Work'));
    await looks(t, 'saved-address-change');
    await press(t, find.text('Delete'));
    await press(t, find.text('Delete address'));
    expect(api.sent('DELETE', '/v1/me/addresses/a2'), hasLength(1));
    expect(find.text('Work'), findsNothing);
    await drain(t);
  });

  testWidgets('no addresses yet', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/addresses'] = (_) => {'addresses': <Object>[]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAddressesPage(auth: api.auth())));
    await settle(t);
    expect(find.text('No saved addresses yet'), findsOneWidget);
    expect(find.text('Only you see this list. A business sees only the address on your order with it.'), findsOneWidget);
    await looks(t, 'saved-addresses-none');
    await drain(t);
  });

  testWidgets('20 addresses: no more can be added', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/addresses'] = (_) => {
      'addresses': [for (var i = 0; i < maxSavedAddresses; i++) address('a$i', 'Place $i', def: i == 0)],
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAddressesPage(auth: api.auth())));
    await settle(t);
    expect(find.text('Add an address'), findsNothing);
    expect(find.textContaining('You can keep up to 20 addresses'), findsOneWidget);
    await drain(t);
  });

  testWidgets('their shop\'s check step: a saved address, or one typed and saved', (t) async {
    phone(t);
    final api = conversation(c: chat(offers: 'no', ask: false));
    api.routes['GET /v1/me/chats/c1/shop'] = (_) => {
      'open': true,
      'payment': 'at_order',
      'pickup': false,
      'delivery': true,
      'zones': <Object>[],
      'items': [
        {'id': 'i1', 'name': 'Jollof rice', 'price_kobo': 250000, 'available': true},
      ],
    };
    api.routes['GET /v1/me/addresses'] = (_) => {
      'addresses': [address('a1', 'Home', def: true), address('a2', 'Work')],
    };
    var n = 0;
    api.routes['POST /v1/me/chats/c1/orders'] = (_) => answer({
      'order': {'reference': 'MK-105${++n}', 'kind': 'app', 'status': 'sent', 'summary': '1 × Jollof rice', 'total_kobo': 250000, 'due_kobo': 0, 'pay': false, 'created_at': '2026-11-16T10:30:00Z'},
    }, 201);
    api.routes['POST /v1/me/addresses'] = (_) => answer(address('a3', 'Mum'), 201);
    Future<void> toCheck() async {
      await press(t, find.bySemanticsLabel('Chat tools'));
      await press(t, find.text('Their shop'));
      // The shop's screens (shop.dart): into the bag, then its checkout.
      ShopBag.of('c1').clear();
      await press(t, find.bySemanticsLabel('Add Jollof rice to the bag'));
      await press(t, find.bySemanticsLabel('View bag: 1 item · ₦2,500'));
      await press(t, find.bySemanticsLabel('Check out, ₦2,500'));
    }

    await openChat(t, api);
    await toCheck();
    expect(find.text('Home'), findsOneWidget, reason: 'the default saved address as the card: its name, the address under it');
    expect(find.text('12 Herbert Macaulay Way, Yaba'), findsWidgets);
    // Change: the saved addresses to pick from, and Another address (once
    // the bag's toast has gone from over the picker's rows).
    await t.pump(const Duration(seconds: 4));
    await t.pumpAndSettle();
    await press(t, find.text('Change'));
    expect(find.text('Another address'), findsOneWidget);
    await press(t, find.text('Work'));
    expect(find.text('Work'), findsOneWidget, reason: 'the one picked as the card');
    await looks(t, 'shop-checkout-delivery');
    await press(t, find.textContaining('Place order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').last), {
      'lines': [
        {'item_id': 'i1', 'quantity': 1, 'seen_price_kobo': 250000},
      ],
      'fulfilment': 'delivery',
      'address_id': 'a2',
    });
    await t.pump(const Duration(seconds: 3));
    await settle(t);

    await toCheck();
    await press(t, find.text('Change'));
    await press(t, find.text('Another address'));
    Finder field(String label) => find.ancestor(of: find.text(label), matching: find.byType(TkKitField));
    await typeIn(t, field('Address'), '7 Allen Avenue, Ikeja');
    await typeIn(t, field('Landmark (optional)'), 'Blue gate');
    await press(t, find.byType(TkSwitch));
    await typeIn(t, field('Name it'), 'Mum');
    await press(t, find.text('Use this address'));
    expect(find.text('7 Allen Avenue, Ikeja'), findsOneWidget, reason: 'the typed address as the card');
    await press(t, find.textContaining('Place order'));
    expect(api.body(api.sent('POST', '/v1/me/chats/c1/orders').last), {
      'lines': [
        {'item_id': 'i1', 'quantity': 1, 'seen_price_kobo': 250000},
      ],
      'fulfilment': 'delivery',
      'address': '7 Allen Avenue, Ikeja',
      'landmark': 'Blue gate',
    });
    expect(api.body(api.sent('POST', '/v1/me/addresses').single), {'label': 'Mum', 'line': '7 Allen Avenue, Ikeja', 'landmark': 'Blue gate'});
    await drain(t);
  });

  testWidgets('a business\'s Settings > Discover: the switch, what is missing, hidden, without Chat, its category and hours', (t) async {
    phone(t);
    final api = Api();
    Map<String, dynamic> settings({bool listed = true, String? category, Map<String, dynamic>? hours, bool hidden = false}) => {
      'listed': listed,
      'chosen': listed ? null : false,
      'default': true,
      'category': category,
      'hours': hours,
      'missing': category == null ? ['category'] : <String>[],
      'missing_line': category == null ? 'Add your category so customers can see more.' : null,
      'shown': listed && !hidden, // shown without a category (00810)
      'hidden': hidden ? 'reported' : null,
      'chat_off': 'orders_off',
      'listing': {
        'business': 't1',
        'name': 'Mama’s Kitchen',
        'area': 'Yaba',
        'category': category,
        'can_chat': false,
        'has_shop': true,
        'has_book': false,
        'hours': {
          'days': [
            [{'open': '09:00', 'close': '18:00'}],
            [], [], [], [], [], [],
          ],
        },
        'photos': <Object>[],
      },
    };
    var s = settings();
    api.routes['GET /v1/settings/discover'] = (_) => s;
    api.routes['PUT /v1/settings/discover'] = (r) {
      final b = api.body(r);
      if (b['listed'] == false) s = settings(listed: false);
      if (b['category'] != null) s = settings(category: b['category'] as String, hidden: true);
      if (b['hours'] != null) s = settings(category: 'food', hours: b['hours'] as Map<String, dynamic>);
      return s;
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: DiscoverSettingsPage(auth: api.auth(permissions: ['storefront.manage'], personal: false))));
    await settle(t);
    expect(find.text('Add your category'), findsOneWidget);
    expect(find.text('So customers can see more.'), findsOneWidget);
    expect(find.text('Shows without Chat'), findsOneWidget);
    expect(find.text('Your Orders area is off.'), findsOneWidget);
    expect(find.text('Their shop'), findsOneWidget, reason: 'the listing\'s preview');
    await looks(t, 'discover-settings');

    await press(t, find.text('Category'));
    await looks(t, 'discover-category');
    await press(t, find.text('Food and drinks'));
    expect(api.body(api.sent('PUT', '/v1/settings/discover').last), {'category': 'food'});
    expect(find.text('Your listing is hidden while Taskiem’s moderators look at reports about it.'), findsOneWidget);
    await looks(t, 'discover-settings-hidden');

    await press(t, find.text('Area'));
    await looks(t, 'discover-area');
    await press(t, find.text('Cancel'));
    await press(t, find.text('Opening hours'));
    await press(t, find.bySemanticsLabel('Tuesday open'));
    // A time that is none, said over Save; then put right.
    final tuesday = find.descendant(of: find.bySemanticsLabel('Tuesday opens'), matching: find.byType(EditableText));
    await t.enterText(tuesday, '9am');
    await press(t, find.text('Save').last);
    expect(find.textContaining('(Tuesday)'), findsOneWidget);
    await looks(t, 'discover-hours');
    await t.enterText(tuesday, '09:00');
    await press(t, find.text('Save').last);
    final hours = api.body(api.sent('PUT', '/v1/settings/discover').last)['hours'] as Map<String, dynamic>;
    expect((hours['days'] as List)[1], [
      {'open': '09:00', 'close': '18:00'},
    ]);
    expect(find.text('Use your shop’s hours'), findsOneWidget);

    await press(t, find.bySemanticsLabel('Found by the public in the Taskiem app').last);
    expect(api.body(api.sent('PUT', '/v1/settings/discover').last), {'listed': false});
    expect(find.text('Customers can’t find you in Discover.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('Orders and Discover can be pressed: words, actions, 48 by 48; large text cuts nothing off', (t) async {
    phone(t);
    final api = you();
    api.routes['GET /v1/me/orders'] = (_) => {'orders': [order(pay: true, chatId: 'c1')], 'next': 'cur-2', 'waiting_count': 2};
    api.routes['GET /v1/discover/categories'] = (_) => {
      'categories': [
        {'key': 'food', 'name': 'Food and drinks'},
      ],
    };
    api.routes['POST /v1/discover/search'] = (_) => {'results': [result('b1', 'Mama’s Kitchen')], 'more': true};
    await openYou(t, api);
    await press(t, find.text('Orders').first);
    await expectPressable(t);
    await press(t, find.text('Discover').first);
    await expectPressable(t);
    await drain(t);
    await expectLargeText(t, TaskiemApp(mode: TkMode.dark, home: YouHome(auth: api.auth(), now: () => at)), drive: (t) async {
      await settle(t);
      await t.tap(find.text('Orders').first);
      await settle(t);
    });
    await drain(t);
  });

  test('the hours row\'s words: the state, the week in a line, today in Lagos', () {
    expect(tkHoursState('Open now, closes at 18:00', true), ('Open now', 'Closes 18:00'));
    expect(tkHoursState('Open now', true), ('Open now', ''));
    expect(tkHoursState('Closed now. Opens tomorrow at 09:00', false), ('Closed', 'Opens tomorrow 09:00'));
    expect(tkHoursState('Closed now. Opens on Monday at 10:00', false), ('Closed', 'Opens Mon 10:00'));
    expect(tkHoursState('Closed now. Opens at 16:00', false), ('Closed', 'Opens 16:00'));
    expect(tkHoursState('Closed now', false), ('Closed', ''));
    List<Object> day(String o, String c) => [
      {'open': o, 'close': c},
    ];
    Map<String, dynamic> week(List<Object> d) => {'days': d};
    expect(tkHoursSummary(tkHoursWeek(week([for (var i = 0; i < 5; i++) day('10:00', '18:00'), <Object>[], <Object>[]]))), 'Mon to Fri, 10:00–18:00');
    expect(tkHoursSummary(tkHoursWeek(week([for (var i = 0; i < 7; i++) day('08:00', '20:00')]))), 'Every day, 08:00–20:00');
    expect(tkHoursSummary(tkHoursWeek(week([for (var i = 0; i < 5; i++) day('09:00', '17:00'), day('10:00', '14:00'), <Object>[]]))), 'Mon to Fri 09:00–17:00, Sat 10:00–14:00');
    expect(tkHoursSummary(tkHoursWeek(week([day('10:00', '18:00'), <Object>[], day('10:00', '18:00'), <Object>[], day('10:00', '18:00'), <Object>[], <Object>[]]))), 'Mon, Wed and Fri, 10:00–18:00');
    expect(tkHoursSummary(tkHoursWeek(week([for (var i = 0; i < 7; i++) <Object>[]]))), '');
    expect(tkHoursWeek(week([<Object>[]])), isEmpty, reason: 'not seven days');
    // Sunday 23:30 UTC is Monday in Lagos.
    expect(tkHoursToday(DateTime.utc(2026, 12, 13, 23, 30)), 0);
    expect(tkHoursToday(DateTime.utc(2026, 12, 10, 13)), 3);
  });

  test('where a listing stands, in words', () {
    expect(hoursAfterMark('Open now, closes at 18:00', true), 'Closes at 18:00');
    expect(hoursAfterMark('Closed now. Opens tomorrow at 09:00', false), 'Opens tomorrow at 09:00');
    expect(hoursAfterMark('Open 24 hours', true), 'Open 24 hours');
    expect(discoverHiddenWords('removed'), 'Taskiem’s moderators took your listing out of Discover.');
    expect(discoverChatOffWords('chats_off'), 'You aren’t taking chats in the app.');
    expect(discoverHiddenWords(null), isNull);
  });
}
