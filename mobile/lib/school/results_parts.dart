// Parts the results pages share (docs/spec/school-results.md 14, the
// phone's drawing of 4 December 2026): the figure a page opens with, a row
// of green-word actions, a file fetched and handed to the phone.

import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/attachments.dart' show handOffFile;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart';
import '../theme/theme.dart';
import 'school_tab.dart' show said;

/// A results page's one figure, as the simple pages draw it: its label,
/// the figure, a line or two under it.
class ResultsTop extends StatelessWidget {
  const ResultsTop({super.key, required this.label, required this.figure, this.note = '', this.more = ''});
  final String label;
  final String figure;
  final String note;
  final String more;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return TkTopCard(
      semanticsLabel: [label, figure, note, more].where((x) => x.isNotEmpty).join(', '),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkEyebrow(label, color: t.muted),
          const SizedBox(height: 4),
          FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(figure, maxLines: 1, style: tkFigure(context))),
          if (note.isNotEmpty) ...[const SizedBox(height: 2), Text(note, style: tkText(size: 14, lineHeight: 1.4, color: t.muted))],
          if (more.isNotEmpty) Text(more, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
        ],
      ),
    );
  }
}

/// A page's quieter actions as green words in a row (Download template,
/// Upload a sheet).
class ResultsActions extends StatelessWidget {
  const ResultsActions(this.actions, {super.key});
  final List<(String, String, VoidCallback)> actions;

  @override
  Widget build(BuildContext context) {
    if (actions.isEmpty) return const SizedBox.shrink();
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4),
      child: Wrap(
        spacing: 22,
        runSpacing: 0,
        children: [for (final (label, semantics, onTap) in actions) TkTextButton(label: label, semantics: semantics, onTap: onTap)],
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
