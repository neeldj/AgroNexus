package services

import (
	"database/sql"

	"github.com/agronexus/customer-service/internal/models"
)

type ReportService struct {
	db *sql.DB
}

func NewReportService(db *sql.DB) *ReportService {
	return &ReportService{
		db: db,
	}
}

func (s *ReportService) GetReportsByFarmer(
	farmerID string,
) ([]models.Report, error) {

	rows, err := s.db.Query(`
		SELECT
			r.id,
			r.land_plot_id,
			r.file_path,
			r.generated_by,
			r.created_at
		FROM reports r
		JOIN land_plots lp
			ON lp.id = r.land_plot_id
		WHERE lp.farmer_id = ?
		ORDER BY r.created_at DESC
	`, farmerID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var reports []models.Report

	for rows.Next() {

		var report models.Report

		err := rows.Scan(
			&report.ID,
			&report.LandPlotID,
			&report.FilePath,
			&report.GeneratedBy,
			&report.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		reports = append(reports, report)
	}

	return reports, nil
}

func (s *ReportService) GetFarmerIDByUserID(userID string) (string, error) {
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