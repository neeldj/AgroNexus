package models

import "time"

type PolicyCancellationRequest struct {
	ID             string    `json:"id"`
	PolicyID       string    `json:"policy_id"`
	Reason         string    `json:"reason"`
	Status         string    `json:"status"`
	ReviewedBy     string    `json:"reviewed_by"`
	ReviewComments string    `json:"review_comments"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateCancellationRequest struct {
	PolicyID string `json:"policy_id" binding:"required"`
	Reason   string `json:"reason" binding:"required"`
}

type CancellationRequest struct {
	ID string `json:"id"`

	PolicyID string `json:"policy_id"`

	Reason string `json:"reason"`
}
