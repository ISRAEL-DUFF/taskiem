package runtime

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/history"
	"github.com/israel-duff/taskiem/engine/pii"
)

// tableFilterPaths are the filter values of a xenibase@1 row step on one of
// the business's data tables that has a personal column (decision 0078 V5,
// A5). Its rows are sealed column by column (sealTableRows); a filter on a
// personal column carries a personal value too, and which filter is on
// which column cannot be told by place, so every filter value of such a
// table is sealed.
func tableFilterPaths(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, p history.ScheduledPayload) ([]pii.Path, error) {
	if id, _, _ := strings.Cut(p.Connector, "@"); id != datatables.Connector {
		return nil, nil
	}
	in, _ := p.Input.(map[string]any)
	if in["filters"] == nil {
		return nil, nil
	}
	table, _ := in["table"].(string)
	if schema, _ := in["schema"].(string); table == "" || (schema != "" && schema != "public") {
		return nil, nil
	}
	var personal bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM data_table_columns c JOIN data_tables t ON t.id = c.table_id
		WHERE t.tenant_id = $1 AND t.name = $2 AND c.personal)`, tenant, strings.TrimPrefix(table, "public.")).Scan(&personal); err != nil || !personal {
		return nil, err
	}
	return []pii.Path{{Segments: []string{"input", "filters", "*", "value"}, Category: "other"},
		{Segments: []string{"input", "filters", "*", "values"}, Category: "other"}}, nil
}
