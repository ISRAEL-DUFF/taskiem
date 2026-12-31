package moneylog

// WalletChannel is the money log's channel for a Taskiem wallet (decision
// 0052).
const WalletChannel = "iswallet/taskiem"

// WalletMovementsSQL is what came into and went out of the Taskiem wallet of
// tenant $1 on channel $2 (WalletChannel): direction, amount_kobo and at,
// with fee_kobo, the ids it is known by and its latest status, one row for
// each movement, unless its latest status says it failed or was
// sent back. A transfer into a customer's own account number that is taken
// back is named by its credit, not by the entry it corrects.
const WalletMovementsSQL = `SELECT e.direction, e.amount_kobo, COALESCE(e.occurred_at, e.recorded_at) AS at,
	       e.fee_kobo, e.reference, e.credit_id, COALESCE(latest.status, e.status) AS status
	FROM money_entries e
	LEFT JOIN (SELECT DISTINCT ON (corrects) corrects, status FROM money_entries WHERE tenant_id = $1 AND corrects IS NOT NULL
		ORDER BY corrects, recorded_at DESC, id DESC) latest ON latest.corrects = e.id
	WHERE e.tenant_id = $1 AND e.channel = $2 AND e.corrects IS NULL
	  AND (e.kind IN ('payment', 'account_credit') AND e.direction = 'in' OR e.kind = 'payout' AND e.direction = 'out')
	  AND COALESCE(latest.status, e.status) IN ('settled', 'pending')
	  AND NOT EXISTS (SELECT 1 FROM money_entries r WHERE r.tenant_id = $1 AND r.channel = $2 AND r.status = 'reversed' AND r.direction = 'in'
	                  AND e.direction = 'in' AND (r.reference = e.credit_id OR r.credit_id = e.credit_id))`

// WalletPayoutsSQL is every withdrawal from that wallet with its latest
// status and when it was asked for. Money sent to someone through a payment
// is not one: the payment has its own state.
const WalletPayoutsSQL = `SELECT COALESCE(latest.status, e.status) AS status, COALESCE(e.occurred_at, e.recorded_at) AS at, e.amount_kobo
	FROM money_entries e
	LEFT JOIN (SELECT DISTINCT ON (corrects) corrects, status FROM money_entries WHERE tenant_id = $1 AND corrects IS NOT NULL
		ORDER BY corrects, recorded_at DESC, id DESC) latest ON latest.corrects = e.id
	WHERE e.tenant_id = $1 AND e.channel = $2 AND e.corrects IS NULL AND e.kind = 'payout' AND e.direction = 'out'
	  AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.tenant_id = $1 AND p.provider_channel = e.channel AND p.payout_ref = e.reference)`
