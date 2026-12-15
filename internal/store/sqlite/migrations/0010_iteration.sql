-- 0010 iteration: link a turn to an immutable parent creative version and a direction.
ALTER TABLE turns ADD COLUMN parent_version_id TEXT NOT NULL DEFAULT '';
ALTER TABLE turns ADD COLUMN iteration_direction TEXT NOT NULL DEFAULT '';
CREATE INDEX turns_parent_idx ON turns(parent_version_id);
