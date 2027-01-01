// The words the review of every screen (22 December 2026) changes, kept
// from rewriting what they should not: a bank's capitals, a leak's
// payments account, a held result's family.
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/chat/leak_card.dart' show leakDetailWords;
import 'package:taskiem/chat/pay_diary.dart' show bankNameCase;
import 'package:taskiem/chat/words.dart' show naira;
import 'package:taskiem/school/results_words.dart' show effectDone, effectWords, publishTells, releaseWords, sessionWaitingWords, studentFamilyLine;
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
    expect(studentFamilyLine({'nobody': true, 'no_phone': true}, naira), 'Not reached: no guardian’s phone on file');
    // A phone is on file: it is not said to be missing.
    expect(studentFamilyLine({'nobody': true, 'no_phone': false}, naira), 'Not reached: the message could not be sent; it is tried again by itself');
    expect(studentFamilyLine({'nobody': true, 'correction_untold': true, 'no_phone': true}, naira), 'Not told it was corrected: no guardian’s phone on file');
  });

  test('what a press that messages families says first, as the web', () {
    expect(publishTells(12), '12 families are messaged at once. This can’t be undone.');
    expect(effectWords({'cards': 1, 'families': 1, 'unreached': 0}), '1 new report card is made, and 1 family is messaged at once, as its child’s own result changes. The head’s comment stays as it is: read it again beside the new average. This can’t be undone.');
    expect(effectWords({'cards': 2, 'families': 0, 'unreached': 1}), '2 new report cards are made, and no family is messaged. 1 family can’t be reached. The head’s comment stays as it is: read it again beside the new average. This can’t be undone.');
    expect(effectDone({'cards': 2, 'families': 1}), 'Correction approved: 2 new report cards, 1 family messaged');
    expect(releaseWords({'results': 6, 'families': 5, 'unreached': 1}), '5 families are sent 6 held results at once, whatever they owe. 1 family can’t be reached. This can’t be undone.');
    expect(sessionWaitingWords(['First term'], 'JSS 1A'), 'First term is not approved yet for all of JSS 1A. Its scores are left out of the session’s averages and places, and off report cards, until it is.');
  });

  test('a voice answer: its figure once, its parts with their figures', () {
    expect(answerFigureLine('₦38,000 came in today, 14 sales', '₦38,000'), 'came in today · 14 sales');
    expect(answerPart('14 sales: ₦33,000, 9 by voice'), (what: '14 sales', amount: '₦33,000', more: '9 by voice'));
    expect(answerPart('No sales yet'), isNull);
    expect(voiceLineParts('Invoice INV-0012, Kemi Adeyemi, ₦18,500: made, not sent'), (what: 'Invoice INV-0012', who: 'Kemi Adeyemi', amount: '₦18,500', state: 'made, not sent'));
    expect(voiceLineParts('Sale recorded'), isNull);
  });
}
