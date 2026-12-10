// The Wallet (docs/spec/transactions-page.md, "The wallet"; the founder,
// 1 December 2026: "a dedicated wallet page that works like a proper
// fintech app"): the business's Taskiem wallet as a phone bank shows an
// account. At the top its balance card (what is available, large, with an
// eye that hides it on this phone; the ledger when it differs; when it was
// read), the wallet's own account number with Copy and Share, and five
// actions: Add money (the number, to transfer to), Send (its arc: Bank
// account, Saved person, Several people; each its form),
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
import '../kit/arc_menu.dart';
import '../kit/balance.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkSmallButton;
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart' show TkButtonRow, TkCallout, TkEyebrow, TkSquare, TkTopCard;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow, TkRoute, TkSection;
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show TkLines, showTkSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bills.dart' show buyBills;
import 'chat_link_page.dart' show shareWords;
import 'groups.dart' show pickAction;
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

/// Whether the balance is hidden: kept on this phone, the same on Money
/// and the Wallet.
final walletHidden = ValueNotifier<bool>(false);
bool _hiddenRead = false;

Future<void> _readHidden(Auth auth) async {
  if (_hiddenRead) return;
  _hiddenRead = true;
  try {
    walletHidden.value = await auth.store.keys.read('wallet-balance-hidden') == 'yes';
  } on Object {
    // Shown, as it starts.
  }
}

Future<void> _toggleHidden(Auth auth) async {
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
  return showTkSheet<void>(context, (sheet) {
    final look = TkLook.of(sheet);
    return TkFormSheet(
      title: 'Add money',
      crumb: 'To your Taskiem wallet',
      second: 'Copy',
      onSecond: () => copyAccount(sheet, a),
      action: 'Share details',
      actionIcon: 'b-share',
      onAction: () => shareWords(accountWords(a)),
      children: [
        TkFormGroup(
          title: 'Transfer to it from any bank',
          children: [
            TkLines([('Bank', a.bank), ('Account number', tkSpacedNumber(a.number)), if (a.name.isNotEmpty) ('Name', a.name)]),
          ],
        ),
        TkCallout(
          leading: TkSquare('b-clock', color: look.teal),
          title: 'It arrives in a minute or two',
          sub: 'It shows in Transactions. Customers can pay into it too.',
          color: look.teal,
        ),
      ],
    );
  });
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
typedef WalletSendWay = ({String label, String icon, Future<bool> Function(BuildContext context) open});

/// The ways Send offers [auth] (the founder, 9 December 2026: Send's arc):
/// Bank account (the "Pay an account number" form) and Saved person (Pay
/// someone), as [payFormsOf] offers them, and Several people (Pay several
/// people, a business's batch) where either is offered; never on You,
/// whose wallet pays one person at a time.
Future<List<WalletSendWay>> walletSendWays(Auth auth) async {
  final forms = await payFormsOf(auth);
  Future<bool> pay(BuildContext context, ChatAction action) async => await openPay<Object>(context, (_) => PaySheet(auth: auth, action: action, from: 'tools')) != null;
  return [
    if (forms.account case final a?) (label: 'Bank account', icon: 'b-bank', open: (c) => pay(c, a)),
    if (forms.person case final a?) (label: 'Saved person', icon: 'b-person', open: (c) => pay(c, a)),
    if (!auth.isYou && (forms.account != null || forms.person != null)) (label: 'Several people', icon: 'b-group', open: (c) async => await openPayMany(c, auth) != null),
  ];
}

/// Send money away from the card (Attach's Send money in the Taskiem chat
/// and in a person's chat, 10 December 2026): the ways Send's arc offers
/// [auth] (`walletSendWays`), as a list to pick from; [first] (a way's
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
  final k = await pickAction(context, title: 'Send money', actions: [for (final w in ways) (w.label, w.label, w.icon, false)]);
  if (k == null || !context.mounted) return false;
  return ways.firstWhere((w) => w.label == k).open(context);
}

/// Send on a wallet's card (the Wallet's and You's wallet's): a tap opens
/// its arc (the founder, 9 December 2026), fanned down across the screen
/// just under the card's round actions, Send's disc turned into an × over
/// the dim; each item opens its form, and [paid] is called once one pays.
/// One way only: its form at once, no arc of one. None: the words that
/// sending is not set up.
class WalletSendArc {
  WalletSendArc({required this.auth, required this.changed, required this.paid});
  final Auth Function() auth;

  /// The arc opened or closed: the card draws Send as open or not.
  final VoidCallback changed;
  final VoidCallback paid;

  final link = LayerLink();
  TkArcMenu? _menu;
  bool _reading = false;

  bool get open => _menu != null;

  /// What the card's Send is given.
  TkBalanceArc get spec => (label: 'Send', link: link, open: open, onTap: (c) => unawaited(tap(c)));

  Future<void> tap(BuildContext action) async {
    final was = _menu;
    if (was != null) {
      was.close();
      return;
    }
    if (_reading) return;
    _reading = true;
    final List<WalletSendWay> ways;
    try {
      ways = await walletSendWays(auth());
    } finally {
      _reading = false;
    }
    if (!action.mounted) return;
    Future<void> go(WalletSendWay w) async {
      if (!action.mounted) return;
      if (await w.open(action)) paid();
    }

    if (ways.isEmpty) {
      showTkToast(action, 'Sending money is not set up for you. Ask an owner.');
      return;
    }
    if (ways.length == 1) return go(ways.single);
    final box = action.findRenderObject();
    final width = MediaQuery.sizeOf(action).width;
    final under = box is RenderBox && box.hasSize ? box.localToGlobal(Offset.zero).dy + box.size.height : null;
    late final TkArcMenu menu;
    menu = showTkArcMenu(
      action,
      link: link,
      label: 'Send menu',
      // Centred on the screen, just under Send's word: fanned downward.
      centre: under == null ? null : Offset(width / 2, under + 6),
      from: -165,
      to: -15,
      most: 118,
      anchorAt: Alignment.topCenter,
      anchor: (context, open) => TkBalanceDisc(icon: 'b-send', open: open),
      onClosed: () {
        if (identical(_menu, menu)) {
          _menu = null;
          changed();
        }
      },
      items: [for (final w in ways) TkArcItem(label: w.label, icon: w.icon, onTap: () => unawaited(go(w)))],
    );
    _menu = menu;
    changed();
  }

  /// The card goes: the arc with it, at once.
  void dispose() {
    final m = _menu;
    _menu = null;
    m?.close(now: true);
  }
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
  late final _send = WalletSendArc(
    auth: () => widget.auth,
    changed: () {
      if (mounted) setState(() {});
    },
    paid: () => widget.onChanged?.call(),
  );

  @override
  void initState() {
    super.initState();
    unawaited(_readHidden(widget.auth));
  }

  @override
  void dispose() {
    _send.dispose();
    super.dispose();
  }

  DateTime get _now => (widget.now ?? DateTime.now)();

  String _updated(DateTime at) {
    final l = at.toUtc().add(const Duration(hours: 1));
    return 'Updated ${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
  }

  Future<void> _open() async {
    final opened = await showTkSheet<bool>(context, (_) => OpenWalletSheet(auth: widget.auth));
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
        // Its arc (`arc:` below) opens on the tap.
        onTap: auth.can('money.pay') ? () {} : null,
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
          onToggle: available == null ? null : () => _toggleHidden(widget.auth),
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
          arc: _send.spec,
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

class WalletPage extends StatefulWidget {
  const WalletPage({super.key, required this.auth, this.backLabel = 'Back', this.now, this.tab = false});
  final Auth auth;
  final String backLabel;

  /// The bottom bar's Wallet tab: no Back.
  final bool tab;
  final DateTime Function()? now;

  @override
  State<WalletPage> createState() => _WalletPageState();
}

class _WalletPageState extends State<WalletPage> {
  WalletRead? _w;
  List<Movement>? _recent;
  String? _error;

  /// Someone who may see stock but not the money (table.read without
  /// invoice.read): only Things we have, as on the web, and nothing of the
  /// money is read.
  bool get _thingsOnly => thingsOnly(widget.auth);

  @override
  void initState() {
    super.initState();
    if (_thingsOnly) return;
    _load();
  }

  Future<void> _load() async {
    final w = await readWallet(widget.auth);
    if (!mounted) return;
    setState(() => _w = w);
    try {
      final r = await widget.auth.api.listMoneyEntries(movements: 'true', limit: '8', channel: w.hasWallet ? walletChannel : null);
      if (mounted) setState(() => (_recent = r.entries, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }


  /// An owner changes where withdrawals go and automatic transfers.
  bool get _owner => (widget.auth.me?.roles as List?)?.contains('owner') ?? false;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final w = _w;
    final recent = _recent;
    final r = w?.receive;
    final to = r?.withdrawTo;
    final channel = w?.hasWallet ?? false ? walletChannel : '';
    if (_thingsOnly) {
      final t = TkTheme.tokens(context);
      return TkPageScreen(
        title: 'Wallet',
        titleSize: 30,
        back: !widget.tab,
        backLabel: widget.backLabel,
        children: [
          TkSection(
            title: 'Go to',
            inset: 56,
            children: [
              TkListRow(title: 'Things we have', sub: 'What the business bought to keep', icon: 'b-hash', square: look.violet, onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ThingsPage(auth: widget.auth)))),
            ],
          ),
          Text('The money itself is for those who manage it.', style: tkText(size: 13, color: t.muted)),
        ],
      );
    }
    return TkPageScreen(
      title: 'Wallet',
      titleSize: 30,
      back: !widget.tab,
      backLabel: widget.backLabel,
      description: 'The business’s Taskiem wallet: what it holds, its own account number for customers and for adding money, and what moved in and out of it; Money, for the period’s money in and out, invoices, bills, statements and fees. Withdraw sends the wallet’s money to the business’s own bank account, after an owner’s OK; automatic transfers send it there on their own.',
      onRefresh: _load,
      children: [
        WalletCard(auth: widget.auth, read: w, onChanged: _load, now: widget.now),
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
        if (recent == null && _error == null) const TkLoading(rows: 3, label: 'Loading the transactions…'),
        if (recent != null)
          TkSection(
            title: 'Recent transactions',
            inset: 56,
            onSeeAll: () => openTransactions(context, widget.auth, channel: channel, backLabel: 'Back to Wallet', now: widget.now),
            seeAllLabel: 'See all transactions',
            empty: 'No money has moved yet. It shows here as it comes in and goes out.',
            children: [for (final m in recent.take(8)) txRow(context, m, now: (widget.now ?? DateTime.now)(), onTap: () => openTransaction(context, widget.auth, m, now: widget.now))],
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
                        final saved = await openPay<ReceiveMoney>(context, (_) => WithdrawalAccountPage(auth: widget.auth, setting: r));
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
                        final saved = await openPay<ReceiveMoney>(context, (_) => AutoTransfersPage(auth: widget.auth, setting: r));
                        if (saved != null) await _load();
                      }
                    : null,
              ),
              TkListRow(
                title: 'Statement',
                sub: 'A PDF or CSV of the wallet, for any period',
                icon: 'b-download',
                square: look.teal,
                onTap: () => showTxExport(context, widget.auth, const TxFilter(period: 'month', channel: walletChannel), now: (widget.now ?? DateTime.now)()),
              ),
            ],
          ),
      ],
    );
  }
}
