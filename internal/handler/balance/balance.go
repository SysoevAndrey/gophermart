package balance

import (
	"context"
	"net/http"

	"github.com/SysoevAndrey/gophermart/internal/handler/middleware"
	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	storage Storage
}

func NewHandler(storage Storage) *Handler {
	return &Handler{storage: storage}
}

type Storage interface {
	GetBalance(ctx context.Context, userID int) (*model.Balance, error)
}

func (h *Handler) GetBalance(ctx *gin.Context) {
	userID, found := middleware.UserID(ctx)
	if !found {
		logger.Log.Error("failed to get user id from request context")
		ctx.Status(http.StatusUnauthorized)
		return
	}

	balance, err := h.storage.GetBalance(ctx.Request.Context(), userID)
	if err != nil {
		logger.Log.Error(
			"failed to get user balance",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		ctx.Status(http.StatusInternalServerError)
		return
	}

	logger.Log.Debug("sending balance to user", zap.Int("user_id", userID))
	ctx.JSON(http.StatusOK, balance)
}
