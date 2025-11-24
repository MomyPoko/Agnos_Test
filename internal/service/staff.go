package service

import (
	"agnos/internal/config"
	"agnos/internal/interfaces"
)

type StaffService struct {
	db 				interfaces.StaffRepository
	config			config.AppConfig
	tokenManager	interfaces.TokenManager
}

func NewStaffService(db interfaces.StaffRepository, cfg config.AppConfig, token interfaces.TokenManager) interfaces.StaffService {
	
	// tokenManager := NewTokenManager(cfg.SecretKey)
	return &StaffService{
		db: db,
		config: cfg,
		tokenManager: token,
	}
}