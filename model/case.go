package model

import "encoding/json"

type Case struct {
	CaseID       string          `json:"case_id" db:"case_id"`
	UserID       int             `json:"user_id" db:"user_id"`
	UserName     string          `json:"user_name" db:"username"`
	CaseName     string          `json:"case_name" db:"case_name"`
	TestCategory string          `json:"test_category" db:"test_category"`
	CaseType     string          `json:"case_type" db:"case_type"`
	SuiteID      string          `json:"suite_id" db:"suite_id"`
	Priority     string          `json:"priority" db:"priority"`
	IsPublic     int             `json:"is_public" db:"is_public"`
	CaseContent  json.RawMessage `json:"case_content" db:"case_content"`
}
