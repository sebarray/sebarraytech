ALTER TABLE qralias_pages
  ADD COLUMN IF NOT EXISTS logo_upload_id UUID REFERENCES media_uploads(id) ON DELETE SET NULL;
