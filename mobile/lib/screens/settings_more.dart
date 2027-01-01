// The rest of the app's settings (docs/spec/mobile-app.md §3.6), as the web
// has them under Account and Settings (web/src/pages/Account.tsx,
// Settings.tsx ChatToolsSwitch): who you are and your email (Add your email
// for an account made in a chat), the app lock, the chat tools switch for
// owners and admins, and the chats you have linked (WhatsApp by a code sent
// to it, with the approval PIN; Telegram by its one-time link; Slack by the
// Confirm sent there). What changes a way in asks for your authenticator
// code (or your password, when there is no stronger way); a passkey comes
// with M4.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart';
import '../app/lock.dart';
import '../app/prefs.dart';
import '../kit/kit.dart';
import '../kit/modal.dart';
import '../chat/groups.dart' show askSure;
import '../app/phone.dart' show showPhone;
import '../chat/approve.dart' show TkTextBox;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/forms.dart' show TkSwitch;
import '../kit/list.dart' show TkLoading;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_settings.dart';
import '../kit/sheet.dart' show TkCta, TkKitField, TkSheet;
import '../kit/mobile.dart' show TkFormGroup, TkListRow, TkPanel, TkSection, tkPush;
import '../kit/page.dart' show TkPageScreen;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'sign_in.dart' show CodeBoxes;
import 'you_pin.dart' show PinScreen, pinWhen;

/// A settings page of its own (docs/spec/mobile-app-look.md, "Settings"):
/// the app's head with Back to Settings, its cards on the ground. A card
/// titled as the page shows no title of its own.
class SettingsPage extends StatelessWidget {
  const SettingsPage({super.key, required this.title, required this.children, this.backLabel = 'Back to Settings', this.description});
  final String title;
  final String backLabel;
  final List<Widget> children;

  /// What the page means, under the head's ⋯ as About this page.
  final String? description;

  @override
  Widget build(BuildContext context) => _PageTitle(
    title: title,
    child: TkPageScreen(title: title, titleSize: 26, backLabel: backLabel, description: description, children: children),
  );
}

class _PageTitle extends InheritedWidget {
  const _PageTitle({required this.title, required super.child});
  final String title;

  @override
  bool updateShouldNotify(_PageTitle old) => old.title != title;
}

/// A group of settings: its heading on the ground, then its card.
class SettingsCard extends StatelessWidget {
  const SettingsCard({super.key, required this.title, required this.children});
  final String title;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    final own = context.dependOnInheritedWidgetOfExactType<_PageTitle>()?.title == title;
    return Semantics(
      container: true,
      // Its buttons and fields each their own, not one block read out.
      explicitChildNodes: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (!own) SettingsHeading(title),
          Container(
            // Calm (21 December 2026): on the page's ground, its words lined
            // up with the page's rows, not set in a second time.
            padding: const EdgeInsets.fromLTRB(4, 8, 4, 12),
            decoration: BoxDecoration(color: TkLook.of(context).card, borderRadius: BorderRadius.circular(20)),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (var i = 0; i < children.length; i++) ...[if (i > 0 && children[i] is! SizedBox && children[i - 1] is! SizedBox) const SizedBox(height: 6), children[i]],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// A group's heading, large on the ground (`.b-sec`).
class SettingsHeading extends StatelessWidget {
  const SettingsHeading(this.title, {super.key});
  final String title;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.fromLTRB(4, 4, 4, 10),
    child: Semantics(
      header: true,
      child: Text(title, style: tkText(size: 13.5, weight: 500, lineHeight: 1.3, color: TkTheme.tokens(context).muted)),
    ),
  );
}

/// Quiet words on the ground, under a card.
class SettingsNote extends StatelessWidget {
  const SettingsNote(this.words, {super.key});
  final String words;

  @override
  Widget build(BuildContext context) =>
      Padding(padding: const EdgeInsets.symmetric(horizontal: 4), child: Text(words, style: tkText(size: 13, lineHeight: 1.4, color: TkTheme.tokens(context).muted)));
}

/// Account.tsx's words for a failure.
String _say(Object e) => e is ApiError ? e.message : (e is Offline ? 'You’re offline. Try again when you’re back online.' : 'Something went wrong. Try again.');

String _fmt(DateTime d) {
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  final l = d.toLocal();
  return '${l.day} ${months[l.month - 1]} ${l.year}';
}

// --- the proof (passkeys.ts proof, Account.tsx ProofField) ---

/// The ways the person can prove it is them (me.factors).
({bool passkey, bool totp, bool password}) factorsOf(Auth auth) {
  final f = auth.me?.factors;
  bool has(String k) => f is Map && f[k] == true;
  return (passkey: has('passkey'), totp: has('totp'), password: has('password'));
}

/// What a change to a way in asks for here: an authenticator code; a
/// password when there is no stronger way; nothing when there is none;
/// null when only a passkey would do (M4).
String? proofAsked(Auth auth) {
  final f = factorsOf(auth);
  if (f.totp) return 'totp';
  if (f.passkey) return null;
  if (f.password) return 'password';
  return '';
}

FactorProof proofOf(Auth auth, String typed) => switch (proofAsked(auth)) {
  'totp' => FactorProof(totp: typed),
  'password' => FactorProof(password: typed),
  _ => const FactorProof(),
};

/// ProofField: the box for the code or the password that shows it is them;
/// the words saying it needs a passkey when nothing else would do.
class ProofField extends StatelessWidget {
  const ProofField({super.key, required this.auth, required this.controller});
  final Auth auth;
  final TextEditingController controller;

  @override
  Widget build(BuildContext context) {
    return switch (proofAsked(auth)) {
      'totp' => TkKitField(label: 'Authenticator code', hint: _why, child: TkTextBox(key: const ValueKey('proof'), controller: controller, digits: 6)),
      'password' => TkKitField(label: 'Your password', hint: _why, child: TkTextBox(key: const ValueKey('proof'), controller: controller, secret: true)),
      null => Text('This needs your passkey. Do it on the web, where Taskiem asks for it.', style: tkText(size: 15, lineHeight: 1.42, color: TkTheme.tokens(context).muted)),
      _ => const SizedBox.shrink(),
    };
  }

  static const _why = 'To show it is you';

  /// Whether there is anything of it to show.
  static bool shows(Auth auth) => proofAsked(auth) != '';
}

/// A section that loads, acts, and says what went wrong.
abstract class _Section<W extends StatefulWidget> extends State<W> {
  bool busy = false;
  String? error;

  Future<void> run(Future<void> Function() f, {String? done}) async {
    setState(() {
      busy = true;
      error = null;
    });
    try {
      await f();
      if (done != null && mounted) showTkToast(context, done);
    } on Object catch (e) {
      error = _say(e);
    }
    if (mounted) setState(() => busy = false);
  }
}

// --- you ---

/// Who is signed in, and for an account made in a chat, Add your email.
class YouCard extends StatefulWidget {
  const YouCard({super.key, required this.auth});
  final Auth auth;

  @override
  State<YouCard> createState() => _YouCardState();
}

class _YouCardState extends _Section<YouCard> {
  final _email = TextEditingController();

  @override
  void dispose() {
    _email.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final u = widget.auth.me?.user;
    final placeholder = u?.emailPlaceholder == true;
    final me = widget.auth.me;
    final name = (u?.name ?? '').isNotEmpty ? u!.name! : 'You';
    final roles = me?.roles is List ? [for (final r in me!.roles as List) '$r'] : const <String>[];
    final who = [
      if (roles.isNotEmpty) '${roles.first[0].toUpperCase()}${roles.first.substring(1).replaceAll('_', ' ')}',
      if ((me?.tenantName ?? '').isNotEmpty) me!.tenantName!,
    ].join(' · ');
    // You at the top of Settings, as drawn: your face, name, email, and
    // your role in the business; an account made in a chat adds its email.
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkWhose(name: name, lines: [if (!placeholder && (u?.email ?? '').isNotEmpty) u!.email!, if (who.isNotEmpty) who]),
        if (placeholder) ...[
          const SizedBox(height: 16),
          TkFormGroup(
            title: 'Add your email',
            children: [
              Text(
                'Your account was made in a chat, so Taskiem cannot email you yet. Add an email to get receipts and invoices, and to sign in with it.',
                style: tkText(size: 15, lineHeight: 1.45, color: t.muted),
              ),
              TkKitField(label: 'Email', child: TkTextBox(key: const ValueKey('your-email'), controller: _email, email: true)),
              if (error != null) TkErrorBox(error!),
              TkCta(
                label: busy ? 'Sending…' : 'Send the link',
                onTap: busy
                    ? null
                    : () => run(() async {
                        await widget.auth.api.addEmail(body: AddEmailRequest(email: _email.text.trim()));
                        _email.clear();
                      }, done: 'A link is on its way: open it to confirm'),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

// --- the lock ---

/// The lock set to [after] (null: off), made with the phone's own unlock;
/// what stopped it, if anything stopped it.
Future<String?> chooseLock(Prefs prefs, Unlocker? u, Duration? after) async {
  if (after == prefs.lockAfter) return null;
  if (u != null) {
    final has = await u.available();
    if (!has && after != null) return 'Set a screen lock on this phone first: a fingerprint, face or PIN.';
    if (has && !await stepOut(u.unlock)) return null;
  }
  await prefs.setLockAfter(after);
  return null;
}

/// The app lock, as WhatsApp's: off until turned on, then locking at once,
/// after a minute or after half an hour away. Every change is made with the
/// phone's own unlock (a phone left on a counter cannot be made to open
/// freely, and turning it on proves the phone has a lock to ask for).
Future<void> showAppLock(BuildContext context, Prefs prefs, Unlocker? unlocker) =>
    showTkOpenSheet<void>(context, (_) => _LockSheet(prefs: prefs, unlocker: unlocker));

class _LockSheet extends StatefulWidget {
  const _LockSheet({required this.prefs, this.unlocker});
  final Prefs prefs;
  final Unlocker? unlocker;

  @override
  State<_LockSheet> createState() => _LockSheetState();
}

class _LockSheetState extends State<_LockSheet> {
  String? _error;

  Future<void> _choose(Duration? after) async {
    final why = await chooseLock(widget.prefs, widget.unlocker, after);
    if (mounted) setState(() => _error = why);
  }

  @override
  Widget build(BuildContext context) {
    final prefs = widget.prefs;
    // A choice of one: rows with a tick, as WhatsApp's (never a radio).
    TkPickRow row(String label, Duration? after) => TkPickRow(title: label, on: prefs.lockAfter == after, onTap: () => _choose(after));
    return ListenableBuilder(
      listenable: prefs,
      builder: (context, _) => TkSheet(
        title: 'App lock',
        crumb: 'This phone',
        fit: true,
        body: ListView(
          shrinkWrap: true,
          padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
          children: [
            TkPanel(inset: 12, children: [row('Off', null), for (final d in lockTimes) row(lockTimeLabel(d), d)]),
            const SizedBox(height: 16),
            if (_error != null) ...[
              TkCallout(leading: TkSquare('b-alert', color: TkLook.of(context).red), title: 'This phone has no lock of its own', sub: _error, subLines: 4, color: TkLook.of(context).orange),
            ] else
              TkQuiet(
                prefs.lock
                    ? 'When Taskiem opens, and when you come back to it ${prefs.lockAfter == Duration.zero ? 'from another app' : 'after ${lockTimeLabel(prefs.lockAfter!).substring(6)} away'}. Picking a photo or a file does not lock it.'
                    : 'Taskiem opens without asking.',
              ),
          ],
        ),
      ),
    );
  }
}

// --- chat tools ---

/// Settings.tsx ChatToolsSwitch: owners and admins turn chat tools on for
/// everyone.
/// What chat tools do, under Settings' ⋯ as About this page.
const chatToolsWords =
    'On WhatsApp, Telegram, Slack and in your Taskiem chat, a message naming linked businesses goes straight to them. Write @Taskiem to ask Taskiem instead. Everyone in the business gets the same.';

/// For everyone here: chat tools, which owners and admins turn on for all,
/// and reading photos with AI (I3; GET/PUT /v1/settings/ai-photo-reading),
/// which an owner does: a photo the phone cannot read (handwriting) is then
/// sent to Taskiem's AI. Shown where this Taskiem can do it ([ai] read by
/// the page). Who cannot change one reads how it stands, in words.
class EveryoneSection extends StatefulWidget {
  const EveryoneSection({super.key, required this.auth, this.ai});
  final Auth auth;
  final AIPhotoReading? ai;

  @override
  State<EveryoneSection> createState() => _EveryoneSectionState();
}

class _EveryoneSectionState extends _Section<EveryoneSection> {
  bool? _tools;
  late bool _ai = widget.ai?.aiPhotoReading ?? false;
  bool _aiBusy = false;

  bool get _owner => (widget.auth.me?.roles as List?)?.contains('owner') ?? false;
  bool get _manages => widget.auth.can('member.manage');

  @override
  void initState() {
    super.initState();
    widget.auth.api.getChatTools().then(
      (v) {
        if (mounted) setState(() => _tools = v.chatTools);
      },
      onError: (Object e) {
        // Who cannot change it is shown nothing of it, not a fault.
        if (mounted && _manages) setState(() => error = _say(e));
      },
    );
  }

  @override
  void didUpdateWidget(EveryoneSection old) {
    super.didUpdateWidget(old);
    final now = widget.ai?.aiPhotoReading;
    if (!_aiBusy && now != null && old.ai?.aiPhotoReading != now) _ai = now;
  }

  void _flipTools() {
    if (_tools == null || busy) return;
    final next = !(_tools ?? false);
    // What was just chosen shows at once; taken back if refused.
    setState(() => _tools = next);
    run(() async {
      try {
        await widget.auth.api.putChatTools(body: PutChatToolsRequest(chatTools: next));
      } on Object {
        _tools = !next;
        rethrow;
      }
    }, done: 'Saved');
  }

  /// What was chosen shows at once; taken back, and said, if refused.
  Future<void> _flipAI() async {
    if (_aiBusy || !_owner) return;
    final next = !_ai;
    setState(() => (_ai = next, _aiBusy = true));
    try {
      final s = await widget.auth.api.putAIPhotoReading(body: PutAIPhotoReadingRequest(aiPhotoReading: next));
      if (!mounted) return;
      setState(() => _ai = s.aiPhotoReading);
      showTkToast(context, 'Saved');
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _ai = !next);
      showTkToast(context, _say(e), error: true);
    } finally {
      if (mounted) setState(() => _aiBusy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final tools = _tools;
    final mayTools = _manages && tools != null && !busy;
    final mayAI = _owner && !_aiBusy;
    final ai = widget.ai?.available ?? false;
    if (!_manages && tools == null && !ai) return const SizedBox.shrink();
    Widget stands(bool on) => TkEndWords(on ? 'On' : 'Off');
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSection(
          title: 'For everyone here',
          inset: 56,
          lead: _manages ? null : const Padding(padding: EdgeInsets.only(bottom: 4), child: TkQuiet('Set by those who manage the business.')),
          children: [
            if (_manages || tools != null)
              TkListRow(
                title: 'Chat tools',
                sub: 'Name a business to message it',
                icon: 'b-tools',
                square: look.red,
                trailing: _manages ? TkSwitch(label: 'Name a business to message it', on: tools ?? false, onChanged: mayTools ? (_) => _flipTools() : null) : stands(tools!),
                onTap: mayTools ? _flipTools : null,
              ),
            if (ai)
              TkListRow(
                title: 'Read handwriting with AI',
                sub: _owner ? 'Photos this phone cannot read' : 'Only an owner can change this',
                icon: 'b-file',
                square: look.violet,
                trailing: _owner ? TkSwitch(label: 'Read handwriting with AI', on: _ai, onChanged: mayAI ? (_) => unawaited(_flipAI()) : null) : stands(_ai),
                onTap: mayAI ? () => unawaited(_flipAI()) : null,
              ),
          ],
        ),
        if (error != null) ...[const SizedBox(height: 10), TkErrorBox(error!)],
        // What chat tools do is said under Settings' ⋯, About this page
        // (chatToolsWords; the review, 22 December 2026).
        if (ai) ...[
          const SizedBox(height: 10),
          const TkQuiet(
            'A photo a phone cannot read, like handwriting, is sent to Taskiem’s AI to read, unless this is off. The photo is not kept, and its words go back only to whoever asked. It uses this month’s AI allowance. Only owners can change it.',
          ),
        ],
      ],
    );
  }
}

// --- your chats ---

/// What a link that has rested says: quiet too long, it acts for no one
/// until linked again.
String _rests(String what) => 'This $what has been quiet a long time, so it acts for no one until you link it again.';

/// A chat's page while it is read, or when it could not be.
Widget _waits(String title, String? error) => TkPageScreen(title: title, backLabel: 'Back to Settings', children: [error == null ? const TkLoading() : TkErrorBox(error)]);

/// A chat's page from You's Settings: linked, with Unlink; or the steps to
/// link it, which are done there and end with a Yes here.
Widget _youChat({
  required String name,
  required String icon,
  required String? who,
  required String? since,
  required bool rests,
  required String word,
  required ({Uri? open, String title, String line}) steps,
  required String? error,
  required VoidCallback? onUnlink,
}) => TkPageScreen(
  title: name,
  backLabel: 'Back to Settings',
  hero: who == null
      ? null
      : TkPineLinked(
          icon: icon,
          state: rests ? 'Resting' : 'Linked',
          ink: rests ? TkPine.late : null,
          end: since == null ? '' : 'since $since',
          figure: who,
          line: rests ? 'It has been quiet a long time, so it acts for no one. Unlink it, then link it again.' : 'Write “$word” there to use your apps.',
        ),
  children: [
    if (who == null) ...[
      TkPageSays('Your apps, in $name too', line: 'Check a balance, or pay a company you use, without leaving $name.'),
      Padding(
        padding: const EdgeInsets.only(top: 8),
        child: TkStepsDown([
          (
            title: steps.title,
            line: steps.line,
            end: null,
            done: false,
            body: steps.open == null ? const [] : [const SizedBox(height: 14), TkCta(label: 'Open $name', waits: false, onTap: () => openOutside(steps.open!))],
          ),
          (title: 'Say Yes here', line: 'We ask in your Taskiem chat if it is you', end: null, done: false, body: const []),
        ]),
      ),
    ],
    if (error != null) TkErrorBox(error),
    if (who != null)
      TkSection(
        title: 'This link',
        inset: 56,
        children: [TkListRow(title: 'Unlink', icon: 'b-x', danger: true, semanticsLabel: 'Unlink $name', onTap: onUnlink)],
      ),
  ],
);

/// You's Settings: WhatsApp and Telegram, where this Taskiem has them.
class YouChatsSection extends StatefulWidget {
  const YouChatsSection({super.key, required this.auth});
  final Auth auth;

  @override
  State<YouChatsSection> createState() => _YouChatsSectionState();
}

class _YouChatsSectionState extends State<YouChatsSection> {
  WhatsAppBinding? _wa;
  TelegramLink? _tg;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    // One this Taskiem has not, or that could not be read, is not shown.
    try {
      final b = await widget.auth.api.getWhatsApp();
      if (mounted) setState(() => _wa = b);
    } on Object {
      // Not shown.
    }
    try {
      final b = await widget.auth.api.getTelegram();
      if (mounted) setState(() => _tg = b);
    } on Object {
      // Not shown.
    }
  }

  Future<void> _open(Widget page) async {
    await tkPush<void>(context, page);
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    Widget stands(bool linked, bool rests) => rests
        ? TkEndWords('Resting', ink: look.orangeInk)
        : linked
        ? TkEndWords('Linked', ink: look.accent)
        : const TkEndWords('Not linked');
    final wa = _wa?.enabled == true ? _wa : null;
    final tg = _tg?.enabled == true ? _tg : null;
    if (wa == null && tg == null) return const SizedBox.shrink();
    return TkSection(
      title: 'Your apps from',
      inset: 56,
      children: [
        if (wa != null)
          TkListRow(
            title: 'WhatsApp',
            icon: 'b-whatsapp',
            trailing: stands(wa.number is String, wa.number is String && wa.dormant == true),
            onTap: () => _open(WhatsAppPage(auth: widget.auth, you: true)),
          ),
        if (tg != null)
          TkListRow(
            title: 'Telegram',
            icon: 'b-telegram',
            trailing: stands(tg.linked, tg.linked && tg.dormant == true),
            onTap: () => _open(TelegramPage(auth: widget.auth, you: true)),
          ),
      ],
    );
  }
}

/// Account.tsx WhatsApp: the number linked by a code sent to it, and the
/// person's PIN, which approves there.
class WhatsAppPage extends StatefulWidget {
  const WhatsAppPage({super.key, required this.auth, this.you = false});
  final Auth auth;

  /// From You's Settings: for the person's own apps, linked by writing to
  /// Taskiem and a Yes in the Taskiem chat.
  final bool you;

  @override
  State<WhatsAppPage> createState() => _WhatsAppPageState();
}

class _WhatsAppPageState extends _Section<WhatsAppPage> {
  WhatsAppBinding? _b;
  // A code sent just now; asked for another in its place.
  bool _sent = false;
  bool _anew = false;
  // Linking another number: opened when asked for.
  bool _another = false;
  final _number = TextEditingController();
  final _code = TextEditingController();
  final _proof = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    for (final c in [_number, _code, _proof]) {
      c.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final b = await widget.auth.api.getWhatsApp();
      if (mounted) setState(() => _b = b);
    } on Object catch (e) {
      if (mounted) setState(() => error = _say(e));
    }
  }

  Future<void> _unlink() async {
    final placeholder = RegExp(r'^owner\+.*@phone\.taskiem\.invalid$').hasMatch(widget.auth.me?.user?.email ?? '');
    final yes = await askSure(
      context,
      title: 'Unlink this number?',
      body: placeholder
          ? 'Your account was made in a chat: its sign-in name comes from this number and is released with it. Add your email first, so you can still sign in.'
          : (widget.you ? 'Your PIN goes with it: set it again after.' : null),
      ok: 'Unlink',
      danger: true,
      icon: 'b-whatsapp',
      cancel: 'Keep it',
    );
    if (yes) {
      await run(() async {
        await widget.auth.api.unbindWhatsApp();
        await _load();
      }, done: 'WhatsApp unlinked');
    }
  }

  Future<void> _send() => run(() async {
    final p = proofOf(widget.auth, _proof.text);
    await widget.auth.api.startWhatsAppBinding(
      body: WhatsAppBindRequest(number: _number.text.trim(), totp: p.totp, password: p.password),
    );
    _proof.clear();
    _code.clear();
    _sent = true;
    _anew = false;
    await _load();
  }, done: 'Code sent');

  Future<void> _verify() => run(() async {
    await widget.auth.api.verifyWhatsAppBinding(body: WhatsAppVerifyRequest(code: _code.text));
    _code.clear();
    _number.clear();
    _sent = false;
    _another = false;
    await _load();
  }, done: 'WhatsApp linked');

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final b = _b;
    if (b == null || !b.enabled) return _waits('WhatsApp', error);
    final number = b.number is String ? b.number as String : null;
    final rests = b.dormant == true;
    if (widget.you) {
      final to = (b.platformNumber ?? '').replaceAll(RegExp(r'\D'), '');
      return _youChat(
        name: 'WhatsApp',
        word: 'apps',
        icon: 'b-whatsapp',
        who: number == null ? null : showPhone(number),
        since: b.verifiedAt is String ? _fmt(DateTime.parse(b.verifiedAt as String)) : null,
        rests: rests,
        steps: (
          open: to.isEmpty ? null : Uri.parse('https://wa.me/$to?text=apps'),
          title: 'Write “apps” to Taskiem',
          line: 'On WhatsApp${b.platformNumber != null ? ', ${b.platformNumber}' : ''}, from the number on your account',
        ),
        error: error,
        onUnlink: busy ? null : _unlink,
      );
    }
    final what = 'Approve requests, check what ran and start workflows by chat${b.platformNumber != null ? ' with Taskiem’s number ${b.platformNumber}' : ''}.';
    const roles = 'Your roles and approval policies apply exactly as here; some approvals still ask for your passkey or authenticator code.';
    final linking = number == null || _another || b.pending != null || _sent;
    return TkPageScreen(
      title: 'WhatsApp',
      backLabel: 'Back to Settings',
      hero: number == null
          ? null
          : TkPineLinked(
              icon: 'b-whatsapp',
              state: rests ? 'Resting' : 'Linked',
              ink: rests ? TkPine.late : null,
              end: b.verifiedAt is String ? '${rests ? 'linked ' : ''}since ${_fmt(DateTime.parse(b.verifiedAt as String))}' : '',
              // The number in groups (+234 803 123 9001).
              figure: showPhone(number),
              line: rests ? _rests('number') : what,
            ),
      children: [
        if (number == null) TkPageSays('Work from your WhatsApp', line: '$what $roles'),
        if (number != null && b.flows) _pin(context, b.pin),
        if (linking) _link(context, b, number),
        if (error != null) TkErrorBox(error!),
        if (number != null) ...[
          TkSection(
            title: 'This link',
            inset: 56,
            children: [
              if (!linking)
                TkListRow(
                  title: rests ? 'Link it again' : 'Link another number',
                  sub: rests ? 'With a new code' : 'In place of this one',
                  icon: 'b-plus',
                  trailing: const TkGoes(),
                  onTap: () => setState(() => _another = true),
                ),
              TkListRow(title: 'Unlink', icon: 'b-x', danger: true, semanticsLabel: 'Unlink $number', onTap: busy ? null : _unlink),
            ],
          ),
          TkQuiet(rests ? '$what $roles' : roles),
        ],
      ],
    );
  }

  /// The number and what shows it is them, then the code sent to it.
  Widget _link(BuildContext context, WhatsAppBinding b, String? linked) {
    final code = (b.pending != null || _sent) && !_anew;
    return TkFormGroup(
      title: code ? 'The code we sent' : (linked != null ? 'Link another number' : null),
      children: code
          ? [
              CodeBoxes(key: const ValueKey('whatsapp-code'), controller: _code, lined: true, onSubmitted: (_) => busy || _code.text.length != 6 ? null : _verify()),
              Text(
                'Sent to ${b.pending == null ? 'your number' : showPhone(b.pending!.number)} on WhatsApp. Type it here, or send the code back to Taskiem in WhatsApp. It works for 10 minutes.',
                style: tkText(size: 15, lineHeight: 1.45, color: TkTheme.tokens(context).muted),
              ),
              ListenableBuilder(
                listenable: _code,
                builder: (context, _) => TkCta(label: 'Link', onTap: busy || _code.text.length != 6 ? null : _verify),
              ),
              Center(
                child: TkInWords(
                  label: 'Send a new code',
                  size: 15.5,
                  room: const EdgeInsets.fromLTRB(16, 4, 20, 10),
                  onTap: busy ? null : () => setState(() => (_anew = true, error = null, _number.text = _number.text.isEmpty ? (b.pending?.number ?? '') : _number.text)),
                ),
              ),
            ]
          : [
              TkKitField(
                label: 'Your WhatsApp number',
                hint: 'With the country code, e.g. +2348012345678',
                child: TkTextBox(key: const ValueKey('whatsapp-number'), controller: _number, phone: true),
              ),
              if (ProofField.shows(widget.auth)) ProofField(auth: widget.auth, controller: _proof),
              TkCta(label: 'Send a code', onTap: busy || proofAsked(widget.auth) == null ? null : _send),
              // A new one asked for, and the first one came after all.
              if (_anew)
                Center(
                  child: TkInWords(
                    label: 'I have a code',
                    size: 15.5,
                    room: const EdgeInsets.fromLTRB(16, 4, 20, 10),
                    onTap: busy ? null : () => setState(() => (_anew = false, error = null)),
                  ),
                ),
            ],
    );
  }

  /// The PIN for approving here is the person's one PIN: its own page
  /// (you_pin.dart), shared with paying and the sign-up step.
  Widget _pin(BuildContext context, WhatsAppPin pin) {
    final now = DateTime.now();
    final locked = pin.lockedUntil != null && pin.lockedUntil!.isAfter(now) ? pin.lockedUntil : null;
    return TkSection(
      title: 'Your PIN',
      inset: 56,
      children: [
        TkListRow(
          title: locked != null ? 'Locked until ${pinWhen(locked, now)}' : (pin.set ? 'Your PIN is set' : 'Set your PIN'),
          titleLines: 2,
          sub: locked != null ? 'Too many wrong tries. Approve in the app until then.' : (pin.set ? 'Approves here, and pays small amounts' : 'To approve here, and pay small amounts'),
          icon: 'b-lock',
          trailing: locked != null ? TkEndWords('Locked', ink: TkLook.of(context).orangeInk) : const TkGoes(),
          onTap: () async {
            await tkPush<void>(context, PinScreen(auth: widget.auth, backLabel: 'Back to WhatsApp'));
            if (mounted) await _load();
          },
        ),
      ],
    );
  }
}

/// Account.tsx Telegram: a one-time t.me link opens the bot, and the
/// Telegram account that opens it is linked.
class TelegramPage extends StatefulWidget {
  const TelegramPage({super.key, required this.auth, this.you = false});
  final Auth auth;

  /// As [WhatsAppPage.you].
  final bool you;

  @override
  State<TelegramPage> createState() => _TelegramPageState();
}

class _TelegramPageState extends _Section<TelegramPage> {
  TelegramLink? _b;
  Uri? _link;
  // Linking another account, or the one that rested: when asked for.
  bool _another = false;
  final _proof = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _proof.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final b = await widget.auth.api.getTelegram();
      if (mounted) setState(() => _b = b);
    } on Object catch (e) {
      if (mounted) setState(() => error = _say(e));
    }
  }

  Future<void> _start() => run(() async {
    final p = proofOf(widget.auth, _proof.text);
    final r = await widget.auth.api.startTelegramLink(body: FactorProof(totp: p.totp, password: p.password));
    _proof.clear();
    _link = Uri.tryParse(r.url);
  });

  Future<void> _unlink() async {
    final placeholder = RegExp(r'^owner\+.*@telegram\.taskiem\.invalid$').hasMatch(widget.auth.me?.user?.email ?? '');
    final yes = await askSure(
      context,
      title: 'Unlink Telegram?',
      body: placeholder
          ? 'Your account was made in a chat: its sign-in name comes from this Telegram account and is released with it. Add your email first, so you can still sign in.'
          : null,
      ok: 'Unlink',
      danger: true,
      icon: 'b-telegram',
      cancel: 'Keep it',
    );
    if (yes) {
      await run(() async {
        await widget.auth.api.unlinkTelegram();
        _link = null;
        _another = false;
        await _load();
      }, done: 'Telegram unlinked');
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final b = _b;
    if (b == null || !b.enabled) return _waits('Telegram', error);
    if (widget.you) {
      return _youChat(
        name: 'Telegram',
        word: '/apps',
        icon: 'b-telegram',
        who: !b.linked ? null : ((b.username ?? '').isNotEmpty ? '@${b.username}' : 'Your Telegram account'),
        since: b.verifiedAt != null ? _fmt(b.verifiedAt!) : null,
        rests: b.dormant == true,
        steps: (
          open: (b.botUsername ?? '').isEmpty ? null : Uri.parse('https://t.me/${b.botUsername}'),
          title: 'Share your number with Taskiem',
          line: 'On Telegram${b.botUsername != null ? ', with @${b.botUsername}' : ''}',
        ),
        error: error,
        onUnlink: busy ? null : _unlink,
      );
    }
    final what = 'Approve requests and run workflows from Telegram${b.botUsername != null ? ' with @${b.botUsername}' : ''}.';
    const roles = 'Your roles and approval rules apply as here; some approvals still ask for your passkey or code.';
    final rests = b.dormant == true;
    final linking = !b.linked || _another || _link != null;
    return TkPageScreen(
      title: 'Telegram',
      backLabel: 'Back to Settings',
      hero: !b.linked
          ? null
          : TkPineLinked(
              icon: 'b-telegram',
              state: rests ? 'Resting' : 'Linked',
              ink: rests ? TkPine.late : null,
              end: b.verifiedAt != null ? '${rests ? 'linked ' : ''}since ${_fmt(b.verifiedAt!)}' : '',
              figure: (b.username ?? '').isNotEmpty ? '@${b.username}' : 'Your Telegram account',
              line: rests ? _rests('account') : what,
            ),
      children: [
        if (!b.linked) TkQuiet('$what $roles'),
        if (linking) _steps(context, b),
        if (error != null) TkErrorBox(error!),
        if (b.linked) ...[
          TkSection(
            title: 'This link',
            inset: 56,
            children: [
              if (!linking)
                TkListRow(
                  title: rests ? 'Link again' : 'Link another account instead',
                  titleLines: 2,
                  sub: 'Your code or password first',
                  icon: 'b-swap',
                  trailing: const TkGoes(),
                  onTap: () => setState(() => _another = true),
                ),
              TkListRow(title: 'Unlink', icon: 'b-x', danger: true, semanticsLabel: 'Unlink Telegram', onTap: busy ? null : _unlink),
            ],
          ),
          TkQuiet(rests ? '$what $roles' : roles),
        ],
      ],
    );
  }

  /// As drawn: the steps in order, numbered; the one button under the step
  /// it is at.
  Widget _steps(BuildContext context, TelegramLink b) {
    final link = _link;
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: TkStepsDown([
        (
          title: 'Show it is you',
          line: '',
          end: null,
          done: link != null,
          body: link != null
              ? [TkWordsLine(TkInWords(label: 'Get a new link', size: 15, flush: true, onTap: busy ? null : () => setState(() => _link = null)), top: 6)]
              : [
                  if (ProofField.shows(widget.auth)) ...[const SizedBox(height: 14), ProofField(auth: widget.auth, controller: _proof)],
                  const SizedBox(height: 16),
                  TkCta(label: b.dormant == true ? 'Link again' : (b.linked ? 'Link another account' : 'Link Telegram'), onTap: busy || proofAsked(widget.auth) == null ? null : _start),
                ],
        ),
        (
          title: 'Open Telegram',
          line: b.botUsername != null ? 'Chat with @${b.botUsername}' : 'Chat with Taskiem',
          end: null,
          done: false,
          body: link == null ? const [] : [const SizedBox(height: 14), TkCta(label: 'Open', semantics: 'Open Telegram', waits: false, onTap: () => openOutside(link))],
        ),
        (
          title: 'Press Start',
          line: 'The link works once, for 10 minutes',
          end: link == null
              ? null
              : TkInWords(
                  label: 'Done',
                  size: 15,
                  onTap: busy
                      ? null
                      : () => run(() async {
                          await _load();
                          _link = null;
                          _another = false;
                        }),
                ),
          done: false,
          body: const [],
        ),
      ]),
    );
  }
}

/// Account.tsx Slack: Taskiem finds the person in the business's workspace
/// by email and sends a Confirm button there.
class SlackPage extends StatefulWidget {
  const SlackPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<SlackPage> createState() => _SlackPageState();
}

class _SlackPageState extends _Section<SlackPage> {
  SlackLink? _b;
  final _proof = TextEditingController();

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _proof.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final b = await widget.auth.api.getSlack();
      if (mounted) setState(() => _b = b);
    } on Object catch (e) {
      if (mounted) setState(() => error = _say(e));
    }
  }

  Future<void> _start() => run(() async {
    final p = proofOf(widget.auth, _proof.text);
    await widget.auth.api.startSlackLink(body: FactorProof(totp: p.totp, password: p.password));
    _proof.clear();
    await _load();
  });

  Future<void> _unlink() async {
    if (await askSure(context, title: 'Unlink Slack?', ok: 'Unlink', danger: true, icon: 'link', cancel: 'Keep it')) {
      await run(() async {
        await widget.auth.api.unlinkSlack();
        await _load();
      }, done: 'Slack unlinked');
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final b = _b;
    if (b == null || !b.enabled) return _waits('Slack', error);
    const what = 'Approve requests in Slack, from your business’s Slack app.';
    const roles = 'Your roles and approval rules apply as here; some approvals still ask for your passkey or code.';
    final go = busy || proofAsked(widget.auth) == null ? null : _start;
    return TkPageScreen(
      title: 'Slack',
      backLabel: 'Back to Settings',
      hero: !b.linked
          ? null
          : TkPineLinked(icon: 'b-hash', state: 'Linked', end: b.verifiedAt != null ? 'since ${_fmt(b.verifiedAt!)}' : '', figure: 'In your workspace', line: what),
      children: [
        if (b.linked) ...[
          if (error != null) TkErrorBox(error!),
          TkSection(
            title: 'This link',
            inset: 56,
            children: [TkListRow(title: 'Unlink', icon: 'b-x', danger: true, semanticsLabel: 'Unlink Slack', onTap: busy ? null : _unlink)],
          ),
          const TkQuiet(roles),
        ] else ...[
          const TkQuiet('$what $roles'),
          Padding(
            padding: const EdgeInsets.only(top: 8),
            child: TkStepsDown([
              (
                title: 'Show it is you',
                line: '',
                end: null,
                done: b.pending,
                body: [
                  if (ProofField.shows(widget.auth)) ...[const SizedBox(height: 14), ProofField(auth: widget.auth, controller: _proof)],
                  if (b.pending)
                    TkWordsLine(TkInWords(label: 'Send the Confirm again', size: 15, flush: true, onTap: go), top: 14)
                  else ...[
                    const SizedBox(height: 16),
                    TkCta(label: 'Link Slack', onTap: go),
                  ],
                ],
              ),
              (
                title: 'Press Confirm in Slack',
                line: 'Open Slack, then press Confirm in the message from your business’s app',
                end: null,
                done: false,
                body: b.pending ? [const SizedBox(height: 16), TkCta(label: 'I pressed it', waits: false, onTap: busy ? null : () => run(_load))] : const [],
              ),
            ]),
          ),
          if (error != null) TkErrorBox(error!),
        ],
      ],
    );
  }
}
