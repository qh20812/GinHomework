package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	ContextUserIDKey   = "userID"
	ContextUsernameKey = "username"
	ContextRoleKey     = "role"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Token not found"})
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Token not contains Bearer"})
			return
		}
		tokenStr := parts[1]
		claims, err := ParseToken(tokenStr)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "Invalid token"})
			return
		}
		ctx.Set(ContextRoleKey, claims.Role)
		ctx.Set(ContextUserIDKey, claims.UserID)
		ctx.Set(ContextUsernameKey, claims.Username)

		ctx.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		value, isExisted := ctx.Get(ContextRoleKey)
		if !isExisted {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "Role not found"})
			return
		}

		currentRole := value.(string)

		if currentRole != role {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "You are not authorized to access this resource"})
			return
		}
		ctx.Next()
	}
}

func RequireAnyRole(roles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		value, isExisted := ctx.Get(ContextRoleKey)
		if !isExisted {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "Role not found"})
			return
		}

		currentRole, ok := value.(string)
		if !ok {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "Invalid role value"})
			return
		}

		for _, r := range roles {
			if currentRole == r {
				ctx.Next()
				return
			}
		}

		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "You are not authorized to access this resource"})
		return
	}
}

func GetUserID(ctx *gin.Context) string {
	value, _ := ctx.Get(ContextUserIDKey)
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}

func GetRole(ctx *gin.Context) string {
	value, _ := ctx.Get(ContextRoleKey)
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}