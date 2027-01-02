// Paying together in the app (docs/spec/pay-together.md, phase 2): its words
// and who pays what; the first time in a group (who pays a share, the
// flats, shops or houses, the group's wallet); asking for a bill; the card in the group in each of its
// states; paying a share; the second yes with its PIN; what the asker
// chooses when not everyone has paid; the bill's page; the flats; and a
// reminder's link. Pictured light and dark.

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/route.dart';
import 'package:taskiem/chat/group_chat.dart';
import 'package:taskiem/chat/group_info.dart';
import 'package:taskiem/chat/people_live.dart';
import 'package:taskiem/chat/pin_pad.dart' show PinPadSheet;
import 'package:taskiem/chat/together.dart';
import 'package:taskiem/chat/together_ask.dart';
import 'package:taskiem/chat/together_page.dart';
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'groups_test.dart' show gm, groupApi, grp, hearLive, member;
import 'looks.dart';
import 'people_test.dart' show Api, answer, at, drain, phone, press, settle;
import 'support.dart' show loadFonts, typePin;
import 'you_pay_wallet_test.dart' show paysPayment;

const _people = [('me', 'Ngozi Eze'), ('p1', 'Musa Bello'), ('p2', 'Tunde Ade'), ('p3', 'Bisi Cole'), ('p4', 'Amina Yusuf'), ('p5', 'Sam Udo'), ('p6', 'Chidi Okafor')];

/// A bill as the server always sends it: 7 flats of ₦5,000 each (₦34,900
/// to the plumber and ₦100 for the bank); [paid] of them have paid, Musa
/// (Flat 1) first and the reader (Flat 2) second.
Map<String, dynamic> bill({
  String state = 'collecting',
  int paid = 3,
  int flats = 7,
  List<String> can = const ['pay', 'cant'],
  List<Map<String, dynamic>> yeses = const [],
  int yesNeeded = 2,
  bool mine = false,
  bool building = true,
  Map<String, dynamic>? gap,
  List<String> careful = const [],
  List<Map<String, dynamic>> back = const [],
  String? why,
  String? stuckWhy,
  String? waits,
  String? photo,
  bool meFirst = false,
  Map<String, dynamic>? payee,
  String called = 'Flat',
  String what = 'repair',
  String title = 'Water pump repair',
}) => {
  'id': 'b1',
  'group_id': 'g1',
  'message_id': 'm9',
  'photo_message_id': ?photo,
  'what': what,
  'title': title,
  'building': building,
  'total_kobo': flats * 500000,
  'amount_kobo': flats * 500000 - 10000,
  'fee_kobo': 10000,
  'paid_kobo': paid * 500000,
  'state': state,
  'why': ?why,
  'stuck_why': ?stuckWhy,
  'waits': ?waits,
  'created_at': '2026-11-17T09:20:00Z',
  'due_on': state == 'short' ? '2026-11-16' : '2026-11-20',
  'ends_at': ?(state == 'short' || state == 'waiting_yes' ? '2026-11-24T09:00:00Z' : null),
  'asker_id': mine ? 'me' : 'p1',
  'asked_by': mine ? 'You' : 'Musa Bello',
  'mine': mine,
  'more_days_left': 3,
  'payee': payee ?? {'kind': 'bank', 'name': 'SUNDAY OJO', 'bank': 'GTBank', 'last4': '6789', 'asker': false},
  'shares': [
    for (var i = 0; i < flats; i++)
      {
        'id': 's$i',
        'unit_id': 'u$i',
        'name': building ? '$called ${i + 1}' : _people[_at(i, meFirst)].$2,
        'people': [if (i < _people.length) {'person_id': _people[_at(i, meFirst)].$1, 'name': _people[_at(i, meFirst)].$2}],
        'round': 1,
        'amount_kobo': 500000,
        'state': i < paid ? 'paid' : 'asked',
        'mine': i < _people.length && _people[_at(i, meFirst)].$1 == 'me',
        if (i < paid) 'paid_at': '2026-11-17T0${i + 1}:10:00Z',
        if (i < paid) 'paid_by': i == 2 ? 'Musa Bello' : _people[_at(i, meFirst)].$2,
      },
  ],
  'yeses': yeses,
  'yes_needed': yesNeeded,
  'careful': careful,
  'back': back,
  'gap': ?gap,
  'can': can,
};

/// Musa is in the first flat; the reader in the second, or ([last]) the
/// last, so their share is still to pay.
int _at(int i, bool last) => last ? (i == _people.length - 1 ? 0 : (i + 1) % _people.length) : (i == 0 ? 1 : (i == 1 ? 0 : i));

Map<String, dynamic> units({bool? building = true, int n = 8, bool canEdit = true, bool onlyAdmins = false, Set<int> mine = const {1}, int taken = 4, String called = 'Flat'}) => {
  'building': building,
  'can_edit': canEdit,
  'only_admins_ask': onlyAdmins,
  'units': [
    if (building == true)
      for (var i = 0; i < n; i++)
        {
          'id': 'u$i',
          'label': '$called ${i + 1}',
          'mine': mine.contains(i),
          'people': [if (mine.contains(i)) {'person_id': 'me', 'name': 'Ngozi Eze'} else if (i < taken && i < _people.length) {'person_id': _people[_at(i, false)].$1, 'name': _people[_at(i, false)].$2}],
        },
  ],
};

Map<String, dynamic> money({bool open = true}) => {'available': true, 'open': open, 'bank_fee_kobo': 10000, 'name': ?(open ? 'Unity House' : null), 'suggested_name': ?(open ? null : 'Unity House')};

Map<String, dynamic> cardOf(String type, {String title = 'Pay together: Water pump repair', String sender = 'Musa Bello', bool mine = false, String at = '2026-11-17T09:20:00Z'}) => {
  ...gm('m9', body: title, sender: sender, senderId: 'p1', kind: 'card', at: at, mine: mine),
  'card': {'type': type, 'title': title, if (type == 'together') 'together_id': 'b1'},
};

/// Unity House, with the card [type] in it.
Api house({String type = 'together', Map<String, dynamic> Function()? now, Map<String, dynamic> Function()? flats, String role = 'member'}) {
  final api = groupApi(
    g: grp(name: 'Unity House', role: role, members: 7),
    messages: [
      gm('m1', body: 'Plumber is here. Pump is the problem, not the pipe', sender: 'Musa Bello', at: '2026-11-17T09:15:00Z'),
      if (type.isNotEmpty) cardOf(type, title: type == 'units' ? 'Which flat is yours?' : 'Pay together: Water pump repair'),
    ],
  );
  api.routes['GET /v1/me/groups/g1/members'] = (_) => {
    'members': [for (final (id, name) in _people) member(id, name, you: id == 'me', role: id == 'p1' || id == 'me' && role == 'admin' ? 'admin' : 'member')],
    'invited': <Object>[],
    'waiting': <Object>[],
  };
  api.routes['GET /v1/me/groups/g1/togethers/b1'] = (_) => {'together': (now ?? bill)()};
  api.routes['GET /v1/me/groups/g1/units'] = (_) => (flats ?? units)();
  api.routes['GET /v1/me/groups/g1/money'] = (_) => money();
  return api;
}

Future<GroupChatData> open(WidgetTester t, Api api, {PeopleLive? live}) async {
  TkField.debugHideCaret = true;
  final d = GroupChatData(api.auth(), 'g1', follow: false, now: () => at, live: live);
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: GroupChatScreen(data: d)));
  await settle(t);
  await settle(t);
  return d;
}

Together b(Map<String, dynamic> j) => Together.fromJson(j);

Future<void> type(WidgetTester t, String field, String words) async {
  await t.enterText(find.descendant(of: find.bySemanticsLabel(RegExp('^$field')), matching: find.byType(EditableText)).first, words);
  await settle(t);
}

void main() {
  setUpAll(loadFonts);

  group('the words', () {
    test('days, counts, each', () {
      final now = DateTime.parse('2026-11-17T23:30:00Z'); // the 18th in Lagos
      expect(togetherDay('2026-11-18', now), 'today');
      expect(togetherDay('2026-11-19', now), 'tomorrow');
      expect(togetherDay('2026-11-20', now), 'Friday');
      expect(togetherDay('2026-11-17', now), 'yesterday');
      expect(togetherDay('2027-01-08', now), '8 January');
      expect((togetherCount(1, 'flat'), togetherCount(7, 'shop'), togetherCount(1, ''), togetherCount(7, '')), ('1 flat', '7 shops', '1 person', '7 people'));
      // What they are called follows their names (unitsCalled on the server).
      expect([
        togetherPlace(['Flat 1', 'Flat 2', 'Boys’ quarters']),
        togetherPlace(['Shop 1', 'shop 2']),
        togetherPlace(['1', '2']),
        togetherPlace(['Flat 1', 'Shop 1']),
      ], ['flat', 'shop', 'place', 'place']);
      expect(togetherEach([500000, 500000]), '₦5,000 each');
      expect(togetherEach([500100, 500000]), 'about ₦5,000 each');
      expect(togetherEach([800000, 500000]), '');
      expect(togetherShort('Flat 12', ['Flat 1', 'Flat 12']), '12');
      expect(togetherShort('Musa Bello', ['Musa Bello', 'Ngozi Eze']), 'Musa');
    });

    test('shared in whole naira, the rest ₦1 each to the first, as the server does', () {
      expect(togetherSplit(10000, 3), [3400, 3300, 3300]);
      expect(togetherSplit(200, 3), isEmpty);
      final payers = togetherPayers(GroupUnits.fromJson(units(n: 3)), const []);
      const all = TogetherSplitting(inn: {'u0', 'u1', 'u2'});
      expect(all.of(payers, 10000).values, [3400, 3300, 3300]);
      expect(const TogetherSplitting(inn: {'u0'}).wrong(payers, 10000, true), 'It takes two or more to pay together.');
      expect(const TogetherSplitting(inn: {'u0', 'u1'}, typed: {'u0': 4000, 'u1': 5000}).wrong(payers, 10000, true), '₦10 more to share out.');
      expect(const TogetherSplitting(inn: {'u0', 'u1'}, typed: {'u0': 6000, 'u1': 5000}).wrong(payers, 10000, true), '₦10 too much.');
      expect(const TogetherSplitting(inn: {'u0', 'u1'}, typed: {'u0': 5000, 'u1': 5000}).wrong(payers, 10000, true), '');
    });

    test('a flat left out is not one of them; a part of the gap is the same flat', () {
      final j = bill(flats: 3, paid: 1);
      (j['shares'] as List)[2]['state'] = 'left_out';
      j['shares'] = [
        ...j['shares'] as List,
        {...(j['shares'] as List)[0] as Map<String, dynamic>, 'id': 's9', 'round': 2, 'state': 'asked', 'amount_kobo': 250000, 'paid_at': null, 'paid_by': null},
      ];
      final homes = togetherHomes(b(j));
      expect([for (final h in homes) (h.name, h.paid, h.kobo)], [('Flat 1', false, 750000), ('Flat 2', false, 500000)]);
      expect(homes.first.next!.id, 's9');
    });

    test('careful, and money coming back', () {
      expect(togetherCareful(b(bill(careful: ['not_contact', 'something_new']))), ['Musa Bello is not in your contacts. Be sure you know who is asking.']);
      Map<String, dynamic> back(String state, String reason) => {'amount_kobo': 500000, 'reason': reason, 'state': state, 'sent_at': null};
      expect(togetherBackWords(b(bill(back: [back('going', 'returned')])).back), '₦5,000 is on its way back to you.');
      expect(togetherBackWords(b(bill(back: [back('back', 'returned')])).back), '₦5,000 is back in your wallet.');
      expect(togetherBackWords(const []), '');
    });

    test('a reminder’s link is the group, with the bill', () {
      final r = youRouteOf('/you/groups/0192f9a0-0000-7000-8000-000000000001?pay=0192f9a0-0000-7000-8000-000000000002')!;
      expect((r.page, r.id, r.ref), (YouPage.group, '0192f9a0-0000-7000-8000-000000000001', '0192f9a0-0000-7000-8000-000000000002'));
    });
  });

  group('the card in the group', () {
    testWidgets('being collected: who has paid, and your share paid from your wallet', (t) async {
      phone(t, 900);
      var paid = 3;
      final api = house(now: () => bill(paid: paid, meFirst: true, can: paid < 7 ? ['pay', 'cant'] : []));
      api.routes['POST /v1/me/payments'] = (r) => answer({'payment': paysPayment('y1', {'kind': 'together', 'reference': 'b1', 'group_id': 'g1', 'title': 'Your share: Water pump repair'}, kobo: 500000, payee: 'Unity House')}, 201);
      api.routes['GET /v1/me/payments/y1'] = (_) => {'payment': paysPayment('y1', {'kind': 'together', 'reference': 'b1', 'group_id': 'g1', 'title': 'Your share: Water pump repair'}, kobo: 500000, payee: 'Unity House')};
      api.routes['POST /v1/me/payments/y1/confirm'] = (r) {
        if (api.body(r)['pin'] == null) return answer({'error': 'Confirm it with your PIN.', 'code': 'step_up', 'step_up': 'required', 'methods': ['pin', 'passkey'], 'pin_limit_kobo': 10000000}, 403);
        paid = 7;
        return answer({'payment': paysPayment('y1', {'kind': 'together', 'reference': 'b1', 'group_id': 'g1', 'title': 'Your share: Water pump repair'}, status: 'paid', kobo: 500000, payee: 'Unity House')}, 200);
      };
      await open(t, api);
      expect(find.text('Water pump repair'), findsOneWidget);
      expect(find.text('Musa Bello asked · by Friday'), findsOneWidget);
      expect(find.text('3 of 7 paid'), findsOneWidget);
      expect(find.text('₦20,000 left'), findsOneWidget);
      await looks(t, 'together-card');
      await press(t, find.text('Pay my ₦5,000'));
      final sent = api.body(api.sent('POST', '/v1/me/payments').single);
      expect(sent['together'], {'group_id': 'g1', 'id': 'b1', 'unit_id': 'u6'});
      expect(sent['amount_kobo'], 500000);
      expect(find.textContaining('Kept apart for this alone'), findsOneWidget);
      expect(find.text('SUNDAY OJO'), findsWidgets);
      await looks(t, 'together-pay');
      await press(t, find.textContaining('Pay ₦5,000').last);
      await typePin(t, '1234');
      await settle(t);
      await drain(t);
    });

    testWidgets('a live event changes it at once', (t) async {
      phone(t, 900);
      final api = house();
      final live = PeopleLive(api.auth().transport);
      await open(t, api, live: live);
      hearLive(live, 'together', {'together': bill(paid: 7, state: 'done', can: [])});
      await settle(t);
      expect(find.text('Paid'), findsOneWidget);
      expect(find.text('SUNDAY OJO has been paid.'), findsOneWidget);
      await looks(t, 'together-done');
      await drain(t);
      live.dispose();
    });

    testWidgets('all paid: the second yes, with your PIN', (t) async {
      phone(t, 900);
      var said = false;
      final musa = {'person_id': 'p1', 'name': 'Musa Bello', 'yes': true, 'at': '2026-11-17T10:12:00Z', 'mine': false};
      Map<String, dynamic> now() => said
          ? bill(state: 'sending', paid: 7, yeses: [musa, {...musa, 'person_id': 'me', 'mine': true}], yesNeeded: 0, can: [])
          : bill(state: 'waiting_yes', paid: 7, yeses: [musa], yesNeeded: 1, can: ['yes', 'no'], photo: 'm1');
      final api = house(now: now);
      api.routes['POST /v1/me/groups/g1/togethers/b1/yes'] = (r) {
        if (api.body(r)['pin'] == null) return answer({'error': 'Confirm your yes with your PIN.', 'code': 'step_up', 'step_up': 'required', 'methods': ['pin']}, 403);
        said = true;
        return {'together': now()};
      };
      await open(t, api);
      expect(find.text('Send to SUNDAY OJO?'), findsOneWidget);
      expect(find.text('Waiting for you'), findsOneWidget);
      await looks(t, 'together-yes');
      await press(t, find.text('Agree and send'));
      expect(find.byType(PinPadSheet), findsOneWidget);
      await typePin(t, '1234');
      await settle(t);
      expect(api.body(api.sent('POST', '/v1/me/groups/g1/togethers/b1/yes').last), {'yes': true, 'pin': '1234'});
      expect(find.text('On its way to SUNDAY OJO.'), findsOneWidget);
      await drain(t);
    });

    testWidgets('a building of 20: seven faces, and how many more', (t) async {
      phone(t, 900);
      await open(t, house(now: () => bill(flats: 20, paid: 5)));
      expect(find.text('+13'), findsOneWidget);
      expect(find.text('5 of 20 paid'), findsOneWidget);
      await drain(t);
    });

    testWidgets('asked before you joined: said, with nothing to press', (t) async {
      phone(t, 900);
      final api = house();
      api.routes['GET /v1/me/groups/g1/togethers/b1'] = (_) => answer({'error': 'Not here.'}, 404);
      await open(t, api);
      expect(find.text('Asked before you joined'), findsOneWidget);
      expect(find.text('See everyone'), findsNothing);
      await drain(t);
    });

    testWidgets('which flat is yours?', (t) async {
      phone(t, 900);
      var mine = <int>{};
      final api = house(type: 'units', flats: () => units(mine: mine));
      api.routes['PUT /v1/me/groups/g1/units/mine'] = (r) {
        mine = {2};
        return units(mine: mine);
      };
      await open(t, api);
      expect(find.text('Which flat is yours?'), findsOneWidget);
      await press(t, find.bySemanticsLabel(RegExp('^Flat 3,')));
      await looks(t, 'together-units');
      await press(t, find.text('Done'));
      expect(api.calls.where((r) => r.method == 'PUT').map((r) => (r.url.path, api.body(r)['unit_ids'])).single.$2, ['u2']);
      await drain(t);
    });
  });

  group('asking', () {
    testWidgets('the first time: a building, its flats, the group’s wallet, then the bill', (t) async {
      phone(t, 900);
      var opened = false;
      final api = house(type: '');
      api.routes['GET /v1/me/groups/g1/money'] = (_) => money(open: opened);
      api.routes['POST /v1/me/groups/g1/money'] = (r) {
        opened = true;
        return answer(money(), 201);
      };
      api.routes['PUT /v1/me/groups/g1/units'] = (_) => units(n: 7, taken: 1);
      api.routes['POST /v1/me/groups/g1/togethers'] = (_) => answer({'together': bill(mine: true, paid: 0)}, 201);
      api.routes['GET /v1/me/payments/banks'] = (_) => {'banks': [{'code': '058', 'name': 'Guaranty Trust Bank', 'likely': true}], 'from': 'iswallet/taskiem'};
      api.routes['POST /v1/me/payments/name-check'] = (_) => {'banks': [{'bank_code': '058', 'bank_name': 'Guaranty Trust Bank', 'account_name': 'SUNDAY OJO'}], 'account': '••6789'};
      await open(t, api);
      await press(t, find.bySemanticsLabel('Chat tools'));
      await press(t, find.text('Pay together'));
      expect(find.text('Who pays a share?'), findsOneWidget);
      // Nothing is picked for them.
      await press(t, find.text('Continue'));
      expect(find.text('Who pays a share?'), findsOneWidget);
      await press(t, find.bySemanticsLabel(RegExp('^Each flat, shop or house')));
      await looks(t, 'together-building');
      await press(t, find.text('Continue'));
      await press(t, find.bySemanticsLabel('One more flat'));
      await press(t, find.bySemanticsLabel(RegExp('^Flat 2,')));
      await looks(t, 'together-flats');
      await press(t, find.text('Continue'));
      expect(find.text('Open the group’s wallet'), findsOneWidget);
      await type(t, 'Your email', 'ngozi@example.com');
      await looks(t, 'together-wallet');
      await press(t, find.text('Open it'));
      expect(api.body(api.sent('POST', '/v1/me/groups/g1/money').single), {'name': 'Unity House', 'email': 'ngozi@example.com'});
      final put = api.body(api.sent('PUT', '/v1/me/groups/g1/units').single);
      expect(put['mine'], [1]);
      expect((put['building'], (put['units'] as List).length), (true, 7));

      // The bill.
      expect(find.text('Ask 7 flats'), findsOneWidget);
      await type(t, 'How much altogether', '34900');
      await type(t, 'What it is', 'Water pump repair');
      expect(find.text('7 flats, ₦5,000 each'), findsOneWidget);
      await press(t, find.text('A bank account, or someone here'));
      await type(t, 'Account number', '0123456789');
      await press(t, find.text('Choose the bank'));
      await press(t, find.text('Guaranty Trust Bank').last);
      expect(find.text('SUNDAY OJO'), findsOneWidget);
      await looks(t, 'together-to');
      await press(t, find.text('Done'));
      await looks(t, 'together-ask');
      await press(t, find.text('7 flats, ₦5,000 each'));
      await press(t, find.bySemanticsLabel(RegExp('^Flat 6')).first);
      expect(find.text('6 of 7 flats'), findsOneWidget);
      await looks(t, 'together-who');
      await press(t, find.bySemanticsLabel(RegExp('^Flat 6')).first);
      await press(t, find.text('Done'));
      await press(t, find.text('Ask 7 flats'));
      final r = api.sent('POST', '/v1/me/groups/g1/togethers').single;
      expect(api.body(r), {'what': 'repair', 'title': 'Water pump repair', 'amount_kobo': 3490000, 'due_on': '2026-11-24', 'payee': {'bank_code': '058', 'account_number': '0123456789'}});
      expect(r.headers['Idempotency-Key'] ?? r.headers['idempotency-key'], isNotEmpty);
      await drain(t);
    });

    testWidgets('friends: each person, and a trip', (t) async {
      phone(t, 900);
      final api = house(type: '');
      api.routes['GET /v1/me/groups/g1/units'] = (_) => units(building: null);
      api.routes['PUT /v1/me/groups/g1/units'] = (_) => units(building: false);
      await open(t, api);
      await press(t, find.bySemanticsLabel('Chat tools'));
      await press(t, find.text('Pay together'));
      await press(t, find.bySemanticsLabel(RegExp('^Each person')));
      await press(t, find.text('Continue'));
      expect(api.body(api.sent('PUT', '/v1/me/groups/g1/units').single)['building'], false);
      // Nobody reads "flat", and what friends pay for comes first.
      expect(find.text('Ask 7 people'), findsOneWidget);
      expect(find.textContaining(RegExp('flat', caseSensitive: false)), findsNothing);
      await press(t, find.text('Trip'));
      expect(find.text('Bus to Badagry'), findsOneWidget);
      await looks(t, 'together-trip');
      await drain(t);
    });

    testWidgets('a market line: shops all the way', (t) async {
      phone(t, 900);
      final api = house(now: () => bill(state: 'waiting_yes', paid: 7, called: 'Shop', what: 'security', title: 'Security for November', can: const []), flats: () => units(called: 'Shop'));
      final d = await open(t, api);
      expect(find.text('All 7 shops paid'), findsOneWidget);
      expect(find.text('Each shop paid'), findsOneWidget);
      expect(find.textContaining(RegExp('flat', caseSensitive: false)), findsNothing);
      await looks(t, 'together-shops');
      expect(togetherPlacesTitle(d.togethers.units ?? GroupUnits.fromJson(units(called: 'Shop'))), 'Shops');
      await drain(t);
    });

    testWidgets('refused words stay in the sheet', (t) async {
      phone(t, 900);
      final api = house(type: '');
      await open(t, api);
      await press(t, find.bySemanticsLabel('Chat tools'));
      await press(t, find.text('Pay together'));
      await press(t, find.text('Ask 8 flats'));
      expect(find.text('Say how much, like 35,000.'), findsOneWidget);
      await drain(t);
    });
  });

  group('not complete, and the page', () {
    testWidgets('the asker chooses; the group sees it', (t) async {
      phone(t, 900);
      var state = 'short';
      Map<String, dynamic> now() => bill(state: state, mine: true, paid: 5, can: state == 'short' ? ['more_days', 'share_gap', 'give_back', 'cancel'] : ['remind', 'cancel'], gap: {'kobo': 1000000, 'each_kobo': 200000, 'payers': 5, 'units': 2});
      final api = house(now: now);
      api.routes['POST /v1/me/groups/g1/togethers/b1/choose'] = (_) {
        state = 'collecting';
        return {'together': now()};
      };
      await open(t, api);
      expect(find.text('Not complete'), findsOneWidget);
      await press(t, find.text('Choose what to do'));
      expect(find.text('₦10,000 short'), findsOneWidget);
      expect(find.textContaining('₦2,000 more from each of the 5'), findsOneWidget);
      await looks(t, 'together-short');
      await press(t, find.text('Give it 2 more days'));
      expect(api.body(api.sent('POST', '/v1/me/groups/g1/togethers/b1/choose').single), {'choice': 'more_days'});
      await press(t, find.text('See everyone'));
      expect(find.text('5 of 7 flats have paid'), findsOneWidget);
      expect(find.text('Remind 2 flats'), findsOneWidget);
      await t.pump(const Duration(seconds: 5));
      await looks(t, 'together-page');
      await drain(t);
    });

    testWidgets('no wallet sheet, no menu for one it is not theirs to change', (t) async {
      phone(t, 900);
      final api = house(now: () => bill(paid: 7, state: 'returned', why: 'cancelled', can: [], back: [{'amount_kobo': 500000, 'reason': 'returned', 'state': 'back', 'sent_at': '2026-11-17T10:00:00Z'}]));
      await open(t, api);
      expect(find.text('Given back'), findsOneWidget);
      expect(find.text('₦5,000 is back in your wallet.'), findsOneWidget);
      await press(t, find.text('See everyone'));
      expect(find.byType(TogetherPage), findsOneWidget);
      await drain(t);
    });
  });

  testWidgets('the flats, from the group’s info: one renamed by an admin', (t) async {
    phone(t, 1500);
    final api = house(role: 'admin');
    api.routes['PUT /v1/me/groups/g1/units'] = (_) => units();
    final d = GroupChatData(api.auth(), 'g1', follow: false, now: () => at);
    await d.open();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: GroupInfoScreen(data: d)));
    await settle(t);
    await press(t, find.text('Flats'));
    expect(find.text('Flat 8'), findsOneWidget);
    await looks(t, 'together-flats-page');
    await press(t, find.text('Flat 8'));
    await press(t, find.text('Change its name'));
    await t.enterText(find.byType(EditableText).last, 'Boys’ quarters');
    await settle(t);
    await press(t, find.text('Save'));
    final put = api.body(api.sent('PUT', '/v1/me/groups/g1/units').single);
    expect(((put['units'] as List).last as Map)['label'], 'Boys’ quarters');
    expect(((put['units'] as List).last as Map)['id'], 'u7');
    await drain(t);
  });

  // Large text on a small phone: nothing of it overflows.
  for (final scale in [1.3, 2.0]) {
    testWidgets('at 360 px with text ×$scale', (t) async {
      phone(t, 1600);
      t.view.physicalSize = Size(360 * t.view.devicePixelRatio, t.view.physicalSize.height);
      t.platformDispatcher.textScaleFactorTestValue = scale;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      var now = bill(paid: 5, flats: 12, meFirst: true);
      final api = house(now: () => now);
      final live = PeopleLive(api.auth().transport);
      await open(t, api, live: live);
      expect(t.takeException(), isNull);
      for (final n in [
        bill(state: 'waiting_yes', paid: 7, yeses: [{'person_id': 'p1', 'name': 'Musa Bello', 'yes': true, 'at': '2026-11-17T10:12:00Z', 'mine': false}], yesNeeded: 1, can: ['yes', 'no'], photo: 'm1'),
        bill(state: 'done', paid: 7, can: []),
        bill(state: 'short', mine: true, paid: 5, can: ['more_days', 'share_gap', 'give_back', 'cancel'], gap: {'kobo': 1000000, 'each_kobo': 200000, 'payers': 5, 'units': 2}),
      ]) {
        now = n;
        hearLive(live, 'together', {'together': n});
        await settle(t);
        expect(t.takeException(), isNull, reason: '${n['state']}');
      }
      await press(t, find.text('Choose what to do'));
      expect(t.takeException(), isNull);
      await press(t, find.bySemanticsLabel('Close').last);
      await press(t, find.text('See everyone'));
      expect(t.takeException(), isNull);
      await drain(t);
      live.dispose();
    });
  }
}
