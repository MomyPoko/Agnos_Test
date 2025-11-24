package service_test

import (
	"agnos/internal/config"
	"agnos/internal/entities"
	"agnos/internal/service"
	mockpkg "agnos/pkg/mock"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLoginStaff(t *testing.T) {
	testMockDB := mockpkg.NewMockStaffRepository()
	cfg, _ := config.LoadConfig()
	tokenManager := service.NewTokenManager(cfg.SecretKey)

	testService := service.NewStaffService(testMockDB, cfg, tokenManager)

	t.Run("PASS - login success", func(t *testing.T) {

		input := entities.LoginInput{
			Username: "mostaff",
			Password: "123456",
			Hospital: "hospital_a",
		}

		hashedPassword, _ := service.HashPassword(input.Password)

		testMockDB.On("FindStaffByUsernameAndHospital", input.Username, input.Hospital).
			Return(&entities.Staff{
				Username: input.Username,
				Password: hashedPassword,
				Hospital: input.Hospital,
			}, nil)

		token, err := testService.Login(input)

		assert.NoError(t, err)
		assert.NotEmpty(t, token)

		testMockDB.AssertExpectations(t)
	})

	t.Run("FAIL - staff not found", func(t *testing.T) {

		input := entities.LoginInput{
			Username: "notfoundstaff",
			Password: "123",
			Hospital: "hospital_a",
		}

		testMockDB.On("FindStaffByUsernameAndHospital", input.Username, input.Hospital).
			Return(nil, nil)

		token, err := testService.Login(input)

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "user not found")
	})

	t.Run("FAIL - wrong password", func(t *testing.T) {

		input := entities.LoginInput{
			Username: "wrongpass",
			Password: "123456",
			Hospital: "hospital_a",
		}

		hashedPassword, _ := service.HashPassword("otherpassword")

		testMockDB.On("FindStaffByUsernameAndHospital", input.Username, input.Hospital).
			Return(&entities.Staff{
				Username: input.Username,
				Password: hashedPassword,
				Hospital: input.Hospital,
			}, nil)

		token, err := testService.Login(input)

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "invalid password")
	})

	t.Run("FAIL - database error", func(t *testing.T) {

		input := entities.LoginInput{
			Username: "moerror",
			Password: "1234",
			Hospital: "hospital_a",
		}

		testMockDB.On("FindStaffByUsernameAndHospital", input.Username, input.Hospital).
			Return(nil, errors.New("db error"))

		token, err := testService.Login(input)

		assert.Error(t, err)
		assert.Empty(t, token)
		assert.Contains(t, err.Error(), "user not found")
	})
}