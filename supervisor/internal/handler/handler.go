package handler

import (
	"context"
	"fmt"

	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent/server"
	"github.com/JSohn-1/serverOrchestrate/supervisor/internal/security"
	"github.com/google/uuid"
)

type Handler struct {
	db *ent.Client
}

func New(db *ent.Client) *Handler {
	return &Handler{db: db}
}

func (h *Handler) GetServers(ctx context.Context) ([]api.ServerInfo, error) {
	servers, err := h.db.Server.Query().All(ctx)

	if err != nil {
		return nil, err
	}

	result := make([]api.ServerInfo, 0, len(servers))

	for _, server := range servers {
		result = append(result, api.ServerInfo{
			ID:   server.ID.String(),
			Name: server.Name,
		})
	}

	return result, nil
}

func (h *Handler) CreateServer(
	ctx context.Context,
	req *api.CreateServerRequest,
) (*api.CreateServerResponse, error) {
	// Create API Key
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return nil, err
	}

	key := "so_live_" + base64.RawURLEncoding.EncodeToString(b)

	sum := sha256.Sum256([]byte(key))
	hash := hex.EncodeToString(sum[:])

	s, err := h.db.Server.Create().
		SetName(req.Name).
		SetHashedAPIKey(hash).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return &api.CreateServerResponse{
		ID:           s.ID,
		Name:         s.Name,
		PlaintextKey: key,
	}, nil
}

func (h *Handler) DeleteServer(
	ctx context.Context,
	params api.DeleteServerParams,
) (api.DeleteServerRes, error) {
	id, err := uuid.Parse(params.ID)
	if err != nil {
		return &api.DeleteServerBadRequest{Message: "invalid server ID"}, nil
	}

	err = h.db.Server.DeleteOneID(id).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return &api.DeleteServerNotFound{Message: "server not found"}, nil
		}
		return nil, fmt.Errorf("delete server: %w", err)
	}
	return &api.DeleteServerNoContent{}, nil
}

func (h *Handler) GetCurrentUser(
	ctx context.Context,
) (api.GetCurrentUserRes, error) {
	identity, ok := security.IdentityFromContext(ctx)
	if !ok {
		return &api.Error{Message: "authentication required"}, nil
	}
	return identity, nil
}

func (h *Handler) GetServer(
	ctx context.Context,
	params api.GetServerParams,
) (api.GetServerRes, error) {
	id, err := uuid.Parse(params.ID)

	if err != nil {
		return &api.GetServerBadRequest{Message: "invalid server ID"}, nil
	}

	s, err := h.db.Server.Query().Where(server.IDEQ(id)).Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return &api.GetServerNotFound{Message: "server not found"}, nil
		}
		return nil, fmt.Errorf("database failure: %w", err)
	}

	return &api.ServerInfo{
		ID:   s.ID.String(),
		Name: s.Name,
	}, nil
}

func (h *Handler) PatchServer(
	ctx context.Context,
	req *api.ServerPatch,
	params api.PatchServerParams,
) (api.PatchServerRes, error) {
	id, err := uuid.Parse(params.ID)
	if err != nil {
		return &api.PatchServerBadRequest{Message: "invalid server ID"}, nil
	}
	if req == nil {
		return &api.PatchServerBadRequest{Message: "patch body is required"}, nil
	}

	var s *ent.Server
	if req.Name.IsSet() {
		if req.Name.Value == "" {
			return &api.PatchServerBadRequest{Message: "name cannot be empty"}, nil
		}
		s, err = h.db.Server.UpdateOneID(id).SetName(req.Name.Value).Save(ctx)
	} else {
		s, err = h.db.Server.Query().Where(server.IDEQ(id)).Only(ctx)
	}
	if err != nil {
		if ent.IsNotFound(err) {
			return &api.PatchServerNotFound{Message: "server not found"}, nil
		}
		return nil, fmt.Errorf("update server: %w", err)
	}

	return &api.ServerInfo{
		ID:   s.ID.String(),
		Name: s.Name,
	}, nil
}
