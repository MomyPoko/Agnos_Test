package repository

import (
	"agnos/internal/entities"
	"agnos/internal/interfaces"
	"database/sql"
)

type StaffRepository struct {
	db *sql.DB
}

func NewStaffRepository(db *sql.DB) interfaces.StaffRepository {
	return &StaffRepository{db: db}
}

func (r StaffRepository) CreateStaff(input entities.Staff) error {
	query := `
	insert into staffs (username, password, hospital)
		values ($1, $2, $3)	
	`

	_, err := r.db.Exec(query, input.Username, input.Password, input.Hospital)
	if err != nil {
		return err
	}

	return nil
}

func (r StaffRepository) FindStaffByUsernameAndHospital(username, hospital string) (*entities.Staff, error) {
	query := `
	select * from staffs 
		where username = $1 and hospital = $2
	`

	var staff entities.Staff
	err := r.db.QueryRow(query, username, hospital).Scan(
		&staff.ID, &staff.Username, &staff.Password, &staff.Hospital, &staff.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &staff, nil
}