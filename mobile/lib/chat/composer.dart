// The box to write in, as the web's (web/src/pages/ChatComposer.tsx
// ComposerView, AttachMenu.tsx, PendingFile.tsx, VoiceNote.tsx): the tools,
// the round box with the clip (attach_tray.dart, under the box: Photo,
// Camera, Document, then what the chat adds: `attachMore`) and the camera,
// and the microphone, which becomes Send once there are words or a file.
// What the message is with (a reply, an edit, a link's card, a file waiting
// for its caption, what went wrong) is in the box, over its words
// (docs/spec/mobile-app-look.md, "The message box"); a voice note records while
// the microphone is held (released, it goes; slid left, it is thrown away)
// or, tapped, until Done or Cancel.

import 'dart:async';
import 'dart:io';
import 'dart:ui' as ui;

import 'package:file_selector/file_selector.dart';
import 'package:flutter/foundation.dart' show ValueListenable, defaultTargetPlatform;
import 'package:flutter/gestures.dart' show kTouchSlop;
import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart' show ImagePicker, ImageSource;
import 'package:path_provider/path_provider.dart';
import 'package:record/record.dart';

import '../api/api.g.dart' show MadeTool;
import '../app/lock.dart' show stepOut;
import '../app/now_playing.dart';
import '../kit/icon.dart';
import '../kit/keyboard.dart' show KeyboardRoom;
import '../kit/kit.dart';
import '../kit/modal.dart' show showComingSoon;
import '../kit/motion.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attach_tray.dart';
import 'attachments.dart';
import 'file_card.dart' show FileTypeTile, documentTypeGroups, documentTypeOf, fileFamily, fileLine;
import 'link_preview.dart' show ComposerLinkCard, ComposerPreview;
import 'tag_box.dart' show putWords;
import 'quote.dart';
import 'tool_in_box.dart' show HeldBox;
import 'tools_panel.dart';
import 'pick_problem.dart';

/// Where a file to send comes from: the phone's gallery, camera and files.
class Pickers {
  const Pickers();

  /// A photo from the gallery. JPEG at 85: an iPhone's HEIC comes as a
  /// photo the server takes, and a phone's large photo well under the limit.
  Future<PickedFile?> photo({double? side}) => _image(ImageSource.gallery, side: side);

  /// A photo taken now, with the phone's own camera.
  Future<PickedFile?> camera({double? side}) => _image(ImageSource.camera, side: side);

  /// Up to [limit] photos from the gallery at once (a profile's photos);
  /// none when put away.
  ///
  /// [side]: the longest side it is sent at (photos.ts SEND_SIDE, a
  /// product's 1600), drawn smaller on the phone before it goes.
  Future<List<PickedFile>> photos(int limit, {double? side}) async {
    if (limit <= 0) return const [];
    if (limit == 1) {
      final one = await photo(side: side);
      return one == null ? const [] : [one];
    }
    final xs = await stepOut(() => ImagePicker().pickMultiImage(imageQuality: 85, requestFullMetadata: false, limit: limit, maxWidth: side, maxHeight: side));
    return [for (final x in xs.take(limit)) await _file(x)];
  }

  Future<PickedFile?> _image(ImageSource from, {double? side}) async {
    final x = await stepOut(() => ImagePicker().pickImage(source: from, imageQuality: 85, requestFullMetadata: false, maxWidth: side, maxHeight: side));
    return x == null ? null : _file(x);
  }

  Future<PickedFile> _file(XFile x) async {
    final bytes = await x.readAsBytes();
    final name = x.name.toLowerCase().endsWith('.png') ? x.name : '${x.name.split('.').first}.jpg';
    return PickedFile(bytes: bytes, name: name, type: name.endsWith('.png') ? 'image/png' : 'image/jpeg');
  }

  /// A PDF or a Word, Excel, PowerPoint, OpenDocument, CSV or text
  /// document from the phone's files (docs/spec/chat-previews-and-editing.md
  /// §1.1); its type by its name, the server reading the real one.
  Future<PickedFile?> document() async {
    final x = await stepOut(() => openFile(acceptedTypeGroups: documentTypeGroups));
    if (x == null) return null;
    final type = documentTypeOf(x.name);
    return PickedFile(bytes: await x.readAsBytes(), name: x.name, type: type.isNotEmpty ? type : (x.mimeType ?? 'application/octet-stream'));
  }
}

/// The microphone, for a voice note: AAC in MP4, which the server takes and
/// both kinds of phone play. A stop that comes while it is still starting
/// (a slow phone, the microphone question showing) waits for the start and
/// keeps nothing: there is no note yet, and nothing is left recording.
class Recorder {
  Recorder();
  AudioRecorder? _rec;
  String? _path;
  Future<bool>? _starting;
  bool _began = false;

  /// The phone's part, each a step a test can stand in for.
  @protected
  Future<bool> mayRecord() => (_rec ??= AudioRecorder()).hasPermission();
  @protected
  Future<String> place() async => '${(await getTemporaryDirectory()).path}/voice-${DateTime.now().microsecondsSinceEpoch}.m4a';
  @protected
  Future<void> begin(String path) =>
      (_rec ??= AudioRecorder()).start(const RecordConfig(encoder: AudioEncoder.aacLc, bitRate: 48000, numChannels: 1), path: path);
  @protected
  Future<String?> end() async => _rec?.stop();

  /// The note's bytes when kept; the file is removed either way.
  @protected
  Future<Uint8List?> take(String path, {required bool keep}) async {
    final f = File(path);
    if (!f.existsSync()) return null;
    final bytes = keep ? await f.readAsBytes() : null;
    f.deleteSync();
    return bytes;
  }

  /// Starts; false when the phone's microphone may not be used.
  Future<bool> start() {
    _began = false;
    final s = () async {
      if (!await mayRecord()) return false;
      final p = await place();
      _path = p;
      await NowPlaying.pause();
      await begin(p);
      _began = true;
      return true;
    }();
    _starting = s;
    return s;
  }

  /// Stops: the note when kept, nothing when thrown away (or when stopped
  /// before it had begun).
  Future<PickedFile?> stop({required bool keep}) async {
    final starting = _starting;
    _starting = null;
    if (starting == null) return null;
    final early = !_began;
    bool began;
    try {
      began = await starting;
    } on Object {
      began = false;
    }
    final path = _path;
    _path = null;
    _began = false;
    if (!began) return null;
    String? at;
    try {
      at = await end() ?? path;
    } on Object {
      at = path;
    }
    if (at == null) return null;
    try {
      final bytes = await take(at, keep: keep && !early);
      return bytes == null ? null : PickedFile(bytes: bytes, name: 'Voice note.m4a', type: 'audio/mp4');
    } on Object {
      return null;
    }
  }

  /// How often [level] tells.
  static const beat = Duration(milliseconds: 110);

  /// How loud it is now, 0 (quiet) to 1, while it records; nothing where the
  /// phone does not say.
  Stream<double> get level =>
      // dBFS: about -45 is a quiet room, 0 the loudest.
      _rec?.onAmplitudeChanged(beat).map((a) => ((a.current + 45) / 45).clamp(0.0, 1.0)) ?? const Stream.empty();

  void dispose() => _rec?.dispose();
}

/// VoiceNote.tsx MAX_VOICE_SECONDS, HOLD_MS, SLIDE_CANCEL_PX.
const _maxVoice = 600;
const _hold = Duration(milliseconds: 400);
const _slideCancel = 80.0;

/// `.composer-pill`'s and the round buttons' soft lift.
const _lift = [BoxShadow(color: Color(0x140E1A14), offset: Offset(0, 1), blurRadius: 2)];

/// The box to write in.
/// A message of ours being edited (chat-previews-and-editing.md §3.2): its
/// id, its words, the count of edits it had, and whether its words are a
/// file's caption (which may be emptied).
class EditDraft {
  const EditDraft({required this.id, required this.text, required this.edits, this.caption = false});
  final String id;
  final String text;
  final int edits;
  final bool caption;
}

class Composer extends StatefulWidget {
  const Composer({
    this.editing,
    this.onSaveEdit,
    this.onCancelEdit,
    super.key,
    required this.text,
    required this.onSend,
    required this.bottom,
    this.pickers = const Pickers(),
    this.recorder,
    this.hint = 'Message',
    this.label = 'Message',
    this.rules = businessFiles,
    this.busy = false,
    this.replying,
    this.onCancelReply,
    this.tools,
    this.onSayTool,
    this.onTools,
    this.linkPreview,
    this.attachMore,
    this.ghost = '',
  });

  final TextEditingController text;

  /// Faint after the caret: what may be typed next ("things and
  /// businesses", after "@").
  final String ghost;

  /// A link typed: its card above the box (chat-previews-and-editing.md
  /// §2.1); none without it.
  final ComposerPreview? linkPreview;

  /// A message of ours being edited: its words are in the box, the strip
  /// "Editing message" above it, and Send is a tick that saves.
  final EditDraft? editing;
  final void Function(EditDraft d, String text)? onSaveEdit;
  final VoidCallback? onCancelEdit;

  /// The message being answered: whose it is ("You", a name) and their
  /// colour, its words, its kind's icon, and its photo.
  final ({String who, String words, Color ink, String? icon, Widget? photo})? replying;
  final VoidCallback? onCancelReply;

  /// The tools panel this composer's button opens (with chat tools).
  final ToolsController? tools;

  /// The words said to one of the business's own tools, in the box with it
  /// (tool_in_box.dart): its form opens, filled in from them.
  final void Function(MadeTool tool, String words)? onSayTool;

  /// The tools button opens a sheet of its own (a customer's tools on You).
  final VoidCallback? onTools;

  /// Sends the words, with the file waiting for its caption if there is one.
  final void Function(String text, PickedFile? file) onSend;

  /// The phone's own inset at the bottom (its gesture bar).
  final double bottom;
  final Pickers pickers;
  final Recorder? recorder;

  /// The box's hint on a phone: the words before its comma (`hint()`).
  final String hint;

  /// What a screen reader calls the box.
  final String label;

  /// What may be sent here.
  final FileRules rules;

  /// Sending: Send waits.
  final bool busy;

  /// What Attach's sheet holds after Photo, Camera and Document: the
  /// chat's own (Order, Invoice them, Send money, Saved…), each with its
  /// colour, asked each time it opens, as the person may use them now.
  final List<AttachItem> Function()? attachMore;

  @override
  State<Composer> createState() => ComposerState();
}

class ComposerState extends State<Composer> {
  PickedFile? _file;
  String? _error;

  /// The box's focus: [focusBox] puts the caret in it (Saved's "@").
  final _box = FocusNode(debugLabel: 'The message box');

  /// Attach's tray is up, and how it goes.
  bool _attaching = false;
  AttachGoes _goes = AttachGoes.away;
  Offset? _outside;

  /// [_error] is the microphone's.
  bool _micError = false;

  /// The note as it is spoken: how loud now, how loud it was at each moment,
  /// and how far the finger has slid to cancel it.
  final _level = ValueNotifier<double>(0);
  final _levels = ValueNotifier<List<double>>(const []);
  final _slid = ValueNotifier<double>(0);
  StreamSubscription<double>? _hears;
  final _roundKey = GlobalKey();
  late final Recorder _recorder = widget.recorder ?? Recorder();

  /// Recording: the seconds so far (null when not), and whether it is held.
  int? _secs;

  /// Counts the recordings: one stopped before it had started is not
  /// begun after all when its start comes.
  int _take = 0;
  bool _holding = false;
  Timer? _tick;
  DateTime? _pressedAt;
  double _pressX = 0;

  @override
  void initState() {
    super.initState();
    _was = widget.text.text;
    widget.text.addListener(_typed);
    _box.addListener(_focused);
  }

  @override
  void dispose() {
    widget.text.removeListener(_typed);
    _box.dispose();
    _tick?.cancel();
    unawaited(_hears?.cancel());
    _level.dispose();
    _levels.dispose();
    _slid.dispose();
    if (widget.recorder == null) _recorder.dispose();
    super.dispose();
  }

  @override
  void didUpdateWidget(Composer oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (widget.editing != null && oldWidget.editing == null) {
      // The box is the edit's now: what was being written waits for it.
      final held = widget.tools?.held?.made == null ? '' : widget.tools!.find.text.trim();
      _kept = _shown.trim().isEmpty ? held : _shown;
    } else if (widget.editing == null && oldWidget.editing != null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted || widget.editing != null) return;
        if (_kept.isNotEmpty && widget.text.text.isEmpty) putWords(widget.text, _kept);
        _kept = '';
      });
    }
    // A message being edited or answered: the box is for it again.
    if ((widget.editing != null && oldWidget.editing == null) || (widget.replying != null && oldWidget.replying == null)) _forMessages();
  }

  void _forMessages() {
    if (widget.tools?.held == null) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) widget.tools?.letGo();
    });
  }

  /// Whether a tool may go in the box now: not over a message being edited,
  /// nor a file waiting for its caption.
  bool get free => widget.editing == null && _file == null && _secs == null;

  void _letGo() => widget.tools!.letGo();

  /// The message as it was: the caret moving is no change to it.
  String _was = '';

  /// The message as last drawn, and the one half written when an edit took
  /// the box: put back once that is saved or cancelled.
  String _shown = '';
  String _kept = '';

  /// Delete with nothing typed after the tool: the tool goes, as a word would.
  KeyEventResult _key(FocusNode _, KeyEvent e) {
    final tools = widget.tools;
    if (tools?.held == null || tools!.find.text.isNotEmpty || e is! KeyDownEvent || e.logicalKey != LogicalKeyboardKey.backspace) return KeyEventResult.ignored;
    _letGo();
    return KeyEventResult.handled;
  }

  void _typed() {
    // Words put in the box from elsewhere (a saved text, a way to ask).
    if (widget.text.text != _was) {
      _was = widget.text.text;
      if (_was.isNotEmpty) _forMessages();
    }
    widget.linkPreview?.typed(widget.text.text);
    setState(() {});
  }

  /// A message not sent after all (its sender said no): its file back
  /// above the box, unless another was chosen since.
  void putBack(PickedFile? f) {
    if (f == null || _file != null) return;
    setState(() => _file = f);
  }

  /// The caret in the box, the keyboard up (an Attach item that starts
  /// something typed there: Saved's "@").
  void focusBox() => _box.requestFocus();

  /// A file chosen: it waits above the box for its caption.
  void choose(PickedFile? f) {
    if (f == null) return;
    final problem = fileProblem(f, widget.rules);
    setState(() {
      _micError = false;
      _error = problem;
      _file = problem == null ? f : null;
    });
    if (problem == null) _forMessages();
  }

  List<AttachItem> _attachItems() => [
    AttachItem(label: 'Photo', icon: 'b-image', colour: AttachColour.photo, onTap: () => unawaited(_attach('photo'))),
    AttachItem(label: 'Camera', icon: 'b-camera', colour: AttachColour.camera, onTap: () => unawaited(_attach('camera'))),
    if (widget.rules.documents) AttachItem(label: 'Document', icon: 'b-file', colour: AttachColour.document, onTap: () => unawaited(_attach('document'))),
    ...?widget.attachMore?.call(),
  ];

  /// Attach (attach_tray.dart): under the box, where the keyboard sits; the
  /// keyboard, or the tools, go as it comes. Pressed again, it goes.
  void _openAttach() {
    if (_attaching) return _putAway();
    final tools = widget.tools;
    if (tools != null && tools.opened) {
      tools.swap = true;
      tools.close();
    } else {
      tools?.close();
    }
    FocusManager.instance.primaryFocus?.unfocus();
    setState(() {
      _attaching = true;
      _goes = AttachGoes.away;
    });
  }

  void _putAway([AttachGoes goes = AttachGoes.away]) {
    if (!mounted || (!_attaching && _goes == goes)) return;
    setState(() {
      _attaching = false;
      _goes = goes;
    });
  }

  /// The caret in the box: the keyboard comes in Attach's place.
  void _focused() {
    if (_box.hasFocus && _attaching) _putAway(AttachGoes.typing);
  }

  Future<void> _attach(String what) async {
    setState(() => _error = null);
    try {
      choose(await switch (what) {
        'photo' => widget.pickers.photo(),
        'document' => widget.pickers.document(),
        _ => widget.pickers.camera(),
      });
    } on Object catch (e) {
      if (!mounted) return;
      // The camera or photos refused (Android asks before every photo
      // taken, CAMERA being declared): plain words and the phone's
      // settings.
      if (what == 'document') {
        setState(() => (_micError = false, _error = 'That could not be opened. Try again.'));
      } else {
        sayPickProblem(context, e, camera: what == 'camera');
      }
    }
  }

  void _send([PickedFile? held]) {
    final made = widget.tools?.held?.made;
    if (made != null && held == null) {
      final words = widget.tools!.find.text.replaceAll(RegExp(r'\s+'), ' ').trim();
      if (words.isNotEmpty) widget.onSayTool?.call(made, String.fromCharCodes(words.runes.take(300)));
      return;
    }
    final edit = widget.editing;
    if (edit != null && held == null) {
      final words = widget.text.text.trim();
      if (words.isEmpty && !edit.caption) return;
      widget.text.clear();
      widget.onSaveEdit?.call(edit, words);
      return;
    }
    final f = held ?? _file;
    final words = held != null ? '' : widget.text.text.trim();
    if (words.isEmpty && f == null) return;
    if (held == null) {
      widget.text.clear();
      setState(() => _file = null);
    }
    widget.onSend(words, f);
  }

  // --- the voice note ---

  Future<void> _record() async {
    _putAway();
    setState(() => _error = null);
    final take = ++_take;
    bool ok;
    try {
      ok = await _recorder.start();
    } on Object {
      ok = false;
    }
    // Stopped (or thrown away) while it was starting: that one is over.
    if (!mounted || take != _take) return;
    if (!ok) {
      setState(() {
        _holding = false;
        _micError = true;
        _error = 'Taskiem may not use your microphone: allow it in your phone’s settings.';
      });
      return;
    }
    setState(() => _secs = 0);
    _hears = _recorder.level.listen((v) {
      _level.value = v;
      _levels.value = [..._levels.value.skip(_levels.value.length > 60 ? 1 : 0), v];
    }, onError: (Object _) {});
    _tick = Timer.periodic(const Duration(seconds: 1), (_) {
      setState(() => _secs = (_secs ?? 0) + 1);
      if ((_secs ?? 0) >= _maxVoice) _stop(keep: true, send: _holding);
    });
  }

  /// Done keeps it to send with a caption; a held note released goes now;
  /// Cancel, or sliding away, throws it away.
  Future<void> _stop({required bool keep, bool send = false}) async {
    _take++;
    _tick?.cancel();
    unawaited(_hears?.cancel());
    PickedFile? f;
    try {
      f = await _recorder.stop(keep: keep);
    } on Object {
      f = null;
    }
    if (!mounted) return;
    setState(() {
      _secs = null;
      _holding = false;
    });
    _level.value = _slid.value = 0;
    _levels.value = const [];
    if (f == null) return;
    if (send) {
      _send(f);
    } else {
      choose(f);
    }
  }

  void _press(PointerDownEvent e) {
    _pressedAt = DateTime.now();
    _pressX = e.position.dx;
    setState(() => _holding = true);
    _record();
  }

  void _move(PointerMoveEvent e) {
    if (!_holding) return;
    final by = _pressX - e.position.dx;
    _slid.value = by.clamp(0.0, _slideCancel);
    if (by > _slideCancel) _stop(keep: false);
  }

  void _release(PointerUpEvent e) {
    if (!_holding) return;
    final at = _pressedAt;
    if (at != null && DateTime.now().difference(at) < _hold) {
      // A tap: it records until Done or Cancel.
      _slid.value = 0;
      setState(() => _holding = false);
    } else {
      _stop(keep: true, send: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    _shown = widget.text.text;
    final file = _file;
    final tool = widget.tools?.held;
    // A tool's list is found in as one types: there is nothing to send.
    final words = tool == null ? widget.text.text.trim().isNotEmpty : tool.made != null && widget.tools!.find.text.trim().isNotEmpty;
    final recording = _secs != null || _holding;
    return PopScope(
      canPop: !_attaching || defaultTargetPlatform != TargetPlatform.android,
      onPopInvokedWithResult: (popped, _) {
        if (!popped) _putAway();
      },
      child: TapRegion(
        // A press on the chat puts Attach away; what is in the chat still
        // answers its own press, and scrolling it keeps the tray.
        enabled: _attaching,
        onTapOutside: (e) => _outside = e.position,
        onTapUpOutside: (e) {
          final from = _outside;
          if (from != null && (e.position - from).distance < kTouchSlop) _putAway();
        },
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              // On the chat's wallpaper, as WhatsApp's (`.chat-pane .composer` on a
              // phone): no strip of its own.
              // `.chat-pane .composer { padding: 8px 10px 12px; gap: 8px }`
              padding: const EdgeInsets.fromLTRB(8, 8, 8, 12),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  Expanded(
                    child: Stack(
                      children: [
                        // Kept while a note records, unseen: its caret and the
                        // keyboard stay, and what waits in it.
                        Offstage(offstage: recording, child: _field(t, file, words)),
                        if (recording) _recordingBar(t),
                      ],
                    ),
                  ),
                  ComposerFold(shown: !recording || _holding, child: Padding(padding: const EdgeInsets.only(left: 6), child: _go(t, file, words))),
                ],
              ),
            ),
            AttachTray(items: _attachItems(), open: _attaching, goes: _goes, bottom: widget.bottom, onClose: _putAway),
          ],
        ),
      ),
    );
  }

  Widget _toolsButton(TkTokens t) => ListenableBuilder(
    listenable: widget.tools ?? const _Still(),
    builder: (context, _) {
      // `.composer-tools.open { background: var(--brand); color: var(--brand-dark) }`
      final open = widget.tools?.lit ?? false;
      final time = tkStill(context) ? Duration.zero : const Duration(milliseconds: 260);
      return TapArea(
        child: Semantics(
          button: true,
          expanded: widget.tools == null ? null : open,
          label: widget.tools == null ? 'Chat tools' : (open ? 'Close tools' : 'Open tools'),
          child: TkPress(
            // Without chat tools, the tools are not here yet.
            onTap: () {
              if (_attaching) _putAway(widget.tools == null ? AttachGoes.away : AttachGoes.tools);
              (widget.tools?.toggle ?? widget.onTools ?? () => showComingSoon(context))();
            },
            child: AnimatedContainer(
              duration: time,
              curve: Tk.easeOut,
              width: 38,
              height: 38,
              margin: const EdgeInsets.symmetric(vertical: 2),
              // Lit while its tray is up: a soft round behind it.
              decoration: BoxDecoration(color: open ? TkTrayLook.of(context).held : TkTrayLook.of(context).held.withValues(alpha: 0), shape: BoxShape.circle),
              alignment: Alignment.center,
              // Its four squares turn a quarter as the tools come.
              child: AnimatedRotation(
                turns: open ? 0.25 : 0,
                duration: time,
                curve: Tk.ease,
                child: TkIcon('grid', size: 21, stroke: 2, color: open ? TkTrayLook.of(context).heldInk : t.muted),
              ),
            ),
          ),
        ),
      );
    },
  );

  /// The box: what the message is with (a reply, a file, a link's card, what
  /// went wrong) in its top, over the words being written.
  Widget _field(TkTokens t, PickedFile? file, bool words) {
    Widget small(Widget icon, String label, VoidCallback onTap, {bool? expanded}) => TapArea(
      child: Semantics(
        button: true,
        expanded: expanded,
        label: label,
        child: TkPress(
          onTap: onTap,
          child: SizedBox(width: 38, height: 42, child: Center(child: icon)),
        ),
      ),
    );
    final time = tkStill(context) ? Duration.zero : const Duration(milliseconds: 220);
    final tool = widget.tools?.held;
    final finds = tool?.tool != null;
    final style = tkText(size: 15.5, lineHeight: 1.4, color: t.text);
    final controller = tool == null ? widget.text : widget.tools!.find;
    return Container(
      constraints: const BoxConstraints(minHeight: 46),
      decoration: BoxDecoration(color: boxColor(context), borderRadius: BorderRadius.circular(23), boxShadow: _lift),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          ListenableBuilder(listenable: widget.linkPreview ?? const _Still(), builder: (context, _) => BoxTop(children: _with(file))),
          ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 46),
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 2),
              child: Row(
                // The box growing, its buttons stay by its last line.
                crossAxisAlignment: CrossAxisAlignment.end,
                children: [
                  _toolsButton(t),
                  Expanded(
                    child: HeldBox(tools: widget.tools, onLetGo: _letGo, child: TapField(child: Padding(
                      padding: const EdgeInsets.fromLTRB(6, 10, 4, 10),
                      child: Material(
                        type: MaterialType.transparency,
                        // Its own box, not the kit's TkTextBox: a chat keeps its
                        // microphone for voice notes and never types by voice
                        // (docs/spec/voice.md §31.7).
                        child: Semantics(
                          label: tool == null ? widget.label : (finds ? 'Find in ${tool.title}' : 'What to say to ${tool.title}'),
                          textField: true,
                          child: Focus(
                            canRequestFocus: false,
                            skipTraversal: true,
                            includeSemantics: false,
                            onKeyEvent: _key,
                            child: BoxWords(
                              controller: controller,
                              style: style,
                              ghost: tool == null && file == null ? widget.ghost : '',
                              child: TextField(
                                controller: controller,
                                focusNode: _box,
                                minLines: 1,
                                maxLines: finds ? 1 : _mostLines(context, style),
                                maxLength: 4000,
                                buildCounter: (_, {required currentLength, required isFocused, maxLength}) => null,
                                textCapitalization: finds ? TextCapitalization.none : TextCapitalization.sentences,
                                keyboardType: finds ? TextInputType.text : TextInputType.multiline,
                                textInputAction: finds ? TextInputAction.search : TextInputAction.newline,
                                cursorColor: t.text,
                                showCursor: !TkField.debugHideCaret,
                                style: style,
                                decoration: InputDecoration.collapsed(
                                  hintText: file != null ? 'Add a caption' : (tool == null ? widget.hint : (finds ? 'Type to find' : 'Say it in your own words')),
                                  hintMaxLines: tool == null ? null : 1,
                                  hintStyle: tkText(size: 15.5, lineHeight: 1.4, color: t.muted),
                                ),
                              ),
                            ),
                          ),
                        ),
                      ),
                    ))),
                  ),
                  // Both away while a tool is in the box.
                  ComposerFold(
                    shown: tool == null,
                    child: small(
                      // Lit, and leaning a little, while its tray is up.
                      AnimatedRotation(
                        turns: _attaching ? 0.06 : 0,
                        duration: time,
                        curve: Tk.springBounce,
                        child: TweenAnimationBuilder<Color?>(
                          tween: ColorTween(end: _attaching ? TkLook.of(context).accent : t.muted),
                          duration: time,
                          builder: (context, c, _) => TkIcon('attach', size: 19, color: c ?? t.muted),
                        ),
                      ),
                      'Attach',
                      _openAttach,
                      expanded: _attaching,
                    ),
                  ),
                  // As WhatsApp's: the camera folds away while there are words,
                  // Attach sliding into its place and the box taking the room;
                  // it comes back when the box is empty. Gone while a file waits.
                  if (file == null)
                    ComposerFold(shown: !words && tool == null, child: small(TkIcon('camera', size: 19, color: t.muted), 'Take a photo', () {
                      _putAway();
                      unawaited(_attach('camera'));
                    })),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  /// What the message is with, one over the other.
  List<Widget> _with(PickedFile? file) => [
    if (_error != null) _Wrong(_error!, mic: _micError),
    if (widget.editing != null)
      BoxQuote.editing(line: widget.editing!.text, onClose: widget.onCancelEdit)
    else if (widget.replying case final r?)
      BoxQuote(who: r.who, said: 'Replying to ${r.who == 'You' ? 'your message' : r.who}', line: r.words, ink: r.ink, icon: r.icon, photo: r.photo, close: 'Cancel the reply', onClose: widget.onCancelReply),
    if (file == null && widget.tools?.held == null && widget.linkPreview != null && widget.linkPreview!.shows) ComposerLinkCard(preview: widget.linkPreview!),
    if (file != null) _Pending(key: ObjectKey(file), file: file, onRemove: () => setState(() => _file = null)),
  ];

  /// At the box's end: Send, the edit's tick, or the microphone; the one
  /// round, its icon turning into the other.
  Widget _go(TkTokens t, PickedFile? file, bool words) {
    final editing = widget.editing;
    Widget round(String icon) => _Round(key: _roundKey, icon: icon, held: _holding, level: _level, slid: _slid);
    if (_holding || (editing == null && !words && file == null)) {
      // MicButton: hold to record, release to send; tap to record and
      // send when done.
      return TapArea(child: Semantics(
        button: true,
        label: 'Record a voice note',
        hint: 'Hold to record, release to send. Tap to record and send when you are done.',
        // A screen reader's double tap: a tap, recording until Done or
        // Cancel.
        onTap: _record,
        child: Listener(
          onPointerDown: _press,
          onPointerMove: _move,
          onPointerUp: _release,
          onPointerCancel: (_) => _holding ? _stop(keep: false) : null,
          child: round('mic'),
        ),
      ));
    }
    final can = !widget.busy && (editing == null || words || editing.caption);
    return TapArea(child: Semantics(
      button: true,
      label: editing != null ? 'Save the edit' : 'Send',
      child: TkPress(onTap: can ? _send : null, child: round(editing != null ? 'check' : 'arrow-up')),
    ));
  }

  /// RecordingBar: the time, and how to send or cancel it while it is held;
  /// tapped, how loud it is, Cancel and Done.
  Widget _recordingBar(TkTokens t) {
    final s = _secs ?? 0;
    final still = tkStill(context);
    final clock = '${s ~/ 60}:${(s % 60).toString().padLeft(2, '0')}';
    final time = 'Recording $clock';
    final style = tkText(size: 15.5, weight: 560, lineHeight: 1.3, color: t.text).copyWith(fontFeatures: const [ui.FontFeature.tabularFigures()]);
    Widget said([String? short]) => Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        // The red dot breathing with each second.
        AnimatedContainer(
          duration: still ? Duration.zero : const Duration(milliseconds: 600),
          curve: Curves.easeInOut,
          width: 10,
          height: 10,
          decoration: BoxDecoration(color: t.danger, shape: BoxShape.circle, boxShadow: [BoxShadow(color: t.danger.withValues(alpha: 0.18), spreadRadius: s.isEven ? 4 : 1.5)]),
        ),
        const SizedBox(width: 11),
        Flexible(child: Semantics(liveRegion: true, child: Text(short ?? time, semanticsLabel: time, maxLines: 1, softWrap: false, overflow: TextOverflow.fade, style: style))),
      ],
    );
    double wide(String words, TextStyle style) {
      final p = TextPainter(text: TextSpan(text: words, style: style), textDirection: TextDirection.ltr, textScaler: MediaQuery.textScalerOf(context))..layout();
      final w = p.width;
      p.dispose();
      return w;
    }

    final cancel = _BoxWord('Cancel', semantics: 'Cancel the voice note', onTap: () => _stop(keep: false));
    final done = _BoxWord('Done', strong: true, onTap: () => _stop(keep: true));
    return Container(
      constraints: const BoxConstraints(minHeight: 46),
      width: double.infinity,
      padding: EdgeInsets.fromLTRB(17, 0, _holding ? 14 : 8, 0),
      decoration: BoxDecoration(color: boxColor(context), borderRadius: BorderRadius.circular(23), boxShadow: _lift),
      child: LayoutBuilder(
        builder: (context, box) {
          // Both on one line, or (large text) one over the other.
          final one = 21 + wide(time, style);
          if (_holding) {
            final beside = box.maxWidth - 14 - wide('slide left to cancel', tkText(size: 13));
            // A narrow phone has the time alone; large text, one over the other.
            final fits = one <= beside, narrow = 21 + wide(clock, style) <= beside;
            final row = fits || narrow;
            final hint = Text('release to send,\nslide left to cancel', textAlign: row ? TextAlign.end : TextAlign.start, style: tkText(size: 13, lineHeight: 1.25, color: t.muted));
            final told = ValueListenableBuilder<double>(
              valueListenable: _slid,
              child: hint,
              // It goes with the finger, fainter as letting go would cancel.
              builder: (context, x, child) => Opacity(opacity: 1 - 0.75 * (x / _slideCancel).clamp(0.0, 1.0), child: Transform.translate(offset: Offset(-x * 0.35, 0), child: child)),
            );
            return ConstrainedBox(
              constraints: const BoxConstraints(minHeight: 46),
              child: row
                  ? Row(mainAxisAlignment: MainAxisAlignment.spaceBetween, children: [said(fits ? null : clock), told])
                  : Padding(
                      padding: const EdgeInsets.symmetric(vertical: 8),
                      child: Column(mainAxisAlignment: MainAxisAlignment.center, crossAxisAlignment: CrossAxisAlignment.start, children: [said(), told]),
                    ),
            );
          }
          final words = wide('Cancel', _BoxWord.of(t, false)) + wide('Done', _BoxWord.of(t, true)) + 36;
          final bars = box.maxWidth - one - words - 22;
          if (bars < 0) {
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Padding(padding: const EdgeInsets.only(top: 12), child: said()),
                Wrap(alignment: WrapAlignment.spaceBetween, children: [cancel, done]),
              ],
            );
          }
          return Row(
            children: [
              said(),
              const SizedBox(width: 11),
              Expanded(child: bars < 24 ? const SizedBox.shrink() : LiveBars(levels: _levels)),
              const SizedBox(width: 11),
              cancel,
              done,
            ],
          );
        },
      ),
    );
  }
}

/// The message box where only words are sent (a question to Taskiem's team):
/// the chat's box with its round Send, no tools, files or voice notes.
class WordsComposer extends StatefulWidget {
  const WordsComposer({super.key, required this.text, required this.onSend, required this.bottom, this.label = 'Message', this.most = 4000, this.busy = false, this.wrong});
  final TextEditingController text;
  final VoidCallback onSend;

  /// The phone's own inset at the bottom (its gesture bar).
  final double bottom;

  /// What a screen reader calls the box.
  final String label;

  /// The most letters it takes.
  final int most;

  /// Sending: Send waits.
  final bool busy;

  /// Why it was not sent, in the box's top.
  final String? wrong;

  @override
  State<WordsComposer> createState() => _WordsComposerState();
}

class _WordsComposerState extends State<WordsComposer> {
  final _box = FocusNode(debugLabel: 'The message box');
  static const _still = AlwaysStoppedAnimation<double>(0);

  @override
  void dispose() {
    _box.dispose();
    super.dispose();
  }

  /// Send; with nothing written, the caret in the box.
  void _send() => widget.text.text.trim().isEmpty ? _box.requestFocus() : widget.onSend();

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final style = tkText(size: 15.5, lineHeight: 1.4, color: t.text);
    return Padding(
      padding: EdgeInsets.fromLTRB(8, 8, 8, 12 + widget.bottom),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          Expanded(
            child: Container(
              constraints: const BoxConstraints(minHeight: 46),
              decoration: BoxDecoration(color: boxColor(context), borderRadius: BorderRadius.circular(23), boxShadow: _lift),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  BoxTop(children: [if (widget.wrong case final w?) _Wrong(w, mic: false)]),
                  TapField(
                    child: Padding(
                      padding: const EdgeInsets.fromLTRB(16, 12, 16, 12),
                      child: Material(
                        type: MaterialType.transparency,
                        child: Semantics(
                          label: widget.label,
                          textField: true,
                          child: TextField(
                            controller: widget.text,
                            focusNode: _box,
                            minLines: 1,
                            maxLines: _mostLines(context, style),
                            maxLength: widget.most,
                            buildCounter: (_, {required currentLength, required isFocused, maxLength}) => null,
                            textCapitalization: TextCapitalization.sentences,
                            keyboardType: TextInputType.multiline,
                            textInputAction: TextInputAction.newline,
                            cursorColor: t.text,
                            showCursor: !TkField.debugHideCaret,
                            style: style,
                            decoration: InputDecoration.collapsed(hintText: 'Message', hintStyle: tkText(size: 15.5, lineHeight: 1.4, color: t.muted)),
                          ),
                        ),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(width: 6),
          TapArea(
            child: Semantics(
              button: true,
              enabled: !widget.busy,
              label: widget.busy ? 'Sending…' : 'Send',
              child: TkPress(
                onTap: widget.busy ? null : _send,
                child: AnimatedOpacity(
                  opacity: widget.busy ? 0.5 : 1,
                  duration: tkStill(context) ? Duration.zero : const Duration(milliseconds: 160),
                  child: const _Round(icon: 'arrow-up', held: false, level: _still, slid: _still),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

/// The box's most lines: at large text on a short phone fewer, or Send
/// would be under the keyboard.
int _mostLines(BuildContext context, TextStyle style) {
  final room = MediaQuery.sizeOf(context).height - KeyboardRoom.heightOf(context);
  final line = MediaQuery.textScalerOf(context).scale(style.fontSize!) * style.height!;
  return (room * 0.45 / line).floor().clamp(2, 6);
}

/// The box's ground: white, and in the dark the paper's, so it shows on
/// the wallpaper.
Color boxColor(BuildContext context) => TkTheme.of(context).mode == TkMode.dark ? TkPaperLook.of(context).paper : TkTheme.tokens(context).panel;

/// The round at the box's end: held, it grows under the finger, a soft ring
/// round it as large as the voice is loud, and goes a little with the slide.
class _Round extends StatelessWidget {
  const _Round({super.key, required this.icon, required this.held, required this.level, required this.slid});
  final String icon;
  final bool held;
  final ValueListenable<double> level, slid;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final still = tkStill(context);
    final time = still ? Duration.zero : const Duration(milliseconds: 220);
    final ground = dark ? t.brandDark : t.brand;
    final face = AnimatedScale(
      scale: held ? 56 / 46 : 1,
      duration: time,
      curve: held ? Tk.springBounce : Tk.ease,
      child: Container(
        width: 46,
        height: 46,
        decoration: BoxDecoration(color: ground, shape: BoxShape.circle),
        alignment: Alignment.center,
        child: AnimatedSwitcher(
          duration: still ? Duration.zero : const Duration(milliseconds: 180),
          transitionBuilder: (child, a) => FadeTransition(opacity: a, child: ScaleTransition(scale: Tween(begin: 0.6, end: 1.0).animate(a), child: child)),
          child: TkIcon(icon, key: ValueKey(icon), size: 22, stroke: 2.4, color: dark ? t.brandDarkText : t.brandDark),
        ),
      ),
    );
    return ValueListenableBuilder<double>(
      valueListenable: slid,
      builder: (context, x, child) => Transform.translate(offset: Offset(held ? -x * 0.35 : 0, 0), child: child),
      child: Stack(
        clipBehavior: Clip.none,
        alignment: Alignment.center,
        children: [
          Positioned(
            left: -13,
            top: -13,
            right: -13,
            bottom: -13,
            child: IgnorePointer(
              child: ValueListenableBuilder<double>(
                valueListenable: level,
                builder: (context, v, _) => AnimatedScale(
                  scale: held ? 1 + 0.35 * v : 0.6,
                  duration: still ? Duration.zero : const Duration(milliseconds: 140),
                  curve: Curves.easeOut,
                  child: AnimatedOpacity(opacity: held ? 1 : 0, duration: time, child: DecoratedBox(decoration: BoxDecoration(color: ground.withValues(alpha: 0.13), shape: BoxShape.circle))),
                ),
              ),
            ),
          ),
          face,
        ],
      ),
    );
  }
}

/// How loud the note is as it is spoken: a bar for each moment, the newest
/// coming in at the end, each going back as the next comes.
class LiveBars extends StatefulWidget {
  const LiveBars({super.key, required this.levels});
  final ValueListenable<List<double>> levels;

  @override
  State<LiveBars> createState() => _LiveBarsState();
}

class _LiveBarsState extends State<LiveBars> with SingleTickerProviderStateMixin {
  late final _on = AnimationController(vsync: this, duration: Recorder.beat, value: 1);

  @override
  void initState() {
    super.initState();
    widget.levels.addListener(_next);
  }

  void _next() {
    if (mounted) tkStill(context) ? setState(() {}) : unawaited(_on.forward(from: 0));
  }

  @override
  void dispose() {
    widget.levels.removeListener(_next);
    _on.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => ExcludeSemantics(
    child: RepaintBoundary(
      child: CustomPaint(size: const Size(double.infinity, 28), painter: _Bars(widget.levels, _on, TkTrayLook.of(context).selling)),
    ),
  );
}

class _Bars extends CustomPainter {
  _Bars(this.levels, this.on, this.color) : super(repaint: Listenable.merge([on, levels]));
  final ValueListenable<List<double>> levels;
  final Animation<double> on;
  final Color color;

  static const _wide = 2.6, _step = 5.0;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.clipRect(Offset.zero & size);
    final paint = Paint()..color = color;
    final all = levels.value;
    // The newest is still coming in from the end.
    final late = (1 - on.value) * _step;
    for (var i = 0; i * _step < size.width + _step; i++) {
      final v = i < all.length ? all[all.length - 1 - i] : 0.0;
      final h = 3 + (size.height - 6) * v;
      final x = size.width - _wide - i * _step + late;
      canvas.drawRRect(RRect.fromRectAndRadius(Rect.fromLTWH(x, (size.height - h) / 2, _wide, h), const Radius.circular(2)), paint);
    }
  }

  @override
  bool shouldRepaint(_Bars old) => old.color != color || old.levels != levels;
}

/// A word pressed in the box (Remove, Cancel, Done): no button drawn round
/// it, a finger's room all the same.
class _BoxWord extends StatelessWidget {
  const _BoxWord(this.label, {required this.onTap, this.semantics, this.strong = false});
  final String label;
  final String? semantics;
  final VoidCallback onTap;

  /// The one that goes on, in green.
  final bool strong;

  static TextStyle of(TkTokens t, bool strong, [Color? ink]) => tkText(size: strong ? 15.3 : 14.6, weight: strong ? 640 : 570, lineHeight: 1.3, color: ink ?? t.muted);

  @override
  Widget build(BuildContext context) => TapArea(
    child: Semantics(
      button: true,
      label: semantics ?? label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        scale: 0.95,
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 11),
          child: Text(label, style: of(TkTheme.tokens(context), strong, strong ? TkLook.of(context).accent : null)),
        ),
      ),
    ),
  );
}

/// What the message is with, in the top of its box, a hairline under it (a
/// quoted message has its own panel, and none);
/// the box grows and shrinks as they come and go.
class BoxTop extends StatelessWidget {
  const BoxTop({super.key, required this.children});
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final all = children.isEmpty
        ? const SizedBox(width: double.infinity)
        : Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final x in children) TkIn(key: ValueKey(x.key ?? x.runtimeType), duration: const Duration(milliseconds: 240), dy: 8, child: x),
              if (children.last is! BoxQuote) Container(height: 1, color: TkPaperLook.of(context).rule),
            ],
          );
    return ClipRRect(
      borderRadius: const BorderRadius.vertical(top: Radius.circular(23)),
      child: tkStill(context) ? all : AnimatedSize(duration: const Duration(milliseconds: 220), curve: Tk.ease, alignment: Alignment.topCenter, child: all),
    );
  }
}

/// What the message answers, or the one being edited, in the box's top.
class BoxQuote extends StatelessWidget {
  const BoxQuote({super.key, required this.who, this.said, required this.line, this.ink, this.icon, this.photo, required this.close, this.onClose});

  /// The message of ours being edited.
  const BoxQuote.editing({super.key, required this.line, this.onClose}) : who = 'Editing message', said = null, ink = null, icon = null, photo = null, close = 'Cancel the edit';

  final String who, line, close;
  final String? said, icon;

  /// Whose it is, in their colour; the green by default.
  final Color? ink;
  final Widget? photo;
  final VoidCallback? onClose;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(6, 6, 6, 0),
    child: QuotePanel(who: who, said: said, line: line, ink: ink ?? TkLook.of(context).limeInk, icon: icon, photo: photo, ground: TkQuoteLook.of(context).box, close: close, onClose: onClose),
  );
}

/// What went wrong, in red.
class _Wrong extends StatelessWidget {
  const _Wrong(this.words, {required this.mic});
  final String words;
  final bool mic;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(14, 10, 14, 10),
      child: Row(
        children: [
          TkIcon(mic ? 'mic' : 'b-warn', size: 20, stroke: 1.9, color: t.danger),
          const SizedBox(width: 11),
          Expanded(child: Semantics(liveRegion: true, child: Text(words, style: tkText(size: 14, lineHeight: 1.35, color: t.danger)))),
        ],
      ),
    );
  }
}

/// PendingFile.tsx: a file waiting for its caption: the photo itself, or
/// the name and size, and Remove.
class _Pending extends StatelessWidget {
  const _Pending({super.key, required this.file, required this.onRemove});
  final PickedFile file;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final quiet = tkText(size: 13, lineHeight: 1.35, color: t.muted);
    final remove = _BoxWord('Remove', semantics: 'Remove the file', onTap: onRemove);
    if (file.photo) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(7, 7, 7, 0),
            child: Semantics(image: true, label: 'Preview of ${file.name}', child: _PendingPhoto(file: file)),
          ),
          Padding(
            padding: const EdgeInsets.fromLTRB(14, 2, 5, 4),
            child: Row(children: [Expanded(child: Text('Photo: ${file.name} · ${fileSize(file.bytes.length)}', style: quiet)), remove]),
          ),
        ],
      );
    }
    return Padding(
      padding: EdgeInsets.fromLTRB(file.voice ? 14 : 11, 6, 5, 6),
      child: Row(
        children: [
          if (file.voice) ...[
            TkIcon('mic', size: 22, stroke: 1.9, color: TkTrayLook.of(context).selling),
            const SizedBox(width: 12),
            Expanded(child: Text('Voice note · ${fileSize(file.bytes.length)}', style: quiet.copyWith(fontSize: 14.5))),
          ] else ...[
            // The card the chat will show: the type's icon and line.
            FileTypeTile(fileFamily(type: file.type, name: file.name)),
            const SizedBox(width: 11),
            Expanded(
              child: MergeSemantics(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(file.name, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14, weight: 600, lineHeight: 1.32, color: t.text)),
                    Text(fileLine(file.attachment), style: quiet),
                  ],
                ),
              ),
            ),
          ],
          remove,
        ],
      ),
    );
  }
}

class _PendingPhoto extends StatefulWidget {
  const _PendingPhoto({required this.file});
  final PickedFile file;

  @override
  State<_PendingPhoto> createState() => _PendingPhotoState();
}

class _PendingPhotoState extends State<_PendingPhoto> {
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
    final t = TkTheme.tokens(context);
    final size = _size;
    if (size == null) return const SizedBox.shrink();
    return LayoutBuilder(
      builder: (context, box) {
        final h = (box.maxWidth * size.height / size.width).clamp(0.0, 200.0);
        return ClipRRect(
          borderRadius: BorderRadius.circular(17),
          child: Container(
            width: box.maxWidth,
            height: h,
            color: t.panel2,
            child: Image.memory(widget.file.bytes, fit: BoxFit.contain, gaplessPlayback: true),
          ),
        );
      },
    );
  }
}

/// The message's words, some of them marked: those that name one of the
/// business's own tools ("spent"), as the tool in the box is highlighted.
class MarkedWords extends TextEditingController {
  MarkedWords(this.marks);

  /// How many of the first characters are marked now.
  final int Function(String text) marks;
  int get mark => marks(text).clamp(0, text.length);

  @override
  TextSpan buildTextSpan({required BuildContext context, TextStyle? style, required bool withComposing}) {
    final n = mark;
    if (n == 0) return super.buildTextSpan(context: context, style: style, withComposing: withComposing);
    final ink = TextStyle(color: TkTrayLook.of(context).heldInk);
    const under = TextStyle(decoration: TextDecoration.underline);
    final at = value.isComposingRangeValid && withComposing ? value.composing : TextRange.empty;
    // Cut where the mark ends and where the word being typed starts and ends.
    final cuts = {0, n, if (at.isValid) ...[at.start, at.end], text.length}.toList()..sort();
    return TextSpan(
      style: style,
      children: [
        for (var i = 0; i + 1 < cuts.length; i++)
          TextSpan(
            text: text.substring(cuts[i], cuts[i + 1]),
            style: [if (cuts[i] < n) ink, if (at.isValid && cuts[i] >= at.start && cuts[i] < at.end) under].fold<TextStyle?>(null, (a, b) => a?.merge(b) ?? b),
          ),
      ],
    );
  }
}

/// The box's words ([child], a field in [style]), the marked ones on their
/// highlight, and after the caret, faint, what may be typed next ([ghost]).
class BoxWords extends StatelessWidget {
  const BoxWords({super.key, required this.controller, required this.style, this.ghost = '', required this.child});
  final TextEditingController controller;
  final TextStyle style;
  final String ghost;
  final Widget child;

  @override
  Widget build(BuildContext context) => ValueListenableBuilder(
    valueListenable: controller,
    child: child,
    builder: (context, v, child) {
      final c = controller;
      final mark = c is MarkedWords ? c.mark : 0;
      final scaler = MediaQuery.textScalerOf(context);
      final last = v.selection.baseOffset < 0 || (v.selection.isCollapsed && v.selection.baseOffset == v.text.length);
      // The highlight is drawn along the word as it is recognised.
      return TweenAnimationBuilder<double>(
        tween: Tween(end: mark > 0 ? 1 : 0),
        duration: tkStill(context) || mark == 0 ? Duration.zero : const Duration(milliseconds: 260),
        curve: Tk.easeOut,
        child: child,
        builder: (context, on, child) => CustomPaint(
          painter: mark == 0 ? null : _Marker(v.text, mark, style, scaler, TkTrayLook.of(context).held, on),
          foregroundPainter: ghost.isEmpty || !last || v.text.isEmpty ? null : _Ghost(v.text, ghost, style, scaler, TkTheme.tokens(context).muted),
          child: child,
        ),
      );
    },
  );
}

/// The room a field keeps at its line's end for its caret.
const _caret = 3.0;

class _Marker extends CustomPainter {
  const _Marker(this.text, this.mark, this.style, this.scaler, this.color, this.on);
  final String text;
  final int mark;
  final TextStyle style;
  final TextScaler scaler;
  final Color color;
  final double on;

  @override
  void paint(Canvas canvas, Size size) {
    final p = TextPainter(text: TextSpan(text: text, style: style), textDirection: TextDirection.ltr, textScaler: scaler)..layout(maxWidth: size.width - _caret);
    // More lines than the box shows: the first ones are out of sight.
    if (p.height <= size.height + 1) {
      final boxes = p.getBoxesForSelection(TextSelection(baseOffset: 0, extentOffset: mark));
      var left = boxes.fold(0.0, (a, b) => a + b.right - b.left) * on;
      for (final b in boxes) {
        if (left <= 0) break;
        final w = left < b.right - b.left ? left : b.right - b.left;
        left -= w;
        canvas.drawRRect(RRect.fromRectAndRadius(Rect.fromLTRB(b.left - 5, b.top - 1, b.left + w + 2.5, b.bottom + 1), const Radius.circular(8)), Paint()..color = color);
      }
    }
    p.dispose();
  }

  @override
  bool shouldRepaint(_Marker old) => old.text != text || old.mark != mark || old.on != on || old.color != color || old.scaler != scaler;
}

class _Ghost extends CustomPainter {
  const _Ghost(this.text, this.ghost, this.style, this.scaler, this.color);
  final String text, ghost;
  final TextStyle style;
  final TextScaler scaler;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    final p = TextPainter(text: TextSpan(text: text, style: style), textDirection: TextDirection.ltr, textScaler: scaler)..layout();
    final room = size.width - p.width - 4;
    // On one line only, and never a word or two cut to nothing.
    if (p.width < size.width - _caret && room > 48 && !text.contains('\n')) {
      final g = TextPainter(text: TextSpan(text: ghost, style: style.copyWith(color: color.withValues(alpha: 0.72))), textDirection: TextDirection.ltr, textScaler: scaler, maxLines: 1, ellipsis: '…')..layout(maxWidth: room);
      g.paint(canvas, Offset(p.width + 4, 0));
      g.dispose();
    }
    p.dispose();
  }

  @override
  bool shouldRepaint(_Ghost old) => old.text != text || old.ghost != ghost || old.color != color || old.scaler != scaler;
}

class _Still extends Listenable {
  const _Still();
  @override
  void addListener(VoidCallback listener) {}
  @override
  void removeListener(VoidCallback listener) {}
}


/// What folds away in the composer's box while there are words (the
/// camera, as WhatsApp's): its width closes and it fades, so what is
/// beside it slides over and the box gets the room. Folded, it can be
/// neither pressed nor heard. With less motion (the phone's setting), at
/// once.
class ComposerFold extends StatelessWidget {
  const ComposerFold({super.key, required this.shown, required this.child});

  final bool shown;
  final Widget child;

  /// How long the fold takes.
  static const duration = Duration(milliseconds: 180);

  @override
  Widget build(BuildContext context) {
    final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    return TweenAnimationBuilder<double>(
      tween: Tween(end: shown ? 1 : 0),
      duration: still ? Duration.zero : duration,
      curve: Curves.easeOutCubic,
      child: child,
      // Folded all the way: gone, not just hidden.
      builder: (context, v, child) => !shown && v == 0 ? const SizedBox.shrink() : IgnorePointer(
        ignoring: !shown,
        child: ExcludeSemantics(
          excluding: !shown,
          // No clip: the button's 48 px touch area (TapArea) reaches past
          // its 40 px; the fade hides what spills while it folds.
          child: Align(
            alignment: Alignment.centerLeft,
            widthFactor: v,
            child: Opacity(opacity: v, child: child),
          ),
        ),
      ),
    );
  }
}
