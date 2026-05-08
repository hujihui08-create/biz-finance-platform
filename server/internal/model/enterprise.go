package model

// Enterprise 企业信息模型（enterprise_info 表）
type Enterprise struct {
	TenantModel
	Name         string `gorm:"size:128;not null" json:"name"`
	UnifiedCode  string `gorm:"size:64;not null;uniqueIndex:idx_ent_code" json:"unified_code"`
	LegalPerson  string `gorm:"size:64" json:"legal_person,omitempty"`
	Address      string `gorm:"size:255" json:"address,omitempty"`
	Phone        string `gorm:"size:20" json:"phone,omitempty"`
	TaxNo        string `gorm:"size:64" json:"tax_no,omitempty"`
}

// TableName 指定表名
func (Enterprise) TableName() string {
	return "enterprise_info"
}
