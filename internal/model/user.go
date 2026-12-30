package model

type User struct {
	ID           int    `db:"id"`
	Login        string `db:"login"`
	PasswordHash string `db:"password_hash"`
}

type UserAuthRequestPayload struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required,max=30"`
}

type UserAuthResponsePayload struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}
