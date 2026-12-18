\getenv pass WEB_DB_PASSWORD
CREATE ROLE openwebui_app LOGIN PASSWORD :'pass';
CREATE DATABASE openwebui OWNER openwebui_app;
REVOKE CONNECT ON DATABASE openwebui FROM PUBLIC;
REVOKE CONNECT ON DATABASE antifraud_test FROM PUBLIC;
GRANT CONNECT ON DATABASE antifraud_test TO antifraud_app,grafana_reader;