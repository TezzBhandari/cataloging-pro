package utils

import (
	"crypto/ed25519"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
)

type AccessTokenClaims struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	jwt.RegisteredClaims
}

type KeyGetter func(kid string) (ed25519.PublicKey, error)

func ValidateAccessToken(tokenString string, getKey KeyGetter) (*AccessTokenClaims, error) {
	claims := &AccessTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodEdDSA {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		kid, _ := token.Header["kid"].(string)
		key, err := getKey(kid)
		if err != nil {
			fmt.Printf("\n\n\nkey not found found %s", key)
			return nil, fmt.Errorf("jwt: %w", err)
		}
		fmt.Printf("\n\n\nkey found %s", key)
		return key, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse access token: %w", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("invalid access token")
	}

	return claims, nil
}
