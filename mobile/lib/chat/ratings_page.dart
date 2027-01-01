// The business's ratings (docs/spec/mobile-app-look.md, "Ratings"): what
// people who ordered or booked through Taskiem said, opened from Settings'
// Customers, in the open look. Its average on the green (the one figure)
// with its stars and how many rated it, then each rating, the newest first: its stars and day,
// the name it shows with only when it has words (stars alone name no one,
// the business included), the words, each item's stars, and Report. A
// report asks why (showTkPick) and hides the rating while Taskiem looks
// ("Hidden while Taskiem looks at it"); then kept or removed. A business
// never changes or deletes a rating.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/icon.dart' show TkIcon;
import '../kit/look.dart' show TkFace;
import '../kit/mobile.dart';
import '../kit/notice.dart';
import '../kit/open.dart';
import '../kit/open_pay.dart' show TkPineSays;
import '../kit/open_settings.dart' show TkNotLoaded, showTkPick;
import '../kit/page.dart';
import '../kit/stars.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'market.dart' show ratingDay;
import 'my_chat.dart' show sayFailure;

/// Why a business reports a rating.
const ratingReportReasons = [
  ('Abusive or hateful words', 'Abusive or hateful words', ''),
  ('Not about this order', 'Not about this order', ''),
  ('Personal details', 'Personal details in it', ''),
  ('Spam or fake', 'Spam or fake', ''),
  ('Something else', 'Something else', ''),
];

class RatingsPage extends StatefulWidget {
  const RatingsPage({super.key, required this.auth, this.backLabel = 'Back to Settings'});
  final Auth auth;
  final String backLabel;

  @override
  State<RatingsPage> createState() => _RatingsPageState();
}

class _RatingsPageState extends State<RatingsPage> {
  ListRatingsResponse? _r;
  String? _error;
  final _busy = <String>{};

  @override
  void initState() {
    super.initState();
    unawaited(_load());
  }

  Future<void> _load() async {
    try {
      final r = await widget.auth.api.listRatings();
      if (mounted) setState(() => (_r = r, _error = null));
    } on Object catch (e) {
      if (mounted) setState(() => _error = sayFailure(e));
    }
  }

  Future<void> _report(BusinessRating x) async {
    if (_busy.contains(x.id)) return;
    final why = await showTkPick<String>(context, title: 'Why report it?', sub: 'Taskiem looks at it. It’s hidden until then.', choices: ratingReportReasons, goes: true);
    if (why == null || !mounted) return;
    setState(() => _busy.add(x.id));
    try {
      final out = await widget.auth.api.reportRating(id: x.id, body: ReportRatingRequest(reason: why));
      if (!mounted) return;
      showTkToast(context, out.words);
      await _load();
    } on Object catch (e) {
      if (mounted) showTkToast(context, sayFailure(e), error: true);
    } finally {
      if (mounted) setState(() => _busy.remove(x.id));
    }
  }

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final r = _r;
    final list = r?.ratings ?? const <BusinessRating>[];
    return TkPageScreen(
      title: 'Ratings',
      backLabel: widget.backLabel,
      description: 'Stars and words from people who ordered or booked through Taskiem. You can’t change or hide a rating, but you can report one that breaks the rules.',
      onRefresh: _load,
      hero: r == null ? null : (list.isEmpty ? const _None() : _Top(avg: r.ratingAvg, count: r.ratingCount)),
      children: [
        if (r == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading…'),
        if (_error != null && r == null) TkNotLoaded('Ratings didn’t load', why: _error!, onTry: _load),
        if (r != null && list.isEmpty)
          const TkSection(
            title: 'How it works',
            inset: 56,
            children: [
              TkListRow(title: 'Only people who bought', sub: 'Stars and words from people who ordered or booked through Taskiem', subLines: 4, icon: 'b-star'),
              TkListRow(title: 'You can’t change or hide one', sub: 'You can report one that breaks the rules', subLines: 4, icon: 'b-shield'),
            ],
          )
        else if (r != null)
          TkSection(
            title: 'Newest first',
            children: [for (final x in list) _RatingRow(x: x, busy: _busy.contains(x.id), onReport: () => unawaited(_report(x)))],
          ),
      ],
    );
  }
}

/// On the green: the average, the page's one figure, with its stars and how
/// many rated it.
class _Top extends StatelessWidget {
  const _Top({required this.avg, required this.count});
  final double? avg;
  final int count;

  @override
  Widget build(BuildContext context) {
    final a = avg;
    final many = count == 1 ? '1 rating' : '$count ratings';
    final small = tkText(size: 15, lineHeight: 1.4, color: TkPine.soft);
    return Padding(
      padding: const EdgeInsets.fromLTRB(20, 14, 20, 26),
      child: Semantics(
        label: a == null ? many : 'Your service: ${tkStarsWords(a)} stars. $many',
        excludeSemantics: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Your service', style: small),
            Wrap(
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 20,
              children: [
                Text(a == null ? '–' : tkStarsWords(a), style: tkOpenFigure(size: 64, color: TkPine.white)),
                Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (a != null) TkStars(value: a, size: 24, gap: 3, pine: true),
                    const SizedBox(height: 6),
                    Text(many, style: small),
                  ],
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

/// On the green while no one has rated: five faint stars, and when people
/// are asked.
class _None extends StatelessWidget {
  const _None();

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      const Padding(padding: EdgeInsets.fromLTRB(20, 14, 20, 0), child: Align(alignment: Alignment.centerLeft, child: TkStars(value: 0, size: 30, gap: 3, pine: true))),
      const TkPineSays(title: 'No ratings yet', sub: 'People are asked a day after their order arrives.'),
    ],
  );
}

/// One rating, a row of the section: who (their letters, or no one for
/// stars alone) and the name it shows with, its day at the end, its stars,
/// the words whole, each item's stars and its review's state; Report under
/// them, an action of its own.
class _RatingRow extends StatelessWidget {
  const _RatingRow({required this.x, required this.busy, required this.onReport});
  final BusinessRating x;
  final bool busy;
  final VoidCallback onReport;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final named = (x.name ?? '').isNotEmpty;
    final items = [for (final i in x.items) '${i.name} ${tkStarCount(i.stars)}'].join(' · ');
    final state = switch (x.review) {
      'pending' => 'Hidden while Taskiem looks at it',
      'kept' => 'Taskiem kept it',
      'removed' => 'Removed by Taskiem',
      _ => '',
    };
    final quiet = tkText(size: 14, lineHeight: 1.42, color: t.muted);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 16),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ExcludeSemantics(
            child: named
                ? TkFace(tkInitials(x.name!), size: 46, name: x.name!)
                : Container(
                    width: 46,
                    height: 46,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(shape: BoxShape.circle, color: look.soft),
                    child: TkIcon('b-person', size: 22, color: t.muted),
                  ),
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                MergeSemantics(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Wrap(
                        alignment: WrapAlignment.spaceBetween,
                        crossAxisAlignment: WrapCrossAlignment.center,
                        spacing: 10,
                        children: [
                          Text(named ? x.name! : 'Stars only, no name', style: tkText(size: 16.5, weight: 500, lineHeight: 1.3, color: t.text)),
                          Text(ratingDay(x.date), style: quiet.copyWith(fontSize: 13.5)),
                        ],
                      ),
                      const SizedBox(height: 5),
                      Align(alignment: Alignment.centerLeft, child: Semantics(label: tkStarCount(x.stars), child: TkStars(value: x.stars.toDouble(), size: 17, gap: 3))),
                      if ((x.words ?? '').isNotEmpty) Padding(padding: const EdgeInsets.only(top: 9), child: Text(x.words!, style: tkText(size: 16, lineHeight: 1.45, color: t.text))),
                      if (items.isNotEmpty) Padding(padding: const EdgeInsets.only(top: 6), child: Text(items, style: quiet)),
                      if (state.isNotEmpty)
                        Padding(
                          padding: const EdgeInsets.only(top: 7),
                          child: Text(state, style: tkText(size: 14.5, weight: 600, lineHeight: 1.4, color: x.review == 'pending' ? look.orangeInk : t.text)),
                        ),
                    ],
                  ),
                ),
                if (x.review == null || x.review!.isEmpty)
                  TkWordsLine(TkInWords(label: busy ? 'Reporting…' : 'Report', semantics: 'Report this rating', size: 14.5, flush: true, onTap: busy ? null : onReport), top: 9, bottom: 0),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
