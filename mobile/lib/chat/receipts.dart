// Receipts and credit notes in the chats (the drawing "Pay in the chat",
// phones 1, 3, 4 and 6; docs/spec/invoices-and-money-log.md §6.7). Every
// payment of an invoice or an order gets the business's own numbered
// receipt, which Taskiem makes and sends into the chat it was paid in, on
// both sides: its card ("Receipt · RCT-2026-0042", Paid or Voided, the
// amount, who paid, what it was for, how, what is still to pay, View
// receipt and Download PDF), and its page (the business, Paid in full or
// what is left, whom from, when, how, the invoice and the order, the check
// link, Download PDF and Share). Money kept as the customer's credit gets a
// credit note, drawn the same way.

import 'dart:typed_data';

import 'package:flutter/widgets.dart';
import 'package:share_plus/share_plus.dart';

import '../api/api.g.dart';
import '../app/auth.dart';
import '../app/links.dart' show openInBrowser;
import '../app/lock.dart' show stepOut;
import '../kit/forms.dart' show errorWords;
import '../kit/icon.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/open.dart';
import '../kit/open_money.dart' show TkWordsFoot;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkCta;
import '../kit/slip.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart' show handOffFile;
import 'doc_slip.dart' show SlipWords;
import 'file_card.dart' show PdfViewerScreen;
import 'words.dart' show naira;

// --- words ---

/// How a receipt was paid: "Bank transfer, Wema Bank", "Taskiem wallet".
String receiptMethodWords(String method, [String? detail]) {
  final d = (detail ?? '').trim();
  final word = switch (method) {
    'transfer' => 'Bank transfer',
    'wallet' => 'Taskiem wallet',
    'card' => 'Card',
    'cash' => 'Cash',
    'credit' => 'Credit',
    _ => 'Other',
  };
  return d.isEmpty || method == 'wallet' ? word : '$word, $d';
}

/// The line over a receipt on the payer's side: "You paid ₦85,000 from
/// your wallet" (the server's words for a linked chat's note).
String youPaidWords(String method, int kobo) => switch (method) {
  'transfer' => 'You paid ${naira(kobo)} by transfer',
  'wallet' => 'You paid ${naira(kobo)} from your wallet',
  'cash' => 'You paid ${naira(kobo)} in cash',
  'credit' => '${naira(kobo)} of your credit paid it',
  _ => 'You paid ${naira(kobo)}',
};

/// Why a receipt was voided, as the chat says it.
String receiptVoidWords(ReceiptCard r) =>
    'Receipt ${r.number} was voided: ${r.voidReason == 'the money went back to the payer' ? 'the money went back to the payer' : 'the payment was undone'}.';

/// What a receipt was for: "INV-0008 · order P-F8N6E3".
String receiptFor(ReceiptCard r) => [
  if ((r.invoiceNumber ?? '').isNotEmpty) r.invoiceNumber!,
  if ((r.orderReference ?? '').isNotEmpty) (r.invoiceNumber ?? '').isEmpty ? 'Order ${r.orderReference}' : 'order ${r.orderReference}',
].join(' · ');

const _months = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/// "12 Dec 2026, 21:41", in the phone's time.
String receiptWhen(DateTime d) {
  final l = d.toLocal();
  String two(int n) => n.toString().padLeft(2, '0');
  return '${l.day} ${_months[l.month - 1]} ${l.year}, ${two(l.hour)}:${two(l.minute)}';
}

/// A check link as shown: without its scheme.
String linkShown(String link) => link.replaceFirst(RegExp(r'^https?://'), '');

/// A credit note's words: the first paragraph (its number is on the card).
String creditWords(String line) => line.split('\n').first.trim();

/// Why money was kept as credit, when the chat gives no words.
String creditReasonWords(String reason, int kobo, String business) => switch (reason) {
  'paid_twice' => 'Your transfer of ${naira(kobo)} came after it was paid. It’s kept as your credit with $business.',
  'wallet_after_paid' => 'Your wallet payment of ${naira(kobo)} came after it was paid. It’s kept as your credit with $business.',
  _ => 'You paid ${naira(kobo)} more than was due. It’s kept as your credit with $business.',
};

// --- the PDF ---

/// A receipt's or credit note's PDF ([path], an API route): read, then
/// Taskiem's PDF viewer (Share and Save there). Said in a toast when it
/// cannot be read.
Future<void> openDocPdf(BuildContext context, Auth auth, String path, String name, {String from = 'Taskiem'}) async {
  final Uint8List bytes;
  try {
    bytes = Uint8List.fromList(await auth.transport.bytes(path));
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
    return;
  }
  if (!context.mounted) return;
  await Navigator.of(context).push<void>(
    TkRoute<void>(pageBuilder: (_, _, _) => PdfViewerScreen(bytes: bytes, name: '$name.pdf', type: 'application/pdf', from: from, at: DateTime.now())),
  );
}

/// Share a receipt: its PDF where it can be read, else its check link.
Future<void> shareDoc(BuildContext context, Auth auth, {String? pdfPath, required String name, String? link}) async {
  if (pdfPath != null) {
    try {
      final bytes = Uint8List.fromList(await auth.transport.bytes(pdfPath));
      await handOffFile(bytes, '$name.pdf', 'application/pdf', null);
      return;
    } on Object catch (e) {
      if (context.mounted && (link ?? '').isEmpty) showTkToast(context, errorWords(e), error: true);
      if ((link ?? '').isEmpty) return;
    }
  }
  if ((link ?? '').isEmpty) return;
  await stepOut(() => SharePlus.instance.share(ShareParams(text: '$name: $link', subject: name)));
}

// --- the cards ---

/// A receipt's slip in a chat, a till's (docs/spec/mobile-app-look.md,
/// "Paper slips"): "Receipt · RCT-2026-0042" stamped Paid (or Voided), the
/// amount, [who] ("You paid Kola Supplies", "Vedhub paid you · Taskiem sent
/// this for you"), dots to what it was for, how it was paid and what is
/// still to pay, then View receipt and, where its PDF can be read, Download
/// PDF.
class ReceiptCardView extends StatelessWidget {
  const ReceiptCardView({super.key, required this.receipt, required this.who, this.voided, this.onView, this.onPdf, this.time, this.words = ''});

  final ReceiptCard receipt;
  final String who;

  /// The message's time, at the slip's top.
  final Widget? time;

  /// Words sent with it.
  final String words;

  /// Voided since the card was sent (its newest card says so); the card's
  /// own `voided` otherwise.
  final bool? voided;
  final VoidCallback? onView;
  final VoidCallback? onPdf;

  @override
  Widget build(BuildContext context) {
    final r = receipt;
    final off = voided ?? r.voided;
    final what = receiptFor(r);
    final answers = [
      if (onView != null) slipAnswer('View receipt', onView, said: 'View receipt ${r.number}', quiet: true),
      if (onPdf != null && !off) slipAnswer('Download PDF', onPdf, said: 'Download PDF of ${r.number}'),
    ];
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'Receipt ${r.number}',
      child: TkSlip(
        torn: true,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            TkSlipTop(label: 'Receipt · ${r.number}', time: time, figure: naira(r.amountKobo), struck: off, stamp: off ? 'Voided' : 'Paid', tone: off ? TkStampTone.quiet : TkStampTone.good),
            SlipWords([off ? 'Voided: ${(r.voidReason ?? '').isEmpty ? 'the payment was undone' : r.voidReason}' : who, if (words.isNotEmpty) words]),
            const TkSlipRule(),
            if (what.isNotEmpty) TkSlipLine('For', what),
            TkSlipLine('Paid by', receiptMethodWords(r.method, r.methodDetail)),
            TkSlipLine('Still to pay', naira(r.leftKobo)),
            if (answers.isNotEmpty) ...[const TkSlipRule(), Transform.translate(offset: const Offset(0, -3), child: TkSlipAnswers(answers, start: true))],
          ],
        ),
      ),
    );
  }
}

/// A credit note's slip: the amount, "Credit with" the business, its words
/// (what happened to the money), and View credit note.
class CreditCardView extends StatelessWidget {
  const CreditCardView({super.key, required this.credit, required this.words, required this.business, this.onView, this.time});

  final CreditNoteCard credit;
  final String words;

  /// Whose credit it is with ("Credit with Kola Supplies"); the seller's
  /// own copy says "Kept as their credit".
  final String business;
  final VoidCallback? onView;
  final Widget? time;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = credit;
    final shown = creditWords(words).isEmpty ? creditReasonWords(c.reason, c.amountKobo, business) : creditWords(words);
    return Semantics(
      container: true,
      explicitChildNodes: true,
      label: 'Credit note ${c.number}',
      child: TkSlip(
        under: onView == null ? null : TkSlipFoot(answers: [slipAnswer('View credit note', onView, said: 'View credit note ${c.number}', quiet: true)]),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          mainAxisSize: MainAxisSize.min,
          children: [
            TkSlipTop(label: 'Credit note · ${c.number}', time: time, figure: naira(c.amountKobo), stamp: 'Credit'),
            SlipWords([business.isEmpty ? 'Kept as their credit' : 'Credit with $business']),
            const SizedBox(height: 8),
            Text(shown, style: tkText(size: 14, lineHeight: 1.42, color: t.text)),
          ],
        ),
      ),
    );
  }
}

// --- the pages ---

/// A receipt's page (the drawing's phone 6): the business, the amount and
/// Paid in full (or what is still to pay, or Voided), whom from, when, how,
/// the invoice and the order, the check link; Download PDF and Share at
/// the foot. Built from the card's own copy: [pdfPath] is where its PDF is
/// read (a linked supplier's through the link; none where it cannot be
/// read: Share sends the link).
class ReceiptPage extends StatelessWidget {
  const ReceiptPage({super.key, required this.auth, required this.receipt, required this.business, required this.from, this.pdfPath});

  final Auth auth;
  final ReceiptCard receipt;

  /// The business whose receipt it is, and who paid.
  final String business, from;
  final String? pdfPath;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = receipt;
    final (state, ink, icon) = r.voided
        ? ('Voided: ${(r.voidReason ?? '').isEmpty ? 'the payment was undone' : r.voidReason}', t.danger, 'b-x')
        : r.leftKobo > 0
        ? ('${naira(r.leftKobo)} still to pay', look.orangeInk, 'b-clock')
        : ('Paid in full', look.accent, 'b-check');
    final link = r.link ?? '';
    return TkPageScreen(
      title: 'Receipt',
      backLabel: 'Back to the chat',
      foot: _docFoot(context, auth, pdfPath: pdfPath, name: 'Receipt ${r.number}', number: r.number, link: link, business: business),
      children: [
        TkReceiptTop(
          mark: TkMark(icon, ink: ink, ground: r.voided || r.leftKobo > 0 ? look.soft : look.chipOn),
          words: [if (business.isNotEmpty) business, 'Receipt ${r.number}'].join(' · '),
          amount: naira(r.amountKobo),
          struck: r.voided,
          children: [Text(state, textAlign: TextAlign.center, style: tkText(size: 15.5, weight: 650, lineHeight: 1.4, color: ink))],
        ),
        TkReceiptLines([
          if (from.isNotEmpty) ('Received from', from),
          ('Date', receiptWhen(r.paidAt)),
          ('Paid by', receiptMethodWords(r.method, r.methodDetail)),
          if ((r.invoiceNumber ?? '').isNotEmpty) ('For invoice', r.invoiceNumber!),
          if ((r.orderReference ?? '').isNotEmpty) ('For order', r.orderReference!),
          if (r.totalKobo > 0) ('Total of the bill', naira(r.totalKobo)),
          ('Paid', naira(r.amountKobo)),
          ('Still to pay', naira(r.leftKobo)),
        ]),
        if (link.isNotEmpty) _checkRow(context, 'Check this receipt', link),
      ],
    );
  }
}

/// A receipt's or a credit note's foot: Download in words where its PDF can
/// be read, and Share.
Widget _docFoot(BuildContext context, Auth auth, {required String? pdfPath, required String name, required String number, required String link, required String business}) {
  final share = TkCta(
    label: 'Share',
    icon: 'b-share',
    waits: false,
    onTap: pdfPath == null && link.isEmpty ? null : () => shareDoc(context, auth, pdfPath: pdfPath, name: name, link: link),
  );
  return pdfPath == null ? share : TkWordsFoot(label: 'Download', icon: 'b-download', onTap: () => openDocPdf(context, auth, pdfPath, number, from: business), cta: share);
}

/// The page that says the paper is real, opened in the browser.
Widget _checkRow(BuildContext context, String title, String link) => TkListRow(
  title: title,
  sub: linkShown(link),
  subLines: 2,
  icon: 'b-shield',
  titleLines: 2,
  trailing: TkIcon('chevron', size: 20, color: TkTheme.tokens(context).muted),
  onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(link)), 'The check page didn’t open. Try again.'),
);

/// A credit note's page: as a receipt's, for money kept as credit.
class CreditNotePage extends StatelessWidget {
  const CreditNotePage({super.key, required this.auth, required this.credit, required this.business, required this.words, this.pdfPath});

  final Auth auth;
  final CreditNoteCard credit;
  final String business, words;
  final String? pdfPath;

  @override
  Widget build(BuildContext context) => TkOpen(child: Builder(builder: _page));

  Widget _page(BuildContext context) {
    final look = TkLook.of(context);
    final c = credit;
    final link = c.link ?? '';
    final shown = creditWords(words).isEmpty ? creditReasonWords(c.reason, c.amountKobo, business) : creditWords(words);
    return TkPageScreen(
      title: 'Credit note',
      backLabel: 'Back to the chat',
      foot: _docFoot(context, auth, pdfPath: pdfPath, name: 'Credit note ${c.number}', number: c.number, link: link, business: business),
      children: [
        TkReceiptTop(
          mark: TkMark('b-card', duo: true, ink: look.accent, ground: look.chipOn),
          words: [if (business.isNotEmpty) business, 'Credit note ${c.number}'].join(' · '),
          amount: naira(c.amountKobo),
          children: [
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: Text(shown, textAlign: TextAlign.center, style: tkText(size: 15, lineHeight: 1.45, color: TkTheme.tokens(context).muted)),
            ),
          ],
        ),
        TkReceiptLines([
          ('Date', receiptWhen(c.issuedAt)),
          ('For invoice', c.invoiceNumber),
          ('The money came by', receiptMethodWords(c.method)),
        ]),
        if (link.isNotEmpty) _checkRow(context, 'Check this credit note', link),
      ],
    );
  }
}

/// Opens a receipt's page.
Future<void> openReceiptPage(BuildContext context, Auth auth, ReceiptCard r, {required String business, required String from, String? pdfPath}) =>
    tkPush<void>(context, ReceiptPage(auth: auth, receipt: r, business: business, from: from, pdfPath: pdfPath));

/// Opens a credit note's page.
Future<void> openCreditPage(BuildContext context, Auth auth, CreditNoteCard c, {required String business, required String words, String? pdfPath}) =>
    tkPush<void>(context, CreditNotePage(auth: auth, credit: c, business: business, words: words, pdfPath: pdfPath));

/// The business's own Taskiem chat's line, "Received ₦1,400 from Vedhub ·
/// RCT-2026-0042" (chat_history `customer_receipt`): the receipt's number,
/// or a credit note's, and who paid.
({String number, String from, bool credit})? receiptLineOf(String text) {
  final m = RegExp(r'\b(RCT|CRN)-\d{4}-\d+\b').firstMatch(text);
  if (m == null) return null;
  final from = RegExp(r'from (.+?)(?: kept as their credit)? · ').firstMatch(text)?.group(1) ?? '';
  return (number: m.group(0)!, from: from, credit: m.group(1) == 'CRN');
}

/// Opens the receipt (or credit note) a Taskiem chat line names: read by
/// its number, then its page.
Future<void> openReceiptByNumber(BuildContext context, Auth auth, String text) async {
  final l = receiptLineOf(text);
  if (l == null) return;
  final business = auth.me?.tenantName ?? '';
  try {
    if (l.credit) {
      final c = await auth.api.getCreditNote(id: l.number);
      if (!context.mounted) return;
      await openCreditPage(context, auth, c, business: business, words: '', pdfPath: '/v1/credit-notes/${Uri.encodeComponent(c.id)}/pdf');
    } else {
      final r = await auth.api.getReceipt(id: l.number);
      if (!context.mounted) return;
      await openReceiptPage(context, auth, r, business: business, from: l.from, pdfPath: '/v1/receipts/${Uri.encodeComponent(r.id)}/pdf');
    }
  } on Object catch (e) {
    if (context.mounted) showTkToast(context, errorWords(e), error: true);
  }
}
