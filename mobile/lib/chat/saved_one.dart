// One saved thing, opened (docs/spec/mobile-app-look.md, "The open look",
// "Saved things"): its face or icon, its name, @name and what it is, then
// each fact on a line of its own with a short word that acts on it: Show
// (a number or a sealed value, a passkey first), Copy, Open (a file). The
// runs that read it (a business's), then Change and Remove. And what the
// Saved pages share: a thing's icon and face, its row, a number in groups,
// and the large @name a form starts with.

import 'dart:async';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/passkey.dart' show PasskeyCancelled;
import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/list.dart' show TkEmpty, TkSearchBox;
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet, tkOnLine;
import '../kit/open_saved.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show fileSize;
import 'customer.dart' show phoneWords;
import 'my_chat.dart' show sayFailure;
import 'saved_accounts.dart' show SavedApi, cleanSavedName, providerTypes, savedCheck, savedField, savedFields, savedKinds;
import 'saved_files.dart';
import 'saved_kinds.dart' show savedDateWords, savedFieldTypes, savedShownValue;
import 'saved_runs.dart' show SavedRunsSection;
import 'words.dart' show CardTone;

/// What a kind is called at a thing's sheet, after its @name.
const _whatIs = {'bank_account': 'Account', 'person': 'Person', 'place': 'Place', 'text': 'Text', 'file': 'File', 'provider_account': 'Bill'};

/// Whether a kind has a person's face, their letters: those who are
/// someone. The rest their kind's icon.
bool savedHasFace(String kind) => kind == 'bank_account' || kind == 'person' || kind == 'smart';

/// A kind's icon; a bill's by what its provider is, a file's by what it is.
String savedIcon(String kind, {String? provider, String? fileType}) => switch (kind) {
  'custom' => 'b-box',
  'file' => (fileType ?? '').startsWith('image/') || fileType == null ? 'b-image' : 'b-file',
  'provider_account' => switch (provider) {
    'electricity' => 'b-bolt',
    'tv' => 'b-tv',
    'phone' => 'b-phone',
    'internet' => 'b-globe',
    'school' => 'b-school',
    _ => 'b-receipt',
  },
  _ => savedKinds[kind]?.icon ?? 'b-note',
};

/// A thing's picture in a list, or at its sheet's top: a face or its icon.
Widget savedPicture(String kind, String title, {String? provider, String? fileType, double size = 46}) => savedHasFace(kind)
    ? TkFace(tkInitials(title), size: size, name: title)
    : TkSoftRound(savedIcon(kind, provider: provider, fileType: fileType), size: size);

/// A saved thing's row: its picture, its title, its @name in green and what
/// it holds, masked. [state] stands on the title's own line.
class SavedRow extends StatelessWidget {
  const SavedRow({super.key, required this.kind, required this.title, required this.name, this.hint = '', this.provider, this.fileType, this.state = '', this.stateTone = CardTone.plain, this.warning = '', this.goes = false, this.end, this.semanticsLabel, this.onTap});
  final String kind, title, name, hint;
  final String? provider, fileType;
  final String state;
  final CardTone stateTone;

  /// Under its line, amber: what to look at before it is saved.
  final String warning;

  /// Opens a page of its own parts (a Smarto).
  final bool goes;
  final Widget? end;
  final String? semanticsLabel;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TkListRow(
      title: title,
      titleLines: 2,
      subStart: '@$name',
      subStartColor: look.accent,
      // A bank and its number kept together on one line.
      sub: hint.isEmpty ? '' : '· ${hint.replaceAll(' ••', '\u00a0••')}',
      face: savedPicture(kind, title, provider: provider, fileType: fileType),
      status: state.isEmpty ? null : state,
      statusTone: stateTone,
      stateUp: true,
      under: warning.isEmpty ? null : Text(warning, style: tkText(size: 14, weight: 500, lineHeight: 1.35, color: look.orangeInk)),
      underGap: 1,
      trailing: end ?? (goes ? const TkGoes() : null),
      semanticsLabel: semanticsLabel,
      onTap: onTap,
    );
  }
}

/// A number in groups a person can read back: an account's 0123 456 789, a
/// phone's 0803 123 4567 (kept with its country: +234 803 123 4567), a
/// meter's in fours. Anything else as it is.
String savedDigits(String v) {
  final s = v.trim();
  if (s.startsWith('+')) return phoneWords(s);
  if (!RegExp(r'^\d{10,}$').hasMatch(s)) return s;
  if (s.length == 10) return '${s.substring(0, 4)} ${s.substring(4, 7)} ${s.substring(7)}';
  if (s.length == 11) return '${s.substring(0, 4)} ${s.substring(4, 7)} ${s.substring(7)}';
  return [for (var i = 0; i < s.length; i += 4) s.substring(i, i + 4 > s.length ? s.length : i + 4)].join(' ');
}

/// A number kept hidden, as long as one is: ••••••6789.
String savedMasked(String v) => v.startsWith('••') && !v.startsWith('•••') ? '••••$v' : v;

/// How a hidden number is read out.
String _hiddenSaid(String v) => v.startsWith('•') ? 'ends in ${v.replaceAll('•', '').split('').join(' ')}' : v;

/// The @name typed at a form's top: the @ is drawn before the box, so one
/// typed (or pasted) with the name is taken off.
class SavedNameBox extends TextEditingController {
  SavedNameBox([String name = '']) : super(text: name.replaceFirst(RegExp('^@+'), ''));

  @override
  set value(TextEditingValue v) {
    if (v.text.startsWith('@')) {
      final cut = v.text.length - v.text.replaceFirst(RegExp('^@+'), '').length;
      int at(int o) => o < 0 ? o : (o - cut).clamp(0, v.text.length - cut);
      v = TextEditingValue(
        text: v.text.substring(cut),
        selection: v.selection.copyWith(baseOffset: at(v.selection.baseOffset), extentOffset: at(v.selection.extentOffset)),
      );
    }
    super.value = v;
  }
}

/// The name a thing is called up by, as large as a title, a green @ before
/// it: the first field of every Saved form.
Widget savedNameField(TextEditingController name, {String label = 'Name to call it up by', String? hint = 'Such as @mum or @bayo'}) => TkKitField(
  label: label,
  hint: hint,
  child: TkTextBox(controller: name, max: 33, plain: true, prefix: '@', title: 27, hint: 'name'),
);

/// A form's Title: how a list shows the thing.
Widget savedTitleField(TextEditingController title, {String? hint}) => TkKitField(label: 'Title', hint: 'How it is shown', child: TkTextBox(controller: title, max: 80, hint: hint));

/// A form's Note.
Widget savedNoteField(TextEditingController note) => TkKitField(label: 'Note (optional)', child: TkTextBox(controller: note, max: 200, hint: 'For your own reference'));

/// What the bank said of a number typed, under it: its name for it, or that
/// it has none.
class SavedBankSays extends StatelessWidget {
  const SavedBankSays(this.name, {super.key});

  /// '' when the bank has no such account.
  final String name;

  @override
  Widget build(BuildContext context) {
    final ink = name.isEmpty ? TkTheme.tokens(context).danger : TkLook.of(context).accent;
    final words = tkText(size: 15.5, weight: 600, lineHeight: 1.35, color: ink);
    return Semantics(
      liveRegion: true,
      container: true,
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ExcludeSemantics(child: TkIcon(name.isEmpty ? 'b-alert' : 'b-check', size: 20, stroke: 2, color: ink)),
          const SizedBox(width: 7),
          Expanded(
            child: name.isEmpty
                ? Text('The bank has no account with that number. Check the number and the bank.', style: words)
                : Text.rich(TextSpan(children: [TextSpan(text: name), const TextSpan(text: ' · the bank’s name for it')]), style: words),
          ),
        ],
      ),
    );
  }
}

/// A date picked, with Clear beside its calendar when it may be left out;
/// under it with large text.
class SavedDateBox extends StatelessWidget {
  const SavedDateBox({super.key, required this.label, required this.value, required this.onPick, this.onClear, this.hint = 'Pick a date', this.what});
  final String label, value, hint;

  /// What Clear clears, for a screen reader ("Clear Insurance due").
  final String? what;
  final VoidCallback onPick;
  final VoidCallback? onClear;

  @override
  Widget build(BuildContext context) {
    final box = TkPickBox(label: label, shown: value.isEmpty ? hint : savedDateWords(value), empty: value.isEmpty, icon: 'b-calendar', onTap: onPick);
    if (value.isEmpty || onClear == null) return box;
    final clear = TkInWords(label: 'Clear', semantics: 'Clear ${what ?? label}', size: 15, room: const EdgeInsets.all(8), onTap: onClear);
    if (MediaQuery.textScalerOf(context).scale(10) > 13) return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [box, Align(alignment: Alignment.centerRight, child: clear)]);
    return Stack(clipBehavior: Clip.none, children: [box, Positioned(right: 29, top: -5, bottom: 0, child: Center(child: clear))]);
  }
}

/// Save something, or Save @[name]: which kind it is, the owner's own
/// ([made], as `k:<id>`) first. The key of the one picked.
Future<String?> pickSavedKind(BuildContext context, List<SavedKind> made, {String name = ''}) => showTkGoRows(
  context,
  title: name.isEmpty ? 'Save something' : 'Save @$name',
  rows: [
    for (final m in made) (key: 'k:${m.id}', words: 'A ${m.name.toLowerCase()}', sub: '', icon: 'b-box'),
    for (final e in savedKinds.entries) (key: e.key, words: e.value.one, sub: '', icon: savedIcon(e.key)),
  ],
);

/// One of [things] picked, found by name when they are many. Null when put
/// away.
Future<SavedObject?> pickSavedThing(BuildContext context, {required String title, required List<SavedObject> things}) => showTkOpenSheet<SavedObject>(context, (_) => _PickSheet(title: title, things: things));

class _PickSheet extends StatefulWidget {
  const _PickSheet({required this.title, required this.things});
  final String title;
  final List<SavedObject> things;

  @override
  State<_PickSheet> createState() => _PickSheetState();
}

class _PickSheetState extends State<_PickSheet> {
  final _q = TextEditingController();

  @override
  void initState() {
    super.initState();
    _q.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _q.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final list = [for (final x in widget.things) if (savedFound(x, _q.text)) x];
    return TkSheet(
      title: widget.title,
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (widget.things.length > 3) TkSearchBox(controller: _q, hint: 'Find a saved thing', margin: const EdgeInsets.fromLTRB(4, 0, 4, 6)),
          if (list.isEmpty) TkEmpty(title: 'Nothing called “${_q.text.trim()}”'),
          TkPanel(
            children: [
              for (final x in list)
                SavedRow(kind: x.kind, title: x.title, name: x.name, hint: x.hint, provider: x.details.type, fileType: x.details.fileType, onTap: () => Navigator.of(context).pop(x)),
            ],
          ),
        ],
      ),
    );
  }
}

/// Whether [typed] finds a saved thing: by its title, @name or what it
/// holds; words after an @ by its name alone.
bool savedFound(SavedObject x, String typed) {
  final q = typed.trim().toLowerCase();
  if (q.isEmpty) return true;
  if (q.startsWith('@')) return x.name.contains(cleanSavedName(q));
  return '${x.title}\n${x.name}\n${x.hint}'.toLowerCase().contains(q);
}

/// What removing it does, asked first: everybody's reminders on it, and its
/// name (the web's removeWords).
String savedRemoveWords(SavedObject x) {
  final n = x.reminded ?? 0;
  return [
    if (x.kind == 'smart') 'The things it holds stay saved under their own names.',
    if (n == 1) 'The reminder on it ends.',
    if (n > 1) 'The $n reminders on it end, for everyone who set one.',
    'Its name is free to use again.',
  ].join(' ');
}

/// "Insurance due: 16 Jan 2027, every year".
String savedReminderWords(SavedObjectRemindersItem r) => '${r.field}: ${r.day == null ? 'on its day' : savedDateWords('${r.day}')}${r.yearly ? ', every year' : ''}';

/// A phone's end ("••6789"), an email's first letter and what follows its @.
String _ends(String key, String v) {
  final at = v.lastIndexOf('@');
  if (key == 'email' && at > 0) return '${v.substring(0, 1)}•••${v.substring(at)}';
  return '••${v.length > 4 ? v.substring(v.length - 4) : v}';
}

/// One saved thing. Pops 'change' or 'remove' for the page to do, null when
/// put away.
class SavedOneSheet extends StatefulWidget {
  const SavedOneSheet({super.key, required this.api, required this.thing, this.kind});
  final SavedApi api;
  final SavedObject thing;

  /// The owner's own kind it is of.
  final SavedKind? kind;

  @override
  State<SavedOneSheet> createState() => _SavedOneSheetState();
}

class _SavedOneSheetState extends State<SavedOneSheet> {
  late final SavedObject _x = widget.thing;

  /// What a passkey showed: the account's number, or the sealed values.
  /// Never kept past the sheet.
  String _number = '';
  Map<String, String> _values = const {};
  bool _asking = false;

  Future<void> _show() async {
    if (_asking) return;
    _asking = true;
    try {
      final r = await widget.api.reveal(_x.id);
      if (mounted) setState(() => (_number = r.number, _values = r.values));
    } on PasskeyCancelled {
      return;
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      _asking = false;
    }
  }

  Future<void> _copy(String words) async {
    await Clipboard.setData(ClipboardData(text: words));
    if (mounted) showTkToast(context, 'Copied');
  }

  Widget _act(String label, String semantics, VoidCallback onTap) => TkInWords(label: label, semantics: semantics, size: 15.5, room: const EdgeInsets.symmetric(vertical: 8), onTap: onTap);
  Widget _copies(String what, String words) => _act('Copy', 'Copy the ${what.toLowerCase()}', () => unawaited(_copy(words)));

  List<Widget> _account() {
    final d = _x.details;
    final c = savedCheck(_x);
    final masked = savedMasked(d.accountNumber ?? '');
    return [
      TkShownFact(
        label: 'Account number',
        figure: true,
        words: _number.isEmpty ? masked : savedDigits(_number),
        spoken: _number.isEmpty ? _hiddenSaid(masked) : _number.split('').join(' '),
        end: _number.isNotEmpty ? _copies('Account number', _number) : (_x.toChange ? _act('Show', 'Show the number', () => unawaited(_show())) : null),
      ),
      if ((d.bankName ?? '').isNotEmpty) TkShownFact(label: 'Bank', words: d.bankName!, end: _copies('Bank', d.bankName!)),
      c.checked
          ? TkShownFact(label: 'The bank’s name for it', words: '${_x.check.accountName}', end: const TkShownTick('Checked'))
          : TkShownFact(label: 'The bank’s name for it', words: 'Not checked yet', ink: TkLook.of(context).orangeInk),
      if (_x.check.problem case final String p when !c.checked && p.isNotEmpty)
        () {
          // What is wrong, then what to do about it.
          // A bank's own name may hold a dot ("St. Nicholas").
          final i = p.lastIndexOf(RegExp(r'(?<=[a-z]{3})[:.] '));
          return Padding(
            padding: const EdgeInsets.symmetric(vertical: 12),
            child: TkCallout(
              leading: TkSquare('b-alert', color: TkLook.of(context).orange),
              title: i < 0 ? p : p.substring(0, i),
              sub: i < 0 ? null : '${p[i + 2].toUpperCase()}${p.substring(i + 3)}',
              color: TkLook.of(context).orange,
              subLines: 6,
            ),
          );
        }(),
    ];
  }

  /// The facts of a person, a place or a bill: each its label and words.
  List<Widget> _facts() => [
    // A bill's number first: it is what is read out to pay it.
    for (final f in [...?savedFields[_x.kind]]..sort((a, b) => (b.key == 'number' ? 1 : 0) - (a.key == 'number' ? 1 : 0)))
      if ((savedField(_x.details, f.key) ?? '').trim() case final v when v.isNotEmpty)
        if (!_x.toChange && (f.key == 'phone' || f.key == 'email'))
          // Who may not change it sees only its end, as in the list.
          TkShownFact(label: f.label, words: _ends(f.key, v), spoken: _hiddenSaid(_ends(f.key, v)))
        else TkShownFact(
          label: f.label,
          figure: f.key == 'number',
          words: f.key == 'birthday' ? savedDateWords(v) : savedDigits(v),
          spoken: RegExp(r'^\+?\d{10,}$').hasMatch(v) ? v.replaceFirst('+', '').split('').join(' ') : null,
          end: const {'phone', 'email', 'address', 'line', 'number'}.contains(f.key) ? _copies(f.label, v) : null,
        ),
  ];

  /// An own kind's filled fields; what is sealed has its lock and Show.
  List<Widget> _custom(SavedKind kind) => [
    for (final f in kind.fields)
      if ('${_x.values?[f.key] ?? ''}' case final had when had.isNotEmpty || _x.files?[f.key] != null)
        () {
          final file = _x.files?[f.key];
          if (file is Map) {
            final m = savedFileMetaOf(file.cast<String, dynamic>());
            return TkShownFact(label: f.label, words: m.name, end: _act('Open', 'Open ${m.name}', () => unawaited(openSavedFile(context, widget.api.auth, widget.api.mine, _x.id, m, field: f.key))));
          }
          final now = _values[f.key];
          final sealed = (f.sensitive ?? false) && now == null;
          final v = now ?? had;
          return TkShownFact(
            label: f.label,
            lock: f.sensitive ?? false,
            words: sealed ? savedMasked(v) : savedDigits(savedShownValue(f, v)),
            spoken: sealed ? _hiddenSaid(v) : null,
            end: sealed && !_x.toChange
                ? null
                : sealed
                ? _act('Show', 'Show the ${f.label.toLowerCase()}', () => unawaited(_show()))
                : (const {'date', 'choice', 'money', 'file'}.contains(f.type) ? null : _copies(f.label, v)),
          );
        }(),
  ];

  List<Widget> _file() {
    final f = savedFileOfThing(_x);
    if (f == null) return const [];
    return [
      TkShownFact(label: 'The photo or document', words: f.name, end: _act('Open', 'Open ${f.name}', () => unawaited(openSavedFile(context, widget.api.auth, widget.api.mine, _x.id, f)))),
      TkShownFact(label: 'Size', words: fileSize(f.size)),
    ];
  }

  @override
  Widget build(BuildContext context) {
    final d = _x.details;
    final made = widget.kind;
    final bank = _x.kind == 'bank_account';
    final body = (d.body ?? '').trim();
    final facts = [
      if (bank) ..._account(),
      if (_x.kind == 'file') ..._file(),
      if (made != null) ..._custom(made),
      // Its kind did not load: what the list says of it, at least.
      if (_x.kind == 'custom' && made == null && _x.hint.trim().isNotEmpty) TkShownFact(label: 'What it holds', words: _x.hint.trim()),
      if (_x.kind != 'text') ..._facts(),
      if ((d.note ?? '').trim().isNotEmpty && _x.kind != 'text') TkShownFact(label: 'Note', words: d.note!.trim()),
    ];
    final sealed = made?.fields.any((f) => (f.sensitive ?? false) && '${_x.values?[f.key] ?? ''}'.isNotEmpty) ?? false;
    final what = made?.name ?? (_x.kind == 'provider_account' ? [for (final (k, w) in providerTypes) if (k == d.type && k != 'other') w].firstOrNull : null) ?? _whatIs[_x.kind] ?? _x.kindName ?? '';
    return TkSheet(
      title: _x.title,
      at: '@${_x.name}',
      sub: what,
      lead: savedPicture(_x.kind, _x.title, provider: d.type, fileType: d.fileType, size: 56),
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 6, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (facts.isNotEmpty) TkPanel(inset: 12, children: facts),
          if (_x.kind == 'text') ...[
            Padding(
              padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
              child: Container(
                padding: const EdgeInsets.only(left: 14),
                decoration: BoxDecoration(border: Border(left: BorderSide(color: TkLook.of(context).on, width: 3))),
                child: Text(body, style: tkText(size: 16.5, lineHeight: 1.42, color: TkTheme.tokens(context).text)),
              ),
            ),
            Padding(
              padding: const EdgeInsets.only(left: 21),
              child: TkWordsLine(TkInWords(label: 'Copy the text', size: 15.5, flush: true, onTap: () => unawaited(_copy(d.body ?? '')))),
            ),
            if ((d.note ?? '').trim().isNotEmpty) TkShownFact(label: 'Note', words: d.note!.trim()),
          ],
          // The runs that read it: a person's own are never read by runs.
          if (!widget.api.mine) SavedRunsSection(auth: widget.api.auth, id: _x.id),
          for (final r in _x.reminders ?? const <SavedObjectRemindersItem>[]) TkShownFact(label: 'You are reminded', words: savedReminderWords(r)),
          if (_x.toChange) ...[
          const SizedBox(height: 14),
          const TkOpenLine(),
          TkPanel(
            inset: 56,
            children: [
              TkListRow(title: 'Change', icon: 'b-note', onTap: () => Navigator.of(context).pop('change')),
              TkListRow(title: 'Remove', sub: (_x.reminded ?? 0) > 0 ? 'The reminders on it end too' : 'Its name is free to use again', icon: 'b-trash', danger: true, onTap: () => Navigator.of(context).pop('remove')),
            ],
          ),
          ],
          if (_x.toChange && (bank || sealed)) ...[
            const SizedBox(height: 6),
            TkQuiet(bank ? 'Seeing the number, or changing the account, asks for your passkey.' : 'Showing what is sealed asks for your passkey.'),
          ],
        ],
      ),
    );
  }
}

/// A kind of the owner's own, opened: its fields, then Change and Remove.
/// Pops 'change' or 'remove'.
class SavedKindOneSheet extends StatelessWidget {
  const SavedKindOneSheet({super.key, required this.kind});
  final SavedKind kind;

  @override
  Widget build(BuildContext context) => TkSheet(
    title: kind.name,
    sub: savedKindLine(kind),
    lead: const TkSoftRound('b-box', size: 56),
    fit: true,
    body: ListView(
      shrinkWrap: true,
      padding: EdgeInsets.fromLTRB(16, 4, 16, 18 + MediaQuery.paddingOf(context).bottom),
      children: [
        TkPanel(inset: 56, children: [for (final f in kind.fields) TkListRow(title: f.label, titleLines: 2, sub: savedFieldLine(f), icon: savedFieldIcon(f))]),
        const SizedBox(height: 12),
        tkOnLine(const TkOpenLine()),
        TkPanel(
          inset: 56,
          children: [
            TkListRow(title: 'Change the kind', icon: 'b-gear', onTap: () => Navigator.of(context).pop('change')),
            TkListRow(title: 'Remove the kind', sub: 'Only once nothing saved is of it', icon: 'b-trash', danger: true, onTap: () => Navigator.of(context).pop('remove')),
          ],
        ),
      ],
    ),
  );
}

/// "3 fields · 1 saved".
String savedKindLine(SavedKind k) => '${k.fields.length} ${k.fields.length == 1 ? 'field' : 'fields'} · ${k.count} saved';

/// Whether a field is kept sealed: an account always, a file never.
bool savedFieldSealed(SavedKindField f) => f.type != 'file' && ((f.sensitive ?? false) || (f.neverShare ?? false) || f.type == 'bank_account');

/// A field's line: what it is, and its marks.
String savedFieldLine(SavedKindField f) => [
  [for (final (k, w) in savedFieldTypes) if (k == f.type) w].firstOrNull ?? 'Words',
  if (f.required ?? false) 'required',
  if (savedFieldSealed(f)) 'sealed',
  if (f.neverShare ?? false) 'never shared',
].join(' · ');

/// A field's icon: a lock when it is sealed, else what it holds.
String savedFieldIcon(SavedKindField f) => savedFieldSealed(f)
    ? 'b-lock'
    : switch (f.type) {
        'number' => 'b-hash',
        'money' => 'b-money',
        'date' => 'b-calendar',
        'phone' => 'b-phone',
        'email' => 'b-mail',
        'choice' => 'b-list',
        'place' => 'b-pin',
        'file' => 'b-file',
        _ => 'b-note',
      };
