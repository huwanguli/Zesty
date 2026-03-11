package mysql

import "zesty/model"

func CheckSuiteIDExist(suiteID string) error {
	sqlStr := `SELECT COUNT(id) FROM test_suites WHERE suite_id = ?`
	var count int
	if err := db.Get(&count, sqlStr, suiteID); err != nil {
		return err
	}
	if count > 0 {
		return ErrorSuiteExist
	}
	return nil
}

func AddSuite(p *model.ParamSuite) error {
	sqlStr := `INSERT INTO test_suites(suite_id, user_id, suite_name, parent_suite_id, description, is_public) VALUES (?, ?, ?, ?, ?,?)`
	_, err := db.Exec(sqlStr, p.SuiteID, p.UserID, p.SuiteName, p.ParentSuiteID, p.Description, p.IsPublic)
	if err != nil {
		return err
	}
	return nil
}

// GetAllSuites retrieves a paginated list of all test suites from the database, including the username of the case creator.
func GetAllSuites(page, size int64) (suites []*model.Suite, err error) {
	sqlStr := `SELECT ts.suite_id, ts.user_id, ts.suite_name, ts.parent_suite_id, ts.description, ts.is_public, su.username
               FROM test_suites ts
               LEFT JOIN sys_users su ON su.id = ts.user_id
               ORDER BY ts.created_at DESC
               LIMIT ?, ?`

	suites = make([]*model.Suite, 0)
	err = db.Select(&suites, sqlStr, (page-1)*size, size)
	return
}

// GetAllSuitesByUserID  根据用户ID获取用例集列表，包含用户创建的用例集和公开的用例集
func GetAllSuitesByUserID(page, size int64, userID int) (suites []*model.Suite, err error) {
	sqlStr := `SELECT ts.suite_id, ts.user_id, ts.suite_name, ts.parent_suite_id, ts.description, ts.is_public, su.username
               FROM test_suites ts
               LEFT JOIN sys_users su ON su.id = ts.user_id
               WHERE ts.user_id = ? OR ts.is_public = 1
               ORDER BY ts.created_at DESC
               LIMIT ?, ?`

	suites = make([]*model.Suite, 0)
	err = db.Select(&suites, sqlStr, userID, (page-1)*size, size)
	return
}

func GetCasesBySuiteIDs(suiteID string) (cases []string, err error) {
	sqlStr := `SELECT case_id FROM test_cases WHERE suite_id = ?`
	err = db.Select(&cases, sqlStr, suiteID)
	return
}
