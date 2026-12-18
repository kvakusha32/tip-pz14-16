CREATE INDEX IF NOT EXISTS idx_notes_title_gin ON notes USING GIN (to_tsvector('simple',title));
CREATE INDEX IF NOT EXISTS idx_notes_created_id ON notes (created_at,id);
ANALYZE notes;
