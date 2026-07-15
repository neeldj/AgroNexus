-- Migration: Populate coordinates from existing geometry data
-- Description: Extracts coordinates from existing geometry JSON and populates the coordinates column

-- Update plot-001
UPDATE land_plots SET coordinates = '[[18.678901, 73.921234], [18.678901, 73.923456], [18.680123, 73.923456], [18.680123, 73.921234], [18.678901, 73.921234]]' WHERE id = 'plot-001';

-- Update plot-002
UPDATE land_plots SET coordinates = '[[18.679000, 73.924000], [18.679000, 73.925500], [18.680000, 73.925500], [18.680000, 73.924000], [18.679000, 73.924000]]' WHERE id = 'plot-002';

-- Update plot-003
UPDATE land_plots SET coordinates = '[[18.678901, 73.921234], [18.678901, 73.923456], [18.680123, 73.923456], [18.680123, 73.921234], [18.678901, 73.921234]]' WHERE id = 'plot-003';

-- Update plot-004
UPDATE land_plots SET coordinates = '[[18.679000, 73.924000], [18.679000, 73.925500], [18.680000, 73.925500], [18.680000, 73.924000], [18.679000, 73.924000]]' WHERE id = 'plot-004';

-- Update plot-005
UPDATE land_plots SET coordinates = '[[19.850000, 73.990000], [19.850000, 73.995000], [19.854000, 73.995000], [19.854000, 73.990000], [19.850000, 73.990000]]' WHERE id = 'plot-005';

-- Update plot-006
UPDATE land_plots SET coordinates = '[[18.679000, 73.924000], [18.679000, 73.925500], [18.680000, 73.925500], [18.680000, 73.924000], [18.679000, 73.924000]]' WHERE id = 'plot-006';

-- Update plot-007
UPDATE land_plots SET coordinates = '[[17.720000, 74.050000], [17.720000, 74.053000], [17.723000, 74.053000], [17.723000, 74.050000], [17.720000, 74.050000]]' WHERE id = 'plot-007';

-- Update plot-008
UPDATE land_plots SET coordinates = '[[17.950000, 73.890000], [17.950000, 73.891500], [17.951500, 73.891500], [17.951500, 73.890000], [17.950000, 73.890000]]' WHERE id = 'plot-008';

-- Update plot-009
UPDATE land_plots SET coordinates = '[[18.220000, 75.700000], [18.220000, 75.705000], [18.224500, 75.705000], [18.224500, 75.700000], [18.220000, 75.700000]]' WHERE id = 'plot-009';

-- Update plot-010
UPDATE land_plots SET coordinates = '[[17.680000, 75.330000], [17.680000, 75.333500], [17.683500, 75.333500], [17.683500, 75.330000], [17.680000, 75.330000]]' WHERE id = 'plot-010';

-- Update plot-011
UPDATE land_plots SET coordinates = '[[19.380000, 74.650000], [19.380000, 74.656000], [19.385000, 74.656000], [19.385000, 74.650000], [19.380000, 74.650000]]' WHERE id = 'plot-011';
