package handler

import (
	"errors"
	"example.com/mini-forum/dto"
	"example.com/mini-forum/service"
	"example.com/mini-forum/util/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"strconv"
)

type PostHandler struct{ svc *service.PostService }

func NewPostHandler(svc *service.PostService) *PostHandler { return &PostHandler{svc} }

func (h *PostHandler) Create(c *gin.Context) {
	var in dto.CreatePost
	if c.ShouldBindJSON(&in) != nil {
		response.Fail(c, 400, 10001, "请检查标题和正文")
		return
	}
	post, err := h.svc.Create(c.Request.Context(), c.GetUint("user_id"), in)
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, 201, post)
}
func (h *PostHandler) List(c *gin.Context) {
	page, e1 := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, e2 := strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if e1 != nil || e2 != nil || page < 1 || size < 1 || size > 50 || page-1 > int(^uint(0)>>1)/size {
		response.Fail(c, 400, 10002, "分页参数错误")
		return
	}
	posts, err := h.svc.List(c.Request.Context(), page, size)
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, 200, posts)
}
func postID(c *gin.Context) (uint, bool) {
	n, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || n == 0 {
		response.Fail(c, 400, 10001, "帖子编号错误")
		return 0, false
	}
	return uint(n), true
}
func (h *PostHandler) Detail(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	post, err := h.svc.Detail(c.Request.Context(), id)
	if err != nil {
		postError(c, err)
		return
	}
	response.Success(c, 200, post)
}
func (h *PostHandler) Delete(c *gin.Context) {
	id, ok := postID(c)
	if !ok {
		return
	}
	err := h.svc.Delete(c.Request.Context(), id, c.GetUint("user_id"))
	if err != nil {
		postError(c, err)
		return
	}
	c.Status(204)
}
func postError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrEmpty):
		response.Fail(c, 400, 10001, err.Error())
	case errors.Is(err, service.ErrForbidden):
		response.Fail(c, 403, 10006, err.Error())
	case errors.Is(err, service.ErrNoPost):
		response.Fail(c, 404, 20001, err.Error())
	default:
		zap.L().Error("post.failed", zap.String("request_id", c.GetString("request_id")), zap.Error(err))
		response.Fail(c, 500, 50001, "帖子服务异常")
	}
}
