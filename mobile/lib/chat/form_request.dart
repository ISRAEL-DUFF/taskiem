// A form step for you, answered in the app (docs/spec/device-fields.md §4,
// D1). Its location is read only when the person taps Use my location,
// after the question's why, once; its photo is taken with the camera,
// never chosen from the gallery. A refusal is an answer (Can't). Made with
// no connection, the answer is kept on the phone and sent when it is back,
// marked as made offline (online: false), so a rider in a dead spot is not
// stuck. A code is scanned with the camera (or typed where the question
// allows), and a signature drawn on the screen with a finger, sent as a PNG
// beside the photo (D2): a rider hands the phone to the customer to sign.
//
// The phone's location is behind [formPlaceFinder], its camera behind
// [takeFormPhoto] and [codeScanner], so a test gives its own.

import 'dart:async';
import 'dart:convert';
import 'dart:math' as math;

import 'package:flutter/material.dart' show showDatePicker;
import 'package:flutter/widgets.dart';
import 'package:image_picker/image_picker.dart' show ImagePicker, ImageSource;

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError, Offline;
import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../app/store.dart' show LocalStore;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart' show TkFormGroup, TkSkeleton, tkInitials;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_pages.dart' show TkMadePicture, TkPhoneAsks, TkYesNo, tkShot;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkPickBox;
import '../kit/slip.dart' show TkSlipBoxes;
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'code_scanner.dart';
import 'groups.dart' show pickOneOf;
import 'due_when.dart' show pickClock;
import 'made_tools.dart' show SchemaField, schemaFields;
import 'people_place.dart' show DevicePlaceFinder, PlaceFinder, PlaceProblem, PlaceRefused, placeProblemWords;
import 'saved_one.dart' show SavedDateBox;
import 'signature_pad.dart';
import 'today_tab.dart' show shortWhen;
import 'words.dart' show dayKey;

/// Takes a photo with the camera for a form step (a test stands in).
typedef FormPhotoTake = Future<({List<int> bytes, String name})?> Function();

/// The camera, not the gallery (§3): a photo taken now, cleaned on the
/// server to at most 2,000 px.
FormPhotoTake takeFormPhoto = () async {
  final x = await stepOut(() => ImagePicker().pickImage(source: ImageSource.camera, imageQuality: 85, maxWidth: 2000));
  if (x == null) return null;
  return (bytes: await x.readAsBytes(), name: 'photo.jpg');
};

/// Where the phone is, for a form step's location (a test gives its own).
PlaceFinder formPlaceFinder = const DevicePlaceFinder();

/// The device kinds a form step's field may be.
const _deviceKinds = {'location', 'photo', 'scan', 'signature'};

/// The key the answers made offline are kept under, oldest first.
const keptFormAnswersKey = 'form-answers-out';

String _label(String name, Map<String, dynamic> p) {
  final f = p['x-form'];
  final l = f is Map ? f['label'] : null;
  if (l is String && l.isNotEmpty) return l;
  if (p['title'] is String && (p['title'] as String).isNotEmpty) return p['title'] as String;
  final s = name.replaceAll('_', ' ');
  return s.isEmpty ? s : s[0].toUpperCase() + s.substring(1);
}

String _now(DateTime t) => '${t.toUtc().toIso8601String().split('.').first}Z';

/// The key the words of answers the server refused are kept under, until
/// the person is told ([tellRefusedFormAnswers]).
const refusedFormAnswersKey = 'form-answers-refused';

/// What a store is sending now: Today and a form's own page both ask, and
/// one answer must not go twice.
final _going = Expando<Future<int>>();

/// Whether the server will never take the answer (the question closed, the
/// answers refused), rather than cannot now (busy, down, signed out).
bool _refusedForGood(ApiError e) => const {400, 403, 404, 409, 410, 413, 415, 422}.contains(e.status);

/// Sends the answers made offline, oldest first, now that there is a
/// connection; stops at the first that cannot go yet, which stays with those
/// after it. An answer the server will never take is dropped, and why is
/// kept for the person. Answers how many went.
Future<int> sendKeptFormAnswers(Auth auth) {
  final store = auth.local;
  if (store == null) return Future.value(0);
  return _going[store] ??= _sendKept(auth, store).whenComplete(() => _going[store] = null);
}

Future<int> _sendKept(Auth auth, LocalStore store) async {
  List<Object?> kept() => switch (store.read(keptFormAnswersKey)) {
    final List<Object?> l => l,
    _ => const [],
  };
  var sent = 0;
  // Another business or person signed in meanwhile: theirs are not these.
  while (identical(auth.local, store)) {
    final k = kept().firstOrNull;
    if (k == null && kept().isEmpty) break;
    String? photoKey, signKey;
    if (k is Map) {
      final id = k['id'] as String? ?? '';
      photoKey = k['photo'] as String?;
      signKey = k['signature'] as String?;
      try {
        final files = <_Part>[];
        if (photoKey != null) {
          final photo = await store.media(photoKey);
          if (photo != null && k['field'] is String) files.add(_photoPart(k['field'] as String, photo));
        }
        if (signKey != null) {
          final png = await store.media(signKey);
          if (png != null && k['signature_field'] is String) files.add(_signaturePart(k['signature_field'] as String, png));
        }
        await _sendAnswer(auth, id, (k['answers'] as Map).cast<String, dynamic>(), (k['device'] as Map).cast<String, dynamic>(), files);
        sent++;
      } on Offline {
        break;
      } on ApiError catch (e) {
        if (!_refusedForGood(e) || !identical(auth.local, store)) break;
        final title = k['title'] as String? ?? '';
        final was = store.read(refusedFormAnswersKey);
        store.write(refusedFormAnswersKey, [if (was is List) ...was, 'Your answer${title.isEmpty ? '' : ' to “$title”'} was not taken: ${e.message}']);
      }
    }
    // Read again: another may have been kept while this one went.
    final left = kept().skip(1).toList();
    store.write(keptFormAnswersKey, left.isEmpty ? null : left);
    for (final key in [photoKey, signKey]) {
      if (key != null && !left.any((x) => x is Map && (x['photo'] == key || x['signature'] == key))) store.dropMedia(key);
    }
  }
  return sent;
}

/// Says, once, which kept answers were refused and why.
void tellRefusedFormAnswers(BuildContext context, Auth auth) {
  final store = auth.local;
  final words = store?.read(refusedFormAnswersKey);
  if (store == null || words is! List || words.isEmpty) return;
  store.write(refusedFormAnswersKey, null);
  showTkToast(context, words.join('\n'), error: true);
}

/// A file sent with an answer, as a part named by its question.
typedef _Part = ({String field, List<int> bytes, String filename, String type});

_Part _photoPart(String field, List<int> bytes) => (field: field, bytes: bytes, filename: 'photo.jpg', type: 'image/jpeg');
_Part _signaturePart(String field, List<int> bytes) => (field: field, bytes: bytes, filename: 'signature.png', type: 'image/png');

Future<void> _sendAnswer(Auth auth, String id, Map<String, dynamic> answers, Map<String, dynamic> device, List<_Part> files) async {
  if (files.isNotEmpty) {
    await auth.transport.uploadFiles('/v1/form-requests/${Uri.encodeComponent(id)}/answers', files: files, fields: {'answers': jsonEncode(answers), 'device': jsonEncode(device)});
    return;
  }
  await auth.api.answerFormRequest(id: id, body: AnswerFormRequestRequest(answers: answers, device: FormDevice.fromJson(device)));
}

/// One form step for the person: its questions, the device ones at a tap.
class FormRequestScreen extends StatefulWidget {
  const FormRequestScreen({super.key, required this.auth, required this.id, this.now, this.backLabel = 'Back to Today'});
  final Auth auth;
  final String id;
  final DateTime Function()? now;
  final String backLabel;

  @override
  State<FormRequestScreen> createState() => _FormRequestScreenState();
}

class _FormRequestScreenState extends State<FormRequestScreen> {
  FormRequest? _req;
  String? _loadError;
  final _device = <String, Map<String, dynamic>>{};
  final _typed = <String, TextEditingController>{};

  /// What was picked, not typed: a choice, yes or no, or several choices
  /// (a List), by their question.
  final _picked = <String, Object?>{};
  ({List<int> bytes, String name})? _photo;
  String? _photoField;

  /// When the photo was taken and the name signed, by their question.
  final _madeAt = <String, String>{};

  /// What was signed on the pad, and its question.
  Signed? _signed;
  String? _signedField;
  String? _reading;

  /// Why a place could not be read, by its question.
  final _placeProblem = <String, PlaceProblem>{};
  bool _busy = false;
  String? _error;
  final _missing = <String>{};

  /// sent or kept, once answered.
  String? _done;

  DateTime _clock() => (widget.now ?? DateTime.now)();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in _typed.values) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _loadError = null);
    // Anything kept from before goes first, now that we may be online.
    try {
      await sendKeptFormAnswers(widget.auth);
    } on Object {
      // Tried again next time.
    }
    if (mounted) tellRefusedFormAnswers(context, widget.auth);
    try {
      final r = await widget.auth.api.getFormRequest(id: widget.id);
      if (!mounted) return;
      setState(() {
        _req = r;
        for (final f in _fields(r)) {
          final v = r.prefill?[f.name];
          switch (f.kind) {
            case 'choices':
              _picked[f.name] = [if (v is List) ...v.where(f.choices.contains)];
            case 'choice':
              _picked[f.name] = f.choices.contains(v) ? v : null;
            case 'yes_no':
              _picked[f.name] = v is bool ? v : null;
            default:
              _typed[f.name] = TextEditingController(text: v == null ? '' : '$v');
          }
        }
      });
    } on Object catch (e) {
      if (mounted) setState(() => _loadError = errorWords(e));
    }
  }

  Map<String, Map<String, dynamic>> _props(FormRequest r) {
    final p = r.schema['properties'];
    if (p is! Map) return const {};
    return {
      for (final e in p.entries)
        if (e.value is Map) e.key as String: (e.value as Map).cast<String, dynamic>(),
    };
  }

  /// The questions the person answers themselves, in the order asked.
  List<SchemaField> _fields(FormRequest r) => [
    for (final f in schemaFields(r.schema))
      if (!_deviceKinds.contains(f.prop['type'])) f,
  ];

  /// A box to agree to something: sent only when it is on.
  static bool _agrees(SchemaField f) => f.kind == 'yes_no' && (f.prop['x-form'] as Map?)?['widget'] == 'consent';

  void _pick(SchemaField f, Object? v) => setState(() {
    _picked[f.name] = v;
    _missing.remove(f.name);
    if (_missing.isEmpty) _error = null;
  });

  Set<String> _required(FormRequest r) => {for (final x in (r.schema['required'] as List? ?? const [])) '$x'};

  /// The location, read now, at the tap: the phone's own question first.
  Future<void> _readPlace(String field) async {
    setState(() {
      _reading = field;
      _placeProblem.remove(field);
    });
    try {
      final at = await formPlaceFinder.here();
      if (!mounted) return;
      setState(() {
        _device[field] = {'lat': at.lat, 'lng': at.lng, 'accuracy_m': ?at.accuracy?.round(), 'at': _now(_clock()), 'fix': 'gps'};
        _missing.remove(field);
        if (_missing.isEmpty) _error = null;
      });
    } on PlaceRefused catch (e) {
      if (!mounted) return;
      setState(() {
        _placeProblem[field] = e.problem;
        _device[field] = e.problem == PlaceProblem.refused || e.problem == PlaceProblem.refusedForever
            ? {'state': 'refused', 'reason': 'the phone was not allowed to read where I am'}
            : {'state': 'unavailable', 'reason': 'the phone could not read where I am'};
        _missing.remove(field);
        if (_missing.isEmpty) _error = null;
      });
    } finally {
      if (mounted) setState(() => _reading = null);
    }
  }

  Future<void> _takePhoto(String field) async {
    final p = await takeFormPhoto();
    if (p == null || !mounted) return;
    setState(() {
      _photo = p;
      _photoField = field;
      _madeAt[field] = shortWhen(_clock().toIso8601String(), _clock());
      _device.remove(field);
      _missing.remove(field);
      if (_missing.isEmpty) _error = null;
    });
  }

  /// The code, read by the camera at the tap (or typed where the question
  /// allows), after the question's why.
  Future<void> _scan(String field, Map<String, dynamic> p) async {
    final formats = (p['formats'] as List?)?.whereType<String>().toList();
    final got = await codeScanner.scanOne(
      context,
      title: _label(field, p),
      why: p['why'] as String?,
      formats: formats,
      allowTyped: p['allow_typed'] != false,
      backLabel: 'Back to ${_req?.title ?? 'the question'}',
    );
    if (got == null || !mounted) return;
    setState(() {
      _device[field] = got.toJson();
      _missing.remove(field);
      if (_missing.isEmpty) _error = null;
    });
  }

  /// The pad: the person (or the customer, handed the phone) signs.
  Future<void> _sign(String field, Map<String, dynamic> p) async {
    final got = await signOnScreen(context, title: _label(field, p), why: p['why'] as String?, askName: p['ask_name'] == true, backLabel: 'Back to ${_req?.title ?? 'the question'}');
    if (got == null || !mounted) return;
    setState(() {
      _signed = got;
      _signedField = field;
      _madeAt[field] = shortWhen(_clock().toIso8601String(), _clock());
      _device.remove(field);
      _missing.remove(field);
      if (_missing.isEmpty) _error = null;
    });
  }

  void _cannot(String field) => setState(() {
    _placeProblem.remove(field);
    _device[field] = {'state': 'refused', 'reason': 'I cannot answer this here'};
    if (_photoField == field) {
      _photo = null;
      _photoField = null;
    }
    if (_signedField == field) {
      _signed = null;
      _signedField = null;
    }
    _missing.remove(field);
    if (_missing.isEmpty) _error = null;
  });

  Future<void> _send() async {
    final r = _req;
    if (r == null) return;
    final props = _props(r);
    final need = _required(r);
    final answers = <String, dynamic>{};
    _missing.clear();
    for (final e in props.entries) {
      final kind = e.value['type'];
      if (_deviceKinds.contains(kind)) {
        final signed = kind == 'signature' && _signedField == e.key && _signed != null;
        if (signed) {
          // The drawing goes as a part; the signer's name beside it.
          if (_signed!.name != null) answers[e.key] = {'signed_by': _signed!.name};
        } else if (_device.containsKey(e.key)) {
          answers[e.key] = _device[e.key];
        } else if (!(kind == 'photo' && _photoField == e.key) && need.contains(e.key)) {
          _missing.add(e.key);
        }
        continue;
      }
      if (_picked.containsKey(e.key)) {
        final v = _picked[e.key];
        final f = _fields(r).firstWhere((f) => f.name == e.key);
        if (v == null || (v is List && v.isEmpty) || (_agrees(f) && v != true)) {
          if (need.contains(e.key)) _missing.add(e.key);
        } else {
          answers[e.key] = v;
        }
        continue;
      }
      final text = _typed[e.key]?.text.trim() ?? '';
      if (text.isEmpty) {
        if (need.contains(e.key)) _missing.add(e.key);
        continue;
      }
      answers[e.key] = switch (kind) {
        'integer' => int.tryParse(text.replaceAll(',', '')) ?? text,
        'number' => num.tryParse(text.replaceAll(',', '')) ?? text,
        _ => text,
      };
    }
    if (_missing.isNotEmpty) {
      final cant = _missing.any((m) => _deviceKinds.contains(props[m]!['type']));
      setState(() => _error = 'Answer ${_missing.map((m) => _label(m, props[m]!)).join(' and ')}${cant ? ', or tap Can’t' : ''}.');
      return;
    }
    final device = {'app': 'app', 'version': widget.auth.version, 'online': true, 'at': _now(_clock())};
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await _sendAnswer(widget.auth, r.id, answers, device, _files());
      if (mounted) setState(() => _done = 'sent');
    } on Offline {
      // No connection: kept, and sent when it is back, as made offline.
      final store = widget.auth.local;
      if (store == null) {
        if (mounted) setState(() => _error = 'You’re offline. Try again when you’re back online.');
      } else {
        String? photoKey;
        if (_photo != null) {
          photoKey = 'form-photo:${r.id}';
          await store.keepMedia(photoKey, _photo!.bytes);
        }
        String? signKey;
        if (_signed != null) {
          signKey = 'form-signature:${r.id}';
          await store.keepMedia(signKey, _signed!.png);
        }
        final kept = store.read(keptFormAnswersKey);
        store.write(keptFormAnswersKey, [
          if (kept is List) ...kept,
          {
            'id': r.id,
            'title': r.title,
            'answers': answers,
            'device': {...device, 'online': false},
            'field': _photoField,
            'photo': photoKey,
            'signature_field': _signedField,
            'signature': signKey,
          },
        ]);
        if (mounted) setState(() => _done = 'kept');
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The files this answer sends: the photo and the signature.
  List<_Part> _files() => [
    if (_photoField != null && _photo != null) _photoPart(_photoField!, _photo!.bytes),
    if (_signedField != null && _signed != null) _signaturePart(_signedField!, _signed!.png),
  ];

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _screen));

  Widget _screen(BuildContext context) {
    final r = _req;
    if (r == null) {
      return TkPageScreen(
        title: 'To fill in',
        titleSize: 22,
        backLabel: widget.backLabel,
        children: [if (_loadError == null) const TkSkeleton(rows: 3, label: 'Loading the question…') else TkNotLoaded('This could not be opened', why: _loadError!, onTry: _load)],
      );
    }
    final who = r.from ?? 'Your business';
    if (_done != null) {
      final kept = _done == 'kept';
      return TkPageScreen(
        title: r.title,
        titleSize: 22,
        backLabel: widget.backLabel,
        children: [
          Semantics(
            liveRegion: true,
            container: true,
            explicitChildNodes: true,
            child: TkEmpty(
              mark: kept ? 'b-cloud-off' : 'b-check',
              ring: true,
              title: kept ? 'Kept on your phone' : 'Sent',
              line: kept ? 'It goes to $who by itself when you’re back online.' : '$who has what you filled in.',
              action: TkSmallButton(label: 'Done', primary: true, semantics: 'Done, ${widget.backLabel}', onPressed: () => Navigator.of(context).maybePop()),
            ),
          ),
        ],
      );
    }
    final props = _props(r);
    final need = _required(r);
    final now = _clock();
    final asked = _fields(r);
    return TkPageScreen(
      title: r.title,
      titleSize: 22,
      backLabel: widget.backLabel,
      description: r.description is String ? r.description as String : null,
      children: [
        MergeSemantics(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 6),
            child: Row(
              children: [
                ExcludeSemantics(child: TkFace(tkInitials(who), size: 48, name: who)),
                const SizedBox(width: 15),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Text('Asked by $who', style: tkText(size: 17, weight: 600, lineHeight: 1.3, color: TkTheme.tokens(context).text)),
                      Text('Open until ${_until(r.expiresAt, now)}', style: tkText(size: 15, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ),
        for (final e in props.entries)
          if (_deviceKinds.contains(e.value['type'])) Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: _asks(e.key, e.value, need.contains(e.key))),
        if (asked.isNotEmpty) TkFormGroup(children: [for (final f in asked) _question(f)]),
        if (_error != null) TkErrorBox(_error!),
        const SizedBox(height: 4),
        TkCta(label: _busy ? 'Sending…' : 'Send', onTap: _busy ? null : _send),
      ],
    );
  }

  /// A question the person answers themselves: its choices to tick, or a
  /// box to type in.
  Widget _question(SchemaField f) {
    final on = _picked[f.name];
    final error = _missing.contains(f.name) ? 'Answer this' : null;
    if (_agrees(f)) {
      final text = (f.prop['x-form'] as Map)['text'];
      return TkKitField(
        label: '${f.label}${f.required ? '' : ' (optional)'}',
        hint: f.hint,
        error: error,
        field: false,
        child: TkYesNo(text is String && text.isNotEmpty ? text : 'I agree', on: on == true, onChanged: (v) => _pick(f, v)),
      );
    }
    final few = f.choices.length <= 3 && f.choices.every((c) => '$c'.length <= 12);
    final Widget box = switch (f.kind) {
      'yes_no' => TkSlipBoxes<bool>(
        label: f.label,
        choices: const [(true, 'Yes'), (false, 'No')],
        on: (v) => v == on,
        onPick: (v) => _pick(f, v == on && !f.required ? null : v),
      ),
      'choices' => TkSlipBoxes<Object?>(
        label: f.label,
        several: true,
        choices: [for (final c in f.choices) (c, '$c')],
        on: (on as List).contains,
        // In the question's own order, however they were ticked; from what
        // is ticked now, as two quick taps come before the next drawing.
        onPick: (c) {
          final now = _picked[f.name] as List;
          _pick(f, [
            for (final x in f.choices)
              if (x == c ? !now.contains(x) : now.contains(x)) x,
          ]);
        },
      ),
      'choice' when few => TkSlipBoxes<Object?>(
        label: f.label,
        choices: [for (final c in f.choices) (c, '$c')],
        on: (v) => v == on,
        onPick: (v) => _pick(f, v == on && !f.required ? null : v),
      ),
      'choice' => TkPickBox(
        label: f.label,
        shown: on == null ? 'Choose…' : '$on',
        empty: on == null,
        onTap: () async {
          final got = await pickOneOf(
            context,
            open: true,
            title: f.label,
            value: on == null ? null : '$on',
            choices: [if (!f.required) ('', 'None', ''), for (final c in f.choices) ('$c', '$c', '')],
          );
          if (got == null || !mounted) return;
          _pick(f, got.isEmpty ? null : f.choices.firstWhere((c) => '$c' == got, orElse: () => null));
        },
      ),
      _ when _isDate(f) => SavedDateBox(
        label: f.label,
        value: _typed[f.name]!.text,
        onPick: () => unawaited(_pickDate(f)),
        onClear: f.required ? null : () => setState(_typed[f.name]!.clear),
      ),
      _ when f.prop['format'] == 'time' => TkPickBox(
        label: f.label,
        shown: _typed[f.name]!.text.isEmpty ? 'Pick a time' : _typed[f.name]!.text.split(':').take(2).join(':'),
        empty: _typed[f.name]!.text.isEmpty,
        icon: 'b-clock',
        onTap: () async {
          final t = await pickClock(context, _typed[f.name]!.text.split(':').take(2).join(':'));
          // As the form's own page keeps one.
          if (t != null && mounted) _keep(f, '$t:00');
        },
      ),
      _ => TkTextBox(
        controller: _typed[f.name]!,
        hint: f.required ? null : 'None',
        lines: f.kind == 'long' ? 3 : 1,
        signed: f.kind == 'number',
        prefix: f.kind == 'money' ? '₦' : null,
        money: f.kind == 'money',
        phone: f.prop['format'] == 'phone-ng',
      ),
    };
    return TkKitField(
      label: '${f.label}${f.required ? '' : ' (optional)'}',
      hint: f.hint,
      error: error,
      field: !_picked.containsKey(f.name) && !_isDate(f) && f.prop['format'] != 'time',
      child: box,
    );
  }

  static bool _isDate(SchemaField f) => f.kind == 'text' && f.prop['format'] == 'date';

  /// A day off the calendar, within what the question takes.
  Future<void> _pickDate(SchemaField f) async {
    final c = _typed[f.name]!;
    final now = _clock();
    final had = DateTime.tryParse(c.text) ?? DateTime(now.year, now.month, now.day);
    final d = await showDatePicker(context: context, initialDate: had, firstDate: DateTime(math.min(now.year - 120, had.year)), lastDate: DateTime(math.max(now.year + 50, had.year), 12, 31));
    if (d != null && mounted) _keep(f, dayKey(d));
  }

  void _keep(SchemaField f, String v) => setState(() {
    _typed[f.name]!.text = v;
    _missing.remove(f.name);
    if (_missing.isEmpty) _error = null;
  });

  /// "15:00 today", or the day it closes.
  static String _until(DateTime at, DateTime now) {
    final w = shortWhen(at.toIso8601String(), now);
    return RegExp(r'^\d\d:\d\d$').hasMatch(w) ? '$w today' : w;
  }

  /// A question the phone answers: asked only at the tap, after its why.
  Widget _asks(String name, Map<String, dynamic> p, bool required) {
    final kind = p['type'] as String;
    // What it is for, said plainly, never "Why: …" (the review).
    final why = p['why'] is String && (p['why'] as String).isNotEmpty ? '${(p['why'] as String)[0].toUpperCase()}${(p['why'] as String).substring(1)}' : '';
    final v = _device[name];
    final refused = v != null && v['state'] != null;
    final read = v != null && !refused;
    final trouble = _placeProblem[name];
    var answered = '', line = '';
    Widget? picture;
    final String icon, act;
    VoidCallback? go;
    switch (kind) {
      case 'location':
        icon = 'b-pin';
        act = _reading == name ? 'Reading your location…' : (read ? 'Read it again' : (trouble != null ? 'Try again' : 'Use my location'));
        go = _reading == null ? () => _readPlace(name) : null;
        if (read) (answered, line) = ('Read by your phone', v['accuracy_m'] != null ? 'To within ${v['accuracy_m']} m' : '');
      case 'photo':
        icon = 'b-camera';
        final taken = _photoField == name && _photo != null;
        act = taken ? 'Take it again' : 'Take a photo';
        go = () => _takePhoto(name);
        if (taken) {
          (answered, line) = ('Taken with your camera', _madeAt[name] ?? '');
          picture = TkMadePicture(tkShot(_photo!.bytes), says: 'The photo you took');
        }
      case 'scan':
        icon = 'b-qr';
        act = read ? 'Scan it again' : 'Scan the code';
        go = () => _scan(name, p);
        if (read) (answered, line) = ('${v['text']}', v['format'] == null ? 'Typed' : '${formatWords(v['format'] as String?)} · Scanned');
      default:
        icon = 'b-note';
        final signed = _signedField == name && _signed != null;
        act = signed ? 'Sign again' : 'Sign on the screen';
        go = () => _sign(name, p);
        if (signed) {
          (answered, line) = (_signed!.name != null ? 'Signed by ${_signed!.name}' : 'Signed on this phone', _madeAt[name] ?? '');
          picture = TkMadePicture(MemoryImage(_signed!.png), says: 'The signature', paper: true);
        }
    }
    final settings = trouble == PlaceProblem.refusedForever || trouble == PlaceProblem.off;
    return TkPhoneAsks(
      label: '${_label(name, p)}${required ? '' : ' (optional)'}',
      icon: icon,
      act: act,
      why: why,
      answered: answered,
      line: trouble != null ? placeProblemWords(trouble) : line,
      picture: picture,
      cant: refused && trouble == null,
      needed: _missing.contains(name),
      trouble: trouble == null ? '' : 'Your phone would not say where it is',
      fix: settings ? 'Turn it on in Settings' : null,
      onFix: settings ? () => formPlaceFinder.openSettings(trouble!) : null,
      onAct: go,
      onCant: () => _cannot(name),
    );
  }
}
