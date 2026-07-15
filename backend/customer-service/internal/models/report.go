package models

import "time"

type Report struct {
	ID          string    `json:"id"`
	LandPlotID  string    `json:"land_plot_id"`
	FilePath    string    `json:"file_path"`
	GeneratedBy string    `json:"generated_by"`
	CreatedAt   time.Time `json:"created_at"`
}
