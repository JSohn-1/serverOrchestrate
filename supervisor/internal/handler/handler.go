package handler

import (
	"context"
	"errors"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent"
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
	return nil, errors.New("not implemented")
}

func (h *Handler) DeleteServer(
	ctx context.Context,
	params api.DeleteServerParams,
) (api.DeleteServerRes, error) {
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
	return nil, errors.New("not implemented")
}

func (h *Handler) PatchServer(
	ctx context.Context,
	req *api.ServerPatch,
	params api.PatchServerParams,
) (*api.ServerInfo, error) {
	return nil, errors.New("not implemented")
}