package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent/server"
)


type Handler struct {
	db *ent.Client
}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) HandleOAuth2(
	ctx context.Context,
	operationName api.OperationName,
	t api.OAuth2,
) (context.Context, error) {
	tokenString := t.Token

	claims, err := h.tokenVerifier();
	
	if err != nil {
		return err
	}

	return claims;
}

func (h *Handler) HandleAgentAuth(
	ctx context.Context,
	operationName api.OperationName,
	t api.AgentAuth,
) (context.Context, error) {
	sum := sha256.Sum256([]byte(t.APIKey))
	hash := hex.EncodeToString(sum[:])

	server, err := h.db.Server.
        Query().
        Where(server.HashedAPIKeyEQ(hash)).
        Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return ctx, fmt.Errorf("invalid API key")
		}
		return ctx, fmt.Errorf("database error: %w", err)
	}
	
	ctx = context.WithValue(ctx, "authenticated_server", server)
	return ctx, nil
}