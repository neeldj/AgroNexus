package models

import "time"

type PolicyChangeRequest struct {
	ID             string    `json:"id"`
	PolicyID       string    `json:"policy_id"`
	RequestType    string    `json:"request_type"`
	CurrentValue   string    `json:"current_value"`
	RequestedValue string    `json:"requested_value"`
	Reason         string    `json:"reason"`
	Status         string    `json:"status"`
	ReviewedBy     string    `json:"reviewed_by"`
	ReviewComments string    `json:"review_comments"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreatePolicyChangeRequest struct {
	PolicyID       string `json:"policy_id" binding:"required"`
	RequestType    string `json:"request_type" binding:"required"`
	CurrentValue   string `json:"current_value"`
	RequestedValue string `json:"requested_value"`
	Reason         string `json:"reason" binding:"required"`
}
