package dto

// 注册请求只接收用户可以填写的字段。
type SignUpRequest struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=8"`
}

// 注册响应中不包含密码或哈希。
type SignUpResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}
