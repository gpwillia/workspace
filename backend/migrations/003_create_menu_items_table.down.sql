-- Drop trigger
DROP TRIGGER IF EXISTS update_menu_items_updated_at ON menu_items;

-- Drop indexes
DROP INDEX IF EXISTS idx_menu_items_price;
DROP INDEX IF EXISTS idx_menu_items_available;
DROP INDEX IF EXISTS idx_menu_items_category;
DROP INDEX IF EXISTS idx_menu_items_trailer_id;

-- Drop menu_items table
DROP TABLE IF EXISTS menu_items;