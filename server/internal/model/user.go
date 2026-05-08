package model

import (
	"database/sql"
)

// User 用户模型（sys_user 表）
type User struct {
	TenantModel
	Username     string         `gorm:"size:64;not null;uniqueIndex:idx_user_username" json:"username"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"`
	Name         string         `gorm:"size:64;not null" json:"name"`
	Phone        string         `gorm:"size:20" json:"phone,omitempty"`
	Email        string         `gorm:"size:128" json:"email,omitempty"`
	Avatar       string         `gorm:"size:255" json:"avatar,omitempty"`
	Status       int            `gorm:"default:1;comment:1-启用,2-禁用" json:"status"`
	LastLoginAt  sql.NullTime   `json:"last_login_at,omitempty"`
	DeptID       uint64         `gorm:"index" json:"dept_id,omitempty"`
}

// TableName 指定表名
func (User) TableName() string {
	return "sys_user"
}

// UserInfo 用户信息响应结构
type UserInfo struct {
	ID       uint64 `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	TenantID uint64 `json:"tenant_id"`
}

// ToUserInfo 转换为用户信息响应
func (u *User) ToUserInfo() *UserInfo {
	return &UserInfo{
		ID:       u.ID,
		Username: u.Username,
		Name:     u.Name,
		TenantID: u.TenantID,
	}
}
