package domain

type TokenAuth struct {
	Token string
}

type AuthClaims struct {
	Email    string
	Username string
	Exp      int64
	Iat      int64
}
