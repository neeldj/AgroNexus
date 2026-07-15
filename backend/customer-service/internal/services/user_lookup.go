package services

import "database/sql"

type UserLookupService struct {
	db *sql.DB
}

func NewUserLookupService(db *sql.DB) *UserLookupService {
	return &UserLookupService{
		db: db,
	}
}

func (s *UserLookupService) GetFarmerIDByUserID(userID string) (string, error) {
	var farmerID string

	err := s.db.QueryRow(
		`SELECT id FROM farmers WHERE user_id = ?`,
		userID,
	).Scan(&farmerID)

	if err != nil {
		return "", err
	}

	return farmerID, nil
}