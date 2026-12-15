-- 0003 knowledge: immutable case revisions, per-revision tags and batch import records.
CREATE TABLE case_revisions (
  id TEXT PRIMARY KEY,
  case_id TEXT NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  revision INTEGER NOT NULL CHECK(revision >= 1),
  title TEXT NOT NULL DEFAULT '',
  raw_text TEXT NOT NULL CHECK(length(trim(raw_text)) > 0),
  raw_sha256 TEXT NOT NULL,
  source_url TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  UNIQUE(case_id, revision)
);
CREATE INDEX case_revisions_case_idx ON case_revisions(case_id, revision);
CREATE INDEX case_revisions_hash_idx ON case_revisions(raw_sha256);

CREATE TABLE case_revision_tags (
  case_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE RESTRICT,
  source TEXT NOT NULL CHECK(source IN ('manual','analyzed')),
  created_at TEXT NOT NULL,
  PRIMARY KEY(case_id, revision, tag_id),
  FOREIGN KEY(case_id, revision) REFERENCES case_revisions(case_id, revision) ON DELETE CASCADE
);
CREATE INDEX case_revision_tags_tag_idx ON case_revision_tags(tag_id);

CREATE TABLE import_batches (
  id TEXT PRIMARY KEY,
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
  source_kind TEXT NOT NULL DEFAULT 'paste',
  mode TEXT NOT NULL CHECK(mode IN ('delimiter','whole','line')),
  delimiter TEXT NOT NULL DEFAULT '',
  source_url TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  allow_duplicates INTEGER NOT NULL DEFAULT 0 CHECK(allow_duplicates IN (0,1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE import_items (
  batch_id TEXT NOT NULL REFERENCES import_batches(id) ON DELETE CASCADE,
  ordinal INTEGER NOT NULL,
  raw_text TEXT NOT NULL,
  original_hash TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('pending','created','skipped','failed','invalid')),
  created_case_id TEXT REFERENCES cases(id) ON DELETE SET NULL,
  title TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(batch_id, ordinal)
);
CREATE INDEX import_items_case_idx ON import_items(created_case_id);
