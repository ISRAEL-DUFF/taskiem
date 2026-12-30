// The one voice recording playing, across the chats and the voice pages:
// another starting pauses it, and so does the microphone, which would
// otherwise record it over what is said.

import 'dart:async';

import 'package:just_audio/just_audio.dart';

abstract final class NowPlaying {
  static AudioPlayer? _on;

  /// Plays [p], and pauses the one before it.
  static void play(AudioPlayer p) {
    if (!identical(_on, p)) unawaited(pause());
    _on = p;
    unawaited(p.play());
  }

  /// Pauses what is playing: the microphone starts.
  static Future<void> pause() async {
    final p = _on;
    _on = null;
    if (p == null || !p.playing) return;
    try {
      await p.pause();
    } on Object {
      // A player let go meanwhile plays nothing.
    }
  }

  /// [p] is let go with its page.
  static void gone(AudioPlayer? p) {
    if (identical(_on, p)) _on = null;
  }
}
