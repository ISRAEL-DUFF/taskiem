// Smartos phase 4 (docs/spec/saved-smart-objects.md, "As built: phase 4";
// web/src/pages/SavedSuggest.tsx): suggestions, offered, never done for
// them.
//
//   - On the Saved page, a quiet note for each grouping the server offers:
//     "Adeyemi GTB and Adeyemi look like the same person." "Group them
//     under @adeyemi?" with Group (Add, into a Smarto there) and Not now,
//     which the server remembers.
//   - After paying a new account whose bank's checked name is a saved
//     person's: "Add this account to @adeyemi?" with Add it and No, on the
//     payment once paid (never while it is on its way; let go if it then
//     fails), and its line in the chat.
//
// The words are the server's.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../kit/kit.dart';
import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart';
import '../kit/mobile.dart' show tkInitials;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/motion.dart' show TkIn;
import '../kit/open_saved.dart' show TkTwoFaces;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'my_chat.dart' show sayFailure;

/// An offer's words as a note shows them: the first sentence its title,
/// the question under it ("Group them under @adeyemi?").
(String, String) offerLines(String words) {
  final i = words.indexOf('. ');
  if (i < 0) return (words, '');
  return (words.substring(0, i + 1), words.substring(i + 2));
}

/// What a suggestion's button says: Add into a Smarto there.
String groupWord(SavedSuggestion s) => s.into != null ? 'Add' : 'Group';

/// The toast once grouped.
String groupedWords(SavedSuggestion s, String name) => s.into != null ? 'Added to @$name' : 'Grouped under @$name';

/// The groupings offered now; none when they cannot be read (the page is
/// as it was).
Future<List<SavedSuggestion>> loadSuggestions(Auth auth, bool mine) async {
  try {
    return mine ? (await auth.api.listMySavedSuggestions()).suggestions : (await auth.api.listSavedSuggestions()).suggestions;
  } on Object {
    return const [];
  }
}

/// The groupings offered on the Saved page, each a quiet note. The page
/// reads them with its saved things ([loadSuggestions]) and shows this
/// only when there are some; one let go is given back to it through
/// [onChanged], and once one is grouped, [onGrouped] reads everything
/// again.
class SavedSuggestions extends StatefulWidget {
  const SavedSuggestions({super.key, required this.auth, required this.mine, required this.suggestions, required this.onChanged, required this.onGrouped});
  final Auth auth;
  final bool mine;
  final List<SavedSuggestion> suggestions;
  final ValueChanged<List<SavedSuggestion>> onChanged;
  final VoidCallback onGrouped;

  @override
  State<SavedSuggestions> createState() => _SavedSuggestionsState();
}

class _SavedSuggestionsState extends State<SavedSuggestions> {
  bool _busy = false;

  TaskiemApi get _a => widget.auth.api;
  List<SavedSuggestion> get _list => widget.suggestions;

  Future<void> _group(SavedSuggestion s) async {
    setState(() => _busy = true);
    try {
      final saved = widget.mine
          ? (await _a.groupMySavedSuggestion(body: GroupMySavedSuggestionRequest(key: s.key))).saved
          : (await _a.groupSavedSuggestion(body: GroupSavedSuggestionRequest(key: s.key))).saved;
      if (!mounted) return;
      showTkToast(context, groupedWords(s, saved.name));
      widget.onChanged([for (final x in _list) if (x.key != s.key) x]);
      widget.onGrouped();
    } on Object catch (e) {
      // Changed since: the offers as they are now.
      if (mounted) showTkToast(context, sayFailure(e), error: true);
      widget.onGrouped();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _notNow(SavedSuggestion s) async {
    setState(() => _busy = true);
    try {
      if (widget.mine) {
        await _a.dismissMySavedSuggestion(body: DismissMySavedSuggestionRequest(key: s.key));
      } else {
        await _a.dismissSavedSuggestion(body: DismissSavedSuggestionRequest(key: s.key));
      }
      if (mounted) widget.onChanged([for (final x in _list) if (x.key != s.key) x]);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_list.isEmpty) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final s in _list) ...[
          () {
            final (title, ask) = offerLines(s.words);
            final two = [if (s.into != null) s.into!.title, for (final x in s.things) x.title];
            final offer = groupWord(s);
            return Semantics(
              key: ValueKey('suggestion ${s.key}'),
              container: true,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(4, 14, 4, 6),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (two.length > 1) TkTwoFaces(two[0], two[1]) else if (two.isNotEmpty) TkFace(tkInitials(two.first), size: 46, name: two.first),
                    const SizedBox(width: 16),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(title, style: tkText(size: 16.5, weight: 600, lineHeight: 1.35, color: t.text)),
                          if (ask.isNotEmpty) Text(ask, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
                          Wrap(
                            spacing: 22,
                            children: [
                              TkInWords(label: offer, semantics: '$offer: @${s.name}', size: 15.5, flush: true, room: const EdgeInsets.symmetric(vertical: 10), onTap: _busy ? null : () => unawaited(_group(s))),
                              TkInWords(label: 'Not now', semantics: 'Not now: @${s.name}', size: 15.5, flush: true, quiet: true, room: const EdgeInsets.symmetric(vertical: 10), onTap: _busy ? null : () => unawaited(_notNow(s))),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
            );
          }(),
          const TkOpenLine(),
        ],
      ],
    );
  }
}

/// An offer's two answers, under its words, the yes first.
class _Answers extends StatelessWidget {
  const _Answers({required this.yes, required this.no, required this.busy, required this.onYes, required this.onNo, this.yesSemantics, this.noSemantics});
  final String yes;
  final String? yesSemantics;
  final String no;
  final String? noSemantics;
  final bool busy;
  final VoidCallback onYes;
  final VoidCallback onNo;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Wrap(
        spacing: 12,
        crossAxisAlignment: WrapCrossAlignment.center,
        children: [
          // Calm: actions in a note are green words; the page keeps its one
          // filled button.
          TkTextButton(label: yes, semantics: yesSemantics, onTap: busy ? null : onYes),
          TkTextButton(label: no, semantics: noSemantics, onTap: busy ? null : onNo),
        ],
      ),
    );
  }
}

/// Where an account added went, as the done note says it: its own name,
/// and why its name is not checked yet when the bank could not say.
String addedSub(String part, String problem) => problem.isEmpty ? 'As @$part, for next time' : 'As @$part. Name not checked yet: $problem';

/// The offer on a payment that is paid; null for none (or when it
/// cannot be read just now).
Future<AddToSavedOffer?> addToOfferOf(Auth auth, String payment) async {
  try {
    return (await auth.api.getAddToSaved(id: payment)).offer;
  } on Object {
    return null;
  }
}

/// "Add this account to @adeyemi?" under a payment that has gone
/// ([addToOfferOf] read it): a quiet note with Add it and No; once added,
/// where it went. After No, [onGone].
class AddToSavedNote extends StatefulWidget {
  const AddToSavedNote({super.key, required this.auth, required this.offer, this.inLine = false, this.onGone});
  final Auth auth;
  final AddToSavedOffer offer;

  /// Under the payment's own line in a chat: plain words under a hairline.
  final bool inLine;
  final VoidCallback? onGone;

  @override
  State<AddToSavedNote> createState() => _AddToSavedNoteState();
}

class _AddToSavedNoteState extends State<AddToSavedNote> {
  // Answered yes: the account's name once added, and where; why its name
  // is not checked yet, when the bank could not say.
  String? _done;
  String _into = '';
  String _problem = '';
  bool _busy = false;

  Future<void> _answer(bool yes) async {
    final x = widget.offer;
    setState(() => _busy = true);
    try {
      final r = await widget.auth.api.answerAddToSaved(id: x.payment, body: AnswerAddToSavedRequest(answer: yes ? 'yes' : 'no'));
      if (!mounted) return;
      if (!yes) {
        widget.onGone?.call();
        return;
      }
      setState(() => (_done = r?.added.name ?? x.newName, _into = r?.saved.name ?? x.into.name, _problem = (r?.checkProblem ?? '').trim()));
    } on Object catch (e) {
      if (!mounted) return;
      showTkToast(context, sayFailure(e), error: true);
      // Not offered any more (answered elsewhere, saved since, no longer
      // paid): the note goes.
      if (e is ApiError && e.status == 409) widget.onGone?.call();
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final x = widget.offer;
    final look = TkLook.of(context);
    if (widget.inLine) return _line(context, x);
    if (_done != null) {
      return TkCallout(
        key: const ValueKey('add-to-saved done'),
        leading: TkSquare('b-check', color: look.lime),
        title: 'Added to @$_into',
        sub: addedSub(_done!, _problem),
        subLines: 3,
        color: look.lime,
      );
    }
    return Semantics(
      container: true,
      child: TkCallout(
        key: const ValueKey('add-to-saved'),
        leading: TkSquare('b-list', color: look.teal),
        title: x.words,
        sub: x.sub,
        color: look.teal,
        subLines: 3,
        foot: _Answers(
          yes: 'Add it',
          yesSemantics: 'Add it to @${x.into.name}',
          no: 'No',
          noSemantics: 'No, not to @${x.into.name}',
          busy: _busy,
          onYes: () => unawaited(_answer(true)),
          onNo: () => unawaited(_answer(false)),
        ),
      ),
    );
  }

  Widget _line(BuildContext context, AddToSavedOffer x) {
    final t = TkTheme.tokens(context);
    final done = _done;
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    Widget title(String words) => Text(words, style: tkText(size: 14, weight: 600, lineHeight: 1.35, color: t.text));
    return Semantics(
      container: true,
      child: Container(
        key: ValueKey(done != null ? 'add-to-saved done' : 'add-to-saved'),
        width: double.infinity,
        margin: const EdgeInsets.only(top: 7),
        padding: EdgeInsets.only(top: 9, bottom: done != null ? 3 : 0),
        decoration: BoxDecoration(border: Border(top: BorderSide(color: TkPaperLook.of(context).rule))),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: done != null
              ? [
                  Row(
                    children: [
                      TkIn.pop(child: TkIcon('b-check', size: 16, stroke: 2.4, color: TkPaperLook.of(context).good)),
                      const SizedBox(width: 7),
                      Expanded(child: title('Added to @$_into')),
                    ],
                  ),
                  Text(addedSub(done, _problem), style: quiet),
                ]
              : [
                  title(x.words),
                  if (x.sub.isNotEmpty) Text(x.sub, style: quiet),
                  Wrap(
                    spacing: 26,
                    children: [
                      TkSlipWord(slipAnswer('No', _busy ? null : () => unawaited(_answer(false)), said: 'No, not to @${x.into.name}', quiet: true), close: true),
                      TkSlipWord(slipAnswer('Add it', _busy ? null : () => unawaited(_answer(true)), said: 'Add it to @${x.into.name}'), close: true),
                    ],
                  ),
                ],
        ),
      ),
    );
  }
}
