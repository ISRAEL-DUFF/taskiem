// Saved accounts (docs/spec/saved-objects.md; build plan S0; the web's
// pages/Saved.tsx): bank accounts a person or a business saves once and
// calls up by @name. A business's are on its Settings › Saved (everyone
// sees them, the number masked; those who manage them add, change and
// remove); a person's own are on You › Settings, private to them. Showing a
// number in full, and changing the account itself, ask for a passkey for
// that one account. A business with no payments account is offered the
// step to connect one, so the bank's name for each is checked: a Taskiem
// wallet here (an email and the director's BVN), or an account it already
// has, on the web's Connections.

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../app/passkey.dart' show passkeys;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show FormProblem;
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSending, TkWordsFoot, showTkOpenSheet;
import '../kit/open_saved.dart' show showTkAbout;
import '../kit/open_settings.dart' show TkEndWords, TkPickRow;
import '../kit/open_stock.dart' show TkTwoFields;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../theme/look.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show pickOneOf, askSure;
import 'my_chat.dart' show sayFailure;
import 'composer.dart' show Pickers;
import 'saved_files.dart';
import 'saved_import.dart' show SavedImportSheet;
import 'saved_kinds.dart';
import 'words.dart' show CardTone;
import 'saved_one.dart';
import 'saved_suggest.dart' show SavedSuggestions, loadSuggestions;
import 'saved_smart.dart';

/// A name as typed, as the server keeps it: no @, lowercase, spaces as "-".
String cleanSavedName(String typed) => typed.trim().toLowerCase().replaceFirst(RegExp('^@'), '').replaceAll(RegExp(r'[\s_]+'), '-');

/// What is wrong with a typed name, or null (lib/saved.ts nameProblem).
String? savedNameProblem(String typed) {
  final n = cleanSavedName(typed);
  if (n.isEmpty) return 'Give it a short name to call it up by, like @mum or @bayo.';
  if (n.length < 2 || n.length > 32) return 'A name is 2 to 32 letters or numbers, like @mum or @bola-stores.';
  if (!RegExp(r'^[a-z0-9][a-z0-9-]*[a-z0-9]$').hasMatch(n) || n.contains('--')) return 'A name uses only letters, numbers and "-" between them, like @bola-stores.';
  return null;
}

/// An account number as typed, without spaces, dots or dashes.
String cleanAccountNumber(String typed) => typed.replaceAll(RegExp(r'[\s.-]'), '');

/// What a form saves, a name already used said as the form says it ([taken]).
Future<T> savedNamed<T>(Future<T> Function() save, {String taken = 'That name is taken: choose another.'}) async {
  try {
    return await save();
  } on ApiError catch (e) {
    if (e.has('name_taken')) throw FormProblem(taken);
    rethrow;
  }
}

/// Whether a saved account's name was checked with the bank, and the words.
({bool checked, String words}) savedCheck(SavedObject x) {
  final name = x.check.accountName;
  if (x.check.state == 'checked' && name is String && name.isNotEmpty) return (checked: true, words: 'Bank’s name: $name');
  // Why it will not be checked until it changes (lib/saved.ts checkLine).
  final problem = x.check.problem;
  if (problem is String && problem.isNotEmpty) return (checked: false, words: problem);
  return (checked: false, words: 'Name not checked yet');
}

/// A saved account's bank as its hint shows it ("GTBank" of "GTBank ••6789").
String savedShortHint(SavedObject x) {
  final i = x.hint.lastIndexOf(' ••');
  return i < 0 ? (x.details.bankName ?? '') : x.hint.substring(0, i);
}

/// The kinds Taskiem knows (saved-objects §4.1; lib/saved.ts), in the
/// order the page lists them: each with what a filter calls them, what one
/// is called, and its icon.
const savedKinds = <String, ({String many, String one, String icon})>{
  'bank_account': (many: 'Accounts', one: 'A bank account', icon: 'b-bank'),
  'person': (many: 'People', one: 'A person', icon: 'b-person'),
  'place': (many: 'Places', one: 'A place', icon: 'b-pin'),
  'text': (many: 'Texts', one: 'A text', icon: 'b-note'),
  'file': (many: 'Files', one: 'A photo or document', icon: 'b-upload'),
  'provider_account': (many: 'Bills', one: 'An account with a provider', icon: 'b-receipt'),
};

/// What a provider an account is with may be (saved.ProviderTypes).
const providerTypes = <(String, String)>[
  ('electricity', 'Electricity'),
  ('tv', 'TV'),
  ('phone', 'Phone'),
  ('internet', 'Internet'),
  ('water', 'Water'),
  ('school', 'School'),
  ('other', 'Another'),
];

/// A kind's own fields (lib/saved.ts KIND_FIELDS): each key, label, hint,
/// what to say when it is needed and missing, and whether it is long text.
const savedFields = <String, List<({String key, String label, String hint, String? need, bool long})>>{
  'person': [
    (key: 'phone', label: 'Phone', hint: '', need: null, long: false),
    (key: 'email', label: 'Email', hint: '', need: null, long: false),
    (key: 'address', label: 'Address', hint: '', need: null, long: false),
    (key: 'birthday', label: 'Birthday', hint: '', need: null, long: false),
  ],
  'place': [
    (key: 'line', label: 'Street and number', hint: '', need: 'Give the place its street and number.', long: false),
    (key: 'area', label: 'Area', hint: 'Such as Yaba', need: null, long: false),
    (key: 'landmark', label: 'Landmark', hint: 'What a rider looks for', need: null, long: false),
    (key: 'phone', label: 'Phone for the rider', hint: '', need: null, long: false),
  ],
  'text': [
    (key: 'body', label: 'The text', hint: 'It goes into your message, to change before sending', need: 'Write the text.', long: true),
  ],
  'provider_account': [
    (key: 'provider', label: 'Provider', hint: 'Such as Ikeja Electric, DSTV or MTN', need: 'Give the provider’s name, like Ikeja Electric or DSTV.', long: false),
    (key: 'number', label: 'Number with them', hint: 'A meter, smartcard, phone or student number', need: 'Give the number you have with them.', long: false),
    (key: 'name_on_it', label: 'Name on the account', hint: '', need: null, long: false),
  ],
};

/// A saved thing's kept field by its key.
String? savedField(SavedObjectDetails d, String key) => switch (key) {
  'phone' => d.phone,
  'email' => d.email,
  'address' => d.address,
  'birthday' => d.birthday,
  'line' => d.line,
  'area' => d.area,
  'landmark' => d.landmark,
  'body' => d.body,
  'type' => d.type,
  'provider' => d.provider,
  'number' => d.number,
  'name_on_it' => d.nameOnIt,
  'note' => d.note,
  _ => null,
};

/// One bank in a list: its code in that list ("" when chosen by name).
typedef SavedBank = ({String code, String name});

/// The banks to choose from, and the list they came from.
typedef SavedBanks = ({List<SavedBank> banks, String from});

/// The bank of a saved account, found again in a list: by its code when it
/// came from this list, else by name ("Bank", "PLC" and case set aside).
SavedBank? savedBankIn(SavedBanks list, SavedObjectDetails d) {
  if ((d.bankCode ?? '').isNotEmpty && d.codeFrom == list.from) {
    for (final b in list.banks) {
      if (b.code == d.bankCode) return b;
    }
  }
  String key(String s) => s.toLowerCase().split(RegExp('[^a-z0-9]+')).where((w) => w.isNotEmpty && !const {'bank', 'plc', 'limited', 'ltd'}.contains(w)).join(' ');
  for (final b in list.banks) {
    if (key(b.name) == key(d.bankName ?? '')) return b;
  }
  return null;
}

/// The person's own saved things, or the business's: the same calls on
/// /v1/me/saved or /v1/saved.
class SavedApi {
  SavedApi(this.auth, this.mine);
  final Auth auth;
  final bool mine;

  TaskiemApi get _a => auth.api;

  Future<({List<SavedObject> saved, int limit, bool canCheck})> list() async {
    if (mine) {
      final r = await _a.listMySaved();
      return (saved: r.saved, limit: r.limit, canCheck: false);
    }
    final r = await _a.listSaved();
    return (saved: r.saved, limit: r.limit, canCheck: r.canCheck ?? false);
  }

  Future<SavedBanks> banks() async {
    if (mine) {
      final r = await _a.listMyBanks();
      return (banks: [for (final b in r.banks) (code: b.code, name: b.name)], from: r.from);
    }
    final r = await _a.listBanks();
    return (banks: [for (final b in r.banks) (code: b.code, name: b.name)], from: r.from);
  }

  Future<SavedObjectResult> add(SavedObjectIn body) => mine ? _a.addMySaved(body: body) : _a.addSaved(body: body);

  Future<SavedObjectResult> change(String id, SavedObjectIn body) => mine ? _a.changeMySaved(id: id, body: body) : _a.changeSaved(id: id, body: body);

  /// Removed; a Smarto it was in that is left with one part gives the
  /// offer of its name back to that part.
  Future<List<SavedNameBack>> remove(String id) async =>
      mine ? ((await _a.removeMySaved(id: id))?.nameBack ?? const []) : ((await _a.removeSaved(id: id))?.nameBack ?? const []);

  /// [body] saved under the name the 409's group_offer gave it, and grouped
  /// with what has [name] (Smartos, saved-smart-objects §5.1).
  /// [makeNew]: nothing has the name, and a Smarto by it is made of this
  /// one thing (409 name_taken when something has it).
  Future<({SavedObject saved, SavedObject added, String? checkProblem})> group(String name, SavedObjectIn body, {bool makeNew = false}) async {
    final fresh = makeNew ? true : null, title = makeNew ? body.title : null;
    if (mine) {
      final r = await _a.groupMySaved(body: GroupMySavedRequest(name: name, saved: body, new_: fresh, title: title));
      return (saved: r.saved, added: r.added, checkProblem: r.checkProblem);
    }
    final r = await _a.groupSaved(body: GroupSavedRequest(name: name, saved: body, new_: fresh, title: title));
    return (saved: r.saved, added: r.added, checkProblem: r.checkProblem);
  }

  /// A Smarto's parts set: the Smarto now, or removed (none left), or one
  /// left to offer the name back to.
  Future<({SavedObject? saved, bool removed, SavedNameBack? nameBack})> setParts(String id, List<SavedPartIn> parts) async {
    if (mine) {
      final r = await _a.setPartsMySaved(id: id, body: SetPartsMySavedRequest(parts: parts));
      return (saved: r.saved, removed: r.removed ?? false, nameBack: r.nameBack);
    }
    final r = await _a.setPartsSaved(id: id, body: SetPartsSavedRequest(parts: parts));
    return (saved: r.saved, removed: r.removed ?? false, nameBack: r.nameBack);
  }

  /// A Smarto gone, its parts kept; [nameTo], one of them, takes its name.
  Future<void> ungroup(String id, {String? nameTo}) =>
      mine ? _a.ungroupMySaved(id: id, body: UngroupMySavedRequest(nameTo: nameTo)) : _a.ungroupSaved(id: id, body: UngroupSavedRequest(nameTo: nameTo));

  /// A passkey's confirmation of [operation] (saved.change, saved.reveal)
  /// on one account.
  Future<PasskeyCredential> proof(String operation, String id) async {
    final pk = mine
        ? (await _a.mySavedStepUpOptions(body: MySavedStepUpOptionsRequest(operation: operation, target: id))).publicKey
        : (await _a.savedStepUpOptions(body: SavedStepUpOptionsRequest(operation: operation, target: id))).publicKey;
    return PasskeyCredential.fromJson(await passkeys.get(pk));
  }

  /// An account's number, or a made-up kind's sensitive values, in full
  /// (a passkey first).
  Future<({String number, Map<String, String> values})> reveal(String id) async {
    final p = await proof('saved.reveal', id);
    final (number, values) = mine
        ? await _a.revealMySaved(id: id, body: RevealMySavedRequest(passkey: p)).then((r) => (r.accountNumber, r.values))
        : await _a.revealSaved(id: id, body: RevealSavedRequest(passkey: p)).then((r) => (r.accountNumber, r.values));
    return (number: number ?? '', values: {for (final e in (values ?? const {}).entries) e.key: '${e.value}'});
  }

  // Kinds the owner makes (saved objects S1, part 5).
  Future<SavedKindList> kinds() => mine ? _a.listMySavedKinds() : _a.listSavedKinds();

  Future<SavedKind> addKind(SavedKindIn body) async => (mine ? await _a.addMySavedKind(body: body) : await _a.addSavedKind(body: body)).kind;

  /// A kind changed; when the change shows what was kept hidden, the
  /// server asks for a passkey first (saved.kind) and it is given.
  Future<SavedKind> changeKind(String id, SavedKindIn body) => withPasskey((p) async {
    final b = p == null ? body : SavedKindIn(name: body.name, fields: body.fields, passkey: p);
    return (mine ? await _a.changeMySavedKind(id: id, body: b) : await _a.changeSavedKind(id: id, body: b)).kind;
  });

  /// [call], and when the server asks for a passkey first (403 step_up:
  /// an account changed, a kind's hidden values shown), the passkey it
  /// names asked for and [call] again with it.
  Future<T> withPasskey<T>(Future<T> Function(PasskeyCredential? passkey) call) async {
    try {
      return await call(null);
    } on ApiError catch (e) {
      if (e.status != 403 || e.body['step_up'] != 'passkey') rethrow;
      return call(await proof('${e.body['operation']}', '${e.body['target']}'));
    }
  }

  Future<void> removeKind(String id) => mine ? _a.removeMySavedKind(id: id) : _a.removeSavedKind(id: id);
}

/// You › Settings › Saved accounts (mine), or a business's Settings ›
/// Saved.
class SavedAccountsPage extends StatefulWidget {
  const SavedAccountsPage({super.key, required this.auth, required this.mine, this.pickers = const Pickers()});
  final Auth auth;
  final bool mine;

  /// Where a photo or document to save comes from.
  final Pickers pickers;

  @override
  State<SavedAccountsPage> createState() => _SavedAccountsPageState();
}

class _SavedAccountsPageState extends State<SavedAccountsPage> {
  late final _api = SavedApi(widget.auth, widget.mine);
  List<SavedObject>? _list;
  int _limit = 0;
  SavedProviderResponse? _provider;
  String? _error;
  final _q = TextEditingController();
  bool _checked = false;
  // A filter: '' (all), a kind Taskiem knows, or one of the owner's (k:<id>).
  String _kind = '';
  // Kinds the owner made (saved objects S1, part 5).
  SavedKindList? _kinds;
  // Things that look like one person's, offered for grouping (Smartos
  // phase 4): read with the list.
  List<SavedSuggestion> _offers = const [];

  SavedKind? _kindOf(SavedObject x) => _kinds?.kinds.where((k) => k.id == x.kindId).firstOrNull;

  bool get _manage => widget.mine || widget.auth.can('saved.manage');

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
    unawaited(_load());
  }

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final l = await _api.list();
      var p = _provider;
      if (!widget.mine) {
        try {
          p = await widget.auth.api.savedProvider();
        } on Object {
          // Who checks the names, missing: the saved things are still shown.
        }
      }
      SavedKindList? kinds;
      try {
        kinds = await _api.kinds();
      } on Object {
        // The kinds the owner made, missing: those Taskiem knows still work.
      }
      if (!mounted) return;
      setState(() => (_list = l.saved, _limit = l.limit, _provider = p, _kinds = kinds, _error = null));
      // Nothing left to look among: the box goes, and what was typed with it.
      if (l.saved.isEmpty) _q.clear();
      // The offers, read with the list: shown only when there are some.
      if (_manage && l.saved.length > 1) {
        final offers = await loadSuggestions(widget.auth, widget.mine);
        if (mounted) setState(() => _offers = offers);
      } else if (_offers.isNotEmpty) {
        setState(() => _offers = const []);
      }
      // Accounts saved before a payments account was connected are checked
      // as soon as one is.
      if (l.canCheck && !_checked) {
        _checked = true;
        final CheckAllSavedResponse r;
        try {
          r = await widget.auth.api.checkAllSaved();
        } on Object {
          // The list came: only the names are not checked yet, asked again
          // when the page is next opened.
          return;
        }
        if (!mounted) return;
        if (r.checked > 0) showTkToast(context, r.checked == 1 ? 'An account’s name was checked with the bank' : '${r.checked} accounts’ names were checked with the bank');
        await _load();
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  /// Save something: which kind first; [name] is the name looked for and
  /// not found.
  Future<void> _add([String name = '']) async {
    final made = _kinds?.kinds ?? const <SavedKind>[];
    final k = await pickSavedKind(context, made, name: name);
    if (k == null || !mounted) return;
    if (k.startsWith('k:')) {
      final m = made.where((m) => 'k:${m.id}' == k).firstOrNull;
      if (m != null) await _editCustom(m, null, name);
      return;
    }
    if (k == 'file') return _editFile(null, name);
    await (k == 'bank_account' ? _edit(null, name) : _editThing(k, null, name));
  }

  /// Import from a file: the business's things from a CSV.
  Future<void> _import() async {
    // Read again however it is closed: Done, or the cross after saving.
    await showTkOpenSheet<bool>(context, (_) => SavedImportSheet(auth: widget.auth));
    if (mounted) await _load();
  }

  /// Save a photo or document, or change one.
  Future<void> _editFile([SavedObject? x, String name = '']) async {
    final saved = await showTkOpenSheet<bool>(context, (_) => SavedFileSheet(api: _api, auth: widget.auth, thing: x, startName: name, pickers: widget.pickers));
    if (saved == true && mounted) await _load();
  }

  Future<void> _editCustom(SavedKind kind, [SavedObject? x, String name = '']) async {
    final saved = await showTkOpenSheet<bool>(context, (_) => SavedCustomSheet(api: _api, kind: kind, thing: x, startName: name));
    if (saved == true && mounted) await _load();
  }

  /// Make a kind, or change one.
  Future<void> _editKind([SavedKind? kind]) async {
    final made = _kinds?.kinds ?? const <SavedKind>[];
    final starters = [for (final st in _kinds?.starters ?? const <SavedKindListStartersItem>[]) if (!made.any((k) => k.name.toLowerCase() == st.name.toLowerCase())) st];
    final k = await showTkOpenSheet<SavedKind>(context, (_) => SavedKindSheet(api: _api, kind: kind, starters: starters));
    if (k == null || !mounted) return;
    showTkToast(context, kind == null ? '${k.name} made' : 'Kind changed');
    await _load();
  }

  Future<void> _kindRow(SavedKind k) async {
    final pick = await showTkOpenSheet<String>(context, (_) => SavedKindOneSheet(kind: k));
    if (!mounted) return;
    switch (pick) {
      case 'change':
        await _editKind(k);
      case 'remove':
        final yes = await askSure(context, title: 'Remove the kind ${k.name}?', body: 'It is only removed once nothing saved is of it.', ok: 'Remove kind', danger: true, icon: 'b-trash', cancel: 'Keep it');
        if (!yes || !mounted) return;
        try {
          await _api.removeKind(k.id);
          if (!mounted) return;
          showTkToast(context, '${k.name} removed');
          await _load();
        } on Object catch (e) {
          if (mounted) showTkToast(context, sayFailure(e), error: true);
        }
    }
  }

  Future<void> _editThing(String kind, [SavedObject? x, String name = '']) async {
    final saved = await showTkOpenSheet<bool>(context, (_) => SavedThingSheet(api: _api, kind: kind, thing: x, startName: name));
    if (saved == true && mounted) await _load();
  }

  Future<void> _edit([SavedObject? x, String name = '']) async {
    final p = _provider;
    final problem = await showTkOpenSheet<String>(
      context,
      (_) => SavedAccountSheet(api: _api, thing: x, startName: name, checks: !widget.mine && p?.connected != null, unconnected: !widget.mine && p != null && p.connected == null),
    );
    if (problem == null || !mounted) return;
    if (problem.isNotEmpty) showTkToast(context, problem);
    await _load();
  }

  /// A Smarto's sheet: its parts, and changing them.
  Future<void> _smart(SavedObject x) async {
    // Read again however it is closed: a part may be changed and the sheet
    // put away with its cross.
    var changed = false;
    await showTkOpenSheet<bool>(context, (_) => SmartoSheet(api: _api, smarto: x, others: _list ?? const [], manage: _manage, onChanged: () => changed = true));
    if (changed && mounted) await _load();
  }

  Future<void> _row(SavedObject x) async {
    if (x.kind == 'smart') return _smart(x);
    final made = _kindOf(x);
    final pick = await showTkOpenSheet<String>(context, (_) => SavedOneSheet(api: _api, thing: x, kind: made));
    if (!mounted) return;
    switch (pick) {
      case 'change':
        await switch (x.kind) {
          'file' => _editFile(x),
          'custom' => made == null ? Future.sync(() => showTkToast(context, 'Its kind did not load: try again', error: true)) : _editCustom(made, x),
          'bank_account' => _edit(x),
          _ => _editThing(x.kind, x),
        };
      case 'remove':
        await _remove(x);
    }
  }

  Future<void> _openFile(SavedObject x) async {
    final f = savedFileOfThing(x);
    if (f != null) await openSavedFile(context, widget.auth, widget.mine, x.id, f);
  }

  Future<void> _remove(SavedObject x) async {
    final yes = await askSure(context, title: 'Remove @${x.name}?', body: 'Its name is free to use again.', ok: 'Remove', danger: true, icon: 'b-trash', cancel: 'Keep it');
    if (!yes || !mounted) return;
    try {
      final back = await _api.remove(x.id);
      if (!mounted) return;
      showTkToast(context, '@${x.name} removed');
      // A Smarto it was in has one part left: that part offered its name.
      for (final b in back) {
        final part = _list?.where((o) => o.id == b.part).firstOrNull;
        if (!mounted || b.smart == null || b.part == null || part == null) break;
        await offerNameBack(context, _api, smart: b.smart!, part: b.part!, name: b.name ?? '', partName: part.name);
      }
      if (mounted) await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    }
  }

  void _openWeb(String path) {
    final u = Uri.parse('${widget.auth.transport.base}$path');
    unawaited(openOrSay(context, () => openInBrowser(u), 'That page could not be opened.'));
  }

  Future<void> _openWallet() async {
    final opened = await showTkOpenSheet<bool>(context, (_) => OpenWalletSheet(auth: widget.auth));
    if (opened == true && mounted) {
      showTkToast(context, 'Your Taskiem wallet is open');
      await _load();
    }
  }

  /// What the page means, each part said once (its ⋯).
  void _about() {
    final p = _provider?.connected;
    unawaited(
      showTkAbout(
        context,
        title: 'About Saved',
        lines: [
          if (p != null) (icon: 'b-bank', words: 'Names are checked with the bank through ${p.wallet ? 'your Taskiem wallet' : p.name}.'),
          if (widget.mine)
            (icon: 'b-lock', words: 'Only you see these. No business you work in sees this list.')
          else
            (icon: 'b-people', words: 'Everyone in the business sees them, account numbers masked.'),
          if (!_manage) (icon: 'b-person', words: 'The business’s owners and admins add and change them.'),
          if (_manage) (icon: 'b-key', words: 'Changing a bank account, or seeing its number in full, asks for your passkey.'),
        ],
      ),
    );
  }

  Widget _thingRow(SavedObject x) {
    if (x.kind == 'smart') {
      return SavedRow(
        key: ValueKey('saved ${x.id}'),
        kind: x.kind,
        title: x.title,
        name: x.name,
        // The labels of its parts.
        hint: x.hint.replaceAll(' · ', ', '),
        goes: true,
        semanticsLabel: '${x.title}, @${x.name}, a $smartoOne: ${x.hint}',
        onTap: () => _smart(x),
      );
    }
    final bank = x.kind == 'bank_account';
    final c = savedCheck(x);
    // A file opens for whoever sees it, staff too.
    final opens = !x.toChange && x.kind == 'file';
    return SavedRow(
      key: ValueKey('saved ${x.id}'),
      kind: x.kind,
      title: x.title,
      name: x.name,
      hint: x.hint,
      provider: x.details.type,
      fileType: x.details.fileType,
      // A state in words, amber only when there is something to do.
      state: bank ? (c.checked ? 'Checked' : 'Not checked') : '',
      stateTone: c.checked ? CardTone.plain : CardTone.warn,
      end: opens ? TkEndWords('Open', ink: TkLook.of(context).accent) : null,
      semanticsLabel: bank ? '${x.title}, @${x.name}, ${x.hint}. ${c.words}' : '${opens ? 'Open ' : ''}${x.title}, @${x.name}, ${x.hint}',
      onTap: x.toChange ? () => _row(x) : (opens ? () => _openFile(x) : null),
    );
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final every = _list;
    final made = _kinds?.kinds ?? const <SavedKind>[];
    final held = [
      for (final k in savedKinds.keys) if (every?.any((x) => x.kind == k) ?? false) k,
      if (every?.any((x) => x.kind == 'smart') ?? false) 'smart',
      for (final k in made) if (every?.any((x) => x.kindId == k.id) ?? false) 'k:${k.id}',
    ];
    String heldName(String k) => k == 'smart' ? smartoMany : (k.startsWith('k:') ? made.firstWhere((m) => 'k:${m.id}' == k).name : savedKinds[k]!.many);
    final kind = held.contains(_kind) ? _kind : '';
    // Found by the name called up by, the title or what it holds.
    final q = _q.text.trim().toLowerCase();
    final list = every == null ? const <SavedObject>[] : [for (final x in every) if ((kind.isEmpty || (kind.startsWith('k:') ? 'k:${x.kindId}' == kind : x.kind == kind)) && savedFound(x, q)) x];
    final p = _provider;
    final full = every != null && every.length >= _limit;
    final some = every != null && every.isNotEmpty;
    final connect = q.isEmpty && p != null && p.connected == null && p.owner;
    final add = _manage && every != null && !full;
    final finds = cleanSavedName(q);
    // Not in the kind chosen, but saved: said so, never offered again.
    final elsewhere = kind.isNotEmpty && q.isNotEmpty && list.isEmpty && (every?.any((x) => savedFound(x, q)) ?? false);
    final cta = TkCta(label: 'Save something', icon: widget.mine ? 'b-plus' : null, onTap: () => unawaited(_add()));
    return TkPageScreen(
      title: 'Saved',
      backLabel: 'Back to Settings',
      menu: [('About this page', _about)],
      onRefresh: _load,
      under: !some
          ? null
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                TkSearchBox(controller: _q, hint: 'Find by name', label: 'Find a saved thing by name', margin: const EdgeInsets.fromLTRB(20, 4, 20, 4)),
                if (held.length > 1) TkChips<String>(label: 'Kinds', chips: [('', 'All'), for (final k in held) (k, heldName(k))], on: kind, onPick: (k) => setState(() => _kind = k)),
              ],
            ),
      foot: !add ? null : (widget.mine ? cta : TkWordsFoot(label: 'Import a file', onTap: () => unawaited(_import()), cta: cta)),
      children: [
        if (_error != null)
          TkCallout(
            leading: TkSquare('b-warn', color: look.red),
            title: 'Your saved things did not load',
            sub: _error,
            color: look.red,
            button: 'Try again',
            onPressed: () => unawaited(_load()),
          ),
        if (connect)
          TkSection(
            title: 'Check names with the bank',
            lead: const TkQuiet('Connect a payments account, and the bank’s name for each account you save is checked.'),
            inset: 56,
            children: [
              if ((p.wallet?.available ?? false) && (p.wallet?.plan ?? false)) TkListRow(title: 'Open a Taskiem wallet', sub: 'Your email and the director’s BVN', icon: 'b-bank', trailing: const TkGoes(), onTap: _openWallet),
              TkListRow(
                title: 'I already have an account',
                sub: [for (final x in p.providers ?? const <SavedProviderResponseProvidersItem>[]) x.name].join(', '),
                icon: 'b-tools',
                trailing: const TkGoes(),
                onTap: () => _openWeb('/connections'),
              ),
            ],
          ),
        if (every == null && _error == null) const TkLoading(label: 'Loading your saved things…'),
        // Things that look like one person's, offered for grouping (Smartos phase 4).
        if (_manage && q.isEmpty && kind.isEmpty && _offers.isNotEmpty)
          SavedSuggestions(
            auth: widget.auth,
            mine: widget.mine,
            suggestions: _offers,
            onChanged: (l) => setState(() => _offers = l),
            onGrouped: () => unawaited(_load()),
          ),
        if (every != null && every.isEmpty)
          const TkEmpty(mark: 'b-bookmark', ring: true, title: 'Nothing saved yet', line: 'Save an account, a person, a place or a text once, and call it up by its name, like @bayo.', at: '@bayo'),
        if (list.isNotEmpty)
          TkSection(
            title: q.isNotEmpty ? null : (kind.isNotEmpty ? heldName(kind) : (connect ? 'Everything' : null)),
            count: q.isEmpty && kind.isNotEmpty ? list.length : null,
            children: [for (final x in list) _thingRow(x)],
          ),
        if (some && list.isEmpty && q.isNotEmpty)
          TkEmpty(
            title: elsewhere ? 'Nothing called “${_q.text.trim()}” in ${heldName(kind)}' : 'Nothing called “${_q.text.trim()}”',
            action: elsewhere
                ? TkInWords(label: 'Look in everything', onTap: () => setState(() => _kind = ''))
                : !add ? null : TkInWords(label: savedNameProblem(finds) == null ? 'Save @$finds' : 'Save something', onTap: () => unawaited(_add(savedNameProblem(finds) == null ? finds : ''))),
          ),
        // Kinds the owner made (saved objects S1, part 5).
        if (q.isEmpty && _kinds != null && (made.isNotEmpty || _manage))
          TkSection(
            title: widget.mine ? 'Your own kinds' : 'The business’s own kinds',
            inset: 56,
            children: [
              for (final k in made)
                TkListRow(key: ValueKey('kind ${k.id}'), title: k.name, sub: savedKindLine(k), icon: 'b-box', trailing: _manage ? const TkGoes() : null, onTap: _manage ? () => _kindRow(k) : null),
              if (_manage && made.length < (_kinds?.limit ?? 40)) TkListRow(title: 'Make a kind', sub: 'A car, a generator, a tenant', icon: 'b-plus', accent: true, onTap: _editKind),
            ],
          ),
        if (!_manage && every != null) const TkQuiet('The business’s owners and admins add and change them.'),
        // Full: said on the page, as it stops a new one being saved.
        if (_manage && full) TkQuiet('You have $_limit saved, the most there can be. Remove one to save another.'),
      ],
    );
  }
}

/// Save an account, or change one (its title, name, note, or the account
/// itself, which asks for a passkey). With a payments account, the bank's
/// name for it shows before it is saved. Pops "" when saved, or the reason
/// its name could not be checked just now.
class SavedAccountSheet extends StatefulWidget {
  const SavedAccountSheet({super.key, required this.api, this.thing, required this.checks, this.unconnected = false, this.start, this.startName = ''});

  /// The name it starts with (one looked for and not found).
  final String startName;
  final SavedApi api;
  final SavedObject? thing;

  /// A card shared in a chat, saved as one's own (Save this): the sheet
  /// starts with its name, title, bank and number.
  final SavedCard? start;
  final bool checks;

  /// The business has no payments account yet: its names are not checked.
  final bool unconnected;

  @override
  State<SavedAccountSheet> createState() => _SavedAccountSheetState();
}

class _SavedAccountSheetState extends State<SavedAccountSheet> with TkSending {
  late final SavedObject? _x = widget.thing;
  late final SavedObjectDetails? _from = widget.start == null ? null : SavedObjectDetails.fromJson(widget.start!.details);
  late final _name = SavedNameBox(_x?.name ?? widget.start?.name ?? widget.startName)..addListener(_touched);
  late final _title = TextEditingController(text: _x?.title ?? widget.start?.title ?? '');
  late final _number = TextEditingController(text: _from?.accountNumber ?? '');
  late final _note = TextEditingController(text: _x?.details.note ?? '');
  SavedBanks? _banks;
  SavedBank? _bank;
  SavedBank? _wasBank;
  String? _bankName;
  String _asked = '';

  /// Why the banks did not load: said until they do (a press on Bank asks
  /// again), whatever is typed meanwhile.
  String? _bankError;

  @override
  void initState() {
    super.initState();
    _number.addListener(_numberChanged);
    unawaited(_loadBanks());
  }

  @override
  void dispose() {
    for (final c in [_name, _title, _number, _note]) {
      c.dispose();
    }
    super.dispose();
  }

  /// Put right as they type: what was wrong is no longer said.
  void _touched() {
    if (error != null) setState(() => error = null);
  }

  Future<void> _loadBanks() async {
    if (_bankError != null) setState(() => _bankError = null);
    try {
      final b = await widget.api.banks();
      if (!mounted) return;
      final x = _x;
      setState(() {
        _banks = b;
        if (x != null) _bank = _wasBank = savedBankIn(b, x.details);
        if (x == null && _from != null) _bank = savedBankIn(b, _from);
      });
      unawaited(_askName());
    } on Object catch (e) {
      if (mounted) setState(() => _bankError = sayFailure(e));
    }
  }

  bool get _accountChanges => _x == null || cleanAccountNumber(_number.text).isNotEmpty || (_bank != null && _bank != _wasBank);

  SavedObjectIn _bankFields({String? number}) {
    final b = _bank;
    return SavedObjectIn(
      bankName: b?.name,
      bankCode: b == null || b.code.isEmpty ? null : b.code,
      codeFrom: b == null || b.code.isEmpty ? null : _banks?.from,
      accountNumber: number,
    );
  }

  void _numberChanged() {
    setState(() {});
    _askName();
  }

  /// The bank's name, asked once a bank and 10 digits are there.
  Future<void> _askName() async {
    final n = cleanAccountNumber(_number.text);
    final b = _bank;
    if (!widget.checks || b == null || !RegExp(r'^\d{10}$').hasMatch(n)) {
      if (_bankName != null) setState(() => _bankName = null);
      return;
    }
    final key = '${b.code}/${b.name}/$n';
    if (key == _asked) return;
    _asked = key;
    try {
      final r = await widget.api.auth.api.nameCheck(body: _bankFields(number: n));
      if (mounted && _asked == key) setState(() => _bankName = r.accountName);
    } on ApiError catch (e) {
      if (mounted && _asked == key) setState(() => _bankName = e.status == 400 ? '' : null);
    } on Object {
      if (mounted && _asked == key) setState(() => _bankName = null);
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
      // A payments account lists many banks.
      searchHint: list.banks.length > 8 ? 'Find the bank: guaranty, kuda…' : null,
    );
    if (v == null || !mounted) return;
    setState(() => _bank = list.banks.firstWhere((b) => '${b.code}|${b.name}' == v));
    unawaited(_askName());
  }

  Future<void> _save() async {
    final x = _x;
    final number = cleanAccountNumber(_number.text);
    final problem =
        savedNameProblem(_name.text) ??
        (_title.text.trim().isEmpty ? 'Give it a title, like Mum or Bola Stores.' : null) ??
        (x == null && _bank == null ? 'Choose the bank.' : null) ??
        ((x == null || number.isNotEmpty) && !RegExp(r'^\d{10}$').hasMatch(number) ? 'An account number is 10 digits.' : null);
    if (problem != null) return setState(() => error = problem);
    await sending(
      () => savedNamed(() async {
        // One name taken offers a group over this sheet; a change asks no such thing.
        final add = x == null ? (SavedObjectIn b) => saveOrGroup(context, widget.api, b) : (SavedObjectIn b) => widget.api.change(x.id, b);
        final account = _accountChanges ? _bankFields(number: number.isEmpty ? null : number) : const SavedObjectIn();
        final body = SavedObjectIn(
          name: cleanSavedName(_name.text),
          title: _title.text.trim(),
          note: _note.text.trim(),
          kind: x == null ? 'bank_account' : null,
          bankName: account.bankName,
          bankCode: account.bankCode,
          codeFrom: account.codeFrom,
          accountNumber: account.accountNumber,
          passkey: x != null && _accountChanges ? await widget.api.proof('saved.change', x.id) : null,
        );
        final r = await add(body);
        return r.checkProblem ?? '';
      }),
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final x = _x;
    final b = _bank;
    return TkFormSheet(
      title: x == null ? 'Save an account' : 'Change @${x.name}',
      crumb: 'Saved',
      fit: true,
      action: busy ? 'Saving…' : (x == null ? 'Save account' : 'Save changes'),
      onAction: busy ? null : _save,
      wrong: error ?? _bankError,
      children: [
        TkFormGroup(
          children: [
            savedNameField(_name),
            savedTitleField(_title),
            TkKitField(label: 'Bank', field: false, child: TkPickBox(label: 'Bank', shown: _banks == null ? (_bankError == null ? 'Loading the banks…' : 'Load the banks again') : (b?.name ?? 'Choose the bank'), empty: b == null, onTap: _pickBank)),
            TkKitField(
              label: 'Account number',
              hint: x == null ? null : 'Leave it empty to keep ${x.details.accountNumber ?? 'the number'}',
              child: TkTextBox(controller: _number, digits: 10, hint: '10 digits'),
            ),
            if (_bankName != null) SavedBankSays(_bankName!),
            savedNoteField(_note),
          ],
        ),
        if (x != null && _accountChanges) TkCallout(leading: TkSquare('b-key', color: look.violet), title: 'Changing the account asks for your passkey', color: look.violet),
        if (widget.unconnected)
          TkCallout(
            leading: TkSquare('b-bank', color: look.orange),
            title: 'The bank’s name is not checked yet',
            sub: 'Not until your business connects a payments account, on Saved. It is saved as “Name not checked yet”.',
            color: look.orange,
            subLines: 3,
          ),
      ],
    );
  }
}

/// Open a Taskiem wallet (POST /v1/settings/receive-money): the business's
/// email and the director's BVN, sent once to the partner bank; Taskiem
/// does not keep the BVN. A business says whose money it will hold, as on the
/// web: chosen once. Pops true when it is open.
class OpenWalletSheet extends StatefulWidget {
  const OpenWalletSheet({super.key, required this.auth, this.why = const {}});
  final Auth auth;

  /// On You (`auth.you`, personal-money.md §6): the person's own wallet, with
  /// their email and BVN, and why each is asked (GET /v1/me/wallet's `why`).
  final Map<String, dynamic> why;

  @override
  State<OpenWalletSheet> createState() => _OpenWalletSheetState();
}

/// Whose money a business's wallet holds, in the web's words
/// (web/src/lib/receiveMoney.ts OWNER_TYPES).
const _walletOwners = [
  ('client_end_business', 'Only my own money', 'Kept with the partner bank’s other money and counted as yours. The usual choice for a shop or a trader.'),
  ('client_end_user_business', 'Other people’s money too, such as school fees', 'Kept in an account of your own at the partner bank. The money itself reaches your account within minutes.'),
];

class _OpenWalletSheetState extends State<OpenWalletSheet> with TkSending {
  final _email = TextEditingController();
  final _bvn = TextEditingController();

  /// Whose money it will hold (`owner_type`): the server's usual choice for
  /// this business until another is ticked; '' until it has answered.
  String _owner = '';

  @override
  void initState() {
    super.initState();
    if (!widget.auth.isYou) unawaited(_usual());
  }

  Future<void> _usual() async {
    try {
      final r = await widget.auth.transport.send('GET', '/v1/settings/receive-money');
      final usual = r is Map ? r['default_owner_type'] : null;
      if (mounted && _owner.isEmpty && usual is String) setState(() => _owner = usual);
    } on Object {
      // Not read: nothing is ticked, and the person chooses.
    }
  }

  @override
  void dispose() {
    _email.dispose();
    _bvn.dispose();
    super.dispose();
  }

  Future<void> _open() async {
    final email = _email.text.trim();
    final bvn = _bvn.text.replaceAll(RegExp(r'\D'), '');
    final you = widget.auth.isYou;
    if (!email.contains('@') || bvn.length != 11) return setState(() => error = you ? 'Give your email and your 11-digit BVN.' : 'Give your business email and the director’s 11-digit BVN.');
    if (!you && _owner.isEmpty) return setState(() => error = 'Say whose money it will hold.');
    await sending(() async {
      if (you) {
        await widget.auth.api.openYouWallet(body: OpenYouWalletRequest(email: email, bvn: bvn));
      } else {
        await widget.auth.transport.send('POST', '/v1/settings/receive-money', body: {'owner_type': _owner, 'business_email': email, 'bvn': bvn});
      }
      return true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final you = widget.auth.isYou;
    String? why(String k) => widget.why[k] is String ? widget.why[k] as String : null;
    return TkFormSheet(
      title: you ? 'Open your wallet' : 'Open a Taskiem wallet',
      crumb: you ? 'Wallet' : 'Saved',
      action: busy ? 'Opening…' : 'Open my wallet',
      onAction: busy ? null : _open,
      children: [
        if (!you)
          TkCallout(
            leading: TkSquare('b-bank', color: look.lime),
            title: 'An account number of your own',
            sub: 'Customers pay into it, and the bank’s name for each account you save is checked through it.',
            color: look.lime,
            subLines: 3,
          ),
        if (!you)
          TkSection(
            title: 'Whose money will it hold?',
            inset: 4,
            children: [
              for (final (value, title, sub) in _walletOwners)
                TkPickRow(
                  title: title,
                  sub: sub,
                  on: _owner == value,
                  ring: true,
                  onTap: busy ? null : () => setState(() => (_owner = value, error = null)),
                ),
              const Padding(padding: EdgeInsets.only(top: 12), child: TkQuiet('You choose this once. To change it later, ask Taskiem’s support.')),
            ],
          ),
        TkFormGroup(
          children: you
              ? [
                  TkKitField(label: 'Your email', hint: why('email'), child: TkTextBox(key: const ValueKey('wallet-email'), controller: _email, plain: true)),
                  TkKitField(label: 'Your BVN', hint: why('bvn') ?? '11 digits, sent once to the bank. Taskiem does not keep it.', child: TkTextBox(key: const ValueKey('wallet-bvn'), controller: _bvn, digits: 11)),
                ]
              : [
                  TkKitField(label: 'Your business email', child: TkTextBox(controller: _email, plain: true)),
                  TkKitField(
                    label: 'The director’s BVN',
                    hint: '11 digits, sent once to the partner bank to open the account. Taskiem does not keep it.',
                    child: TkTextBox(controller: _bvn, digits: 11),
                  ),
                ],
        ),
        if (error != null) TkCallout(leading: TkSquare('b-warn', color: look.red), title: error!, color: look.red),
      ],
    );
  }
}

/// Save a person, a place, a text or an account with a provider, or change
/// one: its name, title, note and the kind's own fields (savedFields). No
/// passkey: none of these moves money. Pops true when saved.
class SavedThingSheet extends StatefulWidget {
  const SavedThingSheet({super.key, required this.api, required this.kind, this.thing, this.start, this.startName = ''});

  /// The name it starts with (one looked for and not found).
  final String startName;
  final SavedApi api;
  final String kind;
  final SavedObject? thing;

  /// A card shared in a chat, saved as one's own (Save this): the sheet
  /// starts with its name, title and fields.
  final SavedCard? start;

  @override
  State<SavedThingSheet> createState() => _SavedThingSheetState();
}

class _SavedThingSheetState extends State<SavedThingSheet> with TkSending {
  late final SavedObject? _x = widget.thing;
  late final SavedObjectDetails? _from = widget.start == null ? null : SavedObjectDetails.fromJson(widget.start!.details);
  late final _name = SavedNameBox(_x?.name ?? widget.start?.name ?? widget.startName);
  late final _title = TextEditingController(text: _x?.title ?? widget.start?.title ?? '');
  late final _note = TextEditingController(text: _x?.details.note ?? '');
  late final _fields = {
    for (final f in savedFields[widget.kind]!)
      f.key: TextEditingController(text: _x != null ? (savedField(_x.details, f.key) ?? '') : (_from == null ? '' : (savedField(_from, f.key) ?? ''))),
  };
  late String _type = _x?.details.type ?? _from?.type ?? '';

  @override
  void initState() {
    super.initState();
    for (final c in [_name, _title, ..._fields.values]) {
      c.addListener(_touched);
    }
    // A long text's count, as it is typed.
    _fields['body']?.addListener(() => setState(() {}));
  }

  /// Put right as they type: what was wrong is no longer said.
  void _touched() {
    if (error != null) setState(() => error = null);
  }

  @override
  void dispose() {
    for (final c in [_name, _title, _note, ..._fields.values]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _pickBirthday() async {
    final was = DateTime.tryParse(_fields['birthday']!.text.trim());
    final now = DateTime.now();
    final d = await showDatePicker(context: context, initialDate: was == null || was.isAfter(now) || was.year < 1900 ? DateTime(now.year - 30) : was, firstDate: DateTime(1900), lastDate: now);
    if (d == null || !mounted) return;
    setState(() => _fields['birthday']!.text = '${d.year}-${'${d.month}'.padLeft(2, '0')}-${'${d.day}'.padLeft(2, '0')}');
  }

  Future<void> _save() async {
    final x = _x;
    String? problem = savedNameProblem(_name.text) ?? (_title.text.trim().isEmpty ? 'Give it a title.' : null);
    for (final f in savedFields[widget.kind]!) {
      if (problem == null && f.need != null && _fields[f.key]!.text.trim().isEmpty) problem = f.need;
    }
    if (problem == null && widget.kind == 'provider_account' && _type.isEmpty) problem = 'Choose what the provider is.';
    if (problem != null) return setState(() => error = problem);
    // Each field: its words, or (changing one) null to remove it.
    final details = <String, dynamic>{};
    void put(String key, String v) {
      final w = key == 'body' ? v : v.trim();
      if (w.trim().isNotEmpty) {
        details[key] = w;
      } else if (x != null) {
        details[key] = null;
      }
    }
    for (final e in _fields.entries) {
      put(e.key, e.value.text);
    }
    put('note', _note.text);
    if (widget.kind == 'provider_account') put('type', _type);
    await sending(
      () => savedNamed(() async {
        final body = SavedObjectIn(name: cleanSavedName(_name.text), title: _title.text.trim(), kind: x == null ? widget.kind : null, details: details);
        if (x == null) {
          await saveOrGroup(context, widget.api, body);
        } else {
          await widget.api.change(x.id, body);
        }
        return true;
      }),
    );
  }

  /// One of the kind's own fields.
  Widget _field(String key, {bool beside = false}) {
    final f = savedFields[widget.kind]!.firstWhere((f) => f.key == key);
    final c = _fields[key]!;
    final label = f.need == null && !beside ? '${f.label} (optional)' : f.label;
    if (key == 'birthday') return TkKitField(label: label, field: false, picks: true, child: SavedDateBox(label: label, what: f.label, value: c.text.trim(), onPick: () => unawaited(_pickBirthday()), onClear: () => setState(c.clear)));
    final number = widget.kind == 'provider_account' && key == 'number';
    return TkKitField(
      label: label,
      hint: f.hint.isEmpty || !(number || f.long) ? null : f.hint,
      count: f.long ? '${c.text.characters.length} of 4,000' : null,
      child: TkTextBox(
        controller: c,
        lines: f.long ? 5 : 1,
        max: f.long ? 4000 : 200,
        phone: key == 'phone',
        email: key == 'email',
        plain: key == 'email' || number,
        hint: beside ? 'Optional' : key == 'email' ? 'name@example.com' : (number || f.long || f.hint.isEmpty ? null : f.hint),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final x = _x;
    final kind = savedKinds[widget.kind]!;
    return TkFormSheet(
      title: x == null ? 'Save ${kind.one.toLowerCase()}' : 'Change @${x.name}',
      fit: true,
      crumb: 'Saved',
      action: busy ? 'Saving…' : 'Save',
      onAction: busy ? null : _save,
      wrong: error,
      children: [
        TkFormGroup(
          children: [
            savedNameField(
              _name,
              hint: switch (widget.kind) {
                'text' => 'Such as @bank-details or @price-list',
                'provider_account' => 'Such as @my-light or @dstv',
                _ => 'Such as @mum or @warehouse',
              },
            ),
            savedTitleField(_title),
            if (widget.kind == 'provider_account')
              TkKitField(
                label: 'What the provider is',
                field: false,
                child: TkChoiceChips<String>(label: 'What the provider is', chips: providerTypes, on: _type, onPick: (v) => setState(() => (_type = v, error = null))),
              ),
            if (widget.kind == 'place') ...[
              _field('line'),
              TkTwoFields(_field('area'), _field('phone', beside: true)),
              _field('landmark'),
            ] else
              for (final f in savedFields[widget.kind]!) _field(f.key),
            savedNoteField(_note),
          ],
        ),
      ],
    );
  }
}
