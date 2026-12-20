// Sales between two parties: the stand-in server's answers (the drawing's
// samples: Vedhub buying from the business, Kola Supplies selling to it).

Map<String, Object?> saleRow(String id, String kind, List<String> refs, String what, String at, int amount, String state, {int paid = 0, int receipts = 0}) => {
  'id': id,
  'kind': kind,
  'references': refs,
  'what': what,
  'at': at,
  'amount_kobo': amount,
  'paid_kobo': paid,
  'left_kobo': state == 'cancelled' ? 0 : amount - paid,
  'state': state,
  'receipts': receipts,
};

const salesTotals = {
  'sales': 14,
  'sold_kobo': 48650000,
  'paid_kobo': 43125000,
  'receipts': 21,
  'owed_kobo': 5525000,
  'owed_sales': 2,
  'credit_kobo': 140000,
  'credit_notes': 1,
};

final salesRows = [
  saleRow('s1', 'order', ['P-H2K9W1', 'INV-0011'], '20 × Phone case, black', '2026-12-12T10:00:00Z', 2400000, 'to_pay'),
  saleRow('s2', 'order', ['P-F8N6E3', 'INV-0008'], '1 × Phone case, black · delivery', '2026-12-10T20:02:00Z', 140000, 'paid', paid: 140000, receipts: 1),
  saleRow('s3', 'invoice', ['INV-0007'], 'Screen protectors, 50', '2026-12-03T09:15:00Z', 6250000, 'part_paid', paid: 3125000, receipts: 2),
  saleRow('s4', 'order', ['P-Q7M2C8', 'INV-0005'], 'Chargers 30W × 40', '2026-11-21T09:00:00Z', 18400000, 'paid', paid: 18400000, receipts: 1),
  saleRow('s5', 'order', ['P-B3T5L0', 'INV-0004'], 'Earbuds × 12', '2026-11-14T09:00:00Z', 9600000, 'paid', paid: 9600000, receipts: 1),
  saleRow('s6', 'order', ['P-Z1R4D6'], 'Cables 1m × 100', '2026-11-02T09:00:00Z', 4500000, 'cancelled'),
  saleRow('s7', 'order', ['P-K8P2V3', 'INV-0002'], 'Phone cases, mixed × 60', '2026-10-18T09:00:00Z', 11860000, 'paid', paid: 11860000, receipts: 1),
];

Map<String, Object?> salesList({String side = 'seller', String title = 'Sales to Vedhub', String party = 'Vedhub', List<Map<String, Object?>>? rows, bool more = false, String? next, Map<String, Object?>? chat}) => {
  'side': side,
  'title': title,
  'title_party': party,
  'since': '2026-03-04T10:00:00Z',
  'totals': salesTotals,
  'sales': rows ?? salesRows,
  'more': more,
  'next': ?next,
  'chat': chat ?? {'kind': 'customer', 'id': 'c1'},
};

Map<String, Object?> _base(Map<String, Object?> row, {required String side, required String title, String party = 'Vedhub', bool ordered = true, bool invoiced = true, String paid = 'none'}) => {
  ...row,
  'side': side,
  'title': title,
  'title_party': party,
  'ordered': ordered,
  'invoiced': invoiced,
  'paid': paid,
  'pdf_path': '/v1/customer-chats/c1/sales/${row['id']}/pdf',
  'chat': {'kind': 'customer', 'id': 'c1'},
  'actions': <String, Object?>{},
};

/// P-F8N6E3: paid in full, with a credit note (the drawing's third phone).
Map<String, Object?> salePaidWithCredit() => {
  ..._base(salesRows[1], side: 'seller', title: 'Order P-F8N6E3', paid: 'full'),
  'steps': [
    {
      'kind': 'order',
      'at': '2026-12-10T20:02:00Z',
      'title': 'Vedhub ordered',
      'message_id': 'm-order',
      'lines': [
        {'text': '1 × Phone case, black', 'amount_kobo': 120000},
        {'text': 'Delivery', 'amount_kobo': 20000},
      ],
      'rows': [
        {'label': 'Total', 'amount_kobo': 140000},
      ],
      'progress': [
        {'status': 'received', 'at': '2026-12-10T20:02:00Z'},
        {'status': 'accepted', 'at': '2026-12-10T20:10:00Z'},
        {'status': 'dispatched', 'at': '2026-12-10T20:20:00Z'},
        {'status': 'delivered', 'at': '2026-12-10T20:28:00Z'},
      ],
      'doc': {'type': 'order', 'id': 'o2', 'number': 'P-F8N6E3', 'label': 'Order', 'pdf_path': '/v1/customer-chats/c1/sales/s2/order/pdf'},
    },
    {
      'kind': 'invoice',
      'at': '2026-12-10T20:28:00Z',
      'title': 'You invoiced Vedhub',
      'words': 'Sent · due 17 Dec 2026',
      'rows': [
        {'label': 'Total', 'amount_kobo': 140000},
      ],
      'doc': {'type': 'invoice', 'id': 'i8', 'number': 'INV-0008', 'label': 'Invoice', 'pdf_path': '/v1/customer-chats/c1/sales/s2/invoices/i8/pdf'},
    },
    {
      'kind': 'payment',
      'at': '2026-12-10T20:41:00Z',
      'title': 'Vedhub paid ₦1,400',
      'words': 'Bank transfer, Wema Bank',
      'message_id': 'm-receipt',
      'amount_kobo': 140000,
      'left_kobo': 0,
      'method': 'transfer',
      'rows': [
        {'label': 'Still to pay after', 'amount_kobo': 0},
      ],
      'doc': {'type': 'receipt', 'id': 'r42', 'number': 'RCT-2026-0042', 'label': 'Receipt', 'pdf_path': '/v1/receipts/r42/pdf'},
    },
    {
      'kind': 'credit',
      'at': '2026-12-10T20:43:00Z',
      'title': 'You credited Vedhub ₦1,400',
      'words': 'A second transfer of ₦1,400 arrived after it was paid; kept as credit.',
      'amount_kobo': 140000,
      'rows': [
        {'label': 'Credit', 'amount_kobo': 140000},
      ],
      'doc': {'type': 'credit', 'id': 'cr3', 'number': 'CRN-2026-0003', 'label': 'Credit note', 'pdf_path': '/v1/credit-notes/cr3/pdf'},
    },
  ],
};

/// INV-0007, part paid, the buyer's (a linked business) or the person's.
Map<String, Object?> salePartPaid({String side = 'buyer', String party = 'Kola Supplies'}) => {
  ..._base(salesRows[2], side: side, title: 'Invoice INV-0007', party: party, ordered: false, paid: 'part'),
  'chat': {'kind': side == 'buyer' ? 'link' : 'person', 'id': 'k1'},
  'pdf_path': '/v1/link-chats/k1/sales/s3/pdf',
  'actions': {
    'pay': side == 'buyer' ? {'amount_kobo': 3125000, 'bill_id': 'b7'} : {'amount_kobo': 3125000, 'invoice_id': 'i7'},
  },
  'steps': [
    {
      'kind': 'invoice',
      'at': '2026-12-03T09:15:00Z',
      'title': side == 'buyer' ? '$party billed you' : '$party invoiced you',
      'words': side == 'buyer' ? 'Sent to you · due 17 Dec 2026' : 'Sent · due 17 Dec 2026',
      'message_id': 'm-inv',
      'lines': [
        {'text': 'Screen protectors × 50', 'amount_kobo': 6250000},
      ],
      'rows': [
        {'label': 'Total', 'amount_kobo': 6250000},
        {'label': 'Paid', 'amount_kobo': 3125000},
        {'label': 'Due', 'amount_kobo': 3125000},
      ],
      'doc': {'type': side == 'buyer' ? 'bill' : 'invoice', 'id': side == 'buyer' ? 'b7' : 'i7', 'number': 'INV-0007', 'label': side == 'buyer' ? 'Their invoice' : 'Invoice', 'pdf_path': '/v1/link-chats/k1/sales/s3/invoices/i7/pdf'},
    },
    {
      'kind': 'payment',
      'at': '2026-12-05T13:02:00Z',
      'title': 'You paid ₦20,000',
      'words': 'Taskiem wallet',
      'amount_kobo': 2000000,
      'left_kobo': 4250000,
      'rows': [
        {'label': 'Still to pay after', 'amount_kobo': 4250000},
      ],
      'doc': {'type': 'receipt', 'id': 'r31', 'number': 'RCT-2026-0031', 'label': side == 'buyer' ? 'Their receipt' : 'Receipt', 'pdf_path': '/v1/link-chats/k1/receipts/r31/pdf'},
    },
    {
      'kind': 'payment',
      'at': '2026-12-09T08:40:00Z',
      'title': 'You paid ₦11,250',
      'words': 'Bank transfer, Wema Bank',
      'amount_kobo': 1125000,
      'left_kobo': 3125000,
      'rows': [
        {'label': 'Still to pay after', 'amount_kobo': 3125000},
      ],
      'doc': {'type': 'receipt', 'id': 'r36', 'number': 'RCT-2026-0036', 'label': side == 'buyer' ? 'Their receipt' : 'Receipt', 'pdf_path': '/v1/link-chats/k1/receipts/r36/pdf'},
    },
  ],
};

/// P-H2K9W1: invoiced and owed, the seller's (Remind them).
Map<String, Object?> saleToRemind() => {
  ..._base(salesRows[0], side: 'seller', title: 'Order P-H2K9W1'),
  'actions': {
    'remind': {'invoice_id': 'i11', 'path': '/v1/invoices/i11/send'},
  },
  'steps': [
    {
      'kind': 'order',
      'at': '2026-12-12T10:00:00Z',
      'title': 'Vedhub ordered',
      'message_id': 'm-h2',
      'lines': [
        {'text': '20 × Phone case, black', 'amount_kobo': 2400000},
      ],
      'progress': [
        {'status': 'received', 'at': '2026-12-12T10:00:00Z'},
        {'status': 'accepted', 'at': '2026-12-12T10:05:00Z'},
      ],
      'doc': {'type': 'order', 'id': 'o1', 'number': 'P-H2K9W1', 'label': 'Order', 'pdf_path': '/v1/customer-chats/c1/sales/s1/order/pdf'},
    },
    {
      'kind': 'invoice',
      'at': '2026-12-12T10:06:00Z',
      'title': 'You invoiced Vedhub',
      'words': 'Sent · due 19 Dec 2026',
      'rows': [
        {'label': 'Total', 'amount_kobo': 2400000},
      ],
      'doc': {'type': 'invoice', 'id': 'i11', 'number': 'INV-0011', 'label': 'Invoice', 'pdf_path': '/v1/customer-chats/c1/sales/s1/invoices/i11/pdf'},
    },
  ],
};

/// An order with no invoice yet, the seller's (Invoice this order).
Map<String, Object?> saleToInvoice() => {
  ..._base(saleRow('s8', 'order', ['P-M4X7T2'], '6 × Power bank 10,000mAh', '2026-12-13T08:30:00Z', 4800000, 'to_pay'), side: 'seller', title: 'Order P-M4X7T2', invoiced: false),
  'actions': {
    'invoice_order': {'order_reference': 'P-M4X7T2', 'path': '/v1/storefront/orders/P-M4X7T2/invoice'},
  },
  'steps': [
    {
      'kind': 'order',
      'at': '2026-12-13T08:30:00Z',
      'title': 'Vedhub ordered',
      'lines': [
        {'text': '6 × Power bank 10,000mAh', 'amount_kobo': 4800000},
      ],
      'progress': [
        {'status': 'received', 'at': '2026-12-13T08:30:00Z'},
        {'status': 'accepted', 'at': '2026-12-13T08:41:00Z'},
      ],
      'doc': {'type': 'order', 'id': 'o8', 'number': 'P-M4X7T2', 'label': 'Order', 'pdf_path': '/v1/customer-chats/c1/sales/s8/order/pdf'},
    },
  ],
};

/// An order whose invoice was made and not sent yet, the seller's (Send
/// invoice): the order's own figures, not invoiced.
Map<String, Object?> saleNotSent() => {
  ...saleToInvoice(),
  'actions': {
    'send': {'invoice_id': 'i12', 'path': '/v1/invoices/i12/send'},
  },
  'steps': [
    ...(saleToInvoice()['steps'] as List),
    {
      'kind': 'invoice',
      'at': '2026-12-13T09:00:00Z',
      'title': 'Invoice for Vedhub',
      'state': 'not_sent',
      'rows': [
        {'label': 'Total', 'amount_kobo': 4800000},
      ],
      'doc': {'type': 'invoice', 'id': 'i12', 'number': 'INV-0012', 'label': 'Invoice', 'pdf_path': '/v1/customer-chats/c1/sales/s9/invoices/i12/pdf'},
    },
  ],
};

/// P-Z1R4D6: cancelled after it was accepted.
Map<String, Object?> saleCancelled() => {
  ..._base(salesRows[5], side: 'seller', title: 'Order P-Z1R4D6', invoiced: false),
  'steps': [
    {
      'kind': 'order',
      'at': '2026-11-02T09:00:00Z',
      'title': 'Vedhub ordered',
      'message_id': 'm-z1',
      'lines': [
        {'text': 'Cables 1m × 100', 'amount_kobo': 4500000},
      ],
      'progress': [
        {'status': 'received', 'at': '2026-11-02T09:00:00Z'},
        {'status': 'accepted', 'at': '2026-11-02T09:20:00Z'},
        {'status': 'cancelled', 'at': '2026-11-03T11:00:00Z'},
      ],
      'doc': {'type': 'order', 'id': 'o6', 'number': 'P-Z1R4D6', 'label': 'Order', 'pdf_path': '/v1/customer-chats/c1/sales/s6/order/pdf'},
    },
    {'kind': 'cancel', 'at': '2026-11-03T11:00:00Z', 'title': 'Cancelled', 'words': 'The order was cancelled'},
  ],
};
