// One sale (docs/spec/voice.md §14; drawing 10): its total, how it was
// paid and its reference; when it was recorded by voice, *by voice*, the
// recording with Play and the words said; then its items. The recording
// can be deleted; the sale and its words stay.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/page.dart';
import '../theme/theme.dart';
import '../voice/voice_player.dart';
import '../voice/voice_queue.dart';
import 'groups.dart' show askSure;
import 'stock_page.dart' show saleSub, saleTitle, stockQuantity;
import 'words.dart' show naira;

class SalePage extends StatefulWidget {
  const SalePage({super.key, required this.auth, required this.sale, this.voiceId, this.backLabel = 'Back to Stock'});
  final Auth auth;

  /// Where back goes: Stock, or the chat its Sale card is in.
  final String backLabel;

  /// The sale as the day's sales list has it (GET /v1/stock/sales).
  final Map<String, dynamic> sale;

  /// The voice command that recorded it, when it was by voice.
  final String? voiceId;

  @override
  State<SalePage> createState() => _SalePageState();
}

class _SalePageState extends State<SalePage> {
  VoiceCommand? _voice;

  @override
  void initState() {
    super.initState();
    if (widget.voiceId != null) unawaited(_loadVoice());
  }

  Future<void> _loadVoice() async {
    try {
      final res = await widget.auth.transport.send('GET', voiceApi, query: {'made': '${widget.sale['id']}'});
      final list = res is Map ? (res['commands'] as List? ?? const []) : const [];
      if (mounted && list.isNotEmpty) setState(() => _voice = VoiceCommand((list.first as Map).cast<String, dynamic>()));
    } on Object {
      // The sale shows without what was said.
    }
  }

  Future<void> _deleteRecording(VoiceCommand v) async {
    if (!await askSure(context, title: 'Delete the recording?', body: 'The sale and its words stay.', ok: 'Delete recording', danger: true, icon: 'b-trash', cancel: 'Keep it')) return;
    try {
      await widget.auth.transport.send('DELETE', '$voiceApi/${v.id}/recording');
      if (!mounted) return;
      setState(() => _voice = VoiceCommand({...v.j, 'has_recording': false}));
      showTkToast(context, 'Recording deleted');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final s = widget.sale;
    final v = _voice;
    final lines = [for (final l in (s['lines'] as List? ?? const [])) (l as Map).cast<String, dynamic>()];
    return TkPageScreen(
      title: 'Sale',
      backLabel: widget.backLabel,
      description: saleTitle(s),
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(4, 0, 4, 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TkEyebrow('Total', color: t.muted),
              const SizedBox(height: 2),
              FittedBox(
                fit: BoxFit.scaleDown,
                alignment: Alignment.centerLeft,
                child: Text(naira((s['amount_kobo'] as num?)?.toInt() ?? 0), style: tkFigure(context)),
              ),
              const SizedBox(height: 4),
              Text(
                [saleSub(s), if (widget.voiceId != null) 'by voice', if (v != null && v.byName.isNotEmpty) 'said by ${v.byName}'].join(' · '),
                style: tkText(size: 14, lineHeight: 1.35, color: t.muted),
              ),
            ],
          ),
        ),
        if (v != null) ...[
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 0, 4, 8),
            child: Text('What was said', style: tkText(size: 13, color: t.muted)),
          ),
          if (v.hasRecording) VoiceRecording(auth: widget.auth, id: v.id, seconds: v.seconds),
          Padding(
            padding: const EdgeInsets.fromLTRB(4, 10, 4, 0),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('“${v.words}”', style: tkText(size: 16.5, lineHeight: 1.35, color: t.text)),
                const SizedBox(height: 4),
                Text(
                  v.hasRecording ? 'The words stay with the sale' : 'The recording is no longer kept; the words stay with the sale',
                  style: tkText(size: 13, color: t.muted),
                ),
              ],
            ),
          ),
        ],
        TkSection(
          title: 'Items',
          inset: 56,
          children: [
            for (final l in lines)
              TkListRow(
                title: '${l['item']}',
                sub: '${stockQuantity((l['quantity'] as num?)?.toInt() ?? 0, l['unit'] as String?)}'
                    '${(l['price_kobo'] as num? ?? 0) > 0 ? ' × ${naira((l['price_kobo'] as num).toInt())}' : ''}',
                icon: 'b-cart',
                amountKobo: (l['line_kobo'] as num?)?.toInt(),
                chevron: false,
              ),
          ],
        ),
        if (v != null && v.hasRecording)
          TkSection(
            inset: 56,
            children: [
              TkListRow(title: 'Delete the recording', sub: 'The sale and its words stay', icon: 'b-trash', chevron: false, onTap: () => _deleteRecording(v)),
            ],
          ),
      ],
    );
  }
}
