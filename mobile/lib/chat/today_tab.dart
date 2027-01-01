// The home's Today tab (web Home.tsx, lib/home.ts): the owner's view of the
// day. A greeting; money in today (the money log's, else the storefront's
// paid orders) with what waits to be matched; orders today and how many
// wait; the jobs done this week; what needs the person (approvals, approved
// here; forms to fill; payments to match; orders waiting); the latest runs;
// the set-up still to finish; the workflows running for them. Workflows,
// runs and forms are the web's pages: they open in the browser (§3.5).

import '../voice/voice_command.dart' show VoiceCommandPage;
import '../voice/voice_list.dart' show VoiceTab, voiceNoteOnWords, voiceNoteWhose, voiceWeekWords;
import '../voice/voice_queue.dart' show VoiceCommand, VoiceQueue, voiceApi;
import '../screens/sign_in_way.dart' show SignInWayCallout, needsSignInWay;

import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show Approval, ChatAlert, ChatTopic, PageSummary;
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/links.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkLoading;
import '../kit/look.dart';
import '../kit/modal.dart' show openOrSay;
import '../kit/open.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkSheet;
import 'menu_card.dart' show MenuCard, MenuMessage, catalogueOf, formOf, runActionHere;
import '../theme/theme.dart';
import 'alerts.dart' show subjectWords;
import 'approve.dart' show ApproveSheet;
import 'invoice_match.dart' show InvoiceMatchPage, channelWords, unmatchedPath;
import 'bookings_page.dart' show addDays;
import 'money_page.dart' show MoneyPage, hourWords, lagosDate;
import 'order_pickers.dart' show refundKoboOf;
import 'storefront_orders_page.dart' show StorefrontOrderPage, StorefrontOrdersPage, refundWaits;
import 'pages_page.dart' show pinnedPageRows;
import 'team_pages.dart' show StaffPage, TasksPage;
import 'transactions_page.dart' show MoneyTransactionsPage;
import 'wallet_page.dart' show WalletPage;
import 'words.dart' show naira;
import 'form_request.dart' show FormRequestScreen, sendKeptFormAnswers, tellRefusedFormAnswers;
import '../kit/mobile.dart' show TkCountUp, TkHeadButton, TkListRow, TkRoute, TkScreen, TkSection, tkAmountFits, tkInitials;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../theme/look.dart';
import 'taskiem.dart' show appPageOf, openAppPage;
import 'products_page.dart' show ProductsPage;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

DateTime _lagos(DateTime t) => t.toUtc().add(const Duration(hours: 1));

/// time.ts greeting, by the hour in Lagos.
String greeting(DateTime now) {
  final h = _lagos(now).hour;
  return h < 12 ? 'Good morning' : (h < 17 ? 'Good afternoon' : 'Good evening');
}

const _weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];
const _months = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];
const _short = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// "Thursday 12 November".
String todayWords(DateTime now) {
  final l = _lagos(now);
  return '${_weekdays[l.weekday - 1]} ${l.day} ${_months[l.month - 1]}';
}

/// time.ts shortWhen: today's time ("14:05"), else "Yesterday", else the date.
String shortWhen(String iso, DateTime now) {
  final d = DateTime.tryParse(iso);
  if (d == null) return '';
  final l = _lagos(d);
  final today = lagosDate(now);
  final day = '${l.year.toString().padLeft(4, '0')}-${l.month.toString().padLeft(2, '0')}-${l.day.toString().padLeft(2, '0')}';
  if (day == today) return '${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
  if (day == lagosDate(now.subtract(const Duration(days: 1)))) return 'Yesterday';
  return '${l.day} ${_short[l.month - 1]}';
}

bool _sameLagosDay(String iso, DateTime now) {
  final d = DateTime.tryParse(iso);
  return d != null && lagosDate(d) == lagosDate(now);
}

/// home.ts moneyToday: orders paid today.
({int kobo, int count}) moneyToday(List<Map<String, dynamic>> orders, DateTime now) {
  var kobo = 0, count = 0;
  for (final o in orders) {
    if (_str(o['paid_at']).isEmpty || o['status'] == 'refunded' || !_sameLagosDay(_str(o['paid_at']), now)) continue;
    // A deposit is what came in, not the whole order.
    final paid = _int(o['paid_kobo']), total = _int(o['total_kobo']);
    kobo += paid > 0 && paid < total ? paid : total;
    count++;
  }
  return (kobo: kobo, count: count);
}

/// home.ts waitsForMe: a refund only for who [manages] the shop, as only
/// they send it.
bool _orderWaits(Map<String, dynamic> o, bool manages) => const {'received', 'price_changed'}.contains(o['status']) || (manages && refundWaits(o));

/// home.ts ordersToday.
({int count, int waiting}) ordersToday(List<Map<String, dynamic>> orders, DateTime now, {bool manages = true}) =>
    (count: orders.where((o) => _sameLagosDay(_str(o['created_at']), now)).length, waiting: orders.where((o) => _orderWaits(o, manages)).length);

/// home.ts runWords.
String runWords(String status) => switch (status) {
  'completed' => 'finished',
  'failed' => 'failed',
  'waiting' => 'is waiting',
  'queued' || 'running' => 'is running',
  'needs_reconciliation' => 'needs checking',
  'cancelled' => 'was stopped',
  _ => status.replaceAll('_', ' '),
};

const _days = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

/// plaincanvas.ts scheduleOf and scheduleWords: a cron in words, or null.
String? scheduleWords(String cron) {
  final f = cron.trim().split(RegExp(r'\s+'));
  if (f.length != 5 || f[3] != '*') return null;
  int? n(String v, int lo, int hi) {
    final x = RegExp(r'^\d+$').hasMatch(v) ? int.parse(v) : null;
    return x != null && x >= lo && x <= hi ? x : null;
  }

  final minute = n(f[0], 0, 59);
  if (minute == null) return null;
  if (f[1] == '*' && f[2] == '*' && f[4] == '*') return minute == 0 ? 'Every hour, on the hour' : 'Every hour, at $minute minutes past';
  final hour = n(f[1], 0, 23);
  if (hour == null) return null;
  final time = '${hour.toString().padLeft(2, '0')}:${minute.toString().padLeft(2, '0')}';
  if (f[2] == '*' && f[4] == '*') return 'Every day at $time';
  if (f[2] == '*' && f[4] == '1-5') return 'Every weekday at $time';
  if (f[2] == '*') {
    final w = n(f[4], 0, 7);
    return w == null ? null : 'Every ${_days[w % 7]} at $time';
  }
  if (f[4] == '*') {
    final d = n(f[2], 1, 28);
    return d == null ? null : 'On day $d of every month at $time';
  }
  return null;
}

const _linkEvents = {
  'order.received': 'A linked customer sends an order',
  'order.delivered': 'A linked supplier delivers your order',
  'bill.received': 'A linked supplier sends a bill',
  'bill.paid': 'A bill from a linked supplier is paid',
  'thread.message': 'A linked business writes to you',
  'link.accepted': 'A business links with you',
};

String _service(Object? ref) {
  final id = ref is String ? ref.split('@').first : '';
  return id.isEmpty ? 'a service' : id[0].toUpperCase() + id.substring(1);
}

/// home.ts triggerWords: what starts a workflow.
String triggerWords(Map<String, dynamic>? t) {
  if (t == null) return 'Not set up yet';
  final c = _map(t['config']);
  return switch (t['type']) {
    'schedule' => (c['cron'] is String ? scheduleWords(c['cron'] as String) : null) ?? 'On a schedule',
    'manual' => 'When someone starts it',
    'storefront' => 'An order comes in',
    'form' => 'Someone fills in a form',
    'invoice' => c['event'] == 'payment' ? 'A payment is counted towards an invoice' : 'An invoice is paid',
    'link' => _linkEvents[c['event']] ?? 'A linked business does something',
    'whatsapp' => 'A WhatsApp message comes in',
    'ussd' => 'Someone dials your USSD code',
    'email' => 'An email comes in',
    'webhook' => 'Another app tells it',
    'connector_event' => '${_service(c['connector'])} tells it something happened',
    'capability_event' => 'Your payments account tells it about a payment',
    'polling' => 'It checks ${_service(c['connector'])} regularly',
    'database_change' => 'A database changes',
    'subflow' => 'Another workflow starts it',
    _ => 'Something starts it',
  };
}

/// onboarding.ts CHECKLIST: each step's words and where it is done (the web).
const checklist = {
  'verify_email': ('Confirm your email', '/start'),
  // Nobody has an email to confirm who never gave one (ADD_EMAIL).
  'add_email': ('Add your email', '/account'),
  'chat': ('Link WhatsApp or Telegram', '/account'),
  'page': ('Make your page', '/storefront'),
  'workflow': ('Pick a template or describe what you want', '/start/guide'),
  'connection': ('Connect what it needs', '/start/guide'),
  'publish': ('Publish it', '/workflows'),
  'first_run': ('Run it once', '/workflows'),
  'invite': ('Invite a teammate', '/members'),
};

/// Money in by the hour as running totals: the total at the start of each
/// hour of a Lagos day, midnight to midnight (25 points), from a day's
/// hourly buckets (/v1/money/summary for one day).
List<double> hourTotals(List<Map<String, dynamic>> buckets) {
  final per = List<double>.filled(24, 0);
  for (final b in buckets) {
    final d = DateTime.tryParse(_str(b['from']));
    if (d == null) continue;
    per[_lagos(d).hour] += _int(b['in_settled_kobo']);
  }
  final out = List<double>.filled(25, 0);
  for (var h = 0; h < 24; h++) {
    out[h + 1] = out[h] + per[h];
  }
  return out;
}

/// The same from orders paid today (a shop without Money): each order in
/// the hour it was paid.
List<double> paidHourTotals(List<Map<String, dynamic>> orders, DateTime now) => hourTotals([
  for (final o in orders)
    if (_str(o['paid_at']).isNotEmpty && o['status'] != 'refunded' && _sameLagosDay(_str(o['paid_at']), now)) {'from': o['paid_at'], 'in_settled_kobo': o['total_kobo']},
]);

/// A usual day: the days' running totals averaged, hour by hour; null when
/// none of them took any money (no history yet).
List<double>? usualDay(List<List<double>> days) {
  final some = days.where((d) => d.length == 25 && d.last > 0).toList();
  if (some.isEmpty) return null;
  return [for (var h = 0; h < 25; h++) some.fold<double>(0, (n, d) => n + d[h]) / some.length];
}

/// The hour of a moment in Lagos, its minutes as a fraction (13:30 is 13.5).
double lagosHour(DateTime now) {
  final l = _lagos(now);
  return l.hour + l.minute / 60;
}

/// Today against a usual day at the same time: how far ahead (positive)
/// or behind, in kobo, and up, down or about the same (within ₦100 or 3%);
/// null with no usual day to compare with.
({int kobo, bool? up})? versusUsual(int todayKobo, List<double>? usual, double hour) {
  if (usual == null) return null;
  final i = hour.floor().clamp(0, 23);
  final at = usual[i] + (usual[i + 1] - usual[i]) * (hour - i);
  if (at <= 0 && todayKobo <= 0) return null;
  // In whole naira, as the figure itself is said.
  final diff = ((todayKobo - at) / 100).round() * 100;
  final same = diff.abs() < math.max(10000, at * 0.03);
  return (kobo: diff, up: same ? null : diff > 0);
}

/// "₦16,200 ahead of a usual Thursday".
String usualWords(({int kobo, bool? up}) v, DateTime now) {
  final day = _weekdays[_lagos(now).weekday - 1];
  return switch (v.up) {
    true => '${naira(v.kobo)} ahead of a usual $day',
    false => '${naira(-v.kobo)} behind a usual $day',
    null => 'About the same as a usual $day',
  };
}

class TodayTab extends StatelessWidget {
  const TodayTab({super.key, required this.auth, this.now, this.onSearch, this.onWallet, this.onVoice, this.voiceQueue});
  final Auth auth;

  /// The voice recordings on this phone, not sent yet: Today's figures say
  /// "+3 waiting to send" until they are read (docs/spec/voice.md §13).
  final VoiceQueue? voiceQueue;

  /// Opens the voice list on a tab (docs/spec/voice.md §7): Today says how
  /// many voice notes wait to be sorted, and how many sales were by voice.
  /// Without it, voice is not shown.
  final void Function(VoiceTab tab)? onVoice;

  /// The Wallet tab brought to the front (the home's bar); without it the
  /// Wallet is pushed over Today.
  final VoidCallback? onWallet;

  /// Search everywhere (menus-everywhere.md §6): its button in the head.
  final VoidCallback? onSearch;
  final DateTime Function()? now;

  // The open look (docs/spec/mobile-app-look.md, "The open look").
  @override
  Widget build(BuildContext context) => TkOpen(child: _Today(this));
}

class _Today extends StatefulWidget {
  const _Today(this.tab);
  final TodayTab tab;

  @override
  State<_Today> createState() => _TodayTabState();
}

class _TodayTabState extends State<_Today> with Polling {
  TodayTab get _tab => widget.tab;
  Map<String, dynamic>? _day;

  /// The same weekday's money over the last four weeks, averaged hour by
  /// hour, and the day it was worked out for (read once a day, not each
  /// time the tab reads again).
  List<double>? _usual;
  String? _usualFor;
  List<Map<String, dynamic>>? _toMatch;
  List<Map<String, dynamic>>? _orders;
  List<Map<String, dynamic>>? _runs;
  Map<String, dynamic>? _week;
  List<Map<String, dynamic>>? _approvals;
  String? _approvalsError;
  List<Map<String, dynamic>> _forms = const [];

  /// What Needs you is read from, by part (approvals say their own): null
  /// once read, else why it could not be; a part not here is still being
  /// read. "Nothing needs you" is said only when every part has answered.
  final _needsWhy = <String, String?>{};

  /// A part of Needs you that did not answer: kept as it was when it had
  /// been read before. One this business or person does not have (a 403, a
  /// 404) has nothing waiting.
  void _needsNot(String part, Object e) {
    if (!mounted) return;
    final none = e is ApiError && (e.status == 403 || e.status == 404);
    setState(() => _needsWhy.update(part, (was) => was == null || none ? null : errorWords(e), ifAbsent: () => none ? null : errorWords(e)));
  }

  List<Map<String, dynamic>>? _workflows;
  Map<String, dynamic>? _setup;
  Map<String, dynamic>? _clock;
  List<Map<String, dynamic>>? _tasks;
  // What waits among the voice notes, and the sales by voice today.
  Map<String, dynamic>? _voice;
  // Notes back on their day, and on Mondays last week's notes in a line
  // (docs/spec/voice.md §25.2).
  Map<String, dynamic>? _voiceToday;
  // The business's own pages (pages_page.dart): pinned ones, and All pages.
  List<PageSummary> _pages = const [];
  String? _runsError;

  Auth get _auth => _tab.auth;
  DateTime get _now => (_tab.now ?? DateTime.now)();
  bool _area(String key) => (_auth.me?.areas ?? const {})[key] != false;
  // Anyone who takes orders sees the ones waiting; their money and refunds
  // are for who manages the shop.
  bool get _shop => _auth.can('storefront.manage|order.handle') && _area('orders');
  bool get _manages => _auth.can('storefront.manage');
  bool get _money => _auth.can('invoice.read') && _area('money');
  bool get _runsOK => _auth.can('run.read');
  bool get _decides => _auth.can('approval.decide') || _auth.can('workflow.publish') || _auth.me?.decides == true;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
    _tab.voiceQueue?.addListener(_voiceChanged);
    _tab.voiceQueue?.mic.addListener(_voiceChanged);
  }

  void _voiceChanged() {
    if (mounted) setState(() {});
  }

  @override
  void dispose() {
    _tab.voiceQueue?.removeListener(_voiceChanged);
    _tab.voiceQueue?.mic.removeListener(_voiceChanged);
    super.dispose();
  }

  Future<Map<String, dynamic>?> _get(String path, [Map<String, String>? query]) async => (await _auth.transport.send('GET', path, query: query) as Map).cast<String, dynamic>();

  Future<void> _load() async {
    final today = lagosDate(_now);
    await Future.wait([
      if (_money)
        () async {
          try {
            final d = await _get('/v1/money/summary', {'from': today, 'to': today});
            if (mounted) setState(() => _day = d);
          } on Object {
            // The orders' money stands in.
          }
          if (_usualFor != today) await _loadUsual(today);
          try {
            final u = await _get(unmatchedPath);
            if (mounted) setState(() => (_toMatch = _maps(u?['payments']), _needsWhy['match'] = null));
          } on Object catch (e) {
            _needsNot('match', e);
          }
        }(),
      if (_shop)
        () async {
          try {
            final o = await _get('/v1/storefront/orders', {'limit': '200'});
            if (mounted) setState(() => (_orders = _maps(o?['orders']), _needsWhy['orders'] = null));
          } on ApiError catch (e) {
            // A 404 is a storefront not turned on: no orders.
            if (mounted && e.status == 404) setState(() => _orders = null);
            _needsNot('orders', e);
          } on Object catch (e) {
            // Shown without them.
            _needsNot('orders', e);
          }
        }(),
      if (_runsOK)
        () async {
          try {
            final r = await _get('/v1/runs', {'limit': '6'});
            if (mounted) setState(() => (_runs = _maps(r?['runs']), _runsError = null));
          } on Object catch (e) {
            if (mounted) setState(() => _runsError = errorWords(e));
          }
          try {
            final w = await _get('/v1/dashboard', {'environment': 'prod', 'days': '7', 'tz': 'Africa/Lagos'});
            if (mounted) setState(() => _week = _map(w?['runs']));
          } on Object {
            // No week's figures.
          }
        }(),
      if (_decides)
        () async {
          try {
            final a = await _get('/v1/approvals');
            if (mounted) setState(() => (_approvals = _maps(a?['approvals']), _approvalsError = null));
          } on Object catch (e) {
            if (mounted) setState(() => _approvalsError = errorWords(e));
          }
        }(),
      () async {
        try {
          await sendKeptFormAnswers(_auth);
          if (mounted) tellRefusedFormAnswers(context, _auth);
          final f = await _get('/v1/form-requests');
          if (mounted) setState(() => (_forms = _maps(f?['requests']), _needsWhy['forms'] = null));
        } on Object catch (e) {
          _needsNot('forms', e);
        }
      }(),
      if (_auth.can('workflow.read'))
        () async {
          try {
            final w = await _get('/v1/workflows', {'tz': 'Africa/Lagos'});
            if (mounted) setState(() => _workflows = _maps(w?['workflows']));
          } on Object {
            // Not shown.
          }
        }(),
      if (_auth.me?.personal != true)
        () async {
          try {
            final r = await _auth.api.listPages();
            if (mounted) setState(() => _pages = r.pages);
          } on Object {
            // No Your pages.
          }
        }(),
      if (_auth.can('member.manage'))
        () async {
          try {
            final c = await _get('/v1/staff/clock');
            if (mounted) setState(() => _clock = c);
          } on Object {
            // No team card's staff line.
          }
        }(),
      () async {
        try {
          final r = await _get('/v1/staff/tasks');
          if (mounted) setState(() => _tasks = _maps(r?['tasks']));
        } on Object {
          // No tasks line.
        }
      }(),
      () async {
        try {
          final o = await _get('/v1/onboarding');
          if (mounted) setState(() => _setup = o);
        } on Object {
          // Not shown.
        }
      }(),
      if (_tab.onVoice != null)
        () async {
          try {
            final v = await _get(voiceApi, {'tab': 'to_sort', 'limit': '1'});
            // The microphone's menu counts them on its To sort too.
            final n = v?['to_sort'];
            if (n is num) _tab.voiceQueue?.toSort = n.toInt();
            if (mounted) setState(() => _voice = v);
          } on Object {
            // Not shown.
          }
        }(),
      if (_tab.onVoice != null)
        () async {
          try {
            final v = await _get('/v1/voice/today', {'day': lagosDate(_now)});
            if (mounted) setState(() => _voiceToday = v);
          } on Object {
            // Not shown.
          }
        }(),
    ]);
  }

  /// A usual day like today: the same weekday, each of the last four weeks.
  Future<void> _loadUsual(String today) async {
    final days = await Future.wait([
      for (var w = 1; w <= 4; w++)
        () async {
          final d = addDays(today, -7 * w);
          try {
            final s = await _get('/v1/money/summary', {'from': d, 'to': d});
            return hourTotals(_maps(s?['buckets']));
          } on Object {
            return const <double>[];
          }
        }(),
    ]);
    if (mounted) setState(() => (_usual = usualDay(days), _usualFor = today));
  }

  /// One of the web's pages, in the browser (§3.5).
  void _web(String path) {
    final u = Uri.parse('${_auth.transport.base}$path');
    openOrSay(context, () => openInBrowser(u), 'That page could not be opened.');
  }

  /// A topic of Today's menu: its rows in a sheet; a row pressed leaves
  /// the sheet for its answer (or its form first).
  Future<void> _topicSheet(String topic) async {
    final topics = await catalogueOf(_auth).catchError((Object _) => <ChatTopic>[]);
    final t = topics.where((x) => x.id == topic).firstOrNull;
    if (t == null || !mounted) return;
    await showTkOpenSheet<void>(
      context,
      (sheet) => TkSheet(
        fit: true,
        title: t.name,
        crumb: 'What would you like to do?',
        body: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(16, 4, 16, 12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Products: the list itself first, then what is done to them.
              if (topic == 'products' && _auth.can('table.read')) ...[
                TkListRow(
                  title: 'Your products',
                  sub: 'Search them, see every price',
                  icon: 'b-bag',
                  onTap: () {
                    Navigator.of(sheet).pop();
                    unawaited(Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => ProductsPage(auth: _auth, backLabel: 'Back to Today'))));
                  },
                ),
                const Padding(padding: EdgeInsets.only(left: 56, right: 4), child: TkOpenLine()),
              ],
              MenuCard(
                auth: _auth,
                menu: MenuMessage(topic: topic),
                open: true,
                shortcuts: true,
                sheet: true,
                onTopics: () => Navigator.of(sheet).pop(),
                onAct: (a) {
                  Navigator.of(sheet).pop();
                  unawaited(runActionHere(context, _auth, a.id, a.title, null));
                },
                onTool: (_, _) => false,
                onPage: (path) {
                  if (appPageOf(_auth, path) == null) return false;
                  Navigator.of(sheet).pop();
                  return openAppPage(context, _auth, path, backLabel: 'Back to Today');
                },
                onForm: (reply, text) {
                  Navigator.of(sheet).pop();
                  final (id, values) = formOf(reply);
                  unawaited(runActionHere(context, _auth, id, text, values));
                },
              ),
            ],
          ),
        ),
      ),
    );
  }

  /// The Wallet: its tab, else pushed over Today.
  void _wallet() {
    final tab = _tab.onWallet;
    if (tab != null) return tab();
    unawaited(_go(WalletPage(auth: _auth, backLabel: 'Back to Today', now: _tab.now)));
  }

  Future<void> _go(Widget page) async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));
    await _load();
  }

  Future<void> _approve(Map<String, dynamic> a) async {
    final ap = Approval.fromJson(a);
    final card = ChatAlert(at: ap.requestedAt, key: 'approval:${ap.runId}:${ap.stepId}', kind: 'approval', line: ap.workflow, title: ap.stepName, approval: ap);
    final done = await showTkOpenSheet<bool>(context, (_) => ApproveSheet(a: card, decision: 'approved', auth: _auth));
    if (done == true) await _load();
  }

  /// The set-up still to finish (onboarding.ts forAreas, Home's `setup`).
  ({int done, int total, List<String> left})? get _toSetUp {
    final o = _setup;
    if (o == null || o['self_serve'] != true || o['dismissed'] == true) return null;
    final items = _maps(o['items']).where((it) => !(it['id'] == 'page' && !_area('storefront'))).toList();
    final done = items.where((it) => it['done'] == true).length;
    if (o['complete'] == true || done == items.length) return null;
    return (
      done: done,
      total: items.length,
      left: [
        for (final it in items)
          if (it['done'] != true) it['id'] == 'verify_email' && o['has_email'] == false ? 'add_email' : _str(it['id']),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final now = _now;
    final name = _str(_auth.me?.user?.name);
    final first = name.split(' ').first;
    final tenant = _str(_auth.me?.tenantName);
    final orders = _orders;
    final day = _day;
    final counts = orders == null ? null : ordersToday(orders, now, manages: _manages);
    final shopMoney = orders == null || !_manages ? null : moneyToday(orders, now);
    final waitingOrders = orders == null ? const <Map<String, dynamic>>[] : orders.where((o) => _orderWaits(o, _manages)).toList();
    final toMatch = _toMatch ?? const <Map<String, dynamic>>[];
    final approvals = _approvals ?? const <Map<String, dynamic>>[];
    final voiceToSort = _int(_voice?['to_sort']);
    final back = [for (final m in _maps(_voiceToday?['back'])) VoiceCommand(m)];
    final lastWeek = _voiceToday?['last_week'] as Map<String, dynamic>?;
    final needs = back.length + approvals.length + _forms.length + waitingOrders.length + toMatch.length + (voiceToSort > 0 ? 1 : 0);
    // Not "nothing" until every part has answered, nor when one could not.
    final unread = _approvalsError ?? _needsWhy.values.nonNulls.firstOrNull;
    final reading = unread == null && ((_decides && _approvals == null) || {'forms', if (_money) 'match', if (_shop) 'orders'}.any((x) => !_needsWhy.containsKey(x)));
    final payments = day == null ? 0 : _maps(day['buckets']).fold(0, (n, b) => n + _int(b['payments']));
    final live = (_workflows ?? const <Map<String, dynamic>>[]).where((w) => w['active_version'] != null && w['active_version'] != '' && w['active_version'] != 0 && w['prod'] != 'stopped').toList();
    final setup = _toSetUp;
    final week = _week;
    final hour = lagosHour(now);
    final weekday = _weekdays[_lagos(now).weekday - 1];
    final clock = '${_lagos(now).hour.toString().padLeft(2, '0')}:${_lagos(now).minute.toString().padLeft(2, '0')}';

    // The top card: money in today, its line through the day and a usual
    // day's under it (Money's figures, else the shop's paid orders).
    Widget? top;
    if (day != null || shopMoney != null) {
      final kobo = day != null ? _int(day['in_settled_kobo']) : shopMoney!.kobo;
      final line = day != null ? hourTotals(_maps(day['buckets'])) : paidHourTotals(orders!, now);
      final usual = day != null ? _usual : null;
      final vs = versusUsual(kobo, usual, hour);
      // On the page's green top, edge to edge: no card (docs/spec/
      // mobile-app-look.md, "The open look").
      top = TkPineCard(
        semanticsLabel: day != null ? 'Money in today. Open Money' : 'Money in today. Open orders',
        onTap: () => _go(day != null ? MoneyPage(auth: _auth, backLabel: 'Back to Today', now: _tab.now) : StorefrontOrdersPage(auth: _auth, now: _tab.now)),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 26, 20, 0),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Row(
                    children: [
                      Expanded(child: Text('Money in today', style: tkText(size: 15, weight: 600, lineHeight: 1.3, color: TkPine.white))),
                      Text('Now $clock', style: tkText(size: 14, lineHeight: 1.3, color: TkPine.soft)),
                    ],
                  ),
                  const SizedBox(height: 6),
                  FittedBox(
                    fit: BoxFit.scaleDown,
                    alignment: Alignment.centerLeft,
                    child: TkCountUp(kobo, style: tkGreenMoney),
                  ),
                  if (vs != null) ...[const SizedBox(height: 8), TkTrend(usualWords(vs, now), up: vs.up, pill: false)],
                ],
              ),
            ),
            const SizedBox(height: 14),
            TkDayLine(bleed: true, today: line, usual: usual, nowHour: hour, semanticsLabel: vs == null ? 'Money in through the day so far' : 'Money in through the day so far, against a usual $weekday'),
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 12, 20, 24),
              child: TkChartKey(items: [(words: 'Today', color: tkLookOnPine.lime, dashed: false), if (usual != null) (words: 'A usual $weekday, last 4 weeks', color: TkPine.soft, dashed: true)]),
            ),
          ],
        ),
      );
    }

    // Money in hour by hour today, the best hour picked out.
    final dayTotals = day == null ? null : hourTotals(_maps(day['buckets']));
    final perHour = dayTotals == null ? null : [for (var h = 0; h < 24; h++) dayTotals[h + 1] - dayTotals[h]];
    int? best;
    if (perHour != null && perHour.any((x) => x > 0)) {
      final first = perHour.indexWhere((x) => x > 0), last = perHour.lastIndexWhere((x) => x > 0);
      best = first;
      for (var h = first; h <= last; h++) {
        if (perHour[h] > perHour[best!]) best = h;
      }
    }

    // Today's figures as tiles (premium, docs/spec/mobile-app-look.md,
    // "Premium"): each large on its own, its line under it; what opens,
    // opens from its tile.
    final runs = _runs ?? const <Map<String, dynamic>>[];
    final failedRuns = runs.where((r) => r['status'] == 'failed' || r['status'] == 'needs_reconciliation').toList();
    final lastRun = failedRuns.isNotEmpty ? failedRuns.first : (runs.isNotEmpty ? runs.first : null);
    final tiles = <(TkStat, VoidCallback?, String)>[
      if (counts != null)
        (
          (label: 'Orders', ink: t.text, value: '${counts.count}', line: counts.waiting > 0 ? '${counts.waiting} waiting for you' : 'None waiting for you'),
          () => _go(StorefrontOrdersPage(auth: _auth, now: _tab.now)),
          'Orders today: ${counts.count}, ${counts.waiting > 0 ? '${counts.waiting} waiting for you' : 'none waiting for you'}',
        ),
      if (best != null)
        (
          (label: 'Best hour, ${hourWords(best)}', ink: t.text, value: naira(perHour![best].round()), line: payments == 1 ? '1 payment today' : '$payments payments today'),
          null,
          'Best hour today: ${hourWords(best)}, ${naira(perHour[best].round())}',
        ),
      if (week != null)
        (
          (
            label: 'Jobs this week',
            ink: t.text,
            value: '${_int(week['total'])}',
            line: _int(week['failed']) > 0 ? (_int(week['failed']) == 1 ? '1 needs a look' : '${_int(week['failed'])} need a look') : (_int(week['total']) > 0 ? 'All went well' : 'Nothing yet'),
          ),
          () => _web('/runs'),
          'Jobs done this week: ${_int(week['total'])}',
        ),
      if (_workflows != null && counts == null)
        (
          (label: 'Working for you', ink: t.text, value: '${live.length}', line: live.length == 1 ? 'workflow is live' : 'workflows are live'),
          () => _web('/workflows'),
          'Working for you: ${live.length} live',
        ),
      if (_runsOK && lastRun != null)
        (
          (
            label: 'Activity',
            ink: failedRuns.isNotEmpty ? look.red : t.text,
            value: failedRuns.isNotEmpty ? '${failedRuns.length} failed' : '${runs.length} ran',
            line: '${lastRun['workflow']}',
          ),
          () => _web('/runs/${Uri.encodeComponent(_str(lastRun['id']))}'),
          '${lastRun['workflow']} ${runWords(_str(lastRun['status']))}, ${shortWhen(_str(lastRun['started_at']), now)}. Open it',
        ),
      if (_int(_voice?['sales_by_voice_today']) > 0)
        (
          (label: 'Sales by voice', ink: t.text, value: '${_int(_voice?['sales_by_voice_today'])}', line: 'Recorded today'),
          () => _tab.onVoice!(VoiceTab.all),
          'Sales by voice today: ${_int(_voice?['sales_by_voice_today'])}. Open voice commands',
        ),
      if ((_tab.voiceQueue?.waitingCount ?? 0) > 0 && _tab.onVoice != null)
        (
          (label: 'Voice notes waiting to send', ink: t.text, value: '+${_tab.voiceQueue!.waitingCount}', line: 'Counted once read'),
          () => _tab.onVoice!(VoiceTab.phone),
          '${_tab.voiceQueue!.waitingCount} voice notes waiting to send, not in today’s figures yet. Open them',
        ),
    ];

    // The places one press from Today, a row each with no line under it.
    final moreRows = <Widget>[
      // Always a way to what was said (founder, 8 December 2026).
      if (_tab.onVoice != null && _tab.voiceQueue?.mic.value == true)
        TkListRow(
          title: 'Voice',
          icon: 'b-mic',
          square: look.lime,
          semanticsLabel: 'Voice: what you said, and what each came to. Open it',
          onTap: () => _tab.onVoice!(VoiceTab.all),
        ),
      if (lastWeek != null && _int(lastWeek['notes']) > 0)
        TkListRow(
          title: _int(lastWeek['notes']) == 1 ? '1 note last week' : '${_int(lastWeek['notes'])} notes last week',
          sub: voiceWeekWords(lastWeek['about']),
          icon: 'b-note',
          square: look.lime,
          semanticsLabel: '${_int(lastWeek['notes'])} notes last week. Open your notes',
          onTap: () => _tab.onVoice!(VoiceTab.notes),
        ),
      // The wallet and its transactions, one press from Today (founder,
      // 1 December 2026), for those who see the money.
      if (day != null && _auth.can('invoice.read')) ...[
        TkListRow(title: 'Wallet', icon: 'b-bank', square: look.lime, semanticsLabel: 'Open the wallet', onTap: _wallet),
        TkListRow(
          title: 'Transactions',
          icon: 'b-swap',
          square: look.lime,
          semanticsLabel: 'Open transactions',
          onTap: () => _go(MoneyTransactionsPage(auth: _auth, backLabel: 'Back to Today', now: _tab.now)),
        ),
      ],
      if (setup != null)
        () {
          final next = [for (final id in setup.left) ?checklist[id]].firstOrNull;
          return TkListRow(
            title: 'Finish setting up',
            sub: next == null ? '' : 'Next: ${next.$1[0].toLowerCase()}${next.$1.substring(1)}',
            icon: 'b-start',
            square: look.blue,
            amount: '${setup.done} of ${setup.total}',
            semanticsLabel: 'Finish setting up: ${setup.done} of ${setup.total} done${next == null ? '' : '. Next: ${next.$1}'}. Open it on the web',
            onTap: () => _web(next?.$2 ?? '/start'),
          );
        }(),
      if (_workflows != null)
        () {
          final w = live.firstOrNull;
          final n = w == null ? 0 : ((w['recent'] as List?) ?? const []).whereType<num>().fold<num>(0, (a, b) => a + b).toInt();
          return TkListRow(
            title: 'Running for you',
            sub: w == null ? 'Nothing yet' : '${_str(w['name'])}\n${triggerWords(w['trigger'] is Map ? _map(w['trigger']) : null)}',
            // Its name, then when it runs (a schedule) on a line of its own.
            subLines: 2,
            icon: 'b-flow',
            square: look.teal,
            amount: '${live.length}',
            amountSub: w == null ? null : (n == 0 ? 'no runs' : (n == 1 ? 'ran once' : 'ran $n times')),
            semanticsLabel: w == null
                ? 'Running for you: nothing yet. Open workflows on the web'
                : 'Running for you: ${live.length}. ${_str(w['name'])}, ${triggerWords(w['trigger'] is Map ? _map(w['trigger']) : null)}, ${n == 0 ? 'no runs in 2 weeks' : (n == 1 ? 'ran once in 2 weeks' : 'ran $n times in 2 weeks')}. Open workflows on the web',
            onTap: () => _web('/workflows'),
          );
        }(),
    ];

    final hello = '${greeting(now)}${first.isNotEmpty ? ', $first' : ''}';
    return TkScreen(
      title: 'Today',
      back: false,
      // While the money is read, the green holds the greeting; it grows
      // when the figure comes.
      hero: AnimatedSize(
        duration: (MediaQuery.maybeDisableAnimationsOf(context) ?? false) ? Duration.zero : const Duration(milliseconds: 260),
        curve: Curves.easeOutCubic,
        alignment: Alignment.topCenter,
        child: top ?? const SizedBox(width: double.infinity, height: 20),
      ),
      onRefresh: _load,
      head: Row(
        children: [
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '${todayWords(now)}${tenant.isNotEmpty ? ' · $tenant' : ''}',
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: tkText(size: 14, lineHeight: 1.3, color: TkPine.soft),
                ),
                const SizedBox(height: 2),
                Text(
                  hello,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: tkOpenType(hello, size: 25, color: TkPine.white),
                ),
              ],
            ),
          ),
          if (_tab.onSearch != null) ...[const SizedBox(width: 10), TkHeadButton(icon: 'b-search', label: 'Search everything', onTap: _tab.onSearch!)],
          if (name.isNotEmpty) ...[const SizedBox(width: 10), TkFace(tkInitials(name), size: 44)],
        ],
      ),
      children: [
        // No way to sign in on a new phone yet (sign_in_way.dart): until one is added.
        if (needsSignInWay(_auth)) SignInWayCallout(auth: _auth, backLabel: 'Back to Today'),
        // What would you like to do? (menus-everywhere.md §5): the topics
        // used most, two rows of tiles; a tile's rows in a sheet, done
        // through the Taskiem chat.
        // Calm: four shortcuts and More (docs/spec/mobile-app-look.md).
        MenuCard(
          key: const ValueKey('today-menu'),
          auth: _auth,
          menu: const MenuMessage(),
          open: true,
          tiles: 4,
          shortcuts: true,
          onTopic: (topic) {
            unawaited(_topicSheet(topic));
            return true;
          },
          onAct: (a) => unawaited(runActionHere(context, _auth, a.id, a.title, null)),
          onTool: (_, _) => false,
          onPage: (path) => openAppPage(context, _auth, path, backLabel: 'Back to Today'),
          onForm: (reply, text) {
            final (id, values) = formOf(reply);
            unawaited(runActionHere(context, _auth, id, text, values));
          },
        ),
        TkSection(
          title: 'Needs you',
          inset: 56,
          count: needs,
          empty: unread == null ? 'Nothing needs you right now.' : null,
          children: [
            if (reading && needs == 0) const TkLoading(rows: 2, label: 'Loading what needs you…'),
            if (voiceToSort > 0)
              TkListRow(
                title: voiceToSort == 1 ? 'Taskiem has 1 question' : 'Taskiem has $voiceToSort questions',
                sub: voiceSortWords(_voice?['to_sort_by']),
                icon: 'b-inbox',
                square: look.orange,
                amount: '$voiceToSort',
                semanticsLabel: 'Taskiem has $voiceToSort ${voiceToSort == 1 ? 'question' : 'questions'}. Open them',
                onTap: () => _tab.onVoice!(VoiceTab.toSort),
              ),
            for (final n in back)
              TkListRow(
                title: '“${n.words}”',
                sub: voiceNoteOnWords(n, now, me: _auth.me?.user?.id),
                icon: 'b-note',
                square: look.lime,
                semanticsLabel: '${voiceNoteWhose(n, _auth.me?.user?.id)}: ${n.words}. Open it',
                onTap: () => _go(VoiceCommandPage(auth: _auth, command: n, now: _tab.now ?? DateTime.now)),
              ),
            if (unread != null) Padding(padding: const EdgeInsets.all(12), child: TkErrorBox(unread)),
            for (final a in approvals.take(5))
              () {
                final w = subjectWords(a['subject']);
                final step = _str(a['step_name']);
                final firstPay = a['first_payment'] == true;
                // Theirs to see, not to decide: they asked for it, or made
                // what it runs.
                final notYours = _str(a['not_yours']);
                final approve = TkSmallButton(label: 'Approve', semantics: 'Approve $step', primary: true, onPressed: () => _approve(a));
                // What is approved is always read whole: with large text or
                // a long amount, Approve goes under it.
                final beside = MediaQuery.textScalerOf(context).scale(10) <= 13 && (w.amount == null || tkAmountFits(context, w.amount!, tkText(size: 14, weight: 600)));
                final row = TkListRow(
                  title: step,
                  titleLines: 5,
                  // The amount leads its line, dark: it is what is approved.
                  subStart: w.amount,
                  subLines: 3,
                  sub: [if (w.amount != null) '·', notYours.isNotEmpty ? 'somebody else decides it' : firstPay ? 'first payment to them' : 'asked ${shortWhen(_str(a['requested_at']), now)}'].join(' '),
                  semanticsLabel: '$step${w.amount != null ? ', ${w.amount}' : ''}. ${firstPay ? 'First payment to this account. ' : ''}Asked ${shortWhen(_str(a['requested_at']), now)}. ${notYours.isNotEmpty ? '$notYours. ' : ''}Open approvals on the web',
                  icon: 'b-receipt',
                  square: firstPay ? look.orange : look.violet,
                  onTap: () => _web('/approvals'),
                );
                if (notYours.isNotEmpty) return row;
                return beside
                    ? Row(children: [Expanded(child: row), Padding(padding: const EdgeInsets.only(right: 4), child: approve)])
                    : Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [row, Padding(padding: const EdgeInsets.only(left: 48, bottom: 14), child: approve)],
                      );
              }(),
            if (approvals.length > 5) TkListRow(title: 'See all approvals', icon: 'b-receipt', square: look.violet, onTap: () => _web('/approvals')),
            for (final f in _forms.take(3))
              TkListRow(
                title: _str(f['title']),
                sub: '${_str(f['from']).isEmpty ? 'To fill in' : 'Asked by ${_str(f['from'])}'} · ${shortWhen(_str(f['created_at']), now)}',
                icon: 'forms',
                square: look.blue,
                onTap: () => _go(FormRequestScreen(auth: _auth, id: _str(f['id']), now: _tab.now)),
              ),
            for (final p in toMatch.take(3))
              TkListRow(
                title: 'Match ${p['amount_kobo'] == null ? 'a payment' : naira(p['left_kobo'] is num ? _int(p['left_kobo']) : _int(p['amount_kobo']))}',
                sub: '${channelWords(_str(p['channel']))} · no invoice yet',
                status: shortWhen(_str(p['received_at']), now),
                icon: 'b-cash',
                square: look.orange,
                onTap: () => _go(InvoiceMatchPage(auth: _auth)),
              ),
            for (final o in waitingOrders.take(3))
              () {
                final c = _map(o['customer']);
                final who = [_str(c['name']), _str(c['phone'])].firstWhere((x) => x.isNotEmpty, orElse: () => 'a customer');
                final refund = o['status'] == 'refund_due';
                return TkListRow(
                  title: '${refund ? 'Refund' : 'Order'} from $who',
                  sub: '#${o['reference']} · ${shortWhen(_str(o['created_at']), now)}',
                  amountKobo: refund ? refundKoboOf(o) : _int(o['total_kobo']),
                  icon: refund ? 'b-refund' : 'b-box',
                  square: refund ? look.orange : look.teal,
                  onTap: () => _go(StorefrontOrderPage(auth: _auth, reference: _str(o['reference']), now: _tab.now, backLabel: 'Back to Today')),
                );
              }(),
          ],
        ),
        if (tiles.isNotEmpty) ...[
          const TkSection(title: 'Today'),
          TkStatTiles([for (final x in tiles) x.$1], onTaps: [for (final x in tiles) x.$2], semantics: [for (final x in tiles) x.$3]),
        ],
        if (_runsError != null) TkErrorBox(_runsError!),
        if (_pages.isNotEmpty)
          TkSection(
            title: 'Your pages',
            inset: 56,
            children: pinnedPageRows(context, _auth, _pages, backLabel: 'Back to Today'),
          ),
        // Those who give tasks (Tasks.tsx: member.manage or invoice.manage)
        // always have the way to Tasks here, with none of their own too.
        if (_clock != null || (_tasks != null && (_auth.can('invoice.manage') || _tasks!.any((x) => x['state'] == 'open'))))
          TkSection(
            title: 'Your team',
            inset: 56,
            children: [
              if (_clock case final c?)
                () {
                  final inNow = _maps(c['in']).length, late = _maps(c['late']).length;
                  return TkListRow(
                    title: 'Staff',
                    sub: ['$inNow in', if (late > 0) '$late late'].join(' · '),
                    icon: 'b-people',
                    square: late > 0 ? look.orange : look.teal,
                    onTap: () => _go(StaffPage(auth: _auth)),
                  );
                }(),
              if (_tasks case final ts?)
                () {
                  final open = ts.where((x) => x['state'] == 'open').toList();
                  final late = open.where((x) => x['late'] == true).length;
                  return TkListRow(
                    title: 'Your tasks',
                    sub: open.isEmpty ? 'None open' : '${open.length} open${late > 0 ? ' · $late late' : ''}',
                    icon: 'b-check',
                    square: late > 0 ? look.orange : look.lime,
                    onTap: () => _go(TasksPage(auth: _auth, now: _tab.now)),
                  );
                }(),
            ],
          ),
        if (moreRows.isNotEmpty) TkSection(title: 'More', inset: 56, children: moreRows),
        if (!_shop && !_money && !_runsOK && !_decides && _forms.isEmpty) const TkEmpty(icon: 'home', title: 'Your day', line: 'What needs you shows here as it comes.'),
      ],
    );
  }
}

/// What Taskiem's questions are, in words: "2 to answer · 1 message ·
/// 1 to pay".
String voiceSortWords(Object? by) {
  final m = (by as Map?)?.cast<String, dynamic>() ?? const {};
  int n(String k) => (m[k] as num?)?.toInt() ?? 0;
  return [
    if (n('unsorted') > 0) '${n('unsorted')} to answer',
    if (n('held') > 0) n('held') == 1 ? '1 message' : '${n('held')} messages',
    if (n('to_run') > 0) '${n('to_run')} to run',
    if (n('ready_to_pay') > 0) '${n('ready_to_pay')} to pay',
    if (n('waiting') > 0) '${n('waiting')} waiting for a tap',
    if (n('twice') > 0) '${n('twice')} said twice?',
  ].join(' · ');
}
