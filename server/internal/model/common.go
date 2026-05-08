package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseModel 公共基础模型，包含所有表通用字段
type BaseModel struct {
	ID        uint64         `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
	CreatedBy uint64         `json:"created_by"`
}

// TenantModel 多租户基础模型，嵌入 BaseModel 并包含租户 ID
type TenantModel struct {
	BaseModel
	TenantID uint64 `gorm:"index;not null" json:"tenant_id"`
}
