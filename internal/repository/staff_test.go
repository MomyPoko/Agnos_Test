package repository_test

import (
	"agnos/internal/config"
	"agnos/internal/entities"
	"agnos/internal/interfaces"
	"agnos/internal/repository"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var testStaffRepo interfaces.StaffRepository

func TestConnectDB(t *testing.T) {
	cfg, err := config.LoadConfig()
	assert.NoError(t, err)

	db, err := config.ConnectPostgresDB(cfg.PostgresDSN)
	assert.NoError(t, err)

	schema, err := os.ReadFile("../schemas/schema.sql")
	assert.NoError(t, err)

	_, err = db.Exec(string(schema))
	assert.NoError(t, err)

	testStaffRepo = repository.NewStaffRepository(db)
}

func TestRegisterStaff(t *testing.T)  {
	TestConnectDB(t)

	t.Run("PASS - create new staff", func(t *testing.T) {
		randoNStr := fmt.Sprintf("%d", time.Now().UnixNano())
     
        input := entities.Staff{
            Username: randoNStr,
            Password: "hashed-password",
            Hospital: "hospital_a",
        }

        err := testStaffRepo.CreateStaff(input)
        assert.NoError(t, err)
    })

	t.Run("FAIL - duplicate staff", func(t *testing.T) {
		username := fmt.Sprintf("dup_%d", time.Now().UnixNano())

        input1 := entities.Staff{
            Username: username,
            Password: "pass1",
            Hospital: "hospital_a",
        }
        input2 := entities.Staff{
            Username: username, 
            Password: "pass2",
            Hospital: "hospital_b",
        }

		err1 := testStaffRepo.CreateStaff(input1)
		assert.NoError(t, err1)

		err2 := testStaffRepo.CreateStaff(input2)
		assert.Error(t, err2)
	})
}

func TestFindStaffByUsernameAndHospital(t *testing.T) {
	t.Run("Pass - Found staff", func(t *testing.T) {
		username := fmt.Sprintf("dup_%d", time.Now().UnixNano())

		input := entities.Staff{
			Username: username,
			Password: "pass123",
			Hospital: "hospital_a",
		}

		err := testStaffRepo.CreateStaff(input)
		assert.NoError(t, err)

		staff, err := testStaffRepo.FindStaffByUsernameAndHospital(input.Username, input.Hospital)
		assert.NoError(t, err)
		assert.NotNil(t, staff)
		assert.Equal(t, input.Username, staff.Username)
		assert.Equal(t, input.Hospital, staff.Hospital)
	})

	t.Run("Fail - Not found staff", func(t *testing.T) {
		staff, err := testStaffRepo.FindStaffByUsernameAndHospital("not_exist_user", "hospital_a")
		assert.NoError(t, err)
		assert.Nil(t, staff)
	})
}