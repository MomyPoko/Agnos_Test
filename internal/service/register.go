package service

import (
	"agnos/internal/entities"
	"errors"
	"fmt"
)

func (s *StaffService) Register(input entities.RegisterInput) error {
	existingStaff, err := s.db.FindStaffByUsernameAndHospital(input.Username, input.Hospital)
	if err == nil && existingStaff != nil {
		return errors.New("staff already registered")
	}

	hashedPassword, err := HashPassword(input.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	input.Password = hashedPassword

	staff := entities.Staff{
        Username: input.Username,
        Password: hashedPassword,
        Hospital: input.Hospital,
    }

	if err := s.db.CreateStaff(staff); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}