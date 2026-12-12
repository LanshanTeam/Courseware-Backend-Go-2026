package response

import "github.com/gin-gonic/gin"

type Response[T any] struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	Data      T      `json:"data"`
	RequestID string `json:"request_id,omitempty"`
}

func Success[T any](c *gin.Context, status int, data T) {
	c.JSON(status, Response[T]{RequestID: c.GetString("request_id"), Message: "success", Data: data})
}

func Fail(c *gin.Context, status, code int, message string) {
	// Data 的零值为 nil，JSON 中显示为 null。
	c.JSON(status, Response[any]{RequestID: c.GetString("request_id"), Code: code, Message: message})
}
