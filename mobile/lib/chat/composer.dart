// The box to write in, as the web's (web/src/pages/ChatComposer.tsx
// ComposerView, AttachMenu.tsx, PendingFile.tsx, VoiceNote.tsx): the tools,
// the round box with the clip (its sheet: Photo, Camera, Document, then
// what the chat adds: `attachMore`) and the camera, and
// the microphone, which becomes Send once there are words or a file. A file
// chosen waits above the box for its caption; a voice note records while
// the microphone is held (released, it goes; slid left, it is thrown away)
// or, tapped, until Done or Cancel.

import 'dart:async';
import 'dart:io';
import 'dart:ui' as ui;

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart' show InputDecoration, Material, MaterialType, TextField;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart' show ImagePicker, ImageSource;
import 'package:path_provider/path_provider.dart';
import 'package:record/record.dart';

import '../api/api.g.dart' show MadeTool;
import '../app/lock.dart' show stepOut;
import '../kit/grid_sheet.dart';
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/modal.dart' show showComingSoon;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart';
import 'file_card.dart' show FileTypeTile, documentTypeGroups, documentTypeOf, fileFamily, fileLine;
import 'link_preview.dart' show ComposerLinkCard, ComposerPreview;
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
  });

  final TextEditingController text;

  /// A link typed: its card above the box (chat-previews-and-editing.md
  /// §2.1); none without it.
  final ComposerPreview? linkPreview;

  /// A message of ours being edited: its words are in the box, the strip
  /// "Editing message" above it, and Send is a tick that saves.
  final EditDraft? editing;
  final void Function(EditDraft d, String text)? onSaveEdit;
  final VoidCallback? onCancelEdit;

  /// The message being answered, in a line (ChatComposer's replyLine).
  final String? replying;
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
  final List<TkGridItem> Function()? attachMore;

  @override
  State<Composer> createState() => ComposerState();
}

class ComposerState extends State<Composer> {
  PickedFile? _file;
  String? _error;

  /// The box's focus: [focusBox] puts the caret in it (Saved's "@").
  final _box = FocusNode(debugLabel: 'The message box');

  /// Attach's sheet is open.
  bool _attaching = false;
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
  }

  @override
  void dispose() {
    widget.text.removeListener(_typed);
    _box.dispose();
    _tick?.cancel();
    if (widget.recorder == null) _recorder.dispose();
    super.dispose();
  }

  @override
  void didUpdateWidget(Composer oldWidget) {
    super.didUpdateWidget(oldWidget);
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

  /// The tool put away; a sentence said to one of the business's own is
  /// kept, as the message, when there is none.
  void _letGo() {
    final tools = widget.tools!;
    final said = tools.held?.made == null ? '' : tools.find.text.trim();
    tools.letGo();
    if (said.isNotEmpty && widget.text.text.isEmpty) widget.text.text = said;
  }

  /// The message as it was: the caret moving is no change to it.
  String _was = '';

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
      _error = problem;
      _file = problem == null ? f : null;
    });
    if (problem == null) _forMessages();
  }

  /// Attach (the founder, 11 December 2026: "implement WhatsApp style for
  /// the attach on chat"): a sheet from the bottom over the dimmed chat,
  /// its round buttons four to a row, each in its colour: Photo, Camera,
  /// Document (where the chat takes documents) and the chat's own
  /// ([Composer.attachMore]). The keyboard goes first, as WhatsApp's attach
  /// does, and does not come back after; a button tapped closes the sheet,
  /// then does what it does.
  Future<void> _openAttach() async {
    if (_attaching) return;
    FocusManager.instance.primaryFocus?.unfocus();
    setState(() => _attaching = true);
    try {
      await showTkGridSheet(
        context,
        label: 'Attach',
        items: [
          TkGridItem(label: 'Photo', icon: 'b-image', colour: TkGridColour.photo, onTap: () => unawaited(_attach('photo'))),
          TkGridItem(label: 'Camera', icon: 'b-camera', colour: TkGridColour.camera, onTap: () => unawaited(_attach('camera'))),
          if (widget.rules.documents) TkGridItem(label: 'Document', icon: 'b-file', colour: TkGridColour.document, onTap: () => unawaited(_attach('document'))),
          ...?widget.attachMore?.call(),
        ],
      );
    } finally {
      if (mounted) setState(() => _attaching = false);
    }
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
        setState(() => _error = 'That could not be opened. Try again.');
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
        _error = 'Taskiem may not use your microphone: allow it in your phone’s settings.';
      });
      return;
    }
    setState(() => _secs = 0);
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
    if (_holding && _pressX - e.position.dx > _slideCancel) _stop(keep: false);
  }

  void _release(PointerUpEvent e) {
    if (!_holding) return;
    final at = _pressedAt;
    if (at != null && DateTime.now().difference(at) < _hold) {
      // A tap: it records until Done or Cancel.
      setState(() => _holding = false);
    } else {
      _stop(keep: true, send: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final dark = TkTheme.of(context).mode == TkMode.dark;
    final file = _file;
    final tool = widget.tools?.held;
    // A tool's list is found in as one types: there is nothing to send.
    final words = tool == null ? widget.text.text.trim().isNotEmpty : tool.made != null && widget.tools!.find.text.trim().isNotEmpty;
    final recording = _secs != null || _holding;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_error != null) Container(color: t.panel, padding: const EdgeInsets.symmetric(horizontal: 12), child: TkErrorBox(_error!)),
        if (widget.editing != null && !recording) EditingStrip(was: widget.editing!.text, onCancel: widget.onCancelEdit)
        else if (widget.replying != null && !recording) _Replying(line: widget.replying!, onCancel: widget.onCancelReply),
        if (file == null && !recording && tool == null && widget.linkPreview != null) ComposerLinkCard(preview: widget.linkPreview!),
        if (file != null && !recording) _Pending(file: file, onRemove: () => setState(() => _file = null)),
        Container(
          // On the chat's wallpaper, as WhatsApp's (`.chat-pane .composer` on a
          // phone): no strip of its own.
          // `.chat-pane .composer { padding: 8px 10px 12px; gap: 8px }`
          padding: EdgeInsets.fromLTRB(10, 8, 10, 12 + widget.bottom),
          child: recording ? _recordingBar(t) : _row(t, dark, file, words),
        ),
      ],
    );
  }

  Widget _row(TkTokens t, bool dark, PickedFile? file, bool words) {
    Widget small(String icon, String label, VoidCallback onTap, {bool? expanded}) => TapArea(
      child: Semantics(
        button: true,
        expanded: expanded,
        label: label,
        child: TkPress(
          onTap: onTap,
          child: SizedBox(
            width: 40,
            height: 40,
            child: Center(child: TkIcon(icon, size: 18, color: t.muted)),
          ),
        ),
      ),
    );
    final tool = widget.tools?.held;
    final finds = tool?.tool != null;
    final editing = widget.editing;
    final sendable = words || file != null || editing != null;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        ListenableBuilder(
          listenable: widget.tools ?? const _Still(),
          builder: (context, _) {
            // `.composer-tools.open { background: var(--brand); color: var(--brand-dark) }`
            final open = widget.tools?.lit ?? false;
            final still = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
            final time = still ? Duration.zero : const Duration(milliseconds: 260);
            return TapArea(
              child: Semantics(
                button: true,
                expanded: widget.tools == null ? null : open,
                label: widget.tools == null ? 'Chat tools' : (open ? 'Close tools' : 'Open tools'),
                child: TkPress(
                  // Without chat tools, the tools are not here yet.
                  onTap: widget.tools?.toggle ?? widget.onTools ?? () => showComingSoon(context),
                  child: AnimatedContainer(
                    duration: time,
                    curve: Tk.easeOut,
                    width: 46,
                    height: 46,
                    decoration: BoxDecoration(color: open ? t.brand : t.panel, shape: BoxShape.circle, boxShadow: _lift),
                    alignment: Alignment.center,
                    // Its four squares turn a quarter as the tools come.
                    child: AnimatedRotation(
                      turns: open ? 0.25 : 0,
                      duration: time,
                      curve: Tk.ease,
                      child: TkIcon('grid', size: 22, stroke: 2, color: open ? t.brandDark : (dark ? t.text : t.brand)),
                    ),
                  ),
                ),
              ),
            );
          },
        ),
        const SizedBox(width: 8),
        Expanded(
          child: Container(
            constraints: const BoxConstraints(minHeight: 46),
            padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 2),
            decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(24), boxShadow: _lift),
            child: Row(
              children: [
                Expanded(
                  child: HeldBox(tools: widget.tools, onLetGo: _letGo, child: TapField(child: Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 10),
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
                          child: TextField(
                          controller: tool == null ? widget.text : widget.tools!.find,
                          focusNode: _box,
                          minLines: 1,
                          maxLines: finds ? 1 : 6,
                          maxLength: 4000,
                          buildCounter: (_, {required currentLength, required isFocused, maxLength}) => null,
                          textCapitalization: finds ? TextCapitalization.none : TextCapitalization.sentences,
                          keyboardType: finds ? TextInputType.text : TextInputType.multiline,
                          textInputAction: finds ? TextInputAction.search : TextInputAction.newline,
                          cursorColor: t.text,
                          showCursor: !TkField.debugHideCaret,
                          style: tkText(size: 15.5, lineHeight: 1.4, color: t.text),
                          decoration: InputDecoration.collapsed(
                            hintText: file != null ? 'Add a caption' : (tool == null ? widget.hint : (finds ? 'Type to find' : 'Say it in your own words')),
                            hintMaxLines: tool == null ? null : 1,
                            hintStyle: tkText(size: 15.5, lineHeight: 1.4, color: t.muted),
                          ),
                        )),
                      ),
                    ),
                  ))),
                ),
                // Both away while a tool is in the box.
                ComposerFold(shown: tool == null, child: small('attach', 'Attach', () => unawaited(_openAttach()), expanded: _attaching)),
                // As WhatsApp's: the camera folds away while there are words,
                // Attach sliding into its place and the box taking the room;
                // it comes back when the box is empty. Gone while a file waits.
                if (file == null)
                  ComposerFold(shown: !words && tool == null, child: small('camera', 'Take a photo', () => _attach('camera'))),
              ],
            ),
          ),
        ),
        const SizedBox(width: 8),
        if (editing != null)
          TapArea(child: Semantics(
            button: true,
            label: 'Save the edit',
            child: TkPress(onTap: widget.busy || (!words && !editing.caption) ? null : _send, child: _round(t, dark, 'check')),
          ))
        else if (sendable)
          TapArea(child: Semantics(
            button: true,
            label: 'Send',
            child: TkPress(onTap: widget.busy ? null : _send, child: _round(t, dark, 'arrow-up')),
          ))
        else
          // MicButton: hold to record, release to send; tap to record and
          // send when done.
          TapArea(child: Semantics(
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
              child: _round(t, dark, 'mic'),
            ),
          )),
      ],
    );
  }

  Widget _round(TkTokens t, bool dark, String icon) => Container(
    width: 46,
    height: 46,
    decoration: BoxDecoration(color: dark ? t.brandDark : t.brand, shape: BoxShape.circle),
    alignment: Alignment.center,
    child: TkIcon(icon, size: 22, stroke: 2.4, color: dark ? t.brandDarkText : t.brandDark),
  );

  /// RecordingBar: the time, and Cancel and Done; while held, how to send
  /// or cancel it.
  Widget _recordingBar(TkTokens t) {
    final s = _secs ?? 0;
    final time = '${s ~/ 60}:${(s % 60).toString().padLeft(2, '0')}';
    return Row(
      crossAxisAlignment: CrossAxisAlignment.end,
      children: [
        Expanded(
          child: Semantics(
            liveRegion: true,
            child: Container(
              constraints: const BoxConstraints(minHeight: 40),
              padding: const EdgeInsets.symmetric(horizontal: 14),
              decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(24)),
              child: Row(
                children: [
                  // The red dot breathing with each second.
                  AnimatedOpacity(
                    opacity: s.isEven ? 1 : 0.35,
                    duration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 600),
                    curve: Curves.easeInOut,
                    child: AnimatedScale(
                      scale: s.isEven ? 1 : 0.8,
                      duration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 600),
                      curve: Curves.easeInOut,
                      child: Container(
                        width: 10,
                        height: 10,
                        decoration: BoxDecoration(color: t.danger, shape: BoxShape.circle),
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Flexible(
                    child: Text.rich(
                      TextSpan(
                        children: [
                          TextSpan(text: 'Recording $time'),
                          if (_holding)
                            TextSpan(
                              text: ' · release to send, slide left to cancel',
                              style: tkText(size: 13, color: t.muted),
                            ),
                        ],
                      ),
                      maxLines: 2,
                      style: tkText(size: 14, color: t.text).copyWith(fontFeatures: const [ui.FontFeature.tabularFigures()]),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
        if (!_holding) ...[
          const SizedBox(width: 8),
          _PlainSmall(label: 'Cancel', semantics: 'Cancel the voice note', onTap: () => _stop(keep: false)),
          const SizedBox(width: 8),
          Semantics(
            button: true,
            label: 'Done',
            onTap: () => _stop(keep: true),
            excludeSemantics: true,
            child: TkPress(
              onTap: () => _stop(keep: true),
              child: Container(
                width: 46,
                height: 46,
                decoration: BoxDecoration(
                  color: t.primary,
                  border: Border.all(color: t.primary),
                  borderRadius: BorderRadius.circular(8),
                  boxShadow: const [BoxShadow(color: Color(0x1F0E0F0C), offset: Offset(0, 1), blurRadius: 2)],
                ),
                alignment: Alignment.center,
                child: Text('Done', style: tkText(size: 13.5, weight: 500, lineHeight: 1.2, color: t.primaryText)),
              ),
            ),
          ),
        ],
      ],
    );
  }
}

/// The web's plain `button.small`: 0.85 em, a line round it, 40 px tall.
class _PlainSmall extends StatelessWidget {
  const _PlainSmall({required this.label, required this.onTap, this.semantics});
  final String label;
  final String? semantics;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Semantics(
      button: true,
      label: semantics ?? label,
      onTap: onTap,
      excludeSemantics: true,
      child: TkPress(
        onTap: onTap,
        child: Container(
          constraints: const BoxConstraints(minHeight: 40),
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: t.panel,
            border: Border.all(color: t.borderStrong),
            borderRadius: BorderRadius.circular(8),
          ),
          child: Text(label, style: tkText(size: 11.9, weight: 500, lineHeight: 1.2, color: t.text)),
        ),
      ),
    );
  }
}

/// PendingFile.tsx: a file waiting for its caption: the photo itself, or
/// the name and size, and Remove.
class _Pending extends StatelessWidget {
  const _Pending({required this.file, required this.onRemove});
  final PickedFile file;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final words =
        '${file.voice
            ? 'Voice note'
            : file.photo
            ? 'Photo: ${file.name}'
            : file.name} · ${file.voice || file.photo ? fileSize(file.bytes.length) : fileLine(file.attachment)}';
    return Container(
      decoration: BoxDecoration(
        color: t.panel,
        border: Border(top: BorderSide(color: t.border)),
      ),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (file.photo) ...[
            // `.pending-photo { max-height: 200px; flex-basis: 100%;
            // object-fit: contain; background: var(--panel-2) }`
            Semantics(
              image: true,
              label: 'Preview of ${file.name}',
              child: _PendingPhoto(file: file),
            ),
            const SizedBox(height: 8),
          ],
          Row(
            children: [
              if (file.voice) ...[
                Container(
                  width: 36,
                  height: 36,
                  decoration: BoxDecoration(color: t.tint, borderRadius: BorderRadius.circular(8)),
                  alignment: Alignment.center,
                  child: TkIcon('mic', size: 20, color: t.tintText),
                ),
                const SizedBox(width: 10),
              ] else if (!file.photo) ...[
                // The card the chat will show: the type's icon and line.
                FileTypeTile(fileFamily(type: file.type, name: file.name)),
                const SizedBox(width: 10),
              ],
              Expanded(
                child: Text(words, style: tkText(size: 13, color: t.muted)),
              ),
              const SizedBox(width: 10),
              _PlainSmall(label: 'Remove', semantics: 'Remove the file', onTap: onRemove),
            ],
          ),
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
          borderRadius: BorderRadius.circular(8),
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

/// `.composer-editing`: "Editing message" with the old words, and ✕.
class EditingStrip extends StatelessWidget {
  const EditingStrip({super.key, required this.was, this.onCancel});
  final String was;
  final VoidCallback? onCancel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return Padding(
      padding: const EdgeInsets.fromLTRB(10, 6, 10, 0),
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 8, 6, 8),
        decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(16)),
        child: Row(
          children: [
            TkIcon('pencil', size: 18, color: t.muted),
            const SizedBox(width: 8),
            Expanded(
              child: Container(
                padding: const EdgeInsets.only(left: 9),
                decoration: BoxDecoration(border: Border(left: BorderSide(color: look.lime, width: 3))),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text('Editing message', style: tkText(size: 13, weight: 600, color: t.text)),
                    if (was.isNotEmpty) Text(was, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
                  ],
                ),
              ),
            ),
            const SizedBox(width: 8),
            TapArea(
              child: Semantics(
                button: true,
                label: 'Cancel the edit',
                onTap: onCancel,
                excludeSemantics: true,
                child: TkPress(
                  onTap: onCancel,
                  child: Container(
                    width: 32,
                    height: 32,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(color: look.soft, shape: BoxShape.circle),
                    child: TkIcon('b-x', size: 16, stroke: 2.2, color: t.text),
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

/// `.composer-reply`: "Replying to …" with its line, and Cancel.
class _Replying extends StatelessWidget {
  const _Replying({required this.line, this.onCancel});
  final String line;
  final VoidCallback? onCancel;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    // On a card: a lime bar, what is answered, and a round ×.
    return Padding(
      padding: const EdgeInsets.fromLTRB(10, 6, 10, 0),
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 8, 6, 8),
        decoration: BoxDecoration(color: t.panel, borderRadius: BorderRadius.circular(16)),
        child: Row(
        children: [
          Expanded(
            child: Container(
              padding: const EdgeInsets.only(left: 9),
              decoration: BoxDecoration(border: Border(left: BorderSide(color: look.lime, width: 3))),
              child: Text('Replying to $line', maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 13, lineHeight: 1.35, color: t.muted)),
            ),
          ),
          const SizedBox(width: 8),
          TapArea(
            child: Semantics(
              button: true,
              label: 'Cancel the reply',
              onTap: onCancel,
              excludeSemantics: true,
              child: TkPress(
                onTap: onCancel,
                child: Container(
                  width: 32,
                  height: 32,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(color: look.soft, shape: BoxShape.circle),
                  child: TkIcon('b-x', size: 16, stroke: 2.2, color: t.text),
                ),
              ),
            ),
          ),
        ],
      ),
      ),
    );
  }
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
