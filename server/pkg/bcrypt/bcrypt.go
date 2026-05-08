package bcrypt

import (
	"golang.org/x/crypto/bcrypt"
)

// DefaultCost 默认哈希计算成本
type DefaultCost struct{}

const (
	// MinCost 最小成本
	MinCost = bcrypt.MinCost
	// MaxCost 最大成本
	MaxCost = bcrypt.MaxCost
	// DefaultCost bcrypt 默认成本
	DefaultCostValue = bcrypt.DefaultCost
)

// HashPassword 生成密码哈希
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), DefaultCostValue)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// HashPasswordWithCost 使用指定成本生成密码哈希
func HashPasswordWithCost(password string, cost int) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// CheckPassword 验证密码与哈希是否匹配
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// IsHashed 检查字符串是否已经是 bcrypt 哈希格式
func IsHashed(str string) bool {
	// bcrypt 哈希以 $2a$, $2b$, $2x$, $2y$ 开头
	return len(str) == 60 && (str[:4] == "$2a$" || str[:4] == "$2b$" || str[:4] == "$2x$" || str[:4] == "$2y$")
}
