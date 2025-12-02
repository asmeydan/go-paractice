package repository

import (
	"go_auth/model"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindAll() ([]model.User, error)
	Create(*model.User) error
	FindByID(uint) (*model.User, error)
	FindByEmail(string) (*model.User, error)
	Update(*model.User) error
	Delete(uint) error
}

type GormUserRepository struct {
	db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) UserRepository {
	return &GormUserRepository{db: db}
}

func (r *GormUserRepository) FindAll() ([]model.User, error) {
	var users []model.User
	err := r.db.Find(&users).Error
	return users, err
}

func (r *GormUserRepository) Create(u *model.User) error {
	return r.db.Create(u).Error
}

func (r *GormUserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *GormUserRepository) Update(u *model.User) error {
	return r.db.Save(u).Error
}

func (r *GormUserRepository) Delete(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

func (r *GormUserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
