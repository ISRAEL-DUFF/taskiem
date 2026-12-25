// A payment said with one thing missing or in doubt (docs/spec/voice.md
// §39): only that is asked, the rest kept, on a sheet of its own. How much
// airtime, which bank, a digit lost or misheard: tapped, typed or said.
// And, once an account said is paid, the offer to keep it by a name.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/pay_sheet.dart' show paymentName, pickPayBank;
import '../chat/saved_accounts.dart' show SavedApi, cleanSavedName, savedNameProblem;
import '../chat/saved_smart.dart' show saveOrGroup;
import '../chat/save_after.dart' show savedNow;
import '../chat/words.dart' show naira;
import '../api/transport.dart' show ApiError;
import '../kit/filters.dart' show TkAnswers;
import '../kit/forms.dart' show errorWords, nairaKobo;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/network_mark.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'voice_queue.dart';

/// An answer to what a payment said still needs: one of the choices, words
/// typed, or to be said.
typedef PayAnswer = ({String? value, String? words, bool say});

/// What the command still needs (`pay_ask`), or null.
({String need, String why, String category, int kobo, String number, String bank, String network, String problem})? payAskOf(VoiceCommand c) {
  final a = c.j['pay_ask'];
  if (c.state != 'unsorted' || a is! Map || !const {'amount', 'bank', 'number'}.contains(a['need'])) return null;
  String s(String k) => a[k] as String? ?? '';
  return (need: s('need'), why: s('why'), category: s('category'), kobo: (a['amount_kobo'] as num?)?.toInt() ?? 0, number: s('number'), bank: s('bank'), network: s('network'), problem: s('problem'));
}

/// What a purchase's number is; an account's when it is none.
String askedNumberName(String category) => switch (category) {
  '' => 'account number',
  'electricity' => 'meter number',
  'tv' => 'smartcard number',
  _ => 'phone number',
};

/// What is wrong with a number typed, before it is sent, or null.
String? askedNumberProblem(String d, String category) => switch (askedNumberName(category)) {
  'account number' => d.length == 10 ? null : 'That is ${d.length} digits. Account numbers have 10.',
  'phone number' => d.length == 11 ? null : 'That is ${d.length} digits. Phone numbers have 11.',
  final what => d.length >= 8 ? null : 'That is ${d.length} digits. Type the whole $what.',
};

/// An account number or a phone as people read one out: 0123 456 784.
String groupedNumber(String d) => [
  if (d.length > 4) d.substring(0, 4) else d,
  if (d.length > 7) ...[d.substring(4, 7), d.substring(7)] else if (d.length > 4) d.substring(4),
].join(' ');

/// "BAYO RICE MILLS" as people write it: Bayo Rice Mills. A name with
/// small letters already is left as it is.
String nameWritten(String n) => n != n.toUpperCase()
    ? n
    : n.toLowerCase().replaceAllMapped(RegExp(r'(^|[\s\-(])([^\s(])'), (m) => '${m[1]}${m[2]!.toUpperCase()}');

/// The words heard, on their own soft row; quiet words on the page itself
/// in the open look.
class HeardWords extends StatelessWidget {
  const HeardWords(this.words, {super.key, this.onChange});
  final String words;
  final VoidCallback? onChange;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final tight = onChange != null;
    if (TkOpen.on(context)) {
      final t = TkTheme.tokens(context);
      return Padding(
        padding: EdgeInsets.fromLTRB(4, tight ? 0 : 6, tight ? 0 : 4, tight ? 0 : 6),
        child: Row(
          children: [
            TkIcon('b-mic', size: 20, stroke: 1.8, duo: true, color: look.icon),
            const SizedBox(width: 12),
            Expanded(child: Text(words.isEmpty ? 'Said by voice' : 'Heard: “$words”', style: tkText(size: 15, lineHeight: 1.4, color: t.muted))),
            if (onChange != null) TkTextButton(label: 'Change', semantics: 'Change this payment', onTap: onChange),
          ],
        ),
      );
    }
    return Container(
      padding: tight ? const EdgeInsets.fromLTRB(14, 2, 4, 2) : const EdgeInsets.all(14),
      decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(14)),
      child: Row(
        children: [
          TkIcon('b-mic', size: 18, stroke: 1.9, color: look.icon),
          const SizedBox(width: 10),
          Expanded(
            child: Text(words.isEmpty ? 'Said by voice' : 'Heard: “$words”', style: tkText(size: 14, lineHeight: 1.35, color: TkTheme.tokens(context).text)),
          ),
          if (onChange != null) TkTextButton(label: 'Change', semantics: 'Change this payment', onTap: onChange),
        ],
      ),
    );
  }
}

/// Asks for the one thing [c] still needs; null when put away.
Future<PayAnswer?> askPayNeed(BuildContext context, Auth auth, VoiceCommand c, {String? wallet, String? problem}) =>
    showTkOpenSheet<PayAnswer>(context, (_) => PayAskSheet(auth: auth, command: c, wallet: wallet, problem: problem));

class PayAskSheet extends StatefulWidget {
  const PayAskSheet({super.key, required this.auth, required this.command, this.wallet, this.problem});
  final Auth auth;
  final VoiceCommand command;

  /// "From your wallet · ₦186,500", under how much.
  final String? wallet;

  /// Why the last answer was not one, in the server's words.
  final String? problem;

  @override
  State<PayAskSheet> createState() => _PayAskSheetState();
}

class _PayAskSheetState extends State<PayAskSheet> {
  late final _ask = payAskOf(widget.command)!;
  late final _typed = TextEditingController(text: _ask.need == 'number' ? groupedNumber(_ask.number) : '');

  /// Another amount: typed in place of the usual ones.
  late bool _typing = _ask.need == 'amount' && _choices.isEmpty;
  bool _busy = false;
  late String? _error = widget.problem ?? (_ask.problem.isEmpty ? null : _ask.problem);

  List<({String label, String value})> get _choices => [
    for (final x in widget.command.choices)
      if (x.value != 'continue') x,
  ];

  @override
  void dispose() {
    _typed.dispose();
    super.dispose();
  }

  void _give({String? value, String? words, bool say = false}) => Navigator.of(context).pop<PayAnswer>((value: value, words: words, say: say));

  Future<void> _anotherBank() async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.listPayBanks(account: _ask.number);
      if (!mounted) return;
      final v = await pickPayBank(context, r.banks, number: _ask.number);
      if (v != null && mounted) return _give(words: v);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _number() {
    final d = _typed.text.replaceAll(RegExp(r'\D'), '');
    final wrong = askedNumberProblem(d, _ask.category);
    if (wrong != null) return setState(() => _error = wrong);
    _give(words: d);
  }

  void _amount() {
    final kobo = nairaKobo(_typed.text);
    if (kobo == null || kobo <= 0) return setState(() => _error = 'Type how much, like 500.');
    _give(words: kobo % 100 == 0 ? '${kobo ~/ 100}' : (kobo / 100).toStringAsFixed(2));
  }

  TkListRow _row(String title, String icon, VoidCallback onTap) => TkListRow(title: title, icon: icon, trailing: const TkGoes(), onTap: _busy ? null : onTap);

  @override
  Widget build(BuildContext context) {
    final a = _ask;
    const gap = SizedBox(height: 16);
    final to = groupedNumber(a.number);
    final String title;
    String? sub;
    final List<Widget> kids;
    switch (a.need) {
      case 'amount':
        final what = switch (a.category) {
          'airtime' => ' airtime',
          'electricity' => ' electricity',
          _ => '',
        };
        title = 'How much$what?';
        sub = widget.wallet;
        kids = [
          if (to.isNotEmpty)
            TkListRow(
              leading: a.network.isEmpty ? null : NetworkMark(name: a.network, on: true),
              icon: a.network.isEmpty ? 'b-bank' : null,
              title: to,
              sub: a.category.isEmpty ? a.bank : '',
              chevron: false,
            ),
          if (_typing) ...[
            const SizedBox(height: 8),
            tkOnLine(
              TkKitField(
                label: 'Amount',
                child: TkTextBox(controller: _typed, money: true, prefix: '₦', figure: 31, autofocus: true),
              ),
            ),
            if (_error != null) _problem(),
            const SizedBox(height: 22),
            tkOnLine(TkCta(label: 'Continue', waits: false, onTap: _amount)),
            const SizedBox(height: 4),
            Center(child: TkTextButton(label: 'Say the amount', icon: 'b-mic', onTap: () => _give(say: true))),
          ] else ...[
            if (_error != null) ...[_problem(), gap],
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 8, 4, 10),
              child: TkAnswers(label: 'Amounts', answers: [for (final x in _choices) (x.label, () => _give(value: x.value))]),
            ),
            TkPanel(
              inset: 56,
              children: [_row('Another amount', 'b-money', () => setState(() => _typing = true)), _row('Say the amount', 'b-mic', () => _give(say: true))],
            ),
          ],
        ];
      case 'bank':
        title = 'Which bank?';
        sub = a.kobo > 0 ? '${naira(a.kobo)} to $to' : to;
        kids = [
          if (_error != null) _problem(),
          if (_choices.isNotEmpty) ...[
            const Padding(padding: EdgeInsets.only(bottom: 6), child: TkQuiet('These banks fit the number.')),
            TkPanel(
              inset: 66,
              children: [for (final x in _choices) TkListRow(title: x.label, titleLines: 2, letters: x.label, trailing: const TkGoes(), onTap: _busy ? null : () => _give(value: x.value))],
            ),
            const TkOpenLine(),
          ],
          TkPanel(inset: 56, children: [_row('Another bank', 'search', () => unawaited(_anotherBank())), _row('Say the bank', 'b-mic', () => _give(say: true))]),
        ];
      default:
        final n = a.number.length;
        final what = askedNumberName(a.category);
        title = switch (a.why) {
          _ when a.category.isNotEmpty => n > 0 ? 'Check the $what' : 'Which $what?',
          'digits' when n < 10 => n == 9 ? 'A digit is missing' : 'Some digits are missing',
          '' => 'Which account number?',
          _ => 'Check the number',
        };
        sub = a.category.isEmpty
            ? [if (a.kobo > 0) naira(a.kobo), if (a.bank.isNotEmpty) a.bank].join(' · ')
            : [
                if (a.kobo > 0) naira(a.kobo),
                if (a.network.isNotEmpty) a.network,
                a.category == 'tv' ? 'TV' : a.category,
              ].join(' ').replaceFirstMapped(RegExp('^[a-z]'), (m) => m[0]!.toUpperCase());
        final an = RegExp('^[AEIO]').hasMatch(a.bank) ? 'an' : 'a';
        final why = switch (a.why) {
          'digits' => 'I heard $n digits. Account numbers have 10.',
          'bank' => 'This is not $an ${a.bank} number. One digit may be wrong.',
          'none' => '${a.bank} has no account with this number. One digit may be wrong.',
          _ => '',
        };
        kids = [
          if (why.isNotEmpty) ...[TkQuiet(why), gap],
          tkOnLine(
            TkKitField(
              label: '${what[0].toUpperCase()}${what.substring(1)}',
              child: TkTextBox(controller: _typed, phone: true, max: 24),
            ),
          ),
          if (_error != null) _problem(),
          const SizedBox(height: 10),
          HeardWords(widget.command.words),
          const SizedBox(height: 20),
          tkOnLine(TkCta(label: 'Check the number', waits: false, onTap: _number)),
          const SizedBox(height: 4),
          Center(child: TkTextButton(label: 'Say the number again', icon: 'b-mic', onTap: () => _give(say: true))),
        ];
    }
    return TkSheet(
      title: title,
      crumb: (sub ?? '').isEmpty ? null : sub,
      fit: true,
      body: SingleChildScrollView(
        padding: EdgeInsets.fromLTRB(16, 6, 16, 18 + MediaQuery.paddingOf(context).bottom),
        child: Column(mainAxisSize: MainAxisSize.min, crossAxisAlignment: CrossAxisAlignment.stretch, children: kids),
      ),
    );
  }

  Widget _problem() => Padding(padding: const EdgeInsets.only(top: 8), child: TkWrong(_error!));
}

/// An account said, just paid: kept by a name in a tap, so next time the
/// name is said. Pops the name it is kept by; null when put away.
class SaveAccountSheet extends StatefulWidget {
  const SaveAccountSheet({super.key, required this.auth, required this.payment, required this.account, required this.name, required this.sent});
  final Auth auth;
  final Payment payment;

  /// The account number in full.
  final String account;

  /// The name offered, without its @.
  final String name;

  /// What was paid, in words, under the title.
  final String sent;

  @override
  State<SaveAccountSheet> createState() => _SaveAccountSheetState();
}

class _SaveAccountSheetState extends State<SaveAccountSheet> {
  late final _name = TextEditingController(text: '@${widget.name}');
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _name.addListener(() => setState(() => _error = null));
  }

  @override
  void dispose() {
    _name.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final problem = savedNameProblem(_name.text);
    if (problem != null) return setState(() => _error = problem);
    setState(() => (_busy = true, _error = null));
    final p = widget.payment;
    try {
      final r = await saveOrGroup(
        context,
        SavedApi(widget.auth, false),
        SavedObjectIn(kind: 'bank_account', name: cleanSavedName(_name.text), title: nameWritten(paymentName(p)), bankName: p.bankName, accountNumber: widget.account),
      );
      savedNow();
      if (mounted) Navigator.of(context).pop(r.saved.name);
    } on ApiError catch (e) {
      if (mounted) setState(() => (_busy = false, _error = e.has('name_taken') ? 'That name is taken: choose another.' : e.message));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final p = widget.payment;
    final said = nameWritten(cleanSavedName(_name.text).toUpperCase());
    final k = p.amountKobo % 100000 == 0 ? '${p.amountKobo ~/ 100000}k' : '${p.amountKobo ~/ 100}';
    return TkFormSheet(
      fit: true,
      secondUnder: true,
      title: 'Save this account?',
      crumb: widget.sent,
      wrong: _error,
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy ? null : () => unawaited(_save()),
      second: 'Not now',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkListRow(title: paymentName(p), titleLines: 2, letters: paymentName(p), sub: '${p.bankName} · ${groupedNumber(widget.account)}', subLines: 2, chevron: false),
        TkKitField(
          label: 'Name to call it up by',
          hint: said.isEmpty ? null : 'Next time, say “send $k to $said”.',
          child: TkTextBox(controller: _name, max: 33, plain: true),
        ),
      ],
    );
  }
}
