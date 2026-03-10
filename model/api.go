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
	Module       string `json:"module"`
	Priority     string `json:"priority"`
	IsPublic     int    `json:"is_public"`
	CaseContent  []byte `json:"case_content"`
}
