package bean

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)
var db *gorm.DB
type Users struct {
	gorm.Model      
	Name     string  `gorm:"unique;not null"`        
	Password string  `gorm:"not null"`        
	Email    string  `gorm:"unique;not null"`        
	Status   int     `gorm:"comment:1-未认证,2-已认证;default:1"`     
	
}

type Posts struct {
	gorm.Model
	UserId   uint         
	Title    string   `gorm:"not null"`       
	Content  string   `gorm:"not null"`      
	Status   int          
	Users    Users           `gorm:"foreignKey:UserId"`
	Comments []Comments      `gorm:"foreignKey:PostId"`
}

type Comments struct {
	gorm.Model
	UserId   uint          `gorm:"not null"`
	PostId   int          `gorm:"not null"`
	Content  string       `gorm:"not null"`   
	Status   int          
	Users    Users           `gorm:"foreignKey:UserId"`
	Post    Posts           `gorm:"foreignKey:PostId"`
}

func InitDB() {
	dsn := "root:123456@tcp(127.0.0.1:3306)/blog_test?charset=utf8mb4&parseTime=True&loc=Local"
	db1, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("连接数据库失败, err:", err)
		return 
	}
	fmt.Println("连接数据库成功")
	db1.AutoMigrate(&Users{}, &Posts{}, &Comments{})
	fmt.Print("自动建表成功")
	db = db1
}

func GetDB() *gorm.DB {
	return db
}