// Pay one person (P1; docs/spec/chat-pay-people.md "Pay one person", and
// chat-menus.md M4's forms): the Pay sheet. An action of the chat's
// catalogue with `confirm: "passkey"` (pay.person, pay.account) is not
// sent to Taskiem as typed words: its form prepares the payment (POST
// /v1/payments), then shows what the bank says, large, with who, the bank,
// the account masked, how much and what for, and what to look at first (a
// first payment, an account changed, the same payment again). Pay
// confirms it for this payment alone, in the app's order
// (pay_confirm.dart): this phone's fingerprint, then the person's PIN in
// the app's own pad, and only then the passkey (money.pay on
// payment:<id>), with the one line why before it is asked for. Nothing
// pays on words.

import 'dart:async';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show TkSwitchRow, errorWords, groupNaira;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/sheet.dart';
import '../screens/you_fingerprint.dart' show turnOnFingerprintSheet;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'bills.dart' show BillFor, BillToken, billIcon, billWhat, billWhatShort, billWho;
import 'chats.dart' show ChatAvatar;
import 'deal.dart' show dealKobo;
import '../kit/list.dart' show TkEmpty, TkSearchBox;
import '../kit/page.dart' show TkPageScreen;
import 'pay_diary.dart' show bankNameCase;
import 'pay_chip.dart' show askToSave, payFromReading;
import 'pay_confirm.dart';
import 'pin_pad.dart' show askPin, openPinSettings;
import 'photo_text.dart' show PhotoAI, PhotoReadingLine, filledFromPhoto, readPhotoFromPhone, readPhotoWithAICut, readingPhoto;
import 'words.dart' show CardTone, naira;
import 'saved_accounts.dart' show SavedApi;
import 'saved_suggest.dart' show AddToSavedNote, addToOfferOf;
import 'saved_smart.dart' show PartChange, changeSmartPayment, pickSmartAccount, saveOrGroup, smartPartWords, whichAccountChoices;

/// What a payment is for: the catalogue's words ("a delivery") and the
/// server's (delivery).
const payPurposes = [('a bill', 'bill'), ('wages', 'wages'), ('a delivery', 'delivery'), ('a refund', 'refund'), ('stock bought', 'stock'), ('other', 'other')];

/// The server's purpose for the words chosen (or typed); other when none.
String purposeOf(String words) {
  final w = words.trim().toLowerCase();
  for (final (said, key) in payPurposes) {
    if (w == said || w == key) return key;
  }
  return 'other';
}

/// What a payment is for, in words: its own words for other.
String purposeWords(Payment p) {
  final note = p.purposeNote ?? '';
  if (p.purpose == 'other' && note.isNotEmpty) return note;
  final w = payPurposes.where((x) => x.$2 == p.purpose).firstOrNull?.$1 ?? p.purpose;
  return w[0].toUpperCase() + w.substring(1);
}

/// A payment's status in words, and its tone.
({String words, CardTone tone}) paymentStatus(String status) => switch (status) {
  'prepared' => (words: 'Not sent yet', tone: CardTone.warn),
  'sending' => (words: 'Sending', tone: CardTone.plain),
  'waiting_ok' => (words: 'Waiting for an OK', tone: CardTone.warn),
  'paid' => (words: 'Paid', tone: CardTone.lime),
  'failed' => (words: 'Not paid', tone: CardTone.danger),
  'rejected' => (words: 'Refused', tone: CardTone.danger),
  'unknown' => (words: 'Sent, waiting for the bank', tone: CardTone.plain),
  'cancelled' => (words: 'Cancelled', tone: CardTone.plain),
  'reversed' => (words: 'Came back', tone: CardTone.danger),
  _ => (words: status, tone: CardTone.plain),
};

/// A payment's status as its page and the list say it: one said by voice
/// and not paid within its hour ran out (docs/spec/voice.md §38).
({String words, CardTone tone}) paymentState(Payment p) => p.ranOut == true && p.status == 'prepared' ? (words: 'Ran out', tone: CardTone.plain) : paymentStatus(p.status);

int? _koboOf(Object? v) => v is num ? v.toInt() : null;

/// The fee before paying, in words (paying people H7, Settled 4 and 7):
/// "₦45,000 + ₦25 fee", that the fee shows after paying, or the wallet's
/// route (lib/payments.ts feeWords); a purchase's, the provider's on top
/// or none.
String payFeeWords(Payment p) {
  if (p.route == 'wallet') return 'Taskiem wallet · arrives at once, no fee';
  final fee = _koboOf(p.feeQuoteKobo);
  final bill = p.bill;
  if (bill != null) {
    // A purchase: none on airtime and data; on electricity and TV the
    // provider's, on top of the amount (lib/billbuy.ts billFeeWords).
    if (bill.feeOnTop != true) return 'No fee';
    if (fee == null) return "Plus the provider's fee, taken with it";
    return "${naira(p.amountKobo)} + ${naira(fee)} provider's fee";
  }
  if (fee == null) return 'The fee shows after paying';
  return '${naira(p.amountKobo)} + ${naira(fee)} fee';
}

/// The balance once a payment and its fee are paid; null when not known.
int? payBalanceAfter(Payment p) {
  final b = _koboOf(p.balanceKobo);
  if (b == null) return null;
  return b - p.amountKobo - (_koboOf(p.feeQuoteKobo) ?? 0);
}

/// A diary line's state (lib/payments.ts diaryState): received, failed
/// with Try again, or on its way.
/// A purchase (airtime, data, electricity, TV) is bought, not received
/// by a bank (lib/payments.ts billDiaryWords).
({String words, bool again}) payDiaryState(String status, {bool bill = false}) => switch (status) {
  'paid' when bill => (words: 'Bought', again: false),
  'failed' when bill => (words: 'Not bought: refunded to your balance', again: true),
  'sending' || 'unknown' when bill => (words: 'Buying…', again: false),
  'paid' => (words: 'Received', again: false),
  'failed' => (words: 'Failed: refunded to your balance', again: true),
  'reversed' => (words: 'Came back: refunded to your balance', again: true),
  'waiting_ok' => (words: 'Waiting for the owner’s OK', again: false),
  'rejected' => (words: 'Refused: nothing was paid', again: false),
  'cancelled' => (words: 'Cancelled: nothing was paid', again: false),
  _ => (words: 'Sent, waiting for the bank', again: false),
};

/// Kobo as naira to type in a form, exactly: "6500", or "6500.50" with
/// its kobo (lib/payments.ts nairaTyped).
String nairaTyped(int kobo) {
  final k = kobo.abs() % 100;
  final n = kobo ~/ 100;
  return k == 0 ? '$n' : '$n.${'$k'.padLeft(2, '0')}';
}

/// A beneficiary's name from the bank's name: its first word, lowered.
String beneficiaryName(String? accountName) {
  final w = (accountName ?? '').trim().split(RegExp(r'\s+')).first;
  final out = w.toLowerCase().replaceAll(RegExp(r'[^\p{L}\p{N}_-]', unicode: true), '');
  return out.length > 32 ? out.substring(0, 32) : out;
}

/// What people are paid from, at the top of a purchase's page (Settled 2):
/// the balance, and Add money: the Taskiem wallet's own account number.
/// Paying a person shows only the balance, under How much? (the founder,
/// 8 December 2026: [PaySheet]); Add money is the Wallet's.
class PayBalanceRow extends StatefulWidget {
  const PayBalanceRow({super.key, required this.auth});
  final Auth auth;

  @override
  State<PayBalanceRow> createState() => _PayBalanceRowState();
}

class _PayBalanceRowState extends State<PayBalanceRow> {
  GetPayBalanceResponse? _b;
  bool _open = false;

  @override
  void initState() {
    super.initState();
    unawaited(widget.auth.api.getPayBalance().then((r) {
      if (mounted) setState(() => _b = r);
    }, onError: (Object _) {}));
  }

  @override
  Widget build(BuildContext context) {
    final b = _b;
    if (b == null || b.from.isEmpty) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    final available = _koboOf(b.availableKobo);
    final add = b.addMoney;
    // One line, as a bank app's: what it is paid from and what it holds;
    // Add money opens the wallet's own number under it.
    final line = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Expanded(
              child: Semantics(
                label: available == null ? 'Paid from ${b.from}' : 'Balance ${naira(available)}, in ${b.from}',
                excludeSemantics: true,
                child: Text.rich(
                  TextSpan(
                    children: [
                      TextSpan(text: available == null ? 'Paid from ' : 'From ${b.from} · '),
                      TextSpan(text: available == null ? b.from : naira(available), style: line.copyWith(fontWeight: FontWeight.w600, color: t.text)),
                    ],
                  ),
                  style: line,
                ),
              ),
            ),
            if (add != null) ...[
              const SizedBox(width: 12),
              TkInWords(label: _open ? 'Hide' : 'Add money', size: 15, semantics: 'Add money: your Taskiem wallet’s account number', onTap: () => setState(() => _open = !_open)),
            ],
          ],
        ),
        if (_open && add != null) ...[
          const SizedBox(height: 16),
          Text('Send money from your bank to it', style: tkText(size: 15, weight: 600, lineHeight: 1.4, color: t.text)),
          const SizedBox(height: 4),
          Transform.translate(
            offset: const Offset(-4, 0),
            child: SizedBox(width: double.infinity, child: TkLines([('Bank', add.bankName), ('Account number', add.accountNumber), ('Name', add.accountName)])),
          ),
          Align(
            alignment: Alignment.centerLeft,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: TkInWords(
                label: 'Copy the account number',
                size: 15,
                flush: true,
                onTap: () async {
                  await Clipboard.setData(ClipboardData(text: add.accountNumber));
                  if (context.mounted) showTkToast(context, 'Account number copied');
                },
              ),
            ),
          ),
        ],
      ],
    ));
  }
}

/// The bank's name for the account once checked, else the payee's.
String paymentName(Payment p) {
  final n = p.accountName;
  return n is String && n.trim().isNotEmpty ? n : p.payee;
}

/// Who and where, under the name: the payee when the bank calls them
/// otherwise, the bank, the account masked.
String paymentWhere(Payment p) {
  final name = paymentName(p);
  return [if (p.payee.isNotEmpty && p.payee.toLowerCase() != name.toLowerCase() && (p.account.isEmpty || !p.payee.contains(p.account))) p.payee, p.bankName, p.account].where((x) => x.isNotEmpty).join(' · ');
}

/// What the bank's name says against a prepared payment: that the bank
/// could not name the account, or that a saved account not paid before is
/// in a name with no word of the one it was saved under (lib/payments.ts
/// payWarnings). Null when there is nothing to say.
String? payNameWarning(Payment p) {
  if (p.status != 'prepared' || p.kind == 'bill' || p.bill != null) return null;
  final bank = p.accountName is String ? (p.accountName as String).trim() : '';
  if (bank.isEmpty) return 'The bank could not name this account. Check the number with them.';
  if (p.savedId == null || !(p.firstPayment == true || p.changedAccount == true) || sharesWord(p.payee, bank)) return null;
  return 'You saved this as ${p.payee}; the bank says $bank. Check it is the right person before you pay.';
}

/// Why a payment waits for the owner's OK, in words.
String needsOkWords(String needs) => [
  for (final n in needs.split(','))
    switch (n.trim()) {
      'limit' => 'Over the limit you may pay',
      'changed' => 'The account changed since it was last paid',
      'first' => 'Never paid before',
      _ => '',
    },
].where((w) => w.isNotEmpty).join('; ');

/// What was said when it was sent: at once, or waiting for the owner's OK.
String paymentSentWords(Payment p) => p.status == 'waiting_ok' ? 'Sent for the owner’s OK' : 'Sent to the bank';

// A prepared payment is confirmed through PayConfirm (pay_confirm.dart),
// in the Pay sheet or, from a place with no sheet of its own,
// confirmPaymentInApp: the fingerprint, the PIN, then the passkey.

/// Whether the name a message gives is the bank's: every word of one
/// among the other's (the bank often has a middle name more), any order.
bool sameName(String said, String bank) {
  List<String> words(String s) => s.toLowerCase().split(RegExp('[^a-z]+')).where((w) => w.length > 1).toList();
  final a = words(said), b = words(bank);
  if (a.isEmpty || b.isEmpty) return true;
  return a.every(b.contains) || b.every(a.contains);
}

/// Letters without the marks names here are written with ("ádé" is "ade").
String _unmarked(String s) {
  const plain = {'a': 'áàâǎāãä', 'e': 'éèêěēẹë', 'i': 'íìîǐīịï', 'o': 'óòôǒōọõö', 'u': 'úùûǔūụü', 'n': 'ńǹṅñ', 's': 'ṣ', 'm': 'ḿ', 'c': 'ç'};
  var out = s.replaceAll(RegExp('[\u0300-\u036f]'), '');
  plain.forEach((to, from) => out = out.replaceAll(RegExp('[$from]'), to));
  return out;
}

/// Whether two names have a word in common, marks and capitals aside; true
/// when either has none to compare (lib/payments.ts sharesWord).
bool sharesWord(String a, String b) {
  List<String> words(String s) => RegExp('[a-z0-9]+').allMatches(_unmarked(s.toLowerCase())).map((m) => m[0]!).where((w) => w.length > 1).toList();
  final x = words(a), y = words(b);
  return x.isEmpty || y.isEmpty || x.any(y.contains);
}

/// The name a message (or a photo: [saidIn]) gave against the bank's, in
/// amber, when they differ.
Widget? nameDiffers(BuildContext context, String said, String bank, {String saidIn = 'message'}) {
  if (said.trim().isEmpty || bank.trim().isEmpty || sameName(said, bank)) return null;
  final look = TkLook.of(context);
  return TkCallout(
    leading: TkSquare('b-alert', color: look.orange),
    title: 'The $saidIn says ${said.trim()}; the bank says ${bank.trim()}.',
    sub: 'Check with them before you pay.',
    subLines: 3,
    color: look.orange,
  );
}

/// The bank picker over [list] (GET /v1/payments/banks): a page of its own,
/// as a bank app's (the founder, 2 December 2026), its search fixed under
/// the head while the banks scroll. The banks a number can be at first,
/// said so when [forNumber]; for an owner with [likely], the bank's name
/// for the number at each of them checked as the page opens, under its
/// name. The bank's name chosen, or null.
Future<String?> pickPayBank(
  BuildContext context,
  List<ListPayBanksResponseBanksItem> list, {
  String? value,
  bool forNumber = true,
  String? number,
  Future<Map<String, PayNameCheckResponseBanksItem>> Function()? likely,
  String backLabel = 'Back to Send money',
}) {
  final hasLikely = forNumber && list.any((b) => b.likely == true);
  return Navigator.of(context).push<String>(
    TkRoute<String>(pageBuilder: (_, _, _) => PayBankPage(banks: list, value: value, likelyFirst: hasLikely, number: number, likely: likely, backLabel: backLabel)),
  );
}

class PayBankPage extends StatelessWidget {
  const PayBankPage({super.key, required this.banks, this.value, this.likelyFirst = false, this.number, this.likely, this.backLabel = 'Back to Send money'});
  final String backLabel;
  final List<ListPayBanksResponseBanksItem> banks;
  final String? value;
  final bool likelyFirst;
  final String? number;
  final Future<Map<String, PayNameCheckResponseBanksItem>> Function()? likely;

  @override
  Widget build(BuildContext context) => TkOpen(child: _PayBankPage(this));
}

class _PayBankPage extends StatefulWidget {
  const _PayBankPage(this.page);
  final PayBankPage page;

  @override
  State<_PayBankPage> createState() => _PayBankPageState();
}

class _PayBankPageState extends State<_PayBankPage> {
  PayBankPage get _page => widget.page;

  final _q = TextEditingController();
  Map<String, PayNameCheckResponseBanksItem> _said = const {};
  bool _checking = false;

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
    final likely = _page.likely;
    if (_page.likelyFirst && likely != null) {
      _checking = true;
      // Once the page is drawn: the check changes the form under it.
      WidgetsBinding.instance.addPostFrameCallback((_) {
        unawaited(likely().then((r) {
          if (mounted) setState(() => (_said = r, _checking = false));
        }, onError: (Object _) {
          if (mounted) setState(() => _checking = false);
        }));
      });
    }
  }

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  Widget _row(ListPayBanksResponseBanksItem b, {bool likely = false}) {
    final look = TkLook.of(context);
    final said = _said[b.code];
    final name = (said?.accountName ?? '').trim();
    final sub = !likely
        ? ''
        : name.isNotEmpty
        ? name
        : said != null
        ? (said.problem ?? 'No account found here')
        : (_checking ? 'Checking the name…' : 'Likely for this number');
    final on = (_page.value ?? '').toLowerCase() == b.name.toLowerCase();
    return TkListRow(
      key: ValueKey('bank ${b.code} ${b.name} $likely'),
      title: b.name,
      sub: sub,
      icon: 'b-bank',
      chevron: false,
      trailing: on ? const TkTick(true) : null,
      subColor: name.isNotEmpty ? look.accent : null,
      semanticsLabel: [b.name, if (sub.isNotEmpty) sub, if (on) 'chosen'].join(', '),
      onTap: () => Navigator.of(context).pop(b.name),
    );
  }

  @override
  Widget build(BuildContext context) {
    final q = _q.text.trim().toLowerCase();
    bool shown(ListPayBanksResponseBanksItem b) => q.isEmpty || b.name.toLowerCase().contains(q);
    final likely = _page.likelyFirst ? _page.banks.where((b) => b.likely == true && shown(b)).toList() : const <ListPayBanksResponseBanksItem>[];
    final all = _page.banks.where(shown).toList();
    final n = _page.number;
    return TkPageScreen(
      title: 'Choose a bank',
      backLabel: _page.backLabel,
      // As a bank app's: the search stays put; only the banks scroll.
      under: TkSearchBox(controller: _q, hint: 'Search banks', label: 'Search banks', margin: const EdgeInsets.fromLTRB(16, 0, 16, 8)),
      children: [
        if (likely.isNotEmpty) TkSection(title: n == null ? 'Likely for this number' : 'Likely for $n', inset: 56, children: [for (final b in likely) _row(b, likely: true)]),
        if (all.isEmpty)
          TkEmpty(icon: 'search', title: 'No bank called that', line: 'Try the start of its name: guaranty, kuda…')
        else
          TkSection(title: likely.isEmpty ? null : 'All banks', inset: 56, children: [for (final b in all) _row(b)]),
      ],
    );
  }
}

/// The Pay sheet's form for one of the business's riders, paid to the bank
/// account kept for their payouts: how much, what for (a delivery unless
/// changed) and a note.
ChatAction riderPayAction(String name) => ChatAction.fromJson({
  'id': 'pay.rider',
  'title': 'Pay $name',
  'line': 'To the bank account kept for their payouts',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
  'fields': [
    {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
    {
      'key': 'for',
      'label': 'What is it for?',
      'kind': 'choice',
      'choices': [for (final (w, _) in payPurposes) w],
    },
    {'key': 'note', 'label': 'A few words for their bank statement?', 'kind': 'text', 'optional': true},
  ],
});

/// The Pay sheet's form for an order's refund (H7): the customer's account
/// number and bank, the amount owed back and "a refund", filled in.
ChatAction refundPayAction(String reference) => ChatAction.fromJson({
  'id': 'pay.account',
  'title': 'Pay back $reference',
  'line': 'Their account: the bank’s name for it is checked first',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
  'fields': [
    {'key': 'number', 'label': 'Their account number', 'hint': '10 digits.', 'kind': 'account'},
    {'key': 'bank', 'label': 'Which bank is it with?', 'kind': 'bank'},
    {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
    {
      'key': 'for',
      'label': 'What is it for?',
      'kind': 'choice',
      'choices': [for (final (w, _) in payPurposes) w],
    },
  ],
});

/// The Pay sheet's form for a staff member, paid to the saved account
/// linked to them (outside payroll, which is Payrolla's): how much, what
/// for (wages unless changed) and a note.
ChatAction staffPayAction(String name) => ChatAction.fromJson({
  'id': 'pay.staff',
  'title': 'Pay $name',
  'line': 'To the account linked to them, outside payroll',
  'icon': 'money',
  'does': 'asks',
  'opens': 'form',
  'tool': 'pay',
  'confirm': 'passkey',
  'fields': [
    {'key': 'amount', 'label': 'How much?', 'kind': 'money'},
    {
      'key': 'for',
      'label': 'What is it for?',
      'kind': 'choice',
      'choices': [for (final (w, _) in payPurposes) w],
    },
    {'key': 'note', 'label': 'A few words for their bank statement?', 'kind': 'text', 'optional': true},
  ],
});

/// Opens a step of paying (Send money, a payment) as a page of its own,
/// as a bank app's (the founder, 2 December 2026: never a sheet); what it
/// closes with.
Future<T?> openPay<T>(BuildContext context, WidgetBuilder page) => Navigator.of(context).push<T>(TkRoute<T>(pageBuilder: (context, _, _) => page(context)));

/// Said when a photo has no account number in it.
const noAccountInPhoto = 'No account number in that photo. Type it in.';

/// The Pay sheet over the chat (an action with `confirm: "passkey"`): its
/// form, then the payment prepared to check and pay. Closes with the
/// payment once it is sent, or null.
class PaySheet extends StatelessWidget {
  const PaySheet({super.key, required this.auth, required this.action, this.initial = const {}, this.from = 'chat', this.riderId, this.staffId, this.said = '', this.saidIn = 'message', this.where, this.orderReference});

  /// An order whose refund this pays back (Pay it back): the server caps it
  /// at what is owed and marks the order refunded once paid.
  final String? orderReference;

  /// The chat its diary line goes to: a linked business's (its link); the
  /// person's Taskiem chat when none is given (H7).
  final String? where;
  final Auth auth;
  final ChatAction action;
  final Map<String, String> initial;

  /// Where it started (tools, chat, message, card).
  final String from;

  /// One of the business's riders, paid to their kept bank account.
  final String? riderId;

  /// A staff member, paid to the saved account linked to them.
  final String? staffId;

  /// The name the message gave for the account, set against the bank's.
  final String said;

  /// Where that name was read: a message, or a photo.
  final String saidIn;

  @override
  Widget build(BuildContext context) => TkOpen(child: _PaySheet(this));
}

class _PaySheet extends StatefulWidget {
  const _PaySheet(this.page);
  final PaySheet page;

  @override
  State<_PaySheet> createState() => _PaySheetState();
}

class _PaySheetState extends State<_PaySheet> {
  PaySheet get _page => widget.page;

  /// The payment's Idempotency-Key on You.
  final _key = RequestKey();

  late final List<ChatField> _fields = _page.action.fields ?? const [];
  late final Map<String, TextEditingController> _boxes = {
    for (final f in _fields)
      if (f.kind != 'bank') f.key: TextEditingController(text: f.kind == 'money' ? groupNaira(_page.initial[f.key] ?? '') : _page.initial[f.key] ?? ''),
  };
  // The bank, as its name: chosen from the list, or as the message said it.
  late final Map<String, String> _banksChosen = {
    for (final f in _fields)
      if (f.kind == 'bank' && (_page.initial[f.key] ?? '').isNotEmpty) f.key: _page.initial[f.key]!,
  };
  Map<String, List<String>> _choices = const {};
  // The banks to pay at, for the number they were read for (the likely
  // ones first).
  List<ListPayBanksResponseBanksItem>? _banks;
  String? _banksFor;
  // What each bank said of the number (by its code), for [_saidFor].
  final Map<String, PayNameCheckResponseBanksItem> _said = {};
  String? _saidFor;
  bool _checking = false;
  Payment? _payment;
  bool _busy = false;
  String? _error;
  // The name read for the account, and where (a photo read here replaces
  // the message's).
  late String _saidName = _page.said;
  late String _saidIn = _page.saidIn;
  bool _photoBusy = false;
  // A photo the phone could not read, being read by Taskiem's AI.
  late final _ai = PhotoAI(_page.auth);
  bool _aiReading = false;
  // What it is paid from, for the balance under How much? (null until
  // read, or where it could not be).
  GetPayBalanceResponse? _balance;
  // The narration, when the form has no words field of its own: on their
  // bank statement and in the business's records (the founder, 2 December
  // 2026: a transfer always lets you type one).
  final _narration = TextEditingController();

  static const _typed = {'text', 'phone', 'money', 'number', 'signed', 'choice', 'account', 'bank'};

  @override
  void initState() {
    super.initState();
    for (final b in _boxes.values) {
      b.addListener(() => setState(() {}));
    }
    unawaited(_page.auth.api.getPayBalance().then((r) {
      if (mounted) setState(() => _balance = r);
    }, onError: (Object _) {}));
    final account = _ofKind('account');
    if (account != null) {
      _boxes[account.key]!.addListener(_numberChanged);
      _numberChanged();
    }
    if (_fields.any((f) => !_typed.contains(f.kind))) {
      unawaited(
        _page.auth.api.chatActionChoices(id: _page.action.id).then((r) {
          if (!mounted) return;
          setState(
            () => _choices = {
              for (final e in r.fields.entries) e.key: [for (final x in (e.value as List)) '$x'],
            },
          );
        }, onError: (Object _) {}),
      );
    }
  }

  @override
  void dispose() {
    for (final b in _boxes.values) {
      b.dispose();
    }
    _narration.dispose();
    super.dispose();
  }

  /// The account number typed, once it is 10 digits.
  String? get _number {
    final f = _ofKind('account');
    final v = f == null ? '' : _boxes[f.key]!.text.replaceAll(RegExp(r'[\s-]'), '');
    return RegExp(r'^\d{10}$').hasMatch(v) ? v : null;
  }

  /// A new number: its banks read again (the likely ones first), what the
  /// banks said of the old one let go, and the bank chosen checked.
  void _numberChanged() {
    final n = _number;
    if (n == _saidFor) return;
    _said.clear();
    _saidFor = n;
    if (n == null) return;
    unawaited(
      _loadBanks(n).then((_) {
        final bank = _ofKind('bank');
        final code = bank == null ? '' : _codeOf(_banksChosen[bank.key] ?? '');
        if (code.isNotEmpty) return _check([code]);
      }, onError: (Object _) {}),
    );
  }

  Future<void> _loadBanks(String? number) async {
    if (_banks != null && _banksFor == number) return;
    final r = await _page.auth.api.listPayBanks(account: number);
    if (!mounted) return;
    setState(() => (_banks = r.banks, _banksFor = number));
  }

  /// A bank's code in the list, by its name (as chosen, or as the message
  /// said it); empty when the list is by name alone.
  String _codeOf(String name) {
    final n = name.trim().toLowerCase();
    if (n.isEmpty) return '';
    final list = _banks ?? const <ListPayBanksResponseBanksItem>[];
    return list.where((b) => b.name.toLowerCase() == n).firstOrNull?.code ?? '';
  }

  /// Names are checked before preparing by owners alone (staff pay saved
  /// accounts, checked when saved).
  bool get _owner => (_page.auth.me?.roles as List?)?.contains('owner') ?? false;

  /// The bank's name for the account at these banks (the likely ones, up
  /// to three, when none are named): each answer kept; nothing chosen.
  Future<void> _check(List<String>? codes) async {
    final n = _number;
    if (n == null || !_owner) return;
    setState(() => (_checking = true, _error = null));
    try {
      final r = await _page.auth.api.payNameCheck(body: PayNameCheckRequest(accountNumber: n, bankCodes: codes));
      if (!mounted || _number != n) return;
      setState(() {
        for (final b in r.banks) {
          _said[b.bankCode] = b;
        }
      });
    } on Object catch (e) {
      if (mounted && codes == null) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _checking = false);
    }
  }

  /// What is sent: an amount without the commas the box shows it with.
  String _value(ChatField f) => switch (f.kind) {
    'bank' => _banksChosen[f.key] ?? '',
    'money' => _boxes[f.key]!.text.trim().replaceAll(',', ''),
    _ => _boxes[f.key]!.text.trim(),
  };

  ChatField? _ofKind(String kind) => _fields.where((f) => f.kind == kind).firstOrNull;

  int? get _kobo {
    final f = _ofKind('money');
    return f == null ? null : dealKobo(_value(f));
  }

  /// What is missing or wrong, for the button to wait on.
  String? get _problem {
    for (final f in _fields) {
      // A label is never asked for (the founder, 2 December 2026).
      if (f.optional != true && f.kind != 'choice' && _value(f).isEmpty) return '';
    }
    final account = _ofKind('account');
    if (account != null && !RegExp(r'^\d{10}$').hasMatch(_value(account))) return 'An account number is 10 digits.';
    final k = _kobo;
    if (_ofKind('money') != null && (k == null || k < 100)) return 'Say how much, like 45,000 or 45k.';
    return null;
  }

  Future<void> _pickBank(ChatField f) async {
    if (_banks == null || _banksFor != _number) {
      setState(() => _error = null);
      try {
        await _loadBanks(_number);
      } on Object catch (e) {
        if (mounted) setState(() => _error = errorWords(e));
        return;
      }
    }
    if (!mounted) return;
    final n = _number;
    final v = await pickPayBank(
      context,
      _banks!,
      value: _banksChosen[f.key],
      forNumber: n != null,
      number: n,
      likely: _owner && n != null
          ? () async {
              await _check(null);
              return Map.of(_said);
            }
          : null,
    );
    if (v != null && mounted) _choose(f, v);
  }

  /// A bank chosen: the name check runs at once.
  void _choose(ChatField f, String name) {
    setState(() => _banksChosen[f.key] = name);
    final code = _codeOf(name);
    if (code.isNotEmpty && _number != null && !_said.containsKey(code)) unawaited(_check([code]));
  }

  /// Offered on a sheet opened empty that pays an account number or a
  /// saved account.
  bool get _photoOffered => _page.initial.isEmpty && (_ofKind('account') != null || _ofKind('payee') != null);

  /// From a photo: read on the phone, the words read by Taskiem (`from:
  /// "photo"`), and the form filled in as the chip under a message fills
  /// it: the number, bank and amount, or the saved account by its @name.
  /// Nothing found on the phone: read by Taskiem's AI (I3), and its words
  /// used the same way.
  Future<void> _fromPhoto() async {
    final photo = await readPhotoFromPhone(context, title: 'Account details from a photo', ai: _ai);
    if (photo == null || !mounted) return;
    if (await _fill(photo.words) || !mounted) return;
    if (!await _ai.on()) {
      if (mounted) showTkToast(context, photo.words.isEmpty ? photo.noWords : noAccountInPhoto);
      return;
    }
    if (!mounted) return;
    setState(() => (_photoBusy = true, _aiReading = true));
    final read = await readPhotoWithAICut(context, _page.auth, photo);
    if (!mounted) return;
    setState(() => (_photoBusy = false, _aiReading = false));
    final words = read.words;
    if (words == null) return;
    if (!await _fill(words, cut: read.cut) && mounted) showTkToast(context, noAccountInPhoto);
  }

  /// A photo's words read by Taskiem and the form filled in: false when
  /// they hold no account (nothing said), true when filled or said.
  ///
  /// [cut]: the photo's words were cut off short (a long list read by
  /// Taskiem's AI), said in the one notice after filling, since a second
  /// notice would hide it.
  Future<bool> _fill(String words, {bool cut = false}) async {
    if (words.isEmpty) return false;
    setState(() => (_photoBusy = true, _error = null));
    try {
      final r = await _page.auth.api.readPayment(body: ReadPaymentRequest(text: words, from: 'photo'));
      if (!mounted) return true;
      if (!r.found) return false;
      final fill = payFromReading((account: _ofKind('account') != null ? _page.action : null, person: _ofKind('payee') != null ? _page.action : null), r);
      if (fill == null) {
        showTkToast(context, askToSave);
        return true;
      }
      setState(() {
        _saidName = r.name ?? '';
        _saidIn = 'photo';
        // The bank first: a new number checks the bank chosen.
        for (final f in _fields.where((f) => f.kind == 'bank')) {
          final v = fill.initial[f.key] ?? '';
          if (v.isEmpty) {
            _banksChosen.remove(f.key);
          } else {
            _banksChosen[f.key] = v;
          }
        }
      });
      for (final f in _fields) {
        final v = fill.initial[f.key];
        if (f.kind != 'bank' && v != null) _boxes[f.key]!.text = f.kind == 'money' ? groupNaira(v) : v;
      }
      showTkToast(context, filledFromPhoto(unsure: r.unsure?.contains('account_number') ?? false, cut: cut));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _photoBusy = false);
    }
    return true;
  }

  /// Fill from a photo: a grey camera in the page's head (the founder,
  /// 8 December 2026); the sheet it opens says who may read the photo.
  Widget _photoButton() => TkHeadButton(
    icon: 'b-camera',
    label: _photoBusy ? 'Reading the photo…' : 'Fill from a photo',
    onTap: () {
      if (_photoBusy || _busy || readingPhoto) return;
      unawaited(_fromPhoto());
    },
  );

  /// The balance it is paid from, under How much? where it is known; in
  /// red, with the words, when the amount typed is more.
  ({String? hint, String? error}) _balanceWords() {
    final b = _balance;
    final available = b == null || b.from.isEmpty ? null : _koboOf(b.availableKobo);
    if (available == null) return (hint: null, error: null);
    final k = _kobo;
    if (k != null && k > available) return (hint: null, error: 'More than the balance of ${naira(available)}');
    return (hint: 'Balance ${naira(available)}', error: null);
  }

  /// The payment prepared, from the form: nothing is sent.
  Future<void> _prepare() async {
    setState(() => (_busy = true, _error = null));
    final values = {for (final f in _fields) f.key: _value(f)};
    final payee = _ofKind('payee');
    final account = _ofKind('account');
    final bank = _ofKind('bank');
    final note = _fields.where((f) => f.kind == 'text').firstOrNull;
    final what = _fields.where((f) => f.kind == 'choice').firstOrNull;
    // The payee's @name; a Smarto's account, once picked, by its own name.
    var named = payee == null ? null : values[payee.key]!.replaceFirst(RegExp('^@'), '');
    var mine = false;
    CreatePaymentRequest body({bool mine = false}) => CreatePaymentRequest(
      amountKobo: _kobo!,
      riderId: _page.riderId,
      staffId: _page.staffId,
      payee: named,
      mine: mine ? true : null,
      accountNumber: account == null ? null : values[account.key],
      bankName: bank == null ? null : values[bank.key],
      purpose: what == null ? 'other' : purposeOf(values[what.key]!),
      note: note != null ? (values[note.key]!.isEmpty ? null : values[note.key]) : (_narration.text.trim().isEmpty ? null : _narration.text.trim()),
      from: _page.from,
      where: _page.where,
      orderReference: _page.orderReference,
    );
    // On You (personal-money.md §5) a payment is the person's own, asked
    // with its Idempotency-Key: a retry makes it once.
    Future<Payment> post(CreatePaymentRequest b) async {
      if (!_page.auth.isYou) return (await _page.auth.api.createPayment(body: b)).payment;
      final p = (await _page.auth.api.youCreatePayment(body: YouCreatePaymentRequest.fromJson(b.toJson()), idempotencyKey: _key.of(b.toJson()))).payment;
      _key.done();
      return p;
    }

    if (_page.auth.isYou) mine = true;
    Future<Payment> create() async {
      try {
        return await post(body(mine: mine));
      } on ApiError catch (e) {
        // An owner's own saved account is paid by its name too.
        if (mine || e.body['code'] != 'no_payee' || payee == null) rethrow;
        try {
          final p = await post(body(mine: true));
          mine = true;
          return p;
        } on ApiError catch (own) {
          if (whichAccountChoices(own) == null) throw e;
          mine = true;
          rethrow;
        }
      }
    }

    try {
      Payment p;
      try {
        p = await create();
      } on ApiError catch (e) {
        // A Smarto with no account said and no main one: which (§6.2),
        // then paid by that account's own name.
        final parts = whichAccountChoices(e);
        if (parts == null || named == null || !mounted) rethrow;
        final part = await pickSmartAccount(context, name: named, parts: parts);
        if (part == null || !mounted) return;
        named = part.name;
        p = await create();
      }
      if (mounted) setState(() => _payment = p);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Widget _chips(ChatField f, List<String> choices) => SingleChildScrollView(
    scrollDirection: Axis.horizontal,
    physics: const BouncingScrollPhysics(),
    clipBehavior: Clip.none,
    child: TkChoiceChips<String>(
      label: f.label,
      chips: [for (final c in choices) (c, c)],
      on: _boxes[f.key]!.text,
      onPick: (v) => _boxes[f.key]!.text = v,
    ),
  );

  /// What it is for, as a label to pick (or none): Bill, Wages, Delivery…
  /// Nothing is chosen at first; the one chosen, tapped again, is let go.
  Widget _labels(ChatField f) {
    final on = _boxes[f.key]!.text;
    return TkChoiceChips<String>(
      label: 'Label, optional',
      chips: [for (final c in f.choices ?? const <String>[]) (c, labelWords(c))],
      on: on,
      onPick: (c) => _boxes[f.key]!.text = on == c ? '' : c,
    );
  }

  /// The bank's name for the account, right under the bank as a bank app
  /// shows it (the founder, 2 December 2026): only the name, in the
  /// accent, once checked; or that the bank has none.
  Widget? _nameLine() {
    final bank = _ofKind('bank');
    final n = _number;
    if (bank == null || n == null) return null;
    final name = _banksChosen[bank.key] ?? '';
    if (name.isEmpty) return null;
    final t = TkTheme.tokens(context);
    final b = _said[_codeOf(name)];
    if (b == null) {
      if (!_checking) return null;
      return Text('Checking the name…', style: tkText(size: 14, color: t.muted));
    }
    final ok = (b.accountName ?? '').isNotEmpty;
    if (!ok) {
      return Semantics(
        liveRegion: true,
        child: Text('${b.problem ?? 'No account found at ${b.bankName}.'} Try another bank: the number stays.', style: tkText(size: 14, lineHeight: 1.35, color: t.danger)),
      );
    }
    return Semantics(
      liveRegion: true,
      label: 'The bank says ${b.accountName}',
      excludeSemantics: true,
      child: TkCheckedName(b.accountName!),
    );
  }

  Widget _field(ChatField f) {
    final label = f.optional == true ? '${f.label} (optional)' : f.label;
    switch (f.kind) {
      case 'choice':
        return TkKitField(label: 'Label (optional)', field: false, child: _labels(f));
      case 'bank':
        return TkKitField(
          label: f.label,
          hint: f.hint,
          field: false,
          under: _nameLine(),
          child: TkPickBox(label: f.label, shown: _banksChosen[f.key] ?? 'Choose the bank', empty: _banksChosen[f.key] == null, onTap: () => unawaited(_pickBank(f))),
        );
      case 'text':
        return TkKitField(
          label: 'Narration (optional)',
          hint: 'On their bank statement and in your records.',
          child: TkTextBox(controller: _boxes[f.key]!, size: 15, height: 46, max: 100),
        );
      default:
        final balance = f.kind == 'money' ? _balanceWords() : (hint: null, error: null);
        final hints = [?f.hint, ?balance.hint];
        final box = TkKitField(
          label: label,
          hint: hints.isEmpty ? null : hints.join(' · '),
          error: balance.error,
          child: TkTextBox(
            controller: _boxes[f.key]!,
            size: 15,
            // What the page is about: large, as it is confirmed.
            figure: f.kind == 'money' ? 31 : null,
            max: 150,
            money: f.kind == 'money',
            prefix: f.kind == 'money' ? '₦' : null,
            digits: f.kind == 'account' ? 10 : (f.kind == 'number' ? 6 : null),
            plain: f.kind == 'payee',
          ),
        );
        // The business's saved accounts, as @names: never numbers.
        final choices = _choices[f.key] ?? const <String>[];
        if (choices.isEmpty) return box;
        return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [box, const SizedBox(height: 13), _chips(f, choices)]);
    }
  }

  /// The form's fields in a bank app's order: who (the saved name, or the
  /// number and the bank with the bank's name under it), how much, the
  /// narration, then the label.
  List<Widget> _ordered() {
    int rank(ChatField f) => switch (f.kind) {
      'payee' || 'account' => 0,
      'bank' => 1,
      'money' => 2,
      'text' => 3,
      'choice' => 5,
      _ => 4,
    };
    final fields = [..._fields]..sort((a, b) => rank(a).compareTo(rank(b)));
    final out = <Widget>[for (final f in fields.where((f) => rank(f) < 5)) _field(f)];
    if (!_fields.any((f) => f.kind == 'text')) {
      out.add(
        TkKitField(
          label: 'Narration (optional)',
          hint: 'On their bank statement and in your records.',
          child: TkTextBox(key: const ValueKey('pay-narration'), controller: _narration, size: 15, height: 46, max: 100),
        ),
      );
    }
    out.addAll([for (final f in fields.where((f) => rank(f) == 5)) _field(f)]);
    return out;
  }

  @override
  Widget build(BuildContext context) {
    final p = _payment;
    if (p != null) {
      // An account typed or read (not a saved one, a rider's or a staff
      // member's): offered to be saved as a beneficiary once paid.
      final bank = _ofKind('bank');
      final number = _page.riderId == null && _page.staffId == null && p.savedId == null && !p.personal ? _number : null;
      return PaymentSheet(
        key: ValueKey(p.id),
        auth: _page.auth,
        payment: p,
        fresh: true,
        said: _saidName,
        saidIn: _saidIn,
        saveNumber: number,
        saveBank: bank == null ? null : _banksChosen[bank.key],
        onBack: () => setState(() => _payment = null),
      );
    }
    final problem = _problem;
    final look = TkLook.of(context);
    // Light at the top (the founder, 8 December 2026): the form first; the
    // balance under How much?, Fill from a photo in the head, Add money and
    // bills on the Wallet.
    return TkPageScreen(
      title: _page.action.title,
      backLabel: 'Back',
      action: _photoOffered ? _photoButton() : null,
      foot: TkCta(label: _busy ? 'Checking…' : 'Continue', onTap: _busy || problem != null ? null : _prepare),
      children: [
        if (_aiReading) const PhotoReadingLine(),
        TkFormGroup(children: _ordered()),
        if (problem != null && problem.isNotEmpty && _fields.every((f) => f.optional == true || f.kind == 'choice' || _value(f).isNotEmpty))
          TkCallout(
            leading: TkSquare('b-alert', color: look.orange),
            title: problem,
            color: look.orange,
          ),
        if (_error != null)
          TkCallout(
            leading: TkSquare('b-x', color: look.red),
            title: 'Not ready to pay',
            sub: _error,
            subLines: 4,
            color: look.red,
          ),
      ],
    );
  }
}

/// A label's words on its pill: "a delivery" as Delivery, "stock bought"
/// as Stock bought.
String labelWords(String w) {
  final t = w.trim().replaceFirst(RegExp(r'^an? ', caseSensitive: false), '');
  return t.isEmpty ? w : t[0].toUpperCase() + t.substring(1);
}

/// One payment as a sheet: what the bank calls the account, large; who,
/// the bank and the account masked; how much and what for; what to look at
/// first. A payment not sent yet has Pay (the passkey) and Cancel. Closes
/// with the payment once sent.
class PaymentSheet extends StatelessWidget {
  const PaymentSheet({super.key, required this.auth, required this.payment, this.fresh = false, this.onBack, this.said = '', this.saidIn = 'message', this.saveNumber, this.saveBank, this.onChanged});
  final Auth auth;
  final Payment payment;

  /// Prepared again to another account of its Smarto (Change): the new
  /// payment, which the sheet now confirms, and its card's words.
  final ValueChanged<PartChange>? onChanged;

  /// An account typed or read for this payment: Save as a beneficiary is
  /// offered (on by default), saved once it is paid.
  final String? saveNumber;
  final String? saveBank;

  /// The name the message gave, set against the bank's.
  final String said;

  /// Where that name was read: a message, or a photo.
  final String saidIn;

  /// Prepared in this sheet just now: let go if the sheet closes unpaid.
  final bool fresh;

  /// Back to the form it was prepared from (the prepared one let go).
  final VoidCallback? onBack;

  @override
  Widget build(BuildContext context) => TkOpen(child: _PaymentSheet(this));
}

class _PaymentSheet extends StatefulWidget {
  const _PaymentSheet(this.page);
  final PaymentSheet page;

  @override
  State<_PaymentSheet> createState() => _PaymentSheetState();
}

class _PaymentSheetState extends State<_PaymentSheet> {
  PaymentSheet get _page => widget.page;

  // How it is confirmed (pay_confirm.dart): the fingerprint, then the PIN,
  // then the passkey; the same payment again; what went wrong.
  late final PayConfirm _c = PayConfirm(_page.auth, _page.payment);
  Payment get _p => _c.payment;
  bool _sent = false;
  // The sheet's ticks (Settled 6), and Save as a beneficiary.
  late bool _tell = _page.payment.tellPayee ?? true;
  late bool _receipt = _page.payment.sendReceipt ?? false;
  bool _saveAs = true;
  // Saving it as a beneficiary, just now: the offer to add it to a saved
  // person waits until that is settled (Smartos phase 4).
  bool _saving = false;
  // The offer, once read (once a payment has gone and nothing is saving).
  AddToSavedOffer? _addTo;
  String? _addToRead;
  late final _saveName = TextEditingController(text: beneficiaryName(_page.payment.accountName is String ? _page.payment.accountName as String : null));
  // A step of the sheet's own (cancelling, preparing again) under way.
  bool _working = false;
  // A purchase on its way, asked after; how many times.
  Timer? _after;
  int _asks = 0;

  Auth get _auth => _page.auth;
  bool get _busy => _working || _c.busy;

  @override
  void initState() {
    super.initState();
    _c.addListener(_redraw);
    _c.pin.addListener(_redraw);
    _c.code.addListener(_redraw);
    unawaited(_c.look());
    // The PIN on its own sheet, only when Pay is tapped.
    _c.pinPad = (ask) => askPin(context, ask);
    _c.onForgotPin = () => openPinSettings(context, _page.auth);
    _c.onWent = _went;
    _follow();
  }

  bool get _bill => _p.kind == 'bill' && _p.bill != null;

  /// A purchase on its way is asked after until it ends (for two minutes
  /// at most); a prepaid one paid is read again for its token, which only
  /// the payment read alone carries.
  void _follow() {
    _after?.cancel();
    if (!_bill || _asks >= 24) return;
    final p = _p;
    final waiting = p.status == 'sending' || p.status == 'unknown';
    final token = p.status == 'paid' && p.bill!.hasToken && (p.bill!.token ?? '').isEmpty;
    if (!waiting && !token) return;
    _after = Timer(Duration(seconds: token && _asks == 0 ? 0 : 5), () async {
      _asks++;
      try {
        final n = (await _auth.api.getPayment(id: p.id)).payment;
        if (!mounted || n.id != _p.id) return;
        _c.took(n);
      } on Object {
        // Asked again in a while.
      }
      if (mounted) _follow();
    });
  }

  void _redraw() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _saveName.dispose();
    _after?.cancel();
    // Prepared here and let go unpaid: nothing is left waiting.
    if (_page.fresh && !_c.tried && _p.status == 'prepared') {
      unawaited(_auth.api.cancelPayment(id: _p.id).then((_) {}, onError: (Object _) {}));
    }
    _c.dispose();
    super.dispose();
  }

  /// Paid: saved as a beneficiary, when it was asked.
  Future<void> _saveBeneficiary(Payment p) async {
    final number = _page.saveNumber;
    final name = _saveName.text.trim().replaceFirst(RegExp('^@'), '');
    if (number == null || !_saveAs || name.isEmpty) return;
    setState(() => _saving = true);
    try {
      final r = await saveOrGroup(
        context,
        SavedApi(_auth, _auth.isYou),
        SavedObjectIn(kind: 'bank_account', name: name, title: paymentName(p), bankName: _page.saveBank ?? p.bankName, accountNumber: number),
      );
      // Grouped under a name taken: the toast said where it went.
      if (mounted && r.saved.parts == null) showTkToast(context, 'Saved as @$name');
    } on Object catch (e) {
      if (mounted) showTkToast(context, 'Not saved: ${errorWords(e)}', error: true);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  /// Paid to a new account whose bank's name is a saved person's: the
  /// offer to add it there, read once a payment is paid (never while it
  /// is on its way: it may fail) and nothing is being saved as a
  /// beneficiary (Smartos phase 4).
  void _readAddTo(Payment p, bool bill) {
    if (bill || _saving || _addToRead == p.id || p.status != 'paid') return;
    _addToRead = p.id;
    unawaited(addToOfferOf(_auth, p.id).then((o) {
      if (mounted && o != null && _p.id == o.payment) setState(() => _addTo = o);
    }));
  }

  /// The receipt's link, sent to them from the phone's share sheet.
  Future<void> _sendReceipt() async {
    try {
      final r = await _auth.api.getPaymentReceipt(id: _p.id);
      if (r.url.isEmpty) return;
      await SharePlus.instance.share(ShareParams(text: 'Receipt: ${r.url}'));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// The receipt as a card in the person's own Taskiem chat.
  Future<void> _receiptToChat() async {
    try {
      await _auth.api.sharePaymentReceipt(id: _p.id, body: const SharePaymentReceiptRequest(where: 'taskiem'));
      if (mounted) showTkToast(context, 'The receipt is in your Taskiem chat');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// Try again: prepared again as it was asked for, to confirm here (a new
  /// payment: its ways asked afresh, no proof of the old one kept).
  Future<void> _tryAgain() async {
    setState(() => _working = true);
    _c.fail('Not paid', null);
    try {
      final p = (await _auth.api.payAgain(id: _p.id)).payment;
      if (!mounted) return;
      _c.reset(p);
      unawaited(_c.look());
    } on Object catch (e) {
      _c.fail('Not prepared again', errorWords(e));
    } finally {
      if (mounted) setState(() => _working = false);
    }
  }

  /// Change: another account of its Smarto, the payment prepared again to
  /// it and confirmed here instead (its ways asked afresh).
  Future<void> _change() async {
    setState(() => _working = true);
    try {
      final next = await changeSmartPayment(context, _auth, _p);
      if (next == null || !mounted) return;
      _c.reset(next.payment);
      unawaited(_c.look());
      _page.onChanged?.call(next);
    } finally {
      if (mounted) setState(() => _working = false);
    }
  }

  /// Pay: the way chosen (the fingerprint, the PIN, the passkey), with
  /// the ticks changed from how it was prepared.
  Future<void> _pay() async {
    final p = await _c.pay(
      // Only a tick changed from how it was prepared goes with it.
      tellPayee: _p.mayTell == true && _tell != (_p.tellPayee ?? true) ? _tell : null,
      sendReceipt: _p.mayTell != true && _receipt != (_p.sendReceipt ?? false) ? _receipt : null,
    );
    if (p != null) _went(p);
  }

  void _went(Payment p) {
    if (!mounted) return;
    _c.took(p);
    // Sent: the page turns into what was sent (as a bank app's), with
    // the receipt to share; Done closes it with the payment.
    // One found failed (its answer had been lost) says so instead.
    if (const {'failed', 'rejected', 'reversed'}.contains(p.status)) return;
    setState(() => _sent = true);
    unawaited(_saveBeneficiary(p));
    _follow();
  }

  /// Turning the fingerprint on from the sheet, then Pay uses it.
  Future<void> _fingerprintOn() async {
    if (!await turnOnFingerprintSheet(context, _auth, crumb: 'Pay') || !mounted) return;
    await _c.fingerprintOn();
    if (mounted) showTkToast(context, 'Fingerprint on: tap Pay');
  }

  Future<void> _cancel() async {
    setState(() => _working = true);
    _c.fail('Not paid', null);
    try {
      final p = (await _auth.api.cancelPayment(id: _p.id)).payment;
      if (!mounted) return;
      _c.took(p);
      showTkToast(context, 'Cancelled: nothing was paid');
      Navigator.of(context).pop();
    } on Object catch (e) {
      _c.fail('Not paid', errorWords(e));
    } finally {
      if (mounted) setState(() => _working = false);
    }
  }

  /// One line of what to look at first, in its colour, with its mark.
  Widget _warn(String icon, Color color, String words) => Semantics(
    container: true,
    child: Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(width: 28, child: Center(child: TkIcon(icon, size: 21, stroke: 1.9, color: color))),
          const SizedBox(width: 16),
          Expanded(child: Text(words, style: tkText(size: 15, lineHeight: 1.42, color: color))),
        ],
      ),
    ),
  );

  void _done() => Navigator.of(context).pop(_p);

  /// The same payment, its OK given again: never sent twice.
  Future<void> _confirmAgain() async {
    final p = await confirmPaymentInApp(context, _auth, _p);
    if (p != null && mounted) _went(p);
  }

  /// "@adeyemi · GTB ••6789" and Change, under who it goes to.
  Widget _smartLine(PaymentSmart s, Payment p) {
    final t = TkTheme.tokens(context);
    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        Flexible(child: Text(smartPartWords(s, p.account), textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.35, color: t.muted))),
        const SizedBox(width: 4),
        TkTextButton(label: 'Change', semantics: 'Change the account for @${s.name}', onTap: _busy ? null : _change),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final p = _p;
    final prepared = p.status == 'prepared';
    final status = paymentState(p);
    final ranOut = prepared && p.ranOut == true;
    final amount = naira(p.amountKobo);
    final fee = p.feeKobo is num ? (p.feeKobo as num).toInt() : null;
    final reason = p.reason is String ? p.reason as String : '';
    final after = payBalanceAfter(p);
    final again = _c.again;
    final name = paymentName(p);
    final note = (p.note ?? '').trim();
    final bill = _bill;
    final guess = bill && p.bill!.networkGuess is String ? (p.bill!.networkGuess as String).trim() : '';
    // Just sent and taken (on its way at the bank, or done): shown as done,
    // a green tick and "Successful", never a clock (the founder, 7 December
    // 2026: a clock reads as if it did not go through). If the bank fails
    // it later, the transactions and the notification say so. A purchase
    // still waiting for its meter's token keeps its words until it comes;
    // one sent for the owner's OK is not done yet.
    final tokenToCome = bill && p.bill!.category == 'electricity' && p.bill!.meterType == 'prepaid';
    // Paying an invoice or an order from the wallet by bank, still at the
    // bank: on its way, not done; its card waits until it lands.
    final onItsWay = _sent && p.pays != null && p.route != 'wallet' && (p.status == 'sending' || p.status == 'unknown');
    final success = _sent && !onItsWay && (p.status == 'paid' || ((p.status == 'sending' || p.status == 'unknown') && !tokenToCome));
    final lines = <(String, String)>[
      ('Amount', amount),
      if (prepared) (p.route == 'wallet' ? 'How' : (_koboOf(p.feeQuoteKobo) == null ? 'Fee' : 'With the fee'), payFeeWords(p)),
      if (prepared && after != null) ('Balance after', naira(after)),
      if (!prepared && p.route == 'wallet') ('How', 'Taskiem wallet'),
      if (fee != null) ('Fee', naira(fee)),
      if (note.isNotEmpty) ('Narration', note),
      // What a payment from the wallet pays (an order, an invoice, a
      // share): said in its place of a label.
      if (p.pays != null) ('For', p.pays!.title) else if (p.purpose != 'other' || note.isEmpty) ('Label', labelWords(purposeWords(p))),
      if (!prepared) ('Status', success ? 'Successful' : onItsWay ? 'On its way' : status.words),
      if ((p.needsOk ?? '').isNotEmpty) ('Why it waits', needsOkWords(p.needsOk!)),
      if (reason.isNotEmpty) ('Why', reason),
    ];
    // An invoice paid by bank into the business's own bank account
    // (docs/spec/invoice-bank-account.md): said so under the name, and
    // how it is counted.
    final ownBank = p.pays?.ownBank == true;
    final where = ownBank ? '${[p.bankName, p.account].where((x) => x.isNotEmpty).join(' ')} · their bank account' : paymentWhere(p);
    final differs = p.accountName is String && _page.said.trim().isNotEmpty && !sameName(_page.said, p.accountName as String);
    final warnings = <Widget>[
      if (differs) _warn('b-alert', look.orangeInk, 'The ${_page.saidIn} says ${_page.said.trim()}; the bank says ${(p.accountName as String).trim()}. Check with them before you pay.'),
      if (payNameWarning(p) case final w?) _warn('b-alert', t.danger, w),
      if (p.changedAccount == true) _warn('b-warn', t.danger, 'The account changed since they were last paid. Check the new number with them by phone first.'),
      // Staff: said before they confirm, so nobody promises it went.
      if (prepared && (p.willWait ?? '').isNotEmpty) _warn('b-clock', look.orangeInk, 'When you confirm it, it waits for an owner’s OK: ${needsOkWords(p.willWait!)}.'),
      if (p.firstPayment == true) _warn('b-alert', look.orangeInk, 'First payment to this account. Check the account number and name with them before you pay.'),
      if (guess.isNotEmpty && prepared) _warn('b-alert', look.orangeInk, 'The number looks like a $guess number; this buys ${p.bill!.biller}. Check the network before you pay.'),
      if (again && prepared) _warn('b-refund', look.orangeInk, '${_c.againWords ?? 'You paid them $amount in the last day'}. Pay again only if this is a second payment.'),
      if (ownBank && prepared) _warn('b-bank', t.muted, 'A bank transfer: the invoice is marked paid and you get a receipt as soon as it goes through.'),
    ];
    final details = TkReceiptLines(lines);
    if (prepared) {
      // Confirm, as a bank app's: what is sent, large; to whom; the
      // details; what to look at first. The PIN only when Pay is tapped.
      final head = bill
          ? Semantics(
              container: true,
              label: 'You are buying ${billWhat(p)}. ${[if (name != p.payee) name, billWho(p)].join(', ')}.',
              excludeSemantics: true,
              child: TkReceiptTop(
                mark: TkMark(billIcon(p.bill!.category), duo: true, ink: look.icon, ground: look.chipOn),
                words: again ? 'You are buying again' : 'You are buying',
                amount: amount,
                children: [
                  Text(billWhatShort(p), textAlign: TextAlign.center, style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
                  const SizedBox(height: 10),
                  BillFor(payment: p, center: true),
                ],
              ),
            )
          : Semantics(
        container: true,
        label: 'You are sending $amount to $name. $where.',
        excludeSemantics: true,
        child: TkReceiptTop(
          mark: ChatAvatar(name: name, size: 68),
          words: again ? 'You are sending again' : 'You are sending',
          amount: amount,
          children: [TkReceiptWho(name: ownBank ? 'To $name' : name, where: where)],
        ),
      );
      return PopScope(
        canPop: _page.onBack == null && !_busy,
        onPopInvokedWithResult: (popped, _) {
          if (!popped && !_busy) _page.onBack?.call();
        },
        child: TkPageScreen(
          title: 'Confirm',
          backLabel: 'Back',
          onBack: _busy ? () {} : _page.onBack,
          foot: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (ranOut) TkCta(label: _busy ? 'Preparing…' : 'Prepare it again', waits: false, onTap: _busy ? null : _tryAgain)
              else TkCta(label: _busy ? 'Paying…' : (again ? 'Pay again $amount' : 'Pay $amount'), icon: _c.actionIcon, onTap: !_working && _c.ready ? _pay : null),
              if (_page.onBack == null) Center(child: TkTextButton(label: bill ? 'Cancel this purchase' : 'Cancel this payment', danger: true, onTap: _busy ? null : _cancel)),
            ],
          ),
          children: [
            head,
            // From a Smarto: the account it took, and Change (§6.3).
            if (p.smart != null && !bill) _smartLine(p.smart!, p),
            details,
            if (ranOut) _warn('b-clock', look.orangeInk, 'This payment ran out: a payment you say waits 1 hour. Nothing was sent.'),
            ...warnings,
            // How it is confirmed: why the passkey, the other ways (the
            // PIN itself on its own sheet).
            if (!ranOut) ..._c.parts(context, onTurnOnFingerprint: _working ? null : _fingerprintOn),
            // A purchase tells no one and is saved as nothing: its receipt
            // is shared once it is paid.
            // What a payment from the wallet pays is told by Taskiem
            // itself (the order counted, the share marked with its line).
            if (!bill && p.pays == null && (p.mayTell == true || _page.saveNumber != null || !_page.auth.isYou))
            TkSection(
              title: 'After paying',
              inset: 12,
              children: [
                if (p.mayTell == true)
                  TkSwitchRow(
                    label: 'Tell them in the chat',
                    hint: 'Once the bank has it: the amount, what for and the day. Never your balance or the fee.',
                    on: _tell,
                    onChanged: (v) => setState(() => _tell = v),
                  )
                // On You no bell reminds: the paid payment has its receipt to send.
                else if (!_page.auth.isYou)
                  TkSwitchRow(
                    label: 'Send them a receipt',
                    hint: 'Once it is paid, your bell reminds you to send it.',
                    on: _receipt,
                    onChanged: (v) => setState(() => _receipt = v),
                  ),
                if (_page.saveNumber != null) TkSwitchRow(label: 'Save as a beneficiary', on: _saveAs, onChanged: (v) => setState(() => _saveAs = v)),
              ],
            ),
            if (!bill && p.pays == null && _page.saveNumber != null && _saveAs)
              TkFormGroup(
                children: [
                  TkKitField(
                    label: 'Call them',
                    hint: 'Next time, pay @${_saveName.text.isEmpty ? 'them' : _saveName.text} in one tap.',
                    child: TkTextBox(controller: _saveName),
                  ),
                ],
              ),
          ],
        ),
      );
    }
    // Sent, or a payment opened: its mark, what became of it, the amount,
    // to whom; the details; the receipt to share once paid.
    final (icon, ring, ink) = switch (p.status) {
      _ when success => ('b-check', look.chipOn, look.accent),
      'paid' => ('b-check', look.chipOn, look.accent),
      'failed' || 'rejected' || 'reversed' => ('b-x', t.danger.withValues(alpha: 0.12), t.danger),
      'cancelled' => ('b-x', look.soft, look.icon),
      _ => ('b-clock', look.orange.withValues(alpha: 0.16), look.orangeInk),
    };
    final words = _sent
        ? (success ? (bill ? 'Bought' : 'Transfer successful') : onItsWay ? 'On its way' : (bill ? (p.status == 'waiting_ok' ? 'Sent for the owner’s OK' : 'Sent to ${p.bill!.biller}') : paymentSentWords(p)))
        : status.words;
    final token = bill && p.status == 'paid' ? (p.bill!.token ?? '').trim() : '';
    final top = bill
        ? Semantics(
            container: true,
            liveRegion: _sent,
            label: '$words. ${billWhat(p)}. ${[if (name != p.payee) name, billWho(p)].join(', ')}.',
            excludeSemantics: true,
            child: TkReceiptTop(
              mark: TkMark(icon, ink: ink, ground: ring),
              words: words,
              ink: ink,
              amount: amount,
              children: [
                Text(billWhatShort(p), textAlign: TextAlign.center, style: tkText(size: 16.5, weight: 500, lineHeight: 1.35, color: t.text)),
                const SizedBox(height: 10),
                BillFor(payment: p, center: true),
              ],
            ),
          )
        : Semantics(
      container: true,
      liveRegion: _sent,
      label: '$words. $amount to $name. ${paymentWhere(p)}.${note.isEmpty ? '' : ' $note.'}',
      excludeSemantics: true,
      child: TkReceiptTop(
        mark: TkMark(icon, ink: ink, ground: ring),
        words: words,
        ink: ink,
        amount: amount,
        children: [
          // The bank's capitals said as a name ("Chidi Okeke"), as Payroll's.
          Text('to ${bankNameCase(name)} · ${p.bankName}', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
          if (note.isNotEmpty) Text(note, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
        ],
      ),
    );
    final paid = p.status == 'paid';
    final failed = p.status == 'failed' || p.status == 'reversed';
    // This person's own OK did not reach it, so nothing was paid: they
    // confirm it again (the web's payment-awaits).
    final stuck = p.status == 'sending' && p.awaitsYourOk == true;
    _readAddTo(p, bill);
    // The phone's own Back is Done too: who opened it is told how it stands.
    return PopScope(
      canPop: false,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) _done();
      },
      child: TkPageScreen(
      title: _sent ? (bill && success ? 'Bought' : 'Sent') : (bill ? 'Purchase' : 'Payment'),
      backLabel: 'Done',
      onBack: _done,
      foot: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (paid)
            TkCta(label: 'Share receipt', icon: 'b-share', onTap: _sendReceipt)
          else if (failed)
            TkCta(label: _busy ? 'Checking with the bank…' : 'Try again', onTap: _busy ? null : _tryAgain)
          else if (stuck)
            TkCta(label: 'Confirm it again', onTap: _busy ? null : _confirmAgain)
          else
            TkCta(label: 'Done', onTap: _done),
          if (paid || failed || stuck)
            Wrap(
              alignment: WrapAlignment.spaceEvenly,
              children: [
                if (paid) TkTextButton(label: 'Put it in the chat', onTap: _receiptToChat),
                TkTextButton(label: 'Done', onTap: _done),
              ],
            ),
        ],
      ),
      children: [
        top,
        // A prepaid meter's token, to type into the meter: first.
        if (token.isNotEmpty) ...[const TkOpenLine(dashed: true), BillToken(token: token)],
        // The receipt carries the token (bills-airtime.md, settled 5
        // December 2026): said before it is shared.
        if (token.isNotEmpty && paid)
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 4),
            child: Text(
              'The receipt shows the token: anyone holding it can load it on meter ${p.account}.',
              style: tkText(size: 14, lineHeight: 1.42, color: t.muted),
            ),
          ),
        details,
        if (stuck) _warn('b-alert', look.orangeInk, 'Nothing was paid yet: your OK did not reach this payment. Confirm it again.'),
        // Gone to a new account whose bank's name is a saved person's:
        // "Add this account to @adeyemi?" (Smartos phase 4).
        if (_addTo != null && _addTo!.payment == p.id && p.status == 'paid') AddToSavedNote(key: ValueKey('add-to ${p.id}'), auth: _auth, offer: _addTo!, onGone: () => setState(() => _addTo = null)),
        ..._c.parts(context),
      ],
    ),
    );
  }
}
