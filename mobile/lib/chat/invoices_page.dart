// Invoices (web Invoices.tsx, lib/invoices.ts): what customers are asked to
// pay, newest first; one invoice with what is due, its lines, amendments,
// details, customer and payments (each undone after yes), sent or voided,
// its page shared from the phone; a new invoice and a draft changed; the
// invoice settings and credit terms. Each invoice is marked paid only by
// the payments counted towards it.

import 'dart:math' show max;
import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../app/lock.dart' show stepOut;
import '../app/auth.dart';
import '../app/pages.dart';
import '../app/links.dart';
import '../kit/forms.dart' show TkSwitch, TkSwitchRow, errorWords, groupNaira, nairaKobo;
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/open_pages.dart' show TkShowMore;
import '../kit/round_actions.dart';
import '../kit/boxes.dart' show TkBoxesWait;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/modal.dart';
import '../kit/page.dart';
import '../kit/polling.dart';
import '../kit/sheet.dart' show TkCta, TkGhostButton, TkKitField, TkLines, TkPickBox, TkSheet;
import '../kit/sure.dart' show TkEvenText;
import '../kit/look.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/time_wheel.dart' show clockWords;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'attachments.dart' show handOffFile;
import 'doc_thread.dart' show DocThread;
import 'due_when.dart' show DueByChips, DueRow, dueLong, dueShort, dueTimeFirst, pickClock, pickDue;
import 'groups.dart' show askSure;
import '../voice/voice_notes.dart' show VoiceAboutPage;
import 'claims.dart' show claimHowWords, openConfirmClaim, openDeclineClaim;
import 'invoice_bank.dart' show BankAccountChange, bankAccountLine, bankAccountOf, bankAccountPath, openBankAccountSheet, ownBankPaymentWords, paidIntoOwnBank;
import 'invoice_match.dart' show CustomerMatching, InvoiceMatchPage, groupSuggestions, suggestionsPath;
import 'money_sheets.dart' show InvoiceActions, invoiceActions, invoicePath, invoiceStatus, owing;
import 'product_form.dart' show SaveKey, formKey;
import 'saved_fill.dart' show SavedButton, pickSaved, pickSavedDate;
import 'storefront_orders_page.dart' show isMasked;
import 'words.dart' show CardTone, naira;
import '../kit/mobile.dart';
import '../kit/icon.dart';
import '../kit/tap_area.dart';
import 'order_sheet.dart' show QtyStepper;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int _int(Object? v) => (v as num?)?.toInt() ?? 0;
String _str(Object? v) => v as String? ?? '';
Map<String, dynamic> _map(Object? v) => (v as Map?)?.cast<String, dynamic>() ?? const {};

Future<void> _push(BuildContext context, Widget page) => Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => page));

/// Opens one invoice (its id or number) on its own screen.
Future<void> openInvoice(BuildContext context, Auth auth, String id) => _push(context, InvoicePage(auth: auth, id: id));

/// Opens Invoices.
Future<void> openInvoices(BuildContext context, Auth auth) => _push(context, InvoicesPage(auth: auth));

/// invoices.ts INVOICE_FILTERS: "" is all; credit, the notebook debts. In
/// the app those owed come first (docs/spec/mobile-app-look.md).
const invoiceFilters = [
  ('', 'All'),
  ('sent', 'Sent'),
  ('part_paid', 'Part-paid'),
  ('overdue', 'Overdue'),
  ('paid', 'Paid'),
  ('draft', 'Draft'),
  ('recorded', 'Recorded'),
  ('credit', 'Notebook debts'),
  ('void', 'Void'),
];

const _mon = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// Today, for the year [shortDay] leaves out (tests set a day).
@visibleForTesting
DateTime Function() shortDayToday = DateTime.now;

/// A date short, as a phone says it: "12 Nov", with the year only when it
/// is not this one.
String shortDay(String ymd, [DateTime? now]) {
  final d = DateTime.tryParse('${ymd.length >= 10 ? ymd.substring(0, 10) : ymd}T00:00:00Z');
  if (d == null) return '';
  final year = (now ?? shortDayToday()).toUtc().add(const Duration(hours: 1)).year;
  return '${d.day} ${_mon[d.month - 1]}${d.year == year ? '' : ' ${d.year}'}';
}

/// invoices.ts invoicesPath, as the query.
Map<String, String> invoicesQuery(String status) => status == 'credit' ? {'kind': 'credit'} : (status.isEmpty ? const {} : {'status': status});

/// invoices.ts invoiceHero: the figure that matters for its status.
({String label, int kobo, String sub, double paid}) invoiceHero(Map<String, dynamic> x) {
  final total = _int(x['total_kobo']), paidKobo = _int(x['paid_kobo']), due = _int(x['due_kobo']);
  final paid = total > 0 ? (paidKobo / total).clamp(0.0, 1.0) : 0.0;
  return switch (x['status']) {
    'draft' => (label: 'To ask for', kobo: total, sub: 'Not sent yet', paid: paid),
    'void' => (label: 'Void', kobo: total, sub: paidKobo > 0 ? '${naira(paidKobo)} was paid before it was voided' : 'It takes no payment', paid: paid),
    'paid' => (label: 'Paid in full', kobo: total, sub: 'Nothing left to pay', paid: 1.0),
    _ => (label: x['status'] == 'overdue' ? 'Overdue' : 'Still due', kobo: due, sub: 'of ${naira(total)} · ${naira(paidKobo)} paid', paid: paid),
  };
}

/// invoices.ts sentLines: what Send did, in words.
List<String> sentLines(Map<String, dynamic> s) {
  final q = ((s['queued'] as List?) ?? const []).whereType<String>().toList();
  final by = [if (q.contains('sms')) 'SMS', if (q.contains('email')) 'email', if (q.contains('whatsapp')) 'WhatsApp', if (q.contains('telegram')) 'Telegram'];
  final to = _map(_map(s['invoice'])['customer']);
  return [
    if (by.isNotEmpty)
      'Sent by ${by.length > 1 ? '${by.sublist(0, by.length - 1).join(', ')} and ${by.last}' : by.first}.'
    else if (_str(to['key']).startsWith('link:'))
      'Sent: it is in their Bills on Taskiem.'
    else if (s['sms_over_allowance'] == true)
      'Nothing was sent.'
    else if (_str(to['phone']).isNotEmpty || _str(to['email']).isNotEmpty)
      'Nothing was sent: the customer has had many messages this hour. Send it again later.'
    else
      'Nothing was sent: the customer has no phone number or email we can use.',
    if (s['sms_over_allowance'] == true) 'SMS not sent: plan allowance used.',
    if (_int(s['credit_kobo']) > 0) '${naira(_int(s['credit_kobo']))} of the customer’s credit counts towards it.',
  ];
}

/// invoices.ts lineNote.
String lineNote(Map<String, dynamic> l) => [
  if (_str(l['pass_through_for']).isNotEmpty) 'Collected on behalf of ${l['pass_through_for']}.',
  if ((l['amendment'] == true || _str(l['amendment']).isNotEmpty) && _str(l['kind']).isEmpty) 'Added after the invoice was sent.',
  if (_str(l['reason']).isNotEmpty) _str(l['reason']),
].join(' ');

/// invoices.ts voidProblem.
String? voidProblem(String reason) {
  if (reason.trim().isEmpty) return 'Say why it is void. The reason is for you and your staff.';
  if (reason.trim().length > 300) return 'The reason is at most 300 characters.';
  return null;
}

/// invoices.ts removableLines: the items a removal may take out.
List<({int index, String label})> removableLines(Map<String, dynamic> x) {
  final gone = {
    for (final a in _maps(x['amendments']))
      if (a['removes'] is num) (a['removes'] as num).toInt(),
  };
  final lines = _maps(x['lines']);
  return [
    for (var i = 0; i < lines.length; i++)
      if (_str(lines[i]['kind']).isEmpty && _int(lines[i]['unit_kobo']) > 0 && !gone.contains(i))
        (index: i, label: '${_str(lines[i]['description'])} (${naira(((lines[i]['quantity'] as num? ?? 1) * _int(lines[i]['unit_kobo'])).round())})'),
  ];
}

/// invoices.ts amendmentProblem.
String? amendmentProblem({required String kind, required String amount, required String description, required String line, required String reason}) {
  if (reason.trim().isEmpty) return 'Say why the invoice is amended. The customer’s page shows the reason.';
  if (reason.trim().length > 300) return 'The reason is at most 300 characters.';
  if (kind == 'remove') return line.isEmpty ? 'Choose the item to take out.' : null;
  final k = nairaKobo(amount);
  if (k == null || k < 100) return 'Give the amount, at least ₦1.';
  if (kind == 'add' && description.trim().isEmpty) return 'Say what the added line is for.';
  return null;
}

/// invoices.ts paymentRows: each payment, and its undoing when undone.
List<({Map<String, dynamic> payment, Map<String, dynamic>? undoneBy})> paymentRows(List<Map<String, dynamic>> list) {
  final undoings = {
    for (final p in list)
      if (_str(p['undoes']).isNotEmpty) _str(p['undoes']): p,
  };
  return [
    for (final p in list)
      if (_str(p['undoes']).isEmpty)
        (
          payment: p,
          undoneBy:
              undoings[_str(p['id'])] ??
              (_str(p['undone_by']).isNotEmpty ? (list.where((x) => x['id'] == p['undone_by']).firstOrNull ?? {'id': p['undone_by']}) : null),
        ),
  ];
}

/// invoices.ts howMatched.
String howMatched(String how, String by) => switch (how) {
  'exact' => 'Paid into the account Taskiem gave',
  'suggested' => by.isNotEmpty ? 'Suggested, confirmed by $by' : 'Suggested, then confirmed',
  'suggested_auto' => 'Matched automatically',
  'manual' => 'Matched by hand',
  _ => how.replaceAll('_', ' '),
};

/// A payment as its row says it (invoices-and-money-log.md §6.10): how
/// and who paid ("Transfer from Xenos cloud"), never its raw reference.
String paymentHowLine(Map<String, dynamic> p) {
  final payer = _str(p['payer']);
  final from = payer.isEmpty ? '' : ' from $payer';
  return switch (_str(p['method'])) {
    'transfer' => 'Transfer$from',
    'cash' => 'Cash$from',
    'wallet' => 'Taskiem wallet$from',
    'card' => 'Card$from',
    'credit' => 'From their credit',
    'other' => 'Paid another way$from',
    _ => 'Payment$from',
  };
}

/// Who counted a payment, by name, and how: "Confirmed by Ada" (a payment
/// they said they made, confirmed), "Matched by Ada"; never a member's id.
String paymentWhoLine(Map<String, dynamic> p) {
  final name = _str(p['by_name']);
  if (p['claimed'] == true) return name.isEmpty ? 'Confirmed' : 'Confirmed by $name';
  return switch (_str(p['how'])) {
    'manual' => name.isEmpty ? 'Matched by hand' : 'Matched by $name',
    'suggested' => name.isEmpty ? 'Suggested, then confirmed' : 'Suggested, confirmed by $name',
    final how => howMatched(how, ''),
  };
}

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// ui.tsx fmtTime, in Lagos: "12 Nov 2026, 14:05".
String fmtTime(String iso) {
  final t = DateTime.tryParse(iso);
  if (t == null) return '';
  final l = t.toUtc().add(const Duration(hours: 1));
  return '${l.day} ${_months[l.month - 1]} ${l.year}, ${l.hour.toString().padLeft(2, '0')}:${l.minute.toString().padLeft(2, '0')}';
}

/// An invoice's status in the accents of the pages away from the chat:
/// overdue red, part-paid orange, sent blue, paid lime; draft and void
/// grey (null).
({Color fill, Color ink})? invoiceAccent(TkLook look, String status) => switch (status) {
  'overdue' => (fill: look.red, ink: look.redInk),
  'part_paid' || 'awaiting_payment' => (fill: look.orange, ink: look.orangeInk),
  'sent' || 'recorded' => (fill: look.blue, ink: look.blueInk),
  'paid' => (fill: look.lime, ink: look.limeInk),
  _ => null,
};

CardTone _tone(String status) => switch (status) {
  'paid' => CardTone.lime,
  'overdue' || 'part_paid' || 'awaiting_payment' => CardTone.warn,
  _ => CardTone.plain,
};

// --- the list ---

/// Invoices: newest first, by status, read again while seen.
class InvoicesPage extends StatelessWidget {
  const InvoicesPage({super.key, required this.auth, this.backLabel = 'Back'});
  final Auth auth;

  /// "Back to Money": the head's link says where it goes back to.
  final String backLabel;

  // The open look (docs/spec/mobile-app-look.md): the page is under it,
  // whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _InvoicesPageOpen(this));
}

class _InvoicesPageOpen extends StatefulWidget {
  const _InvoicesPageOpen(this.page);
  final InvoicesPage page;

  @override
  State<_InvoicesPageOpen> createState() => _InvoicesPageState();
}

class _InvoicesPageState extends State<_InvoicesPageOpen> with Polling {
  InvoicesPage get _page => widget.page;
  List<Map<String, dynamic>>? _list;
  String? _error;
  String _status = '';
  int _asked = 0;
  int _waiting = 0;

  /// Every invoice, whatever the filter: the green's figures, from a server
  /// that does not say them.
  List<Map<String, dynamic>>? _all;

  /// What is owed over every invoice, as the server says it: a page holds
  /// the newest alone.
  Map<String, dynamic>? _owed;

  /// Show more: how many rows are wanted, and whether there are more.
  int _want = 1;
  bool _more = false;
  bool _paging = false;

  @override
  void initState() {
    super.initState();
    _load();
    startPolling(const Duration(seconds: 30), _load);
  }

  /// Reads the list again; [figures] false for a filter just picked, whose
  /// figures on the green are as they were.
  Future<void> _load({bool figures = true}) async {
    final asked = ++_asked;
    // None read yet (a filter picked before the first answer): read them.
    if (_owed == null && _status.isNotEmpty && (figures || _all == null)) {
      try {
        final r = (await _page.auth.transport.send('GET', '/v1/invoices') as Map).cast<String, dynamic>();
        if (mounted && asked == _asked) setState(() => _all = _maps(r['invoices']));
      } on Object {
        // The figures stay as they were.
      }
      if (!mounted || asked != _asked) return;
    }
    try {
      final r = await readPages(_page.auth.transport, '/v1/invoices', 'invoices', query: invoicesQuery(_status), want: _want);
      if (mounted && asked == _asked) {
        setState(() {
          _list = r.rows;
          _more = r.next != null;
          _all = _status.isEmpty ? r.rows : _all;
          _owed = (r.first['owed'] as Map?)?.cast<String, dynamic>() ?? _owed;
          _error = null;
        });
      }
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
    try {
      // How many payments wait (a refusal leaves the button without one).
      final r = (await _page.auth.transport.send('GET', suggestionsPath) as Map).cast<String, dynamic>();
      if (mounted) setState(() => _waiting = groupSuggestions(_maps(r['suggestions'])).length);
    } on Object {
      // No number, then.
    }
  }

  Future<void> _showMore() async {
    if (_paging) return;
    setState(() => (_paging = true, _want = (_list?.length ?? 0) + 1));
    await _load(figures: false);
    if (mounted) setState(() => _paging = false);
  }

  /// What customers still owe, across every invoice, and what of it is
  /// overdue; null until it is read.
  ({int count, int due, int late, int overdue})? get _figures {
    final said = _owed;
    if (said != null) return (count: _int(said['invoices']), due: _int(said['due_kobo']), late: _int(said['overdue']), overdue: _int(said['overdue_kobo']));
    final all = _all;
    if (all == null) return null;
    final owed = all.where(owing).toList();
    final late = owed.where((x) => x['status'] == 'overdue').toList();
    int sum(List<Map<String, dynamic>> xs) => xs.fold(0, (n, x) => n + _int(x['due_kobo']));
    return (count: owed.length, due: sum(owed), late: late.length, overdue: sum(late));
  }

  /// On the page's green: what customers still owe, and how much of it is
  /// past its day.
  Widget _hero() {
    final f = _figures;
    final read = f != null;
    final (due, overdue) = (f?.due ?? 0, f?.overdue ?? 0);
    return TkMoneyTop(
      label: 'Still due',
      end: read ? '${f.count} ${f.count == 1 ? 'invoice' : 'invoices'}' : '',
      kobo: read ? due : null,
      semanticsLabel: read ? 'Still due: ${naira(due)}' : 'Still due',
      children: [
        TkMoneyShares([
          (color: tkLookOpenPine.limeInk, words: 'Not due yet', kobo: due - overdue, amount: naira(due - overdue)),
          (color: TkPine.late, words: 'Overdue', kobo: overdue, amount: naira(overdue)),
        ]),
      ],
    );
  }

  Future<void> _new() async {
    await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => InvoiceEditorPage(auth: _page.auth)));
    await _load();
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final list = _list;
    final manage = _page.auth.can('invoice.manage');
    final all = _status.isEmpty;
    final figures = _figures;
    Widget row(Map<String, dynamic> x) {
      final c = _map(x['customer']);
      final name = _str(c['name']).isNotEmpty ? _str(c['name']) : (_str(c['phone']).isNotEmpty ? _str(c['phone']) : _str(c['email']));
      final st = invoiceStatus(_str(x['status']));
      final part = x['status'] != 'void' && x['status'] != 'paid' && _int(x['due_kobo']) != _int(x['total_kobo']);
      return TkListRow(
        title: name.isEmpty ? '—' : name,
        titleLines: 3,
        letters: name.isEmpty ? '?' : name,
        sub: [
          '${x['number']}',
          if (part) '${naira(_int(x['due_kobo']))} still due' else if (_str(x['due_on']).isNotEmpty) 'due ${dueShort(x['due_on'], x['due_time'], DateTime.now())}',
        ].join(' · '),
        amountKobo: _int(x['total_kobo']),
        status: st.label,
        statusTone: _tone(_str(x['status'])),
        statusAccent: _accent(look, _str(x['status'])),
        onTap: () async {
          await Navigator.of(context).push(
            TkRoute<void>(pageBuilder: (_, _, _) => InvoicePage(auth: _page.auth, id: _str(x['number']), backLabel: 'Back to Invoices')),
          );
          await _load();
        },
      );
    }

    // On All, the invoices by what they wait for; a filter, as they come.
    final groups = !all || list == null
        ? [('', list ?? const <Map<String, dynamic>>[])]
        : [
            ('Overdue', list.where((x) => x['status'] == 'overdue').toList()),
            ('Waiting for payment', list.where((x) => const {'sent', 'part_paid', 'recorded', 'awaiting_payment'}.contains(x['status'])).toList()),
            ('Drafts', list.where((x) => x['status'] == 'draft').toList()),
            ('Paid', list.where((x) => x['status'] == 'paid').toList()),
            ('Void', list.where((x) => x['status'] == 'void').toList()),
            ('Other', list.where((x) => !const {'overdue', 'sent', 'part_paid', 'recorded', 'awaiting_payment', 'draft', 'paid', 'void'}.contains(x['status'])).toList()),
          ];
    return TkPageScreen(
      title: 'Invoices',
      titleSize: 30,
      backLabel: _page.backLabel,
      description: 'What you ask your customers to pay, newest first. Each one is marked paid only by the payments counted towards it.',
      onRefresh: _load,
      hero: figures != null && figures.count == 0 ? null : _hero(),
      action: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          TkHeadButton(icon: 'b-gear', label: 'Invoice settings', onTap: () => _push(context, InvoiceSettingsPage(auth: _page.auth))),
          if (manage) TkHeadButton(icon: 'b-plus', label: 'New invoice', onTap: _new),
        ],
      ),
      children: [
        if (_waiting > 0)
          TkListRow(
            title: _waiting == 1 ? '1 payment to match' : '$_waiting payments to match',
            titleLines: 2,
            sub: 'Money in with no invoice yet',
            icon: 'b-cash',
            merge: false,
            trailing: TkSmallButton(
              label: 'Match',
              primary: true,
              roomy: true,
              semantics: 'To match: $_waiting ${_waiting == 1 ? 'payment waiting' : 'payments waiting'}',
              onPressed: () async {
                await Navigator.of(context).push(TkRoute<void>(pageBuilder: (_, _, _) => InvoiceMatchPage(auth: _page.auth)));
                await _load();
              },
            ),
          ),
        TkWide(
          child: TkChips<String>(
            label: 'Show',
            chips: invoiceFilters,
            on: _status,
            onPick: (pick) async {
              if (pick == _status) return;
              setState(() => (_status = pick, _list = null, _want = 1, _more = false));
              await _load(figures: false);
            },
          ),
        ),
        if (_error != null) TkErrorBox(_error!),
        if (list == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading invoices…'),
        if (list != null && list.isEmpty)
          TkEmpty(
            icon: 'invoices',
            title: _status.isNotEmpty ? 'No invoices with this status.' : 'No invoices yet',
            line: _status.isNotEmpty ? null : 'Make one, send it to your customer by SMS and email, and see it marked paid as the money comes in.',
            action: _status.isEmpty && manage ? TkSmallButton(label: 'New invoice', primary: true, onPressed: _new) : null,
          ),
        for (final (title, rows) in groups)
          if (rows.isNotEmpty)
            TkSection(
              title: title.isEmpty ? null : title,
              // Those further down the list too.
              count: title == 'Overdue' ? max(rows.length, figures?.late ?? 0) : null,
              children: [for (final x in rows) row(x)],
            ),
        if (list != null && _more) TkShowMore(label: _paging ? 'Loading…' : 'Show more', semantics: 'Show more invoices', onTap: _paging ? null : _showMore),
      ],
    );
  }
}

// --- one invoice ---

/// A state's colour in the open look: red overdue, amber part paid, green
/// paid; the rest is quiet.
({Color fill, Color ink})? _accent(TkLook look, String status) => const {'sent', 'recorded'}.contains(status) ? null : invoiceAccent(look, status);

/// One invoice: what is due, what it is for, its details, its customer and
/// its payments; sent, voided, amended.
class InvoicePage extends StatelessWidget {
  const InvoicePage({super.key, required this.auth, required this.id, this.backLabel = 'Back', this.sent, this.follow = true});
  final Auth auth;
  final String id;
  final String backLabel;

  /// What Send answered, when it was sent just now (from the editor).
  final Map<String, dynamic>? sent;
  final bool follow;

  // The open look (docs/spec/mobile-app-look.md): the page is under it,
  // whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _InvoicePageOpen(this));
}

class _InvoicePageOpen extends StatefulWidget {
  const _InvoicePageOpen(this.page);
  final InvoicePage page;

  @override
  State<_InvoicePageOpen> createState() => _InvoicePageState();
}

class _InvoicePageState extends State<_InvoicePageOpen> with Polling {
  InvoicePage get _page => widget.page;
  Map<String, dynamic>? _view;
  String? _error;
  late Map<String, dynamic>? _sent = _page.sent;
  String _sendKey = formKey();
  Map<String, dynamic>? _revealed;
  bool _busy = false;
  String? _actError;
  Map<String, Map<String, dynamic>> _receipts = const {};
  List<Map<String, dynamic>> _claims = const [];
  String? _undoError;

  /// What the last amendment did: made, or waiting for a second person.
  String? _amended;
  int _asked = 0;

  /// The business's own bank account, read once a payment was paid into
  /// it from a customer's wallet (its row says "Into GTBank ••6789").
  Map<String, dynamic>? _ownBank;
  bool _ownBankRead = false;

  Auth get _auth => _page.auth;

  @override
  void initState() {
    super.initState();
    _load();
    if (_page.follow) startPolling(const Duration(seconds: 30), _load);
  }

  Future<void> _load() async {
    final asked = ++_asked;
    try {
      final r = (await _auth.transport.send('GET', invoicePath(_page.id)) as Map).cast<String, dynamic>();
      if (mounted && asked == _asked) setState(() => (_view = r, _error = null));
      final x = _map(r['invoice']);
      // What they say they paid outside Taskiem, to confirm (invoices-and-
      // money-log.md §6.10).
      if (x['status'] != 'draft') {
        try {
          final cl = (await _auth.transport.send('GET', invoicePath(_str(x['id']), '/claims')) as Map).cast<String, dynamic>();
          if (mounted && asked == _asked) setState(() => _claims = _maps(cl['claims']));
        } on Object {
          // The invoice shows without them.
        }
      }
      // Paid from a customer's wallet into the business's own bank account:
      // which account, for its row (docs/spec/invoice-bank-account.md).
      if (!_ownBankRead && _maps(x['payments']).any(paidIntoOwnBank)) {
        _ownBankRead = true;
        try {
          final b = bankAccountOf(await _auth.transport.send('GET', bankAccountPath));
          if (mounted) setState(() => _ownBank = b);
        } on Object {
          // The row says "Into your bank account".
        }
      }
      // A school's receipts for the payments counted (docs/schools.md#receipts).
      if (_auth.me?.schools == true && x['status'] != 'draft') {
        try {
          final rc = (await _auth.transport.send('GET', '/v1/schools/receipts', query: {'invoice': _str(x['id'])}) as Map).cast<String, dynamic>();
          if (mounted && asked == _asked) setState(() => _receipts = {for (final rr in _maps(rc['receipts'])) _str(rr['part_id']): rr});
        } on Object {
          // The payments show without their receipts.
        }
      }
    } on Object catch (e) {
      if (mounted && asked == _asked) setState(() => _error = errorWords(e));
    }
  }

  /// The invoice's PDF, handed to the phone to open or keep: masked as the
  /// card is, the customer's details in full once they were shown (the
  /// same rule, and audit, as the web).
  Future<void> _invoicePdf(Map<String, dynamic> x) async {
    try {
      final path = '/v1/invoices/${Uri.encodeComponent(_str(x['id']))}/pdf${_revealed != null ? '?reveal=true' : ''}';
      final bytes = await _auth.transport.bytes(path);
      await handOffFile(Uint8List.fromList(bytes), '${_str(x['number'])}.pdf', 'application/pdf', null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// A receipt's PDF, handed to the phone to open or keep.
  Future<void> _receiptPdf(Map<String, dynamic> rc) async {
    try {
      final bytes = await _auth.transport.bytes('/v1/schools/receipts/${Uri.encodeComponent(_str(rc['id']))}/pdf');
      await handOffFile(Uint8List.fromList(bytes), 'receipt-${rc['number']}.pdf', 'application/pdf', null);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// An action, its failure said where it was pressed ([fail]: its card),
  /// else under the buttons at the top.
  Future<void> _run(Future<void> Function() f, String done, {void Function(String? words)? fail}) async {
    final said = fail ?? (String? w) => _actError = w;
    setState(() {
      _busy = true;
      said(null);
    });
    try {
      await f();
      if (mounted && done.isNotEmpty) showTkToast(context, done);
      await _load();
    } on Object catch (e) {
      if (mounted) setState(() => said(errorWords(e)));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _send(Map<String, dynamic> x) => _run(() async {
    final r = (await _auth.transport.send('POST', invoicePath(_str(x['id']), '/send'), body: const {}, headers: {'Idempotency-Key': _sendKey}) as Map)
        .cast<String, dynamic>();
    if (mounted) setState(() => (_sent = r, _sendKey = formKey()));
  }, 'Invoice sent');

  /// invoices.ts SEND_AGAIN_NOTE.
  static const sendAgainNote = 'They get another message about it, with what is left to pay.';

  /// Send again: they get another message, so it is asked first.
  Future<void> _sendAgain(Map<String, dynamic> x) async {
    if (_busy) return;
    if (!await askSure(context, title: 'Send ${_str(x['number'])} again?', body: sendAgainNote, ok: 'Send again', icon: 'b-receipt') || !mounted) return;
    await _send(x);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final x = _view == null ? null : _map(_view!['invoice']);
    final may = x == null ? null : invoiceActions(_str(x['status']), _auth.can);
    final link = _str(_sent?['link']);
    // Nothing to ask for any more: its top is a receipt's, not the green.
    final over = x != null && const {'paid', 'void'}.contains(x['status']);
    return TkPageScreen(
      title: x == null ? _page.id : _str(x['number']),
      titleSize: 22,
      backLabel: _page.backLabel,
      description: 'A sent invoice is not edited: it is amended, with a reason, and each amendment shows as its own line to the customer. The total never goes below what was paid; a paid invoice whose total rises is part-paid again.',
      onRefresh: _load,
      menu: [
        if (may?.edit == true) ('Edit', () => _edit(x!)),
        if (may?.voids == true) ('Void', () => _void(x!)),
      ],
      action: link.isEmpty
          ? null
          : TkHeadButton(
              icon: 'b-share',
              label: 'Share its page',
              onTap: () => stepOut(() => SharePlus.instance.share(ShareParams(text: link, subject: 'Invoice ${x?['number'] ?? _page.id}'))),
            ),
      hero: x == null || over ? null : _hero(x, may!, link),
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (x == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the invoice…'),
        if (over) _receipt(x, link),
        if (x != null) ..._invoice(t, x),
      ],
    );
  }

  Future<void> _edit(Map<String, dynamic> x) async {
    final out = await Navigator.of(context).push<({Map<String, dynamic>? sent})>(
      TkRoute(pageBuilder: (_, _, _) => InvoiceEditorPage(auth: _auth, existing: x)),
    );
    if (out?.sent != null && mounted) setState(() => _sent = out!.sent);
    await _load();
  }

  /// Void asks why in a sheet: the reason is the business's own.
  Future<void> _void(Map<String, dynamic> x) async {
    final done = await showTkOpenSheet<bool>(
      context,
      (_) => _VoidSheet(
        number: _str(x['number']),
        due: _int(x['due_kobo']),
        paid: _int(x['paid_kobo']),
        sent: _str(x['sent_at']).isNotEmpty,
        onVoid: (reason) => _auth.transport.send('POST', invoicePath(_str(x['id']), '/void'), body: {'reason': reason}),
      ),
    );
    if (done != true || !mounted) return;
    showTkToast(context, 'Invoice voided');
    await _load();
  }

  Future<void> _amend(Map<String, dynamic> x) async {
    final said = await showTkOpenSheet<String>(context, (_) => _AmendSheet(auth: _auth, invoice: x));
    if (said == null || !mounted) return;
    setState(() => _amended = said);
    await _load();
  }

  /// A payment out of the invoice, asked first.
  Future<void> _undo(Map<String, dynamic> x, Map<String, dynamic> p, String from) async {
    final rc = _receipts[_str(p['id'])];
    final voids = rc != null && rc['voided'] != true ? ' Receipt ${_str(rc['number'])} is voided, and the family is told if they were sent it.'
        : rc == null && _str(p['receipt_number']).isNotEmpty
        ? ' Receipt ${_str(p['receipt_number'])} is voided, and the customer is told if they were sent it.'
        : '';
    final yes = await askSure(
      context,
      title: 'Undo this payment?',
      body: 'Do this when it was matched to the wrong invoice. The payment and its undoing both stay in the history.$voids The money then waits in To match, unless it is still the customer’s own credit.',
      icon: 'b-refund',
      danger: true,
      sum: (from, naira(_int(p['amount_kobo']))),
      ok: 'Undo payment',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    await _run(
      () => _auth.transport.send('POST', invoicePath(_str(x['id']), '/payments/${Uri.encodeComponent(_str(p['id']))}/undo'), body: const {}),
      'Payment undone',
      fail: (w) => _undoError = w,
    );
  }

  Widget _itsPage(String link) => TkInWords(
    label: 'Open its page',
    size: 15,
    room: const EdgeInsets.only(top: 14, bottom: 10),
    onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(link)), 'Its page could not be opened.'),
  );

  /// On the page's green: what is left (or to ask for), how much is paid as
  /// a bar, and the next thing to do.
  Widget _hero(Map<String, dynamic> x, InvoiceActions may, String link) {
    final h = invoiceHero(x);
    final status = _str(x['status']);
    final due = dueShort(x['due_on'], x['due_time'], DateTime.now());
    final late = status == 'overdue';
    final name = _str(_map(x['customer'])['name']);
    final send = may.send ? 'Send' : (may.sendAgain ? 'Send again' : null);
    return TkMoneyTop(
      label: h.label,
      end: due.isEmpty ? invoiceStatus(status).label : (late ? 'was due $due' : 'due $due'),
      late: late && due.isNotEmpty,
      kobo: h.kobo,
      sub: '${h.sub}${name.isEmpty ? '' : ' · $name'}',
      semanticsLabel: 'What is due',
      children: [
        if (status != 'draft') ...[
          const SizedBox(height: 18),
          TkProgress(h.paid, color: tkLookOpenPine.limeInk, semanticsLabel: '${(h.paid * 100).round()}% paid'),
        ],
        if (send != null) ...[const SizedBox(height: 22), TkCta(label: send, waits: false, onTap: _busy ? null : () => may.send ? _send(x) : _sendAgain(x))],
        if (link.isNotEmpty) Center(child: _itsPage(link)),
      ],
    );
  }

  /// Paid in full or void: how it ended, as a receipt's top.
  Widget _receipt(Map<String, dynamic> x, String link) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final h = invoiceHero(x);
    final paid = x['status'] == 'paid';
    final name = _str(_map(x['customer'])['name']);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'What is due',
      child: TkReceiptTop(
        mark: TkMark(paid ? 'b-check' : 'b-x', ink: paid ? look.accent : t.muted, ground: paid ? look.chipOn : look.soft),
        words: h.label,
        ink: paid ? look.accent : t.muted,
        amount: naira(h.kobo),
        children: [
          Text('${h.sub}${name.isEmpty ? '' : ' · $name'}', textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
          if (link.isNotEmpty) _itsPage(link),
        ],
      ),
    );
  }

  /// They say they paid: each claim still to confirm (open, or said not
  /// received), with Confirm received and I didn't get it in words.
  Widget _theySay(Map<String, dynamic> x) {
    // A void invoice takes no payment: nothing to confirm on it.
    final may = _auth.can('invoice.manage') && x['status'] != 'void';
    final id = _str(x['id']);
    final number = _str(x['number']);
    Future<void> after(bool done) async {
      if (done && mounted) await _load();
    }
    return TkSection(
      title: 'They say they paid',
      children: [
        for (final c in _claims.where((c) => c['status'] != 'confirmed'))
          () {
            final kobo = _int(c['amount_kobo']);
            final from = _str(c['from']);
            final open = c['status'] == 'open';
            final waits = c['waits_approval'] == true;
            final claim = _str(c['id']);
            return TkListRow(
              title: '${naira(kobo)} ${claimHowWords(_str(c['how']))}',
              icon: 'b-money-in',
              sub: [
                '$from said so',
                fmtTime(_str(c['created_at'])),
                if (!open) 'not received',
                if (waits) 'waiting for a second person to approve',
                if (_str(c['note']).isNotEmpty) '“${_str(c['note'])}”',
              ].where((s) => s.isNotEmpty).join(' · '),
              subLines: 4,
              chevron: false,
              merge: false,
              foot: !may || waits
                  ? null
                  : Padding(padding: open ? const EdgeInsets.fromLTRB(6, 10, 0, 14) : const EdgeInsets.fromLTRB(6, 0, 0, 2), child: Wrap(
                      spacing: 14,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        if (open) TkSmallButton(
                          label: 'Confirm received',
                          primary: true,
                          roomy: true,
                          semantics: 'Confirm ${naira(kobo)} received from $from',
                          onPressed: () async => after(await openConfirmClaim(context, _auth, invoice: id, claim: claim, from: from)),
                        ) else TkInWords(
                          label: 'It came after all: confirm',
                          size: 15,
                          room: const EdgeInsets.symmetric(vertical: 12),
                          flush: true,
                          semantics: 'Confirm ${naira(kobo)} received from $from',
                          onTap: () async => after(await openConfirmClaim(context, _auth, invoice: id, claim: claim, from: from)),
                        ),
                        if (open)
                          TkInWords(
                            size: 15,
                            label: 'I didn’t get it',
                            room: const EdgeInsets.symmetric(vertical: 10),
                            semantics: 'I didn’t get ${naira(kobo)} from $from',
                            onTap: () async => after(await openDeclineClaim(context, _auth, invoice: id, claim: claim, from: from, amountKobo: kobo, reference: number)),
                          ),
                      ],
                    )),
            );
          }(),
      ],
    );
  }

  /// Who it is for: their face, how to reach them, and what can be opened
  /// about them, between two lines.
  Widget _customer(TkTokens t, Map<String, dynamic> x, InvoiceActions may) {
    final c = _revealed ?? _map(x['customer']);
    final key = _str(_map(x['customer'])['key']);
    final name = _str(c['name']);
    final phone = _str(c['phone']), email = _str(c['email']);
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    // Under its title, not in its rows: the lines go the page's width.
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const TkSection(title: 'Customer'),
        tkOnLine(
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const SizedBox(height: 12),
              Row(
                children: [
                  TkFace(tkInitials(name.isEmpty ? '?' : name), size: 54, colors: tkFaceFor(name)),
                  const SizedBox(width: 16),
                  Expanded(
                    child: MergeSemantics(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(name.isEmpty ? '—' : name, style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                          if (phone.isNotEmpty) Text(phone, style: quiet),
                          if (email.isNotEmpty) Text(email, style: quiet),
                          // Where they are, printed on the invoice (a saved
                          // person's or business's place: build plan H6).
                          if (_str(c['address']).isNotEmpty) Text(_str(c['address']), key: const Key('invoice-customer-address'), style: quiet),
                        ],
                      ),
                    ),
                  ),
                  if (email.isNotEmpty && !isMasked(email))
                    TkHeadButton(icon: 'b-mail', label: 'Email $email', onTap: () => openOrSay(context, () => mailTo(email), 'Your mail app could not be opened.')),
                  if (phone.isNotEmpty && !isMasked(phone))
                    TkHeadButton(icon: 'b-phone', label: 'Call $phone', onTap: () => openOrSay(context, () => callPhone(phone), 'That number could not be called.')),
                ],
              ),
              if (_revealed == null && !may.reveal && (isMasked(phone) || isMasked(email)))
                Padding(
                  padding: const EdgeInsets.only(top: 10),
                  child: Text('The customer’s details are hidden. Someone who may see personal data can show them.', style: quiet),
                ),
              const SizedBox(height: 14),
              ColoredBox(color: TkLook.of(context).line, child: const SizedBox(height: 1)),
              const SizedBox(height: 8),
              TkRoundActions(
                items: [
                  if (_revealed == null && may.reveal)
                    TkRoundAction(
                      label: 'Show details',
                      icon: 'b-eye',
                      semantics: 'Show customer details. It is recorded in the audit log',
                      onTap: _busy
                          ? null
                          : () => _run(() async {
                              final r = (await _auth.transport.send('GET', invoicePath(_str(x['id'])), query: {'reveal': 'true'}) as Map).cast<String, dynamic>();
                              if (mounted) setState(() => _revealed = _map(_map(r['invoice'])['customer']));
                            }, ''),
                    ),
                  TkRoundAction(label: 'Open the PDF', icon: 'b-file', onTap: _busy ? null : () => _invoicePdf(x)),
                  if (key.isNotEmpty)
                    TkRoundAction(
                      label: 'Notes',
                      icon: 'b-note',
                      semantics: 'Notes about ${name.isEmpty || isMasked(name) ? 'the customer' : name}',
                      onTap: () => tkPush<void>(context, VoiceAboutPage(auth: _auth, link: (kind: 'customer', id: 'key:$key', name: name))),
                    ),
                ],
              ),
              const SizedBox(height: 8),
              ColoredBox(color: TkLook.of(context).line, child: const SizedBox(height: 1)),
            ],
          ),
        ),
      ],
    );
  }

  List<Widget> _invoice(TkTokens t, Map<String, dynamic> x) {
    final look = TkLook.of(context);
    final may = invoiceActions(_str(x['status']), _auth.can);
    final number = _str(x['number']);
    final lines = _maps(x['lines']);
    final key = _str(_map(x['customer'])['key']);
    final sent = _sent;
    final due = dueLong(x['due_on'], x['due_time']);
    final thread = !key.startsWith('link:') ? null : DocThread(key: ValueKey('thread $number'), auth: _auth, doc: 'invoice', reference: number, follow: _page.follow);
    return [
      if (sent != null) TkSaid(sentLines(sent), icon: 'b-send'),
      if (_actError != null) TkErrorBox(_actError!),
      if (x['kind'] == 'credit')
        TkQuiet(
          'A notebook debt, recorded in chat: owed, and counted with the customer’s invoices, but not sent to them${_str(x['sent_at']).isNotEmpty ? ' until it was sent with their balance' : ''}.',
        ),
      if (_claims.any((c) => c['status'] != 'confirmed')) _theySay(x),
      // A query first, its reason right under it in what was said.
      if (x['disputed'] == true) ...[_SettleQuery(key: ValueKey('settle $number'), auth: _auth, number: number, onDone: _load), ?thread],
      _customer(t, x, may),
      if (x['disputed'] != true) ?thread,
      // As drawn: "Ankara fabric × 2 … ₦36,000", the total large.
      TkSection(
        title: 'What it is for',
        children: [
          if (lines.isEmpty)
            TkQuiet( 'No items.')
          else
            TkBill(
              lines: [
                for (final l in lines)
                  (
                    name: '${_str(l['description'])}${_str(l['kind']).isEmpty && (l['quantity'] as num? ?? 1) != 1 ? ' × ${_qty(l['quantity'])}' : ''}',
                    sub: lineNote(l),
                    under: null,
                    amount: naira(((l['quantity'] as num? ?? 1) * _int(l['unit_kobo'])).round()),
                  ),
              ],
              total: naira(_int(x['total_kobo'])),
            ),
        ],
      ),
      // The payments under what it is for (as drawn).
      _payments(t, x, may.undo),
      if (_undoError != null) TkErrorBox(_undoError!),
      if (may.amend) _amendments(t, x),
      TkSection(
        title: 'Details',
        children: [
          TkLines(
            [
              ('Status', invoiceStatus(_str(x['status'])).label),
              ('Due date', due.isEmpty ? 'None' : due),
              ('Made', fmtTime(_str(x['created_at']))),
              ('Sent', _str(x['sent_at']).isEmpty ? 'Not yet' : fmtTime(_str(x['sent_at']))),
              if (_str(x['paid_at']).isNotEmpty) ('Paid', fmtTime(_str(x['paid_at']))),
              if (_str(x['voided_at']).isNotEmpty) ('Voided', '${fmtTime(_str(x['voided_at']))}${_str(x['void_reason']).isNotEmpty ? '\n${x['void_reason']}' : ''}'),
              if (_str(x['note']).isNotEmpty) ('Note', _str(x['note'])),
              ('Payments connection', _str(x['connection'])),
              ('Transfer fee', x['fee_paid_by'] == 'customer' ? 'Paid by the customer' : 'Paid by the business'),
              ('Part payments', x['allow_part_payments'] == true ? 'Allowed' : 'Not allowed'),
            ],
            inks: {if (_accent(look, _str(x['status'])) case final a?) 'Status': a.ink},
          ),
        ],
      ),
      if (x['status'] != 'draft') CustomerMatching(key: ValueKey('money $number'), auth: _auth, invoice: x),
    ];
  }

  /// Each payment counted: how and who, who counted it and when, why, its
  /// receipt; Undo under it, asked first.
  Widget _payments(TkTokens t, Map<String, dynamic> x, bool canUndo) {
    final rows = paymentRows(_maps(x['payments']));
    final quiet = tkText(size: 14, lineHeight: 1.4, color: t.muted);
    return TkSection(
      title: 'Payments',
      inset: 56,
      children: [
        if (rows.isEmpty)
          TkQuiet(
            'No payments yet. Payments are counted here as they come in from your payments connection, or when money received is matched to this invoice on To match. Nobody marks an invoice paid without a payment.',
          ),
        for (final r in rows)
          () {
            final p = r.payment;
            final undone = r.undoneBy != null;
            // Paid from a customer's wallet into the business's own bank
            // account, as drawn: "From Tolu's Taskiem wallet" over "Into
            // GTBank ••6789 · <when>".
            final own = paidIntoOwnBank(p) ? ownBankPaymentWords(p, _ownBank) : null;
            final how = own?.how ?? paymentHowLine(p);
            final rc = _receipts[_str(p['id'])];
            return TkListRow(
              title: '$how${undone ? ' · Undone' : ''}',
              titleLines: 3,
              icon: 'b-money-in',
              sub: [
                own?.into ?? paymentWhoLine(p),
                fmtTime(_str(p['created_at'])),
                if (rc == null) _str(p['receipt_number']),
              ].where((s) => s.isNotEmpty).join(' · '),
              subLines: 4,
              amountKobo: _int(p['amount_kobo']),
              amountStruck: undone,
              chevron: false,
              underGap: 0,
              under: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (final why in ((p['reasons'] as List?) ?? const []).whereType<String>()) Text(why, style: quiet),
                  if (undone && _str(r.undoneBy!['created_at']).isNotEmpty)
                    Text('Undone ${fmtTime(_str(r.undoneBy!['created_at']))}${_str(r.undoneBy!['by_name']).isNotEmpty ? ' by ${r.undoneBy!['by_name']}' : ''}', style: quiet),
                ],
              ),
              foot: rc == null && (!canUndo || undone)
                  ? null
                  : Padding(
                      padding: const EdgeInsets.fromLTRB(6, 0, 0, 2),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          if (rc != null)
                            Wrap(
                              spacing: 8,
                              crossAxisAlignment: WrapCrossAlignment.center,
                              children: [
                                Text('Receipt ${rc['number']}${rc['voided'] == true ? ' (voided)' : ''}', style: quiet),
                                TkInWords(label: 'PDF', room: const EdgeInsets.fromLTRB(6, 12, 14, 12), semantics: 'Open PDF of receipt ${rc['number']}', onTap: () => _receiptPdf(rc)),
                              ],
                            ),
                          if (canUndo && !undone)
                            TkInWords(
                              label: 'Undo',
                              size: 15,
                              flush: true,
                              room: EdgeInsets.fromLTRB(0, rc == null ? 9 : 4, 14, 12),
                              semantics: 'Undo the payment of ${naira(_int(p['amount_kobo']))}',
                              onTap: _busy ? null : () => _undo(x, p, how),
                            ),
                        ],
                      ),
                    ),
            );
          }(),
      ],
    );
  }

  /// A sent invoice is not edited but amended, with a reason; each
  /// amendment shows as its own line to the customer.
  Widget _amendments(TkTokens t, Map<String, dynamic> x) {
    final done = _maps(x['amendments']);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        TkSection(
          title: 'Amendments',
          inset: 0,
          children: [
            for (final a in done)
              TkListRow(
                leading: const SizedBox(width: 0),
                title: _str(_map(a['line'])['description']),
                titleLines: 3,
                sub: [_str(a['reason']), fmtTime(_str(a['created_at']))].where((s) => s.isNotEmpty).join(' · '),
                subLines: 6,
                amountKobo: _int(a['amount_kobo']),
                chevron: false,
              ),
          ],
        ),
        if (done.isEmpty) const Padding(padding: EdgeInsets.only(top: 8), child: TkQuiet('None yet. Once sent, an invoice is amended, not edited.')),
        if (_amended != null) Padding(padding: const EdgeInsets.only(top: 14), child: TkSaid([_amended!])),
        TkInWords(label: 'Amend this invoice', room: const EdgeInsets.only(top: 14, bottom: 10), semantics: 'Amend the invoice', size: 15, onTap: _busy ? null : () => _amend(x)),
      ],
    );
  }
}

/// Void an invoice: what it does, what is still due on it, and why, which
/// the customer's page shows.
class _VoidSheet extends StatefulWidget {
  const _VoidSheet({required this.number, required this.due, required this.sent, required this.onVoid, this.paid = 0});
  final String number;
  final int due;

  /// What was paid on it: it stays on the void invoice, said first.
  final int paid;

  /// The customer has it: they are told it was cancelled.
  final bool sent;
  final Future<Object?> Function(String reason) onVoid;

  @override
  State<_VoidSheet> createState() => _VoidSheetState();
}

class _VoidSheetState extends State<_VoidSheet> with TkSending {
  final _reason = TextEditingController();
  bool _tried = false;

  @override
  void initState() {
    super.initState();
    _reason.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _reason.dispose();
    super.dispose();
  }

  void _go() {
    setState(() => _tried = true);
    if (voidProblem(_reason.text) != null) return;
    sending(() async {
      await widget.onVoid(_reason.text.trim());
      return true;
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final title = 'Void ${widget.number}?';
    return TkSheet(
      title: title,
      head: false,
      fit: true,
      body: SingleChildScrollView(
        padding: const EdgeInsets.fromLTRB(16, 14, 16, 20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Semantics(header: true, child: Text(title, textAlign: TextAlign.center, style: tkOpenType(title, size: 25, lineHeight: 1.2, color: t.text))),
            const SizedBox(height: 9),
            TkEvenText(
              'A void invoice takes no new payment. ${widget.sent ? 'The customer gets a message that it was cancelled, without your reason. ' : ''}It cannot be undone: to ask for the money again, send a new invoice.',
              style: tkText(size: 15.5, lineHeight: 1.45, color: t.muted),
            ),
            const SizedBox(height: 18),
            const TkOpenLine(dashed: true),
            const SizedBox(height: 6),
            TkLines([if (widget.paid > 0) ('Paid on it', naira(widget.paid)), ('Still due', naira(widget.due))]),
            if (widget.paid > 0) ...[
              const SizedBox(height: 8),
              tkOnLine(
                Text(
                  'What was paid stays on the void invoice, and is not the customer’s credit. To use it for something else, keep the invoice, undo the payment, then void.',
                  style: tkText(size: 14, lineHeight: 1.42, color: t.muted),
                ),
              ),
              const SizedBox(height: 8),
            ],
            const SizedBox(height: 10),
            tkOnLine(
              TkKitField(
                label: 'Reason',
                error: _tried ? voidProblem(_reason.text) : null,
                child: TkTextBox(controller: _reason, lines: 2, max: 300),
              ),
            ),
            if (error != null) Padding(padding: const EdgeInsets.only(top: 14), child: TkErrorBox(error!)),
          ],
        ),
      ),
      bareFooter: true,
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TkCta(label: 'Void invoice', danger: true, onTap: busy ? null : _go),
          const SizedBox(height: 6),
          TkGhostButton(label: 'Keep it', onTap: () => Navigator.of(context).pop()),
        ],
      ),
    );
  }
}

/// Amend an invoice: a line more, a discount or a line out, with its
/// reason; shut with what it did.
class _AmendSheet extends StatefulWidget {
  const _AmendSheet({required this.auth, required this.invoice});
  final Auth auth;
  final Map<String, dynamic> invoice;

  @override
  State<_AmendSheet> createState() => _AmendSheetState();
}

class _AmendSheetState extends State<_AmendSheet> with TkSending {
  String _kind = 'add';
  String _line = '';
  final _description = TextEditingController();
  final _amount = TextEditingController();
  final _for = TextEditingController();
  final _reason = TextEditingController();
  // Sent again after a dropped answer, the invoice is amended once.
  final _key = SaveKey();
  bool _tried = false;

  List<TextEditingController> get _boxes => [_description, _amount, _for, _reason];

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    super.dispose();
  }

  String? get _problem => amendmentProblem(kind: _kind, amount: _amount.text, description: _description.text, line: _line, reason: _reason.text);

  void _save() {
    setState(() => _tried = true);
    if (_problem != null) return;
    final body = _kind == 'remove'
        ? {'kind': 'remove', 'line': int.parse(_line), 'reason': _reason.text.trim()}
        : {
            'kind': _kind,
            'amount_kobo': nairaKobo(_amount.text),
            'reason': _reason.text.trim(),
            if (_description.text.trim().isNotEmpty) 'description': _description.text.trim(),
            if (_kind == 'add' && _for.text.trim().isNotEmpty) 'pass_through_for': _for.text.trim(),
          };
    sending(() async {
      final out = (await widget.auth.transport.send('POST', invoicePath(_str(widget.invoice['id']), '/amendments'), body: body, headers: {'Idempotency-Key': _key.of(body)}) as Map?)?.cast<String, dynamic>() ?? const {};
      // A school's discount over its threshold waits for a second person.
      return out['code'] == 'needs_approval'
          ? '${_kind == 'remove' ? 'Taking this line out' : 'This discount'} lowers the invoice by as much as the school’s threshold or more, with what it was lowered by before: it is recorded and waits for a second person to approve it before it changes the invoice.'
          : 'Invoice amended.';
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final removable = removableLines(widget.invoice);
    return TkFormSheet(
      title: 'Amend this invoice',
      fit: true,
      action: 'Amend the invoice',
      onAction: busy ? null : _save,
      second: 'Cancel',
      secondUnder: true,
      onSecond: () => Navigator.of(context).pop(),
      children: [
        tkOnLine(
          TkKitField(
            field: false,
            label: 'Change',
            child: TkChoiceChips<String>(
              label: 'Change',
              chips: [('add', 'Add a line'), ('discount', 'Give a discount'), if (removable.isNotEmpty) ('remove', 'Take a line out')],
              on: _kind,
              onPick: (v) => setState(() => _kind = v),
            ),
          ),
        ),
        if (_kind == 'remove')
          TkSection(
            inset: 8,
            lead: tkOnLine(Text('Line to take out', style: tkText(size: 14, lineHeight: 1.35, color: t.muted))),
            children: [
              for (final r in removable)
                TkListRow(
                  leading: const SizedBox(width: 0),
                  title: r.label,
                  titleLines: 3,
                  semanticsLabel: 'Line to take out: ${r.label}${'${r.index}' == _line ? ', chosen' : ''}',
                  chevron: false,
                  trailing: TkRoundTick('${r.index}' == _line),
                  onTap: () => setState(() => _line = '${r.index}'),
                ),
            ],
          )
        else ...[
          tkOnLine(TkKitField(label: _kind == 'add' ? 'What it is for' : 'Description (optional)', child: TkTextBox(controller: _description, max: 200))),
          tkOnLine(TkKitField(label: 'How much?', child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '3,500', max: 20))),
          if (_kind == 'add')
            tkOnLine(
              TkKitField(
                label: 'Collected on behalf of (optional)',
                hint: 'For money passed on to someone else.',
                child: TkTextBox(controller: _for, max: 60, hint: 'Such as an exam body'),
              ),
            ),
        ],
        tkOnLine(
          TkKitField(
            label: 'Reason',
            hint: 'The invoice’s page shows it. The customer gets a message with the new total.',
            child: TkTextBox(controller: _reason, lines: 2, max: 300),
          ),
        ),
        if (_tried && _problem != null) TkWrong(_problem!),
        if (error != null) TkErrorBox(error!),
      ],
    );
  }
}

/// SettleQuery: a linked buyer queried this invoice; money that does not
/// name it is not counted until the query is settled.
class _SettleQuery extends StatefulWidget {
  const _SettleQuery({super.key, required this.auth, required this.number, required this.onDone});
  final Auth auth;
  final String number;
  final Future<void> Function() onDone;

  @override
  State<_SettleQuery> createState() => _SettleQueryState();
}

class _SettleQueryState extends State<_SettleQuery> {
  String _how = 'as_it_stands';
  final _amount = TextEditingController();
  final _note = TextEditingController();
  bool _busy = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _amount.addListener(() => setState(() {}));
    _note.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  Future<void> _settle() async {
    setState(() => (_busy = true, _error = null));
    try {
      await widget.auth.transport.send(
        'POST',
        invoicePath(widget.number, '/settle-query'),
        body: _how == 'discount' ? {'how': _how, 'amount_kobo': nairaKobo(_amount.text), 'note': _note.text.trim()} : {'how': _how, 'note': _note.text.trim()},
      );
      if (mounted) showTkToast(context, 'Query settled');
      await widget.onDone();
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final kobo = nairaKobo(_amount.text);
    final ready = _how == 'as_it_stands' || (kobo != null && kobo > 0 && _note.text.trim().isNotEmpty && _note.text.trim().length <= 300);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const TkSection(title: 'Queried by the customer'),
        TkQuiet( 'Money that does not name this invoice is not counted towards it until you settle the query. Their reason is in your conversation with them below.'),
        if (widget.auth.can('invoice.manage')) ...[
          TkSection(
            inset: 8,
            lead: Padding(
              padding: const EdgeInsets.fromLTRB(4, 18, 4, 0),
              child: Text('How do you settle it?', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
            ),
            children: [
              for (final (v, words) in const [('as_it_stands', 'The invoice stands as it is'), ('discount', 'Take an amount off')])
                TkListRow(
                  leading: const SizedBox(width: 0),
                  title: words,
                  titleLines: 2,
                  semanticsLabel: '$words${_how == v ? ', chosen' : ''}',
                  chevron: false,
                  trailing: TkRoundTick(_how == v),
                  onTap: () => setState(() => _how = v),
                ),
            ],
          ),
          if (_how == 'discount') ...[
            const SizedBox(height: 14),
            tkOnLine(TkKitField(label: 'Amount off', child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '9,000', max: 20))),
          ],
          const SizedBox(height: 16),
          tkOnLine(
            TkKitField(
              label: _how == 'discount' ? 'Why' : 'What you tell them',
              hint: _how == 'discount' ? 'Shown on the invoice, and to them.' : 'Optional.',
              child: TkTextBox(controller: _note, max: _how == 'discount' ? 300 : 500),
            ),
          ),
          if (_error != null) Padding(padding: const EdgeInsets.only(top: 14), child: TkErrorBox(_error!)),
          const SizedBox(height: 22),
          tkOnLine(TkCta(label: 'Settle the query', onTap: _busy || !ready ? null : _settle)),
        ] else if (_error != null)
          TkErrorBox(_error!),
      ],
    );
  }
}

// --- the editor ---

class _Item {
  _Item(VoidCallback changed, {String description = '', String quantity = '1', String price = ''})
    : description = TextEditingController(text: description),
      quantity = TextEditingController(text: quantity),
      price = TextEditingController(text: price) {
    for (final c in [this.description, this.quantity, this.price]) {
      c.addListener(changed);
    }
  }
  final TextEditingController description;
  final TextEditingController quantity;
  final TextEditingController price;
  void dispose() {
    description.dispose();
    quantity.dispose();
    price.dispose();
  }

  int? get qty => RegExp(r'^\d+$').hasMatch(quantity.text.trim()) && int.parse(quantity.text.trim()) >= 1 ? int.parse(quantity.text.trim()) : null;

  /// invoices.ts itemTotal.
  int get total {
    final p = nairaKobo(price.text);
    return qty != null && p != null && p > 0 ? qty! * p : 0;
  }
}

String _koboInput(int kobo) => kobo % 100 == 0 ? '${kobo ~/ 100}' : '${kobo ~/ 100}.${(kobo % 100).toString().padLeft(2, '0')}';

/// A new invoice (InvoiceNew) or a draft changed (InvoiceEdit): the
/// customer (a linked business first), one amount or a list of items, a
/// due date and a note, the payment options; saved, or saved and sent.
class InvoiceEditorPage extends StatelessWidget {
  const InvoiceEditorPage({super.key, required this.auth, this.existing});
  final Auth auth;

  /// A draft to change; null for a new invoice.
  final Map<String, dynamic>? existing;

  // The open look (docs/spec/mobile-app-look.md): the page is under it,
  // whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _InvoiceEditorPageOpen(this));
}

class _InvoiceEditorPageOpen extends StatefulWidget {
  const _InvoiceEditorPageOpen(this.page);
  final InvoiceEditorPage page;

  @override
  State<_InvoiceEditorPageOpen> createState() => _InvoiceEditorPageState();
}

class _InvoiceEditorPageState extends State<_InvoiceEditorPageOpen> {
  InvoiceEditorPage get _page => widget.page;
  String? _linked;
  final _name = TextEditingController();
  final _phone = TextEditingController();
  final _email = TextEditingController();
  String _mode = 'amount';
  final _amount = TextEditingController();
  final _description = TextEditingController();
  late List<_Item> _items = [_Item(_changed)];
  // When it is due: the day ('' for none), and a time of it ('' its end).
  String _dueOn = '';
  String _dueTime = '';
  final _note = TextEditingController();
  final _connection = TextEditingController();
  String _fee = 'business';
  bool _part = false;
  bool _more = false;
  List<Map<String, dynamic>> _buyers = const [];
  bool _tried = false;
  bool _busy = false;

  /// What a Saved button is reading and picking from (a person, a date):
  /// one picker at a time.
  String? _picking;
  String? _error;
  bool _ready = false;
  bool _hidden = false;
  final _createKey = SaveKey();
  final _sendKey = formKey();
  Map<String, dynamic>? _saved;

  List<TextEditingController> get _boxes => [_name, _phone, _email, _amount, _description, _note, _connection];

  void _changed() => setState(() {});

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(_changed);
    }
    _start();
  }

  Future<void> _start() async {
    final t = _page.auth.transport;
    final x = _page.existing;
    if (x != null) {
      _saved = x;
      // The customer's details in full, for those who may see them.
      var inv = x;
      if (_page.auth.can('pii.reveal')) {
        try {
          final r = (await t.send('GET', invoicePath(_str(x['id'])), query: {'reveal': 'true'}) as Map).cast<String, dynamic>();
          inv = _map(r['invoice']);
        } on Object {
          _hidden = true;
        }
      } else {
        _hidden = true;
      }
      _fill(inv);
    } else {
      try {
        final s = (await t.send('GET', '/v1/invoice-settings') as Map).cast<String, dynamic>();
        _fee = s['fee_paid_by'] == 'customer' ? 'customer' : 'business';
        _part = s['allow_part_payments'] == true;
      } on Object {
        // The usual options, then.
      }
    }
    try {
      final r = (await t.send('GET', '/v1/links') as Map).cast<String, dynamic>();
      _buyers = _maps(r['links']).where((l) => l['state'] == 'active' && (l['role'] == 'customer' || l['role'] == 'both')).toList();
    } on Object {
      // No linked buyers to offer.
    }
    if (mounted) setState(() => _ready = true);
  }

  /// invoices.ts formFromInvoice: one line of quantity 1 is one amount.
  void _fill(Map<String, dynamic> x) {
    final c = _map(x['customer']);
    final lines = _maps(x['lines']);
    final single = lines.length == 1 && lines.first['quantity'] == 1;
    final key = _str(c['key']);
    if (key.startsWith('link:')) _linked = key.substring(5);
    _name.text = _hidden && !key.startsWith('link:') ? '' : _str(c['name']);
    _phone.text = _hidden ? '' : _str(c['phone']);
    _email.text = _hidden ? '' : _str(c['email']);
    _mode = single || lines.isEmpty ? 'amount' : 'items';
    if (single) {
      _amount.text = _koboInput(_int(lines.first['unit_kobo']));
      _description.text = _str(lines.first['description']);
    } else if (lines.isNotEmpty) {
      for (final it in _items) {
        it.dispose();
      }
      _items = [
        for (final l in lines) _Item(_changed, description: _str(l['description']), quantity: '${l['quantity'] ?? 1}', price: _koboInput(_int(l['unit_kobo']))),
      ];
    }
    _dueOn = _str(x['due_on']).length >= 10 ? _str(x['due_on']).substring(0, 10) : '';
    _dueTime = _str(x['due_time']);
    _note.text = _str(x['note']);
    _connection.text = _str(x['connection']);
    _fee = x['fee_paid_by'] == 'customer' ? 'customer' : 'business';
    _part = x['allow_part_payments'] == true;
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    for (final it in _items) {
      it.dispose();
    }
    super.dispose();
  }

  int get _total => _mode == 'amount' ? (nairaKobo(_amount.text) ?? 0).clamp(0, 1 << 52) : _items.fold(0, (a, i) => a + i.total);

  /// invoices.ts invoiceProblem.
  String? get _problem {
    if (_name.text.trim().isEmpty) return 'Give the customer’s name.';
    if (_name.text.trim().length > 120) return 'The customer’s name is at most 120 characters.';
    if (_linked == null && _phone.text.trim().isEmpty && _email.text.trim().isEmpty) {
      return 'Give the customer’s phone number or email, or both, so the invoice can be sent.';
    }
    if (_email.text.trim().isNotEmpty && !RegExp(r'^[^@\s]+@[^@\s]+\.[^@\s]+$').hasMatch(_email.text.trim())) return 'The email does not look right.';
    if (_mode == 'amount') {
      if (_amount.text.trim().isEmpty) return 'Give the amount.';
      final k = nairaKobo(_amount.text);
      if (k == null || k <= 0) return 'The amount is a number of naira, such as 25000 or 25000.50.';
    } else {
      if (_items.isEmpty) return 'Add at least one item.';
      for (var n = 0; n < _items.length; n++) {
        final i = _items[n];
        final which = _items.length > 1 ? 'Item ${n + 1}' : 'The item';
        if (i.description.text.trim().isEmpty) return '$which needs a description.';
        if (i.qty == null) return '$which’s quantity is a whole number, 1 or more.';
        final p = nairaKobo(i.price.text);
        if (p == null || p <= 0) return '$which’s price is a number of naira, such as 1500 or 1500.50.';
      }
    }
    return null;
  }

  /// invoices.ts draftRequest.
  Map<String, Object?> get _request => {
    'customer': _linked != null
        ? {'name': _name.text.trim(), 'key': 'link:$_linked'}
        : {
            'name': _name.text.trim(),
            if (_phone.text.trim().isNotEmpty) 'phone': _phone.text.trim(),
            if (_email.text.trim().isNotEmpty) 'email': _email.text.trim(),
          },
    if (_mode == 'amount') ...{
      'amount_kobo': nairaKobo(_amount.text) ?? 0,
      if (_description.text.trim().isNotEmpty) 'description': _description.text.trim(),
    } else
      'lines': [
        for (final i in _items) {'description': i.description.text.trim(), 'quantity': i.qty, 'unit_kobo': nairaKobo(i.price.text) ?? 0},
      ],
    if (_dueOn.isNotEmpty) 'due_on': _dueOn,
    if (_dueOn.isNotEmpty && _dueTime.isNotEmpty) 'due_time': _dueTime,
    if (_note.text.trim().isNotEmpty) 'note': _note.text.trim(),
    if (_connection.text.trim().isNotEmpty) 'connection': _connection.text.trim(),
    'fee_paid_by': _fee,
    'allow_part_payments': _part,
  };

  Future<void> _save(bool send) async {
    setState(() => _tried = true);
    if (_problem != null) return;
    final t = _page.auth.transport;
    final body = _request;
    setState(() => (_busy = true, _error = null));
    try {
      final saved = _saved;
      // A draft this form saved already (a send that then failed): later
      // saves change it, not make another.
      final x = saved != null
          ? (await t.send('PUT', invoicePath(_str(saved['id'])), body: body) as Map).cast<String, dynamic>()
          : (await t.send('POST', '/v1/invoices', body: body, headers: {'Idempotency-Key': _createKey.of(body)}) as Map).cast<String, dynamic>();
      _saved = x;
      Map<String, dynamic>? sent;
      if (send) {
        final r = await t.send('POST', invoicePath(_str(x['id']), '/send'), body: const {}, headers: {'Idempotency-Key': _sendKey});
        sent = (r as Map).cast<String, dynamic>();
      }
      if (!mounted) return;
      showTkToast(context, send ? 'Invoice sent' : 'Draft saved');
      // A draft changed from its own screen: back there, with what Send did.
      if (_page.existing != null) {
        Navigator.of(context).pop<({Map<String, dynamic>? sent})>((sent: sent));
        return;
      }
      Navigator.of(context).pushReplacement(
        PageRouteBuilder<void>(
          pageBuilder: (_, _, _) => InvoicePage(auth: _page.auth, id: _str(x['number']), sent: sent, backLabel: 'Back to Invoices'),
        ),
      );
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  /// A linked business picked, or '' for someone else.
  void _pickBuyer(String pick) {
    final b = _buyers.where((x) => x['business'] == pick).firstOrNull;
    setState(() {
      // Someone else after a business: its name goes; a name typed stays.
      _name.text = b == null ? (_linked == null ? _name.text : '') : _str(b['name']);
      _linked = b == null ? null : pick;
      if (b != null) {
        _phone.clear();
        _email.clear();
      }
    });
  }

  Future<void> _fromContacts() async {
    final c = await pickContact();
    if (c == null || !mounted) return;
    setState(() {
      if (c.name.isNotEmpty) _name.text = c.name;
      if (c.phone.isNotEmpty) _phone.text = c.phone;
    });
  }

  /// A Saved button's list read and picked from: one at a time.
  Future<void> _pick(String what, Future<void> Function() pick) async {
    if (_picking != null) return;
    setState(() => _picking = what);
    try {
      await pick();
    } finally {
      if (mounted) setState(() => _picking = null);
    }
  }

  /// A saved person (saved objects S2) is the whole customer: their name,
  /// phone and email, empty where they have none (not the last one's).
  Future<void> _fromSaved() => _pick('person', () async {
    final x = await pickSaved(context, _page.auth, kind: 'person', title: 'Saved people');
    if (x == null || !mounted) return;
    setState(() {
      _name.text = x.title.isNotEmpty ? x.title : x.name;
      _phone.text = (x.details.phone ?? '').trim();
      _email.text = (x.details.email ?? '').trim();
    });
  });

  /// A date saved on one of the owner's things, as the due date.
  Future<void> _dueFromSaved() => _pick('date', () async {
    final d = await pickSavedDate(context, _page.auth);
    if (d != null && mounted) setState(() => _dueOn = d);
  });

  /// When it is due, on its sheet: the day, and a time of it if wanted.
  Future<void> _pickDue() async {
    final d = await pickDue(context, on: _dueOn, at: _dueTime);
    if (d != null && mounted) setState(() => (_dueOn = d.on, _dueTime = d.at));
  }

  /// A linked business by its face, or someone else: the one chosen ringed.
  Widget _whoFace(TkTokens t, String name, bool on, VoidCallback tap) {
    final look = TkLook.of(context);
    final other = name == 'Someone else';
    return TapArea(
      child: Semantics(
        button: true,
        selected: on,
        label: other ? 'Who is it for: Someone else' : 'Who is it for: $name (linked)',
        excludeSemantics: true,
        onTap: tap,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: tap,
          child: SizedBox(
            width: 78,
            child: Column(
              children: [
                Container(
                  padding: const EdgeInsets.all(3),
                  decoration: BoxDecoration(shape: BoxShape.circle, border: Border.all(color: on ? look.on : look.on.withValues(alpha: 0), width: 2.5)),
                  child: other
                      ? Container(
                          width: 56,
                          height: 56,
                          decoration: BoxDecoration(color: look.soft, shape: BoxShape.circle),
                          alignment: Alignment.center,
                          child: TkIcon('b-person', size: 25, stroke: 1.8, color: look.icon),
                        )
                      : TkFace(tkInitials(name), size: 56, colors: tkFaceFor(name)),
                ),
                const SizedBox(height: 7),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 3),
                  child: Text(name, maxLines: 2, overflow: TextOverflow.ellipsis, textAlign: TextAlign.center, style: tkText(size: 13, weight: on ? 650 : 400, lineHeight: 1.25, color: on ? t.text : t.muted)),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  /// A box named to a screen reader where the page shows no label over it.
  Widget _named(String label, Widget box) => MergeSemantics(child: Semantics(label: label, child: box));

  /// One item: what it is and what it comes to on a line, then how many, at
  /// how much each, and Remove.
  Widget _item(TkTokens t, int i) {
    final it = _items[i];
    final q = int.tryParse(it.quantity.text.trim()) ?? 1;
    final large = MediaQuery.textScalerOf(context).scale(10) > 12;
    final quiet = tkText(size: 15.5, lineHeight: 1.4, color: t.muted);
    final total = Text(naira(it.total), maxLines: 1, style: tkOpenAmount(size: 17, color: t.text));
    final what = _named('Description', TkTextBox(controller: it.description, max: 200, bare: true, hint: 'What it is'));
    final price = TkTextBox(controller: it.price, money: true, prefix: '₦', hint: '1,500');
    final many = QtyStepper(
      name: 'item ${i + 1}',
      n: q,
      on: true,
      plain: true,
      onLess: q > 1 ? () => it.quantity.text = '${q - 1}' : null,
      onMore: () => it.quantity.text = '${q + 1}',
    );
    final remove = _items.length < 2
        ? null
        : TkTextButton(
            label: 'Remove',
            semantics: 'Remove item ${i + 1}',
            danger: true,
            onTap: () {
              setState(() => _items.removeAt(i));
              WidgetsBinding.instance.addPostFrameCallback((_) => it.dispose());
            },
          );
    return Semantics(
      container: true,
      label: 'Item ${i + 1}',
      explicitChildNodes: true,
      child: Container(
        margin: const EdgeInsets.symmetric(horizontal: 4),
        padding: const EdgeInsets.fromLTRB(0, 8, 0, 8),
        decoration: BoxDecoration(border: Border(bottom: BorderSide(color: TkLook.of(context).line))),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            // With large text, or a long amount, what it comes to goes under.
            if (large || !tkAmountFits(context, naira(it.total), tkOpenAmount(size: 17, color: t.text))) ...[
              what,
              FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: total),
              TkKitField(label: 'Price each', child: price),
              Wrap(spacing: 14, crossAxisAlignment: WrapCrossAlignment.center, children: [many, ?remove]),
            ] else ...[
              Row(children: [Expanded(child: what), const SizedBox(width: 12), total]),
              LayoutBuilder(
                builder: (context, box) {
                  // The price is never hidden behind its box's edge: Remove
                  // goes on a line of its own when both do not fit.
                  final typed = it.price.text.trim();
                  final words = TextPainter(
                    text: TextSpan(text: '₦${typed.isEmpty ? '1,500' : groupNaira(typed)}', style: tkText(size: 19, weight: 600)),
                    textDirection: TextDirection.ltr,
                    textScaler: MediaQuery.textScalerOf(context),
                    maxLines: 1,
                  )..layout();
                  final under = remove != null && words.width + 8 > box.maxWidth - 246;
                  words.dispose();
                  return Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Transform.translate(offset: const Offset(-9, 0), child: many),
                          Text('at', style: quiet),
                          const SizedBox(width: 7),
                          Expanded(child: _named('Price each', price)),
                          const SizedBox(width: 7),
                          Text('each', style: quiet),
                          if (remove == null) const SizedBox(width: 58) else if (!under) ...[const SizedBox(width: 4), remove],
                        ],
                      ),
                      if (under) Transform.translate(offset: const Offset(-6, 0), child: remove),
                    ],
                  );
                },
              ),
            ],
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final x = _page.existing;
    final manage = _page.auth.can('invoice.manage');
    final gap = SizedBox(height: MediaQuery.textScalerOf(context).scale(10) > 15 ? 8 : 0);
    return TkPageScreen(
      title: x == null ? 'New invoice' : 'Change ${x['number']}',
      titleSize: 26,
      backLabel: 'Back to Invoices',
      children: [
        if (!manage)
          TkQuiet( 'You can see invoices, but not make or change them. Someone who manages invoices can.')
        else if (x != null && x['status'] != 'draft')
          const TkSaid(['Only a draft can be changed. This invoice has been sent: to correct it, void it with the reason and send a new one.'], icon: 'b-lock')
        else if (!_ready)
          const TkSkeleton(rows: 3, label: 'Loading…')
        else ...[
          if (_hidden && _linked == null) TkQuiet( 'The customer’s details are hidden from you. Enter them again to save your changes.'),
          // As drawn (docs/spec/mobile-app-look.md, "Money owed and sales"):
          // a linked business picked by its face, or someone else, picked
          // from the phone's contacts or typed; one amount or the items.
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Saved in the head, as the web has it: the name's row keeps
              // its room at large text.
              TkSection(
                title: 'Customer',
                trailing: _linked == null
                    ? SavedButton(semantics: 'Pick from your saved people', picking: _picking == 'person', busy: _busy || _picking != null, onPressed: _fromSaved)
                    : null,
              ),
              if (_buyers.isNotEmpty) ...[
                const SizedBox(height: 10),
                TkWide(
                  child: SingleChildScrollView(
                    scrollDirection: Axis.horizontal,
                    padding: const EdgeInsets.symmetric(horizontal: 12),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        for (final b in _buyers) ...[_whoFace(t, _str(b['name']), _linked == _str(b['business']), () => _pickBuyer(_str(b['business']))), const SizedBox(width: 10)],
                        _whoFace(t, 'Someone else', _linked == null, () => _pickBuyer('')),
                      ],
                    ),
                  ),
                ),
                if (_linked != null) Padding(padding: const EdgeInsets.only(top: 16), child: TkQuiet( 'A linked business: the invoice reaches it as a bill in its business.')),
              ],
              if (_linked == null) ...[
                const SizedBox(height: 18),
                tkOnLine(
                  TkKitField(
                    label: 'Name',
                    child: TkTextBox(controller: _name, max: 120, end: TkInWords(label: 'Pick from your contacts', icon: 'b-people', room: const EdgeInsets.fromLTRB(10, 10, 0, 10), onTap: _fromContacts)),
                  ),
                ),
                const SizedBox(height: 17),
                tkOnLine(
                  TkButtonRow(gap: 22, [
                    TkKitField(label: 'Phone number', child: TkTextBox(controller: _phone, phone: true)),
                    TkKitField(label: 'Email', child: TkTextBox(controller: _email, plain: true, hint: 'Optional')),
                  ]),
                ),
                const SizedBox(height: 9),
                tkOnLine(Text('Give a phone number or an email, or both.', style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted))),
              ],
            ],
          ),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const TkSection(title: 'What it is for'),
              TkWide(
                child: TkChips<String>(label: 'What it is for', chips: const [('amount', 'One amount'), ('items', 'A list of items')], on: _mode, onPick: (v) => setState(() => _mode = v)),
              ),
              if (_mode == 'amount') ...[
                const SizedBox(height: 18),
                tkOnLine(TkKitField(label: 'Amount', child: TkTextBox(controller: _amount, money: true, prefix: '₦', figure: 31, hint: '25,000', max: 20))),
                const SizedBox(height: 17),
                tkOnLine(TkKitField(label: 'Description', hint: 'Optional.', child: TkTextBox(controller: _description, max: 200, hint: 'Such as Catering for 12 October'))),
                const SizedBox(height: 12),
              ] else ...[
                for (var i = 0; i < _items.length; i++) _item(t, i),
                if (_items.length < 50) ...[
                  Align(alignment: Alignment.centerLeft, child: TkInWords(label: 'Add an item', icon: 'b-plus', worded: true, size: 15, room: const EdgeInsets.only(top: 16, bottom: 10), onTap: () => setState(() => _items.add(_Item(_changed))))),
                ],
              ],
              const SizedBox(height: 12),
              Semantics(
                liveRegion: true,
                label: 'Total ${naira(_total)}',
                excludeSemantics: true,
                child: tkOnLine(
                  Row(
                    children: [
                      Text('Total', style: tkText(size: 16, color: t.muted)),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Align(
                          alignment: Alignment.centerRight,
                          child: FittedBox(fit: BoxFit.scaleDown, child: Text(naira(_total), maxLines: 1, style: tkOpenAmount(size: 26, weight: 700, color: t.text))),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TkFormGroup(
                title: 'When and a note',
                children: [
                  TkKitField(
                    label: 'When is it due?',
                    field: false,
                    child: Row(
                      children: [
                        Expanded(child: TkPickBox(label: 'When is it due?', shown: _dueOn.isEmpty ? 'No due date' : dueLong(_dueOn, _dueTime), onTap: _pickDue)),
                        const SizedBox(width: 8),
                        SavedButton(semantics: 'Pick a date from your saved things', picking: _picking == 'date', busy: _busy || _picking != null, onPressed: _dueFromSaved),
                      ],
                    ),
                  ),
                  TkKitField(label: 'Note for the customer', child: TkTextBox(controller: _note, lines: 2, max: 500, hint: 'Optional')),
                ],
              ),
              Align(
                alignment: Alignment.centerLeft,
                child: TkInWords(label: _more ? 'Fewer payment options' : 'More payment options', size: 15, room: const EdgeInsets.only(top: 20, bottom: 10), onTap: () => setState(() => _more = !_more)),
              ),
              if (_more) ...[
                const SizedBox(height: 8),
                tkOnLine(
                  TkKitField(
                    label: 'Payments connection',
                    hint: 'The connection that takes payments for this invoice. Leave it empty for your usual one.',
                    child: TkTextBox(controller: _connection, hint: 'main', plain: true),
                  ),
                ),
                const SizedBox(height: 18),
                TkSection(
                  inset: 12,
                  lead: tkOnLine(Text('Who pays the transfer fee', style: tkText(size: 14, lineHeight: 1.35, color: t.muted))),
                  children: [
                    for (final (v, words, help) in feeChoices)
                      TkListRow(
                        leading: const SizedBox(width: 0),
                        title: words,
                        sub: help,
                        subLines: 4,
                        semanticsLabel: '$words. $help${_fee == v ? ' Chosen' : ''}',
                        chevron: false,
                        trailing: TkRoundTick(_fee == v),
                        onTap: () => setState(() => _fee = v),
                      ),
                    TkSwitchRow(label: 'The customer may pay part of it', on: _part, onChanged: (v) => setState(() => _part = v)),
                  ],
                ),
              ],
            ],
          ),
          if (_tried && _problem != null) TkWrong(_problem!),
          if (_error != null) TkErrorBox(_error!),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              gap,
              tkOnLine(TkCta(label: 'Save and send', onTap: _busy ? null : () => _save(true))),
              const SizedBox(height: 6),
              TkBoxesWait(onTap: _busy ? null : () => _save(false), builder: (go) => TkTextButton(label: 'Save draft', lines: 2, onTap: go)),
              const SizedBox(height: 10),
              tkOnLine(
                Text(
                  _linked != null
                      ? 'Sending puts it in ${_name.text}’s bills on Taskiem. Once sent, only its items and total can change, with Amend.'
                      : 'Sending sends it to the customer by SMS and email, with a link to its page. Once sent, only its items and total can change, with Amend.',
                  textAlign: TextAlign.center,
                  style: tkText(size: 14, lineHeight: 1.42, color: t.muted),
                ),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

/// invoices.ts FEE_CHOICES.
const feeChoices = [
  ('business', 'The business', 'The customer pays the invoice’s amount; the fee comes out of what you receive.'),
  ('customer', 'The customer', 'The fee is added to what the customer pays, where the payments provider allows it.'),
];

// --- the settings ---

/// invoices.ts numberPreview: the next number, as INV-0001.
String numberPreview(String prefix, int? next) => '${prefix.trim()}${(next != null && next >= 1 ? next : 1).toString().padLeft(4, '0')}';

/// invoices.ts creditTermsWords.
String creditTermsWords(Map<String, dynamic> s) {
  if (_str(s['credit_terms_at']).isEmpty) return 'Not chosen yet: notebook debts have no due date until you choose.';
  if (s['credit_days'] == null) return 'No fixed time: notebook debts are never overdue or reminded.';
  final d = _int(s['credit_days']);
  final at = clockWords(s['credit_time']);
  final by = at.isEmpty ? '' : ', by $at';
  if (d == 0) return 'The day a debt is recorded$by.';
  return '$d ${d == 1 ? 'day' : 'days'} from the day a debt is recorded$by.';
}

/// invoices.ts creditDueLine: what the terms chosen mean, "Due the day
/// after it is recorded, at 5:00 pm."; '' with no fixed time.
String creditDueLine(int? days, String at) {
  if (days == null) return '';
  final when = switch (days) {
    0 => 'the day it is recorded',
    1 => 'the day after it is recorded',
    _ => '$days days after it is recorded',
  };
  final c = clockWords(at);
  return 'Due $when, ${c.isEmpty ? 'by the end of the day' : 'at $c'}.';
}

/// Invoice settings: numbering, the usual payment options, matching, and
/// the credit terms for notebook debts.
class InvoiceSettingsPage extends StatelessWidget {
  const InvoiceSettingsPage({super.key, required this.auth});
  final Auth auth;

  // The open look (docs/spec/mobile-app-look.md): the page is under it,
  // whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _InvoiceSettingsPageOpen(this));
}

class _InvoiceSettingsPageOpen extends StatefulWidget {
  const _InvoiceSettingsPageOpen(this.page);
  final InvoiceSettingsPage page;

  @override
  State<_InvoiceSettingsPageOpen> createState() => _InvoiceSettingsPageState();
}

class _InvoiceSettingsPageState extends State<_InvoiceSettingsPageOpen> {
  InvoiceSettingsPage get _page => widget.page;
  Map<String, dynamic>? _saved;
  String? _error;
  final _prefix = TextEditingController();
  final _next = TextEditingController();
  final _connection = TextEditingController();
  String _fee = 'business';
  bool _part = false;
  bool _auto = false;
  bool _tried = false;
  bool _busy = false;
  String? _saveError;
  // Credit terms.
  String _choice = '14';
  final _other = TextEditingController();
  // The time of the day a debt is due by: '' for its end.
  String _dueAt = '';
  bool _applyOpen = false;
  String _said = '';
  String? _creditError;
  // The business's own bank account (invoice_bank.dart): null for none;
  // the row only once it was read.
  Map<String, dynamic>? _bank;
  bool _bankRead = false;
  bool _bankOpen = false;

  List<TextEditingController> get _boxes => [_prefix, _next, _connection, _other];

  @override
  void initState() {
    super.initState();
    for (final c in _boxes) {
      c.addListener(() => setState(() {}));
    }
    _load();
  }

  @override
  void dispose() {
    for (final c in _boxes) {
      c.dispose();
    }
    super.dispose();
  }

  void _fill(Map<String, dynamic> s) {
    _fillSettings(s);
    _fillCredit(s);
  }

  /// The settings card's form, from what was saved; the other card's
  /// unsaved choices are left as they are.
  void _fillSettings(Map<String, dynamic> s) {
    _saved = {...?_saved, ...s};
    _prefix.text = _str(s['prefix']);
    _next.text = '${_int(s['next_number'])}';
    _connection.text = _str(s['connection']);
    _fee = s['fee_paid_by'] == 'customer' ? 'customer' : 'business';
    _part = s['allow_part_payments'] == true;
    _auto = s['auto_match'] == true;
  }

  /// The credit terms card's form, from what was saved.
  void _fillCredit(Map<String, dynamic> s) {
    _saved = {...?_saved, ...s};
    _dueAt = _str(s['credit_time']);
    // invoices.ts creditChoice.
    if (_str(s['credit_terms_at']).isEmpty) {
      _choice = '14';
    } else if (s['credit_days'] == null) {
      _choice = 'none';
    } else if (_int(s['credit_days']) == 0) {
      _choice = '0';
    } else if (const ['7', '14', '30'].contains('${_int(s['credit_days'])}')) {
      _choice = '${_int(s['credit_days'])}';
    } else {
      _choice = 'other';
      _other.text = '${_int(s['credit_days'])}';
    }
  }

  Future<void> _load() async {
    try {
      final s = (await _page.auth.transport.send('GET', '/v1/invoice-settings') as Map).cast<String, dynamic>();
      if (mounted) {
        setState(() {
          _fill(s);
          _error = null;
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
    await _loadBank();
  }

  Future<void> _loadBank() async {
    try {
      final b = bankAccountOf(await _page.auth.transport.send('GET', bankAccountPath));
      if (mounted) setState(() => (_bank = b, _bankRead = true));
    } on Object {
      // Not read (an older server): the row is not shown.
    }
  }

  bool get _owner => (_page.auth.me?.roles as List?)?.contains('owner') ?? false;

  /// Your bank account tapped (owners): its sheet, then the row as saved.
  Future<void> _openBank() async {
    if (_bankOpen) return;
    _bankOpen = true;
    final BankAccountChange? out;
    try {
      out = await openBankAccountSheet(context, _page.auth, _bank);
    } finally {
      _bankOpen = false;
    }
    if (out == null || !mounted) return;
    setState(() => _bank = out!.account);
    showTkToast(context, out.account == null ? 'Bank account taken off' : 'Bank account saved');
  }

  /// The row under Getting paid: the account, and whether customers see it.
  Widget _bankRow() {
    final a = _bank;
    final owner = _owner && _page.auth.can('invoice.manage');
    final inUse = a?['in_use'] == true;
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    return TkListRow(
      title: 'Your bank account',
      sub: bankAccountLine(a),
      subLines: 3,
      icon: 'b-bank',
      status: a == null ? null : (inUse ? 'In use' : 'Not in use'),
      statusAccent: inUse ? (fill: look.lime, ink: look.accent) : null,
      under: a == null || inUse ? null : Text('Your payments connection takes invoices', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)),
      trailing: owner ? TkIcon('chevron', size: 20, color: t.muted) : null,
      semanticsLabel: [
        'Your bank account',
        bankAccountLine(a),
        if (a != null) inUse ? 'In use' : 'Not in use: your payments connection takes invoices',
        if (!owner) 'Only an owner changes it',
      ].join(', '),
      onTap: owner ? _openBank : null,
    );
  }

  /// invoices.ts settingsProblem.
  String? get _problem {
    final prefix = _prefix.text.trim();
    if (prefix.length > 12) return 'The prefix is at most 12 characters.';
    if (prefix.isNotEmpty && !RegExp(r'^[A-Za-z0-9_/-]+$').hasMatch(prefix)) return 'The prefix uses letters, digits, -, _ or / only.';
    final n = int.tryParse(_next.text.trim());
    if (!RegExp(r'^\d+$').hasMatch(_next.text.trim()) || n == null || n < 1) return 'The next number is a whole number, 1 or more.';
    final was = _int(_saved?['next_number']);
    if (n < was) return 'The next number can only move forward, so no number is given twice. It is $was or more.';
    return null;
  }

  String? get _creditProblem {
    if (_choice != 'other') return null;
    final n = int.tryParse(_other.text.trim());
    return n != null && n >= 1 && n <= 365 ? null : 'Type a number of days from 1 to 365.';
  }

  /// The days chosen; null for no fixed time, or a number not typed yet.
  int? get _creditDays => _choice == 'none' || _creditProblem != null ? null : int.parse(_choice == 'other' ? _other.text.trim() : _choice);

  Future<void> _saveCredit() async {
    setState(() => (_busy = true, _creditError = null));
    try {
      final days = _creditDays;
      final r = (await _page.auth.transport.send(
        'PUT',
        '/v1/invoice-settings/credit-terms',
        body: {'credit_days': days, if (days != null && _dueAt.isNotEmpty) 'credit_time': _dueAt, 'apply_open': _applyOpen},
      ) as Map).cast<String, dynamic>();
      final applied = _int(r['applied']);
      if (mounted) {
        showTkToast(context, 'Credit terms saved');
        setState(() {
          _said = _applyOpen ? '$applied open ${applied == 1 ? 'debt' : 'debts'} now follow these terms.' : '';
          _applyOpen = false;
          _fillCredit(_map(r['settings']));
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _creditError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }

  Future<void> _changeDueAt() async {
    final at = await pickClock(context, _dueAt);
    if (at != null && mounted) setState(() => _dueAt = at);
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final s = _saved;
    final manage = _page.auth.can('invoice.manage');
    final fee = feeChoices.where((f) => f.$1 == _fee).firstOrNull;
    final number = numberPreview(_prefix.text, int.tryParse(_next.text.trim()));
    final quiet = tkText(size: 15, lineHeight: 1.4, color: t.muted);
    // As drawn (docs/spec/mobile-app-look.md, "Money owed and sales"): the
    // next invoice's number large, from the prefix and the next number;
    // getting paid; credit terms.
    return TkPageScreen(
      title: 'Invoice settings',
      titleSize: 26,
      description: 'How new invoices are numbered, their usual payment options, and how money is matched to them. Each invoice can change the payment options for itself.',
      backLabel: 'Back to Invoices',
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (s == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading the settings…'),
        if (s != null) ...[
          if (!manage) TkQuiet( 'You can see these settings. Someone who manages invoices can change them.'),
          IgnorePointer(
            ignoring: !manage,
            child: tkOnLine(
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  const SizedBox(height: 8),
                  MergeSemantics(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        Wrap(alignment: WrapAlignment.spaceBetween, spacing: 10, children: [Text('Your next invoice', style: quiet), Text('numbered in order', style: quiet)]),
                        const SizedBox(height: 4),
                        FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerLeft, child: Text(number, maxLines: 1, style: tkOpenFigure(size: 38, color: t.text))),
                      ],
                    ),
                  ),
                  const SizedBox(height: 18),
                  TkButtonRow(gap: 22, [
                    TkKitField(label: 'Number prefix', child: TkTextBox(controller: _prefix, max: 12, plain: true, enabled: manage)),
                    TkKitField(label: 'Next number', child: TkTextBox(controller: _next, digits: 9, enabled: manage)),
                  ]),
                  const SizedBox(height: 9),
                  Text('Up to 12 letters, digits, -, _ or /. The number moves forward, never back, so none is given twice.', style: tkText(size: 13.5, lineHeight: 1.4, color: t.muted)),
                ],
              ),
            ),
          ),
          TkSection(title: 'Getting paid', inset: 56, children: [if (_bankRead) _bankRow()]),
          IgnorePointer(
            ignoring: !manage,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                tkOnLine(
                  TkKitField(
                    label: 'Payments connection',
                    hint: 'Paystack, Flutterwave, OPay … that takes payments for invoices.',
                    child: TkTextBox(controller: _connection, hint: 'main', plain: true, enabled: manage),
                  ),
                ),
                const SizedBox(height: 20),
                tkOnLine(
                  TkKitField(
                    label: 'Who pays the transfer fee',
                    field: false,
                    hint: fee?.$3,
                    child: TkChoiceChips<String>(label: 'Who pays the transfer fee', chips: [for (final (v, words, _) in feeChoices) (v, words)], on: _fee, onPick: (v) => setState(() => _fee = v)),
                  ),
                ),
                const SizedBox(height: 14),
                TkSection(
                  inset: 56,
                  children: [
                    TkListRow(
                      title: 'Customers may pay part of an invoice',
                      titleLines: 3,
                      icon: 'b-clock',
                      trailing: TkSwitch(label: 'Customers may pay part of an invoice', on: _part, onChanged: manage ? (v) => setState(() => _part = v) : null),
                      onTap: manage ? () => setState(() => _part = !_part) : null,
                    ),
                    TkListRow(
                      title: 'Match strong suggestions automatically',
                      titleLines: 3,
                      sub: 'Each automatic match lists its reasons on the invoice, and can be undone there.',
                      subLines: 5,
                      icon: 'b-bolt',
                      trailing: TkSwitch(label: 'Match strong suggestions automatically', on: _auto, onChanged: manage ? (v) => setState(() => _auto = v) : null),
                      onTap: manage ? () => setState(() => _auto = !_auto) : null,
                    ),
                  ],
                ),
              ],
            ),
          ),
          if (_tried && _problem != null) TkWrong(_problem!),
          if (_saveError != null) TkErrorBox(_saveError!),
          if (manage)
            tkOnLine(
              TkCta(
                label: 'Save settings',
                onTap: _busy ? null : _saveSettings,
              ),
            ),
          Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const TkSection(title: 'Credit terms'),
              TkQuiet( 'How long customers have to pay a debt you write down in chat (Ada owes 5,000). A debt is due that many days after it is recorded, and reminders go only once it is overdue.'),
              const SizedBox(height: 10),
              tkOnLine(Text('Now: ${creditTermsWords(s)}', style: tkText(size: 15.5, weight: 550, lineHeight: 1.4, color: t.text))),
              const SizedBox(height: 18),
              IgnorePointer(
                ignoring: !manage,
                child: tkOnLine(
                  TkKitField(
                    label: 'Customers have',
                    field: false,
                    hint: _choice == 'none' ? 'No reminders go.' : null,
                    child: TkChoiceChips<String>(
                      label: 'Customers have',
                      chips: const [('0', 'Same day'), ('7', '7 days'), ('14', '14 days'), ('30', '30 days'), ('none', 'No fixed time'), ('other', 'Other')],
                      on: _choice,
                      onPick: (v) => setState(() => _choice = v),
                    ),
                  ),
                ),
              ),
              if (_choice == 'other') ...[
                const SizedBox(height: 17),
                tkOnLine(TkKitField(label: 'Days', error: _other.text.isEmpty ? null : _creditProblem, child: TkTextBox(controller: _other, digits: 3, enabled: manage))),
              ],
              if (_choice != 'none') ...[
                const SizedBox(height: 17),
                IgnorePointer(
                  ignoring: !manage,
                  child: tkOnLine(
                    TkKitField(
                      label: 'Due by',
                      field: false,
                      child: DueByChips(timed: _dueAt.isNotEmpty, onPick: (v) => setState(() => _dueAt = v ? (_dueAt.isEmpty ? dueTimeFirst : _dueAt) : '')),
                    ),
                  ),
                ),
                if (_dueAt.isNotEmpty) DueRow(icon: 'b-clock', title: clockWords(_dueAt), sub: 'Lagos time', what: 'the time', onChange: manage ? _changeDueAt : null),
                if (_creditDays != null) ...[const SizedBox(height: 10), TkQuiet(creditDueLine(_creditDays, _dueAt))],
              ],
              const SizedBox(height: 10),
              TkSwitchRow(
                label: 'Also date the open debts by these terms',
                hint: 'Each from the day it was recorded. Otherwise only new debts follow them.',
                on: _applyOpen,
                onChanged: manage ? (v) => setState(() => _applyOpen = v) : null,
              ),
              if (_said.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 8), child: TkSaid([_said])),
              if (_creditError != null) Padding(padding: const EdgeInsets.only(top: 8), child: TkErrorBox(_creditError!)),
              if (manage) ...[
                const SizedBox(height: 18),
                tkOnLine(TkCta(label: 'Save credit terms', onTap: _busy || _creditProblem != null ? null : _saveCredit)),
              ],
            ],
          ),
        ],
      ],
    );
  }

  Future<void> _saveSettings() async {
    setState(() => _tried = true);
    if (_problem != null) return;
    setState(() => (_busy = true, _saveError = null));
    try {
      // A next number not changed here goes as it is now, not as it was when
      // the page opened: an invoice made since has moved it on.
      var next = int.parse(_next.text.trim());
      if (next == _int(_saved?['next_number'])) {
        next = _int((await _page.auth.transport.send('GET', '/v1/invoice-settings') as Map)['next_number']);
      }
      final out = (await _page.auth.transport.send(
        'PUT',
        '/v1/invoice-settings',
        body: {
          'prefix': _prefix.text.trim(),
          'next_number': next,
          'connection': _connection.text.trim().isEmpty ? 'main' : _connection.text.trim(),
          'fee_paid_by': _fee,
          'allow_part_payments': _part,
          'auto_match': _auto,
        },
      ) as Map).cast<String, dynamic>();
      if (mounted) {
        showTkToast(context, 'Settings saved');
        setState(() {
          _fillSettings(out);
          _tried = false;
        });
      }
    } on Object catch (e) {
      if (mounted) setState(() => _saveError = errorWords(e));
    }
    if (mounted) setState(() => _busy = false);
  }
}

/// A quantity as written: 2, or 1.5.
String _qty(Object? q) {
  final n = q as num? ?? 1;
  return n == n.roundToDouble() ? '${n.toInt()}' : '$n';
}
