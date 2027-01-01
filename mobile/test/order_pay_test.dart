// Paying for an order as soon as the seller accepts it (docs/spec/
// business-links.md, "Paying for an order now"; drawn 28 December 2026):
// its words, its slips on both sides, the pay sheet that comes up when the
// order is accepted, the choice on the review, the money on the order's
// own pages, and a bill that is never a debt.

import 'dart:convert';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:taskiem/api/api.g.dart';
import 'package:taskiem/app/session.dart' show MemoryKeyStore;
import 'package:taskiem/app/store.dart';
import 'package:taskiem/chat/bills_page.dart';
import 'package:taskiem/chat/chats.dart';
import 'package:taskiem/chat/conversation.dart';
import 'package:taskiem/chat/money_sheets.dart' show billHero;
import 'package:taskiem/chat/order_pay.dart' show OrderPaySheet;
import 'package:taskiem/chat/order_pay_words.dart';
import 'package:taskiem/chat/order_sheet.dart';
import 'package:taskiem/chat/purchase_view.dart';
import 'package:taskiem/chat/purchases_page.dart';
import 'package:taskiem/chat/tools.dart' show purchaseState;
import 'package:taskiem/chat/trade_orders_page.dart';
import 'package:taskiem/chat/words.dart';
import 'package:taskiem/kit/kit.dart' show TkAppLook;
import 'package:taskiem/kit/open.dart' show TkOpen;
import 'package:taskiem/kit/sheet.dart' show TkSheet;
import 'package:taskiem/main.dart';
import 'package:taskiem/theme/theme.dart';

import 'guidelines.dart';
import 'looks.dart';
import 'pay_in_chat_fakes.dart';
import 'support.dart';
import 'treat_fixture.dart';

const _market = 'Bayo Rice Mills';
const _rivers = 'Rivers Foods';
const _kobo = 5600000;

/// 10:42 the next day, on the clock of the machine.
final _by = () {
  final d = linkAt.toLocal();
  return DateTime(d.year, d.month, d.day + 1, 10, 42);
}();
String _at(int minutes) => linkAt.add(Duration(minutes: minutes)).toUtc().toIso8601String();

LinkDocCard _doc(String doc, String event, [Map<String, Object?>? pay]) =>
    LinkDocCard.fromJson({'doc': doc, 'event': event, 'reference': 'PO-0007', 'id': 'P7', 'amount_kobo': _kobo, 'pay': {'how': 'now', ...?pay}});

Map<String, Object?> _wait([Map<String, Object?>? more]) => {'by': _by.toUtc().toIso8601String(), 'bill': 'B1', 'bill_number': 'INV-0008', ...?more};
Map<String, Object?> _paid([Map<String, Object?>? more]) => {'paid_at': _at(-20), 'paid_how': 'wallet', 'bill': 'B1', 'bill_number': 'INV-0008', ...?more};
Map<String, Object?> _refund(String status, [Map<String, Object?>? more]) => _paid({
  'refund': {'status': status, 'amount_kobo': _kobo, ...?more},
});

/// A card of order [ref] in the chat, [m] minutes from its clock.
Map<String, Object?> _card(String doc, String event, String ref, Map<String, Object?> pay, int m, {bool mine = false}) => linkCard(
  'c-$ref-$event',
  {'doc': doc, 'event': event, 'reference': ref, 'id': ref, 'amount_kobo': _kobo, 'pay': {'how': 'now', ...pay}},
  _at(m),
  mine: mine,
);

Map<String, Object?> _bill({List<String> ways = const ['transfer', 'taskiem', 'wallet_now'], List<String>? approvers, Map<String, Object?>? pending}) => {
  ...billJson(ways: ways, payNow: {...walletRoute(stepUp: ways.contains('wallet_now') ? const ['pin'] : const []), 'approvers': ?approvers}, pending: pending),
  'amount_kobo': _kobo,
  'due_kobo': _kobo,
  'supplier_name': _market,
  'pay_by': _by.toUtc().toIso8601String(),
};

Map<String, dynamic> _purchase(Map<String, Object?> pay, [Map<String, Object?> more = const {}]) => {
  'id': 'P7',
  'reference': 'PO-0007',
  'supplier': _market,
  'supplier_id': 'S1',
  'link_id': linkId,
  'status': 'sent',
  'seller_status': 'accepted',
  'total_kobo': _kobo,
  'received_kobo': 0,
  'owed_kobo': 0,
  'sent_at': _at(-60),
  'created_at': _at(-60),
  'lines': [
    {'id': 'l1', 'item_id': 'x', 'item': 'Ofada rice, 25kg', 'unit': 'bag', 'quantity': 2, 'cost_kobo': 2800000, 'received': 0},
  ],
  'pay': {'how': 'now', ...pay},
  ...more,
};

Map<String, dynamic> _trade(Map<String, Object?> pay, [Map<String, Object?> more = const {}]) => {
  'id': 'T7',
  'reference': 'PO-0007',
  'order_reference': 'P-7QX4KD',
  'buyer_name': _rivers,
  'link': linkId,
  'status': 'accepted',
  'total_kobo': _kobo,
  'created_at': _at(-60),
  'lines': [
    {'item': 'Ofada rice, 25kg', 'unit': 'bag', 'quantity': 2, 'price_kobo': 2800000},
  ],
  'pay': {'how': 'now', ...pay},
  ...more,
};

Future<void> _settle(WidgetTester t) async {
  for (var i = 0; i < 10; i++) {
    await t.runAsync(() => Future<void>.delayed(const Duration(milliseconds: 30)));
    await t.pump(const Duration(milliseconds: 60));
  }
  await t.pump(const Duration(milliseconds: 500));
}

void _phone(WidgetTester t, [double height = 1600]) {
  t.view.physicalSize = Size(390, height);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
}

Finder _label(String start) => find.bySemanticsLabel(RegExp('^${RegExp.escape(start)}'));

Future<void> _press(WidgetTester t, String label) async {
  final f = _label(label);
  await t.ensureVisible(f.last);
  await t.pump();
  await t.tap(f.last);
  await _settle(t);
}

Future<void> _drain(WidgetTester t) async {
  await t.pumpWidget(const SizedBox());
  await t.pump(const Duration(seconds: 10));
}

/// The chat with [them], holding [cards] alone.
Future<ConversationData> _chat(WidgetTester t, String them, List<Map<String, Object?>> cards, {Map<String, Object?> Function()? bill, List<http.Request>? calls, List<Map<String, Object?>> Function()? next, Future<http.Response?> Function(http.Request)? also, List<Map<String, Object?>>? kept}) async {
  final l = linkedChat(
    extra: const [],
    bill: bill,
    calls: calls,
    also: (req) async {
      final own = await also?.call(req);
      if (own != null) return own;
      if (req.method == 'GET' && req.url.path == '/v1/link-chats/$linkId/messages') {
        return okJson({'messages': req.url.queryParameters.containsKey('after') ? (next?.call() ?? const []) : cards, 'typing': false});
      }
      return null;
    },
  );
  final list = (Fixture('chat-tunde').json('/v1/link-chats') as Map)['conversations'] as List;
  final conv = LinkConversation.fromJson({...(list.firstWhere((c) => (c as Map)['link'] == linkId) as Map).cast<String, dynamic>(), 'name': them});
  if (kept != null) {
    // What the phone kept of this chat, days ago.
    final tmp = Directory.systemTemp.createTempSync('order-pay');
    LocalStore.enabled = true;
    LocalStore.dataRoot = () async => Directory('${tmp.path}/data');
    LocalStore.mediaRoot = () async => Directory('${tmp.path}/media');
    addTearDown(() {
      LocalStore.current?.close();
      LocalStore.current = null;
      LocalStore.enabled = false;
      tmp.deleteSync(recursive: true);
    });
    final store = (await t.runAsync(() => LocalStore.open('t_u1', MemoryKeyStore())))!;
    store.keepMessages(linkId, [for (final m in kept) m.cast<String, dynamic>()]);
    l.chats.auth.local = store;
  }
  final data = ConversationData(l.chats, conv, follow: false);
  await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: ConversationScreen(data: data)));
  await _settle(t);
  await _settle(t);
  return data;
}

void main() {
  setUpAll(loadFonts);
  holdWords();

  group('the words', () {
    final now = linkAt;
    List<String>? lines(String doc, String event, Map<String, Object?> pay, String them, [LinkDocCard? current]) => paySlipLines(_doc(doc, event, pay), them, current: current, now: now);

    test('until when; what paying later gives; what happens next', () {
      expect(byWords(_by, now), '10:42 tomorrow');
      expect(byWords(DateTime(_by.year, _by.month, _by.day - 1, 23, 59), now), '23:59 today');
      expect(payLaterHint(const SellerCheckoutPayLater(termsDays: 30, limitKobo: 50000000, leftKobo: 32000000), _kobo, _market), 'You have ₦320,000 left to use · 30 days to pay');
      expect(payLaterHint(const SellerCheckoutPayLater(leftKobo: 4000000), _kobo, _market), 'You have ₦40,000 left. This order is over that, so it waits for $_market');
      expect(payLaterHint(const SellerCheckoutPayLater(termsDays: 1), 1, _market), '1 day to pay');
      expect(payLaterHint(const SellerCheckoutPayLater(), 1, _market), 'The bill comes with the order, to pay later');
      expect(payWords(later: false, choice: false, delivery: true), 'You pay once they accept, by wallet or transfer. An order not paid in a day cancels itself, and nobody owes anything. Delivery as you agree in the chat.');
      expect(payWords(later: true, choice: true, delivery: false), 'The bill arrives here.');
    });

    test('to pay only between accepted and paid', () {
      expect(toPay(null), isFalse);
      expect(toPay(_doc('purchase', 'ordered').pay), isFalse);
      expect(toPay(_doc('purchase', 'accept', _wait()).pay), isTrue);
      expect(toPay(_doc('purchase', 'paid', {..._wait(), ..._paid()}).pay), isFalse);
      expect(toPay(_doc('purchase', 'unpaid', {'unpaid': true}).pay), isFalse);
    });

    test('the buyer\'s slips', () {
      expect(lines('purchase', 'accept', _wait(), _market), ['They accepted it', 'Pay by 10:42 tomorrow, or it cancels itself']);
      expect(lines('purchase', 'paid', _paid(), _market), ['You paid from your wallet', 'They are preparing it']);
      expect(lines('purchase', 'unpaid', {'unpaid': true}, _market), ['It was not paid in time', 'Nobody owes anything']);
      expect(lines('purchase', 'cancel_agreed', _refund('due'), _market), ['They agreed to cancel it', '₦56,000 is on its way to your wallet']);
      expect(lines('purchase', 'refund_by_hand', _refund('by_hand', {'by_hand': true}), _market), ['It is cancelled', 'They send ₦56,000 back to you']);
      final st = payStatus(_doc('purchase', 'accept', _wait()))!;
      expect((st.word, st.tone, st.step), ('To pay', CardTone.warn, 1));
      expect(payStatus(_doc('purchase', 'refunded', _refund('sent')))!.steps, ['Cancelled', 'On its way', 'In your wallet']);
      // An older slip no longer asks for what is done.
      expect(lines('purchase', 'accept', _wait(), _market, _doc('purchase', 'paid', {..._wait(), ..._paid()})), ['They accepted it']);
    });

    test('the seller\'s slips', () {
      expect(lines('order', 'ordered', {}, _rivers), ['They sent it', 'They pay once you accept']);
      expect(lines('order', 'auto_accepted', _wait(), _rivers), ['Accepted by itself', 'Prepare it once they pay. They have until 10:42 tomorrow']);
      expect(lines('order', 'paid', _paid(), _rivers), ['They paid from their wallet', 'You can prepare it now']);
      expect(lines('order', 'refund_short', _refund('short', {'short_kobo': 4400000}), _rivers), ['You cancelled it', 'Your wallet has ₦12,000. Add ₦44,000 and the refund goes by itself']);
      expect(lines('order', 'refund_to_send', _refund('by_hand', {'by_hand': true}), _rivers), ['You cancelled it', 'Send ₦56,000 back to them, then mark it sent']);
      expect(payStatus(_doc('order', 'refund_short', _refund('short')))!.word, 'Refund waiting');
    });

    test('why a new one waits, where orders are accepted by themselves', () {
      const few = OrderWaits(why: 'stock', item: 'Ofada rice, 25kg', unit: 'bag', left: 1);
      LinkDocCard ordered(Map<String, Object?> waits) => LinkDocCard.fromJson({..._doc('order', 'ordered').toJson(), 'waits': waits});
      final c = ordered(few.toJson());
      expect(paySlipLines(c, _rivers, now: now), ['They sent it. They pay once you accept', 'It waits for you: you have only 1 bag left']);
      expect(cardSub(c, other: _rivers, now: now), '₦56,000 · they pay once you accept. It waits for you: you have only 1 bag left');
      expect(paySlipLines(ordered({'why': 'price'}), _rivers, now: now)!.last, 'It waits for you: they suggested another price');
      expect(paySlipLines(c, _rivers, current: _doc('order', 'paid', _paid()), now: now), ['They sent it'], reason: 'accepted since');
      expect(waitsWords(few, named: true), 'you have only 1 bag of Ofada rice, 25kg left');
      expect(waitsWords(const OrderWaits(why: 'stock', item: 'Tissue', left: 0), named: true), 'you have no Tissue left');
      expect(waitsWords(const OrderWaits(why: 'stock', item: 'Tissue', left: 3), named: true), 'you have only 3 Tissue left');
      expect(waitsWords(const OrderWaits(why: 'no_price', item: 'Tissue')), 'Tissue has no price');
      expect(waitsWords(const OrderWaits(why: 'later')), 'you have not let them pay later');
      final o = {..._trade({}, {'status': 'received'}), 'waits': few.toJson()};
      expect(sellerAsk(o, now), 'It waits for you: you have only 1 bag of Ofada rice, 25kg left.');
      expect(sellerAsk({...o, 'over_limit_at': 'x'}, now), 'Accept it, change it, or decline it.');
    });

    test('one a seller wrote for the buyer: paid as they confirm', () {
      LinkDocCard card(String doc, String event, {Map<String, Object?>? pay, Map<String, Object?>? later}) =>
          LinkDocCard.fromJson({'doc': doc, 'event': event, 'reference': 'PO-0007', 'amount_kobo': _kobo, 'pay': ?pay, 'later': ?later});
      const now1 = {'how': 'now'};
      List<String>? said(LinkDocCard c, String them, [LinkDocCard? current]) => paySlipLines(c, them, current: current, now: now);
      final ours = card('purchase', 'proposed', pay: now1), theirs = card('order', 'proposed', pay: now1);
      expect(cardLine(ours, false, _market), '$_market wrote order PO-0007 for you');
      expect(cardLine(theirs, true, _rivers), 'You wrote order PO-0007 for $_rivers');
      expect(said(ours, _market), ['They wrote it for you', 'You pay as you confirm']);
      expect(said(theirs, _rivers), ['You wrote it for them', 'They pay as they confirm']);
      expect(said(card('purchase', 'proposed', pay: now1, later: {'terms_days': 14}), _market), ['They wrote it for you', 'Pay as you confirm, or in 14 days']);
      expect(said(card('order', 'proposed', pay: now1, later: {'terms_days': 1}), _rivers), ['You wrote it for them', 'They pay as they confirm, or in 1 day']);
      expect(said(card('purchase', 'proposed', later: {'terms_days': 14}), _market), ['They wrote it for you', 'You pay later, in 14 days']);
      expect(said(card('purchase', 'proposed'), _market), ['They wrote it for you'], reason: 'an older server says nothing of paying');
      expect(cardSub(ours, other: _market, now: now), '₦56,000 · you pay as you confirm');
      expect((cardStatus(ours, now).word, cardStatus(theirs, now).word), ('To confirm', 'Waiting'));
      final done = card('purchase', 'confirmed', pay: {'how': 'now', ..._wait()});
      expect(said(ours, _market, done), ['They wrote it for you'], reason: 'answered since');
      expect(said(done, _market), ['You confirmed it', 'Pay by 10:42 tomorrow, or it cancels itself']);
      expect(cardStatus(done, now).word, 'To pay');
      expect(isDiary(done, true), isFalse, reason: 'its ways to pay need the slip');
      final seller = card('order', 'confirmed', pay: {'how': 'now', ..._wait()});
      expect(said(seller, _rivers), ['They confirmed it', 'Prepare it once they pay. They have until 10:42 tomorrow']);
      expect(cardLine(seller, false, _rivers), '$_rivers confirmed order PO-0007');
      expect(cardStatus(seller, now).word, 'Not paid yet');
      expect(paySlipLines(card('order', 'confirmed'), _rivers, now: now), isNull, reason: 'paid later: as it was');
    });

    test('how an order not sent is paid, once it is', () {
      PurchaseOrderPayWays w(Map<String, dynamic> j) => PurchaseOrderPayWays.fromJson(j);
      expect(draftPays(null), '');
      expect(draftPays(w({'now': true, 'default': 'now'})), 'You pay once they accept.');
      expect(draftPays(w({'now': true, 'later': {'terms_days': 14}, 'default': 'later'})), 'Pay once they accept, or in 14 days.');
      expect(draftPays(w({'now': false, 'later': {'terms_days': 1}, 'default': 'later'})), 'You pay later, in 1 day.');
    });

    test('money back for what did not come: the order stands delivered', () {
      Map<String, Object?> back(String status, [Map<String, Object?>? more]) => _refund(status, {'amount_kobo': 560000, 'missing': true, ...?more});
      expect(lines('purchase', 'delivered', back('due'), _market), ['They delivered it', '₦5,600 for what did not come is on its way to your wallet']);
      expect(lines('purchase', 'delivered', back('due'), _market, _doc('purchase', 'refunded', back('sent'))), ['They delivered it'], reason: 'it came since');
      expect(lines('order', 'delivered', back('due'), _rivers), ['You delivered it', '₦5,600 goes back to them for what did not come']);
      expect(lines('purchase', 'agree', back('by_hand', {'by_hand': true}), _market), ['They agreed your count', 'They send ₦5,600 back to you for what did not come']);
      expect(lines('purchase', 'refunded', back('sent'), _market), ['₦5,600 is back in your wallet', 'For what did not come']);
      expect(lines('order', 'refund_short', back('short', {'short_kobo': 440000}), _rivers), ['Not all of it came', 'Your wallet has ₦1,200. Add ₦4,400 and the refund goes by itself']);
      expect(lines('order', 'refund_to_send', back('by_hand', {'by_hand': true}), _rivers), ['Not all of it came', 'Send ₦5,600 back to them, then mark it sent']);
      final st = payStatus(_doc('purchase', 'refunded', back('sent')))!;
      expect((st.word, st.step, st.steps), ('Refunded', 4, paySteps));
      expect(payStatus(_doc('order', 'refund_short', back('short')))!.step, 4);
      expect(isMissingNews(_doc('purchase', 'refunded', back('sent'))), isTrue);
      expect(isMissingNews(_doc('purchase', 'refunded', _refund('sent'))), isFalse);
      expect((purchaseState(_purchase(back('sent'), {'seller_status': 'delivered'})).step), 4);
      final o = _trade(back('short', {'short_kobo': 440000}), {'status': 'delivered'});
      expect(sellerAsk(o, now), 'Add ₦4,400 to your wallet and ₦5,600 for what did not come goes back to $_rivers by itself.');
      expect(sellerAsk({...o, 'short_at': 'x'}, now), contains('Agree their count'));
    });

    test('paid later, on the terms the seller gives', () {
      LinkDocCard card(String doc, String event, Map<String, Object?> later, [Map<String, Object?>? more]) =>
          LinkDocCard.fromJson({'doc': doc, 'event': event, 'reference': 'PO-0007', 'amount_kobo': _kobo, 'later': later, ...?more});
      List<String>? said(LinkDocCard c, [LinkDocCard? current]) => paySlipLines(c, _rivers, current: current, now: now);
      expect(said(card('order', 'auto_accepted', {'terms_days': 30})), ['Accepted by itself', 'They pay later, within 30 days']);
      expect(said(card('order', 'accept', {})), ['You accepted it', 'They pay later']);
      expect(said(card('purchase', 'auto_accepted', {'terms_days': 1})), ['They accepted it', 'You pay later, within 1 day']);
      expect(said(card('purchase', 'accept', {'terms_days': 0})), ['They accepted it', 'You pay later, on the day of the invoice']);
      final over = card('order', 'ordered', {'terms_days': 30, 'limit_kobo': 50000000, 'left_kobo': 2000000, 'over_kobo': 3600000});
      expect(said(over), ['They sent it, to pay later', 'It waits for you: it is ₦36,000 over their limit']);
      expect(said(over, card('order', 'accept', {'terms_days': 30})), ['They sent it, to pay later'], reason: 'accepted since');
      expect(said(card('order', 'ordered', {'needs_limit': true}, {'waits': {'why': 'limit'}})), ['They sent it, to pay later', 'It waits for you: they have no limit yet']);
      expect(said(card('purchase', 'ordered', {'terms_days': 30})), ['You sent it, to pay later']);
      expect(cardSub(card('order', 'accept', {'terms_days': 30}), other: _rivers, now: now), '₦56,000 · they pay later, within 30 days');
      expect(cardStatus(over, now).word, 'New');
      expect(stepsFor(over), orderSteps);
      expect(overLimitWords(over.later), ('₦36,000 over their limit', 'So it waits for you. They have ₦20,000 left of ₦500,000. Accept it and they pay within 30 days.'));
      expect(overLimitWords(const OrderLater(overKobo: 100, limitKobo: 5000)).$2, 'So it waits for you. They have nothing left of ₦50. Accept it and they pay later.');
      expect(overLimitWords(null).$1, 'Past their credit limit', reason: 'an older server');
    });

    test('what did not come of one paid later already', () {
      LinkDocCard card(String doc, String event, String status, [Map<String, Object?>? more]) => LinkDocCard.fromJson({
        'doc': doc, 'event': event, 'reference': 'PO-0007', 'amount_kobo': _kobo,
        'later': {'terms_days': 30, 'refund': {'status': status, 'amount_kobo': 560000, 'missing': true, ...?more}},
      });
      List<String>? said(LinkDocCard c, [LinkDocCard? current]) => paySlipLines(c, _rivers, current: current, now: now);
      expect(said(card('purchase', 'agree', 'due')), ['They agreed your count', '₦5,600 for what did not come is on its way to your wallet']);
      expect(said(card('purchase', 'agree', 'due'), card('purchase', 'refunded', 'sent')), ['They agreed your count']);
      expect(said(card('order', 'refund_short', 'short', {'short_kobo': 440000})), ['Not all of it came', 'Your wallet has ₦1,200. Add ₦4,400 and the refund goes by itself']);
      expect(said(card('purchase', 'refunded', 'sent')), ['₦5,600 is back in your wallet', 'For what did not come']);
      expect(said(card('order', 'refunded', 'sent')), ['₦5,600 went back to them from your wallet', 'For what did not come']);
      expect(cardLine(card('purchase', 'refunded', 'sent'), false, _rivers), '₦5,600 is back in your wallet');
      expect(isMissingNews(card('purchase', 'refunded', 'sent')), isTrue);
      final st = payStatus(card('order', 'refund_short', 'short'))!;
      expect((st.word, st.step, st.steps), ('Refund waiting', 3, orderSteps));
      expect(cardStatus(card('purchase', 'agree', 'due'), now).word, 'Count agreed');
      final o = {..._trade({}, {'status': 'delivered'}), 'pay': null, 'later': {'refund': {'status': 'short', 'amount_kobo': 560000, 'short_kobo': 440000, 'missing': true}}};
      expect(sellerAsk(o, now), 'Add ₦4,400 to your wallet and ₦5,600 for what did not come goes back to $_rivers by itself.');
    });

    test('an order paid later reads as it did', () {
      final c = LinkDocCard.fromJson({'doc': 'purchase', 'event': 'accept', 'reference': 'PO-0007', 'amount_kobo': _kobo});
      expect(cardLine(c, false, _market), '$_market accepted order PO-0007');
      expect(paySlipLines(c, _market, now: now), isNull);
      expect(cardStatus(c, now).word, 'Accepted');
      expect(stepsFor(c), orderSteps);
    });

    test('the order\'s page: Paid is a step of its own; the seller cannot prepare it unpaid', () {
      final wait = purchaseState(_purchase(_wait(), {'seller_status': 'awaiting_payment'}));
      expect((wait.word, wait.step, wait.steps), ('To pay', 1, paySteps));
      expect(purchaseState(_purchase(_paid())).step, 2);
      expect(purchaseState(_purchase(_paid())).word, 'Paid');
      expect(purchaseState(_purchase(_paid(), {'seller_status': 'delivered'})).step, 4);
      expect(purchaseState(_purchase(_refund('sent'), {'status': 'cancelled'})).word, 'Refunded');
      expect(purchaseState({..._purchase({}), 'pay': null}).step, 1);
      expect(sellerLine(_purchase(_wait(), {'seller_status': 'awaiting_payment'})), contains('or it cancels itself'));
      final o = _trade(_wait(), {'status': 'awaiting_payment'});
      final can = sellerSteps(o);
      expect((can.ready, can.dispatched, can.delivered, can.cancel), (false, false, false, true));
      expect(sellerAsk(o, now), 'Prepare it once $_rivers pays. They have until 10:42 tomorrow, or it cancels itself.');
      expect(tradeStands(o).words, 'Waiting for payment');
    });

    test('an order cancelled before it was paid is not to be paid', () {
      expect(orderToBePaid(_purchase(_wait(), {'seller_status': 'awaiting_payment'})), isTrue);
      expect(orderToBePaid(_purchase(_wait(), {'status': 'cancelled'})), isFalse);
      expect(orderToBePaid(_purchase(_wait(), {'seller_status': 'cancelled'})), isFalse);
      expect(billHero({'status': 'void', 'amount_kobo': _kobo, 'pay_by': _by.toUtc().toIso8601String(), 'supplier_name': _market}).sub, 'The order was cancelled. Nobody owes anything.');
    });
    test('a bill waiting to be paid is never owed', () {
      final b = <String, dynamic>{'status': 'open', 'due_kobo': 100, 'due_on': '2026-11-20'};
      final o = <String, dynamic>{'status': 'open', 'due_kobo': 500, 'pay_by': _by.toUtc().toIso8601String()};
      expect(billsDue([b, o]), 100);
      expect(ordersDue([b, o]), 500);
      expect(payByWords(o, now), 'pay by 10:42 tomorrow');
      expect(payByWords(b, now), '');
    });
  });

  testWidgets('accepted while the chat is open: the pay sheet comes up once, and pays from the wallet', (t) async {
    _phone(t, 844);
    final calls = <http.Request>[];
    var accepted = false;
    final d = await _chat(
      t,
      _market,
      [_card('purchase', 'ordered', 'PO-0007', {}, -30, mine: true)],
      bill: _bill,
      calls: calls,
      next: () => accepted ? [_card('purchase', 'accept', 'PO-0007', _wait(), -1)] : const [],
      also: (req) async => req.url.path == '/v1/bills/B1/pay-now' ? okJson(payNowAnswer('paid'), 202) : null,
    );
    expect(find.text('You pay once they accept'), findsOneWidget);
    accepted = true;
    await d.pull();
    await _settle(t);
    await _settle(t);
    expect(find.text('Pay ₦56,000'), findsOneWidget);
    expect(find.text('$_market accepted your order'), findsOneWidget);
    expect(find.text('₦186,500 in it · Free'), findsOneWidget);
    expect(find.text('An account number for this order'), findsOneWidget);
    expect(find.text('Pay by 10:42 tomorrow, or the order cancels itself. It stays in the chat till then.'), findsOneWidget);
    await looks(t, 'order-pay-sheet');
    await expectPressable(t);
    await t.tap(find.text('₦186,500 in it · Free'));
    await _settle(t);
    for (final x in '1357'.split('')) {
      await t.tap(find.bySemanticsLabel(RegExp('^$x\$')).last);
      await t.pump();
    }
    await _settle(t);
    final sent = calls.where((r) => r.url.path == '/v1/bills/B1/pay-now').toList();
    expect(sent, hasLength(1));
    expect(find.text('$_market accepted your order'), findsNothing);
    // Asked once: it does not come up again on the next read.
    await d.pull();
    await _settle(t);
    expect(find.text('$_market accepted your order'), findsNothing);
    await _drain(t);
  });

  testWidgets('accepted while the chat was closed: no sheet comes up on opening it; the slip has the ways', (t) async {
    _phone(t);
    final ordered = _card('purchase', 'ordered', 'PO-0007', {}, -300, mine: true);
    final d = await _chat(t, _market, [ordered, _card('purchase', 'accept', 'PO-0007', _wait(), -120)], bill: _bill, kept: [ordered]);
    expect(find.text('To pay'), findsWidgets);
    expect(find.text('$_market accepted your order'), findsNothing);
    await d.pull();
    await _settle(t);
    expect(find.text('$_market accepted your order'), findsNothing);
    expect(_label('Pay by transfer'), findsOneWidget);
    await _drain(t);
  });

  testWidgets('two taps on Pay from wallet ask for the PIN once', (t) async {
    _phone(t, 1000);
    final calls = <http.Request>[];
    await _chat(t, _market, [_card('purchase', 'accept', 'PO-0007', _wait(), -20)], bill: _bill, calls: calls);
    final pay = _label('Pay from wallet');
    await t.tap(pay.last);
    await t.tap(pay.last, warnIfMissed: false);
    await _settle(t);
    await _settle(t);
    final pin = find.bySemanticsLabel(RegExp('^1\$'));
    expect(pin, findsOneWidget);
    // Closed once, no second one is under it.
    Navigator.of(t.element(pin.last)).pop();
    await _settle(t);
    expect(pin, findsNothing);
    await _drain(t);
  });

  testWidgets('while a message is being written the sheet stays away; the slip has the ways', (t) async {
    _phone(t);
    var accepted = false;
    final calls = <http.Request>[];
    final d = await _chat(t, _market, [_card('purchase', 'ordered', 'PO-0007', {}, -30, mine: true)], bill: _bill, calls: calls, next: () => accepted ? [_card('purchase', 'accept', 'PO-0007', _wait(), -1)] : const []);
    await t.enterText(find.byType(EditableText).last, 'Please send');
    accepted = true;
    await d.pull();
    await _settle(t);
    await _settle(t);
    expect(find.text('$_market accepted your order'), findsNothing);
    // Its first slip stands where the order does now, too.
    expect(find.text('To pay'), findsNWidgets(2));
    await _press(t, 'Pay by transfer');
    expect(calls.where((r) => r.method == 'POST' && r.url.path == '/v1/bills/B1/transfer'), hasLength(1));
    await _drain(t);
  });

  testWidgets('someone who cannot pay asks; their approver is named', (t) async {
    _phone(t);
    await _chat(t, _market, [_card('purchase', 'accept', 'PO-0007', _wait(), -5)], bill: () => _bill(ways: const ['transfer', 'taskiem', 'wallet_approval'], approvers: const ['Tunde']));
    // Opened with it already accepted: nothing comes up by itself.
    expect(find.text('$_market accepted your order'), findsNothing);
    expect(_label('Ask to pay from wallet'), findsOneWidget);
    await _drain(t);
  });

  testWidgets('sent to approve: its slip says so, with no ways left on it', (t) async {
    _phone(t);
    await _chat(t, _market, [_card('purchase', 'accept', 'PO-0007', _wait(), -5)], bill: () => _bill(ways: const [], pending: billPending()));
    expect(find.textContaining('Tunde'), findsWidgets);
    expect(_label('Pay by transfer'), findsNothing);
    await _drain(t);
  });

  testWidgets('the buyer\'s slips: to pay, paid, not in time, asked, agreed, refunded; Order again', (t) async {
    _phone(t, 2300);
    await _chat(t, _market, bill: _bill, also: (req) async => switch ((req.method, req.url.path)) {
      ('GET', '/v1/link-chats/$linkId/items') => okJson({'whose': 'theirs', 'items': [{'item_id': 'x', 'name': 'Ofada rice, 25kg', 'unit': 'bag', 'price_kobo': 2800000, 'min_quantity': 1, 'available': true}]}),
      ('GET', '/v1/supplier-prices') => okJson({'suppliers': [{'link': linkId, 'business': 'b', 'name': _market, 'updated_at': _at(-90), 'items': [{'item_id': 'x', 'name': 'Ofada rice, 25kg', 'unit': 'bag', 'price_kobo': 2800000, 'min_quantity': 1, 'available': true}]}]}),
      ('GET', '/v1/stock/purchases/PO-0010') => okJson({'purchase': _purchase({'unpaid': true}, {'status': 'cancelled', 'seller_status': 'cancelled'})}),
      _ => null,
    }, [
      _card('purchase', 'ordered', 'PO-0006', {}, -60, mine: true),
      _card('purchase', 'accept', 'PO-0007', _wait(), -55),
      _card('purchase', 'paid', 'PO-0009', _paid(), -50),
      _card('purchase', 'unpaid', 'PO-0010', {'unpaid': true}, -45),
      _card('purchase', 'cancel_asked', 'PO-0011', _paid(), -40, mine: true),
      _card('purchase', 'cancel_agreed', 'PO-0012', _refund('due'), -35),
      _card('purchase', 'refunded', 'PO-0013', _refund('sent', {'sent_at': _at(-30)}), -30),
    ]);
    for (final w in ['You sent it', 'They accepted it', 'You paid from your wallet', 'It was not paid in time', 'You asked to cancel it', 'They agreed to cancel it', '₦56,000 is back in your wallet']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(_label('View refund'), findsOneWidget);
    await looks(t, 'order-pay-buyer');
    await expectPressable(t);
    await _press(t, 'Order again');
    expect(find.text('Order from $_market'), findsOneWidget);
    await _drain(t);
  });

  testWidgets('the seller\'s slips; Keep or Cancel and refund; Mark it sent', (t) async {
    _phone(t, 2600);
    final calls = <http.Request>[];
    await _chat(
      t,
      _rivers,
      calls: calls,
      also: (req) async => req.method == 'GET' && req.url.path == '/v1/trade-orders/PO-0014' ? okJson({'order': _trade(_refund('by_hand', {'by_hand': true}))}) : null,
      [
        _card('order', 'ordered', 'PO-0006', {}, -60),
        _card('order', 'auto_accepted', 'PO-0007', _wait(), -55),
        _card('order', 'paid', 'PO-0009', _paid(), -50),
        _card('order', 'unpaid', 'PO-0010', {'unpaid': true}, -45),
        _card('order', 'cancel_asked', 'PO-0011', _paid(), -40),
        _card('order', 'refund_short', 'PO-0013', _refund('short', {'short_kobo': 4400000}), -35, mine: true),
        _card('order', 'refund_to_send', 'PO-0014', _refund('by_hand', {'by_hand': true}), -30, mine: true),
        _card('order', 'refunded', 'PO-0015', _refund('sent', {'sent_at': _at(-25)}), -25),
      ],
    );
    for (final w in ['They pay once you accept', 'Accepted by itself', 'You can prepare it now', 'They did not pay in time', 'They paid, and asked to cancel it', 'Send ₦56,000 back to them, then mark it sent']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(_label('Add money'), findsOneWidget);
    await looks(t, 'order-pay-seller');
    await expectPressable(t);
    await _press(t, 'Cancel and refund');
    expect(find.text('Cancel and refund PO-0011?'), findsOneWidget);
    expect(find.text('$_rivers paid ₦56,000 for it. The money goes back to them from your wallet.'), findsOneWidget);
    await _press(t, 'Cancel and refund');
    expect(calls.where((r) => r.method == 'POST' && r.url.path == '/v1/trade-orders/PO-0011/cancel'), hasLength(1));
    await _press(t, 'Mark it sent');
    await _press(t, 'Yes, it is sent');
    expect(calls.where((r) => r.method == 'POST' && r.url.path == '/v1/storefront/orders/P-7QX4KD/refunded'), hasLength(1));
    await _drain(t);
  });

  testWidgets('why orders wait, and money back for what did not come; All came stays on the delivery', (t) async {
    _phone(t, 2600);
    final calls = <http.Request>[];
    Map<String, Object?> waits(Map<String, Object?> m, Map<String, Object?> why) => {...m, 'card': {...m['card']! as Map, 'waits': why}};
    Map<String, Object?> back(String status, [Map<String, Object?>? more]) => _refund(status, {'amount_kobo': 560000, 'missing': true, ...?more});
    await _chat(t, _rivers, calls: calls, [
      waits(_card('order', 'ordered', 'PO-0008', {}, -60), {'why': 'stock', 'item': 'Ofada rice, 25kg', 'unit': 'bag', 'left': 1}),
      waits(_card('order', 'ordered', 'PO-0009', {}, -55), {'why': 'price'}),
      _card('order', 'refund_short', 'PO-0013', back('short', {'short_kobo': 440000}), -50, mine: true),
      _card('purchase', 'delivered', 'PO-0014', back('due'), -40),
      _card('purchase', 'refunded', 'PO-0014', back('sent', {'sent_at': _at(-39)}), -39),
    ]);
    for (final w in ['It waits for you: you have only 1 bag left', 'It waits for you: they suggested another price', 'Not all of it came', '₦5,600 is back in your wallet']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(_label('All came'), findsOneWidget);
    await looks(t, 'order-pay-waits');
    await expectPressable(t);
    await _press(t, 'All came');
    expect(calls.where((r) => r.method == 'POST' && r.url.path.endsWith('/all-came')), hasLength(1));
    await _drain(t);
  });

  testWidgets('How will you pay? on the review: Pay now first, Pay later where they give it', (t) async {
    _phone(t, 1400);
    final bodies = <Map<String, dynamic>>[];
    Object? pay = {'now': true, 'later': {'terms_days': 30, 'limit_kobo': 50000000, 'left_kobo': 32000000}};
    final f = Fixture('chats');
    Future<void> open() async {
      final chats = ChatsData(
        f.auth(also: (req) async {
          final treat = treatAnswers(req);
          if (treat != null) return treat;
          final p = req.url.path;
          if (req.method == 'GET') {
            return switch (p) {
              '/v1/supplier-prices' => okJson({'suppliers': [{'link': 'L1', 'business': _market, 'name': 'Wholesale', 'updated_at': '2020-01-01T00:00:00Z', 'items': [{'item_id': 'rice', 'name': 'Ofada rice, 25kg', 'unit': 'bag', 'price_kobo': 2800000, 'min_quantity': 2, 'available': true}]}]}),
              '/v1/supplier-prices/L1/checkout' => okJson({'pickup': false, 'delivery': false, 'zones': <Object>[], 'pickup_places': <Object>[], 'deliver_to': {'address': '', 'phone': ''}, 'pay': pay}),
              '/v1/item-links/L1' => okJson({'item_links': [memory('Ofada rice', 'record', sellerItem: 'rice')]}),
              '/v1/stock/suppliers' => okJson({'suppliers': [{'id': 'S1', 'name': _market, 'link_id': 'L1'}]}),
              '/v1/stock/purchases' => okJson({'purchases': <Object>[]}),
              '/v1/stock' => okJson({'keeps_stock': true, 'items': <Object>[]}),
              _ => null,
            };
          }
          if (p == '/v1/supplier-prices/L1/order') {
            bodies.add((jsonDecode(req.body) as Map).cast<String, dynamic>());
            return okJson({'purchase': {'id': 'P1', 'reference': 'PO-0007'}});
          }
          return okJson(<String, Object>{});
        }),
        now: () => f.at,
      )..load();
      await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: TkAppLook(child: TkOpen(child: OrderSheet(chats: chats, link: 'L1', business: _market, start: const OrderStart(qty: {'rice': 2}))))));
      await _settle(t);
      await _press(t, 'Review order');
    }

    await open();
    expect(find.text('How will you pay?'), findsOneWidget);
    expect(find.text('You have ₦320,000 left to use · 30 days to pay'), findsOneWidget);
    expect(find.textContaining('An order not paid in a day cancels itself'), findsOneWidget);
    await looks(t, 'order-pay-review');
    await expectPressable(t);
    await _press(t, 'Pay later');
    expect(find.text('Delivery as you agree in the chat. The bill arrives here.'), findsOneWidget);
    await _press(t, 'Place order');
    expect(bodies.single['pay'], 'later');
    await _drain(t);

    // Pay now alone: told, not asked.
    pay = {'now': true};
    await open();
    expect(find.text('How will you pay?'), findsNothing);
    expect(find.textContaining('You pay once they accept, by wallet or transfer.'), findsOneWidget);
    await _press(t, 'Place order');
    expect(bodies.last['pay'], 'now');
    await _drain(t);

    // A seller on an older Taskiem: as before, and nothing said of it.
    pay = null;
    await open();
    expect(find.textContaining('Delivery and payment as you agree'), findsOneWidget);
    await _press(t, 'Place order');
    expect(bodies.last.containsKey('pay'), isFalse);
    await _drain(t);
  });

  Future<List<http.Request>> page(WidgetTester t, Widget Function(ChatsData chats) child, Map<String, Object?> Function(http.Request req) answer) async {
    final calls = <http.Request>[];
    final f = Fixture('chats');
    final chats = ChatsData(
      f.auth(also: (req) async {
        calls.add(req);
        final treat = treatAnswers(req);
        if (treat != null) return treat;
        final own = answer(req);
        return own.isEmpty ? (req.method == 'GET' ? null : okJson(<String, Object>{})) : okJson(own);
      }),
      now: () => f.at,
    )..load();
    await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: child(chats)));
    await _settle(t);
    return calls;
  }

  testWidgets('an order paid or cancelled meanwhile says so, not that it cannot be opened', (t) async {
    _phone(t, 1000);
    for (final (order, words) in [
      (_purchase({'paid_at': _at(-2), 'paid_how': 'transfer'}), 'PO-0007 is paid.'),
      (_purchase({'by': _by.toUtc().toIso8601String()}, {'status': 'cancelled', 'seller_status': 'cancelled'}), 'PO-0007 was cancelled. Nobody owes anything.'),
    ]) {
      await page(
        t,
        (c) => OrderPaySheet(auth: c.auth, order: (id: 'P7', reference: 'PO-0007', seller: _market, kobo: _kobo, by: _by, bill: null)),
        (r) => r.url.path == '/v1/stock/purchases/P7' ? {'purchase': order} : const {},
      );
      await _settle(t);
      expect(find.text(words), findsOneWidget);
      await _drain(t);
    }
  });

  testWidgets('View order, paid: how, its bill, and Cancel asks for the money back', (t) async {
    _phone(t, 1000);
    final said = <String?>[];
    final calls = await page(
      t,
      (c) => TkAppLook(child: TkOpen(child: TkSheet(title: 'PO-0007', body: PurchaseView(auth: c.auth, purchase: _purchase(_paid()), onSaved: said.add, onReorder: (_) {})))),
      (_) => const {},
    );
    expect(find.text('Paid from your wallet'), findsOneWidget);
    expect(find.text('Bill INV-0008'), findsOneWidget);
    expect(find.text('Paid · kept in Bills'), findsOneWidget);
    expect(find.bySemanticsLabel(RegExp('^Placed, done; Accepted, done; Paid, done; On the way, not yet')), findsOneWidget);
    await looks(t, 'order-pay-paid');
    await expectPressable(t);
    await _press(t, 'Cancel the order');
    expect(find.text('Ask to cancel PO-0007?'), findsOneWidget);
    expect(find.text('You paid ₦56,000 for it. If $_market agrees, the money comes back to your wallet.'), findsOneWidget);
    await _press(t, 'Ask to cancel');
    expect(calls.where((r) => r.url.path == '/v1/stock/purchases/P7/cancel'), hasLength(1));
    expect(said.single, 'Asked $_market to cancel PO-0007');
    await _drain(t);
  });

  testWidgets('View order, to pay: Pay opens the ways', (t) async {
    _phone(t, 1000);
    await page(
      t,
      (c) => TkAppLook(child: TkOpen(child: TkSheet(title: 'PO-0007', body: PurchaseView(auth: c.auth, purchase: _purchase(_wait(), {'seller_status': 'awaiting_payment'}), onSaved: (_) {}, onReorder: (_) {})))),
      (r) => switch (r.url.path) {
        '/v1/bills/B1' => _bill(),
        '/v1/payments/balance' => {'available_kobo': 18650000, 'from': 'wallet', 'quotes_fee': false, 'wallet': true},
        _ => const {},
      },
    );
    expect(_label('Reorder'), findsNothing);
    await _press(t, 'Pay ₦56,000');
    expect(find.text('₦186,500 in it · Free'), findsOneWidget);
    await _drain(t);
  });

  testWidgets('the order\'s own page, to pay', (t) async {
    _phone(t, 1500);
    await page(t, (c) => PurchasePage(auth: c.auth, id: 'P7', follow: false), (r) => r.method == 'GET' && r.url.path == '/v1/stock/purchases/P7' ? {'purchase': _purchase(_wait(), {'seller_status': 'awaiting_payment'})} : const {});
    expect(find.text('To pay · kept in Bills'), findsOneWidget);
    expect(_label('Pay ₦56,000'), findsOneWidget);
    await _drain(t);
  });

  testWidgets('the seller\'s page: waiting, then paid, then money to send back', (t) async {
    _phone(t, 1500);
    var o = _trade(_wait(), {'status': 'awaiting_payment'});
    Future<List<http.Request>> open() => page(t, (c) => TradeOrderPage(auth: c.auth, id: 'T7', follow: false), (r) => r.method == 'GET' && r.url.path == '/v1/trade-orders/T7' ? {'order': o} : const {});
    await open();
    expect(find.text('Waiting for payment'), findsWidgets);
    expect(_label('It is ready'), findsNothing);
    expect(_label('Cancel the order'), findsOneWidget);
    await _drain(t);
    o = _trade(_paid(), {'invoice_id': 'INV-0008'});
    final calls = await open();
    expect(find.text('Paid from their wallet'), findsOneWidget);
    await looks(t, 'order-pay-seller-page');
    await expectPressable(t);
    await _press(t, 'Cancel and refund');
    expect(find.text('$_rivers paid ₦56,000 for it. The money goes back to them from your wallet.'), findsOneWidget);
    await _press(t, 'Cancel and refund');
    expect(calls.where((r) => r.url.path == '/v1/trade-orders/T7/cancel'), hasLength(1));
    await _drain(t);
    o = _trade(_refund('by_hand', {'by_hand': true}), {'status': 'cancelled'});
    final again = await open();
    await _press(t, 'Mark it sent');
    await _press(t, 'Yes, it is sent');
    expect(again.where((r) => r.url.path == '/v1/storefront/orders/P-7QX4KD/refunded'), hasLength(1));
    await _drain(t);
  });

  testWidgets('the seller\'s page: why it waits; then not all came, and that money going back', (t) async {
    _phone(t, 1100);
    var o = {..._trade({}, {'status': 'received'}), 'place_accepts': true, 'waits': {'why': 'stock', 'item': 'Ofada rice, 25kg', 'unit': 'bag', 'left': 1}};
    Future<void> open() => page(t, (c) => TradeOrderPage(auth: c.auth, id: 'T7', follow: false), (r) => r.method == 'GET' && r.url.path == '/v1/trade-orders/T7' ? {'order': o} : const {});
    await open();
    expect(find.text('It waits for you: you have only 1 bag of Ofada rice, 25kg left.'), findsOneWidget);
    expect(_label('Accept'), findsOneWidget);
    await looks(t, 'order-pay-seller-waits');
    await _drain(t);
    o = _trade(_refund('short', {'amount_kobo': 560000, 'short_kobo': 440000, 'missing': true}), {'status': 'delivered', 'invoice_id': 'INV-0008'});
    await open();
    expect(find.text('Add ₦4,400 to your wallet and ₦5,600 for what did not come goes back to $_rivers by itself'), findsOneWidget);
    expect(find.text('Add money'), findsOneWidget);
    await looks(t, 'order-pay-seller-missing');
    await expectPressable(t);
    await _drain(t);
  });

  testWidgets('paid later, in the chat: accepted by itself, over the limit, and money back of a bill paid already', (t) async {
    _phone(t, 2300);
    Map<String, Object?> later(Map<String, Object?> m, Map<String, Object?> l) => {...m, 'card': {...(m['card']! as Map)..remove('pay'), 'later': l}};
    Map<String, Object?> back(String status, [Map<String, Object?>? more]) => {'terms_days': 30, 'refund': {'status': status, 'amount_kobo': 560000, 'missing': true, ...?more}};
    await _chat(t, _rivers, [
      later(_card('order', 'auto_accepted', 'PO-0006', {}, -60), {'terms_days': 30}),
      later(_card('order', 'ordered', 'PO-0007', {}, -55), {'terms_days': 30, 'limit_kobo': 50000000, 'left_kobo': 2000000, 'over_kobo': 3600000}),
      later(_card('order', 'refund_short', 'PO-0008', {}, -50, mine: true), back('short', {'short_kobo': 440000})),
      later(_card('purchase', 'agree', 'PO-0014', {}, -40), back('due')),
      later(_card('purchase', 'refunded', 'PO-0015', {}, -39), back('sent', {'sent_at': _at(-39)})),
    ]);
    for (final w in ['They pay later, within 30 days', 'It waits for you: it is ₦36,000 over their limit', 'Not all of it came', 'They agreed your count', '₦5,600 is back in your wallet']) {
      expect(find.text(w), findsOneWidget, reason: w);
    }
    expect(_label('Add money'), findsOneWidget);
    await looks(t, 'order-later-chat');
    await expectPressable(t);
    await _drain(t);
  });

  testWidgets('the seller\'s page of one over their limit; and of money going back of a bill paid already', (t) async {
    _phone(t, 1100);
    var o = {..._trade({}, {'status': 'received', 'over_limit_at': _at(-5)}), 'pay': null, 'later': {'terms_days': 30, 'limit_kobo': 50000000, 'left_kobo': 2000000, 'over_kobo': 3600000}};
    Future<void> open() => page(t, (c) => TradeOrderPage(auth: c.auth, id: 'T7', follow: false), (r) => r.method == 'GET' && r.url.path == '/v1/trade-orders/T7' ? {'order': o} : const {});
    await open();
    expect(find.text('₦36,000 over their limit'), findsOneWidget);
    expect(_label('Accept'), findsOneWidget);
    await looks(t, 'order-later-over');
    await _drain(t);
    o = {..._trade({}, {'status': 'delivered', 'invoice_id': 'INV-0008'}), 'pay': null, 'later': {'refund': {'status': 'short', 'amount_kobo': 560000, 'short_kobo': 440000, 'missing': true}}};
    await open();
    expect(find.text('Add money'), findsOneWidget);
    await _drain(t);
  });

  for (final size in [1.6, 2.0]) {
    testWidgets('large text ($size): the sheet and the slips keep every word', (t) async {
      _phone(t, 1400);
      t.platformDispatcher.textScaleFactorTestValue = size;
      addTearDown(t.platformDispatcher.clearTextScaleFactorTestValue);
      await _chat(t, _market, bill: _bill, [_card('purchase', 'accept', 'PO-0007', _wait(), -5)]);
      expect(find.text('Pay by 10:42 tomorrow, or it cancels itself'), findsOneWidget);
      expect(t.takeException(), isNull);
      await _drain(t);
    });
  }

  group('an order the seller wrote for the buyer', () {
    Map<String, dynamic> drafted(Map<String, dynamic> ways) => _purchase({}, {'status': 'drafted', 'seller_status': 'proposed', 'sent_at': null, 'pay': null, 'pay_ways': ways});
    const both = {
      'now': true,
      'later': {'terms_days': 14, 'limit_kobo': 80000000, 'left_kobo': 62000000},
      'default': 'later',
    };

    Future<List<http.Request>> open(WidgetTester t, Map<String, dynamic> ways, {Map<String, dynamic>? done}) async {
      _phone(t, 760);
      final calls = <http.Request>[];
      var now = drafted(ways);
      await _chat(
        t,
        _market,
        [_card('purchase', 'proposed', 'PO-0007', const {}, -30)..['card'] = {'doc': 'purchase', 'event': 'proposed', 'reference': 'PO-0007', 'id': 'P7', 'amount_kobo': _kobo, 'pay': {'how': 'now'}, 'later': ?(ways['later'] == null ? null : {'terms_days': 14})}],
        bill: _bill,
        calls: calls,
        also: (req) async {
          if (req.url.path == '/v1/stock/purchases/P7') return okJson({'purchase': now});
          if (req.url.path == '/v1/stock/purchases/P7/confirm-proposed') return okJson({'purchase': now = done ?? _purchase(_wait(), {'seller_status': 'awaiting_payment', 'status': 'confirmed'})});
          if (req.url.path == '/v1/stock/purchases/P7/cancel') return okJson({'purchase': now});
          return null;
        },
      );
      return calls;
    }

    String? sent(List<http.Request> calls) => calls.where((c) => c.url.path.endsWith('/confirm-proposed')).map((c) => c.body).firstOrNull;

    testWidgets('Confirm and pay: confirmed, then the ways to pay', (t) async {
      final calls = await open(t, const {'now': true, 'default': 'now'});
      expect(find.text('To confirm'), findsOneWidget);
      expect(find.text('View order'), findsOneWidget);
      await looks(t, 'wrote-buyer');
      await _press(t, 'Confirm and pay PO-0007');
      expect(sent(calls), '{"pay":"now"}');
      expect(find.byType(OrderPaySheet), findsOneWidget);
      expect(find.text('You confirmed PO-0007 with $_market'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('where they let us pay later: how, first', (t) async {
      final calls = await open(t, both, done: _purchase({}, {'status': 'confirmed', 'pay': null, 'later': {'terms_days': 14}}));
      await looks(t, 'wrote-buyer-later');
      await _press(t, 'Confirm PO-0007');
      expect(sent(calls), isNull);
      expect(find.text('You have ₦620,000 left to use · 14 days to pay'), findsOneWidget);
      await looks(t, 'wrote-how');
      await t.tap(find.text('Pay later'));
      await _settle(t);
      expect(sent(calls), '{"pay":"later"}');
      expect(find.byType(OrderPaySheet), findsNothing);
      expect(find.text('Confirmed, and $_market is told'), findsOneWidget);
      await _drain(t);
    });

    testWidgets('its page opened to pay it (Pay from wallet on WhatsApp): the ways, once; not where it is paid', (t) async {
      for (final (pay, opens) in [(_wait(), true), ({..._wait(), ..._paid()}, false)]) {
        _phone(t, 1000);
        await t.pumpWidget(const SizedBox());
        final l = linkedChat(
          extra: const [],
          bill: _bill,
          also: (req) async => req.url.path == '/v1/stock/purchases/P7' ? okJson({'purchase': _purchase(pay, {'seller_status': 'awaiting_payment'})}) : null,
        );
        await t.pumpWidget(TaskiemApp(mode: TkMode.light, home: PurchasePage(auth: l.chats.auth, id: 'P7', follow: false, pay: 'wallet')));
        await _settle(t);
        expect(find.textContaining('PIN').evaluate().isNotEmpty || find.byType(OrderPaySheet).evaluate().isNotEmpty, opens);
        await _drain(t);
      }
    });

    testWidgets('Cancel asks first', (t) async {
      final calls = await open(t, const {'now': true, 'default': 'now'});
      await _press(t, 'Cancel PO-0007');
      expect(find.text('Cancel PO-0007?'), findsOneWidget);
      expect(calls.where((c) => c.url.path.endsWith('/cancel')), isEmpty);
      await t.tap(find.text('Cancel the order'));
      await _settle(t);
      expect(calls.where((c) => c.url.path.endsWith('/cancel')), hasLength(1));
      await _drain(t);
    });

    testWidgets('the seller\'s side: waiting, then confirmed and not paid yet', (t) async {
      _phone(t, 760);
      await _chat(t, _rivers, [_card('order', 'proposed', 'PO-0007', const {}, -30, mine: true), _card('order', 'confirmed', 'PO-0007', _wait(), -20)]);
      expect(find.text('Not paid yet'), findsWidgets);
      expect(find.textContaining('They confirmed it', findRichText: true), findsOneWidget);
      await looks(t, 'wrote-seller');
      await _drain(t);
    });
  });
}
