// A bill paid from Taskiem that the supplier has not counted yet: never
// "To pay ₦0", but paid, waiting for them to confirm it.

import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/money_sheets.dart' show billHero, billState, billStatus;

void main() {
  final bill = <String, dynamic>{
    'status': 'open',
    'amount_kobo': 25000,
    'paid_kobo': 0,
    'due_kobo': 0,
    'uncounted_kobo': 25000,
    'supplier_name': 'Dangote Stores',
  };

  test('all of it sent, not counted: paid, waiting for the supplier', () {
    expect(billState(bill), 'sent');
    expect(billStatus(billState(bill)).label, 'Paid, not confirmed');
    final h = billHero(bill);
    expect(h.label, 'Paid');
    expect(h.kobo, 25000);
    expect(h.sub, 'Waiting for Dangote Stores to confirm it');
    expect(h.paid, 1.0);
  });

  test('still to pay, or counted: as before', () {
    expect(billState({...bill, 'due_kobo': 25000, 'uncounted_kobo': 0}), 'open');
    expect(billHero({...bill, 'due_kobo': 25000, 'uncounted_kobo': 0}).label, 'To pay');
    expect(billState({...bill, 'status': 'paid', 'paid_kobo': 25000, 'uncounted_kobo': 0}), 'paid');
  });
}
