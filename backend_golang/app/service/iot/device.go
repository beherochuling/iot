package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	"errors"
	"time"
)

type DeviceService struct {
	*BaseService
}

func NewDeviceService() *DeviceService {
	return &DeviceService{
		BaseService: NewBaseService(),
	}
}

func (s *DeviceService) Create(device *iot.Device) error {
	_, err := s.db.Insert(device)
	return err
}

func (s *DeviceService) GetByID(id uint) (*iot.Device, error) {
	device := &iot.Device{}
	has, err := s.db.ID(id).Get(device)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("device not found")
	}
	return device, nil
}

func (s *DeviceService) Update(device *iot.Device) error {
	_, err := s.db.ID(device.ID).Update(device)
	return err
}

func (s *DeviceService) Delete(id uint) error {
	_, err := s.db.ID(id).Delete(&iot.Device{})
	return err
}

func (s *DeviceService) List(offset, limit int) ([]*iot.Device, error) {
	var devices []*iot.Device
	err := s.db.Limit(limit, offset).Find(&devices)
	return devices, err
}

func (s *DeviceService) GetByHomeID(homeID uint) ([]*iot.Device, error) {
	var devices []*iot.Device
	err := s.db.Where("home_id = ?", homeID).Find(&devices)
	return devices, err
}

func (s *DeviceService) GetByRoomID(roomID uint) ([]*iot.Device, error) {
	var devices []*iot.Device
	err := s.db.Where("room_id = ?", roomID).Find(&devices)
	return devices, err
}

func (s *DeviceService) UpdateStatus(id uint, status iot.DeviceStatus) error {
	now := time.Now()
	_, err := s.db.ID(id).Update(&iot.Device{
		Status:   status,
		LastSeen: &now,
	})
	return err
}

func (s *DeviceService) GetByType(deviceType iot.DeviceType) ([]*iot.Device, error) {
	var devices []*iot.Device
	err := s.db.Where("type = ?", deviceType).Find(&devices)
	return devices, err
}
