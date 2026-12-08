// The notes about one thing (docs/spec/voice.md §25.2; the buddy's
// drawing 5): everything said to Taskiem about a customer, a product, a
// supplier or someone on the team, newest first. It opens from a note's
// About rows, and from an invoice's customer. Each note opens its own page.
// And joining a note to a customer or product by hand (A7): the app's own
// search of them, as Search everywhere's (customers asked of the server,
// the products the phone reads).

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart' show ChatRef, StockItem;
import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkErrorBox;
import '../kit/list.dart' show TkSearchBox;
import '../kit/mobile.dart';
import '../kit/page.dart';
import 'voice_command.dart';
import 'voice_list.dart' show voiceRow;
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

  Future<void> _load() async {
    try {
      final res = await widget.auth.transport.send('GET', voiceApi, query: {'about': '${widget.link.kind}:${widget.link.id}', 'limit': '100'});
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
  Widget build(BuildContext context) {
    final now = widget.now();
    final name = widget.link.name.isNotEmpty ? widget.link.name : voiceLinkWords(widget.link.kind);
    return TkPageScreen(
      title: 'Notes about $name',
      backLabel: 'Back',
      description: 'Everything you said to Taskiem about $name, newest first.',
      onRefresh: _load,
      children: [
        if (_error != null) TkErrorBox(_error!),
        TkSection(
          inset: 56,
          empty: _list == null ? 'Loading…' : 'Nothing said about $name yet.',
          children: [for (final c in _list ?? const <VoiceCommand>[]) voiceRow(c, now, onTap: () => _open(c))],
        ),
      ],
    );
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
  Widget build(BuildContext context) {
    final words = _q.text.trim().toLowerCase();
    final products = [
      for (final p in _products ?? const <StockItem>[])
        if (p.variantOf == null && !_isJoined('product', p.id) && (words.isEmpty || p.name.toLowerCase().contains(words))) p,
    ].take(words.isEmpty ? 8 : 30).toList();
    final customers = [
      for (final c in _customers ?? const <ChatRef>[])
        if (!_isJoined('customer', c.id)) c,
    ];
    final loading = _customers == null || _products == null;
    return TkPageScreen(
      title: 'Join it to',
      backLabel: 'Back to the note',
      description: 'Choose the customer or product this note is about. It then shows among the notes about them.',
      under: TkSearchBox(
        controller: _q,
        hint: 'Search customers and products',
        label: 'Search customers and products',
        margin: const EdgeInsets.fromLTRB(16, 0, 16, 8),
        onChanged: (_) {
          setState(() {});
          _typing?.cancel();
          _typing = Timer(const Duration(milliseconds: 300), () => unawaited(_find()));
        },
      ),
      children: [
        if (_error != null) TkSection(empty: _error!, children: const []),
        if (loading)
          const TkSection(empty: 'Loading…', children: [])
        else if (customers.isEmpty && products.isEmpty)
          TkSection(empty: words.isEmpty ? 'No customers or products yet.' : 'Nothing called that.', children: const [])
        else ...[
          if (customers.isNotEmpty)
            TkSection(
              title: 'Customers',
              inset: 56,
              children: [
                for (final c in customers)
                  TkListRow(
                    title: c.name,
                    sub: c.party ?? '',
                    icon: 'b-person',
                    chevron: false,
                    onTap: () => Navigator.of(context).pop<VoiceLink>((kind: 'customer', id: c.id, name: c.name)),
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
                    chevron: false,
                    onTap: () => Navigator.of(context).pop<VoiceLink>((kind: 'product', id: p.id, name: p.name)),
                  ),
              ],
            ),
        ],
      ],
    );
  }
}
