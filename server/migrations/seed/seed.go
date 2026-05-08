package seed

import (
	"log"

	"gorm.io/gorm"

	"biz-finance-platform/server/internal/model"
	"biz-finance-platform/server/pkg/bcrypt"
)

// Initialize 初始化种子数据
func Initialize(db *gorm.DB) error {
	log.Println("开始初始化种子数据...")

	// 1. 初始化租户（tenant_id = 1）
	if err := initTenant(db); err != nil {
		return err
	}

	// 2. 初始化企业信息
	if err := initEnterprise(db); err != nil {
		return err
	}

	// 3. 初始化预设角色
	if err := initRoles(db); err != nil {
		return err
	}

	// 4. 初始化管理员账号
	if err := initAdminUser(db); err != nil {
		return err
	}

	log.Println("种子数据初始化完成")
	return nil
}

// initTenant 初始化租户
func initTenant(db *gorm.DB) error {
	// 由于当前没有独立的 tenant 表，使用 tenant_id = 1 作为默认租户
	// 后续如需独立租户表可在此扩展
	log.Println("初始化默认租户 (tenant_id = 1)")
	return nil
}

// initEnterprise 初始化企业信息
func initEnterprise(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Enterprise{}).Where("tenant_id = ?", 1).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Println("企业信息已存在，跳过初始化")
		return nil
	}

	enterprise := model.Enterprise{
		TenantModel: model.TenantModel{
			BaseModel: model.BaseModel{
				CreatedBy: 0,
			},
			TenantID: 1,
		},
		Name:        "默认企业",
		UnifiedCode: "91110000XXXXXXXXXX",
		LegalPerson: "法人代表",
		Address:     "北京市朝阳区xxx路xxx号",
		Phone:       "010-12345678",
		TaxNo:       "91110000XXXXXXXXXX",
	}

	if err := db.Create(&enterprise).Error; err != nil {
		return err
	}

	log.Println("企业信息初始化完成")
	return nil
}

// initRoles 初始化预设角色
func initRoles(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.Role{}).Where("tenant_id = ?", 1).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Println("角色数据已存在，跳过初始化")
		return nil
	}

	roles := []model.Role{
		{
			TenantModel: model.TenantModel{
				BaseModel: model.BaseModel{
					CreatedBy: 0,
				},
				TenantID: 1,
			},
			Name:        "系统管理员",
			Code:        "admin",
			Type:        1, // 系统预设
			Status:      1, // 启用
			Description: "系统预设管理员角色，拥有所有权限",
		},
	}

	if err := db.Create(&roles).Error; err != nil {
		return err
	}

	log.Println("角色数据初始化完成")
	return nil
}

// initAdminUser 初始化管理员账号
func initAdminUser(db *gorm.DB) error {
	var count int64
	if err := db.Model(&model.User{}).Where("tenant_id = ?", 1).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		log.Println("管理员账号已存在，跳过初始化")
		return nil
	}

	// 生成密码哈希
	passwordHash, err := bcrypt.HashPassword("admin123")
	if err != nil {
		return err
	}

	admin := model.User{
		TenantModel: model.TenantModel{
			BaseModel: model.BaseModel{
				CreatedBy: 0,
			},
			TenantID: 1,
		},
		Username:     "admin",
		PasswordHash: passwordHash,
		Name:         "系统管理员",
		Phone:        "13800138000",
		Email:        "admin@example.com",
		Status:       1, // 启用
		DeptID:       0,
	}

	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	log.Println("管理员账号初始化完成 (username: admin, password: admin123)")
	return nil
}
