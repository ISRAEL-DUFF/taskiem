// Update Taskiem: all an app older than the server serves shows
// (docs/operator-console.md, "App versions").

import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/open.dart' show TkOpen, TkPine, TkPineMark;
import '../kit/sheet.dart' show TkCta;
import '../theme/theme.dart';

/// This app is older than the server serves: the brand on pine, and why.
/// It leaves by itself once the server serves it (looked at whenever the app
/// is in front again), or on Try again.
class OutdatedScreen extends StatefulWidget {
  const OutdatedScreen({super.key, required this.auth});
  final Auth auth;

  @override
  State<OutdatedScreen> createState() => _OutdatedScreenState();
}

class _OutdatedScreenState extends State<OutdatedScreen> {
  bool _busy = false;
  String _note = '';

  Future<void> _again() async {
    setState(() => _busy = true);
    final asked = await widget.auth.tryAgain();
    if (!mounted) return;
    setState(() {
      _busy = false;
      _note = asked ? 'It still needs the update.' : 'Taskiem could not be reached. Check your connection and try again.';
    });
  }

  @override
  Widget build(BuildContext context) {
    const title = 'Update Taskiem';
    final pad = MediaQuery.paddingOf(context);
    // As the lock's page (lib/app/lock.dart).
    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: SystemUiOverlayStyle.light,
      child: TkOpen(
      child: TkPine(
        child: Padding(
          padding: EdgeInsets.fromLTRB(28, pad.top, 28, pad.bottom + 40),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Expanded(
                child: Center(
                  child: SingleChildScrollView(
                    child: Column(
                      children: [
                        const TkPineMark(size: 150),
                        Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 29, color: TkPine.white)),
                        const SizedBox(height: 12),
                        Text(
                          'This version of the app is older than Taskiem works with. Update it from the Play Store or the App Store, then open it again.',
                          textAlign: TextAlign.center,
                          style: tkText(size: 16, lineHeight: 1.5, color: TkPine.white),
                        ),
                        const SizedBox(height: 12),
                        Semantics(liveRegion: true, child: Text(_note, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: TkPine.white))),
                      ],
                    ),
                  ),
                ),
              ),
              TkCta(label: 'Try again', onTap: _busy ? null : () => unawaited(_again())),
            ],
          ),
        ),
      ),
      ),
    );
  }
}
