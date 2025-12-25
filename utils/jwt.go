package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// SECRET KEY (keep it safe!)
var JwtSecret = []byte("mysecretkey")

// GenerateToken generates JWT token for a user
// utils/jwt.go

// Add 'role string' to the parameters
func GenerateToken(userID uint, role string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role, // 2. Use the 'role' variable passed into the function
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtSecret)
}

func ValidateToken(tokenString string) (map[string]interface{}, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return JwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, err
	}

	return claims, nil
}
