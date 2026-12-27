// Scanning a person's QR code in the app (docs/spec/people-chatting.md
// §5.2): the camera is asked for only when the person taps Scan a QR code;
// a code that is a person's Taskiem link opens who it is (`/p/{code}`), and
// anything else says so. Typing or pasting the link stays beside it, for a
// phone whose camera is refused or missing.
//
// The camera is behind [QrScanner], so a test gives its own.

import 'package:flutter/services.dart' show SystemUiOverlayStyle;
import 'package:flutter/widgets.dart';
import 'package:mobile_scanner/mobile_scanner.dart' as ms;

import '../kit/icon.dart' show TkIcon;
import '../kit/list.dart' show TkEmpty;
import '../kit/mobile.dart';
import '../kit/open.dart';
import '../kit/open_pay.dart' show TkPineQuietCta;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'groups.dart' show groupCodeOf;
import 'people_find.dart' show personCodeOf;
import 'thread.dart' show ChatHeadBar;

/// The phone's camera reading a QR code, behind one face.
abstract class QrScanner {
  const QrScanner();

  /// A person's link's code read from a QR code (or a group's link as
  /// `/g/{code}`), or null when put away.
  Future<String?> scan(BuildContext context);
}

/// The phone's own camera, through mobile_scanner: QR codes only, until a
/// person's link is read.
class DeviceQrScanner extends QrScanner {
  const DeviceQrScanner();

  @override
  Future<String?> scan(BuildContext context) => tkPush<String>(context, const _ScanScreen());
}

/// What a scanned code says: a person's link's code, or null.
String? scannedPersonCode(String? raw) => raw == null ? null : personCodeOf(raw.trim());

/// What a scanned code opens: a person's link's code, or a group's link as
/// `/g/{code}` (people-chatting §9); null when it is neither.
String? scannedCode(String? raw) {
  if (raw == null) return null;
  final g = groupCodeOf(raw.trim());
  return g != null ? '/g/$g' : scannedPersonCode(raw);
}

/// The words when the camera could not be used.
String scanProblemWords(ms.MobileScannerErrorCode code) => switch (code) {
  ms.MobileScannerErrorCode.permissionDenied => 'Taskiem isn’t allowed to use the camera. Allow it in your phone’s settings, or go back and paste their link instead.',
  ms.MobileScannerErrorCode.unsupported => 'This phone’s camera can’t scan here. Go back and paste their link instead.',
  _ => 'The camera couldn’t start. Go back and paste their link instead.',
};

class _ScanScreen extends StatefulWidget {
  const _ScanScreen();

  @override
  State<_ScanScreen> createState() => _ScanScreenState();
}

class _ScanScreenState extends State<_ScanScreen> {
  final _camera = ms.MobileScannerController(formats: const [ms.BarcodeFormat.qrCode], detectionSpeed: ms.DetectionSpeed.noDuplicates);
  String? _said;
  bool _done = false;

  @override
  void dispose() {
    _camera.dispose();
    super.dispose();
  }

  void _seen(ms.BarcodeCapture c) {
    if (_done) return;
    for (final b in c.barcodes) {
      final code = scannedCode(b.rawValue);
      if (code != null) {
        _done = true;
        Navigator.of(context).pop(code);
        return;
      }
    }
    if (c.barcodes.isNotEmpty && mounted) setState(() => _said = 'That QR code isn’t a Taskiem link to a person or a group.');
  }

  @override
  Widget build(BuildContext context) => ValueListenableBuilder<ms.MobileScannerState>(
    valueListenable: _camera,
    builder: (context, state, _) => ScanView(
      said: _said,
      problem: state.error?.errorCode,
      onLink: () => Navigator.of(context).maybePop(),
      camera: ms.MobileScanner(controller: _camera, onDetect: _seen, errorBuilder: (_, _) => const SizedBox.expand()),
    ),
  );
}

/// The scanner's page: [camera] behind it all, a frame of corners over the
/// middle, what to do under it, and the link instead at its foot; when the
/// camera cannot be used ([problem]), a page that says why. The camera is
/// given, so a test draws its own.
class ScanView extends StatelessWidget {
  const ScanView({super.key, required this.camera, required this.onLink, this.said, this.problem});
  final Widget camera;
  final VoidCallback onLink;

  /// What was wrong with the last code read.
  final String? said;
  final ms.MobileScannerErrorCode? problem;

  static const _title = 'Scan their QR code';
  static const _link = 'Type or paste their link instead';

  @override
  Widget build(BuildContext context) {
    final p = problem;
    if (p != null) {
      return TkOpen(
        child: TkPageScreen(
          title: _title,
          foot: TkCta(label: _link, icon: 'b-link', waits: false, onTap: onLink),
          children: [
            Semantics(
              liveRegion: true,
              child: TkEmpty(
                mark: 'b-camera',
                ring: true,
                amber: true,
                title: switch (p) {
                  ms.MobileScannerErrorCode.permissionDenied => 'The camera is not allowed',
                  ms.MobileScannerErrorCode.unsupported => 'The camera can’t scan here',
                  _ => 'The camera couldn’t start',
                },
                line: scanProblemWords(p),
              ),
            ),
          ],
        ),
      );
    }
    // What is on the picture is white or lime in both themes.
    return TkTheme(mode: TkMode.dark, child: TkOpen(child: Builder(builder: _over)));
  }

  Widget _over(BuildContext context) {
    final pad = MediaQuery.paddingOf(context);
    final words = tkText(size: 16.5, lineHeight: 1.45, color: TkPine.white);
    final amber = TkLook.of(context).orangeInk;
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: SystemUiOverlayStyle.light,
      child: ColoredBox(
        color: TkLook.of(context).ground,
        child: LayoutBuilder(
          builder: (context, box) {
            final wide = box.maxWidth, tall = box.maxHeight;
            final side = [wide - 122, tall * 0.36, 300.0].reduce((a, b) => a < b ? a : b);
            final top = pad.top + 66 + ((tall - 640) * 0.4).clamp(10.0, 100.0);
            return Stack(
              children: [
                Positioned.fill(child: camera),
                Positioned.fill(child: IgnorePointer(child: CustomPaint(painter: _Frame(Rect.fromLTWH((wide - side) / 2, top, side, side), TkLook.of(context).ground.withValues(alpha: 0.62))))),
                Positioned(
                  left: 6,
                  right: 20,
                  top: pad.top + 14,
                  child: Row(
                    children: [
                      ChatHeadBar.headButton('Back', const TkIcon('back', size: 22, color: TkPine.white), onLink),
                      const SizedBox(width: 4),
                      Expanded(child: Semantics(header: true, child: Text(_title, maxLines: 2, style: tkOpenType(_title, size: 21, lineHeight: 1.2, color: TkPine.white)))),
                    ],
                  ),
                ),
                Positioned.fill(
                  top: top + side + 14,
                  child: LayoutBuilder(
                    builder: (context, under) => SingleChildScrollView(
                      child: ConstrainedBox(
                        constraints: BoxConstraints(minHeight: under.maxHeight),
                        child: Column(
                          mainAxisAlignment: MainAxisAlignment.spaceBetween,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Padding(
                              padding: const EdgeInsets.fromLTRB(28, 24, 28, 24),
                              child: Column(
                                children: [
                                  if (said != null) Semantics(liveRegion: true, child: Text(said!, textAlign: TextAlign.center, style: words.merge(tkStandOut(amber)))),
                                  Text('Point the camera at the QR code on their phone or in what they shared.', textAlign: TextAlign.center, style: words),
                                ],
                              ),
                            ),
                            Padding(padding: EdgeInsets.fromLTRB(20, 0, 20, 20 + pad.bottom), child: TkPineQuietCta(label: _link, icon: 'b-link', onTap: onLink)),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
              ],
            );
          },
        ),
      ),
    );
  }
}

/// Four lime corners round where the code goes, the rest of the picture
/// dimmed so the words over it are read.
class _Frame extends CustomPainter {
  const _Frame(this.at, this.dim);
  final Rect at;
  final Color dim;

  @override
  void paint(Canvas canvas, Size size) {
    const arm = 44.0, bend = 22.0;
    canvas.drawPath(
      Path()
        ..fillType = PathFillType.evenOdd
        ..addRect(Offset.zero & size)
        ..addRRect(RRect.fromRectAndRadius(at.deflate(2), const Radius.circular(bend - 2))),
      Paint()..color = dim,
    );
    final pen = Paint()
      ..style = PaintingStyle.stroke
      ..strokeWidth = 4
      ..strokeCap = StrokeCap.round
      ..color = tkLookOpenPine.limeInk;
    final corner = Path()
      ..moveTo(2, arm)
      ..lineTo(2, bend)
      ..arcToPoint(const Offset(bend, 2), radius: const Radius.circular(bend - 2))
      ..lineTo(arm, 2);
    for (final (x, y) in const [(1.0, 1.0), (-1.0, 1.0), (1.0, -1.0), (-1.0, -1.0)]) {
      canvas
        ..save()
        ..translate(x < 0 ? at.right : at.left, y < 0 ? at.bottom : at.top)
        ..scale(x, y)
        ..drawPath(corner, pen)
        ..restore();
    }
  }

  @override
  bool shouldRepaint(_Frame old) => old.at != at || old.dim != dim;
}
