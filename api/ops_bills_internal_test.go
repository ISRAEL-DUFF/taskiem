package api

import (
	"os"
	"strings"
	"testing"

	"github.com/israel-duff/taskiem/connectors/iswallet"
	"github.com/israel-duff/taskiem/engine/payouts"
)

// The console's count of a biller's failures leaves out those the buyer's
// side stopped, by their sentences: a sentence changed in the code and not
// in taskiem_ops_purchases would count them against the biller.
func TestBuyersReasonsAreTheSQLs(t *testing.T) {
	sql, err := os.ReadFile("../engine/db/migrations/02140_ops_purchases.sql")
	if err != nil {
		t.Fatal(err)
	}
	words := append([]string{(&payouts.Held{}).Error(), (&payouts.Held{Everyone: true}).Error(), iswallet.BillRefusal(iswallet.UnknownCustomer),
		iswallet.BillRefusal("INSUFFICIENT_FUNDS"), iswallet.BillRefusal("LIMIT_EXCEEDED")}, youPayFailWords...)
	for _, w := range words {
		if w == "" || !strings.Contains(string(sql), "'"+strings.ReplaceAll(w, "'", "''")+"'") {
			t.Errorf("taskiem_ops_purchases does not know %q", w)
		}
	}
}
