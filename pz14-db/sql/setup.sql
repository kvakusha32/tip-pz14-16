CREATE EXTENSION IF NOT EXISTS pg_stat_statements;
CREATE TABLE IF NOT EXISTS notes (id BIGSERIAL PRIMARY KEY, title TEXT NOT NULL, content TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
INSERT INTO notes (title,content,created_at)
SELECT CASE WHEN n % 1000 = 0 THEN 'redis note ' || n ELSE 'note ' || n END, 'content ' || n, TIMESTAMPTZ '2024-01-01 00:00:00+00' + n * interval '1 second'
FROM generate_series(1,100000) AS n WHERE NOT EXISTS (SELECT 1 FROM notes);
ANALYZE notes;
