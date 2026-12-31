// The approval card of the Taskiem chat (docs/spec/mobile-app-look.md, "The
// approval card"; drawn 11 December 2026): an approval request sent on a
// chat app, drawn as what it asks in place of its raw words: "Approve this
// order?" with its kind, the order's reference and customer, where it came
// from, the order's lines with a bold total, facts in words ("Not paid
// yet", "Only you can approve", "Expires tomorrow 19:59", in Lagos time),
// then Reject and Approve (POST /v1/approvals/{run}/{step}); once decided,
// "You approved this" in their place and its stamp. An approval of
// anything else shows what it is about as label and value rows
// (subjectWords). A torn receipt (kit/slip.dart, 26 December 2026).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/slip.dart';
import '../theme/look.dart' show TkPaperLook;
import '../theme/theme.dart';
import 'buy_slip.dart' show BuyFrom;
import 'alerts.dart' show subjectWords;
import 'approve.dart' show decideApprovalAt;
import 'order_pay_words.dart' show laterIn;
import 'words.dart' show clock, naira;

/// Lagos keeps West Africa Time all year: UTC+1, no summer time.
DateTime _lagos(DateTime d) => d.toUtc().add(const Duration(hours: 1));

const _weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

String _pad(int n) => n.toString().padLeft(2, '0');

/// When an approval expires, in Lagos time, its day in words: "today
/// 19:59", "tomorrow 19:59", "Friday 19:59" within the week, else "20 Dec
/// 19:59".
String expiresWords(DateTime at, DateTime now) {
  final a = _lagos(at);
  final n = _lagos(now);
  final days = DateTime.utc(a.year, a.month, a.day).difference(DateTime.utc(n.year, n.month, n.day)).inDays;
  final time = '${_pad(a.hour)}:${_pad(a.minute)}';
  final day = switch (days) {
    0 => 'today',
    1 => 'tomorrow',
    > 1 && < 7 => _weekdays[a.weekday - 1],
    _ => '${a.day} ${_months[a.month - 1]}',
  };
  return '$day $time';
}

/// Where a request came from: "on Telegram"; nothing for the web.
String _onChannel(String channel) => switch (channel) {
  'telegram' => ' on Telegram',
  'whatsapp' => ' on WhatsApp',
  'slack' => ' on Slack',
  _ => '',
};

/// An order's line as the card lists it: "1 × Phone case", "Hall, 2 days".
String orderLineWords(TaskiemApprovalOrderLinesItem l) {
  final unit = l.unit ?? '';
  if (unit.isNotEmpty) return '${l.name}, ${l.quantity} $unit${l.quantity == 1 ? '' : 's'}';
  return '${l.quantity} × ${l.name}';
}

/// A date as the request has it (2026-12-20), as people write it.
String _day(String v) {
  final d = RegExp(r'^\d{4}-\d{2}-\d{2}$').hasMatch(v) ? DateTime.tryParse(v) : null;
  return d == null ? v : '${d.day} ${_months[d.month - 1]} ${d.year}';
}

/// How a supplier's order among automatic reorders is paid: "Pay later: 14
/// days, ₦620,000 left", "You pay once they accept".
String reorderPays(TaskiemApprovalReorderOrdersItem o) {
  final days = o.termsDays ?? 0;
  if (o.pay == 'now') return 'You pay once they accept';
  if (o.pay != 'later') return '';
  final terms = [if (days > 0) days == 1 ? '1 day' : '$days days', if (o.leftKobo != null) '${naira(o.leftKobo!)} left'].join(', ');
  return terms.isEmpty ? 'Pay later' : 'Pay later: $terms';
}

/// What became of one, once decided: "sent, paid in 14 days".
String reorderStands(TaskiemApprovalReorderOrdersItem o, {required bool approved}) {
  if (!approved) return 'not sent, ${naira(o.totalKobo)}';
  final pays = o.pay == 'now' ? ', paid once they accept' : (o.pay == 'later' ? ', paid ${laterIn(o.termsDays).replaceFirst('later, ', '')}' : '');
  return switch (o.status) {
    'declined' => 'they declined it',
    'cancelled' => 'cancelled',
    null => 'going now$pays',
    'drafted' => 'waits for a second person to send it',
    _ => 'sent$pays',
  };
}

class ApprovalChatCard extends StatefulWidget {
  const ApprovalChatCard({super.key, required this.auth, required this.m, required this.now, this.onDone});

  /// Decided here: read again, for what becomes of it (the orders sent).
  final Future<void> Function()? onDone;
  final Auth auth;
  final TaskiemMessage m;
  final DateTime now;

  @override
  State<ApprovalChatCard> createState() => _ApprovalChatCardState();
}

class _ApprovalChatCardState extends State<ApprovalChatCard> {
  /// Decided here: approved or rejected, until the chat is read again.
  String? _decided;
  String? _busy;
  Timer? _later;

  @override
  void dispose() {
    _later?.cancel();
    super.dispose();
  }

  TaskiemApproval get _a => widget.m.approval!;

  Future<void> _decide(String decision) async {
    if (_busy != null) return;
    setState(() => _busy = decision);
    final a = _a;
    try {
      Map<String, dynamic>? passkey;
      // A confirmation asked for: the phone's passkey, where it has one.
      if (a.stepUp != null) {
        if (!await passkeys.available()) throw const _NeedsMore();
        passkey = await passkeyProof(widget.auth, 'approval.decide', '${a.runId}/${a.stepId}/$decision');
      }
      await decideApprovalAt(widget.auth, a.runId, a.stepId, decision, passkey: passkey);
      if (mounted) setState(() => _decided = decision);
      // Its orders go out in a moment: said once they have.
      if (a.reorder != null && widget.onDone != null) _later = Timer(const Duration(seconds: 4), () => unawaited(widget.onDone!()));
    } on _NeedsMore {
      if (mounted) showTkToast(context, 'This needs a code from your authenticator app. Decide it on the web, in Approvals.', error: true);
    } on PasskeyCancelled {
      // Closed the passkey sheet: it waits.
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.body['step_up'] is String ? 'This needs your passkey or a code. Decide it on the web, in Approvals.' : e.message, error: true);
    } on Offline {
      if (mounted) showTkToast(context, 'You’re offline. Try again when you’re back online.', error: true);
    } finally {
      if (mounted) setState(() => _busy = null);
    }
  }

  TkSlipAnswers get _answers => TkSlipAnswers([
    slipAnswer(_busy == 'rejected' ? 'Rejecting…' : 'Reject', _busy == null ? () => unawaited(_decide('rejected')) : null, quiet: true),
    slipAnswer(_busy == 'approved' ? 'Approving…' : 'Approve', _busy == null ? () => unawaited(_decide('approved')) : null),
  ]);

  /// Automatic reorders (business-links.md §16.13; drawn 28 December 2026):
  /// each supplier's order and how it is paid, before it is approved; then
  /// what became of each, a line each.
  Widget _reorder(BuildContext context, TaskiemApprovalReorder r) {
    final t = TkTheme.tokens(context);
    final paper = TkPaperLook.of(context);
    final a = _a;
    final state = _decided ?? a.state;
    final n = r.orders.length;
    final when = r.when ?? a.workflow;
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    final missing = r.notListed ?? '';
    final time = Text(clock(widget.m.createdAt), style: tkText(size: 11.5, lineHeight: 1.6, color: t.muted));
    final List<Widget> body;
    if (state == 'open') {
      body = [
        TkSlipLabel(n == 1 ? 'Approve this order?' : 'Approve these orders?', when),
        TkSlipHead(figure: naira(r.totalKobo), line: 'Reorder from your suppliers · ${r.items} low ${r.items == 1 ? 'item' : 'items'}'),
        for (final o in r.orders) ...[
          const TkSlipRule(),
          BuyFrom(name: o.business, line: [for (final l in o.lines) '${l.quantity} × ${l.name}'].join('\n'), kobo: o.totalKobo),
          if (reorderPays(o) case final w when w.isNotEmpty) ...[const SizedBox(height: 3), TkSlipSmall(w, size: 14)],
        ],
        const TkSlipRule(),
        if (missing.isNotEmpty) TkSlipSmall('No supplier for $missing', size: 14, ink: paper.warn),
        if (a.soleApprover == true) const TkSlipSmall('Only you can approve', size: 14),
        if ((a.notYours ?? '').isNotEmpty) TkSlipSmall(a.notYours!, size: 14),
        Row(
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [Expanded(child: a.expiresAt == null ? const SizedBox.shrink() : TkSlipSmall('Expires ${expiresWords(a.expiresAt!, widget.now)}', size: 14)), const SizedBox(width: 10), time],
        ),
        if ((a.notYours ?? '').isEmpty) _answers,
        const SizedBox(height: 3),
      ];
    } else {
      final approved = state == 'approved';
      final stands = [
        for (final o in r.orders) '${o.business}: ${reorderStands(o, approved: approved)}',
        if (missing.isNotEmpty) 'No supplier for $missing',
        if (state == 'closed') 'No longer waiting for you',
      ];
      body = [
        TkSlipHead(
          label: when,
          figure: '$n ${n == 1 ? 'order' : 'orders'}, ${naira(r.totalKobo)}',
          title: true,
          beside: true,
          end: switch (state) {
            'approved' => TkStamp('Approved', lands: _decided != null),
            'rejected' => TkStamp('Rejected', tone: TkStampTone.bad, lands: _decided != null),
            _ => const TkStamp('Closed', tone: TkStampTone.quiet),
          },
        ),
        Padding(
          padding: const EdgeInsets.only(top: 7, bottom: 4),
          child: Semantics(
            liveRegion: _decided != null,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final (i, l) in stands.indexed)
                  i < stands.length - 1
                      ? Text(l, style: quiet)
                      : Row(crossAxisAlignment: CrossAxisAlignment.end, children: [Expanded(child: Text(l, style: quiet)), const SizedBox(width: 10), time]),
              ],
            ),
          ),
        ),
      ];
    }
    return TkSlipFrame(
      child: Semantics(
        container: true,
        explicitChildNodes: true,
        child: TkSlipGrow(child: TkSlip(torn: true, child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: body))),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (_a.reorder case final r? when r.orders.isNotEmpty) return _reorder(context, r);
    final t = TkTheme.tokens(context);
    final paper = TkPaperLook.of(context);
    final a = _a;
    final o = a.order;
    final state = _decided ?? a.state;
    final title = o == null ? a.stepName : (o.customer ?? '').isEmpty ? o.reference : '${o.reference} from ${o.customer}';
    final on = _onChannel(widget.m.channel).trim();
    final from = o != null ? 'From your shop${on.isEmpty ? '' : ' $on'}' : (on.isEmpty ? '' : on[0].toUpperCase() + on.substring(1));
    final kind = o != null ? 'Shop order' : a.workflow;
    final lines = <Widget>[
      if (o != null) ...[
        for (final l in o.lines) TkSlipLine(orderLineWords(l), naira(l.lineKobo)),
        if ((o.deliveryKobo ?? 0) > 0) TkSlipLine('Delivery', naira(o.deliveryKobo!)),
        TkSlipLine('Total', naira(o.totalKobo), strong: true),
      ] else if (subjectWords(a.subject) case final w) ...[
        if (w.amount != null) TkSlipLine('Amount', w.amount!),
        if (w.to != null) TkSlipLine('To', w.to!),
        if (w.account != null) TkSlipLine('Account', w.account!),
        for (final r in w.rest) TkSlipLine(r.$1, _day(r.$2)),
      ],
    ];
    final facts = <Widget>[
      if (o != null && !o.paid) TkSlipSmall('Not paid yet', size: 14, ink: paper.warn),
      if (o != null && o.paid)
        (o.leftKobo ?? 0) > 0 ? TkSlipSmall('${naira(o.leftKobo!)} still to pay', size: 14, ink: paper.warn) : const TkSlipSmall('Paid', size: 14),
      if (a.firstPayment == true && state == 'open') TkSlipSmall('First payment to this account', size: 14, ink: paper.warn),
      if ((a.askedBy ?? '').isNotEmpty && state == 'open') TkSlipSmall('Asked by ${a.askedBy}', size: 14),
      if (a.soleApprover == true && state == 'open') const TkSlipSmall('Only you can approve', size: 14),
      if (a.expiresAt != null && state == 'open') TkSlipSmall('Expires ${expiresWords(a.expiresAt!, widget.now)}', size: 14),
    ];
    final done = switch (state) {
      'approved' => 'You approved this',
      'rejected' => 'You rejected this',
      'closed' => 'No longer waiting for you',
      _ => null,
    };
    final time = Text(clock(widget.m.createdAt), style: tkText(size: 11.5, lineHeight: 1.3, color: t.muted));
    return TkSlipFrame(
      child: Semantics(
        container: true,
        explicitChildNodes: true,
        child: TkSlipGrow(
          child: TkSlip(
            torn: true,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // Decided: what it was, and the stamp of what became of it.
                if (done == null) TkSlipLabel(o != null ? 'Approve this order?' : 'Approve this?', kind),
                TkSlipHead(
                  label: done == null ? '' : kind,
                  figure: title,
                  title: true,
                  beside: true,
                  line: from,
                  end: switch (state) {
                    'approved' => TkStamp('Approved', lands: _decided != null),
                    'rejected' => TkStamp('Rejected', tone: TkStampTone.bad, lands: _decided != null),
                    'closed' => const TkStamp('Closed', tone: TkStampTone.quiet),
                    _ => null,
                  },
                ),
                if (lines.isNotEmpty) ...[const TkSlipRule(), ...lines],
                if (facts.isNotEmpty) ...[const TkSlipRule(), ...facts],
                if (done == null) ...[
                  // Theirs to see, not to decide: said, with no buttons.
                  if ((a.notYours ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6, bottom: 6), child: TkSlipSmall(a.notYours!, size: 14)) else _answers,
                  Align(alignment: Alignment.centerRight, child: time),
                  const SizedBox(height: 3),
                ] else
                  Padding(
                    padding: const EdgeInsets.only(top: 5, bottom: 5),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        Expanded(
                          child: Semantics(
                            liveRegion: _decided != null,
                            child: Text(done, style: tkText(size: 14, weight: 580, lineHeight: 1.35, color: state == 'approved' ? paper.good : t.muted)),
                          ),
                        ),
                        const SizedBox(width: 10),
                        time,
                      ],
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

class _NeedsMore implements Exception {
  const _NeedsMore();
}
