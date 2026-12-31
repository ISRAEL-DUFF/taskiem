// Their tools: a business's tools for its customers (made tools T5; docs/
// tools.md, "Customers' tools"), in a person's chat with it, behind the
// tools button beside Their shop and Book. A tool opens its sheet: its
// form, drawn from its inputs; then what will run and Yes (a customer
// always says yes, whatever the tool does); then the sheet closes and its
// answer goes into the conversation, read until its run ends (kept on the
// phone with the conversation, as Your tools' answers are in Taskiem's),
// drawn from what the business made public. A button on the answer opens
// another of their tools, filled in.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show nairaKobo;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow;
import '../kit/modal.dart';
import '../kit/open_money.dart' show TkGoes, TkSheetWords, showTkOpenSheet;
import '../kit/open_pages.dart' show TkSheetGroup, TkYesNo;
import '../kit/sheet.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'cards.dart' show CardPill, cardDecoration, onChatCard;
import 'groups.dart' show askSure, pickOneOf;
import 'made_tools.dart' show MadeAnswerCard, MadeRun, SchemaField, schemaFields;
import 'my_chat.dart' show MyChatData, sayFailure;
import 'words.dart' show CardTone, naira;

/// The business's tools for its customers; none when it has none, or they
/// could not be read (the tools sheet then shows its own rows only).
Future<List<CustomerTool>> theirTools(MyChatData d) async {
  try {
    return (await d.api.myChatTools(id: d.id)).tools;
  } on Object {
    return const [];
  }
}

/// Their tools as rows on the tools sheet, each with its about.
class TheirToolsSection extends StatelessWidget {
  const TheirToolsSection({super.key, required this.tools, required this.onPick});
  final List<CustomerTool> tools;
  final void Function(CustomerTool) onPick;

  @override
  Widget build(BuildContext context) => TkSheetGroup(
    'Their tools',
    children: [
      for (final tool in tools) TkListRow(title: tool.name, titleLines: 2, sub: tool.about ?? '', subLines: 2, icon: 'b-bolt', trailing: const TkGoes(), onTap: () => onPick(tool)),
    ],
  );
}

/// Opens one of their tools: its sheet, filled in with [initial].
Future<void> showTheirToolSheet(BuildContext context, MyChatData d, CustomerTool tool, {List<CustomerTool> all = const [], Map<String, dynamic> initial = const {}}) async {
  await showTkOpenSheet<void>(context, (_) => TheirToolSheet(d: d, tool: tool, all: all, initial: initial));
}

String _shown(Object? v) => switch (v) {
  null => '',
  num n when n == n.roundToDouble() => '${n.toInt()}',
  _ => '$v',
};

/// One of their tools: its form, then Yes, then its answer.
class TheirToolSheet extends StatefulWidget {
  const TheirToolSheet({super.key, required this.d, required this.tool, this.all = const [], this.initial = const {}});
  final MyChatData d;
  final CustomerTool tool;
  final List<CustomerTool> all;
  final Map<String, dynamic> initial;

  @override
  State<TheirToolSheet> createState() => _TheirToolSheetState();
}

class _TheirToolSheetState extends State<TheirToolSheet> {
  late final List<SchemaField> _fields = schemaFields(widget.tool.inputs).where((f) => f.kind != 'device' && f.kind != 'other').toList();
  final _boxes = <String, TextEditingController>{};
  final _picked = <String, Object?>{};

  /// Yes is asked: what will run, and the confirm to send back.
  ToolStart? _start;
  Map<String, dynamic>? _sent;

  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    for (final f in _fields) {
      final v = widget.initial[f.name];
      switch (f.kind) {
        case 'yes_no':
          _picked[f.name] = v == true;
        case 'choice':
          if (v != null) _picked[f.name] = f.choices.where((c) => '$c' == '$v').firstOrNull;
        case 'choices':
          _picked[f.name] = v is List ? [...v] : <Object?>[];
        default:
          _boxes[f.name] = TextEditingController(text: _shown(v))..addListener(_changed);
      }
    }
  }

  void _changed() => setState(() {});

  @override
  void dispose() {
    for (final b in _boxes.values) {
      b.dispose();
    }
    super.dispose();
  }

  String? _problem(SchemaField f) {
    final s = _boxes[f.name]?.text.trim() ?? '';
    if (s.isEmpty) return null;
    if (f.kind == 'money' && nairaKobo(s) == null) return 'An amount in naira, like 4,500';
    if (f.kind == 'number') {
      final n = num.tryParse(s.replaceAll(',', ''));
      if (n == null) return 'A number';
      if (f.prop['type'] == 'integer' && n != n.roundToDouble()) return 'A whole number';
    }
    return null;
  }

  bool get _ready => _fields.every((f) {
    if (_problem(f) != null) return false;
    if (!f.required) return true;
    return switch (f.kind) {
      'yes_no' => true,
      'choice' => _picked[f.name] != null,
      'choices' => (_picked[f.name] as List).isNotEmpty,
      _ => _boxes[f.name]!.text.trim().isNotEmpty,
    };
  });

  Map<String, dynamic> _input() {
    final out = <String, dynamic>{};
    for (final f in _fields) {
      switch (f.kind) {
        case 'yes_no':
          out[f.name] = _picked[f.name] == true;
        case 'choice':
          if (_picked[f.name] != null) out[f.name] = _picked[f.name];
        case 'choices':
          if ((_picked[f.name] as List).isNotEmpty) out[f.name] = _picked[f.name];
        case 'money':
          final k = nairaKobo(_boxes[f.name]!.text.trim());
          if (k != null) out[f.name] = k % 100 == 0 ? k ~/ 100 : k / 100;
        case 'number':
          final n = num.tryParse(_boxes[f.name]!.text.trim().replaceAll(',', ''));
          if (n != null) out[f.name] = f.prop['type'] == 'integer' ? n.toInt() : n;
        default:
          final s = _boxes[f.name]!.text.trim();
          if (s.isNotEmpty) out[f.name] = s;
      }
    }
    return out;
  }

  String _say(Object e) {
    if (e is ApiError && e.status == 422) {
      final why = ((e.body['problems'] as List?) ?? const []).whereType<String>().join('; ');
      return why.isEmpty ? 'Some answers do not fit. Check them and try again.' : 'Some answers do not fit: $why.';
    }
    return sayFailure(e);
  }

  Future<void> _next() async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null));
    final input = _input();
    try {
      final s = await widget.d.api.startMyChatTool(id: widget.d.id, command: widget.tool.command, body: StartMyChatToolRequest(input: input));
      if (mounted) setState(() => (_start = s, _sent = input));
    } on Object catch (e) {
      if (mounted) setState(() => _error = _say(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _yes() async {
    if (_busy || _start?.confirm == null) return;
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.d.api.confirmMyChatTool(
        id: widget.d.id,
        command: widget.tool.command,
        body: ConfirmMyChatToolRequest(confirm: _start!.confirm!, input: _sent),
      );
      // Its answer goes into the conversation.
      widget.d.theirRuns.add(
        MadeRun(id: r.runId, command: widget.tool.command, name: widget.tool.name, values: [for (final v in _start!.values) (v.label, v.value)], at: widget.d.now()),
      );
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = _say(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final tool = widget.tool;
    if (_start != null) {
      final amounts = {for (final f in _fields) if (f.kind == 'money') f.label};
      return TkFormSheet(
        title: tool.name,
        crumb: 'Check, then say yes',
        fit: true,
        action: _busy ? 'Asking…' : 'Yes, ask them',
        onAction: _busy ? null : _yes,
        second: 'Change',
        secondUnder: true,
        onSecond: _busy ? null : () => setState(() => (_start = null, _error = null)),
        children: [
          TkLines([
            ('Asking', widget.d.name),
            for (final v in _start!.values) (v.label, amounts.contains(v.label) ? switch (nairaKobo(v.value)) { final int k => naira(k), _ => v.value } : v.value),
          ]),
          if (_error != null) TkErrorBox(_error!),
        ],
      );
    }
    return TkFormSheet(
      title: tool.name,
      crumb: widget.d.name,
      sub: (tool.about ?? '').isEmpty ? null : tool.about,
      fit: true,
      action: _busy ? 'Checking…' : 'Next',
      onAction: _busy || !_ready ? null : _next,
      children: [
        const SizedBox.shrink(),
        if (_fields.isNotEmpty) TkFormGroup(children: [for (final f in _fields) _field(context, f)]),
        if (_fields.isEmpty) const TkSheetWords('Nothing to fill in. Next shows what will happen, and you say yes.'),
        if (_error != null) TkErrorBox(_error!),
      ],
    );
  }

  String _label(SchemaField f) => f.required || f.kind == 'yes_no' ? f.label : '${f.label} (optional)';

  Widget _field(BuildContext context, SchemaField f) {
    switch (f.kind) {
      case 'yes_no':
        return TkYesNo(f.label, on: _picked[f.name] == true, onChanged: (v) => setState(() => _picked[f.name] = v));
      case 'choice':
        final on = _picked[f.name];
        if (f.choices.length <= 3 && f.choices.every((c) => '$c'.length <= 12)) {
          return TkKitField(
            label: _label(f),
            hint: f.hint,
            field: false,
            child: TkChoiceChips<Object?>(
              label: f.label,
              chips: [for (final c in f.choices) (c, '$c')],
              on: on,
              onPick: (v) => setState(() => _picked[f.name] = v),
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
              setState(() => _picked[f.name] = f.choices.firstWhere((c) => '$c' == got, orElse: () => got));
            },
          ),
        );
      case 'choices':
        final on = _picked[f.name] as List;
        return TkKitField(
          label: _label(f),
          hint: f.hint,
          field: false,
          child: TkChoiceChips<Object?>(
            label: f.label,
            chips: [for (final c in f.choices) (c, '$c')],
            on: null,
            ons: {...on},
            onPick: (c) => setState(() => on.contains(c) ? on.remove(c) : on.add(c)),
          ),
        );
    }
    return TkKitField(
      label: _label(f),
      hint: f.hint,
      error: _problem(f),
      child: TkTextBox(
        controller: _boxes[f.name]!,
        lines: f.kind == 'long' ? 3 : 1,
        money: f.kind == 'money',
        hint: f.kind == 'money' ? '0' : (f.required ? null : 'None'),
        signed: f.kind == 'number',
        prefix: f.kind == 'money' ? '₦' : null,
        phone: f.prop['format'] == 'phone-ng',
        max: f.kind == 'long' ? 2000 : 300,
      ),
    );
  }
}

// --- the answers, in the conversation ---

/// The runs started from their tools in one conversation, kept on the
/// phone with it, each read again gently until it ends.
final _theirKept = Expando<Map<String, List<MadeRun>>>();

class TheirRuns extends ChangeNotifier {
  TheirRuns(this.auth, this.chat, {required this.now}) : runs = (_theirKept[auth.thisSession] ??= {})[chat] ??= _restore(auth, chat) {
    for (final r in runs.where((r) => r.going)) {
      unawaited(_read(r));
    }
  }

  final Auth auth;
  final String chat;
  final DateTime Function() now;
  final List<MadeRun> runs;
  final _timers = <String, Timer>{};
  bool _disposed = false;

  /// How often a run going on is read again, at first.
  static Duration every = const Duration(milliseconds: 1500);

  static String _key(String chat) => 'taskiem_their_tool_runs:$chat';

  static List<MadeRun> _restore(Auth auth, String chat) {
    try {
      final j = auth.local?.read(_key(chat));
      if (j is List) return j.map(MadeRun.fromJson).whereType<MadeRun>().toList();
    } on Object {
      // Kept by an older app: the conversation stands without them.
    }
    return <MadeRun>[];
  }

  void add(MadeRun r) {
    if (runs.any((x) => x.id == r.id)) return;
    runs.add(r);
    if (runs.length > 30) runs.removeAt(0);
    _keep();
    _changed();
    unawaited(_read(r));
  }

  void _keep() {
    try {
      auth.local?.write(_key(chat), [for (final r in runs) r.toJson()]);
    } on Object {
      // Kept only while the app runs.
    }
  }

  Duration _after(MadeRun r) {
    final s = now().difference(r.at).inSeconds;
    if (r.answer?.status == 'waiting') return const Duration(seconds: 30);
    if (s < 10) return every;
    if (s < 60) return const Duration(seconds: 4);
    return const Duration(seconds: 15);
  }

  Future<void> _read(MadeRun r) async {
    _timers.remove(r.id)?.cancel();
    if (_disposed) return;
    try {
      r.answer = await auth.api.myChatToolAnswer(id: chat, run: r.id);
    } on ApiError catch (e) {
      // Not this person's any more, or gone: no card for it.
      if (e.status == 404 || e.status == 403) {
        r.lost = true;
        runs.remove(r);
      }
    } on Object {
      // Offline: read again later.
    }
    if (_disposed) return;
    if (!r.going) _keep();
    _changed();
    if (r.going) _timers[r.id] = Timer(_after(r), () => _read(r));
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

/// Ordering, booking and their tools wait while you block them (the
/// server refuses them too): Unblock is offered in their place; false when
/// they stay blocked.
Future<bool> unblockFirst(BuildContext context, MyChatData d, String to) async {
  if (d.chat?.blocked != true) return true;
  if (!await askSure(context, title: 'You blocked ${d.name}', body: 'Unblock them to $to.', ok: 'Unblock', face: d.name)) return false;
  final done = await d.block(false);
  if (!done && context.mounted && d.actionError != null) showTkToast(context, d.actionError!, error: true);
  return done;
}

/// A button on an answer pressed: the tool it opens, filled in.
Future<void> pressTheirButton(BuildContext context, MyChatData d, ToolButton b) async {
  final token = b.token;
  if (token == null || !await unblockFirst(context, d, 'use this')) return;
  try {
    final p = await d.api.pressMyChatToolButton(id: d.id, token: token);
    final all = await theirTools(d);
    final tool = all.where((t) => t.command == p.command).firstOrNull;
    if (!context.mounted) return;
    if (tool == null) {
      showTkToast(context, 'This isn’t available any more.', error: true);
      return;
    }
    await showTheirToolSheet(context, d, tool, all: all, initial: p.inputs);
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, e is ApiError && e.status == 404 ? 'This button isn’t available any more.' : sayFailure(e), error: true);
  }
}

/// One run's answer in the conversation: working on it, its card or list
/// (the chat's answer card), its words, or that it didn't go through.
class TheirAnswer extends StatelessWidget {
  const TheirAnswer({super.key, required this.d, required this.run});
  final MyChatData d;
  final MadeRun run;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = run.answer;
    // The end of its id: its start is the time, the same for two close by.
    final reference = run.id.substring(run.id.length - 8).toUpperCase();
    if (a == null || run.going) {
      return _note(
        context,
        pill: const CardPill('Working on it', CardTone.warn),
        title: a?.status == 'waiting' ? '${run.name}: waiting on ${d.name}' : run.name,
        words: 'Your reference is $reference. The answer shows here when it’s ready.',
      );
    }
    if (a.status != 'completed') {
      return _note(
        context,
        pill: const CardPill('Didn’t go through', CardTone.danger),
        title: '${run.name} didn’t go through',
        words: 'Your reference is $reference. Try again, or ask them here in the chat.',
      );
    }
    if (a.type == 'card' || a.type == 'list') {
      return MadeAnswerCard(run: run, auth: d.auth, onButton: (_, b, _) => unawaited(pressTheirButton(context, d, b)), shownRows: 10);
    }
    final words = a.type == 'text' && (a.text ?? '').isNotEmpty ? a.text! : 'Done. Your reference is $reference.';
    return _note(context, pill: const CardPill('Done', CardTone.lime), title: run.name, words: words, wordsColor: t.text);
  }

  Widget _note(BuildContext context, {required Widget pill, required String title, required String words, Color? wordsColor}) {
    final t = TkTheme.tokens(context);
    return LayoutBuilder(
      builder: (context, box) => Align(
        alignment: Alignment.centerLeft,
        child: Container(
          width: (box.maxWidth * 0.86).clamp(0.0, 420.0),
          padding: const EdgeInsets.fromLTRB(14, 12, 14, 12),
          decoration: cardDecoration(context, mine: false, first: true),
          child: onChatCard(context, Semantics(
            container: true,
            label: title,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                pill,
                const SizedBox(height: 8),
                Text(title, style: tkText(size: 15.5, weight: 600, color: t.text)),
                const SizedBox(height: 4),
                Text(words, style: tkText(size: 14, lineHeight: 1.4, color: wordsColor ?? t.muted)),
              ],
            ),
          )),
        ),
      ),
    );
  }
}
