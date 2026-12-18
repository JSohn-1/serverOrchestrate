package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent/enttest"
	_ "github.com/mattn/go-sqlite3"
)

func newTestHandler(t *testing.T) (*Handler, *ent.Client) {
	t.Helper()

	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "test.db")) + "?_fk=1"
	client := enttest.Open(t, "sqlite3", dsn)
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})
	return New(client), client
}

func TestCreateServerStoresHashAndDoesNotExposeKeyAgain(t *testing.T) {
	h, db := newTestHandler(t)
	ctx := context.Background()

	created, err := h.CreateServer(ctx, &api.CreateServerRequest{Name: "test server"})
	if err != nil {
		t.Fatalf("CreateServer() error = %v", err)
	}
	if !strings.HasPrefix(created.PlaintextKey, "so_live_") {
		t.Fatalf("created key %q does not have the expected prefix", created.PlaintextKey)
	}
	createJSON, err := json.Marshal(created)
	if err != nil {
		t.Fatalf("marshal create response: %v", err)
	}
	if !strings.Contains(string(createJSON), `"plaintext_key":"`+created.PlaintextKey+`"`) {
		t.Fatalf("create response omitted plaintext key: %s", createJSON)
	}

	sum := sha256.Sum256([]byte(created.PlaintextKey))
	wantHash := hex.EncodeToString(sum[:])
	stored, err := db.Server.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("load created server: %v", err)
	}
	if stored.HashedAPIKey != wantHash {
		t.Fatalf("stored hash = %q, want %q", stored.HashedAPIKey, wantHash)
	}

	servers, err := h.GetServers(ctx)
	if err != nil {
		t.Fatalf("GetServers() error = %v", err)
	}
	if len(servers) != 1 || servers[0].ID != created.ID.String() || servers[0].Name != created.Name {
		t.Fatalf("GetServers() = %#v", servers)
	}
	listJSON, err := json.Marshal(servers)
	if err != nil {
		t.Fatalf("marshal server list: %v", err)
	}
	if strings.Contains(string(listJSON), "hashed_api_key") || strings.Contains(string(listJSON), created.PlaintextKey) {
		t.Fatalf("server list exposes API key material: %s", listJSON)
	}

	got, err := h.GetServer(ctx, api.GetServerParams{ID: created.ID.String()})
	if err != nil {
		t.Fatalf("GetServer() error = %v", err)
	}
	info, ok := got.(*api.ServerInfo)
	if !ok {
		t.Fatalf("GetServer() response type = %T, want *api.ServerInfo", got)
	}
	infoJSON, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("marshal server info: %v", err)
	}
	if strings.Contains(string(infoJSON), "hashed_api_key") || strings.Contains(string(infoJSON), created.PlaintextKey) {
		t.Fatalf("server info exposes API key material: %s", infoJSON)
	}
}

func TestPatchAndDeleteServer(t *testing.T) {
	h, db := newTestHandler(t)
	ctx := context.Background()
	server, err := db.Server.Create().
		SetName("before").
		SetHashedAPIKey("test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create test server: %v", err)
	}
	params := api.PatchServerParams{ID: server.ID.String()}

	patch := &api.ServerPatch{}
	patch.Name.SetTo("after")
	updated, err := h.PatchServer(ctx, patch, params)
	if err != nil {
		t.Fatalf("PatchServer() error = %v", err)
	}
	updatedInfo, ok := updated.(*api.ServerInfo)
	if !ok || updatedInfo.Name != "after" {
		t.Fatalf("PatchServer() = %#v, want server info named after", updated)
	}

	unchanged, err := h.PatchServer(ctx, &api.ServerPatch{}, params)
	if err != nil {
		t.Fatalf("empty PatchServer() error = %v", err)
	}
	unchangedInfo, ok := unchanged.(*api.ServerInfo)
	if !ok || unchangedInfo.Name != "after" {
		t.Fatalf("empty PatchServer() = %#v, want current server info", unchanged)
	}

	invalid, err := h.PatchServer(ctx, patch, api.PatchServerParams{ID: "not-a-uuid"})
	if err != nil {
		t.Fatalf("invalid-ID PatchServer() error = %v", err)
	}
	if _, ok := invalid.(*api.PatchServerBadRequest); !ok {
		t.Fatalf("invalid-ID PatchServer() response type = %T, want *api.PatchServerBadRequest", invalid)
	}

	deleted, err := h.DeleteServer(ctx, api.DeleteServerParams{ID: server.ID.String()})
	if err != nil {
		t.Fatalf("DeleteServer() error = %v", err)
	}
	if _, ok := deleted.(*api.DeleteServerNoContent); !ok {
		t.Fatalf("DeleteServer() response type = %T, want *api.DeleteServerNoContent", deleted)
	}

	missing, err := h.GetServer(ctx, api.GetServerParams{ID: server.ID.String()})
	if err != nil {
		t.Fatalf("GetServer() after delete error = %v", err)
	}
	if _, ok := missing.(*api.GetServerNotFound); !ok {
		t.Fatalf("GetServer() after delete response type = %T, want *api.GetServerNotFound", missing)
	}

	badID, err := h.GetServer(ctx, api.GetServerParams{ID: "not-a-uuid"})
	if err != nil {
		t.Fatalf("invalid-ID GetServer() error = %v", err)
	}
	if _, ok := badID.(*api.GetServerBadRequest); !ok {
		t.Fatalf("invalid-ID GetServer() response type = %T, want *api.GetServerBadRequest", badID)
	}

	deletedAgain, err := h.DeleteServer(ctx, api.DeleteServerParams{ID: server.ID.String()})
	if err != nil {
		t.Fatalf("DeleteServer() for missing server error = %v", err)
	}
	if _, ok := deletedAgain.(*api.DeleteServerNotFound); !ok {
		t.Fatalf("DeleteServer() for missing server response type = %T, want *api.DeleteServerNotFound", deletedAgain)
	}

	invalidDelete, err := h.DeleteServer(ctx, api.DeleteServerParams{ID: "not-a-uuid"})
	if err != nil {
		t.Fatalf("invalid-ID DeleteServer() error = %v", err)
	}
	if _, ok := invalidDelete.(*api.DeleteServerBadRequest); !ok {
		t.Fatalf("invalid-ID DeleteServer() response type = %T, want *api.DeleteServerBadRequest", invalidDelete)
	}
}

func TestGetCurrentUserWithoutIdentity(t *testing.T) {
	h := New(nil)
	response, err := h.GetCurrentUser(context.Background())
	if err != nil {
		t.Fatalf("GetCurrentUser() error = %v", err)
	}
	if got, ok := response.(*api.Error); !ok || got.Message != "authentication required" {
		t.Fatalf("GetCurrentUser() = %#v, want authentication error", response)
	}
}
