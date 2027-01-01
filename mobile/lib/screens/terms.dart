// The terms and privacy notice, asked of someone already signed in when a new
// version comes into force (docs/onboarding.md, "The terms"), as the web's
// banner does: one line over the home's bottom bar; a tap opens them to read,
// and I agree or Not now. Either answer puts it away on every device; closing
// it without one does not.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show AnswerTermsRequest, TermsAsked;
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../app/phone.dart' show sentence;
import '../kit/mobile.dart' show TkFormSheet;
import '../kit/modal.dart';
import '../kit/open.dart' show TkInWords, TkOpen;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../theme/theme.dart';
import 'announcement.dart' show NewsLine;

/// The terms to read after an answer to others was refused (409
/// `terms_changed`); null for any other problem.
TermsAsked? termsChanged(ApiError e) {
  final t = e.body['terms'];
  return e.has('terms_changed') && t is Map ? TermsAsked.fromJson(t.cast<String, dynamic>()) : null;
}

String _key(TermsAsked t) => '${t.termsVersion} ${t.privacyVersion}';

/// The line while [auth]'s person has terms to answer, [child] otherwise: one
/// line over the bar at a time, these first.
class TermsLine extends StatefulWidget {
  const TermsLine({super.key, required this.auth, required this.child});
  final Auth auth;
  final Widget child;

  @override
  State<TermsLine> createState() => _TermsLineState();
}

class _TermsLineState extends State<TermsLine> {
  /// The versions this asked for that were answered, until who is signed in is read again.
  String _answered = '';

  Future<void> _open(TermsAsked terms) async {
    final answered = await showTkOpenSheet<bool>(context, (_) => TermsSheet(auth: widget.auth, terms: terms));
    if (answered != true || !mounted) return;
    setState(() => _answered = _key(terms));
    // What is kept on the phone no longer asks either.
    unawaited(widget.auth.refreshMe());
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.auth,
    builder: (context, _) {
      final terms = widget.auth.me?.terms;
      if (terms == null || _key(terms) == _answered) return widget.child;
      const words = 'Read and agree to Taskiem\'s terms';
      return TkOpen(child: NewsLine(icon: 'b-file', words: words, label: words, onTap: () => unawaited(_open(terms))));
    },
  );
}

/// The terms to read, and the answer. Closes with true once answered.
class TermsSheet extends StatefulWidget {
  const TermsSheet({super.key, required this.auth, required this.terms});
  final Auth auth;
  final TermsAsked terms;

  @override
  State<TermsSheet> createState() => _TermsSheetState();
}

class _TermsSheetState extends State<TermsSheet> {
  late TermsAsked _terms = widget.terms;
  bool _busy = false;
  String? _wrong;

  Future<void> _answer(bool accept) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _wrong = null;
    });
    final t = _terms;
    try {
      await widget.auth.api.answerTerms(body: AnswerTermsRequest(accept: accept, termsVersion: t.termsVersion, privacyVersion: t.privacyVersion));
      if (mounted) Navigator.of(context).pop(true);
      return;
    } on ApiError catch (e) {
      // Others came into force while this was open: those are read instead.
      _terms = termsChanged(e) ?? _terms;
      _wrong = sentence(e.message);
    } on Offline {
      _wrong = 'You’re offline. Check your connection and try again.';
    } on Object {
      _wrong = 'Something went wrong. Try again.';
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _read() async {
    if (!await openInBrowser(Uri.parse(_terms.url)) && mounted) showTkToast(context, 'That page could not be opened', error: true);
  }

  @override
  Widget build(BuildContext context) => TkFormSheet(
    title: 'Terms and privacy notice',
    fit: true,
    wrong: _wrong,
    action: 'I agree',
    onAction: _busy ? null : () => unawaited(_answer(true)),
    second: 'Not now',
    onSecond: _busy ? null : () => unawaited(_answer(false)),
    children: [
      Padding(
        // In line with the title.
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Taskiem has terms and a privacy notice you have not agreed to yet.', style: tkText(size: 16, lineHeight: 1.5, color: TkTheme.tokens(context).text)),
            const SizedBox(height: 4),
            TkInWords(label: 'Read them', size: 16, flush: true, room: const EdgeInsets.symmetric(vertical: 13), onTap: () => unawaited(_read())),
          ],
        ),
      ),
    ],
  );
}
