package interfaces

import "agnos/internal/entities"

type PatientRepository interface {
    SearchPatient(hospital string, id string) (*entities.Patient, error)
}

type PatientService interface {
    SearchPatientByHospital(hospital string, id string) (*entities.Patient, error)
}