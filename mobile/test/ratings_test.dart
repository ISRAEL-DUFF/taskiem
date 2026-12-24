// Ratings on the phone (docs/spec/taskiem-for-everyone.md §10.1, step 5;
// docs/spec/mobile-app-look.md, "Ratings"): the rate card in the person's
// chat, a star opening the rate sheet with that many on every item and the
// business, Send's request, "You rated it" and Change with what was given;
// no stars on a card under 3 ratings; the business's ratings, no name for
// stars alone, and Report with a reason. Pictured light and dark: the
// card, the sheet with words, and the business's page.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/market.dart' show marketNow, ratingDay;
import 'package:taskiem/chat/my_chat.dart';
import 'package:taskiem/chat/ratings_page.dart';
import 'package:taskiem/kit/market.dart';
import 'package:taskiem/kit/stars.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, at, chat, drain, phone, press, settle, typeIn;
import 'support.dart' show loadFonts;

const ref = 'P-F8N6E3';

Map<String, dynamic> rateMessage({Map<String, dynamic>? rated}) => {
  'id': 'm9',
  'mine': false,
  'kind': 'card',
  'body': 'How was your order?',
  'card': {'type': 'rate', 'reference': ref, 'title': 'How was your order?', 'line': '$ref · Jollof rice & chicken, Zobo, 50cl', 'rated': ?rated},
  'read_at': null,
  'created_at': '2026-11-16T10:00:00Z',
};

final _before = [
  {'id': 'm1', 'mine': false, 'kind': 'text', 'body': 'Enjoy your meal!', 'sender_name': 'Bisi', 'read_at': '2026-11-15T18:44:00Z', 'created_at': '2026-11-15T18:43:00Z'},
  {'id': 'm2', 'mine': true, 'kind': 'text', 'body': 'Thank you, it came hot', 'read_at': '2026-11-15T18:51:00Z', 'created_at': '2026-11-15T18:50:00Z'},
];

/// The person's rating of the order as the server answers it: none yet,
/// or given (5 and 4, the business 5, with words).
Map<String, dynamic> myRating({bool given = false, Map<String, dynamic>? sent}) {
  final stars = <String, int>{for (final i in (sent?['items'] as List? ?? const [])) (i as Map)['item_id'] as String: i['stars'] as int};
  return {
    'reference': ref,
    'business': 'Mama’s Kitchen',
    'booking': false,
    'shown_as': 'Tolu A.',
    'can_rate': true,
    'items': [
      {'item_id': 'i1', 'kind': 'product', 'name': 'Jollof rice & chicken', 'stars': ?(given ? 5 : stars['i1'])},
      {'item_id': 'i2', 'kind': 'product', 'name': 'Zobo, 50cl', 'stars': ?(given ? 4 : stars['i2'])},
    ],
    'business_stars': ?(given ? 5 : sent?['business_stars']),
    'words': given ? 'Big portion, still hot when it came. The plantain was perfect.' : (sent?['words'] ?? ''),
    if (given || sent != null) 'rated_at': '2026-11-16T10:05:00Z',
    if (given || sent != null) 'change_until': '2026-12-16T10:05:00Z',
  };
}

Api rateApi({Map<String, dynamic>? rated, bool given = false}) {
  final api = Api();
  api.routes['GET /v1/me/chats/c1'] = (_) => chat(ask: false, unread: 0);
  api.routes['GET /v1/me/chats/c1/messages'] = (_) => {'messages': [..._before, rateMessage(rated: rated)], 'more': false};
  api.routes['POST /v1/me/chats/c1/read'] = (_) => answer({}, 204);
  api.routes['GET /v1/me/chats/c1/ratings/$ref'] = (_) => myRating(given: given);
  api.routes['POST /v1/me/chats/c1/ratings/$ref'] = (r) => answer(myRating(sent: api.body(r)), given ? 200 : 201);
  return api;
}

Future<void> openChat(WidgetTester t, Api api, {TkMode mode = TkMode.light}) async {
  final d = MyChatData(api.auth(), 'c1', follow: false, now: () => at);
  await t.pumpWidget(TaskiemApp(mode: mode, home: MyChatScreen(data: d)));
  await settle(t);
}

bool selected(WidgetTester t, String label) => t.getSemantics(find.bySemanticsLabel(label)).flagsCollection.isSelected.toString() == 'Tristate.isTrue';

Map<String, dynamic> businessRating(String id, int stars, {String? words, String? name, String? review, String date = '2026-11-14'}) => {
  'id': id,
  'stars': stars,
  'business_stars': stars,
  'items': [
    {'name': 'Jollof rice & chicken', 'stars': stars},
  ],
  'words': ?words,
  'name': ?name,
  'date': date,
  'review': ?review,
};

void main() {
  setUpAll(loadFonts);
  setUp(() => marketNow = () => DateTime.utc(2026, 11, 16, 10, 30));

  testWidgets('the rate card: a star opens the sheet with that many on everything; Send; You rated it', (t) async {
    phone(t, 900);
    final api = rateApi();
    await openChat(t, api);
    expect(find.text('How was your order?'), findsOneWidget);
    expect(find.text('$ref · Jollof rice & chicken, Zobo, 50cl'), findsOneWidget);
    expect(find.text('Tap a star to rate'), findsOneWidget);
    for (var n = 1; n <= 5; n++) {
      expect(find.bySemanticsLabel(n == 1 ? '1 star' : '$n stars'), findsOneWidget, reason: 'each star its own button');
    }
    await looks(t, 'rate-card');

    await press(t, find.bySemanticsLabel('4 stars'));
    expect(find.text('Rate your order'), findsOneWidget);
    expect(selected(t, '4 stars for Jollof rice & chicken'), isTrue, reason: 'the card’s stars on every item');
    expect(selected(t, '4 stars for Zobo, 50cl'), isTrue);
    expect(selected(t, '4 stars for Mama’s Kitchen'), isTrue, reason: 'and the business');
    expect(find.text('Their service, packing and delivery'), findsOneWidget);
    final privacy = find.text('Shown as Tolu A. Stars without words show no name, not even to Mama’s Kitchen.');
    expect(privacy, findsOneWidget);

    await press(t, find.bySemanticsLabel('5 stars for Jollof rice & chicken'));
    expect(selected(t, '5 stars for Jollof rice & chicken'), isTrue);
    await typeIn(t, find.bySemanticsLabel(RegExp('^Your words')), 'Big portion, still hot when it came.');
    await looks(t, 'rate-sheet');
    await press(t, find.text('Send'));
    final sent = api.body(api.sent('POST', '/v1/me/chats/c1/ratings/$ref').single);
    expect(sent['items'], [
      {'item_id': 'i1', 'stars': 5},
      {'item_id': 'i2', 'stars': 4},
    ]);
    expect(sent['business_stars'], 4);
    expect(sent['words'], 'Big portion, still hot when it came.');
    expect(find.text('Thanks. Your rating is sent'), findsOneWidget);
    expect(find.text('You rated it'), findsOneWidget);
    expect(find.text('Tap a star to rate'), findsNothing);
    expect(find.bySemanticsLabel('Change your rating'), findsOneWidget);
    await drain(t);
  });

  testWidgets('Change opens the sheet with what was given; the card read rated says so', (t) async {
    phone(t, 900);
    final api = rateApi(rated: {'stars': 5, 'change': true}, given: true);
    await openChat(t, api);
    expect(find.text('You rated it'), findsOneWidget);
    expect(find.bySemanticsLabel('5 stars'), findsOneWidget, reason: 'the stars given, said');
    await press(t, find.bySemanticsLabel('Change your rating'));
    expect(selected(t, '5 stars for Jollof rice & chicken'), isTrue);
    expect(selected(t, '4 stars for Zobo, 50cl'), isTrue);
    expect(selected(t, '5 stars for Mama’s Kitchen'), isTrue);
    expect(find.text('Big portion, still hot when it came. The plantain was perfect.'), findsOneWidget);
    await press(t, find.bySemanticsLabel('3 stars for Zobo, 50cl'));
    await press(t, find.text('Send'));
    final sent = api.body(api.sent('POST', '/v1/me/chats/c1/ratings/$ref').single);
    expect(sent['items'], [
      {'item_id': 'i1', 'stars': 5},
      {'item_id': 'i2', 'stars': 3},
    ]);
    await drain(t);
  });

  testWidgets('after 30 days: You rated it, no Change', (t) async {
    phone(t, 900);
    await openChat(t, rateApi(rated: {'stars': 4, 'change': false}, given: true));
    expect(find.text('You rated it'), findsOneWidget);
    expect(find.bySemanticsLabel('Change your rating'), findsNothing);
    await drain(t);
  });

  testWidgets('removed by Taskiem: You rated it, said removed, never Change', (t) async {
    phone(t, 900);
    await openChat(t, rateApi(rated: {'stars': 2, 'change': false, 'removed': true}, given: true));
    expect(find.text('You rated it'), findsOneWidget);
    expect(find.text('Taskiem removed this rating'), findsOneWidget);
    expect(find.bySemanticsLabel('Change your rating'), findsNothing);
    await drain(t);
  });

  testWidgets('a card shows stars only from 3 ratings', (t) async {
    phone(t, 900);
    Widget card(double? avg, int? count) => TaskiemApp(
      mode: TkMode.light,
      home: Center(
        child: SizedBox(width: 170, child: TkProductCard(tile: TkMarketTile(id: 'x', name: 'Zobo, 50cl', price: '₦800', business: 'FreshPress Juices', ratingAvg: avg, ratingCount: count))),
      ),
    );
    await t.pumpWidget(card(4.5, 2));
    await settle(t);
    expect(find.byType(TkStars), findsNothing);
    expect(find.text('4.5 (2)'), findsNothing);
    await t.pumpWidget(card(4.7, 128));
    await settle(t);
    expect(find.byType(TkStars), findsOneWidget);
    expect(find.text('4.7 (128)'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('4.7 stars from 128 ratings')), findsOneWidget);
    await drain(t);
  });

  testWidgets('the business’s ratings: the average, no name for stars alone, Report with a reason', (t) async {
    phone(t, 1200);
    final api = Api();
    var reported = false;
    api.routes['GET /v1/ratings'] = (_) => {
      'rating_avg': 4.6,
      'rating_count': 3,
      'ratings': [
        businessRating('r1', 5, words: 'Big portion, still hot when it came.', name: 'Chidi O.', date: '2026-11-15'),
        businessRating('r2', 1, review: reported ? 'pending' : null),
        businessRating('r3', 4, words: 'Tasty, a little too much pepper for me.', name: 'Funmi A.', review: 'kept', date: '2026-11-10'),
      ],
    };
    api.routes['POST /v1/ratings/r2/report'] = (_) {
      reported = true;
      return {'review': 'pending', 'words': 'Reported. Hidden while Taskiem looks at it'};
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: RatingsPage(auth: api.auth(personal: false, permissions: ['storefront.manage']))));
    await settle(t);
    expect(find.text('4.6'), findsOneWidget);
    expect(find.text('3 ratings'), findsOneWidget);
    expect(find.text('Chidi O.'), findsOneWidget);
    expect(find.text('Stars only, no name'), findsOneWidget);
    expect(find.text('Taskiem kept it'), findsOneWidget);
    expect(find.bySemanticsLabel('Report this rating'), findsNWidgets(2), reason: 'not one Taskiem kept');
    await looks(t, 'business-ratings');

    await press(t, find.bySemanticsLabel('Report this rating').last);
    expect(find.text('Why report it?'), findsOneWidget);
    await looks(t, 'business-ratings-report');
    await press(t, find.text('Spam or fake'));
    expect(api.body(api.sent('POST', '/v1/ratings/r2/report').single), {'reason': 'Spam or fake'});
    expect(find.text('Reported. Hidden while Taskiem looks at it'), findsOneWidget);
    expect(find.text('Hidden while Taskiem looks at it'), findsOneWidget);
    expect(find.bySemanticsLabel('Report this rating'), findsOneWidget);
    await looks(t, 'business-ratings-reported');
    await drain(t);
  });

  testWidgets('A business no one has rated: said, and how ratings work', (t) async {
    phone(t);
    final api = Api();
    api.routes['GET /v1/ratings'] = (_) => {'rating_avg': null, 'rating_count': 0, 'ratings': <Object>[]};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: RatingsPage(auth: api.auth(personal: false, permissions: ['storefront.manage']))));
    await settle(t);
    expect(find.text('No ratings yet'), findsOneWidget);
    expect(find.text('Only people who bought'), findsOneWidget);
    await looks(t, 'business-ratings-none');
    await drain(t);
  });

  test('a rating’s day', () {
    expect(ratingDay('2026-11-15', now: DateTime.utc(2026, 12, 12)), '15 Nov');
    expect(ratingDay('2025-11-15', now: DateTime.utc(2026, 12, 12)), '15 Nov 2025');
  });
}
