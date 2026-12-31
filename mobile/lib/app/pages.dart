// A list the server gives a page at a time, `next_offset` saying where the
// next one starts: invoices, orders to suppliers.

import '../api/transport.dart';

typedef PagesRead = ({
  List<Map<String, dynamic>> rows,

  /// Where the next page starts; null when these are all.
  int? next,

  /// The first page as answered, for what it says besides its rows.
  Map<String, dynamic> first,
});

/// The rows under [key] at [path], from the first page on until [want] are
/// read: read again after Show more, a list keeps as many as it had. A row
/// that moved to the next page meanwhile is there once.
Future<PagesRead> readPages(Transport t, String path, String key, {Map<String, String> query = const {}, int want = 1}) async {
  Future<Map<String, dynamic>> page(Map<String, String> q) async => (await t.send('GET', path, query: q.isEmpty ? null : q) as Map).cast<String, dynamic>();
  List<Map<String, dynamic>> of(Map<String, dynamic> r) => [for (final x in (r[key] as List? ?? const [])) if (x is Map) x.cast<String, dynamic>()];
  final first = await page(query);
  final rows = of(first);
  final seen = {for (final x in rows) x['id']};
  var next = (first['next_offset'] as num?)?.toInt();
  while (next != null && rows.length < want) {
    final r = await page({...query, 'offset': '$next'});
    rows.addAll(of(r).where((x) => x['id'] == null || seen.add(x['id'])));
    final after = (r['next_offset'] as num?)?.toInt();
    next = after != null && after > next ? after : null;
  }
  return (rows: rows, next: next, first: first);
}
