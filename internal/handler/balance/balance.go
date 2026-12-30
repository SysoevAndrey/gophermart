package balance

import (
	"context"
	"errors"
	"net/http"

	"github.com/SysoevAndrey/gophermart/internal/handler/middleware"
	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/SysoevAndrey/gophermart/internal/service/luhn"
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
	Withdraw(
		ctx context.Context,
		order string,
		sum model.Amount,
		userID int,
	) error
	GetWithdrawals(ctx context.Context, userID int) ([]model.Transaction, error)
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

func (h *Handler) Withdraw(ctx *gin.Context) {
	userID, found := middleware.UserID(ctx)
	if !found {
		logger.Log.Error("failed to get user id from request context")
		ctx.Status(http.StatusUnauthorized)
		return
	}

	var payload model.TransactionRequestPayload
	if err := ctx.BindJSON(&payload); err != nil {
		logger.Log.Info("failed to parse payload", zap.Error(err))
		return
	}

	if isValid := luhn.IsValid([]byte(payload.Order)); !isValid {
		logger.Log.Info("order number is not valid", zap.String("number", payload.Order))
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	if payload.Sum <= 0 {
		logger.Log.Info("sum is not valid", zap.Int64("sum", int64(payload.Sum)))
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	err := h.storage.Withdraw(ctx.Request.Context(), payload.Order, payload.Sum, userID)
	if errors.Is(err, model.ErrInsufficientFunds) {
		logger.Log.Info(
			"user balance is not enough for withdrawal",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		ctx.Status(http.StatusPaymentRequired)
		return
	}
	if errors.Is(err, model.ErrConflict) {
		logger.Log.Info("withdrawal for this order already exists", zap.Error(err))
		ctx.Status(http.StatusConflict)
		return
	}
	if err != nil {
		logger.Log.Error("failed to withdraw funds", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}

	logger.Log.Debug("sending 200 to user", zap.Int("user_id", userID))
	ctx.Status(http.StatusOK)
}

func (h *Handler) GetWithdrawals(ctx *gin.Context) {
	userID, found := middleware.UserID(ctx)
	if !found {
		logger.Log.Error("failed to get user id from request context")
		ctx.Status(http.StatusUnauthorized)
		return
	}

	transactions, err := h.storage.GetWithdrawals(ctx.Request.Context(), userID)
	if err != nil {
		logger.Log.Error(
			"failed to get user withdrawals",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		ctx.Status(http.StatusInternalServerError)
		return
	}

	if len(transactions) == 0 {
		logger.Log.Debug("no found withdrawals for user", zap.Int("user_id", userID))
		ctx.Status(http.StatusNoContent)
		return
	}

	var withdrawals []model.TransactionResponsePayload
	for _, t := range transactions {
		withdrawals = append(withdrawals, model.TransactionResponsePayload{
			Order:       t.OrderNumber,
			Sum:         t.Diff,
			ProcessedAt: t.ProcessedAt,
		})
	}

	logger.Log.Debug("sending withdrawals to user", zap.Int("user_id", userID))
	ctx.JSON(http.StatusOK, withdrawals)
}
