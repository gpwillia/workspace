-- Clear existing test data and create comprehensive 157 trailer dataset
-- Clear existing data
DELETE FROM alerts;
DELETE FROM temperature_readings;
DELETE FROM trailers;
DELETE FROM inspections;

-- Create 10 realistic inspections with AZ military times
INSERT INTO inspections (id, title, inspector_id, status, route_type, notes, created_at, submitted_at) VALUES
(1, 'Morning Route - PAD Section', 1, 'submitted', 'morning_route', 'PAD morning inspection with 18 trailers', '2026-03-17 06:00:00', '2026-03-17 10:00:00'),
(2, 'Evening Route - MP Section', 1, 'submitted', 'evening_route', 'MP evening coverage - 15 trailers', '2026-03-17 14:00:00', '2026-03-17 17:00:00'),
(3, 'Special Inspection - Maintenance', 1, 'reviewed', 'special_inspection', 'Post-maintenance check - 12 trailers', '2026-03-18 08:00:00', '2026-03-18 10:00:00'),
(4, 'Comprehensive Route - Both Sections', 1, 'approved', 'morning_route', 'PAD and MP comprehensive check - 20 trailers', '2026-03-18 06:30:00', '2026-03-18 11:30:00'),
(5, 'Emergency Response', 1, 'submitted', 'emergency_inspection', 'Emergency weather response - 8 trailers', '2026-03-19 07:00:00', '2026-03-19 09:00:00'),
(6, 'Weekly Industrial Route', 1, 'submitted', 'weekly_route', 'Weekly comprehensive - 25 trailers', '2026-03-19 13:00:00', '2026-03-19 15:00:00'),
(7, 'MP Morning Route', 1, 'submitted', 'morning_route', 'MP morning rounds - 16 trailers', '2026-03-19 15:00:00', '2026-03-19 17:00:00'),
(8, 'Quality Assessment', 1, 'draft', 'quality_check', 'Fleet quality review - 22 trailers', '2026-03-19 17:00:00', NULL),
(9, 'PAD Evening Route', 1, 'draft', 'evening_route', 'PAD evening check - 14 trailers', '2026-03-19 18:00:00', NULL),
(10, 'Live Inspection Session', 1, 'draft', 'morning_route', 'Current active inspection - 7 trailers', '2026-03-19 18:30:00', NULL);

-- Reset sequence to match our IDs
SELECT setval('inspections_id_seq', 10);

-- Arizona GPS Coordinates: PAD: 33.4742, -112.1207 | MP: 33.4739, -112.1218

-- Inspection 1: 18 trailers (101-118) - Mixed PAD/MP
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(1, 101, 'PAD', 1, 'Full', 1.00, 'Excellent condition', 33.4742, -112.1207, 3.2, 'gps', false, '2026-03-17 06:15:00'),
(1, 102, 'PAD', 2, '3/4', 0.75, 'Good condition', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-17 06:20:00'),
(1, 103, 'PAD', 3, '1/2', 0.50, 'Standard operation', 33.4742, -112.1207, 4.1, 'gps', false, '2026-03-17 06:25:00'),
(1, 104, 'PAD', 4, '1/8', 0.125, 'LOW GAS - Needs refill', 33.4742, -112.1207, 2.5, 'gps', true, '2026-03-17 06:30:00'),
(1, 105, 'MP', 1, '7/8', 0.875, 'Recently serviced', 33.4739, -112.1218, 3.7, 'gps', false, '2026-03-17 06:35:00'),
(1, 106, 'MP', 2, '5/8', 0.625, 'Normal operation', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-17 06:40:00'),
(1, 107, 'MP', 3, 'Full', 1.00, 'Recently filled', 33.4739, -112.1218, 3.3, 'gps', false, '2026-03-17 06:45:00'),
(1, 108, 'PAD', 5, '3/8', 0.375, 'Moderate gas level', 33.4742, -112.1207, 4.2, 'gps', false, '2026-03-17 06:50:00'),
(1, 109, 'PAD', 6, '1/4', 0.25, 'At warning threshold', 33.4742, -112.1207, 2.7, 'gps', false, '2026-03-17 06:55:00'),
(1, 110, 'PAD', 7, 'Full', 1.00, 'Optimal condition', 33.4742, -112.1207, 3.8, 'gps', false, '2026-03-17 07:00:00'),
(1, 111, 'MP', 4, '3/4', 0.75, 'Good status', 33.4739, -112.1218, 3.1, 'gps', false, '2026-03-17 07:05:00'),
(1, 112, 'MP', 5, '1/2', 0.50, 'Mid-level gas', 33.4739, -112.1218, 2.6, 'gps', false, '2026-03-17 07:10:00'),
(1, 113, 'MP', 6, '7/8', 0.875, 'Near full', 33.4739, -112.1218, 4.0, 'gps', false, '2026-03-17 07:15:00'),
(1, 114, 'MP', 7, '5/8', 0.625, 'Adequate supply', 33.4739, -112.1218, 3.4, 'gps', false, '2026-03-17 07:20:00'),
(1, 115, 'PAD', 8, '1/8', 0.125, 'CRITICAL - Refill needed', 33.4742, -112.1207, 2.8, 'gps', true, '2026-03-17 07:25:00'),
(1, 116, 'PAD', 9, '3/8', 0.375, 'Below optimal', 33.4742, -112.1207, 3.6, 'gps', false, '2026-03-17 07:30:00'),
(1, 117, 'PAD', 10, 'Full', 1.00, 'Recently maintained', 33.4742, -112.1207, 3.0, 'gps', false, '2026-03-17 07:35:00'),
(1, 118, 'MP', 8, '3/4', 0.75, 'Good operational status', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-17 07:40:00');

-- Inspection 2: 15 trailers (201-215) - MP Section Evening
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(2, 201, 'MP', 1, 'Full', 1.00, 'MP evening unit 1', 33.4739, -112.1218, 3.5, 'gps', false, '2026-03-17 14:15:00'),
(2, 202, 'MP', 2, '7/8', 0.875, 'Well maintained', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-17 14:20:00'),
(2, 203, 'MP', 3, '3/4', 0.75, 'Standard condition', 33.4739, -112.1218, 4.1, 'gps', false, '2026-03-17 14:25:00'),
(2, 204, 'MP', 4, '5/8', 0.625, 'Normal operation', 33.4739, -112.1218, 3.2, 'gps', false, '2026-03-17 14:30:00'),
(2, 205, 'PAD', 1, '1/2', 0.50, 'Half tank level', 33.4742, -112.1207, 2.7, 'gps', false, '2026-03-17 14:35:00'),
(2, 206, 'PAD', 2, '3/8', 0.375, 'Low but acceptable', 33.4742, -112.1207, 3.8, 'gps', false, '2026-03-17 14:40:00'),
(2, 207, 'PAD', 3, '1/4', 0.25, 'At warning threshold', 33.4742, -112.1207, 2.4, 'gps', false, '2026-03-17 14:45:00'),
(2, 208, 'PAD', 4, '1/8', 0.125, 'LOW GAS - Schedule refill', 33.4742, -112.1207, 3.9, 'gps', true, '2026-03-17 14:50:00'),
(2, 209, 'MP', 5, 'Full', 1.00, 'Full tank status', 33.4739, -112.1218, 3.3, 'gps', false, '2026-03-17 14:55:00'),
(2, 210, 'MP', 6, '7/8', 0.875, 'Near capacity', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-17 15:00:00'),
(2, 211, 'MP', 7, '3/4', 0.75, 'Good fuel level', 33.4739, -112.1218, 4.0, 'gps', false, '2026-03-17 15:05:00'),
(2, 212, 'PAD', 5, '5/8', 0.625, 'Adequate level', 33.4742, -112.1207, 3.1, 'gps', false, '2026-03-17 15:10:00'),
(2, 213, 'PAD', 6, '1/2', 0.50, 'Half remaining', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-17 15:15:00'),
(2, 214, 'PAD', 7, '3/8', 0.375, 'Below average', 33.4742, -112.1207, 3.7, 'gps', false, '2026-03-17 15:20:00'),
(2, 215, 'MP', 8, 'Full', 1.00, 'Recently topped off', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-17 15:25:00');

-- Inspection 3: 12 trailers (301-312) - Maintenance check
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(3, 301, 'PAD', 1, 'Full', 1.00, 'Post-maintenance full', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-18 08:15:00'),
(3, 302, 'PAD', 2, '7/8', 0.875, 'Maintenance complete', 33.4742, -112.1207, 3.1, 'gps', false, '2026-03-18 08:20:00'),
(3, 303, 'PAD', 3, '3/4', 0.75, 'System check OK', 33.4742, -112.1207, 2.5, 'gps', false, '2026-03-18 08:25:00'),
(3, 304, 'MP', 1, '5/8', 0.625, 'Routine service', 33.4739, -112.1218, 3.7, 'gps', false, '2026-03-18 08:30:00'),
(3, 305, 'MP', 2, '1/2', 0.50, 'Workshop check', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-18 08:35:00'),
(3, 306, 'MP', 3, '3/8', 0.375, 'Under maintenance', 33.4739, -112.1218, 4.0, 'gps', false, '2026-03-18 08:40:00'),
(3, 307, 'PAD', 4, '1/4', 0.25, 'Service in progress', 33.4742, -112.1207, 3.2, 'gps', false, '2026-03-18 08:45:00'),
(3, 308, 'PAD', 5, 'Full', 1.00, 'Service complete', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-18 08:50:00'),
(3, 309, 'MP', 4, '7/8', 0.875, 'Service bay check', 33.4739, -112.1218, 3.5, 'gps', false, '2026-03-18 08:55:00'),
(3, 310, 'MP', 5, '3/4', 0.75, 'Maintenance bay', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-18 09:00:00'),
(3, 311, 'PAD', 6, '5/8', 0.625, 'Final inspection', 33.4742, -112.1207, 3.4, 'gps', false, '2026-03-18 09:05:00'),
(3, 312, 'PAD', 7, '1/2', 0.50, 'Complete', 33.4742, -112.1207, 2.7, 'gps', false, '2026-03-18 09:10:00');

-- Inspection 4: 20 trailers (401-420) - Comprehensive both sections
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(4, 401, 'PAD', 1, 'Full', 1.00, 'PAD sector 1', 33.4742, -112.1207, 3.0, 'gps', false, '2026-03-18 06:45:00'),
(4, 402, 'PAD', 2, '7/8', 0.875, 'PAD sector 2', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-18 06:50:00'),
(4, 403, 'PAD', 3, '3/4', 0.75, 'PAD sector 3', 33.4742, -112.1207, 3.8, 'gps', false, '2026-03-18 06:55:00'),
(4, 404, 'PAD', 4, '5/8', 0.625, 'PAD sector 4', 33.4742, -112.1207, 2.5, 'gps', false, '2026-03-18 07:00:00'),
(4, 405, 'PAD', 5, '1/2', 0.50, 'PAD sector 5', 33.4742, -112.1207, 3.6, 'gps', false, '2026-03-18 07:05:00'),
(4, 406, 'PAD', 6, '3/8', 0.375, 'PAD sector 6', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-18 07:10:00'),
(4, 407, 'PAD', 7, '1/4', 0.25, 'PAD sector 7', 33.4742, -112.1207, 4.1, 'gps', false, '2026-03-18 07:15:00'),
(4, 408, 'PAD', 8, '1/8', 0.125, 'LOW - PAD sector 8', 33.4742, -112.1207, 2.7, 'gps', true, '2026-03-18 07:20:00'),
(4, 409, 'PAD', 9, 'Full', 1.00, 'PAD sector 9', 33.4742, -112.1207, 3.3, 'gps', false, '2026-03-18 07:25:00'),
(4, 410, 'PAD', 10, '7/8', 0.875, 'PAD sector 10', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-18 07:30:00'),
(4, 411, 'MP', 1, '3/4', 0.75, 'MP sector 1', 33.4739, -112.1218, 3.7, 'gps', false, '2026-03-18 07:35:00'),
(4, 412, 'MP', 2, '5/8', 0.625, 'MP sector 2', 33.4739, -112.1218, 2.6, 'gps', false, '2026-03-18 07:40:00'),
(4, 413, 'MP', 3, '1/2', 0.50, 'MP sector 3', 33.4739, -112.1218, 3.9, 'gps', false, '2026-03-18 07:45:00'),
(4, 414, 'MP', 4, '3/8', 0.375, 'MP sector 4', 33.4739, -112.1218, 2.4, 'gps', false, '2026-03-18 07:50:00'),
(4, 415, 'MP', 5, '1/4', 0.25, 'MP sector 5', 33.4739, -112.1218, 3.5, 'gps', false, '2026-03-18 07:55:00'),
(4, 416, 'MP', 6, 'Full', 1.00, 'MP sector 6', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-18 08:00:00'),
(4, 417, 'MP', 7, '7/8', 0.875, 'MP sector 7', 33.4739, -112.1218, 3.2, 'gps', false, '2026-03-18 08:05:00'),
(4, 418, 'MP', 8, '3/4', 0.75, 'MP sector 8', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-18 08:10:00'),
(4, 419, 'MP', 9, '5/8', 0.625, 'MP sector 9', 33.4739, -112.1218, 4.0, 'gps', false, '2026-03-18 08:15:00'),
(4, 420, 'MP', 10, '1/8', 0.125, 'CRITICAL - MP sector 10', 33.4739, -112.1218, 2.5, 'gps', true, '2026-03-18 08:20:00');

-- Inspection 5: 8 trailers (501-508) - Emergency response
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(5, 501, 'PAD', 1, 'Full', 1.00, 'Emergency unit 1', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-19 07:15:00'),
(5, 502, 'PAD', 2, '3/4', 0.75, 'Emergency unit 2', 33.4742, -112.1207, 3.4, 'gps', false, '2026-03-19 07:20:00'),
(5, 503, 'PAD', 3, '1/2', 0.50, 'Emergency unit 3', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-19 07:25:00'),
(5, 504, 'PAD', 4, '1/4', 0.25, 'Emergency unit 4', 33.4742, -112.1207, 3.9, 'gps', false, '2026-03-19 07:30:00'),
(5, 505, 'MP', 1, '1/8', 0.125, 'LOW - Emergency unit 5', 33.4739, -112.1218, 2.7, 'gps', true, '2026-03-19 07:35:00'),
(5, 506, 'MP', 2, '7/8', 0.875, 'Emergency unit 6', 33.4739, -112.1218, 3.8, 'gps', false, '2026-03-19 07:40:00'),
(5, 507, 'MP', 3, '5/8', 0.625, 'Emergency unit 7', 33.4739, -112.1218, 2.5, 'gps', false, '2026-03-19 07:45:00'),
(5, 508, 'MP', 4, '3/8', 0.375, 'Emergency unit 8', 33.4739, -112.1218, 3.2, 'gps', false, '2026-03-19 07:50:00');

-- Inspection 6: 25 trailers (601-625) - Weekly comprehensive
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(6, 601, 'PAD', 1, 'Full', 1.00, 'Weekly PAD-1', 33.4742, -112.1207, 3.1, 'gps', false, '2026-03-19 13:15:00'),
(6, 602, 'PAD', 2, '7/8', 0.875, 'Weekly PAD-2', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 13:20:00'),
(6, 603, 'PAD', 3, '3/4', 0.75, 'Weekly PAD-3', 33.4742, -112.1207, 3.7, 'gps', false, '2026-03-19 13:25:00'),
(6, 604, 'PAD', 4, '5/8', 0.625, 'Weekly PAD-4', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-19 13:30:00'),
(6, 605, 'PAD', 5, '1/2', 0.50, 'Weekly PAD-5', 33.4742, -112.1207, 4.0, 'gps', false, '2026-03-19 13:35:00'),
(6, 606, 'PAD', 6, '3/8', 0.375, 'Weekly PAD-6', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-19 13:40:00'),
(6, 607, 'PAD', 7, '1/4', 0.25, 'Weekly PAD-7', 33.4742, -112.1207, 3.5, 'gps', false, '2026-03-19 13:45:00'),
(6, 608, 'PAD', 8, '1/8', 0.125, 'LOW - Weekly PAD-8', 33.4742, -112.1207, 2.4, 'gps', true, '2026-03-19 13:50:00'),
(6, 609, 'PAD', 9, 'Full', 1.00, 'Weekly PAD-9', 33.4742, -112.1207, 3.6, 'gps', false, '2026-03-19 13:55:00'),
(6, 610, 'PAD', 10, '7/8', 0.875, 'Weekly PAD-10', 33.4742, -112.1207, 2.7, 'gps', false, '2026-03-19 14:00:00'),
(6, 611, 'PAD', 11, '3/4', 0.75, 'Weekly PAD-11', 33.4742, -112.1207, 3.8, 'gps', false, '2026-03-19 14:05:00'),
(6, 612, 'PAD', 12, '5/8', 0.625, 'Weekly PAD-12', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 14:10:00'),
(6, 613, 'MP', 1, '1/2', 0.50, 'Weekly MP-1', 33.4739, -112.1218, 3.3, 'gps', false, '2026-03-19 14:15:00'),
(6, 614, 'MP', 2, '3/8', 0.375, 'Weekly MP-2', 33.4739, -112.1218, 2.5, 'gps', false, '2026-03-19 14:20:00'),
(6, 615, 'MP', 3, '1/4', 0.25, 'Weekly MP-3', 33.4739, -112.1218, 3.9, 'gps', false, '2026-03-19 14:25:00'),
(6, 616, 'MP', 4, 'Full', 1.00, 'Weekly MP-4', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-19 14:30:00'),
(6, 617, 'MP', 5, '7/8', 0.875, 'Weekly MP-5', 33.4739, -112.1218, 3.2, 'gps', false, '2026-03-19 14:35:00'),
(6, 618, 'MP', 6, '3/4', 0.75, 'Weekly MP-6', 33.4739, -112.1218, 2.6, 'gps', false, '2026-03-19 14:40:00'),
(6, 619, 'MP', 7, '5/8', 0.625, 'Weekly MP-7', 33.4739, -112.1218, 3.7, 'gps', false, '2026-03-19 14:45:00'),
(6, 620, 'MP', 8, '1/2', 0.50, 'Weekly MP-8', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-19 14:50:00'),
(6, 621, 'MP', 9, '3/8', 0.375, 'Weekly MP-9', 33.4739, -112.1218, 3.4, 'gps', false, '2026-03-19 14:55:00'),
(6, 622, 'MP', 10, '1/4', 0.25, 'Weekly MP-10', 33.4739, -112.1218, 2.7, 'gps', false, '2026-03-19 15:00:00'),
(6, 623, 'MP', 11, '1/8', 0.125, 'CRITICAL - Weekly MP-11', 33.4739, -112.1218, 3.8, 'gps', true, '2026-03-19 15:05:00'),
(6, 624, 'MP', 12, 'Full', 1.00, 'Weekly MP-12', 33.4739, -112.1218, 2.4, 'gps', false, '2026-03-19 15:10:00'),
(6, 625, 'MP', 13, '7/8', 0.875, 'Weekly MP-13', 33.4739, -112.1218, 3.3, 'gps', false, '2026-03-19 15:15:00');

-- Inspection 7: 16 trailers (701-716) - MP Morning
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(7, 701, 'MP', 1, 'Full', 1.00, 'MP morning 1', 33.4739, -112.1218, 3.0, 'gps', false, '2026-03-19 15:15:00'),
(7, 702, 'MP', 2, '7/8', 0.875, 'MP morning 2', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-19 15:20:00'),
(7, 703, 'MP', 3, '3/4', 0.75, 'MP morning 3', 33.4739, -112.1218, 3.6, 'gps', false, '2026-03-19 15:25:00'),
(7, 704, 'MP', 4, '5/8', 0.625, 'MP morning 4', 33.4739, -112.1218, 2.5, 'gps', false, '2026-03-19 15:30:00'),
(7, 705, 'MP', 5, '1/2', 0.50, 'MP morning 5', 33.4739, -112.1218, 3.9, 'gps', false, '2026-03-19 15:35:00'),
(7, 706, 'MP', 6, '3/8', 0.375, 'MP morning 6', 33.4739, -112.1218, 2.7, 'gps', false, '2026-03-19 15:40:00'),
(7, 707, 'MP', 7, '1/4', 0.25, 'MP morning 7', 33.4739, -112.1218, 3.4, 'gps', false, '2026-03-19 15:45:00'),
(7, 708, 'MP', 8, '1/8', 0.125, 'LOW - MP morning 8', 33.4739, -112.1218, 2.6, 'gps', true, '2026-03-19 15:50:00'),
(7, 709, 'PAD', 1, 'Full', 1.00, 'PAD morning 1', 33.4742, -112.1207, 3.8, 'gps', false, '2026-03-19 15:55:00'),
(7, 710, 'PAD', 2, '7/8', 0.875, 'PAD morning 2', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 16:00:00'),
(7, 711, 'PAD', 3, '3/4', 0.75, 'PAD morning 3', 33.4742, -112.1207, 3.2, 'gps', false, '2026-03-19 16:05:00'),
(7, 712, 'PAD', 4, '5/8', 0.625, 'PAD morning 4', 33.4742, -112.1207, 2.4, 'gps', false, '2026-03-19 16:10:00'),
(7, 713, 'PAD', 5, '1/2', 0.50, 'PAD morning 5', 33.4742, -112.1207, 3.7, 'gps', false, '2026-03-19 16:15:00'),
(7, 714, 'PAD', 6, '3/8', 0.375, 'PAD morning 6', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-19 16:20:00'),
(7, 715, 'PAD', 7, '1/4', 0.25, 'PAD morning 7', 33.4742, -112.1207, 3.5, 'gps', false, '2026-03-19 16:25:00'),
(7, 716, 'PAD', 8, 'Full', 1.00, 'PAD morning 8', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 16:30:00');

-- Inspection 8: 22 trailers (801-822) - Quality assessment
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(8, 801, 'PAD', 1, 'Full', 1.00, 'Quality check PAD-1', 33.4742, -112.1207, 3.1, 'gps', false, '2026-03-19 17:15:00'),
(8, 802, 'PAD', 2, '7/8', 0.875, 'Quality check PAD-2', 33.4742, -112.1207, 2.7, 'gps', false, '2026-03-19 17:20:00'),
(8, 803, 'PAD', 3, '3/4', 0.75, 'Quality check PAD-3', 33.4742, -112.1207, 3.8, 'gps', false, '2026-03-19 17:25:00'),
(8, 804, 'PAD', 4, '5/8', 0.625, 'Quality check PAD-4', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-19 17:30:00'),
(8, 805, 'PAD', 5, '1/2', 0.50, 'Quality check PAD-5', 33.4742, -112.1207, 3.3, 'gps', false, '2026-03-19 17:35:00'),
(8, 806, 'PAD', 6, '3/8', 0.375, 'Quality check PAD-6', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 17:40:00'),
(8, 807, 'PAD', 7, '1/4', 0.25, 'Quality check PAD-7', 33.4742, -112.1207, 3.6, 'gps', false, '2026-03-19 17:45:00'),
(8, 808, 'PAD', 8, '1/8', 0.125, 'LOW - Quality check PAD-8', 33.4742, -112.1207, 2.5, 'gps', true, '2026-03-19 17:50:00'),
(8, 809, 'PAD', 9, 'Full', 1.00, 'Quality check PAD-9', 33.4742, -112.1207, 3.7, 'gps', false, '2026-03-19 17:55:00'),
(8, 810, 'PAD', 10, '7/8', 0.875, 'Quality check PAD-10', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-19 18:00:00'),
(8, 811, 'PAD', 11, '3/4', 0.75, 'Quality check PAD-11', 33.4742, -112.1207, 3.4, 'gps', false, '2026-03-19 18:05:00'),
(8, 812, 'MP', 1, '5/8', 0.625, 'Quality check MP-1', 33.4739, -112.1218, 2.9, 'gps', false, '2026-03-19 18:10:00'),
(8, 813, 'MP', 2, '1/2', 0.50, 'Quality check MP-2', 33.4739, -112.1218, 3.2, 'gps', false, '2026-03-19 18:15:00'),
(8, 814, 'MP', 3, '3/8', 0.375, 'Quality check MP-3', 33.4739, -112.1218, 2.6, 'gps', false, '2026-03-19 18:20:00'),
(8, 815, 'MP', 4, '1/4', 0.25, 'Quality check MP-4', 33.4739, -112.1218, 3.8, 'gps', false, '2026-03-19 18:25:00'),
(8, 816, 'MP', 5, 'Full', 1.00, 'Quality check MP-5', 33.4739, -112.1218, 2.7, 'gps', false, '2026-03-19 18:30:00'),
(8, 817, 'MP', 6, '7/8', 0.875, 'Quality check MP-6', 33.4739, -112.1218, 3.5, 'gps', false, '2026-03-19 18:35:00'),
(8, 818, 'MP', 7, '3/4', 0.75, 'Quality check MP-7', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-19 18:40:00'),
(8, 819, 'MP', 8, '5/8', 0.625, 'Quality check MP-8', 33.4739, -112.1218, 3.6, 'gps', false, '2026-03-19 18:45:00'),
(8, 820, 'MP', 9, '1/2', 0.50, 'Quality check MP-9', 33.4739, -112.1218, 2.4, 'gps', false, '2026-03-19 18:50:00'),
(8, 821, 'MP', 10, '3/8', 0.375, 'Quality check MP-10', 33.4739, -112.1218, 3.9, 'gps', false, '2026-03-19 18:55:00'),
(8, 822, 'MP', 11, '1/4', 0.25, 'Quality check MP-11', 33.4739, -112.1218, 2.5, 'gps', false, '2026-03-19 19:00:00');

-- Inspection 9: 14 trailers (901-914) - PAD Evening
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(9, 901, 'PAD', 1, 'Full', 1.00, 'PAD evening 1', 33.4742, -112.1207, 3.0, 'gps', false, '2026-03-19 18:15:00'),
(9, 902, 'PAD', 2, '7/8', 0.875, 'PAD evening 2', 33.4742, -112.1207, 2.8, 'gps', false, '2026-03-19 18:20:00'),
(9, 903, 'PAD', 3, '3/4', 0.75, 'PAD evening 3', 33.4742, -112.1207, 3.5, 'gps', false, '2026-03-19 18:25:00'),
(9, 904, 'PAD', 4, '5/8', 0.625, 'PAD evening 4', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-19 18:30:00'),
(9, 905, 'PAD', 5, '1/2', 0.50, 'PAD evening 5', 33.4742, -112.1207, 3.7, 'gps', false, '2026-03-19 18:35:00'),
(9, 906, 'PAD', 6, '3/8', 0.375, 'PAD evening 6', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 18:40:00'),
(9, 907, 'PAD', 7, '1/4', 0.25, 'PAD evening 7', 33.4742, -112.1207, 3.3, 'gps', false, '2026-03-19 18:45:00'),
(9, 908, 'PAD', 8, '1/8', 0.125, 'LOW - PAD evening 8', 33.4742, -112.1207, 2.7, 'gps', true, '2026-03-19 18:50:00'),
(9, 909, 'MP', 1, 'Full', 1.00, 'MP evening 1', 33.4739, -112.1218, 3.6, 'gps', false, '2026-03-19 18:55:00'),
(9, 910, 'MP', 2, '7/8', 0.875, 'MP evening 2', 33.4739, -112.1218, 2.4, 'gps', false, '2026-03-19 19:00:00'),
(9, 911, 'MP', 3, '3/4', 0.75, 'MP evening 3', 33.4739, -112.1218, 3.8, 'gps', false, '2026-03-19 19:05:00'),
(9, 912, 'MP', 4, '5/8', 0.625, 'MP evening 4', 33.4739, -112.1218, 2.5, 'gps', false, '2026-03-19 19:10:00'),
(9, 913, 'MP', 5, '1/2', 0.50, 'MP evening 5', 33.4739, -112.1218, 3.4, 'gps', false, '2026-03-19 19:15:00'),
(9, 914, 'MP', 6, '3/8', 0.375, 'MP evening 6', 33.4739, -112.1218, 2.8, 'gps', false, '2026-03-19 19:20:00');

-- Inspection 10: 7 trailers (1001-1007) - Live session
INSERT INTO trailers (inspection_id, trailer_number, area, slot_number, gas_level, gas_level_numeric, notes, gps_latitude, gps_longitude, gps_accuracy, capture_method, has_alerts, created_at) VALUES
(10, 1001, 'PAD', 1, 'Full', 1.00, 'Live inspection PAD-1', 33.4742, -112.1207, 2.9, 'gps', false, '2026-03-19 18:45:00'),
(10, 1002, 'PAD', 2, '3/4', 0.75, 'Live inspection PAD-2', 33.4742, -112.1207, 3.2, 'gps', false, '2026-03-19 18:50:00'),
(10, 1003, 'PAD', 3, '1/2', 0.50, 'Live inspection PAD-3', 33.4742, -112.1207, 2.6, 'gps', false, '2026-03-19 18:55:00'),
(10, 1004, 'MP', 1, '1/4', 0.25, 'Live inspection MP-1', 33.4739, -112.1218, 3.7, 'gps', false, '2026-03-19 19:00:00'),
(10, 1005, 'MP', 2, '1/8', 0.125, 'URGENT - Live inspection MP-2', 33.4739, -112.1218, 2.8, 'gps', true, '2026-03-19 19:05:00'),
(10, 1006, 'MP', 3, '7/8', 0.875, 'Live inspection MP-3', 33.4739, -112.1218, 3.5, 'gps', false, '2026-03-19 19:10:00'),
(10, 1007, 'MP', 4, '5/8', 0.625, 'Live inspection MP-4', 33.4739, -112.1218, 2.7, 'gps', false, '2026-03-19 19:15:00');

-- Create temperature readings for some trailers with correct column names
INSERT INTO temperature_readings (trailer_id, compartment_number, actual_temp, setpoint_temp) 
SELECT 
    t.id,
    ((t.id % 3) + 1),  -- compartment 1-3
    CASE (t.id % 3)
        WHEN 0 THEN -18.5 + (RANDOM() * 5) -- freezer temps
        WHEN 1 THEN 2.0 + (RANDOM() * 6)  -- cooler temps  
        ELSE 15.0 + (RANDOM() * 10)       -- dry storage temps
    END,
    CASE (t.id % 3)
        WHEN 0 THEN -18.0  -- freezer setpoint
        WHEN 1 THEN 4.0    -- cooler setpoint
        ELSE 20.0          -- dry storage setpoint
    END
FROM trailers t
WHERE t.id % 2 = 0; -- Temperature readings for half the trailers

-- Create alerts for low gas trailers with correct column names  
INSERT INTO alerts (trailer_id, inspection_id, alert_type, severity, title, message, is_resolved, created_at)
SELECT 
    t.id,
    t.inspection_id,
    'gas_level',
    CASE 
        WHEN t.gas_level_numeric <= 0.125 THEN 'critical'
        WHEN t.gas_level_numeric <= 0.25 THEN 'warning'
        ELSE 'info'
    END,
    CASE 
        WHEN t.gas_level_numeric <= 0.125 THEN 'Critical Low Gas Level'
        WHEN t.gas_level_numeric <= 0.25 THEN 'Low Gas Level Warning'
        ELSE 'Gas Level Info'
    END,
    CASE 
        WHEN t.gas_level_numeric <= 0.125 THEN 'CRITICAL: Gas level at ' || t.gas_level || ' - Immediate refill required'
        WHEN t.gas_level_numeric <= 0.25 THEN 'WARNING: Gas level at ' || t.gas_level || ' - Schedule refill soon'
        ELSE 'INFO: Gas level at ' || t.gas_level || ' - Monitor for changes'
    END,
    false,
    t.created_at + INTERVAL '5 minutes'
FROM trailers t
WHERE t.has_alerts = true;

-- Final count verification
SELECT 
    'Inspections' as table_name, COUNT(*) as count FROM inspections
UNION ALL
SELECT 
    'Trailers' as table_name, COUNT(*) as count FROM trailers
UNION ALL
SELECT 
    'Temperature Readings' as table_name, COUNT(*) as count FROM temperature_readings
UNION ALL
SELECT 
    'Alerts' as table_name, COUNT(*) as count FROM alerts;