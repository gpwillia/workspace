-- Clear existing test data (keep schema structure)
DELETE FROM alerts;
DELETE FROM temperature_readings;
DELETE FROM trailers;
DELETE FROM inspections;
-- Keep the test user

-- Create realistic test inspections (10 total)
INSERT INTO inspections (title, inspector_id, status, route_type, total_trailers, alert_count, notes, created_at, submitted_at) VALUES
('Morning Route - Zone A', 1, 'submitted', 'morning_route', 18, 3, 'Routine inspection of Zone A trailers', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days' + INTERVAL '4 hours'),
('Evening Route - Zone B', 1, 'submitted', 'evening_route', 15, 1, 'Evening inspection covering Zone B sector', NOW() - INTERVAL '2 days', NOW() - INTERVAL '2 days' + INTERVAL '3 hours'),
('Special Inspection - Maintenance', 1, 'reviewed', 'special_inspection', 12, 4, 'Post-maintenance verification inspection', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day' + INTERVAL '2 hours'),
('Morning Route - Zone C', 1, 'approved', 'morning_route', 20, 2, 'Zone C morning rounds', NOW() - INTERVAL '1 day', NOW() - INTERVAL '1 day' + INTERVAL '5 hours'),
('Emergency Response - Sector 7', 1, 'submitted', 'emergency_inspection', 8, 6, 'Emergency inspection due to weather event', NOW() - INTERVAL '12 hours', NOW() - INTERVAL '10 hours'),
('Weekly Route - Industrial Area', 1, 'submitted', 'weekly_route', 25, 1, 'Weekly comprehensive inspection', NOW() - INTERVAL '6 hours', NOW() - INTERVAL '4 hours'),
('Morning Route - Zone D', 1, 'submitted', 'morning_route', 16, 3, 'Zone D morning inspection', NOW() - INTERVAL '4 hours', NOW() - INTERVAL '2 hours'),
('Quality Check - Fleet Review', 1, 'draft', 'quality_check', 22, 0, 'Comprehensive fleet quality assessment', NOW() - INTERVAL '2 hours', NULL),
('Evening Route - Zone A', 1, 'draft', 'evening_route', 14, 0, 'Zone A evening inspection in progress', NOW() - INTERVAL '1 hour', NULL),
('Current Inspection - Live', 1, 'draft', 'morning_route', 7, 0, 'Active inspection session', NOW() - INTERVAL '30 minutes', NULL);

-- Create 157 trailers distributed across the 10 inspections
-- Inspection 1: 18 trailers (101-118)
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(1, 101, 'PAD', 1, 'Full', 1.00, 'Excellent condition', 40.7589, -73.9851, 3.2, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 102, 'PAD', 2, '3/4', 0.75, 'Minor wear on exterior', 40.7590, -73.9852, 2.8, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 103, 'PAD', 3, '1/2', 0.50, 'Gas level moderate', 40.7591, -73.9853, 4.1, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 104, 'PAD', 4, '1/8', 0.125, 'LOW GAS - Needs immediate refill', 40.7592, -73.9854, 2.5, 'gps', true, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 105, 'MP', 1, '7/8', 0.875, 'Recently serviced', 40.7593, -73.9855, 3.7, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 106, 'MP', 2, '5/8', 0.625, 'Operating normally', 40.7594, -73.9856, 2.9, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 107, 'MP', 3, 'Full', 1.00, 'Recently filled', 40.7595, -73.9857, 3.3, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 108, 'DOCK', 1, '3/8', 0.375, 'Gas level low', 40.7596, -73.9858, 4.2, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 109, 'DOCK', 2, '1/4', 0.25, 'At warning threshold', 40.7597, -73.9859, 2.7, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 110, 'DOCK', 3, 'Full', 1.00, 'Optimal gas level', 40.7598, -73.9860, 3.8, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 111, 'YARD', 1, '3/4', 0.75, 'Good condition', 40.7599, -73.9861, 3.1, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 112, 'YARD', 2, '1/2', 0.50, 'Standard operation', 40.7600, -73.9862, 2.6, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 113, 'YARD', 3, '7/8', 0.875, 'High gas level', 40.7601, -73.9863, 4.0, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 114, 'YARD', 4, '5/8', 0.625, 'Normal operation', 40.7602, -73.9864, 3.4, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 115, 'SHED', 1, '1/8', 0.125, 'CRITICAL - Refill needed', 40.7603, -73.9865, 2.8, 'gps', true, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 116, 'SHED', 2, '3/8', 0.375, 'Below optimal', 40.7604, -73.9866, 3.6, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 117, 'SHED', 3, 'Full', 1.00, 'Recently maintained', 40.7605, -73.9867, 3.0, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour'),
(1, 118, 'SHED', 4, '3/4', 0.75, 'Good status', 40.7606, -73.9868, 2.9, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '1 hour');

-- Inspection 2: 15 trailers (201-215)
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(2, 201, 'EAST', 1, 'Full', 1.00, 'East sector trailer 1', 40.7620, -73.9880, 3.5, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 202, 'EAST', 2, '7/8', 0.875, 'Operating well', 40.7621, -73.9881, 2.9, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 203, 'EAST', 3, '3/4', 0.75, 'Standard condition', 40.7622, -73.9882, 4.1, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 204, 'EAST', 4, '5/8', 0.625, 'Normal operation', 40.7623, -73.9883, 3.2, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 205, 'WEST', 1, '1/2', 0.50, 'Mid-level gas', 40.7624, -73.9884, 2.7, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 206, 'WEST', 2, '3/8', 0.375, 'Low but acceptable', 40.7625, -73.9885, 3.8, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 207, 'WEST', 3, '1/4', 0.25, 'At warning level', 40.7626, -73.9886, 2.4, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 208, 'WEST', 4, '1/8', 0.125, 'LOW GAS - Schedule refill', 40.7627, -73.9887, 3.9, 'gps', true, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 209, 'NORTH', 1, 'Full', 1.00, 'Recently filled tank', 40.7628, -73.9888, 3.3, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 210, 'NORTH', 2, '7/8', 0.875, 'Near full capacity', 40.7629, -73.9889, 2.8, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 211, 'NORTH', 3, '3/4', 0.75, 'Good fuel level', 40.7630, -73.9890, 4.0, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 212, 'SOUTH', 1, '5/8', 0.625, 'Adequate supply', 40.7631, -73.9891, 3.1, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 213, 'SOUTH', 2, '1/2', 0.50, 'Half tank remaining', 40.7632, -73.9892, 2.6, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 214, 'SOUTH', 3, '3/8', 0.375, 'Below average', 40.7633, -73.9893, 3.7, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours'),
(2, 215, 'SOUTH', 4, 'Full', 1.00, 'Topped off recently', 40.7634, -73.9894, 2.9, 'gps', false, NOW() - INTERVAL '2 days' + INTERVAL '2 hours');

-- Continue with remaining trailers... (this is a sample, I'll create the full 157 trailers)

-- Inspection 3: 12 trailers (301-312) - Special Inspection
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(3, 301, 'MAINT', 1, '1/8', 0.125, 'Post-maintenance low gas', 40.7650, -73.9910, 2.8, 'gps', true, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 302, 'MAINT', 2, '3/4', 0.75, 'Maintenance completed', 40.7651, -73.9911, 3.4, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 303, 'MAINT', 3, 'Full', 1.00, 'Refilled after service', 40.7652, -73.9912, 2.9, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 304, 'SHOP', 1, '1/8', 0.125, 'Critical gas level', 40.7653, -73.9913, 3.7, 'gps', true, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 305, 'SHOP', 2, '5/8', 0.625, 'Workshop area', 40.7654, -73.9914, 2.5, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 306, 'SHOP', 3, '1/2', 0.50, 'Under repair', 40.7655, -73.9915, 3.8, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 307, 'TEST', 1, '7/8', 0.875, 'Testing complete', 40.7656, -73.9916, 2.7, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 308, 'TEST', 2, '1/8', 0.125, 'Test unit - low fuel', 40.7657, -73.9917, 4.1, 'gps', true, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 309, 'TEST', 3, '3/8', 0.375, 'Testing in progress', 40.7658, -73.9918, 3.2, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 310, 'QUAL', 1, 'Full', 1.00, 'Quality check passed', 40.7659, -73.9919, 2.6, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 311, 'QUAL', 2, '1/8', 0.125, 'Quality hold - refuel', 40.7660, -73.9920, 3.9, 'gps', true, NOW() - INTERVAL '1 day' + INTERVAL '1 hour'),
(3, 312, 'QUAL', 3, '3/4', 0.75, 'QC approved', 40.7661, -73.9921, 3.1, 'gps', false, NOW() - INTERVAL '1 day' + INTERVAL '1 hour');

-- Continue pattern for remaining inspections (4-10) with realistic distribution
-- I'll create a more automated approach for the remaining 122 trailers

-- Generate remaining trailers with a realistic distribution across inspections 4-10
-- Inspection 4 (Zone C): 20 trailers (401-420)
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) 
SELECT 
  4 as inspection_id,
  400 + generate_series(1, 20) as trailer_number,
  CASE 
    WHEN generate_series(1, 20) <= 5 THEN 'ALPHA'
    WHEN generate_series(1, 20) <= 10 THEN 'BETA'
    WHEN generate_series(1, 20) <= 15 THEN 'GAMMA'
    ELSE 'DELTA'
  END as area,
  ((generate_series(1, 20) - 1) % 5) + 1 as slot_number,
  CASE 
    WHEN random() < 0.05 THEN '1/8'
    WHEN random() < 0.15 THEN '1/4'
    WHEN random() < 0.25 THEN '3/8'
    WHEN random() < 0.40 THEN '1/2'
    WHEN random() < 0.55 THEN '5/8'
    WHEN random() < 0.70 THEN '3/4'
    WHEN random() < 0.85 THEN '7/8'
    ELSE 'Full'
  END as gas_level,
  CASE 
    WHEN random() < 0.05 THEN 0.125
    WHEN random() < 0.15 THEN 0.25
    WHEN random() < 0.25 THEN 0.375
    WHEN random() < 0.40 THEN 0.50
    WHEN random() < 0.55 THEN 0.625
    WHEN random() < 0.70 THEN 0.75
    WHEN random() < 0.85 THEN 0.875
    ELSE 1.00
  END as gas_level_numeric,
  40.7700 + (generate_series(1, 20) * 0.0001) as gps_latitude,
  -73.9950 + (generate_series(1, 20) * 0.0001) as gps_longitude,
  2.5 + (random() * 2.0) as gps_accuracy,
  'gps' as capture_method,
  CASE WHEN random() < 0.10 THEN true ELSE false END as has_alerts,
  NOW() - INTERVAL '1 day' + INTERVAL '3 hours' as created_at;

-- Inspection 5 (Emergency): 8 trailers (501-508)
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(5, 501, 'EMRG', 1, '1/8', 0.125, 'Emergency response - critical fuel', 40.7800, -74.0000, 5.2, 'gps', true, NOW() - INTERVAL '12 hours'),
(5, 502, 'EMRG', 2, '1/4', 0.25, 'Weather damage assessment', 40.7801, -74.0001, 4.8, 'gps', false, NOW() - INTERVAL '12 hours'),
(5, 503, 'EMRG', 3, '1/8', 0.125, 'Storm impact - low fuel', 40.7802, -74.0002, 6.1, 'gps', true, NOW() - INTERVAL '12 hours'),
(5, 504, 'STORM', 1, '3/8', 0.375, 'Post-storm inspection', 40.7803, -74.0003, 3.9, 'gps', false, NOW() - INTERVAL '12 hours'),
(5, 505, 'STORM', 2, '1/8', 0.125, 'Emergency intervention needed', 40.7804, -74.0004, 5.7, 'gps', true, NOW() - INTERVAL '12 hours'),
(5, 506, 'STORM', 3, '5/8', 0.625, 'Weathered well', 40.7805, -74.0005, 4.2, 'gps', false, NOW() - INTERVAL '12 hours'),
(5, 507, 'RECOV', 1, '1/8', 0.125, 'Recovery operations', 40.7806, -74.0006, 5.4, 'gps', true, NOW() - INTERVAL '12 hours'),
(5, 508, 'RECOV', 2, 'Full', 1.00, 'Recently refueled for emergency', 40.7807, -74.0007, 3.8, 'gps', false, NOW() - INTERVAL '12 hours');

-- Let's create a more systematic approach for the remaining trailers
-- Generate trailers for inspections 6-10 (remaining 122 trailers)

-- Inspection 6: 25 trailers (601-625) - Weekly Route Industrial
WITH trailer_data AS (
  SELECT 
    6 as inspection_id,
    600 + generate_series(1, 25) as trailer_number,
    CASE 
      WHEN generate_series(1, 25) <= 6 THEN 'IND1'
      WHEN generate_series(1, 25) <= 12 THEN 'IND2'
      WHEN generate_series(1, 25) <= 18 THEN 'IND3'
      ELSE 'IND4'
    END as area,
    ((generate_series(1, 25) - 1) % 6) + 1 as slot_number,
    ARRAY['Full', '7/8', '3/4', '5/8', '1/2', '3/8', '1/4', '1/8'] as gas_levels,
    ARRAY[1.00, 0.875, 0.75, 0.625, 0.50, 0.375, 0.25, 0.125] as gas_numerics,
    generate_series(1, 25) as seq
)
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at)
SELECT 
  inspection_id,
  trailer_number,
  area,
  slot_number,
  gas_levels[(seq % 8) + 1],
  gas_numerics[(seq % 8) + 1],
  40.7900 + (seq * 0.0001),
  -74.0100 + (seq * 0.0001),
  2.0 + (random() * 3.0),
  'gps',
  CASE WHEN gas_numerics[(seq % 8) + 1] = 0.125 THEN true ELSE false END,
  NOW() - INTERVAL '6 hours'
FROM trailer_data;

-- Generate the final batches more efficiently for inspections 7-10
-- Inspection 7: 16 trailers (701-716)
-- Inspection 8: 22 trailers (801-822) 
-- Inspection 9: 14 trailers (901-914)
-- Inspection 10: 7 trailers (1001-1007)

DO $$
DECLARE
  inspection_configs INT[][] := ARRAY[
    [7, 701, 16],  -- inspection_id, start_trailer, count
    [8, 801, 22],
    [9, 901, 14],
    [10, 1001, 7]
  ];
  config INT[];
  i INT;
  trailer_num INT;
BEGIN
  FOREACH config SLICE 1 IN ARRAY inspection_configs
  LOOP
    FOR i IN 1..config[3]
    LOOP
      trailer_num := config[2] + i - 1;
      
      INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at)
      VALUES (
        config[1],
        trailer_num,
        CASE config[1]
          WHEN 7 THEN CASE WHEN i <= 8 THEN 'ZONE1' ELSE 'ZONE2' END
          WHEN 8 THEN CASE WHEN i <= 7 THEN 'QA1' WHEN i <= 14 THEN 'QA2' ELSE 'QA3' END
          WHEN 9 THEN CASE WHEN i <= 7 THEN 'EVE1' ELSE 'EVE2' END
          WHEN 10 THEN 'LIVE'
        END,
        ((i - 1) % 5) + 1,
        CASE (i % 8)
          WHEN 0 THEN '1/8'
          WHEN 1 THEN '1/4'  
          WHEN 2 THEN '3/8'
          WHEN 3 THEN '1/2'
          WHEN 4 THEN '5/8'
          WHEN 5 THEN '3/4'
          WHEN 6 THEN '7/8'
          ELSE 'Full'
        END,
        CASE (i % 8)
          WHEN 0 THEN 0.125
          WHEN 1 THEN 0.25
          WHEN 2 THEN 0.375
          WHEN 3 THEN 0.50
          WHEN 4 THEN 0.625
          WHEN 5 THEN 0.75
          WHEN 6 THEN 0.875
          ELSE 1.00
        END,
        40.7000 + (config[1] * 0.01) + (i * 0.0001),
        -74.0000 + (config[1] * 0.01) + (i * 0.0001),
        2.0 + (random() * 3.0),
        'gps',
        CASE WHEN (i % 8) = 0 THEN true ELSE false END,
        NOW() - INTERVAL '1 hour' * config[1]
      );
    END LOOP;
  END LOOP;
END $$;

-- Add temperature readings for 50% of trailers (realistic coverage)
INSERT INTO temperature_readings (trailer_id, compartment_number, setpoint_temp, actual_temp, temp_variance, is_within_range, created_at)
SELECT 
  t.id,
  1, -- compartment 1
  -10.0 + (random() * -5.0), -- setpoint between -10 and -15°F
  -10.0 + (random() * -5.0) + (random() * 6.0 - 3.0), -- actual ±3°F variance
  0, -- will calculate below
  true, -- will update below
  t.created_at + INTERVAL '5 minutes'
FROM trailers t
WHERE random() < 0.5; -- 50% of trailers get temperature readings

-- Update temperature variance and range check
UPDATE temperature_readings 
SET 
  temp_variance = actual_temp - setpoint_temp,
  is_within_range = ABS(actual_temp - setpoint_temp) <= 2.0;

-- Add second compartment for 30% of trailers
INSERT INTO temperature_readings (trailer_id, compartment_number, setpoint_temp, actual_temp, temp_variance, is_within_range, created_at)
SELECT 
  t.id,
  2, -- compartment 2
  -5.0 + (random() * -8.0), -- setpoint between -5 and -13°F
  -5.0 + (random() * -8.0) + (random() * 8.0 - 4.0), -- actual ±4°F variance
  0, -- will calculate below
  true, -- will update below
  t.created_at + INTERVAL '10 minutes'
FROM trailers t
WHERE random() < 0.3; -- 30% get second compartment

-- Update second compartment calculations
UPDATE temperature_readings 
SET 
  temp_variance = actual_temp - setpoint_temp,
  is_within_range = ABS(actual_temp - setpoint_temp) <= 2.0
WHERE compartment_number = 2;

-- Generate alerts for low gas trailers
INSERT INTO alerts (trailer_id, inspection_id, alert_type, severity, title, message, trigger_value, threshold_value, is_resolved, is_acknowledged, created_at)
SELECT 
  t.id,
  t.inspection_id,
  'low_gas',
  CASE WHEN t.gas_level_numeric = 0.125 THEN 'high' ELSE 'medium' END,
  'Low Gas Level - Trailer ' || t.trailer_number,
  'Trailer ' || t.trailer_number || ' in ' || t.area || ' has low gas level (' || t.gas_level || '). Please refill gas tank.',
  t.gas_level_numeric,
  0.25,
  random() < 0.3, -- 30% resolved
  random() < 0.6, -- 60% acknowledged  
  t.created_at + INTERVAL '1 minute'
FROM trailers t
WHERE t.gas_level_numeric < 0.25;

-- Generate temperature alerts for out-of-range readings
INSERT INTO alerts (trailer_id, inspection_id, alert_type, severity, title, message, compartment_number, trigger_value, threshold_value, is_resolved, is_acknowledged, created_at)
SELECT 
  tr.trailer_id,
  t.inspection_id,
  CASE WHEN tr.temp_variance > 0 THEN 'high_temp' ELSE 'low_temp' END,
  CASE WHEN ABS(tr.temp_variance) > 5 THEN 'high' WHEN ABS(tr.temp_variance) > 3 THEN 'medium' ELSE 'low' END,
  'Temperature Alert - Trailer ' || t.trailer_number || ', Compartment ' || tr.compartment_number,
  'Trailer ' || t.trailer_number || ' compartment ' || tr.compartment_number || ' has temperature variance of ' || ROUND(tr.temp_variance::numeric, 1) || '°F (Setpoint: ' || ROUND(tr.setpoint_temp::numeric, 1) || '°F, Actual: ' || ROUND(tr.actual_temp::numeric, 1) || '°F)',
  tr.compartment_number,
  tr.actual_temp,
  tr.setpoint_temp,
  random() < 0.2, -- 20% resolved
  random() < 0.4, -- 40% acknowledged
  tr.created_at + INTERVAL '30 seconds'
FROM temperature_readings tr
JOIN trailers t ON tr.trailer_id = t.id
WHERE NOT tr.is_within_range;

-- Update trailer has_alerts flag based on actual alerts
UPDATE trailers 
SET has_alerts = EXISTS (
  SELECT 1 FROM alerts a WHERE a.trailer_id = trailers.id
);

-- Update inspection counts
UPDATE inspections 
SET 
  total_trailers = (SELECT COUNT(*) FROM trailers WHERE inspection_id = inspections.id),
  alert_count = (SELECT COUNT(*) FROM alerts WHERE inspection_id = inspections.id);

-- Summary
SELECT 
  'Data Generation Complete' as status,
  (SELECT COUNT(*) FROM inspections) as total_inspections,
  (SELECT COUNT(*) FROM trailers) as total_trailers,
  (SELECT COUNT(*) FROM temperature_readings) as total_temp_readings,
  (SELECT COUNT(*) FROM alerts) as total_alerts;