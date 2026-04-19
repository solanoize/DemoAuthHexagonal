package user

import (
	"demoauthhexagonal/src/core/domain"
	"demoauthhexagonal/src/core/port"

	"gorm.io/gorm"
)

type userRepository struct {
	DB *gorm.DB
}

func (u *userRepository) IsExist(user domain.User) bool {
	var count int64 = 0

	err := u.DB.Model(&UserEntity{}).Where("email = ? OR username = ?", user.Email, user.Username).Count(&count).Error

	if err != nil {
		return false
	}

	return count > 0
}

func (u *userRepository) Create(user domain.User) (domain.User, error) {
	userEnitity := ToUserEntity(user)
	err := u.DB.Create(&userEnitity).Error
	user = ToDomainUser(userEnitity)

	return user, err
}

func (u *userRepository) Delete(id uint) error {
	return u.DB.Delete(&UserEntity{}, id).Error
}

func (u *userRepository) FindAll(page, limit int, username, email string, isActive *bool) ([]domain.User, error) {
	var usersEntity []UserEntity
	var users []domain.User

	query := u.DB.Model(&UserEntity{})

	// filter conditional
	if email != "" {
		query = query.Where("email = ?", email)
	}

	if username != "" {
		query = query.Where("username = ?", username)
	}

	if isActive != nil {
		query = query.Where("is_active = ?", isActive)
	}

	// pagination
	offset := (page - 1) * limit

	err := query.
		Limit(limit).
		Offset(offset).
		Find(&usersEntity).Error

	if err != nil {
		return nil, err
	}

	for _, e := range usersEntity {
		users = append(users, ToDomainUser(e))
	}

	return users, nil
}

func (u *userRepository) FindByEmail(email string) (domain.User, error) {
	userEntity := UserEntity{}
	err := u.DB.First(&userEntity, "email = ?", email).Error
	return ToDomainUser(userEntity), err
}

func (u *userRepository) FindByUsername(username string) (domain.User, error) {
	userEntity := UserEntity{}
	err := u.DB.First(&userEntity, "username = ?", username).Error
	return ToDomainUser(userEntity), err
}

func (u *userRepository) Update(user domain.User) (domain.User, error) {
	userEntity := ToUserEntity(user)
	err := u.DB.Save(&userEntity).Error
	return ToDomainUser(userEntity), err
}

func NewUserRepository(db *gorm.DB) port.UserRepository {
	return &userRepository{DB: db}
}
