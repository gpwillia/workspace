-- Drop trigger
DROP TRIGGER IF EXISTS update_food_trailers_updated_at ON food_trailers;

-- Drop indexes
DROP INDEX IF EXISTS idx_food_trailers_location;
DROP INDEX IF EXISTS idx_food_trailers_rating;
DROP INDEX IF EXISTS idx_food_trailers_status;
DROP INDEX IF EXISTS idx_food_trailers_cuisine;
DROP INDEX IF EXISTS idx_food_trailers_owner_id;

-- Drop food_trailers table
DROP TABLE IF EXISTS food_trailers;