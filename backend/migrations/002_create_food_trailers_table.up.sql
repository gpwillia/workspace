-- Create food_trailers table
CREATE TABLE IF NOT EXISTS food_trailers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    cuisine VARCHAR(100) NOT NULL,
    location JSONB NOT NULL,
    status VARCHAR(20) DEFAULT 'closed' CHECK (status IN ('open', 'closed', 'busy')),
    hours JSONB NOT NULL,
    rating DECIMAL(3,2) DEFAULT 0.0 CHECK (rating >= 0 AND rating <= 5),
    review_count INTEGER DEFAULT 0,
    image_url TEXT,
    owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX idx_food_trailers_owner_id ON food_trailers(owner_id);
CREATE INDEX idx_food_trailers_cuisine ON food_trailers(cuisine);
CREATE INDEX idx_food_trailers_status ON food_trailers(status);
CREATE INDEX idx_food_trailers_rating ON food_trailers(rating);

-- Create GIN index for location JSONB queries
CREATE INDEX idx_food_trailers_location ON food_trailers USING GIN (location);

-- Create trigger to update updated_at column
CREATE TRIGGER update_food_trailers_updated_at 
    BEFORE UPDATE ON food_trailers 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();