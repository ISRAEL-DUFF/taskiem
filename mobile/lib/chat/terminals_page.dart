// Sales on POS terminals paid straight into the business's account with the
// terminal's company (OPay, Moniepoint; docs/spec/reconciliation-plan.md,
// R2): the days, on Money > Paid to your bank; one day; and one sale, with
// "I didn't get this" and the words to send. The web shows the same
// (web/src/pages/MoneyTerminals.tsx, web/src/lib/terminals.ts).
import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart' show TkListRow, TkRoute, TkSection;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart' show TkOpen, TkReceiptLines;
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWrong;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart' show TkPageScreen;
import '../theme/look.dart';
import 'groups.dart' show askSure;
import 'money_sheets.dart' show dateLabel;
import 'payouts_page.dart' show AskCompany, PaidTop, PayoutTone, payoutDay;
import 'transactions_page.dart' show MoneyTransactionPage;
import 'words.dart' show naira;

const terminalDaysPath = '/v1/money/terminal-days';
const terminalSalesPath = '/v1/money/terminal-sales';

int _int(Object? v) => v is num ? v.round() : 0;
String _str(Object? v) => v is String ? v : '';
List<Map<String, dynamic>> _maps(Object? v) => [for (final x in (v as List?) ?? const []) (x as Map).cast<String, dynamic>()];
String _many(int n, String one) => '$n $one${n == 1 ? '' : 's'}';

/// "OPay terminals", "Moniepoint and OPay terminals".
String terminalTitle(List<Map<String, dynamic>> days) {
  final names = {for (final d in days) _str(d['name'])}.toList()..sort();
  if (names.isEmpty) return 'Terminals';
  return '${names.length < 2 ? names.first : '${names.take(names.length - 1).join(', ')} and ${names.last}'} terminals';
}

/// The terminals a company did not give all the sales of, when there are
/// any and it answers for others.
String unreadTerminalsLine(Map<String, dynamic> s) {
  final names = [for (final n in (s['terminals'] as List?) ?? const []) _str(n)];
  if (names.isEmpty || s['failing'] == true) return '';
  final all = names.length == 1 ? names.first : '${names.take(names.length - 1).join(', ')} and ${names.last}';
  return '${_str(s['name'])} did not give Taskiem all the sales of $all lately, so one it did not tell us of may be missing here.';
}

int _done(Map<String, dynamic> d) => _int(d['sales']) + _int(d['withdrawals']);

/// "23 Dec 2026 · 14 sales · 2 cash withdrawals".
String terminalDayLine(Map<String, dynamic> d) => [
  dateLabel(_str(d['day'])),
  if (_int(d['sales']) > 0) _many(_int(d['sales']), 'sale'),
  if (_int(d['withdrawals']) > 0) _many(_int(d['withdrawals']), 'cash withdrawal'),
  if (_done(d) == 0) '${_int(d['pending'])} not finished',
].join(' · ');

/// How a day stands, in a word or two.
({String label, PayoutTone tone}) terminalDayState(Map<String, dynamic> d) {
  if (_int(d['missing']) > 0) return (label: '${_int(d['missing'])} you didn’t get', tone: PayoutTone.danger);
  if (_done(d) == 0) return (label: 'Not finished', tone: PayoutTone.plain);
  if (_int(d['untold']) > 0) return (label: 'Before charges', tone: PayoutTone.plain);
  return (label: 'Paid in', tone: PayoutTone.plain);
}

/// What a day says at the top of its page.
String terminalDayHead(Map<String, dynamic> d) {
  final name = _str(d['name']), n = _done(d), untold = _int(d['untold']);
  if (n == 0) return '$name does not say any of these is finished yet.';
  if (untold == n) return '$name pays each sale straight into your $name account. It does not tell Taskiem its charges or when each one lands, so check this against your $name app.';
  final said = '$name says it paid these into your $name account.';
  return untold > 0 ? '$said It did not say its charge on $untold of them, so a little less may have reached you.' : said;
}

/// What is not in the figures.
String terminalPendingLine(Map<String, dynamic> d) => switch (_int(d['pending'])) {
  0 => '',
  1 => '1 is not finished yet, and is not counted here.',
  final n => '$n are not finished yet, and are not counted here.',
};

/// How the customer paid; empty when it is not known.
String saleMethod(Map<String, dynamic> s) => switch (s['method']) {
  'card' => 'Card',
  'transfer' => 'Transfer',
  'wallet' => 'Wallet',
  'ussd' => 'USSD',
  'qr' => 'QR code',
  _ => '',
};

DateTime? _lagos(Object? at) => DateTime.tryParse(_str(at))?.toUtc().add(const Duration(hours: 1));

/// The time in Lagos: "14:10".
String saleTime(Object? at) => _lagos(at)?.toIso8601String().substring(11, 16) ?? '';

String saleTitle(Map<String, dynamic> s) {
  if (s['kind'] == 'pos_withdrawal') return 'Cash withdrawal';
  return saleMethod(s).isEmpty ? 'Sale' : saleMethod(s);
}

/// The terminal, as the business calls it.
String saleTerminal(Map<String, dynamic> s) {
  if (_str(s['terminal_name']).isNotEmpty) return _str(s['terminal_name']);
  return _str(s['terminal']).isEmpty ? '' : 'Terminal ${s['terminal']}';
}

/// Its line in a day: "14:10 · Counter 1 · PAY-1".
String saleLine(Map<String, dynamic> s) => [saleTime(s['occurred_at']), saleTerminal(s), _str(s['reference'])].where((w) => w.isNotEmpty).join(' · ');

({String label, PayoutTone tone}) saleState(Map<String, dynamic> s) {
  if (s['missing_at'] != null) return (label: 'You didn’t get it', tone: PayoutTone.danger);
  if (s['status'] == 'pending') return (label: 'Not finished', tone: PayoutTone.warn);
  return (label: s['reached_kobo'] == null ? 'Approved' : 'Paid in', tone: PayoutTone.plain);
}

/// What a sale says at the top of its page.
String saleHead(Map<String, dynamic> s) {
  final name = _str(s['name']), day = payoutDay(s['occurred_at']);
  if (s['missing_at'] != null) return '$name says this went through on $day. You said it did not reach your $name account.';
  if (s['status'] == 'pending') return '$name does not say this is finished. It was started on $day.';
  if (s['reached_kobo'] == null) return '$name approved this on $day. It pays each sale straight into your $name account.';
  return '$name says ${naira(_int(s['reached_kobo']))} of this reached your $name account on $day.';
}

/// Someone may say it did not arrive: the company says it went through.
bool saleCanBeMissing(Map<String, dynamic> s) => s['status'] == 'settled' && s['missing_at'] == null;

/// Something to take to the company.
bool saleToAsk(Map<String, dynamic> s) => s['missing_at'] != null || s['status'] == 'pending';

Color? _ink(BuildContext context, PayoutTone tone) => switch (tone) {
  PayoutTone.danger => TkLook.of(context).redInk,
  PayoutTone.warn => TkLook.of(context).orangeInk,
  PayoutTone.plain => null,
};

/// A day as a row: whose terminals, how many sales, and what reached the
/// account.
Widget terminalDayRow(BuildContext context, Map<String, dynamic> d, {String? title, required VoidCallback onTap}) {
  final st = terminalDayState(d);
  return TkListRow(
    key: ValueKey('day ${d['day']} ${d['channel']}'),
    title: title ?? _str(d['name']),
    sub: terminalDayLine(d),
    subLines: 4,
    icon: 'b-card',
    square: TkLook.of(context).teal,
    amountKobo: _int(d['reached_kobo']),
    amountSub: st.label,
    amountSubColor: _ink(context, st.tone),
    chevron: false,
    onTap: onTap,
  );
}

/// One day's sales on a company's terminals.
class TerminalDayPage extends StatefulWidget {
  const TerminalDayPage({super.key, required this.auth, required this.day, required this.channel, this.now, this.backLabel = 'Back to Paid to your bank'});
  final Auth auth;
  final String day;
  final String channel;
  final DateTime Function()? now;
  final String backLabel;

  @override
  State<TerminalDayPage> createState() => _TerminalDayPageState();
}

class _TerminalDayPageState extends State<TerminalDayPage> {
  Map<String, dynamic>? _a;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', '$terminalDaysPath/${widget.day}', query: {'channel': widget.channel}) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_a = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(String entry) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => TerminalSalePage(auth: widget.auth, entry: entry, now: widget.now)));
    if (mounted) await _load(); // said missing, or that it came
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final d = (_a?['day'] as Map?)?.cast<String, dynamic>();
    final sales = _maps(_a?['sales']);
    final name = _str(d?['name']);
    final n = d == null ? 0 : _done(d) + _int(d['pending']);
    return TkPageScreen(
      title: d == null ? 'Terminal sales' : '$name, ${dateLabel(widget.day)}',
      backLabel: widget.backLabel,
      onRefresh: _load,
      children: [
        if (_error != null) d == null ? TkNotLoaded('These sales could not be read', why: _error!, onTry: _load) : TkWrong(_error!),
        if (d == null && _error == null) const TkLoading(rows: 4, label: 'Loading the day…'),
        if (d != null) ...[
          PaidTop(state: terminalDayState(d), amount: naira(_int(d['reached_kobo'])), head: terminalDayHead(d), done: _done(d) > 0),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkReceiptLines([
                ('Sales (${_int(d['sales'])})', naira(_int(d['sales_kobo']))),
                if (_int(d['withdrawals']) > 0) ('Cash you gave out (${_int(d['withdrawals'])})', naira(_int(d['withdrawn_kobo']))),
                if (_int(d['fee_kobo']) > 0 || _int(d['untold']) == 0) ('$name’s charges', '− ${naira(_int(d['fee_kobo']))}'),
                if (_int(d['taken_kobo']) > 0) ('Also taken off', '− ${naira(_int(d['taken_kobo']))}'),
              ]),
              if (terminalPendingLine(d).isNotEmpty) Padding(padding: const EdgeInsets.only(top: 14), child: TkQuiet(terminalPendingLine(d))),
            ],
          ),
          TkSection(
            title: 'Sales',
            inset: 56,
            children: [
              for (final s in sales)
                TkListRow(
                  key: ValueKey('sale ${s['entry_id']}'),
                  title: saleTitle(s),
                  sub: saleLine(s),
                  subLines: 4,
                  icon: s['kind'] == 'pos_withdrawal' ? 'b-cash' : 'b-card',
                  square: look.teal,
                  amountKobo: _int(s['amount_kobo']),
                  amountSub: saleState(s).tone == PayoutTone.plain ? null : saleState(s).label,
                  amountSubColor: _ink(context, saleState(s).tone),
                  chevron: false,
                  onTap: () => _open(_str(s['entry_id'])),
                ),
            ],
          ),
          TkQuiet(['If one did not reach your $name account, open it and say so.', if (n > sales.length) 'The newest ${sales.length} of $n are shown.'].join(' ')),
        ],
      ],
    );
  }
}

/// One sale on a terminal.
class TerminalSalePage extends StatefulWidget {
  const TerminalSalePage({super.key, required this.auth, required this.entry, this.now, this.backLabel = 'Back to the day'});
  final Auth auth;
  final String entry;
  final DateTime Function()? now;
  final String backLabel;

  @override
  State<TerminalSalePage> createState() => _TerminalSalePageState();
}

class _TerminalSalePageState extends State<TerminalSalePage> {
  Map<String, dynamic>? _s;
  String? _error;
  bool _busy = false;

  String get _path => '$terminalSalesPath/${widget.entry}';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', _path) as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_s = r, _error = null));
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

  Future<void> _missing(Map<String, dynamic> s) async {
    final name = _str(s['name']);
    final yes = await askSure(
      context,
      title: 'Didn’t get this sale?',
      body: 'Look for ${naira(_int(s['reached_kobo'] ?? s['amount_kobo']))} in your $name app around ${saleTime(s['occurred_at'])} on ${payoutDay(s['occurred_at'])} first. If it is not there, Taskiem keeps it under Leaks until it arrives, and gives you a message to send $name.',
      ok: 'It did not arrive',
      icon: 'b-card',
    );
    if (yes && mounted) await _say(true);
  }

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: _str(_s?['ask'])));
    if (mounted) showTkToast(context, 'Message copied');
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final s = _s;
    final name = _str(s?['name']);
    final manage = widget.auth.can('invoice.manage');
    return TkPageScreen(
      title: s?['kind'] == 'pos_withdrawal' ? 'Cash withdrawal' : 'Sale on a terminal',
      backLabel: widget.backLabel,
      onRefresh: _load,
      children: [
        if (_error != null) s == null ? TkNotLoaded('This sale could not be read', why: _error!, onTry: _load) : TkWrong(_error!),
        if (s == null && _error == null) const TkLoading(rows: 4, label: 'Loading the sale…'),
        if (s != null) ...[
          PaidTop(state: saleState(s), amount: naira(_int(s['amount_kobo'])), head: saleHead(s), done: s['status'] != 'pending'),
          if (saleToAsk(s))
            AskCompany(
              name: name,
              words: _str(s['ask']),
              onCopy: _copy,
              arrives: s['missing_at'] != null && manage,
              onArrived: _busy ? null : () => _say(false),
            ),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkReceiptLines([
                if (s['fee_kobo'] != null) ('$name’s charge', '− ${naira(_int(s['fee_kobo']))}'),
                if (saleMethod(s).isNotEmpty) ('Paid by', saleMethod(s)),
                if (saleTerminal(s).isNotEmpty) ('Terminal', _str(s['terminal_name']).isNotEmpty && _str(s['terminal']).isNotEmpty ? '${s['terminal_name']} (${s['terminal']})' : _str(s['terminal'])),
                ('When', '${payoutDay(s['occurred_at'])}, ${saleTime(s['occurred_at'])}'),
                ('Reference', _str(s['reference'])),
              ]),
              const SizedBox(height: 8),
              TkSection(
                inset: 56,
                children: [
                  TkListRow(
                    title: 'See the transaction',
                    icon: 'b-receipt',
                    trailing: const TkGoes(),
                    square: look.teal,
                    onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyTransactionPage(auth: widget.auth, id: widget.entry, now: widget.now))),
                  ),
                  if (manage && saleCanBeMissing(s)) TkListRow(title: 'I didn’t get this', icon: 'b-alert', trailing: const TkGoes(), square: look.teal, onTap: _busy ? null : () => _missing(s)),
                ],
              ),
            ],
          ),
        ],
      ],
    );
  }
}
