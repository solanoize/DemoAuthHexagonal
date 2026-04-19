package user

import (
	"database/sql"
	"demoauthhexagonal/src/core/domain"
	"demoauthhexagonal/src/core/port"

	"gorm.io/gorm"
)

type userRepository struct {
	DB *gorm.DB
}

func (u *userRepository) IsExist(email string) bool {
	var count int64 = 0

	err := u.DB.Model(&UserEntity{}).Where("email = ?", email).Count(&count).Error

	if err != nil {
		return false
	}

	return count > 0
}

func (u *userRepository) IsUsernameAndEmailExist(email, username string) bool {
	var count int64 = 0

	err := u.DB.Model(&UserEntity{}).Where("email = ? OR username = ?", email, username).Count(&count).Error

	if err != nil {
		return false
	}

	return count > 0
}

func (u *userRepository) Create(email, username, password, firstName, lastName string, isActive bool) (domain.User, error) {
	userEntity := UserEntity{
		Email:     email,
		Username:  username,
		Password:  password,
		FirstName: firstName,
		LastName:  lastName,
		IsActive:  isActive,
	}

	err := u.DB.Create(&userEntity).Error
	if err != nil {
		return domain.User{}, err
	}

	return domain.User{
		ID:        userEntity.ID,
		Username:  userEntity.Username,
		Email:     userEntity.Email,
		Password:  userEntity.Password,
		FirstName: userEntity.FirstName,
		LastName:  userEntity.LastName,
		IsActive:  userEntity.IsActive,
		CreatedAt: userEntity.CreatedAt,
		UpdatedAt: userEntity.UpdatedAt,
		DeletedAt: sql.NullTime(userEntity.DeletedAt),
	}, nil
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

func (u *userRepository) Update(email, firstName, lastName string) (domain.User, error) {

	userEntity := UserEntity{
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
	}

	err := u.DB.Save(&userEntity).Error
	if err != nil {
		return domain.User{}, err
	}

	return domain.User{
		ID:        userEntity.ID,
		Username:  userEntity.Username,
		Email:     userEntity.Email,
		Password:  userEntity.Password,
		FirstName: userEntity.FirstName,
		LastName:  userEntity.LastName,
		IsActive:  userEntity.IsActive,
		CreatedAt: userEntity.CreatedAt,
		UpdatedAt: userEntity.UpdatedAt,
		DeletedAt: sql.NullTime(userEntity.DeletedAt),
	}, nil
}

func NewUserRepository(db *gorm.DB) port.UserRepository {
	return &userRepository{DB: db}
}
