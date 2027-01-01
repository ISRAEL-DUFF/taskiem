// Payroll settings (P4b-1, docs/spec/chat-pay-people.md): how Taskiem
// reaches the business's Payrolla (connected in one step, with a key, or
// ended), and who may approve the payroll in Payrolla, with Link my
// Payrolla account by one code Payrolla sends to that account's own phone,
// email or authenticator app (GET /v1/payroll/connection,
// /v1/payroll/approvers, POST …/link and …/link/confirm, DELETE …/link).
// Connecting and reconnecting happen on Taskiem's web: Payrolla sends the
// browser back there, bound to the browser that started it. The code is
// sent to Payrolla once and kept nowhere.

import 'dart:async';
import 'dart:math';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show openOutside;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkSmallButton;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/page.dart';
import '../theme/look.dart';
import 'groups.dart' show askSure;
import 'payroll_code.dart';
import 'payroll_schedules.dart' show openPayrollSetup;
import 'words.dart' show CardTone;

/// How the business's Payrolla is connected.
enum PayrollConnectionState { none, ended, key, oneStep }

PayrollConnectionState payrollConnectionState(GetPayrollConnectionResponse c) {
  final conn = c.connection;
  if (conn == null) return PayrollConnectionState.none;
  if (c.ended == true || conn.status == 'expired') return PayrollConnectionState.ended;
  return conn.auth == 'key' ? PayrollConnectionState.key : PayrollConnectionState.oneStep;
}

/// An approver's line: their role and what Payrolla lets them do.
String payrollApproverSub(PayrollApprover a) => [_approverDoes(a), if (!a.canConfirm) 'No phone for codes yet'].join(' · ');

String _role(PayrollApprover a) => switch (a.role) { 'OWNER' => 'Owner', 'ADMIN' => 'Admin', 'APPROVER' => 'Approver', _ => 'In Payrolla' };

String _approverDoes(PayrollApprover a) {
  final can = [if (a.canApprove) 'approves', if (a.canPay) 'pays'].join(' and ');
  return [_role(a), if (can.isNotEmpty) can[0].toUpperCase() + can.substring(1)].join(' · ');
}

String _linkedName(PayrollApprover a) {
  final l = a.linked;
  return l is Map ? (l['name'] is String ? l['name'] as String : '') : '';
}

/// Who an approver is linked to in Taskiem, in words.
String payrollLinkedWords(PayrollApprover a) {
  if (a.linked == null) return a.suggested ? 'Looks like you (same email)' : 'Not linked';
  return a.me ? 'Linked to you' : 'Linked to ${_linkedName(a)}';
}

/// An id for one submission, kept through its retries: the server makes
/// Payrolla's Idempotency-Key from it.
String payrollKey() {
  final r = Random.secure();
  return List.generate(16, (_) => r.nextInt(256).toRadixString(16).padLeft(2, '0')).join();
}

class PayrollSettingsPage extends StatelessWidget {
  const PayrollSettingsPage({super.key, required this.auth, this.backLabel = 'Back to Payroll'});
  final Auth auth;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _SettingsOpen(this));
}

class _SettingsOpen extends StatefulWidget {
  const _SettingsOpen(this.page);
  final PayrollSettingsPage page;

  @override
  State<_SettingsOpen> createState() => _PayrollSettingsPageState();
}

class _PayrollSettingsPageState extends State<_SettingsOpen> {
  GetPayrollConnectionResponse? _conn;
  GetPayrollApproversResponse? _approvers;
  Object? _error;
  Object? _approversError;
  bool _busy = false;

  Auth get _auth => widget.page.auth;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final c = await _auth.api.getPayrollConnection();
      if (!mounted) return;
      setState(() => (_conn = c, _error = null));
      if (payrollConnectionState(c) == PayrollConnectionState.oneStep && (c.connection?.scopes ?? const []).contains('payroll:approve')) await _loadApprovers();
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _loadApprovers() async {
    try {
      final a = await _auth.api.getPayrollApprovers();
      if (mounted) setState(() => (_approvers = a, _approversError = null));
    } on Object catch (e) {
      if (mounted) setState(() => _approversError = e);
    }
  }

  /// Connecting happens on Taskiem's web: Payrolla sends the browser back
  /// there.
  Future<void> _openWeb() =>
      openOrSay(context, () => openOutside(Uri.parse('${_auth.transport.base}/payroll/settings')), 'Taskiem on the web could not be opened.');

  /// Disconnecting is done where connecting is: this opens it there.
  Widget _disconnect() => TkListRow(
    title: 'Disconnect Payrolla',
    sub: 'Done on Taskiem’s web',
    titleLines: 2,
    icon: 'b-x',
    trailing: const TkGoes(),
    semanticsLabel: 'Disconnect Payrolla, on Taskiem’s web',
    onTap: () => unawaited(_openWeb()),
  );

  Future<void> _link(PayrollApprover a) async {
    final linked = await showTkOpenSheet<bool>(context, (_) => PayrollLinkSheet(auth: _auth, approver: a));
    if (linked == true && mounted) {
      showTkToast(context, 'Your Payrolla account is linked');
      await _loadApprovers();
    }
  }

  Future<void> _unlink(PayrollApprover a) async {
    final sure = await askSure(context,
        title: a.me ? 'Unlink your Payrolla account?' : 'Unlink ${_linkedName(a)}?', body: 'Approving from Taskiem then needs the account linked again, with a code.', ok: 'Unlink', danger: true, face: _linkedName(a), icon: 'link', cancel: 'Keep it');
    if (!sure || !mounted) return;
    setState(() => _busy = true);
    try {
      await _auth.api.unlinkPayroll(user: a.userId, key: payrollKey());
      if (mounted) showTkToast(context, 'Unlinked');
      await _loadApprovers();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Widget _company(String company, String sub, String state, CardTone tone) => TkListRow(
    title: company.isEmpty ? 'Your company' : company,
    sub: sub,
    titleLines: 2,
    icon: 'b-store',
    status: state,
    statusTone: tone,
    statusAccent: tone == CardTone.lime ? (fill: TkLook.of(context).lime, ink: TkLook.of(context).accent) : null,
    semanticsLabel: [company.isEmpty ? 'Your company' : company, state, if (sub.isNotEmpty) sub].join(', '),
  );

  Widget _setup() => TkListRow(
    title: 'How payroll is set up',
    sub: 'Pay days, tax and pension',
    titleLines: 2,
    icon: 'b-list',
    trailing: const TkGoes(),
    onTap: () => unawaited(openPayrollSetup(context, _auth)),
  );

  List<Widget> _connection(BuildContext context, GetPayrollConnectionResponse c) {
    final look = TkLook.of(context);
    final owner = c.isOwner;
    final company = c.connection?.company?.name ?? '';
    final test = c.connection?.test == true ? '. Test, no real money' : '';
    // Under the note it answers, in line with its words.
    Widget webButton(String label) => Align(
      alignment: AlignmentDirectional.centerStart,
      child: Padding(padding: const EdgeInsets.only(top: 14), child: TkSmallButton(label: label, primary: true, onPressed: () => unawaited(_openWeb()))),
    );
    switch (payrollConnectionState(c)) {
      case PayrollConnectionState.none:
        return [
          TkCallout(
            leading: TkSquare('b-calendar', color: look.teal),
            title: 'Connect Payrolla',
            sub: owner
                ? 'Connect in one step on Taskiem’s web: you allow Taskiem in Payrolla, and can sign up there if you are not on Payrolla yet.'
                : 'Ask the owner to connect Payrolla.',
            subLines: 6,
            color: look.teal,
            foot: owner ? webButton('Connect Payrolla') : null,
          ),
        ];
      case PayrollConnectionState.ended:
        return [
          if (company.isNotEmpty || owner)
            TkSection(title: 'Payrolla', inset: 56, children: [if (company.isNotEmpty) _company(company, '', 'Ended', CardTone.danger), if (owner) _disconnect()]),
          TkCallout(
            leading: TkSquare('b-alert', color: look.red),
            title: owner ? 'Payrolla is no longer connected' : 'Payroll isn’t connected right now',
            sub: owner ? 'Connect again to see and run your payroll here.' : 'The owner has been told.',
            subLines: 3,
            color: look.red,
            foot: owner ? webButton('Reconnect Payrolla') : null,
          ),
        ];
      case PayrollConnectionState.key:
        return [
          TkSection(title: 'Payrolla', inset: 56, children: [_company(company, 'Connected with a key$test', 'Connected', CardTone.lime), _setup(), if (owner) _disconnect()]),
          if (owner)
            TkCallout(
              leading: TkSquare('b-alert', color: look.orange),
              title: 'Reconnect Payrolla',
              sub: 'Connect again in one step so you can run payroll here.',
              subLines: 3,
              color: look.orange,
              under: true,
              button: 'Reconnect Payrolla',
              onPressed: () => unawaited(_openWeb()),
            ),
        ];
      case PayrollConnectionState.oneStep:
        return [
          TkSection(
            title: 'Payrolla',
            inset: 56,
            children: [_company(company, c.connection?.test == true ? 'Test, no real money' : 'In one step', 'Connected', CardTone.lime), _setup(), if (owner) _disconnect()],
          ),
        ];
    }
  }

  Widget _approver(PayrollApprover a, GetPayrollApproversResponse list) {
    // Someone who can neither approve nor pay in Payrolla could do nothing
    // here once linked.
    final mayLink = list.mayLink && list.me == null && a.linked == null && a.canConfirm && (a.canApprove || a.canPay);
    final mayUnlink = a.linked != null && (a.me || list.isOwner);
    final more = [if (!a.canConfirm) 'No phone for codes yet', if (!a.me) payrollLinkedWords(a)].join(' · ');
    return TkListRow(
      title: a.me ? '${a.name} (you)' : a.name,
      letters: a.name,
      sub: [_approverDoes(a), if (more.isNotEmpty) more].join('\n'),
      subLines: 5,
      titleLines: 2,
      semanticsLabel: '${a.name}: ${payrollApproverSub(a)}, ${payrollLinkedWords(a)}',
      trailing: mayLink
          ? TkInWords(label: 'Link', size: 15, semantics: 'Link my Payrolla account: ${a.name}', onTap: () => unawaited(_link(a)))
          : mayUnlink
          ? TkInWords(label: 'Unlink', size: 15, semantics: 'Unlink ${a.name}', onTap: _busy ? null : () => unawaited(_unlink(a)))
          : null,
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final c = _conn;
    final list = _approvers;
    // One who only prepares payroll may see how it is set up, not how it is
    // connected.
    final e = _error;
    final setupOnly = e is ApiError && e.status == 403;
    final rows = [...?list?.approvers]..sort((a, b) => (b.me ? 2 : b.suggested ? 1 : 0) - (a.me ? 2 : a.suggested ? 1 : 0));
    return TkPageScreen(
      title: 'Payroll settings',
      backLabel: widget.page.backLabel,
      description: 'How Taskiem reaches your Payrolla, and who approves your payroll. Approving from Taskiem is done as your own Payrolla account, linked once with a code.',
      onRefresh: _load,
      children: [
        if (setupOnly)
          TkSection(title: 'Payrolla', inset: 56, children: [_setup()])
        else if (_error != null)
          TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Payroll settings did not load', sub: errorWords(_error!), subLines: 4, color: look.red),
        if (c == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading…'),
        if (c != null) ..._connection(context, c),
        if (_approversError != null)
          TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'Who can approve did not load', sub: errorWords(_approversError!), subLines: 4, color: look.red),
        if (list != null)
          TkSection(
            title: 'Who can approve in Payrolla',
            count: rows.isEmpty ? null : rows.length,
            empty: 'No one in Payrolla can approve payroll yet.',
            children: [for (final a in rows) _approver(a, list)],
          ),
      ],
    );
  }
}

/// Link my Payrolla account: Payrolla sends a code to that account's own
/// phone, email or authenticator app, and the person types it here. Closes
/// with true once linked.
class PayrollLinkSheet extends StatefulWidget {
  const PayrollLinkSheet({super.key, required this.auth, required this.approver});
  final Auth auth;
  final PayrollApprover approver;

  @override
  State<PayrollLinkSheet> createState() => _PayrollLinkSheetState();
}

class _PayrollLinkSheetState extends State<PayrollLinkSheet> with TkSending {
  final _code = TextEditingController();
  StartPayrollLinkResponse? _sent;
  bool _needNew = false;
  bool _asking = false;
  String _key = payrollKey();

  @override
  void dispose() {
    _code.dispose();
    super.dispose();
  }

  Future<void> _send({bool again = false}) async {
    if (again) _key = payrollKey();
    setState(() => (_asking = true, error = null));
    try {
      final r = await widget.auth.api.startPayrollLink(user: widget.approver.userId, body: StartPayrollLinkRequest(key: _key));
      if (!mounted) return;
      _code.clear();
      setState(() => (_sent = r, _needNew = false));
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    } finally {
      if (mounted) setState(() => _asking = false);
    }
  }

  Future<void> _confirm() async {
    final sent = _sent;
    final code = _code.text.replaceAll(RegExp(r'\D'), '');
    if (sent == null || code.length != 6) return;
    await sending(() async {
      try {
        // Each try at a code is its own submission.
        await widget.auth.api.confirmPayrollLink(
          user: widget.approver.userId,
          body: ConfirmPayrollLinkRequest(challengeId: sent.challenge.challengeId, code: code, key: payrollKey()),
        );
        return true;
      } on ApiError catch (e) {
        _needNew = codeIsOver(e);
        rethrow;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final sent = _sent;
    final who = widget.approver.name;
    final wait = busy || _asking;
    final asks = sent == null || _needNew;
    return TkFormSheet(
      fit: true,
      title: 'Link my Payrolla account',
      crumb: '$who · ${_role(widget.approver)}',
      wrong: sent == null ? error : null,
      action: _asking ? 'Sending…' : (busy ? 'Linking…' : (sent == null ? 'Send me a code' : (_needNew ? 'Send a new code' : 'Link my account'))),
      onAction: wait ? null : () => unawaited(asks ? _send(again: _needNew) : _confirm()),
      second: asks ? 'Cancel' : 'Send a new code',
      secondUnder: true,
      onSecond: wait ? null : () => asks ? Navigator.of(context).pop() : unawaited(_send(again: true)),
      children: [
        if (sent == null)
          TkCallout(
            leading: TkSquare('b-lock', color: look.teal),
            title: 'A code from Payrolla',
            sub: 'Payrolla sends a code to $who’s own phone, email or authenticator app. Only they can finish this.',
            subLines: 4,
            color: look.teal,
          )
        else
          PayrollCodeStep(boxKey: const ValueKey('payroll-link-code'), sentTo: sent.sentTo, safer: sent.safer, code: _code, wrong: error, onChanged: () => setState(() => error = null)),
      ],
    );
  }
}
