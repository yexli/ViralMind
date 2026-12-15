-- 0008 analysis: one current structured analysis pointer per case revision,
-- immutable analysis rows, and the six-category axis dictionary.
CREATE TABLE case_analyses (
  analysis_id TEXT PRIMARY KEY,
  case_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  schema_version TEXT NOT NULL,
  model_fingerprint TEXT NOT NULL,
  template_version TEXT NOT NULL,
  structured_json TEXT NOT NULL,
  status TEXT NOT NULL CHECK(status IN ('valid','stale')),
  created_at TEXT NOT NULL,
  FOREIGN KEY(case_id,revision) REFERENCES case_revisions(case_id,revision) ON DELETE CASCADE
);
CREATE INDEX case_analyses_case_idx ON case_analyses(case_id,revision,created_at);
CREATE TABLE case_analysis_current (
  case_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  analysis_id TEXT NOT NULL UNIQUE REFERENCES case_analyses(analysis_id) ON DELETE CASCADE,
  updated_at TEXT NOT NULL,
  PRIMARY KEY(case_id,revision)
);
CREATE TABLE analysis_axes (
  analysis_id TEXT NOT NULL REFERENCES case_analyses(analysis_id) ON DELETE CASCADE,
  axis_code TEXT NOT NULL CHECK(axis_code IN ('pain_contrast','immersive_quality','real_life','story_twist','challenge_experiment','humor_persona')),
  dictionary_version TEXT NOT NULL,
  PRIMARY KEY(analysis_id,axis_code)
);
CREATE INDEX analysis_axes_code_idx ON analysis_axes(axis_code);
