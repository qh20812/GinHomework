package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("3VZQkXzxoZnznR42+N6CHlD1JZFtj5X2s1zQZGJa6D9FLE2gKe37wmKHxAQxfVeABKDUmXwAG9D6+7WOkRJ1EOtgRMXcy3LzrNNbPWI8BPh5SPqNRbm3lBOR+RS8zcuEAHo11HPrGMTUVIICIUhGSTQpq2iGVpKKRXt0h1bsznRZSoCh6EOTxYsAP0iNaYQoq97ZTdSuHNReMJoDF9FdE0DrZd67RO9dMeAAlOCTPXwej26vF/DBV+7Bj5181bE9gJMIcIcEY1FO3WATO+FeKRzMrYntNrJPeAQcw2bWJjCtZeWUvTudFelugSfYfyEv8lsxw2qF7MiIvlA81Nipqg==")

type Claims struct {
	UserID   string
	Username string
	Role     string
	jwt.RegisteredClaims
}

func GenerateToken(userID, username, role string) (string, error) {
	claims := Claims{
		UserID:   userID,
		Username: username,
		Role:     role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)
	return token.SignedString(jwtSecret)
}

func ParseToken(tokenStr string) (*Claims, error) {
	token, error := jwt.ParseWithClaims(tokenStr, &Claims{}, func(t *jwt.Token) (any, error) {
		return jwtSecret, nil
	})
	if error != nil {
		return nil, error
	}
	if claims, ok := token.Claims.(*Claims); ok {
		return claims, nil
	}
	return nil, jwt.ErrTokenInvalidClaims
}
