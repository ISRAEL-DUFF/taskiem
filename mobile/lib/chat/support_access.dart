// Taskiem's staff asking to look inside the business
// (docs/operator-console.md#look-inside; the server's api/support_access.go),
// as the web's SupportAccess.tsx: the owner says yes or no, sees what was
// opened, and ends it. Owners only. Opened from the business's Settings and
// the notification that someone asked (/support-access).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkWrong;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../kit/sheet.dart';
import 'invoices_page.dart' show openInvoice;
import 'my_chat.dart' show sayFailure;
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'words.dart' show CardTone, clock, dayWords;

/// Whether this person may see and answer these: an owner of the business.
bool answersSupportAccess(Auth auth) => !auth.personal && ((auth.me?.roles as List?)?.contains('owner') ?? false);

/// A part's name, what it holds, and its icon: as the web's lib/access.ts.
(String, String, String) accessPart(String part) => switch (part) {
  'orders' => ('Orders', 'orders, with customers’ names, phone numbers and addresses', 'b-bag'),
  'messages' => ('Customer messages', 'the messages between the business and its customers', 'b-chat'),
  'money' => ('Invoices and payments', 'invoices, who they are for, and the payments on them', 'b-receipt'),
  _ => ('Workflow runs', 'runs of workflows, and what each step was given', 'b-bolt'),
};

DateTime? _time(Object? at) => at is DateTime ? at : (at is String ? DateTime.tryParse(at) : null);

String _when(Object? at, DateTime now) {
  final d = _time(at);
  return d == null ? '' : '${dayWords(d, now)}, ${clock(d)}';
}

/// Where a request stands, in a line.
String accessStands(SupportAccess a, DateTime now) => switch (a.state) {
  'asked' => 'Waits for your answer until ${_when(a.lapsesAt, now)}',
  'open' => 'Open until ${_when(a.endsAt, now)}',
  'refused' => 'An owner said no',
  'withdrawn' => 'Taken back before it was answered',
  'lapsed' => 'Nobody answered in three days',
  _ => '${a.endedBy == 'owner' ? 'An owner ended it' : a.endedBy == 'staff' ? 'Taskiem finished' : 'Its 24 hours ended'} · ${_when(a.endedAt ?? a.endsAt, now)}',
};

/// How much was opened.
String looksWords(int n) => switch (n) {
  0 => 'Nothing was opened',
  1 => 'One thing was opened',
  _ => '$n things were opened',
};

/// Settings > Taskiem support (`/support-access`).
class SupportAccessScreen extends StatefulWidget {
  const SupportAccessScreen({super.key, required this.auth, this.now = DateTime.now});
  final Auth auth;
  final DateTime Function() now;

  @override
  State<SupportAccessScreen> createState() => _SupportAccessScreenState();
}

class _SupportAccessScreenState extends State<SupportAccessScreen> {
  List<SupportAccess>? _all;
  String? _error;

  bool get _owner => answersSupportAccess(widget.auth);

  @override
  void initState() {
    super.initState();
    if (_owner) _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listSupportAccess();
      if (mounted) setState(() => (_all = r.access, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _open(SupportAccess a) async {
    await tkPush<void>(context, _RequestScreen(auth: widget.auth, access: a, now: widget.now));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final all = _all;
    TkListRow row(SupportAccess a) => TkListRow(
      key: ValueKey('access ${a.id}'),
      title: accessPart(a.part).$1,
      sub: '${a.by}: ${a.reason}',
      subFade: true,
      icon: accessPart(a.part).$3,
      status: switch (a.state) { 'asked' => 'Answer', 'open' => 'Open', 'refused' => 'Refused', _ => 'Over' }, // the rest is on its page
      statusTone: a.state == 'asked' ? CardTone.warn : (a.state == 'open' ? CardTone.lime : CardTone.plain),
      stateUp: true,
      onTap: () => unawaited(_open(a)),
    );
    final live = [...?all?.where((a) => a.state == 'asked' || a.state == 'open')];
    final past = [...?all?.where((a) => a.state != 'asked' && a.state != 'open')];
    return TkPageScreen(
      title: 'Taskiem support',
      onRefresh: _owner ? _load : null,
      children: [
        if (!_owner) const TkEmpty(mark: 'b-lock', ring: true, title: 'For owners', line: 'Only an owner of the business sees and answers these.'),
        if (_error != null) all == null ? TkNotLoaded('Couldn’t load the requests', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (_owner && all == null && _error == null) const TkLoading(label: 'Loading the requests…'),
        if (all != null && all.isEmpty)
          const TkEmpty(mark: 'b-lock', ring: true, title: 'Nobody has asked', line: 'People at Taskiem cannot see your orders, messages, invoices or workflows. If they need to, to help you, they ask here. Asked about another business of yours? Switch to it first.'),
        if (live.isNotEmpty) TkSection(title: 'Now', inset: 56, children: [for (final a in live) row(a)]),
        if (past.isNotEmpty) TkSection(title: 'Before', inset: 56, children: [for (final a in past) row(a)]),
        if (all != null && all.isNotEmpty) const TkQuiet('People at Taskiem see none of this unless an owner says yes here.'),
      ],
    );
  }
}

/// One request: who, what and why, the answer, and what was opened.
class _RequestScreen extends StatefulWidget {
  const _RequestScreen({required this.auth, required this.access, required this.now});
  final Auth auth;
  final SupportAccess access;
  final DateTime Function() now;

  @override
  State<_RequestScreen> createState() => _RequestScreenState();
}

class _RequestScreenState extends State<_RequestScreen> {
  late SupportAccess _a = widget.access;
  bool _busy = false;
  String? _wrong;

  /// Its answer, then the request as it is now, with what was opened.
  Future<void> _do(Future<SupportAccess> Function({required String id, String? from}) send) async {
    if (_busy) return;
    setState(() => (_busy = true, _wrong = null));
    String? wrong;
    try {
      await send(id: _a.id, from: 'app');
    } on Object catch (e) {
      wrong = sayFailure(e);
    }
    await _again();
    if (mounted) setState(() => (_busy = false, _wrong = wrong));
  }

  Future<void> _again() async {
    try {
      final r = await widget.auth.api.listSupportAccess();
      final a = r.access.where((x) => x.id == _a.id).firstOrNull;
      if (a != null && mounted) setState(() => _a = a);
    } on Object {
      // What is shown stays; the list says what is wrong.
    }
  }

  VoidCallback? _look(String item) => switch (_a.part) {
    _ when item.isEmpty => null,
    'orders' => () => openStorefrontOrder(context, widget.auth, item),
    'money' => () => openInvoice(context, widget.auth, item),
    _ => null,
  };

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final a = _a;
    final now = widget.now();
    final (name, holds, _) = accessPart(a.part);
    final api = widget.auth.api;
    return TkPageScreen(
      title: name,
      sub: accessStands(a, now),
      backLabel: 'Back to Taskiem support',
      onRefresh: _again,
      foot: switch (a.state) {
        'asked' => Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TkCta(label: _busy ? 'Sending…' : 'Allow for 24 hours', onTap: _busy ? null : () => unawaited(_do(api.allowSupportAccess))),
            const SizedBox(height: 8),
            TkGhostButton(label: 'No', onTap: _busy ? null : () => unawaited(_do(api.refuseSupportAccess))),
          ],
        ),
        'open' => TkCta(label: _busy ? 'Ending…' : 'End it now', danger: true, onTap: _busy ? null : () => unawaited(_do(api.endSupportAccess))),
        _ => null,
      },
      children: [
        TkSection(
          title: 'Asked by ${a.by} at Taskiem',
          inset: 12,
          children: [TkListRow(title: a.reason, titleLines: 20, leading: const SizedBox(width: 0), sub: _when(a.askedAt, now))],
        ),
        if (a.state == 'asked' || a.state == 'open')
          TkSection(
            title: a.state == 'asked' ? 'If you say yes' : 'What they can do',
            inset: 56,
            children: [
              TkListRow(title: 'They see $holds', titleLines: 4, sub: 'Nothing else', icon: 'b-search'),
              const TkListRow(title: 'For 24 hours, and nobody else at Taskiem', titleLines: 3, sub: 'You can end it sooner', icon: 'b-clock'),
              const TkListRow(title: 'They only look', sub: 'They change nothing', icon: 'b-lock'),
              const TkListRow(title: 'Passwords, PINs and full account numbers stay hidden', titleLines: 3, icon: 'b-shield'),
            ],
          ),
        if (_wrong != null) TkWrong(_wrong!),
        if (a.state == 'open' || a.state == 'ended') ...[
          if (a.looksCount == 0) TkQuiet('${looksWords(0)}.'),
          if (a.looksCount > 0)
            TkSection(
              title: looksWords(a.looksCount),
              inset: 12,
              children: [
                for (final (i, l) in a.looks.indexed)
                  TkListRow(
                    key: ValueKey('look $i'),
                    title: l.item.isEmpty ? 'The list' : (a.part == 'messages' ? 'A conversation' : (a.part == 'workflows' ? 'A run' : l.item)),
                    sub: _when(l.at, now),
                    leading: const SizedBox(width: 0),
                    trailing: _look(l.item) == null ? null : const TkGoes(),
                    onTap: _look(l.item),
                  ),
              ],
            ),
          if (a.looksCount > a.looks.length) TkQuiet('These are the latest ${a.looks.length}. The audit log on the web has them all.'),
        ],
      ],
    );
  }
}
