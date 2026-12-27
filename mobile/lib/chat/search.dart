// Search in a conversation (what web/src/pages/ChatSearch.tsx and
// DayPicker.tsx do), in the open look (docs/spec/mobile-app-look.md): a page
// with the box fixed under its head, a row that opens a calendar to go to a
// day, and the messages found as rows (who, when, and the words around the
// hit, marked). A row, or a day, takes the conversation to that message.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkSearchBox;
import '../kit/mobile.dart';
import '../kit/open.dart' show TkOpen, tkStandOut;
import '../kit/open_money.dart' show TkGoes, TkWrong, showTkOpenSheet;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkSheet;
import '../kit/tap_area.dart';
import '../theme/theme.dart';
import 'words.dart';

/// Opens the search over the conversation: `.chat-info`'s `slide-side`
/// (in from 16 px to the right, 0.2 s), gone at once when closed.
Future<void> showChatSearch(
  BuildContext context, {
  required String name,
  required Future<List<LinkMessage>> Function(String q) search,
  required ValueChanged<String> onJump,
  required Future<String?> Function(String day) firstOn,
  required DateTime Function() now,
}) {
  return Navigator.of(context).push<void>(
    sideRoute((context) => ChatSearchScreen(name: name, search: search, onJump: onJump, firstOn: firstOn, now: now), context),
  );
}

/// `.chat-info { animation: slide-side 0.2s ease-out }`: a panel over the
/// conversation, in from 16 px to the right, gone at once when closed.
PageRouteBuilder<T> sideRoute<T>(WidgetBuilder builder, BuildContext context) {
  final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
  return PageRouteBuilder<T>(
      transitionDuration: still ? Duration.zero : const Duration(milliseconds: 200),
      reverseTransitionDuration: Duration.zero,
      pageBuilder: (context, _, _) => builder(context),
      transitionsBuilder: (context, a, _, child) {
        final e = CurvedAnimation(parent: a, curve: Curves.easeOut);
        return FadeTransition(
          opacity: e,
          child: AnimatedBuilder(
            animation: e,
            builder: (context, child) => Transform.translate(offset: Offset(16 * (1 - e.value), 0), child: child),
            child: child,
          ),
        );
      },
  );
}

class ChatSearchScreen extends StatefulWidget {
  const ChatSearchScreen({super.key, required this.name, required this.search, required this.onJump, required this.firstOn, required this.now});

  /// The business the conversation is with.
  final String name;

  /// The messages that say [q] (GET …/messages?q=).
  final Future<List<LinkMessage>> Function(String q) search;

  /// Go to a message of the thread (the screen has closed).
  final ValueChanged<String> onJump;

  /// The first message on the day or after it, if any.
  final Future<String?> Function(String day) firstOn;
  final DateTime Function() now;

  @override
  State<ChatSearchScreen> createState() => _ChatSearchScreenState();
}

class _ChatSearchScreenState extends State<ChatSearchScreen> {
  final _q = TextEditingController();
  Timer? _soon;
  List<LinkMessage>? _found;
  String? _error;

  String get _query => _q.text.trim();

  @override
  void initState() {
    super.initState();
    _q.addListener(_typed);
  }

  @override
  void dispose() {
    _soon?.cancel();
    _q.dispose();
    super.dispose();
  }

  /// Searched a moment after the typing stops; an older answer never
  /// replaces a newer.
  void _typed() {
    _soon?.cancel();
    final q = _query;
    setState(() {
      _error = null;
      if (q.length < 2) _found = null;
    });
    if (q.length < 2) return;
    _soon = Timer(const Duration(milliseconds: 250), () {
      widget.search(q).then((r) {
        if (mounted && _query == q) setState(() => _found = r);
      }, onError: (Object e) {
        if (mounted && _query == q) setState(() => _error = _say(e));
      });
    });
  }

  String _say(Object e) => e is ApiError ? e.message : 'You’re offline. Try again when you’re back online.';

  void _jump(String id) {
    Navigator.of(context).pop();
    widget.onJump(id);
  }

  Future<void> _day() async {
    final id = await showTkOpenSheet<String>(context, (_) => _GoToDay(name: widget.name, today: startOfDay(widget.now().toLocal()), firstOn: widget.firstOn, say: _say));
    if (id != null && mounted) _jump(id);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final q = _query;
    final found = _found;
    return TkPageScreen(
      title: 'Search messages',
      under: TkSearchBox(controller: _q, hint: 'Search', label: 'Search messages in ${widget.name}', margin: const EdgeInsets.fromLTRB(20, 4, 20, 8)),
      children: [
        TkSection(inset: 56, children: [TkListRow(title: 'Go to a day', sub: 'See the chat from that day on', icon: 'b-calendar', trailing: const TkGoes(), onTap: _day)]),
        if (_error != null) TkWrong(_error!),
        if (q.length < 2)
          _Middle('Search for messages within ${widget.name}.')
        else if (found == null) ...[
          if (_error == null) const _Middle('Searching…'),
        ] else if (found.isEmpty)
          const _Middle('No messages say that.')
        else
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 6, 4, 2),
                child: Semantics(liveRegion: true, child: Text('${found.length} ${found.length == 1 ? 'message' : 'messages'} found', style: tkText(size: 14.5, lineHeight: 1.4, color: TkTheme.tokens(context).muted))),
              ),
              TkPanel(inset: 4, children: [for (final m in found) _Result(m: m, name: widget.name, query: q, now: widget.now(), onTap: () => _jump(m.id))]),
            ],
          ),
      ],
    );
  }
}

/// A quiet line in the middle of the page.
class _Middle extends StatelessWidget {
  const _Middle(this.words);
  final String words;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(24, 40, 24, 28),
    child: Semantics(liveRegion: true, child: Text(words, textAlign: TextAlign.center, style: tkText(size: 16, lineHeight: 1.45, color: TkTheme.tokens(context).muted))),
  );
}

/// Who and when, then the words around the hit, the found words picked out,
/// three lines at most.
class _Result extends StatelessWidget {
  const _Result({required this.m, required this.name, required this.query, required this.now, required this.onTap});
  final LinkMessage m;
  final String name;
  final String query;
  final DateTime now;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final who = m.mine ? 'You' : (m.senderName ?? name);
    final words = around(m.body ?? previewLine(m, name), query);
    final whoLine = Text(who, style: tkText(size: 17, weight: 500, lineHeight: 1.3, color: t.text));
    final when = Text(whenWords(m.createdAt, now), style: tkText(size: 13, lineHeight: 1.3, color: t.muted));
    return MergeSemantics(
      child: Semantics(
        button: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(4, 14, 4, 14),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // When, under the name with large text.
                if (MediaQuery.textScalerOf(context).scale(10) > 13) ...[whoLine, when] else Row(crossAxisAlignment: CrossAxisAlignment.baseline, textBaseline: TextBaseline.alphabetic, children: [Expanded(child: whoLine), const SizedBox(width: 12), when]),
                const SizedBox(height: 3),
                Text.rich(
                  TextSpan(children: [for (final p in highlight(words, query)) TextSpan(text: p.text, style: p.hit ? tkStandOut(t.text) : null)]),
                  maxLines: 3,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: 15.5, lineHeight: 1.42, color: t.muted),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// Go to a day: the calendar in a sheet. A day pressed finds the first
/// message on it or after it and gives it back; none says so here, so
/// another day can be pressed.
class _GoToDay extends StatefulWidget {
  const _GoToDay({required this.name, required this.today, required this.firstOn, required this.say});
  final String name;
  final DateTime today;
  final Future<String?> Function(String day) firstOn;
  final String Function(Object e) say;

  @override
  State<_GoToDay> createState() => _GoToDayState();
}

class _GoToDayState extends State<_GoToDay> {
  String _wrong = '';
  bool _busy = false;

  Future<void> _pick(DateTime d) async {
    if (_busy) return;
    // Put away while it is found: what is under it stays.
    final route = ModalRoute.of(context);
    setState(() => (_busy = true, _wrong = ''));
    String? id;
    var wrong = 'No messages on or after that day.';
    try {
      id = await widget.firstOn(dayKey(d));
    } on Object catch (e) {
      wrong = widget.say(e);
    }
    if (!mounted || !(route?.isCurrent ?? true)) return;
    if (id != null) return Navigator.of(context).pop(id);
    setState(() => (_busy = false, _wrong = wrong));
  }

  @override
  Widget build(BuildContext context) => TkAppLook(
    child: TkSheet(
      title: 'Go to a day',
      crumb: 'Your chat with ${widget.name}',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 4, 16, 18 + MediaQuery.paddingOf(context).bottom),
        children: [
          _DayPicker(today: widget.today, onPick: _pick),
          if (_wrong.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 10), child: TkWrong(_wrong)),
        ],
      ),
    ),
  );
}

/// DayPicker.tsx: the month with its arrows, the week's days, round day
/// buttons, today filled in, the days after today dimmed and not to be
/// chosen.
class _DayPicker extends StatefulWidget {
  const _DayPicker({required this.today, required this.onPick});
  final DateTime today;
  final ValueChanged<DateTime> onPick;

  @override
  State<_DayPicker> createState() => _DayPickerState();
}

class _DayPickerState extends State<_DayPicker> {
  late DateTime _focus = widget.today;

  void _go(DateTime to) => setState(() => _focus = to.isAfter(widget.today) ? widget.today : to);

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final today = widget.today;
    final weeks = monthGrid(_focus.year, _focus.month);
    final month = monthLabel(_focus);
    final canNext = !sameMonth(_focus, today) && _focus.isBefore(today);
    Widget arrow(String label, String icon, bool enabled, VoidCallback onTap) => TapArea(child: Semantics(
      button: true,
      enabled: enabled,
      label: label,
      onTap: enabled ? onTap : null,
      excludeSemantics: true,
      child: GestureDetector(
        onTap: enabled ? onTap : null,
        child: SizedBox(
          width: 44,
          height: 48,
          child: Center(
            child: Opacity(opacity: enabled ? 1 : 0.4, child: TkIcon(icon, size: 21, color: enabled ? t.text : t.muted)),
          ),
        ),
      ),
    ));
    return Semantics(
      container: true,
      label: 'Go to a day',
      explicitChildNodes: true,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // `.dp-head { padding: 4px 2px 8px; gap: 2px }`
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Row(
                children: [
                  Expanded(
                    child: Semantics(liveRegion: true, child: Text(month, style: tkText(size: 17, weight: 600, color: t.text))),
                  ),
                  arrow('Previous month', 'back', true, () => _go(addMonths(_focus, -1))),
                  const SizedBox(width: 2),
                  arrow('Next month', 'chevron', canNext, () => _go(addMonths(_focus, 1))),
                ],
              ),
            ),
            Container(
              constraints: const BoxConstraints(minHeight: 32),
              padding: const EdgeInsets.only(bottom: 4),
              child: Row(
                children: [
                  for (final w in weekdays)
                    Expanded(
                      child: Semantics(
                        label: w,
                        excludeSemantics: true,
                        child: Center(
                          child: FittedBox(fit: BoxFit.scaleDown, child: Text(w.substring(0, 3), style: tkText(size: 13, weight: 500, color: t.muted))),
                        ),
                      ),
                    ),
                ],
              ),
            ),
            for (final w in weeks)
              SizedBox(
                height: 48,
                child: Row(
                  children: [
                    for (final d in w)
                      Expanded(
                        child: _Day(d: d, today: sameDay(d, today), other: !sameMonth(d, _focus), future: d.isAfter(today), onTap: () => widget.onPick(d)),
                      ),
                  ],
                ),
              ),
          ],
        ),
      ),
    );
  }
}

/// A day: a round of 40 in the whole of its place on the grid; today
/// filled; another month's muted; after today dimmed and not to be chosen.
class _Day extends StatelessWidget {
  const _Day({required this.d, required this.today, required this.other, required this.future, required this.onTap});
  final DateTime d;
  final bool today;
  final bool other;
  final bool future;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final ink = today ? t.primaryText : (other || future ? t.muted : t.text);
    return Semantics(
      button: true,
      enabled: !future,
      label: calendarDayLabel(d),
      onTap: future ? null : onTap,
      // A day of the month's grid, as wide as a seventh of the sheet.
      identifier: 'calendar-day',
      excludeSemantics: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: future ? null : onTap,
        child: Opacity(
          opacity: future ? 0.4 : 1,
          child: Center(child: Container(
            width: 40,
            height: 40,
            alignment: Alignment.center,
            decoration: BoxDecoration(color: today ? t.primary : null, shape: BoxShape.circle),
            child: FittedBox(fit: BoxFit.scaleDown, child: Text(
              '${d.day}',
              style: tkText(size: 16, weight: today ? 600 : 400, lineHeight: 1.2, color: ink).copyWith(fontFeatures: const [FontFeature.tabularFigures()]),
            )),
          )),
        ),
      ),
    );
  }
}
