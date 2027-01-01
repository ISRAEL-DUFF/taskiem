package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/bizapps"
	"github.com/israel-duff/taskiem/engine/gitprovider"
)

// The business's app in Git (docs/spec/business-apps.md §9.6, docs/git.md):
// one file, app.json, beside the workflows. A push writes the draft; a
// person still publishes it, for a new address or PIN key is confirmed by
// someone with a passkey, and Taskiem looks at some changes first. In the
// file a command names its workflow by the workflow's own id (wf_book),
// which is the same in every business; Taskiem's number for it works too.

const appFile = "app.json"

// gitAppDoc reads app.json with each workflow named as Taskiem keeps it.
// find gives a workflow's number by its id; uuid.Nil when there is none.
func gitAppDoc(raw []byte, find func(key string) (uuid.UUID, error)) (*bizapps.Document, error) {
	d, err := bizapps.Parse(raw)
	if err != nil {
		return nil, errors.New(strings.TrimPrefix(err.Error(), "bizapps: "))
	}
	d.App = bizapps.Version
	for i := range d.Commands {
		c := &d.Commands[i]
		if c.Workflow == "" {
			continue
		}
		if _, err := uuid.Parse(c.Workflow); err == nil {
			continue
		}
		id, err := find(c.Workflow)
		if err != nil {
			return nil, err
		}
		if id == uuid.Nil {
			return nil, fmt.Errorf("%s: no workflow has the id %s, here or in Taskiem", c.Name, c.Workflow)
		}
		c.Workflow = id.String()
	}
	if p := d.Problems(); len(p) > 0 {
		return nil, errors.New(p[0].Path + ": " + p[0].Message)
	}
	return d, nil
}

func workflowByKey(ctx context.Context, tx pgx.Tx, key string) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, `SELECT w.id FROM workflows w WHERE `+latestKey+` = $1 ORDER BY w.created_at LIMIT 1`, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

// saveGitApp writes the draft a push brings; its number, and whether it
// changed.
func saveGitApp(ctx context.Context, tx pgx.Tx, tenant uuid.UUID, raw []byte, path, actor string) (rev int, changed bool, err error) {
	d, err := gitAppDoc(raw, func(key string) (uuid.UUID, error) { return workflowByKey(ctx, tx, key) })
	if err != nil {
		return 0, false, fmt.Errorf("%s: %w", path, err)
	}
	a, err := loadBusinessApp(ctx, tx, tenant, true)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
	case err != nil:
		return 0, false, err
	case a.Status == "closed":
		return a.Rev, false, nil // for good: what is in the file no longer matters, and the workflows still deploy
	default:
		if was, err := bizapps.Parse(a.Draft); err == nil && sameApp(was, d) {
			_, err := tx.Exec(ctx, `UPDATE business_apps SET git_path = $2 WHERE tenant_id = $1`, tenant, path)
			return a.Rev, false, err
		}
	}
	doc, _ := json.Marshal(d)
	err = tx.QueryRow(ctx, `INSERT INTO business_apps (tenant_id, draft, updated_by, git_path) VALUES ($1, $2, $3, $4) ON CONFLICT (tenant_id) DO UPDATE
		SET draft = $2, draft_rev = business_apps.draft_rev + 1, updated_at = now(), updated_by = $3, git_path = $4 RETURNING draft_rev`, tenant, doc, actor, path).Scan(&rev)
	return rev, true, err
}

// appInGit is the file and repository a push writes the app from; empty
// when it is written here.
func appInGit(ctx context.Context, tx pgx.Tx, tenant uuid.UUID) (path, repo string, err error) {
	err = tx.QueryRow(ctx, `SELECT a.git_path, c.repo FROM business_apps a JOIN git_connections c ON c.tenant_id = a.tenant_id AND c.mode = 'git_led' AND c.environment = 'prod'
		WHERE a.tenant_id = $1 AND a.git_path IS NOT NULL`, tenant).Scan(&path, &repo)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", nil
	}
	return path, repo, err
}

// proposeAppToGit opens a request with app.json for a version everyone has
// now (published, approved, given to all or gone back to), in each
// repository that follows Taskiem: what is there is what answers people.
func (s *Server) proposeAppToGit(ctx context.Context, tenant uuid.UUID, version int, d *bizapps.Document, actor string) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	var conns []gitConnection
	written := *d
	written.Commands = append([]bizapps.Command(nil), d.Commands...)
	if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT `+gitColumns+` FROM git_connections WHERE mode = 'platform_led' ORDER BY environment`)
		if err != nil {
			return err
		}
		if conns, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (gitConnection, error) { return scanGit(row) }); err != nil {
			return err
		}
		for i := range written.Commands {
			c := &written.Commands[i]
			if c.Workflow == "" || len(conns) == 0 {
				continue
			}
			var key string
			if err := tx.QueryRow(ctx, `SELECT `+latestKey+` FROM workflows w WHERE w.id::text = $1`, c.Workflow).Scan(&key); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return err
			}
			if key != "" {
				c.Workflow = key
			}
		}
		return nil
	}); err != nil {
		s.Logger.Warn("git: the app's version could not be proposed", "tenant", tenant, "err", err)
		return
	}
	doc, _ := json.MarshalIndent(&written, "", "  ")
	for _, c := range conns {
		file := c.Path + "/" + appFile
		prov, err := s.provider(ctx, tenant, c)
		var u string
		if err == nil {
			u, err = prov.Propose(ctx, fmt.Sprintf("taskiem/app-v%d", version), fmt.Sprintf("/%s v%d is live", d.Handle, version),
				fmt.Sprintf("Live in Taskiem for everyone, by %s.\n\n- App: /%s\n- Version: %d\n\nTaskiem is the source of truth for this environment (platform-led); merging records the change in Git.", actor, d.Handle, version),
				[]gitprovider.File{{Path: file, Content: append(doc, '\n')}})
		}
		if err != nil {
			s.Logger.Warn("git: the app's version could not be proposed", "tenant", tenant, "environment", c.Environment, "err", err)
			continue
		}
		if err := s.tenantTx(ctx, tenant, func(tx pgx.Tx) error {
			return auditSystem(ctx, tx, tenant, "git:"+c.Environment, "git.propose", fmt.Sprintf("app/%d", version), map[string]any{"url": u, "repo": c.Repo, "path": file})
		}); err != nil {
			s.Logger.Warn("git: writing down a proposal", "err", err)
		}
	}
}
