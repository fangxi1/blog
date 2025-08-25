package main

import (
	"blog/bean"
	"blog/user"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Hello World!")
	bean.InitDB()
	r := gin.Default()
	r.Group("/user")
	//注册用户接口
	r.POST("/register", user.Register)
	//登录用户接口
	r.POST("/login", user.Login)



	
	// r.GET("/user", func(c *gin.Context) {
	// 	fmt.Println("获取用户信息")
	// 	c.JSON(200, gin.H{ "message": "pong" })
	// })

	r.Run(":8081")
}
