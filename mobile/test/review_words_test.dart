// The words the review of every screen (22 December 2026) changes, kept
// from rewriting what they should not: a bank's capitals, a leak's
// payments account, a held result's family.
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/leak_card.dart' show leakDetailWords;
import 'package:taskiem/chat/pay_diary.dart' show bankNameCase;
import 'package:taskiem/chat/words.dart' show naira;
import 'package:taskiem/school/results_words.dart' show studentFamilyLine;
import 'package:taskiem/voice/voice_command.dart' show answerFigureLine, answerPart, voiceLineParts;

void main() {
  test('a bank name in a person case; codes, short forms and single words kept', () {
    expect(bankNameCase('MUSA I. ALI'), 'Musa I. Ali');
    expect(bankNameCase('TRF FROM CHIDI OKEKE FOR INV-0002'), 'TRF from Chidi Okeke for INV-0002');
    expect(bankNameCase('Paid by ADA EZE GTB'), 'Paid by Ada Eze GTB');
    expect(bankNameCase('You paid ₦45,000 to ADA EZE'), 'You paid ₦45,000 to Ada Eze');
    expect(bankNameCase('GTB'), 'GTB');
  });

  test('a leak names a payments account, never an item or words said', () {
    expect(leakDetailWords('paid into paystack/main'), contains('Paystack (main)'));
    expect(leakDetailWords('sold 3 more rice/beans than held'), contains('rice/beans'));
    expect(leakDetailWords('“refund and/or credit”'), contains('and/or'));
  });

  test('a held result says what is owed, reached or not', () {
    expect(studentFamilyLine({'state': 'held', 'balance_kobo': 4500000, 'nobody': true}, naira), '₦45,000 left to pay · no guardian reached');
    expect(studentFamilyLine({'nobody': true}, naira), 'No guardian reached: no phone on file');
  });

  test('a voice answer: its figure once, its parts with their figures', () {
    expect(answerFigureLine('₦38,000 came in today, 14 sales', '₦38,000'), 'came in today · 14 sales');
    expect(answerPart('14 sales: ₦33,000, 9 by voice'), (what: '14 sales', amount: '₦33,000', more: '9 by voice'));
    expect(answerPart('No sales yet'), isNull);
    expect(voiceLineParts('Invoice INV-0012, Kemi Adeyemi, ₦18,500: made, not sent'), (what: 'Invoice INV-0012', who: 'Kemi Adeyemi', amount: '₦18,500', state: 'made, not sent'));
    expect(voiceLineParts('Sale recorded'), isNull);
  });
}
