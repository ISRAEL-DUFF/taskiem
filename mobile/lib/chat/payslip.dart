// Payslips as Taskiem's own cards (P4b-4 of docs/spec/chat-pay-people.md):
// the full breakdown, the employer's name and RC number, and the payment,
// read from Payrolla when opened and kept nowhere. Anyone's from the run
// for those with payroll.read; a linked employee's own on My pay, and as
// a card in their Taskiem chat. Save as PDF hands the phone a PDF made
// with the business's name; Send a link gives Payrolla's 7-day link, for
// someone not on Taskiem.

import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart';
import '../kit/motion.dart' show TkIn;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart';
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart' show handOffFile;
import 'chat_link_page.dart' show shareWords;
import 'invoices_page.dart' show shortDay;
import 'payroll_code.dart' show PayLines;
import 'payroll_page.dart' show payrollLineState;
import 'payroll_settings.dart' show payrollKey;
import 'words.dart' show CardTone, naira, nairaShort;

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// A payslip's card as the Taskiem conversation keeps it: Payrolla's id
/// and the period; null for anything else.
({String payslip, String period})? payslipCardOf(String text) {
  try {
    final v = jsonDecode(text);
    if (v is Map && v['payslip_id'] is String && (v['payslip_id'] as String).isNotEmpty) {
      return (payslip: v['payslip_id'] as String, period: v['period'] is String ? v['period'] as String : '');
    }
  } on FormatException {
    return null;
  }
  return null;
}

/// Whether a card's payroll or payslip is not this person's to see (or is
/// gone), rather than one that did not load.
bool payNotTheirs(Object e) => e is ApiError && (e.status == 403 || e.status == 404);

/// "Your payslip for November is ready".
String payslipReady(String month) => 'Your payslip for ${month.isEmpty ? 'this month' : month} is ready';

/// The PDF's file name: payslip-november-2026.pdf.
String payslipFile(String period) {
  final slug = period.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '-').replaceAll(RegExp(r'^-|-$'), '');
  return 'payslip-${slug.isEmpty ? 'payroll' : slug}.pdf';
}

String _path(String id, bool own) => '/v1/payroll/${own ? 'me/payslips' : 'payslips'}/${Uri.encodeComponent(id)}';

/// One payslip: anyone's ([own] false, payroll.read) or one's own.
class PayslipPage extends StatelessWidget {
  const PayslipPage({super.key, required this.auth, required this.payslip, required this.own, this.backLabel = 'Back'});
  final Auth auth;
  final String payslip;
  final bool own;
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "Payroll
  // and team").
  @override
  Widget build(BuildContext context) => TkOpen(child: _PayslipOpen(this));
}

class _PayslipOpen extends StatefulWidget {
  const _PayslipOpen(this.page);
  final PayslipPage page;

  @override
  State<_PayslipOpen> createState() => _PayslipPageState();
}

/// The words over a payslip's figure on the green: how its payment stands,
/// in lime once paid, amber where it was not.
Color? _standInk(String state) => switch (payrollLineState(state).tone) {
  CardTone.lime => tkLookOpenPine.limeInk,
  CardTone.warn || CardTone.danger => TkPine.late,
  _ => null,
};

class _PayslipPageState extends State<_PayslipOpen> {
  PayslipPage get _page => widget.page;
  PayrollPayslip? _slip;
  Object? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final p = _page.own ? (await _page.auth.api.getMyPayslip(payslip: _page.payslip)).payslip : (await _page.auth.api.getPayrollPayslip(payslip: _page.payslip)).payslip;
      if (mounted) setState(() => (_slip = p, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _pdf(PayrollPayslip p) async {
    setState(() => _busy = true);
    try {
      final bytes = await _page.auth.transport.bytes('${_path(_page.payslip, _page.own)}/pdf');
      await handOffFile(Uint8List.fromList(bytes), payslipFile(p.period), 'application/pdf', null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _sendLink(String name) async {
    setState(() => _busy = true);
    try {
      final r = await _page.auth.api.sendPayrollPayslipLink(payslip: _page.payslip, body: SendPayrollPayslipLinkRequest(key: payrollKey()));
      if (mounted) unawaited(showTkOpenSheet<void>(context, (_) => PayslipLinkSheet(name: name, url: r.url)));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Widget _green(PayrollPayslip p) {
    final day = shortDay(p.payDate);
    final off = p.items.where((i) => i.kind == 'deduction' && i.amountKobo > 0).toList();
    return TkMoneyTop(
      semanticsLabel: '${p.employee.name}: net pay ${naira(p.netKobo)} for ${p.period}. ${p.payment.words}',
      label: p.payment.words,
      labelInk: _standInk(p.payment.state),
      end: day.isEmpty ? '' : 'Pay day $day',
      kobo: p.netKobo,
      sub: [p.employee.name, if ((p.employee.department ?? '').isNotEmpty) p.employee.department!].join(' · '),
      children: [
        if (off.isNotEmpty && p.netKobo > 0)
          TkMoneyShares([
            (color: tkPayShares.first, words: 'Net pay', kobo: p.netKobo, amount: naira(p.netKobo)),
            for (var i = 0; i < off.length; i++) (color: tkPayShares[1 + i % (tkPayShares.length - 1)], words: off[i].label, kobo: off[i].amountKobo, amount: naira(off[i].amountKobo)),
          ]),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final p = _slip;
    final notFinal = _error is ApiError && (_error! as ApiError).body['code'] == 'payslip_not_final';
    final employerItems = p?.items.where((i) => i.kind == 'employer').toList() ?? const [];
    final pdf = TkCta(label: _busy ? 'Just a moment…' : 'Save as PDF', onTap: _busy || p == null ? null : () => unawaited(_pdf(p)));
    return TkPageScreen(
      title: p == null ? 'Payslip' : 'Payslip for ${p.period}',
      backLabel: _page.backLabel,
      description: _page.own
          ? 'Your pay for the month, line by line, as Payrolla worked it out. Only you see it here.'
          : 'This person’s pay for the month, line by line. Only those who may see payroll open it.',
      onRefresh: _load,
      hero: p != null ? _green(p) : (_error == null ? const TkMoneyTop(label: 'Net pay', kobo: null) : null),
      foot: p == null
          ? null
          : _page.own
          ? pdf
          : TkWordsFoot(label: 'Send a link', semantics: 'Send a link, for someone not on Taskiem', onTap: _busy ? null : () => unawaited(_sendLink(p.employee.name)), cta: pdf),
      children: [
        if (notFinal)
          TkCallout(leading: TkSquare('b-clock', color: look.teal), title: 'This payslip is ready once the payroll is locked.', subLines: 3, color: look.teal)
        else if (_error != null)
          TkCallout(leading: TkSquare('b-alert', color: look.red), title: 'The payslip did not load', sub: errorWords(_error!), subLines: 4, color: look.red),
        if (p == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the payslip…'),
        if (p != null) ...[
          TkSection(
            title: 'Breakdown',
            children: [
              PayLines(
                earnings: [for (final i in p.items) if (i.kind == 'earning') (i.label, i.amountKobo)],
                grossKobo: p.totalEarningsKobo > 0 ? p.totalEarningsKobo : p.grossKobo,
                deductions: [for (final i in p.items) if (i.kind == 'deduction') (i.label, i.amountKobo)],
                netKobo: p.netKobo,
              ),
            ],
          ),
          if (employerItems.isNotEmpty)
            TkSection(title: 'The business also pays', children: [TkFactLines([for (final i in employerItems) (words: i.label, note: '', end: naira(i.amountKobo))])]),
          TkSection(title: 'Employer', inset: 56, children: [TkListRow(title: p.employer.name, sub: p.employer.rcNumber ?? '', icon: 'b-store', titleLines: 2)]),
        ],
      ],
    );
  }
}

/// Payrolla's 7-day link to a payslip, for someone not on Taskiem.
class PayslipLinkSheet extends StatelessWidget {
  const PayslipLinkSheet({super.key, required this.name, required this.url});
  final String name, url;

  @override
  Widget build(BuildContext context) => TkFormSheet(
    fit: true,
    title: 'Send this to $name',
    action: 'Share the link',
    actionIcon: 'b-share',
    onAction: () => unawaited(shareWords(url)),
    second: 'Close',
    secondUnder: true,
    onSecond: () => Navigator.of(context).pop(),
    children: [
      tkOnLine(
        TkCopyLine(
          key: const ValueKey('payslip-link'),
          words: url.replaceFirst(RegExp('^https?://'), ''),
          copy: 'Copy the link',
          onCopy: () async {
            await Clipboard.setData(ClipboardData(text: url));
            if (context.mounted) showTkToast(context, 'Copied');
          },
        ),
      ),
      const TkSheetWords('It works for 7 days, after they type the last four digits of their phone.'),
    ],
  );
}

/// My pay's green: the last payslip, the months before it beside it.
class MyPayGreen extends StatelessWidget {
  const MyPayGreen({super.key, required this.auth, required this.slips});
  final Auth auth;

  /// The newest first; not empty.
  final List<GetMyPayslipsResponsePayslipsItem> slips;

  @override
  Widget build(BuildContext context) {
    final last = slips.first;
    final day = last.payDate.isEmpty ? '' : shortDay(last.payDate);
    // Two in a month are one bar.
    final by = <String, ({String month, int kobo})>{};
    for (final s in slips) {
      final had = by[s.period];
      if (had == null && by.length == 5) break;
      by[s.period] = (month: s.month.length > 3 ? s.month.substring(0, 3) : s.month, kobo: (had?.kobo ?? 0) + s.netKobo);
    }
    final bars = by.values.toList().reversed.toList();
    return TkMoneyTop(
      semanticsLabel: 'Your pay for ${last.period}: ${naira(last.netKobo)}, ${last.words}${day.isEmpty ? '' : ', pay day $day'}',
      label: last.words,
      labelInk: _standInk(last.state),
      end: day.isEmpty ? '' : 'Pay day $day',
      kobo: last.netKobo,
      sub: 'for ${last.period}',
      children: [
        if (bars.length > 1) ...[
          const SizedBox(height: 22),
          TkPineBars(values: [for (final b in bars) b.kobo.toDouble()], labels: [for (final b in bars) b.month], over: [for (final b in bars) nairaShort(b.kobo).replaceFirst('₦', '')]),
        ],
        TkPineCta(
          label: 'See the payslip',
          semantics: 'See the payslip for ${last.period}',
          onTap: () => unawaited(_push(context, PayslipPage(auth: auth, payslip: last.payslipId, own: true, backLabel: 'Back to My pay'))),
        ),
      ],
    );
  }
}

/// My pay's Payslips: one's own, newest first.
class MyPayslipsSection extends StatelessWidget {
  const MyPayslipsSection({super.key, required this.auth, this.got, this.error});
  final Auth auth;
  final GetMyPayslipsResponse? got;
  final Object? error;

  @override
  Widget build(BuildContext context) {
    final got = this.got;
    if (got != null && !got.linked) return const SizedBox.shrink();
    return TkSection(
      title: 'Payslips',
      inset: 56,
      empty: got == null ? (error == null ? 'Loading your payslips…' : errorWords(error!)) : 'No payslips yet. They come once a payroll is locked.',
      children: [
        for (final x in got?.payslips ?? const <GetMyPayslipsResponsePayslipsItem>[])
          TkListRow(
            title: x.period,
            sub: x.payDate.isEmpty ? '' : 'Pay day ${shortDay(x.payDate)}',
            icon: 'b-receipt',
            amountKobo: x.netKobo,
            status: x.words,
            statusTone: payrollLineState(x.state).tone == CardTone.lime ? CardTone.plain : payrollLineState(x.state).tone,
            semanticsLabel: 'Payslip for ${x.period}: ${naira(x.netKobo)}, ${x.words}. Open',
            onTap: () => unawaited(_push(context, PayslipPage(auth: auth, payslip: x.payslipId, own: true, backLabel: 'Back to My pay'))),
          ),
      ],
    );
  }
}

/// A payslip's card in the employee's own Taskiem chat: drawn from
/// Payrolla when shown, for them only.
class PayslipChatCard extends StatefulWidget {
  const PayslipChatCard({super.key, required this.auth, required this.payslip, required this.period});
  final Auth auth;
  final String payslip;
  final String period;

  @override
  State<PayslipChatCard> createState() => _PayslipChatCardState();
}

class _PayslipChatCardState extends State<PayslipChatCard> {
  PayrollPayslip? _slip;

  /// It could not be read; [_hidden]: it is not theirs to see.
  bool _failed = false;
  bool _hidden = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.getMyPayslip(payslip: widget.payslip);
      if (mounted) setState(() => _slip = r.payslip);
    } on Object catch (e) {
      if (mounted) setState(() => (_failed = true, _hidden = payNotTheirs(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = _slip;
    if (p == null) {
      // Not theirs to see here, or still being read: the payslip's place.
      final t = TkTheme.tokens(context);
      return TkSlipFrame(
        child: TkSlipPlace(
          answers: _failed && !_hidden,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TkSlipSmall(widget.period.isEmpty ? 'Payslip' : 'Payslip · ${widget.period}'),
              const SizedBox(height: 3),
              if (_failed && _hidden)
                Row(
                  children: [
                    TkIcon('b-lock', size: 17, stroke: 2, color: t.text),
                    const SizedBox(width: 9),
                    Expanded(child: Text('You can’t see this payslip here', style: tkText(size: 15, lineHeight: 1.35, color: t.text))),
                  ],
                )
              else
                Text(_failed ? 'Your payslip did not load' : 'Loading your payslip…', style: tkText(size: 15, lineHeight: 1.35, color: t.text)),
              if (_failed && !_hidden)
                TkSlipAnswers([
                  slipAnswer('Try again', () {
                    setState(() => _failed = false);
                    unawaited(_load());
                  }, said: 'Load your payslip again'),
                ], start: true),
            ],
          ),
        ),
      );
    }
    void open() => unawaited(_push(context, PayslipPage(auth: widget.auth, payslip: widget.payslip, own: true, backLabel: 'Back to the chat')));
    final employer = p.employer.name;
    return TkSlipFrame(
      label: '${payslipReady(p.month)}. Your payslip for ${p.period}: ${naira(p.netKobo)}, ${p.payment.words}',
      child: TkIn(
        duration: const Duration(milliseconds: 260),
        dy: 6,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          excludeFromSemantics: true,
          onTap: open,
          child: TkSlip(
            under: TkSlipAnswers([slipAnswer('Open the payslip', open, said: 'Open the payslip for ${p.period}')], start: true),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkSlipHead(label: 'Payslip · ${p.period}', figure: naira(p.netKobo), end: payslipStamp(p.payment.state, p.payment.words)),
                const TkSlipRule(),
                if (employer.isNotEmpty) TkSlipLine('From', employer),
                TkSlipLine('Earned', naira(p.totalEarningsKobo > 0 ? p.totalEarningsKobo : p.grossKobo)),
                TkSlipLine('Taken off', naira(p.totalDeductionsKobo)),
                if (p.payDate.isNotEmpty) TkSlipLine('Pay day', shortDay(p.payDate)),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// How a payslip's money stands, as its stamp, in the server's own words.
Widget payslipStamp(String state, String words) => TkStamp(
  stampWords(words),
  tone: switch (payrollLineState(state).tone) { CardTone.lime => TkStampTone.good, CardTone.danger => TkStampTone.bad, CardTone.warn => TkStampTone.warn, _ => TkStampTone.quiet },
);
