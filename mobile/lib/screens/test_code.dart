// Staging's test mode for phone codes (TASKIEM_PHONE_CODES_TO_CHAT=staging,
// docs/messages.md): no code goes by SMS or WhatsApp. A number with no
// account (or an account no device could read the chat of) gets its code
// back in the answer (`sent_via: test`, `test_code`): the code screens
// show it here, with a button that fills it in. A code put in the person's
// Taskiem chat (`sent_via: taskiem_chat`) is said by sentWords.

import 'package:flutter/widgets.dart';

import '../kit/look.dart' show TkCallout, TkSquare;
import '../theme/look.dart';

/// Whether a code went the test mode's ways, where asking for it by SMS
/// would change nothing.
bool testModeVia(String? via) => via == 'test' || via == 'taskiem_chat';

/// Where a code went, in short: "Sent to +234 … by SMS", "Sent to your
/// Taskiem chat" (no full stop).
String sentToWords(String? via, String to) => switch (via) {
      'sms' => 'Sent to $to by SMS',
      'telegram' => 'Sent to $to on Telegram',
      'taskiem_chat' => 'Sent to your Taskiem chat',
      'test' => 'Test mode: nothing sent to $to',
      _ => 'Sent to $to on WhatsApp',
    };

/// The test mode's code, shown on a code screen: "Test mode: your code is
/// 482913", and Fill in.
class TestCodeCallout extends StatelessWidget {
  const TestCodeCallout({super.key, required this.code, required this.onFill, this.which});

  final String code;

  /// Which code, where a screen has two ("for your old number").
  final String? which;
  final VoidCallback? onFill;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final w = which == null ? '' : ' $which';
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Semantics(
        liveRegion: true,
        child: TkCallout(
          key: ValueKey('test code${which == null ? '' : ' $which'}'),
          leading: TkSquare('b-key', color: look.orange),
          title: 'Test mode: your code$w is $code',
          sub: 'Tap Fill in, or type it below.',
          color: look.orange,
          button: 'Fill in',
          semantics: 'Fill in the code$w',
          onPressed: onFill,
        ),
      ),
    );
  }
}
