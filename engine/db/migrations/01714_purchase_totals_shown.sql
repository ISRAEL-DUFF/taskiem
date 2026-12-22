-- The price a buyer is shown is the price shown to a person (business
-- links §7.1, as amended §7.2).
--
-- purchase_lines.shown_kobo is now kept as a line is drafted: the linked
-- supplier's price for it that the drafter was shown. An order whose
-- shown prices moved between drafting and sending is not sent on the
-- old or the new price unseen: the send is refused with what the order
-- now comes to.
--
-- purchase_totals_shown: for such an order, the person that refusal put
-- the new total to, and the total. That person's next send, while the
-- order still comes to that total, is a send of what they were shown.
-- One row an order, the last one shown. It names the order by id with no
-- foreign key: it is written as the send is refused, in a transaction of
-- its own, while the refused send still holds the order.
-- +goose Up
CREATE TABLE purchase_totals_shown (
  tenant_id          uuid NOT NULL REFERENCES tenants(id),
  purchase_order_id  uuid NOT NULL,
  shown_to           text NOT NULL,
  total_kobo         bigint NOT NULL CHECK (total_kobo >= 0),
  shown_at           timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, purchase_order_id)
);
ALTER TABLE purchase_totals_shown ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_totals_shown FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON purchase_totals_shown TO taskiem_app
  USING (tenant_id = ANY (taskiem_tenant_scope())) WITH CHECK (tenant_id = ANY (taskiem_tenant_scope()));
GRANT SELECT, INSERT, UPDATE ON purchase_totals_shown TO taskiem_app;

-- +goose Down
DROP TABLE purchase_totals_shown;
