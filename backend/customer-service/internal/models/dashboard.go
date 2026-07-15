package models

type DashboardResponse struct {
	ActivePolicies      int `json:"active_policies"`
	ClaimsCount         int `json:"claims_count"`
	UnreadNotifications int `json:"unread_notifications"`
	ReportsCount        int `json:"reports_count"`
}
