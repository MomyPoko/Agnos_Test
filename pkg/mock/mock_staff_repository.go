package mock

import (
	"agnos/internal/entities"

	"github.com/stretchr/testify/mock"
)

type MockStaffRepository struct {
	mock.Mock
}

func NewMockStaffRepository() *MockStaffRepository {
	return &MockStaffRepository{}
}

func (m *MockStaffRepository) CreateStaff(input entities.Staff) error {
	args := m.Called(input)
	return args.Error(0)
}

func (m *MockStaffRepository) FindStaffByUsernameAndHospital(username, hospital string) (*entities.Staff, error) {
	args := m.Called(username, hospital)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Staff), args.Error(1)
}