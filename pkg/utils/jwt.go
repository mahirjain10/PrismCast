package utils

import (
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt"
)

func GenerateJwtToken(claims jwt.Claims, secret string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("error while signing jwt token: %v", err)
	}
	return signedToken, nil
}

func VerifyJwtToken(tokenString string) (*CustomClaims, error) {
	claims := &jwt.Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
