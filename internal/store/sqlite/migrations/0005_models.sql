-- 0005 model connections: secret material is NOT stored here; credential_ref
-- points to a DPAPI-protected blob in the user data directory.
CREATE TABLE model_profiles (
  id TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  protocol TEXT NOT NULL CHECK(protocol IN ('openai','rerank')),
  base_url TEXT NOT NULL,
  model TEXT NOT NULL,
  credential_ref TEXT NOT NULL DEFAULT '',
  capabilities_json TEXT NOT NULL DEFAULT '{}',
  dimension INTEGER NOT NULL DEFAULT 0 CHECK(dimension >= 0),
  config_fingerprint TEXT NOT NULL,
  verified_at TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE model_assignments (
  role TEXT PRIMARY KEY CHECK(role IN ('chat','embedding','vision','rerank')),
  profile_id TEXT NOT NULL REFERENCES model_profiles(id) ON DELETE RESTRICT,
  updated_at TEXT NOT NULL
);
CREATE INDEX model_assignments_profile_idx ON model_assignments(profile_id);
