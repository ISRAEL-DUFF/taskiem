// A picture read through the API with the session's token (ApiImage), or
// from the web (NetImage): kept on the phone once read, shown from there
// at once the next time, and asked for again at most once while the app
// runs, in case it changed (a shop's photos no longer load all over again
// each time the app opens).

import 'package:flutter/services.dart' show Uint8List;
import 'package:flutter/widgets.dart';
import 'package:http/http.dart' as http;

import 'dart:async';

import '../api/transport.dart';
import '../app/store.dart' show keepMediaBytes, keptMedia;
import '../theme/theme.dart';

/// A picture through the API, signed in (a profile's logo and photos, a
/// linked business's product photos); the ground shows until it comes,
/// and stays when it cannot be read.
class ApiImage extends StatefulWidget {
  const ApiImage({super.key, required this.transport, required this.path, this.width, this.height, this.placeholder});
  final Transport transport;
  final String path;
  final double? width;
  final double? height;

  /// Shown until the picture is read, and when it cannot be (else the
  /// soft ground).
  final Widget? placeholder;

  @override
  State<ApiImage> createState() => _ApiImageState();
}

/// The pictures read lately, the oldest let go past [_keep], and those
/// asked for again while the app runs (kept on the phone from before).
final _cache = <String, Uint8List>{};
const _keep = 80;
final _fresh = <String>{};

void _remember(String key, Uint8List b) {
  _cache.remove(key);
  _cache[key] = b;
  while (_cache.length > _keep) {
    _cache.remove(_cache.keys.first);
  }
}

/// Reads a picture for [key]: from the phone first ([shown] at once), then,
/// once while the app runs, from [fetch], kept for the next time; nothing
/// shown when neither has it.
Future<void> _read(String key, Future<Uint8List> Function() fetch, void Function(Uint8List) shown) async {
  final kept = await keptMedia(key);
  if (kept != null) {
    _remember(key, kept);
    shown(kept);
    if (_fresh.contains(key)) return;
  }
  try {
    final b = await fetch();
    _fresh.add(key);
    unawaited(keepMediaBytes(key, b));
    _remember(key, b);
    shown(b);
  } on Object {
    // Not read: what was kept, or the ground, shows.
  }
}

class _ApiImageState extends State<ApiImage> {
  Uint8List? _bytes;

  @override
  void initState() {
    super.initState();
    _bytes = _cache[widget.path];
    if (_bytes == null) _get();
  }

  @override
  void didUpdateWidget(ApiImage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.path == widget.path) return;
    // Another picture: not the last one meanwhile.
    _bytes = _cache[widget.path];
    if (_bytes == null) _get();
  }

  Future<void> _get() async {
    final path = widget.path;
    // The one kept on the phone at once (offline too); the server's then,
    // once while the app runs, in case it changed. Answered late, for a
    // picture no longer asked for: not shown.
    await _read(path, () async => Uint8List.fromList(await widget.transport.bytes(path)), (b) {
      if (mounted && widget.path == path) setState(() => _bytes = b);
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = _bytes;
    if (b == null) return widget.placeholder ?? Container(width: widget.width, height: widget.height, color: t.tkSoft);
    return Image.memory(b, width: widget.width, height: widget.height, fit: BoxFit.cover, gaplessPlayback: true, excludeFromSemantics: true);
  }
}


/// A picture on the web (a shop's photos, a business's face): kept on the
/// phone as ApiImage keeps one; [placeholder] until it is read, and when
/// it cannot be.
class NetImage extends StatefulWidget {
  const NetImage({super.key, required this.url, this.width, this.height, this.placeholder, this.client});
  final String url;
  final double? width;
  final double? height;
  final Widget? placeholder;

  /// Where it is read from (tests give their own).
  final http.Client? client;

  @override
  State<NetImage> createState() => _NetImageState();
}

class _NetImageState extends State<NetImage> {
  Uint8List? _bytes;

  @override
  void initState() {
    super.initState();
    _bytes = _cache[widget.url];
    if (_bytes == null || !_fresh.contains(widget.url)) _get();
  }

  @override
  void didUpdateWidget(NetImage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.url == widget.url) return;
    _bytes = _cache[widget.url];
    if (_bytes == null || !_fresh.contains(widget.url)) _get();
  }

  Future<void> _get() async {
    final url = widget.url;
    await _read(url, () async {
      final get = widget.client?.get ?? http.get;
      final r = await get(Uri.parse(url)).timeout(const Duration(seconds: 30));
      if (r.statusCode != 200 || r.bodyBytes.isEmpty) throw StateError('no picture');
      return r.bodyBytes;
    }, (b) {
      if (mounted && widget.url == url) setState(() => _bytes = b);
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final b = _bytes;
    if (b == null) return widget.placeholder ?? Container(width: widget.width, height: widget.height, color: t.tkSoft);
    return Image.memory(
      b,
      width: widget.width,
      height: widget.height,
      fit: BoxFit.cover,
      gaplessPlayback: true,
      excludeFromSemantics: true,
      errorBuilder: (_, _, _) => widget.placeholder ?? SizedBox(width: widget.width, height: widget.height),
    );
  }
}
