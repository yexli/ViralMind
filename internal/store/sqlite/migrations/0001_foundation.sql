-- 0001 foundation: settings, durable jobs and checkpointed job items.
CREATE TABLE settings (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

INSERT OR IGNORE INTO settings(key, value, updated_at) VALUES
  ('default.mode', 'smart', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  ('default.scope', 'smart', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  ('default.strength', 'smart', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  ('default.quantity', '3', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  ('auto.analyze', '1', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  ('auto.wiki', '1', strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  ('vision.upload_enabled', '0', strftime('%Y-%m-%dT%H:%M:%fZ','now'));

CREATE TABLE jobs (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL CHECK(kind IN ('index','analyze','wiki_merge','rebuild','review')),
  idempotency_key TEXT NOT NULL UNIQUE,
  payload_json TEXT NOT NULL DEFAULT '{}',
  state TEXT NOT NULL CHECK(state IN ('queued','running','retry_wait','paused','succeeded','failed','cancelled','superseded')),
  attempts INTEGER NOT NULL DEFAULT 0 CHECK(attempts >= 0),
  max_attempts INTEGER NOT NULL DEFAULT 5 CHECK(max_attempts >= 1),
  lease_owner TEXT NOT NULL DEFAULT '',
  lease_token TEXT NOT NULL DEFAULT '',
  lease_until TEXT,
  next_run TEXT NOT NULL,
  last_error TEXT NOT NULL DEFAULT '',
  paused INTEGER NOT NULL DEFAULT 0 CHECK(paused IN (0,1)),
  pause_reason TEXT NOT NULL DEFAULT '',
  cancel_requested INTEGER NOT NULL DEFAULT 0 CHECK(cancel_requested IN (0,1)),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX jobs_claim_idx ON jobs(state, paused, next_run, created_at);
CREATE INDEX jobs_lease_idx ON jobs(state, lease_until);

CREATE TABLE job_items (
  job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  item_key TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('pending','running','succeeded','retry_wait','failed','cancelled','stale')),
  checkpoint TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT '',
  updated_at TEXT NOT NULL,
  PRIMARY KEY(job_id,item_key)
);
CREATE INDEX job_items_state_idx ON job_items(job_id,state);
