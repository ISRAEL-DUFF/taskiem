// The payment and books steps' boxes in an owner's words. The set's own
// words (schemas/capabilities-v1.json) are written for whoever connects a
// service, and for the AI builder; what is stored is the same.
import type { JSONSchema } from "../api";

const SAYS: Record<string, { title: string; description?: string }> = {
  bank_code: { title: "Bank code", description: "The bank's own number, such as 058 for GTBank. The step List the banks gives them all." },
  account_name: { title: "Account name", description: "The name the bank has for the account. The step Find the name on a bank account gives it." },
  narration: { title: "Note on the payment", description: "What the person paid sees beside it on their statement." },
  source: { title: "Pay from", description: "Only when your payments account has more than one wallet: which one." },
  payout_id: { title: "The payment", description: "Choose what the step that paid gave back." },
  payment_id: { title: "The customer's payment", description: "Choose what the step that made the payment page or the account number gave back." },
  wallet_id: { title: "Wallet to pay into" },
  return_url: { title: "Page to open after paying", description: "Where the customer goes once they have paid." },
  expires_minutes: { title: "Minutes it takes payments for", description: "Each payment service has its own shortest and longest time, and keeps to it." },
  since: { title: "From when" },
  until: { title: "Until when", description: "Now, when left empty." },
  settlement_id: { title: "The sum sent to your bank", description: "Choose what the step that listed them gave back." },
  terminal: { title: "Card machine", description: "Its serial number." },
  biller_id: { title: "Company to pay", description: "Choose what the step List the billers of a kind of bill gave back." },
  product_code: { title: "Plan or package", description: "Choose what the step List a biller's products gave back." },
  meter_type: { title: "Kind of meter", description: "Prepaid or postpaid. Some services do not ask." },
  requires_validation: { title: "Check the number first", description: "No only for a company that cannot check its customers' numbers." },
  customer_id: { title: "The customer in the books", description: "Choose what the step Find or add a customer in the books gave back." },
  supplier_id: { title: "The supplier in the books" },
  invoice_id: { title: "The invoice in the books", description: "Choose what the step Record an invoice in the books gave back." },
  account_id: { title: "Account in the books", description: "Choose from what the step List the books' accounts gave back." },
  paid_from_id: { title: "Paid from", description: "The bank or cash account in the books it was paid from." },
  item_id: { title: "Item in the books" },
  tax_id: { title: "Tax", description: "Choose from what the step List the books' taxes gave back." },
  vat_kobo: { title: "VAT in it" },
};

/** The same names mean something else in these steps. */
const IN: Record<string, Record<string, { title: string; description?: string }>> = {
  collect_transfer: { account_name: { title: "Name on the account", description: "What a payer's bank shows for the number: your business's name. Some services choose it themselves." } },
  virtual_account: {
    account_name: { title: "Name on the account", description: "What a payer's bank shows for the number. Some services choose it themselves." },
    account: { title: "Pay into", description: "Only when your payments account has more than one wallet: which one the money goes to." },
  },
  list_credits: { account: { title: "Paid into", description: "Only when your payments account has more than one wallet: which one." } },
  books_customer: { email: { title: "Email", description: "A customer with this email is used, not added again." }, phone: { title: "Phone", description: "Used to find them when there is no email." } },
  books_invoice: { number: { title: "Invoice number", description: "The same number is never recorded twice." } },
  books_payment: { reference: { title: "Reference", description: "The same reference is never recorded twice." } },
  books_sale: { reference: { title: "Reference", description: "The day and where the sales were made. The same one is never recorded twice." } },
  books_expense: { reference: { title: "Reference", description: "The same reference is never recorded twice." } },
  books_bill: { number: { title: "The supplier's bill number", description: "The same number is never recorded twice." } },
  get_sale: { reference: { title: "The sale's reference" } },
  validate_bill_customer: { customer: { title: "Phone, meter or smartcard number" } },
  pay_bill: { customer: { title: "Phone, meter or smartcard number" } },
};

/** A payment or books step's input, its boxes named and explained in plain words. */
export function plainInput(uses: string, schema: JSONSchema | undefined): JSONSchema | undefined {
  if (!schema?.properties) return schema;
  const properties = Object.fromEntries(
    Object.entries(schema.properties).map(([k, v]) => {
      const says = IN[uses]?.[k] ?? SAYS[k];
      const inner = v.items && typeof v.items === "object" ? { ...v, items: plainInput(uses, v.items) } : v;
      return [k, says && !v.title ? { ...inner, ...says, description: says.description } : inner];
    }),
  );
  return { ...schema, properties } as JSONSchema;
}

/** A service's own name for something, as words: "transfer.failed" is
 * "Transfer failed", "SUCCESSFUL_REFUND" is "Successful refund". */
export const codeWords = (code: string): string => {
  const w = code
    .replace(/^V\d+_/, "")
    .replace(/[._-]+/g, " ")
    .replace(/([a-z])([A-Z])/g, (_, a: string, b: string) => `${a} ${b.toLowerCase()}`)
    .replace(/\b[A-Z]{4,}\b/g, (x) => x.toLowerCase())
    .trim();
  return w.charAt(0).toUpperCase() + w.slice(1);
};

/** What a payment or books step gives back, as a later step's list names it. */
const GIVES: Record<string, string> = {
  payout_id: "the payment's own number, for a step that looks it up",
  payment_id: "the payment's own number, for a step that looks it up",
  batch_id: "the group of payments' own number, for a step that looks it up",
  refund_id: "the refund's own number",
  customer_id: "the customer in the books",
  invoice_id: "the invoice in the books",
  sale_id: "the sale in the books",
  expense_id: "the expense in the books",
  bill_id: "the bill in the books",
  status: "how it stands",
  reason: "why it did not go",
  created: "whether it was added now",
  fee_kobo: "the service's charge",
  amount_kobo: "the amount",
  settled_kobo: "what reached you",
  available_kobo: "what is there to spend",
  total_kobo: "the total",
  outstanding_kobo: "what is still owed",
  payment_url: "the page to pay on",
  expires_at: "when it stops taking payments",
  paid_at: "when it was paid",
  settled_at: "when it reached your bank",
  current_product: "the plan they have now",
  truncated: "whether the list was cut short",
};

/** A payment or books step's output with each value named in plain words. */
export function plainOutput(schema: JSONSchema | undefined): JSONSchema | undefined {
  if (!schema?.properties) return schema;
  return { ...schema, properties: Object.fromEntries(Object.entries(schema.properties).map(([k, v]) => [k, GIVES[k] && !v.title ? { ...v, title: GIVES[k] } : v])) };
}
