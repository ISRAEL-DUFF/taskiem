// Airtime, data, electricity and TV (docs/spec/bills-airtime.md §1–§7):
// what a purchase buys and for whom, in words ("₦500 MTN airtime", "1GB
// data, 7 days", "₦10,000 Ikeja Electric prepaid", "DStv Compact"); the
// name the biller found on a meter or smartcard, large as a bank's name
// is, with the meter's address; a prepaid meter's token in groups of four
// with Copy; and buying from the Pay sheet: the kind, the biller, the
// product where there is one, the customer (a saved thing or a number
// typed), the amount where it is not fixed, the meter or smartcard checked
// before Continue, then the same Confirm as a payment (PaymentSheet).

import 'dart:async';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/network_mark.dart' show NetworkMark;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'deal.dart' show dealKobo;
import 'groups.dart' show pickOneOf;
import 'pay_sheet.dart' show PaymentSheet, PayBalanceRow, openPay;
import 'saved_fill.dart' show SavedButton, pickSaved, pickSavedPhone;
import 'words.dart' show naira;

/// The four kinds: the server's category, its words, its icon, a line.
const billKinds = [
  ('airtime', 'Airtime', 'b-phone', 'For a phone, on any network'),
  ('data', 'Data', 'b-data', 'A data plan for a phone'),
  ('electricity', 'Electricity', 'b-bolt', 'A prepaid or postpaid meter'),
  ('tv', 'TV', 'b-tv', 'DStv, GOtv and others'),
];

/// A kind with nothing to buy just now, in words: its list came back empty.
String billsNotAvailable(String category) => switch (category) {
  'data' => "Data plans aren't available just now. Try again later.",
  'electricity' => "Electricity isn't available just now. Try again later.",
  'tv' => "TV subscriptions aren't available just now. Try again later.",
  _ => "Airtime isn't available just now. Try again later.",
};

/// A kind's icon.
String billIcon(String category) => billKinds.where((k) => k.$1 == category).firstOrNull?.$3 ?? 'b-receipt';

String _str(Object? v) => v is String ? v.trim() : '';

/// A data plan's words with "data" in them: "1GB, 7 days" as "1GB data,
/// 7 days".
String dataPlanWords(String plan) {
  final i = plan.indexOf(',');
  if (i < 0) return plan.toLowerCase().contains('data') ? plan : '$plan data';
  return '${plan.substring(0, i)} data${plan.substring(i)}';
}

/// What a purchase buys, in a line: "₦500 MTN airtime", "1GB data, 7
/// days", "₦10,000 Ikeja Electric prepaid", "DStv Compact".
String billWhat(Payment p) {
  final b = p.bill!;
  final product = _str(b.product);
  return switch (b.category) {
    'airtime' => '${naira(p.amountKobo)} ${b.biller} airtime',
    'data' => product.isEmpty ? '${b.biller} data' : dataPlanWords(product),
    'electricity' => [naira(p.amountKobo), b.biller, _str(b.meterType)].where((w) => w.isNotEmpty).join(' '),
    _ => product.isEmpty ? b.biller : product,
  };
}

/// What it buys under the amount on its Confirm (the amount is over it):
/// "MTN airtime", "MTN 1GB data, 7 days", "Ikeja Electric prepaid", "DStv
/// Compact".
String billWhatShort(Payment p) {
  final b = p.bill!;
  final product = _str(b.product);
  return switch (b.category) {
    'airtime' => '${b.biller} airtime',
    'data' => product.isEmpty ? '${b.biller} data' : '${b.biller} ${dataPlanWords(product)}',
    'electricity' => [b.biller, _str(b.meterType)].where((w) => w.isNotEmpty).join(' '),
    _ => product.isEmpty ? b.biller : product,
  };
}

/// The number it is for, as its kind calls it: "MTN ••4567", "Meter
/// ••5678", "Smartcard ••3456".
String billWho(Payment p) {
  final b = p.bill!;
  return switch (b.customerField) {
    'meter_number' => 'Meter ${b.customer}',
    'smartcard_number' => 'Smartcard ${b.customer}',
    _ => '${b.biller} ${b.customer}',
  };
}

/// The name the biller found on the meter or smartcard; '' for a phone.
String billName(Payment p) => _str(p.bill?.customerName).isNotEmpty ? _str(p.bill!.customerName) : _str(p.accountName);

/// A token's digits in groups of four: "1234 5678 9012 3456 7890".
String tokenGroups(String token) {
  final d = token.replaceAll(RegExp(r'\D'), '');
  if (d.isEmpty) return token.trim();
  return [for (var i = 0; i < d.length; i += 4) d.substring(i, i + 4 > d.length ? d.length : i + 4)].join(' ');
}

/// The name found, large in the accent with its tick, as a bank's name is
/// shown under the bank; under it the number masked and a meter's address.
class BillFor extends StatelessWidget {
  const BillFor({super.key, required this.payment, this.center = false});
  final Payment payment;
  final bool center;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = payment;
    final name = billName(p);
    final address = _str(p.bill!.address);
    final under = [billWho(p), if (address.isNotEmpty) address].join(' · ');
    final align = center ? CrossAxisAlignment.center : CrossAxisAlignment.start;
    return Semantics(
      container: true,
      label: [if (name.isNotEmpty) '${p.bill!.biller} says $name', under].join('. '),
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: align,
        children: [
          if (name.isNotEmpty)
            Row(
              mainAxisSize: center ? MainAxisSize.min : MainAxisSize.max,
              children: [
                Container(
                  width: 22,
                  height: 22,
                  decoration: BoxDecoration(color: look.chipOn, shape: BoxShape.circle),
                  alignment: Alignment.center,
                  child: TkIcon('b-check', size: 14, stroke: 3, color: look.accent),
                ),
                const SizedBox(width: 8),
                Flexible(child: Text(name, style: tkText(size: 17, weight: 700, lineHeight: 1.3, letterSpacing: 0.2, color: look.accent))),
              ],
            ),
          Text(under, textAlign: center ? TextAlign.center : TextAlign.start, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
        ],
      ),
    );
  }
}

/// A prepaid meter's token, shown to type into the meter: its digits in
/// groups of four, large, with Copy. iswallet gives no units, so none are
/// shown.
class BillToken extends StatelessWidget {
  const BillToken({super.key, required this.token});
  final String token;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final groups = tokenGroups(token);
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 6, 6, 14),
      decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(16)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text('Token for the meter', style: tkText(size: 13, weight: 500, lineHeight: 1.3, color: t.muted)),
              ),
              TkTextButton(
                label: 'Copy',
                semantics: 'Copy the token',
                onTap: () async {
                  await Clipboard.setData(ClipboardData(text: token.replaceAll(RegExp(r'\D'), '')));
                  if (context.mounted) showTkToast(context, 'Token copied');
                },
              ),
            ],
          ),
          // On one line, as it is typed into the meter; smaller where it
          // does not fit.
          Semantics(
            label: 'Token ${groups.replaceAll(' ', ', ')}',
            excludeSemantics: true,
            child: Padding(
              padding: const EdgeInsets.only(right: 10),
              child: FittedBox(
                fit: BoxFit.scaleDown,
                alignment: Alignment.centerLeft,
                child: Text(groups, maxLines: 1, style: tkFigure(context, size: 24).copyWith(letterSpacing: 0.8)),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

// --- buying from the Pay sheet ---

/// The Pay sheet's way in: the four kinds to choose from, then the form of
/// the one chosen. Closes with the purchase once it is sent, or null.
Future<Payment?> buyBills(BuildContext context, Auth auth, {String from = 'tools', String? where}) async {
  final kind = await pickOneOf(
    context,
    title: 'Airtime, data and bills',
    choices: [for (final k in billKinds) (k.$1, k.$2, k.$4)],
    icons: {for (final k in billKinds) k.$1: k.$3},
  );
  if (kind == null || !context.mounted) return null;
  return openPay<Payment>(context, (_) => BuyBillPage(auth: auth, category: kind, from: from, where: where));
}

/// Said when the business has no payments account that sells bills.
const billsNotSetUp = 'Bills aren’t set up for this business yet';

/// Quick amounts, in naira, as banks' apps offer them: airtime's, and a
/// meter's. Only those within the biller's range are shown.
const airtimeQuickNaira = [100, 200, 500, 1000, 2000, 5000];
const lightQuickNaira = [1000, 2000, 5000, 10000, 20000];

/// The groups of data plans, by how long they last.
const dataPlanGroups = ['Daily', 'Weekly', 'Monthly', 'Other'];

/// A data plan's group by its days: Daily (a day at most), Weekly (2 to 7),
/// Monthly (8 to 31), else Other (longer, or not said).
String dataPlanGroup(int? days) {
  final d = days ?? 0;
  if (d <= 0) return 'Other';
  if (d <= 1) return 'Daily';
  if (d <= 7) return 'Weekly';
  if (d <= 31) return 'Monthly';
  return 'Other';
}

/// A Nigerian phone number as it is written at home: "+234 803 …" as
/// "0803…"; other numbers as typed, without spaces.
String localPhone(String s) {
  final d = s.replaceAll(RegExp(r'[^\d+]'), '');
  final digits = d.replaceAll('+', '');
  if (digits.startsWith('234') && digits.length == 13) return '0${digits.substring(3)}';
  return d;
}

/// The biller of [billers] whose network a number is on, by its prefixes
/// (the longest that fits); null while too short or not known.
BillBiller? billerOfNumber(List<BillBiller> billers, String number) {
  final d = localPhone(number).replaceAll('+', '');
  if (d.length < 4) return null;
  BillBiller? best;
  var bestLen = 0;
  for (final b in billers) {
    for (final p in b.prefixes ?? const <String>[]) {
      if (p.length > bestLen && d.startsWith(p)) (best, bestLen) = (b, p.length);
    }
  }
  return best;
}

/// One kind's page, in the order people know from their banks' apps:
/// airtime and data the number first (typed, Saved or My number), its
/// network taken from it and shown as the networks' marks, then the
/// amount (quick amounts or typed) or the plan (by how long it lasts);
/// electricity the company, prepaid or postpaid, the meter (checked with
/// the biller, its name and address shown), then the amount; TV the
/// provider, the smartcard (checked, its bouquet now), then Renew or
/// another bouquet. Continue, then Confirm.
class BuyBillPage extends StatefulWidget {
  const BuyBillPage({super.key, required this.auth, required this.category, this.from = 'tools', this.where});
  final Auth auth;
  final String category;
  final String from;
  final String? where;

  @override
  State<BuyBillPage> createState() => _BuyBillPageState();
}

class _BuyBillPageState extends State<BuyBillPage> {
  List<BillBiller>? _billers;
  bool _notSetUp = false;
  String? _loadError;
  BillBiller? _biller;
  // The network was taken from the number's prefix (not tapped).
  bool _fromNumber = false;
  // The network the number's prefix last said, so a network tapped stays
  // until the number says another.
  String? _numberSays;
  List<BillProduct>? _products;
  BillProduct? _product;
  // Prepaid or postpaid: a meter's side is its company's plan, so it is
  // said before the meter is checked (never tried one side, then the
  // other).
  String _meterType = '';
  String _group = '';
  final _number = TextEditingController();
  final _amount = TextEditingController();
  // A saved thing picked: its id while the number is still its own.
  ({String id, String number})? _saved;
  bool _picking = false;
  ValidateBillCustomerResponse? _check;
  String? _checkedFor;
  String? _checkError;
  bool _checking = false;
  bool _busy = false;
  String? _error;
  Payment? _payment;

  String get _cat => widget.category;
  bool get _phone => _cat == 'airtime' || _cat == 'data';
  bool get _fixed => _cat == 'data' || _cat == 'tv' || (_biller?.fixedPrice ?? false);
  String get _kindWords => billKinds.firstWhere((k) => k.$1 == _cat).$2;

  /// The person's own phone, where the app knows it.
  String? get _myNumber {
    final p = widget.auth.me?.user?.phone;
    if (p is! String || p.trim().isEmpty) return null;
    return localPhone(p);
  }

  @override
  void initState() {
    super.initState();
    _number.addListener(_numberChanged);
    _amount.addListener(() => setState(() {}));
    unawaited(_loadBillers());
  }

  @override
  void dispose() {
    _number.dispose();
    _amount.dispose();
    super.dispose();
  }

  Future<void> _loadBillers() async {
    try {
      final r = await widget.auth.api.listBillBillers(category: _cat);
      if (!mounted) return;
      setState(() => (_billers = r.billers, _loadError = null));
      if (r.billers.length == 1) _chooseBiller(r.billers.single);
      _numberChanged();
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => e.body['code'] == 'no_provider' ? _notSetUp = true : _loadError = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _loadError = errorWords(e));
    }
  }

  /// A company's meter sides: those it says, else prepaid and postpaid.
  List<String> _meterTypes(BillBiller b) {
    final said = [for (final x in (b.meterTypes is List ? b.meterTypes as List : const [])) '$x'];
    return said.isNotEmpty ? said : const ['prepaid', 'postpaid'];
  }

  void _chooseBiller(BillBiller b, {bool fromNumber = false}) {
    final same = _biller?.id == b.id;
    setState(() {
      _biller = b;
      _fromNumber = fromNumber;
      if (!same) {
        _product = null;
        _products = null;
        final types = _meterTypes(b);
        _meterType = types.contains(_meterType) ? _meterType : (types.length == 1 ? types.single : '');
      }
    });
    if (!same && _fixed) unawaited(_loadProducts(b));
    _numberChanged();
  }

  Future<void> _loadProducts(BillBiller b) async {
    try {
      final r = await widget.auth.api.listBillProducts(id: b.id);
      if (mounted && _biller?.id == b.id) setState(() => _products = r.products);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _pickBiller() async {
    final list = _billers;
    if (list == null || list.isEmpty) return;
    final id = await pickOneOf(
      context,
      title: _whichBiller,
      value: _biller?.id,
      choices: [for (final b in list) (b.id, b.name, _billerLine(b))],
    );
    final b = list.where((x) => x.id == id).firstOrNull;
    if (b != null && mounted) _chooseBiller(b);
  }

  String get _whichBiller => switch (_cat) {
    'electricity' => 'Which electricity company?',
    'tv' => 'Which TV provider?',
    _ => 'Which network?',
  };

  String _billerLine(BillBiller b) {
    if (b.fixedPrice || b.minAmountKobo <= 0 || b.maxAmountKobo <= 0) return '';
    return '${naira(b.minAmountKobo)} to ${naira(b.maxAmountKobo)}';
  }

  String _productLine(BillProduct p) => [if (p.amountKobo > 0) naira(p.amountKobo), if ((p.validityDays ?? 0) > 0) _days(p.validityDays!)].join(' · ');

  static String _days(int d) => d == 1 ? '1 day' : '$d days';

  /// A saved thing for the number: a saved phone for airtime and data (its
  /// network with it), an account with the provider for electricity and
  /// TV (its company or provider, and the meter's type once checked).
  Future<void> _pickSaved() async {
    setState(() => _picking = true);
    try {
      if (_phone) {
        final phone = await pickSavedPhone(context, widget.auth);
        if (phone != null && mounted) {
          _saved = null;
          _number.text = localPhone(phone);
        }
        return;
      }
      final type = _cat == 'tv' ? 'tv' : 'electricity';
      final x = await pickSaved(
        context,
        widget.auth,
        kind: 'provider_account',
        title: _cat == 'tv' ? 'Saved TV accounts' : 'Saved meters',
        fits: (x) => (x.details.type ?? '').isEmpty || x.details.type == type,
      );
      final n = (x?.details.number ?? '').trim();
      if (x == null || n.isEmpty || !mounted) return;
      // Its provider, where it says one of the billers.
      final said = (x.details.provider ?? '').toLowerCase();
      final b = (_billers ?? const <BillBiller>[]).where((b) => said.isNotEmpty && (said.contains(b.shortName.toLowerCase()) || b.name.toLowerCase().contains(said))).firstOrNull;
      if (b != null) _chooseBiller(b);
      // Bought by its id when it is the business's (or a person's own,
      // in a personal account); else by the number it holds.
      _saved = x.owner != 'mine' || widget.auth.personal ? (id: x.id, number: n) : null;
      _number.text = n;
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  String get _typed => _number.text.replaceAll(RegExp(r'[\s-]'), '');

  /// The number to check with the biller: a meter or smartcard of ten
  /// digits or more, with the biller chosen (and a meter's side said).
  String? get _toCheck {
    if (_phone || _biller == null) return null;
    final n = _typed;
    if (!RegExp(r'^\d{10,13}$').hasMatch(n)) return null;
    return _cat == 'electricity' && _meterType.isEmpty && _product == null ? null : n;
  }

  String get _checkKey => '${_biller?.id}|$_meterType|${_cat == 'electricity' ? _product?.code ?? '' : ''}|${_toCheck ?? ''}';

  void _numberChanged() {
    if (_saved != null && _saved!.number.replaceAll(RegExp(r'[\s-]'), '') != _typed) _saved = null;
    if (_phone) _networkFromNumber();
    if (mounted) setState(() {});
    if (_toCheck == null) {
      if (_checkedFor != null) setState(() => (_check = null, _checkedFor = null, _checkError = null));
      return;
    }
    if (_checkKey != _checkedFor) unawaited(_validate());
  }

  /// The network the number is on, by its first digits: chosen when the
  /// number says another than it said before (a network tapped, for a
  /// number moved to another network, stays until then).
  void _networkFromNumber() {
    final list = _billers;
    if (list == null) return;
    final b = billerOfNumber(list, _typed);
    if (b?.id == _numberSays) return;
    _numberSays = b?.id;
    if (b != null) {
      _chooseBiller(b, fromNumber: true);
    } else if (_fromNumber) {
      setState(() => (_biller = null, _fromNumber = false, _products = null, _product = null));
    }
  }

  Future<void> _validate() async {
    final key = _checkKey;
    final n = _toCheck!;
    setState(() => (_checkedFor = key, _check = null, _checkError = null, _checking = true));
    try {
      final r = await widget.auth.api.validateBillCustomer(
        body: ValidateBillCustomerRequest(
          billerId: _biller!.id,
          category: _cat,
          customer: n,
          meterType: _meterType.isNotEmpty ? _meterType : null,
          productCode: _cat == 'electricity' ? _product?.code : null,
        ),
      );
      if (mounted && _checkedFor == key) setState(() => _check = r);
    } on ApiError catch (e) {
      // An electricity company whose plans don't say which side they are:
      // its plans are offered to pick from, then the meter is checked again.
      final options = e.body['options'];
      if (e.body['code'] == 'which_product' && options is List && options.isNotEmpty && mounted && _checkedFor == key) {
        setState(() => _checking = false);
        final list = [for (final o in options) BillProduct.fromJson(o as Map<String, dynamic>)];
        final code = await pickOneOf(context, title: e.message, choices: [for (final p in list) (p.code, p.name, _productLine(p))]);
        final p = list.where((x) => x.code == code).firstOrNull;
        if (!mounted || _checkedFor != key) return;
        if (p == null) {
          setState(() => _checkError = e.message);
          return;
        }
        setState(() => (_products = list, _product = p, _meterType = (p.meterType ?? _meterType)));
        // Checked again, on the plan picked.
        _numberChanged();
        return;
      }
      if (mounted && _checkedFor == key) setState(() => _checkError = errorWords(e));
    } on Object catch (e) {
      if (mounted && _checkedFor == key) setState(() => _checkError = errorWords(e));
    } finally {
      if (mounted && _checkedFor == key) setState(() => _checking = false);
    }
  }

  int? get _kobo => dealKobo(_amount.text.trim());

  // The least and most a biller sells, when it says them (0: not said;
  // iswallet's say no most).
  int? _said(int? k) => k != null && k > 0 ? k : null;
  int? get _minKobo =>
      _said(_check?.minAmountKobo) ?? _said(_biller?.minAmountKobo) ?? _billers?.map((b) => _said(b.minAmountKobo)).nonNulls.fold<int?>(null, (a, b) => a == null || b < a ? b : a);
  int? get _maxKobo => _biller != null ? _said(_biller!.maxAmountKobo) : _billers?.map((b) => _said(b.maxAmountKobo)).nonNulls.fold<int?>(null, (a, b) => a == null || b > a ? b : a);

  /// What is missing or wrong, for Continue to wait on: where it is
  /// ('number' or 'amount') and its words ('' when nothing needs saying).
  ({String at, String words})? get _problem {
    const wait = (at: '', words: '');
    if (_billers == null) return wait;
    if (_biller == null && _cat != 'airtime') return wait;
    final n = _typed;
    if (n.isEmpty) return wait;
    if (_phone && !RegExp(r'^\+?\d{10,14}$').hasMatch(n)) {
      final digits = n.replaceAll(RegExp(r'\D'), '');
      return digits.length < 11 && RegExp(r'^\+?\d*$').hasMatch(n) ? wait : (at: 'number', words: 'A phone number is 11 digits, like 0803 123 4567.');
    }
    if (!_phone) {
      if (_toCheck == null) return n.length > 13 || RegExp(r'\D').hasMatch(n) ? (at: 'number', words: 'A ${_cat == 'tv' ? 'smartcard' : 'meter'} number is 10 to 13 digits.') : wait;
      if (_check?.valid != true) return wait;
    }
    if (_fixed && _product == null) return wait;
    if (!_fixed) {
      final k = _kobo;
      if (_amount.text.trim().isEmpty) return wait;
      if (k == null || k < 100) return (at: 'amount', words: 'Say how much, like 500 or 5k.');
      // Billers sell whole naira only (iswallet's FRACTIONAL_AMOUNT).
      if (k % 100 != 0) return (at: 'amount', words: 'Bills are bought in whole naira, like 500 or 1,000.');
      final min = _minKobo, max = _maxKobo;
      if (min != null && k < min) return (at: 'amount', words: 'At least ${naira(min)}.');
      if (max != null && k > max) return (at: 'amount', words: 'At most ${naira(max)}.');
    }
    return null;
  }

  /// On You a purchase is asked with its Idempotency-Key (personal-money.md
  /// §5): a retry buys it once.
  final _key = RequestKey();
  Future<Payment> _post(CreateBillPurchaseRequest b) async {
    if (!widget.auth.isYou) return (await widget.auth.api.createBillPurchase(body: b)).payment;
    final p = (await widget.auth.api.youCreateBillPurchase(body: YouCreateBillPurchaseRequest.fromJson(b.toJson()), idempotencyKey: _key.of(b.toJson()))).payment;
    _key.done();
    return p;
  }

  CreateBillPurchaseRequest _body() => CreateBillPurchaseRequest(
    category: _cat,
    billerId: _biller?.id,
    productCode: _fixed || _cat == 'electricity' ? _product?.code : null,
    customer: _saved == null ? _typed : null,
    savedId: _saved?.id,
    amountKobo: _fixed ? null : _kobo,
    meterType: _meterType.isEmpty ? null : _meterType,
    from: widget.from,
    where: widget.where,
  );

  /// The purchase prepared: nothing is bought. A biller or product the
  /// server asks for is chosen here, then it is prepared again.
  Future<void> _prepare() async {
    setState(() => (_busy = true, _error = null));
    try {
      for (var tries = 0; tries < 3; tries++) {
        try {
          final p = await _post(_body());
          if (mounted) setState(() => _payment = p);
          return;
        } on ApiError catch (e) {
          final code = e.body['code'];
          final options = e.body['options'];
          if (code == 'no_provider') {
            if (mounted) setState(() => _notSetUp = true);
            return;
          }
          if ((code != 'which_biller' && code != 'which_product') || options is! List || options.isEmpty || !mounted) rethrow;
          if (code == 'which_biller') {
            final list = [for (final o in options) BillBiller.fromJson(o as Map<String, dynamic>)];
            final id = await pickOneOf(context, title: e.message, choices: [for (final b in list) (b.id, b.name, _billerLine(b))]);
            final b = list.where((x) => x.id == id).firstOrNull;
            if (b == null || !mounted) return;
            setState(() => _billers ??= list);
            _chooseBiller(b);
          } else {
            final list = [for (final o in options) BillProduct.fromJson(o as Map<String, dynamic>)];
            final code = await pickOneOf(context, title: e.message, choices: [for (final p in list) (p.code, _cat == 'data' ? dataPlanWords(p.name) : p.name, _productLine(p))]);
            final p = list.where((x) => x.code == code).firstOrNull;
            if (p == null || !mounted) return;
            // A meter's plan (bought at any amount) is its side.
            setState(() => (_products = list, _product = p, _meterType = (p.meterType ?? _meterType)));
          }
        }
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The name the biller found, under the number; or why it was not found.
  Widget? _found() {
    if (_toCheck == null) return null;
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final what = _cat == 'tv' ? 'smartcard' : 'meter';
    if (_checking) return Text('Checking the $what…', style: tkText(size: 14, color: t.muted));
    final err = _checkError;
    final c = _check;
    if (err != null || (c != null && !c.valid)) {
      return Semantics(
        liveRegion: true,
        child: Text(err ?? "We couldn't find that number with ${_biller!.name}. Check it and try again.", style: tkText(size: 14, lineHeight: 1.35, color: t.danger)),
      );
    }
    if (c == null) return null;
    final name = (c.customerName ?? '').trim();
    final under = [
      if ((c.address ?? '').trim().isNotEmpty) c.address!.trim(),
      if ((c.currentProduct ?? '').trim().isNotEmpty) 'On ${_productName(c.currentProduct!.trim())} now',
      if ((c.outstandingKobo ?? 0) > 0) 'Owes ${naira(c.outstandingKobo!)}',
    ].join(' · ');
    return Semantics(
      liveRegion: true,
      label: '${_biller!.name} says ${name.isEmpty ? 'the $what is right' : name}${under.isEmpty ? '' : '. $under'}',
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                width: 22,
                height: 22,
                decoration: BoxDecoration(color: look.chipOn, shape: BoxShape.circle),
                alignment: Alignment.center,
                child: TkIcon('b-check', size: 14, stroke: 3, color: look.accent),
              ),
              const SizedBox(width: 8),
              Expanded(child: Text(name.isEmpty ? 'Found' : name, style: tkText(size: 16, weight: 700, letterSpacing: 0.2, color: look.accent))),
            ],
          ),
          if (under.isNotEmpty) Padding(padding: const EdgeInsets.only(left: 30), child: Text(under, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted))),
        ],
      ),
    );
  }

  /// A bouquet's name by its code, where the list has it.
  String _productName(String code) => (_products ?? const <BillProduct>[]).where((p) => p.code == code).firstOrNull?.name ?? code;

  /// The networks or TV providers as their marks, the one chosen ringed.
  Widget _marks() {
    final list = _billers ?? const <BillBiller>[];
    return Semantics(
      container: true,
      label: _whichBiller,
      explicitChildNodes: true,
      child: Wrap(
        spacing: 6,
        runSpacing: 10,
        children: [
          for (final b in list)
            NetworkMark(
              name: b.shortName.isEmpty ? b.name : b.shortName,
              on: _biller?.id == b.id,
              onTap: () {
                _numberSays = billerOfNumber(list, _typed)?.id;
                _chooseBiller(b);
              },
            ),
        ],
      ),
    );
  }

  /// The number's field: the box and Saved; for a phone, My number under it.
  Widget _numberField(String? error) {
    // The biller's own words for it when it says them ("IUC number").
    final label = (_biller?.customerRefLabel ?? '').trim();
    final numberLabel = label.isNotEmpty
        ? label
        : switch (_cat) {
            'electricity' => 'Meter number',
            'tv' => 'Smartcard or IUC number',
            _ => 'Phone number',
          };
    final mine = _phone ? _myNumber : null;
    return TkKitField(
      label: numberLabel,
      error: error,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: TkTextBox(controller: _number, size: 16, height: 46, phone: _phone, digits: _phone ? null : 13, max: _phone ? 16 : null, plain: true),
              ),
              const SizedBox(width: 8),
              SavedButton(
                semantics: _phone ? 'A saved phone number' : 'A saved ${_cat == 'tv' ? 'TV account' : 'meter'}',
                picking: _picking,
                busy: _busy,
                onPressed: () => unawaited(_pickSaved()),
              ),
            ],
          ),
          if (mine != null)
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: TkTextButton(
                label: 'My number',
                semantics: 'Use my number, $mine',
                onTap: () {
                  _saved = null;
                  _number.text = mine;
                },
              ),
            ),
        ],
      ),
    );
  }

  /// The amount: quick amounts as pills (those within the range), and the
  /// box for any other.
  Widget _amountField(List<int> quick, String? error) {
    final min = _minKobo, max = _maxKobo;
    final offered = [
      for (final n in quick)
        if ((min == null || n * 100 >= min) && (max == null || n * 100 <= max)) n * 100,
    ];
    return TkKitField(
      label: 'Amount',
      field: false,
      error: error,
      hint: min == null || max == null ? null : '${naira(min)} to ${naira(max)}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (offered.isNotEmpty) ...[
            TkChoiceChips<int>(
              label: 'Quick amounts',
              chips: [for (final k in offered) (k, naira(k))],
              on: _kobo ?? -1,
              onPick: (k) => _amount.text = naira(k).replaceAll('₦', ''),
            ),
            const SizedBox(height: 10),
          ],
          TkTextBox(controller: _amount, size: 18, height: 46, money: true, prefix: '₦', max: 20, hint: 'Other amount'),
        ],
      ),
    );
  }

  /// A plan or bouquet to choose, as a row: what it is, how long, its price.
  Widget _productRow(BillProduct p, {String? title, String? sub}) {
    final on = _product?.code == p.code;
    final days = (p.validityDays ?? 0) > 0 ? _days(p.validityDays!) : '';
    final comma = p.name.indexOf(',');
    final words = title ?? (_cat == 'data' ? dataPlanWords(comma < 0 ? p.name : p.name.substring(0, comma)) : p.name);
    final line = sub ?? (days.isNotEmpty ? days : (comma < 0 ? '' : p.name.substring(comma + 1).trim()));
    return Semantics(
      selected: on,
      child: TkListRow(
        title: words,
        sub: line,
        icon: _cat == 'data' ? 'b-data' : 'b-tv',
        amountKobo: p.amountKobo,
        chevron: false,
        trailing: TkTick(on),
        semanticsLabel: [words, line, naira(p.amountKobo)].where((w) => w.isNotEmpty).join(', '),
        onTap: () => setState(() => _product = p),
      ),
    );
  }

  /// Data plans grouped by how long they last, a group at a time.
  List<Widget> _plans() {
    final t = TkTheme.tokens(context);
    final list = _products;
    if (_biller == null) return const [];
    if (list == null) return [Padding(padding: const EdgeInsets.fromLTRB(4, 8, 4, 0), child: Text('Loading the plans…', style: tkText(size: 14, color: t.muted)))];
    if (list.isEmpty) return [Padding(padding: const EdgeInsets.fromLTRB(4, 8, 4, 0), child: Text(billsNotAvailable('data'), style: tkText(size: 14, color: t.muted)))];
    final groups = [for (final g in dataPlanGroups) if (list.any((p) => dataPlanGroup(p.validityDays) == g)) g];
    final group = groups.contains(_group) ? _group : (_product != null ? dataPlanGroup(_product!.validityDays) : groups.first);
    return [
      TkChips<String>(
        label: 'How long the plan lasts',
        chips: [for (final g in groups) (g, g)],
        on: group,
        onPick: (g) => setState(() => _group = g),
        padding: const EdgeInsets.fromLTRB(0, 4, 0, 4),
      ),
      TkSection(
        children: [for (final p in list.where((p) => dataPlanGroup(p.validityDays) == group)) _productRow(p)],
      ),
    ];
  }

  /// TV's bouquets: Renew the one the smartcard is on first, where the
  /// list has it, then the others.
  List<Widget> _bouquets() {
    final t = TkTheme.tokens(context);
    final list = _products;
    if (_biller == null) return const [];
    if (list == null) return [Padding(padding: const EdgeInsets.fromLTRB(4, 8, 4, 0), child: Text('Loading the bouquets…', style: tkText(size: 14, color: t.muted)))];
    final now = (_check?.valid ?? false) ? (_check?.currentProduct ?? '').trim() : '';
    // By its code, or its name where the biller answers that.
    final current = now.isEmpty ? null : list.where((p) => p.code == now).firstOrNull ?? list.where((p) => p.name.toLowerCase() == now.toLowerCase()).firstOrNull;
    if (current == null) return [TkSection(title: 'Bouquets', children: [for (final p in list) _productRow(p)])];
    return [
      TkSection(
        children: [_productRow(current, title: 'Renew ${current.name}', sub: (current.validityDays ?? 0) > 0 ? _days(current.validityDays!) : 'The bouquet it is on')],
      ),
      TkSection(title: 'Other bouquets', children: [for (final p in list.where((p) => p.code != current.code)) _productRow(p)]),
    ];
  }

  List<Widget> _page(({String at, String words})? problem) {
    final b = _biller;
    String? at(String where) => problem != null && problem.at == where && problem.words.isNotEmpty ? problem.words : null;
    final found = _found();
    final types = b == null ? const <String>[] : _meterTypes(b);
    final network = TkKitField(
      label: _cat == 'tv' ? 'TV provider' : 'Network',
      field: false,
      hint: _phone && _fromNumber ? 'From the number' : null,
      child: _marks(),
    );
    return switch (_cat) {
      'airtime' || 'data' => [
        TkFormGroup(
          children: [
            _numberField(at('number')),
            network,
            if (_cat == 'airtime') _amountField(airtimeQuickNaira, at('amount')),
          ],
        ),
        if (_cat == 'data') ..._plans(),
      ],
      'electricity' => [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Electricity company',
              field: false,
              child: TkPickBox(label: _whichBiller, shown: b?.name ?? 'Choose', onTap: () => unawaited(_pickBiller())),
            ),
            if (types.length > 1)
              TkKitField(
                label: 'Meter type',
                field: false,
                child: TkChoiceChips<String>(
                  label: 'Prepaid or postpaid',
                  chips: [for (final x in types) (x, x[0].toUpperCase() + x.substring(1))],
                  on: _meterType,
                  onPick: (v) {
                    setState(() => (_meterType = v, _product = null));
                    _numberChanged();
                  },
                ),
              ),
            _numberField(at('number')),
            ?(found == null ? null : Padding(padding: const EdgeInsets.only(left: 4), child: found)),
            _amountField(lightQuickNaira, at('amount')),
          ],
        ),
      ],
      _ => [
        TkFormGroup(
          children: [
            network,
            _numberField(at('number')),
            ?(found == null ? null : Padding(padding: const EdgeInsets.only(left: 4), child: found)),
          ],
        ),
        ..._bouquets(),
      ],
    };
  }

  @override
  Widget build(BuildContext context) {
    final p = _payment;
    if (p != null) {
      return PaymentSheet(key: ValueKey(p.id), auth: widget.auth, payment: p, fresh: true, onBack: () => setState(() => _payment = null));
    }
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final problem = _problem;
    final ready = !_notSetUp && _loadError == null;
    // Nothing to buy just now: the list came back empty (or could not be
    // read, docs/integrations/iswallet.md, Bills). Said in words, with
    // nothing to pick and the button off.
    final none = ready && (_billers?.isEmpty ?? false);
    return TkPageScreen(
      title: _kindWords,
      backLabel: 'Back',
      foot: ready ? TkCta(label: _busy ? 'Checking…' : 'Continue', onTap: none || _busy || problem != null ? null : _prepare) : null,
      children: [
        if (none)
          TkCallout(
            leading: TkSquare(billIcon(_cat), color: look.teal),
            title: billsNotAvailable(_cat),
            color: look.teal,
          )
        else if (_notSetUp)
          TkCallout(
            leading: TkSquare(billIcon(_cat), color: look.teal),
            title: billsNotSetUp,
            sub: 'An owner turns on Receive money with Taskiem; then airtime, data, electricity and TV are bought from its wallet.',
            subLines: 4,
            color: look.teal,
          )
        else if (_loadError != null)
          TkCallout(
            leading: TkSquare('b-x', color: look.red),
            title: 'The ${_kindWords.toLowerCase()} list did not come',
            sub: _loadError,
            subLines: 4,
            color: look.red,
            button: 'Try again',
            onPressed: () {
              setState(() => _loadError = null);
              unawaited(_loadBillers());
            },
          )
        else if (_billers == null)
          Padding(padding: const EdgeInsets.fromLTRB(4, 12, 4, 0), child: Text('Loading…', style: tkText(size: 14, color: t.muted)))
        else ...[
          PayBalanceRow(auth: widget.auth),
          ..._page(problem),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 12, 4, 0),
              child: Semantics(
                liveRegion: true,
                child: Text('Not ready to buy: $_error', style: tkText(size: 14, lineHeight: 1.35, color: t.danger)),
              ),
            ),
        ],
      ],
    );
  }
}
