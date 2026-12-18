CREATE INDEX ON events(account_id,created_at DESC);
CREATE INDEX ON actions(account_id,created_at DESC);
CREATE INDEX ON accounts(trust_score);
CREATE INDEX ON accounts(owner_country);
CREATE INDEX ON reviews(account_id);
CREATE INDEX ON payments(account_id);
CREATE INDEX ON sessions(account_id);
