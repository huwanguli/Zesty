package logic

import (
	"zesty/dao/mysql"
	"zesty/model"
)

func AddCase(p *model.ParamCase) error {
	if err := mysql.CheckCaseExist(p.CaseID); err != nil {
		return err
	}
	return mysql.InsertCase(p)
}
