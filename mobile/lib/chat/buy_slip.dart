// Orders to other businesses in the Taskiem chat, as paper slips (docs/spec/
// business-links.md §16.13, "In the Taskiem chat"; drawn 28 December 2026):
// one just written, by typing or by voice, with how it is paid and Send
// order; several, one for each business; one from a business not connected
// yet, at its shop's prices; which of several businesses was meant; and one
// the seller accepted, to pay. The orders are read as they stand
// (TaskiemMessage.purchase), so an answered slip turns, where it lies, to
// what became of it.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart' show TkPress;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show tkInitials;
import '../kit/motion.dart' show tkStill;
import '../kit/slip.dart';
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'bill_pay_now.dart' show approversWords;
import 'order_pay.dart' show OrderToPay, askHowToPay, payOrder;
import 'order_pay_words.dart';
import 'purchases_page.dart' show openPurchase;
import 'voice_note_card.dart' show HeardNote, HeardQuote;
import 'words.dart' show clock, naira;

/// "10 × Rice, 25kg bag": a line as a slip lists it.
String _line(PurchaseLine l) => '${l.quantity} × ${l.item}';

/// An order's lines on one line: the first two, and how many more.
String buyLines(PurchaseOrder o) {
  final n = o.lines.length;
  return [...o.lines.take(n == 3 ? 3 : 2).map(_line), if (n > 3) '${n - 2} more'].join(', ');
}

/// How an order not sent yet is paid, where nothing is asked; "" when it is
/// not known (a supplier not on Taskiem).
String _unasked(PurchaseOrder o) => switch (o.payWays) {
  PurchaseOrderPayWays(now: true) => 'You pay once they accept',
  PurchaseOrderPayWays(:final later?) => 'You pay ${laterIn(later.termsDays)}',
  _ => '',
};

/// How one sent is paid.
String _sentPays(TaskiemPurchaseOrder o) {
  if (o.order.pay != null) return 'You pay once they accept';
  final later = o.order.later;
  return later == null || later.notGiven == true || o.businessLink == null ? '' : 'You pay ${laterIn(later.termsDays)}';
}

/// Whether the person chooses how it is paid: now, or later on the terms the
/// seller gives.
bool _choice(PurchaseOrder o) => o.payWays?.now == true && o.payWays?.later != null;

/// Which reorder of a ready-made tool's: "this morning’s reorder".
String reorderOfDay(DateTime at, DateTime now) {
  final a = at.toLocal(), n = now.toLocal();
  final days = DateTime.utc(n.year, n.month, n.day).difference(DateTime.utc(a.year, a.month, a.day)).inDays;
  return switch (days) { 0 => a.hour < 12 ? 'this morning’s reorder' : 'today’s reorder', 1 => 'yesterday’s reorder', _ => 'your reorder' };
}

/// What Send order sends back for [m]'s slip: its question, and how each
/// order is paid where that is asked, [later] the ones to pay later. Typing
/// yes with the slip waiting says the same (TaskiemData.say).
String sendReply(TaskiemMessage m, Set<String> later) {
  final p = m.purchase!;
  final how = [for (final o in p.orders ?? const <TaskiemPurchaseOrder>[]) _choice(o.order) ? (later.contains(o.order.id) ? 'later' : 'now') : '-'];
  // Nothing was asked: each is paid the one way it can be.
  return how.every((h) => h == '-') ? p.answer! : '${p.answer}:${how.join(',')}';
}

class BuySlip extends StatefulWidget {
  const BuySlip({super.key, required this.auth, required this.m, required this.now, this.busy = false, required this.later, required this.onAnswer, required this.onDone});
  final Auth auth;
  final TaskiemMessage m;
  final DateTime now;

  /// The orders to pay later, by their ids, as chosen here: the chat's, to
  /// last while the slip is scrolled out of sight.
  final Set<String> later;

  /// Something is being said already: nothing is pressed meanwhile.
  final bool busy;

  /// The slip answered (what it sends back): done once the chat has what
  /// became of it.
  final Future<void> Function(String reply) onAnswer;

  /// Something was done elsewhere (paid, or its page seen): read again.
  final Future<void> Function() onDone;

  @override
  State<BuySlip> createState() => _BuySlipState();
}

class _BuySlipState extends State<BuySlip> {
  TaskiemPurchase get _p => widget.m.purchase!;
  List<TaskiemPurchaseOrder> get _orders => _p.orders ?? const [];

  Set<String> get _later => widget.later;

  /// What was pressed, while it is answered; the business picked.
  String? _sent;
  bool _paying = false;

  bool get _off => widget.busy || _sent != null || _paying;

  Future<void> _answer(String reply) async {
    if (_off) return;
    setState(() => _sent = reply);
    try {
      await widget.onAnswer(reply);
    } finally {
      if (mounted) setState(() => _sent = null);
    }
  }

  void _send() => unawaited(_answer(sendReply(widget.m, _later)));

  Future<void> _view(PurchaseOrder o) async {
    await openPurchase(context, widget.auth, o.id);
    if (mounted) await widget.onDone();
  }

  Future<void> _pay(PurchaseOrder o, String way) async {
    if (_off) return;
    setState(() => _paying = true);
    final OrderToPay order = (id: o.id, reference: o.reference, seller: o.supplier, kobo: o.totalKobo, by: o.pay?.by, bill: o.pay?.bill);
    try {
      if (await payOrder(context, auth: widget.auth, order: order, start: way)) await widget.onDone();
    } finally {
      if (mounted) setState(() => _paying = false);
    }
  }

  Future<void> _pick(PurchaseOrder o) async {
    final later = await askHowToPay(context, title: 'How will you pay?', sub: '${naira(o.totalKobo)} to ${o.supplier}', ways: o.payWays!, total: o.totalKobo, seller: o.supplier, later: _later.contains(o.id));
    if (later != null && mounted) setState(() => later ? _later.add(o.id) : _later.remove(o.id));
  }

  Widget get _time => Text(clock(widget.m.createdAt), style: tkText(size: 12.5, lineHeight: 1.3, color: TkTheme.tokens(context).muted));

  Widget _words(List<String> lines, {double top = 7}) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: EdgeInsets.only(top: top),
      child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: [for (final l in lines) if (l.isNotEmpty) Text(l, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))]),
    );
  }

  TkSlipAnswer _open(PurchaseOrder o, [String label = 'View order']) => slipAnswer(label, () => unawaited(_view(o)), said: 'View order ${o.reference}', quiet: true);

  /// Orders just written, waiting for Send.
  (List<Widget>, Widget) _asked() {
    final many = _orders.length > 1;
    final send = many ? (_orders.length == 2 ? 'Send both' : 'Send all ${_orders.length}') : 'Send order';
    final sending = _sent != null && _sent != 'cancel';
    final foot = TkSlipFoot(
      answers: [
        slipAnswer(_sent == 'cancel' ? 'Cancelling…' : 'Cancel', _off ? null : () => unawaited(_answer('cancel')), quiet: true, said: many ? 'Cancel these orders' : 'Cancel ${_orders.first.order.reference}'),
        slipAnswer(sending ? 'Sending…' : send, _off ? null : _send, said: many ? '$send orders' : 'Send order ${_orders.first.order.reference}'),
      ],
    );
    return (many ? _several(asked: true) : _one(_orders.first), foot);
  }

  List<Widget> _one(TaskiemPurchaseOrder x) {
    final o = x.order;
    final pays = _unasked(o);
    final stranger = x.businessLink != null && !x.connected;
    final pickup = o.fulfilment == 'pickup' ? (o.pickupPlace ?? '') : '';
    final where = [
      if (!stranger && !_choice(o) && pays.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: TkSlipSays('b-wallet', pays, size: 14)),
      if (pickup.isNotEmpty)
        Padding(padding: const EdgeInsets.only(top: 5), child: TkSlipSays('b-pin', 'Pick up from $pickup', size: 14))
      else if ((x.deliverTo ?? '').isNotEmpty)
        Padding(padding: const EdgeInsets.only(top: 5), child: TkSlipSays('b-pin', 'To ${x.deliverTo}', size: 14)),
    ];
    return [
      TkSlipTop(label: 'Order to ${o.supplier}', time: _time, figure: o.totalKobo > 0 ? naira(o.totalKobo) : '', title: o.totalKobo > 0 ? '' : 'No price yet'),
      _words([o.reference]),
      const SizedBox(height: 4),
      for (final l in o.lines) TkSlipLine(_line(l), l.costKobo > 0 ? naira(l.quantity * l.costKobo) : 'No price'),
      if ((o.deliveryKobo ?? 0) > 0) TkSlipLine((o.zone ?? '').isEmpty ? 'Delivery' : 'Delivery · ${o.zone}', naira(o.deliveryKobo!)),
      if ((o.note ?? '').isNotEmpty) _words(['“${o.note}”'], top: 5),
      if (stranger || _choice(o) || where.isNotEmpty) const TkSlipRule(),
      if (stranger) ..._stranger(x),
      if (_choice(o)) ...[
        const SizedBox(height: 4),
        BuyHow(ways: o.payWays!, total: o.totalKobo, seller: o.supplier, later: _later.contains(o.id), onLater: _off ? null : (v) => setState(() => v ? _later.add(o.id) : _later.remove(o.id))),
      ],
      ...where,
    ];
  }

  /// A business not connected yet: who it is, and what ordering from its
  /// shop means.
  List<Widget> _stranger(TaskiemPurchaseOrder x) {
    final t = TkTheme.tokens(context);
    final about = [x.category ?? '', x.area ?? ''].where((s) => s.isNotEmpty).join(' · ');
    return [
      const SizedBox(height: 5),
      Row(
        children: [
          ExcludeSemantics(child: TkFace(tkInitials(x.order.supplier), size: 38, name: x.order.supplier)),
          const SizedBox(width: 11),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('You are not connected yet', style: tkText(size: 15, weight: 600, lineHeight: 1.3, color: t.text)),
                if (about.isNotEmpty) Text(about, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
        ],
      ),
      _words(const ['Shop prices, paid once they accept. They see your business’s name and this order, and a chat with them opens.']),
    ];
  }

  /// Several orders, one for each business: each with how it is paid, and,
  /// once sent, where it stands if they differ.
  List<Widget> _several({required bool asked, String stamp = '', TkStampTone tone = TkStampTone.good, bool same = true}) => [
    TkSlipTop(label: '${_orders.length} orders, one for each business', time: _time, figure: naira(_orders.fold(0, (n, x) => n + x.order.totalKobo)), stamp: stamp, tone: tone),
    for (final x in _orders) ...[
      const TkSlipRule(),
      BuyFrom(name: x.order.supplier, line: '${x.order.reference} · ${buyLines(x.order)}', kobo: x.order.totalKobo),
      const SizedBox(height: 3),
      if (asked && _choice(x.order))
        TkSlipPick(
          label: 'You pay',
          value: _later.contains(x.order.id) ? _capital(laterIn(x.order.payWays!.later!.termsDays)) : 'Now, once they accept',
          onTap: _off ? null : () => unawaited(_pick(x.order)),
        )
      else
        for (final w in [asked ? _unasked(x.order) : _stands(x, same)]) if (w.isNotEmpty) TkSlipSmall(w, size: 14),
      if (asked && x.businessLink != null && !x.connected) const TkSlipSmall('Not connected yet: at their shop’s prices, and a chat with them opens', size: 14),
    ],
    const SizedBox(height: 4),
  ];

  static String _capital(String s) => '${s[0].toUpperCase()}${s.substring(1)}';

  /// Where one of several sent stands, in words.
  String _stands(TaskiemPurchaseOrder x, bool same) => switch (x.state) {
    'drafted' => 'Not sent',
    'declined' => 'They declined it',
    'cancelled' => 'Cancelled. Nobody owes anything',
    _ => [if (!same) 'Sent', _sentPays(x)].where((w) => w.isNotEmpty).join('. '),
  };

  static (String, TkStampTone) _stamp(String state) => switch (state) {
    'drafted' => ('Not sent', TkStampTone.quiet),
    'declined' => ('Declined', TkStampTone.bad),
    'cancelled' => ('Cancelled', TkStampTone.quiet),
    // Accepted or paid since: the slip after it tells of that.
    _ => ('Sent', TkStampTone.good),
  };

  /// Answered: sent, or left, and what became of it.
  (List<Widget>, Widget) _answered() {
    final stamps = {for (final x in _orders) _stamp(x.state)};
    final same = stamps.length == 1;
    if (_orders.length > 1) {
      return (
        _several(asked: false, same: same, stamp: same ? stamps.first.$1 : '', tone: stamps.first.$2),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final (i, x) in _orders.indexed) ...[
              if (i > 0) Container(height: 1, color: TkPaperLook.of(context).rule),
              TkSlipMore(_open(x.order, 'View ${x.order.reference}')),
            ],
          ],
        ),
      );
    }
    final x = _orders.first, o = x.order;
    final (stamp, tone) = stamps.first;
    final words = switch (x.state) {
      'drafted' => '',
      'declined' => (o.sellerNote ?? '').isEmpty ? 'They declined it' : 'They declined it: “${o.sellerNote}”',
      'cancelled' => 'Nobody owes anything',
      _ => _sentPays(x),
    };
    return (
      [
        TkSlipTop(label: 'Order to ${o.supplier}', time: _time, figure: o.totalKobo > 0 ? naira(o.totalKobo) : '', title: o.totalKobo > 0 ? '' : 'No price yet', stamp: stamp, tone: tone),
        _words(['${o.reference} · ${buyLines(o)}', words]),
      ],
      TkSlipFoot(answers: [_open(o)]),
    );
  }

  /// One the seller accepted: to pay, or who is asked to; then paid, or over.
  (List<Widget>, Widget) _toPay() {
    final x = _orders.first, o = x.order;
    final pay = o.pay;
    final by = pay?.by == null ? '' : byWords(pay!.by!, widget.now);
    final asked = x.asked ?? const <String>[];
    final refund = pay?.refund;
    final what = (x.orderedBy ?? '').isNotEmpty
        ? '${x.orderedBy} ordered ${buyLines(o)}'
        : x.reorder == true
        ? 'They accepted ${reorderOfDay(o.createdAt, widget.now)}'
        : 'They accepted it';
    final due = x.state == 'to_pay';
    final (String, TkStampTone, List<String>) s = switch (x.state) {
      'to_pay' => (
        'To pay',
        TkStampTone.warn,
        [
          what,
          if (x.mayPay)
            by.isEmpty ? '' : 'Pay by $by, or it cancels itself'
          else
            '${asked.isEmpty ? 'Someone who can pay' : approversWords(asked)} ${asked.length > 1 ? 'are' : 'is'} asked to pay${by.isEmpty ? '' : ', by $by'}',
        ],
      ),
      'paid' => ('Paid', TkStampTone.good, ['${o.reference} · ${buyLines(o)}', 'Paid${_from(pay)}. They are preparing it']),
      _ => (
        'Cancelled',
        TkStampTone.quiet,
        [
          if (pay?.unpaid == true) 'It was not paid in time' else 'It is cancelled',
          if (refund != null) refundLine(refund, seller: false, other: o.supplier, now: widget.now) else if (pay?.paidAt == null) 'Nobody owes anything',
        ],
      ),
    };
    final tail = '${naira(o.totalKobo)}, ${o.reference}';
    return (
      [
        TkSlipTop(label: 'Order to ${o.supplier}', time: _time, figure: naira(o.totalKobo), stamp: s.$1, tone: s.$2),
        _words(s.$3),
      ],
      due && x.mayPay
          ? TkSlipFoot(
              answers: [
                slipAnswer('Pay by transfer', _off ? null : () => unawaited(_pay(o, 'transfer')), said: 'Pay by transfer, $tail'),
                slipAnswer('Pay from wallet', _off ? null : () => unawaited(_pay(o, 'wallet')), said: 'Pay from wallet, $tail'),
              ],
              more: _open(o),
              spacing: 9,
            )
          : TkSlipFoot(answers: [_open(o)]),
    );
  }

  static String _from(OrderPay? p) {
    final how = p == null ? '' : paidHowWords(p);
    return how.isEmpty ? '' : ' $how';
  }

  /// Which of several businesses was meant: each a strip to tear off.
  Widget _which() {
    final title = widget.m.text.split('\n').first.trim();
    final name = RegExp(r'^Which (.+)\?$').firstMatch(title)?[1];
    final shops = _p.shops ?? const [];
    return TkSlip(
      stripsLabel: 'Businesses',
      strips: [
        for (final s in shops)
          TkSlipChoice(
            label: s.name,
            end: s.area ?? '',
            semantics: [s.name, s.area ?? ''].where((w) => w.isNotEmpty).join(', '),
            chosen: _sent != null && _sent == s.id,
            onTap: _off || s.id == null ? null : () => unawaited(_answer(s.id!)),
          ),
      ],
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ?_heard,
          TkSlipTop(label: name == null ? 'Your order' : 'Order to $name', time: _time, title: title, big: true),
          const SizedBox(height: 2),
        ],
      ),
    );
  }

  Widget? get _heard => widget.m.heard == null ? null : Padding(padding: const EdgeInsets.only(bottom: 4), child: HeardQuote(heard: widget.m.heard!));

  @override
  Widget build(BuildContext context) {
    if (_p.kind == 'which') return TkSlipFrame(child: TkSlipGrow(child: _which()));
    final asked = _p.kind == 'confirm' && _p.answer != null;
    final (body, foot) = _p.kind == 'pay' ? _toPay() : (asked ? _asked() : _answered());
    final heard = widget.m.heard;
    return TkSlipFrame(
      child: Semantics(
        container: true,
        explicitChildNodes: true,
        child: TkSlipGrow(
          child: TkSlip(
            under: foot,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                ?_heard,
                ...body,
                // Beta: worth a look while it can still be left.
                if (heard != null && asked) HeardNote(heard: heard),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A business and what is ordered from it, with what that comes to, among
/// several on one slip.
class BuyFrom extends StatelessWidget {
  const BuyFrom({super.key, required this.name, required this.line, required this.kobo});
  final String name, line;
  final int kobo;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(name, style: tkText(size: 16, weight: 620, lineHeight: 1.3, color: t.text)),
                if (line.isNotEmpty) Text(line, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
              ],
            ),
          ),
          const SizedBox(width: 10),
          Text(naira(kobo), style: tkText(size: 16, weight: 700, lineHeight: 1.3, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
        ],
      ),
    );
  }
}

/// Pay now or Pay later on a slip: two rings, the one chosen ticked.
class BuyHow extends StatelessWidget {
  const BuyHow({super.key, required this.ways, required this.total, required this.seller, required this.later, required this.onLater});
  final PurchaseOrderPayWays ways;
  final int total;
  final String seller;
  final bool later;
  final ValueChanged<bool>? onLater;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      _BuyRing(on: !later, title: 'Pay now', sub: payNowHint, onTap: onLater == null ? null : () => onLater!(false)),
      _BuyRing(on: later, title: 'Pay later', sub: payLaterHint(waysLater(ways)!, total, seller, short: true), onTap: onLater == null ? null : () => onLater!(true)),
    ],
  );
}

class _BuyRing extends StatelessWidget {
  const _BuyRing({required this.on, required this.title, required this.sub, required this.onTap});
  final bool on;
  final String title, sub;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final p = TkPaperLook.of(context);
    final still = tkStill(context);
    return Semantics(
      container: true,
      inMutuallyExclusiveGroup: true,
      checked: on,
      enabled: onTap != null,
      label: '$title. $sub',
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.98,
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 48),
          padding: const EdgeInsets.symmetric(vertical: 6),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              AnimatedContainer(
                duration: still ? Duration.zero : const Duration(milliseconds: 200),
                curve: Tk.ease,
                margin: const EdgeInsets.only(top: 1),
                width: 20,
                height: 20,
                decoration: BoxDecoration(
                  shape: BoxShape.circle,
                  color: p.good.withValues(alpha: on ? 1 : 0),
                  border: Border.all(color: on ? p.good : t.muted.withValues(alpha: .55), width: 1.5),
                ),
                child: AnimatedScale(
                  duration: still ? Duration.zero : const Duration(milliseconds: 320),
                  curve: on ? Tk.springBounce : Tk.ease,
                  scale: on ? 1 : 0,
                  child: Center(child: TkIcon('b-check', size: 13, stroke: 3, color: p.paper)),
                ),
              ),
              const SizedBox(width: 11),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: tkText(size: 15, weight: on ? 620 : 500, lineHeight: 1.35, color: t.text)),
                    Text(sub, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
