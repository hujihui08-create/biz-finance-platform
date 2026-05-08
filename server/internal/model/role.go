package model

// Role 角色模型（sys_role 表）
type Role struct {
	TenantModel
	Name        string `gorm:"size:64;not null" json:"name"`
	Code        string `gorm:"size:64;not null;uniqueIndex:idx_role_code" json:"code"`
	Type        int    `gorm:"default:1;comment:1-系统预设,2-自定义" json:"type"`
	Status      int    `gorm:"default:1;comment:1-启用,2-禁用" json:"status"`
	Description string `gorm:"size:255" json:"description,omitempty"`
}

// TableName 指定表名
func (Role) TableName() string {
	return "sys_role"
}
