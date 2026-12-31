// The Wallet (docs/spec/transactions-page.md, "The wallet"; the founder,
// 1 December 2026: "a dedicated wallet page that works like a proper
// fintech app"): the business's Taskiem wallet as a phone bank shows an
// account. At the top its balance card (what is available, large, with an
// eye that hides it on this phone; the ledger when it differs; when it was
// read), the wallet's own account number with Copy and Share, and five
// actions: Add money (the number, to transfer to), Send (a sheet as
// Bills': Bank account, Saved person, Several people; each its form),
// Bills (airtime, data, electricity and TV), Money (the Money page:
// invoices, bills, statements, fees…) and Withdraw or Statement (a PDF or
// CSV). Under it the last few transactions with See all, and the
// wallet's settings (withdrawals, automatic transfers) on the web. A
// business with no wallet is offered one (Open a Taskiem wallet) or an
// account it already has. Since 1 December 2026 (the founder) this is the
// bottom bar's Wallet tab, in Money's old place; Money (the period's
// figures, invoices, bills…) is pushed from the card's Money button.
//
// Only a business has a wallet: a person's own Taskiem (taskiem-for-
// everyone) holds no money, so You has no Wallet.

import 'dart:async';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatAction, GetPayBalanceResponse, GetReceiveMoneyBalanceResponse, ReceiveMoney, SavedProviderResponse;
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../kit/balance.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkAppLook, TkSmallButton;
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart' show TkButtonRow, TkCallout, TkEyebrow, TkSquare, TkTopCard;
import '../kit/mobile.dart' show TkFormSheet, TkListRow, TkRoute, TkSection;
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bills.dart' show buyBills;
import 'chat_link_page.dart' show shareWords;
import 'groups.dart' show pickOneOf;
import 'money_page.dart' show openMoney;
import 'pay_chip.dart' show payFormsOf;
import 'pay_many.dart' show openPayMany;
import 'pay_sheet.dart' show openPay, PaySheet;
import 'saved_accounts.dart' show OpenWalletSheet;
import 'things_page.dart' show ThingsPage, thingsOnly;
import 'withdraw.dart' show AutoTransfersPage, WithdrawalAccountPage, openWithdraw, sweepWords;
import 'transactions_page.dart' show Movement, TxFilter, openTransaction, openTransactions, showTxExport, txRow;
import 'words.dart' show naira;

/// The Taskiem wallet's channel in the money log.
const walletChannel = 'iswallet/taskiem';

/// What the wallet card and page read: the Taskiem wallet's setting and
/// balance (invoice.read), what people are paid from (money.pay), and the
/// offer of a wallet for a business without one.
class WalletRead {
  const WalletRead({this.receive, this.balance, this.balanceFailed = false, this.pay, this.provider});
  final ReceiveMoney? receive;
  final GetReceiveMoneyBalanceResponse? balance;
  final bool balanceFailed;
  final GetPayBalanceResponse? pay;
  final SavedProviderResponse? provider;

  /// The business's own Taskiem wallet is open.
  bool get hasWallet => receive?.on == true;

  /// Another payments account people are paid from (Paystack…), no wallet.
  bool get otherAccount => !hasWallet && (pay?.from ?? '').isNotEmpty && pay?.wallet != true;

  /// The account to pay into: the wallet's own number.
  TkAccount? get account {
    final a = receive?.account;
    if (a != null && a.accountNumber.isNotEmpty) return (bank: a.bankName ?? '', number: a.accountNumber, name: a.accountName ?? '');
    final m = pay?.addMoney;
    if (m != null && hasWallet) return (bank: m.bankName, number: m.accountNumber, name: m.accountName);
    return null;
  }

  /// What is available, in kobo, when known.
  int? get available {
    if (balance != null) return balance!.availableKobo;
    final p = pay?.availableKobo;
    return p is num ? p.toInt() : null;
  }
}

/// Reads the wallet; what cannot be read is left out.
Future<WalletRead> readWallet(Auth auth) async {
  Future<T?> maybe<T>(Future<T> Function() f) async {
    try {
      return await f();
    } on Object {
      return null;
    }
  }

  final got = await Future.wait<Object?>([
    maybe(auth.api.getReceiveMoney),
    if (auth.can('money.pay')) maybe(auth.api.getPayBalance) else Future.value(),
    maybe(auth.api.savedProvider),
  ]);
  final receive = got[0] as ReceiveMoney?;
  GetReceiveMoneyBalanceResponse? balance;
  var failed = false;
  if (receive?.on == true) {
    balance = await maybe(auth.api.getReceiveMoneyBalance);
    failed = balance == null;
  }
  return WalletRead(receive: receive, balance: balance, balanceFailed: failed, pay: got[1] as GetPayBalanceResponse?, provider: got[2] as SavedProviderResponse?);
}

// --- the balance hidden, on this phone ---

/// Whether the balance is hidden: kept on this phone, the same on Money,
/// the Wallet and the Wallet on You.
final walletHidden = ValueNotifier<bool>(false);
bool _hiddenRead = false;

Future<void> readWalletHidden(Auth auth) async {
  if (_hiddenRead) return;
  _hiddenRead = true;
  try {
    walletHidden.value = await auth.store.keys.read('wallet-balance-hidden') == 'yes';
  } on Object {
    // Shown, as it starts.
  }
}

Future<void> toggleWalletHidden(Auth auth) async {
  walletHidden.value = !walletHidden.value;
  try {
    await auth.store.keys.write('wallet-balance-hidden', walletHidden.value ? 'yes' : null);
  } on Object {
    // Kept only while the app runs.
  }
}

/// Forgets what was read of the phone (a test starts again).
void forgetWalletHidden() {
  _hiddenRead = false;
  walletHidden.value = false;
}

// --- the actions ---

/// "Wema Bank, 9900000001, Ada's Kitchen", to send someone who will pay.
String accountWords(TkAccount a) => ['Bank: ${a.bank}', 'Account number: ${a.number}', if (a.name.isNotEmpty) 'Name: ${a.name}'].join('\n');

Future<void> copyAccount(BuildContext context, TkAccount a) async {
  await Clipboard.setData(ClipboardData(text: a.number));
  if (context.mounted) showTkToast(context, 'Account number copied');
}

/// Add money: the wallet's number to transfer to, from any bank.
Future<void> showAddMoney(BuildContext context, WalletRead w) {
  final a = w.account;
  if (a == null) {
    showTkToast(context, (w.receive?.accountProblem ?? '').isNotEmpty ? w.receive!.accountProblem! : 'Your account number is on its way. Try again in a minute.');
    return Future.value();
  }
  return showAddMoneyTo(context, a, then: 'It shows in Transactions. Customers can pay into it too.');
}

/// The sheet of an account number to transfer to, a business's or a
/// person's own; [then] is what happens once the money comes.
Future<void> showAddMoneyTo(BuildContext context, TkAccount account, {required String then}) =>
    showTkSheet<void>(context, (_) => TkAppLook(child: TkOpen(child: _AddMoney(account, then))));

class _AddMoney extends StatelessWidget {
  const _AddMoney(this.account, this.then);
  final TkAccount account;
  final String then;

  @override
  Widget build(BuildContext context) {
    final a = account;
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return TkFormSheet(
      fit: true,
      title: 'Add money',
      sub: 'Transfer to it from any bank',
      action: 'Share details',
      actionIcon: 'b-share',
      onAction: () => shareWords(accountWords(a)),
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 14, 4, 10),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Semantics(
                      label: 'Account number ${a.number.split('').join(' ')}',
                      excludeSemantics: true,
                      child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(tkSpacedNumber(a.number), style: tkOpenFigure(size: 34, color: t.text))),
                    ),
                  ),
                  const SizedBox(width: 12),
                  TkInWords(label: 'Copy', semantics: 'Copy the account number', icon: 'b-copy', worded: true, size: 15, onTap: () => copyAccount(context, a)),
                ],
              ),
              const SizedBox(height: 8),
              Text([a.bank, if (a.name.isNotEmpty) a.name].join(' · '), style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
              const SizedBox(height: 2),
              Text('Your Taskiem wallet', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ),
        const TkOpenLine(dashed: true),
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 8),
          child: TkCallout(
            leading: TkSquare('b-clock', color: look.teal),
            title: 'It arrives in a minute or two',
            sub: then,
            color: look.teal,
          ),
        ),
      ],
    );
  }
}

/// Send: the Pay sheet, by account number for an owner, by a saved account
/// for staff (the same form the chat's Pay uses).
Future<bool> walletSend(BuildContext context, Auth auth) async {
  final forms = await payFormsOf(auth);
  if (!context.mounted) return false;
  final action = forms.account ?? forms.person;
  if (action == null) {
    showTkToast(context, 'Sending money is not set up for you. Ask an owner.');
    return false;
  }
  final paid = await openPay<Object>(context, (_) => PaySheet(auth: auth, action: action, from: 'tools'));
  return paid != null;
}

/// One way Send pays: its words, its icon and the form it opens (true
/// once paid).
typedef WalletSendWay = ({String label, String line, String icon, Future<bool> Function(BuildContext context) open});

/// The ways Send offers [auth]:
/// Bank account (the "Pay an account number" form) and Saved person (Pay
/// someone), as [payFormsOf] offers them, and Several people (Pay several
/// people, a business's batch) where either is offered; never on You,
/// whose wallet pays one person at a time.
Future<List<WalletSendWay>> walletSendWays(Auth auth) async {
  final forms = await payFormsOf(auth);
  Future<bool> pay(BuildContext context, ChatAction action) async => await openPay<Object>(context, (_) => PaySheet(auth: auth, action: action, from: 'tools')) != null;
  return [
    if (forms.account case final a?) (label: 'Bank account', line: 'To any bank account number', icon: 'b-bank', open: (c) => pay(c, a)),
    if (forms.person case final a?) (label: 'Saved person', line: 'Someone you saved or paid before', icon: 'b-person', open: (c) => pay(c, a)),
    if (!auth.isYou && (forms.account != null || forms.person != null)) (label: 'Several people', line: 'One payment to a list of people', icon: 'b-group', open: (c) async => await openPayMany(c, auth) != null),
  ];
}

/// Send money: the card's Send, and Attach's Send money in the Taskiem chat
/// and in a person's chat. The ways [auth] may pay (`walletSendWays`) in a
/// sheet as Bills' kinds (the founder, 11 December 2026), each with its
/// line and icon; [first] (a way's
/// words, "Saved person") opened at once where it is offered; one way at
/// once; none says sending is not set up, as the card's Send does. True
/// once paid.
Future<bool> openWalletSend(BuildContext context, Auth auth, {String? first}) async {
  final ways = await walletSendWays(auth);
  if (!context.mounted) return false;
  if (ways.isEmpty) {
    showTkToast(context, 'Sending money is not set up for you. Ask an owner.');
    return false;
  }
  final now = ways.where((w) => w.label == first).firstOrNull ?? (ways.length == 1 ? ways.single : null);
  if (now != null) return now.open(context);
  final k = await pickOneOf(context, title: 'Send money', choices: [for (final w in ways) (w.label, w.label, w.line)], icons: {for (final w in ways) w.label: w.icon}, open: true);
  if (k == null || !context.mounted) return false;
  return ways.firstWhere((w) => w.label == k).open(context);
}

void _web(BuildContext context, Auth auth, String path) {
  final u = Uri.parse('${auth.transport.base}$path');
  unawaited(openOrSay(context, () => openInBrowser(u), 'That page could not be opened.'));
}

// --- the card ---

/// The wallet's card: its balance, number and actions; with no wallet, the
/// offer of one. [onOpen], where given, puts "Wallet →" on it.
class WalletCard extends StatefulWidget {
  const WalletCard({super.key, required this.auth, required this.read, this.onOpen, this.onChanged, this.now});
  final Auth auth;

  /// Null while it is read.
  final WalletRead? read;
  final VoidCallback? onOpen;

  /// Something changed (a wallet opened, money sent): read again.
  final VoidCallback? onChanged;
  final DateTime Function()? now;

  @override
  State<WalletCard> createState() => _WalletCardState();
}

class _WalletCardState extends State<WalletCard> {
  @override
  void initState() {
    super.initState();
    unawaited(readWalletHidden(widget.auth));
  }

  DateTime get _now => (widget.now ?? DateTime.now)();

  String _updated(DateTime at) {
    final l = at.toUtc().add(const Duration(hours: 1));
    return 'Updated ${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
  }

  Future<void> _open() async {
    final opened = await showTkOpenSheet<bool>(context, (_) => OpenWalletSheet(auth: widget.auth));
    if (opened == true && mounted) {
      showTkToast(context, 'Your Taskiem wallet is open');
      widget.onChanged?.call();
    }
  }

  List<TkBalanceAction> _actions(WalletRead w) {
    final auth = widget.auth;
    return [
      if (w.hasWallet) (icon: 'b-plus', label: 'Add money', semantics: 'Add money: your account number', onTap: () => showAddMoney(context, w)),
      (
        icon: 'b-send',
        label: 'Send',
        semantics: auth.can('money.pay') ? 'Send money' : 'Send money: only for those who may pay people',
        // Its ways in a sheet, as Bills' kinds (the founder, 11 December
        // 2026: the arc dropped for Send).
        onTap: auth.can('money.pay')
            ? () async {
                if (await openWalletSend(context, auth)) widget.onChanged?.call();
              }
            : null,
      ),
      // Airtime, data and bills (the founder, 8 December 2026: moved here
      // from Send's page), as You's wallet has it; for those who may pay.
      (
        icon: 'b-bolt',
        label: 'Bills',
        semantics: auth.can('money.pay') ? 'Airtime, data and bills' : 'Airtime, data and bills: only for those who may pay people',
        onTap: auth.can('money.pay')
            ? () async {
                if (await buyBills(context, auth) != null) widget.onChanged?.call();
              }
            : null,
      ),
      // Money: the period's money in and out, and where to go for the
      // rest (invoices, bills, a statement, fees); Transactions is the
      // Wallet's See all.
      (
        icon: 'b-money',
        label: 'Money',
        semantics: 'Money: money in and out, invoices, bills',
        onTap: () => openMoney(context, auth, now: widget.now),
      ),
      // Withdraw to the business's own bank, on the phone (the founder,
      // 2 December 2026); Statement is the page's row. With no wallet of
      // its own, Statement here.
      if (w.hasWallet && w.receive != null)
        (
          icon: 'b-out',
          label: 'Withdraw',
          semantics: auth.can('run.start') ? 'Withdraw to your bank' : 'Withdraw: only for those who may start withdrawals',
          onTap: auth.can('run.start')
              ? () async {
                  if (await openWithdraw(context, auth, w.receive!, available: w.available)) widget.onChanged?.call();
                }
              : null,
        )
      else
        (
          icon: 'b-download',
          label: 'Statement',
          semantics: 'Statement: a PDF or CSV',
          onTap: () => showTxExport(context, auth, TxFilter(period: 'month', channel: w.hasWallet ? walletChannel : ''), now: _now),
        ),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final w = widget.read;
    if (w == null) {
      return const TkBalanceCard(label: 'Wallet', caption: 'Available balance', amount: '₦ …', line: 'Reading your balance…');
    }
    if (!w.hasWallet && !w.otherAccount) return _NoWallet(auth: widget.auth, read: w, onOpenWallet: _open, onWeb: (p) => _web(context, widget.auth, p));
    return ValueListenableBuilder<bool>(
      valueListenable: walletHidden,
      builder: (context, hidden, _) {
        final available = w.available;
        final b = w.balance;
        final a = w.account;
        final amount = available != null ? naira(available) : (w.balanceFailed ? 'Not read' : 'In ${w.pay?.from ?? 'your account'}');
        final line = w.balanceFailed
            ? 'The balance could not be read just now. Pull down to try again.'
            : b != null
            ? [if (b.ledgerKobo != b.availableKobo) 'Ledger ${hidden ? '••••' : naira(b.ledgerKobo)}', _updated(b.at)].join(' · ')
            : (w.otherAccount ? 'Paid from ${w.pay!.from}' : null);
        return TkBalanceCard(
          label: w.hasWallet ? 'Taskiem wallet' : w.pay!.from,
          caption: 'Available balance',
          amount: amount,
          hidden: hidden && available != null,
          onToggle: available == null ? null : () => toggleWalletHidden(widget.auth),
          line: line,
          account: a,
          accountLine: a != null
              ? null
              : w.hasWallet
              ? ((w.receive?.accountProblem ?? '').isNotEmpty ? w.receive!.accountProblem! : 'Your account number is on its way.')
              : 'Your money is held in ${w.pay!.from}, connected on the web.',
          onCopy: a == null ? null : () => copyAccount(context, a),
          onShare: a == null ? null : () => shareWords(accountWords(a)),
          actions: _actions(w),
          onOpen: widget.onOpen,
          openLabel: 'Wallet',
        );
      },
    );
  }
}

/// No wallet yet: for an owner, Open a Taskiem wallet (where this Taskiem
/// offers it and the plan includes it) or an account the business already
/// has, on the web; for anyone else, who to ask.
class _NoWallet extends StatelessWidget {
  const _NoWallet({required this.auth, required this.read, required this.onOpenWallet, required this.onWeb});
  final Auth auth;
  final WalletRead read;
  final VoidCallback onOpenWallet;
  final ValueChanged<String> onWeb;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = read.provider;
    final owner = p?.owner ?? false;
    final offered = (p?.wallet?.available ?? read.receive?.available) ?? false;
    final plan = (p?.wallet?.plan ?? read.receive?.plan) ?? false;
    final names = [for (final x in p?.providers ?? const []) x.name].join(', ');
    return TkTopCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkEyebrow('Wallet', color: look.limeInk, icon: 'b-bank'),
          const SizedBox(height: 8),
          Text(owner && offered ? 'Open a Taskiem wallet' : 'No wallet yet', style: tkDisplay(size: 22, letterSpacing: -0.5, color: t.text)),
          const SizedBox(height: 4),
          Text(
            !owner
                ? 'Ask an owner to open the business’s Taskiem wallet or connect a payments account.'
                : offered
                ? 'An account number of your own for customers to pay into, a balance you can see here, and money sent from it.'
                : 'Connect the payments account you already have${names.isEmpty ? '' : ' ($names)'} to get paid and pay people.',
            style: tkText(size: 14, lineHeight: 1.45, color: t.muted),
          ),
          if (owner) ...[
            const SizedBox(height: 14),
            TkButtonRow([
              if (offered && plan) TkSmallButton(label: 'Open a wallet', primary: true, onPressed: onOpenWallet),
              if (offered && !plan) TkSmallButton(label: 'See plans', primary: true, semantics: p?.wallet?.planNote ?? 'Your plan does not include it: see plans on the web', onPressed: () => onWeb('/settings/billing')),
              TkSmallButton(label: offered ? 'I have an account' : 'Connect an account', semantics: names.isEmpty ? null : '${offered ? 'I already have an account' : 'Connect a payments account'}: $names, on the web', onPressed: () => onWeb('/connections')),
            ]),
          ],
        ],
      ),
    );
  }
}

// --- the page ---

/// Opens the Wallet over [context] (the bottom bar's Wallet tab is the
/// usual way there).
void openWallet(BuildContext context, Auth auth, {String backLabel = 'Back', DateTime Function()? now}) =>
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => WalletPage(auth: auth, backLabel: backLabel, now: now)));

class WalletPage extends StatelessWidget {
  const WalletPage({super.key, required this.auth, this.backLabel = 'Back', this.now, this.tab = false});
  final Auth auth;
  final String backLabel;

  /// The bottom bar's Wallet tab: no Back.
  final bool tab;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _WalletBody(this));
}

class _WalletBody extends StatefulWidget {
  const _WalletBody(this.page);
  final WalletPage page;

  @override
  State<_WalletBody> createState() => _WalletPageState();
}

class _WalletPageState extends State<_WalletBody> {
  WalletPage get _page => widget.page;
  WalletRead? _w;
  List<Movement>? _recent;
  String? _error;

  /// Someone who may see stock but not the money (table.read without
  /// invoice.read): only Things we have, as on the web, and nothing of the
  /// money is read.
  bool get _thingsOnly => thingsOnly(_page.auth);

  @override
  void initState() {
    super.initState();
    if (_thingsOnly) return;
    _load();
  }

  Future<void> _load() async {
    final w = await readWallet(_page.auth);
    if (!mounted) return;
    setState(() => _w = w);
    try {
      final r = await _page.auth.api.listMoneyEntries(movements: 'true', limit: '8', channel: w.hasWallet ? walletChannel : null);
      if (mounted) setState(() => (_recent = r.entries, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }


  /// An owner changes where withdrawals go and automatic transfers.
  bool get _owner => (_page.auth.me?.roles as List?)?.contains('owner') ?? false;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final w = _w;
    final recent = _recent;
    final r = w?.receive;
    final to = r?.withdrawTo;
    final channel = w?.hasWallet ?? false ? walletChannel : '';
    final none = w != null && !w.hasWallet && !w.otherAccount;
    if (_thingsOnly) {
      final t = TkTheme.tokens(context);
      return TkPageScreen(
        title: 'Wallet',
        titleSize: 30,
        back: !_page.tab,
        backLabel: _page.backLabel,
        children: [
          TkSection(
            title: 'Go to',
            inset: 56,
            children: [
              TkListRow(title: 'Things we have', sub: 'What the business bought to keep', icon: 'b-hash', square: look.violet, onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ThingsPage(auth: _page.auth)))),
            ],
          ),
          Text('The money itself is for those who manage it.', style: tkText(size: 13, color: t.muted)),
        ],
      );
    }
    return TkPageScreen(
      title: 'Wallet',
      titleSize: 30,
      back: !_page.tab,
      backLabel: _page.backLabel,
      description: 'The business’s Taskiem wallet: what it holds, its own account number for customers and for adding money, and what moved in and out of it; Money, for the period’s money in and out, invoices, bills, statements and fees. Withdraw sends the wallet’s money to the business’s own bank account, after an owner’s OK; automatic transfers send it there on their own.',
      onRefresh: _load,
      // The balance on the page's green, edge to edge; with no wallet yet, the
      // offer of one on the page.
      hero: none ? null : WalletCard(auth: _page.auth, read: w, onChanged: _load, now: _page.now),
      children: [
        if (none) WalletCard(auth: _page.auth, read: w, onChanged: _load, now: _page.now),
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
        if (recent == null && _error == null) const TkLoading(rows: 3, label: 'Loading the transactions…'),
        if (recent != null)
          TkSection(
            title: 'Recent transactions',
            inset: 56,
            onSeeAll: () => openTransactions(context, _page.auth, channel: channel, backLabel: 'Back to Wallet', now: _page.now),
            seeAllLabel: 'See all transactions',
            empty: 'No money has moved yet. It shows here as it comes in and goes out.',
            children: [for (final m in recent.take(8)) txRow(context, m, now: (_page.now ?? DateTime.now)(), onTap: () => openTransaction(context, _page.auth, m, now: _page.now))],
          ),
        if (w != null && w.hasWallet && r != null)
          TkSection(
            title: 'Your wallet',
            inset: 56,
            children: [
              // Set on the phone (the founder, 2 December 2026): owners
              // change them; the rest see them.
              TkListRow(
                title: 'Withdrawal account',
                sub: to == null ? (_owner ? 'Choose the bank account withdrawals go to' : 'An owner chooses it') : '${to.accountName} · ${to.bankName ?? 'Your bank'} ${to.accountNumber.length > 4 ? '••${to.accountNumber.substring(to.accountNumber.length - 4)}' : to.accountNumber}',
                icon: 'b-bank',
                square: look.violet,
                onTap: _owner
                    ? () async {
                        final saved = await openPay<ReceiveMoney>(context, (_) => WithdrawalAccountPage(auth: _page.auth, setting: r));
                        if (saved != null) await _load();
                      }
                    : null,
              ),
              TkListRow(
                title: 'Automatic transfers',
                sub: sweepWords(r.sweep),
                icon: 'b-clock',
                square: look.blue,
                onTap: _owner
                    ? () async {
                        final saved = await openPay<ReceiveMoney>(context, (_) => AutoTransfersPage(auth: _page.auth, setting: r));
                        if (saved != null) await _load();
                      }
                    : null,
              ),
              TkListRow(
                title: 'Statement',
                sub: 'A PDF or CSV of the wallet, for any period',
                icon: 'b-download',
                square: look.teal,
                onTap: () => showTxExport(context, _page.auth, const TxFilter(period: 'month', channel: walletChannel), now: (_page.now ?? DateTime.now)()),
              ),
            ],
          ),
      ],
    );
  }
}
