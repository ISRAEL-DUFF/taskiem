// A business's own bank account on its invoices
// (docs/spec/invoice-bank-account.md; the drawing "Invoice bank account
// fallback", 18 December 2026): set by an owner in Invoice settings ›
// Getting paid › Your bank account, confirmed with a passkey (or a code
// from the authenticator app), shown to customers on the invoice's page,
// PDF and their chat's card while no payments connection or Taskiem wallet
// takes the invoice's payment, and paid into from a customer's wallet. The
// web's lib/invoicebank.ts says the same.
//
//   GET    /v1/invoice-settings/bank-account   {bank_account: null | {...}}
//   PUT    /v1/invoice-settings/bank-account   {bank_name, bank_code?, account_number, account_name?, passkey|totp}
//   DELETE /v1/invoice-settings/bank-account   {passkey|totp}

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ListBanksResponse, ListPayBanksResponseBanksItem, SavedObjectIn;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/sheet.dart' show TkKitField, TkPickBox, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure;
import 'pay_sheet.dart' show PayBankPage;
import 'step_up.dart' show withStepUp;

const bankAccountPath = '/v1/invoice-settings/bank-account';

/// The money log's channel of an invoice paid from a customer's Taskiem
/// wallet into the business's own bank account.
const ownBankChannel = 'taskiem/wallet_to_bank';

String _str(Object? v) => v is String ? v : '';

/// The business's bank account as GET answers it, or null for none.
Map<String, dynamic>? bankAccountOf(Object? answer) {
  final a = answer is Map ? answer['bank_account'] : null;
  return a is Map ? a.cast<String, dynamic>() : null;
}

/// The last four digits of an account number.
String last4(String n) {
  final d = n.replaceAll(RegExp(r'\D'), '');
  return d.length <= 4 ? d : d.substring(d.length - 4);
}

/// An account as a line names it: "GTBank ••6789".
String bankShort(String bank, String number) {
  final four = last4(number);
  return four.isEmpty ? bank.trim() : '${bank.trim()} ••$four';
}

/// The settings row's line: "GTBank ••6789 · Ada Stores Limited"; with
/// none, what it is for.
String bankAccountLine(Map<String, dynamic>? a) {
  if (a == null) return 'For customers to pay into when nothing else is set up';
  final name = _str(a['account_name']).trim();
  final short = bankShort(_str(a['bank_name']), _str(a['account_number']));
  return name.isEmpty ? short : '$short · $name';
}

/// Whether a payment counted on an invoice was paid from a customer's
/// Taskiem wallet into the business's own bank account (web
/// invoicebank.ts paidIntoOwnBank): its connection is the channel, or it
/// was counted from Taskiem's wallet transfers but came by bank.
bool paidIntoOwnBank(Map<String, dynamic> p) {
  final via = _str(p['connection']).isEmpty ? _str(p['channel']) : _str(p['connection']);
  if (via == ownBankChannel || _str(p['channel']) == ownBankChannel) return true;
  return via == 'iswallet/taskiem' && _str(p['method']) == 'transfer';
}

/// "Tolu B." → "Tolu's"; none → "their".
String _whose(String payer) {
  final first = payer.trim().split(RegExp(r'\s+')).first;
  if (first.isEmpty) return 'their';
  return first.endsWith('s') ? '$first’' : '$first’s';
}

/// Such a payment's row, as drawn: "From Tolu's Taskiem wallet" over
/// "Into GTBank ••6789" (or "Into your bank account" when the account is
/// not known).
({String how, String into}) ownBankPaymentWords(Map<String, dynamic> p, Map<String, dynamic>? account) => (
  how: 'From ${_whose(_str(p['payer']))} Taskiem wallet',
  into: account == null ? 'Into your bank account' : 'Into ${bankShort(_str(account['bank_name']), _str(account['account_number']))}',
);

/// The sheet's answer: the account as saved, or null once taken off.
typedef BankAccountChange = ({Map<String, dynamic>? account});

/// Your bank account: the sheet to set, change or take it off (owners).
/// Null when closed with nothing changed.
Future<BankAccountChange?> openBankAccountSheet(BuildContext context, Auth auth, Map<String, dynamic>? now) =>
    showTkSheet<BankAccountChange>(context, (_) => BankAccountSheet(auth: auth, now: now));

class BankAccountSheet extends StatefulWidget {
  const BankAccountSheet({super.key, required this.auth, this.now});
  final Auth auth;

  /// The account set now, or null.
  final Map<String, dynamic>? now;

  @override
  State<BankAccountSheet> createState() => _BankAccountSheetState();
}

class _BankAccountSheetState extends State<BankAccountSheet> {
  late final Map<String, dynamic>? _was = widget.now;
  late final _number = TextEditingController(text: _str(_was?['account_number']));
  // A name typed before stays to change; the bank's own is asked again.
  late final _name = TextEditingController(text: _was != null && _was['name_checked'] != true ? _str(_was['account_name']) : '');
  ListBanksResponse? _banks;
  late String _bank = _str(_was?['bank_name']);
  late String _code = _str(_was?['bank_code']);

  /// The bank's name for the number (asked where the business's payments
  /// connection can): null not asked or not known, '' no such account.
  String? _bankSays;
  String _asked = '';
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _number.addListener(_numberChanged);
    _name.addListener(() => setState(() {}));
    unawaited(_loadBanks());
  }

  @override
  void dispose() {
    _number.dispose();
    _name.dispose();
    super.dispose();
  }

  String get _digits => _number.text.replaceAll(RegExp(r'\D'), '');

  /// The bank's name can be asked: the list is the payments connection's.
  bool get _checks => (_banks?.from ?? '').isNotEmpty && _code.isNotEmpty;

  Future<void> _loadBanks() async {
    try {
      final b = await widget.auth.api.listBanks();
      if (!mounted) return;
      setState(() {
        _banks = b;
        // The bank kept by its name; its code is this list's.
        final inList = b.banks.where((x) => x.name.toLowerCase() == _bank.toLowerCase()).firstOrNull;
        _code = inList?.code ?? '';
      });
      unawaited(_askName());
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  void _numberChanged() {
    setState(() {});
    unawaited(_askName());
  }

  /// The bank's name for the account, asked once a bank and 10 digits are
  /// there and the payments connection can ask it.
  Future<void> _askName() async {
    final n = _digits;
    if (!_checks || n.length != 10) {
      if (_bankSays != null) setState(() => _bankSays = null);
      _asked = '';
      return;
    }
    final key = '$_code/$_bank/$n';
    if (key == _asked) return;
    _asked = key;
    setState(() => _bankSays = null);
    try {
      final r = await widget.auth.api.nameCheck(body: SavedObjectIn(bankName: _bank, bankCode: _code, codeFrom: _banks?.from, accountNumber: n));
      if (mounted && _asked == key) setState(() => _bankSays = r.accountName.trim());
    } on ApiError catch (e) {
      if (mounted && _asked == key) setState(() => _bankSays = e.status == 400 ? '' : null);
    } on Object {
      if (mounted && _asked == key) setState(() => _bankSays = null);
    }
  }

  Future<void> _pickBank() async {
    final list = _banks;
    if (list == null) return;
    final banks = [for (final b in list.banks) ListPayBanksResponseBanksItem(code: b.code, name: b.name)];
    final v = await Navigator.of(context).push<String>(
      TkRoute<String>(pageBuilder: (_, _, _) => PayBankPage(banks: banks, value: _bank.isEmpty ? null : _bank, backLabel: 'Back to Your bank account')),
    );
    if (v == null || !mounted) return;
    final b = list.banks.firstWhere((b) => b.name == v);
    setState(() => (_bank = b.name, _code = b.code, _error = null));
    unawaited(_askName());
  }

  /// What is wrong, in plain words; or null.
  String? get _problem {
    if (_bank.trim().isEmpty) return 'Choose the bank.';
    if (_digits.length != 10) return 'An account number has 10 digits.';
    final name = _name.text.trim();
    if (name.length > 200) return 'The name on the account is up to 200 characters.';
    // Without a payments connection the bank's name cannot be asked: the
    // owner types it.
    if (!_checks && name.isEmpty && _banks != null) return 'Type the name on the account, as your bank shows it.';
    return null;
  }

  Future<void> _save() async {
    final problem = _problem;
    if (problem != null) return setState(() => _error = problem);
    setState(() => (_busy = true, _error = null));
    final name = _name.text.trim().replaceAll(RegExp(r'\s+'), ' ');
    final body = <String, Object>{
      'bank_name': _bank.trim(),
      if (_checks) 'bank_code': _code,
      'account_number': _digits,
      if (name.isNotEmpty) 'account_name': name,
    };
    try {
      final r = await withStepUp(
        context,
        'Your bank account',
        (proof) => widget.auth.transport.send('PUT', bankAccountPath, body: {...body, ...proof}),
        auth: widget.auth,
      );
      if (mounted) Navigator.of(context).pop<BankAccountChange>((account: bankAccountOf(r)));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  Future<void> _takeOff() async {
    final was = _was;
    if (was == null) return;
    final yes = await askSure(
      context,
      title: 'Take off your bank account?',
      body: 'Customers can no longer pay your invoices into ${bankShort(_str(was['bank_name']), _str(was['account_number']))}. You confirm with your passkey.',
      ok: 'Take it off',
      cancel: 'Keep it',
      danger: true,
      icon: 'b-bank',
    );
    if (!yes || !mounted) return;
    setState(() => (_busy = true, _error = null));
    try {
      await withStepUp(context, 'Take off your bank account', (proof) => widget.auth.transport.send('DELETE', bankAccountPath, body: proof), auth: widget.auth);
      if (mounted) Navigator.of(context).pop<BankAccountChange>((account: null));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final said = _bankSays;
    // The bank's own name shown, the box not asked for.
    final named = said != null && said.isNotEmpty;
    return TkFormSheet(
      title: 'Your bank account',
      action: _busy ? 'Saving…' : 'Save with passkey',
      actionIcon: 'b-key',
      onAction: _busy ? null : _save,
      second: _was == null ? null : 'Take it off',
      secondDanger: true,
      onSecond: _busy ? null : _takeOff,
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Bank',
              field: false,
              child: TkPickBox(label: 'Bank', shown: _banks == null && _error == null ? 'Loading the banks…' : (_bank.isEmpty ? 'Choose the bank' : _bank), onTap: _pickBank),
            ),
            TkKitField(label: 'Account number', hint: '10 digits', child: TkTextBox(controller: _number, digits: 10)),
            if (named)
              Semantics(
                liveRegion: true,
                label: 'The bank’s name for it: $said',
                excludeSemantics: true,
                child: Padding(
                  padding: const EdgeInsets.only(left: 4),
                  child: Text(said, style: tkText(size: 14, weight: 600, lineHeight: 1.35, color: look.accent)),
                ),
              ),
            if (said == '')
              Padding(
                padding: const EdgeInsets.only(left: 4),
                child: Text('The bank has no account with that number. Check the number and the bank.', style: tkText(size: 13.5, weight: 600, lineHeight: 1.35, color: t.danger)),
              ),
            if (!named)
              TkKitField(
                label: _checks ? 'Account name (optional)' : 'Account name',
                hint: 'As your bank shows it',
                child: TkTextBox(controller: _name, max: 200, voice: false),
              ),
          ],
        ),
        TkCallout(
          leading: TkSquare('b-key', color: look.lime),
          title: 'Shown on your invoices (page, PDF and chat)',
          sub: 'While no payments connection or Taskiem wallet takes them. Changing it needs your passkey.',
          subLines: 3,
          color: look.lime,
        ),
        if (_error != null) TkCallout(leading: TkSquare('b-warn', color: look.red), title: _error!, subLines: 3, color: look.red),
      ],
    );
  }
}
