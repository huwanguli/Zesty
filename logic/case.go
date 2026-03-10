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

func GetCaseList(page, size int64, role string, userid int) ([]*model.Case, error) {
	data := make([]*model.Case, 0)
	var err error
	if role == "admin" {
		data, err = mysql.GetAllCases(page, size)
		if err != nil {
			return nil, err
		}
	} else {
		data, err = mysql.GetCasesByUserID(page, size, userid)
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

func GetCaseDetailByCaseID(caseID, userRole string, userID int) (*model.Case, error) {
	caseDetail, err := mysql.GetCaseDetailByCaseID(caseID)
	if err != nil {
		return nil, err
	}
	if caseDetail == nil {
		return nil, mysql.ErrorCaseNotExist
	}
	if caseDetail.UserID != userID && caseDetail.IsPublic == 0 && userRole != "admin" {
		return nil, mysql.ErrorNoPermission
	}
	return caseDetail, nil
}
