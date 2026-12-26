// Smartos (docs/spec/saved-smart-objects.md §4, §5, §7, §12): one name
// for several saved things of one owner. A Smarto holds no details, only
// its parts, each with a label and, one per kind, the main one. Here: its
// sheet on the Saved page (its parts, Make main, Rename label, Remove
// from, Add a part, Change the name, Ungroup), the offer to group when a name is taken
// (409 group_offer, then POST …/saved/group with the same body), and the
// offer of the name back when one part is left. And paying one (§6.2,
// §6.3): which account, asked on a short sheet (a payment's Change, or a
// 409 which_account), and Change itself.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/kit.dart' show TkAppLook;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show showTkOpenSheet, TkQuiet;
import '../kit/open_saved.dart' show showTkActs, TkSoftRound;
import '../kit/open_settings.dart' show TkEndWords;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show askSure, pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'saved_accounts.dart' show SavedAccountSheet, SavedApi, SavedThingSheet, cleanSavedName, savedKinds, savedNameProblem;
import 'saved_one.dart' show pickSavedThing, savedIcon, SavedRow;
import 'smarto_sheets.dart' show addToSmarto;

/// What one is called in the product (§15.1).
const smartoOne = 'Smarto';
const smartoMany = 'Smartos';

/// The answer to saving under a name taken: what has it, and the names
/// each would take once grouped.
class SavedGroupOffer {
  const SavedGroupOffer({required this.name, required this.holder, this.holderName, this.holderLabel, this.parts, required this.newName, required this.newLabel});

  /// The name taken.
  final String name;

  /// What has the name now.
  final SavedObject holder;

  /// The holder's name and label once grouped (it is not a Smarto yet).
  final String? holderName;
  final String? holderLabel;

  /// The holder's parts, when it is a Smarto already.
  final List<SavedPart>? parts;

  /// The new thing's name and label once grouped.
  final String newName;
  final String newLabel;

  /// The offer in a 409, or null when it holds none.
  static SavedGroupOffer? of(ApiError e) {
    final o = e.body['group_offer'];
    if (e.status != 409 || o is! Map<String, dynamic>) return null;
    try {
      return SavedGroupOffer(
        name: o['name'] as String,
        holder: SavedObject.fromJson(o['holder'] as Map<String, dynamic>),
        holderName: o['holder_name'] as String?,
        holderLabel: o['holder_label'] as String?,
        parts: o['parts'] == null ? null : [for (final p in o['parts'] as List) SavedPart.fromJson(p as Map<String, dynamic>)],
        newName: o['new_name'] as String,
        newLabel: (o['new_label'] as String?) ?? '',
      );
    } on Object {
      return null;
    }
  }
}

/// Saves [body] as new; when its name is taken by another of the owner's
/// things, offers to group them under it, and groups them on Group them.
/// Choose another name: the 409 is thrown on, for the form to say so.
Future<SavedObjectResult> saveOrGroup(BuildContext context, SavedApi api, SavedObjectIn body) async {
  try {
    return await api.add(body);
  } on ApiError catch (e) {
    final offer = SavedGroupOffer.of(e);
    if (offer == null || !context.mounted) rethrow;
    final r = await offerGroup(context, api, body, offer);
    if (r == null) rethrow;
    return r;
  }
}

/// The group offer's sheet; the grouped thing as saved, or null when
/// another name is chosen.
Future<SavedObjectResult?> offerGroup(BuildContext context, SavedApi api, SavedObjectIn body, SavedGroupOffer offer) async {
  final r = await showTkOpenSheet<SavedObjectResult>(context, (_) => GroupOfferSheet(api: api, body: body, offer: offer));
  if (r != null && context.mounted) {
    final names = [for (final p in r.saved.parts ?? const <SavedPart>[]) '@${p.name}'];
    showTkToast(context, names.isEmpty ? 'Grouped under @${offer.name}' : '@${offer.name} now holds ${_and(names)}');
  }
  return r;
}

String _and(List<String> xs) => xs.length < 2 ? xs.join() : '${xs.sublist(0, xs.length - 1).join(', ')} and ${xs.last}';

/// "@adeyemi is taken by Adeyemi. Group them under @adeyemi?", each thing
/// listed with the name it keeps. Pops the new thing as saved (its result
/// holding the Smarto's parts) on Group them.
class GroupOfferSheet extends StatefulWidget {
  const GroupOfferSheet({super.key, required this.api, required this.body, required this.offer});
  final SavedApi api;
  final SavedObjectIn body;
  final SavedGroupOffer offer;

  @override
  State<GroupOfferSheet> createState() => _GroupOfferSheetState();
}

class _GroupOfferSheetState extends State<GroupOfferSheet> {
  bool _busy = false;
  String? _error;

  Future<void> _group() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.api.group(widget.offer.name, widget.body);
      if (!mounted) return;
      // The new thing, as the forms take a save; its Smarto's parts named.
      Navigator.of(context).pop(SavedObjectResult(saved: SavedObject.fromJson({...r.added.toJson(), 'parts': r.saved.toJson()['parts']}), checkProblem: r.checkProblem));
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final o = widget.offer;
    final h = o.holder;
    final smart = h.kind == 'smart';
    final title = (widget.body.title ?? '').trim();
    return TkFormSheet(
      title: 'Group under @${o.name}?',
      fit: true,
      crumb: '@${o.name} is taken',
      sub: smart
          ? '@${o.name} is taken by ${h.title}, a $smartoOne of ${o.parts?.length ?? 0} things. Add this to it?'
          : '@${o.name} is taken by ${h.title}${h.hint.isEmpty ? '' : ' (${h.hint})'}. Group them under @${o.name}?',
      action: _busy ? 'Grouping…' : 'Group them',
      onAction: _busy ? null : _group,
      // One filled button; going back is words under it.
      second: 'Choose another name',
      secondUnder: true,
      onSecond: _busy ? null : () => Navigator.of(context).pop(),
      wrong: _error,
      children: [
        TkSection(
          title: 'Each keeps its own name',
          children: [
            if (smart)
              for (final p in o.parts ?? const <SavedPart>[]) SavedRow(kind: p.kind, title: p.title, name: p.name, hint: p.hint.isEmpty ? p.label : p.hint)
            else
              SavedRow(kind: h.kind, title: h.title, name: o.holderName ?? h.name, hint: h.hint, provider: h.details.type, fileType: h.details.fileType),
            SavedRow(kind: widget.body.kind ?? 'text', title: title.isEmpty ? 'This one' : title, name: o.newName, hint: o.newLabel, end: TkEndWords('New', ink: look.accent)),
          ],
        ),
        TkQuiet('@${o.name} then gives each request the one it needs.'),
      ],
    );
  }
}

/// Only one part is left in a Smarto: offers that part the Smarto's name
/// back ("Only @adeyemi-gtb is left in @adeyemi"); Yes ungroups it with
/// the name going to the part. True when it was given back.
Future<bool> offerNameBack(BuildContext context, SavedApi api, {required String smart, required String part, required String name, required String partName}) async {
  final yes = await askSure(
    context,
    title: 'Only @$partName is left in @$name',
    body: 'Give it the name @$name back? @$name then stops being a $smartoOne.',
    ok: 'Yes, give it back',
    cancel: 'Not now',
    icon: 'b-tag',
  );
  if (!yes || !context.mounted) return false;
  try {
    await api.ungroup(smart, nameTo: part);
    if (context.mounted) showTkToast(context, '@$partName is @$name again');
    return true;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return false;
  }
}

/// A Smarto's sheet: its parts by kind, each with its label, @name, masked
/// hint and Main on the main one of its kind; tapped, Make main, Rename
/// label and Remove from. Add a part and Ungroup under them. [others] are
/// the owner's saved things a part may be added from. Pops true when
/// anything changed.
class SmartoSheet extends StatefulWidget {
  const SmartoSheet({super.key, required this.api, required this.smarto, required this.others, this.manage = true, this.onChanged});

  /// Told at each change, so a sheet put away with its cross is known to
  /// have changed something.
  final VoidCallback? onChanged;
  final SavedApi api;
  final SavedObject smarto;
  final List<SavedObject> others;

  /// Whether its parts may be changed (those who manage saved things).
  final bool manage;

  @override
  State<SmartoSheet> createState() => _SmartoSheetState();
}

class _SmartoSheetState extends State<SmartoSheet> {
  late SavedObject _x = widget.smarto;
  late List<SavedObject> _others = widget.others;

  /// The kinds the Saved page's sheets change.
  static const _changes = {'bank_account', 'person', 'place', 'text', 'provider_account'};
  bool _changed = false;
  bool _busy = false;

  List<SavedPart> get _parts => _x.parts ?? const [];

  void _close() => Navigator.of(context).pop(_changed);

  /// Its parts set to [parts]: the Smarto as it is now, the sheet closed
  /// when it is gone, and the name offered back when one is left.
  Future<void> _set(List<SavedPartIn> parts, String done) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      final r = await widget.api.setParts(_x.id, parts);
      if (!mounted) return;
      _changed = true;
      widget.onChanged?.call();
      if (r.removed) {
        showTkToast(context, '@${_x.name} had nothing left in it, so it is removed');
        return _close();
      }
      final saved = r.saved;
      if (saved != null) setState(() => _x = saved);
      final back = r.nameBack;
      if (back != null) {
        final part = _parts.where((p) => p.id == back.part).firstOrNull ?? _others.where((o) => o.id == back.part).map(_asPart).firstOrNull;
        final given = await offerNameBack(context, widget.api, smart: _x.id, part: back.part ?? '', name: back.name ?? _x.name, partName: part?.name ?? 'it');
        if (given && mounted) return _close();
        return;
      }
      showTkToast(context, done);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  SavedPart _asPart(SavedObject o) => SavedPart(hint: o.hint, id: o.id, kind: o.kind, label: '', main: false, name: o.name, title: o.title);

  SavedPartIn _in(SavedPart p, {String? label, bool? main}) => SavedPartIn(id: p.id, label: label ?? p.label, main: main ?? p.main);

  /// The Smarto and the owner's saved things as they are now.
  Future<void> _reload() async {
    final got = await widget.api.list();
    if (!mounted) return;
    final x = got.saved.where((x) => x.id == _x.id).firstOrNull;
    setState(() {
      if (x != null) _x = x;
      _others = [for (final o in got.saved) if (o.id != _x.id) o];
    });
  }

  /// A part's own details (a new number, another bank), on the sheet the
  /// Saved page changes it with.
  Future<void> _change(SavedPart p) async {
    try {
      final got = await widget.api.list();
      final x = got.saved.where((x) => x.id == p.id).firstOrNull;
      if (!mounted || x == null) return;
      final r = await showTkOpenSheet<Object>(
        context,
        (_) => x.kind == 'bank_account' ? SavedAccountSheet(api: widget.api, thing: x, checks: got.canCheck) : SavedThingSheet(api: widget.api, kind: x.kind, thing: x),
      );
      if (r == null || r == false || !mounted) return;
      _changed = true;
      widget.onChanged?.call();
      await _reload();
      if (mounted) showTkToast(context, '${p.label} changed');
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  Future<void> _addNew() async {
    final added = await addToSmarto(context, widget.api.auth, owner: widget.api.mine ? 'mine' : 'business', id: _x.id, name: _x.name, title: _x.title, smart: false);
    if (!added || !mounted) return;
    _changed = true;
    widget.onChanged?.call();
    await _reload().catchError((Object _) {});
  }

  Future<void> _part(SavedPart p) async {
    final pick = await showTkActs(
      context,
      title: p.label,
      at: '@${p.name}',
      sub: [if (p.title != _x.title) p.title, if (p.hint.isNotEmpty) p.hint].join(' · '),
      lead: TkSoftRound(savedIcon(p.kind), size: 56),
      rows: [
        if (!p.main) (key: 'main', words: 'Make main', sub: 'Used when no other ${_kindWord(p.kind)} is said', icon: 'b-check-ring', danger: false),
        if (_changes.contains(p.kind)) (key: 'change', words: 'Change the details', sub: '', icon: 'b-note', danger: false),
        (key: 'label', words: 'Rename label', sub: '', icon: 'b-tag', danger: false),
        (key: 'remove', words: 'Remove from @${_x.name}', sub: 'Still saved on its own', icon: 'b-x', danger: true),
      ],
    );
    if (!mounted) return;
    switch (pick) {
      case 'main':
        await _set([for (final q in _parts) _in(q, main: q.id == p.id || (q.main && q.kind != p.kind))], '${p.label} is the main one now');
      case 'change':
        await _change(p);
      case 'label':
        final label = await showTkOpenSheet<String>(context, (_) => _LabelSheet(part: p, smart: _x.name));
        if (label == null || label == p.label || !mounted) return;
        await _set([for (final q in _parts) q.id == p.id ? _in(q, label: label) : _in(q)], 'Called $label now');
      case 'remove':
        await _set([for (final q in _parts) if (q.id != p.id) _in(q)], '@${p.name} is out of @${_x.name}, still saved on its own');
    }
  }

  Future<void> _add() async {
    final held = {for (final p in _parts) p.id};
    final can = [for (final o in _others) if (o.kind != 'smart' && !held.contains(o.id)) o];
    if (can.isEmpty) {
      showTkToast(context, 'Everything you saved is in it already');
      return;
    }
    final o = await pickSavedThing(context, title: 'Add to @${_x.name}', things: can);
    if (o == null || !mounted) return;
    await _set([for (final q in _parts) _in(q), SavedPartIn(id: o.id)], 'Added ${o.title} to @${_x.name}');
  }

  /// Its title, and the @name it is called up by.
  Future<void> _rename() async {
    final x = await showTkOpenSheet<SavedObject>(context, (_) => _SmartoNameSheet(api: widget.api, smarto: _x));
    if (x == null || !mounted) return;
    _changed = true;
    widget.onChanged?.call();
    setState(() => _x = x);
    showTkToast(context, 'It is @${x.name} now');
  }

  Future<void> _ungroup() async {
    final yes = await askSure(
      context,
      title: 'Ungroup @${_x.name}?',
      body: 'Its ${_parts.length} things stay saved under their own names, and @${_x.name} is free again.',
      ok: 'Ungroup',
      danger: true,
      icon: 'split',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    try {
      await widget.api.ungroup(_x.id);
      if (!mounted) return;
      _changed = true;
      widget.onChanged?.call();
      showTkToast(context, '@${_x.name} ungrouped');
      _close();
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    // Its parts by kind, in the order the first of each comes.
    final kinds = <String>{for (final p in _parts) p.kind}.toList();
    final manage = widget.manage && _x.toChange;
    return TkAppLook(
      child: TkSheet(
        title: _x.title,
        at: '@${_x.name}',
        sub: smartoOne,
        lead: TkFace(tkInitials(_x.title), size: 56, name: _x.title),
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
          children: [
            for (final k in kinds)
              TkSection(
                title: savedKinds[k]?.many ?? 'Others',
                count: _parts.where((p) => p.kind == k).length,
                inset: 56,
                children: [
                  for (final p in _parts.where((p) => p.kind == k))
                    TkListRow(
                      key: ValueKey('part ${p.id}'),
                      title: p.label,
                      subStart: '@${p.name}',
                      subStartColor: TkLook.of(context).accent,
                      // Its own title only when it is not the Smarto's.
                      sub: [if (p.title != _x.title) p.title, if (p.hint.isNotEmpty) p.hint.replaceAll(' ••', '\u00a0••')].map((w) => '· $w').join(' '),
                      icon: savedIcon(p.kind),
                      trailing: p.main ? TkEndWords('Main', ink: TkTheme.tokens(context).text) : null,
                      semanticsLabel: '${p.label}${p.main ? ', main' : ''}: ${p.title}, @${p.name}, ${p.hint}',
                      onTap: manage && !_busy ? () => _part(p) : null,
                    ),
                ],
              ),
            if (manage) ...[
              const SizedBox(height: 10),
              const TkOpenLine(),
              TkPanel(
                inset: 56,
                children: [
                  TkListRow(title: 'Add something new', sub: 'An account, phone, email or address', icon: 'b-plus', accent: true, onTap: _busy ? null : _addNew),
                  TkListRow(title: 'Add a part', sub: 'From what you saved already', icon: 'b-bookmark', onTap: _busy ? null : _add),
                  TkListRow(title: 'Change the name', sub: 'And what you call it up by', icon: 'b-note', onTap: _busy ? null : _rename),
                  TkListRow(title: 'Ungroup', sub: 'Its parts stay saved', icon: 'b-x', danger: true, onTap: _busy ? null : _ungroup),
                ],
              ),
            ],
            const SizedBox(height: 8),
            const TkQuiet('Each request takes the part it needs: the main one of its kind unless another is said.'),
          ],
        ),
      ),
    );
  }
}

/// What one of a kind is called in a line: "no other account is said".
String _kindWord(String kind) => switch (kind) {
  'bank_account' => 'account',
  'person' => 'person',
  'place' => 'place',
  'text' => 'text',
  'file' => 'file',
  _ => 'one',
};

/// What a Smarto is called: pops it as it is after.
class _SmartoNameSheet extends StatefulWidget {
  const _SmartoNameSheet({required this.api, required this.smarto});
  final SavedApi api;
  final SavedObject smarto;

  @override
  State<_SmartoNameSheet> createState() => _SmartoNameSheetState();
}

class _SmartoNameSheetState extends State<_SmartoNameSheet> {
  late final _title = TextEditingController(text: widget.smarto.title);
  late final _name = TextEditingController(text: widget.smarto.name);
  bool _busy = false;
  String? _error;

  @override
  void dispose() {
    _title.dispose();
    _name.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final title = _title.text.trim();
    final problem = (title.isEmpty ? 'Give it a title, like Mum or Bola Stores.' : null) ?? savedNameProblem(_name.text);
    if (problem != null) return setState(() => _error = problem);
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.api.change(widget.smarto.id, SavedObjectIn(title: title, name: cleanSavedName(_name.text)));
      if (mounted) Navigator.of(context).pop(r.saved);
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = e is ApiError && e.has('name_taken') ? 'That name is taken: choose another.' : sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    return TkFormSheet(
      title: 'Change the name',
      fit: true,
      crumb: '@${widget.smarto.name}',
      action: _busy ? 'Saving…' : 'Save',
      onAction: _busy ? null : _save,
      wrong: _error,
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Title', hint: 'How it is shown', child: TkTextBox(controller: _title, max: 80)),
            TkKitField(label: 'Name to call it up by', hint: 'What it holds keeps its own names', child: TkTextBox(controller: _name, plain: true, max: 33)),
          ],
        ),
      ],
    );
  }
}

/// A part's label: 1 to 20 letters, digits and spaces.
class _LabelSheet extends StatefulWidget {
  const _LabelSheet({required this.part, required this.smart});
  final SavedPart part;
  final String smart;

  @override
  State<_LabelSheet> createState() => _LabelSheetState();
}

class _LabelSheetState extends State<_LabelSheet> {
  late final _label = TextEditingController(text: widget.part.label);
  String? _error;

  @override
  void dispose() {
    _label.dispose();
    super.dispose();
  }

  void _save() {
    final l = _label.text.trim().replaceAll(RegExp(r'\s+'), ' ');
    if (!RegExp(r'^[\p{L}\p{N} ]{1,20}$', unicode: true).hasMatch(l)) return setState(() => _error = 'A label is 1 to 20 letters, numbers and spaces, like GTB or home.');
    Navigator.of(context).pop(l);
  }

  @override
  Widget build(BuildContext context) {
    return TkFormSheet(
      title: 'Rename label',
      fit: true,
      crumb: '@${widget.smart}',
      action: 'Save',
      onAction: _save,
      wrong: _error,
      children: [
        TkFormGroup(children: [TkKitField(label: 'Label', hint: 'What @${widget.part.name} is called in @${widget.smart}, such as GTB or home', child: TkTextBox(controller: _label, max: 20, title: 25))]),
      ],
    );
  }
}

// --- paying a Smarto (§6.2, §6.3) ---

/// The account a payment took from its Smarto, as its card says it:
/// "@adeyemi · GTB ••6789".
String smartPartWords(PaymentSmart s, String account) => '@${s.name} · ${[s.label, account].where((w) => w.isNotEmpty).join(' ')}';

/// "Which account for @adeyemi?": each account by its label, masked, Main
/// on the main one; [taken] (the one a payment goes to now) ticked, else
/// each with the bank's mark to take one. The part picked, or null.
Future<SavedPart?> pickSmartAccount(BuildContext context, {required String name, required List<SavedPart> parts, String? taken}) async {
  final id = await pickOneOf(
    context,
    title: 'Which account for @$name?',
    choices: [for (final p in parts) (p.id, p.label.isEmpty ? p.title : p.label, p.hint.isEmpty ? '@${p.name}' : p.hint)],
    value: taken,
    faces: true,
    open: true,
    status: {for (final p in parts) if (p.main) p.id: 'Main'},
  );
  return parts.where((p) => p.id == id).firstOrNull;
}

/// The accounts a 409 which_account offers to choose between, or null
/// when it is not one.
List<SavedPart>? whichAccountChoices(Object e) {
  if (e is! ApiError || e.status != 409 || e.body['code'] != 'which_account') return null;
  final c = e.body['choices'];
  if (c is! List || c.isEmpty) return null;
  try {
    return [for (final p in c) SavedPart.fromJson(p as Map<String, dynamic>)];
  } on Object {
    return null;
  }
}

/// A payment prepared again to another account of its Smarto (Change),
/// and its chat card's words as the server wrote them again for it (null
/// when it did not: the card keeps its words).
typedef PartChange = ({Payment payment, String? cardText});

/// Change on a payment taken from a Smarto: its accounts, the one taken
/// ticked; another picked, the payment prepared again to it (a new
/// payment; the first let go and its chat card moved). The new payment
/// with its card's words as the server wrote them again (in the person's
/// own language; null when it did not), or null when nothing changed.
Future<PartChange?> changeSmartPayment(BuildContext context, Auth auth, Payment p) async {
  final smart = p.smart;
  if (smart == null) return null;
  final List<PaymentChoicesResponseChoicesItem> choices;
  try {
    choices = (await auth.api.paymentChoices(id: p.id)).choices;
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return null;
  }
  if (!context.mounted) return null;
  if (choices.length < 2) {
    showTkToast(context, '@${smart.name} has no other account saved');
    return null;
  }
  final taken = choices.where((c) => c.taken).firstOrNull?.part.id;
  final part = await pickSmartAccount(context, name: smart.name, parts: [for (final c in choices) c.part], taken: taken);
  // Picked: changed even when what opened the sheet has gone meanwhile (a
  // chat's card drawn again).
  if (part == null || part.id == taken) return null;
  try {
    final got = await auth.api.changePaymentPart(id: p.id, body: ChangePaymentPartRequest(savedId: part.id));
    if (context.mounted) showTkToast(context, 'Now to ${part.hint.isEmpty ? part.label : part.hint}');
    final words = got.cardText?.trim() ?? '';
    return (payment: got.payment, cardText: words.isEmpty ? null : words);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, sayFailure(e), error: true);
    return null;
  }
}
