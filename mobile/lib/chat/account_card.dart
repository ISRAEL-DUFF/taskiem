// The account card of the Taskiem chat (web ChatAccountCard.tsx;
// api/chat_account_card.go): account details sent alone, the name checked
// with the bank, with Pay (the Send money page filled with the account, as
// "Pay this account" fills it) and Save as (a sheet with the name to call
// it by); saved, the card says so with how to pay it by name. The card
// never holds the number: Pay reads it from the server when tapped.

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show AccountReadCard, Payment, ReadPaymentResponse, SaveChatAccountRequest;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet;
import '../kit/modal.dart' show showTkToast;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/slip.dart';
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'pay_chip.dart' show askToSave, payFormsOf, payFromReading;
import 'pay_sheet.dart' show PaySheet, openPay;
import 'saved_accounts.dart' show cleanSavedName, savedNameProblem;
import 'saved_one.dart' show SavedNameBox, savedNameField;

/// An account card's JSON (kind account_read), or null when it cannot be
/// read (chataccount.ts parseAccountCard).
AccountReadCard? accountCardOf(String text) {
  try {
    final j = (jsonDecode(text) as Map).cast<String, dynamic>();
    if (j['name'] is! String || j['account'] is! String) return null;
    return AccountReadCard.fromJson({'bank': '', 'save_as': '', 'state': 'read', ...j});
  } on Object {
    return null;
  }
}

/// The line under the name: "GTBank ••6789".
String accountCardLine(AccountReadCard c) => '${c.bank} ${c.account}'.trim();

/// How to pay it by name once saved.
String accountSavedLine(String name) => 'Send “pay @$name 5k for stock” any time';

/// The card, a paper slip: whose account, its name checked with the bank,
/// "Save as @francis" and Pay; saved, the Saved stamp and how to pay it by
/// name.
class AccountChatCard extends StatefulWidget {
  const AccountChatCard({super.key, required this.auth, required this.id, required this.card});
  final Auth auth;

  /// The card's message id.
  final String id;
  final AccountReadCard card;

  @override
  State<AccountChatCard> createState() => _AccountChatCardState();
}

class _AccountChatCardState extends State<AccountChatCard> {
  late AccountReadCard _now = widget.card;
  bool _busy = false;

  /// Saved in front of the person: the stamp lands.
  bool _fresh = false;

  bool get _saved => _now.state == 'saved';

  @override
  void didUpdateWidget(AccountChatCard old) {
    super.didUpdateWidget(old);
    // The history read again: saved here or on another device.
    if (widget.card.state == 'saved' && !_saved) _now = widget.card;
  }

  Future<void> _pay() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final a = await widget.auth.api.getChatAccount(id: widget.id);
      final r = ReadPaymentResponse(found: true, accountNumber: a.accountNumber, bankName: a.bankName, bankCode: a.bankCode, name: a.name, payee: a.payee);
      final fill = payFromReading(await payFormsOf(widget.auth), r, byName: (a.payee ?? '').isNotEmpty);
      if (!mounted) return;
      if (fill == null) {
        showTkToast(context, askToSave);
        return;
      }
      setState(() => _busy = false);
      await openPay<Payment>(context, (_) => PaySheet(auth: widget.auth, action: fill.action, initial: fill.initial, from: 'chat', said: a.name));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _save() async {
    if (_busy) return;
    final c = await showTkOpenSheet<AccountReadCard>(context, (_) => AccountSaveSheet(auth: widget.auth, id: widget.id, suggested: _now.saveAs));
    if (c == null || !mounted) return;
    setState(() {
      _now = c;
      _fresh = true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = _now;
    final mayPay = widget.auth.can('money.pay');
    final maySave = widget.auth.can('saved.manage') && c.saveAs.isNotEmpty;
    final checked = Row(
      children: [
        TkIcon('b-check', size: 17, stroke: 2.4, color: TkPaperLook.of(context).good),
        const SizedBox(width: 7),
        Expanded(child: Text('Name checked with the bank', style: tkText(size: 14, lineHeight: 1.35, color: t.text))),
      ],
    );
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    return TkSlipFrame(
      label: 'Account of ${c.name}, ${_saved ? 'saved' : 'read from your message'}',
      child: TkSlipGrow(
        child: TkSlip(
          under: _saved
              ? Padding(
                  padding: const EdgeInsets.only(bottom: 10),
                  child: Text(accountSavedLine(c.savedName ?? c.saveAs), style: tkText(size: 14.5, lineHeight: 1.4, color: t.text)),
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    checked,
                    if (mayPay || maySave)
                      TkSlipAnswers([
                        if (maySave) slipAnswer('Save as @${c.saveAs}', _busy ? null : () => unawaited(_save())),
                        if (mayPay) slipAnswer('Pay', _busy ? null : () => unawaited(_pay()), said: 'Pay ${c.name}'),
                      ])
                    else
                      const SizedBox(height: 10),
                  ],
                ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const TkSlipSmall('Account, read from your message', size: 13),
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(c.name, style: tkText(size: 20, weight: 700, lineHeight: 1.3, letterSpacing: -0.3, color: t.text)),
                        Text(accountCardLine(c), style: tkText(size: 15.5, weight: 540, lineHeight: 1.35, color: t.text)),
                      ],
                    ),
                  ),
                  if (_saved && !large) ...[const SizedBox(width: 10), TkStamp('Saved', lands: _fresh)],
                ],
              ),
              // In large text the name has the slip's whole width.
              if (_saved && large) Align(alignment: Alignment.centerRight, child: TkStamp('Saved', lands: _fresh)),
              if (_saved) const Padding(padding: EdgeInsets.only(top: 3), child: TkSlipSmall('Name checked with the bank', size: 13)),
            ],
          ),
        ),
      ),
    );
  }
}

/// "Save as": the name to call the account by, the card's suggestion
/// first; Save keeps it in the business's saved things and pops the card
/// as it is then. A failed save is a notice with the server's words.
class AccountSaveSheet extends StatefulWidget {
  const AccountSaveSheet({super.key, required this.auth, required this.id, required this.suggested});
  final Auth auth;
  final String id;
  final String suggested;

  @override
  State<AccountSaveSheet> createState() => _AccountSaveSheetState();
}

class _AccountSaveSheetState extends State<AccountSaveSheet> {
  late final _name = SavedNameBox(widget.suggested);
  bool _busy = false;

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final problem = savedNameProblem(_name.text);
    if (problem != null) {
      showTkToast(context, problem, error: true);
      return;
    }
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.saveChatAccount(id: widget.id, body: SaveChatAccountRequest(name: cleanSavedName(_name.text)));
      if (!mounted) return;
      showTkToast(context, 'Saved as @${r.saved.name}');
      Navigator.of(context).pop<AccountReadCard>(r.card);
    } on Object catch (e) {
      if (mounted) {
        setState(() => _busy = false);
        showTkToast(context, errorWords(e), error: true);
      }
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Save as',
    fit: true,
    action: _busy ? 'Saving…' : 'Save',
    onAction: _busy ? null : () => unawaited(_save()),
    second: 'Cancel',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [TkFormGroup(children: [savedNameField(_name, label: 'Name to call it by', hint: 'Small letters, numbers and -')])],
  );
}
