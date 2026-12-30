package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/SysoevAndrey/gophermart/internal/logger"
	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Handler struct {
	userStorage    UserStorage
	tokenBuilder   TokenBuilder
	passwordHasher PasswordHasher
}

func NewHandler(
	userStorage UserStorage,
	tokenBuilder TokenBuilder,
	passwordHasher PasswordHasher,
) *Handler {
	return &Handler{
		userStorage:    userStorage,
		tokenBuilder:   tokenBuilder,
		passwordHasher: passwordHasher,
	}
}

type UserStorage interface {
	CreateUser(ctx context.Context, user model.User) (*model.User, error)
	GetUser(ctx context.Context, login string) (*model.User, error)
}

type TokenBuilder interface {
	Build(id int) (string, error)
}

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	CheckPassword(password, hash string) bool
}

func (h *Handler) Register(ctx *gin.Context) {
	var requestPayload model.UserAuthRequestPayload
	if err := ctx.BindJSON(&requestPayload); err != nil {
		logger.Log.Info("failed to parse payload", zap.Error(err))
		return
	}

	passwordHash, err := h.passwordHasher.HashPassword(requestPayload.Password)
	if err != nil {
		logger.Log.Error("failed to create hash on password", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}

	user := model.User{
		Login:        requestPayload.Login,
		PasswordHash: passwordHash,
	}

	createdUser, err := h.userStorage.CreateUser(ctx.Request.Context(), user)
	if errors.Is(err, model.ErrConflict) {
		logger.Log.Info("found existing user", zap.String("login", requestPayload.Login))
		ctx.Status(http.StatusConflict)
		return
	}
	if err != nil {
		logger.Log.Error("failed to create user", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}
	logger.Log.Debug("new user has been created", zap.String("login", createdUser.Login))

	tokenString, err := h.tokenBuilder.Build(createdUser.ID)
	if err != nil {
		logger.Log.Error("failed to create token", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}

	logger.Log.Debug("sending access token", zap.String("login", createdUser.Login))
	ctx.Header("Authorization", fmt.Sprintf("Bearer %s", tokenString))
	ctx.JSON(http.StatusOK, model.UserAuthResponsePayload{
		AccessToken: tokenString,
		TokenType:   "Bearer",
	})
}

func (h *Handler) Login(ctx *gin.Context) {
	var requestPayload model.UserAuthRequestPayload
	if err := ctx.BindJSON(&requestPayload); err != nil {
		logger.Log.Info("failed to parse payload", zap.Error(err))
		return
	}

	user, err := h.userStorage.GetUser(ctx.Request.Context(), requestPayload.Login)
	if errors.Is(err, model.ErrNotFound) {
		logger.Log.Info("failed to find user with credentials", zap.String("login", requestPayload.Login))
		ctx.Status(http.StatusUnauthorized)
		return
	}
	if err != nil {
		logger.Log.Error("failed to find user", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}

	if equal := h.passwordHasher.CheckPassword(requestPayload.Password, user.PasswordHash); !equal {
		logger.Log.Info("password and hash do not match")
		ctx.Status(http.StatusUnauthorized)
		return
	}

	tokenString, err := h.tokenBuilder.Build(user.ID)
	if err != nil {
		logger.Log.Error("failed to create token", zap.Error(err))
		ctx.Status(http.StatusInternalServerError)
		return
	}

	logger.Log.Debug("sending access token", zap.String("login", user.Login))
	ctx.Header("Authorization", fmt.Sprintf("Bearer %s", tokenString))
	ctx.JSON(http.StatusOK, model.UserAuthResponsePayload{
		AccessToken: tokenString,
		TokenType:   "Bearer",
	})
}
