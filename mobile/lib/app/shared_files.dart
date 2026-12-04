// A file another app shares to Taskiem (Android's share sheet: a results
// sheet from WhatsApp, docs/spec/school-results.md, R9). The phone hands it
// to MainActivity, which keeps it until the app takes it; the home screen
// takes it once someone is signed in and opens the page for it.

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

typedef SharedFile = ({String name, String type, Uint8List bytes});

class SharedFiles extends ChangeNotifier {
  SharedFiles({MethodChannel? channel}) : _channel = channel {
    channel?.setMethodCallHandler((call) async {
      // A file shared while the app was open.
      if (call.method == 'arrived') notifyListeners();
    });
  }

  /// The phone's own (Android); none in tests or on an iPhone.
  static SharedFiles phone() => SharedFiles(channel: defaultTargetPlatform == TargetPlatform.android ? const MethodChannel('taskiem/shared') : null);

  final MethodChannel? _channel;

  /// The file waiting, taken (null when none).
  Future<SharedFile?> take() async {
    final c = _channel;
    if (c == null) return null;
    try {
      final m = await c.invokeMapMethod<String, Object?>('take');
      final bytes = m?['bytes'];
      if (m == null || bytes is! Uint8List) return null;
      return (name: (m['name'] as String?) ?? 'file', type: (m['type'] as String?) ?? '', bytes: bytes);
    } on PlatformException {
      return null;
    } on MissingPluginException {
      return null;
    }
  }
}

/// The phone's one inbox, made when first asked for (after the app starts).
SharedFiles? _phone;
SharedFiles get sharedFiles => _phone ??= SharedFiles.phone();

/// Whether the app takes files shared to it: set by main() on a phone, never in tests.
bool shareInboxOn = false;
