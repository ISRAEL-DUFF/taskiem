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
/// groups of four, large, with Copy; and the units it buys.
class BillToken extends StatelessWidget {
  const BillToken({super.key, required this.token, this.units});
  final String token;
  final String? units;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final groups = tokenGroups(token);
    final u = (units ?? '').trim();
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 6, 6, 14),
      decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(16)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(u.isEmpty ? 'Token for the meter' : 'Token for the meter · $u', style: tkText(size: 13, weight: 500, lineHeight: 1.3, color: t.muted)),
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
            label: 'Token ${groups.replaceAll(' ', ', ')}${u.isEmpty ? '' : '. $u'}',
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

/// One kind's form: the biller, the product, the meter type, the number,
/// the amount; the meter or smartcard checked with the biller and its
/// name shown before Continue; then Confirm.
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
  List<BillProduct>? _products;
  BillProduct? _product;
  String _meterType = '';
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
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() => e.body['code'] == 'no_provider' ? _notSetUp = true : _loadError = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _loadError = errorWords(e));
    }
  }

  List<String> _meterTypes(BillBiller b) => [for (final x in (b.meterTypes is List ? b.meterTypes as List : const [])) '$x'];

  void _chooseBiller(BillBiller b) {
    final same = _biller?.id == b.id;
    setState(() {
      _biller = b;
      if (!same) {
        _product = null;
        _products = null;
        final types = _meterTypes(b);
        _meterType = types.contains(_meterType) ? _meterType : (types.isEmpty ? '' : types.first);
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
    if (b.fixedPrice) return '';
    return '${naira(b.minAmountKobo)} to ${naira(b.maxAmountKobo)}';
  }

  String _productLine(BillProduct p) => [naira(p.amountKobo), if ((p.validityDays ?? 0) > 0) '${p.validityDays} days'].join(' · ');

  Future<void> _pickProduct() async {
    final list = _products;
    if (list == null || list.isEmpty) return;
    final code = await pickOneOf(
      context,
      title: _cat == 'tv' ? 'Which bouquet?' : 'Which plan?',
      value: _product?.code,
      choices: [for (final p in list) (p.code, _cat == 'data' ? dataPlanWords(p.name) : p.name, _productLine(p))],
    );
    final p = list.where((x) => x.code == code).firstOrNull;
    if (p != null && mounted) setState(() => _product = p);
  }

  /// A saved thing for the number: a saved phone for airtime and data, an
  /// account with the provider for electricity and TV.
  Future<void> _pickSaved() async {
    setState(() => _picking = true);
    try {
      if (_phone) {
        final phone = await pickSavedPhone(context, widget.auth);
        if (phone != null && mounted) {
          _saved = null;
          _number.text = phone;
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
      // Bought by its id when it is the business's (or a person's own,
      // in a personal account); else by the number it holds.
      _saved = x.owner != 'mine' || widget.auth.personal ? (id: x.id, number: n) : null;
      _number.text = n;
      // Its provider, where it says one of the billers.
      final said = (x.details.provider ?? '').toLowerCase();
      final b = (_billers ?? const <BillBiller>[]).where((b) => said.isNotEmpty && (said.contains(b.shortName.toLowerCase()) || b.name.toLowerCase().contains(said))).firstOrNull;
      if (b != null && _biller == null) _chooseBiller(b);
    } finally {
      if (mounted) setState(() => _picking = false);
    }
  }

  String get _typed => _number.text.replaceAll(RegExp(r'[\s-]'), '');

  /// The number to check with the biller: a meter or smartcard of ten
  /// digits or more, with the biller chosen.
  String? get _toCheck {
    if (_phone || _biller == null) return null;
    final n = _typed;
    return RegExp(r'^\d{10,13}$').hasMatch(n) ? n : null;
  }

  String get _checkKey => '${_biller?.id}|$_meterType|${_toCheck ?? ''}';

  void _numberChanged() {
    if (_saved != null && _saved!.number.replaceAll(RegExp(r'[\s-]'), '') != _typed) _saved = null;
    if (mounted) setState(() {});
    if (_toCheck == null) {
      if (_checkedFor != null) setState(() => (_check = null, _checkedFor = null, _checkError = null));
      return;
    }
    if (_checkKey != _checkedFor) unawaited(_validate());
  }

  Future<void> _validate() async {
    final key = _checkKey;
    final n = _toCheck!;
    setState(() => (_checkedFor = key, _check = null, _checkError = null, _checking = true));
    try {
      final r = await widget.auth.api.validateBillCustomer(
        body: ValidateBillCustomerRequest(billerId: _biller!.id, customer: n, meterType: _meterType.isEmpty ? null : _meterType),
      );
      if (mounted && _checkedFor == key) setState(() => _check = r);
    } on Object catch (e) {
      if (mounted && _checkedFor == key) setState(() => _checkError = errorWords(e));
    } finally {
      if (mounted && _checkedFor == key) setState(() => _checking = false);
    }
  }

  int? get _kobo => dealKobo(_amount.text.trim());

  /// What is missing or wrong, for Continue to wait on ('' when nothing
  /// needs saying).
  String? get _problem {
    if (_billers == null) return '';
    if (_biller == null && _cat != 'airtime') return '';
    if (_fixed && _product == null) return '';
    final n = _typed;
    if (n.isEmpty) return '';
    if (_phone && !RegExp(r'^\+?\d{10,14}$').hasMatch(n)) return 'A phone number is 11 digits, like 0803 123 4567.';
    if (!_phone) {
      if (_toCheck == null) return 'A ${_cat == 'tv' ? 'smartcard' : 'meter'} number is 10 to 13 digits.';
      if (_check?.valid != true) return '';
    }
    if (!_fixed) {
      final k = _kobo;
      if (_amount.text.trim().isEmpty) return '';
      if (k == null || k < 100) return 'Say how much, like 500 or 5k.';
      final b = _biller;
      final min = _check?.minAmountKobo ?? b?.minAmountKobo;
      if (min != null && k < min) return 'At least ${naira(min)}.';
      if (b != null && k > b.maxAmountKobo) return 'At most ${naira(b.maxAmountKobo)}.';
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
    productCode: _fixed ? _product?.code : null,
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
            setState(() => (_products = list, _product = p));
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
        child: Text(err ?? 'No $what with that number at ${_biller!.name}. Check the number.', style: tkText(size: 14, lineHeight: 1.35, color: t.danger)),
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

  List<Widget> _fields() {
    final b = _biller;
    final numberLabel = switch (_cat) {
      'electricity' => 'Meter number',
      'tv' => 'Smartcard or IUC number',
      _ => 'Phone number',
    };
    final found = _found();
    final number = TkTextBox(
      controller: _number,
      size: 16,
      height: 46,
      phone: _phone,
      digits: _phone ? null : 13,
      max: _phone ? 16 : null,
      plain: true,
    );
    final types = b == null ? const <String>[] : _meterTypes(b);
    return [
      TkKitField(
        label: _cat == 'electricity' ? 'Electricity company' : (_cat == 'tv' ? 'TV provider' : 'Network'),
        hint: _cat == 'airtime' && b == null ? 'Or leave it: the number’s network is taken.' : null,
        field: false,
        child: TkPickBox(label: _whichBiller, shown: b?.name ?? 'Choose', onTap: () => unawaited(_pickBiller())),
      ),
      if (types.length > 1)
        TkKitField(
          label: 'Meter',
          field: false,
          child: TkChoiceChips<String>(
            label: 'Prepaid or postpaid',
            chips: [for (final x in types) (x, x[0].toUpperCase() + x.substring(1))],
            on: _meterType,
            onPick: (v) {
              setState(() => _meterType = v);
              _numberChanged();
            },
          ),
        ),
      if (_fixed && b != null)
        TkKitField(
          label: _cat == 'tv' ? 'Bouquet' : 'Plan',
          field: false,
          child: TkPickBox(
            label: _cat == 'tv' ? 'Which bouquet?' : 'Which plan?',
            shown: _product == null ? (_products == null ? 'Loading…' : 'Choose') : '${_cat == 'data' ? dataPlanWords(_product!.name) : _product!.name} · ${naira(_product!.amountKobo)}',
            onTap: () => unawaited(_pickProduct()),
          ),
        ),
      TkKitField(
        label: numberLabel,
        child: Row(
          children: [
            Expanded(child: number),
            const SizedBox(width: 8),
            SavedButton(semantics: _phone ? 'A saved phone number' : 'A saved ${_cat == 'tv' ? 'TV account' : 'meter'}', picking: _picking, busy: _busy, onPressed: () => unawaited(_pickSaved())),
          ],
        ),
      ),
      ?(found == null ? null : Padding(padding: const EdgeInsets.only(left: 4), child: found)),
      if (!_fixed)
        TkKitField(
          label: 'Amount',
          hint: b == null ? null : '${naira(_check?.minAmountKobo ?? b.minAmountKobo)} to ${naira(b.maxAmountKobo)}',
          child: TkTextBox(controller: _amount, size: 18, height: 46, money: true, prefix: '₦', max: 20),
        ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final p = _payment;
    if (p != null) {
      return PaymentSheet(key: ValueKey(p.id), auth: widget.auth, payment: p, fresh: true, onBack: () => setState(() => _payment = null));
    }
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
        else ...[
          PayBalanceRow(auth: widget.auth),
          TkFormGroup(children: _fields()),
          if (problem != null && problem.isNotEmpty)
            TkCallout(leading: TkSquare('b-alert', color: look.orange), title: problem, color: look.orange),
          if (_error != null)
            TkCallout(
              leading: TkSquare('b-x', color: look.red),
              title: 'Not ready to buy',
              sub: _error,
              subLines: 4,
              color: look.red,
            ),
        ],
      ],
    );
  }
}
