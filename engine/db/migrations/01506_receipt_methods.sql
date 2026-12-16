-- Receipts say how the buyer actually paid (docs/spec/invoices-and-money-log.md
-- §6.7, "How it was paid"; 16 December 2026). Taskiem's wallet channel
-- (iswallet/taskiem) carries both wallet to wallet transfers (their money
-- log reference transfer:<id>) and bank transfers into a business's
-- one-time (tot_) and permanent numbers; everything on it was taken for
-- the wallet. This corrects what was stored that way:
--
-- * receipts and credit notes stored as paid by wallet whose money log
--   entry is not a wallet to wallet transfer: a bank transfer, with the
--   bank of the number it was paid into where Taskiem knows it (a
--   one-time number's customer_invoice_accounts.bank_name, else a
--   permanent number's customer_accounts.bank_name);
-- * account numbers closed as "paid from your wallet" for an invoice or
--   order whose payment on the wallet channel was such a transfer (and
--   none was wallet to wallet): closed as paid.
--
-- Invoice and order payment rows store no method (it is read from the
-- entry each time), and chat messages already sent are not rewritten
-- (the founder's decision): their PDFs, pages and everything new read
-- from the rows corrected here. A true wallet to wallet row is left alone.
-- +goose Up
WITH bad AS (
  SELECT r.id, e.channel, e.reference, e.account_number, e.tenant_id
    FROM customer_receipts r
    JOIN LATERAL (SELECT p.entry_id FROM customer_invoice_payments p WHERE p.id = r.part_id
                  UNION ALL SELECT p.entry_id FROM storefront_order_payments p WHERE p.id = r.part_id) x ON true
    JOIN money_entries e ON e.id = x.entry_id
   WHERE r.method = 'wallet' AND r.part_id IS NOT NULL AND e.channel = 'iswallet/taskiem'
     AND COALESCE(e.reference, '') <> '' AND e.reference NOT LIKE 'transfer:%')
UPDATE customer_receipts r SET method = 'transfer', method_detail = left(COALESCE(
    (SELECT a.bank_name FROM customer_invoice_accounts a WHERE a.tenant_id = bad.tenant_id AND a.payment_id = bad.reference AND a.bank_name <> '' LIMIT 1),
    (SELECT c.bank_name FROM customer_accounts c WHERE c.tenant_id = bad.tenant_id AND c.channel = bad.channel AND c.bank_name <> ''
        AND (c.reference = bad.reference OR c.account_number = bad.account_number) LIMIT 1), ''), 100)
  FROM bad WHERE r.id = bad.id;

UPDATE customer_credit_notes n SET method = 'transfer'
  FROM money_entries e
 WHERE e.id = n.entry_id AND n.method = 'wallet' AND e.channel = 'iswallet/taskiem'
   AND COALESCE(e.reference, '') <> '' AND e.reference NOT LIKE 'transfer:%';

UPDATE customer_invoice_accounts a SET closed_by = 'paid'
 WHERE a.closed_by = 'wallet'
   AND EXISTS (SELECT 1 FROM (SELECT p.entry_id FROM customer_invoice_payments p WHERE a.invoice_id IS NOT NULL AND p.invoice_id = a.invoice_id
                              UNION ALL SELECT p.entry_id FROM storefront_order_payments p WHERE a.order_id IS NOT NULL AND p.order_id = a.order_id) x
                 JOIN money_entries e ON e.id = x.entry_id
                WHERE e.channel = 'iswallet/taskiem' AND COALESCE(e.reference, '') <> '' AND e.reference NOT LIKE 'transfer:%')
   AND NOT EXISTS (SELECT 1 FROM (SELECT p.entry_id FROM customer_invoice_payments p WHERE a.invoice_id IS NOT NULL AND p.invoice_id = a.invoice_id
                                  UNION ALL SELECT p.entry_id FROM storefront_order_payments p WHERE a.order_id IS NOT NULL AND p.order_id = a.order_id) x
                     JOIN money_entries e ON e.id = x.entry_id
                    WHERE e.reference LIKE 'transfer:%');

-- +goose Down
-- A correction of data: nothing to undo.
SELECT 1;
