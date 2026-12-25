// The expense and spending cards of the Taskiem chat (web
// ChatExpenseCard.tsx; api/chat_expense.go, api/chat_spending.go): a spend
// said in words ("spent 12,000 on diesel at Total"), checked, changed and
// saved on its card; and "what did I spend this month?" as a bar for each
// label, drawn as the chat's chart card is (ChartCard in taskiem.dart).

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show SaveChatExpenseRequest, ListSpendLabelsResponse;
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show errorWords;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkRoute;
import '../kit/modal.dart' show showTkToast;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart' show TkKitField, TkPickBox;
import '../theme/theme.dart';
import 'cards.dart' show CardButton, CardPill;
import 'invoice_match.dart' show channelWords, unmatchedPath;
import 'money_page.dart' show knownChannels;
import 'spending.dart' show SpendingPage;
import 'words.dart' show CardTone, naira;

/// An expense card as the chat keeps it (kind expense).
class ExpenseCardData {
  const ExpenseCardData({
    required this.amountKobo,
    required this.what,
    this.vendor,
    required this.label,
    this.labelId,
    required this.channel,
    required this.occurredAt,
    required this.state,
    this.entryId,
  });

  final int amountKobo;
  final String what;
  final String? vendor;
  final String label;
  final String? labelId;

  /// The account it was paid from: cash, or such as gtbank/current.
  final String channel;
  final String occurredAt;
  final String state;
  final String? entryId;

  bool get saved => state == 'saved';

  /// chatexpense.ts parseExpense: null when it cannot be read.
  static ExpenseCardData? parse(String text) {
    try {
      return fromJson((jsonDecode(text) as Map).cast<String, dynamic>());
    } on Object {
      return null;
    }
  }

  static ExpenseCardData? fromJson(Map<String, dynamic> j) {
    final amount = j['amount_kobo'];
    final state = j['state'];
    if (amount is! num || state is! String) return null;
    String? str(String k) => j[k] is String && (j[k] as String).isNotEmpty ? j[k] as String : null;
    return ExpenseCardData(
      amountKobo: amount.toInt(),
      what: str('what') ?? '',
      vendor: str('vendor'),
      label: str('label') ?? '',
      labelId: str('label_id'),
      channel: str('channel') ?? 'cash',
      occurredAt: str('occurred_at') ?? '',
      state: state,
      entryId: str('entry_id'),
    );
  }

  ExpenseCardData copy({String? label, String? labelId, bool clearLabelId = false, String? channel, String? occurredAt}) => ExpenseCardData(
    amountKobo: amountKobo,
    what: what,
    vendor: vendor,
    label: label ?? this.label,
    labelId: clearLabelId ? null : (labelId ?? this.labelId),
    channel: channel ?? this.channel,
    occurredAt: occurredAt ?? this.occurredAt,
    state: state,
    entryId: entryId,
  );
}

/// chatexpense.ts accountName: Cash, Gtbank (current).
String accountName(String channel) => channelWords(channel.isEmpty ? 'cash' : channel);

/// The Lagos day of a time, as 2026-12-10.
String lagosDay(DateTime d) => d.toUtc().add(const Duration(hours: 1)).toIso8601String().substring(0, 10);

/// chatexpense.ts expenseWhen: "Today, 10:20", "Yesterday, 18:05", "8 Dec,
/// 09:00" (Lagos time).
String expenseWhen(String iso, DateTime now) {
  final d = DateTime.tryParse(iso);
  if (d == null) return '';
  final l = d.toUtc().add(const Duration(hours: 1));
  final clock = '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
  final day = lagosDay(d);
  if (day == lagosDay(now)) return 'Today, $clock';
  if (day == lagosDay(now.subtract(const Duration(days: 1)))) return 'Yesterday, $clock';
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return '${l.day} ${months[l.month - 1]}, $clock';
}

/// chatexpense.ts onDay: the same Lagos clock time on another day.
String onDay(String iso, String day) {
  final d = DateTime.tryParse(iso);
  final l = (d ?? DateTime.utc(2000, 1, 1, 11)).toUtc().add(const Duration(hours: 1));
  final p = day.split('-').map(int.parse).toList();
  final at = DateTime.utc(p[0], p[1], p[2], l.hour, l.minute, l.second).subtract(const Duration(hours: 1));
  return '${at.toIso8601String().substring(0, 19)}Z';
}

/// chatexpense.ts labelChoices: the card's label (new when the business
/// does not have it), what fits what was bought, then the most used;
/// each once.
List<({String name, String? id})> labelChoices(ExpenseCardData card, ListSpendLabelsResponse? view, {int max = 8}) {
  final out = <({String name, String? id})>[];
  final seen = <String>{};
  void add(String name, String? id) {
    final key = name.trim().toLowerCase();
    if (key.isEmpty || seen.contains(key) || out.length >= max) return;
    seen.add(key);
    out.add((name: name, id: id));
  }

  add(card.label, card.labelId);
  for (final s in view?.suggestions ?? const []) {
    if (s.labelId != null) add(s.name, s.labelId);
  }
  for (final l in view?.labels ?? const []) {
    if (l.mergedInto == null) add(l.name, l.id);
  }
  return out;
}

/// chatexpense.ts accountChoices: Cash, then the accounts already used (the
/// Money page's add-entry form's), and the card's own.
List<String> accountChoices(Iterable<String> known, String current) {
  final out = ['cash'];
  for (final c in [...known, current]) {
    if (c.isNotEmpty && !out.contains(c)) out.add(c);
  }
  return out;
}

/// chatexpense.ts saveBody: what Change set, against the card as it came.
SaveChatExpenseRequest saveRequest(ExpenseCardData was, ExpenseCardData now) {
  final label = now.labelId != was.labelId || now.label != was.label;
  return SaveChatExpenseRequest(
    labelId: label && now.labelId != null ? now.labelId : null,
    label: label && now.labelId == null ? now.label : null,
    channel: now.channel != was.channel ? now.channel : null,
    occurredAt: now.occurredAt != was.occurredAt ? now.occurredAt : null,
  );
}

/// The card's frame: the chart card's (taskiem.dart ChartCard).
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

Widget _kicker(BuildContext context, String words) {
  final t = TkTheme.tokens(context);
  return Text(words, semanticsLabel: words, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, weight: 600, color: t.muted));
}

/// A spend said in words: Change (label, paid from, when) comes before
/// Save; saved, the card has no buttons (a later fix is made on Money).
class ExpenseChatCard extends StatefulWidget {
  const ExpenseChatCard({super.key, required this.auth, required this.id, required this.card, this.onSaved, this.now});
  final Auth auth;

  /// The card's message id.
  final String id;
  final ExpenseCardData card;

  /// Saved: the chat reads what it said.
  final VoidCallback? onSaved;
  final DateTime Function()? now;

  @override
  State<ExpenseChatCard> createState() => _ExpenseChatCardState();
}

class _ExpenseChatCardState extends State<ExpenseChatCard> {
  late ExpenseCardData _now = widget.card;
  bool _busy = false;

  @override
  void didUpdateWidget(ExpenseChatCard old) {
    super.didUpdateWidget(old);
    // The history read again: a card saved (here or elsewhere) as kept.
    if (widget.card.saved && !_now.saved) _now = widget.card;
  }

  Future<void> _change() async {
    final c = await showTkOpenSheet<ExpenseCardData>(context, (_) => ExpenseChangeSheet(auth: widget.auth, card: _now, was: widget.card, now: widget.now));
    if (c != null && mounted) setState(() => _now = c);
  }

  Future<void> _save() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.saveChatExpense(id: widget.id, body: saveRequest(widget.card, _now));
      final saved = ExpenseCardData.fromJson(r.card.toJson());
      if (mounted && saved != null) setState(() => _now = saved);
      widget.onSaved?.call();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = _now;
    final may = widget.auth.can('invoice.manage');
    final rows = [
      ('For', c.label),
      if (c.vendor != null) ('At', c.vendor!),
      ('Paid from', accountName(c.channel)),
      ('When', expenseWhen(c.occurredAt, (widget.now ?? DateTime.now)())),
    ];
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: 'Expense ${naira(c.amountKobo)}, ${c.saved ? 'saved' : 'not saved'}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.all(16),
          decoration: _frame(context),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Row(
                children: [
                  Expanded(child: _kicker(context, 'Expense · check it')),
                  const SizedBox(width: 8),
                  CardPill(c.saved ? 'Saved' : 'Not saved', c.saved ? CardTone.lime : CardTone.warn),
                ],
              ),
              const SizedBox(height: 4),
              Text(naira(c.amountKobo), style: tkText(size: 28, weight: 700, letterSpacing: -0.56, color: t.text)),
              const SizedBox(height: 8),
              for (final (k, v) in rows)
                Container(
                  padding: const EdgeInsets.symmetric(vertical: 9),
                  decoration: BoxDecoration(border: Border(top: BorderSide(color: t.border))),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(k, style: tkText(size: 15, color: t.muted)),
                      const SizedBox(width: 12),
                      Expanded(child: Text(v, textAlign: TextAlign.right, style: tkText(size: 15, weight: 600, color: t.text))),
                    ],
                  ),
                ),
              if (!c.saved && may) ...[
                const SizedBox(height: 10),
                Row(
                  children: [
                    Expanded(child: CardButton(label: 'Change', onTap: _busy ? null : () => unawaited(_change()))),
                    const SizedBox(width: 10),
                    Expanded(child: CardButton(label: _busy ? 'Saving…' : 'Save', primary: true, busy: _busy, onTap: () => unawaited(_save()))),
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

/// Change the expense: its label (the business's, or the new one from the
/// words), the account it was paid from, and the day.
class ExpenseChangeSheet extends StatefulWidget {
  const ExpenseChangeSheet({super.key, required this.auth, required this.card, required this.was, this.now});
  final Auth auth;

  /// The card as it is now (changed before, perhaps).
  final ExpenseCardData card;

  /// The card as it came: its label is offered, new or not.
  final ExpenseCardData was;
  final DateTime Function()? now;

  @override
  State<ExpenseChangeSheet> createState() => _ExpenseChangeSheetState();
}

class _ExpenseChangeSheetState extends State<ExpenseChangeSheet> {
  late ExpenseCardData _f = widget.card;
  ListSpendLabelsResponse? _labels;
  List<String> _known = const [];

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final v = await widget.auth.api.listSpendLabels(item: widget.was.what);
      if (mounted) setState(() => _labels = v);
    } on Object {
      // Only the label from the words, then.
    }
    // The accounts the Money page's add-entry form offers: those already used.
    Future<List<String>> read(String path, String key) async {
      try {
        final r = (await widget.auth.transport.send('GET', path) as Map).cast<String, dynamic>();
        return [for (final x in (r[key] as List? ?? const [])) if (x is Map && x['channel'] is String) x['channel'] as String];
      } on Object {
        return const [];
      }
    }

    final got = await Future.wait([read('/v1/money/fee-rates', 'fee_rates'), read(unmatchedPath, 'payments')]);
    if (mounted) setState(() => _known = knownChannels(got[0], got[1]));
  }

  Future<void> _day() async {
    final now = (widget.now ?? DateTime.now)();
    final first = DateTime(now.year - 1), last = DateTime(now.year, now.month, now.day, 23, 59, 59);
    final had = DateTime.tryParse(lagosDay(DateTime.tryParse(_f.occurredAt) ?? now)) ?? now;
    // The Lagos day can be ahead of the phone's own (west of Lagos): keep
    // the picker's day within what it may show.
    final start = had.isAfter(last) ? last : (had.isBefore(first) ? first : had);
    final d = await showDatePicker(context: context, initialDate: start, firstDate: first, lastDate: last);
    if (d != null && mounted) {
      final day = '${d.year}-${d.month.toString().padLeft(2, '0')}-${d.day.toString().padLeft(2, '0')}';
      setState(() => _f = _f.copy(occurredAt: onDay(widget.was.occurredAt, day)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final labels = labelChoices(widget.was, _labels);
    if (!labels.any((l) => l.name.toLowerCase() == _f.label.toLowerCase())) labels.insert(1, (name: _f.label, id: _f.labelId));
    final on = labels.indexWhere((l) => l.name.toLowerCase() == _f.label.toLowerCase());
    final accounts = accountChoices(_known, _f.channel);
    final when = expenseWhen(_f.occurredAt, (widget.now ?? DateTime.now)());
    return TkFormSheet(
      fit: true,
      title: 'Change the expense',
      crumb: '${naira(widget.card.amountKobo)} · ${widget.was.what}',
      action: 'Done',
      onAction: () => Navigator.of(context).pop(_f),
      children: [
        const SizedBox(height: 2),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Label',
              field: false,
              child: Padding(
                padding: const EdgeInsets.only(top: 6),
                child: TkChoiceChips<int>(
                  label: 'Label',
                  chips: [for (var i = 0; i < labels.length; i++) (i, labels[i].id == null ? '${labels[i].name} (new)' : labels[i].name)],
                  on: on,
                  onPick: (i) => setState(() => _f = labels[i].id == null ? _f.copy(label: labels[i].name, clearLabelId: true) : _f.copy(label: labels[i].name, labelId: labels[i].id)),
                ),
              ),
            ),
            TkKitField(
              label: 'Paid from',
              field: false,
              child: Padding(
                padding: const EdgeInsets.only(top: 6),
                child: TkChoiceChips<String>(
                  label: 'Paid from',
                  chips: [for (final a in accounts) (a, accountName(a))],
                  on: _f.channel,
                  onPick: (a) => setState(() => _f = _f.copy(channel: a)),
                ),
              ),
            ),
            TkKitField(label: 'When', field: false, child: TkPickBox(label: 'When', shown: when, icon: 'b-calendar', onTap: () => unawaited(_day()))),
          ],
        ),
      ],
    );
  }
}

/// One bar of the spending card.
typedef SpendingBar = ({String name, int kobo, int toSell, int toKeep, int running, bool other});

/// The spending card as the chat keeps it (kind spending).
class SpendingChartData {
  const SpendingChartData({required this.title, required this.from, required this.to, required this.totalKobo, required this.toSell, required this.toKeep, required this.running, required this.labels});
  final String title;
  final String from;
  final String to;
  final int totalKobo;
  final int toSell;
  final int toKeep;
  final int running;
  final List<SpendingBar> labels;

  /// chatexpense.ts parseSpending: null when it cannot be read.
  static SpendingChartData? parse(String text) {
    try {
      final j = (jsonDecode(text) as Map).cast<String, dynamic>();
      int n(Object? v) => v is num ? v.toInt() : 0;
      final list = j['labels'];
      if (list is! List || j['total_kobo'] is! num) return null;
      return SpendingChartData(
        title: j['title'] as String? ?? 'Spent',
        from: j['from'] as String? ?? '',
        to: j['to'] as String? ?? '',
        totalKobo: n(j['total_kobo']),
        toSell: n(j['bought_to_sell_kobo']),
        toKeep: n(j['bought_to_keep_kobo']),
        running: n(j['running_costs_kobo']),
        labels: [
          for (final b in list.whereType<Map>())
            (
              name: b['name'] as String? ?? '',
              kobo: n(b['kobo']),
              toSell: n(b['bought_to_sell_kobo']),
              toKeep: n(b['bought_to_keep_kobo']),
              running: n(b['running_costs_kobo']),
              other: b['other'] == true,
            ),
        ],
      );
    } on Object {
      return null;
    }
  }

  /// chatexpense.ts spendingSplit.
  String get split => '${naira(toSell)} to sell or make with · ${naira(toKeep)} to keep · ${naira(running)} running';

  /// The month Money's spending opens on: the month the period starts in.
  String get month => from.length >= 7 ? from.substring(0, 7) : '';
}

/// chatexpense.ts spendingBars: each bar's length against the biggest, and
/// the part of it that was bought (the rest, running costs, lighter).
List<({double width, double bought})> spendingBars(List<SpendingBar> bars) {
  final most = bars.fold<int>(0, (m, b) => b.kobo > m ? b.kobo : m);
  return [
    for (final b in bars)
      (
        width: most > 0 ? (b.kobo / most).clamp(b.kobo > 0 ? 0.02 : 0.0, 1.0) : 0.0,
        bought: b.kobo > 0 ? ((b.toSell + b.toKeep) / b.kobo).clamp(0.0, 1.0) : 0.0,
      ),
  ];
}

/// "What did I spend this month?": the total, a bar for each of the
/// biggest labels (running costs lighter than what was bought), what it
/// bought, and Money's spending.
class SpendingChatCard extends StatelessWidget {
  const SpendingChatCard({super.key, required this.auth, required this.chart});
  final Auth auth;
  final SpendingChartData chart;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    // The chart card's colours: pine (the text's colour in the dark), and
    // the same at a quarter for what is lighter.
    final ink = dark ? t.text : t.brand;
    final bars = spendingBars(chart.labels);
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: '${chart.title}: ${naira(chart.totalKobo)}',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 420),
          padding: const EdgeInsets.all(16),
          decoration: _frame(context),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _kicker(context, chart.title),
              const SizedBox(height: 4),
              Text(naira(chart.totalKobo), style: tkText(size: 28, weight: 700, letterSpacing: -0.56, color: t.text)),
              if (chart.labels.isNotEmpty) ...[
                const SizedBox(height: 10),
                Semantics(
                  label: [for (final b in chart.labels) '${b.name} ${naira(b.kobo)}'].join(', '),
                  excludeSemantics: true,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (var i = 0; i < chart.labels.length; i++) ...[
                        if (i > 0) const SizedBox(height: 10),
                        Row(
                          children: [
                            Expanded(child: Text(chart.labels[i].name, style: tkText(size: 14, color: chart.labels[i].other ? t.muted : t.text))),
                            const SizedBox(width: 10),
                            Text(naira(chart.labels[i].kobo), style: tkText(size: 14, color: t.text)),
                          ],
                        ),
                        const SizedBox(height: 4),
                        LayoutBuilder(
                          builder: (context, box) => Align(
                            alignment: Alignment.centerLeft,
                            child: ClipRRect(
                              borderRadius: BorderRadius.circular(999),
                              child: Container(
                                width: box.maxWidth * bars[i].width,
                                height: 10,
                                color: ink.withValues(alpha: 0.25),
                                alignment: Alignment.centerLeft,
                                child: FractionallySizedBox(widthFactor: bars[i].bought, heightFactor: 1, child: ColoredBox(color: ink)),
                              ),
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
              ],
              const SizedBox(height: 10),
              Text(chart.split, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
              const SizedBox(height: 10),
              CardButton(
                label: 'See it on Money',
                onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => SpendingPage(auth: auth, month: chart.month, backLabel: 'Back to the chat'))),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
