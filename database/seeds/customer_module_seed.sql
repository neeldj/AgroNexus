-- customer_module_seed.sql
--sqlite3 agri-insurance.db < database/seeds/customer_module_seed.sql
BEGIN TRANSACTION;
-- Clear existing customer module data to avoid conflicts with test_data.sql
DELETE FROM claim_documents;
DELETE FROM claims;
DELETE FROM policy_change_requests;
DELETE FROM policy_cancellation_requests;
DELETE FROM profile_update_requests;
DELETE FROM notifications;
DELETE FROM reports;
DELETE FROM policies WHERE id IN ('policy-001','policy-002','policy-003');
INSERT INTO policies
(id, farmer_id, land_plot_id, policy_number, crop_type, plan_type, coverage_level,
insurance_options, agency_name, agent_name, start_date, end_date,
premium_amount, coverage_amount, status)
VALUES

('policy-001','farmer-001','plot-001','PMFBY-2026-0001',
'Wheat','YP','80%','Standard',
'Maharashtra Agri Insurance','Rahul Patil',
'2026-01-01','2026-12-31',
3500,200000,'Accepted'),

('policy-002','farmer-001','plot-002','PMFBY-2026-0002',
'Rice','RP','90%','Premium',
'Maharashtra Agri Insurance','Rahul Patil',
'2026-01-01','2026-12-31',
4200,250000,'Accepted'),

('policy-003','farmer-001','plot-001','PMFBY-2025-0015',
'Soybean','HIP-W','75%','Premium',
'Maharashtra Agri Insurance','Rahul Patil',
'2025-01-01','2025-12-31',
2900,175000,'Cancelled');
INSERT INTO claims
(id,policy_id,loss_type,description,estimated_loss,status)
VALUES

('claim-001','policy-001',
'Hailstorm',
'Heavy hailstorm damaged standing wheat crop.',
45000,
'Approved'),

('claim-002','policy-002',
'Flood',
'Continuous rainfall caused waterlogging.',
30000,
'Under Review'),

('claim-003','policy-001',
'Pest Attack',
'Stem borer infestation observed.',
18000,
'Submitted'),

('claim-004','policy-002',
'Drought',
'Insufficient rainfall reduced yield.',
25000,
'Survey Assigned'),

('claim-005','policy-001',
'Strong Wind',
'Wind flattened mature crop.',
15000,
'Paid'),

('claim-006','policy-002',
'Wild Animal Damage',
'Wild boars damaged crop.',
12000,
'Rejected');

INSERT INTO claim_documents
(id,claim_id,file_name,file_path)
VALUES

('doc-001','claim-001',
'survey_report.pdf',
'uploads/claims/survey_report.pdf'),

('doc-002','claim-001',
'field_images.zip',
'uploads/claims/field_images.zip'),

('doc-003','claim-002',
'flood_report.pdf',
'uploads/claims/flood_report.pdf'),

('doc-004','claim-003',
'pest_damage.pdf',
'uploads/claims/pest_damage.pdf'),

('doc-005','claim-004',
'survey_assignment.pdf',
'uploads/claims/survey_assignment.pdf'),

('doc-006','claim-005',
'payment_receipt.pdf',
'uploads/claims/payment_receipt.pdf'),

('doc-007','claim-006',
'inspection.pdf',
'uploads/claims/inspection.pdf');

INSERT INTO reports
(id, land_plot_id, file_path, generated_by, created_at)
VALUES

(
'report-001',
'plot-001',
'/reports/plot001_soil_report.pdf',
'550e8400-e29b-41d4-a716-446655440000',
'2026-02-12 10:15:00'
),

(
'report-002',
'plot-002',
'/reports/plot002_crop_health.pdf',
'550e8400-e29b-41d4-a716-446655440000',
'2026-03-05 15:45:00'
),

(
'report-003',
'plot-001',
'/reports/weather_risk_report.pdf',
'550e8400-e29b-41d4-a716-446655440000',
'2026-04-11 11:20:00'
),

(
'report-004',
'plot-002',
'/reports/fertilizer_recommendation.pdf',
'550e8400-e29b-41d4-a716-446655440000',
'2026-05-02 09:30:00'
),

(
'report-005',
'plot-001',
'/reports/yield_prediction.pdf',
'550e8400-e29b-41d4-a716-446655440000',
'2026-06-18 17:10:00'
);

INSERT INTO notifications
(id, farmer_id, title, message, is_read, created_at)
VALUES

(
'notif-001',
'farmer-001',
'Claim Submitted',
'Your pest attack claim has been successfully submitted.',
0,
'2026-06-24 09:30:00'
),

(
'notif-002',
'farmer-001',
'Survey Scheduled',
'Field survey has been scheduled for 25 June.',
0,
'2026-06-24 15:20:00'
),

(
'notif-003',
'farmer-001',
'Survey Completed',
'Your crop survey has been completed successfully.',
1,
'2026-06-25 17:00:00'
),

(
'notif-004',
'farmer-001',
'Claim Approved',
'Your hailstorm claim has been approved.',
1,
'2026-06-26 10:15:00'
),

(
'notif-005',
'farmer-001',
'Payment Released',
'Insurance compensation has been credited.',
1,
'2026-06-27 13:10:00'
),

(
'notif-006',
'farmer-001',
'New Soil Report',
'A new soil health report has been generated.',
0,
'2026-06-28 08:30:00'
),

(
'notif-007',
'farmer-001',
'Weather Alert',
'Heavy rainfall is expected in your village over the next 48 hours.',
0,
'2026-06-29 07:00:00'
),

(
'notif-008',
'farmer-001',
'Policy Renewal Reminder',
'Your crop insurance policy expires in 30 days.',
0,
'2026-06-29 18:00:00'
),

(
'notif-009',
'farmer-001',
'Profile Update Approved',
'Your profile update request has been approved.',
1,
'2026-06-30 09:10:00'
),

(
'notif-010',
'farmer-001',
'Report Generated',
'Yield prediction report is now available.',
0,
'2026-06-30 11:30:00'
);

INSERT INTO policy_change_requests
(id, policy_id, request_type, current_value, requested_value, reason, status, reviewed_by, review_comments, created_at)
VALUES

(
'pcr-001',
'policy-001',
'Coverage Amount',
'200000',
'250000',
'Expanded cultivation area',
'Pending',
NULL,
NULL,
'2026-06-20 10:15:00'
),

(
'pcr-002',
'policy-002',
'Crop Type',
'Rice',
'Maize',
'Changed crop after sowing',
'Approved',
'550e8400-e29b-41d4-a716-446655440000',
'Approved after verification',
'2026-05-11 11:20:00'
),

(
'pcr-003',
'policy-002',
'Agency Name',
'Maharashtra Agri Insurance',
'Pune Regional Office',
'Requested servicing branch change',
'Rejected',
'550e8400-e29b-41d4-a716-446655440000',
'Agency cannot be changed during active policy period',
'2026-04-18 15:30:00'
),

(
'pcr-004',
'policy-001',
'Coverage Level',
'80%',
'90%',
'Need higher protection',
'Approved',
'550e8400-e29b-41d4-a716-446655440000',
'Approved',
'2026-03-22 09:45:00'
);

INSERT INTO policy_cancellation_requests
(id, policy_id, reason, status, reviewed_by, review_comments, created_at)
VALUES

(
'pcancel-001',
'policy-003',
'Farmland sold',
'Approved',
'550e8400-e29b-41d4-a716-446655440000',
'Supporting documents verified',
'2025-11-18 12:00:00'
),

(
'pcancel-002',
'policy-002',
'Crop cultivation discontinued',
'Pending',
NULL,
NULL,
'2026-06-15 16:30:00'
),

(
'pcancel-003',
'policy-001',
'Duplicate insurance policy',
'Rejected',
'550e8400-e29b-41d4-a716-446655440000',
'Existing policy is valid',
'2026-02-28 14:10:00'
);

INSERT INTO profile_update_requests
(id, farmer_id, field_name, current_value, requested_value, reason, status, reviewed_by, review_comments, created_at)
VALUES

(
'profile-001',
'farmer-001',
'phone',
'9876543210',
'9123456780',
'Changed mobile number',
'Approved',
'550e8400-e29b-41d4-a716-446655440000',
'Verified via OTP',
'2026-05-10 11:15:00'
),

(
'profile-002',
'farmer-001',
'address',
'Village Marunji',
'Village Hinjewadi',
'Shifted residence',
'Pending',
NULL,
NULL,
'2026-06-14 13:40:00'
),

(
'profile-003',
'farmer-001',
'email',
'rajesh@example.com',
'rajesh.patil@gmail.com',
'Using new email address',
'Rejected',
'550e8400-e29b-41d4-a716-446655440000',
'Email already exists',
'2026-04-08 10:00:00'
);
COMMIT;
