package port

import (
	"demoauthhexagonal/src/core/domain"
)

type UserRepository interface {
	FindAll(page, limit int, email, username string, isActive *bool) ([]domain.User, error)
	FindByUsername(username string) (domain.User, error)
	FindByEmail(email string) (domain.User, error)
	IsExist(user domain.User) bool
	Create(user domain.User) (domain.User, error)
	Update(user domain.User) (domain.User, error)
	Delete(id uint) error
}

type UserUseCase interface {
	SignUp(email, username, firstName, lastName, password string) (domain.User, error)
	UpdateProfile(firstName, lastName string) (domain.User, error)
	Deactivate(email, username string) (domain.User, error)
	Activate(email, username string) (domain.User, error)

	GenerateJWTToken(authClaims domain.AuthClaims) (string, error)
	VerifyJWTToken(token string) (domain.AuthClaims, error)
	HashPassword(user *domain.User) error
	ComparePassword(user domain.User, incomingPassword string) error
	Register(user domain.User) (domain.User, error)
	SignIn(email, password string) (string, error)
}
