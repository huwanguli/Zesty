package logic

import (
	"zesty/dao/mysql"
	"zesty/model"
	"zesty/pkg/jwt"
)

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

func Login(p *model.ParamLogin) (*model.User, error) {
	user := &model.User{
		Username: p.Username,
		Password: p.Password,
	}
	if err := mysql.Login(user); err != nil {
		return nil, err
	}
	token, err := jwt.GenToken(user.UserID, user.Username, user.Role)
	if err != nil {
		return nil, err
	}
	user.Token = token
	return user, nil
}
