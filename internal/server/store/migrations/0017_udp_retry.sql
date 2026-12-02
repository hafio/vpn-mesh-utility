-- The mesh's UDP retry (amendment A60): a mesh setting, 30 minutes for
-- every mesh, after which a spoke that reaches a hub over its TCP fallback
-- tries the hub's endpoint again; 0 never.
INSERT INTO mesh_settings (mesh_id, key, value) SELECT id, 'udp_retry', '30' FROM meshes;
