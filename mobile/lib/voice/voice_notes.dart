// The notes about one thing (docs/spec/voice.md §25.2; the buddy's
// drawing 5): everything said to Taskiem about a customer, a product, a
// supplier or someone on the team, newest first. It opens from a note's
// About rows, and from an invoice's customer. Each note opens its own page.
// And joining a note to a customer or product by hand (A7): the app's own
// search of them, as Search everywhere's (customers asked of the server,
// the products the phone reads).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatRef, Debtor, StockItem;
import '../app/auth.dart';
import '../chat/words.dart' show dayWords;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/icon.dart';
import '../kit/list.dart' show TkEmpty, TkLoading, TkSearchBox;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart';
import '../kit/open.dart' show TkOpen;
import '../kit/open_money.dart' show TkGoes, TkQuiet;
import '../kit/open_stock.dart' show TkThingHead;
import '../kit/page.dart';
import '../theme/look.dart';
import 'voice_command.dart';
import 'voice_list.dart' show voiceDay, voiceDayWords, voiceRow;
import 'voice_queue.dart';

/// What a link is, in words, under its name.
String voiceLinkWords(String kind) => switch (kind) {
  'customer' => 'Customer',
  'product' => 'Product',
  'supplier' => 'Supplier',
  'staff' => 'On the team',
  _ => '',
};

/// A link's grey icon.
String voiceLinkIcon(String kind) => switch (kind) {
  'customer' => 'b-person',
  'product' => 'b-box',
  'supplier' => 'b-truck',
  'staff' => 'b-people',
  _ => 'b-note',
};

class VoiceAboutPage extends StatefulWidget {
  const VoiceAboutPage({super.key, required this.auth, required this.link, this.onOpenPath, this.now = DateTime.now});
  final Auth auth;
  final VoiceLink link;
  final void Function(String path)? onOpenPath;
  final DateTime Function() now;

  @override
  State<VoiceAboutPage> createState() => _VoiceAboutPageState();
}

class _VoiceAboutPageState extends State<VoiceAboutPage> {
  List<VoiceCommand>? _list;
  String? _error;

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  /// The most it reads at once.
  static const _most = 100;

  Future<void> _load() async {
    try {
      final res = await widget.auth.transport.send('GET', voiceApi, query: {'about': '${widget.link.kind}:${widget.link.id}', 'limit': '$_most'});
      final items = res is Map ? (res['commands'] as List? ?? const []) : const [];
      if (!mounted) return;
      setState(() {
        _list = [for (final x in items) VoiceCommand((x as Map).cast<String, dynamic>())];
        _error = null;
      });
    } on Object catch (e) {
      if (mounted) setState(() => _error = errorWords(e));
    }
  }

  Future<void> _open(VoiceCommand c) async {
    await tkPush<void>(context, VoiceCommandPage(auth: widget.auth, command: c, onOpenPath: widget.onOpenPath, now: widget.now));
    if (mounted) await _load();
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final now = widget.now();
    final link = widget.link;
    final name = link.name.isNotEmpty ? link.name : voiceLinkWords(link.kind);
    final list = _list;
    final days = <String, List<VoiceCommand>>{};
    for (final c in list ?? const <VoiceCommand>[]) {
      days.putIfAbsent(voiceDay(c.saidAt, now), () => []).add(c);
    }
    return TkPageScreen(
      title: 'Notes about $name',
      backLabel: 'Back',
      description: 'Everything you said to Taskiem about $name, newest first.',
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        if (list == null && _error == null) const TkLoading(label: 'Loading…'),
        if (list != null)
          TkThingHead(
            art: link.kind == 'product' ? TkIcon(voiceLinkIcon(link.kind), size: 34, stroke: 1.6, duo: true, color: TkLook.of(context).icon) : TkFace(tkInitials(name), size: 56, name: name),
            title: name,
            lines: [
              if (list.isEmpty) 'Nothing said about $name yet.' else [list.length == 1 ? '1 note' : (list.length >= _most ? 'The newest $_most notes' : '${list.length} notes'), '${list.length >= _most ? 'the latest' : 'the newest'} ${dayWords(list.first.saidAt, now)}'].join(' · '),
            ],
          ),
        for (final d in days.entries)
          TkSection(
            title: d.key,
            inset: 56,
            children: [for (final c in d.value) voiceRow(c, now, clockOnly: true, title: _about(c), onTap: () => _open(c))],
          ),
      ],
    );
  }

  /// A note's title among those about one: what else it is about, this one
  /// being the page's.
  String? _about(VoiceCommand c) {
    if (c.state != 'note') return null;
    final rest = [
      for (final l in c.links)
        if (l.id != widget.link.id || l.kind != widget.link.kind) l.name,
      if (c.aboutOn != null) voiceDayWords(c.aboutOn!),
    ];
    return rest.isEmpty ? 'Kept as a note' : rest.join(' · ');
  }
}

/// Join it to a customer or product (A7): a search over the customers
/// (asked of the server) and the products; the one tapped comes back.
/// Those it is already about are not offered.
class VoiceJoinPage extends StatefulWidget {
  const VoiceJoinPage({super.key, required this.auth, this.joined = const []});
  final Auth auth;
  final List<VoiceLink> joined;

  @override
  State<VoiceJoinPage> createState() => _VoiceJoinPageState();
}

class _VoiceJoinPageState extends State<VoiceJoinPage> {
  final _q = TextEditingController();
  Timer? _typing;
  List<StockItem>? _products;
  List<ChatRef>? _customers;

  /// Those who owe, for one who keeps the debts: they may never have
  /// written, so the chats do not know them.
  List<Debtor> _owing = const [];
  String? _error;

  /// The newest ask: an older answer coming after it is not shown.
  int _ask = 0;

  @override
  void initState() {
    super.initState();
    if (widget.auth.can('table.read')) {
      unawaited(widget.auth.api.getStock().then((r) {
        if (mounted) setState(() => _products = r.items);
      }, onError: (Object _) {
        if (mounted) setState(() => _products = const []);
      }));
    } else {
      _products = const [];
    }
    if (widget.auth.can('invoice.manage')) {
      unawaited(widget.auth.api.listDebtors().then((r) {
        if (mounted) setState(() => _owing = r.debtors);
      }, onError: (Object _) {}));
    }
    unawaited(_find());
  }

  @override
  void dispose() {
    _typing?.cancel();
    _q.dispose();
    super.dispose();
  }

  Future<void> _find() async {
    final ask = ++_ask;
    try {
      final words = _q.text.trim();
      final r = await widget.auth.api.chatRefs(q: words.isEmpty ? null : words, kind: 'customer', limit: '20');
      if (mounted && ask == _ask) setState(() => (_customers = r.refs, _error = null));
    } on Object catch (e) {
      if (mounted && ask == _ask) setState(() => (_customers = const [], _error = errorWords(e)));
    }
  }

  bool _isJoined(String kind, String id) => widget.joined.any((l) => l.kind == kind && l.id == id);

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final words = _q.text.trim().toLowerCase();
    final products = [
      for (final p in _products ?? const <StockItem>[])
        if (p.variantOf == null && !_isJoined('product', p.id) && (words.isEmpty || p.name.toLowerCase().contains(words))) p,
    ].take(words.isEmpty ? 8 : 30).toList();
    final customers = [
      for (final c in _customers ?? const <ChatRef>[])
        if (!_isJoined('customer', c.id)) c,
    ];
    final named = {for (final c in customers) c.name.trim().toLowerCase()};
    final owing = [
      for (final d in _owing)
        if (words.isNotEmpty && d.name.toLowerCase().contains(words) && !named.contains(d.name.trim().toLowerCase()) && !_isJoined('customer', d.customerId)) d,
    ].take(20).toList();
    final loading = _customers == null || _products == null;
    return TkPageScreen(
      title: 'Join it to',
      backLabel: 'Back to the note',
      description: 'Choose the customer or product this note is about. It then shows among the notes about them.',
      under: TkSearchBox(
        controller: _q,
        hint: 'Search customers and products',
        label: 'Search customers and products',
        margin: const EdgeInsets.fromLTRB(20, 4, 20, 8),
        onChanged: (_) {
          setState(() {});
          _typing?.cancel();
          _typing = Timer(const Duration(milliseconds: 300), () => unawaited(_find()));
        },
      ),
      children: [
        if (_error != null) TkErrorBox(_error!),
        // The customers are for who works with orders or keeps the debts.
        if (!loading && customers.isEmpty && !const ['storefront.manage', 'order.handle', 'invoice.manage'].any(widget.auth.can))
          const TkQuiet('Your role does not show customers. Ask who manages the business to join it, or join a product.'),
        if (loading)
          const TkLoading(label: 'Loading…')
        else if (customers.isEmpty && owing.isEmpty && products.isEmpty)
          TkEmpty(title: words.isEmpty ? 'No customers or products yet' : 'Nothing called that')
        else ...[
          if (customers.isNotEmpty || owing.isNotEmpty)
            TkSection(
              title: 'Customers',
              children: [
                for (final c in customers)
                  TkListRow(
                    title: c.name,
                    sub: c.party ?? '',
                    trailing: const TkGoes(),
                    onTap: () => Navigator.of(context).pop<VoiceLink>((kind: 'customer', id: c.id, name: c.name)),
                  ),
                for (final d in owing)
                  TkListRow(
                    title: d.name,
                    sub: 'Owes you',
                    trailing: const TkGoes(),
                    onTap: () => Navigator.of(context).pop<VoiceLink>((kind: 'customer', id: d.customerId, name: d.name)),
                  ),
              ],
            ),
          if (products.isNotEmpty)
            TkSection(
              title: 'Products',
              inset: 56,
              children: [
                for (final p in products)
                  TkListRow(
                    title: p.name,
                    sub: p.category ?? '',
                    icon: 'b-box',
                    trailing: const TkGoes(),
                    onTap: () => Navigator.of(context).pop<VoiceLink>((kind: 'product', id: p.id, name: p.name)),
                  ),
              ],
            ),
        ],
      ],
    );
  }
}
