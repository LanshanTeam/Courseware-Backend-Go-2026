package dto

type Credentials struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
type RefreshRequest struct {
	Token string `json:"refresh_token" binding:"required,len=64"`
}
type Pair struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}
