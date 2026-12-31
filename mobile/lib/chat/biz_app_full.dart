// A company's longer answer, opened from its card's Open (docs/spec/
// business-apps.md §6.9): its parts one under another, drawn as on the card,
// read once and never kept in the chat. A button pressed goes back to the
// chat with what was answered.

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show TaskiemMessage;
import '../app/auth.dart';
import '../kit/page.dart' show TkPageScreen;
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show tkOnLine;
import '../theme/theme.dart';
import 'biz_app_card.dart';
import 'biz_apps.dart' show AppMark;
import 'words.dart' show clock, dayInWords;

class AppFullPage extends StatefulWidget {
  const AppFullPage({super.key, required this.auth, required this.card, required this.now, required this.onSaid});
  final Auth auth;

  /// Of view full, or an ordinary answer when that is all it said.
  final AppCardData card;
  final DateTime Function() now;

  /// What a button answered once this page was left: for the chat all the
  /// same. Still open, it is given back as the page closes.
  final void Function(List<TaskiemMessage> messages) onSaid;

  @override
  State<AppFullPage> createState() => _AppFullPageState();
}

class _AppFullPageState extends State<AppFullPage> {
  // Its parts are drawn apart: one press at a time over all of them.
  final _lock = ValueNotifier(false);

  Auth get auth => widget.auth;
  AppCardData get card => widget.card;
  DateTime Function() get now => widget.now;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final route = ModalRoute.of(context);
    final f = card.full, at = card.at;
    final day = at == null ? '' : dayInWords(at, now());
    // Drawn by the card itself, without its paper.
    Widget part(String view, {AppJson? answer, List<AppJson> buttons = const []}) => AppChatCard(
      auth: auth,
      card: AppCardData({'view': view, 'handle': card.handle, 'name': card.name, 'colour': card.colour, 'answer': answer, 'buttons': buttons, 'at': at?.toIso8601String()}),
      now: now,
      lock: _lock,
      onSaid: (got) {
        if (got.isEmpty) return;
        if (route != null && route.isCurrent) {
          route.navigator!.pop<List<TaskiemMessage>>(got);
        } else {
          widget.onSaid(got);
        }
      },
      onChanged: () async {},
    );
    final sections = f?.sections ?? [card.raw];
    final buttons = f?.buttons ?? const <AppJson>[];
    return TkPageScreen(
      title: card.name,
      lead: AppMark(name: card.name, colour: card.colour, size: 46),
      sub: at == null ? null : '${day[0].toUpperCase()}${day.substring(1)}, ${clock(at)}',
      foot: buttons.isEmpty ? null : part('foot', buttons: buttons),
      children: [
        if (f != null && f.title.isNotEmpty)
          tkOnLine(
            Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Semantics(header: true, child: Text(f.title, style: tkText(size: 21, weight: 650, lineHeight: 1.25, color: t.text))),
                if (f.sub.isNotEmpty) Text(f.sub, style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
              ],
            ),
          ),
        for (final s in sections) tkOnLine(Padding(padding: const EdgeInsets.only(top: 14, bottom: 6), child: part('section', answer: s))),
      ],
    );
  }
}
