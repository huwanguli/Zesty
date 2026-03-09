package model

type User struct {
	UserID   int    `db:"id" `
	Username string `db:"username"`
	Password string `db:"password"`
	Role     string `db:"role"`
	Token    string
}
