// The business's ratings (docs/spec/mobile-app-look.md, "Ratings"): what
// people who ordered or booked through Taskiem said, opened from Settings'
// Customers. Its average on top (the one figure) with its stars and how
// many rated it, then each rating, the newest first: its stars and day,
// the name it shows with only when it has words (stars alone name no one,
// the business included), the words, each item's stars, and Report. A
// report asks why (pickOneOf) and hides the rating while Taskiem looks
// ("Hidden while Taskiem looks at it"); then kept or removed. A business
// never changes or deletes a rating.

import 'dart:async';

import 'package:flutter/widgets.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../kit/kit.dart';
import '../kit/list.dart' show TkEmpty;
import '../kit/look.dart' show TkEyebrow, tkFigure, tkTabular;
import '../kit/mobile.dart';
import '../kit/notice.dart';
import '../kit/page.dart';
import '../kit/stars.dart';
import '../theme/theme.dart';
import 'groups.dart' show pickOneOf;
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
  const RatingsPage({super.key, required this.auth});
  final Auth auth;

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
    final why = await pickOneOf(context, title: 'Why report it?', choices: ratingReportReasons, note: 'Taskiem looks at it. It’s hidden until then.');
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
  Widget build(BuildContext context) {
    final r = _r;
    final list = r?.ratings ?? const <BusinessRating>[];
    return TkPageScreen(
      title: 'Ratings',
      backLabel: 'Back to Settings',
      description: 'Stars and words from people who ordered or booked through Taskiem. You can’t change or hide a rating, but you can report one that breaks the rules.',
      onRefresh: _load,
      children: [
        if (r == null && _error == null) const TkSkeleton(rows: 4, label: 'Loading…'),
        if (_error != null && r == null) TkEmpty(title: 'Ratings didn’t load', line: _error),
        if (r != null && list.isEmpty)
          const TkEmpty(icon: 'b-star', title: 'No ratings yet', line: 'People are asked a day after their order arrives.')
        else if (r != null) ...[
          _Top(avg: r.ratingAvg, count: r.ratingCount),
          TkSection(
            title: 'Newest first',
            children: [for (final x in list) _RatingRow(x: x, busy: _busy.contains(x.id), onReport: () => unawaited(_report(x)))],
          ),
        ],
      ],
    );
  }
}

/// The average, the page's one figure, with its stars and how many.
class _Top extends StatelessWidget {
  const _Top({required this.avg, required this.count});
  final double? avg;
  final int count;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final a = avg;
    final many = count == 1 ? '1 rating' : '$count ratings';
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 8, 4, 8),
      child: Semantics(
        label: a == null ? many : 'Your service: ${tkStarsWords(a)} stars. $many',
        excludeSemantics: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TkEyebrow('Your service', color: t.muted),
            Row(
              children: [
                Text(a == null ? '–' : tkStarsWords(a), style: tkFigure(context).copyWith(fontFeatures: tkTabular)),
                const SizedBox(width: 12),
                if (a != null) TkStars(value: a, size: 18, gap: 2),
              ],
            ),
            Text(many, style: tkText(size: 13.5, color: t.muted)),
          ],
        ),
      ),
    );
  }
}

/// One rating, a row of the section (as WhatsApp's lists): who (their
/// letters, or a star for stars alone) and the name it shows with, its
/// stars and day, the words whole, each item's stars and its review's
/// state; Report under the words, an action of its own.
class _RatingRow extends StatelessWidget {
  const _RatingRow({required this.x, required this.busy, required this.onReport});
  final BusinessRating x;
  final bool busy;
  final VoidCallback onReport;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final named = (x.name ?? '').isNotEmpty;
    final items = [for (final i in x.items) '${i.name} ${tkStarCount(i.stars)}'].join(' · ');
    final state = switch (x.review) {
      'pending' => 'Hidden while Taskiem looks at it',
      'kept' => 'Taskiem kept it',
      'removed' => 'Removed by Taskiem',
      _ => '',
    };
    final words = (x.words ?? '').isNotEmpty;
    return TkListRow(
      title: named ? x.name! : 'Stars only, no name',
      letters: named ? x.name : null,
      icon: named ? null : 'b-star',
      subLead: Semantics(label: tkStarCount(x.stars), child: TkStars(value: x.stars.toDouble(), size: 14)),
      sub: ratingDay(x.date),
      under: words || items.isNotEmpty || state.isNotEmpty
          ? Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (words) Text(x.words!, style: tkText(size: 15, lineHeight: 1.4, color: t.text)),
                if (items.isNotEmpty) Text(items, style: tkText(size: 13.5, lineHeight: 1.35, color: t.muted)),
                if (state.isNotEmpty) Text(state, style: tkText(size: 13.5, weight: 600, color: t.muted)),
              ],
            )
          : null,
      foot: x.review == null || x.review!.isEmpty
          ? TkTextButton(label: busy ? 'Reporting…' : 'Report', semantics: 'Report this rating', onTap: busy ? null : onReport)
          : null,
    );
  }
}
