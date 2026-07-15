-- Migration: Create reports table
-- Description: Stores metadata for generated PDF reports

CREATE TABLE IF NOT EXISTS reports (
    id TEXT PRIMARY KEY,
    land_plot_id TEXT NOT NULL,
    file_path TEXT NOT NULL,
    generated_by TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (land_plot_id) REFERENCES land_plots(id) ON DELETE CASCADE,
    FOREIGN KEY (generated_by) REFERENCES users(id) ON DELETE SET NULL
);

-- Create index on land_plot_id for efficient queries by plot
CREATE INDEX IF NOT EXISTS idx_reports_land_plot_id ON reports(land_plot_id);

-- Create index on generated_by for tracking report generation by user
CREATE INDEX IF NOT EXISTS idx_reports_generated_by ON reports(generated_by);

-- Create index on created_at for chronological sorting
CREATE INDEX IF NOT EXISTS idx_reports_created_at ON reports(created_at);
