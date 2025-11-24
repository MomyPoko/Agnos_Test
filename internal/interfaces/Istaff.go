package interfaces

import "agnos/internal/entities"

type StaffRepository interface {
	CreateStaff(input entities.Staff) error
	FindStaffByUsernameAndHospital(username, hospital string) (*entities.Staff, error)
}

type StaffService interface {
	Register(input entities.RegisterInput) error
	Login(input entities.LoginInput) (string, error)
}