-- TCP fallback (amendment A57): a server's TCP port for WireGuard over TLS,
-- 0 while it offers none; spokes whose WireGuard over UDP gets no
-- handshake reach it there. peer_status.transport is how a node reached
-- that peer at its last report: '' for UDP, 'tcp' through the fallback.
ALTER TABLE nodes ADD COLUMN tcp_port INTEGER NOT NULL DEFAULT 0 CHECK (tcp_port BETWEEN 0 AND 65535);
ALTER TABLE peer_status ADD COLUMN transport TEXT NOT NULL DEFAULT '';
