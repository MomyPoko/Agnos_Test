package modules

import (
	"agnos/internal/config"
	"agnos/internal/handler"
	"agnos/internal/repository"
	"agnos/internal/service"
)

type PatientModule struct {
	Handler *handler.PatientHandler
}

func NewPatientModule(cfg config.AppConfig) *PatientModule {
	repository := repository.NewPatientRepository()
	service := service.NewPatientService(repository)
	handler := handler.NewPatientHandler(service)

	return &PatientModule{
		Handler: handler,
	}
}