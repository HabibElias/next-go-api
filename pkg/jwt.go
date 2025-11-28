package pkg

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type MyJWTClaims struct {
	Payload struct {
		UserID string `json:"user-id"`
	} `json:"https://hasura.io/jwt/claims"`
	jwt.RegisteredClaims
}

func GenerateToken(userId string, role string) (string, error) {
	mySigningKey := []byte(os.Getenv("JWT_SECRET_KEY"))

	claims := MyJWTClaims{
		Payload: struct {
			UserID string `json:"user-id"`
		}{
			UserID: userId,
		},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			Issuer:    "https://hasura.io/jwt/claims",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	ss, err := token.SignedString(mySigningKey)
	return ss, err
}
