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
import '../kit/kit.dart';
import '../kit/look.dart';
import '../kit/mobile.dart';
import '../kit/modal.dart' show openOrSay, showTkToast;
import '../kit/page.dart';
import '../kit/sheet.dart' show TkLines;
import '../kit/tap_area.dart';
import '../theme/look.dart';
import '../theme/theme.dart';
import 'attachments.dart' show handOffFile;
import 'cards.dart' show CardPill, CardViewRow;
import 'file_card.dart' show PdfViewerScreen;
import 'words.dart' show CardTone, naira;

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

/// The kicker over a card: small, its state as a pill at the end.
class _Kicker extends StatelessWidget {
  const _Kicker({required this.words, required this.pill, required this.tone});
  final String words, pill;
  final CardTone tone;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    return Row(
      children: [
        Expanded(
          // As drawn: in sentence case, small and grey.
          child: Text(words, maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 13, color: t.muted)),
        ),
        const SizedBox(width: 8),
        CardPill(pill, tone),
      ],
    );
  }
}

/// Download PDF at a card's foot, in the accent.
class _PdfRow extends StatelessWidget {
  const _PdfRow({required this.number, required this.onTap});
  final String number;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final look = TkLook.of(context);
    return TapArea(
      child: Semantics(
        button: true,
        label: 'Download PDF of $number',
        onTap: onTap,
        excludeSemantics: true,
        child: GestureDetector(
          behavior: HitTestBehavior.opaque,
          onTap: onTap,
          child: Container(
            margin: const EdgeInsets.only(top: 6),
            padding: const EdgeInsets.only(top: 10, bottom: 2),
            decoration: BoxDecoration(border: Border(top: BorderSide(color: look.line))),
            child: Row(
              children: [
                TkIcon('b-download', size: 16, stroke: 2, color: look.accent),
                const SizedBox(width: 8),
                Expanded(child: Text('Download PDF', maxLines: 1, overflow: TextOverflow.ellipsis, style: tkText(size: 14, weight: 600, color: look.accent))),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A receipt's card in a chat: "Receipt · RCT-2026-0042" with Paid (or
/// Voided), the amount, [who] ("You paid Kola Supplies", "Vedhub paid you ·
/// Taskiem sent this for you"), For, Paid by and Still to pay, then View
/// receipt and, where its PDF can be read, Download PDF.
class ReceiptCardView extends StatelessWidget {
  const ReceiptCardView({super.key, required this.receipt, required this.who, this.voided, this.onView, this.onPdf});

  final ReceiptCard receipt;
  final String who;

  /// Voided since the card was sent (its newest card says so); the card's
  /// own `voided` otherwise.
  final bool? voided;
  final VoidCallback? onView;
  final VoidCallback? onPdf;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final r = receipt;
    final off = voided ?? r.voided;
    final what = receiptFor(r);
    final rows = <(String, String)>[
      if (what.isNotEmpty) ('For', what),
      ('Paid by', receiptMethodWords(r.method, r.methodDetail)),
      ('Still to pay', naira(r.leftKobo)),
    ];
    final amount = Text(
      naira(r.amountKobo),
      style: tkDisplay(size: 22, lineHeight: 1.15, letterSpacing: -0.6, color: off ? t.muted : t.text).copyWith(
        decoration: off ? TextDecoration.lineThrough : null,
        decorationColor: t.muted,
        fontFeatures: tkTabular,
      ),
    );
    return Semantics(
      container: true,
      label: 'Receipt ${r.number}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          _Kicker(words: 'Receipt · ${r.number}', pill: off ? 'Voided' : 'Paid', tone: off ? CardTone.plain : CardTone.lime),
          const SizedBox(height: 6),
          amount,
          const SizedBox(height: 2),
          Text(off ? 'Voided: ${(r.voidReason ?? '').isEmpty ? 'the payment was undone' : r.voidReason}' : who, style: tkText(size: 13, lineHeight: 1.4, color: t.muted)),
          const SizedBox(height: 8),
          TkLines(rows),
          if (onView != null) CardViewRow(label: 'View receipt', semantics: 'View receipt ${r.number}', onTap: onView),
          if (onPdf != null && !off) _PdfRow(number: r.number, onTap: onPdf!),
        ],
      ),
    );
  }
}

/// A credit note's card: its words (what happened to the money), "Credit
/// with" the business and the amount, and View credit note.
class CreditCardView extends StatelessWidget {
  const CreditCardView({super.key, required this.credit, required this.words, required this.business, this.onView});

  final CreditNoteCard credit;
  final String words;

  /// Whose credit it is with ("Credit with Kola Supplies"); the seller's
  /// own copy says "Kept as their credit".
  final String business;
  final VoidCallback? onView;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = credit;
    final shown = creditWords(words).isEmpty ? creditReasonWords(c.reason, c.amountKobo, business) : creditWords(words);
    return Semantics(
      container: true,
      label: 'Credit note ${c.number}',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          _Kicker(words: 'Credit note · ${c.number}', pill: 'Credit', tone: CardTone.plain),
          const SizedBox(height: 6),
          Text(shown, style: tkText(size: 14, lineHeight: 1.4, color: t.text)),
          const SizedBox(height: 8),
          // The label takes what the figure leaves; the figure whole.
          MergeSemantics(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: Text(business.isEmpty ? 'Kept as their credit' : 'Credit with $business', style: tkText(size: 13.5, color: t.muted))),
                const SizedBox(width: 12),
                Text(naira(c.amountKobo), style: tkText(size: 13.5, weight: 600, color: t.text).copyWith(fontFeatures: tkTabular)),
              ],
            ),
          ),
          if (onView != null) CardViewRow(label: 'View credit note', semantics: 'View credit note ${c.number}', onTap: onView),
        ],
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
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final look = TkLook.of(context);
    final r = receipt;
    final (state, ink, icon) = r.voided
        ? ('Voided: ${(r.voidReason ?? '').isEmpty ? 'the payment was undone' : r.voidReason}', t.danger, 'b-x-ring')
        : r.leftKobo > 0
        ? ('${naira(r.leftKobo)} still to pay', look.orangeInk, 'b-clock')
        : ('Paid in full', look.accent, 'b-check');
    final link = r.link ?? '';
    return TkPageScreen(
      title: 'Receipt',
      backLabel: 'Back to the chat',
      foot: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
        child: TkButtonRow([
          if (pdfPath != null) TkSmallButton(label: 'Download', icon: 'b-download', onPressed: () => openDocPdf(context, auth, pdfPath!, r.number, from: business)),
          TkSmallButton(
            label: 'Share',
            icon: 'b-share',
            primary: true,
            onPressed: pdfPath == null && link.isEmpty ? null : () => shareDoc(context, auth, pdfPath: pdfPath, name: 'Receipt ${r.number}', link: link),
          ),
        ]),
      ),
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (business.isNotEmpty) Text(business, style: tkText(size: 13.5, color: t.muted)),
              const SizedBox(height: 4),
              Text('Receipt ${r.number}', style: tkText(size: 17, weight: 600, color: t.text)),
              const SizedBox(height: 10),
              Text(
                naira(r.amountKobo),
                semanticsLabel: naira(r.amountKobo),
                style: tkFigure(context, color: r.voided ? t.muted : null).copyWith(decoration: r.voided ? TextDecoration.lineThrough : null, decorationColor: t.muted),
              ),
              const SizedBox(height: 6),
              Row(
                children: [
                  ExcludeSemantics(child: TkIcon(icon, size: 16, stroke: 2.2, color: ink)),
                  const SizedBox(width: 6),
                  Expanded(child: Text(state, style: tkText(size: 14, weight: 600, color: ink))),
                ],
              ),
            ],
          ),
        ),
        TkSection(
          inset: 56,
          children: [
            if (from.isNotEmpty) TkListRow(title: from, sub: 'Received from', icon: 'b-person', chevron: false, titleLines: 2),
            TkListRow(title: receiptWhen(r.paidAt), sub: 'Date', icon: 'b-calendar', chevron: false, titleLines: 2),
            TkListRow(title: receiptMethodWords(r.method, r.methodDetail), sub: 'Paid by', icon: r.method == 'wallet' ? 'b-money-out' : 'b-bank', chevron: false, titleLines: 2),
            if ((r.invoiceNumber ?? '').isNotEmpty) TkListRow(title: r.invoiceNumber!, sub: 'For invoice', icon: 'b-file', chevron: false, titleLines: 2),
            if ((r.orderReference ?? '').isNotEmpty) TkListRow(title: r.orderReference!, sub: 'For order', icon: 'b-bag', chevron: false, titleLines: 2),
          ],
        ),
        TkSection(
          inset: 56,
          children: [
            TkListRow(title: 'Paid', icon: 'b-money-in', amountKobo: r.amountKobo, chevron: false, titleLines: 2),
            TkListRow(title: 'Still to pay', icon: 'b-clock', amountKobo: r.leftKobo, chevron: false, titleLines: 2),
            if (r.totalKobo > 0) TkListRow(title: 'Total of the bill', icon: 'b-receipt', amountKobo: r.totalKobo, chevron: false, titleLines: 2),
          ],
        ),
        if (link.isNotEmpty)
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: 'Check this receipt',
                sub: linkShown(link),
                subLines: 2,
                icon: 'b-shield',
                chevron: false,
                titleLines: 2,
                onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(link)), 'The check page didn’t open. Try again.'),
              ),
            ],
          ),
        const SizedBox(height: 16),
      ],
    );
  }
}

/// A credit note's page: as a receipt's, for money kept as credit.
class CreditNotePage extends StatelessWidget {
  const CreditNotePage({super.key, required this.auth, required this.credit, required this.business, required this.words, this.pdfPath});

  final Auth auth;
  final CreditNoteCard credit;
  final String business, words;
  final String? pdfPath;

  @override
  Widget build(BuildContext context) {
    final t = TkTheme.tokens(context);
    final c = credit;
    final link = c.link ?? '';
    final shown = creditWords(words).isEmpty ? creditReasonWords(c.reason, c.amountKobo, business) : creditWords(words);
    return TkPageScreen(
      title: 'Credit note',
      backLabel: 'Back to the chat',
      foot: Padding(
        padding: const EdgeInsets.fromLTRB(16, 8, 16, 12),
        child: TkButtonRow([
          if (pdfPath != null) TkSmallButton(label: 'Download', icon: 'b-download', onPressed: () => openDocPdf(context, auth, pdfPath!, c.number, from: business)),
          TkSmallButton(
            label: 'Share',
            icon: 'b-share',
            primary: true,
            onPressed: pdfPath == null && link.isEmpty ? null : () => shareDoc(context, auth, pdfPath: pdfPath, name: 'Credit note ${c.number}', link: link),
          ),
        ]),
      ),
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (business.isNotEmpty) Text(business, style: tkText(size: 13.5, color: t.muted)),
              const SizedBox(height: 4),
              Text('Credit note ${c.number}', style: tkText(size: 17, weight: 600, color: t.text)),
              const SizedBox(height: 10),
              Text(naira(c.amountKobo), style: tkFigure(context)),
              const SizedBox(height: 6),
              Text(shown, style: tkText(size: 14, lineHeight: 1.4, color: t.muted)),
            ],
          ),
        ),
        TkSection(
          inset: 56,
          children: [
            TkListRow(title: receiptWhen(c.issuedAt), sub: 'Date', icon: 'b-calendar', chevron: false, titleLines: 2),
            TkListRow(title: c.invoiceNumber, sub: 'For invoice', icon: 'b-file', chevron: false, titleLines: 2),
            TkListRow(title: receiptMethodWords(c.method), sub: 'The money came by', icon: c.method == 'wallet' ? 'b-money-out' : 'b-bank', chevron: false, titleLines: 2),
          ],
        ),
        if (link.isNotEmpty)
          TkSection(
            inset: 56,
            children: [
              TkListRow(
                title: 'Check this credit note',
                sub: linkShown(link),
                subLines: 2,
                icon: 'b-shield',
                chevron: false,
                titleLines: 2,
                onTap: () => openOrSay(context, () => openInBrowser(Uri.parse(link)), 'The check page didn’t open. Try again.'),
              ),
            ],
          ),
        const SizedBox(height: 16),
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
