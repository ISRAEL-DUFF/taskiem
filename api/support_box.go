package api

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/israel-duff/taskiem/engine/peoplesafety"
)

// What is written in support cases and staff's notes is sealed before it is
// kept (docs/operator-console.md#support-cases): the privacy notice says
// messages are. One key holds a month of it, itself sealed by the
// platform's KMS root key, and is opened once for each server.

func supportPurpose(id uuid.UUID) string { return "support:" + id.String() }

// supportBoxes are the keys this server has opened.
type supportBoxes struct {
	mu   sync.Mutex
	open map[uuid.UUID]peoplesafety.Box
}

// supportBox is the key with an id, or, with none, the one to seal with
// now, which is made when the last one is a month old.
func (s *Server) supportBox(ctx context.Context, id uuid.UUID) (uuid.UUID, peoplesafety.Box, error) {
	if s.Vault == nil {
		return id, peoplesafety.Box{}, peoplesafety.ErrNoKMS
	}
	b := &s.supportKeys
	b.mu.Lock()
	defer b.mu.Unlock()
	if box, ok := b.open[id]; ok {
		return id, box, nil
	}
	var want *uuid.UUID
	if id != uuid.Nil {
		want = &id
	}
	var sealed, kms string
	err := s.Store.Pool.QueryRow(ctx, `SELECT id, box_key, kms_key FROM taskiem_support_box($1)`, want).Scan(&id, &sealed, &kms)
	if box, ok := b.open[id]; ok && err == nil {
		return id, box, nil
	}
	var box peoplesafety.Box
	switch {
	case errors.Is(err, pgx.ErrNoRows) && want == nil:
		id = uuid.New()
		if box, err = peoplesafety.NewBox(ctx, s.Vault, supportPurpose(id), id); err != nil {
			return id, box, err
		}
		if _, err = s.Store.Pool.Exec(ctx, `SELECT taskiem_support_box_add($1, $2, $3)`, id, box.Sealed, box.KMSKey); err != nil {
			return id, box, err
		}
	case err != nil:
		return id, box, err
	default:
		if box, err = peoplesafety.OpenBox(ctx, s.Vault, supportPurpose(id), id, sealed, kms); err != nil {
			return id, box, err
		}
	}
	if b.open == nil {
		b.open = map[uuid.UUID]peoplesafety.Box{}
	}
	b.open[id] = box
	return id, box, nil
}

// caseHead is a case's sealed words: its subject, and where someone with no
// account wrote from.
type caseHead struct {
	Subject string `json:"subject"`
	Contact string `json:"contact,omitempty"`
}

// A case's head is bound to its ref, an entry and a note to their id.
func headRow(ref uuid.UUID) string { return "case:" + ref.String() }

func textRow(id uuid.UUID) string { return "text:" + id.String() }

// openSupportText opens one entry's or note's words.
func (s *Server) openSupportText(ctx context.Context, box, id uuid.UUID, sealed []byte) (string, error) {
	_, b, err := s.supportBox(ctx, box)
	if err != nil {
		return "", err
	}
	raw, err := b.Open(textRow(id), sealed)
	return string(raw), err
}

func (s *Server) openCaseHead(ctx context.Context, box, ref uuid.UUID, sealed []byte) (h caseHead, err error) {
	_, b, err := s.supportBox(ctx, box)
	if err != nil {
		return h, err
	}
	raw, err := b.Open(headRow(ref), sealed)
	if err != nil {
		return h, err
	}
	return h, json.Unmarshal(raw, &h)
}

// newCase is one to open.
type newCase struct {
	entry    uuid.UUID // its first message's id
	head     caseHead
	said     string
	about    string
	source   string
	person   *uuid.UUID
	tenant   *uuid.UUID
	due      time.Time
	by       string
	assignee *uuid.UUID
}

// openCaseTx seals a case and keeps it; the caller's scope says who may. It
// is not made when it is one sent twice, by its entry.
// The key is had before the transaction, with supportBox.
func openCaseTx(ctx context.Context, tx pgx.Tx, box uuid.UUID, b peoplesafety.Box, c newCase) (id int64, due time.Time, made bool, err error) {
	ref := uuid.New()
	raw, err := json.Marshal(c.head)
	if err != nil {
		return 0, due, false, err
	}
	head, err := b.Seal(headRow(ref), raw)
	if err != nil {
		return 0, due, false, err
	}
	said, err := b.Seal(textRow(c.entry), []byte(c.said))
	if err != nil {
		return 0, due, false, err
	}
	err = tx.QueryRow(ctx, `SELECT number, due, made FROM taskiem_support_open($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		ref, c.entry, box, head, said, c.about, c.source, c.person, c.tenant, c.due, c.by, c.assignee).Scan(&id, &due, &made)
	return id, due, made, err
}

// entryID is a message's id: the one its sender's device made, so that the
// same message sent twice is kept once, or a new one.
func entryID(client uuid.UUID) uuid.UUID {
	if client != uuid.Nil {
		return client
	}
	return uuid.Must(uuid.NewV7())
}

// sealSupport seals one text under a new id.
func (s *Server) sealSupport(ctx context.Context, text string) (id, box uuid.UUID, sealed []byte, err error) {
	id = entryID(uuid.Nil)
	box, sealed, err = s.sealSupportAs(ctx, id, text)
	return id, box, sealed, err
}

func (s *Server) sealSupportAs(ctx context.Context, id uuid.UUID, text string) (box uuid.UUID, sealed []byte, err error) {
	box, b, err := s.supportBox(ctx, uuid.Nil)
	if err == nil {
		sealed, err = b.Seal(textRow(id), []byte(text))
	}
	return box, sealed, err
}

// hexBytes is a bytea as jsonb has it.
type hexBytes []byte

func (h *hexBytes) UnmarshalJSON(raw []byte) error {
	var v *string
	if err := json.Unmarshal(raw, &v); err != nil || v == nil {
		return err
	}
	b, ok := strings.CutPrefix(*v, `\x`)
	if !ok {
		return fmt.Errorf("not a bytea")
	}
	out, err := hex.DecodeString(b)
	*h = out
	return err
}
