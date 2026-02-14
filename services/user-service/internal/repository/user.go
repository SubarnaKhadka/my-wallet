package repository

import (
	"context"
	"errors"
	"my-wallet/services/user-service/internal/model"
	"strings"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (model.User, error)
	FindById(ctx context.Context, id uint32) (model.User, error)
	DeleteById(ctx context.Context, id uint32) (model.User, error)
	FindAll(ctx context.Context) ([]model.User, error)
	Create(ctx context.Context, user model.User) (model.User, error)
	Update(ctx context.Context, user model.User) (model.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	result := r.db.WithContext(ctx).Where("email = ?", email).First(&user)
	return user, result.Error
}

func (r *userRepository) FindById(ctx context.Context, id uint32) (model.User, error) {
	var user model.User
	result := r.db.WithContext(ctx).First(&user, id)
	return user, result.Error
}

func (r *userRepository) DeleteById(ctx context.Context, id uint32) (model.User, error) {
	var user model.User
	result := r.db.WithContext(ctx).Delete(&user, id)
	return user, result.Error
}

func (r *userRepository) FindAll(ctx context.Context) ([]model.User, error) {
	var users []model.User
	result := r.db.WithContext(ctx).Find(&users)
	return users, result.Error
}

func (r *userRepository) Create(ctx context.Context, user model.User) (model.User, error) {
	result := r.db.WithContext(ctx).Create(&user)

	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "duplicate key") {
			return model.User{}, errors.New("email already exists")
		}
		return model.User{}, result.Error
	}
	return user, nil
}

func (r *userRepository) Update(ctx context.Context, user model.User) (model.User, error) {
	result := r.db.WithContext(ctx).Save(&user)
	return user, result.Error
}
