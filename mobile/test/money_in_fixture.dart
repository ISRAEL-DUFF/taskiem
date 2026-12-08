// What the stand-in server answers for money in that is not for an invoice
// (docs/spec/money-in-not-for-an-invoice.md, "As built: phase 1"): To
// match's payments that could be owed and those not explained yet, money
// to send back, the reasons and the business's own words, a transaction
// explained (and one explanation undone), and Money in by kind.

/// A suggestion for E1, as To match's first card.
Map<String, dynamic> moneyInSuggestion() => {
  'id': 'S1',
  'entry_id': 'E1',
  'target_kind': 'invoice',
  'invoice_id': 'I-INV-0001',
  'number': 'INV-0001',
  'due_kobo': 3000000,
  'customer': 'B••• A••',
  'score': 92,
  'reasons': ['Same amount as due'],
  'amount_kobo': 3000000,
  'left_kobo': 3000000,
  'channel': 'paystack/main',
  'reference': 'TRF-55',
  'received_at': '2026-11-12T08:00:00Z',
  'kind': 'payment',
};

/// GET /v1/money/unmatched: one that could be owed, one not explained
/// yet, and money to send back.
Map<String, dynamic> moneyInUnmatched({bool sendBack = true}) => {
  'payments': [
    {
      'entry_id': 'E2',
      'amount_kobo': 2500000,
      'left_kobo': 2500000,
      'channel': 'paystack/main',
      'reference': 'TRF-88',
      'received_at': '2026-11-11T14:00:00Z',
      'kind': 'payment',
      'could_be_owed': true,
      'owed_why': 'It could be for INV-0104 (the same amount is due).',
    },
    {
      'entry_id': 'E3',
      'amount_kobo': 4000000,
      'left_kobo': 4000000,
      'channel': 'iswallet/taskiem',
      'reference': 'From ADA O',
      'received_at': '2026-11-10T09:30:00Z',
      'kind': 'account_credit',
      'could_be_owed': false,
    },
  ],
  'orders': <Object>[],
  'to_send_back': [
    if (sendBack)
      {
        'id': 'X9',
        'entry_id': 'E7',
        'reason': 'not_ours',
        'amount_kobo': 1500000,
        'what_it_was': 'Not ours: to send back',
        'account': 'Money to send back',
        'how': 'person',
        'by': 'U1',
        'at': '2026-11-09T10:00:00Z',
        'channel': 'paystack/main',
        'reference': 'TRF-91',
        'received_at': '2026-11-09T08:00:00Z',
        'offered_payout': 'P5',
      },
  ],
};

/// GET /v1/money/reasons, as the server answers it.
final moneyInReasons = {
  'reasons': [
    {'reason': 'owner_money', 'label': "Owner's money", 'meaning': 'The owner or a partner put their own money in', 'account': "Owner's money put in"},
    {'reason': 'loan', 'label': 'A loan', 'meaning': 'Money borrowed, to be paid back', 'account': 'Loans received'},
    {'reason': 'own_transfer', 'label': 'From our own account', 'meaning': 'Moved from another of our accounts', 'account': 'Transfers between own accounts'},
    {'reason': 'sale', 'label': 'A sale with no invoice', 'meaning': 'A customer paid for something we did not invoice', 'account': 'Sales'},
    {'reason': 'not_ours', 'label': 'Not ours: to send back', 'meaning': 'Sent to us by mistake', 'account': 'Money to send back'},
    {'reason': 'other', 'label': 'Other', 'meaning': 'Anything else, in your own words; counted as other income', 'account': 'Other income'},
  ],
  'words': [
    {'words': 'POS settlement', 'uses': 6, 'last_used_at': '2026-11-11T10:00:00Z'},
    {'words': 'Money back from a supplier', 'uses': 1, 'last_used_at': '2026-11-02T10:00:00Z'},
  ],
};

/// An explanation as the server answers it.
Map<String, dynamic> moneyInExplanation({String id = 'X1', String reason = 'loan', String whatItWas = 'A loan: From Mama Bisi', int amount = 4000000, String? note = 'From Mama Bisi', String by = 'U1', bool undone = false}) => {
  'id': id,
  'entry_id': 'E3',
  'reason': reason,
  'note': ?note,
  'amount_kobo': amount,
  'what_it_was': whatItWas,
  'account': 'Loans received',
  'how': 'person',
  'by': by,
  'at': '2026-11-11T09:00:00Z',
  if (undone) 'undone_by': by,
  if (undone) 'undone_at': '2026-11-11T09:30:00Z',
};

/// GET /v1/money/entries/E3: the transfer explained as a loan, after an
/// owner's money said of it was undone.
Map<String, dynamic> moneyInTransaction({bool explained = true}) => {
  'revealed': false,
  'payer': 'A•• O•••',
  'entry': {
    'id': 'E3',
    'movement': 'E3',
    'kind': 'account_credit',
    'direction': 'in',
    'amount_kobo': 4000000,
    'status': 'settled',
    'statuses': 1,
    'channel': 'iswallet/taskiem',
    'reference': 'From ADA O',
    'when': '2026-11-10T09:30:00Z',
    'recorded_at': '2026-11-10T09:30:02Z',
    'source': 'event',
    'to_match': !explained,
    'left_kobo': explained ? 0 : 4000000,
    'what_it_was': ?(explained ? 'A loan: From Mama Bisi' : null),
    'history': [
      {'status': 'settled', 'kind': 'account_credit', 'amount_kobo': 4000000, 'at': '2026-11-10T09:30:02Z', 'source': 'event'},
    ],
    'counts': <Object>[],
  },
  'explanations': [
    if (explained) moneyInExplanation(),
    moneyInExplanation(id: 'X0', reason: 'owner_money', whatItWas: "Owner's money", note: null, by: 'U2', undone: true),
  ],
};

/// GET /v1/money/summary with Money in by kind.
Map<String, dynamic> moneyInSummary(Map<String, dynamic> base) => {
  ...base,
  'in_settled_kobo': 23500000,
  'income_kobo': 11500000,
  'not_explained': 2,
  'not_explained_kobo': 6500000,
  'in_by_kind': {
    'invoices_and_orders_kobo': 6000000,
    'sales_kobo': 2500000,
    'owner_money_kobo': 5000000,
    'loans_kobo': 4000000,
    'own_transfers_kobo': 1500000,
    'other_kobo': 1500000,
    'other_by_words': [
      {'words': 'POS settlement', 'kobo': 1000000},
      {'words': 'Money back from a supplier', 'kobo': 500000},
    ],
    'to_send_back_kobo': 1500000,
    'customer_credit_kobo': 0,
    'not_explained_kobo': 1500000,
  },
};
