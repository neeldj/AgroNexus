package models

type Policy struct {
	ID             string  `json:"id"`
	PolicyNumber   string  `json:"policy_number"`
	CropType       string  `json:"crop_type"`
	PlanType       string  `json:"plan_type"`
	CoverageLevel  string  `json:"coverage_level"`
	PremiumAmount  float64 `json:"premium_amount"`
	CoverageAmount float64 `json:"coverage_amount"`
	Status         string  `json:"status"`
	StartDate      string  `json:"start_date"`
	EndDate        string  `json:"end_date"`
	LandPlotID     string  `json:"land_plot_id"`
}

// FullPolicy includes farmer and plot details for underwriter listing
type FullPolicy struct {
	ID               string  `json:"id"`
	FarmerID         string  `json:"farmer_id"`
	FarmerName       string  `json:"farmer_name"`
	LandPlotID       string  `json:"land_plot_id"`
	SurveyNumber     string  `json:"survey_number"`
	PolicyNumber     string  `json:"policy_number"`
	CropType         string  `json:"crop_type"`
	PlanType         string  `json:"plan_type"`
	CoverageLevel    string  `json:"coverage_level"`
	InsuranceOptions string  `json:"insurance_options"`
	AgencyName       string  `json:"agency_name"`
	AgentName        string  `json:"agent_name"`
	PremiumAmount    float64 `json:"premium_amount"`
	CoverageAmount   float64 `json:"coverage_amount"`
	Status           string  `json:"status"`
	StartDate        string  `json:"start_date"`
	EndDate          string  `json:"end_date"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

type CreatePolicyRequest struct {
	FarmerID         string  `json:"farmer_id" binding:"required"`
	LandPlotID       string  `json:"land_plot_id" binding:"required"`
	CropType         string  `json:"crop_type" binding:"required"`
	PlanType         string  `json:"plan_type" binding:"required"`
	CoverageLevel    string  `json:"coverage_level" binding:"required"`
	InsuranceOptions string  `json:"insurance_options"`
	AgencyName       string  `json:"agency_name"`
	AgentName        string  `json:"agent_name"`
	StartDate        string  `json:"start_date" binding:"required"`
	EndDate          string  `json:"end_date" binding:"required"`
	PremiumAmount    float64 `json:"premium_amount" binding:"required"`
	CoverageAmount   float64 `json:"coverage_amount" binding:"required"`
	Status           string  `json:"status" binding:"required"`
}

type UpdatePolicyRequest struct {
	CropType         string  `json:"crop_type"`
	PlanType         string  `json:"plan_type"`
	CoverageLevel    string  `json:"coverage_level"`
	InsuranceOptions string  `json:"insurance_options"`
	AgencyName       string  `json:"agency_name"`
	AgentName        string  `json:"agent_name"`
	StartDate        string  `json:"start_date"`
	EndDate          string  `json:"end_date"`
	PremiumAmount    float64 `json:"premium_amount"`
	CoverageAmount   float64 `json:"coverage_amount"`
	Status           string  `json:"status"`
}
