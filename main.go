package main

import (
	// "blog/bean"
	"blog/service"
	"blog/user"
	"fmt"
	"blog/bean"
	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Hello World!")
	// 初始化数据库
	bean.InitDB()
	r := gin.Default()
	u := r.Group("/user")
	//注册用户接口
	u.POST("/register", user.Register)
	//登录用户接口
	u.POST("/login", user.Login)
	// 认证用户
	u.POST("/authorUser", user.AuthorUser)
	p := r.Group("/post")
	// 创建文章信息
	p.POST("/create", service.CreatePost)
	// 获取文章列表
	p.GET("/getPosts", service.GetPosts)
	// 获取文章详情
	p.GET("/getPostDetail", service.GetPostDetail)
	c := r.Group("/comment")
	c.POST("/create", service.CreateComment)
	c.GET("/getComments", service.GetComments)

	r.Run(":8081")
}
