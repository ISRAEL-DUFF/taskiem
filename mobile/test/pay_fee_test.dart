import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/pay_many.dart' show batchMoneyLines;
import 'package:taskiem/chat/pay_sheet.dart' show feeRangeWords, payFeeWords;

// The fee before paying (the cleanup's P2, the founder's D3): the quote, or
// the payments account's published range, never "shows after paying"; as
// the web's lib/payments.ts feeWords and lib/batches.ts batchMoney.

Payment _p({int? quote, int? low, int? high, String route = 'bank', String id = 'p1', int amount = 4500000}) => Payment.fromJson({
      'id': id,
      'payee': '@chidi',
      'bank_name': 'GTBank',
      'account': '••6789',
      'amount_kobo': amount,
      'personal': false,
      'prepared_by': 'u1',
      'purpose': 'delivery',
      'started_from': 'tools',
      'status': 'prepared',
      'created_at': '2026-12-06T10:00:00Z',
      'route': route,
      'fee_quote_kobo': quote,
      'fee_low_kobo': ?low,
      'fee_high_kobo': ?high,
    });

void main() {
  test('one payment: the quote, the range, or the receipt', () {
    expect(payFeeWords(_p(quote: 2500)), '₦45,000 + ₦25 fee');
    expect(payFeeWords(_p(low: 1000, high: 5000)), '₦10–₦50');
    expect(payFeeWords(_p(low: 2500, high: 2500)), '₦25');
    expect(payFeeWords(_p()), 'On the receipt');
    expect(payFeeWords(_p(route: 'wallet', quote: 0)), 'Taskiem wallet · arrives at once, no fee');
    expect(feeRangeWords(1075, 5375), '₦10.75–₦53.75');
  });

  test('a list: the quotes and the ranges added up', () {
    PaymentBatch b(List<Payment> ps, int fees, int unknown) => PaymentBatch.fromJson({
          'id': 'b1',
          'status': 'prepared',
          'kind': 'list',
          'title': 'Riders',
          'count': ps.length,
          'failed': 0,
          'paid_kobo': 0,
          'total_kobo': 0,
          'waiting': 0,
          'created_by': 'u1',
          'created_at': '2026-12-06T10:00:00Z',
          'payments': [for (final p in ps) p.toJson()],
          'fees_kobo': fees,
          'fees_unknown': unknown,
        });
    expect(batchMoneyLines(b([_p(id: 'a'), _p(id: 'b')], 0, 2)).first, ('Fees', 'On the receipt'));
    expect(batchMoneyLines(b([_p(id: 'a', low: 1000, high: 5000), _p(id: 'b', low: 1000, high: 5000)], 0, 2)).first, ('Fees', '₦20–₦100'));
    expect(batchMoneyLines(b([_p(id: 'a', quote: 2500), _p(id: 'b', low: 1000, high: 5000)], 2500, 1)).first, ('Fees', '₦35–₦75'));
    expect(batchMoneyLines(b([_p(id: 'a', quote: 2500), _p(id: 'b')], 2500, 1)).first, ('Fees', '₦25 + more on the receipt'));
  });
}
