package orders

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
	orderStorage OrderStorage
}

func NewHandler(orderStorage OrderStorage) *Handler {
	return &Handler{orderStorage: orderStorage}
}

type OrderStorage interface {
	CreateOrder(ctx context.Context, number string, userID int) (*model.Order, error)
	GetOrder(ctx context.Context, number string) (*model.Order, error)
	GetOrders(ctx context.Context, userID int) ([]model.Order, error)
}

func (h *Handler) CreateOrder(ctx *gin.Context) {
	userID, found := middleware.UserID(ctx)
	if !found {
		logger.Log.Error("failed to get user id from request context")
		ctx.Status(http.StatusUnauthorized)
		return
	}

	numberRaw, err := ctx.GetRawData()
	if err != nil {
		logger.Log.Info("failed to get raw data", zap.Error(err))
		ctx.Status(http.StatusBadRequest)
		return
	}

	number := string(numberRaw)

	if isValid := luhn.IsValid(numberRaw); !isValid {
		logger.Log.Info("order number is not valid", zap.String("number", number))
		ctx.Status(http.StatusUnprocessableEntity)
		return
	}

	order, err := h.orderStorage.CreateOrder(ctx.Request.Context(), number, userID)
	duplicated := errors.Is(err, model.ErrConflict)

	if duplicated {
		order, err = h.orderStorage.GetOrder(ctx.Request.Context(), number)
		if err != nil {
			logger.Log.Error("failed to get existing order", zap.Error(err))
			ctx.Status(http.StatusInternalServerError)
			return
		}

		if order.UserID != userID {
			logger.Log.Info("order already created by different user")
			ctx.Status(http.StatusConflict)
			return
		}

		if order.UserID == userID {
			logger.Log.Info("order already created by this user")
			ctx.Status(http.StatusOK)
			return
		}
	}

	if err != nil {
		logger.Log.Error("failed to create order", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}

	logger.Log.Debug(
		"order has been created",
		zap.Int("id", order.ID),
		zap.String("number", order.Number),
	)
	ctx.Status(http.StatusAccepted)
}

func (h *Handler) GetOrders(ctx *gin.Context) {
	userID, found := middleware.UserID(ctx)
	if !found {
		logger.Log.Error("failed to get user id from request context")
		ctx.Status(http.StatusUnauthorized)
		return
	}

	orders, err := h.orderStorage.GetOrders(ctx.Request.Context(), userID)
	if err != nil {
		logger.Log.Error(
			"failed to get orders",
			zap.Error(err),
			zap.Int("user_id", userID),
		)
		ctx.Status(http.StatusInternalServerError)
		return
	}

	if len(orders) == 0 {
		logger.Log.Debug("no found orders for user", zap.Int("user_id", userID))
		ctx.Status(http.StatusNoContent)
		return
	}

	logger.Log.Debug("sending orders to user", zap.Int("user_id", userID))
	ctx.JSON(http.StatusOK, orders)
}
