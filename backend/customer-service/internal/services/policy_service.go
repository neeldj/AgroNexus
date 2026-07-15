package services

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/agrisompo/customer-service/internal/models"
)

type PolicyService struct {
	db *sql.DB
}

func NewPolicyService(db *sql.DB) *PolicyService {
	return &PolicyService{
		db: db,
	}
}

func (s *PolicyService) GetPoliciesByFarmer(
	farmerID string,
) ([]models.Policy, error) {

	query := `
	SELECT
		id,
		policy_number,
		crop_type,
		plan_type,
		coverage_level,
		premium_amount,
		coverage_amount,
		status,
		start_date,
		end_date,
		land_plot_id
	FROM policies
	WHERE farmer_id = ?
	ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query, farmerID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var policies []models.Policy

	for rows.Next() {

		var p models.Policy

		err := rows.Scan(
			&p.ID,
			&p.PolicyNumber,
			&p.CropType,
			&p.PlanType,
			&p.CoverageLevel,
			&p.PremiumAmount,
			&p.CoverageAmount,
			&p.Status,
			&p.StartDate,
			&p.EndDate,
			&p.LandPlotID,
		)

		if err != nil {
			return nil, err
		}

		policies = append(policies, p)
	}

	return policies, nil
}

func (s *PolicyService) GetPolicyByID(
	policyID string,
) (*models.Policy, error) {

	query := `
	SELECT
		id,
		policy_number,
		crop_type,
		plan_type,
		coverage_level,
		premium_amount,
		coverage_amount,
		status,
		start_date,
		end_date,
		land_plot_id
	FROM policies
	WHERE id = ?
	`

	var p models.Policy

	err := s.db.QueryRow(
		query,
		policyID,
	).Scan(
		&p.ID,
		&p.PolicyNumber,
		&p.CropType,
		&p.PlanType,
		&p.CoverageLevel,
		&p.PremiumAmount,
		&p.CoverageAmount,
		&p.Status,
		&p.StartDate,
		&p.EndDate,
		&p.LandPlotID,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (s *PolicyService) CreateChangeRequest(
	req models.PolicyChangeRequest,
) error {

	query := `
	INSERT INTO policy_change_requests
	(
		id,
		policy_id,
		request_type,
		current_value,
		requested_value,
		reason
	)
	VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(
		query,
		req.ID,
		req.PolicyID,
		req.RequestType,
		req.CurrentValue,
		req.RequestedValue,
		req.Reason,
	)

	return err
}

func (s *PolicyService) CreateCancellationRequest(
	req models.CancellationRequest,
) error {

	query := `
	INSERT INTO policy_cancellation_requests
	(
		id,
		policy_id,
		reason
	)
	VALUES (?, ?, ?)
	`

	_, err := s.db.Exec(
		query,
		req.ID,
		req.PolicyID,
		req.Reason,
	)

	return err
}

// GetAllPolicies returns all policies with farmer and plot details (for underwriter)
func (s *PolicyService) GetAllPolicies() ([]models.FullPolicy, error) {

	query := `
	SELECT
		p.id,
		p.farmer_id,
		f.name,
		p.land_plot_id,
		lp.survey_number,
		p.policy_number,
		p.crop_type,
		p.plan_type,
		p.coverage_level,
		COALESCE(p.insurance_options, ''),
		COALESCE(p.agency_name, ''),
		COALESCE(p.agent_name, ''),
		p.premium_amount,
		p.coverage_amount,
		p.status,
		p.start_date,
		p.end_date,
		p.created_at,
		p.updated_at
	FROM policies p
	LEFT JOIN farmers f ON p.farmer_id = f.id
	LEFT JOIN land_plots lp ON p.land_plot_id = lp.id
	ORDER BY p.created_at DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []models.FullPolicy

	for rows.Next() {
		var p models.FullPolicy
		err := rows.Scan(
			&p.ID,
			&p.FarmerID,
			&p.FarmerName,
			&p.LandPlotID,
			&p.SurveyNumber,
			&p.PolicyNumber,
			&p.CropType,
			&p.PlanType,
			&p.CoverageLevel,
			&p.InsuranceOptions,
			&p.AgencyName,
			&p.AgentName,
			&p.PremiumAmount,
			&p.CoverageAmount,
			&p.Status,
			&p.StartDate,
			&p.EndDate,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		policies = append(policies, p)
	}

	return policies, nil
}

// CreatePolicy creates a new insurance policy (for underwriter)
func (s *PolicyService) CreatePolicy(req models.CreatePolicyRequest) (string, error) {
	id := "policy-" + fmt.Sprintf("%03d", time.Now().UnixMilli()%10000)
	policyNumber := "POL-" + time.Now().Format("2006") + "-" + fmt.Sprintf("%03d", time.Now().UnixMilli()%1000)

	query := `
	INSERT INTO policies
	(
		id, farmer_id, land_plot_id, policy_number,
		crop_type, plan_type, coverage_level, insurance_options,
		agency_name, agent_name, start_date, end_date,
		premium_amount, coverage_amount, status
	)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := s.db.Exec(
		query,
		id, req.FarmerID, req.LandPlotID, policyNumber,
		req.CropType, req.PlanType, req.CoverageLevel, req.InsuranceOptions,
		req.AgencyName, req.AgentName, req.StartDate, req.EndDate,
		req.PremiumAmount, req.CoverageAmount, req.Status,
	)

	if err != nil {
		return "", err
	}

	return id, nil
}

// UpdatePolicy updates an existing policy (for underwriter)
func (s *PolicyService) UpdatePolicy(id string, req models.UpdatePolicyRequest) error {

	query := `
	UPDATE policies SET
		crop_type = ?,
		plan_type = ?,
		coverage_level = ?,
		insurance_options = ?,
		agency_name = ?,
		agent_name = ?,
		start_date = ?,
		end_date = ?,
		premium_amount = ?,
		coverage_amount = ?,
		status = ?
	WHERE id = ?
	`

	result, err := s.db.Exec(
		query,
		req.CropType, req.PlanType, req.CoverageLevel, req.InsuranceOptions,
		req.AgencyName, req.AgentName, req.StartDate, req.EndDate,
		req.PremiumAmount, req.CoverageAmount, req.Status,
		id,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// GetAllFarmers returns all farmers (for underwriter dropdowns)
func (s *PolicyService) GetAllFarmers() ([]map[string]string, error) {
	rows, err := s.db.Query(`SELECT id, name FROM farmers ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var farmers []map[string]string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		farmers = append(farmers, map[string]string{"id": id, "name": name})
	}
	return farmers, nil
}

// GetPlotsByFarmer returns land plots for a farmer (for underwriter dropdowns)
func (s *PolicyService) GetPlotsByFarmer(farmerID string) ([]map[string]string, error) {
	rows, err := s.db.Query(`SELECT id, survey_number, crop_type FROM land_plots WHERE farmer_id = ? ORDER BY survey_number`, farmerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plots []map[string]string
	for rows.Next() {
		var id, survey, crop string
		if err := rows.Scan(&id, &survey, &crop); err != nil {
			return nil, err
		}
		plots = append(plots, map[string]string{"id": id, "survey_number": survey, "crop_type": crop})
	}
	return plots, nil
}

func (s *PolicyService) GetFarmerIDByUserID(userID string) (string, error) {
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
