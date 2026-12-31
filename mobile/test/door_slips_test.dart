// The cards of a customer's chat with a business and of a chat with people
// as slips of paper (docs/spec/mobile-app-look.md, "In a customer's chat"):
// a booking with its day as a calendar's page, an invoice's ways to pay, an
// order invoiced, an offer with its photo, a place, a share; what each says
// to a screen reader, and that large text cuts nothing off.

import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/chat/cards.dart' show PayWays;
import 'package:taskiem/chat/door.dart';
import 'package:taskiem/chat/people_cards.dart';
import 'package:taskiem/chat/rating.dart' show RateCard;
import 'package:taskiem/chat/saved_card.dart';
import 'package:taskiem/kit/page.dart';
import 'package:taskiem/kit/slip.dart';
import 'package:taskiem/kit/stars.dart';
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';
import 'package:taskiem/voice/voice_customers.dart' show answerHead;

import 'guidelines.dart';
import 'looks.dart';
import 'order_card_live_test.dart' show orderCard, steps;
import 'support.dart' show loadFonts;

CustomerCard _card(Map<String, dynamic> j) => CustomerCard.fromJson(jsonDecode(jsonEncode(j)) as Map<String, dynamic>);
PeopleCard _people(Map<String, dynamic> j) => PeopleCard.fromJson(jsonDecode(jsonEncode(j)) as Map<String, dynamic>);

const _braids = {'type': 'booking', 'reference': 'P-B4K7N2', 'service_id': 's2', 'title': 'Booking P-B4K7N2', 'line': 'Braids, Fri 20 Nov at 14:00', 'status': 'received', 'total_kobo': 800000};
const _invoice = {'type': 'invoice', 'invoice_id': 'I1', 'reference': 'INV-0030', 'title': 'Small chops, 3 trays', 'total_kobo': 4500000, 'paid_kobo': 1800000, 'due_kobo': 2700000, 'status': 'part_paid'};
const _share = {'type': 'split', 'title': 'Your share: ₦3,000', 'amount_kobo': 300000, 'what': 'the cake', 'pay_to': {'bank': 'GTBank', 'account_number': '0123456789', 'account_name': 'Ada Obi'}, 'paid': false};

Widget _slips(List<Widget> cards, {TkMode mode = TkMode.light}) => TaskiemApp(
  mode: mode,
  home: TkPageScreen(
    title: 'Slips',
    children: [
      for (final c in cards) TkSlipFrame(width: 312, child: c),
    ],
  ),
);

Widget _booking({VoidCallback? onAction}) => DoorCard(card: _card(_braids), action: 'Book again', onAction: onAction ?? () {});

List<Widget> _all() => [
  DoorCard(card: _card(const {'type': 'booking', 'service_id': 's2', 'title': 'Book Braids', 'minutes': 90, 'total_kobo': 800000}), offer: true, action: 'Book', onAction: () {}),
  _booking(),
  DoorCard(card: _card(_invoice), pay: PayWays(onTransfer: () {}, onWallet: () {}, transferOff: true, reference: 'INV-0030', amountKobo: 2700000), action: 'View invoice', onAction: () {}, onDeclare: () {}),
  DoorCard(card: _card({...orderCard('P-7QX4KD', {'stage': 'ready', 'name': 'Ready', 'line': 'Ready for pickup', 'steps': steps(2)}), 'invoice': {'id': 'I7', 'number': 'INV-0007', 'status': 'paid'}}), action: 'View order', onAction: () {}, onInvoice: () {}),
  DoorCard(card: _card(orderCard('P-K3M8Q1', {'stage': 'on_the_way', 'name': 'On the way', 'line': 'On the way with Bayo', 'rider': 'Bayo', 'rider_phone': '+2348031234567', 'steps': steps(3)})), action: 'View order', onAction: () {}, onCallRider: (_) {}),
  DoorCard(card: _card(const {'type': 'product', 'item_id': 'i2', 'title': 'Jollof tray', 'line': 'Smoky party jollof, feeds ten', 'total_kobo': 2500000}), action: 'See in their shop', onAction: () {}),
  RateCard(card: _card(const {'type': 'rate', 'reference': 'P-1', 'title': 'How was your order?', 'line': 'P-1 · Zobo, 50cl'}), onRate: (_) {}),
  PeopleCardView(card: _people(_share), mine: false, onPaid: (_) {}, onWallet: () {}),
  PeopleCardView(card: _people(const {'type': 'business', 'title': 'Mama’s Kitchen', 'business': 'Mama’s Kitchen', 'area': 'Yaba'}), mine: false, onOpen: () {}),
  PlaceSlip(name: '', onOpen: () {}),
];

void main() {
  setUpAll(loadFonts);

  test('a booking’s line read into its day; anything else is said as it is', () {
    expect(bookedAt('Braids, Fri 20 Nov at 14:00'), (service: 'Braids', weekday: 'Fri', day: '20', month: 'Nov', time: '14:00'));
    expect(bookedAt('Wash, cut and set, Mon 2 Jan at 09:30')?.service, 'Wash, cut and set');
    expect(bookedAt('Braids, next Friday'), isNull);
    expect(bookedAt(''), isNull);
  });

  test('the words: a long state stamped short, how long, an answer’s top', () {
    expect(shortState('Waiting for them to accept'), (stamp: 'Waiting', says: 'Waiting for them to accept'));
    expect(shortState('Preparing'), (stamp: 'Preparing', says: ''));
    expect([minutesWords(45), minutesWords(60), minutesWords(90)], ['45 min', '1 h', '1 h 30 min']);
    expect(answerHead('OR-5K2Q · on its way'), (label: 'Order · OR-5K2Q', figure: '', head: 'On its way'));
    expect(answerHead('You owe Ada Stores ₦12,500'), (label: 'You owe Ada Stores', figure: '₦12,500', head: ''));
    expect(answerHead('Your order is ready'), (label: 'Answered at once', figure: '', head: 'Your order is ready'));
  });

  testWidgets('a booking: its day as a calendar’s page, When and Price, Book again; never read, its line as it is', (t) async {
    t.view.physicalSize = const Size(390, 844);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    var again = 0;
    await t.pumpWidget(_slips([_booking(onAction: () => again++), DoorCard(card: _card({..._braids, 'reference': 'P-2', 'title': 'Booking P-2', 'line': 'Braids, next Friday'}), action: 'Book again', onAction: () {})]));
    await t.pumpAndSettle();
    expect(find.byType(TkCalendarPage), findsOneWidget);
    expect(find.text('NOV'), findsOneWidget);
    expect(find.text('Braids'), findsOneWidget);
    expect(find.text('Waiting'), findsNWidgets(2));
    expect(find.text('Fri 20 Nov at 14:00'), findsOneWidget);
    expect(find.text('₦8,000'), findsNWidgets(2));
    expect(find.text('Braids, next Friday'), findsOneWidget);
    await t.tap(find.text('Book again').first);
    expect(again, 1);
    await expectPressable(t);
    await looks(t, 'booking-slips');
  });

  testWidgets('an invoice part paid: what is due, how much is paid, each way and I paid another way', (t) async {
    final done = <String>[];
    await t.pumpWidget(_slips([
      DoorCard(card: _card(_invoice), pay: PayWays(onTransfer: () => done.add('transfer'), onWallet: () => done.add('wallet'), reference: 'INV-0030', amountKobo: 2700000), action: 'View invoice', onAction: () => done.add('view'), onDeclare: () => done.add('declare')),
    ]));
    await t.pumpAndSettle();
    expect(find.text('₦27,000 due'), findsOneWidget);
    expect(find.text('₦18,000 of ₦45,000 paid'), findsOneWidget);
    for (final x in ['Pay by transfer, ₦27,000, INV-0030', 'Pay from wallet, ₦27,000, INV-0030', 'View invoice INV-0030', 'I paid INV-0030 another way']) {
      await t.tap(find.bySemanticsLabel(x));
    }
    expect(done, ['transfer', 'wallet', 'view', 'declare']);

    // A payment on its way: neither way, and it says so.
    await t.pumpWidget(_slips([DoorCard(card: _card(_invoice), pay: const PayWays.paying(amountKobo: 2700000, reference: 'INV-0030'), action: 'View invoice', onAction: () {})]));
    await t.pumpAndSettle();
    expect(find.text('Paying'), findsOneWidget);
    expect(find.bySemanticsLabel('Paying ₦27,000… INV-0030'), findsOneWidget);
    expect(find.text('Pay from wallet'), findsNothing);
    expect(find.text('View invoice'), findsOneWidget);
  });

  testWidgets('a share: Copy number and both answers on one sent to me; none to copy on my own; busy, neither pressed', (t) async {
    var paid = 0;
    await t.pumpWidget(_slips([PeopleCardView(card: _people(_share), mine: false, onPaid: (_) => paid++, onWallet: () {})]));
    await t.pumpAndSettle();
    expect(find.text('Copy number'), findsOneWidget);
    expect(find.bySemanticsLabel('Pay ₦3,000 from my wallet'), findsOneWidget);
    await t.tap(find.text('Mark as paid'));
    expect(paid, 1);
    await t.pumpWidget(_slips([PeopleCardView(card: _people(_share), mine: true, onPaid: (_) => paid++, busy: true)]));
    await t.pumpAndSettle();
    expect(find.text('Copy number'), findsNothing);
    expect(find.text('To be paid to you at'), findsOneWidget);
    await t.tap(find.text('Mark as paid'), warnIfMissed: false);
    expect(paid, 1);
  });

  testWidgets('a card to pay on an order that did not go ahead says so and asks for nothing', (t) async {
    const pay = {'type': 'pay', 'reference': 'MK-1042', 'title': 'Pay for MK-1042', 'total_kobo': 450000, 'due_kobo': 450000, 'url': 'https://pay.example/MK-1042'};
    for (final (status, word) in [('cancelled', 'Cancelled'), ('expired', 'Expired'), ('declined', 'Declined'), ('refunded', 'Refunded'), ('refund_due', null), ('no_show', null)]) {
      await t.pumpWidget(_slips([DoorCard(card: _card({...pay, 'status': status}), action: 'Pay', onAction: () {}, onWallet: () {})]));
      await t.pumpAndSettle();
      expect(find.text('Pay'), findsNothing, reason: status);
      expect(find.text('Pay from my wallet'), findsNothing, reason: status);
      expect(find.text('To pay'), findsNothing, reason: status);
      expect(find.textContaining('₦4,500 due'), findsNothing, reason: status);
      if (word != null) expect(find.text(word), findsOneWidget);
    }
    // One still to be paid asks as before.
    await t.pumpWidget(_slips([DoorCard(card: _card({...pay, 'status': 'accepted'}), action: 'Pay', onAction: () {}, onWallet: () {})]));
    await t.pumpAndSettle();
    expect(find.text('Pay'), findsOneWidget);
    expect(find.text('To pay'), findsOneWidget);
    expect(find.text('Pay from my wallet'), findsOneWidget);
  });

  testWidgets('one’s own hidden number: no Copy, no Save this', (t) async {
    const card = SavedCard(kind: 'bank_account', name: 'mum', title: 'Mum', sensitive: true, details: {}, lines: [SavedCardLinesItem(label: 'Bank', value: 'GTBank'), SavedCardLinesItem(label: 'Account number', value: '••••2222', sensitive: true)]);
    await t.pumpWidget(_slips([SavedCardView(card: card, mine: true, onSave: () {})]));
    await t.pumpAndSettle();
    await t.tap(find.bySemanticsLabel(RegExp('Show details')));
    await t.pumpAndSettle();
    expect(find.text('••••2222'), findsOneWidget);
    expect(find.bySemanticsLabel('Copy account number'), findsNothing);
    expect(find.bySemanticsLabel('Copy bank'), findsOneWidget);
    expect(find.text('Save this'), findsNothing);
  });

  testWidgets('a rating given in front of you: the stars said once, Change under it', (t) async {
    final card = _card(const {'type': 'rate', 'reference': 'P-1', 'title': 'How was your order?', 'line': 'P-1 · Zobo, 50cl'});
    await t.pumpWidget(_slips([RateCard(card: card, onRate: (_) {}, onChange: () {})]));
    await t.pumpAndSettle();
    expect(find.byType(TkStarPick), findsOneWidget);
    await t.pumpWidget(_slips([RateCard(card: card, rated: const CustomerCardRated(stars: 4, change: true), onRate: (_) {}, onChange: () {})]));
    await t.pumpAndSettle();
    expect(find.text('You rated it'), findsOneWidget);
    expect(find.bySemanticsLabel('4 stars'), findsOneWidget);
    expect(find.bySemanticsLabel('Change your rating'), findsOneWidget);
  });

  for (final mode in [TkMode.light, TkMode.dark]) {
    testWidgets('large text cuts nothing off, everything pressable (${mode.name})', (t) async {
      for (final c in _all()) {
        await expectLargeText(t, _slips([c], mode: mode));
      }
    });
  }
}
