ALTER TABLE menu_stores
  ADD COLUMN IF NOT EXISTS cover_image_upload_id UUID REFERENCES media_uploads(id) ON DELETE SET NULL;

ALTER TABLE menu_stores
  ADD COLUMN IF NOT EXISTS theme_preset TEXT NOT NULL DEFAULT 'default';

ALTER TABLE menu_stores
  ADD COLUMN IF NOT EXISTS accent_color TEXT NOT NULL DEFAULT 'green';

ALTER TABLE menu_items
  ADD COLUMN IF NOT EXISTS promo_label TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS menu_categories_store_sort_idx
  ON menu_categories (store_id, sort_order, created_at);
