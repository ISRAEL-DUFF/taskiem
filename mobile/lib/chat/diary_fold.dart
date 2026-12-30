// Notices folded (docs/spec/mobile-app-look.md, "Notices"; drawn 11
// December 2026; web/src/pages/Conversation.tsx DiaryRun): one order, one
// line, its latest step, that opens to show each step and its time; other
// changes made close together (5 minutes, one day) one line, the newest,
// with "and 2 earlier changes" to unfold the rest. The Taskiem chat and a
// business chat fold their diary lines the same way.

import 'package:flutter/widgets.dart';

import '../kit/look.dart' show tkTabular;
import '../kit/motion.dart' show TkIn;
import '../kit/slip.dart' show TkSlipGrow;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'cards.dart' show DiaryLine;
import 'words.dart' show clock, dayLabel;

/// Conversation.tsx DIARY_RUN_MS: diary lines this close are one line.
const diaryRunGap = Duration(minutes: 5);

/// A thread's diary lines folded: [at] is, by the id of the message where
/// a fold is drawn, the ids of its lines (oldest first); [hidden] are the
/// lines drawn inside a fold elsewhere; [orders] the folds that are one
/// order's steps.
class DiaryFolds {
  const DiaryFolds(this.at, this.hidden, this.orders);
  final Map<String, List<String>> at;
  final Set<String> hidden;
  final Set<String> orders;

  bool has(String id) => at.containsKey(id) || hidden.contains(id);

  /// Where a line is drawn: its fold's, when it is folded into another.
  String drawnAt(String id) {
    if (!hidden.contains(id)) return id;
    for (final e in at.entries) {
      if (e.value.contains(id)) return e.key;
    }
    return id;
  }

  /// The unread mark over the line it is drawn in (a thread looks for the
  /// mark until it is built).
  ({String id, int count})? unread(({String id, int count})? u) => u == null ? null : (id: drawnAt(u.id), count: u.count);
}

/// Folds a thread's diary lines: one order's lines (the same reference, on
/// one day) are one line where its latest step is; other diary lines next
/// to one another, each within 5 minutes of the one before on one day, are
/// one line where the first of them is (an order's line between them does
/// not part them, as it is drawn where its latest step is).
DiaryFolds foldDiary<T>(
  List<T> items, {
  required String Function(T) id,
  required DateTime Function(T) at,
  required bool Function(T) diary,
  required String? Function(T) order,
  required DateTime now,
}) {
  final folds = <String, List<String>>{};
  final hidden = <String>{};
  final orders = <String>{};
  final byOrder = <String, List<T>>{};
  for (final x in items) {
    final ref = order(x);
    if (diary(x) && ref != null && ref.isNotEmpty) byOrder.putIfAbsent('${dayLabel(at(x), now)}|$ref', () => []).add(x);
  }
  for (final g in byOrder.values) {
    final lead = id(g.last);
    folds[lead] = [for (final x in g) id(x)];
    orders.add(lead);
    for (final x in g.take(g.length - 1)) {
      hidden.add(id(x));
    }
  }
  List<String>? run;
  T? last;
  for (final x in items) {
    if (!diary(x)) {
      run = null;
      continue;
    }
    final ref = order(x);
    if (ref != null && ref.isNotEmpty) continue;
    final l = last;
    if (run != null && l != null && dayLabel(at(l), now) == dayLabel(at(x), now) && at(x).difference(at(l)) <= diaryRunGap) {
      run.add(id(x));
      hidden.add(id(x));
    } else {
      run = [id(x)];
      folds[id(x)] = run;
    }
    last = x;
  }
  return DiaryFolds(folds, hidden, orders);
}

/// One line of a fold: its words, when, the order's step it is, and how it
/// is drawn alone (a payment's line says how it stands).
class DiaryEntry {
  const DiaryEntry({required this.words, required this.at, this.step, required this.line});
  final String words;
  final DateTime at;
  final String? step;

  /// The line drawn alone, [more] inside it under its words.
  final Widget Function({Widget? more}) line;
}

/// An order's step as its fold lists it: "You accepted it", "Ready", "On
/// its way"; a step with no short words, the line's own.
String orderStepLabel(String? step, String words) => switch (step) {
  'accept' => 'You accepted it',
  'decline' => 'You declined it',
  'ready' => 'Ready',
  'dispatched' => 'On its way',
  'delivered' => 'Delivered',
  'cancel' => 'Cancelled',
  _ => words,
};

/// A fold drawn: one line, or an order's steps, or a run of changes.
class DiaryFold extends StatefulWidget {
  const DiaryFold({super.key, required this.entries, this.order = false});
  final List<DiaryEntry> entries;

  /// One order's steps: the latest step's line, "3 steps · see them"
  /// opening the steps with their times inside it.
  final bool order;

  @override
  State<DiaryFold> createState() => _DiaryFoldState();
}

class _DiaryFoldState extends State<DiaryFold> {
  bool _open = false;

  void _toggle() => setState(() => _open = !_open);

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final accent = TkLook.of(context).accent;
    final entries = widget.entries;
    final lead = entries.last;
    if (entries.length == 1) return lead.line();
    if (widget.order) {
      final n = entries.length;
      return DiaryLine(
        words: lead.words,
        when: 'You, ${clock(lead.at)}. $n steps',
        time: clock(lead.at),
        onTap: _toggle,
        semantics: true,
        more: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Semantics(
                button: true,
                expanded: _open,
                child: Text(_open ? 'Hide the steps' : '$n steps · see them', style: tkText(size: 13.6, weight: 600, lineHeight: 1.38, color: accent)),
              ),
            ),
            if (_open)
              Container(
                margin: const EdgeInsets.only(top: 7),
                padding: const EdgeInsets.only(top: 2, bottom: 3),
                decoration: BoxDecoration(border: Border(top: BorderSide(color: TkPaperLook.of(context).rule))),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (final e in entries)
                      Padding(
                        padding: const EdgeInsets.only(top: 4.5),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Expanded(
                              child: Text(
                                orderStepLabel(e.step, e.words),
                                style: tkText(size: 13.6, weight: identical(e, lead) ? 600 : 400, lineHeight: 1.35, color: identical(e, lead) ? t.text : t.muted),
                              ),
                            ),
                            const SizedBox(width: 10),
                            Text(
                              clock(e.at),
                              style: tkText(size: 13.6, weight: identical(e, lead) ? 600 : 400, lineHeight: 1.35, color: identical(e, lead) ? t.text : t.muted).copyWith(fontFeatures: tkTabular),
                            ),
                          ],
                        ),
                      ),
                  ],
                ),
              ),
          ],
        ),
      );
    }
    final rest = entries.sublist(0, entries.length - 1);
    final more = TapArea(
      child: Semantics(
        button: true,
        expanded: _open,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: _toggle,
          child: Padding(
            padding: const EdgeInsets.only(top: 2),
            child: Text(
              _open ? 'Fold' : 'and ${rest.length} earlier ${rest.length == 1 ? 'change' : 'changes'}',
              style: tkText(size: 13.6, weight: 600, lineHeight: 1.38, color: accent),
            ),
          ),
        ),
      ),
    );
    return TkSlipGrow(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          if (_open)
            for (final e in rest) TkIn(duration: const Duration(milliseconds: 220), dy: 4, child: e.line()),
          lead.line(more: more),
        ],
      ),
    );
  }
}
