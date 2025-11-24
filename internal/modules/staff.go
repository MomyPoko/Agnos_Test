package modules

import (
	"agnos/internal/config"
	"agnos/internal/handler"
	"agnos/internal/interfaces"
	"agnos/internal/repository"
	"agnos/internal/service"
	"database/sql"
)

type StaffModule struct {
	Handler *handler.StaffHandler
	TokenManager interfaces.TokenManager
}

func NewStaffModule(db *sql.DB, cfg config.AppConfig) *StaffModule {
	tokenManager := service.NewTokenManager(cfg.SecretKey)

	repository := repository.NewStaffRepository(db)
	service := service.NewStaffService(repository, cfg, tokenManager)
	handler := handler.NewStaffHandler(service)

	return &StaffModule{
		Handler: handler,
		TokenManager: tokenManager,
	}
}