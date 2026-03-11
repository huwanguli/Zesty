package model

type Suite struct {
	SuiteID       string `json:"suite_id" db:"suite_id"`
	UserID        int    `json:"user_id" db:"user_id"`
	UserName      string `json:"user_name" db:"username"`
	SuiteName     string `json:"suite_name" db:"suite_name"`
	ParentSuiteID string `json:"parent_suite_id" db:"parent_suite_id"`
	Description   string `json:"description" db:"description"`
	IsPublic      int    `json:"is_public" db:"is_public"`

	// CreatedAt     time.Time `json:"created_at"`
	// UpdatedAt     time.Time `json:"updated_at"`
}
