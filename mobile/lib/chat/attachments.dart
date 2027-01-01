// A message's photo, voice note, PDF or document, as the web shows it
// (web/src/pages/Conversation.tsx AttachmentView; styles.css .chat-photo,
// .chat-voice, .chat-file): this business's own copy, streamed by
// GET /v1/link-chats/{link}/files/{id}. The web's voice note is the
// browser's own audio player; the app draws Chromium's, as the web is seen.

import 'dart:async';
import 'dart:io';
import 'dart:math' as math;
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';
import 'package:just_audio/just_audio.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../app/lock.dart' show stepOut;
import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/now_playing.dart';
import '../app/store.dart' show keepMediaBytes, keptMedia;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/photo_bubble.dart';
import '../kit/tap_area.dart';
import '../theme/theme.dart';
import 'file_card.dart';
import 'words.dart';

/// linkchat.ts fileSize: 820 KB, 1.4 MB.
String fileSize(int bytes) {
  if (bytes < 1024 * 1024) return '${(bytes / 1024).round().clamp(1, 1 << 30)} KB';
  return '${(bytes / (1024 * 1024)).toStringAsFixed(1)} MB';
}

/// A file chosen to send: a photo, a PDF, a document or a voice note.
class PickedFile {
  PickedFile({required this.bytes, required this.name, required this.type});
  final Uint8List bytes;
  final String name;
  final String type;

  bool get photo => type.startsWith('image/');
  bool get voice => type.startsWith('audio/');

  /// outbox.ts attachmentOf: what kind of attachment it will be, with a
  /// document's family for its card while it is sent.
  LinkMessageAttachment get attachment {
    final family = fileFamily(type: type, name: name);
    final doc = switch (family) {
      FileFamily.word => 'word',
      FileFamily.excel => 'excel',
      FileFamily.powerpoint => 'powerpoint',
      FileFamily.opendocument => 'opendocument',
      FileFamily.csv => 'csv',
      FileFamily.text => 'text',
      _ => null,
    };
    return LinkMessageAttachment(kind: voice ? 'voice' : (photo ? 'photo' : 'file'), type: type, size: bytes.length, name: name, doc: photo || voice ? null : doc);
  }
}

/// ChatComposer.tsx FileRules: what a conversation takes.
class FileRules {
  const FileRules({required this.max, required this.maxWords, required this.types, required this.typesMessage, required this.documents});
  final int max;
  final String maxWords;
  final String types;
  final String typesMessage;

  /// The clip's menu offers a document.
  final bool documents;
}

/// ChatComposer.tsx BUSINESS_FILES: a photo, a PDF, a Word, Excel,
/// PowerPoint, OpenDocument, CSV or text document, or a voice note, to 25 MB
/// (docs/spec/chat-previews-and-editing.md §1.1).
const businessFiles = FileRules(
  max: 25 * 1024 * 1024,
  maxWords: '25 MB',
  types:
      r'^(image/(jpeg|png|webp)|audio/|application/pdf$|application/msword$|application/vnd\.ms-(excel|powerpoint)$|'
      r'application/vnd\.openxmlformats-officedocument\.(wordprocessingml\.document|spreadsheetml\.sheet|presentationml\.presentation)$|'
      r'application/vnd\.oasis\.opendocument\.(text|spreadsheet|presentation)$|text/(csv|plain)$)',
  typesMessage: 'Taskiem can send photos, voice notes, PDFs and Word, Excel, PowerPoint and text documents.',
  documents: true,
);

/// ChatComposer.tsx TASKIEM_FILES: a photo or a voice note, to 10 MB.
const taskiemFiles = FileRules(
  max: 10 * 1024 * 1024,
  maxWords: '10 MB',
  types: r'^(image/(jpeg|png|webp)|audio/)',
  typesMessage: 'Send a photo (JPEG, PNG or WebP) or a voice note.',
  documents: false,
);

/// Why a file cannot be sent, in words for the person; null when it can.
String? fileProblem(PickedFile f, [FileRules rules = businessFiles]) {
  // A photo is held to 10 MB everywhere (engine/media/chatfile.go).
  if (f.type.startsWith('image/') && f.bytes.length > 10 << 20) return 'That photo is larger than 10 MB. Choose a smaller one.';
  if (f.bytes.length > rules.max) return 'This file is larger than ${rules.maxWords}.';
  // A program, or a document with macros, whatever its type says.
  if (RegExp(r'\.(exe|msi|bat|cmd|com|scr|ps1|sh|apk|app|dmg|jar|js|vbs|docm|xlsm|pptm|dotm)$', caseSensitive: false).hasMatch(f.name)) return rules.typesMessage;
  if (!RegExp(rules.types).hasMatch(f.type)) return rules.typesMessage;
  return null;
}

/// A file of a conversation, fetched once with the session: its bytes, and
/// a photo's size once decoded.
class ChatFile {
  ChatFile(this.bytes, this.size);
  final Uint8List bytes;
  final Size? size;
}

/// The files of the conversations, fetched as they are shown. At most
/// [limit] bytes are kept, those drawn least lately let go first (drawn
/// again, they are fetched again); a file that could not be fetched is not
/// asked for again on every redraw, only after a minute or when pressed.
class ChatFiles extends ChangeNotifier {
  ChatFiles(this.transport, {DateTime Function()? now, this.limit = 50 << 20, String Function(LinkMessage m)? pathOf}) : now = now ?? DateTime.now, _pathOf = pathOf ?? path;
  final Transport transport;

  /// Where a message's file is (a linked business's, by default; a
  /// customer conversation's on either side).
  final String Function(LinkMessage m) _pathOf;
  final DateTime Function() now;
  final int limit;

  /// Oldest drawn first (a LinkedHashMap keeps the order things go in).
  final Map<String, ChatFile?> _got = {};

  /// The pictures of PDFs' first pages (?preview=1), by message: null
  /// while one comes, or when the server has none.
  final Map<String, Uint8List?> _pictures = {};
  final Map<String, DateTime> _noPicture = {};
  final Map<String, DateTime> _failed = {};
  int _kept = 0;

  /// How many bytes are kept now.
  int get kept => _kept;

  void _put(String id, ChatFile f) {
    final was = _got.remove(id);
    if (was != null) _kept -= was.bytes.length;
    _got[id] = f;
    _kept += f.bytes.length;
    // The least lately drawn go, never the one just put; those on their
    // way (null) are left to come.
    for (final k in _got.keys.toList()) {
      if (_kept <= limit) break;
      if (k == id) continue;
      final g = _got[k];
      if (g == null) continue;
      _got.remove(k);
      _kept -= g.bytes.length;
    }
  }

  static String path(LinkMessage m) => '/v1/link-chats/${Uri.encodeComponent(m.link)}/files/${Uri.encodeComponent(m.id)}';

  /// A file we just sent: kept as it is, a photo's size read from it.
  Future<void> keep(String id, Uint8List bytes, {String? link}) async {
    if (link != null) unawaited(keepMediaBytes('/v1/link-chats/${Uri.encodeComponent(link)}/files/${Uri.encodeComponent(id)}', bytes));
    Size? size;
    try {
      final codec = await ui.instantiateImageCodec(bytes);
      final frame = await codec.getNextFrame();
      size = Size(frame.image.width.toDouble(), frame.image.height.toDouble());
      frame.image.dispose();
      codec.dispose();
    } on Object {
      size = null;
    }
    _put(id, ChatFile(bytes, size));
    notifyListeners();
  }

  /// The file, or null while it comes (asked for once, and after a
  /// failure not again for a minute).
  ChatFile? of(LinkMessage m) {
    if (_got.containsKey(m.id)) {
      final f = _got.remove(m.id);
      // Drawn now: the last to go.
      _got[m.id] = f;
      return f;
    }
    final failed = _failed[m.id];
    if (failed != null && now().difference(failed) < const Duration(minutes: 1)) return null;
    _got[m.id] = null;
    unawaited(fetch(m));
    return null;
  }

  /// The picture of a PDF's first page (docs/spec/chat-previews-and-
  /// editing.md §1.3), or null while it comes or when there is none; kept
  /// on the phone with the chat's other media, as the file is. One not
  /// drawn yet (its message says nothing) is asked for again a minute on,
  /// or when the message says it is ready.
  Uint8List? previewOf(LinkMessage m) {
    final key = '${m.id}#${m.attachment?.preview ?? ''}';
    if (_pictures.containsKey(key)) return _pictures[key];
    final missed = _noPicture[key];
    if (missed != null && now().difference(missed) < const Duration(minutes: 1)) return null;
    _pictures[key] = null;
    unawaited(_fetchPicture(m, key));
    return null;
  }

  Future<void> _fetchPicture(LinkMessage m, String key) async {
    try {
      final at = '${_pathOf(m)}?preview=1';
      final kept = await keptMedia(at);
      final b = kept ?? Uint8List.fromList(await transport.bytes(at));
      // Only a picture that draws is shown (and kept); anything else is
      // no picture, and the card keeps its icon.
      final codec = await ui.instantiateImageCodec(b);
      codec.dispose();
      if (kept == null) unawaited(keepMediaBytes(at, b));
      _pictures[key] = b;
      _noPicture.remove(key);
      notifyListeners();
    } on Object {
      _pictures.remove(key);
      _noPicture[key] = now();
    }
  }

  Future<ChatFile?> fetch(LinkMessage m) async {
    try {
      // Kept on the phone (a message's file never changes): at once, and
      // offline too; else from the server, then kept.
      final at = _pathOf(m);
      final kept = await keptMedia(at);
      final b = kept ?? Uint8List.fromList(await transport.bytes(at));
      if (kept == null) unawaited(keepMediaBytes(at, b));
      Size? size;
      if (m.attachment?.kind == 'photo') {
        final codec = await ui.instantiateImageCodec(b);
        final frame = await codec.getNextFrame();
        size = Size(frame.image.width.toDouble(), frame.image.height.toDouble());
        frame.image.dispose();
        codec.dispose();
      }
      final f = ChatFile(b, size);
      _failed.remove(m.id);
      _put(m.id, f);
      notifyListeners();
      return f;
    } on Object {
      if (_got.containsKey(m.id) && _got[m.id] == null) _got.remove(m.id);
      _failed[m.id] = now();
      return null;
    }
  }
}

/// Hands a file to the phone's share sheet, from where it opens in a
/// viewer or is kept (the web downloads it). A test stands in for it.
typedef FileHandOff = Future<void> Function(Uint8List bytes, String name, String type, Rect? from);

FileHandOff handOffFile = (bytes, name, type, from) async {
  await stepOut(() => SharePlus.instance.share(
    ShareParams(files: [XFile.fromData(bytes, mimeType: type, name: name)], fileNameOverrides: [name], sharePositionOrigin: from),
  ));
};

/// Conversation.tsx AttachmentView's link: a photo opens full size, as the
/// web opens it in a tab of its own; here over everything, pinched to look
/// closer, closed with Close or Back.
Future<void> showPhoto(BuildContext context, Uint8List bytes, String label) {
  return Navigator.of(context).push<void>(
    PageRouteBuilder<void>(
      opaque: false,
      transitionDuration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 120),
      reverseTransitionDuration: Duration.zero,
      pageBuilder: (context, _, _) => _PhotoView(bytes: bytes, label: label),
      transitionsBuilder: (context, a, _, child) => FadeTransition(opacity: a, child: child),
    ),
  );
}

class _PhotoView extends StatelessWidget {
  const _PhotoView({required this.bytes, required this.label});
  final Uint8List bytes;
  final String label;

  @override
  Widget build(BuildContext context) {
    final pad = MediaQuery.paddingOf(context);
    const white = Color(0xFFFFFFFF);
    return Semantics(
      scopesRoute: true,
      namesRoute: true,
      explicitChildNodes: true,
      label: label,
      child: ColoredBox(
        color: const Color(0xF2000000),
        child: Stack(
          children: [
            Positioned.fill(
              child: InteractiveViewer(
                maxScale: 5,
                child: Center(child: Semantics(image: true, label: label, child: Image.memory(bytes, fit: BoxFit.contain, gaplessPlayback: true))),
              ),
            ),
            Positioned(
              top: pad.top + 8,
              left: 8,
              child: Semantics(
                button: true,
                label: 'Close',
                onTap: () => Navigator.of(context).maybePop(),
                excludeSemantics: true,
                child: TkPress(
                  onTap: () => Navigator.of(context).maybePop(),
                  child: const SizedBox(width: 48, height: 48, child: Center(child: TkIcon('close', size: 24, color: white))),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// The attachment in its bubble.
class AttachmentView extends StatelessWidget {
  const AttachmentView({super.key, required this.m, required this.files, required this.other, required this.room, this.local, this.stamp, this.corners = const BorderRadius.all(Radius.circular(8))});

  final LinkMessage m;

  /// Still being sent: this phone's own copy (a photo's preview, or the
  /// name), as the web shows one.
  final PickedFile? local;
  final ChatFiles files;
  final String other;

  /// The width the bubble's content may take; a photo is as wide.
  final double room;

  /// The time and ticks: a voice note's at the end of its row (as drawn), a
  /// photo's with no words on the photo.
  final Widget? stamp;

  /// A photo's corners in its bubble ([photoCorners]).
  final BorderRadius corners;

  /// Whether it is drawn as a photo, filling its bubble.
  static bool photo(String? kind, PickedFile? local) => local != null ? local.photo : kind == 'photo';

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = m.attachment!;
    final l = local;
    if (l != null) {
      if (l.photo) {
        return _LocalPhoto(file: l, room: room, corners: corners, stamp: stamp);
      }
      if (!l.voice) return FileCard(m: m, files: files, other: other, room: room, local: l);
      return _fileRow(t, a);
    }
    switch (a.kind) {
      case 'photo':
        return ListenableBuilder(
          listenable: files,
          builder: (context, _) {
            final f = files.of(m);
            // At its own proportions before it has loaded, a soft colour in
            // its place, so the chat does not jump (§1.1).
            final w = a.w ?? 0, h = a.h ?? 0;
            final label = m.mine ? 'Your photo' : 'Photo from $other';
            return ChatPhoto(
              bytes: f?.size == null ? null : f!.bytes,
              natural: f?.size ?? (w > 0 && h > 0 ? Size(w.toDouble(), h.toDouble()) : null),
              width: room,
              corners: corners,
              label: label,
              onOpen: f?.size == null ? null : () => showPhoto(context, f!.bytes, label),
              stamp: stamp,
            );
          },
        );
      case 'voice':
        return Padding(
          padding: const EdgeInsets.symmetric(vertical: 2),
          child: VoicePlayer(m: m, files: files, label: m.mine ? 'Your voice note' : 'Voice note from $other', width: room, trailing: stamp),
        );
      default:
        // A PDF (its first page, Taskiem's viewer) or a document (its
        // type's card, another app): file_card.dart.
        return FileCard(m: m, files: files, other: other, room: room);
    }
  }

  /// `.chat-file`: the file's icon, its name, its size, on panel-2 (a
  /// voice note on its way).
  Widget _fileRow(TkTokens t, LinkMessageAttachment a, {void Function(Rect from)? onTap}) => Padding(
    padding: const EdgeInsets.only(top: 2, bottom: 4),
    child: Builder(
      builder: (context) {
        // Opened from where it is (the viewer grows from the row).
        final open = onTap == null
            ? null
            : () {
                final box = context.findRenderObject() as RenderBox?;
                onTap(box == null ? Rect.zero : box.localToGlobal(Offset.zero) & box.size);
              };
        return TapArea(child: Semantics(
          button: true,
          label: '${attachmentLabel(a)}, ${fileSize(a.size)}',
          onTap: open,
          excludeSemantics: true,
          child: GestureDetector(
            onTap: open,
            child: Container(
              padding: const EdgeInsets.all(8),
              decoration: BoxDecoration(color: t.panel2, borderRadius: BorderRadius.circular(8)),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TkIcon('file', size: 22, color: t.text),
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text(attachmentLabel(a), style: tkText(size: 14, weight: 600, color: t.text)),
                  ),
                  const SizedBox(width: 8),
                  Text(fileSize(a.size), style: tkText(size: 13, color: m.mine ? t.chatOutMeta : t.muted)),
                ],
              ),
            ),
          ),
        ));
      },
    ),
  );
}

/// Our photo on its way, from this phone's own copy.
class _LocalPhoto extends StatefulWidget {
  const _LocalPhoto({required this.file, required this.room, required this.corners, this.stamp});
  final PickedFile file;
  final double room;
  final BorderRadius corners;
  final Widget? stamp;

  @override
  State<_LocalPhoto> createState() => _LocalPhotoState();
}

class _LocalPhotoState extends State<_LocalPhoto> {
  Size? _size;

  @override
  void initState() {
    super.initState();
    ui.instantiateImageCodec(widget.file.bytes).then((c) async {
      final f = await c.getNextFrame();
      if (mounted) setState(() => _size = Size(f.image.width.toDouble(), f.image.height.toDouble()));
      f.image.dispose();
      c.dispose();
    }, onError: (Object _) {});
  }

  @override
  Widget build(BuildContext context) {
    return ChatPhoto(bytes: widget.file.bytes, natural: _size, width: widget.room, corners: widget.corners, label: 'Your photo', stamp: widget.stamp);
  }
}

/// A photo filling its bubble ([width] wide), whole when tapped; before it
/// has loaded, a soft colour in its place, the picture fading in over it.
/// [stamp], with no words under it: the time and ticks, on the photo.
class ChatPhoto extends StatelessWidget {
  const ChatPhoto({super.key, required this.bytes, required this.natural, required this.width, required this.corners, required this.label, this.onOpen, this.stamp});
  final Uint8List? bytes;

  /// Its own size; not known until it has loaded, for one sent before its
  /// size was kept.
  final Size? natural;
  final double width;
  final BorderRadius corners;
  final String label;
  final VoidCallback? onOpen;
  final Widget? stamp;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final own = natural ?? const Size(4, 3);
    final s = photoSize(own, width);
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    // Decoded at the size it is shown, not the camera's: a wide one cut at
    // its sides is wider than its place.
    final shown = math.max(s.width, s.height * own.width / own.height);
    final photo = ClipRRect(
      borderRadius: corners,
      child: Container(
        width: s.width,
        height: s.height,
        color: t.chatSelect,
        child: bytes == null || natural == null
            ? null
            : Image.memory(
                bytes!,
                width: s.width,
                height: s.height,
                cacheWidth: (shown * MediaQuery.devicePixelRatioOf(context)).round(),
                fit: BoxFit.cover,
                alignment: own.height > own.width ? Alignment.topCenter : Alignment.center,
                gaplessPlayback: true,
                excludeFromSemantics: true,
                frameBuilder: (context, child, frame, sync) =>
                    sync || still ? child : AnimatedOpacity(opacity: frame == null ? 0 : 1, duration: const Duration(milliseconds: 180), curve: Curves.easeOut, child: child),
              ),
      ),
    );
    final said = bytes == null
        ? photo
        : Semantics(
            image: true,
            button: onOpen != null,
            label: label,
            onTapHint: onOpen == null ? null : 'Open it',
            onTap: onOpen,
            // Said above, as one node with its words.
            child: GestureDetector(excludeFromSemantics: true, onTap: onOpen, child: photo),
          );
    if (stamp == null) return said;
    return Stack(
      children: [
        said,
        Positioned(left: 0, right: 0, bottom: 0, child: PhotoStamp(stamp: stamp!, corners: corners)),
      ],
    );
  }
}

/// A voice note: play, its bars filling as it plays, and how long it is.
class VoicePlayer extends StatefulWidget {
  const VoicePlayer({super.key, required this.m, required this.files, required this.label, this.width = 260, this.trailing, this.seconds = 0});
  final LinkMessage m;

  /// How long it is, when known before it is fetched (a customer's kept
  /// voice note, voice V7).
  final int seconds;
  final ChatFiles files;
  final String label;
  final double width;

  /// The message's time and ticks, last in the row.
  final Widget? trailing;

  @override
  State<VoicePlayer> createState() => _VoicePlayerState();
}

class _VoicePlayerState extends State<VoicePlayer> {
  AudioPlayer? _player;
  final _subs = <StreamSubscription<Object?>>[];
  bool _playing = false;
  Duration _at = Duration.zero;
  Duration _length = Duration.zero;

  @override
  void dispose() {
    for (final s in _subs) {
      s.cancel();
    }
    NowPlaying.gone(_player);
    _player?.dispose();
    super.dispose();
  }

  Future<void> _toggle() async {
    var p = _player;
    if (p == null) {
      // `preload="none"`: the note is fetched when it is first played.
      final f = widget.files.of(widget.m) ?? await widget.files.fetch(widget.m);
      if (f == null || !mounted) return;
      p = _player = AudioPlayer();
      _subs
        ..add(p.positionStream.listen((d) => setState(() => _at = d)))
        ..add(p.durationStream.listen((d) => setState(() => _length = d ?? Duration.zero)))
        ..add(
          p.playerStateStream.listen((s) {
            if (s.processingState == ProcessingState.completed) {
              p!.pause();
              p.seek(Duration.zero);
            }
            setState(() => _playing = s.playing && s.processingState != ProcessingState.completed);
          }),
        );
      // Played from a file of the app's own, as the player reads files.
      final dir = await getTemporaryDirectory();
      final file = File('${dir.path}/voice-${widget.m.id}${_ext(widget.m.attachment?.type)}');
      if (!file.existsSync()) await file.writeAsBytes(f.bytes, flush: true);
      await p.setFilePath(file.path);
    }
    if (p.playing) {
      await p.pause();
    } else {
      NowPlaying.play(p);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final length = _length == Duration.zero ? Duration(seconds: widget.seconds) : _length;
    final progress = length.inMilliseconds == 0 ? 0.0 : (_at.inMilliseconds / length.inMilliseconds).clamp(0.0, 1.0);
    // A lime play button, bars that fill as it plays, and the time
    // (docs/spec/mobile-app-look.md, "The chat").
    return Semantics(
      label: widget.label,
      button: true,
      value: '${_clock(_at)} of ${_clock(length)}',
      onTapHint: _playing ? 'Pause' : 'Play',
      onTap: _toggle,
      excludeSemantics: true,
      child: TkPress(
        onTap: _toggle,
        scale: 1,
        child: SizedBox(
          width: widget.width,
          height: 48,
          child: Row(
            children: [
              Container(
                width: 36,
                height: 36,
                decoration: const BoxDecoration(color: Color(0xFFC8F169), shape: BoxShape.circle),
                alignment: Alignment.center,
                child: TkIcon(_playing ? 'pause' : 'play', size: 16, fill: true, color: const Color(0xFF0D3B2E)),
              ),
              const SizedBox(width: 10),
              Expanded(
                child: CustomPaint(
                  size: const Size(double.infinity, 26),
                  painter: VoiceBars(seed: widget.m.id.hashCode, progress: progress, color: t.text),
                ),
              ),
              const SizedBox(width: 10),
              Text(_clock(_at > Duration.zero ? _at : length), style: tkText(size: 12, lineHeight: 1, color: widget.m.mine ? t.chatOutMeta : t.muted).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
              if (widget.trailing != null) ...[
                const SizedBox(width: 10),
                Padding(padding: const EdgeInsets.only(top: 18), child: widget.trailing),
              ],
            ],
          ),
        ),
      ),
    );
  }
}

/// A voice note's bars (the chat's, and a voice command's): the same for a note each time it is drawn, the
/// part played full and the rest soft.
class VoiceBars extends CustomPainter {
  VoiceBars({required this.seed, required this.progress, required this.color});
  final int seed;
  final double progress;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    const gap = 2.0, w = 3.0;
    final n = ((size.width + gap) / (w + gap)).floor();
    var x = seed & 0x7fffffff;
    final p = Paint()..isAntiAlias = true;
    for (var i = 0; i < n; i++) {
      x = (x * 1103515245 + 12345) & 0x7fffffff;
      final h = 5 + (x % 1000) / 1000 * (size.height - 5);
      final left = i * (w + gap);
      p.color = (i + 0.5) / n <= progress ? color : color.withValues(alpha: 0.4);
      canvas.drawRRect(RRect.fromRectAndRadius(Rect.fromLTWH(left, (size.height - h) / 2, w, h), const Radius.circular(1.5)), p);
    }
  }

  @override
  bool shouldRepaint(VoiceBars old) => old.progress != progress || old.color != color || old.seed != seed;
}

/// The file's ending, by its type, so the phone's player reads it.
String _ext(String? type) => switch (type) {
  'audio/ogg' => '.ogg',
  'audio/webm' => '.webm',
  'audio/mpeg' => '.mp3',
  _ => '.m4a',
};

String _clock(Duration d) => '${d.inMinutes}:${(d.inSeconds % 60).toString().padLeft(2, '0')}';
