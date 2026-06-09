package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"paste-bin-go/src/user/domain"
)

type JWTGateway struct {
	secret     []byte
	expiration time.Duration
}

func NewJWTGateway(secret string, expiration time.Duration) *JWTGateway {
	return &JWTGateway{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

func (g *JWTGateway) Generate(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":      user.ID,
		"nickname": user.Nickname,
		"email":    user.Email,
		"exp":      time.Now().Add(g.expiration).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(g.secret)
}
