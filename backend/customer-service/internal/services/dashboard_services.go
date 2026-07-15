package services

import (
	"database/sql"

	"github.com/agrisompo/customer-service/internal/models"
)

type DashboardService struct {
	db *sql.DB
}

func NewDashboardService(
	db *sql.DB,
) *DashboardService {

	return &DashboardService{
		db: db,
	}
}

func (s *DashboardService) GetDashboard(
	farmerID string,
) (*models.DashboardResponse, error) {

	var dashboard models.DashboardResponse

	err := s.db.QueryRow(`
		SELECT COUNT(*)
		FROM policies
		WHERE farmer_id = ?
		AND status != 'Cancelled'
	`, farmerID).Scan(&dashboard.ActivePolicies)

	if err != nil {
		return nil, err
	}

	err = s.db.QueryRow(`
		SELECT COUNT(*)
		FROM claims c
		JOIN policies p
			ON p.id = c.policy_id
		WHERE p.farmer_id = ?
	`, farmerID).Scan(&dashboard.ClaimsCount)

	if err != nil {
		return nil, err
	}

	err = s.db.QueryRow(`
		SELECT COUNT(*)
		FROM notifications
		WHERE farmer_id = ?
		AND is_read = 0
	`, farmerID).Scan(&dashboard.UnreadNotifications)

	if err != nil {
		return nil, err
	}

	err = s.db.QueryRow(`
		SELECT COUNT(*)
		FROM reports r
		JOIN land_plots lp
			ON lp.id = r.land_plot_id
		WHERE lp.farmer_id = ?
	`, farmerID).Scan(&dashboard.ReportsCount)

	if err != nil {
		return nil, err
	}

	return &dashboard, nil
}
