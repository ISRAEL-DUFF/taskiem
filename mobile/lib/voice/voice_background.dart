// Sending the recordings kept on the phone with no screen open
// (docs/spec/voice.md §13, review C3).
//
// [voiceSendKept] is what a background task does: it reads the phone's own
// store, sends this business's recordings oldest first and lets go of each
// one the server has, by the same rules as the app's queue (A2: only a 400,
// 413 or 415 lets one go unsent; a 401 never wipes anything here).
//
// It is not yet started by the phone itself while the app is closed: that
// needs a native background plugin (workmanager) registered in the Android
// and iOS projects (AppDelegate, BGTaskSchedulerPermittedIdentifiers), and
// neither build can be made or tried where this was written. Until then the
// app sends on open, on resume, when the network is back and on a backoff
// while it is open ([VoiceQueue.send]); [VoiceQueue.sendLater] is the hook a
// background task is scheduled from once the plugin is in.
library;

import '../api/transport.dart' show ApiError, Offline, Transport;
import '../app/store.dart';
import 'voice_queue.dart';

/// Sends the recordings of [tenant] kept in [store], one at a time, until
/// one cannot go now (no network, the session, too many at once). Answers
/// how many went and how many of this business's are still waiting.
Future<({int sent, int left})> voiceSendKept(Transport transport, LocalStore store, {required String? tenant}) async {
  var sent = 0;
  final tried = <String>{};
  bool mine(VoiceWaiting v) => voiceOurs(v.json, tenant);
  while (true) {
    final v = store.voiceWaiting().where((v) => mine(v) && v.json['refused'] == null && !tried.contains(v.id)).firstOrNull;
    if (v == null) break;
    tried.add(v.id);
    final file = store.voiceFile(v.id);
    if (file == null) continue;
    try {
      await voiceUpload(transport, v, file);
    } on ApiError catch (e) {
      if (voiceRefusedForGood(e.status)) {
        // Kept, with why, for the person to see and let go (VF3).
        store.refuseVoice(v.id, e.message);
        continue;
      }
      final code = e.body['code'];
      if (e.status == 409 && (code == 'other_business' || code == 'id_taken')) continue; // this one only: kept
      break; // anything else: the rest wait behind it, in the order said
    } on Offline {
      break;
    } on Object {
      break;
    }
    store.dropVoice(v.id);
    sent++;
  }
  return (sent: sent, left: store.voiceWaiting().where((v) => mine(v) && v.json['refused'] == null).length);
}
