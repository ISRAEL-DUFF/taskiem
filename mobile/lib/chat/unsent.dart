// What a chat with a business, a customer, a person or a group keeps of what
// was done on this phone, the same way for the four:
//
//   - a message written here that could not go stays in the thread as Not
//     sent, with Retry and Delete, as in a linked business's chat
//     (conversation.dart). Kept while the app is open, so leaving the chat
//     does not lose it; not on the phone's disk;
//   - what was sent, changed or deleted here (or told live) while a page of
//     messages was being read is put over that page, which was asked for
//     before it.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/icon.dart' show TkIcon;
import '../kit/kit.dart';
import '../kit/photo_bubble.dart';
import '../theme/theme.dart';
import 'attachments.dart' show PickedFile;

/// Said of a message refused for its rate, as in a linked business's chat.
const tooFastToRetry = 'You are sending too fast. Wait a moment and tap Retry.';

/// A message written here, on its way or not sent. Its client id makes a
/// retry the same message to the server, never a second one.
class Unsent {
  Unsent(this.client, this.words, this.at, {this.file, this.replyTo, this.mentions = const [], this.preview, this.line, this.offer = false});
  final String client;
  final String words;
  final DateTime at;
  final PickedFile? file;

  /// The id of the message it answers.
  final String? replyTo;

  /// The members it mentions (a group's), and its link's card as chosen.
  final List<String> mentions;
  final Object? preview;

  /// The line it goes on, to a customer on both, and whether it is an offer.
  final String? line;
  final bool offer;

  /// It could not go, and why.
  bool failed = false;
  String error = '';

  /// The thread's id for it until the server gives its own.
  String get id => 'local-$client';
}

/// One chat's messages not sent yet, in the order they were written.
class UnsentList {
  UnsentList._();

  static final _kept = Expando<Map<String, UnsentList>>();

  /// [chat]'s, for who is signed in now ([business]: and in this business).
  static UnsentList of(Auth auth, String chat, {bool business = false}) {
    final whose = '${auth.me?.user?.id ?? ''}|${business ? auth.me?.tenantId ?? '' : ''}|$chat';
    return (_kept[auth] ??= {}).putIfAbsent(whose, UnsentList._);
  }

  final lines = <Unsent>[];

  /// The chat's screens open now: told of each change, with the server's
  /// copy when one went (the chat it was sent from may be closed, and
  /// opened again, by then).
  final _open = <void Function(Object? sent)>{};
  void follow(void Function(Object? sent) f) => _open.add(f);
  void leave(void Function(Object? sent) f) => _open.remove(f);

  /// On its way: written now, or tried again.
  void going(Unsent u) {
    u.failed = false;
    if (!lines.contains(u)) lines.add(u);
    _tell(null);
  }

  void went(Unsent u, Object sent) {
    lines.remove(u);
    _tell(sent);
  }

  void failed(Unsent u, String why) {
    u.failed = true;
    u.error = why;
    _tell(null);
  }

  /// Delete, on one not sent.
  void drop(Unsent u) {
    lines.remove(u);
    _tell(null);
  }

  void _tell(Object? sent) {
    for (final f in [..._open]) {
      f(sent);
    }
  }
}

/// What changed in a thread since a page of it was asked for. [T] is a line
/// of the thread; null, one that is gone.
class SinceAsked<T> {
  int _asked = 0;
  int _shown = 0;
  final _changed = <String, (int, T?)>{};

  /// A page is asked for now: its turn, for [over].
  int ask() => ++_asked;

  /// Sent, changed, told live, or gone ([line] null).
  void put(String id, T? line) => _changed[id] = (_asked, line);

  /// Whether a page asked for after [turn]'s is shown already: its answer is
  /// older than what shows.
  bool late(int turn) => turn < _shown;

  /// The thread was emptied: a page still being read is of before it.
  void drop() => _shown = ++_asked;

  /// The [page] asked for at [turn], with what changed since over it: a
  /// message only the thread has ([shown]) is added where it was shown.
  List<T> over(List<T> page, int turn, {required String Function(T) id, required List<T> shown}) {
    _shown = turn;
    _changed.removeWhere((_, c) => c.$1 < turn);
    if (_changed.isEmpty) return page;
    final there = {for (final l in [...page, ...shown]) id(l)};
    return [
      for (final l in page)
        if (!_changed.containsKey(id(l))) l,
      for (final e in _changed.entries)
        if (e.value.$2 case final line? when there.contains(e.key)) line,
    ];
  }
}

/// In the ticks' place on a message that did not go.
class NotSentMark extends StatelessWidget {
  const NotSentMark({super.key});

  @override
  Widget build(BuildContext context) =>
      Semantics(label: 'Not sent', child: Text('!', style: tkText(size: 11, weight: 700, lineHeight: 16 / 11, color: TkPhotoInk.danger(context))));
}

/// A message that did not go, with Retry and Delete under it.
class NotSent extends StatelessWidget {
  const NotSent({super.key, required this.error, required this.onRetry, required this.onDelete, required this.child});
  final String error;
  final VoidCallback? onRetry;
  final VoidCallback? onDelete;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    Widget way(String label, String icon, VoidCallback? onTap) => Semantics(
      button: true,
      label: label,
      child: TkPress(
        onTap: onTap,
        child: SizedBox(
          width: 32,
          height: 32,
          child: Center(child: TkIcon(icon, size: 16, color: t.danger)),
        ),
      ),
    );
    return Column(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        child,
        Padding(
          padding: const EdgeInsets.only(top: 4),
          child: Semantics(
            liveRegion: true,
            label: 'Not sent. $error',
            child: Row(mainAxisSize: MainAxisSize.min, children: [way('Retry', 'retry', onRetry), way('Delete', 'trash', onDelete)]),
          ),
        ),
      ],
    );
  }
}
