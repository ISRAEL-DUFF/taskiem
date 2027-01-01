// You's settings for the person's own account (docs/spec/taskiem-for-
// everyone.md §7, §14; "As built: stage 3, Orders and account review
// fixes"): their photo (only they see it: businesses never do), which
// notifications businesses may send them, the privacy page (what
// businesses see, which have their number, how to ask one to erase it),
// and deleting the account with a fresh proof.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/notify.dart' show PhoneNotifications;
import '../app/passkey.dart' show PasskeyCancelled, passkeys;
import '../app/phone.dart' show keepPhonesWhole, showPhone;
import '../app/this_year.dart';
import '../chat/approve.dart' show TkTextBox;
import '../chat/composer.dart' show Pickers;
import '../chat/my_chat.dart';
import '../kit/api_image.dart';
import '../kit/forms.dart' show TkSwitch;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/look.dart';
import '../kit/open.dart';
import '../kit/open_money.dart' show TkGoes, TkQuiet, tkOnLine;
import '../kit/open_settings.dart' show TkEndWords, TkMiddleWords, TkNotLoaded, TkPageSays;
import '../kit/page.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../chat/groups.dart' show askSure;
import '../kit/sheet.dart' show TkCta, TkKitField;
import 'sign_in.dart' show CodeBoxes;
import 'test_code.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'second_proof.dart';
import 'signed_in.dart' show NotificationsPage, noGoogleWords;

// --- the photo ---

/// The person's photo's address (`user.photo.url`), or null.
String? myPhotoUrl(Me? me) {
  final p = me?.user?.photo;
  return p is Map && p['url'] is String ? p['url'] as String : null;
}

/// The person's photo, or their letters on a face.
class MyFace extends StatelessWidget {
  const MyFace({super.key, required this.auth, this.size = 72});
  final Auth auth;
  final double size;

  @override
  Widget build(BuildContext context) {
    final url = myPhotoUrl(auth.me);
    final name = auth.me?.user?.name ?? '';
    return ExcludeSemantics(
      child: SizedBox(
        width: size,
        height: size,
        child: url != null
            ? ClipOval(child: ApiImage(transport: auth.transport, path: url, width: size, height: size))
            : TkFace(tkInitials(name.isEmpty ? '?' : name), size: size, colors: tkFaceFor(name)),
      ),
    );
  }
}

/// The photo on You's settings: change it, or take it away. Only the
/// person sees it.
class MyPhotoCard extends StatefulWidget {
  const MyPhotoCard({super.key, required this.auth, this.pickers = const Pickers(), this.name, this.lines = const [], this.onQr});
  final Auth auth;

  /// Your link and QR code, as the QR at the end of WhatsApp's profile row.
  final VoidCallback? onQr;
  final Pickers pickers;

  /// As the top of Settings (main's YouCard): the name beside the face,
  /// and lines under it (the phone, the email).
  final String? name;
  final List<String> lines;

  @override
  State<MyPhotoCard> createState() => _MyPhotoCardState();
}

class _MyPhotoCardState extends State<MyPhotoCard> {
  bool _busy = false;

  Future<void> _run(Future<void> Function() f, String done) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await f();
      await widget.auth.refreshMe();
      if (mounted) showTkToast(context, done);
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.status == 413 ? 'That photo is too large. Try a smaller one.' : e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _change() async {
    final PickedPhoto f;
    try {
      final got = await widget.pickers.photo(side: 1600);
      if (got == null || !mounted) return;
      f = (bytes: got.bytes, type: got.type, name: got.name);
    } on Object {
      if (mounted) showTkToast(context, 'Taskiem could not open your photos. Allow it in your phone’s settings, then try again.', error: true);
      return;
    }
    await _run(
      () => widget.auth.transport.upload('/v1/me/photo', method: 'PUT', bytes: f.bytes, filename: f.name.isEmpty ? 'photo.jpg' : f.name, type: f.type),
      'Your photo is saved',
    );
  }

  Future<void> _remove() async {
    final yes = await askSure(context, title: 'Remove your photo?', ok: 'Remove photo', danger: true, icon: 'b-image', cancel: 'Keep it');
    if (yes && mounted) await _run(widget.auth.api.deleteMyPhoto, 'Your photo is removed');
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final has = myPhotoUrl(widget.auth.me) != null;
    const note = 'Only you see your photo. Businesses never do.';
    // Calm (docs/spec/mobile-app-look.md, Settings), as WhatsApp's profile
    // row: the face, the name and the phone, the photo's words as green
    // links under them, the QR at the end.
    final links = Wrap(
      spacing: 16,
      children: [
        Semantics(
          hint: note,
          child: TkLink(label: _busy ? 'Saving…' : (has ? 'Change photo' : 'Add a photo'), bold: true, onTap: _busy ? null : _change),
        ),
        if (has) TkLink(label: 'Remove', bold: true, onTap: _busy ? null : _remove),
      ],
    );
    final open = TkOpen.on(context);
    return Row(
      children: [
        MyFace(auth: widget.auth, size: open ? 72 : 64),
        const SizedBox(width: 16),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (widget.name != null) ...[
                Text(widget.name!, maxLines: 2, overflow: TextOverflow.ellipsis, style: open ? tkOpenType(widget.name!, size: 25, color: t.text) : tkText(size: 20, weight: 500, lineHeight: 1.25, color: t.text)),
                for (final l in widget.lines) Text(l, maxLines: 2, overflow: TextOverflow.ellipsis, style: tkText(size: 14.5, color: t.muted)),
                links,
              ] else ...[
                links,
                Text(note, style: tkText(size: 12.5, lineHeight: 1.35, color: t.muted)),
              ],
            ],
          ),
        ),
        if (widget.onQr != null)
          TkHeadButton(icon: 'b-qr', label: 'Your link and QR code', onTap: widget.onQr!),
      ],
    );
  }
}

typedef PickedPhoto = ({List<int> bytes, String type, String name});

// --- notifications ---

/// Which notifications businesses may send the person (`GET`/`PUT
/// /v1/me/notifications`, for every phone they use), with this phone's own
/// switch above them.
class YouNotificationsPage extends StatefulWidget {
  const YouNotificationsPage({super.key, required this.auth, this.notify});
  final Auth auth;
  final PhoneNotifications? notify;

  @override
  State<YouNotificationsPage> createState() => _YouNotificationsPageState();
}

class _YouNotificationsPageState extends State<YouNotificationsPage> {
  YouNotifications? _n;
  String? _error;
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// How many choices were made: an answer asked for before one is old.
  int _made = 0;

  Future<void> _load() async {
    final made = _made;
    try {
      final n = await widget.auth.api.myNotifications();
      if (mounted) setState(() => (_n = made == _made ? n : _n, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  static YouNotifications _with(YouNotifications n, {bool? messages, bool? updates, bool? offers, bool? people, bool? requests, bool? groups, bool? money, bool? balance}) =>
      YouNotifications(
    messages: messages ?? n.messages,
    updates: updates ?? n.updates,
    offers: offers ?? n.offers,
    groups: groups ?? n.groups,
    people: people ?? n.people,
    requests: requests ?? n.requests,
    money: money ?? n.money,
    balance: balance ?? n.balance,
  );

  /// One kind on or off: shown at once, put back if refused.
  Future<void> _set(PutMyNotificationsRequest body, YouNotifications shown) async {
    final was = _n;
    _made++;
    setState(() => (_n = shown, _busy = true));
    try {
      final n = await widget.auth.api.putMyNotifications(body: body);
      if (mounted) setState(() => _n = n);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _n = was);
      showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// One kind: a switch at its row's end; the row turns it too.
  Widget _turn(String icon, String title, String line, bool on, ValueChanged<bool>? set) => TkListRow(
    title: title,
    sub: line,
    subLines: 5,
    icon: icon,
    trailing: TkSwitch(label: title, on: on, onChanged: set),
    onTap: set == null ? null : () => set(!on),
  );

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final n = _n;
    final notify = widget.notify;
    ValueChanged<bool>? put(PutMyNotificationsRequest Function(bool) body, YouNotifications Function(bool) shown) => _busy ? null : (v) => _set(body(v), shown(v));
    return TkPageScreen(
      title: 'Notifications',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      children: [
        if (notify != null)
          ListenableBuilder(
            listenable: notify,
            builder: (context, _) {
              if (notify.available != true && !notify.noGoogle) return const SizedBox.shrink();
              return TkSection(
                title: 'This phone',
                inset: 56,
                children: [
                  if (notify.noGoogle)
                    const Padding(padding: EdgeInsets.only(top: 6), child: TkQuiet(noGoogleWords))
                  else ...[
                    _turn(
                      'b-device',
                      'Notify me on this phone',
                      notify.isOn ? 'Businesses’ news comes to this phone as you choose below' : 'This phone gets none until you turn this on',
                      notify.isOn,
                      notify.busy ? null : (v) => v ? notify.turnOn() : notify.turnOff(),
                    ),
                    TkListRow(
                      title: 'What this phone tells you',
                      sub: 'Chats, orders, what a message says',
                      icon: 'b-eye',
                      trailing: const TkGoes(),
                      onTap: () => tkPush<void>(
                        context,
                        NotificationsPage(notify: notify, title: 'What this phone tells you', backLabel: 'Back to Notifications'),
                      ),
                    ),
                  ],
                ],
              );
            },
          ),
        if (_error != null) n == null ? TkNotLoaded('Couldn’t load your notifications', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (n == null && _error == null) const TkLoading(label: 'Loading your notifications…'),
        if (n != null) ...[
          TkSection(
            title: 'What businesses may tell you',
            inset: 56,
            children: [
              _turn('b-chat', 'Messages', 'When someone at a business writes to you', n.messages, put((v) => PutMyNotificationsRequest(messages: v), (v) => _with(n, messages: v))),
              _turn('b-bell', 'Updates', 'News of your orders and bookings', n.updates, put((v) => PutMyNotificationsRequest(updates: v), (v) => _with(n, updates: v))),
              _turn('b-tag', 'Offers', 'From businesses you said yes to', n.offers, put((v) => PutMyNotificationsRequest(offers: v), (v) => _with(n, offers: v))),
            ],
          ),
          // People chats (people-chatting §13): a person's message, and a
          // stranger's first message waiting in Requests. Groups (§9, §13):
          // their messages; a mention still comes in a muted group unless
          // turned off there (A7). Invites to groups come with message
          // requests.
          TkSection(
            title: 'Chats with people',
            inset: 56,
            children: [
              _turn('b-person', 'Messages from people', 'When someone you chat with writes to you', n.people, put((v) => PutMyNotificationsRequest(people: v), (v) => _with(n, people: v))),
              _turn('b-hand', 'Message requests', 'When someone new writes to you first', n.requests, put((v) => PutMyNotificationsRequest(requests: v), (v) => _with(n, requests: v))),
              _turn('b-group', 'Groups', 'New messages in your groups. Invites come with message requests', n.groups, put((v) => PutMyNotificationsRequest(groups: v), (v) => _with(n, groups: v))),
            ],
          ),
          // Your own wallet (personal-money.md): money coming in, and what
          // the wallet holds said with it. A payment that did not go, how a
          // withdrawal ended, and a change to your bank account are always
          // told.
          TkSection(
            title: 'Your wallet',
            inset: 56,
            children: [
              _turn('b-money-in', 'Money coming in', 'When money comes into your Taskiem wallet', n.money, put((v) => PutMyNotificationsRequest(money: v), (v) => _with(n, money: v))),
              _turn('b-eye', 'Show my balance', 'With money coming in. Anyone who sees your phone can read it', n.balance, put((v) => PutMyNotificationsRequest(balance: v), (v) => _with(n, balance: v))),
            ],
          ),
          const TkQuiet('Payments that did not go and new sign-ins to your account are always told.'),
          const TkQuiet('These are for every phone you use Taskiem on. What is turned off still waits for you in the chat.'),
        ],
      ],
    );
  }
}

// --- privacy ---

/// The words a request to erase starts with.
const eraseDraft = 'Hello, please erase the details you keep about me: ';

/// What businesses see of the person, which have their number, and how to
/// ask one to erase it (`GET /v1/me/privacy`).
class YouPrivacyPage extends StatefulWidget {
  const YouPrivacyPage({super.key, required this.auth, required this.onOpenChat, this.now = DateTime.now});
  final Auth auth;
  final OpenMyChat onOpenChat;
  final DateTime Function() now;

  @override
  State<YouPrivacyPage> createState() => _YouPrivacyPageState();
}

class _YouPrivacyPageState extends State<YouPrivacyPage> {
  MyPrivacyResponse? _p;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final p = await widget.auth.api.myPrivacy();
      if (mounted) setState(() => (_p = p, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  String _line(MyPrivacyResponseBusinessesItem b) {
    final last = b.lastOrderAt is String ? DateTime.tryParse(b.lastOrderAt as String) : null;
    return [
      if (b.orders > 0) b.orders == 1 ? '1 order' : '${b.orders} orders',
      if (last != null) 'last ${dayLabelOf(last, widget.now())}',
      if (b.orders == 0 && b.chatId is String) 'You chat with them',
    ].join(' · ');
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final p = _p;
    final phone = p?.shownToBusinesses.phone;
    // What a business sees, each with its words at the row's end.
    Widget seen(String icon, String title, String words) => TkListRow(title: title, icon: icon, chevron: false, trailing: TkEndWords(words));
    return TkPageScreen(
      title: 'Privacy',
      backLabel: 'Back to Settings',
      onRefresh: _load,
      children: [
        if (_error != null) p == null ? TkNotLoaded('Couldn’t load this page', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (p == null && _error == null) const TkLoading(label: 'Loading…'),
        if (p != null) ...[
          TkSection(
            title: 'What businesses see',
            inset: 56,
            children: [
              seen('b-person', 'Your name', p.shownToBusinesses.name.isEmpty ? 'No name yet' : p.shownToBusinesses.name),
              seen('b-phone', 'Your phone', phone is String && phone.isNotEmpty ? showPhone(phone) : 'No phone on your account'),
              seen('b-image', 'Your photo', 'Never. Only you see it.'),
            ],
          ),
          const TkQuiet('A business sees these when you chat with it or order from it.'),
          TkSection(
            title: 'Businesses that have your number',
            count: p.businesses.isEmpty ? null : p.businesses.length,
            inset: 66,
            children: [
              if (p.businesses.isEmpty)
                const TkListRow(title: 'None yet', sub: 'A business has your number once you chat with it or order from it.', subLines: 3, icon: 'b-store', chevron: false)
              else
                for (final b in p.businesses)
                  TkListRow(
                    key: ValueKey('privacy ${b.businessId}'),
                    title: b.business,
                    titleLines: 2,
                    sub: _line(b),
                    merge: false,
                    trailing: TkInWords(
                      label: 'Ask to erase',
                      semantics: 'Ask ${b.business} to erase your details',
                      size: 15,
                      room: const EdgeInsets.symmetric(vertical: 14),
                      onTap: () => _erase(b),
                    ),
                    alsoTaps: () => _erase(b),
                  ),
            ],
          ),
          TkSection(
            title: 'Having your details erased',
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 6, 4, 0),
                child: Text(p.erase.words, style: tkText(size: 16, lineHeight: 1.45, color: TkTheme.tokens(context).text)),
              ),
            ],
          ),
          const TkQuiet('Ask to erase opens your chat with that business, the request written for you.'),
        ],
      ],
    );
  }

  void _erase(MyPrivacyResponseBusinessesItem b) => chatWithBusiness(
    context,
    widget.auth,
    widget.onOpenChat,
    business: b.businessId,
    chat: b.chatId is String ? b.chatId as String : null,
    from: 'order',
    draft: eraseDraft,
  );
}

/// The day and month ("15 Nov"), with the year when it is not this one.
String dayLabelOf(DateTime d, DateTime now) {
  final l = d.toLocal(), n = now.toLocal();
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return '${l.day} ${months[l.month - 1]}${l.year == thisYear(n) ? '' : ' ${l.year}'}';
}

// --- deleting the account ---

/// A refusal to delete, in a person's words (the server's sentence, the
/// businesses named).
String deleteProblem(Object e) {
  if (e is ApiError) {
    final names = (e.body['businesses'] as List?)?.whereType<String>().toList() ?? const <String>[];
    final list = names.isEmpty ? '' : names.length == 1 ? names.first : '${names.sublist(0, names.length - 1).join(', ')} and ${names.last}';
    if (e.has('owns_business')) {
      return 'You own ${list.isEmpty ? 'a business' : list} on Taskiem. Close it, or make someone else its owner and ask them to remove you, before you delete your account.';
    }
    if (e.has('in_business')) {
      return 'You are part of ${list.isEmpty ? 'a business' : list} on Taskiem. Ask its owner to remove you, then delete your account.';
    }
    if (e.status == 429) return 'Too many tries. Wait a moment and try again.';
  }
  return sayFailure(e);
}

enum _Proof { code, password }

/// Delete your account (§14): what goes and what the businesses keep, a
/// fresh proof (a code to the phone, the passkey, or the password), then
/// `POST /v1/me/delete`; on success the phone forgets everything of theirs.
class DeleteAccountScreen extends StatefulWidget {
  const DeleteAccountScreen({super.key, required this.auth});
  final Auth auth;

  @override
  State<DeleteAccountScreen> createState() => _DeleteAccountScreenState();
}

class _DeleteAccountScreenState extends State<DeleteAccountScreen> {
  _Proof? _way;
  final _code = TextEditingController();
  final _password = TextEditingController();
  String? _sentVia;

  /// Staging's test mode: the code itself (TestCodeCallout).
  String? _testCode;
  bool _busy = false;
  String? _error;

  /// Why it cannot be deleted yet (a business owned or joined).
  String? _blocked;

  @override
  void dispose() {
    _code.dispose();
    _password.dispose();
    super.dispose();
  }

  /// The phone a code goes to, as it was when the page opened (once deleted,
  /// the account is gone from the phone before the page is).
  late final String? _phone = widget.auth.me?.user?.phone is String ? widget.auth.me!.user!.phone as String : null;
  bool get _hasPhone => _phone != null;

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null));
    try {
      await f();
    } on PasskeyCancelled {
      // Put away: nothing to say.
    } on ApiError catch (e) {
      if (!mounted) return;
      if (e.has('owns_business') || e.has('in_business')) {
        setState(() => _blocked = deleteProblem(e));
      } else {
        setState(() => _error = deleteProblem(e));
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _sendCode({bool sms = false}) => _run(() async {
    final r = await widget.auth.api.deleteAccountStart(body: DeleteAccountStartRequest(via: sms ? 'sms' : null));
    if (!mounted) return;
    _code.clear();
    setState(() => (_way = _Proof.code, _sentVia = r.sentVia, _testCode = r.testCode));
  });

  /// The deletion itself, with [proof]; a phone that must first prove it is
  /// the person's (a second proof) does that, then it goes on.
  Future<void> _delete(DeleteAccountRequest proof) async {
    final yes = await askSure(
      context,
      title: 'Delete your account?',
      body: 'This cannot be undone.',
      ok: 'Delete my account',
      danger: true,
      icon: 'b-trash',
      cancel: 'Keep my account',
    );
    if (!yes || !mounted) return;
    await _run(() async {
      try {
        await widget.auth.api.deleteAccount(body: proof);
      } on ApiError catch (e) {
        if (!e.has('second_proof_required') || !mounted) rethrow;
        await showSecondProof(context, widget.auth, ways: ProofWays.of(e.body['ways']), onProved: () async {
          await widget.auth.api.deleteAccount(body: proof);
          await _gone();
        });
        return;
      }
      await _gone();
    });
  }

  /// Deleted: signed out here, and nothing of theirs left on the phone
  /// (its chats, its notifications' keys and shown notifications).
  Future<void> _gone() async {
    if (mounted) showTkToast(context, 'Your account is deleted.');
    await widget.auth.forgetDeleted();
  }

  void _withCode() {
    final code = _code.text.trim();
    if (code.length != 6) return setState(() => _error = 'Type the 6 numbers of the code.');
    unawaited(_delete(DeleteAccountRequest(confirm: true, code: code)));
  }

  void _withPassword() {
    final pw = _password.text;
    if (pw.isEmpty) return setState(() => _error = 'Type your password.');
    unawaited(_delete(DeleteAccountRequest(confirm: true, password: pw)));
  }

  void _withPasskey() => _run(() async {
    final options = await widget.auth.api.deleteAccountPasskeyOptions();
    final credential = await passkeys.get(options.publicKey);
    if (!mounted) return;
    setState(() => _busy = false);
    await _delete(DeleteAccountRequest(confirm: true, credential: PasskeyCredential.fromJson(credential)));
  });

  @override
  void initState() {
    super.initState();
    // Delete waits for the whole code.
    _code.addListener(() => setState(() {}));
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  /// Where the code went, under Type the code.
  String _sentWords() {
    final phone = showPhone(_phone ?? '');
    return _sentVia == null ? 'Sent to $phone.' : '${sentToWords(_sentVia, phone)}.';
  }

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final way = _blocked == null ? _way : null;
    // Large text: at the page's end, as the foot would leave no room for
    // what is typed over the keyboard.
    final large = MediaQuery.textScalerOf(context).scale(10) > 13;
    final acts = Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkCta(
          label: _busy ? 'Deleting…' : 'Delete my account',
          danger: true,
          onTap: _busy || (way == _Proof.code && _code.text.trim().length != 6) ? null : (way == _Proof.code ? _withCode : _withPassword),
        ),
        TkMiddleWords('Another way', onTap: _busy ? null : () => setState(() => (_way = null, _error = null))),
      ],
    );
    return TkPageScreen(
      title: 'Delete your account',
      backLabel: 'Back to Settings',
      foot: way == null || large ? null : acts,
      children: switch (way) {
        null => [
          if (_blocked != null)
            Semantics(
              liveRegion: true,
              child: TkCallout(leading: TkSquare('b-alert', color: look.orange), title: 'Not yet', sub: _blocked!, subLines: 8, color: look.orange),
            ),
          TkSection(
            title: 'What happens',
            inset: 56,
            children: [
              // Each as a row, said whole (the review, 22 December 2026).
              for (final (icon, title, sub) in const [
                ('b-trash', 'Your things are deleted', 'Your chats, saved addresses, photo and notification choices; you are signed out everywhere'),
                ('b-store', 'Each business you chat with is told', '“This customer left Taskiem.”'),
                ('b-file', 'Businesses keep their own records', 'Of your orders and chats, as the law asks of them. To have those erased, ask each one first (Privacy)'),
              ])
                TkListRow(title: title, titleLines: 3, sub: sub, subLines: 6, icon: icon, chevron: false),
              const TkListRow(title: 'This cannot be undone', titleLines: 2, icon: 'b-alert', danger: true, chevron: false),
            ],
          ),
          if (_error != null) TkErrorBox(_error!),
          if (_blocked == null)
            TkSection(
              title: 'Confirm it is you',
              inset: 56,
              children: [
                if (_hasPhone)
                  TkListRow(title: _busy ? 'Sending…' : 'Send a code to ${keepPhonesWhole(showPhone(_phone!))}', titleLines: 3, icon: 'b-phone', trailing: const TkGoes(), onTap: _busy ? null : _sendCode),
                TkListRow(title: 'Use my passkey', icon: 'b-key', trailing: const TkGoes(), onTap: _busy ? null : _withPasskey),
                TkListRow(title: 'Use my password', icon: 'b-lock', trailing: const TkGoes(), onTap: _busy ? null : () => setState(() => (_way = _Proof.password, _error = null))),
              ],
            ),
        ],
        _Proof.code => [
          Semantics(liveRegion: true, container: true, child: TkPageSays('Type the code', line: keepPhonesWhole(_sentWords()))),
          if (_testCode case final code?) TestCodeCallout(code: code, onFill: _busy ? null : () => setState(() => _code.text = code)),
          tkOnLine(CodeBoxes(key: const ValueKey('delete-code'), controller: _code, lined: true)),
          if (_error != null) TkErrorBox(_error!),
          if (_sentVia != 'sms' && !testModeVia(_sentVia))
            TkWordsLine(tkOnLine(TkInWords(label: 'Send by SMS instead', size: 15.5, flush: true, onTap: _busy ? null : () => _sendCode(sms: true)))),
          _onceMore(context),
          if (large) acts,
        ],
        _Proof.password => [
          const TkPageSays('Your password'),
          TkFormGroup(children: [TkKitField(label: 'Password', child: TkTextBox(key: const ValueKey('delete-password'), controller: _password, secret: true))]),
          if (_error != null) TkErrorBox(_error!),
          _onceMore(context),
          if (large) acts,
        ],
      },
    );
  }

  /// Under the proof: what the button does, and that it asks again.
  Widget _onceMore(BuildContext context) => TkCallout(
    leading: TkSquare('b-alert', color: TkLook.of(context).red),
    title: 'This cannot be undone',
    sub: 'You are asked once more before it goes.',
    color: TkLook.of(context).orange,
  );
}
