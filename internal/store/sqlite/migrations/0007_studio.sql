-- 0007 studio: single-product sessions, turn snapshots, immutable creative
-- versions and traceable evidence references.
CREATE TABLE sessions (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL DEFAULT '',
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX sessions_updated_idx ON sessions(updated_at DESC);

CREATE TABLE turns (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  user_text TEXT NOT NULL,
  product_revision INTEGER NOT NULL,
  facts_snapshot TEXT NOT NULL DEFAULT '{}',
  brief_json TEXT NOT NULL DEFAULT '{}',
  effective_scope TEXT NOT NULL DEFAULT 'current',
  scope_requested TEXT NOT NULL DEFAULT 'smart',
  count_requested INTEGER NOT NULL DEFAULT 3,
  strength_requested TEXT NOT NULL DEFAULT 'smart',
  strength_used TEXT NOT NULL DEFAULT '',
  mode TEXT NOT NULL DEFAULT 'smart' CHECK(mode IN ('smart','quick')),
  state TEXT NOT NULL CHECK(state IN ('queued','streaming','succeeded','failed','cancelled','interrupted')),
  error TEXT NOT NULL DEFAULT '',
  error_code TEXT NOT NULL DEFAULT '',
  retryable INTEGER NOT NULL DEFAULT 0 CHECK(retryable IN (0,1)),
  model TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX turns_session_idx ON turns(session_id, created_at, id);
CREATE INDEX turns_state_idx ON turns(state);

CREATE TABLE messages (
  id TEXT PRIMARY KEY,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  turn_id TEXT NOT NULL REFERENCES turns(id) ON DELETE CASCADE,
  role TEXT NOT NULL CHECK(role IN ('user','assistant')),
  content TEXT NOT NULL DEFAULT '',
  state TEXT NOT NULL DEFAULT 'succeeded',
  created_at TEXT NOT NULL
);
CREATE INDEX messages_turn_idx ON messages(turn_id, created_at);

CREATE TABLE session_pins (
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  source_type TEXT NOT NULL CHECK(source_type IN ('case','wiki')),
  source_id TEXT NOT NULL,
  revision INTEGER NOT NULL CHECK(revision >= 1),
  title_snapshot TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  PRIMARY KEY(session_id,source_type,source_id,revision)
);

CREATE TABLE turn_references (
  id TEXT PRIMARY KEY,
  turn_id TEXT NOT NULL REFERENCES turns(id) ON DELETE CASCADE,
  source_kind TEXT NOT NULL CHECK(source_kind IN ('case','wiki')),
  source_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  title_snapshot TEXT NOT NULL DEFAULT '',
  pinned INTEGER NOT NULL DEFAULT 0 CHECK(pinned IN (0,1)),
  supplied INTEGER NOT NULL DEFAULT 0 CHECK(supplied IN (0,1)),
  source_role TEXT NOT NULL DEFAULT 'auto' CHECK(source_role IN ('manual','auto')),
  quote TEXT NOT NULL DEFAULT '',
  chunk_id TEXT NOT NULL DEFAULT '',
  excerpt_hash TEXT NOT NULL DEFAULT '',
  start_rune INTEGER NOT NULL DEFAULT 0,
  end_rune INTEGER NOT NULL DEFAULT 0,
  unused_reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX turn_references_turn_idx ON turn_references(turn_id);

CREATE TABLE creatives (
  id TEXT PRIMARY KEY,
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX creatives_product_idx ON creatives(product_id, created_at);
CREATE INDEX creatives_session_idx ON creatives(session_id, created_at);

CREATE TABLE creative_versions (
  id TEXT PRIMARY KEY,
  creative_id TEXT NOT NULL REFERENCES creatives(id) ON DELETE CASCADE,
  parent_version_id TEXT REFERENCES creative_versions(id) ON DELETE SET NULL,
  version_no INTEGER NOT NULL CHECK(version_no >= 1),
  turn_id TEXT NOT NULL REFERENCES turns(id) ON DELETE CASCADE,
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
  session_id TEXT NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  outline_json TEXT NOT NULL,
  user_instruction TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK(status IN ('succeeded','failed','cancelled')),
  saved INTEGER NOT NULL DEFAULT 0 CHECK(saved IN (0,1)),
  saved_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  UNIQUE(creative_id, version_no),
  CHECK(parent_version_id IS NULL OR parent_version_id <> id)
);
CREATE INDEX creative_versions_turn_idx ON creative_versions(turn_id);
CREATE INDEX creative_versions_saved_idx ON creative_versions(saved, saved_at);

CREATE TABLE evidence_refs (
  id TEXT PRIMARY KEY,
  owner_kind TEXT NOT NULL CHECK(owner_kind IN ('creative_version')),
  owner_id TEXT NOT NULL,
  evidence_type TEXT NOT NULL CHECK(evidence_type IN ('case','wiki')),
  source_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  chunk_id TEXT NOT NULL DEFAULT '',
  excerpt_hash TEXT NOT NULL DEFAULT '',
  source_role TEXT NOT NULL CHECK(source_role IN ('manual','auto')),
  field TEXT NOT NULL DEFAULT '',
  purpose TEXT NOT NULL DEFAULT '',
  start_rune INTEGER NOT NULL DEFAULT 0,
  end_rune INTEGER NOT NULL DEFAULT 0,
  quote TEXT NOT NULL DEFAULT '',
  source_title TEXT NOT NULL DEFAULT '',
  source_url TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
CREATE INDEX evidence_refs_owner_idx ON evidence_refs(owner_kind, owner_id);
