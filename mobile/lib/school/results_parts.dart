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
import '../kit/open.dart';
import 'school_tab.dart' show said;

/// A page's quieter actions as green words in a row (Upload a sheet,
/// Download template).
class ResultsActions extends StatelessWidget {
  const ResultsActions(this.actions, {super.key});
  final List<(String, String, VoidCallback)> actions;

  @override
  Widget build(BuildContext context) => actions.isEmpty
      ? const SizedBox.shrink()
      : Padding(
          padding: const EdgeInsets.only(top: 8),
          child: Wrap(
            spacing: 24,
            children: [for (final (label, semantics, onTap) in actions) TkInWords(label: label, semantics: semantics, size: 15.5, flush: true, room: const EdgeInsets.symmetric(vertical: 11), onTap: onTap)],
          ),
        );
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
