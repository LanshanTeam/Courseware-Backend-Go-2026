package token

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "mini-forum"
const audience = "forum-api"

type Signer struct{ key []byte }

func New(secret string) *Signer { return &Signer{[]byte(secret)} }

func (s *Signer) Access(id uint) (string, error) {
	claims := jwt.RegisteredClaims{Issuer: issuer, Subject: strconv.FormatUint(uint64(id), 10),
		Audience: jwt.ClaimStrings{audience}, ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute))}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.key)
}

func (s *Signer) Verify(raw string) (uint, error) {
	var claims jwt.RegisteredClaims
	t, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return s.key, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer(issuer), jwt.WithAudience(audience))
	if err != nil || !t.Valid {
		return 0, errors.New("无效凭证")
	}
	id, err := strconv.ParseUint(claims.Subject, 10, strconv.IntSize)
	if err != nil || id == 0 {
		return 0, errors.New("用户编号无效")
	}
	return uint(id), nil
}

// Refresh Token 不包含用户资料，客户端只需要保留原串。
func Refresh() string {
	var b [32]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
