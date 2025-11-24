package service_test

import (
	"agnos/internal/entities"
	"agnos/internal/service"
	mockpkg "agnos/pkg/mock"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSearchPatientByHospital(t *testing.T) {
	testMockDB := mockpkg.NewMockPatientRepository()
	testService := service.NewPatientService(testMockDB)

	t.Run("PASS - found patient", func(t *testing.T) {
		data := &entities.Patient{
			FirstNameTH: "โจ",
			LastNameTH:  "ไบเดน",
		}

		testMockDB.On("SearchPatient", "hospital_a", "123").
			Return(data, nil)

		res, err := testService.SearchPatientByHospital("hospital_a", "123")

		assert.NoError(t, err)
		assert.Equal(t, data, res)

		testMockDB.AssertExpectations(t)
	})

	t.Run("FAIL - missing hospital", func(t *testing.T) {
		patient, err := testService.SearchPatientByHospital("", "123")

		assert.Error(t, err)
		assert.Nil(t, patient)
		assert.Contains(t, err.Error(), "missing staff hospital")
	})

	t.Run("FAIL - repository error", func(t *testing.T) {
		testMockDB.
			On("SearchPatient", "hospital_a", "999").
			Return(nil, errors.New("external error"))

		res, err := testService.SearchPatientByHospital("hospital_a", "999")

		assert.Error(t, err)
		assert.Nil(t, res)
		assert.Contains(t, err.Error(), "external error")
	})
}