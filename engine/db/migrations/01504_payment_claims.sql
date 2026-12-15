-- Confirming a payment made outside Taskiem (docs/spec/business-links.md
-- §6.2, §6.3; docs/spec/invoices-and-money-log.md §6.10): the buyer's word
-- that it paid an invoice some other way, kept by the seller one claim at
-- a time, until the seller confirms it (counted through the money log and
-- matching, as any payment is) or says it did not get it.
--
-- * payment_claims: the seller's, keyed to its invoice. source is who said
--   it: a linked business (link_id; its bill keeps declared_paid_kobo as
--   before) or a person in the app (person_id, thread_id: their chat with
--   the business). status open, confirmed or not_received; a claim not
--   received may still be confirmed (the money came after all), never the
--   other way. Confirmed, it names the money log entry it became and the
--   invoice's payment part, and counted_kobo is the seller's figure (it
--   wins over the claim's). The id is also the claim's card: the pair of
--   the linked chat's card, the message of the person's chat.
-- +goose Up
CREATE TABLE payment_claims (
  id              uuid PRIMARY KEY,
  tenant_id       uuid NOT NULL REFERENCES tenants(id),
  invoice_id      uuid NOT NULL REFERENCES customer_invoices(id),
  source          text NOT NULL CHECK (source IN ('link', 'person')),
  link_id         uuid,
  person_id       uuid REFERENCES users(id) ON DELETE SET NULL,
  thread_id       uuid REFERENCES customer_conversations(id) ON DELETE SET NULL,
  -- The linked business's name as it said it (a person's is read from the
  -- invoice, sealed there).
  from_name       text NOT NULL DEFAULT '' CHECK (length(from_name) <= 200),
  amount_kobo     bigint NOT NULL CHECK (amount_kobo > 0),
  how             text NOT NULL CHECK (how IN ('transfer', 'cash', 'other')),
  note            text NOT NULL DEFAULT '' CHECK (length(note) <= 500),
  status          text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'confirmed', 'not_received')),
  created_at      timestamptz NOT NULL DEFAULT now(),
  decided_at      timestamptz,
  decided_by      text,
  counted_kobo    bigint CHECK (counted_kobo > 0),
  counted_how     text CHECK (counted_how IN ('transfer', 'cash', 'other')),
  entry_id        uuid,
  payment_id      uuid,
  -- What the seller said when it did not get it (sent into the chat).
  decline_words   text CHECK (length(decline_words) <= 1000),
  CHECK (source <> 'link' OR link_id IS NOT NULL),
  CHECK (status <> 'confirmed' OR (counted_kobo IS NOT NULL AND entry_id IS NOT NULL))
);
CREATE INDEX payment_claims_invoice ON payment_claims (tenant_id, invoice_id, created_at);
CREATE INDEX payment_claims_open ON payment_claims (tenant_id, created_at) WHERE status <> 'confirmed';
ALTER TABLE payment_claims ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_claims FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON payment_claims TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON payment_claims TO taskiem_app;
GRANT UPDATE (status, decided_at, decided_by, counted_kobo, counted_how, entry_id, payment_id, decline_words) ON payment_claims TO taskiem_app;

-- +goose Down
DROP TABLE payment_claims;
