package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"paste-bin-go/src/user/domain"
	userGateways "paste-bin-go/src/user/domain/gateways"
)

type JWTGateway struct {
	secret     []byte
	expiration time.Duration
	issuer     string
	audience   string
}

func NewJWTGateway(secret string, expiration time.Duration, issuer string, audience string) *JWTGateway {
	return &JWTGateway{
		secret:     []byte(secret),
		expiration: expiration,
		issuer:     issuer,
		audience:   audience,
	}
}

func (g *JWTGateway) Generate(user *domain.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":      user.ID,
		"nickname": user.Nickname,
		"email":    user.Email,
		"iss":      g.issuer,
		"aud":      g.audience,
		"exp":      time.Now().Add(g.expiration).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(g.secret)
}

func (g *JWTGateway) Verify(tokenStr string) (*userGateways.TokenClaims, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return g.secret, nil
	}, jwt.WithIssuer(g.issuer), jwt.WithAudience(g.audience))
	if err != nil || !token.Valid {
		return nil, fmt.Errorf("invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	userID, _ := claims["sub"].(string)
	nickname, _ := claims["nickname"].(string)
	email, _ := claims["email"].(string)

	if userID == "" {
		return nil, fmt.Errorf("invalid token claims")
	}

	return &userGateways.TokenClaims{
		UserID:   userID,
		Nickname: nickname,
		Email:    email,
	}, nil
}
