package jwt

import (
	"github.com/golang-jwt/jwt/v5"
)

type JwtClaims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

var secretKey []byte

func Init(secret string) {
	secretKey = []byte(secret)
}

func ValidateToken(tokenString string) (string, error) {
	claims := &JwtClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return secretKey, nil
	})

	if err != nil {
		return "", err
	}

	if !token.Valid {
		return "", jwt.ErrTokenNotValidYet
	}

	return claims.Username, nil
}
