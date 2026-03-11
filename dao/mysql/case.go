package mysql

import (
	"zesty/model"
)

// CheckCaseExist checks if a test case with the given caseID already exists in the database.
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

// InsertCase inserts a new test case into the database using the provided parameters.
func InsertCase(p *model.ParamCase) error {
	sqlStr := "insert into test_cases(case_id,user_id,case_name,test_category,case_type,suite_id,priority,is_public,case_content) values(?,?,?,?,?,?,?,?,?)"
	_, err := db.Exec(sqlStr, p.CaseID, p.UserID, p.CaseName, p.TestCategory, p.CaseType, p.SuiteId, p.Priority, p.IsPublic, p.CaseContent)
	if err != nil {
		return err
	}
	return nil
}

// GetAllCases retrieves a paginated list of all test cases from the database, including the username of the case creator.
func GetAllCases(page, size int64) (cases []*model.Case, err error) {
	sqlStr := `SELECT tc.case_id, tc.user_id, tc.case_name, tc.test_category, tc.case_type, tc.suite_id, tc.priority, tc.is_public, tc.case_content, su.username
               FROM test_cases tc
               LEFT JOIN sys_users su ON su.id = tc.user_id
               ORDER BY tc.created_at DESC
               LIMIT ?, ?`

	cases = make([]*model.Case, 0)
	err = db.Select(&cases, sqlStr, (page-1)*size, size)
	return
}

// GetCasesByUserID retrieves a paginated list of test cases that are either created by the specified user or are public, including the username of the case creator.
func GetCasesByUserID(page, size int64, userID int) (cases []*model.Case, err error) {
	sqlStr := `SELECT tc.case_id, tc.user_id, tc.case_name, tc.test_category, tc.case_type, tc.suite_id, tc.priority, tc.is_public, tc.case_content, su.username
			   FROM test_cases tc
			   LEFT JOIN sys_users su ON su.id = tc.user_id
			   WHERE tc.user_id = ? OR tc.is_public = 1
			   ORDER BY tc.created_at DESC
			   LIMIT ?, ?`

	cases = make([]*model.Case, 0)
	err = db.Select(&cases, sqlStr, userID, (page-1)*size, size)
	return
}

// GetCaseDetailByCaseID retrieves the details of a specific test case by its caseID, including the username of the case creator.
func GetCaseDetailByCaseID(caseID string) (caseDetail *model.Case, err error) {
	sqlStr := `SELECT tc.case_id, tc.user_id, tc.case_name, tc.test_category, tc.case_type, tc.suite_id, tc.priority, tc.is_public, tc.case_content, su.username
			   FROM test_cases tc
			   LEFT JOIN sys_users su ON su.id = tc.user_id
			   WHERE tc.case_id = ?`
	caseDetail = &model.Case{}
	err = db.Get(caseDetail, sqlStr, caseID)
	return
}

// UpdateCase updates the details of an existing test case in the database based on the provided newCase information.
func UpdateCase(newCase *model.Case) (err error) {
	sqlStr := `UPDATE test_cases
			   SET case_name = ?, test_category = ?, case_type = ?, suite_id = ?, priority = ?, is_public = ?, case_content = ?
			   WHERE case_id = ?`
	_, err = db.Exec(sqlStr, newCase.CaseName, newCase.TestCategory, newCase.CaseType, newCase.SuiteID, newCase.Priority, newCase.IsPublic, newCase.CaseContent, newCase.CaseID)
	return
}

// DeleteCase deletes a test case from the database based on the provided caseID.
func DeleteCase(caseID string) (err error) {
	sqlStr := `DELETE FROM test_cases WHERE case_id = ?`
	_, err = db.Exec(sqlStr, caseID)
	return
}
