package middlewares

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Gin context keys injected by the JWT middleware
const (
	CtxUserIDKey       = "userID"
	CtxRoleKey         = "role"
	CtxResearcherIDKey = "researcherID"
)

// GetTokenClaims retrieves the claims injected by the JWT middleware.
func GetTokenClaims(ctx *gin.Context) (*domservices.TokenClaims, bool) {
	rawUserID, ok := ctx.Get(CtxUserIDKey)
	if !ok {
		return nil, false
	}
	userID, ok := rawUserID.(uuid.UUID)
	if !ok {
		return nil, false
	}

	claims := &domservices.TokenClaims{
		UserID: userID,
	}

	if rawRole, ok := ctx.Get(CtxRoleKey); ok {
		if role, ok := rawRole.(enums.RoleName); ok {
			claims.RoleName = role
		}
	}
	if rawResearcherID, ok := ctx.Get(CtxResearcherIDKey); ok {
		if researcherID, ok := rawResearcherID.(uuid.UUID); ok {
			claims.ResearcherID = &researcherID
		}
	}

	return claims, true
}

type AuthMiddleware struct {
	tokenService domservices.ITokenService
}

func NewAuthMiddleware(tokenService domservices.ITokenService) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: tokenService,
	}
}

// Handle validates the JWT in the Authorization header, aborts with a 401 on
// any failure and injects the token claims into the Gin context on success.
func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := extractBearerToken(ctx.GetHeader("Authorization"))
		if token == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, wrappers.NewErrorBaseResult[any]("missing or malformed Authorization header"))
			return
		}

		claims, err := m.tokenService.Parse(token)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, wrappers.NewErrorBaseResult[any]("invalid or expired token"))
			return
		}

		ctx.Set(CtxUserIDKey, claims.UserID)
		ctx.Set(CtxRoleKey, claims.RoleName)
		if claims.ResearcherID != nil {
			ctx.Set(CtxResearcherIDKey, *claims.ResearcherID)
		}

		ctx.Next()
	}
}

// RequireRole aborts with a 403 Forbidden when the authenticated user role
// does not match the required role. Must be chained after Handle().
func (m *AuthMiddleware) RequireRole(requiredRole enums.RoleName) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, ok := ctx.Get(CtxRoleKey)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, wrappers.NewErrorBaseResult[any]("unauthenticated request"))
			return
		}
		if role.(enums.RoleName) != requiredRole {
			ctx.AbortWithStatusJSON(http.StatusForbidden, wrappers.NewErrorBaseResult[any]("insufficient permissions to perform this action"))
			return
		}

		ctx.Next()
	}
}

func extractBearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
