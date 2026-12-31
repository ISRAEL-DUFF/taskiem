// A student's family changed by hand (docs/schools.md "Families"; web
// SchoolGuardians.tsx): a guardian added, changed or removed, the links to
// the family's page stopped, and a student put in the family of a brother
// or sister.

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/groups.dart' show askSure, pickOneOf;
import '../kit/forms.dart' show errorWords;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_stock.dart' show TkFieldNote, TkTwoFields;
import '../kit/sheet.dart' show TkKitField;
import 'school_tab.dart' show said;
import 'school_words.dart';

/// How a guardian is related, to choose from.
Future<String?> pickRelationship(BuildContext context, String now) => pickOneOf(
  context,
  open: true,
  title: 'Relationship',
  value: now,
  choices: [for (final w in ['Mother', 'Father', 'Guardian', 'Grandparent', 'Aunt', 'Uncle', 'Sister', 'Brother']) (w, w, '')],
);

/// Adds a guardian to [family] (null: a new family for [student]), or
/// changes [was]: only what was written, as what is hidden starts empty.
class GuardianSheet extends StatefulWidget {
  const GuardianSheet({super.key, required this.auth, this.family, this.student, this.was});
  final Auth auth;
  final Map<String, dynamic>? family;
  final Map<String, dynamic>? student;
  final Map<String, dynamic>? was;

  @override
  State<GuardianSheet> createState() => _GuardianSheetState();
}

class _GuardianSheetState extends State<GuardianSheet> with TkSending {
  static const _keys = ['name', 'phone', 'email', 'relationship'];

  /// What is saved and may be seen; '' where it is hidden or not there.
  late final _start = {for (final k in _keys) k: str(widget.was?[k]).contains('•') ? '' : str(widget.was?[k])};
  late final _box = {for (final k in _keys) k: TextEditingController(text: _start[k])};

  @override
  void initState() {
    super.initState();
    for (final c in _box.values) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _box.values) {
      c.dispose();
    }
    super.dispose();
  }

  String _typed(String k) => _box[k]!.text.trim();

  Map<String, String> get _changes => {
    for (final k in _keys)
      if (_typed(k) != _start[k] && (_typed(k).isNotEmpty || (k != 'name' && k != 'phone'))) k: _typed(k),
  };

  bool get _ready => widget.was == null ? _typed('name').isNotEmpty && _typed('phone').isNotEmpty : _changes.isNotEmpty;

  String get _base => '$schoolApi/families/${Uri.encodeComponent(str(widget.family?['id']))}/guardians';

  Future<void> _save() => sending(() async {
    final api = widget.auth.transport;
    if (widget.was != null) {
      await api.send('PUT', '$_base/${Uri.encodeComponent(str(widget.was!['id']))}', body: _changes);
      return 'Guardian changed';
    }
    final g = {for (final k in _keys) if (_typed(k).isNotEmpty) k: _typed(k)};
    if (widget.family == null) {
      await api.send('PATCH', '$schoolApi/students/${Uri.encodeComponent(str(widget.student!['id']))}', body: {'guardians': [g]});
    } else {
      await api.send('POST', _base, body: g);
    }
    return 'Guardian added';
  });

  Future<void> _remove() async {
    final name = str(widget.was!['name']);
    if (!await askSure(context, title: 'Remove $name?', face: name, body: removeGuardianWords(widget.family!), ok: 'Remove', cancel: 'Keep', danger: true) || !mounted) return;
    await sending(() async {
      await widget.auth.transport.send('DELETE', '$_base/${Uri.encodeComponent(str(widget.was!['id']))}');
      return 'Guardian removed';
    });
  }

  @override
  Widget build(BuildContext context) {
    final was = widget.was;
    String? hidden(String k) => str(was?[k]).contains('•') ? 'Empty keeps ${str(was![k])}' : null;
    return TkFormSheet(
      fit: true,
      title: was == null ? 'Add a guardian' : 'Change ${str(was['name'])}',
      wrong: error,
      action: busy ? 'Saving…' : (was == null ? 'Add the guardian' : 'Save'),
      onAction: busy || !_ready ? null : _save,
      secondUnder: true,
      second: was == null ? 'Cancel' : 'Remove from the family',
      secondDanger: was != null,
      onSecond: busy ? null : (was == null ? () => Navigator.of(context).pop() : _remove),
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Name', hint: hidden('name'), child: TkTextBox(controller: _box['name']!, max: 120)),
            TkKitField(label: 'Phone', hint: hidden('phone') ?? 'A phone is in one family.', child: TkTextBox(controller: _box['phone']!, phone: true)),
            TkTwoFields(
              wide: 1.2,
              TkKitField(label: 'Email (optional)', hint: hidden('email'), child: TkTextBox(controller: _box['email']!, plain: true)),
              TkKitField(
                label: 'Relationship',
                child: TkTextBox(
                  controller: _box['relationship']!,
                  max: 30,
                  voice: false,
                  end: TkInWords(
                    label: 'Choose',
                    semantics: 'Choose a relationship',
                    icon: 'b-caret',
                    onTap: () async {
                      final v = await pickRelationship(context, _typed('relationship'));
                      if (v != null && mounted) _box['relationship']!.text = v;
                    },
                  ),
                ),
              ),
            ),
            if (was == null)
              TkFieldNote('They get the school’s messages about ${widget.family == null ? str(widget.student!['admission_number']) : childrenWords(widget.family!)} from now on.')
            else if (_changes.containsKey('phone'))
              TkFieldNote(newPhoneWords(widget.family!)),
          ],
        ),
      ],
    );
  }
}

/// Finds the family of a brother or sister by admission number. With
/// [student], they are put in it; without, the family found is the answer.
class JoinFamilySheet extends StatefulWidget {
  const JoinFamilySheet({super.key, required this.auth, this.student, this.onFound});
  final Auth auth;
  final Map<String, dynamic>? student;
  final ValueChanged<Map<String, dynamic>>? onFound;

  @override
  State<JoinFamilySheet> createState() => _JoinFamilySheetState();
}

class _JoinFamilySheetState extends State<JoinFamilySheet> with TkSending {
  final _number = TextEditingController();
  Map<String, dynamic>? _found;

  @override
  void initState() {
    super.initState();
    _number.addListener(() => setState(() => _found = null));
  }

  @override
  void dispose() {
    _number.dispose();
    super.dispose();
  }

  Future<void> _find() async {
    final asked = _number.text.trim();
    setState(() => (busy = true, error = null));
    try {
      final r = mapOf(await widget.auth.transport.send('GET', '$schoolApi/students?q=${Uri.encodeQueryComponent(asked)}&limit=1000'));
      final st = maps(r?['students']).where((s) => str(s['admission_number']).toLowerCase() == asked.toLowerCase() && str(s['id']) != str(widget.student?['id'])).firstOrNull;
      if (st == null) throw StateError('No other student has the admission number $asked.');
      if (str(st['family_id']).isEmpty) throw StateError('${str(st['admission_number'])} is in no family yet. Add a guardian on their page first.');
      final f = mapOf(mapOf(await widget.auth.transport.send('GET', '$schoolApi/families/${Uri.encodeComponent(str(st['family_id']))}${widget.auth.reveal()}'))?['family']);
      if (mounted && _number.text.trim() == asked) setState(() => _found = f);
    } on StateError catch (e) {
      if (mounted) setState(() => error = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => error = errorWords(e));
    }
    if (mounted) setState(() => busy = false);
  }

  Future<void> _join() async {
    final f = _found!;
    if (widget.student == null) {
      widget.onFound?.call(f);
      Navigator.of(context).pop();
      return;
    }
    await sending(() async {
      await widget.auth.transport.send('PATCH', '$schoolApi/students/${Uri.encodeComponent(str(widget.student!['id']))}', body: {'family_id': str(f['id'])});
      return 'In the family now';
    });
  }

  @override
  Widget build(BuildContext context) {
    final f = _found;
    final s = widget.student;
    final from = mapOf(s?['family']);
    final same = f != null && from != null && str(f['id']) == str(from['id']);
    final guardians = maps(f?['guardians']);
    return TkFormSheet(
      fit: true,
      title: from == null ? 'A brother’s or sister’s family' : 'Change family',
      crumb: s == null ? null : nameOr(s),
      wrong: error ?? (same ? 'They are in this family already.' : null),
      action: f == null ? (busy ? 'Looking…' : 'Find the family') : (busy ? 'Saving…' : (from == null ? 'Join this family' : 'Move to this family')),
      onAction: busy || same || _number.text.trim().isEmpty ? null : (f == null ? _find : _join),
      secondUnder: true,
      second: 'Cancel',
      onSecond: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            TkKitField(label: 'Their admission number', hint: 'The brother’s or sister’s', child: TkTextBox(controller: _number, max: 40, voice: false)),
          ],
        ),
        if (f != null) ...[
          TkSection(
            title: 'The family',
            children: [
              for (final g in guardians) TkListRow(title: str(g['name']), sub: [str(g['relationship']), str(g['phone'])].where((x) => x.isNotEmpty).join(' · ')),
              if (guardians.isEmpty) const TkQuiet('No guardian yet.'),
              for (final o in maps(f['students'])) TkListRow(title: nameOr(o), sub: studentLine(o)),
            ],
          ),
          if (!same && s != null)
            TkQuiet(
              'These guardians see ${nameOr(s)}’s fees and results from now on, and get the messages.'
              '${from == null ? '' : ' The family they leave gets nothing more about ${nameOr(s)}.'}',
            ),
        ],
      ],
    );
  }
}

/// Stops every link to a family's page sent before, asked first.
Future<void> stopFamilyLinks(BuildContext context, Auth auth, Map<String, dynamic> family) async {
  final yes = await askSure(
    context,
    title: 'Stop the links sent?',
    body: 'Every link to this family’s page sent before stops working, for everyone who has it. Whoever opens one is told to ask the school for a new link. Nothing is sent to the family.',
    ok: 'Stop the links',
    cancel: 'Keep them',
    danger: true,
    icon: 'b-link',
  );
  if (!yes) return;
  try {
    final r = mapOf(await auth.transport.send('POST', '$schoolApi/families/${Uri.encodeComponent(str(family['id']))}/links/stop', body: const {}));
    final n = kobo(r?['stopped']);
    if (context.mounted) said(context, n == 0 ? 'No link was still working' : '$n ${n == 1 ? 'link' : 'links'} stopped');
  } on Object catch (e) {
    if (context.mounted) said(context, errorWords(e), error: true);
  }
}

/// Nobody was reached with a family's page link: why, and the link to pass on.
Future<void> nobodyReached(BuildContext context, String link, {String? why}) async {
  final copy = await askSure(
    context,
    title: 'No guardian could be reached',
    body: '${why ?? 'There is no phone on file, or too many messages were sent to them this hour.'}${link.isEmpty ? '' : ' Copy the link to pass it on yourself.'}',
    ok: link.isEmpty ? 'OK' : 'Copy the link',
    cancel: 'Close',
    icon: 'b-family',
  );
  if (!copy || link.isEmpty) return;
  await Clipboard.setData(ClipboardData(text: link));
  if (context.mounted) said(context, 'Link copied');
}
