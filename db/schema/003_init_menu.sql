CREATE TABLE IF NOT EXISTS menu_stores (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  public_id TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  whatsapp_phone TEXT NOT NULL,
  payment_alias TEXT NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS menu_stores_user_id_idx ON menu_stores (user_id);

CREATE TABLE IF NOT EXISTS menu_categories (
  id UUID PRIMARY KEY,
  store_id UUID NOT NULL REFERENCES menu_stores(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS menu_categories_store_id_idx ON menu_categories (store_id, sort_order, created_at);

CREATE TABLE IF NOT EXISTS menu_items (
  id UUID PRIMARY KEY,
  store_id UUID NOT NULL REFERENCES menu_stores(id) ON DELETE CASCADE,
  category_id UUID REFERENCES menu_categories(id) ON DELETE SET NULL,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  price_cents INTEGER NOT NULL CHECK (price_cents >= 0),
  active BOOLEAN NOT NULL DEFAULT true,
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS menu_items_store_id_idx ON menu_items (store_id, sort_order, created_at);
