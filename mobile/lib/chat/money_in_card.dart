// Money in, in the Taskiem chat (api/chat_money_in_card.go; web
// ChatMoneyInCard.tsx, lib/moneyincard.ts): the money_in card when money
// comes in, a payment slip joined to its invoice (kit/slip.dart); the matched message with Undo
// after a match made from a card; and the top options "May be for" on the
// unmatched payment's alert card.

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatAlert, TaskiemMessage;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/mobile.dart' show TkRoute;
import '../kit/notice.dart' show showTkToast;
import '../kit/slip.dart';
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'expense_card.dart' show expenseWhen;
import 'invoice_match.dart' show InvoiceMatchPage, showMatchSheet;
import 'words.dart' show clock, naira;

const moneyMatchPath = '/v1/taskiem-chat/money-match';
String moneyInAnswerPath(String id) => '/v1/taskiem-chat/money-in/${Uri.encodeComponent(id)}/answer';
String matchedUndoPath(String id) => '/v1/taskiem-chat/matched/${Uri.encodeComponent(id)}/undo';

String? _str(Object? v) => v is String && v.isNotEmpty ? v : null;
int _int(Object? v) => v is num ? v.toInt() : 0;

/// moneyincard.ts alertsBesides: the alerts to draw under the messages, not
/// "is not matched yet" of a payment whose own card, still asking, is there.
List<ChatAlert> alertsBesides(List<ChatAlert> alerts, Iterable<TaskiemMessage> messages) {
  final asking = <String>{};
  for (final m in messages) {
    final c = m.kind == 'money_in' ? MoneyInData.parse(m.text) : null;
    if (c != null && (c.state == 'ask' || c.state == 'none')) asking.add('unmatched:${c.entryId}');
  }
  return asking.isEmpty ? alerts : [for (final a in alerts) if (!asking.contains(a.key)) a];
}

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
  const MatchedData({this.entryId = '', required this.amountKobo, required this.kind, required this.number, required this.words, required this.state, this.text = ''});

  /// The text it was read from (as MoneyInData.text).
  final String text;

  /// The payment, as its money-in card names it.
  final String entryId;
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
        entryId: _str(j['entry_id']) ?? '',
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
    final c = _now;
    final may = widget.auth.can('invoice.manage');
    final s = c.suggestion;
    final ask = may && c.state == 'ask' && s != null;
    final title = moneyInTitle(c);
    final off = _busy;
    final now = widget.now?.call() ?? DateTime.now();
    final when = expenseWhen(c.at, now).replaceFirst(RegExp('^Today, '), '');
    if (c.state == 'more') {
      // Many at once: a pile. To match holds them, each to answer there.
      return TkSlipFrame(
        label: title,
        child: TkSlip(
          pile: true,
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('${c.more} more came in', style: tkText(size: 16, weight: 620, lineHeight: 1.3, color: t.text)),
                    const SizedBox(height: 1),
                    TkSlipSmall(moneyInLine(c, now).replaceFirst(' · the', '\nThe')),
                  ],
                ),
              ),
              if (may) ...[
                const SizedBox(width: 12),
                TkSlipWord(
                  slipAnswer('See them', () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => InvoiceMatchPage(auth: widget.auth))), said: 'See them in To match'),
                  named: title,
                ),
              ],
            ],
          ),
        ),
      );
    }
    final joined = c.state == 'auto' || c.state == 'matched';
    final payment = TkSlipHead(
      label: when.isEmpty ? 'Came in' : 'Came in ${_midLine(when)}',
      figure: naira(c.amountKobo),
      line: [if (c.from.isNotEmpty) 'From ${c.from}', if (c.into.isNotEmpty) c.from.isEmpty ? 'Into ${c.into}' : 'into ${c.into}'].join(' · '),
    );
    if (ask || joined) {
      return TkSlipFrame(
        label: title,
        child: TkSlip(
          joined: joined,
          under: TkSlipGrow(
            child: ask
                ? _InvoiceAsked(
                    s: s,
                    answers: TkSlipAnswers([
                      slipAnswer('No', off ? null : () => _run(moneyInAnswerPath(widget.id), {'answer': 'no'}), said: 'No, not for ${suggestionName(s.kind, s.number)}', quiet: true),
                      slipAnswer('Yes, ${s.number}', off ? null : () => _run(moneyMatchPath, {'entry': c.entryId, 'suggestion': s.id}), said: 'Yes, it is for ${suggestionName(s.kind, s.number)}'),
                    ], named: title),
                  )
                : _JoinedTo(number: c.number ?? '', words: c.done ?? ''),
          ),
          child: payment,
        ),
      );
    }
    // No invoice (yet): its place is empty, and says what is known.
    final none = c.state == 'none';
    final words = c.done ?? (none ? 'It fits no invoice' : '');
    return TkSlipFrame(
      label: title,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSlip(holes: words.isNotEmpty, child: payment),
          if (words.isNotEmpty) ...[
            const SizedBox(height: 9),
            TkSlipGrow(
              child: TkSlipPlace(
                answers: none && may,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(words, style: tkText(size: 14.5, lineHeight: 1.38, color: t.text)),
                    if (none && may)
                      TkSlipAnswers([
                        slipAnswer('Later', off ? null : () => _run(moneyInAnswerPath(widget.id), {'answer': 'later'}), quiet: true),
                        slipAnswer(
                          'Which is it for?',
                          off
                              ? null
                              : () => unawaited(
                                  showMatchSheet(context, auth: widget.auth, entry: c.entryId, amount: c.amountKobo, line: title, onMatched: (out) {
                                    if (mounted) _took(out);
                                  }),
                                ),
                        ),
                      ], named: title),
                  ],
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// "Yesterday, 16:10" after other words: "yesterday, 16:10".
String _midLine(String when) => when.startsWith('Yesterday') ? 'y${when.substring(1)}' : (RegExp(r'^\d\d:').hasMatch(when) ? 'at $when' : when);

/// The invoice asked about, under the seam: its number, whose it is, what
/// is due, and the answers.
class _InvoiceAsked extends StatelessWidget {
  const _InvoiceAsked({required this.s, required this.answers});
  final MoneyInSuggestion s;
  final Widget answers;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Semantics(
          container: true,
          label: moneyInQuestion(s),
          excludeSemantics: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('Is it for this?', style: quiet),
              const SizedBox(height: 1),
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: Text('${s.kind == 'order' ? 'Order ' : ''}${s.number}', style: tkText(size: 16, weight: 620, lineHeight: 1.35, color: t.text))),
                  const SizedBox(width: 10),
                  Text(naira(s.dueKobo), style: tkText(size: 16, weight: 620, lineHeight: 1.35, color: t.text)),
                ],
              ),
              Text(s.customer.isEmpty ? 'Due' : 'Due from ${s.customer}', style: quiet),
            ],
          ),
        ),
        answers,
      ],
    );
  }
}

/// What the payment is joined to: the invoice's number, and how ("matched
/// by itself", "It is now paid.") with Undo when there is one.
class _JoinedTo extends StatelessWidget {
  const _JoinedTo({required this.number, required this.words, this.undo, this.plain = false});

  /// On a slip of its own, which leaves its own room at the foot.
  final bool plain;
  final String number, words;
  final Widget? undo;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final name = number.isEmpty ? '' : number[0].toUpperCase() + number.substring(1);
    // The number is said once, large: "Matched to INV-0001. It is now
    // paid." is "It is now paid" beside it.
    var how = words;
    if (number.isNotEmpty) {
      how = how.replaceFirst(RegExp('^Matched to ${RegExp.escape(number)}\\.\\s*'), '').replaceFirst(RegExp(' to ${RegExp.escape(number)}(?=\\.?\$)'), '');
      if (how.isEmpty) how = 'Matched';
      how = how.replaceFirst(RegExp(r'\.$'), '');
    }
    return Semantics(
      label: words,
      child: Padding(
        padding: EdgeInsets.only(bottom: undo == null && !plain ? 12 : 0),
        child: Wrap(
          alignment: WrapAlignment.spaceBetween,
          crossAxisAlignment: WrapCrossAlignment.center,
          spacing: 12,
          children: [
            ExcludeSemantics(
              child: Text.rich(
                TextSpan(
                  children: [
                    if (name.isNotEmpty) TextSpan(text: '$name  ', style: tkText(size: 15.5, weight: 620, lineHeight: 1.4, color: t.text)),
                    TextSpan(text: how, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
                  ],
                ),
              ),
            ),
            ?undo,
          ],
        ),
      ),
    );
  }
}

/// "Matched to INV-0001. It is now paid." with Undo, as Taskiem's own
/// bubble; undone, it says so and the payment is to match again. The undo
/// has no time limit, as the Match page's.
class MatchedMessage extends StatefulWidget {
  const MatchedMessage({super.key, required this.auth, required this.m, required this.card, this.first = true, this.under = false, this.onSaid});
  final Auth auth;
  final TaskiemMessage m;

  /// Right under its payment's own card, which shows the two joined: only
  /// what the match did, and Undo.
  final bool under;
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
    final c = _now;
    final matched = c.state == 'matched';
    final may = widget.auth.can('invoice.manage') && matched;
    final name = suggestionName(c.kind, c.number);
    final undo = may ? TkSlipWord(slipAnswer('Undo', _busy ? null : _undo, said: 'Undo the match to $name')) : null;
    final head = Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(child: TkSlipSmall('Payment, ${clock(widget.m.createdAt)}')),
        const SizedBox(width: 10),
        Text(naira(c.amountKobo), style: tkText(size: 15.5, weight: 640, lineHeight: 1.25, color: matched ? t.text : t.muted)),
      ],
    );
    return Padding(
      padding: EdgeInsets.only(top: widget.first ? 2 : 0),
      child: TkSlipFrame(
        label: 'Message from Taskiem',
        child: TkSlipGrow(
          child: widget.under
              ? TkSlip(
                  answers: may,
                  top: may ? 2 : 13,
                  child: _JoinedTo(number: matched ? name : '', words: c.words, undo: undo, plain: true),
                )
              : matched
              ? TkSlip(
                  joined: true,
                  under: _JoinedTo(
                    number: name,
                    words: c.words,
                    undo: undo,
                  ),
                  child: head,
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    TkSlip(holes: true, child: head),
                    const SizedBox(height: 9),
                    TkSlipPlace(child: Text(c.words, style: tkText(size: 14.5, lineHeight: 1.38, color: t.text))),
                  ],
                ),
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
    if (widget.options.isEmpty) return const SizedBox.shrink();
    final all = [for (final x in widget.options) _ticket(context, x)];
    // Side by side; one under the other for large text.
    final side = MediaQuery.textScalerOf(context).scale(100) <= 130 && all.length == 2;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const TkSlipSmall('May be for one of these. Tap to match'),
        const SizedBox(height: 8),
        if (side)
          IntrinsicHeight(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [Expanded(child: all[0]), const SizedBox(width: 8), Expanded(child: all[1])],
            ),
          )
        else
          for (final (i, x) in all.indexed) Padding(padding: EdgeInsets.only(top: i == 0 ? 0 : 8), child: x),
      ],
    );
  }

  /// An invoice as a small ticket: pressed, the payment is matched to it.
  Widget _ticket(BuildContext context, Map<String, dynamic> x) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final number = _str(x['number']) ?? '';
    final customer = _str(x['customer']) ?? '';
    final due = _int(x['due_kobo']);
    final same = widget.amountKobo != null && due == widget.amountKobo;
    final on = _busyOn == number;
    final name = '${x['kind'] == 'order' ? 'Order ' : ''}$number';
    final go = _busyOn != null ? null : () => unawaited(_match(x));
    final quiet = tkText(size: 13, lineHeight: 1.38, color: t.muted);
    return Semantics(
      container: true,
      button: true,
      enabled: go != null,
      label: 'Match to ${suggestionName(_str(x['kind']) ?? 'invoice', number)}: ${widget.title}. ${[if (customer.isNotEmpty) customer, '${naira(due)} to pay', if (same) 'Same amount'].join(', ')}',
      onTap: go,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.97,
        onTap: go,
        child: AnimatedOpacity(
          duration: const Duration(milliseconds: 160),
          opacity: _busyOn == null || on ? 1 : 0.5,
          child: Container(
            constraints: const BoxConstraints(minHeight: 48),
            padding: const EdgeInsets.fromLTRB(12, 9, 10, 10),
            decoration: BoxDecoration(
              color: look.paper,
              borderRadius: BorderRadius.circular(13),
              border: Border.all(color: same ? look.good.withValues(alpha: 0.75) : look.rule, width: same ? 1.6 : 1),
              boxShadow: dark ? null : [BoxShadow(color: t.chatShadow, offset: const Offset(0, 1), blurRadius: 2)],
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(name, style: tkText(size: 15, weight: 630, lineHeight: 1.35, color: t.text)),
                if (customer.isNotEmpty) Text(customer, style: quiet),
                Text('${naira(due)} to pay', style: quiet),
                if (on || same) Text(on ? 'Matching…' : 'Same amount', style: tkText(size: 13, weight: 600, lineHeight: 1.38, color: look.good)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
