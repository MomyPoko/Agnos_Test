package service

import (
	"agnos/internal/entities"
	"fmt"
)

func (s *StaffService) Login(input entities.LoginInput) (string, error) {
	staff, err := s.db.FindStaffByUsernameAndHospital(input.Username, input.Hospital)
	if err != nil || staff == nil {
		return "", fmt.Errorf("user not found")
	}

	if err := VerifyHashPassword(input.Password, staff.Password); err != nil {
		return "", fmt.Errorf("invalid password")
	}

	token, err := s.tokenManager.CreateToken(staff.Username, staff.Hospital, s.config.TokenDuration)
	if err != nil {
		return "", fmt.Errorf("failed to create token: %w", err)
	}

	return token, nil
}