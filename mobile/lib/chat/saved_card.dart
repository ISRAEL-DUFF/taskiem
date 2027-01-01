// A saved thing shared in a chat (saved objects S1, part 3; saved-objects
// §6.2): a copy of it as it was sent, a slip of paper folded to its kind,
// its title and what it is, opening to each detail with Copy beside it, and
// Save this for whoever received it, as a saved thing of their own. And
// sending one: once, then again with the sender's yes when the server asks
// for one before sharing what is sensitive (409 confirm_share).

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/modal.dart';
import '../kit/motion.dart' show tkStill;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/slip.dart';
import '../theme/theme.dart';
import 'groups.dart' show askSure;
import 'pay_transfer.dart' show spacedNumber;
import 'saved_accounts.dart';

/// What kind of saved thing it is ("Bank account"; a made-up kind's own
/// name, "Car").
String savedCardKind(SavedCard c) => switch (c.kind) {
  'bank_account' => 'Bank account',
  'person' => 'Person',
  'place' => 'Place',
  'text' => 'Text',
  'provider_account' => 'Account with a provider',
  'custom' => c.kindName ?? 'Saved',
  _ => 'Saved',
};

/// The first detail that is not the title ("Guaranty Trust Bank").
String _first(SavedCard c) => c.kind == 'text' || c.lines.isEmpty ? '' : c.lines.first.value.split('\n').first;

/// What a folded card says, in one line: "Bank account · Guaranty Trust
/// Bank".
String savedCardSub(SavedCard c) => [savedCardKind(c), if (_first(c).isNotEmpty) _first(c)].join(' · ');

/// A saved thing's card, a slip of paper: its kind and the time, its title
/// and what it is; pressed, it opens to who shared it and each detail with
/// Copy, and under the seam Save this.
class SavedCardView extends StatefulWidget {
  const SavedCardView({super.key, required this.card, required this.mine, this.onSave, this.time, this.over = const [], this.words = '', this.clipped = false});
  final SavedCard card;

  /// Sent by the one reading it: no Save this.
  final bool mine;

  /// Save this (saveSavedCard); none, no answer.
  final VoidCallback? onSave;

  /// The time (and ticks), at the top's end.
  final Widget? time;

  /// Over it on the slip (Forwarded, the message it answers).
  final List<Widget> over;

  /// Words sent with it.
  final String words;

  /// Under a message's paper clip: its words start clear of it.
  final bool clipped;

  @override
  State<SavedCardView> createState() => _SavedCardViewState();
}

class _SavedCardViewState extends State<SavedCardView> {
  bool _open = false;

  void _turn() => setState(() => _open = !_open);

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = widget.card;
    final icon = c.kind == 'custom' ? 'b-box' : (savedKinds[c.kind]?.icon ?? 'b-note');
    final chevron = AnimatedRotation(
      turns: _open ? 0.75 : 0.25,
      duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 220),
      curve: Tk.ease,
      child: TkIcon('chevron', size: 16, color: t.muted),
    );
    return Semantics(
      container: true,
      explicitChildNodes: true,
      child: TkSlipGrow(
        child: TkSlip(
          under: _open && !widget.mine && widget.onSave != null ? TkSlipStub([TkSlipAnswers([slipAnswer('Save this', widget.onSave)], start: true)]) : null,
          child: Padding(
            padding: EdgeInsets.only(left: widget.clipped ? 20 : 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                ...widget.over,
                Semantics(
                  container: true,
                  button: true,
                  label: '${c.title}, shared. ${savedCardSub(c)}. ${_open ? 'Show less' : 'Show details'}',
                  excludeSemantics: true,
                  onTap: _turn,
                  child: TkPress(
                    scale: 0.985,
                    onTap: _turn,
                    child: ConstrainedBox(
                      constraints: const BoxConstraints(minHeight: 48),
                      child: TkSlipTop(
                        icon: icon,
                        label: savedCardKind(c),
                        time: widget.time,
                        title: c.title,
                        big: true,
                        under: _open ? 'Shared as @${c.name}' : _first(c),
                        end: Padding(padding: const EdgeInsets.only(top: 15), child: chevron),
                      ),
                    ),
                  ),
                ),
                if (_open) ...[
                  const TkSlipRule(),
                  for (final l in c.lines) _line(l),
                ],
                if (widget.words.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: Text(widget.words, style: tkText(size: 15, lineHeight: 1.4, color: t.text))),
              ],
            ),
          ),
        ),
      ),
    );
  }

  /// One detail; Copy beside it, not on one's own masked line (nothing
  /// there to copy).
  Widget _line(SavedCardLinesItem l) {
    final text = l.label == 'Text';
    final what = text ? 'the text' : l.label.toLowerCase();
    // An account number large, in groups, as it is read out.
    final number = RegExp(r'^\d{10}$').hasMatch(l.value.trim()) && what.contains('account');
    return TkSlipCopy(
      label: text ? '' : l.label,
      words: number ? spacedNumber(l.value) : l.value,
      spoken: number ? l.value.trim().split('').join(' ') : null,
      big: number,
      copy: 'Copy $what',
      onCopy: widget.mine && l.sensitive == true
          ? null
          : () async {
              await Clipboard.setData(ClipboardData(text: l.value));
              if (mounted) showTkToast(context, '${what[0].toUpperCase()}${what.substring(1)} copied');
            },
    );
  }
}

/// Save this: a card shared with the person, saved as their own (or, read
/// in a business's chat, [mine] false, the business's), in the sheet that
/// saves one, filled from the card to change before saving.
Future<void> saveSavedCard(BuildContext context, Auth auth, SavedCard c, {bool mine = true}) async {
  // The business's only for whoever may manage its saved things.
  mine = mine || !auth.can('saved.manage');
  final api = SavedApi(auth, mine);
  final done = c.kind == 'bank_account'
      ? (await showTkOpenSheet<String>(context, (_) => SavedAccountSheet(api: api, checks: !api.mine, start: c))) != null
      // A made-up kind's card is kept as a text of its lines: the receiver
      // has no such kind.
      : (await showTkOpenSheet<bool>(context, (_) => SavedThingSheet(api: api, kind: c.kind == 'custom' ? 'text' : c.kind, start: c))) == true;
  if (done && context.mounted) showTkToast(context, mine ? 'Saved as yours' : 'Saved for the business');
}

/// Sends a saved thing as a card: once, and when the server asks for a yes
/// to sharing what is sensitive in it, [ask]s in its words ("Share Mum's
/// account details with them?") and sends again with it. Null when the
/// sender said no.
Future<T?> sendSaved<T>(Future<T> Function(bool confirm) send, Future<bool> Function(String question) ask) async {
  try {
    return await send(false);
  } on ApiError catch (e) {
    if (e.status != 409 || !e.has('confirm_share')) rethrow;
    return await ask(e.message) ? send(true) : null;
  }
}

/// The sender asked, in a sheet, before sharing what is sensitive.
Future<bool> Function(String question) askShare(BuildContext context) =>
    (question) async => context.mounted && await askSure(context, title: question, ok: 'Share', icon: 'b-shield');
