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
    final go = await askSure(context, title: voiceSignOutWords(n), body: 'They are only on this phone, and go when you sign out. Connect first to send them.', ok: 'Sign out', danger: true, icon: 'b-out', cancel: 'Stay signed in');
    if (!go) return;
  }
  await auth.signOut();
}

/// What switching business asks when [n] recordings of this one wait.
String voiceSwitchWords(int n) => n == 1 ? '1 recording has not been sent yet' : '$n recordings have not been sent yet';

/// Whether to switch business: asked first when this business's
/// recordings wait on the phone (VF6, §28). Nothing is lost: they stay
/// with this business and are sent when it is open again, never to the
/// other one.
Future<bool> switchAsking(BuildContext context, Auth auth) async {
  final n = auth.local?.voiceCount() ?? auth.voiceKept.length;
  if (n == 0) return true;
  final here = (auth.me?.tenantName ?? '').trim();
  return askSure(
    context,
    title: voiceSwitchWords(n),
    body: 'They stay on this phone with ${here.isEmpty ? 'this business' : here} and are sent when you open it again. They are never sent to another business.',
    ok: 'Switch',
    icon: 'b-swap',
  );
}
