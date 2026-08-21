package security

import (
	"context"
	"fmt"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
)


type Handler struct {}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) HandleOAuth2(
	ctx context.Context,
	operationName api.OperationName,
	t api.OAuth2,
) (context.Context, error) {
	// TODO: Validate OAuth2 access token.
	fmt.Println("OAuth used")
	return ctx, fmt.Errorf("OAuth2 authentication not implemented")
}

func (h *Handler) HandleAgentAuth(
	ctx context.Context,
	operationName api.OperationName,
	t api.AgentAuth,
) (context.Context, error) {
	// TODO: Validate API key.
	fmt.Println("API auth used")
	return ctx, fmt.Errorf("agent authentication not implemented")
}