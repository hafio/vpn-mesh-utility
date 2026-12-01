-- The mesh's keepalive (amendment A59): a mesh setting, 20 s for every
-- mesh, that its hubs keep each other and their spokes alive with and that
-- every spoke and phone without a keepalive of its own uses. A node's
-- keepalive is now only its own, NULL to follow the mesh's: a hub's, which
-- nothing used, and the old default 25 become NULL; any other value stays
-- the node's own. As in 0014, the column is replaced because SQLite cannot
-- drop its NOT NULL.
ALTER TABLE nodes ADD COLUMN keepalive_own INTEGER CHECK (keepalive_own BETWEEN 0 AND 3600);
UPDATE nodes SET keepalive_own = CASE WHEN role = 'hub' OR keepalive = 25 THEN NULL ELSE keepalive END;
ALTER TABLE nodes DROP COLUMN keepalive;
ALTER TABLE nodes RENAME COLUMN keepalive_own TO keepalive;

INSERT INTO mesh_settings (mesh_id, key, value) SELECT id, 'keepalive', '20' FROM meshes;
