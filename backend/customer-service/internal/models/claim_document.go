package models

import "time"

type ClaimDocument struct {
	ID         string    `json:"id"`
	ClaimID    string    `json:"claim_id"`
	FileName   string    `json:"file_name"`
	FilePath   string    `json:"file_path"`
	UploadedAt time.Time `json:"uploaded_at"`
}
