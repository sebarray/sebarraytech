CREATE TABLE IF NOT EXISTS qralias_receipts (
  id UUID PRIMARY KEY,
  page_id UUID NOT NULL REFERENCES qralias_pages(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  upload_id UUID NOT NULL UNIQUE REFERENCES media_uploads(id) ON DELETE RESTRICT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  deleted_at TIMESTAMPTZ,
  CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS qralias_receipts_user_id_idx
  ON qralias_receipts (user_id, created_at DESC);

CREATE INDEX IF NOT EXISTS qralias_receipts_page_id_idx
  ON qralias_receipts (page_id, created_at DESC);

CREATE INDEX IF NOT EXISTS qralias_receipts_expiry_idx
  ON qralias_receipts (expires_at)
  WHERE deleted_at IS NULL;
