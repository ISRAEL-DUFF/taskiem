// A time of day picked on a wheel (New invoice's "When is it due?", Invoice
// settings' Due by): the hour, the minutes in quarters, am or pm, the ones
// chosen large in the middle of a soft box.

import 'package:flutter/widgets.dart';

import '../theme/look.dart';
import 'look.dart' show tkTabular;
import '../theme/theme.dart';

/// A time of day (HH:MM) as people say it: "5:00 pm"; '' for none.
String clockWords(Object? at) {
  final m = RegExp(r'^(\d{2}):(\d{2})$').firstMatch(at is String ? at : '');
  if (m == null) return '';
  final h = int.parse(m[1]!);
  return '${h % 12 == 0 ? 12 : h % 12}:${m[2]} ${h < 12 ? 'am' : 'pm'}';
}

/// The wheel: [value] is HH:MM, kept as it is until a wheel is turned.
class TkTimeWheel extends StatefulWidget {
  const TkTimeWheel({super.key, required this.value, required this.onChanged});
  final String value;
  final ValueChanged<String> onChanged;

  @override
  State<TkTimeWheel> createState() => _TkTimeWheelState();
}

class _TkTimeWheelState extends State<TkTimeWheel> {
  late int _hour = int.parse(widget.value.substring(0, 2));
  late int _minute = int.parse(widget.value.substring(3, 5));

  /// The quarters, and the minute it came with when it is none of them.
  late final List<int> _minutes = ({0, 15, 30, 45, _minute}.toList())..sort();
  late final _hours = FixedExtentScrollController(initialItem: (_hour + 11) % 12);
  late final _mins = FixedExtentScrollController(initialItem: _minutes.indexOf(_minute));
  late final _halves = FixedExtentScrollController(initialItem: _hour ~/ 12);

  static const _extent = 42.0;

  @override
  void dispose() {
    _hours.dispose();
    _mins.dispose();
    _halves.dispose();
    super.dispose();
  }

  void _set({int? twelve, int? minute, int? half}) {
    final h = twelve ?? (_hour % 12 == 0 ? 12 : _hour % 12);
    setState(() {
      _hour = h % 12 + 12 * (half ?? _hour ~/ 12);
      _minute = minute ?? _minute;
    });
    widget.onChanged('${'$_hour'.padLeft(2, '0')}:${'$_minute'.padLeft(2, '0')}');
  }

  /// One column: turned by a finger, and a step at a time by a screen
  /// reader, which hears what it stands at.
  Widget _wheel(String label, FixedExtentScrollController c, List<String> words, int on, ValueChanged<int> pick, {bool loop = false, double width = 58}) {
    final t = TkTheme.tokens(context);
    final n = words.length;
    String? near(int by) => loop ? words[(on + by) % n] : (on + by >= 0 && on + by < n ? words[on + by] : null);
    void step(int by) => c.jumpToItem(c.selectedItem + by);
    return SizedBox(
      width: width,
      child: Semantics(
        container: true,
        slider: true,
        label: label,
        value: words[on],
        increasedValue: near(1),
        decreasedValue: near(-1),
        onIncrease: near(1) == null ? null : () => step(1),
        onDecrease: near(-1) == null ? null : () => step(-1),
        excludeSemantics: true,
        child: ListWheelScrollView.useDelegate(
          controller: c,
          itemExtent: _extent,
          physics: const FixedExtentScrollPhysics(),
          diameterRatio: 4,
          onSelectedItemChanged: (i) => pick(i % n),
          childDelegate: ListWheelChildBuilderDelegate(
            childCount: loop ? null : n,
            builder: (_, i) {
              final chosen = i % n == on;
              return Center(
                child: Text(
                  words[i % n],
                  maxLines: 1,
                  textScaler: TextScaler.noScaling,
                  style: tkText(size: chosen ? 22 : 17, weight: chosen ? 600 : 400, color: chosen ? t.text : t.muted).copyWith(fontFeatures: tkTabular),
                ),
              );
            },
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    final t = TkTheme.tokens(context);
    return Container(
      height: _extent * 3 + 12,
      decoration: BoxDecoration(color: look.soft, borderRadius: BorderRadius.circular(14)),
      child: Stack(
        alignment: Alignment.center,
        children: [
          Container(
            height: _extent,
            margin: const EdgeInsets.symmetric(horizontal: 12),
            decoration: BoxDecoration(
              border: Border.symmetric(horizontal: BorderSide(color: look.line)),
            ),
          ),
          Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              _wheel('Hour', _hours, [for (var h = 1; h <= 12; h++) '$h'], (_hour + 11) % 12, (i) => _set(twelve: i + 1), loop: true),
              ExcludeSemantics(
                child: Text(':', textScaler: TextScaler.noScaling, style: tkText(size: 22, weight: 600, color: t.text)),
              ),
              _wheel('Minutes', _mins, [for (final m in _minutes) '$m'.padLeft(2, '0')], _minutes.indexOf(_minute), (i) => _set(minute: _minutes[i])),
              _wheel('am or pm', _halves, const ['am', 'pm'], _hour ~/ 12, (i) => _set(half: i)),
            ],
          ),
        ],
      ),
    );
  }
}
