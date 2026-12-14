// Signing out with voice recordings not sent yet asks first (docs/spec/
// voice.md §13): they are only on this phone, and signing out wipes what
// the phone keeps.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../chat/groups.dart' show askSure;

/// What signing out asks when [n] recordings wait: "3 recordings have not
/// been sent. Sign out anyway?".
String voiceSignOutWords(int n) => n == 1 ? '1 recording has not been sent. Sign out anyway?' : '$n recordings have not been sent. Sign out anyway?';

/// What signing out asks when [sales] counter sales made offline wait
/// (docs/spec/counter.md §8), with or without recordings: "2 sales have
/// not been sent. Sign out anyway?".
String unsentSignOutWords(int recordings, int sales) {
  if (sales == 0) return voiceSignOutWords(recordings);
  final s = sales == 1 ? '1 sale' : '$sales sales';
  if (recordings == 0) return sales == 1 ? '1 sale has not been sent. Sign out anyway?' : '$s have not been sent. Sign out anyway?';
  final r = recordings == 1 ? '1 recording' : '$recordings recordings';
  return '$s and $r have not been sent. Sign out anyway?';
}

/// Signs out; asks first when recordings to Taskiem, or sales made at the
/// counter with no connection, have not been sent.
Future<void> signOutAsking(BuildContext context, Auth auth) async {
  final n = await auth.voiceUnsentAll();
  final sales = auth.salesUnsentAll;
  if (!context.mounted) return;
  if (n > 0 || sales > 0) {
    final go = await askSure(context, title: unsentSignOutWords(n, sales), body: 'They are only on this phone, and go when you sign out. Connect first to send them.', ok: 'Sign out', danger: true);
    if (!go) return;
  }
  await auth.signOut();
}
