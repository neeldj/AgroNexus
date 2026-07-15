-- Migration: Create policies table
-- Description: Stores insurance policy information for land plots

CREATE TABLE IF NOT EXISTS policies (
    id TEXT PRIMARY KEY,
    farmer_id TEXT NOT NULL,
    land_plot_id TEXT NOT NULL,
    policy_number TEXT NOT NULL UNIQUE,
    crop_type TEXT NOT NULL,
    plan_type TEXT NOT NULL CHECK(plan_type IN ('YP', 'HIP-W', 'RP', 'RA', 'YA')),
    coverage_level TEXT NOT NULL,
    insurance_options TEXT,
    agency_name TEXT,
    agent_name TEXT,
    start_date DATETIME NOT NULL,
    end_date DATETIME NOT NULL,
    premium_amount REAL NOT NULL CHECK(premium_amount > 0),
    coverage_amount REAL NOT NULL CHECK(coverage_amount > 0),
    status TEXT NOT NULL CHECK(status IN ('Accepted', 'Estimates & Binders', 'Open Changes', 'Cancelled')),
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (farmer_id) REFERENCES farmers(id) ON DELETE CASCADE,
    FOREIGN KEY (land_plot_id) REFERENCES land_plots(id) ON DELETE CASCADE,
    CHECK(end_date > start_date)
);

-- Create index on farmer_id for efficient queries
CREATE INDEX IF NOT EXISTS idx_policies_farmer_id ON policies(farmer_id);

-- Create index on land_plot_id for efficient queries by plot
CREATE INDEX IF NOT EXISTS idx_policies_land_plot_id ON policies(land_plot_id);

-- Create index on policy_number for quick lookups
CREATE INDEX IF NOT EXISTS idx_policies_policy_number ON policies(policy_number);

-- Create index on status for filtering by status
CREATE INDEX IF NOT EXISTS idx_policies_status ON policies(status);

-- Create index on crop_type for filtering by crop
CREATE INDEX IF NOT EXISTS idx_policies_crop_type ON policies(crop_type);

-- Create index on plan_type for filtering by plan
CREATE INDEX IF NOT EXISTS idx_policies_plan_type ON policies(plan_type);

-- Create composite index on start_date and end_date for policy period queries
CREATE INDEX IF NOT EXISTS idx_policies_dates ON policies(start_date, end_date);

-- Create trigger to automatically update updated_at timestamp
CREATE TRIGGER IF NOT EXISTS update_policies_timestamp 
AFTER UPDATE ON policies
FOR EACH ROW
BEGIN
    UPDATE policies SET updated_at = CURRENT_TIMESTAMP WHERE id = OLD.id;
END;
