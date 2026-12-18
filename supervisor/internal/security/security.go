package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/JSohn-1/serverOrchestrate/supervisor/api"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent"
	"github.com/JSohn-1/serverOrchestrate/supervisor/ent/server"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization"
	"github.com/zitadel/zitadel-go/v3/pkg/authorization/oauth"
	zitadelpkg "github.com/zitadel/zitadel-go/v3/pkg/zitadel"
)

type Handler struct {
	db         *ent.Client
	authorizer *authorization.Authorizer[*oauth.IntrospectionContext]
}

type contextKey string

const authenticatedIdentityContextKey contextKey = "authenticated_identity"
const authenticatedServerContextKey contextKey = "authenticated_server"

func New(ctx context.Context, db *ent.Client) (*Handler, error) {
	issuer := strings.TrimRight(strings.TrimSpace(os.Getenv("ZITADEL_ISSUER")), "/")
	audience := strings.TrimSpace(os.Getenv("ZITADEL_AUDIENCE"))
	if issuer == "" {
		return nil, fmt.Errorf("ZITADEL_ISSUER is not configured")
	}
	if audience == "" {
		return nil, fmt.Errorf("ZITADEL_AUDIENCE is not configured")
	}

	issuerURL, err := url.Parse(issuer)
	if err != nil || issuerURL.Host == "" {
		return nil, fmt.Errorf("invalid ZITADEL_ISSUER: %q", issuer)
	}

	zitadelInstance := zitadelpkg.New(issuerURL.Host)
	authorizer, err := authorization.New(
		ctx,
		zitadelInstance,
		oauth.DefaultJWTAuthorization(audience),
	)
	if err != nil {
		return nil, fmt.Errorf("initialize Zitadel authorization: %w", err)
	}

	return &Handler{
		db:         db,
		authorizer: authorizer,
	}, nil
}

func (h *Handler) HandleOAuth2(
	ctx context.Context,
	operationName api.OperationName,
	t api.OAuth2,
) (context.Context, error) {
	authContext, err := h.authorizer.CheckAuthorization(ctx, "Bearer "+t.Token)
	if err != nil {
		return ctx, fmt.Errorf("invalid OAuth2 access token: %w", err)
	}

	username, _ := authContext.Claims["preferred_username"].(string)
	if username == "" {
		username, _ = authContext.Claims["email"].(string)
	}
	identity := &api.Identity{
		Type: api.IdentityTypeUser,
		ID:   authContext.UserID(),
	}
	if username != "" {
		identity.Username.SetTo(username)
	}
	return context.WithValue(ctx, authenticatedIdentityContextKey, identity), nil
}

func (h *Handler) HandleAgentAuth(
	ctx context.Context,
	operationName api.OperationName,
	t api.AgentAuth,
) (context.Context, error) {
	if h.db == nil {
		return ctx, fmt.Errorf("database is not configured")
	}

	sum := sha256.Sum256([]byte(t.APIKey))
	hash := hex.EncodeToString(sum[:])

	authenticatedServer, err := h.db.Server.
		Query().
		Where(server.HashedAPIKeyEQ(hash)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return ctx, fmt.Errorf("invalid API key")
		}
		return ctx, fmt.Errorf("database error: %w", err)
	}

	identity := &api.Identity{
		Type: api.IdentityTypeAgent,
		ID:   authenticatedServer.ID.String(),
	}
	identity.ServerId.SetTo(authenticatedServer.ID.String())
	ctx = context.WithValue(ctx, authenticatedIdentityContextKey, identity)
	return context.WithValue(ctx, authenticatedServerContextKey, authenticatedServer), nil
}
