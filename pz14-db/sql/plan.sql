EXPLAIN (ANALYZE, BUFFERS) SELECT id,title FROM notes WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple','redis');
EXPLAIN (ANALYZE, BUFFERS) SELECT id,title,content,created_at FROM notes ORDER BY created_at DESC,id DESC OFFSET 80000 LIMIT 20;
EXPLAIN (ANALYZE, BUFFERS) SELECT id,title,content,created_at FROM notes WHERE (created_at,id) < (TIMESTAMPTZ '2024-01-01 05:33:21+00',20001) ORDER BY created_at DESC,id DESC LIMIT 20;
