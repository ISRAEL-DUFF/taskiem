// Ready-made tools (made tools §13, §17; build plan M6): the template
// library's recipes, each a tool used from the chat, installed from the
// phone with the word it is called by. GET /v1/templates?tool=true lists
// them with the tool each makes; POST /v1/templates/{id}/instantiate saves
// it as a draft with the command asked for, or the next free one when it
// is taken, and says which (web/src/pages/Templates.tsx, the same words).
// Publishing stays where it is: the web, or "publish" in this chat.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/forms.dart' show TkSwitchRow, errorWords;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/list.dart' show TkEmpty;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pages.dart';
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/sheet.dart' show TkKitField;
import '../theme/look_icons.dart' show tkLookIcons;
import 'approve.dart' show TkTextBox;
import 'give_task.dart' show roleWords;

/// Opens Ready-made tools.
Future<void> openRecipes(BuildContext context, Auth auth, {String backLabel = 'Back'}) =>
    Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => RecipesPage(auth: auth, backLabel: backLabel)));

/// A typed word as the server writes a command: "/Add Sale" is add-sale.
String commandOf(String typed) => typed.trim().replaceFirst(RegExp(r'^/'), '').toLowerCase().split(RegExp(r'\s+')).where((w) => w.isNotEmpty).join('-');

/// Roles typed with commas as a list: "owner, Shift manager" is
/// [owner, shift_manager] (review M6, 4: who can use a recipe's tool).
List<String> rolesOf(String typed) => [
  for (final r in typed.split(','))
    if (r.trim().isNotEmpty) r.trim().toLowerCase().replaceAll(RegExp(r'\s+'), '_'),
];

/// A recipe's tool in plain words, as the web says them.
List<String> recipeWords(TemplateTool t) => [
  t.for_ == 'customers' ? 'Your customers use it' : 'Your team uses it',
  switch (t.care) {
    'answers' => 'Answers at once: it only reads',
    'step_up' => 'Asks yes and a passkey first',
    _ => 'Asks yes first',
  },
  switch (t.answer) {
    'card' => 'Says back a card',
    'list' => 'Says back a list',
    'text' => 'Says back a sentence',
    _ => 'Says it ran',
  },
  if (t.companion != null) 'Comes with “${t.companion}”, a schedule whose button opens it',
];

/// What installing a recipe says: its command, the next free one when the
/// one asked for was taken.
String installedWords(TemplateInstantiatedTool r) {
  // The word it is called with, and a name taken, short (the review, 22
  // December 2026: people need the word to use it).
  final said = r.changed ? 'Called with /${r.command}: /${r.asked} was taken.' : 'Called with /${r.command}.';
  return r.companion == null ? said : '$said Its schedule, ${r.companion!.name}, was saved as a draft too.';
}

/// A recipe's icon among the app's.
String recipeIcon(TemplateTool t) {
  final n = 'b-${t.icon ?? ''}';
  if (tkLookIcons.containsKey(n)) return n;
  return switch (t.icon) {
    'list' => 'b-list',
    'chart' => 'b-bars',
    'wrench' => 'b-tools',
    'server' => 'b-flow',
    _ => 'b-bolt',
  };
}

class RecipesPage extends StatefulWidget {
  const RecipesPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;
  final String backLabel;

  @override
  State<RecipesPage> createState() => _RecipesPageState();
}

class _RecipesPageState extends State<RecipesPage> {
  List<Template>? _list;
  Object? _error;
  // The last recipe installed, and what it was given.
  ({String title, TemplateInstantiatedTool tool})? _done;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listTemplates(tool: 'true');
      if (mounted) setState(() => (_list = r.templates, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = e);
    }
  }

  Future<void> _open(Template t) async {
    final got = await showTkOpenSheet<TemplateInstantiatedTool>(context, (_) => _InstallSheet(auth: widget.auth, template: t));
    if (got != null && mounted) setState(() => _done = (title: t.tool!.name, tool: got));
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final list = _list;
    final can = widget.auth.can('workflow.edit');
    return TkPageScreen(
      title: 'Ready-made tools',
      titleSize: 30,
      backLabel: widget.backLabel,
      description: 'Tools your team uses from the chat, ready to add: choose the word it is called by. Each is saved as a draft; publish it and it is in everyone’s tools.',
      onRefresh: _load,
      children: [
        if (_done case final d?) TkDone('${d.title} is saved as a draft', line: installedWords(d.tool)),
        if (!can) const TkLocked('Ask an owner to add one for you.', title: 'Adding a tool needs a builder', loud: true),
        if (_error != null)
          if (list == null) TkNotLoaded('The tools did not load', why: errorWords(_error!), onTry: _load) else TkErrorBox(errorWords(_error!)),
        if (list == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the tools…'),
        if (list != null && list.isEmpty) const TkEmpty(mark: 'b-tools', ring: true, title: 'No ready-made tools', line: 'Describe one in this chat instead: build, then what it should do.'),
        if (list != null && list.isNotEmpty)
          TkSection(
            title: 'For the chat',
            inset: 56,
            children: [
              for (final t in list)
                if (t.tool case final tool?)
                  TkListRow(
                    title: t.title,
                    titleLines: 2,
                    // Short, so the line fits; the sheet says why (it only reads).
                    sub: '/${tool.command} · ${tool.care == 'answers' ? 'Answers at once' : recipeWords(tool)[1]}',
                    icon: recipeIcon(tool),
                    semanticsLabel: '${t.title}, /${tool.command}. ${recipeWords(tool).join('. ')}. Add it',
                    trailing: can ? const TkGoes() : null,
                    onTap: can ? () => unawaited(_open(t)) : null,
                  ),
            ],
          ),
      ],
    );
  }
}

/// A recipe's sheet: what the tool does, its word, and what it needs that
/// has no default; the rest takes the template's own.
class _InstallSheet extends StatefulWidget {
  const _InstallSheet({required this.auth, required this.template});
  final Auth auth;
  final Template template;

  @override
  State<_InstallSheet> createState() => _InstallSheetState();
}

class _InstallSheetState extends State<_InstallSheet> {
  late final Map<String, TextEditingController> _fields;
  bool _busy = false;
  String? _error;

  // The roles that can start a tool, to tick for "Who can use it"; null
  // until read (or when they cannot be: then they are typed).
  List<String>? _roles;

  Future<void> _loadRoles() async {
    try {
      final r = await widget.auth.transport.send('GET', '/v1/approver-roles?for=start');
      final names = [for (final x in ((r as Map)['roles'] as List? ?? const [])) if (x is Map && x['name'] is String) x['name'] as String];
      if (mounted) setState(() => _roles = names);
    } on Object {
      // Typed instead.
    }
  }

  // A tick on or off. Owners always may use it: kept, not offered.
  void _tick(TextEditingController c, String role, bool on) {
    final now = rolesOf(c.text);
    setState(() => c.text = {'owner', ...now.where((r) => r != role), if (on) role}.join(', '));
  }

  List<Widget> _rolesField(TemplateParam p) {
    final c = _fields[p.name]!;
    final on = rolesOf(c.text);
    final roles = {...?_roles, ...on}.where((r) => r != 'owner');
    return [
      const TkSheetWords('Who can use it, besides owners'),
      for (final r in roles) TkSwitchRow(label: roleWords(r), on: on.contains(r), onChanged: (v) => _tick(c, r, v)),
    ];
  }

  // The parameters asked here: its word, who can use it, and those the
  // template has no default for. The pickers' ones (a table, a column)
  // keep their defaults, chosen again on the web.
  List<TemplateParam> get _asked => [
    for (final p in widget.template.params)
      if (p.type == 'command' || p.type == 'roles' || (p.required && p.default_ == null)) p,
  ];

  @override
  void initState() {
    super.initState();
    _fields = {for (final p in _asked) p.name: TextEditingController(text: _start(p))};
    if (_asked.any((p) => p.type == 'roles')) unawaited(_loadRoles());
  }

  // A field's first words: its word, or who can use it, as the recipe has
  // them ("owner, admin").
  static String _start(TemplateParam p) => switch (p.type) {
    'command' => '${p.default_ ?? p.example ?? ''}',
    'roles' => switch (p.default_ ?? p.example) {
      final List<dynamic> l => l.join(', '),
      final Object v => '$v',
      null => '',
    },
    _ => '',
  };

  @override
  void dispose() {
    for (final c in _fields.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _add() async {
    final params = <String, dynamic>{};
    for (final p in _asked) {
      final v = _fields[p.name]!.text.trim();
      if (v.isEmpty) {
        setState(() => _error = '${p.title} is needed.');
        return;
      }
      params[p.name] = switch (p.type) {
        'command' => commandOf(v),
        'roles' => rolesOf(v),
        _ => v,
      };
    }
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.api.instantiateTemplate(id: widget.template.id, body: InstantiateRequest(params: params));
      if (!mounted) return;
      final tool = r.tool;
      if (tool != null) showTkToast(context, 'Saved as a draft: /${tool.command}');
      Navigator.of(context).pop(tool);
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = errorWords(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final tool = widget.template.tool!;
    return TkFormSheet(
      title: tool.name,
      crumb: 'Ready-made tools',
      fit: true,
      action: _busy ? 'Adding…' : 'Add it as a draft',
      onAction: _busy ? null : () => unawaited(_add()),
      footUnder: 'It does nothing until it is published.',
      children: [
        TkSheetWords(tool.about, loud: true),
        TkPanel(
          inset: 56,
          children: [
            for (final (i, w) in recipeWords(tool).indexed)
              () {
                // "Answers at once: it only reads" on two lines.
                final (words, why) = switch (w.split(': ')) {
                  [final a, final b] => (a, '${b[0].toUpperCase()}${b.substring(1)}'),
                  _ => (w, ''),
                };
                return TkListRow(
                  title: words,
                  titleLines: 3,
                  sub: why,
                  icon: switch (i) {
                    0 => tool.for_ == 'customers' ? 'b-people' : 'b-person',
                    1 => tool.care == 'answers' ? 'b-bolt' : (tool.care == 'step_up' ? 'b-key' : 'b-check-ring'),
                    2 => 'b-chat',
                    _ => 'b-clock',
                  },
                );
              }(),
          ],
        ),
        TkFormGroup(
          children: [
            for (final p in _asked)
              if (p.type == 'roles' && _roles != null)
                ..._rolesField(p)
              else TkKitField(
                label: switch (p.type) {
                  'command' => 'The word to type in the chat',
                  'roles' => 'Who can use it',
                  _ => p.title,
                },
                // Its "/" is drawn before the word: not said again.
                hint: p.type == 'command' ? p.description.replaceFirst(RegExp(r',? after /\.?$'), '.') : p.description,
                child: TkTextBox(controller: _fields[p.name]!, max: p.maxLength ?? 300, prefix: p.type == 'command' ? '/' : null),
              ),
          ],
        ),
        if (_error case final e?) TkErrorBox(e),
      ],
    );
  }
}
