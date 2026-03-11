package model

type ApiUserDetail struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Token    string `json:"token"`
}

type ApiCaseDetail struct {
	CaseID       string `json:"case_id"`
	UserID       int    `json:"user_id"`
	CaseName     string `json:"case_name"`
	TestCategory string `json:"test_category"`
	CaseType     string `json:"case_type"`
	SuiteID      string `json:"suite_id"`
	Priority     string `json:"priority"`
	IsPublic     int    `json:"is_public"`
	CaseContent  []byte `json:"case_content"`
}

type ApiSuiteDetail struct {
	SuiteID       string `json:"suite_id" db:"suite_id"`
	UserID        int    `json:"user_id" db:"user_id"`
	Username      string `json:"username" `
	SuiteName     string `json:"suite_name" db:"suite_name"`
	ParentSuiteID string `json:"parent_suite_id" db:"parent_suite_id"`
	Description   string `json:"description" db:"description"`
	IsPublic      int    `json:"is_public" db:"is_public"`

	// CreatedAt     time.Time `json:"created_at"`
	// UpdatedAt     time.Time `json:"updated_at"`
}
