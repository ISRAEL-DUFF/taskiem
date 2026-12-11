// Parts the results pages share (docs/spec/school-results.md 14, the
// phone's drawing of 4 December 2026): the figure a page opens with, a row
// of green-word actions, a file fetched and handed to the phone.

import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/attachments.dart' show handOffFile;
import '../chat/cards.dart' show CardPill;
import '../chat/words.dart' show CardTone;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart';
import '../theme/theme.dart';
import 'school_tab.dart' show said;

/// A results page's one figure, as the simple pages draw it: its label,
/// the figure, a line or two under it.
class ResultsTop extends StatelessWidget {
  const ResultsTop({super.key, required this.label, required this.figure, this.note = '', this.more = '', this.pill, this.unit = '', this.tiles = const []});
  final String label;
  final String figure;
  final String note;
  final String more;

  /// The state as a pill before the label (Ready to check), as drawn.
  final String? pill;

  /// Small words beside the figure ("class average").
  final String unit;

  /// The figures under it, as tiles (Top, Lowest, Subjects in).
  final List<TkStat> tiles;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final head = Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (pill != null)
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [CardPill(pill!, CardTone.lime), Text(label, style: tkText(size: 13.5, color: t.muted))],
          )
        else
          TkEyebrow(label, color: t.muted),
        const SizedBox(height: 4),
        FittedBox(
          fit: BoxFit.scaleDown,
          alignment: Alignment.centerLeft,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.baseline,
            textBaseline: TextBaseline.alphabetic,
            children: [
              Text(figure, maxLines: 1, style: tkFigure(context)),
              if (unit.isNotEmpty) ...[const SizedBox(width: 8), Text(unit, style: tkText(size: 15, color: t.muted))],
            ],
          ),
        ),
        if (note.isNotEmpty) ...[const SizedBox(height: 2), Text(note, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))],
        if (more.isNotEmpty) Text(more, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
      ],
    );
    return Semantics(
      container: true,
      label: [?pill, label, figure, unit, note, more].where((x) => x.isNotEmpty).join(', '),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ExcludeSemantics(child: tiles.isEmpty && pill == null ? TkTopCard(child: head) : head),
          if (tiles.isNotEmpty) ...[const SizedBox(height: 12), TkStatTiles(tiles, across: tiles.length == 3 ? 3 : null)],
        ],
      ),
    );
  }
}

/// A page's quieter actions as green words in a row (Download template,
/// Upload a sheet).
class ResultsActions extends StatelessWidget {
  const ResultsActions(this.actions, {super.key, this.buttons = false});
  final List<(String, String, VoidCallback)> actions;

  /// As small buttons, the first filled (Upload a sheet, Download
  /// template), as the class page is drawn.
  final bool buttons;

  @override
  Widget build(BuildContext context) {
    if (actions.isEmpty) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Wrap(
        spacing: 22,
        runSpacing: 0,
        children: [
          for (final (i, (label, semantics, onTap)) in actions.indexed)
            buttons ? TkSmallButton(label: label, semantics: semantics, primary: i == 0, onPressed: onTap) : TkTextButton(label: label, semantics: semantics, onTap: onTap),
        ],
      ),
    );
  }
}

/// What a page says when it could not be read, with Try again.
Widget resultsError(String error, VoidCallback retry) =>
    TkEmpty(icon: 'b-alert', title: 'Couldn’t load this', line: error, action: TkTextButton(label: 'Try again', onTap: retry));

/// A file from the server (a template, a report card, the class's cards),
/// handed to the phone: open it, keep it, send it on.
Future<void> handOffFrom(BuildContext context, Auth auth, String path, String name, String type, {String? done}) async {
  try {
    final bytes = await auth.transport.bytes(path);
    await handOffFile(Uint8List.fromList(bytes), name, type, null);
    if (done != null && context.mounted) said(context, done);
  } on Object catch (e) {
    if (context.mounted) said(context, errorWords(e), error: true);
  }
}

const xlsxType = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet';

/// A file's name as the server would give it: "jss-1a-mathematics-first-term-2026-2027.xlsx".
String slugName(String words, String ext) =>
    '${words.toLowerCase().replaceAll(RegExp(r'[^a-z0-9]+'), '-').replaceAll(RegExp(r'^-+|-+$'), '')}.$ext';
