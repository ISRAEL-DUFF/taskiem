// The Saved pages in the open look (docs/spec/mobile-app-look.md, "Saved
// things"): the page with a thing of every kind, found by name, with
// nothing in it and full; each thing opened (its number shown on the line,
// Copy, a sealed value's lock); and the forms, with the bank's word on a
// number typed.

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/app/passkey.dart';
import 'package:taskiem/chat/saved_accounts.dart';
import 'package:taskiem/chat/saved_one.dart';
import 'package:taskiem/kit/sheet.dart' show TkCta;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'looks.dart';
import 'my_chats_test.dart' show Api, answer, chat, conversation, drain, phone, press, settle, typeIn;
import 'passkey_test.dart' show FakePasskeys;
import 'saved_accounts_test.dart' show business, field, saved;
import 'saved_stub.dart' show savedKind, savedThing;
import 'support.dart' show loadFonts;

final _car = savedKind('k1', 'Car', [
  {'key': 'plate_number', 'label': 'Plate number', 'type': 'text', 'required': true},
  {'key': 'insurance_due', 'label': 'Insurance due', 'type': 'date'},
  {'key': 'chassis_number', 'label': 'Chassis number', 'type': 'text', 'sensitive': true},
  {'key': 'registration', 'label': 'Registration', 'type': 'file'},
]);

Map<String, dynamic> _t(String id, String kind, String name, String title, String hint, Map<String, dynamic> details) => savedThing(id, 'business', kind, name, title, hint, details);

final _things = <Map<String, dynamic>>[
  {
    ..._t('m1', 'smart', 'adeyemi', 'Adeyemi', 'GTB · Opay · MTN', {}),
    'parts': [
      {'id': 'a1', 'name': 'adeyemi-gtb', 'title': 'Adeyemi', 'kind': 'bank_account', 'hint': 'GTBank ••6789', 'label': 'GTB', 'main': true},
    ],
  },
  {...saved('s1', 'bayo', 'Bayo (rice)', 'GTBank ••6789', checkedName: 'ADEBAYO MUSA'), 'details': {'bank_name': 'Guaranty Trust Bank', 'account_number': '••6789', 'note': 'Rice supplier, Mile 12'}},
  {...saved('s2', 'landlord', 'Landlord', 'Zenith Bank ••1111', problem: 'Zenith Bank does not know that account number: check the number and the bank.'), 'details': {'bank_name': 'Zenith Bank', 'account_number': '••1111'}},
  _t('p1', 'person', 'mum', 'Mum', '0803 ••4567', {'phone': '08031234567', 'email': 'mum@example.ng', 'address': '4 Bode Thomas Street, Surulere', 'birthday': '1970-03-21'}),
  _t('w1', 'place', 'warehouse', 'Our warehouse', '12 Allen Avenue, Ikeja', {'line': '12 Allen Avenue', 'area': 'Ikeja', 'landmark': 'Beside the filling station', 'phone': '08035550101'}),
  _t('x1', 'text', 'price-list', 'Price list', 'Rice 50kg: 78,000', {'body': 'Rice 50kg: 78,000\nBeans 50kg: 64,000\nGarri, a paint: 3,200'}),
  _t('f1', 'file', 'shop', 'Our shop', 'Photo · 117 KB', {'file': 'f', 'file_name': 'shop.jpg', 'file_type': 'image/jpeg', 'file_size': 120000, 'note': 'For flyers'}),
  _t('b1', 'provider_account', 'shop-light', 'Shop light', 'Ikeja Electric ••4410', {'type': 'electricity', 'provider': 'Ikeja Electric', 'number': '451022884410', 'name_on_it': 'ADA OBI'}),
  _t('b2', 'provider_account', 'dstv', 'DSTV at home', 'DSTV ••9032', {'type': 'tv', 'provider': 'DSTV', 'number': '7034119032'}),
  {
    ..._t('v1', 'custom', 'van', 'Delivery van', 'LND 123 XY · 3 Mar 2027', {}),
    'kind_id': 'k1',
    'kind_name': 'Car',
    'values': {'plate_number': 'LND 123 XY', 'insurance_due': '2027-03-03', 'chassis_number': '••2290'},
    'files': {
      'registration': {'id': 'r', 'name': 'reg.pdf', 'type': 'application/pdf', 'size': 88000},
    },
  },
];

Api _api([List<Map<String, dynamic>>? things, int limit = 2000]) {
  final api = business();
  api.routes['GET /v1/saved'] = (_) => {'saved': things ?? _things, 'limit': limit, 'can_check': false};
  api.routes['GET /v1/saved-kinds'] = (_) => {'kinds': [_car], 'limit': 40, 'starters': <Object>[], 'to_change': true};
  return api;
}

Future<void> _open(WidgetTester t, Api api, {List<String> may = const ['saved.manage'], TkMode mode = TkMode.light}) async {
  await t.pumpWidget(TaskiemApp(mode: mode, home: SavedAccountsPage(auth: api.auth(permissions: may, personal: false), mine: false)));
  await settle(t);
}

Future<void> _away(WidgetTester t) async {
  await t.tapAt(const Offset(5, 5));
  await settle(t);
}

void main() {
  setUpAll(loadFonts);

  test('a number in groups, and one kept hidden as long as one is', () {
    expect(savedDigits('0123456789'), '0123 456 789');
    expect(savedDigits('08031234567'), '0803 123 4567');
    expect(savedDigits('+2348031234567'), '+234 803 123 4567', reason: 'as a phone is kept');
    expect(savedDigits('451022884410'), '4510 2288 4410');
    expect(savedDigits('LND 123 XY'), 'LND 123 XY');
    expect(savedMasked('••6789'), '••••••6789');
    expect(savedMasked('••••••6789'), '••••••6789');
  });

  test('an @ typed or pasted with a name is taken off, the caret where it was', () {
    final c = SavedNameBox('@bayo');
    expect(c.text, 'bayo');
    c.value = const TextEditingValue(text: '@mum', selection: TextSelection.collapsed(offset: 4));
    expect(c.text, 'mum');
    expect(c.selection.baseOffset, 3);
    c.value = const TextEditingValue(text: '@', selection: TextSelection.collapsed(offset: 1));
    expect(c.text, '');
    c.dispose();
  });

  testWidgets('a thing of every kind: found by name, one kind alone, and one not found saved by that name', (t) async {
    phone(t, 1240);
    final api = _api();
    await _open(t, api);
    expect(find.bySemanticsLabel(RegExp('^Adeyemi, @adeyemi, a Smarto: GTB')), findsOneWidget);
    await looks(t, 'saved-every');
    await press(t, find.text('Accounts'));
    expect(find.text('Mum'), findsNothing);
    expect(find.text('Accounts'), findsNWidgets(2), reason: 'the filter and the heading');
    await press(t, find.text('All'));

    await typeIn(t, find.bySemanticsLabel('Find a saved thing by name'), 'ade');
    expect(find.text('Adeyemi'), findsOneWidget);
    expect(find.text('Mum'), findsNothing);
    expect(find.text('The business’s own kinds'), findsNothing);
    await typeIn(t, find.bySemanticsLabel('Find a saved thing by name'), '@Tolu Ade');
    expect(find.text('Nothing called “@Tolu Ade”'), findsOneWidget);
    await looks(t, 'saved-not-found');
    await press(t, find.text('Save @tolu-ade'));
    expect(find.text('Save @tolu-ade'), findsNWidgets(2));
    await press(t, find.text('A person'));
    expect(find.text('Save a person'), findsOneWidget);
    expect(t.widgetList<EditableText>(find.byType(EditableText)).map((e) => e.controller.text), contains('tolu-ade'));
    await _away(t);
    await press(t, find.bySemanticsLabel('Clear the search'));
    expect(find.text('Mum'), findsOneWidget);
    await drain(t);
  });

  testWidgets('looked for in one kind but saved in another: said so, never offered again; its @name found as typed', (t) async {
    phone(t, 1240);
    await _open(t, _api());
    final box = find.bySemanticsLabel('Find a saved thing by name');
    await press(t, find.text('Accounts'));
    await typeIn(t, box, 'mum');
    expect(find.text('Nothing called “mum” in Accounts'), findsOneWidget);
    expect(find.text('Save @mum'), findsNothing);
    await press(t, find.text('Look in everything'));
    expect(find.text('Mum'), findsOneWidget);
    await typeIn(t, box, '@Price List');
    expect(find.text('Price list'), findsOneWidget);
    expect(find.textContaining('Nothing called'), findsNothing);
    await drain(t);
  });

  testWidgets('the last one removed while looking for it: the page is as with nothing saved', (t) async {
    phone(t, 1240);
    final things = [_things.firstWhere((x) => x['name'] == 'mum')];
    final api = _api(things);
    api.routes['DELETE /v1/saved/p1'] = (_) {
      things.clear();
      return {'name_back': <Object>[]};
    };
    await _open(t, api);
    await typeIn(t, find.bySemanticsLabel('Find a saved thing by name'), 'mum');
    expect(find.text('Make a kind'), findsNothing);
    await press(t, find.text('Mum'));
    await press(t, find.text('Remove'));
    await press(t, find.text('Remove').last);
    await settle(t);
    expect(find.text('Nothing saved yet'), findsOneWidget);
    expect(find.text('Make a kind'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a text’s count moves as it is typed; the banks not loaded: why stays said, a press on Bank asks again', (t) async {
    phone(t, 1240);
    final api = _api();
    final banks = api.routes['GET /v1/banks']!;
    var down = true;
    api.routes['GET /v1/banks'] = (r) => down ? answer({'error': 'The bank list did not answer just now.'}, 502) : banks(r);
    await _open(t, api);
    await press(t, find.text('Save something'));
    await press(t, find.text('A text'));
    expect(find.text('0 of 4,000'), findsOneWidget);
    await typeIn(t, field('The text'), 'Rice');
    expect(find.text('4 of 4,000'), findsOneWidget);
    await _away(t);

    await press(t, find.text('Save something'));
    await press(t, find.text('A bank account'));
    expect(find.text('The bank list did not answer just now.'), findsOneWidget);
    await typeIn(t, field('Name to call it up by'), 'bayo');
    expect(find.text('The bank list did not answer just now.'), findsOneWidget);
    down = false;
    await press(t, find.text('Load the banks again'));
    expect(find.text('The bank list did not answer just now.'), findsNothing);
    await press(t, find.text('Choose the bank'));
    expect(find.text('Zenith Bank'), findsWidgets);
    await drain(t);
  });

  testWidgets('an own kind’s thing whose kind did not load: what is known of it, and Change says why not', (t) async {
    phone(t, 1240);
    final api = _api();
    api.routes['GET /v1/saved-kinds'] = (_) => answer({'error': 'down'}, 500);
    await _open(t, api);
    await press(t, find.text('Delivery van'));
    expect(find.text('LND 123 XY · 3 Mar 2027'), findsOneWidget);
    await press(t, find.text('Change'));
    expect(find.text('Its kind did not load: try again'), findsOneWidget);
    await drain(t);
  });

  testWidgets('nothing saved yet; full; and staff, who see and open but do not change', (t) async {
    phone(t);
    await _open(t, _api(const []));
    expect(find.text('Nothing saved yet'), findsOneWidget);
    expect(find.text('Find by name'), findsNothing);
    await looks(t, 'saved-none');

    await t.pumpWidget(const SizedBox());
    await _open(t, _api(_things.take(3).toList(), 3));
    expect(find.text('You have 3 saved, the most there can be. Remove one to save another.'), findsOneWidget);
    expect(find.text('Save something'), findsNothing);

    await t.pumpWidget(const SizedBox());
    await _open(t, _api([for (final x in _things) if (const {'s1', 'f1', 'v1'}.contains(x['id'])) {...x, 'to_change': false}]), may: const []);
    expect(find.text('Open'), findsOneWidget);
    expect(find.text('Save something'), findsNothing);
    expect(find.text('Make a kind'), findsNothing);
    await looks(t, 'saved-staff');
    await drain(t);
  });

  testWidgets('one account: its number shown on its line with a passkey, copied; the bank’s problem said', (t) async {
    phone(t);
    final was = passkeys;
    passkeys = FakePasskeys();
    addTearDown(() => passkeys = was);
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (c) async {
      if (c.method == 'Clipboard.setData') copied = (c.arguments as Map)['text'] as String?;
      return null;
    });
    addTearDown(() => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, null));
    final api = _api();
    api.routes['POST /v1/saved/s1/reveal'] = (_) => {'account_number': '0123456789'};
    await _open(t, api);
    await press(t, find.text('Bayo (rice)'));
    expect(find.text('••••••6789'), findsOneWidget);
    expect(find.text('ADEBAYO MUSA'), findsOneWidget);
    await looks(t, 'saved-account-sheet');
    await press(t, find.bySemanticsLabel('Show the number'));
    expect(find.text('0123 456 789'), findsOneWidget);
    await press(t, find.bySemanticsLabel('Copy the account number'));
    expect(copied, '0123456789');
    await _away(t);
    await press(t, find.text('Landlord'));
    expect(find.text('Not checked yet'), findsOneWidget);
    expect(find.text('Zenith Bank does not know that account number'), findsOneWidget);
    expect(find.text('Check the number and the bank.'), findsOneWidget);
    await looks(t, 'saved-account-unchecked');
    await drain(t);
  });

  testWidgets('a person, a place, a text, a file, a bill and an own kind’s thing, each opened', (t) async {
    phone(t, 1240);
    await _open(t, _api());
    Future<void> see(String title, List<String> shown) async {
      await press(t, find.text(title));
      for (final w in shown) {
        expect(find.text(w), findsWidgets, reason: '$title: $w');
      }
    }

    await see('Mum', ['0803 123 4567', 'mum@example.ng', '21 Mar 1970']);
    await looks(t, 'saved-person-sheet');
    await _away(t);
    await see('Our warehouse', ['12 Allen Avenue', 'Ikeja', '0803 555 0101']);
    await looks(t, 'saved-place-sheet');
    await _away(t);
    await see('Price list', ['Copy the text']);
    await looks(t, 'saved-text-sheet');
    await _away(t);
    await see('Our shop', ['shop.jpg', '117 KB', 'For flyers', 'Open']);
    await looks(t, 'saved-file-one');
    await _away(t);
    await see('Shop light', ['4510 2288 4410', 'Ikeja Electric', 'ADA OBI']);
    await looks(t, 'saved-bill-sheet');
    await _away(t);
    await see('Delivery van', ['LND 123 XY', '3 Mar 2027', '••••••2290', 'reg.pdf']);
    await looks(t, 'saved-van-sheet');
    await _away(t);
    await drain(t);
  });

  testWidgets('the forms: an account the bank names, a bill, a place, and the van changed', (t) async {
    phone(t, 1240);
    final api = _api();
    await _open(t, api);
    await press(t, find.text('Save something'));
    await looks(t, 'saved-what');
    await press(t, find.text('A bank account'));
    await typeIn(t, field('Name to call it up by'), '@bayo');
    await typeIn(t, field('Title'), 'Bayo (rice)');
    await press(t, find.text('Choose the bank'));
    await press(t, find.text('Zenith Bank').last);
    await typeIn(t, field('Account number'), '0123454321');
    await settle(t);
    expect(find.textContaining('the bank’s name for it', findRichText: true), findsOneWidget);
    await looks(t, 'saved-account-form');
    // A number the bank does not know.
    api.routes['POST /v1/name-check'] = (_) => answer({'error': 'no such account'}, 400);
    await typeIn(t, field('Account number'), '0123454322');
    await settle(t);
    expect(find.text('The bank has no account with that number. Check the number and the bank.'), findsOneWidget);
    await _away(t);

    await press(t, find.text('Save something'));
    await press(t, find.text('An account with a provider'));
    await press(t, find.text('Electricity'));
    await typeIn(t, field('Name to call it up by'), 'shop-light');
    await looks(t, 'saved-bill-form');
    await _away(t);

    await press(t, find.text('Save something'));
    await press(t, find.text('A place'));
    await press(t, find.widgetWithText(TkCta, 'Save'));
    expect(find.text('Give it a short name to call it up by, like @mum or @bayo.'), findsOneWidget);
    await looks(t, 'saved-place-form');
    // Put right as it is typed: no longer said.
    await typeIn(t, field('Name to call it up by'), 'w');
    expect(find.text('Give it a short name to call it up by, like @mum or @bayo.'), findsNothing);
    await _away(t);

    await press(t, find.text('Delivery van'));
    await press(t, find.text('Change'));
    expect(find.text('Kept as ••••••2290'), findsOneWidget);
    await looks(t, 'saved-van-change');
    await press(t, find.bySemanticsLabel('Clear Insurance due'));
    expect(find.text('Pick a date'), findsOneWidget);
    await drain(t);
  });

  testWidgets('a kind opened, one of its fields, and what the page is about', (t) async {
    phone(t, 1240);
    await _open(t, _api());
    await press(t, find.byKey(const ValueKey('kind k1')));
    expect(find.text('Only once nothing saved is of it'), findsOneWidget);
    await looks(t, 'saved-kind-one');
    await press(t, find.text('Change the kind'));
    await press(t, find.bySemanticsLabel(RegExp('^Change Chassis number')));
    expect(find.text('Move it up'), findsOneWidget);
    expect(find.text('Remove this field'), findsOneWidget);
    await looks(t, 'saved-kind-field');
    await press(t, find.text('Done'));
    await _away(t);
    await press(t, find.bySemanticsLabel('More'));
    await press(t, find.text('About this page'));
    expect(find.text('Everyone in the business sees them, account numbers masked.'), findsOneWidget);
    await looks(t, 'saved-about');
    await drain(t);
  });

  testWidgets('a person’s own', (t) async {
    phone(t);
    final api = conversation(c: chat());
    api.routes['GET /v1/me/saved'] = (_) => {
      'saved': [
        saved('m1', 'mum', 'Mum', 'GTBank ••2222', owner: 'mine'),
        savedThing('m2', 'mine', 'provider_account', 'my-light', 'My light', 'Ikeja Electric ••4410', {'type': 'electricity'}),
      ],
      'limit': 500,
    };
    api.routes['GET /v1/me/saved-kinds'] = (_) => {'kinds': <Object>[], 'limit': 40, 'starters': <Object>[], 'to_change': true};
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: SavedAccountsPage(auth: api.auth(), mine: true)));
    await settle(t);
    expect(find.text('Import a file'), findsNothing);
    await looks(t, 'saved-mine');
    await drain(t);
  });
}
