// A copy of the person's own data (docs/runbooks/data-requests.md; the
// web's /you/settings/copy): a fresh proof, then one ZIP file, read from
// the server to a file of the app's own and handed to the phone's share
// sheet to keep. Nothing of it stays in the app.

import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:path_provider/path_provider.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/passkey.dart' show PasskeyCancelled, passkeys;
import '../app/phone.dart' show keepPhonesWhole, showPhone;
import '../chat/approve.dart' show TkTextBox;
import '../app/lock.dart' show stepOut;
import '../chat/my_chat.dart' show sayFailure;
import '../kit/kit.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, tkOnLine;
import '../kit/open_settings.dart' show TkMiddleWords, TkPageSays;
import '../kit/page.dart';
import '../kit/mobile.dart';
import '../kit/sheet.dart' show TkCta, TkKitField;
import 'second_proof.dart';
import 'sign_in.dart' show CodeBoxes;
import 'test_code.dart';

/// Where the file is written before it is handed on, and how it is handed
/// on. A test stands in for each.
Future<Directory> Function() dataCopyDir = getTemporaryDirectory;
Future<void> Function(File file, Rect? from) handOffCopy = (file, from) async {
  await stepOut(() => SharePlus.instance.share(ShareParams(files: [XFile(file.path, mimeType: 'application/zip')], sharePositionOrigin: from)));
};

enum _Proof { code, password }

class DataCopyScreen extends StatefulWidget {
  const DataCopyScreen({super.key, required this.auth});
  final Auth auth;

  @override
  State<DataCopyScreen> createState() => _DataCopyScreenState();
}

class _DataCopyScreenState extends State<DataCopyScreen> {
  _Proof? _way;
  final _code = TextEditingController();
  final _password = TextEditingController();
  String? _sentVia;
  String? _testCode;
  bool _busy = false;
  String? _error;

  /// The copy's address, once it is proved to be them.
  String? _url;

  /// How much of it came, while it downloads.
  int? _got;
  File? _file;

  late final String? _phone = widget.auth.me?.user?.phone is String ? widget.auth.me!.user!.phone as String : null;

  @override
  void initState() {
    super.initState();
    _code.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _code.dispose();
    _password.dispose();
    _forget();
    super.dispose();
  }

  void _forget() {
    final f = _file;
    _file = null;
    if (f != null && f.existsSync()) f.deleteSync();
  }

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null));
    try {
      await f();
    } on PasskeyCancelled {
      // Put away: nothing to say.
    } on ApiError catch (e) {
      // A link too old: ask again, from the start.
      if (mounted) setState(() => (_error = sayFailure(e), _url = e.status == 404 ? null : _url));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted) setState(() => (_busy = false, _got = null));
    }
  }

  void _sendCode({bool sms = false}) => _run(() async {
    final r = await widget.auth.api.dataCopyStart(body: DataCopyStartRequest(via: sms ? 'sms' : null));
    if (!mounted) return;
    _code.clear();
    setState(() => (_way = _Proof.code, _sentVia = r.sentVia, _testCode = r.testCode));
  });

  Future<void> _ask(AskDataCopyRequest proof) async {
    try {
      _asked(await widget.auth.api.askDataCopy(body: proof));
    } on ApiError catch (e) {
      if (!e.has('second_proof_required') || !mounted) rethrow;
      await showSecondProof(context, widget.auth, ways: ProofWays.of(e.body['ways']), onProved: () async => _asked(await widget.auth.api.askDataCopy(body: proof)));
    }
  }

  void _asked(AskDataCopyResponse r) {
    if (mounted) setState(() => (_url = r.url, _way = null));
  }

  void _withPasskey() => _run(() async {
    final options = await widget.auth.api.dataCopyPasskeyOptions();
    final credential = await passkeys.get(options.publicKey);
    await _ask(AskDataCopyRequest(credential: PasskeyCredential.fromJson(credential)));
  });

  /// Reads the copy to a file, then hands it on. A copy cut short is never
  /// handed on: the connection breaking throws.
  void _download() => _run(() async {
    final box = context.findRenderObject() as RenderBox?;
    final from = box == null ? null : box.localToGlobal(Offset.zero) & Size(box.size.width, 1);
    if (_file == null) {
      final res = await widget.auth.transport.stream(_url!, headers: {'Accept': 'application/zip'});
      final now = DateTime.now();
      String two(int n) => n.toString().padLeft(2, '0');
      final file = File('${(await dataCopyDir()).path}/taskiem-data-${now.year}-${two(now.month)}-${two(now.day)}.zip');
      final out = file.openWrite();
      var whole = false;
      try {
        var got = 0;
        await for (final some in res.stream.timeout(const Duration(minutes: 2))) {
          out.add(some);
          got += some.length;
          // Left the page: stop reading.
          if (!mounted) return;
          setState(() => _got = got);
        }
        whole = true;
      } finally {
        await out.close();
        if (!whole && file.existsSync()) file.deleteSync();
      }
      if (!mounted) return file.deleteSync();
      _file = file;
    }
    await handOffCopy(_file!, from);
  });

  static String _size(int bytes) => bytes < 1 << 20 ? '${(bytes / 1024).ceil()} KB' : '${(bytes / (1 << 20)).toStringAsFixed(1)} MB';

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final way = _way;
    final ways = ownProofs(widget.auth);
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final acts = Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkCta(
          label: _busy ? 'One moment…' : 'Get my copy',
          onTap: _busy || (way == _Proof.code && _code.text.trim().length != 6)
              ? null
              : () {
                  if (way == _Proof.password && _password.text.isEmpty) return setState(() => _error = 'Type your password.');
                  _run(() => _ask(way == _Proof.code ? AskDataCopyRequest(code: _code.text.trim()) : AskDataCopyRequest(password: _password.text)));
                },
        ),
        TkMiddleWords('Another way', onTap: _busy ? null : () => setState(() => (_way = null, _error = null))),
      ],
    );
    final error = [if (_error != null) TkErrorBox(_error!)];
    return TkPageScreen(
      title: 'A copy of your data',
      backLabel: 'Back to Settings',
      foot: way != null && !large
          ? acts
          : _url == null
          ? null
          : TkCta(label: _got != null ? 'Downloading, ${_size(_got!)}' : _busy ? 'Making your copy…' : 'Download your copy', onTap: _busy ? null : _download),
      children: switch (way) {
        null when _url != null => [
          const TkPageSays('Your copy is ready', line: 'Download it within 30 minutes, then choose where to keep it.'),
          const TkQuiet('With many chats it can take a few minutes. Keep Taskiem open.'),
          ...error,
        ],
        null => [
          const TkSection(
            title: 'What you get',
            inset: 56,
            children: [
              TkListRow(title: 'One ZIP file', sub: 'Your account, chats, orders, payments, addresses and what you saved', subLines: 4, icon: 'b-file', chevron: false),
              TkListRow(title: 'Not what businesses keep', sub: 'Ask each business for that', subLines: 3, icon: 'b-store', chevron: false),
              TkListRow(title: 'Keep it somewhere safe', sub: 'Anyone who has it can read all of it', subLines: 3, icon: 'b-lock', chevron: false),
            ],
          ),
          ...error,
          TkSection(
            title: 'Confirm it is you',
            inset: 56,
            children: [
              if (_phone != null)
                TkListRow(title: _busy ? 'Sending…' : 'Send a code to ${keepPhonesWhole(showPhone(_phone))}', titleLines: 3, icon: 'b-phone', trailing: const TkGoes(), onTap: _busy ? null : _sendCode),
              if (ways.passkey) TkListRow(title: 'Use my passkey', icon: 'b-key', trailing: const TkGoes(), onTap: _busy ? null : _withPasskey),
              if (ways.password) TkListRow(title: 'Use my password', icon: 'b-lock', trailing: const TkGoes(), onTap: _busy ? null : () => setState(() => (_way = _Proof.password, _error = null))),
            ],
          ),
        ],
        _Proof.code => [
          Semantics(liveRegion: true, container: true, child: TkPageSays('Type the code', line: keepPhonesWhole('${sentToWords(_sentVia ?? 'sms', showPhone(_phone ?? ''))}.'))),
          if (_testCode case final code?) TestCodeCallout(code: code, onFill: _busy ? null : () => setState(() => _code.text = code)),
          tkOnLine(CodeBoxes(key: const ValueKey('copy-code'), controller: _code, lined: true)),
          ...error,
          if (_sentVia != 'sms' && !testModeVia(_sentVia))
            TkWordsLine(tkOnLine(TkInWords(label: 'Send by SMS instead', size: 15.5, flush: true, onTap: _busy ? null : () => _sendCode(sms: true)))),
          if (large) acts,
        ],
        _Proof.password => [
          const TkPageSays('Your password'),
          TkFormGroup(children: [TkKitField(label: 'Password', child: TkTextBox(key: const ValueKey('copy-password'), controller: _password, secret: true))]),
          ...error,
          if (large) acts,
        ],
      },
    );
  }
}
