-- Update schema for proper field inspection system
-- This updates the existing schema to match inspection requirements

BEGIN;

-- Update trailers table to support proper field inspection
ALTER TABLE trailers 
    -- Change trailer_number to integer for numeric trailer IDs
    ALTER COLUMN trailer_number TYPE INTEGER USING trailer_number::integer,
    
    -- Update gas level to support the 8 specific levels
    DROP CONSTRAINT IF EXISTS check_gas_level;

-- Add constraint for the 8 specific gas levels
ALTER TABLE trailers 
ADD CONSTRAINT check_gas_level 
CHECK (gas_level IN ('Full', '7/8', '3/4', '5/8', '1/2', '3/8', '1/4', '1/8'));

-- Update gas_level_numeric to match the fractions
-- We'll need to update existing data first, then add the constraint
UPDATE trailers SET 
    gas_level_numeric = CASE 
        WHEN gas_level = 'Full' THEN 1.00
        WHEN gas_level = '7/8' THEN 0.875
        WHEN gas_level = '3/4' THEN 0.75
        WHEN gas_level = '5/8' THEN 0.625
        WHEN gas_level = '1/2' THEN 0.50
        WHEN gas_level = '3/8' THEN 0.375
        WHEN gas_level = '1/4' THEN 0.25
        WHEN gas_level = '1/8' THEN 0.125
        ELSE gas_level_numeric
    END;

-- Add constraint for numeric gas levels to match the 8 options
ALTER TABLE trailers 
ADD CONSTRAINT check_gas_level_numeric 
CHECK (gas_level_numeric BETWEEN 0.0 AND 1.0);

-- Ensure area field accepts common inspection area codes
ALTER TABLE trailers 
DROP CONSTRAINT IF EXISTS check_area_codes;

ALTER TABLE trailers 
ADD CONSTRAINT check_area_codes 
CHECK (area ~ '^[A-Z0-9]{2,10}$'); -- PAD, MP, etc. - flexible for various site codes

-- Update alerts table to ensure low gas threshold is < 1/4 (0.25)
-- Add check constraint for gas alert logic
ALTER TABLE alerts 
DROP CONSTRAINT IF EXISTS check_gas_alert_threshold;

-- Ensure low gas alerts are only created when gas_level_numeric < 0.25
-- This will be enforced in application logic, but we can add a data constraint
ALTER TABLE alerts 
ADD CONSTRAINT check_gas_alert_threshold
CHECK (
    (alert_type != 'low_gas') OR 
    (alert_type = 'low_gas' AND trigger_value < 0.25)
);

-- Add some helpful indexes for the new numeric trailer_number
CREATE INDEX IF NOT EXISTS idx_trailers_number ON trailers(trailer_number);
CREATE INDEX IF NOT EXISTS idx_trailers_gas_level ON trailers(gas_level_numeric);

-- Update the unique constraint to work with integer trailer numbers
ALTER TABLE trailers 
DROP CONSTRAINT IF EXISTS trailers_inspection_id_trailer_number_key;

ALTER TABLE trailers 
ADD CONSTRAINT unique_trailer_per_inspection 
UNIQUE(inspection_id, trailer_number);

-- Add comment to document the gas level system
COMMENT ON COLUMN trailers.gas_level IS 'Gas level in fractions: Full, 7/8, 3/4, 5/8, 1/2, 3/8, 1/4, 1/8';
COMMENT ON COLUMN trailers.gas_level_numeric IS 'Numeric gas level: 1.00=Full, 0.875=7/8, 0.75=3/4, 0.625=5/8, 0.50=1/2, 0.375=3/8, 0.25=1/4, 0.125=1/8';
COMMENT ON COLUMN trailers.trailer_number IS 'Numeric trailer ID for field identification';

COMMIT;

-- Display the updated schema info
SELECT 'Schema update completed successfully' as status;