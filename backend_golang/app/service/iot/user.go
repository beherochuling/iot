package iot

import (
	"beesoft.ink/application/charge/app/g"
	"beesoft.ink/application/charge/app/model/iot"
	"errors"
)

type UserService struct {
	*BaseService
}

func NewUserService() *UserService {
	return &UserService{
		BaseService: NewBaseService(),
	}
}

func (s *UserService) Create(user *iot.User) error {
	_, err := s.db.Insert(user)
	return err
}

func (s *UserService) GetByID(id uint) (*iot.User, error) {
	user := &iot.User{}
	has, err := s.db.ID(id).Get(user)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) GetByEmail(email string) (*iot.User, error) {
	user := &iot.User{}
	has, err := s.db.Where("email = ?", email).Get(user)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserService) Update(user *iot.User) error {
	_, err := s.db.ID(user.ID).Update(user)
	return err
}

func (s *UserService) Delete(id uint) error {
	_, err := s.db.ID(id).Delete(&iot.User{})
	return err
}

func (s *UserService) List(offset, limit int) ([]iot.User, error) {
	var users []iot.User
	err := g.DB().Limit(limit, offset).Find(&users)
	return users, err
}
