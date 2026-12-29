// Taskiem's chat as a phone app (docs/spec/mobile-app.md): the web chat,
// drawn and moving the same.

import 'dart:async';

import 'package:flutter/cupertino.dart' show CupertinoTheme, InheritedCupertinoTheme;
import 'package:flutter/material.dart' show MaterialApp, TextSelectionTheme, TextSelectionThemeData;
import 'package:flutter/foundation.dart' show TargetPlatform, defaultTargetPlatform;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_svg/flutter_svg.dart';

import 'api/transport.dart';
import 'app/auth.dart';
import 'app/openers.dart';
import 'app/phone.dart' show sentence;
import 'app/config.dart';
import 'kit/keyboard.dart';
import 'app/lock.dart';
import 'app/applinks.dart';
import 'app/notify.dart';
import 'app/notify_firebase.dart';
import 'app/prefs.dart';
import 'app/route.dart';
import 'app/session.dart';
import 'app/shortcuts.dart';
import 'app/sound.dart' show chime;
import 'app/store.dart' show LocalStore;
import 'api/api.g.dart';
import 'chat/bills_page.dart' show openBill;
import 'voice/voice_list.dart';
import 'voice/voice_mic.dart' show VoiceMicButton;
import 'voice/voice_pay.dart' show openVoicePay, voicePayNow;
import 'voice/voice_news.dart';
import 'voice/voice_player.dart' show voiceSweepTemp;
import 'voice/voice_queue.dart';
import 'voice/voice_sign_out.dart' show signOutAsking;
import 'voice/voice_type.dart' show VoiceTyping;
import 'chat/invoices_page.dart' show openInvoice;
import 'chat/money_page.dart' show MoneyPage;
import 'chat/wallet_page.dart' show WalletPage;
import 'chat/payments_page.dart' show SentPaymentsPage;
import 'chat/payroll_page.dart' show PayrollPage, PayrollRunPage;
import 'chat/payroll_links.dart' show payrollPageOf;
import 'chat/pages_page.dart' show PageScreen, PagesPage;
import 'chat/purchases_page.dart' show openPurchase;
import 'chat/support_access.dart' show SupportAccessScreen;
import 'chat/storefront_orders_page.dart' show StorefrontOrdersPage, openStorefrontOrder;
import 'chat/trade_orders_page.dart' show openTradeOrder;
import 'chat/order_sheet.dart' show showOrderSheet;
import 'chat/orders_settings.dart' show OrdersSettingsPage;
import 'chat/orders_tab.dart' show OrdersTab;
import 'chat/search_everywhere.dart' show openSearchEverywhere;
import 'chat/today_tab.dart' show TodayTab;
import 'chat/chats.dart';
import 'chat/conversation.dart';
import 'chat/customer.dart';
import 'chat/links_screen.dart';
import 'chat/my_chat.dart' show MyChatData, MyChatScreen;
import 'chat/explore.dart' show showExplore;
import 'chat/profile_screen.dart';
import 'chat/live.dart';
import 'chat/taskiem.dart';
import 'chat/scan_start.dart' show scanFromHome;
import 'screens/announcement.dart';
import 'screens/sign_in_way.dart' show SignInWayScreen;
import 'screens/chat_link.dart';
import 'chat/group_chat.dart' show GroupChatData, GroupChatScreen;
import 'chat/group_new.dart' show GroupJoinScreen;
import 'chat/people_chat.dart' show PeopleChatData, PeopleChatScreen;
import 'chat/people_find.dart' show PersonLinkScreen;
import 'app/sales_desk.dart';
import 'school/school_clearance.dart' show GateScreen;
import 'school/school_tab.dart' show SchoolTab;
import 'chat/deliveries_tab.dart' show DeliveriesTab;
import 'school/results_pages.dart' show ResultsPage;
import 'school/results_sheets.dart' show SharedSheetPage;
import 'school/results_words.dart' show ResultsCan, isSheetName, maxSheetBytes;
import 'app/shared_files.dart' show SharedFile, shareInboxOn, sharedFiles;
import 'screens/home_tabs.dart';
import 'screens/second_proof.dart' show openSecondProofLink;
import 'screens/signed_in.dart';
import 'screens/you_pin.dart' show PinStepScreen;
import 'screens/forgot_password.dart';
import 'screens/sign_in.dart';
import 'screens/switcher.dart' show showSwitcher;
import 'screens/sign_up.dart';
import 'screens/terms.dart' show TermsLine;
import 'screens/welcome.dart';
import 'screens/you.dart';
import 'screens/you_links.dart' show openYouPage;
import 'theme/look.dart';
import 'theme/theme.dart';
import 'kit/mobile.dart' show TkRoute, tkPush;
import 'kit/modal.dart' show showTkToast;
import 'kit/open.dart' show TkOpen, TkPine, TkPineMark;
import 'kit/sheet.dart' show TkCta;
import 'chat/groups.dart' show askSure;

/// A results sheet shared while on a personal account, kept for the school's.
SharedFile? _sharedWaiting;

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  // The bars over the app take the web's `theme-color`: pine, light icons.
  SystemChrome.setSystemUIOverlayStyle(const SystemUiOverlayStyle(
    statusBarColor: Color(0x00000000),
    statusBarIconBrightness: Brightness.light,
    statusBarBrightness: Brightness.dark,
  ));
  // The chats kept on the phone, encrypted (lib/app/store.dart).
  LocalStore.enabled = true;
  final auth = Auth(transport: Transport(base: taskiemUrl), store: SessionStore(const SecureKeyStore()), version: appVersion);
  final prefs = Prefs(const SecureKeyStore())..load();
  // Notifications on this phone (lib/app/notify.dart).
  final notify = PhoneNotifications(auth: auth, keys: const SecureKeyStore(), platform: FirebasePush());
  auth.beforeSignOut = notify.signingOut;
  auth.onForget = () async {
    await prefs.forgetPerson();
    await notify.forgotten();
    // Recordings left in the temporary folder go with the session (VF6).
    await voiceSweepTemp();
  };
  // And any left by a recording or a playback the app was closed during.
  unawaited(voiceSweepTemp());
  // The session and the settings read side by side; the app opens once
  // both are (_Root), so a kept session with the lock on is asked for it.
  auth.start();
  // Links to this server's pages, opened in the app (lib/app/applinks.dart).
  final links = LinkInbox();
  // Scan a code and the person's tools on the app's icon (lib/app/shortcuts.dart).
  final shortcuts = HomeShortcuts(PhoneShortcuts());
  // Files shared to Taskiem from other apps (a results sheet from WhatsApp).
  shareInboxOn = true;
  // The phone's own start screen (the mark on pine) stays until the app's
  // first screen is the real one, so there is one opening, not two: the
  // app draws nothing until the session and the settings are read (or a
  // few seconds have gone, on a slow phone: then its own mark on pine).
  WidgetsBinding.instance.deferFirstFrame();
  unawaited(_whenOpen(auth, prefs).timeout(const Duration(seconds: 3), onTimeout: () {}).whenComplete(WidgetsBinding.instance.allowFirstFrame));
  runApp(TaskiemApp(auth: auth, unlocker: PhoneUnlocker(), prefs: prefs, notify: notify, links: links, shortcuts: shortcuts));
}

/// Done once the session is known and the settings are read.
Future<void> _whenOpen(Auth auth, Prefs prefs) async {
  await prefs.ready;
  if (auth.state != AuthState.checking) return;
  final done = Completer<void>();
  void changed() {
    if (auth.state != AuthState.checking && !done.isCompleted) done.complete();
  }

  auth.addListener(changed);
  try {
    await done.future;
  } finally {
    auth.removeListener(changed);
  }
}

class TaskiemApp extends StatelessWidget {
  const TaskiemApp({super.key, this.mode = TkMode.light, this.home, this.auth, this.unlocker, this.prefs, this.notify, this.links, this.shortcuts, this.now = DateTime.now});

  /// The app icon's shortcuts: Scan a code, and the person's tools.
  final HomeShortcuts? shortcuts;

  /// The theme when there are no [prefs] (tests show one theme).
  final TkMode mode;

  /// The person's choices on this phone: Appearance.
  final Prefs? prefs;

  /// The first screen (tests show one screen alone).
  final Widget? home;

  /// Signing in, which decides the screen when no [home] is given.
  final Auth? auth;

  /// The phone's own unlock, for the app lock.
  final Unlocker? unlocker;

  /// Notifications on this phone (none in a test that gives none).
  final PhoneNotifications? notify;

  /// Links that open the app; one that comes signed out waits.
  final LinkInbox? links;

  /// The clock the lock counts time away by (a test's own).
  final DateTime Function() now;

  @override
  Widget build(BuildContext context) {
    // MaterialApp only for what text fields need (localizations, selection);
    // nothing on screen is Material's.
    return MaterialApp(
      title: 'Taskiem',
      debugShowCheckedModeBanner: false,
      builder: (context, child) => _Themed(
        prefs: prefs,
        fallback: mode,
        // The web's body: Inter 14 px, line height 1.55, the text colour.
        child: Builder(
          builder: (context) => DefaultTextStyle(
            style: tkText(size: 14, color: TkTheme.tokens(context).text).copyWith(decoration: TextDecoration.none),
            // The lock over every screen, not only the first.
            // Above the keyboard when it is up, every screen and sheet.
            child: KeyboardRoom(
              child: auth == null || unlocker == null || home != null
                ? child!
                : ListenableBuilder(
                    listenable: Listenable.merge([auth!, ?prefs]),
                    builder: (context, _) => AppLock(
                      // Signed in, and the lock turned on here (off
                      // until turned on, as WhatsApp's).
                      // Signed in counts once the settings are read too (the
                      // screens open then), so the lock is decided with them.
                      active: auth!.state == AuthState.signedIn && (prefs?.loaded ?? true) && (prefs?.lock ?? false),
                      after: prefs?.lockAfter ?? lockAfter,
                      signedIn: auth!.state == AuthState.signedIn && (prefs?.loaded ?? true),
                      unlocker: unlocker!,
                      startLocked: auth!.restored,
                      now: now,
                      child: child!,
                    ),
                  ),
            ),
          ),
        ),
      ),
      home: home ?? (auth == null ? const SignInScreen() : _Root(auth: auth!, prefs: prefs, unlocker: unlocker, notify: notify, links: links, shortcuts: shortcuts)),
    );
  }
}

/// Sign in, or the app: whichever the session says. The screens opened on
/// top of the chats belong to the session they were opened in: signed out,
/// or moved to another business, they are closed, and the chats start
/// afresh for the new session.
class _Root extends StatefulWidget {
  const _Root({required this.auth, this.prefs, this.unlocker, this.notify, this.links, this.shortcuts});
  final Auth auth;
  final Prefs? prefs;
  final Unlocker? unlocker;
  final PhoneNotifications? notify;
  final LinkInbox? links;
  final HomeShortcuts? shortcuts;

  @override
  State<_Root> createState() => _RootState();
}

class _RootState extends State<_Root> with WidgetsBindingObserver {
  late int _session;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _session = widget.auth.session;
    widget.auth.addListener(_changed);
    widget.prefs?.addListener(_prefs);
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) unawaited(widget.auth.again());
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    widget.auth.removeListener(_changed);
    widget.prefs?.removeListener(_prefs);
    super.dispose();
  }

  bool _loaded = false;

  void _prefs() {
    if (!_loaded && (widget.prefs?.loaded ?? true)) setState(() => _loaded = true);
  }

  void _changed() {
    final auth = widget.auth;
    if (auth.session != _session || auth.state != AuthState.signedIn) {
      // Signed out, or another business or the person's own account: the
      // icon's shortcuts were the last business's. A business's _Home puts
      // its own back.
      if (auth.state != AuthState.checking) unawaited(widget.shortcuts?.clear());
      _session = auth.session;
      Navigator.of(context).popUntil((r) => r.isFirst);
    }
    setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    final auth = widget.auth;
    // Opening, until the session and the settings are read: the mark on
    // pine, as the phone's own start screen shows it, so one runs on into
    // the other.
    if (auth.state == AuthState.checking || !(widget.prefs?.loaded ?? true)) return const _Opening();
    return switch (auth.state) {
      AuthState.checking => const _Opening(),
      AuthState.signedOut => _SignedOut(auth: auth, links: widget.links),
      AuthState.outdated => _Outdated(auth: auth),
      // A personal session: the person's own side (taskiem-for-everyone §7).
      // Just made an account: Set your PIN, or Not now (when it has none).
      AuthState.signedIn when auth.offerPin => PinStepScreen(key: ValueKey('pin ${auth.session}'), auth: auth, onDone: () => setState(() => auth.offerPin = false)),
      // New to the apps, in a business, with no way to prove a new phone:
      // one first, before the business opens (screens/sign_in_way.dart).
      AuthState.signedIn when !auth.personal && auth.me?.user?.signInWayStep == true => SignInWayScreen(key: ValueKey('way ${auth.session}'), auth: auth, step: true),
      AuthState.signedIn when auth.personal => YouHome(key: ValueKey(auth.session), auth: auth, links: widget.links, notify: widget.notify, prefs: widget.prefs),
      AuthState.signedIn => _Home(key: ValueKey(auth.session), auth: auth, prefs: widget.prefs, unlocker: widget.unlocker, notify: widget.notify, links: widget.links, shortcuts: widget.shortcuts),
    };
  }
}

/// Signed out: the phone way in (docs/spec/taskiem-for-everyone.md §5.1),
/// and behind **Sign in with email** today's email, passkey and chat
/// sign-in. Nobody starts a business here any more: a person makes their
/// own account, and starts one from **You** (§17, §18).
class _SignedOut extends StatefulWidget {
  const _SignedOut({required this.auth, this.links});
  final Auth auth;

  /// A password reset's link, or a business's chat link (its card over the
  /// way in), that opened the app while signed out.
  final LinkInbox? links;

  @override
  State<_SignedOut> createState() => _SignedOutState();
}

class _SignedOutState extends State<_SignedOut> {
  // What is open: the phone way in ('phone'), signing in with email ('in'),
  // Forgot password? ('forgot') or a reset link's new password ('reset').
  String _at = 'phone';
  bool _passkeys = true;
  // Forgot password?: what was typed in Email; a reset link's token.
  String _forgotEmail = '';
  String? _reset;

  void _linked() {
    if (!mounted) return;
    // The email's link while a long unused number is being proved: used
    // here, for nobody is signed in yet.
    final page = widget.links?.peek;
    if (widget.auth.holding && page != null && page.startsWith('/second-proof')) {
      widget.links!.take();
      unawaited(_prove(Uri.parse(page).queryParameters['token'] ?? ''));
      return;
    }
    final token = widget.links?.takeReset();
    setState(() {
      if (token != null) {
        _reset = token;
        _at = 'reset';
      }
    });
  }

  Future<void> _prove(String token) async {
    try {
      await widget.auth.proveHeldByLink(token);
    } on Object catch (e) {
      if (mounted) showTkToast(context, e is ApiError ? sentence(e.message) : 'Something went wrong. Try again.', error: true);
    }
  }

  @override
  void initState() {
    super.initState();
    widget.links?.addListener(_linked);
    // The link that opened the app.
    _linked();
    widget.auth.api.appConfig().then((c) {
      if (mounted) setState(() => _passkeys = c.passkeys);
    }, onError: (_) {});
  }

  @override
  void dispose() {
    widget.links?.removeListener(_linked);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    void go(String at) => setState(() => _at = at);
    // Android's back returns to the phone way in, not out of the app.
    return PopScope(
      canPop: _at == 'phone',
      onPopInvokedWithResult: (popped, _) {
        if (!popped && _at != 'phone') go(_at == 'in' || _at == 'up' ? 'phone' : 'in');
      },
      child: switch (_at) {
        'in' => SignInScreen(
          auth: widget.auth,
          signup: false,
          passkeys: _passkeys,
          onPhone: () => go('phone'),
          onForgot: (email) {
            _forgotEmail = email;
            go('forgot');
          },
        ),
        // Sign up with email (the phone way in's link beside Sign in with email).
        'up' => SignUpScreen(auth: widget.auth, onSignIn: () => go('phone')),
        'forgot' => ForgotPasswordScreen(auth: widget.auth, email: _forgotEmail, onBack: () => go('in')),
        'reset' when _reset != null => ResetPasswordScreen(key: ValueKey(_reset), auth: widget.auth, token: _reset!, onDone: () => go('in')),
        _ => Builder(
          builder: (context) {
            // A business's chat link waiting: its card over the way in.
            final code = chatCodeOf(widget.links?.peek);
            if (code != null) widget.links!.shownSignedOut = true;
            return WelcomeScreen(key: ValueKey('welcome $code'), auth: widget.auth, onEmail: () => go('in'), onSignUp: () => go('up'), chatCode: code);
          },
        ),
      },
    );
  }
}

/// The theme in force: the person's choice, or the phone's when they chose
/// Match this device, following it as it changes.
class _Themed extends StatelessWidget {
  const _Themed({required this.prefs, required this.fallback, required this.child});
  final Prefs? prefs;
  final TkMode fallback;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final p = prefs;
    if (p == null) return TkTheme(mode: fallback, child: _TypingInks(child: child));
    return ListenableBuilder(
      listenable: p,
      builder: (context, _) {
        final dark = switch (p.theme) {
          ThemeChoice.light => false,
          ThemeChoice.dark => true,
          ThemeChoice.system => MediaQuery.platformBrightnessOf(context) == Brightness.dark,
        };
        return TkTheme(mode: dark ? TkMode.dark : TkMode.light, child: _TypingInks(child: child));
      },
    );
  }
}

/// The handle under what is typed and the words chosen, in the app's green:
/// Android's own is purple, an iPhone's blue.
class _TypingInks extends StatelessWidget {
  const _TypingInks({required this.child});
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final green = TkLook.of(context).accent;
    final typing = TextSelectionTheme(
      data: TextSelectionThemeData(selectionHandleColor: green, selectionColor: green.withValues(alpha: 0.3)),
      child: child,
    );
    if (defaultTargetPlatform != TargetPlatform.iOS) return typing;
    // An iPhone's handle takes its colour from here. There alone: every list
    // measures itself again when this changes, with the light or dark.
    return InheritedCupertinoTheme(
      theme: CupertinoTheme(data: CupertinoTheme.of(context).copyWith(primaryColor: green, selectionHandleColor: green), child: typing),
      child: typing,
    );
  }
}

/// This app is older than the server serves: the brand on pine, and why.
/// It leaves by itself once the server serves it (looked at whenever the app
/// is in front again), or on Try again.
class _Outdated extends StatefulWidget {
  const _Outdated({required this.auth});
  final Auth auth;

  @override
  State<_Outdated> createState() => _OutdatedState();
}

class _OutdatedState extends State<_Outdated> {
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

/// Signed in: the chats; the menu opens the app's settings.
class _Home extends StatefulWidget {
  const _Home({super.key, required this.auth, this.prefs, this.unlocker, this.notify, this.links, this.shortcuts});
  final HomeShortcuts? shortcuts;
  final Auth auth;
  final Prefs? prefs;
  final Unlocker? unlocker;
  final PhoneNotifications? notify;
  final LinkInbox? links;

  @override
  State<_Home> createState() => _HomeState();
}

class _HomeState extends State<_Home> with WidgetsBindingObserver {
  // The chat as it happens, followed while the app is in front.
  late final ChatLive _live = ChatLive(widget.auth.transport);
  late final ChatsData _chats = ChatsData(widget.auth, live: _live, prefs: widget.prefs);

  /// Voice commands said on this phone (docs/spec/voice.md): kept, sent,
  /// and followed until read.
  late final VoiceQueue _voice = VoiceQueue(widget.auth);
  final _tabs = GlobalKey<HomeTabsState>();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    // Settings › Voice opens the list of what was said (Your recordings),
    // and the microphone's menu its tabs.
    voiceOpenList = _voiceList;
    // The Taskiem chat's pinned bar and day card: the Orders tab.
    _chats.openOrders = () => unawaited(_openPath('/storefront/orders'));
    // Notifications on this phone: started for this session's business; a
    // tapped one opens its page; one that comes with the app in front is a
    // toast; asked once after signing in.
    // Just signed up in the app: Taskiem's conversation, its first message.
    if (widget.auth.welcome) {
      widget.auth.welcome = false;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => _OpenTaskiem(chats: _chats)));
      });
    }
    // A link to one of this server's pages: opened now, or the one that
    // waited behind signing in.
    widget.links?.addListener(_linked);
    WidgetsBinding.instance.addPostFrameCallback((_) => _linked());
    // The app icon's shortcuts: this person's tools on it, and the one
    // tapped (now, or before signing in) opened.
    widget.shortcuts?.addListener(_shortcut);
    WidgetsBinding.instance.addPostFrameCallback((_) => _shortcut());
    // A results sheet shared to Taskiem (from WhatsApp): now, or the one
    // that waited behind signing in.
    if (shareInboxOn) {
      sharedFiles.addListener(_shared);
      WidgetsBinding.instance.addPostFrameCallback((_) => _shared());
    }
    unawaited(_putShortcuts());
    final notify = widget.notify;
    if (notify != null) {
      notify.addListener(_notified);
      notify.onArrived = _arrived;
      WidgetsBinding.instance.addPostFrameCallback((_) async {
        await notify.start();
        if (!mounted) return;
        _notified();
        if (await notify.shouldAsk() && mounted) await _askOnce(notify);
      });
    }
    _live.start();
    _chats.follow(true);
    unawaited(_told.load());
    // Voice: the microphone's settings read, and what waits on the phone
    // sent (docs/spec/voice.md §13).
    _voice.start();
    // Typing by voice in long boxes (docs/spec/voice.md §31): while voice
    // is on for the business, and the person has not turned it off.
    VoiceTyping.attach(this, transport: widget.auth.transport, voiceOn: _voice.mic, prefs: widget.prefs);
    // What a tool's screen leads to: the shell's own screens.
    Openers.linkedBusinesses = _links;
    Openers.findBusiness = (context) => showExplore(context, chats: _chats, onOpen: (c) => _openConv(context, c));
    Openers.businessProfile = (context) => _profile(context, back: 'Back to Explore');
    Openers.customer = (context, id) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => _OpenCustomer(chats: _chats, id: id, notify: widget.notify)));
    // Drafting an order needs table.edit; else their shop to look around.
    Openers.conversation = (context, link) {
      final c = _chats.conversations.where((x) => x.link == link).firstOrNull;
      if (c != null) _openConv(context, c);
      return c != null;
    };
    Openers.orderFrom = (context, link, business) =>
        showOrderSheet(context, chats: _chats, link: link, business: business, browse: !_chats.auth.can('table.edit'));
  }

  /// What Taskiem tells everyone.
  late final _told = Announcements(widget.auth);

  bool _authWaited = false;

  /// Try the shared file again when who this is changes (signed in, or
  /// switched to the school).
  void _waitForAuth() {
    if (_authWaited) return;
    _authWaited = true;
    widget.auth.addListener(_authChanged);
  }

  void _authChanged() {
    final me = widget.auth.me;
    if (me == null || (_sharedWaiting != null && !widget.auth.mayUploadSheets)) return;
    widget.auth.removeListener(_authChanged);
    _authWaited = false;
    unawaited(_shared());
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      _live.start();
      _chats.follow(true);
      _chats.load();
      _told.again();
      _voice.foreground(true);
    } else if (state == AppLifecycleState.paused || state == AppLifecycleState.hidden) {
      _live.stop();
      _chats.follow(false);
      _voice.foreground(false);
    }
  }

  /// A tapped notification's page, or a problem to say.
  void _notified() {
    final notify = widget.notify;
    if (notify == null || !mounted) return;
    final problem = notify.takeProblem();
    if (problem != null) showTkToast(context, problem, error: true);
    final link = notify.takePending();
    if (link != null) _openPath(link);
  }

  void _linked() {
    if (!mounted) return;
    // A password reset's link, signed in: Choose a new password over the
    // app (saving it signs every session out, this one too).
    final reset = widget.links?.takeReset();
    if (reset != null) {
      final nav = Navigator.of(context);
      nav.push(TkRoute<void>(pageBuilder: (_, _, _) => ResetPasswordScreen(auth: widget.auth, token: reset, onDone: nav.pop)));
    }
    final page = widget.links?.take();
    if (page == null) return;
    // The email's link that confirms this phone opens no page: what is open
    // stays.
    if (page.startsWith('/second-proof')) {
      unawaited(openSecondProofLink(context, widget.auth, page));
      return;
    }
    _openPath(page);
  }

  /// A file shared to Taskiem: a results sheet opens its page, for whoever
  /// may upload one; anything else is said.
  Future<void> _shared() async {
    // Who this is decides what happens to it: until that is known, the
    // file waits with the phone (it is not taken).
    final me = widget.auth.me;
    if (me == null) {
      _waitForAuth();
      return;
    }
    final f = _sharedWaiting ?? await sharedFiles.take();
    _sharedWaiting = null;
    if (f == null || !mounted) return;
    if (!isSheetName(f.name)) {
      showTkToast(context, 'Taskiem takes results sheets shared to it: Excel or CSV', error: true);
      return;
    }
    if (!widget.auth.mayUploadSheets) {
      if (me.schools != true) {
        // A personal account: kept for when they switch to their school.
        _sharedWaiting = f;
        _waitForAuth();
        showTkToast(context, 'Switch to your school in Taskiem to upload ${f.name}');
        return;
      }
      showTkToast(context, 'Results sheets are uploaded by the school’s results staff and teachers', error: true);
      return;
    }
    if (f.tooBig || f.bytes.length > maxSheetBytes) {
      showTkToast(context, 'That file is over 2 MB: a class’s sheet is much smaller', error: true);
      return;
    }
    await tkPush<void>(context, SharedSheetPage(auth: widget.auth, file: (name: f.name, bytes: f.bytes)));
  }

  /// Scan a code and up to three of the person's tools, on the app's icon.
  Future<void> _putShortcuts() async {
    final shortcuts = widget.shortcuts;
    final business = _business;
    if (shortcuts == null || business == null) return;
    var tools = <({String command, String name})>[];
    try {
      if (_chats.auth.can('run.start')) {
        tools = [for (final t in (await _chats.auth.api.listTools()).tools) (command: t.command, name: t.name)];
      }
    } on Object {
      // Scan alone, then.
    }
    // Still this business: the session may have moved while they were read.
    if (!mounted || _business != business) return;
    await shortcuts.show(business, tools, recent: widget.prefs?.recentTools ?? const []);
  }

  /// The business this session is in.
  String? get _business => _chats.auth.me?.tenantId?.toString();

  /// A shortcut tapped on the app's icon: Scan a code, or a tool.
  void _shortcut() {
    if (!mounted) return;
    final type = widget.shortcuts?.take();
    if (type == null) return;
    // Put there for another business (or kept from before they named
    // one): not opened in this one, and the icon set again for this one.
    final s = readShortcut(type);
    if (s == null || s.business != _business) {
      showTkToast(context, 'That shortcut was for another business. Use the shortcuts on the icon again: they are this one’s now.', error: true);
      unawaited(_putShortcuts());
      return;
    }
    Navigator.of(context).popUntil((r) => r.isFirst);
    final tool = s.tool;
    if (tool != null) {
      _openTool(tool, const {});
    } else {
      unawaited(scanFromHome(context, auth: _chats.auth, openTool: _openTool));
    }
  }

  /// A tool's sheet in Taskiem's conversation, filled in with [initial].
  void _openTool(String command, Map<String, dynamic> initial) {
    if (!mounted) return;
    final nav = Navigator.of(context);
    nav.popUntil((r) => r.isFirst);
    nav.push(TkRoute<void>(pageBuilder: (_, _, _) => _OpenTaskiem(chats: _chats, openTool: (command: command, initial: initial))));
  }

  void _arrived(PushNote n) {
    if (!mounted) return;
    // The chime the app already has, where the person keeps it on.
    if (widget.prefs?.sound ?? true) unawaited(chime());
    final words = n.body.isEmpty ? n.title : '${n.title}: ${n.body}';
    // Open goes the way a tap does: to its business first.
    showTkToast(context, words, action: 'Open', onAction: () => widget.notify?.open(n.data));
  }

  /// The ask-once question is up: a page to open waits for it.
  bool _asking = false;
  String? _afterAsking;

  Future<void> _askOnce(PhoneNotifications notify) async {
    _asking = true;
    final yes = await askSure(
      context,
      title: 'Get a notification when a business or customer writes?',
      body: 'Taskiem tells you on this phone, even when the app is closed. You can change this in Settings.',
      ok: 'Yes',
      cancel: 'Not now',
      icon: 'b-bell',
    );
    if (yes) {
      await notify.turnOn();
      if (mounted && notify.error != null) showTkToast(context, notify.error!, error: true);
    } else {
      await notify.declined();
    }
    _asking = false;
    final then = _afterAsking;
    _afterAsking = null;
    if (then != null && mounted) unawaited(_openPath(then));
  }

  /// Opens a page of the app by its web path (a notification's link, the
  /// bell's): its conversation, else the tab it belongs to.
  Future<void> _openPath(String path) async {
    final uri = Uri.tryParse(path);
    if (uri == null || !mounted) return;
    // Not over the ask-once question (closing it would count as Not now).
    if (_asking) {
      _afterAsking = path;
      return;
    }
    final nav = Navigator.of(context);
    nav.popUntil((r) => r.isFirst);
    // A business's chat link: its card, and the person's own chat with it
    // (a business session is its person too, taskiem-for-everyone §8.4).
    final code = chatCodeOf(path);
    if (code != null) {
      unawaited(tkPush<void>(context, ChatLinkScreen(auth: _chats.auth, code: code)));
      return;
    }
    // A person's link (people-chatting §5.2): who it is, and the person's
    // own chat with them, over the business.
    final person = personLinkOf(path);
    if (person != null) {
      unawaited(tkPush<void>(context, PersonLinkScreen(auth: _chats.auth, code: person, openChat: _openPerson)));
      return;
    }
    // A group's link (people-chatting §9): the group, then Join, over the
    // business.
    final group = groupLinkCodeOf(path);
    if (group != null) {
      unawaited(tkPush<void>(context, GroupJoinScreen(auth: _chats.auth, code: group, openGroup: _openGroup)));
      return;
    }
    final route = routeOf(path);
    // A school's orders open over Today: School is in Orders' place.
    final overToday = _school && route.tab == tabOrders;
    _tabs.currentState?.show(overToday ? tabToday : route.tab);
    if (overToday && route.screen == RouteScreen.none) {
      nav.push(TkRoute<void>(pageBuilder: (_, _, _) => StorefrontOrdersPage(auth: _chats.auth)));
      return;
    }
    final auth = _chats.auth;
    final id = route.id;
    switch (route.screen) {
      case RouteScreen.none:
        return;
      case RouteScreen.customer:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => _OpenCustomer(chats: _chats, id: id, notify: widget.notify)));
      case RouteScreen.conversation:
        var c = _chats.conversations.where((x) => x.link == id).firstOrNull;
        if (c == null) {
          await _chats.load();
          if (!mounted) return;
          c = _chats.conversations.where((x) => x.link == id).firstOrNull;
        }
        if (c != null && mounted) _openConv(context, c);
      case RouteScreen.taskiem:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => _OpenTaskiem(chats: _chats)));
      case RouteScreen.money:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => MoneyPage(auth: auth)));
      case RouteScreen.invoice:
        openInvoice(context, auth, id);
      case RouteScreen.bill:
        openBill(context, auth, id);
      case RouteScreen.purchase:
        final p = purchaseRouteOf(id);
        openPurchase(context, auth, p.id, pay: p.pay);
      case RouteScreen.tradeOrder:
        openTradeOrder(context, auth, id);
      case RouteScreen.storefrontOrder:
        openStorefrontOrder(context, auth, id);
      case RouteScreen.ordersSettings:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => OrdersSettingsPage(auth: auth)));
      case RouteScreen.payments:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => SentPaymentsPage(auth: auth, open: id.isEmpty ? null : id)));
      case RouteScreen.paymentBatch:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => SentPaymentsPage(auth: auth, openBatch: id)));
      case RouteScreen.payroll:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => id.isEmpty ? PayrollPage(auth: auth, live: _live) : PayrollRunPage(auth: auth, run: id)));
      case RouteScreen.payrollPage:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => payrollPageOf(auth, id, live: _live) ?? PayrollPage(auth: auth, live: _live)));
      case RouteScreen.supportAccess:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => SupportAccessScreen(auth: auth)));
      case RouteScreen.pages:
        // A page, with the filters its link set (a Tell me message's button).
        final pg = pageRouteOf(id, pageFiltersOf);
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => id.isEmpty ? PagesPage(auth: auth) : PageScreen(auth: auth, name: pg.name, filters: pg.filters)));
      case RouteScreen.you:
        nav.push(TkRoute<void>(pageBuilder: (_, _, _) => MyChatScreen(data: MyChatData(auth, id, prefs: widget.prefs), notify: widget.notify)));
      case RouteScreen.youPage:
        // The rest of the person's own side: pushed over the business.
        final you = youRouteOf(id);
        if (you == null) return;
        unawaited(openYouPage(context, auth, you, open: _openMine, openPerson: _openPerson, openGroup: _openGroup));
    }
  }

  /// The person's own chat with a business, over the business (a business
  /// session is its person too).
  Future<void> _openMine(String chat, {String? notice, String draft = '', String? tool}) =>
      tkPush<void>(context, MyChatScreen(data: MyChatData(_chats.auth, chat, notice: notice, prefs: widget.prefs), draft: draft, notify: widget.notify, tool: tool));

  /// The person's own chat with a person, over the business: a shared
  /// card's Chat opens their chat with that business, and this phone's
  /// notifications of it show nothing while it is on the screen.
  Future<void> _openPerson(String chat, {PeopleChat? started}) =>
      tkPush<void>(context, PeopleChatScreen(data: PeopleChatData(_chats.auth, chat, started: started), notify: widget.notify, openBusiness: _openMine));

  /// One of the person's own groups, over the business.
  Future<void> _openGroup(String id, {String? focus}) =>
      tkPush<void>(context, GroupChatScreen(data: GroupChatData(_chats.auth, id, focus: focus), notify: widget.notify, openBusiness: _openMine, openPerson: _openPerson));

  @override
  void dispose() {
    if (voiceOpenList == _voiceList) voiceOpenList = null;
    widget.notify?.removeListener(_notified);
    widget.links?.removeListener(_linked);
    widget.shortcuts?.removeListener(_shortcut);
    if (shareInboxOn) sharedFiles.removeListener(_shared);
    if (_authWaited) widget.auth.removeListener(_authChanged);
    if (widget.notify?.onArrived == _arrived) widget.notify?.onArrived = null;
    WidgetsBinding.instance.removeObserver(this);
    Openers.linkedBusinesses = null;
    Openers.businessProfile = null;
    Openers.findBusiness = null;
    Openers.orderFrom = null;
    Openers.conversation = null;
    Openers.customer = null;
    // Stopped now; let go once the screens closed with this session (which
    // may still hold them this frame) are gone.
    _chats.follow(false);
    _live.stop();
    // Nothing more sent for this session (the next has its own queue).
    _voice.stop();
    VoiceTyping.detach(this);
    final chats = _chats, live = _live, voice = _voice, told = _told;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      told.dispose();
      chats.dispose();
      live.dispose();
      voice.dispose();
    });
    super.dispose();
  }

  /// A school (Schools on, and they may read it): School in Orders' place
  /// (docs/spec/mobile-app-look.md, "The school"); orders open from Today.
  bool get _school => widget.auth.me?.schools == true && widget.auth.can('school.read');

  /// A business that delivers for others (a rider, docs/spec/chat-riders.md)
  /// and works its orders: Deliveries in Orders' place (voice V6, §33).
  bool get _rider => widget.auth.me?.delivers == true && widget.auth.can('storefront.manage|order.handle');

  @override
  Widget build(BuildContext context) {
    // Someone with the gate role only: the gate is the app.
    if (widget.auth.me?.gateOnly == true) return GateScreen(auth: widget.auth, onSignOut: () => unawaited(signOutAsking(context, widget.auth)));
    // Someone with the Sales person role only: the order desk is the app.
    if (widget.auth.me?.salesOnly == true) return SalesDeskScreen(auth: widget.auth, onSignOut: () => unawaited(signOutAsking(context, widget.auth)));
    // The microphone only while voice is on and a speech service is set
    // up (A4); the settings page saving shows or hides it at once.
    return ValueListenableBuilder<bool>(
      valueListenable: _voice.mic,
      builder: (context, mic, _) => _tabsWith(mic),
    );
  }

  Widget _tabsWith(bool mic) {
    return HomeTabs(
      key: _tabs,
      count: () => _chats.tabCount,
      offline: widget.auth.transport.offline,
      updating: widget.auth.transport.updating,
      counted: _chats,
      // The microphone in the middle of the bar (D19), and what each
      // command came to, quietly over the page.
      middle: widget.auth.me?.gateOnly == true || !mic ? null : VoiceMicButton(queue: _voice, where: _voiceWhere, prefs: widget.prefs),
      above: VoiceNewsLines(queue: _voice, taken: _voicePays, onAction: _voiceNews, onOpen: (waiting) => _voiceList(waiting ? VoiceTab.phone : VoiceTab.all)),
      news: TermsLine(auth: widget.auth, child: AnnouncementLine(told: _told)),
      tabs: [
        (label: 'Chats', icon: 'b-chat', build: _chatsTab),
        // Today (the web's Home); Updates as WhatsApp's (status and
        // channels) is planned for later: docs/spec/mobile-app-updates.md.
        (label: 'Today', icon: 'b-home', build: (context) => TodayTab(auth: _chats.auth, onSearch: () => _searchAll(context), onWallet: () => _tabs.currentState?.show(tabWallet), onVoice: widget.auth.me?.gateOnly == true ? null : _voiceList, voiceQueue: _voice)),
        // The Wallet in Money's old place (the founder, 1 December 2026):
        // the balance and recent transactions, and Money (the period's
        // money in and out, invoices, bills, fees) from its card's button.
        (
          label: 'Wallet',
          icon: 'b-bank',
          build: (_) => WalletPage(auth: _chats.auth, tab: true),
        ),
        if (_school)
          (label: 'School', icon: 'b-school', build: (_) => SchoolTab(auth: _chats.auth))
        // A teacher who does not see the school's money: their results.
        else if (widget.auth.teacherOnly)
          (label: 'Results', icon: 'b-school', build: (_) => ResultsPage(auth: _chats.auth, tab: true))
        // A rider business (V6, docs/spec/voice.md §33): its Deliveries in
        // Orders' place, as School took it for a school.
        else if (_rider)
          (label: 'Deliveries', icon: 'b-bike', build: (_) => DeliveriesTab(auth: _chats.auth, queue: _voice))
        else
          (
            label: 'Orders',
            icon: 'b-box',
            build: (_) => OrdersTab(auth: _chats.auth),
          ),
      ],
    );
  }

  /// The tab a voice command is said on.
  String _voiceWhere() => switch (_tabs.currentState?.open ?? tabToday) {
    tabChats => 'chats',
    tabWallet => 'wallet',
    tabToday => 'today',
    _ when _school || widget.auth.teacherOnly => 'school',
    _ => _rider ? 'deliveries' : 'orders',
  };

  /// A payment just said opens its sheet by itself (§38), else its quiet
  /// line.
  bool _voicePays(VoiceNews n) {
    final context = _tabs.currentContext;
    if (context == null || !voicePayNow(context, _voice, n.command, _voiceWhere())) return false;
    unawaited(openVoicePay(context, widget.auth, n.command, onOpenPath: (p) => unawaited(_openPath(p))).whenComplete(_voice.refresh));
    return true;
  }

  /// A quiet line's action (§5 step 4): Undo undoes, asked first; Pay
  /// opens the payment; Check, Answer and See open that command.
  void _voiceNews(VoiceNews n) {
    final context = _tabs.currentContext;
    if (context == null) return;
    unawaited(voiceNewsAction(context, _voice, n, onOpenPath: (p) => unawaited(_openPath(p))));
  }

  /// The voice list; a payment ready opens straight to Pay.
  void _voiceList(VoiceTab tab, [VoiceNews? news]) {
    if (news?.action == 'Pay') return _voiceNews(news!);
    final context = _tabs.currentContext;
    if (context == null) return;
    tkPush<void>(context, VoiceListPage(queue: _voice, tab: tab, onOpenPath: (p) => unawaited(_openPath(p))));
  }

  /// Search everywhere (menus-everywhere.md §6), over [context]: a chat or
  /// a customer found opens by its path, as a notification's would.
  void _searchAll(BuildContext context) => unawaited(openSearchEverywhere(context, _chats, onPath: (p) => unawaited(_openPath(p))));

  void _profile(BuildContext context, {String back = 'Back to Chat'}) => Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => ProfileScreen(chats: _chats, backLabel: back),
  ));

  void _openConv(BuildContext context, LinkConversation c) => Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => _Open(chats: _chats, conv: c, notify: widget.notify),
  ));

  /// Linked businesses, over [context].
  void _links(BuildContext context) => Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => LinksScreen(
      chats: _chats,
      onProfile: () => _profile(context, back: 'Back to Linked businesses'),
      // No links yet: Find a business, over this page.
      onFind: (links) => showExplore(links, chats: _chats, onOpen: (c) => _openConv(context, c)),
    ),
  ));

  Widget _chatsTab(BuildContext context) {
    return ChatsScreen(
      data: _chats,
      onLinks: () => _links(context),
      onSearchAll: () => _searchAll(context),
      // You and the person's other businesses (taskiem-for-everyone §6).
      onSwitch: () => showSwitcher(context, widget.auth),
      onProfile: () => _profile(context),
      onMenu: () => Navigator.of(context).push(TkRoute<void>(
        pageBuilder: (_, _, _) => SignedInScreen(auth: widget.auth, prefs: widget.prefs, unlocker: widget.unlocker, notify: widget.notify),
      )),
      // A conversation slides in over the list, as a phone's chats do.
      onOpenTaskiem: () => Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => _OpenTaskiem(chats: _chats),
      )),
      onOpenCustomer: (c) => Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => _OpenCustomer(chats: _chats, id: c.id, notify: widget.notify),
      )),
      onOpen: (c) => _openConv(context, c),
      onOpenAt: (c, message) => Navigator.of(context).push(TkRoute<void>(
    pageBuilder: (_, _, _) => _Open(chats: _chats, conv: c, focus: message, notify: widget.notify),
      )),
    );
  }
}

/// An open conversation: its data lives while it is open.
class _Open extends StatefulWidget {
  const _Open({required this.chats, required this.conv, this.focus, this.notify});
  final ChatsData chats;
  final LinkConversation conv;
  final PhoneNotifications? notify;

  /// Opened at this message.
  final String? focus;

  @override
  State<_Open> createState() => _OpenState();
}

class _OpenState extends State<_Open> {
  late final ConversationData _data = ConversationData(widget.chats, widget.conv, focus: widget.focus);

  @override
  void initState() {
    super.initState();
    // On the screen: its notifications show nothing while it is.
    widget.notify?.show(widget.conv.link, this);
  }

  @override
  void dispose() {
    widget.notify?.unshow(this);
    _data.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => ConversationScreen(
    data: _data,
    // A business tagged in a message: its conversation, in this one's place.
    onOpenLink: (link) {
      // "Open" on a save's toast: Taskiem's conversation, in this one's place.
      if (link == 'taskiem') {
        Navigator.of(context).pushReplacement(TkRoute<void>(
          // In this one's place at once; Back slides it out as any chat.
          transitionDuration: Duration.zero,
          pageBuilder: (_, _, _) => _OpenTaskiem(chats: widget.chats),
        ));
        return;
      }
      final c = widget.chats.conversations.where((c) => c.link == link).firstOrNull;
      if (c == null) return;
      Navigator.of(context).pushReplacement(TkRoute<void>(
        // In this one's place at once; Back slides it out as any chat.
        transitionDuration: Duration.zero,
        pageBuilder: (_, _, _) => _Open(chats: widget.chats, conv: c, notify: widget.notify),
      ));
    },
  );
}

/// Taskiem's conversation, open: its data lives while it is open.
class _OpenTaskiem extends StatefulWidget {
  const _OpenTaskiem({required this.chats, this.openTool});
  final ChatsData chats;
  final ToolToOpen? openTool;

  @override
  State<_OpenTaskiem> createState() => _OpenTaskiemState();
}

class _OpenTaskiemState extends State<_OpenTaskiem> {
  late final TaskiemData _data = TaskiemData(widget.chats);

  @override
  void dispose() {
    _data.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => TaskiemScreen(
    data: _data,
    openTool: widget.openTool,
    onOpenCustomer: (id) => Navigator.of(context).pushReplacement(TkRoute<void>(
      // In this one's place at once; Back slides it out as any chat.
      transitionDuration: Duration.zero,
      pageBuilder: (_, _, _) => _OpenCustomer(chats: widget.chats, id: id),
    )),
    onOpenLink: (c) => Navigator.of(context).pushReplacement(TkRoute<void>(
      // In this one's place at once; Back slides it out as any chat.
      transitionDuration: Duration.zero,
      pageBuilder: (_, _, _) => _Open(chats: widget.chats, conv: c),
    )),
  );
}

/// A customer's conversation, open: its data lives while it is open.
class _OpenCustomer extends StatefulWidget {
  const _OpenCustomer({required this.chats, required this.id, this.notify});
  final ChatsData chats;
  final String id;
  final PhoneNotifications? notify;

  @override
  State<_OpenCustomer> createState() => _OpenCustomerState();
}

class _OpenCustomerState extends State<_OpenCustomer> {
  late final CustomerData _data = CustomerData(widget.chats, widget.id);
  String? _tag;

  @override
  void initState() {
    super.initState();
    _showTag();
    _data.addListener(_showTag);
  }

  /// The customer's notifications are held back while they are open, by
  /// their own id (a pair's is the app thread's, the tag the server gives),
  /// whichever line's id opened them.
  void _showTag() {
    final tag = 'c-${_data.threadId}';
    if (tag == _tag) return;
    _tag = tag;
    widget.notify?.show(tag, this);
  }

  @override
  void dispose() {
    _data.removeListener(_showTag);
    widget.notify?.unshow(this);
    _data.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => CustomerScreen(data: _data);
}

/// The app's first screen while it opens: the Taskiem mark on pine, the
/// size and place the phone's start screen draws it (android/…/values-v31:
/// the launcher icon's foreground, its glyph about 100 dp wide).
class _Opening extends StatelessWidget {
  const _Opening();

  @override
  Widget build(BuildContext context) => ColoredBox(
    color: TkTheme.tokens(context).brand,
    child: Center(
      child: Semantics(
        label: 'Taskiem is opening',
        // The glyph sits a little right of and above the middle of the mark's
        // square; the start screen centres the glyph's own box.
        child: Transform.translate(
          offset: const Offset(-10, 3),
          child: SvgPicture.asset('assets/brand/mark.svg', width: 172, height: 172),
        ),
      ),
    ),
  );
}
