-- Money in that is not for an invoice, phase 4: recognised on their own
-- (docs/spec/money-in-not-for-an-invoice.md §4, §11 Q3, Q5, Q6; "As
-- built: phase 4 (server)").
--
-- Taskiem marks new money in on its own only when it is certain and the
-- money could not be owed (taskiem_money_could_be_owed is NULL): money
-- from an owner's own wallet on You is the owner's money; money from the
-- account the business withdraws to, or from a saved bank account an
-- owner marked "This is our account", is from our own account; a
-- statement line paired with exactly one payout of the same amount to
-- such an account within three days is from our own account, and the
-- payout is named (paired_entry) so the journal cancels the two; money
-- from a payer an owner said to "always treat this way" follows that
-- rule (money_in_rules, made in phase 1, now used).
--
-- money_in_settings: the switch "Recognise my own money" (on when there
-- is no row; an owner's).
--
-- saved_objects.ours: a business's saved bank account an owner marked as
-- its own ("This is our account").
--
-- money_payer_keys: the payer of money in as matching saw it, by the
-- business's own pseudonyms of the paying account's digits and of the
-- payer's name (never the account or the name), so rules, own accounts
-- and words typed before for a payer are found without opening every
-- payer again.
--
-- money_payout_to: where a payout went, by the same pseudonym of the
-- account's digits (and the bank's code), written with the step that
-- paid it (pay_bank, in prod), so a payout to one of our own accounts can
-- be paired with the statement line it made there.
--
-- money_entry_reasons gains why (what Taskiem says it recognised it by:
-- "From your own wallet on You") and paired_entry (the payout an own
-- transfer's line was paired with). money_in_rules gains payer: the
-- payer as the rail named them, sealed, for the settings page.
--
-- taskiem_money_wallet_payer says whether money in is a wallet-to-wallet
-- line from one of this business's owners' own wallets on You (owner), or
-- from another business one of its owners owns (owners_business), or
-- neither (NULL): the payer's wallet is another tenant's, which this
-- business may not read.
-- +goose Up
CREATE TABLE money_in_settings (
  tenant_id   uuid PRIMARY KEY REFERENCES tenants(id),
  recognise   boolean NOT NULL DEFAULT true,
  updated_by  text NOT NULL CHECK (length(updated_by) <= 200),
  updated_at  timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE money_in_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_in_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_in_settings TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON money_in_settings TO taskiem_app;

ALTER TABLE saved_objects ADD COLUMN ours boolean NOT NULL DEFAULT false,
  ADD COLUMN ours_by text CHECK (length(ours_by) <= 200),
  ADD COLUMN ours_at timestamptz,
  ADD CONSTRAINT saved_objects_ours CHECK (NOT ours OR kind = 'bank_account' AND tenant_id IS NOT NULL);
CREATE INDEX saved_objects_ours ON saved_objects (tenant_id) WHERE ours AND archived_at IS NULL;

CREATE TABLE money_payer_keys (
  entry_id     uuid PRIMARY KEY REFERENCES money_entries(id),
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  account_key  text CHECK (length(account_key) <= 200),
  name_key     text CHECK (length(name_key) <= 200),
  created_at   timestamptz NOT NULL DEFAULT now(),
  CHECK (account_key IS NOT NULL OR name_key IS NOT NULL)
);
CREATE INDEX money_payer_keys_account ON money_payer_keys (tenant_id, account_key) WHERE account_key IS NOT NULL;
CREATE INDEX money_payer_keys_name ON money_payer_keys (tenant_id, name_key) WHERE name_key IS NOT NULL;
ALTER TABLE money_payer_keys ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_payer_keys FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_payer_keys TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_payer_keys TO taskiem_app;

CREATE TABLE money_payout_to (
  tenant_id    uuid NOT NULL REFERENCES tenants(id),
  -- The rail's payout id: the payout's reference in the money log.
  reference    text NOT NULL CHECK (length(reference) BETWEEN 1 AND 200),
  account_key  text NOT NULL CHECK (length(account_key) <= 200),
  bank_code    text NOT NULL DEFAULT '' CHECK (length(bank_code) <= 20),
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, reference, account_key)
);
CREATE INDEX money_payout_to_account ON money_payout_to (tenant_id, account_key);
ALTER TABLE money_payout_to ENABLE ROW LEVEL SECURITY;
ALTER TABLE money_payout_to FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON money_payout_to TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT ON money_payout_to TO taskiem_app;

ALTER TABLE money_entry_reasons ADD COLUMN why text NOT NULL DEFAULT '' CHECK (length(why) <= 120),
  ADD COLUMN paired_entry uuid REFERENCES money_entries(id),
  ADD CONSTRAINT money_entry_reasons_paired CHECK (paired_entry IS NULL OR reason = 'own_transfer');
CREATE INDEX money_entry_reasons_paired ON money_entry_reasons (paired_entry) WHERE paired_entry IS NOT NULL;
CREATE INDEX money_entry_reasons_rule ON money_entry_reasons (rule_id) WHERE rule_id IS NOT NULL;

ALTER TABLE money_in_rules ADD COLUMN payer jsonb CHECK (payer IS NULL OR jsonb_typeof(payer) = 'object');
-- One rule at a time for a payer: a new one stops the one before.
CREATE UNIQUE INDEX money_in_rules_account_once ON money_in_rules (tenant_id, by_account) WHERE stopped_at IS NULL AND by_account IS NOT NULL;
CREATE UNIQUE INDEX money_in_rules_name_once ON money_in_rules (tenant_id, by_name) WHERE stopped_at IS NULL AND by_name IS NOT NULL;

-- The definer reads which wallet a transfer reached (wallet_transfers_in
-- is the payer's, so its policy is theirs).
GRANT SELECT (transfer_id, to_wallet) ON wallet_transfers_in TO taskiem_dispatch;

-- Whether money in (the caller's business's, in scope) is a wallet-to-
-- wallet line from the own wallet on You of an owner of that business
-- (owner), or from another business an owner of this one also owns
-- (owners_business); NULL otherwise. Nothing else of the payer.
-- +goose StatementBegin
CREATE FUNCTION taskiem_money_wallet_payer(p_entry uuid) RETURNS text
LANGUAGE sql STABLE SECURITY DEFINER SET search_path = public, pg_temp AS $$
  WITH t AS (
    SELECT w.tenant_id AS payer, e.tenant_id AS business
      FROM money_entries e
      JOIN wallet_transfers_in w ON (e.reference = 'transfer:' || w.transfer_id OR e.credit_id = w.transfer_id)
      JOIN wallet_accounts a ON a.wallet_id = w.to_wallet AND a.tenant_id = e.tenant_id
     WHERE e.id = p_entry AND e.tenant_id = ANY (taskiem_tenant_scope()) AND e.direction = 'in' AND e.kind = 'account_credit'
       AND w.tenant_id <> e.tenant_id
     LIMIT 1
  )
  SELECT CASE
    WHEN EXISTS (SELECT 1 FROM t JOIN money_spaces s ON s.tenant_id = t.payer
                   JOIN memberships m ON m.tenant_id = t.business AND m.user_id = s.user_id AND m.role = 'owner') THEN 'owner'
    WHEN EXISTS (SELECT 1 FROM t JOIN memberships o ON o.tenant_id = t.payer AND o.role = 'owner'
                   JOIN memberships m ON m.tenant_id = t.business AND m.user_id = o.user_id AND m.role = 'owner'
                  WHERE NOT EXISTS (SELECT 1 FROM money_spaces s WHERE s.tenant_id = t.payer)) THEN 'owners_business'
  END
$$;
-- +goose StatementEnd
ALTER FUNCTION taskiem_money_wallet_payer(uuid) OWNER TO taskiem_dispatch;
REVOKE EXECUTE ON FUNCTION taskiem_money_wallet_payer(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION taskiem_money_wallet_payer(uuid) TO taskiem_app;

-- +goose Down
DROP FUNCTION taskiem_money_wallet_payer(uuid);
REVOKE SELECT (transfer_id, to_wallet) ON wallet_transfers_in FROM taskiem_dispatch;
DROP INDEX money_in_rules_name_once;
DROP INDEX money_in_rules_account_once;
ALTER TABLE money_in_rules DROP COLUMN payer;
DROP INDEX money_entry_reasons_rule;
DROP INDEX money_entry_reasons_paired;
ALTER TABLE money_entry_reasons DROP CONSTRAINT money_entry_reasons_paired, DROP COLUMN paired_entry, DROP COLUMN why;
DROP TABLE money_payout_to;
DROP TABLE money_payer_keys;
DROP INDEX saved_objects_ours;
ALTER TABLE saved_objects DROP CONSTRAINT saved_objects_ours, DROP COLUMN ours_at, DROP COLUMN ours_by, DROP COLUMN ours;
DROP TABLE money_in_settings;
