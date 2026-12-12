package handler

import (
	"errors"
	"go.uber.org/zap"
	"net/http"
	"strings"

	"example.com/mini-forum/dto"
	"example.com/mini-forum/service"
	"example.com/mini-forum/util/password"
	"example.com/mini-forum/util/response"
	"github.com/gin-gonic/gin"
)

type UserHandler struct{ svc *service.UserService }

func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

func (h *UserHandler) SignUp(c *gin.Context) {
	var req dto.SignUpRequest
	// 1. 绑定 JSON、执行 binding 校验，再检查用户名空白和密码字节数。
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Username) != req.Username || len(req.Password) > password.MaxBytes {
		response.Fail(c, http.StatusBadRequest, 10003, "用户名需 3～32 个字符且首尾无空白，密码至少 8 个字符且不超过 72 字节")
		return
	}
	// 2. 把请求交给 Service。业务层无需知道 Gin 如何写响应。
	result, err := h.svc.SignUp(req)
	// 3. 将不同业务结果转换成 HTTP 响应。
	if errors.Is(err, service.ErrUsernameTaken) {
		response.Fail(c, http.StatusConflict, 10004, err.Error())
		return
	}
	if err != nil {
		zap.L().Error("signup.failed", zap.String("request_id", c.GetString("request_id")), zap.Error(err))
		response.Fail(c, http.StatusInternalServerError, 50001, "注册失败")
		return
	}
	response.Success(c, http.StatusCreated, result)
}
