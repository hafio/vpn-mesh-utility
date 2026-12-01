-- When a node last received a packet from each peer (amendment A59): the
-- control plane's unix time, worked out from the age the agent reports
-- (rx_age), so the node's clock does not matter; 0 while unknown.
ALTER TABLE peer_status ADD COLUMN last_rx INTEGER NOT NULL DEFAULT 0;
