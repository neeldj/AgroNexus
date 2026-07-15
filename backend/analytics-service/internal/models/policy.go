package models

// PolicyStatus represents the possible status values for a policy
type PolicyStatus string

const (
	StatusAccepted    PolicyStatus = "Accepted"
	StatusEstimates   PolicyStatus = "Estimates & Binders"
	StatusOpenChanges PolicyStatus = "Open Changes"
	StatusCancelled   PolicyStatus = "Cancelled"
)

// PolicyResponse represents a single policy record in the dashboard
type PolicyResponse struct {
	ID               string  `json:"id"`
	PolicyNumber     string  `json:"policy_number"`
	InsuredName      string  `json:"insured_name"`
	State            string  `json:"state"`
	District         string  `json:"district"`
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
}

// PolicyOverview contains aggregated policy statistics for the dashboard
type PolicyOverview struct {
	TotalPolicies    int     `json:"total_policies"`
	AcceptedCount    int     `json:"accepted_count"`
	EstimatesCount   int     `json:"estimates_count"`
	OpenChangesCount int     `json:"open_changes_count"`
	CancelledCount   int     `json:"cancelled_count"`
	TotalPremium     float64 `json:"total_premium"`
}

// PolicyFilter represents the filter criteria for querying policies
type PolicyFilter struct {
	Status           string `json:"status" form:"status"`
	CropType         string `json:"crop_type" form:"crop_type"`
	PlanType         string `json:"plan_type" form:"plan_type"`
	State            string `json:"state" form:"state"`
	District         string `json:"district" form:"district"`
	CoverageLevel    string `json:"coverage_level" form:"coverage_level"`
	InsuranceOptions string `json:"insurance_options" form:"insurance_options"`
	Page             int    `json:"page" form:"page"`
	PageSize         int    `json:"page_size" form:"page_size"`
}

// PolicyListResponse wraps the policy list with metadata
type PolicyListResponse struct {
	Policies   []PolicyResponse `json:"policies"`
	Total      int              `json:"total"`
	Page       int              `json:"page"`
	PageSize   int              `json:"page_size"`
	TotalPages int              `json:"total_pages"`
}

// DashboardResponse combines overview and sample policy data
type DashboardResponse struct {
	Overview       PolicyOverview        `json:"overview"`
	RecentPolicies []PolicyResponse      `json:"recent_policies"`
	FilterOptions  FilterOptionsResponse `json:"filter_options"`
}

// FilterOptionsResponse contains the available filter options for the dashboard
type FilterOptionsResponse struct {
	Statuses         []string `json:"statuses"`
	CropTypes        []string `json:"crop_types"`
	PlanTypes        []string `json:"plan_types"`
	States           []string `json:"states"`
	Districts        []string `json:"districts"`
	CoverageLevels   []string `json:"coverage_levels"`
	InsuranceOptions []string `json:"insurance_options"`
}
