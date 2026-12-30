// Money > Payouts (docs/spec/reconciliation-plan.md, R1): what each
// payment company says it paid to the business's bank, what it still holds,
// and "I didn't get this" on one payout, with the words to send the
// company. The company's word is the answer: no bank statement is asked
// for. The web shows the same (web/src/pages/MoneyPayouts.tsx,
// web/src/lib/payouts.ts).
import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkListRow, TkRoute, TkSection;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkInWords, TkMark, TkOpen, TkReceiptLines, TkReceiptTop, TkWordsLine;
import '../kit/open_money.dart' show TkMoneyTop, TkQuiet, TkWrong;
import '../kit/open_settings.dart' show TkMiddleWords, TkNotLoaded;
import '../kit/open_voice.dart' show TkToldWords;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'groups.dart' show askSure;
import 'money_sheets.dart' show dateLabel;
import 'terminals_page.dart' show TerminalDayPage, terminalDayRow, terminalDaysPath, terminalTitle, unreadTerminalsLine;
import 'transactions_page.dart' show MoneyTransactionPage;
import 'words.dart' show naira, whenWords;

const payoutsPath = '/v1/money/settlements';

int _int(Object? v) => v is num ? v.round() : 0;
String _str(Object? v) => v is String ? v : '';
List<Map<String, dynamic>> _maps(Object? v) => [for (final x in (v as List?) ?? const []) (x as Map).cast<String, dynamic>()];

void _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// The day a time falls on in Lagos: "24 Oct 2026".
String payoutDay(Object? at) {
  final d = DateTime.tryParse(_str(at));
  return d == null ? '' : dateLabel(d.toUtc().add(const Duration(hours: 1)).toIso8601String());
}

/// A payout's amount: naira, or the figure with its currency.
String payoutAmount(int kobo, Object? currency) {
  final c = _str(currency);
  return c.isEmpty || c == 'NGN' ? naira(kobo) : '$c ${naira(kobo).replaceFirst('₦', '')}';
}

/// Where it goes: "your bank", or "your Flutterwave balance".
String payoutTo(Map<String, dynamic> p) => p['destination'] == 'balance' ? 'your ${_str(p['name'])} balance' : 'your bank';

enum PayoutTone { plain, warn, danger }

/// How a payout stands, in a word or two.
({String label, PayoutTone tone}) payoutState(Map<String, dynamic> p) {
  if (p['missing_at'] != null) return (label: 'You didn’t get it', tone: PayoutTone.danger);
  if (p['status'] == 'failed') return p['sent_again'] == true ? (label: 'Sent again', tone: PayoutTone.plain) : (label: 'Failed', tone: PayoutTone.danger);
  if (p['status'] == 'paid') return (label: 'Paid', tone: PayoutTone.plain);
  if (p['late'] == true) return (label: 'Late', tone: PayoutTone.warn);
  if (p['status'] == 'pending') return (label: 'On its way', tone: PayoutTone.plain);
  return (label: 'Not known yet', tone: PayoutTone.plain);
}

String _payments(int n) => n == 1 ? '1 payment' : '$n payments';

/// A payout's line in the list: its day, the payments in it, and where it
/// went when that is not the bank.
String payoutLine(Map<String, dynamic> p) => [
  payoutDay(p['settled_at']),
  if (_int(p['payments']) > 0) _payments(_int(p['payments'])),
  if (p['destination'] == 'balance') 'to ${payoutTo(p)}',
].where((w) => w.isNotEmpty).join(' · ');

/// What a payout says at the top of its page.
String payoutHead(Map<String, dynamic> p) {
  final name = _str(p['name']), day = payoutDay(p['settled_at']);
  if (p['missing_at'] != null) return '$name says it paid this on $day. You said it did not arrive.';
  if (p['status'] == 'paid') return '$name paid this to ${payoutTo(p)} on $day.';
  if (p['status'] == 'failed') return '$name says this payout failed on $day.${p['sent_again'] == true ? ' It has sent the money again in a later payout.' : ''}';
  if (p['late'] == true) return 'Due on $day, and $name does not say it has paid it.';
  if (p['status'] == 'pending') return '$name is to pay this to ${payoutTo(p)} on $day.';
  return '$name lists this for $day, without saying if it is paid.';
}

/// Someone may say it did not arrive: the company says it paid it to the
/// bank (its own balance is for it to show).
bool canBeMissing(Map<String, dynamic> p) => p['status'] == 'paid' && p['destination'] != 'balance' && p['missing_at'] == null && _int(p['net_kobo']) > 0;

/// Something to take to the company.
bool payoutToAsk(Map<String, dynamic> p) => p['missing_at'] != null || (p['status'] == 'failed' && p['sent_again'] != true) || p['late'] == true;

/// What a company still holds: "4 payments since 22 Dec" (days old, so no
/// year is said).
String heldLine(Map<String, dynamic> h) => '${_payments(_int(h['payments']))} since ${payoutDay(h['since']).replaceFirst(RegExp(r' \d{4}$'), '')}';

/// The payments the log never heard of, when there are any.
String unheardLine(Map<String, dynamic> p) {
  final n = _int(p['unheard']);
  return n == 0 ? '' : (n == 1 ? '1 payment in it is not in your records.' : '$n payments in it are not in your records.');
}

/// Why the sales in a payout are not all here, when they are not.
String listedLine(Map<String, dynamic> p) => switch (p['listed']) {
  'partly' => 'This payout has more sales than Taskiem can read at once, so some are not listed here.',
  'no' => '${_str(p['name'])} has not given the sales in this payout. Taskiem keeps asking.',
  _ => '',
};

/// Since when nothing is heard of a company that is not connected now;
/// [unseen] is what does not show because of it.
String goneLine(Map<String, dynamic> s, String unseen) {
  if (s['connected'] != false) return '';
  final day = payoutDay(s['last_ok_at']);
  return '$unseen${day.isEmpty ? '' : ' Taskiem last heard from it on $day.'} Connect it again on the web, under Connections.';
}

/// What payouts not listed whole mean for what is still held.
String unlistedLine(Map<String, dynamic> s) {
  final n = _int(s['unlisted']);
  if (n == 0) return '';
  return 'Taskiem does not have every sale in ${n == 1 ? 'one' : '$n'} of ${_str(s['name'])}’s payouts. A sale that may be in ${n == 1 ? 'it' : 'them'} is not counted as not paid out.';
}

Color? _ink(BuildContext context, PayoutTone tone) => switch (tone) {
  PayoutTone.danger => TkLook.of(context).redInk,
  PayoutTone.warn => TkLook.of(context).orangeInk,
  PayoutTone.plain => null,
};

/// A payout as a row: who paid, when, how much and how it stands.
Widget payoutRow(BuildContext context, Map<String, dynamic> p, {required VoidCallback onTap}) {
  final st = payoutState(p);
  final ngn = _str(p['currency']).isEmpty || p['currency'] == 'NGN';
  return TkListRow(
    key: ValueKey('payout ${p['id']}'),
    title: _str(p['name']),
    sub: payoutLine(p),
    subLines: 4,
    icon: 'b-bank',
    square: TkLook.of(context).teal,
    amountKobo: ngn ? _int(p['net_kobo']) : null,
    amount: ngn ? null : payoutAmount(_int(p['net_kobo']), p['currency']),
    amountSub: st.label,
    amountSubColor: _ink(context, st.tone),
    chevron: false,
    onTap: onTap,
  );
}

/// What a company holds as a row.
Widget heldRow(BuildContext context, Map<String, dynamic> h, {String? title, VoidCallback? onTap}) => TkListRow(
  key: ValueKey('held ${h['channel']}'),
  title: title ?? _str(h['name']),
  sub: heldLine(h),
  subLines: 4,
  icon: 'b-clock',
  square: TkLook.of(context).teal,
  amountKobo: _int(h['kobo']),
  amountSub: 'before charges',
  chevron: false,
  onTap: onTap,
);

/// Money's part: the last payout, what is still held, and the terminals'
/// last day; nothing until there is one of them.
class PaidOutSection extends StatelessWidget {
  const PaidOutSection({super.key, required this.payouts, this.day, required this.onOpen, required this.onAll});
  final Map<String, dynamic>? payouts;

  /// The terminals' newest day ([terminalDaysPath]).
  final Map<String, dynamic>? day;
  final void Function(String id) onOpen;
  final VoidCallback onAll;

  @override
  Widget build(BuildContext context) {
    final list = _maps(payouts?['settlements']), held = _maps(payouts?['held']);
    if (list.isEmpty && held.isEmpty && day == null) return const SizedBox.shrink();
    return TkSection(
      title: 'Paid to your bank',
      inset: 56,
      seeAllLabel: 'All payouts',
      onSeeAll: onAll,
      children: [
        if (list.isNotEmpty) payoutRow(context, list.first, onTap: () => onOpen(_str(list.first['id']))),
        for (final h in held) heldRow(context, h, title: '${_str(h['name'])} still holds', onTap: onAll),
        if (day case final Map<String, dynamic> d) terminalDayRow(context, d, title: '${_str(d['name'])} terminals', onTap: onAll),
      ],
    );
  }
}

/// A receipt's top for money a company says it paid: its mark, how it
/// stands, how much, and what the company says.
class PaidTop extends StatelessWidget {
  const PaidTop({super.key, required this.state, required this.amount, required this.head, this.done = true});
  final ({String label, PayoutTone tone}) state;
  final String amount, head;

  /// Paid, said in the accent under a tick; false: on its way, or not
  /// known, quiet under a clock.
  final bool done;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final ink = _ink(context, state.tone) ?? (done ? look.accent : null);
    return TkReceiptTop(
      mark: TkMark(
        state.tone == PayoutTone.danger ? 'b-alert' : (done ? 'b-check' : 'b-clock'),
        ink: ink ?? look.icon,
        ground: state.tone == PayoutTone.plain ? look.chipOn : ink!.withValues(alpha: 0.13),
      ),
      words: state.label,
      ink: ink,
      amount: amount,
      children: [
        ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 330),
          child: Text(head, textAlign: TextAlign.center, style: tkText(size: 15.5, lineHeight: 1.45, color: t.muted)),
        ),
      ],
    );
  }
}

/// The words to send a company about money that did not come: what to say,
/// a button that copies it, and It has arrived once it does.
class AskCompany extends StatelessWidget {
  const AskCompany({super.key, required this.name, required this.words, required this.onCopy, this.arrives = false, this.onArrived});
  final String name, words;
  final VoidCallback onCopy;

  /// It was said not to have come, and this person may take that back;
  /// [onArrived] null while busy.
  final bool arrives;
  final VoidCallback? onArrived;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      TkSection(title: 'Ask $name', children: const []),
      const SizedBox(height: 8),
      Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: TkToldWords(words)),
      const SizedBox(height: 18),
      Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: TkCta(label: 'Copy message', onTap: onCopy)),
      if (arrives) TkMiddleWords('It has arrived', onTap: onArrived),
    ],
  );
}

class PayoutsPage extends StatefulWidget {
  const PayoutsPage({super.key, required this.auth, this.now});
  final Auth auth;
  final DateTime Function()? now;

  @override
  State<PayoutsPage> createState() => _PayoutsPageState();
}

class _PayoutsPageState extends State<PayoutsPage> {
  Map<String, dynamic>? _all;
  List<Map<String, dynamic>> _list = const [];
  bool _more = false;
  bool _busy = false;
  String? _error;
  String? _daysError;

  /// The days on terminals that pay straight into the business's account.
  List<Map<String, dynamic>> _days = const [];
  List<Map<String, dynamic>> _terminals = const [];
  String _next = '';
  bool _daysIn = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// The payouts and the terminals' days are read apart: one that fails
  /// leaves the other shown.
  Future<void> _load() => Future.wait([_loadPayouts(), _loadDays()]);

  Future<void> _loadPayouts() async {
    try {
      final r = (await widget.auth.transport.send('GET', payoutsPath) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_all = r, _list = _maps(r['settlements']), _more = r['more'] == true, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _loadDays() async {
    try {
      final d = (await widget.auth.transport.send('GET', terminalDaysPath) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_days = _maps(d['days']), _terminals = _maps(d['sources']), _next = _str(d['next']), _daysIn = true, _daysError = null));
    } on Object catch (e) {
      if (mounted) setState(() => (_daysIn = true, _daysError = errorWords(e)));
    }
  }

  Future<void> _older() async {
    setState(() => _busy = true);
    try {
      final r = (await widget.auth.transport.send('GET', payoutsPath, query: {'before': _str(_list.last['id'])}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_list = [..._list, ..._maps(r['settlements'])], _more = r['more'] == true));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _olderDays() async {
    setState(() => _busy = true);
    try {
      final r = (await widget.auth.transport.send('GET', terminalDaysPath, query: {'before': _next}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_days = [..._days, ..._maps(r['days'])], _next = _str(r['next'])));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _openDay(Map<String, dynamic> d) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TerminalDayPage(auth: widget.auth, day: _str(d['day']), channel: _str(d['channel']), now: widget.now)));
    if (mounted) await _load();
  }

  Future<void> _open(String id) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => PayoutPage(auth: widget.auth, id: id, now: widget.now)));
    if (mounted) await _load(); // said missing, or that it came
  }

  /// Everything still held, on the green: whose it is said under it when
  /// one company holds it all.
  Widget _top(List<Map<String, dynamic>> held) => TkMoneyTop(
    label: 'Not paid out yet',
    end: 'before charges',
    kobo: held.fold<int>(0, (n, h) => n + _int(h['kobo'])),
    sub: held.length == 1 ? '${_str(held.single['name'])} still holds this · ${heldLine(held.single)}' : 'Held for you by ${held.length} companies',
  );

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final a = _all;
    final held = _maps(a?['held']), sources = _maps(a?['sources']);
    final read = [for (final s in [...sources, ..._terminals]) ?DateTime.tryParse(_str(s['last_ok_at']))]..sort();
    Widget note(String title, String sub) => TkCallout(leading: TkSquare('b-alert', color: look.orange), title: title, sub: sub, subLines: 6, color: look.orange);
    Widget older(String words, VoidCallback onTap) => Padding(
      padding: const EdgeInsets.only(left: 44, top: 4),
      child: Align(alignment: Alignment.centerLeft, child: TkInWords(label: _busy ? 'Loading…' : words, size: 16, room: const EdgeInsets.fromLTRB(0, 9, 14, 9), onTap: _busy ? null : onTap)),
    );
    // Room between two notes, less than between a page's parts.
    final notes = [
      for (final s in [...sources, ..._terminals].where((s) => s['failing'] == true)) note('${_str(s['name'])} has not answered lately', 'What is here may be old. Check its connection on the web, under Connections.'),
      for (final (list, what) in [(sources, 'What it still holds and any newer payouts are not shown.'), (_terminals, 'New sales on its terminals do not show here.')])
        for (final s in list.where((s) => s['connected'] == false)) note('${_str(s['name'])} is not connected now', goneLine(s, what)),
      if (_days.isNotEmpty)
        for (final s in _terminals.where((s) => unreadTerminalsLine(s).isNotEmpty)) note('Some sales may be missing', unreadTerminalsLine(s)),
    ];
    final wrong = _error ?? _daysError;
    final bare = _list.isEmpty && _days.isEmpty && held.isEmpty;
    return TkPageScreen(
      title: 'Paid to your bank',
      backLabel: 'Back to Money',
      description: 'What each payment company says it paid to your bank account, and what it still holds for you. You do not need a bank statement. If a payout did not arrive, open it and say so.',
      onRefresh: _load,
      hero: held.isEmpty ? null : Builder(builder: (_) => _top(held)),
      children: [
        if (wrong != null)
          bare && _error != null ? TkNotLoaded('Your payouts could not be read', key: const ValueKey('payouts-error'), why: wrong, onTry: _load) : TkWrong(key: const ValueKey('payouts-error'), wrong),
        if (a == null && _error == null) const TkLoading(rows: 4, label: 'Loading the payouts…'),
        if (notes.isNotEmpty) Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [for (final (i, n) in notes.indexed) ...[if (i > 0) const SizedBox(height: 14), n]]),
        // One company: all of it is said on the green.
        if (held.length > 1) TkSection(title: 'Not paid out yet', inset: 56, children: [for (final h in held) heldRow(context, h)]),
        if (_list.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(title: 'Payouts', inset: 56, children: [for (final p in _list) payoutRow(context, p, onTap: () => _open(_str(p['id'])))]),
              if (_more) older('Show older', _older),
              for (final s in sources.where((s) => unlistedLine(s).isNotEmpty)) Padding(padding: const EdgeInsets.only(top: 12), child: TkQuiet(unlistedLine(s))),
            ],
          )
        else
          for (final s in sources.where((s) => unlistedLine(s).isNotEmpty)) TkQuiet(unlistedLine(s)),
        if (_days.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(title: terminalTitle(_days), inset: 56, children: [for (final d in _days) terminalDayRow(context, d, onTap: () => _openDay(d))]),
              if (_next.isNotEmpty) older('Show older days', _olderDays),
              const SizedBox(height: 12),
              const TkQuiet('Sales on these terminals do not wait for a payout: each one goes straight into your account with the company.'),
            ],
          ),
        if (a != null && _daysIn && _list.isEmpty && !(_days.isNotEmpty && sources.isEmpty) && !(bare && _error != null))
          sources.isEmpty
              ? const TkEmpty(mark: 'b-bank', ring: true, title: 'No payouts to show', line: 'Connect Paystack, Flutterwave, Moniepoint or OPay on the web, and what each one paid you shows here.')
              : const TkEmpty(mark: 'b-bank', ring: true, title: 'No payouts yet', line: 'Each one shows here when it is made.'),
        if (read.isNotEmpty) TkQuiet('Last checked: ${whenWords(read.last, (widget.now ?? DateTime.now)())}'),
      ],
    );
  }
}

class PayoutPage extends StatefulWidget {
  const PayoutPage({super.key, required this.auth, required this.id, this.now, this.backLabel = 'Back to Paid to your bank'});
  final Auth auth;
  final String id;
  final DateTime Function()? now;
  final String backLabel;

  @override
  State<PayoutPage> createState() => _PayoutPageState();
}

class _PayoutPageState extends State<PayoutPage> {
  Map<String, dynamic>? _a;
  String? _error;
  bool _busy = false;

  String get _path => '$payoutsPath/${widget.id}';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', _path) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_a = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _say(bool missing) async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '$_path/missing', body: {'missing': missing});
      if (mounted) showTkToast(context, missing ? 'Kept. Send the message to get an answer.' : 'Taken back');
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _missing(Map<String, dynamic> p) async {
    final yes = await askSure(
      context,
      title: 'Didn’t get this payout?',
      body: 'Check your bank for ${payoutAmount(_int(p['net_kobo']), p['currency'])} around ${payoutDay(p['settled_at'])} first. If it is not there, Taskiem keeps it under Leaks until it arrives, and gives you a message to send ${_str(p['name'])}.',
      ok: 'It did not arrive',
      icon: 'b-bank',
    );
    if (yes && mounted) await _say(true);
  }

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: _str(_a?['ask'])));
    if (mounted) showTkToast(context, 'Message copied');
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final p = (_a?['settlement'] as Map?)?.cast<String, dynamic>();
    final pays = _maps(_a?['payments']);
    final manage = widget.auth.can('invoice.manage');
    String amount(int kobo) => payoutAmount(kobo, p?['currency']);
    return TkPageScreen(
      title: p == null ? 'Payout' : 'Payout from ${_str(p['name'])}',
      backLabel: widget.backLabel,
      onRefresh: _load,
      children: [
        if (_error != null) p == null ? TkNotLoaded('This payout could not be read', why: _error!, onTry: _load) : TkWrong(_error!),
        if (p == null && _error == null) const TkLoading(rows: 4, label: 'Loading the payout…'),
        if (p != null) ...[
          PaidTop(state: payoutState(p), amount: amount(_int(p['net_kobo'])), head: payoutHead(p), done: p['status'] == 'paid'),
          if (payoutToAsk(p))
            AskCompany(
              name: _str(p['name']),
              words: _str(_a?['ask']),
              onCopy: _copy,
              arrives: p['missing_at'] != null && manage,
              onArrived: _busy ? null : () => _say(false),
            ),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkReceiptLines([
                if (p['gross_kobo'] != null) ('Customers paid', amount(_int(p['gross_kobo']))),
                if (p['fee_kobo'] != null) ('${_str(p['name'])}’s charges', '− ${amount(_int(p['fee_kobo']))}'),
                if (_int(p['taken_kobo']) > 0) ('Refunds and others', '− ${amount(_int(p['taken_kobo']))}'),
                ('Payout number', _str(p['payout_id'])),
              ]),
              if (manage && canBeMissing(p)) TkWordsLine(TkInWords(label: 'I didn’t get this', size: 16, room: const EdgeInsets.fromLTRB(0, 8, 14, 8), onTap: _busy ? null : () => _missing(p)), top: 8, bottom: 0),
            ],
          ),
          TkSection(
            title: 'Sales in it',
            inset: 56,
            empty: listedLine(p).isNotEmpty ? listedLine(p) : '${_str(p['name'])} has not listed the sales in this payout.',
            children: [
              for (final x in pays)
                TkListRow(
                  key: ValueKey('sale ${x['reference']}'),
                  title: payoutDay(x['occurred_at']).isEmpty ? 'Payment' : payoutDay(x['occurred_at']),
                  sub: _str(x['reference']),
                  subLines: 4,
                  icon: 'b-card',
                  square: look.teal,
                  amount: amount(_int(x['amount_kobo'])),
                  chevron: false,
                  onTap: _str(x['entry_id']).isEmpty ? null : () => _push(context, MoneyTransactionPage(auth: widget.auth, id: _str(x['entry_id']), now: widget.now)),
                ),
            ],
          ),
          if (unheardLine(p).isNotEmpty || _int(p['payments']) > pays.length || pays.isNotEmpty && listedLine(p).isNotEmpty)
            TkQuiet(
              [if (pays.isNotEmpty) listedLine(p), unheardLine(p), if (_int(p['payments']) > pays.length) 'The newest ${pays.length} of ${_int(p['payments'])} are shown.'].where((w) => w.isNotEmpty).join(' '),
            ),
        ],
      ],
    );
  }
}
