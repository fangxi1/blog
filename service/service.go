package service

import (
	"blog/author"
	"fmt"
	"github.com/gin-gonic/gin"
	"blog/bean"
)

func CreatePost(c *gin.Context) { 
	fmt.Println("Create Post")
	var post bean.Posts
	if err := c.ShouldBindJSON(&post);err != nil { 
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	fmt.Print("userId:", user)
	// post.UserId = user.ID
	
	
}
