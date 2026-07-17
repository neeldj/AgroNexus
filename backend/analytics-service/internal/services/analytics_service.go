package services

import (
	"database/sql"
	"fmt"

	"github.com/agronexus/analytics-service/internal/models"
)

// AnalyticsService handles policy analytics operations
type AnalyticsService struct {
	db *sql.DB
}

// NewAnalyticsService creates a new analytics service
func NewAnalyticsService(db *sql.DB) *AnalyticsService {
	return &AnalyticsService{db: db}
}

// GetPolicyOverview returns aggregated policy statistics
func (s *AnalyticsService) GetPolicyOverview() (*models.PolicyOverview, error) {
	overview := &models.PolicyOverview{}

	// Get total count
	var total int
	err := s.db.QueryRow("SELECT COUNT(*) FROM policies").Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get total policies: %w", err)
	}
	overview.TotalPolicies = total

	// Get accepted count
	err = s.db.QueryRow("SELECT COUNT(*) FROM policies WHERE status = 'Accepted'").Scan(&overview.AcceptedCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get accepted count: %w", err)
	}

	// Get estimates & binders count
	err = s.db.QueryRow("SELECT COUNT(*) FROM policies WHERE status = 'Estimates & Binders'").Scan(&overview.EstimatesCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get estimates count: %w", err)
	}

	// Get open changes count
	err = s.db.QueryRow("SELECT COUNT(*) FROM policies WHERE status = 'Open Changes'").Scan(&overview.OpenChangesCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get open changes count: %w", err)
	}

	// Get cancelled count
	err = s.db.QueryRow("SELECT COUNT(*) FROM policies WHERE status = 'Cancelled'").Scan(&overview.CancelledCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get cancelled count: %w", err)
	}

	// Get total premium
	var totalPremium sql.NullFloat64
	err = s.db.QueryRow("SELECT SUM(premium_amount) FROM policies").Scan(&totalPremium)
	if err != nil {
		return nil, fmt.Errorf("failed to get total premium: %w", err)
	}
	overview.TotalPremium = totalPremium.Float64

	return overview, nil
}

// GetFilteredPolicies returns policies matching the filter criteria with pagination
func (s *AnalyticsService) GetFilteredPolicies(filter *models.PolicyFilter) (*models.PolicyListResponse, error) {
	// Set default pagination
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PageSize == 0 {
		filter.PageSize = 10
	}

	// Build query
	query := `
		SELECT 
			p.id, p.policy_number, f.name, f.state, f.district,
			p.crop_type, p.plan_type, p.coverage_level, p.insurance_options,
			p.agency_name, p.agent_name, p.premium_amount, p.coverage_amount,
			p.status, p.start_date, p.end_date
		FROM policies p
		JOIN farmers f ON p.farmer_id = f.id
		WHERE 1=1
	`

	var args []interface{}
	args = s.addFilterConditions(&query, filter)

	// Get total count
	countQuery := `
		SELECT COUNT(*)
		FROM policies p
		JOIN farmers f ON p.farmer_id = f.id
		WHERE 1=1
	`
	s.addFilterConditions(&countQuery, filter)

	var totalCount int
	err := s.db.QueryRow(countQuery, args...).Scan(&totalCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Add pagination
	offset := (filter.Page - 1) * filter.PageSize
	query += fmt.Sprintf(" LIMIT %d OFFSET %d", filter.PageSize, offset)

	// Execute query
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query policies: %w", err)
	}
	defer rows.Close()

	var policies []models.PolicyResponse
	for rows.Next() {
		var p models.PolicyResponse
		err := rows.Scan(
			&p.ID, &p.PolicyNumber, &p.InsuredName, &p.State, &p.District,
			&p.CropType, &p.PlanType, &p.CoverageLevel, &p.InsuranceOptions,
			&p.AgencyName, &p.AgentName, &p.PremiumAmount, &p.CoverageAmount,
			&p.Status, &p.StartDate, &p.EndDate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy: %w", err)
		}
		policies = append(policies, p)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating policies: %w", err)
	}

	totalPages := (totalCount + filter.PageSize - 1) / filter.PageSize

	return &models.PolicyListResponse{
		Policies:   policies,
		Total:      totalCount,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

// Helper function to add filter conditions to the query
func (s *AnalyticsService) addFilterConditions(query *string, filter *models.PolicyFilter) []interface{} {
	var args []interface{}

	if filter.Status != "" {
		*query += " AND p.status = ?"
		args = append(args, filter.Status)
	}

	if filter.CropType != "" {
		*query += " AND p.crop_type = ?"
		args = append(args, filter.CropType)
	}

	if filter.PlanType != "" {
		*query += " AND p.plan_type = ?"
		args = append(args, filter.PlanType)
	}

	if filter.State != "" {
		*query += " AND f.state = ?"
		args = append(args, filter.State)
	}

	if filter.District != "" {
		*query += " AND f.district = ?"
		args = append(args, filter.District)
	}

	if filter.CoverageLevel != "" {
		*query += " AND p.coverage_level = ?"
		args = append(args, filter.CoverageLevel)
	}

	if filter.InsuranceOptions != "" {
		*query += " AND p.insurance_options LIKE ?"
		args = append(args, "%"+filter.InsuranceOptions+"%")
	}

	return args
}

// GetRecentPolicies returns the most recent policies
func (s *AnalyticsService) GetRecentPolicies(limit int) ([]models.PolicyResponse, error) {
	query := `
		SELECT 
			p.id, p.policy_number, f.name, f.state, f.district,
			p.crop_type, p.plan_type, p.coverage_level, p.insurance_options,
			p.agency_name, p.agent_name, p.premium_amount, p.coverage_amount,
			p.status, p.start_date, p.end_date
		FROM policies p
		JOIN farmers f ON p.farmer_id = f.id
		ORDER BY p.created_at DESC
		LIMIT ?
	`

	rows, err := s.db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent policies: %w", err)
	}
	defer rows.Close()

	var policies []models.PolicyResponse
	for rows.Next() {
		var p models.PolicyResponse
		err := rows.Scan(
			&p.ID, &p.PolicyNumber, &p.InsuredName, &p.State, &p.District,
			&p.CropType, &p.PlanType, &p.CoverageLevel, &p.InsuranceOptions,
			&p.AgencyName, &p.AgentName, &p.PremiumAmount, &p.CoverageAmount,
			&p.Status, &p.StartDate, &p.EndDate,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan policy: %w", err)
		}
		policies = append(policies, p)
	}

	return policies, nil
}

// GetFilterOptions returns all available filter options
func (s *AnalyticsService) GetFilterOptions() (*models.FilterOptionsResponse, error) {
	options := &models.FilterOptionsResponse{}

	// Get statuses
	statuses := []string{"Accepted", "Estimates & Binders", "Open Changes", "Cancelled"}
	options.Statuses = statuses

	// Get crop types
	rows, err := s.db.Query("SELECT DISTINCT crop_type FROM policies ORDER BY crop_type")
	if err != nil {
		return nil, fmt.Errorf("failed to query crop types: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var ct string
		if err := rows.Scan(&ct); err != nil {
			return nil, err
		}
		if ct != "" {
			options.CropTypes = append(options.CropTypes, ct)
		}
	}

	// Get plan types
	rows, err = s.db.Query("SELECT DISTINCT plan_type FROM policies ORDER BY plan_type")
	if err != nil {
		return nil, fmt.Errorf("failed to query plan types: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var pt string
		if err := rows.Scan(&pt); err != nil {
			return nil, err
		}
		if pt != "" {
			options.PlanTypes = append(options.PlanTypes, pt)
		}
	}

	// Get states
	rows, err = s.db.Query("SELECT DISTINCT state FROM farmers WHERE state IS NOT NULL ORDER BY state")
	if err != nil {
		return nil, fmt.Errorf("failed to query states: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var state string
		if err := rows.Scan(&state); err != nil {
			return nil, err
		}
		if state != "" {
			options.States = append(options.States, state)
		}
	}

	// Get districts
	rows, err = s.db.Query("SELECT DISTINCT district FROM farmers ORDER BY district")
	if err != nil {
		return nil, fmt.Errorf("failed to query districts: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var district string
		if err := rows.Scan(&district); err != nil {
			return nil, err
		}
		if district != "" {
			options.Districts = append(options.Districts, district)
		}
	}

	// Get coverage levels (distinct from policies)
	rows, err = s.db.Query("SELECT DISTINCT coverage_level FROM policies ORDER BY coverage_level")
	if err != nil {
		return nil, fmt.Errorf("failed to query coverage levels: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var cl string
		if err := rows.Scan(&cl); err != nil {
			return nil, err
		}
		if cl != "" {
			options.CoverageLevels = append(options.CoverageLevels, cl)
		}
	}

	return options, nil
}

// GetPolicyByID returns a single policy by ID
func (s *AnalyticsService) GetPolicyByID(policyID string) (*models.PolicyResponse, error) {
	query := `
		SELECT 
			p.id, p.policy_number, f.name, f.state, f.district,
			p.crop_type, p.plan_type, p.coverage_level, p.insurance_options,
			p.agency_name, p.agent_name, p.premium_amount, p.coverage_amount,
			p.status, p.start_date, p.end_date
		FROM policies p
		JOIN farmers f ON p.farmer_id = f.id
		WHERE p.id = ?
	`

	var p models.PolicyResponse
	err := s.db.QueryRow(query, policyID).Scan(
		&p.ID, &p.PolicyNumber, &p.InsuredName, &p.State, &p.District,
		&p.CropType, &p.PlanType, &p.CoverageLevel, &p.InsuranceOptions,
		&p.AgencyName, &p.AgentName, &p.PremiumAmount, &p.CoverageAmount,
		&p.Status, &p.StartDate, &p.EndDate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("policy not found")
		}
		return nil, fmt.Errorf("failed to query policy: %w", err)
	}

	return &p, nil
}
