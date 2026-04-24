package iot

import (
	"beesoft.ink/application/charge/app/model/iot"
	"errors"
	"time"
)

type DeviceLogService struct {
	*BaseService
}

func NewDeviceLogService() *DeviceLogService {
	return &DeviceLogService{
		BaseService: NewBaseService(),
	}
}

func (s *DeviceLogService) Create(log *iot.DeviceLog) error {
	_, err := s.db.Insert(log)
	return err
}

func (s *DeviceLogService) GetByID(id uint64) (*iot.DeviceLog, error) {
	log := &iot.DeviceLog{}
	has, err := s.db.ID(id).Get(log)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, errors.New("device log not found")
	}
	return log, nil
}

func (s *DeviceLogService) GetByDeviceID(deviceID uint, offset, limit int) ([]*iot.DeviceLog, error) {
	var logs []*iot.DeviceLog
	err := s.db.Where("device_id = ?", deviceID).
		OrderBy("timestamp DESC").
		Limit(limit, offset).
		Find(&logs)
	return logs, err
}

func (s *DeviceLogService) GetByEventType(eventType iot.EventType, offset, limit int) ([]*iot.DeviceLog, error) {
	var logs []*iot.DeviceLog
	err := s.db.Where("event_type = ?", eventType).
		OrderBy("timestamp DESC").
		Limit(limit, offset).
		Find(&logs)
	return logs, err
}

func (s *DeviceLogService) GetByTimeRange(startTime, endTime time.Time, offset, limit int) ([]*iot.DeviceLog, error) {
	var logs []*iot.DeviceLog
	err := s.db.Where("timestamp BETWEEN ? AND ?", startTime, endTime).
		OrderBy("timestamp DESC").
		Limit(limit, offset).
		Find(&logs)
	return logs, err
}

func (s *DeviceLogService) Delete(id uint64) error {
	_, err := s.db.ID(id).Delete(&iot.DeviceLog{})
	return err
}
