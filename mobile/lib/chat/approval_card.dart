// The approval card of the Taskiem chat (docs/spec/mobile-app-look.md, "The
// approval card"; drawn 11 December 2026): an approval request sent on a
// chat app, drawn as what it asks in place of its raw words: "Approve this
// order?" with its kind, the order's reference and customer, where it came
// from, the order's lines with a bold total, facts in words ("Not paid
// yet", "Only you can approve", "Expires tomorrow 19:59", in Lagos time),
// then Reject and Approve (POST /v1/approvals/{run}/{step}); once decided,
// "You approved this" in their place. An approval of anything else shows
// what it is about as label and value rows (subjectWords).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/look.dart' show TkButtonRow, tkTabular;
import '../kit/notice.dart' show showTkToast;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'alerts.dart' show subjectWords;
import 'approve.dart' show decideApprovalAt;
import 'cards.dart' show cardDecoration, onChatCard;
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

class ApprovalChatCard extends StatefulWidget {
  const ApprovalChatCard({super.key, required this.auth, required this.m, required this.now});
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
    } on _NeedsMore {
      if (mounted) showTkToast(context, 'This needs a code from your authenticator app. Decide it in Approvals.', error: true);
    } on PasskeyCancelled {
      // Closed the passkey sheet: it waits.
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.body['step_up'] is String ? 'This needs your passkey or a code. Decide it in Approvals.' : e.message, error: true);
    } on Offline {
      if (mounted) showTkToast(context, 'You’re offline. Try again when you’re back online.', error: true);
    } finally {
      if (mounted) setState(() => _busy = null);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final a = _a;
    final o = a.order;
    final state = _decided ?? a.state;
    final muted = tkText(size: 12.5, lineHeight: 1.35, color: t.muted);
    final figure = tkText(size: 14, lineHeight: 1.4, color: t.text).copyWith(fontFeatures: tkTabular);
    final rows = <(String, String)>[];
    if (o == null) {
      final w = subjectWords(a.subject);
      rows.addAll([
        if (w.amount != null) ('Amount', w.amount!),
        if (w.to != null) ('To', w.to!),
        if (w.account != null) ('Account', w.account!),
        ...w.rest,
      ]);
    }
    final title = o == null ? a.stepName : (o.customer ?? '').isEmpty ? o.reference : '${o.reference} from ${o.customer}';
    final facts = <Widget>[
      if (o != null && !o.paid) Text('Not paid yet', style: tkText(size: 13, weight: 600, lineHeight: 1.35, color: t.warn)),
      if (o != null && o.paid) Text('Paid', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
      if (a.soleApprover == true && state == 'open') Text('Only you can approve', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
      if (a.expiresAt != null && state == 'open') Text('Expires ${expiresWords(a.expiresAt!, widget.now)}', style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
    ];
    Widget line(String label, String value, {bool bold = false}) => Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(child: Text(label, style: bold ? figure.copyWith(fontWeight: FontWeight.w700, fontVariations: const [FontVariation('wght', 700)]) : figure)),
          const SizedBox(width: 10),
          Text(value, textAlign: TextAlign.right, style: bold ? figure.copyWith(fontWeight: FontWeight.w700, fontVariations: const [FontVariation('wght', 700)]) : figure),
        ],
      ),
    );
    final list = <Widget>[
      if (o != null) ...[
        for (final l in o.lines) line(orderLineWords(l), naira(l.lineKobo)),
        if ((o.deliveryKobo ?? 0) > 0) line('Delivery', naira(o.deliveryKobo!)),
        line('Total', naira(o.totalKobo), bold: true),
      ] else
        for (final r in rows)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 2),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                SizedBox(width: 96, child: Text(r.$1, style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted))),
                const SizedBox(width: 8),
                Expanded(child: Text(r.$2, style: figure.copyWith(fontSize: 13.5))),
              ],
            ),
          ),
    ];
    final done = switch (state) {
      'approved' => 'You approved this',
      'rejected' => 'You rejected this',
      'closed' => 'No longer waiting for you',
      _ => null,
    };
    return Align(
      alignment: Alignment.centerLeft,
      child: LayoutBuilder(
        builder: (context, box) => Container(
          margin: const EdgeInsets.symmetric(vertical: 4),
          constraints: BoxConstraints(maxWidth: (box.maxWidth * 0.88).clamp(0, 340)),
          decoration: cardDecoration(context, mine: false, first: true),
          child: onChatCard(context, Semantics(
            container: true,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(12, 10, 12, 7),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                mainAxisSize: MainAxisSize.min,
                children: [
                  // The question small and grey, its kind at the right.
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(child: Text(o != null ? 'Approve this order?' : 'Approve this?', style: muted)),
                      const SizedBox(width: 8),
                      ConstrainedBox(
                        constraints: BoxConstraints(maxWidth: box.maxWidth * 0.4),
                        child: Text(o != null ? 'Shop order' : a.workflow, textAlign: TextAlign.right, style: muted),
                      ),
                    ],
                  ),
                  const SizedBox(height: 2),
                  Text(title, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: t.text)),
                  Text(
                    o != null ? 'From your shop${_onChannel(widget.m.channel)}' : 'From ${a.workflow}${_onChannel(widget.m.channel)}',
                    style: tkText(size: 13, lineHeight: 1.4, color: t.muted),
                  ),
                  if (list.isNotEmpty)
                    Container(
                      margin: const EdgeInsets.only(top: 8),
                      padding: const EdgeInsets.symmetric(vertical: 6),
                      decoration: BoxDecoration(border: Border.symmetric(horizontal: BorderSide(color: look.line))),
                      child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: list),
                    ),
                  if (facts.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: Wrap(spacing: 10, runSpacing: 4, children: facts)),
                  if (done == null)
                    Padding(
                      padding: const EdgeInsets.only(top: 10),
                      child: TkAppLook(
                        child: TkButtonRow([
                          TkSmallButton(label: _busy == 'rejected' ? 'Rejecting…' : 'Reject', onPressed: _busy == null ? () => unawaited(_decide('rejected')) : null),
                          TkSmallButton(label: _busy == 'approved' ? 'Approving…' : 'Approve', primary: true, onPressed: _busy == null ? () => unawaited(_decide('approved')) : null),
                        ]),
                      ),
                    )
                  else
                    Padding(
                      padding: const EdgeInsets.only(top: 8),
                      child: Semantics(
                        liveRegion: _decided != null,
                        child: Row(
                          children: [
                            if (state == 'approved') ...[TkIcon('tick', size: 16, color: t.ok), const SizedBox(width: 6)],
                            Flexible(
                              child: Text(
                                done,
                                style: tkText(size: 13.5, weight: 600, lineHeight: 1.35, color: state == 'approved' ? t.ok : t.muted),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  Padding(
                    padding: const EdgeInsets.only(top: 4),
                    child: Align(alignment: Alignment.centerRight, child: Text(clock(widget.m.createdAt), style: tkText(size: 11, lineHeight: 1.3, color: t.muted))),
                  ),
                ],
              ),
            ),
          )),
        ),
      ),
    );
  }
}

class _NeedsMore implements Exception {
  const _NeedsMore();
}
