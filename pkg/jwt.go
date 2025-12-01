package pkg

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type MyJWTClaims struct {
	Sub   uint   `json:"sub"`
	Email string `json:"email"`
	Role  string `json:"role"`
	jwt.RegisteredClaims
}

func GenerateToken(userID uint, email string, role string) (string, error) {
	mySigningKey := []byte(os.Getenv("JWT_SECRET_KEY"))

	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"role":  "user",
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	ss, err := token.SignedString(mySigningKey)
	return ss, err
}

func VerifyToken(token string) (*MyJWTClaims, error) {
	mySigningKey := []byte(os.Getenv("JWT_SECRET_KEY"))

	claims := &MyJWTClaims{}

	tkn, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return mySigningKey, nil
	})
	if err != nil {
		return nil, err
	}
	if !tkn.Valid {
		return nil, err
	}
	return claims, nil
}
