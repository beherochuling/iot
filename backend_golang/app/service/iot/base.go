package iot

import (
	"beesoft.ink/application/charge/app/g"
	"xorm.io/xorm"
)

type BaseService struct {
	db *xorm.Engine
}

func NewBaseService() *BaseService {
	return &BaseService{
		db: g.DB(),
	}
}

func (s *BaseService) GetDB() *xorm.Engine {
	return s.db
}
