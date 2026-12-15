-- 0009 wiki: six experience categories, versioned pages, verified sources,
-- conflict/related links, and an incremental ingestion ledger.
CREATE TABLE wiki_pages (
  id TEXT PRIMARY KEY,
  normalized_topic TEXT NOT NULL,
  category TEXT NOT NULL CHECK(category IN ('hook','structure','visual','product_expression','marketing','transfer')),
  current_revision INTEGER NOT NULL DEFAULT 0,
  state TEXT NOT NULL CHECK(state IN ('ready','stale','archived')),
  title TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  UNIQUE(category, normalized_topic)
);
CREATE INDEX wiki_pages_state_idx ON wiki_pages(state, category);

CREATE TABLE wiki_revisions (
  wiki_id TEXT NOT NULL REFERENCES wiki_pages(id) ON DELETE CASCADE,
  revision INTEGER NOT NULL CHECK(revision >= 1),
  title TEXT NOT NULL,
  method TEXT NOT NULL,
  conditions TEXT NOT NULL,
  transfer TEXT NOT NULL,
  limitations TEXT NOT NULL,
  confidence_kind TEXT NOT NULL CHECK(confidence_kind IN ('single_case','multi_case_observation')),
  created_at TEXT NOT NULL,
  model TEXT NOT NULL DEFAULT '',
  template_version TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(wiki_id,revision)
);

CREATE TABLE wiki_sources (
  wiki_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  ordinal INTEGER NOT NULL,
  case_id TEXT NOT NULL,
  case_revision INTEGER NOT NULL,
  start_rune INTEGER NOT NULL,
  end_rune INTEGER NOT NULL,
  excerpt_hash TEXT NOT NULL,
  quote TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY(wiki_id,revision,ordinal),
  FOREIGN KEY(wiki_id,revision) REFERENCES wiki_revisions(wiki_id,revision) ON DELETE CASCADE
);
CREATE INDEX wiki_sources_case_idx ON wiki_sources(case_id,case_revision);

CREATE TABLE wiki_links (
  wiki_id TEXT NOT NULL,
  revision INTEGER NOT NULL,
  target_wiki_id TEXT NOT NULL REFERENCES wiki_pages(id) ON DELETE CASCADE,
  relation TEXT NOT NULL CHECK(relation IN ('conflicts','related')),
  PRIMARY KEY(wiki_id,revision,target_wiki_id,relation),
  CHECK(wiki_id <> target_wiki_id),
  FOREIGN KEY(wiki_id,revision) REFERENCES wiki_revisions(wiki_id,revision) ON DELETE CASCADE
);

CREATE TABLE wiki_ingestions (
  analysis_id TEXT PRIMARY KEY REFERENCES case_analyses(analysis_id) ON DELETE CASCADE,
  processed_at TEXT NOT NULL,
  action_summary TEXT NOT NULL DEFAULT ''
);

CREATE TABLE wiki_induction_log (
  id TEXT PRIMARY KEY,
  analysis_id TEXT NOT NULL,
  action TEXT NOT NULL,
  target_wiki_id TEXT NOT NULL DEFAULT '',
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);
