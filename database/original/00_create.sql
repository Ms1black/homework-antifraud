\set ON_ERROR_STOP on
-- Запускайте один раз из служебной базы postgres.
CREATE DATABASE antifraud_lab;
\connect antifraud_lab
\ir 00_setup.sql
