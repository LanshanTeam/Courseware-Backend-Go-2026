package handler

import (
	"errors"
	"example.com/mini-forum/dto"
	"example.com/mini-forum/service"
	"example.com/mini-forum/util/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct{ svc *service.AuthService }

func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc} }

func (h *AuthHandler) Login(c *gin.Context) {
	var in dto.Credentials
	if c.ShouldBindJSON(&in) != nil {
		response.Fail(c, 400, 10001, "账号和密码不能为空")
		return
	}
	pair, err := h.svc.Login(c.Request.Context(), in)
	if err != nil {
		authError(c, err)
		return
	}
	response.Success(c, 200, pair)
}
func (h *AuthHandler) Refresh(c *gin.Context) {
	var in dto.RefreshRequest
	if c.ShouldBindJSON(&in) != nil {
		response.Fail(c, 400, 10001, "请提供刷新凭证")
		return
	}
	pair, err := h.svc.Refresh(c.Request.Context(), in.Token)
	if err != nil {
		authError(c, err)
		return
	}
	response.Success(c, 200, pair)
}
func (h *AuthHandler) Logout(c *gin.Context) {
	var in dto.RefreshRequest
	if c.ShouldBindJSON(&in) != nil {
		response.Fail(c, 400, 10001, "请提供刷新凭证")
		return
	}
	if err := h.svc.Logout(c.Request.Context(), in.Token); err != nil {
		authError(c, err)
		return
	}
	c.Status(204)
}
func authError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrCredentials), errors.Is(err, service.ErrRefresh):
		response.Fail(c, 401, 10005, err.Error())
	case errors.Is(err, service.ErrSessionUnavailable):
		zap.L().Warn("session.unavailable", zap.String("request_id", c.GetString("request_id")))
		response.Fail(c, 503, 50002, err.Error())
	default:
		zap.L().Error("auth.failed", zap.String("request_id", c.GetString("request_id")), zap.Error(err))
		response.Fail(c, 500, 50001, "认证服务异常")
	}
}
