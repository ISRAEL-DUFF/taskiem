// One day's close (docs/schools.md §13.2; web SchoolOverview.tsx
// CloseReport): whether the day reconciles, money in by where it came
// from and how it was matched, then each item that needs someone, with
// Fix it to its page. Close yesterday again, for a manager.

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../chat/invoice_match.dart' show InvoiceMatchPage;
import '../chat/invoices_page.dart' show openInvoice;
import '../chat/words.dart' show naira;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/mobile.dart';
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../theme/look.dart';
import 'school_money.dart' show PaymentsPage, ReceiptsPage;
import 'school_tab.dart' show pushSchool, said;
import 'school_words.dart';

class CloseDayPage extends StatelessWidget {
  const CloseDayPage({super.key, required this.auth, this.day});
  final Auth auth;

  /// The day (YYYY-MM-DD); none: the last close.
  final String? day;

  // The open look (docs/spec/mobile-app-look.md, "The open look", "The school").
  @override
  Widget build(BuildContext context) => TkOpen(child: _CloseDayPageOpen(this));
}

class _CloseDayPageOpen extends StatefulWidget {
  const _CloseDayPageOpen(this.page);
  final CloseDayPage page;

  @override
  State<_CloseDayPageOpen> createState() => _CloseDayPageState();
}

class _CloseDayPageState extends State<_CloseDayPageOpen> {
  CloseDayPage get _page => widget.page;
  Map<String, dynamic>? _close;
  bool _none = false;
  bool _busy = false;
  String? _error;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      var day = _page.day;
      if (day == null) {
        final list = maps(mapOf(await _auth.transport.send('GET', '$schoolApi/closes'))?['closes']);
        if (list.isEmpty) {
          if (mounted) setState(() => _none = true);
          return;
        }
        day = str(list.first['day']);
      }
      final r = mapOf(await _auth.transport.send('GET', '$schoolApi/closes/${Uri.encodeComponent(day)}'));
      if (mounted) setState(() => (_close = mapOf(r?['close']), _by = str(r?['ran_by_name']), _none = false, _error = null));
    } on ApiError catch (e) {
      if (mounted) setState(() => e.status == 404 ? _none = true : _error = e.message);
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  /// Who took it: Taskiem, or the person by name.
  String _by = '';

  Future<void> _closeNow() async {
    setState(() => (_busy = true, _error = null));
    try {
      final r = mapOf(await _auth.transport.send('POST', '$schoolApi/close', body: const {}));
      if (!mounted) return;
      setState(() => (_close = mapOf(r?['close']), _by = str(r?['ran_by_name']), _none = false, _busy = false));
      said(context, r?['taken_now'] == true ? 'Yesterday is closed' : 'Yesterday was already closed');
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  /// Fix it: the item's page, here where the app has it.
  void _fix(Map<String, dynamic> item) {
    final path = str(item['path']);
    final Widget? page = path.startsWith('/invoices/match')
        ? InvoiceMatchPage(auth: _auth)
        : path.startsWith('/approvals')
        ? PaymentsPage(auth: _auth, status: 'pending')
        : path.startsWith('/schools/receipts')
        ? ReceiptsPage(auth: _auth, number: Uri.tryParse(path)?.queryParameters['number'])
        : null;
    if (page != null) {
      pushSchool<void>(context, page).then((_) => _load());
      return;
    }
    final inv = RegExp(r'^/invoices/([^/?]+)').firstMatch(path);
    if (inv != null) {
      openInvoice(context, _auth, inv[1]!);
      return;
    }
    said(context, 'Open this on the web: $path');
  }

  @override
  Widget build(BuildContext context) {
    final c = _close;
    final manage = _auth.schoolManage;
    final day = str(c?['day']);
    // The server closes yesterday, whatever day is open: said by its name
    // when that is the day shown.
    final yesterday = dayKey(DateTime.now().toUtc().add(const Duration(hours: 1)).subtract(const Duration(days: 1)));
    final again = day == yesterday ? _weekdays[DateTime.parse(day).weekday - 1] : 'yesterday';
    return TkPageScreen(
      title: c == null ? 'The day’s close' : dayWords(day),
      backLabel: 'Back to School',
      description: 'Each night after midnight Taskiem checks the day’s school money: what came in, how it was matched, and anything that does not add up.',
      onRefresh: _load,
      hero: _none || (c == null && _error != null) ? null : _green(c),
      foot: manage ? TkCta(label: _busy ? 'Closing…' : (c == null ? 'Close yesterday now' : 'Close $again again'), onTap: _busy ? null : _closeNow) : null,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (c == null && !_none && _error == null) const TkLoading(rows: 3, label: 'Loading the close…'),
        if (_none) const TkQuiet('That day has not been closed yet.'),
        if (c != null) ..._body(c),
      ],
    );
  }

  Map<String, dynamic> _sum(String k) => mapOf(_close?[k]) ?? const {};

  /// The green: whether the day reconciles, what came in, and where it came.
  Widget _green(Map<String, dynamic>? c) {
    if (c == null) return const TkMoneyTop(label: 'Came in', kobo: null);
    final ok = c['reconciles'] == true;
    final problems = kobo(c['problems']);
    final (into, desk) = (_sum('into_accounts'), _sum('at_the_desk'));
    return TkMoneyTop(
      label: ok ? 'Reconciles' : 'Does not reconcile',
      labelInk: ok ? TkPine.good : TkPine.late,
      end: problems == 0 ? '' : '$problems ${problems == 1 ? 'problem' : 'problems'}',
      kobo: kobo(_sum('money_in')['kobo']),
      sub: '${_payments(_sum('money_in'))} · taken ${lagosClock(str(c['ran_at']))} by ${_by.isNotEmpty ? _by : (str(c['ran_by']) == 'platform' ? 'Taskiem' : 'a person')}',
      children: [
        TkMoneyShares([
          (color: tkLookOpenPine.limeInk, words: 'Into students’ accounts · ${kobo(into['count'])}', kobo: kobo(into['kobo']), amount: naira(kobo(into['kobo']))),
          (color: tkLookOpenPine.teal, words: 'At the desk · ${kobo(desk['count'])}', kobo: kobo(desk['kobo']), amount: naira(kobo(desk['kobo']))),
        ], whole: true),
      ],
    );
  }

  String _payments(Map<String, dynamic> x) => '${kobo(x['count'])} ${kobo(x['count']) == 1 ? 'payment' : 'payments'}';

  List<Widget> _body(Map<String, dynamic> c) {
    final fix = [
      for (final (k, icon) in const [('unmatched_list', 'b-alert'), ('pending', 'b-person'), ('claims', 'b-query'), ('problem_list', 'b-warn')])
        for (final item in maps(c[k])) (k: k, icon: icon, item: item),
    ];
    return [
      if (fix.isNotEmpty)
        TkSection(
          title: 'To fix',
          inset: 56,
          children: [
            for (final f in fix)
              () {
                final (title, sub) = closeItemWords(f.k, str(f.item['message']), money: f.item['amount_kobo'] != null);
                return TkListRow(
                  title: title,
                  titleLines: 6,
                  sub: sub,
                  subLines: 4,
                  icon: f.icon,
                  amountKobo: f.item['amount_kobo'] == null ? null : kobo(f.item['amount_kobo']),
                  amountSub: f.item['amount_kobo'] == null ? null : 'Fix it',
                  amountSubColor: TkLook.of(context).accent,
                  trailing: f.item['amount_kobo'] == null ? TkInWords(label: 'Fix it', semantics: 'Fix it: $title', size: 15, onTap: () => _fix(f.item)) : null,
                  onTap: () => _fix(f.item),
                );
              }(),
          ],
        ),
      TkSection(
        title: 'How they were matched',
        inset: 56,
        empty: 'Nothing came in that day.',
        children: [
          for (final (k, w, icon) in const [
            ('matched_auto', 'By itself', 'b-bolt'),
            ('matched_person', 'By a person', 'b-person'),
            ('unmatched', 'Not matched', 'b-query'),
            ('recorded_late', 'Recorded late', 'b-clock'),
            ('lookback_found', 'Found by the look-back', 'b-search'),
          ])
            if (kobo(_sum(k)['count']) > 0) TkListRow(title: w, sub: _payments(_sum(k)), icon: icon, amountKobo: kobo(_sum(k)['kobo'])),
        ],
      ),
    ];
  }
}

const _weekdays = ['Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday', 'Sunday'];

/// What needs someone in a day's close (engine/schools/close.go), as a
/// row's name and its line, from the server's one sentence. [money]: the
/// amount is shown at the row's end, so it need not be said twice. A
/// sentence of another shape is shown whole.
(String, String) closeItemWords(String list, String message, {bool money = true}) {
  String up(String w) => w.isEmpty ? w : '${w[0].toUpperCase()}${w.substring(1)}';
  String over(String w) => w.isEmpty ? '' : ' · $w';
  final group = const {'unmatched_list': 'Not matched', 'pending': 'Waits for a second person', 'claims': 'Families say they paid', 'problem_list': 'Does not reconcile'}[list] ?? '';
  final cut = message.indexOf(': ');
  if (cut > 0) return (up(message.substring(0, cut)), '$group${over(message.substring(cut + 2))}');
  if (money) {
    RegExpMatch? m(String p) => RegExp(p).firstMatch(message);
    if (m(r'^₦[\d,.]+ posted for (\S+) \((.+?)\) waits for a second person(.*)$') case final x?) return ('${up(x[2]!)} for ${x[1]}', 'Waits for a second person${x[3]}');
    if (m(r'^(.+?) for (\S+) asked by (.+)$') case final x?) return ('${up(x[1]!)} for ${x[2]}', '$group · asked by ${x[3]}');
    if (m(r'^a discount of ₦[\d,.]+ for (\S+) waits for a second person$') case final x?) return ('Discount for ${x[1]}', group);
    if (m(r'^the family of (\S+) says it paid ₦[\d,.]+ by (.+?) on (.+?); (.+)$') case final x?) return ('The family of ${x[1]} says it paid', 'By ${x[2]} on ${x[3]} · ${x[4]}');
  }
  return (up(message), group);
}
