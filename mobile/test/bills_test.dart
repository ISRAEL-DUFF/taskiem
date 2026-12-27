// Airtime, data, electricity and TV (docs/spec/bills-airtime.md): the
// chat's pay card for each kind (what is bought, for whom, the name found
// large, the meter's address, the fee); a prepaid meter's token in groups
// of four with Copy; buying from Airtime, data and bills in the flows
// people know from their banks' apps (airtime: the number picks its
// network, a network tapped, Saved and My number, quick amounts within the
// range; data: plans by how long they last; electricity: the meter's side
// said, then the meter checked on it (iswallet: a side is its company's
// plan), a saved meter filling the company and number; TV: Renew the
// bouquet it is on), the purchase's body checked; a kind with nothing to
// buy just now said in words; and the server's no_provider, which_biller
// and which_product answers.
// Pictured light and dark.

import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/api/transport.dart';
import 'package:taskiem/app/auth.dart';
import 'package:taskiem/app/session.dart';
import 'package:taskiem/chat/bills.dart';
import 'package:taskiem/chat/pay_diary.dart' show PayReadyCard;
import 'package:taskiem/chat/pay_sheet.dart';
import 'package:taskiem/kit/filters.dart' show TkChoiceChips;
import 'package:taskiem/kit/kit.dart' show TkField;
import 'package:taskiem/kit/network_mark.dart' show NetworkMark;
import 'package:taskiem/kit/sheet.dart' show TkCta, TkPickBox;
import 'package:taskiem/kit/page.dart' show TkPageScreen;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart' show expectPressable;
import 'looks.dart';
import 'saved_stub.dart';
import 'support.dart';

const _type = {'content-type': 'application/json; charset=utf-8'};
http.Response _json(Object body, [int status = 200]) => http.Response(jsonEncode(body), status, headers: _type);

/// A purchase as the server answers it: a payment of kind bill.
Map<String, dynamic> billPayment(
  String id, {
  required String category,
  required String biller,
  required String billerId,
  required int kobo,
  String field = 'phone',
  String customer = '••4567',
  String? name,
  String? product,
  String? productCode,
  String? meterType,
  String? address,
  String status = 'prepared',
  String? token,
  bool hasToken = false,
  String? guess,
  int? feeQuote,
}) => {
  'id': id,
  'kind': 'bill',
  'saved_id': null,
  'personal': false,
  'payee': customer,
  'bank_name': biller,
  'account': customer,
  'account_name': name,
  'amount_kobo': kobo,
  'purpose': {'airtime': 'airtime', 'data': 'airtime', 'electricity': 'utilities', 'tv': 'subscriptions'}[category],
  'purpose_note': '',
  'note': '',
  'first_payment': false,
  'changed_account': false,
  'needs_ok': '',
  'status': status,
  'reason': null,
  'fee_kobo': status == 'paid' ? 10000 : null,
  'fee_quote_kobo': feeQuote,
  'balance_kobo': 25000000,
  'run_id': null,
  'started_from': 'tools',
  'prepared_by': 'u1',
  'confirmed_by': null,
  'created_at': '2026-12-04T09:30:00Z',
  'confirmed_at': null,
  'finished_at': null,
  'again': false,
  'bill': {
    'category': category,
    'biller_id': billerId,
    'biller': biller,
    'customer_field': field,
    'customer': customer,
    'customer_name': name,
    'product_code': productCode,
    'product': product,
    'meter_type': meterType,
    'network_guess': guess,
    'units': null,
    'has_token': hasToken,
    'fee_on_top': category == 'electricity' || category == 'tv',
    'requires_validation': true,
    'address': ?address,
    'token': ?token,
  },
};

Map<String, dynamic> airtime(String id, {String status = 'prepared'}) =>
    billPayment(id, category: 'airtime', biller: 'MTN', billerId: 'mtn', kobo: 50000, status: status);

Map<String, dynamic> data(String id) =>
    billPayment(id, category: 'data', biller: 'MTN', billerId: 'mtn', kobo: 100000, product: '1GB, 7 days', productCode: 'mtn-1gb');

Map<String, dynamic> light(String id, {String status = 'prepared', String? token}) => billPayment(
  id,
  category: 'electricity',
  biller: 'Ikeja Electric',
  billerId: 'ikeja-electric',
  kobo: 1000000,
  field: 'meter_number',
  customer: '••5678',
  name: 'ADEYEMI STORES',
  meterType: 'prepaid',
  address: '12 Allen Avenue, Ikeja',
  status: status,
  hasToken: status == 'paid',
  token: token,
  feeQuote: 10000,
);

Map<String, dynamic> tv(String id) => billPayment(
  id,
  category: 'tv',
  biller: 'DStv',
  billerId: 'dstv',
  kobo: 1900000,
  field: 'smartcard_number',
  customer: '••3456',
  name: 'ADA OBI',
  product: 'DStv Compact',
  productCode: 'dstv-compact',
);

/// Some of each network's prefixes, as the server answers them.
const networkPrefixes = {
  'MTN': ['0703', '0803', '0806', '0813', '0903', '0906'],
  'Airtel': ['0701', '0802', '0808', '0812', '0902'],
  'Glo': ['0705', '0805', '0807', '0815'],
  '9mobile': ['0809', '0817', '0818', '0909'],
};

/// A biller as the server answers it on iswallet: no most, Taskiem's
/// least (₦100) for those bought by amount, the provider's fee on top for
/// electricity and TV.
Map<String, dynamic> biller(String id, String name, String category, {String field = 'phone', bool fixed = false, List<String>? meterTypes, int min = 10000, int max = 0, String? label}) => {
  'id': id,
  'name': name,
  'short_name': name,
  'category': category,
  'customer_field': field,
  'min_amount_kobo': fixed ? 0 : min,
  'max_amount_kobo': max,
  'fixed_price': fixed,
  'fee_on_top': category == 'electricity' || category == 'tv',
  'customer_ref_label': ?label,
  'meter_types': ?meterTypes,
  'prefixes': ?(category == 'airtime' || category == 'data' ? networkPrefixes[name] : null),
};

final _networks = [biller('mtn', 'MTN', 'airtime'), biller('airtel', 'Airtel', 'airtime'), biller('glo', 'Glo', 'airtime'), biller('9mobile', '9mobile', 'airtime')];
final _dataNetworks = [
  for (final n in ['MTN', 'Airtel', 'Glo', '9mobile']) biller('${n.toLowerCase()}-data', n, 'data', fixed: true),
];

/// A network's data plans: a day, a week, a month and three months.
List<Map<String, dynamic>> _plans(String id) => [
  {'code': '$id-500mb', 'name': '500MB, 1 day', 'amount_kobo': 35000, 'validity_days': 1},
  {'code': '$id-1gb', 'name': '1GB, 7 days', 'amount_kobo': 100000, 'validity_days': 7},
  {'code': '$id-2gb', 'name': '2GB, 30 days', 'amount_kobo': 200000, 'validity_days': 30},
  {'code': '$id-10gb', 'name': '10GB, 30 days', 'amount_kobo': 500000, 'validity_days': 30},
  {'code': '$id-40gb', 'name': '40GB, 90 days', 'amount_kobo': 2000000, 'validity_days': 90},
];

final _discos = [
  biller('ikeja-electric', 'Ikeja Electric', 'electricity', field: 'meter_number', label: 'Meter number'),
  biller('eko-electric', 'Eko Electric', 'electricity', field: 'meter_number', label: 'Meter number'),
];
final _tvs = [biller('dstv', 'DStv', 'tv', field: 'smartcard_number', fixed: true), biller('gotv', 'GOtv', 'tv', field: 'smartcard_number', fixed: true)];
final _bouquets = [
  {'code': 'dstv-padi', 'name': 'DStv Padi', 'amount_kobo': 440000, 'validity_days': 30},
  {'code': 'dstv-compact', 'name': 'DStv Compact', 'amount_kobo': 1900000, 'validity_days': 30},
];

/// A stand-in server: answers by "METHOD /path", every request kept.
class _Api {
  final calls = <http.Request>[];
  final routes = <String, Object? Function(http.Request r)>{};
  SavedStub saved = SavedStub();

  List<Map<String, dynamic>> sent(String method, String path) => [
    for (final c in calls.where((c) => c.method == method && c.url.path == path))
      c.body.isEmpty ? <String, dynamic>{} : jsonDecode(c.body) as Map<String, dynamic>,
  ];

  Future<http.Response?> answer(http.Request req) async {
    if (saved.answer(req) case final s?) return s;
    final f = routes['${req.method} ${req.url.path}'];
    if (f == null) return null;
    calls.add(req);
    final out = f(req);
    return out is http.Response ? out : _json(out ?? {});
  }

  Auth auth() {
    final a = Auth(
      transport: Transport(
        base: 'http://localhost',
        token: 'tok',
        client: MockClient((req) async => await answer(req) ?? _json({'error': 'not here'}, 404)),
      ),
      store: SessionStore(MemoryKeyStore(), describe: () async => (name: 'Test phone', platform: 'android')),
    );
    a.me = Me.fromJson({
      'tenant_id': 't1',
      'tenant_name': 'Mama’s Kitchen',
      'personal': false,
      'roles': ['owner'],
      'permissions': ['money.pay'],
      'auth_method': 'phone',
      'user': {'id': 'u1', 'name': 'Ada Obi', 'email': 'ada@example.com', 'phone': '+2348031230000'},
      'businesses': <Object>[],
    });
    a.state = AuthState.signedIn;
    return a;
  }
}

/// A screen that opens [open]'s page over it once it shows.
class _Host extends StatefulWidget {
  const _Host(this.open);
  final Future<Object?> Function(BuildContext context) open;

  @override
  State<_Host> createState() => _HostState();
}

class _HostState extends State<_Host> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => widget.open(context));
  }

  @override
  Widget build(BuildContext context) => const SizedBox.expand();
}

void main() {
  setUpAll(loadFonts);
  setUp(() => TkField.debugHideCaret = true);

  Future<void> settle(WidgetTester t) async {
    for (var i = 0; i < 8; i++) {
      await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 40)));
      await t.pump();
    }
    await t.pump(const Duration(milliseconds: 600));
  }

  Future<void> drain(WidgetTester t) async {
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 5));
  }

  Future<void> press(WidgetTester t, Finder f) async {
    await t.ensureVisible(f);
    await t.pump();
    await t.tap(f);
    await settle(t);
  }

  void phone(WidgetTester t, {double height = 800}) {
    t.view.physicalSize = Size(360, height);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  /// A purchase's pay card, as the chat draws it, read from the stand-in.
  Future<void> card(WidgetTester t, _Api api, String id, {String status = 'prepared', String text = 'Ready to buy'}) async {
    await t.pumpWidget(
      TaskiemApp(
        mode: TkMode.light,
        home: TkPageScreen(title: 'Taskiem', children: [PayReadyCard(auth: api.auth(), text: text, payment: id, status: status)]),
      ),
    );
    await settle(t);
  }

  /// Airtime, data and bills, opened as the Wallet's Bills opens it: the
  /// four kinds.
  Future<void> buy(WidgetTester t, _Api api) async {
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => buyBills(c, api.auth()))));
    await settle(t);
  }

  Finder boxes() => find.descendant(of: find.byType(BuyBillPage), matching: find.byType(EditableText));

  /// One kind's page, opened as Airtime, data and bills opens it.
  Future<void> open(WidgetTester t, _Api api, String category) async {
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => openPay<Object>(c, (_) => BuyBillPage(auth: api.auth(), category: category)))));
    await settle(t);
  }

  /// A network's or provider's mark, to tap.
  Finder mark(String name) => find.byWidgetPredicate((w) => w is NetworkMark && w.name == name);

  /// The network or provider chosen, by its mark.
  String? markOn(WidgetTester t) => t.widgetList<NetworkMark>(find.byType(NetworkMark)).where((m) => m.on).firstOrNull?.name;

  group('the card', () {
    testWidgets('airtime: what is bought, for whom, the fee', (t) async {
      phone(t);
      final api = _Api();
      api.routes['GET /v1/payments/b1'] = (_) => {'payment': airtime('b1')};
      await card(t, api, 'b1');
      expect(find.text('Ready to buy'), findsOneWidget);
      expect(find.text('₦500'), findsOneWidget);
      expect(find.text('MTN airtime'), findsOneWidget);
      expect(find.text('MTN ••4567'), findsOneWidget);
      // Airtime is face value: no fee.
      expect(find.text('No fee'), findsOneWidget);
      expect(find.bySemanticsLabel('Check and pay'), findsOneWidget);
      // No Smarto's Change on a purchase.
      expect(find.textContaining('Change'), findsNothing);
    });

    testWidgets('cancelled on its page, or paid and left with the phone’s Back: the card says so', (t) async {
      phone(t);
      final api = _Api();
      var status = 'prepared';
      api.routes['GET /v1/payments/b1'] = (_) => {'payment': airtime('b1', status: status)};
      api.routes['POST /v1/payments/b1/cancel'] = (_) {
        status = 'cancelled';
        return {'payment': airtime('b1', status: status)};
      };
      await card(t, api, 'b1');
      await t.tap(find.text('Check and pay'));
      await settle(t);
      await t.tap(find.text('Cancel this purchase'));
      await settle(t);
      expect(find.text('Check and pay'), findsNothing);
      expect(find.text('Cancelled'), findsWidgets);
      await t.pump(const Duration(seconds: 5));

      status = 'prepared';
      await t.pumpWidget(const SizedBox());
      await card(t, api, 'b1');
      status = 'paid';
      await t.tap(find.text('Check and pay'));
      await settle(t);
      await t.binding.handlePopRoute();
      await settle(t);
      expect(find.text('Check and pay'), findsNothing);
      expect(find.text('Bought'), findsOneWidget);
    });

    testWidgets('on its way: said in words, and read again until it is paid', (t) async {
      phone(t);
      final api = _Api();
      var status = 'waiting_ok';
      api.routes['GET /v1/payments/b1'] = (_) => {'payment': airtime('b1', status: status)};
      await card(t, api, 'b1', status: 'waiting_ok');
      expect(find.textContaining('Waiting for the owner’s OK'), findsOneWidget);
      expect(find.textContaining('waiting_ok'), findsNothing);
      status = 'unknown';
      await t.pump(const Duration(seconds: 16));
      await settle(t);
      expect(find.textContaining('Sent: waiting for the bank'), findsOneWidget);
      status = 'rejected';
      await t.pump(const Duration(seconds: 16));
      await settle(t);
      expect(find.textContaining('Refused: nothing was paid'), findsOneWidget);
      // Ended: not asked again.
      status = 'paid';
      await t.pump(const Duration(seconds: 16));
      await settle(t);
      expect(find.textContaining('Refused: nothing was paid'), findsOneWidget);
    });

    testWidgets('data: the plan', (t) async {
      phone(t);
      final api = _Api();
      api.routes['GET /v1/payments/b2'] = (_) => {'payment': data('b2')};
      await card(t, api, 'b2');
      expect(find.text('MTN 1GB data, 7 days'), findsOneWidget);
      expect(find.text('MTN ••4567'), findsOneWidget);
    });

    testWidgets('electricity: the name on the meter, its address', (t) async {
      phone(t);
      final api = _Api();
      api.routes['GET /v1/payments/b3'] = (_) => {'payment': light('b3')};
      await card(t, api, 'b3');
      expect(find.text('₦10,000'), findsOneWidget);
      expect(find.text('ADEYEMI STORES'), findsOneWidget);
      expect(find.text('Ikeja Electric prepaid\nMeter ••5678 · 12 Allen Avenue, Ikeja'), findsOneWidget);
      expect(find.text("₦10,000 + ₦100 provider's fee"), findsOneWidget);
      await snap(t, 'bill-card');
      await looks(t, 'bill-card');
      // Check and pay opens its Confirm: what is bought, the name found.
      await press(t, find.bySemanticsLabel('Check and pay'));
      expect(find.text('Confirm'), findsOneWidget);
      expect(find.text('You are buying'), findsOneWidget);
      expect(find.text('Ikeja Electric prepaid'), findsOneWidget);
      expect(find.text('ADEYEMI STORES'), findsOneWidget);
      expect(find.text('Pay ₦10,000'), findsOneWidget);
      expect(find.text('Cancel this purchase'), findsOneWidget);
      // Nothing to tell anyone, nothing saved as a beneficiary.
      expect(find.text('After paying'), findsNothing);
      await snap(t, 'bill-confirm');
      await drain(t);
    });

    testWidgets('TV: the bouquet, the name on the smartcard', (t) async {
      phone(t);
      final api = _Api();
      api.routes['GET /v1/payments/b4'] = (_) => {'payment': tv('b4')};
      await card(t, api, 'b4');
      expect(find.text('ADA OBI'), findsOneWidget);
      expect(find.text('DStv Compact\nSmartcard ••3456'), findsOneWidget);
    });
  });

  testWidgets('the token: in groups of four, and Copy (iswallet says no units)', (t) async {
    phone(t, height: 844);
    String? copied;
    t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, (call) async {
      if (call.method == 'Clipboard.setData') copied = (call.arguments as Map)['text'] as String;
      return null;
    });
    addTearDown(() => t.binding.defaultBinaryMessenger.setMockMethodCallHandler(SystemChannels.platform, null));
    final api = _Api();
    api.routes['GET /v1/payments/b5'] = (_) => {'payment': light('b5', status: 'paid', token: '1234-5678-9012-3456-7890')};
    await card(t, api, 'b5', status: 'paid');
    expect(find.text('1234 5678 9012 3456 7890'), findsOneWidget);
    expect(find.text('Token for the meter'), findsOneWidget);
    expect(find.textContaining('kWh'), findsNothing);
    expect(find.text('Fee ₦100'), findsOneWidget);
    expect(find.text('Paid'), findsOneWidget);
    expect(find.text('Check and pay'), findsNothing);
    await looks(t, 'bill-card-paid');
    await press(t, find.bySemanticsLabel('Copy the token'));
    expect(copied, '12345678901234567890');
    await t.pump(const Duration(seconds: 4));

    // The purchase opened: the token first, under what was bought.
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => openPay<Object>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(light('b5', status: 'paid')))))));
    await settle(t);
    // Read again for its token, which only the payment read alone has.
    expect(api.sent('GET', '/v1/payments/b5'), hasLength(2));
    expect(find.text('Purchase'), findsOneWidget);
    expect(find.text('1234 5678 9012 3456 7890'), findsOneWidget);
    expect(find.text('ADEYEMI STORES'), findsOneWidget);
    expect(find.text('Share receipt'), findsOneWidget);
    await snap(t, 'bill-token');
    await looks(t, 'bill-token');
    await drain(t);
  });

  testWidgets('Airtime, data and bills: the four kinds', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/bills/billers'] = (r) => {'billers': _networks};
    await buy(t, api);
    // The four kinds, each with its own icon.
    for (final k in ['Airtime', 'Data', 'Electricity', 'TV']) {
      expect(find.text(k), findsOneWidget);
    }
    await snap(t, 'bills-kinds');
    await looks(t, 'bills-kinds');
    await press(t, find.text('Airtime'));
    expect(api.calls.single.url.queryParameters['category'], 'airtime');
    expect(find.byType(BuyBillPage), findsOneWidget);
    await drain(t);
  });

  group('airtime', () {
    testWidgets('the number picks its network; a quick amount; Continue', (t) async {
      phone(t, height: 844);
      final api = _Api();
      // MTN sells ₦50 to ₦2,000 here: ₦5,000 is not offered.
      api.routes['GET /v1/bills/billers'] = (r) => {
        'billers': [biller('mtn', 'MTN', 'airtime', max: 200000), ..._networks.skip(1)],
      };
      api.routes['POST /v1/bills/purchases'] = (_) => _json({'payment': airtime('b6')}, 201);
      await open(t, api, 'airtime');
      // The number first, then the network, then the amount.
      expect(find.text('Phone number'), findsOneWidget);
      expect(markOn(t), isNull);
      await t.enterText(boxes().at(0), '0803');
      await settle(t);
      expect(markOn(t), 'MTN');
      expect(find.text('Network · from the number'), findsOneWidget);
      await t.enterText(boxes().at(0), '0803 123 4567');
      await settle(t);
      expect(markOn(t), 'MTN');
      for (final a in ['₦100', '₦200', '₦500', '₦1,000', '₦2,000']) {
        expect(find.bySemanticsLabel(a), findsOneWidget, reason: a);
      }
      expect(find.bySemanticsLabel('₦5,000'), findsNothing);
      await press(t, find.bySemanticsLabel('₦500'));
      expect(find.text('500'), findsOneWidget);
      await snap(t, 'bills-airtime');
      await looks(t, 'bills-airtime');
      await press(t, find.text('Continue'));
      expect(api.sent('POST', '/v1/bills/purchases'), [
        {'category': 'airtime', 'biller_id': 'mtn', 'customer': '08031234567', 'amount_kobo': 50000, 'from': 'tools'},
      ]);
      // The same Confirm as a payment's.
      expect(find.text('You are buying'), findsOneWidget);
      expect(find.text('MTN airtime'), findsOneWidget);
      expect(find.text('Pay ₦500'), findsOneWidget);
      await snap(t, 'bills-airtime-confirm');
      await drain(t);
    });

    testWidgets('a number moved to Airtel: Airtel tapped is bought', (t) async {
      phone(t);
      final api = _Api();
      api.routes['GET /v1/bills/billers'] = (r) => {'billers': _networks};
      api.routes['POST /v1/bills/purchases'] = (_) => _json({'payment': airtime('b6')}, 201);
      await open(t, api, 'airtime');
      await t.enterText(boxes().at(0), '08031234567');
      await settle(t);
      expect(markOn(t), 'MTN');
      await press(t, mark('Airtel'));
      expect(markOn(t), 'Airtel');
      expect(find.text('Network · from the number'), findsNothing);
      // Typing on keeps the network tapped.
      await t.enterText(boxes().at(0), '0803 123 4567');
      await t.enterText(boxes().at(1), '1k');
      await settle(t);
      expect(markOn(t), 'Airtel');
      await press(t, find.text('Continue'));
      expect(api.sent('POST', '/v1/bills/purchases').single['biller_id'], 'airtel');
      expect(api.sent('POST', '/v1/bills/purchases').single['amount_kobo'], 100000);
      await drain(t);
    });

    testWidgets('a saved phone fills the number and its network; My number', (t) async {
      phone(t);
      final api = _Api();
      api.saved = SavedStub(mine: [savedThing('M1', 'mine', 'person', 'chidi', 'Chidi Obi', '••5555', {'phone': '+2348055551234'})]);
      api.routes['GET /v1/bills/billers'] = (r) => {'billers': _networks};
      await open(t, api, 'airtime');
      await press(t, find.bySemanticsLabel('A saved phone number'));
      await press(t, find.text('Chidi Obi'));
      expect(find.text('08055551234'), findsOneWidget);
      expect(markOn(t), 'Glo');
      expect(find.text('Network · from the number'), findsOneWidget);
      // The person's own phone, from who is signed in.
      await press(t, find.bySemanticsLabel('Use my number, 08031230000'));
      expect(find.text('08031230000'), findsOneWidget);
      expect(markOn(t), 'MTN');
      await drain(t);
    });

    testWidgets('large text: nothing cut off, everything pressable', (t) async {
      final handle = t.ensureSemantics();
      phone(t, height: 844);
      t.platformDispatcher.textScaleFactorTestValue = 2;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      final api = _Api();
      api.routes['GET /v1/bills/billers'] = (r) => {'billers': _networks};
      await open(t, api, 'airtime');
      await t.enterText(boxes().at(0), '08031234567');
      await settle(t);
      expect(t.takeException(), isNull);
      handle.dispose();
      t.platformDispatcher.clearTextScaleFactorTestValue();
      await settle(t);
      final h = t.ensureSemantics();
      await expectPressable(t);
      h.dispose();
      await drain(t);
    });
  });

  testWidgets('data: the plans by how long they last; a monthly plan bought', (t) async {
    phone(t, height: 844);
    final api = _Api();
    api.routes['GET /v1/bills/billers'] = (r) => {'billers': _dataNetworks};
    api.routes['GET /v1/bills/billers/mtn-data/products'] = (_) => {'products': _plans('mtn')};
    api.routes['POST /v1/bills/purchases'] = (_) => _json({'payment': data('b2')}, 201);
    await open(t, api, 'data');
    expect(find.text('Daily'), findsNothing);
    await t.enterText(boxes().at(0), '0803 123 4567');
    await settle(t);
    expect(markOn(t), 'MTN');
    expect(api.calls.where((c) => c.url.path == '/v1/bills/billers/mtn-data/products'), hasLength(1));
    // The groups the plans fall in, the first shown.
    for (final g in ['Daily', 'Weekly', 'Monthly', 'Other']) {
      expect(find.text(g), findsOneWidget, reason: g);
    }
    expect(find.text('500MB data'), findsOneWidget);
    expect(find.text('2GB data'), findsNothing);
    await press(t, find.text('Monthly'));
    expect(find.text('500MB data'), findsNothing);
    expect(find.text('2GB data'), findsOneWidget);
    expect(find.text('10GB data'), findsOneWidget);
    expect(find.text('30 days'), findsNWidgets(2));
    expect(find.text('₦2,000'), findsOneWidget);
    await press(t, find.text('2GB data'));
    await snap(t, 'bills-data');
    await looks(t, 'bills-data');
    await press(t, find.text('Continue'));
    expect(api.sent('POST', '/v1/bills/purchases'), [
      {'category': 'data', 'biller_id': 'mtn-data', 'product_code': 'mtn-2gb', 'customer': '08031234567', 'from': 'tools'},
    ]);
    await drain(t);
  });

  group('electricity', () {
    Object? check(http.Request r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['customer'] != '45012345678') return {'valid': false};
      if (b['meter_type'] == 'postpaid') return {'valid': false};
      return {'valid': true, 'customer_name': 'ADEYEMI STORES', 'address': '12 Allen Avenue, Ikeja', 'meter_type': 'prepaid', 'product_code': 'ikeja-electric-prepaid'};
    }

    testWidgets('the side said, the meter checked on it and its name shown; a quick amount', (t) async {
      phone(t, height: 844);
      final api = _Api();
      api.routes['GET /v1/bills/billers'] = (r) => {'billers': _discos};
      api.routes['POST /v1/bills/validate'] = check;
      api.routes['POST /v1/bills/purchases'] = (_) => _json({'payment': light('b7')}, 201);
      await open(t, api, 'electricity');
      await press(t, find.bySemanticsLabel('Which electricity company?'));
      await press(t, find.text('Ikeja Electric'));
      expect(find.text('Prepaid'), findsOneWidget);
      expect(find.text('Postpaid'), findsOneWidget);
      // Labelled as the biller calls it.
      expect(find.text('Meter number'), findsOneWidget);
      await t.enterText(boxes().at(0), '45012345678');
      await settle(t);
      // A meter's side is its company's plan: nothing is checked before it
      // is said, never one side and then the other.
      expect(api.sent('POST', '/v1/bills/validate'), isEmpty);
      await press(t, find.text('Postpaid'));
      expect(api.sent('POST', '/v1/bills/validate').last, {'biller_id': 'ikeja-electric', 'category': 'electricity', 'customer': '45012345678', 'meter_type': 'postpaid'});
      expect(find.textContaining("We couldn't find that number with Ikeja Electric"), findsOneWidget);
      await press(t, find.text('Prepaid'));
      expect(api.sent('POST', '/v1/bills/validate').last, {'biller_id': 'ikeja-electric', 'category': 'electricity', 'customer': '45012345678', 'meter_type': 'prepaid'});
      expect(find.text('ADEYEMI STORES'), findsOneWidget);
      expect(find.text('12 Allen Avenue, Ikeja'), findsOneWidget);
      // From ₦100, no most: all five offered.
      for (final a in ['₦1,000', '₦2,000', '₦5,000', '₦10,000', '₦20,000']) {
        expect(find.bySemanticsLabel(a), findsOneWidget, reason: a);
      }
      // Whole naira only.
      await t.enterText(boxes().at(1), '1000.50');
      await settle(t);
      expect(find.text('Bills are bought in whole naira, like 500 or 1,000.'), findsOneWidget);
      await press(t, find.bySemanticsLabel('₦10,000'));
      await snap(t, 'bills-electricity');
      await looks(t, 'bills-electricity');
      await press(t, find.text('Continue'));
      expect(api.sent('POST', '/v1/bills/purchases'), [
        {'category': 'electricity', 'biller_id': 'ikeja-electric', 'customer': '45012345678', 'amount_kobo': 1000000, 'meter_type': 'prepaid', 'from': 'tools'},
      ]);
      expect(find.text('Ikeja Electric prepaid'), findsOneWidget);
      expect(find.text('Meter ••5678 · 12 Allen Avenue, Ikeja'), findsOneWidget);
      await drain(t);
    });

    testWidgets('plans that do not say their side: the meter check offers them, then checks on the one picked', (t) async {
      phone(t, height: 844);
      final api = _Api();
      final plans = [
        {'code': 'IKEDC_TOKEN', 'name': 'Ikeja Electric Token', 'amount_kobo': 0},
        {'code': 'IKEDC_BILL', 'name': 'Ikeja Electric Bill', 'amount_kobo': 0},
      ];
      api.routes['GET /v1/bills/billers'] = (r) => {'billers': _discos};
      api.routes['POST /v1/bills/validate'] = (r) {
        final b = jsonDecode(r.body) as Map<String, dynamic>;
        if (b['product_code'] == null) return _json({'error': 'Is it a prepaid or postpaid Ikeja Electric meter?', 'code': 'which_product', 'options': plans}, 409);
        return {'valid': true, 'customer_name': 'ADEYEMI STORES', 'address': '12 Allen Avenue, Ikeja', 'product_code': b['product_code']};
      };
      await open(t, api, 'electricity');
      await press(t, find.bySemanticsLabel('Which electricity company?'));
      await press(t, find.text('Ikeja Electric'));
      await t.enterText(boxes().at(0), '45012345678');
      await settle(t);
      await press(t, find.text('Prepaid'));
      // Not stuck on the question: the company's plans to pick from.
      expect(find.text('Ikeja Electric Token'), findsOneWidget);
      await press(t, find.text('Ikeja Electric Token'));
      expect(api.sent('POST', '/v1/bills/validate').last['product_code'], 'IKEDC_TOKEN');
      expect(find.text('ADEYEMI STORES'), findsOneWidget);
      await drain(t);
    });

    testWidgets('a saved meter fills the company and the number; its side said', (t) async {
      phone(t, height: 844);
      final api = _Api();
      api.saved = SavedStub(
        business: [savedThing('S1', 'business', 'provider_account', 'shop-meter', 'The shop’s meter', '••5678', {'type': 'electricity', 'provider': 'Ikeja Electric', 'number': '45012345678'})],
      );
      api.routes['GET /v1/bills/billers'] = (r) => {
        'billers': [
          biller('eko-electric', 'Eko Electric', 'electricity', field: 'meter_number'),
          biller('ikeja-electric', 'Ikeja Electric', 'electricity', field: 'meter_number'),
        ],
      };
      api.routes['POST /v1/bills/validate'] = check;
      api.routes['POST /v1/bills/purchases'] = (_) => _json({'payment': light('b7')}, 201);
      await open(t, api, 'electricity');
      await press(t, find.bySemanticsLabel('A saved meter'));
      await press(t, find.text('The shop’s meter'));
      expect(find.text('Ikeja Electric'), findsOneWidget);
      expect(find.text('45012345678'), findsOneWidget);
      // Not checked until its side is said.
      expect(find.text('ADEYEMI STORES'), findsNothing);
      expect(t.widget<TkChoiceChips<String>>(find.byType(TkChoiceChips<String>)).on, '');
      await press(t, find.text('Prepaid'));
      expect(find.text('ADEYEMI STORES'), findsOneWidget);
      await t.enterText(boxes().at(1), '5000');
      await settle(t);
      await press(t, find.text('Continue'));
      expect(api.sent('POST', '/v1/bills/purchases'), [
        {'category': 'electricity', 'biller_id': 'ikeja-electric', 'saved_id': 'S1', 'amount_kobo': 500000, 'meter_type': 'prepaid', 'from': 'tools'},
      ]);
      await drain(t);
    });
  });

  testWidgets('TV: the provider, the smartcard checked, Renew its bouquet', (t) async {
    phone(t, height: 844);
    final api = _Api();
    api.routes['GET /v1/bills/billers'] = (_) => {'billers': _tvs};
    api.routes['GET /v1/bills/billers/dstv/products'] = (_) => {'products': _bouquets};
    api.routes['POST /v1/bills/validate'] = (_) => {'valid': true, 'customer_name': 'ADA OBI', 'current_product': 'dstv-padi'};
    api.routes['POST /v1/bills/purchases'] = (_) => _json({'payment': tv('b4')}, 201);
    await open(t, api, 'tv');
    await press(t, mark('DStv'));
    expect(markOn(t), 'DStv');
    await t.enterText(boxes().at(0), '7027123456');
    await settle(t);
    expect(find.text('ADA OBI'), findsOneWidget);
    expect(find.text('On DStv Padi now'), findsOneWidget);
    expect(find.text('Renew DStv Padi'), findsOneWidget);
    expect(find.text('Other bouquets'), findsOneWidget);
    await press(t, find.text('Renew DStv Padi'));
    await snap(t, 'bills-tv');
    await looks(t, 'bills-tv');
    await press(t, find.text('Continue'));
    expect(api.sent('POST', '/v1/bills/purchases'), [
      {'category': 'tv', 'biller_id': 'dstv', 'product_code': 'dstv-padi', 'customer': '7027123456', 'from': 'tools'},
    ]);
    await drain(t);
  });

  // Bought and on its way: done, a green tick and Successful (never a
  // clock); a prepaid meter still waiting for its token keeps its words.
  for (final (what, made, words) in [
    ('airtime', airtime('b10', status: 'sending'), 'Bought'),
    ('a prepaid meter, its token to come', light('b10', status: 'sending'), 'Sent to Ikeja Electric'),
  ]) {
    testWidgets('sent: $what', (t) async {
      phone(t);
      final api = _Api();
      final prepared = {...made, 'status': 'prepared'};
      var now = prepared;
      api.routes['POST /v1/payments/b10/confirm'] = (r) {
        if ((jsonDecode(r.body) as Map<String, dynamic>)['pin'] != '4829') {
          return _json({'error': 'confirm with your PIN', 'code': '', 'step_up': 'required', 'methods': ['pin'], 'pin_limit_kobo': 10000000}, 403);
        }
        now = made;
        return _json({'payment': made}, 202);
      };
      api.routes['GET /v1/payments/b10'] = (_) => {'payment': now};
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => openPay<Object>(c, (_) => PaymentSheet(auth: api.auth(), payment: Payment.fromJson(prepared))))));
      await settle(t);
      await press(t, find.textContaining('Pay ₦'));
      await typePin(t, '4829');
      await settle(t);
      expect(api.sent('POST', '/v1/payments/b10/confirm').last, {'pin': '4829'});
      expect(find.text(words), findsWidgets);
      expect(find.text('Successful'), words == 'Bought' ? findsOneWidget : findsNothing);
      await drain(t);
    });
  }

  testWidgets('no_provider: bills aren’t set up for this business yet', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/bills/billers'] = (_) => _json({'error': 'Turn on Receive money with Taskiem to buy bills.', 'code': 'no_provider'}, 409);
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: BuyBillPage(auth: api.auth(), category: 'data')));
    await settle(t);
    expect(find.text(billsNotSetUp), findsOneWidget);
    expect(find.text('Continue'), findsNothing);
    await snap(t, 'bills-not-set-up');
  });

  // An answer from iswallet that could not be read comes back as no
  // billers at all (docs/integrations/iswallet.md, Bills): said in words,
  // no picker of nothing, the button off.
  for (final (cat, words) in [
    ('airtime', "Airtime isn't available just now. Try again later."),
    ('data', "Data plans aren't available just now. Try again later."),
    ('electricity', "Electricity isn't available just now. Try again later."),
    ('tv', "TV subscriptions aren't available just now. Try again later."),
  ]) {
    testWidgets('no billers: $cat not available just now', (t) async {
      phone(t);
      final api = _Api();
      api.routes['GET /v1/bills/billers'] = (_) => {'billers': <Object>[]};
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => openPay<Object>(c, (_) => BuyBillPage(auth: api.auth(), category: cat)))));
      await settle(t);
      expect(find.text(words), findsOneWidget);
      expect(find.byType(TkPickBox), findsNothing);
      expect(find.text('Choose'), findsNothing);
      expect(boxes(), findsNothing);
      final cta = t.widget<TkCta>(find.ancestor(of: find.text('Continue'), matching: find.byType(TkCta)));
      expect(cta.onTap, isNull);
      await press(t, find.text('Continue'));
      expect(api.sent('POST', '/v1/bills/purchases'), isEmpty);
      if (cat == 'airtime') {
        await snap(t, 'bills-not-available');
        await looks(t, 'bills-not-available');
      }
      await drain(t);
    });
  }

  testWidgets('which_biller: airtime with no network said, the network asked and chosen', (t) async {
    phone(t);
    final api = _Api();
    // A server that sends no prefixes: no network taken from the number.
    api.routes['GET /v1/bills/billers'] = (_) => {
      'billers': [for (final b in _networks) {...b}..remove('prefixes')],
    };
    api.routes['POST /v1/bills/purchases'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['biller_id'] == null) return _json({'error': 'Which network?', 'code': 'which_biller', 'options': _networks.sublist(0, 2)}, 409);
      return _json({'payment': airtime('b8')}, 201);
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => openPay<Object>(c, (_) => BuyBillPage(auth: api.auth(), category: 'airtime')))));
    await settle(t);
    await t.enterText(boxes().at(0), '07031234567');
    await t.enterText(boxes().at(1), '1k');
    await settle(t);
    await press(t, find.text('Continue'));
    expect(find.text('Which network?'), findsOneWidget);
    await press(t, find.text('Airtel').last);
    expect([for (final b in api.sent('POST', '/v1/bills/purchases')) b['biller_id']], [null, 'airtel']);
    expect(find.text('You are buying'), findsOneWidget);
    await drain(t);
  });

  testWidgets('which_product: the bouquet asked again and chosen', (t) async {
    phone(t);
    final api = _Api();
    api.routes['GET /v1/bills/billers'] = (_) => {'billers': _tvs};
    api.routes['GET /v1/bills/billers/dstv/products'] = (_) => {'products': _bouquets};
    api.routes['POST /v1/bills/validate'] = (_) => {'valid': true, 'customer_name': 'ADA OBI', 'current_product': 'dstv-padi'};
    api.routes['POST /v1/bills/purchases'] = (r) {
      final b = jsonDecode(r.body) as Map<String, dynamic>;
      if (b['product_code'] == 'dstv-padi') return _json({'error': 'Which DStv bouquet?', 'code': 'which_product', 'options': _bouquets.sublist(1)}, 409);
      return _json({'payment': tv('b9')}, 201);
    };
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: _Host((c) => openPay<Object>(c, (_) => BuyBillPage(auth: api.auth(), category: 'tv')))));
    await settle(t);
    await press(t, mark('DStv'));
    await t.enterText(boxes().at(0), '7027123456');
    await settle(t);
    expect(find.text('ADA OBI'), findsOneWidget);
    await press(t, find.text('Renew DStv Padi'));
    await press(t, find.text('Continue'));
    expect(find.text('Which DStv bouquet?'), findsOneWidget);
    await press(t, find.text('DStv Compact').last);
    expect([for (final b in api.sent('POST', '/v1/bills/purchases')) b['product_code']], ['dstv-padi', 'dstv-compact']);
    expect(api.sent('POST', '/v1/bills/purchases').last['amount_kobo'], isNull);
    expect(find.text('DStv Compact'), findsWidgets);
    await drain(t);
  });
}
