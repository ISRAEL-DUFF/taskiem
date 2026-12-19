// Who owes you (docs/spec/app-finishing-touches.md, items 2 and 3; the
// founder's drawings 1 to 10, 17 December 2026): the customer picker the
// debt forms use, Someone paid with what the money pays before it is
// recorded, the Who owes you card in the Taskiem chat, a customer's sheet
// (Record payment, Send a reminder, Merge), and the Payment recorded card.
// All of it reads /v1/debtors (api/debtors.go).

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show errorWords, nairaKobo;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/look.dart' show TkCallout, TkFace, tkFigure;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/sheet.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'alerts.dart' show AlertPill, alertCardLook;
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;
import 'receipts.dart' show openReceiptPage;
import 'words.dart' show initialsOf, naira;

/// Told when a payment, a merge or a reminder changed who owes from outside
/// the chat's own words (a sheet): the Taskiem chat reads itself again, and
/// a Who owes you card reads its list again.
final owingChanged = ValueNotifier<int>(0);

/// The names the picker chose, by customer id: a form's values carry the
/// id, and what was asked is shown by name (`shownValue`).
final pickedNames = <String, String>{};

/// A form's value as the person reads it: a picked customer by their name.
String shownValue(ChatField f, String v) => f.picker == 'customer' ? (pickedNames[v] ?? v) : v;

/// "1 debt", "3 debts".
String debtsWords(int n) => n == 1 ? '1 debt' : '$n debts';

/// How late, or when due soon: "38 days late", "1 day late", "due Fri"; ''
/// otherwise.
String lateWords(Debtor d, DateTime now) {
  if (d.daysLate > 0) return d.daysLate == 1 ? '1 day late' : '${d.daysLate} days late';
  if (d.dueSoon && d.oldestDue != null) return 'due ${dueDay(d.oldestDue!, now)}';
  return '';
}

const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// A due date as said: "today", "tomorrow", the weekday within the week,
/// else "20 Dec".
String dueDay(String on, DateTime now) {
  final d = DateTime.tryParse(on);
  if (d == null) return on;
  final today = DateTime(now.year, now.month, now.day);
  final days = DateTime(d.year, d.month, d.day).difference(today).inDays;
  if (days == 0) return 'today';
  if (days == 1) return 'tomorrow';
  if (days > 1 && days < 7) return _days[d.weekday - 1];
  return '${d.day} ${_months[d.month - 1]}';
}

/// What a customer owes, in a picker's or a sheet's line: "Owes ₦55,000 ·
/// 1 debt", then how late.
String owesLine(Debtor d, DateTime now) {
  // Found outside the book: where, as the chat's pick says it.
  final from = switch (d.from) {
    'link' => 'A linked business',
    'chat' => 'Chatted with you',
    'saved' => 'Saved',
    _ => null,
  };
  if (from != null) return from;
  if (d.owedKobo <= 0) return d.creditKobo > 0 ? 'Owes nothing · ${naira(d.creditKobo)} credit' : 'Owes nothing';
  final late = lateWords(d, now);
  return ['Owes ${naira(d.owedKobo)}', debtsWords(d.open), if (late.isNotEmpty) late].join(' · ');
}

/// Red when late, amber when due soon, else grey.
Color owesColor(BuildContext context, Debtor d) {
  final look = TkLook.of(context);
  if (d.daysLate > 0) return look.redInk;
  if (d.dueSoon) return look.orangeInk;
  return TkTheme.tokens(context).muted;
}

/// A customer as one row: their face, name, what they owe.
Widget debtorRow(BuildContext context, Debtor d, {VoidCallback? onTap, bool amount = false, String? title, DateTime? now}) {
  final at = now ?? DateTime.now();
  return TkListRow(
    face: TkFace(initialsOf(d.name), size: 40),
    title: title ?? d.name,
    titleLines: 2,
    sub: amount ? _rowLine(d, at) : owesLine(d, at),
    subColor: owesColor(context, d),
    amountKobo: amount ? d.owedKobo : null,
    chevron: false,
    onTap: onTap,
    semanticsLabel: '${d.name}. ${owesLine(d, at)}',
  );
}

/// The card's line under a name: how late, or how many debts.
String _rowLine(Debtor d, DateTime now) {
  final late = lateWords(d, now);
  if (d.daysLate > 0) return late;
  return [debtsWords(d.open), if (late.isNotEmpty) late].join(' · ');
}

/// The customer picked, in its soft box with Change (drawings 3, 7, 8).
class PickedCustomer extends StatelessWidget {
  const PickedCustomer({super.key, required this.name, required this.line, this.lineColor, this.onChange});
  final String name;
  final String line;
  final Color? lineColor;
  final VoidCallback? onChange;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(12, 10, 8, 10),
      decoration: tkFieldBox(context, radius: 14),
      child: Row(
        children: [
          TkFace(initialsOf(name), size: 40),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  name,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: 16, weight: 600, lineHeight: 1.3, color: t.text),
                ),
                if (line.isNotEmpty) Text(line, style: tkText(size: 13.5, lineHeight: 1.35, color: lineColor ?? t.muted)),
              ],
            ),
          ),
          if (onChange != null)
            TapArea(
              child: TkLink(label: 'Change', bold: true, onTap: onChange),
            ),
        ],
      ),
    );
  }
}

/// The customer picker (drawings 1 and 2): typing searches the customers,
/// each with what they owe; a name that is no one's exactly asks "Did you
/// mean" before "+ New customer" (with [allowNew]). Its [controller] holds
/// what the form sends: the customer's id, or the new name typed.
class CustomerPickField extends StatefulWidget {
  const CustomerPickField({super.key, required this.auth, required this.controller, this.allowNew = false, this.onPicked, this.initial = ''});
  final Auth auth;
  final TextEditingController controller;
  final bool allowNew;

  /// A customer picked (null: someone new, or picked again).
  final ValueChanged<Debtor?>? onPicked;

  /// What the form was opened with (a name Taskiem took from the words).
  final String initial;

  @override
  State<CustomerPickField> createState() => _CustomerPickFieldState();
}

class _CustomerPickFieldState extends State<CustomerPickField> {
  late final _typed = TextEditingController(text: widget.initial);
  Debtor? _picked;
  String? _newName;
  List<Debtor> _found = const [];
  bool _exact = false;
  String _asked = '';
  Timer? _wait;

  @override
  void initState() {
    super.initState();
    _typed.addListener(_typing);
    if (widget.initial.trim().isNotEmpty) _search();
  }

  @override
  void dispose() {
    _wait?.cancel();
    _typed.dispose();
    super.dispose();
  }

  void _typing() {
    _wait?.cancel();
    _wait = Timer(const Duration(milliseconds: 250), _search);
    setState(() {});
  }

  Future<void> _search() async {
    final q = _typed.text.trim();
    if (q.isEmpty) {
      if (mounted) setState(() => (_found = const [], _asked = ''));
      return;
    }
    try {
      final r = await widget.auth.api.searchDebtors(q: q);
      if (!mounted || _typed.text.trim() != q) return;
      setState(() {
        _found = r.matches;
        _exact = r.exact;
        _asked = q;
      });
    } on Object {
      // Searching failed: what is typed stays, as a new name where allowed.
    }
  }

  void _pick(Debtor d) {
    pickedNames[d.customerId] = d.name;
    setState(() => (_picked = d, _newName = null));
    widget.controller.text = d.customerId;
    widget.onPicked?.call(d);
  }

  void _new(String name) {
    setState(() => (_picked = null, _newName = name));
    widget.controller.text = name;
    widget.onPicked?.call(null);
  }

  void _again() {
    setState(() => (_picked = null, _newName = null));
    widget.controller.text = '';
    widget.onPicked?.call(null);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = DateTime.now();
    final p = _picked;
    if (p != null) return PickedCustomer(name: p.name, line: owesLine(p, now), lineColor: owesColor(context, p), onChange: _again);
    if (_newName != null) return PickedCustomer(name: _newName!, line: 'New customer', onChange: _again);
    final q = _typed.text.trim();
    final searched = q.isNotEmpty && _asked == q;
    final didYouMean = widget.allowNew && searched && !_exact && _found.isNotEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkTextBox(controller: _typed, size: 15, height: 46, max: 120, voice: false, hint: 'Type a name'),
        if (didYouMean)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Text('No customer is called that. Did you mean', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
          ),
        if (q.isNotEmpty)
          for (final d in _found.take(6)) debtorRow(context, d, now: now, onTap: () => _pick(d)),
        if (widget.allowNew && q.isNotEmpty && !_exact)
          TkListRow(
            face: TkFace('+', size: 40, colors: [look.soft, look.accent]),
            title: didYouMean ? 'No, a new customer “$q”' : 'New customer “$q”',
            titleLines: 2,
            chevron: false,
            onTap: () => _new(q),
          ),
        if (!widget.allowNew && searched && _found.isEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Text('No customer is called that.', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
          ),
      ],
    );
  }
}

// --- Someone paid (drawings 3, 7 and 8) ---

final _channelRe = RegExp(r'^[a-z0-9][a-z0-9_.-]{0,40}(/[a-z0-9][a-z0-9_.-]{0,40})?$');

/// An account's name as typed for a transfer ("GTBank shop", "gtbank/shop")
/// as the money log keeps one (moneylog.ValidChannel): small letters, a
/// space a dash; null when it cannot be one.
String? accountChannel(String typed) {
  final c = typed.trim().toLowerCase().replaceAll(RegExp(r'\s+'), '-');
  return _channelRe.hasMatch(c) ? c : null;
}

/// Opens Someone paid; [who] already picked from a card or a sheet.
/// [name] and [amount]: what Taskiem took from the words, to start with.
Future<void> openSomeonePaid(BuildContext context, Auth auth, {Debtor? who, bool inChat = false, String name = '', String amount = ''}) => showTkSheet<void>(
  context,
  (_) => TkAppLook(
    child: SomeonePaidSheet(auth: auth, who: who, inChat: inChat, name: name, amount: amount),
  ),
);

class SomeonePaidSheet extends StatefulWidget {
  const SomeonePaidSheet({super.key, required this.auth, this.who, this.inChat = false, this.name = '', this.amount = ''});
  final Auth auth;
  final Debtor? who;
  final String name;
  final String amount;

  /// Opened from the Taskiem chat: the payment's card stays there.
  final bool inChat;

  @override
  State<SomeonePaidSheet> createState() => _SomeonePaidSheetState();
}

class _SomeonePaidSheetState extends State<SomeonePaidSheet> {
  late Debtor? _who = widget.who;
  final _pickedId = TextEditingController();
  late final _amount = TextEditingController(text: widget.amount);
  String _how = 'cash';
  List<ListDebtAccountsResponseAccountsItem>? _accounts;
  String? _channel;

  /// Another account, named here (none known, or Another account chosen).
  bool _another = false;
  final _accountName = TextEditingController();

  /// The account the transfer went into: one known, or the one named.
  String? get _into => _another ? accountChannel(_accountName.text) : _channel;
  PlanDebtPaymentResponse? _plan;
  List<String> _first = const [];
  bool _busy = false;
  Timer? _wait;

  /// One payment, one key: tried again it is recorded once.
  final _keys = <String, String>{};

  int get _kobo => nairaKobo(_amount.text) ?? 0;

  @override
  void initState() {
    super.initState();
    _amount.addListener(() {
      setState(() {});
      _wait?.cancel();
      _wait = Timer(const Duration(milliseconds: 300), _preview);
    });
    if (_who != null && _kobo > 0) unawaited(_preview());
    _accountName.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _wait?.cancel();
    _pickedId.dispose();
    _accountName.dispose();
    _amount.dispose();
    super.dispose();
  }

  Future<void> _preview() async {
    final who = _who;
    final kobo = _kobo;
    if (who == null || kobo <= 0) {
      if (mounted && _plan != null) setState(() => _plan = null);
      return;
    }
    try {
      final p = await widget.auth.api.planDebtPayment(
        body: DebtPaymentIn(customerId: who.customerId, amountKobo: kobo, first: _first.isEmpty ? null : _first),
      );
      if (mounted && _who?.customerId == who.customerId && _kobo == kobo) setState(() => _plan = p);
    } on Object {
      if (mounted) setState(() => _plan = null);
    }
  }

  Future<void> _transfer() async {
    setState(() => _how = 'transfer');
    if (_accounts == null) {
      try {
        final r = await widget.auth.api.listDebtAccounts();
        if (!mounted) return;
        final mine = r.accounts.where((a) => a.reported != true).toList();
        setState(() {
          _accounts = r.accounts;
          if (mine.length == 1) _channel = mine.first.channel;
          // None known: the account is named here, as the chat asks.
          if (mine.isEmpty) _another = true;
        });
      } on Object catch (e) {
        if (mounted) showTkToast(context, errorWords(e), error: true);
      }
    }
  }

  Future<void> _pickAccount() async {
    final mine = (_accounts ?? const []).where((a) => a.reported != true).toList();
    final v = await pickOneOf(
      context,
      title: 'Into which account?',
      choices: [for (final a in mine) (a.channel, a.name, ''), ('', 'Another account', 'Name it, like gtbank/shop')],
      value: _another ? '' : _channel,
    );
    if (v != null && mounted) setState(() => v.isEmpty ? _another = true : (_channel = v, _another = false));
  }

  Future<void> _choose() async {
    final p = _plan;
    if (p == null) return;
    final all = [...p.parts, ...p.open];
    final v = await pickOneOf(
      context,
      title: 'Which does it pay first?',
      choices: [for (final x in all) (x.invoiceId, '${x.number} · ${x.description}', naira(x.dueKobo))],
      value: _first.firstOrNull ?? p.parts.firstOrNull?.invoiceId,
    );
    if (v == null || !mounted) return;
    setState(() => _first = [v]);
    unawaited(_preview());
  }

  Future<void> _record() async {
    final who = _who;
    final kobo = _kobo;
    if (who == null || kobo <= 0) return;
    final sig = '${who.customerId}|$kobo|$_how|${_into ?? ''}|${_first.join(',')}';
    final key = _keys[sig] ??= 'paid-${uuid4()}';
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.recordDebtPayment(
        body: DebtPaymentIn(
          customerId: who.customerId,
          amountKobo: kobo,
          how: _how,
          channel: _how == 'transfer' ? _into : null,
          first: _first.isEmpty ? null : _first,
          inChat: widget.inChat ? true : null,
        ),
        idempotencyKey: key,
      );
      owingChanged.value++;
      if (!mounted) return;
      final nav = Navigator.of(context);
      if (!widget.inChat) showTkToast(context, 'Recorded ${naira(r.amountKobo)} from ${r.name}');
      unawaited(nav.maybePop());
    } on Object catch (e) {
      if (mounted) {
        setState(() => _busy = false);
        showTkToast(context, errorWords(e), error: true);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = DateTime.now();
    final who = _who;
    final kobo = _kobo;
    final p = _plan != null && who != null && _plan!.customerId == who.customerId && _plan!.amountKobo == kobo ? _plan : null;
    final mine = (_accounts ?? const []).where((a) => a.reported != true).toList();
    final transferReady = _how != 'transfer' || (_into != null && _into!.isNotEmpty);
    final badName = _another && _accountName.text.trim().isNotEmpty && accountChannel(_accountName.text) == null;
    final ready = who != null && kobo > 0 && transferReady && !_busy;
    String? foot;
    if (p != null) foot = p.leftKobo > 0 ? 'Still owing after this: ${naira(p.leftKobo)}' : '${who!.name} will owe nothing';
    return TkFormSheet(
      title: 'Someone paid',
      action: _busy ? 'Recording…' : (kobo > 0 ? 'Record ${naira(kobo)}' : 'Record payment'),
      onAction: ready ? _record : null,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).maybePop(),
      foot: foot,
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Who paid?',
              field: false,
              child: who != null
                  ? PickedCustomer(name: who.name, line: owesLine(who, now), lineColor: owesColor(context, who), onChange: () => setState(() => (_who = null, _plan = null, _first = const [])))
                  : CustomerPickField(
                      auth: widget.auth,
                      controller: _pickedId,
                      initial: widget.name,
                      onPicked: (d) {
                        setState(() => (_who = d, _first = const []));
                        unawaited(_preview());
                      },
                    ),
            ),
            TkKitField(
              label: 'How much?',
              child: TkTextBox(controller: _amount, size: 15, height: 46, money: true, prefix: '₦'),
            ),
            TkKitField(
              label: 'How did they pay?',
              field: false,
              child: TkChips<String>(
                label: 'How did they pay?',
                padding: EdgeInsets.zero,
                chips: const [('cash', 'Cash'), ('transfer', 'Transfer')],
                on: _how,
                onPick: (v) => v == 'transfer' ? unawaited(_transfer()) : setState(() => _how = v),
              ),
            ),
            if (_how == 'transfer' && _accounts != null && mine.isNotEmpty)
              TkKitField(
                label: 'Into which account?',
                field: false,
                child: TkPickBox(
                  label: 'Into which account?',
                  shown: _another ? 'Another account' : (mine.where((a) => a.channel == _channel).firstOrNull?.name ?? 'Choose…'),
                  onTap: () => unawaited(_pickAccount()),
                ),
              ),
            // An account Taskiem doesn't know yet: named here, as the chat
            // asks for it.
            if (_how == 'transfer' && _accounts != null && _another)
              TkKitField(
                label: 'What do you call that account?',
                hint: badName ? 'Use letters and digits, and one / at most, like gtbank/shop' : 'Its bank and a short name, like gtbank/shop',
                child: TkTextBox(controller: _accountName, size: 15, height: 46, max: 80, voice: false, hint: 'gtbank/shop'),
              ),
          ],
        ),
        if (p != null && p.parts.isNotEmpty)
          TkSection(
            title: p.parts.length > 1 ? 'It pays, oldest first' : 'It pays',
            trailing: p.parts.length + p.open.length > 1
                ? TapArea(
                    child: TkLink(label: 'Choose', bold: true, onTap: () => unawaited(_choose())),
                  )
                : null,
            children: [
              for (final x in p.parts)
                TkListRow(
                  icon: x.full ? 'b-check-ring' : 'b-receipt',
                  subLines: 2,
                  title: x.description.isEmpty ? x.number : '${x.number} · ${x.description}',
                  titleLines: 2,
                  sub: [if (x.dueOn != null) 'due ${dueDay(x.dueOn!, now)}', if (x.daysLate > 0) x.daysLate == 1 ? '1 day late' : '${x.daysLate} days late'].join(' · '),
                  subColor: x.daysLate > 0 ? look.redInk : t.muted,
                  amountKobo: x.dueKobo,
                  amountSub: x.full ? 'Paid in full' : '${naira(x.paysKobo)} of it',
                  amountSubColor: look.accent,
                  chevron: false,
                ),
            ],
          ),
        if (p != null && p.creditKobo > 0)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: TkCallout(
              leading: TkIcon('b-alert', size: 22, color: look.teal),
              title: '${naira(p.creditKobo)} more than they owe',
              sub: 'It is kept as credit for ${who!.name}, taken off their next invoice.',
              color: look.teal,
            ),
          ),
      ],
    );
  }
}

// --- The Who owes you card (drawings 4 and 5) ---

/// The `debtors` card's body: what was owed when asked.
class DebtorsCardData {
  const DebtorsCardData({required this.totalKobo, required this.count});
  final int totalKobo;
  final int count;

  static DebtorsCardData? parse(String text) {
    try {
      final j = jsonDecode(text);
      if (j is! Map) return null;
      return DebtorsCardData(totalKobo: (j['total_kobo'] as num?)?.toInt() ?? 0, count: (j['count'] as num?)?.toInt() ?? 0);
    } on Object {
      return null;
    }
  }
}

/// The card's shell, as the Taskiem chat's other cards (alertCardLook).
Widget _cardShell(BuildContext context, {required String label, required List<Widget> children}) {
  final t = TkTheme.tokens(context);
  final dark = TkTheme.of(context).mode == TkMode.dark;
  return Align(
    alignment: Alignment.centerLeft,
    child: Container(
      constraints: const BoxConstraints(maxWidth: 480),
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Semantics(
        container: true,
        label: label,
        child: Container(
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
          decoration: alertCardLook(t, dark),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: children),
        ),
      ),
    ),
  );
}

Widget _buttons(List<Widget> two) => Padding(
  padding: const EdgeInsets.only(top: 12),
  child: Row(
    children: [
      Expanded(child: two[0]),
      const SizedBox(width: 8),
      Expanded(child: two[1]),
    ],
  ),
);

/// Who owes you, as a card: the total, a row each, late first; two who may
/// be one, to merge; Remind all and Record payment. The list is read live,
/// so it is right whenever the chat is read.
class DebtorsChatCard extends StatefulWidget {
  const DebtorsChatCard({super.key, required this.auth, required this.card, this.now});
  final Auth auth;
  final DebtorsCardData card;
  final DateTime Function()? now;

  @override
  State<DebtorsChatCard> createState() => _DebtorsChatCardState();
}

class _DebtorsChatCardState extends State<DebtorsChatCard> {
  ListDebtorsResponse? _list;
  bool _busy = false;
  bool _all = false;

  @override
  void initState() {
    super.initState();
    owingChanged.addListener(_load);
    unawaited(_load());
  }

  @override
  void dispose() {
    owingChanged.removeListener(_load);
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listDebtors();
      if (mounted) setState(() => _list = r);
    } on Object {
      // The card keeps what was owed when asked.
    }
  }

  Future<void> _remindAll(int n) async {
    final sure = await askSure(context, title: 'Send to $n customers?', body: 'Each gets what they owe and a way to pay.', ok: 'Send');
    if (!sure || !mounted) return;
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.remindDebtors(body: const RemindDebtorsRequest(all: true), idempotencyKey: 'remind-${uuid4()}');
      if (!mounted) return;
      final missed = r.reminded.length - r.sent;
      showTkToast(context, r.sent == 0 ? 'Nothing went: no one could be reached' : (missed > 0 ? 'Sent to ${r.sent}; $missed could not be reached' : 'Sent to ${r.sent}'), error: r.sent == 0);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = widget.now?.call() ?? DateTime.now();
    final l = _list;
    final total = l?.totalKobo ?? widget.card.totalKobo;
    final list = l?.debtors ?? const <Debtor>[];
    final count = l == null ? widget.card.count : list.length;
    final late = list.where((d) => d.daysLate > 0).length;
    final may = widget.auth.can('invoice.manage');
    final shown = _all ? list : list.take(6).toList();
    final merge = l != null && l.canMerge ? l.merges.firstOrNull : null;
    if (l != null && list.isEmpty) {
      return _cardShell(
        context,
        label: 'Who owes you: nobody',
        children: [
          Text('Who owes you', style: tkText(size: 13, weight: 500, color: t.muted)),
          const SizedBox(height: 4),
          Text('Nobody owes you anything now.', style: tkText(size: 15, lineHeight: 1.35, color: t.text)),
        ],
      );
    }
    return _cardShell(
      context,
      label: 'Who owes you: ${naira(total)}',
      children: [
        Text('Who owes you', style: tkText(size: 13, weight: 500, color: t.muted)),
        const SizedBox(height: 2),
        Text(naira(total), style: tkFigure(context)),
        const SizedBox(height: 2),
        Text([count == 1 ? '1 customer' : '$count customers', if (late > 0) '$late late'].join(' · '), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
        const SizedBox(height: 4),
        for (final d in shown) debtorRow(context, d, amount: true, now: now, onTap: () => unawaited(openCustomerOwing(context, widget.auth, d))),
        if (list.length > shown.length)
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: TapArea(
              child: TkLink(label: 'Show all ${list.length}', bold: true, onTap: () => setState(() => _all = true)),
            ),
          ),
        if (merge != null)
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Container(
              padding: const EdgeInsets.fromLTRB(12, 10, 8, 10),
              decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(12)),
              child: Row(
                children: [
                  Expanded(
                    child: Text('${merge.a.name} and ${merge.b.name} may be the same customer.', style: tkText(size: 14, lineHeight: 1.35, color: t.text)),
                  ),
                  TapArea(
                    child: TkLink(label: 'Merge', bold: true, onTap: () => unawaited(mergeTwo(context, widget.auth, merge.a, merge.b))),
                  ),
                ],
              ),
            ),
          ),
        if (may)
          _buttons([
            TapArea(
              child: AlertPill(label: 'Remind all', named: 'Who owes you', kind: 'soft', height: 44, onTap: _busy || list.isEmpty ? null : () => unawaited(_remindAll(list.length))),
            ),
            TapArea(
              child: AlertPill(label: 'Record payment', named: 'Who owes you', height: 44, onTap: () => unawaited(openSomeonePaid(context, widget.auth, inChat: true))),
            ),
          ]),
      ],
    );
  }
}

/// Two customers made one, by the owner: which name to keep is asked
/// (the other's debts, payments and credit become its), then Undo in the
/// toast.
Future<void> mergeTwo(BuildContext context, Auth auth, Debtor a, Debtor b) async {
  final keep = await pickOneOf(
    context,
    title: 'Keep which name?',
    note: 'The other’s debts, payments and credit move to the one you keep. You can undo it.',
    choices: [(a.customerId, a.name, owesLine(a, DateTime.now())), (b.customerId, b.name, owesLine(b, DateTime.now()))],
  );
  if (keep == null || !context.mounted) return;
  final into = keep == a.customerId ? a : b;
  final from = keep == a.customerId ? b : a;
  try {
    final m = await auth.api.mergeDebtors(
      body: MergeDebtorsRequest(from: from.customerId, into: into.customerId),
    );
    owingChanged.value++;
    if (!context.mounted) return;
    showTkToast(
      context,
      'Merged ${m.fromName} into ${m.intoName}',
      action: 'Undo',
      onAction: () => unawaited(
        auth.api
            .undoDebtorMerge(id: m.id)
            .then(
              (_) => owingChanged.value++,
              onError: (Object e) {
                if (context.mounted) showTkToast(context, errorWords(e), error: true);
              },
            ),
      ),
    );
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
  }
}

// --- A customer's sheet (drawing 6) ---

Future<void> openCustomerOwing(BuildContext context, Auth auth, Debtor d) => showTkSheet<void>(
  context,
  (_) => TkAppLook(
    child: CustomerOwingSheet(auth: auth, debtor: d),
  ),
);

/// One customer: what they owe, each debt, Record payment, Send a
/// reminder, Merge with another customer (the owner).
class CustomerOwingSheet extends StatefulWidget {
  const CustomerOwingSheet({super.key, required this.auth, required this.debtor});
  final Auth auth;
  final Debtor debtor;

  @override
  State<CustomerOwingSheet> createState() => _CustomerOwingSheetState();
}

class _CustomerOwingSheetState extends State<CustomerOwingSheet> {
  PlanDebtPaymentResponse? _debts;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  /// Their debts, oldest first: what paying all of it would pay.
  Future<void> _load() async {
    final d = widget.debtor;
    if (d.owedKobo <= 0) return;
    try {
      final r = await widget.auth.api.planDebtPayment(
        body: DebtPaymentIn(customerId: d.customerId, amountKobo: d.owedKobo),
      );
      if (mounted) setState(() => _debts = r);
    } on Object {
      // The sheet keeps what the row said.
    }
  }

  Future<void> _remind() async {
    final d = widget.debtor;
    final sure = await askSure(context, title: 'Send ${d.name} a reminder?', body: 'They get what they owe, ${naira(d.owedKobo)}, and a way to pay.', ok: 'Send');
    if (!sure || !mounted) return;
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.remindDebtors(
        body: RemindDebtorsRequest(customerId: d.customerId),
        idempotencyKey: 'remind-${uuid4()}',
      );
      if (!mounted) return;
      final one = r.reminded.firstOrNull;
      if (r.sent > 0) {
        showTkToast(context, 'Reminder sent to ${d.name}');
      } else {
        showTkToast(context, one?.why ?? 'Nothing went to ${d.name}', error: true);
      }
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _merge() async {
    final d = widget.debtor;
    ListDebtorsResponse list;
    try {
      list = await widget.auth.api.listDebtors();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
      return;
    }
    if (!mounted) return;
    final others = list.debtors.where((x) => x.customerId != d.customerId).toList();
    final v = await pickOneOf(
      context,
      title: 'Merge ${d.name} with',
      choices: [for (final x in others) (x.customerId, x.name, owesLine(x, DateTime.now()))],
      searchHint: others.length > 8 ? 'Search customers' : null,
    );
    final other = others.where((x) => x.customerId == v).firstOrNull;
    if (other == null || !mounted) return;
    final nav = Navigator.of(context);
    await mergeTwo(context, widget.auth, d, other);
    unawaited(nav.maybePop());
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final d = widget.debtor;
    final now = DateTime.now();
    final debts = _debts;
    final contact = d.phone ?? d.email ?? '';
    final owner = (widget.auth.me?.roles as List?)?.contains('owner') ?? false;
    return TkSheet(
      title: d.name,
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.symmetric(horizontal: 16),
        children: [
          Row(
            children: [
              TkFace(initialsOf(d.name), size: 44),
              const SizedBox(width: 12),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(d.owedKobo > 0 ? 'Owes ${naira(d.owedKobo)}' : 'Owes nothing', style: tkText(size: 18, weight: 700, lineHeight: 1.3, color: t.text)),
                    Text(
                      [debtsWords(d.open), if (lateWords(d, now).isNotEmpty) lateWords(d, now), if (contact.isNotEmpty) contact, if (d.creditKobo > 0) '${naira(d.creditKobo)} credit'].join(' · '),
                      style: tkText(size: 13.5, lineHeight: 1.35, color: owesColor(context, d)),
                    ),
                  ],
                ),
              ),
            ],
          ),
          if (debts != null && debts.parts.isNotEmpty)
            TkSection(
              title: 'What they owe',
              children: [
                for (final x in debts.parts)
                  TkListRow(
                    icon: 'b-receipt',
                    subLines: 2,
                    title: x.description.isEmpty ? x.number : x.description,
                    titleLines: 2,
                    sub: [x.number, if (x.dueOn != null) 'due ${dueDay(x.dueOn!, now)}', if (x.daysLate > 0) x.daysLate == 1 ? '1 day late' : '${x.daysLate} days late'].join(' · '),
                    subColor: x.daysLate > 0 ? look.redInk : t.muted,
                    amountKobo: x.dueKobo,
                    chevron: false,
                  ),
              ],
            ),
          const SizedBox(height: 16),
          if (widget.auth.can('invoice.manage')) ...[
            TkCta(
              label: 'Record payment',
              waits: false,
              onTap: () {
                Navigator.of(context).pop();
                unawaited(openSomeonePaid(context, widget.auth, who: d, inChat: true));
              },
            ),
            const SizedBox(height: 10),
            TkSmallButton(label: _busy ? 'Sending…' : 'Send a reminder', onPressed: _busy || d.owedKobo <= 0 ? null : () => unawaited(_remind())),
            if (owner) ...[const SizedBox(height: 10), TkSmallButton(label: 'Merge with another customer', onPressed: () => unawaited(_merge()))],
          ],
          const SizedBox(height: 8),
        ],
      ),
    );
  }
}

// --- Payment recorded (drawings 9 and 10) ---

/// A `debt_paid` card's body.
class DebtPaidData {
  const DebtPaidData({
    required this.entryId,
    required this.customerId,
    required this.name,
    required this.amountKobo,
    required this.how,
    required this.parts,
    required this.owedKobo,
    required this.creditKobo,
  });
  final String entryId;
  final String customerId;
  final String name;
  final int amountKobo;
  final String how;
  final List<({String invoiceId, String number, int amountKobo, bool paid})> parts;
  final int owedKobo;
  final int creditKobo;

  static DebtPaidData? parse(String text) {
    try {
      final j = jsonDecode(text);
      if (j is! Map) return null;
      return DebtPaidData(
        entryId: '${j['entry_id']}',
        customerId: '${j['customer_id'] ?? ''}',
        name: '${j['name'] ?? ''}',
        amountKobo: (j['amount_kobo'] as num?)?.toInt() ?? 0,
        how: '${j['how'] ?? 'cash'}',
        parts: [
          for (final p in (j['parts'] as List? ?? const []))
            if (p is Map) (invoiceId: '${p['invoice_id']}', number: '${p['number']}', amountKobo: (p['amount_kobo'] as num?)?.toInt() ?? 0, paid: p['paid'] == true),
        ],
        owedKobo: (j['owed_kobo'] as num?)?.toInt() ?? 0,
        creditKobo: (j['credit_kobo'] as num?)?.toInt() ?? 0,
      );
    } on Object {
      return null;
    }
  }
}

/// Payment recorded: the amount, from whom and how, each invoice it paid,
/// what is kept as credit, what they still owe; Undo and the receipt.
class DebtPaidChatCard extends StatefulWidget {
  const DebtPaidChatCard({super.key, required this.auth, required this.card, this.at});
  final Auth auth;
  final DebtPaidData card;
  final DateTime? at;

  @override
  State<DebtPaidChatCard> createState() => _DebtPaidChatCardState();
}

class _DebtPaidChatCardState extends State<DebtPaidChatCard> {
  bool _busy = false;
  bool _undone = false;

  Future<void> _undo() async {
    final c = widget.card;
    final sure = await askSure(context, title: 'Undo this payment?', body: '${c.name} will owe what it paid again.', ok: 'Undo', danger: true);
    if (!sure || !mounted) return;
    setState(() => _busy = true);
    try {
      await widget.auth.api.undoDebtPayment(entry: c.entryId);
      owingChanged.value++;
      if (!mounted) return;
      setState(() => _undone = true);
      showTkToast(context, 'Payment undone');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _receipt() async {
    final c = widget.card;
    final paid = c.parts.where((p) => p.paid).firstOrNull ?? c.parts.firstOrNull;
    if (paid == null) return;
    try {
      final r = await widget.auth.api.listInvoiceReceipts(id: paid.invoiceId);
      final last = r.receipts.where((x) => !x.voided).lastOrNull;
      if (!mounted) return;
      if (last == null) {
        showTkToast(context, 'No receipt for it yet');
        return;
      }
      await openReceiptPage(context, widget.auth, last, business: widget.auth.me?.tenantName ?? '', from: c.name, pdfPath: '/v1/receipts/${Uri.encodeComponent(last.id)}/pdf');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final c = widget.card;
    final how = c.how == 'transfer' ? 'Transfer' : 'Cash';
    final may = widget.auth.can('invoice.manage');
    return _cardShell(
      context,
      label: 'Payment recorded: ${naira(c.amountKobo)} from ${c.name}',
      children: [
        Text(_undone ? 'Payment undone' : 'Payment recorded', style: tkText(size: 13, weight: 500, color: _undone ? look.redInk : t.muted)),
        const SizedBox(height: 2),
        Text(naira(c.amountKobo), style: tkFigure(context).copyWith(decoration: _undone ? TextDecoration.lineThrough : null)),
        const SizedBox(height: 2),
        Text('From ${c.name} · $how', style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
        const SizedBox(height: 4),
        for (final p in c.parts) TkListRow(icon: p.paid ? 'b-check-ring' : 'b-receipt', title: p.number, sub: p.paid ? 'Paid' : 'Part paid', subColor: p.paid ? look.accent : t.muted, amountKobo: p.amountKobo, chevron: false),
        if (c.creditKobo > 0) TkListRow(icon: 'b-wallet', subLines: 2, title: 'Kept as credit', sub: 'Taken off ${c.name}’s next invoice', amountKobo: c.creditKobo, chevron: false),
        Padding(
          padding: const EdgeInsets.only(top: 8),
          child: Text(
            _undone ? '${c.name} owes what it paid again.' : (c.owedKobo > 0 ? '${c.name} still owes ${naira(c.owedKobo)}.' : '${c.name} owes nothing now.'),
            style: tkText(size: 14, lineHeight: 1.35, color: t.muted),
          ),
        ),
        if (may && !_undone)
          _buttons([
            TapArea(
              child: AlertPill(label: 'Undo', named: 'Payment recorded', kind: 'soft', height: 44, onTap: _busy ? null : () => unawaited(_undo())),
            ),
            TapArea(
              child: AlertPill(label: 'Receipt', said: 'See the receipt', named: 'Payment recorded', height: 44, onTap: c.parts.isEmpty ? null : () => unawaited(_receipt())),
            ),
          ]),
      ],
    );
  }
}
