// The notes about one thing (docs/spec/voice.md §25.2; the buddy's
// drawing 5): everything said to Taskiem about a customer, a product, a
// supplier or someone on the team, newest first. It opens from a note's
// About rows, and from an invoice's customer. Each note opens its own page.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkErrorBox;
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
