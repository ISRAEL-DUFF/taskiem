// Scanning a code with the phone's camera (docs/spec/device-fields.md §3,
// D2): a form step's scan field, a count of the shelf by scanning, and the
// scan from the phone's home screen. The camera is asked for only when the
// person taps Scan, after the question's why; a code may be typed instead
// where the question allows it.
//
// The camera is behind [codeScanner] (and the screen's [ScanCamera]), so a
// test gives its own and drives the real screen.

import 'package:flutter/services.dart' show HapticFeedback;
import 'package:flutter/widgets.dart';
import 'package:mobile_scanner/mobile_scanner.dart' as ms;

import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkFormGroup, TkListRow, TkSection, tkPush;
import '../kit/open.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta, TkKitField;
import '../kit/shop_art.dart' show TkGoodsArt;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'tools.dart' show tileLetters;

/// A code the phone read: its text, and its format as the server names it
/// (`ean_13`, `qr`…), or null when it was typed.
class ScannedCode {
  const ScannedCode(this.text, [this.format]);
  final String text;
  final String? format;

  /// As a form or a tool's start sends it.
  Map<String, Object> toJson() => {'text': text, 'format': ?format};

  @override
  bool operator ==(Object other) => other is ScannedCode && other.text == text && other.format == format;

  @override
  int get hashCode => Object.hash(text, format);
}

/// The formats the scanner reads, as the server names them (wd.ScanFormats).
const scanFormats = ['qr', 'ean_13', 'ean_8', 'upc_a', 'upc_e', 'code_128'];

/// A format in words: "a QR code", "an EAN-13 barcode".
String formatWords(String? f) => switch (f) {
  'qr' => 'QR code',
  'ean_13' => 'EAN-13 barcode',
  'ean_8' => 'EAN-8 barcode',
  'upc_a' => 'UPC-A barcode',
  'upc_e' => 'UPC-E barcode',
  'code_128' => 'Code 128 barcode',
  _ => 'Typed',
};

/// A format with its article: "an EAN-13 barcode", "a QR code".
String aFormat(String? f) {
  final w = formatWords(f);
  return w.startsWith('EAN') ? 'an $w' : 'a $w';
}

String? _formatOf(ms.BarcodeFormat f) => switch (f) {
  ms.BarcodeFormat.qrCode => 'qr',
  ms.BarcodeFormat.ean13 => 'ean_13',
  ms.BarcodeFormat.ean8 => 'ean_8',
  ms.BarcodeFormat.upcA => 'upc_a',
  ms.BarcodeFormat.upcE => 'upc_e',
  ms.BarcodeFormat.code128 => 'code_128',
  _ => null,
};

ms.BarcodeFormat _msFormat(String f) => switch (f) {
  'qr' => ms.BarcodeFormat.qrCode,
  'ean_13' => ms.BarcodeFormat.ean13,
  'ean_8' => ms.BarcodeFormat.ean8,
  'upc_a' => ms.BarcodeFormat.upcA,
  'upc_e' => ms.BarcodeFormat.upcE,
  _ => ms.BarcodeFormat.code128,
};

/// The camera's view, which calls [onCode] with each code it reads.
typedef ScanCamera = Widget Function(BuildContext context, List<String> formats, ValueChanged<ScannedCode> onCode);

/// The phone's camera reading codes, behind one face.
abstract class CodeScanner {
  const CodeScanner();

  /// One code, or null when put away.
  Future<ScannedCode?> scanOne(BuildContext context, {required String title, String? why, List<String>? formats, bool allowTyped = true, String backLabel = 'Back'});

  /// Codes one after another (a count), each as often as it was scanned,
  /// in order; null when put away. [name] says what a code is (an item's
  /// name), or null when it is not known.
  Future<List<ScannedCode>?> scanMany(BuildContext context, {required String title, String? why, List<String>? formats, String? Function(ScannedCode)? name, String backLabel = 'Back'});
}

/// The phone's own camera, through mobile_scanner; [camera] in place of it
/// (a test's).
class DeviceCodeScanner extends CodeScanner {
  const DeviceCodeScanner({this.camera, this.gap = const Duration(milliseconds: 1500)});
  final ScanCamera? camera;

  /// How long a code must be out of sight before it counts again.
  final Duration gap;

  @override
  Future<ScannedCode?> scanOne(BuildContext context, {required String title, String? why, List<String>? formats, bool allowTyped = true, String backLabel = 'Back'}) async {
    final got = await tkPush<List<ScannedCode>>(
      context,
      CodeScanScreen(title: title, why: why, formats: formats, allowTyped: allowTyped, backLabel: backLabel, camera: camera, gap: gap),
    );
    return got == null || got.isEmpty ? null : got.first;
  }

  @override
  Future<List<ScannedCode>?> scanMany(BuildContext context, {required String title, String? why, List<String>? formats, String? Function(ScannedCode)? name, String backLabel = 'Back'}) =>
      tkPush<List<ScannedCode>>(context, CodeScanScreen(title: title, why: why, formats: formats, many: true, name: name, backLabel: backLabel, camera: camera, gap: gap));
}

/// The scanner the app uses (a test gives its own).
CodeScanner codeScanner = const DeviceCodeScanner();

/// The words when the camera could not be used.
String cameraProblemWords(ms.MobileScannerErrorCode code, {required bool typed}) {
  final instead = typed ? ' Type the code instead.' : '';
  return switch (code) {
    ms.MobileScannerErrorCode.permissionDenied => 'Taskiem isn’t allowed to use the camera. Allow it in your phone’s settings.$instead',
    ms.MobileScannerErrorCode.unsupported => 'This phone’s camera can’t scan here.$instead',
    _ => 'The camera couldn’t start.$instead',
  };
}

/// The camera through mobile_scanner, for the formats asked.
Widget _deviceCamera(BuildContext context, List<String> formats, ValueChanged<ScannedCode> onCode, {required bool typed, required ValueChanged<bool> onBroken}) =>
    _DeviceCamera(formats: formats, onCode: onCode, typed: typed, onBroken: onBroken);

class _DeviceCamera extends StatefulWidget {
  const _DeviceCamera({required this.formats, required this.onCode, required this.typed, required this.onBroken});

  /// Told whether the camera cannot be used, as it changes.
  final ValueChanged<bool> onBroken;
  final List<String> formats;
  final ValueChanged<ScannedCode> onCode;
  final bool typed;

  @override
  State<_DeviceCamera> createState() => _DeviceCameraState();
}

class _DeviceCameraState extends State<_DeviceCamera> {
  late final _camera = ms.MobileScannerController(formats: [for (final f in widget.formats) _msFormat(f)])..addListener(_state);

  void _state() {
    if (mounted) widget.onBroken(_camera.value.error != null);
  }

  @override
  void dispose() {
    _camera.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return ms.MobileScanner(
      controller: _camera,
      onDetect: (c) {
        for (final b in c.barcodes) {
          final text = b.rawValue;
          if (text != null && text.trim().isNotEmpty) widget.onCode(ScannedCode(text, _formatOf(b.format)));
        }
      },
      errorBuilder: (context, e) => ColoredBox(
        color: t.tkSoft,
        child: Center(
          child: Padding(
            padding: const EdgeInsets.all(20),
            child: Text(cameraProblemWords(e.errorCode, typed: widget.typed), textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.45, color: t.text)),
          ),
        ),
      ),
    );
  }
}

/// The scan screen: the camera, what it read, and the code typed where the
/// question allows. One code closes it; [many] counts codes until Done.
class CodeScanScreen extends StatelessWidget {
  const CodeScanScreen({
    super.key,
    required this.title,
    this.why,
    this.formats,
    this.many = false,
    this.allowTyped = true,
    this.name,
    this.backLabel = 'Back',
    this.camera,
    this.gap = const Duration(milliseconds: 1500),
  });
  final String title;
  final String? why;
  final List<String>? formats;
  final bool many;
  final bool allowTyped;
  final String? Function(ScannedCode)? name;
  final String backLabel;
  final ScanCamera? camera;

  /// How long the camera must not see a code before it counts again: one
  /// held in front of it counts once.
  final Duration gap;

  // The open look: the camera on the page’s green, whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _CodeScanScreenOpen(this));
}

class _CodeScanScreenOpen extends StatefulWidget {
  const _CodeScanScreenOpen(this.page);
  final CodeScanScreen page;

  @override
  State<_CodeScanScreenOpen> createState() => _CodeScanScreenState();
}

class _CodeScanScreenState extends State<_CodeScanScreenOpen> {
  CodeScanScreen get _page => widget.page;
  final _got = <ScannedCode>[];
  final _typed = TextEditingController();
  bool _typing = false;
  bool _done = false;

  /// The camera cannot be used: its words alone, no corners over them.
  bool _broken = false;
  String? _said;

  void _cameraBroken(bool on) {
    if (on == _broken) return;
    // Told while the camera is being built, too: drawn after it.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) setState(() => _broken = on);
    });
  }
  ScannedCode? _last;
  DateTime _lastAt = DateTime(2000);

  List<String> get _formats => _page.formats == null || _page.formats!.isEmpty ? scanFormats : _page.formats!;

  @override
  void dispose() {
    _typed.dispose();
    super.dispose();
  }

  void _seen(ScannedCode c) {
    if (_done || !mounted) return;
    final now = DateTime.now();
    final again = c == _last && now.difference(_lastAt) < _page.gap;
    _last = c;
    _lastAt = now;
    if (again) return;
    if (c.format != null && !_formats.contains(c.format)) {
      setState(() => _said = 'That code is ${aFormat(c.format)}. This takes ${_formats.map(aFormat).join(' or ')}.');
      return;
    }
    _take(c);
  }

  void _take(ScannedCode c) {
    HapticFeedback.selectionClick();
    if (!_page.many) {
      _done = true;
      Navigator.of(context).pop(<ScannedCode>[c]);
      return;
    }
    setState(() {
      _got.add(c);
      _said = null;
    });
  }

  void _useTyped() {
    final s = _typed.text.trim();
    if (s.isEmpty) return;
    _typed.clear();
    _take(ScannedCode(s));
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final camera = _page.camera ?? (c, f, on) => _deviceCamera(c, f, on, typed: _page.allowTyped, onBroken: _cameraBroken);
    // What was scanned, each code once with how many times, newest first.
    final counts = <ScannedCode, int>{};
    for (final c in _got.reversed) {
      counts[c] = (counts[c] ?? 0) + 1;
    }
    final words = [
      if (_broken)
        ''
      else
        _page.many ? 'Point the camera at each code in turn. A code is counted each time you scan it.' : 'Point the camera at the code.',
      // What it is for, said plainly, never "Why: …".
      if (_page.why != null && _page.why!.isNotEmpty) '${_page.why![0].toUpperCase()}${_page.why!.substring(1)}${RegExp(r'[.!?]$').hasMatch(_page.why!) ? '' : '.'}',
    ].where((w) => w.isNotEmpty).join(' ');
    final typeIt = _page.allowTyped && !_typing ? TkInWords(label: 'Type the code instead', size: 15, onTap: () => setState(() => _typing = true)) : null;
    return TkPageScreen(
      title: _page.title,
      titleSize: 22,
      backLabel: _page.backLabel,
      // The camera across the page, lime corners where the code goes, the
      // words over its foot.
      hero: ClipRRect(
        borderRadius: const BorderRadius.vertical(bottom: Radius.circular(36)),
        child: SizedBox(
          height: _page.many ? 310 : 400,
          child: Stack(
            fit: StackFit.expand,
            children: [
              Semantics(label: 'The camera, reading codes', child: camera(context, _formats, _seen)),
              if (!_broken) IgnorePointer(child: ExcludeSemantics(child: CustomPaint(painter: _ScanCorners(tkLookOpenPine.limeInk)))),
              if (words.isNotEmpty) Positioned(
                left: 0,
                right: 0,
                bottom: 0,
                child: IgnorePointer(
                  child: Container(
                    padding: const EdgeInsets.fromLTRB(30, 34, 30, 24),
                    decoration: BoxDecoration(gradient: LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: [tkScrim.withValues(alpha: 0), tkScrim])),
                    child: Text(words, textAlign: TextAlign.center, style: tkText(size: 14.5, lineHeight: 1.4, color: TkPine.white)),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
      foot: _page.many ? TkCta(label: _got.isEmpty ? 'Done' : 'Done · ${_got.length} scanned', onTap: () => Navigator.of(context).pop(List<ScannedCode>.of(_got))) : null,
      children: [
        if (_said != null)
          Semantics(
            liveRegion: true,
            child: TkCallout(leading: TkSquare('b-alert', color: look.orange), title: 'Not taken', sub: _said, subLines: 3, color: look.orange),
          ),
        if (_page.allowTyped && _typing)
          TkFormGroup(
            children: [
              TkKitField(
                label: 'The code',
                hint: 'The numbers under the barcode, or the words of the code.',
                child: TkTextBox(
                  controller: _typed,
                  max: 2000,
                  voice: false,
                  autofocus: true,
                  end: TkInWords(label: _page.many ? 'Add' : 'Use it', size: 15, semantics: 'Use the code typed', onTap: _useTyped),
                ),
              ),
            ],
          ),
        if (_page.many)
          TkSection(
            title: 'Scanned',
            count: _got.isEmpty ? null : _got.length,
            trailing: typeIt,
            empty: 'Nothing yet.',
            children: [
              for (final e in counts.entries)
                () {
                  final name = _page.name?.call(e.key);
                  return TkListRow(
                    title: name ?? 'Not one of your items yet',
                    titleLines: 2,
                    sub: '${e.key.text} · ${formatWords(e.key.format)}',
                    subLines: 3,
                    leading: name == null
                        ? SizedBox(width: 46, child: Center(child: TkIcon('b-qr', size: 27, stroke: 1.8, color: look.orangeInk)))
                        : TkGoodsArt(name, letters: tileLetters(name), side: 46),
                    trailing: Text('×${e.value}', style: tkOpenAmount(size: 21, weight: 700, color: t.text)),
                  );
                }(),
            ],
          )
        else if (typeIt != null)
          Center(child: typeIt),
      ],
    );
  }
}


/// Four corners round the middle of the camera, where a code goes.
class _ScanCorners extends CustomPainter {
  const _ScanCorners(this.ink);

  /// Light over the camera's dark, in either theme.
  final Color ink;

  @override
  void paint(Canvas canvas, Size size) {
    final side = size.shortestSide * 0.56;
    final r = Rect.fromCenter(center: size.center(const Offset(0, -28)), width: size.width < size.height ? side : side * 1.25, height: side * 0.8);
    const arm = 28.0;
    final p = Paint()
      ..color = ink
      ..strokeWidth = 4
      ..style = PaintingStyle.stroke
      ..strokeCap = StrokeCap.round;
    for (final (o, dx, dy) in [(r.topLeft, 1.0, 1.0), (r.topRight, -1.0, 1.0), (r.bottomLeft, 1.0, -1.0), (r.bottomRight, -1.0, -1.0)]) {
      canvas.drawLine(o, o + Offset(arm * dx, 0), p);
      canvas.drawLine(o, o + Offset(0, arm * dy), p);
    }
    // The line across them, softly lit.
    final a = r.centerLeft + const Offset(14, 0), b = r.centerRight - const Offset(14, 0);
    canvas.drawLine(a, b, Paint()..color = ink.withValues(alpha: 0.5)..strokeWidth = 10..maskFilter = const MaskFilter.blur(BlurStyle.normal, 8));
    canvas.drawLine(a, b, Paint()..color = ink..strokeWidth = 2.5..strokeCap = StrokeCap.round);
  }

  @override
  bool shouldRepaint(_ScanCorners old) => old.ink != ink;
}
