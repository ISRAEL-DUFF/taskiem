// The calm look's guard (docs/spec/mobile-app-look.md, "The look";
// mobile/CLAUDE.md): it reads the screens' own files and fails on the
// commonest slips back to the old look. It checks the code, not the
// pictures: the screenshot tests (looks_test) and looking at a screen are
// still how a screen is judged. Never raise a limit here to make it pass:
// fix the screen.

import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// The kit and the theme draw the look; these files are the chat's own
/// cards and bubbles, kept as the web chat's (parity_test), not calm pages.
const _notPages = {
  'account_card.dart',
  'alerts.dart',
  'cards.dart',
  'conversation.dart',
  'customer_orders.dart',
  'door.dart',
  'emoji_panel.dart',
  'expense_card.dart',
  'leak_card.dart',
  'live_card.dart',
  'made_tools.dart',
  'menu.dart',
  'page_order_card.dart',
  'pay_transfer.dart',
  'people_cards.dart',
  'product_form.dart',
  'ref_card.dart',
  'taskiem.dart',
  'thread.dart',
};

/// Colours typed into the pages, as they were when calm was done (2
/// December 2026). New ones go in the theme (`TkLook`, the tokens): this
/// number may only go down.
const _typedColoursAtMost = 107;

List<File> _pages() => [
  for (final f in Directory('lib').listSync(recursive: true).whereType<File>())
    if (f.path.endsWith('.dart') &&
        !f.path.startsWith('lib/kit/') &&
        !f.path.startsWith('lib/theme/') &&
        !_notPages.contains(f.uri.pathSegments.last))
      f,
];

void main() {
  final pages = {for (final f in _pages()) f.path: f.readAsStringSync()};

  List<String> found(RegExp re, bool Function(RegExpMatch m) bad) => [
    for (final e in pages.entries)
      for (final m in re.allMatches(e.value))
        if (bad(m)) '${e.key}:${'\n'.allMatches(e.value.substring(0, m.start)).length + 1}: ${m.group(0)}',
  ];

  test('no figure over 30 (tkFigure)', () {
    expect(found(RegExp(r'tkFigure\(context, size: (\d+)'), (m) => int.parse(m.group(1)!) > 30), isEmpty);
  });

  test('no title over 22 (tkDisplay)', () {
    expect(found(RegExp(r'tkDisplay\(size: ([\d.]+)'), (m) => double.parse(m.group(1)!) > 22), isEmpty);
  });

  test('no weight over 700', () {
    expect(found(RegExp(r'weight: ([89]00)'), (_) => true), isEmpty);
  });

  test('no Inter Tight', () {
    expect(found(RegExp('InterTight'), (_) => true), isEmpty);
  });

  test('the open look’s type only on the screens moved to it', () {
    // docs/spec/mobile-app-look.md, "The open look": a page is moved over
    // whole (a TkOpen above it), never given a large title on its own.
    const open = {'lib/chat/today_tab.dart', 'lib/chat/wallet_page.dart', 'lib/chat/orders_tab.dart', 'lib/chat/orders_settings.dart', 'lib/chat/shop.dart', 'lib/chat/chats.dart', 'lib/chat/storefront_orders_page.dart', 'lib/chat/trade_orders_page.dart', 'lib/chat/people_contacts.dart', 'lib/chat/people_standing.dart', 'lib/chat/people_find.dart', 'lib/chat/transactions_page.dart', 'lib/chat/money_page.dart', 'lib/chat/pay_sheet.dart', 'lib/chat/bills.dart', 'lib/chat/bills_page.dart', 'lib/chat/withdraw.dart', 'lib/chat/pin_pad.dart', 'lib/chat/you_wallet.dart', 'lib/chat/your_orders.dart', 'lib/chat/market.dart', 'lib/chat/discover_apps.dart', 'lib/chat/invoices_page.dart', 'lib/chat/invoice_match.dart', 'lib/chat/owing.dart', 'lib/chat/sales.dart', 'lib/chat/sale_page.dart', 'lib/chat/statement_page.dart', 'lib/chat/receipts.dart', 'lib/chat/discover_settings.dart', 'lib/voice/voice_command.dart', 'lib/voice/voice_mic.dart', 'lib/chat/stock_page.dart', 'lib/chat/bookings_page.dart', 'lib/chat/purchases_page.dart', 'lib/school/school_tab.dart', 'lib/school/school_chasing.dart', 'lib/school/school_clearance.dart', 'lib/school/results_setup.dart', 'lib/chat/basket.dart', 'lib/chat/people_scan.dart', 'lib/app/sales_desk.dart', 'lib/app/lock.dart', 'lib/screens/outdated.dart', 'lib/screens/sign_in.dart', 'lib/screens/chat_link.dart', 'lib/chat/profile_screen.dart'};
    // Parts only pages in the open look draw with (Discover, Find a business).
    const parts = {'lib/chat/find_look.dart'};
    // Parts pages of both looks draw with (You's Settings): they ask which
    // look they are in.
    const both = {'lib/chat/biz_page.dart', 'lib/screens/you_account.dart', 'lib/chat/sizes_forms.dart', 'lib/chat/approve.dart'};
    expect(found(RegExp(r'\btkOpenType\('), (_) => true).where((x) => !open.contains(x.split(':').first) && !both.contains(x.split(':').first) && !parts.contains(x.split(':').first)), isEmpty);
    for (final f in both) {
      expect(pages[f], contains('TkOpen.on(context)'), reason: f);
    }
    for (final f in open) {
      expect(pages[f], contains('TkOpen('), reason: f);
      expect(RegExp(r'\b(?:TkCard|TkPineCard|TkHighlight)\(').allMatches(pages[f]!).length, lessThanOrEqualTo(1), reason: '$f: no cards');
    }
  });

  test('no label in capitals (toUpperCase with letter spacing)', () {
    expect(found(RegExp(r'toUpperCase\(\)[^;]{0,200}?letterSpacing', dotAll: true), (_) => true), isEmpty);
  });

  test('no icon white on a coloured square (the kit draws grey line icons)', () {
    // Allowed, each for its reason: the chat's own parts, as the web chat's
    // (a pay chip, the list collected from messages, the tools panel's
    // tiles, the topics card in a chat).
    const allowed = {
      'lib/chat/pay_chip.dart',
      'lib/chat/pay_collect.dart',
      'lib/chat/tools_panel.dart',
      'lib/chat/menu_card.dart',
    };
    expect(found(RegExp(r'TkIcon\([^)]*color: const Color\(0xFFFFFFFF\)'), (_) => true).where((x) => !allowed.contains(x.split(':').first)), isEmpty);
  });

  test('no money figure cut with "…" (a summary is short, a record whole: big_figures_test)', () {
    expect(found(RegExp(r'Text\(\s*(?:naira|compactNaira)\([^;]{0,160}?overflow: TextOverflow\.ellipsis', dotAll: true), (_) => true), isEmpty);
  });

  test('no ring or focus colour on a field: every field is drawn as the Chats search box (tkFieldBox)', () {
    // The kit too: a field is soft, with no outline, and nothing changes on
    // focus but the caret (docs/spec/mobile-app-look.md, "Fields").
    final all = [
      for (final f in Directory('lib').listSync(recursive: true).whereType<File>())
        if (f.path.endsWith('.dart') && !f.path.startsWith('lib/theme/')) f,
    ];
    final bad = [
      for (final f in all)
        for (final m in RegExp(r'\bt\.(?:ring|fieldFocus)\b').allMatches(f.readAsStringSync())) '${f.path}: ${m.group(0)}',
    ];
    expect(bad, isEmpty, reason: 'draw the box with tkFieldBox (kit/kit.dart)');
  });

  test('nothing said twice to a screen reader: no container straight under a TapArea (kit/tap_area.dart)', () {
    // Scrolled out of sight as a sheet comes over the page, the second one
    // stops Flutter's semantics with an error.
    final bad = [
      for (final f in Directory('lib').listSync(recursive: true).whereType<File>())
        if (f.path.endsWith('.dart'))
          for (final m in RegExp(r'Tap(?:Area|Field)\(\s*child: Semantics\((?:(?!child:).)*?container: true', dotAll: true).allMatches(f.readAsStringSync()))
            '${f.path}: ${m.start}',
    ];
    expect(bad, isEmpty);
  });

  test('no more colours typed in than when calm was done', () {
    final n = pages.values.fold(0, (a, s) => a + RegExp(r'Color\(0x').allMatches(s).length);
    expect(n, lessThanOrEqualTo(_typedColoursAtMost), reason: 'a colour for a page belongs in the theme (TkLook, the tokens)');
  });
}
