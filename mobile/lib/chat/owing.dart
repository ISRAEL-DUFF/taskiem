// Debtors (docs/spec/app-finishing-touches.md, items 2 and 3; the
// founder's drawings 1 to 10, 17 December 2026): the customer picker the
// debt forms use, Someone paid with what the money pays before it is
// recorded, the Debtors card in the Taskiem chat, a customer's sheet
// (Record payment, Send a reminder, Merge), and the Payment recorded card.
// All of it reads /v1/debtors (api/debtors.go).

import 'dart:async';
import 'dart:convert' show jsonDecode;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show errorWords, groupNaira, nairaKobo;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/list.dart' show TkSearchBox;
import '../kit/slip.dart';
import '../kit/look.dart' show TkCallout, TkFace;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import '../kit/time_wheel.dart' show clockWords;
import 'due_when.dart' show atClock;
import 'groups.dart' show askSure, pickOneOf;
import 'receipts.dart' show openReceiptPage;
import 'words.dart' show initialsOf, naira;

/// Told when a payment, a merge or a reminder changed who owes from outside
/// the chat's own words (a sheet): the Taskiem chat reads itself again, and
/// a Debtors card reads its list again.
final owingChanged = ValueNotifier<int>(0);

/// The names the picker chose, by customer id: a form's values carry the
/// id, and what was asked is shown by name (`shownValue`).
final pickedNames = <String, String>{};

/// A form's value as the person reads it: a picked customer by their name.
String shownValue(ChatField f, String v) => f.picker == 'customer' ? (pickedNames[v] ?? v) : v;

/// "1 debt", "3 debts".
String debtsWords(int n) => n == 1 ? '1 debt' : '$n debts';

/// Past its due day, or the time of it a debt is due by.
bool isLate(Debtor d) => d.daysLate > 0 || d.late == true;

/// An invoice a payment pays, or one still open: "due 4 Dec · 13 days
/// late", "due today, 5:00 pm · late".
String partLine(PlannedPayment x, DateTime now) => [
  if (x.dueOn != null) 'due ${dueDay(x.dueOn!, now)}${atClock(x.dueTime)}',
  if (x.daysLate > 0) x.daysLate == 1 ? '1 day late' : '${x.daysLate} days late' else if (x.late == true) 'late',
].join(' · ');

bool _partLate(PlannedPayment x) => x.daysLate > 0 || x.late == true;

/// How late, or when due soon: "38 days late", "1 day late", "late since
/// 5:00 pm" (due by a time today), "due Fri"; '' otherwise.
String lateWords(Debtor d, DateTime now) {
  if (d.daysLate > 0) return d.daysLate == 1 ? '1 day late' : '${d.daysLate} days late';
  if (isLate(d)) return 'late since ${clockWords(d.oldestTime)}';
  if (d.dueSoon && d.oldestDue != null) return 'due ${dueDay(d.oldestDue!, now)}${atClock(d.oldestTime)}';
  return '';
}

const _days = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// The owing screens' clock: what is due today, tomorrow or late is read
/// from it (tests set a day, as tkHoursNow).
DateTime Function() owingNow = DateTime.now;

/// A due date as said: "today", "tomorrow", the weekday within the week,
/// else "20 Dec".
String dueDay(String on, DateTime now) {
  final d = DateTime.tryParse(on.length >= 10 ? '${on.substring(0, 10)}T00:00:00Z' : on);
  if (d == null) return on;
  final lagos = now.toUtc().add(const Duration(hours: 1));
  final days = d.difference(DateTime.utc(lagos.year, lagos.month, lagos.day)).inDays;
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
  if (isLate(d)) return look.redInk;
  if (d.dueSoon) return look.orangeInk;
  return TkTheme.tokens(context).muted;
}

/// A customer as one row: their face, name, what they owe.
Widget debtorRow(BuildContext context, Debtor d, {VoidCallback? onTap, bool amount = false, String? title, DateTime? now}) {
  final at = now ?? owingNow();
  final open = TkOpen.on(context);
  return TkListRow(
    face: open ? null : TkFace(initialsOf(d.name), size: 40),
    letters: open ? d.name : null,
    title: title ?? d.name,
    // On a list one line, "…" when long, whole on what it opens (the
    // founder, 27 December 2026); where one is picked, whole.
    titleLines: amount ? 1 : 4,
    sub: amount ? _rowLine(d, at) : owesLine(d, at),
    subColor: !open || isLate(d) || d.dueSoon ? owesColor(context, d) : null,
    amountKobo: amount ? d.owedKobo : null,
    chevron: false,
    onTap: onTap,
    semanticsLabel: '${d.name}. ${owesLine(d, at)}',
  );
}

String _capital(String s) => s.isEmpty ? s : s[0].toUpperCase() + s.substring(1);

/// The card's line under a name: how late, or when it is due.
String _rowLine(Debtor d, DateTime now) {
  final late = lateWords(d, now);
  if (isLate(d)) return _capital(late);
  final on = d.oldestDue;
  if (on == null) return debtsWords(d.open);
  // One debt says when alone ("Today, 5:00 pm", "Due 30 Dec"); several,
  // how many first.
  final when = '${dueDay(on, now)}${atClock(d.oldestTime)}';
  if (d.open != 1) return '${debtsWords(d.open)} · due $when';
  return clockWords(d.oldestTime).isEmpty ? 'Due $when' : _capital(when);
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
    // The open look: on a line of its own, as what is typed is.
    final open = TkOpen.on(context);
    return Container(
      padding: open ? const EdgeInsets.only(bottom: 13) : const EdgeInsets.fromLTRB(12, 10, 8, 10),
      decoration: open ? BoxDecoration(border: Border(bottom: BorderSide(color: TkLook.of(context).line))) : tkFieldBox(context, radius: 14),
      child: Row(
        children: [
          if (open) TkFace(tkInitials(name), size: 46, colors: tkFaceFor(name)) else TkFace(initialsOf(name), size: 40),
          SizedBox(width: open ? 16 : 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  name,
                  maxLines: open ? 4 : 2,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: open ? 16.5 : 16, weight: open ? 500 : 600, lineHeight: 1.3, color: t.text),
                ),
                if (line.isNotEmpty) Text(line, style: tkText(size: open ? 14 : 13.5, lineHeight: 1.35, color: lineColor ?? t.muted)),
              ],
            ),
          ),
          if (onChange != null)
            if (open)
              TkInWords(label: 'Change', size: 15, onTap: onChange)
            else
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
    final now = owingNow();
    final p = _picked;
    if (p != null) return PickedCustomer(name: p.name, line: owesLine(p, now), lineColor: owesColor(context, p), onChange: _again);
    if (_newName != null) return PickedCustomer(name: _newName!, line: 'New customer', onChange: _again);
    final q = _typed.text.trim();
    final searched = q.isNotEmpty && _asked == q;
    final open = TkOpen.on(context);
    final quiet = tkText(size: open ? 14 : 13.5, lineHeight: 1.4, color: t.muted);
    final didYouMean = widget.allowNew && searched && !_exact && _found.isNotEmpty;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkTextBox(controller: _typed, size: 15, height: 46, max: 120, voice: false, hint: 'Type a name'),
        if (didYouMean)
          Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Text('No customer is called that. Did you mean', style: quiet),
          ),
        if (q.isNotEmpty)
          for (final d in _found.take(6)) debtorRow(context, d, now: now, onTap: () => _pick(d)),
        if (widget.allowNew && q.isNotEmpty && !_exact)
          TkListRow(
            face: open
                ? Container(
                    width: 46,
                    height: 46,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(shape: BoxShape.circle, color: look.soft),
                    child: TkIcon('b-plus', size: 22, stroke: 2, color: look.accent),
                  )
                : TkFace('+', size: 40, colors: [look.soft, look.accent]),
            title: didYouMean ? 'No, a new customer “$q”' : 'New customer “$q”',
            titleLines: 2,
            chevron: false,
            onTap: () => _new(q),
          ),
        if (!widget.allowNew && searched && _found.isEmpty)
          Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Text('No customer is called that.', style: quiet),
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
Future<void> openSomeonePaid(BuildContext context, Auth auth, {Debtor? who, bool inChat = false, String name = '', String amount = ''}) => showTkOpenSheet<void>(context, (_) => SomeonePaidSheet(auth: auth, who: who, inChat: inChat, name: name, amount: amount));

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

/// One payment, one key, until it is recorded: a sheet put away as it was
/// recording and opened again sends the same payment, never a second. After
/// a quarter of an hour the same again is another payment.
final _paidKeys = <String, ({String key, DateTime at})>{};

String _paidKey(String sig) {
  _paidKeys.removeWhere((_, k) => DateTime.now().difference(k.at) > const Duration(minutes: 15));
  return (_paidKeys[sig] ??= (key: 'paid-${uuid4()}', at: DateTime.now())).key;
}

class _SomeonePaidSheetState extends State<SomeonePaidSheet> with TkSending {
  late Debtor? _who = widget.who;
  final _pickedId = TextEditingController();
  late final _amount = TextEditingController(text: groupNaira(widget.amount));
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
  Timer? _wait;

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
      open: true,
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
      open: true,
    );
    if (v == null || !mounted) return;
    setState(() => _first = [v]);
    unawaited(_preview());
  }

  Future<void> _record() async {
    final who = _who;
    final kobo = _kobo;
    if (who == null || kobo <= 0) return;
    final sig = '${widget.auth.me?.tenantId}|${who.customerId}|$kobo|$_how|${_into ?? ''}|${_first.join(',')}|${widget.inChat}';
    final key = _paidKey(sig);
    final body = DebtPaymentIn(
      customerId: who.customerId,
      amountKobo: kobo,
      how: _how,
      channel: _how == 'transfer' ? _into : null,
      first: _first.isEmpty ? null : _first,
      inChat: widget.inChat ? true : null,
    );
    await sending(() async {
      await widget.auth.api.recordDebtPayment(body: body, idempotencyKey: key);
      _paidKeys.remove(sig);
      owingChanged.value++;
      return true;
      // In the chat its card says it.
    }, done: widget.inChat ? null : 'Recorded ${naira(kobo)} from ${who.name}');
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = owingNow();
    final who = _who;
    final kobo = _kobo;
    final p = _plan != null && who != null && _plan!.customerId == who.customerId && _plan!.amountKobo == kobo ? _plan : null;
    final mine = (_accounts ?? const []).where((a) => a.reported != true).toList();
    final transferReady = _how != 'transfer' || (_into != null && _into!.isNotEmpty);
    final badName = _another && _accountName.text.trim().isNotEmpty && accountChannel(_accountName.text) == null;
    final ready = who != null && kobo > 0 && transferReady && !busy;
    return TkFormSheet(
      fit: true,
      title: 'Someone paid',
      wrong: error,
      action: busy ? 'Recording…' : (kobo > 0 ? 'Record ${naira(kobo)}' : 'Record payment'),
      onAction: ready ? _record : null,
      second: 'Cancel',
      onSecond: busy ? null : () => Navigator.of(context).maybePop(),
      secondUnder: true,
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
              child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '0', max: 20),
            ),
            TkKitField(
              label: 'How did they pay?',
              field: false,
              child: TkChoiceChips<String>(
                label: 'How did they pay?',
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
            inset: 56,
            trailing: p.parts.length + p.open.length > 1
                ? Padding(
                    padding: const EdgeInsets.only(right: 4),
                    child: TkInWords(label: 'Choose', semantics: 'Choose which it pays first', size: 15, room: const EdgeInsets.fromLTRB(16, 8, 0, 8), onTap: () => unawaited(_choose())),
                  )
                : null,
            children: [
              for (final x in p.parts)
                TkListRow(
                  icon: x.full ? 'b-check-ring' : 'b-receipt',
                  subLines: 2,
                  title: x.description.isEmpty ? x.number : '${x.number} · ${x.description}',
                  titleLines: 2,
                  sub: partLine(x, now),
                  subColor: _partLate(x) ? look.redInk : null,
                  amountKobo: x.dueKobo,
                  // What the payment does to it, in the accent.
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
        if (p != null && p.parts.isNotEmpty) const TkQuiet('The customer may be sent a receipt.'),
        // What is left once it is recorded, right over the button.
        if (p != null) ...[
          const TkOpenLine(dashed: true),
          Semantics(
            liveRegion: true,
            child: tkOnLine(
              p.leftKobo > 0
                  ? MergeSemantics(
                      child: Wrap(
                        alignment: WrapAlignment.spaceBetween,
                        spacing: 12,
                        children: [
                          Text('Still owing after this', style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
                          Text(naira(p.leftKobo), style: tkText(size: 16, weight: 650, lineHeight: 1.4, color: t.text)),
                        ],
                      ),
                    )
                  : Text('${who!.name} will owe nothing', style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
            ),
          ),
        ],
      ],
    );
  }
}

// --- The Debtors card (drawings 4 and 5) ---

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

/// "48 customers · 12 late".
String debtorsCountWords(int count, int late) => [count == 1 ? '1 customer' : '$count customers', if (late > 0) '$late late'].join(' · ');

/// The Debtors cards closed on this phone, by message id: kept in the
/// phone's own store (the signed-in business's), and in memory where the
/// phone keeps none (a test, the web preview).
final _closedDebtors = <String>{};
const _closedKey = 'debtors_closed';

bool debtorsClosed(Auth auth, String id) {
  try {
    final kept = auth.local?.read(_closedKey);
    if (kept is List && kept.contains(id)) return true;
  } on Object {
    // Read from memory alone.
  }
  return _closedDebtors.contains(id);
}

void _keepClosed(Auth auth, String id, bool closed) {
  closed ? _closedDebtors.add(id) : _closedDebtors.remove(id);
  try {
    final kept = auth.local?.read(_closedKey);
    final ids = [
      if (kept is List) ...kept.whereType<String>().where((x) => x != id),
      if (closed) id,
    ];
    // The last 100 are enough: an old card is far up the chat.
    auth.local?.write(_closedKey, ids.length > 100 ? ids.sublist(ids.length - 100) : ids);
  } on Object {
    // Kept in memory alone.
  }
}

/// Remind all, asked first: each customer who owes gets what they owe and
/// a way to pay (the card's and the page's button).
Future<void> remindAllDebtors(BuildContext context, Auth auth, int n, {ValueChanged<bool>? busy}) async {
  final sure = await askSure(context, title: 'Send to $n customers?', body: 'Each gets what they owe and a way to pay.', ok: 'Send reminders', icon: 'b-send');
  if (!sure || !context.mounted) return;
  busy?.call(true);
  try {
    final r = await auth.api.remindDebtors(body: const RemindDebtorsRequest(all: true), idempotencyKey: 'remind-${uuid4()}');
    if (!context.mounted) return;
    final missed = r.reminded.length - r.sent;
    showTkToast(context, r.sent == 0 ? 'Nothing went: no one could be reached' : (missed > 0 ? 'Sent to ${r.sent}; $missed could not be reached' : 'Sent to ${r.sent}'), error: r.sent == 0);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
  } finally {
    busy?.call(false);
  }
}

/// Debtors, as a card: the total, the first four (late first, then
/// the biggest), See all for the rest on its own page; two who may be one,
/// to merge; Remind all and Record payment. The list is read live, so it is
/// right whenever the chat is read. ✕ folds it to one line where it was
/// (remembered on the phone), Show opens it again.
class DebtorsChatCard extends StatefulWidget {
  const DebtorsChatCard({super.key, required this.auth, required this.id, required this.card, this.now});
  final Auth auth;

  /// The message it is: what a closed card is remembered by.
  final String id;
  final DebtorsCardData card;
  final DateTime Function()? now;

  /// Rows on the card; the rest are on the page.
  static const rows = 4;

  @override
  State<DebtorsChatCard> createState() => _DebtorsChatCardState();
}

class _DebtorsChatCardState extends State<DebtorsChatCard> {
  ListDebtorsResponse? _list;
  bool _busy = false;
  late bool _closed = debtorsClosed(widget.auth, widget.id);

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

  void _close(bool closed) {
    _keepClosed(widget.auth, widget.id, closed);
    setState(() => _closed = closed);
  }

  void _seeAll() => unawaited(
    Navigator.of(context).push(
      TkRoute<void>(
        pageBuilder: (_, _, _) => WhoOwesPage(auth: widget.auth, initial: _list, now: widget.now),
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final now = widget.now?.call() ?? owingNow();
    final l = _list;
    final total = l?.totalKobo ?? widget.card.totalKobo;
    final list = l?.debtors ?? const <Debtor>[];
    final count = l == null ? widget.card.count : list.length;
    final late = list.where(isLate).length;
    final may = widget.auth.can('invoice.manage');
    final shown = list.take(DebtorsChatCard.rows).toList();
    final merge = l != null && l.canMerge ? l.merges.firstOrNull : null;
    final nobody = (l != null && list.isEmpty) || (l == null && count == 0);
    if (_closed) {
      return _DebtorsClosed(
        words: nobody ? 'Debtors · nobody' : 'Debtors · ${naira(total)} · ${count == 1 ? '1 customer' : '$count customers'}',
        onShow: () => _close(false),
      );
    }
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    final none = l != null && list.isEmpty;
    return TkSlipFrame(
      width: 324,
      label: none ? 'Debtors: nobody' : 'Debtors: ${naira(total)}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSlipGrow(
            child: TkBookPage(
              rows: [
                Padding(
                  padding: const EdgeInsets.only(top: 12, bottom: 9),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(
                        child: none
                            ? Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text('Debtors', style: quiet),
                                  const SizedBox(height: 3),
                                  Text('Nobody owes you anything now.', style: tkText(size: 15, lineHeight: 1.35, color: t.text)),
                                ],
                              )
                            : TkSlipHead(label: 'Debtors', figure: naira(total), line: debtorsCountWords(count, late)),
                      ),
                      const SizedBox(width: 10),
                      TkSlipClose(semantics: 'Close Debtors', onTap: () => _close(true)),
                    ],
                  ),
                ),
                if (!none) ...[
                  for (final d in shown) _BookRow(d: d, now: now, onTap: () => unawaited(openCustomerOwing(context, widget.auth, d))),
                  if (list.length > shown.length) TkSlipAnswers([slipAnswer('See all ${list.length}', _seeAll)], centre: true),
                  if (may)
                    TkSlipAnswers([
                      slipAnswer(
                        'Remind all',
                        _busy || list.isEmpty ? null : () => unawaited(remindAllDebtors(context, widget.auth, list.length, busy: (b) => mounted ? setState(() => _busy = b) : null)),
                      ),
                      slipAnswer('Record payment', () => unawaited(openSomeonePaid(context, widget.auth, inChat: true))),
                    ], named: 'Debtors'),
                ],
              ],
            ),
          ),
          if (merge != null && !none)
            // Stuck to the page's foot, as a note is.
            Align(
              alignment: Alignment.centerLeft,
              child: Padding(
                padding: const EdgeInsets.only(left: 40, right: 14, top: 9, bottom: 2),
                child: TkSlipNote(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text('${merge.a.name} and ${merge.b.name} may be the same customer.', style: tkText(size: 14, lineHeight: 1.38, color: TkPaperLook.of(context).noteInk)),
                      Align(
                        alignment: Alignment.centerRight,
                        child: TkSlipWord(slipAnswer('Merge', () => unawaited(mergeTwo(context, widget.auth, merge.a, merge.b)))),
                      ),
                    ],
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// A customer's line in the book: their name, when it is due (late in
/// red), and how much at the end.
class _BookRow extends StatelessWidget {
  const _BookRow({required this.d, required this.now, required this.onTap});
  final Debtor d;
  final DateTime now;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    // A long name said whole, never cut (the review, 22 December 2026).
    final who = Column(
      mainAxisAlignment: MainAxisAlignment.center,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(d.name, style: tkText(size: 15.5, weight: 550, lineHeight: 1.3, color: t.text)),
        Text(_rowLine(d, now), style: tkText(size: 13, lineHeight: 1.35, color: owesColor(context, d))),
      ],
    );
    final amount = Text(naira(d.owedKobo), textAlign: TextAlign.right, style: tkText(size: 15.5, weight: 640, lineHeight: 1.3, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()]));
    // Large text: the amount under the name, neither broken.
    final large = MediaQuery.textScalerOf(context).scale(100) > 130;
    return Semantics(
      container: true,
      button: true,
      label: '${d.name}. ${owesLine(d, now)}',
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.985,
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 52),
          padding: const EdgeInsets.symmetric(vertical: 6),
          child: large
              ? Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [who, amount])
              : Row(children: [Expanded(child: who), const SizedBox(width: 10), amount]),
        ),
      ),
    );
  }
}

/// A closed Debtors card: one line of the book where it was, with
/// Show to open it again.
class _DebtorsClosed extends StatelessWidget {
  const _DebtorsClosed({required this.words, required this.onShow});
  final String words;
  final VoidCallback onShow;

  @override
  Widget build(BuildContext context) => TkSlipFrame(
    width: 324,
    child: TkBookPage(
      rows: [
        Row(
          children: [
            Expanded(
              child: Semantics(
                label: '$words. Closed',
                excludeSemantics: true,
                child: Text(words, style: tkText(size: 13.5, lineHeight: 1.4, color: TkTheme.tokens(context).text)),
              ),
            ),
            const SizedBox(width: 10),
            TkSlipWord(slipAnswer('Show', onShow, said: 'Show Debtors')),
          ],
        ),
      ],
    ),
  );
}

// --- Debtors, everyone (See all on the card) ---

/// Whom the page shows: everyone, the late, those due soon, or everyone
/// biggest first.
enum _Show { all, late, soon, big }

/// Does [d] answer what was typed: their name (as typed, anywhere in it)
/// or their phone's digits (0803… and +234803… alike).
bool debtorMatches(Debtor d, String typed) {
  final q = typed.trim().toLowerCase();
  if (q.isEmpty) return true;
  if (d.name.toLowerCase().contains(q)) return true;
  final digits = q.replaceAll(RegExp(r'\D'), '');
  if (digits.length < 3) return false;
  final shown = d.phone ?? (d.customerId.startsWith('phone:') ? d.customerId.substring(6) : '');
  final phone = shown.replaceAll(RegExp(r'\D'), '');
  if (phone.isEmpty) return false;
  if (phone.contains(digits)) return true;
  final whole = digits.startsWith('0') ? '234${digits.substring(1)}' : digits;
  if (phone.contains(whole)) return true;
  // Its middle hidden ("+234•••4567"): a whole number typed is that one when
  // the digits still shown are its own (owing.ts phoneMatches).
  if (!shown.contains('•')) return false;
  final head = shown.split('•').first.replaceAll(RegExp(r'\D'), '');
  final tail = shown.split('•').last.replaceAll(RegExp(r'\D'), '');
  return tail.length >= 3 && whole.length >= 10 && whole.endsWith(tail) && (whole.startsWith(head) || whole.length == 10);
}

/// Everyone who owes, on its own page (the founder's drawing, 19 December
/// 2026): the total on top, a search by name or number, Late, Due soon and
/// Biggest first, 20 rows then Show more; a row opens the customer as on
/// the card; Remind all and Record payment at the foot.
class WhoOwesPage extends StatelessWidget {
  const WhoOwesPage({super.key, required this.auth, this.initial, this.now});
  final Auth auth;

  /// What the card had read, shown while the page reads again.
  final ListDebtorsResponse? initial;
  final DateTime Function()? now;

  /// Rows drawn at first, and with each Show more.
  static const step = 20;

  // 
  @override
  Widget build(BuildContext context) => TkOpen(child: _WhoOwesPageOpen(this));
}

class _WhoOwesPageOpen extends StatefulWidget {
  const _WhoOwesPageOpen(this.page);
  final WhoOwesPage page;

  @override
  State<_WhoOwesPageOpen> createState() => _WhoOwesPageState();
}

class _WhoOwesPageState extends State<_WhoOwesPageOpen> {
  WhoOwesPage get _page => widget.page;
  late ListDebtorsResponse? _list = _page.initial;
  String? _error;
  final _search = TextEditingController();
  _Show _on = _Show.all;
  int _shown = WhoOwesPage.step;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() => _shown = WhoOwesPage.step));
    owingChanged.addListener(_load);
    unawaited(_load());
  }

  @override
  void dispose() {
    owingChanged.removeListener(_load);
    _search.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final r = await _page.auth.api.listDebtors();
      if (mounted) setState(() => (_list = r, _error = null));
    } on Object catch (e) {
      if (mounted && _list == null) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final now = _page.now?.call() ?? owingNow();
    final l = _list;
    final all = l?.debtors ?? const <Debtor>[];
    final late = all.where(isLate).length;
    final soon = all.where((d) => d.dueSoon).length;
    final may = _page.auth.can('invoice.manage');
    final found = [
      for (final d in all)
        if ((_on != _Show.late || isLate(d)) && (_on != _Show.soon || d.dueSoon) && debtorMatches(d, _search.text)) d,
    ];
    if (_on == _Show.big) found.sort((a, b) => b.owedKobo.compareTo(a.owedKobo));
    final drawn = found.take(_shown).toList();
    final typed = _search.text.trim();
    return TkPageScreen(
      title: 'Debtors',
      backLabel: 'Back to Taskiem',
      onRefresh: _load,
      hero: l != null && all.isEmpty
          ? null
          : TkMoneyTop(
              label: 'Owed to you',
              kobo: l?.totalKobo,
              sub: l == null ? '' : debtorsCountWords(all.length, 0),
              subLate: late > 0 ? '$late late' : '',
              semanticsLabel: 'Owed to you: ${naira(l?.totalKobo ?? 0)}. ${debtorsCountWords(all.length, late)}',
            ),
      foot: may
          ? TkWordsFoot(
              label: 'Remind all',
              semantics: 'Remind all who owe you',
              onTap: _busy || all.isEmpty ? null : () => unawaited(remindAllDebtors(context, _page.auth, all.length, busy: (b) => mounted ? setState(() => _busy = b) : null)),
              cta: TkCta(label: 'Record payment', waits: false, onTap: () => unawaited(openSomeonePaid(context, _page.auth))),
            )
          : null,
      children: [
        if (all.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              tkOnLine(TkSearchBox(controller: _search, hint: 'Search a name or number', margin: EdgeInsets.zero)),
              const SizedBox(height: 8),
              TkWide(
                child: TkChips<_Show>(
                  label: 'Show',
                  chips: [
                    (_Show.all, 'All ${all.length}'),
                    (_Show.late, 'Late $late'),
                    (_Show.soon, 'Due soon $soon'),
                    (_Show.big, 'Biggest first'),
                  ],
                  off: {
                    if (late == 0 && _on != _Show.late) _Show.late: 'Nobody is late',
                    if (soon == 0 && _on != _Show.soon) _Show.soon: 'Nothing is due soon',
                  },
                  on: _on,
                  onPick: (v) => setState(() => (_on = v, _shown = WhoOwesPage.step)),
                ),
              ),
            ],
          ),
        if (_error case final e?)
          TkCallout(leading: TkIcon('b-alert', size: 22, color: look.redInk), title: 'Your debtors did not load', sub: e, color: look.red)
        else if (l == null)
          const TkSkeleton(rows: 6, label: 'Loading your debtors…')
        else if (all.isEmpty)
          const TkSection(
            children: [TkListRow(title: 'Nobody owes you anything now', icon: 'b-check-ring', chevron: false)],
          )
        else if (found.isEmpty)
          TkSection(
            children: [
              TkListRow(
                title: 'Nothing matches',
                sub: typed.isEmpty ? 'Try another filter' : 'Nobody owing is “$typed”',
                icon: 'b-search',
                chevron: false,
              ),
            ],
          )
        else
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(
                children: [for (final d in drawn) debtorRow(context, d, amount: true, now: now, onTap: () => unawaited(openCustomerOwing(context, _page.auth, d, inChat: false)))],
              ),
              if (found.length > drawn.length)
                Padding(
                  padding: const EdgeInsets.only(top: 14),
                  child: Center(
                    child: TkInWords(
                      label: 'Show more',
                      size: 16,
                      semantics: 'Show more who owe you, ${found.length - drawn.length} more',
                      onTap: () => setState(() => _shown += WhoOwesPage.step),
                    ),
                  ),
                ),
            ],
          ),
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
    choices: [(a.customerId, a.name, owesLine(a, owingNow())), (b.customerId, b.name, owesLine(b, owingNow()))],
    open: true,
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

/// [inChat]: opened from the chat's card, so a payment recorded is kept
/// there as a card; from the Debtors page, not.
Future<void> openCustomerOwing(BuildContext context, Auth auth, Debtor d, {bool inChat = true}) => showTkOpenSheet<void>(context, (_) => CustomerOwingSheet(auth: auth, debtor: d, inChat: inChat));

/// One customer: what they owe, each debt, Record payment, Send a
/// reminder, Merge with another customer (the owner).
class CustomerOwingSheet extends StatefulWidget {
  const CustomerOwingSheet({super.key, required this.auth, required this.debtor, this.inChat = true});
  final Auth auth;
  final Debtor debtor;
  final bool inChat;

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
    final sure = await askSure(context, title: 'Send ${d.name} a reminder?', body: 'They get what they owe and a way to pay.', ok: 'Send reminder', face: d.name, sum: ('They owe', naira(d.owedKobo)));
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
      choices: [for (final x in others) (x.customerId, x.name, owesLine(x, owingNow()))],
      searchHint: others.length > 8 ? 'Search customers' : null,
      open: true,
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
    final now = owingNow();
    final debts = _debts;
    final contact = d.phone ?? d.email ?? '';
    final owner = (widget.auth.me?.roles as List?)?.contains('owner') ?? false;
    final late = lateWords(d, now);
    final quiet = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    final may = widget.auth.can('invoice.manage');
    return TkSheet(
      title: d.name,
      head: false,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 4, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          Stack(
            children: [
              Center(
                child: Padding(padding: const EdgeInsets.only(top: 10), child: ExcludeSemantics(child: TkFace(tkInitials(d.name), size: 64, name: d.name))),
              ),
              Positioned(top: 0, right: 0, child: TkHeadButton(icon: 'b-x', label: 'Close', onTap: () => Navigator.of(context).pop())),
            ],
          ),
          const SizedBox(height: 14),
          tkOnLine(Semantics(header: true, child: Text(d.name, textAlign: TextAlign.center, style: tkOpenType(d.name, size: 22, lineHeight: 1.2, color: t.text)))),
          const SizedBox(height: 14),
          MergeSemantics(
            child: tkOnLine(
              Column(
                children: [
                  Text(d.owedKobo > 0 ? 'Owes' : 'Owes nothing', style: quiet),
                  if (d.owedKobo > 0) FittedBox(fit: BoxFit.scaleDown, child: Text(naira(d.owedKobo), maxLines: 1, style: tkOpenFigure(size: 40, color: t.text))),
                  const SizedBox(height: 6),
                  Text.rich(
                    TextSpan(
                      children: [
                        if (late.isNotEmpty) TextSpan(text: late, style: tkStandOut(owesColor(context, d))),
                        TextSpan(text: [if (late.isNotEmpty) '', debtsWords(d.open), if (contact.isNotEmpty) contact, if (d.creditKobo > 0) '${naira(d.creditKobo)} credit'].join(' · ')),
                      ],
                    ),
                    textAlign: TextAlign.center,
                    style: quiet,
                  ),
                ],
              ),
            ),
          ),
          if (debts != null && debts.parts.isNotEmpty) ...[
            const SizedBox(height: 10),
            TkSection(
              title: 'What they owe',
              inset: 56,
              children: [
                for (final x in debts.parts)
                  TkListRow(
                    icon: 'b-receipt',
                    subLines: 2,
                    title: x.description.isEmpty ? x.number : x.description,
                    titleLines: 2,
                    sub: [x.number, if (partLine(x, now).isNotEmpty) partLine(x, now)].join(' · '),
                    subColor: _partLate(x) ? look.redInk : null,
                    amountKobo: x.dueKobo,
                    chevron: false,
                  ),
              ],
            ),
          ],
          if (may) ...[
            const SizedBox(height: 20),
            tkOnLine(
              TkCta(
                label: 'Record payment',
                waits: false,
                onTap: () {
                  Navigator.of(context).pop();
                  unawaited(openSomeonePaid(context, widget.auth, who: d, inChat: widget.inChat));
                },
              ),
            ),
            Wrap(
              alignment: WrapAlignment.spaceEvenly,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 18,
              children: [
                TkInWords(label: _busy ? 'Sending…' : 'Send a reminder', size: 15, room: const EdgeInsets.symmetric(vertical: 14), onTap: _busy || d.owedKobo <= 0 ? null : () => unawaited(_remind())),
                if (owner) TkInWords(label: 'Merge with another customer', size: 15, room: const EdgeInsets.symmetric(vertical: 14), onTap: () => unawaited(_merge())),
              ],
            ),
          ],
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
    this.undone = false,
  });
  final String entryId;
  final String customerId;
  final String name;
  final int amountKobo;
  final String how;
  final List<({String invoiceId, String number, int amountKobo, bool paid})> parts;
  final int owedKobo;
  final int creditKobo;

  /// Taken back since, as the chat was read.
  final bool undone;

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
        undone: j['undone'] == true,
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

/// Payments undone from a card here: one drawn again before the chat is
/// read again still says so.
final _undoneHere = <String>{};

class _DebtPaidChatCardState extends State<DebtPaidChatCard> {
  bool _busy = false;

  /// Undone in front of the person: its stamp comes down.
  bool _fresh = false;
  bool get _undone => widget.card.undone || _undoneHere.contains(widget.card.entryId);

  Future<void> _undo() async {
    final c = widget.card;
    final sure = await askSure(context, title: 'Undo this payment?', body: '${c.name} will owe what it paid again. If a receipt was sent, it is voided and they are told.', ok: 'Undo payment', danger: true, face: c.name, icon: 'undo', sum: ('Payment', naira(c.amountKobo)), cancel: 'Keep it');
    if (!sure || !mounted) return;
    setState(() => _busy = true);
    try {
      try {
        await widget.auth.api.undoDebtPayment(entry: c.entryId);
      } on ApiError catch (e) {
        // Undone already, here or on another phone: so it is.
        if (e.status != 409 || !e.message.contains('undone already')) rethrow;
      }
      _undoneHere.add(c.entryId);
      owingChanged.value++;
      if (!mounted) return;
      setState(() => _fresh = true);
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
    final c = widget.card;
    final how = c.how == 'transfer' ? 'Transfer' : 'Cash';
    final may = widget.auth.can('invoice.manage');
    return TkSlipFrame(
      label: 'Payment ${_undone ? 'undone' : 'recorded'}: ${naira(c.amountKobo)} from ${c.name}',
      child: TkSlipGrow(
        child: TkSlip(
          torn: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSlipHead(
                label: _undone ? 'Payment undone' : 'Payment recorded',
                figure: naira(c.amountKobo),
                struck: _undone,
                line: 'From ${c.name} · $how',
                end: TkStamp(_undone ? 'Undone' : 'Paid', key: ValueKey(_undone), tone: _undone ? TkStampTone.bad : TkStampTone.good, lands: _fresh),
              ),
              const TkSlipRule(),
              for (final p in c.parts) TkSlipLine(p.number, naira(p.amountKobo), count: p.paid ? 'Paid' : 'Part paid'),
              if (c.creditKobo > 0) ...[
                TkSlipLine('Kept as credit', naira(c.creditKobo)),
                TkSlipSmall('Taken off ${c.name}’s next invoice'),
              ],
              const TkSlipRule(),
              TkSlipSmall(_undone ? '${c.name} owes what it paid again.' : (c.owedKobo > 0 ? '${c.name} still owes ${naira(c.owedKobo)}.' : '${c.name} owes nothing now.')),
              if (may && !_undone)
                TkSlipAnswers([
                  slipAnswer('Undo', _busy ? null : () => unawaited(_undo()), quiet: true),
                  slipAnswer('Receipt', c.parts.isEmpty ? null : () => unawaited(_receipt()), said: 'See the receipt'),
                ], named: 'Payment recorded')
              else
                const SizedBox(height: 6),
            ],
          ),
        ),
      ),
    );
  }
}
