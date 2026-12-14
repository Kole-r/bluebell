package logic

import (
	"errors"

	"bluebell/dao/mysql"
	"bluebell/models"
	"bluebell/pkg/jwt"
	"bluebell/pkg/snowflake"

	"gorm.io/gorm"
)

var ErrUserExists = errors.New("用户名已存在")

func SignUp(p *models.ParamSignUp) error {
	// 1.判断用户存不存在
	exist, err := mysql.CheckUserExist(p.Username)
	if err != nil {
		return err
	}
	if exist {
		return ErrUserExists
	}

	// 2.如果不存在，生成UID，保存进数据库
	userID := snowflake.GenID()
	u := &models.User{
		UserID:   userID,
		Username: p.Username,
		Password: p.Password,
	}
	// 3.保存进数据库

	return mysql.InsertUser(u)
}

// Login 登录逻辑

var (
	ErrUserNotFound    = errors.New("用户不存在")
	ErrInvalidPassword = errors.New("密码错误")
)
// Login 登录逻辑
func Login(p *models.ParamLogin) (aToken,rToken string,err error) {
	user, err := mysql.GetUserByUsername(p.Username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", ErrUserNotFound
	}
	if err != nil {
		return "", "", err
	}
	if user.Password != mysql.EncryptPassword(p.Password) {
		return "", "", ErrInvalidPassword
	}
	return jwt.GenToken(user.UserID, user.Username)
}

var ErrInvalidToken = jwt.ErrInvalidToken

func RefreshToken(p *models.ParamRefreshToken) (string, string, error) {
	return jwt.RefreshToken(p.AccessToken, p.RefreshToken)
}
