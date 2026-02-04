package model

import "time"

// User 用户表模型
type User struct {
	ID        int64     `gorm:"primaryKey;column:id"`
	Username  string    `gorm:"column:username"`
	Password  string    `gorm:"column:password"`
	HeaderImg string    `gorm:"column:header_img"`
	NickName  string    `gorm:"column:nick_name"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "sys_users"
}
