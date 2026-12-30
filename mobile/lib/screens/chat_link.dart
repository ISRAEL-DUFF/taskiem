// A business's chat link opened in the app (docs/spec/taskiem-for-everyone.md
// §8.1, §8.2): `https://<host>/m/{code}` shows the business's card from
// `GET /v1/chat-links/{code}` (its name, photo, hours and whether it is
// open now) and starts the chat with it (`POST /v1/me/chats {code}`). Signed
// out, the card shows over the phone way in, which passes the code on
// (`chat_code`), and the chat starts once signed in. A link replaced more
// than 30 days ago, or never made, says "This link no longer works".
//
// A business with its own WhatsApp number that offers it on its link (§11,
// `choices`) gets two buttons: **Chat on Taskiem** and **Chat on WhatsApp**
// (its wa.me link, opened outside the app), or WhatsApp alone while it
// takes no chats in Taskiem.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openOutside;
import '../chat/door.dart' show BusinessFace;
import '../chat/my_chat.dart';
import '../kit/hours.dart' show tkHoursWeek, tkWeekDays;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart' show tkTabular;
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay;
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkGoes;
import '../kit/open_pages.dart' show TkSoftCta;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'you.dart' show ChangeNumberScreen;

/// The code of a chat link's page ("/m/abc"), or null.
String? chatCodeOf(String? page) {
  if (page == null) return null;
  final m = RegExp(r'^/m/([A-Za-z0-9]{4,40})$').firstMatch(page);
  return m?[1];
}

/// A business's week, days in a row with the same hours on one line ("Mon to
/// Fri", "09:00 to 18:00"; "Sun", "Closed").
List<(String, String)> hoursLines(Map<String, dynamic>? hours) {
  final out = <({int from, int to, String words})>[];
  for (final (i, d) in tkHoursWeek(hours).indexed) {
    final words = d.words.replaceAll('–', ' to ');
    if (out.isNotEmpty && out.last.words == words) {
      out[out.length - 1] = (from: out.last.from, to: i, words: words);
    } else {
      out.add((from: i, to: i, words: words));
    }
  }
  return [for (final r in out) (r.from == r.to ? tkWeekDays[r.from] : (r.from == 0 && r.to == 6 ? 'Every day' : '${tkWeekDays[r.from]} to ${tkWeekDays[r.to]}'), r.words)];
}

/// The business's WhatsApp number, when its link offers Chat on WhatsApp
/// (§11), or null.
/// Only with a wa.me link that reads as one (as the web's linkChoices):
/// anything else is not offered.
ChatLinkCardWhatsapp? whatsappChoice(ChatLinkCard c) {
  final w = c.whatsapp;
  if (!(c.choices ?? const []).contains('whatsapp') || w == null) return null;
  return whatsappUri(w) == null ? null : w;
}

/// The business's wa.me link, or null when it is not one.
Uri? whatsappUri(ChatLinkCardWhatsapp w) {
  if (!w.link.startsWith('https://wa.me/')) return null;
  final u = Uri.tryParse(w.link);
  return u == null || u.scheme != 'https' || u.host != 'wa.me' ? null : u;
}

/// Chat in Taskiem: the link offers it (`choices`, or, from a server before
/// them, while it takes chats).
bool taskiemChoice(ChatLinkCard c) => c.choices == null ? c.takesChats : c.choices!.contains('taskiem') && c.takesChats;

/// Chat on WhatsApp: the business's own number, in WhatsApp (outside the
/// app). A link that does not read as one is not opened: it says so.
Future<void> chatOnWhatsApp(BuildContext context, ChatLinkCardWhatsapp w) {
  final u = whatsappUri(w);
  return openOrSay(context, () async => u != null && await openOutside(u), 'WhatsApp didn’t open. Try again.');
}

/// The words of a link that no longer works.
const linkGone = 'This link no longer works';

/// The business, in the middle of the page: photo (or its letters), name,
/// what it says of itself, where, open now, and its hours.
class ChatLinkCardView extends StatelessWidget {
  const ChatLinkCardView({super.key, required this.card});
  final ChatLinkCard card;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = card;
    final urls = c.photo?['urls'];
    final hours = hoursLines(c.hours);
    final day = tkText(size: 14.5, lineHeight: 1.5, color: t.muted);
    Widget quiet(String words, double size) => Text(words, textAlign: TextAlign.center, style: tkText(size: size, lineHeight: 1.4, color: t.muted));
    return Semantics(
      container: true,
      label: 'About ${c.name}',
      child: Column(
        children: [
          BusinessFace(name: c.name, urls: urls is Map ? urls.cast<String, dynamic>() : null, size: 92, letterSize: 32),
          const SizedBox(height: 14),
          Semantics(header: true, child: Text(c.name, textAlign: TextAlign.center, style: tkOpenType(c.name, size: 26, color: t.text))),
          if ((c.tagline ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 5), child: quiet(c.tagline!, 16)),
          if ((c.area ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 2), child: quiet(c.area!, 15)),
          if (c.openNow != null)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              child: Text(c.openNow! ? 'Open now' : 'Closed now', style: tkText(size: 15, weight: 600, color: c.openNow! ? TkLook.of(context).accent : t.muted)),
            ),
          if (hours.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 12),
              // A table: a day keeps its hours beside it, however they wrap.
              child: Center(
                child: Table(
                  defaultColumnWidth: const IntrinsicColumnWidth(),
                  children: [
                    for (final (d, words) in hours)
                      TableRow(
                        children: [
                          Padding(padding: const EdgeInsets.only(right: 22), child: Text(d, style: day)),
                          Text(words, style: tkText(size: 14.5, weight: 550, lineHeight: 1.5, color: t.text).copyWith(fontFeatures: tkTabular)),
                        ],
                      ),
                  ],
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// What the card's request answered: the card, or why there is none.
typedef CardAnswer = ({ChatLinkCard? card, String? gone});

Future<CardAnswer> readChatLinkCard(TaskiemApi api, String code) async {
  try {
    return (card: await api.getChatLinkCard(code: code), gone: null);
  } on ApiError catch (e) {
    if (e.status == 410 || e.status == 404) return (card: null, gone: e.status == 410 ? e.message : 'This link doesn’t open a chat with any business. Ask the business for its link.');
    rethrow;
  }
}

/// A chat link, signed in: the card, then **Chat with {business}**, which
/// starts the chat and opens it. [autoStart]: straight into the chat (the
/// person saw the card on the way in).
class ChatLinkScreen extends StatefulWidget {
  const ChatLinkScreen({super.key, required this.auth, required this.code, this.autoStart = false, this.onStarted});
  final Auth auth;
  final String code;
  final bool autoStart;

  /// The chat started (or the one there was): opened by the caller, in
  /// this screen's place. Without it, it is pushed over this screen.
  final void Function(PersonChat chat)? onStarted;

  @override
  State<ChatLinkScreen> createState() => _ChatLinkScreenState();
}

class _ChatLinkScreenState extends State<ChatLinkScreen> {
  ChatLinkCard? _card;
  String? _gone;
  String? _error;
  bool _needsPhone = false;
  bool _busy = false;
  bool _loaded = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final a = await readChatLinkCard(widget.auth.api, widget.code);
      if (!mounted) return;
      setState(() => (_card = a.card, _gone = a.gone, _loaded = true));
      if (widget.autoStart && a.card != null && taskiemChoice(a.card!)) unawaited(_start());
    } on Object catch (e) {
      if (mounted) setState(() => (_error = sayFailure(e), _loaded = true));
    }
  }

  Future<void> _start() async {
    if (_busy) return;
    setState(() => (_busy = true, _error = null, _needsPhone = false));
    try {
      final chat = await widget.auth.api.startMyChat(body: StartMyChatRequest(code: widget.code));
      if (!mounted) return;
      setState(() => _busy = false);
      final open = widget.onStarted;
      if (open != null) return open(chat);
      await tkPush<void>(context, MyChatScreen(data: MyChatData(widget.auth, chat.id, notice: chat.notice)));
    } on ApiError catch (e) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        if (e.status == 410) {
          _gone = e.message;
        } else {
          _error = e.message;
          _needsPhone = e.status == 409 && e.message.contains('phone');
        }
      });
    } on Object catch (e) {
      if (mounted) setState(() => (_busy = false, _error = sayFailure(e)));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final c = _card;
    final wa = c == null ? null : whatsappChoice(c);
    return TkPageScreen(
      title: c == null || _gone != null ? 'Chat link' : '',
      children: [
        if (!_loaded) const TkLoading(label: 'Loading their card…'),
        if (_gone != null) LinkGone(words: _gone!),
        if (_loaded && c == null && _gone == null && _error != null)
          TkNotLoaded('Couldn’t open this link', why: _error!, onTry: () async {
            setState(() => (_error = null, _loaded = false));
            await _load();
          }),
        if (c != null && _gone == null)
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
          const SizedBox(height: 14),
          ChatLinkCardView(card: c),
          const SizedBox(height: 26),
          if (wa != null) ...[
            // Both ways, or WhatsApp alone (§11).
            if (taskiemChoice(c)) ...[
              TkCta(label: _busy ? 'Opening the chat…' : 'Chat on Taskiem', onTap: _busy ? null : _start),
              const SizedBox(height: 10),
              TkSoftCta(label: 'Chat on WhatsApp', icon: 'b-chat', onTap: () => chatOnWhatsApp(context, wa)),
            ] else
              TkCta(label: 'Chat on WhatsApp', onTap: () => chatOnWhatsApp(context, wa)),
          ] else if (c.takesChats)
            TkCta(label: _busy ? 'Opening the chat…' : 'Chat with ${c.name}', onTap: _busy ? null : _start)
          else
            Text('${c.name} isn’t taking chats in Taskiem right now.', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.42, color: TkTheme.tokens(context).muted)),
          if (_error != null) Padding(padding: const EdgeInsets.only(top: 14), child: TkErrorBox(_error!)),
          if (_needsPhone)
            TkListRow(
              title: 'Add your phone',
              sub: 'Businesses reach you on it',
              icon: 'b-phone',
              trailing: const TkGoes(),
              onTap: () => tkPush<void>(context, ChangeNumberScreen(auth: widget.auth)),
            ),
            ],
          ),
      ],
    );
  }
}

/// "This link no longer works", and why.
class LinkGone extends StatelessWidget {
  const LinkGone({super.key, required this.words});
  final String words;

  @override
  Widget build(BuildContext context) => TkEmpty(
    mark: 'b-x',
    ring: true,
    title: linkGone,
    line: words.startsWith(linkGone) ? words.substring(linkGone.length).replaceFirst(RegExp(r'^[.\s]+'), '') : words,
  );
}
