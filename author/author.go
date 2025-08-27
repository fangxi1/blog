package author

import (
	"blog/bean"
	"errors"
	"fmt"
	// "strings"
	"gorm.io/gorm"
	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

func ParseAuthor(c *gin.Context) (bean.Users, error) {
	tokenString := c.GetHeader("Authorization")
	var user = bean.Users{}
	if tokenString == "" {
		return user, errors.New("missing authorization token")
	}

	// 处理 Bearer token 格式
	// if strings.HasPrefix(tokenString, "Bearer ") {
	// 	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
	// }

	// 密钥
	secretKey := "1111"
	if secretKey == "" {
		return user, errors.New("JWT secret key not configured")
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secretKey), nil
	})

	if err != nil {
		return user, fmt.Errorf("token parsing error: %w", err)
	}

	if !token.Valid {
		return user, errors.New("token is invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return user, errors.New("invalid token claims")
	}

	userID, ok := claims["id"].(float64)
	if !ok {
		return user, errors.New("invalid user ID in token")
	}

	name, ok := claims["name"].(string)
	if !ok {
		return user, errors.New("invalid name in token")
	}

	email, ok := claims["email"].(string)
	if !ok {
		return user, errors.New("invalid email in token")
	}
	user = bean.Users{Model: gorm.Model{ID:uint(userID)}, Name: name, Email: email}
	return user, nil
}
