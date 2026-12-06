package users

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"testing"
	"time"

	"github.com/FacileStudio/porte"
	"github.com/FacileStudio/porte/kit"
	"github.com/FacileStudio/porte/session"
	"github.com/FacileStudio/tronc/errors"
)

type memSessionStore struct {
	nextID   int64
	sessions map[int64]porte.Session
}

func newMemSessionStore() *memSessionStore {
	return &memSessionStore{sessions: make(map[int64]porte.Session)}
}

func (m *memSessionStore) Create(_ context.Context, s porte.Session) (porte.Session, error) {
	m.nextID++
	s.ID = m.nextID
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	m.sessions[s.ID] = s
	return s, nil
}

func (m *memSessionStore) Find(_ context.Context, tokenHash string) (porte.Session, error) {
	for _, s := range m.sessions {
		if s.TokenHash == tokenHash {
			return s, nil
		}
	}
	return porte.Session{}, porte.ErrNotFound
}

func (m *memSessionStore) Touch(_ context.Context, tokenHash string, at time.Time) error {
	for id, s := range m.sessions {
		if s.TokenHash == tokenHash {
			s.LastUsedAt = at
			m.sessions[id] = s
			return nil
		}
	}
	return porte.ErrNotFound
}

func (m *memSessionStore) Delete(_ context.Context, tokenHash string) error {
	for id, s := range m.sessions {
		if s.TokenHash == tokenHash {
			delete(m.sessions, id)
			return nil
		}
	}
	return nil
}

func (m *memSessionStore) DeleteByUser(_ context.Context, userID int64) (int64, error) {
	var n int64
	for id, s := range m.sessions {
		if s.UserID == userID {
			delete(m.sessions, id)
			n++
		}
	}
	return n, nil
}

func (m *memSessionStore) DeleteLogins(_ context.Context, userID, except int64) (int64, error) {
	var n int64
	for id, s := range m.sessions {
		if s.UserID == userID && s.Label == "" && s.ID != except {
			delete(m.sessions, id)
			n++
		}
	}
	return n, nil
}

func (m *memSessionStore) ListByUser(_ context.Context, userID int64) ([]porte.Session, error) {
	var out []porte.Session
	for _, s := range m.sessions {
		if s.UserID == userID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memSessionStore) DeleteByID(_ context.Context, userID, sessionID int64) error {
	s, ok := m.sessions[sessionID]
	if !ok || s.UserID != userID {
		return porte.ErrNotFound
	}
	delete(m.sessions, sessionID)
	return nil
}

func (m *memSessionStore) DeleteExpired(_ context.Context, now time.Time) (int64, error) {
	var n int64
	for id, s := range m.sessions {
		if s.Expired(now) {
			delete(m.sessions, id)
			n++
		}
	}
	return n, nil
}

type fakeAuth struct {
	manager *session.Manager
	store   *memSessionStore
}

func newFakeAuth(t *testing.T) *fakeAuth {
	t.Helper()
	store := newMemSessionStore()
	manager, err := session.New(porte.Config{}, session.Deps{Sessions: store})
	if err != nil {
		t.Fatalf("session.New: %v", err)
	}
	return &fakeAuth{
		manager: manager,
		store:   store,
	}
}

func (a *fakeAuth) Issue(ctx context.Context, userID int64, label string) (string, porte.Session, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", porte.Session{}, err
	}
	raw := "ag_" + hex.EncodeToString(buf[:])
	created, err := a.store.Create(ctx, porte.Session{
		TokenHash: hex.EncodeToString(buf[:]),
		UserID:    userID,
		Label:     label,
	})
	return raw, created, err
}

func (a *fakeAuth) Sessions() *session.Manager {
	return a.manager
}

func TestMultipleApiTokensPerUser(t *testing.T) {
	ctx := context.Background()
	auth := newFakeAuth(t)
	service := NewService(nil, auth)

	// Seed an unlabelled browser session for user 42; it must not appear as an API token
	// and must not be revocable via the API token endpoint.
	browserSession, err := auth.store.Create(ctx, porte.Session{
		TokenHash: "browser-hash",
		UserID:    42,
		Label:     "",
	})
	if err != nil {
		t.Fatalf("seed browser session: %v", err)
	}

	userCtx := kit.WithIdentity(ctx, kit.Identity{UserID: 42})

	first, err := service.controller.createApiToken(userCtx, &CreateApiTokenRequest{Name: "iPhone"})
	if err != nil {
		t.Fatalf("create first token: %v", err)
	}
	second, err := service.controller.createApiToken(userCtx, &CreateApiTokenRequest{Name: "Laptop"})
	if err != nil {
		t.Fatalf("create second token: %v", err)
	}
	if first.ID == second.ID {
		t.Fatalf("expected distinct token IDs, got %q", first.ID)
	}

	listed, err := service.controller.listApiTokens(userCtx)
	if err != nil {
		t.Fatalf("list tokens: %v", err)
	}
	if len(listed.Tokens) != 2 {
		t.Fatalf("listed %d tokens, want 2", len(listed.Tokens))
	}

	// Revoking the first token leaves the second intact.
	if err := service.controller.deleteApiToken(userCtx, first.ID); err != nil {
		t.Fatalf("delete first token: %v", err)
	}
	listed, err = service.controller.listApiTokens(userCtx)
	if err != nil {
		t.Fatalf("list tokens after delete: %v", err)
	}
	if len(listed.Tokens) != 1 || listed.Tokens[0].ID != second.ID {
		t.Fatalf("remaining tokens = %+v, want only %q", listed.Tokens, second.ID)
	}

	// Browser session cannot be revoked through deleteApiToken.
	err = service.controller.deleteApiToken(userCtx, "1")
	if err == nil || errors.Status(err) != http.StatusNotFound {
		t.Fatalf("deleting browser session %d err = %v, want 404", browserSession.ID, err)
	}

	// Another user's token cannot be revoked.
	otherCtx := kit.WithIdentity(ctx, kit.Identity{UserID: 99})
	err = service.controller.deleteApiToken(otherCtx, second.ID)
	if err == nil || errors.Status(err) != http.StatusNotFound {
		t.Fatalf("cross-user delete err = %v, want 404", err)
	}

	// Non-numeric ID returns 400.
	err = service.controller.deleteApiToken(userCtx, "not-an-id")
	if err == nil || errors.Status(err) != http.StatusBadRequest {
		t.Fatalf("invalid id delete err = %v, want 400", err)
	}
}
