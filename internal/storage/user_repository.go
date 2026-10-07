package storage

import (
	"github.com/hachahine/go_drive/internal/model"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	err := r.db.Create(user).Error
	return err
}

func (r *UserRepository) FindByEmail(email string) error {
	err := r.db.Model(&model.User{}).Where("email = ?", email).Error
	return err

}
