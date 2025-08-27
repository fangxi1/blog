package service

import (
	"blog/author"
	"blog/bean"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func CreateComment(c *gin.Context) {
	var comment bean.Comments
	if err := c.ShouldBindBodyWith(&comment, binding.JSON); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	if comment.Content == "" || comment.PostId == 0 {
		c.JSON(400, gin.H{"error": "内容不能为空"})
		return
	}

	user, err := author.ParseAuthor(c)
	if err != nil {
		c.JSON(401, gin.H{"error": err.Error()})
		return
	}
	if err := bean.GetDB().Where("id=?", user.ID).First(&user).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	if user.Status != 2 {
		c.JSON(401, gin.H{"error": "请先认证"})
		return
	}
	if err := bean.GetDB().Where("id=?", comment.PostId).First(&comment.Post).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	comment.UserId = user.ID
	if err := bean.GetDB().Create(&comment).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}

	c.JSON(200, gin.H{"message": "评论成功"})

}

/**
 * 获取所有评论
 */
func GetComments(c *gin.Context) {
	var comment bean.Comments
	if err := c.ShouldBindBodyWith(&comment, binding.JSON); err != nil {
		c.JSON(400, gin.H{"error": err})
		return
	}
	var comments []bean.Comments
	if err := bean.GetDB().Where("PostId=?", comment.PostId).Find(&comments).Error; err != nil {
		c.JSON(500, gin.H{"error": "服务器错误"})
		return
	}
	c.JSON(http.StatusOK, comments)
}
