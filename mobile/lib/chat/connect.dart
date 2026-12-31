// Connecting a service from Taskiem's conversation (docs/spec/mobile-app.md
// §3.5; web/src/pages/Connect.tsx ConnectPage, lib/connections.ts): the
// one-time connect link Taskiem answers `connect <service>` with. A service
// that signs in (OAuth) opens the link in the phone's browser tab, where
// its consent runs by the provider's rules and the browser is bound to it;
// a service connected with keys gets the form here, in the app, never in
// the chat: each value pasted, checked with the service before it is
// saved. Either way the conversation is told and carries on. A saved
// workflow's link opens its canvas in the browser tab.

import 'package:flutter/material.dart' show SelectableText;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/kit.dart';
import '../kit/modal.dart';
import '../kit/sheet.dart';
import '../theme/theme.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkRoute;
import '../kit/open.dart' show TkInWords, TkOpenLine;
import '../kit/open_chats.dart' show TkMiddleSheet;
import '../kit/open_money.dart' show TkQuiet, TkSheetWords, showTkOpenSheet, tkOnLine;
import '../theme/look.dart' show TkLook;
import 'approve.dart' show TkTextBox;
import 'linkify.dart' show findLinks;
import 'live.dart' show ChatLive;
import 'payments_page.dart' show openPayment;
import 'payroll_links.dart' show payrollPageOf, payrollRouteOf;
import 'words.dart' show clock;

final _connectPath = RegExp(r'^/c/([A-Za-z0-9_-]{32})$');
final _canvasPath = RegExp(r'^/workflows/[0-9a-fA-F-]{36}(/[^/]*)?$');

bool _web(Uri u) => u.scheme == 'https' || u.scheme == 'http';

/// The token of a connect link (`/c/<token>`), or null.
String? connectToken(Uri u) => _web(u) ? _connectPath.firstMatch(u.path)?.group(1) : null;

/// A workflow's canvas (`/workflows/<id>`), as "Saved … as a draft at" says.
bool isCanvas(Uri u) => _web(u) && _canvasPath.hasMatch(u.path);

/// A payment Taskiem prepared (`/payments/<id>`), as "Tap to check it and
/// pay" says: its Confirm page here, with the PIN.
final _paymentPath = RegExp(r'^/payments/([0-9a-fA-F-]{36})/?$');

/// The payment a link is to, or null.
String? paymentId(Uri u) => _web(u) ? _paymentPath.firstMatch(u.path)?.group(1) : null;

/// A payroll page Taskiem links to (Account changes, a run, My pay…), as
/// its path, when the app has its screen (payroll_links.dart), or null.
String? payrollLink(Uri u) => _web(u) && payrollRouteOf(u.path) != null ? u.path : null;

/// What the app opens from Taskiem's words (§3.5): a connect link, a
/// workflow's canvas, a payment it prepared ("Tap to check it and pay"),
/// or a payroll page the app has. Other addresses stay words.
bool opensFromTaskiem(Uri u) => connectToken(u) != null || isCanvas(u) || paymentId(u) != null || payrollLink(u) != null;

/// The web addresses in [text], by the rule every chat shares
/// (linkify.dart; chat-previews-and-editing.md §2.2): a full stop, comma or
/// bracket after one is not part of it.
List<({int start, int end, Uri uri})> linksIn(String text) => [for (final l in findLinks(text)) (start: l.start, end: l.end, uri: l.url)];

// --- lib/connections.ts ---

/// A kind of key (live, test): its label, and whether this Taskiem has it.
typedef KeyMode = ({String mode, String label, bool available});

List<Map<String, dynamic>> _fields(Map<String, dynamic> auth) => [for (final f in (auth['fields'] as List?) ?? const []) (f as Map).cast<String, dynamic>()];

List<Map<String, dynamic>> _list(Object? v) => [for (final x in (v as List?) ?? const []) (x as Map).cast<String, dynamic>()];

/// connections.ts modesOf.
List<KeyMode> modesOf(Map<String, dynamic> auth) {
  final modes = _list(auth['modes']);
  if (modes.isNotEmpty) {
    return [for (final m in modes) (mode: m['mode'] as String, label: m['label'] as String? ?? m['mode'] as String, available: (m['base_url'] as String? ?? '').isNotEmpty)];
  }
  final out = <KeyMode>[];
  for (final f in _fields(auth)) {
    for (final p in _list(f['prefixes'])) {
      final mode = p['mode'] as String?;
      if (mode != null && mode.isNotEmpty && !out.any((m) => m.mode == mode)) out.add((mode: mode, label: p['label'] as String? ?? mode, available: true));
    }
  }
  return out;
}

/// connections.ts keyProblem: what is wrong with a pasted value, in plain
/// words, as the server checks it; '' when it looks right.
String keyProblem(Map<String, dynamic> f, String value, [String mode = '']) {
  final v = value.trim();
  if (v.isEmpty) return '';
  for (final r in _list(f['refuse'])) {
    if (v.startsWith(r['prefix'] as String)) return r['message'] as String;
  }
  final prefixes = _list(f['prefixes']);
  if (prefixes.isEmpty) return '';
  Map<String, dynamic>? other;
  for (final p in prefixes) {
    if (!v.startsWith(p['prefix'] as String)) continue;
    final pm = p['mode'] as String? ?? '';
    if (mode.isEmpty || pm.isEmpty || pm == mode) return '';
    other = p;
  }
  final label = (f['label'] as String).toLowerCase();
  if (other != null) {
    final wanted = prefixes.where((p) => p['mode'] == mode).firstOrNull;
    final want = (wanted?['label'] as String? ?? mode).toLowerCase();
    final got = (other['label'] as String? ?? other['mode'] as String? ?? '').toLowerCase();
    return 'that is a $got $label, but you chose $want; copy the $want $label instead';
  }
  final starts = [for (final p in prefixes) if (mode.isEmpty || (p['mode'] as String? ?? '').isEmpty || p['mode'] == mode) p['prefix'] as String];
  return 'that does not look like your $label: it starts with ${starts.join(' or ')}';
}

/// connections.ts SHOWN: what a service still needs, though a connection can
/// be saved without it: shown with the required ones, never as optional.
const _shown = <String, List<String>>{
  'remita': ['secret_key', 'merchant_id', 'api_key'],
  'sftp': ['password', 'private_key', 'host_key'],
  'postgres': ['password'],
  'mysql': ['password'],
  'googlesheets': ['service_account_json'],
  'gmail': ['service_account_json', 'subject'],
};

/// connections.ts saysOptional.
bool saysOptional(String connector, Map<String, dynamic> f) => f['required'] == false && !(_shown[connector] ?? const []).contains(f['key']);

/// connections.ts canCheck: whether Taskiem can ask the service if the
/// details are right before saving them.
bool canCheck(Map<String, dynamic> auth) => '${(auth['test'] as Map?)?['action'] ?? ''}'.isNotEmpty;

/// connections.ts splitFields: the required first, the optional under More
/// options; one the server makes (webhook_token), and one that signing in or
/// Taskiem's app there fills, never shown.
({List<Map<String, dynamic>> main, List<Map<String, dynamic>> more}) splitFields(Map<String, dynamic> auth, [String connector = '']) {
  final o = (auth['oauth2'] as Map?)?.cast<String, dynamic>() ?? const <String, dynamic>{};
  final filled = {...?(o['fields_from_token'] as Map?)?.keys, ...?(o['platform_client_fields'] as Map?)?.keys, ...?(o['linked_fields'] as List?)};
  final fields = _fields(auth).where((f) => f['generate'] != 'webhook_token' && !(f['required'] == false && filled.contains(f['key']))).toList();
  final main = [for (final f in fields) if (!saysOptional(connector, f)) f];
  final more = [for (final f in fields) if (saysOptional(connector, f)) f];
  if (main.isEmpty && more.isNotEmpty && o.isNotEmpty) return (main: more.take(1).toList(), more: more.skip(1).toList());
  return (main: main, more: more);
}

// --- opening a link ---

/// A link in Taskiem's words pressed: a connect link (the browser tab for a
/// service that signs in, the form here for keys), a workflow's canvas, a
/// prepared payment, or a payroll page (its screen here, following [live]).
/// [onDone] once a service is connected here.
Future<void> openTaskiemLink(BuildContext context, Auth auth, Uri u, {VoidCallback? onDone, ChatLive? live}) async {
  void say(String words) {
    if (context.mounted) showTkToast(context, words, error: true);
  }

  // A payment Taskiem prepared from the chat's words ("send 200 to
  // @israel"): its Confirm page here, paid with the PIN on its sheet, not
  // the browser's passkey (the founder, 2 December 2026).
  final pay = paymentId(u);
  if (pay != null) {
    // Paid here, never in the browser: one that cannot be read says why
    // (the founder, 4 December 2026).
    final paid = await openPayment(context, auth, pay);
    if (paid != null) onDone?.call();
    return;
  }
  // Payroll's pages ("approve musa's account change" answers with
  // Account changes): the app's own screen, never the browser.
  final payroll = payrollLink(u);
  final page = payroll == null ? null : payrollPageOf(auth, payroll, backLabel: 'Back to Taskiem', live: live);
  if (page != null) {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
    return;
  }
  final token = connectToken(u);
  if (token == null) {
    if (!await openInBrowser(u)) say('That page could not be opened.');
    return;
  }
  final GetConnectLinkResponse view;
  try {
    view = await auth.api.getConnectLink(token: token);
  } on ApiError catch (e) {
    say(e.message);
    return;
  } on Offline {
    say('You’re offline. Try again when you’re back online.');
    return;
  }
  if (!context.mounted) return;
  final c = view.connector;
  if (c.auth['oauth2'] != null && c.oauthLinkable == true) {
    // Its consent: in the browser tab, by the provider's rules.
    if (!await openInBrowser(u)) say('That page could not be opened.');
    return;
  }
  if (c.auth['type'] == 'oauth2') {
    // Only by signing in, and this Taskiem cannot: no box to fill would do.
    say('${c.name} cannot be connected yet: signing in to it is not set up on this Taskiem.');
    return;
  }
  final made = await showTkOpenSheet<bool>(context, (_) => ConnectSheet(auth: auth, token: token, view: view, page: u));
  if (made == true) onDone?.call();
}

/// Connect.tsx ConnectPage's key form, in a sheet; then what was made, with
/// the webhook addresses to paste at the service (shown this once).
class ConnectSheet extends StatefulWidget {
  const ConnectSheet({super.key, required this.auth, required this.token, required this.view, this.page});
  final Auth auth;
  final String token;
  final GetConnectLinkResponse view;

  /// The link itself: its page makes a key pair, which the phone does not.
  final Uri? page;

  @override
  State<ConnectSheet> createState() => _ConnectSheetState();
}

class _ConnectSheetState extends State<ConnectSheet> {
  final _boxes = <String, TextEditingController>{};
  String _mode = '';
  bool _more = false;
  bool _busy = false;
  String? _error;
  ConnectWithKeyResponse? _done;
  final _copied = <String>{};

  Connector get _c => widget.view.connector;

  TextEditingController _box(String key) => _boxes.putIfAbsent(key, () => TextEditingController()..addListener(() => setState(() {})));

  @override
  void dispose() {
    for (final b in _boxes.values) {
      b.dispose();
    }
    super.dispose();
  }

  String get _chosen {
    final modes = modesOf(_c.auth);
    return _mode.isNotEmpty ? _mode : (modes.where((m) => m.available).firstOrNull?.mode ?? '');
  }

  Future<void> _connect() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final out = await widget.auth.api.connectWithKey(
        token: widget.token,
        body: ConnectWithKeyRequest(
          credentials: {for (final e in _boxes.entries) if (e.value.text.trim().isNotEmpty) e.key: e.value.text.trim()},
          mode: _chosen.isEmpty ? null : _chosen,
        ),
      );
      if (mounted) setState(() => _done = out);
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = _c;
    final done = _done;
    if (done != null) return _connected(done);
    final modes = modesOf(c.auth);
    final chosen = _chosen;
    final (:main, :more) = splitFields(c.auth, c.id);
    final problems = {for (final f in _fields(c.auth)) f['key'] as String: keyProblem(f, _box(f['key'] as String).text, chosen)};
    final blocked = problems.values.any((p) => p.isNotEmpty);
    Widget field(Map<String, dynamic> f) {
      final key = f['key'] as String;
      // A pair of keys made for the person: on the link's own page.
      final pair = f['generate'] == 'rsa_key_pair' && widget.page != null;
      final where = pair ? '' : f['where'] as String? ?? '';
      final help = [if ((f['help'] as String? ?? '').isNotEmpty) f['help'] as String, if (where.isNotEmpty) 'Find it in $where.'].join(' ');
      final problem = problems[key] ?? '';
      final link = pair ? widget.page : Uri.tryParse(f['link'] as String? ?? '');
      final opens = link != null && link.host.isNotEmpty;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkKitField(
            label: '${f['label']}${saysOptional(c.id, f) ? ' (optional)' : ''}',
            hint: help.isEmpty || opens ? null : help,
            error: problem.isEmpty ? null : '${problem[0].toUpperCase()}${problem.substring(1)}.',
            child: TkTextBox(controller: _box(key), lines: f['multiline'] == true ? 5 : 1, secret: f['secret'] == true, secretWhat: '${f['label']}'.toLowerCase().contains('password') ? 'password' : 'key', plain: true, grip: false),
          ),
          // As drawn: where to find it, then Open it on the same line.
          if (opens)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text.rich(
                TextSpan(
                  style: tkHint(t),
                  children: [
                    if (help.isNotEmpty) TextSpan(text: '$help '),
                    if (pair) const TextSpan(text: 'If you have no key yet, this link’s page in the browser makes a pair for you. Finish connecting there. '),
                    WidgetSpan(
                      alignment: PlaceholderAlignment.baseline,
                      baseline: TextBaseline.alphabetic,
                      child: TkLink(label: pair ? 'Open the page' : 'Open it', onTap: () => openInBrowser(link)),
                    ),
                  ],
                ),
              ),
            ),
        ],
      );
    }

    final open = [for (final m in modes) if (m.available) m];
    // The open look (docs/spec/mobile-app-look.md, "The last pages").
    return TkFormSheet(
      title: 'Connect ${c.name}',
      crumb: widget.view.business,
      fit: true,
      action: _busy ? (canCheck(c.auth) ? 'Checking…' : 'Connecting…') : 'Connect ${c.name}',
      onAction: _busy || blocked ? null : _connect,
      wrong: _error,
      children: [
        TkSheetWords('Copy each value from ${c.name} and paste it here. ${canCheck(c.auth) ? 'Taskiem checks it with ${c.name} before saving it, and it' : 'Taskiem cannot ask ${c.name} if it is right, so check it yourself. It'} never appears in your chat.'),
        if (open.length > 1)
          tkOnLine(
            TkKitField(
              label: 'Which kind?',
              field: false,
              child: Padding(
                padding: const EdgeInsets.only(top: 6),
                child: TkChoiceChips<String>(label: 'Which kind?', chips: [for (final m in open) (m.mode, m.label.split(' (').first)], on: chosen, onPick: (v) => setState(() => _mode = v)),
              ),
            ),
          ),
        if (main.isNotEmpty) TkFormGroup(children: [...main.map(field)]),
        if (more.isNotEmpty) ...[
          if (_more) TkFormGroup(children: [...more.map(field)]),
          tkOnLine(
            Align(
              alignment: Alignment.centerLeft,
              child: Semantics(
                expanded: _more,
                child: TkInWords(label: _more ? 'Fewer options' : 'More options', semantics: 'More options', size: 16, flush: true, caret: !_more, onTap: () => setState(() => _more = !_more)),
              ),
            ),
          ),
        ],
        TkQuiet('This link works once, until ${clock(widget.view.expiresAt)}.'),
      ],
    );
  }

  Future<void> _copy(ConnectionWebhook h) async {
    await Clipboard.setData(ClipboardData(text: h.url));
    if (mounted) setState(() => _copied.add(h.trigger));
  }

  /// Connect.tsx Connected, with MadeWebhooks.
  Widget _connected(ConnectWithKeyResponse done) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final hooks = done.webhooks ?? const <ConnectionWebhook>[];
    final service = done.connected;
    final one = hooks.length == 1;
    return TkMiddleSheet(
      icon: 'b-check',
      title: '$service is connected',
      line: '$service is connected to ${done.business}. Taskiem has told your chat, and carries on there.',
      footer: TkCta(label: 'Done', waits: false, onTap: () => Navigator.of(context).pop(true)),
      children: [
        if (hooks.isNotEmpty) ...[
          const SizedBox(height: 18),
          // What to do now as a warning, each address under it.
          TkCallout(
            leading: TkSquare('b-copy', color: look.orange),
            title: 'Copy ${one ? 'this address' : 'these addresses'} now',
            sub: 'Paste ${one ? 'it' : 'each'} into $service. ${one ? 'It is' : 'They are'} shown only once.',
            color: look.orange,
          ),
          for (final h in hooks) ...[
            const SizedBox(height: 14),
            tkOnLine(
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('${h.title}: ${h.where}', style: tkText(size: 14.5, lineHeight: 1.4, color: t.muted)),
                  const SizedBox(height: 5),
                  SelectableText(h.url, style: tkText(size: 16.5, weight: 600, lineHeight: 1.4, color: t.text)),
                  const SizedBox(height: 10),
                  const TkOpenLine(),
                  TkInWords(
                    label: _copied.contains(h.trigger) ? 'Copied' : 'Copy the address',
                    icon: _copied.contains(h.trigger) ? 'b-check' : 'b-copy',
                    worded: true,
                    size: 16,
                    flush: true,
                    room: const EdgeInsets.symmetric(vertical: 11),
                    onTap: () => _copy(h),
                  ),
                ],
              ),
            ),
          ],
        ],
      ],
    );
  }
}
