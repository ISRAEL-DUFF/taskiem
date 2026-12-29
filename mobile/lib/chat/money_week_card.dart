// The weekly money card of the Taskiem chat (web ChatMoneyWeekCard.tsx;
// api/chat_money_week.go): on Monday, last week's money in and out,
// invoices paid, fees, money not explained and leaks found, with Get the
// statement (PDF) and Send to my accountant; and Your accountant (web
// MoneyAccountant.tsx; api/money_accountant.go), saved once in Money's
// settings and emailed the week's files from the card.

import 'dart:async';
import 'dart:convert' show jsonDecode;
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show MoneyAccountant, MoneyAccountantIn, MoneyAccountantSendRequest, MoneyAccountantSent;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkErrorBox, TkTextButton;
import '../kit/slip.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart' show TkStatTiles;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow, TkPanel, TkSection;
import '../kit/modal.dart' show showTkToast;
import '../kit/open_money.dart' show TkQuiet, TkSending, showTkOpenSheet;
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/open_saved.dart' show TkShownFact;
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show handOffFile;
import 'groups.dart' show askSure;
import 'words.dart' show naira;

/// The weekly card as the chat keeps it (kind money_week).
class MoneyWeekData {
  const MoneyWeekData({
    required this.from,
    required this.to,
    required this.inKobo,
    required this.outKobo,
    this.invoicesPaid = 0,
    this.invoicesPaidKobo = 0,
    this.feesKobo = 0,
    this.notExplained = 0,
    this.notExplainedKobo = 0,
    this.leaks = 0,
    this.leaksKobo = 0,
  });

  /// The Monday and the Sunday, as 2026-12-01.
  final String from;
  final String to;
  final int inKobo;
  final int outKobo;
  final int invoicesPaid;
  final int invoicesPaidKobo;
  final int feesKobo;
  final int notExplained;
  final int notExplainedKobo;
  final int leaks;
  final int leaksKobo;

  /// moneyweek.ts parseMoneyWeek: null when it cannot be read.
  static MoneyWeekData? parse(String text) {
    try {
      final j = (jsonDecode(text) as Map).cast<String, dynamic>();
      int n(Object? v) => v is num ? v.toInt() : 0;
      if (j['from'] is! String || j['to'] is! String || j['in_kobo'] is! num || j['out_kobo'] is! num) return null;
      return MoneyWeekData(
        from: j['from'] as String,
        to: j['to'] as String,
        inKobo: n(j['in_kobo']),
        outKobo: n(j['out_kobo']),
        invoicesPaid: n(j['invoices_paid']),
        invoicesPaidKobo: n(j['invoices_paid_kobo']),
        feesKobo: n(j['fees_kobo']),
        notExplained: n(j['not_explained']),
        notExplainedKobo: n(j['not_explained_kobo']),
        leaks: n(j['leaks']),
        leaksKobo: n(j['leaks_kobo']),
      );
    } on Object {
      return null;
    }
  }

  /// The card's rows (moneyweek.ts weekRows).
  List<(String, String)> get rows => [
    ('Invoices paid', countMoney(invoicesPaid, invoicesPaidKobo)),
    ('Fees', naira(feesKobo)),
    ('Not explained', countMoney(notExplained, notExplainedKobo)),
    ('Leaks found', countMoney(leaks, leaksKobo)),
  ];

  /// The week's statement, as Transactions downloads it.
  String get statementPath => '/v1/money/exports/log?${Uri(queryParameters: {'from': from, 'to': to, 'format': 'pdf'}).query}';
  String get statementName => 'statement-$from-to-$to.pdf';
}

const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

/// moneyweek.ts weekWords: "1 to 7 December", "30 November to 6 December".
String weekWords(String from, String to) {
  (int, String) dm(String d) {
    final p = d.split('-');
    if (p.length != 3) return (0, '');
    final m = int.tryParse(p[1]) ?? 1;
    return (int.tryParse(p[2]) ?? 0, _months[(m - 1).clamp(0, 11)]);
  }

  final (a, am) = dm(from);
  final (b, bm) = dm(to);
  return am == bm ? '$a to $b $bm' : '$a $am to $b $bm';
}

/// moneyweek.ts countMoney: "14 · ₦1,120,000"; "None" when there is none.
String countMoney(int n, int kobo) => n == 0 && kobo == 0 ? 'None' : '$n · ${naira(kobo)}';

/// The card's frame: the chart card's (expense_card.dart).
BoxDecoration _frame(BuildContext context) {
  final t = TkTheme.tokens(context);
  final dark = TkTheme.of(context).mode == TkMode.dark;
  return BoxDecoration(
    color: t.panel,
    borderRadius: BorderRadius.circular(22),
    border: dark ? Border.all(color: t.border) : null,
    boxShadow: dark ? null : [BoxShadow(color: t.brand.withValues(alpha: 0.45), offset: const Offset(0, 10), blurRadius: 30, spreadRadius: -18)],
  );
}

/// Monday's card of last week's money.
class MoneyWeekChatCard extends StatefulWidget {
  const MoneyWeekChatCard({super.key, required this.auth, required this.card, this.onSent});
  final Auth auth;
  final MoneyWeekData card;

  /// The files were emailed: the chat reads its diary line.
  final VoidCallback? onSent;

  @override
  State<MoneyWeekChatCard> createState() => _MoneyWeekChatCardState();
}

class _MoneyWeekChatCardState extends State<MoneyWeekChatCard> {
  bool _getting = false;

  Future<void> _statement() async {
    if (_getting) return;
    setState(() => _getting = true);
    try {
      final c = widget.card;
      final bytes = await widget.auth.transport.bytes(c.statementPath);
      await handOffFile(Uint8List.fromList(bytes), c.statementName, 'application/pdf', null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _getting = false);
    }
  }

  Future<void> _send() async {
    final c = widget.card;
    final sent = await showTkOpenSheet<MoneyAccountantSent>(context, (_) => AccountantSheet(auth: widget.auth, from: c.from, to: c.to));
    if (sent == null || !mounted) return;
    showTkToast(context, 'Emailed to ${sent.name}');
    widget.onSent?.call();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final paper = TkPaperLook.of(context);
    final c = widget.card;
    final week = weekWords(c.from, c.to);
    final may = widget.auth.can('invoice.read');
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: 'Money, $week: in ${naira(c.inKobo)}, out ${naira(c.outKobo)}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          decoration: _frame(context),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: EdgeInsets.fromLTRB(16, 16, 16, may ? 7 : 12),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text('Money · $week', maxLines: 2, style: tkText(size: 13, weight: 600, color: t.muted)),
                    const SizedBox(height: 10),
                    TkStatTiles([
                      (label: 'In', ink: t.text, value: naira(c.inKobo), line: ''),
                      (label: 'Out', ink: t.text, value: naira(c.outKobo), line: ''),
                    ], across: 2, tints: [(paper.inGround, paper.inInk), (paper.outGround, paper.outInk)]),
                    const SizedBox(height: 6),
                    for (final (i, (k, v)) in c.rows.indexed)
                      Container(
                        padding: const EdgeInsets.symmetric(vertical: 9),
                        decoration: i == 0 ? null : BoxDecoration(border: Border(top: BorderSide(color: t.border))),
                        // A figure too wide beside its words goes under them,
                        // never broken in two.
                        child: Wrap(
                          alignment: WrapAlignment.spaceBetween,
                          spacing: 12,
                          children: [
                            Text(k, style: tkText(size: 15, color: t.muted)),
                            Text(v, textAlign: TextAlign.right, style: tkText(size: 15, weight: 600, color: t.text)),
                          ],
                        ),
                      ),
                  ],
                ),
              ),
              if (may)
                _WeekFoot([
                  slipAnswer(_getting ? 'Getting it…' : 'Statement (PDF)', _getting ? null : () => unawaited(_statement()), said: 'Get the statement (PDF)'),
                  slipAnswer('Send to accountant', () => unawaited(_send()), said: 'Send to my accountant'),
                ]),
            ],
          ),
        ),
      ),
    );
  }
}

/// The week card's foot: its two answers in green words, a hairline over
/// and between them (one under the other for large text).
class _WeekFoot extends StatelessWidget {
  const _WeekFoot(this.two);
  final List<TkSlipAnswer> two;

  @override
  Widget build(BuildContext context) {
    final edge = BorderSide(color: TkTheme.tokens(context).border);
    final large = MediaQuery.textScalerOf(context).scale(100) > 125;
    Widget cell(int i) => Container(
      decoration: BoxDecoration(border: Border(top: edge, left: i == 1 && !large ? edge : BorderSide.none)),
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      child: TkSlipWord(two[i], fill: true),
    );
    if (large) return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [cell(0), cell(1)]);
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [Expanded(flex: 43, child: cell(0)), Expanded(flex: 50, child: cell(1))],
      ),
    );
  }
}

/// The files, in their order (moneyweek.ts ACCOUNTANT_FILES).
const accountantFiles = [
  ('statement', 'Statement (PDF)'),
  ('log', 'Money log (CSV)'),
  ('invoices', 'Invoices (CSV)'),
  ('journal', 'Accounting journal (CSV)'),
];

/// moneyweek.ts accountantProblem: why it cannot be saved or sent as it is, or null.
String? accountantProblem(String name, String email, List<String> files) {
  if (name.trim().isEmpty) return "Write your accountant's name";
  if (!RegExp(r'^[^\s@<>",]+@[^\s@<>",]+\.[^\s@<>",]+$').hasMatch(email.trim())) return "Write your accountant's email, like bola@example.com";
  if (files.isEmpty) return 'Choose at least one file';
  return null;
}

/// moneyweek.ts accountantChanged: what the sheet shows differs from what is saved.
bool accountantChanged(MoneyAccountant? saved, String name, String email, List<String> files) {
  if (saved == null || !saved.saved) return true;
  return saved.name != name.trim().replaceAll(RegExp(r'\s+'), ' ') || saved.email != email.trim() || saved.files.join(',') != files.join(',');
}

/// "Send to your accountant" (with [from] and [to], the week: it emails
/// the files, saving what changed in Money's settings first, and closes
/// with what was sent), or Your accountant in Money's settings (without:
/// it saves, and closes with what was saved).
class AccountantSheet extends StatefulWidget {
  const AccountantSheet({super.key, required this.auth, this.from, this.to});
  final Auth auth;
  final String? from;
  final String? to;

  @override
  State<AccountantSheet> createState() => _AccountantSheetState();
}

class _AccountantSheetState extends State<AccountantSheet> with TkSending {
  MoneyAccountant? _saved;

  /// Why it could not be read.
  String? _unread;
  final _name = TextEditingController();
  final _email = TextEditingController();
  List<String> _files = const [];

  bool get _sending => widget.from != null && widget.to != null;
  bool get _manage => widget.auth.can('invoice.manage');

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  @override
  void dispose() {
    _name.dispose();
    _email.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    if (_unread != null) setState(() => _unread = null);
    try {
      final a = await widget.auth.api.getMoneyAccountant();
      if (!mounted) return;
      setState(() {
        _saved = a;
        _name.text = a.name;
        _email.text = a.email;
        _files = [...a.files];
      });
    } on Object catch (e) {
      if (mounted) setState(() => _unread = errorWords(e));
    }
  }

  void _toggle(String key) {
    if (!_manage || busy) return;
    final on = !_files.contains(key);
    setState(() => _files = [for (final (k, _) in accountantFiles) if (k == key ? on : _files.contains(k)) k]);
  }

  /// Nobody to send the files to any more.
  Future<void> _remove() async {
    if (busy) return;
    final yes = await askSure(
      context,
      title: 'Remove your accountant?',
      body: 'Nothing more can be sent to ${_saved!.name} from here. What was sent stays with them.',
      ok: 'Remove',
      icon: 'b-x',
      cancel: 'Keep',
    );
    if (!yes || !mounted) return;
    await sending(() async {
      await widget.auth.transport.send('DELETE', '/v1/money/accountant');
      return const MoneyAccountant(email: '', files: [], name: '', saved: false);
    });
  }

  Future<void> _go() async {
    if (busy) return;
    final problem = accountantProblem(_name.text, _email.text, _files);
    if (problem != null) return setState(() => error = problem);
    await sending(() async {
      Object? out;
      if (_manage && accountantChanged(_saved, _name.text, _email.text, _files)) {
        out = _saved = await widget.auth.api.putMoneyAccountant(body: MoneyAccountantIn(name: _name.text, email: _email.text.trim(), files: _files));
      }
      if (_sending) out = await widget.auth.api.sendMoneyAccountant(body: MoneyAccountantSendRequest(from: widget.from!, to: widget.to!));
      return out ?? _saved;
    });
  }

  @override
  Widget build(BuildContext context) {
    final saved = _saved;
    final none = saved != null && !saved.saved && !_manage;
    // Nothing to do here but look: one button, which shuts it.
    final look = none || (!_sending && !_manage);
    void shut() => Navigator.of(context).pop();
    final (action, onAction) = _unread != null
        ? ('Try again', () => unawaited(_load()))
        : look
        ? ('Done', shut)
        : (busy ? (_sending ? 'Emailing…' : 'Saving…') : (_sending ? 'Email the files' : 'Save'), saved == null || busy ? null : () => unawaited(_go()));
    return TkFormSheet(
      title: _sending ? 'Send to your accountant' : 'Your accountant',
      // The week the files are of.
      crumb: _sending ? weekWords(widget.from!, widget.to!) : null,
      fit: true,
      wrong: error,
      action: action,
      onAction: onAction,
      second: look && _unread == null ? null : 'Cancel',
      secondUnder: true,
      onSecond: shut,
      children: [
        if (_unread != null)
          TkErrorBox(_unread!)
        else if (saved == null)
          const TkLoading()
        else if (none)
          const TkEmpty(mark: 'b-mail', ring: true, title: 'None yet', line: 'Someone who manages money adds your accountant in Money’s settings.')
        else ...[
          if (_manage)
            TkFormGroup(
              children: [
                TkKitField(label: 'Name', child: TkTextBox(controller: _name, voice: false)),
                TkKitField(label: 'Email', child: TkTextBox(controller: _email, email: true, theirs: true, voice: false)),
              ],
            )
          else
            TkPanel(inset: 12, children: [TkShownFact(label: 'Name', words: saved.name), TkShownFact(label: 'Email', words: saved.email)]),
          TkSection(
            title: 'Files',
            inset: 56,
            children: [
              for (final (k, label) in accountantFiles)
                TkListRow(title: label, titleLines: 2, icon: k == 'statement' ? 'b-file' : 'b-table', trailing: TkTaskRing(done: _files.contains(k)), semanticsLabel: '$label, ${_files.contains(k) ? 'chosen' : 'not chosen'}', onTap: _manage ? () => _toggle(k) : null),
            ],
          ),
          if (!_sending && _manage && saved.saved) Center(child: TkTextButton(label: 'Remove your accountant', onTap: busy ? null : () => unawaited(_remove()))),
          TkQuiet(_manage ? 'Saved in Money’s settings. Next week’s files go to this email.' : 'Someone who manages money can change these.'),
        ],
      ],
    );
  }
}

/// Your accountant, as a row of Money's settings: it opens the sheet to
/// change it.
class AccountantRow extends StatefulWidget {
  const AccountantRow({super.key, required this.auth});
  final Auth auth;

  @override
  State<AccountantRow> createState() => _AccountantRowState();
}

class _AccountantRowState extends State<AccountantRow> {
  MoneyAccountant? _a;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final a = await widget.auth.api.getMoneyAccountant();
      if (mounted) setState(() => _a = a);
    } on Object {
      // The row still opens the sheet, which says what went wrong.
    }
  }

  Future<void> _open() async {
    final got = await showTkOpenSheet<Object>(context, (_) => AccountantSheet(auth: widget.auth));
    if (got is MoneyAccountant && mounted) {
      showTkToast(context, got.saved ? 'Your accountant is saved' : 'Your accountant is removed');
      if (!got.saved) return _load();
      setState(() => _a = got);
    }
  }

  @override
  Widget build(BuildContext context) {
    final a = _a;
    final look = TkLook.of(context);
    final files = a == null ? '' : (a.files.length == 1 ? '1 file' : '${a.files.length} files');
    return TkListRow(
      title: 'Your accountant',
      sub: a == null || !a.saved ? 'Their name, email and the files to send' : '${a.name} · $files',
      icon: 'b-mail',
      square: look.teal,
      onTap: () => unawaited(_open()),
    );
  }
}
