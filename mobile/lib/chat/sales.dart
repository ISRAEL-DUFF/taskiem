// Sales between two parties (docs/spec/invoices-and-money-log.md §6.8;
// docs/spec/mobile-app-look.md, "Sales between two parties"): each chat's
// sales list, opened from its ⋯ menu ("Sales · 14 · ₦486,500"), and a
// sale's page holding its order, its invoice, every payment with its
// receipt and any credit note, in the order they happened.
//
// The same two pages for every kind of chat: a business and its customer's
// thread, a customer with no thread (one of their orders), two linked
// businesses (either side), and a person with a business. [SalesWith]
// says which, and where its calls go.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../api/transport.dart' show ApiError;
import '../app/auth.dart';
import '../app/you_money.dart' show RequestKey;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty, TkSearchBox, TkSoftButton;
import '../kit/market.dart' show TkSegments;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../kit/timeline.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'bills_page.dart' show openBill;
import 'cards.dart' show CardPill;
import 'groups.dart' show askSure;
import 'invoices_page.dart' show openInvoice;
import 'pay_from_wallet.dart' show WalletPays, payFromWallet;
import 'pay_transfer.dart' show InvoiceTransferSource, OrderTransferSource, payBill, pickPayWay, showTransferSheet;
import 'purchases_page.dart' show openPurchase;
import 'receipts.dart' show openCreditPage, openDocPdf, openReceiptPage;
import 'storefront_orders_page.dart' show openStorefrontOrder;
import 'words.dart' show CardTone, naira;

/// Whose sales: a customer's thread (`customer`, its id), a customer with
/// no thread (`doc`, `order:<reference>`), a linked business (`link`, the
/// link; [side] seller or buyer when both), or the person's chat with a
/// business (`person`, the chat; [business] its id, for paying an order
/// from the wallet).
class SalesWith {
  const SalesWith.customer(this.auth, this.id) : kind = 'customer', side = null, business = '', twoWay = false;
  const SalesWith.doc(this.auth, this.id) : kind = 'doc', side = null, business = '', twoWay = false;
  const SalesWith.link(this.auth, this.id, {this.side, this.twoWay = false}) : kind = 'link', business = '';
  const SalesWith.person(this.auth, this.id, {this.business = ''}) : kind = 'person', side = null, twoWay = false;

  final Auth auth;
  final String kind, id, business;
  final String? side;

  /// A link that goes both ways (its role `both`: they supply us and buy
  /// from us): the list has two sides, Sales and Purchases, and a switch.
  /// [side] then names the one to open on (a card's); none, the page
  /// chooses (the side with the newest sale).
  final bool twoWay;

  /// This link's [side] (seller or buyer).
  SalesWith onSide(String s) => SalesWith.link(auth, id, side: s, twoWay: twoWay);

  /// A page of the list (newest first, 30), or the totals alone.
  Future<SalesList> list({String? filter, String? q, String? cursor, bool summary = false}) {
    final api = auth.api;
    final f = filter == 'all' ? null : filter;
    final qq = (q ?? '').trim().isEmpty ? null : q!.trim();
    final s = summary ? 'true' : null;
    return switch (kind) {
      'customer' => api.listCustomerChatSales(id: id, filter: f, q: qq, cursor: cursor, summary: s),
      'doc' => api.listCustomerDocSales(who: id, filter: f, q: qq, cursor: cursor, summary: s),
      'link' => api.listLinkSales(link: id, side: side, filter: f, q: qq, cursor: cursor, summary: s),
      _ => api.listMySales(id: id, filter: f, q: qq, cursor: cursor, summary: s),
    };
  }

  /// One sale's page.
  Future<SalePage> sale(String sale) {
    final api = auth.api;
    return switch (kind) {
      'customer' => api.getCustomerChatSale(id: id, sale: sale),
      'doc' => api.getCustomerDocSale(who: id, sale: sale),
      'link' => api.getLinkSale(link: id, side: side, sale: sale),
      _ => api.getMySale(id: id, sale: sale),
    };
  }

  /// The totals for the chat's menu; null when they cannot be read (no
  /// right to, offline).
  Future<SaleTotals?> summary() async {
    try {
      return (await list(summary: true)).totals;
    } on Object {
      return null;
    }
  }
}

/// A card that changes a chat's sales (an order, a pay link, an invoice
/// or bill, a payment's receipt, a credit note, by its type or doc): the
/// menu's note is read again as one comes in.
bool movesSales(String? kind) => const {'order', 'pay', 'invoice', 'bill', 'purchase', 'receipt', 'credit'}.contains(kind);

/// What Invoice this order answered, in words: sent, or made and not
/// sent with why (the sale then offers Send).
String invoicedWords(OrderInvoiced r) => r.sent
    ? 'Invoice ${r.invoice.number} sent'
    : 'Invoice ${r.invoice.number} made but not sent${(r.problem ?? '').isEmpty ? '' : ': ${r.problem}'}. Send it from the sale.';

/// The note after "Sales" in a chat's menu: "14 · ₦486,500"; none before
/// the first sale. A link both ways ([bought] its buyer's side, [twoWay]):
/// how many of each, only the sides with any ("2 sales · 3 purchases",
/// "3 purchases").
String salesNote(SaleTotals? t, {SaleTotals? bought, bool twoWay = false}) {
  if (twoWay) {
    return [
      if ((t?.sales ?? 0) > 0) _things('seller', t!.sales),
      if ((bought?.sales ?? 0) > 0) _things('buyer', bought!.sales),
    ].join(' · ');
  }
  return t == null || t.sales == 0 ? '' : '${t.sales} · ${naira(t.soldKobo)}';
}

/// Opens a chat's sales list. [onSeeInChat]: back to the chat, at a message.
Future<void> openSales(BuildContext context, SalesWith rel, {ValueChanged<String>? onSeeInChat, String backLabel = 'Back to the chat'}) =>
    tkPush<void>(context, SalesListPage(rel: rel, onSeeInChat: onSeeInChat, backLabel: backLabel));

/// The sale holding [number] (an order's reference, an invoice's number),
/// opened at its page: "Invoiced as INV-0007" on an order's card, where
/// this side has no page of the invoice's own. Not found, said.
/// A link both ways with no side given: looked for on its sales, then on
/// its purchases, and opened on the side it is on.
Future<void> openSaleOf(BuildContext context, SalesWith rel, String number, {ValueChanged<String>? onSeeInChat, String backLabel = 'Back to the chat'}) async {
  try {
    final sides = rel.twoWay && rel.side == null ? [rel.onSide('seller'), rel.onSide('buyer')] : [rel];
    Sale? s;
    var on = rel;
    for (final r in sides) {
      s = (await r.list(q: number)).sales.where((x) => x.references.contains(number)).firstOrNull;
      on = r;
      if (s != null) break;
    }
    if (!context.mounted) return;
    if (s == null) return showTkToast(context, '$number isn’t among the sales here yet.', error: true);
    await tkPush<void>(context, SaleDetailPage(rel: on, sale: s.id, onSeeInChat: onSeeInChat, backLabel: backLabel));
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
  }
}

// --- words ---

const _mon = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const _monthLong = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October', 'November', 'December'];

/// Lagos time (UTC+1, no summer time).
DateTime _lagos(DateTime d) => d.toUtc().add(const Duration(hours: 1));
String _two(int n) => n.toString().padLeft(2, '0');

/// "10 Dec".
String saleDay(DateTime d) {
  final l = _lagos(d);
  return '${l.day} ${_mon[l.month - 1]}';
}

/// "21:02".
String saleClock(DateTime d) {
  final l = _lagos(d);
  return '${_two(l.hour)}:${_two(l.minute)}';
}

/// "10 Dec, 21:02".
String saleWhen(DateTime d) => '${saleDay(d)}, ${saleClock(d)}';

/// "December 2026".
String saleMonth(DateTime d) {
  final l = _lagos(d);
  return '${_monthLong[l.month - 1]} ${l.year}';
}

String _n(int n, String one, [String? many]) => '$n ${n == 1 ? one : (many ?? '${one}s')}';

/// What the sales are called on this side: sales, purchases, orders.
String _things(String side, int n) => switch (side) {
  'buyer' => _n(n, 'purchase'),
  'person' => _n(n, 'order'),
  _ => _n(n, 'sale'),
};

/// Whether a side has anything (a cancelled sale counts in no total, but
/// is still there to see).
bool _any(SalesList? l) => l != null && (l.totals.sales > 0 || l.sales.isNotEmpty);

/// The side a link both ways opens on, from each side's first page: the
/// only one with anything, else the one whose newest sale is newer; the
/// sales when neither has any (or they tie).
String landingSide(SalesList? sold, SalesList? bought) {
  final a = _any(sold), b = _any(bought);
  if (a != b) return b ? 'buyer' : 'seller';
  if (!a) return 'seller';
  final ta = sold!.sales.firstOrNull?.at, tb = bought!.sales.firstOrNull?.at;
  if (tb == null) return 'seller';
  return ta == null || tb.isAfter(ta) ? 'buyer' : 'seller';
}

/// A sale's state in words, and its colour: something to pay amber, paid
/// green, cancelled grey.
({String words, Color? ink}) saleState(BuildContext context, Sale s) {
  final look = TkLook.of(context);
  return switch (s.state) {
    'paid' => (words: 'Paid', ink: look.limeInk),
    'part_paid' => (words: '${naira(s.leftKobo)} left', ink: look.orangeInk),
    'cancelled' => (words: 'Cancelled', ink: null),
    _ => (words: 'To pay', ink: look.orangeInk),
  };
}

const _filters = [('all', 'All'), ('to_pay', 'To pay'), ('part_paid', 'Part paid'), ('paid', 'Paid'), ('cancelled', 'Cancelled')];

String _empty(String filter, String q) {
  if (q.trim().isNotEmpty) return 'No sale matches “${q.trim()}”';
  return switch (filter) {
    'to_pay' => 'Nothing to pay',
    'part_paid' => 'Nothing part paid',
    'paid' => 'Nothing paid yet',
    'cancelled' => 'Nothing cancelled',
    _ => 'No sales yet',
  };
}

// --- the list ---

class SalesListPage extends StatefulWidget {
  const SalesListPage({super.key, required this.rel, this.onSeeInChat, this.backLabel = 'Back to the chat'});
  final SalesWith rel;
  final ValueChanged<String>? onSeeInChat;
  final String backLabel;

  @override
  State<SalesListPage> createState() => _SalesListPageState();
}

class _SalesListPageState extends State<SalesListPage> {
  final _q = TextEditingController();
  Timer? _typed;
  String _filter = 'all';
  SalesList? _head;
  List<Sale> _sales = const [];
  String? _next;
  bool _more = false;
  bool _loading = true;
  bool _paging = false;
  String? _error;
  int _asked = 0;

  // A link both ways: each side's first page (All, no words), for the
  // head's counts and the side to open on; [_side] the one shown, kept
  // while the page is open.
  final _firsts = <String, SalesList>{};
  String? _side;

  bool get _two => widget.rel.twoWay;
  SalesWith get _rel => _two ? widget.rel.onSide(_side ?? widget.rel.side ?? 'seller') : widget.rel;

  @override
  void initState() {
    super.initState();
    _two ? _land() : _load();
  }

  /// Both sides read at once; the side to show chosen once ([landingSide],
  /// or the card's), kept after.
  Future<void> _land() async {
    final asked = ++_asked;
    setState(() => _loading = true);
    Object? failed;
    Future<SalesList?> read(String side) => widget.rel.onSide(side).list(filter: _filter, q: _q.text).then<SalesList?>((r) => r, onError: (Object e) {
      failed = e;
      return null;
    });
    final got = await Future.wait([read('seller'), read('buyer')]);
    if (!mounted || asked != _asked) return;
    final plain = _filter == 'all' && _q.text.trim().isEmpty;
    if (plain) {
      for (final (i, side) in const ['seller', 'buyer'].indexed) {
        if (got[i] != null) _firsts[side] = got[i]!;
      }
    }
    final side = _side ?? widget.rel.side ?? landingSide(got[0], got[1]);
    final r = got[side == 'buyer' ? 1 : 0];
    setState(() {
      _side = side;
      _loading = false;
      if (r != null) {
        (_head = r, _sales = r.sales, _next = r.next, _more = r.more, _error = null);
      } else {
        _error = errorWords(failed ?? 'The sales could not be read');
      }
    });
    if (r == null && _head != null && mounted) showTkToast(context, _error!, error: true);
  }

  /// The switch: the other side, from what was read as the page opened
  /// when nothing narrows it.
  void _pickSide(String side) {
    if (side == _side) return;
    final kept = _filter == 'all' && _q.text.trim().isEmpty ? _firsts[side] : null;
    setState(() {
      _side = side;
      if (kept != null) (_head = kept, _sales = kept.sales, _next = kept.next, _more = kept.more, _error = null);
    });
    if (kept == null) _load();
  }

  @override
  void dispose() {
    _typed?.cancel();
    _q.dispose();
    super.dispose();
  }

  /// The first page for the filter and words now; a slower answer to an
  /// earlier ask is dropped.
  Future<void> _load() async {
    final asked = ++_asked;
    setState(() => _loading = true);
    try {
      final r = await _rel.list(filter: _filter, q: _q.text);
      if (!mounted || asked != _asked) return;
      if (_two && _filter == 'all' && _q.text.trim().isEmpty) _firsts[_side ?? 'seller'] = r;
      setState(() => (_head = r, _sales = r.sales, _next = r.next, _more = r.more, _error = null, _loading = false));
    } on Object catch (e) {
      if (!mounted || asked != _asked) return;
      // A page shown: kept as it was, the failure said.
      if (_head != null) showTkToast(context, errorWords(e), error: true);
      setState(() => (_error = errorWords(e), _loading = false));
    }
  }

  Future<void> _showMore() async {
    if (_paging || _next == null) return;
    final asked = _asked;
    setState(() => _paging = true);
    try {
      final r = await _rel.list(filter: _filter, q: _q.text, cursor: _next);
      if (!mounted || asked != _asked) return;
      setState(() => (_sales = [..._sales, ...r.sales], _next = r.next, _more = r.more));
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _paging = false);
  }

  void _typing(String _) {
    _typed?.cancel();
    _typed = Timer(const Duration(milliseconds: 350), _load);
  }

  Future<void> _open(Sale s) async {
    await tkPush<void>(context, SaleDetailPage(rel: _rel, sale: s.id, onSeeInChat: widget.onSeeInChat, backLabel: 'Back to ${_title ?? 'Sales'}'));
    // Paid, invoiced or reminded there: read again.
    if (mounted) unawaited(_two ? _land() : _load());
  }

  /// The head's title: "With Vedhub" on a link both ways, else the
  /// server's ("Sales to Vedhub").
  String? get _title => _two && _head != null ? 'With ${_head!.titleParty}' : _head?.title;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final h = _head;
    final side = h?.side ?? 'seller';
    final seller = side == 'seller';
    final buyer = side == 'buyer';
    final tt = h?.totals;
    var since = h?.since;
    var sub = h == null ? null : (since == null ? _things(side, tt!.sales) : '${_things(side, tt!.sales)} since ${saleMonth(since)}');
    // A link both ways: how many of each, since the first of either; the
    // switch while either side has anything; one empty page when neither.
    final sold = _firsts['seller'], bought = _firsts['buyer'];
    final two = _two && h != null;
    final none = two && !_any(sold) && !_any(bought) && _filter == 'all' && _q.text.trim().isEmpty;
    final emptySide = two && !none && !_any(_firsts[side]) && _filter == 'all' && _q.text.trim().isEmpty;
    if (two) {
      final words = salesNote(sold?.totals, bought: bought?.totals, twoWay: true);
      final firsts = [sold?.since, bought?.since].whereType<DateTime>().toList()..sort();
      since = firsts.firstOrNull;
      sub = words.isEmpty ? null : (since == null ? words : '$words since ${saleMonth(since)}');
    }
    final party = h?.titleParty ?? '';
    // Newest first, by month.
    final months = <String, List<Sale>>{};
    for (final s in _sales) {
      (months[saleMonth(s.at)] ??= []).add(s);
    }
    return TkPageScreen(
      title: _title ?? 'Sales',
      sub: sub,
      backLabel: widget.backLabel,
      onRefresh: _two ? _land : _load,
      children: [
        if (none)
          TkEmpty(icon: 'b-bag', title: 'No sales or purchases with $party yet')
        else ...[
        if (two)
          TkSegments<String>(
            label: 'Sales or purchases',
            segments: const [('seller', 'Sales'), ('buyer', 'Purchases')],
            on: side,
            onPick: _pickSide,
            padding: EdgeInsets.zero,
          ),
        if (emptySide)
          TkEmpty(icon: buyer ? 'b-truck' : 'b-bag', title: buyer ? 'No purchases from $party yet' : 'No sales to $party yet')
        else ...[
        if (tt != null)
          TkStatTiles(
            [
              (label: seller ? 'Sold' : (side == 'person' ? 'Ordered' : 'Bought'), ink: t.text, value: naira(tt.soldKobo), line: _things(side, tt.sales)),
              (label: buyer ? 'You paid' : 'Paid', ink: t.text, value: naira(tt.paidKobo), line: _n(tt.receipts, 'receipt')),
              (label: seller ? 'Still owed' : (buyer ? 'You still owe' : 'Still to pay'), ink: t.text, value: naira(tt.owedKobo), line: buyer ? _n(tt.owedSales, 'bill') : _things(side, tt.owedSales)),
              (label: seller ? 'Their credit with you' : 'Your credit with them', ink: t.text, value: naira(tt.creditKobo), line: _n(tt.creditNotes, 'credit note')),
            ],
            warn: {if (tt.owedKobo > 0) 2},
          ),
        Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TkSearchBox(controller: _q, hint: 'Search a reference, item or amount', margin: const EdgeInsets.only(bottom: 10), onChanged: _typing),
            TkChips<String>(
              label: 'Show',
              padding: EdgeInsets.zero,
              chips: _filters,
              on: _filter,
              onPick: (f) {
                if (f == _filter) return;
                setState(() => _filter = f);
                _load();
              },
            ),
          ],
        ),
        if (_error != null && _sales.isEmpty)
          TkEmpty(icon: 'b-alert', title: _error!)
        else if (_loading && h == null)
          Text('Reading the sales…', style: tkHint(t))
        else if (_sales.isEmpty)
          TkEmpty(icon: 'b-bag', title: _empty(_filter, _q.text))
        else ...[
          for (final m in months.entries)
            TkSection(
              title: m.key,
              children: [
                for (final s in m.value)
                  Builder(
                    builder: (context) {
                      final st = saleState(context, s);
                      // A purchase: our order's number, then theirs ("their INV-0001").
                      final refs = [
                        for (final (i, r) in s.references.indexed) buyer && (s.kind != 'order' || i > 0) ? 'their $r' : r,
                      ].join(' · ');
                      return TkListRow(
                        title: s.what,
                        sub: refs.isEmpty ? saleDay(s.at) : '$refs · ${saleDay(s.at)}',
                        titleLines: 6,
                        subLines: 6,
                        icon: s.kind == 'order' ? (buyer ? 'b-truck' : 'b-bag') : 'b-file',
                        amountKobo: s.amountKobo,
                        amountStruck: s.state == 'cancelled',
                        amountSub: st.words,
                        amountSubColor: st.ink,
                        chevron: false,
                        semanticsLabel: '${s.what}, $refs, ${saleDay(s.at)}, ${naira(s.amountKobo)}, ${st.words}',
                        onTap: () => _open(s),
                      );
                    },
                  ),
              ],
            ),
          if (_more)
            Align(
              alignment: Alignment.center,
              child: TkSmallButton(label: _paging ? 'Reading…' : 'Show more', onPressed: _paging ? null : _showMore),
            ),
        ],
        ],
        ],
      ],
    );
  }
}

// --- one sale ---

class SaleDetailPage extends StatefulWidget {
  const SaleDetailPage({super.key, required this.rel, required this.sale, this.onSeeInChat, this.backLabel = 'Back to Sales'});
  final SalesWith rel;
  final String sale;
  final ValueChanged<String>? onSeeInChat;
  final String backLabel;

  @override
  State<SaleDetailPage> createState() => _SaleDetailPageState();
}

class _SaleDetailPageState extends State<SaleDetailPage> {
  SalePage? _page;
  String? _error;
  bool _busy = false;

  Auth get _auth => widget.rel.auth;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final p = await widget.rel.sale(widget.sale);
      if (mounted) setState(() => (_page = p, _error = null));
    } on Object catch (e) {
      if (!mounted) return;
      // A page shown: kept as it was, the failure said.
      if (_page != null) showTkToast(context, errorWords(e), error: true);
      setState(() => _error = errorWords(e));
    }
  }

  /// The newest step that came in a message: where See in chat goes.
  String? get _message => _page?.steps.reversed.where((s) => (s.messageId ?? '').isNotEmpty).firstOrNull?.messageId;

  Future<void> _download() async {
    final p = _page;
    if (p == null) return;
    await openDocPdf(context, _auth, p.pdfPath, p.title, from: p.titleParty);
  }

  Future<void> _run(Future<void> Function() f) async {
    if (_busy) return;
    setState(() => _busy = true);
    try {
      await f();
    } on ApiError catch (e) {
      if (mounted) showTkToast(context, e.message, error: true);
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
    if (mounted) setState(() => _busy = false);
  }

  /// One key a send: a second tap while the first is answered (or a
  /// retry of one that got no answer) sends once (POST /v1/invoices/{id}/send).
  final _sendKey = RequestKey(prefix: 'send');

  Future<void> _sendInvoice(String path, String invoice, String done) => _run(() async {
    await _auth.transport.send('POST', path, body: const {}, headers: {'Idempotency-Key': _sendKey.of({'invoice': invoice, 'path': path})});
    _sendKey.done();
    if (mounted) showTkToast(context, done);
    await _load();
  });

  /// The invoice's number, from the sale's steps.
  String _numberOf(String invoice) => _page?.steps.where((s) => s.doc?.type == 'invoice' && s.doc?.id == invoice).lastOrNull?.doc?.number ?? 'the invoice';

  /// What is left to pay, on a line of its own where a sheet asks first.
  (String, String)? get _leftSum => (_page?.leftKobo ?? 0) > 0 ? ('Left to pay', naira(_page!.leftKobo)) : null;

  /// Remind them: asked first, then the invoice sent again.
  Future<void> _remind(SalePageActionsRemind r) async {
    if (_busy) return;
    final who = _page?.titleParty ?? 'them';
    final number = _numberOf(r.invoiceId);
    final yes = await askSure(context, title: 'Send $number to $who again?', ok: 'Send again', face: _page?.titleParty, icon: 'b-receipt', sum: _leftSum);
    if (!yes || !mounted) return;
    await _sendInvoice(r.path, r.invoiceId, 'Sent again to $who');
  }

  /// Send invoice: the order's invoice made and not sent yet, asked first.
  Future<void> _send(SalePageActionsSend a) async {
    if (_busy) return;
    final who = _page?.titleParty ?? 'them';
    final number = _numberOf(a.invoiceId);
    final yes = await askSure(context, title: 'Send $number to $who?', ok: 'Send invoice', face: _page?.titleParty, icon: 'b-receipt', sum: _leftSum);
    if (!yes || !mounted) return;
    await _sendInvoice(a.path, a.invoiceId, '$number sent to $who');
  }

  /// Invoice this order: asked first, made and sent, the page read again.
  Future<void> _invoiceOrder(SalePageActionsInvoiceOrder o) async {
    final p = _page;
    final yes = await askSure(
      context,
      title: 'Invoice order ${o.orderReference}?',
      body: 'An invoice of what is left to pay, sent to ${p?.titleParty ?? 'the customer'}.',
      ok: 'Send the invoice',
      face: _page?.titleParty,
      icon: 'b-receipt',
      sum: _leftSum,
    );
    if (!yes || !mounted) return;
    await _run(() async {
      final r = await _auth.api.invoiceStorefrontOrder(body: const InvoiceStorefrontOrderRequest(), reference: o.orderReference);
      if (mounted) showTkToast(context, invoicedWords(r), error: !r.sent);
      await _load();
    });
  }

  /// Pay: a linked bill as on its card (by transfer or from the wallet);
  /// the person's invoice or order by transfer or from their wallet, as
  /// its card's two ways.
  Future<void> _pay(SalePageActionsPay pay) async {
    final p = _page!;
    final rel = widget.rel;
    if (pay.billId != null) {
      await payBill(context, auth: _auth, bill: pay.billId!, onSent: _load, onHowToPay: (c, id) => openBill(c, _auth, id));
      if (mounted) await _load();
      return;
    }
    final invoice = pay.invoiceId, order = pay.orderReference;
    if (invoice == null && order == null) return;
    final wallet = invoice != null
        ? WalletPays.invoice(chat: rel.id, invoice: invoice, what: p.title)
        : (rel.business.isEmpty ? null : WalletPays.order(business: rel.business, reference: order!, what: p.title));
    final way = wallet == null ? 'transfer' : await pickPayWay(context, title: 'Pay ${naira(pay.amountKobo)}', sub: p.titleParty.isEmpty ? '' : 'To ${p.titleParty}', ways: const ['transfer', 'wallet'], customer: true);
    if (way == null || !mounted) return;
    if (way == 'wallet') {
      await payFromWallet(context, _auth, wallet!, amountKobo: pay.amountKobo);
    } else {
      await showTransferSheet(
        context,
        source: invoice != null ? InvoiceTransferSource(_auth, chat: rel.id, invoice: invoice, number: p.references.lastOrNull ?? '') : OrderTransferSource(_auth, chat: rel.id, order: order!),
        title: 'Pay ${p.titleParty}',
        onWallet: wallet == null ? null : (s) => unawaited(payFromWallet(context, _auth, wallet, amountKobo: s.leftKobo > 0 ? s.leftKobo : pay.amountKobo)),
      );
    }
    if (mounted) await _load();
  }

  /// A step's document: its own page where this side has one, else its PDF.
  Future<void> _openDoc(SaleStep st, SaleStepDoc d) async {
    final p = _page!;
    final side = p.side;
    final rel = widget.rel;
    Future<void> pdf() async {
      final path = d.pdfPath;
      if (path == null || path.isEmpty) return;
      await openDocPdf(context, _auth, path, d.number, from: p.titleParty);
    }

    await _run(() async {
      switch (d.type) {
        case 'order' when side == 'seller':
          openStorefrontOrder(context, _auth, d.number);
        case 'purchase':
          await openPurchase(context, _auth, d.id);
        case 'invoice' when side == 'seller':
          await openInvoice(context, _auth, d.id);
        case 'bill':
          await openBill(context, _auth, d.id);
        case 'receipt' when side == 'seller':
          final r = await _auth.api.getReceipt(id: d.id);
          if (mounted) await openReceiptPage(context, _auth, r, business: _auth.me?.tenantName ?? '', from: p.titleParty, pdfPath: d.pdfPath);
        case 'receipt' when side == 'person':
          final r = await _auth.api.getMyReceipt(id: rel.id, receipt: d.id);
          if (mounted) await openReceiptPage(context, _auth, r, business: p.titleParty, from: 'You', pdfPath: d.pdfPath);
        case 'credit' when side == 'seller':
          final c = await _auth.api.getCreditNote(id: d.id);
          if (mounted) await openCreditPage(context, _auth, c, business: _auth.me?.tenantName ?? '', words: st.words ?? '', pdfPath: d.pdfPath);
        case 'credit' when side == 'person':
          final c = await _auth.api.getMyCreditNote(id: rel.id, credit: d.id);
          if (mounted) await openCreditPage(context, _auth, c, business: p.titleParty, words: st.words ?? '', pdfPath: d.pdfPath);
        default:
          await pdf();
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final p = _page;
    if (p == null) {
      return TkPageScreen(
        title: 'Sale',
        backLabel: widget.backLabel,
        onRefresh: _load,
        children: [_error != null ? TkEmpty(icon: 'b-alert', title: _error!) : Text('Reading the sale…', style: tkHint(t))],
      );
    }
    final a = p.actions;
    final seeInChat = widget.onSeeInChat != null && (p.chat?.id ?? '').isNotEmpty;
    final message = _message;
    final Widget primary = a.pay != null
        ? TkCta(label: 'Pay ${naira(a.pay!.amountKobo)}', icon: 'b-wallet', waits: false, onTap: _busy ? null : () => unawaited(_pay(a.pay!)))
        : a.send != null
        ? TkCta(label: 'Send invoice', icon: 'b-send', waits: false, onTap: _busy ? null : () => unawaited(_send(a.send!)))
        : a.remind != null
        ? TkCta(label: 'Remind them', icon: 'b-bell', waits: false, onTap: _busy ? null : () => unawaited(_remind(a.remind!)))
        : a.invoiceOrder != null
        ? TkCta(label: 'Invoice this order', icon: 'b-file', waits: false, onTap: _busy ? null : () => unawaited(_invoiceOrder(a.invoiceOrder!)))
        : TkCta(label: 'Download all', icon: 'b-download', waits: false, onTap: _download);
    final downloadInMenu = a.pay != null || a.send != null || a.remind != null || a.invoiceOrder != null;
    final foot = seeInChat
        ? TkButtonRow([
            // Off (dimmed) when no step of it came in a message.
            Opacity(
              opacity: message == null ? 0.45 : 1,
              child: ConstrainedBox(
                constraints: const BoxConstraints(minHeight: 56),
                child: TkSoftButton(
                  label: 'See in chat',
                  icon: 'b-chat',
                  semanticsLabel: message == null ? 'See in chat: not in the chat' : 'See in chat',
                  onTap: message == null ? null : () => widget.onSeeInChat!(message),
                ),
              ),
            ),
            primary,
          ])
        : primary;
    final whereWords = switch (p.side) {
      'buyer' => 'Purchase from ${p.titleParty}',
      'person' => 'Your order with ${p.titleParty}',
      _ => 'Sale to ${p.titleParty}',
    };
    return TkPageScreen(
      title: p.title,
      sub: '$whereWords · ${saleDay(p.at)}',
      backLabel: widget.backLabel,
      onRefresh: _load,
      menu: [if (downloadInMenu) ('Download all', () => unawaited(_download()))],
      foot: foot,
      children: [
        _top(context, p),
        TkSection(
          title: 'What happened',
          children: [
            TkTimeline(steps: [for (final s in p.steps) _step(context, p, s)]),
          ],
        ),
        if (p.leftKobo > 0 && p.state != 'cancelled')
          TkSection(
            inset: 56,
            children: [TkListRow(title: p.side == 'buyer' ? 'You still owe' : 'Still to pay', titleLines: 2, icon: 'b-wallet', amountKobo: p.leftKobo, chevron: false)],
          ),
      ],
    );
  }

  /// What it was, its figure, its state, and the bar of its stages.
  Widget _top(BuildContext context, SalePage p) {
    final t = TkTheme.tokens(context);
    final cancelled = p.state == 'cancelled';
    final (pill, tone) = switch (p.state) {
      'paid' => ('Paid in full', CardTone.lime),
      'cancelled' => ('Cancelled', CardTone.plain),
      _ => (p.side == 'buyer' ? 'You still owe ${naira(p.leftKobo)}' : '${naira(p.leftKobo)} still to pay', CardTone.warn),
    };
    // The buyer was billed; the seller invoiced.
    final billed = p.side == 'buyer';
    final paidStage = cancelled
        ? (label: 'Cancelled', fill: 0.0, faint: false)
        : switch (p.paid) {
            'full' => (label: 'Paid', fill: 1.0, faint: false),
            'part' => (label: 'Part paid', fill: 0.5, faint: false),
            _ => (label: 'Not paid', fill: 0.0, faint: false),
          };
    final stages = <TkBarStage>[
      p.ordered ? (label: 'Ordered', fill: 1.0, faint: false) : (label: 'No order', fill: 1.0, faint: true),
      p.invoiced ? (label: billed ? 'Billed' : 'Invoiced', fill: 1.0, faint: false) : (label: billed ? 'Not billed' : 'Not invoiced', fill: 0.0, faint: false),
      paidStage,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(p.what, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
        const SizedBox(height: 2),
        FittedBox(
          fit: BoxFit.scaleDown,
          alignment: Alignment.centerLeft,
          child: Text(
            naira(p.amountKobo),
            maxLines: 1,
            style: tkFigure(context, color: cancelled ? t.muted : null).copyWith(decoration: cancelled ? TextDecoration.lineThrough : null, decorationColor: t.muted),
          ),
        ),
        const SizedBox(height: 6),
        CardPill(pill, tone),
        const SizedBox(height: 14),
        TkStageBar(stages: stages, label: [for (final s in stages) s.label].join(', ')),
      ],
    );
  }

  TkTimelineStep _step(BuildContext context, SalePage p, SaleStep s) {
    final d = s.doc;
    final voided = d?.voided == true;
    final icon = switch (s.kind) {
      'order' => 'b-bag',
      'invoice' => 'b-file',
      'payment' => 'b-receipt',
      'credit' => 'b-card',
      _ => 'b-x',
    };
    // The order's invoice made and not sent yet: not done, said so.
    final notSent = s.kind == 'invoice' && s.state == 'not_sent';
    final done = !voided && !notSent && (s.kind == 'order' || s.kind == 'invoice' || s.kind == 'payment');
    final rows = <({String label, int amountKobo})>[
      if (s.kind == 'order' || (s.kind == 'invoice' && !p.ordered)) for (final l in s.lines ?? const <SaleLine>[]) (label: l.text, amountKobo: l.amountKobo),
      // A total under its lines says it twice: the lines are enough.
      for (final r in s.rows ?? const <SaleStepRowsItem>[])
        if (!(r.label == 'Total' && (s.kind == 'order' || (s.kind == 'invoice' && !p.ordered)) && (s.lines ?? const []).isNotEmpty)) (label: r.label, amountKobo: r.amountKobo),
    ];
    final open = d == null
        ? null
        : switch (d.type) {
            'order' => 'View order',
            'purchase' => 'View purchase order',
            'invoice' => 'View invoice',
            'bill' => 'View bill',
            'receipt' => 'View receipt',
            'credit' => 'View credit note',
            _ => 'View',
          };
    return (
      icon: icon,
      done: done,
      title: s.title,
      time: saleWhen(s.at),
      body: [
        if (notSent) TkStepWords('Not sent yet', color: TkLook.of(context).orangeInk),
        if ((s.words ?? '').isNotEmpty) TkStepWords(s.words!),
        if ((s.progress ?? const []).isNotEmpty) TkProgressChips(chips: [for (final (i, x) in s.progress!.indexed) (words: _progressWords(x, first: i == 0), on: !const {'cancelled', 'refund_due', 'refunded', 'declined'}.contains(x.status))]),
        if (d != null || rows.isNotEmpty)
          TkDocBox(
            rows: rows,
            head: d == null || (d.label ?? '').isEmpty ? null : (label: d.label!, value: d.number),
            voided: voided,
            open: open,
            semantics: open == null || d == null ? null : '$open ${d.number}',
            onOpen: d == null ? null : () => unawaited(_openDoc(s, d)),
          ),
      ],
    );
  }
}

/// An order's status as its chip says it: "Placed", "Accepted 21:10".
String _progressWords(SaleStepProgressItem x, {required bool first}) {
  final w = switch (x.status) {
    'received' => 'Placed',
    'awaiting_payment' => 'Waiting for payment',
    'paid' => 'Paid',
    'accepted' => 'Accepted',
    'ready' => 'Ready',
    'dispatched' || 'on_the_way' => 'On the way',
    'picked_up' => 'Picked up',
    'arrived' => 'At the door',
    'delivered' || 'completed' => 'Delivered',
    'cancelled' => 'Cancelled',
    'refund_due' => 'Refund due',
    'refunded' => 'Refunded',
    final s => s.isEmpty ? '' : '${s[0].toUpperCase()}${s.substring(1).replaceAll('_', ' ')}',
  };
  return first && x.status == 'received' ? w : '$w ${saleClock(x.at)}';
}
