BEGIN;
CREATE TABLE country_policy (
    country text PRIMARY KEY CHECK (country ~ '^[A-Z]{2}$' AND country NOT IN ('XX','ZZ')),
    policy text NOT NULL CHECK (policy IN ('allow','review','deny')),
    reason text NOT NULL CHECK (length(trim(reason)) BETWEEN 1 AND 250),
    updated_at timestamptz NOT NULL DEFAULT now()
);
GRANT SELECT ON country_policy TO grafana_reader;
GRANT SELECT, INSERT, UPDATE ON country_policy TO antifraud_app;
COMMIT;
