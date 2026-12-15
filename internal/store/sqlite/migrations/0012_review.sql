-- 0012 deep review: frozen case-revision snapshot, per-item checkpoint states,
-- and immutable report JSON. source edits only append stale_at, never rewrite report.
CREATE TABLE review_runs (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL DEFAULT '',
  scope_json TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('running','paused','completed','partial','cancelled','failed')),
  job_id TEXT NOT NULL DEFAULT '',
  total INTEGER NOT NULL DEFAULT 0,
  processed INTEGER NOT NULL DEFAULT 0,
  failed INTEGER NOT NULL DEFAULT 0,
  stale INTEGER NOT NULL DEFAULT 0,
  report_json TEXT NOT NULL DEFAULT '',
  error TEXT NOT NULL DEFAULT '',
  stale_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  completed_at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX review_runs_state_idx ON review_runs(state, created_at);
CREATE TABLE review_items (
  review_id TEXT NOT NULL REFERENCES review_runs(id) ON DELETE CASCADE,
  ordinal INTEGER NOT NULL,
  case_id TEXT NOT NULL,
  case_revision INTEGER NOT NULL,
  title_snapshot TEXT NOT NULL,
  raw_sha256 TEXT NOT NULL,
  state TEXT NOT NULL CHECK(state IN ('pending','processed','failed','stale')),
  error TEXT NOT NULL DEFAULT '',
  analysis_id TEXT NOT NULL DEFAULT '',
  processed_at TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(review_id, ordinal)
);
CREATE INDEX review_items_case_idx ON review_items(case_id);
CREATE INDEX review_items_state_idx ON review_items(review_id,state,ordinal);
