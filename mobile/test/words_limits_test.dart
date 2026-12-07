// The words' guard (docs/spec/mobile-app-look.md, "Words";
// docs/spec/build-plan-mobile-cleanup.md, §2): it reads the screens' own
// files, finds the words they show, and counts those over the rules'
// limits. Each count may only go down: a screen built or changed keeps to
// the rules, and the cleanup (W2 to W4) lowers the numbers here as it goes.
// Never raise a number to make it pass: cut the words, or move the
// explanation to About this page or a Learn more page.
//
// It also writes the whole list, for the cleanup's work and review:
//
//   flutter test test/words_limits_test.dart --dart-define=WORDS_CSV=/some/dir/words.csv
//
// It reads code, not screens: words made at run time (from the server, or
// joined from parts) are not seen. Looking at the screen is still how a
// screen is judged.

import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// The counts over each limit, as they were after W3 and W4 (6 December
/// 2026; at W0 they were 65, 26, 18, 66 and 397). These may only go down.
const _atMost = {
  'long': 6,
  'note line': 1,
  'note title': 0,
  'row line': 0,
  'label': 16,
};

/// What each limit is, for the failure's message.
const _rules = {
  'long': 'no words over 25 on a screen, About text included: a Learn more page holds the rest',
  'note line': "a note's line (TkCallout sub:) at most 12 words",
  'note title': "a note's title (TkCallout title:) at most 6 words",
  'row line': "a row's line (sub:) at most 6 words",
  'label': 'a label (a title, a button, a section, a field) at most 3 words',
};

/// Words in a call to one of these are never shown (they are read aloud, or
/// are for the code), so they are not counted.
const _unseenCalls = {
  'Semantics', 'MergeSemantics', 'Tooltip', 'Exception', 'StateError', 'ArgumentError', 'FormatException',
  'UnimplementedError', 'UnsupportedError', 'AssertionError', 'debugPrint', 'print', 'log', 'RegExp', 'Uri',
  'ValueKey', 'Key', 'GlobalKey', 'ObjectKey', 'PageStorageKey', 'assert', 'Duration', 'DateTime', 'parse',
  'tryParse', 'jsonDecode', 'jsonEncode', 'require', 'Platform', 'MethodChannel', 'EventChannel',
  // Their label is read aloud only (a head's icon, a switch beside its row's words).
  'TkHeadButton', 'TkSwitch', 'iconButton',
};

/// Named arguments that are never shown.
const _unseenArgs = {
  'semantics', 'semanticsLabel', 'semanticLabel', 'tooltip', 'key', 'path', 'route', 'url', 'kind', 'query',
  'restorationId', 'heroTag', 'debugLabel', 'name', 'id', 'reason', 'stage', 'mime', 'mimeType', 'channel',
};

/// The calls whose `sub:` is a row's line.
const _rows = {'TkListRow', 'TkFormRow', 'TkRow', 'TkMoneyRow', 'TkPersonCard', 'TkMiniTile', 'txRow'};

/// The calls whose `title:` or `label:` is a label.
const _labelled = {
  'TkListRow', 'TkSection', 'TkPageScreen', 'TkScreen', 'TkFormSheet', 'TkFormGroup', 'TkKitField', 'TkCta',
  'TkSmallButton', 'TkTextButton', 'TkLink', 'TkSoftButton', 'TkFormButton', 'TkSwitchRow', 'TkFormRow',
  'TkPickBox', 'TkEyebrow', 'TkChoiceChips', 'TkMoneyField', 'TkSheetMore', 'TkEmpty',
  'TkLinkButton', 'TkButton', 'SavedButton', 'PhotoReadButton', 'AuthButton', 'CardButton',
};

class Words {
  Words(this.file, this.line, this.call, this.arg, this.text);
  final String file;
  final int line;
  final String call;
  final String arg;
  final String text;

  /// Words as a person reads them: `${…}` and `$name` are one word each.
  int get count => text.split(RegExp(r'\s+')).where((w) => RegExp(r'[\p{L}\p{N}₦X]', unicode: true).hasMatch(w)).length;

  /// The limit it is over, or null.
  String? get over {
    final n = count;
    // A Learn more page is where the long words go.
    if (call == 'TkLearnMore' && arg == 'paragraphs') return null;
    if (n > 25) return 'long';
    if (call == 'TkCallout' && arg == 'sub' && n > 12) return 'note line';
    if (call == 'TkCallout' && arg == 'title' && n > 6) return 'note title';
    if (_rows.contains(call) && arg == 'sub' && n > 6) return 'row line';
    if (_labelled.contains(call) && (arg == 'title' || arg == 'label' || (call == 'TkEyebrow' && arg == '')) && n > 3) return 'label';
    return null;
  }

  String get csv => [file, '$line', call, arg, '$count', over ?? '', '"${text.replaceAll('"', '""')}"'].join(',');
}

/// Reads one file's string literals, with the call each is in and the named
/// argument it is given as. Adjacent literals ('a' 'b') are one. A
/// literal's `${…}` is read as X (the words inside it are code).
List<Words> readWords(String file, String src) {
  final out = <Words>[];
  // A frame per open bracket: the call's name ('' for none) and the named
  // argument last seen in it.
  final calls = <String>[''];
  final args = <String>[''];
  var i = 0;
  int lineAt(int at) => '\n'.allMatches(src.substring(0, at)).length + 1;

  bool isIdent(int c) =>
      (c >= 0x30 && c <= 0x39) || (c >= 0x41 && c <= 0x5a) || (c >= 0x61 && c <= 0x7a) || c == 0x5f || c == 0x24;

  int skipSpace(int j) {
    while (j < src.length) {
      if (src.startsWith('//', j)) {
        final e = src.indexOf('\n', j);
        j = e < 0 ? src.length : e + 1;
      } else if (src.startsWith('/*', j)) {
        final e = src.indexOf('*/', j + 2);
        j = e < 0 ? src.length : e + 2;
      } else if (' \t\r\n'.contains(src[j])) {
        j++;
      } else {
        break;
      }
    }
    return j;
  }

  bool startsString(int j) {
    if (j >= src.length) return false;
    if (src[j] == "'" || src[j] == '"') return true;
    return src[j] == 'r' && j + 1 < src.length && (src[j + 1] == "'" || src[j + 1] == '"') && (j == 0 || !isIdent(src.codeUnitAt(j - 1)));
  }

  // Reads a literal at j; returns its text and where it ends.
  (String, int) readString(int j) {
    final raw = src[j] == 'r';
    if (raw) j++;
    final q = src[j];
    final triple = src.startsWith(q * 3, j);
    final end = triple ? q * 3 : q;
    j += end.length;
    final b = StringBuffer();
    while (j < src.length && !src.startsWith(end, j)) {
      final c = src[j];
      if (!raw && c == r'\') {
        final n = j + 1 < src.length ? src[j + 1] : '';
        b.write(n == 'n' ? ' ' : n);
        j += 2;
      } else if (!raw && c == r'$' && j + 1 < src.length && src[j + 1] == '{') {
        // An interpolation: skip to its brace, minding strings inside it.
        var depth = 1;
        j += 2;
        while (j < src.length && depth > 0) {
          if (startsString(j)) {
            j = readString(j).$2;
            continue;
          }
          if (src[j] == '{') depth++;
          if (src[j] == '}') depth--;
          j++;
        }
        b.write('X');
      } else if (!raw && c == r'$' && j + 1 < src.length && isIdent(src.codeUnitAt(j + 1))) {
        j++;
        while (j < src.length && isIdent(src.codeUnitAt(j)) && src[j] != r'$') {
          j++;
        }
        b.write('X');
      } else {
        b.write(c);
        j++;
      }
    }
    return (b.toString(), j + end.length);
  }

  while (i < src.length) {
    final at = skipSpace(i);
    if (at != i) {
      i = at;
      continue;
    }
    if (startsString(i)) {
      final start = i;
      final text = StringBuffer();
      var j = i;
      while (startsString(j)) {
        final (t, e) = readString(j);
        text.write(t);
        j = skipSpace(e);
      }
      i = j;
      // A map's key ('a': …) or an import is not shown.
      final next = i < src.length ? src[i] : '';
      final before = src.substring(0, start).trimRight();
      if (next == ':' || before.endsWith('import') || before.endsWith('export') || before.endsWith('part')) continue;
      out.add(Words(file, lineAt(start), calls.last, args.last, text.toString()));
      continue;
    }
    final c = src[i];
    if (c == '(' || c == '[' || c == '{') {
      var name = '';
      if (c == '(') {
        var k = i - 1;
        while (k >= 0 && src[k] == ' ') {
          k--;
        }
        // Skip a type's <…> (showTkModal<bool>(…)).
        if (k >= 0 && src[k] == '>') {
          var d = 0;
          while (k >= 0) {
            if (src[k] == '>') d++;
            if (src[k] == '<') d--;
            k--;
            if (d == 0) break;
          }
        }
        final e = k + 1;
        while (k >= 0 && isIdent(src.codeUnitAt(k))) {
          k--;
        }
        name = src.substring(k + 1, e);
      }
      // A block ({ after ) or =>) starts a new place; a collection keeps its call's.
      calls.add(c == '(' ? name : (c == '[' ? calls.last : ''));
      args.add(c == '[' ? args.last : '');
      i++;
      continue;
    }
    if (c == ')' || c == ']' || c == '}') {
      if (calls.length > 1) {
        calls.removeLast();
        args.removeLast();
      }
      i++;
      continue;
    }
    if (c == ',' || c == ';') {
      // A list's items keep the argument they are in.
      if (c == ';' || !_inList(src, i)) args[args.length - 1] = '';
      i++;
      continue;
    }
    if (isIdent(src.codeUnitAt(i))) {
      var j = i;
      while (j < src.length && isIdent(src.codeUnitAt(j))) {
        j++;
      }
      final word = src.substring(i, j);
      final k = skipSpace(j);
      // A named argument: `name:` (not `a ? b : c`, whose ':' follows a value).
      if (k < src.length && src[k] == ':' && (k + 1 >= src.length || src[k + 1] != ':')) {
        final p = src.substring(0, i).trimRight();
        if (p.endsWith('(') || p.endsWith(',') || p.endsWith('{')) args[args.length - 1] = word;
      }
      i = j;
      continue;
    }
    i++;
  }
  return out;
}

// Whether the comma at [at] is inside a [ … ] that is nearer than any ( or {.
bool _inList(String src, int at) {
  var depth = 0;
  for (var k = at - 1; k >= 0; k--) {
    final c = src[k];
    if (c == ')' || c == ']' || c == '}') depth++;
    if (c == '(' || c == '{') {
      if (depth == 0) return false;
      depth--;
    }
    if (c == '[') {
      if (depth == 0) return true;
      depth--;
    }
  }
  return false;
}

/// Whether a literal is words a person reads: at least two words with
/// letters, and not code (a path, a picture's path, a key, a format).
bool shown(Words w) {
  final t = w.text.trim();
  if (_unseenCalls.contains(w.call) || _unseenArgs.contains(w.arg)) return false;
  if (t.startsWith('<') || t.startsWith('/') || t.startsWith('http') || t.contains('=>') || t.contains('{{')) return false;
  if (RegExp(r'^[MLHVCSQTAZmlhvcsqtaz0-9 .,\-]+$').hasMatch(t)) return false; // an icon's path
  if (RegExp(r'[_a-z]+\.[_a-z]+').hasMatch(t) && !t.contains(' ')) return false;
  return RegExp(r'\p{L}{2,}', unicode: true).allMatches(t).length >= 2;
}

List<File> screenFiles() => [
  for (final f in Directory('lib').listSync(recursive: true).whereType<File>())
    if (f.path.endsWith('.dart') &&
        !f.path.endsWith('.g.dart') &&
        !f.path.startsWith('lib/api/') &&
        !f.path.startsWith('lib/theme/'))
      f,
]..sort((a, b) => a.path.compareTo(b.path));

void main() {
  final all = [
    for (final f in screenFiles())
      for (final w in readWords(f.path, f.readAsStringSync()))
        if (shown(w)) w,
  ];

  test('the list of words, written when asked', () {
    const csv = String.fromEnvironment('WORDS_CSV');
    if (csv.isEmpty) return;
    File(csv).writeAsStringSync('file,line,call,arg,words,over,text\n${all.map((w) => w.csv).join('\n')}\n');
    final counts = <String, int>{};
    for (final w in all) {
      final o = w.over;
      if (o != null) counts[o] = (counts[o] ?? 0) + 1;
    }
    // ignore: avoid_print
    print('${all.length} strings, ${all.fold(0, (a, w) => a + w.count)} words; over the limits: $counts');
  });

  for (final rule in _atMost.keys) {
    test('no more strings over the limit than before: $rule', () {
      final over = [for (final w in all) if (w.over == rule) '${w.file}:${w.line}: (${w.count}) ${w.text}'];
      expect(over.length, lessThanOrEqualTo(_atMost[rule]!),
          reason: '${_rules[rule]}. Cut the words, or move them to About this page or a Learn more page; '
              'never raise this number. Over it now:\n${over.take(20).join('\n')}');
    });
  }
}
