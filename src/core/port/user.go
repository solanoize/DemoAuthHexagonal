package port

import (
	"demoauthhexagonal/src/core/domain"
)

type UserRepository interface {
	FindAll(page, limit int, email, username string, isActive *bool) ([]domain.User, error)
	FindByUsername(username string) (domain.User, error)
	FindByEmail(email string) (domain.User, error)
	IsExist(email string) bool
	IsUsernameAndEmailExist(email, username string) bool
	Create(email, username, password, firstName, lastName string, isActive bool) (domain.User, error)
	Update(email, firstName, lastName string) (domain.User, error)
	Delete(id uint) error
}

type UserUseCase interface {
	SignUp(email, username, firstName, lastName, password string) (domain.User, error)
	UpdateProfile(firstName, lastName string) (domain.User, error)
	Deactivate(email, username string) (domain.User, error)
	Activate(email, username string) (domain.User, error)

	GenerateJWTToken(email, username string) (string, error)
	VerifyJWTToken(token string) (domain.AuthClaims, error)
	HashPassword(password string) (string, error)
	ComparePassword(currentPassword string, incomingPassword string) error
	Register(email, username, firstName, lastName, password string) (domain.User, error)
	SignIn(email, password string) (string, error)
}
