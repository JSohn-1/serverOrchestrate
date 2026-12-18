package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent/enttest"
	_ "github.com/mattn/go-sqlite3"
)

func TestHandleAgentAuthAddsServerIdentityToContext(t *testing.T) {
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "test.db")) + "?_fk=1"
	db := enttest.Open(t, "sqlite3", dsn)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	const apiKey = "so_live_test-key"
	sum := sha256.Sum256([]byte(apiKey))
	serverEntity, err := db.Server.Create().
		SetName("agent server").
		SetHashedAPIKey(hex.EncodeToString(sum[:])).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create test server: %v", err)
	}

	handler := &Handler{db: db}
	ctx, err := handler.HandleAgentAuth(
		context.Background(),
		api.GetCurrentUserOperation,
		api.AgentAuth{APIKey: apiKey},
	)
	if err != nil {
		t.Fatalf("HandleAgentAuth() error = %v", err)
	}
	identity, ok := IdentityFromContext(ctx)
	if !ok {
		t.Fatal("IdentityFromContext() found no identity")
	}
	if identity.Type != api.IdentityTypeAgent || identity.ID != serverEntity.ID.String() {
		t.Fatalf("identity = %#v, want agent identity for %s", identity, serverEntity.ID)
	}
	if serverID, ok := identity.ServerId.Get(); !ok || serverID != serverEntity.ID.String() {
		t.Fatalf("identity serverId = %q, set = %t", serverID, ok)
	}

	_, err = handler.HandleAgentAuth(
		context.Background(),
		api.GetCurrentUserOperation,
		api.AgentAuth{APIKey: "invalid"},
	)
	if err == nil {
		t.Fatal("HandleAgentAuth() accepted an invalid API key")
	}
}
