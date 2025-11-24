package repository

import (
	"agnos/internal/entities"
	"agnos/internal/interfaces"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type PatientRepository struct{}

func NewPatientRepository() interfaces.PatientRepository {
	return &PatientRepository{}
}

func (r *PatientRepository) SearchPatient(hospital, id string) (*entities.Patient, error) {
	var url string

	switch hospital {
	case "hospital_a":
		url = fmt.Sprintf("http://mock_hospital_a:1080/patient/search/%s", id)
	default:
		return nil, errors.New("you don't have permission form this hospital")
	}

	information_res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to search hospital: %w", err)
	}
	defer information_res.Body.Close()

	var res entities.Patient
	if err := json.NewDecoder(information_res.Body).Decode(&res); err != nil {
		return nil, fmt.Errorf("invalid patient json data: %w", err)
	}

	return &res, nil
}