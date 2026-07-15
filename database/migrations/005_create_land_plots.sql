-- Migration: Create land_plots table
-- Description: Stores agricultural land parcel information with spatial geometry data
-- Note: SpatiaLite extension loading moved to application layer (connection.go)

CREATE TABLE IF NOT EXISTS land_plots (
    id TEXT PRIMARY KEY,
    farmer_id TEXT NOT NULL,
    survey_number TEXT NOT NULL,
    village TEXT NOT NULL,
    district TEXT NOT NULL,
    geometry TEXT NOT NULL,
    acreage_ha REAL NOT NULL,
    crop_type TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (farmer_id) REFERENCES farmers(id) ON DELETE CASCADE,
    UNIQUE(survey_number, village, district)
);

-- Create index on farmer_id for efficient queries by farmer
CREATE INDEX IF NOT EXISTS idx_land_plots_farmer_id ON land_plots(farmer_id);

-- Create composite index on village and district for geographic filtering
CREATE INDEX IF NOT EXISTS idx_land_plots_village_district ON land_plots(village, district);

-- Create index on survey_number for search functionality
CREATE INDEX IF NOT EXISTS idx_land_plots_survey_number ON land_plots(survey_number);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_land_plots_timestamp 
AFTER UPDATE ON land_plots
FOR EACH ROW
BEGIN
    UPDATE land_plots SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;
