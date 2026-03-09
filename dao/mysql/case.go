package mysql

import "zesty/model"

func CheckCaseExist(caseID string) error {
	sqlStr := "select count(id) from test_cases where case_id=?"
	var count int
	if err := db.Get(&count, sqlStr, caseID); err != nil {
		return err
	}
	if count > 0 {
		return ErrorCaseExist
	}
	return nil
}

func InsertCase(p *model.ParamCase) error {
	sqlStr := "insert into test_cases(case_id,user_id,case_name,test_category,case_type,module,priority,is_public,case_content) values(?,?,?,?,?,?,?,?,?)"
	_, err := db.Exec(sqlStr, p.CaseID, p.UserID, p.CaseName, p.TestCategory, p.CaseType, p.Module, p.Priority, p.IsPublic, p.CaseContent)
	if err != nil {
		return err
	}
	return nil
}
