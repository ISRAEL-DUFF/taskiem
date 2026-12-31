// Payments made outside Taskiem, confirmed (docs/spec/invoices-and-money-
// log.md §6.10; docs/spec/business-links.md §6.2): the founder's drawing
// "Confirming a payment made outside Taskiem". A buyer says it paid (a
// linked business on its bill, a person with "I paid another way" on their
// invoice's card); the seller's chat shows "Paid, they say" with Confirm
// ₦8,000 received and I didn't get it; nothing counts until the seller
// confirms it. Here: the card's words and buttons, the confirm sheet, the
// "I didn't get it" sheet, and the person's "I paid another way" sheet.

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show errorWords, nairaKobo, nairaText;
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/sheet.dart';
import '../kit/slip.dart' show slipAnswer;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'cards.dart' show CardAnswers, noAnswers;
import 'groups.dart' show pickOneOf;
import 'words.dart';

/// How it was paid, in a line ("by transfer", "in cash", "another way").
String claimHowWords(String how) => switch (how) {
  'cash' => 'in cash',
  'other' => 'another way',
  _ => 'by transfer',
};

/// How it was paid, as a row's value.
String claimHowTitle(String how) => switch (how) {
  'cash' => 'Cash',
  'other' => 'Other',
  _ => 'Transfer',
};

/// A claim's state as its card's pill: Paid, they say (amber: something to
/// do), Counted, Not received.
CardStatus claimPill(String status) => switch (status) {
  'confirmed' => (word: 'Counted', tone: CardTone.lime, step: null),
  'not_received' => (word: 'Not received', tone: CardTone.plain, step: null),
  _ => (word: 'Paid, they say', tone: CardTone.warn, step: null),
};

/// The card's lines under the amount: who said it, and what came of it.
/// [theirs]: the seller's side, who said it is [who]; else the buyer's own,
/// the seller [seller].
List<String> claimLines({required bool theirs, required String who, required String seller, required String how, required String status}) {
  final paid = claimHowWords(how);
  if (theirs) {
    return switch (status) {
      'confirmed' => ['$who said it paid $paid', 'You confirmed it'],
      'not_received' => ['$who said it paid $paid', 'You said you didn’t get it'],
      _ => ['$who says it paid $paid'],
    };
  }
  return switch (status) {
    'confirmed' => ['You said you paid $paid', '$seller confirmed it'],
    'not_received' => ['You said you paid $paid', '$seller hasn’t got it yet'],
    _ => ['You said you paid $paid'],
  };
}

/// The seller's answers on a claim's slip: I didn't get it and Confirm
/// ₦8,000 received while it is open; It came after all: confirm once said
/// not received; none once counted.
CardAnswers claimAnswers({required String status, required int amountKobo, required String reference, VoidCallback? onConfirm, VoidCallback? onDecline}) {
  if (onConfirm == null) return noAnswers;
  return switch (status) {
    'open' => (
      answers: [
        if (onDecline != null) slipAnswer('I didn’t get it', onDecline, said: 'I didn’t get ${naira(amountKobo)} for $reference', quiet: true),
        slipAnswer('Confirm ${naira(amountKobo)} received', onConfirm, said: 'Confirm ${naira(amountKobo)} received for $reference'),
      ],
      apart: true,
    ),
    'not_received' => (answers: [slipAnswer('It came after all: confirm', onConfirm, said: 'It came after all: confirm ${naira(amountKobo)} for $reference')], apart: true),
    _ => noAnswers,
  };
}

String _invoicePath(String invoice, [String tail = '']) => '/v1/invoices/${Uri.encodeComponent(invoice)}$tail';

/// Confirm a claim (the seller): its sheet, read first; true once counted.
/// [invoice] is the invoice's id or number, [from] who said it.
Future<bool> openConfirmClaim(BuildContext context, Auth auth, {required String invoice, required String claim, required String from, DateTime Function()? now}) async {
  final done = await showTkOpenSheet<bool>(context, (_) => ConfirmClaimSheet(auth: auth, invoice: invoice, claim: claim, from: from, now: now));
  return done == true;
}

/// "I didn't get it" (the seller): the words to send, changeable; true once
/// sent.
Future<bool> openDeclineClaim(BuildContext context, Auth auth, {required String invoice, required String claim, required String from, required int amountKobo, required String reference}) async {
  final done = await showTkOpenSheet<bool>(
    context,
    (_) => DeclineClaimSheet(auth: auth, invoice: invoice, claim: claim, from: from, amountKobo: amountKobo, reference: reference),
  );
  return done == true;
}

/// "I paid another way" (a person, on their invoice's card): true once the
/// business is told.
Future<bool> openPaidAnotherWay(BuildContext context, Auth auth, {required String chat, required String invoice, required String reference, required int dueKobo, required String business}) async {
  final done = await showTkOpenSheet<bool>(
    context,
    (_) => PaidAnotherWaySheet(auth: auth, chat: chat, invoice: invoice, reference: reference, dueKobo: dueKobo, business: business),
  );
  return done == true;
}

/// The confirm sheet, as drawn: From, Received, How and On (each
/// changeable); money already waiting in To match offered (Use this
/// payment, the default, or Record it apart) so nothing is counted twice;
/// "Count ₦8,000 on INV-0001", and over it what is left and who gets the
/// receipt.
class ConfirmClaimSheet extends StatefulWidget {
  const ConfirmClaimSheet({super.key, required this.auth, required this.invoice, required this.claim, required this.from, this.now});
  final Auth auth;
  final String invoice;
  final String claim;
  final String from;
  final DateTime Function()? now;

  @override
  State<ConfirmClaimSheet> createState() => _ConfirmClaimSheetState();
}

class _ConfirmClaimSheetState extends State<ConfirmClaimSheet> {
  Map<String, dynamic>? _c;
  String? _error;
  bool _busy = false;
  bool _changing = false;
  bool _useWaiting = true;

  /// Where a payment counted already could be this one: it is (nothing
  /// more is counted), or it is another; null until they say.
  bool? _same;
  String _how = 'transfer';
  late DateTime _on;
  final _amount = TextEditingController();

  DateTime get _now => (widget.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _on = _now;
    _amount.addListener(() => setState(() {}));
    unawaited(_load());
  }

  @override
  void dispose() {
    _amount.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = (await widget.auth.transport.send('GET', _invoicePath(widget.invoice, '/claims/${Uri.encodeComponent(widget.claim)}')) as Map).cast<String, dynamic>();
      if (!mounted) return;
      setState(() {
        _c = r;
        _error = null;
        _how = r['how'] as String? ?? 'transfer';
        _amount.text = nairaText((r['amount_kobo'] as num).toInt());
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  int? get _kobo => nairaKobo(_amount.text);

  /// The money waiting is enough for [kobo]: less than it is not that
  /// payment, and is recorded apart.
  bool _covers(int kobo) => ((_waiting?['amount_kobo'] as num?)?.toInt() ?? 0) >= kobo;

  Map<String, dynamic>? get _waiting {
    final w = _c?['waiting'];
    return w is Map ? w.cast<String, dynamic>() : null;
  }

  /// A payment of theirs counted already that could be this one.
  Map<String, dynamic>? get _counted {
    final w = _c?['counted'];
    return w is Map ? w.cast<String, dynamic>() : null;
  }

  Future<void> _pickHow() async {
    final v = await pickOneOf(
      context,
      title: 'How they paid',
      value: _how,
      open: true,
      choices: const [('transfer', 'Transfer', ''), ('cash', 'Cash', ''), ('other', 'Other', '')],
    );
    if (v != null && mounted) setState(() => _how = v);
  }

  Future<void> _pickDay() async {
    final now = _now;
    final d = await showDatePicker(context: context, initialDate: _on, firstDate: now.subtract(const Duration(days: 365)), lastDate: now);
    if (d != null && mounted) setState(() => _on = d);
  }

  String _day(DateTime d) {
    final now = _now;
    final day = '${d.day} ${_months[d.month - 1]}';
    if (d.year == now.year && d.month == now.month && d.day == now.day) return 'Today, $day';
    return d.year == now.year ? day : '$day ${d.year}';
  }

  Future<void> _count() async {
    final c = _c;
    final counted = _counted;
    final same = counted != null && _same == true;
    final kobo = same ? (c?['amount_kobo'] as num?)?.toInt() : _kobo;
    if (c == null || (counted != null && _same == null)) return;
    if (kobo == null || kobo <= 0) return setState(() => _error = 'Say how much came in.');
    final w = _waiting;
    final use = !same && w != null && _useWaiting && _covers(kobo);
    setState(() => (_busy = true, _error = null));
    try {
      final on = _on;
      final r = await widget.auth.transport.send(
        'POST',
        _invoicePath(widget.invoice, '/claims/${Uri.encodeComponent(widget.claim)}/confirm'),
        body: {
          'amount_kobo': kobo,
          'how': same ? c['how'] : _how,
          if (!same) 'paid_on': '${on.year}-${on.month.toString().padLeft(2, '0')}-${on.day.toString().padLeft(2, '0')}',
          if (same) 'same_entry_id': counted['entry_id'] else if (use) 'entry_id': w['entry_id'] else 'apart': true,
        },
      );
      if (!mounted) return;
      showTkToast(
        context,
        r is Map && r['code'] == 'needs_approval'
            ? 'Sent for a second person to approve. Nothing is counted until they do'
            : same
            ? 'Closed: it was counted on ${counted['on_number']} already'
            : 'Counted ${naira(kobo)} on ${c['invoice_number']}',
      );
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = _c;
    if (c == null) {
      return TkFormSheet(
        title: 'Confirm payment',
        fit: true,
        action: 'Count it',
        children: [if (_error != null) TkNotLoaded('Couldn’t load the payment', why: _error!, onTry: _load) else const TkSkeleton(rows: 3, label: 'Loading…')],
      );
    }
    final number = c['invoice_number'] as String? ?? '';
    final left = (c['left_kobo'] as num?)?.toInt() ?? 0;
    // Confirmed already, by a school that has a second person approve it.
    if (c['waits_approval'] == true) {
      return TkFormSheet(
        title: 'Confirm payment',
        crumb: 'On $number',
        fit: true,
        action: 'Close',
        onAction: () => Navigator.of(context).pop(false),
        children: const [TkSheetWords('You confirmed it. It is waiting for a second person to approve, and nothing is counted until they do.')],
      );
    }
    final kobo = _kobo ?? 0;
    final w = _waiting;
    final counted = _counted;
    final same = counted != null && _same == true;
    final after = left - kobo;
    final foot = [
      after > 0 ? '${naira(after)} left after this' : (after == 0 ? 'Paid in full after this' : '${naira(-after)} more than is left: kept as their credit'),
      'a receipt goes to ${widget.from}',
    ].join(' · ');
    Widget change(String what, VoidCallback onTap) => TkInWords(label: 'Change', size: 15, semantics: 'Change $what', onTap: _busy ? null : onTap);
    // What a line is over what it says, its Change at the end.
    Widget line(String icon, String label, String value, [Widget? end]) => TkListRow(
      title: value,
      over: label,
      titleLines: 3,
      icon: icon,
      chevron: false,
      merge: false,
      trailing: end,
    );
    return TkFormSheet(
      title: 'Confirm payment',
      crumb: 'Counted on $number · ${naira(left)} to pay',
      fit: true,
      action: _busy
          ? 'Counting…'
          : same
          ? 'Close it: counted already'
          : (kobo > 0 ? 'Count ${naira(kobo)} on $number' : 'Count it'),
      onAction: _busy || (counted != null && _same == null) ? null : _count,
      foot: same
          ? 'Nothing more is counted, and no new receipt goes out'
          : counted != null && _same == null
          ? 'Say which payment it is first'
          : foot,
      children: [
        const SizedBox(height: 0),
        if (counted != null) _CountedNote(counted: counted, same: _same, onPick: (v) => setState(() => _same = v), now: _now),
        if (!same) tkOnLine(
          _changing
              ? TkKitField(
                  label: 'Received',
                  child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 38, autofocus: true),
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text('Received', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        Expanded(
                          child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(naira(kobo), maxLines: 1, style: tkOpenFigure(size: 38, color: t.text))),
                        ),
                        const SizedBox(width: 10),
                        Padding(padding: const EdgeInsets.only(top: 18, bottom: 6), child: change('what was received', () => setState(() => _changing = true))),
                      ],
                    ),
                  ],
                ),
        ),
        if (!same) TkSection(
          inset: 48,
          children: [
            line('b-person', 'From', widget.from),
            line(_how == 'cash' ? 'b-cash' : 'b-bank', 'How', claimHowTitle(_how), change('how they paid', _pickHow)),
            line('b-calendar', 'On', _day(_on), change('the day', _pickDay)),
          ],
        ),
        if (w != null && !same) _WaitingNote(waiting: w, from: widget.from, use: _useWaiting && _covers(kobo), short: _covers(kobo) ? null : kobo, onPick: (v) => setState(() => _useWaiting = v), now: _now),
        if ((c['note'] as String? ?? '').isNotEmpty) TkQuiet('“${c['note']}”'),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// When money came, in a line: "today, 13:40", "14 Nov".
String _cameWhen(Map<String, dynamic> money, DateTime now) {
  final at = DateTime.tryParse(money['received_at'] as String? ?? '')?.toLocal();
  if (at == null) return '';
  return at.year == now.year && at.month == now.month && at.day == now.day
      ? 'today, ${at.hour.toString().padLeft(2, '0')}:${at.minute.toString().padLeft(2, '0')}'
      : '${at.day} ${_months[at.month - 1]}';
}

/// A payment of theirs counted already that could be the one they say they
/// made: what it is, and which it is asked, nothing chosen for them, so the
/// same money is never counted twice.
class _CountedNote extends StatelessWidget {
  const _CountedNote({required this.counted, required this.same, required this.onPick, required this.now});
  final Map<String, dynamic> counted;
  final bool? same;
  final ValueChanged<bool> onPick;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final when = _cameWhen(counted, now);
    final by = counted['by_name'] as String? ?? '';
    Widget way(bool v, String words) => same == v
        ? TkSmallButton(label: words, primary: true, roomy: true, semantics: '$words, chosen', onPressed: () => onPick(v))
        : TkInWords(label: words, size: 15, semantics: words, room: const EdgeInsets.symmetric(vertical: 10), onTap: () => onPick(v));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const TkOpenLine(dashed: true),
        TkListRow(
          title: '${naira((counted['on_kobo'] as num).toInt())} was counted on ${counted['on_number']} already',
          titleLines: 3,
          sub: [if (by.isNotEmpty && by != 'Taskiem') 'By $by', if (when.isNotEmpty) when, 'Is it this payment?'].join(' · '),
          subLines: 3,
          icon: 'b-money-in',
          chevron: false,
          merge: false,
        ),
        Padding(
          padding: EdgeInsets.fromLTRB(MediaQuery.sizeOf(context).width < 385 ? 4 : 52, 2, 0, 16),
          child: Wrap(spacing: 10, runSpacing: 10, crossAxisAlignment: WrapCrossAlignment.center, children: [way(true, 'It’s the same payment'), way(false, 'It’s another payment')]),
        ),
        const TkOpenLine(dashed: true),
      ],
    );
  }
}

/// Money already in To match that could be this payment: where and when
/// it came, and the choice to use it or record this apart.
class _WaitingNote extends StatelessWidget {
  const _WaitingNote({required this.waiting, required this.from, required this.use, this.short, required this.onPick, required this.now});
  final Map<String, dynamic> waiting;
  final String from;
  final bool use;

  /// What is being counted, when the money waiting is less than it: it
  /// cannot be used, and why is said.
  final int? short;
  final ValueChanged<bool> onPick;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final when = _cameWhen(waiting, now);
    final channel = (waiting['channel'] as String? ?? '').split('/').first;
    final into = channel.isEmpty || channel == 'cash' || channel == 'bank' || channel == 'upload' ? ' in' : ' into ${_bankName(channel)}';
    final title = '${naira((waiting['amount_kobo'] as num).toInt())} came$into${when.isEmpty ? '' : ' $when'}';
    final named = waiting['name_matches'] == true ? 'From $from, waiting in To match.' : 'Waiting in To match.';
    // The one chosen filled, the other in words.
    Widget way(bool v, String words) => use == v
        ? TkSmallButton(label: words, primary: true, roomy: true, semantics: '$words, chosen', onPressed: () => onPick(v))
        : TkInWords(label: words, size: 15, semantics: words, room: const EdgeInsets.symmetric(vertical: 10), onTap: v && short != null ? null : () => onPick(v));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const TkOpenLine(dashed: true),
        TkListRow(
          title: title,
          titleLines: 3,
          sub: short == null ? '$named Counting it is the same money, not twice.' : '$named It is less than ${naira(short!)}, so this is recorded apart. To use it, change what was received.',
          subLines: 6,
          icon: 'b-money-in',
          chevron: false,
          merge: false,
        ),
        // Under the words; on a narrow phone from the page's edge, so both
        // stay on one line, in sight.
        Padding(
          padding: EdgeInsets.fromLTRB(MediaQuery.sizeOf(context).width < 385 ? 4 : 52, 2, 0, 16),
          child: Wrap(spacing: 10, runSpacing: 10, crossAxisAlignment: WrapCrossAlignment.center, children: [way(true, 'Use this payment'), way(false, 'Record it apart')]),
        ),
        const TkOpenLine(dashed: true),
      ],
    );
  }
}

/// A bank's name from a money log channel ("gtbank" → GTBank).
String _bankName(String key) => switch (key) {
  'gtbank' => 'GTBank',
  'uba' => 'UBA',
  'fcmb' => 'FCMB',
  'opay' => 'OPay',
  'iswallet' => 'your Taskiem wallet',
  _ => key.isEmpty ? key : key[0].toUpperCase() + key.substring(1),
};

/// "I didn't get it": the words they get, changeable; Send posts them in
/// the chat. Nothing is counted.
class DeclineClaimSheet extends StatefulWidget {
  const DeclineClaimSheet({super.key, required this.auth, required this.invoice, required this.claim, required this.from, required this.amountKobo, required this.reference});
  final Auth auth;
  final String invoice;
  final String claim;
  final String from;
  final int amountKobo;
  final String reference;

  @override
  State<DeclineClaimSheet> createState() => _DeclineClaimSheetState();
}

class _DeclineClaimSheetState extends State<DeclineClaimSheet> {
  late final _words = TextEditingController(text: 'We haven’t received ${naira(widget.amountKobo)} for ${widget.reference} yet. Please send the transfer receipt.');
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _words.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final words = _words.text.trim();
    if (words.isEmpty) return setState(() => _error = 'Say what to tell them.');
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.transport.send('POST', _invoicePath(widget.invoice, '/claims/${Uri.encodeComponent(widget.claim)}/decline'), body: {'words': words});
      if (!mounted) return;
      showTkToast(context, r is Map && r['told'] == false ? 'Marked not received, but no message reached ${widget.from}. Tell them yourself.' : 'Told ${widget.from}');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    return TkFormSheet(
      title: 'You didn’t get ${naira(widget.amountKobo)}?',
      sub: '${widget.from} is told in this chat. Nothing is counted.',
      fit: true,
      action: _busy ? 'Sending…' : 'Send',
      onAction: _busy ? null : _send,
      children: [
        const SizedBox(height: 0),
        tkOnLine(TkKitField(label: 'What they get', hint: 'You can change these words', child: TkTextBox(controller: _words, lines: 3, max: 1000))),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}

/// "I paid another way" (a person): how much (what is due unless changed),
/// how, and a note; the business gets a "Paid, they say" card to confirm.
class PaidAnotherWaySheet extends StatefulWidget {
  const PaidAnotherWaySheet({super.key, required this.auth, required this.chat, required this.invoice, required this.reference, required this.dueKobo, required this.business});
  final Auth auth;
  final String chat;
  final String invoice;
  final String reference;
  final int dueKobo;
  final String business;

  @override
  State<PaidAnotherWaySheet> createState() => _PaidAnotherWaySheetState();
}

class _PaidAnotherWaySheetState extends State<PaidAnotherWaySheet> {
  late final _amount = TextEditingController(text: nairaText(widget.dueKobo));
  final _note = TextEditingController();
  final _client = uuid4();
  String _how = 'transfer';
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final kobo = nairaKobo(_amount.text);
    if (kobo == null || kobo <= 0) return setState(() => _error = 'Say how much you paid.');
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send(
        'POST',
        '/v1/me/chats/${Uri.encodeComponent(widget.chat)}/invoices/${Uri.encodeComponent(widget.invoice)}/declare',
        body: {'amount_kobo': kobo, 'how': _how, if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(), 'client_id': _client},
      );
      if (!mounted) return;
      showTkToast(context, 'Told ${widget.business}');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    return TkFormSheet(
      title: 'I paid another way',
      fit: true,
      crumb: '${widget.reference} · ${naira(widget.dueKobo)} to pay',
      action: _busy ? 'Sending…' : 'Tell ${widget.business}',
      onAction: _busy ? null : _send,
      foot: 'It counts once ${widget.business} confirms it',
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'How much you paid', child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31)),
            TkChoiceChips<String>(label: 'How', chips: const [('transfer', 'Transfer'), ('cash', 'Cash'), ('other', 'Other')], on: _how, onPick: (v) => setState(() => _how = v)),
            TkKitField(label: 'Note (optional)', child: TkTextBox(controller: _note, lines: 2, max: 500, grip: false, hint: 'Paid at the shop')),
          ],
        ),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }
}
