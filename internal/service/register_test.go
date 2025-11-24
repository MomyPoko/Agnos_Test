package service_test

import (
	"agnos/internal/config"
	"agnos/internal/entities"
	"agnos/internal/service"
	mockpkg "agnos/pkg/mock"
	"testing"

	"github.com/stretchr/testify/assert"
	testifymock "github.com/stretchr/testify/mock"
)

func TestRegisterStaff(t *testing.T) {
	testMockDB := mockpkg.NewMockStaffRepository()
	cfg, _ := config.LoadConfig()
	tokenManager := service.NewTokenManager(cfg.SecretKey)

	testService := service.NewStaffService(testMockDB, cfg, tokenManager)

	t.Run("PASS - register new staff", func(t *testing.T) {

		input := entities.RegisterInput{
			Username: "testuser",
			Password: "password123",
			Hospital: "hospital_a",
		}

		testMockDB.On("FindStaffByUsernameAndHospital", input.Username, input.Hospital).
			Return(nil, nil)

		testMockDB.On("CreateStaff", testifymock.AnythingOfType("entities.Staff")).
			Return(nil)

		err := testService.Register(input)
		assert.NoError(t, err)

		testMockDB.AssertExpectations(t)
	})

	t.Run("FAIL - duplicate staff", func(t *testing.T) {
		staff := entities.RegisterInput{
			Username: "duplicateStaff",
			Password: "123456",
			Hospital: "hospital_a",
		}

		testMockDB.On("FindStaffByUsernameAndHospital", staff.Username, staff.Hospital).
			Return(&entities.Staff{Username: staff.Username}, nil)

		err := testService.Register(staff)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "staff already registered")
	})
}