// The sheets of Smarto in the chat (docs/spec/saved-smart-objects.md §16):
// New Smarto (a name, and what is known of them, a tile for each kind),
// one thing added to a Smarto, and a Smarto changed (the Saved page's own
// sheet, saved_smart.dart).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/mobile.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/open_money.dart';
import '../kit/sheet.dart';
import '../kit/tiles.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'saved_accounts.dart' show SavedApi, SavedBank, SavedBanks, cleanAccountNumber, savedNameProblem;
import 'saved_picks.dart' show SavedPicks;
import 'saved_smart.dart' show SmartoSheet;

/// The four things a Smarto shows as tiles.
const smartoTiles = <({String group, String what, String icon, TkTileTone tone, String ask})>[
  (group: 'account', what: 'Account', icon: 'b-bank', tone: TkTileTone.account, ask: 'Their account'),
  (group: 'phone', what: 'Phone', icon: 'b-phone', tone: TkTileTone.phone, ask: 'Their phone number'),
  (group: 'email', what: 'Email', icon: 'b-mail', tone: TkTileTone.email, ask: 'Their email'),
  (group: 'address', what: 'Address', icon: 'b-pin', tone: TkTileTone.address, ask: 'Their address'),
];

/// Something typed for a tile: what is sent, and how the tile shows it.
typedef SmartoDetail = ({SavedObjectIn body, String shown});

/// Letters without their accents, for a @name (the web's lib/smarto.ts
/// takes any mark off): those of Nigeria's languages, and the usual others.
const _plain = {
  'a': 'àáâãäåāǎ', 'b': 'ɓ', 'c': 'çć', 'd': 'ɗ', 'e': 'èéêëēěẹ', 'i': 'ìíîïīǐị', 'k': 'ƙ', 'n': 'ñńǹṅŋ', 'o': 'òóôõöōǒọ', 's': 'ṣśš', 'u': 'ùúûüūǔụ', 'y': 'ýÿƴ', 'z': 'žź',
};
String _unaccented(String s) {
  var out = s.replaceAll(RegExp('[\u0300-\u036f]'), '');
  _plain.forEach((to, from) => out = out.replaceAll(RegExp('[$from]'), to));
  return out;
}

/// "Tunde Bello" is @tunde-bello, "Adébáyọ̀" @adebayo.
String smartoNameOf(String title) {
  final n = _unaccented(title.trim().toLowerCase()).replaceFirst(RegExp('^@'), '').replaceAll(RegExp(r"['’.]"), '').replaceAll(RegExp('[^a-z0-9]+'), '-').replaceAll(RegExp(r'^-+|-+$'), '');
  return n.length <= 32 ? n : n.substring(0, 32).replaceAll(RegExp(r'-+$'), '');
}

/// New Smarto: the name of the one made, or null. One closed after only
/// some of it was saved is made too.
Future<String?> newSmarto(BuildContext context, Auth auth, {String title = ''}) async {
  String? made;
  return await showTkOpenSheet<String>(context, (_) => NewSmartoSheet(auth: auth, title: title, onMade: (n) => made = n)) ?? made;
}

/// One more thing in the Smarto [name] (or a saved thing by that name,
/// which becomes one): asked which kind unless [group] says it. True when
/// something was added.
Future<bool> addToSmarto(BuildContext context, Auth auth, {required String owner, required String id, required String name, required String title, String? group, bool smart = true}) async {
  var what = group;
  if (what == null) {
    what = await showTkOpenSheet<String>(context, (_) => _WhichThing(name: name, title: title, smart: smart));
    if (what == null || !context.mounted) return false;
  }
  if (what == 'saved') return editSmarto(context, auth, owner: owner, id: id);
  final api = SavedApi(auth, owner == 'mine');
  final done = await showTkOpenSheet<bool>(
    context,
    (_) => SmartoDetailSheet(
      api: api,
      group: what!,
      crumb: '@$name',
      action: 'Add to @$name',
      save: (d) => api.group(name, _named(d.body, title)),
    ),
  );
  if (done != true) return false;
  SavedPicks.saves++;
  if (context.mounted) showTkToast(context, 'Added to @$name');
  return true;
}

/// The Smarto's own sheet, as the Saved page opens it. True when something
/// changed.
Future<bool> editSmarto(BuildContext context, Auth auth, {required String owner, required String id}) async {
  final api = SavedApi(auth, owner == 'mine');
  try {
    final got = await api.list();
    if (!context.mounted) return false;
    final x = got.saved.where((x) => x.id == id).firstOrNull;
    if (x == null) {
      showTkToast(context, 'That Smarto is gone.', error: true);
      return true;
    }
    // Told as it changes: put away with its cross, it says nothing.
    var changed = false;
    await showTkOpenSheet<bool>(context, (_) => SmartoSheet(api: api, smarto: x, others: [for (final o in got.saved) if (o.id != id) o], manage: x.toChange, onChanged: () => changed = true));
    if (changed) SavedPicks.saves++;
    return changed;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return false;
  }
}

SavedObjectIn _named(SavedObjectIn b, String title) =>
    SavedObjectIn(kind: b.kind, title: title, bankName: b.bankName, bankCode: b.bankCode, codeFrom: b.codeFrom, accountNumber: b.accountNumber, details: b.details);

/// Which kind of thing to add: the four tiles, or one saved already.
class _WhichThing extends StatelessWidget {
  const _WhichThing({required this.name, required this.title, required this.smart});
  final String name, title;

  /// A Smarto already, which may take something saved before.
  final bool smart;

  @override
  Widget build(BuildContext context) => TkSheet(
    title: 'Add to $title',
    at: '@$name',
    fit: true,
    body: ListView(
      shrinkWrap: true,
      padding: EdgeInsets.fromLTRB(20, 8, 20, 18 + MediaQuery.paddingOf(context).bottom),
      children: [
        TkTileGrid([for (final k in smartoTiles) TkFactTile(tone: k.tone, icon: k.icon, what: k.what, onTap: () => Navigator.of(context).pop(k.group))]),
        if (smart) ...[
          const SizedBox(height: 14),
          TkListRow(title: 'Something saved already', sub: 'From what you saved before', icon: 'b-bookmark', onTap: () => Navigator.of(context).pop('saved')),
        ],
      ],
    ),
  );
}

/// A name, and what is known of them. The first thing makes the Smarto,
/// the rest go in it.
class NewSmartoSheet extends StatefulWidget {
  const NewSmartoSheet({super.key, required this.auth, this.title = '', this.onMade});
  final Auth auth;
  final String title;

  /// The first thing saved: there is a Smarto by this name.
  final ValueChanged<String>? onMade;

  @override
  State<NewSmartoSheet> createState() => _NewSmartoSheetState();
}

class _NewSmartoSheetState extends State<NewSmartoSheet> with TkSending {
  late final _title = TextEditingController(text: widget.title);
  final _known = <String, SmartoDetail>{};

  /// Those saved already, should one after them fail: they are not sent
  /// again.
  final _done = <String>{};
  bool _busy = false;
  String? _error;

  /// A business's, for those who may change its saved things; else, or when
  /// chosen, the person's own.
  late final bool _choose = !widget.auth.isYou && widget.auth.can('saved.manage');
  late bool _mine = !_choose;

  @override
  void initState() {
    super.initState();
    // Put right as they type: what was wrong is no longer said.
    _title.addListener(() => setState(() => _error = null));
  }

  @override
  void dispose() {
    _title.dispose();
    super.dispose();
  }

  Future<void> _fill(String group) async {
    if (_busy || _done.contains(group)) return;
    final d = await showTkOpenSheet<SmartoDetail>(
      context,
      (_) => SmartoDetailSheet(api: SavedApi(widget.auth, _mine), group: group, crumb: _title.text.trim().isEmpty ? 'New Smarto' : _title.text.trim(), action: 'Done', had: _known[group]),
    );
    if (d != null && mounted) setState(() => (_known[group] = d, _error = null));
  }

  Future<void> _save() async {
    final title = _title.text.trim();
    final name = smartoNameOf(title);
    final problem = title.isEmpty
        ? 'Give them a name, like Tunde or Bola Stores.'
        : savedNameProblem(name) ?? (_known.isEmpty ? 'Fill in one thing you know about them. The rest can come later.' : null);
    if (problem != null) return setState(() => _error = problem);
    setState(() => (_busy = true, _error = null));
    final api = SavedApi(widget.auth, _mine);
    final route = ModalRoute.of(context);
    Future<String> all() async {
      for (final k in smartoTiles) {
        final d = _known[k.group];
        if (d == null || _done.contains(k.group)) continue;
        await api.group(name, _named(d.body, title), makeNew: _done.isEmpty);
        SavedPicks.saves++;
        _done.add(k.group);
        widget.onMade?.call(name);
      }
      return name;
    }

    try {
      await keeping(all());
      if (mounted && (route?.isActive ?? true)) Navigator.of(context).pop(name);
    } on Object catch (e) {
      if (!mounted) return;
      final taken = e is ApiError && _done.isEmpty && e.has('name_taken');
      final left = [for (final k in smartoTiles) if (_known.containsKey(k.group) && !_done.contains(k.group)) k.what.toLowerCase()];
      setState(() {
        _busy = false;
        _error = taken
            ? 'You already have something called @$name. Choose another name, or type /smarto add $name to add to it.'
            : _done.isEmpty
            ? sayFailure(e)
            : '@$name is made, but the ${left.first} was not saved: ${sayFailure(e)}';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final name = smartoNameOf(_title.text);
    Widget asked(String words) => tkOnLine(Text(words, style: tkText(size: 14, weight: 500, lineHeight: 1.35, color: t.muted)));
    final business = widget.auth.me?.tenantName ?? 'The business';
    return TkFormSheet(
      title: 'New Smarto',
      crumb: 'One name for everything about someone',
      action: _busy ? 'Saving…' : 'Save Smarto',
      onAction: _busy ? null : _save,
      fit: true,
      wrong: _error,
      children: [
        TkFormGroup(
          children: [
            TkKitField(
              label: 'Name',
              hint: name.isEmpty ? 'A person or a business' : 'You will call them up as @$name',
              child: TkTextBox(controller: _title, max: 80, hint: 'Tunde', enabled: _done.isEmpty),
            ),
          ],
        ),
        asked('What do you know about them?'),
        tkOnLine(TkTileGrid([
          for (final k in smartoTiles)
            TkFactTile(key: ValueKey('smarto-${k.group}'), tone: k.tone, icon: k.icon, what: _done.contains(k.group) ? '${k.what}, saved' : k.what, title: _known[k.group]?.shown, onTap: _busy ? null : () => unawaited(_fill(k.group))),
        ])),
        const TkQuiet('One is enough. The rest can come later.'),
        if (_choose && _done.isEmpty)
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Who can see it?',
                field: false,
                child: TkChoiceChips<bool>(label: 'Who can see it', chips: [(false, business), (true, 'Only me')], on: _mine, onPick: (v) => setState(() => _mine = v)),
              ),
            ],
          ),
      ],
    );
  }
}

/// One thing known of someone: an account (its bank and number), a phone,
/// an email or an address. Pops the [SmartoDetail], or, with [save], saves
/// it first and pops true.
class SmartoDetailSheet extends StatefulWidget {
  const SmartoDetailSheet({super.key, required this.api, required this.group, required this.crumb, required this.action, this.had, this.save});
  final SavedApi api;
  final String group, crumb, action;
  final SmartoDetail? had;
  final Future<Object?> Function(SmartoDetail)? save;

  @override
  State<SmartoDetailSheet> createState() => _SmartoDetailSheetState();
}

class _SmartoDetailSheetState extends State<SmartoDetailSheet> with TkSending {
  late final _k = smartoTiles.firstWhere((k) => k.group == widget.group);
  late final _one = TextEditingController(text: switch (widget.group) {
    'account' => widget.had?.body.accountNumber,
    'phone' => widget.had?.body.details?['phone'],
    'email' => widget.had?.body.details?['email'],
    _ => widget.had?.body.details?['line'],
  } as String? ?? '');
  late final _area = TextEditingController(text: widget.had?.body.details?['area'] as String? ?? '');
  SavedBanks? _banks;
  SavedBank? _bank;
  String? _error;

  /// Why the banks did not load: a press on Bank asks again.
  String? _bankError;

  @override
  void initState() {
    super.initState();
    for (final c in [_one, _area]) {
      c.addListener(_touched);
    }
    if (widget.group == 'account') unawaited(_loadBanks());
  }

  @override
  void dispose() {
    _one.dispose();
    _area.dispose();
    super.dispose();
  }

  /// Put right as they type: what was wrong is no longer said.
  void _touched() {
    if (_error != null || error != null) setState(() => _error = error = null);
  }

  Future<void> _loadBanks() async {
    if (_bankError != null) setState(() => _bankError = null);
    try {
      final b = await widget.api.banks();
      final had = widget.had?.body;
      if (mounted) setState(() => (_banks = b, _bank = had == null ? null : b.banks.where((x) => x.name == had.bankName).firstOrNull));
    } on Object catch (e) {
      if (mounted) setState(() => _bankError = sayFailure(e));
    }
  }

  Future<void> _pickBank() async {
    final list = _banks;
    if (list == null) {
      if (_bankError != null) unawaited(_loadBanks());
      return;
    }
    final v = await pickOneOf(
      context,
      title: 'Bank',
      value: _bank == null ? null : '${_bank!.code}|${_bank!.name}',
      choices: [for (final b in list.banks) ('${b.code}|${b.name}', b.name, '')],
      searchHint: list.banks.length > 8 ? 'Find the bank: guaranty, kuda…' : null,
    );
    if (v != null && mounted) setState(() => (_bank = list.banks.firstWhere((b) => '${b.code}|${b.name}' == v), _error = null));
  }

  /// What was typed, or what is wrong with it.
  (SmartoDetail?, String?) _read() {
    final words = _one.text.trim();
    switch (widget.group) {
      case 'account':
        final n = cleanAccountNumber(words);
        final b = _bank;
        if (b == null) return (null, 'Choose the bank.');
        if (!RegExp(r'^\d{10}$').hasMatch(n)) return (null, 'An account number is 10 digits.');
        return ((body: SavedObjectIn(kind: 'bank_account', bankName: b.name, bankCode: b.code.isEmpty ? null : b.code, codeFrom: b.code.isEmpty ? null : _banks?.from, accountNumber: n), shown: '${b.name} ••${n.substring(6)}'), null);
      case 'phone':
        final digits = words.replaceAll(RegExp(r'\D'), '');
        if (digits.length < 10 || digits.length > 15) return (null, 'Type the whole phone number, like 0803 123 4567.');
        return ((body: SavedObjectIn(kind: 'person', details: {'phone': words}), shown: '••${digits.substring(digits.length - 4)}'), null);
      case 'email':
        if (!RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(words)) return (null, 'Type the whole email, like tunde@bello.com.');
        return ((body: SavedObjectIn(kind: 'person', details: {'email': words}), shown: words), null);
      default:
        final area = _area.text.trim();
        if (words.isEmpty) return (null, 'Type the street and number.');
        return ((body: SavedObjectIn(kind: 'place', details: {'line': words, if (area.isNotEmpty) 'area': area}), shown: [words, if (area.isNotEmpty) area].join(', ')), null);
    }
  }

  Future<void> _go() async {
    final (d, problem) = _read();
    if (d == null) return setState(() => _error = problem);
    final save = widget.save;
    if (save == null) return Navigator.of(context).pop(d);
    _error = null;
    await sending(() async {
      await save(d);
      return true;
    });
  }

  @override
  Widget build(BuildContext context) {
    return TkFormSheet(
      title: _k.ask,
      crumb: widget.crumb,
      fit: true,
      wrong: _error ?? error ?? _bankError,
      action: busy ? 'Saving…' : widget.action,
      onAction: busy ? null : _go,
      children: [
        TkFormGroup(
          children: switch (widget.group) {
            'account' => [
              TkKitField(
                label: 'Bank',
                field: false,
                child: TkPickBox(label: 'Bank', shown: _banks == null ? (_bankError == null ? 'Loading the banks…' : 'Load the banks again') : (_bank?.name ?? 'Choose the bank'), empty: _bank == null, onTap: _pickBank),
              ),
              TkKitField(label: 'Account number', child: TkTextBox(controller: _one, digits: 10, hint: '10 digits')),
            ],
            'phone' => [TkKitField(label: 'Phone number', hint: 'For airtime, delivery and invoices', child: TkTextBox(controller: _one, phone: true, max: 20, hint: '0803 123 4567'))],
            'email' => [TkKitField(label: 'Email', hint: 'Where their invoices go', child: TkTextBox(controller: _one, plain: true, email: true, max: 200, hint: 'name@example.com'))],
            _ => [
              TkKitField(label: 'Street and number', child: TkTextBox(controller: _one, max: 200, hint: 'Such as 12 Allen Avenue')),
              TkKitField(label: 'Area (optional)', child: TkTextBox(controller: _area, max: 80, hint: 'Such as Ikeja')),
            ],
          },
        ),
      ],
    );
  }
}
