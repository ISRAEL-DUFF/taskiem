// Asking a group to pay for something together (docs/spec/pay-together.md
// §5.3, §10: S2, S3), from its + menu. The first time in a group, one
// question (who pays a share?), its flats, shops or houses, and the group's wallet opened;
// then the bill itself: what for, how much, who it pays, who pays, by when.

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/filters.dart';
import '../kit/forms.dart';
import '../kit/icon.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pay.dart' show TkTaskRing;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show PickedFile;
import 'deal.dart' show dealKobo;
import 'groups.dart' show pickAction, pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'pay_sheet.dart' show pickPayBank;
import 'people.dart' show PersonFace, newClientId;
import 'pick_problem.dart' show sayPickProblem;
import 'together.dart';
import 'together_card.dart';
import 'words.dart';

/// The most flats a building has here, and how long what they are called is.
const togetherMostFlats = 256, togetherLabelMax = 40;

/// What a group needs for its bills, given by its chat: who is in it, and
/// a way to send the photo of a quote into it.
class TogetherPlace {
  const TogetherPlace({required this.auth, required this.group, required this.name, required this.book, required this.members, required this.admin, required this.pickPhoto, required this.sendPhoto, required this.now});
  final Auth auth;
  final String group, name;
  final TogetherBook book;
  final List<GroupMember> Function() members;
  final bool admin;
  final Future<PickedFile?> Function(bool camera) pickPhoto;

  /// Sends it in the group; its message's id.
  final Future<String> Function(PickedFile f) sendPhoto;
  final DateTime Function() now;

  String get you => members().where((m) => m.you).firstOrNull?.personId ?? '';
}

/// "Pay together" in the group's menu: all of it, to the card in the group.
Future<void> askTogether(BuildContext context, TogetherPlace p) async {
  final GroupMoney money;
  GroupUnits? units;
  try {
    money = await p.book.api.groupMoney(id: p.group);
    if (money.open) units = await p.book.api.groupUnits(id: p.group);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return;
  }
  if (!context.mounted) return;
  if (!money.available) return showTkToast(context, 'Paying together is not available here yet.', error: true);
  if (money.onHold == true) return showTkToast(context, 'This group’s wallet is on hold. Write to Taskiem’s support to know why.', error: true);
  if (units != null && units.onlyAdminsAsk && !p.admin) return showTkToast(context, 'Only an admin of this group asks for money.', error: true);
  if (units?.building is! bool) {
    units = await _first(context, p, money);
    if (units == null || !context.mounted) return;
    p.book.putUnits(units);
  }
  final b = await showTkOpenSheet<Together>(context, (_) => TogetherAskSheet(place: p, units: units!, feeKobo: money.bankFeeKobo, test: money.test == true));
  if (b != null) p.book.put(b);
}

/// The first time: who pays a share (each person, or each flat, shop or
/// house), what those are called, and the group's wallet.
Future<GroupUnits?> _first(BuildContext context, TogetherPlace p, GroupMoney money) async {
  final building = await showTkOpenSheet<bool>(context, (_) => TogetherBuildingSheet(name: p.name));
  if (building == null || !context.mounted) return null;
  var flats = const <String>[];
  var mine = const <int>{};
  if (building) {
    final f = await showTkOpenSheet<TogetherFlatsAnswer>(context, (_) => TogetherCountSheet(name: p.name));
    if (f == null || !context.mounted) return null;
    (flats, mine) = f;
  }
  final body = PutGroupUnitsRequest(building: building, mine: mine.toList()..sort(), units: [for (final l in flats) PutGroupUnitsRequestUnitsItem(label: l)]);
  Future<GroupUnits> save() => p.book.api.putGroupUnits(id: p.group, body: body);
  if (!money.open) return showTkOpenSheet<GroupUnits>(context, (_) => TogetherWalletSheet(place: p, suggested: money.suggestedName ?? p.name, then: save));
  try {
    return await save();
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return null;
  }
}

/// "Who pays a share?" Nothing is picked before the person does: two in one
/// flat would owe two shares where the wrong one was left on.
class TogetherBuildingSheet extends StatefulWidget {
  const TogetherBuildingSheet({super.key, required this.name});
  final String name;

  @override
  State<TogetherBuildingSheet> createState() => _TogetherBuildingSheetState();
}

class _TogetherBuildingSheetState extends State<TogetherBuildingSheet> {
  bool? _yes;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final p = TkPaperLook.of(context);
    Widget choice(bool v, String icon, Color ink, String title, String sub) {
      final on = _yes == v;
      return Semantics(
        inMutuallyExclusiveGroup: true,
        checked: on,
        label: '$title. $sub',
        onTap: () => setState(() => _yes = v),
        excludeSemantics: true,
        child: TkPress(
          onTap: () => setState(() => _yes = v),
          child: Container(
            padding: const EdgeInsets.fromLTRB(14, 14, 14, 14),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(18),
              border: Border.all(color: on ? t.primary : TkLook.of(context).line, width: 1.4),
            ),
            child: Row(
              children: [
                TogetherRound(icon: icon, ink: ink, size: 42),
                const SizedBox(width: 13),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(title, style: tkText(size: 17, weight: 600, lineHeight: 1.3, color: t.text)),
                      Text(sub, style: tkText(size: 14.5, lineHeight: 1.35, color: t.muted)),
                    ],
                  ),
                ),
                const SizedBox(width: 10),
                TkTaskRing(done: on),
              ],
            ),
          ),
        ),
      );
    }

    return TkFormSheet(
      title: 'Who pays a share?',
      sub: 'Asked once, for ${widget.name}',
      fit: true,
      action: 'Continue',
      onAction: _yes == null ? null : () => Navigator.of(context).pop(_yes),
      children: [
        const SizedBox(height: 10),
        choice(false, 'b-group', TkLook.of(context).accent, 'Each person', 'Friends, family, a class, an office'),
        choice(true, 'b-home', p.warn, 'Each flat, shop or house', 'One share each, whoever is in it'),
        const SizedBox(height: 2),
      ],
    );
  }
}

/// What a building's flats are called, and which (by place) are the
/// reader's own.
typedef TogetherFlatsAnswer = (List<String> flats, Set<int> mine);

/// Names for [n] flats: "Flat 1", "Flat 2", from what they are called.
List<String> togetherLabels(String called, int n) => [for (var i = 1; i <= n; i++) called.isEmpty ? '$i' : '$called $i'];

/// What they are called, how many, and which is yours.
class TogetherCountSheet extends StatefulWidget {
  const TogetherCountSheet({super.key, required this.name});
  final String name;

  @override
  State<TogetherCountSheet> createState() => _TogetherCountSheetState();
}

class _TogetherCountSheetState extends State<TogetherCountSheet> {
  int _n = 6;
  String _called = 'Flat';
  final _mine = <int>{};

  static const _names = [('Flat', 'Flat 1, Flat 2, Flat 3', ''), ('Shop', 'Shop 1, Shop 2, Shop 3', ''), ('Room', 'Room 1, Room 2, Room 3', ''), ('House', 'House 1, House 2, House 3', ''), ('Unit', 'Unit 1, Unit 2, Unit 3', ''), ('', '1, 2, 3', '')];

  Future<void> _call() async {
    final v = await pickOneOf(context, title: 'What do you call them?', value: _called, note: 'You can change each one’s name later, in the group’s info.', choices: _names);
    if (v != null && mounted) setState(() => _called = v);
  }

  String get _place => _called.isEmpty ? 'place' : _called.toLowerCase();
  List<String> get _flats => togetherLabels(_called, _n);

  Future<void> _pickMine() async {
    final v = await pickOneOf(context, title: 'Which is yours?', searchHint: 'Search', value: _mine.isEmpty ? null : '${_mine.first}', choices: [('', 'None of them', ''), for (final (i, l) in _flats.indexed) ('$i', l, '')]);
    if (v != null && mounted) {
      setState(() => _mine
        ..clear()
        ..addAll([?int.tryParse(v)]));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final few = _n <= togetherTiles;
    final flats = _flats;
    return TkFormSheet(
      title: 'Your ${_place}s',
      sub: 'In ${widget.name}',
      fit: true,
      action: 'Continue',
      onAction: _n < 2 ? null : () => Navigator.of(context).pop<TogetherFlatsAnswer>((flats, {..._mine})),
      children: [
        const SizedBox(height: 2),
        TkFormGroup(
          children: [
            TkKitField(label: 'What you call them', field: false, child: TkPickBox(label: 'What you call them', shown: '${flats.take(3).join(', ')}${_n > 3 ? '…' : ''}', onTap: _call)),
          ],
        ),
        TkStepper(
          label: 'How many ${_place}s',
          value: _n,
          max: togetherMostFlats,
          big: true,
          what: _place,
          under: Text(_n < 2 ? 'It takes two or more' : '${_place}s', style: tkText(size: 14.5, lineHeight: 1.35, color: _n < 2 ? t.danger : t.muted)),
          onChanged: (n) => setState(() {
            _n = n;
            _mine.removeWhere((i) => i >= n);
          }),
        ),
        const SizedBox(height: 16),
        TkFormGroup(
          children: [
            if (few)
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text('Which is yours?', style: tkText(size: 14.5, lineHeight: 1.35, color: t.muted)),
                  const SizedBox(height: 9),
                  TogetherFlats(
                    flats: [for (final (i, l) in flats.indexed) (id: '$i', label: l, who: '')],
                    mine: {for (final i in _mine) '$i'},
                    onPick: (id) => setState(() {
                      final i = int.parse(id);
                      if (!_mine.remove(i)) _mine.add(i);
                    }),
                  ),
                ],
              )
            else
              TkKitField(label: 'Which is yours?', field: false, child: TkPickBox(label: 'Which is yours?', shown: _mine.isEmpty ? 'None of them' : flats[_mine.first], empty: _mine.isEmpty, onTap: _pickMine)),
          ],
        ),
      ],
    );
  }
}

/// "Open the group's wallet": the name people's banks show, and the email
/// of who opens it. Then what the group is, is saved ([then]).
class TogetherWalletSheet extends StatefulWidget {
  const TogetherWalletSheet({super.key, required this.place, required this.suggested, required this.then});
  final TogetherPlace place;
  final String suggested;
  final Future<GroupUnits> Function() then;

  @override
  State<TogetherWalletSheet> createState() => _TogetherWalletSheetState();
}

class _TogetherWalletSheetState extends State<TogetherWalletSheet> with TkSending {
  late final _name = TextEditingController(text: widget.suggested);
  late final _email = TextEditingController(text: () {
    final u = widget.place.auth.me?.user;
    return u?.emailPlaceholder == true ? '' : (u?.email ?? '');
  }());
  bool _opened = false;

  @override
  void dispose() {
    _name.dispose();
    _email.dispose();
    super.dispose();
  }

  Future<void> _open() => sending(() async {
    if (!_opened) {
      final name = _name.text.trim(), email = _email.text.trim();
      if (name.length < 3) throw FormProblem('Say what people’s banks should show, like Unity House.');
      if (!RegExp(r'^\S+@\S+\.\S+$').hasMatch(email)) throw FormProblem('Give your email, like ada@example.com.');
      await widget.place.book.api.openGroupMoney(id: widget.place.group, body: OpenGroupMoneyRequest(name: name, email: email));
      _opened = true;
    }
    return widget.then();
  });

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Open the group’s wallet',
    sub: 'Once, for everyone in ${widget.place.name}',
    fit: true,
    action: busy ? 'Opening…' : 'Open it',
    onAction: busy ? null : _open,
    wrong: error,
    children: [
      const SizedBox(height: 10),
      TkFormGroup(
        children: [
          TkKitField(label: 'The name people’s banks will show', child: TkTextBox(controller: _name, max: 40, voice: false)),
          TkKitField(label: 'Your email', child: TkTextBox(controller: _email, email: true)),
        ],
      ),
      const SizedBox(height: 18),
      const TogetherNote('It is the group’s wallet, not yours. Money in it can only pay the bill it came for, or go back to who paid.'),
    ],
  );
}

/// A quiet note after a small lock.
class TogetherNote extends StatelessWidget {
  const TogetherNote(this.words, {super.key, this.icon = 'b-lock'});
  final String words, icon;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(padding: const EdgeInsets.only(top: 1), child: TkIcon(icon, size: 19, stroke: 1.8, color: t.muted)),
          const SizedBox(width: 11),
          Expanded(child: Text(words, style: tkText(size: 14.5, lineHeight: 1.45, color: t.muted))),
        ],
      ),
    );
  }
}

// --- the bill ---

/// Who a bill pays: an account with the bank's name for it, or someone in
/// the group.
class TogetherTo {
  const TogetherTo.bank({required this.code, required this.bank, required this.number, this.name = ''}) : personId = '';
  const TogetherTo.person({required this.personId, required this.name}) : code = '', bank = '', number = '';
  final String personId, code, bank, number, name;

  bool get isBank => personId.isEmpty;
  String get shown => name.isNotEmpty ? name : '$bank $number';
  String get under => isBank ? '$bank ••${number.length < 4 ? number : number.substring(number.length - 4)}' : 'Taskiem wallet';

  AskTogetherRequestPayee get body => isBank ? AskTogetherRequestPayee(bankCode: code, accountNumber: number) : AskTogetherRequestPayee(personId: personId);
}

/// One that pays: a flat, or a member.
typedef TogetherPayer = ({String id, String name, String who, String face, bool you, bool empty});

/// Those a bill can ask, in order: the flats, or everyone in the group.
List<TogetherPayer> togetherPayers(GroupUnits u, List<GroupMember> members) => u.building == true
    ? [
        for (final x in u.units)
          (
            id: x.id,
            name: x.label,
            who: switch (x.people.length) { 0 => '', 1 => x.people.first.name, final n => '${x.people.first.name.split(' ').first} and ${n - 1} more' },
            face: x.people.isEmpty ? x.label : x.people.first.name,
            you: x.mine,
            empty: x.people.isEmpty,
          ),
      ]
    : [for (final m in members) (id: m.personId, name: m.you ? 'You' : m.name, who: '', face: m.name, you: m.you, empty: false)];

/// [total] in [n] parts in whole naira, what is left over ₦1 each to the
/// first, as the server splits it; empty when that is less than ₦1 each.
List<int> togetherSplit(int total, int n) {
  final naira = total ~/ 100;
  if (n == 0 || naira < n) return const [];
  return [for (var i = 0; i < n; i++) (naira ~/ n) * 100 + (i < naira % n ? 100 : 0)];
}

/// Who pays what: the same each, or as typed; those not [inn] are left out.
class TogetherSplitting {
  const TogetherSplitting({required this.inn, this.typed});
  final Set<String> inn;

  /// Different amounts, in kobo; null while each pays the same.
  final Map<String, int>? typed;

  /// What each in it pays of [total], in the order of [payers].
  Map<String, int> of(List<TogetherPayer> payers, int total) {
    final who = [for (final p in payers) if (inn.contains(p.id)) p.id];
    final t = typed;
    if (t != null) return {for (final id in who) id: t[id] ?? 0};
    final each = togetherSplit(total, who.length);
    return {for (final (i, id) in who.indexed) id: each.isEmpty ? 0 : each[i]};
  }

  /// What is wrong with it, '' when nothing.
  String wrong(List<TogetherPayer> payers, int total, bool building) {
    final m = of(payers, total);
    if (m.length < 2) return 'It takes two or more to pay together.';
    if (typed == null) return total > 0 && m.values.first == 0 ? 'That is less than ₦1 each.' : '';
    final sum = m.values.fold(0, (a, b) => a + b);
    if (m.values.any((v) => v < 100)) return 'Each one in it pays ₦1 or more.';
    if (sum < total) return '${naira(total - sum)} more to share out.';
    if (sum > total) return '${naira(sum - total)} too much.';
    return '';
  }
}

/// Pay together: what for, how much, who it pays, who pays, by when (S2).
class TogetherAskSheet extends StatefulWidget {
  const TogetherAskSheet({super.key, required this.place, required this.units, required this.feeKobo, this.test = false});
  final TogetherPlace place;
  final GroupUnits units;
  final int feeKobo;
  final bool test;

  @override
  State<TogetherAskSheet> createState() => _TogetherAskSheetState();
}

class _TogetherAskSheetState extends State<TogetherAskSheet> with TkSending {
  TogetherPlace get _p => widget.place;
  bool get _building => widget.units.building == true;
  late final _place = togetherUnitsPlace(widget.units);
  late final List<TogetherPayer> _payers = togetherPayers(widget.units, _p.members());
  late TogetherSplitting _split = TogetherSplitting(inn: {for (final x in _payers) x.id});

  final _amount = TextEditingController(), _title = TextEditingController();
  late String _what = _building ? 'repair' : 'event';

  /// The name was typed, so a tap on what it is for leaves it.
  bool _named = false;
  TogetherTo? _to;
  PickedFile? _photo;

  /// The photo sent in the group, and which it was: a second press of Ask
  /// does not send it again.
  (PickedFile, String)? _sent;
  late DateTime _due = _today.add(const Duration(days: 7));

  /// The key a bill is asked once by, and what was asked with it: a change
  /// is another bill.
  String _key = '', _asked = '';

  DateTime get _today {
    final l = _p.now().toUtc().add(const Duration(hours: 1));
    return DateTime(l.year, l.month, l.day);
  }

  int get _kobo => dealKobo(_amount.text.replaceAll(',', '')) ?? 0;
  int get _fee => _to == null || _to!.isBank ? widget.feeKobo : 0;
  int get _total => _kobo == 0 ? 0 : _kobo + _fee;

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _amount.dispose();
    _title.dispose();
    super.dispose();
  }

  static const _monthsOf = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

  void _pickWhat(String w) => setState(() {
    _what = w;
    if (_named && _title.text.trim().isNotEmpty) return;
    _named = false;
    final month = _monthsOf[_today.month - 1];
    _title.text = switch (w) { 'water' => 'Water for $month', 'security' => 'Security for $month', _ => '' };
  });

  Future<void> _pickTo() async {
    FocusScope.of(context).unfocus();
    final v = await showTkOpenSheet<TogetherTo>(context, (_) => TogetherToSheet(place: _p, was: _to));
    if (v != null && mounted) setState(() => _to = v);
  }

  Future<void> _pickPhoto() async {
    FocusScope.of(context).unfocus();
    final v = await pickAction(context, title: 'The bill or the quote', actions: [('camera', 'Take a photo', 'b-camera', false), ('photo', 'Choose a photo', 'b-image', false), if (_photo != null) ('off', 'Take it off', 'b-trash', true)]);
    if (v == null || !mounted) return;
    if (v == 'off') return setState(() => _photo = null);
    try {
      final f = await _p.pickPhoto(v == 'camera');
      if (f != null && mounted) setState(() => _photo = f);
    } on Object catch (e) {
      if (mounted) sayPickProblem(context, e, camera: v == 'camera');
    }
  }

  Future<void> _pickWho() async {
    FocusScope.of(context).unfocus();
    final v = await tkPush<TogetherSplitting>(context, TogetherWhoPage(payers: _payers, split: _split, total: _total, building: _building, place: _place));
    if (v != null && mounted) setState(() => _split = v);
  }

  Future<void> _pickDay() async {
    FocusScope.of(context).unfocus();
    final d = await showDatePicker(context: context, initialDate: _due, firstDate: _today, lastDate: _today.add(const Duration(days: 60)));
    if (d != null && mounted) setState(() => _due = d);
  }

  Future<void> _ask() => sending(() async {
    final title = _title.text.trim();
    final to = _to;
    if (_kobo < 100) throw FormProblem('Say how much, like 35,000.');
    if (_kobo % 100 != 0) throw FormProblem('Give the whole amount, in naira.');
    if (title.isEmpty) throw FormProblem('Say what it is, like ${togetherLike(_what)}.');
    if (to == null) throw FormProblem('Say who it pays.');
    final wrong = _split.wrong(_payers, _total, _building);
    if (wrong.isNotEmpty) throw FormProblem(wrong);
    final f = _photo;
    String? photo;
    if (f != null) {
      if (_sent?.$1 != f) _sent = (f, await _p.sendPhoto(f));
      photo = _sent!.$2;
    }
    final each = _split.of(_payers, _total);
    final all = _split.typed == null && each.length == _payers.length;
    final body = AskTogetherRequest(
      what: _what,
      title: title,
      amountKobo: _kobo,
      payee: to.body,
      dueOn: dayKey(_due),
      photoMessageId: photo,
      shares: all
          ? null
          : [
              for (final MapEntry(key: id, value: kobo) in each.entries)
                AskTogetherRequestSharesItem(unitId: _building ? id : null, personId: _building ? null : id, amountKobo: _split.typed == null ? null : kobo),
            ],
    );
    final as = '${body.toJson()}';
    if (_asked != as) {
      _asked = as;
      _key = newClientId(_p.now(), 1);
    }
    return (await _p.book.api.askTogether(id: _p.group, body: body, idempotencyKey: _key)).together;
  }, done: 'Asked in ${_p.name}');

  String get _who {
    final each = _split.of(_payers, _total);
    final n = togetherCount(each.length, _place);
    if (_total == 0) return n;
    final words = _split.typed != null ? 'different amounts' : togetherEach(each.values);
    return [n, if (words.isNotEmpty) words].join(', ');
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final to = _to;
    final wrongSplit = _split.typed == null || _total == 0 ? '' : _split.wrong(_payers, _total, _building);
    return TkFormSheet(
      title: 'Pay together',
      sub: 'In ${_p.name}',
      action: busy ? 'Asking…' : 'Ask ${togetherCount(_split.inn.length, _place)}',
      onAction: busy ? null : _ask,
      wrong: error,
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: TkChoiceChips<String>(label: 'What for', chips: [for (final (k, w, _) in togetherWhatsFor(_building)) (k, w)], on: _what, onPick: _pickWhat),
        ),
        const SizedBox(height: 18),
        TkFormGroup(
          children: [
            TkKitField(
              label: 'How much altogether',
              hint: _kobo == 0 || _fee == 0 ? null : 'And ${naira(_fee)} the bank takes to send it: ${naira(_total)}',
              child: TkTextBox(controller: _amount, money: true, figure: 31, prefix: '₦', max: 15),
            ),
            TkKitField(
              label: 'What it is',
              child: Focus(
                canRequestFocus: false,
                onFocusChange: (on) => _named = _named || on,
                child: TkTextBox(controller: _title, max: 60, hint: togetherLike(_what), voice: false),
              ),
            ),
            TkKitField(
              label: 'Who it pays',
              field: false,
              under: to == null ? null : (to.isBank && to.name.isNotEmpty ? TkCheckedName(to.under) : Text(to.under, style: tkText(size: 14.5, lineHeight: 1.35, color: t.muted))),
              child: TkPickBox(label: 'Who it pays', shown: to?.shown ?? 'A bank account, or someone here', empty: to == null, onTap: _pickTo),
            ),
            TkKitField(
              label: 'The bill or the quote, if you have it',
              field: false,
              child: TkPickBox(label: 'The bill or the quote', shown: _photo?.name ?? 'Add a photo', empty: _photo == null, icon: 'b-camera', onTap: _pickPhoto),
            ),
            TkKitField(
              label: 'Who pays',
              field: false,
              error: wrongSplit.isEmpty ? null : wrongSplit,
              child: TkPickBox(label: 'Who pays', shown: _who, onTap: _pickWho),
            ),
            TkKitField(label: 'Pay by', field: false, child: TkPickBox(label: 'Pay by', shown: togetherDayLong(_due), icon: 'b-calendar', onTap: _pickDay)),
          ],
        ),
        const SizedBox(height: 18),
        TogetherNote(
          widget.test
              ? 'This is a test: no real money moves.'
              : to?.personId == _p.you && to != null
              ? 'It pays you, so two others must agree before it is sent.'
              : 'Once everyone has paid, you and one other must agree before it is sent.',
        ),
      ],
    );
  }
}

/// Who a bill pays: a bank account, its name checked with the bank, or
/// someone in the group who has a wallet.
class TogetherToSheet extends StatefulWidget {
  const TogetherToSheet({super.key, required this.place, this.was});
  final TogetherPlace place;
  final TogetherTo? was;

  @override
  State<TogetherToSheet> createState() => _TogetherToSheetState();
}

class _TogetherToSheetState extends State<TogetherToSheet> {
  late bool _bankWay = widget.was?.isBank ?? true;
  late final _number = TextEditingController(text: widget.was?.number ?? '');
  late String _bank = widget.was?.bank ?? '', _code = widget.was?.code ?? '', _name = widget.was?.name ?? '';
  late String _person = widget.was?.personId ?? '';
  late String _numberWas = _number.text;
  List<ListPayBanksResponseBanksItem>? _banks;
  String _banksFor = '';
  bool _checking = false, _opening = false;

  /// The bank was asked and has no such account.
  bool _none = false;
  String? _error;

  TaskiemApi get _api => widget.place.auth.you.api;
  bool get _whole => RegExp(r'^\d{10}$').hasMatch(_number.text);

  @override
  void initState() {
    super.initState();
    _number.addListener(_typed);
  }

  @override
  void dispose() {
    _number.dispose();
    super.dispose();
  }

  void _typed() {
    if (_number.text == _numberWas) return;
    _numberWas = _number.text;
    setState(() => (_name = '', _none = false, _error = null));
    if (_whole && _code.isNotEmpty) unawaited(_check());
  }

  Future<void> _pickBank() async {
    if (_opening) return;
    setState(() => (_opening = true, _error = null));
    final n = _whole ? _number.text : '';
    try {
      if (_banks == null || _banksFor != n) {
        _banks = (await _api.listPayBanks(account: n.isEmpty ? null : n)).banks;
        _banksFor = n;
      }
    } on Object catch (e) {
      if (mounted) setState(() => (_error = sayFailure(e), _opening = false));
      return;
    }
    if (!mounted) return;
    setState(() => _opening = false);
    final list = _banks!;
    final v = await pickPayBank(context, list, value: _bank.isEmpty ? null : _bank, forNumber: n.isNotEmpty, backLabel: 'Back to who it pays');
    if (v == null || !mounted) return;
    setState(() => (_bank = v, _code = list.where((b) => b.name == v).firstOrNull?.code ?? '', _name = '', _none = false));
    if (_whole) unawaited(_check());
  }

  /// The bank's own name for the account, as it is asked before money is
  /// sent. Where it cannot be asked here, the server asks as the bill is made.
  Future<void> _check() async {
    final n = _number.text, code = _code;
    setState(() => _checking = true);
    try {
      final r = await _api.payNameCheck(body: PayNameCheckRequest(accountNumber: n, bankCodes: [code]));
      if (!mounted || n != _number.text || code != _code) return;
      final said = r.banks.where((b) => b.bankCode == code).firstOrNull;
      setState(() => (_name = said?.accountName ?? '', _none = said != null && (said.accountName ?? '').isEmpty && (said.problem ?? '').startsWith('No account')));
    } on Object {
      // Asked again by the server.
    } finally {
      if (mounted) setState(() => _checking = false);
    }
  }

  void _done() {
    if (_bankWay) {
      if (!_whole) return setState(() => _error = 'An account number is 10 digits.');
      if (_code.isEmpty) return setState(() => _error = _bank.isEmpty ? 'Choose the bank.' : 'That bank can’t be paid from here yet.');
      if (_none) return setState(() => _error = 'The bank has no account with that number. Check the number and the bank.');
      Navigator.of(context).pop(TogetherTo.bank(code: _code, bank: _bank, number: _number.text, name: _name));
    } else {
      final m = widget.place.members().where((m) => m.personId == _person).firstOrNull;
      if (m == null) return setState(() => _error = 'Choose who it pays.');
      Navigator.of(context).pop(TogetherTo.person(personId: m.personId, name: m.name));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final members = widget.place.members();
    return TkFormSheet(
      title: 'Who it pays',
      sub: 'Everyone sees this before they pay',
      action: _checking ? 'Checking the name…' : 'Done',
      onAction: _checking ? null : _done,
      wrong: _error,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 10, 4, 0),
          child: TkChoiceChips<bool>(label: 'How it is paid', chips: const [(true, 'A bank account'), (false, 'Someone here')], on: _bankWay, onPick: (v) => setState(() => (_bankWay = v, _error = null))),
        ),
        const SizedBox(height: 18),
        if (_bankWay)
          TkFormGroup(
            children: [
              TkKitField(label: 'Account number', child: TkTextBox(controller: _number, digits: 10, hint: '10 digits')),
              TkKitField(
                label: 'Bank',
                field: false,
                under: _name.isNotEmpty ? Semantics(liveRegion: true, label: 'The bank’s name for it: $_name', excludeSemantics: true, child: TkCheckedName(_name)) : null,
                child: TkPickBox(label: 'Bank', shown: _bank.isEmpty ? (_opening ? 'Loading the banks…' : 'Choose the bank') : _bank, empty: _bank.isEmpty, onTap: _pickBank),
              ),
              if (_none) Text('The bank has no account with that number. Check the number and the bank.', style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: t.danger)),
            ],
          )
        else ...[
          const TkQuiet('It goes to their Taskiem wallet, and the bank takes nothing.'),
          const SizedBox(height: 8),
          TkPanel(
            inset: 66,
            children: [
              for (final m in members)
                Semantics(
                  inMutuallyExclusiveGroup: true,
                  checked: _person == m.personId,
                  child: TkListRow(
                    title: m.you ? 'You' : m.name,
                    face: PersonFace(name: m.name, transport: widget.place.auth.transport, photo: m.person?.photo, size: 46),
                    trailing: TkTaskRing(done: _person == m.personId),
                    onTap: () => setState(() => (_person = m.personId, _error = null)),
                  ),
                ),
            ],
          ),
        ],
      ],
    );
  }
}

/// Who pays (S3): each ticked or left out, the same amount or each its own.
class TogetherWhoPage extends StatefulWidget {
  const TogetherWhoPage({super.key, required this.payers, required this.split, required this.total, required this.building, required this.place});
  final List<TogetherPayer> payers;
  final TogetherSplitting split;
  final int total;
  final bool building;

  /// What they are called, '' for people.
  final String place;

  @override
  State<TogetherWhoPage> createState() => _TogetherWhoPageState();
}

class _TogetherWhoPageState extends State<TogetherWhoPage> {
  late final _inn = {...widget.split.inn};
  late bool _same = widget.split.typed == null;
  late final Map<String, TextEditingController> _boxes = {
    for (final p in widget.payers) p.id: TextEditingController(text: _plain(widget.split.typed?[p.id] ?? 0))..addListener(() => setState(() {})),
  };

  static String _plain(int kobo) => kobo == 0 ? '' : naira(kobo).substring(1);

  @override
  void dispose() {
    for (final c in _boxes.values) {
      c.dispose();
    }
    super.dispose();
  }

  TogetherSplitting get _now => TogetherSplitting(
    inn: {..._inn},
    typed: _same ? null : {for (final id in _inn) id: dealKobo(_boxes[id]!.text.replaceAll(',', '')) ?? 0},
  );

  void _way(bool same) => setState(() {
    if (_same == same) return;
    // Different amounts begin as what each would have paid.
    if (!same && _boxes.values.every((c) => c.text.isEmpty)) {
      for (final MapEntry(key: id, value: kobo) in _now.of(widget.payers, widget.total).entries) {
        _boxes[id]!.text = _plain(kobo);
      }
    }
    _same = same;
  });

  void _tick(String id) => setState(() => _inn.contains(id) ? _inn.remove(id) : _inn.add(id));

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final split = _now;
    final each = split.of(widget.payers, widget.total);
    final wrong = widget.total == 0 && !_same ? 'Say how much altogether first.' : split.wrong(widget.payers, widget.total, widget.building);
    final what = _same ? togetherEach(each.values).replaceFirst('about', 'About') : naira(widget.total);
    return TkOpen(
      child: TkPageScreen(
        title: 'Who pays',
        foot: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            if (wrong.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 10), child: TkWrong(wrong)),
            TkCta(label: 'Done', onTap: wrong.isNotEmpty ? null : () => Navigator.of(context).pop(split)),
          ],
        ),
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 4, 4, 14),
            child: Wrap(
              alignment: WrapAlignment.spaceBetween,
              crossAxisAlignment: WrapCrossAlignment.end,
              spacing: 12,
              runSpacing: 4,
              children: [
                if (widget.total > 0 && what.isNotEmpty) Text(what, style: tkOpenFigure(size: 30, color: t.text)),
                Text('${each.length} of ${togetherCount(widget.payers.length, widget.place)}', style: tkText(size: 15, lineHeight: 1.6, color: t.muted)),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 10),
            child: TkChoiceChips<bool>(label: 'How it is shared', chips: const [(true, 'Equal'), (false, 'Different amounts')], on: _same, onPick: _way),
          ),
          TkPanel(
            inset: 66,
            children: [
              for (final p in widget.payers)
                _PayerRow(
                  p: p,
                  on: _inn.contains(p.id),
                  kobo: each[p.id] ?? 0,
                  box: _same || !_inn.contains(p.id) ? null : _boxes[p.id],
                  amounts: widget.total > 0,
                  building: widget.building,
                  onTick: () => _tick(p.id),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _PayerRow extends StatelessWidget {
  const _PayerRow({required this.p, required this.on, required this.kobo, required this.box, required this.amounts, required this.building, required this.onTick});
  final TogetherPayer p;
  final bool on, amounts, building;
  final int kobo;
  final TextEditingController? box;
  final VoidCallback onTick;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final sub = !on ? 'Left out' : (p.you && building ? 'You' : (p.empty ? 'No one yet' : 'In this group'));
    final name = p.who.isEmpty ? p.name : '${p.name}, ${p.who}';
    final tick = TapArea(
      child: Semantics(
        checked: on,
        label: '$name, $sub${amounts && on ? ', ${naira(kobo)}' : ''}',
        onTap: onTick,
        excludeSemantics: true,
        child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: onTick, child: TkTaskRing(done: on)),
      ),
    );
    return GestureDetector(
      behavior: HitTestBehavior.opaque,
      excludeFromSemantics: true,
      onTap: onTick,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 10),
        child: Row(
          children: [
            ExcludeSemantics(child: Opacity(opacity: on ? 1 : 0.5, child: p.empty ? TogetherRound(icon: 'b-home', ink: t.muted, size: 42) : TkFace(tkInitials(p.face), size: 42, name: p.face))),
            const SizedBox(width: 14),
            Expanded(
              child: ExcludeSemantics(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text.rich(
                      TextSpan(text: p.name, children: [if (p.who.isNotEmpty) TextSpan(text: ' · ${p.who}', style: tkText(size: 16, lineHeight: 1.3, color: t.muted))]),
                      maxLines: 2,
                      overflow: TextOverflow.ellipsis,
                      style: tkText(size: 16, weight: 560, lineHeight: 1.3, color: on ? t.text : t.muted),
                    ),
                    Text(sub, style: tkText(size: 14, lineHeight: 1.35, color: on ? t.muted : TkLook.of(context).orangeInk)),
                  ],
                ),
              ),
            ),
            const SizedBox(width: 10),
            if (box != null)
              SizedBox(width: 104, child: TkTextBox(controller: box!, money: true, prefix: '₦', height: 44, size: 16, max: 12))
            else if (amounts)
              ExcludeSemantics(child: Text(naira(kobo), style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: on ? t.text : t.muted))),
            const SizedBox(width: 12),
            tick,
          ],
        ),
      ),
    );
  }
}
