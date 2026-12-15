-- 0004 search: current-revision chunks and an FTS5 trigram index. Only the
-- current, non-deleted source revisions are present; writes keep this atomic.
CREATE TABLE chunks (
  id TEXT PRIMARY KEY,
  case_id TEXT REFERENCES cases(id) ON DELETE CASCADE,
  case_revision INTEGER,
  wiki_id TEXT,
  wiki_revision INTEGER,
  ordinal INTEGER NOT NULL CHECK(ordinal >= 0),
  text TEXT NOT NULL,
  start_rune INTEGER NOT NULL CHECK(start_rune >= 0),
  end_rune INTEGER NOT NULL CHECK(end_rune >= start_rune),
  chunk_hash TEXT NOT NULL,
  created_at TEXT NOT NULL,
  CHECK (
    (case_id IS NOT NULL AND case_revision IS NOT NULL AND wiki_id IS NULL AND wiki_revision IS NULL) OR
    (case_id IS NULL AND case_revision IS NULL AND wiki_id IS NOT NULL AND wiki_revision IS NOT NULL)
  )
);
CREATE INDEX chunks_case_idx ON chunks(case_id, case_revision, ordinal);
CREATE INDEX chunks_wiki_idx ON chunks(wiki_id, wiki_revision, ordinal);

CREATE VIRTUAL TABLE search_fts USING fts5(
  chunk_id UNINDEXED,
  source_kind UNINDEXED,
  source_id UNINDEXED,
  revision UNINDEXED,
  title,
  body,
  tags,
  tokenize='trigram'
);
CREATE TABLE search_fts_map (
  fts_rowid INTEGER PRIMARY KEY,
  chunk_id TEXT NOT NULL UNIQUE REFERENCES chunks(id) ON DELETE CASCADE
);
