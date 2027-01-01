// The year a date's words leave out: "14 Oct" this year, "14 Oct 2025"
// another.

import 'package:flutter/foundation.dart' show visibleForTesting;

/// What the tests' "this year" is, where a screen reads the real clock: their
/// data is from the end of 2026, and their pictures say its days without the
/// year. Without it every one of them fails at new year.
@visibleForTesting
int? testYear;

/// The year [now] is in, as a date's words compare it.
int thisYear(DateTime now) => testYear != null && now.year == DateTime.now().year ? testYear! : now.year;
