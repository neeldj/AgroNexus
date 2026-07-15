package models

import "time"

type FarmerProfile struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Village   string    `json:"village"`
	District  string    `json:"district"`
	State     string    `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LandPlot struct {
	ID           string  `json:"id"`
	SurveyNumber string  `json:"survey_number"`
	Village      string  `json:"village"`
	District     string  `json:"district"`
	AcreageHa    float64 `json:"acreage_ha"`
	CropType     string  `json:"crop_type"`
}

type ProfileUpdateRequest struct {
	FarmerID       string `json:"farmer_id"`
	FieldName      string `json:"field_name"`
	CurrentValue   string `json:"current_value"`
	RequestedValue string `json:"requested_value"`
	Reason         string `json:"reason"`
}
