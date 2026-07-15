-- Migration: Add coordinates column to land_plots
-- Description: Adds JSON coordinates column for GIS visualization
-- This complements the existing geometry column

ALTER TABLE land_plots ADD COLUMN coordinates TEXT;

-- Update existing records with sample coordinates based on geometry
-- In practice, this would be populated from the geometry field
-- For now, we'll leave it NULL for existing records
