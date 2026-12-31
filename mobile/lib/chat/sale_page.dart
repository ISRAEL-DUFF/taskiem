// One sale (docs/spec/voice.md §14; drawing 10): its total, how it was
// paid and its reference; when it was recorded by voice, *by voice*, the
// recording with Play and the words said; then its items. The recording
// can be deleted; the sale and its words stay.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart' show TkTextButton;
import '../kit/mobile.dart';
import '../kit/modal.dart' show showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show tkOnLine;
import '../kit/page.dart';
import '../theme/theme.dart';
import '../voice/voice_player.dart';
import '../voice/voice_queue.dart';
import 'groups.dart' show askSure;
import 'stock_page.dart' show saleSub, saleTitle, stockQuantity;
import 'words.dart' show naira;

class SalePage extends StatelessWidget {
  const SalePage({super.key, required this.auth, required this.sale, this.voiceId, this.backLabel = 'Back to Stock'});
  final Auth auth;

  /// Where back goes: Stock, or the chat its Sale card is in.
  final String backLabel;

  /// The sale as the day's sales list has it (GET /v1/stock/sales).
  final Map<String, dynamic> sale;

  /// The voice command that recorded it, when it was by voice.
  final String? voiceId;

  // 
  @override
  Widget build(BuildContext context) => TkOpen(child: _SalePageOpen(this));
}

class _SalePageOpen extends StatefulWidget {
  const _SalePageOpen(this.page);
  final SalePage page;

  @override
  State<_SalePageOpen> createState() => _SalePageState();
}

class _SalePageState extends State<_SalePageOpen> {
  SalePage get _page => widget.page;
  VoiceCommand? _voice;
  bool _undoing = false;

  @override
  void initState() {
    super.initState();
    if (_page.voiceId != null) unawaited(_loadVoice());
  }

  Future<void> _loadVoice() async {
    try {
      final res = await _page.auth.transport.send('GET', voiceApi, query: {'made': '${_page.sale['id']}'});
      final list = res is Map ? (res['commands'] as List? ?? const []) : const [];
      if (mounted && list.isNotEmpty) setState(() => _voice = VoiceCommand((list.first as Map).cast<String, dynamic>()));
    } on Object {
      // The sale shows without what was said.
    }
  }

  Future<void> _deleteRecording(VoiceCommand v) async {
    if (!await askSure(context, title: 'Delete the recording?', body: v.parts > 1 ? 'The recording goes for all ${v.parts} things said in it. The sale stays, and the words.' : 'The sale and its words stay.', ok: 'Delete recording', danger: true, icon: 'b-trash', cancel: 'Keep it')) return;
    try {
      await _page.auth.transport.send('DELETE', '$voiceApi/${v.id}/recording');
      if (!mounted) return;
      setState(() => _voice = VoiceCommand({...v.j, 'has_recording': false}));
      showTkToast(context, 'Recording deleted');
    } on Object catch (e) {
      if (mounted) showTkToast(context, errorWords(e), error: true);
    }
  }

  /// A sale recorded by mistake: its items back in stock, its money out.
  Future<void> _undo() async {
    final yes = await askSure(
      context,
      title: 'Undo this sale?',
      sum: ('Recorded by mistake', naira((_page.sale['amount_kobo'] as num?)?.toInt() ?? 0)),
      body: 'What was sold goes back into your stock, and the money for it stops counting: cash comes out, and a debt made for it is taken off. The sale stays in your records, marked undone. This cannot be reversed, but you can record the right sale after.',
      ok: 'Undo the sale',
      icon: 'undo',
      cancel: 'Keep it',
    );
    if (!yes || !mounted) return;
    setState(() => _undoing = true);
    try {
      await _page.auth.transport.send('POST', '/v1/stock/sales/${Uri.encodeComponent('${_page.sale['id']}')}/undo', body: const {});
      if (!mounted) return;
      showTkToast(context, 'Sale undone, and its items are back in stock');
      Navigator.of(context).pop(true);
    } on Object catch (e) {
      if (!mounted) return;
      setState(() => _undoing = false);
      showTkToast(context, errorWords(e), error: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final s = _page.sale;
    final v = _voice;
    final lines = [for (final l in (s['lines'] as List? ?? const [])) (l as Map).cast<String, dynamic>()];
    return TkPageScreen(
      title: 'Sale',
      backLabel: _page.backLabel,
      description: saleTitle(s),
      children: [
        tkOnLine(
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const SizedBox(height: 8),
              Text('Total', style: tkText(size: 15, lineHeight: 1.4, color: t.muted)),
              const SizedBox(height: 2),
              FittedBox(
                fit: BoxFit.scaleDown,
                alignment: Alignment.centerLeft,
                child: Text(naira((s['amount_kobo'] as num?)?.toInt() ?? 0), maxLines: 1, style: tkOpenFigure(size: 38, color: t.text)),
              ),
              const SizedBox(height: 4),
              Text(
                [saleSub(s), if (_page.voiceId != null) 'by voice', if (v != null && v.byName.isNotEmpty) 'said by ${v.byName}'].join(' · '),
                style: tkText(size: 15, lineHeight: 1.4, color: t.muted),
              ),
            ],
          ),
        ),
        if (v != null)
          TkSection(
            title: 'What was said',
            lead: tkOnLine(
              Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  if (v.hasRecording) Padding(padding: const EdgeInsets.only(top: 10, bottom: 2), child: VoiceRecording(auth: _page.auth, id: v.id, seconds: v.seconds)),
                  const SizedBox(height: 10),
                  Text('“${v.words}”', style: tkText(size: 18, lineHeight: 1.45, color: t.text)),
                  const SizedBox(height: 3),
                  Text(
                    v.hasRecording ? 'The words stay with the sale' : 'The recording is no longer kept; the words stay with the sale',
                    style: tkText(size: 14, lineHeight: 1.4, color: t.muted),
                  ),
                ],
              ),
            ),
          ),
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
        // Who said it, or who manages the business: nobody else may.
        if (v != null && v.hasRecording && v.canSort)
          Column(
            children: [
              TkTextButton(label: 'Delete the recording', danger: true, lines: 2, onTap: () => _deleteRecording(v)),
              Text('The sale and its words stay', textAlign: TextAlign.center, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        if (s['undone_at'] != null)
          tkOnLine(Text('This sale was undone. It counts in no figure.', style: tkText(size: 15, lineHeight: 1.4, color: t.muted)))
        else if (_page.auth.can('table.edit'))
          TkTextButton(label: 'Recorded by mistake? Undo this sale', lines: 2, onTap: _undoing ? null : _undo),
      ],
    );
  }
}
