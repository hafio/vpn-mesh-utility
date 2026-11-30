-- The node role "server" is called "hub" (amendment A58). SQLite cannot
-- change a column's CHECK, so the column is replaced: a new one with the
-- new CHECK takes every node's role, "server" as "hub", and the old one is
-- dropped. Dropping a column rewrites the table without deleting a row, so
-- nothing that references nodes cascades. The default only lets the column
-- be added to the rows there are; every insert names the role.
ALTER TABLE nodes ADD COLUMN role_new TEXT NOT NULL DEFAULT 'spoke' CHECK (role_new IN ('hub', 'spoke', 'phone'));
UPDATE nodes SET role_new = CASE role WHEN 'server' THEN 'hub' ELSE role END;
ALTER TABLE nodes DROP COLUMN role;
ALTER TABLE nodes RENAME COLUMN role_new TO role;

-- Zones and policies name the hubs role:hub. A list is its references
-- joined by commas, so one is matched with a comma on each side.
UPDATE seg_zones
  SET members = trim(replace(',' || members || ',', ',role:server,', ',role:hub,'), ',')
  WHERE ',' || members || ',' LIKE '%,role:server,%';
UPDATE seg_policies
  SET from_refs = trim(replace(',' || from_refs || ',', ',role:server,', ',role:hub,'), ','),
      to_refs = trim(replace(',' || to_refs || ',', ',role:server,', ',role:hub,'), ',')
  WHERE ',' || from_refs || ',' LIKE '%,role:server,%' OR ',' || to_refs || ',' LIKE '%,role:server,%';
