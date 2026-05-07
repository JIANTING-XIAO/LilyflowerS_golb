package repository

import (
	"lily_blog/lily_back/internal/model"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("username = ? AND status = ?", username, 1).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
