// Signed in: the app's own settings (docs/spec/mobile-app.md §3.6) with Your
// phones (§5.2). Until the chat comes (M3) this is the screen the app opens
// on; then it moves behind the chat's menu.

import '../chat/help.dart' show HelpScreen;
import '../chat/support_access.dart' show SupportAccessScreen, answersSupportAccess;
import '../chat/ratings_page.dart' show RatingsPage;
import '../chat/chat_link_page.dart' show ChatLinkPage;
import '../chat/discover_settings.dart' show DiscoverSettingsPage;
import '../chat/saved_accounts.dart' show SavedAccountsPage;
import '../chat/order_notices.dart' show OrderNoticesSection, readOrderNotices;
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/lock.dart';
import '../app/notify.dart';
import '../app/passkey.dart';
import '../app/phone.dart' show showPhone;
import '../app/prefs.dart';
import '../chat/pick_problem.dart' show openPhoneSettings;
import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart' show TkCallout, TkFace, TkSquare;
import '../kit/open.dart';
import '../chat/groups.dart' show askSure;
import '../kit/open_money.dart' show TkGoes, TkQuiet, showTkOpenSheet;
import '../kit/open_settings.dart';
import '../kit/sheet.dart' show TkCta, TkSheet;
import '../kit/page.dart' show TkPageScreen;
import '../kit/kit.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/forms.dart' show TkSwitch, errorWords;
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'settings_more.dart';
import 'sign_in_way.dart' show SignInWayCallout, SignInWayScreen, needsSignInWay;
import 'switcher.dart' show lockWords, showSwitcher;
import 'you_fingerprint.dart' show FingerprintScreen;
import 'you.dart' show ChangeNumberScreen;
import 'you_pin.dart' show PinScreen;
import '../voice/voice_settings.dart' show VoiceLanguagesPage, VoiceSettingsPage;
import '../voice/voice_sign_out.dart' show signOutAsking;

class SignedInScreen extends StatefulWidget {
  const SignedInScreen({super.key, required this.auth, this.prefs, this.unlocker, this.notify});
  final Auth auth;
  final Prefs? prefs;

  /// Notifications on this phone; none where the app has none.
  final PhoneNotifications? notify;

  /// The phone's own unlock: turning the app lock off asks for it.
  final Unlocker? unlocker;

  @override
  State<SignedInScreen> createState() => _SignedInScreenState();
}

class _SignedInScreenState extends State<SignedInScreen> {
  List<Phone>? _phones;
  List<BusinessEntry> _businesses = const [];
  String? _error;
  // Each read on its own; one the server has off, or that failed, is not shown.
  WhatsAppBinding? _wa;
  TelegramLink? _tg;
  SlackLink? _slack;
  List<Map<String, dynamic>>? _keys;
  AIPhotoReading? _aiPhoto;

  /// How the person hears of orders; null for those who do not work them.
  String? _orderNotices;

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// Your phones and Your businesses, each on its own: one failing leaves
  /// the other shown.
  Future<void> _load() async {
    await Future.wait([
      _try(() async {
        final r = await widget.auth.api.listDevices();
        if (mounted) setState(() => _phones = r.devices);
      }),
      _try(() async {
        final b = await widget.auth.api.listBusinesses();
        if (mounted) setState(() => _businesses = b.businesses);
      }),
      _quiet(() async {
        final w = await widget.auth.api.getWhatsApp();
        if (mounted) setState(() => _wa = w);
      }),
      _quiet(() async {
        final g = await widget.auth.api.getTelegram();
        if (mounted) setState(() => _tg = g);
      }),
      _quiet(() async {
        final k = await widget.auth.api.getSlack();
        if (mounted) setState(() => _slack = k);
      }),
      _quiet(() async {
        final r = (await widget.auth.transport.send('GET', '/v1/me/passkeys') as Map)['passkeys'] as List;
        if (mounted) setState(() => _keys = [for (final k in r) (k as Map).cast<String, dynamic>()]);
      }),
      _quiet(() async {
        final m = await readOrderNotices(widget.auth);
        if (mounted) setState(() => _orderNotices = m);
      }),
      if (!widget.auth.personal)
        _quiet(() async {
          final a = await widget.auth.api.getAIPhotoReading();
          if (mounted) setState(() => _aiPhoto = a);
        }),
    ]);
  }

  /// A row's own read: failing, the row is not shown (its page says why).
  Future<void> _quiet(Future<void> Function() f) async {
    try {
      await f();
    } on Object {
      // Off on this server, or offline.
    }
  }

  /// Runs [f], its failure said in the error box, never lost.
  Future<void> _try(Future<void> Function() f) async {
    try {
      await f();
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.message);
    } on Offline {
      if (mounted) {
        setState(() => _error = 'You’re offline. This shows when you’re back online.');
      }
    } catch (_) {
      if (mounted) setState(() => _error = 'Something went wrong. Try again.');
    }
  }

  /// Into a business through the switcher, which asks first for what a
  /// locked one needs (taskiem-for-everyone §5.4, §6); back, read again.
  Future<void> _switch(BusinessEntry? b) async {
    await showSwitcher(context, widget.auth, open: b);
    if (mounted) await _load();
  }

  /// The lock's switch: on locks at once, off turns it off; a phone
  /// without a lock of its own is told.
  Future<void> _lock(Prefs prefs, bool on) async {
    final why = await chooseLock(prefs, widget.unlocker, on ? Duration.zero : null);
    if (why != null && mounted) showTkToast(context, why, error: true);
  }

  /// A page of its own, slid in; back, what it changed is read again.
  Future<void> _open(Widget page) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
    if (mounted) await _load();
  }

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final phones = _phones;
    final prefs = widget.prefs;
    final notify = widget.notify;
    final here = phones?.where((p) => p.this_ == true).firstOrNull;
    final wa = _wa;
    final tg = _tg;
    final slack = _slack;
    final waNumber = wa?.number is String ? wa!.number as String : null;
    final keys = _keys;
    String? since(Object? d) => d is String ? 'since ${_short(DateTime.parse(d))}' : (d is DateTime ? 'since ${_short(d)}' : null);
    // How a chat stands, in words at its row's end.
    Widget stands(bool linked, {bool rests = false, bool waits = false}) => rests
        ? TkEndWords('Resting', ink: look.orangeInk)
        : waits
        ? TkEndWords('Waiting', ink: look.orangeInk)
        : linked
        ? TkEndWords('Linked', ink: look.accent)
        : const TkEndWords('Not linked');
    // One list (docs/spec/mobile-app-look.md, "Settings"): you, your
    // businesses, this phone, signing in, the chats you work from and what
    // is for everyone; each that has more opens its own page.
    return TkPageScreen(
      title: 'Settings',
      backLabel: 'Back to Chats',
      // What chat tools do, where a member manager sees them.
      description: widget.auth.can('member.manage') ? chatToolsWords : null,
      children: [
        YouCard(auth: widget.auth),
        if (needsSignInWay(widget.auth)) SignInWayCallout(auth: widget.auth, backLabel: 'Back to Settings'),
        if (_error != null) TkErrorBox(_error!),
        // Every business and workflows workspace, a locked one with what it
        // needs; then You or any of them through the switcher.
        if (_businesses.isNotEmpty)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(title: 'Your businesses', children: [for (final b in _businesses) _business(b, look)]),
              Padding(
                padding: const EdgeInsets.only(left: 66),
                child: TkWordsLine(TkInWords(label: 'Switch to You or a business', size: 15, flush: true, onTap: () => _switch(null)), top: 12),
              ),
            ],
          ),
        // Follows the phone's notifications: they may still be starting.
        ListenableBuilder(
          listenable: Listenable.merge([notify]),
          builder: (context, _) => TkSection(
            title: 'This phone',
            inset: 56,
            children: [
              if (notify != null && _notifies)
                TkListRow(
                  title: 'Notifications',
                  sub: notify.noGoogle ? 'This phone cannot get them' : (!notify.isOn ? 'Off' : notify.mine == null ? 'On' : (notify.mine!.preview == false ? 'On · says only that something came' : 'On · shows what the message says')),
                  icon: 'b-bell',
                  trailing: const TkGoes(),
                  onTap: () => _open(NotificationsPage(notify: notify)),
                ),
              if (prefs != null) ...[
                ListenableBuilder(
                  listenable: prefs,
                  // A switch, as drawn: on locks at once; the row opens when
                  // it locks (at once, after a minute, after half an hour).
                  builder: (context, _) => TkListRow(
                    title: 'App lock',
                    sub: prefs.lock ? (prefs.lockAfter == Duration.zero ? 'Every time it opens' : '${lockTimeLabel(prefs.lockAfter!)} away') : 'Fingerprint, face or PIN to open',
                    icon: 'b-lock',
                    merge: false,
                    trailing: TkSwitch(label: 'App lock', on: prefs.lock, onChanged: (on) => _lock(prefs, on)),
                    onTap: () => unawaited(showAppLock(context, prefs, widget.unlocker)),
                  ),
                ),
                TkAppearanceRow(prefs: prefs),
              ],
            ],
          ),
        ),
        // How the person hears of orders (busy-day.md, phase 4): their own
        // choice, for those who work the orders.
        if (_orderNotices case final mode?) OrderNoticesSection(auth: widget.auth, mode: mode),
        // Always shown: the phone, the PIN and the fingerprint need no list loaded.
        TkSection(
          title: 'Signing in',
          inset: 56,
          children: [
            // The account's phone (§5.5): codes to sign in, and to set the
            // PIN or turn on the fingerprint; as You's Settings has it.
            Builder(
              builder: (context) {
                final phone = widget.auth.me?.user?.phone as String?;
                return TkListRow(
                  title: phone == null ? 'Add a phone' : 'Change number',
                  sub: phone == null ? 'To sign in and set your PIN with a code' : showPhone(phone),
                  icon: 'b-phone',
                  trailing: const TkGoes(),
                  onTap: () => _open(ChangeNumberScreen(auth: widget.auth)),
                );
              },
            ),
            // Typed at sign-up and never confirmed: sent again, or put right.
            if (widget.auth.me?.user case final u? when u.email != null && u.emailPlaceholder != true && u.emailVerified == false)
              TkListRow(
                title: 'Confirm your email',
                sub: '${u.email} is not confirmed yet',
                subLines: 2,
                icon: 'b-mail',
                trailing: const TkGoes(),
                onTap: () => _open(SignInWayScreen(auth: widget.auth, email: true, backLabel: 'Back to Settings')),
              ),
            if (keys != null)
              TkListRow(
                title: 'Passkeys',
                sub: keys.isEmpty ? 'None yet' : '${keys.length} · fingerprint, face or screen lock',
                icon: 'b-key',
                trailing: const TkGoes(),
                onTap: () => _open(PasskeysPage(auth: widget.auth)),
              ),
            // The person's one PIN: approves on WhatsApp, pays small amounts.
            TkListRow(title: 'PIN', sub: 'WhatsApp approvals, small payments', icon: 'b-lock', trailing: const TkGoes(), onTap: () => _open(PinScreen(auth: widget.auth))),
            // Paying with this phone's fingerprint (you_fingerprint.dart).
            TkListRow(
              title: 'Fingerprint',
              sub: 'Pays with this phone’s fingerprint or face',
              icon: 'fingerprint',
              trailing: const TkGoes(),
              onTap: () => _open(FingerprintScreen(auth: widget.auth, backLabel: 'Back to Settings')),
            ),
            if (phones != null)
              TkListRow(
                title: 'Your phones',
                sub: here != null ? '${here.name} · this phone' : '',
                icon: 'b-device',
                trailing: TkEndGoes('${phones.length}'),
                onTap: () => _open(_PhonesPage(auth: widget.auth)),
              ),
          ],
        ),
        if ((wa?.enabled ?? false) || (tg?.enabled ?? false) || (slack?.enabled ?? false))
          TkSection(
            title: 'Chats you work from',
            inset: 56,
            children: [
              if (wa != null && wa.enabled)
                TkListRow(
                  title: 'WhatsApp',
                  sub: waNumber != null ? [showPhone(waNumber), ?since(wa.verifiedAt)].join(' · ') : 'Approve and run from your chat',
                  icon: 'b-whatsapp',
                  trailing: stands(waNumber != null, rests: waNumber != null && wa.dormant == true),
                  onTap: () => _open(WhatsAppPage(auth: widget.auth)),
                ),
              if (tg != null && tg.enabled)
                TkListRow(
                  title: 'Telegram',
                  sub: tg.linked ? [if ((tg.username ?? '').isNotEmpty) '@${tg.username}', ?since(tg.verifiedAt)].join(' · ') : 'Approve and run from your chat',
                  icon: 'b-telegram',
                  trailing: stands(tg.linked, rests: tg.linked && tg.dormant == true),
                  onTap: () => _open(TelegramPage(auth: widget.auth)),
                ),
              if (slack != null && slack.enabled)
                TkListRow(
                  title: 'Slack',
                  sub: slack.linked ? ((slack.workspace ?? '').isNotEmpty ? slack.workspace! : 'In your workspace') : (slack.pending ? 'Waiting for your Confirm' : 'Approve from your business’s Slack'),
                  icon: 'b-hash',
                  trailing: stands(slack.linked, waits: !slack.linked && slack.pending),
                  onTap: () => _open(SlackPage(auth: widget.auth)),
                ),
            ],
          ),
        // Saved accounts (saved objects S0): everyone in the business sees
        // them, masked; those who manage them add and change them.
        if (!widget.auth.personal)
          TkSection(
            title: 'Saved',
            inset: 56,
            children: [
              TkListRow(
                title: 'Saved things',
                sub: 'Accounts, people, places and texts, by name',
                icon: 'b-bookmark',
                trailing: const TkGoes(),
                onTap: () => _open(SavedAccountsPage(auth: widget.auth, mine: false)),
              ),
            ],
          ),
        // The business's voice (docs/spec/voice.md §17): the way back to its
        // switch when it is off and the bar has no microphone. You has none:
        // the settings are a business's.
        if (!widget.auth.personal)
          TkSection(
            title: 'Voice',
            inset: 56,
            children: [
              TkListRow(title: 'Talking to Taskiem', sub: 'On or off, and its recordings', icon: 'b-mic', trailing: const TkGoes(), onTap: () => _open(VoiceSettingsPage(auth: widget.auth))),
              // What Taskiem answers in, on the chat apps too, voice on or off.
              if (widget.auth.can('secret.manage'))
                TkListRow(title: 'Languages', sub: 'What Taskiem hears and answers in', icon: 'b-globe', trailing: const TkGoes(), onTap: () => _open(VoiceLanguagesPage(auth: widget.auth, backLabel: 'Back to Settings'))),
            ],
          ),
        // Customers chatting in the app (taskiem-for-everyone §8.2): the chat
        // link, its QR code and the chat settings, on a page of their own.
        if (widget.auth.can('storefront.manage|order.handle'))
          TkSection(
            title: 'Customers',
            inset: 56,
            children: [
              TkListRow(title: 'Customer chats', sub: 'Chat link, QR code, how you answer', icon: 'b-chat', trailing: const TkGoes(), onTap: () => _open(ChatLinkPage(auth: widget.auth))),
              // Discover (taskiem-for-everyone §10): found by the public in
              // the Taskiem app, apart from Explore.
              if (widget.auth.can('storefront.manage'))
                TkListRow(title: 'Discover', sub: 'Found by the public in the Taskiem app', icon: 'b-search', trailing: const TkGoes(), onTap: () => _open(DiscoverSettingsPage(auth: widget.auth))),
              // Ratings (§10.1): what people who ordered said, and Report.
              TkListRow(title: 'Ratings', sub: 'Stars and words from people who ordered', icon: 'b-star', trailing: const TkGoes(), onTap: () => _open(RatingsPage(auth: widget.auth))),
            ],
          ),
        // Owners and admins turn chat tools on for everyone; an owner,
        // reading photos with AI (I3). Others see how they stand.
        if (!widget.auth.personal) EveryoneSection(auth: widget.auth, ai: _aiPhoto),
        TkSection(
          inset: 56,
          children: [
            // Someone at Taskiem asking to look inside: an owner answers.
            if (answersSupportAccess(widget.auth))
              TkListRow(title: 'Taskiem support', sub: 'Who asked to look inside, and what they saw', icon: 'b-shield', trailing: const TkGoes(), onTap: () => _open(SupportAccessScreen(auth: widget.auth))),
            TkListRow(title: 'Help', sub: 'Ask a person at Taskiem', icon: 'b-chat', trailing: const TkGoes(), onTap: () => _open(HelpScreen(auth: widget.auth))),
            TkListRow(title: 'Sign out of this phone', icon: 'b-out', danger: true, onTap: () => signOutAsking(context, widget.auth)),
          ],
        ),
      ],
    );
  }

  /// One of the person's businesses: the one they are in, or Switch; a
  /// locked one has its lock, and what it needs is asked for on the way in.
  Widget _business(BusinessEntry b, TkLook look) {
    final here = b.current == true;
    final flows = b.kind == 'workflows';
    final needs = lockWords(b.lock);
    return TkListRow(
      title: b.name,
      sub: here ? (flows ? 'Workflows · here now' : 'Here now') : (b.locked ? (needs.isEmpty ? 'Locked' : needs) : (flows ? 'Workflows' : '')),
      subLines: 3,
      subColor: here ? look.accent : null,
      face: TkFace(tkInitials(b.name), size: 46, name: b.name),
      trailing: here
          ? null
          : b.locked
          ? TkIcon('b-lock', size: 20, stroke: 1.8, color: TkTheme.tokens(context).muted)
          : TkInWords(label: 'Switch', size: 15, semantics: 'Switch to ${b.name}', onTap: () => _switch(b)),
      semanticsLabel: b.locked && !here ? 'Switch to ${b.name}, locked${needs.isEmpty ? '' : ': $needs'}' : null,
      onTap: here || !b.locked ? null : () => _switch(b),
      alsoTaps: here || b.locked ? null : () => _switch(b),
    );
  }

  /// Whether this phone and this server have notifications to choose.
  bool get _notifies => widget.notify?.available == true || widget.notify?.noGoogle == true;

  static String _short(DateTime d) {
    const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
    final l = d.toLocal();
    return '${l.day} ${months[l.month - 1]} ${l.year}';
  }
}

/// Appearance: light, dark or as this phone, chosen on a sheet.
class TkAppearanceRow extends StatelessWidget {
  const TkAppearanceRow({super.key, required this.prefs});
  final Prefs prefs;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: prefs,
    builder: (context, _) => TkListRow(
      title: 'Appearance',
      icon: 'b-moon',
      trailing: TkEndGoes(_names[prefs.theme]!),
      onTap: () => showTkOpenSheet<void>(context, (_) => _AppearanceSheet(prefs: prefs)),
    ),
  );

  static const _names = {ThemeChoice.light: 'Light', ThemeChoice.dark: 'Dark', ThemeChoice.system: 'Automatic'};
}

/// The three, each a small phone as it will look. The app changes at once,
/// under the sheet, which stays until it is closed.
class _AppearanceSheet extends StatelessWidget {
  const _AppearanceSheet({required this.prefs});
  final Prefs prefs;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: prefs,
    builder: (context, _) => TkSheet(
      title: 'Appearance',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(20, 10, 20, 26),
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final e in TkAppearanceRow._names.entries) ...[
                if (e.key != ThemeChoice.light) const SizedBox(width: 16),
                Expanded(
                  child: TkLookChoice(
                    label: e.value,
                    light: e.key != ThemeChoice.dark,
                    dark: e.key != ThemeChoice.light,
                    on: prefs.theme == e.key,
                    onTap: () => prefs.setTheme(e.key),
                  ),
                ),
              ],
            ],
          ),
          const SizedBox(height: 18),
          Text('Automatic follows your phone’s own setting.', textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: TkTheme.tokens(context).muted)),
        ],
      ),
    ),
  );
}

/// Your phones: each signed in, this one first; another signed out here.
class _PhonesPage extends StatefulWidget {
  const _PhonesPage({required this.auth});
  final Auth auth;

  @override
  State<_PhonesPage> createState() => _PhonesPageState();
}

class _PhonesPageState extends State<_PhonesPage> {
  List<Phone>? _phones;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listDevices();
      if (mounted) setState(() => (_phones = r.devices, _error = null));
    } on ApiError catch (e) {
      if (mounted) setState(() => _error = e.message);
    } on Offline {
      if (mounted) setState(() => _error = 'You’re offline. This shows when you’re back online.');
    } on Object {
      if (mounted) setState(() => _error = 'Something went wrong. Try again.');
    }
  }

  Future<void> _remove(Phone p) async {
    final yes = await askSure(
      context,
      title: 'Sign out ${p.name}?',
      body: 'Taskiem closes on that phone. Whoever has it must sign in again.',
      ok: 'Sign out',
      danger: true,
      icon: 'b-device',
    );
    if (!yes || !mounted) return;
    try {
      await widget.auth.api.removeDevice(id: p.id);
      await _load();
    } on Object {
      if (mounted) setState(() => _error = 'That phone could not be signed out. Try again.');
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final phones = [...?_phones]..sort((a, b) => (b.this_ == true ? 1 : 0) - (a.this_ == true ? 1 : 0));
    return TkPageScreen(
      title: 'Your phones',
      backLabel: 'Back to Settings',
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (_phones == null && _error == null) const TkLoading(label: 'Loading your phones…'),
        if (_phones != null)
          TkSection(
            inset: 56,
            children: [
              for (final p in phones)
                TkListRow(
                  title: p.name,
                  sub: '${p.platform == 'ios' ? 'iPhone' : 'Android'} · ${p.this_ == true ? 'this phone' : 'last used ${_when(p.lastUsedAt)}'}',
                  icon: 'b-device',
                  trailing: p.this_ == true
                      ? TkEndWords('Here', ink: look.accent)
                      : TkInWords(label: 'Sign out', size: 15, semantics: 'Sign out ${p.name}', danger: true, onTap: () => _remove(p)),
                ),
            ],
          ),
        const TkQuiet('Signing a phone out here ends Taskiem on it; it asks to sign in again.'),
      ],
    );
  }

  static String _when(DateTime d) {
    final ago = DateTime.now().difference(d);
    if (ago.inMinutes < 2) return 'just now';
    if (ago.inHours < 1) return '${ago.inMinutes} minutes ago';
    if (ago.inDays < 1) return '${ago.inHours} hours ago';
    if (ago.inDays == 1) return 'yesterday';
    return '${ago.inDays} days ago';
  }
}

/// Notifications on this phone (docs/spec/mobile-app-m4.md N4): the web's
/// ChatPush.tsx, its words. Opened where the server and the phone say they
/// can, or that this phone cannot.
class NotificationsPage extends StatelessWidget {
  const NotificationsPage({super.key, required this.notify, this.title = 'Notifications', this.backLabel = 'Back to Settings'});
  final PhoneNotifications notify;
  final String title, backLabel;

  /// Each kind's icon.
  static const _icons = {
    'business': 'b-store',
    'customers': 'b-people',
    'orders': 'b-receipt',
    'approvals': 'b-check-ring',
    'alerts': 'b-alert',
    'you': 'b-chat',
    'person': 'b-person',
    'request': 'b-inbox',
  };

  @override
  Widget build(BuildContext context) => TkOpen(child: ListenableBuilder(listenable: notify, builder: (context, _) => _page(context)));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final n = notify;
    final mine = n.mine;
    final others = (n.view?.devices ?? const <PushDevice>[]).where((d) => d.id != mine?.id).toList();
    final can = n.auth.can;
    final offered = (n.view?.kinds ?? pushKinds).where(
      (k) => (k != 'business' || can('chat.trade')) && (k != 'customers' || can('storefront.manage|order.handle')),
    );
    TkListRow turn(String icon, String title, String line, bool on, ValueChanged<bool>? set) => TkListRow(
      title: title,
      sub: line,
      subLines: 5,
      icon: icon,
      trailing: TkSwitch(label: title, on: on, onChanged: n.busy ? null : set),
      onTap: n.busy || set == null ? null : () => set(!on),
    );
    return TkPageScreen(
      title: title,
      backLabel: backLabel,
      children: [
        // Blocked has its own words, with the way out.
        if (n.error != null && !(n.blocked && !n.isOn && n.error == PhoneNotifications.blockedWords)) TkErrorBox(n.error!),
        if (n.noGoogle)
          TkCallout(
            leading: TkSquare('b-bell', color: look.teal),
            title: 'This phone cannot get them',
            sub: noGoogleWords,
            subLines: 6,
            color: look.teal,
          )
        else if (n.available != true)
          const TkLoading(label: 'Loading your notifications…')
        else ...[
          TkSection(
            inset: 56,
            children: [
              turn(
                'b-bell',
                'Notify me on this phone',
                n.personal ? 'When a business you buy from answers you, even when Taskiem is closed.' : 'Messages, orders and what needs you, even when Taskiem is closed.',
                n.isOn,
                (v) => v ? n.turnOn() : n.turnOff(),
              ),
              if (n.isOn && mine != null)
                turn('b-eye', 'Show what the message says', mine.preview ? '' : 'Off: the notification says only that something came, not what it says.', mine.preview, n.setPreview),
            ],
          ),
          if (n.blocked && !n.isOn)
            TkCallout(
              leading: TkSquare('b-alert', color: look.orange),
              title: 'Blocked in the phone’s settings',
              sub: 'Notifications are off for Taskiem there. Turn them on (Settings, Apps, Taskiem, Notifications), then try again.',
              subLines: 5,
              color: look.orange,
              under: true,
              button: 'Open the phone’s settings',
              onPressed: () => unawaited(openPhoneSettings()),
            ),
          if (n.isOn && mine != null && offered.length > 1)
            TkSection(
              title: 'What this phone tells you',
              inset: 56,
              children: [for (final k in offered) turn(_icons[k] ?? 'b-bell', kindWords[k]!.$1, kindWords[k]!.$2, mine.kinds.contains(k), (v) => n.setKind(k, v))],
            ),
          // From a business: the person's own chats with businesses
          // (You's), on this phone too.
          if (!n.personal)
            TkSection(
              title: 'For You',
              inset: 56,
              children: [turn('b-chat', kindWords[youKind]!.$1, 'When a business you buy from answers you, on You. They come here while you work in a business too.', n.youOn, n.setYou)],
            ),
          _devices(n.personal ? 'Your other devices' : 'Your other devices here', others, n.remove),
          if (!n.personal) const TkQuiet('What Taskiem sends you on WhatsApp, Telegram and by email is chosen on the web, in Settings, Notifications.'),
          if (!n.personal) _devices('Your devices for You', (n.youView?.devices ?? const <PushDevice>[]).where((d) => d.id != n.youMine?.id).toList(), n.removeYou),
        ].nonNulls,
      ],
    );
  }

  /// The person's other devices that are notified, each with Remove; none,
  /// no section.
  Widget? _devices(String title, List<PushDevice> devices, ValueChanged<String> onRemove) => devices.isEmpty
      ? null
      : TkSection(
          title: title,
          inset: 56,
          children: [
            for (final d in devices)
              TkListRow(
                title: d.label,
                sub: d.kind == 'fcm' ? (d.platform == 'ios' ? 'Taskiem app on an iPhone' : 'Taskiem app on Android') : 'Browser',
                icon: d.kind == 'fcm' ? 'b-device' : 'b-globe',
                trailing: TkInWords(label: 'Remove', size: 15, semantics: 'Remove ${d.label}', danger: true, onTap: notify.busy ? null : () => onRemove(d.id)),
              ),
          ],
        );
}

/// Why a phone has no notifications, and what does it instead.
const noGoogleWords = 'This phone cannot get Taskiem’s notifications (it has no Google services). WhatsApp or Telegram can tell you instead: link them in Settings.';

/// Passkeys (docs/spec/mobile-app-m4.md N6; the web's Account, Passkeys):
/// the person's passkeys, and adding one on this phone. Opened where the
/// server has passkeys on.
class PasskeysPage extends StatefulWidget {
  const PasskeysPage({super.key, required this.auth, this.step = false});
  final Auth auth;

  /// The business opens only with a passkey and this person has none
  /// (me.enrol_passkey): one is added, then signed in with, before anything
  /// else opens. The web's EnrolPasskey.
  final bool step;

  @override
  State<PasskeysPage> createState() => _PasskeysPageState();
}

class _PasskeysPageState extends State<PasskeysPage> {
  List<Map<String, dynamic>>? _keys;
  // Whether this phone can make or use a passkey; said ahead, not after.
  bool _phoneCan = true;
  final _proof = TextEditingController();
  bool _busy = false;
  String? _error;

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
    final can = await passkeys.available();
    if (mounted) setState(() => _phoneCan = can);
    try {
      final r = (await widget.auth.transport.send('GET', '/v1/me/passkeys') as Map)['passkeys'] as List;
      if (mounted) setState(() => _keys = [for (final k in r) (k as Map).cast<String, dynamic>()]);
    } on Object catch (e) {
      // Off on this server (501), or offline.
      if (mounted && _keys == null) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _add() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      // What the server asks before a new way in: a code, the password, or
      // the passkey the person already has.
      final Map<String, dynamic> proof = switch (proofAsked(widget.auth)) {
        'totp' => {'totp': _proof.text.trim()},
        'password' => {'password': _proof.text},
        null => {'passkey': await passkeyProof(widget.auth, 'account.reauth', 'passkey.add')},
        _ => const {},
      };
      await addPasskey(widget.auth, proof);
      _proof.clear();
      if (widget.step) {
        if (mounted) setState(() => _added = true);
        await signInWithPasskey(widget.auth);
        return;
      }
      await _load();
      // me.factors now has a passkey.
      await widget.auth.refreshMe();
      if (mounted) showTkToast(context, 'Passkey added');
    } on PasskeyCancelled {
      // Closed the phone's sheet.
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    } on Object {
      _error = 'Something went wrong. Try again.';
    }
    if (mounted) setState(() => _busy = false);
  }

  // As a step: added, but not signed in with yet.
  bool _added = false;

  Future<void> _go(Future<void> Function() f) async {
    setState(() => (_busy = true, _error = null));
    try {
      await f();
    } on PasskeyCancelled {
      // Closed the phone's sheet.
    } on Object catch (e) {
      _error = errorWords(e);
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final keys = _keys;
    if (widget.step && _added) {
      return TkPageScreen(
        title: 'Passkeys',
        back: false,
        children: [
          const TkPageSays('Your passkey is added', icon: 'b-key', line: 'Sign in with it now to open your business.'),
          if (_error != null) TkErrorBox(_error!),
          TkCta(label: _busy ? 'Signing in…' : 'Sign in with your passkey', onTap: _busy ? null : () => _go(() => signInWithPasskey(widget.auth))),
          TkMiddleWords('Sign out', quiet: true, onTap: _busy ? null : () => unawaited(signOutAsking(context, widget.auth))),
        ],
      );
    }
    return TkPageScreen(
      title: 'Passkeys',
      back: !widget.step,
      backLabel: 'Back to Settings',
      children: [
        if (widget.step)
          TkPageSays(
            'Add a passkey first',
            icon: 'b-key',
            line: '${(widget.auth.me?.tenantName ?? '').isEmpty ? 'This business' : widget.auth.me!.tenantName} opens only with a passkey: your phone’s fingerprint, face or screen lock.${_phoneCan ? '' : ' This phone cannot make one, so add it on the web, on a computer or another phone.'}',
          ),
        if (!widget.step) const TkQuiet('Sign in and approve with your phone’s fingerprint, face or screen lock instead of a password. The same passkey works on the web.'),
        if (keys == null && _error == null) const TkLoading(label: 'Loading your passkeys…'),
        if (keys != null) ...[
          if (!widget.step) TkSection(
            title: 'Yours',
            count: keys.length,
            inset: 56,
            empty: 'None yet.',
            children: [for (final k in keys) TkListRow(title: '${k['name']}', titleLines: 2, sub: k['synced'] == true ? 'Synced across your devices' : '', icon: 'b-key')],
          ),
          if (_phoneCan)
            TkFormGroup(
              title: 'Add one',
              children: [
                if (const {'totp', 'password'}.contains(proofAsked(widget.auth))) ProofField(auth: widget.auth, controller: _proof),
                if (_error != null) TkErrorBox(_error!),
                TkCta(label: _busy ? 'Adding…' : 'Add a passkey on this phone', onTap: _busy ? null : _add),
              ],
            )
          else
            TkCallout(
              leading: TkSquare('b-alert', color: look.orange),
              title: 'This phone cannot use passkeys',
              sub: 'It needs a screen lock, and Android 9 or later. Your passkeys on other devices still work.',
              subLines: 5,
              color: look.orange,
            ),
        ],
        if (_error != null && (keys == null || !_phoneCan)) TkErrorBox(_error!),
        if (widget.step) TkMiddleWords('Back to your own chats', onTap: _busy ? null : () => _go(widget.auth.switchToYou)),
        if (widget.step) TkMiddleWords('Sign out', quiet: true, onTap: _busy ? null : () => unawaited(signOutAsking(context, widget.auth))),
      ],
    );
  }
}
