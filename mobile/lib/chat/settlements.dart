// Today's figures made right (docs/spec/reconciliation-plan.md, R0): money
// that moved and did not come in (payouts of sales already counted, cash
// customers withdrew at a terminal), each POS terminal's own total with the
// name the business gives it, and the question about payouts marked as
// other income before. The web shows the same (web/src/pages/MoneyParts.tsx).
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/kit.dart' show TkTextButton;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow, TkSection;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/sheet.dart' show TkKitField;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'invoice_match.dart' show channelWords;
import 'money_in.dart' show explainRefusal;
import 'words.dart' show naira;

const reviewSettlementsPath = '/v1/money/settlements/review';
const terminalsPath = '/v1/money/terminals';

int _int(Object? v) => v is num ? v.round() : 0;
String _str(Object? v) => v is String ? v : '';

/// Money that moved and did not come in; nothing when there is none.
class MoneyMoved extends StatelessWidget {
  const MoneyMoved({super.key, required this.summary, required this.onPayouts});
  final Map<String, dynamic> summary;
  final VoidCallback onPayouts;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final payouts = _int(summary['payouts_kobo']);
    final withdrawn = _int(summary['withdrawn_kobo']);
    if (payouts <= 0 && withdrawn <= 0) return const SizedBox.shrink();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'Moved, not money in',
          inset: 56,
          children: [
            if (payouts > 0)
              TkListRow(title: 'Payouts of your sales', sub: 'Counted when customers paid', icon: 'b-bank', square: look.teal, amountKobo: payouts, summary: true, onTap: onPayouts),
            if (withdrawn > 0)
              TkListRow(title: 'Cash given out at POS', sub: 'Withdrawn, not a sale', icon: 'b-cash', square: look.teal, amountKobo: withdrawn, summary: true, chevron: false),
          ],
        ),
        if (withdrawn > 0)
          Padding(
            padding: const EdgeInsets.only(left: 4, top: 8),
            child: Text('Record the charge you took as cash in.', style: tkText(size: 13.5, lineHeight: 1.35, color: TkTheme.tokens(context).muted)),
          ),
      ],
    );
  }
}

/// A terminal's line: "2 sales · ₦20,000 given out".
String terminalLine(Map<String, dynamic> x) {
  final n = _int(x['sales']);
  return [n == 1 ? '1 sale' : '$n sales', if (_int(x['withdrawn_kobo']) > 0) '${naira(_int(x['withdrawn_kobo']))} given out'].join(' · ');
}

/// Each POS terminal's sales in the period; pressed, it is named by those
/// who manage money.
class TerminalsSection extends StatelessWidget {
  const TerminalsSection({super.key, required this.auth, required this.terminals, required this.onNamed});
  final Auth auth;
  final List<Map<String, dynamic>> terminals;
  final VoidCallback onNamed;

  Future<void> _name(BuildContext context, Map<String, dynamic> x) async {
    final done = await showTkOpenSheet<bool>(context, (_) => _NameTerminalSheet(auth: auth, terminal: x));
    if (done == true) onNamed();
  }

  @override
  Widget build(BuildContext context) {
    if (terminals.isEmpty) return const SizedBox.shrink();
    final look = TkLook.of(context);
    final manage = auth.can('invoice.manage');
    return TkSection(
      title: 'By terminal',
      inset: 56,
      children: [
        for (final x in terminals)
          () {
            final name = _str(x['name']).isEmpty ? _str(x['terminal']) : _str(x['name']);
            return TkListRow(
              key: ValueKey('terminal ${x['terminal']}'),
              title: name,
              sub: terminalLine(x),
              icon: 'b-card',
              square: look.teal,
              amountKobo: _int(x['sales_kobo']),
              summary: true,
              chevron: false,
              semanticsLabel: manage ? 'Name terminal $name' : null,
              onTap: manage ? () => _name(context, x) : null,
            );
          }(),
      ],
    );
  }
}

class _NameTerminalSheet extends StatefulWidget {
  const _NameTerminalSheet({required this.auth, required this.terminal});
  final Auth auth;
  final Map<String, dynamic> terminal;

  @override
  State<_NameTerminalSheet> createState() => _NameTerminalSheetState();
}

class _NameTerminalSheetState extends State<_NameTerminalSheet> {
  late final _name = TextEditingController(text: _str(widget.terminal['name']));
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('PUT', terminalsPath, body: {'channel': _str(widget.terminal['channel']), 'terminal': _str(widget.terminal['terminal']), 'name': _name.text.trim()});
      if (mounted) Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TkFormSheet(
      title: 'Name this terminal',
      crumb: '${_str(widget.terminal['terminal'])} · ${channelWords(_str(widget.terminal['channel']))}',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy ? null : _save,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Name', child: TkTextBox(controller: _name, hint: 'Counter 1', max: 60)),
          ],
        ),
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
      ],
    );
  }
}

/// Money marked as other income that reads as payouts of sales already
/// counted (GET /v1/money/unmatched, counted_twice): asked once, changed
/// only when someone says so.
class CountedTwiceCard extends StatefulWidget {
  const CountedTwiceCard({super.key, required this.auth, required this.twice, required this.manage, required this.onDone});
  final Auth auth;
  final Map<String, dynamic> twice;
  final bool manage;
  final void Function(String line) onDone;

  @override
  State<CountedTwiceCard> createState() => _CountedTwiceCardState();
}

class _CountedTwiceCardState extends State<CountedTwiceCard> {
  bool _busy = false;
  String? _error;

  String get _amount => naira(_int(widget.twice['amount_kobo']));

  Future<void> _answer(bool payouts) async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send('POST', reviewSettlementsPath, body: {'payouts': payouts});
      if (mounted) setState(() => _busy = false);
      widget.onDone(payouts ? '$_amount is no longer counted twice.' : '$_amount stays as other income.');
    } on Object catch (e) {
      if (mounted) setState(() => (_error = explainRefusal(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final words = [for (final w in (widget.twice['words'] as List?) ?? const []) if (w is String && w.isNotEmpty) '“$w”'].take(2).join(' and ');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'Counted twice?',
          inset: 56,
          children: [
            TkListRow(
              title: words.isEmpty ? 'Other income' : words,
              titleLines: 2,
              sub: _int(widget.twice['count']) == 1 ? '1 payment, other income' : '${_int(widget.twice['count'])} payments, other income',
              icon: 'b-bank',
              square: look.teal,
              amountKobo: _int(widget.twice['amount_kobo']),
              chevron: false,
            ),
          ],
        ),
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
          child: Text('Was this your POS or payment company sending you sales already counted here?', style: tkText(size: 15, lineHeight: 1.35, color: t.text)),
        ),
        if (widget.manage)
          Wrap(
            spacing: 8,
            children: [
              TkTextButton(label: 'Yes, count it once', onTap: _busy ? null : () => _answer(true)),
              TkTextButton(label: 'No, other income', onTap: _busy ? null : () => _answer(false)),
            ],
          ),
        if (_error != null) TkCallout(leading: TkSquare('b-alert', color: look.red), title: _error!, color: look.red, subLines: 3),
      ],
    );
  }
}
