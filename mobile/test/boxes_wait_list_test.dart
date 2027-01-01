// Every long box in the app (docs/spec/voice.md §31, §32): a TkTextBox of
// three lines or more, or a limit of 200 or more, sits on a page or sheet
// whose Save waits on it (kit/boxes.dart): a TkCta, a TkFormSheet's or a
// TkToolForm's button, a TkModalForm's, a primary TkButton or
// TkSmallButton, or one wrapped in TkBoxesWait. And no button on it that
// sends what is typed (Save, Send, Keep as draft, Decline it…) is one
// that would not wait.
//
// The kit's waiting itself is pumped in voice_type_fixes_test.dart; this
// walks the screens.

import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

class _Box {
  _Box(this.where, this.cls, this.body);
  final String where;
  final String cls;
  final String body;
}

/// The call's arguments, from just after `(` to its `)`.
String _args(String s, int open) {
  var d = 1, i = open;
  while (d > 0 && i < s.length) {
    final c = s[i];
    if (c == '(') d++;
    if (c == ')') d--;
    i++;
  }
  return s.substring(open, i - 1);
}

List<_Box> _longBoxes() {
  final out = <_Box>[];
  final files = Directory('lib').listSync(recursive: true).whereType<File>().where((f) => f.path.endsWith('.dart') && !f.path.contains('/kit/'));
  for (final f in files) {
    final s = f.readAsStringSync();
    final classes = [for (final m in RegExp(r'^class (\w+)', multiLine: true).allMatches(s)) (m.start, m.group(1)!)];
    for (final m in RegExp(r'TkTextBox\(').allMatches(s)) {
      if (m.start >= 6 && s.substring(m.start - 6, m.start) == 'class ') continue;
      final a = _args(s, m.end);
      if (a.contains('voice: false')) continue;
      final lines = int.tryParse(RegExp(r'\blines:\s*(\d+)').firstMatch(a)?.group(1) ?? '') ?? 1;
      final max = RegExp(r'\bmax:\s*([^,)]+)').firstMatch(a)?.group(1)?.trim();
      final maxN = max == null ? 0 : (int.tryParse(max) ?? 9999);
      if (lines < 3 && maxN < 200 && !a.contains('long: true')) continue;
      final before = classes.where((c) => c.$1 < m.start).toList();
      final after = classes.where((c) => c.$1 > m.start).toList();
      final start = before.isEmpty ? 0 : before.last.$1;
      final end = after.isEmpty ? s.length : after.first.$1;
      final line = '\n'.allMatches(s.substring(0, m.start)).length + 1;
      out.add(_Box('${f.path}:$line', before.isEmpty ? '?' : before.last.$2, s.substring(start, end)));
    }
  }
  return out;
}

/// A box made by a shared helper: the forms it is used in wait
/// (TkModalForm, TkFormSheet), checked by hand.
const _helpers = {
  // `pageField`: used only in stock_page's TkModalForms.
  'stock_page.dart': {'_StockPageState'},
  // A form made of fields: drawn inside the TkFormSheets of a made tool
  // (_MadeToolSheet) and of a business app's command (biz_apps.dart).
  'made_tools.dart': {'SchemaForm'},
  // What money in was: drawn in the explain sheet's TkFormSheet
  // (money_in.dart), Close a leak's TkFormSheet (money_page.dart), and the
  // split forms' primary Match buttons (invoice_match.dart, _RestPart).
  'money_in.dart': {'ExplainFields'},
  // A saved thing's Note (`savedNoteField`): drawn in the TkFormSheets of
  // saved_accounts, saved_kinds and saved_files.
  'saved_one.dart': {'SavedNameBox'},
  // Why someone or a group is reported: drawn in the report sheets'
  // TkFormSheets (people_chat.dart, group_info.dart).
  'people.dart': {'PeopleReportFields'},
};

final _waits = RegExp(r'TkCta\(|TkFormSheet\(|TkToolForm\(|TkModalForm\(|TkBoxesWait\(');
final _primary = RegExp(r'(TkButton|TkSmallButton)\(');

bool _hasWaitingSave(String body) {
  if (_waits.hasMatch(body)) return true;
  for (final m in _primary.allMatches(body)) {
    final a = _args(body, m.end);
    if (a.contains('primary: true')) return true;
  }
  return false;
}

// Words of a button that sends what is typed.
final _sends = RegExp(r"'(Save(?!d)|Send|Keep as draft|Decline it|Submit|Amend the|Settle|Void|Add it|Add to the)");
final _plain = RegExp(r'(TkTextButton|TkGhostButton|TkSmallButton|TkButton)\(');

/// Buttons on such a page that are not primary, not wrapped, and send.
List<String> _unwaiting(_Box b) {
  final out = <String>[];
  for (final m in _plain.allMatches(b.body)) {
    final a = _args(b.body, m.end);
    // The label alone: up to the next argument.
    final label = RegExp(r'\blabel:\s*(.+?)(,\s*\w+:|,?\s*\)?\s*$)', multiLine: true).firstMatch(a)?.group(1) ?? '';
    if (!_sends.hasMatch(label)) continue;
    if (a.contains('primary: true') && m.group(1) != 'TkTextButton' && m.group(1) != 'TkGhostButton') continue;
    final lead = b.body.substring((m.start - 40).clamp(0, m.start), m.start);
    if (lead.contains('(go) =>')) continue;
    out.add('${b.where} [${b.cls}] ${m.group(1)} $label');
  }
  return out;
}

void main() {
  test('every long box sits under a Save that waits on it, and nothing on its page sends without waiting', () {
    final boxes = _longBoxes();
    expect(boxes.length, greaterThan(60), reason: 'the walk found the app’s long boxes');
    final missing = [
      for (final b in boxes)
        if (!_hasWaitingSave(b.body) && !(_helpers[b.where.split('/').last.split(':').first]?.contains(b.cls) ?? false)) '${b.where} [${b.cls}]',
    ];
    expect(missing, isEmpty, reason: 'long boxes with no waiting Save on their page');
    final loose = {for (final b in boxes) ..._unwaiting(b)}.toList();
    expect(loose, isEmpty, reason: 'buttons that send what is typed without waiting: wrap them in TkBoxesWait');
  });
}
