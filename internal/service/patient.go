package service

import (
	"agnos/internal/entities"
	"agnos/internal/interfaces"
	"errors"
)

type PatientService struct {
	db interfaces.PatientRepository
}

func NewPatientService(db interfaces.PatientRepository) interfaces.PatientService {
	return &PatientService{
		db: db,
	}
}

func (s *PatientService) SearchPatientByHospital(hospital string, id string) (*entities.Patient, error) {
	if hospital == "" {
		return nil, errors.New("missing staff hospital information")
	}

	patient, err := s.db.SearchPatient(hospital, id)
	if err != nil {
		return nil, err
	}

	return patient, nil
}