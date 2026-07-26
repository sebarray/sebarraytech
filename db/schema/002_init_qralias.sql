CREATE TABLE IF NOT EXISTS qralias_pages (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  public_id TEXT NOT NULL UNIQUE,
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS qralias_pages_user_id_idx ON qralias_pages (user_id);

CREATE TABLE IF NOT EXISTS qralias_aliases (
  id UUID PRIMARY KEY,
  page_id UUID NOT NULL REFERENCES qralias_pages(id) ON DELETE CASCADE,
  label TEXT NOT NULL,
  copy_value TEXT NOT NULL,
  deep_link_url TEXT NOT NULL DEFAULT '',
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS qralias_aliases_page_id_idx ON qralias_aliases (page_id, sort_order, created_at);
