package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/marketsphere/backend/internal/models"
	"github.com/marketsphere/backend/internal/utils"
)

const (
	ContextUserIDKey = "auth_user_id"
	ContextEmailKey  = "auth_email"
	ContextRoleKey   = "auth_role"
)

func AuthRequired(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "authorization header is required"))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "invalid authorization header format"))
			c.Abort()
			return
		}

		claims, err := jwtManager.ValidateToken(strings.TrimSpace(parts[1]))
		if err != nil {
			utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "invalid or expired token"))
			c.Abort()
			return
		}

		c.Set(ContextUserIDKey, claims.UserID)
		c.Set(ContextEmailKey, claims.Email)
		c.Set(ContextRoleKey, claims.Role)
		c.Next()
	}
}

func RequireRoles(roles ...models.Role) gin.HandlerFunc {
	allowed := make(map[models.Role]struct{}, len(roles))
	for _, r := range roles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		roleVal, exists := c.Get(ContextRoleKey)
		if !exists {
			utils.JSONError(c, utils.NewAppError(http.StatusUnauthorized, "authentication required"))
			c.Abort()
			return
		}

		role, ok := roleVal.(models.Role)
		if !ok {
			utils.JSONError(c, utils.NewAppError(http.StatusForbidden, "forbidden"))
			c.Abort()
			return
		}

		if _, ok := allowed[role]; !ok {
			utils.JSONError(c, utils.NewAppError(http.StatusForbidden, "insufficient permissions"))
			c.Abort()
			return
		}

		c.Next()
	}
}

func GetAuthUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get(ContextUserIDKey)
	if !exists {
		return uuid.Nil, false
	}
	id, ok := val.(uuid.UUID)
	return id, ok
}

func GetAuthRole(c *gin.Context) (models.Role, bool) {
	val, exists := c.Get(ContextRoleKey)
	if !exists {
		return "", false
	}
	role, ok := val.(models.Role)
	return role, ok
}
