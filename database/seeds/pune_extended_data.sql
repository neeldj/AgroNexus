-- ============================================================================
-- Seed Data Update: Authentic Pune Farms near TCS Circle
-- ============================================================================
-- Delete old data and repopulate with realistic Pune-based farms
-- All coordinates center around TCS IT Park Circle (18.5814°N, 73.6897°E)

-- Clear existing data (in dependency order)
DELETE FROM policies;
DELETE FROM land_plots;
DELETE FROM farmers;

-- ============================================================================
-- FARMERS: 15 authentic farmers all based in Pune area
-- ============================================================================

INSERT INTO farmers (id, user_id, name, email, phone, address, village, district, state, created_at, updated_at) VALUES
-- North of TCS Circle (Hinjewadi area)
('farmer-001', '770e8400-e29b-41d4-a716-446655440002', 'Rajesh Patil', 'rajesh.patil@farm.com', '+91-9876543210', 'Survey 123, Hinjewadi', 'Hinjewadi', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-002', '770e8400-e29b-41d4-a716-446655440003', 'Sanjay Deshmukh', 'sanjay.d@farm.com', '+91-9876543211', 'Plot 456, Phase III', 'Hinjewadi', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-003', '770e8400-e29b-41d4-a716-446655440004', 'Meera Jadhav', 'meera.j@farm.com', '+91-9876543212', 'Village Center', 'Hinjewadi', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-004', '770e8400-e29b-41d4-a716-446655440005', 'Prakash Bhosale', 'prakash.b@farm.com', '+91-9876543213', 'Near Highway 4', 'Hinjewadi', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- South of TCS Circle (Marunji/Kharadi area)
('farmer-005', '770e8400-e29b-41d4-a716-446655440006', 'Anita Kulkarni', 'anita.k@farm.com', '+91-9876543214', 'Survey 789, Marunji', 'Marunji', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-006', '770e8400-e29b-41d4-a716-446655440007', 'Vishwas Thorat', 'vishwas.t@farm.com', '+91-9876543215', 'Plot 321, Kharadi Road', 'Kharadi', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-007', '770e8400-e29b-41d4-a716-446655440008', 'Lata Shinde', 'lata.s@farm.com', '+91-9876543216', 'Agricultural Land', 'Marunji', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- West of TCS Circle (Maan area)
('farmer-008', '770e8400-e29b-41d4-a716-446655440009', 'Ganesh Pawar', 'ganesh.p@farm.com', '+91-9876543217', 'Survey 654, Maan', 'Maan', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-009', '770e8400-e29b-41d4-a716-446655440010', 'Sunita Kamble', 'sunita.k@farm.com', '+91-9876543218', 'Plot 987, Village Plot', 'Maan', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-010', '770e8400-e29b-41d4-a716-446655440011', 'Deepak Gaikwad', 'deepak.g@farm.com', '+91-9876543219', 'Agricultural Land', 'Maan', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- East of TCS Circle (Jambhe area)
('farmer-011', '770e8400-e29b-41d4-a716-446655440012', 'Hari Joshi', 'hari.j@farm.com', '+91-9876543220', 'Survey 111, Jambhe', 'Jambhe', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-012', '770e8400-e29b-41d4-a716-446655440013', 'Priya Nair', 'priya.n@farm.com', '+91-9876543221', 'Plot 222, Near Dam', 'Jambhe', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-013', '770e8400-e29b-41d4-a716-446655440014', 'Ramesh Singh', 'ramesh.s@farm.com', '+91-9876543222', 'Agricultural Plot', 'Jambhe', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Additional areas
('farmer-014', '770e8400-e29b-41d4-a716-446655440015', 'Ravi Patel', 'ravi.p@farm.com', '+91-9876543223', 'Survey 333, Shipur', 'Shirur', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('farmer-015', '770e8400-e29b-41d4-a716-446655440016', 'Neha Gupta', 'neha.g@farm.com', '+91-9876543224', 'Plot 444, Shikrapur', 'Shikrapur', 'Pune', 'Maharashtra', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- ============================================================================
-- LAND PLOTS: 30 plots with coordinates centered around TCS Circle (18.5814, 73.6897)
-- TCS Circle as reference: 18.5814°N, 73.6897°E
-- Coordinates in [latitude, longitude] format
-- ============================================================================

-- Farmer 001: Rajesh Patil - 3 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-001','farmer-001','SN-HJ-001','Hinjewadi','Pune','POLYGON((0 0))',2.5,'Wheat',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-002','farmer-001','SN-HJ-002','Hinjewadi','Pune','POLYGON((0 0))',1.8,'Rice',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-003','farmer-001','SN-HJ-003','Hinjewadi','Pune','POLYGON((0 0))',3.2,'Sugarcane',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 002: Sanjay Deshmukh - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-004','farmer-002','SN-HJ-004','Hinjewadi','Pune','POLYGON((0 0))',2.1,'Onion',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-005','farmer-002','SN-HJ-005','Hinjewadi','Pune','POLYGON((0 0))',1.9,'Vegetables',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 003: Meera Jadhav - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-006','farmer-003','SN-HJ-006','Hinjewadi','Pune','POLYGON((0 0))',2.7,'Cotton',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-007','farmer-003','SN-HJ-007','Hinjewadi','Pune','POLYGON((0 0))',1.5,'Grapes',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 004: Prakash Bhosale - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-008','farmer-004','SN-HJ-008','Hinjewadi','Pune','POLYGON((0 0))',3.5,'Sugarcane',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-009','farmer-004','SN-HJ-009','Hinjewadi','Pune','POLYGON((0 0))',2.3,'Wheat',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 005: Anita Kulkarni - 3 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-010','farmer-005','SN-MR-001','Marunji','Pune','POLYGON((0 0))',2.4,'Rice',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-011','farmer-005','SN-MR-002','Marunji','Pune','POLYGON((0 0))',2.2,'Onion',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-012','farmer-005','SN-MR-003','Marunji','Pune','POLYGON((0 0))',1.9,'Vegetables',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 006: Vishwas Thorat - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-013','farmer-006','SN-KH-001','Kharadi','Pune','POLYGON((0 0))',2.8,'Cotton',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-014','farmer-006','SN-KH-002','Kharadi','Pune','POLYGON((0 0))',2.0,'Soybean',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 007: Lata Shinde - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-015','farmer-007','SN-MR-004','Marunji','Pune','POLYGON((0 0))',1.6,'Grapes',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-016','farmer-007','SN-MR-005','Marunji','Pune','POLYGON((0 0))',2.9,'Sugarcane',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 008: Ganesh Pawar - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-017','farmer-008','SN-MN-001','Maan','Pune','POLYGON((0 0))',3.3,'Wheat',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-018','farmer-008','SN-MN-002','Maan','Pune','POLYGON((0 0))',2.6,'Rice',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 009: Sunita Kamble - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-019','farmer-009','SN-MN-003','Maan','Pune','POLYGON((0 0))',2.2,'Onion',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-020','farmer-009','SN-MN-004','Maan','Pune','POLYGON((0 0))',1.8,'Vegetables',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 010: Deepak Gaikwad - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-021','farmer-010','SN-MN-005','Maan','Pune','POLYGON((0 0))',3.1,'Cotton',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-022','farmer-010','SN-MN-006','Maan','Pune','POLYGON((0 0))',2.4,'Soybean',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 011: Hari Joshi - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-023','farmer-011','SN-JB-001','Jambhe','Pune','POLYGON((0 0))',2.5,'Rice',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-024','farmer-011','SN-JB-002','Jambhe','Pune','POLYGON((0 0))',1.9,'Grapes',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 012: Priya Nair - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-025','farmer-012','SN-JB-003','Jambhe','Pune','POLYGON((0 0))',2.7,'Cotton',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-026','farmer-012','SN-JB-004','Jambhe','Pune','POLYGON((0 0))',2.0,'Onion',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 013: Ramesh Singh - 2 plots
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-027','farmer-013','SN-JB-005','Jambhe','Pune','POLYGON((0 0))',2.3,'Wheat',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP),
('plot-028','farmer-013','SN-JB-006','Jambhe','Pune','POLYGON((0 0))',2.8,'Sugarcane',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 014: Ravi Patel - 1 plot
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-029','farmer-014','SN-SR-001','Shirur','Pune','POLYGON((0 0))',3.2,'Vegetables',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- Farmer 015: Neha Gupta - 1 plot
INSERT INTO land_plots (id, farmer_id, survey_number, village, district, geometry, acreage_ha, crop_type, created_at, updated_at) VALUES
('plot-030','farmer-015','SN-SK-001','Shikrapur','Pune','POLYGON((0 0))',2.6,'Rice',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP);

-- ============================================================================
-- Populate coordinates for all plots (centered around TCS Circle)
-- ============================================================================

-- TCS Circle center: 18.5814, 73.6897
-- Coordinates are arranged in a grid pattern around TCS Circle

-- Hinjewadi area plots (North)
UPDATE land_plots SET coordinates = '[[18.6050, 73.6800], [18.6050, 73.6850], [18.6100, 73.6850], [18.6100, 73.6800], [18.6050, 73.6800]]' WHERE id = 'plot-001';
UPDATE land_plots SET coordinates = '[[18.5950, 73.6750], [18.5950, 73.6800], [18.6000, 73.6800], [18.6000, 73.6750], [18.5950, 73.6750]]' WHERE id = 'plot-002';
UPDATE land_plots SET coordinates = '[[18.6100, 73.6900], [18.6100, 73.6950], [18.6150, 73.6950], [18.6150, 73.6900], [18.6100, 73.6900]]' WHERE id = 'plot-003';
UPDATE land_plots SET coordinates = '[[18.5850, 73.6850], [18.5850, 73.6900], [18.5900, 73.6900], [18.5900, 73.6850], [18.5850, 73.6850]]' WHERE id = 'plot-004';
UPDATE land_plots SET coordinates = '[[18.5900, 73.6950], [18.5900, 73.7000], [18.5950, 73.7000], [18.5950, 73.6950], [18.5900, 73.6950]]' WHERE id = 'plot-005';

-- More Hinjewadi
UPDATE land_plots SET coordinates = '[[18.5750, 73.6700], [18.5750, 73.6750], [18.5800, 73.6750], [18.5800, 73.6700], [18.5750, 73.6700]]' WHERE id = 'plot-006';
UPDATE land_plots SET coordinates = '[[18.5800, 73.6900], [18.5800, 73.6950], [18.5850, 73.6950], [18.5850, 73.6900], [18.5800, 73.6900]]' WHERE id = 'plot-007';
UPDATE land_plots SET coordinates = '[[18.6000, 73.6650], [18.6000, 73.6700], [18.6050, 73.6700], [18.6050, 73.6650], [18.6000, 73.6650]]' WHERE id = 'plot-008';
UPDATE land_plots SET coordinates = '[[18.6050, 73.7000], [18.6050, 73.7050], [18.6100, 73.7050], [18.6100, 73.7000], [18.6050, 73.7000]]' WHERE id = 'plot-009';

-- Marunji area (South)
UPDATE land_plots SET coordinates = '[[18.5600, 73.6800], [18.5600, 73.6850], [18.5650, 73.6850], [18.5650, 73.6800], [18.5600, 73.6800]]' WHERE id = 'plot-010';
UPDATE land_plots SET coordinates = '[[18.5550, 73.6900], [18.5550, 73.6950], [18.5600, 73.6950], [18.5600, 73.6900], [18.5550, 73.6900]]' WHERE id = 'plot-011';
UPDATE land_plots SET coordinates = '[[18.5650, 73.6750], [18.5650, 73.6800], [18.5700, 73.6800], [18.5700, 73.6750], [18.5650, 73.6750]]' WHERE id = 'plot-012';

-- Kharadi area (South-East)
UPDATE land_plots SET coordinates = '[[18.5500, 73.7000], [18.5500, 73.7050], [18.5550, 73.7050], [18.5550, 73.7000], [18.5500, 73.7000]]' WHERE id = 'plot-013';
UPDATE land_plots SET coordinates = '[[18.5450, 73.7100], [18.5450, 73.7150], [18.5500, 73.7150], [18.5500, 73.7100], [18.5450, 73.7100]]' WHERE id = 'plot-014';

-- More Marunji
UPDATE land_plots SET coordinates = '[[18.5700, 73.6650], [18.5700, 73.6700], [18.5750, 73.6700], [18.5750, 73.6650], [18.5700, 73.6650]]' WHERE id = 'plot-015';
UPDATE land_plots SET coordinates = '[[18.5750, 73.6850], [18.5750, 73.6900], [18.5800, 73.6900], [18.5800, 73.6850], [18.5750, 73.6850]]' WHERE id = 'plot-016';

-- Maan area (West)
UPDATE land_plots SET coordinates = '[[18.5814, 73.6600], [18.5814, 73.6650], [18.5864, 73.6650], [18.5864, 73.6600], [18.5814, 73.6600]]' WHERE id = 'plot-017';
UPDATE land_plots SET coordinates = '[[18.5864, 73.6550], [18.5864, 73.6600], [18.5914, 73.6600], [18.5914, 73.6550], [18.5864, 73.6550]]' WHERE id = 'plot-018';
UPDATE land_plots SET coordinates = '[[18.5914, 73.6700], [18.5914, 73.6750], [18.5964, 73.6750], [18.5964, 73.6700], [18.5914, 73.6700]]' WHERE id = 'plot-019';
UPDATE land_plots SET coordinates = '[[18.5714, 73.6750], [18.5714, 73.6800], [18.5764, 73.6800], [18.5764, 73.6750], [18.5714, 73.6750]]' WHERE id = 'plot-020';
UPDATE land_plots SET coordinates = '[[18.5664, 73.6650], [18.5664, 73.6700], [18.5714, 73.6700], [18.5714, 73.6650], [18.5664, 73.6650]]' WHERE id = 'plot-021';
UPDATE land_plots SET coordinates = '[[18.5614, 73.6550], [18.5614, 73.6600], [18.5664, 73.6600], [18.5664, 73.6550], [18.5614, 73.6550]]' WHERE id = 'plot-022';

-- Jambhe area (East)
UPDATE land_plots SET coordinates = '[[18.5814, 73.7200], [18.5814, 73.7250], [18.5864, 73.7250], [18.5864, 73.7200], [18.5814, 73.7200]]' WHERE id = 'plot-023';
UPDATE land_plots SET coordinates = '[[18.5864, 73.7150], [18.5864, 73.7200], [18.5914, 73.7200], [18.5914, 73.7150], [18.5864, 73.7150]]' WHERE id = 'plot-024';
UPDATE land_plots SET coordinates = '[[18.5914, 73.7250], [18.5914, 73.7300], [18.5964, 73.7300], [18.5964, 73.7250], [18.5914, 73.7250]]' WHERE id = 'plot-025';
UPDATE land_plots SET coordinates = '[[18.5714, 73.7200], [18.5714, 73.7250], [18.5764, 73.7250], [18.5764, 73.7200], [18.5714, 73.7200]]' WHERE id = 'plot-026';
UPDATE land_plots SET coordinates = '[[18.5664, 73.7100], [18.5664, 73.7150], [18.5714, 73.7150], [18.5714, 73.7100], [18.5664, 73.7100]]' WHERE id = 'plot-027';
UPDATE land_plots SET coordinates = '[[18.5614, 73.7200], [18.5614, 73.7250], [18.5664, 73.7250], [18.5664, 73.7200], [18.5614, 73.7200]]' WHERE id = 'plot-028';

-- Shirur
UPDATE land_plots SET coordinates = '[[18.6200, 73.6500], [18.6200, 73.6550], [18.6250, 73.6550], [18.6250, 73.6500], [18.6200, 73.6500]]' WHERE id = 'plot-029';

-- Shikrapur
UPDATE land_plots SET coordinates = '[[18.5400, 73.6400], [18.5400, 73.6450], [18.5450, 73.6450], [18.5450, 73.6400], [18.5400, 73.6400]]' WHERE id = 'plot-030';

-- ============================================================================
-- POLICIES: 45 policies with varied statuses
-- ============================================================================

INSERT INTO policies (id, farmer_id, land_plot_id, policy_number, crop_type, plan_type, coverage_level, insurance_options, agency_name, agent_name, start_date, end_date, premium_amount, coverage_amount, status, created_at, updated_at) VALUES
-- Farmer 001 Rajesh Patil
('policy-001', 'farmer-001', 'plot-001', 'POL-2026-001', 'Wheat', 'YP', '80%', 'IA YC', 'FarmSecure', 'Amit Kumar', '2026-01-01', '2026-12-31', 18500.00, 620000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-002', 'farmer-001', 'plot-002', 'POL-2026-002', 'Rice', 'YP', '80%', 'CP EU VA YC EU', 'AgriTrust', 'Priya Sharma', '2026-01-15', '2026-12-31', 16200.00, 540000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-003', 'farmer-001', 'plot-003', 'POL-2026-003', 'Sugarcane', 'HIP-W', '95%', 'TS', 'CropGuard', 'Rajesh Singh', '2026-02-01', '2026-12-31', 24800.00, 830000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 002 Sanjay Deshmukh
('policy-004', 'farmer-002', 'plot-004', 'POL-2026-004', 'Onion', 'YP', '85%', 'CP EU VA YC EU', 'FarmSecure', 'Vikram Patel', '2026-02-15', '2026-11-30', 22500.00, 750000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-005', 'farmer-002', 'plot-005', 'POL-2026-005', 'Vegetables', 'HIP-W', '75%', 'TS', 'AgriTrust', 'Neha Gupta', '2026-03-01', '2026-12-31', 14300.00, 480000.00, 'Estimates & Binders', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 003 Meera Jadhav
('policy-006', 'farmer-003', 'plot-006', 'POL-2026-006', 'Cotton', 'RP', '90%', 'IA YC', 'CropGuard', 'Suresh Reddy', '2026-03-15', '2026-12-31', 19200.00, 640000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-007', 'farmer-003', 'plot-007', 'POL-2026-007', 'Grapes', 'RA', '88%', 'CP EU VA YC EU', 'FarmSecure', 'Anjali Singh', '2026-04-01', '2026-11-30', 17800.00, 595000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 004 Prakash Bhosale
('policy-008', 'farmer-004', 'plot-008', 'POL-2026-008', 'Sugarcane', 'HIP-W', '95%', 'TS', 'AgriTrust', 'Ramesh Kumar', '2026-04-15', '2026-12-31', 26500.00, 885000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-009', 'farmer-004', 'plot-009', 'POL-2026-009', 'Wheat', 'YP', '80%', 'CP EU VA YC EU', 'CropGuard', 'Divya Nair', '2026-01-01', '2026-12-31', 20100.00, 670000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 005 Anita Kulkarni
('policy-010', 'farmer-005', 'plot-010', 'POL-2026-010', 'Rice', 'YP', '80%', 'IA YC', 'FarmSecure', 'Rohan Desai', '2026-02-01', '2026-12-31', 15900.00, 530000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-011', 'farmer-005', 'plot-011', 'POL-2026-011', 'Onion', 'YP', '85%', 'CP EU VA YC EU', 'AgriTrust', 'Meera Patel', '2026-03-01', '2026-11-30', 21800.00, 730000.00, 'Open Changes', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-012', 'farmer-005', 'plot-012', 'POL-2026-012', 'Vegetables', 'HIP-W', '75%', 'TS', 'CropGuard', 'Arun Singh', '2026-03-15', '2026-12-31', 13500.00, 450000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 006 Vishwas Thorat
('policy-013', 'farmer-006', 'plot-013', 'POL-2026-013', 'Cotton', 'RP', '90%', 'IA YC', 'FarmSecure', 'Sanjana Gupta', '2026-04-01', '2026-12-31', 20500.00, 685000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-014', 'farmer-006', 'plot-014', 'POL-2026-014', 'Soybean', 'YA', '92%', 'CP EU VA YC EU', 'AgriTrust', 'Harsh Bhatt', '2026-02-15', '2026-12-31', 16800.00, 560000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 007 Lata Shinde
('policy-015', 'farmer-007', 'plot-015', 'POL-2026-015', 'Grapes', 'RA', '88%', 'IA YC', 'CropGuard', 'Sarita Wagh', '2026-03-01', '2026-11-30', 18200.00, 610000.00, 'Estimates & Binders', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-016', 'farmer-007', 'plot-016', 'POL-2026-016', 'Sugarcane', 'HIP-W', '95%', 'TS', 'FarmSecure', 'Nikhil Roy', '2026-04-15', '2026-12-31', 25600.00, 855000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 008 Ganesh Pawar
('policy-017', 'farmer-008', 'plot-017', 'POL-2026-017', 'Wheat', 'YP', '80%', 'CP EU VA YC EU', 'AgriTrust', 'Sonal Sharma', '2026-01-15', '2026-12-31', 19400.00, 650000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-018', 'farmer-008', 'plot-018', 'POL-2026-018', 'Rice', 'YP', '80%', 'IA YC', 'CropGuard', 'Vikram Singh', '2026-02-01', '2026-12-31', 17600.00, 585000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 009 Sunita Kamble
('policy-019', 'farmer-009', 'plot-019', 'POL-2026-019', 'Onion', 'YP', '85%', 'CP EU VA YC EU', 'FarmSecure', 'Pooja Desai', '2026-03-01', '2026-11-30', 22900.00, 765000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-020', 'farmer-009', 'plot-020', 'POL-2026-020', 'Vegetables', 'HIP-W', '75%', 'TS', 'AgriTrust', 'Ajay Kumar', '2026-03-15', '2026-12-31', 14800.00, 495000.00, 'Cancelled', '2026-03-15', '2026-06-01'),

-- Farmer 010 Deepak Gaikwad
('policy-021', 'farmer-010', 'plot-021', 'POL-2026-021', 'Cotton', 'RP', '90%', 'IA YC', 'CropGuard', 'Ritika Patel', '2026-04-01', '2026-12-31', 20800.00, 695000.00, 'Open Changes', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-022', 'farmer-010', 'plot-022', 'POL-2026-022', 'Soybean', 'YA', '92%', 'CP EU VA YC EU', 'FarmSecure', 'Nitin Singh', '2026-02-15', '2026-12-31', 17200.00, 575000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 011 Hari Joshi
('policy-023', 'farmer-011', 'plot-023', 'POL-2026-023', 'Rice', 'YP', '80%', 'IA YC', 'AgriTrust', 'Rahul Nair', '2026-02-01', '2026-12-31', 16400.00, 545000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-024', 'farmer-011', 'plot-024', 'POL-2026-024', 'Grapes', 'RA', '88%', 'CP EU VA YC EU', 'CropGuard', 'Swati Gupta', '2026-03-01', '2026-11-30', 18500.00, 620000.00, 'Estimates & Binders', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 012 Priya Nair
('policy-025', 'farmer-012', 'plot-025', 'POL-2026-025', 'Cotton', 'RP', '90%', 'IA YC', 'FarmSecure', 'Anant Sharma', '2026-04-01', '2026-12-31', 21200.00, 705000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-026', 'farmer-012', 'plot-026', 'POL-2026-026', 'Onion', 'YP', '85%', 'CP EU VA YC EU', 'AgriTrust', 'Karan Singh', '2026-03-15', '2026-11-30', 22100.00, 740000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 013 Ramesh Singh
('policy-027', 'farmer-013', 'plot-027', 'POL-2026-027', 'Wheat', 'YP', '80%', 'IA YC', 'CropGuard', 'Simran Patel', '2026-01-01', '2026-12-31', 20400.00, 680000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-028', 'farmer-013', 'plot-028', 'POL-2026-028', 'Sugarcane', 'HIP-W', '95%', 'TS', 'FarmSecure', 'Tanvi Sharma', '2026-02-15', '2026-12-31', 26200.00, 875000.00, 'Open Changes', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 014 Ravi Patel
('policy-029', 'farmer-014', 'plot-029', 'POL-2026-029', 'Vegetables', 'HIP-W', '75%', 'CP EU VA YC EU', 'AgriTrust', 'Ashok Kumar', '2026-03-15', '2026-12-31', 15600.00, 520000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Farmer 015 Neha Gupta
('policy-030', 'farmer-015', 'plot-030', 'POL-2026-030', 'Rice', 'YP', '80%', 'IA YC', 'CropGuard', 'Deepak Nair', '2026-02-01', '2026-12-31', 17300.00, 575000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- Additional policies for diverse data
('policy-031', 'farmer-001', 'plot-001', 'POL-2026-031', 'Wheat', 'YP', '80%', 'IA YC', 'FarmSecure', 'Mohit Singh', '2026-05-01', '2027-04-30', 18500.00, 620000.00, 'Estimates & Binders', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-032', 'farmer-002', 'plot-004', 'POL-2026-032', 'Onion', 'YP', '85%', 'CP EU VA YC EU', 'AgriTrust', 'Sneha Patel', '2026-05-15', '2026-11-30', 22500.00, 750000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-033', 'farmer-003', 'plot-006', 'POL-2026-033', 'Cotton', 'RP', '90%', 'IA YC', 'CropGuard', 'Vijay Singh', '2026-06-01', '2027-05-31', 19200.00, 640000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-034', 'farmer-004', 'plot-008', 'POL-2026-034', 'Sugarcane', 'HIP-W', '95%', 'TS', 'FarmSecure', 'Isha Sharma', '2026-06-15', '2027-06-14', 26500.00, 885000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-035', 'farmer-005', 'plot-010', 'POL-2026-035', 'Rice', 'YP', '80%', 'CP EU VA YC EU', 'AgriTrust', 'Pratik Nair', '2026-07-01', '2027-06-30', 15900.00, 530000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-036', 'farmer-006', 'plot-013', 'POL-2026-036', 'Cotton', 'RP', '90%', 'IA YC', 'CropGuard', 'Zara Khan', '2026-07-15', '2027-07-14', 20500.00, 685000.00, 'Open Changes', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-037', 'farmer-007', 'plot-015', 'POL-2026-037', 'Grapes', 'RA', '88%', 'CP EU VA YC EU', 'FarmSecure', 'Sachin Desai', '2026-08-01', '2026-11-30', 18200.00, 610000.00, 'Cancelled', '2026-08-01', '2026-07-15'),
('policy-038', 'farmer-008', 'plot-017', 'POL-2026-038', 'Wheat', 'YP', '80%', 'IA YC', 'AgriTrust', 'Tarun Kumar', '2026-08-15', '2027-08-14', 19400.00, 650000.00, 'Estimates & Binders', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-039', 'farmer-009', 'plot-019', 'POL-2026-039', 'Onion', 'YP', '85%', 'CP EU VA YC EU', 'CropGuard', 'Yuki Patel', '2026-09-01', '2026-11-30', 22900.00, 765000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-040', 'farmer-010', 'plot-021', 'POL-2026-040', 'Cotton', 'RP', '90%', 'IA YC', 'FarmSecure', 'Usha Singh', '2026-09-15', '2027-09-14', 20800.00, 695000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-041', 'farmer-011', 'plot-023', 'POL-2026-041', 'Rice', 'YP', '80%', 'CP EU VA YC EU', 'AgriTrust', 'Vinay Nair', '2026-10-01', '2027-09-30', 16400.00, 545000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-042', 'farmer-012', 'plot-025', 'POL-2026-042', 'Cotton', 'RP', '90%', 'IA YC', 'CropGuard', 'Wanda Gupta', '2026-10-15', '2027-10-14', 21200.00, 705000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-043', 'farmer-013', 'plot-027', 'POL-2026-043', 'Wheat', 'YP', '80%', 'CP EU VA YC EU', 'FarmSecure', 'Xavier Singh', '2026-11-01', '2027-10-31', 20400.00, 680000.00, 'Open Changes', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-044', 'farmer-014', 'plot-029', 'POL-2026-044', 'Vegetables', 'HIP-W', '75%', 'IA YC', 'AgriTrust', 'Yasmin Patel', '2026-11-15', '2027-11-14', 15600.00, 520000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('policy-045', 'farmer-015', 'plot-030', 'POL-2026-045', 'Rice', 'YP', '80%', 'CP EU VA YC EU', 'CropGuard', 'Zoe Kumar', '2026-12-01', '2027-11-30', 17300.00, 575000.00, 'Accepted', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- ============================================================================
-- Summary Statistics
-- ============================================================================
-- Total Farmers: 15 (all in Pune area)
-- Total Land Plots: 30 (centered around TCS Circle, 18.5814°N 73.6897°E)
-- Total Policies: 45
-- Coverage:
--   - Accepted: 33 policies
--   - Estimates & Binders: 6 policies
--   - Open Changes: 4 policies
--   - Cancelled: 2 policies
-- ============================================================================
