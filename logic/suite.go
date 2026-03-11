package logic

import (
	"zesty/dao/mysql"
	"zesty/model"
)

func AddSuite(p *model.ParamSuite) error {
	// 1.检查用例集名称是否存在
	if err := mysql.CheckSuiteIDExist(p.SuiteID); err != nil {
		return err
	}
	// 2.添加用例集
	return mysql.AddSuite(p)
}

// GetSuiteList 获取用例列表
func GetSuiteList(page, size int64, role string, userid int) ([]*model.Suite, error) {
	data := make([]*model.Suite, 0)
	var err error
	if role == "admin" {
		data, err = mysql.GetAllSuites(page, size)
		if err != nil {
			return nil, err
		}
	} else {
		data, err = mysql.GetAllSuitesByUserID(page, size, userid)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}
