-- 0002 catalog: assets, products, product tags, confirmed/forbidden facts and
-- the cases FK surface needed for delete protection (case payloads follow in 0003).
CREATE TABLE assets (
  id TEXT PRIMARY KEY,
  hash TEXT NOT NULL UNIQUE,
  rel_path TEXT NOT NULL,
  mime TEXT NOT NULL,
  size INTEGER NOT NULL CHECK(size > 0),
  width INTEGER NOT NULL CHECK(width > 0),
  height INTEGER NOT NULL CHECK(height > 0),
  created_at TEXT NOT NULL
);

CREATE TABLE products (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  image_asset_id TEXT REFERENCES assets(id) ON DELETE SET NULL,
  revision INTEGER NOT NULL DEFAULT 1 CHECK(revision >= 1),
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
CREATE INDEX products_active_idx ON products(deleted_at, created_at);

CREATE TABLE tags (
  id TEXT PRIMARY KEY,
  normalized_name TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE product_tags (
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  PRIMARY KEY(product_id, tag_id)
);
CREATE INDEX product_tags_tag_idx ON product_tags(tag_id);

CREATE TABLE product_facts (
  id TEXT PRIMARY KEY,
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK(kind IN ('confirmed','forbidden')),
  text TEXT NOT NULL CHECK(length(trim(text)) > 0),
  sort_order INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX product_facts_product_idx ON product_facts(product_id, kind, sort_order);

-- Cases have no payload yet at P1.1; this table exists so product deletion can
-- never orphan (or cascade-delete) user data. P1.2 adds revisions and indexes.
CREATE TABLE cases (
  id TEXT PRIMARY KEY,
  product_id TEXT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
  current_revision INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
);
CREATE INDEX cases_product_idx ON cases(product_id, deleted_at);
