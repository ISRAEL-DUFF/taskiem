// Money in, in the Taskiem chat (api/chat_money_in_card.go; web
// ChatMoneyInCard.tsx, lib/moneyincard.ts): the money_in card when money
// comes in, drawn as the alert cards are; the matched message with Undo
// after a match made from a card; and the top options "May be for" on the
// unmatched payment's alert card.

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show TaskiemMessage;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart' show TkRoute;
import '../kit/notice.dart' show showTkToast;
import '../kit/tap_area.dart';
import '../theme/theme.dart';
import 'alerts.dart' show AlertPill, alertCardLook, alertTile;
import 'expense_card.dart' show expenseWhen;
import 'invoice_match.dart' show InvoiceMatchPage, showMatchSheet;
import 'thread.dart' show BubbleFrame;
import 'words.dart' show CardTone, clock, naira;
import '../kit/list.dart' show TkPill;

const moneyMatchPath = '/v1/taskiem-chat/money-match';
String moneyInAnswerPath(String id) => '/v1/taskiem-chat/money-in/${Uri.encodeComponent(id)}/answer';
String matchedUndoPath(String id) => '/v1/taskiem-chat/matched/${Uri.encodeComponent(id)}/undo';

String? _str(Object? v) => v is String && v.isNotEmpty ? v : null;
int _int(Object? v) => v is num ? v.toInt() : 0;

/// The invoice or order a money_in card asks about.
class MoneyInSuggestion {
  const MoneyInSuggestion({required this.id, required this.kind, required this.number, required this.customer, required this.dueKobo});
  final String id;
  final String kind;
  final String number;

  /// Masked: L•••.
  final String customer;
  final int dueKobo;
}

/// A money_in card as the chat keeps it.
class MoneyInData {
  const MoneyInData({
    required this.entryId,
    required this.amountKobo,
    this.from = '',
    this.into = '',
    this.at = '',
    required this.state,
    this.suggestion,
    this.number,
    this.done,
    this.more = 0,
    this.text = '',
  });

  final String entryId;
  final int amountKobo;

  /// The payer masked (A•••); '' when the rail named none.
  final String from;

  /// The account it came into: Paystack (main), cash.
  final String into;
  final String at;

  /// ask | none | auto | matched | declined | later | held | undone | more.
  final String state;
  final MoneyInSuggestion? suggestion;
  final String? number;

  /// What happened, once answered (or matched by itself).
  final String? done;

  /// On more: how many payments came in past the first few at once
  /// (amountKobo their total), to see in To match.
  final int more;

  /// The text it was read from: a card is the same card when it says the
  /// same (the chat reads it again on every pull).
  final String text;

  /// moneyincard.ts parseMoneyIn: null when it cannot be read.
  static MoneyInData? parse(String text) {
    try {
      final j = (jsonDecode(text) as Map).cast<String, dynamic>();
      final s = j['suggestion'];
      if (j['amount_kobo'] is! num || j['state'] is! String || j['entry_id'] is! String) return null;
      return MoneyInData(
        entryId: j['entry_id'] as String,
        amountKobo: _int(j['amount_kobo']),
        from: _str(j['from']) ?? '',
        into: _str(j['into']) ?? '',
        at: _str(j['at']) ?? '',
        state: j['state'] as String,
        suggestion: s is Map
            ? MoneyInSuggestion(
                id: _str(s['id']) ?? '',
                kind: _str(s['kind']) ?? 'invoice',
                number: _str(s['number']) ?? '',
                customer: _str(s['customer']) ?? '',
                dueKobo: _int(s['due_kobo']),
              )
            : null,
        number: _str(j['number']),
        done: _str(j['done']),
        more: _int(j['more']),
        text: text,
      );
    } on Object {
      return null;
    }
  }

  MoneyInData held() => MoneyInData(
    entryId: entryId,
    amountKobo: amountKobo,
    from: from,
    into: into,
    at: at,
    state: 'held',
    number: number,
    done: 'Sent for a second person to approve.',
  );
}

/// A matched message as the chat keeps it.
class MatchedData {
  const MatchedData({required this.amountKobo, required this.kind, required this.number, required this.words, required this.state, this.text = ''});

  /// The text it was read from (as MoneyInData.text).
  final String text;
  final int amountKobo;
  final String kind;
  final String number;
  final String words;

  /// matched | undone.
  final String state;

  /// moneyincard.ts parseMatched.
  static MatchedData? parse(String text) {
    try {
      final j = (jsonDecode(text) as Map).cast<String, dynamic>();
      if (j['words'] is! String || j['payment_id'] is! String || j['state'] is! String) return null;
      return MatchedData(
        amountKobo: _int(j['amount_kobo']),
        kind: _str(j['kind']) ?? 'invoice',
        number: _str(j['number']) ?? '',
        words: j['words'] as String,
        state: j['state'] as String,
        text: text,
      );
    } on Object {
      return null;
    }
  }
}

/// What a match from a card answers: the matched message, and the cards
/// as they now are; or needs_approval, held for a second person.
class MatchAnswer {
  const MatchAnswer({this.messages = const [], this.cards = const [], this.code});
  final List<TaskiemMessage> messages;
  final List<TaskiemMessage> cards;
  final String? code;

  bool get held => code == 'needs_approval';

  static List<TaskiemMessage> _list(Object? v) => v is List ? [for (final x in v) if (x is Map) TaskiemMessage.fromJson(x.cast<String, dynamic>())] : const [];

  static MatchAnswer of(Object? out) {
    if (out is! Map) return const MatchAnswer();
    return MatchAnswer(messages: _list(out['messages']), cards: _list(out['cards']), code: _str(out['code']));
  }

  /// Everything the chat keeps from it.
  List<TaskiemMessage> get said => [...cards, ...messages];
}

/// moneyincard.ts moneyInTitle: "₦85,000 came in".
String moneyInTitle(MoneyInData c) =>
    c.state == 'more' ? '${c.more} more ${c.more == 1 ? 'payment' : 'payments'} came in' : '${naira(c.amountKobo)} came in';

/// moneyincard.ts moneyInLine: "From A••• · into Paystack (main) · 10:42",
/// the day too when not today, and "fits no invoice" when it fits none.
String moneyInLine(MoneyInData c, DateTime now) {
  final when = expenseWhen(c.at, now).replaceFirst(RegExp('^Today, '), '');
  if (c.state == 'more') return '${naira(c.amountKobo)} in all · the last at $when';
  return [
    if (c.from.isNotEmpty) 'From ${c.from}',
    if (c.into.isNotEmpty) 'into ${c.into}',
    if (when.isNotEmpty) when,
    if (c.state == 'none') 'fits no invoice',
  ].join(' · ');
}

/// moneyincard.ts suggestionName: INV-0002, or order AK-7QX4KD.
String suggestionName(String kind, String number) => kind == 'order' ? 'order $number' : number;

/// moneyincard.ts moneyInQuestion: "Is this for INV-0002, ₦85,000 due from L•••?".
String moneyInQuestion(MoneyInSuggestion s) =>
    'Is this for ${suggestionName(s.kind, s.number)}, ${naira(s.dueKobo)} due${s.customer.isNotEmpty ? ' from ${s.customer}' : ''}?';

/// moneyincard.ts nearestOptions: the options nearest the amount first (as
/// the match picker sorts them), the first n.
List<Map<String, dynamic>> nearestOptions(List<Map<String, dynamic>> options, int? amountKobo, int n) {
  final a = amountKobo ?? 0;
  final sorted = [...options]..sort((x, y) => (_int(x['due_kobo']) - a).abs() - (_int(y['due_kobo']) - a).abs());
  return sorted.take(n).toList();
}

/// moneyincard.ts showMatchedWords: the setting in words.
String showMatchedWords(int kobo) => kobo <= 0 ? 'Show all money that matched by itself' : 'Show money that matched by itself from ${naira(kobo)}';

/// moneyincard.ts matchBody: the body that matches a payment to an option.
Map<String, dynamic> matchBody(String entry, Map<String, dynamic> x) =>
    x['kind'] == 'order' ? {'entry': entry, 'order': _str(x['number']) ?? ''} : {'entry': entry, 'invoice': _str(x['number']) ?? ''};

/// Money that came in: with a likely invoice, No and "Yes, INV-0002"; with
/// none, Later and "Which is it for?" (the match picker). Answered, the
/// card says what happened and has no buttons.
class MoneyInChatCard extends StatefulWidget {
  const MoneyInChatCard({super.key, required this.auth, required this.id, required this.card, this.onSaid, this.now});
  final Auth auth;

  /// The card's message id.
  final String id;
  final MoneyInData card;

  /// What the chat said, and the cards as they now are.
  final ValueChanged<List<TaskiemMessage>>? onSaid;
  final DateTime Function()? now;

  @override
  State<MoneyInChatCard> createState() => _MoneyInChatCardState();
}

class _MoneyInChatCardState extends State<MoneyInChatCard> {
  late MoneyInData _now = widget.card;
  bool _busy = false;

  @override
  void didUpdateWidget(MoneyInChatCard old) {
    super.didUpdateWidget(old);
    // The history read again (an answer on another device): as kept.
    if (old.card.text != widget.card.text) _now = widget.card;
  }

  void _took(MatchAnswer out) {
    if (out.held && out.cards.isEmpty) {
      setState(() => _now = _now.held());
      return;
    }
    for (final m in out.cards) {
      if (m.id == widget.id) {
        final c = MoneyInData.parse(m.text);
        if (c != null) setState(() => _now = c);
      }
    }
    widget.onSaid?.call(out.said);
  }

  Future<void> _run(String path, Map<String, dynamic> body) async {
    setState(() => _busy = true);
    try {
      final out = await widget.auth.transport.send('POST', path, body: body);
      if (mounted) _took(MatchAnswer.of(out));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final c = _now;
    final may = widget.auth.can('invoice.manage');
    final s = c.suggestion;
    final ask = may && c.state == 'ask' && s != null;
    final none = may && c.state == 'none';
    final title = moneyInTitle(c);
    final off = _busy;
    Widget buttons(List<Widget> both) => Padding(
      padding: const EdgeInsets.only(top: 12),
      // As the alert cards: green words at the card's end.
      child: Wrap(alignment: WrapAlignment.end, spacing: 18, children: both),
    );
    return Align(
      alignment: Alignment.centerLeft,
      child: Container(
        constraints: const BoxConstraints(maxWidth: 480),
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Semantics(
          container: true,
          label: title,
          child: Container(
            padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
            decoration: alertCardLook(t, dark),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    alertTile(context, 'money_in'),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(title, style: tkText(size: 15.5, weight: 700, lineHeight: 1.3, color: t.text)),
                          const SizedBox(height: 2),
                          Text(moneyInLine(c, widget.now?.call() ?? DateTime.now()), style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                        ],
                      ),
                    ),
                  ],
                ),
                if (ask) Padding(padding: const EdgeInsets.only(top: 10), child: Text(moneyInQuestion(s), style: tkText(size: 15, lineHeight: 1.35, color: t.text))),
                if (c.done != null) Padding(padding: const EdgeInsets.only(top: 10), child: Text(c.done!, style: tkText(size: 14.5, weight: 600, lineHeight: 1.35, color: t.text))),
                if (ask)
                  buttons([
                    TapArea(
                      child: AlertPill(label: 'No', said: 'No, not for ${suggestionName(s.kind, s.number)}', named: title, kind: 'soft', height: 44, onTap: off ? null : () => _run(moneyInAnswerPath(widget.id), {'answer': 'no'})),
                    ),
                    TapArea(
                      child: AlertPill(
                        label: 'Yes, ${s.number}',
                        said: 'Yes, it is for ${suggestionName(s.kind, s.number)}',
                        named: title,
                        height: 44,
                        onTap: off ? null : () => _run(moneyMatchPath, {'entry': c.entryId, 'suggestion': s.id}),
                      ),
                    ),
                  ]),
                if (none)
                  buttons([
                    TapArea(
                      child: AlertPill(label: 'Later', named: title, kind: 'soft', height: 44, onTap: off ? null : () => _run(moneyInAnswerPath(widget.id), {'answer': 'later'})),
                    ),
                    TapArea(
                      child: AlertPill(
                        label: 'Which is it for?',
                        named: title,
                        height: 44,
                        onTap: off
                            ? null
                            : () => unawaited(
                                showMatchSheet(context, auth: widget.auth, entry: c.entryId, amount: c.amountKobo, line: title, onMatched: (out) {
                                  if (mounted) _took(out);
                                }),
                              ),
                      ),
                    ),
                  ]),
                // Many at once: To match holds them, each to answer there.
                if (may && c.state == 'more')
                  Padding(
                    padding: const EdgeInsets.only(top: 12),
                    child: Align(
                      alignment: Alignment.centerRight,
                      child: TapArea(
                      child: AlertPill(
                        label: 'See them in To match',
                        named: title,
                        height: 44,
                        onTap: () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => InvoiceMatchPage(auth: widget.auth))),
                      ),
                    ),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// "Matched to INV-0001. It is now paid." with Undo, as Taskiem's own
/// bubble; undone, it says so and the payment is to match again. The undo
/// has no time limit, as the Match page's.
class MatchedMessage extends StatefulWidget {
  const MatchedMessage({super.key, required this.auth, required this.m, required this.card, this.first = true, this.onSaid});
  final Auth auth;
  final TaskiemMessage m;
  final MatchedData card;
  final bool first;
  final ValueChanged<List<TaskiemMessage>>? onSaid;

  @override
  State<MatchedMessage> createState() => _MatchedMessageState();
}

class _MatchedMessageState extends State<MatchedMessage> {
  late MatchedData _now = widget.card;
  bool _busy = false;

  @override
  void didUpdateWidget(MatchedMessage old) {
    super.didUpdateWidget(old);
    if (old.card.text != widget.card.text) _now = widget.card;
  }

  Future<void> _undo() async {
    setState(() => _busy = true);
    try {
      final out = await widget.auth.transport.send('POST', matchedUndoPath(widget.m.id));
      if (!mounted) return;
      final card = out is Map && out['card'] is Map ? TaskiemMessage.fromJson((out['card'] as Map).cast<String, dynamic>()) : null;
      final now = card == null ? null : MatchedData.parse(card.text);
      setState(
        () => _now =
            now ??
            MatchedData(amountKobo: _now.amountKobo, kind: _now.kind, number: _now.number, words: 'Match undone. The ${naira(_now.amountKobo)} is to match again.', state: 'undone'),
      );
      widget.onSaid?.call([?card, ...MatchAnswer.of(out).cards]);
      showTkToast(context, 'Match undone');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final may = widget.auth.can('invoice.manage') && _now.state == 'matched';
    return Padding(
      padding: EdgeInsets.only(top: widget.first ? 6 : 0),
      child: Semantics(
        container: true,
        label: 'Message from Taskiem',
        child: BubbleFrame(
          mine: false,
          first: widget.first,
          inline: !may,
          stamp: Text(clock(widget.m.createdAt), style: tkText(size: 11, lineHeight: 16 / 11, color: t.muted)),
          children: [
            Padding(
              padding: EdgeInsets.only(right: may ? 0 : 44),
              child: Text(_now.words, style: tkText(size: 15, lineHeight: 1.38, color: t.text)),
            ),
            if (may)
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: TkTextButton(label: 'Undo', semantics: 'Undo the match to ${suggestionName(_now.kind, _now.number)}', align: TextAlign.start, onTap: _busy ? null : _undo),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// The top options for an unmatched payment, on its alert card under "May
/// be for": the number, the customer masked, what is to pay, "Same amount",
/// each with its own Match.
class MayBeFor extends StatefulWidget {
  const MayBeFor({super.key, required this.auth, required this.entry, required this.title, this.amountKobo, required this.options, required this.onMatched});
  final Auth auth;
  final String entry;

  /// The alert's title, said after each Match.
  final String title;
  final int? amountKobo;
  final List<Map<String, dynamic>> options;
  final ValueChanged<MatchAnswer> onMatched;

  @override
  State<MayBeFor> createState() => _MayBeForState();
}

class _MayBeForState extends State<MayBeFor> {
  String? _busyOn;

  Future<void> _match(Map<String, dynamic> x) async {
    setState(() => _busyOn = _str(x['number']));
    try {
      final out = await widget.auth.transport.send('POST', moneyMatchPath, body: matchBody(widget.entry, x));
      if (mounted) widget.onMatched(MatchAnswer.of(out));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busyOn = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    if (widget.options.isEmpty) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 4),
          child: Text('May be for', style: tkText(size: 13, color: t.muted)),
        ),
        for (final (i, x) in widget.options.indexed)
          Container(
            padding: const EdgeInsets.symmetric(vertical: 8),
            decoration: BoxDecoration(
              border: i == widget.options.length - 1 ? null : Border(bottom: BorderSide(color: t.border, width: 0.5)),
            ),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // The number with "Same amount" beside it, so the
                      // line under it has the width.
                      Wrap(
                        spacing: 6,
                        runSpacing: 2,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        children: [
                          Text('${x['kind'] == 'order' ? 'Order ' : ''}${_str(x['number']) ?? ''}', style: tkText(size: 15, weight: 700, color: t.text)),
                          if (widget.amountKobo != null && _int(x['due_kobo']) == widget.amountKobo) const TkPill('Same amount', tone: CardTone.lime, small: true),
                        ],
                      ),
                      Text('${_str(x['customer']) ?? ''} · ${naira(_int(x['due_kobo']))} to pay', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                    ],
                  ),
                ),
                const SizedBox(width: 8),
                TapArea(
                  child: AlertPill(
                    label: _busyOn == _str(x['number']) ? 'Matching…' : 'Match',
                    said: 'Match to ${suggestionName(_str(x['kind']) ?? 'invoice', _str(x['number']) ?? '')}',
                    named: widget.title,
                    kind: i == 0 ? 'go' : 'soft',
                    height: 36,
                    onTap: _busyOn != null ? null : () => _match(x),
                  ),
                ),
              ],
            ),
          ),
      ],
    );
  }
}
