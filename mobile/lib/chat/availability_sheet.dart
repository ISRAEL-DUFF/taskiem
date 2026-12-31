// Availability (web/src/pages/ChatAvailability.tsx; docs/spec/chat-riders.md
// phase 3): a rider's business says whether it is free, busy till a time,
// or off. Every business that uses it as a rider sees the state in its
// riders list and when it offers a delivery.

import 'package:flutter/widgets.dart';

import '../app/auth.dart';
import '../kit/filters.dart' show TkChoiceChips;
import '../kit/forms.dart' show errorWords;
import '../kit/kit.dart';
import '../kit/list.dart' show TkLoading;
import '../kit/sheet.dart';
import '../kit/look.dart' show TkCallout, TkSquare;
import '../kit/mobile.dart' show TkFormGroup, TkListRow, TkPanel;
import '../kit/open_money.dart' show showTkOpenSheet;
import '../kit/open_pay.dart' show TkSheetName, TkTaskRing;
import '../kit/open_settings.dart' show TkNotLoaded;
import '../theme/look.dart' show TkLook;
import 'approve.dart' show TkTextBox;
import 'tools.dart' show availabilityWord;

/// The time now, for the hours offered; a test sets its own.
DateTime Function() availabilityClock = DateTime.now;

/// Opens Availability; [onChanged] once the state is changed (the tile reads
/// it again).
Future<void> showAvailabilitySheet(BuildContext context, {required Auth auth, VoidCallback? onChanged}) =>
    showTkOpenSheet<void>(context, (_) => AvailabilitySheet(auth: auth, onChanged: onChanged));

/// What the server answers for the business that rides: its state, until
/// when, deliveries it holds, and how many businesses use it.
class AvailabilitySheet extends StatefulWidget {
  const AvailabilitySheet({super.key, required this.auth, this.onChanged});
  final Auth auth;
  final VoidCallback? onChanged;

  @override
  State<AvailabilitySheet> createState() => _AvailabilitySheetState();
}

class _AvailabilitySheetState extends State<AvailabilitySheet> {
  Map<String, dynamic>? _a;
  String? _loadError;
  final _until = TextEditingController();
  bool _busy = false;
  String? _error;
  String? _saved;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.transport.send('GET', '/v1/availability');
      if (mounted) setState(() => _a = (r as Map).cast<String, dynamic>());
    } on Object catch (e) {
      if (mounted) setState(() => _loadError = errorWords(e));
    }
  }

  @override
  void dispose() {
    _until.dispose();
    super.dispose();
  }

  /// The Busy till chip last chosen (as drawn: 1 hour, 2 hours, Till 5pm,
  /// Rest of today), or 'other' with a time typed.
  String? _till;

  /// on, off or busy (the words the business's WhatsApp takes too); busy
  /// till [until] when given, else till the time typed, if any.
  Future<void> _say(String state, {String? until}) async {
    final till = until ?? (_till == 'other' ? _until.text.trim() : '');
    setState(() => (_busy = true, _error = null));
    try {
      final r = await widget.auth.transport.send(
        'PUT',
        '/v1/availability',
        body: {'state': state, if (state == 'busy' && till.isNotEmpty) 'until': till},
      );
      final next = (r as Map).cast<String, dynamic>();
      widget.onChanged?.call();
      if (!mounted) return;
      setState(() => (_a = next, _saved = availabilityWord(next), _busy = false));
      // The tick, then the sheet as it is now (the web's stays open).
      Future<void>.delayed(const Duration(milliseconds: 1300), () {
        if (mounted) setState(() => _saved = null);
      });
    } on Object catch (e) {
      if (mounted) setState(() => (_error = errorWords(e), _busy = false));
    }
  }

  /// HH:MM in Lagos, [h] hours from now.
  static String _inHours(int h) {
    final l = availabilityClock().toUtc().add(Duration(hours: 1 + h));
    return '${'${l.hour}'.padLeft(2, '0')}:${'${l.minute}'.padLeft(2, '0')}';
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final a = _a;
    final n = (a?['businesses'] as num?)?.toInt() ?? 0;
    final open = (a?['open'] as num?)?.toInt() ?? 0;
    final lagosHour = availabilityClock().toUtc().add(const Duration(hours: 1)).hour;
    final tills = <(String, String, String)>[
      ('1h', '1 hour', _inHours(1)),
      ('2h', '2 hours', _inHours(2)),
      if (lagosHour < 16) ('5pm', 'Till 5pm', '5pm'),
      ('rest', 'Rest of today', ''),
    ];
    final state = a?['state'] as String? ?? 'free';
    void say(String v) {
      if (_busy) return;
      _say(v == 'free' ? 'on' : v);
    }

    Widget choice(String v, String words, String icon) => Semantics(
      inMutuallyExclusiveGroup: true,
      checked: state == v,
      child: TkListRow(title: words, icon: icon, iconColor: look.accent, chevron: false, trailing: TkTaskRing(done: state == v), onTap: () => say(v)),
    );
    return TkSheet(
      title: 'Availability',
      fit: true,
      overlay: _saved == null ? null : TkSavedTick(words: _saved!),
      body: ListView(
        shrinkWrap: true,
        padding: EdgeInsets.fromLTRB(16, 0, 16, 22 + MediaQuery.paddingOf(context).bottom),
        children: [
          if (a == null)
            _loadError != null ? TkNotLoaded('Couldn’t load your availability', why: _loadError!, onTry: _load) : const TkLoading(rows: 2, label: 'Checking your availability…')
          else ...[
            // The state, large, and who sees it.
            Semantics(
              container: true,
              child: TkSheetName(
                availabilityWord(a),
                size: 27,
                line: n == 0
                    ? 'No business has added you as its rider yet. Once one does, what you choose here is what they see.'
                    : n == 1
                    ? 'The business you deliver for sees this when it offers a delivery.'
                    : 'The $n businesses you deliver for see this when they offer a delivery.',
              ),
            ),
            const SizedBox(height: 14),
            if (_error != null) ...[TkErrorBox(_error!), const SizedBox(height: 8)],
            if (open > 0) ...[
              TkCallout(
                leading: TkSquare('b-bike', color: look.accent),
                title: 'You hold $open ${open == 1 ? 'delivery' : 'deliveries'} now',
                sub: 'So you are busy until ${open == 1 ? 'it is' : 'they are'} delivered, whatever you choose.',
                color: look.accent,
              ),
              const SizedBox(height: 8),
            ],
            Semantics(
              container: true,
              explicitChildNodes: true,
              label: 'Say whether you are free',
              child: TkPanel(inset: 56, children: [choice('free', 'Free', 'b-check'), choice('busy', 'Busy', 'b-clock'), choice('off', 'Off', 'b-moon')]),
            ),
            const SizedBox(height: 18),
            TkFormGroup(
              children: [
                TkKitField(
                  label: 'Busy till',
                  field: false,
                  child: Padding(
                    padding: const EdgeInsets.only(top: 6),
                    child: TkChoiceChips<String>(
                      label: 'Busy till',
                      chips: [for (final (k, words, _) in tills) (k, words), ('other', 'Another time')],
                      said: {for (final (k, words, _) in tills) k: 'Busy for $words'.replaceFirst('Busy for Till', 'Busy till').replaceFirst('Busy for Rest', 'Busy the rest')},
                      on: _till == 'other' || state == 'busy' ? (_till ?? '') : '',
                      onPick: (k) {
                        if (k == 'other') return setState(() => _till = k);
                        if (_busy) return;
                        setState(() => _till = k);
                        _say('busy', until: tills.firstWhere((x) => x.$1 == k).$3);
                      },
                    ),
                  ),
                ),
                if (_till == 'other')
                  // Not changed while a change is sent (the web's disabled).
                  Opacity(
                    opacity: _busy ? 0.6 : 1,
                    child: TkKitField(
                      label: 'Till',
                      hint: 'A time later today, like 3pm or 15:30. Then press Busy.',
                      child: TkTextBox(controller: _until, max: 20, enabled: !_busy),
                    ),
                  ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}
