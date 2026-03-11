package mysql

import (
	"database/sql"
	"errors"
	"zesty/model"
	"zesty/pkg/md5"
)

// CheckUserExist 检查用户是否存在
func CheckUserExist(username string) error {
	sqlStr := "select count(id) from sys_users where username=?"
	var count int
	if err := db.Get(&count, sqlStr, username); err != nil {
		return err
	}
	if count > 0 {
		return ErrorUserExist
	}
	return nil
}

// InsertUser 插入用户
func InsertUser(user *model.User) error {
	sqlStr := "insert into sys_users(username,password,role) values(?,?,?)"
	user.Password = md5.MD5Encrypt(user.Password)
	_, err := db.Exec(sqlStr, user.Username, user.Password, user.Role)
	return err
}

// Login 登录, 即检查用户名和密码是否正确, 若正确则将用户ID和角色写入传入的user对象中
func Login(user *model.User) error {
	trueUser := &model.User{}
	sqlStr := "select id,username,password,role from sys_users where username=? "
	Password := md5.MD5Encrypt(user.Password)
	err := db.Get(trueUser, sqlStr, user.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrorUserNotExist
		}
		return err
	}
	if trueUser.Password != Password {
		return ErrorInvalidPassword
	}
	user.UserID = trueUser.UserID
	user.Role = trueUser.Role
	return nil
}
