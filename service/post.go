package service

import (
	"blog/author"
	"blog/bean"
	"fmt"

	"github.com/gin-gonic/gin"
)

/**
 * 创建文章
 * @param c
 */
func CreatePost(c *gin.Context) {
	fmt.Println("Create Post")
	var post bean.Posts
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if post.Title == "" || post.Content == "" {
		c.JSON(400, gin.H{"error": "标题和内容不能为空"})
		return
	}
	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	fmt.Print("userId:", user)
	post.UserId = user.ID
	bean.GetDB().Create(&post)
	fmt.Println("post 创建成功", post)
	c.JSON(200, post)
}

/**
 *获取文章列表
 * @param c
 */
func GetPosts(c *gin.Context) {
	fmt.Println("Get Posts")
	var posts []bean.Posts
	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	if err = bean.GetDB().Where("userId=?", user.ID).Find(&posts).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	c.JSON(200, posts)
	fmt.Println("查询文章列表成功", posts)
}

/**
 * 获取文章详情
 * @param c
 */
func GetPostDetail(c *gin.Context) {
	fmt.Println("Get Post Detail")
	var post bean.Posts
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if post.ID == 0 {
		c.JSON(400, gin.H{"error": "查询文章详情ID不能为空"})

	}

	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	if err = bean.GetDB().Where("id=? and userId=?", post.ID, user.ID).Find(&post).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	c.JSON(200, post)
	fmt.Println("查询文章详情成功", post)
}

/**
 * 更新文章
 * @param c
 */
func UpdatePost(c *gin.Context) {
	fmt.Println("Update Post")
	var post bean.Posts
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if post.ID == 0 {
		c.JSON(400, gin.H{"error": "更新文章ID不能为空"})
	}
	if post.Title == "" || post.Content == "" {
		c.JSON(400, gin.H{"error": "标题和内容不能同时为空"})
	}
	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	if err = bean.GetDB().Where("id=?", post.ID).Find(&post).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	if post.ID == 0 {
		c.JSON(400, gin.H{"error": "文章不存在"})
		return
	}
	if post.UserId != user.ID {
		c.JSON(401, gin.H{"error": "无权限更新文章"})
		return
	}
	if err := bean.GetDB().Model(&post).Updates(bean.Posts{Title: post.Title, Content: post.Content}).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	c.JSON(200, gin.H{"message": "更新文章成功"})

}

/**
 * 删除文章
 * @param c
 */
func DeletePost(c *gin.Context) {
	fmt.Println("deletePost ")
	var post bean.Posts
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if post.ID == 0 {
		c.JSON(400, gin.H{"error": "删除文章ID不能为空"})
	}
	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}

	if err = bean.GetDB().Where("id=?", post.ID).Find(&post).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	if post.ID == 0 {
		c.JSON(400, gin.H{"error": "文章不存在"})
		return
	}
	if post.UserId != user.ID {
		c.JSON(401, gin.H{"error": "无权限更新文章"})
		return
	}
	if err := bean.GetDB().Delete(&post).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	c.JSON(200, gin.H{"message": "删除文章成功"})

}
