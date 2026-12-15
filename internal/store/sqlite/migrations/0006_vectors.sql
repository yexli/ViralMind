-- 0006 embeddings: one active generation at a time; vectors are Float32 LE blobs.
CREATE TABLE embedding_generations (
  id TEXT PRIMARY KEY,
  profile_id TEXT NOT NULL,
  provider TEXT NOT NULL,
  model TEXT NOT NULL,
  dimension INTEGER NOT NULL CHECK(dimension > 0),
  config_fingerprint TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('building','validating','active','retired','failed')),
  error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX embedding_generations_one_active ON embedding_generations(state) WHERE state='active';
CREATE INDEX embedding_generations_state_idx ON embedding_generations(state, created_at);

CREATE TABLE embeddings (
  chunk_id TEXT NOT NULL REFERENCES chunks(id) ON DELETE CASCADE,
  generation_id TEXT NOT NULL REFERENCES embedding_generations(id) ON DELETE CASCADE,
  vector BLOB NOT NULL,
  norm REAL NOT NULL CHECK(norm > 0),
  created_at TEXT NOT NULL,
  PRIMARY KEY(chunk_id, generation_id)
);
CREATE INDEX embeddings_generation_idx ON embeddings(generation_id);
