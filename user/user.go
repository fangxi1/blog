package user

import (
	"blog/author"
	"blog/bean"
	"errors"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func Register(c *gin.Context) { 
	var user bean.Users
	if err := c.ShouldBindJSON(&user); err != nil { 
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) 
		return 
	}
	if user.Name == "" || user.Email == "" || user.Password == "" { 
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名、邮箱、密码不能为空"}) 
		return 
	}
	var existingUser bean.Users
	err := bean.GetDB().Debug().Where("name=?", user.Name).Find(&existingUser).Error; 
	if err != nil && !errors.Is(err,gorm.ErrRecordNotFound) { 
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册用户失败"})
		return
	}
	if existingUser.ID != 0 { 
		c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
		return
	}
	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError,gin.H{"error": "Failed to hash password"})
		return
	}
	user.Password = string(hashedPassword)
	if err:= bean.GetDB().Create(&user).Error; err!=nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Exception to register user"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})

}

func Login(c *gin.Context) { 
	var user bean.Users
	if err := c.ShouldBindJSON(&user); err != nil { 
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}) 
		return 
	}
	if user.Name == "" || user.Password == "" { 
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名、密码不能为空"}) 
		return 
	}
	
	var existingUser bean.Users
	if err:= bean.GetDB().Where("name = ?",user.Name).First(&existingUser).Error; err != nil { 
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User not exists"})
		return
	}
	// 比较密码
	err := bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(user.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized,gin.H{"error": "Failed to hash password"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id": existingUser.ID,
		"name": existingUser.Name,
		"email": existingUser.Email,
		"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	tokenString, err := token.SignedString([]byte("1111"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
	})

}
/**
 * 认证用户
 */
func AuthorUser(c *gin.Context) { 
	user,err:=author.ParseAuthor(c)
	if err != nil { 
		c.JSON(401, gin.H{"error": err.Error()})
		return 
	}
	if err=bean.GetDB().Model(&user).Update("Status",2).Error;err != nil { 
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	c.JSON(200, gin.H{"message": "认证成功"})

}

