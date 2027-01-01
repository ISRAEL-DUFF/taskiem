// What needs the person, at the end of Taskiem's conversation
// (docs/spec/chat-tools.md §6; web/src/pages/ChatAlerts.tsx, ChatStaff.tsx
// BriefingCard; kit.css .tk-brief, .tk-alert, .tk-approve): the day's
// briefing on pine, then a card for each thing to act on, with its next
// step and Later, and approvals with Decline and Approve.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../kit/motion.dart';
import '../kit/notice.dart' show showTkToast;
import '../kit/icon.dart';
import '../kit/kit.dart';
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/slip.dart';
import 'approve.dart';
import '../kit/tap_area.dart';
import '../theme/look.dart' show TkLook, TkPaperLook;
import '../theme/theme.dart';
import '../kit/forms.dart' show errorWords;
import '../app/session.dart' show uuid4;
import 'pickup_address.dart' show askPickupAddress;
import 'chats.dart' show ChatsData;
import 'stock_card.dart' show LowStockCard;
import 'give_task.dart';
import 'groups.dart' show askSure;
import 'order_decide.dart' show askTradeOrderCard;
import 'money_in_card.dart' show MatchAnswer, MayBeFor, nearestOptions;
import 'left_page.dart' show openLeft;
import 'orders_settings.dart' show OrdersSettingsPage;
import '../kit/mobile.dart' show tkPush;
import 'pages_page.dart' show openPage;
import 'thread.dart' show DayChip;
import 'words.dart';
import '../school/school_money.dart' show SchoolApproveSheet;

// --- words (web/src/lib/alerts.ts, lib/approvals.ts, lib/staff.ts) ---

/// alerts.ts ago: "Just now", "3 min ago", "2 h ago", "Yesterday", "9 Nov".
String ago(DateTime at, DateTime now) {
  final s = now.difference(at).inSeconds.clamp(0, 1 << 31);
  if (s < 60) return 'Just now';
  if (s < 3600) return '${s ~/ 60} min ago';
  if (s < 86400) return '${s ~/ 3600} h ago';
  if (s < 2 * 86400) return 'Yesterday';
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  final l = at.toLocal();
  return '${l.day} ${months[l.month - 1]}';
}

/// approvals.ts askedOf: which one is asked about, when no amount or payee
/// says it ("BK-7QX4KD · Haircut · Sat 24 Oct, 10:30").
String askedOf(List<(String, String)> rest) =>
    rest.where((r) => r.$1 != 'Action' && !const {'Yes', 'No', ''}.contains(r.$2)).take(3).map((r) => r.$2).join(' · ');

/// approvals.ts subjectWords: the amount, who it goes to and the account,
/// when the approval's subject names them.
({String? amount, String? to, String? account, List<(String, String)> rest}) subjectWords(Object? subject) {
  if (subject is! Map) return (amount: null, to: null, account: null, rest: const []);
  final s = subject.cast<String, Object?>();
  String? first(List<String> keys, bool Function(Object?) ok) {
    for (final k in keys) {
      if (s.containsKey(k) && ok(s[k])) return k;
    }
    return null;
  }

  final amountKey =
      first(['amount_kobo', 'total_kobo', 'total_naira', 'amount_naira', 'amount', 'total'], (v) => v is num) ?? s.keys.where((k) => k.endsWith('_kobo') && s[k] is num).firstOrNull;
  String? amount;
  if (amountKey != null) {
    final v = s[amountKey]! as num;
    amount = fieldValue(amountKey, v);
  }
  final toKey = first(['to', 'payee', 'recipient', 'beneficiary', 'account_name', 'supplier', 'customer', 'name'], (v) => v is String && v.trim().isNotEmpty);
  final bankKey = first(['bank', 'bank_name'], (v) => v is String && v.trim().isNotEmpty);
  final accKey = first(['account_number', 'account', 'nuban'], (v) => (v is String || v is num) && '$v'.replaceAll(RegExp(r'\D'), '').length >= 4);
  String? account;
  if (accKey != null) {
    final digits = '${s[accKey]}'.replaceAll(RegExp(r'\D'), '');
    account = '${bankKey != null ? '${s[bankKey]} ' : ''}••${digits.substring(digits.length - 4)}';
  }
  // Every other plain field, as label and value.
  final used = {?amountKey, ?toKey, ?accKey, if (accKey != null && bankKey != null) bankKey};
  // The riders' payout: who gets what, one a line, and who is not paid for
  // want of a bank account.
  if ((s['riders'], s['pay'], s['total_naira']) case (final num riders, final String pay, final num _)) {
    final notPaid = s['not_paid'];
    return (
      amount: amount,
      to: riders == 1 ? '1 rider' : '$riders riders',
      account: null,
      rest: [
        for (final line in pay.split('; ').where((l) => l.isNotEmpty))
          (
            line.split(': ').first,
            line.split(': ').skip(1).join(': ').replaceAllMapped(RegExp(r'NGN ([\d.]+)'), (m) => fieldValue('n_naira', num.parse(m[1]!))),
          ),
        if (notPaid is String && notPaid.trim().isNotEmpty) ('Not paid: no bank account yet', notPaid),
      ],
    );
  }
  // A payment's: its codes in words, and no bare yes or no.
  final pays = s['needs_ok'] is bool && s['why'] is String;
  final rest = <(String, String)>[
    for (final e in s.entries)
      if (!used.contains(e.key) && (e.value is String || e.value is num || e.value is bool))
        if (!pays || !const {'needs_ok', 'why', 'for', 'account_name'}.contains(e.key))
          (fieldLabel(e.key), fieldValue(e.key, e.value!))
        else if (_payFact(e.key, '${e.value}') case final f?)
          f,
  ];
  return (amount: amount, to: toKey == null ? null : s[toKey] as String, account: account, rest: rest);
}

/// A payment step's own fields in words (approvals.ts): what it is for, why
/// the owner's OK is asked, the bank's name for the account.
(String, String)? _payFact(String key, String v) {
  const why = {
    'limit': 'It is over the limit of the person who asked',
    'changed': 'The account changed since it was last paid',
    'first': 'Your business never paid this account before',
  };
  const what = {
    'bill': 'A bill',
    'wages': 'Wages',
    'delivery': 'A delivery',
    'refund': 'A refund',
    'stock': 'Stock bought',
    'airtime': 'Airtime',
    'data': 'Data',
    'electricity': 'Electricity',
    'tv': 'TV',
    'utilities': 'Electricity',
    'subscriptions': 'A TV subscription',
  };
  switch (key) {
    case 'why':
      final w = [for (final n in v.split(',')) ?why[n.trim()]].join('. ');
      return w.isEmpty ? null : ('Why it needs an OK', w);
    case 'for':
      return what[v] == null ? null : ('What for', what[v]!);
    case 'account_name':
      return v.isEmpty ? null : ('The bank says', v);
  }
  return null;
}

/// approvals.ts fieldLabel: "amount_kobo" is "Amount", "due_date" "Due date".
String fieldLabel(String key) {
  final words = key.replaceAll(RegExp(r'_(kobo|naira)$'), '').replaceAll(RegExp(r'[_-]+'), ' ').trim();
  return words.isEmpty ? key : words[0].toUpperCase() + words.substring(1);
}

/// approvals.ts fieldValue: kobo as naira, numbers grouped, yes and no.
String fieldValue(String key, Object v) {
  if (v is num && key.endsWith('_kobo')) return naira(v.toInt());
  if (v is num && key.endsWith('_naira')) return naira((v * 100).round());
  if (v is num) return _grouped(v);
  if (v is bool) return v ? 'Yes' : 'No';
  return '$v';
}

String _grouped(num v) => v.toString().replaceAllMapped(RegExp(r'\B(?=(\d{3})+(?!\d))'), (_) => ',');

/// staff.ts firstName: the greeting's name, the first name, else the email's start.
String firstName(String? name, String? email) {
  final n = (name ?? '').trim().split(RegExp(r'\s+')).first;
  return n.isNotEmpty ? n : (email ?? '').split('@').first;
}

// --- the briefing ---

/// Got it, as the chat holds it: which day's briefing is put away, or that
/// it could not be. Not the card's own to keep: the thread drops a card far
/// out of sight and builds it afresh when it is scrolled back to.
class BriefingAway {
  String? key;
  bool failed = false;
}

/// ChatStaff.tsx BriefingCard: on pine, from 8am: yesterday's sales and the
/// week's bars, what is owed, low and due today; Got it puts it away.
class BriefingCard extends StatefulWidget {
  const BriefingCard({super.key, required this.briefing, required this.auth, this.away, this.onAsk, this.onTile});
  final GetChatBriefingResponse briefing;
  final Auth auth;

  /// A tile pressed: owed, stock, deliveries, staff, tasks or bookings
  /// (ChatStaff.tsx's tiles lead to their screens).
  final ValueChanged<String>? onTile;

  /// "How did we do yesterday", asked from the sales.
  final ValueChanged<String>? onAsk;

  /// Put away for the day, kept by the chat.
  final BriefingAway? away;

  @override
  State<BriefingCard> createState() => _BriefingCardState();
}

class _BriefingCardState extends State<BriefingCard> {
  /// A school's headline: the fees that came in yesterday (from its close;
  /// this week's before one was taken), and how much of the term's is in.
  Widget _schoolHead(GetChatBriefingResponseSchool s, Color on, Color Function(double) mix, Color accent) {
    final y = s.yesterday;
    final cut = s.term.lastIndexOf(' ');
    final term = cut > 0 ? s.term.substring(0, cut) : s.term;
    final close = y == null ? '' : (y.reconciles ? ' · the close reconciles' : ' · the close does not reconcile');
    final label = y == null ? 'Fees in this week' : 'Fees collected yesterday';
    final figure = naira(y?.collectedKobo ?? s.thisWeekKobo);
    return Semantics(
      label: '$label $figure. ${s.collectedPercent}% of $term’s fees in$close',
      excludeSemantics: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(label, style: tkText(size: 13.5, color: mix(0.8))),
          const SizedBox(height: 2),
          Text(figure, style: tkText(size: 32, weight: 800, letterSpacing: -0.64, color: on)),
          const SizedBox(height: 2),
          Text('${s.collectedPercent}% of $term’s fees in$close', style: tkText(size: 13.5, weight: 600, color: accent)),
        ],
      ),
    );
  }

  final _own = BriefingAway();
  BriefingAway get _away => widget.away ?? _own;

  Future<void> _gotIt() async {
    final away = _away;
    final key = widget.briefing.key;
    setState(() {
      away.key = key;
      away.failed = false;
    });
    try {
      await widget.auth.transport.send('POST', '/v1/chat-alerts/later', body: {'key': key, 'hours': 24});
    } on Object {
      // Not put away: the card comes back, saying so (asked back meanwhile,
      // it is there already).
      if (away.key != key) return;
      away.key = null;
      away.failed = true;
      if (mounted) setState(() {});
    }
  }

  @override
  Widget build(BuildContext context) {
    final b = widget.briefing;
    if (!b.ready || b.putOff || _away.key == b.key) return const SizedBox.shrink();
    final t = TkTheme.tokens(context);
    final on = t.tkOnPine;
    Color mix(double p) => cssMix(on, const Color(0x00000000), p);
    final day = DateTime.parse('${b.day}T12:00:00');
    const weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
    final hello = switch (b.part) {
      'afternoon' => 'Good afternoon',
      'evening' => 'Good evening',
      _ => 'Good morning',
    };
    final me = widget.auth.me;
    final sales = b.sales;
    final change = sales == null ? null : changeWords(sales.changePct as num?, 'last ${sales.weekday ?? ''}');
    final week = sales?.week ?? const <DaySales>[];
    final heights = barHeights([for (final d in week) d.kobo]);
    Widget tile(String label, String value, [String? key]) {
      final go = key == null || widget.onTile == null ? null : () => widget.onTile!(key);
      final box = Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        decoration: BoxDecoration(color: mix(0.09), borderRadius: BorderRadius.circular(14)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(label, style: tkText(size: 12, color: mix(0.72))),
            const SizedBox(height: 2),
            Text(value, style: tkText(size: 15, weight: 700, color: on)),
          ],
        ),
      );
      if (go == null) return box;
      return TapArea(
        child: Semantics(
          button: true,
          label: '$label, $value',
          onTap: go,
          excludeSemantics: true,
          child: GestureDetector(behavior: HitTestBehavior.opaque, onTap: go, child: box),
        ),
      );
    }
    // A school's (as drawn): what is still owed, who is cleared, what waits
    // for this person as the second person, what is not matched.
    final school = b.school;
    final tiles = <Widget>[
      if (school != null) ...[
        tile('Still owed', naira(school.debtorsKobo), 'school:debtors'),
        tile('Cleared', '${_grouped(school.cleared)} of ${_grouped(school.students)}', 'school:clearance'),
        if (school.waiting != null) tile('Waiting for you', '${school.waiting}', 'school:waiting'),
        if (school.yesterday case final y?) tile('Not matched', '${y.unmatched}', 'school:match'),
      ],
      // Money that came in yesterday, and the payments to match
      // (ChatStaff.tsx; chat_money_in_card.go moneyInBriefing).
      if (b.moneyInYesterdayKobo != null && school == null) tile('Money in yesterday', naira(b.moneyInYesterdayKobo!), 'money_in'),
      if (b.toMatch != null && school == null) tile('To match', '${b.toMatch}', 'to_match'),
      if (b.owedKobo != null && school == null) tile('Owed to you', naira(b.owedKobo!), 'owed'),
      if (b.low != null) tile('Low stock', b.low == 1 ? '1 item' : '${b.low} items', 'stock'),
      if (b.deliveries != null) tile('Deliveries', '${b.deliveries} today', 'deliveries'),
      if (b.staff case final n?) tile('Staff', staffTile(n.in_.length, n.late.length), 'staff'),
      if (b.tasks case final n?) tile('Tasks', tasksTile(n.today, n.late), 'tasks'),
      if (b.bookings != null && b.bookings! > 0) tile('Bookings', '${b.bookings} today', 'bookings'),
    ];
    final parts = <Widget>[
      Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // As drawn: the greeting, then the day and time on its line.
          Expanded(
            child: Text.rich(
              TextSpan(
                children: [
                  TextSpan(
                    text: '$hello, ${firstName(me?.user?.name, me?.user?.email)}',
                    style: tkText(size: 13, weight: 600, color: t.brandDark),
                  ),
                  const TextSpan(text: '   '),
                  TextSpan(text: '${weekdays[day.weekday - 1]}${b.now.isNotEmpty ? ' · ${b.now}' : ''}', style: tkText(size: 12.5, color: mix(0.72))),
                ],
              ),
            ),
          ),
          const SizedBox(width: 12),
          // Live: today's numbers; chat.css `.tk-brief-live { animation:
          // tkd-pulse-lime 2s 1.2s infinite }`.
          Container(
            margin: const EdgeInsets.only(top: 6, right: 4),
            child: TkPulse(
              color: const Color(0x8CC8F169),
              spread: 8,
              period: const Duration(seconds: 2),
              delay: const Duration(milliseconds: 1200),
              child: Container(
                width: 10,
                height: 10,
                decoration: BoxDecoration(color: t.brandDark, shape: BoxShape.circle),
              ),
            ),
          ),
        ],
      ),
      if (school != null && sales == null) _schoolHead(school, on, mix, t.brandDark),
      if (sales != null)
        Semantics(
          button: true,
          label: 'Sales yesterday ${naira(sales.yesterdayKobo ?? 0)}: ask how we did yesterday',
          onTap: () => widget.onAsk?.call('how did we do yesterday'),
          excludeSemantics: true,
          child: TkPress(
            onTap: () => widget.onAsk?.call('how did we do yesterday'),
            // As drawn: the figure, then the week's bars across the card.
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text('Sales yesterday', style: tkText(size: 13.5, color: mix(0.8))),
                const SizedBox(height: 2),
                Text(naira(sales.yesterdayKobo ?? 0), style: tkText(size: 32, weight: 800, letterSpacing: -0.64, color: on)),
                if (change != null) ...[const SizedBox(height: 2), Text(change, style: tkText(size: 13.5, weight: 600, color: t.brandDark))],
                if (week.isNotEmpty) ...[
                  const SizedBox(height: 14),
                  SizedBox(
                    height: 30,
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        for (var i = 0; i < week.length; i++) ...[
                          if (i > 0) const SizedBox(width: 6),
                          // `.tk-brief-bars > span`: each grows 50 ms after the last.
                          Expanded(
                            child: TkGrow.bar(
                              index: i,
                              child: Container(
                                height: 8 + (heights[i] * 100).round() / 100 * 22,
                                decoration: BoxDecoration(
                                  color: i == week.length - 1 ? t.brandDark : cssMix(t.brandDark, const Color(0x00000000), 0.45),
                                  borderRadius: BorderRadius.circular(4),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      if (tiles.isNotEmpty) _AutoFitGrid(min: 96, gap: 8, children: tiles),
      // As drawn: a lime pill at the left, 12 px below the tiles.
      Align(
        alignment: Alignment.centerLeft,
        child: Padding(
          padding: const EdgeInsets.only(top: 12),
          child: TapArea(child: Semantics(
            button: true,
            label: 'Got it: put the briefing away for today',
            onTap: _gotIt,
            excludeSemantics: true,
            child: TkPress(
              onTap: _gotIt,
              child: Container(
                constraints: const BoxConstraints(minHeight: 36),
                padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
                decoration: BoxDecoration(color: const Color(0xFFC8F169), borderRadius: BorderRadius.circular(999)),
                child: Text('Got it', style: tkText(size: 13.5, weight: 700, lineHeight: 1.2, color: const Color(0xFF0D3B2E))),
              ),
            ),
          )),
        ),
      ),
      if (_away.failed)
        Semantics(
          liveRegion: true,
          child: Text('That didn’t go through. Try Got it again.', style: tkText(size: 13, weight: 600, color: on)),
        ),
    ];
    // chat.css `.tk-brief { animation: tkd-card-rise 0.5s 0.05s }`.
    return TkIn.cardRise(
      child: Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: 'Today’s briefing',
        child: Container(
          constraints: const BoxConstraints(maxWidth: 480),
          padding: const EdgeInsets.all(18),
          decoration: BoxDecoration(
            color: t.brand,
            borderRadius: BorderRadius.circular(22),
            boxShadow: [BoxShadow(color: cssMix(t.brand, const Color(0x00000000), 0.6), offset: const Offset(0, 20), blurRadius: 40, spreadRadius: -18)],
          ),
          child: Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: _gaps(parts, 14)),
        ),
      ),
      ),
    );
  }
}

List<Widget> _gaps(List<Widget> list, double gap) => [
  for (var i = 0; i < list.length; i++) ...[if (i > 0) SizedBox(height: gap), list[i]],
];

/// `grid-template-columns: repeat(auto-fit, minmax(min, 1fr))`: as many
/// equal columns as fit at [min] wide each, filled in rows.
class _AutoFitGrid extends StatelessWidget {
  const _AutoFitGrid({required this.min, required this.gap, required this.children});
  final double min;
  final double gap;
  final List<Widget> children;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, box) {
        var cols = ((box.maxWidth + gap) / (min + gap)).floor().clamp(1, 1 << 10);
        // auto-fit: empty tracks collapse, so the cards share the row.
        if (cols > children.length) cols = children.length;
        final w = (box.maxWidth - gap * (cols - 1)) / cols;
        final rows = <Widget>[];
        for (var i = 0; i < children.length; i += cols) {
          final row = children.sublist(i, (i + cols).clamp(0, children.length));
          rows.add(
            IntrinsicHeight(
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (var j = 0; j < row.length; j++) ...[if (j > 0) SizedBox(width: gap), SizedBox(width: w, child: row[j])],
                ],
              ),
            ),
          );
        }
        return Column(crossAxisAlignment: CrossAxisAlignment.start, children: _gaps(rows, gap));
      },
    );
  }
}

// --- the cards ---

/// What a card's step does when it opens something not yet in the app (a
/// tool's sheet, the approval's sheet): told to the screen.
typedef AlertOpen = void Function(String what, ChatAlert a);

/// A card's choice said to the Taskiem chat: the reply, and its words.
typedef AlertReply = void Function(String reply, String words);

/// The words of a payment card's second action (ChatAlerts.tsx
/// NOT_FOR_INVOICE), said in the chat beside its reply.
const notForInvoiceWords = 'Not for an invoice';

/// alerts.ts notForInvoiceReply: a payment card's Not for an invoice, only
/// on a card that carries its reply and for someone who may match money
/// (money-in-not-for-an-invoice, as built: phase 3).
String? notForInvoiceReply(ChatAlert a, bool Function(String) can) =>
    a.kind == 'unmatched' && (a.notForInvoice ?? '').isNotEmpty && can('invoice.manage') ? a.notForInvoice : null;

/// ChatAlerts.tsx AlertCards: the cards in their order, each going once
/// dealt with.
class AlertCards extends StatefulWidget {
  const AlertCards({super.key, required this.alerts, required this.auth, required this.now, this.onChanged, this.onOpen, this.onReply, this.chats, this.onSaid});

  /// A payment matched from its card: the chat's matched message, and the
  /// money-in cards as they now are (money_in_card.dart).
  final ValueChanged<List<TaskiemMessage>>? onSaid;
  final List<ChatAlert> alerts;
  final Auth auth;
  final DateTime now;

  /// For two or more low-stock cards, shown as one (stock_card.dart): its
  /// Reorder opens the supplier's order sheet.
  final ChatsData? chats;

  /// Something was dealt with: the list, and the conversation, again.
  final VoidCallback? onChanged;
  final AlertOpen? onOpen;

  /// A card's choice sent to the Taskiem chat as a reply button's is (its
  /// reply, its words): the answer comes in the conversation.
  final AlertReply? onReply;

  @override
  State<AlertCards> createState() => _AlertCardsState();
}

class _AlertCardsState extends State<AlertCards> {
  final _gone = <String>{};

  bool _busy = false;

  /// What is open to match, read once for an unmatched payment's "May be
  /// for" (ChatAlerts.tsx AlertCards).
  List<Map<String, dynamic>>? _options;
  bool _asked = false;

  void _readOptions() {
    if (_asked || !widget.auth.can('invoice.manage') || !widget.alerts.any((a) => a.kind == 'unmatched')) return;
    _asked = true;
    widget.auth.transport.send('GET', '/v1/chat-alerts/match-options').then(
      (r) {
        final list = r is Map && r['options'] is List ? [for (final x in r['options'] as List) if (x is Map) x.cast<String, dynamic>()] : <Map<String, dynamic>>[];
        if (mounted) setState(() => _options = list);
      },
      // Without them, the card's Match it opens the picker as before.
      onError: (Object _) {},
    );
  }

  @override
  void initState() {
    super.initState();
    _readOptions();
  }

  @override
  void didUpdateWidget(AlertCards old) {
    super.didUpdateWidget(old);
    _readOptions();
  }

  void _done(ChatAlert a) => _doneAll([a]);

  void _doneAll(List<ChatAlert> as) {
    _gone.addAll(as.map((a) => a.key));
    if (mounted) setState(() {});
    widget.onChanged?.call();
  }

  /// Later on the grouped card: each of its items put off.
  Future<void> _laterAll(List<ChatAlert> as) async {
    setState(() => _busy = true);
    try {
      final put = <ChatAlert>[];
      try {
        for (final a in as) {
          await widget.auth.transport.send('POST', '/v1/chat-alerts/later', body: {'key': a.key});
          put.add(a);
        }
      } finally {
        // Those put off go, even when a later one failed.
        if (mounted && put.isNotEmpty) _doneAll(put);
      }
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.message, error: true);
    } on Offline {
      if (mounted) showTkToast(context, 'You’re offline. Try again when you’re back online.', error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final shown = widget.alerts.where((a) => !_gone.contains(a.key)).toList();
    if (shown.isEmpty) return const SizedBox.shrink();
    // Two or more low-stock cards are one, where the first of them is.
    final low = shown.where((a) => a.kind == 'low_stock').toList();
    final grouped = low.length >= 2 ? low : const <ChatAlert>[];
    return Align(
      alignment: Alignment.centerLeft,
      child: Semantics(
        container: true,
        label: 'Needs you',
        child: Container(
          // `.tk-alerts { margin: 4px 0 8px; gap: 12px; max-width: 480px }`
          constraints: const BoxConstraints(maxWidth: 480),
          margin: const EdgeInsets.only(top: 4, bottom: 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: _gaps([
              // As drawn: Needs you over the cards, as a day is.
              const Center(child: ExcludeSemantics(child: DayChip('Needs you', margin: false))),
              // chat.css `.tk-alerts > li`: each rises 300 ms after the last.
              for (final (i, a) in shown.indexed)
                if (!grouped.contains(a) || a == grouped.first)
                TkIn.cardRise(
                  key: ValueKey(grouped.contains(a) ? 'low_stock' : a.key),
                  index: i + 1,
                  child: grouped.contains(a)
                    ? LowStockCard(
                        items: grouped,
                        auth: widget.auth,
                        chats: widget.chats,
                        busy: _busy,
                        onLater: () => _laterAll(grouped),
                        onPlaced: (g) => _doneAll(g.items),
                        onStock: (x) => widget.onOpen?.call('stock', x),
                      )
                    : a.kind == 'school_approval' && a.school != null
                    ? _ApprovalCard(
                        a: a,
                        now: widget.now,
                        onDecide: (d) async {
                          final decided = await showTkOpenSheet<bool>(
                            context,
                            (_) => SchoolApproveSheet(auth: widget.auth, request: schoolRequestMap(a.school!), declining: d == 'rejected'),
                          );
                          if (decided == true) _done(a);
                        },
                      )
                    : a.kind == 'approval'
                    ? _ApprovalCard(
                        a: a,
                        now: widget.now,
                        onDecide: (d) async {
                          final decided = await showTkOpenSheet<bool>(context, (_) => ApproveSheet(a: a, decision: d, auth: widget.auth));
                          if (decided == true) _done(a);
                        },
                      )
                    : a.kind == 'pickup_address'
                    ? _PickupAddressCard(a: a, auth: widget.auth, onDone: () => _done(a))
                    : _AlertCard(
                        a: a,
                        auth: widget.auth,
                        onDone: () => _done(a),
                        onOpen: widget.onOpen,
                        onReply: widget.onReply,
                        maybe: a.kind == 'unmatched' ? nearestOptions(_options ?? const [], a.amountKobo, 2) : const [],
                        onMatched: (out) {
                          if (out.held) showTkToast(context, 'Sent for a second person to approve');
                          widget.onSaid?.call(out.said);
                          _done(a);
                        },
                      ),
                ),
            ], 12),
          ),
        ),
      ),
    );
  }
}

/// staff.ts asksBriefing: typed words that ask for the briefing rather
/// than tell Taskiem.
bool asksBriefing(String words) =>
    RegExp(r"^(show (me )?)?(the |my |today'?s )?(morning )?briefing[.!?]?$", caseSensitive: false).hasMatch(words.trim());

/// team.ts staffTile: who is in, and who is late.
String staffTile(int inNow, int late) => ['$inNow in', if (late > 0) '$late late'].join(' · ');

/// tasks.ts tasksTile: tasks due today, and late.
String tasksTile(int today, int late) {
  final w = [if (today > 0) '$today due today', if (late > 0) '$late late'].join(' · ');
  return w.isEmpty ? 'None due' : w;
}

/// Where do customers collect? (docs/spec/busy-day.md, phase 7): asked
/// once of a business that offers pickup with no address its customers can
/// read; closed, it does not come back.
class _PickupAddressCard extends StatefulWidget {
  const _PickupAddressCard({required this.a, required this.auth, required this.onDone});
  final ChatAlert a;
  final Auth auth;
  final VoidCallback onDone;

  @override
  State<_PickupAddressCard> createState() => _PickupAddressCardState();
}

class _PickupAddressCardState extends State<_PickupAddressCard> {
  bool _busy = false;

  Future<void> _close() async {
    setState(() => _busy = true);
    try {
      await widget.auth.transport.send('POST', '/v1/chat-alerts/later', body: {'key': widget.a.key});
      widget.onDone();
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _add() async {
    final said = await askPickupAddress(context, widget.auth);
    if (said == null || !mounted) return;
    showTkToast(context, said);
    widget.onDone();
  }

  @override
  Widget build(BuildContext context) {
    final a = widget.a;
    return TkSlipFrame(
      width: 304,
      label: a.title,
      child: TkSlip(
        under: TkSlipAnswers([slipAnswer('Add the address', _busy ? null : () => unawaited(_add()))], named: a.title, start: true),
        child: TkSlipHead(
          label: 'Pickup',
          figure: a.title,
          title: true,
          line: a.line,
          end: TkSlipClose(semantics: 'Close: ${a.title}', onTap: _busy ? null : () => unawaited(_close())),
        ),
      ),
    );
  }
}

/// ChatAlerts.tsx AlertCard: what it is, and its next step with Later.
class _AlertCard extends StatefulWidget {
  const _AlertCard({required this.a, required this.auth, required this.onDone, this.onOpen, this.onReply, this.maybe = const [], this.onMatched});
  final ChatAlert a;

  /// An unmatched payment's likely invoices, inline under "May be for".
  final List<Map<String, dynamic>> maybe;
  final ValueChanged<MatchAnswer>? onMatched;
  final Auth auth;
  final VoidCallback onDone;
  final AlertOpen? onOpen;
  final AlertReply? onReply;

  @override
  State<_AlertCard> createState() => _AlertCardState();
}

/// Are you sure, before a reminder for an invoice goes to its customer.
Future<bool> askRemind(BuildContext context, String reference) =>
    askSure(context, title: 'Send a reminder for $reference?', body: 'The customer gets what they owe and a way to pay.', ok: 'Send reminder', icon: 'b-send');

class _AlertCardState extends State<_AlertCard> {
  bool _busy = false;

  /// One card, one reminder: tried again it goes once.
  final _remindKey = 'alert-remind-${uuid4()}';
  String? _error;

  Future<void> _run(Future<void> Function() f) async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await f();
      widget.onDone();
    } on ApiError catch (e) {
      _error = e.message;
    } on Offline {
      _error = 'You’re offline. Try again when you’re back online.';
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  /// Orders settings, and the alerts read again after: what was chosen there
  /// may be all it asked for.
  Future<void> _openOrdersSettings() async {
    await tkPush<void>(context, OrdersSettingsPage(auth: widget.auth, backLabel: 'Back'));
    if (mounted) widget.onDone();
  }

  Future<void> _post(String path, [Object? body]) => widget.auth.transport.send('POST', path, body: body ?? const {});

  /// Agree to an offer staff left to the owner: it accepts the order, so it
  /// asks first, as anywhere.
  Future<void> _agree() async {
    final a = widget.a;
    setState(() => _busy = true);
    final yes = await askTradeOrderCard(
      context,
      widget.auth,
      id: a.id ?? '',
      // "Tunde would agree ₦740,000 with Rivers Foods".
      who: RegExp(r' with (.+)$').firstMatch(a.title)?[1] ?? a.reference ?? '',
      reference: a.reference ?? '',
      kobo: a.amountKobo,
      agreed: true,
      mark: 'Under your lowest price',
      onRead: () {
        if (mounted) setState(() => _busy = false);
      },
    );
    if (yes && mounted) await _run(() => _post('/v1/trade-orders/${Uri.encodeComponent(a.id ?? '')}/accept'));
  }

  Future<void> _remind(Future<void> Function() send) async {
    if (await askRemind(context, widget.a.reference ?? '') && mounted) await _run(send);
  }

  /// The card's next step, by its kind and what the person may do.
  ({String words, String? short, VoidCallback go})? _step() {
    final a = widget.a;
    final can = widget.auth.can;
    final id = Uri.encodeComponent(a.id ?? '');
    final open = widget.onOpen;
    switch (a.kind) {
      case 'low_stock':
        final r = a.reorder;
        // As drawn: "Reorder 10" on the button; who from, in its line and
        // said to a screen reader.
        if (r != null) return (words: 'Reorder ${r.quantity} from ${r.supplier}', short: 'Reorder ${r.quantity}', go: () => open?.call('reorder', a));
        return (words: can('table.edit') ? 'Record stock in' : 'Open stock', short: null, go: () => open?.call('stock', a));
      case 'overdue':
        if (!can('invoice.manage')) return null;
        // Asked first: it reaches the customer. Sent: the card is put off for
        // a day, not shown again at once.
        return (
          words: 'Send reminder',
          short: null,
          go: () => _remind(() async {
            await widget.auth.transport.send('POST', '/v1/invoices/$id/send', body: const {}, headers: {'Idempotency-Key': _remindKey});
            try {
              await _post('/v1/chat-alerts/later', {'key': a.key, 'hours': 24});
            } on Object {
              // The reminder went: nothing to press again here.
            }
          }),
        );
      case 'new_order':
        return (words: 'Review order', short: null, go: () => open?.call('orders', a));
      case 'deal':
        if (!can('storefront.manage')) return null;
        return (words: 'Agree${a.amountKobo != null ? ' ${naira(a.amountKobo!)}' : ''}', short: null, go: () => unawaited(_agree()));
      case 'rider':
        return (words: 'Assign rider', short: null, go: () => open?.call('rider', a));
      case 'confirm':
        if (!can('storefront.manage')) return null;
        return (words: 'Confirm, pay the fee', short: null, go: () => _run(() => _post('/v1/storefront/orders/${Uri.encodeComponent(a.reference ?? '')}/confirm')));
      case 'order_draft':
        return (words: 'Open the order', short: null, go: () => open?.call('customer', a));
      case 'customer_waiting':
        // ChatAlerts.tsx: a customer in the app waiting for an answer.
        return (words: 'Answer them', short: null, go: () => open?.call('customer', a));
      case 'unmatched':
        // With likely invoices inline, the picker is for another.
        return can('invoice.manage') ? (words: widget.maybe.isNotEmpty ? 'Another invoice' : 'Match it', short: null, go: () => open?.call('match', a)) : null;
      case 'left':
        // People who left an order form today (forms that sell §6.6).
        return (words: 'See who left', short: null, go: () => unawaited(openLeft(context, widget.auth, a.id ?? '', backLabel: 'Back')));
      case 'one_switch':
        // The switch a business had of its own stops on a day (business-links
        // §16.11): the one that does it for everyone, and their limits.
        return can('storefront.manage') ? (words: 'Open Orders settings', short: null, go: () => unawaited(_openOrdersSettings())) : null;
      case 'page':
        // A page's figure above zero (pages §9): the page itself.
        return (words: 'Open the page', short: null, go: () => unawaited(openPage(context, widget.auth, a.reference ?? '', backLabel: 'Back')));
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final a = widget.a;
    final step = _step();
    // ChatAlerts.tsx: "Give this to…" a low stock item, for those who give tasks.
    final can = widget.auth.can;
    final give = a.kind == 'low_stock' && (a.id ?? '').isNotEmpty && can('member.manage|invoice.manage')
        ? () => giveThis(context, widget.auth, (kind: 'stock', id: a.id!, name: a.title.replaceFirst(RegExp(r' is running low$'), '')))
        : null;
    final later = _busy ? null : () => _run(() => _post('/v1/chat-alerts/later', {'key': a.key}));
    // A payment that pays no invoice: what it was, asked in the
    // conversation (the reasons come back as its buttons). The card stays
    // until a reason is recorded.
    final nfi = notForInvoiceReply(a, can);
    final reply = widget.onReply;
    final notForInvoice = nfi != null && reply != null ? () => reply(nfi, notForInvoiceWords) : null;
    if (a.kind == 'overdue') {
      return _slip(a, child: _overdue(a, step == null ? null : slipAnswer(step.words, _busy ? null : step.go), later));
    }
    if (a.kind == 'unmatched') {
      return _slip(a, child: _unmatched(a, later, [
        if (notForInvoice != null) slipAnswer(notForInvoiceWords, _busy ? null : notForInvoice, quiet: true),
        if (step != null) slipAnswer(step.words, _busy ? null : step.go),
      ]));
    }
    final go = step == null ? null : slipAnswer(step.short ?? step.words, _busy ? null : step.go, said: step.words);
    if (a.kind == 'low_stock') return _slip(a, child: _low(a, later, give, go));
    final answers = TkSlipAnswers([slipAnswer('Later', later, quiet: true), ?go], named: a.title, start: true);
    return _slip(a, width: a.proof != null ? 318 : 304, child: (a.kind == 'new_order' ? _newOrder(a, answers) : a.kind == 'deal' ? _deal(a, answers) : null) ?? _plain(a, answers));
  }

  /// A word on a delivery, a customer's order, people who left: what it is
  /// and its answers; a delivered one with its proof.
  Widget _plain(ChatAlert a, Widget answers) {
    final proof = a.proof;
    return TkSlip(
      top: 12,
      answers: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // What to do is its answer: the slip says what happened.
          TkSlipHead(figure: a.kind == 'confirm' ? a.title.replaceFirst(RegExp('^Confirm '), '') : a.title, title: true, line: proof == null ? a.line : lineBesideProof(a.line, proof)),
          if (proof != null) ...[
            const SizedBox(height: 11),
            DeliveryProof(proof: proof, reference: a.reference ?? ''),
            const SizedBox(height: 3),
            const TkSlipRule(),
          ],
          answers,
        ],
      ),
    );
  }

  /// A linked business's order: how much, whose and which. Null for a
  /// delivery offered or a price offered, said in words.
  Widget? _newOrder(ChatAlert a, Widget answers) {
    final who = RegExp(r'^New order (\S+) from (.+)$').firstMatch(a.title);
    if (who == null || a.amountKobo == null) return null;
    final sum = naira(a.amountKobo!);
    return TkSlip(
      under: answers,
      child: TkSlipHead(label: 'New order', figure: sum, size: 20, line: ['${who[2]} · ${who[1]}', if (a.line != sum && a.line.isNotEmpty) a.line].join('\n')),
    );
  }

  /// A price staff would agree to, left to the owner: it, the price before
  /// it crossed out, and that it is under the lowest.
  Widget? _deal(ChatAlert a, Widget answers) {
    final m = RegExp(r'^(.+?) would agree (₦[\d,.]+) with (.+)$').firstMatch(a.title);
    if (m == null) return null;
    final parts = a.line.split(' · ').where((p) => p.isNotEmpty).toList();
    final was = parts.where((p) => p.startsWith('was ₦')).firstOrNull;
    final under = parts.where((p) => p == 'under your lowest price').firstOrNull;
    return TkSlip(
      under: answers,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSlipHead(
            label: '${m[1]} would agree',
            figure: m[2]!,
            was: was?.substring(4) ?? '',
            size: 20,
            line: ['With ${m[3]}', for (final p in parts) if (p != was && p != under) p].join(' · '),
          ),
          if (under != null) Padding(padding: const EdgeInsets.only(top: 2), child: TkSlipSmall('Under your lowest price', size: 14, ink: TkPaperLook.of(context).warn)),
        ],
      ),
    );
  }

  /// One item running low: how many are left, who may see to it, and its
  /// Reorder.
  Widget _low(ChatAlert a, VoidCallback? later, VoidCallback? give, TkSlipAnswer? go) {
    final t = TkTheme.tokens(context);
    final cut = a.line.indexOf(' · ');
    final left = cut < 0 ? a.line : a.line.substring(0, cut);
    return TkSlip(
      top: 12,
      answers: true,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: Text(a.title, style: tkText(size: 16.5, weight: 640, lineHeight: 1.3, color: t.text))),
              const SizedBox(width: 10),
              TkSlipClose(semantics: 'Later: ${a.title}', onTap: later),
            ],
          ),
          if (a.line.isNotEmpty)
            Text.rich(
              TextSpan(
                text: left,
                style: tkText(size: 13.5, weight: 600, lineHeight: 1.4, color: TkPaperLook.of(context).warn),
                children: [if (cut >= 0) TextSpan(text: a.line.substring(cut), style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted))],
              ),
            ),
          if (give != null || go != null) ...[
            const TkSlipRule(),
            TkSlipAnswers([
              if (give != null) slipAnswer('Give this to…', _busy ? null : give, quiet: true, icon: 'b-person'),
              ?go,
            ], named: a.title),
          ] else
            const SizedBox(height: 10),
        ],
      ),
    );
  }

  /// A paper card (kit/slip.dart), and what went wrong under it.
  Widget _slip(ChatAlert a, {required Widget child, double width = 304}) => TkSlipFrame(
    width: width,
    label: a.title,
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        child,
        if (_error != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_error!)),
      ],
    ),
  );

  /// An overdue invoice, as the invoice itself with its stamp: whose, how
  /// much and since when, as the server says them ("L••• · ₦68,500 to pay ·
  /// due 2 Nov").
  Widget _overdue(ChatAlert a, TkSlipAnswer? remind, VoidCallback? later) {
    final parts = a.line.split(' · ');
    final due = parts.where((p) => p.startsWith('due ')).firstOrNull ?? '';
    final pays = a.amountKobo == null ? null : '${naira(a.amountKobo!)} to pay';
    // Whatever else the line says is said, so nothing is lost.
    final who = parts.where((p) => p != due && p != pays).join(' · ');
    final number = a.reference ?? '';
    return TkSlip(
      under: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkSlipHead(label: pays == null || who.isEmpty ? '' : '$who has to pay', figure: pays == null ? who : naira(a.amountKobo!), title: pays == null),
          TkSlipAnswers([slipAnswer('Not now', later, said: 'Later', quiet: true), ?remind], named: a.title),
        ],
      ),
      child: TkSlipHead(
        label: 'Invoice',
        figure: number.isEmpty ? a.title : number,
        title: number.isEmpty,
        line: due.isEmpty ? '' : 'D${due.substring(1)}',
        end: const TkStamp('Overdue', tone: TkStampTone.warn),
      ),
    );
  }

  /// A payment not matched yet: its slip, and the empty place its invoice
  /// goes, with the likely ones to tap.
  Widget _unmatched(ChatAlert a, VoidCallback? later, List<TkSlipAnswer> answers) {
    final maybe = widget.maybe.isNotEmpty && widget.onMatched != null;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        TkSlip(
          holes: maybe || answers.isNotEmpty,
          child: TkSlipHead(
            label: a.amountKobo == null ? '' : 'Not matched yet',
            figure: a.amountKobo == null ? a.title : naira(a.amountKobo!),
            title: a.amountKobo == null,
            line: a.line,
            end: TkSlipClose(semantics: 'Later: ${a.title}', onTap: later),
          ),
        ),
        if (maybe || answers.isNotEmpty) ...[
          const SizedBox(height: 9),
          TkSlipGrow(
            child: TkSlipPlace(
              answers: answers.isNotEmpty,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (maybe) MayBeFor(auth: widget.auth, entry: a.id ?? '', title: a.title, amountKobo: a.amountKobo, options: widget.maybe, onMatched: widget.onMatched!) else const TkSlipSmall('Which invoice is it for?'),
                  if (answers.isNotEmpty) TkSlipAnswers(answers, named: a.title),
                ],
              ),
            ),
          ),
        ],
      ],
    );
  }
}

/// alerts.ts proofWords: which was read by the phone and which was sent,
/// in words, and that the customer signed.
({String? where, String? photo, String? signed}) proofWords(ChatAlertProof p) => (
  where: switch (p.mark) {
    'confirmed_at_door' => 'Location read by the rider’s phone, at the door',
    'far_from_address' => 'Location read by the rider’s phone, far from the address',
    'read_by_phone' => 'Location read by the rider’s phone',
    'said_by_rider' => 'Location sent by the rider (a pin they placed)',
    _ => null,
  },
  photo: switch (p.photoSource) {
    'camera' => 'Photo taken in the app',
    'sent' => 'Photo sent by the rider',
    _ => null,
  },
  signed: p.signed == true ? 'Signed by the customer' : null,
);

/// A delivered order's line without what its proof says under it: the place,
/// the photo and the signature are said once.
String lineBesideProof(String line, ChatAlertProof p) {
  final w = proofWords(p);
  return [
    for (final s in line.split(' · '))
      if (!(s.startsWith('location') && p.where != null && w.where != null) && !(s.startsWith('photo') && w.photo != null) && !(s.startsWith('signed') && w.signed != null)) s,
  ].join(' · ');
}

/// alerts.ts pinLink: the masked pin on a map, never the coordinates in
/// words.
Uri pinLink(ChatAlertProofWhere w) => Uri.parse('https://www.google.com/maps?q=${w.lat.toStringAsFixed(3)},${w.lng.toStringAsFixed(3)}');

/// How a proof's photo is drawn: from its short-lived link (a test gives
/// its own).
ImageProvider Function(String url) proofImage = NetworkImage.new;

/// ChatAlerts.tsx ProofOf (build-plan-gaps H3, g-dev-confirm): a
/// delivery's proof on its Confirm card. The photo; the pin at its masked
/// point (about 100 m), opening a map; that the customer signed, opening
/// what they drew; and which was read by the phone and which was sent.
class DeliveryProof extends StatelessWidget {
  const DeliveryProof({super.key, required this.proof, required this.reference});
  final ChatAlertProof proof;
  final String reference;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final w = proofWords(proof);
    final where = proof.where;
    Widget line(String icon, String words, {String? said, VoidCallback? open}) {
      final row = Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(padding: const EdgeInsets.only(top: 1), child: TkIcon(icon, size: 17, stroke: 1.9, color: open != null ? t.text : look.icon)),
          const SizedBox(width: 8),
          // What opens is dark, with its ›.
          Expanded(
            child: Text.rich(
              TextSpan(text: words, children: [if (open != null) const TextSpan(text: '\u00A0›', semanticsLabel: '')]),
              style: tkText(size: 13, weight: open != null ? 600 : 400, lineHeight: 1.35, color: open != null ? t.text : t.muted),
            ),
          ),
        ],
      );
      if (open == null) return row;
      return TapArea(
        child: Semantics(
          link: true,
          label: said ?? words,
          onTap: open,
          excludeSemantics: true,
          child: TkPress(onTap: open, child: Padding(padding: const EdgeInsets.symmetric(vertical: 2), child: row)),
        ),
      );
    }

    final lines = <Widget>[
      if (where != null)
        line(
          'b-pin',
          '${w.where ?? 'Location'}${where.coarse == true ? ' (rough)' : ''}',
          said: 'Open the place on a map: ${w.where ?? 'Location'}',
          open: () => unawaited(openInBrowser(pinLink(where))),
        ),
      if (w.photo != null) line('b-camera', w.photo!),
      if (w.signed != null)
        line(
          'b-note',
          w.signed!,
          said: proof.signatureUrl != null ? 'See what the customer signed' : null,
          open: proof.signatureUrl == null ? null : () => unawaited(openInBrowser(Uri.parse(proof.signatureUrl!))),
        ),
    ];
    return Semantics(
      container: true,
      label: 'The proof of delivery $reference',
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (proof.photoUrl != null) ...[
            TkSlipPrint(
              child: ColoredBox(
                color: t.tkSoft,
                child: Image(
                  image: proofImage(proof.photoUrl!),
                  fit: BoxFit.cover,
                  semanticLabel: 'The photo of delivery $reference',
                  errorBuilder: (_, _, _) => Center(child: TkIcon('b-camera', size: 22, color: t.muted)),
                ),
              ),
            ),
            const SizedBox(width: 15),
          ],
          Expanded(child: Column(crossAxisAlignment: CrossAxisAlignment.start, children: _gaps(lines, 6))),
        ],
      ),
    );
  }
}

/// ChatAlerts.tsx ApprovalCard: who asks for what, the amount and to whom,
/// what else to know, Decline and Approve.
class _ApprovalCard extends StatelessWidget {
  const _ApprovalCard({required this.a, required this.now, required this.onDecide});
  final ChatAlert a;
  final DateTime now;
  final ValueChanged<String> onDecide;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final ap = a.approval;
    final sp = a.school;
    if (ap == null && sp == null) return const SizedBox.shrink();
    final w = ap != null ? subjectWords(ap.subject) : (amount: naira(sp!.amountKobo) as String?, to: null as String?, account: null as String?, rest: const <(String, String)>[]);
    // "Pay Bayo Rice Mills ₦450,000": the slip says it as a payment slip
    // does. Anything else is said in its own words.
    final pays = ap != null && w.amount != null && w.to != null && a.title == 'Pay ${w.to} ${w.amount}';
    final who = a.who;
    final String asks;
    if (sp != null) {
      final what = '${schoolKindWords(sp.kind)} for ${sp.admissionNumber ?? 'a student'}';
      asks = who == null ? what[0].toUpperCase() + what.substring(1) : '$who asks: $what';
    } else {
      asks = who == null ? 'Needs your OK' : (pays ? '$who asks to pay' : '$who asks');
    }
    final many = ap != null && ap.required > 1, levels = ap != null && ap.levels > 1;
    final level = levels ? 'Level ${ap.level} of ${ap.levels}' : '';
    // Theirs to see, not to decide: they asked for it, or made what it runs.
    final notYours = ap?.notYours ?? '';
    final Widget answers = notYours.isNotEmpty ? Padding(padding: const EdgeInsets.only(top: 6, bottom: 10), child: TkSlipSmall(notYours, size: 14)) : TkSlipAnswers([
      slipAnswer('Decline', () => onDecide('rejected'), quiet: true),
      slipAnswer('Approve', () => onDecide('approved'), icon: sp == null ? 'fingerprint' : null),
    ], named: a.title);
    return TkSlipFrame(
      label: 'Needs your OK: ${a.title}',
      child: TkSlip(
        under: many || levels
            ? Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (many)
                    Wrap(
                      alignment: WrapAlignment.spaceBetween,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      spacing: 10,
                      runSpacing: 4,
                      children: [
                        Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            TkSlipTicks(given: ap.approvals, needed: ap.required),
                            const SizedBox(width: 11),
                            Flexible(child: Text('${ap.approvals} of ${ap.required} approvals', style: tkText(size: 14, lineHeight: 1.35, color: t.text))),
                          ],
                        ),
                        if (levels) TkSlipSmall(level, size: 13),
                      ],
                    )
                  else
                    TkSlipSmall(level),
                  answers,
                ],
              )
            : answers,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSlipLabel(asks, ago(a.at, now)),
            if (ap != null && !pays) Text(a.title, style: tkText(size: 16.5, weight: 640, lineHeight: 1.3, color: t.text)),
            if (w.amount != null) TkSlipHead(figure: w.amount!),
            if (pays || w.to != null) Text(pays ? w.to! : 'To ${w.to}', style: tkText(size: 15.5, weight: 620, lineHeight: 1.35, color: t.text)),
            if (w.account != null) TkSlipSmall(w.account!, size: 13),
            // Which booking or hire it is, when no amount says it.
            if (ap != null && w.amount == null && w.to == null)
              if (askedOf(w.rest) case final which when which.isNotEmpty) TkSlipSmall(which, size: 14),
            // The student's class, how it was paid, and the invoice.
            if (sp != null)
              if ([?sp.class_, if (sp.details['how'] is String) '${sp.details['how']}', ?sp.invoiceNumber].where((x) => x.isNotEmpty).join(' · ') case final line when line.isNotEmpty) TkSlipSmall(line, size: 13),
            if (ap?.firstPayment == true) Padding(padding: const EdgeInsets.only(top: 4), child: TkSlipSmall('First payment to this account', size: 14, ink: TkPaperLook.of(context).warn)),
          ],
        ),
      ),
    );
  }
}

/// A school request's kind in a card's words ("cash", "a discount").
String schoolKindWords(String kind) => switch (kind) {
  'cash_posting' => 'cash',
  'cash_match' => 'money matched by hand',
  'discount' => 'a discount',
  'discount_amendment' => 'a discount on an invoice',
  'term_invoice' => 'a term invoice',
  _ => 'a request',
};

/// A school request as its approve sheet reads it (the server's JSON).
Map<String, dynamic> schoolRequestMap(SchoolPosting p) => {
  'id': p.id,
  'kind': p.kind,
  'status': p.status,
  'amount_kobo': p.amountKobo,
  'name': ?p.name,
  'class': ?p.class_,
  'admission_number': ?p.admissionNumber,
  'invoice_number': ?p.invoiceNumber,
  'student_id': ?p.studentId,
  'details': p.details,
  'requested_by': p.requestedBy,
  'requested_email': ?p.requestedEmail,
  'requested_at': p.requestedAt.toIso8601String(),
};
