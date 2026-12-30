package middleware

import (
	"net/http"
	"strings"

	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TokenParser interface {
	Parse(tokenString string) (int, error)
}

const idKey = "id"

func Auth(parser TokenParser) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")

		token, found := strings.CutPrefix(authHeader, "Bearer ")
		token = strings.TrimSpace(token)

		if !found || len(token) == 0 {
			logger.Log.Info("bearer token not found")
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		id, err := parser.Parse(token)
		if err != nil {
			logger.Log.Info("failed to parse token", zap.Error(err))
			ctx.AbortWithStatus(http.StatusUnauthorized)
			return
		}

		ctx.Set(idKey, id)
		ctx.Next()
	}
}

func UserID(ctx *gin.Context) (int, bool) {
	idRaw, found := ctx.Get(idKey)
	if !found {
		return 0, false
	}

	id, ok := idRaw.(int)
	if !ok {
		return 0, false
	}

	return id, true
}
