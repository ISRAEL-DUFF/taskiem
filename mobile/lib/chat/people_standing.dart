// Your standing with Taskiem's moderators (docs/spec/people-chatting.md §8.3;
// the server's As built, "stage 5a gaps, safety and moderation": `GET
// /v1/me/standing`, `POST /v1/me/standing/seen`, `POST
// /v1/me/standing/appeals`). What they decided about how the person messages
// people, in plain words, each decision with its reason, and an appeal of
// each (once); the notice on You while a decision is unseen; and where
// Taskiem publishes how many requests from the authorities it received
// (`/transparency` on the web). The same words as the web's YouStanding.tsx.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/config.dart' show taskiemUrl;
import '../app/links.dart' show openInBrowser;
import '../kit/forms.dart' show FormProblem;
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/look.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, TkSending, showTkOpenSheet;
import '../kit/open_saved.dart' show TkShownFact;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'my_chat.dart' show sayFailure;
import 'words.dart' show CardTone, dayWords, clock;

/// The address of the published count of lawful requests.
final transparencyUrl = Uri.parse('$taskiemUrl/transparency');

/// Opens the published count in the browser tab.
Future<void> openTransparency(BuildContext context) => openOrSay(context, () => openInBrowser(transparencyUrl), 'The page could not open. It is at $transparencyUrl');

/// The standing's title, as You shows it.
String standingTitle(String state) => switch (state) {
  'warned' => 'You have a warning',
  'limited' => 'Your message requests are limited',
  'suspended' => 'Your account can’t message people for now',
  'closing' => 'Taskiem is closing your account',
  _ => 'Your account is in good standing',
};

/// The name of a decision in the person's list.
String actionName(String action) => switch (action) {
  'warn' => 'Warning',
  'limit' => 'Limit on message requests',
  'suspend' => 'Suspension',
  'close' => 'Closure',
  _ => 'Decision',
};

/// What became of an appeal, in plain words.
String appealWords(StandingAppeal a) {
  final note = a.note is String && (a.note as String).isNotEmpty ? ' They said: ${a.note}' : '';
  return switch (a.state) {
    'upheld' => 'A moderator looked at your appeal and kept the decision.$note',
    'overturned' => 'A moderator agreed with your appeal and lifted the decision.$note',
    _ => 'You appealed. A moderator will read it and we will tell you what they decide.',
  };
}

/// What became of an appeal, in a few words and a line under them (one
/// decision's sheet).
(String, String) appealSays(StandingAppeal a) {
  final note = a.note is String && (a.note as String).isNotEmpty ? ' They said: ${a.note}' : '';
  return switch (a.state) {
    'upheld' => ('A moderator kept the decision', 'They looked at your appeal.$note'),
    'overturned' => ('A moderator lifted the decision', 'They agreed with your appeal.$note'),
    _ => ('You appealed', 'A moderator will read it and we will tell you what they decide.'),
  };
}

/// The words for an appeal that did not go.
String appealFailure(Object e) {
  if (e is ApiError) {
    switch (e.status) {
      case 400:
        return 'Write why you think this decision is wrong (up to 2,000 characters).';
      case 404:
        return 'That decision isn’t on your account any more. Pull down to read your standing again.';
      case 409:
        return 'This decision was already appealed, or is no longer in force, so it can’t be appealed now.';
      case 429:
        return 'You have sent many appeals in the last hour. Try again later.';
    }
  }
  return sayFailure(e);
}

/// A send refused because the person's own account is suspended (403):
/// the server's words point to Your standing.
bool pointsToStanding(Object? e) => e is ApiError && e.status == 403 && e.message.contains('Your standing');

/// A moment, as the list says it.
String _when(Object? at, DateTime now) {
  final d = at is DateTime ? at : (at is String ? DateTime.tryParse(at) : null);
  return d == null ? '' : '${dayWords(d, now)}, ${clock(d)}';
}

/// A day a decision ends, as said: 24 Nov.
String _dayMonth(DateTime at) {
  final l = at.toLocal();
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return '${l.day} ${months[l.month - 1]}';
}

/// You > Settings > Your standing (`/you/settings/standing`). Opening it
/// marks the decisions seen.
class YourStandingScreen extends StatefulWidget {
  const YourStandingScreen({super.key, required this.auth, this.now = DateTime.now});
  final Auth auth;
  final DateTime Function() now;

  @override
  State<YourStandingScreen> createState() => _YourStandingScreenState();
}

/// Told each time Your standing marked its decisions seen: the notice on
/// You's Chats reads the standing again.
final standingSeen = ValueNotifier<int>(0);

class _YourStandingScreenState extends State<YourStandingScreen> {
  PersonStanding? _s;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final s = await widget.auth.api.getMyStanding();
      if (!mounted) return;
      setState(() => (_s = s, _error = null));
      // Marked seen, You's notice reads again (however this was opened: its
      // notice, a push, Settings).
      if (s.unseen > 0) unawaited(widget.auth.api.seenMyStanding().catchError((Object _) {}).whenComplete(() => standingSeen.value++));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _appeal(PersonStandingActionsItem a) async {
    final said = await showTkOpenSheet<String>(context, (_) => _AppealSheet(auth: widget.auth, action: a));
    if (said == null || !mounted) return;
    showTkToast(context, said);
    await _load();
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final s = _s;
    final now = widget.now();
    // Where you stand first, with its mark; each decision a row with its
    // state and why (its whole story a tap away); the authorities' requests
    // a row.
    return TkPageScreen(
      title: 'Your standing',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      children: [
        if (_error != null) s == null ? TkNotLoaded('Couldn’t load your standing', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (s == null && _error == null) const TkLoading(label: 'Loading your standing…'),
        if (s != null) _Stands(state: s.state, words: s.words),
        if (s != null && s.actions.isNotEmpty) ...[
          TkSection(
            title: 'Decisions',
            inset: 12,
            children: [
              for (final a in s.actions)
                TkListRow(
                  key: ValueKey('standing ${a.id}'),
                  title: actionName(a.action),
                  titleLines: 2,
                  sub: _when(a.at, now),
                  leading: const SizedBox(width: 0),
                  status: a.inForce ? 'In force' : (a.liftedAt != null ? 'Lifted' : 'Ended'),
                  statusTone: a.inForce ? CardTone.danger : CardTone.plain,
                  stateUp: true,
                  under: Text(a.reason, maxLines: 4, overflow: TextOverflow.ellipsis, style: tkText(size: 15, lineHeight: 1.4, color: t.text)),
                  onTap: () => _decision(a),
                  // Appeal where it can be, in words under its decision.
                  foot: a.canAppeal
                      ? Align(
                          alignment: Alignment.centerLeft,
                          child: TkInWords(label: 'Appeal', semantics: 'Appeal the ${actionName(a.action).toLowerCase()}', size: 15, flush: true, room: const EdgeInsets.fromLTRB(0, 8, 24, 12), onTap: () => unawaited(_appeal(a))),
                        )
                      : null,
                ),
            ],
          ),
          TkQuiet(s.appealWords),
        ],
        if (s != null) ...[
          TkSection(
            title: 'Requests from the authorities',
            inset: 56,
            children: [
              TkListRow(
                title: 'How many Taskiem received',
                titleLines: 2,
                sub: 'Counts, published every half-year',
                icon: 'b-shield',
                trailing: const TkGoes(),
                onTap: () => openTransparency(context),
              ),
            ],
          ),
          // What the page is, quiet under it.
          const TkQuiet('What Taskiem’s moderators decided about how you message people, and how to appeal.'),
        ],
      ],
    );
  }

  /// One decision in full: when, why, what it means now, the appeal; and
  /// Appeal while it can be.
  Future<void> _decision(PersonStandingActionsItem a) async {
    final now = widget.now();
    final until = a.until is String ? DateTime.tryParse(a.until as String) : null;
    final appealed = a.appeal is Map ? StandingAppeal.fromJson((a.appeal as Map).cast<String, dynamic>()) : null;
    final appeal = await showTkOpenSheet<bool>(context, (c) {
      final stands = a.inForce ? (until == null ? 'In force' : 'In force until ${_dayMonth(until)}') : (a.liftedAt != null ? 'Lifted ${_when(a.liftedAt, now)}' : 'No longer in force');
      final said = appealed == null ? null : appealSays(appealed);
      return TkFormSheet(
        title: actionName(a.action),
        crumb: _when(a.at, now),
        fit: true,
        action: a.canAppeal ? 'Appeal' : 'Done',
        onAction: () => Navigator.of(c).pop(a.canAppeal),
        second: a.canAppeal ? 'Close' : null,
        secondUnder: true,
        onSecond: () => Navigator.of(c).pop(),
        children: [
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkShownFact(label: 'Why', words: a.reason),
              const TkOpenLine(),
              const SizedBox(height: 5),
              TkLines([('Now', stands)], inks: a.inForce ? {'Now': TkLook.of(c).redInk} : const {}),
            ],
          ),
          if (a.inForce) TkQuiet(a.words),
          if (said != null)
            TkCallout(
              leading: TkSquare(appealed!.state == 'overturned' ? 'b-check-ring' : (appealed.state == 'upheld' ? 'b-shield' : 'b-clock'), color: appealed.state == 'upheld' || appealed.state == 'overturned' ? TkLook.of(c).teal : TkLook.of(c).orange),
              title: said.$1,
              sub: said.$2,
              subLines: 20,
              color: TkLook.of(c).teal,
            ),
        ],
      );
    });
    if (appeal == true && mounted) await _appeal(a);
  }
}

/// Where you stand, at the page's top: its mark (a green tick in good
/// standing, amber for a warning, red once you are stopped), what it is
/// about, the standing itself, and what it means.
class _Stands extends StatelessWidget {
  const _Stands({required this.state, required this.words});
  final String state, words;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final (icon, ink, ground, bad) = switch (state) {
      'suspended' || 'closing' => ('b-shield', look.redInk, look.red.withValues(alpha: 0.14), true),
      'warned' || 'limited' => ('b-alert', look.orangeInk, tkAmberGround(context), false),
      _ => ('b-check', look.accent, tkMarkGround(context), false),
    };
    final title = standingTitle(state);
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 8, 4, 0),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              ExcludeSemantics(
                child: Container(
                  width: 58,
                  height: 58,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(shape: BoxShape.circle, color: ground),
                  child: TkIcon(icon, size: 28, stroke: 2.1, color: ink),
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text('How you message people', style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
                    const SizedBox(height: 2),
                    Semantics(header: true, child: Text(title, style: tkOpenType(title, size: 23, lineHeight: 1.2, color: bad ? look.redInk : t.text))),
                  ],
                ),
              ),
            ],
          ),
          if (words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 14), child: Text(words, style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
        ],
      ),
    );
  }
}

/// Appeal one decision: why the person thinks it is wrong.
class _AppealSheet extends StatefulWidget {
  const _AppealSheet({required this.auth, required this.action});
  final Auth auth;
  final PersonStandingActionsItem action;

  @override
  State<_AppealSheet> createState() => _AppealSheetState();
}

class _AppealSheetState extends State<_AppealSheet> with TkSending {
  final _text = TextEditingController();

  @override
  void initState() {
    super.initState();
    _text.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  void _send() {
    final text = _text.text.trim();
    if (text.isEmpty) return setState(() => error = 'Write why you think this decision is wrong.');
    unawaited(
      sending(() async {
        try {
          final r = await widget.auth.api.appealMyStanding(body: AppealMyStandingRequest(actionId: widget.action.id, text: text));
          return r.said.isEmpty ? 'Appeal sent' : r.said;
        } on Object catch (e) {
          throw FormProblem(appealFailure(e));
        }
      }),
    );
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Appeal the ${actionName(widget.action.action).toLowerCase()}',
    crumb: 'A moderator who didn’t decide reads it',
    fit: true,
    action: busy ? 'Sending…' : 'Send the appeal',
    onAction: busy ? null : _send,
    wrong: error,
    children: [
      TkFormGroup(
        children: [
          TkKitField(
            label: 'Why you think this decision is wrong',
            count: '${_text.text.runes.length} of 2,000',
            hint: 'You can appeal each decision once.',
            child: TkTextBox(key: const ValueKey('appeal-text'), controller: _text, lines: 4, max: 2000),
          ),
        ],
      ),
    ],
  );
}

/// The notice on You while moderators decided something the person has not
/// seen; read quietly (nothing shown when it cannot be read).
class StandingNotice extends StatelessWidget {
  const StandingNotice({super.key, required this.standing, required this.onOpen});
  final PersonStanding standing;
  final VoidCallback onOpen;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final s = standing;
    final title = s.state == 'ok' ? 'Taskiem’s moderators changed a decision about your account' : standingTitle(s.state);
    // The app's callout, red, with Read as its button.
    return Semantics(
      liveRegion: true,
      child: TkCallout(
        leading: TkSquare('b-shield', color: look.red),
        title: title,
        sub: 'Read what Taskiem’s moderators decided',
        color: look.red,
        button: 'Read',
        semantics: 'Read what Taskiem’s moderators decided',
        onPressed: onOpen,
      ),
    );
  }
}
