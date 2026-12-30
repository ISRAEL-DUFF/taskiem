// What payroll's sheets share (docs/spec/chat-pay-people.md): the code
// Payrolla sends for a step that commits money, typed once and sent to
// Payrolla once, and one person's pay line by line.

import 'package:flutter/widgets.dart';

import '../api/transport.dart' show ApiError;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkFactLines, tkOnLine;
import '../screens/sign_in.dart' show CodeBoxes;
import '../theme/theme.dart';
import 'words.dart' show naira;

/// Whether the code can no longer be typed (expired, tried too often, used):
/// a new one is sent for.
bool codeIsOver(ApiError e) => const {'code_expired', 'code_locked', 'code_used'}.contains(e.body['code']);

/// Where the code went, its six boxes, and what is wrong with it under them.
class PayrollCodeStep extends StatelessWidget {
  const PayrollCodeStep({super.key, required this.boxKey, required this.sentTo, this.safer = false, required this.code, this.wrong, required this.onChanged, this.line = 'Type it here. Taskiem sends it to Payrolla once and keeps it nowhere.'});

  /// Under where it went.
  final String line;
  final Key boxKey;
  final String sentTo;

  /// Say that an authenticator app is safer.
  final bool safer;
  final TextEditingController code;
  final String? wrong;
  final VoidCallback onChanged;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return tkOnLine(
      Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(sentTo, style: tkText(size: 16, weight: 550, lineHeight: 1.35, color: t.text)),
          Padding(
            padding: const EdgeInsets.only(top: 3),
            child: Text(line, style: tkText(size: 14, lineHeight: 1.42, color: t.muted)),
          ),
          const SizedBox(height: 14),
          CodeBoxes(key: boxKey, controller: code, lined: true, wrong: wrong != null, hint: 'The code from Payrolla', onChanged: (_) => onChanged()),
          if (wrong != null)
            Padding(
              padding: const EdgeInsets.only(top: 9),
              child: Semantics(liveRegion: true, child: Text(wrong!, style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: t.danger))),
            )
          else if (safer)
            Padding(
              padding: const EdgeInsets.only(top: 9),
              child: Text('A code from an authenticator app is safer: set one up in Payrolla.', style: tkText(size: 14, lineHeight: 1.42, color: t.muted)),
            ),
        ],
      ),
    );
  }
}

/// One person's pay: what they earn, their gross pay under a line, what
/// comes off it, and the net pay large at the end.
class PayLines extends StatelessWidget {
  const PayLines({super.key, required this.earnings, required this.grossKobo, required this.deductions, required this.netKobo});
  final List<(String, int)> earnings, deductions;
  final int grossKobo, netKobo;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      if (earnings.isNotEmpty) ...[
        TkFactLines([for (final (w, k) in earnings) (words: w, note: '', end: naira(k))]),
        const Padding(padding: EdgeInsets.symmetric(vertical: 7), child: TkOpenLine()),
      ],
      TkFactLines(
        [
          if (earnings.isNotEmpty || grossKobo > 0) (words: 'Gross pay', note: '', end: naira(grossKobo)),
          for (final (w, k) in deductions) (words: w, note: '', end: '−${naira(k)}'),
        ],
        total: naira(netKobo),
        totalLabel: 'Net pay',
      ),
    ],
  );
}
