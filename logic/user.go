package logic

import (
	"zesty/dao/mysql"
	"zesty/model"
	"zesty/pkg/jwt"
)

// Register 注册
func Register(p *model.ParamRegister) error {
	if err := mysql.CheckUserExist(p.Username); err != nil {
		return err
	}
	user := &model.User{
		Username: p.Username,
		Password: p.Password,
		Role:     p.Role,
	}
	return mysql.InsertUser(user)
}

// Login 登录
func Login(p *model.ParamLogin) (*model.User, error) {
	user := &model.User{
		Username: p.Username,
		Password: p.Password,
	}
	if err := mysql.Login(user); err != nil {
		return nil, err
	}
	// 生成 JWT token
	token, err := jwt.GenToken(user.UserID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}
	user.Token = token
	return user, nil
}
