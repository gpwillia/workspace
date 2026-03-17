-- Drop trigger
DROP TRIGGER IF EXISTS update_orders_updated_at ON orders;

-- Drop indexes for order_items
DROP INDEX IF EXISTS idx_order_items_menu_item_id;
DROP INDEX IF EXISTS idx_order_items_order_id;

-- Drop indexes for orders
DROP INDEX IF EXISTS idx_orders_created_at;
DROP INDEX IF EXISTS idx_orders_status;
DROP INDEX IF EXISTS idx_orders_user_id;
DROP INDEX IF EXISTS idx_orders_trailer_id;

-- Drop tables
DROP TABLE IF EXISTS order_items;
DROP TABLE IF EXISTS orders;