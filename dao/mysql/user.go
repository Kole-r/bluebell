package mysql

import (
	"bluebell/models"
	"crypto/md5"
	"encoding/hex"
	"fmt"
)

const secret = "bluebell"

// CheckUserExist 检查用户是否存在
func CheckUserExist(username string) (bool, error) {
	fmt.Println("Checking if user exists:", username)
	var count int64
	err := db.Table("users").
		Where("username = ?", username).
		Count(&count).Error
	if err != nil {
		fmt.Println("Failed to check user existence:", err)
		return false, err
	}
	return count > 0, nil
}

// InsertUser 插入用户数据
func InsertUser(u *models.User) error {
	//加密密码
	u.Password = EncryptPassword(u.Password)
	// 插入数据
	return db.Table("users").Create(u).Error
}

// encryptPassword 加密密码
func EncryptPassword(password string) string {
	// 这里可以使用你喜欢的加密算法，比如 bcrypt、scrypt 等
	h := md5.New()
	h.Write([]byte(secret + password))
	return hex.EncodeToString(h.Sum(nil))

}

// GetUserByUsername 按用户名查询用户
func GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := db.Table("users").Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
