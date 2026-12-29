// Help from a person at Taskiem (docs/operator-console.md#support-cases;
// the server's api/support.go), as the web's Help.tsx: what the person
// asked and how each stands, asking (what it is about, what happened), and
// one question with what was said, where they write again. Opened from
// Settings, a notification's or the chat's link (/you/help[/{id}]).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../kit/forms.dart' show FormProblem;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkQuiet, TkSending, TkWrong, showTkOpenSheet;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'groups.dart' show pickOneOf;
import 'my_chat.dart' show sayFailure;
import 'words.dart' show CardTone, clock, dayWords;

/// What a question may be about, as the web's.
const helpTopics = <(String, String)>[
  ('orders', 'An order or a delivery'),
  ('money', 'Money or a payment'),
  ('account', 'Signing in, or my account'),
  ('messages', 'Messages or WhatsApp'),
  ('workflows', 'A workflow'),
  ('billing', 'My Taskiem plan'),
  ('other', 'Something else'),
];

const helpHours = 'Someone at Taskiem answers, Monday to Saturday, 8am to 6pm (Lagos time).';
const _never = 'Never write a password, a PIN or a code: we never ask for one.';

/// The id of what is sent: the same one while its words are the same, so that
/// Send pressed again after the network broke sends nothing twice. A new one
/// once it was sent, or when the words change.
class SendId {
  (String, String)? _last;

  String of(String words) {
    final last = _last;
    if (last != null && last.$1 == words) return last.$2;
    final id = uuid4();
    _last = (words, id);
    return id;
  }

  void sent() => _last = null;
}

/// The most letters a message may have (the server's).
const _most = 3000;

DateTime? _time(Object? at) => at is DateTime ? at : (at is String ? DateTime.tryParse(at) : null);

String _when(Object? at, DateTime now) {
  final d = _time(at);
  return d == null ? '' : '${dayWords(d, now)}, ${clock(d)}';
}

/// Where a question stands, as its person reads it.
String helpStands(SupportCase c, DateTime now) {
  final due = _time(c.replyDueAt);
  return switch (c.state) {
    'closed' => 'Closed',
    'waiting' => 'Answered',
    _ when due != null && due.isAfter(now) => 'We answer by ${_when(due, now)}',
    _ => 'We have it, and will answer',
  };
}

/// Settings > Help (`/you/help`): what was asked, and asking.
class HelpScreen extends StatefulWidget {
  const HelpScreen({super.key, required this.auth, this.now = DateTime.now});
  final Auth auth;
  final DateTime Function() now;

  @override
  State<HelpScreen> createState() => _HelpScreenState();
}

class _HelpScreenState extends State<HelpScreen> {
  MySupportResponse? _all;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.mySupport();
      if (mounted) setState(() => (_all = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _open(int id) async {
    await tkPush<void>(context, HelpCaseScreen(auth: widget.auth, id: id, now: widget.now));
    if (mounted) await _load();
  }

  Future<void> _ask() async {
    final id = await showTkOpenSheet<int>(context, (_) => _AskSheet(auth: widget.auth));
    if (id != null && mounted) await _open(id);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final all = _all;
    final now = widget.now();
    return TkPageScreen(
      title: 'Help',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      foot: TkCta(label: 'Ask a person', icon: 'b-chat', onTap: () => unawaited(_ask())),
      children: [
        if (_error != null) all == null ? TkNotLoaded('Couldn’t load what you asked', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (all == null && _error == null) const TkLoading(label: 'Loading what you asked…'),
        if (all != null && all.cases.isEmpty) const TkEmpty(mark: 'b-chat', ring: true, title: 'Ask a person at Taskiem', line: 'Something is wrong, or you can’t find your way. $helpHours'),
        if (all != null && all.cases.isNotEmpty) ...[
          TkSection(
            title: 'What you asked',
            inset: 12,
            children: [
              for (final c in all.cases)
                TkListRow(
                  key: ValueKey('help ${c.id}'),
                  title: c.subject,
                  titleLines: 2,
                  sub: '${c.last.mine ? 'You' : 'Taskiem'}: ${c.last.text}',
                  subFade: true,
                  leading: const SizedBox(width: 0),
                  status: c.state == 'open' ? 'With us' : helpStands(c, now), // by when is on its page
                  statusTone: c.state == 'waiting' ? CardTone.lime : CardTone.plain,
                  stateUp: true,
                  onTap: () => unawaited(_open(c.id)),
                ),
            ],
          ),
          const TkQuiet(helpHours),
        ],
        if (all != null && all.email.isNotEmpty) TkQuiet('You can also write to ${all.email}.'),
      ],
    );
  }
}

/// Asking: what it is about, and what happened. Gives the question's number.
class _AskSheet extends StatefulWidget {
  const _AskSheet({required this.auth});
  final Auth auth;

  @override
  State<_AskSheet> createState() => _AskSheetState();
}

class _AskSheetState extends State<_AskSheet> with TkSending {
  final _text = TextEditingController();
  final _id = SendId();
  String? _about;

  @override
  void initState() {
    super.initState();
    // What was wrong is not said once they put it right.
    _text.addListener(() {
      if (error != null) setState(() => error = null);
    });
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _pick() async {
    final v = await pickOneOf(context, title: 'What it is about', value: _about, choices: [for (final (k, name) in helpTopics) (k, name, '')]);
    if (v != null && mounted) setState(() => (_about = v, error = null));
  }

  void _send() {
    final text = _text.text.trim();
    if (_about == null) return setState(() => error = 'Choose what it is about.');
    if (text.isEmpty) return setState(() => error = 'Write what happened.');
    unawaited(
      sending(() async {
        try {
          return (await widget.auth.api.askSupport(body: AskSupportRequest(text: text, about: _about, from: 'app', clientId: _id.of(text)))).id;
        } on Object catch (e) {
          throw FormProblem(sayFailure(e));
        }
      }),
    );
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Ask a person',
    fit: true,
    action: busy ? 'Sending…' : 'Send',
    onAction: busy ? null : _send,
    wrong: error,
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'What it is about',
            field: false,
            child: TkPickBox(label: 'What it is about', shown: helpTopics.where((t) => t.$1 == _about).firstOrNull?.$2 ?? 'Choose', empty: _about == null, onTap: () => unawaited(_pick())),
          ),
          TkKitField(
            label: 'What happened',
            hint: 'Say what you did and what you saw, with the order number if there is one. $_never',
            child: TkTextBox(key: const ValueKey('help-text'), controller: _text, lines: 5, max: _most),
          ),
        ],
      ),
    ],
  );
}

/// One question (`/you/help/{id}`): what was said, and writing again.
class HelpCaseScreen extends StatefulWidget {
  const HelpCaseScreen({super.key, required this.auth, required this.id, this.now = DateTime.now});
  final Auth auth;
  final int id;
  final DateTime Function() now;

  @override
  State<HelpCaseScreen> createState() => _HelpCaseScreenState();
}

class _HelpCaseScreenState extends State<HelpCaseScreen> {
  final _text = TextEditingController();
  final _id = SendId();
  SupportCase? _c;
  String? _error, _wrong;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final c = await widget.auth.api.mySupportCase(id: '${widget.id}');
      if (mounted) setState(() => (_c = c, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _send() async {
    final text = _text.text.trim();
    if (_busy) return;
    if (text.isEmpty) return setState(() => _wrong = 'Write your message.');
    setState(() => (_busy = true, _wrong = null));
    try {
      final c = await widget.auth.api.writeSupport(id: '${widget.id}', body: WriteSupportRequest(text: text, clientId: _id.of(text)));
      _id.sent();
      _text.clear();
      if (mounted) setState(() => _c = c);
    } on Object catch (e) {
      _wrong = sayFailure(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final c = _c;
    final now = widget.now();
    return TkPageScreen(
      title: 'Question ${widget.id}',
      backLabel: 'Back to Help',
      onRefresh: _load,
      foot: c == null ? null : TkCta(label: _busy ? 'Sending…' : 'Send', onTap: _busy ? null : () => unawaited(_send())),
      children: [
        if (_error != null) c == null ? TkNotLoaded('Couldn’t load your question', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (c == null && _error == null) const TkLoading(label: 'Loading your question…'),
        if (c != null) ...[
          TkQuiet('${helpStands(c, now)}.${c.state == 'closed' ? ' Write below to open it again.' : ''}'),
          for (final m in c.messages ?? const <SupportCaseMessagesItem>[]) _Said(m, now: now),
          TkFormGroup(
            children: [
              TkKitField(
                label: 'Write again',
                hint: _never,
                child: TkTextBox(key: const ValueKey('help-more'), controller: _text, lines: 3, max: _most),
              ),
            ],
          ),
          if (_wrong != null) TkWrong(_wrong!),
        ],
      ],
    );
  }
}

/// One message: who and when, then their words.
class _Said extends StatelessWidget {
  const _Said(this.m, {required this.now});
  final SupportCaseMessagesItem m;
  final DateTime now;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return MergeSemantics(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            ExcludeSemantics(child: TkIcon(m.mine ? 'b-person' : 'b-chat', size: 22, stroke: 1.8, color: m.mine ? t.muted : TkLook.of(context).accent)),
            const SizedBox(width: 14),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('${m.mine ? 'You' : 'Taskiem support'} · ${_when(m.at, now)}', style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
                  const SizedBox(height: 2),
                  Text(m.text, style: tkText(size: 16, lineHeight: 1.45, color: t.text)),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
