package dto

// 作者从身份凭证获取，客户端只负责填写内容。
type CreatePost struct {
	Title   string `json:"title" binding:"required,max=100"`
	Content string `json:"content" binding:"required,max=5000"`
}
