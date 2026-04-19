package user

import (
	"demoauthhexagonal/src/core/domain"
	"demoauthhexagonal/src/core/port"
	"demoauthhexagonal/src/settings"
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	Log            *log.Logger
	Config         settings.App
	UserRepository port.UserRepository
}

func (a *userUseCase) Activate(email string, username string) (domain.User, error) {
	panic("unimplemented")
}

func (a *userUseCase) Deactivate(email string, username string) (domain.User, error) {
	panic("unimplemented")
}

func (a *userUseCase) SignUp(email string, username string, firstName string, lastName string, password string) (domain.User, error) {
	panic("unimplemented")
}

func (a *userUseCase) UpdateProfile(firstName string, lastName string) (domain.User, error) {
	panic("unimplemented")
}

func (a *userUseCase) SignIn(email string, password string) (string, error) {
	user := domain.User{Email: email, Password: password}

	if !a.UserRepository.IsExist(user) {
		return "", errors.New("User not registered.")
	}

	user, err := a.UserRepository.FindByEmail(email)
	if err != nil {
		return "", errors.New("Invalid your email.")
	}

	err = a.ComparePassword(user, password)
	if err != nil {
		return "", errors.New("Invalid your password.")
	}

	token, err := a.GenerateJWTToken(domain.AuthClaims{
		Email:    user.Email,
		Username: user.Username,
	})
	if err != nil {
		a.Log.Println(err.Error())
		return "", errors.New("Generate token failed.")
	}

	return token, nil
}

func (a *userUseCase) Register(user domain.User) (domain.User, error) {
	if a.UserRepository.IsExist(user) {
		return domain.User{}, errors.New("User already registered.")
	}

	if a.HashPassword(&user) != nil {
		return domain.User{}, errors.New("Password can't be hashing.")
	}

	user, err := a.UserRepository.Create(user)
	if err != nil {
		a.Log.Println(err.Error())
		return user, errors.New("Register failed, please try again later.")
	}

	return user, nil

}

func (a *userUseCase) ComparePassword(user domain.User, incomingPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(incomingPassword))
}

func (a *userUseCase) HashPassword(user *domain.User) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	user.Password = string(hash)
	return err
}

func (a *userUseCase) GenerateJWTToken(authClaims domain.AuthClaims) (string, error) {
	claims := jwt.MapClaims{
		"email":    authClaims.Email,
		"username": authClaims.Username,
		"exp":      time.Now().Add(time.Hour * 1024).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(a.Config.SecretKey))
	if err != nil {
		a.Log.Println(err.Error())
		return "", err
	}

	return signedToken, nil
}

func (a *userUseCase) VerifyJWTToken(token string) (domain.AuthClaims, error) {
	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("Invalid signing method")
		}

		return []byte(a.Config.SecretKey), nil
	})

	if err != nil {
		a.Log.Println(err.Error())
		return domain.AuthClaims{}, err
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok || !parsedToken.Valid {
		return domain.AuthClaims{}, errors.New("Invalid token")
	}

	return domain.AuthClaims{
		Email:    claims["email"].(string),
		Username: claims["username"].(string),
		Exp:      int64(claims["exp"].(float64)),
		Iat:      int64(claims["iat"].(float64)),
	}, nil
}

func NewUserUseCase(log *log.Logger, config settings.App, userRepository port.UserRepository) port.UserUseCase {
	return &userUseCase{
		Log:            log,
		Config:         config,
		UserRepository: userRepository,
	}
}
