package moneylog

// WalletChannel is the money log's channel for a Taskiem wallet (decision
// 0052).
const WalletChannel = "iswallet/taskiem"

// WalletMovementsSQL is what came into and went out of the Taskiem wallet of
// tenant $1 on channel $2 (WalletChannel): direction, amount_kobo and at,
// one row for each movement, unless its latest status says it failed or was
// sent back.
const WalletMovementsSQL = `SELECT e.direction, e.amount_kobo, COALESCE(e.occurred_at, e.recorded_at) AS at
	FROM money_entries e
	LEFT JOIN (SELECT DISTINCT ON (corrects) corrects, status FROM money_entries WHERE tenant_id = $1 AND corrects IS NOT NULL
		ORDER BY corrects, recorded_at DESC, id DESC) latest ON latest.corrects = e.id
	WHERE e.tenant_id = $1 AND e.channel = $2 AND e.corrects IS NULL
	  AND (e.kind IN ('payment', 'account_credit') AND e.direction = 'in' OR e.kind = 'payout' AND e.direction = 'out')
	  AND COALESCE(latest.status, e.status) IN ('settled', 'pending')`
