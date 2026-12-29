// Customer chats (docs/spec/taskiem-for-everyone.md §8.2, §8.6, §12, §15),
// from Settings > Customers > Customer chats and the chat's Customers tool,
// in the open look (docs/spec/mobile-app-look.md, "Settings and voice"):
// your chat link with its QR code to print, the words to paste (to the
// phone's share sheet), **Make a new link** (the old one says "This link no
// longer works" for 30 days); whether the business takes chats (never while
// its Orders area is off), its shop's chat button, the link at the end of
// updates on Taskiem's number; Chat on WhatsApp on the link, for a business
// with its own number (§11, `link_whatsapp`); the closed reply and its words, Needs you,
// and telling the owner; and **Send an offer** to every customer who said
// yes to offers.

import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/lock.dart' show stepOut;
import '../app/session.dart' show uuid4;
import '../kit/forms.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart';
import '../kit/modal.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart' show TkPageScreen;
import '../kit/round_actions.dart' show TkRoundAction;
import 'groups.dart' show askSure;
import '../kit/sheet.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'customer.dart' show phoneWords;
import 'my_chat.dart' show sayFailure;
import '../kit/boxes.dart' show TkBoxesWait;

/// Hands words to the phone's share sheet. A test stands in for it.
Future<void> Function(String words) shareWords = (words) async {
  await stepOut(() => SharePlus.instance.share(ShareParams(text: words)));
};

/// The closed reply Taskiem sends when the business has no words of its own.
const closedDefault = 'We’re closed now. We open at 9:00 and will answer then.';

/// Copies the link, and says so.
Future<void> copyLink(BuildContext context, String url) async {
  await Clipboard.setData(ClipboardData(text: url));
  if (context.mounted) showTkToast(context, 'Copied');
}

class ChatLinkPage extends StatefulWidget {
  const ChatLinkPage({super.key, required this.auth});
  final Auth auth;

  @override
  State<ChatLinkPage> createState() => _ChatLinkPageState();
}

class _ChatLinkPageState extends State<ChatLinkPage> {
  ChatLink? _link;
  Uint8List? _qr;
  CustomerChatSettings? _replies;
  String? _error;
  String? _repliesError;
  bool _busy = false;
  final _words = TextEditingController();

  Auth get _auth => widget.auth;
  bool get _manage => _auth.can('storefront.manage');

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _words.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    await Future.wait([
      () async {
        try {
          final l = await _auth.api.getChatLink();
          if (!mounted) return;
          setState(() => (_link = l, _error = null));
          await _loadQr(l);
        } on Object catch (e) {
          if (mounted) setState(() => _error = sayFailure(e));
        }
      }(),
      _loadReplies(),
    ]);
  }

  /// How customers are answered: not read, its place says so.
  Future<void> _loadReplies() async {
    try {
      final r = await _auth.api.getCustomerChatSettings();
      if (!mounted) return;
      setState(() => (_replies = r, _repliesError = null));
      _words.text = r.closedWords;
    } on Object catch (e) {
      // Not theirs to see: the page goes without them.
      if (mounted && !(e is ApiError && (e.status == 403 || e.status == 404))) setState(() => _repliesError = sayFailure(e));
    }
  }

  Future<void> _loadQr(ChatLink l) async {
    try {
      final b = await _auth.transport.bytes('${l.qr}${l.qr.contains('?') ? '&' : '?'}format=png');
      // A new link made meanwhile has its own code.
      if (mounted && _link?.qr == l.qr && _link?.code == l.code) setState(() => _qr = Uint8List.fromList(b));
    } on Object {
      // The link and its words still show.
    }
  }

  Future<void> _run(Future<void> Function() f, {String? done}) async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null));
    try {
      await f();
      if (done != null && mounted) showTkToast(context, done);
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _newLink() async {
    final yes = await askSure(
      context,
      title: 'Make a new link?',
      body: 'Your old link will say “This link no longer works” for 30 days. Your shop page gets the new one. Chats already open go on.',
      ok: 'Make a new link',
      icon: 'link',
    );
    if (!yes) return;
    await _run(() async {
      final l = await _auth.api.newChatLink();
      if (!mounted) return;
      setState(() => (_link = l, _qr = null));
      await _loadQr(l);
    }, done: 'Your new link is ready');
  }

  Future<void> _settings(PutChatSettingsRequest body) => _run(() async {
    final s = await _auth.api.putChatSettings(body: body);
    final l = _link;
    if (l != null && mounted) setState(() => _link = ChatLink(code: l.code, createdAt: l.createdAt, qr: l.qr, settings: s, url: l.url, words: l.words));
  }, done: 'Saved');

  Future<void> _replyWith(PutCustomerChatSettingsRequest body) => _run(() async {
    final r = await _auth.api.putCustomerChatSettings(body: body);
    if (mounted) setState(() => _replies = r);
  }, done: 'Saved');

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final l = _link;
    final s = l?.settings;
    final r = _replies;
    final can = _manage && !_busy;
    final ordersOff = s?.ordersOff == true;
    return TkPageScreen(
      title: 'Customer chats',
      backLabel: 'Back to Settings',
      hero: l == null ? null : _Link(link: l, qr: _qr, faint: ordersOff, onNew: _manage ? (_busy ? () {} : _newLink) : null),
      children: [
        if (_error != null) l == null ? TkNotLoaded('Couldn’t load your chat link', why: _error!, onTry: _load) : TkErrorBox(_error!),
        if (l == null && _error == null) const TkLoading(label: 'Loading your chat link…'),
        if (ordersOff)
          Semantics(
            liveRegion: true,
            child: TkCallout(
              leading: TkSquare('b-alert', color: look.orange),
              title: 'Your Orders area is off',
              sub: 'Customers can’t start chats with you. Turn Orders on to take chats again.',
              subLines: 5,
              color: look.orange,
            ),
          ),
        if (l != null)
          TkSection(
            title: 'Words to paste',
            children: [
              tkOnLine(
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      child: Semantics(
                        label: 'Words to paste: ${l.words}',
                        excludeSemantics: true,
                        child: Padding(padding: const EdgeInsets.symmetric(vertical: 6), child: Text(l.words.replaceAll('https://', ''), style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
                      ),
                    ),
                    TkInWords(label: 'Copy', semantics: 'Copy the words', size: 15, room: const EdgeInsets.fromLTRB(10, 7, 0, 21), onTap: () => copyLink(context, l.words)),
                  ],
                ),
              ),
            ],
          ),
        if (s != null)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(
                title: 'Chats in the app',
                inset: 12,
                children: [
                  TkSwitchRow(
                    label: 'Take chats in the Taskiem app',
                    hint: ordersOff ? 'Off while Orders is off.' : 'Off: no new chats start. Chats already open go on.',
                    on: s.takesChats,
                    onChanged: can && !ordersOff ? (v) => _settings(PutChatSettingsRequest(takesChats: v)) : null,
                  ),
                  // Only for a business with its own WhatsApp number, as the web
                  // shows it (stage 4, §11; `own_number`).
                  if (s.linkWhatsapp != null && (s.ownNumber ?? '').isNotEmpty)
                    TkSwitchRow(
                      label: 'Offer WhatsApp on your chat link',
                      hint: 'Beside Chat on Taskiem, on your own number ${phoneWords(s.ownNumber!)}. A customer on both is one chat here.',
                      on: s.linkWhatsapp!,
                      onChanged: can ? (v) => _settings(PutChatSettingsRequest(linkWhatsapp: v)) : null,
                    ),
                  TkSwitchRow(
                    label: 'Your link at the end of updates',
                    hint: 'On updates you send from Taskiem’s WhatsApp number: “Reply in the Taskiem app”.',
                    on: s.updatesLink,
                    onChanged: can ? (v) => _settings(PutChatSettingsRequest(linkInUpdates: v)) : null,
                  ),
                ],
              ),
              const SizedBox(height: 16),
              tkOnLine(
                Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text('Your shop’s chat button', style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                    const SizedBox(height: 11),
                    TkChoiceChips<String>(
                      label: 'Your shop’s chat button',
                      chips: const [('both', 'Both'), ('taskiem', 'In Taskiem'), ('whatsapp', 'WhatsApp')],
                      on: s.storefrontButton,
                      off: can ? const {} : {for (final k in const ['both', 'taskiem', 'whatsapp']) if (k != s.storefrontButton) k: ''},
                      onPick: (k) {
                        if (can && s.storefrontButton != k) _settings(PutChatSettingsRequest(storefrontButton: k));
                      },
                    ),
                    const SizedBox(height: 11),
                  ],
                ),
              ),
              TkQuiet(switch (s.storefrontButton) {
                'taskiem' => 'Chat with us, in Taskiem.',
                'whatsapp' => 'Chat on WhatsApp.',
                _ => 'Chat with us, and Chat on WhatsApp.',
              }),
            ],
          ),
        if (r == null && l != null && _repliesError != null) TkNotLoaded('Couldn’t load how customers are answered', why: _repliesError!, onTry: _loadReplies),
        if (r != null)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkSection(
                title: 'When nobody answers',
                inset: 12,
                children: [
                  TkSwitchRow(
                    label: 'Answer when you’re closed',
                    hint: 'Once a day, in your name, to a customer who writes while your shop is closed.',
                    on: r.closedReply,
                    onChanged: can ? (v) => _replyWith(PutCustomerChatSettingsRequest(closedReply: v)) : null,
                  ),
                ],
              ),
              if (r.closedReply) ...[
                tkOnLine(
                  // Over words of their own: how to have the standard ones back
                  // (they show in the box once it is empty).
                  ListenableBuilder(
                    listenable: _words,
                    builder: (context, _) => TkKitField(
                      label: 'Your words',
                      hint: _words.text.trim().isEmpty ? null : 'Empty: “$closedDefault”',
                      child: TkTextBox(controller: _words, lines: 2, max: 300, enabled: _manage, hint: closedDefault),
                    ),
                  ),
                ),
                if (_manage)
                  tkOnLine(
                    TkBoxesWait(
                      onTap: _busy ? null : () => _replyWith(PutCustomerChatSettingsRequest(closedWords: _words.text.trim())),
                      builder: (go) => TkWordsLine(TkInWords(label: 'Save the words', size: 15, flush: true, onTap: go), top: 12, bottom: 6),
                    ),
                  ),
              ],
              TkSection(
                inset: 12,
                children: [
                  TkSwitchRow(
                    label: 'Needs you',
                    hint: 'A customer waiting 30 minutes while you’re open shows in Needs you.',
                    on: r.needsYou,
                    onChanged: can ? (v) => _replyWith(PutCustomerChatSettingsRequest(needsYou: v)) : null,
                  ),
                  TkSwitchRow(
                    label: 'Tell the owner',
                    hint: 'After 2 hours with no answer, the owner is told.',
                    on: r.tellOwner,
                    onChanged: can ? (v) => _replyWith(PutCustomerChatSettingsRequest(tellOwner: v)) : null,
                  ),
                ],
              ),
            ],
          ),
        if (!_manage && l != null) const TkQuiet('The owner, or someone who manages your shop, changes these.'),
        if (l != null) SendOffer(auth: _auth),
      ],
    );
  }
}

/// The address as people read it, without its https://.
String _bare(String url) => url.replaceFirst(RegExp('^https?://'), '');

/// On the green: the link's QR code to print, the link large, and what to do
/// with it. [faint] while no one can start a chat by it.
class _Link extends StatelessWidget {
  const _Link({required this.link, this.qr, required this.faint, this.onNew});
  final ChatLink link;
  final Uint8List? qr;
  final bool faint;

  /// Null for who may not change it.
  final VoidCallback? onNew;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final size = faint ? 120.0 : 176.0;
    final acts = [
      TkRoundAction(label: 'Share', icon: 'b-share', onTap: () => shareWords(link.words)),
      TkRoundAction(label: 'Copy link', icon: 'b-copy', semantics: 'Copy the link', onTap: () => copyLink(context, link.url)),
      if (onNew != null) TkRoundAction(label: 'New link', icon: 'b-swap', semantics: 'Make a new link', onTap: onNew),
    ];
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (qr != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 18),
              child: Center(
                child: Opacity(
                  opacity: faint ? 0.55 : 1,
                  child: Container(
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(color: t.qrGround, borderRadius: BorderRadius.circular(18)),
                    child: Semantics(image: true, label: 'QR code of your chat link, to print', child: Image.memory(qr!, width: size, height: size, excludeFromSemantics: true)),
                  ),
                ),
              ),
            ),
          // Whole on its line, however long.
          FittedBox(fit: BoxFit.scaleDown, child: Text(_bare(link.url), maxLines: 1, style: tkText(size: 19, weight: 700, lineHeight: 1.35, color: TkPine.white))),
          const SizedBox(height: 5),
          Text('Customers who open it chat with you here, in the Taskiem app or their browser.', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.42, color: TkPine.soft)),
          Center(child: ConstrainedBox(constraints: BoxConstraints(maxWidth: 106.0 * acts.length), child: TkPineActions(items: acts))),
        ],
      ),
    );
  }
}

/// Send an offer: the words to every customer who said yes to offers (at
/// most 2 a week each; the server skips those who had theirs), and how
/// many it went to.
class SendOffer extends StatefulWidget {
  const SendOffer({super.key, required this.auth});
  final Auth auth;

  @override
  State<SendOffer> createState() => _SendOfferState();
}

class _SendOfferState extends State<SendOffer> {
  final _text = TextEditingController();
  bool _busy = false;
  String? _error;
  /// How it went: a few words, and a line under them.
  (String, String)? _done;

  /// One id for the same words: sent again after an answer that never
  /// came, the offer goes once.
  String? _client;
  String _clientFor = '';

  @override
  void initState() {
    super.initState();
    _text.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _text.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final words = _text.text.trim();
    if (words.isEmpty || _busy) return;
    // It goes to every customer who said yes to offers, and cannot be
    // called back: asked first.
    final yes = await askSure(
      context,
      title: 'Send this offer?',
      body: 'It goes to every customer who said yes to offers. It cannot be taken back.',
      ok: 'Send offer',
      icon: 'b-send',
    );
    if (!yes || !mounted || _busy) return;
    if (words != _clientFor) {
      _client = 'offer-${uuid4()}';
      _clientFor = words;
    }
    setState(() => (_busy = true, _error = null, _done = null));
    try {
      final r = await widget.auth.api.broadcastOffer(body: BroadcastOfferRequest(text: words, clientId: _client));
      if (!mounted) return;
      _text.clear();
      _clientFor = '';
      setState(() {
        _busy = false;
        _done = r.sent == 0 && r.skipped == 0
            ? ('No customer has said yes to offers yet.', '')
            : ('Sent to ${r.sent} ${r.sent == 1 ? 'customer' : 'customers'}', r.skipped > 0 ? '${r.skipped} skipped: they had 2 offers this week, or stopped messages.' : '');
      });
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final may = widget.auth.can('storefront.manage|order.handle');
    final sent = _done;
    return TkFormGroup(
      title: 'Send an offer',
      children: [
        Text(
          'To every customer who said yes to offers from you, in their chat with you, marked Offer. At most 2 a week each.',
          style: tkText(size: 15, lineHeight: 1.42, color: TkTheme.tokens(context).muted),
        ),
        if (sent != null)
          Semantics(
            liveRegion: true,
            child: TkCallout(leading: TkSquare('b-check-ring', color: look.lime), title: sent.$1, sub: sent.$2.isEmpty ? null : sent.$2, subLines: 5, color: look.lime),
          ),
        TkKitField(label: 'Your offer', child: TkTextBox(controller: _text, lines: 2, max: 1000, enabled: may, hint: 'Small chops, 20% off this weekend')),
        if (_error != null) TkErrorBox(_error!),
        TkCta(label: _busy ? 'Sending…' : 'Send the offer', onTap: !may || _busy || _text.text.trim().isEmpty ? null : _send),
      ],
    );
  }
}

/// The chat's Customers tool: your chat link to share, and an offer to
/// those who said yes, in a sheet; the rest of Customer chats a row away.
Future<void> showCustomersSheet(BuildContext context, Auth auth) => showTkOpenSheet<void>(context, (_) => _CustomersSheet(auth: auth));

class _CustomersSheet extends StatefulWidget {
  const _CustomersSheet({required this.auth});
  final Auth auth;

  @override
  State<_CustomersSheet> createState() => _CustomersSheetState();
}

class _CustomersSheetState extends State<_CustomersSheet> {
  ChatLink? _link;
  String? _error;

  @override
  void initState() {
    super.initState();
    widget.auth.api.getChatLink().then((l) {
      if (mounted) setState(() => _link = l);
    }, onError: (Object e) {
      if (mounted) setState(() => _error = sayFailure(e));
    });
  }

  @override
  Widget build(BuildContext context) {
    final l = _link;
    return TkSheet(
      title: 'Customers',
      crumb: 'Customers who chat with you in the app',
      fit: true,
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (_error != null) TkErrorBox(_error!),
          if (l == null && _error == null) const TkLoading(label: 'Loading your chat link…'),
          if (l != null) ...[
            TkSection(
              title: 'Your chat link',
              inset: 56,
              children: [
                TkListRow(title: _bare(l.url), titleLines: 2, sub: 'On your shop, a flyer or a receipt', icon: 'b-qr'),
                TkListRow(title: 'Share the link', icon: 'b-share', trailing: const TkGoes(), onTap: () => shareWords(l.words)),
                TkListRow(title: 'Copy the link', icon: 'b-copy', trailing: const TkGoes(), onTap: () => copyLink(context, l.url)),
                TkListRow(
                  title: 'QR code and settings',
                  sub: l.settings.takesChats ? 'Taking chats' : 'Not taking chats now',
                  icon: 'b-gear',
                  trailing: const TkGoes(),
                  onTap: () => tkPush<void>(context, ChatLinkPage(auth: widget.auth)),
                ),
              ],
            ),
            const SizedBox(height: 18),
            SendOffer(auth: widget.auth),
          ],
        ],
      ),
    );
  }
}
