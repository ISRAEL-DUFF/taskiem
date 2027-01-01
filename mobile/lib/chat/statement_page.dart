// A linked business's statement (web Statement.tsx, lib/statements.ts):
// what they owe us (our open invoices to them) and what we owe them (their
// open bills), each with the terms and the credit limit, oldest due first.
// Both businesses' statements add up to the same numbers.

import 'package:flutter/widgets.dart';

import '../kit/polling.dart';
import '../app/auth.dart';
import '../app/openers.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/page.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'due_when.dart' show atClock;
import 'bills_page.dart' show openBill;
import 'invoices_page.dart' show openInvoice;
import 'money_sheets.dart' show dateLabel;
import 'words.dart' show CardTone, naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';

/// statements.ts termsWords.
String termsWords(int? days) {
  if (days == null) return '';
  if (days == 0) return 'pay at once';
  return days == 1 ? '1 day to pay' : '$days days to pay';
}

/// Opens the statement with a linked business.
Future<void> openStatement(BuildContext context, Auth auth, String link) => Navigator.of(context).push(
  TkRoute<void>(
    pageBuilder: (_, _, _) => StatementPage(auth: auth, link: link),
  ),
);

class StatementPage extends StatelessWidget {
  const StatementPage({super.key, required this.auth, required this.link});
  final Auth auth;
  final String link;

  // 
  @override
  Widget build(BuildContext context) => TkOpen(child: _StatementPageOpen(this));
}

class _StatementPageOpen extends StatefulWidget {
  const _StatementPageOpen(this.page);
  final StatementPage page;

  @override
  State<_StatementPageOpen> createState() => _StatementPageState();
}

class _StatementPageState extends State<_StatementPageOpen> with Polling {
  StatementPage get _page => widget.page;
  Map<String, dynamic>? _st;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 60), _load);
  }

  Future<void> _load() async {
    try {
      final r = (await _page.auth.transport.send('GET', '/v1/links/${Uri.encodeComponent(_page.link)}/statement') as Map).cast<String, dynamic>();
      if (mounted) setState(() => (_st = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  @override
  Widget build(BuildContext context) {
    final st = _st;
    final business = _str(st?['business']);
    final theyOwe = st?['they_owe'] is Map ? (st!['they_owe'] as Map).cast<String, dynamic>() : null;
    final weOwe = st?['we_owe'] is Map ? (st!['we_owe'] as Map).cast<String, dynamic>() : null;
    return TkPageScreen(
      title: st == null ? 'Statement' : 'Statement with $business',
      titleSize: 22,
      backLabel: 'Back to Chats',
      description: 'What is open between your two businesses, oldest due first. Theirs shows the same numbers.',
      onRefresh: _load,
      hero: st == null
          ? (_error == null ? const TkMoneyTop(label: 'Loading the statement…', kobo: null) : null)
          : theyOwe != null && !_quiet(theyOwe)
          ? _hero(theyOwe, 'They owe you', 'invoice')
          : weOwe != null && !_quiet(weOwe)
          ? _hero(weOwe, 'You owe them', 'bill')
          : null,
      action: Openers.conversation == null
          ? null
          : TkHeadButton(
              icon: 'b-chat',
              label: 'Chat with ${business.isEmpty ? 'them' : business}',
              onTap: () {
                if (!Openers.conversation!(context, _page.link)) showTkToast(context, 'Their conversation could not be found.', error: true);
              },
            ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (st == null && _error == null) const TkSkeleton(rows: 3, label: 'Loading the statement…'),
        if (st != null && theyOwe == null && weOwe == null) TkEmpty(icon: 'invoices', title: 'Nothing is open between you and ${business.replaceFirst(RegExp(r'\.$'), '')}.'),
        // The page's one figure on top: what they owe, or what you owe when
        // nothing is open from them; the other side as rows.
        if (theyOwe != null) ..._side(theyOwe, 'They owe you', 'Your invoices to them', 'invoice', top: true),
        if (weOwe != null) ..._side(weOwe, 'You owe them', 'Their bills to you', 'bill', top: theyOwe == null || _quiet(theyOwe)),
        if (theyOwe != null && weOwe == null) const TkQuiet('Nothing open from them to you.'),
      ],
    );
  }

  static bool _quiet(Map<String, dynamic> side) => _int(side['owed_kobo']) == 0 && _maps(side['documents']).isEmpty;

  /// What makes a side up: what is owed, how much is past its day, the days
  /// to pay, the oldest due, the credit and what is left of it.
  ({int owed, int? limit, int? left, bool over, String oldest, String overdue, String terms}) _figures(Map<String, dynamic> side) {
    final left = side['available_kobo'] == null ? null : _int(side['available_kobo']);
    return (
      owed: _int(side['owed_kobo']),
      limit: side['credit_limit_kobo'] == null || _int(side['credit_limit_kobo']) <= 0 ? null : _int(side['credit_limit_kobo']),
      left: left,
      over: left != null && left < 0,
      oldest: _str(side['oldest_due']).isEmpty ? '' : 'oldest due ${dateLabel(_str(side['oldest_due']))}',
      overdue: _int(side['overdue_kobo']) > 0 ? 'Overdue ${naira(_int(side['overdue_kobo']))}' : '',
      terms: side['terms_days'] == null ? '' : termsWords(_int(side['terms_days'])),
    );
  }

  /// The page's one figure, on its green: what they owe, or what you owe
  /// when nothing is open from them, with how much of the credit is used.
  Widget _hero(Map<String, dynamic> side, String title, String kind) {
    final f = _figures(side);
    final limit = f.limit;
    final used = limit == null ? 0 : limit - (f.left ?? limit);
    final whose = kind == 'invoice' ? 'their' : 'your';
    return TkMoneyTop(
      label: title,
      end: f.oldest,
      kobo: f.owed,
      sub: f.terms,
      subLate: f.overdue,
      lateFirst: true,
      semanticsLabel: '$title: ${naira(f.owed)}',
      children: [
        if (limit != null) ...[
          const SizedBox(height: 16),
          TkProgress((used / limit).clamp(0.0, 1.0), color: f.over ? tkLookOpenPine.redInk : tkLookOpenPine.limeInk, semanticsLabel: 'Credit used'),
          const SizedBox(height: 9),
          Text(
            used >= limit ? 'All of $whose ${naira(limit)} credit is used' : '${naira(used < 0 ? 0 : used)} of $whose ${naira(limit)} credit is used',
            style: tkText(size: 14.5, lineHeight: 1.4, color: TkPine.soft),
          ),
        ],
      ],
    );
  }

  List<Widget> _side(Map<String, dynamic> side, String title, String docsTitle, String kind, {required bool top}) {
    final t = TkTheme.tokens(context);
    final f = _figures(side);
    final docs = _maps(side['documents']);
    // The page's one figure is on the green; the credit is two figures side
    // by side; the other side's total at the end of its heading. A side with
    // nothing open is one quiet line.
    final credit = f.limit == null
        ? null
        : TkTwoFigures([
            (words: 'Credit limit', figure: naira(f.limit!), line: '', late: false),
            (words: 'Left to use', figure: naira(f.left == null || f.over ? 0 : f.left!), line: f.over ? 'Over the limit' : '', late: true),
          ]);
    if (_quiet(side)) {
      // The credit is still said, so a buyer who has paid it all sees its limit.
      return [
        if (credit != null) TkSection(title: kind == 'invoice' ? 'Their credit with you' : 'Your credit with them', lead: Padding(padding: const EdgeInsets.only(top: 4), child: credit)),
        TkQuiet(kind == 'invoice' ? 'Nothing open from you to them.' : 'Nothing open from them to you.'),
      ];
    }
    final how = [f.terms, f.oldest].where((s) => s.isNotEmpty).join(' · ');
    return [
      if (top && credit != null) TkSection(title: 'Credit', lead: Padding(padding: const EdgeInsets.only(top: 4), child: credit)),
      TkSection(
        title: top ? docsTitle : title,
        trailing: top
            ? null
            : Padding(
                padding: const EdgeInsets.only(left: 10, right: 4),
                child: ConstrainedBox(
                  // Whole, and the heading keeps its room (billions, large text).
                  constraints: BoxConstraints(maxWidth: MediaQuery.sizeOf(context).width * 0.45),
                  child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerRight, child: Text(naira(f.owed), maxLines: 1, style: tkOpenFigure(size: 22, color: t.text))),
                ),
              ),
        lead: top
            ? null
            : Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  TkQuiet(docsTitle),
                  if (f.overdue.isNotEmpty || how.isNotEmpty)
                    tkOnLine(
                      Text.rich(
                        TextSpan(
                          children: [
                            if (f.overdue.isNotEmpty) TextSpan(text: f.overdue, style: tkStandOut(TkLook.of(context).orangeInk)),
                            TextSpan(text: '${f.overdue.isEmpty || how.isEmpty ? '' : ' · '}$how'),
                          ],
                        ),
                        style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
                      ),
                    ),
                  if (credit != null) ...[const SizedBox(height: 14), credit],
                ],
              ),
        inset: 56,
        empty: 'None open.',
        children: [
          for (final d in docs) _doc(d, kind),
        ],
      ),
    ];
  }

  /// One invoice or bill still open: what is left of it, when it is due
  /// under the amount, Overdue as its state. With large text, those stand
  /// under its number, so none of it is broken across lines.
  Widget _doc(Map<String, dynamic> d, String kind) {
    final t = TkTheme.tokens(context);
    final large = MediaQuery.textScalerOf(context).scale(10) >= 14;
    final due = _str(d['due_on']).isNotEmpty ? 'Due ${dateLabel(_str(d['due_on']))}${atClock(d['due_time'])}' : 'No due date';
    final late = d['overdue'] == true;
    return TkListRow(
      title: _str(d['reference']),
      icon: 'b-receipt',
      subLines: 3,
      sub: [
        if (_int(d['paid_kobo']) > 0) '${naira(_int(d['paid_kobo']))} of ${naira(_int(d['total_kobo']))} paid',
        if (d['disputed'] == true) 'queried',
      ].join(' · '),
      amountKobo: large ? null : _int(d['due_kobo']),
      amountSub: large ? null : due,
      status: late && !large ? 'Overdue' : null,
      statusTone: CardTone.warn,
      under: large
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(naira(_int(d['due_kobo'])), style: tkOpenAmount(size: 16, color: t.text)),
                Text.rich(
                  TextSpan(text: due, children: [if (late) TextSpan(text: ' · Overdue', style: tkStandOut(TkLook.of(context).orangeInk))]),
                  style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
                ),
              ],
            )
          : null,
      onTap: () async {
        await (kind == 'invoice' ? openInvoice(context, _page.auth, _str(d['id'])) : openBill(context, _page.auth, _str(d['reference'])));
        // Paid or changed there: the statement read again.
        await _load();
      },
    );
  }
}
