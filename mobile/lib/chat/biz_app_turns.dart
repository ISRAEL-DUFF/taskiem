// Business apps, a two-way line (docs/spec/business-apps.md §9.4, §10.3): the
// company's own PIN, the code it sends to bring an account, and one more
// thing it asks. Taskiem draws all three; the web's BizAppTurns.tsx is the
// same.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../kit/icon.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay;
import '../kit/notice.dart' show showTkToast;
import '../kit/open_money.dart';
import '../screens/sign_in.dart' show CodeBoxes;
import '../theme/theme.dart';
import 'biz_app_card.dart';
import 'biz_apps.dart';
import 'lock_pin.dart';
import 'made_tools.dart' show FormValues, SchemaForm, schemaFields;
import 'my_chat.dart' show sayFailure;
import 'pin_pad.dart';

/// The app card among what the server answered.
AppCardData? appCardOf(List<TaskiemMessage> got) {
  final last = got.where((m) => m.kind == 'app').lastOrNull;
  return last == null ? null : AppCardData.parse(last.text);
}

String _left(int? n) => n == null ? '' : n == 1 ? ' 1 try left.' : ' $n tries left.';

/// A line with a lock before it, under what is typed.
class AppLockLine extends StatelessWidget {
  const AppLockLine(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(padding: const EdgeInsets.only(top: 2), child: TkIcon('lock', size: 16, stroke: 1.9, color: t.muted)),
        const SizedBox(width: 8),
        Expanded(child: Text(words, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))),
      ],
    );
  }
}

/// The company's own PIN: never Taskiem's, and said to be. Locked before it
/// leaves the phone. What the company answered goes to [onSaid]; [onAsk] is
/// one of its commands (they forgot it). Leaving is a no.
Future<void> askAppPin(BuildContext context, Auth auth, AppCardData card, {required void Function(List<TaskiemMessage>) onSaid, required Future<void> Function() onChanged, required void Function(String command) onAsk}) async {
  final api = AppsApi(auth), n = card.name;
  var now = card.pin!;
  var over = false;
  String? why;
  final how = await askPin(
    context,
    PinAsk(
      title: 'Enter your $n PIN',
      line: 'Not your Taskiem PIN',
      lead: AppMark(name: n, colour: card.colour, size: 46),
      digits: now.digits,
      prompt: '$n checks this PIN',
      wrong: now.wrong ? '$n says that is not it.${_left(now.triesLeft)}' : null,
      forgotWords: now.forgotCommand.isEmpty && now.forgotLink.isEmpty ? '' : 'Forgot your $n PIN?',
      head: Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: AppPairs([if (now.title.isNotEmpty) ('For', now.title), ...now.pairs])),
      foot: AppLockLine('Locked on your phone. Only $n can open it.'),
      submit: (typed) async {
        try {
          // The next frame first: locking takes the phone a moment.
          await Future<void>.delayed(const Duration(milliseconds: 40));
          final got = await api.pin(card.request, lockPin(typed, key: now.key, keyId: now.keyId, request: now.request));
          onSaid(got);
          final next = appCardOf(got);
          if (next?.view == 'pin' && next!.pin != null) {
            now = next.pin!;
            return PinWrong('$n says that is not it.${_left(now.triesLeft)}');
          }
          over = true;
          return const PinOk();
        } on ApiError catch (e) {
          // It waits for no PIN now: answered, or it waited too long.
          if (e.status != 409 && e.status != 404) return PinWrong(sayFailure(e));
          over = true;
          why = sayFailure(e);
          return const PinStop();
        } on Object catch (e) {
          return PinWrong(sayFailure(e));
        }
      },
    ),
  );
  if (why != null && context.mounted) showTkToast(context, why!, error: true);
  if (!over) {
    try {
      await api.cancel(card.request);
    } on Object {
      // It is over by itself in half an hour.
    }
  }
  await onChanged();
  if (how != PinOutcome.forgot || !context.mounted) return;
  if (now.forgotCommand.isNotEmpty) {
    onAsk(now.forgotCommand);
  } else {
    unawaited(openOrSay(context, () => openInBrowser(Uri.parse(now.forgotLink)), 'The page could not be opened.'));
  }
}

/// The code a company sent, to bring the account someone has there: what it
/// answered goes to [onSaid] as it comes.
Future<void> askAppCode(BuildContext context, Auth auth, AppCardData card, {required void Function(List<TaskiemMessage>) onSaid}) => showTkOpenSheet<void>(context, (_) => AppCodeSheet(auth: auth, card: card, onSaid: onSaid));

class AppCodeSheet extends StatefulWidget {
  const AppCodeSheet({super.key, required this.auth, required this.card, required this.onSaid});
  final Auth auth;
  final AppCardData card;
  final void Function(List<TaskiemMessage> messages) onSaid;

  @override
  State<AppCodeSheet> createState() => _AppCodeSheetState();
}

class _AppCodeSheetState extends State<AppCodeSheet> with TkSending {
  late AppCardData _now = widget.card;
  final _code = TextEditingController();
  late final _api = AppsApi(widget.auth);

  @override
  void dispose() {
    _code.dispose();
    super.dispose();
  }

  Future<void> _go() async {
    if (busy || _code.text.length != _now.code!.digits) return;
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(_api.code(_now.request, _code.text));
      widget.onSaid(got);
      if (!mounted) return;
      final next = appCardOf(got);
      if (next?.view != 'code' || next!.code == null) return Navigator.of(context).pop();
      _code.clear();
      setState(() => (busy = false, _now = next));
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  Future<void> _notMine() async {
    setState(() => (busy = true, error = null));
    try {
      await keeping(_api.cancel(_now.request).then((_) => true));
      if (mounted) Navigator.of(context).pop();
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final n = _now.name, c = _now.code!;
    final wrong = error ?? (c.wrong && _code.text.isEmpty && !busy ? '$n says that is not it.${_left(c.triesLeft)}' : null);
    return TkFormSheet(
      lead: AppMark(name: n, colour: _now.colour, size: 46),
      title: 'You already have a $n account',
      sub: 'Bring it into Taskiem?',
      fit: true,
      action: busy ? 'Asking $n…' : 'Bring it here',
      onAction: busy || _code.text.length != c.digits ? null : _go,
      second: 'This is not mine',
      secondUnder: true,
      onSecond: busy ? null : _notMine,
      wrong: wrong,
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (c.pairs.isNotEmpty) ...[AppPairs(c.pairs), const SizedBox(height: 16)],
              Text(c.sentTo.isEmpty ? '$n sent you a code.' : '$n sent a code to ${c.sentTo}, which it has for you.', style: tkText(size: 15, lineHeight: 1.42, color: t.text)),
              const SizedBox(height: 14),
              CodeBoxes(controller: _code, length: c.digits, lined: true, wrong: wrong != null, hint: 'The code from $n', onChanged: (_) => setState(() => error = null), onSubmitted: (_) => _go()),
              const SizedBox(height: 18),
              AppLockLine('Type it only here. Nobody from $n or Taskiem will ask you for it.'),
            ],
          ),
        ),
      ],
    );
  }
}

/// One more thing a company asks, typed; what it answered once it is sent.
class AppAskSheet extends StatefulWidget {
  const AppAskSheet({super.key, required this.auth, required this.card});
  final Auth auth;
  final AppCardData card;

  @override
  State<AppAskSheet> createState() => _AppAskSheetState();
}

class _AppAskSheetState extends State<AppAskSheet> with TkSending {
  AppCardData get c => widget.card;
  late final _values = FormValues(schemaFields(c.ask!.form), const {}, answers: true);

  @override
  void initState() {
    super.initState();
    for (final b in _values.boxes.values) {
      b.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    _values.dispose();
    super.dispose();
  }

  Future<void> _go() async {
    setState(() => (busy = true, error = null));
    try {
      final got = await keeping(AppsApi(widget.auth).answer(c.request, _values.input()[c.ask!.name]));
      if (mounted) Navigator.of(context).pop(got);
    } on Object catch (e) {
      if (mounted) setState(() => (busy = false, error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    lead: AppMark(name: c.name, colour: c.colour, size: 46),
    title: c.ask!.text,
    sub: '${c.name} · ${c.title}',
    fit: true,
    action: busy ? 'Asking ${c.name}…' : 'Go on',
    onAction: busy || !_values.ready || _values.input()[c.ask!.name] == null ? null : _go,
    wrong: error,
    children: [
      Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: SchemaForm(values: _values, onChanged: () => setState(() {}), busy: busy),
      ),
    ],
  );
}
