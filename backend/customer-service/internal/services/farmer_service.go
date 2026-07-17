package services

import (
	"database/sql"

	"github.com/google/uuid"

	"github.com/agronexus/customer-service/internal/models"
)

type FarmerService struct {
	db *sql.DB
}

func NewFarmerService(db *sql.DB) *FarmerService {
	return &FarmerService{
		db: db,
	}
}

func (s *FarmerService) GetFarmerProfile(farmerID string) (*models.FarmerProfile, error) {

	var farmer models.FarmerProfile

	err := s.db.QueryRow(`
		SELECT
			id,
			name,
			email,
			phone,
			address,
			village,
			district,
			state
		FROM farmers
		WHERE id=?
	`, farmerID).Scan(
		&farmer.ID,
		&farmer.Name,
		&farmer.Email,
		&farmer.Phone,
		&farmer.Address,
		&farmer.Village,
		&farmer.District,
		&farmer.State,
	)

	if err != nil {
		return nil, err
	}

	return &farmer, nil
}

func (s *FarmerService) GetLandPlots(farmerID string) ([]models.LandPlot, error) {

	rows, err := s.db.Query(`
		SELECT
			id,
			survey_number,
			village,
			district,
			acreage_ha,
			crop_type
		FROM land_plots
		WHERE farmer_id=?
	`, farmerID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var plots []models.LandPlot

	for rows.Next() {

		var plot models.LandPlot

		err := rows.Scan(
			&plot.ID,
			&plot.SurveyNumber,
			&plot.Village,
			&plot.District,
			&plot.AcreageHa,
			&plot.CropType,
		)

		if err != nil {
			return nil, err
		}

		plots = append(plots, plot)
	}

	return plots, nil
}

func (s *FarmerService) CreateProfileUpdateRequest(
	req models.ProfileUpdateRequest,
) error {

	id := uuid.New().String()

	_, err := s.db.Exec(`
		INSERT INTO profile_update_requests(
			id,
			farmer_id,
			field_name,
			current_value,
			requested_value,
			status
		)
		VALUES(?,?,?,?,?,'Pending')
	`,
		id,
		req.FarmerID,
		req.FieldName,
		req.CurrentValue,
		req.RequestedValue,
	)

	return err
}

func (s *FarmerService) GetFarmerIDByUserID(userID string) (string, error) {
    var farmerID string

    err := s.db.QueryRow(
        "SELECT id FROM farmers WHERE user_id = ?",
        userID,
    ).Scan(&farmerID)

    return farmerID, err
}