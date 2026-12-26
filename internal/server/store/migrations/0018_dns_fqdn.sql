-- Records with a full name (amendment A71): fqdn 1 makes name a full name
-- such as app.example.com, outside the mesh's zone, which every node answers
-- with the mesh addresses of the node the record follows. A name stays
-- unique in its mesh whichever kind it is, so a record is removed by it.
ALTER TABLE dns_records ADD COLUMN fqdn INTEGER NOT NULL DEFAULT 0 CHECK (fqdn IN (0, 1));
