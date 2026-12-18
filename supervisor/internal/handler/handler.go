package handler

import (
	"context"
	"errors"
	"fmt"

	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent/server"
	"github.com/google/uuid"
)

type Handler struct {
	db *ent.Client
}

func New(db *ent.Client) *Handler {
	return &Handler{db: db,}
}

func (h *Handler) GetServers(ctx context.Context) ([]api.ServerInfo, error) {
	servers, err := h.db.Server.Query().All(ctx)

	if err != nil {
		return nil, err
	}

	result := make([]api.ServerInfo, 0, len(servers))

	for _, server := range servers {
		result = append(result, api.ServerInfo{
			ID: server.ID.String(),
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

	if _, err := rand.Read(b); err != nil{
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
		ID: s.ID,
		Name: s.Name,
		PlaintextKey: key,
	}, nil
}

func (h *Handler) DeleteServer(
	ctx context.Context,
	params api.DeleteServerParams,
) (api.DeleteServerRes, error) {
	// s := h.db.Server.DeleteOneID(params.ID).Where()

	return nil, errors.New("not implemented")
}

func (h *Handler) GetCurrentUser(
	ctx context.Context,
) (api.GetCurrentUserRes, error) {
	return nil, errors.New("not implemented")
}

func (h *Handler) GetServer(
	ctx context.Context,
	params api.GetServerParams,
) (api.GetServerRes, error) {
	id, err := uuid.Parse(params.ID)

	if err != nil {
		return nil, errors.New("Could not parse ID")
	}

	s, err := h.db.Server.Query().Where(server.IDEQ(id)).All(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, fmt.Errorf("server not found: %w", err)
		}
		return nil, fmt.Errorf("database failure: %w", err)
	}

	return &api.CreateServerResponse{
		ID: s.ID,
		Name: s.Name,
		// fix this, hashed id cannot be reported back for whatever reason
	}, nil
}

func (h *Handler) PatchServer(
	ctx context.Context,
	req *api.ServerPatch,
	params api.PatchServerParams,
) (*api.ServerInfo, error) {
	return nil, errors.New("not implemented")
}