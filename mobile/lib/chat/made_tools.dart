// Your tools (made tools M1; docs/tools.md, docs/spec/made-tools.md §6–§8):
// a business's own workflows that its people call from the Taskiem
// conversation. Their tiles follow the built-in ones in the tools panel and
// "/" finds them by command or name; a tile opens the tool's sheet, its
// form drawn from the tool's inputs schema; then its care (answers at once
// with an echo of every value, asks Yes, or asks Yes and a passkey); then
// its answer in the conversation, read from the run when it ends (a text,
// a card, a list).

import 'dart:async';

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../app/passkey.dart';
import '../kit/boxes.dart' show TkBoxesWait;
import '../kit/forms.dart' show TkSwitch, errorWords, groupNaira, nairaKobo;
import '../kit/icon.dart' show TkIcon;
import '../kit/list.dart' show TkEmpty;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkSending, showTkOpenSheet;
import '../kit/open_pages.dart';
import '../kit/open_saved.dart' show showTkActs;
import '../kit/page.dart' show TkPageScreen;
import '../kit/keyboard.dart';
import '../kit/kit.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/motion.dart' show tkStill;
import '../kit/paper_sheet.dart';
import '../kit/sheet.dart';
import '../kit/slip.dart';
import '../theme/icons.g.dart';
import '../theme/look.dart';
import '../theme/look_icons.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'code_scanner.dart';
import 'form_request.dart' show formPlaceFinder, takeFormPhoto;
import 'people_place.dart' show PlaceProblem, PlaceRefused, placeProblemWords;
import 'signature_pad.dart' show Signed, signOnScreen;
import 'groups.dart' show pickOneOf;
import 'over_box.dart' show OverBox, boxWordsAt, tkBubbleShadows;
import 'saved_fill.dart';
import 'saved_kinds.dart' show savedDateWords;
import 'words.dart';

// --- the tools ---

/// A made tool's key among the panel's tiles and Recent ("tool:expense"),
/// apart from the built-in tools' keys.
String madeKey(MadeTool t) => 'tool:${t.command}';

/// The tool's icon: its own when the app draws it, else a bolt.
String madeIcon(MadeTool t) {
  final i = t.icon ?? '';
  for (final n in [i, 'b-$i']) {
    if (n.isNotEmpty && (tkIconPaths.containsKey(n) || tkLookIcons.containsKey(n))) return n;
  }
  return 'b-bolt';
}

/// Whether what a person says can fill its form: it asks for something, and
/// not only for what the phone reads (a place, a photo, a code).
bool takesWords(MadeTool t) => schemaFields(t.inputs).any((f) => !const {'device', 'scan', 'other'}.contains(f.kind));

/// The tools "/" and what follows find: the command's start, or a word of
/// the name's.
List<MadeTool> madeMatching(List<MadeTool> tools, String query) {
  final q = query.trim().toLowerCase();
  if (q.isEmpty) return tools;
  return [
    for (final t in tools)
      if (t.command.startsWith(q) || t.name.toLowerCase().split(RegExp(r'\s+')).any((w) => w.startsWith(q))) t,
  ];
}

/// The tool "/command words" names and the words after it (made tools §6,
/// "with words after it"), so its form opens filled in from them; null for
/// "/command" alone (the panel opens it) and for no tool of the person's.
({MadeTool tool, String words})? madeByCommand(List<MadeTool> tools, String text) {
  final m = RegExp(r'^/([a-z][a-z0-9-]*)\s+(\S[\s\S]*)$').firstMatch(text.trim());
  if (m == null) return null;
  final tool = tools.where((t) => t.command == m.group(1)).firstOrNull;
  if (tool == null) return null;
  // The reader takes at most 300 characters (POST …/read): more is cut
  // rather than refused, so the form still opens filled in.
  final words = m.group(2)!.replaceAll(RegExp(r'\s+'), ' ').trim();
  return (tool: tool, words: String.fromCharCodes(words.runes.take(300)));
}

/// The tool a sentence starts with a phrase of (web/src/lib/tools.ts
/// madeToolWords, "phrase"): "i bought fuel for 4500" names the tool that
/// says "i bought", and the words after the phrase are read into its form.
/// The longest phrase wins; null when no phrase starts it, or when the
/// longest is said by two tools (the chat asks which), and for a "/command".
/// [mark] is how many of [text]'s first characters the phrase takes (it is
/// highlighted in the box).
({MadeTool tool, String words, int mark})? madeByPhrase(List<MadeTool> tools, String text) {
  final t = text.trim().replaceAll(RegExp(r'\s+'), ' ');
  if (t.isEmpty || t.startsWith('/')) return null;
  final folded = t.toLowerCase();
  MadeTool? best;
  var len = 0;
  var tie = false;
  for (final tool in tools) {
    for (final say in tool.says) {
      final p = say.trim().toLowerCase().replaceAll(RegExp(r'\s+'), ' ');
      if (p.isEmpty || !(folded == p || folded.startsWith('$p '))) continue;
      if (best != null && len == p.length && best.command != tool.command) {
        tie = true;
      } else if (best == null || p.length > len) {
        best = tool;
        len = p.length;
        tie = false;
      }
    }
  }
  if (best == null || tie) return null;
  // The same phrase as it was typed: each run of spaces was one.
  var mark = text.length - text.trimLeft().length;
  for (var n = 0; n < len && mark < text.length; n++) {
    final gap = RegExp(r'\s+').matchAsPrefix(text, mark);
    mark = gap?.end ?? mark + 1;
  }
  return (tool: best, words: String.fromCharCodes(t.substring(len).trim().runes.take(300)), mark: mark);
}

/// "Open X, filled in", rising from the highlighted phrase in the Taskiem
/// conversation's box, when what is typed starts with one that one of the
/// person's tools says ([found], [madeByPhrase]): pressed, the tool's form
/// opens with the words read; sending the words still goes to the chat.
class MadeToolBubble extends StatelessWidget {
  const MadeToolBubble({super.key, required this.found, required this.onOpen});
  final ({MadeTool tool, String words, int mark})? found;
  final void Function(MadeTool tool, String words) onOpen;

  @override
  Widget build(BuildContext context) {
    final f = found;
    final still = tkStill(context);
    return OverBox(
      left: boxWordsAt - 13,
      width: MediaQuery.sizeOf(context).width - boxWordsAt - 13,
      child: AnimatedSwitcher(
        duration: still ? Duration.zero : const Duration(milliseconds: 380),
        reverseDuration: still ? Duration.zero : const Duration(milliseconds: 140),
        layoutBuilder: (now, before) => Stack(alignment: Alignment.bottomLeft, children: [for (final b in before) IgnorePointer(child: ExcludeSemantics(child: b)), ?now]),
        // Out of its tail, over the phrase.
        transitionBuilder: (child, a) => FadeTransition(
          alwaysIncludeSemantics: true,
          opacity: CurvedAnimation(parent: a, curve: const Interval(0, 0.5)),
          child: ScaleTransition(
            alignment: const Alignment(-0.78, 1),
            scale: Tween(begin: 0.72, end: 1.0).animate(CurvedAnimation(parent: a, curve: Tk.springBounce, reverseCurve: Tk.easeOut)),
            child: child,
          ),
        ),
        child: f == null ? const SizedBox.shrink() : _bubble(context, f.tool, f.words),
      ),
    );
  }

  Widget _bubble(BuildContext context, MadeTool tool, String words) {
    final t = TkTheme.tokens(context);
    final look = TkTrayLook.of(context);
    final kicker = 'Open ${tool.name}, filled in';
    final shown = words.isEmpty ? '/${tool.command}' : words;
    void open() => onOpen(tool, words);
    return Semantics(
      key: ValueKey(tool.command),
      container: true,
      button: true,
      label: '$kicker: $shown',
      excludeSemantics: true,
      onTap: open,
      child: TkPress(
        onTap: open,
        child: CustomPaint(
          painter: _Bubble(look.held, line: TkTheme.of(context).mode == TkMode.dark ? look.heldInk.withValues(alpha: 0.16) : null),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(15, 8, 13, 8 + _Bubble.tail),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                TkIcon(madeIcon(tool), size: 22, stroke: 1.8, duo: true, color: look.yours),
                const SizedBox(width: 13),
                Flexible(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(kicker, maxLines: 3, overflow: TextOverflow.ellipsis, style: tkText(size: 15, weight: 620, lineHeight: 1.3, color: look.heldInk)),
                      Text(shown, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 13.5, lineHeight: 1.35, color: Color.lerp(look.heldInk, t.muted, 0.35)!)),
                    ],
                  ),
                ),
                const SizedBox(width: 11),
                TkIcon('chevron', size: 17, stroke: 2, color: look.heldInk),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A round-cornered bubble with a tail under it, pointing at the phrase.
class _Bubble extends CustomPainter {
  const _Bubble(this.color, {this.line});
  final Color color;

  /// Its edge, in the dark, where it has no shadow.
  final Color? line;

  static const tail = 8.0;

  @override
  void paint(Canvas canvas, Size size) {
    const at = 34.0;
    final foot = size.height - tail;
    final p = Path.combine(
      PathOperation.union,
      Path()..addRRect(RRect.fromRectAndRadius(Rect.fromLTRB(0, 0, size.width, foot), const Radius.circular(17))),
      Path()
        ..moveTo(at - 10, foot - 1)
        ..lineTo(at + 10, foot - 1)
        ..quadraticBezierTo(at + 5, foot + 1, at + 1.6, foot + tail - 1.4)
        ..quadraticBezierTo(at, foot + tail, at - 1.6, foot + tail - 1.4)
        ..quadraticBezierTo(at - 5, foot + 1, at - 10, foot - 1)
        ..close(),
    );
    if (line == null) {
      for (final s in tkBubbleShadows) {
        canvas.drawPath(p.shift(s.offset), s.toPaint());
      }
    }
    canvas.drawPath(p, Paint()..color = color);
    if (line case final l?) {
      canvas.drawPath(
        p,
        Paint()
          ..color = l
          ..style = PaintingStyle.stroke
          ..strokeWidth = 0.8,
      );
    }
  }

  @override
  bool shouldRepaint(_Bubble old) => old.color != color || old.line != line;
}

bool isOwner(Auth auth) => (auth.me?.roles as List?)?.contains('owner') ?? false;

// --- the form, from the inputs schema ---

/// One field of a tool's form, as its schema property says (the web's
/// lib/forms.ts fieldTypeOf, in the app's few kinds).
class SchemaField {
  const SchemaField({
    required this.name,
    required this.label,
    required this.kind,
    required this.required,
    this.hint,
    this.choices = const [],
    this.prop = const {},
  });
  final String name;
  final String label;

  /// text, long, number, money, yes_no, choice, choices, scan (a code
  /// the phone reads, or typed: device fields D2), device, live (chosen from
  /// a list of an app's own system: business apps), other.
  final String kind;
  final bool required;
  final String? hint;
  final List<Object?> choices;
  final Map<String, dynamic> prop;
}

const _deviceKinds = {'location', 'photo', 'scan', 'signature'};

/// The fields of an inputs schema, in the form's order (x-form.order, then
/// as written); hidden ones left out.
List<SchemaField> schemaFields(Map<String, dynamic>? schema) {
  final props = (schema?['properties'] as Map?)?.cast<String, dynamic>() ?? const {};
  final required = ((schema?['required'] as List?) ?? const []).whereType<String>().toSet();
  final out = <SchemaField>[];
  for (final e in props.entries) {
    final p = (e.value as Map?)?.cast<String, dynamic>() ?? const <String, dynamic>{};
    final x = (p['x-form'] as Map?)?.cast<String, dynamic>() ?? const <String, dynamic>{};
    if (x['hidden'] == true) continue;
    final type = p['type'];
    final items = (p['items'] as Map?)?.cast<String, dynamic>();
    final kind = type == 'scan'
        ? 'scan'
        : _deviceKinds.contains(type)
        ? 'device'
        : type == 'boolean'
        ? 'yes_no'
        : type == 'array' && items?['enum'] is List
        ? 'choices'
        : p['choices'] is String
        ? 'live'
        : p['enum'] is List
        ? 'choice'
        : type == 'integer' || type == 'number'
        ? (x['unit'] == 'naira' ? 'money' : 'number')
        : type == 'object' || type == 'array'
        ? 'other'
        : x['widget'] == 'textarea'
        ? 'long'
        : 'text';
    final label = (x['label'] ?? p['title']) as String?;
    final words = e.key.replaceAll('_', ' ');
    out.add(
      SchemaField(
        name: e.key,
        label: label != null && label.isNotEmpty ? label : (words.isEmpty ? e.key : words[0].toUpperCase() + words.substring(1)),
        kind: kind,
        required: required.contains(e.key),
        hint: (x['help'] ?? p['description']) as String?,
        choices: kind == 'choices' ? (items!['enum'] as List) : (p['enum'] as List?) ?? const [],
        prop: p,
      ),
    );
  }
  int order(SchemaField f) => ((f.prop['x-form'] as Map?)?['order'] as num?)?.toInt() ?? 1 << 20;
  final at = {for (final (i, f) in out.indexed) f.name: i};
  out.sort((a, b) => order(a) != order(b) ? order(a) - order(b) : at[a.name]! - at[b.name]!);
  return out;
}

// --- saved things as a tool's inputs ---

/// What a Saved button can fill in a tool's form (made tools M1: "a tool's
/// input of a type a saved kind has … offers the person's and the
/// business's Saved objects of that kind"): its x-saved hint when it has
/// one, else its format, else the words of its name and label. Only a text
/// field is offered one (as web/src/lib/toolsaved.ts).
const toolSavedKinds = {'person', 'place', 'phone', 'email', 'bank_account', 'date'};

const _savedFormats = {'phone': 'phone', 'phone-ng': 'phone', 'tel': 'phone', 'email': 'email', 'date': 'date'};

final _savedWords = <(RegExp, String)>[
  (RegExp(r'\b(phone|tel|telephone|mobile|whatsapp)\b'), 'phone'),
  (RegExp(r'\b(e ?mail)\b'), 'email'),
  (RegExp(r'\b(account number|bank account|account no|nuban)\b'), 'bank_account'),
  (RegExp(r'\b(address|location|deliver to|delivery address|branch|place|site)\b'), 'place'),
  (RegExp(r'\b(date|day|due|birthday|deadline)\b'), 'date'),
  (RegExp(r'\b(customer|person|contact|recipient|client|supplier)\b'), 'person'),
];

/// The saved kind a field of a tool's form takes, or null.
String? toolSavedKind(SchemaField f) {
  if (f.kind != 'text' && f.kind != 'long') return null;
  final hint = f.prop['x-saved'];
  if (hint is String) return toolSavedKinds.contains(hint) ? hint : null;
  final format = f.prop['format'];
  if (format is String && format.isNotEmpty) return _savedFormats[format];
  final words = '${f.name} ${f.prop['title'] ?? f.label}'
      .replaceAllMapped(RegExp('([a-z])([A-Z])'), (m) => '${m[1]} ${m[2]}')
      .replaceAll(RegExp('[_-]+'), ' ')
      .toLowerCase();
  for (final (re, kind) in _savedWords) {
    if (re.hasMatch(words)) return kind;
  }
  return null;
}

/// What the Saved button of a field of [kind] says to a screen reader.
String _savedSemantics(String kind, String label) => switch (kind) {
  'person' => 'Pick a saved person for $label',
  'place' => 'Pick a saved place for $label',
  'phone' => 'Pick a saved phone number for $label',
  'email' => 'Pick a saved email for $label',
  'bank_account' => 'Fill $label from a saved bank account',
  _ => 'Pick a saved date for $label',
};

/// A saved thing of [kind] picked, as the words that fill a field: a
/// person's name, a place's address (fitted to [max]), a phone or an email
/// in full, an account's number once a passkey shows it, a date as
/// 2027-03-03. Null when none is picked or nothing can fill it.
Future<String?> pickSavedFor(BuildContext context, Auth auth, String kind, {int max = 300}) async {
  switch (kind) {
    case 'person':
      return (await pickSaved(context, auth, kind: 'person', title: 'Saved people'))?.title;
    case 'place':
      return (await pickSavedPlace(context, auth, max: max))?.address;
    case 'phone':
      return pickSavedPhone(context, auth);
    case 'email':
      bool shown(SavedObject x) {
        final e = (x.details.email ?? '').trim();
        return e.isNotEmpty && !e.contains('•');
      }
      return (await pickSaved(context, auth, kind: 'person', title: 'Saved emails', fits: shown))?.details.email?.trim();
    case 'bank_account':
      final a = await pickSavedAccount(context, auth);
      return a == null || a.number.isEmpty ? null : a.number;
    case 'date':
      return pickSavedDate(context, auth);
  }
  return null;
}

/// A value as a box shows it.
String _shown(Object? v) => switch (v) {
  null => '',
  num n when n == n.roundToDouble() => '${n.toInt()}',
  _ => '$v',
};

/// What a box is filled with: an amount as one is written, 4,500.
String _typed(String kind, Object? v) => kind == 'money' ? groupNaira(_shown(v)) : _shown(v);

/// The form's values, kept while the sheet is open: typed ones in boxes,
/// chosen ones as they are.
class FormValues {
  FormValues(this.fields, Map<String, dynamic> initial, {this.answers = false}) {
    for (final f in fields) {
      final v = initial[f.name];
      switch (f.kind) {
        case 'yes_no':
          picked[f.name] = v is bool || !answers ? v == true : null;
        case 'choice' || 'live':
          if (v != null) picked[f.name] = v;
        case 'choices':
          picked[f.name] = v is List ? [...v] : <Object?>[];
        case 'text' || 'long' || 'number' || 'money':
          boxes[f.name] = TextEditingController(text: _typed(f.kind, v));
        case 'scan':
          // A code read from the home screen comes as {text, format}.
          final text = v is Map ? '${v['text'] ?? ''}' : _shown(v);
          boxes[f.name] = TextEditingController(text: text);
          if (v is Map && v['format'] is String) scanned[f.name] = ScannedCode(text, v['format'] as String);
      }
    }
  }

  /// A scan field's code as the camera read it (its format); typed over,
  /// the code is the words typed.
  final scanned = <String, ScannedCode>{};

  /// A tool's location, photo and signature (build-plan-gaps H3): the
  /// location read at the tap (or a refusal), the photo taken with the
  /// camera, the signature drawn on the pad.
  final read = <String, Map<String, dynamic>>{};
  final photos = <String, ({List<int> bytes, String name})>{};
  final signed = <String, Signed>{};

  /// Why the phone would not say where it is, until it is asked again or
  /// they say they can't.
  final trouble = <String, PlaceProblem>{};

  /// Whether a device field holds an answer, a refusal included.
  bool answered(SchemaField f) => read.containsKey(f.name) || photos.containsKey(f.name) || signed.containsKey(f.name);

  /// Can't: a refusal is an answer (device fields §4).
  void cannot(SchemaField f) {
    photos.remove(f.name);
    signed.remove(f.name);
    trouble.remove(f.name);
    read[f.name] = {'state': 'refused', 'reason': 'I cannot answer this here'};
  }

  final List<SchemaField> fields;

  /// A company's form: yes or no is an answer of the person's, not taken as
  /// no until they turn it on.
  final bool answers;
  final boxes = <String, TextEditingController>{};
  final picked = <String, Object?>{};

  /// Values read from words (POST /v1/tools/{command}/read) into the
  /// fields they name; those that fit no field left out. The filled ones.
  List<SchemaField> fill(Map<String, dynamic> values) {
    final n = <SchemaField>[];
    for (final f in fields) {
      if (!values.containsKey(f.name)) continue;
      final v = values[f.name];
      switch (f.kind) {
        case 'yes_no':
          if (v is bool) {
            picked[f.name] = v;
            n.add(f);
          }
        case 'choice':
          final c = f.choices.where((c) => '$c' == '$v').firstOrNull;
          if (c != null) {
            picked[f.name] = c;
            n.add(f);
          }
        case 'choices':
          if (v is List) {
            picked[f.name] = [for (final c in f.choices) if (v.any((x) => '$x' == '$c')) c];
            n.add(f);
          }
        case 'text' || 'long' || 'number' || 'money' || 'scan':
          boxes[f.name]!.text = v is Map ? '${v['text'] ?? ''}' : _typed(f.kind, v);
          n.add(f);
      }
    }
    return n;
  }

  void dispose() {
    for (final b in boxes.values) {
      b.dispose();
    }
  }

  /// What is wrong with a field's value, in a few words; null when fine.
  String? problem(SchemaField f) {
    final box = boxes[f.name];
    if (box == null) return null;
    final s = box.text.trim();
    if (s.isEmpty) return null;
    if (f.kind == 'money' && nairaKobo(s) == null) return 'An amount in naira, like 4,500';
    if (f.kind == 'money' && f.prop['type'] == 'integer' && nairaKobo(s)! % 100 != 0) return 'Whole naira, without kobo';
    if (f.kind == 'number') {
      final n = num.tryParse(s.replaceAll(',', ''));
      if (n == null) return 'A number';
      if (f.prop['type'] == 'integer' && n != n.roundToDouble()) return 'A whole number';
    }
    // The form's own limits, in the unit it is typed in.
    if (f.kind == 'number' || f.kind == 'money') {
      final n = f.kind == 'money' ? (nairaKobo(s) ?? 0) / 100 : num.parse(s.replaceAll(',', ''));
      final at = f.kind == 'money' ? '₦' : '';
      if (f.prop['minimum'] case final num m when n < m) return '$at${_figure(m)} or more';
      if (f.prop['maximum'] case final num m when n > m) return '$at${_figure(m)} or less';
    } else if (f.kind == 'text' || f.kind == 'long') {
      final n = s.runes.length;
      if (f.prop['minLength'] case final num m when n < m) return 'At least $m letters or numbers';
      if (f.prop['maxLength'] case final num m when n > m) return 'At most $m letters or numbers';
      if (f.prop['format'] == 'email' && !RegExp(r'^[^\s@]+@[^\s@]+\.[^\s@]+$').hasMatch(s)) return 'An email address, like name@example.com';
    }
    return null;
  }

  /// A limit as it is said: 1,000,000.
  static String _figure(num m) {
    final s = m == m.roundToDouble() ? m.toInt().toString() : m.toString();
    return s.replaceFirstMapped(RegExp(r'\d+'), (x) => x[0]!.replaceAllMapped(RegExp(r'\B(?=(\d{3})+$)'), (_) => ','));
  }

  bool get ready => fields.every((f) {
    if (problem(f) != null) return false;
    if (!f.required) return true;
    return switch (f.kind) {
      'yes_no' => picked[f.name] != null,
      'other' => true,
      'device' => answered(f),
      'choice' || 'live' => picked[f.name] != null,
      'choices' => (picked[f.name] as List).isNotEmpty,
      _ => boxes[f.name]!.text.trim().isNotEmpty,
    };
  });

  /// The input the start sends: what was filled in, nothing for what was
  /// not; a device field as unavailable (the app asks it in a later part).
  Map<String, dynamic> input() {
    final out = <String, dynamic>{};
    for (final f in fields) {
      switch (f.kind) {
        case 'yes_no':
          if (picked[f.name] != null) out[f.name] = picked[f.name];
        case 'choice' || 'live':
          if (picked[f.name] != null) out[f.name] = picked[f.name];
        case 'choices':
          if ((picked[f.name] as List).isNotEmpty) out[f.name] = picked[f.name];
        case 'device':
          // A photo or a signature goes first, on its own (the sheet's
          // start); a location as read, or a refusal.
          if (read[f.name] case final v?) out[f.name] = v;
        case 'money':
          final k = nairaKobo(boxes[f.name]!.text.trim());
          if (k != null) out[f.name] = k % 100 == 0 ? k ~/ 100 : k / 100;
        case 'number':
          final n = num.tryParse(boxes[f.name]!.text.trim().replaceAll(',', ''));
          if (n != null) out[f.name] = f.prop['type'] == 'integer' ? n.toInt() : n;
        case 'text' || 'long':
          final s = boxes[f.name]!.text.trim();
          if (s.isNotEmpty) out[f.name] = s;
        case 'scan':
          final s = boxes[f.name]!.text.trim();
          final read = scanned[f.name];
          if (s.isNotEmpty) out[f.name] = read != null && read.text.trim() == s ? read.toJson() : s;
      }
    }
    return out;
  }
}

/// The tool's form: a field for each input, in a form group.
class SchemaForm extends StatelessWidget {
  const SchemaForm({super.key, required this.values, required this.onChanged, this.onSaved, this.onScan, this.onDevice, this.picking, this.busy = false, this.filled = const {}, this.live});

  /// A field chosen from a list of an app's own system: read and drawn there.
  final Widget Function(SchemaField f)? live;

  /// How many times words filled each field: its ground lights up then.
  final Map<String, int> filled;

  /// A location, photo or signature input pressed: the phone is asked
  /// now, after its why (build-plan-gaps H3).
  final void Function(SchemaField f)? onDevice;

  /// A scan field's Scan pressed: the camera reads its code.
  final void Function(SchemaField f)? onScan;
  final FormValues values;
  final VoidCallback onChanged;

  /// A field's Saved button pressed: the sheet picks and fills it.
  final void Function(SchemaField f, String kind)? onSaved;

  /// The field whose saved things are being read and picked from.
  final String? picking;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final fields = values.fields.where((f) => f.kind != 'other' && (f.kind != 'device' || onDevice != null) && (f.kind != 'live' || live != null)).toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [for (final f in fields) Padding(padding: const EdgeInsets.only(top: 13), child: _JustFilled(times: filled[f.name] ?? 0, child: _field(context, f)))],
    );
  }

  String _label(SchemaField f) => f.required || (f.kind == 'yes_no' && !values.answers) ? f.label : '${f.label} (optional)';

  /// A location, a photo or a signature (build-plan-gaps H3), asked as a
  /// form step's are: its why until it is answered, then what it holds;
  /// the phone asked only at the tap; Can't is an answer.
  Widget _device(SchemaField f) {
    final kind = f.prop['type'] as String? ?? '';
    final got = values.read[f.name];
    final cant = got?['state'] != null;
    final photo = values.photos[f.name];
    final sign = values.signed[f.name];
    final trouble = values.trouble[f.name];
    final why = f.prop['why'] is String && (f.prop['why'] as String).isNotEmpty ? '${(f.prop['why'] as String)[0].toUpperCase()}${(f.prop['why'] as String).substring(1)}' : f.hint ?? '';
    final read = got != null && !cant;
    final settings = trouble == PlaceProblem.refusedForever || trouble == PlaceProblem.off;
    final (String act, String icon, String answered, String line) = switch (kind) {
      'location' => (
        read ? 'Read it again' : (trouble != null ? 'Try again' : 'Use my location'),
        'b-pin',
        read ? 'Read by your phone' : '',
        read && got['accuracy_m'] != null ? 'To within ${got['accuracy_m']} m' : '',
      ),
      'photo' => (photo != null ? 'Take it again' : 'Take a photo', 'b-camera', photo != null ? 'Taken with your camera' : '', photo != null ? 'Just now' : ''),
      _ => (
        sign != null ? 'Sign again' : 'Sign on the screen',
        'b-note',
        sign != null ? (sign.name != null ? 'Signed by ${sign.name}' : 'Signed on this phone') : '',
        sign != null ? 'Just now' : '',
      ),
    };
    return TkPhoneAsks(
      label: _label(f),
      icon: icon,
      act: act,
      why: why,
      answered: answered,
      line: trouble != null ? placeProblemWords(trouble) : line,
      picture: photo != null
          ? TkMadePicture(tkShot(photo.bytes), says: 'The photo you took')
          : (sign != null ? TkMadePicture(MemoryImage(sign.png), says: 'The signature', paper: true) : null),
      cant: cant && trouble == null,
      trouble: trouble == null ? '' : 'Your phone would not say where it is',
      fix: settings ? 'Turn it on in Settings' : null,
      onFix: settings ? () => formPlaceFinder.openSettings(trouble!) : null,
      onAct: busy || onDevice == null ? null : () => onDevice!(f),
      onCant: busy
          ? null
          : () {
              values.cannot(f);
              onChanged();
            },
    );
  }

  Widget _field(BuildContext context, SchemaField f) {
    switch (f.kind) {
      case 'live':
        return live!(f);
      case 'yes_no' when values.answers:
        final on = values.picked[f.name];
        return TkKitField(
          label: _label(f),
          hint: f.hint,
          field: false,
          child: TkSlipBoxes<bool>(
            label: f.label,
            choices: const [(true, 'Yes'), (false, 'No')],
            on: (v) => v == on,
            onPick: (v) {
              values.picked[f.name] = v == on && !f.required ? null : v;
              onChanged();
            },
          ),
        );
      case 'yes_no':
        return TkYesNo(
          f.label,
          on: values.picked[f.name] == true,
          onChanged: (v) {
            values.picked[f.name] = v;
            onChanged();
          },
        );
      case 'choice':
        final on = values.picked[f.name];
        if (f.choices.length <= 3 && f.choices.every((c) => '$c'.length <= 12)) {
          return TkKitField(
            label: _label(f),
            hint: f.hint,
            field: false,
            child: TkSlipBoxes<Object?>(
              label: f.label,
              choices: [for (final c in f.choices) (c, '$c')],
              on: (v) => v == on,
              onPick: (v) {
                // Ticked again, one it can do without is unticked.
                values.picked[f.name] = v == on && !f.required ? null : v;
                onChanged();
              },
            ),
          );
        }
        return TkKitField(
          label: _label(f),
          hint: f.hint,
          field: false,
          child: TkPickBox(
            label: f.label,
            shown: on == null ? 'Choose…' : '$on',
            empty: on == null,
            onTap: () async {
              final got = await pickOneOf(context, open: true, title: f.label, value: on == null ? null : '$on', choices: [for (final c in f.choices) ('$c', '$c', '')]);
              if (got == null) return;
              values.picked[f.name] = f.choices.firstWhere((c) => '$c' == got, orElse: () => got);
              onChanged();
            },
          ),
        );
      case 'device':
        return _device(f);
      case 'scan':
        final read = values.scanned[f.name];
        final typed = values.boxes[f.name]!.text.trim();
        return TkKitField(
          label: _label(f),
          hint: read != null && read.text.trim() == typed ? 'Read by the camera: ${aFormat(read.format)}' : (f.hint ?? f.prop['why'] as String?),
          child: TkTextBox(
            controller: values.boxes[f.name]!,
            max: 2000,
            voice: false,
            end: onScan == null ? null : TkInWords(label: 'Scan', icon: 'b-qr', worded: true, size: 15.5, semantics: 'Scan ${f.label}', onTap: busy ? null : () => onScan!(f)),
          ),
        );
      case 'choices':
        final on = values.picked[f.name] as List;
        return TkKitField(
          label: _label(f),
          hint: f.hint,
          field: false,
          child: TkSlipBoxes<Object?>(
            label: f.label,
            several: true,
            choices: [for (final c in f.choices) (c, '$c')],
            on: on.contains,
            onPick: (c) {
              on.contains(c) ? on.remove(c) : on.add(c);
              onChanged();
            },
          ),
        );
    }
    // A date is picked, where no saved one is offered for it.
    if (onSaved == null && f.kind == 'text' && f.prop['format'] == 'date') {
      final typed = values.boxes[f.name]!;
      return TkKitField(
        label: _label(f),
        hint: f.hint,
        field: false,
        // One it can do without is taken back.
        under: f.required || typed.text.isEmpty
            ? null
            : TkWordsLine(
                TkInWords(
                  label: 'Clear',
                  semantics: 'Clear ${f.label}',
                  size: 15.5,
                  quiet: true,
                  onTap: () {
                    typed.clear();
                    onChanged();
                  },
                ),
              ),
        child: TkPickBox(
          label: f.label,
          shown: typed.text.isEmpty ? 'Pick a date' : savedDateWords(typed.text),
          empty: typed.text.isEmpty,
          icon: 'b-calendar',
          onTap: () async {
            final now = DateTime.now();
            final first = DateTime(now.year - 100), last = DateTime(now.year + 50);
            final had = DateTime.tryParse(typed.text);
            final d = await showDatePicker(context: context, initialDate: had == null || had.isBefore(first) || had.isAfter(last) ? now : had, firstDate: first, lastDate: last);
            if (d == null) return;
            typed.text = '${d.year}-${'${d.month}'.padLeft(2, '0')}-${'${d.day}'.padLeft(2, '0')}';
            onChanged();
          },
        ),
      );
    }
    final saved = onSaved == null ? null : toolSavedKind(f);
    final box = TkTextBox(
      controller: values.boxes[f.name]!,
      lines: f.kind == 'long' ? 3 : 1,
      money: f.kind == 'money',
      // The first amount is what the tool is about.
      figure: f.kind == 'money' && f == values.fields.where((x) => x.kind == 'money').first ? 27 : null,
      hint: f.kind == 'money' ? '0' : (f.required ? null : 'None'),
      end: saved == null
          ? null
          : SavedButton(
              semantics: _savedSemantics(saved, f.label),
              picking: picking == f.name,
              busy: busy || (picking != null && picking != f.name),
              onPressed: () => onSaved!(f, saved),
            ),
      signed: f.kind == 'number',
      prefix: f.kind == 'money' ? '₦' : null,
      phone: f.prop['format'] == 'phone-ng',
      email: f.prop['format'] == 'email',
      max: f.kind == 'long' ? 2000 : 300,
    );
    return TkKitField(label: _label(f), hint: f.hint, error: values.problem(f), child: box);
  }
}

/// A field words were just read into: a highlighter's stroke over it that
/// fades, so the eye finds what to check.
class _JustFilled extends StatefulWidget {
  const _JustFilled({required this.times, required this.child});
  final int times;
  final Widget child;

  @override
  State<_JustFilled> createState() => _JustFilledState();
}

class _JustFilledState extends State<_JustFilled> with SingleTickerProviderStateMixin {
  late final AnimationController _on = AnimationController(vsync: this, duration: const Duration(milliseconds: 1500), value: 1);

  @override
  void didUpdateWidget(_JustFilled old) {
    super.didUpdateWidget(old);
    if (widget.times > old.times && !tkStill(context)) _on.forward(from: 0);
  }

  @override
  void dispose() {
    _on.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => CustomPaint(painter: _Filled(_on, TkTrayLook.of(context).held), child: widget.child);
}

class _Filled extends CustomPainter {
  _Filled(this.on, this.color) : super(repaint: on);
  final Animation<double> on;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final v = on.value;
    if (v >= 1) return;
    // Drawn along in the first fifth, gone by the end.
    final along = Tk.easeOut.transform((v / 0.22).clamp(0.0, 1.0));
    final left = 1 - ((v - 0.4) / 0.6).clamp(0.0, 1.0);
    canvas.drawRRect(RRect.fromRectAndRadius(Rect.fromLTWH(-8, -4, (size.width + 16) * along, size.height + 6), const Radius.circular(9)), Paint()..color = color.withValues(alpha: color.a * left));
  }

  @override
  bool shouldRepaint(_Filled old) => old.color != color || old.on != on;
}

// --- the sheet ---

/// A tool started: its run, and the values as the server read them (the
/// echo, or the summary said Yes to).
typedef MadeStarted = ({String run, List<(String, String)> values});

/// Opens a tool's sheet; it closes with the run it started, or nothing.
/// [initial] fills its form (a button on an answer, with its inputs), and
/// [button] is that button's token, sent with the start.
Future<MadeStarted?> showMadeToolSheet(
  BuildContext context, {
  required Auth auth,
  required MadeTool tool,
  Map<String, dynamic> initial = const {},
  String? words,
  String? button,
  ValueChanged<bool>? onAlwaysAsk,
}) => showTkOpenSheet<MadeStarted>(context, (_) => MadeToolSheet(auth: auth, tool: tool, initial: initial, words: words, button: button, onAlwaysAsk: onAlwaysAsk));

class MadeToolSheet extends StatefulWidget {
  const MadeToolSheet({super.key, required this.auth, required this.tool, this.initial = const {}, this.words, this.button, this.onAlwaysAsk});
  final Auth auth;
  final MadeTool tool;
  final Map<String, dynamic> initial;

  /// Words typed after its command ("/expense 4500 diesel"): read into the
  /// form when it opens (POST /v1/tools/{command}/read), nothing started.
  final String? words;

  /// The button pressed to open it (its token): the start carries it, so a
  /// once button is spent by the run it starts (the confirm keeps it).
  final String? button;

  /// An owner switched "Always ask before it runs".
  final ValueChanged<bool>? onAlwaysAsk;

  @override
  State<MadeToolSheet> createState() => _MadeToolSheetState();
}

class _MadeToolSheetState extends State<MadeToolSheet> with TkSending {
  late final _values = FormValues(schemaFields(widget.tool.inputs), widget.initial);
  late bool _alwaysAsk = widget.tool.alwaysAsk;
  bool _saving = false;

  /// The values that do not fit (422), as the server said them.
  List<String>? _problems;

  /// Waiting for Yes: the start's answer, and the input it was for.
  ToolStart? _confirm;
  Map<String, dynamic>? _sent;

  /// One key for the start, so a start sent twice runs once.
  final _key = 'app-tool-${DateTime.now().microsecondsSinceEpoch}';

  /// Fill from words: its box, whether it is being read, and what the
  /// reading said (how many filled, and what could not be read).
  late final _words = TextEditingController(text: widget.words ?? '');
  bool _reading = false;
  String? _readSaid;
  List<String> _readNotes = const [];
  final _filled = <String, int>{};

  /// The field whose saved things are being picked from.
  String? _picking;

  @override
  void initState() {
    super.initState();
    for (final b in _values.boxes.values) {
      b.addListener(() => setState(() {}));
    }
    _words.addListener(() => setState(() {}));
    if ((widget.words ?? '').trim().isNotEmpty) _read();
  }

  @override
  void dispose() {
    _values.dispose();
    _words.dispose();
    super.dispose();
  }

  /// The words in the box read into the form: the values only fill it;
  /// its own Run it or Next starts anything.
  Future<void> _read() async {
    final words = String.fromCharCodes(_words.text.trim().runes.take(300));
    if (words.isEmpty || _reading) return;
    setState(() => (_reading = true, _readSaid = null, _readNotes = const []));
    try {
      final r = await widget.auth.api.readTool(command: widget.tool.command, body: ReadToolRequest(text: words));
      if (!mounted) return;
      final got = _values.fill(r.values);
      final n = [for (final f in got) f.label];
      setState(() {
        for (final f in got) {
          _filled[f.name] = (_filled[f.name] ?? 0) + 1;
        }
        _readNotes = r.notes;
        _readSaid = n.isEmpty
            ? (r.notes.isEmpty ? 'Nothing in those words fits its fields. Fill them in below.' : null)
            : 'Filled: ${n.join(', ')}. Check ${n.length == 1 ? 'it' : 'them'} before you go on.';
      });
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _readSaid = e is ApiError && e.status == 429 ? 'Too many at once. Wait a moment and try again.' : errorWords(e));
    } finally {
      if (mounted) setState(() => _reading = false);
    }
  }

  /// A field's Saved button: one of the person's or the business's saved
  /// things of its kind, picked, fills it.
  Future<void> _fromSaved(SchemaField f, String kind) async {
    if (_picking != null) return;
    setState(() => _picking = f.name);
    try {
      final max = (f.prop['maxLength'] as num?)?.toInt() ?? 300;
      final v = await pickSavedFor(context, widget.auth, kind, max: max);
      if (v != null && v.isNotEmpty && mounted) _values.boxes[f.name]?.text = v.length > max ? v.substring(0, max) : v;
    } finally {
      if (mounted) setState(() => _picking = null);
    }
  }

  /// A scan field's Scan: the camera reads its code at the tap, after the
  /// input's why (device fields D2).
  Future<void> _scanInto(SchemaField f) async {
    final got = await codeScanner.scanOne(
      context,
      title: f.label,
      why: f.prop['why'] as String?,
      formats: (f.prop['formats'] as List?)?.whereType<String>().toList(),
      allowTyped: f.prop['allow_typed'] != false,
      backLabel: 'Back to ${widget.tool.name}',
    );
    if (got == null || !mounted) return;
    setState(() {
      _values.scanned[f.name] = got;
      _values.boxes[f.name]?.text = got.text;
    });
  }

  /// A location, a photo or a signature input (build-plan-gaps H3): the
  /// phone asked now, at the tap, after the input's why, as a form step's
  /// are (form_request.dart): the location once, the camera (never the
  /// gallery), the pad.
  Future<void> _askDevice(SchemaField f) async {
    final kind = f.prop['type'];
    final why = f.prop['why'] as String?;
    if (kind == 'location') {
      try {
        final at = await formPlaceFinder.here();
        if (!mounted) return;
        final now = DateTime.now().toUtc().toIso8601String().split('.').first;
        _values.trouble.remove(f.name);
        setState(() => _values.read[f.name] = {'lat': at.lat, 'lng': at.lng, 'accuracy_m': ?at.accuracy?.round(), 'at': '${now}Z', 'fix': 'gps'});
      } on PlaceRefused catch (e) {
        if (!mounted) return;
        _values.trouble[f.name] = e.problem;
        setState(
          () => _values.read[f.name] = e.problem == PlaceProblem.refused || e.problem == PlaceProblem.refusedForever
              ? {'state': 'refused', 'reason': 'the phone was not allowed to read where I am'}
              : {'state': 'unavailable', 'reason': 'the phone could not read where I am'},
        );
      }
      return;
    }
    if (kind == 'photo') {
      final p = await takeFormPhoto();
      if (p == null || !mounted) return;
      setState(() => (_values.photos[f.name] = p, _values.read.remove(f.name)));
      return;
    }
    final got = await signOnScreen(context, title: f.label, why: why, askName: f.prop['ask_name'] == true, backLabel: 'Back to ${widget.tool.name}');
    if (got == null || !mounted) return;
    setState(() => (_values.signed[f.name] = got, _values.read.remove(f.name)));
  }

  /// The photos and signatures sent first, each held for this tool's
  /// input (POST /v1/tools/{command}/files), and named by their id.
  Future<void> _sendFiles(Map<String, dynamic> input) async {
    final path = '/v1/tools/${Uri.encodeComponent(widget.tool.command)}/files';
    for (final e in _values.photos.entries) {
      final r = await widget.auth.transport.uploadFiles(path, files: [(field: e.key, bytes: e.value.bytes, filename: 'photo.jpg', type: 'image/jpeg')], fields: {'app': 'app'});
      input[e.key] = {'file': HoldToolFileResponse.fromJson(r! as Map<String, dynamic>).file.id};
    }
    for (final e in _values.signed.entries) {
      final r = await widget.auth.transport.uploadFiles(path, files: [(field: e.key, bytes: e.value.png, filename: 'signature.png', type: 'image/png')], fields: {'app': 'app'});
      input[e.key] = {'file': HoldToolFileResponse.fromJson(r! as Map<String, dynamic>).file.id, 'signed_by': ?e.value.name};
    }
  }

  bool get _asks => _alwaysAsk || widget.tool.care.level != 'answers';

  /// Started: the sheet shuts, unless it was put away meanwhile (who opened
  /// it is told all the same: [keeping]).
  MadeStarted _done(String run, List<ToolStartValuesItem> values) {
    final started = (run: run, values: [for (final v in values) (v.label, v.value)]);
    if (mounted && (ModalRoute.of(context)?.isCurrent ?? true)) Navigator.of(context).pop<MadeStarted>(started);
    return started;
  }

  /// Said in plain words, as a toast; a values problem stays on the form.
  void _refused(Object e) {
    if (!mounted) return;
    if (e is ApiError && e.status == 422) {
      final p = ((e.body['problems'] as List?) ?? const []).whereType<String>().toList();
      setState(() => _problems = p.isEmpty ? [e.message] : p);
      return;
    }
    final words = switch (e) {
      ApiError(status: 403) => 'This tool isn’t yours to use. ${_sentence(e.message)}'.trim(),
      ApiError(status: 404) => 'That tool is no longer here. ${_sentence(e.message)}'.trim(),
      ApiError(status: 429) => 'The business has used its runs for now. ${_sentence(e.message)}'.trim(),
      ApiError(status: 409) => _sentence(e.message),
      _ => errorWords(e),
    };
    showTkToast(context, words, error: true);
  }

  Future<void> _start() async {
    setState(() => (busy = true, _problems = null, error = null));
    final input = _values.input();
    try {
      final s = await keeping<Object>(() async {
        await _sendFiles(input);
        final s = await widget.auth.api.startTool(
          command: widget.tool.command,
          body: StartToolRequest(input: input, button: widget.button),
          idempotencyKey: _key,
        );
        return s.runId != null && s.confirm == null ? _done(s.runId!, s.values) : s;
      }());
      if (mounted && s is ToolStart) setState(() => (_confirm = s, _sent = input));
    } on Object catch (e) {
      _refused(e);
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  /// Yes: the same values, once; a tool that moves money with the phone's
  /// passkey for this tool alone (tool.start on tool:`<command>`).
  Future<void> _yes() async {
    final c = _confirm!;
    setState(() => (busy = true, error = null));
    try {
      Map<String, dynamic>? passkey;
      if (c.care == 'step_up') {
        final can = await passkeys.available();
        if (!mounted) return;
        if (!can) {
          setState(
            () => error =
                'This tool moves money, so it takes your passkey, and this phone cannot use one. Run it from a phone or computer that has your passkey.',
          );
          return;
        }
        passkey = await passkeyProof(widget.auth, 'tool.start', 'tool:${widget.tool.command}');
        // Put away while the passkey was asked for: not run.
        if (!mounted) return;
      }
      await keeping(() async {
        final r = await widget.auth.api.confirmTool(
          command: widget.tool.command,
          body: ConfirmToolRequest(confirm: c.confirm!, input: _sent, passkey: passkey),
        );
        return _done(r.runId, c.values);
      }());
    } on PasskeyCancelled {
      // Closed the phone's passkey sheet: it waits for Yes.
    } on ApiError catch (e) {
      if (e.status == 409 || (e.status == 404 && e.message.contains('confirmation'))) {
        // Gone or changed: back to the form, to start again.
        if (mounted) setState(() => _confirm = null);
        _refused(e);
      } else if (e.status == 403 && e.body['step_up'] != null) {
        if (mounted) setState(() => error = _sentence(e.message));
      } else {
        _refused(e);
      }
    } on Object catch (e) {
      _refused(e);
    } finally {
      if (mounted) setState(() => busy = false);
    }
  }

  Future<void> _setAlwaysAsk(bool on) async {
    setState(() => (_alwaysAsk = on, _saving = true));
    try {
      await widget.auth.api.setToolSettings(
        command: widget.tool.command,
        body: SetToolSettingsRequest(alwaysAsk: on),
      );
      widget.onAlwaysAsk?.call(on);
      if (mounted) showTkToast(context, on ? '${widget.tool.name} asks before it runs' : '${widget.tool.name} runs as its steps say');
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _alwaysAsk = !on);
      showTkToast(context, e is ApiError && e.status == 403 ? 'Only an owner changes this.' : 'Not saved. ${errorWords(e)}', error: true);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) => TkAppLook(child: TkOpen(child: Builder(builder: (context) => _confirm != null ? _summary(context) : _form(context))));

  /// Large text, a short phone or the keyboard up: the strips would leave the
  /// fields no room, so only the answers stay in sight.
  bool _short(BuildContext context) => MediaQuery.textScalerOf(context).scale(10) > 13 || MediaQuery.sizeOf(context).height < 640 || KeyboardRoom.up(context);

  Widget _form(BuildContext context) {
    final t = TkTheme.tokens(context);
    final shown = _values.fields.where((f) => f.kind != 'other');
    final typed = shown.where((f) => f.kind != 'device');
    final always = isOwner(widget.auth) ? _always(context) : null;
    final short = _short(context);
    return TkPaperSheet(
      title: widget.tool.name,
      over: '/${widget.tool.command}',
      strips: [
        if (always != null && !short) TkPaperStrip(child: always),
        TkPaperStrip(
          answers: true,
          child: TkBoxesWait(onTap: busy || !_values.ready ? null : _start, builder: (go) => TkSlipAnswers([slipAnswer(busy ? 'Starting…' : (_asks ? 'Next' : 'Run it'), go)], size: 16.5)),
        ),
      ],
      children: [
        if (typed.isNotEmpty) ...[
          _note(context),
          TkSlipGrow(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (_readSaid != null)
                  Padding(
                    padding: const EdgeInsets.only(top: 10),
                    child: Semantics(liveRegion: true, child: Text(_readSaid!, style: tkText(size: 14.5, lineHeight: 1.42, color: t.muted))),
                  ),
                for (final n in _readNotes)
                  Padding(
                    padding: const EdgeInsets.only(top: 6),
                    child: Text(n, style: tkText(size: 14.5, weight: 550, lineHeight: 1.42, color: t.text)),
                  ),
              ],
            ),
          ),
        ],
        if (shown.isNotEmpty)
          SchemaForm(values: _values, onChanged: () => setState(() {}), onSaved: _fromSaved, onScan: _scanInto, onDevice: _askDevice, picking: _picking, busy: busy, filled: _filled)
        else
          Padding(
            padding: const EdgeInsets.only(top: 6),
            child: Text(widget.tool.about.isEmpty ? 'It needs nothing from you.' : widget.tool.about, style: tkText(size: 16, lineHeight: 1.45, color: t.text)),
          ),
        TkSlipGrow(
          child: _problems == null
              ? const SizedBox(width: double.infinity)
              : Padding(padding: const EdgeInsets.only(top: 14), child: TkSlipSays('b-alert', 'Check these\n${_problems!.map(_sentence).join('\n')}', ink: TkPaperLook.of(context).bad, live: true, size: 15)),
        ),
        if (always != null && short) Padding(padding: const EdgeInsets.only(top: 20), child: always),
      ],
    );
  }

  /// The words it can be filled in from, on a yellow note.
  Widget _note(BuildContext context) {
    final look = TkPaperLook.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 5),
      child: TkTheme.recolour(
        context,
        (t) => t.copyWith(text: look.noteInk, muted: look.noteInk.withValues(alpha: 0.78)),
        TkSlipNote(
          askew: false,
          child: TkKitField(
            label: 'Fill from words',
            child: TkTextBox(
              controller: _words,
              bare: true,
              max: 300,
              hint: 'Say it as you would in the chat',
              end: TkInWords(
                label: _reading ? 'Reading…' : 'Fill',
                semantics: 'Fill the form from these words',
                size: 16.5,
                onTap: _reading || _words.text.trim().isEmpty ? null : _read,
              ),
            ),
          ),
        ),
      ),
    );
  }

  /// An owner's switch.
  Widget _always(BuildContext context) {
    final t = TkTheme.tokens(context);
    final own = widget.tool.care.level == 'answers';
    return Row(
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // Said by the switch.
              ExcludeSemantics(child: Text('Always ask before it runs', style: tkText(size: 16, weight: 580, lineHeight: 1.35, color: t.text))),
              Text(own ? 'It only reads, so it runs at once' : 'It asks: its steps change things', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ),
        const SizedBox(width: 14),
        TkSwitch(label: 'Always ask before it runs', on: _alwaysAsk || !own, onChanged: _saving || !own ? null : _setAlwaysAsk),
      ],
    );
  }

  Widget _summary(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = _confirm!;
    final money = c.care == 'step_up';
    final because = widget.tool.care.because ?? const [];
    // An amount reads as one: the first large, the rest on their lines.
    final amounts = {for (final f in _values.fields) if (f.kind == 'money') f.label};
    String said(String label, String value) => amounts.contains(label) ? switch (nairaKobo(value)) { final int k => naira(k), _ => value } : value;
    final top = c.values.where((v) => amounts.contains(v.label) && nairaKobo(v.value) != null).firstOrNull;
    final why = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Why it asks', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
        const SizedBox(height: 3),
        // The steps that make it ask, not all it does.
        for (final b in because) _reason(context, _runIcon(b), _willRun(b)),
        if (money)
          _reason(context, 'b-warn', 'It moves money out of the business', 'Your passkey is asked for before it runs.', TkPaperLook.of(context).warn)
        else if (because.isEmpty)
          _reason(context, 'b-shield', 'An owner chose that it always asks before it runs.')
        else
          _reason(context, 'b-shield', 'It runs only when you say yes', 'Its steps change things.'),
      ],
    );
    final short = _short(context) || because.length > 3;
    return TkPaperSheet(
      face: 1,
      title: widget.tool.name,
      over: money ? 'Check it, then confirm with your passkey' : 'Check it before it runs',
      strips: [
        if (!short) TkPaperStrip(child: why),
        TkPaperStrip(
          answers: true,
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSlipGrow(
                child: error == null
                    ? const SizedBox(width: double.infinity)
                    : Padding(padding: const EdgeInsets.fromLTRB(0, 8, 0, 4), child: TkSlipSays('b-alert', 'Not started. ${error!}', ink: TkPaperLook.of(context).bad, live: true)),
              ),
              TkSlipAnswers([
                slipAnswer('Change', busy ? null : () => setState(() => _confirm = null), quiet: true),
                slipAnswer(busy ? 'Starting…' : (money ? 'Yes, with passkey' : 'Yes, run it'), busy ? null : _yes, icon: money && !busy ? 'b-key' : null),
              ], size: 16.5),
            ],
          ),
        ),
      ],
      children: [
        if (top != null)
          Padding(
            padding: const EdgeInsets.only(top: 6, bottom: 4),
            child: MergeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Text(top.label, style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
                  Align(alignment: Alignment.centerLeft, child: FittedBox(fit: BoxFit.scaleDown, child: Text(naira(nairaKobo(top.value)!), maxLines: 1, style: tkOpenFigure(size: 27, color: t.text)))),
                ],
              ),
            ),
          ),
        for (final v in c.values)
          if (v != top)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 5),
              child: MergeSemantics(
                child: TkSlipDots(
                  TextSpan(text: v.label, style: tkText(size: 15.5, lineHeight: 1.35, color: t.muted)),
                  TextSpan(text: said(v.label, v.value), style: tkText(size: 15.5, weight: 620, lineHeight: 1.35, color: t.text)),
                ),
              ),
            ),
        if (c.values.isEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text('It needs nothing from you.', style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
        if (short) Padding(padding: const EdgeInsets.only(top: 18), child: why),
      ],
    );
  }

  Widget _reason(BuildContext context, String icon, String words, [String under = '', Color? ink]) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: MergeSemantics(
        child: Row(
          children: [
            SizedBox(width: 24, child: Center(child: ExcludeSemantics(child: TkIcon(icon, size: 22, stroke: 1.7, color: ink ?? t.muted)))),
            const SizedBox(width: 13),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(words, style: tkText(size: 16, lineHeight: 1.35, color: t.text)),
                  if (under.isNotEmpty) Text(under, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// A step that asks, as what it does: "It adds a row to Expenses" is "Adds
/// a row to Expenses".
String _willRun(String because) {
  final w = because.trim().replaceFirst(RegExp(r'^it (?=[a-z])', caseSensitive: false), '').replaceFirst(RegExp(r'\.$'), '');
  return w.isEmpty ? w : w[0].toUpperCase() + w.substring(1);
}

String _runIcon(String because) {
  final w = because.toLowerCase();
  if (RegExp(r'\bpays?\b|\bmoney\b|\btransfer|\bbank\b|\brefund').hasMatch(w)) return 'b-bank';
  if (RegExp(r'\brow\b|\btable\b|\brecord').hasMatch(w)) return 'b-table';
  if (RegExp(r'\bmessage|\btells?\b|\bsends?\b|\bemail|\bwhatsapp|\bsms\b').hasMatch(w)) return 'b-send';
  return 'b-bolt';
}

/// The server's words as a sentence: a capital, a full stop.
String _sentence(String s) {
  final w = s.trim();
  if (w.isEmpty) return w;
  final up = w[0].toUpperCase() + w.substring(1);
  return RegExp(r'[.!?]$').hasMatch(up) ? up : '$up.';
}

// --- the runs and their answers ---

/// A tool's run started from here, and its answer as last read.
class MadeRun {
  MadeRun({required this.id, required this.command, required this.name, required this.values, required this.at, this.answer});

  final String id;
  final String command;
  final String name;
  final List<(String, String)> values;
  final DateTime at;
  ToolAnswer? answer;

  /// Read once and not found (not this person's, or gone).
  bool lost = false;

  /// Buttons pressed that work once.
  final pressed = <String>{};

  /// Still going: read again later.
  bool get going => !lost && (answer == null || const {'running', 'queued', 'waiting', 'pending'}.contains(answer!.status));

  Map<String, dynamic> toJson() => {
    'id': id,
    'command': command,
    'name': name,
    'values': [
      for (final v in values) [v.$1, v.$2],
    ],
    'at': at.toUtc().toIso8601String(),
    if (answer != null && !going) 'answer': answer!.toJson(),
  };

  static MadeRun? fromJson(Object? j) {
    if (j is! Map) return null;
    try {
      return MadeRun(
        id: j['id'] as String,
        command: j['command'] as String,
        name: j['name'] as String,
        values: [for (final v in (j['values'] as List)) ('${(v as List)[0]}', '${v[1]}')],
        at: DateTime.parse(j['at'] as String),
        answer: j['answer'] is Map ? ToolAnswer.fromJson((j['answer'] as Map).cast<String, dynamic>()) : null,
      );
    } on Object {
      return null;
    }
  }
}

/// What a person ran here, kept while the app runs (and on the phone, when
/// it keeps the conversation), each read again gently until it ends.
final _kept = Expando<List<MadeRun>>();

class MadeRuns extends ChangeNotifier {
  MadeRuns(this.auth, {DateTime Function()? now}) : _now = now ?? DateTime.now, runs = _kept[auth.thisSession] ??= _restore(auth) {
    for (final r in runs.where((r) => r.going)) {
      unawaited(_read(r));
    }
  }

  static List<MadeRun> _restore(Auth auth) {
    try {
      final j = auth.local?.read('taskiem_tool_runs');
      if (j is List) return j.map(MadeRun.fromJson).whereType<MadeRun>().toList();
    } on Object {
      // Kept by an older app: the conversation stands without them.
    }
    return <MadeRun>[];
  }

  final Auth auth;
  final DateTime Function() _now;
  final List<MadeRun> runs;
  final _timers = <String, Timer>{};
  bool _disposed = false;

  void add(MadeRun r) {
    runs.add(r);
    if (runs.length > 30) runs.removeAt(0);
    _keep();
    _changed();
    unawaited(_read(r));
  }

  void _keep() {
    // Another business's session by now: these are not its.
    if (!identical(_kept[auth.thisSession], runs)) return;
    try {
      auth.local?.write('taskiem_tool_runs', [for (final r in runs) r.toJson()]);
    } on Object {
      // Kept only while the app runs.
    }
  }

  /// Gently: every second and a half at first, every four seconds after
  /// ten, every fifteen after a minute; a run waiting on a person, every
  /// thirty.
  Duration _after(MadeRun r) {
    final s = _now().difference(r.at).inSeconds;
    if (r.answer?.status == 'waiting') return const Duration(seconds: 30);
    if (s < 10) return const Duration(milliseconds: 1500);
    if (s < 60) return const Duration(seconds: 4);
    return const Duration(seconds: 15);
  }

  Future<void> _read(MadeRun r) async {
    _timers.remove(r.id)?.cancel();
    if (_disposed) return;
    try {
      r.answer = await auth.api.getRunAnswer(run: r.id);
    } on ApiError catch (e) {
      if (e.status == 404 || e.status == 403) r.lost = true;
    } on Object {
      // Offline: read again later.
    }
    if (_disposed) return;
    if (!r.going) _keep();
    _changed();
    if (r.going) _timers[r.id] = Timer(_after(r), () => _read(r));
  }

  void pressed(MadeRun r, String key) {
    r.pressed.add(key);
    _changed();
  }

  void _changed() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    for (final t in _timers.values) {
      t.cancel();
    }
    _timers.clear();
    super.dispose();
  }
}

/// The run's answer as the chat message the server also keeps for it
/// (api/tools_chat.go toolAnswerWords): how its copy in the history is
/// known, so it is not shown twice.
String? answerWords(ToolAnswer a) {
  switch (a.type) {
    case 'text':
      return a.text;
    case 'card':
      final lines = ['*${a.title ?? ''}*${(a.ref ?? '').isNotEmpty ? ' · ${a.ref}' : ''}'];
      if ((a.state?.text ?? '').isNotEmpty) lines.add(a.state!.text);
      for (final l in a.lines ?? const <ToolAnswerLinesItem>[]) {
        lines.add('${l.label}: ${l.value}');
      }
      return lines.join('\n');
    case 'list':
      final rows = a.rows ?? const [];
      if (rows.isEmpty) return null;
      final first = '• ${rows.first.title}${(rows.first.sub ?? '').isNotEmpty ? ' · ${rows.first.sub}' : ''}';
      return (a.title ?? '').isNotEmpty ? '*${a.title}*\n$first' : first;
  }
  return null;
}

/// Whether a message of Taskiem's is the history's copy of [r]'s answer or
/// outcome: its link to the run, or its words.
bool isAnswerCopy(MadeRun r, String text, DateTime at) {
  if (at.isBefore(r.at.subtract(const Duration(minutes: 1)))) return false;
  if (text.contains('/runs/${r.id}')) return true;
  final a = r.answer;
  if (a == null || r.going) return false;
  final w = answerWords(a);
  if (w != null && w.trim().isNotEmpty && text.contains(w.trim())) return true;
  final e = a.error ?? '';
  return a.status == 'failed' && e.isNotEmpty && text.contains(e);
}

/// The tone a workflow gave a state, as the app's pills have them.
CardTone answerTone(String? tone) => switch (tone?.toLowerCase()) {
  'warn' || 'warning' || 'orange' || 'amber' => CardTone.warn,
  'good' || 'ok' || 'lime' || 'green' || 'done' || 'success' => CardTone.lime,
  'danger' || 'bad' || 'red' || 'error' || 'failed' => CardTone.danger,
  _ => CardTone.plain,
};

/// "Waiting for Ada to approve", "Waiting for your answer: open To fill
/// in": one sentence a step the run waits on (made tools §7).
String waitWords(ToolAnswerWait w) => w.kind == 'approval'
    ? (w.you == true ? 'Waiting for you to approve: open Approvals.' : 'Waiting for ${w.who} to approve.')
    : (w.you == true ? 'Waiting for your answer: open To fill in.' : 'Waiting for ${w.who} to answer.');

/// The words of a run that has no answer to show (yet): working, queued,
/// waiting (for whom, when the server says), stopped, done.
String? runWordsOf(MadeRun r) {
  final a = r.answer;
  if (r.lost) return 'That run can’t be read any more.';
  if (a == null) return 'Working on it…';
  final waits = a.waitingFor ?? const <ToolAnswerWait>[];
  if (waits.isNotEmpty && const {'running', 'pending', 'waiting'}.contains(a.status)) return waits.map(waitWords).join(' ');
  return switch (a.status) {
    'running' || 'pending' => 'Working on it…',
    'queued' => 'Queued behind other work. I’ll tell you when it’s done.',
    'waiting' => 'Waiting for someone to approve or answer it. I’ll tell you when it’s done.',
    'cancelled' => '${r.name} was stopped before it finished.',
    'needs_reconciliation' => '${r.name} stopped part-way and needs checking.',
    'failed' => null,
    'completed' when a.type == 'outcome' => '${r.name} is done.',
    'completed' when a.type == 'text' => a.text ?? '${r.name} is done.',
    _ => null,
  };
}

/// What a card's or a row's button does: pressed by its token, opens the
/// sheet of the tool the server names, filled with the values it gives.
typedef OnAnswerButton = void Function(MadeRun run, ToolButton b, String key);

/// The buttons that can be pressed: those the server minted (one without
/// its token is left out), each with its place among them all.
List<(int, ToolButton)> pressableButtons(List<ToolButton>? bs) => [
  for (final (i, b) in (bs ?? const <ToolButton>[]).indexed)
    if ((b.token ?? '').isNotEmpty) (i, b),
];

/// Why a button did not open its tool, and whether it is spent (greyed):
/// someone was first (the server's words: "Already done: Ada took it at
/// 10:42 on 22 Nov."), or it is gone.
({String words, bool spent}) pressRefused(Object e) => switch (e) {
  ApiError(status: 409) => (words: _sentence(e.message), spent: true),
  ApiError(status: 404) => (words: 'This button is not available any more.', spent: true),
  ApiError(status: 403) => (words: 'This tool isn’t yours to use. ${_sentence(e.message)}'.trim(), spent: false),
  _ => (words: errorWords(e), spent: false),
};

/// A run's answer that is more than words: a card, a list, or how it
/// failed, in the chat's card frame.
class MadeAnswerCard extends StatelessWidget {
  const MadeAnswerCard({super.key, required this.run, required this.onButton, required this.auth, this.shownRows = 5});
  final MadeRun run;
  final Auth auth;
  final OnAnswerButton onButton;

  /// How many of a list's rows show in the chat; the rest on its page.
  final int shownRows;

  @override
  Widget build(BuildContext context) {
    final a = run.answer!;
    return a.status == 'failed' ? _failed(context, a) : (a.type == 'list' ? _list(context, a) : _card(context, a));
  }

  /// An answer's buttons as words: the first the way forward, the rest
  /// after it; one used, or gone, faint and not to press again.
  Widget _buttons(List<ToolButton> bs) => Wrap(
    spacing: 20,
    children: [
      for (final (i, b) in pressableButtons(bs))
        TkSlipWord(slipAnswer(b.label, run.pressed.contains('card:$i') ? null : () => onButton(run, b, 'card:$i'))),
    ],
  );

  /// A receipt out of the tool: its number, the figure, what it is, how it
  /// stands as a stamp, its facts.
  Widget _card(BuildContext context, ToolAnswer a) {
    final title = (a.title ?? '').isEmpty ? run.name : a.title!;
    final amount = a.amountKobo;
    final lines = a.lines ?? const <ToolAnswerLinesItem>[];
    final state = a.state?.text ?? '';
    return TkSlipFrame(
      label: '${run.name}: $title',
      child: TkSlip(
        torn: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipHead(
              label: (a.ref ?? '').isNotEmpty ? a.ref! : run.name,
              figure: amount == null ? title : naira(amount),
              title: amount == null,
              end: state.isEmpty ? null : TkStamp(stampWords(state), tone: _stampTone(a.state?.tone)),
            ),
            if (amount != null) Text(title, style: tkText(size: 14.8, lineHeight: 1.35, color: TkTheme.tokens(context).text)),
            if (lines.isNotEmpty) ...[const TkSlipRule(), for (final l in lines) TkSlipLine(l.label, l.value)],
            if (pressableButtons(a.buttons).isNotEmpty) _buttons(a.buttons!) else const SizedBox(height: 6),
          ],
        ),
      ),
    );
  }

  /// A list as a page of a book: its first rows, the rest and what can be
  /// done with each on its own page.
  Widget _list(BuildContext context, ToolAnswer a) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    final rows = a.rows ?? const <ToolAnswerRowsItem>[];
    final title = (a.title ?? '').isEmpty ? run.name : a.title!;
    final more = rows.length > shownRows || rows.any((r) => pressableButtons(r.actions).isNotEmpty);
    Color? ink(String? tone) => switch (answerTone(tone)) { CardTone.lime => look.good, CardTone.warn => look.warn, CardTone.danger => look.bad, _ => null };
    return TkSlipFrame(
      label: '${run.name}: $title',
      width: 330,
      child: TkBookPage(
        rows: [
          TkBookHead(title, line: title == run.name ? '' : run.name, end: rows.isEmpty ? '' : (rows.length == 1 ? '1 row' : '${rows.length} rows')),
          if (rows.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 12),
              child: Text((a.empty ?? '').isEmpty ? 'Nothing to show.' : a.empty!, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
            )
          else
            for (final r in rows.take(shownRows)) TkBookRow(title: r.title, line: r.sub ?? '', end: r.state?.text ?? '', endInk: ink(r.state?.tone)),
          if (more)
            TkSlipAnswers([
              slipAnswer(
                rows.length > shownRows ? 'See all ${rows.length}' : 'See all',
                () => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => MadeListPage(run: run, onButton: onButton))),
                said: 'See all of $title',
              ),
            ], start: true),
        ],
      ),
    );
  }

  Widget _failed(BuildContext context, ToolAnswer a) {
    final why = (a.error ?? '').isEmpty ? 'It stopped before it finished.' : _sentence(a.error!);
    return TkSlipFrame(
      label: '${run.name} failed',
      child: TkSlip(
        answers: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipHead(label: run.name, figure: '${run.name} didn’t finish', title: true, beside: true, end: const TkStamp('Failed', tone: TkStampTone.bad)),
            const SizedBox(height: 3),
            TkSlipSmall(why, size: 14),
            TkSlipAnswers([
              slipAnswer(
                'See the run',
                () => openOrSay(
                  context,
                  () => openInBrowser(Uri.parse('${auth.transport.base}/runs/${Uri.encodeComponent(run.id)}')),
                  'The run could not be opened.',
                ),
                said: 'See the run of ${run.name}',
              ),
            ], start: true),
          ],
        ),
      ),
    );
  }

  static TkStampTone _stampTone(String? tone) => switch (answerTone(tone)) {
    CardTone.lime => TkStampTone.good,
    CardTone.warn => TkStampTone.warn,
    CardTone.danger => TkStampTone.bad,
    _ => TkStampTone.quiet,
  };
}

/// A list answer's every row and its buttons ("See all").
class MadeListPage extends StatelessWidget {
  const MadeListPage({super.key, required this.run, required this.onButton});
  final MadeRun run;
  final OnAnswerButton onButton;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final a = run.answer!;
    final rows = a.rows ?? const <ToolAnswerRowsItem>[];
    final look = TkLook.of(context);
    final title = (a.title ?? '').isEmpty ? run.name : a.title!;
    return TkPageScreen(
      title: title,
      backLabel: 'Back to Taskiem',
      titleSize: 30,
      children: [
        if (rows.isEmpty)
          TkEmpty(mark: 'b-list', ring: true, title: 'Nothing to show', line: a.empty)
        else
          TkSection(
            title: rows.length == 1 ? '1 row' : '${rows.length} rows',
            children: [
              for (final (i, r) in rows.indexed)
                () {
                  // Each with its place among the row's buttons; one
                  // used (or gone) is not offered again.
                  final acts = [
                    for (final (j, b) in pressableButtons(r.actions))
                      if (!run.pressed.contains('row$i:$j')) (j, b),
                  ];
                  return TkListRow(
                    title: r.title,
                    titleLines: 2,
                    letters: tkInitials(r.title),
                    sub: r.sub ?? '',
                    subLines: 2,
                    // The row's buttons at its end in the accent: its tap does them.
                    amountSub: acts.isEmpty ? null : acts.map((a) => a.$2.label).join(' · '),
                    amountSubColor: look.accent,
                    status: (r.state?.text ?? '').isEmpty ? null : r.state!.text,
                    statusTone: answerTone(r.state?.tone),
                    onTap: acts.isEmpty
                        ? null
                        : () async {
                            final key = acts.length == 1
                                ? '${acts.single.$1}'
                                : await showTkActs(context, title: r.title, goes: true, rows: [for (final (j, b) in acts) (key: '$j', words: b.label, sub: '', icon: 'b-bolt', danger: false)]);
                            if (key == null || !context.mounted) return;
                            final j = int.parse(key);
                            Navigator.of(context).pop();
                            onButton(run, acts.firstWhere((a) => a.$1 == j).$2, 'row$i:$j');
                          },
                  );
                }(),
            ],
          ),
      ],
    );
  }
}
