package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	"errors"
)

type AutomationService struct {
	*BaseService
}

func NewAutomationService() *AutomationService {
	return &AutomationService{
		BaseService: NewBaseService(),
	}
}

func (s *AutomationService) Create(automation *iot.Automation) error {
	_, err := s.db.Insert(automation)
	return err
}

func (s *AutomationService) GetByID(id uint) (*iot.Automation, error) {
	automation := &iot.Automation{}
	has, err := s.db.ID(id).Get(automation)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("automation not found")
	}
	return automation, nil
}

func (s *AutomationService) Update(automation *iot.Automation) error {
	_, err := s.db.ID(automation.ID).Update(automation)
	return err
}

func (s *AutomationService) Delete(id uint) error {
	_, err := s.db.ID(id).Delete(&iot.Automation{})
	return err
}

func (s *AutomationService) List(offset, limit int) ([]*iot.Automation, error) {
	var automations []*iot.Automation
	err := s.db.Limit(limit, offset).Find(&automations)
	return automations, err
}

func (s *AutomationService) GetByHomeID(homeID uint) ([]*iot.Automation, error) {
	var automations []*iot.Automation
	err := s.db.Where("home_id = ?", homeID).Find(&automations)
	return automations, err
}

func (s *AutomationService) GetEnabled() ([]*iot.Automation, error) {
	var automations []*iot.Automation
	err := s.db.Where("enabled = ?", true).Find(&automations)
	return automations, err
}

func (s *AutomationService) ToggleEnabled(id uint) error {
	automation, err := s.GetByID(id)
	if err != nil {
		return err
	}
	automation.Enabled = !automation.Enabled
	return s.Update(automation)
}
