\getenv app APP_PASSWORD
\getenv reader READER_PASSWORD
CREATE ROLE antifraud_app LOGIN PASSWORD :'app';
CREATE ROLE grafana_reader LOGIN PASSWORD :'reader';
GRANT SELECT ON ALL TABLES IN SCHEMA public TO antifraud_app,grafana_reader;
GRANT INSERT,UPDATE,DELETE ON accounts TO antifraud_app;
GRANT INSERT,DELETE ON events TO antifraud_app;
GRANT INSERT ON actions,payments TO antifraud_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA public TO antifraud_app;
