package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	"errors"
)

type HomeService struct {
	*BaseService
}

func NewHomeService() *HomeService {
	return &HomeService{
		BaseService: NewBaseService(),
	}
}

func (s *HomeService) Create(home *iot.Home) error {
	_, err := s.db.Insert(home)
	return err
}

func (s *HomeService) GetByID(id uint) (*iot.Home, error) {
	home := &iot.Home{}
	has, err := s.db.ID(id).Get(home)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("home not found")
	}
	return home, nil
}

func (s *HomeService) Update(home *iot.Home) error {
	_, err := s.db.ID(home.ID).Update(home)
	return err
}

func (s *HomeService) Delete(id uint) error {
	_, err := s.db.ID(id).Delete(&iot.Home{})
	return err
}

func (s *HomeService) List(offset, limit int) ([]*iot.Home, error) {
	var homes []*iot.Home
	err := s.db.Limit(limit, offset).Find(&homes)
	return homes, err
}

func (s *HomeService) GetByUserID(userID uint) ([]*iot.Home, error) {
	var homes []*iot.Home
	err := s.db.Table("iot_home").
		Join("INNER", "iot_user_home", "iot_home.id = iot_user_home.home_id").
		Where("iot_user_home.user_id = ?", userID).
		Find(&homes)
	return homes, err
}
