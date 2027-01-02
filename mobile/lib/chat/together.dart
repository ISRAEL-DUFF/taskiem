// Paying together (docs/spec/pay-together.md): one bill of a group's, paid
// by its members each from their own wallet into the group's. Here: its
// words, whose share is whose, the group's bills as this phone knows them
// (TogetherBook), and what a person may do with one. Drawn by the card in
// the group (together_card.dart), its page (together_page.dart) and the
// sheets that ask for one (together_ask.dart).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../kit/modal.dart' show showTkToast;
import '../theme/look.dart';
import 'groups.dart' show askSure;
import 'my_chat.dart' show sayFailure;
import 'pay_from_wallet.dart';
import 'people_live.dart';
import 'words.dart';
import 'you_wallet.dart' show youProved;

// --- words (tested on their own) ---

/// What a bill is for: its key, its name, its icon.
const togetherWhats = [
  ('water', 'Water', 'b-drop'),
  ('repair', 'Repair', 'b-tools'),
  ('security', 'Security', 'b-shield'),
  ('event', 'Event', 'b-calendar'),
  ('trip', 'Trip', 'b-bus'),
  ('gift', 'Gift', 'b-gift'),
  ('other', 'Something else', 'b-money'),
];

/// The same, those a group is likelier to pay for first: a building's
/// where flats, shops or houses pay a share, people's otherwise.
List<(String, String, String)> togetherWhatsFor(bool building) => building
    ? togetherWhats
    : [
        for (final k in const ['event', 'trip', 'gift', 'repair', 'water', 'security', 'other']) togetherWhats.firstWhere((w) => w.$1 == k),
      ];

/// A bill's name, as an example of one.
String togetherLike(String what) => switch (what) { 'water' => 'Water tanker', 'security' => 'The gate man', 'event' => 'End of year party', 'trip' => 'Bus to Badagry', 'gift' => 'Gift for Tolu', 'other' => 'Diesel for the generator', _ => 'Water pump repair' };

String togetherIcon(String what) => togetherWhats.where((w) => w.$1 == what).firstOrNull?.$3 ?? 'b-money';

/// Its ink; its ground is the same, faint.
Color togetherInk(BuildContext context, String what) {
  final p = TkPaperLook.of(context);
  return switch (what) { 'water' || 'repair' || 'trip' => p.blue, 'security' || 'event' => p.warn, _ => TkLook.of(context).accent };
}

const _days = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

/// The day now in Lagos, where a bill's day is counted.
DateTime _lagosDay(DateTime now) {
  final l = now.toUtc().add(const Duration(hours: 1));
  return DateTime.utc(l.year, l.month, l.day);
}

/// A bill's day, from now: "today", "tomorrow", "Friday", "12 February".
String togetherDay(String ymd, DateTime now) {
  final d = DateTime.tryParse('${ymd}T00:00:00Z');
  if (d == null) return ymd;
  final n = d.difference(_lagosDay(now)).inDays;
  return switch (n) { 0 => 'today', 1 => 'tomorrow', -1 => 'yesterday', > 1 && < 7 => _days[d.weekday - 1], _ => '${d.day} ${_months[d.month - 1]}' };
}

/// A day whole, for a field: "Friday 8 January".
String togetherDayLong(DateTime d) => '${_days[d.weekday - 1]} ${d.day} ${_months[d.month - 1]}';

/// What a group calls those that pay a share, from their names: "flat" of
/// Flat 1 and Flat 2, "shop" of Shop 1; "place" where most have no such
/// name. The server says the same (unitsCalled).
String togetherPlace(Iterable<String> labels) {
  final n = <String, int>{};
  for (final l in labels) {
    final w = l.trim().toLowerCase().split(RegExp(r'\s+')).first;
    n[w] = (n[w] ?? 0) + 1;
  }
  return const ['flat', 'shop', 'room', 'house', 'unit'].where((w) => (n[w] ?? 0) * 2 > labels.length).firstOrNull ?? 'place';
}

/// Of a bill, or a group's list: '' where each person pays a share.
String togetherPlaceOf(Together b) => b.building ? togetherPlace({for (final s in b.shares) s.unitId: s.name}.values) : '';
String togetherUnitsPlace(GroupUnits? u) => u?.building == true ? togetherPlace(u!.units.map((x) => x.label)) : '';

/// "Flats", "Shops": the heading over them.
String togetherPlacesTitle(GroupUnits? u) {
  final p = togetherUnitsPlace(u);
  return p.isEmpty ? '' : '${p[0].toUpperCase()}${p.substring(1)}s';
}

/// "7 flats", "3 shops"; "1 person" where [place] is ''.
String togetherCount(int n, String place) => place.isEmpty ? '$n ${n == 1 ? 'person' : 'people'}' : '$n $place${n == 1 ? '' : 's'}';

/// What each pays: "₦6,000 each", "about" it where the naira do not divide;
/// nothing where the shares differ.
String togetherEach(Iterable<int> shares) {
  if (shares.length < 2) return '';
  final least = shares.reduce((a, b) => a < b ? a : b), most = shares.reduce((a, b) => a > b ? a : b);
  if (most == least) return '${naira(least)} each';
  return most - least <= 100 ? 'about ${naira(least)} each' : '';
}

/// A flat's own part of its name under its face: "1" of Flat 1, when all
/// of them begin with the same word; a person's first name.
String togetherShort(String name, Iterable<String> all) {
  final cut = name.indexOf(' ');
  if (cut < 0) return name;
  final head = name.substring(0, cut + 1);
  return all.length > 1 && all.every((n) => n.startsWith(head)) ? name.substring(cut + 1) : name.substring(0, cut);
}

/// One flat's (or person's) part of a bill, all its rounds together.
class TogetherHome {
  TogetherHome(this.shares) : assert(shares.isNotEmpty);
  final List<TogetherSharesItem> shares;

  TogetherSharesItem get _last => shares.last;
  String get unit => _last.unitId;
  String get name => _last.name;
  List<TogetherPerson> get people => _last.people;
  bool get mine => shares.any((s) => s.mine);

  /// Nothing is asked of it any more.
  bool get paid => shares.every((s) => s.state != 'asked');
  bool get cant => !paid && shares.any((s) => s.cant == true);
  int get kobo => shares.fold(0, (n, s) => n + s.amountKobo);

  /// The share paid next: the newest asked, as the server takes them.
  TogetherSharesItem? get next => shares.where((s) => s.state == 'asked').lastOrNull;

  /// Who is in it, as the group calls them: "Ngozi Eze", "Ngozi and 2 more".
  String get who => switch (people.length) { 0 => '', 1 => people.first.name, final n => '${people.first.name.split(' ').first} and ${n - 1} more' };
}

/// Each flat or person a bill asks, in order; one left out of it is not.
List<TogetherHome> togetherHomes(Together b) {
  final by = <String, List<TogetherSharesItem>>{};
  for (final s in b.shares) {
    if (s.state != 'left_out') (by[s.unitId] ??= []).add(s);
  }
  return [for (final l in by.values) TogetherHome(l..sort((x, y) => x.round - y.round))];
}

/// The reader's own share still to pay, if any.
TogetherHome? togetherMine(Together b) => togetherHomes(b).where((h) => h.mine && !h.paid).firstOrNull;

/// How a bill stands, on its stamp: "" while it is being collected.
(String, TkStand) togetherStamp(Together b) => switch (b.state) {
  'done' => ('Paid', TkStand.good),
  'sending' => ('Being sent', TkStand.warn),
  'stuck' => ('Not sent', TkStand.bad),
  'short' => ('Not complete', TkStand.warn),
  'returning' => ('Going back', TkStand.warn),
  'returned' => ('Given back', TkStand.quiet),
  _ => ('', TkStand.quiet),
};

enum TkStand { good, warn, bad, quiet }

/// Who it goes to and where: "Sunday Ojo", "GTBank ••6789".
String togetherWhere(TogetherPayee p) => p.kind == 'wallet' ? 'Taskiem wallet' : [p.bank ?? '', if ((p.last4 ?? '').isNotEmpty) '••${p.last4}'].where((w) => w.isNotEmpty).join(' ');

/// What is happening to it, in a line; nothing while it is collected.
String togetherSays(Together b) {
  final to = b.payee?.name ?? 'them';
  return switch (b.state) {
    'sending' => switch (b.waits) {
      'limit' => 'The day’s limit is reached. It goes to $to tomorrow.',
      'hold' => 'The group’s wallet is on hold. Taskiem is looking at it.',
      'bank' => 'The bank has not answered yet. It is asked again by itself.',
      _ => 'On its way to $to.',
    },
    'done' => '$to has been paid.',
    'stuck' => b.stuckWhy == 'reversed' ? 'The bank sent it back. The money is safe here.' : 'The bank did not take it. The money is safe here.',
    'short' => b.mine ? 'The day passed. You asked, so you choose what happens.' : 'The day passed. ${b.askedBy} chooses what happens.',
    'returning' => 'Everyone who paid is getting their money back.',
    'returned' => switch (b.why) {
      'cancelled' => '${b.mine ? 'You' : b.askedBy} cancelled it. Everyone who paid has their money back.',
      'silence' => 'Nobody chose for 7 days, so everyone who paid has their money back.',
      _ => 'Everyone who paid has their money back.',
    },
    _ => '',
  };
}

/// What to know before paying, each in a line (§5.4).
List<String> togetherCareful(Together b) => [
  for (final c in b.careful)
    switch (c) {
      'new_group' => 'This group is less than a day old. Check with them before you pay.',
      'by_link' => '${b.askedBy} joined by the group’s link in the last day. Check with them before you pay.',
      'not_contact' => '${b.askedBy} is not in your contacts. Be sure you know who is asking.',
      _ => '',
    },
].where((w) => w.isNotEmpty).toList();

/// Where the money a person pays is kept, said as they pay (S5).
String togetherKept(Together b) => 'Kept apart for this alone. It pays ${b.payee?.name ?? 'who it is for'}, or it comes back to you.';

/// The reader's own money coming back to them.
String togetherBackWords(Iterable<TogetherBackItem> back) {
  if (back.isEmpty) return '';
  final all = naira(back.fold(0, (n, x) => n + x.amountKobo));
  final change = back.every((x) => x.reason == 'change');
  if (back.any((x) => x.state == 'stuck')) return '$all of yours is late coming back. Taskiem is on it.';
  if (back.any((x) => x.state != 'back')) return change ? '$all, your part of what the bank did not take, is on its way back.' : '$all is on its way back to you.';
  return change ? '$all, your part of what the bank did not take, is back in your wallet.' : '$all is back in your wallet.';
}

// --- the group's bills as this phone knows them ---

/// The bills of a group its cards show, and its flats: read when a card is
/// first drawn, and as they change.
class TogetherBook extends ChangeNotifier {
  TogetherBook(this.auth, this.group, {PeopleLive? live}) : live = live ?? PeopleLive.of(auth) {
    _heard = this.live?.togethers.listen((b) {
      if (b.groupId == group) put(b);
    });
  }
  final Auth auth;
  final String group;
  final PeopleLive? live;
  StreamSubscription<Together>? _heard;
  final _by = <String, Together>{};
  final _asked = <String>{}, _gone = <String>{};
  GroupUnits? _units;
  bool _unitsAsked = false, _disposed = false;

  TaskiemApi get api => auth.api;

  /// The name a person's face is drawn from: the reader's own, whom the
  /// server calls "You".
  String faceOf(TogetherPerson p) {
    final own = auth.me?.user?.name ?? '';
    return p.name == 'You' && own.isNotEmpty ? own : p.name;
  }

  Together? operator [](String id) => _by[id];

  /// Not the reader's to see (asked before they joined).
  bool gone(String id) => _gone.contains(id);

  /// A card of it is shown: read, once.
  void want(String id) {
    if (!_by.containsKey(id) && _asked.add(id)) scheduleMicrotask(() => read(id));
  }

  Future<void> read(String id) async {
    try {
      put((await api.getTogether(id: group, together: id)).together);
    } on ApiError catch (e) {
      if (e.status == 404) {
        _gone.add(id);
        _tell();
      } else {
        _asked.remove(id);
      }
    } on Object {
      _asked.remove(id);
    }
  }

  void put(Together b) {
    _by[b.id] = b;
    _gone.remove(b.id);
    _asked.add(b.id);
    _tell();
  }

  static const _over = {'done', 'returned'};
  static const _rest = Duration(seconds: 12);
  DateTime? _polled;

  /// Read again: those that can still change, when nothing tells of them;
  /// at most every [_rest], however often the chat is.
  Future<void> poll() async {
    if (live?.connected ?? false) return;
    final at = DateTime.now();
    if (_polled != null && at.difference(_polled!) < _rest) return;
    _polled = at;
    await Future.wait([
      for (final id in {..._asked, ..._by.keys})
        if (!_over.contains(_by[id]?.state) && !_gone.contains(id)) read(id),
      if (_units != null) readUnits(),
    ]);
  }

  GroupUnits? get units => _units;

  void wantUnits() {
    if (_unitsAsked) return;
    _unitsAsked = true;
    scheduleMicrotask(readUnits);
  }

  Future<void> readUnits() async {
    try {
      putUnits(await api.groupUnits(id: group));
    } on Object {
      _unitsAsked = false;
    }
  }

  void putUnits(GroupUnits u) {
    _units = u;
    _unitsAsked = true;
    _tell();
  }

  void _tell() {
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    unawaited(_heard?.cancel());
    super.dispose();
  }
}

// --- what a person may do with one ---

/// What can be done with a bill, each said on the page it was pressed on.
class TogetherActs {
  const TogetherActs(this.book);
  final TogetherBook book;
  Auth get _auth => book.auth;

  /// Pays [home]'s share (the reader's own when not given) from their own
  /// wallet, and reads the bill again.
  Future<void> pay(BuildContext context, Together b, [TogetherHome? home]) async {
    final h = home ?? togetherMine(b);
    final share = h?.next;
    if (h == null || share == null) return;
    await payFromWallet(context, _auth, WalletPays.together(bill: b, home: h), amountKobo: share.amountKobo);
    await book.read(b.id);
  }

  /// Does [f], puts what it answers in the book, says [done].
  Future<bool> _do(BuildContext context, Future<Together?> Function() f, [String? done]) async {
    try {
      final b = await f();
      if (b == null) return false;
      book.put(b);
      if (done != null && context.mounted) showTkToast(context, done);
      return true;
    } on Object catch (e) {
      if (context.mounted) showTkToast(context, sayFailure(e), error: true);
      return false;
    }
  }

  Future<bool> yes(BuildContext context, Together b) => _do(context, () async {
    final r = await youProved(
      context,
      _auth,
      'together.yes',
      'Send ${naira(b.amountKobo)} to ${b.payee?.name ?? 'them'}',
      (pin, passkey) => book.api.yesTogether(id: b.groupId, together: b.id, body: YesTogetherRequest(yes: true, pin: pin, passkey: passkey)),
      target: 'together:${b.id}',
    );
    return r?.together;
  }, 'You agreed');

  Future<bool> no(BuildContext context, Together b) async {
    final sure = await askSure(context, title: 'Say no to this?', icon: 'b-hand', body: 'The group sees that you said no. You can still change it until the money is sent.', ok: 'Say no', danger: true);
    if (!sure || !context.mounted) return false;
    return _do(context, () async => (await book.api.yesTogether(id: b.groupId, together: b.id, body: const YesTogetherRequest(yes: false))).together, 'You said no');
  }

  Future<bool> choose(BuildContext context, Together b, String choice, String done) =>
      _do(context, () async => (await book.api.chooseTogether(id: b.groupId, together: b.id, body: ChooseTogetherRequest(choice: choice))).together, done);

  Future<bool> giveBack(BuildContext context, Together b) async {
    final sure = await askSure(context, title: 'Give the money back?', icon: 'b-refund', body: 'Everyone who paid gets what they paid, back in the wallet it came from.', sum: ('Going back', naira(b.paidKobo)), ok: 'Give it back', cancel: 'Keep it');
    if (!sure || !context.mounted) return false;
    return choose(context, b, 'give_back', 'The money is going back');
  }

  Future<bool> remind(BuildContext context, Together b) => _do(context, () async => (await book.api.remindTogether(id: b.groupId, together: b.id)).together, 'Reminded, each in their own chat');

  Future<bool> again(BuildContext context, Together b) => _do(context, () async => (await book.api.againTogether(id: b.groupId, together: b.id)).together, 'Trying again');

  Future<bool> cant(BuildContext context, Together b) async {
    final sure = await askSure(context, title: 'Can’t pay yet?', icon: 'b-clock', body: 'Only ${b.askedBy} is told, and you are not reminded about this again. You can still pay.', ok: 'Tell ${b.askedBy}');
    if (!sure || !context.mounted) return false;
    return _do(context, () async => (await book.api.cantTogether(id: b.groupId, together: b.id)).together, '${b.askedBy} is told, no one else');
  }

  Future<bool> cancel(BuildContext context, Together b) async {
    final paid = b.paidKobo > 0;
    final sure = await askSure(
      context,
      title: 'Cancel this?',
      icon: 'b-refund',
      body: paid ? 'Everyone who paid gets their money back, in the wallet it came from.' : 'Nobody is asked to pay it any more.',
      sum: paid ? ('Going back', naira(b.paidKobo)) : null,
      ok: paid ? 'Cancel and give it back' : 'Cancel it',
      cancel: 'Keep it',
      danger: true,
    );
    if (!sure || !context.mounted) return false;
    return _do(context, () async => (await book.api.cancelTogether(id: b.groupId, together: b.id)).together, 'Cancelled');
  }
}
