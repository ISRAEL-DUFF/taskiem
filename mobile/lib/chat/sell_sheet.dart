// Staff who work from chat (M6 part S; web/src/pages/ChatStaff.tsx
// SellSheet, HandoverSheet, SizedRow; lib/staff.ts): a counter sale as the
// order sheet looks (the items with steppers, the pine bag, then how it
// was paid), recorded as the Stock page's sales are (POST /v1/stock/sales);
// and the shift handed over: what was sold, the cash counted, a note.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/transport.dart';
import '../app/auth.dart';
import '../app/session.dart' show uuid4;
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show CloseSoon, TkStepper, errorWords, nairaKobo;
import '../kit/kit.dart';
import '../kit/list.dart';
import '../kit/look.dart' show TkBill;
import '../kit/mobile.dart' show TkFormGroup, TkFormSheet, TkListRow, TkSection, tkPush;
import '../kit/motion.dart';
import '../kit/open.dart';
import '../kit/open_money.dart';
import '../kit/page.dart' show TkPageScreen;
import '../kit/sheet.dart';
import '../kit/shop_art.dart' show TkGoodsArt;
import '../theme/look.dart';
import '../theme/theme.dart';
import 'approve.dart' show TkTextBox;
import 'sizes_forms.dart' show choicesOf, keyOf, sizesOf, variantLabel, variantOf, Variant;
import 'product_form.dart' show hasSizes, sizesWords;
import 'tools.dart' show tileLetters;
import 'words.dart' show naira;

List<Map<String, dynamic>> _maps(Object? v) => (v as List? ?? const []).whereType<Map<String, dynamic>>().toList();
int? _int(Object? v) => (v as num?)?.toInt();

/// staff.ts saleOf: the sale's lines, its total, and how many things.
({List<({Map<String, dynamic> item, int quantity})> lines, int total, String count}) saleOf(List<Map<String, dynamic>> items, Map<String, int> qty) {
  final lines = [
    for (final it in items)
      if ((qty[it['id']] ?? 0) > 0) (item: it, quantity: qty[it['id']]!),
  ];
  final total = lines.fold<int>(0, (n, l) => n + l.quantity * (_int(l.item['price_kobo']) ?? 0));
  final things = lines.fold<int>(0, (n, l) => n + l.quantity);
  return (lines: lines, total: total, count: things == 0 ? 'Nothing yet' : (things == 1 ? '1 thing' : '$things things'));
}

/// staff.ts cashWords: "As sold", "₦500 short", "₦200 over".
String cashWords(int counted, int sold) => counted == sold ? 'As sold' : (counted < sold ? '${naira(sold - counted)} short' : '${naira(counted - sold)} over');

/// variants.ts pickable: a choice's values still to be picked, given the
/// others picked: on sale, with some left (or no count kept).
Set<String> pickable(List<Map<String, dynamic>> items, String product, String choice, Variant picked) {
  final out = <String>{};
  for (final v in sizesOf(items, product)) {
    final vv = variantOf(v);
    final n = _int(v['stock']);
    if (vv == null || (n != null && n <= 0)) continue;
    final fits = picked.entries.every((e) => e.key == choice || vv[e.key] == e.value);
    final x = vv[choice];
    if (fits && x != null && x.isNotEmpty) out.add(x);
  }
  return out;
}

/// variants.ts findSize: the size a pick names, when on sale.
Map<String, dynamic>? findSize(List<Map<String, dynamic>> items, String product, Variant picked) {
  final k = keyOf(picked);
  return sizesOf(items, product).where((v) => variantOf(v) != null && keyOf(variantOf(v)!) == k).firstOrNull;
}

const _hows = [('cash', 'Cash'), ('transfer', 'Transfer'), ('pos', 'POS')];

/// Opens Sell; the future ends when it closes.
Future<void> showSellSheet(BuildContext context, {required Auth auth, VoidCallback? onSold, bool inChat = false, String? first}) =>
    showTkSheet<void>(context, (_) => TkAppLook(child: SellSheet(auth: auth, onSold: onSold, inChat: inChat, first: first)));

class SellSheet extends StatelessWidget {
  const SellSheet({super.key, required this.auth, this.onSold, this.inChat = false, this.first});
  final Auth auth;
  final VoidCallback? onSold;

  /// Opened from the Taskiem chat: the sale stays there as its Sale card
  /// (sale_card.dart), in place of the passing tick.
  final bool inChat;

  /// The thing chosen before it opened (its id): first in the list, one of
  /// it already added; of one with sizes, its sizes open.
  final String? first;

  // The open look, whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _SellSheetOpen(this));
}

class _SellSheetOpen extends StatefulWidget {
  const _SellSheetOpen(this.page);
  final SellSheet page;

  @override
  State<_SellSheetOpen> createState() => _SellSheetState();
}

class _SellSheetState extends State<_SellSheetOpen> with CloseSoon {
  SellSheet get _page => widget.page;
  List<Map<String, dynamic>>? _items;
  String? _loadError;
  final _qty = <String, int>{};
  final _search = TextEditingController();
  String? _done;

  /// One sale, one key: the same sale tried again is recorded once; a
  /// changed one (other things, or paid another way) is new.
  final _keys = <String, String>{};

  Transport get _t => _page.auth.transport;

  @override
  void initState() {
    super.initState();
    _search.addListener(() => setState(() {}));
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await _t.send('GET', '/v1/stock') as Map<String, dynamic>;
      _items = _maps(r['items']).where((x) => x['price_kobo'] != null && x['available'] == true).toList();
      _begin();
    } on Object catch (e) {
      _loadError = errorWords(e);
    }
    if (mounted) setState(() {});
  }

  /// [SellSheet.first] put on the sale.
  void _begin() {
    final all = _items!;
    final at = _page.first == null ? -1 : all.indexWhere((x) => x['id'] == _page.first);
    if (at < 0) return;
    final it = all.removeAt(at);
    all.insert(0, it);
    if (!hasSizes(it)) {
      _qty[it['id'] as String] = 1;
      return;
    }
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) unawaited(_choose(it, all));
    });
  }

  /// A product's sizes and colours, on a sheet over this one.
  Future<void> _choose(Map<String, dynamic> it, List<Map<String, dynamic>> all) => showTkOpenSheet<void>(
    context,
    (_) => _SizeSheet(product: it, all: all, qty: _qty, first: sizesOf(all, it['id'] as String).where((v) => (_qty[v['id']] ?? 0) > 0).firstOrNull, onSet: _set),
  );

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  void _set(Map<String, dynamic> it, int n) => setState(() => _qty[it['id'] as String] = n < 0 ? 0 : n);

  /// Records the sale paid [how]; what goes wrong is the sheet's to say.
  Future<void> _record(String how) async {
    final sale = saleOf(_items ?? const [], _qty);
    final sig = '${[for (final l in sale.lines) '${l.item['id']}:${l.quantity}']}|$how';
    final key = _keys[sig] ??= 'sell-${uuid4()}';
    await _t.send(
      'POST',
      '/v1/stock/sales',
      body: {
        'lines': [
          for (final l in sale.lines) {'item_id': l.item['id'], 'quantity': l.quantity},
        ],
        'paid_how': how,
        if (_page.inChat) 'in_chat': true,
      },
      headers: {'Idempotency-Key': key},
    );
  }

  /// A sale on its way to being recorded, its sheet put away or not.
  bool _recording = false;

  /// How it was paid, on a sheet over this one. Put away while the sale is
  /// being recorded, the sale is still said, or why it was not
  /// ([showTkOpenSheet]).
  Future<void> _next() async {
    final sale = saleOf(_items ?? const [], _qty);
    final sold = await showTkOpenSheet<bool>(
      context,
      (_) => _PaidSheet(
        sale: sale,
        record: (how) async {
          if (mounted) setState(() => _recording = true);
          try {
            await _record(how);
          } finally {
            if (mounted) setState(() => _recording = false);
          }
          _page.onSold?.call();
        },
      ),
    );
    if (sold == true) _sold(sale.total);
  }

  /// The sale recorded: said, and the sheet goes.
  void _sold(int total) {
    if (!mounted || _done != null) return;
    if (_page.inChat) {
      // Its card in the chat says it: the sheet goes at once.
      final route = ModalRoute.of(context);
      if (route != null && !route.isCurrent) {
        // A size sheet opened over it meanwhile stays.
        if (route.isActive) Navigator.of(context).removeRoute(route);
        return;
      }
      unawaited(Navigator.of(context).maybePop());
      return;
    }
    setState(() => _done = 'Sold: ${naira(total)}');
    closeSoon();
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final items = _items;
    final sale = saleOf(items ?? const [], _qty);
    return TkSheet(
      title: 'Sell',
      whole: true,
      overlay: _done == null ? null : TkSavedTick(words: _done!),
      footer: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const TkOpenLine(),
          const SizedBox(height: 12),
          Semantics(
            container: true,
            liveRegion: true,
            child: tkOnLine(
              Row(
                children: [
                  Text(sale.count, style: tkText(size: 15.5, color: t.muted)),
                  const SizedBox(width: 12),
                  Expanded(child: FittedBox(fit: BoxFit.scaleDown, alignment: Alignment.centerRight, child: Text(naira(sale.total), style: tkOpenAmount(size: 26, weight: 700, color: t.text)))),
                ],
              ),
            ),
          ),
          const SizedBox(height: 10),
          TkCta(label: _recording ? 'Recording…' : 'Next', waits: false, onTap: sale.lines.isEmpty || _done != null || _recording ? null : _next),
        ],
      ),
      body: items == null
          ? ListView(
              children: [
                if (_loadError != null)
                  Padding(padding: const EdgeInsets.symmetric(horizontal: 20), child: TkErrorBox(_loadError!))
                else
                  const TkLoading(label: 'Loading what you sell…'),
              ],
            )
          : items.isEmpty
          ? ListView(
              children: const [TkEmpty(icon: 'box', title: 'Nothing with a price yet', line: 'Give your products a price to sell them here.')],
            )
          : _pick(items),
    );
  }

  Widget _pick(List<Map<String, dynamic>> items) {
    final q = _search.text.trim().toLowerCase();
    // A product's sizes and colours are picked under it, not listed apart.
    final shown = items.where((it) => it['variant_of'] == null && (q.isEmpty || (it['name'] as String? ?? '').toLowerCase().contains(q))).toList();
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 0, 16, 24),
      children: [
        TkSearchBox(key: const ValueKey('search'), controller: _search, hint: 'Search what you sell', margin: const EdgeInsets.fromLTRB(4, 2, 4, 8)),
        if (shown.isEmpty) const TkQuiet('Nothing you sell matches that.'),
        for (final (i, it) in shown.indexed) ...[
          if (i > 0) const Padding(padding: EdgeInsets.only(left: 66), child: TkOpenLine()),
          KeyedSubtree(
            key: ValueKey(it['id']),
            // ChatStaff.tsx `.tk-order-list.tk-stagger`: rows follow the sheet up.
            child: TkIn.sheetRow(index: i, child: hasSizes(it) ? _sizedRow(it, items) : _row(it)),
          ),
        ],
      ],
    );
  }

  Widget _art(String name) => TkGoodsArt(name, letters: tileLetters(name), side: 46);

  /// "Only 1 left in your stock", when more is being sold than there is.
  Widget? _over(Map<String, dynamic> it, int n) {
    final stock = _int(it['stock']);
    if (stock == null || n <= (stock < 0 ? 0 : stock)) return null;
    return Semantics(
      liveRegion: true,
      child: Text(stock <= 0 ? 'None left in your stock' : 'Only $stock left in your stock', style: tkText(size: 14, weight: 600, lineHeight: 1.4, color: TkTheme.tokens(context).danger)),
    );
  }

  Widget _stepper(String name, Map<String, dynamic> it) => TkStepper(label: 'How many $name', what: name, value: _qty[it['id']] ?? 0, onChanged: (v) => _set(it, v));

  Widget _row(Map<String, dynamic> it) {
    final name = it['name'] as String? ?? '';
    final stock = _int(it['stock']);
    final unit = it['unit'] as String? ?? '';
    return TkListRow(
      title: name,
      titleLines: 2,
      leading: _art(name),
      merge: false,
      sub: '${naira(_int(it['price_kobo']) ?? 0)}${unit.isNotEmpty ? ' a $unit' : ''}${it['options'] is List && (it['options'] as List).isNotEmpty ? ', without its choices' : ''}${stock != null ? ' · ${stock <= 0 ? 'none left' : '$stock left'}' : ''}',
      underGap: 0,
      under: _over(it, _qty[it['id']] ?? 0),
      trailing: _stepper(name, it),
    );
  }

  /// ChatStaff.tsx SizedRow: a product sold in sizes: none yet, Choose; one
  /// size, its stepper on the row and Change beside its name; more, a line
  /// for each.
  Widget _sizedRow(Map<String, dynamic> it, List<Map<String, dynamic>> all) {
    final t = TkTheme.tokens(context);
    final id = it['id'] as String;
    final name = it['name'] as String? ?? '';
    final cs = choicesOf(it);
    final sizes = sizesOf(all, id);
    final chosen = sizes.where((v) => (_qty[v['id']] ?? 0) > 0).toList();
    final left = sizes.fold<int>(0, (a, v) => a + (_int(v['stock']) ?? 0));
    final price = _int(it['price_kobo']);
    String words(Map<String, dynamic> v) => '${variantLabel(variantOf(v), cs)}${_int(v['price_kobo']) != null && _int(v['price_kobo']) != price ? ' · ${naira(_int(v['price_kobo'])!)}' : ''}';
    Future<void> choose() => _choose(it, all);
    final change = TkInWords(label: 'Change', semantics: 'Change the size or colour of $name', onTap: choose);
    final one = chosen.length == 1 ? chosen.first : null;
    return TkListRow(
      title: name,
      titleLines: 2,
      leading: _art(name),
      merge: false,
      sub: [if (price != null) naira(price), sizesWords(sizes.length), '$left left'].join(' · '),
      alsoTaps: choose,
      under: chosen.isEmpty
          ? null
          : Semantics(
              container: true,
              explicitChildNodes: true,
              label: '$name chosen',
              child: one != null
                  ? Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Wrap(
                          crossAxisAlignment: WrapCrossAlignment.center,
                          children: [Text('${words(one)} · ', style: tkText(size: 14, lineHeight: 1.35, color: t.muted)), change],
                        ),
                        ?_over(one, _qty[one['id']] ?? 0),
                      ],
                    )
                  : Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        for (final v in chosen)
                          Padding(
                            padding: const EdgeInsets.only(top: 8),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Column(
                                    crossAxisAlignment: CrossAxisAlignment.start,
                                    children: [Text(words(v), style: tkText(size: 15, weight: 600, color: t.text)), ?_over(v, _qty[v['id']] ?? 0)],
                                  ),
                                ),
                                _stepper('$name, ${variantLabel(variantOf(v), cs)}', v),
                              ],
                            ),
                          ),
                      ],
                    ),
            ),
      trailing: one != null
          ? _stepper('$name, ${variantLabel(variantOf(one), cs)}', one)
          : TkInWords(label: chosen.isEmpty ? 'Choose' : 'Change', size: 15, semantics: '${chosen.isEmpty ? 'Choose' : 'Change'} a size or colour of $name', onTap: choose),
    );
  }
}

/// A product's sizes and colours: its choices as pills, then how many of
/// the one they name, and each other one already on the sale.
class _SizeSheet extends StatefulWidget {
  const _SizeSheet({required this.product, required this.all, required this.qty, this.first, required this.onSet});
  final Map<String, dynamic> product;
  final List<Map<String, dynamic>> all;

  /// The sale's own counts, set through [onSet].
  final Map<String, int> qty;

  /// The size to open on.
  final Map<String, dynamic>? first;
  final void Function(Map<String, dynamic> it, int n) onSet;

  @override
  State<_SizeSheet> createState() => _SizeSheetState();
}

class _SizeSheetState extends State<_SizeSheet> {
  late Variant _picked = {...?(widget.first == null ? null : variantOf(widget.first!))};

  void _set(Map<String, dynamic> v, int n) => setState(() => widget.onSet(v, n));

  @override
  Widget build(BuildContext context) {
    final it = widget.product;
    final id = it['id'] as String;
    final name = it['name'] as String? ?? '';
    final cs = choicesOf(it);
    final found = cs.every((c) => _picked[c.name] != null) ? findSize(widget.all, id, _picked) : null;
    final others = sizesOf(widget.all, id).where((v) => (widget.qty[v['id']] ?? 0) > 0 && v['id'] != found?['id']).toList();
    Widget row(Map<String, dynamic> v) {
      final label = variantLabel(variantOf(v), cs);
      final price = _int(v['price_kobo']), stock = _int(v['stock']);
      return TkListRow(
        title: label,
        titleLines: 2,
        leading: const SizedBox(width: 0),
        merge: false,
        sub: [if (price != null) naira(price), if (stock != null) '$stock left'].join(' · '),
        trailing: TkStepper(label: 'How many $name, $label', what: '$name, $label', value: widget.qty[v['id']] ?? 0, onChanged: (n) => _set(v, n)),
      );
    }

    return TkFormSheet(
      title: name,
      crumb: 'Sell',
      fit: true,
      action: 'Done',
      onAction: () => Navigator.of(context).pop(),
      children: [
        TkFormGroup(
          children: [
            for (final c in cs)
              TkKitField(
                field: false,
                label: c.name,
                child: TkChoiceChips<String>(
                  label: c.name,
                  chips: [for (final x in c.values) (x, x)],
                  on: _picked[c.name] ?? '',
                  off: {
                    for (final x in c.values)
                      if (!pickable(widget.all, id, c.name, _picked).contains(x)) x: 'None left',
                  },
                  onPick: (x) => setState(() => _picked = {..._picked, c.name: x}),
                ),
              ),
          ],
        ),
        TkSection(
          inset: 12,
          empty: 'Choose ${cs.map((c) => c.name.toLowerCase()).join(' and ')}.',
          children: [if (found != null) row(found), for (final v in others) row(v)],
        ),
      ],
    );
  }
}

/// How was it paid?: what is sold and what it comes to, how the money came,
/// and Record the sale. Pops with true once recorded.
class _PaidSheet extends StatefulWidget {
  const _PaidSheet({required this.sale, required this.record});
  final ({List<({Map<String, dynamic> item, int quantity})> lines, int total, String count}) sale;
  final Future<void> Function(String how) record;

  @override
  State<_PaidSheet> createState() => _PaidSheetState();
}

class _PaidSheetState extends State<_PaidSheet> with TkSending {
  String _how = 'cash';

  @override
  Widget build(BuildContext context) {
    final sale = widget.sale;
    return TkFormSheet(
      title: 'How was it paid?',
      fit: true,
      action: busy ? 'Recording…' : 'Record the sale',
      onAction: busy
          ? null
          : () => sending(() async {
              await widget.record(_how);
              return true;
            }),
      children: [
        TkBill(lines: [for (final l in sale.lines) (name: '${l.item['name']} × ${l.quantity}', sub: '', amount: naira(l.quantity * (_int(l.item['price_kobo']) ?? 0)), under: null)], total: naira(sale.total)),
        tkOnLine(TkChoiceChips<String>(label: 'How it was paid', chips: _hows, on: _how, onPick: (h) => setState(() => _how = h))),
        TkQuiet(_how == 'cash' ? 'The stock goes down, and the money is written in your money log.' : 'The stock goes down. The money is written in your money log once it is seen in your account.'),
        if (error != null) TkWrong(error!),
      ],
    );
  }
}

const _howWords = {'cash': 'Cash', 'transfer': 'Transfer', 'pos': 'POS', 'credit': 'On credit'};

/// lib/staff.ts handoverTime: when a handover was, in Lagos: "14:05",
/// "yesterday 20:00", "Mon 28 Dec 20:00".
String handoverTime(String at, [DateTime? now]) {
  final d = DateTime.tryParse(at)?.toUtc().add(const Duration(hours: 1));
  if (d == null) return '';
  final n = (now ?? DateTime.now()).toUtc().add(const Duration(hours: 1));
  final clock = '${'${d.hour}'.padLeft(2, '0')}:${'${d.minute}'.padLeft(2, '0')}';
  final days = DateTime.utc(n.year, n.month, n.day).difference(DateTime.utc(d.year, d.month, d.day)).inDays;
  if (days == 0) return clock;
  if (days == 1) return 'yesterday $clock';
  const week = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
  return '${week[d.weekday - 1]} ${d.day} ${months[d.month - 1]} $clock';
}

/// lib/staff.ts soldSince: today's sales, or those since the last handover.
String soldSince(Map<String, dynamic>? h, [DateTime? now]) =>
    h?['since'] is String ? 'Sold since the last handover, ${handoverTime(h!['since'] as String, now)}' : 'Sold today';

/// Opens Handover.
Future<void> showHandoverSheet(BuildContext context, {required Auth auth, VoidCallback? onSent}) =>
    tkPush<void>(context, HandoverSheet(auth: auth, onSent: onSent));

/// ChatStaff.tsx HandoverSheet: the shift so far, the cash counted against
/// the cash sold, a note; told to those who run the business.
class HandoverSheet extends StatelessWidget {
  const HandoverSheet({super.key, required this.auth, this.onSent});
  final Auth auth;
  final VoidCallback? onSent;

  // The open look, whatever opens it.
  @override
  Widget build(BuildContext context) => TkOpen(child: _HandoverSheetOpen(this));
}

class _HandoverSheetOpen extends StatefulWidget {
  const _HandoverSheetOpen(this.page);
  final HandoverSheet page;

  @override
  State<_HandoverSheetOpen> createState() => _HandoverSheetState();
}

class _HandoverSheetState extends State<_HandoverSheetOpen> with CloseSoon {
  HandoverSheet get _page => widget.page;
  Map<String, dynamic>? _h;
  String? _loadError;
  final _cash = TextEditingController();
  final _note = TextEditingController();
  bool _busy = false;
  String? _error;
  bool _done = false;

  Transport get _t => _page.auth.transport;

  @override
  void initState() {
    super.initState();
    _cash.addListener(() => setState(() {}));
    _t
        .send('GET', '/v1/chat-handover')
        .then(
          (r) {
            if (mounted) setState(() => _h = r as Map<String, dynamic>?);
          },
          onError: (Object e) {
            if (mounted) setState(() => _loadError = e is ApiError ? e.words : 'You’re offline. Try again when you’re back online.');
          },
        );
  }

  @override
  void dispose() {
    _cash.dispose();
    _note.dispose();
    super.dispose();
  }

  /// The cash typed, in kobo; null when nothing is typed; -1 when it is
  /// not money.
  int? get _counted => _cash.text.trim().isEmpty ? null : (nairaKobo(_cash.text) ?? -1);

  Future<void> _send() async {
    final counted = _counted;
    setState(() => (_busy = true, _error = null));
    try {
      await _t.send('POST', '/v1/chat-handover', body: {if (counted != null && counted >= 0) 'cash_counted_kobo': counted, 'note': _note.text.trim()});
      _page.onSent?.call();
      if (!mounted) return;
      setState(() => _done = true);
      closeSoon();
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final h = _h;
    final counted = _counted;
    final sales = (h?['sales'] as Map?)?.cast<String, dynamic>();
    final byHow = (sales?['by_how'] as Map?)?.cast<String, dynamic>() ?? const {};
    final sold = _int(byHow['cash']) ?? 0;
    final deliveries = (h?['deliveries'] as Map?)?.cast<String, dynamic>();
    final low = ((h?['low'] as List?) ?? const []).whereType<String>().toList();
    // How the shift's money came, each its share of the green's bar.
    final shares = [
      for (final e in byHow.entries)
        if ((_int(e.value) ?? 0) > 0) (words: _howWords[e.key] ?? e.key, kobo: _int(e.value)!),
    ];
    final colours = [tkLookOpenPine.limeInk, tkLookOpenPine.teal, TkPine.late, tkLookOpenPine.blue];
    Widget fact(String words, String end) => Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 7),
      child: MergeSemantics(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(flex: 3, child: Text(words, style: tkText(size: 15.5, lineHeight: 1.4, color: t.muted))),
            const SizedBox(width: 14),
            Expanded(flex: 2, child: Text(end, textAlign: TextAlign.end, style: tkOpenAmount(size: 15.5, color: t.text))),
          ],
        ),
      ),
    );
    return Stack(
      children: [
        TkPageScreen(
          title: 'Hand the shift over',
          closes: true,
          hero: sales == null
              ? null
              : TkMoneyTop(
                  label: soldSince(h),
                  kobo: _int(sales['total_kobo']) ?? 0,
                  sub: _int(sales['count']) == 1 ? '1 sale' : '${_int(sales['count']) ?? 0} sales',
                  subLate: (_int(sales['waiting']) ?? 0) > 0 ? '${_int(sales['waiting'])} waiting for their money' : '',
                  children: [
                    TkMoneyShares([for (final (i, x) in shares.indexed) (color: colours[i % colours.length], words: x.words, kobo: x.kobo, amount: naira(x.kobo))]),
                  ],
                ),
          foot: TkCta(label: _busy ? 'Sending…' : 'Hand over', onTap: _busy || _done || h == null || counted == -1 ? null : _send),
          children: h == null
              ? [if (_loadError != null) TkErrorBox(_loadError!) else const TkLoading(rows: 3, label: 'Adding up the shift…')]
              : [
                  if (h['replaces'] is String || h['orders_open'] != null || deliveries != null || low.isNotEmpty)
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (h['replaces'] is String) fact('Replaces your handover of', handoverTime(h['replaces'] as String)),
                        if (h['orders_open'] != null) fact('Orders still open', '${h['orders_open']}'),
                        if (deliveries != null) fact('Deliveries on the way · done', '${deliveries['out']} · ${deliveries['done']}'),
                        if (low.isNotEmpty) fact('Low', low.join(', ')),
                      ],
                    ),
                  TkFormGroup(
                    children: [
                      TkKitField(
                        label: 'Cash counted',
                        error: counted == -1 ? 'Type only an amount, like 45,000. No minus sign and no letters.' : null,
                        under: counted == -1
                            ? null
                            : Text.rich(
                                TextSpan(
                                  children: [
                                    if (counted != null) TextSpan(text: cashWords(counted, sold), style: tkStandOut(counted == sold ? t.text : t.danger)),
                                    TextSpan(text: counted == null ? '${naira(sold)} sold in cash. Take out the change the till started with first. Cash paid for invoices and orders, and cash taken out, are not in this figure: say them in the note.' : ' · ${naira(sold)} sold in cash'),
                                  ],
                                ),
                                style: tkText(size: 14, lineHeight: 1.42, color: t.muted),
                              ),
                        child: TkTextBox(controller: _cash, money: true, prefix: '₦', figure: 31, hint: '0'),
                      ),
                      TkKitField(
                        label: 'A note for the next shift (optional)',
                        child: TkTextBox(controller: _note, lines: 2, hint: 'The freezer is making a noise', max: 300),
                      ),
                    ],
                  ),
                  if (_error != null) TkWrong(_error!),
                ],
        ),
        if (_done) const TkSavedTick(words: 'Handed over'),
      ],
    );
  }
}
