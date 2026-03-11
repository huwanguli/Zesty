package logic

import (
	"encoding/json"
	"zesty/dao/mysql"
	"zesty/model"
)

// AddCase 添加用例
func AddCase(p *model.ParamCase) error {
	if err := mysql.CheckCaseExist(p.CaseID); err != nil {
		return err
	}
	return mysql.InsertCase(p)
}

// GetCaseList 获取用例列表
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

// GetCaseDetailByCaseID 获取用例详情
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

// UpdateCase 更新用例
func UpdateCase(caseID, role string, userID int, updateFields map[string]any) (data *model.Case, err error) {
	// 先根据 caseID 获取用例详情，判断权限
	caseDetail, err := GetCaseDetailByCaseID(caseID, role, userID)
	if err != nil {
		return nil, err
	}
	data = &model.Case{
		CaseID:       caseDetail.CaseID,
		UserID:       caseDetail.UserID,
		UserName:     caseDetail.UserName,
		CaseName:     caseDetail.CaseName,
		TestCategory: caseDetail.TestCategory,
		CaseType:     caseDetail.CaseType,
		SuiteID:      caseDetail.SuiteID,
		Priority:     caseDetail.Priority,
		IsPublic:     caseDetail.IsPublic,
		CaseContent:  caseDetail.CaseContent,
	}
	if err := updateSpecifiedFields(data, updateFields); err != nil {
		return nil, ErrorUpdateCaseFailed
	}
	return data, mysql.UpdateCase(data)
}

// DeleteCase 删除用例
func DeleteCase(caseID, role string, userID int) error {
	_, err := GetCaseDetailByCaseID(caseID, role, userID)
	if err != nil {
		return err
	}

	return mysql.DeleteCase(caseID)
}

// updateSpecifiedFields updates the specified fields of a Case struct based on the provided updateFields map. It returns an error if any field is invalid or if the value type does not match the expected type for that field.
func updateSpecifiedFields(data *model.Case, updateFields map[string]any) error {
	for field, value := range updateFields {
		switch field {
		case "case_name":
			if v, ok := value.(string); ok {
				data.CaseName = v
			} else {
				return ErrorInvalidUpdateField
			}
		case "test_category":
			if v, ok := value.(string); ok {
				data.TestCategory = v
			} else {
				return ErrorInvalidUpdateField
			}
		case "case_type":
			if v, ok := value.(string); ok {
				data.CaseType = v
			} else {
				return ErrorInvalidUpdateField
			}
		case "SuiteID":
			if v, ok := value.(string); ok {
				data.SuiteID = v
			} else {
				return ErrorInvalidUpdateField
			}
		case "priority":
			if v, ok := value.(string); ok {
				data.Priority = v
			} else {
				return ErrorInvalidUpdateField
			}
		case "is_public":
			if v, ok := value.(int); ok {
				data.IsPublic = v
			} else {
				return ErrorInvalidUpdateField
			}
		case "case_content":
			contentBytes, err := json.Marshal(value)
			if err != nil {
				return ErrorInvalidUpdateField
			}
			data.CaseContent = contentBytes
		default:
			return ErrorInvalidUpdateField
		}
	}
	return nil
}
