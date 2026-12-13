package authhandler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	userrequestdto "github.com/ulvinamazow/go-backend-project/internal/DTO/request/userRequestDTO"
	"github.com/ulvinamazow/go-backend-project/internal/handler"
	"github.com/ulvinamazow/go-backend-project/internal/middleware"
	authservice "github.com/ulvinamazow/go-backend-project/internal/service/authService"
)

type authHandler struct {
	authService authservice.AuthService
}

func NewAuthHandler(authService authservice.AuthService) *authHandler {
	return &authHandler{
		authService: authService,
	}
}

const (
	refreshCookiePath = "/auth"
	tokenName         = "refresh_token"
)

func setRefreshCookie(c *gin.Context, token string, maxAge int) {
	c.SetCookieData(&http.Cookie{
		Name:     tokenName,
		Value:    token,
		Path:     refreshCookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

func clearRefreshCookie(c *gin.Context) { setRefreshCookie(c, "", -1) }

func cookieMaxAge(t time.Time) int { return int(time.Until(t).Seconds()) }

func (h *authHandler) Login(c *gin.Context) {
	var req userrequestdto.LoginRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		handler.RespondError(c, handler.ErrInvalidInput)
		return
	}

	pair, err := h.authService.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		handler.RespondError(c, err)
		return
	}

	setRefreshCookie(c, pair.RefreshToken, cookieMaxAge(pair.RefreshExpiresAt))
	c.JSON(http.StatusOK, gin.H{"access_token": pair.AccessToken})
}

func (h *authHandler) Refresh(c *gin.Context) {
	raw, err := c.Cookie(tokenName)
	if err != nil || raw == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": handler.ErrUnauthorized.Error()})
		return
	}

	pair, err := h.authService.Refresh(c.Request.Context(), raw)
	if err != nil {
		if errors.Is(err, authservice.ErrInvalidRefreshToken) {
			clearRefreshCookie(c)
		}
		handler.RespondError(c, err)
		return
	}

	setRefreshCookie(c, pair.RefreshToken, cookieMaxAge(pair.RefreshExpiresAt))
	c.JSON(http.StatusOK, gin.H{"access_token": pair.AccessToken})
}

func (h *authHandler) Logout(c *gin.Context) {
	if raw, err := c.Cookie(tokenName); err == nil && raw != "" {
		if err := h.authService.Logout(c.Request.Context(), raw); err != nil {
			handler.RespondError(c, err)
			return
		}
	}
	clearRefreshCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "logout successful"})
}

func (h *authHandler) LogoutAll(c *gin.Context) {
	userID, err := middleware.GetUserID(c)
	if err != nil {
		handler.RespondError(c, handler.ErrUnauthorized)
		return
	}

	if err := h.authService.LogoutAll(c.Request.Context(), userID); err != nil {
		handler.RespondError(c, err)
		return
	}

	clearRefreshCookie(c)
	c.JSON(http.StatusOK, gin.H{"message": "logged out from all devices"})
}
