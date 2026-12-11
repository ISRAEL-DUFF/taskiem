// The Pay sheet as a message's reading fills it (POST /v1/payments/read,
// read by the understanding engine): the number, the bank, the amount and
// what it is for when the message names one of the choices.

import 'package:flutter_test/flutter_test.dart';

import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/pay_chip.dart';

void main() {
  const forChoices = ['a bill', 'wages', 'a delivery', 'a refund', 'stock bought', 'other'];
  const account = ChatAction(
    id: 'pay.account',
    title: 'Pay an account number',
    line: '',
    icon: 'money',
    does: 'asks',
    opens: 'form',
    fields: [
      ChatField(key: 'number', kind: 'account', label: 'Account number'),
      ChatField(key: 'bank', kind: 'bank', label: 'Which bank?'),
      ChatField(key: 'amount', kind: 'money', label: 'How much?'),
      ChatField(key: 'for', kind: 'choice', label: 'What is it for?', choices: forChoices),
    ],
  );
  const person = ChatAction(
    id: 'pay.person',
    title: 'Pay someone',
    line: '',
    icon: 'money',
    does: 'asks',
    opens: 'form',
    fields: [
      ChatField(key: 'who', kind: 'payee', label: 'Who?'),
      ChatField(key: 'amount', kind: 'money', label: 'How much?'),
      ChatField(key: 'for', kind: 'choice', label: 'What is it for?', choices: forChoices),
    ],
  );

  test('a reading fills the number, bank, amount and what it is for', () {
    final r = ReadPaymentResponse.fromJson({
      'found': true, 'account_number': '0123456789', 'bank_name': 'Guaranty Trust Bank', 'amount_kobo': 4500000, 'name': 'chidi okeke',
      'purpose': 'stock', 'pay_for': 'stock bought', 'confidence': 0.9, 'read_by': 'rules',
    });
    final fill = payFromReading((account: account, person: person), r)!;
    expect(fill.action.id, 'pay.account');
    expect(fill.initial, {'number': '0123456789', 'bank': 'Guaranty Trust Bank', 'amount': '45000', 'for': 'stock bought'});
  });

  test('a saved account by its name, with what it is for', () {
    final r = ReadPaymentResponse.fromJson({'found': true, 'account_number': '0123456789', 'payee': 'chidi', 'amount_kobo': 500000, 'pay_for': 'wages'});
    final fill = payFromReading((account: null, person: person), r)!;
    expect(fill.initial, {'who': '@chidi', 'amount': '5000', 'for': 'wages'});
  });

  test('a choice the form does not offer is left for the person', () {
    final r = ReadPaymentResponse.fromJson({'found': true, 'account_number': '0123456789', 'pay_for': 'school fees'});
    final fill = payFromReading((account: account, person: null), r)!;
    expect(fill.initial.containsKey('for'), isFalse);
  });
}
