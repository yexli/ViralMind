-- 0011 manual effect feedback: exactly linked to an immutable creative version;
-- nullable metrics keep "not filled" distinct from numeric zero and never feed Wiki.
CREATE TABLE creative_feedback (
  id TEXT PRIMARY KEY,
  version_id TEXT NOT NULL REFERENCES creative_versions(id) ON DELETE CASCADE,
  published_at TEXT,
  views INTEGER CHECK(views IS NULL OR views >= 0),
  transactions INTEGER CHECK(transactions IS NULL OR transactions >= 0),
  note TEXT NOT NULL DEFAULT '',
  observed_at TEXT NOT NULL,
  created_at TEXT NOT NULL
);
CREATE INDEX creative_feedback_version_idx ON creative_feedback(version_id, observed_at DESC);
