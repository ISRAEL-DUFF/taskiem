// A payment a company's app asks for (docs/spec/business-apps.md §14; the
// server's api/person_apps_pay.go): what its card knows and says, the account
// number made for it, and the most an app may be paid in a day. It is paid on
// Taskiem's own payment page (pay_from_wallet.dart); the card itself is drawn
// in biz_app_card.dart. The web's BizAppPay.tsx says the same.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show nairaKobo, nairaText;
import '../kit/mobile.dart';
import '../kit/open_money.dart';
import '../kit/sheet.dart' show TkKitField;
import 'approve.dart' show TkTextBox;
import 'biz_app_card.dart' show AppJson;
import 'biz_app_inside.dart' show appsInside;
import 'biz_apps.dart';
import 'my_chat.dart' show sayFailure;
import 'words.dart' show clock, naira;

String _s(Object? v) => v is String ? v : '';

class AppPay {
  AppPay(AppJson j)
    : id = _s(j['id']),
      amountKobo = j['amount_kobo'] is int ? j['amount_kobo'] as int : 0,
      what = _s(j['for']),
      to = _s(j['to']),
      fromWallet = j['from_wallet'] == true,
      paidAt = DateTime.tryParse(_s(j['paid_at'])),
      byBank = j['how'] == 'transfer',
      payment = _s(j['payment']),
      backKobo = j['back_kobo'] is int ? j['back_kobo'] as int : 0,
      shop = j['shop'] == true,
      mayPay = j['may_pay'] == true,
      askedBy = _s(j['asked_by']),
      paidBy = _s(j['paid_by']),
      approvedBy = _s(j['approved_by']),
      waitsFor = [for (final x in j['waits_for'] is List ? j['waits_for'] as List : const []) if (x is String) x];

  /// A business's, paid from its wallet; [mayPay]: by who reads it.
  final bool shop, mayPay;

  /// Who of the business asked, sent it and approved it, and the owners
  /// whose OK it waits for.
  final String askedBy, paidBy, approvedBy;
  final List<String> waitsFor;
  final String id, what;

  /// The registered name of who is paid, as Taskiem checked it.
  final String to;
  final int amountKobo, backKobo;
  final bool fromWallet, byBank;
  final DateTime? paidAt;

  /// The person's own payment, for its receipt.
  final String payment;

  String get amount => naira(amountKobo);

  /// What Taskiem says of it, under the company's own words ([said]).
  List<(String, String)> facts({required bool said}) => [if (said) ('To pay', amount), ('For', what), ('To', to), ('Fee', 'Free'), if (shop) ('From', 'Business wallet'), if (shop) ...people];

  /// Who of the business had a part in it.
  List<(String, String)> get people => [if (askedBy.isNotEmpty) ('Asked by', askedBy), if (paidBy.isNotEmpty && paidBy != askedBy) ('Paid by', paidBy), if (approvedBy.isNotEmpty) ('Approved by', approvedBy)];

  /// Whose OK it waits for: "Amaka or Tunde", any one of them.
  String get owners => waitsFor.isEmpty ? 'the owner' : waitsFor.length == 1 ? waitsFor.first : '${waitsFor.sublist(0, waitsFor.length - 1).join(', ')} or ${waitsFor.last}';

  /// Where it has got to once it is paid, until the company answers.
  List<({String title, String sub, String state})> steps(String name, String state, String note) {
    if (!const ['telling', 'later', 'untold'].contains(state)) return const [];
    final at = paidAt == null ? '' : clock(paidAt!);
    return [
      (title: shop && paidBy.isNotEmpty ? '$paidBy paid' : 'You paid', sub: [if (at.isNotEmpty) at, byBank ? 'By bank transfer' : shop ? 'From the business wallet' : 'From your wallet'].join(' · '), state: 'done'),
      (title: '$name has been paid', sub: at, state: 'done'),
      switch (state) {
        'later' => (title: note.isEmpty ? '$name is working on it' : note, sub: 'We tell you when it answers.', state: 'now'),
        'untold' => (title: '$name has not said it has it', sub: 'It has not answered us. Your money is with $name: talk to it, with your receipt.', state: 'now'),
        _ => (title: 'Asking $name to confirm', sub: '', state: 'now'),
      },
    ];
  }

  /// The line under it; [note] is what became of money that came for one that
  /// is over.
  String says(String name, String state, [String note = '']) => switch (state) {
    'paying' => shop ? 'The payment is on its way.' : 'Your payment is on its way.',
    'paid' => '$amount paid for $what${backKobo == 0 ? '' : ', ${backKobo >= amountKobo ? 'all of it' : naira(backKobo)} sent back'}',
    'declined' => '${shop ? 'Not now was said to this.' : 'You said not now.'} ${note.isEmpty ? 'Nothing was paid.' : note}',
    'cancelled' => '$name is not asking for this any more. ${note.isEmpty ? 'Nothing was paid.' : note}',
    'expired' => 'The time to pay this is over. Ask again if you still want it.',
    _ => backKobo == 0 ? '' : '${naira(backKobo)} was sent back.',
  };

  /// The word at its end, and how it is coloured.
  static (String, String)? stamp(String state) => switch (state) {
    'paying' => ('On its way', 'warn'),
    'approval' => ('Waiting', 'warn'),
    'telling' || 'later' || 'paid' => ('Paid', 'good'),
    'checking' => ('Checking', 'warn'),
    'untold' => ('Not confirmed', 'warn'),
    'declined' => ('Not paid', ''),
    'cancelled' || 'expired' => ('Over', ''),
    _ => null,
  };

  static bool moves(String state) => const ['paying', 'telling', 'checking'].contains(state);
}

/// The most an app may be paid in a day, changed; the app as it is after.
class AppDaySheet extends StatefulWidget {
  const AppDaySheet({super.key, required this.auth, required this.app});
  final Auth auth;
  final PersonApp app;

  @override
  State<AppDaySheet> createState() => _AppDaySheetState();
}

class _AppDaySheetState extends State<AppDaySheet> with TkSending {
  late final _box = TextEditingController(text: nairaText(widget.app.dayLimitKobo));

  @override
  void initState() {
    super.initState();
    _box.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _box.dispose();
    super.dispose();
  }

  int? get _kobo {
    final k = nairaKobo(_box.text);
    return k == null || k < 0 ? null : k;
  }

  Future<void> _save() async {
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(AppsApi(widget.auth).setDayLimit(widget.app.handle, _kobo!));
      if (mounted) Navigator.of(context).pop(got);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: appsInside(widget.auth) ? 'The most to pay ${widget.app.name} in a day' : 'Most you can pay ${widget.app.name} in a day',
    sub: appsInside(widget.auth) ? 'This is for the whole business. Your usual limits and approvals count too. At ₦0, it can be paid nothing from the business wallet.' : 'Your own daily limit counts too. At ₦0, it can be paid nothing from your wallet.',
    fit: true,
    action: busy ? 'Saving…' : 'Save',
    onAction: busy || _kobo == null ? null : _save,
    wrong: error,
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'How much, in naira',
            child: TkTextBox(controller: _box, money: true),
          ),
        ],
      ),
    ],
  );
}
