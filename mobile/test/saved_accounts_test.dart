import 'dart:async';

import 'package:flutter/widgets.dart' show EditableText;
// Saved accounts (saved objects S0; lib/chat/saved_accounts.dart): a
// business's list, saving one with the bank's name shown first, changing
// one with a passkey, the step to open a Taskiem wallet, and a person's own
// number shown with a passkey.

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/chat/groups.dart' show choiceMatches;
import 'package:taskiem/chat/saved_accounts.dart';
import 'package:taskiem/kit/sheet.dart' show TkKitField;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, conversation, drain, phone, press, settle, typeIn;
import 'passkey_test.dart' show FakePasskeys;
import 'support.dart' show loadFonts, snap;

Map<String, dynamic> saved(String id, String name, String title, String hint, {String owner = 'business', String? checkedName, String? problem}) => {
  'id': id,
  'owner': owner,
  'name': name,
  'title': title,
  'kind': 'bank_account',
  'hint': hint,
  'details': {'bank_name': 'Guaranty Trust Bank', 'bank_code': '000013', 'code_from': 'iswallet/taskiem', 'account_number': '••${hint.substring(hint.length - 4)}'},
  'check': {
    'state': checkedName == null ? 'unchecked' : 'checked',
    'account_name': checkedName,
    'via': checkedName == null ? null : 'iswallet/taskiem',
    'at': checkedName == null ? null : '2026-11-20T10:00:00Z',
    'problem': problem,
  },
  'to_change': true,
  'created_at': '2026-11-20T10:00:00Z',
  'updated_at': '2026-11-20T10:00:00Z',
};

const _wallet = {
  'connected': {'channel': 'iswallet/taskiem', 'name': 'Your Taskiem wallet', 'wallet': true},
  'owner': true,
};

Api business({Map<String, dynamic> provider = _wallet}) {
  final api = conversation(c: chat());
  final list = [
    saved('s1', 'bayo', 'Bayo (rice)', 'GTBank ••6789', checkedName: 'BAYO ADEWALE'),
    saved('s2', 'landlord', 'Landlord', 'Zenith Bank ••1111', problem: 'Your Taskiem wallet does not list Zenith Bank by that name: choose the bank again from its list to check the name.'),
  ];
  api.routes['GET /v1/saved'] = (_) => {'saved': list, 'limit': 2000, 'can_check': false};
  api.routes['GET /v1/saved/provider'] = (_) => provider;
  api.routes['GET /v1/banks'] = (_) => {
    'banks': [
      {'code': '000014', 'name': 'Access Bank'},
      {'code': '000009', 'name': 'Citibank Nigeria'},
      {'code': '000010', 'name': 'Ecobank Nigeria'},
      {'code': '000007', 'name': 'Fidelity Bank'},
      {'code': '000016', 'name': 'First Bank of Nigeria'},
      {'code': '000003', 'name': 'First City Monument Bank'},
      {'code': '000013', 'name': 'Guaranty Trust Bank'},
      {'code': '090267', 'name': 'Kuda Microfinance Bank'},
      {'code': '000015', 'name': 'Zenith Bank'},
    ],
    'from': 'iswallet/taskiem',
  };
  api.routes['POST /v1/name-check'] = (_) => {'account_name': 'ADA OBI STORES', 'via': 'iswallet/taskiem'};
  api.routes['POST /v1/saved'] = (r) {
    final b = api.body(r);
    final x = saved('s3', b['name'] as String, b['title'] as String, 'GTBank ••4321', checkedName: 'ADA OBI STORES');
    list.add(x);
    return answer({'saved': x}, 201);
  };
  api.routes['POST /v1/saved/step-up/options'] = (_) => {'publicKey': {'challenge': 'abc', 'rpId': 'taskiem.test'}};
  api.routes['PUT /v1/saved/s1'] = (r) => {'saved': saved('s1', 'bayo', 'Bayo (rice)', 'GTBank ••0000', checkedName: 'BAYO ADEWALE')};
  return api;
}

Finder field(String label) => find.ancestor(of: find.text(label), matching: find.byType(TkKitField));

/// A page's note, in its About, opened from its ⋯ and put away again.
Future<void> inAbout(WidgetTester t, String words) async {
  await press(t, find.bySemanticsLabel('More'));
  await press(t, find.text('About this page'));
  expect(find.text(words), findsOneWidget);
  await press(t, find.text('Done'));
}

void main() {
  setUpAll(loadFonts);

  testWidgets('the other kinds: saved through the chooser, filtered by kind, changed with no passkey', (t) async {
    phone(t);
    final api = conversation(c: chat());
    final list = <Map<String, dynamic>>[
      {
        ...saved('w1', 'warehouse', 'Our warehouse', 'Yaba'),
        'kind': 'place',
        'details': {'line': '12 Herbert Macaulay Way', 'area': 'Yaba'},
        'check': {'state': 'none', 'account_name': null, 'via': null, 'at': null, 'problem': null},
      },
      saved('s1', 'bayo', 'Bayo (rice)', 'GTBank ••6789', checkedName: 'BAYO ADEWALE'),
    ];
    api.routes['GET /v1/saved'] = (_) => {'saved': list, 'limit': 2000, 'can_check': false};
    api.routes['GET /v1/saved/provider'] = (_) => _wallet;
    api.routes['POST /v1/saved'] = (r) {
      final b = api.body(r);
      final x = {
        ...saved('t1', b['name'] as String, b['title'] as String, '2 lines of text'),
        'kind': b['kind'],
        'details': b['details'],
        'check': {'state': 'none', 'account_name': null, 'via': null, 'at': null, 'problem': null},
      };
      list.add(x);
      return answer({'saved': x}, 201);
    };
    api.routes['PUT /v1/saved/w1'] = (r) => {'saved': list.first};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    // Two kinds: a filter; a place has no check pill.
    expect(find.text('Places'), findsOneWidget);
    expect(find.text('Checked'), findsOneWidget);
    await press(t, find.text('Places'));
    expect(find.text('Bayo (rice)'), findsNothing);
    expect(find.text('Our warehouse'), findsOneWidget);
    await press(t, find.text('All'));

    await press(t, find.text('Save something'));
    await press(t, find.text('A text'));
    await press(t, find.text('Save'));
    expect(find.text('Give it a short name to call it up by, like @mum or @bayo.'), findsOneWidget);
    await typeIn(t, field('Name to call it up by'), 'bank-details');
    await typeIn(t, field('Title'), 'Our bank details');
    await press(t, find.text('Save'));
    expect(find.text('Write the text.'), findsOneWidget);
    await typeIn(t, field('The text'), 'Pay to Bola Stores\nGTBank 0123456789');
    await press(t, find.text('Save'));
    expect(api.body(api.sent('POST', '/v1/saved').last), {
      'details': {'body': 'Pay to Bola Stores\nGTBank 0123456789'},
      'kind': 'text',
      'name': 'bank-details',
      'title': 'Our bank details',
    });
    expect(find.text('Our bank details'), findsOneWidget);

    // A place changed field by field, no passkey asked.
    await press(t, find.text('Our warehouse'));
    expect(find.bySemanticsLabel('Show the number'), findsNothing);
    await press(t, find.text('Change'));
    await typeIn(t, field('Landmark (optional)'), 'by the blue gate');
    await press(t, find.text('Save'));
    final body = api.body(api.sent('PUT', '/v1/saved/w1').last);
    expect((body['details'] as Map)['landmark'], 'by the blue gate');
    expect((body['details'] as Map)['phone'], isNull);
    expect(body.containsKey('passkey'), isFalse);
    expect(api.sent('POST', '/v1/saved/step-up/options'), isEmpty);
    await drain(t);
  });

  test('a search finds choices by the start of their words', () {
    expect(choiceMatches('Guaranty Trust Bank', 'guar'), isTrue);
    expect(choiceMatches('First City Monument Bank', 'first city'), isTrue);
    expect(choiceMatches('GTBank', 'gtb'), isTrue);
    expect(choiceMatches('Kuda Microfinance Bank', 'fi'), isFalse);
    expect(choiceMatches('Zenith Bank', ''), isTrue);
    expect(choiceMatches('Zenith Bank', 'acc'), isFalse);
  });

  testWidgets('a business’s saved accounts, and saving one with the bank’s name shown first', (t) async {
    phone(t);
    final api = business();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    expect(find.text('Bayo (rice)'), findsOneWidget);
    expect(find.text('Checked'), findsOneWidget);
    expect(find.text('Not checked'), findsOneWidget);
    expect(find.text('Names are checked with the bank through your Taskiem wallet.'), findsNothing, reason: 'in About');
    await inAbout(t, 'Names are checked with the bank through your Taskiem wallet.');
    expect(find.text('Check names with the bank'), findsNothing);
    // Why the landlord's name is not checked, on its actions.
    await press(t, find.text('Landlord'));
    expect(find.textContaining('does not list Zenith Bank by that name'), findsOneWidget);
    await t.tapAt(const Offset(5, 5));
    await settle(t);
    await looks(t, 'saved');

    await press(t, find.text('Save something'));
    await press(t, find.text('A bank account'));
    await press(t, find.text('Save account'));
    expect(find.text('Give it a short name to call it up by, like @mum or @bayo.'), findsOneWidget);
    await typeIn(t, field('Name to call it up by'), '@Ada Obi');
    await typeIn(t, field('Title'), 'Ada Obi Stores');
    // The wallet lists many banks: a search narrows them.
    await press(t, find.text('Choose the bank'));
    expect(find.text('Zenith Bank'), findsOneWidget);
    await typeIn(t, find.bySemanticsLabel('Find the bank: guaranty, kuda…').last, 'guar');
    expect(find.text('Zenith Bank'), findsNothing);
    expect(find.text('Access Bank'), findsNothing);
    await press(t, find.text('Guaranty Trust Bank').last);
    await typeIn(t, field('Account number'), '0123454321');
    await settle(t);
    expect(find.textContaining('ADA OBI STORES'), findsOneWidget);
    expect(api.body(api.sent('POST', '/v1/name-check').last), {'account_number': '0123454321', 'bank_code': '000013', 'bank_name': 'Guaranty Trust Bank', 'code_from': 'iswallet/taskiem'});
    await press(t, find.text('Save account'));
    expect(api.body(api.sent('POST', '/v1/saved').last), {
      'account_number': '0123454321',
      'bank_code': '000013',
      'bank_name': 'Guaranty Trust Bank',
      'code_from': 'iswallet/taskiem',
      'kind': 'bank_account',
      'name': 'ada-obi',
      'note': '',
      'title': 'Ada Obi Stores',
    });
    expect(find.text('Ada Obi Stores'), findsOneWidget);
    await drain(t);
  });

  testWidgets('changing an account asks for a passkey for that account; a title alone does not', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys();
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = business();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    await press(t, find.text('Bayo (rice)'));
    await press(t, find.text('Change'));
    // The saved bank, found again in the wallet's list.
    expect(find.text('Guaranty Trust Bank'), findsOneWidget);
    await typeIn(t, field('Account number'), '0123450000');
    expect(find.text('Changing the account asks for your passkey'), findsOneWidget);
    await press(t, find.text('Save changes'));
    expect(api.body(api.sent('POST', '/v1/saved/step-up/options').last), {'operation': 'saved.change', 'target': 's1'});
    expect(fake.asked, hasLength(1));
    final body = api.body(api.sent('PUT', '/v1/saved/s1').last);
    expect(body['account_number'], '0123450000');
    expect(body['passkey'], isA<Map<String, dynamic>>());

    await press(t, find.text('Bayo (rice)'));
    await press(t, find.text('Change'));
    await typeIn(t, field('Title'), 'Bayo Rice');
    await press(t, find.text('Save changes'));
    expect(api.sent('POST', '/v1/saved/step-up/options'), hasLength(1));
    final title = api.body(api.sent('PUT', '/v1/saved/s1').last);
    expect(title.containsKey('passkey'), isFalse);
    expect(title.containsKey('account_number'), isFalse);
    expect(title['title'], 'Bayo Rice');
    await drain(t);
  });

  testWidgets('an owner with no payments account opens a Taskiem wallet from Saved; staff are not offered it', (t) async {
    phone(t);
    final api = business(provider: {
      'connected': null,
      'owner': true,
      'wallet': {'available': true, 'plan': true},
      'providers': [
        {'id': 'paystack', 'name': 'Paystack'},
        {'id': 'anchor', 'name': 'Anchor'},
      ],
    });
    api.routes['GET /v1/settings/receive-money'] = (_) => {'on': false, 'default_owner_type': 'client_end_business'};
    api.routes['POST /v1/settings/receive-money'] = (_) => answer({'on': true}, 201);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    expect(find.text('Check names with the bank'), findsOneWidget);
    expect(find.text('Paystack, Anchor'), findsOneWidget);
    // The save form says the name is not checked until one is connected.
    await press(t, find.text('Save something'));
    await press(t, find.text('A bank account'));
    expect(find.text('The bank’s name is not checked yet'), findsOneWidget);
    await t.tapAt(const Offset(5, 5));
    await settle(t);
    await press(t, find.text('Open a Taskiem wallet'));
    await press(t, find.text('Open my wallet'));
    expect(find.text('Give your business email and the director’s 11-digit BVN.'), findsOneWidget);
    await typeIn(t, field('Your business email'), 'ada@obi.test');
    await typeIn(t, field('The director’s BVN'), '22212345678');
    // Whose money it will hold is asked, as on the web: chosen once.
    expect(find.text('Whose money will it hold?'), findsOneWidget);
    await press(t, find.text('Other people’s money too, such as school fees'));
    await snap(t, 'open-wallet');
    await press(t, find.text('Open my wallet'));
    expect(api.body(api.sent('POST', '/v1/settings/receive-money').last), {'owner_type': 'client_end_user_business', 'business_email': 'ada@obi.test', 'bvn': '22212345678'});
    await drain(t);

    final staff = business(provider: {'connected': null, 'owner': false});
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: staff.auth(personal: false), mine: false)));
    await settle(t);
    expect(find.text('Check names with the bank'), findsNothing);
    expect(find.text('Save something'), findsNothing);
    expect(find.text('The business’s owners and admins add and change them.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a form put away while it saves: the list reads again, or says what went wrong', (t) async {
    phone(t);
    final api = conversation(c: chat());
    final list = <Map<String, dynamic>>[saved('s1', 'bayo', 'Bayo (rice)', 'GTBank ••6789')];
    api.routes['GET /v1/me/saved'] = (_) => {'saved': list, 'limit': 500};
    late Completer<Object> gate;
    api.routes['POST /v1/me/saved'] = (_) => gate.future;
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    Future<void> saveAndLeave(String name) async {
      gate = Completer<Object>();
      await press(t, find.text('Save something'));
      await press(t, find.text('A text'));
      await typeIn(t, field('Name to call it up by'), name);
      await typeIn(t, field('Title'), 'Our $name');
      await typeIn(t, field('The text'), 'Open 9 to 5');
      await press(t, find.text('Save'));
      await t.tapAt(const Offset(5, 5));
      await settle(t);
      expect(find.text('The text'), findsNothing);
    }

    await saveAndLeave('hours');
    final x = {...saved('t1', 'hours', 'Our hours', '1 line of text', owner: 'mine'), 'kind': 'text', 'details': {'body': 'Open 9 to 5'}};
    list.add(x);
    gate.complete(answer({'saved': x}, 201));
    await settle(t);
    expect(find.text('Our hours'), findsOneWidget);

    await saveAndLeave('menu');
    gate.complete(answer({'error': 'taken', 'name_taken': true}, 409));
    await settle(t);
    expect(find.text('That name is taken: choose another.'), findsOneWidget);
    await drain(t);
  });

  testWidgets('the list came: what is asked after it may fail without saying the list did not load', (t) async {
    phone(t);
    final api = business();
    final list = api.routes['GET /v1/saved']!;
    api.routes['GET /v1/saved'] = (r) => {...list(r)! as Map<String, dynamic>, 'can_check': true};
    api.routes['GET /v1/saved/provider'] = (_) => answer({'error': 'Not now'}, 503);
    api.routes['POST /v1/saved/check'] = (_) => answer({'error': 'Not now'}, 503);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(permissions: ['saved.manage'], personal: false), mine: false)));
    await settle(t);
    expect(find.text('Bayo (rice)'), findsOneWidget);
    expect(find.text('Not now'), findsNothing);
    await drain(t);
  });

  testWidgets('a person’s own: private, and the number shown in full with a passkey', (t) async {
    phone(t);
    final was = passkeys;
    final fake = FakePasskeys();
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = conversation(c: chat());
    api.routes['GET /v1/me/saved'] = (_) => {'saved': [saved('m1', 'mum', 'Mum', 'GTBank ••2222', owner: 'mine')], 'limit': 500};
    api.routes['POST /v1/me/saved/step-up/options'] = (_) => {'publicKey': {'challenge': 'abc', 'rpId': 'taskiem.test'}};
    api.routes['POST /v1/me/saved/m1/reveal'] = (_) => {'account_number': '0123452222'};
    await t.pumpWidget(TaskiemApp(mode: TkMode.dark, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    expect(find.text('Only you see these. No business you work in sees this list.'), findsNothing, reason: 'in About');
    await inAbout(t, 'Only you see these. No business you work in sees this list.');
    expect(api.sent('GET', '/v1/saved/provider'), isEmpty);
    await press(t, find.text('Mum'));
    await press(t, find.bySemanticsLabel('Show the number'));
    expect(api.body(api.sent('POST', '/v1/me/saved/step-up/options').last), {'operation': 'saved.reveal', 'target': 'm1'});
    expect(find.text('0123 452 222'), findsOneWidget);
    await drain(t);
  });

  testWidgets('kinds of one’s own: a car with its chassis number hidden, shown with a passkey; a kind made from a starter; a car saved', (t) async {
    phone(t, 1200);
    final was = passkeys;
    final fake = FakePasskeys();
    passkeys = fake;
    addTearDown(() => passkeys = was);
    final api = conversation(c: chat());
    final car = {
      'id': 'k1',
      'name': 'Car',
      'count': 1,
      'fields': [
        {'key': 'plate_number', 'label': 'Plate number', 'type': 'text', 'required': true, 'sensitive': false, 'never_share': false},
        {'key': 'insurance_due', 'label': 'Insurance due', 'type': 'date', 'required': false, 'sensitive': false, 'never_share': false},
        {'key': 'chassis_number', 'label': 'Chassis number', 'type': 'text', 'required': false, 'sensitive': true, 'never_share': true},
      ],
      'created_at': '2026-11-20T10:00:00Z',
      'updated_at': '2026-11-20T10:00:00Z',
    };
    final kinds = <Map<String, dynamic>>[car];
    final list = <Map<String, dynamic>>[
      saved('m1', 'mum', 'Mum', 'GTBank ••2222', owner: 'mine'),
      {
        ...saved('v1', 'van', 'Delivery van', 'LND 123 XY · 3 Mar 2027', owner: 'mine'),
        'kind': 'custom',
        'kind_id': 'k1',
        'kind_name': 'Car',
        'values': {'plate_number': 'LND 123 XY', 'insurance_due': '2027-03-03', 'chassis_number': '••3456'},
        'details': <String, dynamic>{},
        'check': {'state': 'none', 'account_name': null, 'via': null, 'at': null, 'problem': null},
      },
    ];
    api.routes['GET /v1/me/saved'] = (_) => {'saved': list, 'limit': 500};
    api.routes['GET /v1/me/saved-kinds'] = (_) => {
      'kinds': kinds,
      'starters': [
        {'name': 'Car', 'fields': car['fields']},
        {
          'name': 'Pet',
          'fields': [
            {'key': 'breed', 'label': 'Breed', 'type': 'text'},
            {'key': 'vets_phone', 'label': 'Vet’s phone', 'type': 'phone'},
          ],
        },
      ],
      'limit': 40,
      'to_change': true,
    };
    api.routes['POST /v1/me/saved-kinds'] = (r) {
      final k = {...api.body(r), 'id': 'k2', 'count': 0, 'created_at': '2026-11-20T10:00:00Z', 'updated_at': '2026-11-20T10:00:00Z'};
      kinds.add(k);
      return answer({'kind': k}, 201);
    };
    api.routes['POST /v1/me/saved'] = (r) => answer({'saved': list.last}, 201);
    api.routes['POST /v1/me/saved/step-up/options'] = (_) => {'publicKey': {'challenge': 'abc', 'rpId': 'taskiem.test'}};
    api.routes['POST /v1/me/saved/v1/reveal'] = (_) => {'values': {'chassis_number': 'JTDBR32E720123456'}};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    expect(find.text('Car'), findsWidgets, reason: 'the filter and the kinds');
    expect(find.text('Your own kinds'), findsOneWidget);
    expect(find.text('3 fields · 1 saved'), findsOneWidget);
    await looks(t, 'saved-kinds');

    // Hidden until a passkey: then in full.
    await press(t, find.text('Delivery van'));
    expect(find.text('••••••3456'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Show the chassis number'));
    expect(api.body(api.sent('POST', '/v1/me/saved/step-up/options').last), {'operation': 'saved.reveal', 'target': 'v1'});
    expect(find.text('JTDBR32E720123456'), findsOneWidget);
    expect(find.text('3 Mar 2027'), findsOneWidget);
    await t.tapAt(const Offset(5, 5));
    await settle(t);

    // A kind made from a starter: Car is made already, so Pet is offered.
    await press(t, find.text('Make a kind'));
    expect(find.text('Pet'), findsOneWidget);
    await press(t, find.text('Pet'));
    await looks(t, 'saved-kind-sheet');
    await press(t, find.text('Make it'));
    final made = api.body(api.sent('POST', '/v1/me/saved-kinds').last);
    expect(made['name'], 'Pet');
    expect([for (final f in made['fields'] as List) (f as Map)['label']], ['Breed', 'Vet’s phone']);

    // A car saved: a field for each, its kind's id with it.
    await press(t, find.text('Save something'));
    await press(t, find.text('A car'));
    await typeIn(t, field('Name to call it up by'), 'truck');
    await typeIn(t, field('Title'), 'The truck');
    await press(t, find.text('Save'));
    expect(find.text('Plate number is needed.'), findsOneWidget);
    await looks(t, 'saved-custom-sheet');
    await typeIn(t, field('Plate number'), 'KJA 555 AB');
    await press(t, find.text('Save'));
    final body = api.body(api.sent('POST', '/v1/me/saved').last);
    expect(body['kind'], 'custom');
    expect(body['kind_id'], 'k1');
    expect(body['values'], {'plate_number': 'KJA 555 AB'});
    await drain(t);
  });

  testWidgets('changing a kind: a removed field warns, an account is always sealed, a file never, and showing a sealed field asks for a passkey', (t) async {
    phone(t, 1400);
    final was = passkeys;
    passkeys = FakePasskeys();
    addTearDown(() => passkeys = was);
    final api = conversation(c: chat());
    final car = {
      'id': 'k1',
      'name': 'Car',
      'count': 1,
      'fields': [
        {'key': 'plate_number', 'label': 'Plate number', 'type': 'text', 'required': true, 'sensitive': false, 'never_share': false},
        {'key': 'colour', 'label': 'Colour', 'type': 'text', 'required': false, 'sensitive': false, 'never_share': false},
        {'key': 'chassis_number', 'label': 'Chassis number', 'type': 'text', 'required': false, 'sensitive': true, 'never_share': false},
      ],
      'created_at': '2026-11-20T10:00:00Z',
      'updated_at': '2026-11-20T10:00:00Z',
    };
    api.routes['GET /v1/me/saved'] = (_) => {'saved': <Map<String, dynamic>>[], 'limit': 500};
    api.routes['GET /v1/me/saved-kinds'] = (_) => {'kinds': [car], 'starters': <Map<String, dynamic>>[], 'limit': 40, 'to_change': true};
    var puts = 0;
    api.routes['PUT /v1/me/saved-kinds/k1'] = (r) {
      puts++;
      // The first try: a passkey first (the chassis number would be shown).
      if (api.body(r)['passkey'] == null) return answer({'error': 'Confirm with your passkey.', 'step_up': 'passkey', 'operation': 'saved.kind', 'target': 'k1'}, 403);
      return {'kind': car};
    };
    api.routes['POST /v1/me/saved/step-up/options'] = (_) => {'publicKey': {'challenge': 'abc', 'rpId': 'taskiem.test'}};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    await press(t, find.text('Car').last);
    await press(t, find.text('Change the kind'));
    // Colour removed: its values go.
    await press(t, find.text('Colour'));
    await press(t, find.bySemanticsLabel('Remove Colour'));
    expect(find.textContaining('Saving deletes what your saved things hold in Colour'), findsOneWidget);
    // A new field of an account: always sealed; of a file: no Sensitive.
    await press(t, find.text('Add a field'));
    await t.enterText(find.byType(EditableText).last, 'Registration');
    await t.pump();
    await press(t, find.text('Words').last);
    await press(t, find.text('A bank account'));
    expect(find.text('An account is always sealed'), findsOneWidget);
    await press(t, find.text('A bank account').last);
    await press(t, find.text('A photo or document'));
    expect(find.text('An account is always sealed'), findsNothing);
    expect(find.text('Sensitive'), findsNothing, reason: 'a file is never sealed');
    await press(t, find.text('Done'));
    expect(find.text('A photo or document'), findsOneWidget, reason: 'its row says what it is');
    await looks(t, 'saved-kind-change');
    // The phone's passkey sheet closed: nothing is said, Save is there again.
    (passkeys as FakePasskeys).cancel = true;
    await press(t, find.text('Save'));
    expect(find.text('Save'), findsOneWidget);
    expect(find.textContaining('Try again'), findsNothing);
    (passkeys as FakePasskeys).cancel = false;
    puts = 0;
    await press(t, find.text('Save'));
    expect(puts, 2, reason: 'asked again with the passkey');
    final body = api.body(api.sent('PUT', '/v1/me/saved-kinds/k1').last);
    expect(body['passkey'], isNotNull);
    expect(api.body(api.sent('POST', '/v1/me/saved/step-up/options').last), {'operation': 'saved.kind', 'target': 'k1'});
    final fields = [for (final f in body['fields'] as List) f as Map];
    expect([for (final f in fields) f['label']], ['Plate number', 'Chassis number', 'Registration']);
    expect(fields.last['type'], 'file');
    expect(fields.last['sensitive'], false);
    await drain(t);
  });
}
