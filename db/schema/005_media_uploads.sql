CREATE TABLE IF NOT EXISTS media_uploads (
  id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  bucket TEXT NOT NULL,
  object_key TEXT NOT NULL,
  content_type TEXT NOT NULL,
  size_bytes BIGINT NOT NULL CHECK (size_bytes > 0),
  width INTEGER NOT NULL CHECK (width > 0),
  height INTEGER NOT NULL CHECK (height > 0),
  original_name TEXT NOT NULL,
  original_size_bytes BIGINT NOT NULL CHECK (original_size_bytes > 0),
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  completed_at TIMESTAMPTZ,
  UNIQUE (bucket, object_key)
);

CREATE INDEX IF NOT EXISTS media_uploads_user_id_idx ON media_uploads (user_id, created_at);

ALTER TABLE menu_items
  ADD COLUMN IF NOT EXISTS image_upload_id UUID REFERENCES media_uploads(id) ON DELETE SET NULL;
