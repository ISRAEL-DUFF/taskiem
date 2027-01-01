package api

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/alerts"
	"github.com/israel-duff/taskiem/engine/datatables"
	"github.com/israel-duff/taskiem/engine/db"
	"github.com/israel-duff/taskiem/engine/jobwatch"
	"github.com/israel-duff/taskiem/engine/links"
	"github.com/israel-duff/taskiem/engine/media"
	"github.com/israel-duff/taskiem/engine/productstock"
	"github.com/israel-duff/taskiem/engine/storefront"
)

// The storefront (Phase 5, S2; docs/storefronts.md): the owner edits a
// draft, publishes it as a snapshot the public host serves, and maps a
// data table as its catalogue, whose public columns are copied for pages.

const storefrontPurpose = "storefront.catalogue"

type storefrontOut struct {
	storefront.Storefront
	PreviewURL string `json:"preview_url"`
	// URL is the page's public address: its own primary domain once
	// verified, else the preview address (storefront.Storefront.URL).
	URL       string            `json:"url"`
	Templates []string          `json:"templates"`
	Accents   map[string]string `json:"accents"`
	// Warnings are what a publish says without refusing: an order form's
	// package dearer per item than its product (forms-that-sell §5.2).
	Warnings []string `json:"warnings,omitempty"`
}

func (s *Server) previewDomain() string {
	if len(s.PublicHosts) > 0 {
		return s.PublicHosts[0]
	}
	return ""
}

func (s *Server) storefrontOut(sf storefront.Storefront) storefrontOut {
	out := storefrontOut{Storefront: sf, Templates: storefront.Templates, Accents: storefront.Accents}
	// Where the published version serves: a slug changed in the draft
	// serves only once published.
	out.PreviewURL = storefront.PreviewURL(sf.PublishedSlug, s.previewDomain())
	out.URL = sf.URL(s.previewDomain())
	return out
}

func storefrontErr(err error) error {
	switch {
	case errors.Is(err, storefront.ErrInvalid):
		return fmt.Errorf("%w: %s", errBadRequest, plainError(err))
	case errors.Is(err, storefront.ErrSlugTaken), errors.Is(err, storefront.ErrNotPublished), errors.Is(err, storefront.ErrSuspended),
		errors.Is(err, storefront.ErrNotInReview), errors.Is(err, errNeedsVerification):
		return fmt.Errorf("%w: %s", errConflict, plainError(err))
	case errors.Is(err, storefront.ErrNotFound):
		return pgx.ErrNoRows
	}
	return err
}

func (s *Server) getStorefront(w http.ResponseWriter, r *http.Request) {
	var sf storefront.Storefront
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		sf, err = storefront.Get(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return storefrontErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.storefrontOut(sf))
}

// putStorefront saves the draft. The card is checked on publishing; the
// slug and the catalogue mapping are checked now.
func (s *Server) putStorefront(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Slug             string             `json:"slug"`
		Draft            storefront.Card    `json:"draft"`
		CatalogueTable   *uuid.UUID         `json:"catalogue_table"`
		CatalogueColumns storefront.Columns `json:"catalogue_columns"`
		RetentionDays    *int               `json:"retention_days,omitempty"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	p := principalFrom(r.Context())
	var sf storefront.Storefront
	err := s.tx(r, func(tx pgx.Tx) error {
		if req.CatalogueTable != nil {
			if err := agentTable(r.Context(), tx, p, *req.CatalogueTable); err != nil {
				return fmt.Errorf("%w: the catalogue table: %w", errBadRequest, err)
			}
			t, err := datatables.GetTable(r.Context(), tx, *req.CatalogueTable)
			if err != nil {
				return fmt.Errorf("%w: the catalogue table: %w", errBadRequest, err)
			}
			if t.Kept() {
				// A kept table is Taskiem's record (the money log): never a
				// public page's, and never written by the storefront.
				return fmt.Errorf("%w: the catalogue cannot be a table Taskiem keeps (%s)", errBadRequest, t.Name)
			}
			known := func(name string) (string, bool) {
				for _, c := range t.Columns {
					if c.Name == name {
						if c.Personal {
							return "personal", true // never shown on a public page
						}
						return c.Type, true
					}
				}
				return "", false
			}
			if err := req.CatalogueColumns.Check(known); err != nil {
				return storefrontErr(err)
			}
		} else {
			req.CatalogueColumns = storefront.Columns{}
		}
		var err error
		if sf, err = storefront.Save(r.Context(), tx, p.TenantID, req.Slug, req.Draft, req.CatalogueTable, req.CatalogueColumns, p.Actor()); err != nil {
			return storefrontErr(err)
		}
		if req.RetentionDays != nil && *req.RetentionDays != sf.RetentionDays {
			if err := storefront.SetRetention(r.Context(), tx, p.TenantID, *req.RetentionDays); err != nil {
				return storefrontErr(err)
			}
			sf.RetentionDays = *req.RetentionDays
			if err := auditTx(r, tx, "storefront.retention.set", sf.Slug, map[string]any{"days": sf.RetentionDays}); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "storefront.save", sf.Slug, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.storefrontOut(sf))
}

// publishStorefront refreshes the catalogue copy, then publishes the
// draft as the next version.
func (s *Server) publishStorefront(w http.ResponseWriter, r *http.Request) {
	tenant := principalFrom(r.Context()).TenantID
	if err := s.SyncStorefront(r.Context(), tenant); err != nil && !errors.Is(err, storefront.ErrNotFound) {
		s.fail(w, r, storefrontErr(fmt.Errorf("the catalogue could not be read: %w", err)))
		return
	}
	s.prewarmPublish(r.Context(), tenant, false)
	var sf storefront.Storefront
	var warnings []string
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		res, err := s.publishGated(r.Context(), tx, tenant, principalFrom(r.Context()).Actor())
		if err != nil {
			return storefrontErr(err)
		}
		sf = res.Storefront
		if warnings, err = storefront.PublishWarnings(r.Context(), tx, tenant); err != nil {
			return err
		}
		// An agent's page that waits for Taskiem's check: the agent sees it,
		// the owner did not.
		if p := principalFrom(r.Context()); p.Agent != nil && sf.Status == "in_review" {
			if _, err := alerts.TellOwners(r.Context(), tx, tenant, alerts.Alert{Kind: "agent_page_in_review", Dedup: "in_review:" + time.Now().In(storefront.Lagos).Format(time.DateOnly),
				Title: "Taskiem is checking your page", Body: "An agent working for you published your business page. Taskiem looks at a new page before customers can open it. You do not need to do anything, and we tell you when it is live.",
				Link: "/storefront"}); err != nil {
				return err
			}
		}
		return auditTx(r, tx, "storefront.publish", sf.Slug, map[string]any{"version": sf.PublishedVersion, "held_for_review": res.Held,
			"checks": res.Checks.Verdict})
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := s.storefrontOut(sf)
	out.Warnings = warnings
	if p := principalFrom(r.Context()); p.Agent != nil && p.Agent.Kind == "onboarding" && sf.Status != "in_review" {
		// Live: the onboarding is done (agents.go). Held for review, the
		// agent may still change it.
		s.agentPublished(r.Context(), p, sf.Draft.Name, out.URL)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) closeStorefront(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Message string `json:"message"`
	}
	if err := decodeBody(r, &req); err != nil {
		s.fail(w, r, err)
		return
	}
	s.storefrontState(w, r, "storefront.close", func(tx pgx.Tx, tenant uuid.UUID) (storefront.Storefront, error) {
		return storefront.Close(r.Context(), tx, tenant, req.Message)
	})
}

func (s *Server) reopenStorefront(w http.ResponseWriter, r *http.Request) {
	s.storefrontState(w, r, "storefront.reopen", func(tx pgx.Tx, tenant uuid.UUID) (storefront.Storefront, error) {
		return storefront.Reopen(r.Context(), tx, tenant)
	})
}

func (s *Server) storefrontState(w http.ResponseWriter, r *http.Request, action string, fn func(pgx.Tx, uuid.UUID) (storefront.Storefront, error)) {
	var sf storefront.Storefront
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if sf, err = fn(tx, principalFrom(r.Context()).TenantID); err != nil {
			return storefrontErr(err)
		}
		return auditTx(r, tx, action, sf.Slug, nil)
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, s.storefrontOut(sf))
}

func (s *Server) getStorefrontCatalogue(w http.ResponseWriter, r *http.Request) {
	var sf storefront.Storefront
	var items []storefront.Item
	err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		tenant := principalFrom(r.Context()).TenantID
		if sf, err = storefront.Get(r.Context(), tx, tenant); err != nil {
			return storefrontErr(err)
		}
		items, err = storefront.Catalogue(r.Context(), tx, tenant)
		return err
	})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if items == nil {
		items = []storefront.Item{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "synced_at": sf.CatalogueSynced, "error": sf.CatalogueError})
}

func (s *Server) refreshStorefrontCatalogue(w http.ResponseWriter, r *http.Request) {
	if err := s.SyncStorefront(r.Context(), principalFrom(r.Context()).TenantID); err != nil {
		s.fail(w, r, storefrontErr(fmt.Errorf("%w: the catalogue could not be read: %w", errConflict, err)))
		return
	}
	s.getStorefrontCatalogue(w, r)
}

// SyncStorefront refreshes the tenant's catalogue and services copies from
// their data tables. A failure to read a table keeps the old copy and
// records why.
func (s *Server) SyncStorefront(ctx context.Context, tenant uuid.UUID) error {
	_, err := s.syncStorefront(ctx, tenant)
	return err
}

// shopPriceLate is what the owner is told when a price they changed could
// not reach their shop's copy (docs/spec/storefronts.md, "Prices at once").
const shopPriceLate = "Saved, but your shop still shows the old price. It will update within 15 minutes."

// syncShopPrices is SyncStorefront after a price was written, as the
// write's last step: "" when the shop has the price now (its copy's prices
// are written before moderation, so a refresh that fails on a name or a
// photo still carries them), else shopPriceLate. The failure is logged.
func (s *Server) syncShopPrices(ctx context.Context, tenant uuid.UUID) string {
	in, err := s.syncStorefront(ctx, tenant)
	if err != nil && !errors.Is(err, storefront.ErrNotFound) {
		s.Logger.Warn("storefront: refreshing the catalogue after a price", "tenant", tenant, "prices_in", in, "err", err)
	}
	if in || errors.Is(err, storefront.ErrNotFound) {
		return ""
	}
	return shopPriceLate
}

// syncStorefront is SyncStorefront, saying whether the catalogue's prices
// reached the copy (true too when there is no catalogue).
func (s *Server) syncStorefront(ctx context.Context, tenant uuid.UUID) (bool, error) {
	pricesIn := false
	err := s.syncStorefrontInto(ctx, tenant, &pricesIn)
	return pricesIn, err
}

func (s *Server) syncStorefrontInto(ctx context.Context, tenant uuid.UUID, pricesIn *bool) error {
	if s.failShopRefresh {
		return errors.New("the shop's copy could not be refreshed")
	}
	var sf storefront.Storefront
	var table datatables.Table
	err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if sf, err = storefront.Get(ctx, tx, tenant); err != nil {
			return err
		}
		if sf.CatalogueTable == nil {
			return nil
		}
		table, err = datatables.GetTable(ctx, tx, *sf.CatalogueTable)
		return err
	})
	if err != nil {
		return err
	}
	if sf.CatalogueTable == nil {
		*pricesIn = true
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			return storefront.SyncCatalogue(ctx, tx, tenant, nil)
		}); err != nil {
			return err
		}
		s.storefrontToLinks(ctx, tenant)
		if err := s.syncLists(ctx, tenant); err != nil {
			return err
		}
		return s.syncServices(ctx, tenant, sf)
	}
	// Links made while the catalogue is read are newer than the read: the
	// refresh drops only those made before it (productstock.DropGoneTx).
	var start time.Time
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		start, err = productstock.RefreshStartTx(ctx, tx, tenant)
		return err
	}); err != nil {
		return err
	}
	rows, rerr := s.readAllRows(ctx, tenant, table, storefront.MaxItems+1)
	var items []storefront.Item
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if rerr != nil {
			if err := storefront.CatalogueFailed(ctx, tx, tenant, rerr); err != nil {
				return err
			}
			return rerr
		}
		var err error
		if items, err = storefront.CatalogueItems(ctx, tx, tenant, rows, sf.CatalogueColumns); err != nil {
			_ = storefront.CatalogueFailed(ctx, tx, tenant, err)
			return err
		}
		// The catalogue read whole: a product deleted from it is counted
		// no longer, and its stock item stays, a material with its count
		// and history (what-a-business-buys §4.1).
		present := make([]string, 0, len(rows))
		for _, r := range rows {
			present = append(present, fmt.Sprint(r["id"]))
		}
		if n, err := productstock.DropGoneTx(ctx, tx, tenant, present, start); err != nil {
			return err
		} else if n > 0 {
			s.Logger.Info("stock: products gone from the catalogue are no longer counted", "tenant", tenant, "links", n)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// The page lists a product, not its sizes and colours one by one.
	items = storefront.PublicItems(items)
	// Its prices first, into the copy as they are, with no wait on the
	// moderation below (a price is neither words nor a photo), and to the
	// linked buyers who see this shop at once (docs/spec/storefronts.md,
	// "Prices at once").
	var moved int
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		moved, err = storefront.SetCopyPrices(ctx, tx, tenant, items)
		return err
	}); err != nil {
		return err
	}
	*pricesIn = true
	if moved > 0 {
		s.shopPricesToLinks(ctx, tenant)
	}
	// A live page's items are checked as they are copied (moderation.go),
	// with no transaction open while the model answers.
	checked, err := s.moderateItems(ctx, tenant, items)
	if err != nil {
		return err
	}
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		if err := checked.record(ctx, tx, tenant); err != nil {
			return err
		}
		return storefront.SyncCatalogue(ctx, tx, tenant, checked.items)
	})
	if err == nil {
		s.storefrontToLinks(ctx, tenant)
	}
	if err != nil {
		return err
	}
	if err := s.syncLists(ctx, tenant); err != nil {
		return err
	}
	// The price lists holding a product sold in sizes keep its sizes on
	// sale as the catalogue now has them, however they changed.
	s.syncListSizes(ctx, tenant)
	return s.syncServices(ctx, tenant, sf)
}

// shopPricesNow writes the catalogue's prices, as its table has them now,
// into the shop's copy (SetCopyPrices) and to the linked buyers, and
// nothing else of a refresh: no moderation, no lists, no services. What an
// order needs at once when the copy is behind the table; the full refresh
// is left to the background (RunStorefronts).
func (s *Server) shopPricesNow(ctx context.Context, tenant uuid.UUID) error {
	if s.failShopRefresh {
		return errors.New("the shop's copy could not be refreshed")
	}
	var sf storefront.Storefront
	var table datatables.Table
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		if sf, err = storefront.Get(ctx, tx, tenant); err != nil || sf.CatalogueTable == nil {
			return err
		}
		table, err = datatables.GetTable(ctx, tx, *sf.CatalogueTable)
		return err
	}); err != nil || sf.CatalogueTable == nil {
		return err
	}
	rows, err := s.readAllRows(ctx, tenant, table, storefront.MaxItems+1)
	if err != nil {
		return err
	}
	var moved int
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		items, err := storefront.CatalogueItems(ctx, tx, tenant, rows, sf.CatalogueColumns)
		if err != nil {
			return err
		}
		moved, err = storefront.SetCopyPrices(ctx, tx, tenant, storefront.PublicItems(items))
		return err
	}); err != nil {
		return err
	}
	if moved > 0 {
		s.shopPricesToLinks(ctx, tenant)
	}
	return nil
}

// syncLists refreshes the copies of the other fronts' lists (fronts F3,
// §5.2), one per table, each item checked as the catalogue's are, and
// drops the copies no list shows. A table that cannot be read keeps its
// old copy.
func (s *Server) syncLists(ctx context.Context, tenant uuid.UUID) error {
	var lists []storefront.ListConfig
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		lists, err = storefront.Lists(ctx, tx, tenant)
		return err
	}); err != nil {
		return err
	}
	keep := []string{}
	var errs []error
	for _, l := range lists {
		keep = append(keep, l.TableName)
		var table datatables.Table
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			table, err = datatables.GetTable(ctx, tx, *l.Table)
			return err
		}); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", l.TableName, err))
			continue
		}
		rows, err := s.readAllRows(ctx, tenant, table, storefront.MaxItems+1)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", l.TableName, err))
			continue
		}
		var items []storefront.Item
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			var err error
			items, err = storefront.Items(ctx, tx, tenant, rows, l.Columns)
			return err
		}); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", l.TableName, err))
			continue
		}
		// As the catalogue's: a product, not its sizes and colours one by
		// one.
		items = storefront.PublicItems(items)
		checked, err := s.moderateItems(ctx, tenant, items)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", l.TableName, err))
			continue
		}
		if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
			if err := checked.record(ctx, tx, tenant); err != nil {
				return err
			}
			return storefront.SyncList(ctx, tx, tenant, l.TableName, checked.items)
		}); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", l.TableName, err))
		}
	}
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return storefront.PruneLists(ctx, tx, tenant, keep)
	}); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// readAllRows reads a table's rows in pages, up to limit.
func (s *Server) readAllRows(ctx context.Context, tenant uuid.UUID, t datatables.Table, limit int) ([]map[string]any, error) {
	tr, err := s.tableRowsFor(ctx, tenant, t, storefrontPurpose)
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	cursor := ""
	for len(out) < limit {
		in := map[string]any{"table": t.Name, "limit": min(200, limit-len(out)), "order": []any{map[string]any{"column": "id"}}}
		if cursor != "" {
			in["cursor"] = cursor
		}
		page, err := tr.call(ctx, s, "read_rows", in, "")
		if err != nil {
			return nil, err
		}
		for _, row := range rowsOf(page) {
			if m, ok := row.(map[string]any); ok {
				out = append(out, m)
			}
		}
		next, _ := page["next_cursor"].(string)
		if next == "" {
			break
		}
		cursor = next
	}
	return out, nil
}

// storefrontSyncTimeout bounds one organisation's refresh in
// RunStorefronts, so a slow table or model does not hold back the others
// (finding F16).
const storefrontSyncTimeout = 5 * time.Minute

// RunStorefronts refreshes published storefronts' catalogue copies every
// 15 minutes, catching changes made to the tables outside Taskiem, and
// runs the trust checks every 5.
func (s *Server) RunStorefronts(ctx context.Context) error {
	s.chatHooks()
	// Reported pages and paused orders (trust.go) keep their own pace: a
	// long round of refreshes does not delay them (finding F16).
	trust := make(chan struct{})
	go func() {
		defer close(trust)
		s.jobBegan(ctx, jobwatch.ShopChecks)
		for {
			err := s.TrustTick(ctx)
			if err != nil && ctx.Err() == nil {
				s.Logger.Error("storefront trust checks", "err", err)
			}
			s.jobBeat(ctx, jobwatch.ShopChecks, err)
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Minute):
			}
		}
	}()
	defer func() { <-trust }()
	s.jobBegan(ctx, jobwatch.Shops)
	for {
		var failed []error
		rows, err := s.Store.Pool.Query(ctx, `SELECT tenant_id FROM taskiem_storefronts_due($1)`, time.Now().Add(-15*time.Minute))
		if err == nil {
			tenants, cerr := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
			err = cerr
			for _, t := range tenants {
				tctx, cancel := context.WithTimeout(ctx, storefrontSyncTimeout)
				serr := s.SyncStorefront(tctx, t)
				cancel()
				if serr != nil && ctx.Err() == nil {
					s.Logger.Warn("storefront catalogue refresh", "tenant", t, "err", serr)
					failed = append(failed, fmt.Errorf("tenant %s: %w", t, serr))
				}
			}
		}
		if err != nil && ctx.Err() == nil {
			s.Logger.Error("storefront catalogue refreshes", "err", err)
		}
		// The old-columns check, once per business with a catalogue: a
		// draft page's too, which the refresh above does not meet.
		cerr := s.checkOldColumnsAll(ctx)
		if cerr != nil && ctx.Err() == nil {
			s.Logger.Error("stock: checking workflows for the old columns", "err", cerr)
		}
		s.jobBeat(ctx, jobwatch.Shops, err, cerr, errors.Join(failed...))
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(5 * time.Minute):
		}
	}
}

// plainError is an error's message for people: without the packages'
// prefixes ("storefront: invalid: publicnames: reserved name: \"www\""
// becomes "reserved name: \"www\"").
func plainError(err error) string {
	msg := err.Error()
	for _, p := range []string{"storefront: invalid: ", "storefront: not allowed in the order's status: ", "storefront: ", "publicnames: ", "embedsites: invalid site: ", "embedsites: ", "media: ", "sender: invalid message: "} {
		msg = strings.ReplaceAll(msg, p, "")
	}
	return msg
}

// storefrontImage serves one of the organisation's storefront photos to
// the web app, whose CSP allows images from its own origin only
// (media.FetchPublic checks the URL is the organisation's).
func (s *Server) storefrontImage(w http.ResponseWriter, r *http.Request) {
	if s.Media == nil {
		s.fail(w, r, pgx.ErrNoRows)
		return
	}
	data, ctype, err := s.Media.FetchPublic(r.Context(), principalFrom(r.Context()).TenantID, r.URL.Query().Get("src"))
	if errors.Is(err, media.ErrNotOurs) {
		s.fail(w, r, fmt.Errorf("%w: %s", errBadRequest, plainError(err)))
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(data) //nolint:gosec // a JPEG or PNG by its bytes (FetchPublic), sent as that type with nosniff
}

// uploadStorefrontMedia stores an image (the request's body) for the
// storefront: a logo or a product photo.
func (s *Server) uploadStorefrontMedia(w http.ResponseWriter, r *http.Request) {
	m, err := s.storeStorefrontImage(r)
	if err != nil {
		s.failImage(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) storeStorefrontImage(r *http.Request) (storefront.Media, error) {
	if s.Media == nil {
		return storefront.Media{}, fmt.Errorf("%w: storage for photos is not configured", errConflict)
	}
	// A picture's bytes, or {"url": "https://…"}: a picture on the web,
	// fetched once and kept as the business's own copy
	// (docs/spec/chat-categories-and-variants.md, Part C).
	var data []byte
	var link string
	if ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); ct == "application/json" {
		var in struct {
			URL string `json:"url"`
		}
		if err := decodeBody(r, &in); err != nil {
			return storefront.Media{}, err
		}
		link = strings.TrimSpace(in.URL)
		var err error
		if data, err = s.imageFromLink(r.Context(), principalFrom(r.Context()), link); err != nil {
			return storefront.Media{}, err
		}
	} else {
		var err error
		data, err = io.ReadAll(http.MaxBytesReader(nil, r.Body, media.MaxImageBytes+1))
		if err != nil || len(data) > media.MaxImageBytes {
			return storefront.Media{}, fmt.Errorf("%w: an image is at most %d MB", errBadRequest, media.MaxImageBytes>>20)
		}
	}
	m, err := s.putStorefrontImage(r.Context(), principalFrom(r.Context()), data, func(tx pgx.Tx, m storefront.Media) error {
		detail := map[string]any{"moderation": m.Moderation}
		if link != "" {
			detail["from"] = link
		}
		return auditTx(r, tx, "storefront.media_add", m.ID.String(), detail)
	})
	switch {
	case errors.Is(err, media.ErrImage) && link != "":
		return m, fmt.Errorf("%w: that link is not a picture we can use", errBadRequest)
	case errors.Is(err, media.ErrImage):
		return m, fmt.Errorf("%w: %s", errBadRequest, plainError(err))
	case errors.Is(err, errImageRejected):
		return m, fmt.Errorf("%w: this image was not accepted for a public page", errBadRequest)
	}
	return m, err
}

// failImage answers an image that was not stored: a problem with the
// business's data project, where photos live, is said as tables say it
// (being set up, or what Xenibase refused), not as an internal error.
func (s *Server) failImage(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errPhotoLinksTooFast) {
		writeErr(w, http.StatusTooManyRequests, err.Error())
		return
	}
	var xe *datatables.Error
	if errors.Is(err, datatables.ErrUnavailable) || errors.Is(err, datatables.ErrProvisioning) || errors.Is(err, datatables.ErrProjectFailed) || errors.As(err, &xe) {
		s.failTables(w, r, err)
		return
	}
	s.fail(w, r, err)
}

// errImageRejected: the moderator refused an image for a public page.
var errImageRejected = errors.New("the image was not accepted for a public page")

// putStorefrontImage stores an image for the storefront, from the web app
// or a chat (a logo or a product photo): resized and stripped
// (media.PutImage, media.ErrImage when it is not a usable image), checked
// by the moderator when there is one, and recorded, audited by audit. A
// rejected image is recorded, and errImageRejected returned with it.
func (s *Server) putStorefrontImage(ctx context.Context, p *Principal, data []byte, audit func(pgx.Tx, storefront.Media) error) (storefront.Media, error) {
	if s.Media == nil {
		return storefront.Media{}, errors.New("storage for photos is not configured")
	}
	// Photos live in the business's data project: the first one makes it,
	// as the first table does.
	if s.Tables != nil {
		if _, err := s.Tables.EnsureProject(ctx, p.TenantID); err != nil && !errors.Is(err, datatables.ErrUnavailable) {
			return storefront.Media{}, err
		}
	}
	img, err := s.Media.PutImage(ctx, p.TenantID, data)
	if err != nil {
		return storefront.Media{}, err
	}
	verdict, reason := "", ""
	if s.Moderator != nil {
		if verdict, reason, err = s.Moderator.Check(ctx, p.TenantID, img); err != nil {
			return storefront.Media{}, err
		}
	}
	var m storefront.Media
	err = db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{p.TenantID}, func(tx pgx.Tx) error {
		var err error
		if m, err = storefront.AddMedia(ctx, tx, p.TenantID, img, verdict, reason, p.Actor()); err != nil {
			return err
		}
		return audit(tx, m)
	})
	if err == nil && m.Moderation == "rejected" {
		err = errImageRejected
	}
	return m, err
}

// photoIDs are the media ids a photo column holds: one, or several
// separated by commas (the first is the photo, the rest its gallery).
func photoIDs(v any) []string {
	var out []string
	for _, p := range strings.Split(cell(v), ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// photoCell reads a row's photo column as the table has it now: the value
// itself (to change it only while it still is) and the ids in it.
func (s *Server) photoCell(ctx context.Context, tr tableRows, t datatables.Table, key int64, col string) (any, []string, error) {
	page, err := tr.call(ctx, s, "read_rows", map[string]any{"table": t.Name, "limit": 1, "select": "id," + col,
		"filters": []any{map[string]any{"column": "id", "op": "eq", "value": key}}}, "")
	if err != nil {
		return nil, nil, err
	}
	rows := rowsOf(page)
	if len(rows) == 0 {
		return nil, nil, pgx.ErrNoRows
	}
	m, _ := rows[0].(map[string]any)
	return m[col], photoIDs(m[col]), nil
}

// photoAttempts bounds how often a row's photos are read again when
// another change to them lands first.
const photoAttempts = 4

// errPhotoMissing answers taking out a photo the item does not have.
var errPhotoMissing = errors.New("that photo is not on this item")

// errPhotosFull refuses a photo past an item's last.
var errPhotosFull = fmt.Errorf("%w: an item has up to %d photos; remove one first", errConflict, storefront.MaxGallery+1)

// changePhotos changes a row's photos from what its column holds now,
// writing only while it still holds that, so two changes at once (two
// phones adding photos) both land and neither undoes the other. change
// answers the new list, or an error to refuse with.
func (s *Server) changePhotos(ctx context.Context, tenant uuid.UUID, t datatables.Table, key int64, col, idem string, change func([]string) ([]string, error)) error {
	tr, err := s.tableRowsFor(ctx, tenant, t, storefrontPurpose)
	if err != nil {
		return err
	}
	call := uuid.NewString()
	for attempt := range photoAttempts {
		was, have, err := s.photoCell(ctx, tr, t, key, col)
		if err != nil {
			return err
		}
		next, err := change(have)
		if err != nil {
			return err
		}
		// Nothing to change (the photo is there already): done.
		if slices.Equal(next, have) {
			return nil
		}
		var value any
		if len(next) > 0 {
			value = strings.Join(next, ",")
		}
		still := map[string]any{"column": col, "op": "eq", "value": was}
		if was == nil {
			still = map[string]any{"column": col, "op": "is_null"}
		}
		// The key is this request's own (once per call, then per attempt):
		// the same change asked again later, such as a photo added back
		// after it was taken out, is a new write, not an answer replayed.
		out, err := tr.call(ctx, s, "update_rows", map[string]any{"table": t.Name, "set": map[string]any{col: value}, "max_affected": 1, "return": "minimal",
			"filters": []any{map[string]any{"column": "id", "op": "eq", "value": key}, still}}, idem+":"+call+":"+strconv.Itoa(attempt))
		if err != nil {
			return err
		}
		if affectedOf(out) > 0 {
			return nil
		}
	}
	return fmt.Errorf("%w: the item's photos kept changing; try again", errConflict)
}

// photoAdded is how a new photo joins a row's: with ?add=1 at the end of
// its gallery, at most MaxGallery+1 in all; otherwise in place of the
// first, the main photo, keeping the rest. A full gallery first lets go
// of what the page cannot show (a photo refused by review, or text that
// is not a photo), which the owner's screens do not list to take out.
func (s *Server) photoAdded(r *http.Request, tenant uuid.UUID, id string) func([]string) ([]string, error) {
	add := r.URL.Query().Get("add") == "1"
	return func(have []string) ([]string, error) {
		if !add {
			if len(have) == 0 {
				return []string{id}, nil
			}
			return append([]string{id}, have[1:]...), nil
		}
		if slices.Contains(have, id) {
			return have, nil
		}
		if len(have) > storefront.MaxGallery {
			if err := s.tx(r, func(tx pgx.Tx) error {
				var err error
				have, err = storefront.Shown(r.Context(), tx, tenant, have)
				return err
			}); err != nil {
				return nil, err
			}
		}
		if len(have) > storefront.MaxGallery {
			return nil, errPhotosFull
		}
		return append(slices.Clone(have), id), nil
	}
}

// photoFull refuses an added photo before its image is stored, when the
// row has its last already (changePhotos checks again as it writes).
func (s *Server) photoFull(w http.ResponseWriter, r *http.Request, tenant uuid.UUID, t datatables.Table, key int64, col string) bool {
	if r.URL.Query().Get("add") != "1" {
		return false
	}
	tr, err := s.tableRowsFor(r.Context(), tenant, t, storefrontPurpose)
	if err == nil {
		var have []string
		if _, have, err = s.photoCell(r.Context(), tr, t, key, col); err == nil && len(have) > storefront.MaxGallery {
			_, err = s.photoAdded(r, tenant, "")(have)
		}
	}
	switch {
	case err == nil:
		return false
	case errors.Is(err, pgx.ErrNoRows), errors.Is(err, errConflict):
		s.fail(w, r, err)
	default:
		s.failTables(w, r, err)
	}
	return true
}

// failPhotos answers a refused change to a row's photos.
func (s *Server) failPhotos(w http.ResponseWriter, r *http.Request, err error) {
	if errors.Is(err, errPhotoMissing) {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, errConflict) {
		s.fail(w, r, err)
		return
	}
	s.failTables(w, r, err)
}

// dropPhoto takes the photo ?media= out of a row's photo column (the next
// becomes the photo when it was the first), and says whether it did. Any
// entry the column holds can be taken out, a media id or not, so one the
// page cannot show does not hold a place for good.
func (s *Server) dropPhoto(w http.ResponseWriter, r *http.Request, tenant uuid.UUID, t datatables.Table, key int64, col string) bool {
	media := strings.TrimSpace(r.URL.Query().Get("media"))
	if media == "" || strings.Contains(media, ",") || len(media) > 300 {
		s.fail(w, r, fmt.Errorf("%w: media is one of the item's photos", errBadRequest))
		return false
	}
	err := s.changePhotos(r.Context(), tenant, t, key, col, "photo-drop:"+media+":"+strconv.FormatInt(key, 10)+":"+uuid.NewString(), func(have []string) ([]string, error) {
		left := slices.DeleteFunc(slices.Clone(have), func(x string) bool { return x == media })
		if len(left) == len(have) {
			return nil, errPhotoMissing
		}
		return left, nil
	})
	if err != nil {
		s.failPhotos(w, r, err)
		return false
	}
	return true
}

// firstPhoto makes the photo ?media= a row's main photo: first in its
// photo column, the others after it in their order.
func (s *Server) firstPhoto(w http.ResponseWriter, r *http.Request, tenant uuid.UUID, t datatables.Table, key int64, col string) bool {
	media := strings.TrimSpace(r.URL.Query().Get("media"))
	if media == "" || strings.Contains(media, ",") || len(media) > 300 {
		s.fail(w, r, fmt.Errorf("%w: media is one of the item's photos", errBadRequest))
		return false
	}
	err := s.changePhotos(r.Context(), tenant, t, key, col, "photo-main:"+media+":"+strconv.FormatInt(key, 10)+":"+uuid.NewString(), func(have []string) ([]string, error) {
		rest := slices.DeleteFunc(slices.Clone(have), func(x string) bool { return x == media })
		if len(rest) == len(have) {
			return nil, errPhotoMissing
		}
		return append([]string{media}, rest...), nil
	})
	if err != nil {
		s.failPhotos(w, r, err)
		return false
	}
	return true
}

// catalogueItemChanged audits a change to a catalogue item's photos and
// refreshes the copies the page reads (a failure to refresh is kept for
// the next refresh, not a failure of the change).
func (s *Server) catalogueItemChanged(r *http.Request, action string, t datatables.Table, row int64) {
	p := principalFrom(r.Context())
	if err := s.tx(r, func(tx pgx.Tx) error {
		return auditTx(r, tx, action, t.Name, map[string]any{"table_id": t.ID, "row": strconv.FormatInt(row, 10)})
	}); err != nil {
		s.Logger.Warn("storefront: audit", "tenant", p.TenantID, "err", err)
	}
	if err := s.SyncStorefront(r.Context(), p.TenantID); err != nil && !errors.Is(err, r.Context().Err()) && !errors.Is(err, storefront.ErrNotFound) {
		s.Logger.Warn("storefront: refreshing the copies", "tenant", p.TenantID, "err", err)
	}
	// The change in the diary, as a price or a category is.
	name := s.catalogueRowName(r.Context(), p.TenantID, t, row)
	if name == "" {
		return
	}
	switch action {
	case "storefront.item_photo":
		s.diaryChange(r.Context(), p, "New photo of "+name)
	case "storefront.item_photo_remove":
		s.diaryChange(r.Context(), p, "A photo of "+name+" taken out")
	case "storefront.item_photo_main":
		s.diaryChange(r.Context(), p, "New main photo of "+name)
	}
}

// catalogueRowName is a catalogue row's name as the mapping names it; ""
// when it cannot be read.
func (s *Server) catalogueRowName(ctx context.Context, tenant uuid.UUID, t datatables.Table, row int64) string {
	var sf storefront.Storefront
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		sf, err = storefront.Get(ctx, tx, tenant)
		return err
	}); err != nil || sf.CatalogueColumns.Name == "" {
		return ""
	}
	tr, err := s.tableRowsFor(ctx, tenant, t, storefrontPurpose)
	if err != nil {
		return ""
	}
	col := sf.CatalogueColumns.Name
	page, err := tr.call(ctx, s, "read_rows", map[string]any{"table": t.Name, "limit": 1, "select": "id," + col,
		"filters": []any{map[string]any{"column": "id", "op": "eq", "value": row}}}, "")
	if err != nil {
		return ""
	}
	for _, x := range rowsOf(page) {
		if m, ok := x.(map[string]any); ok {
			if v, ok := m[col].(string); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return ""
}

// cataloguePhotoRow reads the request's catalogue row and the table its
// photos are in, writing the refusal itself.
func (s *Server) cataloguePhotoRow(w http.ResponseWriter, r *http.Request) (datatables.Table, string, int64, bool) {
	row, err := strconv.ParseInt(chi.URLParam(r, "row"), 10, 64)
	if err != nil || row < 1 {
		s.fail(w, r, pgx.ErrNoRows)
		return datatables.Table{}, "", 0, false
	}
	var sf storefront.Storefront
	var table datatables.Table
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		if sf, err = storefront.Get(r.Context(), tx, principalFrom(r.Context()).TenantID); err != nil {
			return storefrontErr(err)
		}
		if sf.CatalogueTable == nil || sf.CatalogueColumns.Photo == "" {
			return fmt.Errorf("%w: the catalogue has no photo column", errBadRequest)
		}
		table, err = datatables.GetTable(r.Context(), tx, *sf.CatalogueTable)
		return err
	}); err != nil {
		s.fail(w, r, err)
		return datatables.Table{}, "", 0, false
	}
	return table, sf.CatalogueColumns.Photo, row, true
}

// removeStorefrontItemPhoto answers DELETE /v1/storefront/catalogue/rows/{row}/photo?media=<id>.
func (s *Server) removeStorefrontItemPhoto(w http.ResponseWriter, r *http.Request) {
	table, col, row, ok := s.cataloguePhotoRow(w, r)
	if ok && s.dropPhoto(w, r, principalFrom(r.Context()).TenantID, table, row, col) {
		s.catalogueItemChanged(r, "storefront.item_photo_remove", table, row)
		w.WriteHeader(http.StatusNoContent)
	}
}

// mainStorefrontItemPhoto answers PUT /v1/storefront/catalogue/rows/{row}/photo/main?media=<id>.
func (s *Server) mainStorefrontItemPhoto(w http.ResponseWriter, r *http.Request) {
	table, col, row, ok := s.cataloguePhotoRow(w, r)
	if ok && s.firstPhoto(w, r, principalFrom(r.Context()).TenantID, table, row, col) {
		s.catalogueItemChanged(r, "storefront.item_photo_main", table, row)
		w.WriteHeader(http.StatusNoContent)
	}
}

// setStorefrontItemPhoto stores an image and writes its id into the
// catalogue row's photo column: the way an owner adds a product photo.
// With ?add=1 the image joins the row's other photos (its gallery).
func (s *Server) setStorefrontItemPhoto(w http.ResponseWriter, r *http.Request) {
	table, col, row, ok := s.cataloguePhotoRow(w, r)
	if !ok {
		return
	}
	tenant := principalFrom(r.Context()).TenantID
	if s.photoFull(w, r, tenant, table, row, col) {
		return
	}
	m, err := s.storeStorefrontImage(r)
	if err != nil {
		s.failImage(w, r, err)
		return
	}
	if err := s.changePhotos(r.Context(), tenant, table, row, col, "storefront-photo:"+m.ID.String()+":"+strconv.FormatInt(row, 10), s.photoAdded(r, tenant, m.ID.String())); err != nil {
		s.failPhotos(w, r, err)
		return
	}
	s.catalogueItemChanged(r, "storefront.item_photo", table, row)
	writeJSON(w, http.StatusOK, m)
}

// storefrontQR is the page's address (its own domain, else the preview
// address) as a QR code, SVG by default or PNG.
func (s *Server) storefrontQR(w http.ResponseWriter, r *http.Request) {
	var sf storefront.Storefront
	if err := s.tx(r, func(tx pgx.Tx) error {
		var err error
		sf, err = storefront.Get(r.Context(), tx, principalFrom(r.Context()).TenantID)
		return storefrontErr(err)
	}); err != nil {
		s.fail(w, r, err)
		return
	}
	u := s.storefrontOut(sf).URL
	if u == "" {
		s.fail(w, r, fmt.Errorf("%w: the public host has no preview domain (TASKIEM_PUBLIC_DOMAINS)", errConflict))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Query().Get("format") == "png" {
		png, err := storefront.QRPNG(u)
		if err != nil {
			s.fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(png)
		return
	}
	svg, err := storefront.QRSVG(u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = io.WriteString(w, svg)
}

// storefrontToLinks puts the business's links that share no price list on
// the list to mirror: they see its storefront, which has just been copied
// again (docs/spec/business-chat-tools.md §2). On its own transaction, so
// a link that cannot be read never undoes the storefront's copy; a failure
// is logged, and the next copy tries again.
// shopPricesToLinks writes at once the copies of the shop the linked
// buyers who see it have, where they differ (a price changed).
func (s *Server) shopPricesToLinks(ctx context.Context, tenant uuid.UUID) {
	var due []uuid.UUID
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		var err error
		due, err = links.StorefrontPricesChangedTx(ctx, tx, tenant)
		return err
	}); err != nil {
		s.Logger.Warn("links: putting storefront prices to mirror", "tenant", tenant, "err", err)
		return
	}
	s.mirrorPrices(ctx, tenant, due)
}

func (s *Server) storefrontToLinks(ctx context.Context, tenant uuid.UUID) {
	if err := db.InTenantTx(ctx, s.Store.Pool, []uuid.UUID{tenant}, func(tx pgx.Tx) error {
		return links.StorefrontChangedTx(ctx, tx, tenant)
	}); err != nil {
		s.Logger.Warn("links: putting storefront prices to mirror", "tenant", tenant, "err", err)
	}
}
