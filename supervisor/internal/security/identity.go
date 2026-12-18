package security

import (
	"context"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
)

func IdentityFromContext(ctx context.Context) (*api.Identity, bool) {
	identity, ok := ctx.Value(authenticatedIdentityContextKey).(*api.Identity)
	return identity, ok
}
