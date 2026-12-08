// Signing out with voice recordings not sent yet asks first (docs/spec/
// voice.md §13): they are only on this phone, and signing out wipes what
// the phone keeps.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/groups.dart' show askSure;

/// What signing out asks when [n] recordings wait: "3 recordings have not
/// been sent. Sign out anyway?".
String voiceSignOutWords(int n) => n == 1 ? '1 recording has not been sent. Sign out anyway?' : '$n recordings have not been sent. Sign out anyway?';

/// Signs out; asks first when recordings to Taskiem have not been sent.
Future<void> signOutAsking(BuildContext context, Auth auth) async {
  final n = await auth.voiceUnsentAll();
  if (!context.mounted) return;
  if (n > 0) {
    final go = await askSure(context, title: voiceSignOutWords(n), body: 'They are only on this phone, and go when you sign out. Connect first to send them.', ok: 'Sign out', danger: true);
    if (!go) return;
  }
  await auth.signOut();
}
