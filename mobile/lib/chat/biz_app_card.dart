// What a business app answered, in the Taskiem chat on You (docs/spec/
// business-apps.md §9; the server's api/person_apps_chat.go appCard): the
// company sends facts and the app draws them, so every card is Taskiem's
// own paper with the company's mark on it. The answers, the question before
// a command that changes something, a form, and what went wrong.

import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart' show Clipboard, ClipboardData;
import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart' show callPhone, openInBrowser, mailTo;
import '../kit/api_image.dart';
import '../kit/icon.dart';
import '../kit/kit.dart' show TkPress;
import '../kit/mobile.dart' show tkPush;
import '../kit/modal.dart' show openOrSay;
import '../kit/motion.dart' show tkStill;
import '../kit/notice.dart' show showTkToast;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/polling.dart' show appInFront;
import '../kit/slip.dart';
import '../kit/tiles.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'biz_apps.dart';
import 'biz_app_full.dart';
import 'biz_app_inside.dart';
import 'biz_app_pay.dart';
import 'biz_app_repeat.dart';
import 'biz_app_share.dart';
import 'biz_app_turns.dart';
import 'biz_apps_page.dart' show AppPage;
import 'my_chat.dart' show sayFailure;
import 'pay_from_wallet.dart' show WalletPays, payFromWallet;
import 'payments_page.dart' show SentPaymentsPage, openPayment;
import 'people_cards.dart' show shareWithPeople;
import 'words.dart' show clock, dayInWords;
import 'you_taskiem.dart' show YouTaskiemScreen;

typedef AppJson = Map<String, dynamic>;
String _s(Object? v) => v is String ? v : '';
AppJson? _map(Object? v) => v is Map ? v.cast<String, dynamic>() : null;
List<AppJson> _maps(Object? v) => [for (final x in v is List ? v : const []) if (x is Map) x.cast<String, dynamic>()];

/// A button of an answer: one of the app's commands ([token]), a number to
/// ring, a page of the company's, or ([share]) a card for their chats.
typedef AppButton = ({String label, String token, String call, String link, String share});
AppButton _button(AppJson b) => (label: _s(b['label']), token: _s(b['token']), call: _s(b['call']), link: _s(b['link']), share: _s(_map(b['share'])?['title']));

typedef AppWord = ({String text, String tone});
AppWord? _word(Object? v) => _map(v) == null ? null : (text: _s(_map(v)!['text']), tone: _s(_map(v)!['tone']));

/// What the company answered (engine/bizapps Answer).
class AppAnswer {
  AppAnswer(AppJson j)
    : type = _s(j['type']),
      title = _s(j['title']),
      sub = _s(j['sub']),
      text = _s(j['text']),
      empty = _s(j['empty']),
      state = _word(j['state']),
      pairs = [for (final p in _maps(j['pairs'])) (_s(p['label']), _s(p['value']))],
      tiles = [for (final x in _maps(j['tiles'])) (label: _s(x['label']), value: _s(x['value']), sub: _s(x['sub']))],
      rows = [for (final x in _maps(j['rows'])) (title: _s(x['title']), sub: _s(x['sub']), value: _s(x['value']), state: _word(x['state']), button: _map(x['button']) == null ? null : _button(_map(x['button'])!))],
      steps = [for (final x in _maps(j['steps'])) (title: _s(x['title']), sub: _s(x['sub']), state: _s(x['state']))],
      people = [for (final x in _maps(j['people'])) (name: _s(x['name']), sub: _s(x['sub']), state: _s(x['state']), turn: x['turn'] == true)],
      progress = appProgressOf(j['progress']),
      terms = [for (final k in const ['get', 'give']) if (_map(_map(j['terms'])?[k]) case final p?) (_s(p['label']), _s(p['value']))],
      paper = _map(_map(j['terms'])?['document']) == null ? null : (label: _s(_map(_map(j['terms'])!['document'])!['label']), token: '', call: '', link: _s(_map(_map(j['terms'])!['document'])!['link']), share: ''),
      photo = (words: _s(_map(j['photo'])?['words']), token: _s(_map(j['photo'])?['token'])),
      open = j['open'] == true,
      buttons = [for (final b in _maps(j['buttons'])) _button(b)];

  /// A photo Taskiem fetches for them by its token ('' for none), with what
  /// it shows, in words.
  final ({String words, String token}) photo;

  /// It has a longer answer: Open asks for it.
  final bool open;
  final List<AppPerson> people;
  final AppProgress? progress;

  /// What they get and what they give, with the whole agreement to read.
  final List<(String, String)> terms;
  final AppButton? paper;

  /// text, card, list, steps, people, progress, terms or home.
  final String type;
  final String title, sub, text, empty;
  final AppWord? state;
  final List<(String, String)> pairs;
  final List<({String label, String value, String sub})> tiles;
  final List<({String title, String sub, String value, AppWord? state, AppButton? button})> rows;
  final List<({String title, String sub, String state})> steps;
  final List<AppButton> buttons;
}

/// A command offered to press.
typedef AppOption = ({String handle, String name, String colour, String command, String title, String about, AppJson values});

/// One more thing a company asks: a choice, or something typed.
class AppAsk {
  AppAsk(AppJson j)
    : text = _s(j['text']),
      name = _s(j['name']),
      form = _map(j['form']) ?? const {},
      choices = [for (final x in _maps(j['choices'])) (value: _s(x['value']), label: _s(x['label']), sub: _s(x['sub']), note: _s(x['note']))];
  final String text, name;
  final AppJson form;
  final List<({String value, String label, String sub, String note})> choices;
}

/// What the screen for the company's own PIN needs: its public key, and the
/// number of the turn the PIN will go with.
class AppPin {
  AppPin(AppJson j)
    : title = _s(j['for']),
      pairs = [for (final p in _maps(j['pairs'])) (_s(p['label']), _s(p['value']))],
      digits = j['digits'] is int ? j['digits'] as int : 4,
      key = _map(j['key']) ?? const {},
      keyId = _s(j['key_id']),
      request = _s(j['request']),
      wrong = j['wrong'] == true,
      triesLeft = j['tries_left'] as int?,
      forgotCommand = _s(_map(j['forgot'])?['command']),
      forgotLink = _s(_map(j['forgot'])?['link']);
  final String title, keyId, request, forgotCommand, forgotLink;
  final List<(String, String)> pairs;
  final int digits;
  final AppJson key;
  final bool wrong;
  final int? triesLeft;
}

/// The code a company sent, to bring an account.
class AppCode {
  AppCode(AppJson j)
    : sentTo = _s(j['sent_to']),
      digits = j['digits'] is int ? j['digits'] as int : 6,
      pairs = [for (final p in _maps(j['pairs'])) (_s(p['label']), _s(p['value']))],
      wrong = j['wrong'] == true,
      triesLeft = j['tries_left'] as int?;
  final String sentTo;
  final int digits;
  final List<(String, String)> pairs;
  final bool wrong;
  final int? triesLeft;
}

/// A longer answer, on a page of its own and never kept in the chat.
class AppFull {
  AppFull(AppJson j) : title = _s(j['title']), sub = _s(j['sub']), sections = _maps(j['sections']), buttons = _maps(j['buttons']);
  final String title, sub;

  /// Each an answer, as it came.
  final List<AppJson> sections, buttons;
}

/// A message the company started; [yes] and [no] are the buttons of one that
/// asks, and [said] which was pressed.
class AppTell {
  AppTell(AppJson j) : kind = _s(j['kind']), yes = _s(j['yes']), no = _s(j['no']), said = j['said'] is bool ? j['said'] as bool : null;
  final String kind, yes, no;
  final bool? said;

  String get line => switch (kind) {
    'due' => 'Reminder',
    'done' => 'Done',
    'changed' => 'Something changed',
    'ask' => 'Needs your answer',
    'security' => 'Your account’s safety',
    'offer' => 'Offer',
    _ => 'Message',
  };
}

class AppCardData {
  AppCardData(AppJson j)
    : view = _s(j['view']),
      handle = _s(j['handle']),
      name = _s(j['name']),
      colour = _s(j['colour']),
      command = _s(j['command']),
      title = _s(j['title']),
      request = _s(j['request']),
      raw = _map(j['answer']) ?? const {},
      answer = _map(j['answer']) == null ? null : AppAnswer(_map(j['answer'])!),
      sorry = _s(j['sorry']),
      buttons = [for (final b in _maps(j['buttons'])) _button(b)],
      form = _map(j['form']),
      values = _map(j['values']) ?? const {},
      pairs = [for (final p in _maps(j['pairs'])) (_s(p['label']), _s(p['value']))],
      at = DateTime.tryParse(_s(j['at'])),
      reads = j['reads'] == true,
      state = _s(j['state']),
      trouble = _s(j['trouble']),
      note = _s(j['note']),
      last = _map(j['last']) == null ? null : AppAnswer(_map(j['last'])!),
      lastAt = DateTime.tryParse(_s(j['last_at'])),
      help = appHelpOf(j['help']),
      options = [
        for (final o in _maps(j['options']))
          (handle: _s(o['handle']), name: _s(o['name']), colour: _s(o['colour']), command: _s(o['command']), title: _s(o['title']), about: _s(o['about']), values: _map(o['values']) ?? const {}),
      ],
      app = _map(j['app']) == null ? null : PersonApp.fromJson(_map(j['app'])!),
      ask = _map(j['ask']) == null ? null : AppAsk(_map(j['ask'])!),
      pin = _map(j['pin']) == null ? null : AppPin(_map(j['pin'])!),
      code = _map(j['code']) == null ? null : AppCode(_map(j['code'])!),
      tell = _map(j['tell']) == null ? null : AppTell(_map(j['tell'])!),
      agree = _map(j['agree']) == null ? null : AppAgreement(_map(j['agree'])!),
      repeat = _map(j['repeat']) == null ? null : AppRepeatMoment(_map(j['repeat'])!),
      pay = _map(j['pay']) == null ? null : AppPay(_map(j['pay'])!),
      until = DateTime.tryParse(_s(j['until'])),
      stop = _s(j['stop']),
      closesOn = DateTime.tryParse(_s(j['closes_on'])),
      slow = j['slow'] == true,
      full = _map(j['full']) == null ? null : AppFull(_map(j['full'])!),
      words = _s(j['words']);

  /// The last day the app answers, once its company said so.
  final DateTime? closesOn;

  /// Of its home card, and a payment asked for: its system confirms no payment
  /// for anyone now. They can pay, and it may take longer.
  final bool slow;
  final AppFull? full;

  /// Its last day is known, and has not gone by.
  bool closes(DateTime now) => closesOn != null && view != 'closing' && view != 'staying' && now.isBefore(DateTime(closesOn!.year, closesOn!.month, closesOn!.day + 1));

  /// "31 January".
  String get closeDay => closesOn == null ? '' : appDay(closesOn!);

  /// Why it could not answer (view trouble), in a sentence.
  String get troubleWords => switch (trouble) {
    'refused' || 'nonsense' => '$name sent something we could not show.',
    'unfinished' => '$name did not finish this. Some of it may have been done: ask $name before you try again.',
    'gone' => '$name cannot do that now.',
    'paused' => '$name has paused its app.',
    'closed' => '$name has closed its app.',
    'unheard' => '$name has not confirmed payments for a week, so we stopped its app.',
    'stopped' => 'Taskiem has paused $name.${note.isEmpty ? '' : ' $note'}',
    _ => '$name is not answering now.',
  };

  final AppPay? pay;

  /// A repeated payment (biz_app_repeat.dart): asked to agree to it, or what
  /// became of it.
  final AppAgreement? agree;
  final AppRepeatMoment? repeat;
  final AppAsk? ask;
  final AppPin? pin;
  final AppCode? code;
  final AppTell? tell;

  /// Of waiting for a later answer, with the company's word for giving up.
  final DateTime? until;
  final String stop;
  final String view, handle, name, colour, command, title, request, sorry, state, trouble, note, words;
  final AppAnswer? answer, last;

  /// [answer] as it came.
  final AppJson raw;
  final List<AppButton> buttons;
  final AppJson? form;
  final AppJson values;
  final List<(String, String)> pairs;
  final DateTime? at, lastAt;

  /// It changes nothing, so it may be asked again as it was.
  final bool reads;

  /// Its buttons are kept for 7 days, as what was sent and answered is.
  bool old(DateTime now) => at != null && now.difference(at!) > const Duration(days: 7);

  /// Over an hour old, of what can be asked for again: a balance moves.
  bool stale(DateTime now) => reads && command.isNotEmpty && at != null && now.difference(at!) > const Duration(hours: 1);
  final AppHelp help;
  final List<AppOption> options;
  final PersonApp? app;

  /// Still being done: read again until it is not.
  bool get moving => (view == 'waiting' && state == 'working') || (view == 'pay' && AppPay.moves(state)) || (view == 'agree' && agree?.first?.state == 'paying') || (view == 'repeat' && repeat?.payment?.state == 'paying');

  static AppCardData? parse(String text) {
    try {
      final c = AppCardData((jsonDecode(text) as Map).cast<String, dynamic>());
      return c.name.isEmpty ? null : c;
    } on Object {
      return null;
    }
  }
}

class AppChatCard extends StatefulWidget {
  const AppChatCard({super.key, required this.auth, required this.card, required this.now, required this.onSaid, required this.onChanged, this.lock});
  final Auth auth;
  final AppCardData card;

  /// Held while something is asked, by the parts of one page together.
  final ValueNotifier<bool>? lock;
  final DateTime Function() now;

  /// What the server answered, for the conversation.
  final void Function(List<TaskiemMessage> messages) onSaid;

  /// Something changed: the cards are read again.
  final Future<void> Function() onChanged;

  /// Rows before "See all".
  static const rows = 6;

  @override
  State<AppChatCard> createState() => _AppChatCardState();
}

class _AppChatCardState extends State<AppChatCard> {
  AppCardData get c => widget.card;
  late final _api = AppsApi(widget.auth);
  bool _busy = false, _all = false, _removed = false, _kept = false, _muted = false, _leaving = false, _opening = false;

  /// Yes or no pressed, until the card is read again.
  bool? _chose;

  /// The next look at how it stands, how often, and how many there were.
  Timer? _look;
  String _pace = '';
  int _looks = 0;
  AppLifecycleListener? _life;
  bool _front = true;

  @override
  void initState() {
    super.initState();
    _watch();
  }

  @override
  void didUpdateWidget(AppChatCard old) {
    super.didUpdateWidget(old);
    _watch();
  }

  @override
  void dispose() {
    _look?.cancel();
    _life?.dispose();
    super.dispose();
  }

  /// Waiting for a payment from elsewhere, or for an owner's OK.
  bool get _toPay => c.view == 'pay' && (c.state == 'asked' || c.state == 'approval');

  /// What may move on by itself is looked at again while it is seen: quickly
  /// while something is on its way, slowly while a transfer to the number
  /// shown may come, rarer the longer it takes; and once when the app comes
  /// back to the front.
  void _watch() {
    final pace = c.moving ? 'quick' : _toPay && (_bank != null || c.state == 'approval') ? 'slow' : '';
    if (pace != _pace) {
      _look?.cancel();
      _look = null;
      _looks = 0;
      _pace = pace;
    }
    if (c.moving || _toPay) {
      _life ??= AppLifecycleListener(
        onStateChange: (s) {
          final back = !_front && s == AppLifecycleState.resumed;
          _front = s == AppLifecycleState.resumed;
          if (back && mounted && (c.moving || _toPay)) unawaited(widget.onChanged());
        },
      );
    }
    if (pace.isEmpty || _look != null) return;
    final every = pace == 'quick' ? (_looks < 10 ? 4 : _looks < 40 ? 15 : 60) : (_looks < 20 ? 15 : 60);
    late final Timer mine;
    mine = _look = Timer(Duration(seconds: every), () async {
      // Another page over it, or another app: not seen now.
      if (appInFront() && ModalRoute.of(context)?.isCurrent != false) {
        _looks++;
        await widget.onChanged();
      }
      if (_look != mine) return;
      _look = null;
      if (mounted) _watch();
    });
  }

  /// One thing at a time: what it answered goes in the conversation.
  Future<bool> _do(Future<List<TaskiemMessage>?> Function() ask) async {
    final lock = widget.lock;
    if (_busy || (lock?.value ?? false)) return false;
    lock?.value = true;
    setState(() => _busy = true);
    try {
      final got = await ask();
      if (got == null) return false;
      widget.onSaid(got);
      // Its PIN, or its code, is asked for as part of what they just did.
      final next = appCardOf(got);
      // On a page of its own, that is left first (_openFull asks then).
      if (c.view == 'section' || c.view == 'foot') return true;
      if (mounted && next?.view == 'pin' && next!.pin != null) unawaited(_pin(next));
      if (mounted && next?.view == 'code' && next!.code != null) unawaited(_code(next));
      return true;
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
      return false;
    } finally {
      lock?.value = false;
      if (mounted) setState(() => _busy = false);
    }
  }

  /// The longer answer, on a page of its own; a button of it pressed there is
  /// answered here, in the chat.
  Future<void> _openFull() async {
    if (_busy) return;
    AppCardData? got;
    setState(() => _opening = true);
    final ok = await _do(() async {
      got = await _api.openFull(c.request);
      return const [];
    });
    if (mounted) setState(() => _opening = false);
    final card = got;
    if (!ok || card == null || !mounted) return;
    if (card.full == null && card.answer == null) {
      return showTkToast(context, card.sorry.isNotEmpty ? card.sorry : card.view == 'trouble' ? card.troubleWords : 'That is no longer there. Ask again.', error: true);
    }
    final said = await tkPush<List<TaskiemMessage>>(context, AppFullPage(auth: widget.auth, card: card, now: widget.now, onSaid: widget.onSaid));
    if (said != null && mounted) await _do(() async => said);
  }

  void _press(AppButton b) {
    if (b.call.isNotEmpty) {
      unawaited(openOrSay(context, () => callPhone(b.call), 'The phone could not be opened. Their number is ${b.call}.'));
    } else if (b.link.isNotEmpty) {
      unawaited(openOrSay(context, () => openInBrowser(Uri.parse(b.link)), 'The page could not be opened.'));
    } else if (b.share.isNotEmpty) {
      unawaited(shareWithPeople(context, widget.auth, SendPeopleMessageRequestCard(type: 'app', app: b.token), what: b.share));
    } else {
      unawaited(_do(() => _api.press(b.token)));
    }
  }

  Future<void> _answer(bool yes) async {
    setState(() => _chose = yes);
    final ok = await _do(() async {
      if (yes) return _api.confirm(c.request);
      await _api.cancel(c.request);
      return const [];
    });
    // Asked or not, the card is what the server says it is now.
    await widget.onChanged();
    if (mounted && (!ok || c.state != 'asking')) setState(() => _chose = null);
  }

  /// Yes or no to what the company asked in a message.
  Future<void> _say(bool yes) async {
    setState(() => _chose = yes);
    final ok = await _do(() => _api.say(c.request, yes));
    await widget.onChanged();
    if (mounted && !ok) setState(() => _chose = null);
  }

  Future<void> _mute(bool on) async {
    final ok = await _do(() async {
      await _api.setReminders(c.handle, !on);
      return const [];
    });
    if (ok && mounted) setState(() => _muted = on);
  }

  Future<void> _pin(AppCardData card) => askAppPin(context, widget.auth, card, onSaid: widget.onSaid, onChanged: widget.onChanged, onAsk: (command) => unawaited(_do(() => _api.ask(c.handle, command, const {}))));

  Future<void> _code(AppCardData card) async {
    await askAppCode(context, widget.auth, card, onSaid: widget.onSaid);
    await widget.onChanged();
  }

  /// A choice pressed, until the card is read again.
  String? _picked;
  Future<void> _pickedOne(String value) async {
    setState(() => _picked = value);
    final ok = await _do(() => _api.answer(c.request, value));
    await widget.onChanged();
    if (mounted && !ok) setState(() => _picked = null);
  }

  Future<void> _typeAnswer() async {
    final got = await showTkOpenSheet<List<TaskiemMessage>>(context, (_) => AppAskSheet(auth: widget.auth, card: c));
    if (got == null) return;
    await _do(() async => got);
    await widget.onChanged();
  }

  /// Not now, or no longer: what it waits for is over.
  Future<void> _leave() async {
    final ok = await _do(() async {
      await _api.cancel(c.request);
      return const [];
    });
    if (ok && mounted) setState(() => _chose = false);
    await widget.onChanged();
  }

  /// What it is and asks to see now, not when the card was drawn.
  Future<void> _add() async {
    PersonApp? app;
    await _do(() async {
      app = await _api.find(c.handle);
      return const [];
    });
    final a = app;
    if (a == null || !mounted) return;
    if (a.added) return showTkToast(context, '${a.name} is added already');
    final got = await addApp(context, widget.auth, a);
    if (got != null) widget.onSaid(got);
  }

  Future<void> _remove() => _do(() async {
    try {
      await _api.remove(c.handle);
    } on ApiError catch (e) {
      // Removed already, from its page or another phone.
      if (e.status != 404) rethrow;
    }
    AppPicks.changes++;
    if (mounted) setState(() => _removed = true);
    return const [];
  });

  void _open() => tkPush<void>(context, AppPage(auth: widget.auth, handle: c.handle, name: c.name, colour: c.colour, now: widget.now, onSaid: widget.onSaid));

  VoidCallback? _tap(VoidCallback f) => _busy ? null : f;

  /// In a business: only its owners change and remove its apps.
  late final bool _owner = appOwner(widget.auth);

  /// Asks the owners for what only they can give: pressed once.
  bool _asked = false;
  TkSlipAnswers? _askOwner(Future<void> Function() ask, {String said = '', TkSlipAnswer? before}) => _asked && before == null
      ? null
      : TkSlipAnswers([
          ?before,
          if (!_asked) slipAnswer(_busy ? 'Asking…' : 'Ask the owner', _tap(() => unawaited(_do(() async {
            await ask();
            if (mounted) setState(() => _asked = true);
            return const [];
          }))), said: said.isEmpty ? null : 'Ask the owner $said'),
        ]);
  Widget _wasAsked() => Semantics(liveRegion: true, child: _overLine('The owner has been asked'));

  /// One of the business's people who cannot use it there, or an app that is
  /// not for this side, and what to do.
  Widget _notYours() {
    final w = appNotYours(c.name, c.trouble);
    return _slip(
      [..._head(big: true, line: c.title), const SizedBox(height: 9), TkSlipSays(w.icon, w.bold, rest: w.says, bold: true, size: 15), if (_asked) _wasAsked()],
      const [],
      foot: w.ask
          ? _askOwner(() => _api.askOwner(c.handle), said: 'about ${c.name}')
          : c.trouble == 'people'
          ? TkSlipAnswers([slipAnswer('Go to You', _tap(() => unawaited(tkPush<void>(context, YouTaskiemScreen(auth: widget.auth, app: c.handle)))), said: 'Use ${c.name} on You')])
          : null,
    );
  }

  /// One part of a longer answer (AppFullPage): no paper round it.
  Widget _section(AppAnswer a) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      if (a.photo.token.isNotEmpty) Padding(padding: const EdgeInsets.only(bottom: 10), child: ClipRRect(borderRadius: BorderRadius.circular(16), child: AppPhoto(auth: widget.auth, photo: a.photo))),
      // Under its photo, as a section's heading (a home card has it by its mark).
      if (a.type == 'home' && a.title.isNotEmpty) Semantics(header: true, child: Text(a.title, style: _title)),
      ..._body(a),
    ],
  );

  @override
  Widget build(BuildContext context) {
    if (c.view == 'section' && c.answer != null) return _section(c.answer!);
    if (c.view == 'foot') return _buttons(c.buttons);
    if (_removed) return TkSlipDone(c.name, 'removed');
    if (c.agree case final g? when c.view == 'agree' || c.repeat != null) return AppAgreeCard(auth: widget.auth, card: c, agreement: g, now: widget.now, onChanged: widget.onChanged);
    if (_past() case final line?) return TkSlipDone(c.name, line);
    final paper = switch (c.view) {
      'answer' when c.answer != null => _slip([..._head(home: c.answer!.type == 'home'), ..._body(c.answer!), if (c.stale(widget.now())) _from()], _live(c.answer!.buttons), open: c.answer!.open && !c.old(widget.now())),
      'told' when c.answer != null && c.tell != null => _told(),
      'sorry' => _slip([..._head(), _says(c.sorry)], _live(c.buttons)),
      'form' => _slip([
        ..._head(big: true, line: c.title),
        const SizedBox(height: 8),
        TkSlipSmall(c.note.isEmpty ? 'It needs a few details first.' : c.note, size: 14.5),
      ], const [], foot: TkSlipAnswers([slipAnswer('Fill it in', _tap(() => unawaited(_fill())))])),
      'confirm' => _confirm(),
      'pay' when c.pay != null => _pays(c.pay!),
      'ask' when c.ask != null => _asks(),
      'pin' when c.pin != null => _pinned(),
      'link' => _links(),
      'code' when c.code != null => _coded(),
      'waiting' when c.until != null => _later(),
      'waiting' => _slip([..._head(line: c.title), const SizedBox(height: 10), TkSlipWaits('${c.name} is working on it')], const []),
      'unknown' => _unknown(),
      'trouble' => _trouble(),
      'pick' => _pick(),
      'add' => _slip([
        ..._head(big: true, line: c.app?.about ?? ''),
        const SizedBox(height: 8),
        TkSlipSmall('${appsInside(widget.auth) ? '${c.name} is not added to ${appShop(widget.auth, c.app?.knownAs.name ?? '')} yet.' : 'You have not added ${c.name}.'} Look at what it sees first.', size: 14.5),
      ], const [], foot: TkSlipAnswers([slipAnswer('Add ${c.name}', _tap(() => unawaited(_add())))])),
      'not_yours' => _notYours(),
      'remove' when !_owner => _slip([..._head(), _says('Only an owner of the business can remove it.')], const []),
      'remove' => _removes(),
      'closing' => _leaving ? _removes() : _closing(),
      'staying' => _slip([..._head(), _says('${c.name} is not closing its app after all.')], const []),
      'help' => _help(),
      _ => _slip([..._head(), _says(c.words)], const []),
    };
    return TkSlipFrame(width: 324, label: '${c.name}${c.title.isEmpty ? '' : ', ${c.title}'}', child: TkSlipGrow(child: paper));
  }

  /// A step that is over (a question answered, a PIN or a code typed) is one
  /// thin line, not a card.
  String? _past() {
    switch (c.view) {
      case 'ask' when c.ask != null && c.state != 'needs':
        final said = c.ask!.choices.where((x) => x.value == _picked).firstOrNull?.label;
        return said == null ? _over('${c.ask!.text} Answered') : '${c.ask!.text} $said';
      case 'pin' when c.pin != null && c.state != 'needs':
        return _over(c.pin!.wrong ? 'You tried your PIN again' : 'You entered your PIN');
      case 'code' when c.code != null && c.state != 'needs':
        return switch (c.state) { 'cancelled' => 'You did not bring an account', 'expired' => 'That code waited too long', _ => 'You typed the code' };
      case 'link' when c.state != 'needs' || _chose != null:
        return c.state == 'expired' ? 'This waited too long. Ask again if you still want it.' : c.state == 'cancelled' || _chose == false ? 'Account not brought' : 'You asked to bring your account';
      case 'waiting' when c.until != null && c.state != 'waiting' && c.state != 'overdue' && c.state != 'cancelled' && _chose == null:
        return 'It has answered this';
      case _:
        return null;
    }
  }

  Widget _removes() => _slip([
    ..._head(big: true),
    const SizedBox(height: 8),
    Text('Remove ${c.name}?', style: _title),
    TkSlipSmall('What you have with ${c.name} stays with ${c.name}. Add it again to see it here.', size: 14.5),
  ], const [], foot: TkSlipYesNo(yes: 'Remove', no: 'Keep it', chosen: _kept ? false : null, onAnswer: _busy || _kept ? null : (yes) => yes ? unawaited(_remove()) : setState(() => _leaving ? _leaving = false : _kept = true)));

  /// It says when it closes, once, to whoever has it.
  Widget _closing() {
    final h = c.help;
    return _slip([
      ..._head(),
      const SizedBox(height: 7),
      Text('${c.name} closes its app on ${c.closeDay}', style: _title),
      TkSlipSmall('You can use it until then. What you have with ${c.name} stays with ${c.name}.', size: 14.5),
    ], const [], foot: TkSlipAnswers([
      if (_owner) slipAnswer('Remove it', _tap(() => setState(() => _leaving = true)), quiet: true, said: 'Remove ${c.name}'),
      if (h.phone.isNotEmpty) slipAnswer('Talk to ${c.name}', _call(h.phone)) else if (h.email.isNotEmpty) slipAnswer('Talk to ${c.name}', _email(h.email)),
    ]));
  }

  /// Its buttons went after 7 days; a call and a page still open.
  List<AppButton> _live(List<AppButton> all) => c.old(widget.now()) ? [for (final b in all) if (b.token.isEmpty) b] : all;

  String _when(DateTime at) => dayInWords(at, widget.now()) == 'today' ? clock(at) : '${dayInWords(at, widget.now())}, ${clock(at)}';

  /// When an older answer is from, and the way to ask for it again.
  Widget _from() => Padding(
    padding: const EdgeInsets.only(top: 9),
    child: Row(
      children: [
        Expanded(child: TkSlipSmall('From ${_when(c.at!)}')),
        const SizedBox(width: 10),
        TkSlipWord(slipAnswer(_busy ? 'Asking…' : 'Refresh', _tap(() => unawaited(_do(() => _api.ask(c.handle, c.command, c.values)))), said: 'Refresh ${c.title.isEmpty ? c.name : c.title}'), size: 14.5),
      ],
    ),
  );

  TextStyle get _title => tkText(size: 17.5, weight: 650, lineHeight: 1.3, color: TkTheme.tokens(context).text);

  Widget _says(String words) => Padding(padding: const EdgeInsets.only(top: 8), child: Text(words, style: tkText(size: 15.5, lineHeight: 1.42, color: TkTheme.tokens(context).text)));

  /// Whose answer it is: large with a line under the name on a home card and
  /// where something is asked, small over an answer. [end]: beside it.
  List<Widget> _head({bool home = false, bool big = false, String line = '', Widget? end}) => [
    AppHead(
      name: c.name,
      colour: c.colour,
      big: home || big,
      lines: [line, if (home) c.answer!.title],
      end: end ?? (home ? TkSlipWord(slipAnswer('Open', _open, said: 'Open ${c.name}')) : null),
    ),
  ];

  /// [open]: it has a longer answer, before its own buttons.
  Widget _slip(List<Widget> children, List<AppButton> buttons, {Widget? foot, bool open = false}) {
    final under = foot ?? (buttons.isEmpty && !open ? null : _buttons(buttons, open: open));
    final photo = c.answer?.photo;
    final warn = TkPaperLook.of(context).warn;
    final closes = c.closes(widget.now())
        ? Padding(
            padding: under == null ? const EdgeInsets.only(bottom: 10) : const EdgeInsets.only(top: 10),
            child: TkSlipSays('b-clock', 'Closes on ${c.closeDay}', ink: warn, iconInk: warn, size: 14.5),
          )
        : null;
    final slow = c.slow && c.view != 'pay'
        ? Padding(
            padding: under == null && closes == null ? const EdgeInsets.only(bottom: 10) : const EdgeInsets.only(top: 10),
            child: TkSlipSays('b-clock', 'Slow to confirm payments right now', ink: warn, iconInk: warn, size: 14.5),
          )
        : null;
    return TkSlip(
      over: photo == null || photo.token.isEmpty ? null : AppPhoto(auth: widget.auth, photo: photo),
      under: under ?? closes ?? slow,
      child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: [...children, if (under != null || closes != null) ?slow, if (under != null) ?closes]),
    );
  }

  /// A page's button says where it goes: "Read more · gorro.example".
  static String _named(AppButton b) {
    final host = b.link.isEmpty ? '' : (Uri.tryParse(b.link)?.host ?? '').replaceFirst(RegExp(r'^www\.'), '');
    return host.isEmpty ? b.label : '${b.label} · $host';
  }

  /// Two: the one that matters at the end, in green. More: in pairs.
  Widget _buttons(List<AppButton> all, {bool open = false}) {
    final n = all.length + (open ? 1 : 0);
    final out = [if (open) slipAnswer(_opening ? 'Opening…' : 'Open', _tap(() => unawaited(_openFull())), quiet: n > 1, said: 'Open ${c.title.isEmpty ? c.name : c.title}'), for (final (i, b) in all.indexed) slipAnswer(_named(b), _tap(() => _press(b)), quiet: n == 2 && !open && i == 0, said: b.call.isNotEmpty ? '${b.label}, call ${b.call}' : null)];
    if (c.answer?.type == 'home' && n > 2) return TkSlipActs([if (open) (answer: out.first, icon: 'b-eye'), for (final (i, b) in all.indexed) (answer: out[i + (open ? 1 : 0)], icon: b.call.isNotEmpty ? 'b-phone' : appIcon(b.label))], named: c.name);
    return n > 2 ? TkSlipPairs(out, named: c.name) : TkSlipAnswers(out, named: c.name);
  }

  static TkStampTone _tone(String t) => switch (t) { 'good' => TkStampTone.good, 'warn' => TkStampTone.warn, 'bad' => TkStampTone.bad, _ => TkStampTone.quiet };

  Color? _ink(String t) {
    final look = TkPaperLook.of(context);
    return switch (t) { 'good' => look.good, 'warn' => look.warn, 'bad' => look.bad, _ => null };
  }

  /// A short title with a figure in it is what the card is about.
  static bool _figure(String s) => s.length <= 16 && RegExp(r'\d').hasMatch(s) && !RegExp('[A-Za-z]{4}').hasMatch(s);

  List<Widget> _body(AppAnswer a) {
    final t = TkTheme.tokens(context);
    final home = a.type == 'home';
    final stamp = a.state == null || a.state!.text.isEmpty ? null : TkStamp(stampWords(a.state!.text), tone: _tone(a.state!.tone), small: true);
    return [
      if (!home && (a.title.isNotEmpty || stamp != null))
        Padding(
          padding: const EdgeInsets.only(top: 7),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: _figure(a.title)
                    ? FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(a.title, maxLines: 1, style: tkText(size: 26, weight: 680, lineHeight: 1.25, letterSpacing: -0.6, color: t.text)))
                    : Text(a.title, style: _title),
              ),
              if (stamp != null) ...[const SizedBox(width: 10), stamp],
            ],
          ),
        ),
      if (home && stamp != null) Align(alignment: Alignment.centerLeft, child: stamp),
      if (a.sub.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 1), child: TkSlipSmall(a.sub, size: 14.5)),
      if (a.text.isNotEmpty) _says(a.text),
      if (a.tiles.isNotEmpty) ...[
        const SizedBox(height: 11),
        AppTiles(a.tiles),
      ],
      if (a.people.isNotEmpty) AppPeople(a.people),
      if (a.progress != null) AppProgressBar(a.progress!),
      if (a.terms.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: AppPairs(a.terms, big: true)),
      if (a.terms.isNotEmpty && a.pairs.isNotEmpty) Container(height: 1, margin: const EdgeInsets.only(top: 5), color: TkPaperLook.of(context).rule),
      if (a.pairs.isNotEmpty) _pairs(a.pairs),
      if (a.paper case final p? when p.link.isNotEmpty) Align(alignment: Alignment.centerLeft, child: TkSlipWord(slipAnswer(_named(p), _tap(() => _press(p))), size: 14.5)),
      if (a.type == 'list' && a.rows.isEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: TkSlipSmall(a.empty.isEmpty ? 'Nothing here yet.' : a.empty, size: 14.5)),
      if (a.rows.isNotEmpty) ..._rows(a.rows),
      if (a.steps.isNotEmpty) AppSteps(a.steps),
    ];
  }

  Widget _pairs(List<(String, String)> pairs) => Padding(padding: const EdgeInsets.only(top: 9), child: AppPairs(pairs));

  List<Widget> _rows(List<({String title, String sub, String value, AppWord? state, AppButton? button})> rows) {
    final t = TkTheme.tokens(context);
    final shown = _all ? rows : rows.take(AppChatCard.rows).toList();
    final quiet = tkText(size: 13.5, lineHeight: 1.35, color: t.muted);
    return [
      const SizedBox(height: 4),
      for (final (i, x) in shown.indexed) ...[
        if (i > 0) Container(height: 1, color: TkPaperLook.of(context).rule),
        Padding(
          padding: const EdgeInsets.symmetric(vertical: 9),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [Text(x.title, style: tkText(size: 15.3, weight: 570, lineHeight: 1.32, color: t.text)), if (x.sub.isNotEmpty) Text(x.sub, style: quiet)],
                ),
              ),
              const SizedBox(width: 12),
              Flexible(
                flex: 0,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 140),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.end,
                    children: [
                      if (x.value.isNotEmpty) Text(x.value, textAlign: TextAlign.end, style: tkText(size: 15.3, weight: 640, lineHeight: 1.32, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                      if (x.state case final s? when s.text.isNotEmpty) Text(s.text, textAlign: TextAlign.end, style: quiet.copyWith(color: _ink(s.tone))),
                      if (x.button case final b? when b.token.isEmpty || !c.old(widget.now())) TkSlipWord(slipAnswer(b.label, _tap(() => _press(b)), said: '${b.label}: ${x.title}'), close: true, size: 14.5),
                    ],
                  ),
                ),
              ),
            ],
          ),
        ),
      ],
      if (shown.length < rows.length) TkSlipAnswers([slipAnswer('See all ${rows.length}', () => setState(() => _all = true))], start: true),
    ];
  }

  Widget _confirm() {
    final chosen = _chose ?? switch (c.state) { 'asking' => null, 'cancelled' => false, 'expired' => null, _ => true };
    final open = c.state == 'asking' && _chose == null && !_busy;
    return _slip(
      [
        ..._head(big: true, line: c.title),
        if (c.answer != null) ..._body(c.answer!) else if (c.pairs.isNotEmpty) _pairs(c.pairs),
        if (_chose == true && _busy) ...[const SizedBox(height: 10), TkSlipWaits('Asking ${c.name}')],
        if (c.state == 'expired') const Padding(padding: EdgeInsets.only(top: 9), child: TkSlipSmall('This waited too long, so nothing was done. Ask again if you still want it.')),
      ],
      const [],
      foot: c.state == 'expired' ? null : TkSlipYesNo(yes: c.answer?.type == 'terms' ? 'Agree' : 'Yes', no: 'No', chosen: chosen, onAnswer: open ? (yes) => unawaited(_answer(yes)) : null),
    );
  }

  /// What a card that waited for the person says once it is over.
  String _over(String done) => switch (c.state) {
    'cancelled' => 'You left this. Nothing was done.',
    'expired' => 'This waited too long, so nothing was done. Ask again if you still want it.',
    _ => done,
  };

  Widget _overLine(String words) => Padding(padding: const EdgeInsets.only(top: 9), child: TkSlipSmall(words, size: 14.5));

  Widget _asks() {
    final t = TkTheme.tokens(context);
    final a = c.ask!;
    final open = c.state == 'needs' && (_picked == null || _busy);
    final said = a.choices.where((x) => x.value == _picked).firstOrNull?.label;
    return _slip(
      [
        ..._head(big: true, line: c.title),
        _says(a.text),
        if (!open) _overLine(_over(said ?? 'Answered')),
        if (open && a.choices.isNotEmpty) ...[
          const SizedBox(height: 6),
          for (final (i, x) in a.choices.indexed) ...[
            if (i > 0) Container(height: 1, color: TkPaperLook.of(context).rule),
            _choice(
              said: [x.label, x.sub, x.note].where((w) => w.isNotEmpty).join(', '),
              onTap: () => unawaited(_pickedOne(x.value)),
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(x.label, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: TkLook.of(context).accent)),
                      if (x.sub.isNotEmpty) Text(x.sub, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                    ],
                  ),
                ),
                if (x.note.isNotEmpty) ...[
                  const SizedBox(width: 12),
                  ConstrainedBox(constraints: const BoxConstraints(maxWidth: 120), child: Text(x.note, textAlign: TextAlign.end, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted))),
                ],
              ],
            ),
          ],
        ],
      ],
      const [],
      foot: open && a.choices.isEmpty ? TkSlipAnswers([slipAnswer('Answer', _tap(() => unawaited(_typeAnswer())))]) : null,
    );
  }

  Widget _pinned() {
    final n = c.name, needs = c.state == 'needs';
    return _slip(
      [
        ..._head(line: c.title),
        const SizedBox(height: 10),
        TkSlipSays('lock', needs ? '$n asks for your $n PIN' : _over(c.pin!.wrong ? 'You tried your $n PIN again' : 'You entered your $n PIN'), bold: needs, size: 15),
      ],
      const [],
      foot: needs ? TkSlipAnswers([slipAnswer('Enter it', _tap(() => unawaited(_pin(c))))]) : null,
    );
  }

  Widget _links() {
    final n = c.name, needs = c.state == 'needs' && _chose == null;
    return _slip(
      [
        ..._head(line: c.title),
        _says('$n does not know this Taskiem account yet. If you have an account with $n, bring it here.'),
        if (!needs) _overLine(c.state == 'expired' ? 'This waited too long. Ask again if you still want it.' : c.state == 'cancelled' || _chose == false ? 'Not now' : 'Done'),
      ],
      const [],
      foot: needs
          ? TkSlipAnswers([
              slipAnswer('Not now', _tap(() => unawaited(_leave())), quiet: true),
              slipAnswer(_busy ? 'Asking…' : 'Bring my account', _tap(() => unawaited(_do(() => _api.bring(c.handle, c.request)).then((_) => widget.onChanged())))),
            ])
          : null,
    );
  }

  Widget _coded() {
    final n = c.name, needs = c.state == 'needs', to = c.code!.sentTo;
    return _slip(
      [
        ..._head(line: c.title),
        const SizedBox(height: 10),
        TkSlipSays(
          'lock',
          switch (c.state) {
            'needs' => to.isEmpty ? '$n sent you a code' : '$n sent a code to $to',
            'cancelled' => 'You did not bring an account',
            'expired' => 'That code waited too long',
            _ => 'You typed the code',
          },
          bold: needs,
          size: 15,
        ),
      ],
      const [],
      foot: needs ? TkSlipAnswers([slipAnswer('Type the code', _tap(() => unawaited(_code(c))))]) : null,
    );
  }

  /// A message the company started: what it says, its buttons or its yes and
  /// no, and the way to hear no more of them.
  Widget _told() {
    final n = c.name, a = c.answer!, tell = c.tell!;
    final asks = tell.yes.isNotEmpty;
    final chosen = _chose ?? tell.said;
    final open = asks && c.state == 'asking';
    final again = asks && c.state == 'unknown' && tell.said != null;
    final over = !asks || open || c.state == 'done' || c.state == 'sorry'
        ? ''
        : switch (c.state) {
            'unknown' => 'We do not know yet whether $n has your answer. Send it again: it is counted once.',
            'working' => 'Telling $n…',
            'expired' => 'This waited too long to be answered.',
            _ => 'This is over.',
          };
    return _slip(
      [
        ..._head(line: tell.line),
        ..._body(a),
        if (over.isNotEmpty) _overLine(over),
        Padding(
          padding: const EdgeInsets.only(top: 9),
          child: Row(
            children: [
              Expanded(child: TkSlipSmall(_muted ? '$n is muted' : '$n sent you this')),
              if (_owner) const SizedBox(width: 10),
              if (_owner) TkSlipWord(slipAnswer(_muted ? 'Undo' : 'Mute', _tap(() => unawaited(_mute(!_muted))), quiet: true, said: _muted ? 'Undo muting $n' : 'Mute $n'), size: 14.5),
            ],
          ),
        ),
      ],
      asks ? const [] : _live(a.buttons),
      foot: again
          ? TkSlipAnswers([slipAnswer(_busy ? 'Sending…' : 'Send it again', _tap(() => unawaited(_say(tell.said!))))])
          : asks && over.isEmpty
          ? TkSlipYesNo(yes: tell.yes, no: tell.no, chosen: chosen, onAnswer: open && _chose == null && !_busy ? (yes) => unawaited(_say(yes)) : null)
          : null,
    );
  }

  /// The number made for this payment, once asked for.
  AppPayAccount? _bank;

  Future<void> _pay(AppPay p) async {
    await payFromWallet(context, widget.auth, WalletPays.app(payment: p.id, what: p.what, to: p.to, shop: p.shop), amountKobo: p.amountKobo);
    await widget.onChanged();
  }

  Future<void> _byBank(AppPay p) => _do(() async {
    final got = await _api.payByBank(p.id);
    if (mounted) setState(() => _bank = got);
    if (mounted) _watch();
    return const [];
  });

  Future<void> _copy(String words) => Clipboard.setData(ClipboardData(text: words));

  /// A payment it asks for, one card until the company says it has it.
  Widget _pays(AppPay p) {
    final n = c.name, h = c.help, t = TkTheme.tokens(context);
    final state = c.state == 'asked' && _chose == false ? 'declined' : c.state;
    // One stamp: the company's own word, when its answer has one.
    final word = state == 'paid' && (c.answer?.state?.text ?? '').isNotEmpty ? null : AppPay.stamp(state);
    final head = _head(line: c.title, end: word == null ? null : TkStamp(word.$1, tone: _tone(word.$2), small: true));
    final receipt = p.payment.isEmpty ? null : slipAnswer('Receipt', _tap(() => unawaited(openPayment(context, p.shop ? widget.auth : widget.auth.you, p.payment))), quiet: true, said: 'Receipt for ${p.amount}');
    final figure = Padding(
      padding: const EdgeInsets.only(top: 7),
      child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(p.amount, maxLines: 1, style: tkText(size: 26, weight: 680, lineHeight: 1.25, letterSpacing: -0.6, color: t.text))),
    );
    if (state == 'asked') {
      final bank = _bank;
      final other = slipAnswer(_busy ? 'One moment…' : p.fromWallet ? 'Pay by bank transfer instead' : 'Pay by bank transfer', _tap(() => unawaited(_byBank(p))));
      return _slip(
        [
          ...head,
          if (c.answer != null) ..._body(c.answer!) else figure,
          _pairs(p.facts(said: c.answer != null)),
          if (c.note.isNotEmpty) _overLine(c.note),
          if (c.slow) ...appSlowSays(context, n),
          if (_asked) _wasAsked(),
          if (bank != null) ...[
            const SizedBox(height: 10),
            Container(height: 1, color: TkPaperLook.of(context).rule),
            const SizedBox(height: 10),
            TkSlipSmall('Send exactly ${p.amount} from your bank. This number is for this payment only.', size: 14.5),
            TkSlipCopy(label: '${bank.bank} · ${bank.name}', words: bank.number, copy: 'Copy the account number', big: true, spoken: bank.number.split('').join(' '), onCopy: () => _copy(bank.number)),
            const TkSlipSmall('This card says when the money comes.', size: 14.5),
          ] else if (p.fromWallet && !p.shop) ...[
            const SizedBox(height: 6),
            Align(alignment: Alignment.centerLeft, child: TkSlipWord(other, size: 14.5)),
          ],
        ],
        const [],
        foot: p.shop && !p.mayPay ? _askOwner(() => _api.askOwnerToPay(p.id), said: 'to pay ${p.amount} to $n', before: slipAnswer('Not now', _tap(() => unawaited(_leave())), quiet: true, said: 'Not now: ${p.amount} to $n')) : TkSlipAnswers([
          slipAnswer('Not now', _tap(() => unawaited(_leave())), quiet: true, said: 'Not now: ${p.amount} to $n'),
          if (p.fromWallet || p.shop) slipAnswer('Pay ${p.amount}', _tap(() => unawaited(_pay(p)))) else if (bank == null) other,
        ]),
      );
    }
    // A business's, sent by someone whose payments an owner approves.
    if (state == 'approval') {
      return _slip(
        [
          ...head,
          figure,
          TkSlipSmall('For ${p.what}', size: 14.5),
          const SizedBox(height: 9),
          TkSlipSays('b-clock', 'We have asked ${p.owners} to approve this. Nothing is paid yet.', iconInk: TkPaperLook.of(context).warn, size: 15),
          if (p.people.isNotEmpty) _pairs(p.people),
        ],
        const [],
        foot: TkSlipAnswers([slipAnswer('Cancel it', _tap(() => unawaited(_leave())), quiet: true, said: 'Cancel it: ${p.amount} to $n')]),
      );
    }
    final says = p.says(n, state, c.note);
    if (state == 'paid') {
      final all = _live(c.answer?.buttons ?? c.buttons);
      return _slip(
        [
          ...head,
          if (c.answer != null) ..._body(c.answer!) else if (c.sorry.isNotEmpty) _says(c.sorry),
          _overLine(says),
          if (p.shop && p.people.isNotEmpty) _pairs(p.people),
          // Two at the foot; with more of the company's own, it stands here.
          if (receipt != null && all.length > 1) Align(alignment: Alignment.centerLeft, child: TkSlipWord(receipt, size: 14.5)),
        ],
        all,
        foot: receipt != null && all.length < 2 ? TkSlipAnswers([receipt, for (final b in all) slipAnswer(_named(b), _tap(() => _press(b)))], named: n) : null,
      );
    }
    final steps = p.steps(n, state, c.note);
    final talk = steps.isEmpty && state != 'checking' || state == 'telling'
        ? null
        : h.phone.isNotEmpty
        ? slipAnswer('Call $n', _call(h.phone))
        : h.email.isNotEmpty
        ? slipAnswer('Email $n', _email(h.email))
        : null;
    return _slip(
      [
        ...head,
        figure,
        TkSlipSmall(state == 'checking' ? '${p.shop ? 'Paid' : 'You paid'}, for ${p.what}' : 'For ${p.what}', size: 14.5),
        if (state == 'checking') TkSlipSays('b-clock', '$n has your money and has not confirmed it yet. We keep asking. You will not pay twice.', iconInk: TkPaperLook.of(context).warn, size: 15),
        if (steps.isNotEmpty) AppSteps(steps),
        if (says.isNotEmpty) _overLine(says),
        if (p.shop && p.people.isNotEmpty) _pairs(p.people),
        if (state == 'expired' && c.note.isNotEmpty) _overLine(c.note),
      ],
      const [],
      foot: receipt == null && talk == null ? null : TkSlipAnswers([?receipt, ?talk]),
    );
  }

  /// The company answers later, by itself: they can leave the chat.
  Widget _later() {
    final n = c.name, h = c.help, look = TkPaperLook.of(context);
    final stopped = c.state == 'cancelled' || _chose == false;
    final waits = !stopped && (c.state == 'waiting' || c.state == 'overdue');
    return _slip(
      [
        ..._head(line: c.title),
        const SizedBox(height: 10),
        TkSlipSays(
          waits ? 'b-clock' : 'b-check',
          stopped
              ? 'You stopped this'
              : switch (c.state) {
                  'waiting' => c.note,
                  'overdue' => '$n has not answered yet. We still tell you when it does.',
                  _ => '$n has answered this',
                },
          iconInk: waits ? look.warn : look.good,
          bold: true,
          size: 15,
        ),
      ],
      const [],
      foot: !waits
          ? null
          : TkSlipAnswers([
              if (c.state == 'overdue' && h.phone.isNotEmpty) slipAnswer('Call $n', _call(h.phone), quiet: true) else if (c.state == 'overdue' && h.email.isNotEmpty) slipAnswer('Email $n', _email(h.email), quiet: true),
              slipAnswer(_busy ? 'Asking $n…' : c.stop.isEmpty ? 'Stop waiting' : c.stop, _tap(() => unawaited(_leave()))),
            ]),
    );
  }

  /// One of a few to press, a line of its own.
  Widget _choice({required String said, required VoidCallback onTap, required List<Widget> children}) => Semantics(
    container: true,
    button: true,
    label: said,
    onTap: _tap(onTap),
    excludeSemantics: true,
    child: TkPress(
      scale: 0.985,
      onTap: _tap(onTap),
      child: Container(
        constraints: const BoxConstraints(minHeight: 50),
        padding: const EdgeInsets.symmetric(vertical: 8),
        child: AnimatedOpacity(duration: tkStill(context) ? Duration.zero : Tk.tPicker, opacity: _busy ? 0.5 : 1, child: Row(children: children)),
      ),
    ),
  );

  Widget _unknown() {
    final settled = c.state == 'done' || c.state == 'sorry';
    // Ended badly, or never known and too long ago to ask here.
    if (c.state == 'trouble' || c.state == 'lost') {
      final h = c.help;
      return _slip(
        [
          ..._head(line: c.title),
          const SizedBox(height: 10),
          TkSlipSays(
            'b-alert',
            c.state == 'lost'
                ? 'We never learned whether ${c.name} did this, and it is too long ago to ask here. Ask ${c.name} itself.'
                : '${c.name} did not finish this. Some of it may have been done: ask ${c.name} before you try again.',
            iconInk: TkPaperLook.of(context).warn,
            bold: true,
            size: 15,
          ),
        ],
        const [],
        foot: h.phone.isNotEmpty
            ? TkSlipAnswers([slipAnswer('Call ${c.name}', _call(h.phone))])
            : h.email.isNotEmpty
            ? TkSlipAnswers([slipAnswer('Email ${c.name}', _email(h.email))])
            : null,
      );
    }
    return _slip(
      [
        ..._head(line: c.title),
        const SizedBox(height: 10),
        if (settled)
          TkSlipSays('b-check', '${c.name} has answered this', iconInk: TkPaperLook.of(context).good, bold: true)
        else
          TkSlipSays('b-clock', 'We do not know yet whether ${c.name} did this. Ask again: it is never done twice.', iconInk: TkPaperLook.of(context).warn, bold: true, size: 15),
      ],
      const [],
      foot: settled
          ? null
          : TkSlipAnswers([
              slipAnswer(_busy ? 'Asking…' : 'Ask again', _tap(() => unawaited(_do(() => _api.confirm(c.request)).then((_) => widget.onChanged())))),
            ]),
    );
  }

  Widget _trouble() {
    final last = c.last;
    final at = c.lastAt;
    final when = at == null ? '' : _when(at);
    final words = c.troubleWords;
    final again = const {'down', 'slow', 'refused', 'nonsense'}.contains(c.trouble) && c.command.isNotEmpty;
    final h = c.help;
    final unheard = c.trouble == 'unheard';
    final answers = [
      if (unheard && (!appsInside(widget.auth) || widget.auth.can('money.pay')))
        slipAnswer('My receipts', _tap(() => unawaited(tkPush<void>(context, SentPaymentsPage(auth: appsInside(widget.auth) ? widget.auth : widget.auth.you)))), quiet: true),
      if (h.phone.isNotEmpty) slipAnswer('Call ${c.name}', _call(h.phone), quiet: again),
      if (h.phone.isEmpty && h.email.isNotEmpty) slipAnswer('Email ${c.name}', _email(h.email), quiet: again),
      if (again) slipAnswer(_busy ? 'Trying…' : 'Try again', _tap(() => unawaited(_do(() => _api.ask(c.handle, c.command, c.values))))),
    ];
    return _slip(
      [
        ..._head(line: unheard ? 'Stopped by Taskiem' : ''),
        const SizedBox(height: 9),
        TkSlipSays(unheard ? 'b-lock' : 'b-clock', '$words${last != null && when.isNotEmpty ? ' What you see below is from $when.' : ''}', iconInk: TkPaperLook.of(context).warn, bold: true, size: 15),
        // The figures of the last home card, as lines: not a card of today.
        if (unheard) ...[
          TkSlipSmall('What you have there stays with ${c.name}. Talk to them about your money.', size: 14.5),
          if (c.pairs.isNotEmpty) _pairs(c.pairs),
        ],
        if (last != null && last.tiles.isNotEmpty) _pairs([for (final x in last.tiles) (x.label, x.sub.isEmpty ? x.value : '${x.value}, ${x.sub}'), ...last.pairs]) else if (last != null) ..._body(last),
      ],
      const [],
      foot: answers.isEmpty ? null : TkSlipAnswers(answers),
    );
  }

  VoidCallback _call(String phone) => () => unawaited(openOrSay(context, () => callPhone(phone), 'The phone could not be opened. Their number is $phone.'));
  VoidCallback _email(String email) => () => unawaited(openOrSay(context, () => mailTo(email), 'Your email could not be opened. Their address is $email.'));

  Future<void> _fill() async {
    final got = await showTkOpenSheet<List<TaskiemMessage>>(
      context,
      (_) => AppFormSheet(auth: widget.auth, handle: c.handle, name: c.name, colour: c.colour, command: c.command, title: c.title, form: c.form ?? const {}, values: c.values, note: c.note),
    );
    if (got != null) widget.onSaid(got);
  }

  Widget _pick() {
    final t = TkTheme.tokens(context);
    // Heard in their own words, it is one of a few; after "/name", all of it.
    final many = {for (final o in c.options) o.handle}.length > 1;
    return _slip([
      if (!many) ..._head(big: true, line: 'What would you like to do?') else Text('Which of these?', style: _title),
      const SizedBox(height: 6),
      for (final (i, o) in c.options.indexed) ...[
        if (i > 0) Container(height: 1, color: TkPaperLook.of(context).rule),
        _choice(
          said: '${many ? '${o.name}: ' : ''}${o.title}${o.about.isEmpty ? '' : ', ${o.about}'}',
          onTap: () => unawaited(_do(() => _api.ask(o.handle, o.command, o.values))),
          children: [
            if (many) ...[AppMark(name: o.name, colour: o.colour, size: 34), const SizedBox(width: 11)],
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(o.title, style: tkText(size: 15.5, weight: 600, lineHeight: 1.3, color: TkLook.of(context).accent)),
                  if (o.about.isNotEmpty || many) Text([if (many) o.name, if (o.about.isNotEmpty) o.about].join(' · '), style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                ],
              ),
            ),
          ],
        ),
      ],
    ], const []);
  }

  Widget _help() {
    final h = c.help;
    return _slip(
      [
        ..._head(big: true, line: c.app?.company ?? ''),
        const SizedBox(height: 8),
        TkSlipSmall('${c.name} runs this, so ask ${c.name} about what you have there.', size: 14.5),
        if (h.phone.isNotEmpty || h.email.isNotEmpty || h.hours.isNotEmpty) _pairs([if (h.phone.isNotEmpty) ('Phone', h.phone), if (h.email.isNotEmpty) ('Email', h.email), if (h.hours.isNotEmpty) ('Open', h.hours)]),
      ],
      const [],
      foot: TkSlipAnswers([
        slipAnswer('What it sees', _open, quiet: h.phone.isNotEmpty || h.email.isNotEmpty),
        if (h.phone.isNotEmpty) slipAnswer('Call ${c.name}', _call(h.phone)) else if (h.email.isNotEmpty) slipAnswer('Email ${c.name}', _email(h.email)),
      ]),
    );
  }
}

/// The figures of a home, small, in tiles of their own colours.
class AppTiles extends StatelessWidget {
  const AppTiles(this.tiles, {super.key});
  final List<({String label, String value, String sub})> tiles;

  @override
  Widget build(BuildContext context) => TkTileGrid([
    for (final (i, x) in tiles.indexed)
      TkFigureTile(tone: const [TkTileTone.phone, TkTileTone.account, TkTileTone.email, TkTileTone.address][i % 4], value: x.value, label: x.label, sub: x.sub),
  ]);
}

/// Where something is: each step done, now or next.
class AppSteps extends StatelessWidget {
  const AppSteps(this.steps, {super.key});
  final List<({String title, String sub, String state})> steps;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkPaperLook.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 6),
        for (final x in steps)
          Semantics(
            container: true,
            label: '${x.title}${x.sub.isEmpty ? '' : ', ${x.sub}'}: ${switch (x.state) { 'done' => 'done', 'now' => 'now', _ => 'next' }}',
            excludeSemantics: true,
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 7),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: 24,
                    height: MediaQuery.textScalerOf(context).scale(20),
                    child: Center(
                      child: switch (x.state) {
                        'done' => TkIcon('b-check', size: 19, stroke: 2.3, color: look.good),
                        'now' => TkIcon('b-clock', size: 19, stroke: 2, color: look.warn),
                        _ => Container(width: 13, height: 13, decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: t.muted.withValues(alpha: 0.6), width: 1.6))),
                      },
                    ),
                  ),
                  const SizedBox(width: 11),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(x.title, style: tkText(size: 15.3, weight: x.state == 'next' ? 400 : 570, lineHeight: 1.32, color: x.state == 'next' ? t.muted : t.text)),
                        if (x.sub.isNotEmpty) Text(x.sub, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}

/// A photo of an answer, twice as wide as it is high; nothing when it cannot
/// be fetched.
class AppPhoto extends StatelessWidget {
  const AppPhoto({super.key, required this.auth, required this.photo, this.path});
  final Auth auth;

  /// Where it is read from, when not an app's answer.
  final String? path;
  final ({String words, String token}) photo;

  @override
  Widget build(BuildContext context) => Semantics(
    image: true,
    label: photo.words,
    child: LayoutBuilder(
      builder: (context, box) => ApiImage(
        transport: auth.transport,
        path: path ?? AppsApi(auth).photo(photo.token),
        width: box.maxWidth,
        height: box.maxWidth / 2,
        placeholder: const SizedBox(width: double.infinity),
      ),
    ),
  );
}

/// Whose card it is: an app's mark and name, [lines] under it, and what is
/// beside it.
class AppHead extends StatelessWidget {
  const AppHead({super.key, required this.name, required this.colour, this.big = false, this.lines = const [], this.end});
  final String name, colour;
  final bool big;
  final List<String> lines;
  final Widget? end;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Row(
      children: [
        AppMark(name: name, colour: colour, size: big ? 42 : 26),
        SizedBox(width: big ? 11 : 9),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              AppName(name, style: tkText(size: big ? 17 : 14.5, weight: 650, lineHeight: 1.3, color: t.text)),
              for (final x in lines) if (x.isNotEmpty) Text(x, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
            ],
          ),
        ),
        if (end != null) ...[const SizedBox(width: 10), end!],
      ],
    );
  }
}

/// What a company says, a label and its value to a line.
class AppPairs extends StatelessWidget {
  const AppPairs(this.pairs, {super.key, this.big = false, this.short = false});

  /// Short labels: the value has most of the line.
  final bool short;

  /// What terms are about: what they get, and what they give.
  final bool big;
  final List<(String, String)> pairs;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (final (label, value) in pairs)
          MergeSemantics(
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 5),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  // A short label is as wide as its words, unless they are large.
                  if (short && MediaQuery.textScalerOf(context).scale(10) < 13)
                    Text(label, style: tkText(size: 14.8, lineHeight: 1.32, color: t.muted))
                  else
                    ConstrainedBox(constraints: const BoxConstraints(maxWidth: 140), child: Text(label, style: tkText(size: big ? 16 : 14.8, lineHeight: 1.32, color: t.muted))),
                  const SizedBox(width: 14),
                  Flexible(
                    child: Text(value, textAlign: TextAlign.end, style: tkText(size: big ? 18 : 14.8, weight: big ? 680 : 620, lineHeight: 1.32, color: t.text).copyWith(fontFeatures: const [FontFeature.tabularFigures()])),
                  ),
                ],
              ),
            ),
          ),
      ],
    );
  }
}

/// Its system confirms nothing for anyone now: who is about to pay, or to
/// agree to it, is told and chooses.
List<Widget> appSlowSays(BuildContext context, String name) => [
  const SizedBox(height: 9),
  TkSlipSays('b-clock', '$name is slow to confirm payments right now.', iconInk: TkPaperLook.of(context).warn, bold: true, size: 15),
  TkSlipSmall('You can still pay. It may take longer, and we’ll tell you when $name confirms it.', size: 14.5),
];
