package token

import (
	"go-otp/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenServiceConfiguration func(*TokenService) error

type AppClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type TokenService struct {
}

func NewTokenService(cfgs ...TokenServiceConfiguration) (*TokenService, error) {
	ts := &TokenService{}
	for _, cfg := range cfgs {
		if err := cfg(ts); err != nil {
			return nil, err
		}
	}
	return ts, nil
}

func (s *TokenService) GenerateToken(userID string) (string, error) {

	claims := AppClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.Env.JWT.Expiry) * time.Second)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "go-otp-app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(config.Env.JWT.Secret))
	if err != nil {
		return "", ErrFailedToCreateToken(err)
	}

	return signedToken, nil
}
