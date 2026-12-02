-- 1. Daftar tanpa filter
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.title, a.body, a.created_at, au.id, au.name
FROM articles a JOIN authors au ON au.id = a.author_id
ORDER BY a.created_at DESC, a.id DESC LIMIT 11;

-- 2. Author besar (lewat nama, seperti di API)
EXPLAIN (ANALYZE, BUFFERS)
SELECT t.id, t.title, t.body, t.created_at, au.id, au.name
FROM (
  SELECT p.*
  FROM authors x
  CROSS JOIN LATERAL (
    SELECT a.id, a.author_id, a.title, a.body, a.created_at
    FROM articles a
    WHERE a.author_id = x.id
    ORDER BY a.created_at DESC, a.id DESC
    LIMIT 11
  ) p
  WHERE x.name = 'Redaksi'
  ORDER BY p.created_at DESC, p.id DESC
  LIMIT 11
) t
JOIN authors au ON au.id = t.author_id
ORDER BY t.created_at DESC, t.id DESC;

-- 3. Author long-tail
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.title, a.body, a.created_at, au.id, au.name
FROM articles a JOIN authors au ON au.id = a.author_id
WHERE a.author_id IN (SELECT id FROM authors WHERE name = 'Author 1234')
ORDER BY a.created_at DESC, a.id DESC LIMIT 11;

-- 4a. Keyword selektif (kata langka)
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.title, a.body, a.created_at, au.id, au.name
FROM articles a JOIN authors au ON au.id = a.author_id
WHERE a.search_vector @@ plainto_tsquery('simple', 'kuantum')
ORDER BY a.created_at DESC, a.id DESC LIMIT 11;

-- 4b. Keyword umum
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.title, a.body, a.created_at, au.id, au.name
FROM articles a JOIN authors au ON au.id = a.author_id
WHERE a.search_vector @@ plainto_tsquery('simple', 'pemerintah')
ORDER BY a.created_at DESC, a.id DESC LIMIT 11;

-- 5. Tambahan: nama ganda yang memuat akun besar ("Redaksi" sudah mencakup ini)
EXPLAIN (ANALYZE, BUFFERS)
SELECT t.id, t.title, t.body, t.created_at, au.id, au.name
FROM (
  SELECT p.*
  FROM authors x
  CROSS JOIN LATERAL (
    SELECT a.id, a.author_id, a.title, a.body, a.created_at
    FROM articles a
    WHERE a.author_id = x.id
      AND a.search_vector @@ plainto_tsquery('simple', 'pemerintah')
    ORDER BY a.created_at DESC, a.id DESC
    LIMIT 11
  ) p
  WHERE x.name = 'Redaksi'
  ORDER BY p.created_at DESC, p.id DESC
  LIMIT 11
) t
JOIN authors au ON au.id = t.author_id
ORDER BY t.created_at DESC, t.id DESC;

-- 6. Tambahan: keyword umum + filter author besar
EXPLAIN (ANALYZE, BUFFERS)
SELECT t.id, t.title, t.body, t.created_at, au.id, au.name
FROM (
  SELECT p.*
  FROM authors x
  CROSS JOIN LATERAL (
    SELECT a.id, a.author_id, a.title, a.body, a.created_at
    FROM articles a
    WHERE a.author_id = x.id
      AND a.search_vector @@ plainto_tsquery('simple', 'kuantum')
    ORDER BY a.created_at DESC, a.id DESC
    LIMIT 11
  ) p
  WHERE x.name = 'Redaksi'
  ORDER BY p.created_at DESC, p.id DESC
  LIMIT 11
) t
JOIN authors au ON au.id = t.author_id
ORDER BY t.created_at DESC, t.id DESC;

-- 7. Keyword tidak ada (xyzqwerty)
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.title, a.body, a.created_at, au.id, au.name
FROM articles a JOIN authors au ON au.id = a.author_id
WHERE a.search_vector @@ plainto_tsquery('simple', 'xyzqwerty')
ORDER BY a.created_at DESC, a.id DESC LIMIT 11;