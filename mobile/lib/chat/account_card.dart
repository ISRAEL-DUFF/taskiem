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
import '../kit/mobile.dart' show TkFormSheet, TkFormGroup;
import '../kit/modal.dart' show showTkToast;
import '../kit/sheet.dart' show TkKitField, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'alerts.dart' show alertCardLook;
import 'approve.dart' show TkTextBox;
import 'cards.dart' show CardButton, CardPill;
import 'pay_chip.dart' show askToSave, payFormsOf, payFromReading;
import 'pay_sheet.dart' show PaySheet, openPay;
import 'saved_accounts.dart' show cleanSavedName, savedNameProblem;
import 'words.dart' show CardTone;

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

/// The line under the name: "GTBank ••6789 · name checked with the bank".
String accountCardLine(AccountReadCard c) => '${'${c.bank} ${c.account}'.trim()} · name checked with the bank';

/// How to pay it by name once saved.
String accountSavedLine(String name) => 'Send "pay @$name 5k for stock" any time';

/// The card: Pay and "Save as @francis"; saved, the Saved pill and how to
/// pay it by name.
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
    final c = await showTkSheet<AccountReadCard>(context, (_) => AccountSaveSheet(auth: widget.auth, id: widget.id, suggested: _now.saveAs));
    if (c != null && mounted) setState(() => _now = c);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final look = TkLook.of(context);
    final c = _now;
    final mayPay = widget.auth.can('money.pay');
    final maySave = widget.auth.can('saved.manage') && c.saveAs.isNotEmpty;
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: 'Account of ${c.name}, ${_saved ? 'saved' : 'read from your message'}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
          decoration: alertCardLook(t, dark),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 6,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  _kicker(context, 'Account · read from your message'),
                  if (_saved) const CardPill('Saved', CardTone.lime),
                ],
              ),
              const SizedBox(height: 8),
              Text(c.name, style: tkText(size: 21, weight: 700, lineHeight: 1.25, color: look.accent)),
              const SizedBox(height: 4),
              Text(accountCardLine(c), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
              if (_saved) ...[
                const SizedBox(height: 10),
                Text(accountSavedLine(c.savedName ?? c.saveAs), style: tkText(size: 14, lineHeight: 1.35, color: t.text)),
              ] else if (mayPay || maySave) ...[
                const SizedBox(height: 12),
                Row(
                  children: [
                    if (mayPay) Expanded(child: CardButton(label: 'Pay', semantics: 'Pay ${c.name}', busy: _busy, onTap: () => unawaited(_pay()))),
                    if (mayPay && maySave) const SizedBox(width: 10),
                    if (maySave) Expanded(flex: 2, child: CardButton(label: 'Save as @${c.saveAs}', primary: true, onTap: _busy ? null : () => unawaited(_save()))),
                  ],
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

Widget _kicker(BuildContext context, String words) {
  final t = TkTheme.tokens(context);
  return Text(words.toUpperCase(), semanticsLabel: words, style: tkText(size: 11, weight: 700, letterSpacing: 0.88, color: t.muted));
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
  late final _name = TextEditingController(text: '@${widget.suggested}');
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
    action: _busy ? 'Saving…' : 'Save',
    onAction: _busy ? null : () => unawaited(_save()),
    second: 'Cancel',
    onSecond: () => Navigator.of(context).pop(),
    children: [
      TkFormGroup(
        children: [
          TkKitField(label: 'Name to call it by', hint: 'Small letters, numbers and -', child: TkTextBox(controller: _name, max: 33, plain: true)),
        ],
      ),
    ],
  );
}
